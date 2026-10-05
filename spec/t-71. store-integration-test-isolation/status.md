# Статус t-71

Текущий этап: 05 — реализация.
Статус задачи: IN_PROGRESS.

## Baseline и рабочая область

- Базовый HEAD: `50add9a09cd38daf4a9acc7ebc52adf76971e91f`.
- Снимок исходных пересекающихся файлов: `/tmp/t71-short-task-baseline-20261005/`.
- Снимок пересекающегося T-65 WIP: `/tmp/t65-execution-baseline-20261005/`; сохранять и не перезаписывать.
- В worktree остаются чужие пользовательские и T-65 изменения; их не приписывать T-71 и не перезаписывать.

## Решения и прогресс

- Пользователь принял T71-R1: global empty-state oracle проверяется через unit seam; общая БД не очищается для создания пустого состояния.
- Schema/migration lifecycle tests отделены от shared-DB runtime suite; миграции и production behavior вне scope.
- Stage 03 завершён независимым SPEC-002 со статусом «ГОТОВО К ПЛАНИРОВАНИЮ». Его evidence статическое; соответствие кода AC не подтверждено.
- `acceptance_criteria.md` обновлён до r2: определены representative process/barrier oracle для concurrency и контролируемый cleanup-failure oracle.
- План `plan.yaml` обновлён до r2 при закрытии T71-SPEC-004; пользователь одобрил план ответом «продолжай», этап 05 начат.

## Evidence

### PREPLAN-001 (предварительное)

- Команда: `go test ./internal/store -run 'TestBuildTradingDates_Empty|^$'`.
- Результат: PASS для unit empty seam и компиляции пакета; реальная БД не подключалась.
- `gofmt` ранее выполнен для изменённых Go-файлов; `git diff --check` ранее завершился без замечаний.
- Это evidence из прежней незавершённой работы; оно не подтверждает AC общего процесса и не заменяет validations из `plan.yaml`.

### Реализация 05 — продолжение

