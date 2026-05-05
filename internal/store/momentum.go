package store

import "time"

// MomentumRatio represents the SMA period ratio for momentum calculation
type MomentumRatio string

const (
	MomentumRatio5_50   MomentumRatio = "5/50"
	MomentumRatio10_100 MomentumRatio = "10/100"
	MomentumRatio20_200 MomentumRatio = "20/200"
)

// Momentum represents a record in the public.momentums table
type Momentum struct {
	ID       int64
	Ticker   string
	Datetime time.Time
	Date     string
	Ratio    MomentumRatio // SMA period ratio: 5/50, 10/100, 20/200
	Value    float64
}

// MomentumFilter filters momentum data for queries
type MomentumFilter struct {
	Tickers  []string
	FromDate *time.Time
	ToDate   *time.Time
	Ratios   []MomentumRatio
	Limit    int
	Offset   int
}

// NewMomentumFilter creates a new MomentumFilter with default values
func NewMomentumFilter() *MomentumFilter {
	return &MomentumFilter{}
}

// WithTickers sets the tickers filter
func (f *MomentumFilter) WithTickers(tickers []string) *MomentumFilter {
	f.Tickers = tickers
	return f
}

// WithDateRange sets the date range filter
func (f *MomentumFilter) WithDateRange(from, to time.Time) *MomentumFilter {
	f.FromDate = &from
	f.ToDate = &to
	return f
}

// WithRatios sets the ratios filter
func (f *MomentumFilter) WithRatios(ratios []MomentumRatio) *MomentumFilter {
	f.Ratios = ratios
	return f
}

// WithLimit sets the limit
func (f *MomentumFilter) WithLimit(limit int) *MomentumFilter {
	f.Limit = limit
	return f
}

// WithOffset sets the offset
func (f *MomentumFilter) WithOffset(offset int) *MomentumFilter {
	f.Offset = offset
	return f
}
