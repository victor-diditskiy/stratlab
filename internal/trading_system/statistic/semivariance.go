package statistic

import "math"

// SemivarianceWorseThanAvg рассчитывает полудисперсию "хуже среднего".
// Фильтрует доходности < avgReturn, считает сумму квадратов отклонений от avgReturn,
// делит на N (population semideviation).
func SemivarianceWorseThanAvg(returns []float64, avgReturn float64) float64 {
	if len(returns) == 0 {
		return 0
	}
	belowAvg := filterFloat64(returns, func(r float64) bool { return r < avgReturn })
	if len(belowAvg) == 0 {
		return 0
	}
	sumSq := 0.0
	for _, v := range belowAvg {
		diff := v - avgReturn
		sumSq += diff * diff
	}
	return sumSq / float64(len(returns))
}

// SemideviationWorseThanAvg рассчитывает полуотклонение "хуже среднего" (sqrt semideviation).
func SemideviationWorseThanAvg(returns []float64, avgReturn float64) float64 {
	return math.Sqrt(SemivarianceWorseThanAvg(returns, avgReturn))
}

// DownsideSemivariance рассчитывает нижнюю полудисперсию (только убытки < 0).
// Фильтрует отрицательные доходности, считает их среднее, сумму квадратов отклонений от их среднего,
// делит на N.
func DownsideSemivariance(returns []float64) float64 {
	if len(returns) == 0 {
		return 0
	}
	negative := filterFloat64(returns, func(r float64) bool { return r < 0 })
	if len(negative) == 0 {
		return 0
	}
	meanNeg := Mean(negative)
	sumSq := 0.0
	for _, v := range negative {
		diff := v - meanNeg
		sumSq += diff * diff
	}
	return sumSq / float64(len(returns))
}

// DownsideSemideviation рассчитывает нижнее полуотклонение (sqrt semideviation).
func DownsideSemideviation(returns []float64) float64 {
	return math.Sqrt(DownsideSemivariance(returns))
}

// UpsideSemivariance рассчитывает верхнюю полудисперсию (только прибыли > 0).
// Фильтрует положительные доходности, считает их среднее, сумму квадратов отклонений от их среднего,
// делит на N.
func UpsideSemivariance(returns []float64) float64 {
	if len(returns) == 0 {
		return 0
	}
	positive := filterFloat64(returns, func(r float64) bool { return r > 0 })
	if len(positive) == 0 {
		return 0
	}
	meanPos := Mean(positive)
	sumSq := 0.0
	for _, v := range positive {
		diff := v - meanPos
		sumSq += diff * diff
	}
	return sumSq / float64(len(returns))
}

// UpsideSemideviation рассчитывает верхнее полуотклонение (sqrt semideviation).
func UpsideSemideviation(returns []float64) float64 {
	return math.Sqrt(UpsideSemivariance(returns))
}

// DeviationStability рассчитывает коэффициент стабильности (upside/downside).
// > 1 — прибыли волатильнее убытков (хорошо).
func DeviationStability(upside, downside float64) float64 {
	if downside == 0 {
		return 0
	}
	return upside / downside
}
