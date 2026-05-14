package report

import (
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestCalculateStats_Empty(t *testing.T) {
	s := CalculateStats([]DealPointer{}, 100000, 0.1, time.Now(), time.Now())

	if s.DealCount != 0 {
		t.Errorf("expected DealCount=0, got %d", s.DealCount)
	}
	if s.TotalProfit != 0 {
		t.Errorf("expected TotalProfit=0, got %f", s.TotalProfit)
	}
}

func TestCalculateStats_BasicMetrics(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000, Commission: 10, ProfitRel: 1.0, MFE: 500, MAE: 100, MFERel: 0.5, MAERel: -0.1},
		{Profit: -500, Commission: 10, ProfitRel: -0.5, MFE: 100, MAE: 200, MFERel: 0.1, MAERel: -0.2},
		{Profit: 2000, Commission: 10, ProfitRel: 2.0, MFE: 800, MAE: 150, MFERel: 0.8, MAERel: -0.15},
	}

	s := CalculateStats(testDeals, 100000, 0.1, time.Now(), time.Now())

	if s.TotalProfit != 2500 { // 1000 - 500 + 2000
		t.Errorf("expected TotalProfit=2500, got %f", s.TotalProfit)
	}
	if s.TotalCommission != 30 { // 10 + 10 + 10
		t.Errorf("expected TotalCommission=30, got %f", s.TotalCommission)
	}
	if s.DealCount != 3 {
		t.Errorf("expected DealCount=3, got %d", s.DealCount)
	}
	if s.TotalMFE != 1400 { // 500 + 100 + 800
		t.Errorf("expected TotalMFE=1400, got %f", s.TotalMFE)
	}
	if s.TotalMAE != 450 { // 100 + 200 + 150
		t.Errorf("expected TotalMAE=450, got %f", s.TotalMAE)
	}
	if !approximatelyEqual(s.TotalMFEPercent, 1.4, 0.01) { // 1400/100000*100
		t.Errorf("expected TotalMFEPercent=1.4, got %f", s.TotalMFEPercent)
	}
	if !approximatelyEqual(s.TotalMAEPercent, 0.45, 0.01) { // 450/100000*100
		t.Errorf("expected TotalMAEPercent=0.45, got %f", s.TotalMAEPercent)
	}
	if s.ProfitPercent != 2.5 { // 2500/100000*100
		t.Errorf("expected ProfitPercent=2.5, got %f", s.ProfitPercent)
	}
}

func TestCalculateStats_AvgProfit(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000, ProfitRel: 1.0},
		{Profit: -500, ProfitRel: -0.5},
		{Profit: 2000, ProfitRel: 2.0},
	}

	s := CalculateStats(testDeals, 100000, 0.1, time.Now(), time.Now())

	if !approximatelyEqual(s.AvgProfit, 833.33, 0.01) { // 2500/3
		t.Errorf("expected AvgProfit=833.33, got %f", s.AvgProfit)
	}
	if !approximatelyEqual(s.AvgProfitPercent, 0.833, 0.001) { // (1.0 - 0.5 + 2.0)/3
		t.Errorf("expected AvgProfitPercent=0.833, got %f", s.AvgProfitPercent)
	}
}

func TestCalculateStats_WinningDeals(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000, ProfitRel: 1.0},
		{Profit: -500, ProfitRel: -0.5},
		{Profit: 2000, ProfitRel: 2.0},
		{Profit: 500, ProfitRel: 0.5},
	}

	s := CalculateStats(testDeals, 100000, 0.1, time.Now(), time.Now())

	if s.WinCount != 3 {
		t.Errorf("expected WinCount=3, got %d", s.WinCount)
	}
	if s.WinPercent != 75 { // 3/4*100
		t.Errorf("expected WinPercent=75, got %f", s.WinPercent)
	}
	if s.TotalWinProfit != 3500 { // 1000 + 2000 + 500
		t.Errorf("expected TotalWinProfit=3500, got %f", s.TotalWinProfit)
	}
	if !approximatelyEqual(s.AvgWinProfit, 1166.67, 0.01) { // 3500/3
		t.Errorf("expected AvgWinProfit=1166.67, got %f", s.AvgWinProfit)
	}
}

func TestCalculateStats_LosingDeals(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000, ProfitRel: 1.0},
		{Profit: -500, ProfitRel: -0.5},
		{Profit: -1000, ProfitRel: -1.0},
		{Profit: 500, ProfitRel: 0.5},
	}

	s := CalculateStats(testDeals, 100000, 0.1, time.Now(), time.Now())

	if s.LoseCount != 2 {
		t.Errorf("expected LoseCount=2, got %d", s.LoseCount)
	}
	if s.LosePercent != 50 { // 2/4*100
		t.Errorf("expected LosePercent=50, got %f", s.LosePercent)
	}
	if s.TotalLoss != -1500 { // -500 + -1000
		t.Errorf("expected TotalLoss=-1500, got %f", s.TotalLoss)
	}
	if s.AvgLoss != -750 { // -1500/2
		t.Errorf("expected AvgLoss=-750, got %f", s.AvgLoss)
	}
}

