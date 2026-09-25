# Ограничения: Персистентное сохранение сделок (t-16)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/store/execution.go` — CRUD для TradingSystemExecution → AC-HAPPY.1, AC-HAPPY.3, AC-ERR.1
- ОБЯЗАН: `internal/store/deal.go` — CRUD для Deal → AC-HAPPY.2, AC-HAPPY.4
- НЕ ДОЛЖЕН: `internal/trading_system/deals/` — не изменять существующие файлы сделок

### Компоненты
- ОБЯЗАН: `ExecutionRepository` (методы на Store) → AC-HAPPY.1
- ОБЯЗАН: `DealRepository` (методы на Store) → AC-HAPPY.2
- ОБЯЗАН: Метод `WithExecutionID(id string)` в DealFactory → AC-HAPPY.2
- ОБЯЗАН: Генерация idempotency_key через `GenerateKey()` метод на конфигах ТС

### Тестирование
- ОБЯЗАН: Интеграционные тесты с реальной БД → AC-HAPPY.1, AC-HAPPY.2, AC-HAPPY.3, AC-ERR.1
- ОБЯЗАН: Unit-тест генерации idempotency_key → AC-EDGE.2

## Область изменений
Создать:
- internal/store/execution.go
- internal/store/execution_test.go
- internal/store/deal.go
- internal/store/deal_test.go

Изменить:
- internal/trading_system/deals/deal_factory.go — добавить WithExecutionID
- internal/trading_system/momentum.go — добавить сохранение сделок
- internal/trading_system/div_farming.go — добавить сохранение сделок
- internal/trading_system/simple_ts.go — добавить сохранение сделок
- config/trading_systems/*.yaml — добавить idempotency_key в конфиги (опционально)

Не трогать:
- internal/store/price_candle.go — не связано с задачей
- internal/trading_system/report/* — отчёты уже работают