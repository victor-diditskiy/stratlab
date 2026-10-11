# Domain skill: async-bus (асинхронная доставка торгового пути робота)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [event-delivery/r01](../../../spec/contracts/event-delivery/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

_Для AI-агента. Обновлено: 2026-09-03 (T-22: per-робот очередь/воркер вместо синхронной шины V-21)._

## Суть домена
Асинхронная in-memory доставка сигналов стратегии до торгового пути робота. **Каждый робот имеет
собственную очередь и ровно одного воркера-горутину.** `Publish(signal)` роутит событие по `RobotID`
в очередь робота, НЕ блокируя издателя; воркер обрабатывает сигналы строго по одному (FIFO + chain-gate).

Заменяет синхронную `InMemoryBus` (V-21) на торговом пути. Синхронная `InMemoryBus` остаётся только для
бектест/сравнительного харнесса `cmd/strategy_comparison_tests` (не удалять).

## Место в коде

| Компонент | Файл |
|---|---|
| `AsyncBus`, `robotQueue`, `SignalHandler`, `FatalHandler`, `asyncMetrics` | `internal/events/async_bus.go` |
| События `StrategySignal`/`ExecutionRequest`/`ExecutionResult`/`PositionEvent` | `internal/events/types.go` |
| Контракт владения воркером (фасад) | `internal/trading_robot/position/facade.go` (`workerBus`) |

## Ключевые контракты

```go
// обработчик одного сигнала в воркере робота = вся цепочка исполнения
// (Signal → PM(pending+draft) → PlaceOrder(+persist) → применение результата)
type SignalHandler func(ctx context.Context, sig *StrategySignal) error

// колбэк критической ошибки воркера ОДНОГО робота (эскалация per-робот через фасад владельца)
type FatalHandler func(err error)
```

Возврат `SignalHandler` **и есть ack in-flight**: chain-gate диспатчит следующий сигнал символа только
после него. Размещение воркер исполняет внутри обработчика → блокируется только воркер своего робота
(AC-HAPPY.4, единой серийной точки нет).

## Структура

```go
type AsyncBus struct {
    baseCtx context.Context   // корень воркеров; отмена на Close-таймауте даёт in-flight увидеть ctx.Done()
    cancel  context.CancelFunc
    mu      sync.Mutex
    robots  map[string]*robotQueue
    closed  bool
    metrics asyncMetrics
}

type robotQueue struct {
    robotID  string
    handler  SignalHandler
    onFatal  FatalHandler
    ctx      context.Context
    metrics  asyncMetrics
    mu       sync.Mutex
    queue    []*StrategySignal // FIFO, растёт (без дропов, треб. 13)
    closing  bool
    drainAll bool              // Close: дренировать всю очередь; Stop: только текущий
    stop, done, ready chan struct{}
}
```

## Жизненный цикл

- `NewAsyncBus(ctx, logger)` — создаёт шину (корень воркеров). *not* блокирующий.
- `RegisterRobot(robotID, handler, onFatal)` — создаёт очередь+воркера, запускает `go rq.run()`.
  Повторная регистрация до `UnregisterRobot` → ошибка (нет двойной доставки). Пустой robotID/handler — ошибка.
  `onFatal` опционален в сигнатуре, но фасад-владелец ОБЯЗАН его передать (AC-ERR.8).
- `UnregisterRobot(robotID)` — стоп воркера одного робота: текущий in-flight доигрывается, очередь
  отбрасывается, робот удаляется из роутера (AC-EDGE.12). Синхронна (ждёт `<-done`).
- `Close(ctx, timeout)` — стоп приёма всех роботов, полный drain всех очередей, ожидание воркеров in
  пределах timeout; по таймауту отменяет корневой ctx (in-flight видит ctx.Done — восстановимый выход
  AC-ERR.6). Идемпотентна.

## Publish — роутинг и backpressure (async_bus.go)

```go
func (b *AsyncBus) Publish(ctx context.Context, ev Event) error
```
- Принимает только `*StrategySignal`; иные типы (напр. `position.updated`) — no-op (A2, AC-EDGE.9).
- Роутит по `sig.RobotID` в очередь робота через `rq.enqueue` — **без ожидания воркера, без потерь**
  (накопление HOLD, треб. 13; издатель не блокируется, дропы ЗАПРЕЩЕНЫ).
- Пустой/чужой/неизвестный/неактивный RobotID → ignored (AC-EDGE.1/2, K5).
- После `Close` → error (приём остановлен).

## Воркер: FIFO + chain-gate (run/popNext)

Воркер обрабатывает по одному сигналу до ack, затем берёт следующий. При Stop (без drain) новых сигналов
не берёт — завершается после текущего, отбрасывая очередь; при Close (drainAll) — дорабатывает всю очередь.

