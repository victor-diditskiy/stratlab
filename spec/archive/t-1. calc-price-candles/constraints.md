# Ограничения: Компонент расчета ценовых свечей для таймфреймов (t-1)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/price/candle_calculator/candle_calculator.go` — основная функция CalculateCandlesForTimeframe → AC-HAPPY.1-6, AC-EDGE.1-3, AC-ERR.1-3
- ОБЯЗАН: `internal/price/candle_calculator/candle_calculator_test.go` — unit тесты → все AC
- НЕ ДОЛЖЕН: сохранять данные в БД — только возвращает данные вызывающему коду

### Компоненты
- Функция: `CalculateCandlesForTimeframe(ctx context.Context, prices []store.PriceCandle, tf store.Timeframe) ([]store.PriceCandle, error)`
- Константы ошибок: использовать sentinel errors через pkg/errors
- Поддерживаемые таймфреймы: Timeframe5m, Timeframe15m, Timeframe1h, Timeframe1d
- Примечание: Timeframe1m в коде = "1s" (не "1m")

### Тестирование
- Unit тесты без зависимостей (БД не требуется)
- Тестировать все 4 таймфрейма
- Тестировать ошибки: nil, неверный tf, пустой срез

## Область изменений
Создать:
- `internal/price/candle_calculator/candle_calculator.go`
- `internal/price/candle_calculator/candle_calculator_test.go`

Изменить: нет

Не трогать: существующие файлы в internal/price/ — не связаны с задачей