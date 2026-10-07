package statistic

import (
	"fmt"
	"sort"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// CanonicalTradingDays нормализует полный календарь источника в уникальные UTC дни.
// Интервал включителен; nil означает отсутствие календаря, пустой slice — известный N=0.
func CanonicalTradingDays(dates []time.Time, from, to time.Time) ([]time.Time, error) {
	if dates == nil {
		return nil, fmt.Errorf("missing trading calendar")
	}
	if to.Before(from) {
		return nil, fmt.Errorf("calendar interval is reversed")
	}
	first, last := from.UTC().Truncate(24*time.Hour), to.UTC().Truncate(24*time.Hour)
	unique := make(map[time.Time]struct{}, len(dates))
	for _, date := range dates {
		day := date.UTC().Truncate(24 * time.Hour)
		if !day.Before(first) && !day.After(last) {
			unique[day] = struct{}{}
		}
	}
	result := make([]time.Time, 0, len(unique))
	for day := range unique {
		result = append(result, day)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Before(result[j]) })
	return result, nil
}

// BuildCanonicalCapitalCurve строит realized equity только по календарю источника.
// Исходные сделки и календарь не сортируются на месте; fallback по OutDate отсутствует.
func BuildCanonicalCapitalCurve(dealList []*deals.Deal, startCapital float64, tradingDates []time.Time, from, to time.Time) ([]CapitalPoint, error) {
	if !finiteMetric(startCapital) || startCapital <= 0 {
		return nil, fmt.Errorf("initial capital must be finite and positive")
	}
	days, err := CanonicalTradingDays(tradingDates, from, to)
	if err != nil {
		return nil, err
	}
	ordered := append([]*deals.Deal(nil), dealList...)
	for i, deal := range ordered {
		if deal == nil || !finiteMetric(deal.Profit) {
			return nil, fmt.Errorf("invalid profit in deal %d", i)
		}
		if deal.OutDate.Before(deal.InDate) {
			return nil, fmt.Errorf("deal %d exits before entry", i)
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].OutDate.Before(ordered[j].OutDate) })
	result := make([]CapitalPoint, 0, len(days))
	capital := startCapital
	next := 0
	for _, day := range days {
		for next < len(ordered) && !ordered[next].OutDate.UTC().Truncate(24*time.Hour).After(day) {
			capital += ordered[next].Profit
			if !finiteMetric(capital) {
				return nil, fmt.Errorf("non-finite equity on %s", day.Format(time.DateOnly))
			}
			next++
		}
		result = append(result, CapitalPoint{Date: day, Capital: capital})
	}
	return result, nil
}

// BuildCapitalCurve строит кривую капитала с точкой на каждую торговую дату.
// Для каждой даты из tradingDates вычисляется капитал: startCapital + сумма Profit всех сделок,
// закрытых на или до этой даты. Если на дату нет сделок, капитал переносится с предыдущей даты.
// Первая точка = startCapital на первую торговую дату.
// Если tradingDates пуст, используется fallback: даты берутся из OutDate сделок.
func BuildCapitalCurve(dealList []*deals.Deal, startCapital float64, tradingDates []time.Time) []CapitalPoint {
	// Если торговые даты не переданы, строим их из OutDate сделок (fallback)
	if len(tradingDates) == 0 {
		return buildCapitalCurveFromDeals(dealList, startCapital)
	}

	// Сортируем сделки по OutDate
	sortedDeals := make([]*deals.Deal, len(dealList))
	copy(sortedDeals, dealList)
	sort.Slice(sortedDeals, func(i, j int) bool {
		return sortedDeals[i].OutDate.Before(sortedDeals[j].OutDate)
	})

	// Сортируем торговые даты
	sortedDates := make([]time.Time, len(tradingDates))
	copy(sortedDates, tradingDates)
	sort.Slice(sortedDates, func(i, j int) bool {
		return sortedDates[i].Before(sortedDates[j])
	})

	capitalPoints := make([]CapitalPoint, 0, len(sortedDates))
	currentCapital := startCapital
	dealIndex := 0

	for _, td := range sortedDates {
		date := td.Truncate(24 * time.Hour)

		// Применяем все сделки, закрытые на или до этой даты
		for dealIndex < len(sortedDeals) {
			dealOutDate := sortedDeals[dealIndex].OutDate.Truncate(24 * time.Hour)
			if !dealOutDate.After(date) {
				currentCapital += sortedDeals[dealIndex].Profit
				dealIndex++
			} else {
				break
			}
		}

		capitalPoints = append(capitalPoints, CapitalPoint{
			Date:    date,
			Capital: currentCapital,
		})
	}

	return capitalPoints
}

// buildCapitalCurveFromDeals строит кривую капитала из дат закрытия сделок (без торговых дат).
// Используется как fallback, когда tradingDates не переданы.
func buildCapitalCurveFromDeals(dealList []*deals.Deal, startCapital float64) []CapitalPoint {
	if len(dealList) == 0 {
		return []CapitalPoint{}
	}

	// Сортируем сделки по OutDate
	sortedDeals := make([]*deals.Deal, len(dealList))
	copy(sortedDeals, dealList)
	sort.Slice(sortedDeals, func(i, j int) bool {
		return sortedDeals[i].OutDate.Before(sortedDeals[j].OutDate)
	})

	// Собираем уникальные даты закрытия сделок
	dateMap := make(map[time.Time]bool)
	for _, d := range sortedDeals {
		date := d.OutDate.Truncate(24 * time.Hour)
		dateMap[date] = true
	}

	uniqueDates := make([]time.Time, 0, len(dateMap))
	for date := range dateMap {
		uniqueDates = append(uniqueDates, date)
	}
	sort.Slice(uniqueDates, func(i, j int) bool {
		return uniqueDates[i].Before(uniqueDates[j])
	})

	capitalPoints := make([]CapitalPoint, 0, len(uniqueDates))
	currentCapital := startCapital
	dealIndex := 0

	for _, date := range uniqueDates {
		for dealIndex < len(sortedDeals) {
			dealOutDate := sortedDeals[dealIndex].OutDate.Truncate(24 * time.Hour)
			if !dealOutDate.After(date) {
				currentCapital += sortedDeals[dealIndex].Profit
				dealIndex++
			} else {
				break
			}
		}

		capitalPoints = append(capitalPoints, CapitalPoint{
			Date:    date,
			Capital: currentCapital,
		})
	}

	return capitalPoints
}
