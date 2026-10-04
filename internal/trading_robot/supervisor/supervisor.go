// supervisor.go — Supervisor: control-plane жизненного цикла N роботов (t-24, задача 4.1).
//
// Управляет ЖЦ роботов БЕЗ рестарта процесса: цикл реконсиляции желаемого состояния
// (RobotState.ListRunning), подъём/останов активных Runner, классификация терминаций по reason
// (lost/last_day/crash/stopped), авто-рестарт с in-memory backoff, graceful shutdown (AC-HAPPY.8).
//
// Модель исполнения — ЕДИНСТВЕННАЯ горутина (цикл Run): все обращения к состоянию супервизора
// (active/backoffs/pending/errored) происходят в ней, поэтому гонок между reconcile/onTerm/graceful
// нет (мутексы не требуются внутри цикла). Терминации доставляются в ту же горутину через буферизованный
// termCh от per-робот наблюдателей (по одному на активный Runner), а не через общий контекст — стоп
// одного робота не трогает соседей (изоляция per-символ, AC-HAPPY.5/AC-EDGE.13).
//
// Разделение ответственности (фаза 3): Runner — teardown движка/фасада/ценового слоя (локальный),
// Supervisor — финализация ЖЦ run/статусов (RunManager.Finish, RobotService.MarkStopped/MarkError,
// AsyncBus.Close на graceful). Supervisor НЕ владеет движком/фасадом напрямую — только *Runner-интерфейсом.
package supervisor

import (
	"context"
	"runtime/debug"
	"time"

	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
)

// DefaultGracefulShutdownTimeout — единый (процессный) бюджет на graceful-дрейн ВСЕХ роботов
// (AC-HAPPY.8): параметризуется через SupervisorDeps.Graceful; здесь дефолт при 0.
const DefaultGracefulShutdownTimeout = 30 * time.Second

// DefaultReconcileInterval — период реконсиляции по умолчанию (если Interval не задан).
const DefaultReconcileInterval = 2 * time.Second

// DefaultRestartStableTTL — период стабильной работы без аварийного терма для дозаправки бюджета (t-37 R4,
// AC-HAPPY.4/AC-EDGE.1): если робот отработал T непрерывно без краха, бюджет авто-рестарта восстанавливается
// до N. Дефолт 60 минут; параметризуется через SupervisorDeps.RestartStableTTL.
const DefaultRestartStableTTL = 60 * time.Minute

// RobotRunner — per-робот поверхность, как её видит супервизор (прод: *Runner).
// Выделена для инъекции фейка в unit-тестах ЖЦ (реконсиляция/классификация/backoff/graceful).
type RobotRunner interface {
	// Start синхронно собирает и запускает одного робота (один и тот же per-робот ctx в engine.
	// Run и provider.Run). Ошибка = фaтальный сбой старта (локальный rollback внутри Runner).
	Start(ctx context.Context, robot *store.Robot, runID string) error
	// Stop — ЛОКАЛЬНЫЙ teardown робота (cancel ctx + facade.Stop); reason/err фиксируются для наблюдателя.
	Stop(reason TerminationReason, err error)
	// Done — единое итоговое событие терминации {robotID,symbol,runID,reason,err} (ровно одно, затем закрыт).
	Done() <-chan RobotTermination
	// Errors — сырой канал ошибок движка (для совместимости; супервизор использует Done для классификации).
	Errors() <-chan error
	// HealthSnapshot — хелс-снимок движка (t-26, E.16): LastProcessedAt/ErrChOpen для up/ready/staleness.
	HealthSnapshot() engine.HealthInfo
}

// RobotState — чтение желаемого состояния и запись статусов робота (прод: *RobotService).
type RobotState interface {
	ListRunning(ctx context.Context) ([]*store.Robot, error)
	MarkStopped(ctx context.Context, robotID string) error
	MarkError(ctx context.Context, robotID, message string) error
	// UpdateLastError — точечная запись причины без смены status (t-37, R6, AC-HAPPY.6/AC-ERR.2):
	// на аварийном терме с остатком бюджета desired остаётся running, а last_error отражает причину.
	UpdateLastError(ctx context.Context, robotID, message string) error
	// MarkTerminated — статус graceful-остановки ВСЕГО процесса (по сигналу). Не ручной стоп: робот
	// восстанавливается в running перезапуском рантайма (seed либо супервизор при reconcile), в отличие
	// от stopped.
	MarkTerminated(ctx context.Context, robotID string) error
	// MarkRunning — возврат желаемого состояния в running при восстановлении terminated супервизором
	// (reconcile поднимает такого робота сам и приводит статус БД в соответствие с фактом запуска).
	MarkRunning(ctx context.Context, robotID string) error
}

// RunLifecycle — жизненный цикл run'а робота (прод: *RunManager).
type RunLifecycle interface {
	StartRun(ctx context.Context, robotID, ownerInstance string, leaseTTL time.Duration, startedAt time.Time) (*store.RobotRun, error)
	MarkRunning(ctx context.Context, runID, ownerInstance string) error
	// AmIOwner подтверждает, что runID по-прежнему принадлежит ownerInstance с валидным lease
	// (t-30 req 3). Используется на путях финализации/teardown ДО Finish/Mark*: только владелец
	// живого run'а финализирует run и желаемый статус (t-30 req 4–6). Проверка ДО финализации —
	// после FinishRun статус run не live и AmIOwner у настоящего владельца дал бы false (Q5/A5).
	AmIOwner(ctx context.Context, runID, ownerInstance string) (bool, error)
	// RenewLeases продлевает lease по списку живых active run'ов; возвращает id продлённых.
	// run'ы, которые не продлились (зачищены/перезахвачены соседом), не попадают в результат.
	RenewLeases(ctx context.Context, runIDs []string, ownerInstance string, leaseTTL time.Duration) ([]string, error)
	// SweepExpiredLeases глобально зачищает живые run'ы с истёкшим lease (stuck-sweep, req 3);
	// возвращает число зачищенных.
	SweepExpiredLeases(ctx context.Context) (int64, error)
	Finish(ctx context.Context, runID string, status store.RobotRunStatus, exitReason, errorMessage *string, finishedAt time.Time) error
}

// BusCloser — закрытие общего async-слоя на graceful-дрейне (прод: *events.AsyncBus).
type BusCloser interface {
	Close(ctx context.Context, timeout time.Duration) error
}

// supervisorMetrics — control-plane метрики супервизора (t-26, треб. B.5–B.8, AC-HAPPY.3).
// Конкретная реализация — *monitoring.SupervisorMetrics; инжектируется через SupervisorDeps.
// C4-реконсиляционный счётчик (B.8) намеренно НЕ входит: супервизор его не эмиттит (точка — слой
// сигналов/фасада). nil-безопасность через nopSupervisorMetrics по умолчанию.
type supervisorMetrics interface {
	Reconcile(result string, seconds float64)
	ReconcileError()
	ResetActiveDesired()
	// ResetRetryGauges — сброс флап-gauge'ов перед пересчётом тика (t-37 R7/J.30).
	ResetRetryGauges()
	SetActive(robotID string, v int)
	SetDesiredRunning(robotID string, v int)
	StartAttempt()
	StartError(robotID, reason string)
	Stop(robotID, reason string)
	Crash(robotID, reason string)
	Restart()
	SetRestartBackoff(robotID string, seconds float64)
	// t-37 R7 (AC-HAPPY.7/EDGE.7): флап при желаемом running — робот в pending-ретрае и остаток бюджета.
	SetInRetry(robotID string, v int)
	SetRetryBudget(robotID string, v int)
	ClearRobot(robotID string)
}

