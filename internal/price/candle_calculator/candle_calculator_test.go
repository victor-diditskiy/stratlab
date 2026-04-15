package candle_calculator

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Тестирует обработку ошибок и граничные случаи:
//   - AC-ERR.1: при передаче nil вместо среза цен возвращается ошибка ErrNilInput
//   - AC-ERR.2: при неверном timeframe на входе (не 1m) возвращается ошибка ErrInvalidInputTF
//   - AC-ERR.3: при неподдерживаемом timeframe на выходе возвращается ошибка ErrUnsupportedTF
//   - AC-EDGE.3: при передаче пустого среза возвращается пустой срез без ошибки
//   - AC-HAPPY.5: входные данные автоматически сортируются по полю Datetime
func TestCalculateCandlesForTimeframe_Errors(t *testing.T) {
	ctx := context.Background()

	t.Run("AC-ERR.1: nil input returns error", func(t *testing.T) {
		_, err := CalculateCandlesForTimeframe(ctx, nil, store.Timeframe5m)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrNilInput)
	})

	t.Run("AC-ERR.2: invalid input timeframe returns error", func(t *testing.T) {
		prices := []store.PriceCandle{
			{Timeframe: store.Timeframe5m, Ticker: "AAPL"},
		}
		_, err := CalculateCandlesForTimeframe(ctx, prices, store.Timeframe15m)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrInvalidInputTF)
	})

	t.Run("AC-ERR.3: unsupported output timeframe returns error", func(t *testing.T) {
		prices := []store.PriceCandle{
			{Timeframe: store.Timeframe1m, Ticker: "AAPL"},
		}
		_, err := CalculateCandlesForTimeframe(ctx, prices, store.Timeframe1m)
		require.Error(t, err)
		require.ErrorIs(t, err, ErrUnsupportedTF)
	})

	t.Run("AC-EDGE.3: empty slice returns empty slice without error", func(t *testing.T) {
		result, err := CalculateCandlesForTimeframe(ctx, []store.PriceCandle{}, store.Timeframe5m)
		require.NoError(t, err)
		require.Empty(t, result)
	})

	t.Run("AC-HAPPY.5: output candles are sorted by Datetime", func(t *testing.T) {
		// Use fixed time aligned to 5-minute boundary for predictable results
		now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
		// Input in random order: minute 10, then 0, then 5
		prices := []store.PriceCandle{
			{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(10 * time.Minute), Open: 100, High: 105, Low: 99, Close: 103},
			{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now, Open: 90, High: 95, Low: 89, Close: 92},
			{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(5 * time.Minute), Open: 95, High: 100, Low: 94, Close: 98},
		}

		candles, err := CalculateCandlesForTimeframe(ctx, prices, store.Timeframe5m)
		require.NoError(t, err)

		// Verify output candles are sorted by Datetime (ascending)
		for i := 1; i < len(candles); i++ {
			require.False(t, candles[i].Datetime.Before(candles[i-1].Datetime),
				"candles are not sorted: candle[%d] datetime %v is before candle[%d] datetime %v",
				i-1, candles[i-1].Datetime, i, candles[i].Datetime)
		}

		// First candle should be from minute 0 (earliest aligned period)
		require.Equal(t, now, candles[0].Datetime, "first candle should be at %v", now)

		// Original slice should remain unchanged
		require.Equal(t, now.Add(10 * time.Minute), prices[0].Datetime, "original slice was modified, but should not be")
	})
}

