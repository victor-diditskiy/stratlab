package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func setupReportTestDB(t *testing.T) (*sql.DB, func()) {
	t.Helper()
	if testing.Short() {
		t.Skip("requires test database")
	}
	return testdb.ReportDB(t), func() {}
}

func TestStore_SaveGeneralReport(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_report_key_001",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Save general report
	reportData := &GeneralReportData{
		TotalProfit:            ptrFloat64(15000.50),
		TotalCommission:        ptrFloat64(150.25),
		TotalCommissionPercent: ptrFloat64((1.5) / 100),
		TotalSlippage:          ptrFloat64(50.00),
		TotalSlippagePercent:   ptrFloat64((0.5) / 100),
		ProfitPercent:          ptrFloat64((15.0) / 100),
		TotalMFE:               ptrFloat64(20000.00),
		TotalMAE:               ptrFloat64(-5000.00),
		TotalMFEPercent:        ptrFloat64((20.0) / 100),
		TotalMAEPercent:        ptrFloat64((-5.0) / 100),
		AnnualReturn:           ptrFloat64((18.5) / 100),
		MonthlyReturn:          ptrFloat64((1.5) / 100),
		DealCount:              reportTestPointer(25),
		AvgProfit:              ptrFloat64(600.02),
		AvgProfitPercent:       ptrFloat64((0.6) / 100),
		WinCount:               reportTestPointer(15),
		WinPercent:             ptrFloat64((60.0) / 100),
		TotalWinProfit:         ptrFloat64(20000.00),
		AvgWinProfit:           ptrFloat64(1333.33),
		AvgWinPercent:          ptrFloat64((1.33) / 100),
		MaxConsecutiveWins:     reportTestPointer(5),
		LoseCount:              reportTestPointer(10),
		LosePercent:            ptrFloat64((40.0) / 100),
		TotalLoss:              ptrFloat64(-5000.00),
		AvgLoss:                ptrFloat64(-500.00),
		AvgLossPercent:         ptrFloat64((-0.5) / 100),
		MaxConsecutiveLosses:   reportTestPointer(3),
		MaxDrawdown:            ptrFloat64(2000.00),
		MaxDrawdownDate:        reportTestPointer(time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)),
		MaxDrawdownPercent:     ptrFloat64(2.0 / 100),
		FixedMaxDrawdown:       ptrFloat64(2.5),
		FixedMaxDrawdownDate:   reportTestPointer(time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC)),
		ProfitFactor:           ptrFloat64(4.0),
		RecoveryFactor:         ptrFloat64(7.5),
		FixedRecoveryFactor:    ptrFloat64(6.0),
		PayoffRatio:            ptrFloat64(2.67),
		SharpeRatio:            ptrFloat64(1.25),
		SortinoRatio:           ptrFloat64(1.85),
	}

	err = saveCanonicalReportFixture(ctx, t, db, createdExec.ID, reportData)
	require.NoError(t, err, "Failed to save general report")

	// Verify using GetGeneralReport (reads from reports_general)
	savedData, err := store.Reports.GetGeneralReport(ctx, createdExec.ID)
	require.NoError(t, err)
	require.NotNil(t, savedData)
	assert.Equal(t, reportData.TotalProfit, savedData.TotalProfit)
	assert.Equal(t, reportData.DealCount, savedData.DealCount)
	assert.Equal(t, reportData.SharpeRatio, savedData.SharpeRatio)

	// Доказанный ноль отличается от отсутствующего значения и от числа без provenance.
	boundary := &GeneralReportData{TotalProfit: ptrFloat64(0), SharpeRatio: ptrFloat64(7)}
	require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, boundary))
	setReportFixtureProvenance(ctx, t, db, createdExec.ID, MetricsProvenance{
		"general.total_profit": {State: "canonical", Source: "test_fixture"},
	})
	savedData, err = store.Reports.GetGeneralReport(ctx, createdExec.ID)
	require.NoError(t, err)
	require.NotNil(t, savedData.TotalProfit)
	assert.Zero(t, *savedData.TotalProfit)
	assert.Nil(t, savedData.DealCount)
	assert.Nil(t, savedData.SharpeRatio)
}

