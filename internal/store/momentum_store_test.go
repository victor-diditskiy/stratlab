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

type momentumSecurityFixture struct {
	tradeCode string
	isin      string
	fullName  string
}

func momentumFixtures(t testing.TB) []momentumSecurityFixture {
	t.Helper()
	return []momentumSecurityFixture{
		{tradeCode: testFixtureTicker(t, "A"), isin: US0378331005, fullName: "Fixture Apple"},
		{tradeCode: testFixtureTicker(t, "M"), isin: US5949181045, fullName: "Fixture Microsoft"},
		{tradeCode: testFixtureTicker(t, "G"), isin: US02079K3059, fullName: "Fixture Alphabet"},
		{tradeCode: testFixtureTicker(t, "T"), isin: US88160R1014, fullName: "Fixture Tesla"},
	}
}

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
	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	// Verify connection
	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	fixtures := momentumFixtures(t)
	for _, sec := range fixtures {
		_, err := db.Exec(`
            INSERT INTO securities (id, trade_code, isin, emitent_full_name, list_section, npp, supertype, instrument_type, instrument_category, registry_number, nominal, currency, issue_amount)
            VALUES (nextval('securities_id_seq'), $1, $2, $3, 'q', 1, 'stock', 'share', 'common', '1-00000000-A', 1, 'RUB', 1000000)
        `, sec.tradeCode, sec.isin, sec.fullName)
		require.NoError(t, err, "Failed to insert test security")
	}

	// Cleanup function
	cleanup := func() {
		for _, fixture := range fixtures {
			if _, err := db.Exec("DELETE FROM public.momentums WHERE ticker = $1", fixture.tradeCode); err != nil {
				t.Errorf("cleanup momentum fixture %q: %v", fixture.tradeCode, err)
			}
			if _, err := db.Exec("DELETE FROM public.sma WHERE ticker = $1", fixture.tradeCode); err != nil {
				t.Errorf("cleanup SMA fixture %q: %v", fixture.tradeCode, err)
			}
			if _, err := db.Exec("DELETE FROM public.securities WHERE trade_code = $1", fixture.tradeCode); err != nil {
				t.Errorf("cleanup security fixture %q: %v", fixture.tradeCode, err)
			}
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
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
			Ticker:   testFixtureTicker(t, "A"),
			Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			Date:     "2024-01-15",
			Ratio:    MomentumRatio5_50,
			Value:    1.234,
		},
		{
			Ticker:   testFixtureTicker(t, "A"),
			Datetime: time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC),
			Date:     "2024-01-16",
			Ratio:    MomentumRatio5_50,
			Value:    1.456,
		},
	}

	err := store.SaveMomentumBatch(ctx, data)
	require.NoError(t, err)

	// Проверяем, что данные сохранились
	keys, err := store.GetExistingKeys(ctx, testFixtureTicker(t, "A"))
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
			Ticker:   testFixtureTicker(t, "M"),
			Datetime: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			Date:     "2024-02-01",
			Ratio:    MomentumRatio10_100,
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
	keys, err := store.GetExistingKeys(ctx, testFixtureTicker(t, "M"))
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
			Ticker:   testFixtureTicker(t, "G"),
			Datetime: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
			Date:     "2024-03-01",
			Ratio:    MomentumRatio20_200,
			Value:    0.999,
		},
		{
			Ticker:   testFixtureTicker(t, "G"),
			Datetime: time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC),
			Date:     "2024-03-02",
			Ratio:    MomentumRatio20_200,
			Value:    1.001,
		},
		{
			Ticker:   testFixtureTicker(t, "G"),
			Datetime: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC),
			Date:     "2024-03-01",
			Ratio:    MomentumRatio10_100,
			Value:    1.050,
		},
	}

	err := store.SaveMomentumBatch(ctx, data)
	require.NoError(t, err)

	// Получаем ключи
	keys, err := store.GetExistingKeys(ctx, testFixtureTicker(t, "G"))
	require.NoError(t, err)

	// Проверяем ключи
	assert.True(t, keys["2024-03-01|20/200"])
	assert.True(t, keys["2024-03-02|20/200"])
	assert.True(t, keys["2024-03-01|10/100"])
	assert.Equal(t, 3, len(keys))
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
	keys, err := store.GetExistingKeys(ctx, testFixtureTicker(t, "N"))
	require.NoError(t, err)
	assert.Equal(t, 0, len(keys))
}

