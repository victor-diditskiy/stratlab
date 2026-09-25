package store

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

// Test fixtures
var (
	testSMASecurities = []struct {
		id        int64
		tradeCode string
		isin      string
		fullName  string
	}{
		{id: 101, tradeCode: "SBER", isin: "RU0009029540", fullName: "Сбербанк"},
		{id: 102, tradeCode: "GAZP", isin: "RU0007661625", fullName: "Газпром"},
	}
)

func setupSMATestDB(t *testing.T) (*sql.DB, func()) {
	// Skip integration tests in short mode
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Get DSN from environment variable
	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	// Verify connection
	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	// Insert test securities
	for _, sec := range testSMASecurities {
		_, err := db.Exec(`
            INSERT INTO securities (id, trade_code, isin, emitent_full_name, list_section, npp, supertype, instrument_type, instrument_category, registry_number, nominal, currency, issue_amount)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
            ON CONFLICT (trade_code) DO NOTHING
        `, sec.id, sec.tradeCode, sec.isin, sec.fullName,
			"MAIN", 1, "common", "stock", "equity", "REG123", "1000", "RUB", 1000000)
		require.NoError(t, err, "Failed to insert test security")
	}

	// Cleanup function
	cleanup := func() {
		// Delete in correct order to respect foreign key constraints
		_, err := db.Exec("DELETE FROM sma")
		if err != nil {
			t.Logf("Warning: Failed to delete sma: %v", err)
		}

		_, err = db.Exec("DELETE FROM price_candles WHERE ticker IN ('SBER', 'GAZP')")
		if err != nil {
			t.Logf("Warning: Failed to delete price_candles: %v", err)
		}

		_, err = db.Exec("DELETE FROM securities WHERE trade_code IN ('SBER', 'GAZP')")
		if err != nil {
			t.Logf("Warning: Failed to delete securities: %v", err)
		}

		db.Close()
	}

	return db, cleanup
}

// TestSMAStore_SaveBatch tests saving SMA records in batch
func TestSMAStore_SaveBatch(t *testing.T) {
	db, cleanup := setupSMATestDB(t)
	defer cleanup()

	store := NewSMAStore(db)
	ctx := context.Background()

	// Prepare test SMA data
	smas := []Sma{
		{
			TickerID:  "SBER",
			Timeframe: Timeframe1d,
			Period:    Period(5),
			Value:     150.25,
			Date:      "2024-01-10",
			CreatedAt: time.Now(),
		},
		{
			TickerID:  "SBER",
			Timeframe: Timeframe1d,
			Period:    Period(10),
			Value:     149.80,
			Date:      "2024-01-10",
			CreatedAt: time.Now(),
		},
		{
			TickerID:  "GAZP",
			Timeframe: Timeframe1d,
			Period:    Period(5),
			Value:     155.50,
			Date:      "2024-01-10",
			CreatedAt: time.Now(),
		},
	}

	// Save batch
	err := store.SaveBatch(ctx, smas)
	require.NoError(t, err, "Failed to save SMA batch")
}

// TestSMAStore_SaveBatch_LargeBatch tests saving large batch (8000 records)
func TestSMAStore_SaveBatch_LargeBatch(t *testing.T) {
	db, cleanup := setupSMATestDB(t)
	defer cleanup()

	store := NewSMAStore(db)
	ctx := context.Background()

	// Create large batch (8000 to test batching with PostgreSQL limit)
	smas := make([]Sma, 8000)
	now := time.Now()
	for i := range smas {
		smas[i] = Sma{
			TickerID:  "SBER",
			Timeframe: Timeframe1d,
			Period:    Period(5),
			Value:     100.0 + float64(i),
			Date:      "2024-01-10",
			CreatedAt: now,
		}
	}

	// Save large batch - ON CONFLICT DO NOTHING allows duplicate inserts
	err := store.SaveBatch(ctx, smas)
	require.NoError(t, err, "Failed to save large SMA batch")
}

