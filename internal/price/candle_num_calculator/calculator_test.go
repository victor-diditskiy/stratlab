package candle_num_calculator

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Тестирует базовый расчет номеров свечей:
//   - AC-HAPPY.1: первая свеча = 1, вторая = 2, и т.д.
func TestCalculateCandles_Basic(t *testing.T) {
	calc := New()

	now := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	candles := []store.PriceCandle{
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(5 * time.Minute)},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(10 * time.Minute)},
	}

	calc.Calculate(candles)

	require.Equal(t, int32(1), candles[0].CandleNum)
	require.Equal(t, int32(2), candles[1].CandleNum)
	require.Equal(t, int32(3), candles[2].CandleNum)
}

// Тестирует сброс нумерации при смене дня:
//   - AC-HAPPY.2: CandleNum сбрасывается в 1 при переходе на новую дату
func TestCalculateCandles_ResetOnDateChange(t *testing.T) {
	calc := New()

	now := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	candles := []store.PriceCandle{
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(5 * time.Minute)},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-16", Datetime: now.Add(24 * time.Hour)}, // новый день
	}

	calc.Calculate(candles)

	require.Equal(t, int32(1), candles[0].CandleNum)
	require.Equal(t, int32(2), candles[1].CandleNum)
	require.Equal(t, int32(1), candles[2].CandleNum, "сброс при смене дня")
}

// Тестирует сброс нумерации при смене ticker:
//   - AC-HAPPY.3: CandleNum сбрасывается в 1 при переходе на новый ticker
func TestCalculateCandles_ResetOnTickerChange(t *testing.T) {
	calc := New()

	now := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	candles := []store.PriceCandle{
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(5 * time.Minute)},
		{Ticker: "GAZP", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(10 * time.Minute)}, // новый тикер
	}

	calc.Calculate(candles)

	require.Equal(t, int32(1), candles[0].CandleNum)
	require.Equal(t, int32(2), candles[1].CandleNum)
	require.Equal(t, int32(1), candles[2].CandleNum, "сброс при смене тикера")
}

// Тестирует сброс нумерации при смене timeframe:
//   - AC-HAPPY.4: CandleNum сбрасывается в 1 при переходе на новый timeframe
func TestCalculateCandles_ResetOnTimeframeChange(t *testing.T) {
	calc := New()

	now := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	candles := []store.PriceCandle{
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(5 * time.Minute)},
		{Ticker: "SBER", Timeframe: store.Timeframe15m, Date: "2024-01-15", Datetime: now.Add(10 * time.Minute)}, // новый tf
	}

	calc.Calculate(candles)

	require.Equal(t, int32(1), candles[0].CandleNum)
	require.Equal(t, int32(2), candles[1].CandleNum)
	require.Equal(t, int32(1), candles[2].CandleNum, "сброс при смене таймфрейма")
}

// Тестирует комплексный сценарий:
//   - AC-HAPPY.5: каждая уникальная комбинация (ticker, timeframe, date) имеет свою нумерацию
func TestCalculateCandles_Complex(t *testing.T) {
	calc := New()

	now := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	candles := []store.PriceCandle{
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(5 * time.Minute)},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-16", Datetime: now.Add(24 * time.Hour)},
		{Ticker: "SBER", Timeframe: store.Timeframe15m, Date: "2024-01-16", Datetime: now.Add(25 * time.Hour)},
		{Ticker: "GAZP", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(30 * time.Hour)},
		{Ticker: "GAZP", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(35 * time.Hour)},
	}

	calc.Calculate(candles)

	// SBER, 5m, 2024-01-15
	require.Equal(t, int32(1), candles[0].CandleNum)
	require.Equal(t, int32(2), candles[1].CandleNum)
	// SBER, 5m, 2024-01-16 - новый день
	require.Equal(t, int32(1), candles[2].CandleNum)
	// SBER, 15m, 2024-01-16 - новый tf
	require.Equal(t, int32(1), candles[3].CandleNum)
	// GAZP, 5m, 2024-01-15 - новый тикер
	require.Equal(t, int32(1), candles[4].CandleNum)
	require.Equal(t, int32(2), candles[5].CandleNum)
}

// Тестирует пустой слайс:
//   - AC-EDGE.1: не падает, возвращает пустой слайс
func TestCalculateCandles_EmptySlice(t *testing.T) {
	calc := New()

	candles := []store.PriceCandle{}

	calc.Calculate(candles)

	require.Empty(t, candles)
}

// Тестирует одну свечу:
//   - AC-EDGE.2: одна свеча получает номер 1
func TestCalculateCandles_OneCandle(t *testing.T) {
	calc := New()

	now := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	candles := []store.PriceCandle{
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now},
	}

	calc.Calculate(candles)

	require.Equal(t, int32(1), candles[0].CandleNum)
}

// Тестирует обработку пустого ticker:
//   - AC-ERR.1: пустой ticker обрабатывается как отдельная группа
func TestCalculateCandles_EmptyTicker(t *testing.T) {
	calc := New()

	now := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	candles := []store.PriceCandle{
		{Ticker: "", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now},
		{Ticker: "", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(5 * time.Minute)},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(10 * time.Minute)},
	}

	calc.Calculate(candles)

	require.Equal(t, int32(1), candles[0].CandleNum)
	require.Equal(t, int32(2), candles[1].CandleNum)
	require.Equal(t, int32(1), candles[2].CandleNum, "сброс при смене тикера")
}

// Тестирует обработку пустого timeframe:
//   - AC-ERR.2: пустой timeframe обрабатывается как отдельная группа
func TestCalculateCandles_EmptyTimeframe(t *testing.T) {
	calc := New()

	now := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	candles := []store.PriceCandle{
		{Ticker: "SBER", Timeframe: "", Date: "2024-01-15", Datetime: now},
		{Ticker: "SBER", Timeframe: "", Date: "2024-01-15", Datetime: now.Add(5 * time.Minute)},
		{Ticker: "SBER", Timeframe: store.Timeframe5m, Date: "2024-01-15", Datetime: now.Add(10 * time.Minute)},
	}

	calc.Calculate(candles)

	require.Equal(t, int32(1), candles[0].CandleNum)
	require.Equal(t, int32(2), candles[1].CandleNum)
	require.Equal(t, int32(1), candles[2].CandleNum, "сброс при смене таймфрейма")
}