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

// Value возвращает среднее и признак полного прогрева. До прогрева значение —
// среднее доступных цен, но использовать его как готовый сигнал нельзя.
func (m *MovingAverage) Value() (float64, bool) { return m.value, len(m.window) == m.period }

func (m *MovingAverage) Add(close float64) error {
	if close <= 0 || math.IsNaN(close) || math.IsInf(close, 0) {
		return fmt.Errorf("invalid moving average close: %v", close)
	}

	next := m.value
	if m.kind == "sma" {
		// Пересчитываем окно, исключая самую старую цену после прогрева.
		start := 0
		if len(m.window) == m.period {
			start = 1
		}
		sum := 0.0
		for _, value := range m.window[start:] {
			sum += value
		}
		next = (sum + close) / float64(len(m.window)-start+1)
	} else if len(m.window) < m.period {
		// Первое готовое значение EMA — SMA первых period цен.
		// Инкрементальное среднее не переполняет сумму больших конечных цен.
		next += (close - next) / float64(len(m.window)+1)
	} else {
		alpha := 2 / (float64(m.period) + 1)
		next = (1-alpha)*next + alpha*close
	}
	if math.IsNaN(next) || math.IsInf(next, 0) {
		return fmt.Errorf("moving average overflow")
	}
	if len(m.window) == m.period {
		m.window = m.window[1:]
	}
	m.window = append(m.window, close)
	if m.kind == "sma" {
		m.index = len(m.window) - 1
	}
	m.value = next
	return nil
}
