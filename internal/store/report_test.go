package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupReportTestDB(t *testing.T) (*sql.DB, func()) {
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

	cleanup := func() {
		_, _ = db.Exec("DELETE FROM execution_label_bindings")
		_, _ = db.Exec("DELETE FROM execution_label_values")
		_, _ = db.Exec("DELETE FROM execution_labels")
		_, err := db.Exec("DELETE FROM reports")
		if err != nil {
			t.Logf("Warning: Failed to delete reports: %v", err)
		}
		_, err = db.Exec("DELETE FROM trading_system_executions")
		if err != nil {
			t.Logf("Warning: Failed to delete executions: %v", err)
		}
		db.Close()
	}

	return db, cleanup
}

func TestStore_SaveGeneralReport(t *testing.T) {
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_report_key_001",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Save general report
	reportData := &GeneralReportData{
		TotalProfit:            15000.50,
		TotalCommission:        150.25,
		TotalCommissionPercent: 1.5,
		TotalSlippage:          50.00,
		TotalSlippagePercent:   0.5,
		ProfitPercent:          15.0,
		TotalMFE:               20000.00,
		TotalMAE:               -5000.00,
		TotalMFEPercent:        20.0,
		TotalMAEPercent:        -5.0,
		AnnualReturn:           18.5,
		MonthlyReturn:          1.5,
		DealCount:              25,
		AvgProfit:              600.02,
		AvgProfitPercent:       0.6,
		WinCount:               15,
		WinPercent:             60.0,
		TotalWinProfit:         20000.00,
		AvgWinProfit:           1333.33,
		AvgWinPercent:          1.33,
		MaxConsecutiveWins:     5,
		LoseCount:              10,
		LosePercent:            40.0,
		TotalLoss:              -5000.00,
		AvgLoss:                -500.00,
		AvgLossPercent:         -0.5,
		MaxConsecutiveLosses:   3,
		MaxDrawdown:            -2000.00,
		MaxDrawdownDate:        time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC),
		MaxDrawdownPercent:     -2.0,
		FixedMaxDrawdown:       2.5,
		FixedMaxDrawdownDate:   time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC),
		ProfitFactor:           4.0,
		RecoveryFactor:         7.5,
		FixedRecoveryFactor:    6.0,
		WinRate:                2.67,
		SharpeRatio:            1.25,
		SortinoRatio:           1.85,
	}

	err = store.Reports.SaveGeneralReport(ctx, createdExec.ID, reportData)
	require.NoError(t, err, "Failed to save general report")

	// Verify
	savedReport, err := store.Reports.GetReportByExecutionIDAndType(ctx, createdExec.ID, ReportTypeGeneral)
	require.NoError(t, err)
	assert.NotNil(t, savedReport)
	assert.Equal(t, createdExec.ID, savedReport.ExecutionID)
	assert.Equal(t, ReportTypeGeneral, savedReport.ReportType)

	var savedData GeneralReportData
	err = json.Unmarshal(savedReport.Data, &savedData)
	require.NoError(t, err)
	assert.Equal(t, reportData.TotalProfit, savedData.TotalProfit)
	assert.Equal(t, reportData.DealCount, savedData.DealCount)
	assert.Equal(t, reportData.SharpeRatio, savedData.SharpeRatio)
}

func TestStore_SaveCapitalReport(t *testing.T) {
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_report_key_002",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Save capital report
	reportData := &CapitalReportData{
		CapitalCurve: []CapitalPoint{
			{
				Date:          time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				Capital:       100000.00,
				ProfitRub:     0.00,
				ProfitPercent: 0.0,
			},
			{
				Date:          time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
				Capital:       105000.00,
				ProfitRub:     5000.00,
				ProfitPercent: 5.0,
			},
			{
				Date:          time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
				Capital:       110000.00,
				ProfitRub:     5000.00,
				ProfitPercent: 4.76,
			},
		},
	}

	err = store.Reports.SaveCapitalReport(ctx, createdExec.ID, reportData)
	require.NoError(t, err, "Failed to save capital report")

	// Verify
	savedReport, err := store.Reports.GetReportByExecutionIDAndType(ctx, createdExec.ID, ReportTypeCapital)
	require.NoError(t, err)
	assert.NotNil(t, savedReport)
	assert.Equal(t, ReportTypeCapital, savedReport.ReportType)

	var savedData CapitalReportData
	err = json.Unmarshal(savedReport.Data, &savedData)
	require.NoError(t, err)
	assert.Len(t, savedData.CapitalCurve, 3)
	assert.Equal(t, 100000.00, savedData.CapitalCurve[0].Capital)
	assert.Equal(t, 110000.00, savedData.CapitalCurve[2].Capital)
}

