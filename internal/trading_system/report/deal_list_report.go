package report

import (
	"fmt"
	"sort"
	"strings"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// sortedDeals сортирует копию списка по дате входа (ASC).
func sortedDeals(list []*deals.Deal) []*deals.Deal {
	deals := append([]*deals.Deal(nil), list...)
	sort.SliceStable(deals, func(i, j int) bool {
		return deals[i].InDate.Before(deals[j].InDate)
	})
	return deals
}

type DealListReportConfig struct {
	DealList []*deals.Deal
}

// formatDailyPercentSlice форматирует массив значений в проценты от цены входа
// Пример: []float64{4.5, 6.7, -3.0} при inPrice=100 -> "4,5%, 6,7%, -3,0%"
func formatDailyPercentSlice(values []float64, inPrice float64) string {
	if inPrice <= 0 {
		return "N/A"
	}
	if len(values) == 0 {
		return ""
	}

	parts := make([]string, len(values))
	for i, v := range values {
		percent := v / inPrice
		parts[i] = formatPercent(percent)
	}

	return ": " + strings.Join(parts, ", ")
}

// generateDealListReport создаёт отчёт со списком всех сделок
func (g *ReportGenerator) generateDealListReport(config *DealListReportConfig) (RawReport, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}

	for i, deal := range config.DealList {
		if deal == nil {
			return nil, fmt.Errorf("nil deal at %d", i)
		}
	}

	// Сортировка копии сохраняет ordinal и порядок исходного результата.
	sortedDeals := sortedDeals(config.DealList)

	// Заголовок
	records := RawReport{
		{"#", "Ticker", "Type", "InDate", "OutDate", "InPrice", "OutPrice", "Size", "Commission", "Profit", "ProfitRel", "Slippage", "SlippageRel", "MFE", "MFERel", "MFEDate", "MAE", "MAERel", "MAEDate", "DailyMFE", "DailyMAE"},
	}

	// Данные сделок
	for i, d := range sortedDeals {
		dealType := "Long"
		if d.Type == deals.ShortType {
			dealType = "Short"
		}

		record := []string{
			fmt.Sprintf("%d", i+1),
			d.Ticker,
			dealType,
			formatDate(d.InDate),
			formatDate(d.OutDate),
			formatFloat(d.InPrice),
			formatFloat(d.OutPrice),
			fmt.Sprintf("%d", d.Size),
			formatFloat(d.Commission),
			formatFloat(d.Profit),
			formatPercent(d.ProfitRel),
			formatFloat(d.Slippage),
			formatPercent(d.SlippageRel),
			formatFloat(d.MFE),
			formatPercent(d.MFERel),
			formatDate(d.MFEDate),
			formatFloat(d.MAE),
			formatPercent(d.MAERel),
			formatDate(d.MAEDate),
			formatDailyPercentSlice(d.DailyMFE, d.InPrice),
			formatDailyPercentSlice(d.DailyMAE, d.InPrice),
		}
		records = append(records, record)
	}

	return records, nil
}
