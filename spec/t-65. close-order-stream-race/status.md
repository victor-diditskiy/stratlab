# Итоговый статус T-65 — COMPLETE (2026-10-08)

## Execution update: phase-1/task-1.1

Task-1.1 завершена; runtime AC остаются локальными evidence этой task и будут reconciled на назначенных phase/final validations. Реализация находится в code checkout d296 на базе HEAD cc8453481ba51f9c663ca100d12c60127f89f4d3; проверенный snapshot/delta сохранён в /private/tmp/t65-task1-1-evidence-20261008/ (tracked diff и пять task Go artifacts).

- Реализованы shared FOR SHARE locks robot/run parents, scoped FOR UPDATE целевой позиции, общий evidence-aware transition core и additive committed API. Обычные store методы сохраняют borrowed tx ownership; setters используют guarded locked path.
- Добавлен AC-DATA-003 non-close race: opening→failed против позднего MarkOpen; поздний writer повторно видит terminal status и не пишет audit. Commit-error boundary очищает outcome, не публикуя snapshot.
- E65-1.1-DB-001 / VAL-1.1-db: GOCACHE=/private/tmp/t65-go-cache go test -mod=readonly ./internal/store -run '^(TestT65_Store_|TestPositionStore_)' -count=1 — PASS; включая AC-DATA-003 close/non-close transitions, независимые позиции общего robot/run, borrowed rollback+commit, committed outcome/conflict и существующие PositionStore cases.
- E65-1.1-COMPILE-001 / VAL-1.1-compile: GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly -run '^$' ./internal/trading_robot/... ./internal/store/... ./internal/di/... — PASS.
- E65-1.1-CONSUMERS-001: таргетная регрессия TestRobotRunStore_Lifecycle, выбранных OrderStore/TradeStore случаев, TestT63IdentityMaterialization, TestT63KnownOrderMetadata — PASS.
- E65-1.1-WRITERS-001 / VAL-1.1-writers: статический просмотр status writers, evidence setters, commit/error paths и public reader — PASS; общий transition path повторно проверяет owner/account/run под locks, публичный reader не использует mutation lock.
- E65-1.1-FORMAT-001 / VAL-1.1-format: gofmt -l по task Go artifacts пуст; git diff --check tracked и git diff --no-index --check /dev/null по двум untracked файлам — PASS.
- Task-1.1 COMPLETE. Неиспользованные заранее объявленные robot_infra_store_test.go edits не потребовались: scoped fixtures уже работали на текущем baseline без глобального cleanup.

## Execution update: phase-1/task-1.2 IN_PROGRESS

Baseline task-1.2: чистое состояние затронутых tracked Go inputs на d296 HEAD cc8453481ba51f9c663ca100d12c60127f89f4d3 восстановлено в /private/tmp/t65-task1-2-baseline-20261008/; новый book_transaction_test.go до task отсутствовал. Текущие edits ограничены task-1.2 artifacts.

- Добавлен обязательный ApplyPositionCommitted в scoped/consumer interfaces и bound adapter; адаптированы fakePositions и независимый benchPositionStore.
- Внедрён общий ambient transaction guard на HandleStrategySignal/HandleExecutionResult, order/trade live и catch-up paths, RestorePositions/LoadHeld, ReconcileSymbol, ReconcileFromOrders/Trades и private recovery apply boundary. Typed ReconciliationError сохраняет errors.Is для sentinel.
- Добавлены TestT65_Runtime_AC_DATA_006 и TestT65_Runtime_CatchUpAmbientTransaction с in-process SQL transaction seam; все subtests PASS: GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^TestT65_Runtime_' -count=1 -v.
- TestDB_T65_Runtime_AC_DATA_006 PASS: GOCACHE=/private/tmp/t65-go-cache go test -mod=readonly ./internal/trading_robot/position -run '^TestDB_T65_Runtime_' -count=1 -v. Тест использует уникальные synthetic account/robot/run/position IDs и адресный cleanup.
- Compile-only consumers PASS после API изменения: GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly -run '^$' ./internal/trading_robot/... ./internal/store/... ./internal/di/...
- E65-1.2-ENTRY-001 / VAL-1.2-entry-inventory: static inventory всех применимых runtime entries из CON-DATA-005 — PASS; guards стоят до store/broker/read/once/segment/effect branches, catch-up errors сохраняют errors.Is sentinel, facade.go и robot_process.go без delta, AccountID остаётся явным, optional ApplyPositionCommitted fallback отсутствует.
- E65-1.2-FORMAT-001 / VAL-1.2-format: gofmt -l и tracked/untracked whitespace checks по task-1.2 artifacts — PASS.
- Task-1.2 COMPLETE. Установлены phase-1 validations: CP-1-compile и CP-1-unit — PASS; CP-1-inventory — PASS по inventory/ownership сверке и сохранённой исходной дельте. Phase-1 APPROVED; checkpoint: checkpoint_phase-1.yaml. AC-DATA-006 evidence остаётся scoped к своей task; общая AC reconciliation выполняется на назначенных следующих validations.


