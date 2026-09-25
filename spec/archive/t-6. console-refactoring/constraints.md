# Ограничения: Разделение Model на части (t-6.2)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md
- Консольное приложение → .claude/skills/domain/console-app.md

## Специфика задачи

### Архитектурные ограничения

#### Циклические зависимости — ЗАПРЕЩЕНЫ
```
Domain (price/loader, store, trading_dates)
    ↑
    │
UI (console/*)
```
- Domain НЕ импортирует UI
- UI может импортировать Domain через интерфейсы
- Граф зависимостей: однонаправленный вниз

#### Интерфейсы для абстракции
- Каждый UI-пакет определяет свои интерфейсы для зависимостей
- Интерфейсы живут в UI-пакете, реализации — в caller-коде

#### Model — координатор, не хранилище
- Model не должна содержать domain-типы (loader.PriceLoader, store.SecuritiesStoreInterface)
- Зависимости передаются через конструкторы экранов

### Структура (целевая)
```
internal/console/
├── common/           # types.go, keys, базовые стили
├── menu/             # menu.go
├── price/            # НОВЫЙ — загрузка цен
│   ├── state.go      # PriceState
│   ├── tickers.go    # экран тикеров
│   ├── dates.go      # экран дат
│   ├── confirm.go    # экран подтверждения
│   ├── progress.go   # экран прогресса
│   └── result.go     # экран результата
├── trading_dates/    # НОВЫЙ — расчёт торговых дат
│   ├── state.go      # TradingDatesState
│   └── screen.go     # экран
└── sma/              # заглушка
```

### Компоненты (обязательные)

#### State-структуры
- PriceState: SelectedTickers, From, To, LastLoadDate, Progress map
- TradingDatesState: Calculator, Result

#### StateAccessor интерфейс
```go
type StateAccessor interface {
    GetPriceState() *PriceState
    GetTradingDatesState() *TradingDatesState
    SetScreen(screen common.Screen)
    SetCommand(cmd common.Command)
}
```

### Тестирование
- ОБЯЗАН: go build без ошибок cycle
- ОБЯЗАН: go vet проходит
- ОБЯЗАН: unit-тесты для State-структур

## Область изменений

Создать:
- internal/console/price/state.go
- internal/console/trading_dates/state.go

Изменить:
- internal/console/matador/model.go — реализовать StateAccessor
- internal/console/matador/*.go — использовать StateAccessor

Не трогать:
- internal/console/common/types.go — базовые типы
- internal/console/menu/menu.go — главное меню (уже использует интерфейс)
- Domain-пакеты (price/loader, store, trading_dates)