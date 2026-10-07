package trading_system

import (
	"context"
	"os"
	"path/filepath"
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

// createTestConfigFile creates a temporary config file for testing
func createTestConfigFile(t *testing.T, content string) string {
	tmpFile, err := os.CreateTemp("", "simple_test_*.yaml")
	require.NoError(t, err)
	defer tmpFile.Close()

	_, err = tmpFile.WriteString(content)
	require.NoError(t, err)

	return tmpFile.Name()
}

// TestSimpleTS_Name tests the Name method
func TestSimpleTS_Name(t *testing.T) {
	configPath := createTestConfigFile(t, `
size: 100
deal_type: "long"
rebalance_days: 60
tickers:
  - "AAPL"
`)
	defer os.Remove(configPath)

	sts, err := NewSimpleTS(configPath, nil, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, SimpleTradingSystemName, sts.Name())
}

// TestSimpleTS_GetConfig tests the GetConfig method
func TestSimpleTS_GetConfig(t *testing.T) {
	configPath := createTestConfigFile(t, `
size: 200
deal_type: "long"
rebalance_days: 30
tickers:
  - "AAPL"
`)
	defer os.Remove(configPath)

	sts, err := NewSimpleTS(configPath, nil, nil, nil)
	require.NoError(t, err)

	config := sts.GetConfig()
	assert.NotNil(t, config)
	simpleConfig, ok := config.(*SimpleConfig)
	require.True(t, ok, "config should be *SimpleConfig")
	assert.Equal(t, int64(200), simpleConfig.Size)
	assert.Equal(t, 30, simpleConfig.RebalanceDays)
}

// TestSimpleTS_Execute_NoTickers tests behavior when no tickers provided
func TestSimpleTS_Execute_NoTickers(t *testing.T) {
	configPath := createTestConfigFile(t, `
risk_free_rate: 0
date_from: "2024-01-01T00:00:00Z"
date_to: "2024-01-16T00:00:00Z"
start_capital: 100000
size: 100
deal_type: "long"
rebalance_days: 60
tickers:
  - "AAPL"
`)
	defer os.Remove(configPath)

	mockStore := newMockPriceCandleStore([]store.PriceCandle{})
	sts, err := NewSimpleTS(configPath, mockStore, nil, nil)
	require.NoError(t, err)

	// Execute with empty tickers - should return empty deals (not error)
	resultDeals, err := sts.Execute(context.Background())
	require.NoError(t, err)
	assert.Len(t, resultDeals, 0) // No deals created
}

// TestSimpleTS_Execute_Success tests successful execution with mock store
func TestSimpleTS_Execute_Success(t *testing.T) {
	configPath := createTestConfigFile(t, `
risk_free_rate: 0
date_from: "2024-01-01T00:00:00Z"
date_to: "2024-01-16T00:00:00Z"
start_capital: 100000
size: 100
deal_type: "long"
rebalance_days: 60
tickers:
  - "AAPL"
`)
	defer os.Remove(configPath)

	// Create mock price data
	candles := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Date: "2024-01-01", Open: 100, High: 105, Low: 99, Close: 103, Vol: 1000000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Date: "2024-01-02", Open: 103, High: 110, Low: 102, Close: 108, Vol: 1100000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Open: 108, High: 115, Low: 107, Close: 112, Vol: 1200000},
		{Ticker: "GOOGL", Datetime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Date: "2024-01-01", Open: 200, High: 205, Low: 198, Close: 203, Vol: 800000},
		{Ticker: "GOOGL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Open: 203, High: 210, Low: 201, Close: 208, Vol: 900000},
	}

	mockStore := newMockPriceCandleStore(candles)
	sts, err := NewSimpleTS(configPath, mockStore, nil, nil)
	require.NoError(t, err)

	resultDeals, err := sts.Execute(context.Background())

	require.NoError(t, err)
	require.Len(t, resultDeals, 1)

	deal := resultDeals[0]
	assert.Equal(t, "AAPL", deal.Ticker)
	assert.Equal(t, deals.LongType, deal.Type)
}

// TestSimpleTS_Execute_NoPriceData tests handling when no price data available
func TestSimpleTS_Execute_NoPriceData(t *testing.T) {
	configPath := createTestConfigFile(t, `
risk_free_rate: 0
date_from: "2024-01-01T00:00:00Z"
date_to: "2024-01-16T00:00:00Z"
start_capital: 100000
size: 100
deal_type: "long"
rebalance_days: 60
tickers:
  - "AAPL"
`)
	defer os.Remove(configPath)

	candles := []store.PriceCandle{} // Empty store

	mockStore := newMockPriceCandleStore(candles)
	sts, err := NewSimpleTS(configPath, mockStore, nil, nil)
	require.NoError(t, err)

	resultDeals, err := sts.Execute(context.Background())

	// Should not error, but deal should be nil (warning printed)
	require.NoError(t, err)
	assert.Len(t, resultDeals, 0) // No deals created due to missing price data
}

// TestSimpleTS_LoadConfig_Error tests error when config file not found
func TestSimpleTS_LoadConfig_Error(t *testing.T) {
	_, err := NewSimpleTS("nonexistent.yaml", nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read config file")
}

// TestSimpleTS_ValidateConfig_Error tests error when config is invalid
func TestSimpleTS_ValidateConfig_Error(t *testing.T) {
	configPath := createTestConfigFile(t, `
size: 0
deal_type: "long"
rebalance_days: 60
tickers:
  - "AAPL"
`)

	_, err := NewSimpleTS(configPath, nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "position size must be greater than 0")
	os.Remove(configPath)
}

// TestSimpleTS_ConfigPath tests that config path is resolved correctly
func TestSimpleTS_ConfigPath(t *testing.T) {
	// Get absolute path to test config
	absPath, err := filepath.Abs("config/trading_systems/simple.yaml")
	require.NoError(t, err)

	// Verify file exists
	_, err = os.Stat(absPath)
	if os.IsNotExist(err) {
		t.Skipf("Config file not found at %s", absPath)
	}

	sts, err := NewSimpleTS(absPath, nil, nil, nil)
	require.NoError(t, err)
	assert.NotNil(t, sts.GetConfig())
}
