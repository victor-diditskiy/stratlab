// runner.go — Runner: тонкий per-робот компоновщик БЕЗ собственной горутины (t-24, задача 3.1).
//
// Собирает ровно одного робота вокруг общего (процессного) слоя по упорядоченному контракту старта и
// отдаёт супервизору единую поверхность терминации (reason: lost/last_day/crash/stopped). Сам НЕ владеет
// ни жизненным циклом robot/run (RobotService/RunManager), ни позицией, ни очередью — только композиция.
//
// Жизненный цикл робота и запуска управляет СУПЕРВИЗОР (RobotService.EnsureRunning/MarkStopped/MarkError,
// RunManager.StartRun/Finish); Runner получает от него ГОТОВЫЕ robot + runID и лишь собирает робота:
//
//	Start(ctx, robot, runID):
//	  SetRunID/SetExchange (фасад/сегмент) → LoadHeld (лёгкая загрузка, без GetOrders, AC-HAPPY-RESTORE.1) →
//	  стратегия (фабрика, task-1.5) → BuildEngine (обёртка engine.New) →
//	  facade.Start (= RegisterRobot, ДО engine.Run, AC-HAPPY.10) →
//	  engine.Run (один и тот же childCtx, что и у provider.Run) → наблюдатель Errors() НЕМЕДЛЕННО →
//	  provider.Run + Subscribe (снятие стрима по отмене childCtx, AC-EDGE.10/13) →
//	  фоновая сверка converge (GetOrders-fallback). Стрим заявок счёта Runner НЕ поднимает — его
//	  потребитель PositionBook (жизнь стрима = процесс: provider.Start при композиции, см. di).
//
// Per-робот контекст (изоляция): Runner владеет дочерним `childCtx` от глобального ctx супервизора.
// Один и тот же ctx передаётся и в engine.Run, и в provider.Run — провайдер по отмене ctx сам снимает
// стрим своего символа; так стоп одного робота не трогает соседей (общий ctx не отменяется). Рестарт
// робота супервизором создаёт НОВЫЙ контекст для того же symbol (иначе provider.Run вернёт «уже запущен»).
//
// Stop(reason, err) — ЛОКАЛЬНЫЙ teardown: cancel() (движок + ценовой стрим) + facade.Stop() (UnregisterRobot).
// Завершения run/статусов Runner НЕ делает — это супервизор.
package supervisor

import (
	"context"
	stderrors "errors"
	"fmt"
	"hash/fnv"
	"runtime/debug"
	"sync"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
)

// TerminationReason — причина завершения Runner, которую супервизор классифицирует и финализирует.
//   - stopped  — штатный стоп (отмена ctx / graceful shutdown / ручной стоп);
//   - lost     — потеря ценового стрима своего символа (onLost, изоляция per-символ);
//   - crash    — краш двига/стратегии/позиции (значение в errCh, не BizStop);
//   - last_day — бизнес-стоп движка (errors.As(&engine.BizStop{})) — без авто-рестарта.
type TerminationReason string

const (
	ReasonStopped   TerminationReason = "stopped"
	ReasonLost      TerminationReason = "lost"
	ReasonCrash     TerminationReason = "crash"
	ReasonLastDay   TerminationReason = "last_day"
	ReasonLeaseLost TerminationReason = "lease_lost"
)

// RobotTermination — итоговое событие завершения робота для супервизора (атрибуция + причина + ошибка).
type RobotTermination struct {
	RobotID string
	Symbol  string
	RunID   string
	Reason  TerminationReason
	Err     error
}

// runnerFacade — минимальный интерфейс фасада позиций, как его видит Runner (прод: *position.RobotPositionFacade).
// Выделен для инъекции фейка в unit-тестах порядка старта/teardown.
type runnerFacade interface {
	SetRunID(runID string)
	SetExchange(exchange string)
	// LoadHeld — ЛЁГКАЯ загрузка held+draft символа (t-32 task-5.1): старт не блокируется брокером.
	LoadHeld(ctx context.Context, symbol string) error
	// Restore — тяжёлое GetOrders-восстановление символа (фоновая конвергенция, task-5.4).
	Restore(ctx context.Context, symbol string) error
	Start() error
	Stop()
}

