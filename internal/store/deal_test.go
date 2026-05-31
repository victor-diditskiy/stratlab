package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupDealTestDB(t *testing.T) (*sql.DB, func()) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	// Create execution for deals
	_, err = db.Exec(`
		INSERT INTO trading_system_executions (ts_name, idempotency_key, from_date, to_date, status)
		VALUES ('Momentum', 'deal_test_key', '2024-01-01', '2024-12-31', 'running')
		ON CONFLICT (idempotency_key) DO NOTHING
	`)
	require.NoError(t, err, "Failed to insert test execution")

	// Get execution ID
	var execID string
	err = db.QueryRow("SELECT id FROM trading_system_executions WHERE idempotency_key = 'deal_test_key'").Scan(&execID)
	require.NoError(t, err, "Failed to get execution ID")

	cleanup := func() {
		_, err := db.Exec("DELETE FROM deals WHERE execution_id = $1", execID)
		if err != nil {
			t.Logf("Warning: Failed to delete deals: %v", err)
		}
		_, err = db.Exec("DELETE FROM trading_system_executions WHERE idempotency_key = 'deal_test_key'")
		if err != nil {
			t.Logf("Warning: Failed to delete execution: %v", err)
		}
		db.Close()
	}

	db.Exec("DELETE FROM deals WHERE execution_id = $1", execID) // Clean before test

	return db, cleanup
}

func TestStore_SaveDeals(t *testing.T) {
	db, cleanup := setupDealTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Get execution ID
	var execID string
	err := db.QueryRow("SELECT id FROM trading_system_executions WHERE idempotency_key = 'deal_test_key'").Scan(&execID)
	require.NoError(t, err)

	dailyMFE, _ := json.Marshal([]float64{1.0, 2.0, 3.0})
	dailyMAE, _ := json.Marshal([]float64{-0.5, -1.0, -0.8})

	deals := []*Deal{
		{
			ExecutionID:      execID,
			Ticker:           "SBER",
			DealType:         "long",
			InDate:           "2024-01-15T10:00:00Z",
			OutDate:          "2024-01-20T18:00:00Z",
			InPriceCandleID:  1,
			OutPriceCandleID: 2,
			Size:             100,
			Commission:       10.0,
			ProfitSingle:     5.0,
			Profit:           500.0,
			ProfitRel:        5.5,
			MFE:              600.0,
			MFESingle:        6.0,
			MFERel:           6.6,
			MFEDate:          "2024-01-18T10:00:00Z",
			MAE:              -100.0,
			MAESingle:        -1.0,
			MAERel:           -1.1,
			MAEDate:          "2024-01-16T10:00:00Z",
			DailyMFE:         dailyMFE,
			DailyMAE:         dailyMAE,
			Slippage:         5.0,
			SlippageRel:      0.05,
			SlippageIn:       2.0,
			SlippageOut:      3.0,
		},
		{
			ExecutionID:      execID,
			Ticker:           "GAZP",
			DealType:         "short",
			InDate:           "2024-02-10T10:00:00Z",
			OutDate:          "2024-02-15T18:00:00Z",
			InPriceCandleID:  3,
			OutPriceCandleID: 4,
			Size:             50,
			Commission:       5.0,
			ProfitSingle:     -2.0,
			Profit:           -100.0,
			ProfitRel:        -2.2,
			MFE:              50.0,
			MFESingle:        1.0,
			MFERel:           1.1,
			MAE:              -150.0,
			MAESingle:        -3.0,
			MAERel:           -3.3,
			DailyMFE:         dailyMFE,
			DailyMAE:         dailyMAE,
			Slippage:         2.0,
			SlippageRel:      0.02,
			SlippageIn:       1.0,
			SlippageOut:      1.0,
		},
	}

	err = store.SaveDeals(ctx, deals)
	require.NoError(t, err, "Failed to save deals")

	// Verify
	savedDeals, err := store.FindBy(ctx, DealFilter{ExecutionID: execID})
	require.NoError(t, err)
	assert.Len(t, savedDeals, 2)
	assert.Equal(t, "SBER", savedDeals[0].Ticker)
	assert.Equal(t, "GAZP", savedDeals[1].Ticker)
}

func TestStore_SaveDeals_Empty(t *testing.T) {
	db, cleanup := setupDealTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Save empty slice - should not error
	err := store.SaveDeals(ctx, []*Deal{})
	require.NoError(t, err)
}

func TestStore_FindBy_EmptyFilter(t *testing.T) {
	db, cleanup := setupDealTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Get execution ID
	var execID string
	err := db.QueryRow("SELECT id FROM trading_system_executions WHERE idempotency_key = 'deal_test_key'").Scan(&execID)
	require.NoError(t, err)

	// Get deals for non-existent execution
	deals, err := store.FindBy(ctx, DealFilter{ExecutionID: "00000000-0000-0000-0000-000000000000"})
	require.NoError(t, err)
	assert.Len(t, deals, 0)
}

func TestStore_FindBy_TickerFilter(t *testing.T) {
	db, cleanup := setupDealTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Get execution ID
	var execID string
	err := db.QueryRow("SELECT id FROM trading_system_executions WHERE idempotency_key = 'deal_test_key'").Scan(&execID)
	require.NoError(t, err)

	// Filter by ticker SBER
	deals, err := store.FindBy(ctx, DealFilter{
		ExecutionID: execID,
		Ticker:      "SBER",
	})
	require.NoError(t, err)
	assert.Len(t, deals, 1)
	assert.Equal(t, "SBER", deals[0].Ticker)
}

func TestStore_FindBy_DealTypeFilter(t *testing.T) {
	db, cleanup := setupDealTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Get execution ID
	var execID string
	err := db.QueryRow("SELECT id FROM trading_system_executions WHERE idempotency_key = 'deal_test_key'").Scan(&execID)
	require.NoError(t, err)

	// Filter by deal_type = long
	deals, err := store.FindBy(ctx, DealFilter{
		ExecutionID: execID,
		DealType:    "long",
	})
	require.NoError(t, err)
	assert.Len(t, deals, 1)
	assert.Equal(t, "long", deals[0].DealType)
}

func TestStore_FindBy_MultipleFilters(t *testing.T) {
	db, cleanup := setupDealTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Get execution ID
	var execID string
	err := db.QueryRow("SELECT id FROM trading_system_executions WHERE idempotency_key = 'deal_test_key'").Scan(&execID)
	require.NoError(t, err)

	// Filter by ticker and deal_type
	deals, err := store.FindBy(ctx, DealFilter{
		ExecutionID: execID,
		Ticker:      "SBER",
		DealType:    "long",
	})
	require.NoError(t, err)
	assert.Len(t, deals, 1)
	assert.Equal(t, "SBER", deals[0].Ticker)
	assert.Equal(t, "long", deals[0].DealType)
}