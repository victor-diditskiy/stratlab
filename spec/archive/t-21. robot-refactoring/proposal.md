# План рефакторинга торгового робота (T-21)

> Полный план эволюции архитектуры робота от `cmd/trading_robot/main.go` в текущем
> виде к целевой event-driven (eventual) архитектуре. Документ построен на базе
> `spec/t-21. robot-refactoring/draft.yaml` с внесёнными изменениями:
> перенос пакета в `internal/trading_robot`, решения по закрытию позиции,
> источнику истины позиции и эскалации ошибок, исправления неточностей.
> `draft.yaml` остаётся исходным черновиком; этот документ — актуальный план.

Статус: **черновик для обсуждения** · Дата: 2026-08-28

Сервис: `finam-downloader` · Язык: Go 1.23.10 · БД: PostgreSQL

---

## 1. Цель и скоуп

Перевести живого торгового робота (`cmd/trading_robot`) с монолитного
orchestrator-bootstrap на **event-driven (eventual) архитектуру**:

- ослабить связность: стратегия больше не ходит напрямую в брокер;
- развести обязанности: позиции и риск → `PositionManager`, исполнение →
  `Executor`, поток данных → `Engine`, генерация сигналов → `Strategy`;
- добиться единого источника истины позиции и детерминированного
  восстановления после рестарта;
- сохранить все существующие контракты (статусы робота R1–R6, AC-*).

**Сквозной контекст (вне скоупа):** бэктесты и статистику
(`internal/trading_system/backtests/*`, `statistic/*`, `deals/`, `report/`)
не трогаем — они используются другими точками входа (`cmd/app/trading_system`,
`cmd/simpletrend`, `cmd/strategy_comparison_tests`).

---

## 2. Проблемы текущей архитектуры

### 2.1 Выявленные дефекты (из `draft.yaml`)

| ID | Компонент | Проблема |
|----|-----------|----------|
| issue_1 | engine | Нарушение SRP: движок управляет и историей свечей, и вызовом стратегии, и эскалацией ошибок, и восстановлением позиций, и подписками. |
| issue_2 | strategy | Смешение сигналов и исполнения: стратегия напрямую вызывает `OrderPlacer` — нельзя вставить риск-менеджмент до исполнения. |
| issue_3 | all | Жёсткая связанность: `strategy→orderPlacer`, `strategy→sink`; добавление компонента требует правки кода. |
| issue_4 | strategy | Поддерживается только одна стратегия; смена требует перекомпиляции. |
| issue_5 | positions | Нет истории изменений позиций — только текущее состояние; недетерминированное восстановление. |
| issue_6 | interfaces | Скрытые контракты через type-assertions (`PositionEventEmitterSetter`, `PositionRestorer`) — ошибки только в рантайме. |

> **issue_4 — вне скоупа T-21.** Поддержка нескольких стратегий (смена без перекомпиляции,
> реестр стратегий по `strategy_type`) — **отдельная задача**, не решается этим рефакторингом.
> T-21 сохраняет единственную стратегию `universal_classic`; `issue_4` фиксирует текущее
> состояние и остаётся открытым. Зафиксировано решением от 2026-08-29.

### 2.2 Критические архитектурные пробелы (найдены при сверке с кодом)

Эти вопросы `draft.yaml` **не прорабатывал**; решения зафиксированы в разд. 4.

| ID | Проблема | Следствие |
|----|----------|-----------|
| gap_1 | Нет семантики «закрыть позицию». `StrategySignal` несёт только открытие, но стратегия сама закрывает по `CloseDealTime`. | Без решения позиции не будут закрываться. |
| gap_2 | Дублирование позиционного состояния: стратегия хранит `state.openOrder`; после удаления `PositionRestorer` не узнает об открытой позиции после рестарта. | Риск двойного открытия (бывш. защита AC-ERR.3 / AC-HAPPY.10-11). |
| gap_3 | Эскалация ошибок (AC-ERR) живёт в движке и в sink (`SetFailureHandler→escalate`); sink выпиливается, механизм не описан. | Сломается остановка робота при N сбоях и при критической ошибке позиции. |

### 2.3 Неточности `draft.yaml` (исправлены в этом плане)

| # | Неточность | Факт / исправление |
|---|------------|--------------------|
| i1 | «REMOVE Config.OrderPlacer / ADD Config.Bus» | `OrderPlacer` не в конфиге, а в конструкторе `NewFuturesUniversalClassic(orderPlacer, config)`. Правим **сигнатуру конструктора** → `NewFuturesUniversalClassic(bus, config, logger)` (логгер — контракт 29a). |
| i2 | «интерфейсов было 8, стало 6» | Фактически в `engine` 6 интерфейсов + `OrderPlacer`. Корректно: удаляется 4 интерфейса-утверждения, добавляются `Bus`, `Event`, `Manager`, `Executor`. |
| i3 | Не учтён blast radius тестов/моков | `sinktest/`, `restore_open_positions_test.go`, `engine/mock/`, `universal_classic_*_test.go` — вынесены в отдельную фазу (разд. 9). |

