package store

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func openMetricsTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close metrics test database: %v", err)
		}
	})
	require.NoError(t, db.Ping())
	return db
}

func cleanupMetricsTestExecutions(t *testing.T, db *sql.DB, tsName string) {
	t.Helper()
	t.Cleanup(func() {
		for _, query := range []string{
			`DELETE FROM deals WHERE execution_id IN (SELECT id FROM trading_system_executions WHERE ts_name=$1)`,
			`DELETE FROM reports WHERE execution_id IN (SELECT id FROM trading_system_executions WHERE ts_name=$1)`,
			`DELETE FROM reports_general WHERE execution_id IN (SELECT id FROM trading_system_executions WHERE ts_name=$1)`,
			`DELETE FROM trading_system_executions WHERE ts_name=$1`,
		} {
			runFixtureCleanup(func() error {
				_, err := db.Exec(query, tsName)
				return err
			}, func(err error) {
				t.Errorf("cleanup metrics fixtures for %q: %v", tsName, err)
			})
		}
	})
}

func runFixtureCleanup(cleanup func() error, report func(error)) {
	if err := cleanup(); err != nil {
		report(err)
	}
}

func TestRunFixtureCleanupReportsFailure(t *testing.T) {
	var reported error
	runFixtureCleanup(func() error { return sql.ErrNoRows }, func(err error) { reported = err })
	require.ErrorIs(t, reported, sql.ErrNoRows)
}

// TestMetricsFilterV2_ProfitPercent tests filtering by ProfitPercent
func TestMetricsFilterV2_ProfitPercent(t *testing.T) {
	tests := []struct {
		name        string
		filter      *ValueFilter
		wantCount   int
		description string
	}{
		{
			name:        "GTE 10 - высокая прибыль",
			filter:      &ValueFilter{GTE: ptrFloat64(10.0)},
			wantCount:   2, // >= 10: 15.0, 25.0
			description: "отчёты с ProfitPercent >= 10",
		},
		{
			name:        "GTE 20 - только высокая",
			filter:      &ValueFilter{GTE: ptrFloat64(20.0)},
			wantCount:   1, // 25.0
			description: "отчёты с ProfitPercent >= 20",
		},
		{
			name:        "LTE 5 - низкая прибыль или убыток",
			filter:      &ValueFilter{LTE: ptrFloat64(5.0)},
			wantCount:   2, // <= 5: 2.0, -5.0
			description: "отчёты с ProfitPercent <= 5",
		},
		{
			name:        "LTE 0 - только убытки",
			filter:      &ValueFilter{LTE: ptrFloat64(0.0)},
			wantCount:   1, // -5.0
			description: "отчёты с ProfitPercent <= 0",
		},
		{
			name:        "GTE 0 AND LTE 10 - средняя прибыль",
			filter:      nil, // комбинированный ниже
			wantCount:   2,   // 0 <= x <= 10: 8.0, 2.0
			description: "отчёты с 0 <= ProfitPercent <= 10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMetricsTestDB(t)

			store := NewStore(db)
			execs := NewExecutionStore(db)
			ctx := context.Background()

			tsName := "Metrics_" + testFixtureInvocationPrefix(t)
			cleanupMetricsTestExecutions(t, db, tsName)

			// Создаём тестовые данные
			testData := []float64{15.0, 8.0, 2.0, -5.0, 25.0}
			for i, profit := range testData {
				exec := &TradingSystemExecution{
					TSName:         tsName,
					IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
					FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				}
				createdExec, err := execs.CreateExecution(ctx, exec)
				require.NoError(t, err)
				require.NotNil(t, createdExec)
				require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
					ProfitPercent: t67ReportPointer[float64](profit),
				}))
			}

			var reports []*GeneralReport
			if tt.filter != nil {
				reports, _, _ = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
					TSName: tsName,
					ByMetrics: &FilterByMetrics{
						ProfitPercent: tt.filter,
					},
				})
			} else {
				// Комбинированный фильтр 0 <= x <= 10
				gte := ptrFloat64(0.0)
				lte := ptrFloat64(10.0)
				reports, _, _ = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
					TSName: tsName,
					ByMetrics: &FilterByMetrics{
						ProfitPercent: &ValueFilter{GTE: gte, LTE: lte},
					},
				})
			}

			assert.Len(t, reports, tt.wantCount, tt.description)
		})
	}
}

