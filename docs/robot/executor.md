# Executor — единственный исполнитель заявок

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [order-management/r01](../../spec/contracts/order-management/r01.md), [risk-admission/r01](../../spec/contracts/risk-admission/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Общий ресурс процесса (владеет `Bootstrap`), который размещает **все** заявки. Гарантирует единственный путь к брокеру (инвариант «single executor») и идемпотентность размещения. Задачи: t-22, t-31 (order-restoration).

## 1. Роль

- Единственная точка `Place(ctx, req)` для любого робота/сегмента (через фасад).
- До RPC проверяет согласованность `request.account_id`, robot/position и unresolved legacy guard.
- После успешного `PlaceOrderWithComment` сохраняет заявку и canonical `OrderRef` (см. [store.md](store.md)).
- Возвращает 3-исходовый результат — см. ниже.

## 2. 3-исходовая модель

Исполнение заявки не бинарно «успех/провал»: есть третий, критичный исход — **неизвестно** (краш/разрыв связи после отправки, но до ответа). Именно он требует восстановления:

| Исход | Значение | Что делает ядро книги |
|---|---|---|
| `Success` | заявка принята и canonical `OrderRef` сохранён | остаются `opening`/`closing`; финальный статус — от потока счёта |
| `Failed` | заявка не размещена (отказ, отказ размера) | `MarkFailed` (opening→failed) / `RevertClosing` (closing→open) |
| `Critical` | RPC успешен, но canonical persist не выполнен | останавливается только затронутый робот; повторное размещение автоматически не выполняется |

Placement-unknown resolver и client-attempt identity принадлежат t-58; t-63 не выдаёт `Critical` за
автоматически восстановленный исход.

## 3. Идемпотентность

- Повтор одного `RequestID` дедуплицируется в памяти процесса. Durable связь строится через canonical
  UUID и typed O/E aliases, а не через подстановку `ExecId` в `OrderId`.
- E-only response допустим: `OrderRef.OrderID` остаётся пустым, `ExecID` сохраняет доказанный тип.

## 4. Связанные

- [order-management.md](order-management.md) — полный цикл заявки и поток счёта.
- [position-book.md](position-book.md) — как результат исполнения применяется к сегменту.
- [store.md](store.md) — персист `finam_orders`.
- Задачи: t-22 (каркас), t-31 (восстановление заявок).

### Typed transitions и временная совместимость FIX-014

Executor возвращает проверенный сохранённый `OrderRef`: account/UUID и доказанные broker O/E.
Пустой broker response, отсутствующие IDs или противоречащий ref после RPC дают `Critical`;
автоматического повторного Place нет. Scope/legacy refusal в Place и PlaceRetry происходит до RPC.

PositionStore предоставляет обязательные typed методы `MarkOpeningRef`, `MarkOpenRef`,
`MarkClosingRef`, `SetCloseOrderIDRef`, `ClosePositionRef`. Сохранённые account/robot/position и
parents проверяются в транзакции до idempotent no-op; поздний close run того же robot допустим.
Статус, canonical UUID, настоящий OrderId либо SQL NULL и audit меняются атомарно. E-only остаётся
UUID+E, без подстановки E в O. `RevertClosing` очищает обе текущие close ссылки, сохраняя историю.

На время миграции callers task-6.4 прежние строковые методы работают только как guarded adapter:
lookup настоящего O в заданном account и typed delegation в той же транзакции. Missing, ambiguous,
unresolved или чужая identity дают отказ без effects; adapter не создаёт evidence/aliases.
Единственное отсутствие ref в переходе — первоначальный draft→opening до RPC. Внешний `WithTx`
сохраняет владение commit/rollback. Narrow interfaces требуют typed методы от всех implementers.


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
