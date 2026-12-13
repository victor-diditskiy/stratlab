package di

import (
	"database/sql"
	"sync"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	trading "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
	tsreport "github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// Container DI-контейнер для управления зависимостями
type Container struct {
	services map[string]interface{}
	mu       sync.RWMutex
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