- `internal/store/metrics_filter_test.go`: ключи execution уникальны для вызова/subtest; ошибки `CreateExecution` и `SaveGeneralReport` теперь приводят к явному test failure; cleanup ограничен уникальным `ts_name`, выполняется в FK-порядке и сообщает ошибки SQL/Close.
- `internal/store/account_event_store_test.go`: пустые read cases используют уникальные account IDs вместо статических строк.
- `gofmt` по двум указанным Go-файлам — PASS.
- `go test ./internal/store -run '^$'` — PASS (compile-only, без DB).
- `go test ./internal/store -run '^(TestMetricsFilterV2_|TestAccountEventStore_|TestBuildTradingDates_Empty)' -count=1` — PASS на DSN, прошедшем `internal/testdb.URL(t)` guard.
- `TestRunFixtureCleanupReportsFailure` добавлен как unit seam: искусственная ошибка передаётся reporter-функции; `go test ./internal/store -run '^(TestRunFixtureCleanupReportsFailure|TestBuildTradingDates_Empty)$' -count=1` — PASS.
- Два независимых одновременных процесса `go test ./internal/store -run '^TestMetricsFilterV2_CombinedFilters$' -count=1` — PASS оба; каждый процесс создаёт собственный invocation prefix. Это process-level evidence без DB barrier и sentinel reader, поэтому VAL-SHARED-DB-REPEAT-CONCURRENT не закрыта.
- `go test ./internal/store -run '^TestMetricsFilterV2_CombinedFilters$' -count=2` — PASS; оба последовательных прогона очищают и повторно используют только свой scope.
- Полный runtime прогон `go test ./internal/store -skip '^(TestT63D3|TestT63_AC_|TestCorrectionR11|TestSourceMarker|TestT63R11)' -count=1` — FAIL. Он обнаружил и привёл к исправлениям T-71 fixtures в `deal_test.go` (параметр типов), `sma_store_test.go` (статический ticker вместо owned ticker), `robot_infra_store_test.go` (cleanup robot_runs по несуществующей колонке) и `robot_run_store_test.go` (невалидный UUID в DB query). Другой failure `TestExecutionStore_CreateExecutionWithLabels` связан с тем, что production код намеренно не сохраняет execution-label links; эту семантику T-71 не меняет. Из-за cleanup failures часть неуспешных fixtures могла остаться в общей test DB; дальнейшие DB-прогоны приостановлены до очистки/пересоздания test DB её владельцем. Основная БД не использовалась.
- После уведомления пользователя о очистке БД runtime suite повторён: FAIL до проверки fixture behavior, потому что guard-прошедшая `*_test` БД не содержит подготовленную схему (`account_events`, `account_snapshots`, `execution_labels` и другие relations отсутствуют). Миграции запрещены scope задачи; дальнейшие DB tests не запускать до подготовки схемы владельцем БД.
- При следующем запросе пользователя suite повторён на БД с подготовленной схемой. Полный runtime suite завершился FAIL: `TestExecutionStore_CreateExecutionWithLabels` ожидает execution-label links, отключённые текущим контрактом; identity refusal tests не могут удалить намеренно защищённые source-history fixtures; несколько position transition tests не проходят свои identity/error expectations. Для T-71 исправлены absolute count assertions торговых дат (сравнение с отфильтрованным общим baseline) и конфликт live-run fixture (разные robot IDs для expired/future runs).
- `go test ./internal/store -run '^(TestGetTradingDatesFiltered_Integration|TestAcquireRun_ExtremeLeaseUntil)$' -count=1` — PASS.
- `go test ./internal/store -run '^(TestMetricsFilterV2_|TestAccountEventStore_|TestBuildTradingDates_Empty|TestGetTradingDatesFiltered_Integration|TestAcquireRun_ExtremeLeaseUntil|TestStore_SaveDeals|TestStore_FindBy_|TestSMAStore_GetPricesByTicker|TestSMAStore_GetAllTickers)' -count=1` — PASS на подготовленной guarded `*_test` БД.
- После дополнительных targeted проверок `go test ./internal/store -run '^$'` и `git diff --check` по исправленным T-71 fixtures — PASS. Общий runtime suite всё ещё FAIL по указанным выше tests; это не PASS полного VAL-SURFACE/VAL-FINAL.
- `TestT63SourceMarkerRefusal` использует disposable DB, которую удаляет родительский migration fixture; отключён account row cleanup только в этом сценарии, потому что source-history trigger запрещает удаление этих намеренно immutable rows. Это отделяет lifecycle fixture от shared runtime cleanup. `gofmt`, compile-only и `git diff --check` после этой правки — PASS; сам migration lifecycle test не запускался.
- Добавлен opt-in `TestT71ProcessIsolationHarness`: отдельные worker processes, PostgreSQL advisory barrier, независимый reader, account/security sentinels, forced-failure cleanup и sequential rerun. Первый запуск (`T71_RUN_PROCESS_HARNESS=1 go test ./internal/store -run '^TestT71ProcessIsolationHarness$' -count=1 -v`) завершился FAIL: parent не увидел оба worker locks в `pg_locks` за timeout. Harness переведён на ready marker files при сохранении advisory release lock; timeout path снимает barrier, дожидается workers и адресно убирает только их текущие fixtures.
- Следующий запуск harness завершился FAIL до барьера: worker security fixtures содержали NULL `supertype`, что несовместимо со сканированием `SecuritiesStore.FindBy`. Поля `supertype`, `instrument_type` и `instrument_category` заданы явно в fixture.
- `GOCACHE=/tmp/t71-gocache T71_RUN_PROCESS_HARNESS=1 go test ./internal/store -run '^TestT71ProcessIsolationHarness$' -count=1 -v` — PASS. Harness подтвердил два параллельных процесса на подготовленной guarded `*_test` БД, удержание fixtures на barrier, чтение account/security scope и sentinel независимым reader до и после controlled worker failure, адресную очистку, а также последовательный повтор обоих worker cases. Это закрывает evidence для VAL-SHARED-DB-SENTINEL и VAL-SHARED-DB-REPEAT-CONCURRENT; основной БД и миграции не использовались.
- `git diff --check` по изменённому harness и status — PASS.
- После этих правок `gofmt`, `go test ./internal/store -run '^$'` и `git diff --check` — PASS.
- `git diff --check` для двух файлов — PASS.
- Полный SQL/assertion inventory повторён; migration/schema lifecycle файл исключён. Sentinel preservation и два независимых параллельных процесса пока не проверены.

## Открытая работа и gates

- План охватывает оставшиеся broad cleanup, уникальность global/natural keys, account-scoped cleanup/errors, unit seams и shared-DB validations.
- Обязательные runtime проверки выполняются только на заранее подготовленной `*_test` БД через `internal/testdb.URL(t)`; `shares_analyzer` запрещена. Нельзя запускать миграции.
- VAL-SHARED-DB-SENTINEL и VAL-SHARED-DB-REPEAT-CONCURRENT подтверждены opt-in process harness на подготовленной `*_test` БД.
- Полный runtime suite имеет FAIL, указанный выше; DB validation не повторять на оставшейся общей test DB, пока её владелец не очистит/не пересоздаст её.
- После approval плана начать этап 05. Затем пройти все task/phase validations и передать полностью готовый результат на этап 06.
