package store

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test fixtures for momentum tests
var (
	testMomentumSecurities = []struct {
		id        int64
		tradeCode string
		isin      string
		fullName  string
	}{
		{id: 201, tradeCode: "AAPL", isin: US0378331005, fullName: "Apple Inc."},
		{id: 202, tradeCode: "MSFT", isin: US5949181045, fullName: "Microsoft Corp."},
		{id: 203, tradeCode: "GOOGL", isin: US02079K3059, fullName: "Alphabet Inc."},
		{id: 204, tradeCode: "TSLA", isin: US88160R1014, fullName: "Tesla Inc."},
	}
)

// For securities that don't exist in the main test fixtures
const (
	US0378331005 = "US0378331005"
	US5949181045 = "US5949181045"
	US02079K3059 = "US02079K3059"
	US88160R1014 = "US88160R1014"
)

func setupMomentumTestDB(t *testing.T) (*sql.DB, func()) {
	// Skip integration tests in short mode
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Get DSN from environment variable
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	// Verify connection
	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	// Insert test securities
	for _, sec := range testMomentumSecurities {
		_, err := db.Exec(`
            INSERT INTO securities (id, trade_code, isin, emitent_full_name, list_section, npp, supertype, instrument_type, instrument_category, registry_number, nominal, currency, issue_amount)
            VALUES ($1, $2, $3, $4, 'q', 1, 'stock', 'share', 'common', '1-00000000-A', 1, 'RUB', 1000000)
            ON CONFLICT (id) DO NOTHING
        `, sec.id, sec.tradeCode, sec.isin, sec.fullName)
		require.NoError(t, err, "Failed to insert test security")
	}

	// Cleanup function
	cleanup := func() {
		_, _ = db.Exec("DELETE FROM public.momentums WHERE ticker IN ('AAPL', 'MSFT', 'GOOGL', 'TSLA')")
		_, _ = db.Exec("DELETE FROM public.sma WHERE ticker IN ('AAPL', 'MSFT', 'GOOGL', 'TSLA')")
		db.Close()
	}

	return db, cleanup
}

// TestMomentumStore_SaveMomentumBatch тестирует сохранение momentum данных
func TestMomentumStore_SaveMomentumBatch(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := NewMomentumStore(db)

	// Данные для сохранения
	data := []Momentum{
		{
			Ticker:   "AAPL",
			Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			Date:     "2024-01-15",
			Code:     "5/50",
			Value:    1.234,
		},
		{
			Ticker:   "AAPL",
			Datetime: time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC),
			Date:     "2024-01-16",
			Code:     "5/50",
			Value:    1.456,
		},
	}

	err := store.SaveMomentumBatch(ctx, data)
	require.NoError(t, err)

	// Проверяем, что данные сохранились
	keys, err := store.GetExistingKeys(ctx, "AAPL")
	require.NoError(t, err)
	assert.True(t, len(keys) >= 2)
	assert.True(t, keys["2024-01-15|5/50"])
	assert.True(t, keys["2024-01-16|5/50"])
}

// TestMomentumStore_Idempotency тестирует идемпотентность
func TestMomentumStore_Idempotency(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := NewMomentumStore(db)

	data := []Momentum{
		{
			Ticker:   "MSFT",
			Datetime: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			Date:     "2024-02-01",
			Code:     "10/100",
			Value:    1.111,
		},
	}

	// Первый вызов - успешно
	err := store.SaveMomentumBatch(ctx, data)
	require.NoError(t, err)

	// Второй вызов - должен пройти без ошибок (idempotency)
	err = store.SaveMomentumBatch(ctx, data)
	require.NoError(t, err)

	// Проверяем, что запись только одна
	keys, err := store.GetExistingKeys(ctx, "MSFT")
	require.NoError(t, err)
	assert.Equal(t, 1, len(keys))
	assert.True(t, keys["2024-02-01|10/100"])
}

