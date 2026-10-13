# Обновление specification → implementation flow

Дата: 2026-10-01
Сервис: `finam-downloader`
Область: установочные документы этапов 00–07, orchestrator и supporting workflow docs

## Назначение документа

Документ фиксирует выполненную переработку flow от proposal до исполнения плана и перечисляет изменения
по каждому затронутому файлу.

Рабочие prompt-файлы проекта исторически находятся в каталоге `.claude/promts/` — с опечаткой в имени.
Этот отчёт по запросу сохранён отдельно в `.claude/prompts/flow-update.md`. Перенос или переименование всего
каталога prompts/promts в рамках текущей работы не выполнялись.

## Новый контракт этапов

| Этап | Входной статус | Выходной статус | Основной артефакт |
|---|---|---|---|
| 00 Requirements | proposal существует | `ГОТОВО К ФОРМИРОВАНИЮ AC` | `requirements.md` |
| 01 Acceptance criteria | requirements ready | `ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ` | `acceptance_criteria.md` |
| 02 Architecture | requirements + AC ready | `ГОТОВО К ВЕРИФИКАЦИИ` | `constraints.md` |
| 03 Verification | constraints ready | `ГОТОВО К ПЛАНИРОВАНИЮ` | `verification.md` |
| 04 Planning | verification ready | `ГОТОВО К РЕАЛИЗАЦИИ` | `plan.yaml` |
| 05 Execution | plan ready | `IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION` | код, `status.md`, checkpoints |
| 06 Final verification | implementation complete | `ГОТОВО К ПРИЁМКЕ` / rework / blocked | `final-verification.md` |
| 07 Fixes and updates | approved finding/change | correction implemented, awaiting new FVER | `fixes-and-updates.md` + revisioned follow-up |

Этапы 00–02 выполняются как единая автоматическая authoring chain: READY-результат 00 запускает 01, а
READY-результат 01 запускает 02 без промежуточных approvals. READY-результат 02 завершает цепочку и требует
новой независимой сессии 03; это session boundary, а не approval результата 02. Внутри цепочки остановка
происходит только при problem status, непройденном quality gate, decision/blocker или конфликте revisions/diff.

Общая трассировка:

`source/EVD/DEC/ASM → REQ → AC → ADR/CON → VER → task/artifact/validation → execution evidence → FVER → FIX → new FVER`.

## `.claude/promts/00-proposal-to-requirements.md`

### Изменено

- Роль расширена до Systems Analyst / Specification Engineer.
- Явно разделена ответственность requirements, AC, constraints, verification и planner.
- Добавлен режим повторной ревизии существующего `requirements.md`.
- Введена проверка project context, memory, релевантных skills и dirty worktree.
- Источники расширены: proposal review, логи, код, тесты, docs, CHANGELOG и связанные задачи.
- Baseline отделён от target, включая уже совершившиеся external effects и crash boundaries.
- Добавлена инвентаризация consumers: live, recovery, store, DI, observability и документация.
- Введены стабильные ID:
  - `EVD-*` — подтверждённые baseline-факты;
  - `DEC-*` — принятые решения;
  - `ASM-*` — неподтверждённые допущения;
  - типизированные `REQ-*`.
- Добавлены revisions, downstream invalidation и tombstone-семантика `SUPERSEDED`/`REMOVED`.
- Требования сделаны атомарными и нормативными через `ОБЯЗАН`/`НЕ ДОЛЖЕН`/`ДОПУСКАЕТСЯ`.
- Запрещено преждевременно фиксировать mutex/SQL/files/tests/tasks.
- Добавлены обязательные профили:
  - state/lifecycle;
  - boundaries;
  - concurrency/ordering;
  - persistence/replay/crash;
  - errors/retry/cancellation;
  - config/time;
  - observability lifecycle;
  - consumers/operations;
  - security/trust/account isolation;
  - performance/backpressure/resources.
- В output template добавлены evidence table, decisions/assumptions, source traceability, completeness profile,
  security и отдельный раздел `REQ-NFR-*`.
- Добавлен финальный quality gate; READY-результат автоматически передаётся этапу 01, а problem status
  останавливает цепочку.

### Устранённые риски

