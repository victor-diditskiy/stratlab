package statistic

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestCanonicalDealMetricsPayoffBreakEvenAndEmpty(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var list []*deals.Deal
	for i, profit := range []float64{20, 40, -10, 0} {
		ordinal := i
		list = append(list, &deals.Deal{InDate: day, OutDate: day, Profit: profit, ProfitRel: profit / 100, ReportOrdinal: &ordinal, Commission: 1, Slippage: 2, MFE: 3, MAE: -4})
	}
	r, err := CalculateDealMetrics(list, 100, []time.Time{day})
	require.NoError(t, err)
	require.Equal(t, 4, r.DealCount)
	require.Equal(t, 2, r.WinCount)
	require.Equal(t, 1, r.LoseCount)
	require.Equal(t, 1, r.BreakEvenCount)
	require.Equal(t, 0.5, *r.WinFraction)
	require.Equal(t, 0.25, *r.LoseFraction)
	require.Equal(t, 0.25, *r.BreakEvenFraction)
	require.Equal(t, 30.0, *r.AvgWinProfit)
	require.Equal(t, -10.0, *r.AvgLoss)
	require.Equal(t, 3.0, *r.PayoffRatio)
	require.Equal(t, 6.0, *r.ProfitFactor)
	require.Equal(t, 2.0, *r.WinLossRatio)
	require.InDelta(t, 4.0/3, *r.MaxWinToAvgWin, 1e-12)
	require.Equal(t, 4.0, r.TotalCommission)
	require.Equal(t, 8.0, r.TotalSlippage)
	require.Equal(t, 12.0, r.TotalMFE)
	require.Equal(t, -16.0, r.TotalMAE)
	require.Equal(t, 0.5, r.ProfitFraction)
	require.Equal(t, 10.0, r.FixedMaxDrawdown)
	require.Equal(t, 0.1, r.FixedMaxDrawdownFraction)
	require.InDelta(t, 0.125, *r.AvgProfitFraction, 1e-12)
	require.Equal(t, 1.0, *r.AvgBars)
	empty, err := CalculateDealMetrics(nil, 100, []time.Time{})
	require.NoError(t, err)
	require.Zero(t, empty.DealCount)
	require.Zero(t, empty.TotalProfit)
	require.Nil(t, empty.AvgProfit)
	require.Nil(t, empty.AvgBars)
	require.Nil(t, empty.WinFraction)
	require.Nil(t, empty.PayoffRatio)
	require.Nil(t, empty.ConsecutiveLossDrag)
	require.NotNil(t, empty.MaxConsecutiveLosses)
	require.Zero(t, *empty.MaxConsecutiveLosses)
}

func TestCanonicalDealMetricsFractionalBars(t *testing.T) {
	day := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	list := []*deals.Deal{{InDate: day, OutDate: day, Profit: 20}, {InDate: day.AddDate(0, 0, 1), OutDate: day.AddDate(0, 0, 4), Profit: -10}}
	r, err := CalculateDealMetrics(list, 100, []time.Time{day.AddDate(0, 0, 4), day, day.AddDate(0, 0, 1), day})
	require.NoError(t, err)
	require.Equal(t, 1.5, *r.AvgBars)
	require.Equal(t, 1.5, *r.MedianBars)
	require.Equal(t, 1, *r.MinBars)
	require.Equal(t, 2, *r.MaxBars)
	require.Equal(t, 1.0, *r.AvgWinBars)
	require.Equal(t, 2.0, *r.AvgLossBars)
	r, err = CalculateDealMetrics(list, 100, nil)
	require.NoError(t, err)
	require.Nil(t, r.AvgBars)
	require.Equal(t, "missing_calendar", r.UnavailableReasons["avg_bars"])
}

func TestCanonicalDealMetricsWorstSeriesOrderingAndUnknown(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var list []*deals.Deal
	for i, profit := range []float64{-1, -1, -1, 10, -8, 20, 0, -2} {
		ordinal := i
		list = append(list, &deals.Deal{InDate: day, OutDate: day, Profit: profit, ReportOrdinal: &ordinal})
	}
	// SQL может вернуть произвольный порядок, исходные ordinal определяют результат.
	list[0], list[7] = list[7], list[0]
	r, err := CalculateDealMetrics(list, 100, []time.Time{day})
	require.NoError(t, err)
	require.Equal(t, 17.0, r.TotalProfit)
	require.Equal(t, 3, *r.MaxConsecutiveLosses)
	require.Equal(t, 8.0, *r.WorstLossSeries)
	require.InDelta(t, 8.0/17, *r.ConsecutiveLossDrag, 1e-12)
	require.Equal(t, 7, *list[0].ReportOrdinal)
	require.Equal(t, -2.0, list[0].Profit)
	list[0].ReportOrdinal = nil
	r, err = CalculateDealMetrics(list, 100, []time.Time{day})
	require.NoError(t, err)
	require.Equal(t, 17.0, r.TotalProfit)
	require.Nil(t, r.MaxConsecutiveLosses)
	require.Nil(t, r.ConsecutiveLossDrag)
	require.Equal(t, "missing_order", r.UnavailableReasons["consecutive_loss_drag"])
	win, err := CalculateDealMetrics([]*deals.Deal{{InDate: day, OutDate: day, Profit: 10}}, 100, []time.Time{day})
	require.NoError(t, err)
	require.NotNil(t, win.ConsecutiveLossDrag)
	require.Zero(t, *win.ConsecutiveLossDrag)
	require.Nil(t, win.PayoffRatio)
	require.Nil(t, win.AvgLoss)
	require.Nil(t, win.FixedMaxDrawdownDate)
}
