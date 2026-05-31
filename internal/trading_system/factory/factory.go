package trading

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

// Factory is the core trading engine that creates deals using DealFactory
type Factory struct {
	tradingSystems map[trading_system.TradingSystemName]trading_system.TradingSystem
	activeSystem   trading_system.TradingSystemName
}

// NewFactory creates a new trading factory instance with the specified trading systems
func NewFactory(tradingSystems ...trading_system.TradingSystem) *Factory {
	systemsMap := make(map[trading_system.TradingSystemName]trading_system.TradingSystem)

	for _, ts := range tradingSystems {
		systemsMap[ts.Name()] = ts
	}

	return &Factory{
		tradingSystems: systemsMap,
		activeSystem:   "", // No active system by default
	}
}

// WithTradingSystem sets the active trading system by name
func (f *Factory) WithTradingSystem(name trading_system.TradingSystemName) (*Factory, error) {
	if _, exists := f.tradingSystems[name]; !exists {
		return nil, errors.Errorf("trading system '%s' not found. Available systems: %v", name, f.getAvailableSystems())
	}
	f.activeSystem = name
	return f, nil
}

// Execute runs the trading factory with the configured trading system
func (f *Factory) Execute(ctx context.Context, tickers []string, from, to time.Time) ([]*deals.Deal, error) {
	// Validate trading system
	if len(f.tradingSystems) == 0 {
		return nil, errors.New("no trading systems registered: must provide at least one trading system when creating Factory")
	}

	if f.activeSystem == "" {
		return nil, errors.New("no trading system selected: call WithTradingSystem() first")
	}

	tradingSystem, exists := f.tradingSystems[f.activeSystem]
	if !exists {
		return nil, errors.Errorf("trading system '%s' not found. Available systems: %v", f.activeSystem, f.getAvailableSystems())
	}

	// Execute trading system (it uses its own config loaded in constructor)
	return tradingSystem.Execute(ctx, tickers, from, to)
}

// GetTradingSystem returns the active trading system
func (f *Factory) GetTradingSystem() (trading_system.TradingSystem, error) {
	ts, ok := f.tradingSystems[f.activeSystem]
	if !ok {
		return nil, errors.New("active trading system not found")
	}
	return ts, nil
}

// getAvailableSystems returns a list of available trading system names
func (f *Factory) getAvailableSystems() []trading_system.TradingSystemName {
	systems := make([]trading_system.TradingSystemName, 0, len(f.tradingSystems))
	for name := range f.tradingSystems {
		systems = append(systems, name)
	}
	return systems
}

// SetPriceCache устанавливает price cache для всех ТС
func (f *Factory) SetPriceCache(priceCache *cache.PriceCachePool) {
	for _, ts := range f.tradingSystems {
		if tsWithCache, ok := ts.(interface{ SetPriceCache(*cache.PriceCachePool) }); ok {
			tsWithCache.SetPriceCache(priceCache)
		}
	}
}

// ListTradingSystems returns all registered trading systems
func (f *Factory) ListTradingSystems() map[trading_system.TradingSystemName]string {
	systems := make(map[trading_system.TradingSystemName]string)
	for name, ts := range f.tradingSystems {
		systems[name] = string(ts.Name())
	}
	return systems
}

// TradingSystemsDeps contains dependencies for creating trading systems
type TradingSystemsDeps struct {
	MomentumConfigPath      string
	SimpleConfigPath        string
	FuturesSimpleConfigPath string

	MomentumStore    store.MomentumStoreInterface
	PriceStore       store.PriceCandleStoreInterface
	TradingDateStore store.TradingDateStoreInterface
	SecuritiesStore  store.SecuritiesStoreInterface
	StoreDB          *store.Store
	ReportGenerator  *report.ReportGenerator
}

// WithDeps creates a new Factory with the specified trading systems and dependencies
// This method allows creating trading systems that require store dependencies
func WithDeps(deps TradingSystemsDeps) (*Factory, error) {
	var systems []trading_system.TradingSystem

	// Create MomentumTS if momentum store is provided and config path is set
	if deps.MomentumStore != nil && deps.PriceStore != nil && deps.TradingDateStore != nil && deps.MomentumConfigPath != "" {
		momentumTS, err := trading_system.NewMomentumTS(
			deps.MomentumConfigPath,
			deps.MomentumStore,
			deps.PriceStore,
			deps.TradingDateStore,
			deps.StoreDB,
		)
		if err != nil {
			return nil, errors.Wrap(err, "failed to create MomentumTS")
		}
		systems = append(systems, momentumTS)
	}

	// Create SimpleTS if price store is provided and config path is set
	if deps.PriceStore != nil && deps.SimpleConfigPath != "" {
		/*
			simpleTS, err := trading_system.NewSimpleTS(deps.SimpleConfigPath, deps.PriceStore)
			if err != nil {
				return nil, errors.Wrap(err, "failed to create SimpleTS")
			}
			systems = append(systems, simpleTS)
		*/
	}

	// Create FuturesSimpleTS if price store and securities store are provided and config path is set
	if deps.PriceStore != nil && deps.SecuritiesStore != nil && deps.FuturesSimpleConfigPath != "" {
		dealFactory := deals.NewFactory()
		futuresGluer := gluer.NewGluer()
		futuresSimpleTS, err := trading_system.NewFuturesSimpleTS(
			deps.FuturesSimpleConfigPath,
			deps.PriceStore,
			deps.SecuritiesStore,
			dealFactory,
			futuresGluer,
			deps.ReportGenerator,
			deps.StoreDB,
		)
		if err != nil {
			return nil, errors.Wrap(err, "failed to create FuturesSimpleTS")
		}
		systems = append(systems, futuresSimpleTS)
	}

	return NewFactory(systems...), nil
}