**Ошибка обработчика (AC-ERR.8):** трактуется как КРИТИЧЕСКАЯ потеря in-flight состояния (draft/pending/
заявка/порядок) — воркер логирует, зовёт `onFatal` (эскалация per-робот владельцу) и **прекращает
обработку сигналов робота** (`stopWorker` + return). «Логировать и продолжать» запрещено. Бизнес-исходы
(`in_flight`/`duplicate_open`/`no_position`, отказ брокера) — НЕ ошибки: они обрабатываются внутри
`SignalHandler` детерминированно и возвращаются как nil.

## Метрики (asyncMetrics, AC-HAPPY.13)

Узкий интерфейс, реализуется `monitoring.TradingRecorder`, внедряется `SetAsyncMetrics` (ДО
`RegisterRobot`). По умолчанию no-op. **Drop-счётчиков нет** (дропы отменены):

| Метод | Метрика | Тип |
|---|---|---|
| `RobotQueueDepth(robotID, n)` | `async_robot_queue_depth{robot}` | gauge (текущая глубина: enqueue + dequeue/popNext + сброс в 0 при завершении воркера) |
| `RobotInFlight(robotID, n)` | `async_robot_in_flight{robot}` | gauge 1/0 |
| `RobotHold(robotID, n)` | `async_robot_hold{robot}` | gauge 1/0 (chain-gate удерживает) |
| `RobotApplied(robotID)` | `async_robot_applied_total{robot}` | counter |
| `RobotWorkerObserve(robotID, sec)` | `async_robot_worker_duration_seconds{robot}` | histogram |

## Ordering-гарантии
- **Внутри робота — полный порядок**: causal chain `Signal→PM→PlaceOrder→Result→применение` в одной
  горутине воркера → `S1→e1→S2→e2` гарантирован горутиной (AC-HAPPY.5/6).
- **Между роботами — независимость**: воркеры/очереди параллельны (AC-HAPPY.14).
- **Chain-gate**: следующий сигнал символа не диспатчится до ack. При одно-символьном роботе (треб. 20)
  FIFO-воркер и пер-символьный HOLD совпадают; явный целостный гейт — задел под pgqueue (in-flight lease,
  треб. 21). Дублей дополнительно режет pending-reject сегмента (см. [[trading-position]]).
- На доменном уровне свежесть решения держит стратегия (close только при открытой позиции) — см.
  [[trading-strategy]].

## Интеграция: main.go (композиция/остановка)
1. `asyncBus := events.NewAsyncBus(ctx, logger)`.
2. `facade = position.NewRobotPositionFacade(book, asyncBus, ex, ...)` — фасад ВЛАДЕЕТ воркером.
3. `asyncBus.SetAsyncMetrics(rec)` ДО `facade.Start()` (воркер наследует счётчик).
4. `facade.Start()` ДО `engine.Run` + реального потока цен (не терять первый сигнал, AC-HAPPY.10).
5. **Порядок остановки (треб. 12/п.2):** `asyncBus.Close(ctx, GracefulShutdownTimeout)` ДО
   `RunManager.Finish`/`MarkStopped` — закрытие `errCh` движка больше НЕ гарантирует доигранную
   in-flight асинхронного воркера. По таймауту — восстановимый выход (AC-ERR.6).

## Грабли
- НЕ дропать сигналы при переполнении — накапливать (drop отменён).
- НЕ ставить единую серийную точку исполнения на всех роботов (P2 отменена).
- НЕ делать `execution.request`/`execution.result` публичными async-хопами (цепочка в воркере).
- НЕ удалять синхронную `InMemoryBus` — нужна бектесту `cmd/strategy_comparison_tests`.
- `SignalHandler` обязан дожидаться полного применения результата ДО возврата (возврат = ack).
- Reset-гейт: после `UnregisterRobot`/`Close` повторные сигналы робота игнорируются — не обрабатывать их
  вручную.
- Сброс `RobotQueueDepth` в 0 при завершении воркера (иначе gauge устаревает после drain).

## Тестирование
- Unit (`async_bus_test.go`): роутинг по RobotID, игнор пустого/чужого/неизвестного, Start/Stop/повторный
  Start, chain-gate (удержание до ack), накопление без потерь, эскалация ошибки цепочки, Close/drain и
  timeout, позиция.updated no-op, gauge глубины на dequeue/drain.
- Интеграция через воркер (`async_worker_integration_test.go`): open/close, сбои, graceful shutdown —
  см. [[trading-position]].

## Provenance брокерского trade stream (T-53)

Source generation события фиксируется копией до помещения в асинхронную очередь.
Чтение текущего generation в consumer после reconnect ошибочно приписывает queued G1 к G2.
Legacy событие без provenance сохраняет NULL generation; проверка —
`TestT53QueuedLiveTradeKeepsSourceGeneration` в order_stream.
