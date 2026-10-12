# Статус реализации: Принадлежность счёту и изоляция процессов (t-63)

Plan revision: 14 (одобренный correction cycle T63-PROCESS-SCOPE-R34)
Requirements revision: 3
Acceptance criteria revision: 3
Constraints revision: 10
Verification revision: 9 / SPEC-001 (ГОТОВО К ПЛАНИРОВАНИЮ; plan r14)
Общий статус: COMPLETE
Текущая фаза: завершена
Текущая задача: все implementation tasks, phase checkpoints и финальная verification COMPLETE; COR-FIX-019 CLOSED

## Фазы

| Phase | Статус | Checkpoint | Approval |
|---|---|---|---|
| phase-1 | COMPLETE | checkpoint_phase-1.yaml | APPROVED: «выполни фазу 2» |
| phase-2 | COMPLETE | checkpoint_phase-2.yaml | APPROVED: «продолжай» |
| phase-3 | COMPLETE | checkpoint_phase-3.yaml | APPROVED: «продолжай» |
| phase-4 | COMPLETE | checkpoint_phase-4.yaml | APPROVED: «продолжай» |
| phase-5 | COMPLETE | checkpoint_phase-5.yaml | APPROVED: «после завершения фазы следуй дальше» |
| phase-6 | COMPLETE | checkpoint_phase-6.yaml | APPROVED: пользовательское уточнение «это аналог» после команды «продолжай» (2026-10-03) |
| phase-7 | COMPLETE | checkpoint_phase-7.yaml | APPROVED: «продолжи»; дано продолжение к task-6.4 |
| phase-8 | COMPLETE | checkpoint_phase-8.yaml | APPROVED пользователем: «продолжай» (2026-10-03) |
| phase-9 | COMPLETE | checkpoint_phase-9.yaml | APPROVED по полному execution approval; EVD-R14-007…012 |

| phase-10 | COMPLETE | checkpoint_phase-10.yaml | APPROVED: full-plan r13 |
| phase-11 | COMPLETE | checkpoint_phase-11.md | APPROVED: COR-FIX-019 и FIX-020 |

## Задачи

| Task | Статус | Попытки validation | Краткий результат |
|---|---|---:|---|
| task-1.1 | COMPLETE | 5 запусков команд + 2 inspection | Validators, typed errors и OrderRef реализованы; VAL-1.1-001…006 PASS после инфраструктурного retry |
| task-1.2 | COMPLETE | 6 запусков команд + 3 inspection | Snapshot loader/config contract и 10 YAML реализованы; VAL-1.2-001…007 PASS после исправления команды static inspection |
| task-2.1 | COMPLETE | 14 validation entries + 2 сохранённых regression FAIL | Scoped schema/API/store/runtime boundary реализованы; все обязательные validations PASS после явно разрешённого устранения baseline blockers |
| task-2.2 | COMPLETE | 6 validation entries | Bootstrap переведён на один проверенный snapshot, apply до producers, первая ошибка и идемпотентный cleanup |
| task-2.3 | COMPLETE | 7 validation entries | Pending restart сверяется с актуальным scoped registry; absent/forbidden/error/mismatch не создают run/runner |
| task-2.4 | COMPLETE | 8 validation entries | Live и recovery adapters проверяют payload/request account до conversion/apply |
| task-3.1 | COMPLETE | 12 automated commands + static inspections | Typed O/E identity, D3 migration, OrderRef/KnownOrder, materialization и unknown refusal реализованы; обязательные validations PASS |
| task-3.2 | COMPLETE | 9 automated commands + static inspections | Content-aware trade outcomes, single apply и non-transient conflicts реализованы; validations PASS |
| task-3.3 | COMPLETE | 8 automated commands + static inspections | Две offline assemblies, scoped D3 facts, post-RPC/cancel и независимая concurrency доказаны; validations PASS |
| task-4.1 | COMPLETE | 6 automated commands + 3 static inspections | Scoped atomic snapshot, stale cleanup, db_up recovery и безопасная диагностика доказаны; mandatory validations PASS |
| task-4.2 | COMPLETE | 3 static inspections | Runtime/account/broker identity contract синхронизирован в 16 docs; AC-DOC-003 и CON coverage PASS |
| task-5.1 | COMPLETE | 6 automated commands + 5 static inspections | Реальный backup/restore, D1/D3, closed start gate, downgrade refusal и D1/D4/DEC-009 runbook доказаны |

| task-6.1 | COMPLETE | VAL-6.1-001/002 PASS | D1 owner preflight/rollback and D3 full-group alias conservation proven on isolated *_test DBs |
| task-6.2 | COMPLETE | VAL-6.2-001/002/003 PASS | Writer lock ordering, typed replay and parent/link transactions |
| task-6.3 | CANCELLED | — | Atomic OrderRef API/implementer/caller transition, including direct fixture |
| task-6.4 | COMPLETE | VAL-6.4-000…003 PASS на свежей disposable schema и static oracle review | Typed transitions, payloadless KnownOrder recovery/fills, exact orphan replay и per-position completeness gate; полный 97-AC/FVER приемочный проход остаётся независимому этапу 06 |
| task-6.5 | COMPLETE | VAL-6.5-001 PASS после retry; VAL-6.5-002/003 PASS | Две production-path сборки на fake feeds, callbacks и staged cleanup проверены; loader diagnostics и YAML contracts проходят |
| task-7.1 | COMPLETE | VAL-7.1-001…006 PASS; regression PASS | Typed transitions, guarded adapter, refs/audit/rollback и FIX015 persisted fixture; 13 artifacts |
| task-8.1 | COMPLETE | VAL-8.1-001…006 PASS; начальные FAIL 002/003 сохранены | FIX-016 реализован; семь artifacts, свежие *_test, исторические/guard/consumer проверки PASS |

### Задачи новой phase-9

| Task | Статус | Попытки validation | Краткий результат |
|---|---|---:|---|
| task-9.1 | COMPLETE | 5 validations PASS; initial FAIL сохранены | Canonical/source replay, 8 AC / 16 targets, migration/restart/decimal; ledger ниже |
| task-9.2 | COMPLETE | 4 validations PASS; baseline FAIL сохранён | Подтверждённый run факта отделён от opening run, nil не угадывается; ledger ниже |
| task-9.3 | COMPLETE | VAL-9.3-001…006 PASS; baseline FAIL сохранены | Inventory/token guarded commit, reset/facade invalidation, recalc guard; 3 AC и 12 barrier cases + race |
| task-9.4 | COMPLETE | VAL-9.4-001…003 PASS после FIX-019 и дополнения fixtures | EVD-R14-007; 13 AC, live/recovery/open/close и typed refusals |
| task-9.5 | COMPLETE | EVD-R14-008 | Все 26 assigned AC и store/position/executor regression PASS |
| task-9.6 | COMPLETE | EVD-R14-009 | 15/15 AC, service/run metrics race и regression PASS |
| task-9.7 | COMPLETE | EVD-R14-010 | Retry/stop/restart, scoped metrics, backup/restore runtime и DOC-003 PASS |

### Canonical replay correction

| Task | Статус | Проверки | Результат |
|---|---|---|---|
| task-10.1 | COMPLETE | VAL-10.1-001…006 PASS | FIX-018; checkpoint-10 APPROVED |

## История

- [2026-10-01 18:49:32 +0300] status создан из plan revision 1; task-1.1, phase-1 и общий статус переведены в IN_PROGRESS после проверки revision lineage и artifact gate.
- [2026-10-01 18:53:00 +0300] task-1.1 validation attempt 1: VAL-1.1-001 FAIL до запуска тестов — sandbox запретил системный Go build cache; для повторной попытки выбран изолированный GOCACHE в /tmp.
- [2026-10-01 18:55:00 +0300] task-1.1 COMPLETE. Artifacts: internal/types/account_identity.go, internal/types/account_identity_test.go, internal/types/order_ref.go, internal/types/order_ref_test.go. Coverage: CON-ARCH-001, CON-ARCH-002, CON-CONF-001, CON-ERR-001, CON-ERR-003. Evidence: VAL-1.1-001 PASS (opaque account, Unicode whitespace, name 0/1/254/255/256, wrapped errors); VAL-1.1-002 PASS (E-only без O, O=E раздельно, account/UUID validation); VAL-1.1-003 PASS (types не импортирует store/trading_robot/DI, runtime API не изменён); VAL-1.1-004 PASS; VAL-1.1-005 PASS; VAL-1.1-006 PASS (только четыре create-artifact, gofmt, whitespace clean). Первая попытка VAL-1.1-001 сохранена выше.
- [2026-10-01 18:55:00 +0300] task-1.2 переведена в IN_PROGRESS после COMPLETE dependency task-1.1; задача имеет context_budget=high.
- [2026-10-01 19:02:06 +0300] task-1.2 validation: первая команда VAL-1.2-001 завершилась FAIL из-за ошибки shell quoting до inspection; повторная простая инвентаризация PASS, 10 YAML содержат точный строковый account_id и исходные name, README публикует обязательный контракт.
- [2026-10-01 19:02:06 +0300] task-1.2 COMPLETE. Artifacts: internal/trading_robot/robot_config.go, internal/trading_robot/robot_config_set.go, internal/trading_robot/robot_config_set_test.go, internal/trading_robot/robot_config_test.go, internal/trading_robot/robot_lifecycle_test.go, internal/trading_robot/supervisor/strategy_factory.go, internal/trading_robot/supervisor/strategy_factory_test.go, 10 config/robot/futures_universal_classic_*.yaml, config/robot/README.md. Разрешённые plan artifacts cmd/trading_robot/main_test.go и internal/di/robot_process_test.go сохранили исходную user-дельту и не изменялись t-63; остальные разрешённые fixture artifacts не потребовали дельты. Coverage: REQ-CONF-001, REQ-CONF-005, REQ-DOC-003, AC-CONF-006, CON-CONF-001, CON-CONF-002, CON-TEST-002. Evidence: VAL-1.2-001 PASS после сохранённого procedural FAIL; VAL-1.2-002 PASS; VAL-1.2-003 PASS; VAL-1.2-004 PASS (injected source, strict scalar/account-before-filter, immutable copies, shared supported type, semantic dedup, без bootstrap/apply); VAL-1.2-005 PASS; VAL-1.2-006 PASS; VAL-1.2-007 PASS (gofmt, whitespace clean, task paths only, user baseline preserved).
- [2026-10-01 19:04:00 +0300] checkpoint phase-1 создан со статусом AWAITING_APPROVAL. CP-phase-1-trace PASS; общий статус переведён в AWAITING_CHECKPOINT_APPROVAL. Phase-2 не начиналась.
- [2026-10-01 19:05:00 +0300] пользовательской командой «выполни фазу 2» checkpoint phase-1 одобрен и дано продолжение; phase-1 → COMPLETE, checkpoint → APPROVED, phase-2/task-2.1 → IN_PROGRESS.
- [2026-10-01 19:06:00 +0300] task-2.1/phase-2/overall → BLOCKED до production-правок: обязательная precondition store-integration не выполнена, TEST_DATABASE_URL отсутствует. По plan/core/testing SKIP не является PASS, DSN нельзя подставлять автоматически; task-2.1 production artifacts не изменялись.
- [2026-10-01 19:08:00 +0300] пользователь предоставил TEST_DATABASE_URL без записи значения в artifacts/evidence; `psql` подтвердил current_database с суффиксом `_test`. Environment blocker RESOLVED, task-2.1/phase-2/overall → IN_PROGRESS.
- [2026-10-01 19:39:00 +0300] task-2.1 validation: VAL-2.1-001, 002, 025, 026, 027, 028, 029, 030 и 031 PASS. Первая migration реально применена к выделенной `*_test` БД и проверена циклом goose down/up; исправлен обнаруженный runtime-дефект polymorphic identity trigger. Store AC, scoped writers, executor boundary, position refusal, order placer и DB position regressions выполнены без SKIP.
- [2026-10-01 19:39:00 +0300] VAL-2.1-034 attempt 1 FAIL: после исправления account fixture `TestReconcileFromOrdersFallback` остался pre-existing `TestReadTradesByExecID_FiltersByExecID`, где baseline test fixture ожидает `BACKTEST-FILTERED-TREND-001`, а user WIP production constant содержит UUID. Attempt 2 подтвердил тот же failure вне ответственности task-2.1. VAL-2.1-033 также блокируется pre-existing untracked `cmd/trading_robot_deprecated/main.go`: вызов `RealtimePriceCandleProvider.Run` использует прежнюю сигнатуру. Эти paths нельзя менять в task-2.1; task/phase/overall → BLOCKED.
- [2026-10-01 20:00:00 +0300] пользователь явно поручил «устрани блокер и продолжай». В рамках этого разрешения baseline compatibility исправлена в `cmd/strategy_comparison_tests/filtered_trend_v1/main_test.go`, `cmd/strategy_comparison_tests/filtered_trend_v1/main.go` и `cmd/trading_robot_deprecated/main.go`; повторные VAL-2.1-033/034/035 PASS, VAL-2.1-036 static/diff PASS. Blocker RESOLVED; task-2.1 → COMPLETE.
- [2026-10-01 20:01:00 +0300] task-2.2 → IN_PROGRESS после COMPLETE dependencies. Production bootstrap разделён на build/apply/start: OS loader создаёт один immutable snapshot до сборки runtime, SeedRobots применяет только snapshot и возвращает первый error, StopCancel провязан до producers, RobotProcess.Start запускает reducer/streams/recovery после apply, RobotProcess.Close идемпотентен.
- [2026-10-01 21:02:00 +0300] task-2.2 COMPLETE. VAL-2.2-001/011/015/017/018/019/020/021 PASS: exact component/contract tests, Unicode names 1/254/255 через test DB, cleanup unit, compile/short regressions и task diff inspection выполнены без SKIP.
- [2026-10-01 21:03:00 +0300] task-2.3 COMPLETE. Pending restart теперь использует актуальный объект scoped registry; успешное отсутствие UUID и запрещающий status удаляют intent, read error сохраняет intent без старта, account mismatch отклоняется до acquire/runner. VAL-2.3-001/004/005/006/007/008/009/010 PASS, включая shared test DB.
- [2026-10-01 21:07:00 +0300] task-2.4 COMPLETE. Live Order/Trade payload и GetOrders/GetTrades recovery проверяют provenance до stamping/conversion; допустимый OrderState без вложенного Order наследует scope проверенной подписки. VAL-2.4-001/002/004/005/006/007/008/009 PASS.
- [2026-10-01 21:08:50 +0300] checkpoint phase-2 validation PASS: CP-phase-2-trace и CP-phase-2-compile выполнены; обязательные task validations имеют PASS, `git diff --check` чист. Создан checkpoint_phase-2.yaml; phase-2 → AWAITING_APPROVAL, overall → AWAITING_CHECKPOINT_APPROVAL.
- [2026-10-02] пользовательской командой «продолжай» checkpoint phase-2 одобрен и одновременно дано продолжение в текущей сессии; checkpoint → APPROVED, phase-2 → COMPLETE, phase-3/task-3.1 → IN_PROGRESS.
- [2026-10-02] task-3.1 COMPLETE. D3 migration сохраняет source history, создаёт typed O/E namespaces, canonical UUID refs, immutable unresolved markers и отказной guard; runtime использует read-only lookup, sorted SHA-256 advisory locks, parent validation, CAS materialization, KnownOrder и scoped OrderRef. E-only не подставляется в O; executor и order-stream сохраняют canonical refs; direct executor отклоняет unresolved active position до RPC. VAL-3.1-001/002/008/010/031/033/034/035/036/037/039/040/041/042 PASS; compile, short, DB regressions, race и whitespace clean. VAL-3.1-039 первая попытка выявила отсутствующие новые методы у разрешённого bench fake; исправлено в task artifact, повтор PASS. task-3.2 → IN_PROGRESS.
- [2026-10-02] task-3.2 COMPLETE. TradeStore возвращает inserted/compatible/legacy outcomes под sorted advisory lock, сравнивает canonical owner/position/order/symbol/side/price/decimal size/time без CreatedAt и не перезаписывает победивший факт; content/identity/legacy refusal не попадают в bounded infrastructure retry. Decimal 1.0/1.00 совместим, 1.25/1.5 конфликтует. VAL-3.2-001/003/008/009/010/011/012/013/014/015 PASS; первая VAL-3.2-010 обнаружила статический broker ID в DB fixture, fixture переведена на уникальные IDs, повтор PASS. task-3.3 → IN_PROGRESS.
- [2026-10-02 01:14:42 +0300] task-3.3 COMPLETE. Offline DI evidence проверяет post-RPC Critical с одним Place, root cancellation, штатную отмену и отсутствие глобальной сериализации независимых account; два контейнера на общей test DB сохраняют одинаковые names/O/E/trade IDs в раздельных scoped facts. VAL-3.3-001/004/006/007/008/009/010/011/012 PASS; первая VAL-3.3-006 выявила race тестовой проверки opening до завершения materialization, ожидание переведено на наблюдаемый DB oracle, повтор PASS.
- [2026-10-02 01:14:42 +0300] checkpoint phase-3: CP-phase-3-trace, CP-phase-3-compile и CP-phase-3-isolation PASS; mandatory SKIP/NOT_RUN отсутствуют, `git diff --check` чист. Создан checkpoint_phase-3.yaml; phase-3 → AWAITING_APPROVAL, overall → AWAITING_CHECKPOINT_APPROVAL.
- [2026-10-02] пользовательской командой «продолжай» checkpoint phase-3 одобрен и дано продолжение; checkpoint → APPROVED, phase-3 → COMPLETE, phase-4/task-4.1 → IN_PROGRESS.
- [2026-10-02] task-4.1 COMPLETE. Metrics.Collect сериализует сбор и публикует robots/runs/positions только после полного успешного scoped snapshot; ошибка сохраняет последний успешный state, устанавливает db_up=0 и увеличивает collect_errors, следующий пустой успех очищает stale series и восстанавливает db_up=1. VAL-4.1-001/002/004/005/007/008/009/010/011 PASS: exact AC tests, build/short regressions, JSON/YAML parse, descriptor/query inspection и whitespace clean; readonly dashboards/alerts не изменялись задачей. task-4.2 → IN_PROGRESS.
- [2026-10-02 01:34:18 +0300] task-4.2 COMPLETE. Шестнадцать разрешённых документов описывают обязательный account, `(account_id,name)`, отдельный display, count всех статусов, validate→apply→start, OrderRef/KnownOrder, source history/unresolved refusal, RPC→persist Critical, одного owner агрегатов, пределы DEC-008/009 и отсутствие repair API; границы t-53/t-58/t-61/t-65 сохранены. VAL-4.2-001/002/003 PASS; stale assertions о будущем bootstrap и persist-before-RPC удалены, whitespace clean.
- [2026-10-02 01:34:18 +0300] checkpoint phase-4: CP-phase-4-trace и CP-phase-4-assembly PASS; обязательные task validations без SKIP/NOT_RUN, две offline assemblies после collector changes изолированы. Создан checkpoint_phase-4.yaml; phase-4 → AWAITING_APPROVAL, overall → AWAITING_CHECKPOINT_APPROVAL.
- [2026-10-02] пользовательской командой «продолжай» checkpoint phase-4 одобрен и дано продолжение; checkpoint → APPROVED, phase-4 → COMPLETE, phase-5/task-5.1 → IN_PROGRESS.
- [2026-10-02 01:45:43 +0300] task-5.1 COMPLETE. Offline rehearsal создаёт две временные БД `*_test`, поднимает legacy schema/fixture, выполняет реальный pg_dump/restore, применяет D1+D3 и сравнивает UUID/source/refs/orphan history независимым reader до fake start. Failure matrix preflight/D1/D3/after-check не открывает start gate; D3 down реально отказывает в транзакции без изменения facts. Создан D1/D4/DEC-009 runbook со ссылкой из README. VAL-5.1-001…011 PASS. Первая VAL-5.1-001 выявила pg_dump 14/server 18 mismatch; harness выбирает client major сервера, повтор PASS. Первая static inspection использовала неверно буквальные поисковые фразы; исправлена только процедура проверки, повтор PASS.
- [2026-10-02 01:45:43 +0300] checkpoint phase-5: CP-phase-5-trace и CP-phase-5-rehearsal PASS; mandatory SKIP/NOT_RUN отсутствуют, diff/whitespace clean. Создан checkpoint_phase-5.yaml; phase-5 → AWAITING_APPROVAL, overall → AWAITING_CHECKPOINT_APPROVAL.
- [2026-10-02] пользовательской командой «после завершения фазы следуй дальше» checkpoint phase-5 одобрен; phase-5 → COMPLETE. Все tasks и phases COMPLETE, все checkpoints APPROVED; overall → IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION. Следующая обязательная работа — `.claude/promts/skill-builder/sb-update.md` в новой сессии, затем отдельная reviewer-сессия этапа 06.
- [2026-10-02] В новой KB-сессии по `sb-update.md` подготовлены изменения восьми skills: core/code-style, core/testing, domain/store, domain/robot-supervisor, domain/order-management, domain/trading-position, domain/trading-executor, domain/robot-metrics. Источники: checkpoints phase-1…5, plan revision 1, текущие код и docs; SHA-256 всех четырёх нормативных входов совпали с plan baseline. Уточнены scoped identity/bootstrap/restart, typed O/E и replay, pre-RPC guard errors, post-RPC Critical, snapshot метрик и грабли offline validation; сохранены прежние пользовательские изменения. Статическая проверка ссылок, даты, лимитов core ≤120/domain ≤130 и whitespace — PASS; runtime tests в этой documentation-сессии не запускались. Отдельный diff относительно начала KB-сессии представлен пользователю; approval обновления skills ожидается по требованию «Покажи diff → жди апрув». Этап 06 не начат; overall и approvals implementation checkpoints не менялись.