// nopSupervisorMetrics — пустая реализация по умолчанию (тесты/отсутствие проводки).
type nopSupervisorMetrics struct{}

func (nopSupervisorMetrics) Reconcile(string, float64)         {}
func (nopSupervisorMetrics) ReconcileError()                   {}
func (nopSupervisorMetrics) ResetActiveDesired()               {}
func (nopSupervisorMetrics) ResetRetryGauges()                 {}
func (nopSupervisorMetrics) SetActive(string, int)             {}
func (nopSupervisorMetrics) SetDesiredRunning(string, int)     {}
func (nopSupervisorMetrics) StartAttempt()                     {}
func (nopSupervisorMetrics) StartError(string, string)         {}
func (nopSupervisorMetrics) Stop(string, string)               {}
func (nopSupervisorMetrics) Crash(string, string)              {}
func (nopSupervisorMetrics) Restart()                          {}
func (nopSupervisorMetrics) SetRestartBackoff(string, float64) {}
func (nopSupervisorMetrics) SetInRetry(string, int)            {}
func (nopSupervisorMetrics) SetRetryBudget(string, int)        {}
func (nopSupervisorMetrics) ClearRobot(string)                 {}

// panicMetrics — паник-счётчики (t-26, D.11/D.12); реализуется *monitoring.PanicMetrics. Control-plane
// паника (runSafe) атрибутируется shared-компонентом; паника forwarder'а терминации — per-робот.
type panicMetrics interface {
	IncRobot(robotID string)
	IncShared(component string)
}

// healthRegistry — общий реестр здоровья (t-26, E.14). Конкретный тип *monitoring.HealthRegistry
// (циклов импортов нет: monitoring не зависит от supervisor). Супервизор публикует per-робот сводки
// (up/ready/staleness); Process-агрегат для /readyz выставляет процесс (di/main). nil → no-op.
type healthRegistry = *monitoring.HealthRegistry

// Session — одна торговая сессия символа (узкий срез расписания, без proto-зависимости supervisor).
type Session struct {
	Type  string    // "OPEN" / "CLOSED"
	Start time.Time // начало сессии (нулевое — не задано)
	End   time.Time // конец сессии (нулевое — открытый интервал)
}

// scheduleProvider — источник торгового расписания символа (F.18). Прод-адаптер — в di (поверх
// finamclient.AssetService.GetSchedule). Вынесен в интерфейс, чтобы не тащить proto в supervisor.
type scheduleProvider interface {
	Sessions(ctx context.Context, symbol string) ([]Session, error)
}

// nopPanicMetrics — пустая реализация по умолчанию (тесты/отсутствие проводки).
type nopPanicMetrics struct{}

func (nopPanicMetrics) IncRobot(string)  {}
func (nopPanicMetrics) IncShared(string) {}

// nopScheduleProvider — расписание без сессий (nil-проводка): staleness по wall-clock, сессия не гасит.
type nopScheduleProvider struct{}

func (nopScheduleProvider) Sessions(context.Context, string) ([]Session, error) {
	return nil, nil
}

// SupervisorDeps — инъекция зависимостей супервизора (для unit-тестов на фейках и прод-проводки).
type SupervisorDeps struct {
	// AccountID — scope process registry. Production wiring always sets it; empty keeps legacy unit fixtures.
	AccountID string
	// Robots — желаемое состояние + статусы робота (прод: *RobotService).
	Robots RobotState
	// Runs — жизненный цикл run'ов (прод: *RunManager).
	Runs RunLifecycle
	// Bus — общий async-слой; Close на graceful. Может быть nil (no-op на дирейн).
	Bus BusCloser
	// NewRunner создаёт СВЕЖИЙ per-run Runner (прод: NewRunnerWithProcessDeps). Каждый (ре)старт —
	// новый экземпляр: Runner.Done закрывается после первой терминации и не переиспользуется.
	NewRunner func(robot *store.Robot) (RobotRunner, error)
	// NewBackoff создаёт свежий RestartBackoff per-робот (политика параметров из конфигурации).
	// nil → NewRestartBackoff(1s, 5m, 5).
	NewBackoff func() *RestartBackoff
	// ErroredHook — колбэк перехода робота в errored (исчерпан backoff-лимит авто-рестарта, AC-HAPPY.10).
	// Вызывается в горутине супервизора при каждом парковке робота в error; используется для внешнего
	// алертинга (почта/телеграм) и метрик (TradingRecorder.RobotErrored). Может быть nil — тогда остаётся
	// только заметный Error-лог. По аналогии с NewRunner — опциональный хук проводки.
	ErroredHook func(robotID, message string)
	// Metrics — control-plane метрики супервизора (t-26, AC-HAPPY.3). Может быть nil → nop.
	Metrics supervisorMetrics
	// Panics — паник-счётчики (t-26, D.11/D.12): runSafe → IncShared(supervisor.<step>);
	// forwarder терминации → IncRobot(robot). Может быть nil → nop.
	Panics panicMetrics
	// Health — конфиг наблюдаемости/здоровья (t-26, G.22): пороги staleness/ready, bootstrap-окно,
	// TTL кэша расписания. Может быть nil → DefaultHealthConfig.
	Health *config.HealthConfig
	// HealthRegistry — общий реестр здоровья (t-26, E.14): супервизор публикует per-робот up/ready/
	// staleness. Может быть nil → no-op.
	HealthRegistry healthRegistry // = *monitoring.HealthRegistry
	// Schedule — торговое расписание символов (t-26, F.18) для staleness «только в сессию».
	// Может быть nil → no-sessions (staleness считается по wall-clock).
	Schedule scheduleProvider
	// InstanceID — идентификатор данного рантайма (собственник lease, T-28). Пустая строка —
	// режим lease-off (тесты/бэктесты): heartbeat/sweep не вызываются (AC-HAPPY.9).
	InstanceID string
	// LeaseTTL — срок аренды run'а (T-28). Участвует в StartRun/Heartbeat (столько же в БД).
	LeaseTTL time.Duration
	// Interval — период реконсиляции (0 → DefaultReconcileInterval).
	Interval time.Duration
	// RestartStableTTL — период стабильной работы без аварийного терма для дозаправки бюджета (t-37 R4,
	// AC-HAPPY.4/AC-EDGE.1). <=0 → DefaultRestartStableTTL (60m).
	RestartStableTTL time.Duration
	// Graceful — единый бюджет graceful shutdown (0 → DefaultGracefulShutdownTimeout).
	Graceful time.Duration
	// Now — инъектируемые часы (для детерминированных тестов backoff/graceful). nil → time.Now.
	Now func() time.Time
	// After — инъектируемый таймер (для детерминированных тестов graceful-бюджета). nil → time.After.
	After func(time.Duration) <-chan time.Time
	// Logger — базовый логгер; nil → zap.NewNop().
	Logger *zap.Logger
}

// handleState — фаза активного робота в реестре супервизора.
type handleState int

const (
	// stateRunning — Runner жив (движок + ценовой слой запущены, наблюдатель активен).
	stateRunning handleState = iota
	// stateStopping — инициирован локальный teardown (Stop); ждём терминацию в termCh.
	stateStopping
)

// runnerHandle — per-робот запись реестра активных (один на живой Runner).
type runnerHandle struct {
	robotID   string
	robotName string // человеко-читаемое имя робота (атрибуция логов; независим от staleness h.robot)
	symbol    string
	runID     string
	robot     *store.Robot // последний известный робот (для авто-рестарта по backoff)
	runner    RobotRunner
	state     handleState
	startedAt time.Time // момент (ре)старта робота (для bootstrap-окна staleness, F.20, AC-EDGE.6)
}

