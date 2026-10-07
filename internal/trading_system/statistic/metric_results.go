package statistic

import (
	"fmt"
	"math"
	"time"

	"github.com/pkg/errors"
)

var ErrInvalidEquity = errors.New("non-positive previous equity")

// RiskMetricResults хранит дневные отклонения и годовые коэффициенты.
// nil отличается от определённого нуля; причины относятся к именам полей контракта.
type RiskMetricResults struct {
	SharpeRatio           *float64          `json:"sharpe_ratio"`
	SortinoRatio          *float64          `json:"sortino_ratio"`
	StdDev                *float64          `json:"std_dev"`
	StdNegativeDev        *float64          `json:"std_negative_dev"`
	Semideviation         *float64          `json:"semideviation"`
	UpsideSemideviation   *float64          `json:"upside_semideviation"`
	DownsideSemideviation *float64          `json:"downside_semideviation"`
	DeviationStability    *float64          `json:"deviation_stability"`
	UnavailableReasons    map[string]string `json:"unavailable_reasons"`
}

// DailyReturnsFromCapital включает первое наблюдение относительно StartCapital.
// Недопустимый предыдущий equity отвергает весь ряд, а не отдельное наблюдение.
func DailyReturnsFromCapital(points []CapitalPoint, startCapital float64) ([]float64, error) {
	if !finiteMetric(startCapital) || startCapital <= 0 {
		return nil, fmt.Errorf("invalid initial equity")
	}
	result := make([]float64, 0, len(points))
	previous := startCapital
	var previousDay time.Time
	for _, point := range points {
		day := point.Date.UTC().Truncate(24 * time.Hour)
		if !previousDay.IsZero() && !day.After(previousDay) {
			return nil, fmt.Errorf("capital points must have unique chronological UTC days")
		}
		if previous <= 0 {
			return nil, fmt.Errorf("%w on %s", ErrInvalidEquity, day.Format(time.DateOnly))
		}
		if !finiteMetric(previous) || !finiteMetric(point.Capital) {
			return nil, fmt.Errorf("invalid equity on %s", day.Format(time.DateOnly))
		}
		value := (point.Capital - previous) / previous
		if !finiteMetric(value) {
			return nil, fmt.Errorf("non-finite daily return on %s", day.Format(time.DateOnly))
		}
		result = append(result, value)
		previous, previousDay = point.Capital, day
	}
	return result, nil
}

// RiskMetricsFromCapital оставляет остальные результаты отчёта доступными при
// неположительном предыдущем equity: только зависимые риск-метрики становятся NULL.
func RiskMetricsFromCapital(points []CapitalPoint, startCapital, annualRiskFreeRate float64) (RiskMetricResults, error) {
	result, err := CalculateRiskMetrics(nil, annualRiskFreeRate)
	if err != nil {
		return result, err
	}
	returns, err := DailyReturnsFromCapital(points, startCapital)
	if errors.Is(err, ErrInvalidEquity) {
		for field := range result.UnavailableReasons {
			result.UnavailableReasons[field] = "invalid_equity"
		}
		return result, nil
	}
	if err != nil {
		return result, err
	}
	return CalculateRiskMetrics(returns, annualRiskFreeRate)
}

