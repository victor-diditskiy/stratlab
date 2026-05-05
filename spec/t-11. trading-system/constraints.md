# Ограничения: Доработка ядра торговых систем и Momentum TS (t-11)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Хранение данных → .claude/skills/domain/store.md
- Momentum → .claude/skills/domain/momentum.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

**Создать:**
- `config/trading_systems.yaml` — конфигурация TS → AC-1
- `internal/store/momentum_filter.go` — фильтр для выборки momentum → AC-8
- `internal/console/trading_systems/screen.go` — экран выбора ТС → AC-2
- `internal/console/trading_systems/confirm_screen.go` — экран подтверждения → AC-3
- `internal/trading_system/simple_ts.go` — реализация SimpleTS → AC-6

**Изменить:**
- `internal/trading_system/trading_system.go` — добавить RebalanceDays, удалить CrossoverTS → AC-8
- `internal/trading_system/momentum.go` — исправить на PriceCandleStore, RebalanceDays, Value+Ratio → AC-5, AC-9
- `internal/trading_system/factory/factory.go` — добавить создание TS с зависимостями → AC-4
- `internal/store/momentum.go` — переименовать Code→Ratio, добавить enum → AC-8
- `internal/store/momentum_store.go` — добавить Find() метод → AC-8
- `internal/store/price_candle.go` — использовать PriceCandle вместо Price1m → AC-13
- `internal/trading_system/deals/deal_factory.go` — Price1m → PriceCandle → AC-13
- `internal/console/common/types.go` — добавить ScreenTradingSystems → AC-2
- `internal/console/menu/menu.go` — добавить пункт меню → AC-2
- `internal/console/matador/model.go` — добавить экраны TS → AC-2, AC-3
- `cmd/app/matador/main.go` — инициализировать Factory → AC-22, AC-23

**НЕ ДОЛЖЕН:**
- Добавлять новые внешние зависимости (использовать stdlib encoding/yaml) → AC-2
- Использовать RawPrice1MStore (deprecated) → AC-12
- Использовать fmt.Printf — вывод в консоль matador → AC-21
- Менять структуру таблиц БД (только использовать существующие) → AC-7, AC-8

### Компоненты

**ОБЯЗАН:**
- `TradingConfig.RebalanceDays int` — вместо RebalanceInterval → AC-6
- `MomentumRatio` enum (5/50, 10/100, 20/200) → AC-8
- `MomentumStoreInterface.Find()` — для чтения momentum данных → AC-8
- `MomentumFilter` — для фильтрации по датам, тикерам, ratio → AC-8
- `Factory.WithDeps()` — для создания TS с зависимостями → AC-22
- CSV writer — для сохранения результатов → AC-5

### Тестирование

**ОБЯЗАН:**
- Unit-тесты для MomentumTS.getRebalanceDates() → AC-6
- Unit-тесты для MomentumFilter → AC-8
- Unit-тесты для SimpleTS → AC-6
- Интеграционные тесты для полного цикла TS → AC-4, AC-5

## Область изменений

**Создать:** 5 файлов
**Изменить:** 10+ файлов
**Не трогать:** internal/collector/*, internal/finam/*, internal/moex/* — не связаны с TS