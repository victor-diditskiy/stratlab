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
	reportData, _ := json.Marshal(store.GeneralReportData{
		TotalProfit: 10000,
		DealCount:   10,
	})
	err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: createdExec.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        reportData,
		})
	require.NoError(t, err)

	// Запускаем сервер
	ln := findFreePort(t)
	reportStore := st.Reports
	labelStore := store.NewExecutionLabelStore(db)
	server := NewServer(nil, labelStore, reportStore, nil, nil)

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
	labelStore = store.NewExecutionLabelStore(db)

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

// TestGetReports_ByTSName тестирует фильтрацию отчетов по названию торговой системы
func TestGetReports_ByTSName(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	st := store.NewStore(db)
	ctx := context.Background()

	// Создаем executions с разными TSName
	exec1 := &store.TradingSystemExecution{
		TSName:         "FutureSimple",
		IdempotencyKey: "test_tsname_" + time.Now().Format("20060102150405"),
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec1, err := st.Executions.CreateExecution(ctx, exec1)
	require.NoError(t, err)

	reportData, _ := json.Marshal(store.GeneralReportData{
		TotalProfit: 10000,
		DealCount:   10,
	})
	err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: createdExec1.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        reportData,
		})
	require.NoError(t, err)

	// Создаем второй execution с другим TSName
	exec2 := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_tsname_momentum_" + time.Now().Format("20060102150405"),
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec2, err := st.Executions.CreateExecution(ctx, exec2)
	require.NoError(t, err)

	reportData2, _ := json.Marshal(store.GeneralReportData{TotalProfit: 10000, DealCount: 10})
		err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: createdExec2.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        reportData2,
		})
	require.NoError(t, err)

	// Запускаем сервер
	ln := findFreePort(t)
	reportStore := st.Reports
	labelStore := store.NewExecutionLabelStore(db)
	server := NewServer(nil, labelStore, reportStore, nil, nil)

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

	t.Run("filters by ts_name", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?ts_name=FutureSimple")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, len(result.Reports), 1)
		for _, r := range result.Reports {
			assert.Equal(t, "FutureSimple", r.TSName)
		}
	})

	t.Run("filters by ts_name returns empty when not matching", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?ts_name=NonExistentTS")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Len(t, result.Reports, 0)
	})

	// Очистка
	_, _ = db.Exec("DELETE FROM reports WHERE execution_id IN ($1, $2)", createdExec1.ID, createdExec2.ID)
	_, _ = db.Exec("DELETE FROM trading_system_executions WHERE id IN ($1, $2)", createdExec1.ID, createdExec2.ID)
}

