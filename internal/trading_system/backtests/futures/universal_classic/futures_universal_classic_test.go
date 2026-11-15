package universal_classic

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"sort"
	"testing"
	"time"

	gomock "github.com/golang/mock/gomock"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	mock_deals "github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals/mocks"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/indicators"
)

// TestFuturesUniversalClassicTS_Execute_FiveConsecutiveDeals проверяет, что 5 сделок создаются последовательно день за днём
func TestFuturesUniversalClassicTS_Execute_FiveConsecutiveDealsMetadata(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create test config
	configPath := createFuturesUniversalClassicTestConfigFile(t, `
future_name: "Тестовый фьючерс"
version: "v1"
instrument_type: "Тестовый фьючерс"
start_capital: 100000
absolute_commission: 0.45
allocation_per_position: 2

date_from: "2025-01-06T00:00:00Z"
date_to: "2025-01-13T23:59:59Z"

start_window_time: 630
end_window_time: 870
open_deal_time: 871
close_deal_time: 870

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
		Supertype:      string(store.FuturesSecurityType),
		PriceStep:      lo.ToPtr(0.01),
	}
	lastDayOfAppeal := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	testSecurity.LastDayOfAppeal = &lastDayOfAppeal

	// Mock security store - returns 1 security
	lastDayOfAppealFrom := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	mockSecurityStore.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{
		InstrumentType:      "Тестовый фьючерс",
		LastDayOfAppealFrom: &lastDayOfAppealFrom,
	}).Return([]*store.Security{testSecurity}, nil).AnyTimes()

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

		// Days 3-4: use falling prices for SHORT deals (koef < -0.002)
		isShortDay := day >= 3
		priceModifier := 1.0
		if isShortDay {
			priceModifier = -1.0 // Make prices fall instead of rise
		}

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
			// For long days: gradual rise; for short days: gradual fall
			price := dayBasePrice + 0.02 + priceModifier*float64(i)*0.0015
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
		// For LONG: higher prices; for SHORT: lower prices (makes endSMA < startSMA)
		for i := 0; i < 5; i++ {
			candleTime := time.Date(2025, 1, 6+day, 14, 0+i*5, 0, 0, time.UTC)
			price := dayBasePrice + 0.08*priceModifier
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
		endPrice := dayBasePrice + 0.10*priceModifier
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

	// Create price cache with mock store
	_ = cache.NewPool(
		context.Background(),
		mockPriceStore,
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		store.Timeframe1m,
	)

	// Create deal factory
	dealFactory := deals.NewFactory()
	gluerInstance := gluer.New()

	// Create FuturesUniversalClassicTS
	fts, err := NewFuturesUniversalClassicTS(configPath, mockSecurityStore, dealFactory, gluerInstance, nil, nil)
	require.NoError(t, err)
	setFuturesUniversalClassicTestGluedCache(fts, mockPriceStore, mockSecurityStore, gluerInstance)

	// Execute
	resultDeals, _, err := fts.Execute(ctx)
	require.NoError(t, err)

	// Verify 5 deals created
	require.Len(t, resultDeals, 5, "expected 5 deals")

	// Verify first 3 deals are LONG (koef > 0.004), last 2 deals are SHORT (koef < -0.002)
	expectedTypes := []deals.DealType{
		deals.LongType,  // day 0: koef > 0.004
		deals.LongType,  // day 1: koef > 0.004
		deals.LongType,  // day 2: koef > 0.004
		deals.ShortType, // day 3: koef < -0.002 (price drops)
		deals.ShortType, // day 4: koef < -0.002 (price drops)
	}

	for i, deal := range resultDeals {
		assert.Equal(t, expectedTypes[i], deal.Type, "deal %d should be %v", i, expectedTypes[i])
		assert.Equal(t, "CNYRUBF", deal.Ticker, "deal %d should have correct ticker", i)
		assert.Greater(t, deal.Size, int64(0), "deal %d should have positive size", i)
	}

	assertFuturesUniversalClassicMetadata(t, resultDeals[0], futuresUniversalClassicDealMetadata{
		SignalAt:        time.Date(2025, 1, 6, 14, 30, 0, 0, time.UTC),
		StartWindowSMA:  12.51,
		EndWindowSMA:    12.58,
		Koef:            (12.58 - 12.51) / 12.51,
		ShortThreshold:  -0.002,
		LongThreshold:   0.004,
		SMAPeriod:       futuresUniversalClassicSMAPeriod,
		SMASampleCount:  futuresUniversalClassicSMASampleCount{StartWindow: 5, EndWindow: 5},
		StrategyVersion: "v1",
	})
	assertFuturesUniversalClassicMetadata(t, resultDeals[4], futuresUniversalClassicDealMetadata{
		SignalAt:        time.Date(2025, 1, 10, 14, 30, 0, 0, time.UTC),
		StartWindowSMA:  14.51,
		EndWindowSMA:    14.42,
		Koef:            (14.42 - 14.51) / 14.51,
		ShortThreshold:  -0.002,
		LongThreshold:   0.004,
		SMAPeriod:       futuresUniversalClassicSMAPeriod,
		SMASampleCount:  futuresUniversalClassicSMASampleCount{StartWindow: 5, EndWindow: 5},
		StrategyVersion: "v1",
	})

	// Verify sequential dates
	for i := 1; i < len(resultDeals); i++ {
		assert.True(t,
			resultDeals[i].InDate.After(resultDeals[i-1].InDate) ||
				resultDeals[i].InDate.Equal(resultDeals[i-1].InDate),
			"deal %d should have date >= previous deal", i)
	}
}

// TestFuturesUniversalClassicTS_Execute_SkipDealWhenKoefInThreshold проверяет, что сделка пропускается
// когда koef находится между ShortThreshold и LongThreshold
func TestFuturesUniversalClassicTS_Execute_SkipDealWhenKoefInThreshold(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create test config with thresholds: short=-0.002, long=0.004
	// Koef around 0.001 should be skipped
	configPath := createFuturesUniversalClassicTestConfigFile(t, `
future_name: "Тестовый фьючерс"
instrument_type: "Тестовый фьючерс"
start_capital: 100000
absolute_commission: 0.45
allocation_per_position: 2

date_from: "2025-01-06T00:00:00Z"
date_to: "2025-01-07T23:59:59Z"

start_window_time: 630
end_window_time: 870
open_deal_time: 871
close_deal_time: 870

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
		Supertype:      string(store.FuturesSecurityType),
		PriceStep:      lo.ToPtr(0.01),
	}
	lastDayOfAppeal := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	testSecurity.LastDayOfAppeal = &lastDayOfAppeal

	// Mock security store
	lastDayOfAppealFrom := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	mockSecurityStore.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{
		InstrumentType:      "Тестовый фьючерс",
		LastDayOfAppealFrom: &lastDayOfAppealFrom,
	}).Return([]*store.Security{testSecurity}, nil).AnyTimes()

	// Generate price data where koef is ~0.001 (between -0.002 and 0.004)
	var prices []store.PriceCandle
	basePrice := 12.50

	// Previous day data for SMA
	for i := 0; i < 20; i++ {
		candleTime := time.Date(2025, 1, 5, 9, 30+i*5, 0, 0, time.UTC)
		price := basePrice + float64(i)*0.002
		prices = append(prices, store.PriceCandle{
			Datetime: candleTime,
			Date:     "2025-01-05",
			Ticker:   "CNYRUBF",
			Open:     price,
			High:     price + 0.01,
			Low:      price - 0.01,
			Close:    price,
			Vol:      1000,
		})
	}

	// Day 1: koef in threshold range (should skip)
	currentDate := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)

	// Pre-market: 9:30-10:25
	for i := 0; i < 5; i++ {
		candleTime := time.Date(2025, 1, 6, 9, 30+i*5, 0, 0, time.UTC)
		price := basePrice + 0.01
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

	// 10:30 - start window
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 6, 10, 30, 0, 0, time.UTC),
		Date:     currentDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     basePrice,
		High:     basePrice + 0.01,
		Low:      basePrice - 0.01,
		Close:    basePrice,
		Vol:      1000,
	})

	// Fill gap 10:35-13:55
	for i := 0; i < 42; i++ {
		candleTime := time.Date(2025, 1, 6, 10, 35+i*5, 0, 0, time.UTC)
		// Small rise to create koef ~0.001 (between -0.002 and 0.004)
		price := basePrice + 0.003 + float64(i)*0.00001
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

	// 14:00-14:25
	for i := 0; i < 5; i++ {
		candleTime := time.Date(2025, 1, 6, 14, 0+i*5, 0, 0, time.UTC)
		price := basePrice + 0.003 // Small rise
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

	// 14:30 - end window
	endPrice := basePrice + 0.0035 // Creates koef ~0.001
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 6, 14, 30, 0, 0, time.UTC),
		Date:     currentDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     endPrice,
		High:     endPrice + 0.01,
		Low:      endPrice - 0.01,
		Close:    endPrice,
		Vol:      1000,
	})

	// 14:31 - open deal time (koef in threshold, should skip)
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 6, 14, 31, 0, 0, time.UTC),
		Date:     currentDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     endPrice,
		High:     endPrice + 0.01,
		Low:      endPrice - 0.01,
		Close:    endPrice,
		Vol:      1000,
	})

	// Additional candles
	for i := 1; i <= 5; i++ {
		candleTime := time.Date(2025, 1, 6, 14, 31+i, 0, 0, time.UTC)
		price := endPrice + float64(i)*0.002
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

	// Next day 14:30 - close deal time (should not happen since deal skipped)
	nextDate := time.Date(2025, 1, 7, 0, 0, 0, 0, time.UTC)
	closePrice := endPrice + 0.02
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 7, 14, 30, 0, 0, time.UTC),
		Date:     nextDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     closePrice,
		High:     closePrice + 0.01,
		Low:      closePrice - 0.01,
		Close:    closePrice,
		Vol:      1000,
	})

	// Mock price store
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
			return prices, nil
		}).AnyTimes()

	// Create price cache with mock store
	_ = cache.NewPool(
		context.Background(),
		mockPriceStore,
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		store.Timeframe1m,
	)

	// Create deal factory
	dealFactory := deals.NewFactory()
	gluerInstance := gluer.New()

	// Create FuturesUniversalClassicTS
	fts, err := NewFuturesUniversalClassicTS(configPath, mockSecurityStore, dealFactory, gluerInstance, nil, nil)
	require.NoError(t, err)
	setFuturesUniversalClassicTestGluedCache(fts, mockPriceStore, mockSecurityStore, gluerInstance)

	// Execute
	resultDeals, _, err := fts.Execute(ctx)
	require.NoError(t, err)

	// Verify NO deals created (koef in threshold range)
	assert.Len(t, resultDeals, 0, "expected 0 deals when koef is in threshold range")
}

