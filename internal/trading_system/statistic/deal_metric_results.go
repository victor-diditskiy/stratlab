package statistic

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// DealMetricResults хранит определённые counts/sums и nullable средние/коэффициенты.
type DealMetricResults struct {
	DealCount, WinCount, LoseCount, BreakEvenCount                                 int
	TotalProfit, TotalWinProfit, TotalLoss                                         float64
	TotalCommission, TotalSlippage, TotalMFE, TotalMAE                             float64
	ProfitFraction, CommissionFraction, SlippageFraction, MFEFraction, MAEFraction float64
	AvgProfit, AvgProfitFraction, AvgMFE, AvgMAE                                   *float64
	AvgWinProfit, AvgWinFraction, AvgLoss, AvgLossFraction                         *float64
	WinFraction, LoseFraction, BreakEvenFraction                                   *float64
	PayoffRatio, ProfitFactor, WinLossRatio, MaxWinToAvgWin                        *float64
	AvgBars, MedianBars, AvgWinBars, AvgLossBars                                   *float64
	MinBars, MaxBars                                                               *int
	MaxConsecutiveWins, MaxConsecutiveLosses                                       *int
	WorstLossSeries, ConsecutiveLossDrag                                           *float64
	FixedMaxDrawdown, FixedMaxDrawdownFraction                                     float64
	FixedMaxDrawdownDate                                                           *time.Time
	UnavailableReasons                                                             map[string]string
}

