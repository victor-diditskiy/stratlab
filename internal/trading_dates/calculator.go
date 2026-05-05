package trading_dates

import (
	"context"
	"database/sql"
	"time"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Calculator компонент для расчёта торговых дней
type Calculator struct {
	priceCandleReader store.PriceCandleStoreInterface
	tradingDateStore  store.TradingDateStoreInterface
}

// NewCalculator создаёт новый экземпляр Calculator
func NewCalculator(db *sql.DB) *Calculator {
	return &Calculator{
		priceCandleReader: store.NewPriceCandleStore(db),
		tradingDateStore:  store.NewTradingDateStore(db),
	}
}

// NewCalculatorWithInterfaces создаёт Calculator с переданными интерфейсами (для тестирования)
func NewCalculatorWithInterfaces(
	priceCandleReader store.PriceCandleStoreInterface,
	tradingDateStore store.TradingDateStoreInterface,
) *Calculator {
	return &Calculator{
		priceCandleReader: priceCandleReader,
		tradingDateStore:  tradingDateStore,
	}
}

// Calculate извлекает уникальные даты из price_candles и добавляет новые в trading_dates
func (c *Calculator) Calculate(ctx context.Context) error {
	// Извлекаем уникальные даты из price_candles для timeframe 1d
	datesFromCandles, err := c.priceCandleReader.GetUniqueDatesFromPriceCandles(ctx, store.Timeframe1d)
	if err != nil {
		return errors.Wrap(err, "failed to get dates from price candles")
	}

	if len(datesFromCandles) == 0 {
		// Нет данных в price_candles - ничего не делаем
		return nil
	}

	// Получаем существующие даты
	existingDates, err := c.tradingDateStore.GetTradingDates(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to get existing trading dates")
	}

	// Фильтруем только новые даты
	newDates := c.filterNewDates(datesFromCandles, existingDates)

	if len(newDates) == 0 {
		// Все даты уже существуют
		return nil
	}

	// Добавляем новые даты
	err = c.tradingDateStore.AddTradingDates(ctx, newDates)
	if err != nil {
		return errors.Wrap(err, "failed to add new trading dates")
	}

	return nil
}

// filterNewDates фильтрует только новые даты, которых нет в существующих
func (c *Calculator) filterNewDates(candleDates []time.Time, existing *store.TradingDates) []time.Time {
	var newDates []time.Time

	for _, date := range candleDates {
		normalizedDate := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
		if _, exists := existing.DatesMap[normalizedDate.Format(time.RFC3339)]; !exists {
			newDates = append(newDates, normalizedDate)
		}
	}

	return newDates
}
