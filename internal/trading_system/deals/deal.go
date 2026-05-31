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
	ExecutionID string
	Ticker      string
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
	MFESingle float64
	MFE       float64
	// MFE %
	MFERel float64
	// Date when MFE was reached
	MFEDate time.Time
	// Maximum Adverse Excursion (maximum loss during the trade)
	MAE       float64
	MAESingle float64
	// MAE %
	MAERel float64
	// Date when MAE was reached
	MAEDate time.Time
	// MFE for each day of holding the position
	DailyMFE []float64
	// MAE for each day of holding the position
	DailyMAE []float64
	// Slippage: total slippage (entry + exit)
	Slippage    float64
	SlippageRel float64 // Slippage in %
	// Separate slippage for entry and exit
	SlippageIn    float64
	SlippageInRel float64
	SlippageOut   float64
	SlippageOutRel float64
}