// TestMetricsFilterV2_AnnualReturn tests filtering by AnnualReturn
func TestMetricsFilterV2_AnnualReturn(t *testing.T) {
	tests := []struct {
		name        string
		filter      *ValueFilter
		wantCount   int
		description string
	}{
		{
			name:        "GTE 15 - высокая годовая доходность",
			filter:      &ValueFilter{GTE: ptrFloat64(15.0)},
			wantCount:   2, // 18.5, 30.0
			description: "отчёты с AnnualReturn >= 15",
		},
		{
			name:        "GTE 5 - положительная доходность",
			filter:      &ValueFilter{GTE: ptrFloat64(5.0)},
			wantCount:   3, // 18.5, 10.0, 2.5, 30.0 - те где >= 5: 18.5, 10.0, 30.0 = 3
			description: "отчёты с AnnualReturn >= 5",
		},
		{
			name:        "LTE 5 - низкая доходность",
			filter:      &ValueFilter{LTE: ptrFloat64(5.0)},
			wantCount:   2, // 2.5, -6.0
			description: "отчёты с AnnualReturn <= 5",
		},
		{
			name:        "LTE 0 - убыток",
			filter:      &ValueFilter{LTE: ptrFloat64(0.0)},
			wantCount:   1, // -6.0
			description: "отчёты с AnnualReturn <= 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMetricsTestDB(t)

			store := NewStore(db)
			execs := NewExecutionStore(db)
			ctx := context.Background()

			tsName := "Metrics_" + testFixtureInvocationPrefix(t)
			cleanupMetricsTestExecutions(t, db, tsName)

			// annualReturn: 18.5, 10.0, 2.5, -6.0, 30.0
			testData := []float64{18.5, 10.0, 2.5, -6.0, 30.0}
			for i, val := range testData {
				exec := &TradingSystemExecution{
					TSName:         tsName,
					IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
					FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				}
				createdExec, err := execs.CreateExecution(ctx, exec)
				require.NoError(t, err)
				require.NotNil(t, createdExec)
				require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
					AnnualReturn: t67ReportPointer[float64](val),
				}))
			}

			reports, _, _ := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
				TSName: tsName,
				ByMetrics: &FilterByMetrics{
					AnnualReturn: tt.filter,
				},
			})

			assert.Len(t, reports, tt.wantCount, tt.description)
		})
	}
}

// TestMetricsFilterV2_AvgProfitPercent tests filtering by AvgProfitPercent
func TestMetricsFilterV2_AvgProfitPercent(t *testing.T) {
	tests := []struct {
		name        string
		filter      *ValueFilter
		wantCount   int
		description string
	}{
		{
			name:        "GTE 0.5 - высокая средняя прибыль",
			filter:      &ValueFilter{GTE: ptrFloat64(0.5)},
			wantCount:   2, // >= 0.5: 0.8, 1.5
			description: "отчёты с AvgProfitPercent >= 0.5",
		},
		{
			name:        "GTE 0.2 - средняя прибыль",
			filter:      &ValueFilter{GTE: ptrFloat64(0.2)},
			wantCount:   3, // 0.8, 0.4 >= 0.2, 1.5
			description: "отчёты с AvgProfitPercent >= 0.2",
		},
		{
			name:        "LTE 0.2 - низкая средняя прибыль",
			filter:      &ValueFilter{LTE: ptrFloat64(0.2)},
			wantCount:   2, // <= 0.2: 0.1, -0.2
			description: "отчёты с AvgProfitPercent <= 0.2",
		},
		{
			name:        "GTE 0 - положительная средняя прибыль",
			filter:      &ValueFilter{GTE: ptrFloat64(0.0)},
			wantCount:   4, // >= 0: 0.8, 0.4, 0.1, 1.5
			description: "отчёты с AvgProfitPercent >= 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMetricsTestDB(t)

			store := NewStore(db)
			execs := NewExecutionStore(db)
			ctx := context.Background()

			tsName := "Metrics_" + testFixtureInvocationPrefix(t)
			cleanupMetricsTestExecutions(t, db, tsName)

			// avgProfitPercent: 0.8, 0.4, 0.1, -0.2, 1.5
			testData := []float64{0.8, 0.4, 0.1, -0.2, 1.5}
			for i, val := range testData {
				exec := &TradingSystemExecution{
					TSName:         tsName,
					IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
					FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				}
				createdExec, err := execs.CreateExecution(ctx, exec)
				require.NoError(t, err)
				require.NotNil(t, createdExec)
				require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
					AvgProfitPercent: t67ReportPointer[float64](val),
				}))
			}

			reports, _, _ := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
				TSName: tsName,
				ByMetrics: &FilterByMetrics{
					AvgProfitPercent: tt.filter,
				},
			})

			assert.Len(t, reports, tt.wantCount, tt.description)
		})
	}
}

