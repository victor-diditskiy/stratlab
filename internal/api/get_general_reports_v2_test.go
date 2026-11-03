package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// TestGetGeneralReportsV2_Functional тестирует API v2 с фильтрацией по parameters
func TestGetGeneralReportsV2_Functional(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := apiTestDB(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	// Подготовка БД
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	// Проверяем наличие колонки parameters
	var colCount int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name = 'trading_system_executions' AND column_name = 'parameters' AND data_type = 'jsonb'
	`).Scan(&colCount)
	if err != nil || colCount == 0 {
		t.Skip("parameters JSONB column does not exist in trading_system_executions, run migrations")
	}

	st := store.NewStore(db)
	execs := store.NewExecutionStore(db)
	ctx := context.Background()

	// Создаем execution с parameters (JSONB)
	exec := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_v2_" + time.Now().Format("20060102150405"),
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		Parameters: map[string]interface{}{
			"ts":          []string{"futures"},
			"keep_period": []string{"3"},
		},
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Сохраняем отчет
	reportData := &store.GeneralReportData{
		TotalProfit: t67ReportPointer[float64](10000),
		DealCount:   t67ReportPointer[int](10),
		WinCount:    t67ReportPointer[int](6),
	}
	err = st.Reports.SaveGeneralReport(ctx, createdExec.ID, reportData)
	require.NoError(t, err)

	// Получаем ID созданного отчёта для теста фильтрации по ids
	var reportID string
	err = db.QueryRowContext(ctx, "SELECT id FROM reports_general WHERE execution_id = $1", createdExec.ID).Scan(&reportID)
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

	baseURL := "http://" + ln + "/api/v2/reports/general"

	t.Run("returns 200 with empty list when no data", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?execution_id=nonexistent")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}
		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, 0, result.Total)
	})

	t.Run("filters by execution_id", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?execution_id=" + createdExec.ID)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, 1, result.Total)
		assert.Equal(t, createdExec.ID, result.Reports[0].ExecutionID)
	})

	t.Run("filters by ts_name", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?ts_name=Momentum")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, result.Total, 1)
	})

	t.Run("filters by ts_name returns empty when not matching", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?ts_name=NonExistentTS")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, 0, result.Total)
	})

	t.Run("filters by ids", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?ids=" + reportID)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, 1, result.Total)
	})

	t.Run("filters by limit", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?limit=1")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.LessOrEqual(t, len(result.Reports), 1)
	})

}

// TestGetGeneralReportsV2_ParametersFilter тестирует фильтрацию по JSONB parameters
func TestGetGeneralReportsV2_ParametersFilter(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := apiTestDB(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	// Проверяем наличие колонки parameters
	var colCount int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name = 'trading_system_executions' AND column_name = 'parameters' AND data_type = 'jsonb'
	`).Scan(&colCount)
	if err != nil || colCount == 0 {
		t.Skip("parameters JSONB column does not exist in trading_system_executions, run migrations")
	}

	st := store.NewStore(db)
	execs := store.NewExecutionStore(db)
	ctx := context.Background()

	// Создаем executions с разными parameters
	exec1 := &store.TradingSystemExecution{
		TSName:         "FuturesUniversalClassic",
		IdempotencyKey: "test_params_1_" + time.Now().Format("20060102150405"),
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		Parameters: map[string]interface{}{
			"ts": []string{"futures"},
		},
	}
	createdExec1, err := execs.CreateExecution(ctx, exec1)
	require.NoError(t, err)

	exec2 := &store.TradingSystemExecution{
		TSName:         "FuturesUniversalClassic",
		IdempotencyKey: "test_params_2_" + time.Now().Format("20060102150405"),
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		Parameters: map[string]interface{}{
			"ts": []string{"options"},
		},
	}
	createdExec2, err := execs.CreateExecution(ctx, exec2)
	require.NoError(t, err)

	// Сохраняем отчеты
	reportData := &store.GeneralReportData{
		TotalProfit: t67ReportPointer[float64](5000),
		DealCount:   t67ReportPointer[int](5),
	}
	err = st.Reports.SaveGeneralReport(ctx, createdExec1.ID, reportData)
	require.NoError(t, err)

	reportData2 := &store.GeneralReportData{
		TotalProfit: t67ReportPointer[float64](8000),
		DealCount:   t67ReportPointer[int](8),
	}
	err = st.Reports.SaveGeneralReport(ctx, createdExec2.ID, reportData2)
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

	baseURL := "http://" + ln + "/api/v2/reports/general"

	t.Run("filters by parameters ts=futures", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?parameters=ts=futures")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		body, _ := io.ReadAll(resp.Body)
		var result GetGeneralReportsResponse
		err = json.Unmarshal(body, &result)
		require.NoError(t, err, string(body))

		// Должен вернуть хотя бы один отчет с ts=futures
		assert.GreaterOrEqual(t, result.Total, 1)
	})

	t.Run("filters by parameters ts=options", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?parameters=ts=options")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		body, _ := io.ReadAll(resp.Body)
		var result GetGeneralReportsResponse
		err = json.Unmarshal(body, &result)
		require.NoError(t, err, string(body))

		// Должен вернуть хотя бы один отчет с ts=options
		assert.GreaterOrEqual(t, result.Total, 1)
	})

	t.Run("filters by multiple parameters", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?parameters=ts=futures&ts_name=FuturesUniversalClassic")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		body, _ := io.ReadAll(resp.Body)
		var result GetGeneralReportsResponse
		err = json.Unmarshal(body, &result)
		require.NoError(t, err, string(body))

		assert.GreaterOrEqual(t, result.Total, 1)
	})

	t.Run("ignores parameter without value", func(t *testing.T) {
		// Параметр без значения (например, "ts=") должен игнорироваться
		resp, err := http.Get(baseURL + "?ts=")
		require.NoError(t, err)
		defer resp.Body.Close()

		// Не должен возвращать ошибку, должен вернуть все отчеты
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		body, _ := io.ReadAll(resp.Body)
		var result GetGeneralReportsResponse
		err = json.Unmarshal(body, &result)
		require.NoError(t, err, string(body))

		// Должен вернуть все отчеты (фильтр игнорируется)
		assert.GreaterOrEqual(t, result.Total, 2)
	})

}

