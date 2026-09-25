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

func setupDividendTestDB(t *testing.T) (*sql.DB, func()) {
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

	// Cleanup function
	cleanup := func() {
		_, _ = db.Exec("DELETE FROM planned_dividends")
		_, _ = db.Exec("DELETE FROM securities WHERE id IN ($1, $2, $3)", 90001, 90002, 90003)
		db.Close()
	}

	return db, cleanup
}

func TestDividendStore_SaveAndGet(t *testing.T) {
	db, cleanup := setupDividendTestDB(t)
	defer cleanup()

	store := NewDividendStore(db)
	ctx := context.Background()

	// Prepare test data
	cutOffDate := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	paymentDate := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)

	dividends := []*Dividend{
		{
			Ticker:          "LKOH",
			CompanyName:     "ПАО ЛУКОЙЛ",
			Amount:          278.50,
			Currency:        "RUB",
			CutOffDate:      cutOffDate,
			PaymentDate:     &paymentDate,
			LastTradingDate: nil,
			Quarter:         "4Q 2025",
		},
		{
			Ticker:          "SBER",
			CompanyName:     "ПАО Сбербанк",
			Amount:          25.00,
			Currency:        "RUB",
			CutOffDate:      cutOffDate,
			PaymentDate:     &paymentDate,
			LastTradingDate: nil,
			Quarter:         "4Q 2025",
		},
	}

	// Save dividends
	err := store.SaveDividends(ctx, dividends)
	require.NoError(t, err, "Failed to save dividends")

	// Get dividends by ticker
	lkohDividends, err := store.GetDividendsByTicker(ctx, "LKOH")
	require.NoError(t, err, "Failed to get dividends")
	assert.Len(t, lkohDividends, 1)
	assert.Equal(t, "LKOH", lkohDividends[0].Ticker)
	assert.Equal(t, 278.50, lkohDividends[0].Amount)
	assert.Equal(t, "4Q 2025", lkohDividends[0].Quarter)
}

func TestDividendStore_Upsert(t *testing.T) {
	db, cleanup := setupDividendTestDB(t)
	defer cleanup()

	store := NewDividendStore(db)
	ctx := context.Background()

	cutOffDate := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	paymentDate := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)

	// First insert
	dividend := &Dividend{
		Ticker:      "GAZP",
		CompanyName: "ПАО Газпром",
		Amount:      10.00,
		Currency:    "RUB",
		CutOffDate:  cutOffDate,
		PaymentDate: &paymentDate,
		Quarter:     "4Q 2025",
	}

	err := store.SaveDividends(ctx, []*Dividend{dividend})
	require.NoError(t, err, "Failed to save dividend")

	// Update the same dividend (upsert)
	dividend.Amount = 15.00
	dividend.CompanyName = "ПАО Газпром (обновлённый)"

	err = store.SaveDividends(ctx, []*Dividend{dividend})
	require.NoError(t, err, "Failed to update dividend")

	// Verify update
	divs, err := store.GetDividendsByTicker(ctx, "GAZP")
	require.NoError(t, err)
	assert.Len(t, divs, 1)
	assert.Equal(t, 15.00, divs[0].Amount)
	assert.Equal(t, "ПАО Газпром (обновлённый)", divs[0].CompanyName)
}

func TestDividendStore_GetUpcoming(t *testing.T) {
	db, cleanup := setupDividendTestDB(t)
	defer cleanup()

	store := NewDividendStore(db)
	ctx := context.Background()

	// Insert past dividend
	pastDate := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	futureDate := time.Date(2027, 6, 15, 0, 0, 0, 0, time.UTC)

	dividends := []*Dividend{
		{
			Ticker:     "LKOH",
			Amount:     100.00,
			Currency:   "RUB",
			CutOffDate: pastDate,
		},
		{
			Ticker:     "SBER",
			Amount:     50.00,
			Currency:   "RUB",
			CutOffDate: futureDate,
		},
	}

	err := store.SaveDividends(ctx, dividends)
	require.NoError(t, err, "Failed to save dividends")

	// Get upcoming dividends
	upcoming, err := store.GetUpcomingDividends(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(upcoming), 1)
}

func TestDividendStore_GetBy(t *testing.T) {
	db, cleanup := setupDividendTestDB(t)
	defer cleanup()

	store := NewDividendStore(db)
	ctx := context.Background()

	// Insert test data
	june15 := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	july15 := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	aug15 := time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)

	dividends := []*Dividend{
		{
			Ticker:      "LKOH",
			CompanyName: "ПАО ЛУКОЙЛ",
			Amount:      278.50,
			Currency:    "RUB",
			CutOffDate:  june15,
			PaymentDate: &july15,
			Quarter:     "4Q 2025",
		},
		{
			Ticker:      "SBER",
			CompanyName: "ПАО Сбербанк",
			Amount:      25.00,
			Currency:    "RUB",
			CutOffDate:  june15,
			PaymentDate: &july15,
			Quarter:     "4Q 2025",
		},
		{
			Ticker:      "GAZP",
			CompanyName: "ПАО Газпром",
			Amount:      50.00,
			Currency:    "USD",
			CutOffDate:  aug15,
			PaymentDate: &july15,
			Quarter:     "1Q 2026",
		},
	}

	err := store.SaveDividends(ctx, dividends)
	require.NoError(t, err, "Failed to save dividends")

	t.Run("filter by ticker", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{Ticker: "LKOH"})
		require.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, "LKOH", result[0].Ticker)
	})

	t.Run("filter by tickers array", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{Tickers: []string{"LKOH", "SBER"}})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("filter by date range", func(t *testing.T) {
		from := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)
		result, err := store.GetBy(ctx, DividendFilter{FromDate: &from, ToDate: &to})
		require.NoError(t, err)
		assert.Len(t, result, 2) // LKOH and SBER
	})

	t.Run("filter by currency", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{Currency: "USD"})
		require.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, "GAZP", result[0].Ticker)
	})

	t.Run("filter by quarter", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{Quarter: "4Q 2025"})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("filter by amount range", func(t *testing.T) {
		minAmount := 100.0
		maxAmount := 300.0
		result, err := store.GetBy(ctx, DividendFilter{MinAmount: &minAmount, MaxAmount: &maxAmount})
		require.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, "LKOH", result[0].Ticker)
	})

	t.Run("filter by exact cut_off_date", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{CutOffDate: &june15})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("limit and offset", func(t *testing.T) {
		// Insert more dividends
		moreDividends := []*Dividend{
			{Ticker: "T1", Amount: 10, Currency: "RUB", CutOffDate: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)},
			{Ticker: "T2", Amount: 20, Currency: "RUB", CutOffDate: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)},
			{Ticker: "T3", Amount: 30, Currency: "RUB", CutOffDate: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)},
		}
		_ = store.SaveDividends(ctx, moreDividends)

		result, err := store.GetBy(ctx, DividendFilter{Limit: 2, Offset: 0})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("no filter returns all", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{})
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(result), 6)
	})
}