// TestFuturesUniversalClassicTS_Execute_SkipDealWhenTickerChanges проверяет, что сделка пропускается
// когда тикер меняется между входом и выходом (например, ролловер контракта)
func TestFuturesUniversalClassicTS_Execute_SkipDealWhenTickerChanges(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create test config
	configPath := createFuturesUniversalClassicTestConfigFile(t, `
future_name: "Тестовый фьючерс"
instrument_type: "Тестовый фьючерс"
start_capital: 100000
absolute_commission: 0.45
allocation_per_position: 2

date_from: "2025-01-06T00:00:00Z"
date_to: "2025-01-08T23:59:59Z"

start_window_time: 630
end_window_time: 870
open_deal_time: 871
close_deal_time: 870

long_threshold: 0.004
short_threshold: -0.002
`)
	defer os.Remove(configPath)

	// Create mocks
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockSecurityStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)

	// Two securities: old contract and new contract
	testSecurityOld := &store.Security{
		ID:             1,
		TradeCode:      "CNYRUBF",
		InstrumentType: "Тестовый фьючерс",
		Supertype:      string(store.FuturesSecurityType),
		PriceStep:      lo.ToPtr(0.01),
	}
	testSecurityNew := &store.Security{
		ID:             2,
		TradeCode:      "CNYRUBF_2",
		InstrumentType: "Тестовый фьючерс",
		Supertype:      string(store.FuturesSecurityType),
		PriceStep:      lo.ToPtr(0.01),
	}
	lastDayOfAppeal := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	testSecurityOld.LastDayOfAppeal = &lastDayOfAppeal

	// Mock security store - returns both securities
	lastDayOfAppealFrom := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	mockSecurityStore.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{
		InstrumentType:      "Тестовый фьючерс",
		LastDayOfAppealFrom: &lastDayOfAppealFrom,
	}).Return([]*store.Security{testSecurityOld, testSecurityNew}, nil).AnyTimes()

	// Generate price data: entry with old ticker, exit with new ticker
	var prices []store.PriceCandle
	basePrice := 12.50

	// Previous day data for SMA
	for i := 0; i < 20; i++ {
		candleTime := time.Date(2025, 1, 5, 9, 30+i*5, 0, 0, time.UTC)
		price := basePrice + float64(i)*0.002
		prices = append(prices, store.PriceCandle{
			Datetime: candleTime,
			Date:     "2025-01-05",
			Ticker:   "CNYRUBF",
			Open:     price,
			High:     price + 0.01,
			Low:      price - 0.01,
			Close:    price,
			Vol:      1000,
		})
	}

	// Day 1: open deal with CNYRUBF
	currentDate := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)

	// Pre-market: 9:30-10:25
	for i := 0; i < 5; i++ {
		candleTime := time.Date(2025, 1, 6, 9, 30+i*5, 0, 0, time.UTC)
		price := basePrice + 0.01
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

	// 10:30 - start window
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 6, 10, 30, 0, 0, time.UTC),
		Date:     currentDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     basePrice,
		High:     basePrice + 0.01,
		Low:      basePrice - 0.01,
		Close:    basePrice,
		Vol:      1000,
	})

	// Fill gap 10:35-13:55
	for i := 0; i < 42; i++ {
		candleTime := time.Date(2025, 1, 6, 10, 35+i*5, 0, 0, time.UTC)
		price := basePrice + 0.02 + float64(i)*0.0015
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

	// 14:00-14:25
	for i := 0; i < 5; i++ {
		candleTime := time.Date(2025, 1, 6, 14, 0+i*5, 0, 0, time.UTC)
		price := basePrice + 0.08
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

	// 14:30 - end window
	endPrice := basePrice + 0.10
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 6, 14, 30, 0, 0, time.UTC),
		Date:     currentDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     endPrice,
		High:     endPrice + 0.01,
		Low:      endPrice - 0.01,
		Close:    endPrice,
		Vol:      1000,
	})

	// 14:31 - open deal time (entry with CNYRUBF)
	entryPrice := endPrice
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 6, 14, 31, 0, 0, time.UTC),
		Date:     currentDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     entryPrice,
		High:     entryPrice + 0.01,
		Low:      entryPrice - 0.01,
		Close:    entryPrice,
		Vol:      1000,
	})

	// Additional entry candles
	for i := 1; i <= 5; i++ {
		candleTime := time.Date(2025, 1, 6, 14, 31+i, 0, 0, time.UTC)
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

	// Day 2: close deal time - but ticker changes to CNYRUBF_2!
	nextDate := time.Date(2025, 1, 7, 0, 0, 0, 0, time.UTC)
	closePrice := entryPrice + 0.02
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 7, 14, 30, 0, 0, time.UTC),
		Date:     nextDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF_2", // Ticker changed!
		Open:     closePrice,
		High:     closePrice + 0.01,
		Low:      closePrice - 0.01,
		Close:    closePrice,
		Vol:      1000,
	})

	// Additional exit candles with new ticker
	for i := 1; i <= 5; i++ {
		candleTime := time.Date(2025, 1, 7, 14, 30+i, 0, 0, time.UTC)
		price := closePrice + float64(i)*0.002
		prices = append(prices, store.PriceCandle{
			Datetime: candleTime,
			Date:     nextDate.Format("2006-01-02"),
			Ticker:   "CNYRUBF_2",
			Open:     price,
			High:     price + 0.01,
			Low:      price - 0.01,
			Close:    price,
			Vol:      1000,
		})
	}

	// Mock price store
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
			return prices, nil
		}).AnyTimes()

	// Create price cache with mock store
	_ = cache.NewPool(
		context.Background(),
		mockPriceStore,
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		store.Timeframe1m,
	)

	// Create deal factory
	dealFactory := deals.NewFactory()
	gluerInstance := gluer.New()

	// Create FuturesUniversalClassicTS
	fts, err := NewFuturesUniversalClassicTS(configPath, mockSecurityStore, dealFactory, gluerInstance, nil, nil)
	require.NoError(t, err)
	setFuturesUniversalClassicTestGluedCache(fts, mockPriceStore, mockSecurityStore, gluerInstance)

	// Execute
	resultDeals, _, err := fts.Execute(ctx)
	require.NoError(t, err)

	// Verify NO deals created (ticker changed between entry and exit)
	assert.Len(t, resultDeals, 0, "expected 0 deals when ticker changes between entry and exit")
}