// TestMetricsFilterV2_DealCount tests filtering by DealCount
func TestMetricsFilterV2_DealCount(t *testing.T) {
	tests := []struct {
		name        string
		filter      *ValueFilter
		wantCount   int
		description string
	}{
		{
			name:        "GTE 50 - много сделок",
			filter:      &ValueFilter{GTE: ptrFloat64(50.0)},
			wantCount:   3, // >= 50: 96, 50, 150
			description: "отчёты с DealCount >= 50",
		},
		{
			name:        "GTE 100 - очень много сделок",
			filter:      &ValueFilter{GTE: ptrFloat64(100.0)},
			wantCount:   1, // >= 100: 150
			description: "отчёты с DealCount >= 100",
		},
		{
			name:        "LTE 30 - мало сделок",
			filter:      &ValueFilter{LTE: ptrFloat64(30.0)},
			wantCount:   2, // 30, 20
			description: "отчёты с DealCount <= 30",
		},
		{
			name:        "LTE 25 - очень мало сделок",
			filter:      &ValueFilter{LTE: ptrFloat64(25.0)},
			wantCount:   1, // 20
			description: "отчёты с DealCount <= 25",
		},
		{
			name:        "GTE 20 AND LTE 50",
			filter:      nil,
			wantCount:   3,
			description: "отчёты с 20 <= DealCount <= 50",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMetricsTestDB(t)

			store := NewStore(db)
			execs := NewExecutionStore(db)
			ctx := context.Background()

			tsName := "Metrics_" + testFixtureInvocationPrefix(t)
			cleanupMetricsTestExecutions(t, db, tsName)

			// dealCount: 96, 50, 30, 20, 150
			testData := []int{96, 50, 30, 20, 150}
			for i, val := range testData {
				exec := &TradingSystemExecution{
					TSName:         tsName,
					IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
					FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				}
				createdExec, err := execs.CreateExecution(ctx, exec)
				require.NoError(t, err)
				require.NotNil(t, createdExec)
				require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
					DealCount: t67ReportPointer[int](val),
				}))
			}

			var reports []*GeneralReport
			if tt.filter != nil {
				reports, _, _ = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
					TSName: tsName,
					ByMetrics: &FilterByMetrics{
						DealCount: tt.filter,
					},
				})
			} else {
				gte := ptrFloat64(20.0)
				lte := ptrFloat64(50.0)
				reports, _, _ = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
					TSName: tsName,
					ByMetrics: &FilterByMetrics{
						DealCount: &ValueFilter{GTE: gte, LTE: lte},
					},
				})
			}

			assert.Len(t, reports, tt.wantCount, tt.description)
		})
	}
}

