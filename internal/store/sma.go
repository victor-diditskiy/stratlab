package store

import "time"

// Sma represents a Simple Moving Average record
type Sma struct {
	ID        int64
	TickerID  string
	Timeframe Timeframe
	Period    Period
	Value     float64
	Date      string
	CreatedAt time.Time
}

// GetSMAFilter фильтр для получения SMA данных
type GetSMAFilter struct {
	Ticker  string
	Periods []Period
}

// NewGetSMAFilter создает новый фильтр для SMA
func NewGetSMAFilter(ticker string, periods []Period) *GetSMAFilter {
	return &GetSMAFilter{
		Ticker:  ticker,
		Periods: periods,
	}
}
