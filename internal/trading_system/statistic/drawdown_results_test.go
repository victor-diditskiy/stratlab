package statistic

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestCanonicalDrawdownsIndependentMaximaAndScale(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, scale := range []float64{1, 10} {
		points := []CapitalPoint{{Date: from, Capital: 80 * scale}, {Date: from.AddDate(0, 0, 1), Capital: 200 * scale}, {Date: from.AddDate(0, 0, 2), Capital: 170 * scale}}
		result, err := CalculateDrawdowns(points, 100*scale, from)
		require.NoError(t, err)
		require.Equal(t, 30*scale, result.MaxDrawdown)
		require.Equal(t, 0.2, result.MaxDrawdownFraction)
		require.NotNil(t, result.MaxDrawdownDate)
		require.Equal(t, points[2].Date, *result.MaxDrawdownDate)
		annual := CompoundedReturn(0.7, from, from.Add(365*24*time.Hour), 365)
		calmar := CalmarRatio(annual, &result.MaxDrawdownFraction)
		require.NotNil(t, calmar)
		require.InDelta(t, 3.5, *calmar, 1e-12)
	}
	zero := 0.0
	require.Nil(t, CalmarRatio(&zero, &zero))
	require.Nil(t, CalmarRatio(nil, &zero))
}

func TestCanonicalDrawdownPeriodsInitialPeakRecoveryAndTies(t *testing.T) {
	from := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	day := from.Truncate(24 * time.Hour)
	points := []CapitalPoint{{Date: day, Capital: 90}, {Date: day.AddDate(0, 0, 2), Capital: 100}, {Date: day.AddDate(0, 0, 3), Capital: 100}, {Date: day.AddDate(0, 0, 4), Capital: 80}, {Date: day.AddDate(0, 0, 5), Capital: 100}}
	result, err := CalculateDrawdowns(points, 100, from)
	require.NoError(t, err)
	require.Equal(t, 2, result.PeriodDays)
	require.NotNil(t, result.PeriodStart)
	require.Equal(t, day, *result.PeriodStart)
	require.Equal(t, day.AddDate(0, 0, 2), *result.PeriodEnd, "равная длительность сохраняет первый период")
	unfinished, err := CalculateDrawdowns(points[:4], 100, from)
	require.NoError(t, err)
	require.Equal(t, 2, unfinished.PeriodDays)
	longer := append(append([]CapitalPoint{}, points[:4]...), CapitalPoint{Date: day.AddDate(0, 0, 7), Capital: 90})
	unfinished, err = CalculateDrawdowns(longer, 100, from)
	require.NoError(t, err)
	require.Equal(t, 4, unfinished.PeriodDays)
	require.Equal(t, day.AddDate(0, 0, 3), *unfinished.PeriodStart)
	require.Equal(t, day.AddDate(0, 0, 7), *unfinished.PeriodEnd)
	flat, err := CalculateDrawdowns([]CapitalPoint{{Date: day, Capital: 100}}, 100, from)
	require.NoError(t, err)
	require.Nil(t, flat.MaxDrawdownDate)
	require.Nil(t, flat.PeriodStart)
	require.Zero(t, flat.PeriodDays)
}

func TestCanonicalCapitalCurveUTCDedupBoundariesAndNoFallback(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 3)
	zone := time.FixedZone("UTC+3", 3*60*60)
	calendar := []time.Time{to, from.In(zone), from, from.AddDate(0, 0, -1), to.AddDate(0, 0, 1)}
	list := []*deals.Deal{{InDate: from.AddDate(0, 0, -1), OutDate: from.Add(time.Hour), Profit: -10}, {InDate: from, OutDate: to, Profit: 18}}
	points, err := BuildCanonicalCapitalCurve(list, 100, calendar, from.In(zone), to.In(zone))
	require.NoError(t, err)
	require.Equal(t, []CapitalPoint{{Date: from, Capital: 90}, {Date: to, Capital: 108}}, points)
	require.Equal(t, to, calendar[0], "input calendar must not be sorted in place")
	returns, err := DailyReturnsFromCapital(points, 100)
	require.NoError(t, err)
	require.Equal(t, []float64{-0.1, 0.2}, returns)
	_, err = BuildCanonicalCapitalCurve(list, 100, nil, from, to)
	require.ErrorContains(t, err, "missing trading calendar")
	empty, err := BuildCanonicalCapitalCurve(nil, 100, []time.Time{}, from, to)
	require.NoError(t, err)
	require.Empty(t, empty)
	flat, err := BuildCanonicalCapitalCurve(nil, 100, calendar, from, to)
	require.NoError(t, err)
	require.Equal(t, []CapitalPoint{{Date: from, Capital: 100}, {Date: to, Capital: 100}}, flat)
}
