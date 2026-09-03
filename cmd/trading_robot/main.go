package main

import (
	"context"
	"encoding/json"
	stdlog "log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/executor"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/helper"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/strategies/futures/universal_classic"
)

const (
	configPath = "config/robot/futures_universal_classic_v1.yaml"

	timeframe = marketdata.TimeFrame_TIME_FRAME_M1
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

	metricPort := ":9090"
	if os.Getenv("METRIC_PORT") != "" {
		metricPort = ":" + os.Getenv("METRIC_PORT")
	}

	c, err := di.BuildContainer()
	if err != nil {
		stdlog.Fatalf("❌ Ошибка создания контейнера: %v", err)
	}

	// 1. Конфиг робота (робот-метаданные + стратегическая конфигурация).
	rc, err := trading_robot.LoadRobotConfig(configPath)
	if err != nil {
		stdlog.Fatalf("❌ Ошибка загрузки конфига робота: %v", err)
	}

	// 2. Логгер с ротацией (R4).
	logger, err := helper.NewRobotLogger(helper.DefaultLogConfig(rc.Name))
	if err != nil {
		stdlog.Fatalf("❌ Ошибка создания логгера: %v", err)
	}
	defer logger.Sync()

	raw, err := json.MarshalIndent(rc, "", "\t")
	if err != nil {
		stdlog.Fatalf("❌ Ошибка маршалинга конфига: %v", err)
	}

	logger.Info("Robot config:")
	logger.Info(string(raw))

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

	// 5. Последовательность запуска на новой архитектуре (треб. 24 п.1–7, V-13).
	// Шина событий — единый канал Signal→PM→Executor→Result (треб. 4, V-21).
	bus := events.NewInMemoryBus(logger)

	accountID := os.Getenv("FINAM_ACCOUNT_ID")
	orderPlacer := order_management.NewOrderPlacer(c.FinamClient(), accountID)

	// 5.1. Позиционная книга + per-робот фасад (T-23, треб. 1–7): ОДИН PositionBook на процесс,
	// общий Executor тоже один на процесс (M4). Фасад держит свой сегмент книги (Q5), подписки
	// регистрирует в Start(), активация обработки — после Start() (V-13). Восстановление draft
	// использует: (а) локальные заявки позиции (26a-viii, c.Store().Orders.GetOrdersByPositionID —
	// корнер-кейс «MarkOpen не успел») и (б) брокерские заявки (26a-i, brokerOrderReader → DTO-срез,
	// V-17). B1: список роботов — задел; сейчас один робот (hardcode) на процесс. C4: дублирующий
	// символ между роботами не валидируем (треб. 22).
	book := position.NewPositionBook(bus, c.Store().Positions, c.Store().Orders,
		brokerOrderReader{placer: orderPlacer}, logger)
	facade := position.NewRobotPositionFacade(book, robot.ID, accountID, logger)
	facade.SetRunID(run.ID)
	facade.SetExchange(robot.Exchange)

	// 5.2. Восстановление открытых позиций + откат «зависших» draft до старта торговли
	// (правило 26a, AC-EDGE.4/6). Эскалация фасада в errChan провязывается движком (AC-ERR.5).
	if err := facade.Restore(ctx, rc.Symbol); err != nil {
		msg := err.Error()
		_ = c.RobotService().MarkError(ctx, robot.ID, msg)
		_ = c.RunManager().Finish(ctx, run.ID, store.RobotRunCrashed, nil, &msg, time.Now().UTC())
		stdlog.Fatalf("❌ Восстановление позиций не удалось: %v", err)
	}

	// 5.3. Executor — единственный исполнитель заявок (треб. 12): персист ордера критичен (AC-ERR.7).
	ex, err := executor.NewExecutor(bus, orderPlacer, c.Store().Orders, logger)
	if err != nil {
		stdlog.Fatalf("❌ Не удалось создать/подписать Executor: %v", err)
	}

	// 5.4. Стратегия: публикует слабо-связанный сигнал на шину, позицию не хранит (треб. 13–16).
	// robotID/runID (N1, треб. 6/12) прокидываются из EnsureRunning/run — заполняют атрибуцию сигналов.
	strategy := universal_classic.NewFuturesUniversalClassic(bus, c.SecuritiesStore(), rc.Config, robot.ID, run.ID, logger)

	// 5.5. Метрики торгового пути (треб. 30): единый рекордер регистрируется в общий реестр /metrics
	// и провазывается в фасад (signals_*, position_restore_duration) и Executor (execution_*, order_place_duration).
	metricsM := monitoring.NewMetrics(c.Store())
	rec := metricsM.NewTradingRecorder()
	facade.SetMetricsRecorder(rec)
	ex.SetMetricsRecorder(rec)

	// 5.6. Движок: получает ФАСАД (M3, треб. 18) — ядро PositionBook движку не видно, как и требовалось.
	// Эскалация фасада провязывается движком из конструктора (AC-ERR.5). Executor сам не эскалирует
	// (K1): при критическом сбое персиста публикует ExecutionResult{Critical:true}, остановку робота
	// выполняет фасад per-робот по этому признаку (AC-ERR.6).
	eng, err := engine.New(c.SecuritiesStore(), c.FinamClient().NewAssetServiceClient(), c.LatestCandlesProvider(), strategy, facade, logger)
	if err != nil {
		stdlog.Fatalf("❌ Не удалось создать движок (позиция не реализует fatalHandlerSetter): %v", err)
	}

	// 5.7. Активация подписок ДО engine.Run/SendPrice (V-13, треб. 24 п.7): первый StrategySignal
	// не теряется (AC-HAPPY.10, AC-RACE.6). Запуск фасада регистрирует подписки и может вернуть ошибку.
	if err := facade.Start(); err != nil {
		stdlog.Fatalf("❌ Не удалось активировать фасад позиций: %v", err)
	}
	ex.Start()
	errCh := eng.Run(ctx, rc.Symbol)

	realTime := c.RealtimePriceCandleProvider()
	if err := realTime.Run(ctx, rc.Symbol, timeframe); err != nil {
		stdlog.Fatalf("failed to run provider %+v", err)
	}
	if err := realTime.Subscribe(eng); err != nil {
		stdlog.Fatalf("failed to subscribe %+v", err)
	}

	// 6. Prometheus /metrics (R6, AC-HAPPY.13) — тот же реестр, что и у rec (треб. 30).
	startMetricsServer(logger, metricsM, metricPort)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// 7. Цикл завершения: живёт, пока движок реально не перестанет работать.
	//
	// При получении SIGINT/SIGTERM останавливаем провайдер цен, сигналим движку cancel()
	// (ctx.Done → run() дорабатывает текущую свечу и закрывает errChan) и НЕ выходим сразу:
	// ждём закрытия errCh — это барьер graceful drain, гарантирующий, что движок довёл своё
	// состояние до финализации статусов (AC-ERR/AC-EDGE). После закрытия errCh останавливаем
	// обработку событий PM/Executor: т.к. доставка шины синхронная (V-21), к этому моменту вся
	// in-flight цепочка Signal→PM→Executor→Result уже доиграна в run-горутине → висящих
	// in-flight не остаётся (AC-RACE.6). Затем финализируем статусы stopped.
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
				// Graceful drain (AC-RACE.6): деактивируем обработку событий фасада/Executor.
				// facade.Stop() также отписывает фасад от шины (B2), чтобы не осталось второй доставки.
				facade.Stop()
				ex.Stop()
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

// brokerOrderReader — адаптер order_management.OrderPlacer → position.OrdersReader (V-17):
// приводит grpc *orders.OrdersResponse к DTO-срезу position.BrokerOrder, который PositionManager
// классифицирует при восстановлении draft (26a-i). Где живёт в main.go — на композитном корне,
// чтобы position-пакет не зависел от grpc-контейнера ответа.
type brokerOrderReader struct {
	placer order_management.OrderPlacer
}

// GetOrders читает заявки счёта и приводит их к срезу, достаточному для классификации draft.
func (b brokerOrderReader) GetOrders(ctx context.Context, accountID string) ([]position.BrokerOrder, error) {
	resp, err := b.placer.GetOrders(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, nil
	}
	out := make([]position.BrokerOrder, 0, len(resp.GetOrders()))
	for _, st := range resp.GetOrders() {
		bo := position.BrokerOrder{
			ID:         st.OrderId,
			Status:     st.Status,
			TransactAt: tsToTime(st.TransactAt),
			AcceptAt:   tsToTime(st.AcceptAt),
		}
		if st.Order != nil {
			bo.Comment = st.Order.Comment // метка robotID:positionID:side (12g)
		}
		out = append(out, bo)
	}
	return out, nil
}

// tsToTime переводит proto-timestamp в time.Time (нулевое при отсутствии).
func tsToTime(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime().UTC()
}

// startMetricsServer экспонирует /metrics, обновляя метрики перед каждой отдачей.
// Получает готовый *monitoring.Metrics: тот же экземпляр, в который регистрируется
// рекордер торгового пути (треб. 30), поэтому счётчики и gauge'и в одном /metrics.
func startMetricsServer(logger *zap.Logger, m *monitoring.Metrics, metricPort string) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = m.Collect(r.Context())
		m.Handler().ServeHTTP(w, r)
	}))

	go func() {
		logger.Info("метрики доступны", zap.String("addr", metricPort))
		if err := http.ListenAndServe(metricPort, mux); err != nil {
			logger.Warn("HTTP-сервер метрик остановлен", zap.Error(err))
		}
	}()
}
