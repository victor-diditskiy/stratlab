package filters

import (
	"fmt"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// SideHold — имя фильтра удержания Close с разрешённой стороны MA времени открытия сделки.
const SideHold = "side_hold"

type sideHold struct{ window time.Duration }

// Allow проверяет [at-window, at] ха контрольный период все свечи находятся на стороне контрольной MA.
// Для long ни один Close не ниже контрольной MA, для short — ни один Close не выше контрольной.
// Неполное окно, пропуск минуты или непрогретая MA запрещают вход; равенство разрешено.
func (f sideHold) Allow(direction store.DealType, at time.Time, prices []*store.PriceCandle, average []MovingAveragePoint) (bool, error) {
	if direction != store.DealTypeLong && direction != store.DealTypeShort {
		return false, fmt.Errorf("unknown filter direction %q", direction)
	}

	if len(average) != 1 {
		return false, fmt.Errorf("expected 1 average point, got %d", len(average))
	}
	expected := at.Truncate(time.Minute).Add(-time.Minute)
	start := at.Truncate(time.Minute).Add(-f.window)

	avg := average[0].Value
	for index := len(prices) - 1; index >= 0 && !expected.Before(start); index-- {
		price := prices[index]
		if price == nil {
			return false, fmt.Errorf("nil candle in filter history")
		}
		minute := price.Datetime.Truncate(time.Minute)
		if !minute.Before(at.Truncate(time.Minute)) {
			return false, fmt.Errorf("filter history must precede current candle")
		}
		if !minute.Equal(expected) {
			return false, nil
		}
		if !finitePositive(price.Close) || !finitePositive(avg) {
			return false, fmt.Errorf("invalid close or MA in filter history")
		}
		if direction == store.DealTypeLong && price.Close < avg {
			return false, nil
		}
		if direction == store.DealTypeShort && price.Close > avg {
			return false, nil
		}
		expected = expected.Add(-time.Minute)
	}
	return expected.Before(start), nil
}
