package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func setupDealTestDB(t *testing.T) (*sql.DB, func()) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	// Insert test securities (required for foreign key)
	_, err = db.Exec(`
		INSERT INTO securities (id, trade_code, emitent_full_name, currency)
		VALUES (nextval('securities_id_seq'), 'SBER', 'SBER Bank', 'RUB'),
		       (nextval('securities_id_seq'), 'GAZP', 'Gazprom', 'RUB')
		ON CONFLICT (trade_code) DO NOTHING
	`)
	require.NoError(t, err, "Failed to insert test securities")

	// Create execution for deals
	_, err = db.Exec(`
		INSERT INTO trading_system_executions (ts_name, idempotency_key, from_date, to_date)
		VALUES ('Momentum', 'deal_test_key', '2024-01-01', '2024-12-31')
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
		_, err = db.Exec("DELETE FROM securities WHERE trade_code IN ('SBER', 'GAZP')")
		if err != nil {
			t.Logf("Warning: Failed to delete securities: %v", err)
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

	inDate1, _ := time.Parse(time.RFC3339, "2024-01-15T10:00:00Z")
	outDate1, _ := time.Parse(time.RFC3339, "2024-01-20T18:00:00Z")
	mfeDate1, _ := time.Parse(time.RFC3339, "2024-01-18T10:00:00Z")
	maeDate1, _ := time.Parse(time.RFC3339, "2024-01-16T10:00:00Z")

	inDate2, _ := time.Parse(time.RFC3339, "2024-02-10T10:00:00Z")
	outDate2, _ := time.Parse(time.RFC3339, "2024-02-15T18:00:00Z")
	mfeDate2, _ := time.Parse(time.RFC3339, "2024-02-12T10:00:00Z")
	maeDate2, _ := time.Parse(time.RFC3339, "2024-02-11T10:00:00Z")

	deals := []*Deal{
		{
			ExecutionID:    execID,
			Ticker:         "SBER",
			DealType:       DealTypeLong,
			InDate:         inDate1,
			OutDate:        outDate1,
			Size:           100,
			Commission:     10.0,
			ProfitSingle:   5.0,
			Profit:         500.0,
			ProfitRel:      5.5,
			MFE:            600.0,
			MFESingle:      6.0,
			MFERel:         6.6,
			MFEDate:        mfeDate1,
			MAE:            -100.0,
			MAESingle:      -1.0,
			MAERel:         -1.1,
			MAEDate:        maeDate1,
			DailyMFE:       []float64{1.0, 2.0, 3.0},
			DailyMAE:       []float64{-0.5, -1.0, -0.8},
			Slippage:       5.0,
			SlippageRel:    0.05,
			SlippageIn:     2.0,
			SlippageInRel:  0.02,
			SlippageOut:    3.0,
			SlippageOutRel: 0.03,
			Metadata: json.RawMessage(`{
				"signal_at":"2026-10-02T14:00:00Z",
				"start_window_sma":100.25,
				"end_window_sma":101.5,
				"koef":0.0124688279,
				"sma_sample_count":{"start_window":5,"end_window":4}
			}`),
		},
		{
			ExecutionID:    execID,
			Ticker:         "GAZP",
			DealType:       DealTypeShort,
			InDate:         inDate2,
			OutDate:        outDate2,
			Size:           50,
			Commission:     5.0,
			ProfitSingle:   -2.0,
			Profit:         -100.0,
			ProfitRel:      -2.2,
			MFE:            50.0,
			MFESingle:      1.0,
			MFERel:         1.1,
			MFEDate:        mfeDate2,
			MAE:            -150.0,
			MAESingle:      -3.0,
			MAERel:         -3.3,
			MAEDate:        maeDate2,
			DailyMFE:       []float64{1.0, 2.0, 3.0},
			DailyMAE:       []float64{-0.5, -1.0, -0.8},
			Slippage:       2.0,
			SlippageRel:    0.02,
			SlippageIn:     1.0,
			SlippageInRel:  0.01,
			SlippageOut:    1.0,
			SlippageOutRel: 0.01,
		},
	}

	err = store.Deals.SaveDeals(ctx, deals)
	require.NoError(t, err, "Failed to save deals")

	// Verify
	savedDeals, err := store.Deals.FindBy(ctx, DealFilter{ExecutionID: execID})
	require.NoError(t, err)
	assert.Len(t, savedDeals, 2)
	assert.Equal(t, "SBER", savedDeals[0].Ticker)
	assert.Equal(t, "GAZP", savedDeals[1].Ticker)
	assert.JSONEq(t, string(deals[0].Metadata), string(savedDeals[0].Metadata))
	assert.JSONEq(t, `{}`, string(savedDeals[1].Metadata))
	assert.NotEqual(t, string(savedDeals[0].Metadata), string(savedDeals[1].Metadata))
}

func TestStore_SaveDeals_TransactionRollback(t *testing.T) {
	db, cleanup := setupDealTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	var execID string
	err := db.QueryRow("SELECT id FROM trading_system_executions WHERE idempotency_key = 'deal_test_key'").Scan(&execID)
	require.NoError(t, err)

	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)

	metadata := json.RawMessage(`{"signal_at":"2026-10-02T14:00:00Z","sma_sample_count":{"start_window":5,"end_window":5}}`)
	err = store.Deals.SaveDeals(WithTx(ctx, tx), []*Deal{
		{
			ExecutionID: execID,
			Ticker:      "SBER",
			DealType:    DealTypeLong,
			InDate:      time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC),
			OutDate:     time.Date(2024, 3, 2, 10, 0, 0, 0, time.UTC),
			Size:        1,
			Metadata:    metadata,
		},
	})
	require.NoError(t, err)
	require.NoError(t, tx.Rollback())

	savedDeals, err := store.Deals.FindBy(ctx, DealFilter{ExecutionID: execID})
	require.NoError(t, err)
	assert.Empty(t, savedDeals)
}

func TestStore_SaveDeals_Empty(t *testing.T) {
	db, cleanup := setupDealTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Save empty slice - should not error
	err := store.Deals.SaveDeals(ctx, []*Deal{})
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
	deals, err := store.Deals.FindBy(ctx, DealFilter{ExecutionID: "00000000-0000-0000-0000-000000000000"})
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

	// Insert test securities
	_, err = db.Exec(`
		INSERT INTO securities (id, trade_code, emitent_full_name, currency)
		VALUES (nextval('securities_id_seq'), 'SBER', 'SBER Bank', 'RUB')
		ON CONFLICT (trade_code) DO NOTHING
	`)
	require.NoError(t, err)

	// Save test deal
	inDate, _ := time.Parse(time.RFC3339, "2024-01-15T10:00:00Z")
	outDate, _ := time.Parse(time.RFC3339, "2024-01-20T18:00:00Z")
	dealsToSave := []*Deal{
		{
			ExecutionID: execID,
			Ticker:      "SBER",
			DealType:    DealTypeLong,
			InDate:      inDate,
			OutDate:     outDate,
			Size:        100,
		},
	}
	err = store.Deals.SaveDeals(ctx, dealsToSave)
	require.NoError(t, err)

	// Filter by ticker SBER
	deals, err := store.Deals.FindBy(ctx, DealFilter{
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

	// Insert test securities
	_, err = db.Exec(`
		INSERT INTO securities (id, trade_code, emitent_full_name, currency)
		VALUES (nextval('securities_id_seq'), 'SBER', 'SBER Bank', 'RUB')
		ON CONFLICT (trade_code) DO NOTHING
	`)
	require.NoError(t, err)

	// Save test deal
	inDate, _ := time.Parse(time.RFC3339, "2024-01-15T10:00:00Z")
	outDate, _ := time.Parse(time.RFC3339, "2024-01-20T18:00:00Z")
	dealsToSave := []*Deal{
		{
			ExecutionID: execID,
			Ticker:      "SBER",
			DealType:    DealTypeLong,
			InDate:      inDate,
			OutDate:     outDate,
			Size:        100,
		},
	}
	err = store.Deals.SaveDeals(ctx, dealsToSave)
	require.NoError(t, err)

	// Filter by deal_type = long
	deals, err := store.Deals.FindBy(ctx, DealFilter{
		ExecutionID: execID,
		DealType:    "long",
	})
	require.NoError(t, err)
	assert.Len(t, deals, 1)
	assert.Equal(t, DealTypeLong, deals[0].DealType)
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

	// Insert test securities
	_, err = db.Exec(`
		INSERT INTO securities (id, trade_code, emitent_full_name, currency)
		VALUES (nextval('securities_id_seq'), 'SBER', 'SBER Bank', 'RUB')
		ON CONFLICT (trade_code) DO NOTHING
	`)
	require.NoError(t, err)

	// Save test deal
	inDate, _ := time.Parse(time.RFC3339, "2024-01-15T10:00:00Z")
	outDate, _ := time.Parse(time.RFC3339, "2024-01-20T18:00:00Z")
	dealsToSave := []*Deal{
		{
			ExecutionID: execID,
			Ticker:      "SBER",
			DealType:    DealTypeLong,
			InDate:      inDate,
			OutDate:     outDate,
			Size:        100,
		},
	}
	err = store.Deals.SaveDeals(ctx, dealsToSave)
	require.NoError(t, err)

	// Filter by ticker and deal_type
	deals, err := store.Deals.FindBy(ctx, DealFilter{
		ExecutionID: execID,
		Ticker:      "SBER",
		DealType:    "long",
	})
	require.NoError(t, err)
	assert.Len(t, deals, 1)
	assert.Equal(t, "SBER", deals[0].Ticker)
	assert.Equal(t, DealTypeLong, deals[0].DealType)
}
