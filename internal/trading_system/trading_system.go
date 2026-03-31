package trading_system

import (
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"time"
)

// Available trading system names
const (
	SimpleTradingSystemName    TradingSystemName = "simple"
	CrossoverTradingSystemName TradingSystemName = "crossover"
)

// TradingSystemName is a type for trading system identifiers
type TradingSystemName string

// MomentumRatioType defines the type of momentum ratio to use
type MomentumRatioType string

const (
	MomentumSystem TradingSystemName = "Momentum"
)

const (
	Ratio5_50   MomentumRatioType = "5/50"
	Ratio10_100 MomentumRatioType = "10/100"
	Ratio20_200 MomentumRatioType = "20/200"
)

// TradingSystem defines the interface for trading strategies
type TradingSystem interface {
	// Execute executes the trading system and returns deals
	Execute(ctx context.Context, tickers []string, from, to time.Time, config *TradingConfig) ([]*deals.Deal, error)
	// Name returns the trading system name
	Name() TradingSystemName
}

// TradingConfig holds configuration for the trading system
type TradingConfig struct {
	// Commission settings
	CommissionRate     *float64 // relative commission in % (1.0 = 100%)
	AbsoluteCommission *float64 // absolute commission per share
	Size               int64    // position size in shares

	// Deal type
	DealType deals.DealType // LongType or ShortType

	// Momentum specific configuration
	MomentumRatio       MomentumRatioType // Which ratio to use: "5/50", "10/100", or "20/200"
	MinMomentumValue    float64           // Minimum momentum value to enter a position
	MaxMomentumValue    *float64          // Maximum momentum value (optional)
	RebalanceInterval   time.Duration     // Rebalancing interval (default: 2 months)
	TopN                int               // Number of top momentum stocks to select (0 = all)
	UseVolatilityFilter bool              // Whether to filter by volatility
	MinVolume           int64             // Minimum volume requirement

	// Price settings
	UsedPriceTimeShift time.Duration // Time shift to get nearest price (e.g., 1 minute, 1 hour)
}

// DefaultTradingConfig returns a default configuration
func DefaultTradingConfig() *TradingConfig {
	commissionRate := 0.001
	maxMomentum := 1.0
	return &TradingConfig{
		CommissionRate:      &commissionRate,
		AbsoluteCommission:  nil,
		Size:                100,
		DealType:            deals.LongType,
		MomentumRatio:       Ratio20_200,
		MinMomentumValue:    0.05, // 5% minimum momentum
		MaxMomentumValue:    &maxMomentum,
		RebalanceInterval:   60 * 24 * time.Hour, // 2 months in hours
		TopN:                5,
		UseVolatilityFilter: true,
		MinVolume:           1000000,         // 1 million shares minimum volume
		UsedPriceTimeShift:  1 * time.Minute, // Default 1 minute shift
	}
}

// Validate checks if the configuration is valid
func (c *TradingConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("trading config is nil")
	}

	if c.RebalanceInterval == 0 {
		return fmt.Errorf("rebalance interval cannot be zero")
	}

	if c.Size <= 0 {
		return fmt.Errorf("position size must be greater than 0")
	}

	if c.MinMomentumValue < 0 {
		return fmt.Errorf("minimum momentum value cannot be negative")
	}

	if c.MaxMomentumValue != nil && *c.MaxMomentumValue < c.MinMomentumValue {
		return fmt.Errorf("maximum momentum value cannot be less than minimum momentum value")
	}

	if c.TopN < 0 {
		return fmt.Errorf("top N cannot be negative")
	}

	return nil
}
