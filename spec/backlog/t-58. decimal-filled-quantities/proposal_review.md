# Детальное code review спецификации: t-58 decimal-filled-quantities

Повторное независимое ревью всего пакета и текущего кода: [SPEC-001 от 2026-10-07](verification.md).
Ниже сохранён авторский разбор от 2026-10-06; актуальные статусы findings и новые замечания — в SPEC-001.

Статус: авторский proposal review; DEC-58-001 закрыт ответом пользователя 2026-10-06. Re-arm scope
(бывший DEC-58-002) относится к владельцам reconciliation/gate t-50/t-73 и не является решением внутри t-58.
Дата: 2026-10-06.

## 1. Итог

Граница t-58 как отдельного producer-path этапа выбрана правильно: это точность cumulative order fill,
а не durable placement resolver, risk reservation, net reconciliation или единицы количества. Proposal
уточнён по входам Place/live/GetOrders, persistent read paths и обработке malformed values.

Найдены два подтверждённых кодом пробела producer path: дробный fill усекается до целого; malformed
decimal может быть молча пропущен как ноль. Путь выше decoder вплоть до status transition, snapshot apply,
gate и attempt outcome принадлежит orchestration-владельцам; t-58 должна выдать точное значение либо явную
ошибку и передать её вызывающему слою. Ещё один контрактный пробел — materialized row может хранить меньше
раннего observed fill, хотя recovery read model сейчас компенсирует это объединением через max. Из
пользователь подтвердил, что `ExecutedQuantity` — объём заявки, а объём позиции определяется Trades.
Текущий close sizing при этом читает order fills; это отдельное несоответствие вне producer-path t-58,
зафиксированное в SCR-58-008. По запросу пользователя оно вынесено в отдельный proposal T-76; в T-58
остаются только per-order quantity требования. DEC-58-001 закрыт после этого review и записан в requirements.

Повторное использование ID: `SCR-58-005` пришёл из ревью объединённой t-58 в
[`t-69/proposal_review.md`](../t-69.%20durable-placement-attempts/proposal_review.md). Здесь он повторно
открыт после разделения задач, поскольку новый отдельный proposal стал нормативной границей decimal-фазы.

## 2. Границы и evidence

Проверено статически в основном checkout `HEAD=292e7de`:

- отдельная постановка t-58, proposal t-62, t-69, ранний этап t-50 и актуальная граница transport/recovery
  t-41;
- ingress Place response: `internal/trading_robot/executor/executor.go`;
- live order stream: `internal/trading_robot/order_stream/real_order_streaming.go`;
- GetOrders adapter: `internal/di/robot_process.go`;
- DTOs и применение status/fill: `internal/events/types.go`,
  `internal/trading_robot/position/order_apply.go`;
- identity evidence, materialization и read models: `internal/store/order_identity_store.go`,
  `internal/store/order_store.go`, `internal/trading_robot/position/book_recovery.go`;
- gate re-arm/catch-up: `internal/trading_robot/position/order_apply.go`,
  `internal/di/robot_process.go` и `internal/trading_robot/order_stream/order_stream_provider.go`.

В рабочем дереве есть WIP по другим задачам; оно не приписывается реализации t-58. Тесты, миграции,
broker RPC и обращения к БД не выполнялись. Проверка достаточности постановки не подтверждает runtime
результат.

## 3. Карта пути данных

| Гарантия | Текущий путь | Текущее место потери/отказа | Требование t-58 |
|---|---|---|---|
| Place response сохраняет fill | `Executor.place → persistOrder → CreateOrderRef` | `gdecToDecimal` возвращает zero при parse error; `ExecutionResult.FilledQuantity` дополнительно усекается | decoder сохраняет точность или отдаёт validation error вместе с фактом получения response; outcome/identity — t-69 |
| Live fill точен | `OrderState.ExecutedQuantity → validateAndConvertOrderState → OrderStateEvent → ApplyOrderState` | string конвертируется в `int64` через `IntPart`; DTO остаётся `int64`; применение делает `decimal.NewFromInt` | decimal DTO без усечения; validation error не проходит как ordinary event |
| GetOrders snapshot точен | `brokerOrderReader.GetOrders → BrokerOrder → ReconcileFromOrders` | та же `IntPart` и silent parse failure; snapshot может считаться успешным | декодировать и проверить весь snapshot до первого apply |
| Fill монотонен при materialization/restart | `RecordEvidence → CreateOrderRef → ListKnownOrders/recovery` | identity observed fill сохраняет max; materialized payload вставляется с response value, даже если меньше | persisted payload/read path не возвращает число ниже observed max |
| Validation error передаётся вызывающему слою | stream invalid value / GetOrders invalid row | converter молча пропускает parse failure; adapter возвращает обычную запись с zero | decoder возвращает ошибку; orchestration владельца решает snapshot atomicity, gate re-arm и catch-up |
| Объём позиции остаётся trade-derived | `TradeStream/GetTrades → ApplyTrade → recalcPosition` и close sizing | агрегаты строятся из Trades, но `closeSizeOfLocked` сейчас получает остаток из order fills | T-58 сохраняет только per-order quantity; текущее order-based position sizing — отдельное несоответствие |