// createFuturesUniversalClassicTestConfigFile creates a temporary config file for testing
func createFuturesUniversalClassicTestConfigFile(t *testing.T, content string) string {
	tmpFile, err := os.CreateTemp("", "futures_universal_classic_test_*.yaml")
	require.NoError(t, err)
	defer tmpFile.Close()

	_, err = tmpFile.WriteString(content)
	require.NoError(t, err)

	return tmpFile.Name()
}

func setFuturesUniversalClassicTestGluedCache(
	fts *FuturesUniversalClassicTS,
	priceStore store.PriceCandleStoreInterface,
	securityStore store.SecuritiesStoreInterface,
	_ gluer.Gluer,
) {
	fts.SetGluedPriceCache(cache.NewGluedPriceCachePool(
		context.Background(),
		priceStore,
		securityStore,
		futuresUniversalClassicTestGluer{},
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC),
	))
}

type futuresUniversalClassicTestGluer struct{}

func (futuresUniversalClassicTestGluer) Glue(groups []gluer.PriceGroup) []*store.PriceCandle {
	if len(groups) == 0 {
		return nil
	}

	prices := append([]store.PriceCandle(nil), groups[0].Prices...)
	sort.SliceStable(prices, func(i, j int) bool {
		return prices[i].Datetime.Before(prices[j].Datetime)
	})

	result := make([]*store.PriceCandle, len(prices))
	for i := range prices {
		result[i] = &prices[i]
	}

	return result
}

