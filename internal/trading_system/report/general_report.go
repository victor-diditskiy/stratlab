package report

import (
	"fmt"
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/statistic"
)

type GeneralReportConfig struct {
	DealList     []*deals.Deal
	StartCapital float64
	From         time.Time
	To           time.Time
	RiskFreeRate *float64
	TradingDates []time.Time
	// AllowMissingRiskFreeRate предназначен только для offline legacy recovery.
	AllowMissingRiskFreeRate bool
	// AllowMissingCalendar оставляет независимые deal metrics доступными при legacy recovery.
	AllowMissingCalendar bool
}

// generateGeneralReport собирает nullable результаты из общих канонических калькуляторов.
func (g *ReportGenerator) generateGeneralReport(config *GeneralReportConfig) (*store.GeneralReportData, error) {
	if config == nil {
		return nil, fmt.Errorf("general report config is required")
	}
	if config.RiskFreeRate == nil && !config.AllowMissingRiskFreeRate {
		return nil, fmt.Errorf("explicit risk-free rate is required")
	}
	if config.TradingDates == nil && !config.AllowMissingCalendar {
		return nil, fmt.Errorf("explicit trading calendar is required")
	}
	if !config.To.After(config.From) {
		return nil, fmt.Errorf("report end must be after start")
	}
	metrics, err := statistic.CalculateDealMetrics(config.DealList, config.StartCapital, config.TradingDates)
	if err != nil {
		return nil, err
	}
	var points []statistic.CapitalPoint
	if config.TradingDates != nil {
		points, err = statistic.BuildCanonicalCapitalCurve(config.DealList, config.StartCapital, config.TradingDates, config.From, config.To)
		if err != nil {
			return nil, err
		}
	}
	var risk statistic.RiskMetricResults
	if config.TradingDates == nil {
		risk.UnavailableReasons = map[string]string{
			"sharpe_ratio": "missing_calendar", "sortino_ratio": "missing_calendar", "std_dev": "missing_calendar",
			"std_negative_dev": "missing_calendar", "semideviation": "missing_calendar",
			"upside_semideviation": "missing_calendar", "downside_semideviation": "missing_calendar",
			"deviation_stability": "missing_calendar",
		}
	} else if config.RiskFreeRate == nil {
		risk.UnavailableReasons = map[string]string{
			"sharpe_ratio": "missing_input", "sortino_ratio": "missing_input", "std_dev": "missing_input",
			"std_negative_dev": "missing_input", "semideviation": "missing_input",
			"upside_semideviation": "missing_input", "downside_semideviation": "missing_input",
			"deviation_stability": "missing_input",
		}
	} else {
		risk, err = statistic.RiskMetricsFromCapital(points, config.StartCapital, *config.RiskFreeRate)
		if err != nil {
			return nil, err
		}
	}
	var drawdown statistic.DrawdownResults
	if config.TradingDates == nil {
		for _, field := range []string{"max_drawdown", "max_drawdown_percent", "max_drawdown_date", "max_drawdown_period_days", "max_drawdown_period_start", "max_drawdown_period_end", "recovery_factor", "calmar_ratio"} {
			metrics.UnavailableReasons[field] = "missing_calendar"
		}
	} else {
		drawdown, err = statistic.CalculateDrawdowns(points, config.StartCapital, config.From)
		if err != nil {
			return nil, err
		}
	}
	reasons := metrics.UnavailableReasons
	for field, reason := range risk.UnavailableReasons {
		reasons[field] = reason
	}
	ratio := func(field string, numerator, denominator float64) *float64 {
		if denominator == 0 {
			reasons[field] = "zero_denominator"
			return nil
		}
		value := numerator / denominator
		if math.IsNaN(value) || math.IsInf(value, 0) {
			reasons[field] = "non_finite_result"
			return nil
		}
		return &value
	}
	annual := statistic.CompoundedReturn(metrics.ProfitFraction, config.From, config.To, 365)
	monthly := statistic.CompoundedReturn(metrics.ProfitFraction, config.From, config.To, 30)
	for field, value := range map[string]*float64{"annual_return": annual, "monthly_return": monthly} {
		if value == nil {
			reasons[field] = "mathematically_undefined"
		}
	}
	calmar := statistic.CalmarRatio(annual, &drawdown.MaxDrawdownFraction)
	if calmar == nil {
		if reasons["calmar_ratio"] == "" {
			reasons["calmar_ratio"] = "zero_denominator"
		}
		if annual == nil && reasons["calmar_ratio"] == "zero_denominator" {
			reasons["calmar_ratio"] = reasons["annual_return"]
		}
	}
	recovery := ratio("recovery_factor", metrics.TotalProfit, drawdown.MaxDrawdown)
	if config.TradingDates == nil {
		recovery = nil
		reasons["recovery_factor"] = "missing_calendar"
	}
	for field, value := range map[string]*time.Time{
		"max_drawdown_date":         drawdown.MaxDrawdownDate,
		"max_drawdown_period_start": drawdown.PeriodStart,
		"max_drawdown_period_end":   drawdown.PeriodEnd,
		"fixed_max_drawdown_date":   metrics.FixedMaxDrawdownDate,
	} {
		if value == nil && reasons[field] == "" {
			reasons[field] = "no_drawdown"
		}
	}
	maxDrawdown, maxDrawdownFraction := &drawdown.MaxDrawdown, &drawdown.MaxDrawdownFraction
	maxDrawdownPeriodDays := &drawdown.PeriodDays
	if config.TradingDates == nil {
		maxDrawdown, maxDrawdownFraction, maxDrawdownPeriodDays = nil, nil, nil
	}
	return &store.GeneralReportData{
		TotalProfit:             &metrics.TotalProfit,
		TotalCommission:         &metrics.TotalCommission,
		TotalCommissionPercent:  &metrics.CommissionFraction,
		TotalSlippage:           &metrics.TotalSlippage,
		TotalSlippagePercent:    &metrics.SlippageFraction,
		ProfitPercent:           &metrics.ProfitFraction,
		TotalMFE:                &metrics.TotalMFE,
		TotalMAE:                &metrics.TotalMAE,
		TotalMFEPercent:         &metrics.MFEFraction,
		TotalMAEPercent:         &metrics.MAEFraction,
		AnnualReturn:            annual,
		MonthlyReturn:           monthly,
		DealCount:               &metrics.DealCount,
		AvgProfit:               metrics.AvgProfit,
		AvgProfitPercent:        metrics.AvgProfitFraction,
		AvgBars:                 metrics.AvgBars,
		MedianBars:              metrics.MedianBars,
		MinBars:                 metrics.MinBars,
		MaxBars:                 metrics.MaxBars,
		AvgWinBars:              metrics.AvgWinBars,
		AvgLossBars:             metrics.AvgLossBars,
		WinCount:                &metrics.WinCount,
		WinPercent:              metrics.WinFraction,
		TotalWinProfit:          &metrics.TotalWinProfit,
		AvgWinProfit:            metrics.AvgWinProfit,
		AvgWinPercent:           metrics.AvgWinFraction,
		MaxConsecutiveWins:      metrics.MaxConsecutiveWins,
		LoseCount:               &metrics.LoseCount,
		LosePercent:             metrics.LoseFraction,
		TotalLoss:               &metrics.TotalLoss,
		AvgLoss:                 metrics.AvgLoss,
		AvgLossPercent:          metrics.AvgLossFraction,
		MaxConsecutiveLosses:    metrics.MaxConsecutiveLosses,
		BreakEvenCount:          &metrics.BreakEvenCount,
		BreakEvenPercent:        metrics.BreakEvenFraction,
		MaxDrawdown:             maxDrawdown,
		MaxDrawdownPercent:      maxDrawdownFraction,
		MaxDrawdownDate:         drawdown.MaxDrawdownDate,
		MaxDrawdownPeriodDays:   maxDrawdownPeriodDays,
		MaxDrawdownPeriodStart:  drawdown.PeriodStart,
		MaxDrawdownPeriodEnd:    drawdown.PeriodEnd,
		FixedMaxDrawdown:        &metrics.FixedMaxDrawdown,
		FixedMaxDrawdownPercent: &metrics.FixedMaxDrawdownFraction,
		FixedMaxDrawdownDate:    metrics.FixedMaxDrawdownDate,
		ConsecutiveLossDrag:     metrics.ConsecutiveLossDrag,
		ProfitFactor:            metrics.ProfitFactor,
		PayoffRatio:             metrics.PayoffRatio,
		WinLossRatio:            metrics.WinLossRatio,
		MaxWinToAvgWin:          metrics.MaxWinToAvgWin,
		RecoveryFactor:          recovery,
		FixedRecoveryFactor:     ratio("fixed_recovery_factor", metrics.TotalProfit, metrics.FixedMaxDrawdown),
		AvgMFE:                  metrics.AvgMFE,
		AvgMAE:                  metrics.AvgMAE,
		SharpeRatio:             risk.SharpeRatio,
		SortinoRatio:            risk.SortinoRatio,
		CalmarRatio:             calmar,
		StdDev:                  risk.StdDev,
		StdNegativeDev:          risk.StdNegativeDev,
		Semideviation:           risk.Semideviation,
		UpsideSemideviation:     risk.UpsideSemideviation,
		DownsideSemideviation:   risk.DownsideSemideviation,
		DeviationStability:      risk.DeviationStability,
		UnavailableReasons:      reasons,
	}, nil
}

// CalculateGeneralReport рассчитывает общий отчёт без записи в БД и CSV.
func CalculateGeneralReport(config *GeneralReportConfig) (*store.GeneralReportData, error) {
	return (&ReportGenerator{}).generateGeneralReport(config)
}