// TestSMAStore_GetPricesByTicker tests getting prices for a ticker
func TestSMAStore_GetPricesByTicker(t *testing.T) {
	db, cleanup := setupSMATestDB(t)
	defer cleanup()

	store := NewSMAStore(db)
	ctx := context.Background()

	// First insert price candles for SBER
	testTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	_, err := db.Exec(`
		INSERT INTO price_candles (timeframe, ticker, datetime, date, open, high, low, close, vol, liquidity)
		VALUES
			('1d', 'SBER', $1, $2, 150.0, 152.0, 149.0, 151.5, 1000000, 151500000),
			('1d', 'SBER', $3, $4, 151.5, 153.0, 151.0, 152.8, 1200000, 183360000),
			('1d', 'SBER', $5, $6, 152.8, 154.0, 152.5, 153.5, 1100000, 168850000)
		ON CONFLICT (ticker, timeframe, datetime) DO NOTHING
	`, testTime, testTime.Format("2006-01-02"),
		testTime.Add(24*time.Hour), testTime.Add(24*time.Hour).Format("2006-01-02"),
		testTime.Add(48*time.Hour), testTime.Add(48*time.Hour).Format("2006-01-02"))
	require.NoError(t, err, "Failed to insert price candles")

	// Get prices using filter
	prices, err := store.GetPricesByFilter(ctx, NewPriceFilter().WithTicker("SBER"))
	require.NoError(t, err)
	assert.Len(t, prices, 3)
	assert.Equal(t, "SBER", prices[0].Ticker)
	assert.Equal(t, Timeframe1d, prices[0].Timeframe)
}

// TestSMAStore_GetPricesByTicker_Empty tests getting prices when none exist
func TestSMAStore_GetPricesByTicker_Empty(t *testing.T) {
	db, cleanup := setupSMATestDB(t)
	defer cleanup()

	store := NewSMAStore(db)
	ctx := context.Background()

	// Get prices for non-existent ticker
	prices, err := store.GetPricesByFilter(ctx, NewPriceFilter().WithTicker("NONEXISTENT"))
	require.NoError(t, err)
	assert.Len(t, prices, 0)
}

// TestSMAStore_GetAllTickers tests getting all tickers
func TestSMAStore_GetAllTickers(t *testing.T) {
	db, cleanup := setupSMATestDB(t)
	defer cleanup()

	store := NewSMAStore(db)
	ctx := context.Background()

	// Get all tickers
	tickers, err := store.GetAllTickers(ctx)
	require.NoError(t, err)

	// Check our test securities are present
	foundSBER := false
	foundGAZP := false
	for _, t := range tickers {
		if t == "SBER" {
			foundSBER = true
		}
		if t == "GAZP" {
			foundGAZP = true
		}
	}
	assert.True(t, foundSBER, "SBER should be in tickers")
	assert.True(t, foundGAZP, "GAZP should be in tickers")
}

