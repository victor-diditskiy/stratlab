package indicators

import (
	"github.com/stretchr/testify/require"
	"math"
	"testing"
)

func TestMovingAverageFullWindow(t *testing.T) {
	for _, kind := range []string{"ema", "sma"} {
		t.Run(kind, func(t *testing.T) {
			m, err := NewMovingAverage(kind, 3)
			require.NoError(t, err)
			expected := []float64{2, 4, 4}
			if kind == "sma" {
				expected = []float64{2, 11.0 / 3, 13.0 / 3}
			}
			for i, value := range []float64{1, 2, 3, 6, 4} {
				require.NoError(t, m.Add(value))
				got, ready := m.Value()
				require.Equal(t, i >= 2, ready)
				if ready {
					require.InDelta(t, expected[i-2], got, 1e-12)
				}
			}
		})
	}
	m, err := NewMovingAverage("ema", 750)
	require.NoError(t, err)
	for i := 0; i < 750; i++ {
		require.NoError(t, m.Add(100))
		_, ready := m.Value()
		require.Equal(t, i == 749, ready)
	}
	require.NoError(t, m.Add(851))
	v, ready := m.Value()
	require.True(t, ready)
	require.InDelta(t, 102.0, v, 1e-9)
	for _, kind := range []string{"sma", "ema"} {
		one, err := NewMovingAverage(kind, 1)
		require.NoError(t, err)
		require.NoError(t, one.Add(2))
		require.NoError(t, one.Add(5))
		v, ready := one.Value()
		require.True(t, ready)
		require.InDelta(t, 5.0, v, 1e-9)
	}
	for _, n := range []int{-1, 0} {
		_, err := NewMovingAverage("ema", n)
		require.Error(t, err)
	}
	_, err = NewMovingAverage("bad", 3)
	require.Error(t, err)
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		require.Error(t, m.Add(v))
	}
}

func TestMAPeriod(t *testing.T) {
	for _, kind := range []string{"sma"} {
		t.Run(kind, func(t *testing.T) {
			m, err := NewMovingAverage(kind, 3)
			require.NoError(t, err)
			expected := []float64{0, 0, 4, 6, 8}
			for i, value := range []float64{2, 4, 6, 8, 10} {
				require.NoError(t, m.Add(value))
				got, ready := m.Value()
				if ready {
					require.InDelta(t, expected[i], got, 1e-12)
					println(got)
				}
			}
		})
	}
}