- Потеря существенного пункта proposal при переходе в requirements.
- Смешивание подтверждённого факта и допущения.
- Перенумерация требований после появления downstream-ссылок.
- Скрытая передача архитектурного решения в requirements.
- Отсутствие требований к resource bounds, account isolation и recovery.

## `.claude/promts/01-requirements-to-acceptance-criteria.md`

### Изменено

- Этап определён как QA Architecture / Specification Test Design.
- Добавлен строгий входной gate по статусу и revision requirements.
- AC запрещено компенсировать дефект или неоднозначность requirements.
- Введён обязательный реестр REQ и двунаправленная трассировка `REQ ↔ AC`.
- Добавлены стабильные типизированные IDs:
  - happy/state/data/edge/concurrency/recovery/error;
  - config/time/observability;
  - security/NFR/compatibility/docs.
- Добавлены revisions, tombstones и downstream invalidation constraints/verification/plan.
- Один AC ограничен одним trigger и одним согласованным outcome.
- Для каждого AC обязательны preconditions, observable result, positive/negative oracle, уровень проверки и
  deterministic evidence.
- Разделены уровни `unit`, `store-integration`, `contract`, `component`, `e2e-offline`, `static`, `manual`.
- Запрещено назначать integration/e2e без необходимости.
- `manual` ограничен: для safety/security требуется принятый residual risk, владелец и точная процедура.
- Добавлены профили state, boundaries, concurrency, replay/crash, retry/cancellation, config/time,
  observability, lifecycle, math/fixtures, security и performance/resources.
- Добавлена coverage matrix и risk-based минимизация сценариев вместо декартова произведения.
- Зафиксированы правила безопасной тестовой среды: только `*_test`, без live broker и real credentials.
- Добавлен quality gate; READY-результат автоматически передаётся этапу 02, а дефект requirements/blocker
  останавливает цепочку с route в 00.

### Устранённые риски

- Orphan AC и скрытые продуктовые требования внутри тестового сценария.
- AC, проверяющий только возврат `error`, а не system effect.
- Недетерминированные concurrency/time тесты на `sleep`/stress.
- Отсутствие negative oracle, cleanup и replay/crash сценариев.
- Преждевременная привязка AC к production-механизму.

## `.claude/promts/02-architect-constraints.md`

### Изменено

- Этап определён как Software Architecture / Change-Surface Design.
- Введён входной gate по статусам и ревизиям requirements/AC.
- Добавлена проверка фактической архитектуры и dirty checkout.
- Обязательны карта ownership, change-surface inventory и end-to-end flow analysis.
- Для каждого AC проверяется реальный production/test seam.
- Технические решения отделены от продуктовых и оформляются стабильными `ADR-*`.
- Введены типизированные `CON-*`: architecture/ownership/data/concurrency/lifecycle/error/config/time/
  observability/security/performance/compatibility/test/docs/scope.
- Добавлены revisions, tombstones и downstream invalidation verification/plan.
- Constraints описывают task-specific delta к skills; общие правила не копируются.
- Добавлены профили:
  - components/ownership/dependencies;
  - data/transactions/migrations;
  - concurrency/external I/O;
  - lifecycle/DI/background work;
  - error propagation/recovery;
  - config/time;
  - observability end-to-end;
  - test architecture;
  - compatibility/rollout;
  - security/trust/account isolation;
  - performance/backpressure/resources.
- Rollback дополнен допустимым forward-fix contract.
- Change surface содержит точные paths, action, responsibility и REQ/AC/CON links.
- Generated/mocks и migration rollout выделены отдельно.
- Явно сохранён запрет `make generate`; `make mock` допускается только через актуальный разрешённый workflow.
- Добавлены архитектурная completeness matrix, quality gate и общая сводка 00–02 перед обязательной новой
  независимой сессией verification; approval результата 02 не требуется.

### Устранённые риски

- Два владельца canonical/terminal state.
- Network/broker I/O под lock и process-local lock при cross-process writers.
- Критический `log-and-drop` и неограниченный retry.
- Registered-but-unused metrics/interfaces.
- Неполный interface ripple: implementers, mocks, DI и call sites.
- Передача архитектурной развилки planner-у.

## `.claude/promts/03-verification.md`

