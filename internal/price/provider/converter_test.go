package provider

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/victor-diditskiy/finam-downloader/internal/moex/exporter"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func TestFilterDuplicates(t *testing.T) {
	t.Run("removes duplicates", func(t *testing.T) {
		dt := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
		candles := []*store.PriceCandle{
			{Datetime: dt, Ticker: "SBER"},
			{Datetime: dt, Ticker: "SBER"}, // duplicate
			{Datetime: dt.Add(time.Minute), Ticker: "SBER"},
		}

		result := FilterDuplicates(candles)
		assert.Len(t, result, 2)
	})

	t.Run("empty input returns empty", func(t *testing.T) {
		result := FilterDuplicates(nil)
		assert.Len(t, result, 0)
	})

	t.Run("no duplicates returns same length", func(t *testing.T) {
		dt1 := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
		dt2 := time.Date(2026, 4, 1, 10, 1, 0, 0, time.UTC)
		candles := []*store.PriceCandle{
			{Datetime: dt1, Ticker: "SBER"},
			{Datetime: dt2, Ticker: "SBER"},
		}

		result := FilterDuplicates(candles)
		assert.Len(t, result, 2)
	})
}

func TestSortByDatetime(t *testing.T) {
	t.Run("sorts ascending", func(t *testing.T) {
		dt1 := time.Date(2026, 4, 1, 10, 5, 0, 0, time.UTC)
		dt2 := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
		dt3 := time.Date(2026, 4, 1, 10, 10, 0, 0, time.UTC)

		candles := []*store.PriceCandle{
			{Datetime: dt1},
			{Datetime: dt2},
			{Datetime: dt3},
		}

		SortByDatetime(candles)

		assert.True(t, candles[0].Datetime.Equal(dt2))
		assert.True(t, candles[1].Datetime.Equal(dt1))
		assert.True(t, candles[2].Datetime.Equal(dt3))
	})
}

func TestConverter_Convert(t *testing.T) {
	converter := NewConverter()

	t.Run("empty response returns empty slice", func(t *testing.T) {
		result, err := converter.Convert(nil, "SBER")
		assert.NoError(t, err)
		assert.Len(t, result, 0)
	})

	t.Run("empty data returns empty slice", func(t *testing.T) {
		resp := &exporter.MoexCandlesResponse{}
		resp.Candles.Data = []any{}

		result, err := converter.Convert(resp, "SBER")
		assert.NoError(t, err)
		assert.Len(t, result, 0)
	})
}