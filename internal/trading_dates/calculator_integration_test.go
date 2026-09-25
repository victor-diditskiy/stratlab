package trading_dates

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

// setupCalculatorIntegrationTestDB creates a test database connection
func setupCalculatorIntegrationTestDB(t *testing.T) *sql.DB {
	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	// Insert test security for foreign key
	_, err = db.Exec(`
		INSERT INTO securities (id, trade_code, isin, emitent_full_name, list_section, npp, supertype, instrument_type, instrument_category, registry_number, nominal, currency, issue_amount)
		VALUES (1, 'TEST', 'RU000A0JQQV5', 'Test Company', 'MAIN', 1, 'common', 'stock', 'equity', 'REG123', '1000', 'RUB', 1000000)
		ON CONFLICT (trade_code) DO NOTHING
	`)
	require.NoError(t, err, "Failed to insert test security")

	return db
}

// TestCalculate_Integration_AC_HAPPY_1 добавляет торговые даты из price_candles
func TestCalculate_Integration_AC_HAPPY_1(t *testing.T) {
	if testing.Short() {
		t.Skip("Пропуск интеграционного теста в коротком режиме")
	}

	ctx := context.Background()
	db := setupCalculatorIntegrationTestDB(t)
	defer db.Close()

	// Очистка таблиц
	_, err := db.ExecContext(ctx, "TRUNCATE TABLE trading_dates CASCADE")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "TRUNCATE TABLE price_candles CASCADE")
	require.NoError(t, err)

	// Добавляем тестовые свечи с разными датами
	candles := []store.PriceCandle{
		{
			Timeframe: store.Timeframe1d,
			Ticker:    "TEST",
			Datetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      100.0,
			High:      105.0,
			Low:       99.0,
			Close:     103.0,
			Vol:       1000,
		},
		{
			Timeframe: store.Timeframe1d,
			Ticker:    "TEST",
			Datetime:  time.Date(2024, 1, 16, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-16",
			Open:      103.0,
			High:      108.0,
			Low:       102.0,
			Close:     106.0,
			Vol:       1500,
		},
	}

	priceStore := store.NewPriceCandleStore(db)
	err = priceStore.AddBatch(ctx, candles)
	require.NoError(t, err, "Failed to add test candles")

	// Создаём Calculator и запускаем расчёт
	calc := NewCalculator(db)
	err = calc.Calculate(ctx)
	require.NoError(t, err, "Calculate failed")

	// Проверяем, что даты добавлены в trading_dates
	tradingDateStore := store.NewTradingDateStore(db)
	result, err := tradingDateStore.GetTradingDates(ctx)
	require.NoError(t, err, "GetTradingDates failed")

	require.Equal(t, 2, len(result.DatesList), "expected 2 trading dates")

	// Проверяем, что даты отсортированы
	for i := 1; i < len(result.DatesList); i++ {
		require.False(t, result.DatesList[i-1].After(result.DatesList[i]), "dates should be sorted ascending")
	}
}

// TestCalculate_Integration_AC_HAPPY_3 проверяет idempotency
func TestCalculate_Integration_AC_HAPPY_3(t *testing.T) {
	if testing.Short() {
		t.Skip("Пропуск интеграционного теста в коротком режиме")
	}

	ctx := context.Background()
	db := setupCalculatorIntegrationTestDB(t)
	defer db.Close()

	// Очистка таблиц
	_, err := db.ExecContext(ctx, "TRUNCATE TABLE trading_dates CASCADE")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "TRUNCATE TABLE price_candles CASCADE")
	require.NoError(t, err)

	// Добавляем тестовые свечи
	candles := []store.PriceCandle{
		{
			Timeframe: store.Timeframe1d,
			Ticker:    "TEST",
			Datetime:  time.Date(2024, 2, 1, 10, 0, 0, 0, time.UTC),
			Date:      "2024-02-01",
			Open:      100.0,
			High:      105.0,
			Low:       99.0,
			Close:     103.0,
			Vol:       1000,
		},
	}

	priceStore := store.NewPriceCandleStore(db)
	err = priceStore.AddBatch(ctx, candles)
	require.NoError(t, err)

	// Первый вызов Calculate
	calc := NewCalculator(db)
	err = calc.Calculate(ctx)
	require.NoError(t, err, "first Calculate failed")

	// Повторный вызов Calculate
	err = calc.Calculate(ctx)
	require.NoError(t, err, "second Calculate failed")

	// Проверяем, что дубликатов нет
	tradingDateStore := store.NewTradingDateStore(db)
	result, err := tradingDateStore.GetTradingDates(ctx)
	require.NoError(t, err)

	require.Equal(t, 1, len(result.DatesList), "expected 1 date, no duplicates")
}

