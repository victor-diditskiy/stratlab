package trading_system

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// mockPriceCandleStore implements store.PriceCandleStoreInterface for testing
type mockPriceCandleStore struct {
	candles []store.PriceCandle
}

func newMockPriceCandleStore(candles []store.PriceCandle) *mockPriceCandleStore {
	return &mockPriceCandleStore{candles: candles}
}

func (m *mockPriceCandleStore) AddOne(ctx context.Context, candle *store.PriceCandle) error {
	m.candles = append(m.candles, *candle)
	return nil
}

func (m *mockPriceCandleStore) AddBatch(ctx context.Context, candles []store.PriceCandle) error {
	m.candles = append(m.candles, candles...)
	return nil
}

func (m *mockPriceCandleStore) AddBatchIgnoreDuplicates(ctx context.Context, candles []store.PriceCandle) error {
	m.candles = append(m.candles, candles...)
	return nil
}

func (m *mockPriceCandleStore) GetPriceMaxDate(ctx context.Context) (*time.Time, error) {
	return nil, nil
}

func (m *mockPriceCandleStore) FindBy(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
	var result []store.PriceCandle

	for _, c := range m.candles {
		// Apply ticker filter
		if filter.Ticker != nil && c.Ticker != *filter.Ticker {
			continue
		}

		// Apply FromDate filter
		if filter.FromDate != nil && c.Datetime.Before(*filter.FromDate) {
			continue
		}

		// Apply ToDate filter
		if filter.ToDate != nil && c.Datetime.After(*filter.ToDate) {
			continue
		}

		result = append(result, c)
	}

	// Apply limit
	if filter.Limit > 0 && len(result) > filter.Limit {
		result = result[:filter.Limit]
	}

	// Apply ordering (simple ASC/DESC for datetime)
	if filter.OrderBy == "datetime DESC" {
		// Reverse the slice
		for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
			result[i], result[j] = result[j], result[i]
		}
	}

	return result, nil
}

func (m *mockPriceCandleStore) CountBy(ctx context.Context, filter store.PriceCandleFilter) (int64, error) {
	candles, _ := m.FindBy(ctx, filter)
	return int64(len(candles)), nil
}

func (m *mockPriceCandleStore) GetByID(ctx context.Context, id int64) (*store.PriceCandle, error) {
	for _, c := range m.candles {
		if int64(c.ID) == id {
			return &c, nil
		}
	}
	return nil, nil
}

func (m *mockPriceCandleStore) DeleteByFilter(ctx context.Context, filter store.PriceCandleFilter) (int64, error) {
	return 0, nil
}

func (m *mockPriceCandleStore) GetUniqueDatesFromPriceCandles(ctx context.Context, timeFrame store.Timeframe) ([]time.Time, error) {
	return nil, nil
}

func (m *mockPriceCandleStore) GetUniqueDatesFromPriceCandlesByTicker(ctx context.Context, ticker string, timeFrame store.Timeframe) ([]time.Time, error) {
	return nil, nil
}

// TestSimpleTS_Name tests the Name method
func TestSimpleTS_Name(t *testing.T) {
	sts := NewSimpleTS(nil)
	assert.Equal(t, SimpleTradingSystemName, sts.Name())
}

// TestSimpleTS_Execute_NoConfig tests error when config is nil
func TestSimpleTS_Execute_NoConfig(t *testing.T) {
	sts := NewSimpleTS(nil)
	_, err := sts.Execute(context.Background(), []string{"AAPL"}, time.Now(), time.Now(), nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "trading config is nil")
}