---

## 3. Целевая архитектура

Event-driven (eventual) с in-memory Event Bus.

### 3.1 Компоненты

| Компонент | Файл | Ответственность | Статус |
|-----------|------|-----------------|--------|
| event_bus | `internal/events/bus.go` | publish/subscribe, развязка компонентов, аудит-трейл в памяти | NEW |
| strategy | `internal/trading_robot/strategies/futures/universal_classic/` | анализ рынка, генерация сигналов, публикация в Bus | MODIFIED |
| position_manager | `internal/trading_robot/position/manager.go` | подписка на сигналы, риск-проверки, состояние позиции в памяти + в БД, восстановление | NEW |
| executor | `internal/trading_robot/executor/executor.go` | подписка на исполнение, ордера через `OrderPlacer`, публикация результатов | NEW |
| order_placer | `internal/trading_robot/order_management/order_placer.go` | ордер через Finam GRPC | MODIFIED (consumed_by executor) |
| engine | `internal/trading_robot/engine/engine.go` | локальная история M1, вызов `HandleCandle` не чаще раза в минуту (dedupe fill-свечей), эскалация ошибок стратегии, `errCh`, остановка по `ctx.Done` | MODIFIED |
| price_provider | `internal/price/provider/` | поток свечей | UNCHANGED |
| store | `internal/store` | PostgreSQL | MODIFIED (вариант A по позиции — см. 4.2) |
| robot_service | `internal/trading_robot/robot_service.go` | статусы робота | UNCHANGED |
| run_manager | `internal/trading_robot/run_manager.go` | жизненный цикл запуска | UNCHANGED |

### 3.2 Типы событий

| Событие | Топик | Publisher | Subscribers |
|---------|-------|-----------|-------------|
| `StrategySignal` | `strategy.signal` | strategy | position_manager, monitoring |
| `ExecutionRequest` | `execution.request` | position_manager | executor |
| `ExecutionResult` | `execution.result` | executor | position_manager, monitoring |
| `PositionEvent` | `position.updated` | position_manager | monitoring, analytics |

`StrategySignal` расширен полем `Intent` (решение 4.1):

```go
type Intent int
const (
    IntentOpen  Intent = iota
    IntentClose
)

type StrategySignal struct {
    Intent     Intent
    Symbol     string
    Side       Side
    Size       int
    Price      *float64
    Confidence float64
    Reason     string
    Timestamp  time.Time
}
func (e StrategySignal) Topic() string { return "strategy.signal" }
```

### 3.3 Интерфейсы

```go
// events.Bus  — NEW; синхронная доставка (та же горутина) — фиксируется явно (V-21);
// асинхронный перевод — вне скоупа T-21, TODO в bus.go (tech debt).
Publish(ctx context.Context, event Event) error
Subscribe(topic string, handler Handler) (Subscription, error)

// events.Event — NEW (базовый)
Topic() string
Timestamp() time.Time

// engine.Engine — MODIFIED (точка входа)
Run(ctx context.Context, symbol string) <-chan error

// engine.Strategy — MODIFIED (сигнатура: позиция на входе)
Name() string
HandleCandle(ctx context.Context, history *PriceHistory,
    latestCandle *store.PriceCandle, position *store.FinamPosition) error

// position.Manager — NEW
Restore(ctx context.Context, symbol string) error
GetPosition(ctx context.Context, symbol string) (*Position, error)
SetFatalHandler(func(error))   // решение 4.3 (вариант A)

// executor.Executor — NEW
Start(ctx context.Context) error
Stop() error
SetFatalHandler(func(error))   // решение 4.3 (вариант A)

// order_management.OrderPlacer — MODIFIED (переносится в executor)
PlaceOrder(ctx context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error)
```

**Конструкторы — все компоненты получают общий `*zap.Logger`** (логрование — контракт 29a; см. разд. 8.1):

```go
// events — NEW
NewInMemoryBus(logger *zap.Logger) *InMemoryBus

// position — NEW
NewManager(bus events.Bus, st *store.Store, robotID string, runID *string,
    exchange string, logger *zap.Logger) *Manager

// executor — NEW
NewExecutor(bus events.Bus, orderPlacer order_management.OrderPlacer,
    logger *zap.Logger) *Executor

// universal_classic — MODIFIED (bus+config+logger вместо orderPlacer+config)
NewFuturesUniversalClassic(bus events.Bus, config *trading_system.FuturesSimpleConfig,
    logger *zap.Logger) *FuturesUniversalClassic

// engine — MODIFIED (pm передаётся явно в конструкторе — V-10)
New(assetService finamclient.AssetService, latestCandlesProvider finamclient.LatestCandlesProvider,
    strategy Strategy, positionManager *position.Manager, logger *zap.Logger) *engine
```

