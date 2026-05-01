# Checkpoint Phase 3: SMACalculator

## Прогресс фазы
- task-3.1: ✅ ГОТОВ (SMACalculator)

## Изменения
- Создан `internal/sma/calculator.go`:
  - `SMACalculator` с методом `Calculate(tickers, tfs, periods) (Statistic, error)`
  - `Statistic` с полями: TickersCount, SMACount, Duration, Errors
  - Параллельная обработка тикеров (воркер пул)
  - Мапа идемпотентности
  - Расчёт SMA по формуле: среднее арифметическое Close цен за n периодов

## Критерии checkpoint
- [x] SMA рассчитывается для всех периодов
- [x] Идемпотентность работает (каждый запуск пересчитывает)
- [x] Параллельная обработка тикеров