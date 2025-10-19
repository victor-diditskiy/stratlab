package store

import "time"

type Price1m struct {
	ID                     int64
	Ticker                 string
	Datetime               time.Time
	Open, High, Low, Close float64
	Vol                    int64
}
