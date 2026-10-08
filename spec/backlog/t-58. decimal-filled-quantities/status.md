# Прогресс t-58

Текущий этап: 06 COMPLETE; phase-1/2/3 и 05 COMPLETE; COR-001/COR-002 CLOSED; FIND-06-001 CLOSED.
Flow: task-flow (см. `task.md`).

Авторский baseline T-58: `d115a09acb4592849045778e573039841ab118d0` в ветке
`codex/t58-decimal-filled-quantities`; задача завершена и перенесена в master коммитами, перечисленными ниже.
Интеграционный baseline: `c36f3fe` в основном checkout. Исходные проверки E58-001–014 относятся к коду
задачи до переноса; E58-015 фиксирует проверку интегрированного состояния.
Все незакоммиченные изменения, присутствовавшие в worktree T-50 при создании ветки, сохранены в рабочем
дереве и не были очищены. PRE-READ production handoff реализован task-3.1 по T-50 AC-ERR-001
только для GetOrders catch-up. T-69 не является prerequisite: typed Place failure идёт по существующему
production caller T-58.
Finding SCR-58-013 из SPEC-003 закрыт FIX-001/COR-001; последующий FIND-06-001 закрыт FIX-002/COR-002.
По ответу пользователя «продолжай» выбран рекомендованный fail-closed исход: typed live failure вызывает
существующий RobotProcess.StopCancel. Документы r4/plan r3 получили независимый PASS в SPEC-004;
task-3.1 разрешена утверждённым планом; FIX-001 VERIFIED и COR-001 CLOSED по evidence в 06.

### Task-3.1 — текущая сессия 2026-10-08

- Восстановлен активный correction scope FIX-001 без нового approval; пересечённый незакоммиченный WIP
  сохранён. Baseline кода, уже относящегося к T-58, был создан ранее в
  `/private/tmp/t58-phase3-baseline-20261008/`.
- Typed Place quantity failure теперь дополнительно несёт `RequestID`; Executor заполняет его из запроса,
  facade сохраняет correlation в fatal error и не отправляет Place failure в retry/rejection flow.
- Добавлена DI проверка handoff live failure до `RobotProcess.StopCancel`, retry guard для close Place,
  точный decimal в recovery confirmation и SQL round-trip Place → independent read → recovery projection.
- PRE-TEST-DB подготовлена отдельно: PostgreSQL 14.23 cluster `/private/tmp/t58-phase3-postgres`, БД
  `t58_runtime_test`; migration suite создавала и удаляла отдельную временную `t58_*_test` БД. После
  проверок созданный cluster остановлен и удалён.
- E58-013 / VAL-INGRESS: T-58 наборы в types, executor, order_stream, position и DI — PASS; Place failure
  сохраняет typed correlation, не вызывает retry и не персистит invalid fill; live failure не выдаёт обычное
  событие и доходит до StopCancel; malformed/negative/out-of-domain GetOrders полностью отвергают snapshot
  и остаются T-50 catch-up source failure без частичной записи.
- VAL-ROUNDTRIP — PASS через `TestT58RoundTripPlaceStoreIndependentReadAndRecoveryProjection` на отдельной БД.
  VAL-RACE — PASS для всех `TestT58` в store/executor/order_stream/position/DI; migration suite и concurrent
  max также прошли под race detector. VAL-STORE-COMPAT и VAL-REGRESSION — PASS.
- На E58-013 полный плановый `go vet` выявил duplicate JSON tag в `AvgBars`; finding закрыт в COR-002.
- `gofmt` и `git diff --check` — PASS. Task-3.1 и phase-3 COMPLETE; сквозные AC подтверждены проверками.
- 2026-10-08 / E58-014: после исправления `AvgBars` tag на `avg_bars` `go build ./...` и полный плановый
  `go vet ./internal/types ./internal/events ./internal/store ./internal/trading_robot/... ./internal/di/...` — PASS;
  `git diff --check` — PASS. FIND-06-001 закрыт FIX-002/COR-002, итог 06 PASS, T-58 COMPLETE.

## Baseline и сохранность изменений

