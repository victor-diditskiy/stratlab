package statistic

import (
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// Drawdowns рассчитывает:
// - maxDrawdown: классический peak-to-trough по всей кривой капитала (максимум пик - последующий минимум)
// - maxDrawdownPercent: процент maxDrawdown относительно пика
// - fixedMaxDrawdown: максимальный убыток по одной сделке (max |Profit| среди убыточных сделок)
// - fixedMaxDrawdownPercent: процент убытка по одной сделке относительно startCapital
func Drawdowns(capitalPoints []CapitalPoint, dealList []*deals.Deal, startCapital float64) (
	maxDrawdown, maxDrawdownPercent float64,
	maxDrawdownDate time.Time,
	fixedMaxDrawdown, fixedMaxDrawdownPercent float64,
	fixedMaxDrawdownDate time.Time,
) {
	if startCapital <= 0 {
		return 0, 0, time.Time{}, 0, 0, time.Time{}
	}

	// === maxDrawdown: инкрементальный peak-to-trough O(n) ===
	peak := startCapital
	maxDrawdown = 0
	maxDrawdownDate = time.Time{}

	for _, cp := range capitalPoints {
		if cp.Capital > peak {
			// Новый пик
			peak = cp.Capital
		} else {
			// Просадка от пика
			drawdown := peak - cp.Capital
			if drawdown > maxDrawdown {
				maxDrawdown = drawdown
				maxDrawdownDate = cp.Date
			}
		}
	}

	// maxDrawdownPercent: процент относительно пика
	if peak > 0 {
		maxDrawdownPercent = (maxDrawdown / peak)
	}

	// === fixedMaxDrawdown: максимальный убыток по одной сделке ===
	fixedMaxDrawdown = 0
	fixedMaxDrawdownDate = time.Time{}

	for _, d := range dealList {
		if d.Profit < 0 && math.Abs(d.Profit) > fixedMaxDrawdown {
			fixedMaxDrawdown = math.Abs(d.Profit)
			fixedMaxDrawdownDate = d.OutDate
		}
	}

	// fixedMaxDrawdownPercent: процент относительно startCapital
	if startCapital > 0 {
		fixedMaxDrawdownPercent = (fixedMaxDrawdown / startCapital)
	}

	return maxDrawdown, maxDrawdownPercent, maxDrawdownDate, fixedMaxDrawdown, fixedMaxDrawdownPercent, fixedMaxDrawdownDate
}

// MaxDrawdownPeriod рассчитывает максимальный период просадки (в днях).
// Период просадки: от достижения пика (High Watermark) до момента восстановления
// до значения этого пика.
// Алгоритм: O(n) - один проход по кривой капитала.
// Возвращает структуру с информацией о периоде.
// Если восстановления нет - до последней даты.
func MaxDrawdownPeriod(capitalPoints []CapitalPoint) MaxDrawdownPeriodInfo {
	if len(capitalPoints) == 0 {
		return MaxDrawdownPeriodInfo{}
	}

	var maxPeriod MaxDrawdownPeriodInfo

	highWatermark := capitalPoints[0].Capital
	highWatermarkDate := capitalPoints[0].Date

	inDrawdown := false
	troughValue := highWatermark

	for i := 1; i < len(capitalPoints); i++ {
		cp := capitalPoints[i]

		if cp.Capital >= highWatermark {
			if inDrawdown {
				durationDays := int(cp.Date.Sub(highWatermarkDate).Hours() / 24)
				if durationDays > maxPeriod.DurationDays {
					maxPeriod = MaxDrawdownPeriodInfo{
						StartDate:    highWatermarkDate,
						EndDate:      cp.Date,
						DurationDays: durationDays,
						PeakValue:    highWatermark,
						TroughValue:  troughValue,
					}
				}
			}

			highWatermark = cp.Capital
			highWatermarkDate = cp.Date
			inDrawdown = false
			troughValue = highWatermark
		} else {
			inDrawdown = true

			if cp.Capital < troughValue {
				troughValue = cp.Capital
			}
		}
	}

	if inDrawdown && troughValue < highWatermark {
		lastPoint := capitalPoints[len(capitalPoints)-1]
		durationDays := int(lastPoint.Date.Sub(highWatermarkDate).Hours() / 24)
		if durationDays > maxPeriod.DurationDays {
			maxPeriod = MaxDrawdownPeriodInfo{
				StartDate:    highWatermarkDate,
				EndDate:      lastPoint.Date,
				DurationDays: durationDays,
				PeakValue:    highWatermark,
				TroughValue:  troughValue,
			}
		}
	}

	return maxPeriod
}
