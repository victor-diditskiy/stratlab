# Domain skill: order-management (размещение заявок и поток заявок счёта)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [order-management/r01](../../../spec/contracts/order-management/r01.md), [account-reconciliation/r01](../../../spec/contracts/account-reconciliation/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-10-02 (t-63: account provenance и typed attribution)._

## Суть домена
Управление биржевыми заявками робота на уровне **эмитента заявок** (`order_management`) и **потока
событий заявок счёта** (`order_stream`). Это транспорт/сервисный слой над Finam gRPC; сама семантика
«принять/сохранить/исполнить» заявку робота живёт выше — в [[trading-executor]].

## Часть 1. OrderPlacer (`internal/trading_robot/order_management/order_placer.go`)

```go
//go:generate mockgen -destination=mock/order_placer_mock.go -package=mock -source=$GOFILE
type OrderPlacer interface {
    PlaceOrder(ctx context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error)
    PlaceOrderWithComment(ctx context.Context, expectedAccount string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error)
    GetOrders(ctx context.Context, accountId string) (*orders.OrdersResponse, error)
}
```
- `NewOrderPlacer(finamClient, account)` — реализация поверх Finam `OrderServiceClient`.
- `PlaceOrderWithComment` — метка `order.Comment = robotID:positionID:side` (треб. 12g, AC-HAPPY.17):
  критична для восстановления позиции через поиск брокерской заявки на старте (треб. 26a).
- `PlaceOrder` без comment — для независимых потребителей (напр. исследовательский `filtered_trend_v1`).
- `place(ctx, order)` — оборачивает вызов в `context.WithTimeout(ctx, config.OrderPlaceTimeout)`,
  чтобы стратегия не висела в ожидании исполнения.
- `GetOrders(accountID)` — чтение заявок счёта (для восстановления позиции, треб. 26a-i).
- Мок: `internal/trading_robot/order_management/mock/order_placer_mock.go`; targeted mockgen по plan.

Потребитель: `Executor` ([[trading-executor]]) берёт узкий `orderPlacer` (только
`PlaceOrderWithComment`), формирует comment сам (единственный, кто знает robotID/positionID/side).

## Часть 2. OrderStreamProvider (`internal/trading_robot/order_stream/order_stream_provider.go`)

Поток событий заявок СЧЁТА (process-wide, per-accountID — не per-робот):
- `Start(accountID, onLost)` — поднимает `accountStream` для счёта (идемпотентно), подписывает
  process-хендлер заявок. Жизнь привязана к `p.ctx` (гасится process-level `Stop()`).
- `Subscribe(subscriber, account)` — подписка на поток счёта; идемпотентно для `(subscriber, account)`.
- `accountStream` — per-счёт стрим: `evChan`, `subscribers`, `onLost`, `runReader`, `reconnect`
  (`ReconnectConfig`: `InitialBackoff` 1s, `MaxBackoff` 30s, `MaxAttempts` 5, наследуется из `WithReconnect`).
- `runReader`/`reconnect` — по образцу ценового провайдера (см. [[price-provider]]): разрыв → backoff,
  `emitLost`/`emitExhausted`/`emitReconnected`, исчерпание → `removeStream` + `onLost` (process-wide
  эскалация: ре-арм гейтов `reconciled` ВСЕХ роботов счёта + `GetOrders`-сверка, AC-ERR-STREAM.1).
- `dispatch(ev)` доставляет события; attribution проверяет scoped typed identity и comment
  (`robotID:positionID:side`). Противоречащие источники дают conflict, comment не переопределяет owner.

## Часть 3. OrderStreamHandler и гейт reconciled — реконсиляция «брокер → книга»

`OrderStreamHandler` (`order_stream/order_stream_handler.go`) — process-синглтон на счёт: получает живой
`OrderStateEvent` (филлы/статусы) от OrderStreamProvider и через `ApplyOrderState` применяет их в ядро
`PositionBook` после проверки account/identity/owner; order status path не пишет fill-агрегаты позиции —
их единственный owner — trade apply path ([[trading-position]]).
Потребитель `ApplyOrderState`: ядро литературной реконсиляции позиций/ордеров (`internal/trading_robot/position/order_apply.go`).

Гейт **reconciled** (`position/book.go`, t-32, Раздел 3):
- per-(robotID,symbol) флаг `reconciled[symbol]`; символ сведён, когда получено событие стрима по метке
  робота ЛИБО успешная GetOrders-сверка.
- Пока не сведён — ни open, ни close НЕ размещаются (`not_reconciled` режект), т.е. торговля ждёт
  сходимости (AC-EDGE-RESTORE.9).
- `markReconciled`/`markAllReconciled` (fallback GetOrders) снимают гейт; `resetReconciled` ре-армит его
  при потере стрима (onLost) — catch-up через GetOrders с ограниченным retry (t-30 req 9).

⚠️ **При оценке «DB↔broker реконсиляции» различай уровни:**
- **order/fill-level** (реализовано): живой стрим + ApplyOrderState + reconciled-гейт + GetOrders catch-up —
  филлы атрибутируются и ложатся в книгу почти в реальном времени, «тихих» рассинхронов по заявкам нет.
- **net-position-level** (пробел): сверки Σ книг роботов по символу с **агрегатной позицией счёта**
  (`GetPositions`/портфель) в коде НЕТ — только order/филлы, но не net-позиция. Дрейф вне событий заявок
  (потерянный филл, ручная/бэк-офисная сделка, филл без метки) этим слоем не ловится.
- При постановке/оценке задачи реконсиляции — сначала инвентаризируй существующий поток синхронизации
  и явно назови, какой уровень добавляешь.

## Где живёт код
- `internal/trading_robot/order_management/order_placer.go` (+ `mock/order_placer_mock.go`)
- `internal/trading_robot/order_stream/order_stream_provider.go`
- Потребители: `internal/trading_robot/executor/executor.go` (`orderPlacer`),
  `internal/trading_robot/position/…` (восстановление через `GetOrders`), `internal/di/container.go`
  (`OrderStreamProvider()`), `internal/di/robot_process.go`.

## Грабли
- Comment сохраняется как evidence владельца, но не заменяет canonical identity/typed O/E.
- `expectedAccount` у placer и account у `GetOrders` сверяются с bound account до RPC.
- Live и recovery adapters проверяют `Order.AccountId` / `AccountTrade.AccountId` до stamping/conversion;
  чужой/пустой обязательный account отклоняется. OrderState без вложенного Order допустим только
  со scope проверенной subscription. Полный payload/credentials не логируются.
- O/E не смешиваются; E-only не создаёт O. DEC-008 — принятое evidence интеграции, не публичная
  гарантия Finam; подробности — [broker contract](../../../docs/robot/broker-id-contract.md).
- `PlaceOrder` обязан уважать `OrderPlaceTimeout` (не давать движку висеть в `HandleCandle`).
- OrderStreamProvider НЕ per-робот — один стрим/хендлер на счёт, роботы различаются меткой; не делать
  per-robot стороннее состояние на уровне стрима.
- Срок жизни стрима — к `p.ctx`, а не к ctx вызывающего `Start` (иначе зависнет при Stop).
- `make mock` не включает этот target; генерация — только разрешённой targeted командой по [[testing]].

## Тестирование
- `order_management`: мок `MockOrderPlacer`; размещение/метка проверяются через `executor_test.go`
  (`fakePlacer` c `PlaceOrderWithComment`).
- `order_stream`: юнит на reconnect-политике и маршрутизации по метке (по образцу ценового провайдера).

## Смежно
- Семантика Place/исходов/персиста — [[trading-executor]], восстановление позиций — [[trading-position]].