// restartIntent — запланированный авто-рестарт робота после аварийного завершения: момент, с которого
// разрешено рестартовать (backoff-задержка), и последний известный robot (для Start на рестарте).
type restartIntent struct {
	at    time.Time
	robot *store.Robot
}

// Supervisor — control-plane жизненного цикла роботов процесса (одна горутина цикла Run).
// Единственный источник зависимостей — deps.SupervisorDeps (логгер/часы/интерфейсы); отдельных
// копируемых полей-дубликатов (log/now/after) нет — используются s.deps.Logger/Now/After.
type Supervisor struct {
	deps    SupervisorDeps
	metrics supervisorMetrics // control-plane метрики (t-26); nop по умолчанию
	panics  panicMetrics      // паник-счётчики (t-26, D.11/D.12); nop по умолчанию
	health  *sessionizer      // торговое расписание символов с кэшем (t-26, F.18/19); stall-в-сессию

	// termCh — доставка терминаций от per-робот наблюдателей в цикл Run (буферизован, чтобы
	// наблюдатель не блокировался на отправке во время graceful-выхода из цикла).
	termCh chan RobotTermination

	// Состояние (доступ только из горутины Run — гонок нет по построению).
	active    map[string]*runnerHandle   // robotID → живой handle (running/stopping)
	backoffs  map[string]*RestartBackoff // robotID → backoff (персистит через терминации)
	pending   map[string]*restartIntent  // robotID → запланированный авто-рестарт (backoff)
	errored   map[string]bool            // robotID → backoff-лимит исчерпан (AC-HAPPY.10)
	lastCrash map[string]time.Time       // robotID → момент последнего аварийного терма (t-37 R4, T-дозаправка)
	conflict  map[string]time.Time       // robotID → время последнего ErrLeaseHeld-Warn (rate-limit 30s, T-28)

	// booted — флаг развёртывания: на первом reconcile-тике логируется стартовая сводка желаемого
	// состояния (сколько и каких роботов в реестре). Защита от повтора — не диагностический шум.
	booted bool
}

// NewSupervisor создаёт Supervisor с инъекцией зависимостей. NewRunner обязателен — без него
// супервизор не может поднять робота (fail-fast на этапе композиции).
func NewSupervisor(deps SupervisorDeps) *Supervisor {
	if deps.NewRunner == nil {
		panic("supervisor: NewRunner is required")
	}
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.NewBackoff == nil {
		deps.NewBackoff = func() *RestartBackoff {
			return NewRestartBackoff(time.Second, 5*time.Minute, 5)
		}
	}
	if deps.Interval <= 0 {
		deps.Interval = DefaultReconcileInterval
	}
	if deps.Graceful <= 0 {
		deps.Graceful = DefaultGracefulShutdownTimeout
	}
	if deps.RestartStableTTL <= 0 {
		deps.RestartStableTTL = DefaultRestartStableTTL
	}
	if deps.Now == nil {
		deps.Now = time.Now
	}
	if deps.After == nil {
		deps.After = time.After
	}
	if deps.Metrics == nil {
		deps.Metrics = nopSupervisorMetrics{}
	}
	if deps.Panics == nil {
		deps.Panics = nopPanicMetrics{}
	}
	if deps.Health == nil {
		deps.Health = config.DefaultHealthConfig()
	}
	// deps.HealthRegistry может остаться nil → все публикации no-op (guard в emitHealth/Register/Clear).
	if deps.Schedule == nil {
		deps.Schedule = nopScheduleProvider{}
	}
	return &Supervisor{
		deps:      deps,
		metrics:   deps.Metrics,
		panics:    deps.Panics,
		health:    newSessionizer(deps.Schedule, deps.Health.ScheduleCacheTTL, deps.Now),
		termCh:    make(chan RobotTermination, 128),
		active:    make(map[string]*runnerHandle),
		backoffs:  make(map[string]*RestartBackoff),
		pending:   make(map[string]*restartIntent),
		errored:   make(map[string]bool),
		lastCrash: make(map[string]time.Time),
		conflict:  make(map[string]time.Time),
	}
}

// Run — единый цикл control-plane. Реконсиляция по тику Interval, обработка терминаций из termCh,
// graceful shutdown по отмене ctx (возврат после финализации всех роботов и закрытия async-слоя).
//
// Задача 5 (живучесть): шаги reconcile/onTerm выполняются через runSafe (recover на шаг). Модель —
// одна горутина цикла: без recover паника в обработке одного робота (nil-deref в стратегии/фасаде/книге)
// роняла бы ВЕСЬ процесс (всех соседей + /metrics). per-step recover превращает это в «изоляцию одного
// шага»: паника логируется со стеком, остальные роботы/тики живы, следующий тик долечивает состояние.
func (s *Supervisor) Run(ctx context.Context) error {
	// Лог развёртывания control-plane (диагностика «зависшего» запуска): показываем конфигурацию
	// процесса при подъёме — какие параметры реконсиляции/lease/graceful реально активны. Если роботы
	// желаемого состояния не поднимаются, следующий тик reconcile даст сводку по их статусам.
	s.deps.Logger.Info("supervisor: развёртывание control-plane",
		zap.String("instance_id", s.deps.InstanceID),
		zap.Duration("reconcile_interval", s.deps.Interval),
		zap.Duration("lease_ttl", s.deps.LeaseTTL),
		zap.Duration("graceful_timeout", s.deps.Graceful),
		zap.Bool("lease_enabled", s.leaseEnabled()),
	)

	ticker := time.NewTicker(s.deps.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.runSafe("reconcile", func() { s.reconcile(ctx) })
			// t-26 (E.15/16, F.21): после diff — публикация up/ready/staleness в HealthRegistry.
			s.runSafe("health", func() { s.emitHealth(ctx) })
		case term := <-s.termCh:
			s.runSafe("onTerm", func() { s.onTerm(ctx, term) })
		case <-ctx.Done():
			return s.gracefulShutdown(ctx)
		}
	}
}

// runSafe выполняет один шаг control-plane с защитой от паники (Задача 5). Паника перехватывается и
// логируется с типом и стеком; супервизор продолжает цикл. Состояние (active/backoffs/pending/errored)
// после паники может быть частично мутировано, но реконсиляция идемпотентна и на следующем тике
// пересчитает diff желаемого↔активного — это лучший best-effort для однониточного control-plane.
func (s *Supervisor) runSafe(step string, fn func()) {
	defer func() {
		if r := recover(); r != nil {
			// t-26 (D.12/D.13): паника control-plane — счётчик shared-компонента + лог со стеком.
			s.panics.IncShared("supervisor." + step)
			s.deps.Logger.Error("supervisor: panic recovered in control-plane step (robot isolation)",
				zap.Bool("panic", true),
				zap.String("step", step),
				zap.String("component", "supervisor."+step),
				zap.Any("panic", r),
				zap.ByteString("stack", debug.Stack()))
		}
	}()
	fn()
}

