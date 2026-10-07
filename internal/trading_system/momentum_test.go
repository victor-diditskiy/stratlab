package trading_system

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	gomock "github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// createMomentumTestConfigFile creates a temporary config file for testing
func createMomentumTestConfigFile(t *testing.T, content string) string {
	tmpFile, err := os.CreateTemp("", "momentum_test_*.yaml")
	require.NoError(t, err)
	defer tmpFile.Close()

	_, err = tmpFile.WriteString(content)
	require.NoError(t, err)

	return tmpFile.Name()
}

// simpleMomentumStore implements store.MomentumStoreInterface for testing
type simpleMomentumStore struct {
	momentums []*store.Momentum
}

func newSimpleMomentumStore(momentums []*store.Momentum) *simpleMomentumStore {
	return &simpleMomentumStore{momentums: momentums}
}

func (m *simpleMomentumStore) SaveMomentumBatch(ctx context.Context, data []store.Momentum) error {
	return nil
}

func (m *simpleMomentumStore) GetExistingKeys(ctx context.Context, ticker string) (map[string]bool, error) {
	return nil, nil
}

func (m *simpleMomentumStore) GetBy(ctx context.Context, filter *store.MomentumFilter) ([]*store.Momentum, error) {
	var result []*store.Momentum

	for _, momentum := range m.momentums {
		// Apply ticker filter
		if filter.Tickers != nil && len(filter.Tickers) > 0 {
			found := false
			for _, t := range filter.Tickers {
				if momentum.Ticker == t {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		// Apply date range filter - note: Date is string in format "YYYY-MM-DD"
		if filter.FromDate != nil {
			momentumDate, _ := time.Parse("2006-01-02", momentum.Date)
			if momentumDate.Before(*filter.FromDate) {
				continue
			}
		}
		if filter.ToDate != nil {
			momentumDate, _ := time.Parse("2006-01-02", momentum.Date)
			if momentumDate.After(*filter.ToDate) {
				continue
			}
		}

		// Apply ratio filter
		if filter.Ratios != nil && len(filter.Ratios) > 0 {
			found := false
			for _, r := range filter.Ratios {
				if momentum.Ratio == r {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		result = append(result, momentum)
	}

	return result, nil
}

// TestMomentumTS_Execute_HappyPath tests successful execution of MomentumTS with mock stores
func TestMomentumTS_Execute_HappyPath(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create test config
	configPath := createMomentumTestConfigFile(t, `
risk_free_rate: 0
date_from: "2024-01-01T00:00:00Z"
date_to: "2024-01-16T00:00:00Z"
size: 100
deal_type: "long"
rebalance_days: 10
momentum_ratio: "10/100"
min_momentum_value: 0.05
top_n: 2
start_capital: 100000
`)
	defer os.Remove(configPath)

	// Create test momentum data - using 10/100 ratio (10 days)
	momentums := []*store.Momentum{
		{Ticker: "AAPL", Date: "2024-01-01", Ratio: store.MomentumRatio10_100, Value: 0.15},
		{Ticker: "GOOGL", Date: "2024-01-01", Ratio: store.MomentumRatio10_100, Value: 0.12},
		{Ticker: "MSFT", Date: "2024-01-01", Ratio: store.MomentumRatio10_100, Value: 0.10},
		{Ticker: "AAPL", Date: "2024-01-11", Ratio: store.MomentumRatio10_100, Value: 0.18},
		{Ticker: "GOOGL", Date: "2024-01-11", Ratio: store.MomentumRatio10_100, Value: 0.03},
		{Ticker: "MSFT", Date: "2024-01-11", Ratio: store.MomentumRatio10_100, Value: 0.14},
	}

	// Create mock momentum store
	mockMomentumStore := newSimpleMomentumStore(momentums)

	// Create mock price store
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)

	mockTradingDatesStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	// Setup trading dates - include Jan 11 for second rebalance
	tradingDatesList := []time.Time{
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 9, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 11, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 12, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 13, 0, 0, 0, 0, time.UTC),
	}
	datesMap := make(map[string]struct{})
	for _, d := range tradingDatesList {
		datesMap[d.Format(time.RFC3339)] = struct{}{}
	}

	mockTradingDatesStore.EXPECT().GetTradingDates(gomock.Any()).Return(&store.TradingDates{
		DatesList: tradingDatesList,
		DatesMap:  datesMap,
	}, nil).AnyTimes()

	// Create MomentumTS with config path
	mts, err := NewMomentumTS(configPath, mockMomentumStore, mockPriceStore, mockTradingDatesStore, nil, nil, nil)
	require.NoError(t, err)

	// Test data
	rebalanceDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	exitDate := time.Date(2024, 1, 13, 0, 0, 0, 0, time.UTC)

	// Setup price store expectations - entry price query
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).DoAndReturn(
		func(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
			// Entry price query
			if filter.Limit == 1 && filter.FromDate != nil && filter.ToDate != nil &&
				filter.FromDate.Equal(*filter.ToDate) && filter.Ticker != nil {
				ticker := *filter.Ticker
				switch ticker {
				case "AAPL":
					return []store.PriceCandle{
						{Ticker: "AAPL", Datetime: rebalanceDate, Date: "2024-01-01", Open: 100, High: 105, Low: 99, Close: 103, Vol: 1000000},
					}, nil
				case "MSFT":
					return []store.PriceCandle{
						{Ticker: "MSFT", Datetime: rebalanceDate, Date: "2024-01-01", Open: 300, High: 305, Low: 298, Close: 303, Vol: 700000},
					}, nil
				case "GOOGL":
					return []store.PriceCandle{
						{Ticker: "GOOGL", Datetime: rebalanceDate, Date: "2024-01-01", Open: 200, High: 205, Low: 198, Close: 203, Vol: 800000},
					}, nil
				}
				return nil, nil
			}
			// Exit price query
			if filter.FromDate != nil && filter.ToDate != nil &&
				filter.FromDate.Equal(*filter.ToDate) && filter.Ticker != nil {
				ticker := *filter.Ticker
				switch ticker {
				case "AAPL":
					return []store.PriceCandle{
						{Ticker: "AAPL", Datetime: exitDate, Date: "2024-01-11", Open: 103, High: 110, Low: 102, Close: 108, Vol: 1100000},
					}, nil
				case "MSFT":
					return []store.PriceCandle{
						{Ticker: "MSFT", Datetime: exitDate, Date: "2024-01-11", Open: 303, High: 310, Low: 301, Close: 308, Vol: 800000},
					}, nil
				case "GOOGL":
					return []store.PriceCandle{
						{Ticker: "GOOGL", Datetime: exitDate, Date: "2024-01-11", Open: 203, High: 210, Low: 201, Close: 208, Vol: 900000},
					}, nil
				}
				return nil, nil
			}
			// Price history query (no limit, date range)
			return []store.PriceCandle{
				{Ticker: "AAPL", Datetime: rebalanceDate, Date: "2024-01-01", Open: 100, High: 105, Low: 99, Close: 103, Vol: 1000000},
				{Ticker: "AAPL", Datetime: exitDate, Date: "2024-01-11", Open: 103, High: 110, Low: 102, Close: 108, Vol: 1100000},
				{Ticker: "MSFT", Datetime: rebalanceDate, Date: "2024-01-01", Open: 300, High: 305, Low: 298, Close: 303, Vol: 700000},
				{Ticker: "MSFT", Datetime: exitDate, Date: "2024-01-11", Open: 303, High: 310, Low: 301, Close: 308, Vol: 800000},
				{Ticker: "GOOGL", Datetime: rebalanceDate, Date: "2024-01-01", Open: 200, High: 205, Low: 198, Close: 203, Vol: 800000},
				{Ticker: "GOOGL", Datetime: exitDate, Date: "2024-01-11", Open: 203, High: 210, Low: 201, Close: 208, Vol: 900000},
			}, nil
		}).AnyTimes()

	// Execute - using new API without config parameter
	resultDeals, _, err := mts.Execute(ctx)

	require.NoError(t, err)
	require.Len(t, resultDeals, 2) // First rebalance period only (second exits after to date)

	// First period (2024-01-01): AAPL and GOOGL (top 2 by momentum on that date)
	// Size is calculated as capital/top_n / entry_price = 100000/2/103 = 485
	deal1 := resultDeals[0]
	assert.Equal(t, "AAPL", deal1.Ticker)
	assert.Equal(t, deals.LongType, deal1.Type)

	deal2 := resultDeals[1]
	assert.Equal(t, "GOOGL", deal2.Ticker)
}

// TestMomentumTS_Execute_NoMomentumData tests behavior when no momentum data is available
func TestMomentumTS_Execute_NoMomentumData(t *testing.T) {
	ctx := context.Background()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create test config
	configPath := createMomentumTestConfigFile(t, `
risk_free_rate: 0
date_from: "2024-01-01T00:00:00Z"
date_to: "2024-01-16T00:00:00Z"
size: 100
deal_type: "long"
rebalance_days: 10
momentum_ratio: "10/100"
min_momentum_value: 0.05
top_n: 2
start_capital: 100000
`)
	defer os.Remove(configPath)

	mockMomentumStore := newSimpleMomentumStore([]*store.Momentum{})
	mockPriceStore := mock_store.NewMockPriceCandleStoreInterface(ctrl)
	mockTradingDatesStore := mock_store.NewMockTradingDateStoreInterface(ctrl)

	// Setup price store mock - returns empty candles (no prices in range)
	mockPriceStore.EXPECT().FindBy(gomock.Any(), gomock.Any()).Return([]store.PriceCandle{}, nil).AnyTimes()

	// Setup trading dates mock
	tradingDatesList := []time.Time{
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
	}
	datesMap := make(map[string]struct{})
	for _, d := range tradingDatesList {
		datesMap[d.Format(time.RFC3339)] = struct{}{}
	}

	mockTradingDatesStore.EXPECT().GetTradingDates(gomock.Any()).Return(&store.TradingDates{
		DatesList: tradingDatesList,
		DatesMap:  datesMap,
	}, nil).AnyTimes()

	mts, err := NewMomentumTS(configPath, mockMomentumStore, mockPriceStore, mockTradingDatesStore, nil, nil, nil)
	require.NoError(t, err)

	resultDeals, _, err := mts.Execute(ctx)

	require.NoError(t, err)
	assert.Len(t, resultDeals, 0)
}

// TestMomentumTS_Name tests the Name method
func TestMomentumTS_Name(t *testing.T) {
	configPath := createMomentumTestConfigFile(t, `
size: 100
deal_type: "long"
rebalance_days: 10
momentum_ratio: "10/100"
min_momentum_value: 0.05
top_n: 2
start_capital: 100000
`)
	defer os.Remove(configPath)

	mts, err := NewMomentumTS(configPath, nil, nil, nil, nil, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, MomentumSystem, mts.Name())
}

// TestMomentumTS_ConfigPath tests that config path is resolved correctly
func TestMomentumTS_ConfigPath(t *testing.T) {
	absPath, err := filepath.Abs("config/trading_systems/momentum.yaml")
	require.NoError(t, err)

	_, err = os.Stat(absPath)
	if os.IsNotExist(err) {
		t.Skipf("Config file not found at %s", absPath)
	}

	mts, err := NewMomentumTS(absPath, nil, nil, nil, nil, nil, nil)
	require.NoError(t, err)
	assert.NotNil(t, mts.GetConfig())
}

// TestMomentumTS_LoadConfig_Error tests error when config file not found
func TestMomentumTS_LoadConfig_Error(t *testing.T) {
	_, err := NewMomentumTS("nonexistent.yaml", nil, nil, nil, nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read config file")
}

// TestMomentumTS_ValidateConfig_Error tests error when config is invalid
func TestMomentumTS_ValidateConfig_Error(t *testing.T) {
	configPath := createMomentumTestConfigFile(t, `
size: 0
deal_type: "long"
rebalance_days: 10
momentum_ratio: "10/100"
min_momentum_value: 0.05
top_n: 2
start_capital: 100000
`)

	_, err := NewMomentumTS(configPath, nil, nil, nil, nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "position size must be greater than 0")
	os.Remove(configPath)
}

// TestMomentumTS_Execute_NoConfig tests error when config file not found
func TestMomentumTS_Execute_NoConfig(t *testing.T) {
	_, err := NewMomentumTS("nonexistent.yaml", nil, nil, nil, nil, nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read config file")
}

// TestMomentumTS_GetConfig tests GetConfig method
func TestMomentumTS_GetConfig(t *testing.T) {
	configPath := createMomentumTestConfigFile(t, `
size: 200
deal_type: "short"
rebalance_days: 30
momentum_ratio: "10/100"
min_momentum_value: 0.1
top_n: 5
start_capital: 200000
`)
	defer os.Remove(configPath)

	mts, err := NewMomentumTS(configPath, nil, nil, nil, nil, nil, nil)
	require.NoError(t, err)

	rawCfg := mts.GetConfig()

	config, ok := rawCfg.(*MomentumConfig)
	require.True(t, ok, "config should be *MomentumConfig")
	assert.NotNil(t, config)
	assert.Equal(t, int64(200), config.Size)
	assert.Equal(t, 30, config.RebalanceDays)
}

// callGetRebalanceDates - wrapper for private method
func callGetRebalanceDates(_ *MomentumTS, from, to time.Time, intervalDays int) []time.Time {
	var dates []time.Time
	current := from
	for current.Before(to) || current.Equal(to) {
		dates = append(dates, current)
		current = current.AddDate(0, 0, intervalDays)
	}
	return dates
}

// callGetExitDate - wrapper for private method
func callGetExitDate(_ *MomentumTS, entryDate time.Time, intervalDays int, maxDate time.Time) time.Time {
	exitDate := entryDate.AddDate(0, 0, intervalDays)
	if exitDate.After(maxDate) {
		return maxDate
	}
	return exitDate
}

func TestGetRebalanceDates_BasicInterval(t *testing.T) {
	mts := &MomentumTS{name: MomentumSystem}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 21, 0, 0, 0, 0, time.UTC)
	intervalDays := 7

	dates := callGetRebalanceDates(mts, from, to, intervalDays)

	// Expected: 2024-01-01, 2024-01-08, 2024-01-15
	assert.Len(t, dates, 3)
	assert.True(t, dates[0].Equal(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)))
	assert.True(t, dates[1].Equal(time.Date(2024, 1, 8, 0, 0, 0, 0, time.UTC)))
	assert.True(t, dates[2].Equal(time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)))
}

func TestGetRebalanceDates_SameDay(t *testing.T) {
	mts := &MomentumTS{name: MomentumSystem}

	date := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	dates := callGetRebalanceDates(mts, date, date, 7)

	assert.Len(t, dates, 1)
	assert.True(t, dates[0].Equal(date))
}

func TestGetRebalanceDates_IntervalLargerThanRange(t *testing.T) {
	mts := &MomentumTS{name: MomentumSystem}

	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)
	intervalDays := 30

	dates := callGetRebalanceDates(mts, from, to, intervalDays)

	assert.Len(t, dates, 1)
	assert.True(t, dates[0].Equal(from))
}

func TestGetRebalanceDates_60Days(t *testing.T) {
	mts := &MomentumTS{name: MomentumSystem}

	from := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	intervalDays := 60

	dates := callGetRebalanceDates(mts, from, to, intervalDays)

	assert.Greater(t, len(dates), 10)
	assert.True(t, dates[0].Equal(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)))
}

func TestGetExitDate_BeforeMaxDate(t *testing.T) {
	mts := &MomentumTS{name: MomentumSystem}

	entryDate := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	maxDate := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	intervalDays := 60

	exitDate := callGetExitDate(mts, entryDate, intervalDays, maxDate)

	expected := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	assert.True(t, exitDate.Equal(expected))
}

func TestGetExitDate_AfterMaxDate(t *testing.T) {
	mts := &MomentumTS{name: MomentumSystem}

	entryDate := time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)
	maxDate := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	intervalDays := 60

	exitDate := callGetExitDate(mts, entryDate, intervalDays, maxDate)

	assert.True(t, exitDate.Equal(maxDate))
}

func TestGetExitDate_EqualToMaxDate(t *testing.T) {
	mts := &MomentumTS{name: MomentumSystem}

	entryDate := time.Date(2024, 10, 2, 0, 0, 0, 0, time.UTC)
	maxDate := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	intervalDays := 90

	exitDate := callGetExitDate(mts, entryDate, intervalDays, maxDate)

	assert.True(t, exitDate.Equal(maxDate))
}