- [2026-10-02] Пользовательской командой «подтверждаю, дальше» одобрены изменения всех восьми skills из KB Update t-63. Обновление по `sb-update.md` завершено; approval — APPROVED. Общий статус остаётся IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION. Согласно исходному указанию остановиться перед этапом 06 и протоколу AGENTS.md, этап 06 не запускался; следующий шаг — `.claude/promts/06-final-verification.md` в новой независимой reviewer-сессии.

## Разрешённый блокер

# БЛОКЕР: task-2.1 (t-63)
Тип: СРЕДА
Суть: Обязательные store-integration validations phase-2 нельзя выполнить, потому что `TEST_DATABASE_URL` не задана.
Детали: Plan revision 1 требует `internal/testdb.URL(t)`, внешне предоставленную БД с суффиксом `_test` и запрещает SKIP/NOT_RUN; безопасная precondition-проверка вернула `TEST_DATABASE_URL_UNSET`. Production artifacts task-2.1 ещё не изменялись.
Попытки: 1. Проверена только классификация environment-переменной без вывода DSN → `TEST_DATABASE_URL_UNSET`.
Варианты:
  1. Предоставить в новой implementation-сессии `TEST_DATABASE_URL` для выделенной БД `*_test` и продолжить task-2.1 с повторной инициализации — все обязательные validations смогут реально выполниться.
  2. Изменить plan validation через этап 07 — это нормативная дельта и ослабит утверждённый verification contract.
Рекомендую: вариант 1

ПРОДОЛЖАЙ С: безопасно заданной `TEST_DATABASE_URL` на выделенную БД `*_test` / ОТМЕНИТЬ ЗАДАЧУ

Решение: RESOLVED — пользователь предоставил выделенную test DB, доступность и суффикс `_test` подтверждены без сохранения DSN.

## Разрешённый блокер

# БЛОКЕР: task-2.1 (t-63)
Тип: SCOPE_OR_ARTIFACT
Суть: Обязательные VAL-2.1-033/034 не могут получить PASS из-за двух pre-existing baseline failures в paths вне ответственности task-2.1.
Детали: `cmd/strategy_comparison_tests/filtered_trend_v1/main_test.go` ожидает legacy execID `BACKTEST-FILTERED-TREND-001`, тогда как существующая user-дельта `main.go` задаёт UUID; `cmd/trading_robot_deprecated/main.go` вызывает `RealtimePriceCandleProvider.Run` по устаревшей сигнатуре. Первый test path и deprecated command path не перечислены как task-2.1 artifacts; изменение их поведения нарушит artifact gate и перепишет независимый user WIP.
Попытки: 1. Выполнена точная VAL-2.1-034 → внутренние task packages PASS, обнаружены position fixture mismatch и baseline execID failure. 2. Position fixture исправлена в прежнем scope, VAL-2.1-034 повторена → все task packages PASS, остался тот же baseline execID failure; отдельная VAL-2.1-033 также подтвердила deprecated compile failure.
Варианты:
  1. Через этап 07 добавить оба paths в task-2.1 artifacts и определить ожидаемые исправления — обязательные regression/compile можно будет довести до PASS без нарушения истории.
  2. Сначала отдельно завершить/исправить пользовательский WIP в этих paths, затем продолжить task-2.1 с повтором VAL-2.1-033/034/035/036 — t-63 сохранит исходный scope.
Рекомендую: вариант 2

ПРОДОЛЖАЙ С: исправленным baseline для `cmd/strategy_comparison_tests/filtered_trend_v1/main_test.go` и `cmd/trading_robot_deprecated/main.go` / ОТМЕНИТЬ ЗАДАЧУ

Решение: RESOLVED — пользователь явно разрешил устранить blocker и продолжить; compatibility fixes выполнены, обе обязательные команды повторены с PASS. История первоначального scope refusal сохранена.

- [2026-10-02] Plan revision 2 одобрена командой «продолжай» после показа E-пакета: добавлена phase-6 и tasks-6.1…6.5 для FIX-001…013 / FVER-003…013. Статусы новых entities NOT_STARTED; tasks/phases 1–5 и checkpoints не изменены. Execution не начат; ждёт отдельную команду.
- [2026-10-02] Пользователь дал отдельную команду начать execution phase-6; plan lineage 2/3/3/7/5 совпал, phase-5 COMPLETE, task-6.1 начал preflight. VAL-6.1-001 заблокирована до любых production-artifact изменений: TEST_DATABASE_URL отсутствует, поэтому невозможно подтвердить обязательную выделенную *_test БД. `task-6.1`, phase-6 и общий статус → BLOCKED; остальные tasks не начаты.
- [2026-10-02] Блокер среды task-6.1 RESOLVED: пользователь задал локальный `shares_analyzer_test`; DB name и `transaction_read_only=on` проверены. Тесты используют `internal/testdb.URL(t)` и создают/удаляют отдельные временные БД с суффиксом `_test`.
- [2026-10-02] task-6.1 COMPLETE. D1 preflight теперь проверяет существующие связи order/trade с robot, position и run до снятия legacy FK; конфликты position/run дают транзакционный отказ, отсутствующие trade parents остаются допустимыми. D3 сначала валидирует owners/1:1 всей E-группы, агрегирует доказанный O отдельно от выбора primary payload и сохраняет unknown raw без typed alias. VAL-6.1-001 PASS (точная plan-команда; все выбранные AC-тесты реально запускались); дополнительные migration fixtures PASS для четырёх D1 конфликтов, полного rollback, orphan control, двух временных порядков `(O,E)+(E,E)`, source UUID/payload conservation, owner/alias refusal и unknown marker. VAL-6.1-002 PASS (static сверка D1/D3, fixtures, CON-DATA-004/006/007/008/013 и rollout). `git diff --check` и whitespace inventory чисты. Artifacts: две t-63 migrations, `internal/store/account_identity_migration_test.go`, `docs/robot/account-identity-rollout.md`. Coverage: AC-DATA-001/002/003/017, AC-COMP-003, AC-DOC-001; CON-DATA-001/002/004/006/007/008, CON-COMP-001, CON-DOC-001, CON-TEST-001/003. task-6.2 доступна; phase-6 и общий статус остаются IN_PROGRESS.
- [2026-10-02] Development feedback task-6.1 сохранён: ранние test-harness запуски нашли ошибочные legacy column assumptions, непереданный backfilled account в D3 fixtures, SQL тип `uuid`/`varchar` и nullable unknown assertions; исправления оставались в четырёх task artifacts. Первый Go run также был остановлен sandbox cache до тестов; финальные preconditions/VAL запускались с отдельным GOCACHE. Первый статический matcher использовал неверные literal needles; исправлена только проверочная процедура. Финальные обязательные VAL имеют PASS; ни один из этих промежуточных результатов не скрывается.
- [2026-10-02] task-6.2 → IN_PROGRESS после COMPLETE dependency task-6.1. Перед изменениями проверены все семь task artifacts и их текущие dirty/untracked baseline; user WIP не очищается. Инструкции core/code-style, core/testing, domain/store, domain/order-management загружены.
- [2026-10-02] task-6.2 COMPLETE. `VAL-6.2-001` PASS: полный `^TestT63_` integration-набор на `shares_analyzer_test`; точные orphan replay no-op, изменённый/новый orphan отказ, conflicts без перезаписи, внешний `WithTx` rollback/commit и оба deterministic interleaving доказаны. `VAL-6.2-002` PASS: race-набор AC-CONC-005/006/007/008/010. Дополнительно полный `go test -count=1 ./internal/store` PASS. `VAL-6.2-003` PASS: CreateOrderRef, RecordEvidence, InsertOutcome берут полный набор предъявленных typed keys до parent locks; единый порядок robot → run → position → identity/payload/trade соблюдается; вложенный writer не добавляет новый key/lower tier; входной WithTx остаётся владельцем commit/rollback. `git diff --check` PASS. TEST_DATABASE_URL подхватывается login zsh из пользовательского профиля; значение не сохранено в status/evidence. Artifacts: account_scope.go, finam_trade.go, order_identity_store.go, order_identity_store_test.go, order_store.go, account_identity_integration_test.go, docs/robot/store.md. Покрытие — по plan task-6.2; phase-6 остаётся IN_PROGRESS, task-6.3 следующая.
- [2026-10-02] task-6.3 → IN_PROGRESS после COMPLETE dependency task-6.2. Загружены только skills_to_load task-6.3; далее до правок проверяются разрешённые artifacts, их текущий dirty baseline, constraints §17 и callers/fixtures.
- [2026-10-02] Уточнение маршрута для blocker task-6.3: execution phase-6 уже началась и tasks 6.1–6.2 завершены, поэтому по task_flow §3.2 и `.claude/promts/07-fixes-and-updates.md` исправление plan/process defect идёт через stage 07 и revisioned follow-up, не прямым возвратом в stage 04. Остальная оценка caller gap пока открыта; production artifacts не изменялись.

## Блокер

# БЛОКЕР: task-6.1 (t-63)
Тип: СРЕДА
Суть: Обязательную D1/D3 migration validation нельзя выполнить без выделенной тестовой БД.
Детали: VAL-6.1-001 требует до подключения подтвердить `TEST_DATABASE_URL` guard и суффикс `*_test`; безопасная проверка окружения вернула `TEST_DATABASE_URL_UNSET`. Миграции, тесты и runbook не изменялись.
Попытки: 1. Проверено только наличие переменной и классификация suffix без чтения/вывода DSN → `TEST_DATABASE_URL_UNSET`.
Варианты:
  1. Предоставить переменную `TEST_DATABASE_URL` в среде с отдельной БД `*_test`, затем продолжить task-6.1.
  2. Пересмотреть обязательную validation через этап 07; это меняет утверждённый verification contract.
Рекомендую: вариант 1

ПРОДОЛЖАЙ С: доступной `TEST_DATABASE_URL` для выделенной `*_test` БД / ОТМЕНИТЬ ЗАДАЧУ

Решение: RESOLVED — пользователь предоставил локальный `shares_analyzer_test`; `current_database()` подтвердил это имя, а `BEGIN READ ONLY` показал `transaction_read_only=on`. DSN не сохранён в status/evidence. task-6.1/phase-6/overall → IN_PROGRESS.

# БЛОКЕР: task-6.3 (t-63)
Тип: SCOPE_OR_ARTIFACT
Суть: Утверждённый artifact set не включает всех callers, которые требуется перевести на обязательный typed OrderRef.
Детали: CON-ARCH-002/VAL-6.3-003 требуют инвентаризировать MarkOpening/MarkOpen/MarkClosing/SetCloseOrderID/ClosePosition и не оставлять raw compatibility bypass. Такие callers находятся в `internal/trading_robot/position/book.go`, `book_recovery.go` и `order_apply.go`, которых нет среди artifacts task-6.3. Изменение этих файлов сейчас нарушит Artifact gate; сохранение raw fallback не пройдет expected oracle.
Попытки: 1. Инвентаризация всех прямых вызовов и сравнение с task-6.3 artifacts → выявлены отсутствующие caller paths; task-6.3 production code не изменялся.
Варианты:
  1. Пересмотреть decomposition по этапу 04 и включить callers в атомарную typed API task — полный compileable переход, больший task scope.
  2. Перенести typed API transition в task после `book_recovery.go`/`order_apply.go` consumers — сохраняет файлы в их нынешних tasks, но требует перестановки dependencies/validation.