Логгер создаётся один раз в `cmd/trading_robot/main.go`
(`helper.NewRobotLogger(helper.DefaultLogConfig(rc.Name))`) и передаётся в шину, PM, Executor,
стратегию и движок. PositionManager передаётся в движок явно в конструкторе (V-10), чтобы
движок получал позицию через `GetPosition` для передачи в `HandleCandle`.
Ни один компонент больше не использует stdlib `log` (требования 29b).

### 3.4 Поток данных (data flow)

```
price_provider --candle--> engine --HandleCandle--> strategy
strategy --StrategySignal--> bus --> position_manager --validate/risk/update-->
position_manager --ExecutionRequest--> bus --> executor --PlaceOrder--> order_placer
executor --ExecutionResult--> bus --> position_manager (источник истины позиции)
position_manager --PositionEvent--> bus --> monitoring/analytics
position_manager --SQL--> store (позиции)
engine --GetPosition--> position_manager
engine --errCh--> main ;  main --ctx.cancel--> [engine, price_provider, executor, position_manager]
```

Удаляются потоки: `strategy→order_placer`, `strategy→sink` (`OnOrderPlaced/OnPositionOpened/OnPositionClosed`), `engine→store` (`RestoreOpenPositions`).

---

## 4. Ключевые архитектурные решения

### 4.1 Закрытие позиции (gap_1) — **единый `StrategySignal.Intent`**

Принято: одна операция — два интента (см. 3.2). Публикация в стратегии:

```go
// universal_classic.go — открытие
bus.Publish(ctx, StrategySignal{Intent: IntentOpen, Symbol: symbol, Side: openSide, Size: 1,
    Confidence: 1.0, Reason: "koef threshold", Timestamp: time.Now()})
// universal_classic.go — закрытие
bus.Publish(ctx, StrategySignal{Intent: IntentClose, Symbol: symbol, Side: closeSide, Size: size,
    Confidence: 1.0, Reason: "close_deal_time", Timestamp: time.Now()})
```

Обоснование: открытие/закрытие строго парны и управляются таймингами свечи;
полный трейс решения в одном событии; минимальное число типов.

### 4.2 Источник истины позиции (gap_2) — **позиция передаётся на вход `HandleCandle`**

Альтернатива (не принята): read-only `PositionProvider` у стратегии + гейт дублей
в PositionManager — двойной источник правды, гонки.

Принято: стратегия **не хранит** позиционного состояния. Движок подтягивает
позицию из PositionManager и передаёт её аргументом:

```go
// engine/strategy.go — стало
type Strategy interface {
    Name() string
    HandleCandle(ctx context.Context, history *PriceHistory,
        latestCandle *store.PriceCandle, position *store.FinamPosition) error
}
```

Стратегия решает по входной позиции:

```go
if position == nil && curTimeInMinutes == f.config.OpenDealTime && f.state.koef != nil {
    bus.Publish(ctx, StrategySignal{Intent: IntentOpen, ...})
}
if position != nil && curTimeInMinutes == f.config.CloseDealTime {
    bus.Publish(ctx, StrategySignal{Intent: IntentClose, ...})
}
```

PositionManager дополнительно шлюзует решения — **in-flight гейт**, симметричный
для open и close (защита дублей независимо от числа пришедших сигналов):

```go
// position/manager.go (фрагмент) — order локов по V-20 (не удерживать lock поверх сети/SQL/Publish)
func (m *Manager) onStrategySignal(ctx context.Context, ev events.StrategySignal) {
    // 1) КОРОТКИЙ Lock: только чтение гейтов + постановка pending, затем Unlock ДО публикаций
    m.mu.Lock()
    if m.pending[ev.Symbol] != "" {                 // решение уже в полёте
        m.mu.Unlock()
        metrics.SignalsRejected.WithLabelValues("in_flight").Inc(); return
    }
    if ev.Intent == IntentOpen && m.openPos[ev.Symbol] != nil {
        m.mu.Unlock()
        metrics.SignalsRejected.WithLabelValues("duplicate_open").Inc(); return
    }
    if ev.Intent == IntentClose && m.openPos[ev.Symbol] == nil {
        m.mu.Unlock()
        metrics.SignalsRejected.WithLabelValues("no_position").Inc(); return
    }
    m.pending[ev.Symbol] = ev.RequestID             // ставим ДО публикации ExecutionRequest
    m.mu.Unlock()                                   // ← освобождаем ДО любых Publish/сети/SQL (V-20)

    // 2) Медленные/внешние шаги ВНЕ лока: risk-проверки, CreatePosition(status=draft) в БД,
    //    короткий повторный Lock (окно для пришедшего ExecutionResult), затем Publish(execution.request).
}
// m.pending[symbol] снимается по ExecutionResult в ОТДЕЛЬНОЙ короткой критической секции
//   (свой Lock/Unlock: сверка RequestID -> MarkOpen(draft->open), SetPositionID, снятие pending);
// повторный Lock() безопасен, т.к. предыдущий отпущен до публикации.
```