### Изменено

- Введён обязательный gate новой независимой сессии.
- Verification проверяет готовность спецификации, а не наличие ещё не реализованного поведения.
- Добавлена строгая revision lineage requirements → AC → constraints → verification.
- Proposal снова читается для проверки полноты переноса, но не переопределяет requirements.
- Reviewer обязан проверять baseline и реализуемость против исходного кода, tests, schema, config и docs.
- Введены виды evidence: `CONFIRMED`, `INFERRED`, `ASSUMPTION`, `TARGET`.
- Требуется flow inventory, а не узкий поиск совпадений имён.
- Добавлена полная трассировка `source → REQ → AC → CON/change surface`.
- AC проверяется на oracle, уровень и реализуемый test seam; готовый тест до реализации не требуется.
- Добавлены стабильные `VER-*`, finding status/type/severity/confidence и история повторных проходов.
- Finding обязан иметь evidence, counterexample, consequence, correction, return stage и closure check.
- Reviewer не исправляет upstream-документы в той же независимой сессии.
- Архитектурный пробел нельзя отправлять planner-у как minor.
- Статусы уточнены:
  - `ГОТОВО К ПЛАНИРОВАНИЮ`;
  - `ТРЕБУЕТ ДОРАБОТКИ`;
  - `ЗАБЛОКИРОВАНО`.
- Проверки разделены на `INSPECTED` и `EXECUTED`.
- Добавлены safety-ограничения: без production DB, live trading, credentials и `make generate`.
- Добавлен self-contained output template и quality gate.

### Устранённые риски

- Reviewer сам вносит upstream-правки и затем сам их принимает.
- Finding считается resolved по обещанию, а не по новой ревизии.
- Planner получает недоопределённый owner/mechanism/test seam.
- Отсутствие target-кода ошибочно объявляется дефектом baseline.
- Тестовая стратегия преждевременно подменяется требованием готового теста.

## `.claude/promts/04-task-list.md`

### Изменено

- Входной gate переключён на verification `ГОТОВО К ПЛАНИРОВАНИЮ`.
- План фиксирует собственную revision и входные revisions requirements/AC/constraints/verification.
- Выходной статус плана — `ГОТОВО К РЕАЛИЗАЦИИ`.
- Planner не меняет спецификацию и не проектирует отсутствующую архитектуру.
- Перед декомпозицией строятся AC, CON, artifact и dependency registries.
- Каждая task обязана оставлять green-состояние; намеренно падающий промежуточный результат запрещён.
- Production change и обязательные unit/contract tests по умолчанию объединяются.
- `artifact` заменён на структурированный список точных paths с `action` и `responsibility`.
- Запрещены широкие globs, списки путей в одной строке, validation-only tasks и task с artifact `—`.
- Interface/implementers/mocks/consumers должны меняться атомарно либо через определённый compatible transition.
- Добавлены строгие rules для dependencies, context budget и минимального skills set.
- Первоначальный план ограничен пятью фазами и семью задачами на фазу.
- Каждый checkpoint содержит AC/CON, aggregate validation и обязательный stop gate.
- Task содержит `requirement_coverage`, `ac_coverage`, `constraint_coverage`, risks, validation и `done_when`.
- Validation стала структурированной: ID, type, command/procedure, preconditions, proves и expected oracle.
- Добавлены обратные matrices requirements, AC, constraints и artifacts.
- Constraint coverage использует `PLANNED`/`NO-IMPLEMENTATION`, а не преждевременный `IMPLEMENTED`.
- После начала исполнения completed/in-progress tasks нельзя переписывать через этап 04; используется fixes flow.
- Добавлены revisions/tombstones плана и полный quality gate.
- YAML template проверен parser-ом.

### Устранённые риски

- `ac_coverage: []` без нормативного основания.
- Один файл фрагментарно меняется несколькими задачами без green intermediate state.
- Tests переносятся в конец фазы, пока production-задачи остаются недоказанными.
- Build ошибочно считается доказательством business behavior.
- Validation с небезопасным DSN/live execution.
- Переписывание истории плана после начала реализации.

## `.claude/promts/05-task-execution.md`

### Изменено