Рекомендую: вариант 1.

ПРОДОЛЖАЙ С: утверждённой корректировки decomposition через этап 07 / ОТМЕНИТЬ ЗАДАЧУ

## Утверждённый переход r3 — 2026-10-03

- История BLOCKED task-6.3 и её validation attempts сохранена; CANCELLED — tombstone,
  не успешное завершение. Пользователь «продолжай» после вопроса об утверждении r3 явно одобрил замену на task-7.1.
- task-7.1 NOT_STARTED; artifacts/AC/CON/validation определены phase-7 plan r3.
- phase-6 остаётся BLOCKED до COMPLETE task-7.1 и APPROVED checkpoint phase-7.
  После команды продолжения phase-6/task-6.4 переводятся в IN_PROGRESS; task-6.5 следует за 6.4.
- Все прежние checkpoints APPROVED и tasks COMPLETE сохраняются; FVER не изменяются.
- Execution требует отдельной команды. Approval E зафиксирован; реализация task-7.1 ещё не начата.

- [2026-10-03] Команда пользователя «продолжай» после представления plan r3: approval E зафиксирован; plan/input revisions 3/3/3/8/7. task-6.3 CANCELLED tombstone; phase-7/task-7.1 NOT_STARTED. Определение прежней задачи, attempts и checkpoint history сохранены. Execution не начат; следующий шаг — отдельная команда на phase-7 в новой сессии по execution_policy плана.


## Блокер phase-7 — 2026-10-03

- Пользователь дал отдельную команду «Продолжи t-63, выполни phase-7». Проверены plan r3 READY,
  status lineage 3/3/3/8/7, SHA-256 всех четырёх нормативных входов (совпадают с plan baseline),
  approvals checkpoints 1–5 и COMPLETE dependency task-6.2. Все 12 modify artifacts существуют.
- На preflight инвентаризированы прямые position transition callers; найден обязательный regression
  fixture вне artifacts task-7.1. task-7.1/phase-7/overall → BLOCKED до production-правок.
  История task-6.3 и approvals сохранена. VAL-7.1-001…006 и CP-phase-7-evidence: NOT_RUN;
  runtime tests, подключения к БД, миграции, live broker и generation не выполнялись.

# БЛОКЕР: task-7.1 (t-63)
Тип: SCOPE_OR_ARTIFACT
Суть: Обязательная VAL-7.1-005 включает успешный raw transition fixture без persisted close identity в файле, не разрешённом task-7.1.
Детали:
- `internal/trading_robot/position/trade_apply_db_test.go:98`, тест
  `TestDB_ApplyTrade_EntryBeforeOpenOrderID`, использует реальный `store.PositionStore`.
- Строки 130–132 создают `o-open` и `o-close` только в `fakeLocalOrders`; `addOrderFilled`
  (`helpers_test.go:469`) изменяет только in-memory map, не persisted identity.
- До `MarkClosing(..., "o-close", ...)` на строке 152 сохраняется только входной trade `o-open`.
  Его `TradeStore.InsertOutcome` создаёт evidence исключительно для входного O. Выходной trade
  приходит лишь на строке 159, после MarkClosing и ClosePosition. Setup очищает account identities.
- Поэтому реализованный по CON-ARCH-002/r8 guarded adapter обязан отказать на строке 152:
  persisted scoped OrderRef для `o-close` ещё отсутствует. Сейчас тест требует `NoError`.
  Это статически установленный конфликт fixture с новым контрактом, не результат запуска теста.
- Файл включён в artifacts последующей task-6.4, но отсутствует среди 12 artifacts task-7.1.
  VAL-7.1-005 требует весь position package без обязательных SKIP, а done_when требует green regressions.
  Самостоятельное создание identity адаптером запрещено FIX-014; скрытое добавление DB effects
  в общий fake/setup не исправляет ownership fixture и не является допустимым обходом Artifact gate.
Попытки: 1. Сопоставлены полный inventory прямых transition callers, fixture, реализация fake,
  trade persistence и task-7.1 artifact set → подтверждён отсутствующий path. Production code не менялся.
Варианты:
  1. Через этап 07 добавить `internal/trading_robot/position/trade_apply_db_test.go` в task-7.1
     с responsibility: persisted scoped close identity до transition; сохранить ранний входной
     trade и все PnL/price assertions. Согласовать последующий modify ownership task-6.4 и
     checkpoint artifact union — минимальная корректировка decomposition без ослабления guards.
  2. Через этап 07 пересмотреть последовательность phase-7/task-6.4 и package validation —
     более широкая корректировка dependencies и checkpoint, без разрешения SKIP или raw bypass.
Рекомендую: вариант 1.

ПРОДОЛЖАЙ С: утверждённой корректировкой artifact ownership через этап 07 / ОТМЕНИТЬ ЗАДАЧУ

- [2026-10-03] FIX-015 artifact blocker RESOLVED по постоянному разрешению task_flow §3.4 и команде «после внесения изменений продолжи задачу». Plan r4 записан: 13 artifacts, lineage 3/3/8/7, persisted close fixture включён; история blocker и прежние approvals сохранены. Task-7.1/phase-7/overall IN_PROGRESS. Validation ещё NOT_RUN.

## Phase-7 — evidence завершения task-7.1

Plan r4, inputs 3/3/8/7. Task-7.1 COMPLETE; phase-7 AWAITING_APPROVAL, overall AWAITING_CHECKPOINT_APPROVAL.

- VAL-7.1-001: PASS: 4/4 именованных AC store-теста реально выполнены: DATA_006/009/015, SEC_004. DATA015 доказывает E-only UUID, SQL NULL raw O и четыре audit transitions. Лог /tmp/t63-phase7-val001.log; команда с -v для evidence запуска.

- VAL-7.1-002: PASS: все четыре packages компилируются с обязательными typed interfaces; no tests to run ожидается только для этой compile-only проверки. /tmp/t63-phase7-val002.log.

- VAL-7.1-003: PASS: полный inventory callers/implementers /tmp/t63-phase7-callers.txt и inspection /tmp/t63-phase7-val003.log. Raw production callers book/recovery/order_apply идут только через guarded adapter. Direct успешные DB fixtures используют persisted refs; все implementers имеют typed methods. PnL/price/audit assertions сохранены.

- VAL-7.1-004: PASS: 4/4 обязательных теста, 96 tests/subcases без SKIP. Пять raw entrypoints: positive O и отказ missing/E-only/foreign-account/foreign-robot/foreign-position/unresolved/ambiguous, включая уже достигнутый статус. Проверены UUID/O/audit, отсутствие identity/alias effects, nil draft→opening, очистка обеих close refs и rollback внешнего WithTx. TEMP read-model negatives дополнительно сравнивают состояние внутри caller transaction до rollback. /tmp/t63-phase7-val004.log.

- VAL-7.1-005: PASS: 190 top-level tests (206 tests/subcases) executor/position без SKIP. TestT63Phase7ExecutorBoundary проверяет Place и PlaceRetry: scope/legacy дают ноль RPC, persistence cancellation/отсутствующие IDs/nil order после RPC дают Critical с одним RPC; повтор Place подавлен. TestDB_ApplyTrade_EntryBeforeOpenOrderID сохраняет early entry/late exit, persisted close owner, entry=100, exit=200, profit=500. /tmp/t63-phase7-val005.log.

- VAL-7.1-006: PASS: git diff --check по 13 artifacts, gofmt -l пуст. Session diff /tmp/t63-phase7.diff сравнивается с /tmp/t63-phase7-baseline.json; исходный dirty WIP сохранён. Дополнительных production paths нет. /tmp/t63-phase7-val006.log.

Дополнительная regression: 22 top-level store tests PASS, включая typed owner/alias controls и поздний close run. CP-phase-7-evidence PASS; checkpoint_phase-7.yaml создан.

Подготовительные compile/store/component/fixture runs прошли. Два ранних regression процесса пересекались по времени на test DB; финальное обязательное evidence получено последовательными прогонами. После усиления TEMP negative assertions VAL-7.1-004 повторена с PASS. Production DB/live/migrations/generation не выполнялись. Коммит/push не выполнялись. FVER не закрыты; task-6.4/6.5 не начинались.


## Approval phase-7 и передача task-6.4

- Пользователь «продолжи» после представления checkpoint phase-7 одобрил checkpoint и дал
  продолжение. Checkpoint phase-7 APPROVED, phase-7 COMPLETE, phase-6/overall IN_PROGRESS.
- Plan r4 и input lineage 3/3/8/7 повторно сверены; hashes всех четырёх normative inputs совпали.
  Task-7.1 COMPLETE; dependency task-6.4 выполнена. Task-6.4 остаётся NOT_STARTED: код и tests
  этой задачи ещё не менялись и не запускались. Task-6.5 NOT_STARTED.
- Handoff по high-context boundary AGENTS.md: task-6.4 имеет context_budget=high, 17 artifacts;
  после phase-7 и обновления flow текущий контекст насыщен. Это не blocker и не отзыв разрешения
  продолжить. Дополнительный approval для начала task-6.4 не требуется.
- Следующая сессия: инициализация по AGENTS.md; plan r4 → current status/checkpoints → REQ/AC/CON
  task-6.4 → skills_to_load. Реализовать task-6.4, затем task-6.5 по dependencies и выполнить
  обязательный checkpoint phase-6 (97 AC); FVER остаются OPEN до независимого 06.
- Сохранять persisted transition fixture FIX-015 из phase-7. Неучтённые необходимые тесты и
  минорные поправки исправлять самостоятельно по task_flow §3.4 с синхронизацией plan/status/docs,
  без нового artifact-blocker и отдельных A/B/C/E gates. Исходную dirty user work не откатывать.


## Task-6.4 — продолжение 2026-10-03

- Approval phase-7 и разрешение продолжать подтверждены. Plan r4 READY, lineage 3/3/8/7,
  hashes четырёх нормативных документов MATCH; checkpoints 1–5/7 APPROVED, 17 исходных artifacts существуют.
- Task-6.4 → IN_PROGRESS. Baseline 20 paths сохранена в `/tmp/t63-task64-baseline.json`.
- Самостоятельная минорная корректировка по task_flow §3.4: plan r5 добавляет последующее владение
  `internal/store/order_identity_store.go`, `internal/store/order_identity_store_test.go`,
  `docs/robot/store.md` и VAL-6.4-000. Эти paths уже разрешены constraints §17 и phase-6 union.
  KnownOrder пока не содержит обязательную nullable attribution при Payload=nil; reader не берёт
  max(payload fill, observed fill). Устраняется пропуск реализации однозначного CON-DATA-010.
  REQ/AC/CON, schema, write protocol и approvals неизменны; task-6.2/history не переписываются.
  Это отдельное последующее evidence текущей задачи, не повторное утверждение прежнего PASS.
- Skills: core/code-style, core/testing, domain/store, domain/trading-position,
  domain/trading-executor, domain/async-bus. Обязательные validations пока NOT_RUN.

### Частичное evidence и high-context handoff task-6.4

- VAL-6.4-000 PASS: `GOCACHE=/tmp/t63-go-cache go test -v -count=1 ./internal/store -run '^TestT63KnownOrderMetadata$'`.
  Все четыре subcases выполнены без SKIP: payloadless E-only metadata читается отдельным DB pool;
  неизвестные side/symbol/run остаются nil; decimal max проверен при observed 0.75 и 1.75
  относительно payload 1.25; независимый SQL reader подтверждает отсутствие fabricated payload
  и отсутствие переписывания исходного fill. Лог `/tmp/t63-task64-val000.log`.
- Дополнительная regression PASS: `go test -v -count=1 ./internal/store -run '^TestT63(IdentityMaterialization|_AC_(DATA_008|DATA_009|REC_002)_Store)$'`.
  Четыре именованных теста реально выполнены без SKIP. Лог `/tmp/t63-task64-store-regression.log`.
- Compile-only PASS: `go test -run '^$' ./internal/store ./internal/trading_robot/position ./internal/trading_robot/executor`.
  Здесь no tests to run ожидается и не является behavior evidence. Лог `/tmp/t63-task64-compile.log`.
- Фактическая session delta — только три добавленных artifacts; исходные 17 artifacts не изменялись.
  `/tmp/t63-task64-store-delta.diff` сравнен с сохранённой baseline; gofmt и whitespace inspection PASS,
  `git diff --check` PASS. Test DB получена из среды через существующие testdb.URL(t) helpers.
  Production DB/live/generation/commit/push не выполнялись; миграции этим продолжением не запускались.
- Plan r5 валиден, inputs 3/3/8/7 и нормативные hashes не менялись. Исторические approvals сохранены.
  VAL-6.4-001/002/003 NOT_RUN; task-6.4 IN_PROGRESS, task-6.5 NOT_STARTED. Checkpoint phase-6 ещё нет.
- Остановка по high-context boundary AGENTS.md после завершённой локальной поправки. Это не blocker
  и не запрос повторного approval. Полная инициализация с чтением всего плана/всех нормативных документов
  в этой сессии не завершена: крупные выводы были усечены; перед дальнейшими production-правками
  необходимо дочитать их порциями без усечения. В текущей сессии проверены task-6.4, релевантные CON/REQ,
  revision/hash lineage, статус/approval и skills; полный просмотр не заявляется.

Следующая сессия продолжает task-6.4, а не объявляет store-поправку её завершением:

1. Завершить инициализацию по AGENTS.md на plan r5/status; повторный approval phase-7 не нужен.
2. Мигрировать position consumers на обязательные typed lookup/list/evidence APIs и KnownOrder,
   включая nullable metadata/fill. Сейчас shared.go всё ещё имеет только payload GetOrdersByPositionID,
   а order/trade apply допускают comment fallback после lookup error и слишком ранний segment.
   Нужные неучтённые adapters/fakes добавлять по §3.4 до изменений с сохранением phase-7 fixture FIX-015.
3. Выполнить согласование всех источников до effects, canonical size/fill/recalc и локальные refusal/gates
   во всех recovery/facade путях. Trade refusal не должен вызывать fatal/PlaceRetry; post-RPC Critical сохранить.
4. Выполнить VAL-6.4-001/002/003 с реальными flow oracles; затем task-6.5 и checkpoint phase-6 по 97 AC.
   FVER остаются OPEN до независимого 06.

- [2026-10-03] Продолжение task-6.4: targeted tests PASS для AsyncBus identity refusal, post-RPC Critical control, persist fatal control и recovery refusal/independent position/replay counters. Это частичное evidence, VAL-6.4-001…003 остаются NOT_RUN.
- [2026-10-03] Plan r6 по task_flow §3.4: до кода добавлены пять adapters/helpers paths и последующее владение completeness guard. Scope и input revisions 3/3/8/7 прежние; baseline дополнительных paths сохранён в /tmp/t63-task64-extra-baseline.json. Task/phase/overall IN_PROGRESS; optional interface bypass устраняется атомарно.


## Продолжение task-6.4, plan r6 — частичный результат (2026-10-03)

- Approval checkpoint phase-7 и разрешение продолжать сохранены; новых approvals не выдумано.
- Typed lookup/list/evidence/completeness APIs обязательны в shared bindings; все consumers и benchmark fake компилируются атомарно. db_integration_test.go не потребовал новой дельты: существующий BindLocalOrders получил методы через OrderStore.
- Order/trade attribution согласует typed O/E, comment и persisted position до создания segment. Lookup outage возвращается, а не превращается в comment fallback. Несовместимые robot/position/side/symbol дают typed refusal; trade сохраняет symbol события.
- Новый trade создаёт segment только после TradeInserted; compatible replay не создаёт новый segment. Recovery считает только новые вставки; refusal одной позиции не прерывает независимую позицию и не вызывает fatal/retry.
- Facade классифицирует typed refusal до close retry и AsyncBus fatal; temporary pending снимается. Post-RPC Critical и инфраструктурный fatal policy сохранены.
- CheckLegacyPosition дополнен проверкой open/close identity refs без source parent. Это НЕ полный CON-DATA-013: per-source marker отсутствует в schema; identity marker не заявляется его заменой.

### Проверки и сохранённые неуспехи

