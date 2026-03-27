package trading

import (
	"context"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"time"

	"github.com/pkg/errors"
)

// Factory is the core trading engine that creates deals using DealFactory
type Factory struct {
	tradingSystems map[trading_system.TradingSystemName]trading_system.TradingSystem
	activeSystem   trading_system.TradingSystemName
	config         *trading_system.TradingConfig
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
		config:         nil,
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

// WithConfig sets the trading configuration
func (f *Factory) WithConfig(config trading_system.TradingConfig) *Factory {
	f.config = &config
	return f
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

	// Validate configuration
	if f.config == nil {
		return nil, errors.New("no config configured: call WithConfig() first")
	}

	// Validate config
	if err := f.validateConfig(); err != nil {
		return nil, err
	}

	// Execute trading system
	return tradingSystem.Execute(ctx, tickers, from, to, f.config)
}

// validateConfig validates the trading configuration
func (f *Factory) validateConfig() error {
	if f.config.Size <= 0 {
		return errors.New("invalid config: size must be greater than 0")
	}

	if f.config.CommissionRate == nil && f.config.AbsoluteCommission == nil {
		return errors.New("invalid config: commission must be specified (either rate or absolute)")
	}

	if f.config.CommissionRate != nil && f.config.AbsoluteCommission != nil {
		return errors.New("invalid config: cannot specify both commission rate and absolute commission")
	}

	if f.config.CommissionRate != nil && *f.config.CommissionRate < 0 {
		return errors.New("invalid config: commission rate cannot be negative")
	}

	if f.config.AbsoluteCommission != nil && *f.config.AbsoluteCommission < 0 {
		return errors.New("invalid config: absolute commission cannot be negative")
	}

	if f.config.DealType != deals.LongType && f.config.DealType != deals.ShortType {
		return errors.New("invalid config: deal type must be LongType or ShortType")
	}

	return nil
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
