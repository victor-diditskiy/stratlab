package statistic

import (
	"math"
	"time"
)

// DailyReturns рассчитывает дневные доходности из кривой капитала
func DailyReturns(capitalPoints []CapitalPoint) []float64 {
	if len(capitalPoints) == 0 {
		return []float64{}
	}

	var tradingDates []time.Time
	for _, cp := range capitalPoints {
		tradingDates = append(tradingDates, cp.Date)
	}

	// Создаём карту капитала по датам
	capitalMap := make(map[time.Time]float64)
	for _, cp := range capitalPoints {
		capitalMap[cp.Date] = cp.Capital
	}

	// Устанавливаем начальный резервный капитал из первой точки
	firstDate := tradingDates[0].Truncate(24 * time.Hour)
	fallbackCapital := capitalPoints[0].Capital
	if c, ok := capitalMap[firstDate]; ok {
		fallbackCapital = c
	}

	returns := make([]float64, 0, len(tradingDates)-1)

	for i := 1; i < len(tradingDates); i++ {
		prevDate := tradingDates[i-1].Truncate(24 * time.Hour)
		currDate := tradingDates[i].Truncate(24 * time.Hour)

		prevCapital := fallbackCapital
		currCapital := fallbackCapital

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

		if _, ok := capitalMap[currDate]; ok {
			fallbackCapital = currCapital
		}
	}

	return returns
}

// AnnualReturn рассчитывает годовую доходность
func AnnualReturn(profitPercent float64, from, to time.Time) float64 {
	days := to.Sub(from).Hours() / 24
	if days <= 0 {
		return 0
	}

	// (1 + profitPercent/100)^(365/days) - 1
	annualFactor := math.Pow(1+profitPercent, 365/days)
	return annualFactor - 1
}

// MonthlyReturn рассчитывает месячную доходность
func MonthlyReturn(profitPercent float64, from, to time.Time) float64 {
	days := to.Sub(from).Hours() / 24
	if days <= 0 {
		return 0
	}

	// (1 + profitPercent/100)^(30/days) - 1
	monthlyFactor := math.Pow(1+profitPercent, 30/days)
	return monthlyFactor - 1
}
