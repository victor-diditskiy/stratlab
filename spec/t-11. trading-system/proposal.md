# Proposal: Доработка ядра торговых систем и Momentum TS

## 1. Текущее состояние

### 1.1 Реализованные компоненты

**Интерфейсы и типы** (`trading_system.go`):
- `TradingSystem` — интерфейс торговой системы с методом `Execute()`
- `TradingConfig` — конфигурация (комиссия, размер позиции, тип сделки, параметры моментума)
- `TradingSystemName` — идентификаторы: `MomentumSystem`, `SimpleTradingSystemName` (CrossoverTradingSystemName удалить)
- `MomentumRatioType` — отношения: `Ratio5_50`, `Ratio10_100`, `Ratio20_200`

**MomentumTS** (`momentum.go`):
- Метод `Execute()` — основная логика ребалансировки
- Методы получения цен: `getEntryPrice()`, `getExitPrice()`, `getPriceHistoryForPeriod()`
- Методы работы с моментумом: `GetTopMomentumStocks()`, `GetMomentumHistory()`
- Вычисление дат ребалансировки: `getRebalanceDates()`, `getExitDate()`

**Factory** (`factory/factory.go`):
- Регистрация и выбор торговой системы
- Валидация конфигурации
- Метод `Execute()` для запуска

**Deals** (`deals/`):
- `Deal` — структура сделки (вход/выход, профит, комиссия, MFE/MAE)
- `DealFactory` — builder для создания сделок
- Расчет MFE/MAE для long/short позиций
- Расчет комиссии (абсолютная и относительная)
- `BatchDealCreator` — для создания множества сделок с агрегацией результатов

### 1.2 Проблемы и недоработки

| Проблема | Описание | Файл |
|----------|----------|------|
| Тип MomentumTS не соответствует интерфейсу store | В `momentum.go:21` используется `store.MomentumRepository`, но в store определён только `MomentumStoreInterface` с другими методами. Нужно либо добавить метод `Find()` в `MomentumStoreInterface`, либо создать отдельный интерфейс `MomentumRepository`. Также в `momentum.go:22` используется `store.RawPrice1MStore` (deprecated) — нужно заменить на `store.PriceCandleStore` | `momentum.go:21-22`, `store/momentum_store.go:15` |
| Нет фильтра для Momentum | Существует `PriceFilter` для цен, но нет `MomentumFilter` для моментума | store/ |
| Некорректный интервал ребалансировки | `60 * 24 * time.Hour` — это 60 часов, а не 2 месяца. Нужно использовать календарную логику | `trading_system.go:75`, `momentum.go:136-147` |
| Нет реализации SimpleTS | Константа `SimpleTradingSystemName` определена, но реализации нет | `trading_system.go:11-14` |
| Удалить CrossoverTS | Константа `CrossoverTradingSystemName` определена, но не нужна | `trading_system.go:13` |
| Тесты не реализованы | Есть только каркас в `momentum_test.go` с пустым тестом | `momentum_test.go` |
| Нет документации и примеров использования | Отсутствуют godoc и интеграция с cmd | Все файлы |
| Нет валидации входных данных | Нет проверок на пустые тикеры, некорректные даты | `momentum.go` |
| DealFactory использует deprecated тип | `deals/deal_factory.go:22` использует `*store.Price1m` — нужно заменить на `PriceCandle` | `deals/deal_factory.go:22`, `store/price_candle.go` |
| Структура Momentum - переименовать Code -> Ratio | Поле `Code` в `store.Momentum` определяет ratio (соотношение SMA). Нужно переименовать в `Ratio` для ясности + добавить enum | `store/momentum.go` |

### 1.3 Что уже есть в store

**PriceCandleStore** — полностью реализован (`store/price_candle_store.go:30-57`):
- `FindBy(ctx, filter PriceCandleFilter)` — соответствует требованиям MomentumTS
- Возвращает `[]PriceCandle` с полями Open, High, Low, Close (нужно для MFE/MAE)
- Интерфейс уже определён,可以直接 использовать
- **Примечание**: `RawPrice1MStore` — deprecated, НЕ использовать

**MomentumStoreInterface** — частично реализован (`store/momentum_store.go:15-18`):
- `SaveMomentumBatch()` — сохранение батча
- `GetExistingKeys()` — получение существующих ключей
- **НЕ хватает**: метода `Find()` для чтения данных

**Momentum** — структура есть (`store/momentum.go`), нужны доработки:
- Текущие поля: ID, Ticker, Datetime, Date, **Code**, Value
- **Нужно**: переименовать `Code` -> `Ratio` + добавить enum `MomentumRatio`

---

## 2. Целевые доработки

### 2.0 Конфигурация через config.yaml

Добавить конфигурацию для MomentumTS в `config/trading_systems.yaml`:

```yaml
# config/trading_systems.yaml
trading_systems:
  momentum:
    # Количество месяцев между ребалансировками (1, 2, 3)
    rebalance_months: 2
    # Количество акций в портфеле
    top_n: 10
    # Соотношение SMA для momentum: 5/50, 10/100, 20/200
    momentum_ratio: "20/200"
    # Минимальное значение momentum для входа
    min_momentum_value: 0.0
    # Максимальное значение momentum для входа (опционально)
    max_momentum_value: null
    # Тип сделки: long, short
    deal_type: "long"
    # Размер позиции
    size: 100
    # Тип комиссии: relative, absolute
    commission_type: "relative"
    commission_value: 0.001
    # Период дат для запуска
    from_date: "2024-01-01"
    to_date: "2024-12-31"
    # Тикеры: пустой список или отсутствие поля = все акции, или список конкретных тикеров
    tickers: []  # или: ["SBER", "GAZP", "LKOH"]

  simple:
    # Простая ТС - параметры аналогичные
    deal_type: "long"
    size: 100
    commission_type: "relative"
    commission_value: 0.001
    from_date: "2024-01-01"
    to_date: "2024-12-31"
    tickers: null

```

**Приоритет:** Высокий — конфигурация должна быть внешней.

### 2.1 Экраны консольного приложения

Добавить в консольное приложение (matador) экраны для запуска торговых систем:

#### 2.1.1 Экран выбора торговой системы

Добавить пункт меню "Торговые системы" в главное меню и соответствующий экран:

Экран должен динамически отображать зарегистрированные ТС из Factory:

```
┌─────────────────────────────────────────────┐
│           Выбор торговой системы            │
├─────────────────────────────────────────────┤
│  ▶ Momentum (Моментум)                      │
│    Simple (Простая)                          │
├─────────────────────────────────────────────┤
│ ↑↓ выбор, Enter подтвердить, Esc выход      │
└─────────────────────────────────────────────┘
```

**Реализация:**
- Использовать `Factory.ListTradingSystems()` для получения списка зарегистрированных ТС
- Factory инициализируется в `cmd/app/matador/main.go` с реестрацией доступных ТС

**Файлы для изменения:**
- `internal/console/common/types.go` — добавить `ScreenTradingSystems` и `CommandTradingSystems`
- `internal/console/menu/menu.go` — добавить пункт меню
- `internal/console/matador/model.go` — добавить `TradingSystemsScreen`

#### 2.1.2 Экран подтверждения запуска

После выбора ТС — экран с текущими настройками из конфига:

```
┌─────────────────────────────────────────────┐
│         Подтверждение запуска TS            │
├─────────────────────────────────────────────┤
│  Торговая система: Momentum                 │
│                                             │
│  Текущие настройки (из config.yaml):        │
│  ───────────────────────────────────────    │
│  Период ребалансировки: 2 месяца            │
│  Количество акций: 10                       │
│  Соотношение SMA: 20/200                    │
│  Мин. момент.: 0.0                          │
│  Макс. момент.: (без ограничения)           │
│  Тип сделки: Long                           │
│  Размер позиции: 100                        │
│  Комиссия: 0.1% (относительная)             │
│                                             │
│  Период: 2024-01-01 → 2024-12-31            │
│  Тикеры: All tickers                        │
│                                             │
├─────────────────────────────────────────────┤
│ ▶ Запустить | Настройки | Назад             │
├─────────────────────────────────────────────┤
│ ↑↓ выбор, Enter подтвердить, Esc выход      │
└─────────────────────────────────────────────┘
```

**Логика выбора тикеров:**
- `tickers: []` (пустой список) — все акции из БД (SecuritiesStore)
- `tickers: ["SBER", "GAZP", "LKOH"]` — конкретный список

**Функции:**
- "Запустить" — выполняет выбранную ТС
- "Настройки" — переход к редактированию конфига (или открытие config.yaml в редакторе)
- "Назад" — возврат к выбору ТС

**Файлы:**
- `internal/console/matador/model.go` — добавить `TradingSystemsConfirmScreen`
- Создать `internal/console/trading_systems/confirm_screen.go`

**Приоритет:** Высокий — основной пользовательский интерфейс.

### 2.1 Интерфейсы репозиториев и фильтры

Нужно добавить метод `Find()` в существующий `MomentumStoreInterface` и создать `MomentumFilter`:

```go
// store/momentum_filter.go (новый файл)
type MomentumFilter struct {
    Tickers   []string
    FromDate  *time.Time
    ToDate    *time.Time
    Ratios    []MomentumRatio // e.g., []MomentumRatio{MomentumRatio5_50, MomentumRatio10_100}
    Limit     int
    Offset    int
}

func NewMomentumFilter() *MomentumFilter { ... }
func (f *MomentumFilter) WithTickers(tickers []string) *MomentumFilter { ... }
func (f *MomentumFilter) WithDateRange(from, to time.Time) *MomentumFilter { ... }
func (f *MomentumFilter) WithRatios(ratios []MomentumRatio) *MomentumFilter { ... }

// Обновить store/momentum_store.go
type MomentumStoreInterface interface {
    SaveMomentumBatch(ctx context.Context, data []Momentum) error
    GetExistingKeys(ctx context.Context, ticker string) (map[string]bool, error)
    Find(ctx context.Context, filter *MomentumFilter) ([]*Momentum, error)  // <-- ДОБАВИТЬ
}
```

