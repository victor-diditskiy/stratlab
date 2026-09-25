# План: создание виртуальных инструментов для склеенных фьючерсов

## Контекст

Нужно модифицировать `cmd/moex/export_contecanated_futures_history/main.go` чтобы:
1. Создавать виртуальные инструменты в БД вместо экспорта в файлы
2. Отмечать их флагом `virtual=true`
3. Сохранять склеенные цены в `raw_prices_1m`
4. Рассчитывать агрегированные таймфреймы (5m, 15m, 1h, 1d)

## Что нужно сделать

### 1. Миграция: добавить поле `virtual` в securities

**Файл:** `migrations/YYYYMMDDHHMMSS_add_virtual_to_securities.sql`
```sql
ALTER TABLE securities ADD COLUMN virtual BOOLEAN DEFAULT false;
CREATE INDEX idx_securities_virtual ON securities(virtual);
```

### 2. Обновить Go-модель Security

**Файл:** `internal/store/securities.go`
- Добавить поле `Virtual bool` в структуру `Security`

### 3. Добавить метод создания/обновления Security в store

**Файл:** `internal/store/securities.go` или новый файл
- Метод `UpsertSecurity(ctx, *Security) error` — INSERT или UPDATE с ON CONFLICT

### 4. Создать компонент для склеивания цен

**Файл:** `internal/price/gluer/gluer.go` — новый пакет

Реализовать логику склеивания фьючерсов:
- Вход: слайс цен от разных фьючерсов одного типа
- Выход: единый отсортированный слайс цен

Это позволит переиспользовать логику в main.go и других местах.

### 5. Изменить логику в main.go

**Файл:** `cmd/moex/export_contecanated_futures_history/main.go`

Импортировать `internal/price/gluer` и использовать для:
1. Создать виртуальный Security с trade_code = `{instrumentType}_UNION`, virtual=true
2. Сохранить склеенные цены в `raw_prices_1m` (нужен метод в price_1m store)
3. Рассчитать и сохранить свечи для таймфреймов 5m, 15m, 1h, 1d

### 6. Реализовать агрегацию таймфреймов

**Файл:** `internal/price/aggregator/aggregator.go` — новый пакет

Нужен метод для расчёта OHLCV из минутных данных:
- `Aggregate(ctx, ticker string, timeframe Timeframe, prices []Price1m) []PriceCandle`

**Таймфреймы:** 5m, 15m, 1h, 1d

### 7. Поддержка в price_1m store

**Файл:** `internal/store/price_1m.go`
- Добавить метод `SavePrices(ctx, ticker string, prices []Price1m) error` для bulk insert

## Критические файлы

- `internal/price/gluer/gluer.go` — компонент склеивания цен
- `internal/price/aggregator/aggregator.go` — компонент агрегации таймфреймов
- `internal/store/securities.go` — модель + метод Upsert
- `internal/store/price_1m.go` — сохранение цен
- `internal/store/price_candle.go` — хранение свечей
- `cmd/moex/export_contecanated_futures_history/main.go` — основная логика

## Верификация

1. Запустить скрипт, проверить что создаётся Security с suffix `_UNION` и virtual=true
2. Проверить наличие данных в `raw_prices_1m` для нового тикера
3. Проверить наличие данных в `price_candles` для всех таймфреймов