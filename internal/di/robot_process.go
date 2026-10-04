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

	"github.com/shopspring/decimal"
	"github.com/victor-diditskiy/finam-downloader/internal/account_stream"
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
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_stream"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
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
	// t-35: поток счёта → журнал/снепшот размера счёта (жизнь = процесс). AccountReducer — single-author
	// состояния; стартует в DIY-слоении, Stop из main (require 6/17).
	AccountStream  *account_stream.AccountStreamProvider
	AccountReducer *account_stream.AccountReducer
	// StopCancel — единственный механизм «реального стопа» процесса (t-34/8.1, AC-ERR.1): при фатальном
	// сбое персиста трейда вызывает корневой cancel() процесса (main), Supervisor.Run возвращается и идёт
	// graceful shutdown. Nil до регистрации из main. Ре-арм TradeStreamOK/TradeLensOK — через Health.
	StopCancel context.CancelFunc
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
	metricsM := monitoring.NewMetrics(c.Store(), c.Positions(), accountID)
	rec := metricsM.NewTradingRecorder(accountID)
	positionMetrics, accountStateMetrics := newAccountScopedMetrics(metricsM, accountID)
	supMetrics := metricsM.NewSupervisorMetrics(accountID)          // control-plane (t-26, AC-HAPPY.3)
	priceStreamMetrics := metricsM.NewPriceStreamMetrics(accountID) // ценовые метрики (t-26, AC-HAPPY.4)
	orderStreamMetrics := metricsM.NewOrderStreamMetrics()          // метрики стрима заявок (t-32, AC-HAPPY-STREAM.9)
	tradeStreamMetrics := metricsM.NewTradeStreamMetrics()          // метрики потока сделок (t-34, task-6.1, AC-HAPPY.9)
	tradeLensMetrics := metricsM.NewTradeLensMetrics(accountID)     // метрики трейд-ленты (t-34, task-6.4, треб. 21)
	panicMetrics := metricsM.NewPanicMetrics(accountID)             // паник-счётчики (t-26, D.11/D.12)
	runMetrics := metricsM.NewRunMetrics()                          // учёт запусков (t-26, J.29/AC-HAPPY.14)
	c.RunManager().SetRunsMetrics(runMetrics)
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
	asyncBus := events.NewAsyncBus(ctx, logger)
	asyncBus.SetAsyncMetrics(rec)
	asyncBus.SetPanicCounter(panicMetrics) // t-26 (D.11): паника chain — per-робот счётчик

	orderPlacer := order_management.NewOrderPlacer(c.FinamClient(), accountID)

	// Executor — единственный исполнитель заявок (общий на процесс, M4); вызывается воркером фасада inline.
	ex, err := executor.NewExecutor(orderPlacer, c.Orders(), logger)
	if err != nil {
		return nil, errors.Wrap(err, "failed to build executor")
	}
	ex.SetMetricsRecorder(rec)

	// Собираемый общий слой процесса (для колбэков, ссылающихся на процесс: фатальный стоп AC-ERR.1).
	var proc *RobotProcess

	// Позиционная книга + per-робот фасады (фасады создаёт Runner через BuildFacade). ОДНА книга на процесс.
	// lastDayGate — предохранитель «не открывать в последний день обращения» (t-46): книга отклоняет
	// IntentOpen в день LastDayOfAppeal независимо от стратегии (fail-open при сбое/отсутствии security).
	book := position.NewPositionBook(c.Positions(), c.Orders(), brokerOrderReader{placer: orderPlacer}, risk_management.NewFixedAllocationRisk(), &lastDayNoOpenGate{securities: c.SecuritiesStore(), logger: logger}, logger)
	// Трейд-лента (t-34, провязка → фаза 6): стор, источник восстановления исполнений, наблюдаемость.
	// Единый автор агрегатов позиции — трейд-лента (треб. 8/20); без стора ApplyTrade фатальны.
	book.SetPositionMetrics(positionMetrics)
	book.SetTradeStore(c.Trades()) // finam_trades (task-4.1; AC-ERR.1: персист трейда обязателен)
	// Восстановление исполнений счёта (task-5.1, AC-HAPPY.9): адаптер AccountService.GetTrades →
	// []*events.TradeEvent через ToTradeEvent; окно/лимит из конфига recovery (8.6, треб. 16, best-effort).
	book.SetTradesReader(brokerTradesReader{
		svc:    c.FinamClient().NewAccountServiceClient(),
		window: tradesRecoveryWindow(cfg.Recovery.Window),
		limit:  cfg.Recovery.Limit,
	})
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
	priceProvider := c.RealtimePriceCandleProvider()
	priceProvider.SetLogger(logger)
	priceProvider.SetPriceStreamMetrics(priceStreamMetrics) // t-26, AC-HAPPY.4

	// Стрим заявок счёта (t-32, разд. 4): общий поток на счёт + обработчик → книгу. Потребитель заявок —
	// PositionBook (position manager), а не робот, поэтому жизнь стрима = жизнь ПРОЦЕССА: Start один раз
	// здесь (установление стрима + подписка process-level хендлера), Stop — при остановке процесса (main).
	// Обработчик (OrderStreamHandler) — account-wide (слушает заявки ВСЕХ роботов счёта и маршрутизирует
	// по метке) и подписывается ОДИН раз на процесс (SetOrderHandler, НЕ из per-робот Runner).
	orderStreamProvider := c.OrderStreamProvider()
	orderStreamProvider.SetLogger(logger)
	orderStreamProvider.SetOrderStreamMetrics(orderStreamMetrics) // t-32, AC-HAPPY-STREAM.9
	orderStreamHandler := order_stream.NewOrderStreamHandler(book, logger)
	orderStreamProvider.SetOrderHandler(orderStreamHandler)
	// Process-level Start: подъём стрима счёта на жизнь процесса. onLost — единый process-wide колбэк
	// потери потока (AC-ERR-STREAM.1): ре-арм гейтов reconciled ВСЕХ роботов счёта + GetOrders-сверка
	// счёта (GetOrders-fallback вернёт сведённость, AC-EDGE-RESTORE.1/3). Сверка фоновая, не фатальна.
	// context.WithoutCancel — сверка доигрывает даже на отменённом при остановке ctx.
	if err := orderStreamProvider.Start(accountID, func() {
		book.ResetAllGates()
		go func() {
			if rerr := book.ReconcileFromOrders(context.WithoutCancel(ctx), accountID); rerr != nil {
				logger.Warn("account order stream lost: post-loss reconcile failed", zap.Error(rerr))
			}
		}()
	}); err != nil {
		return nil, errors.Wrap(err, "failed to start account order stream")
	}

	// Поток сделок счёта (трейд-лента, t-34, фаза 6 / task-6.1): общий поток отправки на счёт + обработчик
	// → книгу (ApplyTrade). Потребитель сделок — PositionBook (единый автор метрик позиции), поэтому жизнь
	// стрима = жизнь ПРОЦЕССА: Start один раз здесь, Stop — при остановке процесса (main). onLost — потеря
	// потока сделок: трактуется метриками (trade_stream exhausted) и, при исчерпании, НЕ фатальна (деградация
	// через позиционную сверку T-38/T-39; live-обработка продолжается по другим путям).
	tradeStreamProvider := c.TradeStreamProvider()
	tradeStreamProvider.SetLogger(logger)
	tradeStreamProvider.SetTradeStreamMetrics(tradeStreamMetrics) // t-34, task-6.1, AC-HAPPY.9
	tradeStreamHandler := order_stream.NewTradeStreamHandler(book, logger)
	tradeStreamProvider.SetTradeHandler(tradeStreamHandler)
	// Re-arm readiness стрима сделок (t-34/8.2): успешный reconnect снимает флаг TradeStreamOK (иначе
	// единожды деградировавший /readyz остаётся KO навсегда после восстановления потока).
	tradeStreamProvider.SetOnReconnected(func() {
		healthReg.SetTradeStreamOK(true)
	})
	// onLost — колбэк потери потока сделок: исчерпание reconnect (trade_stream exhausted) → деградация
	// РЕADINESS (TradeStreamOK=false, Доработка 4; liveness/healthz остаётся зелёным — робот жив, не крашится).
	if err := tradeStreamProvider.Start(accountID, func() {
		healthReg.SetTradeStreamOK(false)
		logger.Warn("account trade stream lost: trade feed degraded until position convergence (T-38/T-39)",
			zap.String("account", accountID))
	}); err != nil {
		return nil, errors.Wrap(err, "failed to start account trade stream")
	}

	// Поток счёта — размер счёта (t-35, require 6/16/17, AC-HAPPY.1/8/9): поток SubscribeAccount +
	// редуктор (single-author состояния). Жизнь стрима = жизнь ПРОЦЕССА: Start один раз здесь (после
	// ордерного/трейд-стрима), Stop — при остановке процесса (main). Reducer — приёмник кадров (провайдер
	// рассылает через очередь), стартует с процессом. readyz: AccountStreamOK (per t-34 TradeStreamOK) —
	// потеря потока счёта (источника истины риск-аллокации) деградирует /readyz, liveness зелёный.
	accountStreamMetrics := metricsM.NewAccountStreamMetrics() // t-35, AC-HAPPY.8
	accountStreamProvider := c.AccountStreamProvider()
	accountStreamProvider.SetLogger(logger)
	accountStreamProvider.SetAccountStreamMetrics(accountStreamMetrics)
	reducer := account_stream.NewAccountReducer(accountID, c.AccountEvents(), c.AccountSnapshots(),
		account_stream.WithReducerLogger(logger),
		account_stream.WithMetrics(accountStreamMetrics),
		account_stream.WithAccountStateMetrics(accountStateMetrics),
		account_stream.WithAccountSecurities(c.SecuritiesStore())) // пороги — дефолт (PriceTolerance 1e-6, PriceThreshold 0);
	// метрики saved/deduped событий по счёту (trading_account_events_*).
	reducer.Start()
	accountStreamProvider.SetConsumer(reducer)
	// re-arm readiness на успешный reconnect (AC-HAPPY.9): иначе деградировавший /readyz остался бы KO.
	accountStreamProvider.SetOnReconnected(func() {
		healthReg.SetAccountStreamOK(true)
	})
	// onLost — исчерпание reconnect потока счёта → деградация РЕADINESS (AccountStreamOK=false,
	// AC-HAPPY.9/AC-ERR.1; liveness зелёный — робот жив, не крашится).
	if err := accountStreamProvider.Start(accountID, reducer, func() {
		healthReg.SetAccountStreamOK(false)
		logger.Warn("account stream lost: account-size source (SubscribeAccount) degraded — readiness KO, liveness green",
			zap.String("account", accountID))
	}); err != nil {
		return nil, errors.Wrap(err, "failed to start account stream")
	}

	// Восстановление исполнений счёта при старте процесса (task-5.1, AC-HAPPY.9): одноразовый
	// GetTrades-pull (sync.Once) с bounded-ретраем brokerretry; нефатально (AC-ERR.2) — при сбое
	// роботы продолжают live-обработку, агрегаты догоняются позиционной сверкой (T-38/T-39).
	if rerr := book.ReconcileFromTrades(context.WithoutCancel(ctx), accountID); rerr != nil {
		logger.Warn("startup trade recovery incomplete (non-fatal); live feed continues",
			zap.String("account", accountID), zap.Error(rerr))
	}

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
		Panics:     panicMetrics, // t-26 (D.11/D.12): движок/наблюдатель/супервизор/main
		// t-32: стрим заявок счёта Runner НЕ использует (потребитель — книга, жизнь стрима = процесс:
		// Start/Stop в DI/main). Здесь только период фоновой символьной GetOrders-сверки (fallback).
		ConvergeInterval: 30 * time.Second,
	}

	sup := supervisor.NewSupervisorWithProcessDeps(
		cfg.Supervisor, c.RobotService(), c.RunManager(), asyncBus, pd, cfg.Graceful, logger,
		newInstanceID(), supMetrics, cfg.Health, healthReg, assetSchedule{asset: c.FinamClient().NewAssetServiceClient()})

	proc = &RobotProcess{
		Container:    c,
		Logger:       logger,
		AsyncBus:     asyncBus,
		Executor:     ex,
		Book:         book,
		Provider:     priceProvider,
		Securities:   c.SecuritiesStore(),
		Asset:        pd.Asset,
		Latest:       pd.Latest,
		AccountID:    accountID,
		Timeframe:    cfg.Timeframe,
		Metrics:      metricsM,
		Recorder:     rec,
		Panics:       panicMetrics,
		Health:       healthReg,
		Supervisor:   sup,
		OrderPlacer:  orderPlacer,
		OrderStream:  orderStreamProvider,
		OrderHandler: orderStreamHandler,
		TradeStream:  tradeStreamProvider,
		TradeHandler: tradeStreamHandler,
		// t-35: поток счёта (размер счёта) — жизнь процесса; Stop из main (require 6).
		AccountStream:  accountStreamProvider,
		AccountReducer: reducer,
	}
	return proc, nil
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
				zap.String("file", f), zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name),
				zap.String("symbol", robot.Symbol), zap.String("status", string(robot.Status)),
				zap.Stringp("last_error", robot.LastError), // t-37 R10/AC-HAPPY.9: причина последнего краха
				zap.String("hint", "stopped/error/pending_stop не воскрешаются seed'ом; для запуска переведите желаемое состояние в running через backoffice/БД"))
			continue
		}
		p.Logger.Info("seed: робот желаемого состояния зарегистрирован",
			zap.String("robot_id", robot.ID), zap.String("robot_name", robot.Name),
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
			ExecID:     st.ExecId, // связка OrderId/ExecId одной заявки (t-42, баг №2): атрибуция по любому ключу
			Status:     st.Status,
			TransactAt: protoTsTime(st.TransactAt),
			AcceptAt:   protoTsTime(st.AcceptAt),
		}
		if st.Order != nil {
			bo.Comment = st.Order.Comment // метка robotID:positionID:side (12g)
		}
		// t-32 (разд. 4, треб. 15): исполненный объём заявки из OrderState.ExecutedQuantity — авторитет
		// остатка после частичного закрытия (write-through) и fallback GetOrders.
		if v := st.ExecutedQuantity; v != nil && v.GetValue() != "" {
			if d, err := decimal.NewFromString(v.GetValue()); err == nil {
				bo.FilledQuantity = d.IntPart()
			}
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

// brokerTradesReader — адаптер finamclient.AccountService → position.tradesReader (t-34, task-5.1/6.4):
// восстанавливает исполнения счёта через GetTrades за окно и приводит вендорные AccountTrade к
// []*events.TradeEvent единой конвертацией ToTradeEvent. Живёт у композитного корня, чтобы пакет
// position не зависел от grpc-контейнера (по образцу brokerOrderReader).
type brokerTradesReader struct {
	svc    finamclient.AccountService
	window [2]time.Time // start/end окна восстановления (best-effort, треб. 16; из конфига recovery, 8.6)
	limit  int32        // лимит строк GetTrades (конфиг recovery, 8.6; 0 — брокерский дефолт)
}

// GetTrades читает исполнения счёта за окно и приводит их к событиям трейд-ленты.
func (b brokerTradesReader) GetTrades(ctx context.Context, accountID string) ([]*events.TradeEvent, error) {
	resp, err := b.svc.GetTrades(ctx, accountID, b.window[0], b.window[1], b.limit)
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, nil
	}
	trades := resp.GetTrades()
	out := make([]*events.TradeEvent, 0, len(trades))
	for _, t := range trades {
		if ev := order_stream.ToTradeEvent(accountID, t); ev != nil {
			out = append(out, ev)
		}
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

func newAccountScopedMetrics(metrics *monitoring.Metrics, accountID string) (*monitoring.PositionMetrics, *monitoring.AccountStateMetrics) {
	return metrics.NewPositionMetrics(accountID), metrics.NewAccountStateMetrics(accountID)
}
