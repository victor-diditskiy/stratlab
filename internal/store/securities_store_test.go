package store

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

// Test fixtures for securities tests
var (
	testSecurities = []struct {
		id                 int64
		tradeCode          string
		supertype          string
		instrumentType     string
		instrumentCategory string
		fullName           string
	}{
		{id: 301, tradeCode: "AAPL", supertype: "stock", instrumentType: "share", instrumentCategory: "common", fullName: "Apple Inc."},
		{id: 302, tradeCode: "MSFT", supertype: "stock", instrumentType: "share", instrumentCategory: "preferred", fullName: "Microsoft Corp."},
		{id: 303, tradeCode: "GAZP", supertype: "stock", instrumentType: "share", instrumentCategory: "common", fullName: "Gazprom"},
		{id: 304, tradeCode: "SBER", supertype: "stock", instrumentType: "share", instrumentCategory: "common", fullName: "Sberbank"},
		{id: 305, tradeCode: "BRFUT", supertype: "futures", instrumentType: "futures", instrumentCategory: "index", fullName: "Brent Futures"},
	}
)

func setupSecuritiesTestDB(t *testing.T) (*sql.DB, func()) {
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
	for _, sec := range testSecurities {
		_, err := db.Exec(`
            INSERT INTO securities (id, trade_code, isin, emitent_full_name, list_section, npp, supertype, instrument_type, instrument_category, registry_number, nominal, currency, issue_amount)
            VALUES ($1, $2, $3, $4, 'q', 1, $5, $6, $7, '1-00000000-A', 1, 'RUB', 1000000)
            ON CONFLICT (trade_code) DO UPDATE SET
                isin = EXCLUDED.isin,
                emitent_full_name = EXCLUDED.emitent_full_name,
                supertype = EXCLUDED.supertype,
                instrument_type = EXCLUDED.instrument_type,
                instrument_category = EXCLUDED.instrument_category
        `, sec.id, sec.tradeCode, sec.tradeCode+"ISIN", sec.fullName, sec.supertype, sec.instrumentType, sec.instrumentCategory)
		if err != nil {
			t.Logf("Failed to insert test security %s: %v", sec.tradeCode, err)
		}
	}

	// Cleanup function
	cleanup := func() {
		_, _ = db.Exec("DELETE FROM public.securities WHERE id IN (301, 302, 303, 304, 305)")
		db.Close()
	}

	return db, cleanup
}

// TestSecuritiesStore_FindBy_Supertype тестирует поиск по supertype
func TestSecuritiesStore_FindBy_Supertype(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()

	store := NewSecurities(db)
	ctx := context.Background()

	// Search by supertype = "stock"
	filter := SecurityFilter{
		Supertype: "stock",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	// Should find 4 stocks (AAPL, MSFT, GAZP, SBER)
	assert.GreaterOrEqual(t, len(securities), 4, "Should find at least 4 stocks")

	// Verify all returned securities have supertype = "stock"
	for _, sec := range securities {
		assert.Equal(t, "stock", sec.Supertype, "All securities should have supertype 'stock'")
	}
}

// TestSecuritiesStore_FindBy_TradeCode тестирует поиск по тикеру
func TestSecuritiesStore_FindBy_TradeCode(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()

	store := NewSecurities(db)
	ctx := context.Background()

	// Search by trade code
	filter := SecurityFilter{
		TradeCode: "AAPL",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	// Should find exactly 1 security
	require.Len(t, securities, 1, "Should find exactly 1 security")
	assert.Equal(t, "AAPL", securities[0].TradeCode)
	assert.Equal(t, "stock", securities[0].Supertype)
}

// TestSecuritiesStore_FindBy_InstrumentCategory тестирует поиск по категории инструмента
func TestSecuritiesStore_FindBy_InstrumentCategory(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()

	store := NewSecurities(db)
	ctx := context.Background()

	// Search by instrument category
	filter := SecurityFilter{
		InstrumentCategory: "common",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	// Should find securities with common category
	assert.GreaterOrEqual(t, len(securities), 3, "Should find at least 3 securities with common category")

	// Verify all returned securities have instrument_category = "common"
	for _, sec := range securities {
		assert.Equal(t, "common", sec.InstrumentCategory, "All securities should have instrument_category 'common'")
	}
}

// TestSecuritiesStore_FindBy_CombinedFilters тестирует поиск с несколькими фильтрами
func TestSecuritiesStore_FindBy_CombinedFilters(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()

	store := NewSecurities(db)
	ctx := context.Background()

	// Search by supertype and instrument category
	filter := SecurityFilter{
		Supertype:          "stock",
		InstrumentCategory: "common",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	// Should find stocks with common category
	assert.GreaterOrEqual(t, len(securities), 3, "Should find at least 3 stocks with common category")

	// Verify all returned securities match both filters
	for _, sec := range securities {
		assert.Equal(t, "stock", sec.Supertype)
		assert.Equal(t, "common", sec.InstrumentCategory)
	}
}

// TestSecuritiesStore_FindBy_AllFilters тестирует поиск со всеми фильтрами
func TestSecuritiesStore_FindBy_AllFilters(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()

	store := NewSecurities(db)
	ctx := context.Background()

	// Search by all filters - should match exactly one
	filter := SecurityFilter{
		Supertype:          "stock",
		TradeCode:          "MSFT",
		InstrumentCategory: "preferred",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	require.Len(t, securities, 1, "Should find exactly 1 security")
	assert.Equal(t, "MSFT", securities[0].TradeCode)
	assert.Equal(t, "stock", securities[0].Supertype)
	assert.Equal(t, "share", securities[0].InstrumentType)
}

// TestSecuritiesStore_FindBy_NoResults тестирует поиск без результатов
func TestSecuritiesStore_FindBy_NoResults(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()

	store := NewSecurities(db)
	ctx := context.Background()

	// Search for non-existent ticker
	filter := SecurityFilter{
		TradeCode: "NONEXISTENT",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	assert.Empty(t, securities, "Should find no securities")
}

// TestSecuritiesStore_FindBy_EmptyFilter тестирует поиск с пустым фильтром
func TestSecuritiesStore_FindBy_EmptyFilter(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()

	store := NewSecurities(db)
	ctx := context.Background()

	// Search with empty filter - should return all securities
	filter := SecurityFilter{}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	// Should return at least our test securities
	assert.GreaterOrEqual(t, len(securities), 5, "Should find at least 5 securities")
}

// TestSecuritiesStore_FindBy_Futures тестирует поиск фьючерсов
func TestSecuritiesStore_FindBy_Futures(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()

	store := NewSecurities(db)
	ctx := context.Background()

	// Search for futures
	filter := SecurityFilter{
		Supertype: "futures",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	// Should find BRFUT
	require.GreaterOrEqual(t, len(securities), 1, "Should find at least 1 futures")

	// Find BRFUT specifically
	var found bool
	for _, sec := range securities {
		if sec.TradeCode == "BRFUT" {
			found = true
			assert.Equal(t, "futures", sec.Supertype)
			assert.Equal(t, "futures", sec.InstrumentType)
			break
		}
	}
	assert.True(t, found, "Should find BRFUT futures")
}
