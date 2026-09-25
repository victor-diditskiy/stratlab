# Ограничения: Компонент формирования отчетов по сделкам (t-13)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

- **ОБЯЗАН:** `internal/trading_system/report/generator.go` — генератор отчётов, создаёт файлы → AC-HAPPY.1, AC-HAPPY.2, AC-HAPPY.3, AC-HAPPY.4
- **ОБЯЗАН:** `internal/trading_system/report/stats.go` — функции расчёта показателей (чистые функции) → AC-HAPPY.5, AC-HAPPY.6, AC-HAPPY.7, AC-HAPPY.8
- **ОБЯЗАН:** `internal/trading_system/report/stats_test.go` — юнит-тесты функций расчёта → AC-HAPPY.*, AC-EDGE.*, AC-ERR.*
- **ОБЯЗАН:** `.claude/skills/domain/reports.md` — доменный скилл для отчётов → требование 5
- **НЕ ДОЛЖЕН:** Использовать моки для tradingDatesStore — только реальные данные или тестовые фикстуры

### Компоненты

- **ОБЯЗАН:** `ReportGenerator` — структура с методом `Generate(ctx, deals, config, tsName, datetime) error`
- **ОБЯЗАН:** `StatsCalculator` — структура с методами расчёта показателей (чистые функции, без side effects)
- **ОБЯЗАН:** Функции для расчёта equity curve, stddev, средних значений, последовательностей подряд

### Тестирование

- **ОБЯЗАН:** Юнит-тесты для `stats.go` с различными входными данными → AC-EDGE.1-9, AC-ERR.1
- **ОБЯЗАН:** Тесты на граничные случаи: 0 сделок, 1 сделка, все прибыльные, все убыточные
- **ОБЯЗАН:** Тесты на деление на ноль: коэф. выигрыша, профит фактор, фактор восстановления

## Область изменений

### Создать
- `internal/trading_system/report/generator.go`
- `internal/trading_system/report/stats.go`
- `internal/trading_system/report/stats_test.go`
- `.claude/skills/domain/reports.md`

### Изменить
- `internal/trading_system/trading_system.go` — добавить RiskFreeRate (уже сделано)
- `internal/trading_system/ts_config.go` — добавить RiskFreeRate (уже сделано)

### Не трогать
- `internal/trading_system/deals/deal.go` — структура Deal уже есть
- `internal/store/trading_dates_store.go` — используется по интерфейсу