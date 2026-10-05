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

	tickers := []string{
		testFixtureTicker(t, "S"), testFixtureTicker(t, "Z"), testFixtureTicker(t, "A"),
		testFixtureTicker(t, "M"), testFixtureTicker(t, "T"), testFixtureTicker(t, "G"),
	}
	for _, ticker := range tickers {
		_, err := db.Exec(`
            INSERT INTO securities (id, trade_code, isin, emitent_full_name, list_section, npp, supertype, instrument_type, instrument_category, registry_number, nominal, currency, issue_amount)
            VALUES (nextval('securities_id_seq'), $1, $2, 'Store test fixture', 'MAIN', 1, 'common', 'stock', 'equity', 'TEST', 1000, 'RUB', 1000000)
        `, ticker, ticker+"ISIN")
		require.NoError(t, err, "Failed to insert test security")
	}

	// Cleanup function
	cleanup := func() {
		for _, ticker := range tickers {
			for _, table := range []string{"sma", "price_candles", "securities"} {
				column := "ticker"
				if table == "securities" {
					column = "trade_code"
				}
				if _, err := db.Exec("DELETE FROM "+table+" WHERE "+column+"=$1", ticker); err != nil {
					t.Errorf("cleanup %s fixture %q: %v", table, ticker, err)
				}
			}
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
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
			TickerID:  testFixtureTicker(t, "S"),
			Timeframe: Timeframe1d,
			Period:    Period(5),
			Value:     150.25,
			Date:      "2024-01-10",
			CreatedAt: time.Now(),
		},
		{
			TickerID:  testFixtureTicker(t, "S"),
			Timeframe: Timeframe1d,
			Period:    Period(10),
			Value:     149.80,
			Date:      "2024-01-10",
			CreatedAt: time.Now(),
		},
		{
			TickerID:  testFixtureTicker(t, "Z"),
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
			TickerID:  testFixtureTicker(t, "S"),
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

	// Insert price candles for the ticker owned by this test.
	ticker := testFixtureTicker(t, "S")
	testTime := time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)
	_, err := db.Exec(`
		INSERT INTO price_candles (timeframe, ticker, datetime, date, open, high, low, close, vol, liquidity)
		VALUES
			('1d', $1, $2, $3, 150.0, 152.0, 149.0, 151.5, 1000000, 151500000),
			('1d', $1, $4, $5, 151.5, 153.0, 151.0, 152.8, 1200000, 183360000),
			('1d', $1, $6, $7, 152.8, 154.0, 152.5, 153.5, 1100000, 168850000)
		ON CONFLICT (ticker, timeframe, datetime) DO NOTHING
	`, ticker, testTime, testTime.Format("2006-01-02"),
		testTime.Add(24*time.Hour), testTime.Add(24*time.Hour).Format("2006-01-02"),
		testTime.Add(48*time.Hour), testTime.Add(48*time.Hour).Format("2006-01-02"))
	require.NoError(t, err, "Failed to insert price candles")

	// Get prices using filter
	prices, err := store.GetPricesByFilter(ctx, NewPriceFilter().WithTicker(ticker))
	require.NoError(t, err)
	assert.Len(t, prices, 3)
	assert.Equal(t, ticker, prices[0].Ticker)
	assert.Equal(t, Timeframe1d, prices[0].Timeframe)
}

// TestSMAStore_GetPricesByTicker_Empty tests getting prices when none exist
func TestSMAStore_GetPricesByTicker_Empty(t *testing.T) {
	db, cleanup := setupSMATestDB(t)
	defer cleanup()

	store := NewSMAStore(db)
	ctx := context.Background()

	// Get prices for non-existent ticker
	prices, err := store.GetPricesByFilter(ctx, NewPriceFilter().WithTicker(testFixtureTicker(t, "N")))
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
	for _, ticker := range tickers {
		if ticker == testFixtureTicker(t, "S") {
			foundSBER = true
		}
		if ticker == testFixtureTicker(t, "Z") {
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
			TickerID: testFixtureTicker(t, "A"), Timeframe: "1d", Period: 5, Value: 150.0, Date: "2024-01-15",
		},
		{
			TickerID: testFixtureTicker(t, "A"), Timeframe: "1d", Period: 10, Value: 152.0, Date: "2024-01-15",
		},
		{
			TickerID: testFixtureTicker(t, "A"), Timeframe: "1d", Period: 50, Value: 155.0, Date: "2024-01-15",
		},
		{
			TickerID: testFixtureTicker(t, "A"), Timeframe: "1d", Period: 100, Value: 158.0, Date: "2024-01-15",
		},
		{
			TickerID: testFixtureTicker(t, "A"), Timeframe: "1d", Period: 20, Value: 151.0, Date: "2024-01-15",
		},
		{
			TickerID: testFixtureTicker(t, "A"), Timeframe: "1d", Period: 200, Value: 160.0, Date: "2024-01-15",
		},
		// MSFT - только часть периодов
		{
			TickerID: testFixtureTicker(t, "M"), Timeframe: "1d", Period: 5, Value: 300.0, Date: "2024-01-15",
		},
		{
			TickerID: testFixtureTicker(t, "M"), Timeframe: "1d", Period: 10, Value: 302.0, Date: "2024-01-15",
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
	assert.Contains(t, validTickers, testFixtureTicker(t, "A"))
	// MSFT не должен быть (нет периодов 20, 50, 100, 200)
	assert.NotContains(t, validTickers, testFixtureTicker(t, "M"))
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
			TickerID: testFixtureTicker(t, "T"), Timeframe: "1d", Period: 5, Value: 200.0, Date: "2024-01-10",
		},
		{
			TickerID: testFixtureTicker(t, "T"), Timeframe: "1d", Period: 5, Value: 205.0, Date: "2024-01-15",
		},
		{
			TickerID: testFixtureTicker(t, "T"), Timeframe: "1d", Period: 50, Value: 210.0, Date: "2024-01-10",
		},
		{
			TickerID: testFixtureTicker(t, "T"), Timeframe: "1d", Period: 50, Value: 215.0, Date: "2024-01-15",
		},
		// Данные для другого периода - не должны попасть в результат
		{
			TickerID: testFixtureTicker(t, "T"), Timeframe: "1d", Period: 10, Value: 207.0, Date: "2024-01-15",
		},
	}

	err := smaStore.SaveBatch(ctx, smaData)
	require.NoError(t, err)

	// Получаем SMA только для периодов 5 и 50 через фильтр
	filter := NewGetSMAFilter(testFixtureTicker(t, "T"), []Period{5, 50})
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
			TickerID: testFixtureTicker(t, "G"), Timeframe: "1d", Period: 5, Value: 100.0, Date: "2024-01-15",
		},
		{
			TickerID: testFixtureTicker(t, "G"), Timeframe: "1d", Period: 10, Value: 102.0, Date: "2024-01-15",
		},
	}

	err := smaStore.SaveBatch(ctx, smaData)
	require.NoError(t, err)

	// Получаем SMA с пустым списком периодов - должны получить все
	filter := NewGetSMAFilter(testFixtureTicker(t, "G"), []Period{})
	smas, err := smaStore.GetSMAByFilter(ctx, filter)
	require.NoError(t, err)

	// Должны получить все 2 записи
	assert.Equal(t, 2, len(smas))
}
