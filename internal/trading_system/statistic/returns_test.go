package statistic

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestDailyReturns_EmptyCapitalPoints(t *testing.T) {
	returns := DailyReturns(nil)
	assert.Equal(t, 0, len(returns), "expected empty for nil")

	returns = DailyReturns([]CapitalPoint{})
	assert.Equal(t, 0, len(returns), "expected empty for empty slice")
}

func TestDailyReturns_SinglePoint(t *testing.T) {
	points := []CapitalPoint{
		{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Capital: 10000},
	}

	returns := DailyReturns(points)
	assert.Equal(t, 0, len(returns), "expected 0 returns for single point")
}

func TestDailyReturns_TwoPoints(t *testing.T) {
	points := []CapitalPoint{
		{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Capital: 10000},
		{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Capital: 11000},
	}

	returns := DailyReturns(points)
	require.Equal(t, 1, len(returns))
	assert.InDelta(t, 0.1, returns[0], 0.001)
}

func TestDailyReturns_MultiplePoints(t *testing.T) {
	points := []CapitalPoint{
		{Date: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Capital: 10000},
		{Date: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Capital: 11000},
		{Date: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC), Capital: 9900},
		{Date: time.Date(2024, 1, 4, 0, 0, 0, 0, time.UTC), Capital: 10500},
	}

	returns := DailyReturns(points)
	require.Equal(t, 3, len(returns))

	assert.InDelta(t, 0.10, returns[0], 0.001, "return[0] = (11000-10000)/10000 = 0.10")
	assert.InDelta(t, -0.1, returns[1], 0.001, "return[1] = (9900-11000)/11000 = -0.10")
	assert.InDelta(t, 0.060606, returns[2], 0.001, "return[2] = (10500-9900)/9900 ≈ 0.060606")
}

func TestDailyReturns_ViaCapitalCurve(t *testing.T) {
	profits := []float64{1.0, -0.5, 1.5}
	points := ConvertToDealsAndBuildCurve(profits)

	returns := DailyReturns(points)
	require.Equal(t, 3, len(returns))

	// startCapital=1.0
	// Deal 0: profit=1.0, in=Jan 1, out=Jan 2
	//   -> capital at Jan 1 = 1.0, at Jan 2 = 2.0
	// Deal 1: profit=-0.5, in=Jan 2, out=Jan 3
	//   -> capital at Jan 3 = 1.5
	// Deal 2: profit=1.5, in=Jan 3, out=Jan 4
	//   -> capital at Jan 4 = 3.0
	// Points: (Jan 1, 1.0), (Jan 2, 2.0), (Jan 3, 1.5), (Jan 4, 3.0)
	// Return[0] = (2.0 - 1.0)/1.0 = 1.0
	// Return[1] = (1.5 - 2.0)/2.0 = -0.25
	// Return[2] = (3.0 - 1.5)/1.5 = 1.0

	assert.InDelta(t, 1.0, returns[0], 0.001, "return[0]")
	assert.InDelta(t, -0.25, returns[1], 0.001, "return[1]")
	assert.InDelta(t, 1.0, returns[2], 0.001, "return[2]")
}

func TestAnnualReturn(t *testing.T) {
	from := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	// 10% profit over 365 days (2023 невисокосный) = 10% annual return
	annualReturn := AnnualReturn(10, from, to)
	assert.InDelta(t, 10.0, annualReturn, 0.001)
}

func TestAnnualReturn_ZeroDays(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	annualReturn := AnnualReturn(10, from, from)
	assert.InDelta(t, 0, annualReturn, 0.001)
}

func TestAnnualReturn_NegativeDays(t *testing.T) {
	from := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	annualReturn := AnnualReturn(10, from, to)
	assert.InDelta(t, 0, annualReturn, 0.001)
}

func TestAnnualReturn_LargeProfit(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 7, 1, 0, 0, 0, 0, time.UTC)

	// 50% profit over 182 days
	annualReturn := AnnualReturn(50, from, to)
	// Expected: ((1 + 0.5)^(365/182) - 1) * 100
	if annualReturn <= 50 {
		t.Errorf("annual return should be > 50 for 50%% in half year, got %.2f", annualReturn)
	}
}