Обоснование: один источник истины (PositionManager); стратегия легко
тестируется; интерфейс стратегии и так меняется в ходе рефакторинга.

#### Решение V-20: механика блокировок PositionManager (самодедлок)

**Проблема.** На синхронной шине (V-21) доставка синхронная, в той же горутине:
`Publish(execution.request)` → Executor → `PlaceOrder` → `Publish(execution.result)` →
`onExecutionResult` исполняется в одном стеке вызовов, начатом `onStrategySignal`.
Если весь обработчик держит не-reentrant `m.mu.Lock()` (например через
`defer m.mu.Unlock()`), `onExecutionResult` при повторном `Lock()` **самодедлок-зависает**
(Go-мьютексы не reentrant). Даже без дедлока удержание лока поверх `PlaceOrder`
(до `OrderPlaceTimeout`) и SQL-персиста блокирует все конкурентные обращения к PM
на время внешних вызовов.

**Решение.** `sync.Mutex` закрывает **только изменяемую память PM** (`pending`, открытые
позиции) и никогда не удерживается поверх медленных вызовов (`PlaceOrder`, SQL,
`Publish` на синхронной шине). Вместо одного длинного лока — **несколько коротких
критических секций** с внешними шагами между ними:

1. `onStrategySignal` — короткий `Lock`: проверить гейты (in_flight / duplicate_open /
   no_position), поставить `pending[symbol]=RequestID`, `Unlock` **до** любых публикаций
   и сети (псевдокод выше).
2. Вне лока: risk-проверки, `CreatePosition(status=draft)` (SQL) — медленные шаги.
3. Короткий повторный `Lock` → `Unlock` (закрывает окно, если за время внешних шагов
   прилетел `ExecutionResult` по тому же символу).
4. Вне лока: `Publish(execution.request)`.
5. `onExecutionResult` — **отдельная** короткая секция (сверка `RequestID` с `pending`,
   `MarkOpen(draft→open)`, `SetPositionID`, снятие `pending`). Повторный `Lock()`
   безопасен, т.к. предыдущий отпущен до публикации.
6. `GetPosition` (для `HandleCandle`, AC-RACE.4) — короткая секция чтения; никогда не
   блокируется на сети/БД (консистентный снапшот без «полуобновлённых» полей).

Ключевое инвариантное правило, обеспечивающее корректность гейта: установка `pending`
происходит **до** `Publish(execution.request)` под коротким локом, чтобы конкурентный
второй сигнал той же минуты видел гейт и не ушёл вторым ордером. Для перехода на
асинхронную доставку (V-21, вне скоупа) эта механика остаётся корректной и обязательной
для `position.Manager`.

### 4.5 Особенность брокера: несколько свечей в минуту (обязательно)

У Finam-стрима в минуту приходит **не одна, а несколько свечей** — по числу
исполненных заявок, с разными ценами и volume. Текущая стратегия защищена от
повторного открытия/закрытия тем, что мутирует `state.openOrder` **синхронно**
внутри вызова `HandleCandle`. Асинхронный переход это ломает: если `HandleCandle`
вызывается на каждую fill-свечу, в минуту `OpenDealTime` позиция ещё не обновлена
(приказ in-flight) → стратегия увидит `nil` и опубликует **несколько OPEN**;
симметрично на `CloseDealTime` — несколько CLOSE.

Две обязательные защиты, не зависящие от таймингов шины:

**1. Движок вызывает `HandleCandle` один раз в минуту (dedupe) — устраняет burst у источника:**

```go
// engine/engine.go — run()
var handledMinute time.Time

case price, ok := <-e.prices:
    if !ok { return }
    if price.Datetime.Before(brokerTime) { continue }
    minute := price.Datetime.Truncate(time.Minute)
    if minute.Equal(handledMinute) { continue } // та же минута — повторное решение не принимаем
    handledMinute = minute
    if !hasPriceInHistory(priceHistory, price) { addPriceToHistory(priceHistory, price) }
    if err := e.strategy.HandleCandle(ctx, priceHistory, price); err != nil {
        // текущая пороговая эскалация
    }
```

