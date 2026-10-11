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
	"sync"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gopkg.in/yaml.v3"

	"github.com/victor-diditskiy/finam-downloader/internal/account_stream"
	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/account_reconciler"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/attribution"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/executor"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/helper"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_stream"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/supervisor"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// RobotProcessConfig — параметры процесса, собранные Bootstrap (пароли/глобы/бюджеты).
type RobotProcessConfig struct {
	// AccountID — явная непрозрачная область процесса; builder не читает account из env.
	AccountID string
	// LogDir — каталог журнала процесса (LOG_DIR). Default "logs".
	LogDir string
	// LogFile — базовое имя файла единого журнала (R6.29: НЕ из имени робота). Default "process.log".
	LogFile string
	// Timeframe — таймфрейм ценовых стримов роботов.
	Timeframe marketdata.TimeFrame
	// Supervisor — конфиг супервизора (interval_reconcile + backoff), уже дефолтный/применённый.
	Supervisor *config.SupervisorConfig
	// Health — конфиг наблюдаемости/здоровья (пороги staleness/ready, TTL расписания, окна),
	// уже дефолтный/применённый из блока `health:` процесса (t-26).
	Health *config.HealthConfig
	// Recovery — конфиг bounded-окна восстановления исполнений (t-34/8.6, Доработка 3): попытки/backoff/
	// окно/лимит ReconcileFromTrades. Единый источник параметров; 0-значения → дефолты (DefaultRecoveryConfig).
	Recovery *config.RecoveryConfig
	// Glob — seed-глоб желаемого состояния (default "config/robot/*.yaml").
	Glob string
	// Graceful — единый (процессный) бюджет graceful shutdown (default config.GracefulShutdownTimeout).
	Graceful time.Duration
}

// RobotProcessDependencies — внешние зависимости общей сборки процесса. Core-компоненты
// (book, executor, streams wiring, reducer, supervisor и callbacks) всегда собираются одним builder.
type RobotProcessDependencies struct {
	Container        *Container
	Store            *store.Store
	Positions        *store.PositionStore
	Orders           *store.OrderStore
	Trades           *store.TradeStore
	Securities       *store.SecuritiesStore
	AccountEvents    *store.AccountEventStore
	AccountSnapshots *store.AccountSnapshotStore
	OrderPlacer      order_management.OrderPlacer
	TradesReader     interface {
		GetTrades(context.Context, string) ([]*events.TradeEvent, error)
	}
	Asset                 finamclient.AssetService
	Latest                finamclient.LatestCandlesProvider
	PriceProvider         *provider.RealtimePriceCandleProvider
	OrderStreamProvider   *order_stream.OrderStreamProvider
	TradeStreamProvider   *order_stream.TradeStreamProvider
	AccountStreamProvider *account_stream.AccountStreamProvider
	// t-53 (phase-4 task-4.2): store'ы raw intake/attribution — raw ledger фактов, durable реестр
	// source passes (REQ-019) и audit-реестр external dispositions (REQ-011).
	RawTrades       *store.RawTradeStore
	RawSourcePasses *store.RawSourcePassStore
	RawDispositions *store.RawTradeDispositionStore
}