func TestMonthlyReturn(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

	// 5% profit over 31 days
	monthlyReturn := MonthlyReturn(5, from, to)
	if monthlyReturn <= 0 {
		t.Errorf("monthly return should be positive, got %.2f", monthlyReturn)
	}
}

func TestMonthlyReturn_ZeroDays(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	monthlyReturn := MonthlyReturn(5, from, from)
	assert.InDelta(t, 0, monthlyReturn, 0.001)
}

func TestMonthlyReturn_NegativeProfit(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

	monthlyReturn := MonthlyReturn(-5, from, to)
	if monthlyReturn >= 0 {
		t.Errorf("monthly return for negative profit should be negative, got %.2f", monthlyReturn)
	}
}

func TestMonthlyReturn_ZeroProfit(t *testing.T) {
	from := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

	monthlyReturn := MonthlyReturn(0, from, to)
	assert.InDelta(t, 0, monthlyReturn, 0.001)
}

func TestSharpeRatio_KnownValues(t *testing.T) {
	tm, err := time.Parse(time.DateOnly, "2024-01-01")
	require.NoError(t, err)

	day := 24 * time.Hour
	testDeals := []*deals.Deal{
		{Profit: 0.01, InDate: tm, OutDate: tm.Add(day)},
		{Profit: 0.02, InDate: tm.Add(day), OutDate: tm.Add(2 * day)},
		{Profit: -0.01, InDate: tm.Add(2 * day), OutDate: tm.Add(3 * day)},
		{Profit: 0.015, InDate: tm.Add(3 * day), OutDate: tm.Add(4 * day)},
		{Profit: -0.005, InDate: tm.Add(4 * day), OutDate: tm.Add(6 * day)},
	}

	capitalPoints := BuildCapitalCurve(testDeals, 1, tradingDatesForRange(tm, tm.Add(6*24*time.Hour)))
	returns := DailyReturns(capitalPoints)
	avgDailyReturn := Mean(returns)
	stdDev := StdDev(returns)
	sharpe := SharpeRatio(avgDailyReturn, stdDev, 0.10)
	assert.InDelta(t, 0.406, sharpe, 0.01)
}

func TestSharpeRatio_ZeroStdDev(t *testing.T) {
	assert.InDelta(t, 0, SharpeRatio(0.006, 0.0, 0.15), 0.001)
}

func TestSortinoRatio_KnownValues(t *testing.T) {
	returns := []float64{0.01, 0.02, -0.01, 0.015, -0.005}
	avgReturn := Mean(returns)
	stdNegativeDev := StdNegativeDev(returns)
	sortino := SortinoRatio(avgReturn, stdNegativeDev, 0.10)
	assert.InDelta(t, 1.619, sortino, 0.02)
}

func TestSortinoRatio_AllPositiveReturns(t *testing.T) {
	returns := []float64{0.01, 0.02, 0.015}
	avgReturn := Mean(returns)
	stdNegativeDev := StdNegativeDev(returns)
	assert.InDelta(t, 0, SortinoRatio(avgReturn, stdNegativeDev, 0.15), 0.001)
}

func TestRecoveryFactor(t *testing.T) {
	assert.InDelta(t, 0, RecoveryFactor(1000, 0), 0.001)
	assert.InDelta(t, 2.0, RecoveryFactor(2000, 1000), 0.001)
	assert.InDelta(t, 0.5, RecoveryFactor(500, 1000), 0.001)
}

func TestDailyReturns_FromDeals(t *testing.T) {
	deals := []*deals.Deal{
		{
			Profit:  100,
			InDate:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			Profit:  50,
			InDate:  time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			OutDate: time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
		},
	}

	tradingDates := []time.Time{
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC),
	}
	points := BuildCapitalCurve(deals, 10000, tradingDates)
	returns := DailyReturns(points)

	require.Greater(t, len(returns), 0, "expected at least one return")

	// Capital: (Jan 1, 10000), (Jan 2, 10100), (Jan 3, 10150)
	// Return[0] = (10100-10000)/10000 = 0.01
	assert.InDelta(t, 0.01, returns[0], 0.001, "return[0]")
	// Return[1] = (10150-10100)/10100 ≈ 0.004950
	assert.InDelta(t, 0.004950, returns[1], 0.001, "return[1]")
}