## 4. Findings

### SCR-58-005 — Decimal producer path после split неполон, а parse failure fail-open

- Статус: REOPENED AFTER SCOPE SPLIT; proposal уточнён, код не менялся.
- Severity: HIGH для корректности per-order fill и recovery; confidence: HIGH.
- Тип: существующий дефект кода + пробел постановки.
- Доказательства:
  - [`real_order_streaming.go`](../../../internal/trading_robot/order_stream/real_order_streaming.go#L97):
    `ExecutedQuantity` разбирается, результат проходит `IntPart`; parse error просто оставляет поле равным
    нулю. [`events/types.go`](../../../internal/events/types.go#L151) объявляет поле `int64`, а
    [`order_apply.go`](../../../internal/trading_robot/position/order_apply.go#L218) превращает его обратно
    в Decimal. Полный `FILLED` status применяется по статусу даже когда переданное количество стало 0;
    открывающий `PARTIALLY_FILLED` считает `fill > 0` только после усечения
    ([`order_apply.go`](../../../internal/trading_robot/position/order_apply.go#L375)).
  - [`robot_process.go`](../../../internal/di/robot_process.go#L819) выполняет такой же `IntPart` в
    GetOrders adapter. `ReconcileFromOrders` затем применяет все DTO и вызывает `markAllReconciled`
    ([`order_apply.go`](../../../internal/trading_robot/position/order_apply.go#L49)); malformed string не
    возвращает ошибку adapter и поэтому может пройти как успешный snapshot.
  - Place response тоже не покрыт отдельным текстом proposal: [`executor.go`](../../../internal/trading_robot/executor/executor.go#L240)
    заполняет int64 result через `gdecToInt64`, а [`executor.go`](../../../internal/trading_robot/executor/executor.go#L326)
    при malformed `ExecutedQuantity` сохраняет zero через `gdecToDecimal` и всё ещё возвращает успех после
    persist. Это отдельно опасно, потому что брокер уже мог принять заявку.
- Контрпример: broker присылает live partial fill `0.75`; событие становится 0, `ApplyOrderState` не
  пишет fill и не подтверждает `opening → open`. Для `FILLED` событие с malformed quantity всё же проходит
  status path и может снять gate. При GetOrders та же malformed запись принимается как zero, после чего
  успешный цикл открывает gate.
- Последствие: неверный per-order fill evidence/order recovery, ошибочное применение статуса и торговый
  gate, который считает account snapshot полным при невалидном quantity. Расчёт агрегированного объёма
  позиции не входит в этот producer-path finding.
- Минимальная достаточная коррекция в t-58: единый decimal decoder с ошибкой; decimal в DTOs; ingress не
  скрывает parse failure и передаёт его вызывающему слою. Atomic snapshot apply/re-arm/catch-up решают t-50/
  t-73 и position owner t-65; accepted/unknown outcome, durable identity и no-resend решает t-69. T-41
  владеет transport lifecycle.
- Полное решение: тот же decoder/DTO контракт плюс observability источника и validation outcomes,
  целевые test seams для каждого ingress, malformed snapshot с несколькими rows и process-level restart.
- Приёмка t-58: `0.5`/`1.25` проходят Place, live, GetOrders, persistence и restart; malformed/negative
  values возвращают validation error на каждом ingress и не превращаются в ordinary zero-valued DTO.
  Отдельные интеграционные проверки принадлежат t-50/t-65/t-73 (snapshot apply/status/gate) и t-69
  (Place outcome/no-resend).

### SCR-58-007 — Canonical observed fill и materialized order payload могут расходиться

- Статус: OPEN IN SPEC; partial runtime read-model mitigation exists.
- Severity: MEDIUM; confidence: HIGH.
- Тип: риск изменения / пробел persistence contract.
- Доказательства: `CreateOrderRef` перед INSERT вызывает `recordEvidenceAfterKeys` с текущим response fill,
  но новый `finam_orders` row вставляется с исходным `o.FilledQuantity`
  ([`order_store.go`](../../../internal/store/order_store.go#L166)). Если identity уже наблюдала больший fill,
  `observed_filled_quantity` остаётся max, но payload row может быть ниже. `ListKnownOrders` восстанавливает
  max в памяти (`order_identity_store.go:398-457`), поэтому текущий recovery через `knownOrderToBrokerOrder`
  получает правильное значение. Прямой `GetOrderByID` читает только payload row и не накладывает
  `observed_filled_quantity` (`order_store.go:211-234`).
- Контрпример: early stream записал `4.25` в identity evidence до payload; Place response позже создаёт
  payload с `2.0`. Recovery через `ListKnownOrders` видит `4.25`, а прямой read и SQL `finam_orders` показывают
  `2.0`.
- Последствие: публичный store read и materialized persisted value не соответствуют обещанию proposal;
  будущий reader может построить неверный остаток.
- Минимальная коррекция: при materialization записывать `GREATEST(payload_fill, observed_fill)` в той же
  транзакции; либо явно объявить `observed_filled_quantity` единственным canonical store и сделать все
  direct reads overlay-ить его. Первый вариант согласуется с уже заявленным `finam_orders.filled_quantity`
  как write-through field и проще для потребителей.
- Приёмка: после указанной перестановки событий DB payload, `GetOrderByID`, `ListKnownOrders` и restart
  recovery возвращают один max `4.25`; replay меньшего значения не регрессирует, нового большего — повышает.

## 5. Решения пользователя

| ID | Решение | Риск без закрытия | Простое решение | Полноценное решение | Рекомендация и компромисс |
|---|---|---|---|---|---|
| DEC-58-001 | Что означает nil/empty `ExecutedQuantity`? | zero может скрыть неизвестность; строгий отказ может блокировать легальные order-status consumers | считать absence отсутствием нового order-level наблюдения, сохранять max | подтвердить по контракту Finam применимость поля к каждому order status и зафиксировать status-specific матрицу | ПРИНЯТО пользователем 2026-10-06: absence ≠ explicit `"0"`; сохранять прежний max. Это не выбирает источник объёма позиции: им остаются Trades |
| DEC-58-002 (перенесён из t-58) | Какой gate re-arm при malformed live quantity? | log-and-drop оставляет account/symbol ошибочно reconciled | account-wide re-arm и GetOrders catch-up | per-robot/symbol при достоверной attribution с account-wide fallback | Владелец решения: t-50/t-73; это не блокирует requirements t-58 и не означает, что рекомендация принята |

DEC-58-001 закрыт ответом пользователя 2026-10-06; его нормативный текст находится в requirements.md.
DEC-58-002 сохранён для traceability, но принадлежит интеграционному контракту reconciliation/gate t-50/t-73.

### SCR-58-008 — перенесён в T-76: close sizing использует order cumulative вопреки trade-derived объёму позиции

- Статус: TRANSFERRED; постановка и связи оформлены в [T-76](../t-76.%20trade-derived-close-sizing/proposal.md).
- Severity: HIGH для корректности размера закрытия; confidence: HIGH по текущему коду и уточнённому
  пользователем доменному контракту.
- Тип: расхождение реализации с доменным контрактом / межзадачная граница.
- Доказательства: `closeSizeOfLocked` вызывает order-based `remainingOfLocked` (`internal/trading_robot/position/book.go:473-525`).
  Trade apply отдельно пересчитывает агрегаты позиции из `finam_trades` (`internal/trading_robot/position/trade_apply.go:244-260`),
  а broker identity contract называет trade apply единственным owner size и финансовых агрегатов
  (`docs/robot/broker-id-contract.md:51-53`).
- Контрпример: order cumulative сообщает fill, но trade facts отсутствуют или неполны; close sizing использует
  order-based остаток, который может не соответствовать объёму позиции, подтверждённому Trades.
- Последствие: T-58 не расширяется до position/trade accounting; текущий close-sizing путь требует отдельного исправления.
- Решение: сохранить в T-58 только точность per-order cumulative; T-76 владеет переходом close sizing
  на trade-derived остаток. Перенос не означает, что дефект уже исправлен.
- Проверка отдельной работы должна покрыть расхождение order/trade quantities, неполные trade facts, replay и recovery.

## 6. История и межзадачные границы

Старый `SCR-58-005` в t-69 был помечен resolved в объединённом proposal. После разделения текущий t-58
сохраняет его точность/invalid-value/monotone intent, но требовал явных ingress и gate contracts; этот
review повторно открывает тот же ID, а не создаёт дубликат. Предыдущий тезис о том, что recovery обязательно
теряет early evidence, скорректирован: `ListKnownOrders` уже накладывает максимум observed fill.

- t-62 остаётся владельцем единиц, lot/multiplier и quantity step.
- t-69 остаётся владельцем durable attempt, Place outcome и запрета повторного mutating RPC после accepted/unknown.
- t-65 остаётся единственным владельцем монотонных position status transitions/terminal cleanup.
- t-34 остаётся владельцем trade facts и финансовых aggregates; order cumulative и trade rows не суммируются.
- T-50/T-73/T-65 принимают validation-error handoff для snapshot/status/gate поведения; T-69 принимает
  Place validation result для outcome/no-resend. T-58 не вводит orchestration или retry loop.

## 7. Проверки и следующий шаг

Статические ссылки проверены; никаких тестов не запускал. `0.5`/`1.25` в текущих tests встречаются в
локальных recovery/store scenarios, но `OrderStateEvent` test helper имеет тип `int64`; это не покрывает
protobuf string → live/GetOrders DTO → gate путь. Нет доказательства malformed-value handling, atomic
snapshot validation или Place-response invalid fill behavior.

После закрытия DEC-58-001 синхронизация requirements/proposal/backlog выполнена; независимый этап 03 ещё не
пройден. Код, миграции и рабочая БД в этой проверке не менялись/не использовались.
