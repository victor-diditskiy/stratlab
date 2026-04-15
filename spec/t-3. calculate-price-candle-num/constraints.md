# Ограничения: Расчет внутридневного номера свечи (t-3)

## Базис (из skills, не переопределяется)

- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

- **ОБЯЗАН**: `internal/price/candle_num_calculator/calculator.go` — компонент расчета номеров свечей → AC-HAPPY.1-5, AC-EDGE.1-2, AC-ERR.1-2
- **ОБЯЗАН**: `migrations/` — миграция для добавления колонки candle_num → FR-8, FR-7
- **ИЗМЕНИТЬ**: `internal/store/struct.go` — добавить поле CandleNum в PriceCandle → FR-1

### Контракт

- **NFR-1**: Входные данные ожидаются отсортированными по datetime. При нарушении (неотсортированные данные) — поведение не определено (результат может быть некорректным).

### Компоненты

```go
// Calculator рассчитывает номера свечей внутри дня
type Calculator interface {
    Calculate(candles []PriceCandle) // модифицирует слайс на месте
}
```

### Тестирование

- **ОБЯЗАН**: Unit-тесты для компонента Calculator → AC-HAPPY.1-5, AC-EDGE.1-3, AC-ERR.1-2

## Область изменений

- **Создать**: `internal/price/candle_num_calculator/calculator.go`, `migrations/YYYYMMDDHHMMSS_add_candle_num_to_price_candles.sql`
- **Изменить**: `internal/store/struct.go`
- **Не трогать**: Другие store-компоненты — задача не затрагивает хранилище, только добавляет поле