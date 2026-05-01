package sma

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	sstore "github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Period represents SMA period
type Period int

// DefaultPeriods are the default SMA periods
var DefaultPeriods = []Period{5, 10, 20, 50, 100, 200}

// TickerError represents an error that occurred while processing a ticker
type TickerError struct {
	Ticker string
	Error  error
}

// Statistic contains calculation statistics
type Statistic struct {
	TickersCount int
	SMACount     int
	Duration     time.Duration
	Errors       []TickerError
}

// SMACalculator calculates Simple Moving Average
type SMACalculator struct {
	store *store.SMAStore
}

// NewSMACalculator creates a new SMA calculator
func NewSMACalculator(store *store.SMAStore) *SMACalculator {
	return &SMACalculator{store: store}
}

// Calculate calculates SMA for tickers and periods
func (c *SMACalculator) Calculate(
	ctx context.Context,
	tickers []string,
	tfs []string,
	periods []Period,
) (Statistic, error) {
	startTime := time.Now()

	// Use default periods if not provided
	if len(periods) == 0 {
		periods = DefaultPeriods
	}

	// Default timeframe is 1d
	if len(tfs) == 0 {
		tfs = []string{"1d"}
	}

	var (
		wg         sync.WaitGroup
		mu         sync.Mutex
		smaCount   int
		tickerErrs []TickerError
	)

	// Process tickers in parallel
	tickerChan := make(chan string, len(tickers))
	for _, ticker := range tickers {
		tickerChan <- ticker
	}
	close(tickerChan)

	// Workers pool
	workerCount := 20
	if len(tickers) < workerCount {
		workerCount = len(tickers)
	}

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ticker := range tickerChan {
				count, err := c.calculateForTicker(ctx, ticker, tfs, periods)
				if err != nil {
					mu.Lock()
					tickerErrs = append(tickerErrs, TickerError{Ticker: ticker, Error: err})
					mu.Unlock()
					continue
				}
				mu.Lock()
				smaCount += count
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	duration := time.Since(startTime)

	return Statistic{
		TickersCount: len(tickers) - len(tickerErrs),
		SMACount:     smaCount,
		Duration:     duration,
		Errors:       tickerErrs,
	}, nil
}

func (c *SMACalculator) calculateForTicker(
	ctx context.Context,
	ticker string,
	tfs []string,
	periods []Period,
) (int, error) {
	// Build idempotency map from existing SMA in DB
	idempotencyMap := make(map[string]bool)

	existingSMAs, err := c.store.GetSMAByTicker(ctx, ticker)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to get existing SMA for ticker %s", ticker)
	}

	// Fill idempotency map with existing SMA records
	for _, sma := range existingSMAs {
		key := fmt.Sprintf("%s-%s-%d", sma.Date, sma.Timeframe, sma.Period)
		idempotencyMap[key] = true
	}

	// Get prices for ticker using filter with sort order
	prices, err := c.store.GetPricesByFilter(ctx, sstore.NewPriceFilter().
		WithTicker(ticker).
		WithSort(sstore.SortByDateAsc))
	if err != nil {
		return 0, errors.Wrapf(err, "failed to get prices for ticker %s", ticker)
	}

	// Skip if no prices
	if len(prices) == 0 {
		return 0, nil
	}

	var smas []store.Sma

	// Process each timeframe
	for _, tf := range tfs {
		timeframe := store.Timeframe(tf)

		// Process each period
		for _, period := range periods {
			periodIdx := int(period)
			// Calculate SMA for each price starting from period-th
			for i := periodIdx; i < len(prices); i++ {
				price := prices[i]
				date := price.Date

				// Check idempotency map
				key := fmt.Sprintf("%s-%s-%d", date, tf, period)
				if idempotencyMap[key] {
					continue
				}

				// Calculate SMA for previous N prices
				startIdx := i - periodIdx
				var sum float64
				for j := startIdx; j < i; j++ {
					sum += prices[j].Close
				}
				smaValue := sum / float64(periodIdx)

				sma := store.Sma{
					TickerID:  ticker,
					Timeframe: timeframe,
					Period:    store.Period(period),
					Value:     smaValue,
					Date:      date,
					CreatedAt: time.Now(),
				}
				smas = append(smas, sma)

				idempotencyMap[key] = true
			}
		}
	}

	// Save to database
	if len(smas) > 0 {
		if err := c.store.SaveBatch(ctx, smas); err != nil {
			return 0, errors.Wrapf(err, "failed to save SMA for ticker %s", ticker)
		}
	}

	return len(smas), nil
}

// FormatErrors formats errors for display
func FormatErrors(errs []TickerError) string {
	if len(errs) == 0 {
		return ""
	}

	var lines []string
	for _, e := range errs {
		lines = append(lines, fmt.Sprintf("%s: %v", e.Ticker, e.Error))
	}
	return strings.Join(lines, "\n")
}