// reconcile — один тик: diff желаемого состояния (RobotState.ListRunning) с реестром активных.
//   - СТАРТЫ (свежие): желаемый running без активного робота → startRobot (AC-HAPPY.3/15).
//   - АВТО-РЕСТАРТ: робот с запланированным intent (pending — краш/lost/сбой старта при желаемом running)
//     рестартуется независимо от статуса в БД (MarkError оставил там error) после истечения backoff.
//     backoff-лимит (errored) → остаётся в error до вмешательства (AC-HAPPY.10).
//   - СТОПЫ: активный, желаемое которого НЕ running → Stop (AC-HAPPY.7); финализация — onTerm(stopped).
//     Явный user-стоп (stopped/pending_stop) отменяет запланированный авто-рестарт.
//
// Сбой чтения желаемого — транзиентный: warn + skip-тик (AC-ERR.7), роботы/процесс живы.
func (s *Supervisor) reconcile(ctx context.Context) {
	start := s.deps.Now()
	result := "ok"
	defer func() {
		// Control-plane (B.5, AC-HAPPY.3): каждый тик — счётчик + длительность по результату.
		s.metrics.Reconcile(result, s.deps.Now().Sub(start).Seconds())
	}()

	robots, err := s.deps.Robots.ListRunning(ctx)
	if err != nil {
		result = "error"
		s.metrics.ReconcileError() // AC-ERR.2: ошибка чтения желаемого → тик прерывается, счётчик растёт
		s.deps.Logger.Warn("reconcile: read desired state failed, skip tick", zap.Error(err))
		return
	}
	desired := make(map[string]*store.Robot, len(robots))
	for _, r := range robots {
		desired[r.ID] = r
	}

	// Лог развёртывания (первый тик): сводка желаемого состояния реестра. Полностью запускаются только
	// running-роботы; stopped/error/pending_stop возвращаются seed'ом «как есть» и НЕ поднимаются —
	// список not_up сразу показывает, кто останется пассивным и почему (диагностика «зависшего» запуска).
	if !s.booted {
		s.booted = true
		s.deps.Logger.Info("supervisor: развёртывание — сводка желаемого состояния",
			zap.Int("robots_total", len(robots)),
			zap.Int("robots_running", countStatus(robots, store.RobotStatusRunning)),
			zap.Int("robots_stopped", countStatus(robots, store.RobotStatusStopped)),
			zap.Int("robots_error", countStatus(robots, store.RobotStatusError)),
			zap.Int("robots_pending_stop", countStatus(robots, store.RobotStatusPendingStop)),
			zap.Int("robots_terminated", countStatus(robots, store.RobotStatusTerminated)),
			zap.Strings("not_up_robots", notUpRobots(robots)),
		)
		// Явные per-робот логи развёртывания: кто НЕ будет запущен и почему. СТАРТЫ реконсиляции поднимают
		// желаемое running ИЛИ terminated (восстановление перезапуском рантайма); stopped/error/pending_stop
		// уважаются (ручной стоп/ошибка) и остаются пассивными до перевода желаемого состояния в running.
		// Отдельная строка на робота — чтобы «машина не торгует» не читалось как сбой/зависание процесса.
		for _, r := range robots {
			if r.Status == store.RobotStatusRunning || r.Status == store.RobotStatusTerminated {
				continue // running активен/будет поднят; terminated восстанавливается reconcile-стартом
			}
			s.deps.Logger.Warn("supervisor: робот не запускается — желаемый статус не running",
				zap.String("robot_id", r.ID),
				zap.String("robot_name", r.Name),
				zap.String("status", string(r.Status)),
				zap.Stringp("last_error", r.LastError), // t-37 R10/AC-HAPPY.9: причина последнего краха
				zap.String("hint", "stopped/error/pending_stop не воскрешаются; для запуска переведите желаемое состояние в running через backoffice/БД"))
		}
	}

	// LEASE heartbeat + глобальный stuck-sweep в начале тика (T-28 req 3/6, AC-HAPPY.2/3/6):
	// продлеваем lease своих активных run'ов, непродлённые → Stop(ReasonLeaseLost);
	// затем зачищаем чужие истёкшие run'ы (lease-on только — req 9).
	s.heartbeat(ctx)
	s.sweepExpired(ctx)

	// СТОПЫ: активный, желаемое которого НЕ running → локальный teardown.
	for id, h := range s.active {
		if r, ok := desired[id]; ok && r.Status == store.RobotStatusRunning {
			continue
		}
		// t-30 AC-EDGE.4: если живой run'а робота принадлежит ДРУГОМУ рантайму, невладелец НЕ
		// останавливает чужой активный runner через Stop(ReasonStopped) и не доводит до MarkStopped:
		// стейл-handle снимается из active, финализацию/teardown довершает владелец (или путь lease-lost
		// heartbeat). Сбой AmIOwner трактуем консервативно (AC-ERR.5) — тоже не гасим.
		if owner, err := s.deps.Runs.AmIOwner(ctx, h.runID, s.leaseOwnerInstance()); err != nil || !owner {
			if err != nil {
				s.deps.Logger.Warn("reconcile STOP: cannot confirm run ownership, skip stopping",
					zap.String("robot_id", id), zap.String("robot_name", h.robotName), zap.String("run_id", h.runID), zap.Error(err))
			} else {
				s.deps.Logger.Warn("reconcile STOP: not the run owner, drop stale handle (no Stop(ReasonStopped))",
					zap.String("robot_id", id), zap.String("robot_name", h.robotName), zap.String("run_id", h.runID))
			}
			delete(s.active, id)
			s.metrics.ClearRobot(id)
			if s.deps.HealthRegistry != nil {
				s.deps.HealthRegistry.ClearRobot(id)
			}
			delete(s.errored, id)
			delete(s.pending, id)
			continue
		}
		if h.state != stateStopping {
			h.state = stateStopping
			h.runner.Stop(ReasonStopped, nil)
		}
		// Пользователь перевёл робота НЕ в running — авто-рестарт (intent/errored) отменяется, чтобы
		// управление из backoffice вернулось (AC-HAPPY.17/AC-ERR.9).
		delete(s.errored, id)
		delete(s.pending, id)
	}

	// Pending restart существует только пока актуальный scoped registry подтверждает UUID и разрешающий
	// статус. Удаление UUID и любой запрещающий статус отменяют intent; cached robot не авторитетен.
	for id := range s.pending {
		r, ok := desired[id]
		if !ok {
			delete(s.pending, id)
			delete(s.errored, id)
			continue
		}
		if r.Status != store.RobotStatusRunning && r.Status != store.RobotStatusTerminated {
			delete(s.pending, id)
			delete(s.errored, id)
		}
	}

	// АВТО-РЕСТАРТ (Часть B): робот с intent и истёкшим backoff → startRobot (НЕ fresh: счётчик
	// последовательных краш-рестартов не сбрасывается — иначе лимит AC-HAPPY.10 недостижим).
	for id, intent := range s.pending {
		if s.deps.Now().Before(intent.at) {
			continue // ещё откатываемся
		}
		if _, ok := s.active[id]; ok {
			continue
		}
		if s.errored[id] {
			continue
		}
		current, ok := desired[id]
		if !ok || (current.Status != store.RobotStatusRunning && current.Status != store.RobotStatusTerminated) {
			continue
		}
		s.startRobot(ctx, current, false)
	}

	// СТАРТЫ (Часть A): желаемое running (свежий подъём/повторное включение) ИЛИ terminated (восстановление
	// после процесса graceful-стопа) без активного и без intent → поднимаем. terminated при удачном старте
	// приводится обратно в running (MarkRunning в startRobot) — желаемое состояние в БД синхронизируется.
	for id, r := range desired {
		if r.Status != store.RobotStatusRunning && r.Status != store.RobotStatusTerminated {
			continue
		}
		if _, ok := s.active[id]; ok {
			continue // уже активен → стабильный тик no-op (AC-HAPPY.15, AC-EDGE.7)
		}
		if s.errored[id] {
			continue // лимит backoff → остаётся в error до вмешательства (AC-HAPPY.10)
		}
		if _, ok := s.pending[id]; ok {
			continue // авто-рестарт уже планируется (Часть B)
		}
		s.startRobot(ctx, r, true)
	}

	// Control-plane gauge'ы (B.6, AC-HAPPY.3): желаемое (ListRunning, running/terminated) против
	// фактического (active). Расхождение видно на /metrics — у desired-робота без active-ряда.
	// Сброс+пересчёт (J.30): удалённые роботы не воскрешаются, кардинальность ограничена живыми.
	s.metrics.ResetActiveDesired()
	for id, r := range desired {
		if r.Status == store.RobotStatusRunning || r.Status == store.RobotStatusTerminated {
			s.metrics.SetDesiredRunning(id, 1)
		}
	}
	for id := range s.active {
		s.metrics.SetActive(id, 1)
	}

	// t-37 R7 (AC-HAPPY.7/AC-EDGE.7): gauge флапа per-робот пересчитываются каждый тик (J.30). Reset перед
	// пересчётом (как ResetActiveDesired) стирает ВСЕ label-сеты — робот, пропавший из reестра пока в
	// pending (или удалённый из БД), не оставляет «залипший» in_retry=1 (B3). Далее: робот в pending-ретрае
	// (не парковка/errored, не активный running) → in_retry=1 и остаток бюджета (1..N); вне окна — 0/0.
	s.metrics.ResetRetryGauges()
	for id := range desired {
		s.metrics.SetInRetry(id, 0)
		s.metrics.SetRetryBudget(id, 0)
	}
	for id := range s.pending {
		if s.errored[id] {
			continue // парковка (исчерпан бюджет) — вне окна, уже сброшен в 0
		}
		remaining := s.backoffFor(id).Remaining()
		if remaining < 1 {
			remaining = 1 // в окне буквально 1..N (R7)
		}
		s.metrics.SetInRetry(id, 1)
		s.metrics.SetRetryBudget(id, remaining)
	}
}

