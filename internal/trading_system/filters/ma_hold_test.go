package filters

import (
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func TestMAHoldSidesAndWindow(t *testing.T) {
	at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	for _, direction := range []store.DealType{store.DealTypeLong, store.DealTypeShort} {
		t.Run(string(direction), func(t *testing.T) {
			f, err := New(MAHold, 3)
			require.NoError(t, err)
			prices := make([]*store.PriceCandle, 4)
			lines := make([]MovingAveragePoint, 4)
			for i := range prices {
				prices[i] = &store.PriceCandle{Datetime: at.Add(time.Duration(i-4) * time.Minute), Close: 100}
				lines[i] = MovingAveragePoint{Value: 100, Ready: true}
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
}

func TestMAHoldRejectsIncompleteHistory(t *testing.T) {
	at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	f, err := New(MAHold, 2)
	require.NoError(t, err)
	prices := []*store.PriceCandle{{Datetime: at.Add(-2 * time.Minute), Close: 100}, {Datetime: at.Add(-time.Minute), Close: 100}}
	lines := []MovingAveragePoint{{Value: 100, Ready: true}, {Value: 100, Ready: true}}
	ok, err := f.Allow(store.DealTypeLong, at, prices[1:], lines[1:])
	require.NoError(t, err)
	require.False(t, ok)
	lines[0].Ready = false
	ok, err = f.Allow(store.DealTypeLong, at, prices, lines)
	require.NoError(t, err)
	require.False(t, ok)
	lines[0].Ready = true
	prices[0].Datetime = at.Add(-3 * time.Minute)
	ok, err = f.Allow(store.DealTypeLong, at, prices, lines)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestMAHoldInvalidInputAndCurrentCandle(t *testing.T) {
	at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	f, err := New(MAHold, 1)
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
}

func TestMAHoldConfig(t *testing.T) {
	f, err := New("", -10)
	require.NoError(t, err)
	require.Nil(t, f)
	_, err = New("unknown", 3)
	require.Error(t, err)
	_, err = New(MAHold, 0)
	require.Error(t, err)
	_, err = New(MAHold, -1)
	require.Error(t, err)
}
