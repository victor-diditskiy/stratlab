package store

import "time"

// Deprecated: use PriceCandle instead.
type Price1m struct {
	ID                     int64
	Ticker                 string
	Datetime               time.Time
	CandleNum              int32
	Open, High, Low, Close float64
	Vol                    int64
	Liquidity              float64
}
