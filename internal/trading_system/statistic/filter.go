package statistic

import (
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// FilterWins возвращает только выигрышные сделки (Profit > 0)
func FilterWins(dealList []*deals.Deal) []*deals.Deal {
	result := make([]*deals.Deal, 0, len(dealList))
	for _, d := range dealList {
		if d.Profit > 0 {
			result = append(result, d)
		}
	}
	return result
}

// FilterLosses возвращает только убыточные сделки (Profit < 0)
func FilterLosses(dealList []*deals.Deal) []*deals.Deal {
	result := make([]*deals.Deal, 0, len(dealList))
	for _, d := range dealList {
		if d.Profit < 0 {
			result = append(result, d)
		}
	}
	return result
}

// filterFloat64 фильтрует []float64 по предикату
func filterFloat64(data []float64, fn func(float64) bool) []float64 {
	result := make([]float64, 0, len(data))
	for _, v := range data {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}
