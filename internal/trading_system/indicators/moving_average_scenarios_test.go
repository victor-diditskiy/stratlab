package indicators

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMovingAverageSequences(t *testing.T) {
	tests := []struct {
		name         string
		kind         string
		period       int
		prices, want []float64
	}{
		{"sma рост", "sma", 3, []float64{2, 4, 6, 8, 10, 12}, []float64{2, 3, 4, 6, 8, 10}},
		{"sma падение", "sma", 3, []float64{12, 10, 8, 6, 4, 2}, []float64{12, 11, 10, 8, 6, 4}},
		{"sma всплеск", "sma", 3, []float64{3, 3, 3, 12, 3, 3, 3}, []float64{3, 3, 3, 6, 6, 6, 3}},
		{"sma дробные", "sma", 2, []float64{0.1, 0.3, 0.7, 0.9}, []float64{0.1, 0.2, 0.5, 0.8}},
		{"ema начальное sma", "ema", 3, []float64{1, 2, 3, 6, 4}, []float64{1, 1.5, 2, 4, 4}},
		{"ema рост", "ema", 3, []float64{2, 4, 6, 8, 10, 12}, []float64{2, 3, 4, 6, 8, 10}},
		{"ema падение", "ema", 3, []float64{12, 10, 8, 6, 4, 2}, []float64{12, 11, 10, 8, 6, 4}},
		{"ema всплеск затухает", "ema", 3, []float64{3, 3, 3, 12, 3, 3, 3}, []float64{3, 3, 3, 7.5, 5.25, 4.125, 3.5625}},
		{"ema период два", "ema", 2, []float64{1, 3, 5, 2}, []float64{1, 2, 4, 8.0 / 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := NewMovingAverage(tt.kind, tt.period)
			require.NoError(t, err)
			value, ready := m.Value()
			require.Zero(t, value)
			require.False(t, ready)
			for i, price := range tt.prices {
				require.NoError(t, m.Add(price))
				value, ready = m.Value()
				require.Equal(t, i+1 >= tt.period, ready, "бар %d", i)
				require.InDelta(t, tt.want[i], value, 1e-12, "бар %d", i)
				again, againReady := m.Value()
				require.InDelta(t, value, again, 0)
				require.Equal(t, ready, againReady)
			}
		})
	}
}

func TestMovingAverageConstantAndPeriodOne(t *testing.T) {
	for _, kind := range []string{"sma", "ema"} {
		for _, period := range []int{1, 2, 3, 750} {
			m, err := NewMovingAverage(kind, period)
			require.NoError(t, err)
			for i := 0; i < period*3; i++ {
				require.NoError(t, m.Add(123.45))
				value, ready := m.Value()
				require.InDelta(t, 123.45, value, 1e-9)
				require.Equal(t, i+1 >= period, ready)
			}
		}
		m, err := NewMovingAverage(kind, 1)
		require.NoError(t, err)
		for _, price := range []float64{1, 8.5, 2, 100} {
			require.NoError(t, m.Add(price))
			value, ready := m.Value()
			require.True(t, ready)
			require.InDelta(t, price, value, 1e-12)
		}
	}
}

func TestSMAAgainstIndependentWindows(t *testing.T) {
	prices := make([]float64, 1000)
	for i := range prices {
		prices[i] = 1 + float64((i*37)%101)/10
	}
	for _, period := range []int{2, 7, 31} {
		m, err := NewMovingAverage("sma", period)
		require.NoError(t, err)
		for i, price := range prices {
			require.NoError(t, m.Add(price))
			if i+1 < period {
				continue
			}
			sum := 0.0
			for _, value := range prices[i-period+1 : i+1] {
				sum += value
			}
			value, ready := m.Value()
			require.True(t, ready)
			require.InDelta(t, sum/float64(period), value, 1e-12)
		}
	}
}

func TestEMAAgainstExplicitWeights(t *testing.T) {
	// Начальное SMA(4) = 5. Затем веса: seed*(1-alpha)^k и alpha*(1-alpha)^j.
	prices := []float64{2, 4, 6, 8, 15, 1, 9, 3, 20, 7}
	m, err := NewMovingAverage("ema", 4)
	require.NoError(t, err)
	for i, price := range prices {
		require.NoError(t, m.Add(price))
		if i < 3 {
			continue
		}
		want := 5 * math.Pow(0.6, float64(i-3))
		for j := 4; j <= i; j++ {
			want += 0.4 * math.Pow(0.6, float64(i-j)) * prices[j]
		}
		value, ready := m.Value()
		require.True(t, ready)
		require.InDelta(t, want, value, 1e-12)
	}
}

func TestMovingAverageInvalidInputDoesNotChangeState(t *testing.T) {
	for _, kind := range []string{"sma", "ema"} {
		for _, count := range []int{0, 2, 3, 6} {
			m, err := NewMovingAverage(kind, 3)
			require.NoError(t, err)
			control, err := NewMovingAverage(kind, 3)
			require.NoError(t, err)
			for i := 0; i < count; i++ {
				require.NoError(t, m.Add(float64(i+1)))
				require.NoError(t, control.Add(float64(i+1)))
			}
			before, beforeReady := m.Value()
			for _, invalid := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
				require.Error(t, m.Add(invalid))
				after, afterReady := m.Value()
				require.InDelta(t, before, after, 0)
				require.Equal(t, beforeReady, afterReady)
			}
			require.NoError(t, m.Add(17))
			require.NoError(t, control.Add(17))
			value, ready := m.Value()
			want, wantReady := control.Value()
			require.InDelta(t, want, value, 0)
			require.Equal(t, wantReady, ready)
		}
	}
}

func TestSMAOverflowDoesNotConsumePrice(t *testing.T) {
	m, err := NewMovingAverage("sma", 2)
	require.NoError(t, err)
	require.NoError(t, m.Add(math.MaxFloat64))
	require.ErrorContains(t, m.Add(math.MaxFloat64), "overflow")
	value, ready := m.Value()
	require.InDelta(t, math.MaxFloat64, value, 0)
	require.False(t, ready)
	require.NoError(t, m.Add(1))
	value, ready = m.Value()
	require.True(t, ready)
	require.InDelta(t, math.MaxFloat64/2, value, 0)
}

func TestMovingAveragePeriodOneLargePriceDrop(t *testing.T) {
	for _, kind := range []string{"sma", "ema"} {
		m, err := NewMovingAverage(kind, 1)
		require.NoError(t, err)
		require.NoError(t, m.Add(math.MaxFloat64))
		require.NoError(t, m.Add(1))
		value, ready := m.Value()
		require.True(t, ready)
		require.InDelta(t, 1.0, value, 0)
	}
}

func TestMovingAverageInvalidConfiguration(t *testing.T) {
	for _, kind := range []string{"", "SMA", "EMA", "wma"} {
		m, err := NewMovingAverage(kind, 3)
		require.Error(t, err)
		require.Nil(t, m)
	}
	for _, kind := range []string{"sma", "ema"} {
		for _, period := range []int{0, -1, -100} {
			m, err := NewMovingAverage(kind, period)
			require.Error(t, err)
			require.Nil(t, m)
		}
	}
}
