// robot_process.go — сборка ОДНОГО общего (процессного) слоя торгового процесса из DI (R1.1, AC-HAPPY.1).
//
// Bootstrap (фаза 5, task-5.1/5.2) строит здесь один раз независимые ресурсы процесса — PositionBook,
// AsyncBus, Executor, RealtimePriceCandleProvider, единый логгер, TradingRecorder, Supervisor — и отдаёт
// Runner/супервизору ссылки на них (не владение). Сюда же вынесен seed-ридер желаемого состояния
// (config/robot/*.yaml, R4.18) и адаптер brokerOrderReader (восстановление draft по брокерским заявкам).
package di

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gopkg.in/yaml.v3"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/executor"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/helper"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/supervisor"
)

// RobotProcessConfig — параметры процесса, собранные Bootstrap (пароли/глобы/бюджеты).
type RobotProcessConfig struct {
	// LogDir — каталог журнала процесса (LOG_DIR). Default "logs".
	LogDir string
	// LogFile — базовое имя файла единого журнала (R6.29: НЕ из имени робота). Default "process.log".
	LogFile string
	// Timeframe — таймфрейм ценовых стримов роботов.
	Timeframe marketdata.TimeFrame
	// Supervisor — конфиг супервизора (interval_reconcile + backoff), уже дефолтный/применённый.
	Supervisor *config.SupervisorConfig
	// Glob — seed-глоб желаемого состояния (default "config/robot/*.yaml").
	Glob string
	// Graceful — единый (процессный) бюджет graceful shutdown (default config.GracefulShutdownTimeout).
	Graceful time.Duration
}

// DefaultRobotProcessConfig возвращает конфиг процесса с дефолтами из окружения/констант.
func DefaultRobotProcessConfig() *RobotProcessConfig {
	cfg := &RobotProcessConfig{
		LogDir:     orEnv("LOG_DIR", "logs"),
		LogFile:    "process.log",
		Timeframe:  marketdata.TimeFrame_TIME_FRAME_M1,
		Supervisor: config.DefaultSupervisorConfig(),
		Glob:       "config/robot/*.yaml",
		Graceful:   config.GracefulShutdownTimeout,
	}
	return cfg
}

func orEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// newInstanceID формирует уникальный идентификатор текущего рантайма-владельца lease (T-28 req 10):
// "<uuid>@<host>:<pid>". Уникален между процессами (uuid), понятен при отладке (host:pid) — «кто
// держит/держал робота» виден в owner_instance. Всегда непустой в проде (lease-on).
func newInstanceID() string {
	host, _ := os.Hostname()
	if host == "" {
		host = "unknown"
	}
	return uuid.NewString() + "@" + host + ":" + strconv.Itoa(os.Getpid())
}

// ApplyProcessConfig применяет к дефолтному конфигу процесса опциональный YAML-файл (блок `supervisor:`)
// и env-оверрайды (R7.31/32: параметры реконсиляции/backoff — конфигурируемые с дефолтами, yaml/env).
// Отсутствие файла — не ошибка (только дефолты + LOG_DIR). Неверные значения — ошибка (AC-HAPPY.18).
func ApplyProcessConfig(cfg *RobotProcessConfig, configPath string) error {
	if configPath != "" {
		if data, err := os.ReadFile(configPath); err == nil {
			if err := applySupervisorBlock(cfg.Supervisor, data); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return errors.Wrapf(err, "failed to read process config %q", configPath)
		}
	}
	if s := os.Getenv("ROBOT_CONF_INTERVAL"); s != "" {
		if err := cfg.Supervisor.ApplyYAML([]byte("interval_reconcile: \"" + s + "\"")); err != nil {
			return errors.Wrap(err, "invalid ROBOT_CONF_INTERVAL")
		}
	}
	if s := os.Getenv("ROBOT_LEASE_TTL"); s != "" {
		if err := cfg.Supervisor.ApplyYAML([]byte("lease_ttl: \"" + s + "\"")); err != nil {
			return errors.Wrap(err, "invalid ROBOT_LEASE_TTL")
		}
	}
	// Валидация после применения (макс < шаг и т.п. — ошибка старта, не тихий дефолт).
	if err := cfg.Supervisor.Validate(); err != nil {
		return errors.Wrap(err, "invalid supervisor config")
	}
	return nil
}

// applySupervisorBlock извлекает из полного YAML-документа процесса подузел `supervisor:` и
// применяет его к конфигу (остальные блоки процесса игнорируются; health: — вне scope, t-26).
func applySupervisorBlock(c *config.SupervisorConfig, data []byte) error {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return errors.Wrap(err, "failed to parse process config yaml")
	}
	if len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != "supervisor" {
			continue
		}
		block, err := yaml.Marshal(root.Content[i+1])
		if err != nil {
			return errors.Wrap(err, "failed to marshal supervisor block")
		}
		return c.ApplyYAML(block)
	}
	return nil
}

