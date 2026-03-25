package store

import "time"

type Price struct {
	ID                     int64
	Ticker                 string
	Datetime               time.Time
	CandleNum              int32
	Open, High, Low, Close float64
	Vol                    int64
	Liquidity              float64
}