- Добавлен revision/status gate перед любой production-правкой.
- `status.md` стал нормативным журналом исполнения с task/phase/overall statuses и history.
- Определено восстановление после новой сессии и прерванной `IN_PROGRESS` задачи.
- Текущая task выбирается строго по plan order и `depends_on`.
- Перед high-context task требуется предупреждение и при насыщенном контексте новая сессия.
- Загружаются только `skills_to_load` текущей task.
- Исполнение ограничено структурированным task artifact list.
- Старое правило «исправить все связанные файлы» заменено blocker-ом при пропущенном change surface.
- Добавлен безопасный порядок работы с dirty worktree и запрет destructive reset/checkout.
- Определены action gates `modify|create|delete|generate`.
- Formatting и generation ограничены task artifacts; `make generate` запрещён.
- Validation выполняется entry-by-entry и получает честный статус `PASS|FAIL|SKIP|NOT_RUN`.
- `SKIP`/`NOT_RUN` не позволяют отметить task `COMPLETE`.
- После FAIL допускаются максимум две корректирующие попытки в прежнем artifact/scope.
- Pre-existing failure требует доказательства и не исправляется попутно.
- Task acceptance проверяет artifacts, REQ/AC/CON, validation, done_when и diff hygiene.
- Отдельный пользовательский stop после каждой task убран; обязательная остановка выполняется после фазы.
- Checkpoint получил структурированный YAML: tasks, artifacts, AC/CON, validation, criteria, deviations, blockers.
- Формализованы ответы `АПРУВ`, `АПРУВ С ПРИМЕЧАНИЯМИ`, `ДОРАБОТКА`, `ЗАБЛОКИРОВАНО`.
- Следующая фаза начинается только после approval и отдельного `ПРОДОЛЖАЙ` либо явного объединённого ответа.
- Добавлена маршрутизация blockers в этапы 00/01/02/04/07.
- Коммит/push не выполняется автоматически; при явной авторизации обязательны git-commit/changelog skills.
- После всех approved phases общий статус — `IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION`.
- Этап 06 не запускается в implementation-сессии.

### Устранённые риски

- Самопроизвольное расширение task scope.
- `COMPLETE` без выполненной обязательной validation.
- Integration test SKIP выдаётся за PASS.
- Переход к следующей фазе без checkpoint approval.
- Потеря user dirty changes.
- Автоматический commit/push или захват unrelated файлов.

## `.claude/promts/06-final-verification.md`

### Изменено

- Этап определён как независимый audit/gate, а не продолжение implementation.
- Введён обязательный запуск в новой сессии; автор реализации не принимает свою работу в том же контексте.
- Входной gate требует:
  - `IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION`;
  - актуальные revisions requirements/AC/constraints/verification/plan;
  - все tasks `COMPLETE`;
  - все phases завершены, checkpoints существуют и имеют `APPROVED`.
- Устранена обязательная зависимость первичной проверки от `fixes-and-updates.md`; этот файл читается только
  после фактически выполненного этапа 07.
- Добавлена инвентаризация change set:
  - union planned artifacts и действий;
  - working tree, staged и committed changes;
  - доказанная baseline/range;
  - planned ↔ actual, missing/unplanned и unrelated dirty changes.
- Введена полная трассировка
  `REQ → AC → CON/ADR → task → artifact → symbol/test → evidence → result`.
- Evidence разделён на `EXECUTED`, `INSPECTED`, `RECORDED`, `NOT_VERIFIED`; checkpoint/status нельзя
  принимать вслепую.
- Каждый AC получает отдельный результат `PASS|FAIL|PARTIAL|NOT_VERIFIED` с positive/negative oracle.
- Добавлен аудит constraints по ownership/state, transactions/locks/I/O, errors/retry/recovery, DI/lifecycle,
  config/time, observability, security/isolation, performance/resources, rollout/migrations/generated artifacts.
- Качество тестов проверяется на реальные preconditions, достижение production branch, невакуозный oracle,
  deterministic concurrency/time, cleanup и system effect ошибок.
- `SKIP`, `NOT_RUN`, compilation-only и recorded evidence не считаются доказательством mandatory AC.
- Формализована доказательная классификация pre-existing/out-of-scope failures.
- Добавлены стабильные `FVER-*` с status/type/severity/confidence, history, counterexample, consequence,
  routing и closure check.
