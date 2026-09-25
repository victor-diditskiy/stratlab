# T-26. Устранение дублирования торговой логики: бектест futures_simple поверх стратегии universal_classic

Статус: план (черновик). Автор: анализ архитектуры trading_robot / trading_system.

## Context

Торговая логика (окна SMA → коэффициент `koef` → сторона входа → открытие на `OpenDealTime` → закрытие на `CloseDealTime`) существует в двух независимых местах:

1. **Робот-стратегия** `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go` — новая bus-архитектура. `HandleCandle(ctx, history, latestCandle, position, cachedCandle)` принимает решение и публикует `events.StrategySignal{Intent: open/close}` (через `bus`), позицию не хранит. Дополнительно: блокировка открытия в последний день обращения фьючерса, раннее закрытие перед неторговым днём по расписанию (`CloseBeforeNonTradingDayTime`).
2. **Бектест** `internal/trading_system/futures_simple.go` — `FuturesSimpleTS.Execute()` пересчитывает ту же SMA/koef/окна/вход/выход инлайново (строки 171–314), плюс TP/SL и `CloseBeforeWeekend`.

Цель: чтобы прогоны (`TradingSystemExecution`), метки, статистики и отчёты (роль `executor.go` + `DealFactory` + `ReportGenerator`) продолжали считаться как раньше, но решения о входе/выходе принимала **стратегия universal_classic**, а не задублированный цикл в бектесте. По выбору пользователя: выход тоже полностью за стратегией (TP/SL и `CloseBeforeWeekend` перестают влиять), а драйвер стратегии размещается в отдельном компоненте `internal/trading_system/backtests/core/`.

## Ключевое ограничение: цикл импортов

Стратегия `universal_classic` (пакет `internal/trading_robot/...`) импортирует **корневой** `internal/trading_system` ради `*FuturesSimpleConfig` (`universal_classic.go:24`). Если `futures_simple.go`, который сейчас лежит в корневом пакете `trading_system`, начнёт импортировать `backtests/core`, получим цикл:

```
trading_system (корень) → backtests/core → universal_classic → trading_system (корень)
```

Разрыв цикла выполняется **переносом `FuturesSimpleTS` в листовой пакет под `backtests/`** (как у остальных бектестов: `future_rtc`, `trends`, ...). Тогда корневой `trading_system` перестаёт зависеть от драйвера, а `core` и листовой `futures_simple` свободно импортируют и корень (конфиг), и стратегию — без замыкания. Общие рефлексивные хелперы idempotency-key (`ts_config.go`) и robot-config при этом не трогаются.

## Целевая архитектура

```
FuturesSimpleTS.Execute (лист backtests/futures_simple)
        │  набор ног «вход/выход»
        ▼
core.Run (backtests/core)  — гоняет FuturesUniversalClassic по склеенным ценам
        │  через events.InMemoryBus, собирает пары открытие/закрытие (Leg[])
        ▼  строит сделки: размер из капитала, комиссия, slippage, MFE/MAE
FuturesSimpleTS.Execute → []*store.Deal  (далее — как раньше: executor → Execution/метки/отчёты)
```

Роли не смешиваются:
- **core** = решение (источник истины по входу/выходу) = стратегия `universal_classic`.
- **futures_simple** = аналитика/построение сделок (sizing из капитала, `DealFactory`, комиссия, slippage, MFE/MAE). Execution/labels/статистика/отчёты — как и раньше через `TradingSystemExecutor`.

## Изменения

### 1. Новый компонент `internal/trading_system/backtests/core/core.go`
Пакет `core`. Импортирует: `internal/events` (`InMemoryBus`), `internal/trading_robot/engine` (`PriceHistory`), `internal/trading_robot/strategies/futures/universal_classic`, корневой `internal/trading_system` (ради `*FuturesSimpleConfig`), `internal/store`, `v1`, `assets`, `zap`. Зависит от `universal_classic`, который импортирует корень — цикла нет, т.к. корень больше не импортирует `core`.

```go
type Leg struct {
    Symbol   string
    Side     v1.Side        // сторона входа (BUY/SELL)
    EntryIdx int            // индекс свечи входа в prices
    ExitIdx  int            // индекс свечи выхода
    EntryAt  time.Time
    ExitAt   time.Time
}

type SecurityFinder interface { FindBy(ctx context.Context, f store.SecurityFilter) ([]*store.Security, error) }
type ScheduleProvider interface { GetSchedule(ctx context.Context, symbol string) (*assets.ScheduleResponse, error) }

func Run(ctx context.Context, prices []*store.PriceCandle,
    securities SecurityFinder, schedule ScheduleProvider,
    config *trading_system.FuturesSimpleConfig, logger *zap.Logger) ([]Leg, error)
```

