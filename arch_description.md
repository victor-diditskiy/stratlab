# Архитектура торгового робота `cmd/trading_robot/main.go`

> Машиночитаемое + человекочитаемое описание. Структурные блоки даны в `key: value` и
> `source -> target : mechanism : payload`. Пути и номера строк актуальны для текущей ветки.

## 0. Метка документа

```yaml
doc: architecture
target: cmd/trading_robot/main.go
lang: go
pattern: orchestrator_bootstrap
concurrency: goroutines + channels
shutdown: cancellable_context
```

## 1. Стиль и тип

Чистый **гид-оркестратор без фреймворка**. `main` — единственная точка входа: собирает граф
зависимостей, запускает подсистемы, затем блокируется в цикле ожидания завершения.
Сборка зависимостей — через DI-контейнер (`internal/di`), компоновка компонентов под конкретную
стратегию — вручную в `main`. Модель параллелизма — горутины + каналы; остановка — отменяемый
контекст (`context.WithCancel`).

Ядро — конвейер «цены → движок → стратегия → ордера/сделки», окружённый вспомогательными
сервисами (статусы робота, запуски, метрики, лог).

## 2. Точка входа

```yaml
entry: main
file: cmd/trading_robot/main.go
behavior:
  - create root ctx via context.WithCancel (line 40)
  - validate env FINAM_API_KEY, FINAM_ACCOUNT_ID (lines 43-49)
  - build DI container (line 51)
  - load robot config yaml (line 57)
  - create rotating zap logger (line 63)
  - register robot + run, set statuses (lines 70-92)
  - assemble trading loop (lines 95-123)
  - start metrics server (line 126)
  - await shutdown in loop (lines 142-179)
```

## 3. Конфигурация

```yaml
config:
  robot_config_path: config/robot/futures_universal_classic_630-870-871-605.yaml
  timeframe: marketdata.TimeFrame_TIME_FRAME_M1
  metrics_port: ":9090"
  env_required: [FINAM_API_KEY, FINAM_ACCOUNT_ID]
timeouts_source: internal/config/timeout.go
  GracefulShutdownTimeout: 5s
  OrderPlaceTimeout: 10s
```

## 4. Процесс запуска (последовательность bootstrap)

Строго пошаговый; любой сбой на этапе сборки → `Fatal` (статус не достигает «running», кроме шагов 6-8):

1. `context.WithCancel` — корневой отменяемый ctx для всех подсистем.
2. Проверка env `FINAM_API_KEY`, `FINAM_ACCOUNT_ID`.
3. `di.BuildContainer()` — DI-контейнер клиентов Finam, БД, провайдеров.
4. `LoadRobotConfig(configPath)` → `rc` (метаданные робота + стратегическая конфигурация).
5. `helper.NewRobotLogger` → zap-логгер с ротацией файла.
6. `RobotService.EnsureRunning` → find-or-create робота, статус `running` (R1).
7. `RunManager.StartRun` → закрывает зависшие запуски, создаёт новый run; `MarkRunning` (R2).
8. Сборка торгового контура:
   - `order_management.NewOrderPlacer` → `OrderPlacer`;
   - `universal_classic.NewFuturesUniversalClassic` → `Strategy`;
   - `engine.NewStoreEventSink` → `Sink` (персистентность сделок);
   - `engine.RestoreOpenPositions` — восстановление открытых позиций из БД перед торговлей
     (сбой здесь → `MarkError` + `Finish(Crashed)` + Fatal);
   - `engine.New(...)` + `eng.SetRobotEventSink(sink)` → движок;
   - `eng.Run(ctx, symbol)` — старт движка в горутине, возвращает `errCh`.
9. `RealtimePriceCandleProvider.Run` → старт потока цен; `Subscribe(eng)` — движок подписан на свечи.
10. `startMetricsServer` → HTTP `/metrics` в отдельной горутине.
11. Ожидание завершения (см. §8).

## 5. Компоненты

Каждый компонент: `id`, `type`, `file`, `responsibility`, `depends_on`, `provides_to`.

