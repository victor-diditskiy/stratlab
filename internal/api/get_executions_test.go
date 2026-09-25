package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func setupTestDB(t *testing.T) (*sql.DB, func()) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	cleanup := func() {
		_, _ = db.Exec("DELETE FROM reports_general")
		_, _ = db.Exec("DELETE FROM trading_system_executions")
		db.Close()
	}

	return db, cleanup
}

func TestGetExecutions_Functional(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	s := store.NewStore(db)
	execStore := s.Executions

	// Создаём тестовый execution
	ctx := context.Background()
	testExec := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: fmt.Sprintf("test_api_key_%d", time.Now().UnixNano()),
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		TotalDeals:     10,
		ProfitRel:      0.15,
	}

	created, err := execStore.CreateExecution(ctx, testExec)
	require.NoError(t, err, "Failed to create execution")
	require.NotEmpty(t, created.ID)

	// Запускаем HTTP сервер
	ln := findFreePort(t)
	server := NewServer(execStore, nil, nil, nil, nil)

	httpServer := &http.Server{
		Addr:    ln,
		Handler: server,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			t.Logf("server error: %v", err)
		}
	}()
	defer httpServer.Close()

	time.Sleep(50 * time.Millisecond)

	baseURL := "http://" + ln + "/api/v1/executions"

	t.Run("returns execution by id", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?id=" + created.ID)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var result GetExecutionsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		require.Len(t, result.Executions, 1)
		assert.Equal(t, created.ID, result.Executions[0].ID)
		assert.Equal(t, "Momentum", result.Executions[0].TSName)
	})

	t.Run("returns execution by idempotencyKey", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?idempotencyKey=" + created.IdempotencyKey)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)

		var result GetExecutionsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		require.Len(t, result.Executions, 1)
		assert.Equal(t, created.ID, result.Executions[0].ID)
	})

	t.Run("returns 404 when not found", func(t *testing.T) {
		// Используем валидный UUID, который точно не существует
		resp, err := http.Get(baseURL + "?id=00000000-0000-0000-0000-000000000000")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("returns 400 when no params", func(t *testing.T) {
		resp, err := http.Get(baseURL)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}
