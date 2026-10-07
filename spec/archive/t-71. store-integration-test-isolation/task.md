# t-71: Изоляция store-интеграционных тестов

Flow: short-task-flow
Инструкция: `.claude/promts/short-task-flow.md`
Статус: COMPLETE
Baseline: `50add9a09cd38daf4a9acc7ebc52adf76971e91f`; снимок T-71 — `/tmp/t71-short-task-baseline-20261005/`; снимок пересекающегося T-65 WIP — `/tmp/t65-execution-baseline-20261005/`.

## Результат и границы

Изолировать runtime integration tests пакета `internal/store` для повторного и конкурентного запуска на общей заранее подготовленной `*_test` PostgreSQL БД. Схема, production behavior, миграции и тестирование на рабочей БД вне задачи. Существующие полные-flow artifacts сохраняются как история; этот документ — актуальная сводка выбранного short flow.

## Приёмка

- Каждый runtime fixture использует принадлежащий тесту account или естественный уникальный ключ; cleanup адресный, соблюдает FK-порядок и сообщает ошибки.
- Чужие строки сохраняются; повторный и параллельный запуск не присваивает/не удаляет fixtures соседа.
- Глобальные assertions допускают существующие строки; empty-state oracle проверяется без очистки общей БД.
- Runtime surface не содержит широких `TRUNCATE`, `DELETE` или отвязывающих всех строк `UPDATE`; disposable schema/migration lifecycle tests выделены отдельно.
- `core/testing.md` описывает ограничения общей `*_test` БД и не разрешает рабочую БД или миграции для тестов.

## Связи и риски

SQL setup → scoped fixtures → store API/assertions → test cleanup. Account scope применяется к account-owned таблицам; ticker, execution и label используют собственные ключи. Независимый reader в двухпроцессном harness сверяет account/security fixtures и sentinel до и после успешного и принудительно ошибочного worker. `account_identity_migration_test.go` — отдельный disposable DB lifecycle контур.

## Работа

- [x] Уникализировать global/natural-key и account-scoped fixtures; ограничить cleanup владельцем и показывать ошибки cleanup/close.
- [x] Устранить глобальные предположения в assertions; отрицательный label lookup тоже использует уникальное имя теста.
- [x] Добавить empty-state и cleanup-failure unit seams, а также opt-in process/barrier/sentinel harness.
- [x] Сверить runtime SQL mutation inventory `internal/store`: broad cleanup не найдено; runtime cleanup адресный. Migration/schema lifecycle классифицирован отдельно.
- [x] Сверить инструкции `core/testing.md` с REQ/AC и ограничениями БД.

## Проверено и осталось

- `GOCACHE=/tmp/t71-gocache go test ./internal/store -run '^TestExecutionLabelStore_GetLabelByName$' -count=1` — PASS на guarded подготовленной `*_test` БД.
- `GOCACHE=/tmp/t71-gocache go test ./internal/store -run '^(TestRunFixtureCleanupReportsFailure|TestBuildTradingDates_Empty)$' -count=1` — PASS без БД.
- `GOCACHE=/tmp/t71-gocache go test ./internal/store -run '^$'` — PASS, compile-only.
- `GOCACHE=/tmp/t71-gocache T71_RUN_PROCESS_HARNESS=1 go test ./internal/store -run '^TestT71ProcessIsolationHarness$' -count=1 -v` — PASS: параллельные workers, независимые sentinel reads, controlled failure cleanup и последовательный повтор.
- Ранее целевой runtime набор T-71 для metrics, account events, trading dates, lease, deals, securities и SMA — PASS на guarded подготовленной `*_test` БД.
- Статический просмотр полного runtime SQL/assertion surface — broad mutations не найдены; глобальные counts проверяются по принадлежащим fixtures либо допускают общий baseline. Исправлен `GetLabelByName` с литерала `non_existent` на уникальное тестовое имя.
- `gofmt -d` и `git diff --check` для текущих изменений — PASS.
- Полный runtime suite ранее завершился FAIL на execution-label contract, immutable identity refusal и position transition expectations. Эти падения не исправлялись изменением production behavior; полный пакетный runtime suite не заявляется как PASS. Основная БД и миграции не использовались.