- Исходный HEAD: `292e7de`.
- В worktree до этапа уже находились незакоммиченные материалы T-58 (`proposal.md`, `proposal_review.md`,
  `task.md`) и изменения `spec/upcoming_backlog.md`; другие пользовательские изменения не затрагивались.
- Перед точечной правкой backlog сохранена исходная рабочая версия:
  `/tmp/t58-upcoming-backlog-before-00.md`.
- Перед добавлением заметки о SCR-58-008 в backlog сохранено текущее состояние:
  `/tmp/t58-upcoming-backlog-before-trade-volume-note.md`.
- Перед уточнением различия order fill / position volume сохранены предыдущие версии документов:
  `/tmp/t58-proposal-before-order-vs-position-clarification.md`,
  `/tmp/t58-review-before-order-vs-position-clarification.md`,
  `/tmp/t58-requirements-before-order-vs-position-clarification.md`,
  `/tmp/t58-status-before-order-vs-position-clarification.md`.
- Перед продолжением 2026-10-06 после решения DEC-58-001 сохранён точный baseline затрагиваемых файлов:
  `/tmp/t58-resume-baseline/` (`proposal.md`, `proposal_review.md`, `requirements.md`, `status.md`,
  `upcoming_backlog.md`).
- В рамках этапа добавлены `requirements.md` и этот `status.md`, обновлена строка T-58 в backlog;
  после уточнения пользователя исправлены proposal/review, чтобы отделить fill заявки от объёма позиции.

## Решения и согласования

- Пользователь поручил следовать полному task-flow для T-58; это разрешение продолжить работу по текущему
  proposal.
- DEC-58-001 принят пользователем 2026-10-06: `nil`/empty — отсутствие нового наблюдения, прежний максимум
  сохраняется; явный `0` является отдельным observation и не снижает уже известный максимум.
- Gate re-arm при malformed live quantity относится к reconciliation owners t-50/t-73 и не блокирует
  requirements t-58.
- Пользователь уточнил, что `ExecutedQuantity` относится к заявке, а исполненный объём позиции считается
  по Trades. Proposal/requirements отражают это разделение. В коде обнаружено отдельное несоответствие:
  `closeSizeOfLocked` пока рассчитывает остаток через order fills; SCR-58-008 выделен в отдельную задачу
  T-76 и не включён в scope t-58.

## Результаты этапов 00–02

- Этап 00 завершил `requirements.md` r1 после решения DEC-58-001.
- Этап 01 создал `acceptance_criteria.md` r1 с покрытием REQ-001–006.
- Этап 02 создал `constraints.md` r1; отмечены optional observation, monotone identity evidence,
  exact SQL persistence без fixed-scale rounding и границы error handoff.
- В scope T-58 не входит расчёт объёма позиции; SCR-58-008 перенесён в отдельную постановку T-76.
- План реализации не создавался. Перед планированием требуется независимый этап 03 и approval по его verdict.

## Проверки

- Статическая сверка requirements/AC/constraints с proposal, order ingress, identity/store persistence/read paths
  и владельцами downstream side effects: выполнена автором; независимой проверкой не является.
- `git diff --check`: PASS; проверка trailing whitespace по затронутым документам: замечаний нет;
  ссылки на созданные AC/constraints и перенесённый T-76 существуют.
- Тесты, сборка, БД и broker RPC: не запускались/не использовались; этапы документарные.

## Независимое повторное ревью 2026-10-07

- По запросу пользователя проверены все документы T-58 против текущего кода; результат:
  [SPEC-001](verification.md), ТРЕБУЕТ ДОРАБОТКИ. Reviewer session3 не является автором REQ/AC/CON r1.
- Baseline ревью: HEAD `08e679c397ca379c2b3c4dee48f415ae1809d177`, Go-код без WIP. Исходные документы
  и backlog сохранены в `/private/tmp/t58-session3-review-20261007/`. Чужой WIP T-75 не изменён.
- E58-001 / validation 03: статическая трассировка Place/live/GetOrders, identity/payload/read/recovery,
  callers/error handoff, SQL-схемы и test oracle → четыре OPEN findings SCR-58-009–012 в SPEC-001.
  SCR-58-005/007 покрыты текущей нормативной целью, но код ещё не исправлен; SCR-58-008 остаётся вне scope.
