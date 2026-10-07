package statistic

import (
	"fmt"
	"time"
)

// DrawdownResults разделяет денежный/относительный максимумы и длительность.
type DrawdownResults struct {
	MaxDrawdown         float64
	MaxDrawdownFraction float64
	MaxDrawdownDate     *time.Time
	PeriodDays          int
	PeriodStart         *time.Time
	PeriodEnd           *time.Time
}

// CalculateDrawdowns начинает ряд с E0 на from и сохраняет первые максимумы при ties.
// Ошибка входов означает отсутствие результата целиком.
func CalculateDrawdowns(points []CapitalPoint, startCapital float64, from time.Time) (DrawdownResults, error) {
	result := DrawdownResults{}
	if !finiteMetric(startCapital) || startCapital <= 0 {
		return result, fmt.Errorf("initial capital must be finite and positive")
	}
	peak := startCapital
	peakDay := from.UTC().Truncate(24 * time.Hour)
	var previousDay time.Time
	inDrawdown := false
	finishPeriod := func(end time.Time) {
		days := int(end.Sub(peakDay).Hours() / 24)
		if result.PeriodStart == nil || days > result.PeriodDays {
			start := peakDay
			result.PeriodDays, result.PeriodStart, result.PeriodEnd = days, &start, &end
		}
	}
	for _, point := range points {
		day := point.Date.UTC().Truncate(24 * time.Hour)
		if !finiteMetric(point.Capital) || day.Before(from.UTC().Truncate(24*time.Hour)) || (!previousDay.IsZero() && !day.After(previousDay)) {
			return DrawdownResults{}, fmt.Errorf("invalid capital point on %s", day.Format(time.DateOnly))
		}
		previousDay = day
		if point.Capital >= peak {
			if inDrawdown {
				finishPeriod(day)
			}
			peak, peakDay, inDrawdown = point.Capital, day, false
			continue
		}
		inDrawdown = true
		money := peak - point.Capital
		fraction := money / peak
		if !finiteMetric(money) || !finiteMetric(fraction) {
			return DrawdownResults{}, fmt.Errorf("non-finite drawdown")
		}
		if money > result.MaxDrawdown {
			result.MaxDrawdown = money
			date := day
			result.MaxDrawdownDate = &date
		}
		if fraction > result.MaxDrawdownFraction {
			result.MaxDrawdownFraction = fraction
		}
	}
	if inDrawdown {
		finishPeriod(previousDay)
	}
	return result, nil
}

// CalmarRatio использует относительную просадку; неизвестные операнды сохраняют NULL.
func CalmarRatio(annualReturn, maxDrawdownFraction *float64) *float64 {
	if annualReturn == nil || maxDrawdownFraction == nil || !finiteMetric(*annualReturn) || !finiteMetric(*maxDrawdownFraction) || *maxDrawdownFraction <= 0 {
		return nil
	}
	value := *annualReturn / *maxDrawdownFraction
	if !finiteMetric(value) {
		return nil
	}
	return &value
}
