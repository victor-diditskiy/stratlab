package statistic

import (
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// tradingDatesForRange генерирует список торговых дат от from до to включительно
func tradingDatesForRange(from, to time.Time) []time.Time {
	var dates []time.Time
	for d := from; !d.After(to); d = d.Add(24 * time.Hour) {
		dates = append(dates, d)
	}
	return dates
}

// ConvertToDealsAndBuildCurve вспомогательная функция для создания кривой капитала из доходностей
func ConvertToDealsAndBuildCurve(profits []float64) []CapitalPoint {
	startCapital := 1.0
	dealList := make([]*deals.Deal, len(profits))
	tm := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, p := range profits {
		dealList[i] = &deals.Deal{
			Profit:  p,
			InDate:  tm.Add(time.Duration(i) * 24 * time.Hour),
			OutDate: tm.Add(time.Duration(i+1) * 24 * time.Hour),
		}
	}
	tradingDates := tradingDatesForRange(tm, tm.Add(time.Duration(len(profits))*24*time.Hour))
	return BuildCapitalCurve(dealList, startCapital, tradingDates)
}
