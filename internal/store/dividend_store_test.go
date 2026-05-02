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

func setupDividendTestDB(t *testing.T) (*sql.DB, func()) {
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
