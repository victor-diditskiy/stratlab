package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	stdlog "log"

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/di"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
)

// main — Bootstrap процесса (R4.17, фаза 5): собирает ОДИН общий слой из DI (AC-HAPPY.1), seed'ит
// желаемое состояние из config/robot/*.yaml (R4.18, AC-HAPPY.2), запускает единый Supervisor.Run(ctx)
// и обрабатывает SIGINT/SIGTERM через graceful shutdown супервизора (AC-HAPPY.8). Сохраняет
// существующий /metrics (R6.26). Health-эндпоинты/новые метрики/хелсчеки НЕ добавляются (t-26).
func main() {
	if err := run(); err != nil {
		stdlog.Printf("Ошибка запуска trading_robot: %v", err)
		os.Exit(1)
	}
}

type processBootstrapDependencies struct {
	newStartupLogger func(*di.RobotProcessConfig) (*zap.Logger, error)
	loadConfigs      func(pattern, accountID string) (trading_robot.RobotConfigSet, error)
	buildContainer   func() (*di.Container, error)
	buildProcess     func(context.Context, *di.Container, *di.RobotProcessConfig) (*di.RobotProcess, error)
	startMetrics     func(*zap.Logger, *monitoring.Metrics, *monitoring.HealthRegistry, string) (*http.ServeMux, error)
}

// run удерживает bootstrap и cleanup внутри возвращающей error функции, чтобы startup failure не обходил defer.
func run() error {
	return runWithBootstrap(processBootstrapDependencies{
		newStartupLogger: di.NewProcessLogger,
		loadConfigs: func(pattern, accountID string) (trading_robot.RobotConfigSet, error) {
			return trading_robot.NewOSRobotConfigLoader().Load(pattern, accountID)
		},
		buildContainer: di.BuildContainer,
		buildProcess: func(ctx context.Context, container *di.Container, cfg *di.RobotProcessConfig) (*di.RobotProcess, error) {
			return container.BuildRobotProcess(ctx, cfg)
		},
		startMetrics: startMetricsServer,
	})
}

func runWithBootstrap(bootstrap processBootstrapDependencies) error {
	// Единый механизм остановки: первый сигнал → cancel() → Supervisor.Run делает graceful (drain всех
	// роботов + asyncBus.Close); повторный сигнал → принудительный выход (если graceful завис).
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := validateEnv(); err != nil {
		return err
	}

	metricPort := ":9090"
	if os.Getenv("METRIC_PORT") != "" {
		metricPort = ":" + os.Getenv("METRIC_PORT")
	}

	// Конфиг процесса: дефолты + опциональный YAML (блок `supervisor:`) + env (LOG_DIR и, через
	// ApplyProcessConfig, supervisor-параметры). Отсутствие файла — не ошибка (только дефолты).
	cfg := di.DefaultRobotProcessConfig()
	accountID := os.Getenv("FINAM_ACCOUNT_ID")
	cfg.AccountID = accountID
	if p := os.Getenv("PROCESS_CONFIG"); p != "" {
		if err := di.ApplyProcessConfig(cfg, p); err != nil {
			return fmt.Errorf("ошибка конфига процесса: %w", err)
		}
	}
	container, proc, configs, err := prepareRobotProcess(ctx, cfg, bootstrap)
	if err != nil {
		if bootstrap.newStartupLogger != nil {
			if logger, logErr := bootstrap.newStartupLogger(cfg); logErr == nil {
				logBootstrapFailure(logger, accountID, err)
				_ = logger.Sync()
			}
		}
		return err
	}
	logger := proc.Logger
	defer closeProcessContainer(container)
	defer logger.Sync()
	defer proc.Close(context.Background(), cfg.Graceful)

	// (t-34/8.1, AC-ERR.1): реальный стоп процесса при фатальном сбое персиста трейда = корневой cancel();
	// Supervisor.Run(ctx) возвращается → graceful shutdown. Провязывается после сборки (cancel известен только main).
	if proc != nil {
		proc.StopCancel = cancel
	}

	// Seed желаемого состояния (R4.18): каждый валидный config/robot/*.yaml → EnsureRunning (running);
	// невалидный конфиг не роняет процесс (AC-EDGE.2); дубль символа — shared-stream (AC-EDGE.14).
	if err := proc.SeedRobots(ctx, configs); err != nil {
		return fmt.Errorf("ошибка применения конфигураций роботов: %w", err)
	}
	if err := proc.Start(ctx); err != nil {
		return fmt.Errorf("ошибка запуска process producers: %w", err)
	}

	// /metrics + хелсчеки (R6.26/t-26 E.17) — тот же mux; HealthRegistry для /healthz/readyz/health/robots.
	// t-30 (треб. 8, AC-ERR.3): порт занимается СИНХРОННО до старта супервизора; недоступен (занят дублем) →
	// fail-fast (exit 1) вместо продолжения без метрик (защита от зависшего процесса-дубля).
	if _, err := bootstrap.startMetrics(logger, proc.Metrics, proc.Health, metricPort); err != nil {
		return fmt.Errorf("fail-fast: метрический порт %s недоступен (возможно, жив дубль процесса): %w",
			metricPort, err)
	}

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

	// t-26 (E.17): liveness супервизора для /healthz — флаг поднимаем перед стартом, снимаем после.
	proc.Health.SetSupervisorAlive(true)

	// Control-plane ЖЦ N роботов. Возврат после gracefulShutdown (по отмене ctx). Задача 5: внутри цикла —
	// recover движка/воркера/наблюдателя (per-робот barrier); здесь last-resort main: если паника всё же
	// выходит из цикла — «умри громко» (лог + os.Exit(1)), без continue/пересоздания супервизора.
	runSupervisor(ctx, proc.Supervisor, logger, proc.Panics)

	proc.Health.SetSupervisorAlive(false)
	logger.Info("процесс завершён штатно")
	return nil
}

