package store

import "time"

// Dividend represents a planned dividend record
type Dividend struct {
	ID              int64
	Ticker          string
	CompanyName     string
	Amount          float64
	Currency        string
	CutOffDate      time.Time
	PaymentDate     *time.Time
	LastTradingDate *time.Time
	Quarter         string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}