// startRobot — подъём одного робота: RunManager.StartRun → MarkRunning (подтверждение владения) →
// NewRunner/Start → регистрация в active + наблюдатель терминации. Сбой любого шага — AC-EDGE.1/
// AC-EDGE.2: дефер-финализация через finalizeAborted (finishRun + scheduleRestart); MarkError отложен до
// исчерпания бюджета (t-37, R2/R3) — изоляция, остальные роботы продолжают. Никогда не возвращает
// «провалил реконсиляцию».
// fresh=false (авто-рестарт по backoff): счётчик последовательных краш-рестартов НЕ сбрасывается;
// fresh=true (свежий подъём из желаемого running / перезапуск процесса) — сбрасывается (AC-HAPPY.9/10).
func (s *Supervisor) startRobot(ctx context.Context, robot *store.Robot, fresh bool) {
	if robot == nil || (s.deps.AccountID != "" && robot.AccountID != s.deps.AccountID) {
		robotID, robotName, actualAccount := "", "", ""
		if robot != nil {
			robotID, robotName, actualAccount = robot.ID, robot.Name, robot.AccountID
		}
		s.deps.Logger.Error("reconcile: robot account does not match process scope; start refused",
			zap.String("reason", "owner_mismatch"), zap.String("robot_name", robotName),
			zap.String("expected_account", s.deps.AccountID), zap.String("robot_id", robotID),
			zap.String("actual_account", actualAccount))
		return
	}
	s.metrics.StartAttempt() // B.7 (AC-HAPPY.3)
	if !fresh {
		s.metrics.Restart() // авто-рестарт по backoff (B.7)
	}
	run, err := s.deps.Runs.StartRun(ctx, robot.ID, s.leaseOwnerInstance(), s.deps.LeaseTTL, s.deps.Now())
	if err != nil {
		// Конфликт владения (T-28 req 8, AC-ERR.2): робот уже держится другим живым рантаймом.
		// НЕ ошибка робота: без MarkError/backoff, rate-limited Warn (один лог в 30s на robotID,
		// часы deps.Now — AC-HAPPY.10). Робот не регистрируется в active, движок/стрим не создаются,
		// статус не пишется (t-30 AC-EDGE.11) — следующий тик повторит.
		if errors.Is(err, store.ErrLeaseHeld) {
			s.warnLeaseConflict(robot)
			return
		}
		s.deps.Logger.Error("reconcile: start run failed", zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name), zap.Error(err))
		return // run не создан — пропускаем; следующий тик повторит (StartRun идемпотентен close-stuck)
	}
	runID := run.ID

	// t-30 AC-EDGE.9/ERR.4: подтверждаем владение (started→running owner-guarded MarkRunning) ДО подъёма
	// движка/стрима — состояние «движок торгует без подтверждённого владения» исключено в принципе.
	// Промах (перезахват до подтверждения) → teardown lease_lost БЕЗ MarkError/backoff; движок ещё НЕ
	// создан, так что бесхозного торгующего движка не возникает. Робот остаётся в желаемом running для
	// следующего тика (повторный Acquire).
	if err := s.deps.Runs.MarkRunning(ctx, runID, s.leaseOwnerInstance()); err != nil {
		if errors.Is(err, trading_robot.ErrLeaseLost) {
			s.finishRun(ctx, runID, store.RobotRunCrashed, strPtr("lease_lost"), nil)
			s.deps.Logger.Warn("reconcile: run lease lost before engine start",
				zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name), zap.String("run_id", runID), zap.Error(err))
			return
		}
		// Транзиентная ошибка MarkRunning (не потеря lease): владение сохранено (run 'started' под нами,
		// live-статус для AmIOwner), статус-флип started→running просто не прошёл. Warn и продолжаем
		// подъём — робот остаётся в active (как до t-30); не фатально.
		s.deps.Logger.Warn("reconcile: mark run running failed (transient)",
			zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name), zap.String("run_id", runID), zap.Error(err))
	}

	runner, err := s.deps.NewRunner(robot)
	if err != nil {
		s.failStart(ctx, robot, runID, err)
		return
	}
	if err := runner.Start(ctx, robot, runID); err != nil {
		s.failStart(ctx, robot, runID, err)
		return
	}

	h := &runnerHandle{
		robotID:   robot.ID,
		robotName: robot.Name,
		symbol:    robot.Symbol,
		runID:     runID,
		robot:     robot,
		runner:    runner,
		state:     stateRunning,
		startedAt: s.deps.Now(),
	}
	s.active[robot.ID] = h
	// t-26 (E.14): регистрируем робота в HealthRegistry (up/ready=0 до первого emitHealth).
	if s.deps.HealthRegistry != nil {
		s.deps.HealthRegistry.RegisterRobot(robot.ID)
	}
	// Успешный старт — сброс intent и отложенного авто-рестарта. Счётчик backoff сбрасывается ТОЛЬКО
	// на свежем старте (fresh) — иначе последовательные краш-рестарты не накапливались бы к limit.
	delete(s.pending, robot.ID)
	delete(s.errored, robot.ID)
	if fresh {
		s.backoffFor(robot.ID).Reset()
		delete(s.lastCrash, robot.ID) // t-37 R4: свежий старт — новый отсчёт T-стабильности
	}

	// Наблюдатель терминации: единый источник событий для цикла Run. Задача 5, п.3: recover не даёт
	// пропасть терминации молча (потеря завершения зависла бы робота в active).
	go func(r RobotRunner, robotID string) {
		defer func() {
			if rec := recover(); rec != nil {
				// t-26 (D.11/D.13): паника forwarder'а — per-робот счётчик + лог со стеком.
				s.panics.IncRobot(robotID)
				s.deps.Logger.Error("panic in termination forwarder",
					zap.Bool("panic", true),
					zap.String("robot_id", robotID), zap.String("robot_name", robot.Name),
					zap.Any("panic", rec),
					zap.ByteString("stack", debug.Stack()))
			}
		}()
		term := <-r.Done()
		s.termCh <- term
	}(runner, robot.ID)

	// Восстановление terminated: reconcile запускает и роботов, завершившихся в terminated (процессный
	// стоп по сигналу). После успешного подъёма приводим желаемое состояние в БД обратно к running —
	// иначе статус отставал бы от факта (робот активен, а в реестре terminated).
	if robot.Status == store.RobotStatusTerminated {
		if err := s.deps.Robots.MarkRunning(ctx, robot.ID); err != nil {
			s.deps.Logger.Warn("reconcile: mark robot running failed (terminated restore)",
				zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name), zap.Error(err))
		}
	}

	s.deps.Logger.Info("robot started",
		zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name), zap.String("symbol", robot.Symbol), zap.String("run_id", runID))
}

