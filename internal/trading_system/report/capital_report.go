package report

import (
	"fmt"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

type CapitalReportConfig struct {
	DealList     []*deals.Deal
	StartCapital float64
}

// generateCapitalReport создаёт отчёт об изменении капитала
func (g *ReportGenerator) generateCapitalReport(config *CapitalReportConfig) (*store.CapitalReportData, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}

	capitalReport := &store.CapitalReportData{
		CapitalCurve: make([]store.CapitalPoint, 0),
	}

	if len(config.DealList) == 0 {
		return capitalReport, nil
	}

	// Построение кривой капитала
	dealPointers := make([]DealPointer, len(config.DealList))
	for i, d := range config.DealList {
		dealPointers[i] = d
	}

	capitalPoints := BuildCapitalCurve(dealPointers, config.StartCapital, nil)

	var prevCapital float64
	firstCapital := config.StartCapital

	for i, cp := range capitalPoints {
		var profitRub, profitPercent float64

		if i == 0 {
			prevCapital = firstCapital
		}

		profitRub = cp.Capital - prevCapital
		if prevCapital != 0 {
			profitPercent = (profitRub / prevCapital) * 100
		}

		point := store.CapitalPoint{
			Date:          cp.Date,
			Capital:       cp.Capital,
			ProfitRub:     profitRub,
			ProfitPercent: profitPercent,
		}

		capitalReport.CapitalCurve = append(capitalReport.CapitalCurve, point)

		prevCapital = cp.Capital
	}

	return capitalReport, nil
}
