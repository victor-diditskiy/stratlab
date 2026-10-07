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
	// DealListReportConfig deprecated. Сделки будут запрашиваться через API. Этот отчет не нужен
	DealListReportConfig     *DealListReportConfig
	GeneralBatchReportConfig *GeneralBatchReportConfig
	Datetime                 time.Time
	StartCapital             float64
	From                     time.Time
	To                       time.Time
	RiskFreeRate             *float64
	TradingDates             []time.Time // Торговые даты периода
}

// GenerateV2 создаёт CSV-отчёты для торговых сделок
func (g *ReportGenerator) GenerateV2(ctx context.Context, tsName string, config *GeneratorConfig) error {
	if config == nil {
		return fmt.Errorf("report generator config is required")
	}
	reportsDir := filepath.Join("reports", tsName)

	// Создание директории для отчётов
	if err := os.MkdirAll(reportsDir, 0755); err != nil {
		return fmt.Errorf("failed to create reports directory: %w", err)
	}

	if config.GeneralReportConfig != nil {
		reportConfig := *config.GeneralReportConfig
		// Заполняем общие поля из GeneratorConfig
		reportConfig.StartCapital = config.StartCapital
		reportConfig.From = config.From
		reportConfig.To = config.To
		reportConfig.RiskFreeRate = config.RiskFreeRate
		reportConfig.TradingDates = config.TradingDates

		generalFile := filepath.Join(reportsDir, fmt.Sprintf("%s_general.csv", config.Datetime.Format(filenameDateFormat)))
		generalReport, err := g.generateGeneralReport(&reportConfig)
		if err != nil {
			return fmt.Errorf("failed to generate general report: %w", err)
		}
		if err := writeFile(generalFile, generalReportToRaw(generalReport)); err != nil {
			return fmt.Errorf("failed to write general report: %w", err)
		}
	}

	if config.CapitalReportConfig != nil {
		reportConfig := *config.CapitalReportConfig
		// Заполняем общие поля из GeneratorConfig
		reportConfig.StartCapital = config.StartCapital
		reportConfig.From = config.From
		reportConfig.To = config.To
		reportConfig.TradingDates = config.TradingDates

		// Генерация отчёта о капитале
		capitalFile := filepath.Join(reportsDir, fmt.Sprintf("%s_capital.csv", config.Datetime.Format(filenameDateFormat)))
		capitalReport, err := g.generateCapitalReport(&reportConfig)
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

	formatterValue := formatNumber(fmt.Sprintf("%s%.3f%%", sign, v*100))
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
			formatNullablePercent(cp.ProfitPercent),
		}
		records = append(records, record)
	}

	return records
}