// PriceStreamer — ценовой транспорт, как его видит Runner (прод: *provider.RealtimePriceCandleProvider).
// Контракт shared-stream (t-24): Run присоединяет владельца к потоку символа (первый создаёт стрим,
// последующие делят его — N роботов на символ); Release снимает владение ТОЛЬКО этого робота (стрим
// живёт, пока есть другие владельцы; реальный teardown — на последнем). Stop — внешнее принудительное
// снятие (глобальный выход), Runner им НЕ пользуется, чтобы не гасить стрим соседей.
type PriceStreamer interface {
	// Run присоединяет владельца (робота robotID) к стриму символа. robotID — атрибуция ценовых метрик
	// (t-26, AC-HAPPY.4): один символ может иметь N владельцев (shared-stream).
	Run(ctx context.Context, symbol string, timeframe marketdata.TimeFrame, robotID string, onLost func()) error
	Subscribe(subscriber provider.RealtimePriceSubscriber, symbol string) error
	// Unsubscribe снимает ТОЛЬКО очередь подписчика (движка) со стрима символа, не трогая общий поток
	// для соседей (shared-stream). Нужен на teardown робота по любой причине: без него движок
	// остановленного робота остаётся подписанным, продолжает получать свечи и дропает их на закрытом
	// канале (предупреждение «prevent sending candle to closed chan»).
	Unsubscribe(subscriber provider.RealtimePriceSubscriber, symbol string) error
	Release(ctx context.Context, symbol string) error
	Stop(symbols ...string) error
}

// panicCounter — паник-счётчик per-робот границы (t-26, D.11); реализуется *monitoring.PanicMetrics.
type panicCounter interface {
	IncRobot(robotID string)
}

// defaultConvergeInterval — период фоновой GetOrders-сверки символа (t-32 task-5.4) при отсутствии
// явного ConvergeInterval в deps (страховка от потери/задержки событий стрима).
// t-42 (баг №4, task-3.2, AC-HAPPY.7): 30 c → 1 мин — фоновая сверка реже, нагрузка/спам ниже.
const defaultConvergeInterval = time.Minute

// RunnerDeps — инъекция композиционных зависимостей Runner (для юнит-тестов на фейках и прод-проводки).
type RunnerDeps struct {
	// BuildFacade создаёт фасад позиций робота (прод: position.NewRobotPositionFacade(...)).
	BuildFacade func(robotID, robotName, accountID string) runnerFacade
	// BuildEngine строит движок поверх фасада и стратегии (прод: обёртка над engine.New(...)).
	// logger — per-run логгер (robot_id/robot_name/run_id/symbol), им логгирует движок (атрибуция логов,
	// а не базовым процессным логгером).
	BuildEngine func(ctx context.Context, facade runnerFacade, strategy engine.Strategy, symbol string, logger *zap.Logger) (engine.Engine, error)
	// Provider — общий ценовой поток (Run+Subscribe одного символа робота).
	Provider PriceStreamer
	// Factory — фабрика стратегий (task-1.5); создаёт стратегию по robot.StrategyType.
	Factory *strategyFactory
	// AccountID — бухгалтерский счёт процесса (B5: сейчас один на процесс).
	AccountID string
	// Timeframe — таймфрейм ценового стрима (прод: M1, тот же, что у движка).
	Timeframe marketdata.TimeFrame
	// Logger — базовый логгер; per-робот поля навешиваются в Start.
	Logger *zap.Logger
	// PanicCounter — паник-счётчик per-робот границы (t-26, D.11): наблюдатель Runner (recover)
	// атрибутируется robot.ID. nil → no-op.
	PanicCounter panicCounter
	// Reconcile — фоновая GetOrders-сверка символа (прод: PositionBook.ReconcileSymbol). nil → пропуск.
	// Стрим заявок счёта Runner НЕ использует вовсе (потребитель — книга, жизнь стрима = процесс);
	// здесь остаётся только символьная per-робот сходимость (converge), независимая от стрима.
	Reconcile func(ctx context.Context, robotID, accountID, symbol string) error
	// ConvergeInterval — период фоновой GetOrders-сверки. <=0 → defaultConvergeInterval.
	ConvergeInterval time.Duration
	// ShouldConverge — предикат «фоновая сверка уместна сейчас» (t-47//overnight): возвращает false вне
	// торгового окна (нпр. ночь [0,7) ч MSK, см. OvernightConvergeGate), чтобы не бить брокера GetOrders,
	// когда биржа закрыта. nil → всегда сверяемся (поведение по умолчанию/тесты/бэктесты не меняется).
	// Форма предиката — задел на переход к реальному расписанию сессий (sessionizer.InSession).
	ShouldConverge func(now time.Time) bool
}

