package candle_calculator

import (
	"context"
	"sort"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

const dateFormat = "2006-01-02T15:04:05Z07:00"

var (
	ErrNilInput       = errors.New("input prices cannot be nil")
	ErrInvalidInputTF = errors.New("input timeframe must be 1m (stored as 1s)")
	ErrUnsupportedTF  = errors.New("unsupported output timeframe: supported are 5m, 15m, 1h, 1d")
)

var supportedTimeframes = map[store.Timeframe]bool{
	store.Timeframe5m: true,
	store.Timeframe15m: true,
	store.Timeframe1h: true,
	store.Timeframe1d: true,
}

// CalculateCandlesForTimeframe aggregates 1m candles into larger timeframes.
// Input must be []store.PriceCandle with Timeframe=1m (stored as "1s").
// Supported output timeframes: 5m, 15m, 1h, 1d.
// Returns error if input is nil, input timeframe is not 1m, or output timeframe is unsupported.
func CalculateCandlesForTimeframe(ctx context.Context, prices []store.PriceCandle, tf store.Timeframe) ([]store.PriceCandle, error) {
	// Validate input is not nil
	if prices == nil {
		return nil, ErrNilInput
	}

	// Empty slice - return empty slice without error (AC-EDGE.3)
	if len(prices) == 0 {
		return []store.PriceCandle{}, nil
	}

	// Validate input timeframe is 1m (stored as "1s")
	inputTF := prices[0].Timeframe
	if inputTF != store.Timeframe1m {
		return nil, ErrInvalidInputTF
	}

	// Validate output timeframe is supported
	if !supportedTimeframes[tf] {
		return nil, ErrUnsupportedTF
	}

	// Sort prices by Datetime (AC-HAPPY.5)
	sortedPrices := make([]store.PriceCandle, len(prices))
	copy(sortedPrices, prices)
	sort.Slice(sortedPrices, func(i, j int) bool {
		return sortedPrices[i].Datetime.Before(sortedPrices[j].Datetime)
	})

	// Calculate interval duration
	interval := getIntervalMinutes(tf)

	// Aggregate candles
	var candles []store.PriceCandle
	var currentCandle store.PriceCandle
	var prevPeriodStart time.Time

	for i, price := range sortedPrices {
		// Calculate the start of the period this price belongs to
		periodStart := getPeriodStart(price.Datetime, interval)

		// Check if we need to start a new candle
		if prevPeriodStart.IsZero() || !periodStart.Equal(prevPeriodStart) {
			// Save previous candle if exists and there's no gap (AC-EDGE.2)
			if !prevPeriodStart.IsZero() {
				// No gap if the difference is exactly one interval, otherwise skip incomplete candle
				hadGap := periodStart.Sub(prevPeriodStart) > interval
				if !hadGap {
					// Only add if currentCandle is not empty (wasn't from a skipped gap period)
					if currentCandle.Ticker != "" {
						candles = append(candles, currentCandle)
					}
				} else {
					// Gap detected - skip this period, but allow next periods to be created
					currentCandle = store.PriceCandle{}
					prevPeriodStart = periodStart
					continue // skip the period where gap starts (incomplete data before gap)
				}
			}

			lastCandleHadGap = false

			prevPeriodStart = periodStart

			currentCandle = store.PriceCandle{
				Timeframe: tf,
				Ticker:    price.Ticker,
				Datetime:  periodStart,
				Open:      price.Open,
				High:      price.High,
				Low:       price.Low,
				Close:     price.Close,
				Vol:       price.Vol,
				Liquidity: price.Close * float64(price.Vol),
			}

			// Set Date field for 1d timeframe
			if tf == store.Timeframe1d {
				currentCandle.Date = periodStart.Format(dateFormat)
			}
		} else {
			// Continue current candle (AC-EDGE.1 - incomplete period handled)
			if price.High > currentCandle.High {
				currentCandle.High = price.High
			}
			if price.Low < currentCandle.Low {
				currentCandle.Low = price.Low
			}
			currentCandle.Close = price.Close
			currentCandle.Vol += price.Vol
			currentCandle.Liquidity += price.Close * float64(price.Vol)
		}

		// Save last candle
		if i == len(sortedPrices)-1 && currentCandle.Ticker != "" {
			candles = append(candles, currentCandle)
		}
	}

	return candles, nil
}

// getIntervalMinutes returns the time interval for the given timeframe
func getIntervalMinutes(tf store.Timeframe) time.Duration {
	switch tf {
	case store.Timeframe5m:
		return 5 * time.Minute
	case store.Timeframe15m:
		return 15 * time.Minute
	case store.Timeframe1h:
		return time.Hour
	case store.Timeframe1d:
		return 24 * time.Hour
	default:
		return 0
	}
}

// getPeriodStart returns the start time of the period for the given datetime and interval
func getPeriodStart(dt time.Time, interval time.Duration) time.Time {
	switch interval {
	case 5 * time.Minute:
		// Round down to nearest 5-minute mark
		minutes := dt.Minute()
		alignedMinutes := (minutes / 5) * 5
		return time.Date(dt.Year(), dt.Month(), dt.Day(), dt.Hour(), alignedMinutes, 0, 0, dt.Location())
	case 15 * time.Minute:
		minutes := dt.Minute()
		alignedMinutes := (minutes / 15) * 15
		return time.Date(dt.Year(), dt.Month(), dt.Day(), dt.Hour(), alignedMinutes, 0, 0, dt.Location())
	case time.Hour:
		return time.Date(dt.Year(), dt.Month(), dt.Day(), dt.Hour(), 0, 0, 0, dt.Location())
	case 24 * time.Hour:
		return time.Date(dt.Year(), dt.Month(), dt.Day(), 0, 0, 0, 0, dt.Location())
	default:
		return dt
	}
}