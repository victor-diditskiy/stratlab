package gluer

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Helper для создания PriceCandle
func makePrice(ticker string, datetime time.Time) store.PriceCandle {
	return store.PriceCandle{
		Ticker:   ticker,
		Datetime: datetime,
		Open:     100.0,
		High:     105.0,
		Low:      99.0,
		Close:   103.0,
		Vol:      1000,
	}
}

func makeSecurity(ticker string, lastDayOfAppeal time.Time) *store.Security {
	return &store.Security{
		TradeCode:       ticker,
		LastDayOfAppeal: &lastDayOfAppeal,
	}
}

func TestGluer_EmptyGroups(t *testing.T) {
	t.Run("пустой слайс групп возвращает nil", func(t *testing.T) {
		g := New()
		result := g.Glue(nil)
		require.Nil(t, result)

		result = g.Glue([]PriceGroup{})
		require.Nil(t, result)
	})
}

func TestGluer_AllEmptyPrices(t *testing.T) {
	t.Run("все группы с пустыми ценами возвращают nil", func(t *testing.T) {
		g := New()
		groups := []PriceGroup{
			{Security: makeSecurity("F1", time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)), Prices: []store.PriceCandle{}},
			{Security: makeSecurity("F2", time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)), Prices: []store.PriceCandle{}},
		}
		result := g.Glue(groups)
		require.Nil(t, result)
	})
}

func TestGluer_SingleGroup(t *testing.T) {
	t.Run("одна группа возвращает свои цены", func(t *testing.T) {
		g := New()
		security := makeSecurity("F1", time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC))

		groups := []PriceGroup{
			{
				Security: security,
				Prices: []store.PriceCandle{
					makePrice("F1", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
					makePrice("F1", time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)),
				},
			},
		}

		result := g.Glue(groups)
		require.Len(t, result, 2)
		require.Equal(t, "F1", result[0].Ticker)
	})
}

func TestGluer_MultipleGroupsNoOverlap(t *testing.T) {
	t.Run("группы без пересечения объединяются", func(t *testing.T) {
		g := New()
		f1LastDay := time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC)
		f2LastDay := time.Date(2024, 2, 28, 0, 0, 0, 0, time.UTC)

		groups := []PriceGroup{
			{
				Security: makeSecurity("F1", f1LastDay),
				Prices:   []store.PriceCandle{makePrice("F1", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))},
			},
			{
				Security: makeSecurity("F2", f2LastDay),
				Prices:   []store.PriceCandle{makePrice("F2", time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC))},
			},
		}

		result := g.Glue(groups)
		require.Len(t, result, 2)
	})
}

func TestGluer_OverlappingDatetimes(t *testing.T) {
	t.Run("при пересечении datetime используется более поздний фьючерс", func(t *testing.T) {
		g := New()
		// F1.LastDayOfAppeal = 2024-01-20 -> F2 validFrom = 2024-01-19
		// Дата теста 2024-01-19 >= validFrom (2024-01-19), значит F2 покроет её
		f1LastDay := time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC)
		f2LastDay := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

		testTime := time.Date(2024, 1, 19, 0, 0, 0, 0, time.UTC) // именно 19, т.к. validFrom = LastDay - 1 день

		groups := []PriceGroup{
			{
				Security: makeSecurity("F1", f1LastDay),
				Prices:   []store.PriceCandle{makePrice("F1", testTime)},
			},
			{
				Security: makeSecurity("F2", f2LastDay),
				Prices:   []store.PriceCandle{makePrice("F2", testTime)},
			},
		}

		result := g.Glue(groups)
		require.Len(t, result, 1)
		require.Equal(t, "F2", result[0].Ticker) // более поздний фьючерс (F2 имеет больший LastDayOfAppeal)
	})
}

func TestGluer_ResultSortedByDatetime(t *testing.T) {
	t.Run("результат отсортирован по datetime", func(t *testing.T) {
		g := New()
		security := makeSecurity("F1", time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC))

		groups := []PriceGroup{
			{
				Security: security,
				Prices: []store.PriceCandle{
					makePrice("F1", time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC)),
					makePrice("F1", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
					makePrice("F1", time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)),
				},
			},
		}

		result := g.Glue(groups)
		require.Len(t, result, 3)
		require.True(t, result[0].Datetime.Before(result[1].Datetime))
		require.True(t, result[1].Datetime.Before(result[2].Datetime))
	})
}