- E58-002 / documentation links: обнаружены три отсутствующие цели T-69/T-76 и устаревшая запись/граф
  T-58 в текущем `spec/upcoming_backlog.md`. Прежняя запись об актуализации backlog выше — история
  другого рабочего состояния; в этом checkout результат не сохранён, см. SCR-58-012.
- REQ/AC/CON не редактировались; тесты, сборка, БД, broker, миграции и коммиты не выполнялись.
  Проверка diff/пробелов после записи отчёта выполнена отдельно; это не PASS поведенческих AC.

## Доработки по SPEC-001 — 2026-10-07

- Пользователь поручил исправить четыре пробела в документации и обновить спеку в основном checkout.
- Baseline до доработок: `/private/tmp/t58-doc-fixes-20261007/` (T-58 и локальный backlog).
- REQ/AC/CON повышены до r2; точная дельта по SCR-58-009–012 записана в авторском ответе
  [verification.md](verification.md). SPEC-001 сохранён как историческое независимое ревью r1.
- Из основного checkout восстановлены Markdown-документы T-69 и T-76, отсутствовавшие в этом worktree;
  нормативные тексты этих задач не изменены. Их готовность/приоритет не повышаются переносом.
- Локальный backlog адресно согласован с разделением T-58/T-69/T-76. Прочие задачи и WIP T-75 сохранены.
- Авторская проверка: согласованы REQ←AC←CON, новые граничные/отказные oracle и производственная
  проводка ошибки; независимым verdict или подтверждением runtime AC она не является.
- Тесты, БД, миграции, код, commit и push не выполнялись. Перенос в основной checkout выполняется
  после сравнения его версий с baseline; журнал переноса и фактические проверки записываются ниже.

## Этап 05 — выполнение плана r2

### Перенос фазы 1 в worktree T-58 — 2026-10-08

- По прямому поручению пользователя создана ветка `codex/t58-decimal-filled-quantities` от HEAD
  `d115a09acb4592849045778e573039841ab118d0` в текущем worktree. Запись refs потребовала системного
  разрешения, которое было предоставлено; коммитов и сброса WIP не выполнялось.
- Фаза 1 перенесена копированием из основного checkout: task/proposal/review, REQ/AC/CON/verification,
  status/plan/checkpoint/migration, numeric parser и tests, forward migration и migration test.
  Исходный локальный proposal сохранён в `/private/tmp/t58-worktree-transfer-20261008/current-before/`;
  копии основных документов и фазовых кодовых файлов до дальнейших правок сохранены там же и в
  `phase2-baseline/`. Основной checkout не изменялся.
- Фактический результат переноса сверяется с источником перед продолжением; phase-1 validations были
  выполнены в исходном checkout. Их evidence не запускается повторно только из-за переноса; после
  синхронизации проверяется, что в новой ветке исходный код/документы идентичны перенесённым.
- Baseline до phase-2 изменений: HEAD выше; пересекающихся пользовательских правок в целевых store/position/
  executor Go-файлах не найдено. Снимок целевых пакетов: `/private/tmp/t58-worktree-transfer-20261008/phase2-baseline/`.

### Phase-2 / task-2.1 — COMPLETE

- `KnownOrder` и `FinamOrder` теперь сохраняют observation presence отдельно от numeric default; direct readers,
  `ListKnownOrders` и local recovery projection не выдают отсутствующий fill как broker observation.
- `RecordEvidence`, `CreateOrderRef` (новая/существующая payload materialization) и
  `UpdateOrderFilledQuantity` сохраняют max evidence/payload атомарно на существующих identity locks/tx;
  прямые writers валидируют NUMERIC domain до записи. Сохранены account, legacy/source и caller-owned tx guards.
- Устаревшее ожидание immutable fill payload обновлено только для разрешённого monotone max. Другие source,
  identity, account и Trade assertions оставлены. Тестовый helper `t63MigrationFixtureDB` дополнен поддержкой
  безопасного keyword DSN: временный кластер доступен через Unix socket; helper по-прежнему получает DSN только
  через `internal/testdb.URL(t)`.
