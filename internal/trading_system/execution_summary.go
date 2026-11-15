package trading_system

import (
	"context"
	"fmt"
	"io"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

type generalReportReader interface {
	GetGeneralReport(context.Context, string) (*store.GeneralReportData, error)
}

// WriteExecutionSummary выводит основные метрики из сохранённого отчёта или контекста запуска.
func WriteExecutionSummary(ctx context.Context, w io.Writer, result *ExecutionResult, reader generalReportReader) error {
	if result == nil {
		return fmt.Errorf("execution result is required")
	}
	var data *store.GeneralReportData
	var err error
	if result.Execution != nil {
		if reader == nil {
			return fmt.Errorf("general report reader is required")
		}
		data, err = reader.GetGeneralReport(ctx, result.Execution.ID)
	} else if c := result.ReportConfig; c != nil && c.GeneralReportConfig != nil {
		config := *c.GeneralReportConfig
		config.StartCapital, config.From, config.To = c.StartCapital, c.From, c.To
		config.RiskFreeRate, config.TradingDates = c.RiskFreeRate, c.TradingDates
		data, err = report.CalculateGeneralReport(&config)
	} else {
		return fmt.Errorf("report context is required for execution summary")
	}
	if err != nil {
		return fmt.Errorf("read or calculate general report: %w", err)
	}
	if data == nil {
		return fmt.Errorf("general report is missing")
	}
	return writeSummaryMetrics(w, data)
}

func writeSummaryMetrics(w io.Writer, d *store.GeneralReportData) error {
	percent := func(v *float64) string {
		if v == nil {
			return "н/д"
		}
		return fmt.Sprintf("%.2f%%", *v*100)
	}
	number := func(v *float64) string {
		if v == nil {
			return "н/д"
		}
		return fmt.Sprintf("%.2f", *v)
	}
	period := "н/д"
	if d.MaxDrawdownPeriodDays != nil {
		period = fmt.Sprintf("%d дней", *d.MaxDrawdownPeriodDays)
	}
	_, err := fmt.Fprintf(w, "Общая доходность: %s\nГодовая доходность: %s\navg_profit_percent: %s\nmax_drawdown_percent: %s\nmax_drawdown_period: %s\nrecovery_factor: %s\n",
		percent(d.ProfitPercent), percent(d.AnnualReturn), percent(d.AvgProfitPercent), percent(d.MaxDrawdownPercent), period, number(d.RecoveryFactor))
	return err
}