func TestCalculateStats_MaxConsecutive(t *testing.T) {
	// Test case: W, W, L, W, W, W, L, L = max 3 consecutive wins, max 2 consecutive losses
	testDeals := []DealPointer{
		{Profit: 1000},
		{Profit: 500},
		{Profit: -100},
		{Profit: 200},
		{Profit: 300},
		{Profit: 400},
		{Profit: -200},
		{Profit: -300},
	}

	s := CalculateStats(testDeals, 100000, 0.1, time.Now(), time.Now())

	if s.MaxConsecutiveWins != 3 {
		t.Errorf("expected MaxConsecutiveWins=3, got %d", s.MaxConsecutiveWins)
	}
	if s.MaxConsecutiveLosses != 2 {
		t.Errorf("expected MaxConsecutiveLosses=2, got %d", s.MaxConsecutiveLosses)
	}
}

func TestMaxConsecutive_OneWin(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000},
	}

	result := MaxConsecutive(testDeals, true)
	if result != 1 {
		t.Errorf("expected 1, got %d", result)
	}
}

func TestMaxConsecutive_OneLoss(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: -500},
	}

	result := MaxConsecutive(testDeals, false)
	if result != 1 {
		t.Errorf("expected 1, got %d", result)
	}
}

func TestCalculateStats_AllWins(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000, ProfitRel: 1.0},
		{Profit: 2000, ProfitRel: 2.0},
		{Profit: 500, ProfitRel: 0.5},
	}

	s := CalculateStats(testDeals, 100000, 0.1, time.Now(), time.Now())

	if s.LoseCount != 0 {
		t.Errorf("expected LoseCount=0, got %d", s.LoseCount)
	}
	if s.LosePercent != 0 {
		t.Errorf("expected LosePercent=0, got %f", s.LosePercent)
	}
	if s.TotalLoss != 0 {
		t.Errorf("expected TotalLoss=0, got %f", s.TotalLoss)
	}
}

func TestCalculateStats_AllLosses(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: -1000, ProfitRel: -1.0},
		{Profit: -500, ProfitRel: -0.5},
		{Profit: -200, ProfitRel: -0.2},
	}

	s := CalculateStats(testDeals, 100000, 0.1, time.Now(), time.Now())

	if s.WinCount != 0 {
		t.Errorf("expected WinCount=0, got %d", s.WinCount)
	}
	if s.WinPercent != 0 {
		t.Errorf("expected WinPercent=0, got %f", s.WinPercent)
	}
	if s.TotalWinProfit != 0 {
		t.Errorf("expected TotalWinProfit=0, got %f", s.TotalWinProfit)
	}
}

func TestCalculateStats_ProfitFactor(t *testing.T) {
	// With both wins and losses
	testDeals := []DealPointer{
		{Profit: 1000},
		{Profit: -500},
	}
	s := CalculateStats(testDeals, 100000, 0.1, time.Now(), time.Now())
	if s.ProfitFactor != 2.0 { // 1000/500
		t.Errorf("expected ProfitFactor=2.0, got %f", s.ProfitFactor)
	}

	// No losses - should be 0
	allWins := []DealPointer{
		{Profit: 1000},
		{Profit: 500},
	}
	s2 := CalculateStats(allWins, 100000, 0.1, time.Now(), time.Now())
	if s2.ProfitFactor != 0 {
		t.Errorf("expected ProfitFactor=0, got %f", s2.ProfitFactor)
	}
}

func TestCalculateStats_WinRate(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000, ProfitRel: 1.0},
		{Profit: -500, ProfitRel: -0.5},
	}
	s := CalculateStats(testDeals, 100000, 0.1, time.Now(), time.Now())
	// WinRate = abs(AvgWinProfit / AvgLoss) = abs(1000 / -500) = 2
	if s.WinRate != 2.0 {
		t.Errorf("expected WinRate=2.0, got %f", s.WinRate)
	}

	// No losses - should be 0
	allWins := []DealPointer{
		{Profit: 1000, ProfitRel: 1.0},
	}
	s2 := CalculateStats(allWins, 100000, 0.1, time.Now(), time.Now())
	if s2.WinRate != 0 {
		t.Errorf("expected WinRate=0, got %f", s2.WinRate)
	}
}