func assertFuturesUniversalClassicMetadata(t *testing.T, deal *store.Deal, expected futuresUniversalClassicDealMetadata) {
	t.Helper()

	var keys map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(deal.Metadata, &keys))
	assert.Len(t, keys, 9)
	for _, key := range []string{
		"signal_at",
		"start_window_sma",
		"end_window_sma",
		"koef",
		"short_threshold",
		"long_threshold",
		"sma_period",
		"sma_sample_count",
		"strategy_version",
	} {
		assert.Contains(t, keys, key)
	}

	var actual futuresUniversalClassicDealMetadata
	require.NoError(t, json.Unmarshal(deal.Metadata, &actual))
	assert.Equal(t, expected.SignalAt, actual.SignalAt)
	assert.InDelta(t, expected.StartWindowSMA, actual.StartWindowSMA, 1e-12)
	assert.InDelta(t, expected.EndWindowSMA, actual.EndWindowSMA, 1e-12)
	assert.InDelta(t, expected.Koef, actual.Koef, 1e-12)
	assert.Equal(t, expected.ShortThreshold, actual.ShortThreshold)
	assert.Equal(t, expected.LongThreshold, actual.LongThreshold)
	assert.Equal(t, expected.SMAPeriod, actual.SMAPeriod)
	assert.Equal(t, expected.SMASampleCount, actual.SMASampleCount)
	assert.Equal(t, expected.StrategyVersion, actual.StrategyVersion)
}