**2. In-flight гейт в PositionManager (см. 4.2)** — ставит `pending[symbol]` до
публикации `ExecutionRequest` и снимает по `ExecutionResult`; отклоняет любое
второе решение, пока первое в полёте. Обязателен как backstop для будущих
continuous-стратегий и как гарантия, не зависящая от корректности dedupe движка.

> Влияние на оценку: dedupe меняет поведение движка (раньше все fill-свечи шли в
> `HandleCandle`, теперь — первая за минуту). Для `universal_classic`, решающего
> по минуте и коэф-у, это эквивалентно текущему (лишние вызовы были no-op из-за
> `state.openOrder`). Желаемое улучшение — агрегация fill-свечей в реальную M1
> OHLC для индикаторов — выносится отдельной задачей, вне скоупа рефакторинга.

### 4.3 Эскалация ошибок AC-ERR (gap_3) — **колбэк `SetFatalHandler`**

Альтернатива (не принята на этапе 1): выделенный топик `robot.fatal` +
агрегатор в движке — целесообразно позже, когда на шине появятся наблюдатели.

Принято: компоненты принимают колбэк фатальной ошибки (паттерн текущего sink),
провязанный в движок → `errChan`. Пороговая эскалация остаётся внутри
компонентов.

```go
// position/manager.go
type Manager struct {
    // ...
    onFatal   func(error)
    fatalOnce sync.Once
}
func (m *Manager) SetFatalHandler(fn func(error)) { m.onFatal = fn }

func (m *Manager) persistError(what string, err error) {
    m.fatalOnce.Do(func() { m.onFatal(fmt.Errorf("CRITICAL %s: %w", what, err)) }) // сразу
}
func (m *Manager) failure(what string, err error) {
    if m.recordTransientFailure() >= defaultThreshold {
        m.fatalOnce.Do(func() { m.onFatal(fmt.Errorf("persistence failed: %w", err)) }) // за порогом
    }
}
```

Провязка в движке:

```go
// engine/engine.go
// positionManager приходит в конструкторе engine.New(..., pm, logger) (V-10);
// executor — через WireFatal(ex).
func (e *engine) Run(ctx context.Context, symbol string) <-chan error {
    e.positionManager.SetFatalHandler(func(err error) { e.escalate(err) })
    e.executor.SetFatalHandler(func(err error)    { e.escalate(err) })
    go e.run(ctx, symbol)
    return e.errChan
}
```

Обоснование: сохраняет проверенную логику порогов/critical; остаётся
синхронной и детерминированной; минимальный риск регресса AC-ERR.

### 4.4 Перенос пакета (директива) — **`internal/trading_robot`**

Код робота выделяется в `internal/trading_robot`; исследовательский стэк
(`backtests`, `statistic`, `deals`, `report`, `momentum.go` и др.) остаётся в
`internal/trading_system`. Перенос — механический `git mv` без изменения логики,
выполняется **этапом 0** (разд. 9). Все пути в этом плане уже указаны под
`internal/trading_robot/...`.

---

## 5. Файлы: создать / изменить / удалить

### 5.1 Создать

| Файл | Описание | ~строк |
|------|----------|--------|
| `internal/events/bus.go` | InMemory Event Bus (publish/subscribe, лог на debug через `logger`) | 150 |
| `internal/events/types.go` | `Event`, `StrategySignal` (с `Intent`, `RequestID`), `ExecutionRequest`, `ExecutionResult`, `PositionEvent` | 140 |
| `internal/trading_robot/position/manager.go` | PositionManager (риск, позиции, восстановление, `SetFatalHandler`, in-flight гейт `pending` на open/close, логи позиции) | 340 |
| `internal/trading_robot/executor/executor.go` | Executor (подписка на `ExecutionRequest`, `SetFatalHandler`, дедуп по `RequestID`, логи заявок) | 140 |

### 5.2 Изменить

