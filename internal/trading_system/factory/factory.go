package trading

import (
	"context"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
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
		return nil, errors.Errorf("trading system '%s' not found. Available systems: %v", name, f.GetAvailableSystems())
	}
	f.activeSystem = name
	return f, nil
}

// Execute runs the trading factory with the configured trading system
// Deprecated
func (f *Factory) Execute(ctx context.Context) ([]*deals.Deal, string, error) {
	// Validate trading system
	if len(f.tradingSystems) == 0 {
		return nil, "", errors.New("no trading systems registered: must provide at least one trading system when creating Factory")
	}

	if f.activeSystem == "" {
		return nil, "", errors.New("no trading system selected: call WithTradingSystem() first")
	}

	tradingSystem, exists := f.tradingSystems[f.activeSystem]
	if !exists {
		return nil, "", errors.Errorf("trading system '%s' not found. Available systems: %v", f.activeSystem, f.GetAvailableSystems())
	}

	// Execute trading system (it uses its own config loaded in constructor)
	return tradingSystem.Execute(ctx)
}

// GetTradingSystem returns the active trading system
func (f *Factory) GetTradingSystem() (trading_system.TradingSystem, error) {
	ts, ok := f.tradingSystems[f.activeSystem]
	if !ok {
		return nil, errors.New("active trading system not found")
	}
	return ts, nil
}

// GetAvailableSystems returns a list of available trading system names
// Deprecated. Use GetTradingSystems
func (f *Factory) GetAvailableSystems() []trading_system.TradingSystemName {
	systems := make([]trading_system.TradingSystemName, 0, len(f.tradingSystems))
	for name := range f.tradingSystems {
		systems = append(systems, name)
	}
	return systems
}

// GetTradingSystems returns a list of trading system
func (f *Factory) GetTradingSystems() []trading_system.TradingSystem {
	systems := make([]trading_system.TradingSystem, 0, len(f.tradingSystems))
	for _, ts := range f.tradingSystems {
		systems = append(systems, ts)
	}

	return systems
}

// ListTradingSystems returns all registered trading systems
// Deprecated Only for tests
func (f *Factory) ListTradingSystems() map[trading_system.TradingSystemName]string {
	systems := make(map[trading_system.TradingSystemName]string)
	for name, ts := range f.tradingSystems {
		systems[name] = string(ts.Name())
	}
	return systems
}
