# Domain skill: trading-executor (исполнитель заявок робота)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [order-management/r01](../../../spec/contracts/order-management/r01.md), [risk-admission/r01](../../../spec/contracts/risk-admission/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

_Для AI-агента. Обновлено: 2026-10-02 (t-63: scope guards и OrderRef)._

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
    PlaceOrderWithComment(ctx context.Context, expectedAccount string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error)
}

// персист заявки в finam_orders (реализуется *store.OrderStore)
type orderStore interface {
    ValidatePositionScope(ctx context.Context, accountID, positionID, robotID string) error
    CheckLegacyPosition(ctx context.Context, accountID, positionID string) error
    CreateOrderRef(ctx context.Context, accountID string, o *store.FinamOrder) (types.OrderRef, bool, error)
}
```

Метрики — `metricsRecorder` (ExecutionRequested/Succeeded/Failed, OrderPlaceObserve; по умолчанию no-op).
Executor общий на процесс; атрибуция метрик берётся из каждого запроса.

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

1. **Проверки до эффекта:** `ValidatePositionScope` и `CheckLegacyPosition` в `Place` и `PlaceRetry`.
   Отказ возвращает error до RPC. Затем короткий lock `mu` — дедуп `Place` ДО сети (AC-RACE.1).
   Дубль RequestID → `(nil, nil)` (воркер трактует
   как «результат уже применён», ничего не делает).
2. **Вне лока — размещение у брокера** `PlaceOrderWithComment` (таймаут `config.OrderPlaceTimeout`,
   латентность — `order_place_duration`). Comment-метка = `robotID:positionID:side` (треб. 12g).
   - Ошибка брокера (заявка НЕ ушла) → `ExecutionResult{Success:false, Critical:false, Reason}` — НЕ
     ошибка цепочки; воркер применит draft→failed (AC-ERR.1), робот жив.
3. **Вне лока — персист заявки** `persistOrder` (`CreateOrderRef`, canonical identity + payload).
   - Сбой сохранения при уже размещённом ордере → **КРИТИЧНО** (рассинхронизация: ордер без записи):
     `ExecutionResult{Success:false, Critical:true, Reason}` (AC-ERR.3/7). Сам Executor НЕ останавливает
     робота (K1) — признак `Critical` интерпретирует воркер/фасад per-робот.
4. **Успех** — `ExecutionResult{Success:true, OrderRef, OrderID, FilledQuantity}`: принята + сохранена.

Отказы scope/legacy до RPC возвращают error; исход брокера и ошибка persist после успешного RPC —
`ExecutionResult`. Post-RPC persist failure, включая cancellation, остаётся `Critical`, без повторного Place.

## Семантика ExecutionResult (важно!)

| Поле | Смысл |
|---|---|
| `Success` | «ордер размещён/принят» — НЕ гарантия fill (FilledQuantity может быть 0/partial) |
| `Critical` | ордер У брокера, но НЕ сохранён в `finam_orders` → воркер/фасад останавливает ТОЛЬКО своего робота |
| `RequestID` | эхо из запроса — PM/сегмент коррелирует результат с pending по нему |
| `OrderRef` | account + canonical UUID + раздельные broker O/E; сквозная ссылка для apply/recovery |
| `OrderID` | исходный broker O; при E-only пуст, никогда не подменяется ExecID |

## Ordering и место в цепочке
Call path: воркер → `Place(inline)` → возврат результата → `HandleExecutionResult` в сегменте.
См. [[trading-position]] (книга/сегмент) и [[async-bus]] (воркер). Порядок S1→e1→S2→e2 гарантирует
FIFO-воркер робота (а не шина).

## Грабли
- `RequestID` утрачивать нельзя — рвётся корреляция сигнал→исполнение (A1).
- Различай pre-RPC guard error и post-RPC `Critical`; последний останавливает затронутого робота.
- Не держи mutex/DB transaction поверх RPC; независимые robot/account не сериализуются глобально.
- `OrderID` не глобальный ключ; typed identity и unknown refusal — [[store]] и
  [broker contract](../../../docs/robot/broker-id-contract.md). Placement-unknown resolver остаётся t-58.
- Comment-метка критична для восстановления позиции через поиск брокерской заявки (треб. 26a).
- Общий Executor на процесс: не держать per-роботного состояния в полях (кроме `seen`).

## Тестирование
- Unit: дедуп по RequestID (AC-RACE.1), исходы успех/отказ брокера/критический персист (AC-ERR.1/3/7) —
  через inline `Place` + фейк `orderPlacer`; `orderStore` — по репо-конвенции реальная БД (если не фейк).
- Интеграция: через воркер (`async_worker_integration_test.go`) — см. [[async-bus]].