1. Targeted AsyncBus/refusal/recovery/persist-fatal controls: PASS.
2. Первый DB guard запуск: FAIL — `pq: column o.legacy_identity_unresolved does not exist`. Лог `/tmp/t63-task64-guard.log`. Это реальный schema blocker, не скрыт и не объявлен устранённым.
3. Корректировка в пределах разрешённого scope: убрано обращение к несуществующему полю, сохранён ref-only guard; тесты `TestT63KnownOrderMetadata` и `TestT63LegacyPositionReferenceGuard` PASS (6 subcases), `/tmp/t63-task64-guard-retry.log`. Это частичное evidence, не замена полного source-marker oracle.
4. Targeted attribution первый запуск FAIL на прежних ожиданиях «conflict comment игнорируется» / «lookup outage разрешает fallback». Ожидания приведены к CON-DATA-007: typed conflict/no insert и propagated outage/no insert; сохранён положительный local attribution control. Лог `/tmp/t63-task64-attribution.log`.
5. VAL-6.4-001 command attempt 1 FAIL на прежнем `UnknownRobotIgnoredForForeignRobot` nil oracle; typed conflict теперь проверяется явно при сохранении no-segment/no-transition assertions. Attempt 2 `go test -count=1 ./internal/trading_robot/position ./internal/trading_robot/executor` PASS, `/tmp/t63-task64-components-retry.log`.
6. VAL-6.4-002 command с дополнительными flow tests: `go test -v -count=1 ./internal/trading_robot/position -run '(DB|Recovery|Identity|T63AttributionBeforeEffects|T63TradeReplayDoesNotCreateSegment)'` PASS, без SKIP. Реальные DB cases, включая FIX-015/EntryBeforeOpenOrderID/Recovery, выполнены; `/tmp/t63-task64-db-and-flows.log`.
7. Все consumers compile: `go test -run '^$' ./internal/trading_robot/... ./internal/di/...` PASS, `/tmp/t63-task64-interface-compile-final.log`. Compile-only не business evidence.
8. `git diff --check` по 25 current artifacts PASS; текущая дельта от начала task и от дополненного inventory сохранена `/tmp/t63-task64-partial.diff`. Исходные dirty/untracked изменения не откатывались; commit/push не выполнялись.
9. VAL-6.4-003 FAIL: полный closure FVER-003…006 не достигнут. Успешные команды 001/002 не означают полного AC oracle PASS; task не COMPLETE, checkpoint не создавался.

### Неоконченная работа после устранения schema blocker

- Per-source guard и его immutable/history защита по CON-DATA-013; тест source marker отдельно от identity marker, typed-candidate collision и write paths.
- Canonical recovery merge/dedup/fills, typed transition callers вместо оставшихся raw adapters, recalc/trade lens/sumOrderSize и close fill по account+identity.
- Completeness перед recalc и каждым снятием reconciled gate; markAllReconciled пока может открыть refused symbol. Текущий facade false marker — только частичная защита.
- Exact orphan replay через production book ещё не доказан: текущий parent lookup при отсутствии позиции возвращает ignored до InsertOutcome. Обычный compatible replay проверен, orphan closure не заявлен.
- Независимые complete AC oracles FVER-003…006; затем task-6.5 и checkpoint phase-6 по 97 AC. Этап 06/FVER closure остаётся независимым.

## БЛОКЕР: task-6.4 (t-63)

Тип: КОНФЛИКТ_СПЕКИ / SCOPE_OR_ARTIFACT

Суть: обязательного per-source marker `finam_orders.legacy_identity_unresolved` нет в D3 migration и тестовой schema, поэтому полный CON-DATA-013 guard реализовать в текущих artifacts без изменения схемы невозможно.

Детали: constraints r8 §CON-DATA-013 прямо требует marker и запрещает заменять его `identity.unresolved_legacy`. В `migrations/20261001000002_t63_broker_identity.sql` есть только identity `unresolved_legacy`; source column/immutable source guards отсутствуют. Реальный DB-запуск подтверждает undefined column. Completed task-6.1/history/checkpoints не переписывались. Task-6.4 не владеет migration artifact; §3.4 исключает schema changes из самостоятельных минорных поправок.

Попытки:
1. Guard по source marker + refs и DB test → FAIL, undefined column.
2. Сохранена работоспособная частичная проверка identity refs; DB/package regressions → PASS. Полный нормативный guard остаётся BLOCKED; подмена source marker identity flag не предлагается.

Варианты:
1. Correction route 07: оформить последующее владение D3 migration/DB fixtures/guard writers, определить применение для уже существующей тестовой schema, добавить per-source marker и immutable/history guards; проверить source conservation/rollback/unknown collision на изолированных *_test. Сохранить r8 смысл, completed history и запрет production writes. После утверждённого correction plan продолжить task-6.4.
2. Остановить реализацию до отдельного исправления schema dependency; текущие частичные изменения и evidence сохраняются.

Рекомендую: вариант 1.

ПРОДОЛЖАЙ С: вариант 1 (correction route 07 для недостающего schema marker) / ОТМЕНИТЬ ЗАДАЧУ

- [2026-10-03] task-6.4, phase-6 и overall → BLOCKED по указанному schema conflict. Task-6.5 не начиналась; checkpoint phase-6 отсутствует.


## Approval correction plan r7

- Пользователь «подтверждаю» одобрил точный delta E из fixes-and-updates.md §20.3–20.4.
- Plan revision 7 записана; input lineage 3/3/8/7 неизменна, normative hashes совпадают.
- Phase-8/task-8.1 добавлены как NOT_STARTED; общий status IN_PROGRESS. FIX-016 PLANNED.
- Dependencies task-6.1/6.2/7.1 COMPLETE, phase-7 checkpoint APPROVED. Сначала phase-8; task-6.4 и phase-6 остаются BLOCKED до реализации и approval checkpoint phase-8. История blocker не удалена.
- Execution ещё не начинался; VAL-8.1-001…006 NOT_RUN, checkpoint phase-8 не создавался. По 07 §6.5 требуется отдельная команда пользователя на execution.
- После approval checkpoint phase-8 и продолжения: task-6.4 → task-6.5 → checkpoint phase-6 по 97 AC. FVER closure остаётся независимым этапом 06.

- [2026-10-03] Пользователь «продолжай» разрешил execution plan r7. Dependencies и семь artifacts/baseline проверены; phase-8/task-8.1 → IN_PROGRESS, FIX-016 IN_PROGRESS. Skills core/code-style, core/testing, domain/store прочитаны; context_budget high объявлен.

- [2026-10-03] VAL-8.1-001 PASS (4 historical writer/NULL/empty subcases). VAL-8.1-002 attempt 1 FAIL после PASS всех десяти guard subcases: positive control пытался Scan NUMERIC 2.000000 в int. Поправка 1: decimal.Decimal и точное Equal, oracle не изменён; лог /tmp/t63-val812.log сохранён.

- [2026-10-03] VAL-8.1-002 retry 1 PASS. VAL-8.1-003 attempt 1 FAIL: historical finam_orders.position_id TEXT и finam_positions.id UUID не допускают общий тип SQL-параметра. Поправка 1: отдельный nullable UUID для persisted-ref lookup; исходный text guard сохранён, indexes без cast колонок. Лог /tmp/t63-val813.log сохранён.


## Результат task-8.1 и checkpoint phase-8

- [2026-10-03] VAL-8.1-003 retry 1 PASS. VAL-8.1-004/005 PASS: TestSourceMarkerRegressionSuite создал свежую task-owned *_test через testdb helper, применил полную migration chain и выполнил точные дочерние команды плана. В финальном log 418 PASS entries (включая subtests/runner), без SKIP; это не счётчик AC coverage.
- [2026-10-03] При static review усилена VAL-8.1-001 fixture: раздельные исходные broker O/E воспроизводят historic 41f7a98:orderIDOf, подтверждают одинаковый persisted raw X; добавлен отдельный E-only positive control без соседнего O. Targeted повтор PASS, /tmp/t63-val811-final.log. Production после успешных 004/005 не менялась; повтор broad suite не нужен.
- [2026-10-03] VAL-8.1-006 и CP-phase-8-source-guard PASS: семь changed artifacts соответствуют plan union, task-6.4 baseline сохранён, git diff --check чист, нормативные hashes прежние. Финальный delta: /tmp/t63-task81-final.diff. Tests не обращались к production; общая test DB не мигрировалась и не пересоздавалась.
- [2026-10-03] task-8.1 COMPLETE; FIX-016 IMPLEMENTED, не VERIFIED. Создан checkpoint_phase-8.yaml AWAITING_APPROVAL; phase-8 AWAITING_APPROVAL, overall AWAITING_CHECKPOINT_APPROVAL. Первичные FAIL 002/003 и их исправления сохранены в status/checkpoint.
- Schema blocker task-6.4 устранён реализацией на свежей schema; его история сохранена. Task-6.4 остаётся BLOCKED процедурно до approval checkpoint phase-8. После approval и продолжения: phase-8 COMPLETE → phase-6/task-6.4 IN_PROGRESS; canonical recovery/gates/orphan-flow gaps из предыдущего handoff остаются актуальны.
- Для следующих DB validations task-6.4 использовать свежую disposable schema с исправленной D3, а не уже существующую общую test DB без marker. Full AC-REC-008/ERR-014 gates и phase-6 checkpoint по 97 AC ещё не завершены; FVER остаются независимому этапу 06.

- [2026-10-03] Пользователь командой «продолжай» одобрил checkpoint phase-8 и разрешил продолжение. Checkpoint → APPROVED, phase-8 → COMPLETE; phase-6 и task-6.4 → IN_PROGRESS. История blocker task-6.4 и частичное evidence сохранены; продолжается работа только в task-6.4 scope.
- [2026-10-03] Plan r8 по task_flow §3.4 до правок test fixtures: task-6.4 inventory включает пять дополнительных component fixtures для canonical `OrderRef` и recovery lookup error oracle. Baseline исходных user changes сохранён; normative inputs 3/3/8/7 неизменны.
- [2026-10-03] Typed transition changes: все production position order-state/recovery callers используют обязательный `OrderRef`; raw OrderID fallback удалён. `ListKnownOrders` теперь питает recovery и decimal fill checks даже при `Payload=nil`; trade classification предпочитает identity UUID, с legacy O fallback только при отсутствии обеих identity refs. Exact orphan replay распознаётся PositionBook до missing-parent path; account-wide и symbol reconciliation проверяют completeness каждой active position.
- [2026-10-03] VAL-6.4 component/store suite: начальная попытка FAIL из-за test fixtures без canonical OrderRef и local KnownOrder без ID; вторая disposable run выявила дополнительные fixtures без symbol attribution. Исправлены только fake metadata/oracles, без ослабления source guard. Корректирующая попытка 2: `TestSourceMarkerRegressionSuite` PASS на новой созданной/удалённой `*_test` БД; D3/store `^TestT63` и полный position/executor suite прошли без SKIP. Лог `/tmp/t63-task64-source-marker-suite-retry2.log`.
- [2026-10-03] Targeted position oracles PASS: per-position gate keeps unresolved A closed while independent B reconciles; payloadless E-only recovery persists canonical ref and decimal 1.25/0.75 fills; production-book exact orphan replay is no-op before segment creation; attribution refusal tests pass.
- [2026-10-03] VAL-6.4-003 PASS в пределах task-6.4 AC/CON и FVER-003…006 closure predicates: `TestT63AttributionBeforeEffects` достигает конфликт/lookup outage/second alias/wrong symbol и проверяет отказ до segment/trade/transition/fill/alias effects; `TestT63TradeReplayDoesNotCreateSegment` проверяет один persisted fact и отсутствие нового segment на exact replay; `TestRecovery_IdentityRefusalContinuesIndependentPosition` проверяет отсутствие retry/critical/fatal, обработку B и counters после refusal A; `TestReconcileFromOrders_KeepsOnlyIncompletePositionGated` держит A закрытой и пропускает B; payloadless KnownOrder/replay oracles проверяют canonical refs, decimal fills и orphan no-op. Десять старых AC-имен, делегировавших только в OrderRef value-object helper, сняты; primitive control оставлен под `TestOrderRefPrimitiveContract`. Это не закрывает общий FVER-003: closure всех 97 AC и независимая приёмка остаются этапу 06.
- [2026-10-03] После снятия ложных AC aliases VAL-6.4-001 повторена через `TestSourceMarkerRegressionSuite`: disposable *_test, полная migration chain, D3/store `^TestT63` и полный position/executor suite PASS без SKIP. Прямой запуск на общей *_test schema сохранён как FAIL (нет актуального D3 source marker и несовместимые старые fixture assumptions); общую схему не мигрировали и не чистили. `git diff --check`, gofmt inventory task artifacts и trailing-whitespace inspection PASS. Task-6.4 COMPLETE; task-6.5 — следующая по dependency.
- [2026-10-03] Task-6.5 preflight: dependency task-6.4 COMPLETE; все 10 modify artifacts существуют. Normative hashes совпадают с plan r8: requirements 51ae7676…, AC 2f44722c…, CON 3368b7d2…, verification ed465559…. Текущий fingerprint artifacts сохранён в сессионных заметках перед правками; user WIP не откатывать. Task-6.5 → IN_PROGRESS; загружены core/code-style, core/testing, domain/robot-supervisor.
- [2026-10-03] Самостоятельная синхронизация по task_flow §3.4, plan r9: `ReadDir`/diagnostics tests и disposable DB harness закреплены в task-6.5 inventory; общий DI builder использует явный dependency bundle/AccountID, production factory владеет cleanup при ошибке. VAL-6.5-001 направлена на harness, который создаёт свежую *_test schema и запускает store затем DI/cmd component suites без SKIP. Normative lineage и hashes 3/3/8/7 прежние. Кодовые изменения начались до записи этой supplementary delta; отклонение от требуемого порядка сохранено явно, последующие правки выполняются только после синхронизации plan/status.
- [2026-10-03] Продолжение task-6.5: disposable harness завершён PASS (store и DI/cmd `^TestT63`, без SKIP); loader targeted tests PASS; compile-only VAL-6.5-002 PASS с изолированным GOCACHE; VAL-6.5-003 PASS — все 10 YAML разобраны, каждый содержит строковые `account_id`/`name`; `gofmt -d` и task-artifact `git diff --check` PASS. VAL-6.5-001 оставлена FAIL: компонентные suite доказывают ReadDir/diagnostics и loader error до container build, но не доказывают expected production-path failure cleanup, а AC-COMP-005 responsibility просит две offline `BuildRobotProcess` assemblies с fake feeds. Shared *_test DB не менялась. Task-6.5 остаётся IN_PROGRESS до corrective attempt в прежнем scope.
- [2026-10-03] VAL-6.5-001 attempt 1 сохранила FAIL: fake assembly не провязала обязательный `StopCancel` перед `Start`. Исправлена только fixture в пределах текущего artifact; повторный disposable harness PASS. Добавлены две production `BuildRobotProcessWithDependencies` assemblies на общей свежей `*_test` DB, persisted account facts с повторяющимся именем, независимые `/metrics` labels, trade/account loss readiness callbacks, order-loss reconciliation callback и order/trade/account start-failure cleanup checks. Весь store и DI/cmd `^TestT63` suite прошёл без SKIP; DB автоматически удалена harness-ом. VAL-6.5-001 PASS.
- [2026-10-03] `docs/robot/architecture.md` описывает production/offline dependency assembly и заменяемые внешние adapters. VAL-6.5-002/003 остаются PASS; task-6.5 COMPLETE. Начаты обязательные CP-phase-6 validations; checkpoint ещё не создан.
- [2026-10-03] CP-phase-6 static AC reconciliation PASS: 97 unique active AC совпали с checkpoint inventory; все 97 ссылаются на существующие validation definitions, 37 unique validations с expected oracle и без dangling IDs; correction inventory содержит 50 существующих modify paths. CP-phase-6 store PASS (24.959s), components PASS (6 packages), concurrency race PASS (1.898s), artifacts/lineage PASS. `checkpoint_phase-6.yaml` создан со статусом AWAITING_APPROVAL; общий статус → AWAITING_CHECKPOINT_APPROVAL. FVER implementation closure зафиксирована, независимые FVER статусы остаются OPEN для нового этапа 06.
- [2026-10-03] Пользовательское «продолжай» и уточнение «это аналог» принято как approval checkpoint phase-6. Checkpoint → APPROVED, phase-6 → COMPLETE; все implementation phases/tasks завершены (task-6.3 остаётся CANCELLED tombstone, заменена task-7.1). Overall → IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION. FVER остаются OPEN до независимого этапа 06; требуется новая reviewer-сессия.


## Дополняющая синхронизация validation r10 — FVER-014