// CalculateDealMetrics не меняет порядок/экономику исходных сделок.
// При ties выхода отсутствие исходного ordinal лишает доказательства только серии.
func CalculateDealMetrics(list []*deals.Deal, startCapital float64, calendar []time.Time) (DealMetricResults, error) {
	r := DealMetricResults{DealCount: len(list), UnavailableReasons: make(map[string]string)}
	if !finiteMetric(startCapital) || startCapital <= 0 {
		return r, fmt.Errorf("initial capital must be finite and positive")
	}
	var profitFractions, winFractions, lossFractions, maxWin float64
	ordered := append([]*deals.Deal(nil), list...)
	ordinals := map[int]bool{}
	for i, d := range list {
		if d == nil || d.OutDate.Before(d.InDate) {
			return r, fmt.Errorf("invalid deal dates at %d", i)
		}
		for _, v := range []float64{d.Profit, d.ProfitRel, d.Commission, d.Slippage, d.MFE, d.MAE} {
			if !finiteMetric(v) {
				return r, fmt.Errorf("non-finite deal fact at %d", i)
			}
		}
		if d.ReportOrdinal != nil {
			if *d.ReportOrdinal < 0 || ordinals[*d.ReportOrdinal] {
				return r, fmt.Errorf("invalid or duplicate report ordinal at %d", i)
			}
			ordinals[*d.ReportOrdinal] = true
		}
		r.TotalProfit += d.Profit
		r.TotalCommission += d.Commission
		r.TotalSlippage += d.Slippage
		r.TotalMFE += d.MFE
		r.TotalMAE += d.MAE
		profitFractions += d.ProfitRel
		switch {
		case d.Profit > 0:
			r.WinCount++
			r.TotalWinProfit += d.Profit
			winFractions += d.ProfitRel
			maxWin = math.Max(maxWin, d.Profit)
		case d.Profit < 0:
			r.LoseCount++
			r.TotalLoss += d.Profit
			lossFractions += d.ProfitRel
		default:
			r.BreakEvenCount++
		}
		if -d.Profit > r.FixedMaxDrawdown || (-d.Profit == r.FixedMaxDrawdown && d.Profit < 0 && r.FixedMaxDrawdownDate != nil && d.OutDate.Before(*r.FixedMaxDrawdownDate)) {
			r.FixedMaxDrawdown = -d.Profit
			date := d.OutDate
			r.FixedMaxDrawdownDate = &date
		}
	}
	for _, v := range []float64{r.TotalProfit, r.TotalCommission, r.TotalSlippage, r.TotalMFE, r.TotalMAE, r.TotalWinProfit, r.TotalLoss, profitFractions, winFractions, lossFractions} {
		if !finiteMetric(v) {
			return r, fmt.Errorf("non-finite deal aggregate")
		}
	}
	r.ProfitFraction = r.TotalProfit / startCapital
	r.CommissionFraction = r.TotalCommission / startCapital
	r.SlippageFraction = r.TotalSlippage / startCapital
	r.MFEFraction = r.TotalMFE / startCapital
	r.MAEFraction = r.TotalMAE / startCapital
	r.FixedMaxDrawdownFraction = r.FixedMaxDrawdown / startCapital
	for _, v := range []float64{r.ProfitFraction, r.CommissionFraction, r.SlippageFraction, r.MFEFraction, r.MAEFraction, r.FixedMaxDrawdownFraction} {
		if !finiteMetric(v) {
			return r, fmt.Errorf("non-finite relative deal aggregate")
		}
	}
	ratio := func(field string, numerator, denominator float64) *float64 {
		if denominator == 0 {
			r.UnavailableReasons[field] = "zero_denominator"
			return nil
		}
		value := numerator / denominator
		if !finiteMetric(value) {
			r.UnavailableReasons[field] = "non_finite_result"
			return nil
		}
		return &value
	}
	average := func(field string, total float64, count int) *float64 {
		if count == 0 {
			r.UnavailableReasons[field] = "insufficient_samples"
			return nil
		}
		return ratio(field, total, float64(count))
	}
	r.AvgProfit = average("avg_profit", r.TotalProfit, r.DealCount)
	r.AvgProfitFraction = average("avg_profit_percent", profitFractions, r.DealCount)
	r.AvgMFE = average("avg_mfe", r.TotalMFE, r.DealCount)
	r.AvgMAE = average("avg_mae", r.TotalMAE, r.DealCount)
	r.AvgWinProfit = average("avg_win_profit", r.TotalWinProfit, r.WinCount)
	r.AvgWinFraction = average("avg_win_percent", winFractions, r.WinCount)
	r.AvgLoss = average("avg_loss", r.TotalLoss, r.LoseCount)
	r.AvgLossFraction = average("avg_loss_percent", lossFractions, r.LoseCount)
	r.WinFraction = average("win_percent", float64(r.WinCount), r.DealCount)
	r.LoseFraction = average("lose_percent", float64(r.LoseCount), r.DealCount)
	r.BreakEvenFraction = average("break_even_percent", float64(r.BreakEvenCount), r.DealCount)
	r.ProfitFactor = ratio("profit_factor", r.TotalWinProfit, math.Abs(r.TotalLoss))
	r.WinLossRatio = ratio("win_loss_ratio", float64(r.WinCount), float64(r.LoseCount))
	if r.AvgWinProfit != nil && r.AvgLoss != nil {
		r.PayoffRatio = ratio("payoff_ratio", *r.AvgWinProfit, math.Abs(*r.AvgLoss))
	} else {
		r.UnavailableReasons["payoff_ratio"] = "insufficient_samples"
	}
	if r.AvgWinProfit != nil {
		r.MaxWinToAvgWin = ratio("max_win_to_avg_win", maxWin, *r.AvgWinProfit)
	} else {
		r.UnavailableReasons["max_win_to_avg_win"] = "insufficient_samples"
	}

	// Вначале только OutDate: отсутствие ordinal нельзя скрывать порядком входного slice.
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].OutDate.Before(ordered[j].OutDate) })
	knownOrder := true
	for i := 1; i < len(ordered); i++ {
		if ordered[i-1].OutDate.Equal(ordered[i].OutDate) && (ordered[i-1].ReportOrdinal == nil || ordered[i].ReportOrdinal == nil) {
			knownOrder = false
		}
	}
	if knownOrder {
		sort.SliceStable(ordered, func(i, j int) bool {
			if ordered[i].OutDate.Equal(ordered[j].OutDate) {
				return *ordered[i].ReportOrdinal < *ordered[j].ReportOrdinal
			}
			return ordered[i].OutDate.Before(ordered[j].OutDate)
		})
		wins, losses, maxWins, maxLosses := 0, 0, 0, 0
		currentLoss, worstLoss := 0.0, 0.0
		for _, d := range ordered {
			switch {
			case d.Profit > 0:
				wins++
				losses = 0
				currentLoss = 0
			case d.Profit < 0:
				losses++
				wins = 0
				currentLoss -= d.Profit
			default:
				wins = 0
				losses = 0
				currentLoss = 0
			}
			maxWins = max(maxWins, wins)
			maxLosses = max(maxLosses, losses)
			worstLoss = math.Max(worstLoss, currentLoss)
		}
		r.MaxConsecutiveWins = &maxWins
		r.MaxConsecutiveLosses = &maxLosses
		r.WorstLossSeries = &worstLoss
		if r.TotalProfit > 0 {
			r.ConsecutiveLossDrag = ratio("consecutive_loss_drag", worstLoss, r.TotalProfit)
		} else {
			r.UnavailableReasons["consecutive_loss_drag"] = "non_positive_total_profit"
		}
	} else {
		for _, field := range []string{"max_consecutive_wins", "max_consecutive_losses", "worst_loss_series", "consecutive_loss_drag"} {
			r.UnavailableReasons[field] = "missing_order"
		}
	}

	barFields := []string{"avg_bars", "median_bars", "min_bars", "max_bars", "avg_win_bars", "avg_loss_bars"}
	if calendar == nil || len(list) == 0 {
		reason := "missing_calendar"
		if len(list) == 0 {
			reason = "insufficient_samples"
		}
		for _, field := range barFields {
			r.UnavailableReasons[field] = reason
		}
		return r, nil
	}
	first, last := list[0].InDate, list[0].OutDate
	for _, d := range list {
		if d.InDate.Before(first) {
			first = d.InDate
		}
		if d.OutDate.After(last) {
			last = d.OutDate
		}
	}
	days, err := CanonicalTradingDays(calendar, first, last)
	if err != nil {
		return r, err
	}
	bars := make([]int, 0, len(list))
	totalBars, winBars, lossBars := 0.0, 0.0, 0.0
	for _, d := range list {
		in, out := d.InDate.UTC().Truncate(24*time.Hour), d.OutDate.UTC().Truncate(24*time.Hour)
		start := sort.Search(len(days), func(i int) bool { return !days[i].Before(in) })
		end := sort.Search(len(days), func(i int) bool { return days[i].After(out) })
		count := end - start
		bars = append(bars, count)
		totalBars += float64(count)
		if d.Profit > 0 {
			winBars += float64(count)
		} else if d.Profit < 0 {
			lossBars += float64(count)
		}
	}
	sort.Ints(bars)
	r.MinBars = &bars[0]
	r.MaxBars = &bars[len(bars)-1]
	median := float64(bars[len(bars)/2])
	if len(bars)%2 == 0 {
		median = (float64(bars[len(bars)/2-1]) + median) / 2
	}
	r.MedianBars = &median
	r.AvgBars = average("avg_bars", totalBars, len(bars))
	r.AvgWinBars = average("avg_win_bars", winBars, r.WinCount)
	r.AvgLossBars = average("avg_loss_bars", lossBars, r.LoseCount)
	return r, nil
}
