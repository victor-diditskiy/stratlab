package indicators

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func TestSMAWindowTable(t *testing.T) {
	cases := []struct {
		name         string
		period       int
		prices, want []float64
	}{
		{"окно 1", 1, []float64{2, 9, 1, 7}, []float64{2, 9, 1, 7}},
		{"окно 2", 2, []float64{2, 9, 1, 7}, []float64{2, 5.5, 5, 4}},
		{"окно 3", 3, []float64{2, 9, 1, 7, 4, 6}, []float64{2, 5.5, 4, 17.0 / 3, 4, 17.0 / 3}},
		{"окно 5", 5, []float64{1, 2, 3, 4, 5, 6, 7}, []float64{1, 1.5, 2, 2.5, 3, 4, 5}},
		{"окно равно истории", 4, []float64{8, 6, 4, 2}, []float64{8, 7, 6, 5}},
		{"окно больше истории", 10, []float64{8, 6, 4, 2}, []float64{8, 7, 6, 5}},
		{"дробные цены окно 3", 3, []float64{0.25, 0.5, 0.75, 1, 1.25}, []float64{0.25, 0.375, 0.5, 0.75, 1}},
		{"всплеск выходит из окна 2", 2, []float64{2, 2, 10, 2, 2}, []float64{2, 2, 6, 6, 2}},
		{"всплеск выходит из окна 4", 4, []float64{2, 2, 2, 2, 10, 2, 2, 2, 2}, []float64{2, 2, 2, 2, 4, 4, 4, 4, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			average, err := NewMovingAverage("sma", tc.period)
			require.NoError(t, err)
			for i, price := range tc.prices {
				require.NoError(t, average.Add(price))
				value, ready := average.Value()
				require.InDelta(t, tc.want[i], value, 1e-12, "бар %d", i)
				require.Equal(t, i+1 >= tc.period, ready, "бар %d", i)
			}
		})
	}
}

func TestCalculateSMAWindowTable(t *testing.T) {
	cases := []struct {
		name          string
		prices        []float64
		index, period int
		want          float64
		wantNil       bool
	}{
		{"пустая история", nil, 0, 3, 0, true},
		{"нет предшествующих свечей", []float64{10}, 0, 1, 0, true},
		{"отрицательный индекс", []float64{10}, -1, 1, 0, true},
		{"нулевое окно", []float64{2, 4}, 2, 0, 0, true},
		{"отрицательное окно", []float64{2, 4}, 2, -1, 0, true},
		{"окно 1", []float64{2, 9, 1, 7, 1000}, 4, 1, 7, false},
		{"окно 2", []float64{2, 9, 1, 7, 1000}, 4, 2, 4, false},
		{"окно 3", []float64{2, 9, 1, 7, 1000}, 4, 3, 17.0 / 3, false},
		{"окно 4", []float64{2, 9, 1, 7, 1000}, 4, 4, 4.75, false},
		{"окно 750 при короткой истории", []float64{2, 9, 1, 7, 1000}, 4, 750, 4.75, false},
		{"частичное окно", []float64{2, 9, 1, 7}, 2, 3, 5.5, false},
		{"индекс сразу после истории", []float64{2, 9, 1, 7}, 4, 2, 4, false},
		{"рост окно 3", []float64{2, 4, 6, 8, 10}, 5, 3, 8, false},
		{"падение окно 3", []float64{10, 8, 6, 4, 2}, 5, 3, 4, false},
		{"постоянные цены окно 5", []float64{7, 7, 7, 7, 7}, 5, 5, 7, false},
		{"дробные цены окно 2", []float64{0.1, 0.3, 0.7, 0.9}, 4, 2, 0.8, false},
		{"текущая и будущая свечи исключены", []float64{1, 2, 3, 1000, 2000}, 3, 2, 2.5, false},
		{"всплеск вне окна", []float64{1000, 2, 2, 2}, 4, 3, 2, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prices := make([]*store.PriceCandle, len(tc.prices))
			for i, close := range tc.prices {
				prices[i] = &store.PriceCandle{Close: close}
			}
			value := CalculateSMA(prices, tc.index, tc.period)
			if tc.wantNil {
				require.Nil(t, value)
				return
			}
			require.NotNil(t, value)
			require.InDelta(t, tc.want, *value, 1e-12)
			for i, close := range tc.prices {
				require.InDelta(t, close, prices[i].Close, 0)
			}
		})
	}
}

func TestSMAImplementationsAgreeForDifferentWindows(t *testing.T) {
	prices := make([]*store.PriceCandle, 1600)
	for i := range prices {
		prices[i] = &store.PriceCandle{Close: 100 + float64(i%19)/4}
	}
	for _, period := range []int{1, 2, 3, 5, 20, 200, 750} {
		t.Run(fmt.Sprintf("окно_%d", period), func(t *testing.T) {
			average, err := NewMovingAverage("sma", period)
			require.NoError(t, err)
			for i, price := range prices {
				require.NoError(t, average.Add(price.Close))
				value, ready := average.Value()
				// Потоковая SMA включает добавленную цену, поэтому индекс следующего бара.
				batch := CalculateSMA(prices, i+1, period)
				require.NotNil(t, batch)
				require.InDelta(t, *batch, value, 1e-12)
				require.Equal(t, i+1 >= period, ready)
			}
		})
	}
}
