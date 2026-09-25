# Checkpoint Phase 2: SMAStore

## Прогресс фазы
- task-2.1: ✅ ГОТОВ (SMAStore)

## Изменения
- Создан `internal/store/sma_store.go` с методами:
  - `SaveBatch` — сохранение батчами по 10000 с UPSERT
  - `GetPricesByTicker` — получение дневных цен
  - `GetLastDate` — получение последней даты для идемпотентности
  - `GetAllTickers` — получение всех тикеров

## Критерии checkpoint
- [x] SaveBatch сохраняет батчами по 10000
- [x] GetPricesByTicker возвращает цены тикера