Текущий этап: 05 execution, phase-3/task-3.1 IN_PROGRESS по plan r12.
Общий статус: IN_PROGRESS; phase-2 APPROVED, task-2.3 COMPLETE. Baseline task-3.1 пересекающихся test artifacts сохранён в `/private/tmp/t65-task3-1-baseline-20261008/`; рабочий код — d296, нормативные документы — основной checkout.

Общий статус: IN_PROGRESS; SPEC-006 закрыл VER-010—012 без новых findings. Пользователь разрешил полный execution формулировкой «исправь и продолжай» после запроса approval plan r10.
SCR-65-007/008 зафиксированы в CON r7; SQL/concurrency evidence будущих implementation checks ещё отсутствует.

## Рабочая область и авторизация

- Baseline перед коррекцией SPEC-003: `/private/tmp/t65-spec003-correction-baseline-20261008/`; перед коррекцией VER-008/010: `/private/tmp/t65-spec004-correction-baseline-20261008/`. Код в d296 не менялся.

- Нормативные документы ведутся в основном checkout, code baseline — worktree d296. На correction pass код не менялся; текущий HEAD обоих checkout `cc8453481ba51f9c663ca100d12c60127f89f4d3`.
- Историческая актуализация 2026-10-07/08 импортировала 11 нормативных файлов из основного checkout в отдельный worktree 482 на HEAD `08e679c`; эта lineage не описывает текущий d296 baseline. Старые копии и manifest: `/private/tmp/t65-doc-refresh-20261007-z38zgbnr/`. Чужой WIP T-58/T-69/T-75 сохраняется.
- T-63 scoped code и нормативные 3/3/10 доступны в текущем baseline. Источник документов: `/Users/vdiditskiy/go/src/github.com/victor-diditskiy/finam-downloader/spec/backlog/t-63. account-identity-scoping/`.
- Все три T-50 catch-up entrypoint присутствуют в d296 HEAD: `ReconcileFromOrdersForCatchUp`, `ApplyOrderStateForCatchUp`, `ReconcileFromTradesForCatchUp`. Behavior guard coverage остаётся непроверенным. T-71 scoped fixture helper также присутствует.

## Фактический прогресс

Исторические пункты ниже описывают состояние до execution plan r10; актуальный прогресс и evidence указаны в execution updates выше.

- 7 tasks плана не завершены. `ApplyPositionCommitted`, ambient-tx sentinel и четыре planned create
  test artifacts отсутствуют; ни один из 54 именованных acceptance tests plan r3 локально не найден.
- Сравнение 25 artifacts и указанная далее детализация относятся к историческому worktree 482/HEAD `08e679c`; это не current d296 inventory. Перед implementation переопределить changed surface относительно сохранённого baseline d296.
- Все runtime AC остаются PENDING. Исторические compile/DB результаты не перенесены как актуальный PASS.
- 2026-10-08 подготовлены REQ-COMP-007 и наблюдаемый oracle AC-COMP-007. SPEC-003 независимо проверил REQ r3/AC r6/CON r7/plan r5 и вернул VER-007—009; correction и последующая delta review продолжаются.
- Исправлены baseline store locks, trade insert/replay и owner references; AC/CON дополнили SQL
  shared-parent oracle, replay/refusal и catch-up transaction guards. Подробности — proposal_review.md.
- Независимый read-only review кандидатов SCR подтвердил: parent locks должны стать совместимыми shared locks (предпочтительно `FOR SHARE`, не только `FOR KEY SHARE`) с regression всех consumers; общий keyed registry должен быть единым lock domain для раннего order evidence, result/recovery и trade apply, ref-counted, с release/reacquire вокруг backoff. Review подтвердил дизайн-кандидаты, не проверял обновлённые CON и не является 03 по полному пакету.
- Plan r7 после SPEC-003 синхронизирует start gate, T-50 validation inventory, lock artifact ownership и verification lineage. Он ожидает delta 03 и planning approval. Автоматические phase gates/new sessions сняты по task_flow.

## SPEC-003 и коррекция