```yaml
components:
  - id: container
    type: DI container
    file: internal/di
    responsibility: factory of clients/svcs/stores
    provides_to: [main]

  - id: loader_config
    type: config loader
    file: internal/trading_system (LoadRobotConfig)
    responsibility: parse robot+strategy config
    provides_to: [main]

  - id: logger
    type: zap rotating logger
    file: internal/trading_system/helper
    responsibility: structured logging
    provides_to: [main, engine_sink]

  - id: robot_service
    type: status service
    file: internal/trading_system/robot_service.go
    responsibility: robot status running/error/stopped (R1)
    depends_on: [store]
    provides_to: [main]

  - id: run_manager
    type: run lifecycle service
    file: internal/trading_system/run_manager.go
    responsibility: run status started/running/stopped/crashed (R2)
    depends_on: [store]
    provides_to: [main]

  - id: store
    type: DB access
    file: internal/store
    responsibility: PostgreSQL persistence
    provides_to: [robot_service, run_manager, engine_sink, engine_restore, metrics]

  - id: order_placer
    type: broker order wrapper
    file: internal/trading_system/order_management/order_placer.go
    responsibility: place order via finam grpc, wrap call in OrderPlaceTimeout
    depends_on: [finam_client]
    provides_to: [strategy]

  - id: strategy
    type: trading logic
    file: internal/trading_system/strategies/futures/universal_classic/universal_classic.go
    responsibility: HandleCandle(history,candle); checks ctx.Err(); places orders; emits events
    calls: [order_placer, emitter]
    implements: [PositionEventEmitterSetter, PositionRestorer]
    provides_to: [engine]

  - id: engine_sink
    type: event sink (persistence)
    file: internal/trading_system/engine/sink.go
    responsibility: persist positions/orders to store; threshold escalation defaultSinkErrorThreshold=5
    depends_on: [store]
    receives_from: [strategy via emitter, engine via SetFailureHandler]

  - id: engine
    type: core engine
    file: internal/trading_system/engine/engine.go
    responsibility:
      - keep local M1 history (LatestCandlesProvider/AssetService)
      - call strategy.HandleCandle per candle
      - threshold escalation of strategy errors defaultStrategyErrorThreshold=5
      - expose errCh; stop on ctx.Done
    injects:
      - emitter into strategy (SetPositionEventEmitter)
      - failure handler into sink (SetFailureHandler)
    provides_to: [main via errCh]
    receives_from: [price_provider via SendPrice]

  - id: engine_restore
    type: startup recovery
    file: internal/trading_system/engine/restore.go
    responsibility: restore open positions from DB before trading
    depends_on: [store, strategy]

  - id: price_provider
    type: realtime candles stream
    file: internal/price/provider/realtime_provider.go
    responsibility: stream candles; on outer ctx.Done calls Stop() via watcher
    provides_to: [engine via Subscribe]
    depends_on: [finam_client]

  - id: metrics
    type: prometheus server
    file: internal/monitoring
    responsibility: expose /metrics
    depends_on: [store]
```

## 6. Связи (data flow)

Формат: `source -> target : channel/mechanism : payload`.

```yaml
data_flow:
  - price_provider -> engine : Subscribe/SendPrice : *store.PriceCandle
  - engine -> strategy : method call HandleCandle : (ctx, *PriceHistory, *PriceCandle) -> error
  - strategy -> order_placer : method call PlaceOrder : (ctx, side, symbol, size)
  - strategy -> engine_sink : methods OnOrderPlaced/OnPositionOpened/OnPositionClosed : events
  - engine_sink -> store : SQL : positions/orders rows
  - engine -> engine_sink : SetFailureHandler(func(error)) : escalation callback
  - engine -> main : errCh <-chan error : fatal/startup error or closed(nil)
  - main -> engine, price_provider : ctx.cancel() : shutdown signal
  - main -> robot_service/run_manager -> store : status updates
  - metrics -> main : startMetricsServer goroutine (fire-and-forget)
```

Текстовое представление направления данных:

```
RealTime Provider ──Bar──▶ Engine ──HandleCandle──▶ Strategy
                                                        │
              OrderPlacer ◀──PlaceOrder───────────────┘
              Strategy ──events──▶ StoreEventSink ──> БД
              Engine ──SetFailureHandler──▶ StoreEventSink   (эскалация ↻)
              Engine ──errCh──▶ main
              main ──ctx.cancel()──▶ Engine, RealTime Provider
              main ──RobotService/RunManager──> БД (статусы)
```

