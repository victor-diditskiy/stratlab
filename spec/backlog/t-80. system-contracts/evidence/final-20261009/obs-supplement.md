# EV-OBS-002 — уточнение источников и ID проверки

validation_id: VAL-DOMAIN-OBSERVABILITY. EV-OBS-001 употреблял сокращение VAL-DOMAIN-OBS;
это тот же этап, не дополнительная проверка. Исторический снимок не изменён.

Приложены полные REQ/AC/CON T-34 и T-35 по правильным архивным путям на B.
T-34 requirements п.21, constraints §7: stream counters, gauges partial/unconverged,
readiness vs liveness и per-robot сводка. OBS-REQ/AC-001/003/005 и L-002/L-004
сохраняют фактический предел: gauges Set по последнему robot update, HealthRecord не
включает обещанные counts; запись GAP-OBS-002/004 сохраняется. Trade/recovery границы — MIG-009.
T-35 requirements п.16, AC-HAPPY.8/9, constraints «Readiness»: AccountStreamOK callbacks
в DI и process health потребляются OBS-REQ/AC-003; reducer/seq/snapshot — MIG-010,
transport reconnection — MIG-006. Эти тексты не расширяют гарантию readiness до DB/Broker checks.

PASS static: дополнение исправляет адреса основания и validation ID без изменения семантики r01.
Runtime NOT_RUN. Источники: obs-sources-supplement.zip.
