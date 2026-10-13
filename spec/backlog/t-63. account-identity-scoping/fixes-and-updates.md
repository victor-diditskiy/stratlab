# Доработки: Принадлежность счёту и изоляция процессов (t-63)

Ревизия журнала: 38
Дата обновления: 2026-10-04
Источник текущей revision: независимый D / SPEC-001 по запросу пользователя, 2026-10-04; approval T63-PROCESS-SCOPE-R34 из r35 сохраняется.
Общий статус: BLOCKED
Текущий этап: phase-11 COMPLETE/APPROVED, FIX-019/FIX-020 IMPLEMENTED; task-9.4 IN_PROGRESS. Cycle ACTIVE до 06.

### Исторические approvals revisions 1–21

Исходный источник FIX-001…011: `final-verification.md` revision 2; предыдущие approvals и D handoff сохранены ниже как история.
Решение A: APPROVED — NO_CHANGE для FIX-001…011 и FIX-012/013; requirements revision 3 сохранена.
Решение B: APPROVED — NO_CHANGE для FIX-012/013; acceptance criteria revision 3 сохранена.
Решение B: APPROVED — NO_CHANGE для всех 97 активных AC, revision 3 сохранена.
Решение C: APPROVED командой «продолжай»; constraints revision 7 записана для FIX-012/013 (предыдущая revision 6 и её approval сохранены в истории).
Решение A/B/C для FIX-014: APPROVED командой пользователя «продолжай» 2026-10-03; requirements/AC остаются r3, constraints обновлены до r8.

## 1. Входной snapshot

| Артефакт | Revision/status до corrections |
|---|---|
| proposal.md | PROPOSAL / P0; исторический источник, не переписывается |
| requirements.md | 3 / ГОТОВО К ФОРМИРОВАНИЮ AC |
| acceptance_criteria.md | 3 / ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ; based_on requirements 3 |
| constraints.md | 7 / ГОТОВО К ВЕРИФИКАЦИИ; based_on 3/3 |
| verification.md | 2 / ГОТОВО К ПЛАНИРОВАНИЮ; based_on 3/3/5 |
| plan.yaml | 2 / ГОТОВО К РЕАЛИЗАЦИИ; based_on 3/3/7/5 |
| status.md | IN_PROGRESS; revisions 2/3/3/7/5; phase-6 NOT_STARTED |
| final-verification.md | 2 / ТРЕБУЕТ ДОРАБОТКИ; 11 OPEN MAJOR |
| skills update | APPROVED по status.md и явному подтверждению пользователя |

Все четыре SHA-256 нормативных входов совпали с `plan.baseline.input_sha256`.

| Вход | SHA-256 |
|---|---|
| requirements.md | `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca` |
| acceptance_criteria.md | `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08` |
| constraints.md | `68450367324edfb5ac7c3a742ee0bd762fca5b3c827d753a9585be2cec0225c9` |
| verification.md | `f007c8ec5b48baed863efb4498a47e481f353708f582e77c3ae3c0fb40011d32` |

Существующие entities сохраняются как история реализации, их COMPLETE/PASS не объявляются новой приёмкой:

| Phase | Tasks (все COMPLETE) | Phase status | Checkpoint |
|---|---|---|---|
| phase-1 | task-1.1, task-1.2 | COMPLETE | checkpoint_phase-1.yaml: APPROVED, plan_revision 1 |
| phase-2 | task-2.1, task-2.2, task-2.3, task-2.4 | COMPLETE | checkpoint_phase-2.yaml: APPROVED, plan_revision 1 |
| phase-3 | task-3.1, task-3.2, task-3.3 | COMPLETE | checkpoint_phase-3.yaml: APPROVED, plan_revision 1 |
| phase-4 | task-4.1, task-4.2 | COMPLETE | checkpoint_phase-4.yaml: APPROVED, plan_revision 1 |
| phase-5 | task-5.1 | COMPLETE | checkpoint_phase-5.yaml: APPROVED, plan_revision 1 |

Последний approved checkpoint — `checkpoint_phase-5.yaml`; всего 5 phases, 12 tasks. В plan.approval.plan
осталась историческая формулировка ожидания approval; последующие approvals зафиксированы в status/checkpoints
и уже оценены этапом 06. В этом проходе история не подгоняется. VER-002 остаётся редакционным MINOR
в verification revision 2; учесть на C/D, не превращать его молча в изменение требований.

### 1.1. Граница изменений и новый снимок

- HEAD: `f7372ac837105dd6ec095d23d6e2670d5012870a`; implementation commit range отсутствует.
- Исходный pre-t63 dirty snapshot отсутствует: FVER-001 ACCEPTED_RISK по решению пользователя. Это исключение сохраняется; происхождение старых hunks не считается доказанным.
- До создания журнала зафиксирован **pre-correction** снимок текущих 124 write artifacts плана и 15 документов t-63: всего 139 файлов. Это исходная точка будущих corrections, не восстановление pre-t63 snapshot.
- Время снимка (UTC): `2026-10-02T12:33:44.934920+00:00`.
- Архив: `/tmp/t63-corrections-baseline-qdueif4r/files.tar.gz`.
- SHA-256 архива: `bd1759018a91a482aea9f3103d506c024cf7a1662ec9dcd5734533d561803395`.
- Манифест с SHA-256 каждого файла: `/tmp/t63-corrections-baseline-qdueif4r/manifest.json`; git inventory: `/tmp/t63-corrections-baseline-qdueif4r/git-status.txt`.
- Git inventory содержит 324 записи в разрешённой области. Пути с ограниченным доступом исключены; их содержимое не читалось и в архив не включалось.
- Все 124 planned artifacts существуют. В потенциальном correction surface уже есть modified tracked файлы и untracked созданные файлы; исходное содержимое каждого сохранено, а не присвоено t-63 по признаку dirty.
- Архив в `/tmp` локальный и временный. Перед execution проверить наличие, checksum и дельту относительно него; новые пользовательские изменения сохранить и отдельно согласовать при неразделимом пересечении. Если архив утрачен, не утверждать доказанную сохранность этого baseline.
- До approval C (journal r1–r4) менялся только журнал. После approval C в r5 изменены журнал и constraints r6; код, tests, migrations, requirements/AC, plan/status/checkpoints и final-verification сохранены.

### 1.2. Допустимые источники и исключения

- FVER-003…013: OPEN / MAJOR / IMPLEMENTATION → FIX-001…011 соответственно.
- FVER-001: ACCEPTED_RISK → перенос ограничения baseline; code correction не создаётся. Новый снимок не закрывает этот finding.
- FVER-002: RESOLVED → test DB precondition уже проверена этапом 06 с использованием разрешённого подключения из testing.md; code correction не создаётся.
- Никакой новый продуктовый scope не добавлен. Ни один OPEN finding не исключён как PRE_EXISTING без evidence.
- 69 различных команд этапа 06 завершились exit 0, но AC = 17 PASS / 21 FAIL / 59 PARTIAL. Это RECORDED evidence входного отчёта, не новый запуск и не основание закрыть findings.

## 2. Реестр corrections

FIX-001…011 по источнику final-verification r2 имеют тип IMPLEMENTATION_ONLY и severity MAJOR. Outcomes/routing
A одобрены; FIX-001…013 остаются PLANNED по correction plan E. FIX-014 имеет статус APPROVED, но не PLANNED:
для него обязательны независимая verification D и correction plan E. Это не разрешение execution. A/B/C для
FIX-001…013 завершены на constraints r7; новый C FIX-014 записан в r8. Один source finding соответствует
одному реестровому item; это не обещание одной implementation task на item. FVER-003 охватывает качество
evidence всех AC: его tests будут согласованы с остальными fixes при планировании, без двойной ответственности.

| FIX | Source | Outcome | Status | Plan task | Closure check |
|---|---|---|---|---|---|
| FIX-001 | FVER-003 | Доказать обязательные сценарии реальными проверками | PLANNED | task-6.1…task-6.5 | §3, FIX-001 и исходный FVER-003 |
| FIX-002 | FVER-004 | Согласовать атрибуцию и не скрывать конфликты | PLANNED | task-6.4 | §3, FIX-002 и исходный FVER-004 |
| FIX-003 | FVER-005 | Довести каноническую identity до восстановления и расчётов | PLANNED | task-6.3/task-6.4 | §3, FIX-003 и исходный FVER-005 |
| FIX-004 | FVER-006 | Сохранить локальный отказ и закрытый гейт unknown legacy | PLANNED | task-6.3/task-6.4 | §3, FIX-004 и исходный FVER-006 |
| FIX-005 | FVER-007 | Устранить инверсию блокировок identity writers | PLANNED | task-6.2 | §3, FIX-005 и исходный FVER-007 |
| FIX-006 | FVER-008 | Разрешить точный повтор сохранённой legacy-сироты | PLANNED | task-6.1/task-6.2 | §3, FIX-006 и исходный FVER-008 |
| FIX-007 | FVER-009 | Проверять противоречащих владельцев при D1 | PLANNED | task-6.1 | §3, FIX-007 и исходный FVER-009 |
| FIX-008 | FVER-010 | Сохранить доказательства всей legacy-группы при D3 | PLANNED | task-6.1 | §3, FIX-008 и исходный FVER-010 |
| FIX-009 | FVER-011 | Защитить прямые ссылки между заявкой и позицией | PLANNED | task-6.2/task-6.3 | §3, FIX-009 и исходный FVER-011 |
| FIX-010 | FVER-012 | Не терять ошибки реального перечисления конфигов | PLANNED | task-6.5 | §3, FIX-010 и исходный FVER-012 |
| FIX-011 | FVER-013 | Донести диагностику пропусков и дублей до bootstrap | PLANNED | task-6.5 | §3, FIX-011 и исходный FVER-013 |
| FIX-014 | status blocker task-6.3 + user decision | Guarded compatibility adapter raw position IDs → persisted OrderRef | APPROVED | D r6 → E follow-up | §12, AC/CON test oracles, далее новая независимая final verification |

Полные REQ/AC/CON/task связи и evidence каждого item приведены ниже; source — неизменённый отчёт revision 2.

## 3. Impact decisions

### 3.1. Таблица требований A — одобрена

| FIX | REQ impact | Proposed delta / no-change | Downstream impact |
|---|---|---|---|
| FIX-001 | NO_CHANGE — REQ-FUNC-011/012; REQ-INV-004/005; REQ-DATA-012/014/015; REQ-CONC-001–006; REQ-REC-004/007/008/009; REQ-ERR-002/004/005/006; REQ-COMP-004 | Доказать обязательные сценарии реальными проверками; реализовать уже требуемый outcome | B: полная матрица 97 AC и недостающих outcomes; C: существующие test seams и необходимые уточнения; E: обязательные tests вместе с production changes, отдельные test-only задачи только с конкретными artifacts. |
| FIX-002 | NO_CHANGE — REQ-FUNC-011/012; REQ-INV-004; REQ-DATA-012/016; REQ-ERR-002/003; REQ-NFR-001 | Согласовать атрибуцию и не скрывать конфликты; реализовать уже требуемый outcome | B: cases order/comment, O/E, outage и все поля trade content; C: propagation typed errors и граница segment creation; E: book/store и их consumers/tests атомарно. |
| FIX-003 | NO_CHANGE — REQ-DATA-011/016; REQ-REC-007/009; REQ-COMP-003/004 | Довести каноническую identity до восстановления и расчётов; реализовать уже требуемый outcome | B: durable restart/early evidence/entry-exit/монотонность; C: полный список consumers и переходов refs; E: совместимая смена interfaces, mocks и tests. |
| FIX-004 | NO_CHANGE — REQ-REC-008/009; REQ-ERR-006; REQ-INV-004; REQ-ERR-004 | Сохранить локальный отказ и закрытый гейт unknown legacy; реализовать уже требуемый outcome | B: активная A/независимая B, повторные snapshots, refs-only, restart и pre/post-RPC; C: владельцы gate/error path; E: guards и consumers вместе с тестами. |
| FIX-005 | NO_CHANGE — REQ-CONC-003/004/006; REQ-DATA-011/015; REQ-ERR-004; REQ-NFR-001 | Устранить инверсию блокировок identity writers; реализовать уже требуемый outcome | B: совместимая и конфликтующая конкуренция с barriers; C: полный lock graph и external transaction; E: единый writer protocol и integration tests. |
| FIX-006 | NO_CHANGE — REQ-REC-004/005; REQ-DATA-006; REQ-ERR-002/003 | Разрешить точный повтор сохранённой legacy-сироты; реализовать уже требуемый outcome | B: exact/changed/new/cross-account orphan matrix; C: атомарный replay guard и lock order вместе с FIX-005; E: stores и migration-based tests. |
| FIX-007 | NO_CHANGE — REQ-DATA-005/006/007; REQ-COMP-001; REQ-DOC-001 | Проверять противоречащих владельцев при D1; реализовать уже требуемый outcome | B: противоречия position/run для orders/trades и orphan positive control; C: migration change surface/rollout; D: решение о новой verification при изменении rollout; E: миграции и fixtures. |
| FIX-008 | NO_CHANGE — REQ-DATA-006/007/013/016; REQ-REC-007/009; REQ-COMP-003 | Сохранить доказательства всей legacy-группы при D3; реализовать уже требуемый outcome | B: обе очередности источников, owner/1:1 conflicts и unknown controls; C: grouping/rollout совместно с FIX-007; E: D3 и независимые readers. |
| FIX-009 | NO_CHANGE — REQ-DATA-004; REQ-INV-004; REQ-CONC-002; REQ-SEC-002 | Защитить прямые ссылки между заявкой и позицией; реализовать уже требуемый outcome | B: direct link/ref negative matrix и валидные controls; C: atomic owner checks; E: store writers, consumers и tests. |
| FIX-010 | NO_CHANGE — REQ-FUNC-001/002/003/004; REQ-ERR-001; REQ-STATE-005 | Не терять ошибки реального перечисления конфигов; реализовать уже требуемый outcome | B: ошибки enumeration после Stat и empty controls; C: production seam и возможная новая verification; E: loader/adapter/bootstrap tests. |
| FIX-011 | NO_CHANGE — REQ-FUNC-001/003/004/005; REQ-OBS-003; REQ-SEC-002 | Донести диагностику пропусков и дублей до bootstrap; реализовать уже требуемый outcome | B: capture diagnostics всех исходов вместе с нулевыми foreign effects; C: owner диагностических outcomes и wiring; E: loader/apply и tests. |

Для всех items **before → after нормативного поведения: без изменения**. Меняется реализация/доказательство
соответствия. Requirements revision 3 сохраняется. DEC-001…009 и границы t-53/t-58/t-59/t-61/t-65 не меняются.
Нет продуктового вопроса, требующего выбрать новое поведение. NO_CHANGE требований не означает NO_CHANGE
CON/change surface или разрешение reuse verification. Анализ AC и технический impact C одобрены; §3.7–3.11 перенесены в constraints r6, D ещё не выполнен.

### FIX-001 — Доказать обязательные сценарии реальными проверками

- Source/evidence: FVER-003 из final-verification revision 2; INSPECTED: internal/trading_robot/position/account_identity_test.go:16; internal/store/order_identity_store_test.go:43; internal/store/account_identity_integration_test.go:282; internal/di/account_identity_integration_test.go:93.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: Тестовое имя и успешный запуск использованы как доказательство AC, хотя fixture и вызванный production-путь не создают его предусловий. В частности, конструктор OrderRef заменяет проверку книги, ручной StopCancel — исчерпание trade persistence, последовательные вызовы — конкурентное пересечение. Это дефект tests/evidence, а не отсутствие требуемого поведения в спецификации.
- Required outcome: Каждый из 97 активных AC получает доказательство своего полного oracle; негативные сценарии включают валидный контроль и неизменность защищаемого состояния. Тесты конкуренции задают пересечение, а offline integration проходит bootstrap, события, restart/recovery, runs/leases и gauges двух сборок.
- Included/excluded scope: Включены fixtures, assertions, cleanup и wiring тестов, отмеченных в FVER-003 и per-AC разделах отчёта, а также validation mapping новых задач. Исключены переименование тестов как замена проверке, снижение oracle и переписывание старых PASS/checkpoints.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. Перечисленные REQ уже требуют отказа до эффекта, сохранения истории, атомарности, восстановления, retry/cancellation и полного D3. Раздел 1 AC дополнительно требует валидный контроль, наблюдаемый эффект, новый экземпляр при restart и управляемую конкуренцию. Ослаблять эти контракты или создавать новые продуктовые требования ради тестов не нужно.
- Ключевые REQ: REQ-FUNC-011/012; REQ-INV-004/005; REQ-DATA-012/014/015; REQ-CONC-001–006; REQ-REC-004/007/008/009; REQ-ERR-002/004/005/006; REQ-COMP-004.
- Source mapping REQ/AC/CON/прежние tasks: REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004, REQ-INV-005, REQ-DATA-014, REQ-DATA-015, REQ-CONC-002, REQ-CONC-001, REQ-STATE-001, REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003, REQ-CONC-003, REQ-CONC-004, REQ-ERR-002, REQ-CONC-006, REQ-DATA-012, REQ-ERR-006, REQ-DATA-011, REQ-REC-007, REQ-DATA-016, REQ-REC-004, REQ-DATA-006, REQ-REC-009, REQ-REC-008, REQ-ERR-003, REQ-ERR-004, REQ-ERR-005, REQ-COMP-003, REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001; AC-HAPPY-004, AC-DATA-010, AC-DATA-012, AC-CONC-003, AC-CONC-004, AC-CONC-006, AC-CONC-008, AC-CONC-009, AC-CONC-010, AC-REC-002, AC-REC-004, AC-REC-007, AC-REC-008, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-ERR-010, AC-ERR-011, AC-ERR-012, AC-ERR-014, AC-COMP-004, AC-COMP-005; CON-TEST-001, CON-TEST-002, CON-TEST-003; task-2.1, task-2.2, task-3.1, task-3.2, task-3.3.
- AC impact: **NO_CHANGE (B APPROVED)**. Все недостающие предусловия, positive/negative outcomes и уровни уже заданы в активных AC и общих правилах §1/7/16. Меняется тестовое доказательство, не нормативный сценарий. Покрытие: Все 97 активных AC; полный inventory §3.5.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `internal/trading_robot/position/account_identity_test.go`, `internal/store/order_identity_store_test.go`, `internal/store/account_identity_integration_test.go`, `internal/di/account_identity_integration_test.go`, `internal/trading_robot/position/order_apply_test.go`, `internal/trading_robot/position/trade_apply_test.go`, `internal/di/robot_process_test.go`.
- Risk/rollout: Слишком широкий helper может снова скрыть отсутствующий путь, а общая test DB — внести зависимости между тестами. Проверять cleanup до Close, независимые readers и конкретные effects. Это реестровая группа; этап E разложит её на атомарные задачи вместе с соответствующими исправлениями, а не в одну задачу «проверить всё».
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Повторить все 97 AC по полным outcomes. Reviewer должен увидеть branch и эффект, а не делегирование постороннему helper. Не заменять отсутствующие cases race/stress/green exit.
- Downstream: B: полная матрица 97 AC и недостающих outcomes; C: существующие test seams и необходимые уточнения; E: обязательные tests вместе с production changes, отдельные test-only задачи только с конкретными artifacts.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-002 — Согласовать атрибуцию и не скрывать конфликты

- Source/evidence: FVER-004 из final-verification revision 2; INSPECTED: internal/trading_robot/position/trade_apply.go:90; internal/trading_robot/position/trade_apply.go:140; internal/trading_robot/position/order_apply.go:157; internal/store/order_identity_store.go:162.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: Каскад local order → comment выбирает первый источник вместо согласования доступных источников. Lookup error теряет классификацию, сегмент создаётся до отказной проверки, а symbol события заменяется symbol позиции перед сравнением trade content. Поэтому даже строгий store не видит исходное противоречие.
- Required outcome: Все доступные источники проверяются до link/fill/gates/создания сегмента. Conflict, not-found, допустимый replay и инфраструктурная ошибка различимы. Изменённый symbol и другие существенные поля входного trade не маскируются. Ранний валидный факт при отсутствии payload остаётся допустимым.
- Included/excluded scope: Включены live/recovery attribution, typed lookup, передача исходного trade content и порядок effects. Исключены новый raw inbox, выбор приоритетного владельца при конфликте и blanket-запрет ранних событий.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. REQ-FUNC-012 прямо требует совпадения order/comment; REQ-INV-004 и REQ-FUNC-011 запрещают ранний эффект при недостоверной identity; REQ-DATA-012 включает symbol в сравнение повтора; REQ-ERR-002 запрещает обход конфликтов fallback/retry. Меняется исполнение этих правил, не правила.
- Ключевые REQ: REQ-FUNC-011/012; REQ-INV-004; REQ-DATA-012/016; REQ-ERR-002/003; REQ-NFR-001.
- Source mapping REQ/AC/CON/прежние tasks: REQ-FUNC-012, REQ-ERR-002, REQ-INV-004, REQ-CONC-004, REQ-DATA-016, REQ-ERR-003, REQ-FUNC-011, REQ-NFR-001; AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-SEC-006, AC-DATA-014; CON-DATA-007, CON-ERR-001, CON-SEC-002, CON-PERF-001; task-3.1, task-2.1.
- AC impact: **NO_CHANGE (B APPROVED)**. ERR-006/007/008 требуют отказа без effects и сохранения класса ошибки; DATA-014 явно включает symbol и все существенные поля. Ранний допустимый факт сохраняется HAPPY-004, отсутствие состояния при отказе — SEC-006. Покрытие: AC-HAPPY-004, AC-DATA-014, AC-DATA-015, AC-EDGE-005, AC-EDGE-007, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-SEC-006, AC-NFR-002.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `internal/trading_robot/position/trade_apply.go`, `internal/trading_robot/position/order_apply.go`, `internal/store/order_identity_store.go`, `internal/trading_robot/position/account_identity_test.go`, `internal/trading_robot/position/shared.go`, `internal/store/order_identity_store_test.go`.
- Risk/rollout: Нельзя исправить конфликт запретом всех comment-only событий: это нарушит ранний путь t-42. Инфраструктурный fallback допустим только при независимом подтверждении всех требуемых identities по REQ-ERR-002, а не как автоматическое продолжение после любой ошибки.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Live и recovery cases local-order/comment conflict, O/E conflict, outage и ранний event должны сохранить снимки aliases/facts/обеих позиций/gates/segments; ошибка должна дойти до caller.
- Downstream: B: cases order/comment, O/E, outage и все поля trade content; C: propagation typed errors и граница segment creation; E: book/store и их consumers/tests атомарно.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-003 — Довести каноническую identity до восстановления и расчётов

- Source/evidence: FVER-005 из final-verification revision 2; INSPECTED: internal/trading_robot/position/book_recovery.go:258; internal/trading_robot/position/trade_apply.go:309; internal/trading_robot/position/trade_apply.go:429; internal/store/order_store.go:161; internal/store/position_store.go:451.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: Новая canonical identity существует в persistence, но часть recovery и финансовых consumers продолжает использовать materialized payload и raw ID. У evidence без payload нет полного пути до потребителя; переход RevertClosing очищает только прежнее представление ссылки.
- Required outcome: Доказанные E-only и O/E читаются и восстанавливаются как одна заявка, включая evidence до payload. Классификация entry/exit и суммы используют доказанную identity; наблюдавшийся fill не теряется. Переходы позиции поддерживают согласованные raw/canonical refs без stale close ref.
- Included/excluded scope: Включены KnownOrder/OrderRef consumers, read models, recovery, fill classification и очистка ссылки при существующем переходе. Исключены новые финансовые формулы, полный decimal repair, новые position status arbitration и guessed aliases unknown legacy.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. REQ-DATA-011 требует сохранения ранней связи без вымышленных payload; REQ-REC-007 — восстановления после restart; REQ-REC-009 — той же identity в классификации fills. REQ-COMP-003 сохраняет монотонность и формулы. Нового поведения или восстановления unknown legacy не требуется.
- Ключевые REQ: REQ-DATA-011/016; REQ-REC-007/009; REQ-COMP-003/004.
- Source mapping REQ/AC/CON/прежние tasks: REQ-DATA-011, REQ-REC-007, REQ-DATA-016, REQ-REC-009, REQ-COMP-003, REQ-DATA-013; AC-REC-002, AC-REC-007, AC-COMP-004, AC-DATA-015; CON-ARCH-002, CON-DATA-008, CON-DATA-010; task-3.1, task-3.2.
- AC impact: **NO_CHANGE (B APPROVED)**. REC-002/007 уже требуют durable evidence и новую книгу; DATA-015 включает E-only result/refs; COMP-004 — aliases, decimal max и single apply. Stale close ref проверяется как реализация согласованного перехода/ссылок в SEC-004 и CON-ARCH-002, не новый статус позиции. Покрытие: AC-HAPPY-003, AC-DATA-008, AC-DATA-013, AC-DATA-015, AC-REC-002, AC-REC-007, AC-COMP-004, AC-COMP-005, AC-SEC-004, AC-DOC-003.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `internal/trading_robot/position/book_recovery.go`, `internal/trading_robot/position/trade_apply.go`, `internal/store/order_store.go`, `internal/store/position_store.go`, `internal/trading_robot/position/shared.go`, `internal/trading_robot/position/trade_recovery.go`, `internal/trading_robot/position/account_identity_test.go`, `internal/store/order_identity_store_test.go`.
- Risk/rollout: Изменение представления ссылки не должно дать повторный apply или обнулить сохранённые суммы по неполному набору. Поддержать существующие audit и исходные raw refs в рамках контрактов; изменение схемы/consumer surface отдельно анализируется на C.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Реальная новая книга после E-only→O/E→restart, раннего evidence до payload и RevertClosing: один canonical факт, корректный entry/exit/size, отсутствие stale ref и вымышленных payload полей.
- Downstream: B: durable restart/early evidence/entry-exit/монотонность; C: полный список consumers и переходов refs; E: совместимая смена interfaces, mocks и tests.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-004 — Сохранить локальный отказ и закрытый гейт unknown legacy

- Source/evidence: FVER-006 из final-verification revision 2; INSPECTED: internal/trading_robot/position/book_recovery.go:258; internal/trading_robot/position/order_apply.go:31; internal/trading_robot/position/book.go:950; internal/store/order_identity_store.go:131; internal/trading_robot/position/trade_apply.go:147.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: Recovery helper подавляет ошибку как best-effort, общий success-path снимает reconciled без проверки каждой позиции, а applyTrade отправляет уже классифицированный legacy refusal в общую fatal-ветку. CheckLegacyPosition не охватывает все сохранённые refs.
- Required outcome: Активная позиция с unknown source/refs остаётся not_reconciled во всех live/recovery/restart путях; open/close и прямой executor не отправляют RPC. Неполнота доходит до caller и диагностики. Независимая позиция продолжает работу. После уже состоявшегося RPC сохраняется Critical без повторного Place.
- Included/excluded scope: Включены проверки source/refs, propagation refusal, все пути снятия гейта и классификация escalation. Исключены repair API/daemon, угадывание типа, force-ready, глобальная блокировка счёта и изменение существующего infra retry budget.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. DEC-009 уже принят. REQ-ERR-006 прямо требует отказ до эффекта и RPC, сохранение закрытого гейта после restart, отсутствие нового retry/fatal процесса и продолжение независимых позиций. REQ-REC-009 запрещает перерасчёт неполных sums; менять принятый риск RISK-008 не нужно.
- Ключевые REQ: REQ-REC-008/009; REQ-ERR-006; REQ-INV-004; REQ-ERR-004.
- Source mapping REQ/AC/CON/прежние tasks: REQ-REC-008, REQ-REC-009, REQ-ERR-006, REQ-DATA-016, REQ-ERR-002; AC-REC-008, AC-ERR-014; CON-ERR-003, CON-DATA-013; task-3.1, task-3.2.
- AC impact: **NO_CHANGE (B APPROVED)**. REC-008 и ERR-014/015 явно задают closed gate, A/B isolation, restart, отсутствие transient retry/fatal и прямой execution guard; post-RPC Critical остаётся отдельным ERR-009. Покрытие: AC-CONC-010, AC-REC-008, AC-ERR-009, AC-ERR-014, AC-ERR-015, AC-SEC-005, AC-DOC-004.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `internal/trading_robot/position/book_recovery.go`, `internal/trading_robot/position/order_apply.go`, `internal/trading_robot/position/book.go`, `internal/store/order_identity_store.go`, `internal/trading_robot/position/trade_apply.go`, `internal/trading_robot/position/book_reconciled_test.go`, `internal/trading_robot/position/account_identity_test.go`, `internal/trading_robot/executor/executor.go`, `internal/trading_robot/executor/executor_test.go`.
- Risk/rollout: Нельзя спутать отказ до RPC с отказом persistence после RPC: у них разные существующие последствия. Нельзя разрешить open/close успешным пустым snapshot или блокировать независимые/закрытые позиции без спорной связи.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Активная A с unknown и независимая B: повторные snapshots/prereplay/restart не открывают A, open/close RPC A=0, B продолжает; refusal не вызывает root cancellation. Отдельно проверить закрытую history и refs без source parent.
- Downstream: B: активная A/независимая B, повторные snapshots, refs-only, restart и pre/post-RPC; C: владельцы gate/error path; E: guards и consumers вместе с тестами.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-005 — Устранить инверсию блокировок identity writers

- Source/evidence: FVER-007 из final-verification revision 2; INSPECTED: internal/store/order_store.go:91; internal/store/order_identity_store.go:206; internal/store/account_scope.go:26.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: CreateOrderRef блокирует родителя до вызова общего evidence writer, тогда как этот writer начинает с typed key locks. Каждый локальный участок выглядит атомарным, но композиция даёт цикл ожидания между согласованными операциями.
- Required outcome: Early evidence, materialization, linking и trade arbitration следуют единому согласованному порядку; совместимые конкурентные входы не создают обнаруженную инверсию. Ответ соответствует commit, внешняя транзакция не фиксируется отдельно, broker RPC не удерживает DB locks.
- Included/excluded scope: Включены порядок захвата в связанных writer entrypoints и детерминированные проверки обоих порядков выполнения. Исключены глобальный/account-wide торговый lock и повторное размещение как способ скрыть deadlock.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. REQ-CONC-003/004 требуют одного сохранённого результата либо различимого конфликта, а REQ-DATA-015 сохраняет внешнюю транзакцию. Конкретный общий порядок уже задан CON-CONC-002/003. Требуется привести entrypoints к нему; новый продуктовый контракт блокировок не вводится.
- Ключевые REQ: REQ-CONC-003/004/006; REQ-DATA-011/015; REQ-ERR-004; REQ-NFR-001.
- Source mapping REQ/AC/CON/прежние tasks: REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011, REQ-ERR-002; AC-CONC-005, AC-CONC-006; CON-CONC-002, CON-CONC-003; task-3.1.
- AC impact: **NO_CHANGE (B APPROVED)**. CONC-005/006 уже задают overlap, оба результата и durable reader; DATA-012 — внешний rollback. Общий lock order является средством CON-CONC-002/003, а не новым AC или latency SLA. Покрытие: AC-DATA-012, AC-CONC-005, AC-CONC-006, AC-CONC-007, AC-CONC-008, AC-ERR-009, AC-NFR-001.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `internal/store/order_store.go`, `internal/store/order_identity_store.go`, `internal/store/account_scope.go`, `internal/store/finam_trade.go`, `internal/store/order_identity_store_test.go`, `internal/store/account_identity_integration_test.go`.
- Risk/rollout: Исправление одного entrypoint недостаточно: требуется проверить вызывающие методы, external transaction и parent/identity/payload locks. Сохранить текущую обработку настоящих инфраструктурных сбоев, не обещая отсутствия любых возможных DB deadlocks вне этого протокола.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Детерминированный barrier-тест early evidence vs late CreateOrder в обоих порядках; отсутствие deadlock, одна identity, каждый успешный ответ соответствует commit. Проверить, что исправление не создаёт повторный RPC.
- Downstream: B: совместимая и конфликтующая конкуренция с barriers; C: полный lock graph и external transaction; E: единый writer protocol и integration tests.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-006 — Разрешить точный повтор сохранённой legacy-сироты

- Source/evidence: FVER-008 из final-verification revision 2; INSPECTED: internal/store/finam_trade.go:85; internal/store/order_store.go:91.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: Проверка родителей новой записи выполняется до определения, что передан точный повтор уже сохранённой legacy-сироты. Отсутствующий parent прерывает операцию раньше допустимого no-op, а существующая fixture содержит родителей и не проверяет исключение.
- Required outcome: Существующая legacy-сирота доступна своему account; точный повтор после проверки исходных ссылок/содержимого не меняет историю, aliases, fills и gates. Новый orphan, changed replay и чужой account получают отказ.
- Included/excluded scope: Включены replay arbitration order/trade и реальные pre-migration orphan fixtures. Исключены создание фиктивных parents, late attribution и доверие входному флагу legacy.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. REQ-REC-004 явно допускает scoped чтение и точный no-op без родителей; REQ-REC-005 отдельно запрещает расширять исключение на новый факт или изменение attribution. Реализация должна различить эти ветки без изменения гарантии целостности.
- Ключевые REQ: REQ-REC-004/005; REQ-DATA-006; REQ-ERR-002/003.
- Source mapping REQ/AC/CON/прежние tasks: REQ-REC-004, REQ-DATA-006, REQ-REC-009; AC-REC-004; CON-DATA-003, CON-DATA-013; task-3.1, task-3.2.
- AC impact: **NO_CHANGE (B APPROVED)**. REC-004 задаёт настоящий orphan/no-op без parents/apply/gates; REC-005/006 различают changed replay и новый INSERT. Нельзя закрывать их одним typed lifecycle с валидными parents. Покрытие: AC-DATA-002, AC-REC-004, AC-REC-005, AC-REC-006.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `internal/store/finam_trade.go`, `internal/store/order_store.go`, `internal/store/order_identity_store.go`, `internal/store/order_identity_store_test.go`, `internal/store/account_identity_migration_test.go`, `internal/trading_robot/position/account_identity_test.go`.
- Risk/rollout: Перестановка проверок не должна дать универсальный bypass parent validation. Исключение подтверждается сохранённой историей, scope и полным совпадением, а не запросом caller.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Настоящая legacy orphan fixture до migration: scoped read и exact replay дают no-op; changed replay отказывает; история/refs/aliases/gates неизменны, новый orphan не допускается.
- Downstream: B: exact/changed/new/cross-account orphan matrix; C: атомарный replay guard и lock order вместе с FIX-005; E: stores и migration-based tests.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-007 — Проверять противоречащих владельцев при D1

- Source/evidence: FVER-009 из final-verification revision 2; INSPECTED: migrations/20261001000001_t63_account_identity.sql:39; internal/store/account_identity_migration_test.go:68.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: После назначения одного account сравнение только account факта и robot становится недостаточным: одинаковый account скрывает несовпадающие robot владельцы position/run. SQL string test не исполняет миграцию на противоречащем графе.
- Required outcome: D1 отклоняет order/trade с существующими position/run другого робота даже в одном account, полностью откатывая операцию. Отсутствующий parent сам по себе не блокирует backfill; исходная история сохраняется.
- Included/excluded scope: Включены существующие parent edges, реальная миграционная fixture и отказ запуска при failure. Исключены перенос владельца, удаление истории, production migration и расследование исторической принадлежности.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. REQ-DATA-007 требует отказа при противоречащих существующих связях, а REQ-DATA-006 сохраняет отсутствующих родителей. Это уже различённые требования; не требуется историческое расследование account или новый запрет сирот.
- Ключевые REQ: REQ-DATA-005/006/007; REQ-COMP-001; REQ-DOC-001.
- Source mapping REQ/AC/CON/прежние tasks: REQ-DATA-007, REQ-COMP-001; AC-DATA-003; CON-DATA-004, CON-DATA-003; task-2.1.
- AC impact: **NO_CHANGE (B APPROVED)**. DATA-003 прямо требует существующих несовместимых владельцев одного account; DATA-002 даёт orphan positive control, COMP-002 — закрытый start gate. SQL string inspection не заменяет заданный store-integration. Покрытие: AC-DATA-001, AC-DATA-002, AC-DATA-003, AC-DATA-004, AC-DATA-017, AC-COMP-001, AC-COMP-002, AC-COMP-003, AC-DOC-001.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `migrations/20261001000001_t63_account_identity.sql`, `internal/store/account_identity_migration_test.go`, `internal/di/account_identity_integration_test.go`, `docs/robot/account-identity-rollout.md`.
- Risk/rollout: Фактический deployment миграций не установлен и production не исследуется. На C выбрать допустимый correction rollout: нельзя считать правку уже применённого SQL достаточным восстановлением. При новых фактах действует forward-fix/runbook, не destructive down.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Реальный D1 на legacy fixtures R1/R2 одного account для orders и trades, position и run: контролируемый отказ и полный rollback; orphan positive control проходит.
- Downstream: B: противоречия position/run для orders/trades и orphan positive control; C: migration change surface/rollout; D: решение о новой verification при изменении rollout; E: миграции и fixtures.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-008 — Сохранить доказательства всей legacy-группы при D3

- Source/evidence: FVER-010 из final-verification revision 2; INSPECTED: migrations/20261001000002_t63_broker_identity.sql:69.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: Выбор первичного payload по времени одновременно используется для выбора typed aliases. Это смешивает два разных решения: представитель payload может не содержать доказанный O другой строки группы; совместимость владельцев группы отдельно не проверяется.
- Required outcome: Совместимые (O,E) и (E,E) в любой временной очередности дают одну identity с доказанными O/E и сохранёнными source UUID/payload. Противоречия typed 1:1 или владельцев группы дают отказ; unknown raw не получает выдуманный тип.
- Included/excluded scope: Включены D3 grouping, проверка evidence/parents группы и миграционные fixtures. Исключены эвристическое присвоение типа raw, удаление дубликатов истории и принятие последней строки как исправления финансового факта.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. REQ-DATA-016 и REQ-REC-007 требуют сохранить доказанную O/E связь, REQ-DATA-006 — исходную историю, REQ-DATA-007 — непротиворечивых владельцев. CON-DATA-013 уже задаёт отдельное grouping evidence и primary payload. Принятый DEC-009 не разрешает потерю доказанной связи.
- Ключевые REQ: REQ-DATA-006/007/013/016; REQ-REC-007/009; REQ-COMP-003.
- Source mapping REQ/AC/CON/прежние tasks: REQ-DATA-016, REQ-REC-007, REQ-REC-009, REQ-DATA-013; AC-REC-007, AC-DATA-015; CON-DATA-013, CON-DATA-010; task-3.1.
- AC impact: **NO_CHANGE (B APPROVED)**. DATA-001/015, REC-007 и COMP-004 уже требуют сохранения source/typed identity/fill. CON-DATA-013 и CON-TEST-002 уточняют несколько source rows, primary payload отдельно от evidence и max fill; обе временные очередности — регрессионные fixtures этих гарантий. Покрытие: AC-DATA-001, AC-DATA-002, AC-DATA-003, AC-DATA-015, AC-EDGE-007, AC-EDGE-009, AC-REC-007, AC-COMP-004.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `migrations/20261001000002_t63_broker_identity.sql`, `internal/store/account_identity_migration_test.go`, `internal/store/order_identity_store_test.go`, `docs/robot/account-identity-rollout.md`.
- Risk/rollout: Нельзя слить конфликтующие группы ради одной canonical записи или потерять source row при выборе primary. Deployment/forward-fix вопрос тот же, что в FIX-007; обработка уже применённой D3 требует отдельного решения C при необходимости.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Мигрировать совместимые (O,E)+(E,E) в обеих временных очередностях: одна identity с O/E, оба source UUID/payload сохранены; конфликтующие owners группы дают refusal.
- Downstream: B: обе очередности источников, owner/1:1 conflicts и unknown controls; C: grouping/rollout совместно с FIX-007; E: D3 и независимые readers.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-009 — Защитить прямые ссылки между заявкой и позицией

- Source/evidence: FVER-011 из final-verification revision 2; INSPECTED: internal/store/order_store.go:234; internal/store/position_store.go:91; internal/store/position_store.go:107; internal/store/position_store.go:426.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: Link/set-ref методы считают совпадение account достаточным правом и отдельно меняют payload либо ref, не подтверждая сохранённого robot/position owner canonical identity. Account-level FK не обеспечивает внутрисчётную принадлежность.
- Required outcome: SetPositionID и open/close ref transitions отклоняют чужую robot/position/identity в том же account без изменения обеих сторон и audit. Допустимая ссылка проходит; более поздний run того же робота для close не запрещается.
- Included/excluded scope: Включены прямые store entrypoints, сохранённые owners и согласованность payload/canonical refs/audit. Исключены перенос исторической identity, автоматическое исправление чужой ссылки и новые роли/авторизация.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. REQ-DATA-004 прямо охватывает создание/изменение и связывание позиции, включая прямые store calls; REQ-CONC-002 требует атомарности проверки и изменения. Проверка другого robot того же account — существующая обязанность, не новая модель доступа.
- Ключевые REQ: REQ-DATA-004; REQ-INV-004; REQ-CONC-002; REQ-SEC-002.
- Source mapping REQ/AC/CON/прежние tasks: REQ-DATA-004, REQ-INV-004, REQ-CONC-002; AC-DATA-009; CON-DATA-003, CON-ARCH-002; task-2.1, task-3.1.
- AC impact: **NO_CHANGE (B APPROVED)**. DATA-009 охватывает каждую create/change/link-position операцию и same-account wrong owner; DATA-007 сохраняет допустимость более позднего собственного run. SEC-004 даёт полный writer inventory с controls. Покрытие: AC-DATA-006, AC-DATA-007, AC-DATA-009, AC-DATA-016, AC-SEC-004, AC-COMP-004, AC-DOC-003.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `internal/store/order_store.go`, `internal/store/position_store.go`, `internal/store/order_identity_store.go`, `internal/store/order_identity_store_test.go`, `internal/store/position_store_closing_test.go`, `internal/store/position_store_opening_test.go`.
- Risk/rollout: Проверка только входного объекта или отдельный SELECT оставит race. Согласовать с общим lock order FIX-005 и canonical consumers FIX-003; не требовать равенства close run и position.run_id вопреки контракту.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Прямые store link и position ref transitions со своим account и чужим robot/position/identity возвращают owner conflict без изменения обеих сторон; валидная контрольная операция проходит.
- Downstream: B: direct link/ref negative matrix и валидные controls; C: atomic owner checks; E: store writers, consumers и tests.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-010 — Не терять ошибки реального перечисления конфигов

- Source/evidence: FVER-012 из final-verification revision 2; INSPECTED: internal/trading_robot/robot_config_set.go:29; internal/trading_robot/robot_config_set.go:73.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: Абстракция source умеет возвращать ошибку Glob, но production adapter использует API, скрывающее ошибки чтения каталога. Предварительный Stat не доказывает успешное последующее перечисление; fake моделирует более сильный контракт, чем adapter.
- Required outcome: Ошибка чтения каталога, включая после успешного Stat, доходит до bootstrap/main до registration/producers/runners. Достоверно пустой каталог/нет matches остаются успешным пустым набором с существующей политикой.
- Included/excluded scope: Включены OS enumeration и проверка фактической границы чтения каталога. Исключены recursive glob, watcher, manifest, package atomicity и массовая терминализация при пустом наборе.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. REQ-FUNC-002 явно различает пустой источник и ошибку обхода, REQ-ERR-001 запрещает продолжение bootstrap при недостоверном наборе. Поддержанный flat glob уже ограничен CON-CONF-002; менять формат источника или product behavior не нужно.
- Ключевые REQ: REQ-FUNC-001/002/003/004; REQ-ERR-001; REQ-STATE-005.
- Source mapping REQ/AC/CON/прежние tasks: REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005; AC-ERR-001; CON-CONF-002, CON-LIFE-001; task-1.2, task-2.2.
- AC impact: **NO_CHANGE (B APPROVED)**. ERR-001 уже включает ошибку обхода и injected файловый adapter; реальная enumeration boundary после успешного Stat — способ достичь существующего сценария, не новый oracle. EDGE-001/002 сохраняют допустимость пустого/foreign-only набора. Покрытие: AC-HAPPY-002, AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-ERR-002, AC-ERR-003, AC-ERR-004, AC-ERR-013.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `internal/trading_robot/robot_config_set.go`, `internal/trading_robot/robot_config_set_test.go`, `internal/di/robot_process.go`, `internal/di/robot_process_test.go`, `cmd/trading_robot/main_test.go`.
- Risk/rollout: Тест через chmod может зависеть от прав процесса; нужен контролируемый production seam, проверяемый на C, а не новый fake, минующий дефектный adapter. Не меняется различие empty и config_missing.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Injected failure именно на границе production enumeration после успешного Stat: error до main, ноль registrations/producers/runners; достоверный пустой каталог отдельно проходит.
- Downstream: B: ошибки enumeration после Stat и empty controls; C: production seam и возможная новая verification; E: loader/adapter/bootstrap tests.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### FIX-011 — Донести диагностику пропусков и дублей до bootstrap

- Source/evidence: FVER-013 из final-verification revision 2; INSPECTED: internal/trading_robot/robot_config_set.go:97; internal/trading_robot/robot_config_set.go:106; internal/di/robot_process.go:632.
- Type/severity/status: IMPLEMENTATION_ONLY / MAJOR / APPROVED (outcome/routing A; следующие gates отдельно).
- Root cause: Loader отбрасывает foreign/identical duplicate outcomes, оставляя только выбранные configs. Downstream consumer уже не может восстановить причину пустого набора или факт схлопывания дубля из этого snapshot.
- Required outcome: Mixed, foreign-only, empty и identical-duplicate наборы имеют различимые безопасные диагностические сообщения с известными account/name/UUID отдельно. Пропущенный чужой robot не регистрируется; применение использует тот же immutable snapshot.
- Included/excluded scope: Включены доставка loader outcomes и публикация диагностики. Исключены payload/credentials в логах, новые high-cardinality metric labels, повторное чтение файлов и регистрация чужого account.
- Requirements impact: **NO_CHANGE (APPROVED: «продолжай», 2026-10-02)**. REQ-FUNC-005 требует диагностику одинаковых дублей; REQ-OBS-003 — различимые foreign skip, empty и ошибки. REQ-FUNC-004 запрещает повторное чтение вместо проверенного набора. Требуется сохранить сведения о загрузке, не вводить новую бизнес-семантику.
- Ключевые REQ: REQ-FUNC-001/003/004/005; REQ-OBS-003; REQ-SEC-002.
- Source mapping REQ/AC/CON/прежние tasks: REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001, REQ-OBS-003, REQ-SEC-002; AC-HAPPY-002, AC-OBS-004; CON-OBS-002, CON-CONF-002; task-1.2, task-2.2, task-4.1.
- AC impact: **NO_CHANGE (B APPROVED)**. HAPPY-002 прямо требует диагностику дубля и skip B; OBS-004 — причины и структурные fields. EDGE-001/002 и SEC-007/OBS-005 задают empty/isolation/safe-output controls; новых metric labels не требуется. Покрытие: AC-HAPPY-002, AC-EDGE-001, AC-EDGE-002, AC-OBS-004, AC-OBS-005, AC-SEC-007.
- Constraints impact: C APPROVED, §3.7–3.11 перенесены в constraints r6; verification D ещё не выполнена.
- Verification impact: NOT_DECIDED; этап D определит REUSE либо NEW_REVISION по результатам B/C, включая test seams и rollout.
- Plan impact: ожидается FOLLOW_UP; новые task IDs, phases, artifacts и validation определяются только на E. Старые completed tasks не открываются заново.
- Affected artifacts (предварительный inventory, не разрешение на запись): `internal/trading_robot/robot_config_set.go`, `internal/di/robot_process.go`, `internal/trading_robot/robot_config_set_test.go`, `internal/di/robot_process_test.go`, `internal/di/account_identity_integration_test.go`.
- Risk/rollout: Добавление logger напрямую или outcome DTO — технический выбор этапа C; текущий A не утверждает ни один механизм. Нужно сохранить чистую валидацию и не публиковать отказ как успешное применение.
- Общая rollback-граница: не откатывать mixed worktree и историю БД; correction delta сравнивается с pre-correction snapshot. Deployment/rollback только по действующему D1; это не разрешение миграции рабочей БД.
- Closure check (из source, сохраняется для нового 06): Capture diagnostics для mixed/foreign-only/empty/duplicate наборов: известные account/name и причины различимы; регистраций B нет, immutable apply не изменён.
- Downstream: B: capture diagnostics всех исходов вместе с нулевыми foreign effects; C: owner диагностических outcomes и wiring; E: loader/apply и tests.
- History: 2026-10-02 — создан PROPOSED на A; после «продолжай» → APPROVED по outcome/routing A. Impact B подготовлен; implementation и повторная validation NOT_RUN.

### 3.2. Сквозные границы дальнейшего анализа

- FIX-001 обеспечивает доказательства для FIX-002…011 и остальных PARTIAL AC. Подмена test oracle не устраняется одним production fix; все 97 AC должны быть учтены на B/E и повторном 06.
- FIX-002/003/004/009 пересекаются в book/store refs и attribution; FIX-005 задаёт общий порядок locks для FIX-006/009. Зависимости и atomic change units формируются на E после C.
- FIX-007/008 затрагивают миграционный путь. Реальные deployment/data неизвестны; на C нельзя молча предположить, что правка старого migration SQL исправит уже применённую схему. При изменении rollout нужен новый независимый 03.
- FIX-010/011 пересекаются в loader/snapshot/bootstrap. Новый seam или DTO рассматриваются на C; положительный requirements NO_CHANGE не даёт автоматического reuse verification.
- Поле plan.execution_policy.max_phases=5 относится к исходному плану. На E явно согласовать его дельту для follow-up, не удалять/перенумеровывать прежние пять фаз ради лимита.
- Исходный исход проверки каждого FVER остаётся OPEN до независимого 06. На этапе 07 IMPLEMENTED не означает VERIFIED.

### 3.3. Анализ AC для согласования B

Входы: одобренный requirements impact A (NO_CHANGE), requirements r3, AC r3, FVER r2.
Результат: **97 NO_CHANGE; 0 REVISE, 0 ADD, 0 SUPERSEDE, 0 BLOCKED** среди активных AC.
Два tombstones — AC-EDGE-004 и AC-REC-001 — сохраняются неактивными со ссылками на замены.
Все 75 активных REQ покрыты; ссылок на несуществующие/неактивные требования в активных AC нет.
После approval B сохранены `acceptance_criteria.md` revision 3 и based_on requirements 3 без правок.

| FIX | REQ основания | AC coverage | Impact / proposed delta |
|---|---|---|---|
| FIX-001 | REQ-FUNC-011/012; REQ-INV-004/005; REQ-DATA-012/014/015; REQ-CONC-001–006; REQ-REC-004/007/008/009; REQ-ERR-002/004/005/006; REQ-COMP-004 | Все 97 активных AC; поимённо §3.5 | NO_CHANGE. Все недостающие предусловия, positive/negative outcomes и уровни уже заданы в активных AC и общих правилах §1/7/16. Меняется тестовое доказательство, не нормативный сценарий. |
| FIX-002 | REQ-FUNC-011/012; REQ-INV-004; REQ-DATA-012/016; REQ-ERR-002/003; REQ-NFR-001 | AC-HAPPY-004, AC-DATA-014, AC-DATA-015, AC-EDGE-005, AC-EDGE-007, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-SEC-006, AC-NFR-002 | NO_CHANGE. ERR-006/007/008 требуют отказа без effects и сохранения класса ошибки; DATA-014 явно включает symbol и все существенные поля. Ранний допустимый факт сохраняется HAPPY-004, отсутствие состояния при отказе — SEC-006. |
| FIX-003 | REQ-DATA-011/016; REQ-REC-007/009; REQ-COMP-003/004 | AC-HAPPY-003, AC-DATA-008, AC-DATA-013, AC-DATA-015, AC-REC-002, AC-REC-007, AC-COMP-004, AC-COMP-005, AC-SEC-004, AC-DOC-003 | NO_CHANGE. REC-002/007 уже требуют durable evidence и новую книгу; DATA-015 включает E-only result/refs; COMP-004 — aliases, decimal max и single apply. Stale close ref проверяется как реализация согласованного перехода/ссылок в SEC-004 и CON-ARCH-002, не новый статус позиции. |
| FIX-004 | REQ-REC-008/009; REQ-ERR-006; REQ-INV-004; REQ-ERR-004 | AC-CONC-010, AC-REC-008, AC-ERR-009, AC-ERR-014, AC-ERR-015, AC-SEC-005, AC-DOC-004 | NO_CHANGE. REC-008 и ERR-014/015 явно задают closed gate, A/B isolation, restart, отсутствие transient retry/fatal и прямой execution guard; post-RPC Critical остаётся отдельным ERR-009. |
| FIX-005 | REQ-CONC-003/004/006; REQ-DATA-011/015; REQ-ERR-004; REQ-NFR-001 | AC-DATA-012, AC-CONC-005, AC-CONC-006, AC-CONC-007, AC-CONC-008, AC-ERR-009, AC-NFR-001 | NO_CHANGE. CONC-005/006 уже задают overlap, оба результата и durable reader; DATA-012 — внешний rollback. Общий lock order является средством CON-CONC-002/003, а не новым AC или latency SLA. |
| FIX-006 | REQ-REC-004/005; REQ-DATA-006; REQ-ERR-002/003 | AC-DATA-002, AC-REC-004, AC-REC-005, AC-REC-006 | NO_CHANGE. REC-004 задаёт настоящий orphan/no-op без parents/apply/gates; REC-005/006 различают changed replay и новый INSERT. Нельзя закрывать их одним typed lifecycle с валидными parents. |
| FIX-007 | REQ-DATA-005/006/007; REQ-COMP-001; REQ-DOC-001 | AC-DATA-001, AC-DATA-002, AC-DATA-003, AC-DATA-004, AC-DATA-017, AC-COMP-001, AC-COMP-002, AC-COMP-003, AC-DOC-001 | NO_CHANGE. DATA-003 прямо требует существующих несовместимых владельцев одного account; DATA-002 даёт orphan positive control, COMP-002 — закрытый start gate. SQL string inspection не заменяет заданный store-integration. |
| FIX-008 | REQ-DATA-006/007/013/016; REQ-REC-007/009; REQ-COMP-003 | AC-DATA-001, AC-DATA-002, AC-DATA-003, AC-DATA-015, AC-EDGE-007, AC-EDGE-009, AC-REC-007, AC-COMP-004 | NO_CHANGE. DATA-001/015, REC-007 и COMP-004 уже требуют сохранения source/typed identity/fill. CON-DATA-013 и CON-TEST-002 уточняют несколько source rows, primary payload отдельно от evidence и max fill; обе временные очередности — регрессионные fixtures этих гарантий. |
| FIX-009 | REQ-DATA-004; REQ-INV-004; REQ-CONC-002; REQ-SEC-002 | AC-DATA-006, AC-DATA-007, AC-DATA-009, AC-DATA-016, AC-SEC-004, AC-COMP-004, AC-DOC-003 | NO_CHANGE. DATA-009 охватывает каждую create/change/link-position операцию и same-account wrong owner; DATA-007 сохраняет допустимость более позднего собственного run. SEC-004 даёт полный writer inventory с controls. |
| FIX-010 | REQ-FUNC-001/002/003/004; REQ-ERR-001; REQ-STATE-005 | AC-HAPPY-002, AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-ERR-002, AC-ERR-003, AC-ERR-004, AC-ERR-013 | NO_CHANGE. ERR-001 уже включает ошибку обхода и injected файловый adapter; реальная enumeration boundary после успешного Stat — способ достичь существующего сценария, не новый oracle. EDGE-001/002 сохраняют допустимость пустого/foreign-only набора. |
| FIX-011 | REQ-FUNC-001/003/004/005; REQ-OBS-003; REQ-SEC-002 | AC-HAPPY-002, AC-EDGE-001, AC-EDGE-002, AC-OBS-004, AC-OBS-005, AC-SEC-007 | NO_CHANGE. HAPPY-002 прямо требует диагностику дубля и skip B; OBS-004 — причины и структурные fields. EDGE-001/002 и SEC-007/OBS-005 задают empty/isolation/safe-output controls; новых metric labels не требуется. |

Coverage здесь объединяет прямое исправление и регрессионные controls; оно не утверждает, что каждый
связанный AC сломан. Точные входные verdicts FVER и требуемое доказательство приведены в §3.5.
Идентификаторы AC/REQ остаются прежними; новые task/artifact/command IDs здесь не назначаются.

### 3.4. Oracles и последствия для validation

**Новых или изменённых нормативных oracles не предлагается.** Preconditions, triggers, позитивные и
негативные исходы, уровни тестов сохраняются. Ниже — конкретизация того, как получить уже требуемое
evidence после исправлений, а не поправка текста AC или новая архитектура тестов.

| FIX / сценарий | Preconditions → trigger | Сохраняемый positive / negative oracle | Уровень и deterministic evidence |
|---|---|---|---|
| FIX-001 / качество tests | Полноценные родители/source и допустимый control → целевой production path | Все ДОЛЖЕН/НЕ ДОЛЖЕН AC; error и exit 0 сами по себе не доказывают effect | Уровень каждого AC в §3.5; assertions после завершения операции; trace scenario→test→branch→oracle |
| FIX-001 / retry, exhaustion, cancel | Подтверждённый trade → infra failure→success; отдельно все failures при живом ctx; отдельно cancel внутри wait | Одна запись без fatal; при exhaustion — завершённый process loop + degrade; при cancel — attempts прекращены без false fatal | ERR-010/011/012: component, controlled clock/barrier, реальные callbacks/loop; ручной StopCancel не заменяет exhaustion |
| FIX-001 / полный D3 | Две независимые assemblies A/B, общая *_test БД, совпадающие name/broker IDs → bootstrap→command→event→persist→новые instances | Каждый account получает ровно свой факт; раздельные robots/positions/orders/trades/runs/leases/gauges | COMP-005: e2e-offline, fake broker, независимый DB reader и RPC журнал, закрытие ресурсов в корректном порядке |
| FIX-002 / attribution | Local R1/P1 и comment R2/P2; либо противоречивые typed IDs; либо DB outage без независимого подтверждения → live/recovery | Conflict/outage различимы, обе позиции/aliases/gates/segments прежние; валидное early событие без order применяется | ERR-006/007/008, HAPPY-004, SEC-006: component + store для lookup; snapshot/spies до/после |
| FIX-002 / content | Сохранённый trade → по одному изменённому robot/position/order/symbol/side/size/price через live/recovery | Content/identity conflict, без overwrite/apply/recalc; совместимые aliases/1.0=1.00 по DATA-013 проходят | DATA-014/013: component; исходное поле event не подменяется перед guard |
| FIX-003 / durable identity | Доказанный E либо early O/E без payload → потеря памяти→late persistence/O-only trade | Одна identity и сохранённые O/E/source refs; до payload нет вымышленных quantity/status; entry/exit одинаковы | REC-002/007, DATA-015: store-integration + новая component книга без maps; persistent checkpoint |
| FIX-003 / fills и refs | Уже decimal facts и известные aliases → 1.25→1.5→1.25/replay/существующий ref transition | Fill=1.5; прежние формулы и single apply; canonical/raw refs согласованы с переходом | COMP-004, SEC-004 + CON-ARCH-002/CON-DATA-010: DB values и component outcomes; не принимать полный decimal repair t-58 |
| FIX-004 / legacy gate | Unknown active A/refs, независимая B и закрытая legacy history → snapshots/prereplay/restart/open/close | A сохраняет aggregates/status и closed gate, RPC A=0, B работает; отказ не превращается в retry/fatal; после RPC сохраняется отдельный Critical contract | REC-008/ERR-014/015/009, CONC-010: DB + component, controls и завершение concurrent calls |
| FIX-005 / locks | Независимые writers compatible/conflicting aliases → управляемый overlap в обоих порядках | Совместимые ответы соответствуют одной сохранённой identity; конфликтующий loser не возвращает false success; найденная lock inversion устранена | CONC-005…008 + CON-CONC-002/003: barriers на реальных DB границах, independent reader; race/timeout только дополнение/страховка |
| FIX-005 / external tx | Операция с существующим external-tx контрактом → rollback владельца | Ни одна её запись/alias/audit не фиксируется отдельно | DATA-012: реальные transaction и независимое чтение после rollback; не расширять на admission t-59 |
| FIX-006 / orphan | Реальная мигрированная сирота без parents → scoped read/exact replay; separately changed/new fact | Exact source replay — no-op без сегмента/apply/refs enrichment; changed/new — refusal, валидный control проходит | DATA-002, REC-004/005/006: migration fixture, DB + component; legacy marker не берётся на веру из DTO |
| FIX-007 / D1 | Существующие конфликтующие parent edges одного account → migration | Идентифицируемый refusal, сохранность истории, start gate закрыт; orphan без противоречия проходит | DATA-001/002/003, COMP-001/002: реальная migration/transaction rollback и offline gate |
| FIX-008 / D3 group | Совместимые (O,E)+(E,E) с обеими очередностями transact_at → D3; отдельно conflicting owners/1:1 | Одна identity с O/E, все source UUID/payload/refs сохранены, max fill не теряется; conflict не сливается | DATA-001/003/015, REC-007, COMP-004 + CON-DATA-013/CON-TEST-002: store fixtures + independent reader; это уже заданные grouped guarantees |
| FIX-009 / links | Валидные родители, одна чужая robot/position/identity ссылка того же account → каждый direct writer | Owner conflict без изменения payload/identity/refs/audit; свой более поздний run допустим | DATA-009/007, SEC-004: table операций, DB + positive controls, одно несовпадение на случай |
| FIX-010 / source | Stat успешен, последующее enumeration возвращает I/O error → bootstrap при старых running DB rows | Nonzero до main; registration/start=0, cleanup; настоящий empty остаётся штатным, не config_missing | ERR-001, EDGE-001/002: component injected adapter на фактической границе чтения; не fake Glob, обходящий дефектный adapter |
| FIX-011 / diagnostics | Mixed/foreign-only/empty/duplicate набор → validation→apply без повторного read | Skip/duplicate/empty различимы; account/name/UUID отдельно, B не зарегистрирован; secret marker и ID labels отсутствуют | HAPPY-002/OBS-004/SEC-007/OBS-005: capture outputs + registration/spies, барьер immutable snapshot |

Ограничения интерпретации:

- Один AC может доказываться совокупностью тестов с явной общей mapping. Не требуется искусственно собирать все варианты в одном test function; нельзя исключать ни один обязательный случай или system effect.
- FVER-003 не требует переписать все tests. Исправлять конкретные gaps, сохранять достаточное evidence; PASS AC служат controls/regression по затронутому surface. Новый 06 всё равно проверяет все 97 активных AC и closure checks, а не только новые test names.
- AC-NFR-002 задаёт серию чужих событий. Same-account identity refusal проверяется AC-SEC-006/AC-ERR-006/007; их нельзя подменить только foreign-account серией или молча изменить oracle NFR-002.
- (O,E)+(E,E) с обеими временными очередностями, refs-only unknown и RevertClosing — конкретные regression cases существующих AC+CON. Если C обнаружит необходимость нового поведения, это потребует явного возврата impact analysis, а не скрытого расширения AC.
- Exact orphan source replay и попытка typed linking unknown legacy — разные операции. Первое не дополняет identity; второе получает refusal. C должен сохранить это различие без нового источника evidence.
- Runtime tests, DB migrations и генерация на B NOT_RUN. Фактический PASS после fixes доказывается execution/новым 06; §3.5 не пересчитывает прежние verdicts.
- Устаревшее историческое замечание AC §16 о testing.md не меняет oracle: актуальный skill уже одобрен; testdb guard, *_test и запрет live/generate сохраняются. Редакционная правка AC ради этого вне correction delta B.

### 3.5. Полная матрица 97 AC

В каждой строке AC impact = **NO_CHANGE**; столбец FVER — RECORDED исходный результат revision 2.
FIX-001 обеспечивает полноту доказательств всех строк; дополнительные FIX показывают конкретный correction/regression surface.
Preconditions/trigger и исходный полный oracle остаются в acceptance_criteria.md r3; здесь указаны точные
REQ-связи, прежний уровень и необходимое evidence. Это inventory для C/E, не утверждённый correction plan.

| AC | Активные REQ | Уровень без изменения | FVER r2 | FIX coverage | Evidence после correction |
|---|---|---|---|---|---|
| AC-HAPPY-001 | REQ-INV-002, REQ-FUNC-006, REQ-DATA-001 | store-integration | PASS | FIX-001 | Повтор A: прежний UUID и одна пара; B неизменён, scoped lookup тот же. |
| AC-HAPPY-002 | REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001 | component | FAIL | FIX-001, FIX-010, FIX-011 | Barrier validation→apply, поздняя подмена и перестановки файлов; ровно две регистрации A, duplicate/skip B диагностированы. |
| AC-HAPPY-003 | REQ-FUNC-009, REQ-DATA-002, REQ-INV-003, REQ-COMP-003 | component | PARTIAL | FIX-001, FIX-003 | Оба open/close: draft/risk/request/position account A, исходные UUID comment, ровно один fake RPC. |
| AC-HAPPY-004 | REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004 | component | PARTIAL | FIX-001, FIX-002 | Настоящий order apply до runner без локального order: один сегмент и эффект; новый фасад переиспользует сегмент. |
| AC-HAPPY-005 | REQ-FUNC-007, REQ-FUNC-010, REQ-INV-001, REQ-NFR-001 | store-integration | PASS | FIX-001 | 10 A во всех пяти статусах и 3 B: account-filtered registry, count и snapshot A=10. |
| AC-STATE-001 | REQ-STATE-001, REQ-FUNC-006 | component | PARTIAL | FIX-001 | Реальный seed→store для stopped/error/pending_stop: сохранены UUID/status, runner starts=0. |
| AC-STATE-002 | REQ-STATE-001, REQ-COMP-003 | component | PARTIAL | FIX-001 | Сохранённый terminated: обычный bootstrap переводит в running с тем же UUID/историей и запускает своего runner. |
| AC-STATE-003 | REQ-STATE-002 | unit | PASS | FIX-001 | Два тика fake clock: исчезнувший UUID удаляет intent, run/lease/runner=0. |
| AC-STATE-004 | REQ-STATE-002, REQ-FUNC-007, REQ-FUNC-008 | unit | PASS | FIX-001 | Актуальный запрещающий статус отменяет restart до acquire/runner, cached status не используется. |
| AC-STATE-005 | REQ-STATE-004, REQ-INV-002, REQ-INV-003, REQ-INV-005 | store-integration | PARTIAL | FIX-001 | До новой пары создать position/order/trade/run history; обе смены account/name дают новый UUID без переноса/stop старой истории. |
| AC-STATE-006 | REQ-STATE-003, REQ-FUNC-010 | store-integration | PARTIAL | FIX-001 | Status-only, lifecycle restart и повтор seed: прежние UUID/count; существующая version не меняется. |
| AC-DATA-001 | REQ-DATA-005, REQ-DATA-006, REQ-DATA-001, REQ-COMP-001 | store-integration | PARTIAL | FIX-001, FIX-007, FIX-008 | Реальная legacy fixture четырёх таблиц/статусов, полное сравнение колонок/UUID/refs; отсутствующий и другой process account. |
| AC-DATA-002 | REQ-DATA-005, REQ-DATA-006 | store-integration | PARTIAL | FIX-001, FIX-006, FIX-007, FIX-008 | Реальная разрешавшая orphan legacy schema: order и trade с отсутствующими/оборванными parents; сохранение source без фиктивных родителей. |
| AC-DATA-003 | REQ-DATA-007, REQ-COMP-001 | store-integration | FAIL | FIX-001, FIX-007, FIX-008 | Запустить D1 на существующих несовместимых robot/position/run, включая разных роботов одного account; отказ без изменения истории. |
| AC-DATA-004 | REQ-DATA-008 | store-integration | PARTIAL | FIX-001, FIX-007 | Повторить мигратор после добавления B с совпадающими name/broker IDs; свежий reader видит исходный снимок A/B. |
| AC-DATA-005 | REQ-DATA-002, REQ-CONF-002, REQ-CONF-001 | store-integration | PARTIAL | FIX-001 | Для robots/positions/orders/trades: omitted/NULL/empty account с валидными parents и положительным контролем; нет default/частичных writes. |
| AC-DATA-006 | REQ-DATA-003, REQ-CONC-002, REQ-INV-004 | store-integration | PARTIAL | FIX-001, FIX-009 | Прямой DB INSERT: wrong robot/account и wrong run, включая тот же account; нет позиции/audit, согласованная запись проходит. |
| AC-DATA-007 | REQ-DATA-003, REQ-DATA-004 | store-integration | PARTIAL | FIX-001, FIX-009 | Старый свой run позиции и новый свой run close order/trade принимаются; position.run_id остаётся исходным. |
| AC-DATA-008 | REQ-DATA-002, REQ-DATA-009 | store-integration | PARTIAL | FIX-001, FIX-003 | Все поддержанные scoped read models/lookups: round-trip account/owner для A/B с намеренно совпадающими broker IDs. |
| AC-DATA-009 | REQ-DATA-004, REQ-INV-004, REQ-CONC-002 | store-integration | FAIL | FIX-001, FIX-009 | Каждый direct create/change/link/ref writer: одна неверная parent/identity ссылка в том же или другом account; owner conflict без изменения обеих сторон. |
| AC-DATA-010 | REQ-INV-005, REQ-DATA-014 | store-integration | PARTIAL | FIX-001 | Каждый вид run/position/order/trade/event/audit отдельно и применимые статусы; Delete/cascade не теряют историю. |
| AC-DATA-011 | REQ-DATA-014, REQ-FUNC-010, REQ-STATE-003 | store-integration | PARTIAL | FIX-001 | После допустимого Delete независимый reader: A отсутствует, count−1/snapshot согласованы; B и несвязанные facts сохранены. |
| AC-DATA-012 | REQ-DATA-015, REQ-CONC-002 | store-integration | PARTIAL | FIX-001, FIX-005 | Инвентаризированные операции с external transaction: Begin→write→Rollback, независимый reader не видит partial aliases/refs/audit. |
| AC-DATA-013 | REQ-DATA-012, REQ-REC-009, REQ-ERR-003 | component | PARTIAL | FIX-001, FIX-003 | Component live/recovery replay: доказанные aliases, 1.0/1.00 и другое receive/created_at; один факт, прежние aggregates/apply-count. |
| AC-DATA-014 | REQ-DATA-012, REQ-ERR-002, REQ-REC-009 | component | FAIL | FIX-001, FIX-002 | Каждое поле robot/position/canonical order/symbol/side/size/price меняется отдельно через live/recovery; conflict, исходные facts/aggregates неизменны. |
| AC-DATA-015 | REQ-DATA-013, REQ-DATA-016 | static, contract | FAIL | FIX-001, FIX-002, FIX-003, FIX-008 | DEC-008 fixtures Д1/Д2; typed O/E 1:1, E-only executor→result→position ref, поздняя O/E без дубля, второй E конфликтует. |
| AC-DATA-016 | REQ-INV-003, REQ-INV-005, REQ-DATA-001, REQ-DATA-003 | store-integration | PARTIAL | FIX-001, FIX-009 | Все writers robot/position identity и DB guards: account mutation не проходит, полная history сохраняется. |
| AC-DATA-017 | REQ-DATA-008, REQ-DATA-001 | store-integration, static | PARTIAL | FIX-001, FIX-007 | Видимые состояния миграции с D1 + реальные UNIQUE constraints: дубль пары запрещён, та же name на B допустима. |
| AC-EDGE-001 | REQ-FUNC-002, REQ-STATE-005, REQ-OBS-003 | component | PARTIAL | FIX-001, FIX-010, FIX-011 | Достоверный пустой источник при существующих своих DB rows: диагностический empty, ноль регистраций, без config_missing/delete. |
| AC-EDGE-002 | REQ-FUNC-001, REQ-STATE-005, REQ-CONF-004 | component | PARTIAL | FIX-001, FIX-010, FIX-011 | Foreign-only полный bootstrap: registration/start B=0, status/run/lease B неизменны; пустой выбор A диагностирован. |
| AC-EDGE-003 | REQ-FUNC-010 | store-integration | PASS | FIX-001 | Только B в БД: snapshot/count A пустые и согласованные. |
| AC-EDGE-009 | REQ-REC-008, REQ-DATA-006, REQ-DATA-016 | store-integration | PARTIAL | FIX-001, FIX-008 | Старый writer H1/H2→nullable-column migration→D3; SQL NULL и empty отдельно, прежние source UUID/raw/refs, typed O/E неизвестны. |
| AC-EDGE-005 | REQ-REC-008, REQ-FUNC-012 | unit | PARTIAL | FIX-001, FIX-002 | Production attribution без O/E и подтверждённой метки: нет linking/fill/gate changes и выбора пустого alias. |
| AC-EDGE-006 | REQ-INV-002, REQ-CONF-003 | store-integration | PASS | FIX-001 | Две пары с одинаковым display: разные UUID и раздельные lookup без split/нормализации. |
| AC-EDGE-007 | REQ-DATA-016, REQ-DATA-009, REQ-ERR-002 | store-integration | PARTIAL | FIX-001, FIX-002, FIX-008 | Две разные identity, O первой равен E второй: оба typed lookup дают правильную строку, merge/write отсутствуют. |
| AC-EDGE-008 | REQ-FUNC-006, REQ-INV-001 | store-integration | PASS | FIX-001 | Только B/name: scoped lookup A/name даёт not-found без effects. |
| AC-CONC-001 | REQ-CONC-001, REQ-FUNC-006, REQ-INV-002 | store-integration | PARTIAL | FIX-001 | Независимые соединения, barrier старта, отсутствующая пара; оба ответа один UUID, третье чтение/count=1 после commit. |
| AC-CONC-002 | REQ-CONC-001, REQ-INV-002 | store-integration | PARTIAL | FIX-001 | Пересечение регистраций A/B одного name; независимый reader после обоих commit видит две неизменённые пары. |
| AC-CONC-003 | REQ-CONC-001, REQ-STATE-001 | store-integration | PARTIAL | FIX-001 | Read running→commit запрета→завершение registration; stopped/error/pending_stop отдельно сохраняются. |
| AC-CONC-004 | REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003 | store-integration | PARTIAL | FIX-001 | Snapshot пересекается с первым INSERT, DELETE и откатываемым INSERT; список/count соответствуют допустимому общему снимку. |
| AC-CONC-005 | REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011 | store-integration | FAIL | FIX-001, FIX-005 | Попарно live/recovery/CreateOrder с совместимыми IDs: barrier resolve/write, одна durable identity, все успешные ответы подтверждены reader. |
| AC-CONC-006 | REQ-CONC-003, REQ-CONC-004, REQ-ERR-002 | store-integration | FAIL | FIX-001, FIX-005 | Конфликт одного typed alias и O с двумя E: оба порядка победителя; loser получает conflict, false success и двойного alias нет. |
| AC-CONC-007 | REQ-CONC-006, REQ-DATA-012, REQ-REC-009 | store-integration | PARTIAL | FIX-001, FIX-005 | INSERT overlap двух одинаковых trade: ровно один inserted, остальные replay, один факт; component single apply — DATA-013. |
| AC-CONC-008 | REQ-CONC-006, REQ-DATA-012, REQ-ERR-002 | store-integration | PARTIAL | FIX-001, FIX-005 | INSERT overlap различного content, оба победителя: conflict loser, неизменный winner, независимый B с тем же trade ID. |
| AC-CONC-009 | REQ-DATA-014, REQ-INV-005, REQ-CONC-002 | store-integration | PARTIAL | FIX-001 | Delete vs новый fact: оба commit orders, FK и facts вне FK; либо история с robot, либо отказ нового orphan после Delete. |
| AC-CONC-010 | REQ-ERR-006, REQ-CONC-003, REQ-CONC-004 | store-integration | PARTIAL | FIX-001, FIX-004 | Два соединения одновременно unknown evidence/CreateOrder, оба получают refusal; независимый control проходит, reader видит неизменность. |
| AC-REC-007 | REQ-DATA-016, REQ-REC-007, REQ-REC-009 | component, store-integration | FAIL | FIX-001, FIX-003, FIX-008 | Legacy с доказанным E→stream O/E с/без comment→новая книга→O-only trade и повтор CreateOrder: одна identity/classification/apply. |
| AC-REC-002 | REQ-DATA-011, REQ-REC-007, REQ-DATA-016 | component, store-integration | FAIL | FIX-001, FIX-003 | Подтверждённый durable early O/E при отсутствии payload→потеря памяти→late E: O сохранён, одна identity, до payload нет вымышленных полей. |
| AC-REC-003 | REQ-REC-001, REQ-INV-001, REQ-DATA-002 | component | PARTIAL | FIX-001 | Две книги A/B, light/heavy/GetOrders/GetTrades и transport generation: исходный account сохранён, чужая сверка не снимает gate. |
| AC-REC-004 | REQ-REC-004, REQ-DATA-006, REQ-REC-009 | component, store-integration | FAIL | FIX-001, FIX-006 | Мигрированный orphan без parents: scoped history read/exact replay без JOIN dependency, одна source row; нет segment/apply/gate effects. |
| AC-REC-005 | REQ-REC-005, REQ-REC-004, REQ-ERR-002 | store-integration | PARTIAL | FIX-001, FIX-006 | Настоящий orphan replay с изменённым attribution/content: refusal без enrichment/owner transfer/изменения исходного факта. |
| AC-REC-006 | REQ-REC-005, REQ-DATA-004 | store-integration | PARTIAL | FIX-001, FIX-006 | Новый key с отсутствующим/wrong parent и поддельным legacy marker: отказ; полноценный положительный контроль проходит. |
| AC-REC-008 | REQ-REC-008, REQ-REC-009, REQ-ERR-006 | component, store-integration | FAIL | FIX-001, FIX-004 | Новая книга с unknown активной A и независимой B: A gate закрыт после snapshot/prereplay/restart, open/close RPC=0, sums/status сохранены; B работает. |
| AC-ERR-001 | REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005 | component | FAIL | FIX-001, FIX-010 | Все source failures, включая production enumeration после Stat, идут до main; ноль registrations/starters, cleanup; не использовать chmod как oracle. |
| AC-ERR-002 | REQ-FUNC-003, REQ-ERR-001, REQ-CONF-001 | component | PARTIAL | FIX-001, FIX-010 | Первый валидный/второй невалидный config и прежние running DB rows: все формы дефекта, оба порядка, registration/start/RPC=0. |
| AC-ERR-003 | REQ-FUNC-005, REQ-ERR-001 | component | PARTIAL | FIX-001, FIX-010 | Два конфликтующих определения плюс валидный третий config: отказ всего bootstrap в обоих порядках, диагностика пары/источников, writes=0. |
| AC-ERR-004 | REQ-FUNC-004, REQ-ERR-001 | component | PARTIAL | FIX-001, FIX-010 | Первая registration success→вторая failure→третья не вызывается; partial DB state допустим, starters=0, resources closed. |
| AC-ERR-005 | REQ-STATE-002, REQ-ERR-005 | unit | PASS | FIX-001 | Registry error сохраняет intent без старта; следующий валидный реестр заново определяет право запуска. |
| AC-ERR-006 | REQ-FUNC-012, REQ-ERR-002, REQ-INV-004 | component | FAIL | FIX-001, FIX-002 | Local R1/P1 vs валидный comment R2/P2: order apply и trade live/recovery отказывают, обе позиции/aliases/fills/gates неизменны. |
| AC-ERR-007 | REQ-ERR-002, REQ-CONC-004, REQ-DATA-016 | component, store-integration | FAIL | FIX-001, FIX-002 | Read-only неоднозначный typed lookup + consumer live/recovery с comment: conflict не превращается в fallback/retry или выбор первой строки. |
| AC-ERR-008 | REQ-ERR-002, REQ-ERR-003, REQ-FUNC-012 | component | FAIL | FIX-001, FIX-002 | DB unavailable без независимого подтверждения всей identity: нет apply, outage отличим от not-found, facts/gates сохранены. |
| AC-ERR-009 | REQ-ERR-004, REQ-COMP-003 | component | PARTIAL | FIX-001, FIX-004, FIX-005 | Успешный fake RPC→order persist failure→executor/facade: Critical и реальный stop своего worker/runner, ровно один Place. |
| AC-ERR-010 | REQ-ERR-004 | component | PARTIAL | FIX-001 | Trade persist failure→success в действующем бюджете: одна запись/apply, нет fatal process stop/нового бюджета. |
| AC-ERR-011 | REQ-ERR-004 | component | PARTIAL | FIX-001 | Trade persist infra errors до исчерпания при живом ctx: точное число попыток, health degrade и реальное завершение process loop от production escalation. |
| AC-ERR-012 | REQ-ERR-005, REQ-ERR-004 | component | PARTIAL | FIX-001 | Barrier внутри ожидания trade-persist retry→cancel до exhaustion: завершение и прекращение attempts без false fatal/degrade. |
| AC-ERR-013 | REQ-ERR-005, REQ-FUNC-004, REQ-ERR-001 | component | PARTIAL | FIX-001, FIX-010 | Rejected bootstrap→исправленный source→повтор: весь набор снова проверен, UUID сохранены, разрешённые runners запущены. |
| AC-ERR-014 | REQ-DATA-016, REQ-REC-008, REQ-ERR-006, REQ-ERR-002 | component, store-integration | FAIL | FIX-001, FIX-004 | H1/H2 NULL/empty, zero/one typed candidate, O/E/O-only и comment ±: каждый путь даёт unresolved без effects/retry/fatal; независимые controls проходят. |
| AC-ERR-015 | REQ-ERR-006, REQ-INV-004 | component | PARTIAL | FIX-001, FIX-004 | Прямой executor open и close с unknown history: Place=0 и прежнее состояние; независимая позиция реально проходит. |
| AC-CONF-001 | REQ-CONF-001, REQ-CONF-004, REQ-DATA-002 | contract | PARTIAL | FIX-001 | Все missing/empty/nil/strategy-only account варианты на loader/service/bootstrap; validation outcome, ноль writes/RPC, fallback отсутствует. |
| AC-CONF-002 | REQ-CONF-002, REQ-INV-002 | contract | PARTIAL | FIX-001 | Opaque 00123/AbC/abc/0 проходят loader→service→serialization; исходные строки и различие identity сохранены. |
| AC-CONF-003 | REQ-CONF-002 | contract | PARTIAL | FIX-001 | Leading/trailing/internal/tab/newline/Unicode whitespace через loader и прямой service: одинаковый отказ, нет trim/registration. |
| AC-CONF-004 | REQ-CONF-003, REQ-DATA-001 | contract, store-integration | PASS | FIX-001 | Имя 1/254/255 Unicode символов: validator и DB round-trip без префикса/усечения. |
| AC-CONF-005 | REQ-CONF-003 | contract | PARTIAL | FIX-001 | Empty/edge-space/256-symbol name: loader и service отказывают без writes и нормализации. |
| AC-CONF-006 | REQ-CONF-005, REQ-CONF-001, REQ-DOC-003 | static, contract | PASS | FIX-001 | Инвентаризация 10 YAML/name и contract старого/нового формата: явный строковый account, legacy fallback запрещён. |
| AC-OBS-001 | REQ-OBS-001, REQ-OBS-004, REQ-INV-001 | store-integration | PARTIAL | FIX-001 | Разные counts/statuses robots/runs/positions A/B, два реальных DB collectors; независимый подсчёт и все exposition values. |
| AC-OBS-002 | REQ-OBS-001, REQ-OBS-004 | component | PARTIAL | FIX-001 | Два успешных снимка и уменьшение состава: stale серии каждого затронутого gauge очищены, B не задет. |
| AC-OBS-003 | REQ-OBS-002 | component | PASS | FIX-001 | Успех→DB error→успешный пустой снимок: db_up 1→0→1, collect_errors +1, zero counts только на подтверждённом успехе. |
| AC-OBS-004 | REQ-OBS-003, REQ-SEC-002 | contract | FAIL | FIX-001, FIX-011 | Capture каждого skip/empty/source/validation/forbidden/identity/content outcome: верная причина и отдельные известные identity fields. |
| AC-OBS-005 | REQ-OBS-004, REQ-OBS-002, REQ-COMP-003 | contract | PARTIAL | FIX-001, FIX-011 | Реальные emit/update/clear/degrade/re-arm paths владельцев, descriptors и values; прежние names/types/labels, без новых ID labels. |
| AC-COMP-001 | REQ-COMP-001, REQ-DOC-001 | e2e-offline | PARTIAL | FIX-001, FIX-007 | Реальный dump/restore и обе migrations, conservation snapshot; после gate offline runtime действительно загружает identity, не только fake-start log. |
| AC-COMP-002 | REQ-COMP-001, REQ-DOC-001, REQ-DATA-007 | component | PASS | FIX-001, FIX-007 | Offline failure matrix: writers остаются остановлены, gate закрыт, операторская причина/действие определены. |
| AC-COMP-003 | REQ-COMP-002, REQ-INV-005 | store-integration, static | PARTIAL | FIX-001, FIX-007 | Same name/broker IDs A/B в новой schema: фактический отказ несовместимого rollback до изменений и запрет старого runtime по runbook. |
| AC-COMP-004 | REQ-COMP-003, REQ-REC-009 | component, store-integration | FAIL | FIX-001, FIX-003, FIX-008, FIX-009 | Persistence/component fills 1.25→1.5→1.25 дают 1.5; canonical aliases одинаково классифицируют, replay не меняет aggregates/формулы/comments. |
| AC-COMP-005 | REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001 | e2e-offline | PARTIAL | FIX-001, FIX-003 | Две независимые assemblies: bootstrap→command→fake event→persist→новый restart/recovery; snapshots всех facts/runs/leases/gauges, один apply/account. |
| AC-SEC-001 | REQ-SEC-001, REQ-INV-004, REQ-REC-001 | contract | PARTIAL | FIX-001 | Order/Trade live/recovery, B/empty обязательный payload account: отказ до conversion, downstream apply/store/gate=0. |
| AC-SEC-002 | REQ-SEC-001, REQ-REC-001 | contract | PARTIAL | FIX-001 | Допустимый OrderState без Order до/после transport generation: проверенный subscription account сохраняется. |
| AC-SEC-003 | REQ-FUNC-008, REQ-INV-004, REQ-CONC-002, REQ-SEC-002, REQ-CONF-004 | component, store-integration | PARTIAL | FIX-001 | Forged B UUID с AccountID A: actual store отвергает до cleanup/acquire; честный B также отвергается на runner boundary. |
| AC-SEC-004 | REQ-FUNC-008, REQ-DATA-009, REQ-ERR-003, REQ-INV-001, REQ-SEC-002 | store-integration | PARTIAL | FIX-001, FIX-003, FIX-009 | Полная таблица прямых runtime writers с A→B и положительным A control; snapshots всех затрагиваемых facts/refs/audit после завершения. |
| AC-SEC-005 | REQ-FUNC-009, REQ-CONF-004, REQ-INV-004, REQ-SEC-002 | component | PARTIAL | FIX-001, FIX-004 | По одному несовпадению process/request/robot/position для open/close; новый request на case, Place=0, согласованный control проходит. |
| AC-SEC-006 | REQ-FUNC-011, REQ-INV-004, REQ-NFR-001, REQ-ERR-002 | component | FAIL | FIX-001, FIX-002 | Order/trade × ранний/существующий segment × foreign/empty account или wrong owners: отказ, segments/canon/persistence/gates неизменны. |
| AC-SEC-007 | REQ-SEC-002, REQ-OBS-003, REQ-OBS-004 | contract | PASS | FIX-001, FIX-011 | Синтетический секрет в fake auth и исходы новых diagnostics: marker отсутствует в logs/errors/metrics, safe identity различима. |
| AC-NFR-001 | REQ-NFR-001 | component | PASS | FIX-001, FIX-005 | Независимый второй RPC достигается до снятия barrier первого; timeout только страховка, не SLA. |
| AC-NFR-002 | REQ-NFR-001, REQ-FUNC-011 | unit | FAIL | FIX-001, FIX-002 | Детерминированная серия именно чужих событий с новыми UUID: прежние segment keys/count, effects=0; same-account conflict отдельно SEC-006. |
| AC-DOC-001 | REQ-DOC-001, REQ-COMP-001, REQ-COMP-002 | static | PASS | FIX-001, FIX-007 | Сверка D1 runbook и актуального offline evidence: порядок/rollback/failure actions, история не удаляется. |
| AC-DOC-002 | REQ-DOC-002, REQ-STATE-004, REQ-STATE-005 | static | PASS | FIX-001 | D4 stop/check/start, независимые UUID/история и граница t-61 без watcher/handover. |
| AC-DOC-003 | REQ-DOC-003, REQ-COMP-004, REQ-OBS-004 | static | FAIL | FIX-001, FIX-003, FIX-009 | После fixes сверить docs с фактическим runtime/D3/monitoring: не скрывать дефекты ослаблением обещаний обязательных контрактов. |
| AC-DOC-004 | REQ-DOC-004, REQ-REC-008, REQ-ERR-006 | static | PASS | FIX-001, FIX-004 | DEC-009/RISK-008, operator control/unknown preflight/no repair/forced ready; runtime evidence отдельно REC-008/ERR-014/015. |

### 3.6. Итог проверки B и следующий gate

- 97 уникальных активных AC, 75 активных REQ, 2 сохранённых tombstones; каждый FIX имеет REQ→AC coverage, orphan AC/REQ нет.
- Входные verdicts сохранены: 17 PASS / 21 FAIL / 59 PARTIAL. NO_CHANGE — решение о спецификации, не статус приёмки реализации.
- Нормативных добавлений/изменений/удалений AC не предлагается; approval B относится к показанной mapping и сохранению действующих oracles.
- На завершении B этап C ещё не был выполнен. Его последующий результат записан в §3.7–3.11; B не утверждает reuse verification.
- Если C меняет test seam, change surface, rollout или safety constraint, применить §5.1 этапа 07 и новую независимую verification там, где она обязательна.

### 3.7. Этап C: результат анализа и граница готовности

B APPROVED: команда пользователя «продолжай» после представленного результата B принята как
утверждение 97 NO_CHANGE и переход к C. Requirements r3 и AC r3 остаются неизменными.

C **APPROVED** последующей командой «продолжай» после полного результата журнала r4.
Deployment input сохранён: пользователь подтвердил: «не применялась, будет применена после
окончательного выполнения задачи». В контексте вопроса о двух migrations это подтверждает отсутствие
их применения вне тестовых БД. Rollout blocker FIX-007/FIX-008 снят; подготовлено исправление двух
существующих невыпущенных SQL. Применение вне тестовых БД — после окончательного выполнения задачи,
не действие текущего correction flow. Принятый FVER-001 и historical account=1993176 сохраняются.
Технический impact, migration mechanism и точный inventory завершены и утверждены отдельной
последующей командой. Constraints r6 записана; ответ о deployment history сам по себе approval C не был.

#### FIX → ADR/CON impact

REQ/AC каждого FIX сохранены в §3.3–3.5; приведённые здесь связи дополняют, а не заменяют полную матрицу.

| FIX / источник | ADR | CON impact | Решение C |
|---|---|---|---|
| FIX-001 / FVER-003 | ADR-001/003/005 NO_CHANGE | CON-TEST-001 NO_CHANGE; CON-TEST-002/003 и CON-LIFE-001 REVISE | Обязательные реальные offline assemblies, доказательные fixtures, детерминированные seams; §3.8.6 |
| FIX-002 / FVER-004 | ADR-004/005 NO_CHANGE | CON-ARCH-002, CON-DATA-007 REVISE; CON-SEC-001 NO_CHANGE | Совместная проверка local/comment/evidence до effects; §3.8.1 |
| FIX-003 / FVER-005 | ADR-004 NO_CHANGE | CON-ARCH-002, CON-DATA-010 REVISE | KnownOrder с nullable metadata, canonical consumers/ref transitions; §3.8.2 |
| FIX-004 / FVER-006 | ADR-005/010 NO_CHANGE | CON-ERR-003 REVISE; CON-ERR-002 NO_CHANGE | Отказ проходит до конечного caller, gate только затронутой позиции; §3.8.3 |
| FIX-005 / FVER-007 | ADR-004 NO_CHANGE | CON-CONC-002 NO_CHANGE; CON-CONC-003 REVISE | Единая подготовка writer transaction без повторного захода в нижний lock tier; §3.8.4 |
| FIX-006 / FVER-008 | ADR-010 NO_CHANGE | CON-DATA-003/013 REVISE | Persisted source-history replay до new-parent checks, без enrichment; §3.8.4 |
| FIX-007 / FVER-009 | ADR-007 NO_CHANGE | CON-DATA-004 / §17 REVISE: невыпущенные D1/D3 modify | Проверка всех существующих parent edges, orphan не равен conflict; §3.10 |
| FIX-008 / FVER-010 | ADR-004/007/010 NO_CHANGE | CON-DATA-013 / §17 REVISE; невыпущенная D3 modify | Group evidence независимо от primary payload; §3.10 |
| FIX-009 / FVER-011 | ADR-004 NO_CHANGE | CON-DATA-003, CON-ARCH-002 REVISE | Проверка сохранённого robot/position owner и атомарные refs/audit; §3.8.2/4 |
| FIX-010 / FVER-012 | ADR-003 NO_CHANGE | CON-CONF-002, CON-TEST-002 REVISE | ReadDir вместо Glob, error на реальной границе enumeration; §3.8.5 |
| FIX-011 / FVER-013 | ADR-003 NO_CHANGE | CON-CONF-002, CON-OBS-002 REVISE | Immutable diagnostics вместе с проверенным snapshot; §3.8.5 |

Классификация источников остаётся IMPLEMENTATION_ONLY: исправляется несоответствие уже принятому
поведению. Предлагаемые уточнения технических контрактов/seams являются нормативными изменениями
constraints, поэтому exemption от новой 03 **не применяется**. Owners из CON-OWN-001 и scope
CON-SCOPE-001 сохраняются; новые ADR/CON IDs не требуются. Остальные CON — NO_CHANGE.

### 3.8. Предлагаемые механизмы и формулировки для constraints r6

Следующие обязательства утверждены на C и перенесены в указанные CON revision 6.
Формулировки proposal r4 сохранены ниже как источник решения; актуальный нормативный контракт — constraints.md.

#### 3.8.1. Attribution до effects — CON-DATA-007, CON-ARCH-002

ОБЯЗАН: order/trade/live/recovery используют один порядок проверки: account payload → typed local
lookup → сопоставление всех предъявленных O/E и независимого comment attribution → сохранённый
parent graph → evidence/persist outcome → in-memory apply. Lookup error не считается отсутствием
заявки и не разрешает fallback по comment. При наличии обоих источников robot/position/side/symbol
должны быть совместимы; отсутствующий источник не выдумывается. Trade сохраняет фактический
symbol/side/size/price события и проверяет их против owner graph, а не подменяет symbol из позиции.
Один найденный alias не разрешает проигнорировать противоречащий второй alias.

Consumer interfaces position требуют typed lookup/evidence/list/ref операции явно; type assertions
не могут отключать обязательную проверку. Bound adapters и все ручные fakes меняются атомарно.
Отказ не создаёт segment, payload, identity aliases, audit или финансовые изменения. Store transaction
возвращает принятое событие/ref; только после commit создаётся segment и выполняется apply через
существующего владельца PositionBook. Exact replay не вызывает apply. In-memory cache не является
доказательством persisted owner. Никакие DB/RPC не выполняются под book/segment/executor mutex.

#### 3.8.2. Canonical reads и ссылки — CON-ARCH-002, CON-DATA-010, CON-DATA-003

ОБЯЗАН: KnownOrder содержит OrderRef, observed fill и отдельно nullable сохранённые attribution
metadata (robot/run/position/symbol/side), даже когда Payload=nil. Неизвестный status, quantity или side
не синтезируется. Для materialized read filled=max(payload filled, observed filled). Early факт не
маскируется под полноценный broker snapshot; decimal fill сохраняется в локальном read-model.
Это не расширяет задачу до общей починки broker quantity DTO (t-58).

Recovery merge/dedup, close sizing, fill breakdown, mismatch и trade lens используют account+IdentityID,
включая E-only и payloadless evidence; raw IDs не служат альтернативным ключом. Read errors возвращаются
caller-у. Неполный legacy set не допускается к финансовому recalc или открытию reconciled gate.

Position store проверяет persisted identity account/robot/position и parents в transaction **до**
idempotent status return. Поздний close run того же robot допустим; равенство close run и opening run
не требуется. Scoped ref transitions атомарно обновляют canonical UUID, настоящий O либо NULL и audit.
RevertClosing очищает обе текущие close ссылки; исторические события сохраняются. SetPositionID
проверяет обе стороны связи и не переносит уже принадлежащую другой позиции identity.

#### 3.8.3. Refusal до конечного caller — CON-ERR-003

ОБЯЗАН: existing typed identity/legacy/content errors сохраняются через wrapping до book/facade/recovery.
Executor возвращает typed error до RPC, а facade распознаёт его до retry и до передачи ошибки AsyncBus:
локальная диагностика, отсутствие apply/failure-transition и отсутствие fatal callback. В close loop такой
отказ не является broker rejection и не вызывает PlaceRetry. Временный pending завершённого запроса
снимается, но reconciled/legacy guard не открывается. Post-RPC persist failure по-прежнему Critical;
не превращать его в безопасный pre-RPC refusal и не повторять Place.

Trade refusal не вызывает TradePersistFail/escalateFatalPersist; инфраструктурный сбой сохраняет прежний
bounded retry и fatal policy. Recovery обрабатывает refusal по позиции и продолжает допустимые позиции;
отказ не учитывается как replayed/applied. LoadHeld/Restore/ReconcileSymbol/ReconcileFromOrders и
all-reconciled проверяют legacy sources **и open/close canonical refs**, включая отсутствие source parent.
Закрытая unrelated history не блокирует активную допустимую позицию. Финансовый recalc имеет ту же
проверку полноты, а не только входной guard. Тест проходит до реального facade/worker callback boundary.

#### 3.8.4. Writers и exact replay — CON-CONC-003, CON-DATA-003/013

ОБЯЗАН: общая writer preparation в account_scope/order_identity_store собирает предъявленные advisory
keys (включая trade и order keys), сортирует по CON-CONC-002 и получает их до parent row locks.
Затем единый порядок robot → run → position → identity → payload → trade. CreateOrderRef,
RecordEvidence и InsertOutcome используют уже подготовленную transaction; вложенный вызов не начинает
снова acquisition с advisory/run после position. WithTx не создаёт независимый commit.
Read-only candidate resolution перед locks допускается только с повторной проверкой после acquisition;
изменившийся набор отменяет transaction и повторяет DB-операцию в прежнем bounded policy, не broker RPC.
Delete/history writers сохраняют тот же порядок; новый lock manager/глобальный mutex не вводится.

Persisted immutable source membership проверяется до ветки новых parent requirements: точный повтор
существующей orphan history возвращает no-op без parent создания, alias/ref enrichment, segment/recalc/gate.
Входной legacy_source не даёт такого права. Обычный trade replay сравнивает существенные
robot/position/canonical order/symbol/side/size/price; receive/created timestamps не меняют финансовый факт.
Отдельный source-history read/replay contract хранит исходные IDs отдельно от typed OrderRef.
Read/no-op branch не захватывает trade row lock перед будущими parent locks; изменяющий путь начинает
общую preparation заново и revalidates сохранённый факт. Конкурентные тесты используют две SQL-сессии,
барьер на удержании реального lock и ограниченный deadline, а не scheduler sleeps.

#### 3.8.5. Snapshot и diagnostics — CON-CONF-002, CON-OBS-002, CON-TEST-002

ОБЯЗАН: RobotConfigSource предоставляет Stat, ReadDir, ReadFile. OS adapter делегирует ReadDir в
os.ReadDir; loader применяет существующую flat-glob validation, filepath.Match к именам и сортировку.
Ошибка ReadDir после успешного Stat доходит до main до регистрации/producer/runner. Успешный пустой
каталог либо отсутствие matches остаются отдельным допустимым результатом. Recursive glob не добавляется.

RobotConfigSet хранит private immutable diagnostics вместе с configs, getters возвращают копии.
Запись содержит reason (foreign_account/identical_duplicate/empty_selected), source path и только известные
account/local name; неизвестный UUID не синтезируется. applyRobotConfigs публикует записи один раз
на применение до раннего возврата для empty; ошибку загрузки публикует bootstrap. Повторное чтение
source запрещено. Config/payload/секреты в лог не попадают, metric labels не расширяются.
Тест OS adapter передаёт ошибку через внедрённую функцию ReadDir с production default os.ReadDir;
отдельный test с temp directory проверяет реальные matching/sorting/empty semantics.

#### 3.8.6. Общая offline assembly — CON-LIFE-001, CON-TEST-002/003

ОБЯЗАН: RobotProcessConfig.AccountID задаётся и проверяется на entrypoint. Общий внутренний builder
получает cfg и явный dependency bundle; production wrapper формирует bundle из Container, тесты —
из fake внешних источников. Builder не читает account из env. В bundle: logger, store dependencies,
OrderPlacer, broker order/trade readers, конкретные order/trade/account providers с fake underlying feeds,
price provider, asset/schedule/latest dependencies. Book/executor/bus/reducer/supervisor/runner/run-manager,
metrics и callbacks собираются одним и тем же кодом. Нельзя заменить весь runner/book заглушкой и
считать это проверкой end-to-end. Новые external client interfaces/generated mocks не нужны.

В main выделяется вызываемая bootstrap function с injected loader/build/listener boundaries;
production run и тесты используют её общий control flow. Root cancel связывается до Start, cleanup
проверяется при каждом отказе частичного старта. Не требуется запуск live main или настоящий listener.
Две независимые сборки в одной *_test БД проверяют одинаковые names/symbols/O/E, scoped reads/writes,
metrics и остановку A при живом B. Fatal test инициирует реальный persist failure через штатный callback,
а не вручную вызывает StopCancel. Recovery/stream order delivery направляется в реальные handlers.

Wait primitive retry inject-ится на consumer boundary в position с production timer/context default;
тест управляет барьером и считает попытки. Бюджеты/времена retry и RPC policy не меняются. DB concurrency
проверяется реальными locks; fake repository не считается доказательством SQL atomicity. Fixtures
проверяют конечные записи/aliases/refs/audit/gates/callbacks, включая отсутствие побочных effects.
Все 97 AC сохраняют собственные oracles §3.4/3.5; один тест может доказывать несколько AC.

### 3.9. Correction change surface (C APPROVED, не execution artifacts)

Все **49 существующих paths — modify**, включая две невыпущенные migrations t-63.
Все paths уже входят в исходный plan/snapshot; это не означает, что прежний plan разрешает новые
objectives. Новые test seams и ответственность требуют constraints r6/follow-up plan.
Новые файлы, delete и generation не предусмотрены; отдельная forward-fix migration не нужна,
поскольку исходные D1/D3 ещё не применялись вне тестовых БД.

| Path | Action | FIX | Responsibility | Consumers / tests |
|---|---|---|---|---|
| `cmd/trading_robot/main.go` | modify | 001/010/011 | Общий injectable bootstrap, explicit account, error/cleanup boundaries | run и main_test.go |
| `cmd/trading_robot/main_test.go` | modify | 001/010/011 | Loader/build/start failure → ноль следующих effects, cleanup и возврат ошибки | production bootstrap |
| `docs/robot/account-identity-rollout.md` | modify | 001–011 | D1/D3 conservation, guards и применение исправленных невыпущенных SQL после окончательного выполнения задачи | соответствующий production contract; AC-DOC matrix |
| `docs/robot/architecture.md` | modify | 001–011 | Общий DI builder и границы подмены внешних dependencies | соответствующий production contract; AC-DOC matrix |
| `docs/robot/executor.md` | modify | 001–011 | Pre-RPC refusal против post-RPC Critical, без повторного Place | соответствующий production contract; AC-DOC matrix |
| `docs/robot/position-book.md` | modify | 001–011 | Canonical reads/early facts/attribution и position-specific gates | соответствующий production contract; AC-DOC matrix |
| `docs/robot/position-facade.md` | modify | 001–011 | Refusal в close/recovery до worker escalation | соответствующий production contract; AC-DOC matrix |
| `docs/robot/store.md` | modify | 001–011 | Writer lock order, typed refs, KnownOrder и source replay | соответствующий production contract; AC-DOC matrix |
| `internal/di/account_identity_integration_test.go` | modify | 001/004 | Две реальные сборки A/B, stop isolation, scoped DB и metrics | общий builder; internal/testdb.URL |
| `internal/di/container.go` | modify | 001 | Bundle accessors для внешних dependencies без trading env в offline container | factory.go, robot_process.go |
| `internal/di/factory.go` | modify | 001 | Production adapters общего dependency bundle | container.go, robot_process.go |
| `internal/di/robot_process.go` | modify | 001/010/011 | Общий builder, cfg.AccountID, callbacks, diagnostics до empty return | main.go; оба di tests |
| `internal/di/robot_process_test.go` | modify | 001/010/011 | Lifecycle failure stages, настоящие callbacks, snapshot diagnostics | robot_process.go |
| `internal/store/account_identity_integration_test.go` | modify | 001/005/009 | Parent/delete/writer races, scoped positive controls | store APIs, реальные transaction barriers |
| `internal/store/account_identity_migration_test.go` | modify | 001/006/007/008 | Historical fixtures, owner/group conflicts, conservation и rollback | исправленные D1/D3; clean historical schema → Up/guards/conservation |
| `internal/store/account_scope.go` | modify | 005/009 | Общая transaction preparation и parent owner checks | order/evidence/trade/position writers; integration tests |
| `internal/store/finam_trade.go` | modify | 005/006 | Typed outcomes, replay before missing parents, единый lock order | position trade apply/recovery; identity tests |
| `internal/store/order_identity_store.go` | modify | 002/003/004/005/006/009 | KnownOrder metadata, lookup/evidence, legacy refs/source history и replay | order/trade stores, book, executor; identity tests |
| `internal/store/order_identity_store_test.go` | modify | 001/002/003/005/006/008/009 | Alias/metadata/ref/replay matrix, реальные lock races | order/evidence/trade/position APIs |
| `internal/store/order_store.go` | modify | 003/005/006/009 | Materialization, scoped source readers, atomic links, writer preparation | executor и bound localOrders; store tests |
| `internal/store/position_store.go` | modify | 003/009 | Обязательные typed transitions, owner checks до no-op, refs/audit/RevertClosing | bound positionStore/book; opening/closing tests |
| `internal/store/position_store_closing_test.go` | modify | 003/009 | Typed close/revert refs, поздний допустимый run, чужой owner | position_store.go |
| `internal/store/position_store_opening_test.go` | modify | 003/009 | Typed opening refs/audit, owner-negative и idempotent checks | position_store.go |
| `internal/trading_robot/bench/tradepath_bench_test.go` | modify | 001/003 | Обязательные typed методы benchmark fakes; сценарий прежний | shared.go, trade path compile |
| `internal/trading_robot/executor/executor.go` | modify | 004 | Typed pre-RPC refusal и canonical validation, post-RPC Critical сохранён | facade, executor_test.go |
| `internal/trading_robot/executor/executor_test.go` | modify | 001/004 | Прямой Place/PlaceRetry: refs/legacy guards до RPC, no retry after RPC | executor.go и recording placer |
| `internal/trading_robot/position/account_identity_test.go` | modify | 001/002/003/004/006 | Матрица live/recovery/refusal/early facts, effects и scoped gates | book/facade/adapters |
| `internal/trading_robot/position/book.go` | modify | 003/004 | Canonical execution results/financial inputs, position-specific completeness gate | facade; account_identity/book tests |
| `internal/trading_robot/position/book_closing_test.go` | modify | 001/003 | Canonical close/revert refs и обновлённые interface fixtures | book/shared.go |
| `internal/trading_robot/position/book_reconciled_test.go` | modify | 001/004 | Ни all-reconciled, ни symbol recovery не открывают refused position | book/order/recovery |
| `internal/trading_robot/position/book_recovery.go` | modify | 003/004 | Canonical merge и early evidence, error propagation, guarded readiness | facade/runner; recovery и account_identity tests |
| `internal/trading_robot/position/db_integration_test.go` | modify | 001/003 | Адаптация real store binding к обязательным typed APIs | book/shared.go; testdb |
| `internal/trading_robot/position/facade.go` | modify | 004 | Refusal до close retry/AsyncBus escalation, LoadHeld/Restore classification | runner/worker; facade/account_identity tests |
| `internal/trading_robot/position/facade_test.go` | modify | 001/004 | Refusal не PlaceRetry/fatal; post-RPC critical control | реальная worker/facade граница |
| `internal/trading_robot/position/helpers_test.go` | modify | 001/003 | Общие fakes обязательных typed interfaces без silent bypass | все position tests |
| `internal/trading_robot/position/order_apply.go` | modify | 002/003/004 | Совместная attribution до segment; canonical refs; per-position reconcile | live handler и recovery; order_apply tests |
| `internal/trading_robot/position/order_apply_test.go` | modify | 001/002/003/004 | Comment/local conflict, read errors, order canonical/gate effects | order_apply.go; helpers |
| `internal/trading_robot/position/shared.go` | modify | 002/003/004 | Обязательные narrow typed interfaces/adapters и nullable local read-model | book/order/trade/recovery и ручные fakes |
| `internal/trading_robot/position/trade_apply.go` | modify | 002/003/004 | Attribution/persist до segment, typed refusal/retry, canonical recalc | trade handler/recovery; trade и identity tests |
| `internal/trading_robot/position/trade_apply_db_test.go` | modify | 001/003/004 | Canonical financial effects и refusal на persisted legacy | trade_apply/store; testdb |
| `internal/trading_robot/position/trade_apply_e2e_test.go` | modify | 001/002/003/004 | Live/recovery одна identity и один финансовый эффект | handlers/book/store |
| `internal/trading_robot/position/trade_apply_test.go` | modify | 001/002/003/004 | Trade attribution, exact replay, retry/fatal classification | trade_apply.go; ручной store |
| `internal/trading_robot/position/trade_recovery.go` | modify | 003/004 | Typed per-position refusal без applied/fatal, продолжение других позиций | DI recovery; trade_recovery tests |
| `internal/trading_robot/position/trade_recovery_db_test.go` | modify | 001/003/004 | Recovery guards/refs и сохранённые financial facts | trade_recovery/store; testdb |
| `internal/trading_robot/position/trade_recovery_test.go` | modify | 001/003/004 | Per-position outcomes и корректный replay counter | trade_recovery.go |
| `internal/trading_robot/robot_config_set.go` | modify | 010/011 | ReadDir boundary, immutable diagnostic DTO/snapshot | di apply; loader/main tests |
| `internal/trading_robot/robot_config_set_test.go` | modify | 001/010/011 | OS enumeration failure, matching и копии diagnostics | OS adapter и loader |
| `migrations/20261001000001_t63_account_identity.sql` | modify | 007 | Проверка same-account существующих order/trade position/run owners | migration tests/runbook; невыпущенная D1 |
| `migrations/20261001000002_t63_broker_identity.sql` | modify | 008/006 | Group evidence, source eligibility, нормативный source marker/guards | migration tests/store readers; невыпущенная D3 |

Readonly regression controls: `internal/trading_robot/supervisor/runner_wiring.go`,
`internal/trading_robot/supervisor/supervisor_wiring.go`, `internal/events/types.go`,
`internal/trading_robot/order_stream/order_stream_handler.go`,
`internal/trading_robot/order_stream/trade_stream_handler.go`,
`internal/trading_robot/order_management/order_placer.go`,
`internal/trading_robot/order_management/mock/order_placer_mock.go`, `internal/testdb/guard.go`.
Существующий error channel достаточен для typed refusal; ExecutionResult/PlaceOrder signatures не меняются,
генерация mockgen не требуется. Runner получает те же реальные concrete dependencies через общий builder.
Если implementation обнаружит необходимость дополнительного path, это новый artifact gate, не implicit scope.
Остальные paths §17 constraints сохраняют прежние ограничения и regression coverage §3.5.

### 3.10. Миграционный механизм и выбранный rollout

Подтверждённый deployment input: обе migrations t-63 ещё не применялись вне тестовых БД;
пользователь применит их после окончательного выполнения задачи. Предлагается:

- D1 проверяет каждое существующее parent ребро order/trade → robot/position/run, включая same-account
  different-robot conflicts. Отсутствующие historical parents сохраняются как orphan; конфликтующие
  существующие parents дают отказ всей transaction. Нельзя назначать владельца из соседней записи.
- D3 сначала строит доказанные typed groups из всех source rows, проверяет 1:1 и owners, затем отдельно
  выбирает canonical UUID и primary payload по CON-DATA-013. `(O,E)` + более новый `(E,E)` сохраняют O;
  обе временные очередности проверяются. Source rows/UUID/raw/refs/financial facts сохраняются,
  observed fill=max. Нельзя выбирать aliases только из newest payload.
- Marker `finam_orders.legacy_identity_unresolved` и immutable source guards приводятся к действующему
  CON-DATA-013. Существующий identity.unresolved_legacy не заменяет per-source eligibility;
  exact history replay не открывает runtime apply. Guard защищает marker и source IDs от runtime writers.
- До старта runtime выполняются conservation, refs/owner consistency и typed uniqueness checks.
  Down не должен уничтожать неподтверждённую историю; maintenance/forward-fix policy ADR-007 сохраняется.

#### Точный delivery contract для CON-DATA-004 и §17

ОБЯЗАН: исправлять только невыпущенные t-63 migrations:
`migrations/20261001000001_t63_account_identity.sql` (D1) и
`migrations/20261001000002_t63_broker_identity.sql` (D3), действие `modify`.
Pre-t63 migrations и ранее выпущенная migration history неизменяемы. Основание исключения для этих
двух файлов — явное подтверждение пользователя об отсутствии применения вне тестовых БД.
Новая repair migration и перенос уже выпущенных canonical UUID в этот correction scope не входят.

ОБЯЗАН: тестировать полную цепочку от historical schema/source fixtures на disposable *_test БД
через internal/testdb.URL(t), без исполнения Down/пересоздания пользовательских БД. Исторические
fixtures включают writer до exec_id и nullable-column переход по CON-TEST-003. Уже мигрированная
тестовая схема сама по себе не доказывает исправление D1/D3: тест создаёт изолированный исходный
schema fixture и применяет изменённые SQL заново. Тестовые names/schema isolation задаются планом
в пределах действующего testdb contract; production schema не участвует.

Oracle D1: every existing parent edge согласован либо вся D1 transaction откатывается; для допустимых
orphan исходные rows/UUID/refs сохранены. Oracle D3: `(O,E)+(E,E)` в обеих очередностях сохраняет одну
доказанную identity, полный source history и max fill; owner/1:1 conflict откатывает всю D3 transaction.
При отказе D3 уже завершённая D1 не объявляется откатившейся: процессы остаются остановлены,
причина исправляется по maintenance runbook, D3 повторяется до conservation PASS.

Выкладка после окончательного выполнения задачи остаётся одним maintenance окном: остановленные
writers → backup/preflight → D1 → D3 → conservation/refs/guards checks → новый runtime.
Между D1 и D3 runtime не запускается. Автоматический destructive Down не используется для устранения
отказа. Для Down сохраняются исходные safe-refusal preconditions ADR-007/CON-DATA-004; тесты должны
проверить отказ без потери истории при недоказанных preconditions. Исправления после реального выпуска
идут forward-fix путём, исходные выпущенные SQL после этого не переписываются.

Документация rollout фиксирует эту границу и обе transaction failure cases. Исполнение миграций
вне тестовых БД в этой сессии не запрашивается и не выполняется. Blocker r3 → RESOLVED по ответу
пользователя; нерешённых rollout choices для planner нет.

### 3.11. Отклонённые альтернативы, риски и revisions

| Альтернатива | Почему отклонена | Сохранённый риск / контроль |
|---|---|---|
| Local attribution имеет безусловный приоритет над comment | Теряется независимое противоречие, разрешается чужой финансовый факт | Совместная проверка + negative effects assertions |
| Optional typed interfaces/raw fallback | Тесты и runtime незаметно обходят identity contract | Обязательные interfaces, атомарная адаптация ручных fakes |
| Создать segment, затем откатить при refusal | Cache/metrics/gates уже наблюдаемы; rollback не доказан | Persisted accepted outcome до segment, exact replay не apply |
| Любой error retry/fatal | Refusal превращается в PlaceRetry/глобальную остановку | Typed classification до caller effects; post-RPC Critical сохраняется |
| Raw/source ID как broker index | Снова угадывается тип, смешиваются namespaces | Отдельный immutable source-history API |
| Glob + Stat или chmod-only тест | Stat не доказывает enumeration, chmod зависит от прав | os.ReadDir и error injection в OS boundary |
| Logger внутри pure loader или повторное чтение для diagnostics | Смешение владельцев, snapshot уже не единственный источник | Immutable diagnostic outcomes, публикация bootstrap |
| Fake весь процесс либо вручную StopCancel | Не проверяет production callback wiring и scope isolation | Общий builder и реальные core components |
| Переписать migration без сведений о применении | Уже развёрнутая БД не получает исправление, history расходится | Получено подтверждение отсутствия применения; modify только двух невыпущенных t-63 SQL |

Новые риски: увеличение объёма interface adaptation; перестановка persist/apply требует доказать один
финансовый эффект при concurrent replay; transaction revalidation не должна создавать бесконечный retry;
early metadata не должна превращаться в выдуманный broker snapshot. Контроли заданы в §3.8 и матрице AC.
Новых goroutine owners, queues, broker endpoints, dependencies, metric labels или более широкого retry
бюджета не вводится. Поиск legacy/ref сохраняет account predicates и индексируемые source/ref queries.

Утверждённая целевая lineage после C (downstream revisions ещё не записаны): requirements **3**, AC **3**, constraints **5 → 6**
(based_on 3/3; REVISE contracts выше и §17; editorial исправление VER-002 о H1/H2 без изменения DEC-009).
Verification **2 → новая revision 3** только в новой независимой сессии 03, based_on 3/3/6;
положительный результат не предрешён. Plan пока **1**, будущая revision 2 — только после D/E approval,
с новыми follow-up IDs и неизменёнными 12 COMPLETE tasks/5 checkpoints. FVER остаётся **2** до нового 06.
После approval C фактическая lineage — **3/3/6/2/1**. Constraints r6 внесена; verification r2
и plan r1 остаются историческими входами 3/3/5 и не разрешают follow-up execution.

## 4. Approvals

| Stage | Presented revision/delta | Decision | Date/evidence |
|---|---|---|---|
| Запуск correction flow | FVER revision 2, текущая задача t-63 | AUTHORIZED | 2026-10-02: «продолжай флоу»; разрешает подготовку анализа, не является approval ещё не показанного результата |
| Requirements impact A | Журнал r1, FIX-001…011, всем NO_CHANGE | APPROVED | 2026-10-02: «продолжай» после сводки A; принято как approval представленного результата и команда начать B |
| Acceptance criteria impact B | Журнал r2, §3.3–3.6: 97 NO_CHANGE | APPROVED | 2026-10-02: «продолжай» после результата B; разрешён анализ C |
| Constraints impact C | Журнал r4, §3.7–3.11, 49 modify paths | APPROVED | 2026-10-02: «продолжай» после полного результата C; constraints r6 записана |
| Specification verification D | NEW_REVISION обязательна по §5.1 протокола 07 | NOT_STARTED | Handoff готов: inputs 3/3/6, нужна новая независимая сессия 03; self-acceptance запрещена |
| Correction plan E | plan revision 2, phase-6/tasks-6.1…6.5, based_on 3/3/7/5 | APPROVED | 2026-10-02: пользователь «продолжай» после полного показа E-пакета; approval не разрешает execution |
| Execution checkpoint F | — | NOT_STARTED | После утверждённого plan и команды execution |
| Final verification G | Новая независимая сессия 06 | NOT_STARTED | После corrections и checkpoint approval |

## 5. Revision lineage после решений

| Artifact | Previous revision | Current revision | Reason |
|---|---:|---:|---|
| requirements.md | 3 | 3 | NO_CHANGE одобрен на A; нормативных правок нет |
| acceptance_criteria.md | 3 | 3 | NO_CHANGE одобрен на B; файл не изменён, based_on requirements 3 актуален |
| constraints.md | 5 | 6 | C APPROVED; механизмы/rollout/seams и 49-path correction surface внесены |
| verification.md | 2 | 2 | D не начат; требуется новый независимый 03 после C |
| plan.yaml | 1 | 2 | E approved; добавлена follow-up phase-6, phases 1–5 сохранены |
| final-verification.md | 2 | 2 | Меняет только независимый 06 |
| fixes-and-updates.md | 9 | 10 | D r5 approved for planning; E plan r2 mapped to phase-6 |

## 6. Plan/execution mapping

| FIX | Phase/task | Artifacts | Validation | Execution evidence | Status |
|---|---|---|---|---|
| FIX-001 | phase-6 / task-6.1…6.5 | все correction artifacts, validation вместе с каждым behavior | 97 AC regression matrix + phase checkpoint | NOT_RUN | PLANNED |
| FIX-002 | phase-6 / task-6.4 | position attribution/apply + tests | source agreement, conflict/outage, no premature effects | NOT_RUN | PLANNED |
| FIX-003 | phase-6 / task-6.3, task-6.4 | typed API and canonical recovery consumers | E-only→O/E→restart, fills/classification/ref consistency | NOT_RUN | PLANNED |
| FIX-004 | phase-6 / task-6.3, task-6.4 | refusal/gate/facade/executor paths | active unknown stays locally gated; unrelated position proceeds | NOT_RUN | PLANNED |
| FIX-005 | phase-6 / task-6.2 | shared writer preparation and store tests | barrier orders, no deadlock, one committed identity | NOT_RUN | PLANNED |
| FIX-006 | phase-6 / task-6.1, task-6.2 | migration fixtures and replay stores | exact orphan replay no-op; changed/new orphan rejected | NOT_RUN | PLANNED |
| FIX-007 | phase-6 / task-6.1 | D1 migration and migration tests | conflicting parent graph rejected before writes | NOT_RUN | PLANNED |
| FIX-008 | phase-6 / task-6.1 | D3 migration and migration tests | all source evidence conserved independent of ordering | NOT_RUN | PLANNED |
| FIX-009 | phase-6 / task-6.2, task-6.3 | store links and typed transition owners | wrong owner/ref rejected with snapshot unchanged | NOT_RUN | PLANNED |
| FIX-010 | phase-6 / task-6.5 | loader/DI/main source path | OS enumeration error is not empty success | NOT_RUN | PLANNED |
| FIX-011 | phase-6 / task-6.5 | diagnostic snapshot and bootstrap | immutable skip/duplicate diagnostics published before empty outcome | NOT_RUN | PLANNED |
| FIX-012 | phase-6 / task-6.3 | direct typed transition consumer fixture | persisted typed fixture and all direct callers compile | NOT_RUN | PLANNED |
| FIX-013 | phase-6 / task-6.2 | writer lock protocol | key-locked lookup/no new retry; WithTx and caller outcome explicit | NOT_RUN | PLANNED |

В этой стадии выполнены статические проверки источников/связей, revisions, SHA-256 и snapshot.
Проверка r3: все 139 файлов baseline byte-identical, checksum архива совпадает; 49 inventory paths
и readonly references существуют, все 11 FIX представлены; trailing whitespace и git diff --check без замечаний. Go tests,
сборка, миграции и новые проверки runtime не запускались: production/test artifacts не изменялись.
Предстоящие интеграционные тесты — только через internal/testdb.URL(t) и *_test. Live/broker, production DB,
make generate, commit/push не разрешены этим correction flow.

Проверка r4: повторно подтверждены неизменность всех 139 baseline files и checksum архива;
49 inventory paths существуют и имеют modify, trailing whitespace отсутствует, git diff --check PASS.

Проверка r5: все ADR/CON definitions и tombstones сохранены (8/35 активных); ссылки REQ/AC/CON
разрешаются, 49 modify + 94 readonly paths существуют. Из 139 baseline files изменён только constraints.md;
138 остальных byte-identical, archive checksum совпадает. Trailing whitespace отсутствует,
git diff --check PASS. Это quality gate документа, не независимая verification и не runtime evidence.

## 7. История

- 2026-10-02 — verification r5 независимо подтвердила readiness 3/3/7; VER-003/004 RESOLVED, VER-005/006 OPEN MINOR без влияния на планирование.
- 2026-10-02 — correction plan E revision 2 показан пользователю: пять задач phase-6, точные 50 modify artifacts, dependencies, coverage и безопасные validations.
- 2026-10-02 — пользователь «продолжай» принят как approval именно показанного E plan package. phase-6/tasks-6.1…6.5 добавлены NOT_STARTED; execution остаётся отдельным gate.


- 2026-10-02 — пользователь разрешил продолжение flow после final-verification revision 2.
- 2026-10-02 — проверены lineage 3/3/5/2/1, статусы 12 tasks/5 phases и 5 approved checkpoints; сохранён pre-correction snapshot текущих artifacts/documents.
- 2026-10-02 — FVER-001 перенесён как ACCEPTED_RISK, FVER-002 как RESOLVED без code tasks; FVER-003…013 связаны с FIX-001…011.
- 2026-10-02 — FIX-001…011: NEW → PROPOSED. Impact A для всех NO_CHANGE; журнал → AWAITING_APPROVAL. Upstream/status/checkpoints/FVER/код не изменены.
- 2026-10-02 — пользователь после представленного impact A написал «продолжай»: A APPROVED, FIX-001…011 PROPOSED → APPROVED по outcome/routing. Requirements r3 сохранена; начат только B.
- 2026-10-02 — прочитаны все активные AC, их REQ mapping и per-AC gaps FVER r2. На B предложено 97 NO_CHANGE; 75 REQ покрыты, tombstones сохранены. Журнал r1 → r2, общий статус остаётся AWAITING_APPROVAL, теперь по B.
- 2026-10-02 — пользователь после результата B написал «продолжай»: B APPROVED; начат C. Подготовлены typed flow/locks/replay/config/DI решения и 49-path inventory (47 modify + 2 rollout BLOCKED). Журнал r2 → r3. Вопрос о применении D1/D3 остаётся без ответа; C approval не запрошен.
- 2026-10-02 — пользователь подтвердил: «не применялась, будет применена после окончательного выполнения задачи». Rollout blocker RESOLVED; выбран modify двух невыпущенных D1/D3. Все 49 paths имеют modify; отдельная repair migration не нужна. Журнал r3 → r4, C → AWAITING_APPROVAL; constraints/code/plan не изменены.
- 2026-10-02 — пользователь после полного результата C написал «продолжай»: C APPROVED; constraints r5 → r6 по контракту 02, журнал r4 → r5. Сохранены 10 ADR/37 CON definitions (8/35 active), tombstones и исходные REQ/AC; 49 modify + 94 readonly baseline paths. Подготовлен D handoff, независимая 03 в текущей authoring-сессии не запускалась.
- История approval/implementation/verification добавляется последующими записями; текущая подготовка не считается исправлением.

## 8. Handoff D — новая независимая verification спецификации

A/B/C APPROVED. Constraints revision 6 имеет статус **ГОТОВО К ВЕРИФИКАЦИИ**, based_on requirements 3 / AC 3.
Предыдущая verification r2 (3/3/5) и plan r1 сохранены, но stale для corrections. Этап E не начинать
до новой 03 с verdict ГОТОВО К ПЛАНИРОВАНИЮ и отдельного gate D/E. Новая ожидаемая verification revision — 3;
её результат автор constraints не предрешает. Status/checkpoints прежних tasks остаются без изменений.

**Команда для новой сессии:**

> Выполни `.claude/promts/03-verification.md` для `spec/t-63. account-identity-scoping/`.
> Это независимый этап D correction flow 07 после утверждённого C. Входы: requirements r3,
> acceptance criteria r3, constraints r6; журнал fixes-and-updates r5, FIX-001…011.
> Проверь согласованность/реализуемость спецификации и change surface; не выполняй implementation
> или correction planning. Сохрани историю verification r2 и source FVER r2.

Обязательные точки review:

1. §3.3–3.5: все 97 активных AC сохранены, FIX→REQ/AC и deterministic oracles достаточны; NO_CHANGE не PASS.
2. Typed APIs/KnownOrder/refs: early/payloadless/E-only через restart, обязательные consumer contracts,
   все callers/fakes входят в surface, финансовый эффект один, неизвестный payload не синтезируется.
3. Attribution/refusal до effects; facade close retry и AsyncBus fatal boundary; local errors не превращаются
   в fallback, post-RPC failure остаётся Critical; active legacy gates и recalc закрыты без влияния на B.
4. Общий advisory→robot→run→position→identity→payload→trade порядок; WithTx, candidate revalidation,
   bounded DB retry и exact orphan replay без parent creation/enrichment; проверки прямых refs до no-op.
5. ReadDir production boundary, immutable diagnostics, один snapshot; общий builder с реальными core
   components и fake external edges; main partial-start cleanup и две независимые offline assemblies.
6. D1 все existing parent edges; D3 group evidence отдельно от newest payload; source marker/IDs guards,
   обе временные очередности, conservation и transaction rollback. Пользователь подтвердил, что D1/D3
   не применялись вне тестовых БД; modify этих SQL допустим, применение — после окончательного выполнения задачи.
7. 49 modify paths + 94 readonly baseline controls; no generation/new file/delete, без соседнего scope.
8. VER-002: редакционное противоречие H1/H2 устранено, обе неизвестные истории дают одинаковый отказ
   по DEC-009. Проверить самостоятельно; прежний verification finding автор не закрывал.

История и безопасность: FVER-001 ACCEPTED_RISK, FVER-002 RESOLVED, FVER-003…013 OPEN.
Pre-correction snapshot и его границы — §1.1; он не заменяет отсутствующий pre-t63 snapshot.
БД/миграции/runtime в этом этапе не запускались. Tests в будущей реализации — только internal/testdb.URL(t)
и *_test; live, production DB, make generate, commit/push не разрешены.

Основание остановки: [07-fixes-and-updates.md, §5.1–5.2](../../../.claude/prompts/07-fixes-and-updates.md):
> Он выполняется в новой независимой reviewer-сессии по `03-verification.md`.
> При необходимости новой verification: подготовь handoff с revisions и closure checks, затем **остановись для новой сессии**.

Нового approval C не требуется. Следующее действие пользователя — открыть независимую reviewer-сессию
с командой выше; verification и plan в текущем authoring-контексте не выполняются.

SHA-256 constraints r6: `c515ff510c832d89e53699ebff1eac341fa06b062c051dd0deec1b01f1c8d7a7`.


## 9. Новые corrections по результату specification verification r3

Это новый correction subcycle после handoff D r5. Предыдущие FIX-001…011 и одобрения A/B/C
сохраняются без переоткрытия. Источник новых items — OPEN VER-003/004 из независимой
`verification.md` revision 3. Они уточняют потребный implementation surface уже утверждённых FIX-003,
FIX-005 и FIX-009; не объединены, поскольку у них разные причины и closure checks.

### 9.1. Реестр новых items

| FIX | Source | Type | Severity | Status | REQ/AC/CON impact | Plan task | Closure check |
|---|---|---|---|---|---|---|---|
| FIX-012 | VER-003 (verification r3) | SPECIFICATION_CHANGE | MAJOR | PLANNED | REQ/AC NO_CHANGE; CON/change surface review later | task-6.3 | Все typed position transition callers/fakes/tests либо включены в разрешённый modify surface, либо задан совместимый путь без обхода canonical identity/owner/audit guards; compile regression доказывается на execution |
| FIX-013 | VER-004 (verification r3) | SPECIFICATION_CHANGE | MAJOR | PLANNED | REQ/AC NO_CHANGE; CON retry owner/policy review later | task-6.2 | Changed-candidate barrier scenario определяет rollback/retry owner для own tx и WithTx, bounded exhaustion/cancellation outcome и отсутствие повторного broker RPC |

#### FIX-012 — Пропущенный прямой consumer typed position API

- Source/evidence: `verification.md` r3 VER-003. `CON-ARCH-002` требует scoped `OrderRef` для
  `MarkOpening/MarkOpen/MarkClosing/SetCloseOrderID/ClosePosition`; §17 разрешает только inspection
  `internal/store/robot_infra_store_test.go`. Его fixtures вызывают сырые string APIs (`order-2`,
  `order-9`, `order-open`, `order-close`) без persisted order identity. Источник проверки — код и
  тестовая fixture; никакие тесты в этом проходе не запускались.
- Root cause: change surface r6 не согласует нормативную миграцию методов с существующим прямым
  consumer и fixture. Если signatures меняются, тест не компилируется; если оставить raw совместимость,
  fixture не доказывает существование canonical identity и может обходить обязательный контракт.
- Required outcome: все необходимые callers, test fixtures и fakes разрешены как часть atomic consumer
  transition; переход и audit сохраняют только доказанные broker O/NULL плюс canonical identity UUID.
  Невалидная/чужая identity не записывается. Планировщик не выбирает пропущенный artifact.
- Included/excluded: включено согласование signatures, interfaces, реализации, существующих тестов и
  fixtures перехода позиции. Исключены новая product semantics статусов/торговых команд, новые broker
  aliases, финальная смена статуса отложенных t-65 и общая переработка непересекающихся regression tests.
- Requirements impact: **NO_CHANGE предложен** — REQ-DATA-016, REQ-REC-007/009, REQ-COMP-003,
  REQ-FUNC-008, REQ-DATA-009, REQ-ERR-003, REQ-INV-001, REQ-SEC-002 уже требуют typed identity,
  применение известных fills без регресса, scoped writes и отказ чужому owner.
  Before → after observable behavior: без изменения.
- Downstream после approval A: B сопоставляет AC-HAPPY-003, AC-DATA-015, AC-REC-007,
  AC-COMP-004, AC-SEC-004 с существующими oracles и проверяет controls; C обновляет CON-ARCH-002/
  CON-TEST-002 и §17 inventory; D — новая независимая verification из-за изменения surface;
  E — follow-up plan только после D.
- Closure check: заявлены все interface implementers/callers/fakes; разрешённые paths покрывают
  необходимые изменения; тестовая identity создаётся валидным setup, а отказная ветка сохраняет
  parent/ref/audit snapshot и различает owner refusal.

#### FIX-013 — Неопределённый повтор DB-операции после candidate revalidation

- Source/evidence: `verification.md` r3 VER-004. `constraints.md:934–940` требует отменить транзакцию
  и повторить DB-операцию «в прежнем bounded policy». `OrderIdentityStore.inTx` выполняет callback один
  раз либо использует внешнюю транзакцию, не владея её lifecycle; общий bounded retry owner отсутствует.
  `insertTradeWithRetry` в `position/trade_apply.go` принадлежит consumer только для trade persistence;
  CHANGELOG t-34/task-9.6 отличает его от broker retry. Команды/тесты не выполнялись.
- Root cause: target CON добавил ветку candidate revalidation без указания владельца повтора и
  результата при exhaustion для всех writers; особенно для WithTx локальный store не может
  самостоятельно перезапустить часть уже принятой caller transaction.
- Required outcome: определить один исполнимый outcome changed-candidate branch и владельца его
  rollback/retry для собственной и принятой внешней транзакции; сохранить bounded/cancellation и
  post-RPC guarantees, не выполнять broker RPC под lock и не повторять Place.
- Included/excluded: включены CreateOrderRef, RecordEvidence, InsertOutcome, общая writer preparation,
  WithTx callers, transaction lifecycle/error classification и deterministic concurrency seam.
  Исключены новая retry петля/budget без решения, изменение RPC policy, новые транзакции admission
  t-59/t-36 и ослабление identity/content conflicts или атомарности.
- Requirements impact: **NO_CHANGE предложен** — REQ-CONC-003/004 задают доказанную сохранённую связь
  либо различимый конфликт; REQ-CONC-006, REQ-DATA-012 сохраняют один atomic trade replay и rollback
  внешней tx; REQ-DATA-011/015 задают durable early evidence и reuse WithTx; REQ-ERR-004 сохраняет
  post-RPC Critical/no repeated Place; REQ-NFR-001 исключает глобальную сериализацию.
  Новая retry policy сама по себе не является требованием пользователя и не должна появляться на A.
- Downstream после approval A: B подтверждает, что существующие AC-CONC-005…008, AC-DATA-012 и
  AC-ERR-009 дают нужные oracles без новой semantics; C уточняет CON-CONC-002/003 и CON-ERR-002,
  retry owner/policy и transaction seam; D — новая независимая verification; E — plan после D.
- Closure check: barrier воспроизводит изменение candidates; для own tx и WithTx однозначны владелец
  rollback/restart и caller outcome; exhaustion/cancel bounded; successful RPC никогда не повторяется.
  Если решение исключает pre-lock candidate resolution, constraints удаляют неприменимую retry ветку.

### 9.2. Этап A — impact analysis требований

| FIX | REQ impact | Delta / no-change | Downstream impact |
|---|---|---|---|
| FIX-012 | NO_CHANGE предложен — REQ-DATA-016, REQ-REC-007/009, REQ-COMP-003, REQ-FUNC-008, REQ-DATA-009, REQ-ERR-003, REQ-INV-001, REQ-SEC-002 | Requirements уже запрещают подмену типа O/E, требуют canonical refs/known fills и отказ чужой записи. Исправляется полнота consumer/test surface, не внешний результат | B: existing AC-HAPPY-003, AC-DATA-015, AC-REC-007, AC-COMP-004, AC-SEC-004; C: CON-ARCH-002/CON-TEST-002 и §17; D: новое verification revision; E: follow-up plan после D. |
| FIX-013 | NO_CHANGE предложен — REQ-CONC-003/004/006, REQ-DATA-011/012/015, REQ-ERR-004, REQ-NFR-001 | Requirements уже задают атомарность, результат записи, conflict/replay, WithTx и post-RPC outcome. Не вводить новый product retry budget или новое поведение при timeout | B: AC-CONC-005/006/007/008, AC-DATA-012, AC-ERR-009/010/011/012 и AC-NFR-001; C: mechanism в CON-CONC-002/003 и seam CON-TEST-002; CON-ERR-002 NO_CHANGE; D: новая verification revision; E: follow-up plan после D. |

Для обоих items: before → after наблюдаемого product behavior — без изменения. Это proposal impact,
не одобрение implementation outcome и не разрешение менять requirements. Новые oracles/requirements
не предлагаются. Риск FIX-013 ограничен исполнением уже заданных конкурирующих writers; способ
повтора/exhaustion остаётся архитектурным решением C в рамках утверждённых REQ и CON-ERR-002.

### 9.3. Approval и состояние на завершении этапа A

| Stage | Presented revision/delta | Decision | Date/evidence |
|---|---|---|---|
| Requirements impact A — FIX-012/013 | Журнал r6 §9.1–9.2; NO_CHANGE для обоих | APPROVED | 2026-10-02: пользователь «продалжай» после показа impact A |
| Acceptance criteria impact B | — | NOT_STARTED | Только после approval A |
| Constraints impact C | — | NOT_STARTED | Только после approval B |
| Specification verification D | — | NOT_STARTED | Новая независимая 03 после фактических upstream corrections |
| Correction plan E | — | NOT_STARTED | Только после D и отдельного gate |
| Execution F / new final verification G | — | NOT_STARTED | Не начаты |

### 9.4. Этап B — impact analysis acceptance criteria

Для обоих FIX предлагается **NO_CHANGE**: активные AC уже задают outcome и доказуемые oracles.
Добавление AC для выбора между архитектурными способами revalidation/retry было бы привязкой к
случайному механизму. Положительные controls, отказные исходы и validation levels сохраняются.

| FIX | REQ → существующие AC | Предложение | Покрытие и границы |
|---|---|---|---|
| FIX-012 | REQ-DATA-016 → AC-DATA-015; REQ-REC-007 → AC-REC-007; REQ-REC-009/COMP-003 → AC-REC-007, AC-COMP-004; REQ-FUNC-008/DATA-009/ERR-003/INV-001/SEC-002 → AC-SEC-004; account-команда также AC-HAPPY-003 | NO_CHANGE | AC-SEC-004 охватывает position transition и все прямые writers, требует foreign-owner отказ и валидный A control. AC-DATA-015/REC-007 задают настоящий `OrderRef`, сохранение доказанного O/E, restart и single apply; AC-COMP-004 защищает decimal/entry-exit semantics. Fixture должна создать persisted identity; существующие сырые literals не являются valid control. |
| FIX-013 | REQ-CONC-003/004 → AC-CONC-005/006; REQ-CONC-006/DATA-012 → AC-CONC-007/008, AC-DATA-013/014; REQ-DATA-011/015 → AC-CONC-005, AC-DATA-012; REQ-ERR-004 → AC-ERR-009/010/011/012; REQ-NFR-001 → AC-NFR-001 | NO_CHANGE | CONC-005/006 проверяют совместимые/конфликтующие linking outcomes, оба порядка и свежий reader. CONC-007/008 + DATA-013/014 проверяют совместимый replay и content conflict без второго apply. DATA-012 проверяет внешний rollback. ERR-009 запрещает второй Place после RPC; ERR-010/011/012 сохраняют существующий trade retry success/exhaustion/cancellation contract; NFR-001 сохраняет независимый RPC. |

#### Oracles и validation implications

Новых или изменённых нормативных oracles не предлагается. При FIX-012 execution обязан использовать
реальный production transition path и persisted OrderRef fixture; проверка одной новой сигнатуры или
успешный compile не докажут AC-SEC-004/REC-007.

Для FIX-013 barriers и независимые DB connections из AC-CONC-005…008 остаются обязательными.
Повтор попыток/rollback после revalidation — внутренний механизм constraints C, а не новое ожидание AC.
Проверки ERR-010…012 относятся к существующему trade persistence retry: их budget нельзя молча
распространить на identity writers. AC-DATA-012 должен использовать принятую внешнюю transaction;
AC-ERR-009 по-прежнему доказывает ровно один broker RPC и Critical при post-RPC persistence failure.

AC tombstones, IDs, уровни и based_on не меняются. Поскольку requirements revision 3 остаётся неизменной,
предложение сохраняет acceptance_criteria.md revision 3. Если на C будет выбрана архитектура, которая
не способна пройти какой-либо из перечисленных существующих oracle, B NO_CHANGE надо вернуть на review;
ослаблять AC ради implementation удобства нельзя.

### 9.5. Approval B и текущая остановка

| Stage | Presented revision/delta | Decision | Date/evidence |
|---|---|---|---|
| Requirements impact A — FIX-012/013 | Journal r6 §9.1–9.2; NO_CHANGE, requirements 3 | APPROVED | 2026-10-02: пользователь «продалжай» |
| Acceptance criteria impact B — FIX-012/013 | Journal r7 §9.4; NO_CHANGE, AC 3 unchanged | APPROVED | 2026-10-02: пользователь «продолжи» после показа B |
| Constraints impact C | Journal r8 §9.6; proposed CON revision 7 / 50 modify + 93 read-only | AWAITING_APPROVAL | Требуется решение пользователя до изменения constraints.md |
| Specification verification D | — | NOT_STARTED | Новая независимая 03 после фактических upstream corrections |
| Correction plan E | — | NOT_STARTED | После D и отдельного gate |
| Execution F / new final verification G | — | NOT_STARTED | Не начаты |


## 10. История

- 2026-10-02 — verification r3 вернула два новых OPEN MAJOR: VER-003 direct consumer surface и VER-004 candidate revalidation retry ownership.
- 2026-10-02 — пользователь поручил «проведи анализ сразу 2 доработок»; создан correction subcycle FIX-012/013.
- 2026-10-02 — пользователь «продалжай» после impact A; approval A для FIX-012/013 зафиксирован, оба items APPROVED по outcome/routing. Requirements r3 сохранена; начат B.
- 2026-10-02 — этап B для FIX-012/013 предложил NO_CHANGE по AC r3; oracles и validation implications перечислены в §9.4; ожидается approval. AC, constraints и plan не изменялись.


### 9.6. Этап C — impact analysis constraints и change surface

#### FIX-012 — включить существующих callers в разрешённый surface

**Root cause / scope:** инвентаризация direct calls подтверждает один пропуск: `internal/store/robot_infra_store_test.go`
единственный файл, который оставлен read-only при прямых вызовах строковых `ClosePosition`/`MarkOpen`.
Он содержит десять мест вызова в тестах открытия/закрытия, идемпотентности, аудита и границы переходов.
Остальные найденные callers уже принадлежат modify paths: `position_store_opening_test.go`,
`position_store_closing_test.go`, `account_identity_integration_test.go`, `position/db_integration_test.go`,
`position/trade_apply_db_test.go`, `position/helpers_test.go`, `position/book_closing_test.go` и
`bench/tradepath_bench_test.go`. Production путь проходит через `store/position_store.go`,
`position/shared.go`, `book.go`, `order_apply.go`, `book_recovery.go`; они уже разрешены на изменение.

**Предлагаемый CON impact — REVISE, без изменения API-outcome:**

- `CON-ARCH-002`: уточнить обязательный typed OrderRef для всех уже перечисленных transition APIs и атомарное
  сохранение canonical UUID, настоящего O/NULL и audit. Не добавлять raw compatibility overload.
- `CON-TEST-002`: direct callers и fakes всех implementers считаются частью transition migration. Для каждого
  успешного transition fixture обязана иметь persisted identity с тем же account/position; запретная/чужая
  identity остаётся negative control. Переходы draft→opening без broker identity остаются разрешёнными там,
  где их допускает lifecycle; их нельзя искусственно снабжать будущим broker UUID.
- §17 change surface: заменить действие строки `internal/store/robot_infra_store_test.go` с
  `проверить без изменения` на `изменить`; ответственность — перевести успешные open/close/ref повторные
  сценарии на созданные тестом `OrderRef`, сохранив NULL-price/PnL и audit oracles. Тестовый сценарий не
  является production compatibility API.
- Другие paths: дополнительных artifact сверх существующих modify entries не найдено. В частности,
  interfaces/fakes и перечисленные tests уже входят в modify inventory. Никакого нового файла, mockgen,
  migration или generated artifact не требуется.

**Полный impact inventory:** существующие 143 paths сохраняются; после изменения одной action строки —
50 modify / 93 read-only. Нет отсутствующих paths. Запись выполняется только в предусмотренные paths;
старые completed tasks/checkpoints не переписываются. В closure review проверяются все symbols и direct callers,
не только test файл, давший исходный counterexample.

**Отвергнутые альтернативы:** оставить raw overload — сохраняет обход и невозможные legacy fixtures;
оставить тест read-only — ломает compile при утверждённой сигнатуре; добавить новый тестовый файл — не устраняет
прямые callers и без необходимости расширяет inventory.

**Риски:** valid fixtures потребуют подготовки canonical store evidence до status transition; это усиливает
реалистичность AC, но может выявить неучтённые существующие setup assumptions. Внешнее broker поведение,
trade math и t-65 status ordering не меняются. D1/D3 не затрагиваются.

#### FIX-013 — убрать неоднозначную ветку retry после candidate revalidation

**Root cause / scope:** CON-CONC-003 revision 6 разрешает pre-lock candidate resolution, требует re-read после
lock acquisition, а supplemental correction r6 предписывает повтор операции при изменившемся наборе.
`OrderIdentityStore.inTx` не имеет общего bounded retry owner; внешний WithTx принадлежит caller. Переносить
trade consumer retry на order/evidence writers или повторять operation fragment внутри принятой транзакции
нельзя без новой policy.

**Рекомендуемый механизм C:** запретить pre-lock candidate resolution для write decisions. Writer валидирует
вход и во внешней точке операции собирает все предъявленные typed keys (O/E и trade key), сортирует и
берёт advisory locks до robot → run → position parents. Пока key locks удерживаются, он читает candidate set
и проверяет immutable content без row lock. Точный допустимый orphan replay возвращает no-op до parent
validation/enrichment, как требует CON-DATA-003/FIX-006. Для любой новой записи или alias mutation затем
берутся необходимые parent locks и выполняются повторная row read/CAS, identity/payload/trade locks и write
в нормативном порядке. Вложенный helper использует подготовленный outer lock set и не начинает новый
acquisition ключа или нижнего parent tier после position. Для InsertOutcome полный intent (trade key, order
alias и parents) передаётся общей preparation до evidence helper.
Поскольку все writers предъявленного typed alias используют тот же key lock, candidate set стабилен от
locked lookup до решения; отдельная «изменился candidate set → повторить DB operation» ветка и её retry
policy не нужны. Input, для которого нельзя заранее получить нужные keys без read decision, должен быть разобран
на C по известному production caller; нельзя вернуть неопределённый retry planner-у.

- `CON-CONC-002`: REVISE — нормативно потребовать collect keys из предъявленного input до parent locks;
  candidate lookup — только после key locks; exact orphan replay решается до parent validation, а mutation
  продолжает после parent locks с SQL UNIQUE/FK/immutability и финальной re-read/CAS. Никакого broker RPC под transaction/locks.
- `CON-CONC-003`: REVISE — удалить разрешение pre-lock candidate resolution для write branch и правило
  «изменившийся набор отменяет transaction и повторяет DB-операцию». Для writes зафиксировать один проход candidate resolution под prepared advisory locks; read-only preflight
  может оставаться, но не задаёт locked candidates/write decision.
- `CON-ERR-002`: NO_CHANGE. После удаления ветки «changed candidates → retry» не появляется новый retry owner/budget; действующие conflict/legacy refusal остаются non-transient, а post-RPC persistence сохраняет Critical и один Place. Обычные DB failures продолжают обрабатываться существующим caller policy.
- `CON-TEST-002`: добавить deterministic two-connection barrier: оба writers предъявляют пересекающиеся
  aliases; один ждёт lock, затем после commit/rollback читает финальный candidate set и возвращает сохранённый
  result/replay/conflict. Проверяются оба порядка и свежий reader; подсчёт retries не требуется, oracle задают
  AC-CONC-005…008. WithTx rollback проверяется AC-DATA-012.
- §17: responsibilities существующих `internal/store/account_scope.go`,
  `internal/store/order_identity_store.go`, `internal/store/order_store.go`, `internal/store/finam_trade.go`,
  `internal/store/order_identity_store_test.go`, `internal/store/account_identity_integration_test.go`
  уточнить как collect-keys-before-parent и candidate resolution under locks; все эти paths уже modify.
  `internal/store/finam_trade_store_test.go` остаётся read-only: его существующие Insert/read/schema cases не владеют новым writer barrier. Новый InsertOutcome/concurrency seam размещается в уже modify `order_identity_store_test.go` и `account_identity_integration_test.go`; тестовой правки в finam_trade_store_test.go не требуется.

**Отвергнутые альтернативы:**

1. Новый generic bounded retry для всех DB writers — расширяет retry owner/budget, включая post-RPC order
   persistence и WithTx callers; лишний механизм при доступных до parent-lock key aliases.
2. Повторить trade InsertOutcome через `insertTradeWithRetry` — не покрывает RecordEvidence/CreateOrderRef,
   превращает общий store contract в зависимость от position consumer и смешивает retry ownership.
3. Оставить pre-read/revalidate/retry как есть — оставляет VER-004 открытым.
4. Вернуть кандидатный mismatch как success/no-op без разрешения aliases — нарушает AC-CONC-005/006 и REQ-CONC-004.

**Новые риски/ограничения:** ключевые advisory locks держатся во время candidate query; запрос должен оставаться
узким/indexed и transaction bounded. Нового account-wide/global lock нет; независимые O/E namespaces и accounts
не сериализуются общей очередью. Для внешнего WithTx caller владеет commit/rollback всего transaction;
store не retry-ит отдельный фрагмент. При ordinary DB error caller получает error и применяет уже существующий
policy — не повторяет broker RPC из-за него.

**Change surface C:** production files above плюс уже разрешённые writers/tests; read-only test inventory не
расширять неявно. Database migrations, schema, metrics, config, generated artifacts и docs по соседним задачам
не требуют изменения для выбранного механизма. Если caller scan или DB schema покажет дополнительный необходимый
path, stop до изменения и внесение его в inventory через этот correction flow.

#### Матрица ADR/CON

| FIX | ADR | CON impact | Результат |
|---|---|---|---|
| FIX-012 | ADR-004 NO_CHANGE | CON-ARCH-002 REVISE; CON-TEST-002 REVISE; CON-DATA-009 и CON-CONC-001 NO_CHANGE | Typed transition и допустимые fixtures/callers входят в разрешённый surface; owner guard semantics уже нормативны |
| FIX-013 | ADR-004 NO_CHANGE | CON-CONC-002/003 REVISE; CON-TEST-002 REVISE; CON-ERR-002 NO_CHANGE | Удалить pre-lock candidate/write branch и повтор по changed set; candidate decisions только при удержании общего key lock |

#### Точные surface deltas

Одна строка §17 меняет action: `internal/store/robot_infra_store_test.go` read-only → modify.
Уже modify rows уточняют responsibility/FIX mapping: `internal/store/position_store.go`,
`internal/store/position_store_opening_test.go`, `internal/store/position_store_closing_test.go`,
`internal/trading_robot/position/db_integration_test.go`,
`internal/trading_robot/position/trade_apply_db_test.go`, `internal/trading_robot/position/helpers_test.go`,
`internal/trading_robot/position/book_closing_test.go`, `internal/trading_robot/bench/tradepath_bench_test.go`,
`internal/store/account_scope.go`, `internal/store/order_identity_store.go`, `internal/store/order_store.go`,
`internal/store/finam_trade.go`, `internal/store/order_identity_store_test.go`,
`internal/store/account_identity_integration_test.go`.
Новые paths не предлагаются. `finam_trade_store_test.go` остаётся read-only: его generic Insert/read/schema
fixtures не нужны для выбранного canonical writer barrier.

#### Rejected alternatives / remaining risk

Новый общий retry loop расширил бы бюджет, ownership и внешние transaction semantics; оставить
pre-read/revalidate/retry — не закрывает VER-004; raw overload или read-only fixture — не закрывает VER-003.
Выбранный lock-through-query механизм может увеличить ожидание конкурентного того же alias writer, поэтому
SQL должен оставаться узким и transaction bounded; независимые aliases и accounts не получают общий сериализатор.

#### Предлагаемые revisions и gates

| Artifact | До | Предложение после approval C | Причина |
|---|---:|---:|---|
| requirements.md | 3 | 3 (NO_CHANGE, A approved) | Наблюдаемое поведение неизменно |
| acceptance_criteria.md | 3 | 3 (NO_CHANGE, B approved) | Existing oracles сохраняются |
| constraints.md | 6 | 7 | CON-ARCH-002, CON-TEST-002, CON-CONC-002/003 и §17 action/owners уточняются; CON-ERR-002 NO_CHANGE |
| verification.md | 3 | новая независимая revision после C | Изменяется change surface и механизм transaction/recovery |
| plan.yaml/status/checkpoints | 1 / completed | без изменений до E | E требует актуального D и отдельного plan approval |

Никаких нормативных файлов до approval C не изменять.

### 9.7. Approval C и текущая остановка

| Stage | Presented revision/delta | Decision | Date/evidence |
|---|---|---|---|
| Requirements impact A — FIX-012/013 | NO_CHANGE, requirements r3 | APPROVED | 2026-10-02: пользователь «продалжай» |
| Acceptance criteria impact B — FIX-012/013 | NO_CHANGE, AC r3 | APPROVED | 2026-10-02: пользователь «продолжи» |
| Constraints impact C — FIX-012/013 | Journal r8 §9.6; constraints r7, 50 modify / 93 read-only | APPROVED | 2026-10-02: пользователь «продолжай» после C |
| Specification verification D | verification r5, inputs 3/3/7 | ГОТОВО К ПЛАНИРОВАНИЮ | Независимый verdict; 0 BLOCKER/MAJOR, 2 MINOR с доказанным отсутствием plan impact |
| Correction plan E | — | NOT_STARTED | После D и отдельного approval |
| Execution F / new final verification G | — | NOT_STARTED | Не начаты |

## 10. История

- 2026-10-02 — verification r3 вернула два новых OPEN MAJOR: VER-003 direct consumer surface и VER-004 candidate revalidation retry ownership.
- 2026-10-02 — пользователь поручил «проведи анализ сразу 2 доработок»; создан correction subcycle FIX-012/013.
- 2026-10-02 — пользователь «продалжай» после impact A; approval A для FIX-012/013 зафиксирован, оба items APPROVED по outcome/routing. Requirements r3 сохранена; начат B.
- 2026-10-02 — этап B для FIX-012/013 предложил NO_CHANGE по AC r3; oracles и validation implications перечислены в §9.4; ожидается approval. AC, constraints и plan не изменялись.
- 2026-10-02 — пользователь «продолжи» после B; B APPROVED, оба AC impact items NO_CHANGE. Начат C; constraints r6 не изменялись.
- 2026-10-02 — этап C предложил два surface/mechanism corrections; constraints r7 не записана, ожидался approval C.
- 2026-10-02 — пользователь «продолжай» одобрил C; constraints обновлена до r7, requirements/AC остались r3. Журнал обновлён до r9; независимая verification D должна быть выполнена в новой сессии.

## 11. Correction plan E — approved mapping

Plan revision 2 based_on REQ/AC/CON/verification 3/3/7/5 добавляет phase-6 после phase-5. Предыдущие 12 tasks,
5 phases и их approved checkpoints остаются неизменны. Tasks 6.1–6.5 используют только 50 modify paths из
constraints §17; повторные writers зависят от предыдущих task. AC/CON coverage и точный FVER→FIX→task→artifact→
validation mapping находятся в `plan.yaml` → `coverage.corrections`. All active 97 AC re-run является checkpoint gate.

Approval: пользовательская команда «продолжай» после представления correction plan E; интерпретирована как approval
показанного package. Это не команда на execution. FIX-001…013 переведены в PLANNED; FVER-003…013 остаются OPEN
до новой независимой final verification. FVER-001 ACCEPTED_RISK и FVER-002 RESOLVED сохранены.

## 12. FIX-014 — guarded OrderRef compatibility adapter

### Источник и причина

Источник correction: blocker task-6.3, возникший при согласовании typed position transitions с уже существующими
raw-signature callers `internal/trading_robot/position/book.go`, `book_recovery.go` и `order_apply.go`.
Последовательность task-6.3/task-6.4 не оставляла совместимого пути для этих callers после перехода на typed
OrderRef. Это defect границы/декомпозиции implementation surface, а не новый пользовательский behavior.
Решение пользователя по варианту 3 разрешило guarded compatibility adapter с обязательной проверкой
сохранённой identity; оно не одобряет выполнение implementation до новых D и E.

### Одобренный impact A/B/C

| Этап | Результат | Основание и downstream |
|---|---|---|
| A — requirements | NO_CHANGE, REQ/requirements r3 | Existing behavior и ownership rules уже требуют scoped identity и отказа при недоказанной связи; adapter меняет только совместимость внутреннего caller surface. |
| B — acceptance criteria | NO_CHANGE, AC r3 | Существующие negative oracles покрывают unresolved, unknown и foreign-owner identity; CON добавляет конкретные проверки границы adapter без ослабления AC. |
| C — constraints/change surface | REVISE, constraints r8 | CON-ARCH-002 разрешает только source-compatible adapter, который разрешает сохранённый scoped OrderRef и делегирует typed transition. Adapter не создаёт identity/alias и не записывает raw ID напрямую. CON-TEST-002 фиксирует positive persisted-ref и negative unresolved/E-only/foreign-owner cases. Существующие callers находятся в task-6.4; downstream plan должен исправить sequencing/dependency, сохранив artifact ownership. |

Одобрение пакета: пользовательская команда «продолжай» 2026-10-03 после представления варианта 3 и его
impact-пакета. Одобрены только указанные A/B/C deltas: requirements r3 и AC r3 остаются без изменений;
constraints r8 является единственной нормативной записью этого correction. Требуемые oracles — успешная
делегация для разрешённого persisted OrderRef и отказ для отсутствующей/unresolved identity, E-only evidence
и identity чужого account/position. Прямое создание alias, запись raw ID и обход typed transition запрещены.

### Изменения и границы

- Изменённый нормативный artifact: `constraints.md` r7 → r8; журнал зафиксирован в r12.
- Не менялись: `requirements.md` r3, `acceptance_criteria.md` r3, `verification.md`, `plan.yaml`, `status.md`,
  checkpoints, implementation code и tests.
- Сохранённый source surface: три caller-файла task-6.4 выше; adapter/typed transition ownership и точные
  artifacts должны быть определены независимой D и correction planning E. Не добавлять новые paths без
  одобренного inventory.
- Отклонённые варианты: удалить raw callers сразу (нарушает необходимую совместимость sequencing); разрешить
  adapter создавать aliases либо напрямую сохранять raw IDs (обходит persisted evidence и scope guard); оставить
  adapter без проверки owner (может применить чужую позицию). Реализацию через эти варианты не начинать.
- Риск: локальный adapter способен скрыть неполную identity, если его отказные ветви не проверяются отдельно.
  Поэтому adapter обязан отказывать fail-closed, а новая D должна подтвердить непротиворечивость oracle и
  surface до plan revision.

### Статус и handoff

FIX-014 — APPROVED, не PLANNED. Verification r5 (inputs 3/3/7) и correction plan r2 устарели после constraints
r8. Следующий обязательный шаг — независимый этап D на requirements/AC/constraints 3/3/8; D должен проверить
нормативную согласованность, тестовые oracles и lineage, включая открытые FVER-005/006. До результата D
correction planning E не начинается. Если D пройдёт, E требует отдельного approval пользователя; execution F
также требует отдельной команды. FVER-005/006 и остальные findings остаются OPEN до независимой final
verification; прежний FVER-001 ACCEPTED_RISK не переобозначается как закрытый.

### История r12

- 2026-10-03 — восстановлена полная запись одобренного impact package FIX-014, уже отражённого constraints r8;
  подтверждены неизменность requirements/AC r3 и запрет начинать E до независимой D на lineage 3/3/8.

## 13. Редакционное закрытие D и предложение E

2026-10-03 пользователь поручил: «миноры исправь сразу и продолжай». Это разрешает редакционные
правки VER-005/006/007 и переход к подготовке E после независимой verification r6.

Constraints r8 сохранена по 07 §9.8: уточнены key→lookup→parent/row locks, узкое исключение FIX-014
в историческом blanket запрете и текущие сводки. Строка robot_infra_store_test.go перенесена в modify.
Все 143 полные строки path/action/responsibility/links до/после идентичны; 50 modify / 93 read-only.
Нормативный контракт, coverage и scope не изменены. Verification r7 закрывает три editorial MINOR,
сохраняет r6 дословно и переиспользует её независимый нормативный verdict по 07 §5.1.
REQ/AC 3/3, текущий plan/status/checkpoints, implementation и final-verification не изменялись.

### Конкретное предложение plan r3 — ещё не утверждено

- based_on 3/3/8/7; max_phases 7. Phases 1–5, tasks 6.1/6.2, их evidence неизменны.
- task-6.3 предлагается оставить CANCELLED tombstone с полным прежним определением и blocked history;
  approval этого пакета явно разрешит замену, но не превратит прежние попытки в PASS.
- Добавляется phase-7/task-7.1: весь исходный scope task-6.3 плюс guarded adapter FIX-014.
  Те же 12 artifact paths; никакого расширения approved inventory.
- phase-7 зависит от approved phase-5 и COMPLETE task-6.2, а не от всей phase-6.
  Это явное исключение для interleaved correction, исключающее цикл зависимостей.
- task-6.4 зависит от task-7.1 и APPROVED checkpoint phase-7; существующие book/recovery/order callers
  переводятся на typed API в пределах её прежних artifacts. task-6.5 следует за task-6.4.
- После checkpoint phase-7 и команды продолжения возобновляется phase-6. Её полный checkpoint на
  97 AC сохраняется; completion criterion учитывает replacement 7.1 вместо cancelled 6.3.
- Active coverage/owner ссылки на 6.3 разрешаются в 7.1 явным supersession mapping;
  исторические mappings остаются. FIX-014 связан с FVER-003/005/006/011 и VAL-7.1-001…006.
- Три прежние validation процедуры 6.3 перенесены под новые IDs; добавлены adapter store controls,
  executor/position regressions и diff gate. Все обязательные subcases должны реально исполняться.
  Only testdb.URL(t)/ *_test, offline broker; SKIP/NOT_RUN не PASS, FVER не закрываются.

Review artifacts: `/tmp/t63-plan-r3-proposed.yaml`, `/tmp/t63-plan-r3.diff`,
`/tmp/t63-status-r3-proposed.md`. Это preview; файлы plan.yaml/status.md не записаны.
Статическая проверка YAML, task DAG, сохранности completed definitions и исходной task-6.3,
50 уникальных active artifact owners и hashes lineage 3/3/8/7 — PASS.
Runtime/build/DB/migrations/live/generation — NOT_RUN (этап планирования).

Approval E: PENDING. По 07 §6.5: «До записи plan/status … Запроси approval correction plan … Остановись».
После approval записываются plan/status/journal; execution требует отдельной команды.

## 14. Approval correction plan r3

2026-10-03 пользователь ответил «продолжай» на представленный plan r3 и прямой вопрос
«Утверждаешь этот план, включая замену task-6.3?». Approval E — APPROVED.
Предложение §13 сохранено как история; его PENDING/preview относятся к моменту до этого approval.

Записаны plan.yaml r3 на inputs 3/3/8/7 и status.md. FIX-014 → PLANNED.
Task-6.3 → CANCELLED tombstone; полное прежнее определение, validation attempts и blocked history сохранены.
Phase-7/task-7.1 → NOT_STARTED, overall → IN_PROGRESS. Phase-6 остаётся BLOCKED до завершения
замены и approval checkpoint phase-7; затем task-6.4 → task-6.5 → полный checkpoint phase-6 по 97 AC.
Ранее выполненные tasks/checkpoints, нормативные REQ/AC/CON/verification и FVER не изменены.

Проверки: YAML/lineage/hash, DAG, 50 уникальных active artifact owners, неизменность завершённых
определений и сохранность исходного task-6.3 — PASS. Runtime/build/DB/live/generation — NOT_RUN.
Approval не является PASS реализации; FVER-003…013 остаются OPEN.
Следующий шаг: отдельная команда на execution phase-7; по execution_policy плана — новая сессия AGENTS.md.
Основание остановки: 07 §6.5, «После approval запиши только plan.yaml, status.md и fixes-and-updates.md.
Не начинай execution без отдельной команды пользователя».


## 15. FIX-015 — persisted transition fixture в границе phase-7

### 15.1. Источник, классификация и snapshot

- ID: FIX-015. Статус: PROPOSED. Класс: PLAN_OR_PROCESS.
- Источник: status.md, «Блокер phase-7 — 2026-10-03», task-7.1 SCOPE_OR_ARTIFACT.
- Директива: пользователь «продолжай» после рекомендации добавить отсутствующий fixture через этап 07.
  Это поручение продолжить correction flow; approval ещё не показанного A/B/C либо plan delta не заявляется.
- Root cause: VAL-7.1-005 требует весь position package green, но direct real-store transition fixture
  `TestDB_ApplyTrade_EntryBeforeOpenOrderID` отнесён только к downstream task-6.4. Guarded adapter
  сохраняет сигнатуру, но обоснованно отказывает отсутствующей persisted identity.
- Evidence: trade_apply_db_test.go:130–132 создаёт O только в fakeLocalOrders; helper:469 меняет map.
  Входной trade создаёт persisted `o-open`. MarkClosing на строке 152 ожидает успех для `o-close`,
  чей первый persisted trade появляется лишь после закрытия, на строке 159. Это inspection, не test FAIL.
- Входы: REQ r3, AC r3, CON r8, verification r7 READY, plan r3 READY/APPROVED. Все четыре
  SHA-256 нормативных входов повторно совпали с plan.baseline.input_sha256.
- Status: overall BLOCKED; phases 1–5 COMPLETE/checkpoints APPROVED; phase-6 BLOCKED;
  task-6.1/6.2 COMPLETE, task-6.3 CANCELLED, task-6.4/6.5 NOT_STARTED;
  phase-7/task-7.1 BLOCKED до production-правок. Последний approved checkpoint — phase-5.
- Исходные FVER r2 и их verdicts не изменяются. Текущая correction не закрывает FVER.
- Baseline: существующий dirty working tree; relevant diff trade_apply_db_test.go прочитан,
  прежние account/binding изменения сохранены. Ни один implementation artifact в этой correction не изменён.

### 15.2. Полный proposed impact A/B/C

| Слой | Решение | Обоснование и affected IDs |
|---|---|---|
| A — requirements | NO_CHANGE, r3 | REQ-DATA-016, REQ-INV-004, REQ-REC-009 уже требуют доказанной identity, проверки до effects и сохранения financial behavior. Fixture обязан выполнить preconditions; новое поведение не добавляется. |
| B — acceptance criteria | NO_CHANGE, r3 | AC-DATA-015, AC-SEC-004, AC-EDGE-007 и действующие regression assertions сохраняются. Успех при persisted ref и отказ при отсутствии ref не меняются; fixture не ослабляет отрицательные controls. |
| C — constraints/ADR и общий change surface | NO_CHANGE, r8 | CON-ARCH-002 требует persisted ref, CON-TEST-001/002 — real DB fixture и финансовые oracles. §17 уже содержит trade_apply_db_test.go с action «изменить», responsibility canonical financial effects/refusal и consumers trade_apply/store/testdb. Новый path, seam, механизм или permission не вводится. |

Proposed normative diff REQ/AC/CON: пустой. Изменение касается только sequencing/ownership в plan.
Общий inventory constraints остаётся 50 modify / 93 read-only; из 12 artifacts task-7.1 предлагается
сделать 13 за счёт уже существующего общего path. Downstream task-6.4 сохраняет своё отдельное
modify responsibility и зависимость от task-7.1 плюс APPROVED checkpoint phase-7.

Точный дополнительный implementation artifact для последующего E:

```yaml
- path: internal/trading_robot/position/trade_apply_db_test.go
  action: modify
  responsibility: >-
    Подготовить persisted scoped OrderRef для прямых успешных position transitions
    в TestDB_ApplyTrade_EntryBeforeOpenOrderID. До MarkClosing сохранить доказанную
    identity закрывающей заявки того же account/robot/position. Сохранить порядок
    раннего входного trade до привязки open ref, позднего выходного trade после
    закрытия и все проверки entry/exit fill price и profit. Не ослаблять guards,
    не создавать identity в adapter либо общих fake/setup скрытым побочным эффектом.
```

Included: только fixture preparation и согласованное распределение этого path между tasks.
Excluded: изменение trade attribution/retry/recovery, финансовых формул, runtime caller scope,
DB schema/migrations, rollout, брокерского контракта, testdb guard, генерация и новые зависимости.
Прежние 12 artifacts task-7.1 сохраняют свои responsibilities без изменений.

Closure: весь VAL-7.1-005 реально исполняется на guarded *_test DB без SKIP; указанный тест
сохраняет ранний вход, поздний выход, entry=100, exit=200, profit=(200−100)*5. До перехода
подтверждается persisted close ref с тем же account/robot/position. VAL-7.1-004 продолжает
доказывать отказ unknown/unresolved/foreign refs и отсутствие adapter materialization.
На E требуется синхронизировать artifact count/union, diff gate, overlap ownership и mapping FIX-015.

### 15.3. Reuse D и downstream

Предложен reuse verification r7 по 07 §5.1: correction строго PLAN_OR_PROCESS; нормативные
документы, общий path/action/responsibility inventory, test seam, rollout и safety остаются прежними.
Тест уже использует real PositionStore, testdb.URL(t) и тот же финансовый oracle; исправляется
недостающая precondition до transition, предписанная CON-ARCH-002/CON-TEST-002. Текущая verification
имеет актуальную lineage 3/3/8, открытых VER нет. Новая независимая D для этой дельты не требуется.
Если при E обнаружится необходимость менять общую responsibility/seam/CON, reuse аннулируется:
новая дельта должна пройти C и независимую D.

После approval A/B/C: correction planning E повышает plan revision 3→4, сохраняя input lineage
3/3/8/7 и completed/in-progress history. Точный plan delta показывается перед записью по 07 §6.5;
настоящий пакет не заменяет approval ещё не подготовленного плана. Execution и final verification
сохраняют отдельные gates. История blocker и старые checkpoints не переписываются.

### 15.4. Альтернативы, риски и решение

- Отклонено: разрешить adapter создавать identity — прямое нарушение FIX-014.
- Отклонено: пропустить тест либо сузить VAL-7.1-005 — ослабление обязательной validation.
- Отклонено: скрыто наполнять БД из общего fake/setup — нарушение ownership и риск ложного PASS.
- Более широкий вариант: перестроить порядок task-6.4/phase-7; для одного fixture не требуется.
- Риск предлагаемого исправления: раннее создание close trade изменило бы проверяемый порядок.
  Поэтому создаётся только identity/order evidence, выходной trade остаётся после closed.
  Финансовые assertions и отрицательные adapter controls сохраняются.
- Rollout/rollback: это test/decomposition correction; новых runtime или DB операций не добавляется.

Approval A/B/C: PENDING. После показа пакета требуется единое approval по 07 §1.4.
В этом проходе изменён только fixes-and-updates.md; plan/status/нормативные документы и код не менялись.
Проверки: input hashes и существующий §17 inventory — PASS (static); runtime/build/DB/live/generation — NOT_RUN.


## 16. FIX-015 — approval impact и предложение plan r4

### Одобрение A/B/C и reuse D

Пользователь ответил «продолжай» на прямой вопрос «Утверждаешь этот пакет для подготовки plan r4?»
после показа §15: дополнительный fixture artifact, неизменные REQ/AC/CON и reuse verification r7.
FIX-015 → APPROVED. A/B/C имеют одно общее approval evidence; прежняя запись PENDING в §15
остаётся историей до этого решения. Normative delta отсутствует, поэтому запись REQ/AC/CON не нужна.
Reuse D принят по обоснованию §15.3 и 07 §5.1; lineage 3/3/8/7 актуальна.

### Конкретный delta E

Review artifacts (preview, не рабочие plan/status):

- `/tmp/t63-plan-r4-proposed.yaml` — полный proposed plan r4, status ОЖИДАЕТ УТВЕРЖДЕНИЯ.
- `/tmp/t63-plan-r4.diff` — точный diff относительно текущего plan r3.
- `/tmp/t63-status-r4-proposed.md` — предлагаемый status после approval, явно помеченный PREVIEW.

Изменения:

1. Plan revision 3→4, inputs остаются REQ/AC/CON/VER 3/3/8/7. Approval E r4 пока PENDING.
2. Task-7.1 получает тринадцатый modify artifact trade_apply_db_test.go с responsibility из §15.2.
   Остальные 12 artifacts неизменны. FIX-015 добавлен в description и отдельный correction mapping.
3. Task-6.4 сохраняет свой scope и добавляет явный prior_writer=task-7.1 для этого path;
   её прежняя dependency и checkpoint gate уже задают нужный порядок.
4. VAL-7.1-005 сохраняет команду полного executor/position прогона; уточнены precondition
   persisted owner/ref и oracle TestDB_ApplyTrade_EntryBeforeOpenOrderID: ранний вход,
   поздний выход, entry=100, exit=200, profit=500. VAL-7.1-004 продолжает доказывать refusal.
5. VAL-7.1-006 включает новый path; checkpoint phase-7 ограничивает diff 13 artifacts.
   Все шесть validations и CP-phase-7-evidence обязательны, без SKIP/NOT_RUN/no-tests PASS.
6. Correction_revision_4 содержит FIX→REQ/AC/CON→task→artifact→validation mapping, reuse D,
   overlap ownership и границы approval/execution. Correction_revision_3 сохранена как история.
7. После approval plan/status/journal синхронизируются: task-7.1/phase-7 NOT_STARTED,
   overall IN_PROGRESS; исходный BLOCKED сохраняется в истории с новым resolution.
   Phase-6 ждёт COMPLETE task-7.1 и APPROVED checkpoint phase-7 плюс продолжение пользователя.

Поправка к существующей follow-up phase вместо новой phase-8 предлагается явно:
в task-7.1 не было production changes и runtime validation, только preflight BLOCKED.
Никакие completed/in-progress task definitions не меняются. Task IDs и прежний CANCELLED
6.3 tombstone остаются. Approval E должен покрыть именно эту поправку к неисполненному artifact set.
Обязательный downstream phase-6 checkpoint по 97 AC и новая независимая 06 сохраняются.

Safety: только internal/testdb.URL(t) и *_test, offline broker; никаких live/production DB,
генерации или новых миграций. Execution requires separate command, как в действующей execution_policy.

### Проверки proposed plan

PASS (static): YAML parsed; task DAG ацикличен, все dependency IDs существуют; наборы phase/task IDs
сохранены; изменены только неисполненные task-7.1 и task-6.4. Phases 1–5, tasks 6.1/6.2,
task-6.3 tombstone, coverage и correction_revision_3 структурно равны r3. Все input hashes совпадают.
13 существующих task-7.1 paths точно совпадают с VAL-7.1-006 diff gate; active artifact union
остаётся 50 и полностью входит в modify inventory constraints §17. Whitespace preview чист.
Первый YAML parse preview выявил неэкранированный двоеточием fragment в expected; исправлен
только preview, повторный parse PASS. Runtime tests/build/DB/migrations/live/generation NOT_RUN.
Рабочие plan.yaml/status.md, нормативные документы, checkpoints и implementation не изменены.

Approval E: PENDING. Остановка по 07 §6.5: «До записи plan/status … Запроси approval correction plan … Остановись».
После approval записываются plan.yaml/status.md/fixes-and-updates.md; execution требует отдельной команды.


## 17. FIX-015 — самостоятельная корректировка и продолжение

Пользователь ввёл постоянное разрешение task_flow §3.4 и поручил продолжить задачу. Plan r4 применён без отдельного approval E; FIX-015 IN_PROGRESS, artifact blocker RESOLVED, phase-7/task-7.1 IN_PROGRESS. Исторические PENDING сохранены как состояние до новой директивы. REQ/AC/CON/VER и checkpoints не менялись. Реализация продолжается до checkpoint phase-7; FVER не закрываются.


## 18. Phase-7 реализована

Task-7.1 COMPLETE; VAL-7.1-001…006 и CP-phase-7-evidence PASS. FIX-014/015 IMPLEMENTED по checkpoint_phase-7.yaml (AWAITING_APPROVAL), не VERIFIED. 13 artifacts, refs/audit/owner/no-op/rollback и post-RPC Critical controls доказаны. Phase-6/task-6.4 ожидает approval checkpoint phase-7 и продолжения. История прежних PENDING/BLOCKED и FVER сохранена; независимая приёмка не выполнялась.


## 19. Approval phase-7 и high-context handoff

Пользователь «продолжи» одобрил checkpoint phase-7 и продолжение к task-6.4. FIX-014/015 остаются IMPLEMENTED, не VERIFIED. Phase-6 возобновлена; task-6.4 ещё не начата. По AGENTS.md выполнена остановка на high-context boundary; следующая implementation-сессия продолжает без повторного approval. История и validation evidence phase-7 сохранены.


## 20. FIX-016 — пропущенный per-source marker D3

### 20.1. Источник, authorization и revision snapshot

- Source: status.md §«БЛОКЕР: task-6.4», undefined-column evidence в `/tmp/t63-task64-guard.log`.
- Директива пользователя: «ПРОДОЛЖАЙ С: вариант 1» — correction route 07 для недостающего schema marker, затем продолжение task-6.4 после утверждённого correction plan.
- Класс: IMPLEMENTATION_ONLY + PLAN_OR_PROCESS; это не изменение нормативной спецификации. Статус FIX-016: APPROVED по outcome/routing, ещё не PLANNED.
- Root cause: D3 реализует только identity.unresolved_legacy и legacy_source. Обязательный отдельный finam_orders.legacy_identity_unresolved, его partial indexes и source guards отсутствуют. Последующая runtime-проверка из task-6.4 обнаружила неполноту результата completed task-6.1.
- Снимок: REQ/AC/CON/VER = 3/3/8/7; plan r6 READY; FVER r2 ТРЕБУЕТ ДОРАБОТКИ. SHA-256 четырёх нормативных inputs совпадают с plan.baseline.input_sha256.
- Phases 1–5,7 COMPLETE, checkpoints APPROVED; последняя approved phase-7. Phase-6/task-6.4 BLOCKED; task-6.1/6.2 COMPLETE, task-6.3 CANCELLED, task-6.5 NOT_STARTED. Plan/history/checkpoints не изменены этим проходом.
- Baseline семи proposed artifacts до correction: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t63-fix016-baseline-v5ywo6te/{files.json,manifest.json,git-status.txt}`. Включает текущие task-6.4 изменения; сохранять их. Ограничение pre-t63 baseline/FVER-001 ACCEPTED_RISK остаётся.

### 20.2. A/B/C и допустимый reuse D

| Слой | Результат | Доказательство |
|---|---|---|
| A, REQ r3 | NO_CHANGE | REQ-DATA-006/016, REQ-REC-008/009, REQ-ERR-006 уже требуют сохранить неизвестную историю и отказ без угадывания linking |
| B, AC r3 | NO_CHANGE | AC-EDGE-009, AC-CONC-010, AC-REC-008, AC-ERR-014/015 задают сохранность источников, refusal при typed collision, независимые controls и restart gates |
| C, CON r8 | NO_CHANGE | CON-DATA-013 прямо задаёт имя/тип/default per-source marker, классификацию, immutable guards и partial indexes; CON-DATA-004/CON-TEST-003 — невыпущенная D3 и disposable historical fixture |
| D, VER r7 | REUSE | Ни normative bytes, ни полный change surface §17, ни test seams, rollout/safety не меняются; все семь paths уже разрешены inventory. Независимый verdict r6, сохранённый r7, покрывает тот же механизм |

Одобренный delivery contract уже записан в §3.10 этого журнала: modify невыпущенной D3, без новой repair migration, применение от historical schema в disposable *_test, запрет destructive Down пользовательской БД. Директива «вариант 1» подтверждает исправление именно этого пропуска. Новый A/B/C approval не нужен: новых нормативных решений/дельт нет. Это не объявление нового независимого verdict D.

Нормативный proposed diff A/B/C: пустой. REQ/AC/CON/VER revisions и hashes остаются 3/3/8/7. Runtime PASS этим анализом не заявляется; FIX-016 и связанные FVER не закрыты.

### 20.3. Конкретное предложение E — plan revision 7

Изменения плана до записи, для approval:

1. `plan.revision: 6 → 7`, `execution_policy.max_phases: 7 → 8`; based_on 3/3/8/7 прежний.
2. Добавить **phase-8 «Восстановить обязательный source guard D3»**, одну атомарную **task-8.1**, context_budget high. Dependencies: completed task-6.1, task-6.2, task-7.1 и APPROVED phase-7. Phase-8 не зависит от завершения phase-6: она устраняет её blocker, циклической зависимости нет.
3. Execution routing: phase-8 выполняется до возобновления task-6.4. После её checkpoint APPROVED и разрешения продолжать — phase-6/task-6.4. Существующие definitions tasks/phases/checkpoints не переписываются; добавляется correction mapping и routing precondition, а не правка completed evidence.
4. Ownership: task-8.1 становится следующим writer указанных store/migration artifacts после task-6.1/6.2 и частичной task-6.4; task-6.4 продолжает свои artifacts только после checkpoint phase-8. Текущая дельта KnownOrder/LookupKnownOrder/ref guard сохраняется.
5. Coverage дополняется цепочкой FVER-003/006/010 → FIX-001/004/008 + FIX-016 → REQ/AC/CON ниже → task-8.1 → VAL-8.1-* → CP-phase-8-source-guard. Это частичное устранение исходных findings, не их закрытие.
6. После approval: plan/status/journal синхронизируются; phase-8/task-8.1 NOT_STARTED, overall IN_PROGRESS, текущая phase-8; task-6.4 остаётся BLOCKED до реализации dependency. FIX-016 → PLANNED. Execution требует отдельной команды по 07 §6.5.

**Objective task-8.1:** D3 маркирует каждый неизвестный source без угадывания aliases; runtime не может создать, изменить или удалить это препятствие; scoped readers/writers используют source marker и unresolved refs, сохраняя exact replay без apply и изоляцию независимых позиций.

**Structured artifacts (все modify, paths существуют):**

| Path | Responsibility |
|---|---|
| `migrations/20261001000002_t63_broker_identity.sql` | Добавить boolean NOT NULL DEFAULT false; установить true только исходным source без доказанного E/typed aliases, включая SQL NULL/empty; partial B-tree indexes по marker; source marker/IDs/history immutable INSERT/UPDATE/DELETE guards. Сохранить существующую классификацию typed групп, source UUID/refs и unsafe Down refusal |
| `internal/store/account_identity_migration_test.go` | Historical writer→nullable-column→D1→D3 fixtures; exact marker classification, raw/NULL/empty/source conservation, indexes, immutable guards и transaction rollback. Применять исправленный SQL только к созданным helper disposable *_test |
| `internal/store/order_identity_store.go` | CheckLegacyIdentity/CheckLegacyPosition читают нормативный source marker независимо от identity marker, сохраняют проверки open/close refs без source parent; bounded account-scoped queries и error propagation до effects |
| `internal/store/order_identity_store_test.go` | Source-only marker/identity-ref controls, typed-candidate collision, lookup/evidence/create/fill/trade refusal, independent account/position success, deterministic concurrency и независимый SQL reader. Адаптация существующих legacy fixtures к source marker без ослабления oracles |
| `internal/store/finam_trade.go` | Новый trade проверяет completeness целевой позиции внутри существующей transaction до мутаций, в том числе без OrderID; exact stored replay остаётся до проверки отсутствующих parents, без новых aliases/apply. Lock order и outcome API прежние |
| `docs/robot/store.md` | Точный source-marker/ref guard и границы replay; заменить временную заметку об отсутствии marker только после evidence PASS |
| `docs/robot/account-identity-rollout.md` | Проверка marker/index/guard в существующем D3 conservation gate; явно описать disposable test schema и сохранение уже существующих БД, без нового rollout механизма |

Read dependencies: `order_store.go`, `position_store.go`, `account_scope.go`, `finam_order.go`, D1 migration, `internal/testdb`, executor и текущие position bindings/tests. Optional bypass и public interface/schema вне указанного marker не добавляются. Если обнаружится другой defect/необходимый production path — новый impact; необходимые test fixtures регулируются §3.4.

Skills: core/code-style, core/testing, domain/store. Context high: историческая классификация, immutable guards и writers используют общую transaction/safety границу.

Coverage task-8.1:
- REQ-DATA-006, REQ-DATA-016, REQ-REC-008, REQ-REC-009, REQ-ERR-006.
- AC-EDGE-009, AC-CONC-010, AC-REC-004, AC-REC-008, AC-ERR-014, AC-ERR-015.
- CON-DATA-004, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-002, CON-CONC-003, CON-ERR-003, CON-TEST-001/002/003.
- AC-REC-008/ERR-014 book/facade gates остаются responsibility task-6.4; task-8.1 доказывает только store/schema часть. Наличие AC ID не считается полным PASS.

### 20.4. Validation task-8.1 и checkpoint

Общая precondition: только `internal/testdb.URL(t)` и disposable `*_test`, существующий fixture helper; без production подключения/миграций/live. Для package regressions выделить новую task-owned тестовую БД и применить полную migration chain; в дочерние команды передать её TEST_DATABASE_URL только через environment, не печатать DSN. Не накатывать изменённую миграцию поверх общей уже-мигрированной БД, не применять Down и не пересоздавать её. Cleanup удаляет только созданную этой task БД по проверенному уникальному имени.

| ID / type | Command или процедура | Exact oracle / proves |
|---|---|---|
| VAL-8.1-001 / store-integration | `go test -v -count=1 ./internal/store -run '^TestT63D3SourceMarker$'` — новый тест в migration_test artifact | Historical writer до exec_id → nullable migration → D1/D3; source marker true для неизвестных raw/NULL/empty, false для доказанного E и O/E в обеих временных очередностях. UUID/source fields/refs/financial facts до/после равны; typed grouping unchanged. CON-DATA-013, AC-EDGE-009 |
| VAL-8.1-002 / store-integration | `go test -v -count=1 ./internal/store -run '^TestT63D3SourceMarkerGuards$'` — новый тест | Runtime INSERT true, toggle false↔true, изменение source IDs/account/parent/facts unknown source и DELETE unknown source отклоняются; SQL reader после rollback подтверждает сохранность. Обычные typed writes проходят; indexes имеют точный marker predicate. CON-DATA-013/TEST-003 |
| VAL-8.1-003 / store-integration | `go test -v -count=1 ./internal/store -run '^TestT63SourceMarkerRefusal$'` — новый тест | Source marker без identity flag и unresolved ref без source parent оба дают typed refusal. Матрица O/E/O-only trade, existing candidate/no candidate, empty IDs, независимый account/position; отказ до aliases/payload/fill/status/metrics. Два DB connections с barrier, оба порядка запуска; независимый writer завершается. AC-CONC-010/ERR-014, store часть AC-REC-008 |
| VAL-8.1-004 / store-integration | `go test -v -count=1 ./internal/store -run '^TestT63'` на свежей task-owned schema | Старые D1/D3 conservation/rollback, typed identity/materialization, exact orphan replay и writer-order tests PASS без SKIP; source marker не отключён для старых fixtures. AC-REC-004 и совместимость completed гарантий |
| VAL-8.1-005 / component+store | `go test -v -count=1 ./internal/trading_robot/position ./internal/trading_robot/executor` с task-owned test URL | Текущая partial task-6.4 и FIX-015 persisted fixture остаются green; pre-RPC refusal/no Place, post-RPC Critical и financial positive controls прежние. Не объявляет незавершённые gates task-6.4 реализованными |
| VAL-8.1-006 / static | Сверка двух docs, SQL diff, source/identity guard call graph и `git diff --check` по семи artifacts | Нет новой repair migration, изменений released SQL/production, ослабленного oracle или нового account-wide lock; user/task-6.4 baseline сохранён; все changed paths в union |

До COMPLETE все entries обязаны PASS; максимум две корректирующие попытки на FAIL в том же scope, исходный FAIL сохраняется. SKIP/NOT_RUN/no tests to run не PASS.

Checkpoint phase-8: семь-artifact union соответствует фактическому diff; VAL-8.1-001…006 PASS; source marker/read/write guards согласованы; historical sources и existing store/position/executor regressions сохранены; DB evidence получено на новой schema, не на старой общей БД. `checkpoint_phase-8.yaml` создаётся только после полного evidence и требует approval. Next phase: phase-6/task-6.4; FVER остаются OPEN до независимого 06.

### 20.5. Риски, альтернативы и текущий gate

- Старая тестовая schema не имеет нового поля: запуск новых readers на ней даст undefined column. Выбран полный fresh-schema прогон, не repair общей БД и не compatibility fallback, скрывающий отсутствие guard.
- Unknown DELETE/source rewrite может снять препятствие между check и write: DB immutable/history guard является обязательной частью той же атомарной task.
- Identity flag вместо per-source marker, новая repair migration и изменение semantics REQ/AC отвергнуты: противоречат уже одобренным CON/rollout.
- Изменение невыпущенной D3 допустимо по подтверждённой границе §3.10; реальный deploy/DDL основной БД не разрешены и не выполняются. После выпуска применяется прежняя forward-fix policy.
- Реализация phase-8 не закрывает оставшиеся canonical recovery/gate/orphan-flow gaps task-6.4. История её blocker не удаляется; resolution — только после checkpoint phase-8.

**Остановка E:** полный delta plan r7 показан в §20.3–20.4; ждёт approval. На этом проходе изменён только журнал. Plan r6/status/checkpoints/normative files и implementation artifacts неизменны. Основание: 07 §6.5 «До записи plan/status … Запроси approval correction plan. … Остановись». Новое разрешение относится к конкретному plan delta, не повторяет уже полученное разрешение на outcome FIX-016.


## 21. Approval correction plan r7 и запись E

Пользователь «подтверждаю» после полного предложения §20.3–20.4 и вопроса об approval plan r7
одобрил ровно эту дельту. Plan r7 записана: phase-8/task-8.1, семь artifacts, VAL-8.1-001…006,
CP-phase-8-source-guard и добавочная coverage/routing/ownership mapping. FIX-016 → PLANNED.

Status синхронизирован: overall IN_PROGRESS, phase-8/task-8.1 NOT_STARTED; phase-6/task-6.4 BLOCKED
до нового checkpoint. REQ/AC/CON/VER = 3/3/8/7, прежние definitions phases/tasks и approved checkpoints
сохранены. Историческая запись PENDING в §20 описывает состояние до этого approval и не удалена.

Изменены только plan.yaml, status.md и fixes-and-updates.md. Production/test/migration artifacts не менялись,
DB/runtime validations NOT_RUN. Это approval E, не новая независимая verification и не execution.
По 07 §6.5 «Не начинай execution без отдельной команды пользователя» ожидается команда продолжения.

## 22. Execution FIX-016

Пользователь «продолжай» после записи approved plan r7 разрешил исполнение. FIX-016 → IN_PROGRESS; phase-8/task-8.1 IN_PROGRESS. Прежние approval/execution gates сохранены как история.


## 23. FIX-016 реализован — checkpoint phase-8

Task-8.1 COMPLETE, VAL-8.1-001…006 и CP-phase-8-source-guard PASS. FIX-016 → IMPLEMENTED,
не VERIFIED. Семь artifacts: невыпущенная D3/source marker/index/history guards, identity read/write
completeness, new trade guard, historical/refusal/concurrency tests и две docs. Старые completed
phase/task definitions и нормативные hashes не менялись; runtime scope не расширен.

Checkpoint phase-8 AWAITING_APPROVAL. В нём и status сохранены первые FAIL двух validations
(NUMERIC scan в test control; TEXT/UUID query parameters) и подтверждённые исправления.
Store/position/executor suites прошли на свежей task-owned *_test; существующая общая test DB
и production schema не мигрировались. Exact orphan replay/FIX-015 positive controls сохранены.

После approval checkpoint phase-8 и команды продолжения возобновляется task-6.4. Полные book/gate/
canonical recovery oracles и checkpoint phase-6 по 97 AC остаются обязательными. FVER-003/006/010
не закрываются этим implementation checkpoint; нужна независимая приёмка 06.


## 24. FVER-014 — самостоятельная синхронизация validation inventory

Источник: final-verification r3; пользователь «продолжай». Нового FIX/phase нет по task_flow §3.4.
Snapshot: plan r9 → r10, status awaiting final verification, checkpoints 1–8 APPROVED
(последнее approval phase-6, r9); нормативная lineage 3/3/8/7. Предыдущие записи журнала о
phase-8 AWAITING_APPROVAL исторические: актуальное approval уже записано в status/checkpoint.

A/B/C: NO_CHANGE. Затронуты только plan.yaml, status.md и этот журнал. Источник oracles —
десять прежних cases VAL-3.1-001/008; REQ/AC/CON, production behavior, schema/rollout/test seams
не меняются. Reuse verification r7 обоснован неизменностью нормативных bytes и oracles.

Причина: удалены слабые aliases, но current coverage осталось на прежних exact test names.
В plan.validation_updates_r10 введены VAL-R10-001/002 с существующими cases и точными commands.
Исторические definitions не переписываются; resolver объединяет task и supplementary validation
и не исполняет superseded historical commands как текущие. Все 97 AC остаются в active registry.

Новый mapping **не доказывает** полную эквивалентность: для каждого AC сохранён прежний expected
и явно перечислены ограничения уже существующего evidence. Не добавлены wrappers, SKIP либо
слабые substitute assertions. Отказ от такого ложного PASS сохраняет FVER-003 и все полные
closure oracles следующему этапу 06. FVER-014 остаётся OPEN до независимого решения reviewer.

Дополняющая документационная единица IN_PROGRESS; exact command/static checks пока NOT_RUN.

### Результат синхронизации r10

Documentation-only единица COMPLETE. VAL-R10-001 выполнила 12/12 заявленных test functions,
VAL-R10-002 — 5/5; обе команды exit 0 без SKIP/no tests to run. Static resolver всех 97 AC PASS;
phases/tasks, исходные expected/preconditions и нормативные hashes остались неизменны.
Точные logs/hashes — plan.validation_updates_r10.evidence.

Причина отсутствующих ссылок устранена; полное условие FVER-014 (эквивалентность всех outcomes)
**не объявлено закрытым**. Раздельные unit/component tests не заменяют legacy→stream→restart,
durable crash boundary и всю матрицу refusal. Для каждого из десяти AC указан coverage_limit и
NOT_VERIFIED. Это pending acceptance work/FVER-003, а не новая принятая оговорка и не ослабление AC.
Следующий независимый reviewer использует task validation + supplementary registry с заменой двух
historical command IDs, проверяет полные outcomes и решает FVER; текущий автор поправки не принимает её сам.


## 25. Повторный impact-пакет после final verification r4

Пакет: **T63-CORR-R22**. Источник: final-verification r4 и текущая директива пользователя «продолжи в текущей секции, проведи анализ FAIL, PARTIAL AC, анализ решения найденных проблем, исправь документацию». Авторизация этого прохода — анализ и правка документации в текущей сессии. Production/test execution и повторная приёмка не выполняются.

### 25.1. Текущий snapshot и различие статусов

| Вход | Текущее значение |
|---|---|
| REQ / AC / CON / VER | r3 / r3 / r8 / r7; READY lineage 3/3/8/7 |
| Plan / status | r10 / IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION |
| Final verification | r4, ТРЕБУЕТ ДОРАБОТКИ; 21 PASS, 3 FAIL, 73 PARTIAL |
| Phases/tasks | 8 phases COMPLETE; 18 active tasks COMPLETE; task-6.3 CANCELLED tombstone → task-7.1 |
| Checkpoints | Все 1–8 APPROVED; revisions 1–5:r1, 6:r9, 7:r4, 8:r7; последнее approval — phase-6 |
| HEAD / documented baseline | 8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb / f7372ac837105dd6ec095d23d6e2670d5012870a |
| Новый локальный snapshot | /tmp/t63-correction-r22-before.json: hashes 141 явно выбранного файла; git metadata — /tmp/t63-correction-r22-git-status.txt |
| Ограничение baseline | FVER-001 ACCEPTED_RISK сохраняется; новый snapshot не восстанавливает pre-t63 historical hunks |

Зелёный command result означает только исполнение выбранных assertions. **PARTIAL — недостаток полного evidence, не автоматически дефект production.** Один AC может доказываться несколькими тестами/inspection: не требуется искусственный мегатест. Перед добавлением тестов исполнитель сопоставляет уже имеющиеся assertions с каждым обязательным outcome и переиспользует достаточные. Уровень component не заменяет DB atomicity, и isolated store success не заменяет caller stop/gate.

Три FAIL r4 получены статической инспекцией, а не упавшим runtime reproducer. Поэтому первым шагом соответствующей будущей correction должны стать точные регрессии; если контрпример не достигается из разрешённых preconditions, сохранить evidence и вернуть расхождение reviewer-у, не менять expected ради PASS. AC-DATA-007 имеет store-integration уровень: отдельно показать, что direct store принимает разные собственные runs; дефект resolver — нарушение сквозного REQ-DATA-004/CON-ARCH-002, а не автоматически отрицательный результат direct store. Текущий final-verification от этого анализа не переписывается.

### 25.2. Что исправлено в документации этим проходом

- Заголовок журнала больше не говорит, что после r10 осталось лишь дождаться первой проверки: независимая r4 уже завершена отрицательно.
- Исторические sections 1–24 сохраняются; их состояния PLANNED/AWAITING_APPROVAL/COMPLETE относятся к записанному проходу, не к текущему остаточному scope. Текущий реестр — §26.
- Для всех 76 не-PASS AC записаны конкретное решение, ожидаемый oracle и change surface; 21 PASS остаются regression controls.
- Отделены три production-коррекции, test-only доказательства и validation registry. Закрытые FVER не предлагается исправлять повторно.
- Точечно исправлены `docs/robot/store.md`, `docs/robot/position-book.md`, `docs/robot/account-identity-rollout.md`: scoped trade key, canonical attribution, различие source-exact/typed replay и run provenance, границы completeness и статус приёмки r4. Это editorial clarification действующего контракта по §3.4, без изменения REQ/AC/CON и plan revision.
- Не добавлены вымышленные approvals, normative revisions, выполненные tests или closure FVER.

### 25.3. Исключение §3.4 и границы поручения

Неучтённые tests/helpers/mocks, точные validation commands и сопровождающая документация при сохранении oracles подпадают под task_flow §3.4: для них не нужны отдельные FIX/phase/approval. Они собраны в уже существующем FIX-001, а FVER-014 — в его evidence mapping, без нового FIX. В этом проходе пользователь поручил анализ/документацию; поэтому tests не дописываются попутно.

FVER-005/006/015 затрагивают runtime decisions и не маскируются словом «минорная документация». Прежние approved outcomes FIX-003/004 сохраняются, новый FIX-017 описан ниже. Конкретный будущий production delta подлежит correction plan; завершённые задачи/approved checkpoints не открываются и не переписываются.

## 26. Актуальный реестр остаточных corrections

| FIX / source | Текущий результат анализа | Статус / граница |
|---|---|---|
| FIX-001 ← FVER-003 и semantic остаток FVER-014 | Полные oracles 76 AC, связь с 21 regression PASS, наблюдаемые effects вместо test aliases | Прежний outcome APPROVED; residual evidence не COMPLETE; test-only §3.4 без нового FIX |
| FIX-002 ← FVER-004 | Production priority/fallback исправлен; осталось доказать полную live/recovery matrix | Прежний outcome APPROVED; FVER OPEN по evidence, production rewrite не предложен |
| FIX-003 ← FVER-005 | Typed legacy canonical replay и полная durable recovery | Прежний outcome APPROVED; residual production correction не PLANNED в новом task |
| FIX-004 ← FVER-006 | Все gate-opening paths и guard до derived recalc | Прежний outcome APPROVED; residual production correction не PLANNED |
| FIX-006 ← FVER-008 | Migration-created orphan fixture и no-effect replay closure | Прежний outcome APPROVED; сначала test-only evidence, parent-first defect уже исправлен |
| FIX-017 ← FVER-015 | Run факта не приравнивать к run открытия позиции; сохранить persisted ownership | PROPOSED / IMPLEMENTATION_ONLY / MAJOR; новый стабильный ID |
| FIX-005/007/008/009/010/011 | FVER-007/009/010/011/012/013 закрыты r4 | Сохранить реализованный delta/regressions; весь журнал не VERIFIED, итог r4 отрицательный |
| FIX-012…016 | Предыдущие correction stages, transitions/marker fixes | История/approvals без изменений; новый остаточный scope ими не объявляется принятым |
| FVER-001 / FVER-002 | ACCEPTED_RISK historical baseline / RESOLVED environment | Без нового code correction |

### FIX-017 — Сохранить независимый собственный run закрывающего факта

- Source: FVER-015, final-verification r4; директива на анализ и документацию текущего треда.
- Status: PROPOSED; Type: IMPLEMENTATION_ONLY; Severity: MAJOR; Confidence: HIGH для code path, runtime reproduction NOT_RUN.
- Root cause: `resolveAttribution` объединяет known.RunID и p.RunID как равнозначные источники одного поля. Это разные факты жизненного цикла. Затем `ApplyOrderState.RecordEvidence` и обычный `applyTradeOutcome` записывают p.RunID независимо от результата attribution; `orderRefForPosition` также требует проверки fallback без known metadata.
- Counterexample: P.run_id=R1; close order K.run_id=R2; оба run принадлежат одному persisted robot/account, R1≠R2. Live/recovery отклоняет K до применения либо после локального удаления сравнения снова передаёт R1 в store и конфликтует/неверно атрибутирует.
- Required outcome: запись/повтор close facts сохраняют подтверждённый R2, позиция сохраняет R1; другой robot/account run по-прежнему запрещён. Unknown run не угадывается из текущего сегмента.
- REQ: REQ-DATA-004, REQ-INV-004; AC: AC-DATA-007, AC-REC-003, AC-DATA-009, AC-SEC-006; CON: CON-ARCH-002, CON-DATA-003/007/010, CON-SEC-002; прежняя область task-3.1/task-6.4.
- Included: attribution и propagation metadata в order/trade/recovery; direct store + DB-backed component regressions. Excluded: изменение position.run_id, lease policy, создание run из broker event, новый public API/schema/config, repair существующей history.
- Impact A/B/C: NO_CHANGE; существующие нормы явно разрешают разные собственные runs, новое продуктовое решение не нужно. Proposed normative diff: пустой.
- Artifacts: группа G3 §29; все paths существуют и уже входят в r10 union.
- Verification: proposed REUSE r7 при реализации только существующего контракта и принятого seam; это не новая независимая verification.
- Plan: будущий follow-up production task с тем же атомарным test surface; ID пока не присвоен, plan r10 не изменён.
- Risk/rollback: нельзя ослаблять persisted owner validation или писать run текущего процесса вместо исторического; DB migration/repair не предлагается. Correction rollback не включает history rewrite.
- Closure: два ненулевых собственных runs через прямую запись, live order/trade и fresh recovery; R1 позиции/R2 факта сохранены, чужой run refusal, replay не создаёт второго apply.
- History: 2026-10-03 — PROPOSED в journal r22; implementation/test execution NOT_RUN.

## 27. Анализ решений и единый impact A/B/C

### 27.1. Требования и критерии

| Item | A: REQ impact | B: AC impact | C: CON/ADR impact |
|---|---|---|---|
| FIX-003 | NO_CHANGE: REQ-DATA-016, REQ-REC-007/009 | NO_CHANGE: REC007/002, DATA015, COMP004 | NO_CHANGE: ARCH002, DATA007/008/010/013, ADR004 |
| FIX-004 | NO_CHANGE: REQ-REC-008/009, REQ-ERR-006 | NO_CHANGE: REC008, ERR014/015 | NO_CHANGE: ERR003, DATA013, OWN001; каждый gate и recalc уже обязан проверять полноту |
| FIX-017 | NO_CHANGE: REQ-DATA-004, INV004 | NO_CHANGE: DATA007; связанные REC003/DATA009/SEC006 | NO_CHANGE: ARCH002/DATA003/007/010, ADR004; different own run уже разрешён |
| FIX-002/006 | NO_CHANGE: REQ-FUNC-012/ERR002/003, REC004/005 | NO_CHANGE: полные отказные и orphan outcomes | NO_CHANGE: DATA003/007/013, TEST001/002; старые дефекты исправлены, недостаёт evidence |
| FIX-001 / FVER-014 | NO_CHANGE: все active REQ исходной coverage | NO_CHANGE: все 97 исходных AC, в том числе ДАНО и отрицательные assertions | NO_CHANGE: TEST001/002/003, LIFE001, CONC001/002/003 и остальные связи §28 |

**Proposed normative text/diff для A/B/C: нет.** REQ r3, AC r3, CON r8 и их bytes/hashes сохраняются. Пакет уточняет исполнение уже заданных обязанностей; не снижает oracles и не добавляет новые полномочия. Полная карта REQ/CON/task каждого AC остаётся в final-verification r4 и plan r10; §28 даёт correction delta, а не замену этой карты.

### 27.2. FIX-003: разные правила canonical replay и exact orphan replay

**Текущий путь:** `OrderStore.CreateOrderRef` → typed-key locks → `exactLegacyOrderReplay` → read source/identity → буквальное сравнение source O/E с входными O/E → ErrContentConflict. После доказанного E/E→O/E source обязан остаться E/E, поэтому буквальное сравнение не выражает тождественность канонической заявки.

**Рекомендуемое решение:** разделить право на точный replay history без родителей и обычный совместимый repeat typed identity с валидным parent graph. Для второго подтвердить account+canonical UUID через предъявленные типизированные aliases, проверить владельцев и существенные поля по действующему контракту. Возвратить существующий materialized fact, без нового payload, перезаписи source и guessed linking. Несовпадающие owners/content остаются conflict. Для orphan сохранить более узкий source-exact no-op без enrichment и без требования существующего parent; соседняя валидная source row не делает orphan eligible.

Parent/read inspection до mutation не должно добавлять locks в обратном порядке. Mutating ветви используют существующий keys→robot→run→position→identity→payload/trade protocol; внешняя WithTx принадлежит caller. Read canonical identity не означает разрешения automatic repair unknown source: legacy-unresolved guard действует прежде выбора candidate. Schema и migration SQL не меняются.

**Недостаточные варианты:** заменить source_order_id на O (уничтожает исходный факт); считать любую legacy row replay (скрывает content conflict); удалить сравнение parents (разрешает новую сироту); обновлять source alias «для удобства»; повторять Place. **Минимальный достаточный объём** — comparator/routing в order_store + настоящая migrated fixture; **полное closure** дополнительно требует component E/E→stream→restart→trade и crash-before-payload. Эти проверки относятся к тому же дефекту, не новому scope.

При корректном typed replay допускается только уже предусмотренное evidence поведение; immutable source history остаётся дословной. Ожидаемые status/quantity/filled assertions берутся из исходных contracts, а не ослабляются до проверки одного UUID.

### 27.3. FIX-004: разрешение открыть gate — отдельная проверенная операция

**Текущие callers:** ReconcileFromOrders→markAllReconciled; ReconcileSymbol→markReconciledIfComplete; segment.applyOrderState→безусловный deferred markReconciled; Restore/LoadHeld управляют active inventory и re-arm. Recalc вызывается после нового trade закрытой позиции и после close transition.

**Рекомендуемое решение:** terminal/draft no-op старой C сам по себе не подтверждает readiness активной A. Все переходы false→true проходят общую проверку completeness текущих активных position IDs своего robot/symbol; использовать существующий `markReconciledIfComplete`, согласовав его со всеми callers и all-reconciled. Сначала получить snapshot active identities под segMu, выполнить DB checks вне book/segment mutex, затем перед локальным эффектом сверить тот же active inventory. При изменившемся наборе gate остаётся закрытым до следующего штатного reconcile; успех одного snapshot не перезаписывает неизвестный результат другого active position. Не вводить новый retry daemon или глобальный lock. Проверки всех относящихся к symbol active positions не подменять случайной одной записью map.

Перед первым derived effect в `recalcPosition` вызвать CheckLegacyPosition: до чтения неполного inventory как полного, UpdatePositionMetrics, quality/unclassified gauges и health re-arm. Legacy refusal возвращается с причиной, сохраняет старые aggregates/status/refs и не вызывает infrastructure fatal; инфраструктурный error сохраняет cause и не становится success. Проверить `applyCloseFilled`, `applyTradeOutcome` и recovery callers, чтобы отказ не потерялся в logging. Уже committed trade не следует удалять или повторно применять ради результата recalc.

Сверка active inventory нужна по существующему CON-CONC-003, но не даёт права обходить действующий stream-loss reset. Regression включает reset во время проверки; если текущего состояния недостаточно, прежде изменения механизма требуется отдельная C delta, а не скрытая новая readiness policy.

**Недостаточные варианты:** исправить только markAllReconciled (уже сделано, другой путь остаётся); положиться только на executor pre-RPC guard (gate/aggregate contract остаётся нарушен); запретить весь robot/account из-за closed history (ломает independent B); вызывать SQL под segMu; перезаписывать неполные sums нулями. Минимальное исправление gate и recalc должно поставляться атомарно с негативной fixture A/B/C и положительным восстановлением чистой позиции.

### 27.4. FIX-017: происхождение run и сквозное сохранение

**Выбранное направление:** поля known.RunID и position.RunID не сливать как равные identity attributes. Подтверждённый run известной заявки имеет приоритет именно как run факта, а run позиции сохраняется как её исходное происхождение. Store в своей transaction проверяет принадлежность run robot/account; book не доверяет подставленному UUID из comment или текущему segment.runID.

Удаление двух equality checks в resolveAttribution недостаточно: заменить безусловное `RunID: p.RunID` в order evidence/trade persistence на результат attribution с известным происхождением. В `orderRefForPosition` проверить и known, и отсутствующую metadata ветку: late close без доказанного run не получает opening run по умолчанию. Nullable run остаётся неизвестным; допустимое заполнение недостающей metadata — только через существующий validated evidence contract. Для opening существующая сохранённая связь позиции может использоваться лишь там, где контракт доказывает принадлежность именно этой открывающей заявки; она не доказывает run будущего закрытия.

**Недостаточные варианты:** убрать owner checks целиком; приравнять position.run_id к текущему run; всегда писать segment.runID; убрать только условие в resolver, оставив p.RunID в downstream; чинить исторические строки backfill. Полное решение затрагивает три production файла G3 и persisted/live/recovery tests, без схемы, нового run manager или lease policy.

### 27.5. FIX-001/002/006: доказательства как часть исправления

1. **Migration/orphan:** каждый принимаемый legacy case начинается на реально допустимой старой схеме и проходит реальную цепочку goose. `session_replication_role=replica` остаётся только явно белоящичным robustness test, не единственным доказательством migration/orphan eligibility. Source snapshots, raw NULL/empty и canonical fields сравниваются отдельно.
2. **Concurrency:** независимые SQL connections, удержание конкретного advisory/parent/row lock, наблюдаемая готовность участников, controlled release и fresh reader. Старт двух goroutines и два последовательных вызова не доказывают нужный interleaving; `-race` — дополнительная проверка. PostgreSQL statement snapshot для list+len не требует искусственного разрыва между несуществующими list/count запросами.
3. **External transaction:** сначала inventory поддержанных WithTx writers. Begin→operation→independent invisibility→rollback→independent unchanged, затем commit control. Не распространять этот контракт на admission/CreatePosition, если метод его не принимает.
4. **Retry:** production default budget/backoff/cancellation остаётся прежним. Для cancel во время wait нужен управляемый waiter в том же retry body, без global mutable hook. Допустим private per-book dependency/внутренний helper в уже разрешённых book.go/trade_apply.go; default использует обычный context-aware timer, tests сообщают wait-entered и управляют release. Это реализация ранее предусмотренного fake-clock/controlled-wait seam CON-TEST-002, не новый timer policy. Проверить attempts=1, transient→success, exhaustion и cancel; state effects берутся у настоящего ApplyTrade/DI callback. Новый публичный setter/interface/config ради теста не предлагается.
5. **Process e2e:** использовать существующий общий builder и fake external feeds, не подменять book/executor/runner. Конфиги → регистрация → signals → requests → response/events → persistence → cleanup/join → новый builder/recovery. DB snapshots всех семи families и real registry exposition. Прямые store/recorder tests сохранить как нижний слой, а не назвать e2e.
6. **Evidence composition:** reuse уже прошедших миграционных/group/owner/loader cases; добавить только отсутствующие outcomes. Таблица §28 — контроль полноты, не указание копировать один тест под 76 названиями.

### 27.6. Риски, альтернативы и объём

| Решение | Риск без исправления | Простой достаточный вариант | Более широкий вариант / почему не выбран |
|---|---|---|---|
| Canonical legacy repeat | Отказ легитимного повторного известного факта | Разделить typed repeat и source-exact orphan guard, сохранить history | Перестройка всей D3/repair DB не нужна и не разрешена |
| Gate/recalc | Ложная readiness, запись aggregates до полноты | Единая completeness проверка существующих paths и регрессия A/B/C | Новый readiness owner/глобальный stop меняет контракт |
| Different own run | Валидный close/recovery отклонён или run подменён | Сохранить подтверждённый run факта и owner guards | Новая lease/fencing policy вне scope |
| Retry evidence | Непроверенная остановка/cancel при реальном отказе | Controlled wait и настоящий callback→worker completion | Новая retry библиотека/public API не нужны |
| 76 non-PASS | Ложное принятие по green exit | Пер-case evidence ledger и реальный branch/effect | Переименование/ослабление assertions запрещено |

Объём оценивается через конкретные компоненты и fixtures §29, без придуманных сроков/процентов. Основная неопределённость — какие существующие tests уже доказывают отдельные outcomes; её снимает assertion inventory перед добавлением дублей. Глобальные account locks, новые migrations и external clients не требуются. Rollout остаётся D1/forward-fix; текущая документация не разрешает deploy или изменения основной БД.

## 28. Разбор всех FAIL/PARTIAL AC и проверяемое решение

Одна строка соответствует одному текущему non-PASS AC; всего **76 = 3 FAIL + 73 PARTIAL**. G1…G10 — аналитические группы §29, не новые plan tasks. REQ/CON/первоначальные task/validation links сохраняются в [final-verification r4](final-verification.md) и `plan.yaml`. В тестовых строках слово «проверить» означает будущую validation, не результат текущего прохода. Полные исходные oracles AC r3 остаются обязательными, включая общие positive controls/snapshot правила.

| AC / r4 result | Группа / FIX | Конкретная коррекция и достаточный oracle |
|---|---|---|
| AC-HAPPY-002 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | После Load удержать barrier перед apply, заменить доступное source-содержимое; применить исходные два A + identical duplicate + B в перестановках. Assert ровно 2 исходных A registrations, diagnostics, 0 B/validation strategy/RPC; использовать готовый snapshot, не перечитывать файлы. |
| AC-HAPPY-003 / PARTIAL | G4 / FIX-002 + FIX-001 | Таблица open/close до fake RPC: process→request→draft/position→risk input→placer account=A; 1 Place, исходные UUID comment. Перехватывать DTO на каждой границе, не только сохранённый order. |
| AC-HAPPY-004 / PARTIAL | G4 / FIX-002 + FIX-001 | В одной component последовательности начать без сегмента и local order, применить early order к persisted P, затем создать настоящий facade этой книги. Проверить identity сегмента до/после, ровно один apply и эффект статуса/fill; precreated case оставить отдельной регрессией. |
| AC-STATE-001 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | На реальном Store по очереди stopped/error/pending_stop выполнить service seed/production bootstrap; свежий reader видит прежний UUID/status, spies run/acquire/runner=0. Running positive control отдельно. |
| AC-STATE-002 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Persist terminated с историей, разрешить lease policy, выполнить bootstrap и штатный supervisor start. Проверить тот же UUID/history, target running и реальный запуск разрешённого runner; не присваивать нужный результат внутри callback. |
| AC-STATE-005 / PARTIAL | G5 / FIX-001 | Создать history run/position/order/trade исходного A, снять snapshot; зарегистрировать (B,name) и (A,new_name), перечитать независимо. Новые UUID, исходные links/accounts/status неизменны, B не останавливает A. |
| AC-STATE-006 / PARTIAL | G5 / FIX-001 | Проверить три независимых варианта status-only, lifecycle restart, повтор seed; сравнить полный UUID set и count до/после, не ограничиваться одним stopped update. |
| AC-DATA-001 / PARTIAL | G5 / FIX-001 | Собрать допустимую старой схемой fixture четырёх таблиц со всеми статусами и колонками; process account absent/другой. После D1/D3 сравнить source snapshot с учётом rename, UUID/name/config/refs/count, account=1993176; реальный goose, не поиск SQL строки. |
| AC-DATA-002 / PARTIAL | G1 / FIX-003/006 + FIX-001 | Создать на реально старой схеме все допустимые empty/dangling order/trade parent варианты; запрещённый старой схемой orphan не фабриковать. Выполнить migration и полное сравнение исходных полей/ссылок, 0 созданных parents. Добавить scoped source read. |
| AC-DATA-004 / PARTIAL | G5 / FIX-001 | После полной migration создать B с name/IDs как у A, сохранить полный snapshot; повторить goose up на той же disposable test DB. Сравнить data и migration state: B не backfill-ится, дублей нет. |
| AC-DATA-005 / PARTIAL | G5 / FIX-001 | По каждой robot/position/order/trade с валидными parents: omitted, SQL NULL, empty account; assert integrity refusal и отсутствие row/audit. Явный account control проходит; schema defaults отсутствуют. |
| AC-DATA-006 / PARTIAL | G5 / FIX-001 | Прямой SQL INSERT позиции: чужой account robot; run чужого robot того же A; run robot B. Согласованная запись проходит; свежие readers подтверждают 0 position/audit после отказов, не Go-only guard. |
| AC-DATA-007 / FAIL | G3 / FIX-017 + FIX-001 | Два ненулевых runs R1/R2 одного robot, P.run_id=R1: direct store принимает close order/trade R2, затем live/fresh recovery принимает те же facts. P остаётся R1, fact остаётся R2; чужой run отрицательный контроль. Отделить store-level PASS от component дефекта FVER-015. |
| AC-DATA-008 / PARTIAL | G5 / FIX-001 | Инвентаризировать поддержанные scoped readers и writers; A/B с одинаковыми broker O/E/trade_id. Каждый create+fresh read сохраняет собственные account/parents и независимый факт; assertions всех возвращаемых DTO, не только identity UUID. |
| AC-DATA-009 / PARTIAL | G5 / FIX-001 | Расширить direct writer table create/change/link order/trade: изменять ровно robot/position/run/account/canonical ref за раз; same-account wrong robot обязателен. Snapshot обеих сторон/aliases/audit неизменен при refusal, valid control каждой операции; не дублировать уже полные FIX014 cases. |
| AC-DATA-010 / PARTIAL | G5 / FIX-001 | Отдельная fixture для единственного history type run/position/order/trade/event/audit; representative статусы, включая stopped/error, без требования полного декартова произведения; scoped Delete отказывает, содержимое истории неизменно. FK direct delete проверяется отдельно; history вне FK не маскировать наличием run. |
| AC-DATA-011 / PARTIAL | G5 / FIX-001 | После Delete пустого A проверить GetByID not-found, snapshot UUID set и count минус 1; B и несвязанная history неизменны. Реальная БД, fresh reader. |
| AC-DATA-012 / PARTIAL | G5 / FIX-001 | По каждому writer, реально принимающему WithTx, проверить невидимость независимому connection до commit, rollback без частичных refs/audit и commit positive control. Сначала выписать поддержанный inventory; методы с собственным tx и admission t-59/t-36 не выдавать за внешний контракт. |
| AC-DATA-013 / PARTIAL | G4 / FIX-002 + FIX-001 | Production ApplyTrade с canonical persisted identity: replay другого доказанного alias, 1.0/1.00, иной receive/created time. Assert одна row, один первоначальный apply, aggregates/gates/maps без второго эффекта; после fresh book тоже no-op. |
| AC-DATA-014 / PARTIAL | G4 / FIX-002 + FIX-001 | Таблица robot/position/canonical order/symbol/side/size/price × live/recovery; один changed field в случае. Assert typed conflict, saved content/aggregates/gates неизменны, 0 overwrite/apply/retry; valid replay и DB unavailable различимы. |
| AC-DATA-015 / PARTIAL | G1 / FIX-003/006 + FIX-001 | Собрать contract evidence Д1/Д2 с теми же IDs, независимые account/kind namespaces, O=E proved pair, second E conflict. E-only executor/result + persisted position refs имеют O=NULL, поздняя O/E связывает один fact. Source — DEC-008, не эмпирическое обещание брокера. |
| AC-DATA-016 / PARTIAL | G5 / FIX-001 | Inventory доступных robot/position identity writers: полная модель, config JSON, transitions и прямой storage contract. Попытки сменить сохранённый account не влияют на исходный account/refs/history; новый pair — отдельный UUID. Не тестировать несуществующее право DB admin как сервис API. |
| AC-EDGE-001 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Пустой корректно перечисленный источник при сохранённых A robots: production load/apply пишет empty_selected account A, не регистрирует/удаляет/помечает config_missing. DB count сохраняется; не навязывать новый t-61 запрет всем runners. |
| AC-EDGE-002 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Foreign-only B при существующих A/B rows: production bootstrap A даёт 0 B registrations/acquires/runners, diagnostics foreign и empty A, snapshots status/run/lease B неизменны. |
| AC-EDGE-005 / PARTIAL | G4 / FIX-002 + FIX-001 | Вызвать настоящий ApplyOrderState/attribution с пустыми O/E/comment при уже существующих rows/segments. Snapshot aliases/fill/gates до/после равен, новая identity не выбрана; positive known event работает. Fake GetOrderByID отдельно не evidence. |
| AC-EDGE-007 / PARTIAL | G5 / FIX-001 | Две разные identity: O1=X, E2=X. Typed lookup (O=X) и (E=X) возвращают разные правильные owners; строки/aliases неизменны. Контроль отдельной доказанной пары O=E не объединять с этой fixture. |
| AC-CONC-001 / PARTIAL | G6 / FIX-001 | Два независимых connections и start barrier одной pair; после обоих commits третьим reader проверить pair count=1, persisted UUID совпадает с обоими ответами. Управление фактическим conflict boundary через удержание известного SQL lock, если start недостаточен. |
| AC-CONC-002 / PARTIAL | G6 / FIX-001 | A/B одинаковое name: независимые transactions с управляемым пересечением; свежий reader видит две строки с исходными account/name и разными UUID, ответы соответствуют commit. |
| AC-CONC-003 / PARTIAL | G6 / FIX-001 | Сначала зафиксировать stale-read точку регистрации, затем другой connection commit stopped/error/pending_stop, затем продолжить регистрацию. Все три статуса и UUID сохраняются. Если единственный SQL upsert исключает read/write разрыв, контролировать блокировку этой statement и документировать эквивалентную точку сериализации, не сочинять отсутствующий read hook. |
| AC-CONC-004 / PARTIAL | G6 / FIX-001 | Чтение SnapshotByAccount пересечь с first INSERT, DELETE пустого и rollback INSERT. Барьеры DB statements/transactions; результат — допустимый committed список и count=len этого же списка; после завершения writer независимый reader проверяет итог. |
| AC-CONC-005 / PARTIAL | G6 / FIX-001 | Сохранить успешный keys/parents lock-order test и добавить все пары live linking/recovery/CreateOrder с independent stores, blocked actual lock и свежими typed O/E reads. Каждый успешный ответ соответствует durable identity, payload один. |
| AC-CONC-006 / PARTIAL | G6 / FIX-001 | Заменить делегирование compatible test настоящими competing alias cases: разные identities претендуют на один alias; O с E1/E2. Для каждого победителя управлять DB lock, проверить один committed winner, typed conflict loser, нет fabricated success; B независим. |
| AC-CONC-007 / PARTIAL | G6 / FIX-001 | Удержать trade-key lock, поставить обе independent writes в наблюдаемое ожидание, отпустить. Один Inserted, один CompatibleReplay, decimal/alias controls, fresh count=1; component подтверждает один apply. |
| AC-CONC-008 / PARTIAL | G6 / FIX-001 | Две разные content версии одного trade key; actual INSERT/key-lock barrier и оба порядка победителя. Один неизменённый winner, loser content conflict, никакого смешивания полей; B с тем же ID не затронут. |
| AC-CONC-009 / PARTIAL | G6 / FIX-001 | Пустой robot: Delete vs допустимый history insert, оба commit orders, FK и non-FK history отдельно. Parent-lock barriers; либо robot+history и Delete refusal, либо deleted robot и insert refusal; принятой history потери нет. |
| AC-CONC-010 / PARTIAL | G6 / FIX-001 | Migration-created immutable unknown source; evidence и CreateOrder на двух connections, actual writer boundary barrier, оба порядка и independent account/position progress. Полный source/aliases/refs/facts snapshot сохраняется; guards не выдают 0 candidates как разрешение write. |
| AC-REC-007 / FAIL | G1 / FIX-003/006 + FIX-001 | Реальный pre-migration E/E source с валидными parents → D3 → stream(O,E), с/без comment → fresh DB-backed book/store → O-only trade без comment + CreateOrder(O,E). Одна identity/payload, source UUID/refs неизменны, canonical entry/exit и один apply; no new fallback. |
| AC-REC-002 / PARTIAL | G1 / FIX-003/006 + FIX-001 | Stream(O,E) durably пишет identity/observed fill до placement payload; остановить fixture на подтверждённой границе. Новые components без maps получают поздний placement(E), два typed lookups сходятся, payload появляется один раз, до него нет вымышленных status/quantity. |
| AC-REC-003 / PARTIAL | G4 / FIX-002 + FIX-001 | Две реальные book instances A/B и одинаковые IDs; light load, heavy restore, GetOrders/GetTrades и transport generation change отдельно. Requests/apply/gates только A, B не попадает в сегмент и не открывает A; не ограничиваться foreign request guard reader-а. |
| AC-REC-004 / PARTIAL | G1 / FIX-003/006 + FIX-001 | Настоящая допустимая legacy orphan → migration → source/scoped read и exact repeat через store и book. Fresh snapshot тех же refs/source/aliases/account; no parent, no segment, no fill/gate. Changed и new orphan refusal отдельными controls. |
| AC-REC-005 / PARTIAL | G1 / FIX-003/006 + FIX-001 | Та же migrated orphan: менять attribution/content по одному полю, order/trade отдельно; typed refusal до source/owner/alias изменений. Snapshot исходной history после каждого refusal; соседний валидный typed факт не разрешает enrichment orphan. |
| AC-REC-006 / PARTIAL | G1 / FIX-003/006 + FIX-001 | Absent order/trade key + missing/wrong parents и входной legacy flag: обычный refusal, 0 new rows/aliases/parents. Согласованный новый факт того же writer проходит. Marker authority остаётся только у migration. |
| AC-REC-008 / FAIL | G2 / FIX-004 + FIX-001 | Fixture active unknown A + independent B + closed C того же robot/symbol; repeated successful snapshots, late no-op C, fresh restart, ref-only unresolved. A gate false и open/close RPC=0, DB aggregates/status/refs неизменны; B продолжает, closed unrelated unknown не блокирует чистую позицию. |
| AC-ERR-001 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Production adapter/main table missing dir, enumeration error после Stat, unreadable/disappeared/changed file. Старые running A rows не разрешают старт; error до main, 0 registrations/start и закрытие всех уже созданных ресурсов. OS permission-dependent chmod не использовать. |
| AC-ERR-002 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Valid first config + second bad strategy/typed params/YAML/account в обоих порядках; полный bootstrap с существующим running DB robot. Assert error, 0 registration/start/RPC/strategy validation effects; старый config не fallback. |
| AC-ERR-003 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Conflicting same pair и третий валидный robot, все порядки файлов. Main/bootstrap error, pair/source diagnostics, полный registration/start journal пуст; pure loader test может составлять часть evidence, но не заменять caller effects. |
| AC-ERR-004 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Первый ensure реально commit, второй injected DB failure, третий не вызывается. Startup error, частичная первая регистрация допустима, supervisor/runners=0, ресурсы cleanup; не требовать нового package rollback. |
| AC-ERR-006 / PARTIAL | G4 / FIX-002 + FIX-001 | Persist R1/P1 и R2/P2 того же account, local order первого + валидная метка второго. Order apply, trade live/recovery отдельно, ранний и существующий segment: conflict reaches caller, snapshots обоих P/aliases/fills/gates/maps неизменны. |
| AC-ERR-007 / PARTIAL | G4 / FIX-002 + FIX-001 | Два persisted кандидата + валидный comment одному: typed lookup conflict и live/recovery consumer refusal без fallback/retry. Fresh snapshots обеих identity/positions, positive unambiguous control. |
| AC-ERR-008 / PARTIAL | G4 / FIX-002 + FIX-001 | Inject lookup infrastructure error при наличии внешне валидного comment и preexisting gate. Assert wrapped original error, unavailable diagnostic, no persistence/apply/gate/map effect; not-found+confirmed parent и identity-conflict отдельные outcomes. |
| AC-ERR-009 / PARTIAL | G8 / FIX-001 | Fake Place принимает ровно одну заявку, order persistence fails, результат идёт через настоящий facade/async worker. Проверить Critical и наблюдаемое завершение своего worker/runner, 0 second Place; accepted external effect остаётся recorded, чужой robot работает. |
| AC-ERR-010 / PARTIAL | G8 / FIX-001 | Production ApplyTrade с известной attribution, fake store returns infra error→Inserted в заданном существующем бюджете; controlled wait. Assert attempts=2, committed fact/apply=1, root/worker alive и health без false fatal; CompatibleReplay отдельно, не вместо success. |
| AC-ERR-011 / PARTIAL | G8 / FIX-001 | Production DI builder с fake external feed и store, все configured attempts infra fail. Дождаться штатного fatal callback→root cancel→фактического workers/loop completion; TradeLensOK=false и конечный attempts. Не вызывать StopCancel вручную как trigger. |
| AC-ERR-012 / PARTIAL | G8 / FIX-001 | Controlled retry waiter сообщает entering wait после первого persistence error; cancel до освобождения barrier. Настоящий ApplyTrade завершается по ctx, attempt count не растёт, 0 false fatal/degrade, принадлежащие goroutines завершены. Placement cancellation сохраняется отдельной regression. |
| AC-ERR-013 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Rejected bootstrap → исправленный источник → новый полный Load/Validate/Apply, включая частично сохранённую первую registration предыдущего отказа. UUID сохранён, новые проверенные параметры применены, разрешённые runners стартуют; stale snapshot не переиспользовать. |
| AC-ERR-014 / PARTIAL | G2 / FIX-004 + FIX-001 | Соединить real migrated H1/H2 NULL/empty source с component paths: O=Y/E=X, O=X/E=Z, O-only trade; known candidate/no candidate, comment/no comment. Каждый lookup/evidence/create/intake refusal до effects; no retry/fatal, полные snapshots и независимые controls. |
| AC-ERR-015 / PARTIAL | G2 / FIX-004 + FIX-001 | Direct executor open и close existing unknown P: persisted account/parents check, затем legacy refusal и 0 Place. Independent position positive control проходит. Spy snapshots/no new payload и no transient retry; текущий single case расширить, не менять policy. |
| AC-CONF-001 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Missing/empty/nil robot config, missing/empty process account, account только внутри strategy config: loader/service/bootstrap matrix до effects. Проверить отсутствие env/default coercion, valid explicit string control; nil не паника. Валидный foreign YAML штатно пропускается, не вызывает bootstrap error. |
| AC-CONF-002 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Opaque строки 00123, AbC и прочие исходные параметры AC проходят loader→service→storage serialization без trim/case/number conversion. Fresh reads и request fields дословны; broker fake. |
| AC-CONF-003 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Whitespace Unicode/internal/leading/trailing cases из AC через loader и direct service; один общий validator, различимый refusal и 0 writes. Валидный opaque control проходит. |
| AC-CONF-005 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Name empty/outer whitespace/256 Unicode в loader и direct registration; error до persistence. DB count и history неизменны; 255-rune control проходит, bytes не использовать как length. |
| AC-OBS-001 / PARTIAL | G9 / FIX-001 | A/B fixtures с различным числом robots/runs/positions и всех status labels. Gather оба scoped registry: каждое gauge отражает только свой набор, одинаковые local name/symbol и broker IDs при разных robot UUID; сравнить реальные series с DB snapshot. |
| AC-OBS-002 / PARTIAL | G9 / FIX-001 | Для каждой затронутой collector family: состояние появилось→status change/terminal→исчезновение/decrease membership→повторный Collect. Проверить reset/delete stale series, новое пустое состояние и независимый account B. |
| AC-OBS-004 / PARTIAL | G7 / FIX-001; regression FIX-010/011 | Таблица diagnostic outcomes skip foreign, empty set, source/validation error, forbidden start, identity/content conflict из AC: безопасные account/name/UUID + reason, соответствующий настоящий effect/no-effect. Reuse уже достаточных loader captures без повторного объявления FVER013 open. |
| AC-OBS-005 / PARTIAL | G9 / FIX-001 | Сверить metric descriptors/labels и штатные update/reset/degrade/re-arm пути через assembly callbacks/events, не только прямой recorder call. Gather после lifecycle boundaries; scoped DB series и существующие unscoped contract по точному AC сохраняются. |
| AC-COMP-001 / PARTIAL | G9 / FIX-001 | Сохранить реальный dump/restore, stop/start guard и migrations; после проверок реально загрузить restored account identity новой offline production-сборкой. Ordered journal + assertions runtime reads, не ручное добавление fake-start строки. |
| AC-COMP-003 / PARTIAL | G5 / FIX-001 | Новая schema с same name/O/E/trade IDs на A/B: фактический Down/preflight refusal без изменения полного snapshot; operator gate остаётся closed, runbook restore/forward-fix неизменен. |
| AC-COMP-004 / PARTIAL | G1 / FIX-003/006 + FIX-001 | Persist order fill 1.25→1.5→старое 1.25, canonical entry/exit trades через proved aliases, fresh recalc и replay. Filled=1.5, точные baseline financial aggregates без второго apply; int64 broker DTO repair не включать. |
| AC-COMP-005 / PARTIAL | G9 / FIX-001 | Две независимые production-сборки A/B общей disposable DB; bootstrap→open/close command→fake broker accepted response/events→orders/trades persist→полный stop→fresh builders/recovery. Same local names/IDs, отдельные robots/positions/orders/trades/runs/leases/gauges, one fact/account, RPC journal. Подменять только внешние feeds/services. |
| AC-SEC-001 / PARTIAL | G4 / FIX-002 + FIX-001 | Order/Trade payload foreign и empty mandatory account × live/GetOrders/GetTrades; guard до conversion, delivery/apply/store/gate spies=0, безопасная диагностика; valid payload каждого пути positive control. |
| AC-SEC-002 / PARTIAL | G4 / FIX-002 + FIX-001 | Допустимая OrderState форма без вложенного account payload до/после controlled generation replacement. Event принадлежит проверенной подписке A, arbitrary caller/global default не меняют его на B. |
| AC-SEC-003 / PARTIAL | G5 / FIX-001 | Сохранить store forged-owner test и supervisor case; добавить прямой runner/factory boundary с честным B при process A, 0 acquire/cleanup/new-run/runner и исходный B run неизменен. Valid A control проходит. |
| AC-SEC-004 / PARTIAL | G5 / FIX-001 | Полная таблица runtime writes: takeover/heartbeat/sweep/finish; robot status/config/error/Delete; position transitions; order alias/link/fill; trade write/dedup. Foreign UUID B under A, snapshot всех таблиц, typed refusal/no-op contract, positive A для каждого writer; bulk sweep только A. |
| AC-SEC-005 / PARTIAL | G4 / FIX-002 + FIX-001 | Open/close × process/request/robot/position account mismatch по одному фактору. Persisted parents + fake Place spy: distinct refusal, 0 calls; valid same request после refusal допустим и не занят dedup key. |
| AC-SEC-006 / PARTIAL | G4 / FIX-002 + FIX-001 | Order/trade × early/existing segment × foreign/empty/robot-position mismatch. До/после maps keys, aliases, rows/fills, reconciled gates; no canonical effect, valid control. Correct comment format не authority. |
| AC-DOC-003 / PARTIAL | G10 / FIX-001; mapping без нового FIX | По current inventory сверить документацию contracts/monitoring consumers с фактическими API/series. Удалить устаревшие global identity/best-effort seed утверждения там, где они реально найдены; развести целевой контракт и ещё не принятую реализацию. Проверить t-53/t-58/t-61/t-65 границы и dashboard/alert references без расширения runtime scope. |

### 28.1. Regression controls из 21 PASS

AC-HAPPY-001, AC-HAPPY-005, AC-STATE-003, AC-STATE-004, AC-DATA-003, AC-DATA-017, AC-EDGE-003, AC-EDGE-009, AC-EDGE-006, AC-EDGE-008, AC-ERR-005, AC-CONF-004, AC-CONF-006, AC-OBS-003, AC-COMP-002, AC-SEC-007, AC-NFR-001, AC-NFR-002, AC-DOC-001, AC-DOC-002, AC-DOC-004.

Не переписывать их в PARTIAL без нового evidence. Новые corrections обязаны сохранить закрытые FVER-007/009/010/011/012/013, source-marker guards, typed transition no-op guards, immutable configs, scope-before-RPC и existing decimal formulas. Прежний audit не гарантирует отсутствие иных дефектов, но не даёт повода переоткрывать закрытые причины без evidence.

## 29. Полный proposed change surface и ownership

Это reviewable inventory для будущей работы, **не запись plan E и не разрешение менять production сейчас**. Все указанные пути существуют и уже входят в union plan r10. Action в каждой строке — `modify`; source/migration schema/public interface generation не добавляется. Tests и ручные fakes поставляются атомарно с соответствующим production delta. Если test показывает иной production defect, не расширять этот список автоматически.

| Группа | Path / action | Responsibility / consumers |
|---|---|---|
| G1 | `internal/store/order_store.go` / modify | production: canonical replay vs exact orphan; migration/fresh reader/DB-backed recovery и документация источников |
| G1 | `internal/store/order_identity_store_test.go` / modify | tests/helpers: canonical replay vs exact orphan; migration/fresh reader/DB-backed recovery и документация источников |
| G1 | `internal/store/account_identity_migration_test.go` / modify | tests/helpers: canonical replay vs exact orphan; migration/fresh reader/DB-backed recovery и документация источников |
| G1 | `internal/trading_robot/position/account_identity_test.go` / modify | tests/helpers: canonical replay vs exact orphan; migration/fresh reader/DB-backed recovery и документация источников |
| G1 | `internal/trading_robot/position/trade_apply_db_test.go` / modify | tests/helpers: canonical replay vs exact orphan; migration/fresh reader/DB-backed recovery и документация источников |
| G1 | `internal/trading_robot/position/trade_recovery_db_test.go` / modify | tests/helpers: canonical replay vs exact orphan; migration/fresh reader/DB-backed recovery и документация источников |
| G1 | `internal/trading_robot/position/book_recovery_fallback_test.go` / modify | tests/helpers: canonical replay vs exact orphan; migration/fresh reader/DB-backed recovery и документация источников |
| G1 | `docs/robot/store.md` / modify | docs: canonical replay vs exact orphan; migration/fresh reader/DB-backed recovery и документация источников |
| G1 | `docs/robot/position-book.md` / modify | docs: canonical replay vs exact orphan; migration/fresh reader/DB-backed recovery и документация источников |
| G2 | `internal/trading_robot/position/order_apply.go` / modify | production: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `internal/trading_robot/position/trade_apply.go` / modify | production: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `internal/trading_robot/position/book.go` / modify | production: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `internal/trading_robot/position/book_reconciled_test.go` / modify | tests/helpers: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `internal/trading_robot/position/order_apply_test.go` / modify | tests/helpers: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `internal/trading_robot/position/trade_apply_test.go` / modify | tests/helpers: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `internal/trading_robot/position/trade_recovery_test.go` / modify | tests/helpers: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `internal/trading_robot/position/trade_recovery_db_test.go` / modify | tests/helpers: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `internal/trading_robot/position/helpers_test.go` / modify | tests/helpers: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `internal/trading_robot/executor/executor_test.go` / modify | tests/helpers: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G2 | `docs/robot/position-book.md` / modify | docs: completeness всех gate/recalc callers, active snapshot, отсутствие false derived effects; helpers/executor controls |
| G3 | `internal/trading_robot/position/order_apply.go` / modify | production: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G3 | `internal/trading_robot/position/trade_apply.go` / modify | production: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G3 | `internal/trading_robot/position/book_recovery.go` / modify | production: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G3 | `internal/trading_robot/position/account_identity_test.go` / modify | tests/helpers: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G3 | `internal/trading_robot/position/trade_recovery_db_test.go` / modify | tests/helpers: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G3 | `internal/trading_robot/position/helpers_test.go` / modify | tests/helpers: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G3 | `internal/store/account_identity_integration_test.go` / modify | tests/helpers: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G3 | `internal/store/order_identity_store_test.go` / modify | tests/helpers: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G3 | `docs/robot/position-book.md` / modify | docs: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G3 | `docs/robot/store.md` / modify | docs: run provenance resolver→evidence→trade→recovery и сохранность position run; same/foreign owner controls |
| G4 | `internal/trading_robot/position/account_identity_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/position/order_apply_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/position/trade_apply_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/position/trade_recovery_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/position/helpers_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/position/facade_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/position/trade_apply_e2e_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/position/trade_apply_db_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/position/book_recovery_fallback_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/store/order_identity_store_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/executor/executor_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/order_stream/real_order_streaming_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/trading_robot/order_stream/real_trade_streaming_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G4 | `internal/di/robot_process_test.go` / modify | tests/helpers: полные attribution/scope/replay component fixtures; live/recovery adapters, executor/facade consumers |
| G5 | `internal/store/account_identity_integration_test.go` / modify | tests/helpers: полный writer/read/transaction/delete/ownership inventory и real migration constraints |
| G5 | `internal/store/order_identity_store_test.go` / modify | tests/helpers: полный writer/read/transaction/delete/ownership inventory и real migration constraints |
| G5 | `internal/store/account_identity_migration_test.go` / modify | tests/helpers: полный writer/read/transaction/delete/ownership inventory и real migration constraints |
| G5 | `internal/store/position_store_opening_test.go` / modify | tests/helpers: полный writer/read/transaction/delete/ownership inventory и real migration constraints |
| G5 | `internal/store/position_store_closing_test.go` / modify | tests/helpers: полный writer/read/transaction/delete/ownership inventory и real migration constraints |
| G5 | `internal/store/robot_infra_store_test.go` / modify | tests/helpers: полный writer/read/transaction/delete/ownership inventory и real migration constraints |
| G5 | `internal/trading_robot/run_manager_integration_test.go` / modify | tests/helpers: полный writer/read/transaction/delete/ownership inventory и real migration constraints |
| G5 | `internal/trading_robot/supervisor/runner_test.go` / modify | tests/helpers: полный writer/read/transaction/delete/ownership inventory и real migration constraints |
| G6 | `internal/store/account_identity_integration_test.go` / modify | tests/helpers: independent SQL clients, конкретные DB barriers, оба commit orders и immutable snapshot oracle |
| G6 | `internal/store/order_identity_store_test.go` / modify | tests/helpers: independent SQL clients, конкретные DB barriers, оба commit orders и immutable snapshot oracle |
| G6 | `internal/store/account_identity_migration_test.go` / modify | tests/helpers: independent SQL clients, конкретные DB barriers, оба commit orders и immutable snapshot oracle |
| G7 | `internal/trading_robot/robot_config_set_test.go` / modify | tests/helpers: loader/service/main/DI полный startup/error/retry-load fixture и safe diagnostics |
| G7 | `internal/trading_robot/robot_service_test.go` / modify | tests/helpers: loader/service/main/DI полный startup/error/retry-load fixture и safe diagnostics |
| G7 | `internal/trading_robot/robot_lifecycle_test.go` / modify | tests/helpers: loader/service/main/DI полный startup/error/retry-load fixture и safe diagnostics |
| G7 | `internal/di/robot_process_test.go` / modify | tests/helpers: loader/service/main/DI полный startup/error/retry-load fixture и safe diagnostics |
| G7 | `internal/di/account_identity_integration_test.go` / modify | tests/helpers: loader/service/main/DI полный startup/error/retry-load fixture и safe diagnostics |
| G7 | `cmd/trading_robot/main_test.go` / modify | tests/helpers: loader/service/main/DI полный startup/error/retry-load fixture и safe diagnostics |
| G8 | `internal/trading_robot/position/trade_apply.go` / modify | production: controlled retry wait без изменения production policy; реальный facade/worker/fatal callback/cleanup |
| G8 | `internal/trading_robot/position/book.go` / modify | production: controlled retry wait без изменения production policy; реальный facade/worker/fatal callback/cleanup |
| G8 | `internal/trading_robot/position/trade_apply_test.go` / modify | tests/helpers: controlled retry wait без изменения production policy; реальный facade/worker/fatal callback/cleanup |
| G8 | `internal/trading_robot/position/helpers_test.go` / modify | tests/helpers: controlled retry wait без изменения production policy; реальный facade/worker/fatal callback/cleanup |
| G8 | `internal/trading_robot/position/async_worker_integration_test.go` / modify | tests/helpers: controlled retry wait без изменения production policy; реальный facade/worker/fatal callback/cleanup |
| G8 | `internal/di/account_identity_integration_test.go` / modify | tests/helpers: controlled retry wait без изменения production policy; реальный facade/worker/fatal callback/cleanup |
| G8 | `internal/di/robot_process_test.go` / modify | tests/helpers: controlled retry wait без изменения production policy; реальный facade/worker/fatal callback/cleanup |
| G8 | `internal/trading_robot/position/facade_test.go` / modify | tests/helpers: controlled retry wait без изменения production policy; реальный facade/worker/fatal callback/cleanup |
| G9 | `internal/di/account_identity_integration_test.go` / modify | tests/helpers: два production builders, fake feeds, signals/events/restart, actual metric lifecycle и restored runtime |
| G9 | `internal/di/robot_process_test.go` / modify | tests/helpers: два production builders, fake feeds, signals/events/restart, actual metric lifecycle и restored runtime |
| G9 | `internal/monitoring/metrics_test.go` / modify | tests/helpers: два production builders, fake feeds, signals/events/restart, actual metric lifecycle и restored runtime |
| G9 | `cmd/trading_robot/main_test.go` / modify | tests/helpers: два production builders, fake feeds, signals/events/restart, actual metric lifecycle и restored runtime |
| G10 | `docs/robot/account-identity-rollout.md` / modify | docs: синхронизация документируемого API/identity/metrics и границ приёмки по фактическому evidence |
| G10 | `docs/robot/store.md` / modify | docs: синхронизация документируемого API/identity/metrics и границ приёмки по фактическому evidence |
| G10 | `docs/robot/position-book.md` / modify | docs: синхронизация документируемого API/identity/metrics и границ приёмки по фактическому evidence |

### 29.1. Порядок и общие пути

- G1 и G3 подготавливают корректную attribution/replay базу; G2 проверяется вместе с их effects. G4 расширяет полные negative/replay scenarios после этих corrections.
- G5/G6/G7 независимы по подготовке fixtures, но общий `order_identity_store_test.go` имеет последовательное владение: migration/replay fixture → run/owner tests → concurrency. Общие helpers не меняются параллельно несогласованно.
- `order_apply.go`, `trade_apply.go`, `book.go`: один последовательный production writer при реализации G3/G2; G8 waiter выделяется в том же интегрированном проверяемом delta или после него. Это не разрешение собрать новые правила в несвязанные commits.
- G8/G9 используют окончательные runtime guards и shared production builder. Сборка live entrypoint не запускается.
- G10 сверяет итоговые contracts/evidence; старые обещания не «исправляются» ослаблением AC. Реальный plan E определит атомарные tasks/dependencies, не редактируя completed definitions.

### 29.2. Read dependencies и исключённые writes

Чтение для impact: `internal/store/account_scope.go`, `order_identity_store.go`, `finam_trade.go`, `position_store.go`, `robot_store.go`, `robot_run_store.go`; `position/shared.go`, `facade.go`, `trade_recovery.go`; `executor/executor.go`; `internal/di/robot_process.go`, `factory.go`, `container.go`; `supervisor/runner.go`, `supervisor.go`; `internal/monitoring/metrics.go`; D1/D3 SQL; `internal/testdb` guard; существующие interfaces и generated mock. Эти production files не становятся write artifacts из-за ссылки на них.

Read-only consistency inventory документации: `docs/robot/broker-id-contract.md`, `observability.md`, `README.md`, `architecture.md`, `executor.md`, `position-facade.md`, `robot-service.md`, `lifecycle.md`, `order-management.md`, `run-manager.md`, `runner.md`, `risk-management.md`, `event-bus.md` (пути относительно `docs/robot/`), `config/robot/README.md`. Само включение в inventory не означает необходимости правки.

Migrations, generated mock, public interfaces и config values пока read-only: текущие решения не требуют их изменения. `make generate`, live robot/broker, production DB, package-wide formatting и unrelated dirty files исключены. Тесты используют только testdb.URL(t), *_test и собственные disposable schemas/DB; существующую общую DB не repair/migrate.

## 30. Validation ledger, revisions и следующий gate

### 30.1. Как доказать закрытие без ложного PASS

Для каждого AC хранить строку: исходный precondition/variant → production symbol → test/subtest → достигнутый branch → before/after state/effect → command/log → PASS/FAIL/SKIP/NOT_RUN. Test function existence и regex match — отдельный технический слой. Каждый variant должен иметь явное assertion; один reusable helper допустим, если его parameters действительно создают все разные preconditions/outcomes.

1. Сначала assertion inventory existing tests; не запускать полный suite ради названия.
2. Для FVER-005/006/015 — минимальный regression reproducer до production correction, затем same oracle PASS после. Сохранить первый FAIL.
3. Полные group fixtures с fresh readers/restart/controlled wait/locks; никаких source-only string search вместо migration и ручного StopCancel вместо failure trigger.
4. Точные targeted команды записать в future active registry одновременно с test cases; effective registry = active task validations + supplementary registry с supersession.
5. Отдельно command execution, per-case semantic result и весь AC. No tests/SKIP/NOT_RUN не PASS. Для composed evidence перечислить все constituent tests и уровни.
6. Сохранить исходные preconditions/expected, original validations/approvals и r10 mapping history. CP-phase-6 ID-only completeness не переименовывать в outcome completeness.
7. После group tests — обязательные regressions/compile/race/generation checks, которые применимы в approved plan; unexecuted оставить явными.

Проверки предыдущего аудита доступны как RECORDED inputs этого прохода, не как новые tests. Текущая документационная правка проверяется статически: 76 уникальных non-PASS AC, 21 regression PASS, полное mapping семи OPEN FVER, существование/ownership paths, сохранность нормативных hashes и неизменность final-verification/plan/status/checkpoints. Runtime tests в текущем проходе NOT_RUN.

Фактическая проверка документационной правки 2026-10-03: **PASS** — 76 уникальных строк
(3 FAIL + 73 PARTIAL), исходный body журнала r21 сохранён дословно, все 38 proposed write paths
существуют и входят в union r10. SHA-256 сверка 141 входного файла обнаружила изменения только в
журнале и трёх перечисленных docs; новые ссылки на spec разрешаются. `git diff --check` по четырём
изменённым документам — PASS. Это статическая проверка документов, не runtime evidence закрытия AC.

### 30.2. Revision / verification impact

| Документ | До → после этого прохода | Причина |
|---|---|---|
| fixes-and-updates.md | r21 → r22 | Текущий результат r4, residual corrections, FIX017, полный A/B/C analysis и 76-AC карта |
| docs/robot/store.md, position-book.md, account-identity-rollout.md | editorial clarification | Действующий контракт и незакрытые ограничения r4 разделены; нормативный смысл сохранён |
| requirements.md / acceptance_criteria.md | 3 → 3 / 3 → 3, bytes unchanged | NO_CHANGE нормативного поведения/oracles |
| constraints.md / verification.md | 8 → 8 / 7 → 7, bytes unchanged | Existing owners/mechanisms/seams уже описаны; новая verification не симулируется |
| plan.yaml / status.md / checkpoints | r10 и прежние states, bytes unchanged | Нового approved plan E/execution нет |
| final-verification.md | r4, bytes unchanged | Correction-author не меняет независимый verdict |

**Proposed D: REUSE r7**, поскольку REQ/AC/CON, accepted change surface, rollout/safety и уровень test seam сохраняются. Private controlled wait реализует уже предусмотренный seam, не новый механизм runtime policy. Если для actual delta понадобится новый public DI interface, readiness epoch policy, schema/rollout или другая норма, reuse на этот delta прекращается: показать exact C diff и пройти независимую 03 до E. Отсутствие такой необходимости сейчас подтверждено анализом, а не обещанием скрыть будущий impact.

Будущий E: только после согласования конкретного остаточного production пакета; новые follow-up task IDs и plan revision, сохранение approved history. Чистые test/inventory поправки идут по §3.4 без нового approval только ради них. После execution/checkpoints — новый независимый 06; текущая сессия, предлагающая corrections, не принимает их сама.

### 30.3. Approval record и handoff

| Решение | Status | Evidence |
|---|---|---|
| Анализ FAIL/PARTIAL и обновление документации | AUTHORIZED / выполнено | Текущая директива пользователя, journal r22 |
| Новые нормативные A/B/C revisions | N/A | Proposed diff пустой; исходные REQ/AC/CON сохраняются |
| Пакет T63-CORR-R22: residual runtime outcomes/решение FIX003/004/017 | PRESENTED, approval ещё не получен | §27 и полный inventory §29 |
| Test-only/inventory corrections | Отдельный approval не нужен по §3.4 | Исполнение не входило в текущую документационную работу |
| Correction plan E / execution | NOT_STARTED | Не записаны новый plan/status/phase; этот журнал не заменяет план |
| Новый independent FVER | REQUIRED, NOT_STARTED | Только после corrections/checkpoints |

Для перехода к следующему шагу ожидается `ОДОБРЯЮ T63-CORR-R22` либо `ДОРАБОТКА: …`. Это относится к показанным residual runtime решениям, не повторное разрешение на уже выполненную документационную правку и не отдельный approval неучтённых тестов. Основание остановки — [07-fixes-and-updates.md §1.4/§13](../../../.claude/prompts/07-fixes-and-updates.md): «После показа полного пакета запроси одно approval»; «после полного impact-пакета A/B/C — до записи одобренных нормативных revisions». Поскольку normative diff пустой, дополнительных REQ/AC/CON approvals не требуется; следующий production plan остаётся отдельным конкретным gate E.

2026-10-03: journal r22 записывает анализ и уточнение документации; история r21 и final-verification r4 сохранены. Ни один OPEN FVER не закрыт этим анализом.


## 31. Одобрение T63-CORR-R22 и результат D (revision 23)

### 31.1. Единое approval A/B/C

2026-10-03 пользователь ответил **«продолжай»** непосредственно после предъявления пакета
T63-CORR-R22 и запроса его approval. Это одно решение для показанных §25–30, включая §27
и 38 уникальных paths §29; оно не одобряет ещё не показанный correction plan или execution.

| Решение | Итог | Evidence |
|---|---|---|
| A — requirements impact | APPROVED / NO_CHANGE, REQ r3 | Та же команда «продолжай» для T63-CORR-R22 |
| B — AC impact | APPROVED / NO_CHANGE, AC r3 | То же единое approval; все исходные oracles сохраняются |
| C — constraints impact | APPROVED / NO_CHANGE, CON r8 | То же единое approval; owners, locks, seams и safety сохраняются |
| FIX-003/004 residual outcomes | APPROVED, пока не PLANNED | Canonical replay; все gate/recalc paths по §27.2/27.3 |
| FIX-017 | PROPOSED → APPROVED, пока не PLANNED | Run provenance по §27.4; source FVER-015 |
| FIX-001/002/006 и FVER-014 evidence mapping | Показанный residual scope APPROVED | Полнота §28; test-only исключение §3.4 остаётся применимым |

Sections 25–30 остаются историей предъявления r22: «approval ещё не получен» там описывает момент
до текущего ответа. Нормативная дельта пакета пустая; requirements/AC/constraints не переписываются.
Закрытые FVER и прежние approvals не переоткрываются. Ни один OPEN FVER этим решением не закрыт.

### 31.2. D — допустимый reuse, не новая независимая проверка

Результат: **REUSE verification r7 / ГОТОВО К ПЛАНИРОВАНИЮ** по 07 §5.1.

| Source / correction | Основание сохранения verification |
|---|---|
| FVER-005 / FIX-003 | REQ-DATA-016, REQ-REC-007/009; AC-REC-007/002, DATA-015, COMP-004; CON-ARCH-002, DATA-007/008/010/013 уже требуют canonical replay и неизменность source |
| FVER-006 / FIX-004 | REQ-REC-008/009, ERR-006; AC-REC-008, ERR-014/015; CON-ERR-003, DATA-013, CONC-003 уже требуют completeness и проверку state перед effect |
| FVER-015 / FIX-017 | REQ-DATA-004, INV-004; AC-DATA-007/009, REC-003, SEC-006; CON-ARCH-002, DATA-003/007/010 уже допускают разные собственные runs и сохраняют owner guards |
| FVER-004 / FIX-002 | REQ-FUNC-012, ERR-002/003; CON-DATA-003/007, TEST-001/002; недостающее live/recovery evidence не меняет правило совместной attribution |
| FVER-008 / FIX-006 | REQ-REC-004/005; AC-REC-004/005/006; CON-DATA-003/008/013; реальные migration/orphan fixtures доказывают существующий контракт |
| FVER-003/014 / FIX-001 | Матрица всех 76 non-PASS §28 и 21 regression PASS; CON-TEST-001/002/003 задают прежние уровни, эффекты и seams. Supplementary registry не заменяет semantic oracle |

Проверка входов в этом проходе:

- SHA-256 requirements r3, AC r3, CON r8, VER r7 совпадают со snapshot предыдущего анализа.
  VER r7 основан на 3/3/8 и имеет 0 OPEN findings. Исторические stale-ссылки внутри архива VER
  не переопределяют текущие заголовки и актуальный plan r10 based_on 3/3/8/7.
- Все 38 proposed paths существуют. Пять production paths уже имеют action «изменить» в CON r8:
  `internal/store/order_store.go`, `internal/trading_robot/position/order_apply.go`,
  `trade_apply.go`, `book.go`, `book_recovery.go` (последние три относительно той же position directory).
  Неучтённые test-only inventory уточнения применяются по §3.4 перед соответствующими edits,
  без изменения нормативного смысла и без отдельного approval только ради тестовых paths.
- CON-TEST-002 прямо предусматривает injected wait primitive с production timer/context default,
  независимые DB connections/barriers и fresh restart. Предложенный private waiter реализует этот
  существующий seam; бюджеты и retry policy не меняются.
- CON-CONC-003 уже требует DB reads вне book/segment mutex и повторную проверку локального state
  перед effect. Новая readiness epoch policy не одобрена: если она потребуется, reuse для такой
  дельты прекращается и применяется C → независимый D.
- Схема, migrations, public interfaces, rollout D1/D4/DEC-009, DB/live permissions не изменены.
  Plan/status/checkpoints и final-verification r4 побайтно сохранены.

Это проверка применимости прежнего verdict к одобренному scope, а не новая независимая 03 и не
приёмка реализации. Runtime tests, DB, broker и generation в этом проходе NOT_RUN.

### 31.3. Lineage и handoff E

REQ **r3** → AC **r3** → CON **r8** → VER **r7 (REUSE)** → действующий plan **r10**.
Изменён только журнал: **r22 → r23**. Correction plan E пока NOT_STARTED.

Следующий этап — подготовить конкретную дельту `plan.yaml`: новые production follow-up tasks,
атомарные обязательные tests, dependencies, exact validation/oracles, regression coverage и checkpoint.
Сохранить completed tasks и approvals; test-only дополнения вести по §3.4, не создавать отдельную
phase/FIX только ради них. До записи plan/status показать полный план на gate E; execution отдельно.

Остановка перед E обязательна по [07 §5.2](../../../.claude/prompts/07-fixes-and-updates.md):
«После результата `ГОТОВО К ПЛАНИРОВАНИЮ`: покажи revision lineage и **остановись** перед correction planning».
Ожидаемая команда: **ПРОДОЛЖАЙ** — подготовить correction plan в текущей сессии.
Это не повторный approval T63-CORR-R22: его одобрение уже записано выше.


## 32. Correction plan E: T63-PLAN-R11 (journal revision 24)

**PROPOSED / AWAITING_APPROVAL.** Команда пользователя «продолжай» после §31 разрешила подготовку E.
Показанный ниже пакет не записан в действующие `plan.yaml`/`status.md`; production/tests не изменены.
A/B/C R22 уже APPROVED, D сохраняет verification r7. Повторный approval решений R22 не запрашивается.

### 32.1. Milestone и декомпозиция

Новая **phase-9** зависит от всех завершённых phases 1–8, в том числе последней принятой phase-6.
Milestone: canonical replay, run provenance и completeness согласованы на store/live/recovery,
полные исходные AC подтверждены через effects и независимые readers. Один checkpoint после всей phase-9.

| Task | Связное изменение | Source | Зависимости | Residual AC |
|---|---|---|---|---|

| task-9.1 | Совместимый canonical replay без изменения legacy source | FVER-003, FVER-005, FVER-008 | task-6.2, task-6.4, task-8.1 | 8 |

| task-9.2 | Run факта отдельно от run открытия позиции | FVER-003, FVER-015 | task-9.1 | 1 |

| task-9.3 | Completeness до readiness и derived effects | FVER-003, FVER-006 | task-9.2 | 3 |

| task-9.4 | Полная attribution и scope матрица production handlers | FVER-003, FVER-004, FVER-014 | task-9.3 | 13 |

| task-9.5 | Persisted contracts и детерминированная конкуренция | FVER-003, FVER-014 | task-9.4 | 26 |

| task-9.6 | Bootstrap snapshot, ошибки и lifecycle регистрации | FVER-003, FVER-014 | task-9.4 | 15 |

| task-9.7 | Retry, остановка и restart двух process assemblies | FVER-003, FVER-014 | task-9.3, task-9.5, task-9.6 | 10 |


Tasks 9.1–9.3 реализуют три остаточных behavior fixes. Tasks 9.4–9.7 содержат конкретные дополнения
fixtures/tests/helpers и сопровождающих docs по §3.4, а не пустые «проверить всё». В task-9.7 private
wait dependency реализует уже предусмотренный CON-TEST-002 seam с прежним production default.
Эта декомпозиция внутри необходимой production follow-up phase задаёт bounded execution и ownership;
отдельные FIX, test-only phases или approvals только ради неучтённых тестов не создаются.

Все семь задач high-context из-за persistence/concurrency/lifecycle. Перед каждой — оценка контекста;
нельзя выдавать partial evidence за COMPLETE ради завершения сессии. Общие файлы имеют последовательных
owners и явные зависимости; каждый промежуточный результат обязан быть green. Task-9.6 не зависит
от 9.5 по контракту, но execution остаётся последовательной по AGENTS.

### 32.2. Точная дельта plan r10 → proposed r11

- `revision`: 10 → 11; `based_on`: **3/3/8/7 без изменений**.
- Draft `status`: `ОЖИДАЕТ УТВЕРЖДЕНИЯ`; после конкретного approval — `ГОТОВО К РЕАЛИЗАЦИИ`.
- `execution_policy.max_phases`: 8 → 9; лимит 7 задач в фазе сохраняется.
- В `revision_changes` добавить запись r11 о phase-9, трёх runtime fixes и supplemental evidence
  76 non-PASS; весь прежний текст r10 и предыдущих revisions сохраняется.
- В `approval` добавить `correction_revision_11` с evidence именно approval T63-PLAN-R11; сейчас PENDING.
- После phase-8 добавить **точный YAML phase-9 из §32.3**.
- В конец plan добавить `correction_revision_11: <точный YAML §32.4>`.
  Это additive active coverage/validation registry; исходный `coverage`, definitions/tasks/checkpoints
  и `validation_updates_r10` сохраняются. Для residual AC полный oracle VAL-R11 обязателен поверх
  прежнего command/name evidence. Чистое совпадение AC ID или regex не заменяет acceptance.
- Для применения после approval у `correction_revision_11.status` установить `APPROVED`, записать
  фактическое approval evidence; execution остаётся NOT_STARTED. Это единственные approval-dependent
  изменения показанного draft, не новое скрытое решение.

Область — **38 существующих paths: 5 production, 30 tests/helpers, 3 docs**. Все входят в одобренный
R22 inventory и union r10. Production paths уже разрешены CON r8; test-only уточнения ownership
в read-only inventory применяются по §3.4 до edits, не меняя нормативный смысл.
Новые paths/interfaces/migrations/config values/generated output не предложены.

**Сохранить дословно:** definitions всех прежних phases/tasks, task-6.3 CANCELLED tombstone,
old coverage и validation_updates_r10, approved checkpoints, execution/failure history, FVER r4.
После approval всего будет 9 phases, 26 task definitions (25 active + 1 CANCELLED), из них 7 новых.
Наличие COMPLETE в старой истории не означает новой приёмки неполных AC.

### 32.3. Точный proposed phase-9 YAML

Ниже — значение нового элемента `plan.phases`. Все validations обязательны, новые названия tests
означают **запланированные artifacts**, а не выполненное evidence.

<details>
<summary>Phase-9: семь задач, artifacts, зависимости, validation и checkpoint</summary>

```yaml

id: "phase-9"
name: "Исправить остаточные runtime дефекты и доказать исходные AC r3"
objective: "Canonical replay, run provenance и completeness согласованы на store/live/recovery; полные 97 AC подтверждены наблюдаемым evidence без ослабления oracles."
depends_on_phases: ["phase-1", "phase-2", "phase-3", "phase-4", "phase-5", "phase-6", "phase-7", "phase-8"]
tasks:
  - id: "task-9.1"
    name: "Совместимый canonical replay без изменения legacy source"
    objective: "Разделить source-exact orphan replay и canonical typed repeat с валидными parents; сохранить один durable fact и один apply после restart."
    description: "FIX-003; FIX-006; FIX-001; sources FVER-005,FVER-008,FVER-003. CreateOrderRef: account/canonical UUID и typed aliases + owners/content для валидного parent graph; source-exact orphan no-op остаётся узким исключением. Source UUID/O/E/refs не переписываются; unknown marker guard до candidate. Keys→robot→run→position→identity→payload/trade и WithTx ownership прежние. Реальная historical fixture→D1/D3→E/E→stream(O,E)→fresh components→trade/repeat. Документация §27.2 пакета R22."
    artifact:
      - path: "docs/robot/position-book.md"
        action: "modify"
        responsibility: "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      - path: "docs/robot/store.md"
        action: "modify"
        responsibility: "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      - path: "internal/store/account_identity_migration_test.go"
        action: "modify"
        responsibility: "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement; TestCorrectionR11Suite: disposable DB dispatcher всех 75 automated AC entries (DOC-003 static); child -json test events, named subcase/skip/zero-run checks; whitelist immutable registry, no arbitrary shell/DSN output. Подготавливает harness для последующих tasks, но незавершённые группы в этой task не запускает."
      - path: "internal/store/order_identity_store_test.go"
        action: "modify"
        responsibility: "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      - path: "internal/store/order_store.go"
        action: "modify"
        responsibility: "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      - path: "internal/trading_robot/executor/executor_test.go"
        action: "modify"
        responsibility: "Дополнительный layer-specific oracle из targets supplementary registry этой task; существующий approved path"
      - path: "internal/trading_robot/position/account_identity_test.go"
        action: "modify"
        responsibility: "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      - path: "internal/trading_robot/position/book_recovery_fallback_test.go"
        action: "modify"
        responsibility: "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      - path: "internal/trading_robot/position/trade_apply_db_test.go"
        action: "modify"
        responsibility: "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      - path: "internal/trading_robot/position/trade_recovery_db_test.go"
        action: "modify"
        responsibility: "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
    depends_on: ["task-6.2", "task-6.4", "task-8.1"]
    execution_preconditions: ["Phase-9 approved prerequisites и отдельное execution разрешение.", "Прочитать assigned original_oracle_ac_r3 целиком вместе с общими правилами AC r3 §3.4/3.5.", "High context: до начала оценить запас контекста; не сокращать validation ради завершения сессии."]
    skills_to_load: ["core/code-style", "core/testing", "domain/store", "domain/trading-position", "domain/trading-executor"]
    context_budget: "high"
    context_budget_reason: "Store arbitration, immutable legacy history и fresh book recovery образуют общий persistence contract."
    requirement_coverage: ["REQ-COMP-003", "REQ-DATA-004", "REQ-DATA-005", "REQ-DATA-006", "REQ-DATA-011", "REQ-DATA-013", "REQ-DATA-016", "REQ-ERR-002", "REQ-REC-004", "REQ-REC-005", "REQ-REC-007", "REQ-REC-009"]
    ac_coverage: ["AC-COMP-004", "AC-DATA-002", "AC-DATA-015", "AC-REC-002", "AC-REC-004", "AC-REC-005", "AC-REC-006", "AC-REC-007"]
    constraint_coverage: ["CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    supplementary_validation_refs: ["VAL-R11-DATA-002", "VAL-R11-DATA-015", "VAL-R11-REC-007", "VAL-R11-REC-002", "VAL-R11-REC-004", "VAL-R11-REC-005", "VAL-R11-REC-006", "VAL-R11-COMP-004"]
    coverage_limits: "Assigned AC принимаются только по composed evidence всех targets, не по isolated layer. Остальные AC закрываются их owners и общим checkpoint. Runtime correction не закрывает FVER без нового 06."
    risks: ["Подмена source history, scope/owner bypass и скрытый второй apply запрещены.", "Новый механизм вне approved package требует impact C/D; pre-existing unrelated failures не исправляются попутно.", "User baseline сохраняется; необходимые minor tests/helpers синхронизируются по §3.4 до edits."]
    validation:
      - id: "VAL-9.1-001"
        type: "static"
        command: "Сохранить exact task artifact baseline, проверить assertion inventory и все targets assigned supplementary registry; до production edits запустить assigned VAL-R11 reproducer после добавления только regression fixture."
        preconditions: "Plan r11 APPROVED, отдельная команда execution; зависимости COMPLETE, checkpoints APPROVED; source hashes актуальны."
        proves: ["CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Каждый assigned AC имеет исходный oracle r3, layer-specific target и semantic gap; reused tests достаточны только для доказанных outcomes. Для FVER-005/006/015 сначала реализован достигающий branch reproducer и сохранён наблюдаемый baseline FAIL до correction; если не воспроизводится — evidence и routing reviewer, не новый ослабленный expected."
      - id: "VAL-9.1-005"
        type: "unit"
        command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11DispatcherEvents$'"
        preconditions: "Добавить unit cases parser Run/Pass/Skip/Fail в том же account_identity_migration_test.go; без DB/live."
        proves: ["CON-TEST-002"]
        expected: "Parser отвергает отсутствующий named subcase, child Skip/Fail и exit 0 без required events; полный Run+Pass принимается. Это проверяет transport evidence, а не semantic oracle."
      - id: "VAL-9.1-004"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestSourceMarkerRegressionSuite$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS."
        proves: ["CON-TEST-002", "CON-DATA-013"]
        expected: "Текущие store ^TestT63 и полные position/executor suites PASS на свежей схеме. Новые tests будущих tasks ещё не обязаны существовать; уже добавленные core regressions этой task реально исполнены. Старые guarded transitions/source marker/decimal effects сохраняются."
      - id: "VAL-9.1-002"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^(AC-COMP-004|AC-DATA-002|AC-DATA-015|AC-REC-002|AC-REC-004|AC-REC-005|AC-REC-006|AC-REC-007)$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Выполнить все assigned automated VAL-R11-* через dispatcher; имена ниже TO_IMPLEMENT, это не свидетельство наличия текущих тестов."
        proves: ["AC-COMP-004", "AC-DATA-002", "AC-DATA-015", "AC-REC-002", "AC-REC-004", "AC-REC-005", "AC-REC-006", "AC-REC-007"]
        expected: "Все assigned supplementary entries PASS по полным исходным oracles и ожидаемым effects. Dispatcher подтверждает каждый target named subtest из registry; callbacks/branch/DB effects проверяют сами tests. Командный успех не заменяет построчный ledger."
        registry_ids: ["VAL-R11-DATA-002", "VAL-R11-DATA-015", "VAL-R11-REC-007", "VAL-R11-REC-002", "VAL-R11-REC-004", "VAL-R11-REC-005", "VAL-R11-REC-006", "VAL-R11-COMP-004"]
      - id: "VAL-9.1-003"
        type: "static"
        command: "Сопоставить ledger всех assigned VAL-R11-* с original_oracle_ac_r3 и expected; git diff --check -- docs/robot/position-book.md docs/robot/store.md internal/store/account_identity_migration_test.go internal/store/order_identity_store_test.go internal/store/order_store.go internal/trading_robot/executor/executor_test.go internal/trading_robot/position/account_identity_test.go internal/trading_robot/position/book_recovery_fallback_test.go internal/trading_robot/position/trade_apply_db_test.go internal/trading_robot/position/trade_recovery_db_test.go"
        preconditions: "Все assigned scenarios выполнены; есть before/after evidence каждого обязательного варианта, task diff отделён от baseline."
        proves: ["AC-COMP-004", "AC-DATA-002", "AC-DATA-015", "AC-REC-002", "AC-REC-004", "AC-REC-005", "AC-REC-006", "AC-REC-007", "CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Полные positive/negative oracles, правильный уровень теста, только owned paths; no SKIP/NOT_RUN, no unreviewed normative delta. DOC-003 у task-9.7 проверяется отдельной static процедурой registry; FVER статусы не меняются."
    done_when: ["Objective реализован в listed artifacts; атомарные production/tests/fixtures оставляют затронутые packages green.", "Все task validations и assigned supplementary VAL-R11 entries PASS; обязательных FAIL/SKIP/NOT_RUN/непокрытых variants нет.", "История baseline FAIL и попыток сохранена; git diff --check чист; нет DB/live/generation/commit side effects."]
  - id: "task-9.2"
    name: "Run факта отдельно от run открытия позиции"
    objective: "Сохранить подтверждённый run закрывающего order/trade по всей цепочке resolver→evidence→persist→recovery при неизменном position.run_id."
    description: "FIX-017; FIX-001; sources FVER-015,FVER-003. Не объединять known.RunID с p.RunID как равнозначные поля. Передавать provenance результата attribution в order evidence, trade persistence и orderRefForPosition, включая отсутствие known metadata. P.run=R1 сохраняется, подтверждённый fact.run=R2 сохраняется; nil не угадывается из current segment. Store parent owner guards сохраняются. Два ненулевых runs одного robot + foreign negative; direct Store, live order/trade и fresh recovery. §27.4 R22."
    artifact:
      - path: "docs/robot/position-book.md"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      - path: "docs/robot/store.md"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      - path: "internal/store/account_identity_integration_test.go"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      - path: "internal/store/order_identity_store_test.go"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      - path: "internal/trading_robot/position/account_identity_test.go"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      - path: "internal/trading_robot/position/book_recovery.go"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      - path: "internal/trading_robot/position/helpers_test.go"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      - path: "internal/trading_robot/position/order_apply.go"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      - path: "internal/trading_robot/position/trade_apply.go"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      - path: "internal/trading_robot/position/trade_recovery_db_test.go"
        action: "modify"
        responsibility: "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
    depends_on: ["task-9.1"]
    execution_preconditions: ["Phase-9 approved prerequisites и отдельное execution разрешение.", "Прочитать assigned original_oracle_ac_r3 целиком вместе с общими правилами AC r3 §3.4/3.5.", "High context: до начала оценить запас контекста; не сокращать validation ради завершения сессии."]
    skills_to_load: ["core/code-style", "core/testing", "domain/store", "domain/trading-position"]
    context_budget: "high"
    context_budget_reason: "Run provenance проходит три production consumers и имеет persisted negative controls."
    requirement_coverage: ["REQ-DATA-003", "REQ-DATA-004"]
    ac_coverage: ["AC-DATA-007"]
    constraint_coverage: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-007", "CON-DATA-009", "CON-DATA-010", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    supplementary_validation_refs: ["VAL-R11-DATA-007"]
    coverage_limits: "Assigned AC принимаются только по composed evidence всех targets, не по isolated layer. Остальные AC закрываются их owners и общим checkpoint. Runtime correction не закрывает FVER без нового 06."
    risks: ["Подмена source history, scope/owner bypass и скрытый второй apply запрещены.", "Новый механизм вне approved package требует impact C/D; pre-existing unrelated failures не исправляются попутно.", "User baseline сохраняется; необходимые minor tests/helpers синхронизируются по §3.4 до edits."]
    validation:
      - id: "VAL-9.2-001"
        type: "static"
        command: "Сохранить exact task artifact baseline, проверить assertion inventory и все targets assigned supplementary registry; до production edits запустить assigned VAL-R11 reproducer после добавления только regression fixture."
        preconditions: "Plan r11 APPROVED, отдельная команда execution; зависимости COMPLETE, checkpoints APPROVED; source hashes актуальны."
        proves: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-007", "CON-DATA-009", "CON-DATA-010", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Каждый assigned AC имеет исходный oracle r3, layer-specific target и semantic gap; reused tests достаточны только для доказанных outcomes. Для FVER-005/006/015 сначала реализован достигающий branch reproducer и сохранён наблюдаемый baseline FAIL до correction; если не воспроизводится — evidence и routing reviewer, не новый ослабленный expected."
      - id: "VAL-9.2-002"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^(AC-DATA-007)$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Выполнить все assigned automated VAL-R11-* через dispatcher; имена ниже TO_IMPLEMENT, это не свидетельство наличия текущих тестов."
        proves: ["AC-DATA-007"]
        expected: "Все assigned supplementary entries PASS по полным исходным oracles и ожидаемым effects. Dispatcher подтверждает каждый target named subtest из registry; callbacks/branch/DB effects проверяют сами tests. Командный успех не заменяет построчный ledger."
        registry_ids: ["VAL-R11-DATA-007"]
      - id: "VAL-9.2-004"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestSourceMarkerRegressionSuite$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS."
        proves: ["CON-TEST-002", "CON-DATA-013"]
        expected: "Текущие store ^TestT63 и полные position/executor suites PASS на свежей схеме. Новые tests будущих tasks ещё не обязаны существовать; уже добавленные core regressions этой task реально исполнены. Старые guarded transitions/source marker/decimal effects сохраняются."
      - id: "VAL-9.2-003"
        type: "static"
        command: "Сопоставить ledger всех assigned VAL-R11-* с original_oracle_ac_r3 и expected; git diff --check -- docs/robot/position-book.md docs/robot/store.md internal/store/account_identity_integration_test.go internal/store/order_identity_store_test.go internal/trading_robot/position/account_identity_test.go internal/trading_robot/position/book_recovery.go internal/trading_robot/position/helpers_test.go internal/trading_robot/position/order_apply.go internal/trading_robot/position/trade_apply.go internal/trading_robot/position/trade_recovery_db_test.go"
        preconditions: "Все assigned scenarios выполнены; есть before/after evidence каждого обязательного варианта, task diff отделён от baseline."
        proves: ["AC-DATA-007", "CON-ARCH-001", "CON-ARCH-002", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-007", "CON-DATA-009", "CON-DATA-010", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Полные positive/negative oracles, правильный уровень теста, только owned paths; no SKIP/NOT_RUN, no unreviewed normative delta. DOC-003 у task-9.7 проверяется отдельной static процедурой registry; FVER статусы не меняются."
    done_when: ["Objective реализован в listed artifacts; атомарные production/tests/fixtures оставляют затронутые packages green.", "Все task validations и assigned supplementary VAL-R11 entries PASS; обязательных FAIL/SKIP/NOT_RUN/непокрытых variants нет.", "История baseline FAIL и попыток сохранена; git diff --check чист; нет DB/live/generation/commit side effects."]
  - id: "task-9.3"
    name: "Completeness до readiness и derived effects"
    objective: "Провести каждый false→true reconciled через существующую проверку active inventory; проверить completeness до recalc writes и health/quality effects."
    description: "FIX-004; FIX-001; sources FVER-006,FVER-003. Все gate false→true используют markReconciledIfComplete/current active inventory: snapshot под segMu, SQL вне mutex, recheck перед effect, без обхода stream-loss reset. Terminal C no-op не открывает active A. CheckLegacyPosition перед derived recalc reads/writes, UpdatePositionMetrics, quality/health effects; refusal не infrastructure fatal. Independent B работает, closed unrelated unknown не блокирует чистую позицию. Новая readiness epoch policy не разрешена. §27.3 R22."
    artifact:
      - path: "docs/robot/position-book.md"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/executor/executor_test.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/position/book.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/position/book_reconciled_test.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/position/helpers_test.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/position/order_apply.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/position/order_apply_test.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/position/trade_apply.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/position/trade_apply_test.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/position/trade_recovery_db_test.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      - path: "internal/trading_robot/position/trade_recovery_test.go"
        action: "modify"
        responsibility: "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
    depends_on: ["task-9.2"]
    execution_preconditions: ["Phase-9 approved prerequisites и отдельное execution разрешение.", "Прочитать assigned original_oracle_ac_r3 целиком вместе с общими правилами AC r3 §3.4/3.5.", "High context: до начала оценить запас контекста; не сокращать validation ради завершения сессии."]
    skills_to_load: ["core/code-style", "core/testing", "domain/trading-position", "domain/trading-executor"]
    context_budget: "high"
    context_budget_reason: "Concurrent readiness и recalc effects требуют проверки всех callers и stream-reset interleaving."
    requirement_coverage: ["REQ-DATA-016", "REQ-ERR-002", "REQ-ERR-006", "REQ-INV-004", "REQ-REC-008", "REQ-REC-009"]
    ac_coverage: ["AC-ERR-014", "AC-ERR-015", "AC-REC-008"]
    constraint_coverage: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    supplementary_validation_refs: ["VAL-R11-REC-008", "VAL-R11-ERR-014", "VAL-R11-ERR-015"]
    coverage_limits: "Assigned AC принимаются только по composed evidence всех targets, не по isolated layer. Остальные AC закрываются их owners и общим checkpoint. Runtime correction не закрывает FVER без нового 06."
    risks: ["Подмена source history, scope/owner bypass и скрытый второй apply запрещены.", "Новый механизм вне approved package требует impact C/D; pre-existing unrelated failures не исправляются попутно.", "User baseline сохраняется; необходимые minor tests/helpers синхронизируются по §3.4 до edits."]
    validation:
      - id: "VAL-9.3-001"
        type: "static"
        command: "Сохранить exact task artifact baseline, проверить assertion inventory и все targets assigned supplementary registry; до production edits запустить assigned VAL-R11 reproducer после добавления только regression fixture."
        preconditions: "Plan r11 APPROVED, отдельная команда execution; зависимости COMPLETE, checkpoints APPROVED; source hashes актуальны."
        proves: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Каждый assigned AC имеет исходный oracle r3, layer-specific target и semantic gap; reused tests достаточны только для доказанных outcomes. Для FVER-005/006/015 сначала реализован достигающий branch reproducer и сохранён наблюдаемый baseline FAIL до correction; если не воспроизводится — evidence и routing reviewer, не новый ослабленный expected."
      - id: "VAL-9.3-002"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^(AC-ERR-014|AC-ERR-015|AC-REC-008)$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Выполнить все assigned automated VAL-R11-* через dispatcher; имена ниже TO_IMPLEMENT, это не свидетельство наличия текущих тестов."
        proves: ["AC-ERR-014", "AC-ERR-015", "AC-REC-008"]
        expected: "Все assigned supplementary entries PASS по полным исходным oracles и ожидаемым effects. Dispatcher подтверждает каждый target named subtest из registry; callbacks/branch/DB effects проверяют сами tests. Командный успех не заменяет построчный ledger."
        registry_ids: ["VAL-R11-REC-008", "VAL-R11-ERR-014", "VAL-R11-ERR-015"]
      - id: "VAL-9.3-004"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestSourceMarkerRegressionSuite$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS."
        proves: ["CON-TEST-002", "CON-DATA-013"]
        expected: "Текущие store ^TestT63 и полные position/executor suites PASS на свежей схеме. Новые tests будущих tasks ещё не обязаны существовать; уже добавленные core regressions этой task реально исполнены. Старые guarded transitions/source marker/decimal effects сохраняются."
      - id: "VAL-9.3-003"
        type: "static"
        command: "Сопоставить ledger всех assigned VAL-R11-* с original_oracle_ac_r3 и expected; git diff --check -- docs/robot/position-book.md internal/trading_robot/executor/executor_test.go internal/trading_robot/position/book.go internal/trading_robot/position/book_reconciled_test.go internal/trading_robot/position/helpers_test.go internal/trading_robot/position/order_apply.go internal/trading_robot/position/order_apply_test.go internal/trading_robot/position/trade_apply.go internal/trading_robot/position/trade_apply_test.go internal/trading_robot/position/trade_recovery_db_test.go internal/trading_robot/position/trade_recovery_test.go"
        preconditions: "Все assigned scenarios выполнены; есть before/after evidence каждого обязательного варианта, task diff отделён от baseline."
        proves: ["AC-ERR-014", "AC-ERR-015", "AC-REC-008", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Полные positive/negative oracles, правильный уровень теста, только owned paths; no SKIP/NOT_RUN, no unreviewed normative delta. DOC-003 у task-9.7 проверяется отдельной static процедурой registry; FVER статусы не меняются."
    done_when: ["Objective реализован в listed artifacts; атомарные production/tests/fixtures оставляют затронутые packages green.", "Все task validations и assigned supplementary VAL-R11 entries PASS; обязательных FAIL/SKIP/NOT_RUN/непокрытых variants нет.", "История baseline FAIL и попыток сохранена; git diff --check чист; нет DB/live/generation/commit side effects."]
  - id: "task-9.4"
    name: "Полная attribution и scope матрица production handlers"
    objective: "Дополнить реальные order/trade/executor/stream fixtures: конфликтующие и пустые данные не создают segment/alias/fill/gate/RPC, совместимый replay не повторяет effect."
    description: "FIX-002; FIX-001; sources FVER-004,FVER-003,FVER-014. Только fixtures/helpers/tests в уже принятой области, §3.4. Реальные production apply/resolver/adapter/executor вызываются до assertions map/gate/RPC; typed identity conflicts и canonical replay проверяются в live/recovery, early/existing segment. Production правила attribution не переписываются под тест. Если обнаружен иной runtime defect — отдельный impact, не автоматическое расширение пяти production paths."
    artifact:
      - path: "internal/di/robot_process_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/store/order_identity_store_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/executor/executor_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/order_stream/real_order_streaming_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/order_stream/real_trade_streaming_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/position/account_identity_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/position/book_recovery_fallback_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/position/facade_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/position/helpers_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/position/order_apply_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/position/trade_apply_db_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/position/trade_apply_e2e_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/position/trade_apply_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
      - path: "internal/trading_robot/position/trade_recovery_test.go"
        action: "modify"
        responsibility: "полные positive/negative live/recovery attribution/scope/replay fixtures"
    depends_on: ["task-9.3"]
    execution_preconditions: ["Phase-9 approved prerequisites и отдельное execution разрешение.", "Прочитать assigned original_oracle_ac_r3 целиком вместе с общими правилами AC r3 §3.4/3.5.", "High context: до начала оценить запас контекста; не сокращать validation ради завершения сессии."]
    skills_to_load: ["core/code-style", "core/testing", "domain/trading-position", "domain/order-management", "domain/trading-executor"]
    context_budget: "high"
    context_budget_reason: "Одна attribution matrix пересекает live/recovery, early/existing segment и transport account boundary."
    requirement_coverage: ["REQ-COMP-003", "REQ-CONC-004", "REQ-CONF-004", "REQ-DATA-002", "REQ-DATA-012", "REQ-DATA-016", "REQ-ERR-002", "REQ-ERR-003", "REQ-FUNC-009", "REQ-FUNC-011", "REQ-FUNC-012", "REQ-INV-001", "REQ-INV-003", "REQ-INV-004", "REQ-NFR-001", "REQ-REC-001", "REQ-REC-008", "REQ-REC-009", "REQ-SEC-001", "REQ-SEC-002"]
    ac_coverage: ["AC-DATA-013", "AC-DATA-014", "AC-EDGE-005", "AC-ERR-006", "AC-ERR-007", "AC-ERR-008", "AC-HAPPY-003", "AC-HAPPY-004", "AC-REC-003", "AC-SEC-001", "AC-SEC-002", "AC-SEC-005", "AC-SEC-006"]
    constraint_coverage: ["CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    supplementary_validation_refs: ["VAL-R11-HAPPY-003", "VAL-R11-HAPPY-004", "VAL-R11-DATA-013", "VAL-R11-DATA-014", "VAL-R11-EDGE-005", "VAL-R11-REC-003", "VAL-R11-ERR-006", "VAL-R11-ERR-007", "VAL-R11-ERR-008", "VAL-R11-SEC-001", "VAL-R11-SEC-002", "VAL-R11-SEC-005", "VAL-R11-SEC-006"]
    coverage_limits: "Assigned AC принимаются только по composed evidence всех targets, не по isolated layer. Остальные AC закрываются их owners и общим checkpoint. Runtime correction не закрывает FVER без нового 06."
    risks: ["Подмена source history, scope/owner bypass и скрытый второй apply запрещены.", "Новый механизм вне approved package требует impact C/D; pre-existing unrelated failures не исправляются попутно.", "User baseline сохраняется; необходимые minor tests/helpers синхронизируются по §3.4 до edits."]
    validation:
      - id: "VAL-9.4-001"
        type: "static"
        command: "Сохранить exact task artifact baseline, проверить assertion inventory и все targets assigned supplementary registry; до production edits запустить assigned VAL-R11 reproducer после добавления только regression fixture."
        preconditions: "Plan r11 APPROVED, отдельная команда execution; зависимости COMPLETE, checkpoints APPROVED; source hashes актуальны."
        proves: ["CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Нет неподтверждённого reused PASS, делегирования другой precondition, новых normative решений или конфликтов с user work; все named targets fixtures реализуемы в listed paths."
      - id: "VAL-9.4-002"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^(AC-DATA-013|AC-DATA-014|AC-EDGE-005|AC-ERR-006|AC-ERR-007|AC-ERR-008|AC-HAPPY-003|AC-HAPPY-004|AC-REC-003|AC-SEC-001|AC-SEC-002|AC-SEC-005|AC-SEC-006)$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Выполнить все assigned automated VAL-R11-* через dispatcher; имена ниже TO_IMPLEMENT, это не свидетельство наличия текущих тестов."
        proves: ["AC-DATA-013", "AC-DATA-014", "AC-EDGE-005", "AC-ERR-006", "AC-ERR-007", "AC-ERR-008", "AC-HAPPY-003", "AC-HAPPY-004", "AC-REC-003", "AC-SEC-001", "AC-SEC-002", "AC-SEC-005", "AC-SEC-006"]
        expected: "Все assigned supplementary entries PASS по полным исходным oracles и ожидаемым effects. Dispatcher подтверждает каждый target named subtest из registry; callbacks/branch/DB effects проверяют сами tests. Командный успех не заменяет построчный ledger."
        registry_ids: ["VAL-R11-HAPPY-003", "VAL-R11-HAPPY-004", "VAL-R11-DATA-013", "VAL-R11-DATA-014", "VAL-R11-EDGE-005", "VAL-R11-REC-003", "VAL-R11-ERR-006", "VAL-R11-ERR-007", "VAL-R11-ERR-008", "VAL-R11-SEC-001", "VAL-R11-SEC-002", "VAL-R11-SEC-005", "VAL-R11-SEC-006"]
      - id: "VAL-9.4-003"
        type: "static"
        command: "Сопоставить ledger всех assigned VAL-R11-* с original_oracle_ac_r3 и expected; git diff --check -- internal/di/robot_process_test.go internal/store/order_identity_store_test.go internal/trading_robot/executor/executor_test.go internal/trading_robot/order_stream/real_order_streaming_test.go internal/trading_robot/order_stream/real_trade_streaming_test.go internal/trading_robot/position/account_identity_test.go internal/trading_robot/position/book_recovery_fallback_test.go internal/trading_robot/position/facade_test.go internal/trading_robot/position/helpers_test.go internal/trading_robot/position/order_apply_test.go internal/trading_robot/position/trade_apply_db_test.go internal/trading_robot/position/trade_apply_e2e_test.go internal/trading_robot/position/trade_apply_test.go internal/trading_robot/position/trade_recovery_test.go"
        preconditions: "Все assigned scenarios выполнены; есть before/after evidence каждого обязательного варианта, task diff отделён от baseline."
        proves: ["AC-DATA-013", "AC-DATA-014", "AC-EDGE-005", "AC-ERR-006", "AC-ERR-007", "AC-ERR-008", "AC-HAPPY-003", "AC-HAPPY-004", "AC-REC-003", "AC-SEC-001", "AC-SEC-002", "AC-SEC-005", "AC-SEC-006", "CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Полные positive/negative oracles, правильный уровень теста, только owned paths; no SKIP/NOT_RUN, no unreviewed normative delta. DOC-003 у task-9.7 проверяется отдельной static процедурой registry; FVER статусы не меняются."
    done_when: ["Objective реализован в listed artifacts; атомарные production/tests/fixtures оставляют затронутые packages green.", "Все task validations и assigned supplementary VAL-R11 entries PASS; обязательных FAIL/SKIP/NOT_RUN/непокрытых variants нет.", "История baseline FAIL и попыток сохранена; git diff --check чист; нет DB/live/generation/commit side effects."]
  - id: "task-9.5"
    name: "Persisted contracts и детерминированная конкуренция"
    objective: "Дополнить fixtures store/migration/WithTx/delete/ownership и управляемые SQL interleavings, сохранив независимые before/after snapshots каждого исходного варианта."
    description: "FIX-001; sources FVER-003,FVER-014. Только fixtures/helpers/tests, §3.4. Store inventory ограничен действительно поддержанными API/WithTx. Прямой SQL — только в созданной тестом disposable DB; negative controls меняют одно поле и независимым reader проверяют отсутствие partial effects. DB locks/barriers обеспечивают реальные interleavings и оба winner orders; source conservation и rollback обязательны. Повторить независимые positive controls, не подменять миграцию поиском SQL строки."
    artifact:
      - path: "internal/store/account_identity_integration_test.go"
        action: "modify"
        responsibility: "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures; детерминированные DB locks/barriers и independent reader для обоих winner orders"
      - path: "internal/store/account_identity_migration_test.go"
        action: "modify"
        responsibility: "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures; детерминированные DB locks/barriers и independent reader для обоих winner orders"
      - path: "internal/store/order_identity_store_test.go"
        action: "modify"
        responsibility: "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures; детерминированные DB locks/barriers и independent reader для обоих winner orders"
      - path: "internal/store/position_store_closing_test.go"
        action: "modify"
        responsibility: "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
      - path: "internal/store/position_store_opening_test.go"
        action: "modify"
        responsibility: "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
      - path: "internal/store/robot_infra_store_test.go"
        action: "modify"
        responsibility: "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
      - path: "internal/trading_robot/run_manager_integration_test.go"
        action: "modify"
        responsibility: "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
      - path: "internal/trading_robot/supervisor/runner_test.go"
        action: "modify"
        responsibility: "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
    depends_on: ["task-9.4"]
    execution_preconditions: ["Phase-9 approved prerequisites и отдельное execution разрешение.", "Прочитать assigned original_oracle_ac_r3 целиком вместе с общими правилами AC r3 §3.4/3.5.", "High context: до начала оценить запас контекста; не сокращать validation ради завершения сессии."]
    skills_to_load: ["core/code-style", "core/testing", "domain/store", "domain/robot-supervisor"]
    context_budget: "high"
    context_budget_reason: "PostgreSQL constraints/transactions и детерминированные race fixtures требуют независимых connections и conservation."
    requirement_coverage: ["REQ-COMP-001", "REQ-COMP-002", "REQ-CONC-001", "REQ-CONC-002", "REQ-CONC-003", "REQ-CONC-004", "REQ-CONC-005", "REQ-CONC-006", "REQ-CONF-001", "REQ-CONF-002", "REQ-CONF-004", "REQ-DATA-001", "REQ-DATA-002", "REQ-DATA-003", "REQ-DATA-004", "REQ-DATA-005", "REQ-DATA-006", "REQ-DATA-008", "REQ-DATA-009", "REQ-DATA-011", "REQ-DATA-012", "REQ-DATA-014", "REQ-DATA-015", "REQ-DATA-016", "REQ-ERR-002", "REQ-ERR-003", "REQ-ERR-006", "REQ-FUNC-006", "REQ-FUNC-008", "REQ-FUNC-010", "REQ-INV-001", "REQ-INV-002", "REQ-INV-003", "REQ-INV-004", "REQ-INV-005", "REQ-REC-009", "REQ-SEC-002", "REQ-STATE-001", "REQ-STATE-003", "REQ-STATE-004"]
    ac_coverage: ["AC-COMP-003", "AC-CONC-001", "AC-CONC-002", "AC-CONC-003", "AC-CONC-004", "AC-CONC-005", "AC-CONC-006", "AC-CONC-007", "AC-CONC-008", "AC-CONC-009", "AC-CONC-010", "AC-DATA-001", "AC-DATA-004", "AC-DATA-005", "AC-DATA-006", "AC-DATA-008", "AC-DATA-009", "AC-DATA-010", "AC-DATA-011", "AC-DATA-012", "AC-DATA-016", "AC-EDGE-007", "AC-SEC-003", "AC-SEC-004", "AC-STATE-005", "AC-STATE-006"]
    constraint_coverage: ["CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-DOC-001", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-LIFE-002", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    supplementary_validation_refs: ["VAL-R11-STATE-005", "VAL-R11-STATE-006", "VAL-R11-DATA-001", "VAL-R11-DATA-004", "VAL-R11-DATA-005", "VAL-R11-DATA-006", "VAL-R11-DATA-008", "VAL-R11-DATA-009", "VAL-R11-DATA-010", "VAL-R11-DATA-011", "VAL-R11-DATA-012", "VAL-R11-DATA-016", "VAL-R11-EDGE-007", "VAL-R11-CONC-001", "VAL-R11-CONC-002", "VAL-R11-CONC-003", "VAL-R11-CONC-004", "VAL-R11-CONC-005", "VAL-R11-CONC-006", "VAL-R11-CONC-007", "VAL-R11-CONC-008", "VAL-R11-CONC-009", "VAL-R11-CONC-010", "VAL-R11-COMP-003", "VAL-R11-SEC-003", "VAL-R11-SEC-004"]
    coverage_limits: "Assigned AC принимаются только по composed evidence всех targets, не по isolated layer. Остальные AC закрываются их owners и общим checkpoint. Runtime correction не закрывает FVER без нового 06."
    risks: ["Подмена source history, scope/owner bypass и скрытый второй apply запрещены.", "Новый механизм вне approved package требует impact C/D; pre-existing unrelated failures не исправляются попутно.", "User baseline сохраняется; необходимые minor tests/helpers синхронизируются по §3.4 до edits."]
    validation:
      - id: "VAL-9.5-001"
        type: "static"
        command: "Сохранить exact task artifact baseline, проверить assertion inventory и все targets assigned supplementary registry; до production edits запустить assigned VAL-R11 reproducer после добавления только regression fixture."
        preconditions: "Plan r11 APPROVED, отдельная команда execution; зависимости COMPLETE, checkpoints APPROVED; source hashes актуальны."
        proves: ["CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-DOC-001", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-LIFE-002", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Нет неподтверждённого reused PASS, делегирования другой precondition, новых normative решений или конфликтов с user work; все named targets fixtures реализуемы в listed paths."
      - id: "VAL-9.5-002"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^(AC-COMP-003|AC-CONC-001|AC-CONC-002|AC-CONC-003|AC-CONC-004|AC-CONC-005|AC-CONC-006|AC-CONC-007|AC-CONC-008|AC-CONC-009|AC-CONC-010|AC-DATA-001|AC-DATA-004|AC-DATA-005|AC-DATA-006|AC-DATA-008|AC-DATA-009|AC-DATA-010|AC-DATA-011|AC-DATA-012|AC-DATA-016|AC-EDGE-007|AC-SEC-003|AC-SEC-004|AC-STATE-005|AC-STATE-006)$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Выполнить все assigned automated VAL-R11-* через dispatcher; имена ниже TO_IMPLEMENT, это не свидетельство наличия текущих тестов."
        proves: ["AC-COMP-003", "AC-CONC-001", "AC-CONC-002", "AC-CONC-003", "AC-CONC-004", "AC-CONC-005", "AC-CONC-006", "AC-CONC-007", "AC-CONC-008", "AC-CONC-009", "AC-CONC-010", "AC-DATA-001", "AC-DATA-004", "AC-DATA-005", "AC-DATA-006", "AC-DATA-008", "AC-DATA-009", "AC-DATA-010", "AC-DATA-011", "AC-DATA-012", "AC-DATA-016", "AC-EDGE-007", "AC-SEC-003", "AC-SEC-004", "AC-STATE-005", "AC-STATE-006"]
        expected: "Все assigned supplementary entries PASS по полным исходным oracles и ожидаемым effects. Dispatcher подтверждает каждый target named subtest из registry; callbacks/branch/DB effects проверяют сами tests. Командный успех не заменяет построчный ledger."
        registry_ids: ["VAL-R11-STATE-005", "VAL-R11-STATE-006", "VAL-R11-DATA-001", "VAL-R11-DATA-004", "VAL-R11-DATA-005", "VAL-R11-DATA-006", "VAL-R11-DATA-008", "VAL-R11-DATA-009", "VAL-R11-DATA-010", "VAL-R11-DATA-011", "VAL-R11-DATA-012", "VAL-R11-DATA-016", "VAL-R11-EDGE-007", "VAL-R11-CONC-001", "VAL-R11-CONC-002", "VAL-R11-CONC-003", "VAL-R11-CONC-004", "VAL-R11-CONC-005", "VAL-R11-CONC-006", "VAL-R11-CONC-007", "VAL-R11-CONC-008", "VAL-R11-CONC-009", "VAL-R11-CONC-010", "VAL-R11-COMP-003", "VAL-R11-SEC-003", "VAL-R11-SEC-004"]
      - id: "VAL-9.5-003"
        type: "static"
        command: "Сопоставить ledger всех assigned VAL-R11-* с original_oracle_ac_r3 и expected; git diff --check -- internal/store/account_identity_integration_test.go internal/store/account_identity_migration_test.go internal/store/order_identity_store_test.go internal/store/position_store_closing_test.go internal/store/position_store_opening_test.go internal/store/robot_infra_store_test.go internal/trading_robot/run_manager_integration_test.go internal/trading_robot/supervisor/runner_test.go"
        preconditions: "Все assigned scenarios выполнены; есть before/after evidence каждого обязательного варианта, task diff отделён от baseline."
        proves: ["AC-COMP-003", "AC-CONC-001", "AC-CONC-002", "AC-CONC-003", "AC-CONC-004", "AC-CONC-005", "AC-CONC-006", "AC-CONC-007", "AC-CONC-008", "AC-CONC-009", "AC-CONC-010", "AC-DATA-001", "AC-DATA-004", "AC-DATA-005", "AC-DATA-006", "AC-DATA-008", "AC-DATA-009", "AC-DATA-010", "AC-DATA-011", "AC-DATA-012", "AC-DATA-016", "AC-EDGE-007", "AC-SEC-003", "AC-SEC-004", "AC-STATE-005", "AC-STATE-006", "CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-DOC-001", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-LIFE-002", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Полные positive/negative oracles, правильный уровень теста, только owned paths; no SKIP/NOT_RUN, no unreviewed normative delta. DOC-003 у task-9.7 проверяется отдельной static процедурой registry; FVER статусы не меняются."
    done_when: ["Objective реализован в listed artifacts; атомарные production/tests/fixtures оставляют затронутые packages green.", "Все task validations и assigned supplementary VAL-R11 entries PASS; обязательных FAIL/SKIP/NOT_RUN/непокрытых variants нет.", "История baseline FAIL и попыток сохранена; git diff --check чист; нет DB/live/generation/commit side effects."]
  - id: "task-9.6"
    name: "Bootstrap snapshot, ошибки и lifecycle регистрации"
    objective: "Дополнить Load/Validate/Apply/Start fixtures с реальным сохранённым состоянием, безопасными diagnostics и наблюдаемым cleanup; штатный foreign skip сохраняется."
    description: "FIX-001; sources FVER-003,FVER-014. Только fixtures/helpers/tests, §3.4. Использовать production Load/Validate/Apply и общий builder с fake external boundaries; source snapshot mutation/barriers и persisted lifecycle history. Foreign valid YAML штатно skip; nil/missing/strategy-only account error без побочных effects. Новый source после исправления ошибки загружается полностью, cleanup и producer start считаются независимо. Не вводить t-61 config_missing policy."
    artifact:
      - path: "cmd/trading_robot/main_test.go"
        action: "modify"
        responsibility: "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
      - path: "internal/di/account_identity_integration_test.go"
        action: "modify"
        responsibility: "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
      - path: "internal/di/robot_process_test.go"
        action: "modify"
        responsibility: "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
      - path: "internal/trading_robot/robot_config_set_test.go"
        action: "modify"
        responsibility: "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
      - path: "internal/trading_robot/robot_lifecycle_test.go"
        action: "modify"
        responsibility: "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
      - path: "internal/trading_robot/robot_service_test.go"
        action: "modify"
        responsibility: "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
    depends_on: ["task-9.4"]
    execution_preconditions: ["Phase-9 approved prerequisites и отдельное execution разрешение.", "Прочитать assigned original_oracle_ac_r3 целиком вместе с общими правилами AC r3 §3.4/3.5.", "High context: до начала оценить запас контекста; не сокращать validation ради завершения сессии."]
    skills_to_load: ["core/code-style", "core/testing", "domain/robot-supervisor", "core/logger"]
    context_budget: "high"
    context_budget_reason: "Startup fixtures объединяют immutable snapshot, persisted lifecycle, cleanup и producer sequencing."
    requirement_coverage: ["REQ-COMP-003", "REQ-CONF-001", "REQ-CONF-002", "REQ-CONF-003", "REQ-CONF-004", "REQ-DATA-002", "REQ-ERR-001", "REQ-ERR-005", "REQ-FUNC-001", "REQ-FUNC-002", "REQ-FUNC-003", "REQ-FUNC-004", "REQ-FUNC-005", "REQ-FUNC-006", "REQ-INV-001", "REQ-INV-002", "REQ-OBS-003", "REQ-SEC-002", "REQ-STATE-001", "REQ-STATE-005"]
    ac_coverage: ["AC-CONF-001", "AC-CONF-002", "AC-CONF-003", "AC-CONF-005", "AC-EDGE-001", "AC-EDGE-002", "AC-ERR-001", "AC-ERR-002", "AC-ERR-003", "AC-ERR-004", "AC-ERR-013", "AC-HAPPY-002", "AC-OBS-004", "AC-STATE-001", "AC-STATE-002"]
    constraint_coverage: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    supplementary_validation_refs: ["VAL-R11-HAPPY-002", "VAL-R11-STATE-001", "VAL-R11-STATE-002", "VAL-R11-EDGE-001", "VAL-R11-EDGE-002", "VAL-R11-ERR-001", "VAL-R11-ERR-002", "VAL-R11-ERR-003", "VAL-R11-ERR-004", "VAL-R11-ERR-013", "VAL-R11-CONF-001", "VAL-R11-CONF-002", "VAL-R11-CONF-003", "VAL-R11-CONF-005", "VAL-R11-OBS-004"]
    coverage_limits: "Assigned AC принимаются только по composed evidence всех targets, не по isolated layer. Остальные AC закрываются их owners и общим checkpoint. Runtime correction не закрывает FVER без нового 06."
    risks: ["Подмена source history, scope/owner bypass и скрытый второй apply запрещены.", "Новый механизм вне approved package требует impact C/D; pre-existing unrelated failures не исправляются попутно.", "User baseline сохраняется; необходимые minor tests/helpers синхронизируются по §3.4 до edits."]
    validation:
      - id: "VAL-9.6-001"
        type: "static"
        command: "Сохранить exact task artifact baseline, проверить assertion inventory и все targets assigned supplementary registry; до production edits запустить assigned VAL-R11 reproducer после добавления только regression fixture."
        preconditions: "Plan r11 APPROVED, отдельная команда execution; зависимости COMPLETE, checkpoints APPROVED; source hashes актуальны."
        proves: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Нет неподтверждённого reused PASS, делегирования другой precondition, новых normative решений или конфликтов с user work; все named targets fixtures реализуемы в listed paths."
      - id: "VAL-9.6-002"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^(AC-CONF-001|AC-CONF-002|AC-CONF-003|AC-CONF-005|AC-EDGE-001|AC-EDGE-002|AC-ERR-001|AC-ERR-002|AC-ERR-003|AC-ERR-004|AC-ERR-013|AC-HAPPY-002|AC-OBS-004|AC-STATE-001|AC-STATE-002)$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Выполнить все assigned automated VAL-R11-* через dispatcher; имена ниже TO_IMPLEMENT, это не свидетельство наличия текущих тестов."
        proves: ["AC-CONF-001", "AC-CONF-002", "AC-CONF-003", "AC-CONF-005", "AC-EDGE-001", "AC-EDGE-002", "AC-ERR-001", "AC-ERR-002", "AC-ERR-003", "AC-ERR-004", "AC-ERR-013", "AC-HAPPY-002", "AC-OBS-004", "AC-STATE-001", "AC-STATE-002"]
        expected: "Все assigned supplementary entries PASS по полным исходным oracles и ожидаемым effects. Dispatcher подтверждает каждый target named subtest из registry; callbacks/branch/DB effects проверяют сами tests. Командный успех не заменяет построчный ledger."
        registry_ids: ["VAL-R11-HAPPY-002", "VAL-R11-STATE-001", "VAL-R11-STATE-002", "VAL-R11-EDGE-001", "VAL-R11-EDGE-002", "VAL-R11-ERR-001", "VAL-R11-ERR-002", "VAL-R11-ERR-003", "VAL-R11-ERR-004", "VAL-R11-ERR-013", "VAL-R11-CONF-001", "VAL-R11-CONF-002", "VAL-R11-CONF-003", "VAL-R11-CONF-005", "VAL-R11-OBS-004"]
      - id: "VAL-9.6-003"
        type: "static"
        command: "Сопоставить ledger всех assigned VAL-R11-* с original_oracle_ac_r3 и expected; git diff --check -- cmd/trading_robot/main_test.go internal/di/account_identity_integration_test.go internal/di/robot_process_test.go internal/trading_robot/robot_config_set_test.go internal/trading_robot/robot_lifecycle_test.go internal/trading_robot/robot_service_test.go"
        preconditions: "Все assigned scenarios выполнены; есть before/after evidence каждого обязательного варианта, task diff отделён от baseline."
        proves: ["AC-CONF-001", "AC-CONF-002", "AC-CONF-003", "AC-CONF-005", "AC-EDGE-001", "AC-EDGE-002", "AC-ERR-001", "AC-ERR-002", "AC-ERR-003", "AC-ERR-004", "AC-ERR-013", "AC-HAPPY-002", "AC-OBS-004", "AC-STATE-001", "AC-STATE-002", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Полные positive/negative oracles, правильный уровень теста, только owned paths; no SKIP/NOT_RUN, no unreviewed normative delta. DOC-003 у task-9.7 проверяется отдельной static процедурой registry; FVER статусы не меняются."
    done_when: ["Objective реализован в listed artifacts; атомарные production/tests/fixtures оставляют затронутые packages green.", "Все task validations и assigned supplementary VAL-R11 entries PASS; обязательных FAIL/SKIP/NOT_RUN/непокрытых variants нет.", "История baseline FAIL и попыток сохранена; git diff --check чист; нет DB/live/generation/commit side effects."]
  - id: "task-9.7"
    name: "Retry, остановка и restart двух process assemblies"
    objective: "Доказать failure→retry/cancel/stop→worker completion и независимый полный A/B trading/restart flow через общий production builder, включая метрики и offline restore."
    description: "FIX-001; sources FVER-003,FVER-014. Private per-book wait dependency внутри book.go/trade_apply.go, production timer/context default и существующий retry budget; нет нового public setter/global mutable hook. Исчерпание настоящего persistence retry вызывает настоящий fatal callback→root cancel→worker completion, тест сам StopCancel вместо failure не вызывает. Две production assemblies с fake broker/feeds проходят config→command→response/events→facts/runs/leases→stop/join→fresh build/recovery; scoped gauges и recorder lifecycle проверяются реальными events. Настоящий backup/restore заканчивается runtime reads restored identity. Docs сохраняют r4 verdict до независимой приёмки."
    artifact:
      - path: "cmd/trading_robot/main_test.go"
        action: "modify"
        responsibility: "две process assemblies/restart, offline restore runtime reads, monitoring lifecycle"
      - path: "docs/robot/account-identity-rollout.md"
        action: "modify"
        responsibility: "точные contracts/evidence docs, actual readiness limitations без self-acceptance"
      - path: "docs/robot/position-book.md"
        action: "modify"
        responsibility: "точные contracts/evidence docs, actual readiness limitations без self-acceptance"
      - path: "docs/robot/store.md"
        action: "modify"
        responsibility: "точные contracts/evidence docs, actual readiness limitations без self-acceptance"
      - path: "internal/di/account_identity_integration_test.go"
        action: "modify"
        responsibility: "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup; две process assemblies/restart, offline restore runtime reads, monitoring lifecycle"
      - path: "internal/di/robot_process_test.go"
        action: "modify"
        responsibility: "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup; две process assemblies/restart, offline restore runtime reads, monitoring lifecycle"
      - path: "internal/monitoring/metrics_test.go"
        action: "modify"
        responsibility: "две process assemblies/restart, offline restore runtime reads, monitoring lifecycle"
      - path: "internal/trading_robot/position/async_worker_integration_test.go"
        action: "modify"
        responsibility: "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
      - path: "internal/trading_robot/position/book.go"
        action: "modify"
        responsibility: "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
      - path: "internal/trading_robot/position/facade_test.go"
        action: "modify"
        responsibility: "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
      - path: "internal/trading_robot/position/helpers_test.go"
        action: "modify"
        responsibility: "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
      - path: "internal/trading_robot/position/trade_apply.go"
        action: "modify"
        responsibility: "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
      - path: "internal/trading_robot/position/trade_apply_test.go"
        action: "modify"
        responsibility: "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
    depends_on: ["task-9.3", "task-9.5", "task-9.6"]
    execution_preconditions: ["Phase-9 approved prerequisites и отдельное execution разрешение.", "Прочитать assigned original_oracle_ac_r3 целиком вместе с общими правилами AC r3 §3.4/3.5.", "High context: до начала оценить запас контекста; не сокращать validation ради завершения сессии."]
    skills_to_load: ["core/code-style", "core/testing", "domain/trading-position", "domain/async-bus", "domain/robot-supervisor", "domain/robot-metrics"]
    context_budget: "high"
    context_budget_reason: "Failure-driven stop, worker join и fresh A/B process restart требуют согласованных component fixtures и metrics."
    requirement_coverage: ["REQ-COMP-001", "REQ-COMP-003", "REQ-COMP-004", "REQ-DATA-009", "REQ-DOC-001", "REQ-DOC-003", "REQ-ERR-004", "REQ-ERR-005", "REQ-FUNC-008", "REQ-INV-001", "REQ-OBS-001", "REQ-OBS-002", "REQ-OBS-004", "REQ-REC-001"]
    ac_coverage: ["AC-COMP-001", "AC-COMP-005", "AC-DOC-003", "AC-ERR-009", "AC-ERR-010", "AC-ERR-011", "AC-ERR-012", "AC-OBS-001", "AC-OBS-002", "AC-OBS-005"]
    constraint_coverage: ["CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-006", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-DOC-001", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OBS-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    supplementary_validation_refs: ["VAL-R11-ERR-009", "VAL-R11-ERR-010", "VAL-R11-ERR-011", "VAL-R11-ERR-012", "VAL-R11-OBS-001", "VAL-R11-OBS-002", "VAL-R11-OBS-005", "VAL-R11-COMP-001", "VAL-R11-COMP-005", "VAL-R11-DOC-003"]
    coverage_limits: "Assigned AC принимаются только по composed evidence всех targets, не по isolated layer. Остальные AC закрываются их owners и общим checkpoint. Runtime correction не закрывает FVER без нового 06."
    risks: ["Подмена source history, scope/owner bypass и скрытый второй apply запрещены.", "Новый механизм вне approved package требует impact C/D; pre-existing unrelated failures не исправляются попутно.", "User baseline сохраняется; необходимые minor tests/helpers синхронизируются по §3.4 до edits."]
    validation:
      - id: "VAL-9.7-001"
        type: "static"
        command: "Сохранить exact task artifact baseline, проверить assertion inventory и все targets assigned supplementary registry; до production edits запустить assigned VAL-R11 reproducer после добавления только regression fixture."
        preconditions: "Plan r11 APPROVED, отдельная команда execution; зависимости COMPLETE, checkpoints APPROVED; source hashes актуальны."
        proves: ["CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-006", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-DOC-001", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OBS-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Нет неподтверждённого reused PASS, делегирования другой precondition, новых normative решений или конфликтов с user work; все named targets fixtures реализуемы в listed paths."
      - id: "VAL-9.7-002"
        type: "component+store-integration"
        command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^(AC-COMP-001|AC-COMP-005|AC-ERR-009|AC-ERR-010|AC-ERR-011|AC-ERR-012|AC-OBS-001|AC-OBS-002|AC-OBS-005)$'"
        preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Выполнить все assigned automated VAL-R11-* через dispatcher; имена ниже TO_IMPLEMENT, это не свидетельство наличия текущих тестов."
        proves: ["AC-COMP-001", "AC-COMP-005", "AC-DOC-003", "AC-ERR-009", "AC-ERR-010", "AC-ERR-011", "AC-ERR-012", "AC-OBS-001", "AC-OBS-002", "AC-OBS-005"]
        expected: "Все assigned supplementary entries PASS по полным исходным oracles и ожидаемым effects. Dispatcher подтверждает каждый target named subtest из registry; callbacks/branch/DB effects проверяют сами tests. Командный успех не заменяет построчный ledger."
        registry_ids: ["VAL-R11-ERR-009", "VAL-R11-ERR-010", "VAL-R11-ERR-011", "VAL-R11-ERR-012", "VAL-R11-OBS-001", "VAL-R11-OBS-002", "VAL-R11-OBS-005", "VAL-R11-COMP-001", "VAL-R11-COMP-005"]
      - id: "VAL-9.7-004"
        type: "static"
        command: "Выполнить VAL-R11-DOC-003: сверка трёх editable docs и read-only consistency inventory; сохранить текущий verdict r4 до независимого 06."
        preconditions: "Runtime/fixture delta phase-9 известна; нормативные документы unchanged."
        proves: ["AC-DOC-003", "CON-SCOPE-001"]
        expected: "Нет global trade-id uniqueness, raw-ID attribution, ложных restore/readiness guarantees или утверждения о закрытии FVER; нормативные цели отделены от evidence."
      - id: "VAL-9.7-003"
        type: "static"
        command: "Сопоставить ledger всех assigned VAL-R11-* с original_oracle_ac_r3 и expected; git diff --check -- cmd/trading_robot/main_test.go docs/robot/account-identity-rollout.md docs/robot/position-book.md docs/robot/store.md internal/di/account_identity_integration_test.go internal/di/robot_process_test.go internal/monitoring/metrics_test.go internal/trading_robot/position/async_worker_integration_test.go internal/trading_robot/position/book.go internal/trading_robot/position/facade_test.go internal/trading_robot/position/helpers_test.go internal/trading_robot/position/trade_apply.go internal/trading_robot/position/trade_apply_test.go"
        preconditions: "Все assigned scenarios выполнены; есть before/after evidence каждого обязательного варианта, task diff отделён от baseline."
        proves: ["AC-COMP-001", "AC-COMP-005", "AC-DOC-003", "AC-ERR-009", "AC-ERR-010", "AC-ERR-011", "AC-ERR-012", "AC-OBS-001", "AC-OBS-002", "AC-OBS-005", "CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-006", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-DOC-001", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OBS-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
        expected: "Полные positive/negative oracles, правильный уровень теста, только owned paths; no SKIP/NOT_RUN, no unreviewed normative delta. DOC-003 у task-9.7 проверяется отдельной static процедурой registry; FVER статусы не меняются."
    done_when: ["Objective реализован в listed artifacts; атомарные production/tests/fixtures оставляют затронутые packages green.", "Все task validations и assigned supplementary VAL-R11 entries PASS; обязательных FAIL/SKIP/NOT_RUN/непокрытых variants нет.", "История baseline FAIL и попыток сохранена; git diff --check чист; нет DB/live/generation/commit side effects."]
checkpoint:
  name: "Residual corrections и полные исходные oracles согласованы"
  approval_required: true
  stop_after_validation: true
  artifact_union: ["cmd/trading_robot/main_test.go", "docs/robot/account-identity-rollout.md", "docs/robot/position-book.md", "docs/robot/store.md", "internal/di/account_identity_integration_test.go", "internal/di/robot_process_test.go", "internal/monitoring/metrics_test.go", "internal/store/account_identity_integration_test.go", "internal/store/account_identity_migration_test.go", "internal/store/order_identity_store_test.go", "internal/store/order_store.go", "internal/store/position_store_closing_test.go", "internal/store/position_store_opening_test.go", "internal/store/robot_infra_store_test.go", "internal/trading_robot/executor/executor_test.go", "internal/trading_robot/order_stream/real_order_streaming_test.go", "internal/trading_robot/order_stream/real_trade_streaming_test.go", "internal/trading_robot/position/account_identity_test.go", "internal/trading_robot/position/async_worker_integration_test.go", "internal/trading_robot/position/book.go", "internal/trading_robot/position/book_reconciled_test.go", "internal/trading_robot/position/book_recovery.go", "internal/trading_robot/position/book_recovery_fallback_test.go", "internal/trading_robot/position/facade_test.go", "internal/trading_robot/position/helpers_test.go", "internal/trading_robot/position/order_apply.go", "internal/trading_robot/position/order_apply_test.go", "internal/trading_robot/position/trade_apply.go", "internal/trading_robot/position/trade_apply_db_test.go", "internal/trading_robot/position/trade_apply_e2e_test.go", "internal/trading_robot/position/trade_apply_test.go", "internal/trading_robot/position/trade_recovery_db_test.go", "internal/trading_robot/position/trade_recovery_test.go", "internal/trading_robot/robot_config_set_test.go", "internal/trading_robot/robot_lifecycle_test.go", "internal/trading_robot/robot_service_test.go", "internal/trading_robot/run_manager_integration_test.go", "internal/trading_robot/supervisor/runner_test.go"]
  ac_coverage: ["AC-HAPPY-001", "AC-HAPPY-002", "AC-HAPPY-003", "AC-HAPPY-004", "AC-HAPPY-005", "AC-STATE-001", "AC-STATE-002", "AC-STATE-003", "AC-STATE-004", "AC-STATE-005", "AC-STATE-006", "AC-DATA-001", "AC-DATA-002", "AC-DATA-003", "AC-DATA-004", "AC-DATA-005", "AC-DATA-006", "AC-DATA-007", "AC-DATA-008", "AC-DATA-009", "AC-DATA-010", "AC-DATA-011", "AC-DATA-012", "AC-DATA-013", "AC-DATA-014", "AC-DATA-015", "AC-DATA-016", "AC-DATA-017", "AC-EDGE-001", "AC-EDGE-002", "AC-EDGE-003", "AC-EDGE-009", "AC-EDGE-005", "AC-EDGE-006", "AC-EDGE-007", "AC-EDGE-008", "AC-CONC-001", "AC-CONC-002", "AC-CONC-003", "AC-CONC-004", "AC-CONC-005", "AC-CONC-006", "AC-CONC-007", "AC-CONC-008", "AC-CONC-009", "AC-CONC-010", "AC-REC-007", "AC-REC-002", "AC-REC-003", "AC-REC-004", "AC-REC-005", "AC-REC-006", "AC-REC-008", "AC-ERR-001", "AC-ERR-002", "AC-ERR-003", "AC-ERR-004", "AC-ERR-005", "AC-ERR-006", "AC-ERR-007", "AC-ERR-008", "AC-ERR-009", "AC-ERR-010", "AC-ERR-011", "AC-ERR-012", "AC-ERR-013", "AC-ERR-014", "AC-ERR-015", "AC-CONF-001", "AC-CONF-002", "AC-CONF-003", "AC-CONF-004", "AC-CONF-005", "AC-CONF-006", "AC-OBS-001", "AC-OBS-002", "AC-OBS-003", "AC-OBS-004", "AC-OBS-005", "AC-COMP-001", "AC-COMP-002", "AC-COMP-003", "AC-COMP-004", "AC-COMP-005", "AC-SEC-001", "AC-SEC-002", "AC-SEC-003", "AC-SEC-004", "AC-SEC-005", "AC-SEC-006", "AC-SEC-007", "AC-NFR-001", "AC-NFR-002", "AC-DOC-001", "AC-DOC-002", "AC-DOC-003", "AC-DOC-004"]
  constraint_coverage: ["CON-ARCH-001", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-CONF-001", "CON-CONF-002", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-008", "CON-DATA-009", "CON-DATA-010", "CON-DATA-013", "CON-DOC-001", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
  criteria: ["Все task-9.1…9.7 COMPLETE, обязательные validation PASS; нет SKIP/NOT_RUN/partial oracle.", "76 residual AC и 21 regression controls: все исходные ДАНО/варианты/положительные и отрицательные effects доказаны на итоговом delta.", "Три runtime corrections имеют сохранённые baseline repro и post-fix evidence, fresh recovery/own-vs-foreign controls; исторические source/facts/approved phases не переписаны.", "Diff ограничен 38 approved paths плюс явно синхронизированные §3.4 test-only additions; базовый dirty change set сохранён.", "Ни одна БД пользователя не repair/migrate; DB fixtures disposable *_test через testdb, live/deploy/generation/commit не выполнялись.", "Checkpoint phase-9 создаётся execution-agent только после validation, требует approval; затем skill update по protocol и новый независимый 06. FVER самостоятельно не закрывать."]
  validation:
    - id: "CP-phase-9-all-scenarios"
      type: "component+store-integration"
      command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-'"
      preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все 7 tasks COMPLETE; в dispatcher ровно 75 automated AC subtests и полный required target inventory."
      proves: ["AC-COMP-001", "AC-COMP-003", "AC-COMP-004", "AC-COMP-005", "AC-CONC-001", "AC-CONC-002", "AC-CONC-003", "AC-CONC-004", "AC-CONC-005", "AC-CONC-006", "AC-CONC-007", "AC-CONC-008", "AC-CONC-009", "AC-CONC-010", "AC-CONF-001", "AC-CONF-002", "AC-CONF-003", "AC-CONF-005", "AC-DATA-001", "AC-DATA-002", "AC-DATA-004", "AC-DATA-005", "AC-DATA-006", "AC-DATA-007", "AC-DATA-008", "AC-DATA-009", "AC-DATA-010", "AC-DATA-011", "AC-DATA-012", "AC-DATA-013", "AC-DATA-014", "AC-DATA-015", "AC-DATA-016", "AC-EDGE-001", "AC-EDGE-002", "AC-EDGE-005", "AC-EDGE-007", "AC-ERR-001", "AC-ERR-002", "AC-ERR-003", "AC-ERR-004", "AC-ERR-006", "AC-ERR-007", "AC-ERR-008", "AC-ERR-009", "AC-ERR-010", "AC-ERR-011", "AC-ERR-012", "AC-ERR-013", "AC-ERR-014", "AC-ERR-015", "AC-HAPPY-002", "AC-HAPPY-003", "AC-HAPPY-004", "AC-OBS-001", "AC-OBS-002", "AC-OBS-004", "AC-OBS-005", "AC-REC-002", "AC-REC-003", "AC-REC-004", "AC-REC-005", "AC-REC-006", "AC-REC-007", "AC-REC-008", "AC-SEC-001", "AC-SEC-002", "AC-SEC-003", "AC-SEC-004", "AC-SEC-005", "AC-SEC-006", "AC-STATE-001", "AC-STATE-002", "AC-STATE-005", "AC-STATE-006"]
      expected: "75 automated residual AC имеют полный per-variant semantic PASS; каждый child target/subtest присутствует в -json pass events, отсутствуют skip/fail/zero-run. Static DOC003 отдельно. Ledger 76 non-PASS r4 обновлён evidence, сам r4 не переписан."
    - id: "CP-phase-9-store-position-regression"
      type: "component+store-integration"
      command: "go test -v -count=1 ./internal/store -run '^TestSourceMarkerRegressionSuite$'"
      preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS."
      proves: ["CON-TEST-002", "CON-DATA-013"]
      expected: "Store ^TestT63 и полные position/executor suites PASS на свежей DB, включая ранее закрытые FVER guards и unaffected financial effects."
    - id: "CP-phase-9-assembly-regression"
      type: "component+store-integration"
      command: "go test -v -count=1 ./internal/di -run '^TestTask65RegressionSuite$'"
      preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS."
      proves: ["CON-LIFE-001", "CON-TEST-002"]
      expected: "Store/DI/cmd ^TestT63 PASS с реальным backup/restore и current process assembly regressions; ни одного обязательного SKIP."
    - id: "CP-phase-9-components"
      type: "component"
      command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^Components$'"
      preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Dispatcher запускает child: go test -v -count=1 ./internal/trading_robot ./internal/trading_robot/supervisor ./internal/types ./internal/trading_robot/order_stream ./internal/monitoring -run ^TestT63, с собственной migrated DB."
      proves: ["CON-TEST-002"]
      expected: "Component/contract positive controls и закрытые loader/scope/metrics findings сохраняются; automated cases не skip."
    - id: "CP-phase-9-race"
      type: "race"
      command: "go test -race -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^Race$'"
      preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Race dispatcher запускает child go test с явным -race, а не только родитель. Сначала deterministic cases PASS."
      proves: ["CON-CONC-002", "CON-CONC-003", "CON-TEST-002"]
      expected: "Child -race по concurrency, completeness, attribution и retry/lifecycle targets PASS без data race; реальные named cases выполнены. Сам -race не заменяет DB/barrier oracle."
    - id: "CP-phase-9-compile"
      type: "build"
      command: "go test -run '^$' ./internal/store ./internal/trading_robot/... ./internal/di ./internal/monitoring ./internal/types ./internal/events/... ./cmd/trading_robot"
      preconditions: "Без запуска tests и live main; build caches доступны."
      proves: ["CON-ARCH-002"]
      expected: "Consumer packages compile. Результат не засчитывается как behavioral PASS."
    - id: "CP-phase-9-regression-ledger"
      type: "static/manual"
      command: "Сверить все 97 original AC r3, 76 VAL-R11 и 21 regression_controls с итоговыми logs/assertions. Проверить closure FVER-003/004/005/006/008/014/015 и сохранность FVER-007/009/010/011/012/013; git diff --check по artifact_union."
      preconditions: "Все task validations/CP automated commands выполнены на итоговом delta. Для каждого AC прописаны достигнутые variants/branch/effects. Static AC-DOC-001/002/003/004 проверены по исходным oracles и фактическим artifacts."
      proves: ["AC-HAPPY-001", "AC-HAPPY-002", "AC-HAPPY-003", "AC-HAPPY-004", "AC-HAPPY-005", "AC-STATE-001", "AC-STATE-002", "AC-STATE-003", "AC-STATE-004", "AC-STATE-005", "AC-STATE-006", "AC-DATA-001", "AC-DATA-002", "AC-DATA-003", "AC-DATA-004", "AC-DATA-005", "AC-DATA-006", "AC-DATA-007", "AC-DATA-008", "AC-DATA-009", "AC-DATA-010", "AC-DATA-011", "AC-DATA-012", "AC-DATA-013", "AC-DATA-014", "AC-DATA-015", "AC-DATA-016", "AC-DATA-017", "AC-EDGE-001", "AC-EDGE-002", "AC-EDGE-003", "AC-EDGE-009", "AC-EDGE-005", "AC-EDGE-006", "AC-EDGE-007", "AC-EDGE-008", "AC-CONC-001", "AC-CONC-002", "AC-CONC-003", "AC-CONC-004", "AC-CONC-005", "AC-CONC-006", "AC-CONC-007", "AC-CONC-008", "AC-CONC-009", "AC-CONC-010", "AC-REC-007", "AC-REC-002", "AC-REC-003", "AC-REC-004", "AC-REC-005", "AC-REC-006", "AC-REC-008", "AC-ERR-001", "AC-ERR-002", "AC-ERR-003", "AC-ERR-004", "AC-ERR-005", "AC-ERR-006", "AC-ERR-007", "AC-ERR-008", "AC-ERR-009", "AC-ERR-010", "AC-ERR-011", "AC-ERR-012", "AC-ERR-013", "AC-ERR-014", "AC-ERR-015", "AC-CONF-001", "AC-CONF-002", "AC-CONF-003", "AC-CONF-004", "AC-CONF-005", "AC-CONF-006", "AC-OBS-001", "AC-OBS-002", "AC-OBS-003", "AC-OBS-004", "AC-OBS-005", "AC-COMP-001", "AC-COMP-002", "AC-COMP-003", "AC-COMP-004", "AC-COMP-005", "AC-SEC-001", "AC-SEC-002", "AC-SEC-003", "AC-SEC-004", "AC-SEC-005", "AC-SEC-006", "AC-SEC-007", "AC-NFR-001", "AC-NFR-002", "AC-DOC-001", "AC-DOC-002", "AC-DOC-003", "AC-DOC-004"]
      expected: "97/97 полных AC доказаны на нужном уровне, не только ID/name coverage. Полные source oracles и validation_updates_r10 сохранены; registry объясняет effective supersession, нет unsupported PASS, scope drift или переписанной completed history. CP лишь IMPLEMENTED, final verification остаётся новой независимой сессии."
  next_phase: "FINAL: checkpoint approval → skill update/handoff → независимый этап 06"

```

</details>

### 32.4. Точный proposed correction_revision_11 YAML

Реестр включает **76 residual entries = 75 automated + DOC-003 static**, 89 конкретных automated
target/subcases и 21 regression AC. Полные исходные oracles всех 97 AC сохранены дословно и сверены
с текущим AC r3; общие правила AC §3.4/3.5 также обязательны. Один test/helper может доказывать несколько
AC, но каждый заявленный variant обязан иметь наблюдаемое assertion.

`TestCorrectionR11Suite` создаётся в существующем migration test artifact task-9.1. Dispatcher
получает DSN только через testdb helper, создаёт свою БД и передаёт её children без вывода DSN.
Он проверяет `-json` Run/Pass нужных subcases, отвергает Skip/Fail/zero-run; unit negative controls
самого parser включены в VAL-9.1-005. Полноту semantic oracle проверяют tests и отдельный ledger,
а не dispatcher. Default checkpoint normal run выбирает только `AC-*`; Components/Race — отдельные
команды, child race включает свой `-race`.

<details>
<summary>Registry: traceability, ownership, 76 полных oracles, 21 regression control и status delta</summary>

```yaml

status: "PROPOSED_AWAITING_APPROVAL"
package: "T63-PLAN-R11"
source: "T63-CORR-R22 APPROVED в journal r23 §31; пользователь ПРОДОЛЖАЙ после D разрешил подготовку E, не запись plan/status и не execution."
based_on:
  requirements_revision: 3
  acceptance_criteria_revision: 3
  constraints_revision: 8
  verification_revision: 7
verification_reuse: "VER r7, inputs 3/3/8 без normative delta; основание journal §31.2. Новая readiness/public seam/schema/rollout policy требует C/D."
source_plan_sha256: "65cd95624a00fbc9a41411a4c3478b6dc38c659835af0fbfd02c997ead03ca3d"
source_status_sha256: "53e64beb316c4e48fa7ecf62b4721930b8dddb203c6d07edf26c00777386e73f"
history_rule: "Phases/tasks/checkpoints 1–8, task-6.3 tombstone, coverage/history/validation_updates_r10 сохранены. Новая active coverage = прежние связи + acceptance_criteria/additional requirements/constraints/artifacts ниже; для residual AC финальный PASS требует VAL-R11 oracle, а r10 name-registry не заменяет его."
supplementary_rule: "G4–G10 — concrete fixtures/tests/docs по §3.4; разбиты на задачи внутри необходимой production follow-up phase для bounded execution/ownership, без новых FIX/phase/дополнительных approvals только ради тестов. При чисто минорной поправке executor синхронизирует inventory сам. Новая runtime behavior дельта не включается автоматически."
effective_validation_rule: "Не удалять historical validations и validation_updates_r10. VAL-R11-* дополняют недостающий semantic evidence 76 AC; соответствующие прежние command-only/ID-only acceptance gates недостаточны. Все 21 PASS проверяются вновь как regression на итоговом delta. Runtime результаты текущего planning NOT_RUN."
dispatcher_contract:
  artifact: "internal/store/account_identity_migration_test.go"
  function: "TestCorrectionR11Suite"
  owner: "task-9.1"
  state: "TO_IMPLEMENT"
  parser_unit_test: "TestCorrectionR11DispatcherEvents"
  normal_subtests: ["AC-HAPPY-002", "AC-HAPPY-003", "AC-HAPPY-004", "AC-STATE-001", "AC-STATE-002", "AC-STATE-005", "AC-STATE-006", "AC-DATA-001", "AC-DATA-002", "AC-DATA-004", "AC-DATA-005", "AC-DATA-006", "AC-DATA-007", "AC-DATA-008", "AC-DATA-009", "AC-DATA-010", "AC-DATA-011", "AC-DATA-012", "AC-DATA-013", "AC-DATA-014", "AC-DATA-015", "AC-DATA-016", "AC-EDGE-001", "AC-EDGE-002", "AC-EDGE-005", "AC-EDGE-007", "AC-CONC-001", "AC-CONC-002", "AC-CONC-003", "AC-CONC-004", "AC-CONC-005", "AC-CONC-006", "AC-CONC-007", "AC-CONC-008", "AC-CONC-009", "AC-CONC-010", "AC-REC-007", "AC-REC-002", "AC-REC-003", "AC-REC-004", "AC-REC-005", "AC-REC-006", "AC-REC-008", "AC-ERR-001", "AC-ERR-002", "AC-ERR-003", "AC-ERR-004", "AC-ERR-006", "AC-ERR-007", "AC-ERR-008", "AC-ERR-009", "AC-ERR-010", "AC-ERR-011", "AC-ERR-012", "AC-ERR-013", "AC-ERR-014", "AC-ERR-015", "AC-CONF-001", "AC-CONF-002", "AC-CONF-003", "AC-CONF-005", "AC-OBS-001", "AC-OBS-002", "AC-OBS-004", "AC-OBS-005", "AC-COMP-001", "AC-COMP-003", "AC-COMP-004", "AC-COMP-005", "AC-SEC-001", "AC-SEC-002", "AC-SEC-003", "AC-SEC-004", "AC-SEC-005", "AC-SEC-006"]
  special_subtests: ["Components", "Race"]
  behavior: "Один fresh migrated *_test для выбранного запуска; normal subtest исполняет targets registry с -json. Parse test events требует exact target/subtest Run+Pass, zero Skip/Fail; нет credentials и arbitrary shell. Unselected future groups не запускаются. Race включает child -race для G2/G4/G6/G8/G9; Components запускает перечисленный CP scope. Родитель/child recursion исключена exact ^TestT63R11... фильтрами. Общие assertions helpers допускаются; валидировать variant effects обязаны сами cases."
  negative_controls: "До доверия dispatcher подтвердить отказ при отсутствующем expected subcase, skip и child failure (unit tests parser в этом же artifact); отсутствие false PASS при exit 0."
acceptance_criteria:
  - id: "AC-HAPPY-002"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-HAPPY-002"]
    requirements: ["REQ-CONF-004", "REQ-FUNC-001", "REQ-FUNC-003", "REQ-FUNC-004", "REQ-FUNC-005", "REQ-INV-001"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-HAPPY-003"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-HAPPY-003"]
    requirements: ["REQ-COMP-003", "REQ-DATA-002", "REQ-FUNC-009", "REQ-INV-003"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/trading_robot/executor/executor_test.go"]
  - id: "AC-HAPPY-004"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-HAPPY-004"]
    requirements: ["REQ-FUNC-011", "REQ-FUNC-012", "REQ-INV-004"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-STATE-001"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-STATE-001"]
    requirements: ["REQ-FUNC-006", "REQ-STATE-001"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-STATE-002"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-STATE-002"]
    requirements: ["REQ-COMP-003", "REQ-STATE-001"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-STATE-005"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-STATE-005"]
    requirements: ["REQ-INV-002", "REQ-INV-003", "REQ-INV-005", "REQ-STATE-004"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-STATE-006"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-STATE-006"]
    requirements: ["REQ-FUNC-010", "REQ-STATE-003"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-DATA-001"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-001"]
    requirements: ["REQ-COMP-001", "REQ-DATA-001", "REQ-DATA-005", "REQ-DATA-006"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_migration_test.go"]
  - id: "AC-DATA-002"
    tasks: ["task-9.1"]
    validations: ["VAL-R11-DATA-002"]
    requirements: ["REQ-DATA-005", "REQ-DATA-006"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_migration_test.go"]
  - id: "AC-DATA-004"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-004"]
    requirements: ["REQ-DATA-008"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/account_identity_migration_test.go"]
  - id: "AC-DATA-005"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-005"]
    requirements: ["REQ-CONF-001", "REQ-CONF-002", "REQ-DATA-002"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-DATA-006"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-006"]
    requirements: ["REQ-CONC-002", "REQ-DATA-003", "REQ-INV-004"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-DATA-007"
    tasks: ["task-9.2"]
    validations: ["VAL-R11-DATA-007"]
    requirements: ["REQ-DATA-003", "REQ-DATA-004"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_integration_test.go", "internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-DATA-008"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-008"]
    requirements: ["REQ-DATA-002", "REQ-DATA-009"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-DATA-009"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-009"]
    requirements: ["REQ-CONC-002", "REQ-DATA-004", "REQ-INV-004"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-DATA-010"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-010"]
    requirements: ["REQ-DATA-014", "REQ-INV-005"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-DATA-011"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-011"]
    requirements: ["REQ-DATA-014", "REQ-FUNC-010", "REQ-STATE-003"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-DATA-012"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-012"]
    requirements: ["REQ-CONC-002", "REQ-DATA-015"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-DATA-013"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-DATA-013"]
    requirements: ["REQ-DATA-012", "REQ-ERR-003", "REQ-REC-009"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-DATA-014"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-DATA-014"]
    requirements: ["REQ-DATA-012", "REQ-ERR-002", "REQ-REC-009"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-DATA-015"
    tasks: ["task-9.1"]
    validations: ["VAL-R11-DATA-015"]
    requirements: ["REQ-DATA-013", "REQ-DATA-016"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/order_identity_store_test.go", "internal/trading_robot/executor/executor_test.go", "internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-DATA-016"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-DATA-016"]
    requirements: ["REQ-DATA-001", "REQ-DATA-003", "REQ-INV-003", "REQ-INV-005"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-EDGE-001"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-EDGE-001"]
    requirements: ["REQ-FUNC-002", "REQ-OBS-003", "REQ-STATE-005"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-EDGE-002"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-EDGE-002"]
    requirements: ["REQ-CONF-004", "REQ-FUNC-001", "REQ-STATE-005"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-EDGE-005"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-EDGE-005"]
    requirements: ["REQ-FUNC-012", "REQ-REC-008"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-EDGE-007"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-EDGE-007"]
    requirements: ["REQ-DATA-009", "REQ-DATA-016", "REQ-ERR-002"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-CONC-001"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-001"]
    requirements: ["REQ-CONC-001", "REQ-FUNC-006", "REQ-INV-002"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-CONC-002"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-002"]
    requirements: ["REQ-CONC-001", "REQ-INV-002"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-CONC-003"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-003"]
    requirements: ["REQ-CONC-001", "REQ-STATE-001"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-CONC-004"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-004"]
    requirements: ["REQ-CONC-005", "REQ-FUNC-010", "REQ-STATE-003"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-CONC-005"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-005"]
    requirements: ["REQ-CONC-003", "REQ-CONC-004", "REQ-DATA-011", "REQ-DATA-016"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-CONC-006"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-006"]
    requirements: ["REQ-CONC-003", "REQ-CONC-004", "REQ-ERR-002"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-CONC-007"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-007"]
    requirements: ["REQ-CONC-006", "REQ-DATA-012", "REQ-REC-009"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-CONC-008"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-008"]
    requirements: ["REQ-CONC-006", "REQ-DATA-012", "REQ-ERR-002"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-CONC-009"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-009"]
    requirements: ["REQ-CONC-002", "REQ-DATA-014", "REQ-INV-005"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-CONC-010"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-CONC-010"]
    requirements: ["REQ-CONC-003", "REQ-CONC-004", "REQ-ERR-006"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/order_identity_store_test.go"]
  - id: "AC-REC-007"
    tasks: ["task-9.1"]
    validations: ["VAL-R11-REC-007"]
    requirements: ["REQ-DATA-016", "REQ-REC-007", "REQ-REC-009"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/order_identity_store_test.go", "internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-REC-002"
    tasks: ["task-9.1"]
    validations: ["VAL-R11-REC-002"]
    requirements: ["REQ-DATA-011", "REQ-DATA-016", "REQ-REC-007"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/order_identity_store_test.go", "internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-REC-003"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-REC-003"]
    requirements: ["REQ-DATA-002", "REQ-INV-001", "REQ-REC-001"]
    constraints: ["CON-ARCH-001", "CON-OBS-002", "CON-OWN-001", "CON-SEC-001", "CON-TEST-002"]
    artifacts: ["internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-REC-004"
    tasks: ["task-9.1"]
    validations: ["VAL-R11-REC-004"]
    requirements: ["REQ-DATA-006", "REQ-REC-004", "REQ-REC-009"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/order_identity_store_test.go", "internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-REC-005"
    tasks: ["task-9.1"]
    validations: ["VAL-R11-REC-005"]
    requirements: ["REQ-ERR-002", "REQ-REC-004", "REQ-REC-005"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/order_identity_store_test.go", "internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-REC-006"
    tasks: ["task-9.1"]
    validations: ["VAL-R11-REC-006"]
    requirements: ["REQ-DATA-004", "REQ-REC-005"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/order_identity_store_test.go", "internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-REC-008"
    tasks: ["task-9.3"]
    validations: ["VAL-R11-REC-008"]
    requirements: ["REQ-ERR-006", "REQ-REC-008", "REQ-REC-009"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/trading_robot/position/book_reconciled_test.go"]
  - id: "AC-ERR-001"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-ERR-001"]
    requirements: ["REQ-ERR-001", "REQ-FUNC-001", "REQ-FUNC-002", "REQ-STATE-005"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-ERR-002"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-ERR-002"]
    requirements: ["REQ-CONF-001", "REQ-ERR-001", "REQ-FUNC-003"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-ERR-003"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-ERR-003"]
    requirements: ["REQ-ERR-001", "REQ-FUNC-005"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-ERR-004"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-ERR-004"]
    requirements: ["REQ-ERR-001", "REQ-FUNC-004"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-ERR-006"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-ERR-006"]
    requirements: ["REQ-ERR-002", "REQ-FUNC-012", "REQ-INV-004"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-ERR-007"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-ERR-007"]
    requirements: ["REQ-CONC-004", "REQ-DATA-016", "REQ-ERR-002"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-ERR-008"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-ERR-008"]
    requirements: ["REQ-ERR-002", "REQ-ERR-003", "REQ-FUNC-012"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-ERR-009"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-ERR-009"]
    requirements: ["REQ-COMP-003", "REQ-ERR-004"]
    constraints: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/di/account_identity_integration_test.go"]
  - id: "AC-ERR-010"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-ERR-010"]
    requirements: ["REQ-ERR-004"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/di/account_identity_integration_test.go", "internal/trading_robot/position/trade_apply_test.go"]
  - id: "AC-ERR-011"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-ERR-011"]
    requirements: ["REQ-ERR-004"]
    constraints: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/di/account_identity_integration_test.go", "internal/trading_robot/position/trade_apply_test.go"]
  - id: "AC-ERR-012"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-ERR-012"]
    requirements: ["REQ-ERR-004", "REQ-ERR-005"]
    constraints: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/di/account_identity_integration_test.go", "internal/trading_robot/position/trade_apply_test.go"]
  - id: "AC-ERR-013"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-ERR-013"]
    requirements: ["REQ-ERR-001", "REQ-ERR-005", "REQ-FUNC-004"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-ERR-014"
    tasks: ["task-9.3"]
    validations: ["VAL-R11-ERR-014"]
    requirements: ["REQ-DATA-016", "REQ-ERR-002", "REQ-ERR-006", "REQ-REC-008"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/trading_robot/position/book_reconciled_test.go"]
  - id: "AC-ERR-015"
    tasks: ["task-9.3"]
    validations: ["VAL-R11-ERR-015"]
    requirements: ["REQ-ERR-006", "REQ-INV-004"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/trading_robot/executor/executor_test.go"]
  - id: "AC-CONF-001"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-CONF-001"]
    requirements: ["REQ-CONF-001", "REQ-CONF-004", "REQ-DATA-002"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-CONF-002"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-CONF-002"]
    requirements: ["REQ-CONF-002", "REQ-INV-002"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-CONF-003"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-CONF-003"]
    requirements: ["REQ-CONF-002"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-CONF-005"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-CONF-005"]
    requirements: ["REQ-CONF-003"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-OBS-001"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-OBS-001"]
    requirements: ["REQ-INV-001", "REQ-OBS-001", "REQ-OBS-004"]
    constraints: ["CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/monitoring/metrics_test.go"]
  - id: "AC-OBS-002"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-OBS-002"]
    requirements: ["REQ-OBS-001", "REQ-OBS-004"]
    constraints: ["CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/monitoring/metrics_test.go"]
  - id: "AC-OBS-004"
    tasks: ["task-9.6"]
    validations: ["VAL-R11-OBS-004"]
    requirements: ["REQ-OBS-003", "REQ-SEC-002"]
    constraints: ["CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-OBS-005"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-OBS-005"]
    requirements: ["REQ-COMP-003", "REQ-OBS-002", "REQ-OBS-004"]
    constraints: ["CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/di/account_identity_integration_test.go", "internal/monitoring/metrics_test.go"]
  - id: "AC-COMP-001"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-COMP-001"]
    requirements: ["REQ-COMP-001", "REQ-DOC-001"]
    constraints: ["CON-COMP-001", "CON-DATA-004", "CON-DATA-013", "CON-DOC-001", "CON-ERR-003", "CON-TEST-001", "CON-TEST-003"]
    artifacts: ["internal/di/account_identity_integration_test.go"]
  - id: "AC-COMP-003"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-COMP-003"]
    requirements: ["REQ-COMP-002", "REQ-INV-005"]
    constraints: ["CON-COMP-001", "CON-DATA-004", "CON-DATA-013", "CON-DOC-001", "CON-ERR-003", "CON-TEST-001", "CON-TEST-003"]
    artifacts: ["internal/store/account_identity_migration_test.go"]
  - id: "AC-COMP-004"
    tasks: ["task-9.1"]
    validations: ["VAL-R11-COMP-004"]
    requirements: ["REQ-COMP-003", "REQ-REC-009"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/store/order_identity_store_test.go", "internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-COMP-005"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-COMP-005"]
    requirements: ["REQ-COMP-004", "REQ-DATA-009", "REQ-FUNC-008", "REQ-INV-001", "REQ-REC-001"]
    constraints: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/di/account_identity_integration_test.go"]
  - id: "AC-SEC-001"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-SEC-001"]
    requirements: ["REQ-INV-004", "REQ-REC-001", "REQ-SEC-001"]
    constraints: ["CON-ARCH-001", "CON-OBS-002", "CON-OWN-001", "CON-SEC-001", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-SEC-002"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-SEC-002"]
    requirements: ["REQ-REC-001", "REQ-SEC-001"]
    constraints: ["CON-ARCH-001", "CON-OBS-002", "CON-OWN-001", "CON-SEC-001", "CON-TEST-002"]
    artifacts: ["internal/di/robot_process_test.go"]
  - id: "AC-SEC-003"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-SEC-003"]
    requirements: ["REQ-CONC-002", "REQ-CONF-004", "REQ-FUNC-008", "REQ-INV-004", "REQ-SEC-002"]
    constraints: ["CON-CONC-001", "CON-LIFE-002", "CON-OBS-002", "CON-SEC-002", "CON-TEST-002"]
    artifacts: ["internal/store/account_identity_integration_test.go", "internal/trading_robot/supervisor/runner_test.go"]
  - id: "AC-SEC-004"
    tasks: ["task-9.5"]
    validations: ["VAL-R11-SEC-004"]
    requirements: ["REQ-DATA-009", "REQ-ERR-003", "REQ-FUNC-008", "REQ-INV-001", "REQ-SEC-002"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    artifacts: ["internal/store/account_identity_integration_test.go"]
  - id: "AC-SEC-005"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-SEC-005"]
    requirements: ["REQ-CONF-004", "REQ-FUNC-009", "REQ-INV-004", "REQ-SEC-002"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/trading_robot/executor/executor_test.go"]
  - id: "AC-SEC-006"
    tasks: ["task-9.4"]
    validations: ["VAL-R11-SEC-006"]
    requirements: ["REQ-ERR-002", "REQ-FUNC-011", "REQ-INV-004", "REQ-NFR-001"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    artifacts: ["internal/trading_robot/position/account_identity_test.go"]
  - id: "AC-DOC-003"
    tasks: ["task-9.7"]
    validations: ["VAL-R11-DOC-003"]
    requirements: ["REQ-COMP-004", "REQ-DOC-003", "REQ-OBS-004"]
    constraints: ["CON-DATA-006", "CON-DATA-013", "CON-DOC-001", "CON-SCOPE-001"]
    artifacts: ["docs/robot/account-identity-rollout.md", "docs/robot/store.md", "docs/robot/position-book.md"]
  - id: "AC-HAPPY-001"
    tasks: ["task-2.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-HAPPY-005"
    tasks: ["task-2.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-STATE-003"
    tasks: ["task-2.3"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-STATE-004"
    tasks: ["task-2.3"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-DATA-003"
    tasks: ["task-2.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-DATA-017"
    tasks: ["task-2.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-EDGE-003"
    tasks: ["task-2.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-EDGE-009"
    tasks: ["task-3.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-EDGE-006"
    tasks: ["task-2.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-EDGE-008"
    tasks: ["task-2.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-ERR-005"
    tasks: ["task-2.3"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-CONF-004"
    tasks: ["task-2.2"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-CONF-006"
    tasks: ["task-1.2"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-OBS-003"
    tasks: ["task-4.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-COMP-002"
    tasks: ["task-5.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-SEC-007"
    tasks: ["task-4.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-NFR-001"
    tasks: ["task-3.3"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-NFR-002"
    tasks: ["task-2.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-DOC-001"
    tasks: ["task-5.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-DOC-002"
    tasks: ["task-5.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
  - id: "AC-DOC-004"
    tasks: ["task-5.1"]
    validations: ["CP-phase-9-regression-ledger"]
    mode: "regression; исходные task/validation связи сохранены в coverage r10"
constraints:
  - id: "CON-ARCH-001"
    tasks: ["task-9.1", "task-9.2", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-ARCH-002"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-COMP-001"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-CONC-001"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-CONC-002"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-CONC-003"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-CONF-001"
    tasks: ["task-9.6"]
    status: "PLANNED"
  - id: "CON-CONF-002"
    tasks: ["task-9.6"]
    status: "PLANNED"
  - id: "CON-DATA-001"
    tasks: ["task-9.1", "task-9.2", "task-9.4", "task-9.5"]
    status: "PLANNED"
  - id: "CON-DATA-002"
    tasks: ["task-9.1", "task-9.2", "task-9.4", "task-9.5"]
    status: "PLANNED"
  - id: "CON-DATA-003"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-DATA-004"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-DATA-005"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5"]
    status: "PLANNED"
  - id: "CON-DATA-006"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-DATA-007"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5"]
    status: "PLANNED"
  - id: "CON-DATA-008"
    tasks: ["task-9.1", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-DATA-009"
    tasks: ["task-9.1", "task-9.2", "task-9.4", "task-9.5"]
    status: "PLANNED"
  - id: "CON-DATA-010"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-DATA-013"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-DOC-001"
    tasks: ["task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-ERR-001"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    status: "PLANNED"
  - id: "CON-ERR-002"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    status: "PLANNED"
  - id: "CON-ERR-003"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-LIFE-001"
    tasks: ["task-9.6"]
    status: "PLANNED"
  - id: "CON-LIFE-002"
    tasks: ["task-9.5", "task-9.6"]
    status: "PLANNED"
  - id: "CON-OBS-001"
    tasks: ["task-9.6", "task-9.7"]
    status: "PLANNED"
  - id: "CON-OBS-002"
    tasks: ["task-9.1", "task-9.2", "task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    status: "PLANNED"
  - id: "CON-OWN-001"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-PERF-001"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-SCOPE-001"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    status: "PLANNED"
  - id: "CON-SEC-001"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-SEC-002"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.7"]
    status: "PLANNED"
  - id: "CON-TEST-001"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    status: "PLANNED"
  - id: "CON-TEST-002"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    status: "PLANNED"
  - id: "CON-TEST-003"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    status: "PLANNED"
requirements:
  - id: "REQ-COMP-001"
    tasks: ["task-9.5", "task-9.7"]
    via_acceptance_criteria: ["AC-DATA-001", "AC-COMP-001"]
  - id: "REQ-COMP-002"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-COMP-003"]
  - id: "REQ-COMP-003"
    tasks: ["task-9.1", "task-9.4", "task-9.6", "task-9.7"]
    via_acceptance_criteria: ["AC-HAPPY-003", "AC-STATE-002", "AC-ERR-009", "AC-OBS-005", "AC-COMP-004"]
  - id: "REQ-COMP-004"
    tasks: ["task-9.7"]
    via_acceptance_criteria: ["AC-COMP-005", "AC-DOC-003"]
  - id: "REQ-CONC-001"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-CONC-001", "AC-CONC-002", "AC-CONC-003"]
  - id: "REQ-CONC-002"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-DATA-006", "AC-DATA-009", "AC-DATA-012", "AC-CONC-009", "AC-SEC-003"]
  - id: "REQ-CONC-003"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-CONC-005", "AC-CONC-006", "AC-CONC-010"]
  - id: "REQ-CONC-004"
    tasks: ["task-9.4", "task-9.5"]
    via_acceptance_criteria: ["AC-CONC-005", "AC-CONC-006", "AC-CONC-010", "AC-ERR-007"]
  - id: "REQ-CONC-005"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-CONC-004"]
  - id: "REQ-CONC-006"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-CONC-007", "AC-CONC-008"]
  - id: "REQ-CONF-001"
    tasks: ["task-9.5", "task-9.6"]
    via_acceptance_criteria: ["AC-DATA-005", "AC-ERR-002", "AC-CONF-001"]
  - id: "REQ-CONF-002"
    tasks: ["task-9.5", "task-9.6"]
    via_acceptance_criteria: ["AC-DATA-005", "AC-CONF-002", "AC-CONF-003"]
  - id: "REQ-CONF-003"
    tasks: ["task-9.6"]
    via_acceptance_criteria: ["AC-CONF-005"]
  - id: "REQ-CONF-004"
    tasks: ["task-9.4", "task-9.5", "task-9.6"]
    via_acceptance_criteria: ["AC-HAPPY-002", "AC-EDGE-002", "AC-CONF-001", "AC-SEC-003", "AC-SEC-005"]
  - id: "REQ-DATA-001"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-DATA-001", "AC-DATA-016"]
  - id: "REQ-DATA-002"
    tasks: ["task-9.4", "task-9.5", "task-9.6"]
    via_acceptance_criteria: ["AC-HAPPY-003", "AC-DATA-005", "AC-DATA-008", "AC-REC-003", "AC-CONF-001"]
  - id: "REQ-DATA-003"
    tasks: ["task-9.2", "task-9.5"]
    via_acceptance_criteria: ["AC-DATA-006", "AC-DATA-007", "AC-DATA-016"]
  - id: "REQ-DATA-004"
    tasks: ["task-9.1", "task-9.2", "task-9.5"]
    via_acceptance_criteria: ["AC-DATA-007", "AC-DATA-009", "AC-REC-006"]
  - id: "REQ-DATA-005"
    tasks: ["task-9.1", "task-9.5"]
    via_acceptance_criteria: ["AC-DATA-001", "AC-DATA-002"]
  - id: "REQ-DATA-006"
    tasks: ["task-9.1", "task-9.5"]
    via_acceptance_criteria: ["AC-DATA-001", "AC-DATA-002", "AC-REC-004"]
  - id: "REQ-DATA-008"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-DATA-004"]
  - id: "REQ-DATA-009"
    tasks: ["task-9.5", "task-9.7"]
    via_acceptance_criteria: ["AC-DATA-008", "AC-EDGE-007", "AC-COMP-005", "AC-SEC-004"]
  - id: "REQ-DATA-011"
    tasks: ["task-9.1", "task-9.5"]
    via_acceptance_criteria: ["AC-CONC-005", "AC-REC-002"]
  - id: "REQ-DATA-012"
    tasks: ["task-9.4", "task-9.5"]
    via_acceptance_criteria: ["AC-DATA-013", "AC-DATA-014", "AC-CONC-007", "AC-CONC-008"]
  - id: "REQ-DATA-013"
    tasks: ["task-9.1"]
    via_acceptance_criteria: ["AC-DATA-015"]
  - id: "REQ-DATA-014"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-DATA-010", "AC-DATA-011", "AC-CONC-009"]
  - id: "REQ-DATA-015"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-DATA-012"]
  - id: "REQ-DATA-016"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5"]
    via_acceptance_criteria: ["AC-DATA-015", "AC-EDGE-007", "AC-CONC-005", "AC-REC-007", "AC-REC-002", "AC-ERR-007", "AC-ERR-014"]
  - id: "REQ-DOC-001"
    tasks: ["task-9.7"]
    via_acceptance_criteria: ["AC-COMP-001"]
  - id: "REQ-DOC-003"
    tasks: ["task-9.7"]
    via_acceptance_criteria: ["AC-DOC-003"]
  - id: "REQ-ERR-001"
    tasks: ["task-9.6"]
    via_acceptance_criteria: ["AC-ERR-001", "AC-ERR-002", "AC-ERR-003", "AC-ERR-004", "AC-ERR-013"]
  - id: "REQ-ERR-002"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5"]
    via_acceptance_criteria: ["AC-DATA-014", "AC-EDGE-007", "AC-CONC-006", "AC-CONC-008", "AC-REC-005", "AC-ERR-006", "AC-ERR-007", "AC-ERR-008", "AC-ERR-014", "AC-SEC-006"]
  - id: "REQ-ERR-003"
    tasks: ["task-9.4", "task-9.5"]
    via_acceptance_criteria: ["AC-DATA-013", "AC-ERR-008", "AC-SEC-004"]
  - id: "REQ-ERR-004"
    tasks: ["task-9.7"]
    via_acceptance_criteria: ["AC-ERR-009", "AC-ERR-010", "AC-ERR-011", "AC-ERR-012"]
  - id: "REQ-ERR-005"
    tasks: ["task-9.6", "task-9.7"]
    via_acceptance_criteria: ["AC-ERR-012", "AC-ERR-013"]
  - id: "REQ-ERR-006"
    tasks: ["task-9.3", "task-9.5"]
    via_acceptance_criteria: ["AC-CONC-010", "AC-REC-008", "AC-ERR-014", "AC-ERR-015"]
  - id: "REQ-FUNC-001"
    tasks: ["task-9.6"]
    via_acceptance_criteria: ["AC-HAPPY-002", "AC-EDGE-002", "AC-ERR-001"]
  - id: "REQ-FUNC-002"
    tasks: ["task-9.6"]
    via_acceptance_criteria: ["AC-EDGE-001", "AC-ERR-001"]
  - id: "REQ-FUNC-003"
    tasks: ["task-9.6"]
    via_acceptance_criteria: ["AC-HAPPY-002", "AC-ERR-002"]
  - id: "REQ-FUNC-004"
    tasks: ["task-9.6"]
    via_acceptance_criteria: ["AC-HAPPY-002", "AC-ERR-004", "AC-ERR-013"]
  - id: "REQ-FUNC-005"
    tasks: ["task-9.6"]
    via_acceptance_criteria: ["AC-HAPPY-002", "AC-ERR-003"]
  - id: "REQ-FUNC-006"
    tasks: ["task-9.5", "task-9.6"]
    via_acceptance_criteria: ["AC-STATE-001", "AC-CONC-001"]
  - id: "REQ-FUNC-008"
    tasks: ["task-9.5", "task-9.7"]
    via_acceptance_criteria: ["AC-COMP-005", "AC-SEC-003", "AC-SEC-004"]
  - id: "REQ-FUNC-009"
    tasks: ["task-9.4"]
    via_acceptance_criteria: ["AC-HAPPY-003", "AC-SEC-005"]
  - id: "REQ-FUNC-010"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-STATE-006", "AC-DATA-011", "AC-CONC-004"]
  - id: "REQ-FUNC-011"
    tasks: ["task-9.4"]
    via_acceptance_criteria: ["AC-HAPPY-004", "AC-SEC-006"]
  - id: "REQ-FUNC-012"
    tasks: ["task-9.4"]
    via_acceptance_criteria: ["AC-HAPPY-004", "AC-EDGE-005", "AC-ERR-006", "AC-ERR-008"]
  - id: "REQ-INV-001"
    tasks: ["task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    via_acceptance_criteria: ["AC-HAPPY-002", "AC-REC-003", "AC-OBS-001", "AC-COMP-005", "AC-SEC-004"]
  - id: "REQ-INV-002"
    tasks: ["task-9.5", "task-9.6"]
    via_acceptance_criteria: ["AC-STATE-005", "AC-CONC-001", "AC-CONC-002", "AC-CONF-002"]
  - id: "REQ-INV-003"
    tasks: ["task-9.4", "task-9.5"]
    via_acceptance_criteria: ["AC-HAPPY-003", "AC-STATE-005", "AC-DATA-016"]
  - id: "REQ-INV-004"
    tasks: ["task-9.3", "task-9.4", "task-9.5"]
    via_acceptance_criteria: ["AC-HAPPY-004", "AC-DATA-006", "AC-DATA-009", "AC-ERR-006", "AC-ERR-015", "AC-SEC-001", "AC-SEC-003", "AC-SEC-005", "AC-SEC-006"]
  - id: "REQ-INV-005"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-STATE-005", "AC-DATA-010", "AC-DATA-016", "AC-CONC-009", "AC-COMP-003"]
  - id: "REQ-NFR-001"
    tasks: ["task-9.4"]
    via_acceptance_criteria: ["AC-SEC-006"]
  - id: "REQ-OBS-001"
    tasks: ["task-9.7"]
    via_acceptance_criteria: ["AC-OBS-001", "AC-OBS-002"]
  - id: "REQ-OBS-002"
    tasks: ["task-9.7"]
    via_acceptance_criteria: ["AC-OBS-005"]
  - id: "REQ-OBS-003"
    tasks: ["task-9.6"]
    via_acceptance_criteria: ["AC-EDGE-001", "AC-OBS-004"]
  - id: "REQ-OBS-004"
    tasks: ["task-9.7"]
    via_acceptance_criteria: ["AC-OBS-001", "AC-OBS-002", "AC-OBS-005", "AC-DOC-003"]
  - id: "REQ-REC-001"
    tasks: ["task-9.4", "task-9.7"]
    via_acceptance_criteria: ["AC-REC-003", "AC-COMP-005", "AC-SEC-001", "AC-SEC-002"]
  - id: "REQ-REC-004"
    tasks: ["task-9.1"]
    via_acceptance_criteria: ["AC-REC-004", "AC-REC-005"]
  - id: "REQ-REC-005"
    tasks: ["task-9.1"]
    via_acceptance_criteria: ["AC-REC-005", "AC-REC-006"]
  - id: "REQ-REC-007"
    tasks: ["task-9.1"]
    via_acceptance_criteria: ["AC-REC-007", "AC-REC-002"]
  - id: "REQ-REC-008"
    tasks: ["task-9.3", "task-9.4"]
    via_acceptance_criteria: ["AC-EDGE-005", "AC-REC-008", "AC-ERR-014"]
  - id: "REQ-REC-009"
    tasks: ["task-9.1", "task-9.3", "task-9.4", "task-9.5"]
    via_acceptance_criteria: ["AC-DATA-013", "AC-DATA-014", "AC-CONC-007", "AC-REC-007", "AC-REC-004", "AC-REC-008", "AC-COMP-004"]
  - id: "REQ-SEC-001"
    tasks: ["task-9.4"]
    via_acceptance_criteria: ["AC-SEC-001", "AC-SEC-002"]
  - id: "REQ-SEC-002"
    tasks: ["task-9.4", "task-9.5", "task-9.6"]
    via_acceptance_criteria: ["AC-OBS-004", "AC-SEC-003", "AC-SEC-004", "AC-SEC-005"]
  - id: "REQ-STATE-001"
    tasks: ["task-9.5", "task-9.6"]
    via_acceptance_criteria: ["AC-STATE-001", "AC-STATE-002", "AC-CONC-003"]
  - id: "REQ-STATE-003"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-STATE-006", "AC-DATA-011", "AC-CONC-004"]
  - id: "REQ-STATE-004"
    tasks: ["task-9.5"]
    via_acceptance_criteria: ["AC-STATE-005"]
  - id: "REQ-STATE-005"
    tasks: ["task-9.6"]
    via_acceptance_criteria: ["AC-EDGE-001", "AC-EDGE-002", "AC-ERR-001"]
artifact_ownership:
  - path: "cmd/trading_robot/main_test.go"
    action: "modify"
    tasks: ["task-9.6", "task-9.7"]
    order: "task-9.6 → task-9.7"
    responsibilities:
      "task-9.6": "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
      "task-9.7": "две process assemblies/restart, offline restore runtime reads, monitoring lifecycle"
  - path: "docs/robot/account-identity-rollout.md"
    action: "modify"
    tasks: ["task-9.7"]
    order: "task-9.7"
    responsibilities:
      "task-9.7": "точные contracts/evidence docs, actual readiness limitations без self-acceptance"
  - path: "docs/robot/position-book.md"
    action: "modify"
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.7"]
    order: "task-9.1 → task-9.2 → task-9.3 → task-9.7"
    responsibilities:
      "task-9.1": "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      "task-9.7": "точные contracts/evidence docs, actual readiness limitations без self-acceptance"
  - path: "docs/robot/store.md"
    action: "modify"
    tasks: ["task-9.1", "task-9.2", "task-9.7"]
    order: "task-9.1 → task-9.2 → task-9.7"
    responsibilities:
      "task-9.1": "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      "task-9.7": "точные contracts/evidence docs, actual readiness limitations без self-acceptance"
  - path: "internal/di/account_identity_integration_test.go"
    action: "modify"
    tasks: ["task-9.6", "task-9.7"]
    order: "task-9.6 → task-9.7"
    responsibilities:
      "task-9.6": "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
      "task-9.7": "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup; две process assemblies/restart, offline restore runtime reads, monitoring lifecycle"
  - path: "internal/di/robot_process_test.go"
    action: "modify"
    tasks: ["task-9.4", "task-9.6", "task-9.7"]
    order: "task-9.4 → task-9.6 → task-9.7"
    responsibilities:
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
      "task-9.6": "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
      "task-9.7": "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup; две process assemblies/restart, offline restore runtime reads, monitoring lifecycle"
  - path: "internal/monitoring/metrics_test.go"
    action: "modify"
    tasks: ["task-9.7"]
    order: "task-9.7"
    responsibilities:
      "task-9.7": "две process assemblies/restart, offline restore runtime reads, monitoring lifecycle"
  - path: "internal/store/account_identity_integration_test.go"
    action: "modify"
    tasks: ["task-9.2", "task-9.5"]
    order: "task-9.2 → task-9.5"
    responsibilities:
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      "task-9.5": "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures; детерминированные DB locks/barriers и independent reader для обоих winner orders"
  - path: "internal/store/account_identity_migration_test.go"
    action: "modify"
    tasks: ["task-9.1", "task-9.5"]
    order: "task-9.1 → task-9.5"
    responsibilities:
      "task-9.1": "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement; TestCorrectionR11Suite: disposable DB dispatcher всех 75 automated AC entries (DOC-003 static); child -json test events, named subcase/skip/zero-run checks; whitelist immutable registry, no arbitrary shell/DSN output. Подготавливает harness для последующих tasks, но незавершённые группы в этой task не запускает."
      "task-9.5": "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures; детерминированные DB locks/barriers и independent reader для обоих winner orders"
  - path: "internal/store/order_identity_store_test.go"
    action: "modify"
    tasks: ["task-9.1", "task-9.2", "task-9.4", "task-9.5"]
    order: "task-9.1 → task-9.2 → task-9.4 → task-9.5"
    responsibilities:
      "task-9.1": "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
      "task-9.5": "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures; детерминированные DB locks/barriers и independent reader для обоих winner orders"
  - path: "internal/store/order_store.go"
    action: "modify"
    tasks: ["task-9.1"]
    order: "task-9.1"
    responsibilities:
      "task-9.1": "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
  - path: "internal/store/position_store_closing_test.go"
    action: "modify"
    tasks: ["task-9.5"]
    order: "task-9.5"
    responsibilities:
      "task-9.5": "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
  - path: "internal/store/position_store_opening_test.go"
    action: "modify"
    tasks: ["task-9.5"]
    order: "task-9.5"
    responsibilities:
      "task-9.5": "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
  - path: "internal/store/robot_infra_store_test.go"
    action: "modify"
    tasks: ["task-9.5"]
    order: "task-9.5"
    responsibilities:
      "task-9.5": "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
  - path: "internal/trading_robot/executor/executor_test.go"
    action: "modify"
    tasks: ["task-9.1", "task-9.3", "task-9.4"]
    order: "task-9.1 → task-9.3 → task-9.4"
    responsibilities:
      "task-9.1": "Дополнительный layer-specific oracle из targets supplementary registry этой task; существующий approved path"
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
  - path: "internal/trading_robot/order_stream/real_order_streaming_test.go"
    action: "modify"
    tasks: ["task-9.4"]
    order: "task-9.4"
    responsibilities:
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
  - path: "internal/trading_robot/order_stream/real_trade_streaming_test.go"
    action: "modify"
    tasks: ["task-9.4"]
    order: "task-9.4"
    responsibilities:
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
  - path: "internal/trading_robot/position/account_identity_test.go"
    action: "modify"
    tasks: ["task-9.1", "task-9.2", "task-9.4"]
    order: "task-9.1 → task-9.2 → task-9.4"
    responsibilities:
      "task-9.1": "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
  - path: "internal/trading_robot/position/async_worker_integration_test.go"
    action: "modify"
    tasks: ["task-9.7"]
    order: "task-9.7"
    responsibilities:
      "task-9.7": "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
  - path: "internal/trading_robot/position/book.go"
    action: "modify"
    tasks: ["task-9.3", "task-9.7"]
    order: "task-9.3 → task-9.7"
    responsibilities:
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      "task-9.7": "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
  - path: "internal/trading_robot/position/book_reconciled_test.go"
    action: "modify"
    tasks: ["task-9.3"]
    order: "task-9.3"
    responsibilities:
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
  - path: "internal/trading_robot/position/book_recovery.go"
    action: "modify"
    tasks: ["task-9.2"]
    order: "task-9.2"
    responsibilities:
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
  - path: "internal/trading_robot/position/book_recovery_fallback_test.go"
    action: "modify"
    tasks: ["task-9.1", "task-9.4"]
    order: "task-9.1 → task-9.4"
    responsibilities:
      "task-9.1": "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
  - path: "internal/trading_robot/position/facade_test.go"
    action: "modify"
    tasks: ["task-9.4", "task-9.7"]
    order: "task-9.4 → task-9.7"
    responsibilities:
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
      "task-9.7": "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
  - path: "internal/trading_robot/position/helpers_test.go"
    action: "modify"
    tasks: ["task-9.2", "task-9.3", "task-9.4", "task-9.7"]
    order: "task-9.2 → task-9.3 → task-9.4 → task-9.7"
    responsibilities:
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
      "task-9.7": "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
  - path: "internal/trading_robot/position/order_apply.go"
    action: "modify"
    tasks: ["task-9.2", "task-9.3"]
    order: "task-9.2 → task-9.3"
    responsibilities:
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
  - path: "internal/trading_robot/position/order_apply_test.go"
    action: "modify"
    tasks: ["task-9.3", "task-9.4"]
    order: "task-9.3 → task-9.4"
    responsibilities:
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
  - path: "internal/trading_robot/position/trade_apply.go"
    action: "modify"
    tasks: ["task-9.2", "task-9.3", "task-9.7"]
    order: "task-9.2 → task-9.3 → task-9.7"
    responsibilities:
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      "task-9.7": "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
  - path: "internal/trading_robot/position/trade_apply_db_test.go"
    action: "modify"
    tasks: ["task-9.1", "task-9.4"]
    order: "task-9.1 → task-9.4"
    responsibilities:
      "task-9.1": "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
  - path: "internal/trading_robot/position/trade_apply_e2e_test.go"
    action: "modify"
    tasks: ["task-9.4"]
    order: "task-9.4"
    responsibilities:
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
  - path: "internal/trading_robot/position/trade_apply_test.go"
    action: "modify"
    tasks: ["task-9.3", "task-9.4", "task-9.7"]
    order: "task-9.3 → task-9.4 → task-9.7"
    responsibilities:
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
      "task-9.7": "controlled retry waiter, exhaustion/cancel и настоящий stop/worker cleanup"
  - path: "internal/trading_robot/position/trade_recovery_db_test.go"
    action: "modify"
    tasks: ["task-9.1", "task-9.2", "task-9.3"]
    order: "task-9.1 → task-9.2 → task-9.3"
    responsibilities:
      "task-9.1": "canonical replay/source-exact orphan, migrated fixtures, durable restart и typed placement"
      "task-9.2": "provenance run по resolver/evidence/trade/recovery, own/foreign run fixtures"
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
  - path: "internal/trading_robot/position/trade_recovery_test.go"
    action: "modify"
    tasks: ["task-9.3", "task-9.4"]
    order: "task-9.3 → task-9.4"
    responsibilities:
      "task-9.3": "active inventory completeness, все gate/recalc paths, A/B/C effects и pre-RPC controls"
      "task-9.4": "полные positive/negative live/recovery attribution/scope/replay fixtures"
  - path: "internal/trading_robot/robot_config_set_test.go"
    action: "modify"
    tasks: ["task-9.6"]
    order: "task-9.6"
    responsibilities:
      "task-9.6": "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
  - path: "internal/trading_robot/robot_lifecycle_test.go"
    action: "modify"
    tasks: ["task-9.6"]
    order: "task-9.6"
    responsibilities:
      "task-9.6": "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
  - path: "internal/trading_robot/robot_service_test.go"
    action: "modify"
    tasks: ["task-9.6"]
    order: "task-9.6"
    responsibilities:
      "task-9.6": "production bootstrap snapshot/error/registration/lifecycle и diagnostics fixtures"
  - path: "internal/trading_robot/run_manager_integration_test.go"
    action: "modify"
    tasks: ["task-9.5"]
    order: "task-9.5"
    responsibilities:
      "task-9.5": "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
  - path: "internal/trading_robot/supervisor/runner_test.go"
    action: "modify"
    tasks: ["task-9.5"]
    order: "task-9.5"
    responsibilities:
      "task-9.5": "persisted CRUD/read/WithTx/delete/ownership/migration conservation fixtures"
finding_mapping:
  - source: "FVER-003"
    fixes: ["FIX-001", "FIX-002", "FIX-003", "FIX-004", "FIX-006", "FIX-017"]
    tasks: ["task-9.1", "task-9.2", "task-9.3", "task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    closure_validation: ["VAL-R11-HAPPY-002", "VAL-R11-HAPPY-003", "VAL-R11-HAPPY-004", "VAL-R11-STATE-001", "VAL-R11-STATE-002", "VAL-R11-STATE-005", "VAL-R11-STATE-006", "VAL-R11-DATA-001", "VAL-R11-DATA-002", "VAL-R11-DATA-004", "VAL-R11-DATA-005", "VAL-R11-DATA-006", "VAL-R11-DATA-007", "VAL-R11-DATA-008", "VAL-R11-DATA-009", "VAL-R11-DATA-010", "VAL-R11-DATA-011", "VAL-R11-DATA-012", "VAL-R11-DATA-013", "VAL-R11-DATA-014", "VAL-R11-DATA-015", "VAL-R11-DATA-016", "VAL-R11-EDGE-001", "VAL-R11-EDGE-002", "VAL-R11-EDGE-005", "VAL-R11-EDGE-007", "VAL-R11-CONC-001", "VAL-R11-CONC-002", "VAL-R11-CONC-003", "VAL-R11-CONC-004", "VAL-R11-CONC-005", "VAL-R11-CONC-006", "VAL-R11-CONC-007", "VAL-R11-CONC-008", "VAL-R11-CONC-009", "VAL-R11-CONC-010", "VAL-R11-REC-007", "VAL-R11-REC-002", "VAL-R11-REC-003", "VAL-R11-REC-004", "VAL-R11-REC-005", "VAL-R11-REC-006", "VAL-R11-REC-008", "VAL-R11-ERR-001", "VAL-R11-ERR-002", "VAL-R11-ERR-003", "VAL-R11-ERR-004", "VAL-R11-ERR-006", "VAL-R11-ERR-007", "VAL-R11-ERR-008", "VAL-R11-ERR-009", "VAL-R11-ERR-010", "VAL-R11-ERR-011", "VAL-R11-ERR-012", "VAL-R11-ERR-013", "VAL-R11-ERR-014", "VAL-R11-ERR-015", "VAL-R11-CONF-001", "VAL-R11-CONF-002", "VAL-R11-CONF-003", "VAL-R11-CONF-005", "VAL-R11-OBS-001", "VAL-R11-OBS-002", "VAL-R11-OBS-004", "VAL-R11-OBS-005", "VAL-R11-COMP-001", "VAL-R11-COMP-003", "VAL-R11-COMP-004", "VAL-R11-COMP-005", "VAL-R11-SEC-001", "VAL-R11-SEC-002", "VAL-R11-SEC-003", "VAL-R11-SEC-004", "VAL-R11-SEC-005", "VAL-R11-SEC-006", "VAL-R11-DOC-003"]
    result: "PROPOSED; FVER OPEN до нового 06"
  - source: "FVER-004"
    fixes: ["FIX-001", "FIX-002"]
    tasks: ["task-9.4"]
    closure_validation: ["VAL-R11-HAPPY-003", "VAL-R11-HAPPY-004", "VAL-R11-DATA-013", "VAL-R11-DATA-014", "VAL-R11-EDGE-005", "VAL-R11-REC-003", "VAL-R11-ERR-006", "VAL-R11-ERR-007", "VAL-R11-ERR-008", "VAL-R11-SEC-001", "VAL-R11-SEC-002", "VAL-R11-SEC-005", "VAL-R11-SEC-006"]
    result: "PROPOSED; FVER OPEN до нового 06"
  - source: "FVER-005"
    fixes: ["FIX-001", "FIX-003", "FIX-006"]
    tasks: ["task-9.1"]
    closure_validation: ["VAL-R11-DATA-002", "VAL-R11-DATA-015", "VAL-R11-REC-007", "VAL-R11-REC-002", "VAL-R11-REC-004", "VAL-R11-REC-005", "VAL-R11-REC-006", "VAL-R11-COMP-004"]
    result: "PROPOSED; FVER OPEN до нового 06"
  - source: "FVER-006"
    fixes: ["FIX-001", "FIX-004"]
    tasks: ["task-9.3"]
    closure_validation: ["VAL-R11-REC-008", "VAL-R11-ERR-014", "VAL-R11-ERR-015"]
    result: "PROPOSED; FVER OPEN до нового 06"
  - source: "FVER-008"
    fixes: ["FIX-001", "FIX-003", "FIX-006"]
    tasks: ["task-9.1"]
    closure_validation: ["VAL-R11-DATA-002", "VAL-R11-DATA-015", "VAL-R11-REC-007", "VAL-R11-REC-002", "VAL-R11-REC-004", "VAL-R11-REC-005", "VAL-R11-REC-006", "VAL-R11-COMP-004"]
    result: "PROPOSED; FVER OPEN до нового 06"
  - source: "FVER-014"
    fixes: ["FIX-001", "FIX-002"]
    tasks: ["task-9.4", "task-9.5", "task-9.6", "task-9.7"]
    closure_validation: ["VAL-R11-HAPPY-002", "VAL-R11-HAPPY-003", "VAL-R11-HAPPY-004", "VAL-R11-STATE-001", "VAL-R11-STATE-002", "VAL-R11-STATE-005", "VAL-R11-STATE-006", "VAL-R11-DATA-001", "VAL-R11-DATA-004", "VAL-R11-DATA-005", "VAL-R11-DATA-006", "VAL-R11-DATA-008", "VAL-R11-DATA-009", "VAL-R11-DATA-010", "VAL-R11-DATA-011", "VAL-R11-DATA-012", "VAL-R11-DATA-013", "VAL-R11-DATA-014", "VAL-R11-DATA-016", "VAL-R11-EDGE-001", "VAL-R11-EDGE-002", "VAL-R11-EDGE-005", "VAL-R11-EDGE-007", "VAL-R11-CONC-001", "VAL-R11-CONC-002", "VAL-R11-CONC-003", "VAL-R11-CONC-004", "VAL-R11-CONC-005", "VAL-R11-CONC-006", "VAL-R11-CONC-007", "VAL-R11-CONC-008", "VAL-R11-CONC-009", "VAL-R11-CONC-010", "VAL-R11-REC-003", "VAL-R11-ERR-001", "VAL-R11-ERR-002", "VAL-R11-ERR-003", "VAL-R11-ERR-004", "VAL-R11-ERR-006", "VAL-R11-ERR-007", "VAL-R11-ERR-008", "VAL-R11-ERR-009", "VAL-R11-ERR-010", "VAL-R11-ERR-011", "VAL-R11-ERR-012", "VAL-R11-ERR-013", "VAL-R11-CONF-001", "VAL-R11-CONF-002", "VAL-R11-CONF-003", "VAL-R11-CONF-005", "VAL-R11-OBS-001", "VAL-R11-OBS-002", "VAL-R11-OBS-004", "VAL-R11-OBS-005", "VAL-R11-COMP-001", "VAL-R11-COMP-003", "VAL-R11-COMP-005", "VAL-R11-SEC-001", "VAL-R11-SEC-002", "VAL-R11-SEC-003", "VAL-R11-SEC-004", "VAL-R11-SEC-005", "VAL-R11-SEC-006", "VAL-R11-DOC-003"]
    result: "PROPOSED; FVER OPEN до нового 06"
  - source: "FVER-015"
    fixes: ["FIX-001", "FIX-017"]
    tasks: ["task-9.2"]
    closure_validation: ["VAL-R11-DATA-007"]
    result: "PROPOSED; FVER OPEN до нового 06"
supplementary_validation:
  - id: "VAL-R11-HAPPY-002"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONF-004", "REQ-FUNC-001", "REQ-FUNC-003", "REQ-FUNC-004", "REQ-FUNC-005", "REQ-INV-001"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_HAPPY_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_HAPPY_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-HAPPY-002$'"
    proves: ["AC-HAPPY-002", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001.
      Уровень: component. Роли: positive, isolation.

      ДАНО общий источник с двумя валидными конфигами A, идентичным дублем одного из них и конфигом B; процесс A.
      КОГДА выполняется bootstrap, а после полной валидации источник предлагает другую версию файла.
      ТОГДА применяется исходный проверенный набор A.
      ДОЛЖНЫ регистрироваться ровно две пары A с проверенными параметрами; дубль и пропуск B диагностируются.
      НЕ ДОЛЖНЫ применяться поздняя подмена, B или вызовы стратегии/RPC ради валидации.
      Evidence: барьер между окончанием валидации и применением; журнал регистраций и запуска; перестановки порядка файлов.
    expected: "После Load удержать barrier перед apply, заменить доступное source-содержимое; применить исходные два A + identical duplicate + B в перестановках. Assert ровно 2 исходных A registrations, diagnostics, 0 B/validation strategy/RPC; использовать готовый snapshot, не перечитывать файлы. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_HAPPY_002_Component"
        path: "internal/di/robot_process_test.go"
      - test: "TestT63ApplyPublishesSnapshotDiagnosticsBeforeEmptyReturn"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-HAPPY-003"
    type: "component"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-003", "REQ-DATA-002", "REQ-FUNC-009", "REQ-INV-003"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/trading_robot/executor/executor_test.go"
        function: "TestT63R11ExecutorScope"
        subtest: "AC_HAPPY_003"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/executor -run '^TestT63R11ExecutorScope$/^AC_HAPPY_003$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-HAPPY-003$'"
    proves: ["AC-HAPPY-003", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-009, REQ-DATA-002, REQ-INV-003, REQ-COMP-003.
      Уровень: component. Роли: positive, contract.

      ДАНО робот A; для close существует позиция A; fake broker принимает заявки.
      КОГДА обрабатывается согласованная команда своего счёта (отдельные строки параметров: open, close).
      ТОГДА до брокерской границы доходит account A.
      ДОЛЖНЫ account draft/позиции, risk boundary и request совпадать с A; close сохраняет account позиции; comment содержит исходные UUID.
      НЕ ДОЛЖЕН account выбираться из стратегии или заменяться глобальным default.
      Evidence: перехват границ DTO и фактического fake RPC; один вызов для одной команды.
    expected: "Таблица open/close до fake RPC: process→request→draft/position→risk input→placer account=A; 1 Place, исходные UUID comment. Перехватывать DTO на каждой границе, не только сохранённый order. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_HAPPY_003_Component"
        path: "internal/trading_robot/executor/executor_test.go"
  - id: "VAL-R11-HAPPY-004"
    type: "component"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-FUNC-011", "REQ-FUNC-012", "REQ-INV-004"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11Attribution"
        subtest: "AC_HAPPY_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Attribution$/^AC_HAPPY_004$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-HAPPY-004$'"
    proves: ["AC-HAPPY-004", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004.
      Уровень: component. Роли: positive, boundary.

      ДАНО книга A без сегмента, сохранённая позиция своего робота, корректная метка и отсутствие локального order.
      КОГДА приходит согласованное раннее order-событие A.
      ТОГДА событие применяется по подтверждённой позиции.
      ДОЛЖЕН существовать один сегмент; последующий фасад использует его, а применение имеет ожидаемый эффект события.
      НЕ ДОЛЖЕН создаваться второй сегмент или теряться факт только из-за отсутствия runner/order.
    expected: "В одной component последовательности начать без сегмента и local order, применить early order к persisted P, затем создать настоящий facade этой книги. Проверить identity сегмента до/после, ровно один apply и эффект статуса/fill; precreated case оставить отдельной регрессией. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestApplyOrderState_UnknownRobotCreatesSegmentForRealPosition"
        path: "internal/trading_robot/position/order_apply_test.go"
      - test: "TestApplyOrderState_RaceSegmentPrecreatedByFacade"
        path: "internal/trading_robot/position/order_apply_test.go"
      - test: "TestApplyTrade_AttributeByLabel"
        path: "internal/trading_robot/position/trade_apply_test.go"
  - id: "VAL-R11-STATE-001"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-FUNC-006", "REQ-STATE-001"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_STATE_001"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_STATE_001$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-STATE-001$'"
    proves: ["AC-STATE-001", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-STATE-001, REQ-FUNC-006.
      Уровень: component. Роли: state, negative.

      ДАНО существующая пара A в stopped, error или pending_stop; каждый статус — отдельная строка параметров.
      КОГДА выполняется seed с валидным конфигом этой пары.
      ТОГДА возвращается тот же робот с запретом запуска.
      ДОЛЖНЫ сохраниться UUID и статус; число стартов runner равно 0.
      НЕ ДОЛЖНЫ seed/upsert переводить его в running или сбрасывать запрет через новую identity.
    expected: "На реальном Store по очереди stopped/error/pending_stop выполнить service seed/production bootstrap; свежий reader видит прежний UUID/status, spies run/acquire/runner=0. Running positive control отдельно. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_STATE_001_Component"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-STATE-002"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-003", "REQ-STATE-001"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_STATE_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_STATE_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-STATE-002$'"
    proves: ["AC-STATE-002", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-STATE-001, REQ-COMP-003.
      Уровень: component. Роли: state, compatibility.

      ДАНО валидная пара A в terminated, запуск разрешён действующей lease policy.
      КОГДА происходит bootstrap этой пары.
      ТОГДА применяется прежняя семантика восстановления.
      ДОЛЖНЫ сохраниться UUID и история, целевой статус — running с обычным запуском своего runner.
      НЕ ДОЛЖЕН terminated трактоваться как config_missing или новый ручной stop.
    expected: "Persist terminated с историей, разрешить lease policy, выполнить bootstrap и штатный supervisor start. Проверить тот же UUID/history, target running и реальный запуск разрешённого runner; не присваивать нужный результат внутри callback. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_STATE_002_Component"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-STATE-005"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-INV-002", "REQ-INV-003", "REQ-INV-005", "REQ-STATE-004"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_STATE_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_STATE_005$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-STATE-005$'"
    proves: ["AC-STATE-005", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-STATE-004, REQ-INV-002, REQ-INV-003, REQ-INV-005.
      Уровень: store-integration. Роли: state, compatibility.

      ДАНО `(A,name)` с позицией, order/trade, run и сохранённой историей; целевая пара отсутствует.
      КОГДА регистрируется новая пара (параметры: `(B,name)`, `(A,new_name)`).
      ТОГДА создаётся отдельный робот.
      ДОЛЖЕН новый UUID отличаться; прежние ссылки, account и статусы истории сохраняются.
      НЕ ДОЛЖНЫ регистрация B останавливать A, переносить историю или требовать автоматического handover.
    expected: "Создать history run/position/order/trade исходного A, снять snapshot; зарегистрировать (B,name) и (A,new_name), перечитать независимо. Новые UUID, исходные links/accounts/status неизменны, B не останавливает A. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_STATE_005_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-STATE-006"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-FUNC-010", "REQ-STATE-003"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_STATE_006"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_STATE_006$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-STATE-006$'"
    proves: ["AC-STATE-006", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-STATE-003, REQ-FUNC-010.
      Уровень: store-integration. Роли: state, idempotency.

      ДАНО счёт A с известным набором UUID.
      КОГДА выполняется status-only изменение, lifecycle restart либо повтор seed (отдельные варианты).
      ТОГДА состав остаётся прежним.
      ДОЛЖНЫ список UUID и count совпасть с исходными; если версия состава существует, она также неизменна.
      НЕ ДОЛЖНЫ running/stop/restart считаться INSERT/DELETE членства.
    expected: "Проверить три независимых варианта status-only, lifecycle restart, повтор seed; сравнить полный UUID set и count до/после, не ограничиваться одним stopped update. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_STATE_006_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-DATA-001"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-001", "REQ-DATA-001", "REQ-DATA-005", "REQ-DATA-006"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_migration_test.go"
        function: "TestT63R11MigrationContracts"
        subtest: "AC_DATA_001"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11MigrationContracts$/^AC_DATA_001$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-001$'"
    proves: ["AC-DATA-001", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-005, REQ-DATA-006, REQ-DATA-001, REQ-COMP-001.
      Уровень: store-integration. Роли: migration, compatibility.

      ДАНО старая схема с robots/positions во всех допустимых статусах и orders/trades; сохранён снимок полей и связей.
      КОГДА выполняется штатная миграция t-63 в остановленном окружении.
      ТОГДА все существовавшие строки четырёх таблиц принадлежат `1993176`.
      ДОЛЖНЫ совпасть количество строк, UUID/name, статусы, конфигурации, broker IDs и ссылки; account непустой и не NULL.
      НЕ ДОЛЖНЫ появиться новые роботы, префиксы, удалённые строки или зависимость от account процесса.
      Evidence: независимые fixtures с отсутствующим и отличающимся process account; полное сравнение сохранённых колонок.
    expected: "Собрать допустимую старой схемой fixture четырёх таблиц со всеми статусами и колонками; process account absent/другой. После D1/D3 сравнить source snapshot с учётом rename, UUID/name/config/refs/count, account=1993176; реальный goose, не поиск SQL строки. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_001_Store"
        path: "internal/store/account_identity_migration_test.go"
  - id: "VAL-R11-DATA-002"
    type: "store-integration"
    owner_task: "task-9.1"
    source_group: "G1"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-005", "REQ-DATA-006"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_migration_test.go"
        function: "TestT63R11MigrationContracts"
        subtest: "AC_DATA_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11MigrationContracts$/^AC_DATA_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-002$'"
    proves: ["AC-DATA-002", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-005, REQ-DATA-006.
      Уровень: store-integration. Роли: migration, boundary.

      ДАНО допустимая legacy-схемой order/trade история с пустыми/оборванными ссылками и отсутствующими родителями.
      КОГДА выполняется миграция.
      ТОГДА сироты сохраняются с account `1993176`.
      ДОЛЖНЫ исходные IDs/ссылки и содержимое остаться теми же; миграция завершается без отказа по одному отсутствию родителей.
      НЕ ДОЛЖНЫ создаваться фиктивные robot/position/run или происходить автоматическая атрибуция.
      Evidence: fixtures воспроизводят реально допускаемые старой схемой строки, а не отключают новые ограничения для runtime-вставки.
    expected: "Создать на реально старой схеме все допустимые empty/dangling order/trade parent варианты; запрещённый старой схемой orphan не фабриковать. Выполнить migration и полное сравнение исходных полей/ссылок, 0 созданных parents. Добавить scoped source read. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_002_Store"
        path: "internal/store/account_identity_migration_test.go"
  - id: "VAL-R11-DATA-004"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-008"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/account_identity_migration_test.go"
        function: "TestT63R11MigrationContracts"
        subtest: "AC_DATA_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11MigrationContracts$/^AC_DATA_004$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-004$'"
    proves: ["AC-DATA-004", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-008.
      Уровень: store-integration. Роли: migration, idempotency.

      ДАНО выполненная миграция и новые строки B, включая name/broker IDs, совпадающие со строками A.
      КОГДА повторно запускается мигратор.
      ТОГДА уже применённое назначение не выполняется над новыми строками.
      ДОЛЖЕН весь снимок данных A/B сохраниться без дублей.
      НЕ ДОЛЖНЫ строки B получить `1993176` или потерять свой ключ.
    expected: "После полной migration создать B с name/IDs как у A, сохранить полный snapshot; повторить goose up на той же disposable test DB. Сравнить data и migration state: B не backfill-ится, дублей нет. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_004_Store"
        path: "internal/store/account_identity_migration_test.go"
  - id: "VAL-R11-DATA-005"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONF-001", "REQ-CONF-002", "REQ-DATA-002"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_DATA_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_DATA_005$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-005$'"
    proves: ["AC-DATA-005", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-002, REQ-CONF-002, REQ-CONF-001.
      Уровень: store-integration. Роли: boundary, negative.

      ДАНО новая схема и валидные родители каждого типа факта.
      КОГДА прямо записывается robot/position/order/trade с отсутствующим, NULL или пустым account (параметризованные случаи).
      ТОГДА запись отвергается.
      ДОЛЖНЫ остаться прежнее число строк и непустой account всех сохранённых фактов; схема не имеет постоянного account default.
      НЕ ДОЛЖЕН runtime/env/БД автоматически назначать A; контрольная запись с явным согласованным account принимается.
    expected: "По каждой robot/position/order/trade с валидными parents: omitted, SQL NULL, empty account; assert integrity refusal и отсутствие row/audit. Явный account control проходит; schema defaults отсутствуют. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_005_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-DATA-006"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-002", "REQ-DATA-003", "REQ-INV-004"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_DATA_006"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_DATA_006$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-006$'"
    proves: ["AC-DATA-006", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-003, REQ-CONC-002, REQ-INV-004.
      Уровень: store-integration. Роли: negative, atomicity.

      ДАНО R1/R2 на A и R3 на B; известны их runs.
      КОГДА в БД прямо создаётся позиция с несовместимой парой robot/account или run другого robot, в том числе на A.
      ТОГДА несогласованная позиция не сохраняется.
      ДОЛЖЕН быть отказ целостности без позиции и связанных audit-фактов.
      НЕ ДОЛЖНА проверка только в Go быть единственной защитой; контрольная согласованная запись принимается.
    expected: "Прямой SQL INSERT позиции: чужой account robot; run чужого robot того же A; run robot B. Согласованная запись проходит; свежие readers подтверждают 0 position/audit после отказов, не Go-only guard. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_006_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-DATA-007"
    type: "store-integration"
    owner_task: "task-9.2"
    source_group: "G3"
    source_result_r4: "FAIL"
    requirements: ["REQ-DATA-003", "REQ-DATA-004"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11RunProvenanceStore"
        subtest: "AC_DATA_007"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11RunProvenanceStore$/^AC_DATA_007$'"
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11RunProvenance"
        subtest: "AC_DATA_007"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11RunProvenance$/^AC_DATA_007$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-007$'"
    proves: ["AC-DATA-007", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-003, REQ-DATA-004.
      Уровень: store-integration. Роли: positive, boundary.

      ДАНО robot A с прежним и новым run и позицией прежнего run.
      КОГДА сохраняется согласованный факт (позиция со своим старым run; close order/trade с новым run — отдельные варианты).
      ТОГДА принадлежность принимается.
      ДОЛЖНЫ account, robot и предоставленный собственный run сохраниться; position.run_id остаётся исходным.
      НЕ ДОЛЖНО требоваться равенство run закрывающего факта и run открытия позиции.
    expected: "Два ненулевых runs R1/R2 одного robot, P.run_id=R1: direct store принимает close order/trade R2, затем live/fresh recovery принимает те же facts. P остаётся R1, fact остаётся R2; чужой run отрицательный контроль. Отделить store-level PASS от component дефекта FVER-015. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_007_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-DATA-008"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-002", "REQ-DATA-009"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_DATA_008"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_DATA_008$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-008$'"
    proves: ["AC-DATA-008", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-002, REQ-DATA-009.
      Уровень: store-integration. Роли: positive, contract.

      ДАНО согласованные robots/positions/orders/trades A и B, включая одинаковые строки broker IDs между счетами.
      КОГДА создаются и затем читаются факты через поддержанные scoped lookup/read-model операции.
      ТОГДА account и атрибуция восстанавливаются из сохранённых данных.
      ДОЛЖНЫ быть независимые факты A/B, каждый lookup возвращает только свой account.
      НЕ ДОЛЖНЫ key conflict другого счёта подавлять INSERT или связывать факты разных счетов.
    expected: "Инвентаризировать поддержанные scoped readers и writers; A/B с одинаковыми broker O/E/trade_id. Каждый create+fresh read сохраняет собственные account/parents и независимый факт; assertions всех возвращаемых DTO, не только identity UUID. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_008_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-DATA-009"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-002", "REQ-DATA-004", "REQ-INV-004"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_DATA_009"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_DATA_009$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-009$'"
    proves: ["AC-DATA-009", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-004, REQ-INV-004, REQ-CONC-002.
      Уровень: store-integration. Роли: negative, atomicity.

      ДАНО валидные родители; в запросе известного order/trade ровно одна ссылка принадлежит другому robot/account.
      КОГДА вызывается прямой store create/change/link-position (каждая операция — отдельный параметризованный вариант).
      ТОГДА несогласованная операция отвергается.
      ДОЛЖНЫ исходные строки, aliases и связи остаться прежними; ошибка различает конфликт владельцев.
      НЕ ДОЛЖНЫ одинаковый account разных роботов или обход live-handler делать запись допустимой.
    expected: "Расширить direct writer table create/change/link order/trade: изменять ровно robot/position/run/account/canonical ref за раз; same-account wrong robot обязателен. Snapshot обеих сторон/aliases/audit неизменен при refusal, valid control каждой операции; не дублировать уже полные FIX014 cases. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_009_Store"
        path: "internal/store/order_identity_store_test.go"
      - test: "TestT63TypedTransitionOwners"
        path: "internal/store/position_store_opening_test.go"
  - id: "VAL-R11-DATA-010"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-014", "REQ-INV-005"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_DATA_010"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_DATA_010$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-010$'"
    proves: ["AC-DATA-010", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-INV-005, REQ-DATA-014.
      Уровень: store-integration. Роли: negative, compatibility.

      ДАНО robot в одном из существующих статусов; есть хотя бы один связанный run/position/order/trade/event/audit.
      КОГДА выполняется scoped Delete; отдельно проверяется прямая попытка каскадного удаления родителя для FK-связей.
      ТОГДА история сохраняется.
      ДОЛЖЕН Delete отказать, а количество и содержимое связанных строк остаться прежними.
      НЕ ДОЛЖНЫ stop/error или отсутствие активного runner разрешать удаление; факты вне FK также учитываются store-контрактом.
      Evidence: по одному виду истории в fixture, чтобы наличие run не скрывало пропуск проверки trades/events/audit.
    expected: "Отдельная fixture для единственного history type run/position/order/trade/event/audit; representative статусы, включая stopped/error, без требования полного декартова произведения; scoped Delete отказывает, содержимое истории неизменно. FK direct delete проверяется отдельно; history вне FK не маскировать наличием run. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_010_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-DATA-011"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-014", "REQ-FUNC-010", "REQ-STATE-003"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_DATA_011"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_DATA_011$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-011$'"
    proves: ["AC-DATA-011", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-014, REQ-FUNC-010, REQ-STATE-003.
      Уровень: store-integration. Роли: positive, boundary.

      ДАНО robot A без истории и отдельный robot B.
      КОГДА выполняется допустимый scoped Delete A.
      ТОГДА удаляется только пустая строка A.
      ДОЛЖНЫ count A уменьшиться на 1 и снимок состава отразить отсутствие UUID; если есть версия, она меняется согласованно.
      НЕ ДОЛЖНЫ измениться B или несвязанные исторические данные.
    expected: "После Delete пустого A проверить GetByID not-found, snapshot UUID set и count минус 1; B и несвязанная history неизменны. Реальная БД, fresh reader. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_011_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-DATA-012"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-002", "REQ-DATA-015"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_DATA_012"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_DATA_012$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-012$'"
    proves: ["AC-DATA-012", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-015, REQ-CONC-002.
      Уровень: store-integration. Роли: atomicity, negative.

      ДАНО изменяемая операция t-63, которая по своему контракту принимает внешнюю транзакцию, и согласованная запись.
      КОГДА после вызова этой операции внешняя транзакция откатывается.
      ТОГДА её изменения не видны независимому читателю.
      ДОЛЖНЫ сохраниться исходные строки и отсутствие частично зафиксированных связей/audit.
      НЕ ДОЛЖЕН внутренний commit переживать rollback владельца транзакции.
      Evidence: инвентаризация таких операций в constraints; reserve/admission repair позиции t-59/t-36 этим AC не принимается.
    expected: "По каждому writer, реально принимающему WithTx, проверить невидимость независимому connection до commit, rollback без частичных refs/audit и commit positive control. Сначала выписать поддержанный inventory; методы с собственным tx и admission t-59/t-36 не выдавать за внешний контракт. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_012_Store"
        path: "internal/store/order_identity_store_test.go"
      - test: "TestT63_ExternalTransactionStoreWriters"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-DATA-013"
    type: "component"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-012", "REQ-ERR-003", "REQ-REC-009"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11Attribution"
        subtest: "AC_DATA_013"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Attribution$/^AC_DATA_013$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-013$'"
    proves: ["AC-DATA-013", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-012, REQ-REC-009, REQ-ERR-003.
      Уровень: component. Роли: idempotency, boundary.

      ДАНО сохранённый trade A с доказанной канонической заявкой.
      КОГДА приходит повтор того же ключа с тем же содержимым; варианты — другой доказанный alias, size `1.0`/`1.00`, другое время получения/created_at.
      ТОГДА повтор распознаётся как no-op.
      ДОЛЖНЫ остаться один факт и прежние aggregates/apply-count.
      НЕ ДОЛЖЕН возникнуть ложный conflict из-за представления числа, alias или времени получения.
    expected: "Production ApplyTrade с canonical persisted identity: replay другого доказанного alias, 1.0/1.00, иной receive/created time. Assert одна row, один первоначальный apply, aggregates/gates/maps без второго эффекта; после fresh book тоже no-op. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_013_Component"
        path: "internal/trading_robot/position/account_identity_test.go"
  - id: "VAL-R11-DATA-014"
    type: "component"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-012", "REQ-ERR-002", "REQ-REC-009"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11Attribution"
        subtest: "AC_DATA_014"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Attribution$/^AC_DATA_014$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-014$'"
    proves: ["AC-DATA-014", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-012, REQ-ERR-002, REQ-REC-009.
      Уровень: component. Роли: negative, idempotency.

      ДАНО сохранённый trade A; в повторе того же ключа изменено одно поле robot/position/canonical order/symbol/side/size/price.
      КОГДА такой повтор проходит live или recovery путь (один изменённый фактор на случай).
      ТОГДА он отклоняется как content/identity conflict.
      ДОЛЖНЫ прежний факт и агрегаты остаться без изменений, а conflict отличаться от replay и DB unavailable.
      НЕ ДОЛЖНЫ произойти overwrite, дополнительный apply, финансовая correction или обход отказа fallback-ом.
    expected: "Таблица robot/position/canonical order/symbol/side/size/price × live/recovery; один changed field в случае. Assert typed conflict, saved content/aggregates/gates неизменны, 0 overwrite/apply/retry; valid replay и DB unavailable различимы. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_014_Component"
        path: "internal/trading_robot/position/account_identity_test.go"
  - id: "VAL-R11-DATA-015"
    type: "static, contract"
    owner_task: "task-9.1"
    source_group: "G1"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-013", "REQ-DATA-016"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11LegacyStore"
        subtest: "AC_DATA_015"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11LegacyStore$/^AC_DATA_015$'"
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11LegacyRecovery"
        subtest: "AC_DATA_015"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11LegacyRecovery$/^AC_DATA_015$'"
      - path: "internal/trading_robot/executor/executor_test.go"
        function: "TestT63R11TypedPlacement"
        subtest: "AC_DATA_015"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/executor -run '^TestT63R11TypedPlacement$/^AC_DATA_015$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-015$'"
    proves: ["AC-DATA-015", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-013, REQ-DATA-016.
      Уровень: static, contract. Роли: evidence, compatibility.

      ДАНО DEC-008 и схема D3; одна заявка/сделка наблюдаются на Д1 и Д2 с теми же соответствующими IDs.
      КОГДА проверяются ключи и повторная обработка фактов.
      ТОГДА дата не создаёт новую identity; OrderId и trade_id не переиспользуются для других объектов.
      ДОЛЖНЫ keys учитывать account; OrderId и ExecId сохраняться как разные типы со связью 1:1;
      источник этих свойств — явное подтверждение пользователя, а не вымышленная гарантия публичной документации.
      НЕ ДОЛЖНЫ ExecId подставляться в OrderId или равные строки разных типов автоматически объединяться.
      Для нового ответа только с ExecId проверяются неизвестный OrderId и отдельно сохранённый ExecId,
      включая execution result и позиционные ссылки; последующее O/E доказывает связь без второго факта.
      Evidence: DEC-008, contract fixtures Д1/Д2, O=E для доказанной пары и равные строки у разных заявок
      (AC-EDGE-007), конфликт второго ExecId для уже доказанного OrderId. Fixture проверяет принятый
      контракт, а ручное наблюдение Д1/Д2 не выдается за самостоятельное доказательство всех его свойств.
    expected: "Собрать contract evidence Д1/Д2 с теми же IDs, независимые account/kind namespaces, O=E proved pair, second E conflict. E-only executor/result + persisted position refs имеют O=NULL, поздняя O/E связывает один fact. Source — DEC-008, не эмпирическое обещание брокера. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63OrderRef"
        path: "internal/types/order_ref_test.go"
      - test: "TestT63OrderRefExecution"
        path: "internal/trading_robot/executor/executor_test.go"
      - test: "TestExecutor_SellSideAndExecIDFallback"
        path: "internal/trading_robot/executor/executor_test.go"
      - test: "TestExecutor_PersistWritesExecIDWithBothIDs"
        path: "internal/trading_robot/executor/executor_test.go"
      - test: "TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills"
        path: "internal/trading_robot/position/account_identity_test.go"
      - test: "TestT63_AC_DATA_015_Store"
        path: "internal/store/position_store_opening_test.go"
      - test: "TestT63D3GroupsAllLegacyEvidence"
        path: "internal/store/account_identity_migration_test.go"
  - id: "VAL-R11-DATA-016"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-001", "REQ-DATA-003", "REQ-INV-003", "REQ-INV-005"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_DATA_016"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_DATA_016$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-016$'"
    proves: ["AC-DATA-016", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-INV-003, REQ-INV-005, REQ-DATA-001, REQ-DATA-003.
      Уровень: store-integration. Роли: negative, identity.

      ДАНО robot UUID A и его историческая позиция с сохранёнными связями.
      КОГДА через доступный контракт изменения предпринимается попытка сменить account существующего robot UUID или позиции на B.
      ТОГДА переназначение не выполняется.
      ДОЛЖЕН контракт явно исключать такое изменение либо давать отказ; свежий reader видит исходный account и историю.
      НЕ ДОЛЖНЫ cascade, запись полной модели или изменение JSON обходить неизменность; регистрация новой пары проверяется AC-STATE-005.
      Evidence: инвентаризация всех доступных writers identity и прямые storage-проверки заявленных гарантий; новые полномочия DB-администратора не моделируются как API сервиса.
    expected: "Inventory доступных robot/position identity writers: полная модель, config JSON, transitions и прямой storage contract. Попытки сменить сохранённый account не влияют на исходный account/refs/history; новый pair — отдельный UUID. Не тестировать несуществующее право DB admin как сервис API. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_DATA_016_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-EDGE-001"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-FUNC-002", "REQ-OBS-003", "REQ-STATE-005"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_EDGE_001"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_EDGE_001$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-EDGE-001$'"
    proves: ["AC-EDGE-001", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-002, REQ-STATE-005, REQ-OBS-003.
      Уровень: component. Роли: boundary, observability.

      ДАНО доступный корректно перечисляемый источник без совпадений, в БД есть свои ранее зарегистрированные роботы.
      КОГДА выполняется seed A.
      ТОГДА он сообщает достоверно пустой выбранный набор.
      ДОЛЖЕН лог содержать account A и отсутствие конфигов; seed не добавляет строки.
      НЕ ДОЛЖНЫ пустота объявляться ошибкой доступа, доказательством нулевого DB count или основанием config_missing/delete.
      Evidence: результат supervisor для своих DB-строк не фиксируется как «обязательно нет runners»: это граница t-61.
    expected: "Пустой корректно перечисленный источник при сохранённых A robots: production load/apply пишет empty_selected account A, не регистрирует/удаляет/помечает config_missing. DB count сохраняется; не навязывать новый t-61 запрет всем runners. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_EDGE_001_Component"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-EDGE-002"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONF-004", "REQ-FUNC-001", "REQ-STATE-005"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_EDGE_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_EDGE_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-EDGE-002$'"
    proves: ["AC-EDGE-002", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-001, REQ-STATE-005, REQ-CONF-004.
      Уровень: component. Роли: boundary, isolation.

      ДАНО валидный источник только B и процесс A.
      КОГДА выполняется bootstrap A.
      ТОГДА чужие конфиги штатно пропускаются.
      ДОЛЖНЫ число регистраций и запусков B равняться 0, а отсутствие выбранных конфигов A диагностироваться.
      НЕ ДОЛЖНЫ статусы, runs, leases B измениться; собственные DB-строки A не объявляются удалёнными.
    expected: "Foreign-only B при существующих A/B rows: production bootstrap A даёт 0 B registrations/acquires/runners, diagnostics foreign и empty A, snapshots status/run/lease B неизменны. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_EDGE_002_Component"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-EDGE-005"
    type: "unit"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-FUNC-012", "REQ-REC-008"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11Attribution"
        subtest: "AC_EDGE_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Attribution$/^AC_EDGE_005$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-EDGE-005$'"
    proves: ["AC-EDGE-005", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-REC-008, REQ-FUNC-012.
      Уровень: unit. Роли: boundary, negative.

      ДАНО событие A без OrderId/ExecId и без подтверждённой метки.
      КОГДА выполняется атрибуция.
      ТОГДА заявка по отсутствующим идентификаторам не определяется.
      ДОЛЖНЫ отсутствовать новые связи, изменения fill и открытие reconciled-гейта.
      НЕ ДОЛЖНА выбираться первая заявка с пустым alias или выдумываться ID.
    expected: "Вызвать настоящий ApplyOrderState/attribution с пустыми O/E/comment при уже существующих rows/segments. Snapshot aliases/fill/gates до/после равен, новая identity не выбрана; positive known event работает. Fake GetOrderByID отдельно не evidence. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_EDGE_005_Unit"
        path: "internal/trading_robot/position/account_identity_test.go"
  - id: "VAL-R11-EDGE-007"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-009", "REQ-DATA-016", "REQ-ERR-002"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_EDGE_007"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_EDGE_007$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-EDGE-007$'"
    proves: ["AC-EDGE-007", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-016, REQ-DATA-009, REQ-ERR-002.
      Уровень: store-integration. Роли: boundary, negative.

      ДАНО две доказанно разные заявки A; строка OrderId первой равна строке ExecId второй, связи между ними нет.
      КОГДА выполняется lookup отдельно по каждому типизированному входному ID.
      ТОГДА равенство строк не считается доказательством общей заявки.
      ДОЛЖНА сохраняться раздельная атрибуция: lookup OrderId находит первую заявку, lookup ExecId — вторую.
      НЕ ДОЛЖНЫ сливаться строки или обновляться оба кандидата.
      Evidence: DEC-008 не гарантирует непересечение пространств; равные строки разных типов проверяются как поддерживаемая ситуация, а не как недопустимый ввод.
    expected: "Две разные identity: O1=X, E2=X. Typed lookup (O=X) и (E=X) возвращают разные правильные owners; строки/aliases неизменны. Контроль отдельной доказанной пары O=E не объединять с этой fixture. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_EDGE_007_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-CONC-001"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-001", "REQ-FUNC-006", "REQ-INV-002"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_001"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_001$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-001$'"
    proves: ["AC-CONC-001", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONC-001, REQ-FUNC-006, REQ-INV-002.
      Уровень: store-integration. Роли: concurrency, uniqueness.

      ДАНО два независимых клиента и отсутствующая `(A,name)`.
      КОГДА оба одновременно регистрируют эту пару.
      ТОГДА результат эквивалентен одной регистрации и её повтору.
      ДОЛЖНЫ оба результата иметь один UUID; число строк пары=1.
      НЕ ДОЛЖНЫ создаваться дубли или теряться строка из-за конкурентного конфликта.
      Evidence: барьер начала конкурирующих операций, чтение третьим соединением после завершения.
    expected: "Два независимых connections и start barrier одной pair; после обоих commits третьим reader проверить pair count=1, persisted UUID совпадает с обоими ответами. Управление фактическим conflict boundary через удержание известного SQL lock, если start недостаточен. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_001_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-CONC-002"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-001", "REQ-INV-002"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-002$'"
    proves: ["AC-CONC-002", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONC-001, REQ-INV-002.
      Уровень: store-integration. Роли: concurrency, isolation.

      ДАНО независимые клиенты A/B и отсутствующие пары с одинаковым name.
      КОГДА регистрации пересекаются.
      ТОГДА каждая создаёт своего робота.
      ДОЛЖНЫ существовать две пары с разными UUID и исходными account/name.
      НЕ ДОЛЖЕН conflict одного счёта перезаписывать другой.
      Evidence: независимые соединения и управляемый старт, полное чтение обеих строк после commit.
    expected: "A/B одинаковое name: независимые transactions с управляемым пересечением; свежий reader видит две строки с исходными account/name и разными UUID, ответы соответствуют commit. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_002_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-CONC-003"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-001", "REQ-STATE-001"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_003"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_003$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-003$'"
    proves: ["AC-CONC-003", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONC-001, REQ-STATE-001.
      Уровень: store-integration. Роли: concurrency, state.

      ДАНО регистрация увидела running; независимая операция фиксирует stopped/error/pending_stop до её завершения.
      КОГДА оставшаяся часть регистрации завершается.
      ТОГДА установленный запрет запуска сохраняется.
      ДОЛЖЕН итоговый статус быть запрещающим, UUID прежним.
      НЕ ДОЛЖЕН stale snapshot регистрации записать running поверх запрета.
      Evidence: контролируемый порядок read → commit stop → завершение регистрации; отдельные случаи для трёх статусов.
    expected: "Сначала зафиксировать stale-read точку регистрации, затем другой connection commit stopped/error/pending_stop, затем продолжить регистрацию. Все три статуса и UUID сохраняются. Если единственный SQL upsert исключает read/write разрыв, контролировать блокировку этой statement и документировать эквивалентную точку сериализации, не сочинять отсутствующий read hook. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_003_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-CONC-004"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-005", "REQ-FUNC-010", "REQ-STATE-003"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_004$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-004$'"
    proves: ["AC-CONC-004", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003.
      Уровень: store-integration. Роли: concurrency, snapshot.

      ДАНО чтение состава A пересекается с изменением членства (первый INSERT, DELETE пустого робота, откатываемый INSERT).
      КОГДА возвращается снимок.
      ТОГДА список и count представляют одно зафиксированное состояние.
      ДОЛЖЕН count равняться длине списка; откатившаяся строка отсутствует; при наличии version она соответствует тому же членству.
      НЕ ДОЛЖНЫ смешиваться список до изменения и count после него.
      Evidence: барьеры writer/read boundary, два соединения, сравнение с разрешёнными снимками до/после commit.
    expected: "Чтение SnapshotByAccount пересечь с first INSERT, DELETE пустого и rollback INSERT. Барьеры DB statements/transactions; результат — допустимый committed список и count=len этого же списка; после завершения writer независимый reader проверяет итог. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_004_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-CONC-005"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-003", "REQ-CONC-004", "REQ-DATA-011", "REQ-DATA-016"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_005$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-005$'"
    proves: ["AC-CONC-005", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011.
      Уровень: store-integration. Роли: concurrency, idempotency.

      ДАНО независимые источники знают совместимые aliases одной заявки A.
      КОГДА live linking, recovery и CreateOrder пересекаются попарно.
      ТОГДА устанавливается одна доказанная identity.
      ДОЛЖНЫ все успешные ответы соответствовать реально сохранённым связям; lookup по каждому alias даёт ту же заявку.
      НЕ ДОЛЖНЫ возникнуть дубль, потеря O или вымышленный alias в возвращённом объекте.
      Evidence: независимые экземпляры store и барьер resolve/write; после завершения — свежий reader без кеша.
    expected: "Сохранить успешный keys/parents lock-order test и добавить все пары live linking/recovery/CreateOrder с independent stores, blocked actual lock и свежими typed O/E reads. Каждый успешный ответ соответствует durable identity, payload один. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_005_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-CONC-006"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-003", "REQ-CONC-004", "REQ-ERR-002"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_006"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_006$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-006$'"
    proves: ["AC-CONC-006", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONC-003, REQ-CONC-004, REQ-ERR-002.
      Уровень: store-integration. Роли: concurrency, negative.

      ДАНО две доказанно разные заявки одного счёта, две операции претендуют на один типизированный alias; отдельный вариант — один OrderId и два разных ExecId в нарушение принятого 1:1.
      КОГДА операции связывания пересекаются.
      ТОГДА одна identity не получает чужое доказательство.
      ДОЛЖЕН каждый результат соответствовать допустимому последовательному исходу: сохранённая связь подтверждена, противоречащая отклонена.
      НЕ ДОЛЖНЫ обе заявки получить alias или проигравший вернуть успешный несохранённый результат.
      Evidence: оба порядка победителя, независимые соединения, перечитывание после окончания обеих операций.
    expected: "Заменить делегирование compatible test настоящими competing alias cases: разные identities претендуют на один alias; O с E1/E2. Для каждого победителя управлять DB lock, проверить один committed winner, typed conflict loser, нет fabricated success; B независим. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_006_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-CONC-007"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-006", "REQ-DATA-012", "REQ-REC-009"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_007"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_007$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-007$'"
    proves: ["AC-CONC-007", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONC-006, REQ-DATA-012, REQ-REC-009.
      Уровень: store-integration. Роли: concurrency, idempotency.

      ДАНО один trade A из двух независимых источников; содержимое одинаково.
      КОГДА обе вставки пересекаются.
      ТОГДА сохранён один факт.
      ДОЛЖЕН ровно один результат обозначать новую запись, остальные — совместимый повтор.
      НЕ ДОЛЖНЫ создаваться два факта или conflict по одному представлению decimal/alias.
      Evidence: независимые соединения; применение результата проверяется совместно AC-DATA-013.
    expected: "Удержать trade-key lock, поставить обе independent writes в наблюдаемое ожидание, отпустить. Один Inserted, один CompatibleReplay, decimal/alias controls, fresh count=1; component подтверждает один apply. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_007_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-CONC-008"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-006", "REQ-DATA-012", "REQ-ERR-002"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_008"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_008$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-008$'"
    proves: ["AC-CONC-008", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONC-006, REQ-DATA-012, REQ-ERR-002.
      Уровень: store-integration. Роли: concurrency, negative.

      ДАНО две записи одного trade key A с разным существенным содержимым.
      КОГДА их сохранение пересекается.
      ТОГДА остаётся один неизменённый факт, а противоречащий получает conflict.
      ДОЛЖЕН итог соответствовать одному допустимому последовательному порядку, без смешивания полей двух вариантов.
      НЕ ДОЛЖНЫ оба результата считаться совместимым replay или происходить перезапись победившего факта.
      Evidence: барьер INSERT, оба порядка, отдельные строки с тем же broker ID на B остаются независимыми.
    expected: "Две разные content версии одного trade key; actual INSERT/key-lock barrier и оба порядка победителя. Один неизменённый winner, loser content conflict, никакого смешивания полей; B с тем же ID не затронут. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_008_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-CONC-009"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-002", "REQ-DATA-014", "REQ-INV-005"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_009"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_009$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-009$'"
    proves: ["AC-CONC-009", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-014, REQ-INV-005, REQ-CONC-002.
      Уровень: store-integration. Роли: concurrency, atomicity.

      ДАНО пустой robot A; один клиент удаляет его, второй создаёт допустимый связанный факт.
      КОГДА операции пересекаются.
      ТОГДА результат эквивалентен допустимому последовательному порядку.
      ДОЛЖЕН либо сохраниться robot с историей и отказом Delete, либо завершиться Delete до отказа новой несогласованной записи.
      НЕ ДОЛЖНЫ потеряться уже принятая история или возникнуть новая runtime-сирота.
      Evidence: независимые соединения; варианты с родительскими связями и facts вне FK, оба порядка commit.
    expected: "Пустой robot: Delete vs допустимый history insert, оба commit orders, FK и non-FK history отдельно. Parent-lock barriers; либо robot+history и Delete refusal, либо deleted robot и insert refusal; принятой history потери нет. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_009_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-CONC-010"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G6"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-003", "REQ-CONC-004", "REQ-ERR-006"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11Concurrency"
        subtest: "AC_CONC_010"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11Concurrency$/^AC_CONC_010$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONC-010$'"
    proves: ["AC-CONC-010", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-ERR-006, REQ-CONC-003, REQ-CONC-004.
      Уровень: store-integration. Роли: concurrency, negative, isolation.

      ДАНО unknown legacy raw=X своего account, два независимых соединения и barrier перед evidence/CreateOrder
      с O=Y/E=X; все parents существуют. Третий вызов использует независимый account или непересекающуюся позицию/IDs.
      КОГДА два конкурирующих вызова одновременно продолжают запись.
      ТОГДА оба получают legacy identity unresolved; независимый вызов проходит.
      ДОЛЖНЫ после завершения транзакций сохраняться исходные source/aliases/refs и отсутствие новой identity/payload
      для спорной пары. НЕ ДОЛЖНЫ guard race, zero candidates или повтор открыть путь записи.
      Evidence: независимый reader после commit/rollback; оба порядка запуска, без sleep как oracle.
    expected: "Migration-created immutable unknown source; evidence и CreateOrder на двух connections, actual writer boundary barrier, оба порядка и independent account/position progress. Полный source/aliases/refs/facts snapshot сохраняется; guards не выдают 0 candidates как разрешение write. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONC_010_Store"
        path: "internal/store/order_identity_store_test.go"
      - test: "TestT63SourceMarkerRefusal"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-REC-007"
    type: "component, store-integration"
    owner_task: "task-9.1"
    source_group: "G1"
    source_result_r4: "FAIL"
    requirements: ["REQ-DATA-016", "REQ-REC-007", "REQ-REC-009"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11LegacyStore"
        subtest: "AC_REC_007"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11LegacyStore$/^AC_REC_007$'"
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11LegacyRecovery"
        subtest: "AC_REC_007"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11LegacyRecovery$/^AC_REC_007$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-REC-007$'"
    proves: ["AC-REC-007", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-016, REQ-REC-007, REQ-REC-009.
      Уровень: component, store-integration. Роли: recovery, idempotency.

      ДАНО legacy-заявка с сохранённым типизированным exec_id=E и raw=E; E доказывается отдельной колонкой,
      а не названием raw. Затем подтверждён stream(O,E), с comment и без него в отдельных случаях.
      КОГДА новый экземпляр после restart принимает trade только с O без comment и повтор CreateOrder(O,E).
      ТОГДА восстанавливается та же заявка и её атрибуция.
      ДОЛЖНЫ оставаться одна identity, исходные source UUID/refs, доказанные aliases и одна классификация fill.
      НЕ ДОЛЖНЫ возникать новый fallback, второй fact или повторный apply.
      Evidence: store-integration — durable linking, component — новая книга без старых maps.
      Unknown raw/NULL проверяется отдельно по DEC-009; эту fixture нельзя подменить заранее доказанным E.
    expected: "Реальный pre-migration E/E source с валидными parents → D3 → stream(O,E), с/без comment → fresh DB-backed book/store → O-only trade без comment + CreateOrder(O,E). Одна identity/payload, source UUID/refs неизменны, canonical entry/exit и один apply; no new fallback. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills"
        path: "internal/trading_robot/position/account_identity_test.go"
      - test: "TestT63TradeReplayDoesNotCreateSegment"
        path: "internal/trading_robot/position/account_identity_test.go"
      - test: "TestT63_AC_REC_007_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-REC-002"
    type: "component, store-integration"
    owner_task: "task-9.1"
    source_group: "G1"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-011", "REQ-DATA-016", "REQ-REC-007"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11LegacyStore"
        subtest: "AC_REC_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11LegacyStore$/^AC_REC_002$'"
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11LegacyRecovery"
        subtest: "AC_REC_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11LegacyRecovery$/^AC_REC_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-REC-002$'"
    proves: ["AC-REC-002", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-011, REQ-REC-007, REQ-DATA-016.
      Уровень: component, store-integration. Роли: recovery, crash.

      ДАНО stream(O,E) по подтверждённой метке/позиции уже durably сохранил связь, финальной order-строки ещё нет.
      КОГДА после crash/restart приходит поздняя запись placement(E).
      ТОГДА поздняя запись объединяется с ранним доказательством.
      ДОЛЖНЫ lookup по O и E дать одну заявку, атрибуция сохраниться, до позднего ответа отсутствуют вымышленные quantity/status.
      НЕ ДОЛЖНЫ O теряться, поздний CreateOrder создавать второй факт или ExecId записываться вместо отсутствующего OrderId.
      Evidence: durable checkpoint подтверждён до остановки; новая книга/store без памяти; сравнение БД до и после поздней записи.
    expected: "Stream(O,E) durably пишет identity/observed fill до placement payload; остановить fixture на подтверждённой границе. Новые components без maps получают поздний placement(E), два typed lookups сходятся, payload появляется один раз, до него нет вымышленных status/quantity. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills"
        path: "internal/trading_robot/position/account_identity_test.go"
      - test: "TestT63RecoveryKeepsSubunitObservedFill"
        path: "internal/trading_robot/position/account_identity_test.go"
      - test: "TestT63_AC_REC_002_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-REC-003"
    type: "component"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-002", "REQ-INV-001", "REQ-REC-001"]
    constraints: ["CON-ARCH-001", "CON-OBS-002", "CON-OWN-001", "CON-SEC-001", "CON-TEST-002"]
    targets:
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11Attribution"
        subtest: "AC_REC_003"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Attribution$/^AC_REC_003$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-REC-003$'"
    proves: ["AC-REC-003", "CON-ARCH-001", "CON-OBS-002", "CON-OWN-001", "CON-SEC-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-REC-001, REQ-INV-001, REQ-DATA-002.
      Уровень: component. Роли: recovery, isolation.

      ДАНО позиции и история A/B; книга A и независимая книга B; transport generation меняется без изменения account.
      КОГДА выполняется восстановление A (light load, heavy restore, GetOrders, GetTrades — отдельные варианты).
      ТОГДА восстанавливаются только данные A с исходной принадлежностью.
      ДОЛЖНЫ book/request scope оставаться A, а успешная чужая сверка не менять reconciled-гейты A.
      НЕ ДОЛЖНЫ B попадать в сегменты A, close менять счёт или смена клиента назначать другой account.
      Evidence: подтверждённая фильтрация persistence отдельно AC-DATA-008; здесь проверяется проводка и применение.
    expected: "Две реальные book instances A/B и одинаковые IDs; light load, heavy restore, GetOrders/GetTrades и transport generation change отдельно. Requests/apply/gates только A, B не попадает в сегмент и не открывает A; не ограничиваться foreign request guard reader-а. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_REC_003_Component"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-REC-004"
    type: "component, store-integration"
    owner_task: "task-9.1"
    source_group: "G1"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-006", "REQ-REC-004", "REQ-REC-009"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11LegacyStore"
        subtest: "AC_REC_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11LegacyStore$/^AC_REC_004$'"
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11LegacyRecovery"
        subtest: "AC_REC_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11LegacyRecovery$/^AC_REC_004$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-REC-004$'"
    proves: ["AC-REC-004", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-REC-004, REQ-DATA-006, REQ-REC-009.
      Уровень: component, store-integration. Роли: recovery, boundary, idempotency.

      ДАНО мигрированная сирота A без родителя с сохранёнными исходными ссылками.
      КОГДА она читается и приходит её точный повтор.
      ТОГДА история доступна, повтор завершается no-op.
      ДОЛЖНЫ оставаться одна исходная строка, те же ссылки и account; account B её не получает.
      НЕ ДОЛЖНЫ создаваться родители/сегменты, применяться fill или меняться reconciled-гейты.
      Evidence: store-integration доказывает чтение/no-op без JOIN-родителя; component — отсутствие apply/gate effects.
    expected: "Настоящая допустимая legacy orphan → migration → source/scoped read и exact repeat через store и book. Fresh snapshot тех же refs/source/aliases/account; no parent, no segment, no fill/gate. Changed и new orphan refusal отдельными controls. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63ProductionBookAcceptsExactOrphanTradeReplayBeforeParentRead"
        path: "internal/trading_robot/position/account_identity_test.go"
      - test: "TestT63_AC_REC_004_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-REC-005"
    type: "store-integration"
    owner_task: "task-9.1"
    source_group: "G1"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-002", "REQ-REC-004", "REQ-REC-005"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11LegacyStore"
        subtest: "AC_REC_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11LegacyStore$/^AC_REC_005$'"
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11LegacyRecovery"
        subtest: "AC_REC_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11LegacyRecovery$/^AC_REC_005$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-REC-005$'"
    proves: ["AC-REC-005", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-REC-005, REQ-REC-004, REQ-ERR-002.
      Уровень: store-integration. Роли: negative, recovery.

      ДАНО legacy-сирота A; повтор меняет attribution или существенное содержимое при прежнем ключе.
      КОГДА он сохраняется как якобы повтор.
      ТОГДА исключение legacy no-op не применяется.
      ДОЛЖЕН быть отказ при противоречии/неподтверждённых новых родителях, исходная строка сохраняется.
      НЕ ДОЛЖНЫ автоматически восстанавливаться ссылки или изменяться владелец/содержимое.
    expected: "Та же migrated orphan: менять attribution/content по одному полю, order/trade отдельно; typed refusal до source/owner/alias изменений. Snapshot исходной history после каждого refusal; соседний валидный typed факт не разрешает enrichment orphan. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_REC_005_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-REC-006"
    type: "store-integration"
    owner_task: "task-9.1"
    source_group: "G1"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-004", "REQ-REC-005"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11LegacyStore"
        subtest: "AC_REC_006"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11LegacyStore$/^AC_REC_006$'"
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11LegacyRecovery"
        subtest: "AC_REC_006"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11LegacyRecovery$/^AC_REC_006$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-REC-006$'"
    proves: ["AC-REC-006", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-REC-005, REQ-DATA-004.
      Уровень: store-integration. Роли: negative, boundary.

      ДАНО отсутствующий trade/order key и несогласованные либо отсутствующие требуемые родители.
      КОГДА выполняется новый INSERT с заявлением вызывающего «legacy».
      ТОГДА действуют обычные проверки новой записи.
      ДОЛЖЕН быть отказ без создания факта; валидная контрольная запись проходит.
      НЕ ДОЛЖНО существовать обхода проверок через входную legacy-пометку.
    expected: "Absent order/trade key + missing/wrong parents и входной legacy flag: обычный refusal, 0 new rows/aliases/parents. Согласованный новый факт того же writer проходит. Marker authority остаётся только у migration. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_REC_006_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-REC-008"
    type: "component, store-integration"
    owner_task: "task-9.3"
    source_group: "G2"
    source_result_r4: "FAIL"
    requirements: ["REQ-ERR-006", "REQ-REC-008", "REQ-REC-009"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/position/book_reconciled_test.go"
        function: "TestT63R11Completeness"
        subtest: "AC_REC_008"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Completeness$/^AC_REC_008$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-REC-008$'"
    proves: ["AC-REC-008", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-REC-008, REQ-REC-009, REQ-ERR-006.
      Уровень: component, store-integration. Роли: recovery, negative, isolation.

      ДАНО активная позиция A с unknown legacy source, сохранёнными aggregates и refs; независимая позиция B
      без такой истории. Новая книга после restart не имеет старых maps; fake snapshot внешне успешен.
      КОГДА выполняется восстановление A и B.
      ТОГДА A получает отказ legacy identity unresolved, B восстанавливается по обычному контракту.
      ДОЛЖНЫ сохраняться история/aggregates/status A и закрытый гейт её robot/symbol; последующие open/close
      сигналы A отклоняются без RPC, в том числе после повторного успешного snapshot и нового restart.
      НЕ ДОЛЖНЫ неполные orders считаться пустым инвентарём, fills A обнуляться, all-reconciled обходить отказ
      или ошибка A глобально блокировать B. Отдельная fixture: unknown история завершённой позиции
      не блокирует другую активную позицию без общих unresolved refs.
      Evidence: test DB — сохранность, component — гейт/spy RPC/диагностика; не только возврат error.
    expected: "Fixture active unknown A + independent B + closed C того же robot/symbol; repeated successful snapshots, late no-op C, fresh restart, ref-only unresolved. A gate false и open/close RPC=0, DB aggregates/status/refs неизменны; B продолжает, closed unrelated unknown не блокирует чистую позицию. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestReconcileFromOrders_KeepsOnlyIncompletePositionGated"
        path: "internal/trading_robot/position/book_reconciled_test.go"
      - test: "TestRecovery_IdentityRefusalContinuesIndependentPosition"
        path: "internal/trading_robot/position/trade_recovery_test.go"
      - test: "TestBook_ReconciledGateBlocksOpenAndClose"
        path: "internal/trading_robot/position/book_reconciled_test.go"
      - test: "TestT63_AC_REC_008_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-ERR-001"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-001", "REQ-FUNC-001", "REQ-FUNC-002", "REQ-STATE-005"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_ERR_001"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_ERR_001$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-001$'"
    proves: ["AC-ERR-001", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005.
      Уровень: component. Роли: negative, boundary.

      ДАНО running-строки A в БД и источник с ошибкой: отсутствует/недоступен каталог, ошибка обхода,
      нечитаемый файл, исчезновение/изменение файла при загрузке; каждый вариант задаётся отдельно.
      КОГДА выполняется bootstrap A.
      ТОГДА ошибка доходит до границы main.
      ДОЛЖНЫ быть ненулевой исход bootstrap, 0 регистраций и 0 запусков supervisor/runners; созданные процессные ресурсы освобождены.
      НЕ ДОЛЖНЫ ошибка трактоваться как пустой набор/config_missing или старый robots.config разрешать запуск.
      Evidence: управляемый файловый адаптер вместо зависящих от прав ОС chmod-тестов; журнал bootstrap и завершения ресурсов.
    expected: "Production adapter/main table missing dir, enumeration error после Stat, unreadable/disappeared/changed file. Старые running A rows не разрешают старт; error до main, 0 registrations/start и закрытие всех уже созданных ресурсов. OS permission-dependent chmod не использовать. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_001_Component"
        path: "internal/di/robot_process_test.go"
      - test: "TestT63ConfigEnumerationAndDiagnostics"
        path: "internal/trading_robot/robot_config_set_test.go"
      - test: "TestT63MainBootstrapLoaderFailureStopsBeforeBuild"
        path: "cmd/trading_robot/main_test.go"
  - id: "VAL-R11-ERR-002"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONF-001", "REQ-ERR-001", "REQ-FUNC-003"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_ERR_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_ERR_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-002$'"
    proves: ["AC-ERR-002", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-003, REQ-ERR-001, REQ-CONF-001.
      Уровень: component. Роли: negative, validation.

      ДАНО выбранный набор A с валидным первым файлом и вторым невалидным: неизвестный strategy_type,
      невалидные типизированные параметры (например запрещённый текущим контрактом start_capital=0), повреждённый YAML или недостоверный account.
      КОГДА выполняется bootstrap.
      ТОГДА весь набор отклоняется до регистрации.
      ДОЛЖНЫ число регистраций и запусков быть 0, исход bootstrap ненулевой; исправная строка из старой БД не запускается.
      НЕ ДОЛЖНЫ порядок файлов, поздняя runner-валидация или объявление файла чужим обходить отказ; проверка не вызывает strategy/RPC.
    expected: "Valid first config + second bad strategy/typed params/YAML/account в обоих порядках; полный bootstrap с существующим running DB robot. Assert error, 0 registration/start/RPC/strategy validation effects; старый config не fallback. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_002_Component"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-ERR-003"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-001", "REQ-FUNC-005"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_ERR_003"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_ERR_003$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-003$'"
    proves: ["AC-ERR-003", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-005, REQ-ERR-001.
      Уровень: component. Роли: negative, determinism.

      ДАНО два разных определения `(A,name)` и ещё один валидный робот A.
      КОГДА загружается набор в любом порядке файлов.
      ТОГДА возникает конфликт конфигурации до записи.
      ДОЛЖНЫ bootstrap завершиться ненулевым исходом и диагностика указать конфликтующую пару/источники.
      НЕ ДОЛЖНЫ применяться ни последнее определение, ни неконфликтующий робот из этого набора.
    expected: "Conflicting same pair и третий валидный robot, все порядки файлов. Main/bootstrap error, pair/source diagnostics, полный registration/start journal пуст; pure loader test может составлять часть evidence, но не заменять caller effects. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_003_Component"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-ERR-004"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-001", "REQ-FUNC-004"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_ERR_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_ERR_004$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-004$'"
    proves: ["AC-ERR-004", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-004, REQ-ERR-001.
      Уровень: component. Роли: error, partial-state.

      ДАНО полностью валидный набор; первая регистрация завершилась, следующая получает сбой хранения.
      КОГДА bootstrap обрабатывает этот сбой.
      ТОГДА запуск прерывается до supervisor/runners.
      ДОЛЖНЫ быть ненулевой исход и освобождение процессных ресурсов; оставшиеся регистрации не продолжаются после отказа.
      НЕ ДОЛЖНЫ уже сохранённые регистрации объявляться доказательством успешного bootstrap; общий rollback пакета не требуется.
      Evidence: fault injection на определённой регистрации, снимок допустимой частичной записи, журнал стартов=0.
    expected: "Первый ensure реально commit, второй injected DB failure, третий не вызывается. Startup error, частичная первая регистрация допустима, supervisor/runners=0, ресурсы cleanup; не требовать нового package rollback. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_004_Component"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-ERR-006"
    type: "component"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-002", "REQ-FUNC-012", "REQ-INV-004"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11Attribution"
        subtest: "AC_ERR_006"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Attribution$/^AC_ERR_006$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-006$'"
    proves: ["AC-ERR-006", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-012, REQ-ERR-002, REQ-INV-004.
      Уровень: component. Роли: negative, identity.

      ДАНО локальная заявка R1/position1 и валидная метка R2/position2 того же account A.
      КОГДА событие проходит order apply либо trade live/recovery путь (отдельные случаи одного конфликта).
      ТОГДА атрибуция отклоняется до применения.
      ДОЛЖНЫ aliases, обе позиции, fills и гейты остаться прежними, а конфликт диагностироваться.
      НЕ ДОЛЖЕН приоритет comment/order или fallback молча выбрать удобного владельца.
    expected: "Persist R1/P1 и R2/P2 того же account, local order первого + валидная метка второго. Order apply, trade live/recovery отдельно, ранний и существующий segment: conflict reaches caller, snapshots обоих P/aliases/fills/gates/maps неизменны. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63AttributionBeforeEffects"
        path: "internal/trading_robot/position/account_identity_test.go"
  - id: "VAL-R11-ERR-007"
    type: "component, store-integration"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-004", "REQ-DATA-016", "REQ-ERR-002"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11Attribution"
        subtest: "AC_ERR_007"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Attribution$/^AC_ERR_007$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-007$'"
    proves: ["AC-ERR-007", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-ERR-002, REQ-CONC-004, REQ-DATA-016.
      Уровень: component, store-integration. Роли: negative, identity.

      ДАНО доказательства IDs указывают на разные заявки A; comment выглядит валидным для одной из них.
      КОГДА выполняется resolve/apply через live или recovery.
      ТОГДА неоднозначность остаётся конфликтом.
      ДОЛЖНЫ быть различимый conflict и неизменные заявки/aliases/позиции/гейты.
      НЕ ДОЛЖНЫ обновляться оба кандидата, случайная первая строка или выполняться обход через comment/retry.
      Evidence: store-integration — неоднозначный lookup без записи; component — потребитель не превращает conflict в fallback.
    expected: "Два persisted кандидата + валидный comment одному: typed lookup conflict и live/recovery consumer refusal без fallback/retry. Fresh snapshots обеих identity/positions, positive unambiguous control. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63AttributionBeforeEffects"
        path: "internal/trading_robot/position/account_identity_test.go"
      - test: "TestT63_AC_ERR_007_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-ERR-008"
    type: "component"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-002", "REQ-ERR-003", "REQ-FUNC-012"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11Attribution"
        subtest: "AC_ERR_008"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Attribution$/^AC_ERR_008$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-008$'"
    proves: ["AC-ERR-008", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-ERR-002, REQ-ERR-003, REQ-FUNC-012.
      Уровень: component. Роли: error, negative.

      ДАНО сбой чтения локальной заявки; независимого подтверждения всех нужных identity также нет.
      КОГДА приходит событие, для которого требуется эта атрибуция.
      ТОГДА оно не применяется как доказанно известное.
      ДОЛЖНЫ диагностика различать доступность и not-found, а факты/гейты оставаться прежними.
      НЕ ДОЛЖНЫ неподтверждённая метка, случайный scope или default разрешить запись; existing conflict не маскируется outage.
    expected: "Inject lookup infrastructure error при наличии внешне валидного comment и preexisting gate. Assert wrapped original error, unavailable diagnostic, no persistence/apply/gate/map effect; not-found+confirmed parent и identity-conflict отдельные outcomes. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63AttributionBeforeEffects"
        path: "internal/trading_robot/position/account_identity_test.go"
      - test: "TestApplyTrade_AttributeLoopbackOnErr"
        path: "internal/trading_robot/position/trade_apply_test.go"
  - id: "VAL-R11-ERR-009"
    type: "component"
    owner_task: "task-9.7"
    source_group: "G8"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-003", "REQ-ERR-004"]
    constraints: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/di/account_identity_integration_test.go"
        function: "TestT63R11RetryLifecycle"
        subtest: "AC_ERR_009"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11RetryLifecycle$/^AC_ERR_009$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-009$'"
    proves: ["AC-ERR-009", "CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-ERR-004, REQ-COMP-003.
      Уровень: component. Роли: error, external-effect.

      ДАНО согласованная команда A; fake broker принял заявку, затем order persistence возвращает ошибку.
      КОГДА результат проходит цепочку executor → фасад.
      ТОГДА применяется существующая критическая эскалация своего робота.
      ДОЛЖНЫ быть один брокерский вызов, критический неуспешный результат и наблюдаемый stop своего runner/воркера.
      НЕ ДОЛЖНЫ ошибка считаться duplicate, отсутствие локальной записи — доказанным отсутствием заявки, или выполняться повторный Place из-за этого сбоя.
      Evidence: fake broker записывает внешний эффект; проверяется остановка, а не только вызов error callback.
    expected: "Fake Place принимает ровно одну заявку, order persistence fails, результат идёт через настоящий facade/async worker. Проверить Critical и наблюдаемое завершение своего worker/runner, 0 second Place; accepted external effect остаётся recorded, чужой robot работает. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_009_Component"
        path: "internal/di/account_identity_integration_test.go"
  - id: "VAL-R11-ERR-010"
    type: "component"
    owner_task: "task-9.7"
    source_group: "G8"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-004"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/trading_robot/position/trade_apply_test.go"
        function: "TestT63R11RetryWait"
        subtest: "AC_ERR_010"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11RetryWait$/^AC_ERR_010$'"
      - path: "internal/di/account_identity_integration_test.go"
        function: "TestT63R11RetryLifecycle"
        subtest: "AC_ERR_010"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11RetryLifecycle$/^AC_ERR_010$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-010$'"
    proves: ["AC-ERR-010", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-ERR-004.
      Уровень: component. Роли: error, recovery.

      ДАНО trade A с подтверждённой атрибуцией; один persistence-сбой и следующий успех внутри текущего bounded бюджета.
      КОГДА проходит обработка trade с retry.
      ТОГДА сохраняется один факт.
      ДОЛЖНЫ быть одна успешная запись и отсутствие fatal process stop.
      НЕ ДОЛЖНЫ создаваться дубли, новый независимый retry budget или false replay вместо записи.
      Evidence: fake clock/управляемое ожидание, заданная последовательность отказ → успех.
    expected: "Production ApplyTrade с известной attribution, fake store returns infra error→Inserted в заданном существующем бюджете; controlled wait. Assert attempts=2, committed fact/apply=1, root/worker alive и health без false fatal; CompatibleReplay отдельно, не вместо success. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_010_Component"
        path: "internal/trading_robot/position/account_identity_test.go"
  - id: "VAL-R11-ERR-011"
    type: "component"
    owner_task: "task-9.7"
    source_group: "G8"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-004"]
    constraints: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/position/trade_apply_test.go"
        function: "TestT63R11RetryWait"
        subtest: "AC_ERR_011"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11RetryWait$/^AC_ERR_011$'"
      - path: "internal/di/account_identity_integration_test.go"
        function: "TestT63R11RetryLifecycle"
        subtest: "AC_ERR_011"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11RetryLifecycle$/^AC_ERR_011$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-011$'"
    proves: ["AC-ERR-011", "CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-ERR-004.
      Уровень: component. Роли: error, terminal.

      ДАНО все попытки trade persistence в текущем ограниченном бюджете завершаются инфраструктурной ошибкой, ctx ещё жив.
      КОГДА бюджет исчерпан.
      ТОГДА срабатывает существующая fatal process escalation.
      ДОЛЖНЫ остановиться процессные trading workers/loop в offline-сборке и установиться существующий признак деградации trade lens.
      НЕ ДОЛЖНЫ только log/error callback считаться остановкой или запуститься бесконечные retries.
      Evidence: fake clock, число попыток соответствует настроенному бюджету, наблюдаемое завершение loop.
    expected: "Production DI builder с fake external feed и store, все configured attempts infra fail. Дождаться штатного fatal callback→root cancel→фактического workers/loop completion; TradeLensOK=false и конечный attempts. Не вызывать StopCancel вручную как trigger. DI fixture до запуска использует существующий Book.SetTradeStore со scripted failing store; callbacks общего builder не заменяются. Бюджет задаётся существующим cfg.Recovery/SetTradeRecoveryBudget. Private controlled waiter проверяется в position package; public test API не добавляется. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_011_Component"
        path: "internal/di/account_identity_integration_test.go"
  - id: "VAL-R11-ERR-012"
    type: "component"
    owner_task: "task-9.7"
    source_group: "G8"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-004", "REQ-ERR-005"]
    constraints: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/position/trade_apply_test.go"
        function: "TestT63R11RetryWait"
        subtest: "AC_ERR_012"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11RetryWait$/^AC_ERR_012$'"
      - path: "internal/di/account_identity_integration_test.go"
        function: "TestT63R11RetryLifecycle"
        subtest: "AC_ERR_012"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11RetryLifecycle$/^AC_ERR_012$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-012$'"
    proves: ["AC-ERR-012", "CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-ERR-005, REQ-ERR-004.
      Уровень: component. Роли: cancellation, lifecycle.

      ДАНО обработчик ждёт повтор trade persistence после первой инфраструктурной ошибки.
      КОГДА контекст отменяется до исчерпания бюджета.
      ТОГДА обработка завершается как штатный shutdown.
      ДОЛЖНЫ прекратиться попытки и завершиться принадлежащие операции ресурсы.
      НЕ ДОЛЖНЫ появиться новый account conflict или false fatal persist/readiness degradation от самой отмены.
      Evidence: барьер входа в ожидание → cancel → подтверждённое завершение, без sleep.
    expected: "Controlled retry waiter сообщает entering wait после первого persistence error; cancel до освобождения barrier. Настоящий ApplyTrade завершается по ctx, attempt count не растёт, 0 false fatal/degrade, принадлежащие goroutines завершены. Placement cancellation сохраняется отдельной regression. Controlled waiter внедряется напрямую из position package tests до запуска; DI часть проверяет штатную cancellation/cleanup связь на существующих public boundaries. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_012_Component"
        path: "internal/di/account_identity_integration_test.go"
  - id: "VAL-R11-ERR-013"
    type: "component"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-001", "REQ-ERR-005", "REQ-FUNC-004"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_ERR_013"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_ERR_013$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-013$'"
    proves: ["AC-ERR-013", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-ERR-005, REQ-FUNC-004, REQ-ERR-001.
      Уровень: component. Роли: recovery, validation.

      ДАНО предыдущий bootstrap отклонён; источник исправлен, часть регистраций могла сохраниться ранее.
      КОГДА выполняется новый bootstrap.
      ТОГДА весь выбранный набор проверяется заново.
      ДОЛЖНЫ быть применены только проверенные определения с сохранением UUID существующих пар и обычным запуском разрешённых роботов.
      НЕ ДОЛЖНЫ кеш прошлой проверки или наличие DB-строки позволять пропустить валидацию файла.
    expected: "Rejected bootstrap → исправленный источник → новый полный Load/Validate/Apply, включая частично сохранённую первую registration предыдущего отказа. UUID сохранён, новые проверенные параметры применены, разрешённые runners стартуют; stale snapshot не переиспользовать. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_013_Component"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-ERR-014"
    type: "component, store-integration"
    owner_task: "task-9.3"
    source_group: "G2"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-016", "REQ-ERR-002", "REQ-ERR-006", "REQ-REC-008"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/position/book_reconciled_test.go"
        function: "TestT63R11Completeness"
        subtest: "AC_ERR_014"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Completeness$/^AC_ERR_014$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-014$'"
    proves: ["AC-ERR-014", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-016, REQ-REC-008, REQ-ERR-006, REQ-ERR-002.
      Уровень: component, store-integration. Роли: negative, identity, isolation.

      ДАНО unknown legacy raw=X/NULL или empty в account A; вход O=Y/E=X либо O=X/E=Z;
      отдельно — O-only trade X. Все необходимые parents валидны. H1/H2 из BLOCKER-002 дают одинаковые
      сохранённые данные. Проверяются вызовы lookup/evidence/CreateOrder/trade intake, с comment и без него;
      в одной fixture уже есть typed candidate, в другой его нет.
      КОГДА операция пытается разрешить/использовать эти IDs.
      ТОГДА возвращается legacy identity unresolved, а не not-found, replay success или разрешение merge.
      ДОЛЖНЫ остаться прежними строки, aliases, refs, fills, aggregates и гейты; диагностируется причина.
      НЕ ДОЛЖНЫ comment, единственный candidate, retry или одинаковые parents разрешить link/insert/apply.
      Evidence: снимок до/после и spy caller effects; валидная контрольная операция с непересекающимися IDs
      и той же операцией другого account проходит. Ошибка не попадает в transient persist retry/fatal.
    expected: "Соединить real migrated H1/H2 NULL/empty source с component paths: O=Y/E=X, O=X/E=Z, O-only trade; known candidate/no candidate, comment/no comment. Каждый lookup/evidence/create/intake refusal до effects; no retry/fatal, полные snapshots и независимые controls. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestRecovery_IdentityRefusalContinuesIndependentPosition"
        path: "internal/trading_robot/position/trade_recovery_test.go"
      - test: "TestReconcileFromOrders_KeepsOnlyIncompletePositionGated"
        path: "internal/trading_robot/position/book_reconciled_test.go"
      - test: "TestT63_AC_ERR_014_Store"
        path: "internal/store/order_identity_store_test.go"
      - test: "TestT63SourceMarkerRefusal"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-ERR-015"
    type: "component"
    owner_task: "task-9.3"
    source_group: "G2"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-006", "REQ-INV-004"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/trading_robot/executor/executor_test.go"
        function: "TestT63R11LegacyPreRPC"
        subtest: "AC_ERR_015"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/executor -run '^TestT63R11LegacyPreRPC$/^AC_ERR_015$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-ERR-015$'"
    proves: ["AC-ERR-015", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-ERR-006, REQ-INV-004.
      Уровень: component. Роли: negative, security.

      ДАНО валидная команда open/close существующей позиции с unknown legacy history; fake store возвращает
      соответствующий отказ после проверки account/parents, fake placer считает вызовы.
      КОГДА команда напрямую передаётся executor в обход facade gate.
      ТОГДА отказ возвращается до RPC.
      ДОЛЖНЫ сохраняться состояние/история и диагностическая причина; контрольная команда независимой позиции проходит.
      НЕ ДОЛЖНЫ отправляться Place, создаваться новый payload или повторяться отказ как transient DB error.
      Evidence: fake identity reader/placer, точные counts; post-RPC persistence failure отдельно сохраняет AC-ERR-009.
    expected: "Direct executor open и close existing unknown P: persisted account/parents check, затем legacy refusal и 0 Place. Independent position positive control проходит. Spy snapshots/no new payload и no transient retry; текущий single case расширить, не менять policy. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_ERR_015_Component"
        path: "internal/trading_robot/executor/executor_test.go"
  - id: "VAL-R11-CONF-001"
    type: "contract"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONF-001", "REQ-CONF-004", "REQ-DATA-002"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_CONF_001"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_CONF_001$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONF-001$'"
    proves: ["AC-CONF-001", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONF-001, REQ-CONF-004, REQ-DATA-002.
      Уровень: contract. Роли: boundary, negative.

      ДАНО valid config кроме одного account-дефекта: нет robot.account_id, пустая строка, nil robot config,
      отсутствует/пуст FINAM_ACCOUNT_ID, либо robot account скрыт только внутри strategy config.
      КОГДА конфигурация проверяется на loader/service/bootstrap границе.
      ТОГДА соответствующий запуск/регистрация отвергается до эффекта.
      ДОЛЖНЫ быть различимый validation outcome и 0 регистраций/RPC в вызывающем контуре.
      НЕ ДОЛЖЕН доступный другой источник account подставляться вместо обязательного поля.
    expected: "Missing/empty/nil robot config, missing/empty process account, account только внутри strategy config: loader/service/bootstrap matrix до effects. Проверить отсутствие env/default coercion, valid explicit string control; nil не паника. Валидный foreign YAML штатно пропускается, не вызывает bootstrap error. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONF_001_Contract"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-CONF-002"
    type: "contract"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONF-002", "REQ-INV-002"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_CONF_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_CONF_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONF-002$'"
    proves: ["AC-CONF-002", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONF-002, REQ-INV-002.
      Уровень: contract. Роли: positive, boundary.

      ДАНО допустимые локальным контрактом значения `00123`, `AbC`, `abc`, `0` без пробелов.
      КОГДА они проходят загрузку, сервисную передачу и сериализацию identity.
      ТОГДА сохраняются исходные строки.
      ДОЛЖНЫ `AbC`/`abc` и `00123`/`123` оставаться разными компонентами ключа.
      НЕ ДОЛЖНЫ происходить numeric coercion, lower/upper-case normalization или trim. RPC для синтетических IDs не выполняется.
    expected: "Opaque строки 00123, AbC и прочие исходные параметры AC проходят loader→service→storage serialization без trim/case/number conversion. Fresh reads и request fields дословны; broker fake. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONF_002_Contract"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-CONF-003"
    type: "contract"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONF-002"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_CONF_003"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_CONF_003$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONF-003$'"
    proves: ["AC-CONF-003", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONF-002.
      Уровень: contract. Роли: negative, boundary.

      ДАНО account с начальным, конечным или внутренним пробелом, tab, newline либо Unicode-пробельным символом.
      КОГДА каждый вариант проходит loader и прямую сервисную валидацию.
      ТОГДА он отклоняется одинаково.
      ДОЛЖЕН быть validation error без регистрации.
      НЕ ДОЛЖНА строка молча нормализоваться в другой допустимый account.
    expected: "Whitespace Unicode/internal/leading/trailing cases из AC через loader и direct service; один общий validator, различимый refusal и 0 writes. Валидный opaque control проходит. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONF_003_Contract"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-CONF-005"
    type: "contract"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONF-003"]
    constraints: ["CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_CONF_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_CONF_005$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-CONF-005$'"
    proves: ["AC-CONF-005", "CON-CONF-001", "CON-CONF-002", "CON-ERR-001", "CON-ERR-002", "CON-LIFE-001", "CON-LIFE-002", "CON-OBS-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-CONF-003.
      Уровень: contract. Роли: negative, boundary.

      ДАНО пустое name, строка с краевыми пробелами либо 256 символов.
      КОГДА выполняется загрузка/сервисная регистрация.
      ТОГДА значение отклоняется.
      ДОЛЖЕН быть validation outcome без записи.
      НЕ ДОЛЖНЫ trim, префиксирование или усечение создавать другую identity.
    expected: "Name empty/outer whitespace/256 Unicode в loader и direct registration; error до persistence. DB count и history неизменны; 255-rune control проходит, bytes не использовать как length. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_CONF_005_Contract"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-OBS-001"
    type: "store-integration"
    owner_task: "task-9.7"
    source_group: "G9"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-INV-001", "REQ-OBS-001", "REQ-OBS-004"]
    constraints: ["CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/monitoring/metrics_test.go"
        function: "TestT63R11ScopedMetrics"
        subtest: "AC_OBS_001"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/monitoring -run '^TestT63R11ScopedMetrics$/^AC_OBS_001$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-OBS-001$'"
    proves: ["AC-OBS-001", "CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-OBS-001, REQ-OBS-004, REQ-INV-001.
      Уровень: store-integration. Роли: observability, isolation.

      ДАНО A и B с разными известными количествами robots/runs/positions по статусам и отдельные коллекторы их процессов.
      КОГДА выполняется сбор обоих коллекторов.
      ТОГДА публикуются раздельные значения account.
      ДОЛЖНЫ все DB gauges равняться независимо подсчитанным строкам своего счёта; ни одно чтение не возвращает глобальный набор в runtime.
      НЕ ДОЛЖЕН глобальный count публиковаться под label A или B.
      Evidence: реальные запросы к тестовой БД и собранные серии, fixtures с неравными counts исключают случайное совпадение.
    expected: "A/B fixtures с различным числом robots/runs/positions и всех status labels. Gather оба scoped registry: каждое gauge отражает только свой набор, одинаковые local name/symbol и broker IDs при разных robot UUID; сравнить реальные series с DB snapshot. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_OBS_001_Store"
        path: "internal/monitoring/metrics_test.go"
  - id: "VAL-R11-OBS-002"
    type: "component"
    owner_task: "task-9.7"
    source_group: "G9"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-OBS-001", "REQ-OBS-004"]
    constraints: ["CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/monitoring/metrics_test.go"
        function: "TestT63R11ScopedMetrics"
        subtest: "AC_OBS_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/monitoring -run '^TestT63R11ScopedMetrics$/^AC_OBS_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-OBS-002$'"
    proves: ["AC-OBS-002", "CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-OBS-001, REQ-OBS-004.
      Уровень: component. Роли: observability, lifecycle.

      ДАНО успешный сбор содержит статус с ненулевым count, следующий снимок того же account не содержит таких строк.
      КОГДА выполняется следующий успешный сбор.
      ТОГДА старое ненулевое значение исчезает.
      ДОЛЖНА серия стать 0 либо удалиться по действующему контракту конкретного gauge; общий count уменьшается по данным.
      НЕ ДОЛЖНА оставаться stale серия; series другого account не очищаются.
      Evidence: два детерминированных снимка, проверка exposition и принятого lifecycle каждого коллектора.
    expected: "Для каждой затронутой collector family: состояние появилось→status change/terminal→исчезновение/decrease membership→повторный Collect. Проверить reset/delete stale series, новое пустое состояние и независимый account B. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_OBS_002_Component"
        path: "internal/monitoring/metrics_test.go"
  - id: "VAL-R11-OBS-004"
    type: "contract"
    owner_task: "task-9.6"
    source_group: "G7"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-OBS-003", "REQ-SEC-002"]
    constraints: ["CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11Bootstrap"
        subtest: "AC_OBS_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11Bootstrap$/^AC_OBS_004$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-OBS-004$'"
    proves: ["AC-OBS-004", "CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-OBS-003, REQ-SEC-002.
      Уровень: contract. Роли: observability, negative.

      ДАНО по одному воспроизводимому исходу: skip foreign, empty set, source/validation error, forbidden start, identity/content conflict.
      КОГДА контур формирует диагностическую запись каждого исхода.
      ТОГДА причины различимы и соответствуют фактическому результату.
      ДОЛЖНЫ известные account, локальное name и UUID передаваться отдельными полями; supervisor mismatch — error инварианта.
      НЕ ДОЛЖНЫ запись об успехе маскировать отказ или отображаемая подпись заменять структурную identity.
    expected: "Таблица diagnostic outcomes skip foreign, empty set, source/validation error, forbidden start, identity/content conflict из AC: безопасные account/name/UUID + reason, соответствующий настоящий effect/no-effect. Reuse уже достаточных loader captures без повторного объявления FVER013 open. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_OBS_004_Contract"
        path: "internal/di/robot_process_test.go"
      - test: "TestT63ApplyPublishesSnapshotDiagnosticsBeforeEmptyReturn"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-OBS-005"
    type: "contract"
    owner_task: "task-9.7"
    source_group: "G9"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-003", "REQ-OBS-002", "REQ-OBS-004"]
    constraints: ["CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/monitoring/metrics_test.go"
        function: "TestT63R11ScopedMetrics"
        subtest: "AC_OBS_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/monitoring -run '^TestT63R11ScopedMetrics$/^AC_OBS_005$'"
      - path: "internal/di/account_identity_integration_test.go"
        function: "TestT63R11ProcessLifecycle"
        subtest: "AC_OBS_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11ProcessLifecycle$/^AC_OBS_005$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-OBS-005$'"
    proves: ["AC-OBS-005", "CON-OBS-001", "CON-OBS-002", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-OBS-004, REQ-OBS-002, REQ-COMP-003.
      Уровень: contract. Роли: observability, compatibility.

      ДАНО действующий набор изменяемых account/robot метрик и lifecycle их владельцев.
      КОГДА штатные production-пути emit/update/clear выполняются в offline-сборке.
      ТОГДА сохраняются опубликованные names/types/labels и семантика обновления.
      ДОЛЖНЫ descriptors сохранять account-контракт, gauges очищаться при удалении владельца, counters/histograms отражать соответствующие события;
      существующие health degrade/re-arm сохраняются на прежних основаниях.
      НЕ ДОЛЖНЫ появляться order/trade/position/request ID labels, series чужого счёта или новый readiness gate по отдельному роботу.
      Evidence: descriptors и значения через реальные writers, а не одна регистрация метрик; регрессионные cases применимых collector/health контрактов.
    expected: "Сверить metric descriptors/labels и штатные update/reset/degrade/re-arm пути через assembly callbacks/events, не только прямой recorder call. Gather после lifecycle boundaries; scoped DB series и существующие unscoped contract по точному AC сохраняются. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_OBS_005_Contract"
        path: "internal/monitoring/metrics_test.go"
  - id: "VAL-R11-COMP-001"
    type: "e2e-offline"
    owner_task: "task-9.7"
    source_group: "G9"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-001", "REQ-DOC-001"]
    constraints: ["CON-COMP-001", "CON-DATA-004", "CON-DATA-013", "CON-DOC-001", "CON-ERR-003", "CON-TEST-001", "CON-TEST-003"]
    targets:
      - path: "internal/di/account_identity_integration_test.go"
        function: "TestT63R11ProcessLifecycle"
        subtest: "AC_COMP_001"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11ProcessLifecycle$/^AC_COMP_001$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-COMP-001$'"
    proves: ["AC-COMP-001", "CON-COMP-001", "CON-DATA-004", "CON-DATA-013", "CON-DOC-001", "CON-ERR-003", "CON-TEST-001", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-COMP-001, REQ-DOC-001.
      Уровень: e2e-offline. Роли: compatibility, migration.

      ДАНО старая схема/fixtures в тестовой БД и offline-модель остановленных writers.
      КОГДА выполняется процедура D1 до запуска нового совместимого контура.
      ТОГДА порядок остановка/запрет рестарта → backup и проверка восстановления → миграции/проверки → новые YAML → новый runtime выдержан.
      ДОЛЖНЫ данные пройти проверки сохранности, новый контур загрузить account identity, а evidence содержать проверенное восстановление backup в изолированной тестовой БД.
      НЕ ДОЛЖНЫ старые writers работать во время изменения схемы; live binary и broker RPC не запускаются.
      Evidence: журнал порядка, проверка управляющих шагов runbook и offline-зависимости вместо торгового процесса; production deployment не выполняется.
    expected: "Сохранить реальный dump/restore, stop/start guard и migrations; после проверок реально загрузить restored account identity новой offline production-сборкой. Ordered journal + assertions runtime reads, не ручное добавление fake-start строки. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_COMP_001_Offline"
        path: "internal/di/account_identity_integration_test.go"
  - id: "VAL-R11-COMP-003"
    type: "store-integration, static"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-002", "REQ-INV-005"]
    constraints: ["CON-COMP-001", "CON-DATA-004", "CON-DATA-013", "CON-DOC-001", "CON-ERR-003", "CON-TEST-001", "CON-TEST-003"]
    targets:
      - path: "internal/store/account_identity_migration_test.go"
        function: "TestT63R11MigrationContracts"
        subtest: "AC_COMP_003"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11MigrationContracts$/^AC_COMP_003$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-COMP-003$'"
    proves: ["AC-COMP-003", "CON-COMP-001", "CON-DATA-004", "CON-DATA-013", "CON-DOC-001", "CON-ERR-003", "CON-TEST-001", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-COMP-002, REQ-INV-005.
      Уровень: store-integration, static. Роли: compatibility, negative.

      ДАНО новая схема с одинаковыми name/broker IDs на A/B, несовместимыми со старой глобальной уникальностью.
      КОГДА оценивается/репетируется откат к старому контракту.
      ТОГДА несовместимость обнаруживается до разрешения старого runtime.
      ДОЛЖНЫ сохраняться исходные данные и явный отказ такого отката; runbook описывает восстановление совместимого состояния.
      НЕ ДОЛЖНЫ ради отката удаляться, переименовываться или переатрибутироваться факты.
      Evidence: store-integration — фактические данные/конфликт; static — запрет запуска и порядок восстановления в D1.
    expected: "Новая schema с same name/O/E/trade IDs на A/B: фактический Down/preflight refusal без изменения полного snapshot; operator gate остаётся closed, runbook restore/forward-fix неизменен. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_COMP_003_Store"
        path: "internal/store/account_identity_migration_test.go"
  - id: "VAL-R11-COMP-004"
    type: "component, store-integration"
    owner_task: "task-9.1"
    source_group: "G1"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-003", "REQ-REC-009"]
    constraints: ["CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/store/order_identity_store_test.go"
        function: "TestT63R11LegacyStore"
        subtest: "AC_COMP_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11LegacyStore$/^AC_COMP_004$'"
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11LegacyRecovery"
        subtest: "AC_COMP_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11LegacyRecovery$/^AC_COMP_004$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-COMP-004$'"
    proves: ["AC-COMP-004", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-008", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-SCOPE-001", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-COMP-003, REQ-REC-009.
      Уровень: component, store-integration. Роли: compatibility, idempotency.

      ДАНО уже decimal-сохраняемые quantities; известные entry/exit aliases; заполнение 1.25, затем 1.5, затем устаревшее 1.25.
      КОГДА scoped persistence и последующий пересчёт известных trade facts проходят те же операции после t-63.
      ТОГДА сохраняются точность и действующие формулы.
      ДОЛЖЕН итоговый filled quantity равняться 1.5 без усечения; повтор известного trade не меняет агрегаты;
      классификация одинакова по доказанным aliases, UUID comments сохранены.
      НЕ ДОЛЖНЫ account-изменения добавлять второго автора финансовых агрегатов или менять стратегию/формулу/lease/retry policy.
      Evidence: store-integration — точные decimal значения; component — неизменные результаты выбранных baseline fixtures.
      Непереведённый int64 broker DTO не объявляется исправленным: его полный repair остаётся t-58.
    expected: "Persist order fill 1.25→1.5→старое 1.25, canonical entry/exit trades через proved aliases, fresh recalc и replay. Filled=1.5, точные baseline financial aggregates без второго apply; int64 broker DTO repair не включать. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_COMP_004_Component"
        path: "internal/trading_robot/position/account_identity_test.go"
      - test: "TestT63_AC_COMP_004_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-COMP-005"
    type: "e2e-offline"
    owner_task: "task-9.7"
    source_group: "G9"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-004", "REQ-DATA-009", "REQ-FUNC-008", "REQ-INV-001", "REQ-REC-001"]
    constraints: ["CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/di/account_identity_integration_test.go"
        function: "TestT63R11ProcessLifecycle"
        subtest: "AC_COMP_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11ProcessLifecycle$/^AC_COMP_005$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-COMP-005$'"
    proves: ["AC-COMP-005", "CON-ARCH-001", "CON-ARCH-002", "CON-CONC-003", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001.
      Уровень: e2e-offline. Роли: compatibility, isolation, recovery.

      ДАНО независимые process-сборки A/B с общей тестовой БД, одинаковыми local name и broker IDs, разными подтверждёнными владельцами.
      КОГДА выполняется полный известный поток bootstrap → команда → fake broker event → persistence → restart/recovery.
      ТОГДА каждый процесс работает только со своим счётом.
      ДОЛЖНЫ robots/positions/orders/trades/runs/leases и gauges оставаться раздельными; каждый account получает свой известный факт ровно один раз.
      НЕ ДОЛЖЕН успех только robots/positions части считаться полной приёмкой без D3/live/recovery.
      Evidence: независимые containers/instances без общей памяти, полный снимок БД и журнал RPC; raw unresolved trades, net/reconciliation и risk admission не включены.
    expected: "Две независимые production-сборки A/B общей disposable DB; bootstrap→open/close command→fake broker accepted response/events→orders/trades persist→полный stop→fresh builders/recovery. Same local names/IDs, отдельные robots/positions/orders/trades/runs/leases/gauges, one fact/account, RPC journal. Подменять только внешние feeds/services. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_COMP_005_Offline"
        path: "internal/di/account_identity_integration_test.go"
      - test: "TestT63Task65ProductionAssembliesAreAccountScoped"
        path: "internal/di/account_identity_integration_test.go"
  - id: "VAL-R11-SEC-001"
    type: "contract"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-INV-004", "REQ-REC-001", "REQ-SEC-001"]
    constraints: ["CON-ARCH-001", "CON-OBS-002", "CON-OWN-001", "CON-SEC-001", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11StreamScope"
        subtest: "AC_SEC_001"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11StreamScope$/^AC_SEC_001$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-SEC-001$'"
    proves: ["AC-SEC-001", "CON-ARCH-001", "CON-OBS-002", "CON-OWN-001", "CON-SEC-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-SEC-001, REQ-INV-004, REQ-REC-001.
      Уровень: contract. Роли: security, negative.

      ДАНО запрос/подписка A; Order.AccountId либо AccountTrade.AccountId содержит B или пустое обязательное значение.
      КОГДА обрабатывается payload в live либо GetOrders/GetTrades recovery (все четыре пути обязательны).
      ТОГДА он отклоняется до преобразования в доверенный факт A.
      ДОЛЖНЫ диагностика сообщать несогласованность, а downstream apply/store/gate calls отсутствовать.
      НЕ ДОЛЖЕН адаптер маскировать payload присвоением account подписки.
    expected: "Order/Trade payload foreign и empty mandatory account × live/GetOrders/GetTrades; guard до conversion, delivery/apply/store/gate spies=0, безопасная диагностика; valid payload каждого пути positive control. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_SEC_001_Contract"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-SEC-002"
    type: "contract"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-REC-001", "REQ-SEC-001"]
    constraints: ["CON-ARCH-001", "CON-OBS-002", "CON-OWN-001", "CON-SEC-001", "CON-TEST-002"]
    targets:
      - path: "internal/di/robot_process_test.go"
        function: "TestT63R11StreamScope"
        subtest: "AC_SEC_002"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/di -run '^TestT63R11StreamScope$/^AC_SEC_002$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-SEC-002$'"
    proves: ["AC-SEC-002", "CON-ARCH-001", "CON-OBS-002", "CON-OWN-001", "CON-SEC-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-SEC-001, REQ-REC-001.
      Уровень: contract. Роли: security, positive.

      ДАНО форма протокола без account payload, например order state без вложенного Order, и проверенная подписка A.
      КОГДА событие конвертируется до и после смены поколения транспорта.
      ТОГДА account выводится из той же проверенной подписки A.
      ДОЛЖЕН event scope оставаться A; fixture подтверждает допустимость отсутствия payload account.
      НЕ ДОЛЖНЫ произвольный вызывающий аргумент, global env или новый клиент переатрибутировать событие B.
    expected: "Допустимая OrderState форма без вложенного account payload до/после controlled generation replacement. Event принадлежит проверенной подписке A, arbitrary caller/global default не меняют его на B. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_SEC_002_Contract"
        path: "internal/di/robot_process_test.go"
  - id: "VAL-R11-SEC-003"
    type: "component, store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONC-002", "REQ-CONF-004", "REQ-FUNC-008", "REQ-INV-004", "REQ-SEC-002"]
    constraints: ["CON-CONC-001", "CON-LIFE-002", "CON-OBS-002", "CON-SEC-002", "CON-TEST-002"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_SEC_003"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_SEC_003$'"
      - path: "internal/trading_robot/supervisor/runner_test.go"
        function: "TestT63R11RunnerScope"
        subtest: "AC_SEC_003"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/supervisor -run '^TestT63R11RunnerScope$/^AC_SEC_003$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-SEC-003$'"
    proves: ["AC-SEC-003", "CON-CONC-001", "CON-LIFE-002", "CON-OBS-002", "CON-SEC-002", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-008, REQ-INV-004, REQ-CONC-002, REQ-SEC-002, REQ-CONF-004.
      Уровень: component, store-integration. Роли: security, negative.

      ДАНО реальная строка robot B с прежним run; процесс A получает объект с его UUID, но AccountID=A.
      КОГДА вызывается acquire/start этого объекта.
      ТОГДА сохранённый владелец препятствует чужому действию.
      ДОЛЖЕН быть отказ до cleanup/нового run/lease/runner; исходный run B неизменён.
      НЕ ДОЛЖНЫ подставленный AccountID или повторная проверка только памяти пропускать чужой UUID.
      Evidence: store-integration проверяет записи; component отдельно подаёт честный AccountID=B на runner boundary и также получает отказ до старта.
    expected: "Сохранить store forged-owner test и supervisor case; добавить прямой runner/factory boundary с честным B при process A, 0 acquire/cleanup/new-run/runner и исходный B run неизменен. Valid A control проходит. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_SEC_003_Component"
        path: "internal/trading_robot/supervisor/supervisor_test.go"
      - test: "TestT63_AC_SEC_003_Store"
        path: "internal/store/account_identity_integration_test.go"
  - id: "VAL-R11-SEC-004"
    type: "store-integration"
    owner_task: "task-9.5"
    source_group: "G5"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-DATA-009", "REQ-ERR-003", "REQ-FUNC-008", "REQ-INV-001", "REQ-SEC-002"]
    constraints: ["CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    targets:
      - path: "internal/store/account_identity_integration_test.go"
        function: "TestT63R11StoreContracts"
        subtest: "AC_SEC_004"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/store -run '^TestT63R11StoreContracts$/^AC_SEC_004$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-SEC-004$'"
    proves: ["AC-SEC-004", "CON-ARCH-002", "CON-COMP-001", "CON-CONC-001", "CON-CONC-002", "CON-CONC-003", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-006", "CON-DATA-007", "CON-DATA-010", "CON-DATA-013", "CON-ERR-001", "CON-ERR-002", "CON-ERR-003", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002", "CON-TEST-003"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-008, REQ-DATA-009, REQ-ERR-003, REQ-INV-001, REQ-SEC-002.
      Уровень: store-integration. Роли: security, negative.

      ДАНО сохранённые факты B и вызовы с scope A.
      КОГДА выполняется каждая изменяемая runtime-операция: takeover/heartbeat/sweep/finish, robot status/config/error,
      position transition, order alias/position link/fill update, trade write/dedup и Delete.
      ТОГДА чужие строки не изменяются.
      ДОЛЖЕН scoped bulk sweep затрагивать только A; обязательный переход чужого UUID даёт различимый отказ,
      а допустимый no-op не выдаёт чужую запись как свою.
      НЕ ДОЛЖНЫ lookup с побочным linking, stopped/error ветка или прямой store-вызов обходить scoping.
      Evidence: таблица операций и снимки всех затрагиваемых таблиц; валидная операция A подтверждает работоспособность каждого случая.
    expected: "Полная таблица runtime writes: takeover/heartbeat/sweep/finish; robot status/config/error/Delete; position transitions; order alias/link/fill; trade write/dedup. Foreign UUID B under A, snapshot всех таблиц, typed refusal/no-op contract, positive A для каждого writer; bulk sweep только A. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_SEC_004_Store"
        path: "internal/store/order_identity_store_test.go"
  - id: "VAL-R11-SEC-005"
    type: "component"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-CONF-004", "REQ-FUNC-009", "REQ-INV-004", "REQ-SEC-002"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/trading_robot/executor/executor_test.go"
        function: "TestT63R11ExecutorScope"
        subtest: "AC_SEC_005"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/executor -run '^TestT63R11ExecutorScope$/^AC_SEC_005$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-SEC-005$'"
    proves: ["AC-SEC-005", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-009, REQ-CONF-004, REQ-INV-004, REQ-SEC-002.
      Уровень: component. Роли: security, negative.

      ДАНО open/close команда, в которой process/request/robot/position account не согласованы; по одному несовпадению на вариант.
      КОГДА команда проходит execution boundary.
      ТОГДА размещение запрещено.
      ДОЛЖНЫ быть различимый отказ и 0 вызовов fake PlaceOrder.
      НЕ ДОЛЖНЫ account исполнителя, close default или доверие одному UUID скрывать несовпадение.
    expected: "Open/close × process/request/robot/position account mismatch по одному фактору. Persisted parents + fake Place spy: distinct refusal, 0 calls; valid same request после refusal допустим и не занят dedup key. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_SEC_005_Component"
        path: "internal/trading_robot/executor/executor_test.go"
  - id: "VAL-R11-SEC-006"
    type: "component"
    owner_task: "task-9.4"
    source_group: "G4"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-ERR-002", "REQ-FUNC-011", "REQ-INV-004", "REQ-NFR-001"]
    constraints: ["CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    targets:
      - path: "internal/trading_robot/position/account_identity_test.go"
        function: "TestT63R11Attribution"
        subtest: "AC_SEC_006"
        state: "TO_IMPLEMENT"
        command: "go test -json -count=1 ./internal/trading_robot/position -run '^TestT63R11Attribution$/^AC_SEC_006$'"
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Все новые test functions и subcases из targets добавлены до запуска; можно выделить reusable helper существующего теста, но делегирование прежнему неполному сценарию не доказательство."
    command: "go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-SEC-006$'"
    proves: ["AC-SEC-006", "CON-ARCH-001", "CON-CONC-001", "CON-CONC-003", "CON-DATA-001", "CON-DATA-002", "CON-DATA-003", "CON-DATA-004", "CON-DATA-005", "CON-DATA-009", "CON-ERR-001", "CON-OBS-002", "CON-OWN-001", "CON-PERF-001", "CON-SCOPE-001", "CON-SEC-002", "CON-TEST-001", "CON-TEST-002"]
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-011, REQ-INV-004, REQ-NFR-001, REQ-ERR-002.
      Уровень: component. Роли: security, negative.

      ДАНО книга A; событие имеет чужой/пустой account либо несогласованные robot/position, сегмент может уже существовать.
      КОГДА оно проходит apply (order/trade; ранний/существующий сегмент — обязательные комбинации).
      ТОГДА событие отвергается до изменения канона и persistence.
      ДОЛЖНЫ количество сегментов, aliases, facts/fills и reconciled-гейты остаться прежними.
      НЕ ДОЛЖНЫ наличие сегмента или подтверждённый формат comment отменять проверку владельца.
    expected: "Order/trade × early/existing segment × foreign/empty/robot-position mismatch. До/после maps keys, aliases, rows/fills, reconciled gates; no canonical effect, valid control. Correct comment format не authority. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates:
      - test: "TestT63_AC_SEC_006_Component"
        path: "internal/trading_robot/position/book_test.go"
  - id: "VAL-R11-DOC-003"
    type: "static/manual"
    owner_task: "task-9.7"
    source_group: "G10"
    source_result_r4: "PARTIAL"
    requirements: ["REQ-COMP-004", "REQ-DOC-003", "REQ-OBS-004"]
    constraints: ["CON-DATA-006", "CON-DATA-013", "CON-DOC-001", "CON-SCOPE-001"]
    targets: []
    preconditions: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS. Сопоставить три редактируемых docs и read-only inventory §29.2 журнала с actual code/evidence."
    command: "Сверить docs/robot/store.md, position-book.md, account-identity-rollout.md и read-only consistency inventory fixes-and-updates.md §29.2 с API, descriptors и текущими результатами; ссылки существуют."
    proves: ["AC-DOC-003", "CON-DATA-006", "CON-DATA-013", "CON-DOC-001", "CON-SCOPE-001"]
    original_oracle_ac_r3: |-
      Требования: REQ-DOC-003, REQ-COMP-004, REQ-OBS-004.
      Уровень: static. Роли: documentation, compatibility.

      ДАНО изменённые config/runtime/store/monitoring контракты и документы для операторов/потребителей.
      КОГДА оценивается полнота поставки.
      ТОГДА отражены обязательный account, составной ключ и display name, count всех статусов, D3 и границы t-53/t-61/t-65.
      ДОЛЖНЫ устаревшие утверждения о глобальном имени/ID и продолжении bootstrap после seed-error быть заменены;
      затронутые dashboard/alert expressions соответствовать фактически публикуемым account series.
      НЕ ДОЛЖНЫ документы обещать raw lossless, status-race fix, автоматический перенос или полную decimal-цепочку только за счёт t-63.
    expected: "По current inventory сверить документацию contracts/monitoring consumers с фактическими API/series. Удалить устаревшие global identity/best-effort seed утверждения там, где они реально найдены; развести целевой контракт и ещё не принятую реализацию. Проверить t-53/t-58/t-61/t-65 границы и dashboard/alert references без расширения runtime scope. Все ДАНО/КОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН исходного oracle выше обязательны; семантический result фиксируется отдельно от command exit."
    evidence_required: "Fixture/variant → production symbol/branch → test/subtest → before/after facts/effects → command/log → result; partial assertions не PASS."
    reuse_candidates: []
regression_controls:
  - ac: "AC-HAPPY-001"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-INV-002, REQ-FUNC-006, REQ-DATA-001.
      Уровень: store-integration. Роли: positive, idempotency.

      ДАНО существующая running-строка `(A,name)` и отдельная `(B,name)`.
      КОГДА выполняется повторная регистрация `(A,name)`.
      ТОГДА возвращается робот A.
      ДОЛЖЕН сохраниться его UUID, локальное name и одна строка пары; lookup по account/name и UUID возвращает ту же identity.
      НЕ ДОЛЖЕН измениться робот B или появиться account-префикс в name.
    reuse_candidates:
      - test: "TestT63_AC_HAPPY_001_Store"
        path: "internal/store/account_identity_integration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-HAPPY-005"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-007, REQ-FUNC-010, REQ-INV-001, REQ-NFR-001.
      Уровень: store-integration. Роли: positive, boundary, isolation.

      ДАНО по два робота A в каждом из пяти статусов running/stopped/error/pending_stop/terminated и три робота B.
      КОГДА читаются реестр, отдельный count и снимок состава A.
      ТОГДА доступны все десять роботов A.
      ДОЛЖНЫ count и размер снимка равняться 10; статусы для START/STOP/restart не пропущены.
      НЕ ДОЛЖНЫ строки B выходить за границу хранилища или count превращаться в число runners/configs.
    reuse_candidates:
      - test: "TestT63_AC_HAPPY_005_Store"
        path: "internal/store/account_identity_integration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-STATE-003"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-STATE-002.
      Уровень: unit. Роли: state, stale-result.

      ДАНО pending restart с кешированным robot A; актуальное успешное чтение не содержит его UUID.
      КОГДА наступает срок restart и выполняется reconcile.
      ТОГДА intent удаляется.
      ДОЛЖНЫ число новых run/lease/runner быть 0 и повторный тик не пытаться запустить кешированного робота.
      НЕ ДОЛЖЕН intent.robot заменять актуальный реестр.
      Evidence: fake clock, два управляемых тика, журнал side effects.
    reuse_candidates:
      - test: "TestT63_AC_STATE_003_Unit"
        path: "internal/trading_robot/supervisor/supervisor_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-STATE-004"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-STATE-002, REQ-FUNC-007, REQ-FUNC-008.
      Уровень: unit. Роли: state, stale-result.

      ДАНО pending restart running-робота A; актуальная строка содержит запрещающий запуск статус.
      КОГДА выполняется просроченный restart.
      ТОГДА используется актуальное право запуска.
      ДОЛЖЕН старт быть отклонён до acquire/runner.
      НЕ ДОЛЖЕН старый статус из intent обходить остановку; error чтения здесь не подменяется запрещающим статусом.
    reuse_candidates:
      - test: "TestT63_AC_STATE_004_Unit"
        path: "internal/trading_robot/supervisor/supervisor_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-DATA-003"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-007, REQ-COMP-001.
      Уровень: store-integration. Роли: migration, negative.

      ДАНО legacy order/trade с существующими position/run/robot, чьи владельцы противоречат друг другу.
      КОГДА выполняется структурная проверка миграции.
      ТОГДА успешное завершение поставки блокируется.
      ДОЛЖНЫ быть различимый отказ и идентифицируемая противоречащая связь.
      НЕ ДОЛЖНЫ исправляться account/владелец переносом истории, удаляться факты или выдаваться готовность запуска.
      Evidence: разные роботы одного счёта обязательны; отсутствующий родитель сам по себе проверяется отдельно AC-DATA-002.
    reuse_candidates:
      - test: "TestT63_AC_DATA_003_Store"
        path: "internal/store/account_identity_migration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-DATA-017"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-DATA-008, REQ-DATA-001.
      Уровень: store-integration, static. Роли: migration, uniqueness.

      ДАНО старая глобальная уникальность name и переход к паре account/name в окне D1.
      КОГДА проверяются этапы миграционного перехода и итоговая схема.
      ТОГДА запрет дубля одной пары сохраняется на всём переходе.
      ДОЛЖЕН повтор той же пары отвергаться ограничениями хранения; после завершения одинаковое name другого account допустимо.
      НЕ ДОЛЖЕН существовать доступный writers промежуток схемы без гарантии уникальности пары.
      Evidence: static разбор видимых состояний миграции вместе с D1; store-integration проверяет фактические ограничения, а не только имена индексов.
    reuse_candidates:
      - test: "TestT63_AC_DATA_017_Store"
        path: "internal/store/account_identity_migration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-EDGE-003"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-010.
      Уровень: store-integration. Роли: boundary.

      ДАНО в БД есть только роботы B.
      КОГДА читаются count и снимок A.
      ТОГДА возвращается пустой состав A.
      ДОЛЖНЫ count=0 и список=[] относиться к одному состоянию.
      НЕ ДОЛЖНЫ возвращаться число B, nil-ошибка как отсутствие БД или отрицательный count.
    reuse_candidates:
      - test: "TestT63_AC_EDGE_003_Store"
        path: "internal/store/account_identity_integration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-EDGE-009"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-REC-008, REQ-DATA-006, REQ-DATA-016.
      Уровень: store-integration. Роли: boundary, compatibility, negative.

      ДАНО строка старого writer до появления exec_id: raw=X; историческая migration оставляет SQL NULL.
      Отдельные fixtures: writer вернул только E=X либо O=X/E=Z; вариант exec_id=empty также обязателен.
      КОГДА выполняется D3 migration и scoped чтение исходной истории.
      ТОГДА строка читается с прежними UUID/raw/refs, но не с выдуманным typed O или E.
      ДОЛЖНЫ сохраняться SQL NULL/empty source, account=1993176 и оба неизвестных typed aliases.
      НЕ ДОЛЖНЫ возникать scan error, grouping по raw, потеря строки или ложное доказательство типа.
      Evidence: fixture сначала воспроизводит старый writer, затем nullable-column migration; DB assertions
      сравнивают исходные поля и новые typed поля отдельно. Контроль — строка с доказанным exec_id читается typed.
    reuse_candidates:
      - test: "TestT63_AC_EDGE_009_Store"
        path: "internal/store/account_identity_migration_test.go"
      - test: "TestT63D3SourceMarker"
        path: "internal/store/account_identity_migration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-EDGE-006"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-INV-002, REQ-CONF-003.
      Уровень: store-integration. Роли: boundary, identity.

      ДАНО пары `(a:b,c)` и `(a,b:c)`, допустимые локальным контрактом строк, с одинаковой отображаемой подписью.
      КОГДА они регистрируются и читаются раздельно по компонентам ключа.
      ТОГДА существуют две разные identity.
      ДОЛЖНЫ UUID различаться, account/name читаться без преобразований.
      НЕ ДОЛЖЕН разбор подписи через разделитель влиять на lookup. Broker RPC для синтетических account не выполняются.
    reuse_candidates:
      - test: "TestT63_AC_EDGE_006_Store"
        path: "internal/store/account_identity_integration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-EDGE-008"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-FUNC-006, REQ-INV-001.
      Уровень: store-integration. Роли: boundary, negative.

      ДАНО `(B,name)` и отсутствие `(A,name)`.
      КОГДА выполняется scoped lookup `(A,name)` без регистрации.
      ТОГДА запись своего счёта не найдена.
      ДОЛЖЕН быть not-found исход без изменений.
      НЕ ДОЛЖЕН возвращаться одноимённый робот B.
    reuse_candidates:
      - test: "TestT63_AC_EDGE_008_Store"
        path: "internal/store/account_identity_integration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-ERR-005"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-STATE-002, REQ-ERR-005.
      Уровень: unit. Роли: error, state.

      ДАНО pending restart A; актуальное чтение реестра завершается DB unavailable.
      КОГДА обрабатывается очередной reconcile.
      ТОГДА отсутствие подтверждения не даёт права запуска или объявления удаления.
      ДОЛЖЕН быть различимый сбой чтения без новых run/runner; subsequent успешное чтение вновь определяет право запуска.
      НЕ ДОЛЖНЫ cached robot запускаться без подтверждения или intent удаляться именно как «UUID отсутствует».
      Evidence: fake clock и ответы error → валидный актуальный реестр, без случайного времени.
    reuse_candidates:
      - test: "TestT63_AC_ERR_005_Unit"
        path: "internal/trading_robot/supervisor/supervisor_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-CONF-004"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-CONF-003, REQ-DATA-001.
      Уровень: contract, store-integration. Роли: boundary, compatibility.

      ДАНО допустимые name длиной 1, 254 и 255 символов, включая многобайтовые символы без краевых пробелов.
      КОГДА они регистрируются под явным account.
      ТОГДА имя принимается и читается без изменения.
      ДОЛЖНЫ YAML name и сохранённое name быть равны, длина трактоваться согласованно с существующим пределом хранения.
      НЕ ДОЛЖНЫ добавляться префикс, усечение или ограничение по числу байтов вместо символов.
      Evidence: contract — валидатор; store-integration — фактический round-trip граничного значения.
    reuse_candidates:
      - test: "TestT63_AC_CONF_004_Contract"
        path: "internal/di/robot_process_test.go"
      - test: "TestT63_AC_CONF_004_Store"
        path: "internal/store/account_identity_integration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-CONF-006"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-CONF-005, REQ-CONF-001, REQ-DOC-003.
      Уровень: static, contract. Роли: compatibility, configuration.

      ДАНО инвентаризация текущих robot YAML и их исходных локальных name.
      КОГДА проверяется комплект поставки t-63.
      ТОГДА каждый текущий конфиг содержит явное строковое account_id `1993176` на уровне робота.
      ДОЛЖНЫ локальные name совпадать с исходными, а документы формата требовать поле.
      НЕ ДОЛЖЕН старый YAML без поля проходить новый loader через fallback.
      Evidence: static инвентаризация поставляемых конфигов и contract-проверка нового/старого формата; секретные файлы не читаются.

      Время: отдельные AC-TIME не нужны — requirements не меняют timezone, расписание, lease/retry интервалы.
      Fake clock в AC-STATE/ERR управляет порядком, но не вводит новую временную политику.
    reuse_candidates:
      - test: "TestT63_AC_CONF_006_Contract"
        path: "internal/trading_robot/robot_config_set_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-OBS-003"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-OBS-002.
      Уровень: component. Роли: observability, error, recovery.

      ДАНО коллектор с последовательностью успешный сбор → ошибка БД → успешный пустой снимок.
      КОГДА выполняются три сбора.
      ТОГДА здоровье отражает ошибку и последующее восстановление.
      ДОЛЖНЫ trading_db_up иметь последовательность 1→0→1, trading_collect_errors_total увеличиться ровно на 1,
      а последний успешный пустой снимок дать нулевые counts.
      НЕ ДОЛЖНА ошибка интерпретироваться как подтверждённое отсутствие роботов; /metrics остаётся доступным.
    reuse_candidates:
      - test: "TestT63_AC_OBS_003_Component"
        path: "internal/monitoring/metrics_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-COMP-002"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-COMP-001, REQ-DOC-001, REQ-DATA-007.
      Уровень: component. Роли: compatibility, negative.

      ДАНО процедура D1 дошла до проверки, которая обнаруживает противоречивую связь.
      КОГДА процедура обрабатывает отрицательный результат.
      ТОГДА разрешение запуска новой версии не выдаётся.
      ДОЛЖНЫ writers оставаться остановленными, а оператор получить причину и предусмотренное действие восстановления.
      НЕ ДОЛЖЕН провал проверки превращаться в разрешение запустить старую или новую несовместимую версию.
      Evidence: управляемая offline-репетиция процедуры и проверка её условий продолжения; автоматическая deployment-система не требуется.
    reuse_candidates:
      - test: "TestT63_AC_COMP_002_Component"
        path: "internal/di/account_identity_integration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-SEC-007"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-SEC-002, REQ-OBS-003, REQ-OBS-004.
      Уровень: contract. Роли: security, observability.

      ДАНО синтетический секретный маркер в fake auth-контексте и воспроизводимый account validation/conflict outcome.
      КОГДА собираются его logs/errors/metrics.
      ТОГДА они содержат диагностическую identity без секрета.
      ДОЛЖНЫ безопасные account/name/UUID поля оставаться различимыми.
      НЕ ДОЛЖЕН маркер встречаться в экспозиции, сообщениях или labels; реальные credentials не используются.
      Evidence: поиск точного синтетического маркера в перехваченных выходах и контрактный обзор изменяемых diagnostic boundaries.
    reuse_candidates:
      - test: "TestT63_AC_SEC_007_Contract"
        path: "internal/di/robot_process_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-NFR-001"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-NFR-001.
      Уровень: component. Роли: isolation, concurrency.

      ДАНО два независимых робота с разными позициями, запросы не претендуют на общую identity; первый остановлен барьером fake RPC.
      КОГДА второй обрабатывает согласованную команду.
      ТОГДА он достигает своей разрешённой торговой границы до снятия барьера первого.
      ДОЛЖЕН второй fake RPC быть наблюдён при заблокированном первом.
      НЕ ДОЛЖНО добавление account создавать глобальную сериализацию всех независимых роботов.
      Evidence: каналы/barriers; timeout только предохранитель зависшего теста, не SLA и не oracle скорости.
    reuse_candidates:
      - test: "TestT63_AC_NFR_001_Component"
        path: "internal/di/account_identity_integration_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-NFR-002"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-NFR-001, REQ-FUNC-011.
      Уровень: unit. Роли: resources, negative.

      ДАНО книга A с фиксированным набором сегментов и детерминированная серия чужих событий с новыми robot UUID.
      КОГДА серия полностью обработана.
      ТОГДА набор сегментов не растёт.
      ДОЛЖНЫ количество и ключи сегментов совпасть с исходными, число persistence/apply/gate effects равняться 0.
      НЕ ДОЛЖНЫ отвергнутые identities попадать в торговой канон.
      Evidence: конечная серия с заранее известным числом событий; новый числовой capacity limit не задаётся.

      Новые queue capacities, overflow policy и числовой latency SLA — N/A: таких требований нет.
      Очистка bootstrap resources проверяется AC-ERR-001/004/012; durable identity после потери памяти — AC-REC-002.
    reuse_candidates:
      - test: "TestT63_AC_NFR_002_Unit"
        path: "internal/trading_robot/position/book_test.go"
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-DOC-001"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-DOC-001, REQ-COMP-001, REQ-COMP-002.
      Уровень: static. Роли: documentation, compatibility.

      ДАНО комплект документации внедрения t-63.
      КОГДА проверяется runbook D1.
      ТОГДА для четырёх таблиц определены остановка writers/авторестарта, backup и проверка восстановления,
      миграционные проверки, сохранение сирот, обновление YAML, условия запуска и отказа, ограничения rollback.
      ДОЛЖНЫ быть ссылки на offline evidence AC-COMP-001/002/003 и явное действие при каждом отказе.
      НЕ ДОЛЖНЫ предлагаться rolling upgrade, удаление истории ради старых UNIQUE или запуск после провала проверки.
    reuse_candidates: []
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-DOC-002"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-DOC-002, REQ-STATE-004, REQ-STATE-005.
      Уровень: static. Роли: documentation, residual-risk.

      ДАНО инструкция изменения account существующего конфигурационного определения.
      КОГДА проверяется процедура A→B.
      ТОГДА указаны stop A → подтверждение остановки/отсутствия restart/состояния обязательств → start B.
      ДОЛЖНЫ быть явно описаны независимые UUID/истории, требование авторитетного набора A для t-61 и отсутствие watcher/handover barrier.
      НЕ ДОЛЖЕН запуск B служить свидетельством остановки A или удалённый файл — гарантией немедленного stop.
    reuse_candidates: []
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
  - ac: "AC-DOC-004"
    owner: "phase-9/checkpoint"
    source_result: "PASS r4"
    original_oracle_ac_r3: |-
      Требования: REQ-DOC-004, REQ-REC-008, REQ-ERR-006.
      Уровень: static. Роли: documentation, residual-risk.

      ДАНО deployment runbook и описание broker identity.
      КОГДА проверяется процедура работы с unknown legacy.
      ТОГДА указаны DEC-009/RISK-008, предторговая проверка source UUID/позиций и различие raw history/typed identity.
      ДОЛЖНЫ быть описаны отказ восстановления, блокировка open/close активной позиции, отдельный контроль
      внешних обязательств, продолжение независимых позиций и отсутствие automatic repair в t-63.
      НЕ ДОЛЖНЫ предлагаться удаление истории, guessed mapping, принудительный ready или повтор Place.
      Evidence: static сверка всех пунктов; runtime safety доказывается AC-REC-008/AC-ERR-014/015.
    reuse_candidates: []
    validation: "CP-phase-9-regression-ledger"
    expected: "Прежний полный oracle сохраняется на итоговом delta; именованные automated cases исполняются в regression suites, static evidence перепроверяется; не переоткрывать без нового evidence."
status_delta:
  plan_revision: "10 → 11"
  overall: "IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION → IN_PROGRESS"
  new_phase: "phase-9 NOT_STARTED"
  new_tasks:
    "task-9.1": "NOT_STARTED"
    "task-9.2": "NOT_STARTED"
    "task-9.3": "NOT_STARTED"
    "task-9.4": "NOT_STARTED"
    "task-9.5": "NOT_STARTED"
    "task-9.6": "NOT_STARTED"
    "task-9.7": "NOT_STARTED"
  current_task: "task-9.1 NOT_STARTED; execution ждёт отдельной команды"
  checkpoints: "Все прежние APPROVED unchanged; checkpoint_phase-9.yaml до завершения execution не создаётся."
safety: "Offline: только internal/testdb.URL(t), проверенное имя *_test, новая disposable DB существующего fixture helper. Полная migration chain выполняется test code только в созданной им БД; исходная общая test DB не меняется. Никаких production/data DB, live entrypoint/RPC, credentials в output, make generate, repair/Down общей БД. Goose и совместимые pg_dump/psql доступны; cleanup закрывает connections и удаляет только свою DB. Каждый требуемый test/subtest реально исполнен; SKIP/NOT_RUN/no tests и отсутствующее assertion запрещают PASS."
approval: "PENDING конкретного T63-PLAN-R11; package approval R22 не заменяет plan approval."
execution: "NOT_STARTED; после plan approval записать только plan.yaml/status.md/fixes-and-updates.md, затем отдельная execution команда и protocol AGENTS/05."

```

</details>

### 32.5. Точная proposed status delta после approval плана

Текущий файл остаётся r10. После approval: overall IN_PROGRESS; phase-9 и все семь новых tasks
NOT_STARTED. Существующие строки/history не переписываются. Checkpoint phase-9 до выполнения
не создаётся. Следующий шаг после записи плана требует отдельной команды execution по 05/AGENTS.
В diff ниже PENDING/proposed note заменяется только фактической записью полученного approval.

```diff
--- a/spec/t-63. account-identity-scoping/status.md
+++ b/spec/t-63. account-identity-scoping/status.md
@@ -1,12 +1,12 @@
 # Статус реализации: Принадлежность счёту и изоляция процессов (t-63)

-Plan revision: 10
+Plan revision: 11
 Requirements revision: 3
 Acceptance criteria revision: 3
 Constraints revision: 8
 Verification revision: 7
-Общий статус: IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION
-Текущая фаза: phase-6 (COMPLETE)
-Текущая задача: независимый этап 06 (новая reviewer-сессия)
+Общий статус: IN_PROGRESS
+Текущая фаза: phase-9 (NOT_STARTED)
+Текущая задача: task-9.1 (NOT_STARTED; execution ожидает отдельной команды)

 ## Фазы
@@ -22,4 +22,5 @@
 | phase-7 | COMPLETE | checkpoint_phase-7.yaml | APPROVED: «продолжи»; дано продолжение к task-6.4 |
 | phase-8 | COMPLETE | checkpoint_phase-8.yaml | APPROVED пользователем: «продолжай» (2026-10-03) |
+| phase-9 | NOT_STARTED | checkpoint_phase-9.yaml пока не создан | Новый plan r11; phase approval только после execution |

 ## Задачи
@@ -47,4 +48,16 @@
 | task-7.1 | COMPLETE | VAL-7.1-001…006 PASS; regression PASS | Typed transitions, guarded adapter, refs/audit/rollback и FIX015 persisted fixture; 13 artifacts |
 | task-8.1 | COMPLETE | VAL-8.1-001…006 PASS; начальные FAIL 002/003 сохранены | FIX-016 реализован; семь artifacts, свежие *_test, исторические/guard/consumer проверки PASS |
+
+### Задачи новой phase-9
+
+| Task | Статус | Попытки validation | Краткий результат |
+|---|---|---:|---|
+| task-9.1 | NOT_STARTED | 0 | Совместимый canonical replay без изменения legacy source; evidence пока NOT_RUN |
+| task-9.2 | NOT_STARTED | 0 | Run факта отдельно от run открытия позиции; evidence пока NOT_RUN |
+| task-9.3 | NOT_STARTED | 0 | Completeness до readiness и derived effects; evidence пока NOT_RUN |
+| task-9.4 | NOT_STARTED | 0 | Полная attribution и scope матрица production handlers; evidence пока NOT_RUN |
+| task-9.5 | NOT_STARTED | 0 | Persisted contracts и детерминированная конкуренция; evidence пока NOT_RUN |
+| task-9.6 | NOT_STARTED | 0 | Bootstrap snapshot, ошибки и lifecycle регистрации; evidence пока NOT_RUN |
+| task-9.7 | NOT_STARTED | 0 | Retry, остановка и restart двух process assemblies; evidence пока NOT_RUN |

 ## История
@@ -408,2 +421,12 @@
 - Устранена причина dangling references в текущем registry. **Полное условие FVER-014 и все semantic AC oracles не объявлены выполненными:** по case coverage_limit остаются gaps независимой проверки/FVER-003. Замена ссылок не восстанавливает прежний ложный PASS. Final-verification r3 и findings не редактировались.
 - Следующая работа: независимая проверка полных outcomes десяти AC и FVER-003…013 по актуальному registry r10; при недостатке tests — необходимые усиления по §3.4 без ослабления oracles. Исторические checkpoints не переписывать, новую phase только ради ссылок не создавать.
+
+
+## Correction plan r11: добавленная фаза
+
+PROPOSED status delta; применяется только после approval T63-PLAN-R11.
+Результат r4 ТРЕБУЕТ ДОРАБОТКИ сохранён; семь OPEN sources исправляются phase-9.
+Все прежние phase/task states, tombstone task-6.3 и checkpoint approvals остаются историей.
+Нормативная lineage 3/3/8/7, D reuse r7. Tasks 9.1–9.7 NOT_STARTED, overall IN_PROGRESS;
+execution и checkpoint_phase-9 ещё не выполнялись. Approval evidence при записи — конкретная команда
+пользователя на T63-PLAN-R11; approval R22 сам по себе plan approval не заменяет.
```

### 32.6. Planning validation и safety

**PASS (static, текущая сессия):**

- Proposed YAML разобран; старая часть phases и coverage/registry r10 сохранена дословно и структурно.
- Все 97 AC исходного r3 присутствуют: 76 residual + 21 regression; 35 active CON имеют coverage.
- Все 38 paths существуют и входят в approved R22; каждый target принадлежит artifact своего owner.
- Task/validation IDs уникальны, DAG без циклов, repeated artifact owners связаны depends_on.
- Все skills_to_load существуют; 89 planned target/subcases не выданы за существующие tests/PASS.
- Нормативные hashes 3/3/8/7, действующие plan r10/status/checkpoints/FVER r4 сохранены.
- `git diff --check` документационной дельты и whitespace-проверка proposed plan/status пройдены.

**Runtime tests/build/DB/migrations/generation в этом planning-проходе: NOT_RUN.**
Будущая validation — только testdb.URL(t), disposable *_test и fake broker/feeds; никаких live calls,
repair/down общей БД, production data, новых credentials, make generate, commit/push/deploy.
Если preconditions отсутствуют, это FAIL/SKIP с блокировкой COMPLETE, а не условный PASS.

Checkpoint требует полный semantic ledger 97 AC на итоговом delta, закрывающие checks семи OPEN sources
и сохранность шести закрытых FVER. Он переводит corrections только в IMPLEMENTED; финальное закрытие
остаётся новому независимому этапу 06. Документация не объявляет текущий FVER r4 успешным.

### 32.7. Approval record и следующий шаг

| Решение | Статус |
|---|---|
| T63-CORR-R22 A/B/C | APPROVED, evidence §31 |
| D / verification r7 | REUSE, входы 3/3/8 неизменны |
| T63-PLAN-R11: полный §32.2–32.5 | PRESENTED / AWAITING_APPROVAL |
| Запись plan/status | NOT_STARTED до approval этого пакета |
| Execution / новый checkpoint / независимый 06 | NOT_STARTED |

Ожидаемая команда: **ОДОБРЯЮ T63-PLAN-R11** либо **ДОРАБОТКА: …**.
Approval покрывает показанный план, не выполнение кода. После него записать только `plan.yaml`,
`status.md`, этот журнал, сохранить полученное evidence и остановиться перед execution.

Основание остановки — [07-fixes-and-updates.md §6.5](../../../.claude/prompts/07-fixes-and-updates.md):
«До записи plan/status: … Покажи … Запроси approval correction plan. … Остановись»;
«Не начинай execution без отдельной команды пользователя». Это gate нового конкретного плана,
не повторное одобрение уже согласованного R22 и не отдельное разрешение на минорные test-only поправки.


## 33. Approval T63-PLAN-R11 и завершение E (journal revision 25)

2026-10-03 пользователь ответил **«продолжай»** непосредственно после предъявления полного
T63-PLAN-R11 в §32 и запроса его approval. Команда одобряет показанную plan/status delta;
execution требует отдельной команды согласно заранее указанному gate 07 §6.5.

### 33.1. Записанный результат

- `plan.yaml`: **r11, ГОТОВО К РЕАЛИЗАЦИИ**, based_on **3/3/8/7**, D REUSE r7.
  Phase-9 содержит семь задач, 38 paths, 76 residual validation entries и 21 regression AC.
- `status.md`: Plan revision 11; overall **IN_PROGRESS**, phase-9 и task-9.1…9.7 **NOT_STARTED**.
  Текущая задача — task-9.1, execution ещё не разрешена отдельной командой и не начата.
- Журнал **r24 → r25**, общий correction status **PLANNED**.
- Approved phases/checkpoints 1–8, definitions/history, task-6.3 tombstone,
  old coverage/validation_updates_r10 и FVER r4 сохранены.

| Correction / source | Текущий статус | Approved follow-up |
|---|---|---|
| FIX-001 / FVER-003, semantic FVER-014 | PLANNED для остаточного evidence | task-9.1…9.7 и checkpoint 97 AC |
| FIX-002 / FVER-004 | PLANNED для полной attribution matrix | task-9.4 |
| FIX-003 / FVER-005 | PLANNED | task-9.1 |
| FIX-004 / FVER-006 | PLANNED | task-9.3 |
| FIX-006 / FVER-008 | PLANNED для migrated orphan evidence | task-9.1 |
| FIX-017 / FVER-015 | APPROVED → PLANNED | task-9.2 |

Исторические completed corrections/evidence не переписаны. Ни один FVER не закрыт:
текущие семь OPEN sources остаются основанием execution, новый independent 06 ещё NOT_STARTED.

### 33.2. Проверка записи

Показанный phase-9 YAML и supplementary registry применены без изменений задач, artifacts,
dependencies, skills, oracles и validation. Изменены только approval metadata и вытекающие
статусы: draft → approved, correction finding mapping → PLANNED, status NOT_STARTED.
Это фиксация полученного решения, а не новая behavior/scope delta.

Статические проверки: YAML parse, сравнение с предъявленными блоками §32, DAG/ownership и 97-AC
coverage, сохранность исходных phases и registry r10, hashes нормативных документов/checkpoints/FVER,
whitespace — PASS. Из 141 файла контрольного snapshot изменены только plan/status/этот журнал.
Production/tests/docs вне журнала не менялись. Runtime tests, БД, миграции, live/generation,
commit/push — NOT_RUN.

### 33.3. Handoff execution

Следующая работа: **task-9.1 — совместимый canonical replay без изменения legacy source**.
Инициализация implementation по 05/AGENTS, plan r11; prerequisites phases 1–8 APPROVED/COMPLETE,
сохранить свежий baseline artifacts, загрузить task skills и предупредить о high context.
Далее точные validation/oracles task-9.1; phase-9 checkpoint только после всех семи tasks.

Ожидаемая команда: **НАЧИНАЙ РЕАЛИЗАЦИЮ**. Для новой implementation-сессии:
«Следуй протоколу AGENTS.md и 05-task-execution.md для t-63, plan r11; начни с task-9.1».
Основание остановки — [07 §6.5](../../../.claude/prompts/07-fixes-and-updates.md):
«После approval запиши только plan.yaml, status.md и fixes-and-updates.md.
Не начинай execution без отдельной команды пользователя».
Повторное одобрение R22 или R11 не требуется.


## 34. T63-C-RESET-R26 — отмена устаревшего completeness check

Статус пакета: PROPOSED, approval NOT_RECEIVED. Дата: 2026-10-04.
Source: FVER-006 / FIX-004, plan r11 task-9.3 и явное условие §27.3 данного журнала.
Это уточнение существующего FIX-004, без новой phase/FIX и без скрытого ослабления oracle.

### 34.1. Доказанная причина и предел прежнего approval

Tasks 9.1 и 9.2 завершены с полными mandatory validations; подробный semantic ledger и logs записаны
в status.md. Их изменения и история сохраняются. Task-9.3 начала только тестовые изменения.
`TestT63R11CompletenessBaseline` дал три достигающих FAIL (`/tmp/t63-task93-repro-final.log`):

1. Настоящая pre-D1 fixture active A с raw unknown + closed C того же robot/symbol после D1/D3:
   `ApplyOrderState(C)` открывает `reconciled[A.symbol]` без completeness A.
2. Channel barrier внутри `CheckLegacyPosition`: snapshot активной P → check приостановлен →
   `ResetGate` завершился → check разрешён → поздний mark устанавливает true. Inventory прежний.
3. `recalcPosition` закрытой unknown позиции возвращает nil вместо legacy refusal.

В пункте 2 начальное и конечное локальные состояния без механизма invalidation неразличимы:
тот же active position ID, тот же status, false до/после reset. Один повторный read inventory
не обнаруживает reset; проверка `reconciled == false` также недостаточна. Наличие `posMu` не решает
это без изменения пути reset и блокирования его на SQL. Удержание segMu/book.mu через SQL запрещено
CON-CONC-003. В текущем bookSegment нет generation/token/cancellation marker для начатой проверки.

§27.3 требует: «если текущего состояния недостаточно, прежде изменения механизма требуется отдельная
C delta, а не скрытая новая readiness policy». Поэтому прежнее approval r11 не используется как
разрешение молча добавить механизм. Production task-9.3 не изменена; FAIL сохранены открыто.

### 34.2. Полный proposed impact A/B/C

- A: NO_CHANGE, requirements r3. Существующие readiness/reset semantics сохраняются; новый режим,
  пользовательская настройка, daemon или поведение broker не вводятся.
- B: NO_CHANGE, AC r3. AC-REC-008 / ERR-014 / ERR-015 и CON-CONC-003 требуют тех же outcomes;
  новый deterministic reset interleaving уточняет доказательство, не ослабляет expected.
- C: REVISE, constraints r8 → proposed r9. Уточняются только CON-CONC-003 / CON-ERR-003 и
  change-surface inventory. Существующие paragraphs сохраняются; proposed additions ниже.
- D: после approval/write C нужна независимая verification входов 3/3/9 по 03; текущая VER7
  не переиспользуется для изменённого механизма. Предполагаемая VER8 не объявляется полученной.
- E: после успешной D — ревизия plan с новой lineage и механикой task-9.3, без изменения
  completed history tasks 9.1/9.2 и без новой correction phase. Proposed next plan r12;
  он пока не записан/не approved и не исполняется.

**Точное добавление к CON-CONC-003:**

> Проверка completeness снимает существующий reconciled gate только для того же active inventory
> robot/symbol и при отсутствии invalidation с момента начала этой проверки. Под segMu снимаются
> полный отсортированный набор active position IDs символа и непрозрачный in-memory token проверки;
> CheckLegacyPosition для каждого ID выполняется вне book.mu/segMu. Перед локальным false→true
> под segMu повторно сравниваются полный набор IDs и token. Любой несовпадающий результат не даёт
> права открыть gate. Новый SQL retry, lock через I/O и transport/readiness epoch policy не вводятся.

**Точное добавление к CON-ERR-003:**

> Каждый явный reset/refusal gate инвалидирует уже начатые проверки соответствующего robot/symbol,
> даже если reconciled уже false и active inventory не изменился. Invalidation и запись false атомарны
> под segMu. Book хранит per-symbol непрозрачный token (отдельный непустой объект, сравнение identity);
> reset заменяет token, callback начатой проверки вправе открыть gate только при совпадении token.
> Token не хранится в БД, не является transport generation, не создаёт новой стадии readiness и
> не блокирует другие robot/symbol. Reconcile, начатый после reset, сохраняет штатное право повторной
> проверки. При изменении inventory без reset прежний check также не открывает gate.

Техническая форма token фиксирована: ненулевой `*gateCheckToken` с непустой структурой, чтобы не
зависеть от Go equality указателей на zero-size objects. Map/token живут с segment; доступ только
под segMu; новый token создаётся при invalidation. Нет goroutine/channel/timer на проверку,
нет внешнего lifecycle resource. Сравнение inventory остаётся обязательным отдельно от token.
Область гарантии — completeness check; новая политика invalidation broker snapshot по transport epoch
в эту дельту не включена.

### 34.3. Exact change surface (после D и соответствующего plan approval)

Все production/test/doc actions — modify; существующие task-9.3 paths сохранены:

| Path | Responsibility |
|---|---|
| internal/trading_robot/position/book.go | Snapshot полного active inventory, per-symbol token, атомарная invalidation и guarded gate commit под segMu |
| internal/trading_robot/position/order_apply.go | Единая completeness операция для stream/symbol/all paths, snapshot/check/recheck; terminal C не подтверждает A |
| internal/trading_robot/position/trade_apply.go | CheckLegacyPosition до derived reads/writes/quality/health; сохранение причины refusal |
| internal/trading_robot/position/facade.go | **Дополнительный path:** прямую запись false при legacy refusal заменить общей invalidation, чтобы in-flight check не обходил отказ |
| internal/trading_robot/position/book_reconciled_test.go | Barrier reset/inventory-change tests; full A/B/C и ref-only scenarios, independent B, новые restart/snapshot checks |
| internal/trading_robot/position/facade_test.go | **Дополнительный path:** refusal facade инвалидирует in-flight check без RPC/fatal |
| internal/trading_robot/position/helpers_test.go | Управляемые check/effect spies без weakening existing fakes |
| internal/trading_robot/position/order_apply_test.go | Terminal/no-op stream paths и propagation ошибок completeness |
| internal/trading_robot/position/trade_apply_test.go | Refusal до финансовых/quality/health effects и positive control |
| internal/trading_robot/position/trade_recovery_db_test.go | Persisted source/aggregates/refs до/после отказа и fresh restart |
| internal/trading_robot/position/trade_recovery_test.go | Caller refusal без transient retry/fatal и independent recovery |
| internal/trading_robot/executor/executor_test.go | Existing assigned AC-ERR-015: open/close pre-RPC guards и independent positive control |
| docs/robot/position-book.md | Actual invalidation/completeness contract и границы readiness policy |

Документы correction flow: constraints.md (r9 после approval), verification.md (независимый D),
plan.yaml (новая revision только после D), status.md/fixes-and-updates.md (lineage/history/evidence).
REQ/AC, schema, migrations, public interfaces/config, generated artifacts и прочие paths неизменны.

### 34.4. Rejected alternatives, риски и обязательные проверки

- Проверить только active IDs или bool: не замечает reset при неизменном inventory, доказано barrier FAIL.
- SQL под segMu/book.mu или ожидание SQL из ResetGate: нарушает короткие critical sections/изоляцию.
- Новый transport epoch/readiness state machine: выходит за сохранённый контракт и не предлагается.
- Пропустить reset regression либо принять current gate=true: ослабляет oracle, запрещено.

Риски: пропущенный прямой writer false/true; сравнение только одной позиции; test, не достигающий
in-flight window; признание compiler/command успеха semantic PASS. Контроль: inventory всех writers,
общий helper, полные наборы IDs, channel barriers (без sleep), snapshots/effect spies и `-race`
для deterministic tests как дополнительное evidence. Runtime production tests остаются offline.

Обязательные pre/post cases: initial false + reset во время SQL; initial true + reset; reset-all;
facade legacy refusal; смена active ID при check; несколько active IDs одного symbol в robustness
fixture; independent robot/symbol; late closed C; ref-only unknown; recalc отказ без UPDATE/gauges/fatal;
успешный следующий reconcile после reset; unchanged mandatory dispatcher и regression suite.
Три baseline FAIL не становятся PASS до реализации и полного evidence.

**Запрашиваемое решение:** approval пакета T63-C-RESET-R26 целиком (A/B NO_CHANGE, C exact additions
и inventory). Оно разрешает запись только описанной C delta и подготовку независимого D; не выдаётся
за D/plan approval, закрытие FVER или разрешение DB/live/commit. Следующий шаг после approval —
constraints r9 и handoff новой независимой reviewer-сессии по обязательному 07 §5.2.


## 35. Approval T63-C-RESET-R26 и handoff D

Дата: 2026-10-04. Approval evidence: ответ пользователя **«да»** на предъявленный пакет
T63-C-RESET-R26 (§34), включая exact C additions, inventory и независимый D.

- A APPROVED — NO_CHANGE, requirements r3, тот же approval evidence.
- B APPROVED — NO_CHANGE, acceptance criteria r3, тот же approval evidence.
- C APPROVED / COMPLETE — constraints r9: дословные additions §34.2 к CON-CONC-003/CON-ERR-003,
  техническая форма непустого token и полный inventory §34.3. Предыдущий текст CON сохранён.
- Историческое §34 «PROPOSED / NOT_RECEIVED» описывает момент предъявления; эта запись закрывает
  approval gate без переписывания истории. Ограничение новой policy сохранено.
- Scope blocker task-9.3 получает одобренное решение; execution остаётся BLOCKED из-за stale D/plan.
  Три baseline FAIL не исправлены и не объявлены PASS. Production после approval не менялась.
- VER7 по 3/3/8 не переиспользуется для 3/3/9. Новый VER result и plan r12 пока отсутствуют.

### Передача независимому reviewer-у

В новой независимой сессии выполнить `.claude/promts/03-verification.md` для t-63 на входах
REQ3 / AC3 / CON9, correction T63-C-RESET-R26; использовать предыдущую verification r7 как историю.
Это этап 03 (проверка спецификации), а не этап 06 и не приёмка исполнения.

Closure checks:
1. Invalidation каждого explicit reset/refusal (включая facade, reset-all и уже false gate),
   полный writer/caller inventory и атомарность token/false под segMu.
2. Полный набор active IDs, snapshot/check/recheck, SQL вне book/segment mutex, непустой token
   с корректной Go identity, отсутствие новых вложенных locks и ресурсов lifecycle.
3. Reset/inventory-change barrier cases, независимые symbol/robot, следующий reconcile после reset;
   граница гарантии не расширена до transport epoch policy.
4. Terminal C не открывает unknown A; ref-only unknown и независимая B; recalc refusal до
   persistence/quality/health effects, без transient retry/fatal; исходные AC не ослаблены.
5. В plan correction добавить facade.go/facade_test.go к task-9.3, сохранить dependencies,
   completed history tasks 9.1/9.2, baseline FAIL и все mandatory validations.

Evidence: status.md и logs `/tmp/t63-task93-repro-final.log`, `/tmp/t63-task92-regression1.log`,
`/tmp/t63-task91-dispatcher-suite-final.log`; baseline документов до approval —
`/tmp/t63-r26-approval-baseline`. Временные logs вспомогательные: reviewer обязан проверить
исходные test assertions и normative text, а не объявлять PASS по наличию файла.

После D с результатом ГОТОВО К ПЛАНИРОВАНИЮ — отдельная актуализация/approval plan по 07;
после актуального плана — продолжение task-9.3. Checkpoint phase-9 и независимый 06 остаются обязательными.
Основание текущей остановки: 07 §5.2, «подготовь handoff с revisions и closure checks, затем
остановись для новой сессии»; автор C не принимает изменённую спецификацию сам (§5.1).


## 36. Независимая D r8, approval T63-PLAN-R12 и execution

Дата: 2026-10-04. D: verification r8 ГОТОВО К ПЛАНИРОВАНИЮ по 3/3/9, OPEN VER 0. Пользователь «продолжай» разрешил E. Полный draft/diff r12 предъявлен; SHA-256 draft `3ebfafd3d8eb5592e147c8a160193290e340bd97b25981ad496ca0b29312caef`.

Пользователь **«действуй»** одобрил exact T63-PLAN-R12 и execution всех remaining tasks 9.3–9.7. Plan r12/status записаны; approved C token/inventory механизм, 13 artifacts task-9.3, 12 exact barrier cases + race, прежние validations и 97-AC checkpoint. Completed tasks/checkpoints и task-9.3 r11 definition сохранены как история. Новая phase не нужна: явно одобренный §35 меняет BLOCKED task-9.3, а не completed work.

Решение blocker: C r9 + независимая D r8 + approved plan r12 актуализируют lineage 3/3/9/8. Прежние FAIL остаются evidence, не runtime PASS. E COMPLETE; FIX-001/004 correction дополнение PLANNED, F task-9.3 IN_PROGRESS. Никакие FVER не закрыты.

Полное plan approval покрывает все оставшиеся tasks/phases и checkpoints по task_flow §§4.4/4.7 и AGENTS; legacy separate-command/checkpoint approval rules не добавляют остановок. После успешного исполнения — обязательный handoff в независимый 06. Safety прежняя: только testdb.URL(t)/disposable *_test, без production DB/live/generation/commit.


## 37. T63-CANONICAL-R29 — canonical trade replay, единый impact A/B/C

Дата: 2026-10-04. Статус пакета: PROPOSED / AWAITING_APPROVAL.
Команда пользователя «выполняй correction flow» разрешает анализ и предъявление пакета; она не объявляется
approval ещё не показанных решений. В этом проходе изменён только журнал.

### 37.1. Входной snapshot и источник

- REQ r3 / AC r3 / CON r9 / VER r8 READY; plan r12 APPROVED, based_on 3/3/9/8.
- Overall и phase-9 BLOCKED; tasks 9.1–9.3 COMPLETE, 9.4 BLOCKED, 9.5–9.7 NOT_STARTED.
  Phases 1–8 COMPLETE и checkpoints APPROVED; последний checkpoint — phase-8. Phase-9 checkpoint отсутствует.
- FVER r4: OPEN MAJOR FVER-003/004/005/006/008/014/015. Этот пакет ничего не закрывает.
- Baseline текущих 12 документов/потенциальных artifacts: `/tmp/t63-canonical-correction-r29/manifest.json`
  и копии по относительным paths. Это новый pre-correction snapshot, не доказательство происхождения
  предыдущих dirty hunks. Checkout содержит множество unrelated изменений, они сохраняются.
- REQ SHA-256 `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca`;
  AC `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08`;
  CON `3b85b5fdaef29d80bfbfd02c3ef2271f7079b062120c1707fae951ec99f0a7d1`;
  VER `de21bf3276f5cc91f41659887421a747aec01d2a954743282ed74fc36d4b46fc`.
- Source: последний blocker task-9.4 в status.md; команда dispatcher
  `go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-DATA-013$'`
  с TEST_DATABASE_URL только `shares_analyzer_test`, log `/tmp/t63-task94-canonical-blocker.log`.
  Реальная fixture создаётся через testdb; факт inserted публичным TradeStore.InsertOutcome.
- EXECUTED: same-alias/decimal positive control PASS; новый canonical-only trade с пустым raw OrderID
  и доказанным UUID принят как TradeInserted. Повтор через ApplyTrade с O1 того же UUID возвращает
  `content conflict for trade`; DB/memory snapshots неизменны. AC-DATA-013 FAIL.
  Fresh-book ветка после failing assertion не исполнена; не засчитывается PASS.
- INSPECTED: `readTradeReplay` включает raw `order_id` в общий content equality. Первый отказ предшествует
  `sameOrderIdentityReplay`. Последний при пустом raw допускает только отсутствие обоих UUID, поэтому
  canonical-only → canonical-only также требует проверки (пока INSPECTED, не runtime evidence).
  Повторное чтение после parent locks использует то же raw equality.

### 37.2. Реестр и границы FIX-018

| FIX | Source | Type / severity | Status | Связи | Closure |
|---|---|---|---|---|---|
| FIX-018 | task-9.4 blocker AC-DATA-013 | IMPLEMENTATION_ONLY + PLAN_OR_PROCESS / MAJOR | PROPOSED | REQ-DATA-012; AC-DATA-013/014; CON-DATA-008; связан с evidence FVER-003/004 | Canonical replay no-op и сохранённые отрицательные/legacy guards, затем независимый 06 |

Новый ID выбран после проверки реестра (прежний max FIX-017). FIX-006 имеет другую причину:
parent validation до exact legacy orphan replay. Здесь дефект equality для обычного canonical fact;
объединение скрывало бы разные closure checks. FIX-006 сохраняется как regression dependency.

Outcome: TradeStore различает canonical equivalence обычного trade и source-exact legacy replay.
Одинаковый account/trade key, существенное содержимое и доказанная canonical identity дают
TradeCompatibleReplay, независимо от наличия raw alias в первоначальном факте. Нет UPDATE/enrichment,
новой identity, повторного apply/пересчёта. Различная canonical identity или изменённое содержимое — отказ.

Included: comparison/arbitration в finam_trade.go, store regression matrix, реальный component
live/recovery replay, документация Store. Excluded: новые aliases или их слияние, ослабление owner/unknown
checks, reinterpretation ExecID как OrderID, schema/migrations/backfill, изменение broker DTO/API,
новые locks/retries, redesign книги/гейтов, исправление остальных FVER в этой correction task.

Исключение task_flow §3.4 неприменимо: task-9.4 test-only, а correction меняет runtime решение
ContentConflict → CompatibleReplay; это не inventory/editorial поправка. Уже выполненные test-only
улучшения task-9.4 сохраняются.

### 37.3. Последовательный анализ A → B → C

| Слой | Результат | Обоснование и точная дельта |
|---|---|---|
| A / REQ r3 | NO_CHANGE | REQ-DATA-012 уже требует canonical comparison, compatible aliases и numeric equality; REQ-REC-009 запрещает повторные effects. Proposed нормативный diff пуст. |
| B / AC r3 на REQ r3 | NO_CHANGE | AC-DATA-013 прямо требует no-op для другого доказанного alias, decimal/receive variations; AC-DATA-014 требует refusal для семи изменённых полей. AC-REC-004/005/006 сохраняют exact orphan exception. Proposed diff пуст, oracles не ослабляются. |
| C / CON r9 на 3/3 | NO_CHANGE | CON-DATA-008 назначает TradeStore владельцем canonical dedup; CON-DATA-003/013 определяют exact legacy/unknown ограничения; CON-CONC-002/003 — arbitration и lock order; CON-TEST-001/002 и CON-DOC-001 — evidence/docs. Все четыре write paths уже в утверждённом inventory с соответствующей responsibility. Proposed CON/ADR diff пуст. |

Конкретный implementation impact внутри существующего механизма:

1. Разделить равенство существенного содержимого и raw representation. Для persisted legacy_source
   сохранить точное исходное raw/content сравнение до проверки отсутствующих parents; caller legacy flag
   не даёт исключения. Legacy replay не обогащает исходную историю.
2. Для обычного fact сравнивать canonical UUID; предъявленный raw O проверять как typed OrderID в том же
   account существующим read-only lookup/unknown guard. Если одновременно предъявлен UUID, он должен
   совпасть с доказанным alias. UUID не является разрешением обойти scope/owner проверки или угадывать
   отсутствующую identity. Пустой raw с UUID сравнивается по canonical reference; отсутствие UUID/alias
   не превращается в wildcard. Существующий допустимый no-identity случай не расширяется.
3. Применить одно правило к раннему replay и повторному arbitration read. Сохранить transaction ownership
   WithTx, sorted typed keys → parents → identity/payload/trade, без новых key classes, nested commits
   и lock inversion. Read-only comparison не materialize-ит aliases.
4. Consumers ApplyTrade/insertTradeWithRetry/recovery уже трактуют CompatibleReplay как no-op;
   production изменения этих consumers не нужны. Проверить это через реальные entrypoints.

### 37.4. Полный proposed write inventory

| Path | Action | Responsibility / consumers |
|---|---|---|
| `internal/store/finam_trade.go` | modify | Canonical content comparison и обе replay ветки; публичные Insert/InsertOutcome, position bound adapter |
| `internal/store/order_identity_store_test.go` | modify | Direct store canonical/alias matrix, no mutation, legacy/unknown и transaction regression через существующие DB fixtures |
| `internal/trading_robot/position/account_identity_test.go` | modify | Сохранить reproducer AC_DATA_013 и усилить live/recovery/fresh-book positive/negative assertions; не присваивать correction остальную attribution matrix task-9.4 |
| `docs/robot/store.md` | modify | Отразить обычный canonical no-op отдельно от source-exact orphan exception и неизменный lock/transaction contract |

Inspection/regression consumers, без proposed edits: `internal/store/order_identity_store.go`,
`internal/store/account_scope.go`, `internal/store/account_identity_migration_test.go`,
`internal/trading_robot/position/shared.go`, `trade_apply.go`, `trade_recovery.go` (последние два в том же
position каталоге), существующие `internal/store/finam_trade_store_test.go`.
Interfaces/config/schema/DI/mocks/generated artifacts не меняются, новые paths не требуются.
Protocol files позднее по соответствующему этапу: plan.yaml/status.md/fixes-and-updates.md и новый checkpoint;
сейчас разрешена только запись журнала. Перед execution — сверка с snapshot для сохранения user work.

### 37.5. Validation и риски

Все перечисленные проверки — PROPOSED / NOT_RUN в текущем analysis; прежний FAIL сохранён.

- Direct Store: canonical-only → O alias; canonical-only → same UUID; O → same O; O → same UUID без raw;
  size 1.0/1.00 и изменённый CreatedAt. Один trade, TradeCompatibleReplay, неизменные facts/identities/parents.
- Negative: другой canonical UUID, raw/UUID disagreement, unknown raw, foreign account; изменение каждого
  robot/position/canonical order/symbol/side/size/price. Typed refusal и полный snapshot без mutations.
  Не подменять conflict «успешным replay» по одному лишь trade_id.
- Component: AC-DATA-013/014 через live и recovery, существующий и fresh book; неизменные DB aggregates,
  memory/gates/apply effects, no segment creation на replay. Decimal/receive variants сохраняются.
- Regression: настоящий migrated orphan exact no-op без parents; changed/new orphan refusal;
  unknown source/ref markers не обходятся candidate UUID. Existing canonical-only fixtures не создаются
  synthetic UPDATE и ExecID никогда не передаётся в OrderID.
- WithTx: прежняя принадлежность transaction caller-у, rollback без сохранённых effects; существующие
  concurrency/lock suites подтверждают отсутствие нарушения порядка и одну запись для одного trade key.
- Минимальные execution команды: assigned dispatcher AC-DATA-013/014; direct store новый exact target,
  затем existing store ^TestT63 и position suite. Полные команды, mandatory preconditions и checkpoint
  oracle фиксируются в E; testdb.URL(t), фактическая БД *_test, zero SKIP, diff-check обязательны.

Главный риск — случайно расширить legacy exception или считать любой предъявленный UUID доказательством.
Его закрывают отдельные raw-exact/canonical ветки, typed lookup и отрицательная матрица.
Простое удаление SQL raw equality без проверки canonical identity отклонено: пропускает конфликт заявки.
Raw normalization/UPDATE старой строки отклонены: нарушают no-enrichment и append-only.
Подстановка ExecID в OrderID отклонена: нарушает typed namespaces.
Ослабление AC-DATA-013 или сохранение только decimal positive control отклонены: скрывают observed FAIL.
Rollout без миграций/конфигурации; rollback кода возвращает ложный отказ, не требует изменения данных.

### 37.6. D reuse, downstream E и обязательный gate

Предложен допустимый REUSE VER r8 по 07 §5.1; это не новая независимая verification.
Доказательство: FIX-018 implementation/plan defect, полностью покрыт REQ-DATA-012, AC-DATA-013/014,
CON-DATA-008 и legacy/concurrency guards; нормативные hashes и lineage 3/3/9 прежние.
VER r8 READY с OPEN VER=0 проверяет полный active inventory. Каждый proposed path уже входит в CON r9
с прежней responsibility; test seams — существующие testdb fixtures/public Store и real Book,
rollout/safety/locks/owner unchanged. Меняется task-level allocation, не общий verified change surface.
Если execution потребует нового механизма/guard contract, этот reuse прекращает действовать: возврат C/D.

После approval пакета: зафиксировать A/B/C NO_CHANGE и основание reuse, затем этап E с отдельным
предъявлением plan r13. Proposed routing E: новая phase-10/task-10.1 с atomic production+tests+docs,
зависимость от completed phase-8 и выполненных tasks 9.1–9.3. Не ставить phase-9 COMPLETE в dependency
новой correction: это создало бы цикл с blocked 9.4. Correction выполняется как явно одобренное
прерывание phase-9; после checkpoint-10 возобновляется прежняя 9.4 с исходными artifacts/oracles,
затем 9.5–9.7. Конкретный YAML, coverage/validation/checkpoint union и routing предъявляются в E;
это impact-предложение, не запись/approval нового плана. Task-9.3 и все completed evidence неизменны.

| Gate | Пакет | Решение |
|---|---|---|
| A/B/C + outcome/routing FIX-018 | T63-CANONICAL-R29, §37 | AWAITING_APPROVAL |
| D | REUSE VER r8, основание выше | PROPOSED, без новой проверки |
| E | Plan r13 follow-up | NOT_STARTED; YAML ещё не предъявлен |
| F / новый 06 | Исполнение / независимая приёмка | NOT_STARTED; FVER r4 не изменяется |

Остановка по `.claude/promts/07-fixes-and-updates.md` §1.4:
«После показа полного пакета запроси одно approval. Оно покрывает только перечисленные FIX и exact deltas».
Ожидаемое решение: `ОДОБРЯЮ T63-CANONICAL-R29` либо `ДОРАБОТКА: ...`.
Это approval outcome/границ correction и NO_CHANGE A/B/C, не скрытого будущего plan/code diff.
Дальнейшее full-plan approval покрывает tasks/checkpoints без дополнительных execution gates согласно
приоритетным task_flow §§4.4/4.7 и AGENTS.md. Независимый 06 остаётся обязательным.


## 38. Approval T63-CANONICAL-R29 и предложение T63-PLAN-R13

Дата: 2026-10-04. Пользователь «одобряю» после полного пакета §37 и явного запроса
`ОДОБРЯЮ T63-CANONICAL-R29`. Это единое approval точного outcome/границ FIX-018, A/B/C NO_CHANGE
и предложенного reuse VER r8; оно не объявляется approval нового плана ниже.

| Решение | Evidence | Результат |
|---|---|---|
| FIX-018 outcome/routing | «одобряю», пакет T63-CANONICAL-R29 §37 | PROPOSED → APPROVED |
| A / requirements | То же единое approval | NO_CHANGE, r3 и SHA прежние |
| B / acceptance criteria | То же единое approval | NO_CHANGE, r3 на REQ r3 и SHA прежние |
| C / constraints | То же единое approval | NO_CHANGE, r9 на 3/3 и SHA прежние |
| D / verification reuse | Одобренное основание §37.6; повторная сверка hashes/lineage | REUSE r8 READY на 3/3/9; OPEN VER=0, новой независимой проверки не заявлено |
| E / correction plan | T63-PLAN-R13, полный diff ниже | PROPOSED / AWAITING_APPROVAL |

Нормативных edits нет. Достаточность прежней D обоснована §37.6 и неизменностью всех четырёх
write paths/responsibilities, test seams, safety и rollout; 07 §5.1 допускает reuse. Переход к E выполнен
после approval уже показанного решения reuse, без выдуманного нового D verdict.

### 38.1. Конкретная дельта E

- Новая phase-10/task-10.1: production canonical replay и обязательные тесты/docs одной атомарной задачей.
- Четыре modify artifacts: `internal/store/finam_trade.go`, `internal/store/order_identity_store_test.go`,
  `internal/trading_robot/position/account_identity_test.go`, `docs/robot/store.md`.
- Dependencies: completed phase-8, tasks 8.1/9.1/9.2/9.3. Новый эффективный resume gate для 9.4:
  task-10.1 COMPLETE + checkpoint-10 APPROVED. Это additive routing; definition 9.4 не переписывается.
- До checkpoint-10 phase-9/task-9.4 остаются BLOCKED. После PASS — записать разрешение blocker с evidence,
  возобновить 9.4, затем 9.5–9.7 и полный исходный checkpoint-9. Никакого цикла phase-9 ↔ phase-10.
- Шесть validations: baseline/guards; direct Store matrix; composed component AC-DATA-013/014 и
  orphan/unknown regression; race; существующий full Store/position/executor regression harness;
  static diff/docs/locks. Все mandatory; exact test cases и oracles — в YAML/diff ниже.
- Checkpoint-10 проверяет PASS всего ledger, четыре artifacts, сохранность legacy/unknown guards и истории;
  не закрывает FVER и не заменяет checkpoint-9. Повторный запуск без нового изменения не требуется.
- Approval T63-PLAN-R13 покрывает phase-10 и весь оставшийся phase-9, включая checkpoints по AGENTS/05
  и task_flow §§4.4/4.7. Отдельная команда execution и approvals между прошедшими checkpoints не нужны.
- Scope DB/live/commit не расширен; тесты только через testdb в disposable *_test. Новые механизмы
  или normative delta возвращаются в C/D, не добавляются execution-агентом молча.

### 38.2. Артефакты для review и проверки

- Полный candidate: `/tmp/t63-plan-r13-review/plan-r13.yaml`.
- SHA-256 candidate: `b2b6bdc93b2540ced3044fd1dbe22dcb20bbd61c321971794fadfd42ad3d28a6`.
- Review diff: `/tmp/t63-plan-r13-review/plan-r13.diff` (также полностью ниже).
- Baselines: `before-plan.yaml`, `before-status.md`, `before-fixes-and-updates.md` в том же каталоге.
- Static evidence: `/tmp/t63-plan-r13-review/static-validation.txt`.

STATIC PASS: YAML parse; lineage/hashes 3/3/9/8; структурное равенство всех прежних phases/tasks 1–9,
coverage и registry; DAG с дополнительным resume gate ацикличен; четыре paths существуют и входят в CON r9;
skills существуют; REQ/AC/CON IDs найдены; validations полны; checkpoint union равен task artifacts.
Рабочие plan.yaml/status.md побайтно прежние. Runtime tests, DB/migrations, code edits: NOT_RUN в E.
Начальный запуск YAML parser без require date завершился NameError до чтения плана; импорт Date добавлен,
повторный parse PASS. Это ошибка инструмента планирования, не runtime validation failure.

### 38.3. Полный proposed diff plan r12 → r13

```diff
--- plan-r12.yaml
+++ plan-r13.yaml
@@ -5,13 +5,16 @@
   service: finam-downloader
   spec_dir: spec/t-63. account-identity-scoping
   status: ГОТОВО К РЕАЛИЗАЦИИ
-  revision: 12
+  revision: 13
   based_on:
     requirements_revision: 3
     acceptance_criteria_revision: 3
     constraints_revision: 9
     verification_revision: 8
   revision_changes: >-
+    Revision 13 (PROPOSED): approved T63-CANONICAL-R29/FIX-018; NO_CHANGE inputs 3/3/9/8, VER r8 reuse.
+    Новая phase-10/task-10.1 исправляет canonical trade replay, четыре artifacts; затем resume phase-9/task-9.4.
+    Определения phases/tasks 1–9 и их checkpoints/history не переписываются; routing/coverage дополнены r13.
     Revision 12 (APPROVED): T63-C-RESET-R26 и независимая VER r8; inputs 3/3/9/8.
     Task-9.3 получает inventory/token invalidation, два facade paths и обязательные barrier/race validations.
     Phase-9 продолжается; completed 9.1/9.2 и остальные definitions/history не переписываются.
@@ -40,6 +43,7 @@
     13 artifacts, прежняя lineage 3/3/8/7. Task-7.1 была BLOCKED на preflight до production-правок.
     История r3, completed tasks и approved checkpoints сохранены.
   approval:
+    correction_revision_13: "NOT_RECEIVED: T63-PLAN-R13 PROPOSED; approval покрывает phase-10 и остаток phase-9/checkpoints без отдельной команды execution."
     correction_revision_12: 'APPROVED: пользователь «действуй» после предъявления T63-PLAN-R12, 2026-10-04; полный остаток phase-9, задачи 9.3–9.7 и checkpoints. Исходный draft SHA-256 3ebfafd3d8eb5592e147c8a160193290e340bd97b25981ad496ca0b29312caef.'
     correction_revision_11: 'APPROVED: пользователь «продолжай» после полного T63-PLAN-R11 в fixes-and-updates.md r24 §32, 2026-10-03. Execution требует отдельной команды.'
     correction_revision_7: >-
@@ -77,13 +81,13 @@
       Перед execution повторить relevant inventory/status/diff; сохранить baseline каждого task artifact. Не включать user
       WIP в task evidence и не откатывать его. При новом path или неразделимом конфликте — blocker/02 либо 07 по lifecycle.
   execution_policy:
-    max_phases: 9
+    max_phases: 10
     max_tasks_per_phase: 7
     phase_checkpoint_required: true
     sequential_tasks: true
     correction_phase_approval_required: false
     execution_requires_separate_user_command: false
-    implementation_session: "После approval r12 и инициализации AGENTS/05 продолжить весь остаток phase-9; task_flow §§4.4/4.7 имеет приоритет над legacy separate-command gates. Новый 06 — независимая сессия."
+    implementation_session: "После approval r13 и инициализации AGENTS/05 выполнить phase-10, затем автоматически возобновить 9.4–9.7 и checkpoint-9; task_flow §§4.4/4.7. Correction routing r13 имеет приоритет над обычным выбором BLOCKED task. Новый 06 — независимая сессия."
     high_context_policy: >-
       Каждая high-задача требует предупреждения и достаточного свежего контекста. Две широкие contract migrations task-2.1/task-3.1
       — отдельные execution units; нельзя завершать их по частичным compile/behavior results.
@@ -6754,6 +6758,285 @@
             Все reset/refusal/inventory cases доказаны, token/IDs commit защищён; recalc/pre-RPC refusal и независимые controls
             сохранены. Все прежние CP checks и 97 исходных AC обязательны.
       next_phase: "FINAL: checkpoint по полному approval r12 → skill update/handoff → независимый этап 06"
+  - id: phase-10
+    name: Canonical trade replay — correction FIX-018
+    objective: Совместимый canonical trade replay возвращает no-op независимо от raw
+      representation; изменённый content и unknown остаются отказом.
+    depends_on_phases:
+    - phase-8
+    tasks:
+    - id: task-10.1
+      name: Исправить каноническое сравнение повторной сделки
+      objective: Совместимый canonical trade replay возвращает no-op независимо от raw
+        representation; изменённый content и unknown остаются отказом.
+      description: FIX-018; source blocker task-9.4 / AC-DATA-013; approved T63-CANONICAL-R29
+        §37. Canonical UUID и предъявленный typed O проверяются совместно в account;
+        пустой raw не wildcard. LegacySource берётся из persisted source, exact legacy
+        replay не требует отсутствующих parents и не enrich-ит историю. Одинаковая политика
+        в раннем и повторном arbitration read; без новых locks, schema, interfaces или
+        retry. Production+tests+docs атомарны. FIX-006 и task-9.3 гарантии сохраняются.
+      artifact:
+      - path: internal/store/finam_trade.go
+        action: modify
+        responsibility: Разделить canonical comparison обычного trade и raw-exact legacy
+          replay в обоих arbitration reads; no writes на replay, прежние account/unknown/owner/WithTx/locks.
+      - path: internal/store/order_identity_store_test.go
+        action: modify
+        responsibility: 'TestT63R13CanonicalReplay: достигающие public-store positive/negative,
+          WithTx и barrier cases на disposable fixture; сохранить существующие orphan/unknown/concurrency
+          tests.'
+      - path: internal/trading_robot/position/account_identity_test.go
+        action: modify
+        responsibility: 'Усилить только AC_DATA_013/014 в TestT63R11Attribution: live/recovery
+          × existing/fresh, no-effects; сохранить остальные partial scenarios task-9.4
+          и helpers.'
+      - path: docs/robot/store.md
+        action: modify
+        responsibility: Описать canonical no-op и source-exact exception; locks/WithTx/owner/safety
+          unchanged.
+      depends_on:
+      - task-8.1
+      - task-9.1
+      - task-9.2
+      - task-9.3
+      execution_preconditions:
+      - Полное approval T63-PLAN-R13; отдельная execution команда не нужна.
+      - phase-8 COMPLETE/APPROVED; tasks 9.1–9.3 COMPLETE; correction_revision_13.routing
+        имеет приоритет над обычным выбором blocked 9.4.
+      - 'High context: оценить запас до правок, сохранить отдельный baseline четырёх
+        paths; source runtime FAIL не перезаписывать.'
+      skills_to_load:
+      - core/code-style
+      - core/testing
+      - domain/store
+      - domain/trading-position
+      context_budget: high
+      context_budget_reason: Canonical persistence arbitration, source-exact exception,
+        unknown guards и реальные live/recovery effects требуют связной проверки.
+      requirement_coverage:
+      - REQ-DATA-012
+      - REQ-REC-004
+      - REQ-REC-005
+      - REQ-REC-009
+      - REQ-ERR-002
+      - REQ-ERR-003
+      ac_coverage:
+      - AC-DATA-013
+      - AC-DATA-014
+      - AC-REC-004
+      - AC-REC-005
+      - AC-REC-006
+      - AC-ERR-014
+      constraint_coverage:
+      - CON-DATA-003
+      - CON-DATA-008
+      - CON-DATA-013
+      - CON-CONC-002
+      - CON-CONC-003
+      - CON-SEC-001
+      - CON-TEST-001
+      - CON-TEST-002
+      - CON-DOC-001
+      risks:
+      - Удаление raw equality без canonical proof пропускает conflict.
+      - Legacy bypass и UUID trust могут ослабить owner/unknown checks; отрицательные
+        cases обязательны.
+      - 'Пересечение с partial task-9.4: сохранить baseline и остальные AC targets;
+        затем возвращать ownership последовательно.'
+      validation:
+      - id: VAL-10.1-001
+        type: static
+        command: Сверить 3/3/9/8 и hashes; сохранить baseline четырёх artifacts. Прочитать
+          source FAIL /tmp/t63-task94-canonical-blocker.log и сопоставить с неизменённым
+          reproducer; инвентаризировать обе replay branches и callers до production
+          edits.
+        preconditions: Plan r13 APPROVED; phase-8 COMPLETE/APPROVED; tasks 9.1–9.3 COMPLETE.
+          Task-9.4 остаётся BLOCKED. Новые user hunks сохранены.
+        proves:
+        - CON-DATA-003
+        - CON-DATA-008
+        - CON-DATA-013
+        - CON-CONC-002
+        - CON-CONC-003
+        - CON-SEC-001
+        - CON-TEST-001
+        - CON-TEST-002
+        - CON-DOC-001
+        expected: Baseline и source FAIL доступны; четыре paths существуют и совпадают
+          с approved inventory; unknown/orphan guards и WithTx/locks перечислены. Старый
+          FAIL не выдан за новый запуск.
+      - id: VAL-10.1-002
+        type: store-integration
+        command: go test -json -count=1 ./internal/store -run '^TestT63R13CanonicalReplay$'
+        preconditions: Только internal/testdb.URL(t), фактическая *_test БД; новые direct
+          tests используют существующую disposable migration fixture до D3. Dispatcher/regression
+          сами создают чистую *_test и не мигрируют общую БД. Goose и PostgreSQL доступны.
+          Никаких shares_analyzer, live/RPC, secrets, make generate или production migrations.
+          Проверять Run+Pass всех обязательных cases; SKIP/FAIL/zero-run не PASS.
+        proves:
+        - AC-DATA-013
+        - AC-DATA-014
+        - AC-REC-004
+        - AC-REC-005
+        - AC-REC-006
+        - AC-ERR-014
+        - CON-DATA-003
+        - CON-DATA-008
+        - CON-DATA-013
+        - CON-CONC-002
+        - CON-CONC-003
+        expected: Новый target и все cases из correction_revision_13.required_store_cases
+          реально Run+Pass. Public InsertOutcome создаёт normal fact; compatible cases
+          возвращают TradeCompatibleReplay, один неизменный fact/parents/aliases. Negative
+          cases дают typed refusal, без mutation. WithTx rollback принадлежит caller;
+          конкурентный replay после transaction barrier даёт один fact, без deadlock.
+          Сохранены orphan/unknown guards.
+      - id: VAL-10.1-003
+        type: component+store-integration
+        command: go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^(AC-DATA-013|AC-DATA-014|AC-REC-004|AC-REC-005|AC-REC-006|AC-ERR-014)$'
+        preconditions: Только internal/testdb.URL(t), фактическая *_test БД; новые direct
+          tests используют существующую disposable migration fixture до D3. Dispatcher/regression
+          сами создают чистую *_test и не мигрируют общую БД. Goose и PostgreSQL доступны.
+          Никаких shares_analyzer, live/RPC, secrets, make generate или production migrations.
+          Проверять Run+Pass всех обязательных cases; SKIP/FAIL/zero-run не PASS.
+        proves:
+        - AC-DATA-013
+        - AC-DATA-014
+        - AC-REC-004
+        - AC-REC-005
+        - AC-REC-006
+        - AC-ERR-014
+        expected: 'Все named targets из неизменённого registry r11 Run+Pass. AC-DATA-013
+          live/recovery × existing/fresh book: raw/UUID-compatible repeats, decimal/CreatedAt
+          variants no-op, snapshots DB и memory/gates прежние, нет apply/segment/aggregate
+          effects. AC-DATA-014 семь content fields live/recovery rejected. Настоящие
+          orphan exact/changed/new и unknown marker controls проходят. Не засчитывать
+          только store-level PASS за component oracle.'
+      - id: VAL-10.1-004
+        type: race+store-integration
+        command: go test -race -json -count=1 ./internal/store -run '^TestT63R13CanonicalReplay$'
+        preconditions: Только internal/testdb.URL(t), фактическая *_test БД; новые direct
+          tests используют существующую disposable migration fixture до D3. Dispatcher/regression
+          сами создают чистую *_test и не мигрируют общую БД. Goose и PostgreSQL доступны.
+          Никаких shares_analyzer, live/RPC, secrets, make generate или production migrations.
+          Проверять Run+Pass всех обязательных cases; SKIP/FAIL/zero-run не PASS.
+        proves:
+        - CON-CONC-002
+        - CON-CONC-003
+        - CON-TEST-002
+        expected: Все cases target Run+Pass без race; race дополняет barrier/transaction
+          assertions VAL-10.1-002, не заменяет их.
+      - id: VAL-10.1-005
+        type: component+store-integration
+        command: go test -v -count=1 ./internal/store -run '^TestSourceMarkerRegressionSuite$'
+        preconditions: Только internal/testdb.URL(t), фактическая *_test БД; новые direct
+          tests используют существующую disposable migration fixture до D3. Dispatcher/regression
+          сами создают чистую *_test и не мигрируют общую БД. Goose и PostgreSQL доступны.
+          Никаких shares_analyzer, live/RPC, secrets, make generate или production migrations.
+          Проверять Run+Pass всех обязательных cases; SKIP/FAIL/zero-run не PASS.
+        proves:
+        - CON-DATA-008
+        - CON-DATA-013
+        - CON-CONC-002
+        - CON-CONC-003
+        - CON-TEST-002
+        expected: Store ^TestT63, полные position/executor suites PASS на disposable
+          схеме, zero SKIP. Включая existing unknown/source/ref guards и writer concurrency.
+          Падающий обязательный тест блокирует COMPLETE, а не исключается из фильтра.
+      - id: VAL-10.1-006
+        type: static
+        command: Сверить task diff с pre-execution baseline; проверить docs и no-enrichment/lock
+          graph; gofmt -l internal/store/finam_trade.go internal/store/order_identity_store_test.go
+          internal/trading_robot/position/account_identity_test.go; git diff --check
+          -- internal/store/finam_trade.go internal/store/order_identity_store_test.go
+          internal/trading_robot/position/account_identity_test.go docs/robot/store.md
+        preconditions: Все runtime validations PASS; текущие normative hashes прежние.
+        proves:
+        - CON-DATA-003
+        - CON-DATA-008
+        - CON-DATA-013
+        - CON-CONC-002
+        - CON-CONC-003
+        - CON-SEC-001
+        - CON-TEST-001
+        - CON-TEST-002
+        - CON-DOC-001
+        - AC-DATA-013
+        - AC-DATA-014
+        expected: Только четыре owned paths и protocol files; gofmt не выводит paths,
+          diff-check чист; нет нового schema/interface/retry/lock механизма. Source
+          legacy exact exception не расширен. Docs различают canonical и source-exact
+          replay. Task-9.4 partial tests, task-9.3 evidence и user baseline сохранены.
+      done_when:
+      - Все VAL-10.1-001…006 PASS, каждый required case исполнен; SKIP/NOT_RUN запрещены.
+      - Четыре artifacts реализуют approved outcome; no schema/API/lock/retry expansion,
+        нормативные inputs unchanged.
+      - Нет pending blocker этой correction; phase checkpoint обязателен перед возобновлением
+        task-9.4.
+    checkpoint:
+      name: Canonical trade replay совместим, source/unknown guards сохранены
+      approval_required: false
+      stop_after_validation: false
+      artifact_union:
+      - internal/store/finam_trade.go
+      - internal/store/order_identity_store_test.go
+      - internal/trading_robot/position/account_identity_test.go
+      - docs/robot/store.md
+      ac_coverage:
+      - AC-DATA-013
+      - AC-DATA-014
+      - AC-REC-004
+      - AC-REC-005
+      - AC-REC-006
+      - AC-ERR-014
+      constraint_coverage:
+      - CON-DATA-003
+      - CON-DATA-008
+      - CON-DATA-013
+      - CON-CONC-002
+      - CON-CONC-003
+      - CON-SEC-001
+      - CON-TEST-001
+      - CON-TEST-002
+      - CON-DOC-001
+      criteria:
+      - task-10.1 COMPLETE со всеми шестью validations PASS и exact case evidence.
+      - Diff фазы ограничен четырьмя paths; prior/user changes сохранены; inputs 3/3/9/8
+        не менялись.
+      - Canonical replay проходит, negative/legacy/unknown regression PASS, новый механизм
+        вне C не добавлен.
+      - Checkpoint APPROVED по full-plan r13; FIX-018 IMPLEMENTED, не VERIFIED; FVER
+        r4 untouched.
+      validation:
+      - id: CP-phase-10-evidence
+        type: static
+        command: Проверить полный ledger VAL-10.1-001…006 и required cases; сверить
+          source FAIL→current PASS, component effects и regression logs. Проверить artifact
+          union и записать checkpoint_phase-10.yaml.
+        preconditions: task-10.1 COMPLETE; после последней regression нет непроверенных
+          code/test edits.
+        proves:
+        - AC-DATA-013
+        - AC-DATA-014
+        - AC-REC-004
+        - AC-REC-005
+        - AC-REC-006
+        - AC-ERR-014
+        - CON-DATA-003
+        - CON-DATA-008
+        - CON-DATA-013
+        - CON-CONC-002
+        - CON-CONC-003
+        - CON-SEC-001
+        - CON-TEST-001
+        - CON-TEST-002
+        - CON-DOC-001
+        expected: Все критерии подтверждены; mandatory PASS без SKIP; если code/test
+          изменились после regression, повторить затронутые проверки до checkpoint.
+          No runtime rerun только ради статического checkpoint.
+      next_phase: Возобновить phase-9/task-9.4 автоматически; затем tasks 9.5–9.7 и
+        исходный полный checkpoint-9. Только после обеих phases COMPLETE — independent
+        knowledge update/06.
   coverage:
     requirements:
     - id: REQ-COMP-001
@@ -14496,3 +14779,146 @@
         Все task validations и assigned supplementary VAL-R11 entries PASS; обязательных FAIL/SKIP/NOT_RUN/непокрытых
         variants нет.
       - История baseline FAIL и попыток сохранена; git diff --check чист; нет DB/live/generation/commit side effects.
+
+  correction_revision_13:
+    status: PROPOSED
+    package: T63-PLAN-R13
+    source: T63-CANONICAL-R29 §37, FIX-018, task-9.4 blocker; user «одобряю» 2026-10-04.
+    impact_approval: 'APPROVED: «одобряю» после предъявления T63-CANONICAL-R29; outcome/A/B/C
+      и D reuse, не ещё непоказанный plan.'
+    approval: 'NOT_RECEIVED: требуется approval конкретного T63-PLAN-R13.'
+    based_on:
+      requirements_revision: 3
+      acceptance_criteria_revision: 3
+      constraints_revision: 9
+      verification_revision: 8
+    verification_reuse: 'VER r8 READY, 3/3/9 и hashes unchanged, OPEN VER=0; approved
+      §37.6: все paths/responsibilities/test seams уже в CON r9, safety/rollout unchanged;
+      07 §5.1.'
+    source_plan_sha256: 319ad8d05421b1c6aca567780f9dedb0745b630fd0c649e20b41ef3049e658da
+    source_status_sha256: d6d288bd09460dcbee2e3c15546ddaa1a413e4cb71203009a0818870d98bd930
+    history_rule: Все определения phases/tasks 1–9, registry/coverage/history r11/r12
+      и прежние checkpoints остаются побайтно/структурно прежними. Новая additive mapping
+      имеет приоритет для FIX-018 и временного routing; не присваивает task-10.1 всю
+      attribution matrix.
+    routing:
+    - 'После approval r13: overall IN_PROGRESS, current phase-10/task-10.1; phase-9/task-9.4
+      BLOCKED до успешного checkpoint-10; tasks 9.5–9.7 NOT_STARTED.'
+    - 'Эффективная дополнительная resume dependency: task-9.4 требует task-10.1 COMPLETE
+      и checkpoint-10 APPROVED. Это отдельная новая связь, старое depends_on task-9.4
+      не переписывается. Task-10.1 зависит только от completed 8.1/9.1/9.2/9.3; цикла
+      нет.'
+    - 'После checkpoint-10: phase-10 COMPLETE, FIX-018 IMPLEMENTED; записать разрешение
+      runtime blocker 9.4 с evidence, phase-9/task-9.4 IN_PROGRESS и выполнить прежние
+      validations полностью.'
+    - 9.5–9.7 и checkpoint-9 обязательны в исходном scope. Overall IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION
+      только после завершения всех активных tasks и обеих phases; FVER/06 остаётся независимым.
+    artifact_ownership:
+    - path: internal/store/finam_trade.go
+      task: task-10.1
+      responsibility: Разделить canonical comparison обычного trade и raw-exact legacy
+        replay в обоих arbitration reads; no writes на replay, прежние account/unknown/owner/WithTx/locks.
+      next_writer: нет запланированных изменений; phase-9 regression проверяет результат
+      resume_rule: Task-9.4 только после task-10.1 COMPLETE/checkpoint-10 APPROVED;
+        сохраняет correction assertions и прежние oracles.
+    - path: internal/store/order_identity_store_test.go
+      task: task-10.1
+      responsibility: 'TestT63R13CanonicalReplay: достигающие public-store positive/negative,
+        WithTx и barrier cases на disposable fixture; сохранить существующие orphan/unknown/concurrency
+        tests.'
+      next_writer: task-9.4
+      resume_rule: Task-9.4 только после task-10.1 COMPLETE/checkpoint-10 APPROVED;
+        сохраняет correction assertions и прежние oracles.
+    - path: internal/trading_robot/position/account_identity_test.go
+      task: task-10.1
+      responsibility: 'Усилить только AC_DATA_013/014 в TestT63R11Attribution: live/recovery
+        × existing/fresh, no-effects; сохранить остальные partial scenarios task-9.4
+        и helpers.'
+      next_writer: task-9.4
+      resume_rule: Task-9.4 только после task-10.1 COMPLETE/checkpoint-10 APPROVED;
+        сохраняет correction assertions и прежние oracles.
+    - path: docs/robot/store.md
+      task: task-10.1
+      responsibility: Описать canonical no-op и source-exact exception; locks/WithTx/owner/safety
+        unchanged.
+      next_writer: нет запланированных изменений; phase-9 regression проверяет результат
+      resume_rule: Task-9.4 только после task-10.1 COMPLETE/checkpoint-10 APPROVED;
+        сохраняет correction assertions и прежние oracles.
+    coverage_additions:
+      fix: FIX-018
+      source_blocker: task-9.4
+      related_fver:
+      - FVER-003
+      - FVER-004
+      task: task-10.1
+      requirements:
+      - REQ-DATA-012
+      - REQ-REC-004
+      - REQ-REC-005
+      - REQ-REC-009
+      - REQ-ERR-002
+      - REQ-ERR-003
+      acceptance_criteria:
+      - AC-DATA-013
+      - AC-DATA-014
+      - AC-REC-004
+      - AC-REC-005
+      - AC-REC-006
+      - AC-ERR-014
+      constraints:
+      - CON-DATA-003
+      - CON-DATA-008
+      - CON-DATA-013
+      - CON-CONC-002
+      - CON-CONC-003
+      - CON-SEC-001
+      - CON-TEST-001
+      - CON-TEST-002
+      - CON-DOC-001
+      artifacts:
+      - internal/store/finam_trade.go
+      - internal/store/order_identity_store_test.go
+      - internal/trading_robot/position/account_identity_test.go
+      - docs/robot/store.md
+      validation:
+      - VAL-10.1-001
+      - VAL-10.1-002
+      - VAL-10.1-003
+      - VAL-10.1-004
+      - VAL-10.1-005
+      - VAL-10.1-006
+      - CP-phase-10-evidence
+      limits: Добавочное regression evidence, не закрытие всех FVER/AC остальных tasks;
+        полная phase-9 matrix неизменна.
+    required_store_cases:
+    - canonical_to_alias
+    - canonical_to_canonical
+    - alias_to_alias
+    - alias_to_canonical
+    - decimal_and_created_at
+    - different_canonical
+    - raw_uuid_disagreement
+    - unknown_raw
+    - foreign_account
+    - changed_content
+    - with_tx_rollback
+    - concurrent_replay
+    case_oracles:
+      changed_content: robot/position/canonical order/symbol/side/size/price, каждый
+        отдельно, typed refusal и unchanged full snapshot.
+      concurrent_replay: 'Две независимые DB connections: первая держит trade-key lock
+        внутри caller-owned transaction; вторая пытается equivalent replay. Barrier/наблюдение
+        ожидания, затем commit первой: одна запись и no-op второй, bounded completion;
+        не sleep-only stress.'
+      with_tx_rollback: Insert/replay через WithTx не коммитит внешнюю transaction;
+        rollback caller удаляет свой новый fact и его effects; отдельно уже committed
+        replay не меняет snapshot.
+    status_delta_after_approval: Добавить phase-10/task-10.1 NOT_STARTED, синхронизировать
+      plan revision 13, сохранить историю 9.4 BLOCKED и approval r12. Затем execution
+      lifecycle IN_PROGRESS; без дополнительного permission gate.
+    safety: Только internal/testdb.URL(t), фактическая *_test БД; новые direct tests
+      используют существующую disposable migration fixture до D3. Dispatcher/regression
+      сами создают чистую *_test и не мигрируют общую БД. Goose и PostgreSQL доступны.
+      Никаких shares_analyzer, live/RPC, secrets, make generate или production migrations.
+      Проверять Run+Pass всех обязательных cases; SKIP/FAIL/zero-run не PASS.
+    validation_state: STATIC_CHECKED; runtime NOT_RUN
```

### 38.4. Следующее действие

Ожидается `ОДОБРЯЮ T63-PLAN-R13` или `ДОРАБОТКА: ...`. До approval рабочий plan r12, status,
production/tests/checkpoints не меняются. После approval записать строго этот candidate, сменив только
approval/status metadata с PROPOSED/NOT_RECEIVED на APPROVED и добавив evidence пользовательского решения;
синхронизировать status/journal, затем автоматически начать task-10.1.

Причина остановки: `.claude/promts/07-fixes-and-updates.md` §6.5 — «До записи plan/status: …
Запроси approval correction plan». Full-plan approval разрешает дальнейшее execution без дополнительной
паузы по более приоритетным task_flow §§4.4/4.7. Независимый этап 06 остаётся отдельной сессией.


## 39. Approval T63-PLAN-R13 и начало execution

- [2026-10-04] Пользователь «одобряю» после предложения §38 одобрил весь plan r13: phase-10 и остаток phase-9/checkpoints. Candidate SHA-256 b2b6bdc93b2540ced3044fd1dbe22dcb20bbd61c321971794fadfd42ad3d28a6; записан ровно candidate с approval metadata.
- FIX-018 APPROVED → PLANNED → IN_PROGRESS; task-10.1 IN_PROGRESS. REQ/AC/CON/VER = 3/3/9/8, code ещё не исправлен, FVER r4 unchanged. После checkpoint-10 автоматический resume 9.4–9.7.


## 40. FIX-018 IMPLEMENTED, возврат к phase-9

Task-10.1 и phase-10 COMPLETE; checkpoint_phase-10.yaml APPROVED по full-plan r13. Все шесть validations PASS, evidence в status/checkpoint; первоначальный sandbox cache FAIL сохранён. Canonical replay, negative/legacy/unknown guards, WithTx и concurrency проверены. FIX-018 IMPLEMENTED, не VERIFIED; FVER r4 unchanged. Runtime blocker task-9.4 разрешён, phase-9/task-9.4 IN_PROGRESS в прежнем test-only scope.


## 41. Новый source blocker task-9.4 — process account / RequestID

После completed FIX-018 и checkpoint-10 возобновлена исходная test-only task-9.4. Новая persisted
матрица `TestT63R11ExecutorScope/AC_SEC_005` показала 6 PASS и 2 FAIL: process mismatch BUY/SELL
отказывает до RPC, но consumes RequestID, поэтому исправленный запрос того же ID игнорируется.
Final evidence `/tmp/t63-task94-executor-blocker-final.log`, diff `/tmp/t63-task94-executor-blocker.diff`.
Fixture setup/cleanup ошибки и их исправления сохранены в status.md; production исправлений не было.

Это новый source для 07, не regression canonical replay и не основание менять IMPLEMENTED FIX-018.
Plan r13 task-9.4 явно требует отдельный impact для иного runtime defect; общий execution approval
не расширяет test-only artifacts на executor.go. Task/phase/overall BLOCKED; оставшиеся tasks не пропускаются.
REQ/AC/CON/VER 3/3/9/8, FVER r4 и checkpoint-10 unchanged. Следующий шаг — пользовательский запуск
07 impact для этого blocker, с анализом scope guard/dedup и сохранением post-RPC/infrastructure safety.


## 42. T63-PROCESS-SCOPE-R34 — process account до RequestID, единый impact A/B/C

Дата: 2026-10-04. Пакет PROPOSED / AWAITING_APPROVAL. Команда «продолжай» после §41 разрешила
correction analysis; она не объявляется approval ещё не показанной interface/CON дельты.

### 42.1. Входы и evidence

| Артефакт | Фактический вход; в этом проходе не меняется |
|---|---|
| requirements / acceptance criteria | r3 / r3 READY |
| constraints / verification | r9 / r8 READY на 3/3/9, OPEN VER=0 |
| plan | r13 APPROVED; based_on 3/3/9/8 |
| status | overall/phase-9/task-9.4 BLOCKED; tasks 9.1–9.3 и 10.1 COMPLETE, 9.5–9.7 NOT_STARTED |
| checkpoints | phases 1–8 и 10 COMPLETE/APPROVED, последний созданный checkpoint-10; checkpoint-9 отсутствует |
| final verification | r4, 7 OPEN MAJOR FVER-003/004/005/006/008/014/015; этим пакетом не закрываются |

Pre-correction snapshot: `/tmp/t63-process-scope-r34/manifest.json` и `baseline/`, 24 файла:
9 protocol/normative inputs и все 15 proposed write artifacts. Снимок сохраняет имеющуюся dirty/user
работу; не доказывает её исходное авторство. Никакого rollback прежних hunks/истории.

EXECUTED source: `/tmp/t63-task94-executor-blocker-final.log`, dispatcher
`go test -v -count=1 ./internal/store -run '^TestCorrectionR11Suite$/^AC-SEC-005$'`.
Все тесты выполнялись в disposable *_test через testdb; GOCACHE в `/tmp`, без require_escalated.
Результат: шесть PASS (request/robot/position × BUY/SELL), два FAIL (process × BUY/SELL), zero SKIP.
Cleanup прошёл; более ранние setup/cleanup ошибки сохранены в status и не смешаны с runtime finding.

Для process case persisted parents/run корректны; настоящий bound OrderPlacer чужого account
с nil transport отказывает до RPC. Executor возвращает Success=false/Critical=false с owner mismatch,
но занятый seen[RequestID] сохраняется. После замены только process placer на допустимый recording
placer тот же RequestID возвращает `(nil,nil)`, fake RPC не вызывается. Exact approved oracle:
VAL-R11-SEC-005.expected — valid same request после refusal допустим и не занят dedup key.

INSPECTED полный путь: Place → ValidatePositionScope → CheckLegacyPosition → seen under mutex →
place → PlaceOrderWithComment → bound account guard. Guard ошибка попадает в общую broker-failure
ветку place, теряет typed error channel и может восприниматься facade как broker rejection.
Последнее влияние на facade — INSPECTED риск, отдельный runtime reproducer ещё NOT_RUN.
PlaceRetry также проверяет process account слишком поздно, хотя не использует seen.

### 42.2. Реестр correction

| FIX | Source | Type / severity | Status | Outcome / closure |
|---|---|---|---|---|
| FIX-019 | task-9.4 blocker AC-SEC-005, §41; related evidence FVER-003/004 | IMPLEMENTATION_ONLY + PLAN_OR_PROCESS; C mechanism clarification / MAJOR | PROPOSED | Process scope refusal до dedup/RPC, typed error до facade retry; valid corrected same ID допускается, successful/uncertain RPC dedup сохраняется |

Существующий max FIX-018 проверен; новый ID не переиспользуется. FIX-018 касается другого Store
canonical replay, остаётся IMPLEMENTED и не открывается заново. Completed task-10.1/checkpoint-10
сохраняются. Проверки новой correction не заменяют оставшиеся AC task-9.4 и phase-9 checkpoint.

### 42.3. A → B → C и принятый для предложения механизм

| Слой | Proposed outcome | Delta / основание |
|---|---|---|
| A | NO_CHANGE REQ r3 | REQ-FUNC-009 уже требует process/request/robot/position account согласованность до open/close; REQ-ERR-003 разрешает no-op только после допустимого scope; REQ-ERR-004 запрещает считать post-RPC error отсутствием эффекта. REQ-INV-004/SEC-002 сохраняются. Нормативный diff пуст. |
| B | NO_CHANGE AC r3 на REQ r3 | AC-SEC-005 задаёт отдельный process mismatch и различимый отказ/0 RPC; существующий VAL-R11-SEC-005 конкретизирует незанятый RequestID. AC-HAPPY-003, ERR-009/010/011/012/015, CONC-003/004 — positive/post-RPC/legacy/concurrency controls. Oracles не ослабляются; новых AC нет. |
| C | REVISE CON r9 → r10 на 3/3 | CON-SEC-002 уточняет обязательный pure guard interface и порядок; CON-ERR-002/003 и CON-CONC-003 сохраняют прежние semantics. §17 меняет write surface пяти прежних read-only paths и generated workflow; §20 задаёт mandatory closure checks. Точный diff ниже. |

Владелец process account остаётся concrete account-bound OrderPlacer. Добавляется обязательный
`ValidateAccount(expectedAccount string) error` в public OrderPlacer и узкий executor.orderPlacer.
Метод сравнивает с неизменным bound account, без I/O/state/metrics, возвращая существующие typed
ErrInvalidScope/ErrOwnerMismatch. Place и PlaceRetry вызывают его первым, до persisted parent/legacy
guards, mutex/seen и execution metrics. Затем сохраняется прежний execution порядок.

PlaceOrderWithComment использует тот же guard самостоятельно до buildOrder/RPC для прямых callers.
Optional type assertions и no-op validation fakes не допускаются. Все implementers и промежуточные
узкие interfaces меняются одной atomic unit. Immutable account устраняет TOCTOU между guard и RPC;
никакого нового mutable setter/account lookup/lock/lifecycle resource.

Для offline recordingOrderPlacer добавляется поле bound account и validator с отказом при незаданном
account. Прежний standalone PlaceOrder не вызывает validator и сохраняет свой сценарий; новых broker
clients/credentials в offline программе нет. Тестовые execution placers получают явный account fixture.

Проверены все PlaceOrderWithComment implementers и NewExecutor callers в internal/cmd: concrete placer,
recordingOrderPlacer, generated mock, assemblyPlacer/task65OrderPlacer, t63OrderPlacer, stubPlacer/
sleepPlacer и их executorOrderPlacer, fakePlacer, dbPlacer, t63R11EOnlyPlacer, e2ePlacer.
DI deps уже используют public OrderPlacer, production DI constructor/wiring менять не требуется.
Strategy consumers, использующие standalone PlaceOrder, остаются compile/regression controls.

### 42.4. Полный path/action inventory correction

| Path | Action | Responsibility |
|---|---|---|
| `internal/trading_robot/executor/executor.go` | modify | Обязательный pure ValidateAccount перед parent/legacy guards и seen в Place/PlaceRetry; typed refusal до metrics/RPC. |
| `internal/trading_robot/executor/executor_test.go` | modify | Bound recording placer и matrix request/process/robot/position × open/close × Place/PlaceRetry; rejected RequestID reusable, valid duplicate single RPC, post-RPC/infrastructure controls. |
| `internal/trading_robot/order_management/order_placer.go` | modify | ValidateAccount в public OrderPlacer и concrete orderPlacer; общий pure guard с прямым PlaceOrderWithComment. |
| `internal/trading_robot/order_management/order_placer_test.go` | modify | Реальный bound guard без transport: own/foreign/empty account, отсутствие I/O и согласованность прямого PlaceOrderWithComment. |
| `internal/trading_robot/order_management/mock/order_placer_mock.go` | generate | Регенерация MockOrderPlacer из объявленного source interface, новый ValidateAccount и recorder. |
| `internal/di/account_identity_integration_test.go` | modify | assemblyPlacer/task65OrderPlacer: явный bound account, валидирующий pure method; сохранить независимые process и post-RPC/cancel oracles. |
| `internal/di/robot_process_test.go` | modify | t63OrderPlacer реализует обязательный bound guard; fixture process account задан явно. |
| `internal/trading_robot/bench/tradepath_bench_test.go` | modify | executorOrderPlacer, stubPlacer/sleepPlacer согласованы с pure guard; задержка только RPC, benchmark scenario прежний. |
| `internal/trading_robot/position/db_integration_test.go` | modify | dbPlacer и e2ePlacer callsites задают bound account; сохранить реальные persisted fixtures. |
| `internal/trading_robot/position/account_identity_test.go` | modify | t63R11EOnlyPlacer с явным bound account, сохранить typed placement и весь partial attribution ledger. |
| `internal/trading_robot/position/trade_apply_e2e_test.go` | modify | e2ePlacer имеет pure guard и явный bound account, прежние financial assertions. |
| `internal/trading_robot/position/facade_test.go` | modify | Process-account typed refusal до PlaceRetry/failure transition/fatal; positive control и post-RPC Critical без изменений. |
| `cmd/strategy_comparison_tests/filtered_trend_v1/main.go` | modify | recordingOrderPlacer дополняется pure ValidateAccount для совместимости широкого OrderPlacer; исходный offline PlaceOrder сценарий не меняется. |
| `docs/robot/executor.md` | modify | Порядок process→parents→legacy→dedup→RPC, local typed refusal, без освобождения ключа после неопределённого RPC. |
| `docs/robot/order-management.md` | modify | Pure bound-account contract и повторная проверка прямого PlaceOrderWithComment; independent PlaceOrder прежний. |

Итого correction: 14 modify + 1 generate, все существующие paths. Global CON §17 после delta:
54 modify + 1 generate + 88 read-only = 143 уникальных paths; ранее 50 modify + 93 read-only.
Пять promoted paths: order_placer.go, order_placer_test.go, order_placer_mock.go,
cmd/strategy_comparison_tests/filtered_trend_v1/main.go и docs/robot/order-management.md.
Остальные десять write paths уже имели разрешение, их прежние responsibilities сохранены и дополнены.

Read-only consumers/regression: `internal/di/robot_process.go`, `internal/di/container.go`,
`internal/trading_system/strategies/filtered_trend_v1/strategy.go`, `strategy_test.go` в том же каталоге,
`cmd/strategy_comparison_tests/filtered_trend_v1/main_test.go`, production position/facade.go,
internal/types/account_identity.go, Store scope/identity guards, testdb guard, go.mod/go.sum/Makefile.
Отдельного изменения DTO/schema/transport API, migrations, runtime config, strategy behavior нет.

Generated source/output и единственная разрешаемая команда:
`mockgen -destination=internal/trading_robot/order_management/mock/order_placer_mock.go -package=mock -source=internal/trading_robot/order_management/order_placer.go`.
Никакого make generate, обновления зависимостей или ручного переписывания generated mock.
Command выполняется только по будущему approved execution plan.

### 42.5. Риски, отвергнутые альтернативы и validation

- Удалять seen после любого failed Place отклонено: неопределённый RPC мог создать заявку;
  конкурентный повтор и post-RPC persistence error не разрешают второе размещение.
- Освобождать seen только по typed error из позднего placer недостаточно: concurrent valid duplicate
  может быть подавлен между claim и cleanup; scope всё ещё проверяется после dedup, error provenance
  после RPC не гарантирован интерфейсом. Предлагается pure precheck, а не компенсация claim.
- Второй independent account в Executor constructor отклонён: возможен split-brain с actual placer;
  тогда original process mismatch остаётся непроверенным. Источник bound account должен быть один.
- Optional validator/type assertion отклонены: реализация placer без метода молча обойдёт обязательный guard.
- Изменять standalone PlaceOrder/strategy или broker retry policy не требуется и исключено из scope.

Proposed validation (NOT_RUN в analysis):

1. Direct real placer valid/foreign/empty account: чистая проверка без client; прямой
   PlaceOrderWithComment сохраняет guard. Non-empty mismatch — ErrOwnerMismatch, empty — ErrInvalidScope.
2. Persisted parents/run + recording RPC: BUY/SELL × process/request/robot/position mismatch ×
   Place/PlaceRetry. Typed error до effect; RPC/persist=0; исправленный запрос того же ID выполняется.
   Process fixture задаёт bound account самому fake до вызова guard, не обходит guard подменой lookup.
3. Уже успешно обработанный RequestID + wrong process account → typed refusal до dedup no-op;
   valid duplicate и deterministic concurrent valid duplicate дают один RPC. Race дополняет barriers.
4. Facade process mismatch: no PlaceRetry/failure transition/fatal/apply, pending завершается штатно;
   independent valid scenario проходит. Source прежнего FAIL остаётся и после исправления.
5. Broker/infrastructure failure, post-RPC persist failure/cancel: прежний dedup/Critical, без автоматического
   повторного Place. Повтор исходного ID не создаёт новую заявку; это не resolver t-58.
6. Compile всех перечисленных consumers, focused executor/order-management/facade suites, затем
   disposable Store/position/executor/DI regression и offline filtered_trend_v1 tests. Обязательные cases
   действительно исполняются, zero SKIP; runtime/live robot не запускается; testdb.URL(t), только *_test.
7. Gofmt/diff-check, generated diff только одного output, normative hashes и сохранность partial/user hunks.

Существующие UI/log labels, mutex/locks/transaction ownership, DB/migrations и deployment policy прежние.
Это source-level interface transition внутри микросервиса, весь compile closure должен быть green одной
задачей. Rollback требует вернуть interface/implementers/mock атомарно; данные/схема не меняются.

### 42.6. Точная C delta и следующий gate

Candidate: `/tmp/t63-process-scope-r34/constraints-r10-candidate.md`.
SHA-256: `471b9ade0b030862d3b799f58727d7f974a2cc0b2afbcfd6abc10e9ff5dce432`. Полный diff: `/tmp/t63-process-scope-r34/constraints-r10.diff` и ниже.
Заголовок candidate помечен PROPOSED; при approval меняется только approval metadata, а нормативный
текст и inventory записываются строго по показанной дельте.

```diff
--- constraints-r9.md
+++ constraints-r10.md
@@ -1,11 +1,11 @@
 # Архитектурные ограничения: Принадлежность счёту и изоляция процессов (t-63)
 
 Статус: ГОТОВО К ВЕРИФИКАЦИИ
-Ревизия: 9
+Ревизия: 10
 Основано на requirements revision: 3
 Основано на acceptance criteria revision: 3
 Дата: 2026-10-04
-Изменения ревизии: утверждён T63-C-RESET-R26 (ответ пользователя «да», 2026-10-04): per-symbol invalidation token и повторная проверка полного active inventory перед снятием reconciled. Уточнены CON-CONC-003/CON-ERR-003 и change surface task-9.3. Requirements/AC r3 неизменны; обязательна новая независимая verification входов 3/3/9.
+Изменения ревизии: T63-PROCESS-SCOPE-R34 / FIX-019 — обязательный pure bound-account guard до Executor dedup; атомарный interface/implementer/mock/test transition. Requirements/AC r3 прежние. Candidate r10, approval пока не получен; после записи обязательна независимая D входов 3/3/10.
 
 Нормативный вход: [requirements.md](requirements.md) и [acceptance_criteria.md](acceptance_criteria.md).
 Документ описывает целевую реализацию, а не выполненные изменения или результаты тестов.
@@ -15,7 +15,7 @@
 определены ниже. Новый источник доказательств или repair API не добавляется.
 Готовность означает готовность документа к независимой проверке, не PASS реализации.
 
-Текущая revision 9 основана на approval T63-C-RESET-R26, [журнал §35](fixes-and-updates.md#35-approval-t63-c-reset-r26-и-handoff-d). Verification r7 и plan r11 имеют прежнюю lineage 3/3/8: они сохраняются как история и не разрешают execution новой дельты до D и актуализации плана.
+Текущая revision 10 — candidate T63-PROCESS-SCOPE-R34. История r9/T63-C-RESET-R26 сохранена в журнале §§34–35. После одобренной записи r10 VER r8 и plan r13 становятся stale; completed tasks/checkpoints не переписываются. До новой независимой D и E runtime correction запрещена.
 
 Исторический источник revision 8: [утверждённый correction impact C по FIX-014](fixes-and-updates.md#12-fix-014-guarded-orderref-compatibility-adapter),
 журнал r11; предыдущие FIX-001…013 и approvals сохранены в истории. Дата решения: 2026-10-03.
@@ -1250,6 +1250,32 @@
 GetOrders отвергает запрос другого account, adapters проверяют response отдельно.
 Scope check предшествует dedup success-path, чтобы reused RequestID не скрывал неверный account.
 Account не берётся из env внутри домена. Новая auth/fencing policy не вводится.
+
+**Уточнение correction revision 10, FIX-019.**
+
+Account-bound placer остаётся единственным владельцем process account. Public OrderPlacer и узкий
+executor.orderPlacer ОБЯЗАНЫ включать `ValidateAccount(expectedAccount string) error`. Метод чистый:
+проверяет корректность account и равенство неизменному bound account, возвращает существующие typed
+ErrInvalidScope/ErrOwnerMismatch; не выполняет DB/RPC, не меняет state/dedup/metrics. Optional type
+assertion/fallback, global account и второй независимый process account в Executor запрещены.
+
+Place и PlaceRetry вызывают ValidateAccount до ValidatePositionScope/CheckLegacyPosition, до
+executor.mu/seen и до execution metrics. Затем прежние persisted parent/legacy guards, и только для
+Place — атомарная запись RequestID перед RPC. Отказ возвращается typed error; RequestID не занят,
+исправленный допустимый запрос того же ID выполняется один раз. Отказ не превращается в broker rejection.
+PlaceOrderWithComment самостоятельно вызывает тот же pure guard до buildOrder/RPC, сохраняя защиту
+прямых callers. Legacy PlaceOrder без comment и GetOrders signatures/behavior этим FIX не меняются.
+
+Обязательный interface и все implementers/narrow interfaces/mocks/tests из §17 меняются атомарно.
+Тестовые placers имеют явно заданный account и реально проверяют его; no-op validator и неявный wildcard
+не заменяют contract. Offline recordingOrderPlacer сохраняет прежний standalone PlaceOrder сценарий;
+его добавленный метод проверяет отдельное явно заданное поле account; при незаданном bound account отказывает (ErrInvalidScope), не использует wildcard/default/env. Прежний standalone PlaceOrder этого поля не требует и не вызывает ValidateAccount.
+
+Нет удаления seen по произвольному failed Place, автоматического повторного размещения или новой
+попытки после post-RPC persistence/cancel. Успешные и неопределённые RPC сохраняют прежний dedup и
+CON-ERR-002; retry/recovery policy вне этого исправления. Scope refusal через facade остаётся локальным
+по CON-ERR-003: без apply/failure-transition/PlaceRetry/fatal, pending завершается прежним способом.
+
 Причина: REQ-INV-004, REQ-FUNC-009, REQ-SEC-002. Связи: AC-HAPPY-003, AC-SEC-003, AC-SEC-005.
 
 ## 14. Performance, backpressure и resources
@@ -1369,8 +1395,8 @@
 
 ## 17. Change surface
 
-Revision 8 задаёт correction surface: **50 существующих файлов с действием modify и 93 read-only**
-(143 пути всего). История completed tasks/approved checkpoints не переписывается. Исходные create paths
+Revision 10 задаёт correction surface: **54 существующих файла с действием modify, 1 generate и 88 read-only**
+(143 пути всего; r8/r9: 50 modify и 93 read-only). Пять прежних read-only paths переведены в write surface FIX-019; новых paths нет. История completed tasks/approved checkpoints не переписывается. Исходные create paths
 уже существуют; follow-up не создаёт их заново. Перенос строки robot_infra_store_test.go ниже
 синхронизирует группировку с ранее одобренным FIX-012; разрешения paths не меняются.
 Новая task требует точного artifact и validation по будущему утверждённому плану.
@@ -1381,15 +1407,15 @@
 | `cmd/trading_robot/main_test.go` | изменить | Loader/build/start failure → ноль следующих effects, cleanup и возврат ошибки | CON-LIFE-001, CON-TEST-002; FIX 001/010/011; production bootstrap |
 | `docs/robot/account-identity-rollout.md` | изменить | D1/D3 conservation, guards и применение исправленных невыпущенных SQL после окончательного выполнения задачи | CON-DOC-001, CON-COMP-001, CON-DATA-006, CON-DATA-013, CON-ERR-003; FIX 001–011; соответствующий production contract; AC-DOC matrix |
 | `docs/robot/architecture.md` | изменить | Общий DI builder и границы подмены внешних dependencies | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix |
-| `docs/robot/executor.md` | изменить | Pre-RPC refusal против post-RPC Critical, без повторного Place | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix |
+| `docs/robot/executor.md` | изменить | Pre-RPC refusal против post-RPC Critical, без повторного Place; FIX-019: Порядок process→parents→legacy→dedup→RPC, local typed refusal, без освобождения ключа после неопределённого RPC. | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
 | `docs/robot/position-book.md` | изменить | Canonical reads/early facts/attribution и position-specific gates | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix |
 | `docs/robot/position-facade.md` | изменить | Refusal в close/recovery до worker escalation | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix |
 | `docs/robot/store.md` | изменить | Writer lock order, typed refs, KnownOrder и source replay | CON-DOC-001; FIX 001–011; соответствующий production contract; AC-DOC matrix |
-| `internal/di/account_identity_integration_test.go` | изменить | Две реальные сборки A/B, stop isolation, scoped DB и metrics | CON-TEST-001, AC-COMP-005; FIX 001/004; общий builder; internal/testdb.URL |
+| `internal/di/account_identity_integration_test.go` | изменить | Две реальные сборки A/B, stop isolation, scoped DB и metrics; FIX-019: assemblyPlacer/task65OrderPlacer: явный bound account, валидирующий pure method; сохранить независимые process и post-RPC/cancel oracles. | CON-TEST-001, AC-COMP-005; FIX 001/004; общий builder; internal/testdb.URL; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
 | `internal/di/container.go` | изменить | Bundle accessors для внешних dependencies без trading env в offline container | CON-ARCH-001, CON-LIFE-001; FIX 001; factory.go, robot_process.go |
 | `internal/di/factory.go` | изменить | Production adapters общего dependency bundle | CON-ARCH-001, CON-LIFE-001; FIX 001; container.go, robot_process.go |
 | `internal/di/robot_process.go` | изменить | Общий builder, cfg.AccountID, callbacks, diagnostics до empty return | CON-ARCH-001, CON-LIFE-001; FIX 001/010/011; main.go; оба di tests |
-| `internal/di/robot_process_test.go` | изменить | Lifecycle failure stages, настоящие callbacks, snapshot diagnostics | CON-LIFE-001, CON-SEC-001, CON-TEST-002; FIX 001/010/011; robot_process.go |
+| `internal/di/robot_process_test.go` | изменить | Lifecycle failure stages, настоящие callbacks, snapshot diagnostics; FIX-019: t63OrderPlacer реализует обязательный bound guard; fixture process account задан явно. | CON-LIFE-001, CON-SEC-001, CON-TEST-002; FIX 001/010/011; robot_process.go; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
 | `internal/store/account_identity_integration_test.go` | изменить | Parent/delete/writer races, scoped positive controls | CON-TEST-001, CON-TEST-002; FIX 001/005/009; store APIs, реальные transaction barriers |
 | `internal/store/account_identity_migration_test.go` | изменить | Historical fixtures, owner/group conflicts, conservation и rollback | CON-TEST-001, CON-TEST-002; FIX 001/006/007/008; исправленные D1/D3; clean historical schema → Up/guards/conservation |
 | `internal/store/account_scope.go` | изменить | Общая transaction preparation и parent owner checks | CON-DATA-003, CON-CONC-001; FIX 005/009; order/evidence/trade/position writers; integration tests |
@@ -1401,24 +1427,24 @@
 | `internal/store/position_store_closing_test.go` | изменить | Typed close/revert refs и adapter controls: valid O, unresolved/E-only/foreign refusal, refs/audit preservation | CON-TEST-001/002; FIX 003/009/014; position_store.go |
 | `internal/store/position_store_opening_test.go` | изменить | Typed opening refs/audit, nil pre-RPC lifecycle control, guarded adapter owner-negative и idempotency | CON-TEST-001/002; FIX 003/009/014; position_store.go |
 | `internal/store/robot_infra_store_test.go` | изменить | Typed `OrderRef` fixtures для open/close/replay transitions; сохранить price/PnL/audit и owner-boundary oracles | CON-ARCH-002, CON-TEST-001, CON-TEST-002; FIX-012 |
-| `internal/trading_robot/bench/tradepath_bench_test.go` | изменить | Обязательные typed методы benchmark fakes; сценарий прежний | CON-TEST-002; FIX 001/003; shared.go, trade path compile |
-| `internal/trading_robot/executor/executor.go` | изменить | Typed pre-RPC refusal и canonical validation, post-RPC Critical сохранён | CON-SEC-002, CON-ERR-002, CON-DATA-013, CON-ERR-003; FIX 004; facade, executor_test.go |
-| `internal/trading_robot/executor/executor_test.go` | изменить | Прямой Place/PlaceRetry: refs/legacy guards до RPC, no retry after RPC | CON-SEC-002, CON-TEST-002; FIX 001/004; executor.go и recording placer |
-| `internal/trading_robot/position/account_identity_test.go` | изменить | Матрица live/recovery/refusal/early facts, effects и scoped gates | CON-SEC-001, CON-DATA-007, CON-TEST-002; FIX 001/002/003/004/006; book/facade/adapters |
+| `internal/trading_robot/bench/tradepath_bench_test.go` | изменить | Обязательные typed методы benchmark fakes; сценарий прежний; FIX-019: executorOrderPlacer, stubPlacer/sleepPlacer согласованы с pure guard; задержка только RPC, benchmark scenario прежний. | CON-TEST-002; FIX 001/003; shared.go, trade path compile; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
+| `internal/trading_robot/executor/executor.go` | изменить | Typed pre-RPC refusal и canonical validation, post-RPC Critical сохранён; FIX-019: Обязательный pure ValidateAccount перед parent/legacy guards и seen в Place/PlaceRetry; typed refusal до metrics/RPC. | CON-SEC-002, CON-ERR-002, CON-DATA-013, CON-ERR-003; FIX 004; facade, executor_test.go; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
+| `internal/trading_robot/executor/executor_test.go` | изменить | Прямой Place/PlaceRetry: refs/legacy guards до RPC, no retry after RPC; FIX-019: Bound recording placer и matrix request/process/robot/position × open/close × Place/PlaceRetry; rejected RequestID reusable, valid duplicate single RPC, post-RPC/infrastructure controls. | CON-SEC-002, CON-TEST-002; FIX 001/004; executor.go и recording placer; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
+| `internal/trading_robot/position/account_identity_test.go` | изменить | Матрица live/recovery/refusal/early facts, effects и scoped gates; FIX-019: t63R11EOnlyPlacer с явным bound account, сохранить typed placement и весь partial attribution ledger. | CON-SEC-001, CON-DATA-007, CON-TEST-002; FIX 001/002/003/004/006; book/facade/adapters; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
 | `internal/trading_robot/position/book.go` | изменить | Canonical execution results/financial inputs, position-specific completeness gate | CON-ARCH-001, CON-OWN-001, CON-SEC-002, CON-DATA-013, CON-ERR-003; FIX 003/004; facade; account_identity/book tests |
 | `internal/trading_robot/position/book_closing_test.go` | изменить | Canonical close/revert refs и обновлённые interface fixtures | CON-TEST-001, CON-TEST-002; FIX 001/003; book/shared.go |
 | `internal/trading_robot/position/book_reconciled_test.go` | изменить | Ни all-reconciled, ни symbol recovery не открывают refused position | CON-TEST-001, CON-TEST-002; FIX 001/004; book/order/recovery |
 | `internal/trading_robot/position/book_recovery.go` | изменить | Canonical merge и early evidence, error propagation, guarded readiness | CON-DATA-007, CON-DATA-008, CON-ERR-001, CON-SEC-001, CON-DATA-013, CON-ERR-003; FIX 003/004; facade/runner; recovery и account_identity tests |
-| `internal/trading_robot/position/db_integration_test.go` | изменить | Адаптация real store binding к обязательным typed APIs | CON-TEST-001, CON-TEST-002; FIX 001/003; book/shared.go; testdb |
+| `internal/trading_robot/position/db_integration_test.go` | изменить | Адаптация real store binding к обязательным typed APIs; FIX-019: dbPlacer и e2ePlacer callsites задают bound account; сохранить реальные persisted fixtures. | CON-TEST-001, CON-TEST-002; FIX 001/003; book/shared.go; testdb; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
 | `internal/trading_robot/position/facade.go` | изменить | Refusal до close retry/AsyncBus escalation, LoadHeld/Restore classification | CON-ARCH-001, CON-OWN-001, CON-SEC-002; FIX 004; runner/worker; facade/account_identity tests |
-| `internal/trading_robot/position/facade_test.go` | изменить | Refusal не PlaceRetry/fatal; post-RPC critical control | CON-TEST-001, CON-TEST-002; FIX 001/004; реальная worker/facade граница |
+| `internal/trading_robot/position/facade_test.go` | изменить | Refusal не PlaceRetry/fatal; post-RPC critical control; FIX-019: Process-account typed refusal до PlaceRetry/failure transition/fatal; positive control и post-RPC Critical без изменений. | CON-TEST-001, CON-TEST-002; FIX 001/004; реальная worker/facade граница; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
 | `internal/trading_robot/position/helpers_test.go` | изменить | Общие fakes обязательных typed interfaces без silent bypass | CON-TEST-001, CON-TEST-002; FIX 001/003; все position tests |
 | `internal/trading_robot/position/order_apply.go` | изменить | Совместная attribution до segment; canonical refs; per-position reconcile | CON-DATA-007, CON-DATA-008, CON-ERR-001, CON-SEC-001, CON-DATA-013, CON-ERR-003; FIX 002/003/004; live handler и recovery; order_apply tests |
 | `internal/trading_robot/position/order_apply_test.go` | изменить | Comment/local conflict, read errors, order canonical/gate effects | CON-TEST-001, CON-TEST-002; FIX 001/002/003/004; order_apply.go; helpers |
 | `internal/trading_robot/position/shared.go` | изменить | Narrow typed interfaces plus explicitly guarded source-compatible adapters; nullable local read-model | CON-ARCH-001/002, CON-OWN-001, CON-SEC-002; FIX 002/003/004/014; book/order/trade/recovery и ручные fakes |
 | `internal/trading_robot/position/trade_apply.go` | изменить | Attribution/persist до segment, typed refusal/retry, canonical recalc | CON-DATA-007, CON-DATA-008, CON-ERR-001, CON-SEC-001, CON-DATA-013, CON-ERR-003; FIX 002/003/004; trade handler/recovery; trade и identity tests |
 | `internal/trading_robot/position/trade_apply_db_test.go` | изменить | Canonical financial effects и refusal на persisted legacy | CON-TEST-001, CON-TEST-002; FIX 001/003/004; trade_apply/store; testdb |
-| `internal/trading_robot/position/trade_apply_e2e_test.go` | изменить | Live/recovery одна identity и один финансовый эффект | CON-TEST-001, CON-TEST-002; FIX 001/002/003/004; handlers/book/store |
+| `internal/trading_robot/position/trade_apply_e2e_test.go` | изменить | Live/recovery одна identity и один финансовый эффект; FIX-019: e2ePlacer имеет pure guard и явный bound account, прежние financial assertions. | CON-TEST-001, CON-TEST-002; FIX 001/002/003/004; handlers/book/store; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
 | `internal/trading_robot/position/trade_apply_test.go` | изменить | Trade attribution, exact replay, retry/fatal classification | CON-TEST-001, CON-TEST-002; FIX 001/002/003/004; trade_apply.go; ручной store |
 | `internal/trading_robot/position/trade_recovery.go` | изменить | Typed per-position refusal без applied/fatal, продолжение других позиций | CON-DATA-007, CON-DATA-008, CON-ERR-001, CON-SEC-001; FIX 003/004; DI recovery; trade_recovery tests |
 | `internal/trading_robot/position/trade_recovery_db_test.go` | изменить | Recovery guards/refs и сохранённые financial facts | CON-TEST-001, CON-TEST-002; FIX 001/003/004; trade_recovery/store; testdb |
@@ -1427,6 +1453,12 @@
 | `internal/trading_robot/robot_config_set_test.go` | изменить | OS enumeration failure, matching и копии diagnostics | CON-CONF-002, CON-TEST-002; FIX 001/010/011; OS adapter и loader |
 | `migrations/20261001000001_t63_account_identity.sql` | изменить | Проверка same-account существующих order/trade position/run owners | CON-DATA-001, CON-DATA-002, CON-DATA-004, CON-DATA-005; FIX 007; migration tests/runbook; невыпущенная D1 |
 | `migrations/20261001000002_t63_broker_identity.sql` | изменить | Group evidence, source eligibility, нормативный source marker/guards | CON-DATA-006, CON-DATA-007, CON-DATA-008; FIX 008/006; migration tests/store readers; невыпущенная D3 |
+
+| `internal/trading_robot/order_management/order_placer.go` | изменить | Expected account на PlaceOrderWithComment, bound account check; FIX-019: ValidateAccount в public OrderPlacer и concrete orderPlacer; общий pure guard с прямым PlaceOrderWithComment. | CON-SEC-002; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
+| `internal/trading_robot/order_management/order_placer_test.go` | изменить | Bound scope contract без live RPC; FIX-019: Реальный bound guard без transport: own/foreign/empty account, отсутствие I/O и согласованность прямого PlaceOrderWithComment. | CON-SEC-002, CON-TEST-002; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
+| `internal/trading_robot/order_management/mock/order_placer_mock.go` | сгенерировать | Generated expected-account метод; FIX-019: Регенерация MockOrderPlacer из объявленного source interface, новый ValidateAccount и recorder. | CON-SEC-002; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
+| `cmd/strategy_comparison_tests/filtered_trend_v1/main.go` | изменить | RecordingOrderPlacer: сигнатура совместно с интерфейсом; FIX-019: recordingOrderPlacer дополняется pure ValidateAccount для совместимости широкого OrderPlacer; исходный offline PlaceOrder сценарий не меняется. | CON-SEC-002; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
+| `docs/robot/order-management.md` | изменить | Синхронизация identity/scoping/lifecycle без соседнего scope; FIX-019: Pure bound-account contract и повторная проверка прямого PlaceOrderWithComment; independent PlaceOrder прежний. | CON-DOC-001; CON-SEC-002/ERR-002/ERR-003, atomic interface transition |
 
 ### Остальной baseline: regression без изменения
 
@@ -1456,7 +1488,6 @@
 | `internal/trading_robot/supervisor/strategy_factory.go` | проверить без изменения | Supported set совместно с pure validator, без import cycle | CON-CONF-002 |
 | `internal/events/types.go` | проверить без изменения | AccountID и OrderRef в ExecutionResult без E→O fallback | CON-SEC-002, CON-ARCH-002 |
 | `internal/trading_robot/risk_management/risk.go` | проверить без изменения | AccountID в SizeRequest без изменения формулы | CON-SEC-002 |
-| `internal/trading_robot/order_management/order_placer.go` | проверить без изменения | Expected account на PlaceOrderWithComment, bound account check | CON-SEC-002 |
 | `internal/trading_robot/order_stream/real_order_streaming.go` | проверить без изменения | Payload account validation до conversion | CON-SEC-001 |
 | `internal/trading_robot/order_stream/real_trade_streaming.go` | проверить без изменения | Payload account validation до conversion | CON-SEC-001 |
 | `internal/monitoring/metrics.go` | проверить без изменения | Scoped collection и publish успешного результата | CON-OBS-001 |
@@ -1483,9 +1514,6 @@
 | `internal/trading_robot/position/book_recovery_retry_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
 | `internal/trading_robot/position/async_worker_integration_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
 | `internal/trading_robot/position/signal_price_test.go` | проверить без изменения | Scoped fakes/fixtures и segment/recovery/apply/gate regression | CON-TEST-001, CON-TEST-002 |
-| `cmd/strategy_comparison_tests/filtered_trend_v1/main.go` | проверить без изменения | RecordingOrderPlacer: сигнатура совместно с интерфейсом | CON-SEC-002 |
-| `internal/trading_robot/order_management/mock/order_placer_mock.go` | проверить без изменения | Generated expected-account метод | CON-SEC-002 |
-| `internal/trading_robot/order_management/order_placer_test.go` | проверить без изменения | Bound scope contract без live RPC | CON-SEC-002, CON-TEST-002 |
 | `internal/trading_robot/order_stream/real_order_streaming_test.go` | проверить без изменения | Payload/request mismatch, допустимые формы протокола | CON-SEC-001, CON-TEST-002 |
 | `internal/trading_robot/order_stream/real_trade_streaming_test.go` | проверить без изменения | Payload/request mismatch, допустимые формы протокола | CON-SEC-001, CON-TEST-002 |
 | `internal/monitoring/metrics_test.go` | проверить без изменения | A/B counts, successful zero, failure/re-arm | CON-OBS-001, CON-TEST-001 |
@@ -1505,7 +1533,6 @@
 | `docs/robot/run-manager.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
 | `docs/robot/runner.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
 | `docs/robot/lifecycle.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
-| `docs/robot/order-management.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
 | `docs/robot/event-bus.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
 | `docs/robot/risk-management.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
 | `docs/robot/observability.md` | проверить без изменения | Синхронизация identity/scoping/lifecycle без соседнего scope | CON-DOC-001 |
@@ -1532,10 +1559,14 @@
 
 ### Generated/mocks
 
-Correction не меняет ExecutionResult/PlaceOrder signatures и generated client interfaces; generation N/A.
-`internal/trading_robot/order_management/mock/order_placer_mock.go` остаётся regression control.
-Store/book fakes ручные и адаптируются в перечисленных test artifacts атомарно с обязательными interfaces.
-Полный `make generate` запрещён; новая generation task без revision/approval surface недопустима.
+FIX-019 добавляет pure ValidateAccount в OrderPlacer. Generated source:
+`internal/trading_robot/order_management/order_placer.go`; единственный output:
+`internal/trading_robot/order_management/mock/order_placer_mock.go`.
+Разрешённая targeted команда после approval execution:
+`mockgen -destination=internal/trading_robot/order_management/mock/order_placer_mock.go -package=mock -source=internal/trading_robot/order_management/order_placer.go`.
+Использовать совместимый установленный mockgen из прежнего workflow; dependency/tool installation не включена.
+Generated broker clients и ExecutionResult/PlaceOrder signatures не меняются. Manual fakes/narrow interfaces
+адаптируются атомарно по inventory. Полный `make generate` и незаявленные generated outputs запрещены.
 
 ### Миграции и порядок выкладки
 
@@ -1788,3 +1819,19 @@
 ref-only unknown; recalc refusal до UPDATE/quality/health/fatal; следующий успешный reconcile после reset.
 Channel barriers доказывают interleaving, -race дополняет их. Исходные AC и mandatory regression
 suite сохраняются. Новые schema/config/public interfaces, transport epochs и DB/live полномочия не добавлены.
+
+
+## 20. FIX-019 — обязательная validation границы process account
+
+- Реальный pure bound placer: valid/foreign/empty expected account; guard не обращается к client.
+- BUY/open и SELL/close × process/request/robot/position mismatch × Place/PlaceRetry: typed refusal,
+  RPC/persistence/side-effect calls = 0; исправленный допустимый запрос того же RequestID проходит.
+- Повтор уже успешного RequestID с неверным process account получает refusal до dedup no-op;
+  валидный повтор и конкурентные валидные Place по одному ID по-прежнему дают один RPC.
+- Facade: process mismatch не вызывает PlaceRetry/failure transition/fatal; независимый valid control проходит.
+- Infrastructure/broker failure и post-RPC persist failure/cancellation: прежний dedup, Critical и
+  отсутствие нового автоматического Place сохраняются. Ошибка после RPC не объявляется pre-RPC отказом.
+- Compile/test inventory охватывает все implementers, DI, position, bench и offline strategy consumers.
+  Реальный broker/robot не запускается; Store integration только через testdb.URL(t), disposable *_test.
+- Partial tests task-9.4 и completed 9.1–9.3/10.1, canonical FIX-018 и checkpoint-10 сохраняются.
+  Новая независимая D обязательна для изменённого interface/change surface; прежняя VER r8 не reused.
```

STATIC PASS: source paths существуют; все 15 write paths включены в прежний inventory;
после promotion 143 unique paths, 54 modify/1 generate/88 readonly, дублей нет.
Рабочие REQ/AC/CON/VER/plan/status/checkpoints и code неизменны в analysis; записан только журнал.
Тесты и generation в этом correction analysis не запускались; прежний FAIL не объявлен новым запуском.

D: NEW_REVISION REQUIRED по 07 §5.1, потому что меняется обязательный interface/change surface и C.
После единого approval записать REQ/AC NO_CHANGE, CON r10; VER r8 и plan r13 пометить stale в журнале,
сохранив их историю. Затем новая независимая reviewer-сессия 03 на входах 3/3/10.
Reuse VER r8 для этой correction недопустим. После READY D — отдельный E с конкретным follow-up plan.
Будущий routing: новая correction phase после phase-10, затем возврат к blocked 9.4; никаких фиктивных
COMPLETE для незавершённой phase-9. Номера tasks/validation и точный YAML определяются на E.

Approval запрашивается один раз для всего T63-PROCESS-SCOPE-R34: FIX-019 outcome, A/B NO_CHANGE,
точная C r10 delta, 15 paths и routing в новую независимую D. Это не approval ещё не показанного плана.
Ожидаемое решение: `ОДОБРЯЮ T63-PROCESS-SCOPE-R34` или `ДОРАБОТКА: ...`.

Основание остановки: `.claude/promts/07-fixes-and-updates.md` §1.4 — «После показа полного пакета
запроси одно approval. Оно покрывает только перечисленные FIX и exact deltas».
После future full-plan approval tasks/phases/checkpoints исполняются автоматически по task_flow §§4.4/4.7;
независимые D и final 06 не подменяются self-review.


## 43. Approval T63-PROCESS-SCOPE-R34 и handoff независимой D

Дата: 2026-10-04. Пользователь «одобряю» после полного proposed пакета §42 и вопроса
`ОДОБРЯЮ T63-PROCESS-SCOPE-R34`. Одобрены FIX-019 outcome, A/B NO_CHANGE, точная C r10 delta,
15 write paths и routing в новую независимую specification verification. Это одно approval A/B/C.

| Этап / item | Решение | Фактическая запись |
|---|---|---|
| FIX-019 | PROPOSED → APPROVED | Ранний process account guard до dedup/RPC, полный пакет §42 |
| A | APPROVED / NO_CHANGE | requirements r3 побайтно прежняя |
| B | APPROVED / NO_CHANGE | acceptance criteria r3 побайтно прежняя, based_on REQ3 |
| C | APPROVED / REVISE | constraints r10 на 3/3; точный candidate §42, только approval metadata обновлена |
| D | NEW_REVISION REQUIRED | Нужна новая независимая reviewer-сессия; VER r8 больше не READY для текущего CON10 |
| E / F | NOT_STARTED для FIX-019 | plan r13 и status history сохраняются как входы прежней lineage; runtime blocker не снят |

Candidate SHA-256 до записи: `471b9ade0b030862d3b799f58727d7f974a2cc0b2afbcfd6abc10e9ff5dce432`.
Фактическая CON r10 SHA-256 после изменения только approval metadata: `4f249ffd9d5db6342902d364c703a9e4d20db41f74a7fd7cdcd1979ea3553f80`.
Точный pre-approval candidate/diff и baseline находятся в `/tmp/t63-process-scope-r34/`;
полный предложенный diff сохранён в §42. Нормативные body/inventory не изменены при применении.

### 43.1. Проверки применения (STATIC, не verdict D)

- CON r10 ГОТОВО К ВЕРИФИКАЦИИ, based_on requirements/AC 3/3; REQ/AC hashes совпадают с baseline.
- §17: 143 уникальных path, 54 modify / 1 generate / 88 read-only; все 15 write artifacts FIX-019 существуют.
- CON-SEC-002 и §20 задают pure обязательный ValidateAccount до parent/legacy/dedup, atomic implementer
  transition и closure matrix; mock generation source/command/output указаны.
- Никаких code/test/mock/generated edits или запусков runtime tests в этом approval turn.
- VER r8, plan r13, status.md, FVER r4 и checkpoint-10 не изменены; lineage намеренно stale и отражена здесь,
  не «подогнана» под новую C. Completed task evidence не объявляется evidence новой correction.

### 43.2. Передача в новую reviewer-сессию

Инструкция следующей сессии:

> Выполни независимый этап D / `.claude/promts/03-verification.md` для
> `spec/t-63. account-identity-scoping/`. Входы REQ r3 / AC r3 / CON r10;
> approved correction T63-PROCESS-SCOPE-R34, fixes-and-updates.md r35 §§42–43.
> Проверяй полный active scope и интерфейсную дельту FIX-019; сохраняй историю VER.
> Рабочий plan r13 основан на CON r9 и требует нового E после READY D. Код не исправляй.

Особое внимание reviewer:

1. Единый владелец process account — bound placer; обязательный pure ValidateAccount в обоих interfaces,
   отсутствие optional/no-op bypass и второго независимого account в Executor.
2. Порядок Place/PlaceRetry: process guard → parent scope → legacy guard → Place dedup → RPC;
   typed refusal сохраняется до facade, нет false broker rejection/retry/failure-transition/fatal.
3. Scoped parent/legacy behavior сохраняется; corrected same RequestID допускается после отказа,
   но successful/concurrent/uncertain RPC duplicate не вызывает второе размещение.
4. Полнота всех implementers/narrow interfaces/callers/generated mock и их compile closure (§42.4);
   standalone offline recordingOrderPlacer сохраняет прежний PlaceOrder, unbound validator fail-closed.
5. Реализуемость deterministic tests без live и новых production test seams; broker/post-RPC/cancel
   controls отделены от pure scope отказа. Исходный FAIL — status §AC-SEC-005 и final log, не фиктивный PASS.
6. REQ/AC traceability, 143-path inventory и точный generation workflow; safety testdb *_test,
   запреты shares_analyzer/live/make generate; ни новые metrics labels, ни DB schema/locks/retry redesign.
7. Сохранность completed 9.1–9.3/10.1 и approved checkpoint-10, partial task-9.4 tests; будущий follow-up
   должен выполняться до resume 9.4, не зависеть от COMPLETE blocked phase-9 и не создавать cycle.

После READY D — отдельный этап E с конкретным follow-up plan и единым full-plan approval;
он покрывает execution/tasks/checkpoints по task_flow §§4.4/4.7. FVER-003/004 и остальные findings
остаётся закрывать только независимому 06. FIX-019 сейчас APPROVED, не IMPLEMENTED/VERIFIED.

Остановка обязательна по `.claude/promts/03-verification.md` §0: «Если текущая сессия участвовала
в создании или нормативной правке проверяемых ревизий requirements/AC/constraints … Нужна новая сессия»;
и 07 §5.2: «подготовь handoff с revisions и closure checks, затем остановись для новой сессии».
Текущий автор C не выполняет её приёмку и не переписывает verification.md.


## 44. Независимый D по handoff §43

2026-10-04: [verification.md, SPEC-001 / revision 9](verification.md) — **ГОТОВО К ПЛАНИРОВАНИЮ**, открытых findings спецификации нет. Входной журнал r35 и approval §43 сохранены в истории; normative REQ/AC/CON не изменялись. Baseline и статические проверки — в status, раздел «Независимый этап D — SPEC-001».

FIX-019 остаётся APPROVED, не IMPLEMENTED/VERIFIED. Plan r13 stale; следующий E определяет follow-up до resume 9.4 без цикла через blocked phase-9. Source FAIL, partial tests, CP10, completed tasks и FVER не изменены. Новых runtime PASS нет.

Текущие task_flow §§3–4 и 07 заменяют старые указания §43 о повторном approval E и независимом 06. В этом запросе выполнен только порученный пользователем этап D; нового approval не запрашивается.


## 45. Продолжение после D: FIX-019

```yaml
cycle_id: COR-FIX-019
state: ACTIVE
fixes: [FIX-019, FIX-020]
scope: "T63-PROCESS-SCOPE-R34; ранний process account guard, consumers и проверки, затем исходный resume 9.4"
approval: "2026-10-04: §43 «одобряю»; после SPEC-001 пользователь «продолжай»"
```

План r14 ссылается на SPEC-001. FIX-019 PLANNED; execution progress/evidence — status.md. Отдельный approval E по актуальному 07 не требуется.


Результат execution FIX-019: scoped/persisted/race проверки PASS, но обязательная standalone strategy regression FAIL также на pre-r14 baseline. Task-11.1 не COMPLETE, FIX-019 не VERIFIED; cycle ACTIVE. Новый scope стратегии не добавлен. Evidence и blocker — status.md, «БЛОКЕР: task-11.1 / VAL-11.1-004».


## 46. FIX-020 — baseline standalone MA и fixtures

APPROVED: пользователь «исключи последний бар», 2026-10-04, после конкретных вариантов отдельного пакета. MA использует N предыдущих баров; N+1 свечей достаточно, последний бар исключён. Недостаточная история/неположительный период даёт 0, panic исключён. Исправить тестовые даты/фиксированное время и момент входа предыдущей свечи в окно.

Artifacts: `internal/trading_system/strategies/filtered_trend_v1/helper.go`, `strategy_test.go` в том же каталоге. Это дополнительный разрешённый scope COR-FIX-019; изменения product REQ/AC account identity и CON r10 отсутствуют. Нормативная формула на допустимом окне сохранена; D не повторяется. Closure — VAL-11.1-004 и 06; текущий статус IN_PROGRESS, не VERIFIED.


Phase-11 завершена: checkpoint_phase-11.md, EVD-R14-001…006 в status. FIX-019/FIX-020 IMPLEMENTED, не VERIFIED; cycle ACTIVE. Прежний strategy blocker RESOLVED; продолжение 9.4 по плану.


## 47. Phase-9 checkpoint и состояние COR-FIX-019

Checkpoint phase-9 создан и одобрен по полному execution approval после сверки EVD-R14-007…012. Tasks 9.1…9.7 COMPLETE; phase ledger покрывает 97 active AC, 76 supplementary validations, 21 regression control и 45/45 artifacts. Общий статус implementation теперь `IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION`.

На момент записи COR-FIX-019 остаётся ACTIVE. FIX-019/020 — IMPLEMENTED, не VERIFIED до этапа 06; checkpoint phase-9 не закрывает FVER. Историческое состояние сохранено.


## 48. Результат 06 и закрытие COR-FIX-019

2026-10-05: этап 06 завершён, [final-verification.md](final-verification.md) revision 5 имеет статус `ГОТОВО К ПРИЁМКЕ`. По EVD-R14-007…013 findings FVER-003/004/005/006/008/014/015 закрыты; FVER-001 сохранён как принятый исторический риск, ранее RESOLVED findings не переоткрыты.

`COR-FIX-019` переведён в `CLOSED`; FIX-019 и FIX-020 — `VERIFIED`. Основание: полное phase-9 evidence/checkpoint, phase-10/11 checkpoints и повторная сверка закрывающих кодовых сценариев. Новые runtime tests не запускались: связанные production inputs остались без локальной дельты после recorded PASS. Общий статус t-63 — `COMPLETE`. Рабочая БД и deployment не затрагивались.