// DefaultRobotProcessConfig возвращает конфиг процесса с дефолтами из окружения/констант.
func DefaultRobotProcessConfig() *RobotProcessConfig {
	cfg := &RobotProcessConfig{
		LogDir:     orEnv("LOG_DIR", "logs"),
		LogFile:    "process.log",
		Timeframe:  marketdata.TimeFrame_TIME_FRAME_M1,
		Supervisor: config.DefaultSupervisorConfig(),
		Health:     config.DefaultHealthConfig(),
		Recovery:   config.DefaultRecoveryConfig(),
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
			if err := applyHealthBlock(cfg.Health, data); err != nil {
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
	// Валидация health-блока (t-26): невалидные значения (<=0) — ошибка старта (AC-HAPPY.9/AC-EDGE.5).
	if err := cfg.Health.Validate(); err != nil {
		return errors.Wrap(err, "invalid health config")
	}
	// Валидация recovery-блока (t-34/8.6): невалидные параметры bounded-окна восстановления — ошибка старта.
	if cfg.Recovery == nil {
		cfg.Recovery = config.DefaultRecoveryConfig()
	}
	if err := cfg.Recovery.Validate(); err != nil {
		return errors.Wrap(err, "invalid recovery config")
	}
	return nil
}

// applySupervisorBlock извлекает из полного YAML-документа процесса подузел `supervisor:` и
// применяет его к конфигу (остальные блоки процесса игнорируются).
func applySupervisorBlock(c *config.SupervisorConfig, data []byte) error {
	block, err := yamlBlock(data, "supervisor")
	if err != nil || block == nil {
		return err
	}
	return c.ApplyYAML(block)
}

// applyHealthBlock извлекает из полного YAML-документа процесса подузел `health:` и применяет его
// к конфигу (t-26; отсутствие блока — не ошибка, остаются дефолты; валидация — в ApplyProcessConfig).
func applyHealthBlock(c *config.HealthConfig, data []byte) error {
	block, err := yamlBlock(data, "health")
	if err != nil || block == nil {
		return err
	}
	return c.ApplyYAML(block)
}

// yamlBlock возвращает содержимое подузла `key` корневого YAML-маппинга документа процесса
// (nil, nil — если блока нет либо документ не маппинг).
func yamlBlock(data []byte, key string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, errors.Wrap(err, "failed to parse process config yaml")
	}
	if len(doc.Content) == 0 {
		return nil, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, nil
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value != key {
			continue
		}
		block, err := yaml.Marshal(root.Content[i+1])
		if err != nil {
			return nil, errors.Wrap(err, "failed to marshal "+key+" block")
		}
		return block, nil
	}
	return nil, nil
}

// RobotProcess — собранный один раз общий слой процесса. Bootstrap владеет этими ресурсами;
// Runner/супервизор получают ссылки. Supervisor повторно используется в main.RobotService/RunManager —
// доступны через Container (RobotProcess.Container).
type RobotProcess struct {
	Container    *Container
	Logger       *zap.Logger
	AsyncBus     *events.AsyncBus
	Executor     *executor.Executor
	Book         *position.PositionBook
	Provider     *provider.RealtimePriceCandleProvider
	Securities   *store.SecuritiesStore
	Asset        finamclient.AssetService
	Latest       finamclient.LatestCandlesProvider
	AccountID    string
	Timeframe    marketdata.TimeFrame
	Metrics      *monitoring.Metrics
	Recorder     *monitoring.TradingRecorder
	Panics       *monitoring.PanicMetrics   // t-26 (D.11/D.12): last-resort main + per-робот
	Health       *monitoring.HealthRegistry // t-26 (E.14): для /healthz/readyz/health/robots (фаза 8)
	Supervisor   *supervisor.Supervisor
	OrderPlacer  order_management.OrderPlacer
	OrderStream  *order_stream.OrderStreamProvider // t-32 разд. 4: общий stream заявок счёта
	OrderHandler *order_stream.OrderStreamHandler  // t-32 разд. 4: обработчик стрима → книга
	// t-34, фаза 6 (task-6.1): поток сделок счёта → трейд-лента (жизнь = процесс), по образцу заявок.
	TradeStream  *order_stream.TradeStreamProvider
	TradeHandler *order_stream.TradeStreamHandler
	// t-53 (phase-4, task-4.1/4.2): наблюдаемость raw intake/quarantine (счётчики + pull-gauge +
	// QuarantineReport) и операторский путь external disposition (минимальный контракт REQ-011).
	RawIntake      *monitoring.RawIntakeMetrics
	RawDisposition *attribution.ExternalDispositionService
	// t-35: поток счёта → журнал/снепшот размера счёта (жизнь = процесс). AccountReducer — single-author
	// состояния; стартует в DIY-слоении, Stop из main (require 6/17).
	AccountStream     *account_stream.AccountStreamProvider
	AccountReducer    *account_stream.AccountReducer
	AccountReconciler *account_reconciler.Coordinator
	// StopCancel — единственный механизм «реального стопа» процесса (t-34/8.1, AC-ERR.1): при фатальном
	// сбое персиста трейда вызывает корневой cancel() процесса (main), Supervisor.Run возвращается и идёт
	// graceful shutdown. Nil до регистрации из main. Ре-арм TradeStreamOK/TradeLensOK — через Health.
	StopCancel      context.CancelFunc
	identityMu      sync.RWMutex
	accountIdentity account_stream.GenerationIdentity
	catchUpMu       sync.RWMutex
	lastCatchUp     account_reconciler.Result
	startMu         sync.Mutex
	started         bool
	closed          bool
}

// BuildRobotProcess собирает ОДИН общий слой процесса из контейнера (R1.1, AC-HAPPY.1). Учитывает,
// что FINAM_API_KEY должен быть задан (контейнер строит finam-клиент только при ключе). Ошибки
// сборки — фатальны для процесса (невалидная компоновка не маскируется).
func (c *Container) BuildRobotProcess(ctx context.Context, cfg *RobotProcessConfig) (*RobotProcess, error) {
	if cfg == nil {
		cfg = DefaultRobotProcessConfig()
	}
	deps, err := c.RobotProcessDependencies(cfg)
	if err != nil {
		return nil, err
	}
	return BuildRobotProcessWithDependencies(ctx, cfg, deps)
}

func BuildRobotProcessWithDependencies(ctx context.Context, cfg *RobotProcessConfig, deps RobotProcessDependencies) (*RobotProcess, error) {
	if cfg == nil {
		return nil, errors.New("robot process config is nil")
	}
	if cfg.Recovery == nil || cfg.Supervisor == nil || cfg.Health == nil {
		return nil, errors.New("robot process config is incomplete")
	}
	if err := types.ValidateAccountID(cfg.AccountID); err != nil {
		return nil, errors.Wrap(err, "invalid process account")
	}
	if err := validateRobotProcessDependencies(deps); err != nil {
		return nil, err
	}
	c := deps.Container
	if c == nil {
		c = New()
		c.Register("store", deps.Store)
		c.Register("positionStore", deps.Positions)
		c.Register("orderStore", deps.Orders)
		c.Register("tradeStore", deps.Trades)
		c.Register("securitiesStore", deps.Securities)
		c.Register("accountEventStore", deps.AccountEvents)
		c.Register("accountSnapshotStore", deps.AccountSnapshots)
		c.Register("rawTradeStore", deps.RawTrades)
		c.Register("rawSourcePassStore", deps.RawSourcePasses)
		c.Register("rawTradeDispositionStore", deps.RawDispositions)
	}

	logger, err := NewProcessLogger(cfg)
	if err != nil {
		return nil, errors.Wrap(err, "failed to build process logger")
	}
	processBuilt := false
	var asyncBus *events.AsyncBus
	defer func() {
		if processBuilt {
			return
		}
		if asyncBus != nil {
			asyncBus.Close(context.Background(), cfg.Graceful)
		}
		_ = logger.Sync()
	}()

	accountID := cfg.AccountID
	robotService := trading_robot.NewRobotService(accountID, deps.Store.Robots)
	runManager := trading_robot.NewRunManager(accountID, deps.Store.Runs)
	c.Register("robotService", robotService)
	c.Register("runManager", runManager)

	// Метрики торгового пути (R6.26, обратная совместимость): единый рекордер регистрируется в общий
	// /metrics и провязывается в фасад (per-робот, через RunnerProcessDeps.Recorder), Executor и
	// async-слой (AC-HAPPY.13). Новые коллекторы/хелсчеки не добавляются (t-26).
	metricsM := monitoring.NewMetrics(deps.Store, deps.Positions, accountID)
	rec := metricsM.NewTradingRecorder(accountID)
	positionMetrics, accountStateMetrics := newAccountScopedMetrics(metricsM, accountID)
	supMetrics := metricsM.NewSupervisorMetrics(accountID)                                            // control-plane (t-26, AC-HAPPY.3)
	priceStreamMetrics := metricsM.NewPriceStreamMetrics(accountID)                                   // ценовые метрики (t-26, AC-HAPPY.4)
	orderStreamMetrics := metricsM.NewOrderStreamMetrics()                                            // метрики стрима заявок (t-32, AC-HAPPY-STREAM.9)
	tradeStreamMetrics := metricsM.NewTradeStreamMetrics()                                            // метрики потока сделок (t-34, task-6.1, AC-HAPPY.9)
	tradeLensMetrics := metricsM.NewTradeLensMetrics(accountID)                                       // метрики трейд-ленты (t-34, task-6.4, треб. 21)
	panicMetrics := metricsM.NewPanicMetrics(accountID)                                               // паник-счётчики (t-26, D.11/D.12)
	rawIntakeMetrics := metricsM.NewRawIntakeMetrics(accountID, deps.RawTrades, deps.RawSourcePasses) // t-53 (task-4.1): исходы intake/attribution/late-apply + pull-gauge quarantine
	runMetrics := metricsM.NewRunMetrics()                                                            // учёт запусков (t-26, J.29/AC-HAPPY.14)
	runManager.SetRunsMetrics(runMetrics)
	healthReg := metricsM.NewHealthRegistry(accountID) // общий реестр здоровья (t-26, E.14)
	// t-26 (E.17): статические singleton-флаги процесса для /readyz. Динамические — у процесса:
	// SupervisorAlive выставляет main вокруг supervisor.Run (liveness).
	healthReg.SetProcess(monitoring.ProcessHealth{
		DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true,
		// t-34, task-6.4: трейд-лента в норме по умолчанию; деградацию (exhausted/unconverged) отражаем
		// через SetTradeStreamOK/SetTradeLensOK (T-38/T-39 — grace-граница).
		TradeStreamOK: true, TradeLensOK: true,
		// t-35, require 16/AC-HAPPY.9: поток счёта в норме по умолчанию; деградацию отражаем
		// через SetAccountStreamOK (reconnect → true, onLost/исчерпание → false).
		AccountStreamOK: true,
	})

	// Асинхронная in-memory шина торгового пути: общий воркер-слой; recorder/метрики (AC-HAPPY.13).
	asyncBus = events.NewAsyncBus(ctx, logger)
	asyncBus.SetAsyncMetrics(rec)
	asyncBus.SetPanicCounter(panicMetrics) // t-26 (D.11): паника chain — per-робот счётчик

	// Executor — единственный исполнитель заявок (общий на процесс, M4); вызывается воркером фасада inline.
	ex, err := executor.NewExecutor(deps.OrderPlacer, deps.Orders, logger)
	if err != nil {
		return nil, errors.Wrap(err, "failed to build executor")
	}
	ex.SetMetricsRecorder(rec)

	// Собираемый общий слой процесса (для колбэков, ссылающихся на процесс: фатальный стоп AC-ERR.1).
	var proc *RobotProcess

	// Позиционная книга + per-робот фасады (фасады создаёт Runner через BuildFacade). ОДНА книга на процесс.
	// lastDayGate — предохранитель «не открывать в последний день обращения» (t-46): книга отклоняет
	// IntentOpen в день LastDayOfAppeal независимо от стратегии (fail-open при сбое/отсутствии security).
	book := position.NewPositionBook(accountID,
		position.BindPositionStore(accountID, deps.Positions),
		position.BindLocalOrders(accountID, deps.Orders),
		brokerOrderReader{accountID: accountID, placer: deps.OrderPlacer}, risk_management.NewFixedAllocationRisk(),
		&lastDayNoOpenGate{securities: deps.Securities, logger: logger}, logger)
	book.SetPositionMetrics(positionMetrics)
	// Трейд-лента (t-34, провязка → фаза 6): стор, источник восстановления исполнений, наблюдаемость.
	// Единый автор агрегатов позиции — трейд-лента (треб. 8/20); без стора ApplyTrade фатальны.
	book.SetTradeStore(position.BindTradesStore(accountID, deps.Trades)) // finam_trades (task-4.1; AC-ERR.1: персист трейда обязателен)
	// Восстановление исполнений счёта (task-5.1, AC-HAPPY.9): адаптер AccountService.GetTrades →
	// []*events.TradeEvent через ToTradeEvent; окно/лимит из конфига recovery (8.6, треб. 16, best-effort).
	book.SetTradesReader(deps.TradesReader)
	book.SetTradeRecoveryMetrics(rec)          // AC-HAPPY.10: retried_total / duration_seconds
	book.SetTradeLensMetrics(tradeLensMetrics) // task-6.4, треб. 21
	// Параметры bounded-окна восстановления исполнений из конфига recovery (t-34/8.6, Доработка 3).
	// Единый источник; связь recovery_retry_budget ≤ grace — T-38/T-39.
	book.SetTradeRecoveryBudget(cfg.Recovery.MaxAttempts, cfg.Recovery.BackoffBase, cfg.Recovery.BackoffCap)
	// Гибридная политика эскалации (t-34/8.1, требования/AC обновлены): рассинхрон объёмов после сходимости
	// (AC-ERR.6) → readiness-деградация (TradeLensOK=false) + CRITICAL-лог, процесс жив. liveness/healthz не
	// трогаем; реальная grace-граница — T-38/T-39 (флаг-деградация заложена уже сейчас).
	book.SetOnCriticalTrade(func(err error) {
		healthReg.SetTradeLensOK(false)
		logger.Error("CRITICAL trade lens escalation (AC-ERR.6 volume mismatch): readiness degraded (TradeLensOK=false)",
			zap.Error(err), zap.String("account", accountID))
	})
	// Ре-арм readiness трейд-ленты (t-34/8.2): успешный recalc-пересчёт без рассинхрона → лента снова здрава
	// (без ре-арма единожды деградировавший /readyz остаётся KO навсегда).
	book.SetOnTradeLensHealthy(func() {
		healthReg.SetTradeLensOK(true)
	})
	// t-53 (phase-4, task-4.2): сборка пути raw intake → ledger → late attribution и провязка в книгу
	// ДО старта трафика. Intake сохраняет факт в raw ledger ДО атрибуции (CON-002); robot-эффекты
	// создаёт только существующий T-34 apply (CON-003): EvidenceSource/TradeApplier resolver'а — ТА ЖЕ
	// книга (тот же evidence-lookup, что live-путь, и тот же apply-путь, без дублирования логики).
	rawIntakeStack := buildRawIntakeStack(deps.RawTrades, deps.RawSourcePasses, deps.RawDispositions, book, logger, rawIntakeMetrics)
	rawIntakeStack.wireBook(book)
	// (t-34/8.1, AC-ERR.1) ФАТАЛЬНЫЙ сбой персиста трейда → РЕАЛЬНЫЙ стоп процесса (StopCancel = корневой
	// cancel из main, Supervisor.Run возвращается → graceful shutdown) + readiness-KO + CRITICAL. До стопа
	// bounded-ретрай персиста (8.3) исчерпан — факт исполнения не теряется молча (fail-closed по AC-ERR.1).
	book.SetOnFatalPersist(func(err error) {
		healthReg.SetTradeLensOK(false)
		logger.Error("CRITICAL trade persist failure (AC-ERR.1) — fatal, stopping process",
			zap.Error(err), zap.String("account", accountID))
		if proc != nil && proc.StopCancel != nil {
			proc.StopCancel()
		}
	})

	// Ценовой провайдер — общий мультисимвольный слой (shared-stream per-symbol); переведён на zap (R6.29).
	priceProvider := deps.PriceProvider
	priceProvider.SetLogger(logger)
	priceProvider.SetPriceStreamMetrics(priceStreamMetrics) // t-26, AC-HAPPY.4

	// Стрим заявок счёта (t-32, разд. 4): общий поток на счёт + обработчик → книгу. Потребитель заявок —
	// PositionBook (position manager), а не робот, поэтому жизнь стрима = жизнь ПРОЦЕССА: Start один раз
	// здесь (установление стрима + подписка process-level хендлера), Stop — при остановке процесса (main).
	// Обработчик (OrderStreamHandler) — account-wide (слушает заявки ВСЕХ роботов счёта и маршрутизирует
	// по метке) и подписывается ОДИН раз на процесс (SetOrderHandler, НЕ из per-робот Runner).
	orderStreamProvider := deps.OrderStreamProvider
	orderStreamProvider.SetLogger(logger)
	orderStreamProvider.SetOrderStreamMetrics(orderStreamMetrics) // t-32, AC-HAPPY-STREAM.9
	orderStreamHandler := order_stream.NewOrderStreamHandler(book, logger)
	orderStreamHandler.SetOnQuantityFailure(func(_ context.Context, failure *types.QuantityFailure) {
		logger.Error("CRITICAL invalid live order quantity; stopping process",
			zap.String("account", failure.AccountID), zap.String("source", failure.Source),
			zap.String("order_id", failure.OrderID), zap.String("exec_id", failure.ExecID),
			zap.String("reason", failure.Reason))
		if proc == nil || proc.StopCancel == nil {
			logger.Error("fatal live order quantity receiver has no process StopCancel",
				zap.String("account", failure.AccountID))
			return
		}
		proc.StopCancel()
	})
	orderStreamProvider.SetOrderHandler(orderStreamHandler)
	// Process-level Start: подъём стрима счёта на жизнь процесса. onLost — единый process-wide колбэк
	// потери потока (AC-ERR-STREAM.1): ре-арм гейтов reconciled ВСЕХ роботов счёта + GetOrders-сверка
	// счёта (GetOrders-fallback вернёт сведённость, AC-EDGE-RESTORE.1/3). Сверка фоновая, не фатальна.
	// context.WithoutCancel — сверка доигрывает даже на отменённом при остановке ctx.

	// Поток сделок счёта (трейд-лента, t-34, фаза 6 / task-6.1): общий поток отправки на счёт + обработчик
	// → книгу (ApplyTrade). Потребитель сделок — PositionBook (единый автор метрик позиции), поэтому жизнь
	// стрима = жизнь ПРОЦЕССА: Start один раз здесь, Stop — при остановке процесса (main). onLost — потеря
	// потока сделок: трактуется метриками (trade_stream exhausted) и, при исчерпании, НЕ фатальна (деградация
	// через позиционную сверку T-38/T-39; live-обработка продолжается по другим путям).
	tradeStreamProvider := deps.TradeStreamProvider
	tradeStreamProvider.SetLogger(logger)
	tradeStreamProvider.SetTradeStreamMetrics(tradeStreamMetrics) // t-34, task-6.1, AC-HAPPY.9
	tradeStreamHandler := order_stream.NewTradeStreamHandler(book, logger)
	tradeStreamProvider.SetTradeHandler(tradeStreamHandler)
	// t-53 (phase-4, task-4.2): live intake (до apply в SendTrade) и ротация live-pass (generation per
	// live-сессия, CON-011) — тот же gateway, что у книги; провязка ДО Start стрима (Start в main).
	rawIntakeStack.wireTradeStream(tradeStreamProvider, tradeStreamHandler)
	// Re-arm readiness стрима сделок (t-34/8.2): успешный reconnect снимает флаг TradeStreamOK (иначе
	// единожды деградировавший /readyz остаётся KO навсегда после восстановления потока).
	tradeStreamProvider.SetOnReconnected(func() {
		healthReg.SetTradeStreamOK(true)
	})
	// onLost — колбэк потери потока сделок: исчерпание reconnect (trade_stream exhausted) → деградация
	// РЕADINESS (TradeStreamOK=false, Доработка 4; liveness/healthz остаётся зелёным — робот жив, не крашится).

	// Поток счёта — размер счёта (t-35, require 6/16/17, AC-HAPPY.1/8/9): поток SubscribeAccount +
	// редуктор (single-author состояния). Жизнь стрима = жизнь ПРОЦЕССА: Start один раз здесь (после
	// ордерного/трейд-стрима), Stop — при остановке процесса (main). Reducer — приёмник кадров (провайдер
	// рассылает через очередь), стартует с процессом. readyz: AccountStreamOK (per t-34 TradeStreamOK) —
	// потеря потока счёта (источника истины риск-аллокации) деградирует /readyz, liveness зелёный.
	accountStreamMetrics := metricsM.NewAccountStreamMetrics() // t-35, AC-HAPPY.8
	accountStreamProvider := deps.AccountStreamProvider
	accountStreamProvider.SetLogger(logger)
	accountStreamProvider.SetAccountStreamMetrics(accountStreamMetrics)
	reducer := account_stream.NewAccountReducer(accountID, deps.AccountEvents, deps.AccountSnapshots,
		account_stream.WithReducerLogger(logger),
		account_stream.WithMetrics(accountStreamMetrics),
		account_stream.WithAccountStateMetrics(accountStateMetrics),
		account_stream.WithAccountSecurities(deps.Securities)) // пороги — дефолт (PriceTolerance 1e-6, PriceThreshold 0);
	// метрики saved/deduped событий по счёту (trading_account_events_*).
	accountStreamProvider.SetConsumer(reducer)
	// re-arm readiness на успешный reconnect (AC-HAPPY.9): иначе деградировавший /readyz остался бы KO.
	accountStreamProvider.SetOnReconnected(func() {
		healthReg.SetAccountStreamOK(true)
	})
	// onLost — исчерпание reconnect потока счёта → деградация РЕADINESS (AccountStreamOK=false,
	// AC-HAPPY.9/AC-ERR.1; liveness зелёный — робот жив, не крашится).

	pd := supervisor.RunnerProcessDeps{
		Book:       book,
		Bus:        asyncBus,
		Exec:       ex,
		Provider:   priceProvider,
		Securities: deps.Securities,
		Asset:      deps.Asset,
		Latest:     deps.Latest,
		AccountID:  accountID,
		Timeframe:  cfg.Timeframe,
		Logger:     logger,
		Recorder:   rec,
		Panics:     panicMetrics, // t-26 (D.11/D.12): движок/наблюдатель/супервизор/main
		// t-32: стрим заявок счёта Runner НЕ использует (потребитель — книга, жизнь стрима = процесс:
		// Start/Stop в DI/main). Здесь только период фоновой символьной GetOrders-сверки (fallback).
		ConvergeInterval: 30 * time.Second,
	}

	sup := supervisor.NewSupervisorWithProcessDeps(
		cfg.Supervisor, robotService, runManager, asyncBus, pd, cfg.Graceful, logger,
		newInstanceID(), supMetrics, cfg.Health, healthReg, assetSchedule{asset: deps.Asset})

	proc = &RobotProcess{
		Container:    c,
		Logger:       logger,
		AsyncBus:     asyncBus,
		Executor:     ex,
		Book:         book,
		Provider:     priceProvider,
		Securities:   deps.Securities,
		Asset:        pd.Asset,
		Latest:       pd.Latest,
		AccountID:    accountID,
		Timeframe:    cfg.Timeframe,
		Metrics:      metricsM,
		Recorder:     rec,
		Panics:       panicMetrics,
		Health:       healthReg,
		Supervisor:   sup,
		OrderPlacer:  deps.OrderPlacer,
		OrderStream:  orderStreamProvider,
		OrderHandler: orderStreamHandler,
		TradeStream:  tradeStreamProvider,
		TradeHandler: tradeStreamHandler,
		// t-35: поток счёта (размер счёта) — жизнь процесса; Stop из main (require 6).
		AccountStream:  accountStreamProvider,
		AccountReducer: reducer,
		// t-53 (phase-4, task-4.1/4.2): наблюдаемость raw intake/quarantine и операторский путь
		// external disposition (минимальный контракт REQ-011/CON-010).
		RawIntake:      rawIntakeMetrics,
		RawDisposition: rawIntakeStack.disposition,
	}
	proc.AccountReconciler = account_reconciler.New(account_reconciler.Config{Timeout: 15 * time.Second, Attempts: 3, RetryDelay: 200 * time.Millisecond},
		func(string) account_reconciler.GenerationIdentity {
			return toReconcileIdentity(proc.currentAccountIdentity())
		},
		func(ctx context.Context, accountID string) account_reconciler.SourceOutcome {
			return reconcileSourceOutcome(proc.Book.ReconcileFromOrdersForCatchUp(ctx, accountID))
		},
		func(ctx context.Context, accountID string) account_reconciler.SourceOutcome {
			complete, err := proc.Book.ReconcileFromTradesForCatchUp(ctx, accountID)
			if err != nil {
				return reconcileSourceOutcome(err)
			}
			if !complete {
				return account_reconciler.SourceOutcome{Status: account_reconciler.SourceIncomplete, Applied: true}
			}
			return account_reconciler.SourceOutcome{Status: account_reconciler.SourceApplied, Applied: true}
		},
	)
	accountStreamProvider.SetGenerationProvider(func(string) account_stream.GenerationIdentity { return proc.currentAccountIdentity() })
	processBuilt = true
	return proc, nil
}

func validateRobotProcessDependencies(deps RobotProcessDependencies) error {
	switch {
	case deps.Store == nil:
		return errors.New("robot process store is required")
	case deps.Positions == nil:
		return errors.New("robot process positions store is required")
	case deps.Orders == nil:
		return errors.New("robot process orders store is required")
	case deps.Trades == nil:
		return errors.New("robot process trades store is required")
	case deps.Securities == nil:
		return errors.New("robot process securities store is required")
	case deps.AccountEvents == nil:
		return errors.New("robot process account events store is required")
	case deps.AccountSnapshots == nil:
		return errors.New("robot process account snapshots store is required")
	case deps.RawTrades == nil:
		return errors.New("robot process raw trades store is required")
	case deps.RawSourcePasses == nil:
		return errors.New("robot process raw source passes store is required")
	case deps.RawDispositions == nil:
		return errors.New("robot process raw trade dispositions store is required")
	case deps.OrderPlacer == nil:
		return errors.New("robot process order placer is required")
	case deps.TradesReader == nil:
		return errors.New("robot process trades reader is required")
	case deps.Asset == nil:
		return errors.New("robot process asset service is required")
	case deps.Latest == nil:
		return errors.New("robot process latest candles provider is required")
	case deps.PriceProvider == nil:
		return errors.New("robot process price provider is required")
	case deps.OrderStreamProvider == nil:
		return errors.New("robot process order stream is required")
	case deps.TradeStreamProvider == nil:
		return errors.New("robot process trade stream is required")
	case deps.AccountStreamProvider == nil:
		return errors.New("robot process account stream is required")
	default:
		return nil
	}
}

// Start поднимает process-level producers только после успешного применения проверанного config snapshot.
// StopCancel обязан быть провязан заранее: любой fatal producer callback должен уметь остановить процесс.
func (p *RobotProcess) Start(ctx context.Context) error {
	if p == nil {
		return errors.New("robot process is nil")
	}
	p.startMu.Lock()
	defer p.startMu.Unlock()
	if p.closed {
		return errors.New("robot process is closed")
	}
	if p.started {
		return nil
	}
	if p.StopCancel == nil {
		return errors.New("robot process StopCancel must be set before start")
	}

	p.AccountReducer.Start()
	if err := p.OrderStream.Start(p.AccountID, func() {
		p.Book.ResetAllGates()
		go func() {
			p.runAccountCatchUp(ctx, "order stream loss")
		}()
	}); err != nil {
		p.AccountReducer.Stop()
		return errors.Wrap(err, "failed to start account order stream")
	}
	if err := p.TradeStream.Start(p.AccountID, func() {
		p.Health.SetTradeStreamOK(false)
		p.Logger.Warn("account trade stream lost: trade feed degraded until position convergence (T-38/T-39)",
			zap.String("account", p.AccountID))
		go p.runAccountCatchUp(ctx, "trade stream loss")
	}); err != nil {
		_ = p.OrderStream.Stop()
		p.AccountReducer.Stop()
		return errors.Wrap(err, "failed to start account trade stream")
	}
	if err := p.AccountStream.Start(p.AccountID, p.AccountReducer, func() {
		p.Health.SetAccountStreamOK(false)
		p.Logger.Warn("account stream lost: account-size source (SubscribeAccount) degraded — readiness KO, liveness green",
			zap.String("account", p.AccountID))
	}); err != nil {
		_ = p.TradeStream.Stop()
		_ = p.OrderStream.Stop()
		p.AccountReducer.Stop()
		return errors.Wrap(err, "failed to start account stream")
	}

	p.started = true
	// Startup и stream-loss используют общий process coordinator. Неполный coverage не объявляется success.
	p.runAccountCatchUp(ctx, "startup")
	return nil
}

// SetAccountGenerationIdentity передаёт t-41 полный snapshot поколений обеим границам fencing.
func (p *RobotProcess) SetAccountGenerationIdentity(identity account_stream.GenerationIdentity) {
	p.identityMu.Lock()
	p.accountIdentity = identity
	p.identityMu.Unlock()
	if p.AccountReducer != nil {
		p.AccountReducer.SetGenerationIdentity(identity)
	}
}

func (p *RobotProcess) currentAccountIdentity() account_stream.GenerationIdentity {
	p.identityMu.RLock()
	defer p.identityMu.RUnlock()
	return p.accountIdentity
}

// CatchUpAccount запускает единый process-level догон и возвращает раздельные исходы Order/Trade.
func (p *RobotProcess) CatchUpAccount(ctx context.Context) account_reconciler.Result {
	if p.AccountReconciler == nil {
		return account_reconciler.Result{Err: errors.New("account reconciler is not configured")}
	}
	result := p.AccountReconciler.CatchUp(ctx, account_reconciler.Key{AccountID: p.AccountID, Identity: toReconcileIdentity(p.currentAccountIdentity())})
	p.catchUpMu.Lock()
	p.lastCatchUp = result
	p.catchUpMu.Unlock()
	return result
}

// AccountRecoveryReady требует полного catch-up и live apply ack для одной актуальной identity.
func (p *RobotProcess) AccountRecoveryReady() bool {
	identity := p.currentAccountIdentity()
	p.catchUpMu.RLock()
	result := p.lastCatchUp
	p.catchUpMu.RUnlock()
	if result.Key.AccountID != p.AccountID || result.Key.Identity != toReconcileIdentity(identity) || !result.Successful() || p.AccountReducer == nil {
		return false
	}
	read := p.AccountReducer.ReadAccountState()
	return read.Fresh && read.Identity == identity && read.CurrentIdentity == identity
}

func toReconcileIdentity(identity account_stream.GenerationIdentity) account_reconciler.GenerationIdentity {
	return account_reconciler.GenerationIdentity{Auth: identity.AuthGeneration, Transport: identity.TransportGeneration, Subscription: identity.SubscriptionGeneration}
}

func reconcileSourceOutcome(err error) account_reconciler.SourceOutcome {
	if err == nil {
		return account_reconciler.SourceOutcome{Status: account_reconciler.SourceApplied, Applied: true}
	}
	var sourceErr *position.ReconciliationError
	if errors.As(err, &sourceErr) && sourceErr.Stage == position.ReconciliationRead {
		return account_reconciler.SourceOutcome{Status: account_reconciler.SourceReadFailed, Err: err}
	}
	return account_reconciler.SourceOutcome{Status: account_reconciler.SourceApplyFailed, Err: err}
}

func (p *RobotProcess) runAccountCatchUp(ctx context.Context, cause string) {
	result := p.CatchUpAccount(ctx)
	if !result.Successful() {
		p.Logger.Warn("account catch-up did not prove complete source coverage", zap.String("cause", cause), zap.Any("result", result))
	}
}

// Close идемпотентно освобождает process-level producers и shared async resources.
func (p *RobotProcess) Close(ctx context.Context, graceful time.Duration) {
	if p == nil {
		return
	}
	p.startMu.Lock()
	if p.closed {
		p.startMu.Unlock()
		return
	}
	p.closed = true
	p.startMu.Unlock()

	if p.AccountStream != nil {
		if err := p.AccountStream.Stop(); err != nil && p.Logger != nil {
			p.Logger.Warn("account stream stop on process shutdown failed", zap.Error(err))
		}
	}
	if p.AccountReducer != nil {
		p.AccountReducer.Stop()
	}
	if p.TradeStream != nil {
		if err := p.TradeStream.Stop(); err != nil && p.Logger != nil {
			p.Logger.Warn("trade stream stop on process shutdown failed", zap.Error(err))
		}
	}
	if p.OrderStream != nil {
		if err := p.OrderStream.Stop(); err != nil && p.Logger != nil {
			p.Logger.Warn("order stream stop on process shutdown failed", zap.Error(err))
		}
	}
	if p.AsyncBus != nil {
		if graceful <= 0 {
			graceful = time.Second
		}
		if err := p.AsyncBus.Close(ctx, graceful); err != nil && p.Logger != nil {
			p.Logger.Warn("async bus close on process shutdown failed", zap.Error(err))
		}
	}
}

// rawIntakeStack — собранный путь t-53 raw intake → ledger → late attribution (t-53, phase-4
// task-4.2). Единственная точка сборки: stores phase-1 → raw_intake (Service/Coordinator/Gateway) →
// attribution (AttributionService/LateResolver/ExternalDispositionService). Robot-эффектов путь не
// создаёт (CON-003): apply выполняет только существующий T-34 apply-путь книги.
type rawIntakeStack struct {
	gateway *raw_intake.Gateway
	// lateResolver — best-effort резолвер unresolved-фактов после catch-up, включая неполный проход (trade_recovery).
	lateResolver *attribution.LateResolver
	// disposition — операторский путь external disposition (минимальный контракт REQ-011/CON-010);
	// доступен из RobotProcess.RawDisposition для диагностики/backoffice.
	disposition *attribution.ExternalDispositionService
}

// rawTradeLedger — raw trade ledger как его потребляют оба сервиса стека: durable intake
// (raw_intake.RawTradeStore) и статус-машина attribution (attribution.AttributionStore).
// Реализация — *store.RawTradeStore.
type rawTradeLedger interface {
	raw_intake.RawTradeStore
	attribution.AttributionStore
	attribution.ReplayObservationStore
}

// buildRawIntakeStack собирает intake/attribution-стек поверх store-зависимостей и провязывает
// метрики (task-4.1: *monitoring.RawIntakeMetrics — trading_raw_* в общий /metrics реестр).
// book — EvidenceSource и TradeApplier late resolver'а: ТОТ ЖЕ evidence-lookup, что у live-пути
// apply (resolveAttribution, без повторного угадывания), и ТОТ ЖЕ apply-путь T-34 (CON-002/003).
func buildRawIntakeStack(
	trades rawTradeLedger,
	passes raw_intake.SourcePassStore,
	dispositions attribution.DispositionStore,
	book *position.PositionBook,
	logger *zap.Logger,
	metrics *monitoring.RawIntakeMetrics,
) *rawIntakeStack {
	svc := raw_intake.NewService(trades, logger)
	coordinator := raw_intake.NewCoordinator(passes, logger)
	gateway := raw_intake.NewGateway(svc, coordinator)
	attrService := attribution.NewAttributionService(trades, logger)
	resolver := attribution.NewLateResolver(attrService, book, book, logger)
	resolver.SetReplayRecorder(attribution.NewReplayRecorder(trades, coordinator))
	disposition := attribution.NewExternalDispositionService(attrService, dispositions, logger)
	if metrics != nil {
		svc.SetMetrics(metrics)
		resolver.SetMetrics(metrics)
		disposition.SetMetrics(metrics)
	}
	return &rawIntakeStack{gateway: gateway, lateResolver: resolver, disposition: disposition}
}

// wireBook провязывает стек в PositionBook ДО старта трафика (task-4.2, интерпретация phase-2):
// catch-up/replay intake (pass до GetTrades, REQ-019) и best-effort late resolver после успешного
// catch-up. nil-защита phase-2/3 внутри книги сохраняется.
func (s *rawIntakeStack) wireBook(book *position.PositionBook) {
	book.SetRawIntake(s.gateway)
	book.SetLateAttributionResolver(s.lateResolver)
}

// wireTradeStream провязывает стек в live-путь ДО Start стрима: durable intake каждого live-факта
// (до apply в SendTrade, REQ-001/003) и наблюдателя live-сессий (generation per pass/reconnect,
// CON-011: Start/успешный reconnect → новый pass, исчерпание → failed, стоп → completed).
func (s *rawIntakeStack) wireTradeStream(provider *order_stream.TradeStreamProvider, handler *order_stream.TradeStreamHandler) {
	handler.SetTradeRawIntake(s.gateway)
	handler.SetStoredTradeApplier(s.lateResolver)
	provider.SetLivePassObserver(s.gateway)
}

// newAccountScopedMetrics создаёт ровно по одному helper каждого нового process-scope набора.
// Отдельная функция удерживает DI-инвариант и позволяет проверить общую account-атрибуцию без Finam/БД.
func newAccountScopedMetrics(metrics *monitoring.Metrics, accountID string) (*monitoring.PositionMetrics, *monitoring.AccountStateMetrics) {
	return metrics.NewPositionMetrics(accountID), metrics.NewAccountStateMetrics(accountID)
}

// assetSchedule — адаптер finamclient.AssetService.GetSchedule → supervisor.Session (для staleness F.18).
// Приводит gRPC-расписание к узкому срезу (Type/Start/End), не таща proto-типы в supervisor.
type assetSchedule struct {
	asset finamclient.AssetService
}

// Sessions возвращает сессии символа в срезе supervisor (OPEN/CLOSED с интервалами).
func (a assetSchedule) Sessions(ctx context.Context, symbol string) ([]supervisor.Session, error) {
	resp, err := a.asset.GetSchedule(ctx, symbol)
	if err != nil {
		return nil, err
	}
	ss := resp.GetSessions()
	if len(ss) == 0 {
		return nil, nil
	}
	out := make([]supervisor.Session, 0, len(ss))
	for _, s := range ss {
		if s == nil {
			continue
		}
		sess := supervisor.Session{Type: s.GetType()}
		if iv := s.GetInterval(); iv != nil {
			if st := iv.GetStartTime(); st != nil {
				sess.Start = st.AsTime()
			}
			if et := iv.GetEndTime(); et != nil {
				sess.End = et.AsTime()
			}
		}
		out = append(out, sess)
	}
	return out, nil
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

// SeedRobots применяет уже проверенный immutable snapshot и для каждого вызывает
// RobotService.EnsureRunning (→ Status=running; AC-HAPPY.2, уважение ручного стопа AC-HAPPY.17).
// Невалидный/нечитаемый YAML — пропускает с логом (AC-EDGE.2), процесс и остальные seed'ы живы.
// Дубль символа между конфигами ДОПУСКАЕТСЯ (shared-stream, AC-EDGE.14) — блокировки тут нет.
func (p *RobotProcess) SeedRobots(ctx context.Context, configs trading_robot.RobotConfigSet) error {
	return applyRobotConfigs(ctx, p.Logger, p.AccountID, configs, p.Container.RobotService().EnsureRunning)
}

func applyRobotConfigs(
	ctx context.Context,
	logger *zap.Logger,
	accountID string,
	configs trading_robot.RobotConfigSet,
	ensure func(context.Context, *trading_robot.RobotConfig) (*store.Robot, error),
) error {
	if logger == nil {
		logger = zap.NewNop()
	}
	for _, diagnostic := range configs.Diagnostics() {
		fields := []zap.Field{
			zap.String("reason", diagnostic.Reason),
			zap.String("source", diagnostic.Source),
		}
		if diagnostic.AccountID != "" {
			fields = append(fields, zap.String("account", diagnostic.AccountID))
		}
		if diagnostic.Name != "" {
			fields = append(fields, zap.String("name", diagnostic.Name))
		}
		logger.Warn("seed: robot config outcome", fields...)
	}
	selected := configs.Configs()
	if len(selected) == 0 {
		return nil
	}

	for _, rc := range selected {
		if rc == nil || rc.AccountID != accountID {
			return errors.Errorf("seed config account does not match process account %q", accountID)
		}
		robot, serr := ensure(ctx, rc)
		if serr != nil {
			logger.Error("seed: не удалось зарегистрировать робота",
				zap.String("account", rc.AccountID), zap.String("name", rc.Name), zap.Error(serr))
			return errors.Wrapf(serr, "seed robot %q", rc.Name)
		}
		// Робот мог вернуться в стоп-статусе (stopped/error/pending_stop): EnsureRunning НЕ воскрешает
		// ручной стоп (AC-HAPPY.17), поэтому при развёртывании этот робот НЕ запустится. Явный Warn —
		// чтобы отсутствие запуска не читалось как сбой/зависание. (terminated восстанавливается в
		// running внутри EnsureRunning, сюда попадания нет.)
		if robot.Status != store.RobotStatusRunning {
			logger.Warn("seed: робот НЕ будет запущен — желаемый статус не running (ручной стоп/ошибка)",
				zap.String("account", rc.AccountID), zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name),
				zap.String("symbol", robot.Symbol), zap.String("status", string(robot.Status)),
				zap.Stringp("last_error", robot.LastError), // t-37 R10/AC-HAPPY.9: причина последнего краха
				zap.String("hint", "stopped/error/pending_stop не воскрешаются seed'ом; для запуска переведите желаемое состояние в running через backoffice/БД"))
			continue
		}
		logger.Info("seed: робот желаемого состояния зарегистрирован",
			zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name),
			zap.String("symbol", robot.Symbol), zap.String("status", string(robot.Status)))
	}
	return nil
}

