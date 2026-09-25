# Требования: Компонент расчета внутридневного номера свечи

## Функциональные требования

1. **FR-1**: Добавить поле `CandleNum` типа `int32` в структуру `PriceCandle`
2. **FR-2**: Компонент принимает на вход `[]PriceCandle` и модифицирует их на месте
3. **FR-3**: Рассчитывать порядковый номер свечи внутри дня для каждой свечи
4. **FR-4**: Нумерация начинается с 1 для каждой группы (ticker, timeframe, date)
5. **FR-5**: Группировка по: ticker, timeframe, date
6. **FR-6**: Работа в памяти (без обращения к БД для расчета)
7. **FR-7**: Создать индекс `idx_price_candles_ticker_timeframe_candle_num`
8. **FR-8**: Создать миграцию для добавления колонки `candle_num` в таблицу `price_candles`

## Нефункциональные требования

1. **NFR-1**: Входные данные ожидаются отсортированными по datetime
2. **NFR-2**: Обработка ошибок с понятными сообщениями

## Интерфейсы

```go
// CandleNumCalculator рассчитывает номера свечей внутри дня
type CandleNumCalculator interface {
    Calculate(candles []PriceCandle) // модифицирует слайс на месте
}
```

## Ожидаемое поведение

```go
// Пример использования
candles := []PriceCandle{
    {Ticker: "SBER", Timeframe: "5m", Date: "2024-01-15", Datetime: ...}, // 1
    {Ticker: "SBER", Timeframe: "5m", Date: "2024-01-15", Datetime: ...}, // 2
    {Ticker: "SBER", Timeframe: "5m", Date: "2024-01-15", Datetime: ...}, // 3
    {Ticker: "SBER", Timeframe: "5m", Date: "2024-01-16", Datetime: ...}, // 1 (новый день)
}

calculator.Calculate(candles)
// candles[0].CandleNum = 1
// candles[1].CandleNum = 2
// candles[2].CandleNum = 3
// candles[3].CandleNum = 1
```