| Файл | Изменения |
|------|-----------|
| `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go` | сигнатура конструктора: `NewFuturesUniversalClassic(bus, config, logger)` вместо `(orderPlacer, config)` (i1); поле `bus` вместо `orderPlacer`/`emitter`, поле `logger` вместо stdlib `log`; `HandleCandle(..., position *store.FinamPosition)`; публикует `StrategySignal{Intent: ...}` (лог публикации с `request_id`); убраны `PlaceOrder` и `emit()` |
| `internal/trading_robot/engine/engine.go` | убрать `sink`/`restorer`, `SetRobotEventSink`, `RestoreOpenPositions`; добавить `WireFatal(ex)` (эскалация Executor) и поле `logger` (вместо stdlib `log`); `positionManager` в конструкторе `engine.New(..., pm, logger)` → `GetPosition` для `HandleCandle` (V-10); вызывать `HandleCandle` не чаще раза в минуту (dedupe fill-свечей, лог-пропуск на debug); экскалация стратегии с маркером `critical` |
| `internal/trading_robot/engine/strategy.go` | новая сигнатура `HandleCandle(..., position)` |
| `cmd/trading_robot/main.go` | создать `bus`, `pm`, `ex`; `pm.Restore`; конструктор стратегии с `bus`; `engine.New(..., pm, logger)`; `eng.WireFatal(ex)`; импорты под `internal/trading_robot` |
| `internal/trading_robot/order_management/order_placer.go` | без логических изменений; переносится в `internal/trading_robot`; consumer — executor |
| `internal/store` | позиции пишутся через PositionManager (источник истины) |

### 5.3 Удалить

| Файл | Причина |
|------|---------|
| `internal/trading_robot/engine/sink.go` | логика перенесена в PositionManager |
| `internal/trading_robot/engine/restore.go` | логика перенесена в PositionManager |
| `internal/trading_robot/engine/events.go` | интерфейсы `PositionEventEmitter*` больше не нужны |

### 5.4 Тесты и моки (i3)

| Файл | Действие |
|------|----------|
| `internal/trading_robot/engine/sinktest/robot_event_sink_test.go` | удалить |
| `internal/trading_robot/engine/restore_open_positions_test.go` | удалить/переписать |
| `internal/trading_robot/engine/mock/position_event_emitter_mock.go` | удалить |
| `internal/trading_robot/engine/engine_test.go` | переписать (сигнатура, эмиттер) |
| `internal/trading_robot/strategies/.../universal_classic_events_test.go` | переписать (эмиттер → Bus) |
| `internal/trading_robot/strategies/.../universal_classic_restore_test.go` | удалить/переписать |
| `internal/trading_robot/order_management/mock/order_placer_mock.go` | перенести под `executor` |

---

## 6. Последовательность запуска

1. `context.WithCancel` — корневой контекст.
2. Валидация env (`FINAM_API_KEY`, `FINAM_ACCOUNT_ID`).
3. `di.BuildContainer`.
4. `LoadRobotConfig`.
5. `helper.NewRobotLogger`.
6. `RobotService.EnsureRunning` (R1).
7. `RunManager.StartRun` + `MarkRunning` (R2).
8. `events.NewInMemoryBus(logger)` (NEW).
9. `position.NewManager(bus, ..., logger)` (NEW).
10. `position_manager.Restore` — восстановление позиций из БД (NEW, лог кол-ва/продолжит. и обработки draft).
11. `executor.NewExecutor(bus, orderPlacer, logger)` (NEW).
12. `universal_classic.NewFuturesUniversalClassic(bus, config, logger)` (MODIFIED).
13. `engine.New(..., pm, logger)` + `eng.WireFatal(ex)` (MODIFIED; pm в конструкторе — V-10).
14. **Активация подписок `pm.Start()`, `ex.Start()`** — **до** `engine.Run` (V-13): гарантирует, что
    PM и Executor уже подписаны на свои топики и обрабатывают события, когда движок начнёт
    публиковать сигналы; первый `StrategySignal` не теряется (AC-HAPPY.10, AC-RACE.6).
    В синхронной шине `Start()` — перевод компонента в «активный» режим (подписки регистрируются
    в конструкторах `New*`, но обработка включается только после `Start()`); `Stop()` — в graceful
    shutdown (дрейн in-flight).
15. `engine.Run` → `errCh`.
16. `price_provider.Run`.
17. `price_provider.Subscribe(eng)`.
18. `startMetricsServer`.
19. `await_shutdown` — цикл `select`.

Финальный вид `cmd/trading_robot/main.go` (ключевой фрагмент):

```go
bus := events.NewInMemoryBus(logger)
pm := position.NewManager(bus, c.Store(), robot.ID, &run.ID, robot.Exchange, logger)
if err := pm.Restore(ctx, rc.Symbol); err != nil {
    _ = c.RunManager().Finish(ctx, run.ID, store.RobotRunCrashed, nil, errMsg(err), time.Now().UTC())
    stdlog.Fatalf("restore failed: %v", err)
}
ex := executor.NewExecutor(bus, order_management.NewOrderPlacer(c.FinamClient(), accountID), logger)

strategy := universal_classic.NewFuturesUniversalClassic(bus, rc.Config, logger)
eng := engine.New(c.FinamClient().NewAssetServiceClient(), c.LatestCandlesProvider(), strategy, pm, logger)
eng.WireFatal(ex)

// V-13: активация подписок ДО engine.Run — иначе первый сигнал теряется
pm.Start()
ex.Start()

errCh := eng.Run(ctx, rc.Symbol)
// price_provider, metrics, shutdown-цикл — без изменений
```