func TestStore_SaveDealListReport(t *testing.T) {
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_report_key_003",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Save deal list report
	reportData := &DealListReportData{
		Deals: []DealReportItem{
			{
				Num:          1,
				Ticker:       "SBER",
				Type:         "Long",
				InDate:       time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
				OutDate:      time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
				InPrice:      250.50,
				OutPrice:     255.00,
				Size:         100,
				Commission:   10.00,
				Profit:       440.00,
				ProfitRel:    1.75,
				Slippage:     5.00,
				SlippageRel:  0.02,
				MFE:          600.00,
				MFERel:       2.39,
				MFEDate:      time.Date(2024, 1, 18, 0, 0, 0, 0, time.UTC),
				MAE:          -100.00,
				MAERel:       -0.4,
				MAEDate:      time.Date(2024, 1, 12, 0, 0, 0, 0, time.UTC),
				DailyMFE:     []float64{0.5, 1.0, 1.5, 2.0, 2.39},
				DailyMAE:     []float64{-0.1, -0.2, -0.3, -0.4, -0.3},
			},
			{
				Num:          2,
				Ticker:       "GAZP",
				Type:         "Short",
				InDate:       time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
				OutDate:      time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC),
				InPrice:      150.00,
				OutPrice:     145.00,
				Size:         200,
				Commission:   15.00,
				Profit:       985.00,
				ProfitRel:    3.28,
				Slippage:     10.00,
				SlippageRel:  0.03,
				MFE:          1200.00,
				MFERel:       4.0,
				MFEDate:      time.Date(2024, 2, 10, 0, 0, 0, 0, time.UTC),
				MAE:          -50.00,
				MAERel:       -0.17,
				MAEDate:      time.Date(2024, 2, 3, 0, 0, 0, 0, time.UTC),
				DailyMFE:     []float64{1.0, 2.0, 3.0, 4.0},
				DailyMAE:     []float64{-0.1, -0.17, -0.15, -0.1},
			},
		},
	}

	err = store.Reports.SaveDealListReport(ctx, createdExec.ID, reportData)
	require.NoError(t, err, "Failed to save deal list report")

	// Verify
	savedReport, err := store.Reports.GetReportByExecutionIDAndType(ctx, createdExec.ID, ReportTypeDealList)
	require.NoError(t, err)
	assert.NotNil(t, savedReport)
	assert.Equal(t, ReportTypeDealList, savedReport.ReportType)

	var savedData DealListReportData
	err = json.Unmarshal(savedReport.Data, &savedData)
	require.NoError(t, err)
	assert.Len(t, savedData.Deals, 2)
	assert.Equal(t, "SBER", savedData.Deals[0].Ticker)
	assert.Equal(t, "GAZP", savedData.Deals[1].Ticker)
	assert.Equal(t, "Short", savedData.Deals[1].Type)
	assert.Len(t, savedData.Deals[0].DailyMFE, 5)
}

func TestStore_SaveDivDispersionReport(t *testing.T) {
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "DivFarming",
		IdempotencyKey: "test_report_key_004",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Save div dispersion report
	reportData := &DivDispersionReportData{
		Items: []DivDispersionItem{
			{
				DivProfitPercent:  "1.0",
				DivCountPercent:   "20.0%",
				DealProfitPercent: "-0.5%",
				MFEPercent:        "1.2%",
			},
			{
				DivProfitPercent:  "2.0",
				DivCountPercent:   "30.0%",
				DealProfitPercent: "0.8%",
				MFEPercent:        "2.5%",
			},
			{
				DivProfitPercent:  "3.0",
				DivCountPercent:   "50.0%",
				DealProfitPercent: "2.1%",
				MFEPercent:        "4.0%",
			},
		},
	}

	err = store.Reports.SaveDivDispersionReport(ctx, createdExec.ID, reportData)
	require.NoError(t, err, "Failed to save div dispersion report")

	// Verify
	savedReport, err := store.Reports.GetReportByExecutionIDAndType(ctx, createdExec.ID, ReportTypeDivDispersion)
	require.NoError(t, err)
	assert.NotNil(t, savedReport)
	assert.Equal(t, ReportTypeDivDispersion, savedReport.ReportType)

	var savedData DivDispersionReportData
	err = json.Unmarshal(savedReport.Data, &savedData)
	require.NoError(t, err)
	assert.Len(t, savedData.Items, 3)
	assert.Equal(t, "2.0", savedData.Items[1].DivProfitPercent)
	assert.Equal(t, "30.0%", savedData.Items[1].DivCountPercent)
}

