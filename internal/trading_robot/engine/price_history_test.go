package engine

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func histKey(dt time.Time) string { return dt.Format(time.RFC3339) }

func TestPriceHistory_HasPriceInHistory(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	c := candleAt(t0, 1)

	t.Run("подарочный ключ -> true", func(t *testing.T) {
		ph := &PriceHistory{Map: map[string]*store.PriceCandle{histKey(t0): c}}
		require.True(t, hasPriceInHistory(ph, c))
	})

	t.Run("отсутствующий ключ -> false", func(t *testing.T) {
		ph := &PriceHistory{Map: map[string]*store.PriceCandle{histKey(t0): c}}
		other := candleAt(t0.Add(time.Minute), 2)
		require.False(t, hasPriceInHistory(ph, other))
	})

	t.Run("пустая карта -> false", func(t *testing.T) {
		ph := &PriceHistory{Map: map[string]*store.PriceCandle{}}
		require.False(t, hasPriceInHistory(ph, c))
	})
}

func TestPriceHistory_AddPriceToHistory(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)

	t.Run("новая свеча добавляется в Slice и Map", func(t *testing.T) {
		c := candleAt(t0, 1)
		ph := &PriceHistory{Map: make(map[string]*store.PriceCandle)}
		addPriceToHistory(ph, c)
		require.Len(t, ph.Slice, 1)
		require.Equal(t, c, ph.Slice[0])
		require.Equal(t, c, ph.Map[histKey(t0)])
	})

	t.Run("дубликат игнорируется", func(t *testing.T) {
		c := candleAt(t0, 1)
		ph := &PriceHistory{Map: make(map[string]*store.PriceCandle)}
		addPriceToHistory(ph, c)
		addPriceToHistory(ph, c)
		require.Len(t, ph.Slice, 1)
		require.Len(t, ph.Map, 1)
	})

	t.Run("хранится копия, а не алиас", func(t *testing.T) {
		c := candleAt(t0, 1)
		ph := &PriceHistory{Map: make(map[string]*store.PriceCandle)}
		addPriceToHistory(ph, c)
		c.Close = 999
		require.Equal(t, float64(1), ph.Slice[0].Close)
		require.Equal(t, float64(1), ph.Map[histKey(t0)].Close)
	})
}