func TestCalculateStats_ZeroStartCapital(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000, ProfitRel: 1.0},
	}
	s := CalculateStats(testDeals, 0, 0.1, time.Now(), time.Now())
	// Should not panic, ProfitPercent should be 0 (division by zero handling)
	if s.ProfitPercent != 0 {
		t.Errorf("expected ProfitPercent=0, got %f", s.ProfitPercent)
	}
}

func TestFilterWins(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000},
		{Profit: -500},
		{Profit: 200},
		{Profit: -100},
	}

	result := FilterWins(testDeals)
	if len(result) != 2 {
		t.Errorf("expected 2 wins, got %d", len(result))
	}
}

func TestFilterLosses(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000},
		{Profit: -500},
		{Profit: 200},
		{Profit: -100},
	}

	result := FilterLosses(testDeals)
	if len(result) != 2 {
		t.Errorf("expected 2 losses, got %d", len(result))
	}
}

func TestSumProfit(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000},
		{Profit: -500},
		{Profit: 200},
	}

	result := SumProfit(testDeals)
	if result != 700 {
		t.Errorf("expected 700, got %f", result)
	}
}

func TestAvgProfit(t *testing.T) {
	testDeals := []DealPointer{
		{Profit: 1000},
		{Profit: -500},
		{Profit: 200},
	}

	result := AvgProfit(testDeals)
	if !approximatelyEqual(result, 233.33, 0.01) { // 700/3
		t.Errorf("expected 233.33, got %f", result)
	}

	// Empty
	if AvgProfit([]DealPointer{}) != 0 {
		t.Error("expected 0 for empty slice")
	}
}

// approximatelyEqual checks if two float64 values are approximately equal
func approximatelyEqual(a, b, tolerance float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff < tolerance
}

// Helper to create test deals
func createTestDeals(profits []float64) []DealPointer {
	result := make([]DealPointer, len(profits))
	for i, p := range profits {
		result[i] = &deals.Deal{
			Profit:    p,
			ProfitRel: p / 1000,
			InDate:    time.Now().AddDate(0, 0, i),
			OutDate:   time.Now().AddDate(0, 0, i+1),
		}
	}
	return result
}

func TestBuildCapitalCurve(t *testing.T) {
	deals := []DealPointer{
		{Profit: 1000, OutDate: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)},
		{Profit: -500, OutDate: time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)},
		{Profit: 800, OutDate: time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC)},
	}

	capitalPoints := BuildCapitalCurve(deals, 100000, nil)

	if len(capitalPoints) != 3 {
		t.Errorf("expected 3 capital points, got %d", len(capitalPoints))
	}

	// Check first point: 100000 + 1000 = 101000
	if len(capitalPoints) > 0 && !approximatelyEqual(capitalPoints[0].Capital, 101000, 0.01) {
		t.Errorf("expected first capital=101000, got %f", capitalPoints[0].Capital)
	}
}

func TestBuildCapitalCurve_Empty(t *testing.T) {
	capitalPoints := BuildCapitalCurve([]DealPointer{}, 100000, nil)
	if len(capitalPoints) != 0 {
		t.Errorf("expected 0 capital points, got %d", len(capitalPoints))
	}
}

func TestCalculateDrawdowns(t *testing.T) {
	capitalPoints := []CapitalPoint{
		{Capital: 100000, Date: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Capital: 105000, Date: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)},
		{Capital: 102000, Date: time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)},
		{Capital: 98000, Date: time.Date(2025, 1, 4, 0, 0, 0, 0, time.UTC)}, // min
		{Capital: 103000, Date: time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)},
		{Capital: 106000, Date: time.Date(2025, 1, 6, 0, 0, 0, 0, time.UTC)},
	}

	maxDD, maxDDPercent, _, fixedDD, _ := CalculateDrawdowns(capitalPoints, 100000)

	// maxDrawdown = startCapital - minCapital = 100000 - 98000 = 2000
	if maxDD != 2000 {
		t.Errorf("expected maxDrawdown=2000, got %f", maxDD)
	}
	// maxDDPercent: peak before min = 105000 (2 Jan), min = 98000 (4 Jan)
	// (105000-98000)/105000*100 = 6.67%
	if !approximatelyEqual(maxDDPercent, 6.67, 0.1) {
		t.Errorf("expected maxDDPercent~6.67, got %f", maxDDPercent)
	}
	// Fixed DD: min = 98000, startCapital = 100000
	// |98000 - 100000| / 100000 * 100 = 2000/100000 * 100 = 2%
	if !approximatelyEqual(fixedDD, 2.0, 0.1) {
		t.Errorf("expected fixedDD~2.0, got %f", fixedDD)
	}
}