// TestGetReports_LabelsANDLogic тестирует логику AND для фильтрации по меткам
func TestGetReports_LabelsANDLogic(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	st := store.NewStore(db)
	ctx := context.Background()
	labelStore := store.NewExecutionLabelStore(db)

	// Создаем два execution с разными наборами меток
	exec1 := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_and_labels_" + time.Now().Format("20060102150405") + "_1",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	exec1, err = st.Executions.CreateExecution(ctx, exec1)
	require.NoError(t, err)

	exec2 := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_and_labels_" + time.Now().Format("20060102150405") + "_2",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	exec2, err = st.Executions.CreateExecution(ctx, exec2)
	require.NoError(t, err)

	// Создаем метки keep_period и allocation
	labelKeepPeriod, err := labelStore.GetOrCreateLabel(ctx, "keep_period")
	require.NoError(t, err)
	labelAllocation, err := labelStore.GetOrCreateLabel(ctx, "allocation")
	require.NoError(t, err)

	// Привязываем обе метки к exec1
	lv1, err := labelStore.GetOrCreateLabelValue(ctx, labelKeepPeriod.ID, "90")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec1.ID, lv1.ID)
	require.NoError(t, err)

	lv2, err := labelStore.GetOrCreateLabelValue(ctx, labelAllocation.ID, "50")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec1.ID, lv2.ID)
	require.NoError(t, err)

	// Привязываем только keep_period к exec2
	lv3, err := labelStore.GetOrCreateLabelValue(ctx, labelKeepPeriod.ID, "180")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec2.ID, lv3.ID)
	require.NoError(t, err)

	// Сохраняем отчеты
	rd1, _ := json.Marshal(store.GeneralReportData{TotalProfit: 1000})
		err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: exec1.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        rd1,
		})
	require.NoError(t, err)
	rd2, _ := json.Marshal(store.GeneralReportData{TotalProfit: 2000})
		err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: exec2.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        rd2,
		})
	require.NoError(t, err)

	// Запускаем сервер
	ln := findFreePort(t)
	server := NewServer(nil, labelStore, st.Reports, nil, nil)
	httpServer := &http.Server{Addr: ln, Handler: server}
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			t.Logf("server error: %v", err)
		}
	}()
	defer httpServer.Close()
	time.Sleep(50 * time.Millisecond)

	t.Run("labels AND - обе метки", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?labels=keep_period&labels=allocation")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// Должен быть только exec1 с обеими метками
		assert.Len(t, result.Reports, 1)
		if len(result.Reports) > 0 {
			assert.Equal(t, exec1.ID, result.Reports[0].ExecutionID)
		}
	})

	t.Run("labels AND - нет одной метки", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?labels=keep_period&labels=allocation&labels=nonexistent")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// Нет execution с меткой nonexistent
		assert.Len(t, result.Reports, 0)
	})

	// Очистка
	cleanupTestData(db, []string{exec1.ID, exec2.ID})
}

// TestGetReports_LabelValuesORLogic тестирует логику OR внутри метки в label_values
func TestGetReports_LabelValuesORLogic(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	st := store.NewStore(db)
	ctx := context.Background()
	labelStore := store.NewExecutionLabelStore(db)

	// Создаем execution со значением keep_period:90
	exec1 := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_or_values_" + time.Now().Format("20060102150405") + "_1",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	exec1, err = st.Executions.CreateExecution(ctx, exec1)
	require.NoError(t, err)

	exec2 := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_or_values_" + time.Now().Format("20060102150405") + "_2",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	exec2, err = st.Executions.CreateExecution(ctx, exec2)
	require.NoError(t, err)

	labelKeepPeriod, err := labelStore.GetOrCreateLabel(ctx, "keep_period")
	require.NoError(t, err)

	// Привязываем keep_period:90 к exec1
	lv1, err := labelStore.GetOrCreateLabelValue(ctx, labelKeepPeriod.ID, "90")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec1.ID, lv1.ID)
	require.NoError(t, err)

	// Привязываем keep_period:60 к exec2
	lv2, err := labelStore.GetOrCreateLabelValue(ctx, labelKeepPeriod.ID, "60")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec2.ID, lv2.ID)
	require.NoError(t, err)

	// Сохраняем отчеты
	rd1, _ := json.Marshal(store.GeneralReportData{TotalProfit: 1000})
		err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: exec1.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        rd1,
		})
	require.NoError(t, err)
	rd2, _ := json.Marshal(store.GeneralReportData{TotalProfit: 2000})
		err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: exec2.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        rd2,
		})
	require.NoError(t, err)

	// Запускаем сервер
	ln := findFreePort(t)
	server := NewServer(nil, labelStore, st.Reports, nil, nil)
	httpServer := &http.Server{Addr: ln, Handler: server}
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			t.Logf("server error: %v", err)
		}
	}()
	defer httpServer.Close()
	time.Sleep(50 * time.Millisecond)

	t.Run("label_values OR - есть совпадение 90", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?label_values=keep_period:90&label_values=keep_period:180")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// Должен быть exec1 с keep_period:90
		assert.Len(t, result.Reports, 1)
		if len(result.Reports) > 0 {
			assert.Equal(t, exec1.ID, result.Reports[0].ExecutionID)
		}
	})

	t.Run("label_values OR - нет совпадений", func(t *testing.T) {
		// Запрашиваем только keep_period:999 - нет ни у одного execution
		resp, err := http.Get("http://" + ln + "/api/v1/reports?label_values=keep_period:999")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// exec1 имеет keep_period:90, exec2 имеет keep_period:60 - нет совпадений с 999
		assert.Len(t, result.Reports, 0)
	})

	// Очистка
	cleanupTestData(db, []string{exec1.ID, exec2.ID})
}

