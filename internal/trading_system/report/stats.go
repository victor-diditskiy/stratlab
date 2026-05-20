package report

import (
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// DealPointer is a type alias to work around import issues
type DealPointer = *deals.Deal

// Stats содержит рассчитанную статистику по набору сделок
type Stats struct {
	// Базовые метрики
	TotalProfit            float64 // SUM(Deal.Profit)
	TotalCommission        float64 // SUM(Deal.Commission)
	TotalCommissionPercent float64 // SUM(Deal.Commission) / StartCapital) * 100%
	TotalSlippage          float64 // SUM(Deal.Slippage)
	TotalSlippagePercent   float64 // SUM(Deal.Slippage) / StartCapital * 100%
	ProfitPercent          float64 // (SUM(Deal.Profit) / StartCapital) * 100%
	TotalMFE               float64 // SUM(Deal.MFE)
	TotalMAE               float64 // SUM(Deal.MAE)
	TotalMFEPercent        float64 // SUM(Deal.MFERel)/StartCapital
	TotalMAEPercent        float64 // SUM(Deal.MAERel)/StartCapital
	DealCount              int     // COUNT(Deals)
	AvgProfit              float64 // AVG(Deal.Profit)
	AvgProfitPercent       float64 // AVG(Deal.ProfitRel)

	// Выигрышные сделки
	WinCount           int     // COUNT(Deals WHERE Profit > 0)
	WinPercent         float64 // WinCount / DealCount * 100%
	TotalWinProfit     float64 // SUM(Deals WHERE Profit > 0)
	AvgWinProfit       float64 // AVG(Deals WHERE Profit > 0)
	AvgWinPercent      float64 // AVG(Deals WHERE Profit > 0).ProfitRel
	MaxConsecutiveWins int     // Max consecutive Profit > 0

	// Убыточные сделки
	LoseCount            int     // COUNT(Deals WHERE Profit < 0)
	LosePercent          float64 // LoseCount / DealCount * 100%
	TotalLoss            float64 // SUM(Deals WHERE Profit < 0)
	AvgLoss              float64 // AVG(Deals WHERE Profit < 0)
	AvgLossPercent       float64 // AVG(Deals WHERE Profit < 0).ProfitRel
	MaxConsecutiveLosses int     // Max consecutive Profit < 0

	// Продвинутые метрики
	MaxDrawdown            float64   // MIN(capital)
	MaxDrawdownDate        time.Time // Date at MIN(capital)
	MaxDrawdownPercent     float64   // (MAX(peak - capital) / peak) * 100%
	MaxDrawdownDatePercent time.Time // Date of max drawdown percent
	FixedMaxDrawdown       float64   // (peak - min) / peak * 100%
	FixedMaxDrawdownDate   time.Time // Date of recovery

	ProfitFactor        float64 // ABS(TotalWinProfit / TotalLoss), 0 if TotalLoss = 0
	RecoveryFactor      float64 // TotalProfit / MaxDrawdown, 0 if MaxDrawdown = 0
	FixedRecoveryFactor float64 // TotalProfit / FixedMaxDrawdown
	WinRate             float64 // ABS(AvgWinProfit / AvgLoss), 0 if AvgLoss = 0

	SharpeRatio  float64 // (avgDailyReturn - riskFreeRate/365) / stdDev
	SortinoRatio float64 // Similar to Sharpe, but stdDev only of negative returns
}

// CalculateStats рассчитывает всю статистику для переданных сделок
func CalculateStats(dealList []DealPointer, startCapital, riskFreeRate float64, from, to time.Time) Stats {
	s := Stats{}

	if len(dealList) == 0 {
		return s
	}

	// Basic metrics
	s.TotalProfit = SumProfit(dealList)
	s.TotalCommission = SumCommission(dealList)
	s.TotalCommissionPercent = (s.TotalCommission / startCapital) * 100
	s.TotalSlippage = SumSlippage(dealList)
	s.TotalSlippagePercent = (s.TotalSlippage / startCapital) * 100
	s.DealCount = len(dealList)

	if startCapital > 0 {
		s.ProfitPercent = (s.TotalProfit / startCapital) * 100
	}

	s.AvgProfit = AvgProfit(dealList)
	s.AvgProfitPercent = AvgProfitPercent(dealList)
	s.TotalMFE = SumMFE(dealList)
	s.TotalMAE = SumMAE(dealList)
	// TotalMFEPercent = (TotalMFE / StartCapital) * 100%
	if startCapital > 0 {
		s.TotalMFEPercent = (s.TotalMFE / startCapital) * 100
		s.TotalMAEPercent = (s.TotalMAE / startCapital) * 100
	}

	// Winning deals
	wins := FilterWins(dealList)
	s.WinCount = len(wins)
	if s.DealCount > 0 {
		s.WinPercent = float64(s.WinCount) / float64(s.DealCount) * 100
	}
	if s.WinCount > 0 {
		s.TotalWinProfit = SumProfit(wins)
		s.AvgWinProfit = AvgProfit(wins)
		s.AvgWinPercent = AvgProfitPercent(wins)
	}

	// Losing deals
	losses := FilterLosses(dealList)
	s.LoseCount = len(losses)
	if s.DealCount > 0 {
		s.LosePercent = float64(s.LoseCount) / float64(s.DealCount) * 100
	}
	if s.LoseCount > 0 {
		s.TotalLoss = SumProfit(losses)
		s.AvgLoss = AvgProfit(losses)
		s.AvgLossPercent = AvgProfitPercent(losses)
	}

	// Max consecutive
	s.MaxConsecutiveWins = MaxConsecutive(dealList, true)
	s.MaxConsecutiveLosses = MaxConsecutive(dealList, false)

	// Profit factor (handle division by zero)
	if s.TotalLoss != 0 {
		s.ProfitFactor = math.Abs(s.TotalWinProfit / s.TotalLoss)
	}

	// Win rate (handle division by zero)
	if s.AvgLoss != 0 {
		s.WinRate = math.Abs(s.AvgWinProfit / s.AvgLoss)
	}

	return s
}

// SumProfit возвращает сумму всех прибылей
func SumProfit(deals []DealPointer) float64 {
	var total float64
	for _, d := range deals {
		total += d.Profit
	}
	return total
}

// SumCommission возвращает сумму всех комиссий
func SumCommission(deals []DealPointer) float64 {
	var total float64
	for _, d := range deals {
		total += d.Commission
	}
	return total
}

func SumSlippage(deals []DealPointer) float64 {
	var total float64
	for _, d := range deals {
		total += d.Slippage
	}
	return total
}

// SumMFE возвращает сумму всех MFE
func SumMFE(deals []DealPointer) float64 {
	var total float64
	for _, d := range deals {
		total += d.MFE
	}
	return total
}

// SumMAE возвращает сумму всех MAE
func SumMAE(deals []DealPointer) float64 {
	var total float64
	for _, d := range deals {
		total += d.MAE
	}
	return total
}

// AvgProfit возвращает среднюю прибыль
func AvgProfit(deals []DealPointer) float64 {
	if len(deals) == 0 {
		return 0
	}
	return SumProfit(deals) / float64(len(deals))
}

// AvgProfitPercent возвращает средний процент прибыли
func AvgProfitPercent(deals []DealPointer) float64 {
	if len(deals) == 0 {
		return 0
	}
	var total float64
	for _, d := range deals {
		total += d.ProfitRel
	}
	return total / float64(len(deals))
}

// FilterWins возвращает только выигрышные сделки (Profit > 0)
func FilterWins(deals []DealPointer) []DealPointer {
	result := make([]DealPointer, 0, len(deals))
	for _, d := range deals {
		if d.Profit > 0 {
			result = append(result, d)
		}
	}
	return result
}

// FilterLosses возвращает только убыточные сделки (Profit < 0)
func FilterLosses(deals []DealPointer) []DealPointer {
	result := make([]DealPointer, 0, len(deals))
	for _, d := range deals {
		if d.Profit < 0 {
			result = append(result, d)
		}
	}
	return result
}

// MaxConsecutive возвращает максимальное количество подряд идущих выигрышей (wins=true) или убытков (wins=false)
func MaxConsecutive(deals []DealPointer, wins bool) int {
	if len(deals) == 0 {
		return 0
	}

	maxCount := 0
	currentCount := 0

	for _, d := range deals {
		isWin := d.Profit > 0

		if wins && isWin {
			currentCount++
		} else if !wins && !isWin && d.Profit < 0 {
			currentCount++
		} else {
			if currentCount > maxCount {
				maxCount = currentCount
			}
			currentCount = 0
		}
	}

	if currentCount > maxCount {
		maxCount = currentCount
	}

	if maxCount == 0 && len(deals) == 1 {
		if (wins && deals[0].Profit > 0) || (!wins && deals[0].Profit < 0) {
			return 1
		}
	}

	return maxCount
}

// CapitalPoint представляет значение капитала на конкретную дату
type CapitalPoint struct {
	Date    time.Time
	Capital float64
}

// BuildCapitalCurve строит кривую капитала из сделок
// Возвращает точки капитала, отсортированные по дате, используя OutDate для каждой сделки
func BuildCapitalCurve(deals []DealPointer, startCapital float64, tradingDates []time.Time) []CapitalPoint {
	if len(deals) == 0 {
		return []CapitalPoint{}
	}

	// Sort deals by OutDate (they should already be sorted, but ensure it)
	sortedDeals := make([]DealPointer, len(deals))
	copy(sortedDeals, deals)

	// Build capital curve from deals
	capitalByDate := make(map[time.Time]float64)

	// Initialize with start capital at the first date
	if len(sortedDeals) > 0 {
		firstDate := sortedDeals[0].OutDate.Truncate(24 * time.Hour)
		capitalByDate[firstDate] = startCapital
	}

	currentCapital := startCapital

	for _, d := range sortedDeals {
		outDate := d.OutDate.Truncate(24 * time.Hour)
		currentCapital += d.Profit
		capitalByDate[outDate] = currentCapital
	}

	// Build sorted list of capital points
	capitalPoints := make([]CapitalPoint, 0, len(capitalByDate))
	for date, capital := range capitalByDate {
		capitalPoints = append(capitalPoints, CapitalPoint{
			Date:    date,
			Capital: capital,
		})
	}

	// Sort by date
	for i := 0; i < len(capitalPoints)-1; i++ {
		for j := i + 1; j < len(capitalPoints); j++ {
			if capitalPoints[j].Date.Before(capitalPoints[i].Date) {
				capitalPoints[i], capitalPoints[j] = capitalPoints[j], capitalPoints[i]
			}
		}
	}

	return capitalPoints
}

// CalculateDrawdowns рассчитывает максимальную просадку и фиксированную максимальную просадку из кривой капитала
func CalculateDrawdowns(capitalPoints []CapitalPoint, startCapital float64) (
	maxDrawdown, maxDrawdownPercent float64,
	maxDrawdownDate time.Time,
	fixedMaxDrawdown float64,
	fixedMaxDrawdownDate time.Time,
) {
	if len(capitalPoints) == 0 || startCapital <= 0 {
		return 0, 0, time.Time{}, 0, time.Time{}
	}

	// Track max drawdown (minimum capital)
	minCapital := capitalPoints[0].Capital
	minCapitalDate := time.Time{} // placeholder, will be updated
	maxDrawdown = startCapital - minCapital // absolute drawdown from start

	// Track fixed max drawdown (peak to trough)
	peak := startCapital
	fixedMaxDrawdown = 0
	fixedMaxDrawdownDate = capitalPoints[0].Date

	// First pass: find minimum capital and its date
	for _, cp := range capitalPoints {
		if cp.Capital < minCapital {
			minCapital = cp.Capital
			minCapitalDate = cp.Date
			maxDrawdown = startCapital - minCapital // absolute drawdown from start
		}
	}

	// Second pass: find peak before min and calculate drawdowns
	peakBeforeMin := startCapital
	for _, cp := range capitalPoints {
		// Update peak if current capital is higher
		if cp.Capital > peak {
			peak = cp.Capital
		}

		// Track peak before minimum for max drawdown percent calculation
		if cp.Date.Before(minCapitalDate) && cp.Capital > peakBeforeMin {
			peakBeforeMin = cp.Capital
		}

		// Track fixed max drawdown (current vs start capital, only when below start)
		// Fixed DD = (startCapital - current) / startCapital * 100
		if cp.Capital < startCapital {
			drawdownPercent := float64(startCapital-cp.Capital) / startCapital * 100
			if drawdownPercent > fixedMaxDrawdown {
				fixedMaxDrawdown = drawdownPercent
				fixedMaxDrawdownDate = cp.Date
			}
		}
	}

	// Calculate max drawdown percent (from peak before min to min)
	if peakBeforeMin > 0 {
		maxDrawdownPercent = (peakBeforeMin - minCapital) / peakBeforeMin * 100
	}

	maxDrawdownDate = minCapitalDate

	return maxDrawdown, maxDrawdownPercent, maxDrawdownDate, fixedMaxDrawdown, fixedMaxDrawdownDate
}

// CalculateDailyReturns рассчитывает дневные доходности из кривой капитала с использованием торговых дат
func CalculateDailyReturns(capitalPoints []CapitalPoint, tradingDates []time.Time) []float64 {
	if len(tradingDates) < 2 || len(capitalPoints) == 0 {
		return []float64{}
	}

	// Create a map of capital by date
	capitalMap := make(map[time.Time]float64)
	for _, cp := range capitalPoints {
		capitalMap[cp.Date] = cp.Capital
	}

	// Get initial capital (first point)
	firstDate := tradingDates[0].Truncate(24 * time.Hour)
	initialCapital := capitalPoints[0].Capital
	if c, ok := capitalMap[firstDate]; ok {
		initialCapital = c
	}

	returns := make([]float64, 0, len(tradingDates)-1)

	for i := 1; i < len(tradingDates); i++ {
		prevDate := tradingDates[i-1].Truncate(24 * time.Hour)
		currDate := tradingDates[i].Truncate(24 * time.Hour)

		prevCapital := initialCapital
		currCapital := initialCapital

		if c, ok := capitalMap[prevDate]; ok {
			prevCapital = c
		}
		if c, ok := capitalMap[currDate]; ok {
			currCapital = c
		}

		if prevCapital != 0 {
			ret := (currCapital - prevCapital) / prevCapital
			returns = append(returns, ret)
		}

		// Update initial capital if we have a capital point
		if _, ok := capitalMap[currDate]; ok {
			initialCapital = currCapital
		}
	}

	return returns
}

// CalculateStdDev рассчитывает выборочное стандартное отклонение (n-1)
func CalculateStdDev(returns []float64) float64 {
	if len(returns) < 2 {
		return 0
	}

	// Calculate mean
	sum := 0.0
	for _, r := range returns {
		sum += r
	}
	mean := sum / float64(len(returns))

	// Calculate variance
	variance := 0.0
	for _, r := range returns {
		diff := r - mean
		variance += diff * diff
	}
	variance /= float64(len(returns) - 1) // Sample variance

	return math.Sqrt(variance)
}

// CalculateSharpeRatio рассчитывает коэффициент Шарпа
// Sharpe = (avgDailyReturn - riskFreeRate/365) / stdDev
func CalculateSharpeRatio(returns []float64, riskFreeRate float64) float64 {
	if len(returns) < 2 {
		return 0
	}

	stdDev := CalculateStdDev(returns)
	if stdDev == 0 {
		return 0
	}

	// Calculate average daily return
	sum := 0.0
	for _, r := range returns {
		sum += r
	}
	avgReturn := sum / float64(len(returns))

	dailyRiskFree := riskFreeRate / 365

	return (avgReturn - dailyRiskFree) / stdDev
}

// CalculateSortinoRatio рассчитывает коэффициент Сортино (stdDev только по отрицательным доходностям)
func CalculateSortinoRatio(returns []float64, riskFreeRate float64) float64 {
	if len(returns) < 2 {
		return 0
	}

	// Filter negative returns only
	negativeReturns := make([]float64, 0)
	for _, r := range returns {
		if r < 0 {
			negativeReturns = append(negativeReturns, r)
		}
	}

	// Need at least 2 negative returns for stdDev
	if len(negativeReturns) < 2 {
		return 0
	}

	stdDevNeg := CalculateStdDev(negativeReturns)
	if stdDevNeg == 0 {
		return 0
	}

	// Calculate average daily return
	sum := 0.0
	for _, r := range returns {
		sum += r
	}
	avgReturn := sum / float64(len(returns))

	dailyRiskFree := riskFreeRate / 365

	return (avgReturn - dailyRiskFree) / stdDevNeg
}

// CalculateRecoveryFactor рассчитывает фактор восстановления
func CalculateRecoveryFactor(totalProfit, maxDrawdown float64) float64 {
	if maxDrawdown == 0 {
		return 0
	}
	return totalProfit / maxDrawdown
}

// CalculateBarsPerDeal рассчитывает среднее количество баров на сделку с использованием торговых дат
func CalculateBarsPerDeal(deals []DealPointer, tradingDates []time.Time) float64 {
	if len(deals) == 0 || len(tradingDates) < 2 {
		return 0
	}

	// Create a set of trading dates
	tradingDateSet := make(map[time.Time]struct{})
	for _, d := range tradingDates {
		tradingDateSet[d.Truncate(24*time.Hour)] = struct{}{}
	}

	totalBars := 0

	for _, deal := range deals {
		inDate := deal.InDate.Truncate(24 * time.Hour)
		outDate := deal.OutDate.Truncate(24 * time.Hour)

		// Count trading dates between inDate and outDate (inclusive)
		bars := 0
		for td := inDate; !td.After(outDate); td = td.AddDate(0, 0, 1) {
			if _, ok := tradingDateSet[td]; ok {
				bars++
			}
		}
		totalBars += bars
	}

	return float64(totalBars) / float64(len(deals))
}

// CalculateAnnualReturn рассчитывает годовую доходность
func CalculateAnnualReturn(profitPercent float64, from, to time.Time) float64 {
	days := to.Sub(from).Hours() / 24
	if days <= 0 {
		return 0
	}

	// ((1 + profitPercent/100)^(365/days) - 1) * 100
	profitDecimal := profitPercent / 100
	annualFactor := math.Pow(1+profitDecimal, 365/days)
	return (annualFactor - 1) * 100
}

// CalculateMonthlyReturn рассчитывает месячную доходность
func CalculateMonthlyReturn(profitPercent float64, from, to time.Time) float64 {
	days := to.Sub(from).Hours() / 24
	if days <= 0 {
		return 0
	}

	// ((1 + profitPercent/100)^(30/days) - 1) * 100
	profitDecimal := profitPercent / 100
	monthlyFactor := math.Pow(1+profitDecimal, 30/days)
	return (monthlyFactor - 1) * 100
}
