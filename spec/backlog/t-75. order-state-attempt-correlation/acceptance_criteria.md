# Критерии приёмки: Корреляция order-state с попыткой (t-75)
Статус: ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ
Ревизия: 1
Требования: requirements.md, ревизия 1

## AC-HAPPY-001 — Событие совпало с активной попыткой
Требования: REQ-001, REQ-004, REQ-005
Уровень: component

ДАНО live order-state без OrderId с versioned token текущей eligible account-scoped попытки, совпадающие watermark и текущий canonical OrderRef
КОГДА событие проходит attribution и применяется
ТОГДА оно обрабатывается для этой попытки через общий order-state path, адресует сохранённый OrderId и изменяет состояние не более одного раза
ДОЛЖНЫ пройти обычные owner/account checks и position ordering
НЕ ДОЛЖНЫ incoming ExecId или comment создавать alias заявки.

Оракул: attempt/order mapping, переданный canonical OrderId, итог position/order state и количество применений.
Детерминизм/evidence: component fixture с durable attempt/ref consumer seam.

## AC-EDGE-001 — Позднее событие предыдущей попытки
Требования: REQ-002, REQ-003
Уровень: component

ДАНО попытка A завершена отказом, создана попытка B той же позиции и направления, B связана с текущим OrderRef
КОГДА приходит позднее/повторное событие A без OrderId с валидным token A, уже superseded попытки
ТОГДА событие не изменяет B, её fill или состояние позиции
ДОЛЖЕН сохраниться действующий canonical OrderRef B
НЕ ДОЛЖНЫ status A применяться к B по совпадению watermark.

Оракул: точные refs/state до и после, применение к B = 0.
Детерминизм/evidence: управляемый порядок A-reject → B-create → replay A.

## AC-EDGE-002 — Дубликат события текущей попытки
Требования: REQ-001, REQ-005
Уровень: component

ДАНО валидное событие текущей попытки уже применено
КОГДА тот же broker fact доставляется повторно
ТОГДА общий apply path сохраняет существующую идемпотентность и не удваивает эффект
ДОЛЖНЫ сохраниться status/fill invariants
НЕ ДОЛЖНО повторное событие создавать второй order/ref или повторно менять позицию.

Оракул: число записей/effects и финальный state.
Детерминизм/evidence: replay одной fixture.

## AC-ERR-001 — Нет доказанной attempt корреляции
Требования: REQ-001, REQ-003
Уровень: component

ДАНО событие без OrderId с отсутствующим, legacy, malformed, неизвестным или устаревшим token известной, но superseded попытки; либо текущая попытка не имеет однозначно связанного OrderRef
КОГДА выполняется attribution
ТОГДА событие диагностически пропускается без изменения order identity, fill и position state
ДОЛЖНА быть различима причина пропуска
НЕ ДОЛЖНЫ watermark alone или ExecId выбирать текущую попытку.

Оракул: отсутствие вызова state/fill mutators и отсутствие нового identity evidence.
Детерминизм/evidence: table-driven inputs.

## AC-ERR-002 — Owner/account/watermark mismatch
Требования: REQ-001, REQ-003
Уровень: component

ДАНО token найден в account-scoped attempt, но account, robot, position или направление события ему противоречат
КОГДА событие атрибутируется
ТОГДА оно отклоняется без эффекта над чужой попыткой/позицией
ДОЛЖЕН исходный identity error сохранять тип и контекст
НЕ ДОЛЖЕН совпавший token перебивать конфликтующие owner данные.

Оракул: `errors.As`/типизированный результат и неизменность обеих позиций.
Детерминизм/evidence: controlled foreign-owner fixture.

## AC-COMP-001 — Совместимость OrderId-first
Требования: REQ-004
Уровень: component

ДАНО live событие с непустым OrderId и пустым/legacy/unknown attempt token
КОГДА выполняется attribution
ТОГДА сохраняется OrderId-first путь и правила конфликта существующей identity
НЕ ДОЛЖЕН T-75 требовать token для доказательной order identity
НЕ ДОЛЖЕН ExecId стать альтернативным ключом.

Оракул: lookup/evidence получают только OrderId; конфликт сохраняет IdentityError.
Детерминизм/evidence: fake identity/evidence consumer.

## AC-COMP-002 — Граница durable attempt provider
Требования: REQ-001, REQ-004
Уровень: contract

ДАНО контракт t-69 предоставляет attempt token и однозначную account-scoped связь с canonical OrderRef
КОГДА live consumer применяет order-state без OrderId
ТОГДА T-75 использует этот контракт без собственного attempt journal или генератора identity
ДОЛЖНА быть возможна точная связь token→attempt→OrderRef
НЕ ДОЛЖНА недоступность этой связи обходиться эвристикой.

Оракул: compile/contract fixture и consumer interaction.
Детерминизм/evidence: финальная ревизия интерфейса t-69; до её готовности критерий остаётся PENDING.