## 7. Интерфейсы компонентов

Формат: `name` / `file` / `methods` / `role` / `implemented_by` / `consumed_by`.

### 7.1 Ядро движка

```yaml
interfaces:
  - id: engine_Engine
    file: internal/trading_system/engine/engine.go
    methods:
      - "Run(ctx context.Context, symbol string) <-chan error"
    role: point of entry to engine; returns error channel
    implemented_by: *engine (concrete)
    consumed_by: main

  - id: engine_Strategy
    file: internal/trading_system/engine/strategy.go
    methods:
      - "Name() string"
      - "HandleCandle(ctx context.Context, history *PriceHistory, latestCandle *store.PriceCandle) error"
    role: trading logic hook consumed per candle
    implemented_by: *universal_classic.FuturesUniversalClassic
    consumed_by: engine.run (calls HandleCandle)

  - id: engine_PositionEventEmitter
    file: internal/trading_system/engine/events.go
    methods:
      - "OnOrderPlaced(ctx context.Context, ev OrderPlacedEvent)"
      - "OnPositionOpened(ctx context.Context, ev PositionOpenedEvent)"
      - "OnPositionClosed(ctx context.Context, ev PositionClosedEvent)"
    role: strategy -> persistence event sink (R3)
    implemented_by: *engine.StoreEventSink
    consumed_by: strategy (via injected emitter)

  - id: engine_PositionEventEmitterSetter
    file: internal/trading_system/engine/events.go
    methods:
      - "SetPositionEventEmitter(em PositionEventEmitter)"
    role: optional; engine injects sink into strategy
    implemented_by: *universal_classic.FuturesUniversalClassic
    consumed_by: engine.Run (type-assert + inject)

  - id: engine_PositionRestorer
    file: internal/trading_system/engine/restore.go
    methods:
      - "RestorePosition(ctx context.Context, order *orders.Order, state *orders.OrderState) error"
    role: inject recovered open position into strategy before trading (R3.4)
    implemented_by: *universal_classic.FuturesUniversalClassic
    consumed_by: engine.RestoreOpenPositions

  - id: engine_RobotEventSink
    file: internal/trading_system/engine/sink.go
    methods: (alias of engine_PositionEventEmitter)
      - "OnOrderPlaced/OnPositionOpened/OnPositionClosed"
    role: persistence sink contract; engine injects as emitter + failure handler
    implemented_by: *engine.StoreEventSink
    consumed_by: engine.Run, strategy

  - id: storeEventSink_failureHandler  (ad-hoc, через type-assert)
    file: internal/trading_system/engine/sink.go
    methods:
      - "SetFailureHandler(fn func(error))"
    role: engine wires sink escalation threshold; not a declared interface, used via struct/type-assert
    implemented_by: *engine.StoreEventSink
    consumed_by: engine.Run (type-assert `interface{ SetFailureHandler(func(error)) }`)
```

### 7.2 Торговля

```yaml
interfaces:
  - id: order_management_OrderPlacer
    file: internal/trading_system/order_management/order_placer.go
    methods:
      - "PlaceOrder(ctx context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error)"
    role: place buy/sell order via broker grpc
    implemented_by: *order_management.orderPlacer
    consumed_by: strategy
```

### 7.3 Finam client (внешний; структурно удовлетворён `github.com/Ruvad39/go-finam-grpc`)

```yaml
interfaces:
  - id: client_LatestCandlesProvider
    file: internal/finam/client/latest_candles_provider.go
    methods:
      - "ForLastDays(ctx context.Context, symbol string, timeframe marketdata.TimeFrame, days int64) ([]*store.PriceCandle, error)"
    role: historical M1 candles for engine warmup
    implemented_by: *provider.latestCandlesProvider (via NewLatestCandlesProvider)
    consumed_by: engine (getHistory)

  - id: client_AssetService
    file: internal/finam/client/services.go
    methods:
      - "GetTime(ctx context.Context) (time.Time, error)"
      - "GetExchanges/GetAssets/GetAsset/GetAssetParams/GetSchedule(ctx, …) (…, error)"
    role: broker time + asset metadata
    implemented_by: *finam.AssetServiceClient (grpc)
    consumed_by: engine (GetTime)

  - id: client_OrderService (частично используется order_placer)
    file: internal/finam/client/services.go
    methods (выборочно):
      - "PlaceOrder(ctx context.Context, order *orders.Order) (*orders.OrderState, error)"
      - "NewBuyOrder(accountId, symbol string, quantity int) *orders.Order"
      - "NewSellOrder(accountId, symbol string, quantity int) *orders.Order"
    role: order placement primitives
    consumed_by: order_management.orderPlacer
```