// failStart — финализация сбоя старта: Finish(crashed) + MarkError + планирование авто-рестарта с backoff.
// Owner-guard (t-30 req 4/5, AC-EDGE.5): финализирует ТОЛЬКО владелец живого run'а. Проверка AmIOwner —
// ДО финализации (после FinishRun статус run не live и AmIOwner у настоящего владельца дал бы false, Q5/A5).
func (s *Supervisor) failStart(ctx context.Context, robot *store.Robot, runID string, err error) {
	s.metrics.StartError(robot.ID, "start_error") // B.7 (AC-HAPPY.3)
	s.deps.Logger.Error("robot start failed", zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name), zap.Error(err))
	emsg := err.Error()

	owner, oerr := s.deps.Runs.AmIOwner(ctx, runID, s.leaseOwnerInstance())
	if oerr != nil {
		// Сбой запроса владения — консервативно: не писать чужой статус/run и не ронять процесс (AC-ERR.5).
		s.deps.Logger.Warn("failStart: cannot confirm run ownership, skip finalization",
			zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name), zap.String("run_id", runID), zap.Error(oerr))
		return
	}
	if !owner {
		// run перехвачен соседом — невладелец не Finish'ит чужой run и не пишет MarkError/backoff;
		// финализацию довершает новый владелец (AC-EDGE.5).
		s.deps.Logger.Warn("failStart: not the run owner, skip finalization",
			zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name), zap.String("run_id", runID))
		return
	}

	// t-37 R2/R3: дефер-финализация через общий хелпер (finishRun + scheduleRestart). MarkError отложен —
	// пишется только в исчерпанной ветке scheduleRestart (R3, AC-HAPPY.5); при остатке бюджета last_error
	// обновляется через UpdateLastError без смены status, желаемое остаётся running (R6, AC-HAPPY.6).
	s.finalizeAborted(ctx, robot, runID, "start_error", emsg)
}

// onTerm — обработка единичной терминации робота (фаза 3, классификация терминаций):
//   - last_day/stopped — бизнес/штатный стоп → Finish(stopped)+MarkStopped, БЕЗ авто-рестарта (AC-EDGE.12);
//   - lost/crash — аварийное завершение → дефер-финализация через finalizeAborted (finishRun crashed +
//     scheduleRestart); MarkError отложен до исчерпания бюджета (t-37, R2/R3), при остатке — UpdateLastError
//     (R6/AC-HAPPY.6). Потеря цен (lost) рестартуется так же, как крах, тем же бюджетом N (AC-EDGE.12).
func (s *Supervisor) onTerm(ctx context.Context, term RobotTermination) {
	h, ok := s.active[term.RobotID]
	if !ok {
		return // уже финализирован (graceful) — идемпотентно
	}
	// Если process отменён во время onTerm, handle нужен gracefulShutdown для
	// финализации run/lease с живым контекстом. Доказанный чужой run не удерживаем.
	confirmedNonOwner := false
	defer func() {
		if ctx.Err() != nil && !confirmedNonOwner {
			return
		}
		delete(s.active, term.RobotID)
		s.metrics.ClearRobot(term.RobotID)
		if s.deps.HealthRegistry != nil {
			s.deps.HealthRegistry.ClearRobot(term.RobotID)
		}
	}()
	if ctx.Err() != nil {
		return
	}

	// Owner-guard (t-30 req 4–6, AC-EDGE.5): финализирует ТОЛЬКО владелец живого run'а. Проверка ДО
	// финализации — после FinishRun статус run не live и AmIOwner у настоящего владельца дал бы false
	// (Q5/A5). Невладелец/сбой запроса → стейл-handle снимается при возврате, финализацию run/статуса довершает
	// новый владелец (не Finish'ить чужой run и не трогать robots.status).
	owner, oerr := s.deps.Runs.AmIOwner(ctx, h.runID, s.leaseOwnerInstance())
	if oerr != nil {
		s.deps.Logger.Warn("onTerm: cannot confirm run ownership, skip finalization",
			zap.String("robot_id", term.RobotID), zap.String("robot_name", h.robotName), zap.String("run_id", h.runID), zap.Error(oerr))
		return
	}
	if !owner {
		confirmedNonOwner = true
		s.deps.Logger.Warn("onTerm: not the run owner, skip finalization (takeover)",
			zap.String("robot_id", term.RobotID), zap.String("robot_name", h.robotName), zap.String("run_id", h.runID))
		return
	}

	switch term.Reason {
	case ReasonLastDay:
		s.metrics.Stop(term.RobotID, string(term.Reason)) // B.7 (AC-HAPPY.3)
		s.finishRun(ctx, h.runID, store.RobotRunStopped, strPtr("last_day"), nil)
		if err := s.deps.Robots.MarkStopped(ctx, term.RobotID); err != nil {
			s.deps.Logger.Warn("mark robot stopped failed", zap.String("robot_id", term.RobotID), zap.String("robot_name", h.robotName), zap.Error(err))
		}
		s.backoffFor(term.RobotID).Reset()
		delete(s.pending, term.RobotID)
		delete(s.errored, term.RobotID)
		delete(s.lastCrash, term.RobotID) // t-37 R5/AC-EDGE.3: штатный стоп — сброс отсчёта T-стабильности

	case ReasonStopped:
		s.metrics.Stop(term.RobotID, string(term.Reason)) // B.7 (AC-HAPPY.3)
		s.finishRun(ctx, h.runID, store.RobotRunStopped, strPtr("stopped"), nil)
		if err := s.deps.Robots.MarkStopped(ctx, term.RobotID); err != nil {
			s.deps.Logger.Warn("mark robot stopped failed", zap.String("robot_id", term.RobotID), zap.String("robot_name", h.robotName), zap.Error(err))
		}
		s.backoffFor(term.RobotID).Reset()
		delete(s.pending, term.RobotID)
		delete(s.errored, term.RobotID)
		delete(s.lastCrash, term.RobotID) // t-37 R5/AC-EDGE.3: штатный стоп — сброс отсчёта T-стабильности

	case ReasonLost, ReasonCrash:
		// t-37 R2/R3/R6: аварийный терм → общий хелпер дефер-финализации (finishRun + scheduleRestart).
		// MarkError отложен до исчерпания бюджета (R3/AC-HAPPY.5); при остатке причина видна через
		// UpdateLastError без смены status (R6/AC-HAPPY.6). lost тратит тот же бюджет N, что и crash (G-8a).
		s.metrics.Crash(term.RobotID, string(term.Reason)) // B.7 (AC-HAPPY.3)
		emsg := errString(term.Err)
		s.finalizeAborted(ctx, h.robot, h.runID, string(term.Reason), emsg)

	case ReasonLeaseLost:
		// Потеря lease (T-28 req 6, AC-HAPPY.11, AC-EDGE.4): run зачищен/перезахвачен соседом.
		// Finish(crashed, lease_lost) БЕЗ MarkError и БЕЗ backoff — иначе промахнувшийся владелец
		// перевёл бы robots.status=error в общей БД и новый владелец остановил бы только что забранного
		// робота (кросс-рантайм-интерференция). Робот остаётся desired running — следующий тик повторит
		// Acquire (режим «запасной владелец», способность take-over сохраняется).
		s.finishRun(ctx, h.runID, store.RobotRunCrashed, strPtr("lease_lost"), nil)
		delete(s.pending, term.RobotID)
		delete(s.errored, term.RobotID)
	}

	s.deps.Logger.Info("robot terminated",
		zap.String("robot_id", term.RobotID),
		zap.String("robot_name", h.robotName),
		zap.String("run_id", h.runID),
		zap.String("reason", string(term.Reason)),
		zap.Error(term.Err))
}