// TestMomentumStore_GetBy_FullFlow тестирует полный цикл GetBy с фильтрацией
func TestMomentumStore_GetBy_FullFlow(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := NewMomentumStore(db)

	// Подготовка данных
	testData := []Momentum{
		{Ticker: testFixtureTicker(t, "A"), Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Ratio: MomentumRatio5_50, Value: 1.10},
		{Ticker: testFixtureTicker(t, "A"), Datetime: time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC), Date: "2024-01-16", Ratio: MomentumRatio5_50, Value: 1.15},
		{Ticker: testFixtureTicker(t, "A"), Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Ratio: MomentumRatio10_100, Value: 1.05},
		{Ticker: testFixtureTicker(t, "M"), Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Ratio: MomentumRatio5_50, Value: 1.20},
		{Ticker: testFixtureTicker(t, "M"), Datetime: time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC), Date: "2024-01-16", Ratio: MomentumRatio5_50, Value: 1.25},
		{Ticker: testFixtureTicker(t, "G"), Datetime: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC), Date: "2024-01-15", Ratio: MomentumRatio10_100, Value: 1.30},
	}

	err := store.SaveMomentumBatch(ctx, testData)
	require.NoError(t, err)

	// Тест 1: Получить все данные без фильтра
	allData, err := store.GetBy(ctx, NewMomentumFilter().WithTickers([]string{
		testFixtureTicker(t, "A"), testFixtureTicker(t, "M"), testFixtureTicker(t, "G"),
	}))
	require.NoError(t, err)
	assert.Len(t, allData, 6, "query is scoped to this test's tickers")

	// Тест 2: Фильтр по тикерам
	byTickers, err := store.GetBy(ctx, NewMomentumFilter().WithTickers([]string{testFixtureTicker(t, "A")}))
	require.NoError(t, err)
	assert.Equal(t, 3, len(byTickers), "AAPL should have 3 records")
	for _, m := range byTickers {
		assert.Equal(t, testFixtureTicker(t, "A"), m.Ticker)
	}

	// Тест 3: Фильтр по датам
	byDate, err := store.GetBy(ctx, NewMomentumFilter().
		WithTickers([]string{testFixtureTicker(t, "A"), testFixtureTicker(t, "M"), testFixtureTicker(t, "G")}).
		WithDateRange(
			time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 1, 15, 23, 59, 59, 0, time.UTC),
		))
	require.NoError(t, err)
	assert.Equal(t, 4, len(byDate), "Should have 4 records for 2024-01-15")

	// Тест 4: Фильтр по ratio
	byRatio, err := store.GetBy(ctx, NewMomentumFilter().
		WithTickers([]string{testFixtureTicker(t, "A"), testFixtureTicker(t, "M"), testFixtureTicker(t, "G")}).
		WithRatios([]MomentumRatio{MomentumRatio5_50}))
	require.NoError(t, err)
	assert.Equal(t, 4, len(byRatio), "Should have 4 records with 5/50 ratio")
	for _, m := range byRatio {
		assert.Equal(t, MomentumRatio5_50, m.Ratio)
	}

	// Тест 5: Комбинированный фильтр (тикер + ratio)
	combo, err := store.GetBy(ctx, NewMomentumFilter().
		WithTickers([]string{testFixtureTicker(t, "A")}).
		WithRatios([]MomentumRatio{MomentumRatio5_50}))
	require.NoError(t, err)
	assert.Equal(t, 2, len(combo), "AAPL with 5/50 should have 2 records")

	// Тест 6: Limit и Offset
	limited, err := store.GetBy(ctx, NewMomentumFilter().
		WithTickers([]string{testFixtureTicker(t, "A"), testFixtureTicker(t, "M"), testFixtureTicker(t, "G")}).
		WithRatios([]MomentumRatio{MomentumRatio5_50}).
		WithLimit(2).
		WithOffset(1))
	require.NoError(t, err)
	assert.Equal(t, 2, len(limited), "Should return 2 records with limit 2")

	// Тест 7: Пустой результат
	empty, err := store.GetBy(ctx, NewMomentumFilter().
		WithTickers([]string{testFixtureTicker(t, "N")}))
	require.NoError(t, err)
	assert.Equal(t, 0, len(empty), "Should return empty for nonexistent ticker")
}

// TestMomentumStore_GetBy_EmptyFilter тестирует GetBy с пустым фильтром
func TestMomentumStore_GetBy_EmptyFilter(t *testing.T) {
	db, cleanup := setupMomentumTestDB(t)
	defer cleanup()

	ctx := context.Background()
	store := NewMomentumStore(db)

	// Пустой фильтр должен вернуть все данные
	result, err := store.GetBy(ctx, NewMomentumFilter())
	require.NoError(t, err)
	// Ожидаем пустой или nil результат, без ошибки
	assert.NotNil(t, result)
}