- VAL-STORE: `go test -count=1 ./internal/store -run '^TestT58Store'` на `t58_runtime_test` (PostgreSQL 14.23)
  — PASS: absent/zero, early evidence, materialization/replay, max, прямые readers, invalid writer, caller rollback,
  forced SQL failure atomicity и конкурентные writers.
- VAL-STORE-COMPAT — PASS с плановым именованным набором T-63 tests. При первой попытке выявились ожидаемо
  устаревший fill-conflict oracle и DSN parsing helper; helper скорректирован, mutable fill выделен из immutable
  legacy content, source/history и Trade ledger проверяются отдельно. Повторный полный набор прошёл.
- Position consumers: `go test -count=1 ./internal/trading_robot/position` — PASS; включая recovery presence,
  explicit-zero coverage и legacy unit/component cases. `go test -run '^$' ./internal/store ./internal/trading_robot/position`
  ранее подтвердил compilation; последующие фактические наборы также компилировались.
- Тестовая БД — только `t58_runtime_test`/создаваемые тестом `t58_*_test`; к `shares_analyzer` не подключались.
  Phase-1 migration/type evidence перенесено без изменений (сверено побайтово с исходным checkout).
- Следующий этап: phase-3/task-3.1. Перед ним требуется независимый SPEC-003; T-69 не является prerequisite.

- Пользователь одобрил полный plan.yaml r1 2026-10-08; разрешение охватывает задачи и фазы плана.
- Phase-1 COMPLETE: task-1.1 и task-1.2 завершены; VAL-NUMERIC и VAL-MIGRATION прошли.
- В `internal/types/order_quantity.go` добавлены optional presence, typed `QuantityFailure` с account/source/
  response-presence и ограниченный валидатор PostgreSQL NUMERIC domain. Raw broker payload не сохраняется.
- E58-010 / VAL-NUMERIC: `go test -count=1 ./internal/types -run '^TestT58Quantity'` — PASS после исправления
  ошибки тестовой assertion; граничные целая/дробная точность, exponent, negative, malformed, nil/empty и zero.
- В task-1.2 добавлены forward migration обоих fill-столбцов до unconstrained NUMERIC, migration oracle и
  `migration.md` с schema-before-runtime/rollback ограничениями. E58-011 / VAL-MIGRATION:
  `go test -v -count=1 ./internal/store -run '^TestT58Migration'` — PASS на PostgreSQL 14.23.
  Проверены старые числовые факты, NULL, identity keys, Trade ledger, дробный и крайний numeric domain,
  unconstrained column metadata и отказ DOWN без изменения версии/данных.
- PRE-TEST-DB готова: выделенный cluster `/private/tmp/t58-05-preflight/pgdata`, server_version 14.23;
  `t58_runtime_test` создан и проверен. Migration test создаёт отдельную `t58_*_test` БД, закрывает её
  connections, выполняет DROP через `t.Cleanup`; cluster оставлен для последующих фаз.
- В `internal/types` до изменений T-58 code diff не было; новый код ограничен двумя T-58 файлами.
  Независимый WIP `internal/di/factory.go` и store metric changes сохранены.
- Пользователь уточнил порядок: T-69 начнётся после T-58, и поручил убрать блокировку. Correction cycle 07
  одобрен 2026-10-08. REQ/AC/CON повышены до r3: текущий production caller T-58 принимает typed Place
  failure с request/account/response correlation; T-69 позднее может подключить durable resolver к seam.
  PRE-PLACE-RECEIVER удалён из plan r2. SPEC-003 подготовлен как независимый review handoff; до его PASS
  task-3.1 остаётся PENDING, phase-1/2 продолжаются независимо.
- E58-012 / correction documents: YAML plan r2 разобран (3 phases, 4 tasks, 10 validations); T-69 не является
  prerequisite, AC/CON ссылаются на REQ r3, план 3.1 ведёт typed result до `RobotPositionFacade`.
  SPEC-003 — handoff, не независимый PASS. `git diff --check` после точечных правок документов проверяется
  перед checkpoint фазы.

## Следующий шаг

Задача завершена в worktree `codex/t58-decimal-filled-quantities`; дальнейший шаг — отдельная интеграция
изменений в основной checkout по поручению пользователя. DEC-58-001 и перенос close sizing в T-76 не переоткрываются.

## Исходный handoff этапа 03 (история)