// generalReportToRaw конвертирует GeneralReportData в RawReport (CSV формат)
func generalReportToRaw(data *store.GeneralReportData) RawReport {
	return RawReport{
		{";Все"},
		{"Чистый П/У", formatNullableFloat(data.TotalProfit)},
		{"Комиссия", formatNullableFloat(data.TotalCommission)},
		{"Комиссия %", formatNullablePercent(data.TotalCommissionPercent)},
		{"Проскальзывание", formatNullableFloat(data.TotalSlippage)},
		{"Проскальзывание %", formatNullablePercent(data.TotalSlippagePercent)},
		{"Чистый П/У %", formatNullablePercent(data.ProfitPercent)},
		{"Общий MFE", formatNullableFloat(data.TotalMFE)},
		{"Общий MAE", formatNullableFloat(data.TotalMAE)},
		{"Общий MFE %", formatNullablePercent(data.TotalMFEPercent)},
		{"Общий MAE %", formatNullablePercent(data.TotalMAEPercent)},
		{"Доходность в год", formatNullablePercent(data.AnnualReturn)},
		{"Доходность в месяц", formatNullablePercent(data.MonthlyReturn)},
		{";"},
		{"Количество сделок", formatNullableInt(data.DealCount)},
		{"Средний П/У", formatNullableFloat(data.AvgProfit)},
		{"Средний П/У %", formatNullablePercent(data.AvgProfitPercent)},
		{";"},
		{"Выиграно сделок", formatNullableInt(data.WinCount)},
		{"Выиграно %", formatNullablePercent(data.WinPercent)},
		{"Общая прибыль", formatNullableFloat(data.TotalWinProfit)},
		{"Средняя прибыль", formatNullableFloat(data.AvgWinProfit)},
		{"Средняя прибыль %", formatNullablePercent(data.AvgWinPercent)},
		{"Максимум подряд", formatNullableInt(data.MaxConsecutiveWins)},
		{";"},
		{"Убыточных сделок", formatNullableInt(data.LoseCount)},
		{"Убыточно %", formatNullablePercent(data.LosePercent)},
		{"Общий убыток", formatNullableFloat(data.TotalLoss)},
		{"Средний убыток", formatNullableFloat(data.AvgLoss)},
		{"Средний убыток %", formatNullablePercent(data.AvgLossPercent)},
		{"Максимум подряд", formatNullableInt(data.MaxConsecutiveLosses)},
		{";"},
		{"Макс. просадка (peak-to-trough)", formatNullableFloat(data.MaxDrawdown)},
		{"День макс. просадки", formatNullableDate(data.MaxDrawdownDate)},
		{"Макс. просадка %", formatNullablePercent(data.MaxDrawdownPercent)},
		{"Макс. убыток по сделке", formatNullableFloat(data.FixedMaxDrawdown)},
		{"Макс. убыток по сделке %", formatNullablePercent(data.FixedMaxDrawdownPercent)},
		{"День макс. убытка", formatNullableDate(data.FixedMaxDrawdownDate)},
		{";"},
		{"Профит фактор", formatNullableFloat(data.ProfitFactor)},
		{"Фактор восстановления", formatNullableFloat(data.RecoveryFactor)},
		{"Фикс. Фактор восст.", formatNullableFloat(data.FixedRecoveryFactor)},
		{"Коэф. выигрыша", formatNullableFloat(data.PayoffRatio)},
		{"Коэф. Шарпа", formatNullableFloat(data.SharpeRatio)},
		{"Коэф. Сортино", formatNullableFloat(data.SortinoRatio)},
		{"Среднее число баров", formatNullableFloat(data.AvgBars)},
		{"Медиана баров", formatNullableFloat(data.MedianBars)},
		{"Минимум баров", formatNullableInt(data.MinBars)},
		{"Максимум баров", formatNullableInt(data.MaxBars)},
		{"Среднее баров выигрыша", formatNullableFloat(data.AvgWinBars)},
		{"Среднее баров убытка", formatNullableFloat(data.AvgLossBars)},
		{"Безубыточных сделок", formatNullableInt(data.BreakEvenCount)},
		{"Безубыточно %", formatNullablePercent(data.BreakEvenPercent)},
		{"Коэф. Калмара", formatNullableFloat(data.CalmarRatio)},
		{"Отношение числа выигрышей к убыткам", formatNullableFloat(data.WinLossRatio)},
		{"Максимальная к средней прибыли", formatNullableFloat(data.MaxWinToAvgWin)},
		{"Средний MFE", formatNullableFloat(data.AvgMFE)},
		{"Средний MAE", formatNullableFloat(data.AvgMAE)},
		{"Доля прибыли, потерянная худшей серией", formatNullableFloat(data.ConsecutiveLossDrag)},
		{"Максимальный период просадки, дни", formatNullableInt(data.MaxDrawdownPeriodDays)},
		{"Начало периода просадки", formatNullableDate(data.MaxDrawdownPeriodStart)},
		{"Конец периода просадки", formatNullableDate(data.MaxDrawdownPeriodEnd)},
		{"Стандартное отклонение", formatNullableFloat(data.StdDev)},
		{"Отклонение отрицательных доходностей", formatNullableFloat(data.StdNegativeDev)},
		{"Полуотклонение", formatNullableFloat(data.Semideviation)},
		{"Верхнее полуотклонение", formatNullableFloat(data.UpsideSemideviation)},
		{"Нижнее полуотклонение", formatNullableFloat(data.DownsideSemideviation)},
		{"Стабильность отклонений", formatNullableFloat(data.DeviationStability)},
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
		if len(row) < 21 {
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
	return parseFloat(strings.ReplaceAll(s, ",", ".")) / 100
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
		result = append(result, parseFloat(p)/100)
	}

	return result
}

func formatNullableFloat(value *float64) string {
	if value == nil {
		return "N/A"
	}
	return formatFloat(*value)
}
func formatNullablePercent(value *float64) string {
	if value == nil {
		return "N/A"
	}
	return formatPercent(*value)
}
func formatNullableInt(value *int) string {
	if value == nil {
		return "N/A"
	}
	return fmt.Sprintf("%d", *value)
}
func formatNullableDate(value *time.Time) string {
	if value == nil {
		return "N/A"
	}
	return formatDate(*value)
}