func TestStore_GetReportsByExecutionID(t *testing.T) {
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_report_key_005",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Save multiple reports
	err = store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
		TotalProfit: 10000,
		DealCount:   10,
	})
	require.NoError(t, err)

	err = store.Reports.SaveCapitalReport(ctx, createdExec.ID, &CapitalReportData{
		CapitalCurve: []CapitalPoint{{Date: time.Now(), Capital: 100000}},
	})
	require.NoError(t, err)

	err = store.Reports.SaveDealListReport(ctx, createdExec.ID, &DealListReportData{
		Deals: []DealReportItem{{Num: 1, Ticker: "SBER"}},
	})
	require.NoError(t, err)

	// Get all reports
	reports, err := store.Reports.GetReportsByExecutionID(ctx, createdExec.ID)
	require.NoError(t, err)
	assert.Len(t, reports, 3)

	// Verify types
	types := make(map[ReportType]bool)
	for _, r := range reports {
		types[r.ReportType] = true
	}
	assert.True(t, types[ReportTypeGeneral])
	assert.True(t, types[ReportTypeCapital])
	assert.True(t, types[ReportTypeDealList])
}

func TestStore_GetReportByExecutionIDAndType_NotFound(t *testing.T) {
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	ctx := context.Background()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_report_key_006",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Try to get non-existent report
	report, err := store.Reports.GetReportByExecutionIDAndType(ctx, createdExec.ID, ReportTypeGeneral)
	require.NoError(t, err)
	assert.Nil(t, report)

	// Try with non-existent execution ID
	report, err = store.Reports.GetReportByExecutionIDAndType(ctx, "00000000-0000-0000-0000-000000000000", ReportTypeGeneral)
	require.NoError(t, err)
	assert.Nil(t, report)
}

func TestStore_ReportFindBy(t *testing.T) {
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	labelStore := NewExecutionLabelStore(db)
	ctx := context.Background()

	// Create execution with labels
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: "test_report_find_by_001",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := store.Executions.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Create labels
	label1, err := labelStore.GetOrCreateLabel(ctx, "strategy")
	require.NoError(t, err)
	label2, err := labelStore.GetOrCreateLabel(ctx, "ticker")
	require.NoError(t, err)

	// Create label values and bind to execution
	val1, err := labelStore.GetOrCreateLabelValue(ctx, label1.ID, "momentum")
	require.NoError(t, err)
	val2, err := labelStore.GetOrCreateLabelValue(ctx, label2.ID, "SBER")
	require.NoError(t, err)

	err = labelStore.BindLabelValue(ctx, createdExec.ID, val1.ID)
	require.NoError(t, err)
	err = labelStore.BindLabelValue(ctx, createdExec.ID, val2.ID)
	require.NoError(t, err)

	// Save a report
	err = store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
		TotalProfit: 10000,
		DealCount:   10,
	})
	require.NoError(t, err)

	// Test 1: Find by execution_id
	reports, err := store.Reports.FindBy(ctx, ReportFilters{
		ExecutionID: createdExec.ID,
	})
	require.NoError(t, err)
	assert.Len(t, reports, 1)

	// Test 2: Find by label name
	reports, err = store.Reports.FindBy(ctx, ReportFilters{
		LabelNames: []string{"strategy"},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 1)

	// Test 3: Find by label value
	reports, err = store.Reports.FindBy(ctx, ReportFilters{
		LabelValues: []string{"strategy:momentum"},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 1)

	// Test 4: Find by multiple label values
	reports, err = store.Reports.FindBy(ctx, ReportFilters{
		LabelValues: []string{"strategy:momentum", "ticker:SBER"},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 1)

	// Test 5: Find by non-existing execution_id returns empty
	reports, err = store.Reports.FindBy(ctx, ReportFilters{
		ExecutionID: "00000000-0000-0000-0000-000000000000",
	})
	require.NoError(t, err)
	assert.Len(t, reports, 0)

	// Test 6: Limit works
	reports, err = store.Reports.FindBy(ctx, ReportFilters{
		Limit: 1,
	})
	require.NoError(t, err)
	assert.Len(t, reports, 1)
}