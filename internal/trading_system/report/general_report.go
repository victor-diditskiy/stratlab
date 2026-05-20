package report

import (
	"fmt"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

type GeneralReportConfig struct {
	DealList []*deals.Deal
}

// generateGeneralReport создаёт общий статистический отчёт
func (g *ReportGenerator) generateGeneralReport(config *GeneralReportConfig) (RawReport, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}

	// Конвертация []*deals.Deal в []DealPointer
	dealPointers := make([]DealPointer, len(config.DealList))
	for i, d := range config.DealList {
		dealPointers[i] = d
	}

	// Расчёт всей статистики
	s := CalculateStats(dealPointers, g.config.StartCapital, g.config.RiskFreeRate, g.config.From, g.config.To)

	// Расчёт дополнительных метрик
	dealCount := len(config.DealList)

	// Годовая/месячная доходность
	var annualReturn, monthlyReturn float64
	if dealCount > 0 && g.config.To.After(g.config.From) {
		annualReturn = CalculateAnnualReturn(s.ProfitPercent, g.config.From, g.config.To)
		monthlyReturn = CalculateMonthlyReturn(s.ProfitPercent, g.config.From, g.config.To)
	}

	// Расчёт просадок
	if dealCount > 0 {
		capitalPoints := BuildCapitalCurve(dealPointers, g.config.StartCapital, nil)
		maxDrawdown, maxDrawdownPercent, maxDrawdownDate, fixedMaxDrawdown, fixedMaxDrawdownDate := CalculateDrawdowns(capitalPoints, g.config.StartCapital)
		s.MaxDrawdown = maxDrawdown
		s.MaxDrawdownPercent = maxDrawdownPercent
		s.MaxDrawdownDate = maxDrawdownDate
		s.FixedMaxDrawdown = fixedMaxDrawdown
		s.FixedMaxDrawdownDate = fixedMaxDrawdownDate
	}

	// Факторы восстановления
	s.RecoveryFactor = CalculateRecoveryFactor(s.TotalProfit, s.MaxDrawdown)
	if s.FixedMaxDrawdown > 0 {
		s.FixedRecoveryFactor = s.TotalProfit / s.FixedMaxDrawdown
	}

	// Запись данных в формате из требований
	records := RawReport{
		{";Все"},
		{"Чистый П/У", formatFloat(s.TotalProfit)},
		{"Комиссия", formatFloat(s.TotalCommission)},
		{"Комиссия %", formatPercent(s.TotalCommissionPercent)},
		{"Проскальзывание", formatFloat(s.TotalSlippage)},
		{"Проскальзывание %", formatPercent(s.TotalSlippagePercent)},
		{"Чистый П/У %", formatPercent(s.ProfitPercent)},
		{"Общий MFE", formatFloat(s.TotalMFE)},
		{"Общий MAE", formatFloat(s.TotalMAE)},
		{"Общий MFE %", formatPercent(s.TotalMFEPercent)},
		{"Общий MAE %", formatPercent(s.TotalMAEPercent)},
		{"Доходность в год", formatPercent(annualReturn)},
		{"Доходность в месяц", formatPercent(monthlyReturn)},
		{";"},
		{"Количество сделок", fmt.Sprintf("%d", s.DealCount)},
		{"Средний П/У", formatFloat(s.AvgProfit)},
		{"Средний П/У %", formatPercent(s.AvgProfitPercent)},
		{";"},
		{"Выиграно сделок", fmt.Sprintf("%d", s.WinCount)},
		{"Выиграно %", formatPercent(s.WinPercent)},
		{"Общая прибыль", formatFloat(s.TotalWinProfit)},
		{"Средняя прибыль", formatFloat(s.AvgWinProfit)},
		{"Средняя прибыль %", formatPercent(s.AvgWinPercent)},
		{"Максимум подряд", fmt.Sprintf("%d", s.MaxConsecutiveWins)},
		{";"},
		{"Убыточных сделок", fmt.Sprintf("%d", s.LoseCount)},
		{"Убыточно %", formatPercent(s.LosePercent)},
		{"Общий убыток", formatFloat(s.TotalLoss)},
		{"Средний убыток", formatFloat(s.AvgLoss)},
		{"Средний убыток %", formatPercent(s.AvgLossPercent)},
		{"Максимум подряд", fmt.Sprintf("%d", s.MaxConsecutiveLosses)},
		{";"},
		{"Макс. просадка", formatFloat(s.MaxDrawdown)},
		{"День макс. просадки", formatDate(s.MaxDrawdownDate)},
		{"Макс. просадка %", formatPercent(s.MaxDrawdownPercent)},
		{"Фикс. макс. просадка", formatFloat(s.FixedMaxDrawdown)},
		{"День фикс. макс. просадки", formatDate(s.FixedMaxDrawdownDate)},
		{";"},
		{"Профит фактор", formatFloat(s.ProfitFactor)},
		{"Фактор восстановления", formatFloat(s.RecoveryFactor)},
		{"Фикс. Фактор восст.", formatFloat(s.FixedRecoveryFactor)},
		{"Коэф. выигрыша", formatFloat(s.WinRate)},
		{"Коэф. Шарпа", formatFloat(s.SharpeRatio)},
		{"Коэф. Сортино", formatFloat(s.SortinoRatio)},
	}

	return records, nil
}