// Тестирует основной сценарий (happy path) для всех поддерживаемых таймфреймов:
//   - AC-HAPPY.1: расчет 5-минутных свечей (5m) — каждая свеча покрывает 5 минут
//   - AC-HAPPY.2: расчет 15-минутных свечей (15m) — каждая свеча покрывает 15 минут
//   - AC-HAPPY.3: расчет часовых свечей (1h) — каждая свеча покрывает 1 час
//
// Проверяет:
//   - Правильность расчета OHLC: Open=цена первой минуты, High=макс, Low=мин, Close=цена последней минуты
//   - Агрегацию Vol: сумма Vol всех минут в периоде
//   - Агрегацию Liquidity: сумма (Close * Vol) всех минут в периоде
//   - Корректность временных границ свечей
func TestCalculateCandlesForTimeframe_AllTimeframes_5Candles(t *testing.T) {
	tests := []struct {
		name        string
		tf          store.Timeframe
		minutesPer  int
	}{
		{"5m: 5 candles", store.Timeframe5m, 5},
		{"15m: 5 candles", store.Timeframe15m, 15},
		{"1h: 5 candles", store.Timeframe1h, 60},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			// Use fixed time aligned to each timeframe boundary
			now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

			minuteCount := tt.minutesPer * 5
			prices := make([]store.PriceCandle, minuteCount)
			for i := 0; i < minuteCount; i++ {
				prices[i] = store.PriceCandle{
					Timeframe: store.Timeframe1m,
					Ticker:    "AAPL",
					Datetime:  now.Add(time.Duration(i) * time.Minute),
					Open:      100 + float64(i),
					High:      105 + float64(i),
					Low:       99 + float64(i),
					Close:     103 + float64(i),
					Vol:       int64(1000 + i),
				}
			}

			candles, err := CalculateCandlesForTimeframe(ctx, prices, tt.tf)
			require.NoError(t, err)
			require.Equal(t, 5, len(candles), "expected 5 candles")

			for candleIdx := 0; candleIdx < 5; candleIdx++ {
				c := candles[candleIdx]
				startMinute := candleIdx * tt.minutesPer
				endMinute := startMinute + tt.minutesPer - 1

				expectedOpen := 100 + float64(startMinute)
				require.Equal(t, expectedOpen, c.Open, "candle %d: Open", candleIdx+1)

				expectedClose := 103 + float64(endMinute)
				require.Equal(t, expectedClose, c.Close, "candle %d: Close", candleIdx+1)

				expectedHigh := 105 + float64(endMinute)
				require.Equal(t, expectedHigh, c.High, "candle %d: High", candleIdx+1)

				expectedLow := 99 + float64(startMinute)
				require.Equal(t, expectedLow, c.Low, "candle %d: Low", candleIdx+1)

				var expectedVol int64
				var expectedLiquidity float64
				for i := startMinute; i <= endMinute; i++ {
					expectedVol += int64(1000 + i)
					expectedLiquidity += (103 + float64(i)) * float64(1000+i)
				}
				require.Equal(t, expectedVol, c.Vol, "candle %d: Vol", candleIdx+1)
				require.Equal(t, expectedLiquidity, c.Liquidity, "candle %d: Liquidity", candleIdx+1)

				require.Equal(t, tt.tf, c.Timeframe, "candle %d: timeframe", candleIdx+1)
				require.Equal(t, "AAPL", c.Ticker, "candle %d: ticker", candleIdx+1)
			}
		})
	}
}