- [2026-10-03] После final-verification r3 пользователь поручил «продолжай». Применено постоянное исключение task_flow §3.4: документационная единица, без нового FIX/phase и без изменения production/tests.
- Plan r10 добавляет validation_updates_r10, active coverage десяти AC ссылается на VAL-R10-001/002. Исторические VAL-3.1-001/008 и все completed task definitions/checkpoints сохранены. Registry rule явно различает historical definitions и current execution.
- REQ/AC/CON/VER 3/3/8/7 и hashes неизменны. Нормативные preconditions/expected каждого case перенесены дословно; существующие тесты дают частичное evidence, coverage_limit и oracle_result=NOT_VERIFIED не позволяют засчитать слабый сценарий как PASS.
- Supplementary unit IN_PROGRESS; проверки новых exact commands и целостности registry пока NOT_RUN. Общий implementation status остаётся историческим IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION; актуальная приёмка заблокирована verdict r3.

- [2026-10-03] Дополняющая documentation-only единица r10 COMPLETE. Static registry check PASS: 97 AC, все active IDs разрешаются, десять case replacements существуют; исторические phases/tasks и исходные expected/preconditions сохранены дословно. Нормативные hashes прежние.
- Exact VAL-R10-001: command execution PASS, 12/12 test functions; VAL-R10-002: command execution PASS, 5/5. SKIP/no tests to run нет. Logs: `/tmp/t63-val-r10-001.log`, `/tmp/t63-val-r10-002.log`; SHA-256 и детали в plan.validation_updates_r10.evidence.
- Устранена причина dangling references в текущем registry. **Полное условие FVER-014 и все semantic AC oracles не объявлены выполненными:** по case coverage_limit остаются gaps независимой проверки/FVER-003. Замена ссылок не восстанавливает прежний ложный PASS. Final-verification r3 и findings не редактировались.
- Следующая работа: независимая проверка полных outcomes десяти AC и FVER-003…013 по актуальному registry r10; при недостатке tests — необходимые усиления по §3.4 без ослабления oracles. Исторические checkpoints не переписывать, новую phase только ради ссылок не создавать.


## Correction plan r11: добавленная фаза

APPROVED: пользователь «продолжай» после предъявления полного T63-PLAN-R11 (2026-10-03).
Результат r4 ТРЕБУЕТ ДОРАБОТКИ сохранён; семь OPEN sources исправляются phase-9.
Все прежние phase/task states, tombstone task-6.3 и checkpoint approvals остаются историей.
Нормативная lineage 3/3/8/7, D reuse r7. Tasks 9.1–9.7 NOT_STARTED, overall IN_PROGRESS;
execution и checkpoint_phase-9 ещё не выполнялись. Следующая работа — task-9.1 по 05/AGENTS
после отдельной команды execution; approval R22 и plan approval не заменяют её.


## Execution plan r11 — начало

- [2026-10-03] Пользователь «начинай» после approval T63-PLAN-R11 разрешил execution всех оставшихся tasks/phases r11 (phase-9, task-9.1…9.7). Начата task-9.1; зависимости COMPLETE/APPROVED, based_on 3/3/8/7 и нормативные SHA-256 совпадают. Checkpoint/независимая приёмка сохраняются по протоколу; новые полномочия DB/live/commit не добавлены.
- Task-9.1 high-context: текущая работа начинается с canonical legacy regression; baseline десяти artifacts сохранён в `/tmp/t63-task91-baseline`. Dirty user work не откатывается. Все runtime validations пока NOT_RUN.

## Task-9.1 — canonical replay, execution evidence

- [2026-10-04] VAL-9.1-001: baseline десяти artifacts сохранён до edits. Реальная pre-D1 fixture E/E → D1/D3 → RecordEvidence(O,E) → CreateOrderRef(O,E) воспроизвела FVER-005: `content conflict for legacy order` (`/tmp/t63-task91-repro-before2.log`). Исправление отделило source aliases от owners/content; canonical repeat идёт через обычные parent/completeness guards. Exact source replay возвращает исходный payload UUID. История r4 и FVER statuses не изменялись.
- Дополнительный достигающий regression: historical `position_id=''` давал ошибочный conflict при точном replay (`/tmp/t63-task91-store2.log`). Исправлено сравнение пустой/NULL ссылки в публичном string-контракте без UPDATE source. Canonical non-source repeat без обязательных родителей запрещён; отдельный negative case проверяет это.
- Сохранены fixture FAIL и их причины: неоднозначный тип SQL-параметра raw/exec, `*string` status и имя enum outcome; ожидание payload от metadata-only LookupKnownOrder; сравнение новых D3 marker columns с pre-D3 source snapshot; незаписанный исходный comment orphan; ожидание recalc открытой позиции; пустой run_id в запросе Executor. Исправления tests сохраняют исходные oracles. Runtime не менялся ради этих fixture ошибок.
- VAL-9.1-005 PASS: parser требует Run+Pass каждого named target, отвергает отсутствие subcase, SKIP/FAIL, пустой/malformed JSON и один package exit. Log `/tmp/t63-task91-dispatcher-final2.log`. Первичный запуск блокировался sandbox Go cache; повтор не изменял смысл validation.
- VAL-9.1-004 PASS: `/tmp/t63-task91-regression1.log`, `TestSourceMarkerRegressionSuite`, 100.42s, store `^TestT63` и полные position/executor suites, без SKIP. Disposable schema мигрировалась и удалялась test helper. После этого production не менялся; дополнительные assertions по scoped source reads, соседнему valid parent, wrong-parent negatives и fresh recalc перепроверяются точным dispatcher.
- VAL-9.1-002 initial PASS: `/tmp/t63-task91-dispatcher-suite1.log`, восемь assigned AC и все 16 layer targets прошли named Run/Pass проверки. Последующий semantic review усилил assertions, поэтому окончательный result ожидает повторного dispatcher; один успешный exit не заменяет ledger ниже.

### Semantic ledger task-9.1 (исходные AC r3 и supplementary expected r11)

| AC / target subtest | Fixture → production path → обязательные наблюдения |
|---|---|
| DATA-002 / MigrationContracts | Допустимая старая schema: NULL robot/run и empty/dangling position у order; missing robot/position, NULL/dangling run, NULL/empty/dangling order у trade. Реальная migration chain; JSON-сравнение всех исходных столбцов с обратным отображением source O/E; ноль fabricated parents; account=1993176, legacy marker; scoped reads A и отсутствие B. Новые marker/identity columns исключены только из сравнения старых столбцов. |
| DATA-015 / LegacyStore + LegacyRecovery + TypedPlacement | Contract fixture Д1/Д2: receive date не заменяет transact_at; repeat сохраняет один fact. Разные account и namespaces O/E независимы, proved O=E разрешена, второй E даёт conflict без изменения snapshot. Реальный Executor→store→HandleExecutionResult сохраняет E-only result/source/position ref с неизвестным O; fresh book stream(O,E) дополняет ту же identity/payload. Источник контракта — DEC-008 (подтверждение пользователя), не заявление о внешнем наблюдении брокера. |
| REC-007 / LegacyStore + LegacyRecovery | Настоящий pre-D1 raw=E/exec=E, валидные родители; stream(O,E) с comment/без comment; новая DB-backed книга принимает O-only trade без comment. Source UUID/все source поля прежние, identity/position ref прежние, один trade с canonical UUID и entryQty=1.25. Повтор в ещё одной книге не создаёт segment; canonical Create возвращает тот же payload UUID, полный snapshot неизменен. |
| REC-002 / LegacyStore + LegacyRecovery | Stream по доказанной UUID-метке durably пишет identity без payload; независимый reader подтверждает attribution, отсутствие order row/вымышленных quantity/status. Новый store materializes поздний placement(E), lookup O/E видит один payload, source O=NULL/E сохранён, повтор no-op. Новая книга принимает O-only trade; ещё одна книга не применяет replay повторно. |
| REC-004 / LegacyStore + LegacyRecovery | Реально мигрированные orphan order/trade читаются без JOIN-родителя; точный store replay сохраняет полный snapshot и недоступен B. Book orphan replay достигает store арбитра, не создаёт segment/parents/fill; закрытый и открытый gates независимого сегмента остаются прежними. |
| REC-005 / LegacyStore + LegacyRecovery | По одному меняются owner/run/position/symbol/side/quantity/fill/status/time/alias у order и owner/run/position/symbol/side/size/price/order/time у trade. Typed content refusal и неизменный полный snapshot после каждого вызова. Существующий валидный соседний fact не разрешает enrichment orphan. Book changed-price replay отклоняется без segment/gate/persistence effects. |
| REC-006 / LegacyStore + LegacyRecovery | Новые O/E/T с входным LegacySource=true и missing/wrong existing robot/run/position отклоняются без нового fact/alias/parent. Валидные order/trade тем же writer вставляются с persisted legacy_source=false. Book new orphan не создаёт fact/segment и не меняет gates. |
| COMP-004 / LegacyStore + LegacyRecovery | Decimal fill 1.25→1.5→old 1.25 остаётся 1.5. Canonical entry/exit trades, UUID comments, persisted и fresh recalc: entry VWAP=102, exit=122, profit=30, slippage=2/2; entry/exit qty=1.5, unclassified=0. Canonical UUID даёт ту же классификацию при отображении доказанного E alias. Replay новой книгой сохраняет snapshot, segment не создаётся. Formula/strategy/lease/retry и int64 DTO не изменены. |

- VAL-9.1-003 static preflight: task delta сохранён в `/tmp/t63-task91-final.diff`; изменены 7 из 10 owned artifacts (3 вспомогательных test paths не потребовали edits). Нормативные hashes 3/3/8/7 совпадают; task `git diff --check` PASS. Финальный ledger/result и task COMPLETE — только после последнего dispatcher.

- [2026-10-04] Финальный VAL-9.1-002 PASS (`/tmp/t63-task91-dispatcher-suite-final.log`, 79.96s): все восемь AC / 16 targets реально выполнены, без SKIP/no tests. Дополнительные assertions PASS. VAL-9.1-001/002/003/004/005 PASS; task-9.1 COMPLETE. Это implementation evidence; final-verification r4 и OPEN findings сохранены.
- [2026-10-04] Task-9.2 IN_PROGRESS по существующему execution approval. Dependency task-9.1 COMPLETE, 10 owned artifacts сохранены в `/tmp/t63-task92-baseline`, lineage неизменна. High context: цель — один run-provenance контракт; сначала достигающий DB-backed reproducer без production edits.


## Task-9.2 — run provenance, execution evidence

- [2026-10-04] VAL-9.2-001 PASS: baseline десяти artifacts `/tmp/t63-task92-baseline`; воспроизведён FVER-015 до production correction (`/tmp/t63-task92-repro-before.log`). Live order/trade R2 при P.run=R1 дают attribution conflict; unknown live/recovery ошибочно получает R1. Known recovery отдельно проходил до исправления — сохранено как PASS control, не выдаётся за baseline FAIL.
- Resolver теперь несёт nullable `KnownOrder.RunID` как происхождение факта. `ApplyOrderState.RecordEvidence` и обе ветки trade persistence передают именно его. Equality с `p.RunID` снята; parent/account/robot guards store остаются. `orderRefForPosition` без known metadata сохраняет NULL run; source UUID-метка и текущий segment не используются для угадывания run. P.run не переписывается, schema/run-manager/lease policy не менялись.
- VAL-9.2-002 PASS: `/tmp/t63-task92-dispatcher1.log`, 7.92s; оба assigned named targets AC-DATA-007 исполнены. Direct store создаёт позицию со старым ненулевым R1 после запуска R2, принимает close order/trade с R2, свежий reader видит исходные refs/run. Foreign run другого robot того же account и другого account — ErrOwnerMismatch, полный snapshot прежний. DB-backed component: live_order, live_trade, recovery_known, recovery_unknown, live_unknown, live_trade_unknown, live_nil_run. Подтверждённый run остаётся R2, P остаётся R1; неизвестный/NULL run не обогащается. Новая книга replay trade не создаёт segment/effects; public RestorePositions покрывает known и unknown recovery.
- VAL-9.2-004 PASS: `/tmp/t63-task92-regression1.log`, 36.29s; store ^TestT63 и полные position/executor suites на новой disposable schema без SKIP. Сохранены regressions task-9.1 и исходных source guards.
- VAL-9.2-003 PASS: `/tmp/t63-task92-final.diff` отделён от baseline; 7 из 10 owned paths изменены, docs описывают actual behavior и границу independent verification; gofmt/diff-check PASS, normative hashes 3/3/8/7 прежние. Task-9.2 COMPLETE; FVER-015 остаётся OPEN до нового 06. Следующая task-9.3.

- [2026-10-04] Task-9.3 IN_PROGRESS: task-9.2 COMPLETE; baseline 11 artifacts `/tmp/t63-task93-baseline`, прежнее execution approval, lineage 3/3/8/7. High-context readiness/recalc review начат с inventory всех callers до production edits.


## БЛОКЕР: task-9.3 (t-63)

Тип: SCOPE_OR_ARTIFACT / ПРОВАЛ_ВАЛИДАЦИИ.
Суть: approved r11 требует отдельную C delta, если существующего состояния недостаточно для сохранения stream-loss reset при completeness check; deterministic reproducer подтвердил именно этот случай.
Детали: `TestT63R11CompletenessBaseline` / `/tmp/t63-task93-repro-final.log` — 3 FAIL: terminal C открывает A; завершившийся ResetGate отменяется поздним check; recalc unknown не возвращает refusal. Initial compile error test fixture исправлен до получения этих runtime FAIL. Production task-9.3 не изменена.
Попытки: 1. Реальная migrated A/C fixture и barrier/reset control → воспроизводятся целевые branches. 2. Static mechanism audit → сравнение тех же IDs/status/false не различает reset; token/cancellation marker отсутствует. Это не две скрытые code corrections.
Варианты:
1. Одобрить T63-C-RESET-R26 (§34 fixes-and-updates.md): per-symbol invalidation token + inventory recheck, два дополнительных consumer/test paths, constraints r9 → independent D → актуализация plan.
2. Сохранить r11 без нового механизма: reset regression остаётся FAIL, task/phase не могут стать COMPLETE.
Рекомендован вариант 1. Scope/REQ/AC oracles не ослаблены; предыдущие completed tasks и FVER r4 сохранены.

Текущая task-9.3, phase-9 и overall BLOCKED. VAL-9.3-002/003/004 NOT_RUN; baseline показывает FAIL, не validation PASS. Task-9.4…9.7 не начинались из-за dependencies. Новый package не считается approved предыдущими «начинай/продолжи». Полный reviewable proposed impact записан в journal r26; фактические constraints/verification/plan остались 8/7/11.


## Approval T63-C-RESET-R26 — переход к независимой D

- [2026-10-04] Пользователь «да» одобрил пакет §34 журнала. A/B NO_CHANGE; constraints r9 записана
  строго по approved C delta. Approval history и handoff — fixes-and-updates.md r27 §35.
- Запрос нового механизма решён этим approval; прежний blocker сохранён как история. Task-9.3,
  phase-9 и overall остаются BLOCKED процедурно: VER7/plan r11 основаны на CON8, новые входы 3/3/9
  требуют независимого D и актуализации плана. Runtime FAIL остаются неисправленными.
- Tasks 9.1/9.2 COMPLETE сохраняют evidence прежней lineage, их history не подгоняется под CON9.
  Tasks 9.4–9.7 NOT_STARTED; checkpoint phase-9 отсутствует; FVER r4 не изменена.
- Следующее действие: новая независимая reviewer-сессия, 03-verification.md для t-63, входы 3/3/9,
  T63-C-RESET-R26 и closure checks §35. Самоприёмка upstream в текущем контексте запрещена 07 §5.1/5.2.


## Approval T63-PLAN-R12 и возобновление task-9.3

- [2026-10-04] Независимая D завершена: verification r8 READY, входы 3/3/9, OPEN VER=0. Пользователь «продолжай» разрешил E.
- Пользователь «действуй» после предъявления полного YAML/diff T63-PLAN-R12 одобрил plan r12 и весь остаток tasks 9.3–9.7/phase-9. Draft SHA-256: `3ebfafd3d8eb5592e147c8a160193290e340bd97b25981ad496ca0b29312caef`. Разрешение включает checkpoints по task_flow §§4.4/4.7, без повторных межфазных approvals; DB/live/commit полномочия не добавлены.
- Procedural blocker r11 разрешён: approved C r9, независимая VER r8 и актуальная plan lineage 3/3/9/8. Прежний blocker и три baseline FAIL сохранены; runtime исправление ещё не подтверждено. Tasks 9.1/9.2 COMPLETE и их evidence unchanged, остальные NOT_STARTED.
- Task-9.3/phase-9/overall IN_PROGRESS. High context: одна связная задача gate/recalc, полный writer inventory и 13 artifact baseline до правок; новые mandatory VAL-9.3-005/006 и прежние проверки обязательны. FVER r4 не изменяется.


