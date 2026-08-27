package main

import (
	"context"
	stdlog "log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/engine"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/helper"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/strategies/futures/universal_classic"
)

const (
	configPath = "config/robot/futures_universal_classic_v1.yaml"

	timeframe = marketdata.TimeFrame_TIME_FRAME_M1

	// metricsPort — порт HTTP-сервера Prometheus /metrics (R6).
	metricsPort = ":9090"
)

func main() {
	// Отменяемый контекст: по нему движок штатно останавливается (engine.run ждёт
	// ctx.Done()). cancel() вызывается в ветке сигнала, чтобы при SIGINT/SIGTERM
	// горутина движка завершилась корректно, а не только провайдер цен.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if os.Getenv("FINAM_API_KEY") == "" {
		stdlog.Fatal("❌ Не установлен env FINAM_API_KEY")
	}

	if os.Getenv("FINAM_ACCOUNT_ID") == "" {
		stdlog.Fatal("❌ Не установлен env FINAM_ACCOUNT_ID")
	}

	c, err := di.BuildContainer()
	if err != nil {
		stdlog.Fatalf("❌ Ошибка создания контейнера: %v", err)
	}

	// 1. Конфиг робота (робот-метаданные + стратегическая конфигурация).
	rc, err := trading_system.LoadRobotConfig(configPath)
	if err != nil {
		stdlog.Fatalf("❌ Ошибка загрузки конфига робота: %v", err)
	}

	// 2. Логгер с ротацией (R4).
	logger, err := helper.NewRobotLogger(helper.DefaultLogConfig(rc.Name))
	if err != nil {
		stdlog.Fatalf("❌ Ошибка создания логгера: %v", err)
	}
	defer logger.Sync()

	// 3. Саморегистрация робота (find-or-create, status running) (R1, AC-HAPPY.1/2/3).
	robot, err := c.RobotService().EnsureRunning(ctx, rc)
	if err != nil {
		stdlog.Fatalf("❌ Саморегистрация робота не удалась: %v", err)
	}
	logger.Info("робот зарегистрирован", zap.String("robot_id", robot.ID), zap.String("name", robot.Name))

	// 4. Менеджер запусков: закрытие зависших (AC-EDGE.4) + новый запуск (R2, AC-HAPPY.4).
	startedAt := time.Now().UTC()
	run, err := c.RunManager().StartRun(ctx, robot.ID, startedAt)
	if err != nil {
		_ = c.RobotService().MarkError(ctx, robot.ID, err.Error())
		stdlog.Fatalf("❌ Создание запуска не удалось: %v", err)
	}

	err = c.RunManager().MarkRunning(ctx, run.ID)
	if err != nil {
		err = c.RobotService().MarkError(ctx, robot.ID, err.Error())
		if err != nil {
			stdlog.Printf("❌ Не удалось отметить запуск ошибочным: %v", err)
		}
		stdlog.Fatalf("❌ Перевод запуска в running не удался: %v", err)
	}
	logger.Info("запуск создан", zap.String("run_id", run.ID))

	// 5. Стратегия, sink событий и движок (R3).
	accountID := os.Getenv("FINAM_ACCOUNT_ID")
	orderPlacer := order_management.NewOrderPlacer(c.FinamClient(), accountID)
	strategy := universal_classic.NewFuturesUniversalClassic(orderPlacer, rc.Config)

	sink := engine.NewStoreEventSink(c.Store(), robot.ID, &run.ID, robot.Exchange, logger)

	// 6. Восстановление открытых позиций до старта торговли (R3.4, AC-HAPPY.10/11, AC-ERR.4).
	restored, err := engine.RestoreOpenPositions(ctx, c.Store().Positions, robot.ID, strategy)
	if err != nil {
		msg := err.Error()
		_ = c.RobotService().MarkError(ctx, robot.ID, msg)
		_ = c.RunManager().Finish(ctx, run.ID, store.RobotRunCrashed, nil, &msg, time.Now().UTC())
		stdlog.Fatalf("❌ Восстановление позиций не удалось: %v", err)
	}
	if restored > 0 {
		logger.Info("восстановлены открытые позиции", zap.Int("count", restored))
	}

	eng := engine.New(c.FinamClient().NewAssetServiceClient(), c.LatestCandlesProvider(), strategy)
	eng.SetRobotEventSink(sink)
	errCh := eng.Run(ctx, rc.Symbol)

	realTime := c.RealtimePriceCandleProvider()
	if err := realTime.Run(ctx, rc.Symbol, timeframe); err != nil {
		stdlog.Fatalf("failed to run provider %+v", err)
	}
	if err := realTime.Subscribe(eng); err != nil {
		stdlog.Fatalf("failed to subscribe %+v", err)
	}

	// 7. Prometheus /metrics (R6, AC-HAPPY.13).
	startMetricsServer(logger, c.Store())

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// Цикл завершения: живёт, пока движок реально не перестанет работать.
	//
	// При получении SIGINT/SIGTERM останавливаем провайдер цен, сигналим движку
	// cancel() (ctx.Done → run() дорабатывает текущую свечу и закрывает errChan) и НЕ
	// выходим сразу: ждём закрытия errCh — это барьер graceful drain, гарантирующий,
	// что движок довёл своё состояние до финализации статуса (AC-ERR/AC-EDGE).
	// Если движок не завершится за GracefulShutdownTimeout (завис в HandleCandle),
	// выполняется принудительный выход.
	stopRequested := false
	var reason string
	var stopTimer <-chan time.Time
	for {
		select {
		case <-sigCh:
			if stopRequested {
				logger.Info("повторный сигнал — принудительный выход")
				return
			}
			stopRequested = true
			logger.Info("получен сигнал завершения, останавливаемся...")
			// Единый механизм остановки через контекст: cancel() сигналит и движку
			// (ctx.Done), и провайдеру цен (наблюдатель в Run вызывает его Stop сам).
			cancel()
			reason = "stopped by signal"
			stopTimer = time.After(config.GracefulShutdownTimeout)

		case err, ok := <-errCh:
			if err != nil {
				msg := errors.Cause(err).Error()
				logger.Error("движок робота завершился с ошибкой", zap.Error(err))
				_ = c.RunManager().Finish(ctx, run.ID, store.RobotRunCrashed, nil, &msg, time.Now().UTC())
				_ = c.RobotService().MarkError(ctx, robot.ID, msg)
				return
			}
			// ok == false — errCh закрыт, движок штатно завершился (drain завершён).
			if !ok {
				if reason == "" {
					reason = "engine stopped"
				}
				_ = c.RunManager().Finish(ctx, run.ID, store.RobotRunStopped, &reason, nil, time.Now().UTC())
				_ = c.RobotService().MarkStopped(ctx, robot.ID)
				return
			}

		case <-stopTimer:
			logger.Warn("таймаут ожидания завершения движка, принудительный выход")
			return
		}
	}
}

// startMetricsServer экспонирует /metrics, обновляя метрики перед каждой отдачей.
func startMetricsServer(logger *zap.Logger, st *store.Store) {
	m := monitoring.NewMetrics(st)
	mux := http.NewServeMux()
	mux.Handle("/metrics", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = m.Collect(r.Context())
		m.Handler().ServeHTTP(w, r)
	}))

	go func() {
		logger.Info("метрики доступны", zap.String("addr", metricsPort))
		if err := http.ListenAndServe(metricsPort, mux); err != nil {
			logger.Warn("HTTP-сервер метрик остановлен", zap.Error(err))
		}
	}()
}
