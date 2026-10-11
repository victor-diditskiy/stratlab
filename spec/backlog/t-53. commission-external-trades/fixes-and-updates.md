# Исправления и уточнения t-53

## COR-002

cycle_id: COR-002
state: CLOSED
fixes: [FIX-002]
scope: "Закрыть F-002 минимальным external disposition contract и детализировать F-003 полным account-scoped generation/provenance contract для live/catch-up/replay."
approval: "2026-10-10: пользователь выбрал минимальный disposition contract для F-002 и полный generation/provenance contract для F-003."

| FIX-ID | Источник | Результат | Impact | Связь | Статус |
|---|---|---|---|---|---|
| FIX-001 | SPEC-001; решение пользователя | Атомарный арбитраж concurrent resolver; логирование доступных partial/unknown apply outcomes; crash-safe exactly-once протокол выделен в T-79 | REQ/AC/CON r2; независимый 02 по delta выполнен (SPEC-002 PASS) | requirements r2, AC r2, constraints r2, verification SPEC-002 PASS | CLOSED |
| FIX-002 | SPEC-001; решение пользователя | F-002 закрывается минимальным disposition contract; F-003 детализируется полным generation/provenance contract | REQ/AC/CON r3; независимый 03 по delta обязателен | requirements r3, AC r3, constraints r3, verification SPEC-003 PASS (EVD-T53-03-004) | CLOSED |

Findings F-002/F-003 закрыты историческим SPEC-003 (см. verification.md и status.md).
Generation-handoff после review решён пользователем 2026-10-10; повторного выбора нет.

## COR-003

cycle_id: COR-003
state: CLOSED
fixes: [FIX-003]
scope: "Редакционно-уточняющая синхронизация документации r3 после сверки с методикой T-80: сокращение мягких дублей IDENTITY-REQ-009 до ссылок, явный открытый generation-handoff, граница REQ-006 с TRADES-REQ-007, целевой владелец raw intake, синхронизация correction history с status.md."
approval: "2026-10-10: правки по результатам сверки с методикой T-80; нормативный смысл r3 не изменён."

| FIX-ID | Источник | Результат | Impact | Связь | Статус |
|---|---|---|---|---|---|
| FIX-003 | Сверка с методикой T-80 | Входы constraints.md указывают r3; дата approval COR-002 синхронизирована с status.md; формулировка FIX-001 уточнена (для COR-001 выполнялся SPEC-002, этап 02); мягкие дубли IDENTITY-REQ-009 в REQ-002, REQ-007 и CON-001 сокращены до чистых ссылок; AC-EDGE-003 помечен проверкой нового task-local хранилища с нормой IDENTITY-AC-009; в status.md добавлен task-local concurrent resolver arbitration (REQ-015/AC-EDGE-006/CON-002); введён явный открытый generation-handoff REQ-017/CON-011 к RECON-REQ-005/006, обязательный к проверке SPEC-003; граница per-fact error isolation с TRADES-REQ-007 зафиксирована в REQ-006/CON-006; целевой владелец raw intake — будущая редакция trade-accounting (TRADES), task-local нормы — переходная форма | Редакционно-уточняющий; нормативный смысл r3 не изменён, ревизии REQ/AC/CON не повышены, повторная независимая проверка не требуется (правило методики для изменений только ссылок и редакционной структуры) | requirements r3, AC r3, constraints r3, status.md, verification.md | CLOSED |


## COR-004

cycle_id: COR-004
state: CLOSED
fixes: [FIX-004]
scope: "Исправление FV-001…005 финального ревью и обнаруженных пробелов REQ-016/022 в том же scope T53."
approval: "2026-10-12: пользователь — проанализируй дефейты и исправь."

| FIX-ID | Источник | Результат | Impact | Связь | Статус |
|---|---|---|---|---|---|
| FIX-004 | FV-001…005 | Guard direct apply, conflict CAS retry, accepted disposition replay, durable replay provenance, quarantine numeric/conflict diagnostics и apply start log; regression PASS | Исполнение существующих REQ/AC/CON без изменения scope | final-verification.md; status EXEC-023…025 | CLOSED — повторная проверка агентом; EXEC-023…025 |


## Завершение приёмки 2026-10-12

Продолжение разрешённого исполнения по команде пользователя «продолжай», без изменения REQ/AC/CON:
FV-006 (overdue quarantine) и FV-007 (generation до async queue) исправлены и VERIFIED.
Это закрытие oracle текущего плана, не расширение закрытого COR-004.
Evidence: EXEC-026…028 в [status](status.md), итог [06](final-verification.md).
Все findings FV-001…007 закрыты; активных corrections нет.