// Тестирует агрегацию полей Vol и Liquidity:
//   - AC-HAPPY.6: Vol = сумма Vol всех минутных свечей в периоде
//   - AC-HAPPY.6: Liquidity = сумма (Close * Vol) всех минутных свечей в периоде
//
// Проверяет, что при объединении минутных свечей в 5-минутные:
//   - Vol правильно суммируется
//   - Liquidity правильно суммируется с учетом цены закрытия каждой минуты
func TestCalculateCandlesForTimeframe_VolAndLiquidity(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

	prices := []store.PriceCandle{
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now, Open: 100, High: 105, Low: 99, Close: 103, Vol: 1000},
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(1 * time.Minute), Open: 103, High: 107, Low: 102, Close: 105, Vol: 2000},
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(2 * time.Minute), Open: 105, High: 108, Low: 104, Close: 106, Vol: 3000},
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(3 * time.Minute), Open: 106, High: 110, Low: 105, Close: 108, Vol: 4000},
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(4 * time.Minute), Open: 108, High: 112, Low: 107, Close: 110, Vol: 5000},
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(5 * time.Minute), Open: 110, High: 115, Low: 109, Close: 114, Vol: 6000},
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(6 * time.Minute), Open: 114, High: 116, Low: 113, Close: 115, Vol: 7000},
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(7 * time.Minute), Open: 115, High: 118, Low: 114, Close: 117, Vol: 8000},
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(8 * time.Minute), Open: 117, High: 120, Low: 116, Close: 119, Vol: 9000},
		{Timeframe: store.Timeframe1m, Ticker: "AAPL", Datetime: now.Add(9 * time.Minute), Open: 119, High: 122, Low: 118, Close: 121, Vol: 10000},
	}

	candles, err := CalculateCandlesForTimeframe(ctx, prices, store.Timeframe5m)
	require.NoError(t, err)
	require.Equal(t, 2, len(candles))

	c1 := candles[0]
	require.Equal(t, int64(15000), c1.Vol, "candle 1: Vol")
	expectedLiquidity1 := 103*1000 + 105*2000 + 106*3000 + 108*4000 + 110*5000
	require.Equal(t, float64(expectedLiquidity1), c1.Liquidity, "candle 1: Liquidity")

	c2 := candles[1]
	require.Equal(t, int64(40000), c2.Vol, "candle 2: Vol")
	expectedLiquidity2 := 114*6000 + 115*7000 + 117*8000 + 119*9000 + 121*10000
	require.Equal(t, float64(expectedLiquidity2), c2.Liquidity, "candle 2: Liquidity")
}

// Тестирует обработку неполного последнего периода:
//   - AC-EDGE.1: когда данных меньше, чем интервал свечи, создается свеча из того, что есть
//
// Создает 13 минутных свечей и запрашивает 5-минутные.
// Ожидается 3 свечи: две полные (0-4 и 5-9 минуты) и одна неполная (10-12 минуты).
func TestCalculateCandlesForTimeframe_IncompleteLastPeriod(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

	prices := make([]store.PriceCandle, 13)
	for i := 0; i < 13; i++ {
		prices[i] = store.PriceCandle{
			Timeframe: store.Timeframe1m,
			Ticker:    "AAPL",
			Datetime:  now.Add(time.Duration(i) * time.Minute),
			Open:      100 + float64(i),
			High:      105 + float64(i),
			Low:       99 + float64(i),
			Close:     103 + float64(i),
			Vol:       int64(1000 + i),
		}
	}

	candles, err := CalculateCandlesForTimeframe(ctx, prices, store.Timeframe5m)
	require.NoError(t, err)
	require.Equal(t, 3, len(candles), "expected 3 candles (2 complete + 1 incomplete)")

	c3 := candles[2]
	require.Equal(t, float64(110), c3.Open, "incomplete candle: Open")
	require.Equal(t, float64(115), c3.Close, "incomplete candle: Close")
}

// Тестирует обработку гэпов (пропусков) в данных:
//   - AC-EDGE.2: при наличии пропусков в минутных данных, периоды без данных пропускаются
//
// Создает данные: минуты 0-9, затем пропуск (10-14), затем минуты 15-24.
// Ожидается 3 свечи: на 0, 15 и 20 минутах. Свеча на период 10:05-10:10 НЕ создается.
func TestCalculateCandlesForTimeframe_GapsSkipped(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

	prices := make([]store.PriceCandle, 0, 20)
	for i := 0; i < 10; i++ {
		prices = append(prices, store.PriceCandle{
			Timeframe: store.Timeframe1m,
			Ticker:    "AAPL",
			Datetime:  now.Add(time.Duration(i) * time.Minute),
			Open:      100 + float64(i),
			High:      105 + float64(i),
			Low:       99 + float64(i),
			Close:     103 + float64(i),
			Vol:       1000,
		})
	}
	for i := 15; i < 25; i++ {
		prices = append(prices, store.PriceCandle{
			Timeframe: store.Timeframe1m,
			Ticker:    "AAPL",
			Datetime:  now.Add(time.Duration(i) * time.Minute),
			Open:      100 + float64(i),
			High:      105 + float64(i),
			Low:       99 + float64(i),
			Close:     103 + float64(i),
			Vol:       1000,
		})
	}

	candles, err := CalculateCandlesForTimeframe(ctx, prices, store.Timeframe5m)
	require.NoError(t, err)
	require.Equal(t, 3, len(candles), "expected 3 candles (gap between 10:05 and 10:15 is skipped)")

	require.Equal(t, 0, candles[0].Datetime.Minute(), "first candle should start at minute 0")
	// Gap between 10:05-10:14 - no candle for this period (AC-EDGE.2)
	require.Equal(t, 15, candles[1].Datetime.Minute(), "second candle should start at minute 15 (gap is skipped)")
	require.Equal(t, 20, candles[2].Datetime.Minute(), "third candle should start at minute 20")
}

