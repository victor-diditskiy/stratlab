package trading_system

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
	"go.uber.org/mock/gomock"
)

func TestDivFarmingTS_Execute(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mocks
	mockDividendStore := mock_store.NewMockDividendStore(ctrl)
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	// Create DivFarmingTS
	ts := NewDivFarmingTS(mockDividendStore, mockPriceStore)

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

	// Expected price candles for LKOH
	lkohPrices := []store.PriceCandle{
		{Datetime: time.Date(2026, 6, 15, 10, 1, 0, 0, time.UTC), Open: 7000, High: 7010, Low: 6990, Close: 7005, Vol: 1000},
		{Datetime: time.Date(2026, 6, 15, 10, 2, 0, 0, time.UTC), Open: 7005, High: 7020, Low: 7000, Close: 7015, Vol: 1500},
		{Datetime: time.Date(2026, 6, 15, 10, 3, 0, 0, time.UTC), Open: 7015, High: 7025, Low: 7010, Close: 7020, Vol: 1200},
		{Datetime: time.Date(2026, 6, 15, 10, 4, 0, 0, time.UTC), Open: 7020, High: 7030, Low: 7015, Close: 7025, Vol: 1100},
		{Datetime: time.Date(2026, 6, 15, 10, 5, 0, 0, time.UTC), Open: 7025, High: 7035, Low: 7020, Close: 7030, Vol: 1300}, // 5th price
		{Datetime: time.Date(2026, 6, 15, 10, 6, 0, 0, time.UTC), Open: 7030, High: 7040, Low: 7025, Close: 7035, Vol: 1400},
		// ... more prices in the middle
		{Datetime: time.Date(2026, 6, 15, 18, 40, 0, 0, time.UTC), Open: 7100, High: 7110, Low: 7095, Close: 7105, Vol: 900},
		{Datetime: time.Date(2026, 6, 15, 18, 41, 0, 0, time.UTC), Open: 7105, High: 7120, Low: 7100, Close: 7115, Vol: 850},
		{Datetime: time.Date(2026, 6, 15, 18, 42, 0, 0, time.UTC), Open: 7115, High: 7125, Low: 7110, Close: 7120, Vol: 800},
		{Datetime: time.Date(2026, 6, 15, 18, 43, 0, 0, time.UTC), Open: 7120, High: 7130, Low: 7115, Close: 7125, Vol: 750},
		{Datetime: time.Date(2026, 6, 15, 18, 44, 0, 0, time.UTC), Open: 7125, High: 7135, Low: 7120, Close: 7130, Vol: 700}, // 5th from end
		{Datetime: time.Date(2026, 6, 15, 18, 45, 0, 0, time.UTC), Open: 7130, High: 7140, Low: 7125, Close: 7135, Vol: 650},
	}

	// Expected price candles for SBER (not enough prices)
	sberPrices := []store.PriceCandle{
		{Datetime: time.Date(2026, 6, 15, 10, 1, 0, 0, time.UTC), Open: 300, High: 305, Low: 295, Close: 302, Vol: 500},
		{Datetime: time.Date(2026, 6, 15, 10, 2, 0, 0, time.UTC), Open: 302, High: 308, Low: 300, Close: 305, Vol: 600},
		{Datetime: time.Date(2026, 6, 15, 10, 3, 0, 0, time.UTC), Open: 305, High: 310, Low: 303, Close: 308, Vol: 550},
	}

	lkohTicker := "LKOH"
	sberTicker := "SBER"
	timeframe1m := store.Timeframe1m
	dayStart := time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC)
	dayEnd := time.Date(2026, 6, 15, 18, 45, 0, 0, time.UTC)

	// Setup expectations
	mockDividendStore.EXPECT().GetBy(gomock.Any(), store.DividendFilter{
		FromDate: &from,
		ToDate:   &to,
	}).Return(dividends, nil)

	// LKOH prices
	mockPriceStore.EXPECT().FindBy(gomock.Any(), store.PriceCandleFilter{
		Ticker:       &lkohTicker,
		Timeframe:    &timeframe1m,
		FromDatetime: &dayStart,
		ToDatetime:   &dayEnd,
		OrderBy:      "datetime ASC",
	}).Return(lkohPrices, nil)

	// SBER prices - not enough
	mockPriceStore.EXPECT().FindBy(gomock.Any(), store.PriceCandleFilter{
		Ticker:       &sberTicker,
		Timeframe:    &timeframe1m,
		FromDatetime: &dayStart,
		ToDatetime:   &dayEnd,
		OrderBy:      "datetime ASC",
	}).Return(sberPrices, nil)

	// Execute
	config := &TradingConfig{
		Size:           100,
		DealType:       deals.LongType,
		CommissionRate: func() *float64 { v := 0.00049; return &v }(),
	}

	result, err := ts.Execute(context.Background(), nil, from, to, config)
	require.NoError(t, err)

	// Verify
	assert.Len(t, result, 1, "should create 1 deal (LKOH), SBER should be skipped due to insufficient prices")
	assert.Equal(t, "LKOH", result[0].Ticker)
	assert.Equal(t, int64(100), result[0].Size)
	assert.Equal(t, deals.LongType, result[0].Type)
}

