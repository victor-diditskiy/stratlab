package report

import (
	"math"
	"sort"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// DealPointer is a type alias to work around import issues
type DealPointer = *deals.Deal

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
		} else if !wins && !isWin { // !isWin already means Profit <= 0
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
		firstDate := sortedDeals[0].InDate.Truncate(24 * time.Hour)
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
	sort.Slice(capitalPoints, func(i, j int) bool {
		return capitalPoints[i].Date.Before(capitalPoints[j].Date)
	})

	return capitalPoints
}

// CalculateDrawdowns рассчитывает:
// - maxDrawdown: классический peak-to-trough по всей кривой капитала (максимум пик - последующий минимум)
// - maxDrawdownPercent: процент maxDrawdown относительно пика
// - fixedMaxDrawdown: максимальный убыток по одной сделке (max |Profit| среди убыточных сделок)
// - fixedMaxDrawdownPercent: процент убытка по одной сделке относительно startCapital
// - maxDrawdownPeriod: максимальный период просадки (в днях) — от пика до восстановления
func CalculateDrawdowns(capitalPoints []CapitalPoint, deals []DealPointer, startCapital float64) (
	maxDrawdown, maxDrawdownPercent float64,
	maxDrawdownDate time.Time,
	fixedMaxDrawdown, fixedMaxDrawdownPercent float64,
	fixedMaxDrawdownDate time.Time,
) {
	if startCapital <= 0 {
		return 0, 0, time.Time{}, 0, 0, time.Time{}
	}

	// === maxDrawdown: инкрементальный peak-to-trough O(n) ===
	peak := startCapital
	maxDrawdown = 0
	maxDrawdownDate = time.Time{}

	for _, cp := range capitalPoints {
		if cp.Capital > peak {
			// Новый пик
			peak = cp.Capital
		} else {
			// Просадка от пика
			drawdown := peak - cp.Capital
			if drawdown > maxDrawdown {
				maxDrawdown = drawdown
				maxDrawdownDate = cp.Date
			}
		}
	}

	// maxDrawdownPercent: процент относительно пика
	if peak > 0 {
		maxDrawdownPercent = (maxDrawdown / peak) * 100
	}

	// === fixedMaxDrawdown: максимальный убыток по одной сделке ===
	fixedMaxDrawdown = 0
	fixedMaxDrawdownDate = time.Time{}

	for _, d := range deals {
		if d.Profit < 0 && math.Abs(d.Profit) > fixedMaxDrawdown {
			fixedMaxDrawdown = math.Abs(d.Profit)
			fixedMaxDrawdownDate = d.OutDate
		}
	}

	// fixedMaxDrawdownPercent: процент относительно startCapital
	if startCapital > 0 {
		fixedMaxDrawdownPercent = (fixedMaxDrawdown / startCapital) * 100
	}

	return maxDrawdown, maxDrawdownPercent, maxDrawdownDate, fixedMaxDrawdown, fixedMaxDrawdownPercent, fixedMaxDrawdownDate
}

// MaxDrawdownPeriodInfo содержит информацию о максимальном периоде просадки
type MaxDrawdownPeriodInfo struct {
	StartDate    time.Time // Дата достижения пика
	EndDate      time.Time // Дата восстановления до пика
	DurationDays int       // Продолжительность в днях
	PeakValue    float64   // Значение пика
	TroughValue  float64   // Минимальное значение в период просадки
}

// CalculateMaxDrawdownPeriod рассчитывает максимальный период просадки (в днях).
// Период просадки: от достижения пика (High Watermark) до момента восстановления
// до значения этого пика.
// Алгоритм: O(n) - один проход по кривой капитала.
// Возвращает структуру с информацией о периоде.
// Период просадки: от даты достижения пика (High Watermark) до даты восстановления
// до значения этого пика. Если восстановления нет - до последней даты.
func CalculateMaxDrawdownPeriod(capitalPoints []CapitalPoint) MaxDrawdownPeriodInfo {
	if len(capitalPoints) == 0 {
		return MaxDrawdownPeriodInfo{}
	}

	// maxPeriod: максимальный найденный период просадки
	var maxPeriod MaxDrawdownPeriodInfo

	// highWatermark: текущий пик (High Watermark)
	// highWatermarkDate: дата установки текущего пика
	highWatermark := capitalPoints[0].Capital
	highWatermarkDate := capitalPoints[0].Date

	// inDrawdown: находимся ли мы в просадке (ниже highWatermark)
	inDrawdown := false
	// troughValue: минимальное значение в текущей просадке
	troughValue := highWatermark

	// recoveryTarget: значение для восстановления (это highWatermark на момент начала просадки)
	var recoveryTarget float64

	for i := 1; i < len(capitalPoints); i++ {
		cp := capitalPoints[i]

		if cp.Capital >= highWatermark {
			// Капитал превысил текущий High Watermark

			// Если мы были в просадке и она завершилась
			if inDrawdown && cp.Capital >= recoveryTarget {
				// Период просадки завершён: от highWatermarkDate до cp.Date
				durationDays := int(cp.Date.Sub(highWatermarkDate).Hours() / 24)
				if durationDays > maxPeriod.DurationDays {
					maxPeriod = MaxDrawdownPeriodInfo{
						StartDate:    highWatermarkDate,
						EndDate:      cp.Date,
						DurationDays: durationDays,
						PeakValue:    highWatermark,
						TroughValue:  troughValue,
					}
				}
			}

			// Устанавливаем новый пик (High Watermark)
			highWatermark = cp.Capital
			highWatermarkDate = cp.Date
			inDrawdown = false
			troughValue = highWatermark
		} else {
			// Мы в просадке (ниже High Watermark)

			// Если только что начали просадку - запоминаем цель восстановления
			if !inDrawdown {
				recoveryTarget = highWatermark
			}

			inDrawdown = true

			// Обновляем минимум (trough)
			if cp.Capital < troughValue {
				troughValue = cp.Capital
			}
		}
	}

	// Если последняя просадка не восстановилась - период от пика до последней даты
	if inDrawdown && troughValue < highWatermark {
		lastPoint := capitalPoints[len(capitalPoints)-1]
		durationDays := int(lastPoint.Date.Sub(highWatermarkDate).Hours() / 24)
		if durationDays > maxPeriod.DurationDays {
			maxPeriod = MaxDrawdownPeriodInfo{
				StartDate:    highWatermarkDate,
				EndDate:      lastPoint.Date,
				DurationDays: durationDays,
				PeakValue:    highWatermark,
				TroughValue:  troughValue,
			}
		}
	}

	return maxPeriod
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