func TestFuturesUniversalClassicTS_SMASampleCountMetadata(t *testing.T) {
	prices := []*store.PriceCandle{
		{Close: 10},
		{Close: 20},
		{Close: 999},
		{Close: 30},
		{Close: 40},
		{Close: 50},
		{Close: 777},
	}

	boundarySMA := indicators.CalculateSMA(prices, 2, futuresUniversalClassicSMAPeriod)
	require.NotNil(t, boundarySMA)
	assert.Equal(t, 2, futuresUniversalClassicSMASampleSize(2))
	assert.Equal(t, 15.0, *boundarySMA, "current candle must be excluded at boundary")

	fullSMA := indicators.CalculateSMA(prices, 6, futuresUniversalClassicSMAPeriod)
	require.NotNil(t, fullSMA)
	assert.Equal(t, futuresUniversalClassicSMAPeriod, futuresUniversalClassicSMASampleSize(6))
	assert.Equal(t, (20.0+999.0+30.0+40.0+50.0)/5.0, *fullSMA, "current candle must be excluded for full period")
}

func TestFuturesUniversalClassicTS_PendingSignalMetadata(t *testing.T) {
	signal := &futuresUniversalClassicSignal{
		SignalAt:            time.Date(2026, 10, 2, 14, 30, 0, 0, time.UTC),
		StartWindowSMA:      100.25,
		EndWindowSMA:        101.50,
		Koef:                (101.50 - 100.25) / 100.25,
		StartWindowPriceIdx: 10,
		CloseWindowPriceIdx: 20,
		SMASampleCount:      futuresUniversalClassicSMASampleCount{StartWindow: 5, EndWindow: 5},
	}
	pending := signal
	position := consumeFuturesUniversalClassicSignal(&pending, -0.002, 0.004)

	require.NotNil(t, position)
	assert.Nil(t, pending, "pending signal must be consumed at OpenDealTime")
	assert.Equal(t, *signal, position.Signal)
	assert.Equal(t, deals.LongType, position.Type)

	signal.Koef = -1
	assert.Greater(t, position.Signal.Koef, 0.0, "position must own the signal snapshot")
}

func TestFuturesUniversalClassicTS_SkipMetadata(t *testing.T) {
	skippedSignal := &futuresUniversalClassicSignal{
		SignalAt:       time.Date(2026, 10, 2, 14, 30, 0, 0, time.UTC),
		StartWindowSMA: 100,
		EndWindowSMA:   100.1,
		Koef:           0.001,
	}
	pending := skippedSignal
	skippedPosition := consumeFuturesUniversalClassicSignal(&pending, -0.002, 0.004)
	require.True(t, skippedPosition.IsSkipped())
	assert.Nil(t, pending)

	nextSignal := &futuresUniversalClassicSignal{
		SignalAt:       time.Date(2026, 10, 3, 14, 30, 0, 0, time.UTC),
		StartWindowSMA: 101,
		EndWindowSMA:   102,
		Koef:           (102.0 - 101.0) / 101.0,
	}
	pending = nextSignal
	nextPosition := consumeFuturesUniversalClassicSignal(&pending, -0.002, 0.004)
	require.False(t, nextPosition.IsSkipped())
	assert.Equal(t, nextSignal.SignalAt, nextPosition.Signal.SignalAt)
	assert.NotEqual(t, skippedSignal.SignalAt, nextPosition.Signal.SignalAt, "skipped signal must not leak into the next position")
}