---

## 7. Остановка (graceful shutdown)

- Единый `ctx.cancel()` сигналит движку, провайдеру цен, PositionManager, Executor.
- `for { select { sigCh / errCh(err!=nil) / errCh(ok==false) / stopTimer } }` — как в текущем `main.go`.
- По `errCh err!=nil`: `Finish(RobotRunCrashed)` + `MarkError` → return.
- По `errCh ok==false`: `Finish(RobotRunStopped)` + `MarkStopped` → return.
- Повторный сигнал / `stopTimer` — принудительный выход.
- `main` ждёт закрытия `errCh` (drain движка) до финализации статусов.

---

## 8. Метрики

`signals_published_total`, `signals_rejected_total`, `execution_requests_total`,
`execution_success_total`, `execution_failure_total`, `position_restore_duration` (histogram),
`order_place_duration` (histogram — латентность запросов к брокеру).
Латентность (V-22): измеряется **весь торговый путь целиком** (`HandleCandle → Signal → PM →
Executor → OrderPlacer → Result → PM`) и **отдельно** брокерские запросы
(`order_place_duration`); накладные шины-и-PM (без брокера) — p95 < 1ms.
`OrderPlaceTimeout` = **5s** (в коде сейчас 10s — привести к 5s при реализации; покрывает
долгие брокерские ответы во время волатильности).
Метрика `event_bus_latency` **откладывается как задел под асинхронную доставку (V-23)** — на
синхронной шине (V-21) ≈ 0, не регистрируется в текущем рефакторинге; держится в инвентаре
как future-задел (актуальна после перевода шины на асинхронность, TODO в `bus.go`). Сейчас
латентность обработки событий по топикам логируется в логах (треб. 29j).

---

## 8.1 Логирование

Контракт R5 (t-20) усиливается. Все компоненты робота (движок, стратегия, PM, Executor,
шина, эскалация) пишут через **единый `*zap.Logger`** (JSON, stdout+файл, ротация per-robot
из `helper.NewRobotLogger`/`DefaultLogConfig`); stdlib `log` из стратегии/движка удаляется.
Логгер создаётся один раз в `main.go` и передаётся в конструкторы всех компонентов
(см. разд. 3.3). Полная спецификация и инвентарь логов — `requirements.md` §29a–29j.

Ключевые решения (по итогам сверки с кодом):

- **Трассировка по `request_id`** на цепочке сигнал→исполнение (A1): лог публикации
  `StrategySignal` (intent, side, size, price, confidence, reason, `request_id`), приём PM,
  публикация/приём `ExecutionRequest`, `ExecutionResult` — один `request_id` во всех записях.
- **Остаточные движковые логи** (канал цен закрыт, nil-candle, пропуск отправки, прерывание
  обработки, длина локальной истории) переносятся в zap 1-в-1 по смыслу (треб. 29b) без потери.
- **Уровни**: dedupe-пропуск движка и «историческая свеча» — `debug` (шумовой риск: несколько
  fill-свечей в минуту); сигналы/ордера/позиции/жизненный цикл — `info`; повторные/отклонённые
  и транзитные сбои — `warn`; сбои операций — `error`; эскалация (в т.ч. стратегии, AC-ERR.2)
  — `error` с `zap.Bool("critical", true)` и текстом `CRITICAL`.
- **Идемпотентность/дубли логируются**: игнор `ExecutionResult` с неизвестным `RequestID`
  (AC-RACE.2), дедуп повторного `ExecutionRequest` (AC-RACE.1/AC-EDGE.10) — `warn`.
- **Восстановление на старте** (AC-HAPPY.1 / AC-EDGE.6): кол-во поднятых `open`-позиций,
  найдено `draft`-строк и применённое решение — `info`/`warn` (+ `position_restore_duration`).
- **Шина (events)**: `NewInMemoryBus(logger)`; лог публикации/приёма — `debug` c `topic`
  (базовый `Event` не несёт `request_id`; он логируется на конкретных издателях/подписчиках).
- **Латентность по топикам (треб. 29j)**: шина логирует `duration_ms` обработки события
  в разрезе каждого топика на `debug`; метрика `event_bus_latency` убрана (V-23).
- **Без секретов**: токены/ключи/аккаунт в логи не попадают.

---

## 9. Этапы и оценка работ

Этапы идут **отдельными зелёными PR** (не big-bang одним коммитом, как в
`draft.yaml`), чтобы миграция живого робота была откатываемой.

