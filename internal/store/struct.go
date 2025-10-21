package store

import "time"

type Price struct {
	ID                     int64
	Ticker                 string
	Datetime               time.Time
	Open, High, Low, Close float64
	Vol                    int64
	Liquidity              float64
}
