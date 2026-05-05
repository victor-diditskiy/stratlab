package trading_system

import (
	"context"
	"database/sql"
	"github.com/samber/lo"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// setupTestDB создаёт подключение к тестовой БД
func setupTestDB(t *testing.T) (*sql.DB, func()) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	if err := db.Ping(); err != nil {
		t.Skipf("database not available: %v", err)
	}

	cleanup := func() {
		db.Close()
	}

	return db, cleanup
}

// TestIntegration_TradingSystem_EndToEnd тестирует полный цикл торговой системы
func TestIntegration_TradingSystem_EndToEnd(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()

	// Подготовка данных: momentum, prices, trading dates
	momentumStore := store.NewMomentumStore(db)
	priceStore := store.NewPriceCandleStore(db)
	tradingDateStore := store.NewTradingDateStore(db)

	// Сохраняем торговые даты
	tradingDates := []time.Time{
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 2, 2, 0, 0, 0, 0, time.UTC),
	}
	err := tradingDateStore.AddTradingDates(ctx, tradingDates)
	require.NoError(t, err)

	// Сохраняем momentum данные
	momentumData := []store.Momentum{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Ratio: store.MomentumRatio10_100, Value: 0.18},
		{Ticker: "MSFT", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Ratio: store.MomentumRatio10_100, Value: 0.14},
		{Ticker: "GOOGL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Ratio: store.MomentumRatio10_100, Value: 0.10},
		{Ticker: "AAPL", Datetime: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC), Date: "2024-02-01", Ratio: store.MomentumRatio10_100, Value: 0.20},
		{Ticker: "MSFT", Datetime: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC), Date: "2024-02-01", Ratio: store.MomentumRatio10_100, Value: 0.15},
		{Ticker: "GOOGL", Datetime: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC), Date: "2024-02-01", Ratio: store.MomentumRatio10_100, Value: 0.12},
	}
	err = momentumStore.SaveMomentumBatch(ctx, momentumData)
	require.NoError(t, err)

	// Сохраняем цены
	priceData := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100.0, High: 105.0, Low: 99.0, Close: 104.0, Vol: 1000000},
		{Ticker: "MSFT", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 200.0, High: 205.0, Low: 198.0, Close: 203.0, Vol: 800000},
		{Ticker: "GOOGL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 80.0, High: 85.0, Low: 79.0, Close: 84.0, Vol: 500000},
		{Ticker: "AAPL", Datetime: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC), Open: 104.0, High: 110.0, Low: 103.0, Close: 108.0, Vol: 1100000},
		{Ticker: "MSFT", Datetime: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC), Open: 203.0, High: 210.0, Low: 202.0, Close: 208.0, Vol: 900000},
		{Ticker: "GOOGL", Datetime: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC), Open: 84.0, High: 88.0, Low: 83.0, Close: 87.0, Vol: 600000},
	}
	err = priceStore.AddBatch(ctx, priceData)
	require.NoError(t, err)

	// Создаём MomentumTS и выполняем
	momentumTS := NewMomentumTS(momentumStore, priceStore, tradingDateStore)

	config := &TradingConfig{
		CommissionRate:   func() *float64 { v := 0.001; return &v }(),
		Size:             100,
		DealType:         deals.LongType,
		MomentumRatio:    Ratio10_100,
		MinMomentumValue: lo.ToPtr(0.05),
		TopN:             2,
		RebalanceDays:    60,
	}

	// Выполняем TS
	tickers := []string{"AAPL", "MSFT", "GOOGL"}
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)

	resultDeals, err := momentumTS.Execute(ctx, tickers, from, to, config)
	require.NoError(t, err)

	// Проверяем, что сделки созданы (AC-HAPPY.4)
	assert.NotEmpty(t, resultDeals, "expected deals to be created")
	t.Logf("Created %d deals", len(resultDeals))

	// Проверяем структуру сделки
	for _, deal := range resultDeals {
		assert.NotEmpty(t, deal.Ticker)
		assert.NotEmpty(t, deal.InDate)
		assert.NotEmpty(t, deal.InPrice)
		assert.Greater(t, deal.Size, int64(0))
	}
}

// TestIntegration_SimpleTS_EndToEnd тестирует SimpleTS
func TestIntegration_SimpleTS_EndToEnd(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	ctx := context.Background()

	priceStore := store.NewPriceCandleStore(db)

	// Сохраняем цены
	priceData := []store.PriceCandle{
		{Ticker: "AAPL", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 100.0, High: 105.0, Low: 99.0, Close: 104.0, Vol: 1000000},
		{Ticker: "MSFT", Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Open: 200.0, High: 205.0, Low: 198.0, Close: 203.0, Vol: 800000},
	}
	err := priceStore.AddBatch(ctx, priceData)
	require.NoError(t, err)

	// Создаём SimpleTS
	simpleTS := NewSimpleTS(priceStore)

	config := &TradingConfig{
		CommissionRate: func() *float64 { v := 0.001; return &v }(),
		Size:           100,
		DealType:       deals.LongType,
		Tickers:        []string{"AAPL", "MSFT"},
		RebalanceDays:  60,
	}

	tickers := []string{"AAPL", "MSFT"}
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)

	resultDeals, err := simpleTS.Execute(ctx, tickers, from, to, config)
	require.NoError(t, err)

	assert.NotEmpty(t, resultDeals, "expected deals to be created")
	t.Logf("SimpleTS created %d deals", len(resultDeals))
}