// RobotProcess — собранный один раз общий слой процесса. Bootstrap владеет этими ресурсами;
// Runner/супервизор получают ссылки. Supervisor повторно используется в main.RobotService/RunManager —
// доступны через Container (RobotProcess.Container).
type RobotProcess struct {
	Container   *Container
	Logger      *zap.Logger
	AsyncBus    *events.AsyncBus
	Executor    *executor.Executor
	Book        *position.PositionBook
	Provider    *provider.RealtimePriceCandleProvider
	Securities  *store.SecuritiesStore
	Asset       finamclient.AssetService
	Latest      finamclient.LatestCandlesProvider
	AccountID   string
	Timeframe   marketdata.TimeFrame
	Metrics     *monitoring.Metrics
	Recorder    *monitoring.TradingRecorder
	Supervisor  *supervisor.Supervisor
	OrderPlacer order_management.OrderPlacer
}

// BuildRobotProcess собирает ОДИН общий слой процесса из контейнера (R1.1, AC-HAPPY.1). Учитывает,
// что FINAM_API_KEY должен быть задан (контейнер строит finam-клиент только при ключе). Ошибки
// сборки — фатальны для процесса (невалидная компоновка не маскируется).
func (c *Container) BuildRobotProcess(ctx context.Context, cfg *RobotProcessConfig) (*RobotProcess, error) {
	if cfg == nil {
		cfg = DefaultRobotProcessConfig()
	}

	logger, err := NewProcessLogger(cfg)
	if err != nil {
		return nil, errors.Wrap(err, "failed to build process logger")
	}

	accountID := os.Getenv("FINAM_ACCOUNT_ID")
	if accountID == "" {
		return nil, errors.New("FINAM_ACCOUNT_ID is required")
	}
	// FINAM_API_KEY: контейнер не создаёт finam-клиента без ключа (fail-fast здесь, не в реконсиляции).
	if !c.Has("finamClient") {
		return nil, errors.New("FINAM_API_KEY is required to build the robot process layer")
	}

	// Метрики торгового пути (R6.26, обратная совместимость): единый рекордер регистрируется в общий
	// /metrics и провязывается в фасад (per-робот, через RunnerProcessDeps.Recorder), Executor и
	// async-слой (AC-HAPPY.13). Новые коллекторы/хелсчеки не добавляются (t-26).
	metricsM := monitoring.NewMetrics(c.Store())
	rec := metricsM.NewTradingRecorder()

	// Асинхронная in-memory шина торгового пути: общий воркер-слой; recorder/метрики (AC-HAPPY.13).
	asyncBus := events.NewAsyncBus(ctx, logger)
	asyncBus.SetAsyncMetrics(rec)

	orderPlacer := order_management.NewOrderPlacer(c.FinamClient(), accountID)

	// Executor — единственный исполнитель заявок (общий на процесс, M4); вызывается воркером фасада inline.
	ex, err := executor.NewExecutor(orderPlacer, c.Store().Orders, logger)
	if err != nil {
		return nil, errors.Wrap(err, "failed to build executor")
	}
	ex.SetMetricsRecorder(rec)

	// Позиционная книга + per-робот фасады (фасады создаёт Runner через BuildFacade). ОДНА книга на процесс.
	book := position.NewPositionBook(c.Store().Positions, c.Store().Orders, brokerOrderReader{placer: orderPlacer}, logger)

	// Ценовой провайдер — общий мультисимвольный слой (shared-stream per-symbol); переведён на zap (R6.29).
	priceProvider := c.RealtimePriceCandleProvider()
	priceProvider.SetLogger(logger)

	pd := supervisor.RunnerProcessDeps{
		Book:       book,
		Bus:        asyncBus,
		Exec:       ex,
		Provider:   priceProvider,
		Securities: c.SecuritiesStore(),
		Asset:      c.FinamClient().NewAssetServiceClient(),
		Latest:     c.LatestCandlesProvider(),
		AccountID:  accountID,
		Timeframe:  cfg.Timeframe,
		Logger:     logger,
		Recorder:   rec,
	}

	sup := supervisor.NewSupervisorWithProcessDeps(
		cfg.Supervisor, c.RobotService(), c.RunManager(), asyncBus, pd, cfg.Graceful, logger,
		newInstanceID())

	return &RobotProcess{
		Container:   c,
		Logger:      logger,
		AsyncBus:    asyncBus,
		Executor:    ex,
		Book:        book,
		Provider:    priceProvider,
		Securities:  c.SecuritiesStore(),
		Asset:       pd.Asset,
		Latest:      pd.Latest,
		AccountID:   accountID,
		Timeframe:   cfg.Timeframe,
		Metrics:     metricsM,
		Recorder:    rec,
		Supervisor:  sup,
		OrderPlacer: orderPlacer,
	}, nil
}

