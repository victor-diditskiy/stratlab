# AsyncBus — асинхронная шина торгового пути

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [event-delivery/r01](../../spec/contracts/event-delivery/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Асинхронная шина доставки событий между стратегией и per-роботным воркером. Разделяет «кто решил» (стратегия) и «кто исполнил» (фасад), снимая движок с критического пути заявок. Задачи: t-22, t-26 (dedup).

## 1. Роль и модель

Каждое торговое событие несёт явный `account_id`; worker и process subscribers проверяют scope до
enqueue/apply. Шина не выводит владельца из robot ID, comment или display label и не создаёт общий
account-wide trading lock.

- `AsyncBus` — **общий** ресурс процесса (владеет `Bootstrap`), поверх него `InMemoryBus` — простая очередь/воркер.
- На каждого робота регистрируется **свой воркер** (`RegisterRobot`), который доставляет события обработчику-фасаду.
- Стратегия **публикует** `StrategySignal` — движок не блокируется ответом и не знает об исполнении.

```mermaid
classDiagram
    direction TB
    class AsyncBus {
        +RegisterRobot(robotID, h, onFatal)
        +UnregisterRobot(robotID)
        +Publish(ev)
        +Close(ctx, timeout)
    }
    class InMemoryBus {
        + очередь доставки + воркер per-робот
        + dedup / backpressure
    }
    Strategy ..> AsyncBus : публикует StrategySignal
    AsyncBus --> InMemoryBus : очередь/воркер
    AsyncBus ..> RobotPositionFacade : доставка → onStrategySignal
```

## 2. Ключевые свойства

- **Per-робот воркер** — роботы не делят очередь; краш обработчика изолирован и не тормозит соседей.
- **onFatal** — фатальная ошибка обработчика приводит к крашу *своего* робота (recover на границе воркера), не процесса целиком.
- **dedup** — шина гасит дублирующие события (t-26), чтобы один сигнал не породил повторное размещение.
- **backpressure / Close(ctx, timeout)** — при остановке процесса очередь корректно дренируется с таймаутом.

## 3. Место в потоке

Полный торговый путь (движок → стратегия → шина → воркер-фасад → исполнитель) — в [architecture.md](architecture.md#4-модель-исполнения-control-plane--data-plane) и [runner.md](runner.md). Фасад-воркер — в [position-facade.md](position-facade.md).

## 3a. Подписчики потоков счёта (Order/Trade события, t-32/t-34)

Помимо `AsyncBus`, пакет `events` описывает **два подписчика потоков счёта** (не in-memory шина, а доставка от
провайдеров стримов через очередь/воркера на подписчика):

- `AccountOrderSubscriber` (`SendOrderState` → `OrderStateEvent`) — поток **заявок** счёта, реализация
  `OrderStreamHandler` ([order-management.md](order-management.md)).
- `AccountTradeSubscriber` (`SendTrade` → `TradeEvent`) — поток **сделок** счёта (трейд-лента), реализация
  `TradeStreamHandler` ([order-management.md](order-management.md#6-трейд-лента-только-исполнения-t-34)).

`TradeEvent` несёт факт исполнения от брокера (источник истины трейд-ленты): `trade_id` (ключ идемпотентности — пара `(account_id, trade_id)`), `order_id` (атрибуция), `comment` (метка `robotID:positionID:side`), `price` (`float64`) и `size`
(`decimal`, дробный размер), `side` (только хранение), `transact_at`.

```mermaid
classDiagram
    direction LR
    class TradeStreamProvider
    class TradeStreamHandler {
        +SendTrade(ctx, ev)
    }
    class PositionBook {
        +ApplyTrade(ctx, ev)
    }
    TradeStreamProvider ..> TradeStreamHandler : доставляет TradeEvent (AccountTradeSubscriber)
    TradeStreamHandler ..> PositionBook : маршрутизирует → ApplyTrade (трейд-лента)
```

Оба обработчика — единые на счёт (процесс-уровень): стримы заявок/сделок поднимаются один раз на жизнь процесса и
гасятся при остановке (OrderStream, затем TradeStream — в `main.go`).

Order/trade events передают canonical `OrderRef`; typed O/E provenance сохраняется через очередь.
Отвергнутое foreign/unknown событие не создаёт segment, fact или новый worker.

## 4. Связанные

- [position-facade.md](position-facade.md) — воркер, получающий события.
- [executor.md](executor.md) — исполнитель, вызываемый воркером inline.
- [order-management.md](order-management.md#6-трейд-лента-только-исполнения-t-34) — потоки заявок/сделок счёта.
- Задачи: t-22 (каркас шины), t-26 (метрики пути + dedup), t-32 (AccountOrderSubscriber), t-34 (AccountTradeSubscriber/трейд-лента).