## Task-9.3 — plan r12 execution evidence

- [2026-10-04] VAL-9.3-001 PASS: 13 paths baseline `/tmp/t63-task93-r12-baseline`; прежние три FAIL сохранены. Новые barrier fixtures до production воспроизвели reset/inventory/facade обходы (`/tmp/t63-task93-r12-baseline-tests.log`). Compile fixture ошибка поля Intent исправлена на фактический ExecutionRequest.Side до behavioral validation.
- Production: единственный true writer commitCompleteness сверяет sorted full active IDs и непустой token под segMu; SQL вне book.mu/segMu. Все reset/refusal заменяют token и пишут false; stream/symbol/all проходят общий checker. Прямой markReconciled удалён из production, старый test setup вызывает настоящий checker через helper. Recalc guard предшествует trade reads/UPDATE/quality/health.
- VAL-9.3-002 PASS: финальный `/tmp/t63-task93-dispatcher-final.log`, 12.45s, все три assigned exact named targets исполнены. Initial dispatcher sandbox cache failure сохранён; unsandboxed run выявил ошибку fixture: candidate пытались создать после unknown guard. Candidate перенесён в настоящую pre-D1 историю; refusal oracle не ослаблен (`dispatcher2/3` logs).
- AC-REC-008: реальные pre-D1 A unknown + B clean + terminal C same symbol + closed unrelated unknown. Source-only/ref-only варианты, два fresh book restart и repeated successful snapshots, ReconcileSymbol refusal A/успех B, late C, open/close через настоящий facade callback zero Executor calls, not_reconciled diagnosis, полный DB snapshot без изменений.
- AC-ERR-014: source raw X с NULL/empty ExecId, с/без pre-existing typed candidate; O=Y/E=X и O=X/E=Z, lookup/evidence/CreateOrderRef, stream с/без comment и O-only trade. Typed legacy refusal, полный snapshot прежний, нет segment/gates/derived reads/UPDATE/quality/health/fatal. Closed recalc unknown отказывает; независимый clean recalc проходит и вызывает UPDATE/health.
- AC-ERR-015: прямые BUY/open и SELL/close, Place и PlaceRetry: порядок scope→legacy, zero broker calls/payload; независимый position проходит с одним RPC/payload, без retry отказа.
- VAL-9.3-005/006 PASS: `/tmp/t63-task93-unit-final.log`, `/tmp/t63-task93-race-final.log`. Проверены точные Run+Pass всех 12 cases, zero Skip/Fail. ResetGate/ResetAllGates initial false/true, inventory change, multiple IDs, independent robot/symbol, next reconcile и facade refusal.
- VAL-9.3-004 PASS: `/tmp/t63-task93-regression1.log`, 42.10s, store ^TestT63 и полные position/executor suites на свежей disposable схеме, zero SKIP. После regression production не менялась; добавленные assertions ReconcileSymbol и ранние side-effect spies прошли финальный assigned dispatcher.
- VAL-9.3-003 PASS: 11 из 13 owned paths изменены, `/tmp/t63-task93-r12-final.diff`; два оставшихся тестовых path не потребовали edits. Original AC/CON oracles и hashes 3/3/9/8 прежние; gofmt/diff-check PASS, два production gate writers только guarded true и token+false. Docs отражают фактический контракт и границу независимой приёмки.
- Task-9.3 COMPLETE; phase-9 IN_PROGRESS. FVER-003/006 остаются OPEN до 06. Следующая доступная task-9.4, high context: attribution matrix в 14 artifacts, без production scope expansion.


## Task-9.4 — attribution matrix, частичное evidence и scope blocker

- [2026-10-04] VAL-9.4-001 PASS: 14 artifact baseline `/tmp/t63-task94-baseline`, прочитаны все 13 assigned original AC/expected/targets и skills; current lineage 3/3/9/8. Изменён только owned `internal/trading_robot/position/account_identity_test.go`. Иные tasks не запускались.
- Реальные persisted R1/P1, R2/P2 и canonical orders, ранняя/существующая книга, live/recovery entrypoints; snapshots всех facts/identities/parents и segment/gate memory. Созданы named targets для 8 AC; оставшиеся пять targets не завершены, не засчитаны PASS.
- `/tmp/t63-task94-attribution2.log`: AC-HAPPY-004, DATA-014, ERR-006/007/008 PASS. Early order без local row создаёт один segment и persisted status/ref; facade повторно использует segment. DATA-014: robot/position/canonical order/symbol/side/size/price × live/recovery; snapshot неизменен и typed content/identity refusal. ERR-006 — конфликт двух валидных owners; ERR-007 — реальный paired lookup конфликт и его propagation (trade DTO имеет только OrderID; refusal reader seam проверяет caller). ERR-008 — injected infrastructure error, одна lookup попытка, no fallback/effects.
- `/tmp/t63-task94-attribution3.log`: AC-EDGE-005 и SEC-006 PASS. Fake identity setup materialized до snapshot (production не менялся); пустые IDs не выбирают row и не меняют gates/fill. Foreign/empty account и robot-position mismatch × order/trade/recovery × early/existing: нет изменений facts/maps/gates. Empty account проверяет ErrInvalidScope; recovery использует существующую явную account mismatch diagnostic, не выдуманный sentinel.
- Начальный compile FAIL связан с ошибочной fixture попыткой добавить ExecID в TradeEvent; исправлено без нетипизированной подстановки E в OrderID. Synthetic raw UPDATE replay fixture заменена достигающей fixture через публичный Store.InsertOutcome; это диагностика, не production correction.
- VAL-9.4-002 в целом FAIL/partial: AC-DATA-013 воспроизводимо не проходит; неисполненные targets NOT_RUN. VAL-9.4-003 NOT_RUN до полного PASS; локальные gofmt/diff-check текущего test artifact PASS. Tasks 9.5–9.7 NOT_STARTED по dependencies.

## БЛОКЕР: task-9.4 (t-63)

Тип: SCOPE_OR_ARTIFACT / ПРОВАЛ_ВАЛИДАЦИИ.
Суть: публичный TradeStore принимает canonical-only fact, но повтор через ApplyTrade с доказанным OrderID той же identity отклоняется сравнением raw order_id до canonical identity check; исправление finam_trade.go не входит в разрешённый runtime scope task-9.4.

Детали:
- REQ-DATA-012 / AC-DATA-013 / CON-DATA-008 требуют сравнивать canonical order и численно равный size, compatible replay — no-op.
- `internal/store/finam_trade.go:84` readTradeReplay включает `order_id IS NOT DISTINCT FROM NULLIF($6,'')` в compatible; `InsertOutcome` возвращает ContentConflict при !compatible до sameOrderIdentityReplay.
- Fixture имеет валидные account/robot/position и lookup-proven OrderRef O1/O1-E. Публичный InsertOutcome принимает новый `canonical-only-trade` с OrderIdentityID и без raw OrderID (TradeInserted). ApplyTrade того же trade key/содержимого с O1 той же identity и size 1.00 возвращает `content conflict for trade`. Это не orphan/unknown и не подстановка E в O.
- Итоговый лог `/tmp/t63-task94-canonical-blocker.log`, exact target `TestT63R11Attribution/AC_DATA_013`: plain same-alias decimal replay PASS, InsertOutcome setup PASS, snapshots facts и gates после отказа неизменны, expected compatible replay FAIL.
- Task-9.4 description прямо ограничивает work fixtures/helpers/tests и требует отдельный impact для иного runtime defect; `finam_trade.go` присутствует в общем CON inventory, но отсутствует в 14 task artifacts. §3.4 не разрешает новый production behavior fix под видом minor test correction.

Попытки:
1. Проверка ошибочной alias fixture и DTO → выявлены fixture неточности; исправлены типы, fake setup и expected scope diagnostics без изменения production.
2. Достигающий public-store reproducer вместо synthetic raw UPDATE → canonical representation conflict подтверждён; отдельный финальный запуск подтвердил positive control и неизменные snapshots. Production corrections в task-9.4 не предпринимались, неизвестная политика/обход guard не добавлялись.

Варианты:
1. Correction flow 07: сохранить REQ/AC, проверить достаточность текущего CON-DATA-008/013 и lock contract, предъявить конкретную production correction для finam_trade.go + store/replay tests, актуализировать plan после соответствующих gates. Сохранить exact orphan/unknown refusal и negative content checks; затем возобновить 9.4.
2. Оставить r12 без расширения runtime scope — AC-DATA-013 FAIL, task/phase остаются BLOCKED; ослабление oracle не допускается.

Рекомендую: вариант 1. Маршрут: 07 A/B/C impact → актуальный D либо обоснованный reuse → E correction plan → execution; completed task-9.3 и её evidence не переписываются, FVER статусы остаются независимому 06.

ПРОДОЛЖАЙ С: correction flow 07 для canonical trade replay по REQ-DATA-012 / AC-DATA-013 / CON-DATA-008 / ОТМЕНИТЬ ЗАДАЧУ.


## Approval T63-PLAN-R13 и execution FIX-018

- [2026-10-04] Пользователь «одобряю» после полного candidate/diff §38 журнала: r13 APPROVED, draft SHA-256 b2b6bdc93b2540ced3044fd1dbe22dcb20bbd61c321971794fadfd42ad3d28a6. Полномочия включают phase-10 и остаток 9.4–9.7/checkpoints; отдельные gates execution не требуются.
- Inputs 3/3/9/8 прежние, VER r8 reuse по approved пакету. Phase-10/task-10.1 IN_PROGRESS; phase-9/task-9.4 остаются BLOCKED до checkpoint-10. Completed 9.1–9.3, FVER r4, прежние attempts и checkpoints сохранены.
- VAL-10.1-001 PASS: four-path baseline /tmp/t63-task101-baseline; source FAIL /tmp/t63-task94-canonical-blocker.log сохранён, readTradeReplay/sameOrderIdentityReplay и обе arbitration branches inspected; typed-key/parents/identity lock order и WithTx ownership прежние. Production/test edits ещё не выполнены.


## Task-10.1 COMPLETE и checkpoint-10 APPROVED

- VAL-10.1-001 PASS: Baseline и source FAIL сохранены, четыре owned paths и guards inspected.
- VAL-10.1-002 PASS: Store 12 обязательных cases + 7 changed-content variants Run+Pass; /tmp/t63-task101-store.log.
- VAL-10.1-003 PASS: Шесть assigned AC dispatcher PASS; /tmp/t63-task101-component-retry.log. Initial sandbox cache FAIL сохранён. Последующее fresh-book усиление DATA014 проверено финальной regression.
- VAL-10.1-004 PASS: Все Store cases Run+Pass, no race; /tmp/t63-task101-race.log.
- VAL-10.1-005 PASS: Store ^TestT63 и полные position/executor PASS, zero SKIP; /tmp/t63-task101-regression.log, 45.54s. После проверки код/тесты не менялись.
- VAL-10.1-006 PASS: Четыре paths /tmp/t63-task101-final.diff; normative hashes прежние; gofmt/diff-check PASS; общий checker двух replay reads, raw-exact legacy исключение сохранено.
- CP-phase-10-evidence PASS, checkpoint-10 APPROVED по full-plan r13; phase-10 COMPLETE, FIX-018 IMPLEMENTED, не VERIFIED.
- Runtime blocker task-9.4 RESOLVED новым evidence: AC-DATA-013 PASS и отрицательные/legacy guards сохранены. История FAIL не удалена. Phase-9/task-9.4 IN_PROGRESS; продолжается исходная test-only matrix и её validations, FVER r4 unchanged.


## Возобновление task-9.4 после CP10 — AC-SEC-005

- [2026-10-04] Resume baseline 14 paths: `/tmp/t63-task94-resume-baseline`; после CP10 изменён только
  `internal/trading_robot/executor/executor_test.go`, diff `/tmp/t63-task94-executor-blocker.diff`.
- `TestT63R11ExecutorScope/AC_SEC_005`: реальные persisted A/B robot/position, настоящий OrderStore,
  собственный ненулевой run; BUY/open и SELL/close × request/robot/position/process mismatch.
  Process case использует настоящий `order_management.NewOrderPlacer(nil, foreign)`:
  bound account guard возвращает refusal до обращения к transport; nil client не допускает скрытого RPC.
  Исправленная команда сохраняет RequestID и проходит через тот же Executor с fake RPC.
- Final `/tmp/t63-task94-executor-blocker-final.log`: 6 PASS (request/robot/position × BUY/SELL),
  2 FAIL (process × BUY/SELL). Для process первый result Success=false/Critical=false с owner mismatch,
  persisted payload отсутствует и RPC=0; повтор после исправления account процесса возвращает `(nil,nil)`
  вместо успешного единственного Place. Exact oracle — VAL-R11-SEC-005.expected: valid same request после
  refusal допустим и не занят dedup key. SKIP нет; cleanup PASS.
- Подготовка fixture оставлена в history: scope.log использовал удалённый D3 finam_orders.order_id;
  scope2.log не создавал обязательный run; scope3.log дополнительно выявил cleanup FK primary_order_row_id.
  Fixtures исправлены на identity JOIN, реальный собственный run и ограниченный cleanup по двум уникальным
  test accounts. Финальный reproducer содержит только два runtime FAIL; production corrections = 0.
- Все эти новые Go/Python запуски выполнены без require_escalated, Go cache `/tmp/t63-go-build-cache`,
  через testdb и disposable *_test. Пользователь указал не запрашивать системное подтверждение каждого
  теста/скрипта; обычный sandbox используется первым, без заранее запрошенного повышения прав.
- Canonical FIX-018/CP10 PASS сохранён. HAPPY003/REC003/SEC001/SEC002 ещё не завершены; нельзя объявлять
  task-9.4 COMPLETE по частичной attribution matrix. Tasks 9.5–9.7 не начаты.

## БЛОКЕР: task-9.4 (t-63), process account refusal / RequestID

Тип: SCOPE_OR_ARTIFACT / ПРОВАЛ_ВАЛИДАЦИИ.
Суть: Executor занимает RequestID раньше проверки process account в OrderPlacer, поэтому исправленная
команда с тем же RequestID игнорируется после pre-RPC scope refusal.
Детали: executor.go Place: ValidatePositionScope/CheckLegacyPosition → seen[RequestID] → place →
PlaceOrderWithComment; bound process account проверяется только внутри placer. Guard refusal преобразуется
в неуспешный ExecutionResult, seen key сохраняется. Подтверждены два случая BUY/SELL и шесть положительных
контролей иных mismatch. Исходный expected не ослаблен; первая команда не разместила заявку.
Попытки: подготовлена достигающая persisted fixture, устранены перечисленные test setup/cleanup ошибки;
финальный запуск подтвердил ровно 2 runtime FAIL. Production не исправлялась: executor.go отсутствует
в test-only artifacts task-9.4 и требуется отдельный impact нового runtime механизма/ordering.
Варианты:
1. Correction flow 07 для process account validation/dedup: проверить REQ/AC/CON, границу Executor/placer,
   guard до RequestID либо иной одобренный безопасный механизм; предъявить impact и correction plan.
   Сохранить no-double-Place для настоящих broker/infrastructure ошибок и post-RPC Critical.
2. Сохранить текущий production scope: task-9.4/phase-9 остаются BLOCKED, VAL-9.4-002 FAIL.
Рекомендую: вариант 1. Нельзя без анализа удалять seen key после любого failed Place:
инфраструктурный отказ не доказывает отсутствие размещения. Source finding для 07 — этот blocker;
FIX-018 не открывается заново, FVER r4 не изменяется.

ПРОДОЛЖАЙ С: correction flow 07 для process account отказа и RequestID / ОТМЕНИТЬ ЗАДАЧУ.


## Независимый этап D — SPEC-001, 2026-10-04

