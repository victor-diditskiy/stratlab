# Proposal: Сквозная точность исполненных quantities (t-58)

Статус: BACKLOG / P0. Отдельно принимаемый ранний этап; не включает durable placement attempts.
Актуализировано: 2026-10-05 — основной этап выделен в [t-69](../t-69.%20durable-placement-attempts/proposal.md).

Уточнения 2026-10-07 по SCR-58-009–012 находятся в REQ/AC/CON r2: runtime handoff ошибок,
optional observation после materialization/read/recovery, numeric domain и schema validation.
Результат независимого SPEC-001 относится к r1; r2 ожидает нового независимого review.

## Проблема

В потоке исполнений дробное broker quantity теряется при преобразованиях, либо невалидная строка может
превратиться в ноль. Кроме того, ранний cumulative fill может быть затёрт при позднем создании
`finam_orders`. Это искажает cumulative fill конкретной заявки и order-level recovery. T-58 отвечает
только за точное представление per-order fill; размер позиции и закрытия в неё не входят.

## Результат

<a id="decimal-fill-path"></a>

Сквозной путь filled quantity сохраняет точное десятичное значение в live, GetOrders, persistence и
recovery. Для представления и арифметики используется `decimal.Decimal`; broker quantity не проходит через
`int64`, `IntPart()` или silent parse-to-zero.

Ранний order-state сохраняет cumulative fill заявки до materialization order payload. Поздняя materialization
сохраняет максимум ранее известного и нового cumulative fill. Cumulative quantity остаётся фактом одной
заявки; позиционный остаток и close sizing принадлежат отдельному trade-derived контракту T-76.

## Контракт источников, хранения и отказа

- Область включает cumulative `ExecutedQuantity` из немедленного ответа `PlaceOrder`, live OrderStream и
  `GetOrders`, а также его write-through, identity evidence и восстановление после рестарта. Все DTO пути
  несут один `decimal.Decimal`; для filled quantity запрещены промежуточные `int64`, `IntPart()` и
  sidecar-поля с усечённым значением.
- `filled_quantity` в materialized `finam_orders` и observed fill канонической order identity не могут
  расходиться вниз: materialization и любой read-model возвращают максимум наблюдённого cumulative fill.
  Приходящий order cumulative — абсолютное значение, а не delta. Он описывает одну заявку; он не является
  агрегатом исполненного объёма позиции и не складывается с `TradeEvent.Size`. Фактические исполнения и
  позиционные агрегаты принадлежат trade ledger t-34.
- Невалидное числовое значение не преобразуется в zero и не передаётся как обычное событие: decoder
  возвращает явную ошибку вызывающему слою. Live handler и GetOrders adapter не должны молча отбрасывать
  ошибку или подменять значение; они передают validation failure владельцу reconciliation. Применение
  snapshot, status/gate transitions и реакция на ошибку принадлежат соответствующим orchestration-владельцам
  (t-50/t-73 и position ordering t-65), а не decimal producer path t-58.
- Place response сохраняет точный fill либо явно сообщает validation failure вместе с фактом, что сам
  response получен. Классификация accepted/rejected/unknown, durable broker identity/evidence и запрет
  повторного mutating RPC при неопределённом исходе принадлежат t-69; t-58 не задаёт outcome или retry policy.
- Отсутствующее (`nil`/пустое) поле означает отсутствие нового order-level наблюдения: сохраняется прежний
  maximum; явная строка `"0"` остаётся отдельным валидным наблюдением. Решение DEC-58-001 принято
  пользователем и нормативно зафиксировано в `requirements.md`.
  Требование exact decimal не назначает quantity units, lot size, multiplier или rounding: это контракт t-62.

## Приёмка

- Значение `0.5` и отдельно `1.25` проходят немедленный Place response, live stream, GetOrders, события,
  persistence и restart/recovery без изменения; DTOs и downstream арифметика сохраняют дробную часть.
- Последовательность: ранний stream сообщает `4.25`, поздний Place response materializes `2.0`, затем после
  рестарта recovery всё ещё читает `4.25`; более старое `3.0` не уменьшает fill, новое `4.5` повышает его.
  И `ListKnownOrders`, и прямой order read не возвращают значение ниже canonical observed cumulative.
- Malformed decimal (например, `"1..5"`) и отрицательный cumulative fill дают явную validation error во
  всех трёх ingress-путях; live handler и GetOrders adapter не превращают значение в ноль и передают ошибку
  вызывающему orchestration-слою. Проверка отсутствия частичного apply/gate clear относится к приёмке
  владельца snapshot/gate, а не к реализации decimal decoder.
- Place response с невалидным fill сохраняет различие между ошибкой поля и отсутствием ответа. Передача
  этого факта в t-69 проверяется на интеграционной границе; durable outcome, broker identity и разрешение
  или запрет повтора проверяются по контракту t-69.
- Повторные и переставленные live/recovery события не теряют дробь и не удваивают cumulative fill.
- Эта задача не меняет единицы broker quantity/lot/multiplier; их контракт задаёт t-62.

## Зафиксированные границы

- **DEC-58-001:** пользователь принял семантику отсутствия как «нет нового наблюдения, сохраняется прежний
  максимум»; нормативная формулировка находится в `requirements.md`.
- Ошибка validation handoff из live/GetOrders передаётся владельцу reconciliation. Решение о re-arm scope
  (account-wide или per-symbol/robot) принадлежит владельцу catch-up/gate t-50/t-73 и не блокирует требования
  на decimal representation t-58.

## Границы и зависимости

- Владелец: decimal representation исполненных quantities в order/fill live и recovery путях.
- T-50 использует точные факты для account catch-up; net-сверка принадлежит t-73; t-59 — для accounting.
- T-69 потребляет точное значение либо typed validation failure из t-58. Durable identity, classification
  outcome и safe retry принадлежат t-69; producer path не повторяет их.
- T-62 задаёт единицы quantity, lot/multiplier и шаг. T-58 исправляет только точность представления.
- Объём исполнений позиции и close sizing остаются основанными на Trades; исправление текущего
  order-derived close sizing выделено в T-76 (SCR-58-008). T-58 не пересчитывает позиционные или
  финансовые агрегаты и не заменяет trade ledger.
- Не входят: status transition и reconciliation gate/catch-up policy — t-50/t-65/t-73; persistent
  placement-attempt journal, broker identity/outcome resolver, action-gate и retry policy — t-69; risk
  reservation accounting — t-59; broker-net reconciliation — t-73; protections — t-51.

## Исходные артефакты

Подробные требования, AC, архитектурные ограничения и заблокированная проверка прежнего объединённого
объёма перенесены в каталог t-69 как исходный материал и требуют ревизии по новой границе. Для раннего
t-58 подготовлены собственные REQ/AC/CON; независимая проверка пакета (этап 03) ожидает отдельного
reviewer context перед планированием и реализацией. Прежняя верификация объединённого объёма не считается
результатом этой проверки.
