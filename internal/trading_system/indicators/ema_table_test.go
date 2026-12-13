package indicators

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEMAWindowTable(t *testing.T) {
	cases := []struct {
		name         string
		period       int
		prices, want []float64
	}{
		{"окно 1 следует цене", 1, []float64{2, 8, 1, 7}, []float64{2, 8, 1, 7}},
		{"окно 2 чередование", 2, []float64{2, 8, 2, 8}, []float64{2, 5, 3, 19.0 / 3}},
		{"окно 3 рост", 3, []float64{2, 4, 6, 8, 10}, []float64{2, 3, 4, 6, 8}},
		{"окно 3 падение и разворот", 3, []float64{9, 6, 3, 1, 7}, []float64{9, 7.5, 6, 3.5, 5.25}},
		{"окно 4 разные веса", 4, []float64{2, 4, 6, 8, 15, 1}, []float64{2, 3, 4, 5, 9, 5.8}},
		{"окно 5", 5, []float64{1, 2, 3, 4, 5, 9, 2}, []float64{1, 1.5, 2, 2.5, 3, 5, 4}},
		{"окно равно истории", 4, []float64{10, 20, 30, 40}, []float64{10, 15, 20, 25}},
		{"окно больше истории", 10, []float64{10, 20, 30, 40}, []float64{10, 15, 20, 25}},
		{"постоянная цена без старта от нуля", 3, []float64{100, 100, 100, 100, 100}, []float64{100, 100, 100, 100, 100}},
		{"дробные цены", 3, []float64{0.25, 0.5, 0.75, 0.25, 0.75}, []float64{0.25, 0.375, 0.5, 0.375, 0.5625}},
		{"затухание всплеска", 3, []float64{2, 2, 2, 10, 2, 2, 2}, []float64{2, 2, 2, 6, 4, 3, 2.5}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			average, err := NewMovingAverage("ema", tc.period)
			require.NoError(t, err)
			value, ready := average.Value()
			require.Zero(t, value)
			require.False(t, ready)
			for i, price := range tc.prices {
				require.NoError(t, average.Add(price))
				value, ready = average.Value()
				require.Equal(t, i+1 >= tc.period, ready, "бар %d", i)
				require.InDelta(t, tc.want[i], value, 1e-12, "бар %d", i)
			}
		})
	}
}

func TestEMAExplicitWeightsWindowTable(t *testing.T) {
	for _, period := range []int{1, 2, 3, 5, 10, 20, 200, 750} {
		t.Run(fmt.Sprintf("окно_%d", period), func(t *testing.T) {
			prices := make([]float64, 2*period+13)
			for i := range prices {
				prices[i] = 100 + float64((i*37)%101)/8
			}
			seed := 0.0
			for _, price := range prices[:period] {
				seed += price
			}
			seed /= float64(period)
			alpha := 2 / float64(period+1)
			beta := 1 - alpha
			average, err := NewMovingAverage("ema", period)
			require.NoError(t, err)
			for i, price := range prices {
				require.NoError(t, average.Add(price))
				value, ready := average.Value()
				require.Equal(t, i+1 >= period, ready)
				if !ready {
					continue
				}
				// Независимый расчёт по явным весам всей истории после начального SMA.
				want := seed * math.Pow(beta, float64(i-period+1))
				for j := period; j <= i; j++ {
					want += alpha * math.Pow(beta, float64(i-j)) * prices[j]
				}
				require.InDelta(t, want, value, 1e-10, "бар %d", i)
			}
		})
	}
}

func TestEMAImpulseResponseWindowTable(t *testing.T) {
	for _, period := range []int{1, 2, 3, 5, 20, 200, 750} {
		t.Run(fmt.Sprintf("окно_%d", period), func(t *testing.T) {
			average, err := NewMovingAverage("ema", period)
			require.NoError(t, err)
			for i := 0; i < period; i++ {
				require.NoError(t, average.Add(100))
			}
			require.NoError(t, average.Add(200))
			alpha := 2 / float64(period+1)
			for k := 0; k < 2*period+5; k++ {
				if k > 0 {
					require.NoError(t, average.Add(100))
				}
				value, ready := average.Value()
				require.True(t, ready)
				want := 100 + 100*alpha*math.Pow(1-alpha, float64(k))
				require.InDelta(t, want, value, 1e-10, "после всплеска: %d баров", k)
			}
		})
	}
}
