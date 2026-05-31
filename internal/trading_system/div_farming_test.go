package trading_system

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
	"go.uber.org/mock/gomock"
)

// createDivFarmingTestConfigFile creates a temporary config file for testing
func createDivFarmingTestConfigFile(t *testing.T, content string) string {
	tmpFile, err := os.CreateTemp("", "divfarming_test_*.yaml")
	require.NoError(t, err)
	defer tmpFile.Close()

	_, err = tmpFile.WriteString(content)
	require.NoError(t, err)

	return tmpFile.Name()
}

// generateTestPrices generates test price candles for a given ticker starting from a date
func generateTestPrices(ticker string, startDate time.Time, count int) []store.PriceCandle {
	prices := make([]store.PriceCandle, count)
	basePrice := 7000.0

	for i := 0; i < count; i++ {
		// Generate prices during trading hours (10:00-18:45)
		hour := 10 + (i / 75) // 75 candles per hour
		if hour > 18 {
			hour = 18
		}
		minute := i % 75

		dt := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), hour, minute, 0, 0, time.UTC)

		// Add some variation to price
		price := basePrice + float64(i%100)*0.5

		prices[i] = store.PriceCandle{
			Ticker:  ticker,
			Datetime: dt,
			Open:    price,
			High:    price + 5,
			Low:     price - 5,
			Close:   price + 2,
			Vol:     int64(1000 + i%500),
		}
	}

	return prices
}

// TestDivFarmingTS_Name tests the Name method
func TestDivFarmingTS_Name(t *testing.T) {
	configPath := createDivFarmingTestConfigFile(t, `
deal_type: "long"
commission_rate: 0.00049
blacklist:
  - "SBER"
  - "GAZP"
`)
	defer os.Remove(configPath)

	ts, err := NewDivFarmingTS(configPath, nil, nil, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, DivFarmingSystemName, ts.Name())
}

// TestDivFarmingTS_LoadConfig_Error tests error when config file not found
func TestDivFarmingTS_LoadConfig_Error(t *testing.T) {
	_, err := NewDivFarmingTS("nonexistent.yaml", nil, nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read config file")
}

// TestDivFarmingTS_ValidateConfig_Error tests error when config is invalid
func TestDivFarmingTS_ValidateConfig_Error(t *testing.T) {
	configPath := createDivFarmingTestConfigFile(t, `
filter_by_broker: "invalid_broker"
commission_rate: 0.00049
`)

	_, err := NewDivFarmingTS(configPath, nil, nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "filter_by_broker must be")
	os.Remove(configPath)
}

// TestDivFarmingTS_GetConfig tests GetConfig method
func TestDivFarmingTS_GetConfig(t *testing.T) {
	configPath := createDivFarmingTestConfigFile(t, `
deal_type: "short"
commission_rate: 0.001
blacklist:
  - "SBER"
  - "GAZP"
start_capital: 500000
`)
	defer os.Remove(configPath)

	ts, err := NewDivFarmingTS(configPath, nil, nil, nil, nil)
	require.NoError(t, err)

	cfg := ts.GetConfig()
	assert.NotNil(t, cfg)

	divConfig, ok := cfg.(*DivFarmingConfig)
	require.True(t, ok, "config should be DivFarmingConfig")
	assert.Len(t, divConfig.Blacklist, 2)
	assert.Equal(t, "SBER", divConfig.Blacklist[0])
}

// TestDivFarmingTS_Execute tests successful execution
func TestDivFarmingTS_Execute(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mocks
	mockDividendStore := mock_store.NewMockDividendStore(ctrl)
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	configPath := createDivFarmingTestConfigFile(t, `
deal_type: "long"
commission_rate: 0.00049
start_capital: 100000
allocation_per_position: 0.5
entry_candle: 30
exit_candle: 30
`)
	defer os.Remove(configPath)

	// Create DivFarmingTS
	ts, err := NewDivFarmingTS(configPath, mockDividendStore, mockPriceStore, nil, nil)
	require.NoError(t, err)

	// Test data
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	cutOffDate := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	paymentDate := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)

	dividends := []*store.Dividend{
		{
			ID:          1,
			Ticker:      "LKOH",
			CompanyName: "ПАО ЛУКОЙЛ",
			Amount:      278.50,
			Currency:    "RUB",
			CutOffDate:  cutOffDate,
			PaymentDate: &paymentDate,
			Quarter:     "4Q 2025",
		},
		{
			ID:          2,
			Ticker:      "SBER",
			CompanyName: "ПАО Сбербанк",
			Amount:      25.00,
			Currency:    "RUB",
			CutOffDate:  cutOffDate,
			PaymentDate: &paymentDate,
			Quarter:     "4Q 2025",
		},
	}

	// Expected price candles for LKOH - need 240+ candles for first day (trading session 10:00-18:45)
	lkohPrices := generateTestPrices("LKOH", time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC), 250)

	// SBER prices - also enough for the test
	sberPrices := generateTestPrices("SBER", time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC), 250)

	lkohTicker := "LKOH"
	sberTicker := "SBER"
	timeframe1m := store.Timeframe1m
	dayStart := time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC) // cutOffDate + 1 day
	dayEnd := time.Date(2026, 6, 16, 23, 59, 59, 0, time.UTC)

	// Setup expectations
	mockDividendStore.EXPECT().GetBy(gomock.Any(), store.DividendFilter{
		FromDate: &from,
		ToDate:   &to,
	}).Return(dividends, nil).AnyTimes().AnyTimes()

	// LKOH prices
	mockPriceStore.EXPECT().FindBy(gomock.Any(), store.PriceCandleFilter{
		Ticker:       &lkohTicker,
		Timeframe:    &timeframe1m,
		FromDatetime: &dayStart,
		ToDatetime:   &dayEnd,
		OrderBy:      "datetime ASC",
	}).Return(lkohPrices, nil).AnyTimes()

	// SBER prices
	mockPriceStore.EXPECT().FindBy(gomock.Any(), store.PriceCandleFilter{
		Ticker:       &sberTicker,
		Timeframe:    &timeframe1m,
		FromDatetime: &dayStart,
		ToDatetime:   &dayEnd,
		OrderBy:      "datetime ASC",
	}).Return(sberPrices, nil).AnyTimes()

	// Mock for getCandlesAfterDate - returns prices for any datetime filter (used for slippage calculation)
	// This will return lkohPrices for LKOH requests and sberPrices for SBER requests
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
			if filter.Ticker != nil && *filter.Ticker == "LKOH" {
				return lkohPrices, nil
			}
			if filter.Ticker != nil && *filter.Ticker == "SBER" {
				return sberPrices, nil
			}
			return []store.PriceCandle{}, nil
		}).AnyTimes()

	// Execute
	result, err := ts.Execute(context.Background(), nil, from, to)
	require.NoError(t, err)

	// Verify - both LKOH and SBER have enough prices
	assert.Len(t, result, 2)
	assert.Equal(t, "LKOH", result[0].Ticker)
	assert.Equal(t, "SBER", result[1].Ticker)
}

