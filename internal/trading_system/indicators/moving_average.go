package indicators

import (
	"fmt"
	"math"
)

// MovingAverage считает среднюю завершённых баров, готовую только после полного окна.
// Экземпляр принадлежит одному последовательному прогону.
type MovingAverage struct {
	kind   string
	period int
	window []float64
	index  int
	value  float64
}

func NewMovingAverage(kind string, period int) (*MovingAverage, error) {
	if (kind != "sma" && kind != "ema") || period <= 0 {
		return nil, fmt.Errorf("invalid moving average: %q/%d", kind, period)
	}
	return &MovingAverage{kind: kind, period: period}, nil
}

func (m *MovingAverage) Value() (float64, bool) { return m.value, len(m.window) == m.period }

func (m *MovingAverage) Add(close float64) error {
	if close <= 0 || math.IsNaN(close) || math.IsInf(close, 0) {
		return fmt.Errorf("invalid moving average close: %v", close)
	}
	if len(m.window) < m.period {
		m.window = append(m.window, close)
		m.value += (close - m.value) / float64(len(m.window))
	} else if m.kind == "ema" {
		m.value += (close - m.value) * (2 / (float64(m.period) + 1))
	} else {
		m.value += (close - m.window[m.index]) / float64(m.period)
		m.window[m.index] = close
		m.index = (m.index + 1) % m.period
	}
	if math.IsNaN(m.value) || math.IsInf(m.value, 0) {
		return fmt.Errorf("moving average overflow")
	}
	return nil
}
