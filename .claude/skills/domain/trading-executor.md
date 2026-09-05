# Domain skill: trading-executor (исполнитель заявок робота)

_Для AI-агента. Обновлено: 2026-09-03 (после T-22: Executor вызывается воркером робота inline)._

## Суть домена
`Executor` — **единственный исполнитель заявок** торгового пути робота (треб. 12). Принимает от воркера
робота готовый `ExecutionRequest` (уже прошёл гейты сегмента и создание draft), размещает ордер у
брокера, персистит заявку в `finam_orders` и возвращает **исход как value-object** — без публикации
отдельного события-результата.

⚠️ **Ключевое после T-22:** Executor **НЕ подписчик** `execution.request` и **не публикует**
`execution.result`. Он вызывается **inline** воркером робота через публичный `Place(ctx, req)`.

## Место в коде

| Компонент | Файл |
|---|---|
| `Executor`, `Place`, `persistOrder` | `internal/trading_robot/executor/executor.go` |
| Типы `ExecutionRequest`/`ExecutionResult` | `internal/events/types.go` |
| Контракт вызова (фасад→воркер→executor) | `internal/trading_robot/position/facade.go` (`orderExecutor`) |

## Контракты (узкие интерфейсы, определяются там же где используются)

```go
// метка comment = robotID:positionID:side формирует Executor (единственный, кто знает)
type orderPlacer interface {
    PlaceOrderWithComment(ctx context.Context, side v1.Side, symbol string, size int, comment string) (*orders.Order, *orders.OrderState, error)
}

// персист заявки в finam_orders (реализуется *store.OrderStore)
type orderStore interface {
    CreateOrder(ctx context.Context, o *store.FinamOrder) (string, error) // ключ идемпотентности — order_id
}
```

Метрики — `metricsRecorder` (ExecutionRequested/Succeeded/Failed, OrderPlaceObserve; по умолчанию no-op).
Общий на процесс (A2): метрики процессные; per-роботная семантика общего Executor — будущий задел (T-24).

## Структура Executor

```go
type Executor struct {
    placer  orderPlacer
    orders  orderStore
    logger  *zap.Logger
    metrics metricsRecorder
    mu      sync.Mutex
    seen    map[uuid.UUID]struct{} // RequestID -> уже обработан (идемпотентность AC-RACE.1)
}
```

`seen` — сквозной дедуп по `RequestID` (at-least-once, один requestID = один ордер).

## Поток `Place(ctx, req)` (executor.go)

1. **Короткий lock `mu` — дедуп ДО сети (AC-RACE.1).** Дубль RequestID → `(nil, nil)` (воркер трактует
   как «результат уже применён», ничего не делает).
2. **Вне лока — размещение у брокера** `PlaceOrderWithComment` (таймаут `config.OrderPlaceTimeout`,
   латентность — `order_place_duration`). Comment-метка = `robotID:positionID:side` (треб. 12g).
   - Ошибка брокера (заявка НЕ ушла) → `ExecutionResult{Success:false, Critical:false, Reason}` — НЕ
     ошибка цепочки; воркер применит draft→failed (AC-ERR.1), робот жив.
3. **Вне лока — персист заявки** `persistOrder` (`CreateOrder` в `finam_orders`).
   - Сбой сохранения при уже размещённом ордере → **КРИТИЧНО** (рассинхронизация: ордер без записи):
     `ExecutionResult{Success:false, Critical:true, Reason}` (AC-ERR.3/7). Сам Executor НЕ останавливает
     робота (K1) — признак `Critical` интерпретирует воркер/фасад per-робот.
4. **Успех** — `ExecutionResult{Success:true, OrderID, FilledQuantity}` (12d: success = принята + сохранена).

`Place` **не возвращает error**: все исходы (в т.ч. отказ брокера/критический персист) — детерминированные
бизнес-исходы в `ExecutionResult`. Error из `Place` быть не должно.

## Семантика ExecutionResult (важно!)

| Поле | Смысл |
|---|---|
| `Success` | «ордер размещён/принят» — НЕ гарантия fill (FilledQuantity может быть 0/partial) |
| `Critical` | ордер У брокера, но НЕ сохранён в `finam_orders` → воркер/фасад останавливает ТОЛЬКО своего робота |
| `RequestID` | эхо из запроса — PM/сегмент коррелирует результат с pending по нему |
| `OrderID` | биржевой id заявки (ключ идемпотентности `finam_orders.order_id`) |

## Ordering и место в цепочке
Call path: воркер → `Place(inline)` → возврат результата → `HandleExecutionResult` в сегменте.
См. [[trading-position]] (книга/сегмент) и [[async-bus]] (воркер). Порядок S1→e1→S2→e2 гарантирует
FIFO-воркер робота (а не шина).

## Грабли
- `RequestID` утрачивать нельзя — рвётся корреляция сигнал→исполнение (A1).
- **НЕ возвращать error из `Place`** — ошибки брокера/персиста выражать через `ExecutionResult`
  (иначе воркер сочтёт их ошибкой цепочки и остановит робота, хотя нужно только draft→failed).
- Comment-метка критична для восстановления позиции через поиск брокерской заявки (треб. 26a).
- Общий Executor на процесс: не держать per-роботного состояния в полях (кроме `seen`).

## Тестирование
- Unit: дедуп по RequestID (AC-RACE.1), исходы успех/отказ брокера/критический персист (AC-ERR.1/3/7) —
  через inline `Place` + фейк `orderPlacer`; `orderStore` — по репо-конвенции реальная БД (если не фейк).
- Интеграция: через воркер (`async_worker_integration_test.go`) — см. [[async-bus]].
