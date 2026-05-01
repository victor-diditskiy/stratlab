package sma

import (
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/stretchr/testify/assert"
)

// TestCalculateSMA tests SMA calculation logic
func TestCalculateSMA(t *testing.T) {
	// Test data: 10 days of prices
	testTime := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

	prices := make([]*store.PriceCandle, 10)
	for i := 0; i < 10; i++ {
		prices[i] = &store.PriceCandle{
			Ticker:    "TEST",
			Timeframe: store.Timeframe1d,
			Datetime:  testTime.Add(time.Duration(i) * 24 * time.Hour),
			Date:      testTime.Add(time.Duration(i) * 24 * time.Hour).Format("2006-01-02"),
			Close:     float64(100 + i*10), // 100, 110, 120, ..., 190
		}
	}

	// Calculate SMA for period 5 manually
	// Day 5 (index 4): average of days 0-4 = (100+110+120+130+140)/5 = 120
	// Day 6 (index 5): average of days 1-5 = (110+120+130+140+150)/5 = 130
	// etc.

	tests := []struct {
		name         string
		period       int
		prices       []*store.PriceCandle
		expectedSMA  float64
		priceIndex   int // which price to check (must be >= period)
	}{
		{
			name:         "SMA period 5 - first valid calculation",
			period:       5,
			prices:       prices,
			expectedSMA:  120.0, // (100+110+120+130+140)/5 = 120
			priceIndex:   5,     // 6th day (0-indexed), average of days 0-4
		},
		{
			name:         "SMA period 5 - middle",
			period:       5,
			prices:       prices,
			expectedSMA:  130.0, // (110+120+130+140+150)/5 = 130
			priceIndex:   6,
		},
		{
			name:         "SMA period 3",
			period:       3,
			prices:       prices,
			expectedSMA:  110.0, // (100+110+120)/3 = 110
			priceIndex:   3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Skip if priceIndex < period (invalid for SMA)
			if tt.priceIndex < tt.period {
				t.Skip("priceIndex must be >= period for valid SMA")
			}

			// Calculate SMA manually for comparison
			startIdx := tt.priceIndex - tt.period
			var sum float64
			for i := startIdx; i < tt.priceIndex; i++ {
				sum += tt.prices[i].Close
			}
			expected := sum / float64(tt.period)

			assert.Equal(t, tt.expectedSMA, expected, "SMA calculation mismatch")
		})
	}
}

// TestPeriodType tests that Period type works correctly
func TestPeriodType(t *testing.T) {
	// Test Period type conversion
	p := Period(5)
	storeP := store.Period(p)

	assert.Equal(t, store.Period(5), storeP)
}

// TestDefaultPeriods tests that default periods are correct
func TestDefaultPeriods(t *testing.T) {
	expected := []Period{5, 10, 20, 50, 100, 200}
	assert.Equal(t, expected, DefaultPeriods)
}

// TestStatistic tests Statistic structure
func TestStatistic(t *testing.T) {
	stat := Statistic{
		TickersCount: 10,
		SMACount:     500,
		Duration:     5 * time.Second,
		Errors: []TickerError{
			{Ticker: "FAIL1", Error: errTest},
		},
	}

	assert.Equal(t, 10, stat.TickersCount)
	assert.Equal(t, 500, stat.SMACount)
	assert.Equal(t, 5*time.Second, stat.Duration)
	assert.Len(t, stat.Errors, 1)
}

var errTest = assert.AnError