// TestMetricsFilterV2_ProfitFactor tests filtering by ProfitFactor
func TestMetricsFilterV2_ProfitFactor(t *testing.T) {
	tests := []struct {
		name        string
		filter      *ValueFilter
		wantCount   int
		description string
	}{
		{
			name:        "GTE 1.0 - прибыльная стратегия",
			filter:      &ValueFilter{GTE: ptrFloat64(1.0)},
			wantCount:   3, // 1.03, 1.5, 2.5
			description: "отчёты с ProfitFactor >= 1.0",
		},
		{
			name:        "GTE 1.5 - хороший profit factor",
			filter:      &ValueFilter{GTE: ptrFloat64(1.5)},
			wantCount:   2, // 1.5, 2.5
			description: "отчёты с ProfitFactor >= 1.5",
		},
		{
			name:        "LTE 1.0 - убыточная стратегия",
			filter:      &ValueFilter{LTE: ptrFloat64(1.0)},
			wantCount:   2, // 0.8, 0.6
			description: "отчёты с ProfitFactor <= 1.0",
		},
		{
			name:        "GTE 1.0 AND LTE 2.0",
			filter:      nil,
			wantCount:   2,
			description: "отчёты с 1.0 <= ProfitFactor <= 2.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMetricsTestDB(t)

			store := NewStore(db)
			execs := NewExecutionStore(db)
			ctx := context.Background()

			tsName := "Metrics_" + testFixtureInvocationPrefix(t)
			cleanupMetricsTestExecutions(t, db, tsName)

			// profitFactor: 1.03, 1.5, 0.8, 0.6, 2.5
			testData := []float64{1.03, 1.5, 0.8, 0.6, 2.5}
			for i, val := range testData {
				exec := &TradingSystemExecution{
					TSName:         tsName,
					IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
					FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				}
				createdExec, err := execs.CreateExecution(ctx, exec)
				require.NoError(t, err)
				require.NotNil(t, createdExec)
				require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
					ProfitFactor: t67ReportPointer[float64](val),
				}))
			}

			var reports []*GeneralReport
			if tt.filter != nil {
				reports, _, _ = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
					TSName: tsName,
					ByMetrics: &FilterByMetrics{
						ProfitFactor: tt.filter,
					},
				})
			} else {
				gte := ptrFloat64(1.0)
				lte := ptrFloat64(2.0)
				reports, _, _ = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
					TSName: tsName,
					ByMetrics: &FilterByMetrics{
						ProfitFactor: &ValueFilter{GTE: gte, LTE: lte},
					},
				})
			}

			assert.Len(t, reports, tt.wantCount, tt.description)
		})
	}
}

// TestMetricsFilterV2_RecoveryFactor tests filtering by RecoveryFactor
func TestMetricsFilterV2_RecoveryFactor(t *testing.T) {
	tests := []struct {
		name        string
		filter      *ValueFilter
		wantCount   int
		description string
	}{
		{
			name:        "GTE 1.0 - хорошее восстановление",
			filter:      &ValueFilter{GTE: ptrFloat64(1.0)},
			wantCount:   2, // 1.2, 3.0
			description: "отчёты с RecoveryFactor >= 1.0",
		},
		{
			name:        "GTE 2.0 - отличное восстановление",
			filter:      &ValueFilter{GTE: ptrFloat64(2.0)},
			wantCount:   1, // 3.0
			description: "отчёты с RecoveryFactor >= 2.0",
		},
		{
			name:        "LTE 1.0 - слабое восстановление",
			filter:      &ValueFilter{LTE: ptrFloat64(1.0)},
			wantCount:   3, // 0.15, 0.5, -0.8
			description: "отчёты с RecoveryFactor <= 1.0",
		},
		{
			name:        "GTE 0 - положительное восстановление",
			filter:      &ValueFilter{GTE: ptrFloat64(0.0)},
			wantCount:   4, // >= 0: 0.15, 0.5, 1.2, 3.0
			description: "отчёты с RecoveryFactor >= 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMetricsTestDB(t)

			store := NewStore(db)
			execs := NewExecutionStore(db)
			ctx := context.Background()

			tsName := "Metrics_" + testFixtureInvocationPrefix(t)
			cleanupMetricsTestExecutions(t, db, tsName)

			// recoveryFactor: 0.15, 1.2, 0.5, -0.8, 3.0
			testData := []float64{0.15, 1.2, 0.5, -0.8, 3.0}
			for i, val := range testData {
				exec := &TradingSystemExecution{
					TSName:         tsName,
					IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
					FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				}
				createdExec, err := execs.CreateExecution(ctx, exec)
				require.NoError(t, err)
				require.NotNil(t, createdExec)
				require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
					RecoveryFactor: t67ReportPointer[float64](val),
				}))
			}

			reports, _, _ := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
				TSName: tsName,
				ByMetrics: &FilterByMetrics{
					RecoveryFactor: tt.filter,
				},
			})

			assert.Len(t, reports, tt.wantCount, tt.description)
		})
	}
}

