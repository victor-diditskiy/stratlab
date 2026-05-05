package trading_system

import (
	"fmt"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// SimpleConfig holds configuration specific to SimpleTS
type SimpleConfig struct {
	// Common settings
	CommissionRate     *float64 `yaml:"commission_rate"`     // relative commission in % (1.0 = 100%)
	AbsoluteCommission *float64 `yaml:"absolute_commission"` // absolute commission per share
	Size               int64    `yaml:"size"`                // position size in shares
	DealType           string   `yaml:"deal_type"`           // "long" or "short"
	RebalanceDays      int      `yaml:"rebalance_days"`      // rebalancing interval in days

	// SimpleTS specific
	Tickers []string `yaml:"tickers"` // List of tickers to trade
}

// Validate checks if the SimpleConfig is valid
func (c *SimpleConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("simple config is nil")
	}

	if c.Size <= 0 {
		return fmt.Errorf("position size must be greater than 0")
	}

	if c.RebalanceDays <= 0 {
		return fmt.Errorf("rebalance days must be greater than 0")
	}

	if c.DealType != "long" && c.DealType != "short" {
		return fmt.Errorf("deal type must be 'long' or 'short'")
	}

	if len(c.Tickers) == 0 {
		return fmt.Errorf("at least one ticker must be specified")
	}

	return nil
}

// ToTradingConfig converts SimpleConfig to TradingConfig
func (c *SimpleConfig) ToTradingConfig() (*TradingConfig, error) {
	dealType := deals.LongType
	if c.DealType == "short" {
		dealType = deals.ShortType
	}

	return &TradingConfig{
		CommissionRate:     c.CommissionRate,
		AbsoluteCommission: c.AbsoluteCommission,
		Size:               c.Size,
		DealType:           dealType,
		Tickers:            c.Tickers,
		RebalanceDays:      c.RebalanceDays,
		UsedPriceTimeShift: 1 * time.Minute,
	}, nil
}

// MomentumConfig holds configuration specific to MomentumTS
type MomentumConfig struct {
	// Common settings
	StartCapital       *float64 `yaml:"start_capital"`       // initial capital in rubles
	CommissionRate     *float64 `yaml:"commission_rate"`     // relative commission in % (1.0 = 100%)
	AbsoluteCommission *float64 `yaml:"absolute_commission"` // absolute commission per share
	Size               int64    `yaml:"size"`                // position size in shares
	DealType           string   `yaml:"deal_type"`           // "long" or "short"
	RebalanceDays      int      `yaml:"rebalance_days"`      // rebalancing interval in days

	// Momentum specific
	MomentumRatio       string   `yaml:"momentum_ratio"`        // "5/50", "10/100", "20/200"
	MinMomentumValue    *float64 `yaml:"min_momentum_value"`    // Minimum momentum value to enter a position
	MaxMomentumValue    *float64 `yaml:"max_momentum_value"`    // Maximum momentum value (optional)
	TopN                int      `yaml:"top_n"`                 // Number of top momentum stocks to select (0 = all)
	UseVolatilityFilter bool     `yaml:"use_volatility_filter"` // Whether to filter by volatility
	MinVolume           int64    `yaml:"min_volume"`            // Minimum volume requirement

	// Price settings
	UsedPriceTimeShift string `yaml:"used_price_time_shift"` // Time shift to get nearest price (e.g., "1m", "1h")
}

// Validate checks if the MomentumConfig is valid
func (c *MomentumConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("momentum config is nil")
	}

	if c.Size <= 0 {
		return fmt.Errorf("position size must be greater than 0")
	}

	if c.RebalanceDays <= 0 {
		return fmt.Errorf("rebalance days must be greater than 0")
	}

	if c.DealType != "long" && c.DealType != "short" {
		return fmt.Errorf("deal type must be 'long' or 'short'")
	}

	if c.MomentumRatio != "5/50" && c.MomentumRatio != "10/100" && c.MomentumRatio != "20/200" {
		return fmt.Errorf("momentum ratio must be '5/50', '10/100', or '20/200'")
	}

	if c.MaxMomentumValue != nil && *c.MaxMomentumValue < *c.MinMomentumValue {
		return fmt.Errorf("maximum momentum value cannot be less than minimum momentum value")
	}

	if c.TopN < 0 {
		return fmt.Errorf("top N cannot be negative")
	}

	return nil
}

// ToTradingConfig converts MomentumConfig to TradingConfig
func (c *MomentumConfig) ToTradingConfig() (*TradingConfig, error) {
	dealType := deals.LongType
	if c.DealType == "short" {
		dealType = deals.ShortType
	}

	momentumRatio := Ratio20_200
	switch c.MomentumRatio {
	case "5/50":
		momentumRatio = Ratio5_50
	case "10/100":
		momentumRatio = Ratio10_100
	}

	timeShift := 1 * time.Minute
	if c.UsedPriceTimeShift != "" {
		d, err := time.ParseDuration(c.UsedPriceTimeShift)
		if err != nil {
			return nil, fmt.Errorf("invalid price time shift: %w", err)
		}
		timeShift = d
	}

	return &TradingConfig{
		StartCapital:        c.StartCapital,
		CommissionRate:      c.CommissionRate,
		AbsoluteCommission:  c.AbsoluteCommission,
		Size:                c.Size,
		DealType:            dealType,
		MomentumRatio:       momentumRatio,
		MinMomentumValue:    c.MinMomentumValue,
		MaxMomentumValue:    c.MaxMomentumValue,
		RebalanceDays:       c.RebalanceDays,
		TopN:                c.TopN,
		UseVolatilityFilter: c.UseVolatilityFilter,
		MinVolume:           c.MinVolume,
		UsedPriceTimeShift:  timeShift,
	}, nil
}
