package report

import (
	"fmt"
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/statistic"
)

type GeneralReportConfig struct {
	DealList     []*deals.Deal
	StartCapital float64     // Начальный капитал
	From         time.Time   // Начало периода
	To           time.Time   // Конец периода
	RiskFreeRate float64     // Годовая безрисковая ставка
	TradingDates []time.Time // Торговые даты периода
}

// generateGeneralReport создаёт общий статистический отчёт и возвращает структуру для БД
func (g *ReportGenerator) generateGeneralReport(config *GeneralReportConfig) (*store.GeneralReportData, error) {
	if config == nil {
		return nil, fmt.Errorf("config is nil")
	}

	dealList := config.DealList
	dealCount := len(dealList)
	startCapital := config.StartCapital

	if dealCount == 0 {
		return &store.GeneralReportData{}, nil
	}

	// === Базовые метрики ===
	totalProfit := statistic.SumProfit(dealList)
	totalCommission := statistic.SumCommission(dealList)
	totalCommissionPercent := 0.0
	if startCapital > 0 {
		totalCommissionPercent = totalCommission / startCapital
	}
	totalSlippage := statistic.SumSlippage(dealList)
	totalSlippagePercent := 0.0
	if startCapital > 0 {
		totalSlippagePercent = totalSlippage / startCapital
	}
	profitPercent := 0.0
	if startCapital > 0 {
		profitPercent = totalProfit / startCapital
	}
	totalMFE := statistic.SumMFE(dealList)
	totalMAE := statistic.SumMAE(dealList)
	totalMFEPercent := 0.0
	if startCapital > 0 {
		totalMFEPercent = totalMFE / startCapital
	}
	totalMAEPercent := 0.0
	if startCapital > 0 {
		totalMAEPercent = totalMAE / startCapital
	}

	// === Выигрышные сделки ===
	wins := statistic.FilterWins(dealList)
	winCount := len(wins)
	winPercent := float64(winCount) / float64(dealCount)
	totalWinProfit := statistic.SumProfit(wins)
	avgWinProfit := statistic.AvgProfit(wins)
	avgWinPercent := statistic.AvgProfitPercent(wins)

	// === Убыточные сделки ===
	losses := statistic.FilterLosses(dealList)
	loseCount := len(losses)
	losePercent := float64(loseCount) / float64(dealCount)
	totalLoss := statistic.SumProfit(losses)
	avgLoss := statistic.AvgProfit(losses)
	avgLossPercent := statistic.AvgProfitPercent(losses)

	// === Max consecutive ===
	maxConsecutiveWins := statistic.MaxConsecutive(dealList, true)
	maxConsecutiveLosses := statistic.MaxConsecutive(dealList, false)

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
		annualReturn = statistic.AnnualReturn(profitPercent, config.From, config.To)
		monthlyReturn = statistic.MonthlyReturn(profitPercent, config.From, config.To)
	}

	// === Просадки ===
	capitalPoints := statistic.BuildCapitalCurve(dealList, startCapital, config.TradingDates)
	maxDrawdown, maxDrawdownPercent, maxDrawdownDate, fixedMaxDrawdown, fixedMaxDrawdownPercent, fixedMaxDrawdownDate := statistic.Drawdowns(capitalPoints, dealList, startCapital)
	maxDrawdownPeriod := statistic.MaxDrawdownPeriod(capitalPoints)

	// === Факторы восстановления ===
	recoveryFactor := statistic.RecoveryFactor(totalProfit, maxDrawdown)
	var fixedRecoveryFactor float64
	if fixedMaxDrawdown > 0 {
		fixedRecoveryFactor = totalProfit / fixedMaxDrawdown
	}

	// === ConsecutiveLossDrag ===
	var consecutiveLossDrag float64
	if profitPercent != 0 {
		consecutiveLossDrag = (float64(maxConsecutiveLosses) * avgLossPercent) / profitPercent
	} else {
		consecutiveLossDrag = -0.00001
	}

	// === Sharpe, Sortino, StdDev, StdNegativeDev ===
	dailyReturns := statistic.DailyReturns(capitalPoints)

	var sharpeRatio, sortinoRatio, stdDev, stdNegativeDev float64
	var semideviation, upsideSemideviation, downsideSemideviation, deviationStability float64
	if len(dailyReturns) >= 2 {
		stdDev = statistic.StdDev(dailyReturns)
		stdNegativeDev = statistic.StdNegativeDev(dailyReturns)
		avgDailyReturn := statistic.Mean(dailyReturns)

		sharpeRatio = statistic.SharpeRatio(avgDailyReturn, stdDev, config.RiskFreeRate)
		sortinoRatio = statistic.SortinoRatio(avgDailyReturn, stdNegativeDev, config.RiskFreeRate)

		// === Полуотклонения (Semideviation) ===
		semideviation = statistic.SemideviationWorseThanAvg(dailyReturns, avgDailyReturn)
		upsideSemideviation = statistic.UpsideSemideviation(dailyReturns)
		downsideSemideviation = statistic.DownsideSemideviation(dailyReturns)
		deviationStability = statistic.DeviationStability(upsideSemideviation, downsideSemideviation)
	}

	// === Win/Loss Ratio ===
	var winLossRatio float64
	if loseCount > 0 {
		winLossRatio = float64(winCount) / float64(loseCount)
	} else if winCount > 0 {
		winLossRatio = float64(winCount)
	}

	// === MaxWinToAvgWin ===
	var maxWinToAvgWin float64
	maxWin := 0.0
	for _, w := range wins {
		if w.Profit > maxWin {
			maxWin = w.Profit
		}
	}
	if avgWinProfit > 0 {
		maxWinToAvgWin = maxWin / avgWinProfit
	}

	// === Calmar Ratio ===
	var calmarRatio float64
	if maxDrawdown != 0 {
		calmarRatio = annualReturn / maxDrawdown
	}

	// === AvgMFE ===
	avgMFE := 0.0
	if dealCount > 0 {
		avgMFE = totalMFE / float64(dealCount)
	}

	// === AvgMAE ===
	avgMAE := 0.0
	if dealCount > 0 {
		avgMAE = totalMAE / float64(dealCount)
	}

	data := &store.GeneralReportData{
		TotalProfit:             totalProfit,
		TotalCommission:         totalCommission,
		TotalCommissionPercent:  totalCommissionPercent,
		TotalSlippage:           totalSlippage,
		TotalSlippagePercent:    totalSlippagePercent,
		ProfitPercent:           profitPercent,
		TotalMFE:                totalMFE,
		TotalMAE:                totalMAE,
		TotalMFEPercent:         totalMFEPercent,
		TotalMAEPercent:         totalMAEPercent,
		AnnualReturn:            annualReturn,
		MonthlyReturn:           monthlyReturn,
		DealCount:               dealCount,
		AvgProfit:               statistic.AvgProfit(dealList),
		AvgProfitPercent:        statistic.AvgProfitPercent(dealList),
		WinCount:                winCount,
		WinPercent:              winPercent,
		TotalWinProfit:          totalWinProfit,
		AvgWinProfit:            avgWinProfit,
		AvgWinPercent:           avgWinPercent,
		MaxConsecutiveWins:      maxConsecutiveWins,
		LoseCount:               loseCount,
		LosePercent:             losePercent,
		TotalLoss:               totalLoss,
		AvgLoss:                 avgLoss,
		AvgLossPercent:          avgLossPercent,
		MaxConsecutiveLosses:    maxConsecutiveLosses,
		MaxDrawdown:             maxDrawdown,
		MaxDrawdownDate:         maxDrawdownDate,
		MaxDrawdownPercent:      maxDrawdownPercent,
		FixedMaxDrawdown:        fixedMaxDrawdown,
		FixedMaxDrawdownPercent: fixedMaxDrawdownPercent,
		FixedMaxDrawdownDate:    fixedMaxDrawdownDate,
		ConsecutiveLossDrag:     consecutiveLossDrag,
		MaxDrawdownPeriodDays:   maxDrawdownPeriod.DurationDays,
		MaxDrawdownPeriodStart:  maxDrawdownPeriod.StartDate,
		MaxDrawdownPeriodEnd:    maxDrawdownPeriod.EndDate,
		ProfitFactor:            profitFactor,
		RecoveryFactor:          recoveryFactor,
		FixedRecoveryFactor:     fixedRecoveryFactor,
		WinRate:                 winRate,
		SharpeRatio:             sharpeRatio,
		SortinoRatio:            sortinoRatio,
		StdDev:                  stdDev,
		StdNegativeDev:          stdNegativeDev,
		CalmarRatio:             calmarRatio,
		WinLossRatio:            winLossRatio,
		MaxWinToAvgWin:          maxWinToAvgWin,
		AvgMFE:                  avgMFE,
		AvgMAE:                  avgMAE,
		Semideviation:           semideviation,
		UpsideSemideviation:     upsideSemideviation,
		DownsideSemideviation:   downsideSemideviation,
		DeviationStability:      deviationStability,
	}

	return data, nil
}
