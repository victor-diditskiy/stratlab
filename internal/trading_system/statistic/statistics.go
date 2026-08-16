package statistic

import "math"

// StdDev рассчитывает выборочное стандартное отклонение (n-1)
func StdDev(returns []float64) float64 {
	if len(returns) < 2 {
		return 0
	}

	// Вычисляем среднее
	sum := 0.0
	for _, r := range returns {
		sum += r
	}
	mean := sum / float64(len(returns))

	// Вычисляем дисперсию
	variance := 0.0
	for _, r := range returns {
		diff := r - mean
		variance += diff * diff
	}
	variance /= float64(len(returns) - 1) // Выборочная дисперсия

	return math.Sqrt(variance)
}

// Mean рассчитывает среднее арифметическое доходностей
func Mean(returns []float64) float64 {
	if len(returns) == 0 {
		return 0
	}
	sum := 0.0
	for _, r := range returns {
		sum += r
	}
	return sum / float64(len(returns))
}

// StdNegativeDev рассчитывает стандартное отклонение только отрицательных доходностей
func StdNegativeDev(returns []float64) float64 {
	negativeReturns := make([]float64, 0)
	for _, r := range returns {
		if r < 0 {
			negativeReturns = append(negativeReturns, r)
		}
	}
	if len(negativeReturns) < 2 {
		return 0
	}
	return StdDev(negativeReturns)
}