- Reviewer не исправляет findings; implementation defects направляются в 07, specification defects — в
  соответствующий этап 00–04 с downstream invalidation.
- Введены итоговые статусы `ГОТОВО К ПРИЁМКЕ`, `ТРЕБУЕТ ДОРАБОТКИ`, `ЗАБЛОКИРОВАНО`.
- Добавлена собственная revision `final-verification.md`, сохранение finding history и обязательный новый
  независимый проход после исправлений.
- Output template включает inputs/revisions, change-set inventory, traceability, AC/CON verification, validation
  evidence, test quality, findings/history, pre-existing scope, completeness profiles и downstream action.
- Сохранены запреты на live trading, production DB, real credentials, destructive cleanup и `make generate`.
- После любого результата этап останавливается; 07, merge, commit и приёмка автоматически не запускаются.

### Устранённые риски

- «Все AC выполнены» при частичном или только документально заявленном evidence.
- Проверка произвольного `HEAD`/working tree без доказанной границы реализации.
- Пропущенные или незапланированные artifacts, скрытые unrelated dirty changes.
- Принятие checkpoint и exit code вместо фактического business/system oracle.
- Vacuous tests, `SKIP` и `-race` как ложное доказательство корректности.
- Потеря finding history и закрытие дефекта без воспроизводимого closure check.
- Исправление кода самим reviewer и отсутствие повторной независимой проверки.
- Небезопасный запуск integration tests на рабочей БД или live trading path.

## `.claude/promts/07-fixes-and-updates.md`

### Изменено

- Этап определён как correction flow orchestrator, а не сокращённая смесь planning/execution/acceptance.
- Допустимые источники ограничены актуальным `OPEN FVER-*`, точной пользовательской директивой или явно
  направленным blocker/deviation.
- Environment-only blocker возвращается в 06 после разблокировки без фиктивной code task; новый независимый
  scope направляется в отдельную задачу/backlog.
- Добавлен входной revision snapshot requirements/AC/constraints/verification/plan/status/FVER/checkpoints и
  change-set boundary.
- `fixes-and-updates.md` стал revisioned журналом со стабильными `FIX-*`.
- Введены статусы `PROPOSED → APPROVED → PLANNED → IN_PROGRESS → IMPLEMENTED → VERIFIED`, а также
  `BLOCKED/CANCELLED`.
- `IMPLEMENTED` отделён от `VERIFIED`: закрыть `FVER-*` может только новый независимый этап 06.
- Correction items классифицируются как `IMPLEMENTATION_ONLY`, `SPECIFICATION_CHANGE`, `PLAN_OR_PROCESS`,
  `ENVIRONMENT`, `NEW_SCOPE` или `PRE_EXISTING`.
- Для каждого item обязательны source/evidence, root cause, outcome, scope, affected REQ/AC/CON/artifacts,
  risk/rollout и closure check.
- Requirements impact получил отдельный `NO_CHANGE|REVISE|NEW_TASK|BLOCKED` gate с обязательным approval даже
  при полном `NO_CHANGE`.
- AC impact получил отдельный gate, запрещающий ослаблять oracle под существующую реализацию.
- Добавлен пропущенный ранее constraints/change-surface gate по полному production-flow.
- Повторная specification verification обязательна после нормативной/архитектурной правки и выполняется новой
  независимой сессией; для доказанного implementation-only fix допускается reuse актуальной revision.
- Исправлена ошибка имени: рабочий план только `plan.yaml`; `plan.md` и `plan.yml` запрещены.
- Plan revision добавляет follow-up phase/tasks, не переписывая completed/in-progress tasks, approved checkpoints
  и историческое evidence.
- Follow-up task использует structured artifacts, dependencies, skills, REQ/AC/CON coverage, validation,
  `done_when` и mapping `FVER → FIX → task`.
- Status сохраняет старые phases/checkpoints и дополняется новой correction phase; source
  `final-verification.md` в этапе 07 не изменяется.
- Execution делегирован полному контракту этапа 05; каждая correction phase имеет собственный checkpoint и
  approval.
