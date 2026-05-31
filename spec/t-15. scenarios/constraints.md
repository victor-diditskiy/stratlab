# Ограничения: Сценарии прохождения TS (t-15)

## Базис (из skills, не переопределяется)

- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

- ОБЯЗАН: `internal/scenario/config.go` — парсинг YAML конфига сценария → AC-HAPPY.1
- ОБЯЗАН: `internal/scenario/variator.go` — генерация значений параметров → AC-HAPPY.2, AC-HAPPY.3
- ОБЯЗАН: `internal/scenario/combinator.go` — генерация комбинаций → AC-HAPPY.4
- ОБЯЗАН: `internal/scenario/modifier.go` — применение параметров к конфигу ТС → AC-HAPPY.5
- ОБЯЗАН: `internal/scenario/executor.go` — выполнение сценария → AC-HAPPY.7
- ОБЯЗАН: `internal/scenario/aggregator.go` — агрегация отчетов → AC-HAPPY.7
- НЕ ДОЛЖЕН: `internal/store/` — сценарии не изменяют хранилище

### Компоненты

- ОБЯЗАН: `ScenarioConfig` — структура конфига с from, to, scenarios[] → AC-HAPPY.1
- ОБЯЗАН: `Scenario` — отдельный сценарий с name, status, parameters[] → AC-HAPPY.6
- ОБЯЗАН: `Parameter` — параметр с progression, factor, start_value, iterations → AC-HAPPY.2
- ОБЯЗАН: `ParamMeta` — метаинформация о параметре из тега scenario → AC-HAPPY.5

### Тестирование

- ОБЯЗАН: unit-тесты для variator.go (генерация значений) → AC-HAPPY.2, AC-HAPPY.3
- ОБЯЗАН: unit-тесты для combinator.go (генерация комбинаций) → AC-HAPPY.4
- ОБЯЗАН: unit-тесты для modifier.go (применение параметров) → AC-HAPPY.5

### Тег scenario в конфигах ТС

- Формат: `scenario:"name=xxx,type=xxx"` или `scenario:"skip"`
- Поддерживаемые типы: `float64`, `int64`, `int`, `bool`

## Область изменений

Создать:
- `internal/scenario/config.go`
- `internal/scenario/variator.go`
- `internal/scenario/combinator.go`
- `internal/scenario/modifier.go`
- `internal/scenario/executor.go`
- `internal/scenario/aggregator.go`

Изменить:
- `config/scenario/div_farming_allocation_to_keep_period.yaml` — добавить from, to, base_config
- `internal/trading_system/ts_config.go` — добавить теги scenario к полям

Не трогать:
- `internal/store/` — без изменений
- Существующие интеграционные тесты ТС