// TestGetReports_CombinedFilters тестирует комбинацию labels и label_values
func TestGetReports_CombinedFilters(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	st := store.NewStore(db)
	ctx := context.Background()
	labelStore := store.NewExecutionLabelStore(db)

	// Создаем execution с keep_period и allocation:50
	exec1 := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_combined_" + time.Now().Format("20060102150405") + "_1",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	exec1, err = st.Executions.CreateExecution(ctx, exec1)
	require.NoError(t, err)

	// Создаем execution с keep_period, но allocation:30
	exec2 := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_combined_" + time.Now().Format("20060102150405") + "_2",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	exec2, err = st.Executions.CreateExecution(ctx, exec2)
	require.NoError(t, err)

	labelKeepPeriod, err := labelStore.GetOrCreateLabel(ctx, "keep_period")
	require.NoError(t, err)
	labelAllocation, err := labelStore.GetOrCreateLabel(ctx, "allocation")
	require.NoError(t, err)

	// exec1: keep_period + allocation:50
	lv1, err := labelStore.GetOrCreateLabelValue(ctx, labelKeepPeriod.ID, "90")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec1.ID, lv1.ID)
	require.NoError(t, err)
	lv2, err := labelStore.GetOrCreateLabelValue(ctx, labelAllocation.ID, "50")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec1.ID, lv2.ID)
	require.NoError(t, err)

	// exec2: keep_period + allocation:30
	lv3, err := labelStore.GetOrCreateLabelValue(ctx, labelKeepPeriod.ID, "90")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec2.ID, lv3.ID)
	require.NoError(t, err)
	lv4, err := labelStore.GetOrCreateLabelValue(ctx, labelAllocation.ID, "30")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec2.ID, lv4.ID)
	require.NoError(t, err)

	// Сохраняем отчеты
	rd1, _ := json.Marshal(store.GeneralReportData{TotalProfit: 1000})
		err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: exec1.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        rd1,
		})
	require.NoError(t, err)
	rd2, _ := json.Marshal(store.GeneralReportData{TotalProfit: 2000})
		err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: exec2.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        rd2,
		})
	require.NoError(t, err)

	// Запускаем сервер
	ln := findFreePort(t)
	server := NewServer(nil, labelStore, st.Reports, nil, nil)
	httpServer := &http.Server{Addr: ln, Handler: server}
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			t.Logf("server error: %v", err)
		}
	}()
	defer httpServer.Close()
	time.Sleep(50 * time.Millisecond)

	t.Run("комбинация labels + label_values - совпадение", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?labels=keep_period&label_values=allocation:50")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// exec1 имеет keep_period И allocation:50
		assert.Len(t, result.Reports, 1)
		if len(result.Reports) > 0 {
			assert.Equal(t, exec1.ID, result.Reports[0].ExecutionID)
		}
	})

	t.Run("комбинация labels + label_values - несовпадение label_values", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?labels=keep_period&label_values=allocation:50")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// exec2 имеет keep_period но allocation:30 - нет совпадения с allocation:50
		// exec1 имеет keep_period и allocation:50 - совпадение
		assert.Len(t, result.Reports, 1)
		assert.Equal(t, exec1.ID, result.Reports[0].ExecutionID)
	})

	// Очистка
	cleanupTestData(db, []string{exec1.ID, exec2.ID})
}

