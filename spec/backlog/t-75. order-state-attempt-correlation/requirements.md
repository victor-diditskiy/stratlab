# Требования: Корреляция order-state с попыткой (t-75)
Статус: ГОТОВО К ФОРМИРОВАНИЮ AC
Ревизия: 1

## Результат и scope

Live order-state без broker `OrderId` может менять order/position state только при доказанной корреляции с одной конкретной durable placement attempt и её canonical `OrderRef`. T-75 потребляет attempt identity и versioned comment contract t-69; не создаёт вторую систему attempt IDs. Вне scope: создание/lifecycle/resolution durable attempt (t-69), per-position arbitration (t-65), логовая диагностика (t-74), trade attribution и использование `ExecId` как ключа.

## Требования

- **REQ-001 — Точная корреляция без OrderId.** При отсутствии `OrderId` live order-state может применяться только если его versioned attempt token вместе с account и watermark однозначно соответствует текущей eligible durable attempt (не superseded более новой попыткой) и текущему canonical `OrderRef` этой позиции/направления. Применение адресуется canonical `OrderId`.
- **REQ-002 — Изоляция последовательных попыток.** Каждая новая placement attempt имеет отдельную identity по контракту t-69. Событие предыдущей или уже superseded попытки не может изменить более новую заявку или состояние позиции, даже если account, robot, position и direction совпадают.
- **REQ-003 — Fail-closed при недостатке связи.** Отсутствующий, legacy, некорректный, неизвестный, устаревший или неоднозначный token, несогласованные account/owner/position/side либо отсутствие однозначно связанного canonical `OrderRef` не изменяют identity, fill и position state.
- **REQ-004 — Разделение идентификаторов.** Incoming `ExecId` остаётся source/operation-scoped context и не участвует в attempt/order lookup, evidence, alias creation или fill write-through. При непустом `OrderId` действует OrderId-first contract.
- **REQ-005 — Сохранение общих гарантий применения.** Событие, прошедшее корреляцию, проходит существующие owner checks, account scope, идемпотентное применение и позиционное упорядочение; T-75 не вводит второго автора position state и не меняет классификацию статусов.

## Решения и открытые вопросы

- T-69 владеет форматом/генерацией durable attempt token и связью attempt → canonical order; T-75 — его потреблением для live order-state без `OrderId`.
- Если финальный контракт t-69 не предоставляет attempt-to-OrderRef mapping для live consumer либо broker comment не сохраняет token без искажений, соответствующая fallback-ветка остаётся fail-closed до устранения зависимости. Эвристическая подмена другим ID запрещена.
