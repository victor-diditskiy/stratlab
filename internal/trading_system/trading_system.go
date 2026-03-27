package trading_system

import (
	"context"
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

// TradingSystem defines the interface for trading strategies
type TradingSystem interface {
	// Execute executes the trading system and returns deals
	Execute(ctx context.Context, tickers []string, from, to time.Time, config *TradingConfig) ([]*deals.Deal, error)
	// Name returns the trading system name
	Name() TradingSystemName
}

// TradingConfig holds configuration for deal creation
type TradingConfig struct {
	CommissionRate     *float64       // relative commission in % (1.0 = 100%)
	AbsoluteCommission *float64       // absolute commission per deal
	Size               int64          // position size
	DealType           deals.DealType // LongType or ShortType
}
