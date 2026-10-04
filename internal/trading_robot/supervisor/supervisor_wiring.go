// supervisor_wiring.go — стандартная (прод) проводка Supervisor из конкретных процессных зависимостей.
//
// Инкапсулирует инжекцию RobotState/RunLifecycle/BusCloser/NewRunner поверх реальных RobotService,
// RunManager, AsyncBus и RunnerProcessDeps (NewRunnerWithProcessDeps). Вызывается при композиции
// процесса (Bootstrap, задача 5.1). Unit-тесты супервизора используют SupervisorDeps напрямую с фейками —
// здесь только prod-wiring.

package supervisor

import (
	"time"

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
)

// NewSupervisorWithProcessDeps собирает Supervisor со стандартной проводкой из конкретных процессных
// зависимостей. cfg — supervisor-конфиг (interval_reconcile + backoff + lease_ttl); instanceID —
// идентификатор данного рантайма (Intent.T-28): проводка в SupervisorDeps.InstanceID (пустая = lease-off);
// graceful — единый (процессный) бюджет graceful shutdown (R4.16, AC-HAPPY.8), обычно
// config.GracefulShutdownTimeout.
func NewSupervisorWithProcessDeps(
	cfg *config.SupervisorConfig,
	service *trading_robot.RobotService,
	runs *trading_robot.RunManager,
	bus *events.AsyncBus,
	pd RunnerProcessDeps,
	graceful time.Duration,
	logger *zap.Logger,
	instanceID string,
	metrics supervisorMetrics, // t-26: control-plane метрики супервизора (nil → nop)
	healthCfg *config.HealthConfig, // t-26: конфиг здоровья (nil → дефолт)
	healthReg healthRegistry, // t-26: общий реестр здоровья (nil → nop)
	schedule scheduleProvider, // t-26: торговое расписание (nil → no-sessions)
) *Supervisor {
	return NewSupervisor(SupervisorDeps{
		AccountID:      pd.AccountID,
		Robots:         service,
		Runs:           runs,
		Bus:            bus,
		Metrics:        metrics,
		Panics:         pd.Panics, // t-26 (D.12): общий паник-счётчик супервизора (runSafe/forwarder)
		Health:         healthCfg, // t-26 (G.22): staleness/ready-пороги, bootstrap-окно, TTL расписания
		HealthRegistry: healthReg, // t-26 (E.14): публикация up/ready/staleness
		Schedule:       schedule,  // t-26 (F.18): сессии символа
		NewRunner: func(robot *store.Robot) (RobotRunner, error) {
			return NewRunnerWithProcessDeps(pd), nil
		},
		NewBackoff: func() *RestartBackoff {
			return NewRestartBackoff(cfg.RestartBackoffStep, cfg.RestartBackoffMax, cfg.RestartBackoffLimit)
		},
		// ErroredHook (Задача 3): переход робота в errored → метрика на /metrics (TradingRecorder) и лог
		// уже на Error в scheduleRestart. Сюда же подключается внешний алертинг (почта/телеграм) при
		// необходимости; nil-безопасность гарантирует SupervisorDeps.
		ErroredHook: func(robotID, _ string) {
			if pd.Recorder != nil {
				pd.Recorder.RobotErrored(robotID)
			}
		},
		Interval:         cfg.IntervalReconcile,
		RestartStableTTL: cfg.RestartStableTTL, // t-37 R4/AC-HAPPY.4: T-дозаправка бюджета
		Graceful:         graceful,
		Logger:           logger,
		InstanceID:       instanceID,
		LeaseTTL:         cfg.LeaseTTL,
	})
}

// проверим, что конкретные процессные типы реализуют интерфейсы супервизора (compile-time безопасность).
var (
	_ RobotState   = (*trading_robot.RobotService)(nil)
	_ RunLifecycle = (*trading_robot.RunManager)(nil)
	_ BusCloser    = (*events.AsyncBus)(nil)
)