// Тестирует расчет дневных свечей:
//   - AC-HAPPY.4: расчет 1-дневных свечей (1d)
//   - Дата в формате "2006-01-02T15:04:05Z07:00" (используется время первой свечи дня 00:00:00)
//
// Проверяет:
//   - Правильность расчета OHLC для дневных свечей
//   - Агрегацию Vol за полный торговый день
//   - Агрегацию Liquidity за полный торговый день
//   - Формирование Date по первой минуте дня
func TestCalculateCandlesForTimeframe_1d(t *testing.T) {
	ctx := context.Background()

	now := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	minutesPerDay := 1440
	dayCount := 3
	totalMinutes := minutesPerDay * dayCount

	prices := make([]store.PriceCandle, totalMinutes)
	for i := 0; i < totalMinutes; i++ {
		prices[i] = store.PriceCandle{
			Timeframe: store.Timeframe1m,
			Ticker:    "AAPL",
			Datetime:  now.Add(time.Duration(i) * time.Minute),
			Open:      100 + float64(i%60),
			High:      105 + float64(i%60),
			Low:       99 + float64(i%60),
			Close:     103 + float64(i%60),
			Vol:       int64(1000 + i),
		}
	}

	candles, err := CalculateCandlesForTimeframe(ctx, prices, store.Timeframe1d)
	require.NoError(t, err)
	require.Equal(t, dayCount, len(candles))

	for dayIdx := 0; dayIdx < dayCount; dayIdx++ {
		c := candles[dayIdx]
		dayStart := dayIdx * minutesPerDay
		dayEnd := dayStart + minutesPerDay - 1

		expectedDate := now.Add(time.Duration(dayStart) * time.Minute).Format("2006-01-02T15:04:05Z07:00")
		require.Equal(t, expectedDate, c.Date, "day %d: Date", dayIdx+1)

		expectedOpen := 100 + float64(dayStart%60)
		require.Equal(t, expectedOpen, c.Open, "day %d: Open", dayIdx+1)

		expectedClose := 103 + float64(dayEnd%60)
		require.Equal(t, expectedClose, c.Close, "day %d: Close", dayIdx+1)

		expectedHigh := 105 + float64(dayEnd%60)
		require.Equal(t, expectedHigh, c.High, "day %d: High", dayIdx+1)

		expectedLow := 99 + float64(dayStart%60)
		require.Equal(t, expectedLow, c.Low, "day %d: Low", dayIdx+1)

		// Calculate expected Vol and Liquidity for this day
		var expectedVol int64
		var expectedLiquidity float64
		for i := dayStart; i <= dayEnd; i++ {
			vol := int64(1000 + i)
			close := 103 + float64(i%60)
			expectedVol += vol
			expectedLiquidity += close * float64(vol)
		}
		require.Equal(t, expectedVol, c.Vol, "day %d: Vol", dayIdx+1)
		require.Equal(t, expectedLiquidity, c.Liquidity, "day %d: Liquidity", dayIdx+1)

		require.Equal(t, store.Timeframe1d, c.Timeframe, "day %d: timeframe", dayIdx+1)
		require.Equal(t, "AAPL", c.Ticker, "day %d: ticker", dayIdx+1)
	}

	for i := 1; i < len(candles); i++ {
		require.False(t, candles[i].Datetime.Before(candles[i-1].Datetime),
			"candles are not sorted: day %d datetime %v is before day %d datetime %v",
			i, candles[i].Datetime, i-1, candles[i-1].Datetime)
	}
}