func TestStore_SaveCapitalReport(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_report_key_002",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)

	setReportFixtureProvenance(ctx, t, db, createdExec.ID, MetricsProvenance{"capital.capital_curve": {State: "canonical", Source: "test_fixture"}})

	// Save capital report
	reportData := &CapitalReportData{
		CapitalCurve: []CapitalPoint{
			{
				Date:          time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				Capital:       100000.00,
				ProfitRub:     0.00,
				ProfitPercent: ptrFloat64(0),
			},
			{
				Date:          time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
				Capital:       105000.00,
				ProfitRub:     5000.00,
				ProfitPercent: ptrFloat64(0.05),
			},
			{
				Date:          time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
				Capital:       110000.00,
				ProfitRub:     5000.00,
				ProfitPercent: ptrFloat64(0.0476),
			},
		},
	}

	err = store.Reports.SaveCapitalReport(ctx, createdExec.ID, reportData)
	require.NoError(t, err, "Failed to save capital report")

	// Verify
	reports, err := store.Reports.FindBy(ctx, ReportFilters{ExecutionID: createdExec.ID, ReportType: string(ReportTypeCapital), Limit: 1})
	require.NoError(t, err)
	require.Len(t, reports, 1)
	savedReport := reports[0]
	assert.Equal(t, ReportTypeCapital, savedReport.ReportType)

	var savedData CapitalReportData
	err = json.Unmarshal(savedReport.Data, &savedData)
	require.NoError(t, err)
	assert.Len(t, savedData.CapitalCurve, 3)
	assert.Equal(t, 100000.00, savedData.CapitalCurve[0].Capital)
	assert.Equal(t, 110000.00, savedData.CapitalCurve[2].Capital)
}

func TestStore_SaveDealListReport(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_report_key_003",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)

	setReportFixtureProvenance(ctx, t, db, createdExec.ID, MetricsProvenance{"deal_list.deals": {State: "canonical", Source: "test_fixture"}})

	// Save deal list report
	reportData := &DealListReportData{
		Deals: []DealReportItem{
			{
				Num:         1,
				Ticker:      "SBER",
				Type:        "Long",
				InDate:      time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
				OutDate:     time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC),
				InPrice:     250.50,
				OutPrice:    255.00,
				Size:        100,
				Commission:  10.00,
				Profit:      440.00,
				ProfitRel:   1.75,
				Slippage:    5.00,
				SlippageRel: 0.02,
				MFE:         600.00,
				MFERel:      2.39,
				MFEDate:     time.Date(2024, 1, 18, 0, 0, 0, 0, time.UTC),
				MAE:         -100.00,
				MAERel:      -0.4,
				MAEDate:     time.Date(2024, 1, 12, 0, 0, 0, 0, time.UTC),
				DailyMFE:    []float64{0.5, 1.0, 1.5, 2.0, 2.39},
				DailyMAE:    []float64{-0.1, -0.2, -0.3, -0.4, -0.3},
			},
			{
				Num:         2,
				Ticker:      "GAZP",
				Type:        "Short",
				InDate:      time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
				OutDate:     time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC),
				InPrice:     150.00,
				OutPrice:    145.00,
				Size:        200,
				Commission:  15.00,
				Profit:      985.00,
				ProfitRel:   3.28,
				Slippage:    10.00,
				SlippageRel: 0.03,
				MFE:         1200.00,
				MFERel:      4.0,
				MFEDate:     time.Date(2024, 2, 10, 0, 0, 0, 0, time.UTC),
				MAE:         -50.00,
				MAERel:      -0.17,
				MAEDate:     time.Date(2024, 2, 3, 0, 0, 0, 0, time.UTC),
				DailyMFE:    []float64{1.0, 2.0, 3.0, 4.0},
				DailyMAE:    []float64{-0.1, -0.17, -0.15, -0.1},
			},
		},
	}

	err = store.Reports.SaveDealListReport(ctx, createdExec.ID, reportData)
	require.NoError(t, err, "Failed to save deal list report")

	// Verify
	reports, err := store.Reports.FindBy(ctx, ReportFilters{ExecutionID: createdExec.ID, ReportType: string(ReportTypeDealList), Limit: 1})
	require.NoError(t, err)
	require.Len(t, reports, 1)
	savedReport := reports[0]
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
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "DivFarming",
		IdempotencyKey: testFixturePrefix(t) + "_test_report_key_004",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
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
	reports, err := store.Reports.FindBy(ctx, ReportFilters{ExecutionID: createdExec.ID, ReportType: string(ReportTypeDivDispersion), Limit: 1})
	require.NoError(t, err)
	require.Len(t, reports, 1)
	savedReport := reports[0]
	assert.Equal(t, ReportTypeDivDispersion, savedReport.ReportType)

	var savedData DivDispersionReportData
	err = json.Unmarshal(savedReport.Data, &savedData)
	require.NoError(t, err)
	assert.Len(t, savedData.Items, 3)
	assert.Equal(t, "2.0", savedData.Items[1].DivProfitPercent)
	assert.Equal(t, "30.0%", savedData.Items[1].DivCountPercent)
}