func TestCalculateDrawdowns_Empty(t *testing.T) {
	maxDD, maxDDPercent, _, fixedDD, _ := CalculateDrawdowns([]CapitalPoint{}, 100000)
	if maxDD != 0 || maxDDPercent != 0 || fixedDD != 0 {
		t.Errorf("expected all zeros for empty input")
	}
}

func TestCalculateStdDev(t *testing.T) {
	returns := []float64{0.01, -0.005, 0.02, -0.01, 0.015}
	stdDev := CalculateStdDev(returns)
	if stdDev <= 0 {
		t.Errorf("expected positive stdDev, got %f", stdDev)
	}
}

func TestCalculateStdDev_OneElement(t *testing.T) {
	returns := []float64{0.01}
	stdDev := CalculateStdDev(returns)
	if stdDev != 0 {
		t.Errorf("expected 0 for single element, got %f", stdDev)
	}
}

func TestCalculateSharpeRatio(t *testing.T) {
	// Positive returns with some variance
	returns := []float64{0.01, 0.02, -0.005, 0.015, 0.005, -0.01, 0.02, 0.01}
	sharpe := CalculateSharpeRatio(returns, 0.1) // 10% annual risk-free
	if sharpe == 0 {
		t.Errorf("expected non-zero Sharpe ratio")
	}
}

func TestCalculateSharpeRatio_ZeroReturns(t *testing.T) {
	returns := []float64{0, 0, 0, 0}
	sharpe := CalculateSharpeRatio(returns, 0.1)
	// With zero stdDev, should return 0
	if sharpe != 0 {
		t.Errorf("expected 0 for zero variance, got %f", sharpe)
	}
}

func TestCalculateSortinoRatio(t *testing.T) {
	returns := []float64{0.01, 0.02, -0.005, 0.015, 0.005, -0.01, 0.02, 0.01}
	sortino := CalculateSortinoRatio(returns, 0.1)
	if sortino == 0 {
		t.Errorf("expected non-zero Sortino ratio")
	}
}

func TestCalculateSortinoRatio_AllPositive(t *testing.T) {
	returns := []float64{0.01, 0.02, 0.015, 0.005, 0.02, 0.01}
	sortino := CalculateSortinoRatio(returns, 0.1)
	// All positive - no negative returns to calculate stdDev
	if sortino != 0 {
		t.Errorf("expected 0 when all returns positive, got %f", sortino)
	}
}

func TestCalculateSortinoRatio_OneNegative(t *testing.T) {
	returns := []float64{0.01, 0.02, -0.005, 0.015}
	sortino := CalculateSortinoRatio(returns, 0.1)
	// Only 1 negative return - can't calculate stdDev
	if sortino != 0 {
		t.Errorf("expected 0 for single negative return, got %f", sortino)
	}
}

func TestCalculateRecoveryFactor(t *testing.T) {
	rf := CalculateRecoveryFactor(10000, 5000)
	if rf != 2.0 {
		t.Errorf("expected 2.0, got %f", rf)
	}

	// Zero drawdown
	rf = CalculateRecoveryFactor(10000, 0)
	if rf != 0 {
		t.Errorf("expected 0 for zero drawdown, got %f", rf)
	}
}

func TestCalculateAnnualReturn(t *testing.T) {
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)

	// 10% profit over ~365 days = ~10% annual
	annual := CalculateAnnualReturn(10, from, to)
	if !approximatelyEqual(annual, 10, 1) {
		t.Errorf("expected ~10 percent, got %f", annual)
	}
}

func TestCalculateMonthlyReturn(t *testing.T) {
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)

	// 10% profit over 30 days
	monthly := CalculateMonthlyReturn(10, from, to)
	if monthly <= 0 {
		t.Errorf("expected positive monthly return, got %f", monthly)
	}
}

func TestCalculateDailyReturns(t *testing.T) {
	capitalPoints := []CapitalPoint{
		{Capital: 100000, Date: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Capital: 101000, Date: time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)},
		{Capital: 100500, Date: time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC)},
	}

	tradingDates := []time.Time{
		time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2025, 1, 3, 0, 0, 0, 0, time.UTC),
	}

	returns := CalculateDailyReturns(capitalPoints, tradingDates)

	if len(returns) != 2 {
		t.Errorf("expected 2 returns, got %d", len(returns))
	}

	// First return: (101000-100000)/100000 = 0.01
	if len(returns) > 0 && !approximatelyEqual(returns[0], 0.01, 0.001) {
		t.Errorf("expected first return=0.01, got %f", returns[0])
	}

	// Second return: (100500-101000)/101000 = -0.00495
	if len(returns) > 1 && !approximatelyEqual(returns[1], -0.00495, 0.001) {
		t.Errorf("expected second return=-0.00495, got %f", returns[1])
	}
}