// TestSimpleTS_Execute_NoTickers tests error when no tickers provided
func TestSimpleTS_Execute_NoTickers(t *testing.T) {
	sts := NewSimpleTS(nil)
	config := DefaultTradingConfig()
	_, err := sts.Execute(context.Background(), []string{}, time.Now(), time.Now(), config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no tickers")
}

// TestSimpleTS_Execute_Success tests successful execution with mock store
func TestSimpleTS_Execute_Success(t *testing.T) {
	// Create mock price data
	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Date: "2024-01-01", Open: 100, High: 105, Low: 99, Close: 103, Vol: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Date: "2024-01-02", Open: 103, High: 110, Low: 102, Close: 108, Vol: 1100000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Open: 108, High: 115, Low: 107, Close: 112, Vol: 1200000},
		{Ticker: "GOOGL", Datetime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Date: "2024-01-01", Open: 200, High: 205, Low: 198, Close: 203, Vol: 800000},
		{Ticker: "GOOGL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Open: 203, High: 210, Low: 201, Close: 208, Vol: 900000},
	}

	mockStore := newMockPriceCandleStore(candles)
	sts := NewSimpleTS(mockStore)

	config := &TradingConfig{
		Size:           100,
		DealType:       deals.LongType,
		CommissionRate: func() *float64 { r := 0.001; return &r }(),
		Tickers:        []string{"AAPL"},
		RebalanceDays:  60,
	}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	resultDeals, err := sts.Execute(context.Background(), nil, from, to, config)

	require.NoError(t, err)
	require.Len(t, resultDeals, 1)

	deal := resultDeals[0]
	assert.Equal(t, "AAPL", deal.Ticker)
	assert.Equal(t, int64(100), deal.Size)
	assert.Equal(t, deals.LongType, deal.Type)
}

// TestSimpleTS_Execute_UsesConfigTickers tests that tickers from config are used
func TestSimpleTS_Execute_UsesConfigTickers(t *testing.T) {
	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Date: "2024-01-01", Open: 100, High: 105, Low: 99, Close: 103, Vol: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Open: 108, High: 115, Low: 107, Close: 112, Vol: 1200000},
		{Ticker: "MSFT", Datetime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Date: "2024-01-01", Open: 300, High: 305, Low: 298, Close: 303, Vol: 700000},
		{Ticker: "MSFT", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Open: 303, High: 310, Low: 301, Close: 308, Vol: 800000},
	}

	mockStore := newMockPriceCandleStore(candles)
	sts := NewSimpleTS(mockStore)

	config := &TradingConfig{
		Size:    50,
		DealType: deals.ShortType,
		Tickers:  []string{"AAPL", "MSFT"},
		RebalanceDays: 60,
	}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	resultDeals, err := sts.Execute(context.Background(), []string{"AAPL", "MSFT", "GOOGL"}, from, to, config)

	require.NoError(t, err)
	require.Len(t, resultDeals, 2)

	// Verify both tickers are present
	tickerMap := make(map[string]bool)
	for _, d := range resultDeals {
		tickerMap[d.Ticker] = true
	}
	assert.True(t, tickerMap["AAPL"])
	assert.True(t, tickerMap["MSFT"])
	// GOOGL should NOT be included because it's not in config.Tickers
	assert.False(t, tickerMap["GOOGL"])
}

// TestSimpleTS_Execute_NoPriceData tests handling when no price data available
func TestSimpleTS_Execute_NoPriceData(t *testing.T) {
	candles := []store.PriceCandle{} // Empty store

	mockStore := newMockPriceCandleStore(candles)
	sts := NewSimpleTS(mockStore)

	config := &TradingConfig{
		Size:    100,
		DealType: deals.LongType,
		Tickers:  []string{"AAPL"},
		RebalanceDays: 60,
	}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	resultDeals, err := sts.Execute(context.Background(), nil, from, to, config)

	// Should not error, but deal should be nil (warning printed)
	require.NoError(t, err)
	assert.Len(t, resultDeals, 0) // No deals created due to missing price data
}

// TestSimpleTS_DefaultConfig tests that default config works
func TestSimpleTS_DefaultConfig(t *testing.T) {
	config := DefaultTradingConfig()

	assert.NotNil(t, config.CommissionRate)
	assert.Equal(t, int64(100), config.Size)
	assert.Equal(t, deals.LongType, config.DealType)
	assert.Equal(t, 60, config.RebalanceDays)
}