func TestStore_GetReportsByExecutionID(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_report_key_005",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Save multiple reports (SaveGeneralReport saves to reports_general, not reports table)
	err = store.Reports.SaveCapitalReport(ctx, createdExec.ID, &CapitalReportData{
		CapitalCurve: []CapitalPoint{{Date: time.Now(), Capital: 100000}},
	})
	require.NoError(t, err)

	err = store.Reports.SaveDealListReport(ctx, createdExec.ID, &DealListReportData{
		Deals: []DealReportItem{{Num: 1, Ticker: "SBER"}},
	})
	require.NoError(t, err)

	// Get all reports from reports table
	reports, err := store.Reports.GetReportsByExecutionID(ctx, createdExec.ID)
	require.NoError(t, err)
	assert.Len(t, reports, 2)

	// Verify types
	types := make(map[ReportType]bool)
	for _, r := range reports {
		types[r.ReportType] = true
	}
	assert.True(t, types[ReportTypeCapital])
	assert.True(t, types[ReportTypeDealList])
}

func TestStore_GetReportNotFound(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create execution first
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_report_key_006",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
	require.NoError(t, err)

	// Try to get non-existent report
	report, err := store.Reports.GetGeneralReport(ctx, createdExec.ID)
	require.NoError(t, err)
	assert.Nil(t, report)

	// Try with non-existent execution ID
	noReports, err := store.Reports.FindBy(ctx, ReportFilters{ExecutionID: "00000000-0000-0000-0000-000000000000", ReportType: string(ReportTypeGeneral)})
	require.NoError(t, err)
	assert.Len(t, noReports, 0)
}