// TestGetGeneralReportsV2_DateFilter тестирует фильтрацию по датам
func TestGetGeneralReportsV2_DateFilter(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := apiTestDB(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	// Проверяем наличие колонки parameters
	var colCount int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name = 'trading_system_executions' AND column_name = 'parameters' AND data_type = 'jsonb'
	`).Scan(&colCount)
	if err != nil || colCount == 0 {
		t.Skip("parameters JSONB column does not exist in trading_system_executions, run migrations")
	}

	st := store.NewStore(db)
	execs := store.NewExecutionStore(db)
	ctx := context.Background()

	// Создаем execution в определенном диапазоне дат
	exec := &store.TradingSystemExecution{
		TSName:         "TestTS",
		IdempotencyKey: "test_date_" + time.Now().Format("20060102150405"),
		FromDate:       time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 6, 30, 0, 0, 0, 0, time.UTC),
		Parameters:     map[string]any{},
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)
	reportData := &store.GeneralReportData{
		TotalProfit: t67ReportPointer[float64](3000),
		DealCount:   t67ReportPointer[int](3),
	}
	err = st.Reports.SaveGeneralReport(ctx, createdExec.ID, reportData)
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

	baseURL := "http://" + ln + "/api/v2/reports/general"

	t.Run("filters by from_date", func(t *testing.T) {
		// from_date = 2024-05-01T00:00:00Z - должен включить отчет (from_date execution = 2024-06-01)
		resp, err := http.Get(baseURL + "?from_date=2024-05-01T00:00:00Z")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// Отчет находится в диапазоне 2024-06-01 - 2024-06-30, с 2024-06-15 должен быть включен
		assert.GreaterOrEqual(t, result.Total, 1)
	})

	t.Run("filters by to_date", func(t *testing.T) {
		// to_date = 2024-07-01T00:00:00Z - должен включить отчет (to_date execution = 2024-06-30)
		resp, err := http.Get(baseURL + "?to_date=2024-07-01T00:00:00Z")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		// Отчет находится в диапазоне 2024-06-01 - 2024-06-30, до 2024-06-15 должен быть включен
		assert.GreaterOrEqual(t, result.Total, 1)
	})

	t.Run("filters by from_date and to_date", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?from_date=2024-06-01T00:00:00Z&to_date=2024-06-30T23:59:59Z")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, result.Total, 1)
	})

	t.Run("filters by date returns empty when out of range", func(t *testing.T) {
		// Диапазон не пересекается с 2024-06-01 - 2024-06-30
		resp, err := http.Get(baseURL + "?from_date=2024-07-01T00:00:00Z&to_date=2024-07-31T23:59:59Z")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, 0, result.Total)
	})

}

// TestGetGeneralReportsV2_ResponseFormat тестирует формат ответа
func TestGetGeneralReportsV2_ResponseFormat(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	dsn := apiTestDB(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skip("Failed to connect to database: ", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Skip("Failed to ping database: ", err)
	}

	// Проверяем наличие колонки parameters
	var colCount int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name = 'trading_system_executions' AND column_name = 'parameters' AND data_type = 'jsonb'
	`).Scan(&colCount)
	if err != nil || colCount == 0 {
		t.Skip("parameters JSONB column does not exist in trading_system_executions, run migrations")
	}

	st := store.NewStore(db)
	execs := store.NewExecutionStore(db)
	ctx := context.Background()

	exec := &store.TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_format_" + time.Now().Format("20060102150405"),
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		Parameters:     map[string]any{},
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE trading_system_executions SET metrics_provenance = $1::jsonb WHERE id = $2`,
		`{"general.total_profit":{"state":"canonical"},"general.deal_count":{"state":"canonical"},"general.win_count":{"state":"canonical"},"general.lose_count":{"state":"canonical"},"general.sharpe_ratio":{"state":"canonical"},"general.sortino_ratio":{"state":"canonical"}}`, createdExec.ID)
	require.NoError(t, err)

	reportData := &store.GeneralReportData{
		TotalProfit:             t67ReportPointer[float64](10000.5),
		TotalCommission:         t67ReportPointer[float64](100.0),
		TotalCommissionPercent:  t67ReportPointer[float64](1.0),
		TotalSlippage:           t67ReportPointer[float64](50.0),
		TotalSlippagePercent:    t67ReportPointer[float64](0.5),
		ProfitPercent:           t67ReportPointer[float64](10.0),
		TotalMFE:                t67ReportPointer[float64](15000.0),
		TotalMAE:                t67ReportPointer[float64](-5000.0),
		TotalMFEPercent:         t67ReportPointer[float64](15.0),
		TotalMAEPercent:         t67ReportPointer[float64](-5.0),
		AnnualReturn:            t67ReportPointer[float64](120.0),
		MonthlyReturn:           t67ReportPointer[float64](10.0),
		DealCount:               t67ReportPointer[int](10),
		AvgProfit:               t67ReportPointer[float64](1000.0),
		AvgProfitPercent:        t67ReportPointer[float64](1.0),
		WinCount:                t67ReportPointer[int](6),
		WinPercent:              t67ReportPointer[float64](60.0),
		TotalWinProfit:          t67ReportPointer[float64](12000.0),
		AvgWinProfit:            t67ReportPointer[float64](2000.0),
		AvgWinPercent:           t67ReportPointer[float64](2.0),
		MaxConsecutiveWins:      t67ReportPointer[int](3),
		LoseCount:               t67ReportPointer[int](4),
		LosePercent:             t67ReportPointer[float64](40.0),
		TotalLoss:               t67ReportPointer[float64](-2000.0),
		AvgLoss:                 t67ReportPointer[float64](-500.0),
		AvgLossPercent:          t67ReportPointer[float64](-0.5),
		MaxConsecutiveLosses:    t67ReportPointer[int](2),
		MaxDrawdown:             t67ReportPointer[float64](-3000.0),
		MaxDrawdownPercent:      t67ReportPointer[float64](-3.0),
		FixedMaxDrawdown:        t67ReportPointer[float64](-2500.0),
		FixedMaxDrawdownPercent: t67ReportPointer[float64](-2.5),
		ProfitFactor:            t67ReportPointer[float64](6.0),
		RecoveryFactor:          t67ReportPointer[float64](3.33),
		FixedRecoveryFactor:     t67ReportPointer[float64](4.0),
		PayoffRatio:             t67ReportPointer[float64](0.6),
		SharpeRatio:             t67ReportPointer[float64](1.5),
		SortinoRatio:            t67ReportPointer[float64](2.0),
	}
	err = st.Reports.SaveGeneralReport(ctx, createdExec.ID, reportData)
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

	baseURL := "http://" + ln + "/api/v2/reports/general"

	t.Run("returns correct response structure", func(t *testing.T) {
		resp, err := http.Get(baseURL + "?execution_id=" + createdExec.ID)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Equal(t, "application/json", resp.Header.Get("Content-Type"))

		if resp.StatusCode != http.StatusOK {
			bodyBytes, err := io.ReadAll(resp.Body)
			if err != nil {
				require.NoError(t, err)
			}
			require.Fail(t, string(bodyBytes))
		}

		var result GetGeneralReportsResponse
		err = json.NewDecoder(resp.Body).Decode(&result)
		require.NoError(t, err)

		assert.Equal(t, 1, result.Total)
		assert.Len(t, result.Reports, 1)

		report := result.Reports[0]

		// Проверяем основные поля
		assert.Equal(t, createdExec.ID, report.ExecutionID)
		assert.NotEmpty(t, report.ID)
		assert.NotEmpty(t, report.TSName)
		assert.NotEmpty(t, report.CreatedAt)

		// Проверяем метрики
		require.NotNil(t, report.TotalProfit)
		assert.Equal(t, 10000.5, *report.TotalProfit)
		require.NotNil(t, report.DealCount)
		assert.Equal(t, 10, *report.DealCount)
		require.NotNil(t, report.WinCount)
		assert.Equal(t, 6, *report.WinCount)
		require.NotNil(t, report.LoseCount)
		assert.Equal(t, 4, *report.LoseCount)
		require.NotNil(t, report.SharpeRatio)
		assert.Equal(t, 1.5, *report.SharpeRatio)
		require.NotNil(t, report.SortinoRatio)
		assert.Equal(t, 2.0, *report.SortinoRatio)
	})

}
