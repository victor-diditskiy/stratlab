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
//	  SetRunID/SetExchange (фасад/сегмент) → Restore → стратегия (фабрика, task-1.5) →
//	  BuildEngine (обёртка engine.New) → facade.Start (= RegisterRobot, ДО engine.Run, AC-HAPPY.10) →
//	  engine.Run (один и тот же childCtx, что и у provider.Run) → наблюдатель Errors() НЕМЕДЛЕННО →
//	  provider.Run + Subscribe (снятие стрима по отмене childCtx, AC-EDGE.10/13).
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
	"runtime/debug"
	"sync"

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
	ReasonStopped    TerminationReason = "stopped"
	ReasonLost       TerminationReason = "lost"
	ReasonCrash      TerminationReason = "crash"
	ReasonLastDay    TerminationReason = "last_day"
	ReasonLeaseLost  TerminationReason = "lease_lost"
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
	Run(ctx context.Context, symbol string, timeframe marketdata.TimeFrame, onLost func()) error
	Subscribe(subscriber provider.RealtimePriceSubscriber, symbol string) error
	Release(ctx context.Context, symbol string) error
	Stop(symbols ...string) error
}

// RunnerDeps — инъекция композиционных зависимостей Runner (для юнит-тестов на фейках и прод-проводки).
type RunnerDeps struct {
	// BuildFacade создаёт фасад позиций робота (прод: position.NewRobotPositionFacade(...)).
	BuildFacade func(robotID, accountID string) runnerFacade
	// BuildEngine строит движок поверх фасада и стратегии (прод: обёртка над engine.New(...)).
	BuildEngine func(ctx context.Context, facade runnerFacade, strategy engine.Strategy, symbol string) (engine.Engine, error)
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
	r.robotID = robot.ID
	r.symbol = robot.Symbol
	r.runID = runID
	r.log = r.deps.Logger.With(
		zap.String("robot_id", robot.ID),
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
	facade := r.deps.BuildFacade(robot.ID, r.deps.AccountID)
	facade.SetRunID(runID)
	facade.SetExchange(robot.Exchange)
	r.facade = facade

	// (2) Restore позиций робота в сегмент (треб. 10/17) — до запуска движка.
	if err = facade.Restore(childCtx, robot.Symbol); err != nil {
		return errors.Wrap(err, "robot: restore positions")
	}

	// (3) Стратегия через фабрику (task-1.5): per-run контекст (robot + runID) нужен конструктору для
	// ParseConfigJSON(robot.Config) и атрибуции сигналов. Ошибка = краш старта (AC-ERR.8).
	strategy, strategyErr := r.deps.Factory.Create(StrategyType(robot.StrategyType), robot, runID)
	if strategyErr != nil {
		return errors.Wrapf(strategyErr, "robot %s: create strategy %s", robot.ID, robot.StrategyType)
	}

	// (4) Движок поверх фасада (positions) и стратегии.
	eng, engErr := r.deps.BuildEngine(childCtx, facade, strategy, robot.Symbol)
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
	if err = r.deps.Provider.Run(childCtx, robot.Symbol, r.deps.Timeframe, r.onLost); err != nil {
		// Ценовой слой отказал (в т.ч. символ в недопустимом формате) — rollback ниже снимет наше владение.
		return errors.Wrapf(err, "robot %s: run price provider for %s", robot.ID, robot.Symbol)
	}
	if err = r.deps.Provider.Subscribe(eng, robot.Symbol); err != nil {
		// Подписка не удалась: отпускаем ТОЛЬКО своё владение (Release), НЕ Stop — общий стрим символа
		// для соседних роботов не гасим (shared-stream).
		_ = r.deps.Provider.Release(childCtx, robot.Symbol)
		return errors.Wrapf(err, "robot %s: subscribe to price provider for %s", robot.ID, robot.Symbol)
	}

	r.log.Info("robot started")
	return nil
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

// Stop выполняет ЛОКАЛЬНЫЙ teardown робота: cancel() (движок + ценовой стрим) + facade.Stop()
// (UnregisterRobot, воркер робота останавливается). reason/err фиксируются для наблюдателя, который
// по закрытию errCh движка отдаст супервизору итоговое RobotTermination. Завершение run/статусов здесь
// НЕ выполняется — это супервизор (Runner сервисами реестра не пользуется).
func (r *Runner) Stop(reason TerminationReason, err error) {
	r.termMu.Lock()
	r.termReason = reason
	r.termErr = err
	r.termMu.Unlock()

	if r.cancel != nil {
		r.cancel()
	}
	if r.facade != nil {
		r.facade.Stop()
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
			r.log.Error("PANIC in runner.observe",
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
func (r *Runner) terminate(reason TerminationReason, err error) {
	r.closeOnce.Do(func() {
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