func TestStore_ReportFindBy(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	labelStore := NewExecutionLabelStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Create execution with labels
	exec := &TradingSystemExecution{
		TSName:         "Momentum",
		IdempotencyKey: testFixturePrefix(t) + "_test_report_find_by_001",
		FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	createdExec, err := execs.CreateExecution(ctx, exec)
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

	// Save a report into reports table (SaveGeneralReport goes to reports_general, not reports)
	err = store.Reports.SaveCapitalReport(ctx, createdExec.ID, &CapitalReportData{
		CapitalCurve: []CapitalPoint{{Date: time.Now(), Capital: 100000}},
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
		ExecutionID: createdExec.ID,
		LabelNames:  []string{"strategy"},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 1)

	// Test 3: Find by label value
	reports, err = store.Reports.FindBy(ctx, ReportFilters{
		ExecutionID: createdExec.ID,
		LabelValues: []string{"strategy:momentum"},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 1)

	// Test 4: Find by multiple label values
	reports, err = store.Reports.FindBy(ctx, ReportFilters{
		ExecutionID: createdExec.ID,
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
		ExecutionID: createdExec.ID,
		Limit:       1,
	})
	require.NoError(t, err)
	assert.Len(t, reports, 1)
}

func TestStore_FindGeneralByKeyset(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Use unique TS name to avoid conflicts with existing data
	uniqueSuffix := time.Now().UnixNano()
	tsName := "FuturesUniversalClassic_" + testFixturePrefix(t)

	// Create multiple executions with reports for pagination testing
	const numExecutions = 5

	for i := 0; i < numExecutions; i++ {
		exec := &TradingSystemExecution{
			TSName:         tsName,
			IdempotencyKey: fmt.Sprintf("%s_test_keyset_%d_%03d", testFixturePrefix(t), uniqueSuffix, i),
			FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		}
		createdExec, err := execs.CreateExecution(ctx, exec)
		require.NoError(t, err)

		// Small delay to ensure different created_at timestamps
		time.Sleep(time.Millisecond)

		reportData := &GeneralReportData{
			TotalProfit:        ptrFloat64(float64(i * 1000)),
			DealCount:          reportTestPointer(i + 1),
			WinCount:           reportTestPointer(i),
			ProfitFactor:       ptrFloat64(float64(i+1) * 1.5),
			MaxDrawdownPercent: ptrFloat64((float64(i) * 2.0) / 100),
		}
		err = saveCanonicalReportFixture(ctx, t, db, createdExec.ID, reportData)
		require.NoError(t, err)
	}

	// Test 1: First page with empty cursor
	filters := GeneralReportFiltersV2{
		TSName:    tsName,
		BatchSize: 3,
		Cursor:    "",
	}
	reports, nextCursor, err := store.Reports.FindGeneralByV2(ctx, filters)
	require.NoError(t, err)
	assert.Len(t, reports, 3)
	assert.NotEmpty(t, nextCursor)

	// Verify first page has correct structure
	for _, r := range reports {
		assert.NotEmpty(t, r.ExecutionID)
		assert.NotEmpty(t, r.IdempotencyKey)
		assert.Equal(t, tsName, r.TSName)
	}

	// Test 2: Second page with cursor
	filters.Cursor = nextCursor
	reports, nextCursor2, err := store.Reports.FindGeneralByV2(ctx, filters)
	require.NoError(t, err)
	// Should have remaining records
	assert.True(t, len(reports) > 0)
	assert.True(t, len(reports) <= 2)
	// Next cursor should be empty when all data consumed
	assert.Empty(t, nextCursor2)

	// Test 3: Filter by non-existent TSName returns empty
	filters = GeneralReportFiltersV2{
		TSName:    testFixturePrefix(t) + "_Missing",
		BatchSize: 10,
		Cursor:    "",
	}
	reports, _, err = store.Reports.FindGeneralByV2(ctx, filters)
	require.NoError(t, err)
	assert.Len(t, reports, 0)

	// Test 4: Batch size larger than data - returns all records with empty next cursor
	filters = GeneralReportFiltersV2{
		TSName:    tsName,
		BatchSize: 100,
		Cursor:    "",
	}
	reports, nextCursor, err = store.Reports.FindGeneralByV2(ctx, filters)
	require.NoError(t, err)
	assert.Len(t, reports, 5)
	assert.Empty(t, nextCursor)

	// Test 5: Verify data fields are populated
	filters = GeneralReportFiltersV2{
		TSName:    tsName,
		BatchSize: 10,
		Cursor:    "",
	}
	reports, _, err = store.Reports.FindGeneralByV2(ctx, filters)
	require.NoError(t, err)
	assert.Len(t, reports, 5)

	// Check all reports have correct data
	for _, r := range reports {
		assert.NotEmpty(t, r.IdempotencyKey)
		assert.Equal(t, tsName, r.TSName)
		require.NotNil(t, r.Data.DealCount)
		assert.Greater(t, *r.Data.DealCount, 0)
	}
}

func TestStore_FindGeneralByCursor(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Use unique TS name to avoid conflicts with existing data
	uniqueSuffix := time.Now().UnixNano()
	tsName := "Cursor_" + testFixturePrefix(t)

	// Create 5 executions with reports
	const numExecutions = 5

	for i := 0; i < numExecutions; i++ {
		exec := &TradingSystemExecution{
			TSName:         tsName,
			IdempotencyKey: fmt.Sprintf("%s_cursor_test_%d_%03d", testFixturePrefix(t), uniqueSuffix, i),
			FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		}
		createdExec, err := execs.CreateExecution(ctx, exec)
		require.NoError(t, err)

		// Small delay to ensure different created_at timestamps
		time.Sleep(time.Millisecond)

		reportData := &GeneralReportData{
			TotalProfit:        ptrFloat64(float64(i * 1000)),
			DealCount:          reportTestPointer(i + 1),
			WinCount:           reportTestPointer(i),
			ProfitFactor:       ptrFloat64(float64(i+1) * 1.5),
			MaxDrawdownPercent: ptrFloat64((float64(i) * 2.0) / 100),
		}
		err = saveCanonicalReportFixture(ctx, t, db, createdExec.ID, reportData)
		require.NoError(t, err)
	}

	// Test 1: First page without cursor
	reports, _, err := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		Limit:  3,
		Cursor: "",
	})
	require.NoError(t, err)
	assert.Len(t, reports, 3)

	// Get cursor from last record
	cursor := reports[len(reports)-1].CreatedAt.Format(time.RFC3339Nano)

	// Test 2: Second page with cursor
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		Limit:  3,
		Cursor: cursor,
	})
	require.NoError(t, err)
	// Should have remaining records (max 2)
	assert.True(t, len(reports) <= 2)

	// Test 3: Filter by non-existent TSName returns empty
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: testFixturePrefix(t) + "_Missing",
		Cursor: "",
	})
	require.NoError(t, err)
	assert.Len(t, reports, 0)

	// Test 4: Cursor with non-existent data returns empty
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		Cursor: "2020-01-01T00:00:00Z",
	})
	require.NoError(t, err)
	assert.Len(t, reports, 0)
}

