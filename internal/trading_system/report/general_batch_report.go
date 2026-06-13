package report

import (
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

type GeneralBatchReportConfig struct {
	Batches []GeneralBatchReportItem
}

type GeneralBatchReportItem struct {
	Code     string
	DealList []*deals.Deal
}

// GenerateBatchReport создаёт пакетный общий отчёт для нескольких комбинаций параметров
func (g *ReportGenerator) GenerateBatchReport(config *GeneralBatchReportConfig) (RawReport, error) {
	return g.generateGeneralBatchReport(config)
}

// generateGeneralBatchReport создаёт общий статистический отчёт для нескольких комбинаций
func (g *ReportGenerator) generateGeneralBatchReport(config *GeneralBatchReportConfig) (RawReport, error) {
	if config == nil {
		return nil, nil
	}

	if len(config.Batches) == 0 {
		return nil, nil
	}

	rawReport := RawReport{}

	header := []string{""}
	var generalReports []RawReport
	for _, batch := range config.Batches {
		generalData, err := g.generateGeneralReport(&GeneralReportConfig{DealList: batch.DealList})
		if err != nil {
			return nil, err
		}

		header = append(header, batch.Code)
		generalReports = append(generalReports, generalReportToRaw(generalData))
	}

	rawReport = append(rawReport, header)
	if len(generalReports) == 0 {
		return nil, nil
	}

	for i := 1; i < len(generalReports[0]); i++ {
		// Пропускаем строки с разделителем ";"
		if len(generalReports[0][i]) < 2 {
			continue
		}

		// Т.к хоть 1 отчет должен быть
		// Берем первую ячейку из i-й строки, где находится название показателя, "П/У", "MFE" и т.д.
		row := []string{generalReports[0][i][0]}

		for _, report := range generalReports {
			// Обходим отчеты и из каждого берем вторую ячейку i-й строки, где находится значение показателя
			if len(report[i]) >= 2 {
				row = append(row, report[i][1])
			} else {
				row = append(row, "")
			}
		}

		rawReport = append(rawReport, row)
	}

	return rawReport, nil
}
