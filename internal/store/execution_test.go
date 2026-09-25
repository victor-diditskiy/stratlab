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

func setupExecutionTestDB(t *testing.T) (*sql.DB, func()) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	cleanup := func() {
		_, err := db.Exec("DELETE FROM trading_system_executions")
		if err != nil {
			t.Logf("Warning: Failed to delete executions: %v", err)
		}
		db.Close()
	}

	return db, cleanup
}

func TestStore_CreateExecution(t *testing.T) {
	db, cleanup := setupExecutionTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_key_001",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		TotalDeals:     0,
		ProfitRel:      0,
	}

	created, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err, "Failed to create execution")
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, "Momentum", created.TSName)
}

func TestStore_GetExecutionByIdempotencyKey(t *testing.T) {
	db, cleanup := setupExecutionTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_key_002",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	_, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Get by key
	found, err := store.Executions.GetExecutionByIdempotencyKey(ctx, exec.TSName, "test_key_002")
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, "Momentum", found.TSName)

	// Get non-existent
	notFound, err := store.Executions.GetExecutionByIdempotencyKey(ctx, found.TSName, "non_existent_key")
	require.NoError(t, err)
	assert.Nil(t, notFound)
}

func TestStore_UpdateExecution(t *testing.T) {
	db, cleanup := setupExecutionTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Create execution
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_key_003",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	created, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Update execution
	created.TotalDeals = 10
	created.ProfitRel = 15.5

	err = store.Executions.UpdateExecution(ctx, created)
	require.NoError(t, err)

	// Verify update
	updated, err := store.Executions.GetExecutionByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, 10, updated.TotalDeals)
	assert.Equal(t, 15.5, updated.ProfitRel)
}

func TestStore_GetExecutionByID(t *testing.T) {
	db, cleanup := setupExecutionTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Create execution
	exec := &TradingSystemExecution{
		TSName:         "DivFarming",
		IdempotencyKey: "test_key_004",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	created, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Get by ID
	found, err := store.Executions.GetExecutionByID(ctx, created.ID)
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, "DivFarming", found.TSName)
}