func TestDivFarmingTS_Execute_WithBlacklist(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDividendStore := mock_store.NewMockDividendStore(ctrl)
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	ts := NewDivFarmingTS(mockDividendStore, mockPriceStore)

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)

	cutOffDate := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	paymentDate := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)

	dividends := []*store.Dividend{
		{Ticker: "LKOH", Amount: 278.50, CutOffDate: cutOffDate, PaymentDate: &paymentDate},
		{Ticker: "SBER", Amount: 25.00, CutOffDate: cutOffDate, PaymentDate: &paymentDate},
		{Ticker: "GAZP", Amount: 10.00, CutOffDate: cutOffDate, PaymentDate: &paymentDate},
	}

	// Setup expectations - GetBy is called without tickers filter (blacklist filtering happens after)
	mockDividendStore.EXPECT().GetBy(gomock.Any(), store.DividendFilter{
		FromDate: &from,
		ToDate:   &to,
	}).Return(dividends, nil)

	// Only LKOH prices (not blacklisted)
	lkohTicker := "LKOH"
	timeframe1m := store.Timeframe1m
	dayStart := time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC)
	dayEnd := time.Date(2026, 6, 15, 18, 45, 0, 0, time.UTC)

	lkohPrices := []store.PriceCandle{
		{Datetime: time.Date(2026, 6, 15, 10, 1, 0, 0, time.UTC), Open: 7000, High: 7010, Low: 6990, Close: 7005, Vol: 1000},
		{Datetime: time.Date(2026, 6, 15, 10, 2, 0, 0, time.UTC), Open: 7005, High: 7020, Low: 7000, Close: 7015, Vol: 1500},
		{Datetime: time.Date(2026, 6, 15, 10, 3, 0, 0, time.UTC), Open: 7015, High: 7025, Low: 7010, Close: 7020, Vol: 1200},
		{Datetime: time.Date(2026, 6, 15, 10, 4, 0, 0, time.UTC), Open: 7020, High: 7030, Low: 7015, Close: 7025, Vol: 1100},
		{Datetime: time.Date(2026, 6, 15, 10, 5, 0, 0, time.UTC), Open: 7025, High: 7035, Low: 7020, Close: 7030, Vol: 1300},
		{Datetime: time.Date(2026, 6, 15, 18, 40, 0, 0, time.UTC), Open: 7100, High: 7110, Low: 7095, Close: 7105, Vol: 900},
		{Datetime: time.Date(2026, 6, 15, 18, 41, 0, 0, time.UTC), Open: 7105, High: 7120, Low: 7100, Close: 7115, Vol: 850},
		{Datetime: time.Date(2026, 6, 15, 18, 42, 0, 0, time.UTC), Open: 7115, High: 7125, Low: 7110, Close: 7120, Vol: 800},
		{Datetime: time.Date(2026, 6, 15, 18, 43, 0, 0, time.UTC), Open: 7120, High: 7130, Low: 7115, Close: 7125, Vol: 750},
		{Datetime: time.Date(2026, 6, 15, 18, 44, 0, 0, time.UTC), Open: 7125, High: 7135, Low: 7120, Close: 7130, Vol: 700},
		{Datetime: time.Date(2026, 6, 15, 18, 45, 0, 0, time.UTC), Open: 7130, High: 7140, Low: 7125, Close: 7135, Vol: 650},
	}

	mockPriceStore.EXPECT().FindBy(gomock.Any(), store.PriceCandleFilter{
		Ticker:       &lkohTicker,
		Timeframe:    &timeframe1m,
		FromDatetime: &dayStart,
		ToDatetime:   &dayEnd,
		OrderBy:      "datetime ASC",
	}).Return(lkohPrices, nil)

	// Execute with blacklist
	config := &TradingConfig{
		Size:     100,
		DealType: deals.LongType,
		Blacklist: []string{"SBER", "GAZP"},
	}

	result, err := ts.Execute(context.Background(), nil, from, to, config)
	require.NoError(t, err)

	// Verify - only LKOH should be processed (blacklisted tickers excluded)
	assert.Len(t, result, 1)
	assert.Equal(t, "LKOH", result[0].Ticker)
}

func TestDivFarmingTS_Execute_NilConfig(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDividendStore := mock_store.NewMockDividendStore(ctrl)
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	ts := NewDivFarmingTS(mockDividendStore, mockPriceStore)

	_, err := ts.Execute(context.Background(), nil, time.Now(), time.Now(), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "trading config is nil")
}

func TestDivFarmingTS_Name(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockDividendStore := mock_store.NewMockDividendStore(ctrl)
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	ts := NewDivFarmingTS(mockDividendStore, mockPriceStore)

	assert.Equal(t, DivFarmingSystemName, ts.Name())
}