// Runner — per-робот компоновщик (t-24, задача 3.1). Живёт в реестре активных у супервизора.
type Runner struct {
	deps RunnerDeps
	log  *zap.Logger

	// Идентичность (заполняется в Start из robot/runID; геттеры для супервизора).
	robotID string
	symbol  string
	runID   string

	// Per-run состояние.
	facade runnerFacade
	eng    engine.Engine
	errCh  <-chan error
	cancel context.CancelFunc

	// Терминация: done — единый канал завершения для супервизора; closeOnce — не более одной отправки.
	done      chan RobotTermination
	closeOnce sync.Once

	// Запись причины для наблюдателя (закрытие errCh без значения): Stop/onLost фиксируют reason,
	// наблюдатель читает при закрытии канала движка.
	termMu     sync.Mutex
	termReason TerminationReason
	termErr    error
}

// NewRunner создаёт Runner с инъекцией зависимостей. BuildFacade/BuildEngine обязательны (без них Runner
// не может собрать робота) — отсутствие фатально на этапе композиции (fail-fast, не тихий no-op).
func NewRunner(deps RunnerDeps) *Runner {
	if deps.BuildFacade == nil || deps.BuildEngine == nil {
		panic("runner: BuildFacade and BuildEngine are required")
	}
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Runner{
		deps: deps,
		log:  deps.Logger,
		done: make(chan RobotTermination, 1), // буфер 1: terminate не блокируется, пока супервизор не читает
	}
}