// NewProcessLogger — единый журнал процесса (R6.29): ОДИН файл с ротацией, имя из LOG_DIR/флага (НЕ из
// имени робота), мультивывод stdout+файл. Per-робот производные логгеры строит Runner (logger.With(...)).
func NewProcessLogger(cfg *RobotProcessConfig) (*zap.Logger, error) {
	logDir := cfg.LogDir
	if logDir == "" {
		logDir = "logs"
	}
	logFile := cfg.LogFile
	if logFile == "" {
		logFile = "process.log"
	}
	lc := helper.LogConfig{
		FilePath:   filepath.Join(logDir, logFile),
		MaxSizeMB:  50,
		MaxBackups: 5,
		MaxAgeDays: 14,
		Compress:   true,
		Level:      zapcore.DebugLevel,
	}
	return helper.NewRobotLogger(lc)
}

// SeedRobots читает config/robot/*.yaml (glob, не hardcode; R4.18) и для каждого вызывает
// RobotService.EnsureRunning (→ Status=running; AC-HAPPY.2, уважение ручного стопа AC-HAPPY.17).
// Невалидный/нечитаемый YAML — пропускает с логом (AC-EDGE.2), процесс и остальные seed'ы живы.
// Дубль символа между конфигами ДОПУСКАЕТСЯ (shared-stream, AC-EDGE.14) — блокировки тут нет.
func (p *RobotProcess) SeedRobots(ctx context.Context, glob string) error {
	if glob == "" {
		glob = "config/robot/*.yaml"
	}
	files, err := filepath.Glob(glob)
	if err != nil {
		return errors.Wrapf(err, "bad seed glob %q", glob)
	}
	if len(files) == 0 {
		p.Logger.Warn("seed: no robot configs matched", zap.String("glob", glob))
		return nil
	}

	service := p.Container.RobotService()
	for _, f := range files {
		rc, lerr := trading_robot.LoadRobotConfig(f)
		if lerr != nil {
			// AC-EDGE.2: невалидный/нечитаемый конфиг — пропуск с логом, остальные продолжают.
			p.Logger.Warn("seed: пропускаю невалидный конфиг робота",
				zap.String("file", f), zap.Error(lerr))
			continue
		}
		robot, serr := service.EnsureRunning(ctx, rc)
		if serr != nil {
			p.Logger.Error("seed: не удалось зарегистрировать робота",
				zap.String("file", f), zap.String("name", rc.Name), zap.Error(serr))
			continue
		}
		// Робот мог вернуться в стоп-статусе (stopped/error/pending_stop): EnsureRunning НЕ воскрешает
		// ручной стоп (AC-HAPPY.17), поэтому при развёртывании этот робот НЕ запустится. Явный Warn —
		// чтобы отсутствие запуска не читалось как сбой/зависание. (terminated восстанавливается в
		// running внутри EnsureRunning, сюда попадания нет.)
		if robot.Status != store.RobotStatusRunning {
			p.Logger.Warn("seed: робот НЕ будет запущен — желаемый статус не running (ручной стоп/ошибка)",
				zap.String("file", f), zap.String("robot_id", robot.ID), zap.String("name", robot.Name),
				zap.String("symbol", robot.Symbol), zap.String("status", string(robot.Status)),
				zap.String("hint", "stopped/error/pending_stop не воскрешаются seed'ом; для запуска переведите желаемое состояние в running через backoffice/БД"))
			continue
		}
		p.Logger.Info("seed: робот желаемого состояния зарегистрирован",
			zap.String("robot_id", robot.ID), zap.String("name", robot.Name),
			zap.String("symbol", robot.Symbol), zap.String("status", string(robot.Status)))
	}
	return nil
}

// brokerOrderReader — адаптер order_management.OrderPlacer → position.OrdersReader (V-17):
// приводит grpc-ответ заявок к DTO-срезу position.BrokerOrder; живёт у композитного корня, чтобы
// position-пакет не зависел от grpc-контейнера. (Перенесён из бывшего cmd/trading_robot/main.go.)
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
			TransactAt: protoTsTime(st.TransactAt),
			AcceptAt:   protoTsTime(st.AcceptAt),
		}
		if st.Order != nil {
			bo.Comment = st.Order.Comment // метка robotID:positionID:side (12g)
		}
		out = append(out, bo)
	}
	return out, nil
}

// protoTsTime переводит proto-timestamp в time.Time (нулевое при отсутствии).
func protoTsTime(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime().UTC()
}