// CalculateRiskMetrics применяет effective daily MAR и независимые правила N=0/1/2.
func CalculateRiskMetrics(returns []float64, annualRiskFreeRate float64) (RiskMetricResults, error) {
	result := RiskMetricResults{UnavailableReasons: make(map[string]string)}
	if !finiteMetric(annualRiskFreeRate) || annualRiskFreeRate <= -1 {
		return result, fmt.Errorf("annual risk-free rate must be finite and greater than -1")
	}
	for _, value := range returns {
		if !finiteMetric(value) {
			return result, fmt.Errorf("daily returns contain a non-finite value")
		}
	}
	if len(returns) == 0 {
		for _, field := range []string{"sharpe_ratio", "sortino_ratio", "std_dev", "std_negative_dev",
			"semideviation", "upside_semideviation", "downside_semideviation", "deviation_stability"} {
			result.UnavailableReasons[field] = "insufficient_samples"
		}
		return result, nil
	}
	q := math.Expm1(math.Log1p(annualRiskFreeRate) / 252)
	mean, deviation := sampleMoments(returns)
	negative := make([]float64, 0, len(returns))
	positive := make([]float64, 0, len(returns))
	for _, value := range returns {
		if value < 0 {
			negative = append(negative, value)
		} else if value > 0 {
			positive = append(positive, value)
		}
	}
	_, negativeDeviation := sampleMoments(negative)
	positiveMean, _ := sampleMoments(positive)
	var belowMeanNorm, downsideNorm, upsideNorm float64
	for _, value := range returns {
		belowMeanNorm = math.Hypot(belowMeanNorm, math.Min(value-mean, 0))
		downsideNorm = math.Hypot(downsideNorm, math.Min(value-q, 0))
		if value > 0 {
			upsideNorm = math.Hypot(upsideNorm, value-positiveMean)
		}
	}
	denominator := math.Sqrt(float64(len(returns)))
	result.StdDev = result.available("std_dev", deviation, "insufficient_samples")
	result.StdNegativeDev = result.available("std_negative_dev", negativeDeviation, "insufficient_samples")
	result.Semideviation = result.number("semideviation", belowMeanNorm/denominator)
	result.UpsideSemideviation = result.number("upside_semideviation", upsideNorm/denominator)
	result.DownsideSemideviation = result.number("downside_semideviation", downsideNorm/denominator)
	annualExcess := math.Sqrt(252) * (mean - q)
	result.SharpeRatio = result.ratio("sharpe_ratio", annualExcess, result.StdDev, result.UnavailableReasons["std_dev"])
	result.SortinoRatio = result.ratio("sortino_ratio", annualExcess, result.DownsideSemideviation, result.UnavailableReasons["downside_semideviation"])
	if result.UpsideSemideviation != nil {
		result.DeviationStability = result.ratio("deviation_stability", *result.UpsideSemideviation, result.DownsideSemideviation, result.UnavailableReasons["downside_semideviation"])
	} else {
		result.UnavailableReasons["deviation_stability"] = "non_finite_result"
	}
	return result, nil
}

// CompoundedReturn использует точные сутки периода; отрицательное основание не определено.
// months/years задаются количеством календарных суток: 30 или 365.
func CompoundedReturn(profitFraction float64, from, to time.Time, periodDays float64) *float64 {
	days := to.Sub(from).Hours() / 24
	if !finiteMetric(profitFraction) || profitFraction < -1 || days <= 0 ||
		!finiteMetric(periodDays) || periodDays <= 0 {
		return nil
	}
	if profitFraction == -1 {
		value := -1.0
		return &value
	}
	value := math.Expm1(math.Log1p(profitFraction) * periodDays / days)
	if !finiteMetric(value) {
		return nil
	}
	return &value
}

// sampleMoments вычисляет среднее и sample SD с делителем N-1.
func sampleMoments(values []float64) (float64, *float64) {
	if len(values) == 0 {
		return 0, nil
	}
	mean := values[0]
	for i := 1; i < len(values); i++ {
		mean += (values[i] - mean) / float64(i+1)
	}
	if len(values) == 1 {
		return mean, nil
	}
	var norm float64
	for _, value := range values {
		norm = math.Hypot(norm, value-mean)
	}
	deviation := norm / math.Sqrt(float64(len(values)-1))
	return mean, &deviation
}

func finiteMetric(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

func (r *RiskMetricResults) number(field string, value float64) *float64 {
	if !finiteMetric(value) {
		r.UnavailableReasons[field] = "non_finite_result"
		return nil
	}
	return &value
}

func (r *RiskMetricResults) available(field string, value *float64, reason string) *float64 {
	if value == nil {
		r.UnavailableReasons[field] = reason
		return nil
	}
	return r.number(field, *value)
}

func (r *RiskMetricResults) ratio(field string, numerator float64, denominator *float64, missingReason string) *float64 {
	if denominator == nil {
		r.UnavailableReasons[field] = missingReason
		return nil
	}
	if *denominator == 0 {
		r.UnavailableReasons[field] = "zero_denominator"
		return nil
	}
	return r.number(field, numerator / *denominator)
}