// TestMetricsFilterV2_MaxDrawdownPercent tests filtering by MaxDrawdownPercent
func TestMetricsFilterV2_MaxDrawdownPercent(t *testing.T) {
	tests := []struct {
		name        string
		filter      *ValueFilter
		wantCount   int
		description string
	}{
		{
			name:        "LTE 5.0 - приемлемая просадка",
			filter:      &ValueFilter{LTE: ptrFloat64(5.0)},
			wantCount:   2, // 5.25, 3.5, 4.0 -> <= 5.0: 3.5, 4.0 = 2
			description: "отчёты с MaxDrawdownPercent <= 5.0",
		},
		{
			name:        "LTE 4.0 - малая просадка",
			filter:      &ValueFilter{LTE: ptrFloat64(4.0)},
			wantCount:   2, // <= 4.0: 3.5, 4.0
			description: "отчёты с MaxDrawdownPercent <= 4.0",
		},
		{
			name:        "GTE 5.0 - высокая просадка",
			filter:      &ValueFilter{GTE: ptrFloat64(5.0)},
			wantCount:   3, // 5.25, 8.0, 12.0
			description: "отчёты с MaxDrawdownPercent >= 5.0",
		},
		{
			name:        "GTE 10.0 - критическая просадка",
			filter:      &ValueFilter{GTE: ptrFloat64(10.0)},
			wantCount:   1, // 12.0
			description: "отчёты с MaxDrawdownPercent >= 10.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMetricsTestDB(t)

			store := NewStore(db)
			execs := NewExecutionStore(db)
			ctx := context.Background()

			tsName := "Metrics_" + testFixtureInvocationPrefix(t)
			cleanupMetricsTestExecutions(t, db, tsName)

			// maxDrawdownPercent: 5.25, 3.5, 8.0, 12.0, 4.0
			testData := []float64{5.25, 3.5, 8.0, 12.0, 4.0}
			for i, val := range testData {
				exec := &TradingSystemExecution{
					TSName:         tsName,
					IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
					FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				}
				createdExec, err := execs.CreateExecution(ctx, exec)
				require.NoError(t, err)
				require.NotNil(t, createdExec)
				require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
					MaxDrawdownPercent: t67ReportPointer[float64](val),
				}))
			}

			reports, _, _ := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
				TSName: tsName,
				ByMetrics: &FilterByMetrics{
					MaxDrawdownPercent: tt.filter,
				},
			})

			assert.Len(t, reports, tt.wantCount, tt.description)
		})
	}
}