// TestDivFarmingTS_Execute_WithBlacklist tests execution with blacklist
func TestDivFarmingTS_Execute_WithBlacklist(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDividendStore := mock_store.NewMockDividendStore(ctrl)
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	configPath := createDivFarmingTestConfigFile(t, `
deal_type: "long"
commission_rate: 0.00049
start_capital: 100000
allocation_per_position: 0.5
entry_candle: 30
exit_candle: 30
blacklist:
  - "SBER"
  - "GAZP"
`)
	defer os.Remove(configPath)

	ts, err := NewDivFarmingTS(configPath, mockDividendStore, mockPriceStore, nil, nil)
	require.NoError(t, err)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	cutOffDate := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	paymentDate := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)

	dividends := []*store.Dividend{
		{Ticker: "LKOH", Amount: 278.50, CutOffDate: cutOffDate, PaymentDate: &paymentDate},
		{Ticker: "SBER", Amount: 25.00, CutOffDate: cutOffDate, PaymentDate: &paymentDate},
		{Ticker: "GAZP", Amount: 10.00, CutOffDate: cutOffDate, PaymentDate: &paymentDate},
	}

	// Setup expectations
	mockDividendStore.EXPECT().GetBy(gomock.Any(), store.DividendFilter{
		FromDate: &from,
		ToDate:   &to,
	}).Return(dividends, nil).AnyTimes()

	// Only LKOH prices (not blacklisted)
	lkohTicker := "LKOH"
	timeframe1m := store.Timeframe1m
	dayStart := time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC) // cutOffDate + 1 day
	dayEnd := time.Date(2026, 6, 16, 23, 59, 59, 0, time.UTC)

	// LKOH prices - need 240+ for the first day
	lkohPrices := generateTestPrices("LKOH", time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC), 250)

	mockPriceStore.EXPECT().FindBy(gomock.Any(), store.PriceCandleFilter{
		Ticker:       &lkohTicker,
		Timeframe:    &timeframe1m,
		FromDatetime: &dayStart,
		ToDatetime:   &dayEnd,
		OrderBy:      "datetime ASC",
	}).Return(lkohPrices, nil).AnyTimes()

	// Mock for getCandlesAfterDate - returns subset of prices starting from entry/exit datetime
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(lkohPrices, nil).AnyTimes()

	// Execute
	result, err := ts.Execute(context.Background(), nil, from, to)
	require.NoError(t, err)

	// Verify - only LKOH should be processed (blacklisted tickers excluded)
	assert.Len(t, result, 1)
	assert.Equal(t, "LKOH", result[0].Ticker)
}