Проверить пакет `requirements.md` r1, `acceptance_criteria.md` r1, `constraints.md` r1 против актуальных
ingress/read paths и прежних SCR-58-005/007; отдельно оценить optional observation, exact SQL precision,
Place error handoff и границы владельцев T-50/T-63/T-65/T-69/T-73/T-76. Автор этого пакета не выставляет
verification verdict. После независимого PASS показать результат пользователю до этапа 04.

## Перенос в основной checkout — 2026-10-07

- Восемь документов T-58 синхронизированы с основным checkout
  `/Users/vdiditskiy/go/src/github.com/victor-diditskiy/finam-downloader` после сравнения с baseline.
- Его более новый backlog сохранён; адресно обновлены только строка T-58 и две контрактные связи
  validation handoff с пояснением. Локальная старая версия backlog поверх него не копировалась.
- Исходные версии и manifest переноса: `/private/tmp/t58-main-checkout-sync-20261007/main-before/`
  и `/private/tmp/t58-main-checkout-sync-20261007/manifest.json`. Перед записью повторно проверены hashes;
  после записи все девять файлов побайтово совпали с подготовленным пакетом.
- Ссылки T-58, revisions/REQ-AC-CON, whitespace и индексы рёбер графа проверены; runtime tests не запускались.
- Авторские доработки не заменяют независимый SPEC-002; реализация и планирование не начаты.

## Независимый SPEC-002 — 2026-10-07

