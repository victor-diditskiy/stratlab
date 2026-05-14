package report

import (
	"fmt"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

type CapitalReportConfig struct {
	DealList []*deals.Deal
}

// generateCapitalReport создаёт отчёт об изменении капитала
func (g *ReportGenerator) generateCapitalReport(config *CapitalReportConfig) (RawReport, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}

	// Заголовок
	records := RawReport{
		{"Дата", "Капитал", "П/У руб", "П/У %"},
	}

	if len(config.DealList) == 0 {
		return records, nil
	}

	// Построение кривой капитала
	dealPointers := make([]DealPointer, len(config.DealList))
	for i, d := range config.DealList {
		dealPointers[i] = d
	}

	capitalPoints := BuildCapitalCurve(dealPointers, g.config.StartCapital, nil)

	var prevCapital float64
	firstCapital := g.config.StartCapital

	for i, cp := range capitalPoints {
		var profitRub, profitPercent float64

		if i == 0 {
			prevCapital = firstCapital
		}

		profitRub = cp.Capital - prevCapital
		if prevCapital != 0 {
			profitPercent = (profitRub / prevCapital) * 100
		}

		record := []string{
			formatDate(cp.Date),
			formatFloat(cp.Capital),
			formatFloat(profitRub),
			formatPercent(profitPercent),
		}

		records = append(records, record)

		prevCapital = cp.Capital
	}

	return records, nil
}