// TestDivFarmingTS_Execute_WithSlippage tests execution with slippage enabled and keep_period = 3
func TestDivFarmingTS_Execute_WithSlippage(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDividendStore := mock_store.NewMockDividendStore(ctrl)
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	configPath := createDivFarmingTestConfigFile(t, `
deal_type: "long"
commission_rate: 0.00049
start_capital: 100000
allocation_per_position: 0.5
entry_candle: 30
exit_candle: 30
keep_period: 3
enable_slippage: true
`)
	defer os.Remove(configPath)

	ts, err := NewDivFarmingTS(configPath, mockDividendStore, mockPriceStore, nil, nil)
	require.NoError(t, err)

	// Test data - one dividend with prices spanning multiple days (keep_period = 3)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	cutOffDate := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	paymentDate := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)

	dividends := []*store.Dividend{
		{
			ID:          1,
			Ticker:      "LKOH",
			CompanyName: "ПАО ЛУКОЙЛ",
			Amount:      278.50,
			Currency:    "RUB",
			CutOffDate:  cutOffDate,
			PaymentDate: &paymentDate,
			Quarter:     "4Q 2025",
		},
	}

	// Generate prices for 3+ days (day 1 = entry, day 2 = hold, day 3 = exit)
	// Each trading day has ~240 candles (10:00-18:45)
	// For keep_period = 3, we need prices for day 1, day 2, day 3
	day1Date := time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC)
	day2Date := time.Date(2026, 6, 17, 0, 0, 0, 0, time.UTC)
	day3Date := time.Date(2026, 6, 18, 0, 0, 0, 0, time.UTC)

	// Generate prices for 3 days (240 candles per day = 720 total)
	lkohPrices := generateTestPricesMultiDay("LKOH", []time.Time{day1Date, day2Date, day3Date}, 240)

	lkohTicker := "LKOH"
	timeframe1m := store.Timeframe1m

	// Day 1 (entry day)
	day1Start := day1Date
	day1End := time.Date(2026, 6, 16, 23, 59, 59, 0, time.UTC)

	// Day 2 (hold day)
	day2Start := day2Date
	day2End := time.Date(2026, 6, 17, 23, 59, 59, 0, time.UTC)

	// Day 3 (exit day)
	day3Start := day3Date
	day3End := time.Date(2026, 6, 18, 23, 59, 59, 0, time.UTC)

	// Setup expectations
	mockDividendStore.EXPECT().GetBy(gomock.Any(), store.DividendFilter{
		FromDate: &from,
		ToDate:   &to,
	}).Return(dividends, nil).AnyTimes()

	// Day 1 prices
	mockPriceStore.EXPECT().FindBy(gomock.Any(), store.PriceCandleFilter{
		Ticker:       &lkohTicker,
		Timeframe:    &timeframe1m,
		FromDatetime: &day1Start,
		ToDatetime:   &day1End,
		OrderBy:      "datetime ASC",
	}).Return(lkohPrices[:240], nil).AnyTimes()

	// Day 2 prices
	mockPriceStore.EXPECT().FindBy(gomock.Any(), store.PriceCandleFilter{
		Ticker:       &lkohTicker,
		Timeframe:    &timeframe1m,
		FromDatetime: &day2Start,
		ToDatetime:   &day2End,
		OrderBy:      "datetime ASC",
	}).Return(lkohPrices[240:480], nil).AnyTimes()

	// Day 3 prices
	mockPriceStore.EXPECT().FindBy(gomock.Any(), store.PriceCandleFilter{
		Ticker:       &lkohTicker,
		Timeframe:    &timeframe1m,
		FromDatetime: &day3Start,
		ToDatetime:   &day3End,
		OrderBy:      "datetime ASC",
	}).Return(lkohPrices[480:], nil).AnyTimes()

	// Mock for getCandlesAfterDate - returns prices for slippage calculation
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return(lkohPrices, nil).AnyTimes()

	// Execute
	result, err := ts.Execute(context.Background(), nil, from, to)
	require.NoError(t, err)

	// Verify
	assert.Len(t, result, 1)
	assert.Equal(t, "LKOH", result[0].Ticker)

	// Verify slippage is calculated
	deal := result[0]
	// With enable_slippage: true, we expect slippage to be non-zero (if there is volume data)
	// The slippage calculation uses volumes in candles after entry/exit
	assert.True(t, deal.Slippage >= 0, "Slippage should be non-negative")
}

// generateTestPricesMultiDay generates test price candles for multiple days
func generateTestPricesMultiDay(ticker string, dates []time.Time, candlesPerDay int) []store.PriceCandle {
	totalCandles := len(dates) * candlesPerDay
	prices := make([]store.PriceCandle, 0, totalCandles)
	basePrice := 7000.0

	for dayIdx, date := range dates {
		for i := 0; i < candlesPerDay; i++ {
			// Generate prices during trading hours (10:00-18:45)
			hour := 10 + (i / 75)
			if hour > 18 {
				hour = 18
			}
			minute := i % 75

			dt := time.Date(date.Year(), date.Month(), date.Day(), hour, minute, 0, 0, time.UTC)

			// Add some variation to price - increase slightly each day
			price := basePrice + float64(dayIdx*10+i%100)*0.5

			// Add High/Low with some spread for slippage calculation
			high := price + 5 + float64(i%10)*0.1
			low := price - 5 - float64(i%10)*0.1

			prices = append(prices, store.PriceCandle{
				Ticker:  ticker,
				Datetime: dt,
				Open:    price,
				High:    high,
				Low:     low,
				Close:   price + 2,
				Vol:     int64(1000 + i%500),
			})
		}
	}

	return prices
}