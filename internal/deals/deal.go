package deals

import (
	"time"
)

const (
	ShortType DealType = "short"
	LongType  DealType = "long"
)

type DealType string

func (t DealType) String() string {
	return string(t)
}

type Deal struct {
	Ticker     string
	Type       DealType
	InDate     time.Time
	OutDate    time.Time
	InPrice    float64
	OutPrice   float64
	Commission float64
	Size       int64
	// П/У за единицу
	ProfitSingle float64
	// П/У
	Profit float64
	// П/У %
	ProfitRel float64
	MFE       float64
	// MFE %
	MFERel float64
}