### 7.4 Провайдер цен

```yaml
interfaces:
  - id: provider_RealtimePriceSubscriber
    file: internal/price/provider/realtime_provider.go
    methods:
      - "SendPrice(ctx context.Context, price *store.PriceCandle)"
    role: sink of streamed candles
    implemented_by: *engine.engine (SendPrice)
    consumed_by: provider (per subscriber goroutine)

  - id: provider_BarStreamer
    file: internal/price/provider/realtime_provider.go
    methods:
      - "Start()"
      - "Close()"
    role: low-level candle stream
    consumed_by: provider

  - id: provider_BarStreamCreator
    file: internal/price/provider/realtime_provider.go
    methods:
      - "NewBarStreamWithChannel(ctx context.Context, symbol string, timeframe marketdata.TimeFrame) (BarStreamer, <-chan *store.PriceCandle)"
    role: factory of bar stream
    consumed_by: provider.Run
```

### 7.5 Контракты внедрения (движок зависит через type-assert — важно для разбора)

```yaml
engine_type_asserts:
  - condition: "strategy implements PositionEventEmitterSetter"
    action: inject sink as emitter into strategy
  - condition: "strategy implements PositionRestorer"
    action: restore open positions from DB before Run
  - condition: "sink implements interface{ SetFailureHandler(func(error)) }"
    action: wire persistence failure escalation -> engine.escalate
```

Следствие: `engine.Engine` и `universal_classic` связаны слабо — движок не зависит от конкретной
стратегии, стратегия не обязана реализовывать опциональные хуки; их наличие проверяется в рантайме.

## 8. Жизненный цикл: остановка (graceful shutdown)

`main` входит в **цикл завершения** (`for { select {...} }`), ожидая одно из трёх событий:

```yaml
shutdown_loop: for { select { ... } }
cases:
  sigCh(1st): cancel(); reason="stopped by signal"; arm stopTimer=GracefulShutdownTimeout
  sigCh(2nd): return (forced)
  errCh err!=nil: Finish(RobotRunCrashed)+MarkError -> return (robot=error)
  errCh ok==false: Finish(RobotRunStopped)+MarkStopped -> return (drain completed)
  stopTimer: return (forced exit)
error_model:
  strategy: single HandleCandle errors logged; N consecutive (default 5) -> errCh -> robot error
  sink: N consecutive persistence failures (default 5) -> onFatal -> engine stops
  cancel: ctx.Canceled/DeadlineExceeded treated as clean stop, NOT a failure
```

Описание:
- Первый сигнал → `cancel()` (единый механизм: движок выходит по `ctx.Done()`, провайдер цен — через
  наблюдателя, вызывающего `Stop()`), включается таймер `config.GracefulShutdownTimeout`.
- `main` **не выходит сразу** — ждёт закрытия `errCh` (барьер graceful drain), затем финализирует статусы.
- Ошибка отмены контекста в `HandleCandle` (`context.Canceled`/`DeadlineExceeded`) считается штатной
  остановкой, а не сбоем.
- Повторный сигнал либо истечение таймера → принудительный выход.

## 9. Ключевые свойства

- **Единая точка остановки через контекст**: движок и провайдер цен завершаются отменой одного `ctx`.
- **Graceful drain**: завершение статусов робота выполняется только после реальной остановки движка,
  с лимитом по времени.
- **Пороговая эскалация** на двух уровнях (стратегия и персистентность сделок) закрывает слепые зоны
  «робот running при мёртвой стратегии».
- **Композиция вручную**: стратегия жёстко завязана (`universal_classic`) через константы конфига —
  смена стратегии требует правки кода, а не инверсии управления через контейнер.
