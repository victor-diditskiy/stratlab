package statistic

import (
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// BarsPerDeal рассчитывает среднее количество баров на сделку с использованием торговых дат
func BarsPerDeal(dealList []*deals.Deal, tradingDates []time.Time) float64 {
	if len(dealList) == 0 || len(tradingDates) < 2 {
		return 0
	}

	// Создаём набор торговых дат
	tradingDateSet := make(map[time.Time]struct{})
	for _, d := range tradingDates {
		tradingDateSet[d.Truncate(24*time.Hour)] = struct{}{}
	}

	totalBars := 0

	for _, deal := range dealList {
		inDate := deal.InDate.Truncate(24 * time.Hour)
		outDate := deal.OutDate.Truncate(24 * time.Hour)

		// Считаем торговые даты между inDate и outDate (включительно)
		bars := 0
		for td := inDate; !td.After(outDate); td = td.AddDate(0, 0, 1) {
			if _, ok := tradingDateSet[td]; ok {
				bars++
			}
		}
		totalBars += bars
	}

	return float64(totalBars) / float64(len(dealList))
}