func TestStore_FindGeneralByV2(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Используем уникальный TS name
	uniqueSuffix := time.Now().UnixNano()
	tsName := "General_" + testFixturePrefix(t)

	// Создаём 3 execution с разными parameters
	execParams := []map[string]interface{}{
		{"ticker": "SBER", "window": "20"},
		{"ticker": "GAZP", "window": "20"},
		{"ticker": "SBER", "window": "50"},
	}

	var createdExecIDs []string
	for i, params := range execParams {
		exec := &TradingSystemExecution{
			TSName:         tsName,
			IdempotencyKey: fmt.Sprintf("%s_test_v2_%d_%d", testFixturePrefix(t), uniqueSuffix, i),
			FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
			Parameters:     params,
		}
		createdExec, err := execs.CreateExecution(ctx, exec)
		require.NoError(t, err)
		createdExecIDs = append(createdExecIDs, createdExec.ID)

		// Сохраняем general report
		reportData := &GeneralReportData{
			TotalProfit:  ptrFloat64(float64(i * 1000)),
			DealCount:    reportTestPointer(i + 1),
			WinCount:     reportTestPointer(i),
			ProfitFactor: ptrFloat64(float64(i+1) * 1.5),
		}
		err = saveCanonicalReportFixture(ctx, t, db, createdExec.ID, reportData)
		require.NoError(t, err)
	}

	// Тест 1: Поиск по одному параметру (ticker=SBER)
	// Должен найти 2 записи (SBER с window 20 и 50)
	reports, _, err := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		Parameters: map[string][]interface{}{
			"ticker": {"SBER"},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2)

	// Тест 2: Поиск по двум значениям одного параметра (ticker IN [SBER, GAZP])
	// Должен найти все 3 записи
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		Parameters: map[string][]interface{}{
			"ticker": {"SBER", "GAZP"},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 3)

	// Тест 3: Поиск по двум параметрам (ticker=SBER AND window=20)
	// Должен найти 1 запись
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		Parameters: map[string][]interface{}{
			"ticker": {"SBER"},
			"window": {"20"},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 1)
	assert.Equal(t, createdExecIDs[0], reports[0].ExecutionID)

	// Тест 4: Поиск по несуществующему параметру - должен вернуть пустой результат
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		Parameters: map[string][]interface{}{
			"ticker": {"NONEXISTENT"},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 0)

	// Тест 5: Проверяем что Parameters возвращаются в результате
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		Parameters: map[string][]interface{}{
			"ticker": {"SBER"},
		},
		Limit: 1,
	})
	require.NoError(t, err)
	require.Len(t, reports, 1)
	assert.NotNil(t, reports[0].Parameters)
	assert.Equal(t, "SBER", reports[0].Parameters["ticker"])
}