- После execution status возвращается в `IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION`, затем flow
  обязательно останавливается перед новой независимой final verification.
- Формализованы revision invalidation, blockers/routing, safety и единый output template журнала.
- Зафиксированы семь обязательных stop gates: requirements, AC, constraints, verification, plan, каждый phase
  checkpoint и завершение execution.

### Устранённые риски

- Исправление кода до решения, меняются ли требования и oracle.
- Молчаливое изменение архитектуры через follow-up task.
- Перезапись завершённых phases/tasks и потеря checkpoint history.
- Планирование в несуществующий `plan.md`.
- Свободный список «задач» без source, coverage, artifacts и closure evidence.
- Смешивание implementation checkpoint с независимой приёмкой.
- Пометка finding «исправлен» без повторного FVER.
- Автоматический переход через approval boundaries после общей команды «исправь всё».

## `.claude/promts/task_flow.md`

### Что добавлено

- Документ преобразован из линейного списка ссылок в state-machine и верхнеуровневый orchestrator.
- Зафиксирован фактический каталог исполняемых prompt’ов `.claude/promts/`; каталог `.claude/prompts/`
  используется только для отчёта `flow-update.md`.
- Добавлены правила однозначного выбора существующей задачи и безопасного создания новой `t-NN` без
  переиспользования IDs из active/archive.
- Текущий stage определяется по status, revision lineage, task/checkpoint state и findings, а не по наличию файла.
- Добавлена полная таблица входов/выходов этапов 00–07 и алгоритм выбора следующего stage.
- Execution history имеет приоритет: после первой `IN_PROGRESS/COMPLETE` task normative/plan corrections идут
  через 07, а completed history не переписывается прямым возвратом в 00–04.
- Добавлены правила downstream invalidation requirements → AC → constraints → verification → plan.
- Формализованы session boundaries:
  - автоматическая authoring chain 00 → 01 → 02 без промежуточных approvals;
  - остановка после READY-результата 02 только для новой независимой сессии 03;
  - независимые новые сессии для 03 и 06;
  - implementation-сессии/phase checkpoints для 05;
  - независимые 03/06 handoff внутри 07.
- Добавлен обязательный knowledge-update gate по `AGENTS.md` после последнего execution checkpoint и до 06.
- Полностью описан stop/approval protocol: problem stops внутри 00–02, session boundary после 02,
  specification approvals 03/04 и execution checkpoint responses.
- Добавлена маршрутизация product/AC/architecture/verification/plan/implementation/environment/new-scope
  defects к владельцу stage.
- Добавлена таблица artifact ownership и закрытый перечень допустимых protocol files.
- Добавлены dirty-worktree/change-set boundaries, global safety, commit gate и recovery после новой
  сессии/compaction.
- Формализованы условия завершения задачи: current `ГОТОВО К ПРИЁМКЕ`, closed findings, approved checkpoints,
  verified corrections, knowledge update и зарегистрированные deferred items.
- Добавлен self-check orchestrator перед каждым переходом.

### Что удалено или запрещено

- Удалено требование создавать `stage_chengelog.md`; новый `stage_changelog.md` также не создаётся.
- Legacy stage changelog не удаляется, но больше не является источником прогресса и не актуализируется.
- Удалены неверные исполняемые ссылки `.claude/prompts/00–07`.
- Удалён безусловный линейный переход между этапами независимо от statuses/revisions.
- Удалено обязательное обращение к пользователю за выбором задачи, когда task однозначно определяется evidence.
- Удалено дублирование внутренних инструкций stage prompt’ов; orchestrator только маршрутизирует.
- Запрещено считать общую команду «пройди весь flow» prospective approval невидимых будущих результатов;
  явно автоматические READY-переходы 00 → 01 → 02 выделены как единственное исключение initial flow.

### Устранённые риски

- Запуск неправильного stage по одному факту существования файла.
- Продолжение по stale requirements/AC/constraints/verification/plan.
- Самопроверка спецификации или реализации в той же авторской сессии.
- Перезапись completed tasks после начала implementation.
- Расхождение `stage_chengelog.md`, `stage_changelog.md`, `status.md` и checkpoints.
- Потеря контекста после новой сессии/compaction и повторное выполнение completed work.
- Автоматический переход из final verification в fixes либо из checkpoint в следующую phase.