// finalizeAborted — общий хелпер дефер-финализации аварийного терма (t-37, R2/R3/R6): финализирует run как
// crashed и планирует авто-рестарт по backoff через scheduleRestart. ОБЩИЙ путь для onTerm (crash/lost) и
// failStart (AC-HAPPY.1/2/3, AC-EDGE.2). MarkError здесь НЕ вызывается: он отложен и пишется ТОЛЬКО в
// исчерпанной ветке scheduleRestart (R3/AC-HAPPY.5); при остатке бюджета причина попадает в last_error через
// UpdateLastError без смены status (R6/AC-HAPPY.6). Owner-guard (AmIOwner) выполняется в вызывающем ДО этого
// хелпера (t-30, AC-ERR.3).
func (s *Supervisor) finalizeAborted(ctx context.Context, robot *store.Robot, runID, reason, emsg string) {
	s.finishRun(ctx, runID, store.RobotRunCrashed, strPtr(reason), &emsg)
	s.scheduleRestart(ctx, robot, emsg)
}

// scheduleRestart — планирование авто-рестарта аварийно завершённого робота (t-37): next backoff-задержка
// (pending[robotID] c intent), дефер MarkError и дозаправка бюджета по T-стабильности.
//
// Возвращает true, если рестарт запланирован (остаток бюджета), false — при терминальной парковке (errored).
// При остатке бюджета: last_error обновляется через UpdateLastError (MarkError ДЕФЕР, желаемое остаётся
// running — корень бага, R2/R6); при исчерпании N — MarkError с реальной причиной + errored + ErroredHook
// + авто-рестарт прекращается (R3, AC-HAPPY.5 — поведение ≈ старое при limit, AC-EDGE.5 для N=0).
func (s *Supervisor) scheduleRestart(ctx context.Context, robot *store.Robot, emsg string) bool {
	robotID := robot.ID
	now := s.deps.Now()

	// T-дозаправка (t-37 R4, AC-HAPPY.4/AC-EDGE.1): если с последнего аварийного терма робот стабильно
	// отработал >= RestartStableTTL, бюджет восстанавливается до N (сброс consecutive; шаг не трогаем).
	// Guard RestartStableTTL > 0 — защита от некорректно проинициализированных deps (B5): TTL<=0 не даёт
	// дозаправку (недеградирует до «заправка на каждом терме»).
	if s.deps.RestartStableTTL > 0 {
		if last, ok := s.lastCrash[robotID]; ok && now.Sub(last) >= s.deps.RestartStableTTL {
			s.backoffFor(robotID).ResetConsecutive()
		}
	}
	s.lastCrash[robotID] = now
	s.lastCrash[robotID] = now

	b := s.backoffFor(robotID)
	delay, allow := b.Next()
	if !allow {
		// Терминальная парковка (t-37 R3, AC-HAPPY.5): перенос MarkError сюда из onTerm/failStart — только
		// при исчерпании N, с реальной причиной последней неудачи. Авто-рестарт прекращается.
		if merr := s.deps.Robots.MarkError(ctx, robotID, emsg); merr != nil {
			s.deps.Logger.Warn("mark robot error failed",
				zap.String("robot_id", robotID), zap.String("robot_name", robot.Name), zap.Error(merr))
		}
		s.errored[robotID] = true
		delete(s.pending, robotID)
		s.metrics.SetRestartBackoff(robotID, 0) // лимит исчерпан: обратного отсчёта нет (B.7)
		// Заметный переход (Задача 3): errored — тупик без повторного упоминания в логах (только один
		// Warn раньше). Error-лог + ErroredHook (метрика на /metrics + внешний алертинг) делают состояние
		// видимым.
		msg := "robot auto-restart limit reached: parked in error (errored), manual/backoffice action required"
		s.deps.Logger.Error(msg,
			zap.String("robot_id", robotID), zap.String("robot_name", robot.Name),
			zap.Int("consecutive", b.Consecutive()),
		)
		if s.deps.ErroredHook != nil {
			s.deps.ErroredHook(robotID, msg)
		}
		return false
	}

	// Остаток бюджета: MarkError ДЕФЕР. Причина краха видна через UpdateLastError (без смены status — R6,
	// AC-HAPPY.6/AC-ERR.2); желаемое остаётся running, reconcile-STOP'у нечего гасить (R9).
	if err := s.deps.Robots.UpdateLastError(ctx, robotID, emsg); err != nil {
		s.deps.Logger.Warn("update robot last_error failed",
			zap.String("robot_id", robotID), zap.String("robot_name", robot.Name), zap.Error(err))
	}
	s.pending[robotID] = &restartIntent{at: now.Add(delay), robot: robot}
	s.metrics.SetRestartBackoff(robotID, delay.Seconds()) // текущая backoff-задержка (B.7, AC-HAPPY.3)
	s.deps.Logger.Info("robot auto-restart scheduled",
		zap.String("robot_id", robotID), zap.String("robot_name", robot.Name), zap.Duration("backoff", delay))
	return true
}