// TestMomentumStore_GetExistingKeys тестирует получение существующих ключей
func TestMomentumStore_GetExistingKeys(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := NewMomentumStore(db)

	// Сохраняем тестовые данные
	data := []Momentum{
		{
			Ticker:   "GOOGL",
			Datetime: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
			Date:     "2024-03-01",
			Code:     "20/200",
			Value:    0.999,
		},
		{
			Ticker:   "GOOGL",
			Datetime: time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC),
			Date:     "2024-03-02",
			Code:     "20/200",
			Value:    1.001,
		},
		{
			Ticker:   "GOOGL",
			Datetime: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
			Date:     "2024-03-01",
			Code:     "10/100",
			Value:    1.050,
		},
	}

	err := store.SaveMomentumBatch(ctx, data)
	require.NoError(t, err)

	// Получаем ключи
	keys, err := store.GetExistingKeys(ctx, "GOOGL")
	require.NoError(t, err)

	// Проверяем ключи
	assert.True(t, keys["2024-03-01|20/200"])
	assert.True(t, keys["2024-03-02|20/200"])
	assert.True(t, keys["2024-03-01|10/100"])
	assert.Equal(t, 3, len(keys))
}

// TestSMAStore_GetTickersWithSMA тестирует получение тикеров с SMA
func TestSMAStore_GetTickersWithSMA(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	smaStore := NewSMAStore(db)

	smaData := []Sma{
		{
			TickerID: "AAPL",
			Timeframe: "1d",
			Period: 5,
			Value: 150.0,
			Date: "2024-01-15",
		},
		{
			TickerID: "AAPL",
			Timeframe: "1d",
			Period: 10,
			Value: 152.0,
			Date: "2024-01-15",
		},
		{
			TickerID: "AAPL",
			Timeframe: "1d",
			Period: 50,
			Value: 155.0,
			Date: "2024-01-15",
		},
		{
			TickerID: "AAPL",
			Timeframe: "1d",
			Period: 100,
			Value: 158.0,
			Date: "2024-01-15",
		},
		{
			TickerID: "AAPL",
			Timeframe: "1d",
			Period: 20,
			Value: 151.0,
			Date: "2024-01-15",
		},
		{
			TickerID: "AAPL",
			Timeframe: "1d",
			Period: 200,
			Value: 160.0,
			Date: "2024-01-15",
		},
		// MSFT - только часть периодов
		{
			TickerID: "MSFT",
			Timeframe: "1d",
			Period: 5,
			Value: 300.0,
			Date: "2024-01-15",
		},
		{
			TickerID: "MSFT",
			Timeframe: "1d",
			Period: 10,
			Value: 302.0,
			Date: "2024-01-15",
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
			TickerID: "TSLA",
			Timeframe: "1d",
			Period: 5,
			Value: 200.0,
			Date: "2024-01-10",
		},
		{
			TickerID: "TSLA",
			Timeframe: "1d",
			Period: 5,
			Value: 205.0,
			Date: "2024-01-15",
		},
		{
			TickerID: "TSLA",
			Timeframe: "1d",
			Period: 50,
			Value: 210.0,
			Date: "2024-01-10",
		},
		{
			TickerID: "TSLA",
			Timeframe: "1d",
			Period: 50,
			Value: 215.0,
			Date: "2024-01-15",
		},
		// Данные для другого периода - не должны попасть в результат
		{
			TickerID: "TSLA",
			Timeframe: "1d",
			Period: 10,
			Value: 207.0,
			Date: "2024-01-15",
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
			TickerID: "GOOGL",
			Timeframe: "1d",
			Period: 5,
			Value: 100.0,
			Date: "2024-01-15",
		},
		{
			TickerID: "GOOGL",
			Timeframe: "1d",
			Period: 10,
			Value: 102.0,
			Date: "2024-01-15",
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

// TestMomentumStore_EmptyData тестирует обработку пустых данных
func TestMomentumStore_EmptyData(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := NewMomentumStore(db)

	// Пустой слайс - ошибок быть не должно
	err := store.SaveMomentumBatch(ctx, []Momentum{})
	require.NoError(t, err)

	// Пустой результат для несуществующего тикера
	keys, err := store.GetExistingKeys(ctx, "NONEXISTENT")
	require.NoError(t, err)
	assert.Equal(t, 0, len(keys))
}