// brokerOrderReader — адаптер order_management.OrderPlacer → position.OrdersReader (V-17):
// приводит grpc-ответ заявок к DTO-срезу position.BrokerOrder; живёт у композитного корня, чтобы
// position-пакет не зависел от grpc-контейнера. (Перенесён из бывшего cmd/trading_robot/main.go.)
type brokerOrderReader struct {
	accountID string
	placer    order_management.OrderPlacer
}

// GetOrders читает заявки счёта и приводит их к срезу, достаточному для классификации draft.
func (b brokerOrderReader) GetOrders(ctx context.Context, accountID string) ([]position.BrokerOrder, error) {
	if accountID == "" || accountID != b.accountID {
		return nil, errors.Errorf("broker order request account %q does not match bound account %q", accountID, b.accountID)
	}
	resp, err := b.placer.GetOrders(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, nil
	}
	out := make([]position.BrokerOrder, 0, len(resp.GetOrders()))
	for _, st := range resp.GetOrders() {
		if st == nil {
			continue
		}
		if order := st.GetOrder(); order != nil && (order.GetAccountId() == "" || order.GetAccountId() != accountID) {
			return nil, errors.Errorf("broker order payload account %q does not match request account %q", order.GetAccountId(), accountID)
		}
		bo := position.BrokerOrder{
			ID:         st.OrderId,
			ExecID:     st.ExecId, // исходный source-scoped контекст; атрибуция использует только OrderId
			Status:     st.Status,
			TransactAt: protoTsTime(st.TransactAt),
			AcceptAt:   protoTsTime(st.AcceptAt),
		}
		if st.Order != nil {
			bo.Comment = st.Order.Comment // метка robotID:positionID:side (12g)
		}
		var raw *string
		if v := st.GetExecutedQuantity(); v != nil {
			value := v.GetValue()
			raw = &value
		}
		filled, err := types.ParseOptionalQuantity(raw, accountID, "get_orders", true)
		if err != nil {
			var failure *types.QuantityFailure
			if errors.As(err, &failure) {
				failure.OrderID = st.GetOrderId()
				failure.ExecID = st.GetExecId()
			}
			return nil, errors.Wrap(err, "invalid filled quantity in GetOrders snapshot")
		}
		bo.FilledQuantity = filled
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

// brokerTradesReader — адаптер finamclient.AccountService → position.tradesReader (t-34, task-5.1/6.4):
// восстанавливает исполнения счёта через GetTrades за окно и приводит вендорные AccountTrade к
// []*events.TradeEvent единой конвертацией ToTradeEvent. Живёт у композитного корня, чтобы пакет
// position не зависел от grpc-контейнера (по образцу brokerOrderReader).
type brokerTradesReader struct {
	accountID string
	svc       finamclient.AccountService
	window    [2]time.Time // start/end окна восстановления (best-effort, треб. 16; из конфига recovery, 8.6)
	limit     int32        // лимит строк GetTrades (конфиг recovery, 8.6; 0 — брокерский дефолт)
}

// GetTrades читает исполнения счёта за окно и приводит их к событиям трейд-ленты.
func (b brokerTradesReader) GetTrades(ctx context.Context, accountID string) ([]*events.TradeEvent, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if accountID == "" || accountID != b.accountID {
		return nil, errors.Errorf("broker trade request account %q does not match bound account %q", accountID, b.accountID)
	}
	resp, err := b.svc.GetTrades(ctx, accountID, b.window[0], b.window[1], b.limit)
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, nil
	}
	trades := resp.GetTrades()
	out := make([]*events.TradeEvent, 0, len(trades))
	var invalid error
	for _, t := range trades {
		ev, verr := order_stream.ValidateTradeEvent(accountID, t)
		if verr != nil {
			invalid = verr
			continue
		}
		if ev != nil {
			out = append(out, ev)
		}
	}
	if invalid != nil {
		if len(out) == 0 {
			return nil, invalid
		}
		return out, &events.PartialTradeBatchError{Trades: out, Cause: invalid}
	}
	return out, nil
}

// tradesRecoveryWindow — окно восстановления исполнений из конфига recovery (t-34/8.6): последние
// window часов (best-effort, треб. 16/AC-HAPPY.9 — брокер не гарантирует окно; повторы дедуплицируются
// по trade_id).
func tradesRecoveryWindow(window time.Duration) [2]time.Time {
	if window <= 0 {
		window = 24 * time.Hour
	}
	now := time.Now().UTC()
	return [2]time.Time{now.Add(-window), now}
}
