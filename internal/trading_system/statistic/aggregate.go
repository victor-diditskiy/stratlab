package statistic

import (
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// SumProfit возвращает сумму всех прибылей
func SumProfit(dealList []*deals.Deal) float64 {
	var total float64
	for _, d := range dealList {
		total += d.Profit
	}
	return total
}

// SumCommission возвращает сумму всех комиссий
func SumCommission(dealList []*deals.Deal) float64 {
	var total float64
	for _, d := range dealList {
		total += d.Commission
	}
	return total
}

// SumSlippage возвращает сумму всех проскальзываний
func SumSlippage(dealList []*deals.Deal) float64 {
	var total float64
	for _, d := range dealList {
		total += d.Slippage
	}
	return total
}

// SumMFE возвращает сумму всех MFE
func SumMFE(dealList []*deals.Deal) float64 {
	var total float64
	for _, d := range dealList {
		total += d.MFE
	}
	return total
}

// SumMAE возвращает сумму всех MAE
func SumMAE(dealList []*deals.Deal) float64 {
	var total float64
	for _, d := range dealList {
		total += d.MAE
	}
	return total
}

// AvgProfit возвращает среднюю прибыль
func AvgProfit(dealList []*deals.Deal) float64 {
	if len(dealList) == 0 {
		return 0
	}
	return SumProfit(dealList) / float64(len(dealList))
}

// AvgProfitPercent возвращает средний процент прибыли
func AvgProfitPercent(dealList []*deals.Deal) float64 {
	if len(dealList) == 0 {
		return 0
	}
	var total float64
	for _, d := range dealList {
		total += d.ProfitRel
	}
	return total / float64(len(dealList))
}
