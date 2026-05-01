# Domain skill: SMA (Simple Moving Average)
_Для AI-агента. Обновлено: 2026-04-26_

## Суть домена
Расчёт Simple Moving Average (SMA) — простого скользящего среднего по ценам закрытия. Используется для технического анализа и как основа для momentum стратегии.

## Ключевые сущности

### Period
```go
type Period int
var DefaultPeriods = []Period{5, 10, 20, 50, 100, 200}
```

### Sma
- TickerID: код тикера (SBER, GAZP, LKOH)
- Timeframe: временной интервал (только "1d" для SMA)
- Period: период SMA (5, 10, 20, 50, 100, 200)
- Value: рассчитанное значение SMA
- Date: дата расчёта
- CreatedAt: время создания записи

### Statistic
- TickersCount: кол-во обработанных тикеров
- SMACount: кол-во рассчитанных SMA
- Duration: время выполнения
- Errors: список ошибок по тикерам

## Формула
```
SMA(n) = (Close[1] + Close[2] + ... + Close[n]) / n
```
Где n — период SMA, Close[i] — цена закрытия i-й предшествующей свечи.

## Идемпотентность
- При запуске загружаются все существующие SMA из БД
- Мапа идемпотентности: ключ = "{date}-{timeframe}-{period}"
- При расчёте пропускаются даты, уже существующие в БД
- UPSERT: INSERT ... ON CONFLICT DO NOTHING

## Usecase-ы
| Usecase | Что делает | Ограничение |
|---------|-----------|-------------|
| Calculate | Расчёт SMA для списка тикеров | Требует цены в price_candles |
| GetSMAByTicker | Получение всех SMA для тикера | Для идемпотентности |
| GetSMAByFilter | Получение SMA с фильтром по периодам | Если periods пустой — все SMA |
| SaveBatch | Сохранение батчами по 8000 | UPSERT |

## Где живёт код
- Calculator: internal/sma/calculator.go
- Store: internal/store/sma_store.go
- Структуры: internal/store/struct.go
- Консоль: internal/console/matador/sma_screen.go
- Миграция: migrations/20260426090809_sma_table.sql

## Грабли
- Периоды отсчитываются от 0: для периода 5 нужно 5 предшествующих цен
- Первые N-1 дат пропускаются (недостаточно данных)
- Сохранение батчами по 8000 (PostgreSQL макс. 65535 параметров)
- Тикер без цен в price_candles пропускается без ошибки