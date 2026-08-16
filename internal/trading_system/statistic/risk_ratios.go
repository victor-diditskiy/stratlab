package statistic

// SharpeRatio рассчитывает коэффициент Шарпа
// Sharpe = (avgDailyReturn - riskFreeRate/365) / stdDev
func SharpeRatio(avgProfit float64, stdDev float64, riskFreeRate float64) float64 {
	if stdDev == 0 {
		return 0
	}

	dailyRiskFree := riskFreeRate / 365

	return (avgProfit - dailyRiskFree) / stdDev
}

// SortinoRatio рассчитывает коэффициент Сортино (stdDev только по отрицательным доходностям)
// Sortino = (avgReturn - riskFreeRate/365) / stdNegativeDev
func SortinoRatio(avgReturn float64, stdNegativeDev float64, riskFreeRate float64) float64 {
	if stdNegativeDev == 0 {
		return 0
	}

	dailyRiskFree := riskFreeRate / 365

	return (avgReturn - dailyRiskFree) / stdNegativeDev
}

// RecoveryFactor рассчитывает фактор восстановления
func RecoveryFactor(totalProfit, maxDrawdown float64) float64 {
	if maxDrawdown == 0 {
		return 0
	}
	return totalProfit / maxDrawdown
}
