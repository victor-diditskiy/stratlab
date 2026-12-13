# OrderManagement — заявки и поток счёта

> Историческая документация. Код запуска роботов удалён из share_analyzer.

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [order-management/r01](../../spec/contracts/order-management/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

`OrderPlacer` (размещение) / `OrderStreamProvider` (Finam Streaming) / `OrderStreamHandler` (атрибуция событий). Единый конвейер, который переводит заявку от размещения до финального статуса через **истину потока счёта**. Задачи: t-31/t-32, t-34/t-40 (атрибуция), t-35 (сверка DB↔broker).

## 1. Роль

Order/Trade providers принадлежат одному process account. Request account и account каждого broker
payload проверяются до conversion и применения; foreign/empty payload не штампуется локальным account.

- **OrderPlacer** — интерфейс размещения (реализация — `Executor`/`PlaceOrderWithComment`).
- **OrderStreamProvider** — подписка на стрим заявок счёта (одна на процесс, не refcount по роботам).
- **OrderStreamHandler** — применяет события стрима к сегментам книги (**подтверждение**, не команда).

## 2. Атрибуция событий

`OrderId` и `ExecId` — разные типы evidence. Атрибуция возвращает canonical `KnownOrder`/`OrderRef`;
равенство сырых строк не доказывает общую заявку, а E-only не синтезирует O. Принятое подтверждение
DEC-008 описывает поведение текущего Finam API, но не является публичной гарантией API.

События счёта не содержат «номер позиции робота» — их нужно сопоставить с сегментом через метку:

- Каждая размещаемая заявка несёт **метку** `robotID:positionID:side`.
- `OrderStreamHandler` разбирает метку и роутит событие в нужный сегмент книги.
- Совпадающий статус применяется **идемпотентно/монотонно** (по статусу; дата не участвует).

## 3. Write-through филлов

Поток счёта — **источник истины** по исполнению:

- Завершённое исполнение (`opening→open`, settled fill>0 по FILLED/terminal) — ставит `OrderStreamHandler` через идемпотентный `MarkOpen`; иначе `MarkFailed`.
- Полный fill закрытия → `closing→closed`; частичное закрытие оставляет остаток в `open`.
- Реплей/снапшот стрима обрабатывается тем же путём, что и live-события → восстановление = тот же код, что и нормальная работа.

## 4. Схема потока

```mermaid
flowchart LR
    P[OrderStreamProvider<br/>Finam Streaming] -->|реплей/снапшот + live| H[OrderStreamHandler]
    H -->|атрибуция метки robotID:positionID:side| SEG[bookSegment робота]
    SEG -->|MarkOpen / MarkFailed / ClosePosition| DB[(PostgreSQL)]
    Exec[Executor: PlaceOrderWithComment] -->|заявка + метка| Broker[(Брокер)]
```

Полная последовательность (прогрев → сходимость → работа по стриму → hit-путь) — на [position-book.md](position-book.md#4-полный-поток-прогрев-восстановление-работа).

## 5. Сверка DB ↔ брокер (t-35)

Периодическая сверка сводит `finam_orders`/`finam_positions` с фактом у брокера (GetOrders/позиции счёта). Расхождения:
- «phantom open» — в БД `open`, у брокера нет → `restorePhantomOpen → failed`.
- «pending не исполнена» — не-терминальная заявка без драфт-строки → откат/восстановление.

## 6. Трейд-лента (только исполнения, t-34)

Отдельная от статус-ленты подписка на **исполнения счёта** (`TradeStreamProvider` поверх `finam.Client` вендорного
`TradeStream`), дающая **цены фактического исполнения** для проскальзывания и доходности.
**Единственный автор метрик** (`profit`/цены исполнения/`slippage`) — трейд-лента; статус-лента метрики не пишет
(треб. 8).

Поток сделок — **процессный** (жизнь = жизнь процесса, как и поток заявок): `TradeStreamProvider` поднимается
один раз при старте (`Start`), гасится при остановке процесса — в `main.go` `proc.TradeStream.Stop()` сразу после
`proc.OrderStream.Stop()`. Потребитель — трейд-лента (`PositionBook`), а не конкретный робот, поэтому owner/refcount
по роботам отсутствует.

- **TradeStreamProvider / TradeStreaming / RealTradeStreaming** — по образцу `OrderStreamProvider`/`RealOrderStreaming`.
  `RealTradeStreaming` реализует `TradeStreaming` поверх `finam.Client.NewTradeStreamWithCallback` (Ruvad39 v0.8.1 —
  стрим-метод обёрнут): вендорный callback конвертируется в канал `TradeEvent` через `ToTradeEvent`/`convertTrade`.
  Провайдер сам управляет reconnect'ом (`reconnect ≤ MaxAttempts`, `InitialBackoff 1s → MaxBackoff 30s`), потеря потока
  → единый **process-wide** `onLost` + метрики.
- **TradeStreamHandler** (`internal/trading_robot/order_stream/`) — реализует `events.AccountTradeSubscriber`
  (метод `SendTrade`), один на счёт; маршрутизирует каждый `TradeEvent` в ядро трейд-ленты `PositionBook.ApplyTrade`.
  Проводка: `internal/di/robot_process.go` (поля `TradeStream`/`TradeHandler`, `SetTradeHandler`) + `container.go`
  (`TradeStreamProvider`).
- **TradeEvent** — событие счёта (`events/trade_event.go`): `trade_id` (ключ `(account_id, trade_id)`, совместимый replay — no-op,
  конфликт содержимого — typed refusal), `order_id`, `comment` (метка `robotID:positionID:side`), `price` (float, R4.1),
  `size` (`decimal.Decimal`, дробный, §10), `side` (только хранение), `transact_at`.
- **ApplyTrade** — применяет исполнение к позиции ([position-book.md](position-book.md#5-трейд-лента-исполнения-и-сериализация-двух-лент-t-34)):
  typed lookup O/E в своём account возвращает canonical identity и persisted owners. Метка
  `Comment` сверяется с attribution/родителями; конфликт и lookup error не допускают fallback.
  Вход/выход определяется canonical identity refs позиции; raw fallback допустим для сохранённых
  legacy rows без identity. Персист различает Inserted, compatible replay и content conflict.
  Несводимое ни одним способом — ignore с логом (чужой/ручная сделка, AC-EDGE.8).
- **Пересчёт агрегатов** — `recalcPosition`/`computeTradeLens` (`trade_apply.go`): `EntryFillPrice/ExitFillPrice` (VWAP),
  `SlippageEntry/SlippageExit = |fill − signal|`, `Profit` по фактически исполненному объёму выхода. Агрегаты
  пишутся `UpdatePositionMetrics` **только для закрытой** позиции (NULL для open/closing/draft, AC-EDGE.3).
- **Две ленты сериализуются per-position мьютексом `bookSegment`** (`posMu`, `lockPosition`): терминальная
  `closed` по статусу закрывающей заявки — мгновенно; исполненный объём/`profit`/`slippage`/сверка — на догонке
  трейдов закрывающей заявки (полнота по инварианту `Σ traded.size == order.filled_quantity`; рассинхрон после
  сходимости → ERROR + критическая эскалация, вместо тихого реверта в `open`).
- **ReconcileFromTrades** (`position/trade_recovery.go`) — одноразовое (`sync.Once`) на процесс восстановление
  исполнений счёта после рестарта: разовый pull `AccountService.GetTrades`, приведённый к `TradeEvent` через
  `ToTradeEvent`, обёрнут в общий `brokerretry.Retry` (bounded-окно ~4 попытки, `base 300ms →×2`, `cap 8s`).
  Применяется **тем же путём**, что live-стрим (`ApplyTrade`): атрибуция отсеивает сторонние, дедуп по `(account_id, trade_id)`
  не дублирует, агрегаты закрытых пересчитываются на догоне. Нефатальная деградация (AC-ERR.2): после исчерпания
  окна возвращает ошибку, робот продолжает live-обработку. Метрики `trading_trade_recovery_retried_total` /
  `trading_trade_recovery_duration_seconds`.

```mermaid
flowchart LR
    TP[TradeStreamProvider<br/>NewTradeStreamWithCallback] -->|TradeEvent: trade_id/order_id/comment| H[TradeStreamHandler<br/>AccountTradeSubscriber]
    H -->|SendTrade| AT[ApplyTrade]
    AT -->|атрибуция order_id → метка / классификация| SEG[bookSegment робота]
    SEG -->|персист по account_id + trade_id| FT[(finam_trades)] -->|recalcPosition: VWAP/profit/slippage| FP[(finam_positions)]
    GR[ReconcileFromTrades<br/>AccountService.GetTrades + brokerretry.Retry] -->|ToTradeEvent, тот же ApplyTrade| AT
    style H fill:#eef,stroke:#66c
```

## 7. Связанные

Полный контракт и ограничения legacy: [broker-id-contract.md](broker-id-contract.md). Автоматический
resolver placement-unknown относится к t-58; raw lossless/external trades/commission — к t-53.

- [executor.md](executor.md) — размещение и 3-исходовая модель.
- [position-book.md](position-book.md) — применение статусов к сегменту.
- [store.md](store.md) — `finam_orders` / `finam_positions`.
- Задачи: t-31, t-32, t-34/t-40, t-35.


### Проверка счёта до размещения (FIX-019)

Bound OrderPlacer — единственный владелец неизменного process account. Обязательный
`ValidateAccount(expectedAccount string) error` выполняется без I/O, изменения состояния и метрик.
Executor вызывает его в Place и PlaceRetry до parent/legacy guards, mutex и RequestID dedup.
Невалидный account даёт ErrInvalidScope, несовпадение — ErrOwnerMismatch; wrapping сохраняет класс.
Отказ не занимает RequestID: исправленная допустимая команда того же ID может выполниться.
Даже уже известный RequestID сначала проверяется на scope. Успешные и неопределённые RPC
сохраняют dedup; post-RPC persistence/cancellation остаётся Critical без нового Place.
PlaceOrderWithComment повторяет тот же guard до buildOrder/RPC для прямых callers.
Standalone PlaceOrder сохраняет прежний контракт. Facade обрабатывает typed refusal локально:
без failure transition, PlaceRetry и fatal, с освобождением pending.