`Run`:
- `bus := events.NewInMemoryBus(logger)`; `strategy := universal_classic.NewFuturesUniversalClassic(bus, securities, schedule, config, "", "", logger)`. (Параметры внутри неэкспортируемые интерфейсы `bus`/`securitiesStore`/`scheduleProvider` — передача значений, удовлетворяющих их методам, компилируется: `*events.InMemoryBus` (Publish), переданный `SecurityFinder`/`*store.SecuritiesStore` (FindBy), реализация `ScheduleProvider` (GetSchedule).)
- Подписка на `events.TopicStrategySignal` (синхронная доставка `InMemoryBus`): на `IntentOpen` — начать Leg (`EntryIdx = текущий i`), отметить синтетическую открытую позицию; на `IntentClose` — завершить Leg (`ExitIdx = i`), снять позицию. Текущий индекс передаётся обработчику через замыкание.
- Цикл по свечам: `hist := &engine.PriceHistory{Slice: prices[:i+1]}`; текущая позиция = `nil` (нет) или синтетический `&store.FinamPosition{ID, Status: PositionStatusOpen, Side: sideString}`; `strategy.HandleCandle(ctx, hist, price, position, false)`. `cachedCandle=false` всегда (все свечи бектеста считаются «живыми»).
- Возвращает только завершённые пары (есть и Entry, и Exit); незавершённые (конец данных раньше `CloseDealTime`) отбрасываются.
- Вся работа детерминирована: `InMemoryBus` доставляет синхронно, внутри `HandleCandle`, поэтому замыкание видит актуальный `i`.

Примечание: `ScheduleProvider` в текущей конфигурации не потребуется (см. п.4) — передаём заглушку, возвращающую пустое расписание; при `CloseBeforeNonTradingDayTime == 0` стратегия её не вызывает.

### 2. Перенос `FuturesSimpleTS` в `internal/trading_system/backtests/futures_simple/`
- Переместить `internal/trading_system/futures_simple.go` → `internal/trading_system/backtests/futures_simple/futures_simple.go`, пакет `futures_simple`. `FuturesSimpleTS` продолжает реализовывать корневой интерфейс `TradingSystem` (импорт корня разрешён: лист→корень).
- `Execute()`:
  - Оставить без изменений подготовительную часть: `GenerateKey`, даты, `configureDealFactory`, `securityStore.FindBy` + `securityMap`, получение `gluedPrices`.
  - Удалить инлайновый цикл решений (SMA-окна, `koef`, открытие/закрытие по времени, TP/SL, `CloseBeforeWeekend`), `getPriceTime`, `FutureSimplePosition`/`NewFutureSimplePosition`/`IsSkipped/IsOpened/IsClosed/IsCompleted` (логика переехала в стратегию).
  - Вместо него:
    ```go
    legs, err := core.Run(ctx, gluedPrices, fts.securityStore, scheduleStub, &config, logger)
    ...
    for _, leg := range legs {
        entry := clampSlice(gluedPrices, leg.EntryIdx, PriceSliceLen)
        exit  := clampSlice(gluedPrices, leg.ExitIdx,  PriceSliceLen)
        if entry[0].Ticker != exit[0].Ticker { continue } // смена контракта — сделку не открываем (как раньше)
        ticker := entry[0].Ticker
        security := securityMap[ticker]                    // вместо price.Ticker (тикер тот же после guard)
        priceStep := *security.PriceStep
        capitalPerPosition := capital * config.AllocationPerPosition
        if capitalPerPosition < entry[0].Close/priceStep { break } // капитал меньше цены 1 фьюча
        size := int64(capitalPerPosition / (entry[0].Close / priceStep))
        history := gluedPrices[leg.EntryIdx : leg.ExitIdx]
        maxMFE,maxMAE,maxMFEDate,maxMAEDate := calcMFEMAE(gluedPrices, leg)  // аналитика на отрезке
        deal, err := localDealFactory.
            WithInPrice(entry).WithOutPrice(exit).WithSize(size).
            WithPositionPrices(history).
            WithMAEMFE(maxMFE, maxMFEDate, maxMAE, maxMAEDate).
            WithSecurity(security).
            MakeDeal(ticker, dealType(leg.Side))           // BUY→Long, SELL→Short
        capital += deal.Profit
        dealsList = append(dealsList, deal)
    }
    ```
  - `clampSlice` — слайс длины `PriceSliceLen` с обрезкой по `len(prices)` (прежняя логика `endIdx := i+PriceSliceLen; if endIdx > len(...)`). `calcMFEMAE` — перенесённая из старого цикла аналитика MFE/MAE по диапазону `[EntryIdx+1, ExitIdx)` и стороне (long/short), сохраняет прежние формулы и даты.
  - Возврат `dealsList, key, nil` — контракт `TradingSystem` не меняется.