| Этап | Описание | ~дни |
|------|----------|------|
| 0 | Перенос пакета в `internal/trading_robot` (`git mv` + фикс импортов) | 1 |
| 1 | Инфраструктура: `internal/events` (Bus + типы событий с `Intent`) | 4 |
| 2 | PositionManager (позиции, восстановление, риск, `SetFatalHandler`) | 5 |
| 3 | Executor (`SetFatalHandler`, подписка, ордера) | 3 |
| 4 | Стратегия: конструктор `(bus, config)`, позиция на входе, публикация `StrategySignal` | 3 |
| 5 | Упрощение Engine (`WireFatal`, позиция в `HandleCandle`) | 2 |
| 6 | Обновление `cmd/trading_robot/main.go` | 2 |
| 7 | Удалить `sink.go`/`restore.go`/`events.go` | 1 |
| 8 | Переписать тесты и моки (разд. 5.4) | 3 |
| **Итого** | | **~24** |

---

## 10. Критерии успеха

- Всё существующее поведение сохранено (статусы R1–R6, AC-*).
- Стратегия больше не зависит от `OrderPlacer`; закрытие позиций работает через `StrategySignal.Intent = IntentClose`.
- PositionManager — единственный источник истины позиции; после рестарта нет повторного открытия (gap_2 закрыт).
- Executor корректно исполняет ордера и публикует `ExecutionResult`.
- Эскалация AC-ERR работает и для стратегии, и для позиций/исполнения (gap_3 закрыт).
- Все удалённые файлы и связанные тесты/моки удалены (i3).
- Робот перенесён в `internal/trading_robot`; бэктесты/статистика не затронуты.
- Graceful shutdown корректно завершает все подсистемы.
- Юнит- и интеграционные тесты проходят; p95 latency шины < 1ms, торговый путь < 50ms.

---

## 11. Тест-план

### Юнит-тесты

| Пакет | Цель |
|-------|------|
| `internal/events` | 80% — publish/subscribe |
| `internal/trading_robot/position` | 85% — риск, восстановление, эскалация |
| `internal/trading_robot/executor` | 80% — исполнение, эскалация |
| `internal/trading_robot/strategies/.../universal_classic` | 75% — стратегия с mock Bus |
| `internal/trading_robot/engine` | 70% — упрощённый Engine |

### Интеграционные

- End-to-end торговый путь: `Signal(Open) → PM → Executor → OrderPlacer → ExecutionResult → PM`.
- Закрытие: `Signal(Close) → PM → Executor` — позиция закрывается (gap_1).
- Восстановление позиций при старте без повторного OPEN (gap_2).
- Эскалация: N сбоев / критическая ошибка позиции → `errCh` (gap_3).
- Graceful shutdown всех подсистем.

### Производительность

- p95 шины < 1ms; полный путь signal→execution < 50ms; restore < 1s на 1000 позиций.

---

## 12. Сводка решений

| Вопрос | Решение |
|--------|---------|
| Пакет робота | перенести в `internal/trading_robot` (этап 0) |
| gap_1 закрытие | `StrategySignal.Intent` (OPEN/CLOSE) |
| gap_2 источник истины | позиция передаётся на вход `HandleCandle`; дубль OPEN гейтит PositionManager; `pm` в конструкторе `engine.New` (V-10), ребро `engine→PM` в 3.4 |
| gap_3 эскалация AC-ERR | колбэк `SetFatalHandler` (переезд на топик `robot.fatal` — целевой шаг позже) |
| брокер: несколько свечей в минуту | движок dedupe до 1 решения/мин + симметричный in-flight гейт `pending` в PM |
| неточности i1–i3 | конструктор `(bus, config, logger)`; корректный счёт интерфейсов; фаза тестов/моков |
| issue_4 (одна стратегия) | вне скоупа T-21 — отдельная задача (реестр стратегий); см. §2.1 |
| логирование R5 | единый zap-логгер, инжектится во все конструкторы; инвентарь логов — requirements 29a–29j, разд. 8.1 |
| метрика event_bus_latency | отложена как задел под асинхронную доставку (V-23): на синхронной шине (V-21) ≈ 0, не регистрируется; актуальна после перевода на async; латентность — логи по топикам (29j) |
| латентность/таймаут (V-22) | путь целиком + отдельно брокер (`order_place_duration`); накладные шины-и-PM p95 < 1ms; `OrderPlaceTimeout` = 5s (в коде 10s → привести) |
| синхронность доставки шины | фиксируется явно (V-21): синхронная (та же горутина), детерминированная, композиционная развязка; асинхронный перевод — вне скоупа T-21, TODO-комментарий в `bus.go` (tech debt) |
| терминология | CQRS → event-driven (eventual) (V-02) |
| поставка | поэтапные зелёные PR вместо big-bang |