// TestCalculate_Integration_AC_EDGE_1 проверяет поведение при пустой таблице price_candles
func TestCalculate_Integration_AC_EDGE_1(t *testing.T) {
	if testing.Short() {
		t.Skip("Пропуск интеграционного теста в коротком режиме")
	}

	ctx := context.Background()
	db := setupCalculatorIntegrationTestDB(t)
	defer db.Close()

	// Очистка таблиц
	_, err := db.ExecContext(ctx, "TRUNCATE TABLE trading_dates CASCADE")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "TRUNCATE TABLE price_candles CASCADE")
	require.NoError(t, err)

	// Не добавляем свечи - price_candles пустая

	// Calculate должен работать без ошибок
	calc := NewCalculator(db)
	err = calc.Calculate(ctx)
	require.NoError(t, err, "Calculate should not error on empty price_candles")

	// Проверяем, что trading_dates пустая
	tradingDateStore := store.NewTradingDateStore(db)
	result, err := tradingDateStore.GetTradingDates(ctx)
	require.NoError(t, err)

	require.Equal(t, 0, len(result.DatesList), "trading_dates should be empty")
}

// TestCalculate_Integration_AC_EDGE_2 проверяет первый запуск при пустой trading_dates
func TestCalculate_Integration_AC_EDGE_2(t *testing.T) {
	if testing.Short() {
		t.Skip("Пропуск интеграционного теста в коротком режиме")
	}

	ctx := context.Background()
	db := setupCalculatorIntegrationTestDB(t)
	defer db.Close()

	// Очистка таблиц
	_, err := db.ExecContext(ctx, "TRUNCATE TABLE trading_dates CASCADE")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "TRUNCATE TABLE price_candles CASCADE")
	require.NoError(t, err)

	// Добавляем свечи
	candles := []store.PriceCandle{
		{
			Timeframe: store.Timeframe1d,
			Ticker:    "TEST",
			Datetime:  time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC),
			Date:      "2024-03-01",
			Open:      100.0,
			High:      105.0,
			Low:       99.0,
			Close:     103.0,
			Vol:       1000,
		},
		{
			Timeframe: store.Timeframe1d,
			Ticker:    "TEST",
			Datetime:  time.Date(2024, 3, 2, 10, 0, 0, 0, time.UTC),
			Date:      "2024-03-02",
			Open:      103.0,
			High:      108.0,
			Low:       102.0,
			Close:     106.0,
			Vol:       1500,
		},
	}

	priceStore := store.NewPriceCandleStore(db)
	err = priceStore.AddBatch(ctx, candles)
	require.NoError(t, err)

	// Первый запуск - trading_dates пустая
	calc := NewCalculator(db)
	err = calc.Calculate(ctx)
	require.NoError(t, err, "first Calculate should work")

	// Проверяем, что все даты добавлены
	tradingDateStore := store.NewTradingDateStore(db)
	result, err := tradingDateStore.GetTradingDates(ctx)
	require.NoError(t, err)

	require.Equal(t, 2, len(result.DatesList), "expected 2 dates on first run")
}

// TestCalculate_Integration_AC_EDGE_3 проверяет одну дату с множеством свечей
func TestCalculate_Integration_AC_EDGE_3(t *testing.T) {
	if testing.Short() {
		t.Skip("Пропуск интеграционного теста в коротком режиме")
	}

	ctx := context.Background()
	db := setupCalculatorIntegrationTestDB(t)
	defer db.Close()

	// Очистка таблиц
	_, err := db.ExecContext(ctx, "TRUNCATE TABLE trading_dates CASCADE")
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, "TRUNCATE TABLE price_candles CASCADE")
	require.NoError(t, err)

	// Добавляем множество свечей за один день
	candles := []store.PriceCandle{
		{
			Timeframe: store.Timeframe1d,
			Ticker:    "TEST",
			Datetime:  time.Date(2024, 4, 1, 9, 0, 0, 0, time.UTC),
			Date:      "2024-04-01",
			Open:      100.0,
			High:      105.0,
			Low:       99.0,
			Close:     103.0,
			Vol:       1000,
		},
		{
			Timeframe: store.Timeframe1d,
			Ticker:    "TEST",
			Datetime:  time.Date(2024, 4, 1, 10, 0, 0, 0, time.UTC),
			Date:      "2024-04-01",
			Open:      103.0,
			High:      108.0,
			Low:       102.0,
			Close:     106.0,
			Vol:       1500,
		},
		{
			Timeframe: store.Timeframe1d,
			Ticker:    "TEST",
			Datetime:  time.Date(2024, 4, 1, 11, 0, 0, 0, time.UTC),
			Date:      "2024-04-01",
			Open:      106.0,
			High:      110.0,
			Low:       105.0,
			Close:     108.0,
			Vol:       2000,
		},
	}

	priceStore := store.NewPriceCandleStore(db)
	err = priceStore.AddBatch(ctx, candles)
	require.NoError(t, err)

	// Calculate
	calc := NewCalculator(db)
	err = calc.Calculate(ctx)
	require.NoError(t, err)

	// Проверяем, что добавлена только одна уникальная дата
	tradingDateStore := store.NewTradingDateStore(db)
	result, err := tradingDateStore.GetTradingDates(ctx)
	require.NoError(t, err)

	require.Equal(t, 1, len(result.DatesList), "expected 1 unique date")
}
