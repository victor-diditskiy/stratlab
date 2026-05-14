package trading_system

import (
	"context"
	"fmt"
	"github.com/samber/lo"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"time"
)

// Available trading system names
const (
	SimpleTradingSystemName TradingSystemName = "simple"
	MomentumSystem          TradingSystemName = "Momentum"
	DivFarmingSystemName    TradingSystemName = "DivFarming"
)

// TradingSystemName is a type for trading system identifiers
type TradingSystemName string

// MomentumRatioType defines the type of momentum ratio to use
type MomentumRatioType string

const ()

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
	StartCapital         *float64 // starting capital in RUB
	CommissionRate       *float64 // relative commission in % (1.0 = 100%)
	MarginCommissionRate *float64 `yaml:"margin_commission_rate"` // margin commission per year in % (1.0 = 100%)
	AbsoluteCommission   *float64 // absolute commission per share
	Size                 int64    // position size in shares

	// Deal type
	DealType deals.DealType // LongType or ShortType

	// SimpleTS: tickers to trade
	Tickers []string // List of tickers to trade (for SimpleTS)

	// Momentum specific configuration
	MomentumRatio       MomentumRatioType // Which ratio to use: "5/50", "10/100", or "20/200"
	MinMomentumValue    *float64          // Minimum momentum value to enter a position
	MaxMomentumValue    *float64          // Maximum momentum value (optional)
	RebalanceDays       int               // Rebalancing interval in days (default: 60)
	TopN                int               // Number of top momentum stocks to select (0 = all)
	UseVolatilityFilter bool              // Whether to filter by volatility
	MinVolume           int64             // Minimum volume requirement

	// DivFarming specific
	FilterByBroker string // Filter dividends by broker: "alfa" or "finam"

	// Price settings
	UsedPriceTimeShift time.Duration // Time shift to get nearest price (e.g., 1 minute, 1 hour)

	// Risk settings
	RiskFreeRate *float64 // Risk-free rate for Sharpe/Sortino ratios (e.g., 0.10 = 10%)

	// Blacklist
	Blacklist []string // List of tickers to exclude from trading

	// DivFarming TS
	AllocationPerPosition *float64 // allocation per position (0.50 = 50%)
	OpenAfterCutOffDays   int64    `yaml:"open_after_cut_off_days"` // Открытие позиции через n дней после отсечки
	KeepPeriod            int64    `yaml:"keep_period"`             // Период удержания позиции в днях
	EntryCandle           int      `yaml:"entry_candle"`            // Номер свечи входа
	ExitCandle            int      `yaml:"exit_candle"`             // Номер свечи выхода

	// Держать позицию, если 0 день убыточен. Требуется, чтобы keep_period > 0
	KeepPositionIf0DayIsNegative bool `yaml:"keep_position_if_0_day_is_negative"`
	// Пропускаем утреннюю сессию для открытия позиции
	SkipMorningSession bool `yaml:"skip_morning_session"`
	OnlyMorningSession bool `yaml:"only_morning_session"`
}

// DefaultTradingConfig returns a default configuration
func DefaultTradingConfig() *TradingConfig {
	commissionRate := 0.001
	maxMomentum := 1.0
	riskFreeRate := 0.10 // 10% default risk-free rate
	return &TradingConfig{
		CommissionRate:      &commissionRate,
		AbsoluteCommission:  nil,
		Size:                100,
		DealType:            deals.LongType,
		MomentumRatio:       Ratio20_200,
		MinMomentumValue:    lo.ToPtr(0.05), // 5% minimum momentum
		MaxMomentumValue:    &maxMomentum,
		RebalanceDays:       60, // 60 days
		TopN:                5,
		UseVolatilityFilter: true,
		MinVolume:           1000000,         // 1 million shares minimum volume
		UsedPriceTimeShift:  1 * time.Minute, // Default 1 minute shift
		RiskFreeRate:        &riskFreeRate,   // 10% risk-free rate
	}
}

// Validate checks if the configuration is valid
func (c *TradingConfig) Validate() error {
	if c == nil {
		return fmt.Errorf("trading config is nil")
	}

	if c.RebalanceDays <= 0 {
		return fmt.Errorf("rebalance days must be greater than 0")
	}

	if c.Size <= 0 {
		return fmt.Errorf("position size must be greater than 0")
	}

	if c.MaxMomentumValue != nil && *c.MaxMomentumValue < *c.MinMomentumValue {
		return fmt.Errorf("maximum momentum value cannot be less than minimum momentum value")
	}

	if c.TopN < 0 {
		return fmt.Errorf("top N cannot be negative")
	}

	return nil
}
