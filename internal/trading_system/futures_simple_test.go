package trading_system

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"go.uber.org/mock/gomock"
)

// TestFuturesSimpleTS_Execute_FiveConsecutiveDeals tests that 5 deals are created consecutively day by day
func TestFuturesSimpleTS_Execute_FiveConsecutiveDeals(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create test config
	configPath := createFuturesSimpleTestConfigFile(t, `
future_name: "Тестовый фьючерс"
start_capital: 100000
absolute_commission: 0.45
allocation_per_position: 2

date_from: "2025-01-06T00:00:00Z"
date_to: "2025-01-13T23:59:59Z"

start_window_time:
  hour: 10
  minute: 30
end_window_time:
  hour: 14
  minute: 30
open_deal_time:
  hour: 14
  minute: 31
close_deal_time:
  hour: 14
  minute: 30

long_threshold: 0.004
short_threshold: -0.002
`)
	defer os.Remove(configPath)

	// Create mocks
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockSecurityStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)

	// Security: single security for the futures contract
	testSecurity := &store.Security{
		ID:             1,
		TradeCode:      "CNYRUBF",
		InstrumentType: "Тестовый фьючерс",
	}
	lastDayOfAppeal := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	testSecurity.LastDayOfAppeal = &lastDayOfAppeal

	// Mock security store - returns 1 security
	lastDayOfAppealFrom := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	mockSecurityStore.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{
		InstrumentCategory:  "Тестовый фьючерс",
		LastDayOfAppealFrom: &lastDayOfAppealFrom,
	}).Return([]*store.Security{testSecurity}, nil)

	// Generate price data
	// Key insight: calculateSMA uses 5 bars BEFORE current position
	// - At 10:30: uses 10:00-10:25 (5 candles before)
	// - At 14:30: uses 14:00-14:25 (5 candles before)
	// To get koef > 0.4%, prices must rise from 10:00-10:25 to 14:00-14:25

	var prices []store.PriceCandle
	basePrice := 12.50

	// Add previous day data (Jan 5) for SMA calculation on first day
	prevDate := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 20; i++ {
		candleTime := time.Date(2025, 1, 5, 9, 30+i*5, 0, 0, time.UTC)
		price := basePrice + float64(i)*0.002
		prices = append(prices, store.PriceCandle{
			Datetime: candleTime,
			Date:     prevDate.Format("2006-01-02"),
			Ticker:   "CNYRUBF",
			Open:     price,
			High:     price + 0.01,
			Low:      price - 0.01,
			Close:    price,
			Vol:      1000,
		})
	}

	for day := 0; day < 5; day++ {
		currentDate := time.Date(2025, 1, 6+day, 0, 0, 0, 0, time.UTC)
		nextDate := time.Date(2025, 1, 7+day, 0, 0, 0, 0, time.UTC)
		dayBasePrice := basePrice + float64(day)*0.5

		// === Pre-market: 9:30-10:25 (5 candles before 10:30) ===
		// Lower prices for startWindowSMA to be lower
		for i := 0; i < 5; i++ {
			candleTime := time.Date(2025, 1, 6+day, 9, 30+i*5, 0, 0, time.UTC)
			price := dayBasePrice + 0.01 // Start low
			prices = append(prices, store.PriceCandle{
				Datetime: candleTime,
				Date:     currentDate.Format("2006-01-02"),
				Ticker:   "CNYRUBF",
				Open:     price,
				High:     price + 0.01,
				Low:      price - 0.01,
				Close:    price,
				Vol:      1000,
			})
		}

		// === 10:30 - start window ===
		prices = append(prices, store.PriceCandle{
			Datetime: time.Date(2025, 1, 6+day, 10, 30, 0, 0, time.UTC),
			Date:     currentDate.Format("2006-01-02"),
			Ticker:   "CNYRUBF",
			Open:     dayBasePrice,
			High:     dayBasePrice + 0.01,
			Low:      dayBasePrice - 0.01,
			Close:    dayBasePrice,
			Vol:      1000,
		})

		// === Fill gap 10:35-13:55 (need 5+ candles before 14:30) ===
		for i := 0; i < 42; i++ { // 10:35 to 13:55 in 5-min intervals
			candleTime := time.Date(2025, 1, 6+day, 10, 35+i*5, 0, 0, time.UTC)
			// Gradual rise throughout the day
			price := dayBasePrice + 0.02 + float64(i)*0.0015
			prices = append(prices, store.PriceCandle{
				Datetime: candleTime,
				Date:     currentDate.Format("2006-01-02"),
				Ticker:   "CNYRUBF",
				Open:     price,
				High:     price + 0.01,
				Low:      price - 0.01,
				Close:    price,
				Vol:      1000,
			})
		}

		// === 14:00-14:25 (5 candles before 14:30) ===
		// Higher prices for endWindowSMA to be higher than startWindowSMA
		for i := 0; i < 5; i++ {
			candleTime := time.Date(2025, 1, 6+day, 14, 0+i*5, 0, 0, time.UTC)
			price := dayBasePrice + 0.08 // Much higher than start prices
			prices = append(prices, store.PriceCandle{
				Datetime: candleTime,
				Date:     currentDate.Format("2006-01-02"),
				Ticker:   "CNYRUBF",
				Open:     price,
				High:     price + 0.01,
				Low:      price - 0.01,
				Close:    price,
				Vol:      1000,
			})
		}

		// === 14:30 - end window ===
		endPrice := dayBasePrice + 0.10 // Even higher
		prices = append(prices, store.PriceCandle{
			Datetime: time.Date(2025, 1, 6+day, 14, 30, 0, 0, time.UTC),
			Date:     currentDate.Format("2006-01-02"),
			Ticker:   "CNYRUBF",
			Open:     endPrice,
			High:     endPrice + 0.01,
			Low:      endPrice - 0.01,
			Close:    endPrice,
			Vol:      1000,
		})

		// === 14:31 - open deal time ===
		entryPrice := endPrice
		prices = append(prices, store.PriceCandle{
			Datetime: time.Date(2025, 1, 6+day, 14, 31, 0, 0, time.UTC),
			Date:     currentDate.Format("2006-01-02"),
			Ticker:   "CNYRUBF",
			Open:     entryPrice,
			High:     entryPrice + 0.01,
			Low:      entryPrice - 0.01,
			Close:    entryPrice,
			Vol:      1000,
		})

		// Additional entry candles (forward from entry)
		for i := 1; i <= 5; i++ {
			candleTime := time.Date(2025, 1, 6+day, 14, 31+i, 0, 0, time.UTC)
			price := entryPrice + float64(i)*0.002
			prices = append(prices, store.PriceCandle{
				Datetime: candleTime,
				Date:     currentDate.Format("2006-01-02"),
				Ticker:   "CNYRUBF",
				Open:     price,
				High:     price + 0.01,
				Low:      price - 0.01,
				Close:    price,
				Vol:      1000,
			})
		}

		// === Next day 14:30 - close deal time ===
		if day < 5 {
			closePrice := entryPrice + 0.02
			prices = append(prices, store.PriceCandle{
				Datetime: time.Date(2025, 1, 7+day, 14, 30, 0, 0, time.UTC),
				Date:     nextDate.Format("2006-01-02"),
				Ticker:   "CNYRUBF",
				Open:     closePrice,
				High:     closePrice + 0.01,
				Low:      closePrice - 0.01,
				Close:    closePrice,
				Vol:      1000,
			})

			// Additional exit candles
			for i := 1; i <= 5; i++ {
				candleTime := time.Date(2025, 1, 7+day, 14, 30+i, 0, 0, time.UTC)
				price := closePrice + float64(i)*0.002
				prices = append(prices, store.PriceCandle{
					Datetime: candleTime,
					Date:     nextDate.Format("2006-01-02"),
					Ticker:   "CNYRUBF",
					Open:     price,
					High:     price + 0.01,
					Low:      price - 0.01,
					Close:    price,
					Vol:      1000,
				})
			}
		}
	}

	// Mock price store
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
			return prices, nil
		}).AnyTimes()

	// Create deal factory
	dealFactory := deals.NewFactory()
	gluerInstance := gluer.New()

	// Create FuturesSimpleTS
	fts, err := NewFuturesSimpleTS(configPath, mockPriceStore, mockSecurityStore, dealFactory, gluerInstance, nil, nil)
	require.NoError(t, err)

	// Execute
	from := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 1, 13, 0, 0, 0, 0, time.UTC)

	resultDeals, err := fts.Execute(ctx, nil, from, to)
	require.NoError(t, err)

	// Verify 5 deals created
	assert.Len(t, resultDeals, 5, "expected 5 deals")

	// Verify all deals are LONG
	for i, deal := range resultDeals {
		assert.Equal(t, deals.LongType, deal.Type, "deal %d should be LONG", i)
		assert.Equal(t, "CNYRUBF", deal.Ticker, "deal %d should have correct ticker", i)
		assert.Greater(t, deal.Size, int64(0), "deal %d should have positive size", i)
	}

	// Verify sequential dates
	for i := 1; i < len(resultDeals); i++ {
		assert.True(t,
			resultDeals[i].InDate.After(resultDeals[i-1].InDate) ||
				resultDeals[i].InDate.Equal(resultDeals[i-1].InDate),
			"deal %d should have date >= previous deal", i)
	}
}

// createFuturesSimpleTestConfigFile creates a temporary config file for testing
func createFuturesSimpleTestConfigFile(t *testing.T, content string) string {
	tmpFile, err := os.CreateTemp("", "futures_simple_test_*.yaml")
	require.NoError(t, err)
	defer tmpFile.Close()

	_, err = tmpFile.WriteString(content)
	require.NoError(t, err)

	return tmpFile.Name()
}
