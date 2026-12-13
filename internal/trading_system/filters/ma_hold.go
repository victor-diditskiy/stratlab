package filters

import (
	"fmt"
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// MAHold — имя фильтра удержания Close с разрешённой стороны MA.
const MAHold = "ma_hold"

// MovingAveragePoint — значение MA, доступное до обработки соответствующей свечи.
// Ready=false означает, что индикатор ещё не набрал полное окно.
type MovingAveragePoint struct {
	Value float64
	Ready bool
}

// OpenFilter проверяет вход по истории одного контракта строго до текущей свечи.
// Цены отсортированы по времени; значения MA соответствуют им по индексам.
type OpenFilter interface {
	Allow(direction store.DealType, at time.Time, prices []*store.PriceCandle, average []MovingAveragePoint) (bool, error)
}

// New разрешает отсутствие фильтра. Включённый фильтр требует положительного окна в минутах.
func New(name string, windowMinutes int) (OpenFilter, error) {
	if name == "" {
		return nil, nil
	}
	if name == MAHold {
		if windowMinutes <= 0 || int64(windowMinutes) > math.MaxInt64/int64(time.Minute) {
			return nil, fmt.Errorf("filter_window must be positive and fit a time duration")
		}
		return maHold{window: time.Duration(windowMinutes) * time.Minute}, nil
	}

	if name == SideHold {
		if windowMinutes <= 0 || int64(windowMinutes) > math.MaxInt64/int64(time.Minute) {
			return nil, fmt.Errorf("filter_window must be positive and fit a time duration")
		}
		return sideHold{window: time.Duration(windowMinutes) * time.Minute}, nil
	}

	return nil, fmt.Errorf("unknown open filter %q", name)
}

type maHold struct{ window time.Duration }

// Allow проверяет [at-window, at): текущая свеча не участвует даже в сравнении Close/MA.
// Для long ни один Close не ниже своей MA, для short — ни один Close не выше.
// Неполное окно, пропуск минуты или непрогретая MA запрещают вход; равенство разрешено.
func (f maHold) Allow(direction store.DealType, at time.Time, prices []*store.PriceCandle, average []MovingAveragePoint) (bool, error) {
	if direction != store.DealTypeLong && direction != store.DealTypeShort {
		return false, fmt.Errorf("unknown filter direction %q", direction)
	}
	if len(prices) != len(average) {
		return false, fmt.Errorf("price and MA history lengths differ")
	}
	expected := at.Truncate(time.Minute).Add(-time.Minute)
	start := at.Truncate(time.Minute).Add(-f.window)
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
		line := average[index]
		if !line.Ready {
			return false, nil
		}
		if !finitePositive(price.Close) || !finitePositive(line.Value) {
			return false, fmt.Errorf("invalid close or MA in filter history")
		}
		if direction == store.DealTypeLong && price.Close < line.Value {
			return false, nil
		}
		if direction == store.DealTypeShort && price.Close > line.Value {
			return false, nil
		}
		expected = expected.Add(-time.Minute)
	}
	return expected.Before(start), nil
}

func finitePositive(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}