- SPEC-003: ТРЕБУЕТ ДОРАБОТКИ; VER-007/008 MAJOR, VER-009 MINOR — [verification.md](verification.md#SPEC-003). Delta review выявила VER-010 MINOR из-за dangling history references; на следующем этапе SPEC-004 оставался открытым до correction plan r8; SPEC-006 подтверждает его закрытие.
- Исправлены плановые противоречия SCR-65-007/008, текущая source lineage d296/main, и T-50 inventory. Отдельный перенос T-50 не требуется.
- Ошибка self-append reviewer остановлена; verification.md восстановлен, SPEC-003 и краткая история SPEC-002 присутствуют. Baseline до коррекции сохранён выше.
## Следующий шаг и открытое

1. Выполнить task-1.1 и назначенные task validations.
2. До DB validation проверить доступность подготовленной разрешённой `*_test` schema; при отсутствии оставить DB evidence PENDING и продолжить независимые static/unit работы, если возможно.

## Проверки этой актуализации

- CON r7/plan r7 corrections подготовлены после SPEC-003; static source inventory and YAML are rechecked, SQL/runtime checks не запускались.

- E65-DOC-001: статическая карта result/order/trade/recovery/store/guards и меж-checkout сравнение — выполнено.
  Подтверждает приведённые findings, не runtime AC.
- E65-DOC-002: `go vet ./internal/store` — FAIL до анализа: неполный vendor, зависимости не найдены.
- E65-DOC-003: `GOPROXY=off GOSUMDB=off go vet -mod=readonly ./internal/store` — FAIL:
  `AvgLossBars` повторяет `avg_loss_bars` в `internal/store/report.go:152,173`.
  Файл вне текущей актуализации; не исправлялся и не маскировался отключением vet.
- БД, runtime tests, сборка, broker RPC, миграции, commit и push не запускались.
- E65-DOC-004: YAML разобран; 7 tasks, ацикличные dependencies и coverage всех 58 AC;
  task/validation ссылки и 16 локальных Markdown targets — PASS.
- E65-DOC-005: `git diff --check` и отдельный `git diff --no-index --check` для всех
  untracked T-65 artifacts — PASS по whitespace; Go-файлы побайтово равны сохранённому baseline.
  Checks документов не подтверждают runtime AC.

---

## Исторический status из основного checkout (2026-10-05)

Следующая запись сохранена для traceability; её implementation-progress и environment findings
не соответствуют нынешним checkout. Текущее состояние приведено выше.

# Статус задачи t-65

Plan revision: 3
Requirements revision: 2
Acceptance criteria revision: 4
Constraints revision: 5
Verification revision: 4 / SPEC-001 (документальная актуализация lineage)
Общий статус: IN_PROGRESS; task-1.1 реализуется, обязательная DB validation заблокирована отсутствием чистой disposable `*_test` БД

## Текущий baseline

- HEAD на момент актуализации: `50add9a09cd38daf4a9acc7ebc52adf76971e91f`.
- T-63 завершена: status COMPLETE, requirements/AC/constraints/verification = 3/3/10/9,
  plan revision 14. Scoped production API с `AccountID` и `OrderRef.IdentityID` — baseline интеграции.
- T-41: requirements/AC/constraints = 2/2/2; в constraints остаётся stale ссылка на T-63 constraints r3.
  Исправление принадлежит владельцу T-41 и не блокирует T-65.
- Перед редактированием копия исходного каталога T-65 сохранена в
  `/tmp/t65-refresh-baseline-current/t-65. close-order-stream-race/`.
- Рабочее дерево содержит множество чужих изменений. Изменялись только документы каталога T-65;
  код и чужие артефакты не затрагивались.

## Результат обновления

- Обновлены consumed revisions и зафиксирован единственный production profile: scoped.
- Baseline raw `close_order_id` сохранён только как изолированная compatibility fixture.
- T-63 больше не обозначается как WIP; её завершённость не трактуется как повторная verification кода.
- Ядро T-65 остаётся актуальным: общий per-position ordering для result/stream/recovery,
  evidence-aware transitions, межпроцессная сериализация и точный terminal cleanup.

## Проверено и осталось

- Baseline кода и полного `git status` сохранён в `/tmp/t65-execution-baseline-20261005/`;
  копии `position_store.go`, `position_store_closing_test.go` и `robot_infra_store_test.go` сохранены до edits.
- По явному поручению пользователя расширена test surface: `internal/store/robot_infra_store_test.go`.
  В helper исправлен FK-порядок очистки, SQL/Close errors больше не подавляются, добавлен preflight
  для immutable legacy history. Plan r3/constraints r5 отражают эту узкую validation-only дельту.
- `go test ./internal/store -run '^(TestT65_Store_|TestPositionStore_)' -count=1 -v` до исправления
  helper — FAIL: старые тесты сталкивались с identity conflicts и остаточными positions.
- Повторный `go test` после FK-order правки показал, что текущая *_test база содержит immutable
  legacy source history (`t63: unresolved source history prevents delete`). Preflight затем проверен
  targeted `TestPositionStore_MarkClosingAndRevert`: он отказывает до cleanup с сообщением
  `refusing global test cleanup: immutable legacy history exists; use a clean disposable *_test database`.
  После первого прогона старый helper успел выполнить глобальные cleanup statements на *_test DB;
  точный объём удалённых тестовых строк неизвестен. Новая версия до DML при legacy history не доходит.
- `env -u TEST_DATABASE_URL go test -run '^$' ./internal/trading_robot/... ./internal/store/... ./internal/di/...`
  — PASS после повторного запуска вне sandbox из-за запрета доступа к системному Go cache.
- `go vet ./internal/store` до правки helper — FAIL на существующем дублирующемся JSON-теге `AvgLossBars` в
  `internal/store/report.go:152,173`; файл вне T-65 change surface.
- `gofmt -w internal/store/robot_infra_store_test.go` выполнен; `gofmt -l` для helper возвращает
  пустой результат.
- Compile-only после правки helper — PASS: `env -u TEST_DATABASE_URL go test -run '^$'
  ./internal/trading_robot/... ./internal/store/... ./internal/di/...` (вне sandbox из-за Go cache).
- Повторный `go vet ./internal/store` подтверждает только прежний duplicate JSON tag в
  `internal/store/report.go:152,173`.
- `task-1.1` начата после восстановления сессии: в `position_store.go` добавлены private scoped
  `FOR UPDATE` reader, additive `ApplyPositionCommitted`, typed operation/result и отказ ambient tx;
  существующие методы сохраняют signatures и контекстное владение borrowed transaction.
- Для повторов/замены evidence добавлены проверки same-target, close/open identity и owner; в
  `position_store_closing_test.go` добавлен `TestT65_Store_CommittedCloseTransitionChecksEvidence`
  (changed → same-effect no-op → чужое close evidence конфликтует без второго audit).
- Создан `position_store_transaction_test.go` с `TestT65_Store_CommittedTransitionRejectsAmbientTransaction`:
  проверяет различимый отказ и то, что transaction остаётся доступна caller.
- Создан `position_store_transition_concurrency_test.go` с `TestT65_Store_ConcurrentCloseEvidenceIsSerialized`:
  два одновременных close с разными identity должны дать один commit, один evidence conflict и один audit.
- `gofmt` выполнен для трёх изменённых Go-файлов. Compile-only с временным cache прошёл:
  `GOCACHE=/tmp/finam-go-cache env -u TEST_DATABASE_URL go test -run '^$' ./internal/store ./internal/trading_robot/position ./internal/di`.
- `GOCACHE=/tmp/finam-go-cache go vet ./internal/store` — FAIL только по существующему duplicate JSON tag
  `AvgLossBars` в `internal/store/report.go:152,173`; файл вне T-65 change surface.
- Поведенческая store validation, including новая именованная интеграционная проверка, пока не запускалась
  на чистой disposable DB. Предыдущий preflight доказал наличие immutable legacy history в настроенной
  `*_test` БД и блокирует setup до cleanup. Нужна заранее подготовленная scoped T-63 schema без этой
  истории; миграции/DDL не запускались. Пока это не выполнено, task-1.1 и зависимые tasks остаются
  незавершёнными. Vet finding в `report.go` и downstream stale reference T-41 вне T-65 scope.

- SPEC-004 delta 03: VER-007—009 закрыты; VER-010/011 найдены и исправлены в plan r8/history note. Повторная независимая delta закрыла VER-010/011 и выявила VER-012; correction подтверждена SPEC-006, новых findings нет. Подробно: [verification.md](verification.md#SPEC-004). Резервная копия verification до записи: `/private/tmp/t65-verification-before-delta-20261008.md`.

- SPEC-006 и постпроверка plan r9: PASS документарной delta 03, VER-010—012 закрыты. User approval full execution: «исправь и продолжай». Plan r10 active. Baseline планирования: `/private/tmp/t65-plan-r9-before-planning-20261008.yaml`, `/private/tmp/t65-status-before-planning-20261008.md`. Code task-1.1 baseline d296: `/private/tmp/t65-task1-1-baseline-20261008/` (пересекающиеся store-файлы сохранены до edits; d296 HEAD `cc8453481ba51f9c663ca100d12c60127f89f4d3`).

- 2026-10-08: Начата phase-1/task-1.1. Код до изменений чистый по объявленным task artifacts; baseline сохранён вне workspace. До task validation записать результаты и AC evidence.

## Execution update: phase-2/task-2.1 IN_PROGRESS (2026-10-08)

До правок сохранён baseline task-2.1 в `/private/tmp/t65-task2-1-baseline-20261008/`; актуальная проверенная дельта,
включая tracked и untracked Go artifacts, сохранена в `/private/tmp/t65-task2-1-current-20261008/`.

- Продолжен result/order ordering: ref-counted keyed registry с ref для holder/waiter, result path получает общий
  per-position lock и повторно сверяет pending, order path берёт тот же lock до повторной attribution/evidence и
  вызывает locked core без вложенного acquire. Result и order status/evidence transitions используют mandatory
  committed API; AcceptOpen атомарно bind-ит первое open evidence. Ошибочный/недостоверный result не публикует
  канон и не очищает pending; closed cleanup требует совпадающего evidence.
- Fake committed API теперь моделирует прежние failure injection points и committed snapshot без aliasing. Уточнены
  устаревшие unit ожидания: post-commit отдельного GetPositionByID нет, а failed/invalid result сохраняет точный pending.
  Добавлен `TestT65_Ordering_RegistryRetainsEntryForWaiters` с удерживаемым waiter и проверкой освобождения entry.
- E65-2.1-BEHAVIOR-001 / VAL-2.1-behavior: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^TestT65_(Result|Ordering)_' -count=1 -v` — PASS. По текущей дельте найден только registry lifecycle case; полный согласованный список именованных Result/Ordering AC cases ещё не реализован, поэтому validation и task остаются IN_PROGRESS.
- E65-2.1-LEGACY-001 / VAL-2.1-legacy: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^(TestBook_|TestClose_|TestApplyOrder|TestApplyTrade_|TestRecalc_)' -count=1` — PASS.
- E65-2.1-COMPILE-001 / VAL-2.1-compile: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly -run '^$' ./internal/trading_robot/... ./internal/store/... ./internal/di/...` — PASS.
- E65-2.1-STORE-UNIT-001: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/store -run '^(TestT65_Store_|TestPositionStore_)' -count=1` — PASS для реально выполненных unit cases; integration cases при удалённом TEST_DATABASE_URL не выполнялись и не засчитываются как PASS.
- E65-2.1-FORMAT-001: `gofmt` выполнен по task Go artifacts; `git diff --check` — PASS. VAL-2.1-locking требует отдельной статической полной трассировки и ещё не закрыта.
- Предыдущая запись о незавершённых тестах task-2.1 superseded итогом execution update ниже.

### Delta после E65-2.1-BEHAVIOR-001 (тот же execution state)

- В `book_ordering_test.go` добавлен `TestT65_Result_AC_HAPPY_002_BindsAcceptedOpenEvidence`: accepted result связывает первое typed open evidence, сохраняет status `opening`, обновляет канон и очищает только совпавший pending. Повторный selector `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^TestT65_(Result|Ordering)_' -count=1 -v` — PASS; E65-2.1-BEHAVIOR-002 заменяет BEHAVIOR-001 для текущего snapshot.
- Обновлён current snapshot: `/private/tmp/t65-task2-1-current-20261008/`.
- VAL-2.1-locking / E65-2.1-LOCKING-001: статически прослежены result/order public acquisition, все committed transition exits, ref increments/decrements и last-release deletion; нет legacy status/evidence writer calls, nested acquire или SQL под `segMu`; cleanup выполняется после подтверждённого committed snapshot и через request/position/intent CAS. PASS для проверенного task-2.1 source snapshot. Полная AC matrix всё ещё не покрыта, task остаётся IN_PROGRESS.

### Повтор после расширения test fixtures

- E65-2.1-POSITION-UNIT-001: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -count=1` — PASS (весь package unit suite; DB-only cases без TEST_DATABASE_URL не засчитываются).
- При полном запуске обнаружено, что прежний `TestApplyCloseRejectedReverts` создавал `closing` без close evidence и тем самым проверял vacuous refusal. Исправлен fixture: он заранее задаёт typed known close identity; fake committed RevertClosing теперь удаляет close evidence как production store. Реальная ветвь `closing→open`, очистка identity/order ID и held-size assertion проходят.
- После этой дельты VAL-2.1-behavior повторён: E65-2.1-BEHAVIOR-003, selector `^TestT65_(Result|Ordering)_` — PASS; `git diff --check` и targeted `gofmt -l` — PASS. Актуальный snapshot дополнен в `/private/tmp/t65-task2-1-current-20261008/`.

- Добавлен `TestT65_Result_AC_STATE_005_CleanupKeepsReplacementPending`: после замены request в pending успешный старый result не снимает новый request. E65-2.1-BEHAVIOR-004: selector `^TestT65_(Result|Ordering)_` — PASS, 3 cases; `git diff --check` — PASS. Текущий snapshot обновлён в `/private/tmp/t65-task2-1-current-20261008/`.


## Execution update: phase-2/task-2.1 COMPLETE; task-2.2 IN_PROGRESS (2026-10-08)

В plan r11 AC-CONC-004 перенесён с task-2.1 на task-2.2/VAL-2.2-ordering: его oracle включает trade apply и lock ownership, который создаёт зависимая task-2.2. Scope и oracle не менялись; полный approval r10 остаётся в силе. Plan и данный status хранятся в основном checkout. Code snapshot текущей дельты: `/private/tmp/t65-task2-1-current-20261008/`; исходный baseline: `/private/tmp/t65-task2-1-baseline-20261008/`.

- Result/order ordering реализован через общий ref-counted lock registry с waiter lifetime, revalidation attribution, locked order core и exact pending CAS. Status/evidence apply используют mandatory committed API; accepted open атомарно привязывает evidence, поздние результаты не регрессируют canonical status. Late close log сообщает фактический terminal status; конфликты получают отдельный bounded structured outcome без broker payload.
- VAL-2.1-behavior / E65-2.1-BEHAVIOR-005: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^TestT65_(Result|Ordering)_' -count=1` — PASS. Реализованные cases включают AC-HAPPY-001/002, AC-STATE-001—005, AC-EDGE-001—003, AC-CONC-001—003/007, AC-ERR-001—005, AC-OBS-001/002 и AC-SEC-001. AC-CONC-004 проверяется после task-2.2 согласно r11.
- VAL-2.1-legacy / E65-2.1-LEGACY-002: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^(TestBook_|TestClose_|TestApplyOrder|TestApplyTrade_|TestRecalc_)' -count=1` — PASS. Полный `./internal/trading_robot/position -count=1` тоже PASS.
- VAL-2.1-compile / E65-2.1-COMPILE-002: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly -run '^$' ./internal/trading_robot/... ./internal/store/... ./internal/di/...` — PASS.
- Ordering supplement / E65-2.1-RACE-001: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -race -mod=readonly ./internal/trading_robot/position -run '^TestT65_Ordering_AC_CONC_00[1237]_' -count=1` — PASS.
- VAL-2.1-locking / E65-2.1-LOCKING-002: read-only source trace всех result/order acquire/release, refcount и exits; status/evidence writers только committed API; SQL не выполняется под segMu, вложенный acquire отсутствует, cleanup подтверждён snapshot и CAS — PASS.
- VAL-2.1-format / E65-2.1-FORMAT-002: `gofmt -l` по task Go artifacts пуст; `git diff --check` пуст; `git diff --no-index --check /dev/null <path>` отдельно для четырёх untracked Go artifacts вернул пустой вывод — PASS.
- Task-2.1 COMPLETE. Обязательные validations этой task выполнены; AC-CONC-004 остаётся PENDING до task-2.2. Фазовые store validations не объявляются PASS на основании unit/fake tests.
- Следующая работа по plan r11: task-2.2 — retry без удержания position lock, fresh status после ожидания, close во время retry, callback/error/replay matrix. Обязательная replay DB validation остаётся отдельно pending до проверки безопасной `*_test` среды через `internal/testdb.URL(t)`.

## Execution update: phase-2/task-2.2 COMPLETE (2026-10-08)

Кодовая delta реализована только в worktree d296. Baseline до task-2.2: `/private/tmp/t65-task2-1-current-20261008/`; итоговый snapshot/baseline delta task-2.2: `/private/tmp/t65-task2-2-final-20261008/`.

- Общий ref-counted position lock registry перенесён в `PositionBook`; order apply и execution result используют его независимо от сегмента. Trade acquire происходит до первого insert, включая exact orphan replay без создания сегмента.
- Trade retry отпускает position lock до cancellable backoff, после ожидания повторно захватывает lock и перечитывает scoped position/owner перед следующей вставкой. Успешная новая вставка удерживает lock на recalc; duplicate, отказ, exhaustion и cancellation выходят без удержания lock. Persist-failure callbacks вызываются после unlock.
- Добавлены детерминированные `TestT65_Trade_CloseProgressesDuringRetryAndRetryReadsClosedPosition` и `TestT65_Ordering_AC_CONC_004_ResultOrderTradeSchedules` (result/order/trade first permutations): live close завершается до release backoff, trade retry перечитывает terminal position; final entry/exit fill и profit проверяются по обоим trade facts. Существующие direct helper consumers `TestT63TradeOutcomes` сохранены.
- E65-2.2-BEHAVIOR-003 / VAL-2.2-behavior: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^(TestT65_Trade_|TestT65_Ordering_|TestT63TradeOutcomes$|TestT63TradeReplayDoesNotCreateSegment$|TestT63ProductionBookAcceptsExactOrphanTradeReplayBeforeParentRead$|TestT63ProductionBook.*|TestApplyTrade_|TestRecalc_|TestApplyOrderAndTrade_)' -count=1 -v` — PASS.
- E65-2.2-RACE-003: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -race -mod=readonly ./internal/trading_robot/position -run '^(TestT65_Trade_|TestT65_Ordering_|TestApplyOrderAndTrade_Race)$' -count=1` — PASS.
- E65-2.2-PACKAGE-003: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -count=1` — PASS.
- E65-2.2-COMPILE-001: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly -run '^$' ./internal/trading_robot/... ./internal/store/... ./internal/di/...` — PASS.
- E65-2.2-FORMAT-002: gofmt и `git diff --check` на task-2.2 Go artifacts — PASS.
- E65-2.2-ORDERING-001 / VAL-2.2-ordering: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^TestT65_Ordering_' -count=1` — PASS; включает AC-CONC-004 result/order/trade schedules и independent-position progress.
- E65-2.2-DB-001 / VAL-2.2-replay-db: `GOCACHE=/private/tmp/t65-go-cache go test -mod=readonly ./internal/store -run '^(TestT65_TradeReplay_DB_PreparedSchema|TestT63_AC_REC_004_Store|TestT63_AC_REC_005_Store|TestT63_AC_REC_006_Store|TestT63LegacyOrphanOrderReplay)$' -count=1 -v` — PASS на подготовленной `*_test` scoped schema; helpers вызывают `testdb.URL(t)`, использованы synthetic account IDs и адресный cleanup, без CREATE/DROP DATABASE и миграций. Новая canonical orphan проверка подтверждает exact replay, changed content/identity refusal и отказ нового trade без parent. Plan r12 задаёт безопасный suite.
- E65-2.2-RETRY-OWNER-001 / VAL-2.2-retry-owner: source trace attempt budget, identity refusal, wait cancellation, unlock/reacquire, fresh owner read, duplicate и callback exits — PASS. Повторный initial DB oracle `ErrIdentityConflict` скорректирован на фактический store contract `ErrContentConflict` для canonical identity mismatch.
- Task-2.2 COMPLETE: все назначенные task validations PASS; AC-CONC-004 теперь доказан schedules, AC-COMP-007 — prepared-schema store test. Следующая задача phase-2 по plan r12 — task-2.3.

Текущая дельта ограничена `book.go`, `order_apply.go`, `trade_apply.go`, `book_ordering_test.go`, `trade_apply_test.go` и `internal/store/trade_replay_prepared_schema_test.go`; остальные dirty файлы — ранее существовавший WIP других частей t-65/задач.


## Execution update: phase-2/task-2.3 COMPLETE; phase-2 APPROVED (2026-10-08)

Code delta находится в worktree d296. Baseline пересекающихся recovery/order test artifacts task-2.3: `/private/tmp/t65-task2-3-baseline-20261008/`; итоговый snapshot: `/private/tmp/t65-task2-3-current-20261008/`. Baseline включает исходный `book_ordering_test.go` WIP и чистый HEAD snapshot `book_reconciled_test.go`; чужой WIP сохранён.

- Heavy recovery теперь после broker snapshot входит в общий ref-counted position lock по одной позиции, повторно читает owner/status/order evidence и пропускает устаревшую классификацию, если live fact изменил candidate. Все recovery status/evidence mutations используют обязательный `ApplyPositionCommitted`; повторного locking entry нет. Broker read/retry остаются вне critical section.
- `LoadHeld` использует списки как candidate IDs, под тем же lock перечитывает каждую позицию и синхронизирует только актуальные held/draft состояния. Удаление и замена `pendingPos` compare-and-delete/compare-and-set ограничены ID candidate; чужой pending не очищается.
- Добавлены все 11 acceptance cases task-2.3: AC-CONC-005/006/009/010, AC-REC-001—006 и AC-NFR-001. Controlled barriers покрывают остановленный broker read, stale snapshots, restart/replay, Stop и exact pending ownership.
- E65-2.3-BEHAVIOR-001 / VAL-2.3-behavior: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^TestT65_(Recovery|Lifecycle)_' -count=1 -v` — PASS.
- E65-2.3-REGRESSION-001 / VAL-2.3-regression: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^(TestT65_(Result|Ordering|Runtime|Trade)_|TestBook_|TestRestore|TestRecovery)' -count=1` — PASS.
- E65-2.3-WRITERS-001 / VAL-2.3-writer-inventory: source inventory `book.go`, `order_apply.go`, `book_recovery.go` — PASS; recovery содержит no raw status/evidence writer calls, все position-specific recovery используют shared lock/revalidation, network read/backoff вне lock.
- E65-2.3-FORMAT-001 / VAL-2.3-format: gofmt output пуст; tracked `git diff --check` и untracked `git diff --no-index --check /dev/null` output пуст — PASS.
- CP-2-compile: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly -run '^$' ./internal/trading_robot/... ./internal/store/... ./internal/di/...` — PASS.
- CP-2-unit: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^TestT65_' -count=1 -v` — PASS; все созданные non-DB TestT65 cases выполнены.
- CP-2-store: `GOCACHE=/private/tmp/t65-go-cache go test -mod=readonly ./internal/store -run '^(TestT65_Store_|TestPositionStore_)' -count=1 -v` — PASS на подготовленной `*_test` БД через `testdb.URL(t)`.
- CP-2-runtime-db: `GOCACHE=/private/tmp/t65-go-cache go test -mod=readonly ./internal/trading_robot/position -run '^TestDB_T65_Runtime_' -count=1 -v` — PASS на той же разрешённой `*_test` среде.
- CP-2-inventory: source/WIP ownership, revisions, planned artifacts, отсутствие migration/DDL/config/DI/metrics delta — PASS; фаза закрыта без потери исходного WIP.
- Task-2.3 COMPLETE; checkpoint `checkpoint_phase-2.yaml` записан как APPROVED на основании полного approval plan r10. Следующая задача — phase-3/task-3.1; её исходный overlapping baseline сохранён в `/private/tmp/t65-task3-1-baseline-20261008/`.

## Execution update: phase-3/task-3.1 COMPLETE (2026-10-08)

Code delta находится только в worktree d296; исходный baseline task-3.1 сохранён в `/private/tmp/t65-task3-1-baseline-20261008/`. `helpers_test.go` совпадал с baseline до этой задачи; существующий общий WIP сохранён.

- Добавлены изолированная baseline compatibility fixture с непустым `close_order_id` и проверкой обоих порядков result/stream, плюс scoped IdentityID contract: same-identity alias variation допустим, raw OrderID/ExecID collision и чужой account не совпадают. Baseline fixture не подключён как второй runtime API.
- Добавлен private Prometheus registry contract на существующих descriptors: метки ограничены account/robot/symbol/reason; request/position/order/exec/identity значения не экспортируются; fast-fill metric отсутствует. Производственные metrics не менялись.
- E65-3.1-CONTRACT-001 / VAL-3.1-contract: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^TestT65_Contract_' -count=1 -v` — PASS. Все contract fixtures выполнены.
- E65-3.1-REGRESSION-001 / VAL-3.1-regression: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly ./internal/trading_robot/position -run '^TestT65_' -count=1` — PASS; полный non-DB T-65 набор выполнен на текущей integration revision. State/concurrency/restart проверки не зависят от PlaceRetry count.
- E65-3.1-BOUNDARIES-001 / VAL-3.1-boundaries: статическая сверка дельты и contract assertions — PASS. Изменены только три назначенных тестовых artifacts; нет raw inbox, durable placement_unknown, нового escalation owner, transport retry или production metric declarations. Plan сохраняет consumed revisions T-63 3/3/10 и T-41 2/2/2; downstream gate T-41 остаётся актуальным.
- E65-3.1-FORMAT-001 / VAL-3.1-format: `gofmt -l` по трём artifacts пуст; `git diff --check` пуст — PASS.
- Task-3.1 COMPLETE; следующая задача phase-3 по plan r12 — task-3.2. Phase checkpoint и phase validations остаются на закрытие всей phase-3.


## Execution update: phase-3/task-3.2 COMPLETE (2026-10-08)

Documentation delta ограничена `docs/robot/position-book.md`; исходный baseline сохранён в `/private/tmp/t65-task3-2-baseline-20261008/position-book.md`.

- Исправлены state/sequence diagrams: close signal оставляет persisted `open`, успешный `ExecutionResult` фиксирует `closing` с typed evidence, а terminal stream/reconciliation может закрыть позицию до позднего result. Обновлены opening fill, partial/terminal close semantics и состояние volume mismatch.
- Добавлены state/evidence matrix, process-local position lock против DB row-lock границы, owned committed API против borrowed transaction ownership, полный inventory ambient guards, LoadHeld candidate re-read и heavy recovery revalidation. Trade retry описан bounded/cancellable с unlock во время backoff и owner reread после reacquire.
- Указаны residual owners/mitigations: t-53 trade-before-order/late attribution; t-69 неопределённый placement с fail-safe pending; t-51 escalation/completeness; t-73/t-51 net-position; t-41 transport/retry. Нет lossless claim; runtime-only rollout/rollback не меняет schema. Исправлены относительные ссылки t-63 на её backlog-путь.
- E65-3.2-DOCS-001 / VAL-3.2-docs: статическая сверка диаграмм, state/evidence matrix, owners, guards и текущих runtime paths — PASS. Устаревший pre-placement `MarkClosing` и обещание lossless intake отсутствуют.
- E65-3.2-SCHEMA-001 / VAL-3.2-schema: task-3.2 delta — только документация; migrations, DDL, persistence entities, backfill, config и DI изменения отсутствуют. Ранее существовавшие schema изменения t-63 не включены в t-65 delta.
- E65-3.2-FORMAT-001 / VAL-3.2-format: `git diff --check` пуст; 6 относительных ссылок разрешаются из основного checkout; 3 Mermaid fences сбалансированы — PASS. Go artifacts этой задачи отсутствуют.
- Task-3.2 COMPLETE; все задачи phase-3 завершены, запускаются назначенные CP-3 validations.


## Phase-3 validation update (2026-10-08)

- CP-3-compile / E65-CP3-COMPILE-001: `GOCACHE=/private/tmp/t65-go-cache env -u TEST_DATABASE_URL go test -mod=readonly -run '^$' ./internal/trading_robot/... ./internal/store/... ./internal/di/...` — PASS; все назначенные packages компилируются, DB/live не запускались.
- CP-3-inventory / E65-CP3-INVENTORY-001: сверка execution baseline, plan r12 artifacts, task evidence, docs/schema и сохранённого WIP — PASS. Все текущие t-65 delta paths принадлежат tasks phase-1—3; чужие изменения не сброшены. Consumed revisions T-63 3/3/10 и T-41 2/2/2 записаны; нет migration/DDL/config/DI/deferred-scope изменений.
- Phase-3 COMPLETE; все task и phase validations PASS, открытых findings нет.

## Итоговая проверка 06 (2026-10-08)

- E65-3.1-CONTRACT-002 / VAL-3.1-contract: фиксированные synthetic UUID contract suite — PASS.
- E65-3.1-REGRESSION-002 / VAL-3.1-regression: полный non-DB TestT65_ suite после последней правки — PASS.
- E65-FINAL-DELTA-001: snapshot текущих 28 dirty paths — /private/tmp/t65-final-delta-20261008/.
- E65-FINAL-COVERAGE-001 / VAL-FINAL-evidence: назначение task AC совпадает с финальным списком 58/58; task/phase PASS evidence актуальны по проверенным входам.
- Финальная проверка: ГОТОВО К ПРИЁМКЕ; findings нет. Полный отчёт — final-verification.md. Knowledge update завершён; общий статус t-65 COMPLETE.

- SB-UPDATE-001: `.claude/skills/domain/trading-position.md` дополнен актуальным правилом общей process-local position serialization, DB committed transitions и retry/recovery lock boundary; новых изменений в других skills нет.


## Перенос в основной checkout

Восемь task-коммитов перенесены в `master` после HEAD `ac4f1d8`; основная реализация находится в истории ветки. Финальная проверка 06: 7/7 задач, 3/3 фаз, 58/58 AC PASS. Отдельный infra skill update и checkpoint/status/changelog фиксируются отдельными коммитами.
