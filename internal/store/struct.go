package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/pkg/errors"
	"time"
)

type Timeframe string

const (
	Timeframe1m  Timeframe = "1m"
	Timeframe5m  Timeframe = "5m"
	Timeframe15m Timeframe = "15m"
	Timeframe1h  Timeframe = "1h"
	Timeframe1d  Timeframe = "1d"
)

// Period represents SMA period (5, 10, 20, 50, 100, 200)
type Period int

// AllTimeframes returns all supported timeframes
var AllTimeframes = []Timeframe{
	Timeframe1m,
	Timeframe5m,
	Timeframe15m,
	Timeframe1h,
	Timeframe1d,
}

// GetPriceAtTime gets the nearest price to a specific time with time shift
func (s *rawPrice1MStore) GetPriceAtTime(ctx context.Context, ticker string, targetTime time.Time, timeShift time.Duration) (*Price1m, error) {
	// Apply time shift
	adjustedTime := targetTime.Add(timeShift)

	// Find the nearest price before or at the adjusted time
	query := `
		SELECT id, ticker, datetime, open, close, low, high, vol, liquidity
		FROM public.raw_prices_1m
		WHERE ticker = $1 AND datetime <= $2
		ORDER BY datetime DESC
		LIMIT 1
	`

	var price Price1m
	err := s.db.QueryRowContext(ctx, query, ticker, adjustedTime).Scan(
		&price.ID,
		&price.Ticker,
		&price.Datetime,
		&price.Open,
		&price.Close,
		&price.Low,
		&price.High,
		&price.Vol,
		&price.Liquidity,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for %s before %v", ticker, adjustedTime)
		}
		return nil, errors.Wrapf(err, "failed to get price for %s at %v", ticker, adjustedTime)
	}

	return &price, nil
}

// GetPricesInRange gets all prices between from and to dates
func (s *rawPrice1MStore) GetPricesInRange(ctx context.Context, ticker string, from, to time.Time) ([]*Price1m, error) {
	filter := NewPriceFilter().
		WithTicker(ticker).
		WithDateRange(from, to)

	return s.GetPricesByFilter(ctx, filter)
}
