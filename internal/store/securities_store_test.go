package store

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

type securityTestFixture struct {
	tradeCode          string
	supertype          string
	instrumentType     string
	instrumentCategory string
	fullName           string
}

func securityFixtures(t testing.TB) []securityTestFixture {
	t.Helper()
	fixtures := []securityTestFixture{
		{supertype: "stock", instrumentType: "share", instrumentCategory: "common", fullName: "Fixture Apple"},
		{supertype: "stock", instrumentType: "share", instrumentCategory: "preferred", fullName: "Fixture Microsoft"},
		{supertype: "stock", instrumentType: "share", instrumentCategory: "common", fullName: "Fixture Gazprom"},
		{supertype: "stock", instrumentType: "share", instrumentCategory: "common", fullName: "Fixture Sberbank"},
		{supertype: "futures", instrumentType: "futures", instrumentCategory: "index", fullName: "Fixture Brent"},
	}
	for i := range fixtures {
		fixtures[i].tradeCode = testFixtureTicker(t, fmt.Sprintf("S%d", i))
	}
	return fixtures
}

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

	fixtures := securityFixtures(t)
	for _, sec := range fixtures {
		_, err := db.Exec(`
            INSERT INTO securities (id, trade_code, isin, emitent_full_name, list_section, npp, supertype, instrument_type, instrument_category, registry_number, nominal, currency, issue_amount)
			VALUES (nextval('securities_id_seq'), $1, $2, $3, 'q', 1, $4, $5, $6, '1-00000000-A', 1, 'RUB', 1000000)
		`, sec.tradeCode, sec.tradeCode+"ISIN", sec.fullName, sec.supertype, sec.instrumentType, sec.instrumentCategory)
		require.NoError(t, err, "failed to insert owned test security %s", sec.tradeCode)
	}

	// Cleanup function
	cleanup := func() {
		for _, sec := range fixtures {
			if _, err := db.Exec("DELETE FROM public.securities WHERE trade_code = $1", sec.tradeCode); err != nil {
				t.Errorf("cleanup security %q: %v", sec.tradeCode, err)
			}
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	}

	return db, cleanup
}

func requireOwnSecurityFixtures(t *testing.T, got []*Security, fixtures []securityTestFixture, indices ...int) {
	t.Helper()
	found := make(map[string]bool, len(got))
	for _, sec := range got {
		found[sec.TradeCode] = true
	}
	for _, i := range indices {
		require.True(t, found[fixtures[i].tradeCode], "missing test-owned security %s", fixtures[i].tradeCode)
	}
}

// TestSecuritiesStore_FindBy_Supertype тестирует поиск по supertype
func TestSecuritiesStore_FindBy_Supertype(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()
	fixtures := securityFixtures(t)

	store := NewSecurities(db)
	ctx := context.Background()

	// Search by supertype = "stock"
	filter := SecurityFilter{
		Supertype: "stock",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	requireOwnSecurityFixtures(t, securities, fixtures, 0, 1, 2, 3)

	// Verify all returned securities have supertype = "stock"
	for _, sec := range securities {
		assert.Equal(t, "stock", sec.Supertype, "All securities should have supertype 'stock'")
	}
}

// TestSecuritiesStore_FindBy_TradeCode тестирует поиск по тикеру
func TestSecuritiesStore_FindBy_TradeCode(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()
	fixtures := securityFixtures(t)

	store := NewSecurities(db)
	ctx := context.Background()

	// Search by trade code
	filter := SecurityFilter{
		TradeCode: fixtures[0].tradeCode,
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	// Should find exactly 1 security
	require.Len(t, securities, 1, "Should find exactly 1 security")
	assert.Equal(t, fixtures[0].tradeCode, securities[0].TradeCode)
	assert.Equal(t, "stock", securities[0].Supertype)
}

// TestSecuritiesStore_FindBy_InstrumentCategory тестирует поиск по категории инструмента
func TestSecuritiesStore_FindBy_InstrumentCategory(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()
	fixtures := securityFixtures(t)

	store := NewSecurities(db)
	ctx := context.Background()

	// Search by instrument category
	filter := SecurityFilter{
		InstrumentCategory: "common",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	// Should find securities with common category
	requireOwnSecurityFixtures(t, securities, fixtures, 0, 2, 3)

	// Verify all returned securities have instrument_category = "common"
	for _, sec := range securities {
		assert.Equal(t, "common", sec.InstrumentCategory, "All securities should have instrument_category 'common'")
	}
}

// TestSecuritiesStore_FindBy_CombinedFilters тестирует поиск с несколькими фильтрами
func TestSecuritiesStore_FindBy_CombinedFilters(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()
	fixtures := securityFixtures(t)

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
	requireOwnSecurityFixtures(t, securities, fixtures, 0, 2, 3)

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
	fixtures := securityFixtures(t)

	store := NewSecurities(db)
	ctx := context.Background()

	// Search by all filters - should match exactly one
	filter := SecurityFilter{
		Supertype:          "stock",
		TradeCode:          fixtures[1].tradeCode,
		InstrumentCategory: "preferred",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	require.Len(t, securities, 1, "Should find exactly 1 security")
	assert.Equal(t, fixtures[1].tradeCode, securities[0].TradeCode)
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
		TradeCode: testFixtureTicker(t, "N"),
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	assert.Empty(t, securities, "Should find no securities")
}

// TestSecuritiesStore_FindBy_EmptyFilter тестирует поиск с пустым фильтром
func TestSecuritiesStore_FindBy_EmptyFilter(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()
	fixtures := securityFixtures(t)

	store := NewSecurities(db)
	ctx := context.Background()

	// Search with empty filter - should return all securities
	filter := SecurityFilter{}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	requireOwnSecurityFixtures(t, securities, fixtures, 0, 1, 2, 3, 4)
}

// TestSecuritiesStore_FindBy_Futures тестирует поиск фьючерсов
func TestSecuritiesStore_FindBy_Futures(t *testing.T) {
	db, cleanup := setupSecuritiesTestDB(t)
	defer cleanup()
	fixtures := securityFixtures(t)

	store := NewSecurities(db)
	ctx := context.Background()

	// Search for futures
	filter := SecurityFilter{
		Supertype: "futures",
	}
	securities, err := store.FindBy(ctx, filter)
	require.NoError(t, err, "FindBy should not return error")

	requireOwnSecurityFixtures(t, securities, fixtures, 4)

	// Find BRFUT specifically
	var found bool
	for _, sec := range securities {
		if sec.TradeCode == fixtures[4].tradeCode {
			found = true
			assert.Equal(t, "futures", sec.Supertype)
			assert.Equal(t, "futures", sec.InstrumentType)
			break
		}
	}
	assert.True(t, found, "Should find BRFUT futures")
}
