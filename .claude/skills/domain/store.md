# Domain skill: Хранение данных (store)
_Для AI-агента. Обновлено: 2026-04-08_

## Суть домена
Работа с PostgreSQL: сохранение и получение цен акций, фьючерсов, momentum-данных.

## Ключевые сущности

### Price1m (сырые цены)
- `Ticker` (string): тикер
- `Datetime` (time.Time): время
- `Open, Close, High, Low` (float64): цены
- `Vol` (int64): объём
- `Liquidity` (float64): ликвидность

### PriceCandle (свечи)
- `Timeframe` (Timeframe): 1m, 1h, 1d
- `Ticker`, `Datetime`, `Date`, `Open`, `High`, `Low`, `Close`, `Vol`, `Liquidity`

### MomentumKoefs
- `Ticker`, `Date`
- `SMA5to50, SMA10to100, SMA20to200` (float64): коэффициенты SMA
- `KoefSma5ToSma20` (float64)

### MomentumPrice
- Множественные периоды: 7d, 14d, 30d, 90d, 180d
- Поля: OpeningDate, OpenPrice, ClosePrice, Profit

### Securities
- `ID`, `TradeCode`, `ISIN`, `FullName`, и др.

## Жизненный цикл
Данные добавляются один раз, never update. Запросы с фильтрацией по ticker, дате, timeframe.

## Интерфейсы
Repository-методы на структуре Store:
```go
func (s *Store) GetMomentumKoefs(ctx context.Context, ticker string) ([]*MomentumKoefs, error)
func (s *Store) GetDailyPricesForTicker(ctx context.Context, ticker string) ([]*Price1m, error)
func (s *Store) SaveMomentumPrices(ctx context.Context, momentumPrices []*MomentumPrice) error
```

## Где живёт код
- Сущности: internal/store/struct.go, store.go
- Repository: internal/store/*.go
- Тесты: internal/store/price_candle_store_test.go

## Грабли
- Bulk insert с динамическим количеством параметров — считать правильно ($1, $2...)
- Удалять в правильном порядке (child → parent) из-за FK