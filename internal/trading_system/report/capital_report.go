package report

import (
	"fmt"
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/statistic"
)

type CapitalReportConfig struct {
	DealList     []*deals.Deal
	StartCapital float64
	From         time.Time
	To           time.Time
	TradingDates []time.Time // Торговые даты периода
}

// generateCapitalReport создаёт отчёт об изменении капитала
func (g *ReportGenerator) generateCapitalReport(config *CapitalReportConfig) (*store.CapitalReportData, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}

	capitalReport := &store.CapitalReportData{
		CapitalCurve: make([]store.CapitalPoint, 0),
	}

	if !config.To.After(config.From) {
		return nil, fmt.Errorf("report end must be after start")
	}
	points, err := statistic.BuildCanonicalCapitalCurve(config.DealList, config.StartCapital, config.TradingDates, config.From, config.To)
	if err != nil {
		return nil, err
	}
	previous := config.StartCapital
	for _, cp := range points {
		profit := cp.Capital - previous
		point := store.CapitalPoint{Date: cp.Date, Capital: cp.Capital, ProfitRub: profit}
		if previous > 0 {
			fraction := profit / previous
			if math.IsNaN(fraction) || math.IsInf(fraction, 0) {
				point.UnavailableReason = "non_finite_result"
			} else {
				point.ProfitPercent = &fraction
			}
		} else {
			point.UnavailableReason = "invalid_equity"
		}
		capitalReport.CapitalCurve = append(capitalReport.CapitalCurve, point)
		previous = cp.Capital
	}
	return capitalReport, nil
}
