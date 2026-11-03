// runner_wiring.go — стандартная (прод) проводка Runner из конкретных процессных зависимостей.
//
// Инкапсулирует замыкания BuildFacade/BuildEngine поверх реальных position.NewRobotPositionFacade и
// engine.New. Вызывается при композиции процесса (Bootstrap/Supervisor, задача 4.1). Unit-тесты Runner
// используют RunnerDeps напрямую с фейками — здесь только prod-wiring.

package supervisor

import (
	"context"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/strategies/futures/universal_classic"
)

// Executor — размещатель заявок, вызываемый воркером фасада inline (реализует *executor.Executor).
// PlaceRetry (t-43, T-3): повторное размещение близ без RequestID-дедупа для retry-петли фасада.
type Executor interface {
	Place(ctx context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error)
	PlaceRetry(ctx context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error)
}

// RunnerProcessDeps — конкретные процессные (общие) зависимости для проводки одного процесса.
type RunnerProcessDeps struct {
	Book       *position.PositionBook
	Bus        *events.AsyncBus
	Exec       Executor
	Provider   *provider.RealtimePriceCandleProvider
	Securities *store.SecuritiesStore
	Asset      finamclient.AssetService
	Latest     finamclient.LatestCandlesProvider
	AccountID  string
	Timeframe  marketdata.TimeFrame
	Logger     *zap.Logger
	// Recorder — общий TradingRecorder (R6.26, обратная совместимость метрик; AC-HAPPY.13).
	// Задаётся на каждый per-робот фасад (signals_*, position_restore_duration); Executor/AsyncBus
	// получают его на уровне процесса. Может быть nil (no-op метрики).
	Recorder *monitoring.TradingRecorder
	// Panics — общий паник-счётчик (t-26, D.11/D.12): атрибуция per-робот (движок/наблюдатель) и
	// shared (control-plane). Может быть nil (no-op метрики).
	Panics *monitoring.PanicMetrics
	// Стрим заявок счёта в RunnerProcessDeps отсутствует намеренно (t-32): его потребитель — PositionBook,
	// жизнь стрима = жизнь процесса (provider.Start/Stop при композиции/остановке, см. BuildRobotProcess).
	// Runner здесь лишь фоновая символьная сверка (ConvergeInterval).
	ConvergeInterval time.Duration
}

// NewRunnerWithProcessDeps собирает Runner со стандартной проводкой из конкретных процессных
// зависимостей (Bootstrap передаёт их из общего слоя). Каждый вызов создаёт независимый Runner
// (фабрика фасадов/движков — замыкания на общий слой; стратегии создаются через свежую фабрику).
func NewRunnerWithProcessDeps(pd RunnerProcessDeps) *Runner {
	deps := RunnerDeps{
		BuildFacade: func(robotID, robotName, accountID string) runnerFacade {
			fac := position.NewRobotPositionFacade(pd.Book, pd.Bus, pd.Exec, robotID, robotName, accountID, pd.Logger)
			if pd.Recorder != nil {
				fac.SetMetricsRecorder(pd.Recorder)
			}
			return fac
		},
		BuildEngine: func(_ context.Context, facade runnerFacade, strategy engine.Strategy, _ string, logger *zap.Logger) (engine.Engine, error) {
			pm, ok := facade.(*position.RobotPositionFacade)
			if !ok {
				return nil, errors.New("runner: facade must be *position.RobotPositionFacade for engine.New")
			}
			// Движок логгирует per-run логгером (robot_id/run_id/symbol), а не базовым процессным.
			eng, err := engine.New(pd.Securities, pd.Asset, pd.Latest, strategy, pm, logger)
			if err != nil {
				return nil, err
			}
			// t-26 (D.11): паник-счётчик per-робот движка атрибутируется robotID фасада.
			eng.SetPanicMetrics(pd.Panics, pm.RobotID())
			return eng, nil
		},
		Provider:         pd.Provider,
		Factory:          wireStrategyFactory(pd),
		AccountID:        pd.AccountID,
		Timeframe:        pd.Timeframe,
		Logger:           pd.Logger,
		PanicCounter:     pd.Panics,
		Reconcile:        pd.Book.ReconcileSymbol, // фоновый GetOrders-fallback, без эскалации
		ConvergeInterval: pd.ConvergeInterval,
		// t-47//overnight: фоновая сверка пропускается вне торгового окна 00:00–07:00 MSK (не бить
		// брокера, когда биржа закрыта). Задел: заменить на обёртку над sessionizer.InSession при
		// переходе на реальное расписание сессий.
		ShouldConverge: OvernightConvergeGate(),
	}
	return NewRunner(deps)
}

// wireStrategyFactory собирает фабрику стратегий со стандартной прод-проводкой: регистрирует
// FuturesUniversalClassic реальным конструктором поверх общих процессных зависимостей (bus/securities/
// assets) и per-run robot/runID. Разбирает robot.Config (robots.config JSONB → FuturesUniversalClassicConfig)
// через trading_robot.ParseConfigJSON и валидирует его перед созданием. Каждый вызов создаёт свежую
// фабрику (per-robot/рестарт); unknown-тип из конфига — ошибка Create (AC-ERR.8).
func wireStrategyFactory(pd RunnerProcessDeps) *strategyFactory {
	f := newStrategyFactory()
	if err := f.Register(StrategyFuturesUniversalClassic, func(robot *store.Robot, runID string) (engine.Strategy, error) {
		cfg, err := trading_robot.ParseConfigJSON(robot.Config)
		if err != nil {
			return nil, errors.Wrapf(err, "robot %s: parse strategy config", robot.ID)
		}
		if err := cfg.Validate(); err != nil {
			return nil, errors.Wrapf(err, "robot %s: invalid strategy config", robot.ID)
		}
		strategy, err := universal_classic.NewFuturesUniversalClassic(pd.Bus, pd.Securities, pd.Asset, cfg, robot.ID, robot.Name, runID, pd.Logger)
		if err != nil {
			return nil, errors.Wrapf(err, "robot %s: create FuturesUniversalClassic", robot.ID)
		}
		return strategy, nil
	}); err != nil {
		// Реестр пуст — регистрация единственного типа не может конфликтовать; ошибка здесь сигналит о
		// логической ошибке проводки (fail-fast на композиции, не тихий no-op).
		panic("runner: register FuturesUniversalClassic: " + err.Error())
	}
	return f
}
