package trading_system

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func TestReportMetricContextKeepsExplicitZeroRate(t *testing.T) {
	zeroRate, capital := 0.0, 100.0
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	context := ReportMetricContext{Version: store.MetricsContractV1, RiskFreeRate: &zeroRate, StartCapital: &capital, From: &from, To: &to}

	require.NoError(t, context.Validate())
	require.NotNil(t, context.RiskFreeRate)
	require.Zero(t, *context.RiskFreeRate)
	context.RiskFreeRate = nil
	require.Nil(t, context.RiskFreeRate)
}

func TestReportMetricContextRequiresCalendarSource(t *testing.T) {
	date := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	rate, capital := 0.0, 100.0
	to := date.AddDate(0, 0, 1)
	context := ReportMetricContext{Version: store.MetricsContractV1, RiskFreeRate: &rate, StartCapital: &capital, From: &date, To: &to, Calendar: &store.MetricCalendar{Dates: []time.Time{date}}}
	require.Error(t, context.Validate())
}