func logBootstrapFailure(logger *zap.Logger, account string, err error) {
	fields := []zap.Field{zap.String("account", account)}
	var configErr *trading_robot.RobotConfigLoadError
	if errors.As(err, &configErr) {
		d := configErr.Diagnostic
		fields = append(fields, zap.String("reason", d.Reason), zap.String("source", d.Source))
		if d.Name != "" {
			fields = append(fields, zap.String("name", d.Name))
		}
	} else {
		fields = append(fields, zap.String("reason", "bootstrap_error"))
	}
	logger.Error("robot bootstrap refused", append(fields, zap.Error(err))...)
}

func prepareRobotProcess(ctx context.Context, cfg *di.RobotProcessConfig, bootstrap processBootstrapDependencies) (*di.Container, *di.RobotProcess, trading_robot.RobotConfigSet, error) {
	if cfg == nil || bootstrap.loadConfigs == nil || bootstrap.buildContainer == nil || bootstrap.buildProcess == nil || bootstrap.startMetrics == nil {
		return nil, nil, trading_robot.RobotConfigSet{}, fmt.Errorf("incomplete robot process bootstrap dependencies")
	}
	configs, err := bootstrap.loadConfigs(cfg.Glob, cfg.AccountID)
	if err != nil {
		return nil, nil, trading_robot.RobotConfigSet{}, fmt.Errorf("ошибка проверки конфигураций роботов: %w", err)
	}
	container, err := bootstrap.buildContainer()
	if err != nil {
		return nil, nil, trading_robot.RobotConfigSet{}, fmt.Errorf("ошибка построения контейнера: %w", err)
	}
	proc, err := bootstrap.buildProcess(ctx, container, cfg)
	if err != nil {
		closeProcessContainer(container)
		return nil, nil, trading_robot.RobotConfigSet{}, fmt.Errorf("ошибка сборки процесса: %w", err)
	}
	if proc == nil {
		closeProcessContainer(container)
		return nil, nil, trading_robot.RobotConfigSet{}, fmt.Errorf("builder returned nil robot process")
	}
	return container, proc, configs, nil
}

func closeProcessContainer(container *di.Container) {
	if container == nil || !container.Has("db") {
		return
	}
	_ = container.DB().Close()
}

