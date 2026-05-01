package store

import "time"

// PriceCandle represents a price candle record
type PriceCandle struct {
	ID                     int64
	Timeframe              Timeframe
	Ticker                 string
	Datetime               time.Time
	Date                   string
	Open, High, Low, Close float64
	Vol                    int64
	Liquidity              float64
	CandleNum              int32
}

// PriceFilter represents filter parameters for querying price data
type PriceFilter struct {
	Ticker   string
	FromDate *time.Time
	ToDate   *time.Time
	Limit    int
	Offset   int
	Sort     PriceSort
}

// PriceSort defines the sort order for price queries
type PriceSort string

const (
	// SortByDateAsc sorts by date ascending (for SMA calculation)
	SortByDateAsc PriceSort = "date_asc"
	// SortByDateDesc sorts by date descending
	SortByDateDesc PriceSort = "date_desc"
)

// NewPriceFilter creates a new price filter with default values
func NewPriceFilter() *PriceFilter {
	return &PriceFilter{
		Limit: 1000,
	}
}

// WithTicker sets the ticker filter
func (f *PriceFilter) WithTicker(ticker string) *PriceFilter {
	f.Ticker = ticker
	return f
}

// WithDateRange sets the date range filter
func (f *PriceFilter) WithDateRange(from, to time.Time) *PriceFilter {
	f.FromDate = &from
	f.ToDate = &to
	return f
}

// WithPagination sets pagination parameters
func (f *PriceFilter) WithPagination(limit, offset int) *PriceFilter {
	f.Limit = limit
	f.Offset = offset
	return f
}

// WithSort sets the sort order
func (f *PriceFilter) WithSort(sort PriceSort) *PriceFilter {
	f.Sort = sort
	return f
}