// TestMetricsFilterV2_FixedMaxDrawdownPercent tests filtering by FixedMaxDrawdownPercent
func TestMetricsFilterV2_FixedMaxDrawdownPercent(t *testing.T) {
	tests := []struct {
		name        string
		filter      *ValueFilter
		wantCount   int
		description string
	}{
		{
			name:        "LTE 1.5 - малая фиксированная просадка",
			filter:      &ValueFilter{LTE: ptrFloat64(1.5)},
			wantCount:   2, // 1.83, 1.0, 0.8 -> <= 1.5: 1.0, 0.8 = 2
			description: "отчёты с FixedMaxDrawdownPercent <= 1.5",
		},
		{
			name:        "LTE 1.0 - минимальная просадка",
			filter:      &ValueFilter{LTE: ptrFloat64(1.0)},
			wantCount:   2, // 1.0, 0.8
			description: "отчёты с FixedMaxDrawdownPercent <= 1.0",
		},
		{
			name:        "GTE 1.5 - высокая фиксированная просадка",
			filter:      &ValueFilter{GTE: ptrFloat64(1.5)},
			wantCount:   3, // >= 1.5: 1.83, 2.5, 4.0
			description: "отчёты с FixedMaxDrawdownPercent >= 1.5",
		},
		{
			name:        "GTE 3.0 - критическая просадка",
			filter:      &ValueFilter{GTE: ptrFloat64(3.0)},
			wantCount:   1, // 4.0
			description: "отчёты с FixedMaxDrawdownPercent >= 3.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMetricsTestDB(t)

			store := NewStore(db)
			execs := NewExecutionStore(db)
			ctx := context.Background()

			tsName := "Metrics_" + testFixtureInvocationPrefix(t)
			cleanupMetricsTestExecutions(t, db, tsName)

			// fixedMaxDrawdownPercent: 1.83, 1.0, 2.5, 4.0, 0.8
			testData := []float64{1.83, 1.0, 2.5, 4.0, 0.8}
			for i, val := range testData {
				exec := &TradingSystemExecution{
					TSName:         tsName,
					IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
					FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				}
				createdExec, err := execs.CreateExecution(ctx, exec)
				require.NoError(t, err)
				require.NotNil(t, createdExec)
				require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
					FixedMaxDrawdownPercent: t67ReportPointer[float64](val),
				}))
			}

			reports, _, _ := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
				TSName: tsName,
				ByMetrics: &FilterByMetrics{
					FixedMaxDrawdownPercent: tt.filter,
				},
			})

			assert.Len(t, reports, tt.wantCount, tt.description)
		})
	}
}

// TestMetricsFilterV2_MaxDrawdownPeriodDays tests filtering by MaxDrawdownPeriodDays
func TestMetricsFilterV2_MaxDrawdownPeriodDays(t *testing.T) {
	tests := []struct {
		name        string
		filter      *ValueFilter
		wantCount   int
		description string
	}{
		{
			name:        "LTE 100 - короткий период восстановления",
			filter:      &ValueFilter{LTE: ptrFloat64(100.0)},
			wantCount:   2, // 111, 50, 40 -> <= 100: 50, 40 = 2
			description: "отчёты с MaxDrawdownPeriodDays <= 100",
		},
		{
			name:        "LTE 60 - быстрое восстановление",
			filter:      &ValueFilter{LTE: ptrFloat64(60.0)},
			wantCount:   2, // <= 60: 50, 40
			description: "отчёты с MaxDrawdownPeriodDays <= 60",
		},
		{
			name:        "GTE 100 - долгий период восстановления",
			filter:      &ValueFilter{GTE: ptrFloat64(100.0)},
			wantCount:   3, // 111, 200, 300
			description: "отчёты с MaxDrawdownPeriodDays >= 100",
		},
		{
			name:        "GTE 200 - очень долгое восстановление",
			filter:      &ValueFilter{GTE: ptrFloat64(200.0)},
			wantCount:   2, // 200, 300
			description: "отчёты с MaxDrawdownPeriodDays >= 200",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openMetricsTestDB(t)

			store := NewStore(db)
			execs := NewExecutionStore(db)
			ctx := context.Background()

			tsName := "Metrics_" + testFixtureInvocationPrefix(t)
			cleanupMetricsTestExecutions(t, db, tsName)

			// maxDrawdownPeriodDays: 111, 50, 200, 300, 40
			testData := []int{111, 50, 200, 300, 40}
			for i, val := range testData {
				exec := &TradingSystemExecution{
					TSName:         tsName,
					IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
					FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				}
				createdExec, err := execs.CreateExecution(ctx, exec)
				require.NoError(t, err)
				require.NotNil(t, createdExec)
				require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
					MaxDrawdownPeriodDays: t67ReportPointer[int](val),
				}))
			}

			reports, _, _ := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
				TSName: tsName,
				ByMetrics: &FilterByMetrics{
					MaxDrawdownPeriodDays: tt.filter,
				},
			})

			assert.Len(t, reports, tt.wantCount, tt.description)
		})
	}
}

