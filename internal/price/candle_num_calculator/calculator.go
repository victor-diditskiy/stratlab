package candle_num_calculator

import "github.com/victor-diditskiy/finam-downloader/internal/store"

// CandleNumCalculator рассчитывает номера свечей внутри дня
type CandleNumCalculator interface {
	Calculate(candles []store.PriceCandle)
}

// calculator реализует интерфейс CandleNumCalculator
type calculator struct{}

// New создает новый экземпляр calculator
func New() CandleNumCalculator {
	return &calculator{}
}

// Calculate присваивает порядковый номер каждой свече внутри дня
// Группировка по: ticker, timeframe, date
// Нумерация начинается с 1 для каждой группы
func (c *calculator) Calculate(candles []store.PriceCandle) {
	if len(candles) == 0 {
		return
	}

	// Группа определяется как уникальная комбинация ticker + timeframe + date
	var currentTicker string
	var currentTimeframe store.Timeframe
	var currentDate string
	candleNum := int32(1)

	for i := range candles {
		// Проверяем, началась ли новая группа
		if i > 0 && (candles[i].Ticker != currentTicker ||
			candles[i].Timeframe != currentTimeframe ||
			candles[i].Date != currentDate) {
			// Новая группа - сбрасываем номер
			candleNum = 1
		}

		// Присваиваем номер текущей свече
		candles[i].CandleNum = candleNum

		// Обновляем текущую группу
		currentTicker = candles[i].Ticker
		currentTimeframe = candles[i].Timeframe
		currentDate = candles[i].Date

		// Увеличиваем номер для следующей свечи
		candleNum++
	}
}