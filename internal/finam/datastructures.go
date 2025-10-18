package finam

import "time"

type ExportRow struct {
	Ticker                 string
	Datetime               time.Time
	Open, High, Low, Close float64
	Vol                    int64

	// Custom fields
	DailyVolume int64
	Liquidity   float64
}
