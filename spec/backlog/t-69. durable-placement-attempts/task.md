# t-69: Durable placement attempts и безопасный retry
Flow: task-flow
Инструкция: .claude/promts/task_flow.md

Статус: requirements.md / acceptance_criteria.md / constraints.md в ревизии 2 (2026-10-10) — приведены
к модели доменных контрактов ([карта](../../contracts/README.md)); готовы к независимой SPEC-03 проверке.
Corr-001 закрыт в документарном смысле: REQ-REC-005 / AC-REC-005 / CON-OWN-004 восстановлены из
[integration-contract-t50.md](integration-contract-t50.md) и включены в область независимой проверки.
Historический verification остаётся BLOCKED (VER-001 — blocker, владелец не назначен; VER-006 — владелец
не назначен; см. constraints §22); EXT-69-001/002 и RISK-001/002 сохраняются. Детали цикла r1→r2 —
[fixes-and-updates.md](fixes-and-updates.md).

История: 2026-10-06 — добавлена отметка полного flow и [integration handoff t-50](integration-contract-t50.md) при продолжении зависимой работы в COR-001. REQ-REC-005 / AC-REC-005 / CON-OWN-004 конкретизируют изоляцию targeted outcome; дельта и остальные унаследованные документы ожидают независимого SPEC-03, исторический review не считается проверкой t-69.
2026-10-10 — ревизия 2 нормативных документов: доменные дубли заменены ссылками (order-management/identity/
position-lifecycle r01), формула sizing исключена (расчёт close size — T-76/trade-accounting), владельцы
action-gate разделены, COR-001 восстановлен, pinned-ревизии зависимостей актуализированы (identity r01,
t-41 r4, t-65 r3), VER-findings распределены по владельцам (constraints §22).
