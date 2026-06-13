package report

import (
	"fmt"
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

type GeneralReportConfig struct {
	DealList     []*deals.Deal
	StartCapital float64   // Начальный капитал
	From         time.Time // Начало периода
	To           time.Time // Конец периода
	RiskFreeRate float64   // Годовая безрисковая ставка
}

// generateGeneralReport создаёт общий статистический отчёт и возвращает структуру для БД
func (g *ReportGenerator) generateGeneralReport(config *GeneralReportConfig) (*store.GeneralReportData, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}

	dealList := config.DealList
	dealCount := len(dealList)
	startCapital := config.StartCapital

	// Если нет сделок - возвращаем пустую структуру
	if dealCount == 0 {
		return &store.GeneralReportData{}, nil
	}

	// === Базовые метрики ===
	totalProfit := SumProfit(dealList)
	totalCommission := SumCommission(dealList)
	totalCommissionPercent := 0.0
	if startCapital > 0 {
		totalCommissionPercent = (totalCommission / startCapital) * 100
	}
	totalSlippage := SumSlippage(dealList)
	totalSlippagePercent := 0.0
	if startCapital > 0 {
		totalSlippagePercent = (totalSlippage / startCapital) * 100
	}
	profitPercent := 0.0
	if startCapital > 0 {
		profitPercent = (totalProfit / startCapital) * 100
	}
	totalMFE := SumMFE(dealList)
	totalMAE := SumMAE(dealList)
	totalMFEPercent := 0.0
	if startCapital > 0 {
		totalMFEPercent = (totalMFE / startCapital) * 100
	}
	totalMAEPercent := 0.0
	if startCapital > 0 {
		totalMAEPercent = (totalMAE / startCapital) * 100
	}

	// === Выигрышные сделки ===
	wins := FilterWins(dealList)
	winCount := len(wins)
	winPercent := float64(winCount) / float64(dealCount) * 100
	totalWinProfit := SumProfit(wins)
	avgWinProfit := AvgProfit(wins)
	avgWinPercent := AvgProfitPercent(wins)

	// === Убыточные сделки ===
	losses := FilterLosses(dealList)
	loseCount := len(losses)
	losePercent := float64(loseCount) / float64(dealCount) * 100
	totalLoss := SumProfit(losses)
	avgLoss := AvgProfit(losses)
	avgLossPercent := AvgProfitPercent(losses)

	// === Max consecutive ===
	maxConsecutiveWins := MaxConsecutive(dealList, true)
	maxConsecutiveLosses := MaxConsecutive(dealList, false)

	// === Profit factor ===
	var profitFactor float64
	if totalLoss != 0 {
		profitFactor = math.Abs(totalWinProfit / totalLoss)
	}

	// === Win rate ===
	var winRate float64
	if avgLoss != 0 {
		winRate = math.Abs(avgWinProfit / avgLoss)
	}

	// === Годовая/месячная доходность ===
	var annualReturn, monthlyReturn float64
	if config.To.After(config.From) {
		annualReturn = CalculateAnnualReturn(profitPercent, config.From, config.To)
		monthlyReturn = CalculateMonthlyReturn(profitPercent, config.From, config.To)
	}

	// === Просадки ===
	capitalPoints := BuildCapitalCurve(dealList, startCapital, nil)
	maxDrawdown, maxDrawdownPercent, maxDrawdownDate, fixedMaxDrawdown, fixedMaxDrawdownDate := CalculateDrawdowns(capitalPoints, startCapital)

	// === Факторы восстановления ===
	recoveryFactor := CalculateRecoveryFactor(totalProfit, maxDrawdown)
	var fixedRecoveryFactor float64
	if fixedMaxDrawdown > 0 {
		fixedRecoveryFactor = totalProfit / fixedMaxDrawdown
	}

	// === Sharpe и Sortino ===
	// Используем даты из кривой капитала для расчёта дневных доходностей
	var tradingDates []time.Time
	for _, cp := range capitalPoints {
		tradingDates = append(tradingDates, cp.Date)
	}
	dailyReturns := CalculateDailyReturns(capitalPoints, tradingDates)
	var sharpeRatio, sortinoRatio float64
	if len(dailyReturns) >= 2 {
		sharpeRatio = CalculateSharpeRatio(dailyReturns, config.RiskFreeRate)
		sortinoRatio = CalculateSortinoRatio(dailyReturns, config.RiskFreeRate)
	}

	// Заполнение структуры для БД
	data := &store.GeneralReportData{
		TotalProfit:            totalProfit,
		TotalCommission:        totalCommission,
		TotalCommissionPercent: totalCommissionPercent,
		TotalSlippage:          totalSlippage,
		TotalSlippagePercent:   totalSlippagePercent,
		ProfitPercent:          profitPercent,
		TotalMFE:               totalMFE,
		TotalMAE:               totalMAE,
		TotalMFEPercent:        totalMFEPercent,
		TotalMAEPercent:        totalMAEPercent,
		AnnualReturn:           annualReturn,
		MonthlyReturn:          monthlyReturn,
		DealCount:              dealCount,
		AvgProfit:              AvgProfit(dealList),
		AvgProfitPercent:       AvgProfitPercent(dealList),
		WinCount:               winCount,
		WinPercent:             winPercent,
		TotalWinProfit:         totalWinProfit,
		AvgWinProfit:           avgWinProfit,
		AvgWinPercent:          avgWinPercent,
		MaxConsecutiveWins:     maxConsecutiveWins,
		LoseCount:              loseCount,
		LosePercent:            losePercent,
		TotalLoss:              totalLoss,
		AvgLoss:                avgLoss,
		AvgLossPercent:         avgLossPercent,
		MaxConsecutiveLosses:   maxConsecutiveLosses,
		MaxDrawdown:            maxDrawdown,
		MaxDrawdownDate:        maxDrawdownDate,
		MaxDrawdownPercent:     maxDrawdownPercent,
		FixedMaxDrawdown:       fixedMaxDrawdown,
		FixedMaxDrawdownDate:   fixedMaxDrawdownDate,
		ProfitFactor:           profitFactor,
		RecoveryFactor:         recoveryFactor,
		FixedRecoveryFactor:    fixedRecoveryFactor,
		WinRate:                winRate,
		SharpeRatio:            sharpeRatio,
		SortinoRatio:           sortinoRatio,
	}

	return data, nil
}