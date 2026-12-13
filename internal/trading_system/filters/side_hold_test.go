package filters

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func TestSideHoldSidesAndWindow(t *testing.T) {
	t.Run("long&short", func(t *testing.T) {
		at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
		for _, direction := range []store.DealType{store.DealTypeLong, store.DealTypeShort} {
			t.Run(string(direction), func(t *testing.T) {
				f, err := New(SideHold, 3)
				require.NoError(t, err)
				prices := make([]*store.PriceCandle, 4)
				lines := []MovingAveragePoint{{Value: 100, Ready: true}}
				for i := range prices {
					prices[i] = &store.PriceCandle{Datetime: at.Add(time.Duration(i-4) * time.Minute), Close: 100}
				}
				// Нарушение вне окна не влияет, равенство внутри разрешено.
				prices[0].Close = 1
				allowed, err := f.Allow(direction, at, prices, lines)
				require.NoError(t, err)
				require.True(t, allowed)
				// Левая граница входит в окно. Ни одна свеча не может оказаться с запрещённой стороны.
				if direction == store.DealTypeLong {
					prices[1].Close = 99
				} else {
					prices[1].Close = 101
				}
				allowed, err = f.Allow(direction, at, prices, lines)
				require.NoError(t, err)
				require.False(t, allowed)
			})
		}
	})

	fn := func(at time.Time, modPrices []float64) []*store.PriceCandle {
		prices := []*store.PriceCandle{
			{Close: 100, Datetime: at.Add(-4 * time.Minute)},
			{Close: 100, Datetime: at.Add(-3 * time.Minute)},
			{Close: 100, Datetime: at.Add(-2 * time.Minute)},
			{Close: 100, Datetime: at.Add(-1 * time.Minute)},
		}

		for i, price := range modPrices {
			prices[i].Close = price
		}

		return prices
	}

	at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name      string
		direction store.DealType
		at        time.Time
		prices    []*store.PriceCandle
		avg       float64
		want      bool
	}{
		{
			name:      "all above long",
			direction: store.DealTypeLong,
			at:        at,
			prices:    fn(at, nil),
			avg:       99,
			want:      true,
		},
		{
			name:      "all below short",
			direction: store.DealTypeShort,
			at:        at,
			prices:    fn(at, nil),
			avg:       101,
			want:      true,
		},
		{
			name:      "one of below long",
			direction: store.DealTypeLong,
			at:        at,
			prices:    fn(at, []float64{100, 99, 100, 100}),
			avg:       100,
			want:      false,
		},
		{
			name:      "one of above short",
			direction: store.DealTypeShort,
			at:        at,
			prices:    fn(at, []float64{101, 100, 100, 100}),
			avg:       100,
			want:      false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, err := New(SideHold, 4)
			require.NoError(t, err)

			ok, err := f.Allow(tc.direction, tc.at, tc.prices, []MovingAveragePoint{{Value: tc.avg}})
			require.NoError(t, err)
			require.Equal(t, tc.want, ok)
		})
	}
}

func TestSideHoldRejectsIncompleteHistory(t *testing.T) {
	at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	f, err := New(SideHold, 2)
	require.NoError(t, err)
	prices := []*store.PriceCandle{{Datetime: at.Add(-2 * time.Minute), Close: 99}, {Datetime: at.Add(-time.Minute), Close: 100}}
	lines := []MovingAveragePoint{{Value: 100, Ready: true}}
	lines[0].Ready = true
	prices[0].Datetime = at.Add(-3 * time.Minute)
	ok, err := f.Allow(store.DealTypeLong, at, prices, lines)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestSideHoldInvalidInputAndCurrentCandle(t *testing.T) {
	at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	f, err := New(SideHold, 1)
	require.NoError(t, err)
	prices := []*store.PriceCandle{{Datetime: at.Add(-time.Minute), Close: 100}}
	lines := []MovingAveragePoint{{Value: 100, Ready: true}}
	_, err = f.Allow("other", at, prices, lines)
	require.Error(t, err)
	_, err = f.Allow(store.DealTypeLong, at, prices, nil)
	require.Error(t, err)
	prices[0].Datetime = at
	_, err = f.Allow(store.DealTypeLong, at, prices, lines)
	require.Error(t, err)
	prices[0].Datetime = at.Add(-time.Minute)
	prices[0].Close = math.NaN()
	_, err = f.Allow(store.DealTypeLong, at, prices, lines)
	require.Error(t, err)
	prices[0] = nil
	_, err = f.Allow(store.DealTypeLong, at, prices, lines)
	require.Error(t, err)
	moreLines := append(lines, MovingAveragePoint{Value: 100, Ready: true})
	_, err = f.Allow(store.DealTypeLong, at, prices, moreLines)
	require.EqualError(t, err, "expected 1 average point, got 2")
}

func TestSideHoldConfig(t *testing.T) {
	f, err := New("", -10)
	require.NoError(t, err)
	require.Nil(t, f)
	_, err = New("unknown", 3)
	require.Error(t, err)
	_, err = New(SideHold, 0)
	require.Error(t, err)
	_, err = New(SideHold, -1)
	require.Error(t, err)
}