// TestSMAStore_GetTickersWithSMA тестирует получение тикеров с SMA
func TestSMAStore_GetTickersWithSMA(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	smaStore := NewSMAStore(db)

	smaData := []Sma{
		{
			TickerID: "AAPL", Timeframe: "1d", Period: 5, Value: 150.0, Date: "2024-01-15",
		},
		{
			TickerID: "AAPL", Timeframe: "1d", Period: 10, Value: 152.0, Date: "2024-01-15",
		},
		{
			TickerID: "AAPL", Timeframe: "1d", Period: 50, Value: 155.0, Date: "2024-01-15",
		},
		{
			TickerID: "AAPL", Timeframe: "1d", Period: 100, Value: 158.0, Date: "2024-01-15",
		},
		{
			TickerID: "AAPL", Timeframe: "1d", Period: 20, Value: 151.0, Date: "2024-01-15",
		},
		{
			TickerID: "AAPL", Timeframe: "1d", Period: 200, Value: 160.0, Date: "2024-01-15",
		},
		// MSFT - только часть периодов
		{
			TickerID: "MSFT", Timeframe: "1d", Period: 5, Value: 300.0, Date: "2024-01-15",
		},
		{
			TickerID: "MSFT", Timeframe: "1d", Period: 10, Value: 302.0, Date: "2024-01-15",
		},
	}

	err := smaStore.SaveBatch(ctx, smaData)
	require.NoError(t, err)

	// Получаем тикеры с полным набором периодов через SMAStore
	allTickers, err := smaStore.GetAllTickers(ctx)
	require.NoError(t, err)

	// Фильтруем: оставляем только тикеры с полным набором периодов
	requiredPeriods := []Period{5, 10, 20, 50, 100, 200}
	var validTickers []string
	for _, ticker := range allTickers {
		filter := NewGetSMAFilter(ticker, requiredPeriods)
		smaData, err := smaStore.GetSMAByFilter(ctx, filter)
		if err != nil {
			continue
		}
		// Проверяем наличие всех периодов
		periodsFound := make(map[Period]bool)
		for _, sma := range smaData {
			periodsFound[sma.Period] = true
		}
		if len(periodsFound) == len(requiredPeriods) {
			validTickers = append(validTickers, ticker)
		}
	}

	// AAPL должен быть в списке (есть все 6 периодов)
	assert.Contains(t, validTickers, "AAPL")
	// MSFT не должен быть (нет периодов 20, 50, 100, 200)
	assert.NotContains(t, validTickers, "MSFT")
}

// TestSMAStore_GetSMAByFilter тестирует получение SMA по фильтру
func TestSMAStore_GetSMAByFilter(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	smaStore := NewSMAStore(db)

	// Сохраняем тестовые SMA данные
	smaData := []Sma{
		{
			TickerID: "TSLA", Timeframe: "1d", Period: 5, Value: 200.0, Date: "2024-01-10",
		},
		{
			TickerID: "TSLA", Timeframe: "1d", Period: 5, Value: 205.0, Date: "2024-01-15",
		},
		{
			TickerID: "TSLA", Timeframe: "1d", Period: 50, Value: 210.0, Date: "2024-01-10",
		},
		{
			TickerID: "TSLA", Timeframe: "1d", Period: 50, Value: 215.0, Date: "2024-01-15",
		},
		// Данные для другого периода - не должны попасть в результат
		{
			TickerID: "TSLA", Timeframe: "1d", Period: 10, Value: 207.0, Date: "2024-01-15",
		},
	}

	err := smaStore.SaveBatch(ctx, smaData)
	require.NoError(t, err)

	// Получаем SMA только для периодов 5 и 50 через фильтр
	filter := NewGetSMAFilter("TSLA", []Period{5, 50})
	smas, err := smaStore.GetSMAByFilter(ctx, filter)
	require.NoError(t, err)

	// Должны получить 4 записи (2 даты * 2 периода)
	assert.Equal(t, 4, len(smas))

	// Проверяем, что только нужные периоды
	periodsMap := make(map[Period]bool)
	for _, sma := range smas {
		periodsMap[sma.Period] = true
	}
	assert.True(t, periodsMap[Period(5)])
	assert.True(t, periodsMap[Period(50)])
	assert.False(t, periodsMap[Period(10)])
}

// TestSMAStore_GetSMAByFilter_EmptyPeriods тестирует поведение с пустым списком периодов
func TestSMAStore_GetSMAByFilter_EmptyPeriods(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	smaStore := NewSMAStore(db)

	// Сохраняем тестовые SMA данные
	smaData := []Sma{
		{
			TickerID: "GOOGL", Timeframe: "1d", Period: 5, Value: 100.0, Date: "2024-01-15",
		},
		{
			TickerID: "GOOGL", Timeframe: "1d", Period: 10, Value: 102.0, Date: "2024-01-15",
		},
	}

	err := smaStore.SaveBatch(ctx, smaData)
	require.NoError(t, err)

	// Получаем SMA с пустым списком периодов - должны получить все
	filter := NewGetSMAFilter("GOOGL", []Period{})
	smas, err := smaStore.GetSMAByFilter(ctx, filter)
	require.NoError(t, err)

	// Должны получить все 2 записи
	assert.Equal(t, 2, len(smas))
}
