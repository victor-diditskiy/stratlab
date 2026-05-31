# План рефакторинга конфигов торговых систем

## Context

Конфиги торговых систем в рассогласованном состоянии:
- Именование: `black_list` vs `blacklist`
- Нет общей структуры для общих полей
- Factory не создаёт DivFarmingTS
- Ошибки в комментариях YAML файлов
- Дублирование полей в TradingConfig и специфичных конфигах

## Текущая проблема

Каждая ТС (SimpleTS, MomentumTS, DivFarmingTS) использует свой конфиг (SimpleConfig, MomentumConfig, DivFarmingConfig), но есть общий TradingConfig, в который поля копируются через ToTradingConfig(). Это лишняя сущность.

## Варианты решения

### Вариант 1: Встроенная структура

- Создать CommonConfig с дублирующимися полями
- Встроить её в каждый специфичный конфиг и в TradingConfig
- ToTradingConfig() копирует одну структуру вместо многих полей

### Вариант 2: Дженерик интерфейс

- Убрать TradingConfig
- Интерфейс становится `TradingSystem[T any]`
- Каждая ТС реализует свой специфичный интерфейс
- Factory тоже дженерик

### Вариант 3: ТС сама загружает конфиг (ВЫБРАН)

Каждая ТС загружает свой конфиг из YAML при создании:
- Конструктор принимает путь к конфигу
- Конфиг хранится как поле структуры ТС
- Метод `GetConfig()` возвращает текущий конфиг
- Execute не принимает конфиг — использует свой
- Убрать TradingConfig и интерфейс TSConfig из factory

---

## План для Варианта 3

### 1. Исправить именование blacklist

- `config/trading_systems/div_farming.yaml`: `black_list` → `blacklist` ✅
- `internal/trading_system/ts_config.go`: исправить тег `yaml:"black_list"` → `yaml:"blacklist"` ✅

### 2. Исправить заголовки YAML

- `config/trading_systems/simple.yaml`: "Simple Trading System Configuration" ✅

### 3. Обновить конструкторы ТС

Каждый конструктор принимает путь к конфигу и загружает его:

| ТС | Метод |
|----|-------|
| MomentumTS | `NewMomentumTS(configPath string, ...) (*MomentumTS, error)` |
| SimpleTS | `NewSimpleTS(configPath string, ...) (*SimpleTS, error)` |
| DivFarmingTS | `NewDivFarmingTS(configPath string, ...) (*DivFarmingTS, error)` |

Добавить метод `GetConfig()` к каждой ТС.

### 4. Упростить Execute

```go
// Было
Execute(ctx, tickers, from, to, config *TradingConfig)

// Стало
Execute(ctx, tickers, from, to time.Time)
```

### 5. Обновить Factory

- Убрать работу с конфигом (WithConfig, TSConfig интерфейс)
- ТС сама загружает конфиг в конструкторе

### 6. Удалить TradingConfig

- Удалить тип `TradingConfig` из `trading_system.go`
- Удалить методы `ToTradingConfig()` из специфичных конфигов
- Удалить интерфейс `TSConfig` из factory

## Файлы для изменения

| Файл | Изменение |
|------|-----------|
| `config/trading_systems/div_farming.yaml` | `black_list` → `blacklist` ✅ |
| `config/trading_systems/simple.yaml` | исправить заголовок ✅ |
| `internal/trading_system/ts_config.go` | исправить тег, удалить ToTradingConfig |
| `internal/trading_system/trading_system.go` | удалить TradingConfig |
| `internal/trading_system/momentum.go` | новый конструктор + GetConfig |
| `internal/trading_system/simple_ts.go` | новый конструктор + GetConfig |
| `internal/trading_system/div_farming.go` | новый конструктор + GetConfig |
| `internal/trading_system/factory/factory.go` | упростить |
| `internal/trading_system/factory/config_loader.go` | возможно удалить |

## Verification

- `go test ./internal/trading_system/...`
- Проверить создание ТС с конфигами