// TestMetricsFilterV2_CombinedFilters tests combined metric filters
func TestMetricsFilterV2_CombinedFilters(t *testing.T) {
	db := openMetricsTestDB(t)

	store := NewStore(db)
	execs := NewExecutionStore(db)
	ctx := context.Background()

	tsName := "Metrics_" + testFixtureInvocationPrefix(t)
	cleanupMetricsTestExecutions(t, db, tsName)

	// Создаём 5 отчётов с разными метриками:
	// profitPercent, annualReturn, profitFactor, maxDrawdownPercent
	// 1: 15.0, 18.5, 1.03, 5.25 - высокая прибыль, высокая просадка
	// 2: 8.0, 10.0, 1.5, 3.5 - средняя прибыль, низкая просадка
	// 3: 2.0, 2.5, 0.8, 8.0 - низкая прибыль, высокая просадка
	// 4: -5.0, -6.0, 0.6, 12.0 - убыток
	// 5: 25.0, 30.0, 2.5, 4.0 - высокая прибыль, низкая просадка

	testData := []struct {
		profitPercent      float64
		annualReturn       float64
		profitFactor       float64
		maxDrawdownPercent float64
	}{
		{15.0, 18.5, 1.03, 5.25},
		{8.0, 10.0, 1.5, 3.5},
		{2.0, 2.5, 0.8, 8.0},
		{-5.0, -6.0, 0.6, 12.0},
		{25.0, 30.0, 2.5, 4.0},
	}

	for i, td := range testData {
		exec := &TradingSystemExecution{
			TSName:         tsName,
			IdempotencyKey: fmt.Sprintf("%s_test_%d", testFixtureInvocationPrefix(t), i),
			FromDate:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			ToDate:         time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		}
		createdExec, err := execs.CreateExecution(ctx, exec)
		require.NoError(t, err)
		require.NotNil(t, createdExec)
		require.NoError(t, store.Reports.SaveGeneralReport(ctx, createdExec.ID, &GeneralReportData{
			ProfitPercent:      t67ReportPointer[float64](td.profitPercent),
			AnnualReturn:       t67ReportPointer[float64](td.annualReturn),
			ProfitFactor:       t67ReportPointer[float64](td.profitFactor),
			MaxDrawdownPercent: t67ReportPointer[float64](td.maxDrawdownPercent),
		}))
	}

	// Тест 1: ProfitFactor >= 1.0 AND RecoveryFactor >= 1.0
	// profitFactor >= 1.0: 1.03, 1.5, 2.5
	// Но recovery у нас нет, используем annualReturn >= 10
	reports, _, _ := store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			ProfitFactor: &ValueFilter{GTE: ptrFloat64(1.0)},
			AnnualReturn: &ValueFilter{GTE: ptrFloat64(10.0)},
		},
	})
	assert.Len(t, reports, 3, "ProfitFactor >= 1.0 AND AnnualReturn >= 10")

	// Тест 2: High return + Low drawdown
	reports, _, _ = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			AnnualReturn:       &ValueFilter{GTE: ptrFloat64(10.0)},
			MaxDrawdownPercent: &ValueFilter{LTE: ptrFloat64(5.0)},
		},
	})
	assert.Len(t, reports, 2, "AnnualReturn >= 10 AND MaxDrawdownPercent <= 5")

	// Тест 3: ProfitPercent >= 5 AND ProfitFactor >= 1.0
	reports, _, _ = store.Reports.FindGeneralByV2(ctx, GeneralReportFiltersV2{
		TSName: tsName,
		ByMetrics: &FilterByMetrics{
			ProfitPercent: &ValueFilter{GTE: ptrFloat64(5.0)},
			ProfitFactor:  &ValueFilter{GTE: ptrFloat64(1.0)},
		},
	})
	assert.Len(t, reports, 3, "ProfitPercent >= 5 AND ProfitFactor >= 1.0")
}