// runSupervisor запускает Supervisor.Run с last-resort защитой от паники (Задача 5, п.4). recover()
// супервизора НЕ достаёт до роботных горутин (их изолируют recover движка/воркера/наблюдателя), поэтому
// здесь не продолжаем и не пересоздаём супервизор (continue рискует двойным стартом) — логируем подробный
// стек и выходим с ненулевым кодом; рестарт — зона ответственности process manager (k8s/systemd).
func runSupervisor(ctx context.Context, s interface{ Run(context.Context) error }, logger *zap.Logger, panics *monitoring.PanicMetrics) {
	defer func() {
		if r := recover(); r != nil {
			// t-26 (D.12/D.13): паника, дошедшая до main — счётчик shared-компонента + лог со стеком.
			if panics != nil {
				panics.IncShared("main")
			}
			logger.Error("SUPERVISOR PANIC ESCAPED RUN LOOP — terminating (os.Exit, not silent)",
				zap.Bool("panic", true),
				zap.String("component", "main"),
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
func validateEnv() error {
	if os.Getenv("FINAM_API_KEY") == "" {
		return fmt.Errorf("не установлен env FINAM_API_KEY")
	}
	if os.Getenv("FINAM_ACCOUNT_ID") == "" {
		return fmt.Errorf("не установлен env FINAM_ACCOUNT_ID")
	}
	return nil
}

// startMetricsServer экспонирует /metrics И хелсчеки (t-26, E.17) в ТОТ ЖЕ mux:
//   - /healthz — liveness процесса (supervisor-loop жив + процесс отвечает) → 200, иначе 503;
//   - /readyz — readiness процесса: 200 только когда критичные singleton'ы в норме (reg.ProcessReady),
//     иначе 503 (AC-HAPPY.6, AC-ERR.4);
//   - /health/robots — per-робот сводка из HealthRegistry (JSON).
//
// t-30 (треб. 8, AC-ERR.3): порт занимается net.Listen СИНХРОННО ДО отдачи управления (до старта
// супервизора). Ошибка bind (address already in use — зависший дубль) возвращается; вызывающий main
// выполняет fail-fast (exit 1) вместо продолжения без метрик. На удачном bind — HTTP-сервер Serve'ит
// на захваченном listener в горутине. Возвращает (*http.ServeMux, error); mux — для httptest.
func startMetricsServer(logger *zap.Logger, m *monitoring.Metrics, reg *monitoring.HealthRegistry, metricPort string) (*http.ServeMux, error) {
	ln, err := net.Listen("tcp", metricPort)
	if err != nil {
		return nil, fmt.Errorf("метрический порт %s недоступен: %w", metricPort, err)
	}
	mux := buildMetricsMux(m, reg)

	go func() {
		logger.Info("метрики и хелсчеки доступны", zap.String("addr", metricPort))
		if err := http.Serve(ln, mux); err != nil && err != http.ErrServerClosed {
			logger.Warn("HTTP-сервер метрик остановлен", zap.Error(err))
		}
	}()
	return mux, nil
}

// buildMetricsMux собирает mux с /metrics + /healthz + /readyz + /health/robots (без сервера).
func buildMetricsMux(m *monitoring.Metrics, reg *monitoring.HealthRegistry) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/metrics", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = m.Collect(r.Context())
		m.Handler().ServeHTTP(w, r)
	}))

	// /healthz: liveness процесса. Флаг SupervisorAlive выставляет main ДО старта супервизора
	// (и снимает после возврата); сам ответ сервера означает, что процесс жив и отвечает.
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if reg.ProcessSnapshot().SupervisorAlive {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
			return
		}
		http.Error(w, "supervisor loop not alive", http.StatusServiceUnavailable)
	})

	// /readyz: readiness процесса — агрегат критичных singleton'ов (E.17/AC-ERR.4).
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if reg.ProcessReady() {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
			return
		}
		http.Error(w, "process not ready", http.StatusServiceUnavailable)
	})

	// /health/robots: per-робот сводка из HealthRegistry (E.17).
	mux.HandleFunc("/health/robots", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(reg.Snapshot())
	})

	return mux
}
