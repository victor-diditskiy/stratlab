# Ограничения: Рефакторинг конфигов торговых систем (t-14)

## Базис (из skills, не переопределяется)

- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

- ОБЯЗАН: `internal/trading_system/momentum.go` — добавить конструктор с загрузкой конфига → AC-HAPPY.2
- ОБЯЗАН: `internal/trading_system/simple_ts.go` — добавить конструктор с загрузкой конфига → AC-HAPPY.3
- ОБЯЗАН: `internal/trading_system/div_farming.go` — добавить конструктор с загрузкой конфига → AC-HAPPY.4
- ОБЯЗАН: `internal/trading_system/trading_system.go` — удалить TradingConfig и метод ToTradingConfig() → AC-HAPPY.7
- ОБЯЗАН: `internal/trading_system/factory/factory.go` — упростить, убрать TSConfig интерфейс и WithConfig → AC-HAPPY.7
- ОБЯЗАН: `config/trading_systems/div_farming.yaml` — исправить `black_list` → `blacklist` → AC-HAPPY.1
- ОБЯЗАН: `config/trading_systems/simple.yaml` — исправить заголовок → AC-HAPPY.1
- НЕ ДОЛЖЕН: `internal/trading_system/anti_momentum.go` — не изменять → AC-HAPPY.1 (EDGE)

### Компоненты

- ОБЯЗАН: Конструкторы NewMomentumTS, NewSimpleTS, NewDivFarmingTS возвращают (TS, error) → AC-HAPPY.2, AC-HAPPY.3, AC-HAPPY.4
- ОБЯЗАН: Метод GetConfig() на каждой ТС → AC-HAPPY.5
- ОБЯЗАН: Интерфейс TradingSystem с Execute(ctx, tickers, from, to) — без параметра config → AC-HAPPY.6

### Тестирование

- ОБЯЗАН: Обновить существующие тесты для работы с новыми конструкторами → AC-HAPPY.8
- ОБЯЗАН: Все тесты должны проходить → AC-HAPPY.8

## Область изменений

Создать:
- Нет новых файлов

Изменить:
- `config/trading_systems/div_farming.yaml`
- `config/trading_systems/simple.yaml`
- `internal/trading_system/ts_config.go`
- `internal/trading_system/trading_system.go`
- `internal/trading_system/momentum.go`
- `internal/trading_system/simple_ts.go`
- `internal/trading_system/div_farming.go`
- `internal/trading_system/factory/factory.go`
- `internal/trading_system/factory/config_loader.go` (возможно удалить)
- `cmd/app/matador/main.go` (обновить вызовы)
- Тестовые файлы в `internal/trading_system/`

Не трогать:
- `internal/trading_system/anti_momentum.go` — отдельная стратегия, не входит в scope