// TestGetReports_MultipleLabelValuesDifferentLabels тестирует несколько меток в label_values (разные метки)
func TestGetReports_MultipleLabelValuesDifferentLabels(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	st := store.NewStore(db)
	ctx := context.Background()
	labelStore := store.NewExecutionLabelStore(db)

	// Создаем execution со значениями keep_period:90, allocation:50
	exec := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_multi_labels_" + time.Now().Format("20060102150405"),
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	exec, err = st.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	labelKeepPeriod, err := labelStore.GetOrCreateLabel(ctx, "keep_period")
	require.NoError(t, err)
	labelAllocation, err := labelStore.GetOrCreateLabel(ctx, "allocation")
	require.NoError(t, err)

	lv1, err := labelStore.GetOrCreateLabelValue(ctx, labelKeepPeriod.ID, "90")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec.ID, lv1.ID)
	require.NoError(t, err)

	lv2, err := labelStore.GetOrCreateLabelValue(ctx, labelAllocation.ID, "50")
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, exec.ID, lv2.ID)
	require.NoError(t, err)

	// Сохраняем отчет
	rd7, _ := json.Marshal(store.GeneralReportData{TotalProfit: 1000})
		err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: exec.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        rd7,
		})
	require.NoError(t, err)

	// Запускаем сервер
	ln := findFreePort(t)
	server := NewServer(nil, labelStore, st.Reports, nil, nil)
	httpServer := &http.Server{Addr: ln, Handler: server}
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			t.Logf("server error: %v", err)
		}
	}()
	defer httpServer.Close()
	time.Sleep(50 * time.Millisecond)

	t.Run("несколько меток в label_values - обе есть", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?label_values=keep_period:90&label_values=allocation:50")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Len(t, result.Reports, 1)
		assert.Equal(t, exec.ID, result.Reports[0].ExecutionID)
	})

	// Очистка
	cleanupTestData(db, []string{exec.ID})
}

// TestGetReports_NoLabelsAtAll тестирует случай, когда у execution нет меток вообще
func TestGetReports_NoLabelsAtAll(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	st := store.NewStore(db)
	ctx := context.Background()

	// Создаем execution без меток
	exec := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_no_labels_" + time.Now().Format("20060102150405"),
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	exec, err = st.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Сохраняем отчет
	rd7, _ := json.Marshal(store.GeneralReportData{TotalProfit: 1000})
		err = st.Reports.SaveReport(ctx, &store.Report{
			ExecutionID: exec.ID,
			ReportType:  store.ReportTypeGeneral,
			Data:        rd7,
		})
	require.NoError(t, err)

	// Запускаем сервер
	labelStore := store.NewExecutionLabelStore(db)
	ln := findFreePort(t)
	server := NewServer(nil, labelStore, st.Reports, nil, nil)
	httpServer := &http.Server{Addr: ln, Handler: server}
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			t.Logf("server error: %v", err)
		}
	}()
	defer httpServer.Close()
	time.Sleep(50 * time.Millisecond)

	t.Run("пустой результат - нет меток вообще", func(t *testing.T) {
		resp, err := http.Get("http://" + ln + "/api/v1/reports?labels=keep_period")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		var result GetReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Len(t, result.Reports, 0)
	})

	// Очистка
	cleanupTestData(db, []string{exec.ID})
}

// cleanupTestData удаляет тестовые данные
func cleanupTestData(db *sql.DB, executionIDs []string) {
	for _, id := range executionIDs {
		_, _ = db.Exec("DELETE FROM execution_label_bindings WHERE execution_id = $1", id)
		_, _ = db.Exec("DELETE FROM reports WHERE execution_id = $1", id)
		_, _ = db.Exec("DELETE FROM trading_system_executions WHERE id = $1", id)
	}
	// Очищаем метки
	_, _ = db.Exec("DELETE FROM execution_label_bindings")
	_, _ = db.Exec("DELETE FROM execution_label_values")
	_, _ = db.Exec("DELETE FROM execution_labels")
}
