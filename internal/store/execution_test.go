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
	prefix := testFixturePrefix(t)

	cleanup := func() {
		if _, err := db.Exec("DELETE FROM trading_system_executions WHERE idempotency_key LIKE $1", prefix+"%"); err != nil {
			t.Errorf("cleanup test executions: %v", err)
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	}

	return db, cleanup
}

func TestStore_CreateExecution(t *testing.T) {
	db, cleanup := setupExecutionTestDB(t)
	defer cleanup()

	execs := NewExecutionStore(db)
	ctx := context.Background()

	profitRel := 0.0
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_001",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		TotalDeals:     0,
		ProfitRel:      &profitRel,
	}

	created, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err, "Failed to create execution")
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, "Momentum", created.TSName)
}

func TestStore_GetExecutionByIdempotencyKey(t *testing.T) {
	db, cleanup := setupExecutionTestDB(t)
	defer cleanup()

	execs := NewExecutionStore(db)
	ctx := context.Background()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_002",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	_, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Get by key
	found, err := execs.GetExecutionByIdempotencyKey(ctx, exec.TSName, exec.IdempotencyKey)
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, "Momentum", found.TSName)

	// Get non-existent
	notFound, err := execs.GetExecutionByIdempotencyKey(ctx, found.TSName, "non_existent_key")
	require.NoError(t, err)
	assert.Nil(t, notFound)
}

func TestStore_UpdateExecution(t *testing.T) {
	db, cleanup := setupExecutionTestDB(t)
	defer cleanup()

	execs := NewExecutionStore(db)
	ctx := context.Background()

	// Create execution
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_003",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	created, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Update execution
	created.TotalDeals = 10
	profitRel := 15.5
	created.ProfitRel = &profitRel

	err = execs.UpdateExecution(ctx, created)
	require.NoError(t, err)

	// Verify update
	updated, err := execs.GetExecutionByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, 10, updated.TotalDeals)
	require.NotNil(t, updated.ProfitRel)
	assert.Equal(t, 15.5, *updated.ProfitRel)
}

func TestStore_GetExecutionByID(t *testing.T) {
	db, cleanup := setupExecutionTestDB(t)
	defer cleanup()

	execs := NewExecutionStore(db)
	ctx := context.Background()

	// Create execution
	exec := &TradingSystemExecution{
		TSName:         "DivFarming",
		IdempotencyKey: testFixturePrefix(t) + "_004",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	created, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Get by ID
	found, err := execs.GetExecutionByID(ctx, created.ID)
	require.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, "DivFarming", found.TSName)
}