// Start собирает робота вокруг общего слоя и запускает движок + ценовой стрим. robot и runID — ГОТОВЫЕ
// (супервизором через RobotService.EnsureRunning и RunManager.StartRun); Runner сервисами реестра не
// пользуется. Любая ошибка шага — фатальный сбой старта: выполняется локальный rollback (cancel +
// facade.Stop), движок/стрим не остаются висеть.
func (r *Runner) Start(ctx context.Context, robot *store.Robot, runID string) (err error) {
	if robot == nil {
		return errors.New("runner: robot is nil")
	}
	if r.deps.AccountID == "" || robot.AccountID == "" || robot.AccountID != r.deps.AccountID {
		return errors.Errorf("runner: robot account %q does not match process account %q", robot.AccountID, r.deps.AccountID)
	}
	r.robotID = robot.ID
	r.symbol = robot.Symbol
	r.runID = runID
	r.log = r.deps.Logger.With(
		zap.String("robot_id", robot.ID),
		zap.String("robot_name", robot.Name),
		zap.String("run_id", runID),
		zap.String("symbol", robot.Symbol),
	)

	// Per-робот ctx: один и тот же передаётся в engine.Run и provider.Run (изоляция + снятие стрима).
	childCtx, cancel := context.WithCancel(ctx)
	r.cancel = cancel

	// Локальный teardown при любом сбое старта (cancel закрывает engine+стрим; facade.Stop — воркер).
	rollback := func() {
		cancel()
		if r.facade != nil {
			r.facade.Stop()
		}
	}
	defer func() {
		if err != nil {
			rollback()
		}
	}()

	// (1) Фасад: зафиксировать runID/exchange в сегменте книги (треб. 7/17).
	facade := r.deps.BuildFacade(robot.ID, robot.Name, r.deps.AccountID)
	facade.SetRunID(runID)
	facade.SetExchange(robot.Exchange)
	r.facade = facade

	// (2) ЛЁГКАЯ загрузка held+draft символа в сегмент (t-32 task-5.1, AC-HAPPY-RESTORE.1): БЕЗ GetOrders —
	// старт не блокируется брокером. Тяжёлое GetOrders-восстановление (Restore, opening-ветка) и сходимость
	// гейта даёт фоновая конвергенция (конец Start) + события стрима (task-5.4).
	if err = facade.LoadHeld(childCtx, robot.Symbol); err != nil {
		return errors.Wrap(err, "robot: load held positions")
	}

	// (3) Стратегия через фабрику (task-1.5): per-run контекст (robot + runID) нужен конструктору для
	// ParseConfigJSON(robot.Config) и атрибуции сигналов. Ошибка = краш старта (AC-ERR.8).
	strategy, strategyErr := r.deps.Factory.Create(StrategyType(robot.StrategyType), robot, runID)
	if strategyErr != nil {
		return errors.Wrapf(strategyErr, "robot %s: create strategy %s", robot.ID, robot.StrategyType)
	}

	// (4) Движок поверх фасада (positions) и стратегии.
	eng, engErr := r.deps.BuildEngine(childCtx, facade, strategy, robot.Symbol, r.log)
	if engErr != nil {
		return errors.Wrap(engErr, "robot: build engine")
	}
	r.eng = eng

	// (5) facade.Start (= AsyncBus.RegisterRobot) ДО engine.Run, чтобы не терять первый сигнал (AC-HAPPY.10).
	if err = facade.Start(); err != nil {
		return errors.Wrap(err, "robot: start position facade")
	}

	// (6) engine.Run (тот же childCtx) + наблюдатель Errors() НЕМЕДЛЕННО.
	errCh := eng.Run(childCtx, robot.Symbol)
	r.errCh = errCh
	go r.observe(errCh)

	// (7) Ценовой стрим: Run (childCtx, shared-владелец) + Subscribe движка. Отмена childCtx отпускает
	// владение ТОЛЬКО этого робота (releaseOwner) — стрим символа живёт, пока есть другие владельцы.
	if err = r.deps.Provider.Run(childCtx, robot.Symbol, r.deps.Timeframe, robot.ID, r.onLost); err != nil {
		// Ценовой слой отказал (в т.ч. символ в недопустимом формате) — rollback ниже снимет наше владение.
		return errors.Wrapf(err, "robot %s: run price provider for %s", robot.ID, robot.Symbol)
	}
	if err = r.deps.Provider.Subscribe(eng, robot.Symbol); err != nil {
		// Подписка не удалась: отпускаем ТОЛЬКО своё владение (Release), НЕ Stop — общий стрим символа
		// для соседних роботов не гасим (shared-stream).
		_ = r.deps.Provider.Release(childCtx, robot.Symbol)
		return errors.Wrapf(err, "robot %s: subscribe to price provider for %s", robot.ID, robot.Symbol)
	}

	// (8) Стрим заявок счёта Runner НЕ поднимает: его потребитель — PositionBook (position manager), а
	// не робот, поэтому жизнь стрима = жизнь процесса (provider.Start при композиции, Stop при остановке
	// процесса). PRIMARY конвергенции (события стрима снимают гейт reconciled по метке робота) доставляет
	// процессный OrderStreamHandler. Здесь остаётся только фоновая converge (GetOrders, шаг 9).

	// (9) Фоновая сверка некоторых аспектов (t-32 task-5.4, fallback GetOrders): периодически снимает гейт
	// reconciled у символа (первая успешная GetOrders-сверка, AC-EDGE-RESTORE.1) и восстанавливает
	// положение, если события стрима задерживаются/теряются. НЕ фатально — ошибка логируется.
	if r.deps.Reconcile != nil {
		go r.converge(childCtx)
	}

	r.log.Info("robot started")
	return nil
}

// converge — фоновая GetOrders-сверка символа (t-32 task-5.4, fallback): периодический тяжёлый
// ReconcileSymbol (RestorePositions с opening-веткой), который на успех снимает гейт reconciled и
// подтверждает фактическое состояние позиций. Работает, пока жив childCtx; стоп робота (cancel) завершает.
// Эскалации нет (в отличие от Start-пути): сбой сверки лишь логируется — конвергенция не фатальна.
func (r *Runner) converge(ctx context.Context) {
	interval := r.deps.ConvergeInterval
	if interval <= 0 {
		interval = defaultConvergeInterval
	}
	// t-42 (баг №4, task-3.2, AC-HAPPY.7): стартовый тик сдвинут детерминированным пер-роботным джиттером
	// (convergeStartJitter), чтобы многие роботы не запускали GetOrders-сверку синхронно на одной
	// временной границе. После первого тика — полный интервал между сверками.
	timer := time.NewTimer(convergeStartJitter(r.robotID, interval))
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			// t-47//overnight: вне торгового окна (биржа закрыта) фоновую сверку пропускаем — брокера
			// GetOrders не дёргаем, гейт reconciled символа не трогаем (он не ухудшается от паузы; первый
			// тик после открытия окна ре-армит его до первого сигнала дневной сессии).
			if !r.shouldConverge(time.Now()) {
				timer.Reset(interval)
				continue
			}
			if err := r.deps.Reconcile(ctx, r.robotID, r.deps.AccountID, r.symbol); err != nil {
				r.log.Warn("background convergence reconcile failed", zap.Error(err))
			}
			timer.Reset(interval)
		}
	}
}

