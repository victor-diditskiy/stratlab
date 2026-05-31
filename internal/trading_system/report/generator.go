package report

import (
	"context"
	"encoding/csv"
	"fmt"
	"github.com/pkg/errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// ReportConfig содержит конфигурацию для генерации отчётов
type ReportConfig struct {
	StartCapital float64   // Начальный капитал
	From         time.Time // Начало периода
	To           time.Time // Конец периода
	RiskFreeRate float64   // Годовая безрисковая ставка (например, 0.10 = 10%)
}

const (
	filenameDateFormat = "2006-01-02 15-04-05"
)

// ReportGenerator генерирует торговые отчёты
type ReportGenerator struct {
	config ReportConfig
}

type RawReport [][]string

// NewReportGenerator создаёт новый ReportGenerator
// config deprecated
// TODO: delete config
func NewReportGenerator(config ReportConfig) *ReportGenerator {
	return &ReportGenerator{
		config: config,
	}
}

type GeneratorConfig struct {
	GeneralReportConfig       *GeneralReportConfig
	CapitalReportConfig       *CapitalReportConfig
	DivDispersionReportConfig *DivDispersionReportConfig
	DealListReportConfig      *DealListReportConfig
	GeneralBatchReportConfig  *GeneralBatchReportConfig
	Datetime                  time.Time
}

// Generate создаёт CSV-отчёты для торговых сделок
func (g *ReportGenerator) Generate(ctx context.Context, tsName string, dealList []*deals.Deal, dt time.Time) error {
	// Валидация входных данных
	if tsName == "" {
		return fmt.Errorf("trading system name is required")
	}
	if g.config.StartCapital < 0 {
		return fmt.Errorf("start capital cannot be negative: %f", g.config.StartCapital)
	}

	// Создание директории для отчётов
	reportsDir := filepath.Join("reports", tsName)
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return fmt.Errorf("failed to create reports directory: %w", err)
	}

	// Генерация общего отчёта
	generalFile := filepath.Join(reportsDir, fmt.Sprintf("general_%s.csv", dt.Format("2006-01-02T15-04-05Z")))
	generalReport, err := g.generateGeneralReport(&GeneralReportConfig{DealList: dealList})
	if err != nil {
		return fmt.Errorf("failed to generate general report: %w", err)
	}
	if err := writeFile(generalFile, generalReport); err != nil {
		return fmt.Errorf("failed to write general report: %w", err)
	}

	// Генерация отчёта о капитале
	capitalFile := filepath.Join(reportsDir, fmt.Sprintf("capital_%s.csv", dt.Format("2006-01-02T15-04-05Z")))
	capitalReport, err := g.generateCapitalReport(&CapitalReportConfig{DealList: dealList})
	if err != nil {
		return fmt.Errorf("failed to generate capital report: %w", err)
	}
	if err := writeFile(capitalFile, capitalReport); err != nil {
		return fmt.Errorf("failed to write capital report: %w", err)
	}

	return nil
}

// GenerateV2 создаёт CSV-отчёты для торговых сделок
func (g *ReportGenerator) GenerateV2(ctx context.Context, tsName string, config *GeneratorConfig) error {
	reportsDir := filepath.Join("reports", tsName)

	// Создание директории для отчётов
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return fmt.Errorf("failed to create reports directory: %w", err)
	}

	if config.GeneralReportConfig != nil {
		generalFile := filepath.Join(reportsDir, fmt.Sprintf("%s_general.csv", config.Datetime.Format(filenameDateFormat)))
		generalReport, err := g.generateGeneralReport(config.GeneralReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate general report: %w", err)
		}
		if err := writeFile(generalFile, generalReport); err != nil {
			return fmt.Errorf("failed to write general report: %w", err)
		}
	}

	if config.CapitalReportConfig != nil {
		// Генерация отчёта о капитале
		capitalFile := filepath.Join(reportsDir, fmt.Sprintf("%s_capital.csv", config.Datetime.Format(filenameDateFormat)))
		capitalReport, err := g.generateCapitalReport(config.CapitalReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate capital report: %w", err)
		}
		if err := writeFile(capitalFile, capitalReport); err != nil {
			return fmt.Errorf("failed to write capital report: %w", err)
		}
	}

	if config.DivDispersionReportConfig != nil {
		reportFilename := filepath.Join(reportsDir, fmt.Sprintf("%s_div_dispersion.csv", config.Datetime.Format(filenameDateFormat)))
		rawReport, err := g.GenerateDividendProfitDispersionReport(config.DivDispersionReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate capital report: %w", err)
		}

		err = writeFile(reportFilename, rawReport)
		if err != nil {
			return errors.Wrap(err, "failed to save div dispersion report")
		}
	}

	if config.DealListReportConfig != nil {
		dealListFile := filepath.Join(reportsDir, fmt.Sprintf("%s_deal_list.csv", config.Datetime.Format(filenameDateFormat)))
		dealListReport, err := g.generateDealListReport(config.DealListReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate deal list report: %w", err)
		}
		if err := writeFile(dealListFile, dealListReport); err != nil {
			return fmt.Errorf("failed to write deal list report: %w", err)
		}
	}

	if config.GeneralBatchReportConfig != nil {
		generalBatchFile := filepath.Join(reportsDir, fmt.Sprintf("%s_general_batch.csv", config.Datetime.Format(filenameDateFormat)))
		generalBatchReport, err := g.GenerateBatchReport(config.GeneralBatchReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate general batch report: %w", err)
		}
		if err := writeFile(generalBatchFile, generalBatchReport); err != nil {
			return fmt.Errorf("failed to write general batch report: %w", err)
		}
	}

	return nil
}

func writeFile(filename string, rawReport RawReport) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.Comma = ';'

	for _, record := range rawReport {
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	writer.Flush()
	return writer.Error()
}

// formatFloat форматирует число с знаком
func formatFloat(v float64) string {
	sign := ""
	if v > 0 {
		sign = "+"
	}

	formatterValue := formatNumber(fmt.Sprintf("%s%.3f", sign, v))
	return formatterValue
}

// formatPercent форматирует процент с знаком и %
func formatPercent(v float64) string {
	sign := ""
	if v > 0 {
		sign = "+"
	}

	formatterValue := formatNumber(fmt.Sprintf("%s%.3f%%", sign, v))
	return formatterValue
}

// formatDate форматирует дату как DD.MM.YYYY
func formatDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("02.01.2006")
}

func formatNumber(v string) string {
	parts := strings.Split(v, ".")
	return strings.Join(parts, ",")
}
