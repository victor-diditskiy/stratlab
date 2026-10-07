package statistic

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCanonicalRiskMetricsNumericOracle(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	returns, err := DailyReturnsFromCapital([]CapitalPoint{{Date: day, Capital: 90}, {Date: day.AddDate(0, 0, 1), Capital: 90}, {Date: day.AddDate(0, 0, 2), Capital: 108}}, 100)
	require.NoError(t, err)
	require.Equal(t, []float64{-0.1, 0, 0.2}, returns)
	result, err := CalculateRiskMetrics(returns, 0)
	require.NoError(t, err)
	check := func(expected float64, actual *float64) {
		t.Helper()
		require.NotNil(t, actual)
		require.InDelta(t, expected, *actual, 1e-12)
	}
	check(math.Sqrt(7.0/300), result.StdDev)
	check(math.Sqrt(12), result.SharpeRatio)
	check(math.Sqrt(1.0/300), result.DownsideSemideviation)
	check(math.Sqrt(84), result.SortinoRatio)
	check(math.Sqrt(17.0/2700), result.Semideviation)
	check(0, result.UpsideSemideviation)
	check(0, result.DeviationStability)
	require.Nil(t, result.StdNegativeDev)
	require.Equal(t, "insufficient_samples", result.UnavailableReasons["std_negative_dev"])
	result, err = CalculateRiskMetrics(returns, math.Pow(1.01, 252)-1)
	require.NoError(t, err)
	check(math.Sqrt(252)*(7.0/300)/math.Sqrt(7.0/300), result.SharpeRatio)
	check(math.Sqrt(0.0122/3), result.DownsideSemideviation)
	check(math.Sqrt(252)*(7.0/300)/math.Sqrt(0.0122/3), result.SortinoRatio)
}

func TestCanonicalRiskMetricsSampleBoundaries(t *testing.T) {
	empty, err := CalculateRiskMetrics(nil, 0)
	require.NoError(t, err)
	require.Len(t, empty.UnavailableReasons, 8)
	encoded, err := json.Marshal(empty)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"sortino_ratio":null`)
	for _, values := range [][]float64{{0}, {0, 0}, {0.1}, {0.1, 0.1}} {
		result, err := CalculateRiskMetrics(values, 0)
		require.NoError(t, err)
		require.Nil(t, result.SharpeRatio)
		require.Nil(t, result.SortinoRatio)
		require.NotNil(t, result.DownsideSemideviation)
		require.Zero(t, *result.DownsideSemideviation)
	}
	negative, err := CalculateRiskMetrics([]float64{-0.1}, 0)
	require.NoError(t, err)
	require.Nil(t, negative.SharpeRatio)
	require.NotNil(t, negative.SortinoRatio)
	require.InDelta(t, -math.Sqrt(252), *negative.SortinoRatio, 1e-12)
	balanced, err := CalculateRiskMetrics([]float64{-0.1, 0.1}, 0)
	require.NoError(t, err)
	require.NotNil(t, balanced.SharpeRatio)
	require.Zero(t, *balanced.SharpeRatio)
	require.NotNil(t, balanced.SortinoRatio)
	require.Zero(t, *balanced.SortinoRatio)
	constant := make([]float64, 1000)
	for i := range constant {
		constant[i] = 0.01
	}
	result, err := CalculateRiskMetrics(constant, 0)
	require.NoError(t, err)
	require.NotNil(t, result.StdDev)
	require.Zero(t, *result.StdDev)
	require.Nil(t, result.SharpeRatio)
	for _, rate := range []float64{-1, math.NaN(), math.Inf(1)} {
		_, err := CalculateRiskMetrics([]float64{0}, rate)
		require.Error(t, err)
	}
	_, err = CalculateRiskMetrics([]float64{math.NaN()}, 0)
	require.Error(t, err)
}

func TestCanonicalDailyReturnsRejectWholeInvalidSeries(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, points := range [][]CapitalPoint{
		{{Date: day, Capital: 0}, {Date: day.AddDate(0, 0, 1), Capital: 10}},
		{{Date: day, Capital: -10}, {Date: day.AddDate(0, 0, 1), Capital: 10}},
		{{Date: day, Capital: 100}, {Date: day, Capital: 101}},
	} {
		returns, err := DailyReturnsFromCapital(points, 100)
		require.Error(t, err)
		require.Nil(t, returns)
	}
	returns, err := DailyReturnsFromCapital([]CapitalPoint{{Date: day, Capital: 0}}, 100)
	require.NoError(t, err)
	require.Equal(t, []float64{-1}, returns, "предыдущий equity последнего дня положителен")
	result, err := RiskMetricsFromCapital([]CapitalPoint{{Date: day, Capital: 0}, {Date: day.AddDate(0, 0, 1), Capital: 10}}, 100, 0)
	require.NoError(t, err)
	require.Len(t, result.UnavailableReasons, 8)
	for _, reason := range result.UnavailableReasons {
		require.Equal(t, "invalid_equity", reason)
	}
	require.Nil(t, result.SharpeRatio)
	require.Nil(t, result.DownsideSemideviation)
}

func TestCanonicalCompoundedReturnExactPeriod(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	annual := CompoundedReturn(0.5, from, from.Add(4380*time.Hour), 365)
	require.NotNil(t, annual)
	require.InDelta(t, 1.25, *annual, 1e-12)
	monthly := CompoundedReturn(0.5, from, from.Add(30*24*time.Hour), 30)
	require.NotNil(t, monthly)
	require.InDelta(t, 0.5, *monthly, 1e-12)
	zeroCapital := CompoundedReturn(-1, from, from.Add(time.Hour), 365)
	require.NotNil(t, zeroCapital)
	require.Equal(t, -1.0, *zeroCapital)
	require.Nil(t, CompoundedReturn(-1.01, from, from.Add(time.Hour), 365))
	require.Nil(t, CompoundedReturn(0.1, from, from, 365))
	require.Nil(t, CompoundedReturn(1e200, from, from.Add(time.Hour), 365))
}