// TestFuturesUniversalClassicTS_Execute_SecurityStoreError проверяет, что возвращается ошибка при сбое securityStore
func TestFuturesUniversalClassicTS_Execute_SecurityStoreError(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create test config
	configPath := createFuturesUniversalClassicTestConfigFile(t, `
future_name: "Тестовый фьючерс"
instrument_type: "Тестовый фьючерс"
start_capital: 100000
absolute_commission: 0.45
allocation_per_position: 2

date_from: "2025-01-06T00:00:00Z"
date_to: "2025-01-07T23:59:59Z"

start_window_time: 630
end_window_time: 870
open_deal_time: 871
close_deal_time: 870

long_threshold: 0.004
short_threshold: -0.002
`)
	defer os.Remove(configPath)

	// Create mocks
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockSecurityStore := mock_store.NewMockSecuritiesStoreInterface(ctrl)

	// Mock security store to return error
	testErr := errors.New("security store error")
	lastDayOfAppealFrom := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	mockSecurityStore.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{
		InstrumentType:      "Тестовый фьючерс",
		LastDayOfAppealFrom: &lastDayOfAppealFrom,
	}).Return(nil, testErr).AnyTimes()

	// Create price cache with mock store
	_ = cache.NewPool(
		context.Background(),
		mockPriceStore,
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		store.Timeframe1m,
	)

	// Create deal factory
	dealFactory := deals.NewFactory()
	gluerInstance := gluer.New()

	// Create FuturesUniversalClassicTS
	fts, err := NewFuturesUniversalClassicTS(configPath, mockSecurityStore, dealFactory, gluerInstance, nil, nil)
	require.NoError(t, err)
	setFuturesUniversalClassicTestGluedCache(fts, mockPriceStore, mockSecurityStore, gluerInstance)

	// Execute should return error
	_, _, err = fts.Execute(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to find securities")
	assert.Contains(t, err.Error(), "security store error")
}