func TestGluer_MultipleGroupsWithOverlap(t *testing.T) {
	t.Run("при пересечении datetime используется более поздний фьючерс", func(t *testing.T) {
		g := New()
		// F1.LastDayOfAppeal = 2024-01-20 -> F2 overlapStart = 2024-01-19
		// F2.LastDayOfAppeal = 2024-02-01 -> F2 validUntil = 2024-01-31
		f1LastDay := time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC)
		f2LastDay := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

		groups := []PriceGroup{
			{
				Security: makeSecurity("F1", f1LastDay),
				Prices: []store.PriceCandle{
					makePrice("F1", time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC)),
					makePrice("F1", time.Date(2024, 1, 18, 0, 0, 0, 0, time.UTC)),
				},
			},
			{
				Security: makeSecurity("F2", f2LastDay),
				Prices: []store.PriceCandle{
					makePrice("F2", time.Date(2024, 1, 25, 0, 0, 0, 0, time.UTC)), // в пределах overlap периода
				},
			},
		}

		result := g.Glue(groups)
		require.Len(t, result, 3)

		// Проверяем что на 2024-01-18 взята цена от F1 (F2 ещё не валиден)
		for _, r := range result {
			if r.Datetime.Day() == 18 && r.Datetime.Month() == 1 {
				require.Equal(t, "F1", r.Ticker)
			}
		}
	})
}

func TestGluer_ResultSorted(t *testing.T) {
	t.Run("результат отсортирован по datetime", func(t *testing.T) {
		g := New()
		// F1.LastDayOfAppeal = 2024-01-15 -> F2 overlapStart = 2024-01-14
		// F2.LastDayOfAppeal = 2024-02-01 -> F2 validUntil = 2024-01-31
		// Дата 2024-01-02 < overlapStart (2024-01-14), поэтому F2 её не покроет
		f1LastDay := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
		f2LastDay := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)

		groups := []PriceGroup{
			{
				Security: makeSecurity("F1", f1LastDay),
				Prices: []store.PriceCandle{
					makePrice("F1", time.Date(2024, 1, 3, 0, 0, 0, 0, time.UTC)),
					makePrice("F1", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
				},
			},
			{
				Security: makeSecurity("F2", f2LastDay),
				Prices: []store.PriceCandle{
					makePrice("F2", time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC)), // в пределах overlap
				},
			},
		}

		result := g.Glue(groups)
		require.Len(t, result, 3)
		require.True(t, result[0].Datetime.Before(result[1].Datetime))
		require.True(t, result[1].Datetime.Before(result[2].Datetime))
	})
}

func TestGluer_FirstGroupTakesAllPrices(t *testing.T) {
	t.Run("первый фьючерс получает все цены до его LastDayOfAppeal", func(t *testing.T) {
		g := New()
		f1LastDay := time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)

		groups := []PriceGroup{
			{
				Security: makeSecurity("F1", f1LastDay),
				Prices: []store.PriceCandle{
					makePrice("F1", time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)),
					makePrice("F1", time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)), // до LastDayOfAppeal
					makePrice("F1", time.Date(2024, 3, 20, 0, 0, 0, 0, time.UTC)), // после LastDayOfAppeal — не должна попасть
				},
			},
		}

		result := g.Glue(groups)
		require.Len(t, result, 2)
	})
}

func TestGluer_SecondGroupOverlapPeriod(t *testing.T) {
	t.Run("второй фьючерс получает цены от предыдущий.LastDayOfAppeal - 1 день", func(t *testing.T) {
		g := New()
		// F1.LastDayOfAppeal = 2024-03-15 -> validUntil = 2024-03-14
		// F2.validFrom = F1.LastDay - 1 день = 2024-03-14
		// F2.LastDayOfAppeal = 2024-06-15 -> validUntil = 2024-06-14
		// F2 получает цены только от 2024-03-14 до 2024-06-14
		f1LastDay := time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC) // F1 истекает 15 марта
		f2LastDay := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC) // F2 истекает 15 июня

		groups := []PriceGroup{
			{
				Security: makeSecurity("F1", f1LastDay),
				Prices: []store.PriceCandle{
					makePrice("F1", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)),
					makePrice("F1", time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)),
				},
			},
			{
				Security: makeSecurity("F2", f2LastDay),
				Prices: []store.PriceCandle{
					makePrice("F2", time.Date(2024, 3, 14, 0, 0, 0, 0, time.UTC)), // в пределах overlap
					makePrice("F2", time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)),
				},
			},
		}

		result := g.Glue(groups)
		require.Len(t, result, 4)

		// Проверяем, что цена от F1 только до 2024-03-14
		for _, r := range result {
			if r.Ticker == "F1" {
				require.True(t, r.Datetime.Before(time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)))
			}
		}
	})
}