# Финальная проверка: единый account catch-up и typed read API (t-50)

Статус: ГОТОВО К ПРИЁМКЕ — COR-003 COMPLETE
Проверка: итоговая exact-worktree verification 2026-10-07; независимый SPEC-007 PASS
Область: master HEAD a693d041366c16cb82c2489e814d3ea7bffe212a плюс scoped COR-003 и HealthRegistry.SetSupervisorAlive

## Findings

- Findings прежней проверки пересмотрены в [proposal_review.md](proposal_review.md), F-01…F-06. Прежнее «Findings: нет» больше не действует.

## Доказательства

- Прежние PASS-результаты относятся к историческому состоянию и не подтверждают COR-002 или точный target tree.
- `TestT50BulkCatchUpDoesNotResolveTargetedAttemptQuery` не считается подтверждением production/contract boundary: он не вызывал resolver.
- Целевая сборка нового exporter package и обоих consumers — PASS; `git diff --check` — PASS.
- Evidence: `T50-EV-06-01`, `/private/tmp/t50-final-validation-20261006.tgz`, SHA-256 `9e0fb10f5e0c6dfc7926d6612f829fc3b76a092fdcebcf435ebd5c922ebf6ab8`.
- Прежний `VAL-FINAL`/`T50-EV-FINAL-01` — историческое свидетельство сборки WIP, не привязанное к текущему проверяемому target tree; повторная проверка после COR-002 зафиксирована в `T50-EV-COR-002-02` ниже.
- Runtime generation publisher t-41 и resolver t-69 не входят в этот verdict; их runtime integration gates остаются в отдельных задачах.

## Исторический результат COR-002

Реализована account-wide проверка объёмов Trade по каждой заявке удерживаемых позиций с допуском t-34 0,01%; DI связывает результат с `SourceApplied`/`SourceIncomplete`. `TestDB_TradeCatchUpCoverageUsesPerOrderFills`, `TestT50RobotProcessCatchUpKeepsSourceOutcomesAndAccountAckSeparate`, `go build ./...` и `git diff --check` — PASS на текущем worktree.

SPEC-006 первоначально выявил одностороннюю AC-формулировку и нулевой fill edge case. Оба замечания исправлены; независимая повторная проверка подтвердила PASS. После последнего изменения повторно пройдены целевые tests, полная сборка и `git diff --check`. `VAL-TRADE-COVERAGE` и `VAL-FINAL` — PASS на текущем worktree.

## COR-003 — итоговый verdict

F-06 закрыт: canonical OrderIdentityID/OrderID attribution соблюдён; ExecID не связывает операции и источники; обычный и process catch-up GetOrders пути отклоняют весь snapshot без OrderID до первого side effect. Ни один путь не открывает reconciled gate после preflight отказа. Независимый SPEC-007 — PASS без findings (T50-EV-COR-003-SPEC-007-01).

В master integration worktree добавлен nil-safe HealthRegistry.SetSupervisorAlive из сохранённого пользовательского WIP: он обновляет только SupervisorAlive под mutex и нужен существующим вызовам в cmd/trading_robot. Добавлен тест, проверяющий сохранение всех остальных readiness flags.

Проверки на ветке codex/t50-finalize от master HEAD a693d041366c16cb82c2489e814d3ea7bffe212a:
- go test ./internal/monitoring -run TestHealthRegistry_SetSupervisorAlivePreservesOtherFlags -count=1 — PASS.
- Дополнительный полный `go test ./internal/monitoring -count=1` — FAIL в двух DB-backed тестах метрик: ожидали `trading_robots 0`, получили 116. Они используют общую тестовую БД через `internal/testdb.URL(t)`. Этот suite не входит в VAL-FINAL; тесты и данные не менялись ради зелёного результата, полный suite не считается PASS.
- go test ./internal/trading_robot/position -count=1 — PASS.
- go test ./internal/trading_robot/position -run TestDB_TradeCatchUpCoverageUsesPerOrderFills -count=1 — PASS через internal/testdb.URL(t), тестовая БД.
- go test ./internal/di -run TestT50RobotProcessCatchUpKeepsSourceOutcomesAndAccountAckSeparate -count=1 — PASS.
- go test ./internal/account_stream -count=1 и go test ./internal/trading_robot/account_reconciler -count=1 — PASS. Account stream suite повторно запускалась отдельно после одного сбоя при первом параллельном запуске DB suites.
- go build ./... — exit 0; Go сообщил только о невозможности записать локальный module stat cache из-за sandbox. Компиляция всех пакетов завершилась.
- git diff --check — PASS.

Незакрытых T-50 findings нет. Runtime generation publisher t-41, targeted resolver t-69 и net-position watermark t-73 остаются отдельными владельцами и не являются блокерами завершения T-50.
