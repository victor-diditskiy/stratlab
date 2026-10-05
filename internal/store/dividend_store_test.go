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
	tickers := []string{
		dividendTestTicker(t, "D1"), dividendTestTicker(t, "D2"), dividendTestTicker(t, "D3"),
		dividendTestTicker(t, "X1"), dividendTestTicker(t, "X2"), dividendTestTicker(t, "X3"),
	}

	// Cleanup function
	cleanup := func() {
		for _, ticker := range tickers {
			if _, err := db.Exec("DELETE FROM planned_dividends WHERE ticker = $1", ticker); err != nil {
				t.Errorf("cleanup dividend fixture %q: %v", ticker, err)
			}
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	}

	return db, cleanup
}

func dividendTestTicker(t testing.TB, prefix string) string {
	t.Helper()
	return testFixtureTicker(t, prefix)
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
			Ticker:          dividendTestTicker(t, "D1"),
			CompanyName:     "ПАО ЛУКОЙЛ",
			Amount:          278.50,
			Currency:        "RUB",
			CutOffDate:      cutOffDate,
			PaymentDate:     &paymentDate,
			LastTradingDate: nil,
			Quarter:         "4Q 2025",
		},
		{
			Ticker:          dividendTestTicker(t, "D2"),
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
	lkohDividends, err := store.GetDividendsByTicker(ctx, dividendTestTicker(t, "D1"))
	require.NoError(t, err, "Failed to get dividends")
	assert.Len(t, lkohDividends, 1)
	assert.Equal(t, dividendTestTicker(t, "D1"), lkohDividends[0].Ticker)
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
		Ticker:      dividendTestTicker(t, "D3"),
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
	divs, err := store.GetDividendsByTicker(ctx, dividendTestTicker(t, "D3"))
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
			Ticker:     dividendTestTicker(t, "D1"),
			Amount:     100.00,
			Currency:   "RUB",
			CutOffDate: pastDate,
		},
		{
			Ticker:     dividendTestTicker(t, "D2"),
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
	var foundOwned bool
	for _, dividend := range upcoming {
		if dividend.Ticker == dividendTestTicker(t, "D2") {
			foundOwned = true
		}
	}
	assert.True(t, foundOwned, "global upcoming query contains the test-owned future dividend")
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
			Ticker:      dividendTestTicker(t, "D1"),
			CompanyName: "ПАО ЛУКОЙЛ",
			Amount:      278.50,
			Currency:    "RUB",
			CutOffDate:  june15,
			PaymentDate: &july15,
			Quarter:     "4Q 2025",
		},
		{
			Ticker:      dividendTestTicker(t, "D2"),
			CompanyName: "ПАО Сбербанк",
			Amount:      25.00,
			Currency:    "RUB",
			CutOffDate:  june15,
			PaymentDate: &july15,
			Quarter:     "4Q 2025",
		},
		{
			Ticker:      dividendTestTicker(t, "D3"),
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
		result, err := store.GetBy(ctx, DividendFilter{Ticker: dividendTestTicker(t, "D1")})
		require.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, dividendTestTicker(t, "D1"), result[0].Ticker)
	})

	t.Run("filter by tickers array", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{Tickers: []string{dividendTestTicker(t, "D1"), dividendTestTicker(t, "D2")}})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("filter by date range", func(t *testing.T) {
		from := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		to := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)
		result, err := store.GetBy(ctx, DividendFilter{FromDate: &from, ToDate: &to, Tickers: []string{dividendTestTicker(t, "D1"), dividendTestTicker(t, "D2")}})
		require.NoError(t, err)
		assert.Len(t, result, 2) // LKOH and SBER
	})

	t.Run("filter by currency", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{Currency: "USD", Ticker: dividendTestTicker(t, "D3")})
		require.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, dividendTestTicker(t, "D3"), result[0].Ticker)
	})

	t.Run("filter by quarter", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{Quarter: "4Q 2025", Tickers: []string{dividendTestTicker(t, "D1"), dividendTestTicker(t, "D2")}})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("filter by amount range", func(t *testing.T) {
		minAmount := 100.0
		maxAmount := 300.0
		result, err := store.GetBy(ctx, DividendFilter{MinAmount: &minAmount, MaxAmount: &maxAmount, Ticker: dividendTestTicker(t, "D1")})
		require.NoError(t, err)
		assert.Len(t, result, 1)
		assert.Equal(t, dividendTestTicker(t, "D1"), result[0].Ticker)
	})

	t.Run("filter by exact cut_off_date", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{CutOffDate: &june15, Tickers: []string{dividendTestTicker(t, "D1"), dividendTestTicker(t, "D2")}})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("limit and offset", func(t *testing.T) {
		// Insert more dividends
		moreDividends := []*Dividend{
			{Ticker: dividendTestTicker(t, "X1"), Amount: 10, Currency: "RUB", CutOffDate: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)},
			{Ticker: dividendTestTicker(t, "X2"), Amount: 20, Currency: "RUB", CutOffDate: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)},
			{Ticker: dividendTestTicker(t, "X3"), Amount: 30, Currency: "RUB", CutOffDate: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)},
		}
		require.NoError(t, store.SaveDividends(ctx, moreDividends))

		result, err := store.GetBy(ctx, DividendFilter{Tickers: []string{dividendTestTicker(t, "X1"), dividendTestTicker(t, "X2"), dividendTestTicker(t, "X3")}, Limit: 2, Offset: 0})
		require.NoError(t, err)
		assert.Len(t, result, 2)
	})

	t.Run("no filter returns all", func(t *testing.T) {
		result, err := store.GetBy(ctx, DividendFilter{})
		require.NoError(t, err)
		found := make(map[string]bool, len(result))
		for _, dividend := range result {
			found[dividend.Ticker] = true
		}
		for _, ticker := range []string{dividendTestTicker(t, "D1"), dividendTestTicker(t, "D2"), dividendTestTicker(t, "D3"), dividendTestTicker(t, "X1"), dividendTestTicker(t, "X2"), dividendTestTicker(t, "X3")} {
			assert.True(t, found[ticker], "global query omitted test-owned dividend %s", ticker)
		}
	})
}
