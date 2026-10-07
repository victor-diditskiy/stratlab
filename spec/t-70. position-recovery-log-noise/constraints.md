# Ограничения: снижение шума recovery WARN (t-70)
Статус: ГОТОВО К ВЕРИФИКАЦИИ
Ревизия: 1
Входы: requirements.md r1; acceptance_criteria.md r1

## CON-001 — Владелец episode state

Episode state принадлежит существующему per-robot `bookSegment`, живёт в памяти и защищается его короткой memory lock. Не выполнять SQL/RPC под этим lock и не персистить cache. Это сохраняет границу `PositionBook` и robot restart semantics.

## CON-002 — Identity и diagnostics

В `GetOrders` recovery canonical OrderRef/evidence строится только по broker OrderId. `ExecId` остаётся source-scoped диагностическим значением согласно t-74; не использовать его для lookup, canonical identity, evidence или episode key. WARN сохраняет фактические diagnostics t-74, включая точный normalized fill и source.

## CON-003 — Не затрагивать соседние владельцы

Не менять `ApplyOrderState`/live stream (t-65), classification/order selection, held transitions, reconcile gate, `Runner.converge` cadence и scheduler. `PositionBook` только подавляет повтор идентичного WARN и сбрасывает episode после успешного выхода/подтверждённого отсутствия позиции.

## Совместимость и внешние зависимости

Новых storage, metrics, retry, broker calls, DB access или внешних зависимостей нет. Периодические reminders остаются вне решения t-70.