## `spec/howto.md`

### Изменено

- Восстановлен целостный пользовательский документ: старый файл начинался с незакрытого фрагмента proposal и
  обрывался на вызове несуществующего skill-builder path.
- Все исполняемые ссылки исправлены с `.claude/prompts/` на фактический `.claude/promts/`.
- Все outputs сделаны task-local: `spec/t-NN.<slug>/...`.
- Добавлены правила выбора нового ID с учётом active/archive и запрет переиспользования.
- Proposal дополнен baseline/evidence, scope и open decisions.
- Этапы 00–02 объединены в автоматическую authoring chain с промежуточными сводками, problem stops и
  обязательной новой сессией 03 после успешного 02.
- Этап 03 исправлен с устаревшего `ГОТОВО К РЕАЛИЗАЦИИ` на `ГОТОВО К ПЛАНИРОВАНИЮ` и вынесен в новую
  независимую сессию.
- Planning описывает current `plan.yaml`: based-on revisions, structured artifacts, coverage, validation,
  done_when и checkpoints.
- Implementation синхронизирован с `AGENTS.md`: phase tasks, status recovery, checkpoint responses и
  `SKIP/NOT_RUN`.
- Добавлены обязательный knowledge update, новая независимая final verification и correction loop 07.
- Добавлены условия завершения, deferred/backlog contract и safety.
- Удалено создание stage changelog; progress читается из artifacts/status/checkpoints.

### Устранённые риски

- Запуск несуществующих prompt/skill-builder paths.
- Запись артефактов в общий `spec/` вместо каталога задачи.
- Переход к planning по неверному verification status.
- Отсутствие final verification и corrections в пользовательском процессе.
- Потеря deferred items и принятие `SKIP` как успешной реализации.

## `AGENTS.md`

### Изменено

- Область файла явно ограничена этапом 05; authoring/replan направлены в task flow 00–04/07.
- Инициализация проверяет ready plan, все input revisions, status/checkpoints и dirty worktree.
- `status.md` при отсутствии создаётся из всех phases/tasks, а не только с фиктивной `task-1.1`.
- Синхронизирована state machine task/phase/overall statuses.
- Цикл execution использует structured `artifact`, REQ/AC/CON coverage, ordered validation и `done_when`.
- Добавлены action gates `modify|create|delete|generate` и blocker для extra artifact.
- Validation получила честные `PASS|FAIL|SKIP|NOT_RUN`, exact oracle и максимум две корректирующие попытки.
- Markdown checkpoint заменён актуальным `checkpoint_phase-N.yaml` с tasks/artifacts/AC/CON/validation/
  criteria/deviations/blockers/skills notes.
- Approval protocol синхронизирован с этапом 05.
- Blocker types и routing расширены на scope/artifact, environment и этапы 00/01/02/04/07.
- Завершение phases устанавливает `IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION`, запускает отдельный
  knowledge update и останавливается перед 06.
- Commit запрещён по умолчанию; при явном запросе обязательны git-commit/changelog skills, logical units,
  точный staging и отдельная согласованная documentation unit для CHANGELOG вне task artifact.
- Добавлены DB/live/credentials/`make generate` safety и запрет считать `SKIP/NOT_RUN` успехом.

### Устранённые риски

- Создание неполного status только с первой task.
- Исполнение stale plan и потеря revision lineage.
- Свободная строка artifacts вместо path/action/responsibility.
- Checkpoint без доказательств AC/CON и точных validation results.
- Молчаливое расширение task ради CHANGELOG или дополнительного production path.
- Автоматический commit/push и небезопасная test/live execution.

## `.claude/skills/core/testing.md`

### Изменено

- Skill обновлён под structured validation и уровни `unit|store-integration|contract|component|race|static|manual`.
- Targeted commands, exact oracle, `gofmt`/diff hygiene и `PASS|FAIL|SKIP|NOT_RUN` согласованы с этапом 05.
- Удалён опасный пример с прямым `os.Getenv("TEST_DATABASE_URL")`.
- Безопасный store helper использует только `internal/testdb.URL(t)`.
- Удалён автоматически копируемый DSN; среда должна предоставить test DSN самостоятельно.
- Зафиксированы запреты на `shares_analyzer`, рабочие/data DB, вывод DSN/credentials и broad cleanup.
- Добавлены test-quality gates: реальные preconditions/branch, positive/negative oracle, error system effect,
  persistence/recovery boundary, deterministic concurrency/time и cleanup.
