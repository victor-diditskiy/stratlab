package store

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func setupTradingDatesTestDB(t *testing.T) *sql.DB {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	return db
}

func TestGetTradingDates_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Пропуск интеграционного теста в коротком режиме")
	}

	ctx := context.Background()
	db := setupTradingDatesTestDB(t)
	defer db.Close()

	// Очистка таблицы перед тестом
	_, err := db.ExecContext(ctx, "TRUNCATE TABLE trading_dates CASCADE")
	require.NoError(t, err, "failed to truncate table")

	storeInstance := NewTradingDateStore(db)

	// AC-HAPPY.2: Получение списка торговых дат
	t.Run("AC-HAPPY.2 returns sorted list and map", func(t *testing.T) {
		// Добавляем тестовые данные
		now := time.Now()
		testDates := []time.Time{
			now.AddDate(0, 0, -3),
			now.AddDate(0, 0, -1),
			now.AddDate(0, 0, -2),
		}

		for _, d := range testDates {
			_, err := db.ExecContext(ctx,
				"INSERT INTO trading_dates (date, string_date) VALUES ($1, $2)",
				d, d.Format("2006-01-02"))
			require.NoError(t, err, "failed to insert date")
		}

		result, err := storeInstance.GetTradingDates(ctx)
		require.NoError(t, err, "GetTradingDates failed")

		// Проверяем, что список отсортирован
		require.Equal(t, 3, len(result.DatesList), "expected 3 dates")

		for i := 1; i < len(result.DatesList); i++ {
			if result.DatesList[i-1].After(result.DatesList[i]) {
				t.Error("DatesList is not sorted in ascending order")
			}
		}

		// Проверяем, что DatesMap позволяет O(1) поиск
		for _, d := range testDates {
			normalizedDate := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
			dateStr := normalizedDate.Format("2006-01-02")
			_, ok := result.DatesMap[dateStr]
			require.True(t, ok, "date %v not found in DatesMap", normalizedDate)
		}
	})

	// AC-EDGE.2: Пустая таблица trading_dates (первый запуск)
	t.Run("AC-EDGE.2 empty table returns empty result", func(t *testing.T) {
		_, err := db.ExecContext(ctx, "TRUNCATE TABLE trading_dates CASCADE")
		require.NoError(t, err, "failed to truncate table")

		result, err := storeInstance.GetTradingDates(ctx)
		require.NoError(t, err, "GetTradingDates failed")

		require.Equal(t, 0, len(result.DatesList), "expected empty list")
		require.Equal(t, 0, len(result.DatesMap), "expected empty map")
	})
}

func TestAddTradingDates_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Пропуск интеграционного теста в коротком режиме")
	}

	ctx := context.Background()
	db := setupTradingDatesTestDB(t)
	defer db.Close()

	// Очистка таблицы перед тестом
	_, err := db.ExecContext(ctx, "TRUNCATE TABLE trading_dates CASCADE")
	require.NoError(t, err, "failed to truncate table")

	storeInstance := NewTradingDateStore(db)

	// AC-HAPPY.1: Добавление торговых дат из price_candles (тестируем через интерфейс)
	t.Run("AC-HAPPY.1 adds trading dates", func(t *testing.T) {
		testDates := []time.Time{
			time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 1, 17, 0, 0, 0, 0, time.UTC),
		}

		err := storeInstance.AddTradingDates(ctx, testDates)
		require.NoError(t, err, "AddTradingDates failed")

		// Проверяем, что даты добавлены
		result, err := storeInstance.GetTradingDates(ctx)
		require.NoError(t, err, "GetTradingDates failed")

		require.Equal(t, 3, len(result.DatesList), "expected 3 dates")
	})

	// AC-HAPPY.3: Idempotency - повторный вызов не создаёт дубликаты
	t.Run("AC-HAPPY.3 no duplicates on repeated call", func(t *testing.T) {
		// Очистка перед тестом
		_, err := db.ExecContext(ctx, "TRUNCATE TABLE trading_dates CASCADE")
		require.NoError(t, err, "failed to truncate table")

		testDates := []time.Time{
			time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			time.Date(2024, 2, 2, 0, 0, 0, 0, time.UTC),
		}

		// Первый вызов
		err = storeInstance.AddTradingDates(ctx, testDates)
		require.NoError(t, err, "first AddTradingDates failed")

		// Повторный вызов с теми же датами
		err = storeInstance.AddTradingDates(ctx, testDates)
		require.NoError(t, err, "second AddTradingDates failed")

		// Проверяем, что дубликатов нет
		result, err := storeInstance.GetTradingDates(ctx)
		require.NoError(t, err, "GetTradingDates failed")

		require.Equal(t, 2, len(result.DatesList), "expected 2 dates, no duplicates")
	})

	// AC-HAPPY.4: Сохранение даты в двух форматах
	t.Run("AC-HAPPY.4 saves in both date and string_date formats", func(t *testing.T) {
		testDate := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)

		err := storeInstance.AddTradingDates(ctx, []time.Time{testDate})
		require.NoError(t, err, "AddTradingDates failed")

		// Проверяем формат string_date
		var stringDate string
		err = db.QueryRowContext(ctx,
			"SELECT string_date FROM trading_dates WHERE date = $1", testDate).
			Scan(&stringDate)
		require.NoError(t, err, "failed to get string_date")

		require.Equal(t, "2024-03-01", stringDate, "string_date should be yyyy-mm-dd format")
	})

	// AC-EDGE.1: Пустой слайс дат
	t.Run("AC-EDGE.1 empty slice returns no error", func(t *testing.T) {
		err := storeInstance.AddTradingDates(ctx, []time.Time{})
		require.NoError(t, err, "AddTradingDates with empty slice should not error")
	})
}