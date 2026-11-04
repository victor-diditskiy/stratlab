package di

import (
	"database/sql"
	"sync"

	trading "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
	finam "github.com/victor-diditskiy/go-finam-grpc"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/account_stream"
	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_stream"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	tsreport "github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// Container DI-контейнер для управления зависимостями
type Container struct {
	services map[string]interface{}
	mu       sync.RWMutex
}

// RobotProcessDependencies подготавливает production adapters для общего builder-а.
// Offline tests передают этот же bundle непосредственно через fake источники.
func (c *Container) RobotProcessDependencies(cfg *RobotProcessConfig) (RobotProcessDependencies, error) {
	if c == nil || cfg == nil || cfg.Recovery == nil {
		return RobotProcessDependencies{}, errors.New("robot process config/container is incomplete")
	}
	if !c.Has("finamClient") {
		return RobotProcessDependencies{}, errors.New("FINAM_API_KEY is required to build production robot dependencies")
	}
	client := c.FinamClient()
	return RobotProcessDependencies{
		Container: c, Store: c.Store(), Positions: c.Positions(), Orders: c.Orders(), Trades: c.Trades(),
		Securities: c.SecuritiesStore(), AccountEvents: c.AccountEvents(), AccountSnapshots: c.AccountSnapshots(),
		RawTrades: c.RawTrades(), RawSourcePasses: c.RawSourcePasses(), RawDispositions: c.RawDispositions(),
		OrderPlacer: order_management.NewOrderPlacer(client, cfg.AccountID),
		TradesReader: brokerTradesReader{accountID: cfg.AccountID, svc: client.NewAccountServiceClient(),
			window: tradesRecoveryWindow(cfg.Recovery.Window), limit: cfg.Recovery.Limit},
		Asset: client.NewAssetServiceClient(), Latest: c.LatestCandlesProvider(),
		PriceProvider: c.RealtimePriceCandleProvider(), OrderStreamProvider: c.OrderStreamProvider(),
		TradeStreamProvider: c.TradeStreamProvider(), AccountStreamProvider: c.AccountStreamProvider(),
	}, nil
}

// New создаёт новый контейнер
func New() *Container {
	return &Container{
		services: make(map[string]interface{}),
	}
}

// Register добавляет сервис по имени
func (c *Container) Register(name string, service interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.services[name] = service
}

// Resolve возвращает зарегистрированный сервис
func (c *Container) Resolve(name string) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	service, exists := c.services[name]
	if !exists {
		return nil, errors.Errorf("service '%s' not found", name)
	}
	return service, nil
}

// MustResolve аналог Resolve с паникой при ошибке
func (c *Container) MustResolve(name string) interface{} {
	service, err := c.Resolve(name)
	if err != nil {
		panic(err)
	}
	return service
}

// Has проверяет, зарегистрирован ли сервис
func (c *Container) Has(name string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, exists := c.services[name]
	return exists
}

// Типизированные методы для удобного доступа к сервисам

// DB возвращает подключение к БД
func (c *Container) DB() *sql.DB {
	return c.MustResolve("db").(*sql.DB)
}

// DividendStore возвращает DividendStore
func (c *Container) DividendStore() store.DividendStore {
	return c.MustResolve("dividendStore").(store.DividendStore)
}

// PriceCandleStore возвращает PriceCandleStore
func (c *Container) PriceCandleStore() store.PriceCandleStoreInterface {
	return c.MustResolve("priceCandleStore").(store.PriceCandleStoreInterface)
}

// SecuritiesStore возвращает SecuritiesStore
func (c *Container) SecuritiesStore() *store.SecuritiesStore {
	return c.MustResolve("securitiesStore").(*store.SecuritiesStore)
}

// ExecutionStore возвращает ExecutionStore
func (c *Container) ExecutionStore() *store.ExecutionStore {
	return c.MustResolve("executionStore").(*store.ExecutionStore)
}

// DealStore возвращает DealStore
func (c *Container) DealStore() *store.DealStore {
	return c.MustResolve("dealStore").(*store.DealStore)
}

// ReportStore возвращает ReportStore
func (c *Container) ReportStore() *store.ReportStore {
	return c.MustResolve("reportStore").(*store.ReportStore)
}

// ReportGenerator возвращает ReportGenerator
func (c *Container) ReportGenerator() *tsreport.ReportGenerator {
	return c.MustResolve("reportGenerator").(*tsreport.ReportGenerator)
}

// TSFactory возвращает trading_system/factory.Factory
func (c *Container) TSFactory() *trading.Factory {
	return c.MustResolve("tsFactory").(*trading.Factory)
}

// TSExecutor возвращает TradingSystemExecutor
func (c *Container) TSExecutor() *trading_system.TradingSystemExecutor {
	return c.MustResolve("tsExecutor").(*trading_system.TradingSystemExecutor)
}

// FeatureImportanceStore возвращает FeatureImportanceStore
func (c *Container) FeatureImportanceStore() *store.FeatureImportanceStore {
	return c.MustResolve("featureImportanceStore").(*store.FeatureImportanceStore)
}

// DivFarmingTS возвращает DivFarmingTS
func (c *Container) DivFarmingTS() trading_system.TradingSystem {
	return c.MustResolve("divFarmingTS").(trading_system.TradingSystem)
}

// DivFarmingLongTS возвращает DivFarmingLongTS
func (c *Container) DivFarmingLongTS() trading_system.TradingSystem {
	return c.MustResolve("divFarmingLongTS").(trading_system.TradingSystem)
}

// DivFarmingMomentumTS возвращает DivFarmingMomentumTS
func (c *Container) DivFarmingMomentumTS() trading_system.TradingSystem {
	return c.MustResolve("divFarmingMomentumTS").(trading_system.TradingSystem)
}