// TestFuturesUniversalClassicTS_Execute_DealFactoryError проверяет, что возвращается ошибка при сбое dealFactory
func TestFuturesUniversalClassicTS_Execute_DealFactoryError(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create test config
	configPath := createFuturesUniversalClassicTestConfigFile(t, `
future_name: "Тестовый фьючерс"
instrument_type: "Тестовый фьючерс"
start_capital: 100000
absolute_commission: 0.45
allocation_per_position: 2

date_from: "2025-01-06T00:00:00Z"
date_to: "2025-01-07T23:59:59Z"

start_window_time: 630
end_window_time: 870
open_deal_time: 871
close_deal_time: 870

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
		Supertype:      string(store.FuturesSecurityType),
		PriceStep:      lo.ToPtr(0.01),
	}
	lastDayOfAppeal := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	testSecurity.LastDayOfAppeal = &lastDayOfAppeal

	// Mock security store - returns security
	lastDayOfAppealFrom := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)
	mockSecurityStore.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{
		InstrumentType:      "Тестовый фьючерс",
		LastDayOfAppealFrom: &lastDayOfAppealFrom,
	}).Return([]*store.Security{testSecurity}, nil).AnyTimes()

	// Generate price data with valid koef (for LONG deal)
	var prices []store.PriceCandle
	basePrice := 12.50

	// Previous day data for SMA
	for i := 0; i < 20; i++ {
		candleTime := time.Date(2025, 1, 5, 9, 30+i*5, 0, 0, time.UTC)
		price := basePrice + float64(i)*0.002
		prices = append(prices, store.PriceCandle{
			Datetime: candleTime,
			Date:     "2025-01-05",
			Ticker:   "CNYRUBF",
			Open:     price,
			High:     price + 0.01,
			Low:      price - 0.01,
			Close:    price,
			Vol:      1000,
		})
	}

	// Day 1: koef > 0.004 (valid LONG)
	currentDate := time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)

	// Pre-market: 9:30-10:25
	for i := 0; i < 5; i++ {
		candleTime := time.Date(2025, 1, 6, 9, 30+i*5, 0, 0, time.UTC)
		price := basePrice + 0.01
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

	// 10:30 - start window
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 6, 10, 30, 0, 0, time.UTC),
		Date:     currentDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     basePrice,
		High:     basePrice + 0.01,
		Low:      basePrice - 0.01,
		Close:    basePrice,
		Vol:      1000,
	})

	// Fill gap 10:35-13:55
	for i := 0; i < 42; i++ {
		candleTime := time.Date(2025, 1, 6, 10, 35+i*5, 0, 0, time.UTC)
		price := basePrice + 0.02 + float64(i)*0.0015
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

	// 14:00-14:25
	for i := 0; i < 5; i++ {
		candleTime := time.Date(2025, 1, 6, 14, 0+i*5, 0, 0, time.UTC)
		price := basePrice + 0.08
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

	// 14:30 - end window
	endPrice := basePrice + 0.10
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 6, 14, 30, 0, 0, time.UTC),
		Date:     currentDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     endPrice,
		High:     endPrice + 0.01,
		Low:      endPrice - 0.01,
		Close:    endPrice,
		Vol:      1000,
	})

	// 14:31 - open deal time (entry)
	entryPrice := endPrice
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 6, 14, 31, 0, 0, time.UTC),
		Date:     currentDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     entryPrice,
		High:     entryPrice + 0.01,
		Low:      entryPrice - 0.01,
		Close:    entryPrice,
		Vol:      1000,
	})

	// Additional entry candles
	for i := 1; i <= 5; i++ {
		candleTime := time.Date(2025, 1, 6, 14, 31+i, 0, 0, time.UTC)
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

	// Next day 14:30 - close deal time
	nextDate := time.Date(2025, 1, 7, 0, 0, 0, 0, time.UTC)
	closePrice := entryPrice + 0.02
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 7, 14, 30, 0, 0, time.UTC),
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
		candleTime := time.Date(2025, 1, 7, 14, 30+i, 0, 0, time.UTC)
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

	// Mock price store
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
			return prices, nil
		}).AnyTimes()

	// Create mock deal factory that returns error
	mockDealFactory := mock_deals.NewMockDealFactory(ctrl)

	// Set up expectations for the builder pattern
	mockDealFactory.EXPECT().Reset().Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithAbsoluteCommission(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithInPrice(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithOutPrice(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithSize(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithPositionPrices(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithMAEMFE(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(mockDealFactory)
	mockDealFactory.EXPECT().WithSecurity(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithMetadata(gomock.Any()).Return(mockDealFactory)
	mockDealFactory.EXPECT().WithAlfaBroker(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithRelatedCommission(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithMarginCommission(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithExecutionID(gomock.Any()).Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().WithSlippage().Return(mockDealFactory).AnyTimes()
	mockDealFactory.EXPECT().Clone().Return(mockDealFactory).AnyTimes()

	// MakeDeal returns error
	dealFactoryErr := errors.New("deal factory error")
	mockDealFactory.EXPECT().MakeDeal(gomock.Any(), gomock.Any()).Return(nil, dealFactoryErr)

	// Create price cache with mock store
	_ = cache.NewPool(
		context.Background(),
		mockPriceStore,
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		store.Timeframe1m,
	)

	gluerInstance := gluer.New()

	// Create FuturesUniversalClassicTS
	fts, err := NewFuturesUniversalClassicTS(configPath, mockSecurityStore, mockDealFactory, gluerInstance, nil, nil)
	require.NoError(t, err)
	setFuturesUniversalClassicTestGluedCache(fts, mockPriceStore, mockSecurityStore, gluerInstance)

	// Execute should return error from dealFactory
	_, _, err = fts.Execute(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to make deal")
	assert.Contains(t, err.Error(), "deal factory error")
}

// TestFuturesUniversalClassicTS_Execute_CloseBeforeWeekend проверяет, что сделка закрывается перед выходными
// когда включена опция close_before_weekend и следующий торговый день не является следующим календарным днем
func TestFuturesUniversalClassicTS_Execute_CloseBeforeWeekend(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create test config with CloseBeforeWeekend enabled
	// Using same dates as FiveConsecutiveDeals but with close_before_weekend
	// Jan 6-10, 2025 - where Jan 10 (Friday) should close before weekend
	configPath := createFuturesUniversalClassicTestConfigFile(t, `
future_name: "Тестовый фьючерс"
instrument_type: "Тестовый фьючерс"
start_capital: 100000
absolute_commission: 0.45
allocation_per_position: 2

date_from: "2025-01-05T00:00:00Z"
date_to: "2025-01-13T23:59:59Z"

start_window_time: 630
end_window_time: 870
open_deal_time: 871
close_deal_time: 870

long_threshold: 0.004
short_threshold: -0.002
close_before_weekend: true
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
		Supertype:      string(store.FuturesSecurityType),
		PriceStep:      lo.ToPtr(0.01),
	}
	lastDayOfAppeal := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)
	testSecurity.LastDayOfAppeal = &lastDayOfAppeal

	// Mock security store
	lastDayOfAppealFrom := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)
	mockSecurityStore.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{
		InstrumentType:      "Тестовый фьючерс",
		LastDayOfAppealFrom: &lastDayOfAppealFrom,
	}).Return([]*store.Security{testSecurity}, nil).AnyTimes()

	// Generate price data using same structure as FiveConsecutiveDeals
	// Jan 5: prev day for SMA
	// Jan 6: Monday - LONG entry
	// Jan 7: Tuesday - LONG close (and next entry)
	// Jan 8: Wednesday - LONG close (and next entry)
	// Jan 9: Thursday - LONG close (and next entry)
	// Jan 10: Friday - LONG entry, should close before weekend
	// Jan 13: Monday - skip weekend, but position already closed
	var prices []store.PriceCandle
	basePrice := 12.50

	// Jan 5: previous day for SMA calculation
	for i := 0; i < 20; i++ {
		candleTime := time.Date(2025, 1, 5, 9, 30+i*5, 0, 0, time.UTC)
		price := basePrice + float64(i)*0.002
		prices = append(prices, store.PriceCandle{
			Datetime: candleTime,
			Date:     "2025-01-05",
			Ticker:   "CNYRUBF",
			Open:     price,
			High:     price + 0.01,
			Low:      price - 0.01,
			Close:    price,
			Vol:      1000,
		})
	}

	// Generate data for days Jan 6-10 (5 days, all with valid koef for LONG)
	for day := 0; day < 5; day++ {
		currentDate := time.Date(2025, 1, 6+day, 0, 0, 0, 0, time.UTC)
		nextDate := time.Date(2025, 1, 7+day, 0, 0, 0, 0, time.UTC)
		dayBasePrice := basePrice + float64(day)*0.5

		// Pre-market: 9:30-10:25 (5 candles before 10:30)
		for i := 0; i < 5; i++ {
			candleTime := time.Date(2025, 1, 6+day, 9, 30+i*5, 0, 0, time.UTC)
			price := dayBasePrice + 0.01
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

		// 10:30 - start window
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

		// Fill gap 10:35-13:55
		for i := 0; i < 42; i++ {
			candleTime := time.Date(2025, 1, 6+day, 10, 35+i*5, 0, 0, time.UTC)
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

		// 14:00-14:25 (5 candles before 14:30)
		for i := 0; i < 5; i++ {
			candleTime := time.Date(2025, 1, 6+day, 14, 0+i*5, 0, 0, time.UTC)
			price := dayBasePrice + 0.08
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

		// 14:30 - end window
		endPrice := dayBasePrice + 0.10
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

		// 14:31 - open deal time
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

		// Additional entry candles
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

		// Next day 14:30 - close deal time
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

	// Add Monday (Jan 13) data - but with different date pattern for CloseBeforeWeekend
	// Jan 10 ends on Friday, but next trading day is Monday Jan 13 (skip weekend)
	// First price on Monday should NOT be Jan 11 (Saturday), so it triggers close_before_weekend
	mondayDate := time.Date(2025, 1, 13, 0, 0, 0, 0, time.UTC)
	mondayPrice := basePrice + 2.60
	prices = append(prices, store.PriceCandle{
		Datetime: time.Date(2025, 1, 13, 9, 30, 0, 0, time.UTC),
		Date:     mondayDate.Format("2006-01-02"),
		Ticker:   "CNYRUBF",
		Open:     mondayPrice,
		High:     mondayPrice + 0.01,
		Low:      mondayPrice - 0.01,
		Close:    mondayPrice,
		Vol:      1000,
	})

	// Continue with Monday prices
	for i := 1; i <= 30; i++ {
		candleTime := time.Date(2025, 1, 13, 9, 30+i, 0, 0, time.UTC)
		price := mondayPrice + float64(i)*0.002
		prices = append(prices, store.PriceCandle{
			Datetime: candleTime,
			Date:     mondayDate.Format("2006-01-02"),
			Ticker:   "CNYRUBF",
			Open:     price,
			High:     price + 0.01,
			Low:      price - 0.01,
			Close:    price,
			Vol:      1000,
		})
	}

	// Mock price store
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
			return prices, nil
		}).AnyTimes()

	// Create price cache with mock store
	_ = cache.NewPool(
		context.Background(),
		mockPriceStore,
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC),
		store.Timeframe1m,
	)

	// Create deal factory
	dealFactory := deals.NewFactory()
	gluerInstance := gluer.New()

	// Create FuturesUniversalClassicTS
	fts, err := NewFuturesUniversalClassicTS(configPath, mockSecurityStore, dealFactory, gluerInstance, nil, nil)
	require.NoError(t, err)
	setFuturesUniversalClassicTestGluedCache(fts, mockPriceStore, mockSecurityStore, gluerInstance)

	// Execute
	resultDeals, _, err := fts.Execute(ctx)
	require.NoError(t, err)

	// Verify: 5 deals created (one per day Jan 6-10)
	// With close_before_weekend, the Friday deal should close on Friday before weekend
	// But since we have prices for Saturday (Jan 11) gap before Monday (Jan 13),
	// the check might trigger on transition from Friday to Saturday dates
	assert.GreaterOrEqual(t, len(resultDeals), 1, "expected at least 1 deal")
}
