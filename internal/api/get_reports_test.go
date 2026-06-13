package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func TestGetReports_Functional(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	// Подготовка БД
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	// Проверяем наличие таблиц для меток
	var tableCount int
	err = db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'execution_label_bindings'").Scan(&tableCount)
	if err != nil || tableCount == 0 {
		t.Skip("execution_label_bindings table does not exist, run migrations")
	}

	st := store.NewStore(db)
	ctx := context.Background()

	// Создаем execution с уникальным idempotency key
	idempotencyKey := "test_reports_" + time.Now().Format("20060102150405")
	exec := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: idempotencyKey,
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := st.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Сохраняем отчет
	reportData := &store.GeneralReportData{
		TotalProfit: 10000,
		DealCount:   10,
	}
	err = st.Reports.SaveGeneralReport(ctx, createdExec.ID, reportData)
	require.NoError(t, err)

	// Запускаем сервер
	ln := findFreePort(t)
	reportStore := st.Reports
	server := NewServer(nil, nil, reportStore, nil)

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

	t.Run("returns 200 with empty list when no filters", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, len(result.Reports), 1)
	})

	t.Run("filters by execution_id", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?execution_id=" + createdExec.ID)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result GetReportsResponse

		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Len(t, result.Reports, 1)
		assert.Equal(t, createdExec.ID, result.Reports[0].ExecutionID)
	})

	t.Run("filters by limit", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?limit=1")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Len(t, result.Reports, 1)
	})

	// Создаем метки и привязываем к execution
	labelStore := store.NewExecutionLabelStore(db)

	// Создаем метку "keep_period"
	labelKeepPeriod, err := labelStore.GetOrCreateLabel(ctx, "keep_period")
	require.NoError(t, err)

	// Создаем значение метки
	labelValue, err := labelStore.GetOrCreateLabelValue(ctx, labelKeepPeriod.ID, "90")
	require.NoError(t, err)

	// Привязываем метку к execution
	err = labelStore.BindLabelValue(ctx, createdExec.ID, labelValue.ID)
	require.NoError(t, err)

	t.Run("filters by label name", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?labels=keep_period")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode == http.StatusOK {
			var result GetReportsResponse
			err = json.NewDecoder(resp.Body).Decode(&result)
			require.NoError(t, err)

			assert.Len(t, result.Reports, 1)
		} else {
			b, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			t.Fatal(string(b))
		}
	})

	t.Run("filters by label name and value", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?label_values=keep_period:90")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode == http.StatusOK {
			var result GetReportsResponse
			err = json.NewDecoder(resp.Body).Decode(&result)
			require.NoError(t, err)

			assert.Len(t, result.Reports, 1)
		} else {
			b, err := io.ReadAll(resp.Body)
			require.NoError(t, err)
			t.Fatal(string(b))
		}
	})

	t.Run("filters by label name returns empty when not matching", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?labels=nonexistent")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Len(t, result.Reports, 0)
	})

	// Очистка меток
	_, _ = db.Exec("DELETE FROM execution_label_bindings WHERE execution_id = $1", createdExec.ID)
	_, _ = db.Exec("DELETE FROM execution_label_values WHERE id = $1", labelValue.ID)
	_, _ = db.Exec("DELETE FROM execution_labels WHERE id = $1", labelKeepPeriod.ID)
	// Очистка отчета и execution
	_, _ = db.Exec("DELETE FROM reports WHERE execution_id = $1", createdExec.ID)
	_, _ = db.Exec("DELETE FROM trading_system_executions WHERE id = $1", createdExec.ID)
}