- Перенести `internal/trading_system/futures_simple_test.go` рядом; обновить импорты пакета; при необходимости — новые тесты на `core.Run` (прогон по маленькому ряду, проверка пар вход/выход).

### 3. Обновить места использования `FuturesSimpleTS` (импорт из нового пакета)
- `internal/di/container.go` (`FuturesSimpleTS()`), `internal/di/factory.go`.
- `cmd/app/trading_system/futures/futures_simple/main.go`.
- `cmd/app/trading_system/multi_strategy/main.go`.
- `internal/trading_system/backtests/multi_strategy/multi_strategy.go` (`NewMultiStrategyTS` собирает `FuturesSimpleTS`).
- Имя пакета/путь: `internal/trading_system/backtests/futures_simple`.

### 4. Конфигурация (`config/robot/futures_universal_classic_v1.yaml`)
- Поля `close_before_weekend`, `take_profit`, `stop_loss` становятся **бездействующими** (стратегия их не использует) — убрать их из `idempotencyKey` списка, чтобы не менять ключи прогонов, либо оставить депрекейтед.
- `close_before_non_trading_day_time` держим **0** (стратегия тогда закрывает только на `CloseDealTime`; `ScheduleProvider` заглушка не вызывается). Если понадобится раннее закрытие в бектесте — нужен реальный поставщик расписания (исторические торги), это отдельный шаг.
- **Следствие:** итоговые числа бектеста могут слегка измениться — weekend-выход и TP/SL больше не применяются; поведение становится ровно как у робота. Это ожидаемо по выбору «стратегия = источник истины».

### 5. (Опционально) Харнесс `cmd/strategy_comparison_tests/futures_simple/main.go`
Использует старые пути/сигнатуры (`internal/trading_system/engine`, старая `universal_classic`, `recordingOrderPlacer`). Его назначение (сверка сигналов стратегии со сделками futures_simple) после рефакторинга сводится к тривиуму (источник один). Переписать его на переиспользование `backtests/core` для сверки/регрессионного сравнения, либо удалить/оставить deprecated. Отдельная задача, не блокирует основное.

## Критические файлы
- Новый: `internal/trading_system/backtests/core/core.go`
- Перемещён/изменён: `internal/trading_system/backtests/futures_simple/futures_simple.go` (+ тест)
- Импорты: `internal/di/container.go`, `internal/di/factory.go`, `cmd/app/trading_system/futures/futures_simple/main.go`, `cmd/app/trading_system/multi_strategy/main.go`, `internal/trading_system/backtests/multi_strategy/multi_strategy.go`
- Конфиг: `config/robot/futures_universal_classic_v1.yaml`
- Переиспользуются (без изменений): стратегия `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go`, `internal/events/bus.go` (`InMemoryBus`), `internal/trading_robot/engine/price_history.go` (`PriceHistory`), `DealFactory`, `TradingSystemExecutor`, `ReportGenerator`.

## Проверка
1. `go build ./...` и `go vet ./...` — компиляция всего дерева без цикла импортов.
2. `go test ./internal/trading_system/backtests/futures_simple/... ./internal/trading_system/backtests/core/...` — тесты перенесённого TS + драйвера.
3. Прогнать сценарий: `go run ./cmd/app/trading_system/futures/futures_simple` на прежнем конфиге; убедиться, что `Execution`/метки/отчёты сохраняются через исполнитель, а в логе видны вход/выход, совпадающие с решениями стратегии (время `OpenDealTime`/`CloseDealTime`).
4. Сверка (опционально, п.5): даты входа/выхода сделок из БД против пар `core.Run` должны совпадать (тот же источник решений).
5. Проверить, что TP/SL/weekend больше не влияют: в конфиге они сброшены; числа P/L соответствуют выходу только по `CloseDealTime`.
