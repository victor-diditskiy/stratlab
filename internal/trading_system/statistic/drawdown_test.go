package statistic

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestDrawdowns(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	deals := []*deals.Deal{
		{
			Profit:  500,
			InDate:  from,
			OutDate: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  -200,
			InDate:  time.Date(2024, 1, 6, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  300,
			InDate:  time.Date(2024, 1, 11, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		},
	}

	tradingDates := tradingDatesForRange(from, time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
	points := BuildCapitalCurve(deals, 10000, tradingDates)

	maxDD, maxDDP, _, fixedDD, fixedDDP, _ := Drawdowns(points, deals, 10000)

	assert.InDelta(t, 200, maxDD, 0.001, "maxDrawdown")
	assert.InDelta(t, 200.0/10600, maxDDP, 0.001, "maxDrawdownPercent (peak after recovery = 10600)")
	assert.InDelta(t, 200, fixedDD, 0.001, "fixedMaxDrawdown")
	assert.InDelta(t, 0.02, fixedDDP, 0.001, "fixedMaxDrawdownPercent")
}

func TestDrawdowns_EmptyCapitalPoints(t *testing.T) {
	maxDD, maxDDP, maxDDDate, fixedDD, fixedDDP, fixedDDDate := Drawdowns([]CapitalPoint{}, []*deals.Deal{}, 10000)

	assert.InDelta(t, 0, maxDD, 0.001)
	assert.InDelta(t, 0, maxDDP, 0.001)
	assert.True(t, maxDDDate.IsZero(), "maxDrawdownDate should be zero")
	assert.InDelta(t, 0, fixedDD, 0.001)
	assert.InDelta(t, 0, fixedDDP, 0.001)
	assert.True(t, fixedDDDate.IsZero(), "fixedMaxDrawdownDate should be zero")
}

func TestDrawdowns_ZeroStartCapital(t *testing.T) {
	maxDD, maxDDP, maxDDDate, fixedDD, fixedDDP, fixedDDDate := Drawdowns(
		[]CapitalPoint{{Date: time.Now(), Capital: 1000}},
		[]*deals.Deal{{Profit: -100, OutDate: time.Now()}},
		0,
	)

	assert.InDelta(t, 0, maxDD, 0.001)
	assert.InDelta(t, 0, maxDDP, 0.001)
	assert.True(t, maxDDDate.IsZero(), "maxDrawdownDate should be zero")
	assert.InDelta(t, 0, fixedDD, 0.001)
	assert.InDelta(t, 0, fixedDDP, 0.001)
	assert.True(t, fixedDDDate.IsZero(), "fixedMaxDrawdownDate should be zero")
}

func TestDrawdowns_NoLossDeals(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	deals := []*deals.Deal{
		{
			Profit:  100,
			InDate:  from,
			OutDate: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  200,
			InDate:  time.Date(2024, 1, 6, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
		},
	}

	tradingDates := tradingDatesForRange(from, time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC))
	points := BuildCapitalCurve(deals, 10000, tradingDates)
	maxDD, maxDDP, _, fixedDD, fixedDDP, _ := Drawdowns(points, deals, 10000)

	assert.InDelta(t, 0, maxDD, 0.001)
	assert.InDelta(t, 0, maxDDP, 0.001)
	assert.InDelta(t, 0, fixedDD, 0.001)
	assert.InDelta(t, 0, fixedDDP, 0.001)
}

func TestDrawdowns_AllLossDeals(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	deals := []*deals.Deal{
		{
			Profit:  -100,
			InDate:  from,
			OutDate: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  -200,
			InDate:  time.Date(2024, 1, 6, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
		},
	}

	tradingDates := tradingDatesForRange(from, time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC))
	points := BuildCapitalCurve(deals, 10000, tradingDates)
	maxDD, maxDDP, _, fixedDD, fixedDDP, _ := Drawdowns(points, deals, 10000)

	assert.InDelta(t, 300, maxDD, 0.001, "maxDrawdown: peak=10000, trough=9700")
	assert.InDelta(t, 0.03, maxDDP, 0.001, "maxDrawdownPercent = 300/10000")
	assert.InDelta(t, 200, fixedDD, 0.001, "fixedMaxDrawdown = largest loss by abs value")
	assert.InDelta(t, 0.02, fixedDDP, 0.001, "fixedMaxDrawdownPercent = 200/10000")
}

func TestDrawdowns_ConstantGrowth(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	deals := []*deals.Deal{
		{
			Profit:  100,
			InDate:  from,
			OutDate: time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  200,
			InDate:  time.Date(2024, 1, 6, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  300,
			InDate:  time.Date(2024, 1, 11, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		},
	}

	tradingDates := tradingDatesForRange(from, time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC))
	points := BuildCapitalCurve(deals, 10000, tradingDates)
	maxDD, maxDDP, _, fixedDD, fixedDDP, _ := Drawdowns(points, deals, 10000)

	assert.InDelta(t, 0, maxDD, 0.001, "maxDrawdown = 0 (constant growth)")
	assert.InDelta(t, 0, maxDDP, 0.001)
	assert.InDelta(t, 0, fixedDD, 0.001, "fixedMaxDrawdown = 0 (no losses)")
	assert.InDelta(t, 0, fixedDDP, 0.001)
}

func TestMaxDrawdownPeriod(t *testing.T) {
	// Create a capital curve with a drawdown period
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	points := []CapitalPoint{
		{Date: from, Capital: 10000},
		{Date: from.Add(1 * 24 * time.Hour), Capital: 11000}, // peak
		{Date: from.Add(2 * 24 * time.Hour), Capital: 10500},
		{Date: from.Add(3 * 24 * time.Hour), Capital: 10200},
		{Date: from.Add(4 * 24 * time.Hour), Capital: 11000}, // recovery
		{Date: from.Add(5 * 24 * time.Hour), Capital: 12000},
	}

	info := MaxDrawdownPeriod(points)

	assert.Equal(t, 3, info.DurationDays)
	assert.True(t, info.StartDate.Equal(from.Add(1*24*time.Hour)), "StartDate mismatch")
	assert.True(t, info.EndDate.Equal(from.Add(4*24*time.Hour)), "EndDate mismatch")
	assert.InDelta(t, 11000, info.PeakValue, 0.001)
	assert.InDelta(t, 10200, info.TroughValue, 0.001)
}

func TestMaxDrawdownPeriod_RecoveryToExactPeak(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	points := []CapitalPoint{
		{Date: from, Capital: 10000},
		{Date: from.Add(1 * 24 * time.Hour), Capital: 11000}, // peak
		{Date: from.Add(2 * 24 * time.Hour), Capital: 10500},
		{Date: from.Add(3 * 24 * time.Hour), Capital: 10200},
		{Date: from.Add(4 * 24 * time.Hour), Capital: 11000}, // exact recovery to peak, not above
		{Date: from.Add(5 * 24 * time.Hour), Capital: 12000},
	}

	info := MaxDrawdownPeriod(points)

	assert.Equal(t, 3, info.DurationDays)
	assert.True(t, info.StartDate.Equal(from.Add(1*24*time.Hour)), "StartDate should be the peak date")
	assert.True(t, info.EndDate.Equal(from.Add(4*24*time.Hour)), "EndDate should be the recovery date")
	assert.InDelta(t, 11000, info.PeakValue, 0.001)
	assert.InDelta(t, 10200, info.TroughValue, 0.001)
}

func TestMaxDrawdownPeriod_MultiplePeaksAtSameLevel(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	points := []CapitalPoint{
		{Date: from, Capital: 10000},
		{Date: from.Add(1 * 24 * time.Hour), Capital: 11000}, // first peak
		{Date: from.Add(2 * 24 * time.Hour), Capital: 10500},
		{Date: from.Add(3 * 24 * time.Hour), Capital: 11000}, // second peak, same level
		{Date: from.Add(4 * 24 * time.Hour), Capital: 10200},
		{Date: from.Add(5 * 24 * time.Hour), Capital: 11200},
	}

	info := MaxDrawdownPeriod(points)

	// Both drawdown periods have duration=2 days (Jan 2-4 and Jan 4-6),
	// so either is acceptable in terms of duration.
	assert.Equal(t, 2, info.DurationDays)
	assert.InDelta(t, 11000, info.PeakValue, 0.001)
	assert.InDelta(t, 10500, info.TroughValue, 0.001)
}

func TestMaxDrawdownPeriod_MultipleTroughs(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	points := []CapitalPoint{
		{Date: from, Capital: 10000},
		{Date: from.Add(1 * 24 * time.Hour), Capital: 11000}, // peak
		{Date: from.Add(2 * 24 * time.Hour), Capital: 10600}, // first trough
		{Date: from.Add(3 * 24 * time.Hour), Capital: 10800}, // partial recovery
		{Date: from.Add(4 * 24 * time.Hour), Capital: 10300}, // lower trough
		{Date: from.Add(5 * 24 * time.Hour), Capital: 11500}, // final recovery
	}

	info := MaxDrawdownPeriod(points)

	assert.Equal(t, 4, info.DurationDays)
	assert.True(t, info.StartDate.Equal(from.Add(1*24*time.Hour)), "StartDate should be the peak date")
	assert.True(t, info.EndDate.Equal(from.Add(5*24*time.Hour)), "EndDate should be the final recovery date")
	assert.InDelta(t, 11000, info.PeakValue, 0.001)
	assert.InDelta(t, 10300, info.TroughValue, 0.001)
}
