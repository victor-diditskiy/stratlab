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

	println("Robot config:")
	println(string(raw))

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

	// 5. Последовательность запуска на новой архитектуре (треб. 24 п.1–7, T-22).
	// Асинхронная in-memory шина торгового пути (T-22, треб. 1/8/13): каждый робот имеет СВОЙ воркер и
	// очередь; сигнал движка публикуется без барьера (движок не ждёт результата), а размещение/персист/
	// применение результата исполняет ВОРКЕР РОБОТА inline (сегмент → Executor → apply, треб. 4/9/23).
	// Close(ctx,timeout) перед Finish дренирует воркеров (доигрывает in-flight) — см. блок 7, треб. 12/п.2.
	asyncBus := events.NewAsyncBus(ctx, logger)

	accountID := os.Getenv("FINAM_ACCOUNT_ID")
	orderPlacer := order_management.NewOrderPlacer(c.FinamClient(), accountID)

	// 5.1. Executor — единственный исполнитель заявок (треб. 12): вызывается ВОРКЕРОМ робота inline (T-22),
	// а не подпиской на шину. Персист ордера критичен (AC-ERR.7): success только если заявка и принята,
	// и сохранена; при сбое персиста размещённого ордера возвращает Critical → воркер/фасад эскалирует.
	ex, err := executor.NewExecutor(orderPlacer, c.Store().Orders, logger)
	if err != nil {
		stdlog.Fatalf("❌ Не удалось создать Executor: %v", err)
	}

	// 5.2. Позиционная книга + per-робот фасад (T-23, треб. 1–7): ОДИН PositionBook на процесс, общий
	// Executor тоже один на процесс (M4). Фасад ВЛАДЕЕТ воркером робота (asyncBus): Start регистрирует
	// robotID в Router chain-хендлером, Stop — UnregisterRobot (AC-EDGE.12). Регистрация воркера — в
	// Start(), активация — после Start() (V-13). Восстановление draft использует: (а) локальные заявки
	// позиции (26a-viii, c.Store().Orders.GetOrdersByPositionID — корнер-кейс «MarkOpen не успел») и
	// (б) брокерские заявки (26a-i, brokerOrderReader → DTO-срез, V-17). B1: список роботов — задел;
	// сейчас один робот (hardcode) на процесс. C4: дублирующий символ между роботами не валидируем (треб. 22).
	book := position.NewPositionBook(c.Store().Positions, c.Store().Orders,
		brokerOrderReader{placer: orderPlacer}, logger)
	facade := position.NewRobotPositionFacade(book, asyncBus, ex, robot.ID, accountID, logger)
	facade.SetRunID(run.ID)
	facade.SetExchange(robot.Exchange)

	// 5.3. Восстановление открытых позиций + откат «зависших» draft до старта торговли
	// (правило 26a, AC-EDGE.4/6), порядок Restore→Start (AC-EDGE.12). Эскалация фасада в errChan
	// провязывается движком (AC-ERR.5).
	if err := facade.Restore(ctx, rc.Symbol); err != nil {
		msg := err.Error()
		_ = c.RobotService().MarkError(ctx, robot.ID, msg)
		_ = c.RunManager().Finish(ctx, run.ID, store.RobotRunCrashed, nil, &msg, time.Now().UTC())
		stdlog.Fatalf("❌ Восстановление позиций не удалось: %v", err)
	}

	// 5.4. Стратегия: публикует слабо-связанный сигнал на шину, позицию не хранит (треб. 13–16).
	// robotID/runID (N1, треб. 6/12) прокидываются из EnsureRunning/run — заполняют атрибуцию сигналов.
	// Публикация асинхронна (AsyncBus): движок не ждёт применения (без барьера, T-22/треб. 13).
	strategy := universal_classic.NewFuturesUniversalClassic(asyncBus, c.SecuritiesStore(), c.FinamClient().NewAssetServiceClient(), rc.Config, robot.ID, run.ID, logger)

	// 5.5. Метрики торгового пути (треб. 30): единый рекордер регистрируется в общий реестр /metrics
	// и провазывается в фасад (signals_*, position_restore_duration), Executor (execution_*, order_place_duration)
	// и async-слой шины (async_robot_*, phase-3/AC-HAPPY.13 — robotID как лейбл).
	metricsM := monitoring.NewMetrics(c.Store())
	rec := metricsM.NewTradingRecorder()
	facade.SetMetricsRecorder(rec)
	ex.SetMetricsRecorder(rec)
	asyncBus.SetAsyncMetrics(rec)

	// 5.6. Движок: получает ФАСАД (M3, треб. 18) — ядро PositionBook движку не видно, как и требовалось.
	// Движок — per-робот, но не знает robotID в конструкторе (только symbol в Run), поэтому ему
	// подставляется производный логгер с robot_id/run_id (Единый журнал, П4): все его записи атрибутированы.
	// Эскалация фасада провязывается движком из конструктора (AC-ERR.5). Executor сам не эскалирует
	// (K1): при критическом сбое персиста публикует ExecutionResult{Critical:true}, остановку робота
	// выполняет фасад per-робот по этому признаку (AC-ERR.6).
	engineLogger := logger.With(zap.String("robot_id", robot.ID), zap.String("run_id", run.ID))
	eng, err := engine.New(c.SecuritiesStore(), c.FinamClient().NewAssetServiceClient(), c.LatestCandlesProvider(), strategy, facade, engineLogger)
	if err != nil {
		stdlog.Fatalf("❌ Не удалось создать движок (позиция не реализует fatalHandlerSetter): %v", err)
	}

	// 5.7. Активация воркера робота ДО engine.Run/SendPrice (V-13, треб. 24 п.7): первый StrategySignal
	// не теряется (AC-HAPPY.10, AC-RACE.6). facade.Start регистрирует robotID в AsyncBus (создаёт воркера
	// робота) и может вернуть ошибку. Executor отдельного Start не имеет — вызывается воркером inline (T-22).
	if err := facade.Start(); err != nil {
		stdlog.Fatalf("❌ Не удалось активировать фасад позиций: %v", err)
	}
	errCh := eng.Run(ctx, rc.Symbol)

	realTime := c.RealtimePriceCandleProvider()
	// Колбэк потери потока — параметр Run (t-25, решение B по находке №1): при исчерпании попыток
	// переподключения поток цен окончательно потерян — робот без цен работать не может, поэтому штатно
	// останавливаем робота через cancel() (эскалация на уровне робота, тот же механизм, что и по сигналу):
	// движок дорабатывает текущую свечу, errCh закрывается, main завершает запуск.
	if err := realTime.Run(ctx, rc.Symbol, timeframe, func() {
		logger.Info("поток цен потерян (исчерпаны попытки переподключения), останавливаем робота")
		cancel()
	}); err != nil {
		stdlog.Fatalf("failed to run provider %+v", err)
	}
	if err := realTime.Subscribe(eng, rc.Symbol); err != nil {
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
				// Graceful drain (T-22, треб. 12/п.2): движок больше НЕ гарантирует, что async-воркер
				// робота доиграл in-flight цепочку (сигнал публикуется без барьера). Поэтому ДО
				// RunManager.Finish/MarkStopped выполняем asyncBus.Close(ctx, timeout) — стоп приёма новых
				// сигналов и drain всех воркеров (доигрывание in-flight, AC-HAPPY.12). Затем facade.Stop
				// (UnregisterRobot — уже no-op после Close) финализирует. По timeout — восстановимый выход
				// (AC-ERR.6): незавершённые in-flight остаются в предсказуемом виде для Restore при рестарте.
				if err := asyncBus.Close(ctx, config.GracefulShutdownTimeout); err != nil {
					logger.Warn("async bus drain timeout при завершении, in-flight останется для Restore", zap.Error(err))
				}
				facade.Stop()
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