- `-race` определён как дополнительное evidence, а не замена deterministic test.
- `make generate` явно запрещён.
- `make mock` допускается только для plan-declared `generate` artifacts с source/output/workflow и проверкой
  фактического diff.
- Добавлены правила fixtures, pre-existing failures и расширенный список антипаттернов.

### Устранённые риски

- Обход `internal/testdb.URL(t)` и подключение destructive integration test к рабочей БД.
- Копирование DSN из документации без проверки среды.
- Vacuous/flaky tests и `-race` без deterministic oracle.
- Незаявленная генерация mocks и использование запрещённого `make generate`.
- `SKIP` или compilation-only evidence, выданные за покрытие AC.

## Общие решения 00–07 и supporting workflow

- Стабильные IDs и revisions проходят через всю цепочку.
- Нормативная правка upstream делает downstream artifacts stale.
- Tombstones сохраняют историю и не участвуют в active coverage.
- Каждый этап имеет один тип ответственности и не исправляет документы соседнего этапа.
- Вопросы пользователю задаются только при реальном выборе поведения/scope/risk.
- Встроены проверки state, concurrency, recovery, errors, config/time, observability, security и resources.
- Запрещены live trading, production DB, real credentials и `make generate`.
- READY-переходы 00 → 01 → 02 выполняются автоматически; обязательные approvals/checkpoints этапов 03–07
  и session boundaries 03/06 сохраняются.

## Статус синхронизации

Перечень документов, выявленный при аудите этапов 00–07 и `task_flow.md`, синхронизирован полностью.
Новые документы вне этого перечня в рамках текущей работы не аудировались.

## Выполненные проверки

- `git diff --check` для prompt-файлов 00–07 — PASS.
- Нумерация разделов и output templates 00–07 проверена.
- Ключевые входные/выходные статусы, evidence-типы, `FVER-*` и safety-запреты этапа 06 проверены.
- Stop gates, `FIX-*` lifecycle, revision invalidation, follow-up planning и safety этапа 07 проверены.
- State-machine, session boundaries, routing, progress sources и отсутствие исполняемых ссылок
  `.claude/prompts/00–07` в `task_flow.md` проверены.
- Автоматические READY-переходы 00 → 01 → 02, problem stops и отсутствие approval после успешного 02
  синхронизированы между stage prompts, orchestrator, how-to и project memory.
- Пути, stage statuses, task-local artifacts и correction loop в `spec/howto.md` проверены.
- Structured artifact/validation, status lifecycle, checkpoint YAML и commit boundary в `AGENTS.md` проверены.
- DB guard, test quality, `make generate` prohibition и plan-scoped `make mock` в testing skill проверены.
- YAML template `04-task-list.md` разобран Ruby YAML parser — PASS.
- Checkpoint YAML template `05-task-execution.md` разобран Ruby YAML parser — PASS.
- Production-код не изменялся.
- Live trading, migrations, integration tests и `make generate` не запускались.
- Коммиты и push не выполнялись.


## Обновление 2026-10-03 — неучтённые тесты и минорные расхождения

По прямому указанию пользователя добавлено постоянное разрешение `task_flow.md` §3.4:
необходимые неучтённые тесты/fixtures/helpers/mocks и минорные поправки плана исправляются
самостоятельно, с синхронизацией plan/status/docs, без blocker и отдельных A/B/C/E approvals.
Разрешение включает новый тестовый path вне inventory и разрешение ранее записанного такого
blocker с сохранением истории. Исторические blanket-правила этого отчёта ограничены исключением.

Синхронизированы AGENTS.md, prompts 04/05/06/07, task_flow.md, spec/howto.md, обе записи памяти о gates и их индекс.
Сохранены нормативные oracles, границы scope/safety, пользовательская работа, phase checkpoints
и независимая final verification. Изменение поведения не становится минорным по размеру diff.