// TestStore_FindGeneralByMetrics_V2 tests filtering by metrics in FindGeneralByV2
func TestStore_FindGeneralByMetrics_V2(t *testing.T) {
	t.Parallel()
	db, cleanup := setupReportTestDB(t)
	defer cleanup()

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	uniqueSuffix := time.Now().UnixNano()
	tsName := "Metrics_" + testFixturePrefix(t)

	// Создаём 5 отчётов с разными метриками
	testReports := []struct {
		profitPercent         float64
		annualReturn          float64
		avgProfitPercent      float64
		dealCount             int
		profitFactor          float64
		recoveryFactor        float64
		maxDrawdownPercent    float64
		fixedMaxDrawdown      float64
		maxDrawdownPeriodDays int
	}{
		// Report 1: высокая прибыль
		{15.0, 18.5, 0.8, 96, 1.03, 0.15, 5.25, 1.83, 111},
		// Report 2: средняя прибыль
		{8.0, 10.0, 0.4, 50, 1.5, 1.2, 3.5, 1.0, 50},
		// Report 3: низкая прибыль
		{2.0, 2.5, 0.1, 30, 0.8, 0.5, 8.0, 2.5, 200},
		// Report 4: убыток
		{-5.0, -6.0, -0.2, 20, 0.6, -0.8, 12.0, 4.0, 300},
		// Report 5: высокая доходность
		{25.0, 30.0, 1.5, 150, 2.5, 3.0, 4.0, 0.8, 40},
	}

	var createdExecIDs []string
	for i, tr := range testReports {
		exec := &TradingSystemExecution{
			TSName:         tsName,
			IdempotencyKey: fmt.Sprintf("%s_test_metrics_%d_%d", testFixturePrefix(t), uniqueSuffix, i),
			FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		}
		createdExec, err := execs.CreateExecution(ctx, exec)
		require.NoError(t, err)
		createdExecIDs = append(createdExecIDs, createdExec.ID)

		reportData := &GeneralReportData{
			ProfitPercent:           ptrFloat64((tr.profitPercent) / 100),
			AnnualReturn:            ptrFloat64((tr.annualReturn) / 100),
			AvgProfitPercent:        ptrFloat64((tr.avgProfitPercent) / 100),
			DealCount:               reportTestPointer(tr.dealCount),
			ProfitFactor:            ptrFloat64(tr.profitFactor),
			RecoveryFactor:          ptrFloat64(tr.recoveryFactor),
			MaxDrawdownPercent:      ptrFloat64((tr.maxDrawdownPercent) / 100),
			FixedMaxDrawdownPercent: ptrFloat64((tr.fixedMaxDrawdown) / 100),
			MaxDrawdownPeriodDays:   reportTestPointer(tr.maxDrawdownPeriodDays),
		}
		err = saveCanonicalReportFixture(ctx, t, db, createdExec.ID, reportData)
		require.NoError(t, err)
	}

	// Тест 1: Фильтр по ProfitPercent >= 10
	// Report 1 (15.0) и Report 5 (25.0) — подходят
	reports, _, err := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			ProfitPercent: &ValueFilter{GTE: ptrFloat64(10.0 / 100)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с ProfitPercent >= 10 (Report 1, 5)")
	for _, r := range reports {
		require.NotNil(t, r.Data.ProfitPercent)
		assert.GreaterOrEqual(t, *r.Data.ProfitPercent, 0.10, "ProfitPercent должен быть >= 10")
	}

	// Тест 2: Фильтр по ProfitPercent <= 5
	// Report 3 (2.0) и Report 4 (-5.0) — подходят
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			ProfitPercent: &ValueFilter{LTE: ptrFloat64(5.0 / 100)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с ProfitPercent <= 5 (Report 3, 4)")
	for _, r := range reports {
		require.NotNil(t, r.Data.ProfitPercent)
		assert.LessOrEqual(t, *r.Data.ProfitPercent, 0.05, "ProfitPercent должен быть <= 5")
	}

	// Тест 3: Фильтр по AnnualReturn >= 15
	// Должен вернуть 2 записи (18.5, 30.0)
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			AnnualReturn: &ValueFilter{GTE: ptrFloat64(15.0 / 100)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с AnnualReturn >= 15")

	// Тест 4: Фильтр по DealCount >= 50
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			DealCount: &ValueFilter{GTE: ptrFloat64(50.0)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 3, "Должно быть 3 отчёта с DealCount >= 50")

	// Тест 5: Фильтр по DealCount <= 30
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			DealCount: &ValueFilter{LTE: ptrFloat64(30.0)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с DealCount <= 30")

	// Тест 6: Фильтр по ProfitFactor >= 1.0
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			ProfitFactor: &ValueFilter{GTE: ptrFloat64(1.0)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 3, "Должно быть 3 отчёта с ProfitFactor >= 1.0")

	// Тест 7: Фильтр по RecoveryFactor >= 1.0
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			RecoveryFactor: &ValueFilter{GTE: ptrFloat64(1.0)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с RecoveryFactor >= 1.0")

	// Тест 8: Фильтр по MaxDrawdownPercent <= 5.0
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			MaxDrawdownPercent: &ValueFilter{LTE: ptrFloat64(5.0 / 100)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с MaxDrawdownPercent <= 5.0")

	// Тест 9: Фильтр по FixedMaxDrawdownPercent <= 1.5
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			FixedMaxDrawdownPercent: &ValueFilter{LTE: ptrFloat64(1.5 / 100)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с FixedMaxDrawdownPercent <= 1.5")

	// Тест 10: Фильтр по MaxDrawdownPeriodDays <= 100
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			MaxDrawdownPeriodDays: &ValueFilter{LTE: ptrFloat64(100.0)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с MaxDrawdownPeriodDays <= 100")

	// Тест 11: Комбинированный фильтр - ProfitFactor >= 1.0 AND RecoveryFactor >= 1.0
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			ProfitFactor:   &ValueFilter{GTE: ptrFloat64(1.0)},
			RecoveryFactor: &ValueFilter{GTE: ptrFloat64(1.0)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с ProfitFactor >= 1.0 AND RecoveryFactor >= 1.0")

	// Тест 12: Комбинированный фильтр - AnnualReturn >= 10 AND MaxDrawdownPercent <= 6
	// Report 1: AnnualReturn=18.5, MaxDrawdownPercent=5.25 (подходит)
	// Report 5: AnnualReturn=30.0, MaxDrawdownPercent=4.0 (подходит)
	// Report 2: AnnualReturn=10.0, MaxDrawdownPercent=3.5 (подходит)
	// Итого подходят Report 1, 2, 5 - ожидаем 3
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			AnnualReturn:       &ValueFilter{GTE: ptrFloat64(10.0 / 100)},
			MaxDrawdownPercent: &ValueFilter{LTE: ptrFloat64(6.0 / 100)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 3, "Должно быть 3 отчёта с AnnualReturn >= 10 AND MaxDrawdownPercent <= 6 (Report 1, 2, 5)")

	// Тест 13: Фильтр по AvgProfitPercent >= 0.5
	// Report 1 (0.8) и Report 5 (1.5) — подходят
	reports, _, err = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			AvgProfitPercent: &ValueFilter{GTE: ptrFloat64(0.5 / 100)},
		},
	})
	require.NoError(t, err)
	assert.Len(t, reports, 2, "Должно быть 2 отчёта с AvgProfitPercent >= 0.5 (Report 1, 5)")
}

// Helper function to create float64 pointers
func ptrFloat64(f float64) *float64 {
	return &f
}

func reportTestPointer[T any](v T) *T { return &v }

// Fixture задаёт канонические значения для проверки storage/query, а не тестирует расчёт метрик.
func saveCanonicalReportFixture(ctx context.Context, t *testing.T, db *sql.DB, executionID string, data *GeneralReportData) error {
	t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	provenance := make(MetricsProvenance, len(fields))
	for name, value := range fields {
		if string(value) != "null" && name != "unavailable_reasons" {
			provenance["general."+name] = MetricProvenance{State: "canonical", Source: "test_fixture"}
		}
	}
	raw, err = json.Marshal(provenance)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `UPDATE trading_system_executions SET metrics_contract_version='t67-v1',metrics_provenance=$2 WHERE id=$1`, executionID, string(raw))
	if err != nil {
		return err
	}
	return NewReportStore(db).SaveGeneralReport(ctx, executionID, data)
}

func setReportFixtureProvenance(ctx context.Context, t *testing.T, db *sql.DB, id string, provenance MetricsProvenance) {
	t.Helper()
	raw, err := json.Marshal(provenance)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `UPDATE trading_system_executions SET metrics_contract_version='t67-v1',metrics_provenance=$2 WHERE id=$1`, id, string(raw))
	require.NoError(t, err)
}
