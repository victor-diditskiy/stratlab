package store

import "time"

// Momentum represents a record in the public.momentums table
type Momentum struct {
	ID       int64
	Ticker   string
	Datetime time.Time
	Date     string
	Code     string // format: "period1/period2", e.g. "5/50"
	Value    float64
}