// shouldConverge — учёт предиката внешнего окна сверки (RunnerDeps.ShouldConverge); nil → всегда true.
func (r *Runner) shouldConverge(now time.Time) bool {
	if r.deps.ShouldConverge == nil {
		return true
	}
	return r.deps.ShouldConverge(now)
}

// convergeStartJitter — детерминированный пер-роботный сдвиг стартового тика фоновой сверки
// (t-42, баг №4, task-3.2, AC-HAPPY.7): fnv32а-hash от робота по модулю интервала. Роботы с разными
// robotID получают различимые первые тики; смещение НЕ зависит от time.Now() — тест джиттера стабилен.
func convergeStartJitter(robotID string, interval time.Duration) time.Duration {
	if interval <= 0 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(robotID))
	return time.Duration(h.Sum32() % uint32(interval))
}

// Errors возвращает сырой канал ошибок движка (краш/last_day значения; закрытие без значения — стоп/lost).
func (r *Runner) Errors() <-chan error {
	return r.errCh
}

// Done возвращает канал итоговой терминации робота для супервизора (ровно одно событие, затем закрыт).
func (r *Runner) Done() <-chan RobotTermination {
	return r.done
}

// RobotID/Symbol/RunID — атрибуты для супервизора (атрибуция события терминации и реестра).
func (r *Runner) RobotID() string { return r.robotID }
func (r *Runner) Symbol() string  { return r.symbol }
func (r *Runner) RunID() string   { return r.runID }

// HealthSnapshot отдаёт хелс-снимок движка (t-26, E.16): LastProcessedAt/ErrChOpen для up/ready/staleness.
// До engine.Run — пустой снимок (движок ещё не собран).
func (r *Runner) HealthSnapshot() engine.HealthInfo {
	if r.eng == nil {
		return engine.HealthInfo{}
	}
	return r.eng.HealthSnapshot()
}

// Stop выполняет ЛОКАЛЬНЫЙ teardown робота: фиксирует reason/err и cancel() (движок + ценовой стрим).
// reason/err считываются наблюдателем, который по закрытию errCh движка отдаст супервизору итоговое
// RobotTermination. Воркер фасада (UnregisterRobot) здесь НЕ снимается намеренно — единая точка фасада-
// teardown это terminate (вызывается на ЛЮБОЙ терминации через закрытие errCh: cancel → engine.run видит
// ctx.Done → close(errChan) → observe → terminate); двойной снимок воркера из Stop и terminate создавал
// бы лишнюю конкуренцию. Завершение run/статусов здесь НЕ выполняется — это супервизор (Runner сервисами
// реестра не пользуется).
func (r *Runner) Stop(reason TerminationReason, err error) {
	r.termMu.Lock()
	r.termReason = reason
	r.termErr = err
	r.termMu.Unlock()

	if r.cancel != nil {
		r.cancel()
	}
}

// onLost — потеря ценового стрима своего символа (provider → колбэк): останавливает ТОЛЬКО своего
// робота (изоляция per-символ, AC-EDGE.13). Те же ветки teardown, что и Stop, но с reason=lost.
func (r *Runner) onLost() {
	r.log.Warn(fmt.Sprintf("price stream lost, stopping own robot %s", r.robotID))
	r.Stop(ReasonLost, nil)
}

