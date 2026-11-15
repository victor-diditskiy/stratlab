package trading_system

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

type summaryReader struct {
	data *store.GeneralReportData
	err  error
	id   string
}

func (r *summaryReader) GetGeneralReport(_ context.Context, id string) (*store.GeneralReportData, error) {
	r.id = id
	return r.data, r.err
}

func TestExecutionSummarySavedAndUnavailable(t *testing.T) {
	profit, annual, avg, dd, recovery, days := .25, .12, .003, .08, 3.125, 42
	r := &summaryReader{data: &store.GeneralReportData{ProfitPercent: &profit, AnnualReturn: &annual, AvgProfitPercent: &avg, MaxDrawdownPercent: &dd, RecoveryFactor: &recovery, MaxDrawdownPeriodDays: &days}}
	var out bytes.Buffer
	require.NoError(t, WriteExecutionSummary(context.Background(), &out, &ExecutionResult{Execution: &store.TradingSystemExecution{ID: "run"}, IsSkipped: true}, r))
	require.Equal(t, "run", r.id)
	require.Equal(t, "Общая доходность: 25.00%\nГодовая доходность: 12.00%\navg_profit_percent: 0.30%\nmax_drawdown_percent: 8.00%\nmax_drawdown_period: 42 дней\nrecovery_factor: 3.12\n", out.String())
	out.Reset()
	r.data = &store.GeneralReportData{}
	require.NoError(t, WriteExecutionSummary(context.Background(), &out, &ExecutionResult{Execution: &store.TradingSystemExecution{ID: "run"}}, r))
	require.Contains(t, out.String(), "max_drawdown_percent: н/д\n")
	zero := 0.0
	r.data.MaxDrawdownPercent = &zero
	out.Reset()
	require.NoError(t, WriteExecutionSummary(context.Background(), &out, &ExecutionResult{Execution: &store.TradingSystemExecution{ID: "run"}}, r))
	require.Contains(t, out.String(), "max_drawdown_percent: 0.00%\n")
	failure := errors.New("read failed")
	r.err = failure
	require.ErrorIs(t, WriteExecutionSummary(context.Background(), &out, &ExecutionResult{Execution: &store.TradingSystemExecution{ID: "run"}}, r), failure)
}

func TestExecutionSummaryWithoutSaving(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(1, 0, 0)
	rate := .15
	result := &ExecutionResult{ReportConfig: &report.GeneratorConfig{StartCapital: 100, From: from, To: to, RiskFreeRate: &rate, TradingDates: []time.Time{from}, GeneralReportConfig: &report.GeneralReportConfig{}}}
	var out bytes.Buffer
	require.NoError(t, WriteExecutionSummary(context.Background(), &out, result, nil))
	require.Contains(t, out.String(), "Общая доходность: 0.00%\n")
	require.Error(t, WriteExecutionSummary(context.Background(), &out, &ExecutionResult{}, nil))
}