Структура `Momentum` уже содержит `Code`, но нужно переименовать в `Ratio` и добавить enum:

```go
// store/momentum.go
type MomentumRatio string

const (
    MomentumRatio5_50   MomentumRatio = "5/50"
    MomentumRatio10_100 MomentumRatio = "10/100"
    MomentumRatio20_200 MomentumRatio = "20/200"
)

type Momentum struct {
    ID       int64
    Ticker   string
    Datetime time.Time
    Date     string
    Ratio    MomentumRatio  // вместо Code
    Value    float64
}
```

Также нужно обновить все места в коде, использующие `m.Code`:
- `store/momentum_store.go:79`
- `internal/momentum/calculator_test.go:53`, `internal/momentum/calculator_test.go:192`

**Важно:** В `momentum.go:313-319` уже используются поля `momentum.Ratio5_50`, `momentum.Ratio10_100`, `momentum.Ratio20_200`, но в `store.Momentum` они не определены. Это несоответствие нужно исправить.

`PriceCandleStore` уже существует и имеет нужные методы.

**Приоритет:** Высокий — без интерфейсов код не скомпилируется.

### 2.2 Исправление логики ребалансировки

Текущая реализация:
```go
// Неправильно: 60 * 24 * time.Hour = 60 часов (а не 2 месяца!)
RebalanceDays: 60, // 60 days
```

**Вариант 1: Использовать Duration для месяцев**
Go не имеет встроенного типа для месяцев. Нужно либо:
- Создать тип `MonthDuration` с методом `.AddTo(date time.Time) time.Time`
- Использовать `RebalanceDays int` вместо `RebalanceInterval time.Duration`

**Вариант 2: Переименовать поле и использовать календарную логику**
```go
type TradingConfig struct {
    // ...
    RebalanceDays int // количество дней между ребалансировками (напр., 60)
    // Убрать RebalanceInterval time.Duration
}
```

**Реализация в `getRebalanceDates()`:**
```go
func (mts *MomentumTS) getRebalanceDates(from, to time.Time, months int) []time.Time {
    var dates []time.Time

    current := from
    for current.Before(to) || current.Equal(to) {
        dates = append(dates, current)
        // Переход к следующему месяцу
        current = time.Date(current.Year(), current.Month() + time.Month(months), 1, 0, 0, 0, 0, time.UTC)
    }

    return dates
}
```

**Приоритет:** Высокий — критическая ошибка в логике.

### 2.3 Доработка MomentumTS

- Добавить поддержку `UseVolatilityFilter` и `MinVolume` из конфига
- Улучшить логирование (использовать structured logging вместо `fmt.Printf`)
- Добавить кэширование данных между ребалансировками
- Оптимизировать запросы к БД (избегать N+1)

**Приоритет:** Средний.

### 2.4 Добавить тесты

Согласно `plan.md` в trading_system:
- Unit-тесты для всех публичных методов
- Интеграционные тесты с реальной БД
- Mock-реализации для изоляции зависимостей

**Приоритет:** Высокий.

### 2.5 Реализация SimpleTS (опционально)

Простая торговая система для сравнения:
- Выбор всех тикеров без ранжирования по моментуму
- Те же механизмы входа/выхода, что и в MomentumTS

**Приоритет:** Низкий.

### 2.6 Factory — внедрение зависимостей

Добавить поддержку создания MomentumTS с реальными зависимостями:

```go
func NewFactoryWithDeps(momentumRepo store.MomentumRepository, priceStore store.PriceCandleStore) *Factory {
    momentumTS := NewMomentumTS(momentumRepo, priceStore)
    // ... регистрация систем
}
```

**Приоритет:** Средний.

---

## 3. Примеры использования

### 3.1 Базовый запуск MomentumTS

```go
// Создание репозиториев
momentumRepo := store.NewMomentumRepository(db)
priceStore := store.NewPriceCandleStore(db)

// Создание торговой системы
ts := trading_system.NewMomentumTS(momentumRepo, priceStore)

// Конфигурация
config := trading_system.DefaultTradingConfig()
config.TopN = 5
config.MomentumRatio = trading_system.Ratio20_200

// Выполнение
deals, err := ts.Execute(ctx, tickers, from, to, config)
```

### 3.2 Использование Factory

```go
factory := trading.NewFactory(momentumTS).
    WithTradingSystem(trading_system.MomentumSystem).
    WithConfig(*config)

deals, err := factory.Execute(ctx, tickers, from, to)
```

---

## 4. Критерии приёмки

- [ ] Код компилируется без ошибок
- [ ] Интерфейсы `MomentumRepository` и `PriceCandleStore` определены в store
- [ ] Ребалансировка работает корректно (раз в N месяцев, а не часов)
- [ ] Конфигурация TS вынесена в `config/trading_systems.yaml`
- [ ] Экран выбора ТС в консольном приложении
- [ ] Экран подтверждения запуска с отображением настроек из конфига
- [ ] Unit-тесты покрывают основные сценарии (минимум 80%)
- [ ] Интеграционные тесты с тестовой БД проходят
- [ ] Нет `fmt.Printf`, используется structured logging