// observe — наблюдатель за errCh движка (запущен сразу после engine.Run). Классифицирует терминацию:
//   - значение в канале: engine.BizStop (last_day) vs краш (crash);
//   - закрытие без значения: reason, записанный Stop/onLost (stopped/lost; дефолт stopped).
//
// Задача 5, п.3 (дешёвая страховка): recover здесь не теряет терминацию молча — паника наблюдателя
// логируется и пере-классифицируется как crash (иначе робот завис бы в active супервизора).
func (r *Runner) observe(errCh <-chan error) {
	defer func() {
		if rec := recover(); rec != nil {
			// t-26 (D.11/D.13): паника наблюдателя — per-робот счётчик + лог со стеком.
			if r.deps.PanicCounter != nil {
				r.deps.PanicCounter.IncRobot(r.robotID)
			}
			r.log.Error("PANIC in runner.observe",
				zap.Bool("panic", true),
				zap.String("robot_id", r.robotID),
				zap.Any("panic", rec),
				zap.ByteString("stack", debug.Stack()))
			r.terminate(ReasonCrash, fmt.Errorf("observer panic: %v", rec))
		}
	}()
	err, ok := <-errCh
	if ok {
		var biz *engine.BizStop
		if stderrors.As(err, &biz) {
			r.terminate(ReasonLastDay, err)
		} else {
			r.terminate(ReasonCrash, err)
		}
		return
	}

	r.termMu.Lock()
	reason, terr := r.termReason, r.termErr
	r.termMu.Unlock()
	if reason == "" {
		reason = ReasonStopped
	}
	r.terminate(reason, terr)
}

// terminate отправляет ровно одно итоговое событие терминации в done и закрывает его (closeOnce).
// Единая точка teardown для ЛЮБОЙ причины (stopped/crash/last_day/lost/lease_lost): перед финализацией
// отменяем ctx (гарантия снятия владения/подписки у провайдера по ctx.Done даже когда движок завершился
// сам — краш/last_day), явно отписываем движок от ценового стрима символа и снимаем воркер фасада.
// Без Unsubscribe движок остановленного робота остаётся подписчиком общего стрима (shared-stream), и его
// очередь бесконечно зовёт SendPrice на закрытый канал -> спам «prevent sending candle to closed chan».
// Без facade.Stop (UnregisterRobot) при КРАШЕ/last_day воркер AsyncBus остаётся зарегистрирован, и
// следующий авто-рестарт того же робота падает на RegisterRobot («robot … already registered», logs6)
// → двойной Start при авто-рестарте (каскад краш→рестарт→краш, см. анализ).
func (r *Runner) terminate(reason TerminationReason, err error) {
	r.closeOnce.Do(func() {
		// t-44: ОСТАНАВЛИВАЕМ очередь цен ДО cancel(). cancel() по ctx.Done синхронно доводит до
		// close(e.prices) в run(); если сначала cancel, а Unsubscribe потом — подписчик processQueue
		// ещё шлёт цену в закрываемый канал → «send on closed channel» (был в logs5). Unsubscribe
		// первым: sq.cancel() разблокирует зависшую в SendPrice отправку (ветка <-ctx.Done()), очередь
		// останавливается, и только тогда канал движка закрывается. Порядок больше не генерирует гонку.
		if r.eng != nil {
			// Ошибку игнорируем: на последнем владельце стрим мог уже быть снят (Stop(symbol)) —
			// Unsubscribe вернёт «нет активного стрима», это штатно.
			_ = r.deps.Provider.Unsubscribe(r.eng, r.symbol)
		}
		if r.cancel != nil {
			r.cancel()
		}
		// СНИМАЕМ воркер фасада (UnregisterRobot) — ЕДИНАЯ точка, после cancel, чтобы синхронное ожидание
		// in-flight воркера не задерживало стоп движка. terminate вызывается на ЛЮБОЙ терминации (закрытие
		// errCh движка после cancel → observe → terminate), поэтому исключён и пропуск на краш-пути (иначе
		// воркер AsyncBus остался бы зарегистрирован и авто-рестарт падал на RegisterRobot «already
		// registered», t-45), и двойное снятие из Stop+terminate. Синхронность (ждём завершения воркера) —
		// желаемо: рестарт не должен опередить старый воркер. Дедлока нет: позиционный воркер не
		// блокируется на движке.
		if r.facade != nil {
			r.facade.Stop()
		}
		r.done <- RobotTermination{
			RobotID: r.robotID,
			Symbol:  r.symbol,
			RunID:   r.runID,
			Reason:  reason,
			Err:     err,
		}
		close(r.done)
	})
}
