package trading

import (
	"context"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"time"
)

// TSConfig is an interface for trading system specific configurations
type TSConfig interface {
	Validate() error
	ToTradingConfig() (*trading_system.TradingConfig, error)
}

// Factory is the core trading engine that creates deals using DealFactory
type Factory struct {
	tradingSystems map[trading_system.TradingSystemName]trading_system.TradingSystem
	activeSystem   trading_system.TradingSystemName
	configs        map[trading_system.TradingSystemName]TSConfig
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
		configs:        make(map[trading_system.TradingSystemName]TSConfig),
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

// WithConfig sets the trading configuration for a specific trading system
func (f *Factory) WithConfig(name trading_system.TradingSystemName, config TSConfig) (*Factory, error) {
	if _, exists := f.tradingSystems[name]; !exists {
		return nil, errors.Errorf("trading system '%s' not found. Available systems: %v", name, f.getAvailableSystems())
	}

	if err := config.Validate(); err != nil {
		return nil, errors.Wrapf(err, "invalid config for %s", name)
	}

	f.configs[name] = config
	return f, nil
}

// Execute runs the trading factory with the configured trading system and config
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

	// Get config for the active trading system
	config, exists := f.configs[f.activeSystem]
	if !exists {
		return nil, errors.Errorf("no config configured for %s: call WithConfig() first", f.activeSystem)
	}

	// Convert TS-specific config to TradingConfig
	tradingConfig, err := config.ToTradingConfig()
	if err != nil {
		return nil, errors.Wrapf(err, "failed to convert config for %s", f.activeSystem)
	}

	// Execute trading system
	return tradingSystem.Execute(ctx, tickers, from, to, tradingConfig)
}

// getAvailableSystems returns a list of available trading system names
func (f *Factory) getAvailableSystems() []trading_system.TradingSystemName {
	systems := make([]trading_system.TradingSystemName, 0, len(f.tradingSystems))
	for name := range f.tradingSystems {
		systems = append(systems, name)
	}
	return systems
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
	MomentumStore      store.MomentumStoreInterface
	PriceStore         store.PriceCandleStoreInterface
	TradingDateStore   store.TradingDateStoreInterface
}

// WithDeps creates a new Factory with the specified trading systems and dependencies
// This method allows creating trading systems that require store dependencies
func WithDeps(deps TradingSystemsDeps) *Factory {
	var systems []trading_system.TradingSystem

	// Create MomentumTS if momentum store is provided
	if deps.MomentumStore != nil && deps.PriceStore != nil && deps.TradingDateStore != nil {
		momentumTS := trading_system.NewMomentumTS(deps.MomentumStore, deps.PriceStore, deps.TradingDateStore)
		systems = append(systems, momentumTS)
	}

	// Create SimpleTS if price store is provided
	if deps.PriceStore != nil {
		simpleTS := trading_system.NewSimpleTS(deps.PriceStore)
		systems = append(systems, simpleTS)
	}

	return NewFactory(systems...)
}
