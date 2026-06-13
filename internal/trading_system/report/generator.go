package report

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

const (
	filenameDateFormat = "2006-01-02 15-04-05"
)

// ReportGenerator генерирует торговые отчёты
type ReportGenerator struct {
	reportStore store.ReportStoreInterface
}

type RawReport [][]string

// NewReportGenerator создаёт новый ReportGenerator
func NewReportGenerator(reportStore store.ReportStoreInterface) *ReportGenerator {
	return &ReportGenerator{reportStore: reportStore}
}

type GeneratorConfig struct {
	GeneralReportConfig       *GeneralReportConfig
	CapitalReportConfig       *CapitalReportConfig
	DivDispersionReportConfig *DivDispersionReportConfig
	DealListReportConfig      *DealListReportConfig
	GeneralBatchReportConfig  *GeneralBatchReportConfig
	Datetime                  time.Time
	StartCapital              float64
	From                      time.Time
	To                        time.Time
	RiskFreeRate              float64
}

// GenerateV2 создаёт CSV-отчёты для торговых сделок
func (g *ReportGenerator) GenerateV2(ctx context.Context, tsName string, config *GeneratorConfig) error {
	reportsDir := filepath.Join("reports", tsName)

	// Создание директории для отчётов
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return fmt.Errorf("failed to create reports directory: %w", err)
	}

	if config.GeneralReportConfig != nil {
		// Заполняем общие поля из GeneratorConfig
		config.GeneralReportConfig.StartCapital = config.StartCapital
		config.GeneralReportConfig.From = config.From
		config.GeneralReportConfig.To = config.To
		config.GeneralReportConfig.RiskFreeRate = config.RiskFreeRate

		generalFile := filepath.Join(reportsDir, fmt.Sprintf("%s_general.csv", config.Datetime.Format(filenameDateFormat)))
		generalReport, err := g.generateGeneralReport(config.GeneralReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate general report: %w", err)
		}
		if err := writeFile(generalFile, generalReportToRaw(generalReport)); err != nil {
			return fmt.Errorf("failed to write general report: %w", err)
		}
	}

	if config.CapitalReportConfig != nil {
		// Заполняем общие поля из GeneratorConfig
		config.CapitalReportConfig.StartCapital = config.StartCapital

		// Генерация отчёта о капитале
		capitalFile := filepath.Join(reportsDir, fmt.Sprintf("%s_capital.csv", config.Datetime.Format(filenameDateFormat)))
		capitalReport, err := g.generateCapitalReport(config.CapitalReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate capital report: %w", err)
		}
		if err := writeFile(capitalFile, capitalReportToRaw(capitalReport)); err != nil {
			return fmt.Errorf("failed to write capital report: %w", err)
		}
	}

	if config.DivDispersionReportConfig != nil {
		reportFilename := filepath.Join(reportsDir, fmt.Sprintf("%s_div_dispersion.csv", config.Datetime.Format(filenameDateFormat)))
		data, err := g.GenerateDividendProfitDispersionReport(config.DivDispersionReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate dividend dispersion report: %w", err)
		}

		err = writeFile(reportFilename, divDispersionReportToRaw(data))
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

// GenerateAndSave генерирует CSV-отчёты и сохраняет их в БД
func (g *ReportGenerator) GenerateAndSave(ctx context.Context, tsName string, config *GeneratorConfig, executionID string) error {
	// Генерируем CSV-отчёты
	if err := g.GenerateV2(ctx, tsName, config); err != nil {
		return fmt.Errorf("failed to generate CSV reports: %w", err)
	}

	// Сохраняем отчёты в БД
	if config.GeneralReportConfig != nil {
		// Заполняем общие поля из GeneratorConfig
		config.GeneralReportConfig.StartCapital = config.StartCapital
		config.GeneralReportConfig.From = config.From
		config.GeneralReportConfig.To = config.To
		config.GeneralReportConfig.RiskFreeRate = config.RiskFreeRate

		data, err := g.generateGeneralReport(config.GeneralReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate general report for DB: %w", err)
		}

		// Сохраняем в БД напрямую (без парсинга из CSV)
		if err := g.reportStore.SaveGeneralReport(ctx, executionID, data); err != nil {
			return fmt.Errorf("failed to save general report: %w", err)
		}
	}

	if config.CapitalReportConfig != nil {
		// Заполняем общие поля из GeneratorConfig
		config.CapitalReportConfig.StartCapital = config.StartCapital

		data, err := g.generateCapitalReport(config.CapitalReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate capital report for DB: %w", err)
		}

		if err := g.reportStore.SaveCapitalReport(ctx, executionID, data); err != nil {
			return fmt.Errorf("failed to save capital report: %w", err)
		}
	}

	if config.DealListReportConfig != nil {
		rawReport, err := g.generateDealListReport(config.DealListReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate deal list report for DB: %w", err)
		}

		data := convertDealListReportToTyped(rawReport)
		if err := g.reportStore.SaveDealListReport(ctx, executionID, data); err != nil {
			return fmt.Errorf("failed to save deal list report: %w", err)
		}
	}

	if config.DivDispersionReportConfig != nil {
		data, err := g.GenerateDividendProfitDispersionReport(config.DivDispersionReportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate div dispersion report for DB: %w", err)
		}

		if err := g.reportStore.SaveDivDispersionReport(ctx, executionID, data); err != nil {
			return fmt.Errorf("failed to save div dispersion report: %w", err)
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

// divDispersionReportToRaw конвертирует DivDispersionReportData в RawReport (CSV формат)
func divDispersionReportToRaw(data *store.DivDispersionReportData) RawReport {
	records := RawReport{
		{"Див. дох, %", "Кол-во дивов, %", "Дох %", "MFE %"},
	}

	for _, item := range data.Items {
		record := []string{
			item.DivProfitPercent,
			item.DivCountPercent,
			item.DealProfitPercent,
			item.MFEPercent,
		}
		records = append(records, record)
	}

	return records
}

// capitalReportToRaw конвертирует CapitalReportData в RawReport (CSV формат)
func capitalReportToRaw(data *store.CapitalReportData) RawReport {
	records := RawReport{
		{"Дата", "Капитал", "П/У руб", "П/У %"},
	}

	for _, cp := range data.CapitalCurve {
		record := []string{
			formatDate(cp.Date),
			formatFloat(cp.Capital),
			formatFloat(cp.ProfitRub),
			formatPercent(cp.ProfitPercent),
		}
		records = append(records, record)
	}

	return records
}

// generalReportToRaw конвертирует GeneralReportData в RawReport (CSV формат)
func generalReportToRaw(data *store.GeneralReportData) RawReport {
	return RawReport{
		{";Все"},
		{"Чистый П/У", formatFloat(data.TotalProfit)},
		{"Комиссия", formatFloat(data.TotalCommission)},
		{"Комиссия %", formatPercent(data.TotalCommissionPercent)},
		{"Проскальзывание", formatFloat(data.TotalSlippage)},
		{"Проскальзывание %", formatPercent(data.TotalSlippagePercent)},
		{"Чистый П/У %", formatPercent(data.ProfitPercent)},
		{"Общий MFE", formatFloat(data.TotalMFE)},
		{"Общий MAE", formatFloat(data.TotalMAE)},
		{"Общий MFE %", formatPercent(data.TotalMFEPercent)},
		{"Общий MAE %", formatPercent(data.TotalMAEPercent)},
		{"Доходность в год", formatPercent(data.AnnualReturn)},
		{"Доходность в месяц", formatPercent(data.MonthlyReturn)},
		{";"},
		{"Количество сделок", fmt.Sprintf("%d", data.DealCount)},
		{"Средний П/У", formatFloat(data.AvgProfit)},
		{"Средний П/У %", formatPercent(data.AvgProfitPercent)},
		{";"},
		{"Выиграно сделок", fmt.Sprintf("%d", data.WinCount)},
		{"Выиграно %", formatPercent(data.WinPercent)},
		{"Общая прибыль", formatFloat(data.TotalWinProfit)},
		{"Средняя прибыль", formatFloat(data.AvgWinProfit)},
		{"Средняя прибыль %", formatPercent(data.AvgWinPercent)},
		{"Максимум подряд", fmt.Sprintf("%d", data.MaxConsecutiveWins)},
		{";"},
		{"Убыточных сделок", fmt.Sprintf("%d", data.LoseCount)},
		{"Убыточно %", formatPercent(data.LosePercent)},
		{"Общий убыток", formatFloat(data.TotalLoss)},
		{"Средний убыток", formatFloat(data.AvgLoss)},
		{"Средний убыток %", formatPercent(data.AvgLossPercent)},
		{"Максимум подряд", fmt.Sprintf("%d", data.MaxConsecutiveLosses)},
		{";"},
		{"Макс. просадка", formatFloat(data.MaxDrawdown)},
		{"День макс. просадки", formatDate(data.MaxDrawdownDate)},
		{"Макс. просадка %", formatPercent(data.MaxDrawdownPercent)},
		{"Фикс. макс. просадка", formatFloat(data.FixedMaxDrawdown)},
		{"День фикс. макс. просадки", formatDate(data.FixedMaxDrawdownDate)},
		{";"},
		{"Профит фактор", formatFloat(data.ProfitFactor)},
		{"Фактор восстановления", formatFloat(data.RecoveryFactor)},
		{"Фикс. Фактор восст.", formatFloat(data.FixedRecoveryFactor)},
		{"Коэф. выигрыша", formatFloat(data.WinRate)},
		{"Коэф. Шарпа", formatFloat(data.SharpeRatio)},
		{"Коэф. Сортино", formatFloat(data.SortinoRatio)},
	}
}

// convertDealListReportToTyped конвертирует RawReport в DealListReportData
func convertDealListReportToTyped(rawReport RawReport) *store.DealListReportData {
	data := &store.DealListReportData{
		Deals: make([]store.DealReportItem, 0),
	}

	// Пропускаем заголовок
	for i := 1; i < len(rawReport); i++ {
		row := rawReport[i]
		if len(row) < 20 {
			continue
		}

		item := store.DealReportItem{
			Num:         parseInt(row[0]),
			Ticker:      row[1],
			Type:        row[2],
			InDate:      parseDate(row[3]),
			OutDate:     parseDate(row[4]),
			InPrice:     parseFloat(strings.ReplaceAll(strings.ReplaceAll(row[5], " ", ""), ",", ".")),
			OutPrice:    parseFloat(strings.ReplaceAll(strings.ReplaceAll(row[6], " ", ""), ",", ".")),
			Size:        parseInt64(row[7]),
			Commission:  parseFloat(strings.ReplaceAll(strings.ReplaceAll(row[8], " ", ""), ",", ".")),
			Profit:      parseFloat(strings.ReplaceAll(strings.ReplaceAll(row[9], " ", ""), ",", ".")),
			ProfitRel:   parsePercent(row[10]),
			Slippage:    parseFloat(strings.ReplaceAll(strings.ReplaceAll(row[11], " ", ""), ",", ".")),
			SlippageRel: parsePercent(row[12]),
			MFE:         parseFloat(strings.ReplaceAll(strings.ReplaceAll(row[13], " ", ""), ",", ".")),
			MFERel:      parsePercent(row[14]),
			MFEDate:     parseDate(row[15]),
			MAE:         parseFloat(strings.ReplaceAll(strings.ReplaceAll(row[16], " ", ""), ",", ".")),
			MAERel:      parsePercent(row[17]),
			MAEDate:     parseDate(row[18]),
			DailyMFE:    parseDailyValues(row[19]),
			DailyMAE:    parseDailyValues(row[20]),
		}

		data.Deals = append(data.Deals, item)
	}

	return data
}

// parseFloatSafe safely parses a float from string
func parseFloat(s string) float64 {
	if s == "" {
		return 0
	}
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

// parseInt safely parses an int from string
func parseInt(s string) int {
	if s == "" {
		return 0
	}
	var i int
	fmt.Sscanf(s, "%d", &i)
	return i
}

// parseInt64 safely parses an int64 from string
func parseInt64(s string) int64 {
	if s == "" {
		return 0
	}
	var i int64
	fmt.Sscanf(s, "%d", &i)
	return i
}

// parseDate parses date from DD.MM.YYYY format
func parseDate(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.Parse("02.01.2006", s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// parsePercent parses percentage string (e.g., "+10.5%" or "-5.2%")
func parsePercent(s string) float64 {
	s = strings.ReplaceAll(s, "%", "")
	s = strings.ReplaceAll(s, " ", "")
	return parseFloat(s)
}

// parseDailyValues parses daily values from string format ": val1%, val2%, ..."
func parseDailyValues(s string) []float64 {
	// Убираем префикс ": "
	s = strings.TrimPrefix(s, ": ")
	if s == "" {
		return nil
	}

	// Разделяем по ", "
	parts := strings.Split(s, ", ")
	result := make([]float64, 0, len(parts))

	for _, p := range parts {
		p = strings.TrimSuffix(p, "%")
		p = strings.ReplaceAll(p, ",", ".")
		result = append(result, parseFloat(p))
	}

	return result
}
