package trading_system

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// TestExecutionSummaryContextThroughExecutor воспроизводит отсутствующий контекст
// несохраняющего запуска и проверяет режим отчёта, используемый FuturesSimple CLI.
func TestExecutionSummaryContextThroughExecutor(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 2)
	capital, rate := 100.0, 0.15
	ts := &t67DirectTS{
		t:      t,
		config: &t67DirectConfig{values: MetricsConfigValues{StartCapital: &capital, RiskFreeRate: &rate, From: &from, To: &to}},
		facts:  []*store.Deal{},
	}
	executor := NewTradingSystemExecutor(nil, nil, nil, nil, t67DirectDates{dates: []time.Time{from, from.AddDate(0, 0, 1)}})
	ctx := context.Background()
	missing, err := executor.execute(ctx, ts)
	require.NoError(t, err)
	require.Nil(t, missing.Execution)
	require.Nil(t, missing.ReportConfig)
	var out bytes.Buffer
	require.EqualError(t, WriteExecutionSummary(ctx, &out, missing, nil), "report context is required for execution summary")

	// WithReportOutput создаёт контекст даже при saving=false/false и без persistence stores.
	result, err := executor.WithReportOutput().execute(ctx, ts)
	require.NoError(t, err)
	require.Nil(t, result.Execution)
	require.NotNil(t, result.ReportConfig)
	require.NotNil(t, result.ReportConfig.GeneralReportConfig)
	require.NoError(t, WriteExecutionSummary(ctx, &out, result, nil))
	require.Contains(t, out.String(), "Общая доходность: 0.00%")
	require.False(t, executor.writeCSV, "копия executor не должна менять базовый экземпляр")
}