- Новая reviewer-сессия проверила delta r2; [SPEC-002](verification.md#SPEC-002):
  ГОТОВО К ПЛАНИРОВАНИЮ. SCR-58-009–012 закрыты как пробелы постановки, не как дефекты реализации.
- Baseline всех документов T-58 и backlog до записи результата: `/private/tmp/t58-spec002-20261007/`.
  HEAD прежний: `08e679c397ca379c2b3c4dee48f415ae1809d177`; Go WIP и staged изменений нет.
- E58-003 / validation 03: независимая статическая сверка REQ/AC/CON r2 с реальными ingress,
  consumer retry boundary, всеми fill writers/readers/recovery и SQL/test oracle — PASS для спецификации.
- E58-004 / documentation links: проверены 15 локальных ссылок T-58 — отсутствующих целей нет.
- Нормативные REQ/AC/CON, код, смежные задачи и их WIP не изменены. Обновлены только review/status
  и текущая отметка T-58 в backlog. Тесты, сборка, БД, broker, миграции, commit и push не выполнялись.
- Первое согласование перехода к 04 ещё не получено; одобрение полного плана также отсутствует.
  Runtime AC остаются PENDING, включая обязательную совместную проводку receiver contracts.
- E58-005 / оформление: `git diff --check` — PASS; дельта относительно сохранённого baseline проверена.

## Планирование 04 и требования принимающих владельцев — 2026-10-07

- Пользователь ответил «продолжай» после SPEC-002: переход к 04 согласован.
- Подготовлен [plan.yaml](plan.yaml) r1: три фазы, четыре связные task; validators, миграция/test-среда,
  все store writers/readers, затем ingress/recovery/production handoff. У каждой validation один владелец;
  все семь AC имеют доказывающие проверки. Вклад task не означает PASS AC.
- Baseline до изменений: `/private/tmp/t58-plan-20261007/`; дополнительно сохранены исходные документы
  T-69/T-50 перед их правкой по прямому поручению пользователя «добавь в T-69/T-50 соответствующие требования».
- В T-69 добавлены REQ-ERR-007 / AC-ERR-005 / CON-ERR-005, уточнены REQ-ERR-005/AC-ERR-004
  под DEC-58-001. REQ/AC/CON повышены до r2 только по этой дельте; proposal ссылается на контракт.
  Исторический BLOCKED review сохранён с пометкой о непроверенной авторской дельте; прежние findings
  и остальной унаследованный scope не объявлены закрытыми. Нужен независимый 03 этой дельты перед её реализацией.
- T-50 пока имеет только proposal: в него добавлены REQ-50-VALIDATION-001–003 и
  AC-50-VALIDATION-001–003, anchor принимающего контракта. Адресно исправлены связанные старые ссылки
  на объединённую T-58: placement outcome принадлежит T-69, decimal fill — T-58.
- PostgreSQL numeric domain для плана сверён с официальной документацией PostgreSQL 14;
  `pg_config --version` и `psql --version`: локальные binaries 14.23 (Homebrew), не версия работающего сервера.
  shopspring/decimal v1.4.0 подтверждена go.mod и исходным NewFromString в module cache.
  Пределы и fixtures закреплены в плане; server_version и round-trip доказываются в test-среде фазы 1.
- PRE-TEST-DB: NOT_READY — временный cluster/БД не создавались. План включает их локальную подготовку,
  migration tests и cleanup только собственных *_test ресурсов после одобрения; рабочая БД исключена.
- PRE-PLACE-RECEIVER и PRE-READ-RECEIVER: REQUIREMENTS_ADDED / IMPLEMENTATION_PENDING.
  Requirements записаны у владельцев, но реальные receiver/DI и независимая проверка новой дельты
  не поставлены. Это блокирует подключение task-3.1 и финальную приёмку, а не независимые фазы 1–2.
- REQ/AC/CON T-58 не менялись, SPEC-002 остаётся основанием плана. Код, БД, миграции, тесты runtime,
  commit и push не выполнялись. Утверждение полного плана ещё не получено; все runtime AC — PENDING.
- E58-006 / plan validation: YAML разобран; 4 tasks, 10 validations, у каждой один владелец;
  dependencies/prerequisites разрешаются, граф ацикличен, все 7 AC покрыты — PASS.
- E58-007 / документация владельцев: 11 новых/изменённых ссылок и явные anchors проверены,
  новые REQ/AC/CON IDs уникальны; REQ/AC/CON и SPEC-002 T-58 побайтово совпадают с baseline — PASS.
- `git diff --check` после правок плана/владельцев — PASS. Это проверки документов, не runtime AC.

## Возврат к T-58 и проверка поставки T-50 — 2026-10-07

- По поручению пользователя подтянуты коммиты основного checkout: fast-forward
  `08e679c` → `a693d04`. Снимок всего прежнего незакоммиченного WIP, входящие и объединённые
  версии пересекающихся T-69 документов: `/private/tmp/t58-main-update-_yc0y8ph/`.
  Объединены обе дельты T-69 r2 (Place validation T-58 и bulk/targeted isolation T-50), без потери
  требований. Остальной WIP сохранён побайтово до записи этого результата; Go-код соответствует HEAD.
- Проверяемая гарантия: ошибки live/GetOrders не дают частичного успешного snapshot и ложного
  восстановления readiness. Для quantity failure **НЕ РЕАЛИЗОВАНА**: `brokerOrderReader.GetOrders`
  (`internal/di/robot_process.go`) подавляет ошибку decimal parse и возвращает обычную строку с 0;
  negative quantity также не отклоняется адаптером. `validateAndConvertOrderState` и настоящий
  `RealOrderStreaming.eventCallback` отправляют такие данные как обычное live-событие.
  Typed failure и принимающая production-проводка по T-58 AC-ERR-001 пока отсутствуют.
- В T-50 реализованы раздельные read/apply outcomes, общий bounded catch-up и отказ readiness helper
  при неуспешном результате или отсутствии актуального live Account ack. GetOrders preflight
  проверяет всю выборку на отсутствие OrderID до применения, но не проверяет quantity. Эти гарантии
  не закрывают потерю ошибки в исходном адаптере: malformed quantity не превращается в failed outcome.
  `AccountRecoveryReady` — отдельный helper; production consumers вне тестов при поиске не найдены.
  Проверка не объявляет исправленной связь с `/readyz`/торговым gate.
- E58-008: `GOCACHE=/private/tmp/t58-review-gocache GOPROXY=off GOSUMDB=off GOFLAGS=-mod=readonly
  go test ./internal/trading_robot/account_reconciler ./internal/trading_robot/position
  -run '^(TestCatchUp.*|TestReconcileFromOrders.*MissingOrderIDPreflightDoesNotPartiallyApply)$'
  -count=1` — **PASS**. Это действующие guards T-50, не приёмка quantity failure.
- E58-009: временные Go overlay tests в `/private/tmp/t58-main-update-_yc0y8ph/audit/` вызывают
  реальные live callback и GetOrders adapter с fake broker input; файлы репозитория не подменены на диске.
  Команда с теми же env: `go test -overlay=/private/tmp/t58-main-update-_yc0y8ph/audit/overlay.json
  ./internal/trading_robot/order_stream ./internal/di -run '^TestT58Audit' -count=1` — **FAIL**:
  оба ingress для `bad` и `-1` нарушают oracle AC-ERR-001 (четыре подслучая).
  GetOrders получил `[valid-before, invalid, valid-after]` и вернул все три строки с `error=nil`;
  live callback доставил обычное событие. Полная process/DB readiness-проверка не запускалась;
  последствия для readiness установлены статической трассировкой, а не end-to-end тестом.
- Требования receiver присутствуют в локальном `spec/backlog/t-50. net-position-reconciliation/proposal.md`
  (`REQ/AC-50-VALIDATION-001–003`), но не в активном закоммиченном пакете
  `spec/t-50. net-position-reconciliation/`. В импортированном status T-50 сохранены
  `COR-003 / IN_PROGRESS` и финальная проверка PENDING; это расхождение с сообщением о завершении,
  не основание закрывать `PRE-READ-RECEIVER`. Приёмка T-58 AC-ERR-001 остаётся открытой.
- REQ/AC/CON и план T-58 не изменены; approval реализации не выводится из запроса на проверку.
  БД, live broker, миграции, commit/push не использовались. `git diff --check` — PASS.

## Возврат к T-58 — актуализация T-50/T-69 receiver prerequisites — 2026-10-07

- В основном checkout T-50 отмечена COMPLETE; финальный отчёт — PASS, commits `7653852` и `cc84534`. Более ранняя запись о `COR-003 / IN_PROGRESS` была актуальна до этого завершения.
- Активный T-50 AC-ERR-001 задаёт per-source error и отказ общего catch-up/readiness. Plan r1 ссылается на этот контракт; typed quantity failure и production handoff реализуются в T-58 task-3.1 без изменения retry/re-arm/net policy.
- T-69 AC-ERR-004 требует fail-closed для invalid decimal, но активный T-69 комплект не содержит receiver anchor/production entrypoint, на которые ранее ссылался plan. PRE-PLACE-RECEIVER остаётся внешним prerequisite task-3.1; независимая проверка этой дельты T-69 не заявлена.
- PRE-TEST-DB — NOT_READY; task-1.2 подготовит отдельные disposable БД после одобрения плана. Runtime AC, включая AC-ERR-001/VAL-INGRESS, остаются PENDING до исполнения.
- Предыдущая версия status сохранена в `/private/tmp/t58-resume-main-baseline/status-before-place-link-correction.md`.

## Перенос завершённой T-58 в основной checkout — 2026-10-08

- Коммиты T-58 перенесены в master отдельными задачами: `55faf67` (task-1.1), `4d211b4` (task-1.2),
  `d7217a4` (task-2.1), `c36f3fe` (task-3.1); документы и итоговый changelog синхронизированы.
- При разрешении конфликтов с T-74 сохранена его граница: live order-state атрибутируется по OrderID;
  source-scoped ExecID остаётся диагностическим контекстом. Exact optional fill и recovery-presence
  проведены по коду T-58. Предыдущий вариант незакоммиченного `internal/types/order_quantity.go`
  сохранён в `/private/tmp/t58-master-wip-20261008/`; версия из проверенного T-58 commit set является
  интегрированной.
- E58-015: `git diff --check` после переноса — PASS. `go build ./...` подтвердил отсутствие ошибок в
  затронутых T-58 пакетах, но весь checkout не собрался из-за существующего незакоммиченного WIP:
  дублируются `ConvertData` и `SecurityTypeScreen`, есть ошибки типов в `internal/trengin` и
  `cmd/app/feature_importance`, а `cmd/app/trading_system/fund_index` ссылается на отсутствующий API.
  Эти сторонние файлы не изменялись. Тесты после переноса не запускались.
- Предыдущие версии синхронизированных T-58 документов сохранены в
  `/private/tmp/t58-master-docs-before-20261008/`.