- Запрос пользователя: независимый D для t-63 по journal r35, handoff §43. Выполнен только этот этап; код и план не изменены.
- До edits сохранены исходные версии 163 файлов (полный CON inventory и task artifacts), manifest и адресный Git inventory: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-d-con10-xwtb4kd9/`. HEAD `8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb`; это reviewer baseline, не восстановление pre-t63 происхождения WIP.
- STATIC PASS: сравнение REQ/AC и CON delta с pre-r34 snapshot; 75 активных REQ / 97 AC / 35 CON, отсутствующих REQ links и непокрытых REQ нет; inventory 143 unique, 54 modify / 1 generate / 88 readonly, missing=0. Результат скрипта: `static-results.json` в baseline.
- INSPECTED: Place/PlaceRetry → bound placer → persistence; typed refusal через facade/worker; все найденные implementers и narrow interfaces, DI и standalone strategy; тестовые seams и testdb guard. Verdict и точные входы — [verification.md, SPEC-001](verification.md).
- Runtime/build/race/DB/migrations/generation: NOT_RUN. Source FAIL AC-SEC-005 не переобозначен; FIX-019 APPROVED, не IMPLEMENTED/VERIFIED. Task-9.4/phase-9 остаются BLOCKED. CP10 и completed 9.1–9.3/10.1 сохранены.
- Следующий этап E: follow-up FIX-019 до resume 9.4, без зависимости от COMPLETE phase-9. Порядок продолжения — актуальные task_flow §§3–4 и 07, без восстановления старых внутренних approval gates.
- Добавлен отсутствовавший `task.md` с `Flow: task-flow` по spec/howto; это редакционная фиксация существующего процесса.


## E / plan r14 и task-11.1

- Пользователь «продолжай» после SPEC-001; FIX-019 исполняется по approval T63-PROCESS-SCOPE-R34 и актуальному task_flow. Baseline до edits: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-r14-paqildhn` (164 исходных файла, manifest.json).
- Plan r14: одна atomic task-11.1, пять task validations, одна phase regression; resume 9.4 требует task и regression, обратной зависимости нет. Старые task definitions и checkpoints не переписаны.
- VAL-11.1-001 PASS: baseline сохранён, входы SPEC-001 актуальны, source FAIL и 15 implementer paths проверены. Остальные validations PENDING.


## Task-11.1: реализация и evidence, 2026-10-04

Реализован обязательный pure ValidateAccount в public/narrow interfaces и bound placer; Place/PlaceRetry
вызывают его до parent/legacy/seen/metrics. Прямой PlaceOrderWithComment использует тот же guard.
Все 15 artifacts пакета изменены атомарно: consumers/fakes имеют явный account; mock сгенерирован
установленным mockgen строго из объявленного source в единственный output. Offline standalone PlaceOrder
сохранён; его comment-path теперь fail-closed при незаданном bound account. Документация обновлена.

| Validation | Факт / результат |
|---|---|
| VAL-11.1-001 | PASS: baseline и inventory; старый AC-SEC-005 FAIL сохранён |
| VAL-11.1-002 | PASS: `/tmp/t63-r14-focused-final.log`, 34 Run+Pass с родительскими cases; no SKIP. Pure guard, ordering/effects, same ID, concurrent duplicate, post-RPC/cancel, real executor→facade open/close и valid controls |
| VAL-11.1-003 | PASS: `/tmp/t63-r14-race.log`, те же 34 cases, race=0, no SKIP |
| VAL-11.1-004 | FAIL: compile closure PASS, cmd offline tests PASS; strategy tests FAIL. `/tmp/t63-r14-offline.log`; повтор на полном pre-r14 Go overlay `/tmp/t63-r14-offline-baseline.log` воспроизвёл те же 4 leaf failures |
| VAL-11.1-005 | PASS: gofmt, адресный git diff --check; ровно 15 implementation/docs paths. REQ/AC/CON/VER/FVER/checkpoints неизменны; definitions phases 1–10 структурно прежние. Дельта: `implementation.diff` в r14 baseline |
| VAL-11-REGRESSION, component evidence | Команды PASS без SKIP: `/tmp/t63-r14-regression.log` (store ^TestT63 + полный position/executor), `/tmp/t63-r14-di-regression.log` (TestTask65RegressionSuite: store + DI/cmd ^TestT63), `/tmp/t63-r14-scope-dispatcher.log` (точный AC-SEC-005 dispatcher). Фаза НЕ COMPLETE: task-11.1 blocked |

Команды использовали `GOCACHE=/tmp/t63-go-build-cache`, `-count=1`; DB suites получают разрешённый
локальный test-only DSN из testing skill, создают собственную disposable *_test через существующий
harness/testdb.URL(t), накатывают fixtures только туда и удаляют только свою DB. Production/live не запускались.
Полные команды сохранены в plan validations, конкретные запускавшиеся suite:

```text
go test -json -count=1 ./internal/trading_robot/order_management ./internal/trading_robot/executor ./internal/trading_robot/position -run TestT63R14
go test -race -json -count=1 ./internal/trading_robot/order_management ./internal/trading_robot/executor ./internal/trading_robot/position -run TestT63R14
go test -run '^$' ./internal/di ./internal/trading_robot/executor ./internal/trading_robot/order_management ./internal/trading_robot/position ./internal/trading_robot/bench ./internal/trading_system/strategies/filtered_trend_v1 ./cmd/strategy_comparison_tests/filtered_trend_v1
go test -json -count=1 ./internal/trading_system/strategies/filtered_trend_v1 ./cmd/strategy_comparison_tests/filtered_trend_v1
go test -overlay /tmp/t63-r14-baseline-overlay.json -json -count=1 ./internal/trading_system/strategies/filtered_trend_v1 ./cmd/strategy_comparison_tests/filtered_trend_v1
go test -v -count=1 ./internal/store -run '^TestSourceMarkerRegressionSuite$'
go test -v -count=1 ./internal/di -run '^TestTask65RegressionSuite$'
go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-SEC-005$'
```

Первый focused запуск `/tmp/t63-r14-focused.log` имел ошибку нового test oracle: ожидал draft после
onOpenSignal, хотя существующий book.go:608 вызывает MarkOpening до Executor. Исправлено ожидание
на opening с сохранением запрета failure-transition/MarkOpen/Close; последующие focused/race и full
regression PASS. Исходные oracles AC не ослаблялись. Persisted reproducer расширен на PlaceRetry,
теперь ожидает typed OwnerMismatch вместо бывшего broker-failure result; все 16 вариантов прошли.

## БЛОКЕР: task-11.1 / VAL-11.1-004 — baseline filtered_trend_v1

Тип: ПРОВАЛ_ВАЛИДАЦИИ / SCOPE.

Четыре leaf failures идентичны на current и сохранённом pre-r14 коде:

1. `TestFilteredTrendV1_ProcessBar_BearishCrossCloseLongThenOpenShort` — candleAt не задаёт Date,
   openPositionDate тоже пустая; условие закрытия в strategy.go:211 не выполняется.
2. `TestFilteredTrendV1_ProcessBar_CloseOrderError` — та же отсутствующая precondition даты;
   ожидаемый PlaceOrder не вызывается.
3. `TestFilteredTrendV1_Run_FullFlow_BullishCrossOpenLong` — calculateMA исключает последний бар;
   тест посылает bullish candle, но не следующий бар, поэтому сигнал ещё не входит в MA.
4. `TestHelper_CalculateMA/период_равен_длине_истории` — helper.go:28 при len(history)==period
   начинает цикл с -1; boundary допускается проверкой len<period, происходит panic.

Это существующие проблемы, не вызванные ValidateAccount: production strategy/helper и strategy_test
не менялись; strategy вызывает только прежний PlaceOrder; baseline overlay вернул также старый mock
и воспроизвёл тот же набор ошибок. Но обязательная regression остаётся FAIL, не PASS/исключение.

Самостоятельное изменение поведения standalone strategy запрещено scope FIX-019 (CON-SEC-002 и journal
§42). Пользователю задан вопрос: отдельный пакет исправления семантики MA/fixtures либо сохранение
blocker. Ответ ещё не получен. Не запрашивается повторный approval FIX-019; нужен только новый scope.

Доступная независимая работа завершена: compile, focused/race, store/position/executor и DI suites,
точный dispatcher и static checks. История FAIL сохранена. Task-11.1/phase-11 НЕ COMPLETE; checkpoint-11
не создаётся. Task-9.4 не возобновлена; source process refusal исправлен по evidence, но общая resume
precondition не выполнена. FIX-019: код реализован, verification/closure PENDING; FVER r4 прежний.
Следующий шаг: решение пользователя о baseline strategy failures, затем повтор затронутых validations;
после PASS task-11.1/phase-11 продолжить 9.4–9.7 и 06 без новых внутренних gates.


## FIX-020: решение по baseline MA, 2026-10-04

Пользователь «исключи последний бар» после предложения двух конкретных вариантов. Сохраняется существующее окно MA: N предыдущих баров, последний исключён; нужно N+1 свечей, при неполном окне или неположительном периоде — 0. Исправляются panic boundary и fixtures dates/time/full-flow; valid strategy formula не меняется. Новый scope подтверждён этим решением, прежний blocker ожидания снят; task остаётся IN_PROGRESS до PASS validation.

До edits сохранены два исходных Go-файла и текущие task документы: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-strategy-candidates-8yvt572e/baseline`. Требования account identity и CON r10 не меняются; это отдельный baseline FIX-020 в одобренном correction cycle, без новой семантики t-63 или независимого D.


## Task-11.1 COMPLETE / checkpoint-11 APPROVED

FIX-020 реализован по решению пользователя; offline suite полностью PASS (54 Run+Pass test/subtest,
zero SKIP). Первоначальный baseline FAIL остаётся в истории; прежнее ожидание решения RESOLVED.
Все validations task-11.1 PASS. FIX-019/FIX-020 IMPLEMENTED, не VERIFIED до 06.

Проверенное состояние сохранено в `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-strategy-candidates-8yvt572e/verified-state`, manifest `verified-state.json` рядом.
Для прежних проверок FIX-019 код совпадает с r14 baseline + implementation.diff; позднейшие edits
затронули только standalone MA/tests, которые проверены отдельным новым suite. Новых normative edits нет.

| evidence_id | validation_id | Проверка и актуальный результат |
|---|---|---|
| EVD-R14-001 | VAL-11.1-001 | STATIC PASS: baseline и implementer inventory, исходный FAIL сохранён |
| EVD-R14-002 | VAL-11.1-002 | PASS: focused-final.log, 34 cases; те же production/test входы |
| EVD-R14-003 | VAL-11.1-003 | PASS: race.log, 34 cases; те же входы |
| EVD-R14-004 | VAL-11.1-004 | PASS: compile closure из предыдущего запуска + `/tmp/t63-r14-offline-fixed.log`, полные strategy/cmd suites; новый MA oracle по решению пользователя |
| EVD-R14-005 | VAL-11.1-005 | STATIC PASS: gofmt/diff-check, 17 разрешённых paths (15 FIX-019 + 2 FIX-020), generated output только mock; нормативные входы/история phases 1–10 прежние |
| EVD-R14-006 | VAL-11-REGRESSION | PASS: `/tmp/t63-r14-regression.log`, `di-regression.log`, `scope-dispatcher.log` и `/tmp/t63-r14-di-full.log`; полный DI package также прошёл; zero SKIP |

Полная DI проверка использовала существующий TestSourceMarkerRegressionSuite через временный Go overlay
`/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-strategy-candidates-8yvt572e/di-overlay.json`: изменён только список child package на ./internal/di,
fixtures/migrations/cleanup прежние. Команда: `go test -overlay <этот файл> -v -count=1 ./internal/store
-run '^TestSourceMarkerRegressionSuite$'`; localhost test-only DSN/testing skill, GOCACHE прежние.
Никакого изменения runtime, обхода oracle или постоянного нового harness не внесено.

Phase-11 COMPLETE, checkpoint-11 APPROVED по correction approval. Source blocker AC-SEC-005 RESOLVED
с persisted 16-case evidence; task-9.4 возобновлена. Её оставшиеся сценарии и validations обязательны.
Baseline возобновления — тот же verified-state; самостоятельные consumer test edits сохраняют FIX-019 guards.


## Task-9.4: оставшиеся component сценарии

VAL-9.4-001 PASS: baseline verified-state phase-11 и отдельный task94-baseline для двух stream adapters сохранены. Первичный dispatcher `/tmp/t63-task94-resume-r14.log` обнаружил ожидаемые отсутствующие targets HAPPY003/REC003/SEC001/SEC002; они не объявлены PASS.

Техническое уточнение по task_flow §5: callback body двух real stream adapters выделяется в private factory без изменения поведения; это позволяет проверить фактический guard/log/delivery offline без live клиента. Новых публичных интерфейсов, transport epochs и generation policy нет. HAPPY003 получает фактический segment/risk→Executor→placer test в position; dispatcher target и план синхронизируются. REQ/AC/CON прежние.

- Восстановление task-9.4: baseline текущих пересекающихся файлов сохранён в `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-resume-po2ivtc6`. Recovery StreamScope PASS; live tests build FAIL: отсутствует vendored zaptest/observer, заменяется существующим zapcore JSON encoder без изменения oracle.

## EVD-R14-007 — task-9.4, 13 AC

VAL-9.4-001/002/003 PASS. Baseline и initial failures сохранены выше; финальный состав доказательств:
`/tmp/t63-task94-complete.log` — 11 AC PASS, SEC-001/002 FAIL регистрации root target без subtest;
`/tmp/t63-task94-delta.log` — DATA-013, ERR-008, SEC-001/002 PASS после исправления имён и усиления oracle.
Dispatcher реально проверяет Run/Pass всех targets; mandatory SKIP отсутствуют.
Команды: `go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^(...)$'`,
GOCACHE `/tmp/t63-go-build-cache`, только test-only DSN из testing skill; точные child-команды в логах.
`git diff --check` затронутых artifacts PASS; YAML plan парсится. Targets синхронизированы:
HAPPY-003 перенесён в position component; SEC-001/002 включают реальные live callback factories и recovery adapters.
Техническое выделение callback без изменения поведения — task_flow §5, REQ/AC/CON прежние.

| AC | Проверенный oracle |
|---|---|
| HAPPY-003 | Отдельные open/close; настоящий facade/book/Executor/store, captured risk/request/placer account; один RPC, UUID comment, close сохраняет account позиции |
| HAPPY-004 | Early event без segment/local order создаёт одну identity/segment; facade использует тот же segment, replay не меняет persisted snapshot |
| DATA-013 | Compatible decimal/canonical representation, иной created_at, live/recovery и fresh book; source/memory snapshots без повторного эффекта |
| DATA-014 | Robot/position/order/symbol/side/size/price по одному полю × live/recovery × fresh/current; typed conflict и неизменные facts/gates |
| EDGE-005 | Пустые O/E/comment не меняют заполненную книгу; known positive control |
| REC-003 | Две книги A/B, одинаковые broker IDs, отдельные light/heavy/orders/trades; две transport generations, запросы/account только A, сверка B не открывает gate A |
| ERR-006/007 | Persisted несовместимые владельцы и typed O/E conflict; order/trade/recovery, early/existing, без fallback и мутаций |
| ERR-008 | Исходная lookup error сохраняется, один вызов; existing gate открыт до отказа и остаётся прежним; independent valid control |
| SEC-001/002 | Четыре adapters: empty/foreign отказ до delivery, безопасный mismatch diagnostic; accountless форма и смена поколения сохраняют bound scope |
| SEC-005 | Persisted parents, open/close × process/request/robot/position × Place/Retry; отказ до RPC/dedup, исправленный тот же RequestID проходит; FIX-019 |
| SEC-006 | Order/trade/recovery × early/existing × empty/foreign/robot-position; полные source/memory snapshots без effects |

06 и итоговый phase-9 acceptance остаются незавершёнными. task-9.5 возобновлена после COMPLETE task-9.4.
Baseline task-9.5: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-task95-gra4ownx` (исходные версии всех существующих task artifacts).

- task-9.5 baseline `/tmp/t63-task95-baseline.log`: все 26 supplementary targets отсутствовали (FAIL, не PASS старых частичных helpers).
- Новый reproducer `/tmp/t63-task95-parents-delete.log`: DATA-009 trade/canonical FAIL — входной чужой canonical UUID молча заменён identity raw O. Impact: `TradeStore.InsertOutcome`, только новый факт; существующий replay уже сверяет UUID. В прежнем AC/CON добавлен guard canonical account/parents/alias до effects; canonical-only также проверяется. REQ/AC/CON не меняются, task_flow §3/§5: обычный дефект реализации в разрешённой матрице, без нового approval. Baseline production `internal/store/finam_trade.go` сохранён рядом с task-9.5 baseline.
- Уточнения новых fixtures: DATA-005 использует действующие source_order_id/identity_id; PositionEvent не имеет persisted account column (CON §schema), поэтому audit oracle проверяет сохранённого родителя и foreign scoped read. FinishRun/SetRunBalance/SetSignalExitPrice/UpdatePositionMetrics допускают scoped no-op; отрицательные cases проверяют отсутствие effects, положительные — реальные изменения.

- task-9.6 IN_PROGRESS параллельно финальным проверкам task-9.5 (depends_on task-9.4 выполнена). Baseline всех существующих artifacts: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-task96-y31u6510`. Прочитан logger skill, восстанавливаются production loader/main/apply/supervisor сценарии.