// gracefulShutdown — штатный процессный стоп (AC-HAPPY.8): cancel-эквивалент всех активных роботов
// (Stop → локальный teardown), ожидание завершения всех в пределах ЕДИНОГО бюджета Graceful, финализация
// каждого как stopped, затем asyncBus.Close(остаток бюджета). Превышение бюджета — принудительный выход.
//
// ctx здесь УЖЕ отменён (graceful запускается по ctx.Done() в Run). Финализация run/статусов идёт в БД:
// на отменённом контексте ExecContext падает с context canceled, lease живых run'ов не релизится
// (lease_until остаётся в будущем) и после перезапуска процесса роботы до истечения TTL простаивают
// с ErrLeaseHeld («robot run held by another instance»). fctx снимает отмену, СОХРАНЯЯ значения ctx
// (GetTx в store читает транзакцию из значений — context.Background() здесь нельзя).
func (s *Supervisor) gracefulShutdown(ctx context.Context) error {
	fctx := context.WithoutCancel(ctx)

	s.deps.Logger.Info("graceful shutdown: stopping robots",
		zap.Int("active_robots", len(s.active)))
	handles := make([]*runnerHandle, 0, len(s.active))
	for _, h := range s.active {
		if h.state != stateStopping {
			h.state = stateStopping
			h.runner.Stop(ReasonStopped, nil)
		}
		handles = append(handles, h)
	}

	deadline := s.deps.Now().Add(s.deps.Graceful)
	finalized := make(map[*runnerHandle]bool, len(handles))
drain:
	for _, h := range handles {
		delete(s.active, h.robotID)
		s.metrics.ClearRobot(h.robotID)
		if s.deps.HealthRegistry != nil {
			s.deps.HealthRegistry.ClearRobot(h.robotID)
		}
		remaining := deadline.Sub(s.deps.Now())
		if remaining <= 0 {
			s.deps.Logger.Warn("graceful shutdown timeout exceeded, forcing exit",
				zap.String("robot_id", h.robotID), zap.String("robot_name", h.robotName))
			break drain
		}
		select {
		case <-h.runner.Done():
			finalized[h] = true
			// Локальный teardown done — финализируем run как штатный стоп, а робота в terminated:
			// статус ПРОЦЕССНОГО стопа (graceful по сигналу), который при перезапуске рантайма будет
			// восстановлен в running (seed) — в отличие от ручного stopped (не воскрешается).
			s.finishRun(fctx, h.runID, store.RobotRunStopped, strPtr("stopped"), nil)
			if err := s.deps.Robots.MarkTerminated(fctx, h.robotID); err != nil {
				s.deps.Logger.Warn("mark robot terminated failed", zap.String("robot_id", h.robotID), zap.String("robot_name", h.robotName), zap.Error(err))
			}
		case <-s.deps.After(remaining):
			s.deps.Logger.Warn("graceful shutdown timeout exceeded, forcing exit",
				zap.String("robot_id", h.robotID), zap.String("robot_name", h.robotName))
			break drain
		}
	}

	// Роботы, не уложившиеся в бюджет (и все после break drain): процесс всё равно выходит — финализируем
	// run как crashed/shutdown_timeout. FinishRun сбрасывает lease_until в NULL, поэтому следующий инстанс
	// захватывает робота сразу (AcquireRun шаг 1 зачищает NULL/истёкший lease), а не ждёт истечения TTL.
	// Восстановление in-flight состояния — Restore на следующем старте (AC-ERR.6); статус робота не меняем
	// — желаемое running остаётся, рестарт подхватит его.
	for _, h := range handles {
		if !finalized[h] {
			s.finishRun(fctx, h.runID, store.RobotRunCrashed, strPtr("shutdown_timeout"), nil)
		}
	}

	// Наблюдатели могли отправить терминации в termCh — сбрасываем (буфер, не блокируемся).
	for {
		select {
		case <-s.termCh:
		default:
			goto drainDone
		}
	}
drainDone:

	if s.deps.Bus != nil {
		// fctx (не отменённый ctx): WithTimeout от отменённого родителя стреляет мгновенно —
		// дрейн шины оборвался бы сразу, не доиграв in-flight сигналы.
		if err := s.deps.Bus.Close(fctx, s.deps.Graceful); err != nil {
			s.deps.Logger.Warn("async bus close on shutdown failed", zap.Error(err))
		}
	}
	s.deps.Logger.Info("graceful shutdown complete",
		zap.Int("finalized_robots", len(finalized)),
		zap.Int("active_robots_remaining", len(s.active)))
	return nil
}

// finishRun — обёртка финализации run'а (лог при сбое, не фатально).
func (s *Supervisor) finishRun(ctx context.Context, runID string, status store.RobotRunStatus, exitReason, errorMessage *string) {
	if runID == "" {
		return
	}
	if err := s.deps.Runs.Finish(ctx, runID, status, exitReason, errorMessage, s.deps.Now()); err != nil {
		s.deps.Logger.Warn("finish run failed", zap.String("run_id", runID), zap.Error(err))
	}
}

// leaseOwnerInstance возвращает InstanceID текущего рантайма (владелец lease, T-28).
// Пустая строка = lease-off режим (тесты/бэктесты).
// countStatus — число роботов в списке с заданным статусом (для сводки развёртывания).
func countStatus(robots []*store.Robot, status store.RobotStatus) int {
	n := 0
	for _, r := range robots {
		if r.Status == status {
			n++
		}
	}
	return n
}

// notUpRobots — имена роботов, которые сейчас НЕ будут запущены (невосстанавливаемый статус): running и
// terminated (восстанавливается reconcile-стартом) исключаются; остаются только stopped/error/pending_stop,
// которые seed вернул «как есть» ввиду уважения ручного стопа (EnsureRunning). Формат "name=status".
func notUpRobots(robots []*store.Robot) []string {
	var notUp []string
	for _, r := range robots {
		if r.Status == store.RobotStatusRunning || r.Status == store.RobotStatusTerminated {
			continue
		}
		notUp = append(notUp, r.Name+"="+string(r.Status))
	}
	return notUp
}

func (s *Supervisor) leaseOwnerInstance() string {
	return s.deps.InstanceID
}

// leaseEnabled — включён ли lease-режим (непустой InstanceID). Если нет — heartbeat/sweep
// не вызываются (AC-HAPPY.9, req 9).
func (s *Supervisor) leaseEnabled() bool {
	return s.deps.InstanceID != ""
}

// warnLeaseConflict — rate-limited Warn о конфликте владения (ErrLeaseHeld, T-28 req 8, AC-HAPPY.10):
// один лог в 30s на robotID. Источник времени — deps.Now (детерминированные фейковые часы тестов).
func (s *Supervisor) warnLeaseConflict(robot *store.Robot) {
	robotID := robot.ID
	now := s.deps.Now()
	if last, ok := s.conflict[robotID]; ok && now.Sub(last) < 30*time.Second {
		return // ещё не прошло 30s с последнего лога
	}
	s.conflict[robotID] = now
	s.deps.Logger.Warn("robot run held by another instance, retrying next tick",
		zap.String("robot_id", robotID), zap.String("robot_name", robot.Name))
}

// heartbeat — продление lease всех своих активных run'ов один раз в начале тика (T-28 req 6,
// AC-HAPPY.2/6). run'ы, которые не продлились (зачищены соседом по истечении lease), перестают
// считаться нашими → Stop(ReasonLeaseLost) → onTerm финализирует как lease_lost БЕЗ MarkError/backoff.
// Ошибка продления — транзиентная: Warn + тик продолжается (AC-ERR.4), активные не трогаются.
func (s *Supervisor) heartbeat(ctx context.Context) {
	if !s.leaseEnabled() {
		return
	}
	ids := make([]string, 0, len(s.active))
	for _, h := range s.active {
		ids = append(ids, h.runID)
	}
	if len(ids) == 0 {
		return
	}
	renewed, err := s.deps.Runs.RenewLeases(ctx, ids, s.deps.InstanceID, s.deps.LeaseTTL)
	if err != nil {
		s.deps.Logger.Warn("heartbeat: renew leases failed, skip tick", zap.Error(err))
		return
	}
	renewedSet := make(map[string]struct{}, len(renewed))
	for _, id := range renewed {
		renewedSet[id] = struct{}{}
	}
	for _, h := range s.active {
		if h.state == stateStopping {
			continue // уже в teardown — не трогаем (финализируется своим ходом)
		}
		if _, ok := renewedSet[h.runID]; !ok {
			// Lease не продлился (зачищен/перезахвачен соседом) — lease lost.
			h.state = stateStopping
			h.runner.Stop(ReasonLeaseLost, trading_robot.ErrLeaseLost)
		}
	}
}

// sweepExpired — глобальная зачистка orphaned живых run'ов с истёкшим lease (T-28 req 3, AC-HAPPY.3).
// Вызывается в начале тика при lease-on. Зачищенные run'ы здесь не наши (мы их и так renew'им
// heartbeat'ом выше — непродлённые уже получили Stop).
func (s *Supervisor) sweepExpired(ctx context.Context) {
	if !s.leaseEnabled() {
		return
	}
	if _, err := s.deps.Runs.SweepExpiredLeases(ctx); err != nil {
		s.deps.Logger.Warn("sweep: expired leases sweep failed, skip", zap.Error(err))
	}
}

// backoffFor возвращает пер-робот backoff (ленивое создание; переживает терминации робота).
func (s *Supervisor) backoffFor(robotID string) *RestartBackoff {
	if b, ok := s.backoffs[robotID]; ok {
		return b
	}
	b := s.deps.NewBackoff()
	s.backoffs[robotID] = b
	return b
}

// strPtr возвращает указатель на строку (для *string-аргументов Finish).
func strPtr(s string) *string { return &s }

// errString — безопасное строковое представление ошибки.
func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
