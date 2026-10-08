# Финальная проверка: точность исполненных quantities (t-58)

Статус: PASS
Проверка: исполнителем
Область: phase-1/2/3, correction cycles COR-001/COR-002 и обязательные final validations

## Findings

- **FIND-06-001 — CLOSED:** `AvgBars` получил JSON tag `avg_bars`, устранён конфликт с `AvgLossBars` (`avg_loss_bars`); повторный полный VAL-BUILD прошёл.

## Доказательства

- SPEC-004 — независимый PASS по нормативной delta REQ/AC/CON r4 и plan r3; T-69 не является prerequisite.
- E58-013: VAL-NUMERIC, VAL-MIGRATION, VAL-STORE, VAL-STORE-COMPAT, VAL-INGRESS,
  VAL-ROUNDTRIP и VAL-RACE — PASS на PostgreSQL 14.23 в disposable `t58_runtime_test`/создаваемых
  тестом `t58_*_test` БД. Race suite прошёл для store, executor, order_stream, position и DI.
- VAL-REGRESSION — PASS; DI regression tests и T-58 tests запускались с fake broker. Рабочая БД и live broker
  не использовались.
- **E58-014 / VAL-BUILD, 2026-10-08:** `GOFLAGS=-mod=mod GOCACHE=/private/tmp/t58-final-gocache-20261008 go build ./...` — PASS;
  тот же Go environment для планового `go vet ./internal/types ./internal/events ./internal/store ./internal/trading_robot/... ./internal/di/...` — PASS;
  `git diff --check` — PASS. Рабочая БД и broker не использовались.
- COR-001/FIX-001 проверен по реализации и соответствующим AC: typed live failure проходит до
  `RobotProcess.StopCancel`, обычное order событие не доставляется; typed Place failure сохраняет
  correlation, не вызывает retry и не создаёт запись с invalid fill. FIX-001 VERIFIED, COR-001 CLOSED.
- COR-002/FIX-002: `AvgBars` сериализуется как `avg_bars`; REQ/AC/CON не менялись. FIX-002 VERIFIED.
- Итог: обязательные validations и применимые AC подтверждены актуальными evidence; открытых findings и blockers нет. T-58 COMPLETE.