### EVD-R14-008 — task-9.5 COMPLETE

- validation_id: VAL-9.5-001/002/003 и 26 assigned VAL-R11-* task-9.5.
- Проверенное состояние: task-9.5 baseline + `verified-state/` и `verified-state.json` в `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-task95-gra4ownx`.
- Область: persisted writers/readers/delete/migrations/withTx/canonical input; pg_locks barriers и обе очередности конкурирующих commit; scoped runner refusal.
- Dispatcher task-9.5 (точная команда VAL-9.5-002 plan r14): `/tmp/t63-task95-complete.log`, 26/26 PASS, без SKIP.
- Дополнительная проверка изменённого trade writer: `go test -v -count=1 ./internal/store -run '^TestSourceMarkerRegressionSuite$'`, `/tmp/t63-task95-regression-fixed.log`: PASS (134s); запускает store `^TestT63` и полные position/executor на собственной disposable *_test БД. Среда — testing skill, GOCACHE=/tmp/t63-go-build-cache.
- Первый regression `/tmp/t63-task95-regression.log` FAIL: три старых DB fixtures передавали вымышленные canonical UUID из fake localOrders реальному TradeStore. Исправлены только fixtures: persisted RecordEvidence даёт настоящий UUID, comment attribution и исходные VWAP/profit oracles сохранены. Canonical guard не ослаблен.
- Static: внешний commit после typed refusal сохраняет snapshot; positive controls writers и обе winner-order конкуренции исполнены. История исходных FAIL сохранена. Итоговая фаза/06 ещё не завершены.

### task-9.6 — текущая delta

- Baseline production robot_service.go/robot_config_set.go сохранён в task-9.6 baseline до правок.
- `/tmp/t63-task96-first.log`: direct EnsureRunning пропускал invalid account/name, nil приводил к panic. Теперь общий rc.Validate и process account/owner guard до reads/effects.
- `/tmp/t63-task96-main-baseline.log`: conflict diagnostic не содержал обоих source paths. Loader теперь хранит путь первого определения и возвращает оба пути конфликта.
- Это исправления прежнего AC/CON в 05 (task_flow §3/§5), без смены нормативного смысла и нового approval.
- `/tmp/t63-task96-lifecycle-final.log`: STATE-001/002, ERR-013 PASS. Настоящие service/store/supervisor; barrier завершённого tick; instance/TTL разрешают lease, history и UUID сохранены, fresh Load после partial failure проверяет весь набор.
- `/tmp/t63-task96-lifecycle-retry.log`: main ERR-001/002/003/004 PASS; исходный DI fixture FAIL исправлен в следующем запуске. Main partial failure сохраняет только first, закрывает bus и запрещает поздний producer Start.
- Новая source-change fixture заменяет MapFile целиком: изменение того же указателя меняло также старый FileInfo и не моделировало filesystem snapshot.
- OBS-004 и общий dispatcher task-9.6 ещё PENDING.

- `/tmp/t63-task96-complete.log`: общий VAL-9.6-002 dispatcher, все 15 AC PASS, включая composed OBS-004 (DI + main + book + supervisor); без SKIP.
- OBS-004 reproducer `/tmp/t63-task96-diagnostics-baseline.log` FAIL: book conflict без структурной записи, supervisor mismatch warning вместо error. Delta `/tmp/t63-task96-diagnostics-fixed2.log` PASS; account/reason и доступные UUID отдельными полями, без полного comment/payload. Main до создания process публикует безопасные typed source/validation diagnostics через тот же process logger factory.
- Полная дополнительная регрессия `/tmp/t63-task96-regression.log`: supervisor, position, DI, main PASS; RobotService/RunManager FAIL на старых неполных fixtures. Исправлены account/instrument/capital, lifecycle cases создают собственные disposable DB вместо игнорируемого DELETE robots с историей.
- После fixture correction `/tmp/t63-task96-service-regression-final.log` выявлен настоящий прежний дефект `RunManager.Finish`: уменьшался terminal gauge, running оставался 1. Исправление в прежнем AC-OBS-005: process-local учёт активных run IDs/статусов без изменения metric names/types/labels; снимается предыдущий gauge, duplicate/foreign finish без ложных counters. Baseline RunManager сохранён в task-9.6 baseline. В план добавлена VAL-9.6-004; нормативные REQ/AC/CON прежние. Новый тест второго MarkRunning уточнён под existing started-only guard (ErrLeaseLost), а не требует новой идемпотентности записи.
- После этой delta ожидаются root race и DI regression; task-9.6 ещё IN_PROGRESS.


### EVD-R14-009 — task-9.6 COMPLETE

- validation_id: VAL-9.6-001/002/003/004 и все 15 assigned VAL-R11-*.
- Проверенное состояние: `verified-state/` + `verified-state.json` в `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-task96-y31u6510`; там же overlay harness дополнительной DI regression. Baseline той же папки сохраняет исходный WIP.
- VAL-9.6-002: точная команда плана, `/tmp/t63-task96-complete.log`, 15/15 AC PASS без SKIP. OBS-004 составлен из main load refusal, настоящих seed/store, book trade conflict и supervisor mismatch; registry синхронизирован с plan.
- VAL-9.6-004: `go test -race -v -count=1 ./internal/trading_robot`, `/tmp/t63-task96-service-regression-pass.log` PASS. Реальная disposable DB на каждый lifecycle case; started/running→terminal, повтор и foreign no-op не оставляют phantom gauge/counter.
- Дополнительная регрессия: `/tmp/t63-task96-regression.log` supervisor/position/DI/main PASS; root failures superseded указанным root race PASS. После изменения RunManager повторён весь DI `^TestT63` на собственной свежей БД: `go test -overlay /tmp/t63-bootstrap-overlay.json -v -count=1 ./internal/store -run '^TestBootstrapContractRegressionSuite$'`, `/tmp/t63-task96-di-delta.log` PASS. Проверенное влияние delta: service ownership/validation, main diagnostics/cleanup, supervisor mismatch, book refusal и process-local run metrics; unrelated входы regression неизменны.
- Static VAL-9.6-001/003: before/after assertions сопоставлены original AC; source change fixture моделирует отдельный filesystem snapshot; actual Supervisor tick и active lease для permitted start; partial commit/abort и полная revalidation доказаны. YAML plan parse и git diff --check PASS. Нормативные revisions прежние.
- Scope skills дополнен robot-metrics; метрики не получили новых names/types/labels/readiness gates. Осталась task-9.7 с общим trading/restart/metrics/restore evidence, фазовая проверка и 06.

- task-9.7 IN_PROGRESS; dependencies COMPLETE. Baseline: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-task97-t1j9u7b2`. Загружен async-bus skill; прочитаны все assigned исходные oracles task-9.7.

### task-9.7 — runtime и documentary delta

- Controlled retry position PASS: `/tmp/t63-task97-retry-wait-fixed.log`; builder callback/stop PASS: `/tmp/t63-task97-retry-lifecycle.log`.
- A/B full runner/engine/facade, open/close/restart; ошибочные security NULL и close BUY fixtures исправлены без ослабления oracles. Standalone PASS `/tmp/t63-task97-assemblies4.log`.
- Общий dispatcher `/tmp/t63-task97-complete.log`: 8/9 PASS, COMP-005 FAIL. Реальная гонка onTerm/cancel снимала handle до ownership lookup; canceled query оставлял run/lease незавершённым, fresh process не запускался. Unit reproducer `/tmp/t63-task97-shutdown-baseline.log` FAIL. Теперь handle остаётся для graceful cleanup при отмене до/во время обработки; доказанный non-owner по-прежнему снимается. Graceful очищает те же health/supervisor gauges. Полная supervisor race `/tmp/t63-task97-shutdown-fixed2.log` PASS (первая попытка остановлена: fake runner не завершал Done; fixture исправлена).
- Final DI lifecycle/retry race `/tmp/t63-task97-final-race.log` PASS: actual callbacks, book health mismatch→late trade→re-arm, counters/histograms и stop/reset, независимый B; dump/restore теперь заканчивается production builder + runtime reads + join, без фиктивного start evidence.
- Metrics `/tmp/t63-task97-metrics3.log` PASS: все шесть DB families против независимых SQL counts, все статусы A/B с неравными counts, transition/decrease/empty, B неизменен. Удаление test-only membership включает audit rows и только собственную disposable DB.
- DOC-003 inventory обнаружил старую global trade-ID uniqueness и raw cascade attribution в event-bus/order-management; исправлены ссылки и scope, config comment, alert RobotNotReady сохраняет account при агрегации. Store уточняет history delete guard; DBUnavailable описывает сохранение последнего snapshot. Дополнительные baselines сохранены в task97 `additional-baseline/`; artifacts/VAL-9.7-005 синхронизированы по task_flow §5, нормативные REQ/AC/CON прежние. 06 пока не завершён.

### EVD-R14-010 — task-9.7 COMPLETE

- validation_id: VAL-9.7-001/002/003/004/005 и assigned VAL-R11-ERR-009/010/011/012, OBS-001/002/005, COMP-001/005, DOC-003.
- Проверенное состояние: task97 baseline + `verified-state/`/`verified-state.json` (Go inputs internal/cmd trading_robot, migrations, module dependencies и изменённые docs/alerts) в `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-task97-t1j9u7b2`.
- Точная VAL-9.7-002 команда plan r14: `/tmp/t63-task97-complete-fixed.log`, 9/9 AC PASS, без SKIP. Race constituents: `/tmp/t63-task97-final-race.log`, `/tmp/t63-task97-metrics3.log`, `/tmp/t63-task97-shutdown-fixed2.log`; controlled waiter — `/tmp/t63-task97-retry-wait-fixed.log`. Первоначальные FAIL указаны выше, oracle не ослаблен.
- ERR-009: actual broker acceptance → rejected DB INSERT → Critical → worker/runner stopped; один RPC, good robot жив. ERR-010/011/012: bounded wait durations, Inserted/replay, exhaustion fatal callback и root shutdown, отмена без следующих попыток/false health failure; position и DI targets составляют общий oracle.
- COMP-005: A/B loader/seed → Supervisor/Runner/Engine/facade → broker response/order+trade feeds → persisted positions/identities/profit/runs → stop/join → fresh builders/readers/reconcile, сохранность фактов, чужой scope пуст и нет дополнительных RPC. COMP-001: реальные dump/restore/D1/D3 и production runtime читают восстановленные UUID/aliases; stop/start journal соблюдён.
- OBS-001/002: каждый DB gauge против независимых SQL counts, неравные A/B status sets, transition/decrease/empty; B неизменен. OBS-005: descriptors account-first плюс реальные producers counters/histograms, current run gauges, normal stop cleanup; partial entry → complete close даёт mismatch/degrade, late entry re-arm; B сохраняет health. Нет новых labels/readiness gates.
- DOC-003: проверены три целевых docs и inventory §29.2; найденные противоречия исправлены с baseline и расширением artifacts. Boundaries t-53/t-58/t-61/t-65 сохраняются. Dashboard JSON parses; account/robot series фильтруются account, DB robots/runs gauge families остаются unlabelled process scope по действующему descriptor. RobotNotReady теперь агрегирует account+robot. Ссылки docs/spec существуют. YAML plan/alerts parse и git diff --check PASS. Исторический verdict r4 не переписан; phase/06 ещё PENDING.

### EVD-R14-011 — сверка phase-9 AC/regression ledger

- `CP-phase-9-regression-ledger` static crosswalk: active AC r3 = 97; phase checkpoint coverage = 97/97 unique. Два сохранённых tombstone (`AC-EDGE-004`, `AC-REC-001`) корректно исключены как superseded.
- Все 76 `VAL-R11-*` уникальны, имеют owner среди task-9.1…9.7, полный original oracle/expected и существующие target paths. Их original oracle дословно совпадает с соответствующим active AC r3 после нормализации whitespace: 76/76. 21 regression control аналогично совпадает с AC r3: 21/21. Union residual + regression = 97/97, без overlap и gaps. Task allocation residual VAL: 9.1=8, 9.2=1, 9.3=3, 9.4=13, 9.5=26, 9.6=15, 9.7=10.
- Full outcome evidence: `/tmp/t63-phase9-scenarios.log` содержит 75/75 automated AC subtests, 0 SKIP/FAIL; `store-position`, `assembly`, `components`, `race` и `compile` logs завершаются успешно. Task-9.7 dispatcher — 9/9 PASS; его дочерние DI/race, metrics и supervisor shutdown доказательства указаны в EVD-R14-010. Отдельный residual `AC-DOC-003` покрыт static `VAL-9.7-004`/DOC-003 в EVD-R14-010; он не теряется из-за отсутствия в automated 75.
- Phase checkpoint `artifact_union`: 45/45 paths существуют; `git diff --check -- <artifact_union>` PASS. `CP-phase-9-r12-invalidation`: VAL-9.3-005/006 точные Run/Pass evidence остаются в `/tmp/t63-task93-unit-final.log` и `/tmp/t63-task93-race-final.log`; итоговые phase dispatcher/race повторно исполняют AC-REC-008/AC-ERR-014/015 без SKIP. Все reset/refusal/inventory checks имеют evidence, а source findings статусы не переименовываются.
- Итог этого этапа: task-9.1…9.7 COMPLETE; незакрытых implementation tasks phase-9 нет. Открыты phase-9 checkpoint/его cross-component acceptance и независимый 06: FVER-003/004/005/006/008/014/015 должны оцениваться по итоговым доказательствам в 06; FVER-007/009/010/011/012 сохраняются без переоценки здесь. Overall остаётся IN_PROGRESS до checkpoint и 06.

### EVD-R14-012 — checkpoint phase-9

- Checkpoint `checkpoint_phase-9.yaml` создан после сверки EVD-R14-007…011 и phase-9 entries в утверждённом plan r14. Tasks 9.1…9.7 COMPLETE; ledger покрывает 97/97 active AC, 76 supplementary validations и 21 regression control без дублирования; все 45 phase artifacts существуют.
- Phase validation evidence из EVD-R14-011: 75/75 automated AC subtests Run+Pass, zero SKIP/FAIL; AC-DOC-003 подтверждён отдельной static validation. R12 invalidation и итоговые phase dispatcher/race checks имеют PASS evidence. Новые тесты и команды в этом turn не запускались.
- Checkpoint: COMPLETE / APPROVED по уже одобренному execution plan; approval не распространяется на независимые FVER. Исторический final-verification r4 и findings не изменялись.
- Baseline task artifacts сохранён до edits: `/tmp/t63-phase9-checkpoint.E7qnLt/status.md`, `fixes-and-updates.md`, `plan.yaml`. Изменены status и добавлен checkpoint; plan и нормативные REQ/AC/CON не менялись.
- Следующий шаг — независимый 06. Overall перешёл в `IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION`; COR-FIX-019 остаётся ACTIVE, FIX-019/020 — IMPLEMENTED, не VERIFIED до evidence 06.

### EVD-R14-013 — финальная проверка и закрытие COR-FIX-019

- Этап 06 записан в [final-verification.md](final-verification.md), revision 5: ГОТОВО К ПРИЁМКЕ. Findings FVER-003/004/005/006/008/014/015 переоценены по актуальным кодовым путям и task evidence; все закрыты. FVER-001 остаётся ACCEPTED_RISK; ранее RESOLVED findings сохранены.
- Evidence reused: EVD-R14-007…012, task-9.1/9.2/9.3 logs и `/tmp/t63-phase9-scenarios.log`. Проверены task inputs и текущая git-дельта: относящиеся production-файлы не изменены после recorded validations. Новые тесты в 06 не запускались.
- `COR-FIX-019`: CLOSED; FIX-019 и FIX-020: VERIFIED. Общий статус: COMPLETE. Ограничения FVER-001 и отсутствие production rollout сохраняются.
- Baseline до правок этого turn: `/tmp/t63-phase9-checkpoint.E7qnLt`; итоговый отчёт r4 сохранён внутри baseline до добавления revision 5.
