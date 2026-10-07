# Финальная проверка: единый account catch-up и typed read API (t-50)

Статус: PENDING — COR-003
Проверка: COR-002 verdict сохранён как исторический; интеграция с актуальным master требует нового 06
Область: COR-003 REQ/AC/CON r7/r7/r6, plan revision 5 и интегрированный target tree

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

## COR-003 — итоговая проверка ожидает выполнения

Интеграция с master `8980ccf` выявила несовместимость T-50 с t-74 OrderID-only контрактом. В коде убран ExecID fallback для Trade coverage и добавлен GetOrders preflight всей выборки до применения. Нормативная delta внесена в requirements/AC/constraints r7/r7/r6 и plan revision 5. До независимого SPEC-007, `VAL-SOURCE-ADAPTERS`, фазовой/финальной верификации этот документ не подтверждает PASS для интегрированного дерева.

Промежуточные validations COR-003: preflight обычного и process catch-up путей, Trade coverage без ExecID fallback, полный `internal/trading_robot/position`, `TestDB_TradeCatchUpCoverageUsesPerOrderFills`, process-level source outcome/Account ack test, YAML parse и `git diff --check` — PASS. DB-backed test использовал `internal/testdb.URL(t)` на `*_test` БД. `go build ./...` не проходит из-за отсутствующего в интегрированном master tree `HealthRegistry.SetSupervisorAlive`, который присутствует только в пользовательском незакоммиченном WIP основного checkout; это изменение не переносилось в T-50. SPEC-007 независимым контекстом не проверен; `VAL-FINAL` остаётся PENDING. После синхронизации с master `08e679c` кодовый пакет `internal/trading_robot/position` повторно прошёл; итоговый merge commit в master — `2f66d2d`.
