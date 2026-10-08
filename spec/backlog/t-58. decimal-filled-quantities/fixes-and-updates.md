# Исправления и обновления t-58

cycle_id: COR-001
state: CLOSED
fixes: [FIX-001]
scope: "Устранить SCR-58-013: определить production receiver и безопасный результат live quantity validation failure, синхронизировать требования и план, повторить независимый SPEC-003 и затем выполнить T-58."
approval: "2026-10-08 — пользователь: «выполни correction flow для доработки» после предъявления SCR-58-013 и вариантов receiver outcome."

## FIX-001 — production handoff для live quantity failure

- Источник: `verification.md#SPEC-003`, finding SCR-58-013 (HIGH).
- Требуемый результат: постановка и task-3.1 называют production receiver, который получает typed live validation failure с account/source и причиной; обычный OrderState не доставляется. По ответу пользователя «продолжай» выбран рекомендованный существующий `RobotProcess.StopCancel`; новые retry/gate/net policies не появляются. T-50 AC-ERR-001 применяется только к catch-up источникам.
- Impact: REQ-003, AC-ERR-001, CON-005 и `plan.yaml` PRE-READ-RECEIVER/task-3.1/VAL-INGRESS; прежнее evidence SPEC-001/002 для остального пакета сохраняется.
- Выполнение/проверка: документация REQ/AC/CON r4 и plan r3 получила независимый PASS в SPEC-004;
  typed live receiver реализован через `RobotProcess.StopCancel`, ordinary order event не доставляется.
  Place failure сохраняет request/account/source/response correlation и не вызывает close retry.
  VAL-INGRESS, VAL-ROUNDTRIP и VAL-RACE прошли; итоговый отчёт 06 — `final-verification.md`.
  FIX-001: VERIFIED. COR-001: CLOSED. На тот момент итоговый VAL-BUILD оставался заблокирован отдельным
  baseline finding; он закрыт последующим COR-002/FIX-002.

cycle_id: COR-002
state: CLOSED
fixes: [FIX-002]
scope: "Исправить дублирующий JSON tag AvgBars, блокировавший плановый go vet; REQ/AC/CON и поведение T-58 не менять."
approval: "2026-10-08 — пользователь: «нужно для AvgBars сделать avg_bars»; finding FIND-06-001 из final-verification.md."

## FIX-002 — корректный JSON tag AvgBars

- Источник: `final-verification.md#FIND-06-001`.
- Результат: `AvgBars` использует `json:\"avg_bars\"`, `AvgLossBars` сохраняет `json:\"avg_loss_bars\"`.
- Impact: REQ/AC/CON — NO_CHANGE; изменены `internal/store/report.go`, итоговый VAL-BUILD и backlog/status.
- Проверка: `E58-014` — `go build ./...`, полный плановый `go vet ...` и `git diff --check` PASS.
  FIX-002: VERIFIED. COR-002: CLOSED; итог 06 зафиксирован в `final-verification.md`.
