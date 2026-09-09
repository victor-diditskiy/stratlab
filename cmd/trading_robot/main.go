package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	stdlog "log"

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
)

// main — Bootstrap процесса (R4.17, фаза 5): собирает ОДИН общий слой из DI (AC-HAPPY.1), seed'ит
// желаемое состояние из config/robot/*.yaml (R4.18, AC-HAPPY.2), запускает единый Supervisor.Run(ctx)
// и обрабатывает SIGINT/SIGTERM через graceful shutdown супервизора (AC-HAPPY.8). Сохраняет
// существующий /metrics (R6.26). Health-эндпоинты/новые метрики/хелсчеки НЕ добавляются (t-26).
func main() {
	// Единый механизм остановки: первый сигнал → cancel() → Supervisor.Run делает graceful (drain всех
	// роботов + asyncBus.Close); повторный сигнал → принудительный выход (если graceful завис).
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	validateEnv()

	metricPort := ":9090"
	if os.Getenv("METRIC_PORT") != "" {
		metricPort = ":" + os.Getenv("METRIC_PORT")
	}

	c, err := di.BuildContainer()
	if err != nil {
		stdlog.Fatalf("Ошибка построения контейнера: %v", err)
	}

	// Конфиг процесса: дефолты + опциональный YAML (блок `supervisor:`) + env (LOG_DIR и, через
	// ApplyProcessConfig, supervisor-параметры). Отсутствие файла — не ошибка (только дефолты).
	cfg := di.DefaultRobotProcessConfig()
	if p := os.Getenv("PROCESS_CONFIG"); p != "" {
		if err := di.ApplyProcessConfig(cfg, p); err != nil {
			stdlog.Fatalf("Ошибка конфига процесса: %v", err)
		}
	}

	// Один общий слой процесса (R1.1): PositionBook/AsyncBus/Executor/провайдер/логгер/рекордер + Supervisor.
	proc, err := c.BuildRobotProcess(ctx, cfg)
	if err != nil {
		stdlog.Fatalf("Ошибка сборки процесса: %v", err)
	}
	logger := proc.Logger
	defer logger.Sync()

	// Seed желаемого состояния (R4.18): каждый валидный config/robot/*.yaml → EnsureRunning (running);
	// невалидный конфиг не роняет процесс (AC-EDGE.2); дубль символа — shared-stream (AC-EDGE.14).
	if err := proc.SeedRobots(ctx, cfg.Glob); err != nil {
		logger.Warn("seed не завершился штатно (продолжаю реконсиляцию)", zap.Error(err))
	}

	// /metrics (R6.26) — тот же реестр, в который регистрируется TradingRecorder (AC-HAPPY.13).
	startMetricsServer(logger, proc.Metrics, metricPort)

	// Первый сигнал → graceful; повторный → принудительный выход.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		logger.Info("получен сигнал завершения, graceful shutdown...")
		cancel()
		<-sigCh
		stdlog.Println("повторный сигнал — принудительный выход")
		os.Exit(1)
	}()

	// Control-plane ЖЦ N роботов. Возврат после gracefulShutdown (по отмене ctx). Задача 5: внутри цикла —
	// recover движка/воркера/наблюдателя (per-робот barrier); здесь last-resort main: если паника всё же
	// выходит из цикла — «умри громко» (лог + os.Exit(1)), без continue/пересоздания супервизора.
	runSupervisor(ctx, proc.Supervisor, logger)
	logger.Info("процесс завершён штатно")
}

// runSupervisor запускает Supervisor.Run с last-resort защитой от паники (Задача 5, п.4). recover()
// супервизора НЕ достаёт до роботных горутин (их изолируют recover движка/воркера/наблюдателя), поэтому
// здесь не продолжаем и не пересоздаём супервизор (continue рискует двойным стартом) — логируем подробный
// стек и выходим с ненулевым кодом; рестарт — зона ответственности process manager (k8s/systemd).
func runSupervisor(ctx context.Context, s interface{ Run(context.Context) error }, logger *zap.Logger) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("SUPERVISOR PANIC ESCAPED RUN LOOP — terminating (os.Exit, not silent)",
				zap.Any("panic", r),
				zap.ByteString("stack", debug.Stack()))
			stdlog.Printf("SUPERVISOR PANIC ESCAPED RUN LOOP: %v\n%s", r, debug.Stack())
			os.Exit(1)
		}
	}()
	if err := s.Run(ctx); err != nil {
		logger.Warn("супервизор завершился с ошибкой", zap.Error(err))
	}
}

// validateEnv проверяет обязательные переменные окружения (R4.18): ключ и счёт.
func validateEnv() {
	if os.Getenv("FINAM_API_KEY") == "" {
		stdlog.Fatal("Не установлен env FINAM_API_KEY")
	}
	if os.Getenv("FINAM_ACCOUNT_ID") == "" {
		stdlog.Fatal("Не установлен env FINAM_ACCOUNT_ID")
	}
}

// startMetricsServer экспонирует /metrics, обновляя метрики перед каждой отдачей. Тот же экземпляр
// *monitoring.Metrics, в который регистрируется рекордер торгового пути (треб. 30/AC-HAPPY.13).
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
