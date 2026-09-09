// runner_wiring.go — стандартная (прод) проводка Runner из конкретных процессных зависимостей.
//
// Инкапсулирует замыкания BuildFacade/BuildEngine поверх реальных position.NewRobotPositionFacade и
// engine.New. Вызывается при композиции процесса (Bootstrap/Supervisor, задача 4.1). Unit-тесты Runner
// используют RunnerDeps напрямую с фейками — здесь только prod-wiring.

package supervisor

import (
	"context"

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
type Executor interface {
	Place(ctx context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error)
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
}

// NewRunnerWithProcessDeps собирает Runner со стандартной проводкой из конкретных процессных
// зависимостей (Bootstrap передаёт их из общего слоя). Каждый вызов создаёт независимый Runner
// (фабрика фасадов/движков — замыкания на общий слой; стратегии создаются через свежую фабрику).
func NewRunnerWithProcessDeps(pd RunnerProcessDeps) *Runner {
	deps := RunnerDeps{
		BuildFacade: func(robotID, accountID string) runnerFacade {
			fac := position.NewRobotPositionFacade(pd.Book, pd.Bus, pd.Exec, robotID, accountID, pd.Logger)
			if pd.Recorder != nil {
				fac.SetMetricsRecorder(pd.Recorder)
			}
			return fac
		},
		BuildEngine: func(_ context.Context, facade runnerFacade, strategy engine.Strategy, _ string) (engine.Engine, error) {
			pm, ok := facade.(*position.RobotPositionFacade)
			if !ok {
				return nil, errors.New("runner: facade must be *position.RobotPositionFacade for engine.New")
			}
			return engine.New(pd.Securities, pd.Asset, pd.Latest, strategy, pm, pd.Logger)
		},
		Provider:  pd.Provider,
		Factory:   wireStrategyFactory(pd),
		AccountID: pd.AccountID,
		Timeframe: pd.Timeframe,
		Logger:    pd.Logger,
	}
	return NewRunner(deps)
}

// wireStrategyFactory собирает фабрику стратегий со стандартной прод-проводкой: регистрирует
// FuturesUniversalClassic реальным конструктором поверх общих процессных зависимостей (bus/securities/
// assets) и per-run robot/runID. Разбирает robot.Config (robots.config JSONB → FuturesSimpleConfig)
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
		return universal_classic.NewFuturesUniversalClassic(pd.Bus, pd.Securities, pd.Asset, cfg, robot.ID, runID, pd.Logger), nil
	}); err != nil {
		// Реестр пуст — регистрация единственного типа не может конфликтовать; ошибка здесь сигналит о
		// логической ошибке проводки (fail-fast на композиции, не тихий no-op).
		panic("runner: register FuturesUniversalClassic: " + err.Error())
	}
	return f
}
