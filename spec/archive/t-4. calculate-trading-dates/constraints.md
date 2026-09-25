# Ограничения: Расчет торговых дней (t-4)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Хранение данных → .claude/skills/domain/store.md

## Специфика задачи

### Структура (новые/изменяемые файлы)
- **ОБЯЗАН**: `migrations/YYYYMMDDHHMMSS_trading_dates_string_date.sql` — миграция для добавления колонки string_date VARCHAR(10) → AC-HAPPY.4
- **ОБЯЗАН**: `internal/store/trading_date_store.go` — реализация методов AddTradingDates, GetTradingDates → AC-HAPPY.1-4
- **ОБЯЗАН**: `internal/trading_dates/calculator.go` — компонент Calculator с методом Calculate() → AC-HAPPY.1, AC-HAPPY.3
- **ОБЯЗАН**: `internal/trading_dates/calculator_test.go` — юнит тесты для Calculator с моками store
- **НЕ ДОЛЖЕН**: Использовать моки для БД в интеграционных тестах store — только реальная БД

### Компоненты
- **ОБЯЗАН**: Метод `AddTradingDates(ctx context.Context, dates []time.Time) error` — сохранение дат с INSERT ON CONFLICT DO NOTHING → AC-HAPPY.1, AC-HAPPY.3, AC-HAPPY.4
- **ОБЯЗАН**: Метод `GetTradingDates(ctx context.Context) (*TradingDates, error)` — возвращает структуру с DatesList (отсортированный []time.Time) и DatesMap (map[time.Time]struct{} для O(1) поиска) → AC-HAPPY.2
- **ОБЯЗАН**: Компонент `Calculator` в пакете `internal/trading_dates` с методом `Calculate(ctx context.Context) error` — извлечение уникальных дат из price_candles (Timeframe1m = "1m", из datetime), добавление только новых → AC-HAPPY.1, AC-HAPPY.3

### Тестирование
- **ОБЯЗАН**: Юнит тесты для Calculator с моками store → AC-HAPPY.1, AC-HAPPY.3, AC-EDGE.1-3
- **ОБЯЗАН**: Интеграционные тесты для store с реальной БД → AC-HAPPY.1-4, AC-EDGE.1-3, AC-ERR.1-2

### Производительность
- **ОБЯЗАН**: SQL запрос с DISTINCT для извлечения дат из price_candles → AC-HAPPY.1
- **ОБЯЗАН**: Batch insert (много VALUES в одном INSERT) для сохранения дат → AC-HAPPY.1

### Архитектура
- **ОБЯЗАН**: Компонент Calculator в отдельном пакете internal/trading_dates с публичным методом Calculate()

## Область изменений
Создать:
- `migrations/` — миграция для string_date
- `internal/trading_dates/calculator.go` — компонент Calculator
- `internal/trading_dates/calculator_test.go` — юнит тесты

Изменить:
- `internal/store/trading_date_store.go` — реализация методов

Не трогать:
- Структуру таблицы price_candles
- cmd/ — команда будет в отдельной задаче