// FuturesUniversalClassicTS возвращает FuturesUniversalClassicTS
func (c *Container) FuturesUniversalClassicTS() trading_system.TradingSystem {
	return c.MustResolve("futuresUniversalClassicTS").(trading_system.TradingSystem)
}

// FuturesSimpleTS возвращает FuturesSimpleTS
func (c *Container) FuturesSimpleTS() trading_system.TradingSystem {
	return c.MustResolve("futuresSimpleTS").(trading_system.TradingSystem)
}

// FuturesRTC возвращает FuturesRTC TS
func (c *Container) FuturesRTC() trading_system.TradingSystem {
	return c.MustResolve("futuresRTC").(trading_system.TradingSystem)
}

// MultiStrategyTS возвращает MultiStrategyTS
func (c *Container) MultiStrategyTS() trading_system.TradingSystem {
	return c.MustResolve("multiStrategyTS").(trading_system.TradingSystem)
}

// ============= Зависимости trading-робота =============

// FinamClient возвращает клиент Finam
func (c *Container) FinamClient() *finam.Client {
	return c.MustResolve("finamClient").(*finam.Client)
}

// ClientAdapter возвращает адаптер над клиентом Finam
func (c *Container) ClientAdapter() *provider.RealClientAdapter {
	return c.MustResolve("clientAdapter").(*provider.RealClientAdapter)
}

// LatestCandlesProvider возвращает провайдер последних свечей
func (c *Container) LatestCandlesProvider() finamclient.LatestCandlesProvider {
	return c.MustResolve("latestCandlesProvider").(finamclient.LatestCandlesProvider)
}

// Deprecated: Store возвращает устаревший корневой store-доступ (роботы, запуски, отчёты).
// Для позиций/ордеров/трейдов/исполнений используйте отдельные аксессоры Positions()/Orders()/Trades()/Executions().
func (c *Container) Store() *store.Store {
	return c.MustResolve("store").(*store.Store)
}

// Positions возвращает стор позиций (R3, самостоятельный — см. deprecated store.Store).
func (c *Container) Positions() *store.PositionStore {
	return c.MustResolve("positionStore").(*store.PositionStore)
}

// Orders возвращает стор ордеров (R3.3, самостоятельный).
func (c *Container) Orders() *store.OrderStore {
	return c.MustResolve("orderStore").(*store.OrderStore)
}

// Trades возвращает стор трейд-ленты (t-34, task-1.2; единый автор метрик).
func (c *Container) Trades() *store.TradeStore {
	return c.MustResolve("tradeStore").(*store.TradeStore)
}

// Executions возвращает стор исполнений (самостоятельный).
func (c *Container) Executions() *store.ExecutionStore {
	return c.MustResolve("executionStore").(*store.ExecutionStore)
}

// RobotService возвращает сервис жизненного цикла робота (t-20, R1).
func (c *Container) RobotService() *trading_robot.RobotService {
	return c.MustResolve("robotService").(*trading_robot.RobotService)
}

// RunManager возвращает менеджер запусков робота (t-20, R2).
func (c *Container) RunManager() *trading_robot.RunManager {
	return c.MustResolve("runManager").(*trading_robot.RunManager)
}

// RealtimePriceCandleProvider возвращает провайдер потоковых цен
func (c *Container) RealtimePriceCandleProvider() *provider.RealtimePriceCandleProvider {
	return c.MustResolve("realTimeCandlesProvider").(*provider.RealtimePriceCandleProvider)
}

// OrderStreamProvider возвращает провайдер потока заявок счёта (t-32, разд. 4).
func (c *Container) OrderStreamProvider() *order_stream.OrderStreamProvider {
	return c.MustResolve("orderStreamProvider").(*order_stream.OrderStreamProvider)
}

// TradeStreamProvider возвращает провайдер потока сделок счёта (t-34, фаза 6).
func (c *Container) TradeStreamProvider() *order_stream.TradeStreamProvider {
	return c.MustResolve("tradeStreamProvider").(*order_stream.TradeStreamProvider)
}

// AccountEvents возвращает стор журнала событий счёта (t-35, require 12, самостоятельный).
func (c *Container) AccountEvents() *store.AccountEventStore {
	return c.MustResolve("accountEventStore").(*store.AccountEventStore)
}

// AccountSnapshots возвращает стор снепшотов счёта (t-35, require 12, самостоятельный).
func (c *Container) AccountSnapshots() *store.AccountSnapshotStore {
	return c.MustResolve("accountSnapshotStore").(*store.AccountSnapshotStore)
}

// RawTrades возвращает стор raw trade ledger (t-53, phase-1 task-1.1; самостоятельный).
func (c *Container) RawTrades() *store.RawTradeStore {
	return c.MustResolve("rawTradeStore").(*store.RawTradeStore)
}

// RawSourcePasses возвращает стор durable реестра source passes (t-53, REQ-019; самостоятельный).
func (c *Container) RawSourcePasses() *store.RawSourcePassStore {
	return c.MustResolve("rawSourcePassStore").(*store.RawSourcePassStore)
}

// RawDispositions возвращает стор audit-реестра external dispositions (t-53, REQ-011; самостоятельный).
func (c *Container) RawDispositions() *store.RawTradeDispositionStore {
	return c.MustResolve("rawTradeDispositionStore").(*store.RawTradeDispositionStore)
}

// AccountStreamProvider возвращает провайдер потока счёта (t-35, за гейтом FINAM_API_KEY).
func (c *Container) AccountStreamProvider() *account_stream.AccountStreamProvider {
	return c.MustResolve("accountStreamProvider").(*account_stream.AccountStreamProvider)
}
