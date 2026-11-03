# Trading System Backtest Skill

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [offline-trading/r01](../../spec/contracts/offline-trading/r01.md), [scenario-research/r01](../../spec/contracts/scenario-research/r01.md), [report-metrics/r01](../../spec/contracts/report-metrics/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

## Обзор

Архитектура торговых систем (TS) — плагинная: каждая TS реализует единый интерфейс `TradingSystem`, регистрируется в фабрике и может запускаться через `TradingSystemExecutor` или `scenario.Executor`.

## Интерфейс TradingSystem

**Файл:** `internal/trading_system/trading_system.go`

```go
type TradingSystem interface {
    Execute(ctx context.Context) ([]*store.Deal, error)
    Name() TradingSystemName
    ApplyConfig(config interface{}) error
    GetConfig() interface{}
    LoadConfig(path string) (interface{}, error)
    ShouldSaveDeals() bool
    ShouldSaveExecution() bool
    Clone() TradingSystem
}
```

**Вспомогательные интерфейсы (опциональные):**

- `PriceCacheProvider` — метод `GetTickersForCache(ctx) ([]string, error)`. Нужен для предзагрузки обычного кэша цен (по тикеру).
- `GluedPriceCacheProvider` — метод `GetInstrumentType() string`. Нужен для предзагрузки склеенных фьючерсных цен (по instrument_type).

**Зарегистрированные имена TS:**

```go
SimpleSystemName            TradingSystemName = "Simple"
FuturesUniversalClassicSystemName     TradingSystemName = "FuturesUniversalClassic"
FuturesRTCSystemName        TradingSystemName = "FuturesRTC"
MomentumSystemName          TradingSystemName = "Momentum"
MomentumV2SystemName        TradingSystemName = "MomentumV2"
DivFarmingSystemName        TradingSystemName = "DivFarming"
DivFarmingLongSystemName    TradingSystemName = "DivFarmingLong"
DivFarmingMomentumSystemName TradingSystemName = "DivFarmingMomentum"
```

---

## Расположение реализаций ТС

ТС разделены по типу инструментов:

| Каталог | Тип | Примеры |
|---------|-----|---------|
| `internal/trading_system/backtests/futures/` | **Фьючерсные** ТС | `trend_check/trend_check.go` (пакет `trend_check`, структура `TrendCheckTS`) |
| `internal/trading_system/backtests/fund/` | **Фондовые** ТС | `index_outsiders/index_outsiders.go` (пакет `index_outsiders`, структура `FundIndexOutsidersTS`) |

Актуальное расположение: `internal/trading_system/backtests/{category}/`

Устаревшее расположение: `internal/trading_system/`
- `backtests/future_*/` — каждая ТС в отдельной папке без группировки по категориям

## FuturesUniversalClassicTS (эталонная реализация)

**Файл:** `internal/trading_system/futures_universal_classic.go`

### Поля структуры

```go
type FuturesUniversalClassicTS struct {
    name            TradingSystemName
    securityStore   store.SecuritiesStoreInterface
    gluedPriceCache *cache.GluedPriceCachePool
    dealFactory     deals.DealFactory
    gluer           gluer.Gluer
    reportGenerator *report.ReportGenerator
    config          *FuturesUniversalClassicConfig
    executions      *store.ExecutionStore
}
```

Примечание: `dealStore` не требуется — сохранение сделок выполняет `TradingSystemExecutor`.

### Логика Execute()

1. **Клонирование фабрики**: `localDealFactory := fts.dealFactory.Clone()`, затем `configureDealFactory(localDealFactory, config)`.
2. **Загрузка тикеров**: `securitiesStore.FindBy(SecurityFilter{InstrumentType: config.InstrumentType, LastDayOfAppealFrom: &from})` получает все фьючерсы этого типа.
3. **Склейка цен**: `gluedPriceCache.Get(ctx, config.InstrumentType, from, to)` → единый непрерывный ряд 1-минутных свечей.
4. **Торговый цикл**: итерация по gluedPrices:
   - SMA расчёт: `calculateSMA(prices, currentIdx, 5)`.
   - Сигнал на основе SMA на `StartWindowTime` и `EndWindowTime`.
   - Открытие позиции в `OpenDealTime` с типом `koef <= ShortThreshold → SHORT`, `koef >= LongThreshold → LONG`.
   - Take-profit / Stop-loss по `rawProfit`.
   - `CloseBeforeWeekend` — закрытие перед выходными.
   - Закрытие в `CloseDealTime`.
5. **MFE/MAE трекинг**: внутри цикла, пока позиция открыта, обновляется `maxMFE`, `maxMAE`, `maxMFEDate`, `maxMAEDate`.
6. **Создание сделок**: через локальную `localDealFactory.WithInPrice()...WithMAEMFE(...).MakeDeal()`.

### Clone()

```go
func (fts *FuturesUniversalClassicTS) Clone() TradingSystem {
    dealFactory := fts.dealFactory.Clone().Reset()
    config := fts.config.Clone()
    return &FuturesUniversalClassicTS{
        name:            fts.name,
        securityStore:   fts.securityStore,
        gluedPriceCache: fts.gluedPriceCache,
        dealFactory:     dealFactory,
        gluer:           fts.gluer,
        reportGenerator: fts.reportGenerator,
        config:          config,
        executions:      fts.executions,
    }
}
```

Важно: конфиг и фабрика сделок **клонируются** (глубокое копирование), остальные поля — reference.

---

## FuturesUniversalClassicConfig

**Файл:** `internal/trading_system/ts_config.go`

### Реализуемые интерфейсы

| Интерфейс | Метод | Где используется |
|-----------|-------|-----------------|
| `IdempotencyKeyRetriever` (из `ts_config.go`) | `GenerateKey() (string, map[string]interface{}, error)` | `executor.getIdempotencyKey()` — типовая ассертация `config.(IdempotencyKeyRetriever)` |

**IdempotencyKeyRetriever:**
```go
type IdempotencyKeyRetriever interface {
    GenerateKey() (string, map[string]interface{}, error)
}
```

`FuturesUniversalClassicConfig` не реализует других интерфейсов — `Clone()` и `Validate()` это вспомогательные методы структуры, не продиктованные интерфейсом.

### Поля структуры

```go
type FuturesUniversalClassicConfig struct {
    Version               string    `yaml:"version"`
    IdempotencyKey        []string  `yaml:"idempotencyKey"`
    EnableSavingDeals     bool      `yaml:"enable_saving_deals"`
    EnableSavingExecution bool      `yaml:"enable_saving_execution"`
    InstrumentType        string    `yaml:"instrument_type"`
    FutureName            *string   `yaml:"future_name"`
    StartCapital          *float64  `yaml:"start_capital" scenario:"name=start_capital,type=float64"`
    AbsoluteCommission    *float64  `yaml:"absolute_commission" scenario:"name=absolute_commission,type=float64"`
    AllocationPerPosition *float64 `yaml:"allocation_per_position" scenario:"name=allocation_per_position,type=float64"`
    DateFrom              *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"`
    DateTo                *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`
    StartWindowTime       *int       `yaml:"start_window_time" scenario:"name=start_window_time,type=int"`
    EndWindowTime         *int       `yaml:"end_window_time" scenario:"name=end_window_time,type=int"`
    OpenDealTime          *int       `yaml:"open_deal_time" scenario:"name=open_deal_time,type=int"`
    CloseDealTime         *int       `yaml:"close_deal_time" scenario:"name=close_deal_time,type=int"`
    LongThreshold         float64    `yaml:"long_threshold" scenario:"name=long_threshold,type=float64"`
    ShortThreshold        float64    `yaml:"short_threshold" scenario:"name=short_threshold,type=float64"`
    CloseBeforeWeekend    bool       `yaml:"close_before_weekend" scenario:"name=close_before_weekend,type=bool"`
    TakeProfit            *float64   `yaml:"take_profit" scenario:"name=take_profit,type=float64"`
    StopLoss              *float64   `yaml:"stop_loss" scenario:"name=stop_loss,type=float64"`
}
```

**Сценариевые поля** (помечены `scenario:"name=...,type=..."`): перебираются через `scenario.ApplyParams` → рефлексия по yaml-тегу. Формат тега: `scenario:"name=<field>,type=<go_type>"`. Поддерживаемые типы: `float64`, `int64`, `int`, `bool`, `string`, `time.Time`.

Поля без scenario-тега (`Version`, `IdempotencyKey`, `EnableSavingDeals`, `EnableSavingExecution`, `InstrumentType`, `FutureName`) не участвуют в переборе параметров сценария.

Важно: большинство полей — **указатели** (`*float64`, `*int`, `*time.Time`, `*string`). Это необходимо для опциональных значений и корректной работы `yaml.Unmarshal` (nil = не задано). Исключение — поля со значениями по умолчанию (bool → false, float64 → 0).

**Методы:**
- `Clone()` — поверхностная копия (поля-значения копируются, срезы `IdempotencyKey` копируются)
- `Validate() error` — проверяет `InstrumentType != ""` и `StartCapital != nil && *StartCapital > 0`
- `GenerateKey() (string, map[string]interface{}, error)` — строит idempotency-ключ через рефлексию из полей, перечисленных в `IdempotencyKey`

---

## FuturesRTCConfig

Тип-алиас `FuturesUniversalClassicConfig`:
```go
type FuturesRTCConfig FuturesUniversalClassicConfig
```
Имеет собственный `GenerateKey()`, своя TS `FuturesRTC`.

**Важно:** методы `FuturesUniversalClassicConfig` (например, `Clone()`) не наследуются типом-алиасом `FuturesRTCConfig`. Для клонирования нужно явное преобразование:
```go
cloned := (*trading_system.FuturesRTCConfig)(
    (*trading_system.FuturesUniversalClassicConfig)(config).Clone(),
)
```

---

## Конфиг-файл

**Файл:** `internal/trading_system/config/config.go`

```go
const FuturesUniversalClassicConfigPath = "config/trading_systems/futures_universal_classic.yaml"
```

Все пути конфигов:
- `DivFarmingConfigPath`
- `DivFarmingLongConfigPath`
- `DivFarmingMomentumConfigPath`
- `MomentumConfigPath`
- `FuturesUniversalClassicConfigPath`
- `FuturesRTCConfigPath`

**Пример конфига:** `config/trading_systems/futures_universal_classic.yaml`

```yaml
version: "1"
instrument_type: "CNY"
start_capital: 1000000
absolute_commission: 0.45
allocation_per_position: 1
date_from: "2025-01-02T00:00:00Z"
date_to: "2025-10-30T23:59:59Z"
start_window_time: 636   # минуты от 00:00 (10:36)
end_window_time: 811     # минуты от 00:00 (13:31)
open_deal_time: 812      # минуты от 00:00 (13:32)
close_deal_time: 606     # минуты от 00:00 (10:06)
long_threshold: 0.005
short_threshold: -0.003
close_before_weekend: false
take_profit: 0.0
stop_loss: 0.0
enable_saving_deals: false
enable_saving_execution: true
idempotencyKey:
  - version
  - date_from
  - date_to
  - instrument_type
```

---

## Загрузчики конфигов

**Файл:** `internal/trading_system/factory/config_loader.go`

```go
func LoadFuturesUniversalClassicConfig(path string) (*FuturesUniversalClassicConfig, error)  // парсит YAML
func LoadFuturesRTCConfig(path string) (*FuturesRTCConfig, error)        // парсит YAML
```

Также для других TS: `LoadMomentumConfig`, `LoadDivFarmingConfig`, `LoadSimpleConfig`, `LoadDivFarmingLongConfig`, `LoadDivFarmingMomentumConfig`.

---

## Фабрика

**Файл:** `internal/trading_system/factory/factory.go`

```go
type Factory struct {
    tradingSystems map[TradingSystemName]TradingSystem
    activeSystem   TradingSystemName
}

func NewFactory(tradingSystems ...TradingSystem) *Factory
    // Регистрирует каждую TS по её Name()
```

**Клонирование для параллельных сценариев:**
```go
clone := ts.Clone()
clone.ApplyConfig(newConfig)
result, err := executor.Execute(ctx, clone)
```

---

## DI регистрация

**Файл:** `internal/di/factory.go`

FuturesUniversalClassicTS регистрируется так:
```go
futuresUniversalClassicTS, err := trading_system.NewFuturesUniversalClassicTS(
    config.FuturesUniversalClassicConfigPath,
    securitiesStore,
    dealFactory,
    gluer,
    reportGen,
    executionStore,
)
if err != nil { return nil, err }
container.Register("FuturesUniversalClassicTS", futuresUniversalClassicTS)
```

Фабрика создаётся со всеми TS:
```go
tsFactory := factory.NewFactory(divFarmingTS, momentumTS, futuresUniversalClassicTS, futuresRTC, ...)
```

---

## Сценарии (Scenario Engine)

**Файлы:** `internal/scenario/{config,combinator,modifier,variator,executor}.go`

### Схема работы

1. `scenario.Config` загружается из YAML, определяет `Scenario{}` с именем TS и списком `Parameter{}`.
2. `BuildCombinationsWithValues()` генерирует декартово произведение значений параметров.
3. `scenario.Executor.Execute()`:
   - Получает TS по имени: `tsFactory.GetTradingSystems()` → поиск по строке.
   - Получает оригинальный конфиг: `ts.GetConfig()`.
   - Для каждой комбинации:
     - Клонирует TS.
     - Клонирует конфиг.
     - Применяет параметры: `ApplyParams(cfgClone, params)`.
     - Вызывает `clone.ApplyConfig(cfgClone)`.
     - Вызывает `tsExecutor.Execute(ctx, clone)`.
4. `executor.Execute()` проверяет idempotency-ключ (если есть и saving включён) — при совпадении возвращает `IsSkipped: true`.

### Кэш-провайдеры для сценариев

Перед запуском сценария Executor предзагружает кэши:
- Если конфигурация сценария использует `price_cache: "futures"` → вызывает `GluedPriceCacheProvider.GetInstrumentType()` для каждой TS.
- Иначе → вызывает `PriceCacheProvider.GetTickersForCache()` для каждой TS.

---

## Executor

**Файл:** `internal/trading_system/executor.go`

```go
type TSExecutorInterface interface {
    Execute(ctx context.Context, tradingSystem TradingSystem) (*ExecutionResult, error)
}

type ExecutionResult struct {
    Execution  *store.TradingSystemExecution
    Deals      []*deals.Deal
    IsSkipped  bool
}
```

**Поток выполнения:**
1. Извлечь `idempotencyKey` и `params` из конфига (через рефлексию, проверка `IdempotencyKeyRetriever`).
2. Если есть ключ и saving включён → проверить существующее выполнение в БД.
3. Если найдено → вернуть `IsSkipped: true`.
4. Вызвать `tradingSystem.Execute(ctx)`.
5. Если saving отключён → вернуть сделки без сохранения.
6. В транзакции: сохранить `TradingSystemExecution` (total_deals, profit_rel, idempotency_key, parameters, даты), сделки, отчёты (`general`, `capital`, `deal_list`).

---

## DealFactory

**Файл:** `internal/trading_system/deals/deal_factory.go`

```go
type DealFactory interface {
    WithRelatedCommission(rate float64) DealFactory
    WithMarginCommission(rate float64) DealFactory
    WithAbsoluteCommission(commission float64) DealFactory
    WithAlfaBroker(enabled bool) DealFactory
    WithInPrice(candles []*store.PriceCandle) DealFactory
    WithOutPrice(candles []*store.PriceCandle) DealFactory
    WithSize(size int64) DealFactory
    WithPositionPrices(prices []*store.PriceCandle) DealFactory
    WithSlippage() DealFactory
    WithSecurity(security *store.Security) DealFactory
    WithExecutionID(id string) DealFactory
    WithDailyMFEMAE() DealFactory
    WithMAEMFE(mfe float64, mfeDate time.Time, mae float64, maeDate time.Time) DealFactory
    MakeDeal(ticker string, dealType DealType) (*Deal, error)
    Reset() DealFactory
    Clone() DealFactory
}
```

**MakeDeal** вычисляет:
- Комиссию (абсолютную или относительную + маржинальную)
- Проскальзывание (опционально, по объёмам)
- Прибыль (валовая — комиссия — проскальзывание)
- MFE/MAE (максимальное благоприятное/неблагоприятное отклонение)
- Дневные MFE/MAE

---

## Gluer (Склейка фьючерсов)

**Файл:** `internal/price/gluer/gluer.go`

```go
type Gluer interface {
    Glue(groups []PriceGroup) []*store.PriceCandle
}
```

- Сортирует группы по `LastDayOfAppeal` (возрастание).
- 90-дневное перекрытие между контрактами.
- k-way merge через min-heap.
- При равной дате — приоритет у более нового контракта.

---

## Кэши цен

**Файлы:** `internal/price/cache/{cache.go, glued_cache.go}`

- `PriceCachePool` — per-ticker, ленивая загрузка, `map[int64]*store.PriceCandle`.
- `GluedPriceCachePool` — per-instrument-type, ленивая загрузка, склеивает фьючерсы через gluer.
- Оба с double-checked locking.

---

## Типичный процесс добавления новой TS

1. Определить структуру TS в `internal/trading_system/backtests/{name}/`.
2. Определить конфиг-структуру с `yaml` и `scenario` тегами, реализовать `Clone()`, `Validate()`, `GenerateKey()`.
3. Добавить путь конфига в `internal/trading_system/config/config.go`.
4. Добавить загрузчик в `internal/trading_system/factory/config_loader.go`.
5. Добавить имя TS в `internal/trading_system/trading_system.go` (константа).
6. Зарегистрировать в DI: `internal/di/factory.go` (`BuildContainer`).
7. Создать YAML-конфиг в `config/trading_systems/`.
8. (Опционально) использовать `PriceCacheProvider` / `GluedPriceCacheProvider`.
9. (Опционально) написать сценарий в `config/scenario/`.

---

## Проверка

```bash
go build ./internal/trading_system/...
go test ./internal/trading_system/...
go test ./internal/scenario/...
go run ./cmd/app/scenario --config config/scenario/<name>.yaml
```
