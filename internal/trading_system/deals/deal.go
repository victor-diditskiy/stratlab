package deals

import "time"

const (
	ShortType DealType = "short"
	LongType  DealType = "long"
)

type DealType string

func (t DealType) String() string {
	return string(t)
}

// Deal represents a completed trade
type Deal struct {
	Ticker     string
	Type       DealType
	InDate     time.Time
	OutDate    time.Time
	InPrice    float64
	OutPrice   float64
	Commission float64
	Size       int64
	// P/L per unit (includes commission)
	ProfitSingle float64
	// Total P/L
	Profit float64
	// P/L %
	ProfitRel float64
	// Maximum Favorable Excursion (maximum profit during the trade)
	MFE float64
	// MFE %
	MFERel float64
	// Maximum Adverse Excursion (maximum loss during the trade)
	MAE float64
	// MAE %
	MAERel float64
}
