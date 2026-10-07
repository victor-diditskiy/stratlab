package store

import "time"

// generalMetricColumns задаёт один порядок колонок для записи и обоих путей чтения.
var generalMetricColumns = []string{
	"total_profit",
	"total_commission",
	"total_commission_percent",
	"total_slippage",
	"total_slippage_percent",
	"profit_percent",
	"total_mfe",
	"total_mae",
	"total_mfe_percent",
	"total_mae_percent",
	"annual_return",
	"monthly_return",
	"deal_count",
	"avg_profit",
	"avg_profit_percent",
	"avg_bars",
	"median_bars",
	"min_bars",
	"max_bars",
	"win_count",
	"win_percent",
	"total_win_profit",
	"avg_win_profit",
	"avg_win_percent",
	"max_consecutive_wins",
	"avg_win_bars",
	"lose_count",
	"lose_percent",
	"total_loss",
	"avg_loss",
	"avg_loss_percent",
	"max_consecutive_losses",
	"avg_loss_bars",
	"max_drawdown",
	"max_drawdown_date",
	"max_drawdown_percent",
	"fixed_max_drawdown",
	"fixed_max_drawdown_percent",
	"fixed_max_drawdown_date",
	"consecutive_loss_drag",
	"max_drawdown_period_days",
	"max_drawdown_period_start",
	"max_drawdown_period_end",
	"profit_factor",
	"recovery_factor",
	"fixed_recovery_factor",
	"payoff_ratio",
	"sharpe_ratio",
	"sortino_ratio",
	"calmar_ratio",
	"win_loss_ratio",
	"max_win_to_avg_win",
	"avg_mfe",
	"avg_mae",
	"std_dev",
	"std_negative_dev",
	"semideviation",
	"upside_semideviation",
	"downside_semideviation",
	"deviation_stability",
	"break_even_count",
	"break_even_percent",
}

func generalMetricValues(data *GeneralReportData) []any {
	return []any{
		data.TotalProfit,
		data.TotalCommission,
		data.TotalCommissionPercent,
		data.TotalSlippage,
		data.TotalSlippagePercent,
		data.ProfitPercent,
		data.TotalMFE,
		data.TotalMAE,
		data.TotalMFEPercent,
		data.TotalMAEPercent,
		data.AnnualReturn,
		data.MonthlyReturn,
		data.DealCount,
		data.AvgProfit,
		data.AvgProfitPercent,
		data.AvgBars,
		data.MedianBars,
		data.MinBars,
		data.MaxBars,
		data.WinCount,
		data.WinPercent,
		data.TotalWinProfit,
		data.AvgWinProfit,
		data.AvgWinPercent,
		data.MaxConsecutiveWins,
		data.AvgWinBars,
		data.LoseCount,
		data.LosePercent,
		data.TotalLoss,
		data.AvgLoss,
		data.AvgLossPercent,
		data.MaxConsecutiveLosses,
		data.AvgLossBars,
		data.MaxDrawdown,
		data.MaxDrawdownDate,
		data.MaxDrawdownPercent,
		data.FixedMaxDrawdown,
		data.FixedMaxDrawdownPercent,
		data.FixedMaxDrawdownDate,
		data.ConsecutiveLossDrag,
		data.MaxDrawdownPeriodDays,
		data.MaxDrawdownPeriodStart,
		data.MaxDrawdownPeriodEnd,
		data.ProfitFactor,
		data.RecoveryFactor,
		data.FixedRecoveryFactor,
		data.PayoffRatio,
		data.SharpeRatio,
		data.SortinoRatio,
		data.CalmarRatio,
		data.WinLossRatio,
		data.MaxWinToAvgWin,
		data.AvgMFE,
		data.AvgMAE,
		data.StdDev,
		data.StdNegativeDev,
		data.Semideviation,
		data.UpsideSemideviation,
		data.DownsideSemideviation,
		data.DeviationStability,
		data.BreakEvenCount,
		data.BreakEvenPercent,
	}
}

func generalMetricTargets(data *GeneralReportData) []any {
	return []any{
		&data.TotalProfit,
		&data.TotalCommission,
		&data.TotalCommissionPercent,
		&data.TotalSlippage,
		&data.TotalSlippagePercent,
		&data.ProfitPercent,
		&data.TotalMFE,
		&data.TotalMAE,
		&data.TotalMFEPercent,
		&data.TotalMAEPercent,
		&data.AnnualReturn,
		&data.MonthlyReturn,
		&data.DealCount,
		&data.AvgProfit,
		&data.AvgProfitPercent,
		&data.AvgBars,
		&data.MedianBars,
		&data.MinBars,
		&data.MaxBars,
		&data.WinCount,
		&data.WinPercent,
		&data.TotalWinProfit,
		&data.AvgWinProfit,
		&data.AvgWinPercent,
		&data.MaxConsecutiveWins,
		&data.AvgWinBars,
		&data.LoseCount,
		&data.LosePercent,
		&data.TotalLoss,
		&data.AvgLoss,
		&data.AvgLossPercent,
		&data.MaxConsecutiveLosses,
		&data.AvgLossBars,
		&data.MaxDrawdown,
		&data.MaxDrawdownDate,
		&data.MaxDrawdownPercent,
		&data.FixedMaxDrawdown,
		&data.FixedMaxDrawdownPercent,
		&data.FixedMaxDrawdownDate,
		&data.ConsecutiveLossDrag,
		&data.MaxDrawdownPeriodDays,
		&data.MaxDrawdownPeriodStart,
		&data.MaxDrawdownPeriodEnd,
		&data.ProfitFactor,
		&data.RecoveryFactor,
		&data.FixedRecoveryFactor,
		&data.PayoffRatio,
		&data.SharpeRatio,
		&data.SortinoRatio,
		&data.CalmarRatio,
		&data.WinLossRatio,
		&data.MaxWinToAvgWin,
		&data.AvgMFE,
		&data.AvgMAE,
		&data.StdDev,
		&data.StdNegativeDev,
		&data.Semideviation,
		&data.UpsideSemideviation,
		&data.DownsideSemideviation,
		&data.DeviationStability,
		&data.BreakEvenCount,
		&data.BreakEvenPercent,
	}
}

// normalizeGeneralReportDates исключает зависимость JSON от timezone соединения с БД.
func normalizeGeneralReportDates(data *GeneralReportData) {
	for _, date := range []**time.Time{&data.MaxDrawdownDate, &data.FixedMaxDrawdownDate, &data.MaxDrawdownPeriodStart, &data.MaxDrawdownPeriodEnd} {
		if *date != nil {
			utc := (*date).UTC()
			*date = &utc
		}
	}
}

// generalReportReasons дополняет nullable проекцию причинами, не меняя raw evidence.
func generalReportReasons(data *GeneralReportData, provenance MetricsProvenance) {
	data.UnavailableReasons = nil
	for i, value := range generalMetricValues(data) {
		missing := false
		switch value := value.(type) {
		case *float64:
			missing = value == nil
		case *int:
			missing = value == nil
		case *time.Time:
			missing = value == nil
		}
		if !missing {
			continue
		}
		field := generalMetricColumns[i]
		reason := provenance["general."+field].Reason
		if reason == "" {
			reason = MetricReasonMissingProvenance
		}
		if data.UnavailableReasons == nil {
			data.UnavailableReasons = make(map[string]string)
		}
		data.UnavailableReasons[field] = string(reason)
	}
}
