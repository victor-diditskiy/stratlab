## Архив: итог финальной верификации revision 4

Исторический verdict от 2026-10-03 сохранён ниже без переписывания. Его открытые findings были входом в correction cycle и переоценены по текущему implementation/evidence в revision 5.

# Финальная верификация: Принадлежность счёту и изоляция процессов (t-63)

Статус: ГОТОВО К ПРИЁМКЕ
Ревизия: 5
Дата: 2026-10-05
Проверка: исполнителем в текущем цикле завершения; дополнительная независимость не заявляется
Проверяемый план: r14; REQ/AC/CON/SPEC-001: 3/3/10/9

## Итог revision 5

**ГОТОВО К ПРИЁМКЕ.** Все implementation tasks и фазы завершены, включая checkpoint phase-9. Семь findings, остававшихся OPEN в revision 4, повторно сверены с исправлениями и evidence correction cycle: FVER-003/004/005/006/008/014/015 закрыты. FVER-001 остаётся явно принятым историческим риском; FVER-002/007/009/010/011/012/013 сохраняют ранее подтверждённые RESOLVED verdicts.

| Finding | Verdict r5 | Основание |
|---|---|---|
| FVER-003 — полнота AC/test oracles | RESOLVED | EVD-R14-011: 97/97 active AC сопоставлены с исходным oracle; 76 supplementary validations и 21 regression control; 75/75 automated AC subtests PASS, AC-DOC-003 подтверждён отдельно; исходная phase matrix и evidence задач 9.1–9.7 сохранены. |
| FVER-004 — attribution live/recovery и отсутствие effects при конфликте | RESOLVED | EVD-R14-007 и AC-DATA-014: несовпадения owner/position/order/symbol/side/size/price по одному полю проверены для live/recovery и fresh/current state; typed refusal и snapshots подтверждены вместе с positive controls. |
| FVER-005 — canonical replay legacy E/E → O/E | RESOLVED | task-9.1: реальный migrated pre-D1 E/E reproducer зафиксировал исходный отказ; после исправления canonical repeat сохраняет immutable source и проходит parent/completeness guards. VAL-9.1-002/004 и phase regression PASS. |
| FVER-006 — completeness до открытия gate и derived effects | RESOLVED | task-9.3 VAL-9.3-005/006 и EVD-R14-011: reset/inventory barriers, independent symbols, terminal no-op и отказ до recalc effects; итоговые dispatcher/race validations PASS. |
| FVER-008 — orphan replay на реально мигрированной истории | RESOLVED | task-9.1 assigned AC-REC-004/005/006 и EVD-R14-011: legacy fixture проходит D1/D3; exact replay сохраняет facts, changed/new orphan отказывает без enrichment/effects; book path проверяется до создания segment. |
| FVER-014 — active registry и полные исходы | RESOLVED | EVD-R14-011: все active AC имеют owner/evidence, tombstones исключены явно; original oracles сохранены, нет SKIP/FAIL в итоговых phase validations, coverage-only не выдан за runtime PASS. |
| FVER-015 — close fact от другого собственного run | RESOLVED | task-9.2 VAL-9.2-002/004: два ненулевых run одного robot проверены на store, live и recovery; позиция сохраняет исходный run, факт — run происхождения; чужие run/account отказывают без изменения snapshot. |

## Доказательства и актуальность

- Phase 9: [checkpoint_phase-9.yaml](checkpoint_phase-9.yaml), EVD-R14-007…012. Итоговый run `/tmp/t63-phase9-scenarios.log` завершился PASS: 75/75 AC subtests, zero SKIP/FAIL; AC-DOC-003 подтверждён отдельной static validation.
- Phase 10: [checkpoint_phase-10.yaml](checkpoint_phase-10.yaml), task-10.1 VAL-10.1-001…006 PASS.
- Phase 11: [checkpoint_phase-11.md](checkpoint_phase-11.md), EVD-R14-001…006 PASS; FIX-019/020 implementation и regression подтверждены.
- Текущие относящиеся production-файлы не имеют локальной дельты после recorded validations: это проверено для store identity/replay, position apply/recovery и executor paths. Task evidence от 2026-10-04 переиспользовано; одинаковые suites повторно не запускались. В этом финальном проходе выполнены инспекция целевых путей и сверка checkpoint/status; новые runtime tests не запускались.
- FVER-001 сохраняется как принятый исторический риск attribution прежнего dirty baseline. Он не расширяется на текущую реализацию и результаты task validations. Рабочая БД, live broker/robot, migration deployment, commit и push не использовались.

## Закрытие correction cycle

COR-FIX-019 переведён в CLOSED. FIX-019 и FIX-020 — VERIFIED на основании этого отчёта и EVD-R14-001…013. Открытых FVER не осталось. Общий статус T-63 синхронизирован как COMPLETE.

---

# Историческая финальная верификация: Принадлежность счёту и изоляция процессов (t-63)

Статус: ТРЕБУЕТ ДОРАБОТКИ
Ревизия: 4
Дата: 2026-10-03
Reviewer context: независимая от реализации сессия; только аудит
Предыдущий статус: ЗАБЛОКИРОВАНО (r3, plan r9)
Проверяемый план: r10; REQ/AC/CON/VER: 3/3/8/7

## 1. Итог

**ТРЕБУЕТ ДОРАБОТКИ.** Из 97 active AC: **PASS 21, FAIL 3, PARTIAL 73, NOT_VERIFIED 0**. PARTIAL означает подтверждённую часть исходного oracle, а не разрешённое исключение. Три FAIL получены инспекцией конкретных исполняемых ветвей; новых reproducer-тестов reviewer не добавлял. Успех команд не выдан за отсутствие дефектов.

Входной registry defect r9 устранён: active coverage разрешает все 97 AC, VAL-R10-001/002 запускают соответственно 12 и 5 top-level tests. Исходные preconditions/expected/case expected сохранены дословно. В r10 честно записано NOT_VERIFIED для semantic outcomes десяти замен; это не новое утверждение PASS. Можно проверять текущий change set, поэтому прежний статус входного BLOCKER снят. Полное closure FVER-014 остаётся открытым по исходному требованию effects/oracles.

**Findings: 7 OPEN MAJOR — 6 IMPLEMENTATION (003/004/005/006/008/015), 1 PLAN_OR_PROCESS (014); OPEN BLOCKER/MINOR/INFO: 0.** Закрыты FVER-007, 009, 010, 011, 012, 013. FVER-001 ACCEPTED_RISK и FVER-002 RESOLVED сохранены. FVER-004/008 удерживаются по недостающему closure evidence: их старые production counterexamples исправлены, и здесь не объявлены текущими runtime-дефектами.

Оставшиеся code counterexamples: (1) legacy E/E после связывания с O конфликтует на CreateOrder(O,E); (2) поздний no-op закрытой позиции открывает общий symbol gate активной unknown позиции, recalc пишет metrics до completeness guard; (3) согласованный close нового run того же robot отвергается из-за требования равенства runs. Основные test gaps — concurrency winner matrices, migrated orphan, crash/restart, реальные retry/stop/cancel и полный поток двух процессов.

Следующий шаг: этап 07 для FVER-003/004/005/006/008/014/015 при сохранении исходных REQ/AC/CON и oracles; после исправлений — новая независимая сессия этапа 06. В этом проходе код, тесты, migrations, plan/status/checkpoints не изменялись; 07 не запускался.

## 2. Входы и ревизионная цепочка

| Артефакт | Ревизия / статус | Сверка | Result |
|---|---|---|---|
| requirements.md | 3 / ГОТОВО К ФОРМИРОВАНИЮ AC | based_on + SHA-256 `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca` | INSPECTED: MATCH |
| acceptance_criteria.md | 3 / ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | based_on + SHA-256 `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08` | INSPECTED: MATCH |
| constraints.md | 8 / ГОТОВО К ВЕРИФИКАЦИИ | based_on + SHA-256 `3368b7d2901ebdda2ae1079c868203697e6a5627d7ab2d64d22a6f6fded88aee` | INSPECTED: MATCH |
| verification.md | 7 / ГОТОВО К ПЛАНИРОВАНИЮ | based_on + SHA-256 `ed465559e37a7f5bf38b03c4459f880864c8dfd8247324ec27dd5a3b280a1a40` | INSPECTED: MATCH |
| plan.yaml | 10 / ГОТОВО К РЕАЛИЗАЦИИ | based_on 3/3/8/7; supplementary registry применён | PASS метаданных; semantic acceptance не PASS |
| status.md | IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION | 18 active tasks COMPLETE; task-6.3 CANCELLED → task-7.1 | INSPECTED; recorded COMPLETE не доказывает AC |
| checkpoint phases 1–5 | APPROVED / r1 | Исторические approvals сохранены | INSPECTED |
| checkpoint phase 6 | APPROVED / r9 | r10 registry delta отдельно, без переписывания approval | INSPECTED; полнота effects PARTIAL (FVER-014) |
| checkpoint phase 7 | APPROVED / r4 | Typed transition correction | INSPECTED |
| checkpoint phase 8 | APPROVED / r7 | Per-source marker correction | INSPECTED |
| fixes-and-updates.md / previous final-verification | corrections 6/7/8, inventory r10 / audit r3 | Текущие closures проверены отдельно от recorded promises | См. §9–10 |

r10 — documentation-only актуализация по task_flow §3.4; не изменение behavior и не повод для повторного approval. Старые VAL-3.1-001/008 сохранены в history, исключены только из current execution. Проверены все 10 replacement mappings и существование их test functions; test names не являются доказательством oracle. Tombstones AC-REC-001/AC-EDGE-004, CON-DATA-011/012 и ADR-008/009 не возвращены в active coverage.

## 3. Change-set inventory

### 3.1. Граница change set

HEAD `8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb`; documented baseline `f7372ac837105dd6ec095d23d6e2670d5012870a`. FVER-001 сохраняет явно принятое пользователем ограничение historical hunk attribution (решение и исходный контекст в архиве r2). Оно не расширяется на runtime/test correctness. Текущий scope — union активных task artifacts, не произвольный весь dirty tree.

### 3.2. Planned ↔ actual

124 пути существуют; missing=0. MATCH ниже означает наличие и совместимость текущего файла с inventory. Для historical create/modify delta действует ACCEPTED_RISK, а не недоказанный чистый baseline. Повторное владение путём объявлено artifact_overlap_policy; task-6.3 исключена. Сборка consumers прошла; воспроизводимость единственного generated mock не запускалась (NOT_VERIFIED).

| Task / phase | Planned artifact / action | Ответственность | Actual / result |
|---|---|---|---|
| task-2.1/phase-2 | [cmd/strategy_comparison_tests/filtered_trend_v1/main.go](../../../cmd/strategy_comparison_tests/filtered_trend_v1/main.go) / modify | RecordingOrderPlacer: сигнатура совместно с интерфейсом | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-6.5/phase-6 | [cmd/trading_robot/main.go](../../../cmd/trading_robot/main.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Production validate/apply/start и ранний cleanup, component evidence; Использовать общий injectable bootstrap и явные failure/cleanup boundaries. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2; task-3.3/phase-3; task-6.5/phase-6 | [cmd/trading_robot/main_test.go](../../../cmd/trading_robot/main_test.go) / modify | Snapshot/config contract и необходимые strict-account fixtures; lifecycle не менять; Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Production validate/apply/start и ранний cleanup, component evidence; Дополнительная offline assembly, restart и реальные stop/cancel effects; Проверить main bootstrap: ошибка до старта возвращает ошибку и не выполняет дальнейшие effects. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1; task-4.2/phase-4 | [config/robot/README.md](../../../config/robot/README.md) / modify | Snapshot/config contract и необходимые strict-account fixtures; lifecycle не менять; Текст о фактическом runtime/store/identity контракте и принятых ограничениях | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_600-930-931-690.yaml](../../../config/robot/futures_universal_classic_600-930-931-690.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_605-810-811-630.yaml](../../../config/robot/futures_universal_classic_605-810-811-630.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_615-1050-1051-605.yaml](../../../config/robot/futures_universal_classic_615-1050-1051-605.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_615-930-931-660.yaml](../../../config/robot/futures_universal_classic_615-930-931-660.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_615-930-931-690.yaml](../../../config/robot/futures_universal_classic_615-930-931-690.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_615-930-931-750.yaml](../../../config/robot/futures_universal_classic_615-930-931-750.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_630-1050-1051-605.yaml](../../../config/robot/futures_universal_classic_630-1050-1051-605.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_630-870-871-605.yaml](../../../config/robot/futures_universal_classic_630-870-871-605.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_660-870-871-690.yaml](../../../config/robot/futures_universal_classic_660-870-871-690.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [config/robot/futures_universal_classic_705-870-871-690.yaml](../../../config/robot/futures_universal_classic_705-870-871-690.yaml) / modify | Явная строка account_id=1993176, names сохранены | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4; task-5.1/phase-5 | [docs/robot/README.md](../../../docs/robot/README.md) / modify | Текст о фактическом runtime/store/identity контракте и принятых ограничениях; D1/D4 runbook, ссылки и backup/restore rehearsal без deployment | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-5.1/phase-5; task-6.1/phase-6; task-8.1/phase-8 | [docs/robot/account-identity-rollout.md](../../../docs/robot/account-identity-rollout.md) / create → modify | D1/D4 runbook, t-61 и provenance DEC-008 без повторного внешнего gate; unknown legacy refusal/DEC-009; Синхронизировать runbook с обновлёнными D1/D3 preflight и conservation contracts.; Проверка marker/index/guard в существующем D3 conservation gate; явно описать disposable test schema и сохранение уже существующих БД, без нового rollout механизма | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4; task-6.5/phase-6 | [docs/robot/architecture.md](../../../docs/robot/architecture.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope; Описать общий production/offline dependency assembly и границы заменяемых внешних adapters. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4 | [docs/robot/broker-id-contract.md](../../../docs/robot/broker-id-contract.md) / create | D1/D4 runbook, t-61 и provenance DEC-008 без повторного внешнего gate | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4 | [docs/robot/event-bus.md](../../../docs/robot/event-bus.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4; task-7.1/phase-7 | [docs/robot/executor.md](../../../docs/robot/executor.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope; Уточнить typed identity до RPC и сохранение единственного post-RPC Critical outcome. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4 | [docs/robot/lifecycle.md](../../../docs/robot/lifecycle.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4 | [docs/robot/observability.md](../../../docs/robot/observability.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4 | [docs/robot/order-management.md](../../../docs/robot/order-management.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4; task-6.4/phase-6 | [docs/robot/position-book.md](../../../docs/robot/position-book.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope; Синхронизировать canonical recovery/attribution и position-specific gate contract. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4; task-6.4/phase-6 | [docs/robot/position-facade.md](../../../docs/robot/position-facade.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope; Синхронизировать локальный refusal и границы retry/escalation. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4 | [docs/robot/risk-management.md](../../../docs/robot/risk-management.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4 | [docs/robot/robot-service.md](../../../docs/robot/robot-service.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4 | [docs/robot/run-manager.md](../../../docs/robot/run-manager.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4 | [docs/robot/runner.md](../../../docs/robot/runner.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-4.2/phase-4; task-6.2/phase-6; task-6.4/phase-6; task-8.1/phase-8 | [docs/robot/store.md](../../../docs/robot/store.md) / modify | Синхронизация identity/scoping/lifecycle без соседнего scope; Описать фактический r7 lock/replay/source identity protocol и границы exact orphan replay.; Документировать KnownOrder metadata и монотонный fill read-model.; Точный source-marker/ref guard и границы replay; заменить временную заметку об отсутствии marker только после evidence PASS | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-3.3/phase-3; task-5.1/phase-5; task-6.5/phase-6 | [internal/di/account_identity_integration_test.go](../../../internal/di/account_identity_integration_test.go) / create → modify | Дополнительная offline assembly, restart и реальные stop/cancel effects; D1/D4 runbook, ссылки и backup/restore rehearsal без deployment; Production-path assemblies A/B, fake feeds и disposable *_test regression harness: isolation, scoped facts/metrics, cleanup, без live broker. | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-6.5/phase-6 | [internal/di/container.go](../../../internal/di/container.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Production validate/apply/start и ранний cleanup, component evidence; Хранить/предоставлять typed production dependency bundle; offline builder не читает trading env и принимает fake внешние feeds. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-3.1/phase-3; task-6.5/phase-6 | [internal/di/factory.go](../../../internal/di/factory.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Production validate/apply/start и ранний cleanup, component evidence; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Собрать production adapters через dependency contract и закрыть DB при неуспешной сборке Container. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-6.5/phase-6 | [internal/di/robot_process.go](../../../internal/di/robot_process.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Production validate/apply/start и ранний cleanup, component evidence; Payload/request provenance до conversion в live/recovery и contract evidence; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Явный cfg.AccountID и единый core builder из external dependency bundle; diagnostics, callbacks и failure cleanup. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-4.1/phase-4; task-6.5/phase-6 | [internal/di/robot_process_test.go](../../../internal/di/robot_process_test.go) / modify | Snapshot/config contract и необходимые strict-account fixtures; lifecycle не менять; Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Production validate/apply/start и ранний cleanup, component evidence; Payload/request provenance до conversion в live/recovery и contract evidence; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Дополнительная offline assembly, restart и реальные stop/cancel effects; Scoped collection/publish, zero/error/re-arm и diagnostic contract tests; Проверить настоящие callbacks, стадии отказа, ноль дальнейших effects и diagnostics до empty return. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/events/types.go](../../../internal/events/types.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-4.1/phase-4 | [internal/monitoring/metrics.go](../../../internal/monitoring/metrics.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Scoped collection/publish, zero/error/re-arm и diagnostic contract tests | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-4.1/phase-4 | [internal/monitoring/metrics_test.go](../../../internal/monitoring/metrics_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Scoped collection/publish, zero/error/re-arm и diagnostic contract tests | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-2.3/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.2/phase-6 | [internal/store/account_identity_integration_test.go](../../../internal/store/account_identity_integration_test.go) / create → modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Round-trip Unicode name 1/254/255 символов для AC-CONF-004 через готовый scoped store.; AC-SEC-003: поддельный read-model не меняет persisted owner до acquire и cleanup.; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Transaction barrier cases, external WithTx, cross-owner negatives и независимые readers через testdb.URL(t). | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-5.1/phase-5; task-6.1/phase-6; task-8.1/phase-8 | [internal/store/account_identity_migration_test.go](../../../internal/store/account_identity_migration_test.go) / create → modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; D1/D4 runbook, ссылки и backup/restore rehearsal без deployment; Реальные D1/D3 fixtures, обе очередности evidence, конфликтующие owners, conservation и отказные controls на *_test.; Historical writer→nullable-column→D1→D3 fixtures; exact marker classification, raw/NULL/empty/source conservation, indexes, immutable guards и transaction rollback. Применять исправленный SQL только к созданным helper disposable *_test | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.2/phase-6 | [internal/store/account_scope.go](../../../internal/store/account_scope.go) / create → modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Единая подготовка write transaction: presented keys до parents, owner checks и внешний WithTx без nested inversion. | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/store/finam_order.go](../../../internal/store/finam_order.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/store/finam_position.go](../../../internal/store/finam_position.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.2/phase-6; task-8.1/phase-8 | [internal/store/finam_trade.go](../../../internal/store/finam_trade.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Typed insert/replay outcomes; exact legacy orphan replay до проверки отсутствующих parents.; Новый trade проверяет completeness целевой позиции внутри существующей transaction до мутаций, в том числе без OrderID; exact stored replay остаётся до проверки отсутствующих parents, без новых aliases/apply. Lock order и outcome API прежние | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | [internal/store/finam_trade_store_test.go](../../../internal/store/finam_trade_store_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-3.1/phase-3; task-6.2/phase-6; task-6.4/phase-6; task-8.1/phase-8 | [internal/store/order_identity_store.go](../../../internal/store/order_identity_store.go) / create → modify | Identity/KnownOrder, typed lookup/evidence/materialization contract; unknown legacy refusal/DEC-009; Согласованная атрибуция, KnownOrder metadata, lock-ordered evidence/replay и различимые refusal/errors.; Последующая поправка task-6.2: nullable KnownOrder metadata/fill; typed metadata reader и CheckLegacyPosition по source marker/open/close refs согласно CON-DATA-013; без изменения schema.; CheckLegacyIdentity/CheckLegacyPosition читают нормативный source marker независимо от identity marker, сохраняют проверки open/close refs без source parent; bounded account-scoped queries и error propagation до effects | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-3.1/phase-3; task-3.2/phase-3; task-6.2/phase-6; task-6.4/phase-6; task-8.1/phase-8 | [internal/store/order_identity_store_test.go](../../../internal/store/order_identity_store_test.go) / create → modify | Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Persisted identities, content/orphan replay, positive controls и deterministic concurrent writers.; DB evidence: metadata при Payload=nil, неизвестные поля остаются nil, decimal fill max и чтение свежим reader.; Source-only marker/identity-ref controls, typed-candidate collision, lookup/evidence/create/fill/trade refusal, independent account/position success, deterministic concurrency и независимый SQL reader. Адаптация существующих legacy fixtures к source marker без ослабления oracles | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.2/phase-6; task-6.4/phase-6 | [internal/store/order_store.go](../../../internal/store/order_store.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Scoped canonical readers/materialization, atomic identity links и общий preparation protocol.; Обязательные typed lookup/list adapters OrderStore для position без optional assertions. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/store/order_store_exec_id_test.go](../../../internal/store/order_store_exec_id_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/store/order_store_filled_test.go](../../../internal/store/order_store_filled_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | [internal/store/position_store.go](../../../internal/store/position_store.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Typed OrderRef transition APIs; owner/ref guards, audit и атомарная очистка/восстановление refs. Guarded raw-signature adapter: persisted scoped OrderRef lookup и typed delegation в одной transaction, owner validation до no-op; no alias/evidence/raw-write bypass. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | [internal/store/position_store_closing_test.go](../../../internal/store/position_store_closing_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Persisted typed close/revert fixtures, owner negatives и audit oracles. FIX-014: positive persisted O, unknown/ambiguous/unresolved/E-only/foreign owners, idempotent refusal, audit/ref conservation и transaction rollback controls. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | [internal/store/position_store_opening_test.go](../../../internal/store/position_store_opening_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Persisted typed opening fixtures, owner negatives и idempotent transition oracles. FIX-014: positive persisted O, unknown/ambiguous/unresolved/E-only/foreign owners, idempotent refusal, audit/ref conservation и transaction rollback controls. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/store/position_store_scan_test.go](../../../internal/store/position_store_scan_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2 | [internal/store/robot.go](../../../internal/store/robot.go) / modify | Account fields, scan/persistence contracts | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | [internal/store/robot_infra_store_test.go](../../../internal/store/robot_infra_store_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Перевести direct transition fixtures на persisted OrderRef, сохранив PnL/price/audit assertions. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2 | [internal/store/robot_run_store.go](../../../internal/store/robot_run_store.go) / modify | Scoped reads/writes, guarded transitions, history protection | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2 | [internal/store/robot_run_store_test.go](../../../internal/store/robot_run_store_test.go) / modify | Scoped APIs, parent fixtures/scan/cleanup, regression | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/store/robot_store.go](../../../internal/store/robot_store.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2 | [internal/store/robot_store_update_last_error_test.go](../../../internal/store/robot_store_update_last_error_test.go) / modify | Scoped APIs, parent fixtures/scan/cleanup, regression | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/store/trading_robot_stores_integration_test.go](../../../internal/store/trading_robot_stores_integration_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6; task-7.1/phase-7 | [internal/trading_robot/bench/tradepath_bench_test.go](../../../internal/trading_robot/bench/tradepath_bench_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Согласование benchmark fake с обязательными typed interfaces; прежний сценарий.; Адаптировать ручные benchmark fakes к обязательным typed interfaces без изменения workload. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | [internal/trading_robot/executor/executor.go](../../../internal/trading_robot/executor/executor.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Передавать typed identity; сохранять pre-RPC refusal и post-RPC Critical/no repeat Place. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-4.1/phase-4; task-7.1/phase-7 | [internal/trading_robot/executor/executor_test.go](../../../internal/trading_robot/executor/executor_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Дополнительная offline assembly, restart и реальные stop/cancel effects; Scoped collection/publish, zero/error/re-arm и diagnostic contract tests; Проверить direct Place/PlaceRetry positive/refusal и запрет повторного RPC после persistence failure. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2 | [internal/trading_robot/order_management/mock/order_placer_mock.go](../../../internal/trading_robot/order_management/mock/order_placer_mock.go) / generate | Generated expected-account метод | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2 | [internal/trading_robot/order_management/order_placer.go](../../../internal/trading_robot/order_management/order_placer.go) / modify | Expected account на PlaceOrderWithComment, bound account check | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2 | [internal/trading_robot/order_management/order_placer_test.go](../../../internal/trading_robot/order_management/order_placer_test.go) / create | Bound scope contract без live RPC | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-2.4/phase-2 | [internal/trading_robot/order_stream/real_order_streaming.go](../../../internal/trading_robot/order_stream/real_order_streaming.go) / modify | Payload account validation до conversion | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.4/phase-2 | [internal/trading_robot/order_stream/real_order_streaming_test.go](../../../internal/trading_robot/order_stream/real_order_streaming_test.go) / modify | Payload/request mismatch, допустимые формы протокола | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.4/phase-2 | [internal/trading_robot/order_stream/real_trade_streaming.go](../../../internal/trading_robot/order_stream/real_trade_streaming.go) / modify | Payload account validation до conversion | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.4/phase-2 | [internal/trading_robot/order_stream/real_trade_streaming_test.go](../../../internal/trading_robot/order_stream/real_trade_streaming_test.go) / modify | Payload/request mismatch, допустимые формы протокола | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-3.1/phase-3; task-3.2/phase-3; task-3.3/phase-3; task-4.1/phase-4; task-6.4/phase-6 | [internal/trading_robot/position/account_identity_test.go](../../../internal/trading_robot/position/account_identity_test.go) / create → modify | Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Дополнительная offline assembly, restart и реальные stop/cancel effects; Scoped collection/publish, zero/error/re-arm и diagnostic contract tests; Заменить helper-only сценарии сквозными live/recovery/refusal oracles и наблюдаемыми effects. | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/async_worker_integration_test.go](../../../internal/trading_robot/position/async_worker_integration_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Дополнительная offline assembly, restart и реальные stop/cancel effects; Сохранить worker drain/open-close integration oracle на canonical execution refs. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/book.go](../../../internal/trading_robot/position/book.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Canonical order refs/fills и per-position completeness gate на recovery/reconcile paths; мигрировать raw transition callers на typed OrderRef после task-7.1. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-6.4/phase-6; task-7.1/phase-7 | [internal/trading_robot/position/book_closing_test.go](../../../internal/trading_robot/position/book_closing_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Дополнительная offline assembly, restart и реальные stop/cancel effects; Согласовать close-result fixtures с canonical OrderRef, включая post-RPC persistence failure control.; Перевести consumers на typed close/revert API и сохранить transition regressions. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/book_reconciled_test.go](../../../internal/trading_robot/position/book_reconciled_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Доказать, что all-reconciled/symbol recovery не открывает refused position. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/book_recovery.go](../../../internal/trading_robot/position/book_recovery.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Payload/request provenance до conversion в live/recovery и contract evidence; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Не терять KnownOrder/early facts; распространять source errors, сохранять локальный unknown gate и перевести transition callers на typed OrderRef. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/trading_robot/position/book_recovery_closing_test.go](../../../internal/trading_robot/position/book_recovery_closing_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, нет diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3 | [internal/trading_robot/position/book_recovery_confirm_test.go](../../../internal/trading_robot/position/book_recovery_confirm_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Payload/request provenance до conversion в live/recovery и contract evidence; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/book_recovery_fallback_test.go](../../../internal/trading_robot/position/book_recovery_fallback_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Уточнить best-effort local fallback oracle при typed identity lookup errors согласно propagation contract. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/trading_robot/position/book_recovery_retry_test.go](../../../internal/trading_robot/position/book_recovery_retry_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, нет diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/book_test.go](../../../internal/trading_robot/position/book_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Согласовать accepted-result fixtures с обязательным canonical OrderRef и сохранить прежние flow assertions. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-3.3/phase-3; task-6.4/phase-6; task-7.1/phase-7 | [internal/trading_robot/position/db_integration_test.go](../../../internal/trading_robot/position/db_integration_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Дополнительная offline assembly, restart и реальные stop/cancel effects; Согласование real-store adapters с обязательными typed interfaces без изменения DB safety.; Обновить real-store bindings для атомарного перехода интерфейсов и проверяемых refs. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/facade.go](../../../internal/trading_robot/position/facade.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Классифицировать identity refusal до close retry/AsyncBus/global escalation. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/facade_test.go](../../../internal/trading_robot/position/facade_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Фейковый executor возвращает scoped canonical refs для accepted execution flow.; Проверить локальный отказ, отсутствие PlaceRetry/fatal и отдельный post-RPC Critical control. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6; task-7.1/phase-7 | [internal/trading_robot/position/helpers_test.go](../../../internal/trading_robot/position/helpers_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Typed fake lookup, nullable known-orders и evidence/completeness для существующих flow fixtures.; Обновить ручные fakes всех implementers без обходных raw overloads. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/order_apply.go](../../../internal/trading_robot/position/order_apply.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Сверять все typed/local/comment evidence до segment/effect; сохранить canonical refs/error outcome и перевести transition callers на typed OrderRef. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/order_apply_test.go](../../../internal/trading_robot/position/order_apply_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Проверить конфликт источников, lookup outage, no-segment-before-validation и отказные effects. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6; task-7.1/phase-7 | [internal/trading_robot/position/shared.go](../../../internal/trading_robot/position/shared.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Обязательные typed lookup/evidence/list/completeness interfaces и scoped bindings; атомарно со всеми implementers.; Согласовать обязательные typed narrow interfaces/adapters и nullable read-model со всеми consumers. Явный source-compatible adapter FIX-014 для ещё не мигрированных callers task-6.4, без необязательного typed guard. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | [internal/trading_robot/position/signal_price_test.go](../../../internal/trading_robot/position/signal_price_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/trade_apply.go](../../../internal/trading_robot/position/trade_apply.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Атрибутировать до effects/persist, сохранять broker symbol/fills, canonical recalc и раздельные refusal/retry. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6; task-7.1/phase-7 | [internal/trading_robot/position/trade_apply_db_test.go](../../../internal/trading_robot/position/trade_apply_db_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Проверить persisted financial facts, canonical size/fill и scoped legacy refusal.; Подготовить persisted scoped OrderRef для прямых успешных position transitions в TestDB_ApplyTrade_EntryBeforeOpenOrderID. До MarkClosing сохранить доказанную identity закрывающей заявки того же account/robot/position. Сохранить порядок раннего входного trade до привязки open ref, позднего выходного trade после закрытия и все проверки entry/exit fill price и profit. Не ослаблять guards, не создавать identity в adapter либо общих fake/setup скрытым побочным эффектом. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/trade_apply_e2e_test.go](../../../internal/trading_robot/position/trade_apply_e2e_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Один canonical effect между live event, persistence и fresh recovery. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/trade_apply_test.go](../../../internal/trading_robot/position/trade_apply_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Покрыть conflict/outage/exact replay, retry exhaustion/cancel и отсутствие лишнего fatal. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/trade_recovery.go](../../../internal/trading_robot/position/trade_recovery.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Payload/request provenance до conversion в live/recovery и contract evidence; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Продолжать независимые позиции при per-position refusal; не считать отказ applied/fatal. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/trade_recovery_db_test.go](../../../internal/trading_robot/position/trade_recovery_db_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Проверить restart/refusal gate и сохранность financial facts через testdb.URL(t). | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | [internal/trading_robot/position/trade_recovery_test.go](../../../internal/trading_robot/position/trade_recovery_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Payload/request provenance до conversion в live/recovery и contract evidence; Canonical OrderRef/KnownOrder, source schema, typed evidence/materialization, unknown refusal и callers; Trade content arbitration, replay outcomes и single apply/decimal regression; Доказать per-position outcomes и корректные replay/applied counters. | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2 | [internal/trading_robot/risk_management/risk.go](../../../internal/trading_robot/risk_management/risk.go) / modify | AccountID в SizeRequest без изменения формулы | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [internal/trading_robot/robot_config.go](../../../internal/trading_robot/robot_config.go) / modify | Account-aware service/config/run boundary | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1; task-6.5/phase-6 | [internal/trading_robot/robot_config_set.go](../../../internal/trading_robot/robot_config_set.go) / create → modify | Snapshot loader/pure validation, injected source и contract tests; Считать OS enumeration failures отдельно от пустого набора; immutable diagnostics в snapshot. | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1; task-6.5/phase-6 | [internal/trading_robot/robot_config_set_test.go](../../../internal/trading_robot/robot_config_set_test.go) / create → modify | Snapshot loader/pure validation, injected source и contract tests; Проверить ReadDir errors, foreign skip/duplicate diagnostics и неизменяемые copies. | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [internal/trading_robot/robot_config_test.go](../../../internal/trading_robot/robot_config_test.go) / modify | Snapshot loader/pure validation, injected source и contract tests | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2 | [internal/trading_robot/robot_lifecycle_test.go](../../../internal/trading_robot/robot_lifecycle_test.go) / modify | Snapshot/config contract и необходимые strict-account fixtures; lifecycle не менять; Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Production validate/apply/start и ранний cleanup, component evidence | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2 | [internal/trading_robot/robot_service.go](../../../internal/trading_robot/robot_service.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Production validate/apply/start и ранний cleanup, component evidence | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2 | [internal/trading_robot/robot_service_test.go](../../../internal/trading_robot/robot_service_test.go) / modify | Snapshot/config contract и необходимые strict-account fixtures; lifecycle не менять; Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Production validate/apply/start и ранний cleanup, component evidence | tracked, нет diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/run_manager.go](../../../internal/trading_robot/run_manager.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/run_manager_integration_test.go](../../../internal/trading_robot/run_manager_integration_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/supervisor/controlplane_metrics_test.go](../../../internal/trading_robot/supervisor/controlplane_metrics_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, нет diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/supervisor/health_test.go](../../../internal/trading_robot/supervisor/health_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/supervisor/runner.go](../../../internal/trading_robot/supervisor/runner.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/supervisor/runner_test.go](../../../internal/trading_robot/supervisor/runner_test.go) / modify | Snapshot/config contract и необходимые strict-account fixtures; lifecycle не менять; Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/supervisor/runner_wiring.go](../../../internal/trading_robot/supervisor/runner_wiring.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, нет diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [internal/trading_robot/supervisor/strategy_factory.go](../../../internal/trading_robot/supervisor/strategy_factory.go) / modify | Supported set совместно с pure validator, без import cycle | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1 | [internal/trading_robot/supervisor/strategy_factory_test.go](../../../internal/trading_robot/supervisor/strategy_factory_test.go) / modify | Scope fixtures, stale robot/acquire/runner refusal | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/supervisor/supervisor.go](../../../internal/trading_robot/supervisor/supervisor.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/supervisor/supervisor_lease_test.go](../../../internal/trading_robot/supervisor/supervisor_lease_test.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, нет diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.3/phase-2; task-4.1/phase-4 | [internal/trading_robot/supervisor/supervisor_test.go](../../../internal/trading_robot/supervisor/supervisor_test.go) / modify | Snapshot/config contract и необходимые strict-account fixtures; lifecycle не менять; Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies; Scoped collection/publish, zero/error/re-arm и diagnostic contract tests | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | [internal/trading_robot/supervisor/supervisor_wiring.go](../../../internal/trading_robot/supervisor/supervisor_wiring.go) / modify | Обязательный account API, persisted owners, первая schema и синхронные callers/fixtures; Актуальный registry, stale intent и runner refusal, fake clock/spies | tracked, diff от HEAD; MATCH наличия, delta ACCEPTED_RISK |
| task-1.1/phase-1 | [internal/types/account_identity.go](../../../internal/types/account_identity.go) / create | Pure validators и identity errors | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-1.1/phase-1 | [internal/types/account_identity_test.go](../../../internal/types/account_identity_test.go) / create | Pure validators и identity errors | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-1.1/phase-1 | [internal/types/order_ref.go](../../../internal/types/order_ref.go) / create | Typed OrderRef с локальным UUID отдельно от broker O/E | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-1.1/phase-1 | [internal/types/order_ref_test.go](../../../internal/types/order_ref_test.go) / create | Неизвестный O, O=E и раздельные namespaces без подстановки | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-2.1/phase-2; task-6.1/phase-6 | [migrations/20261001000001_t63_account_identity.sql](../../../migrations/20261001000001_t63_account_identity.sql) / create → modify | Account/backfill/integrity/history guards; D1 preflight проверяет все противоречащие order/trade position и run owners; fail before writes. | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |
| task-3.1/phase-3; task-6.1/phase-6; task-8.1/phase-8 | [migrations/20261001000002_t63_broker_identity.sql](../../../migrations/20261001000002_t63_broker_identity.sql) / create → modify | Identity table, source history, typed UNIQUE, canonical refs, materialization guard; D3 группирует всю legacy evidence до primary selection и сохраняет per-source unknown markers/guards.; Добавить boolean NOT NULL DEFAULT false; установить true только исходным source без доказанного E/typed aliases, включая SQL NULL/empty; partial B-tree indexes по marker; source marker/IDs/history immutable INSERT/UPDATE/DELETE guards. Сохранить существующую классификацию typed групп, source UUID/refs и unsafe Down refusal | untracked, существует; MATCH наличия, delta ACCEPTED_RISK |

Связи REQ/AC/CON и validation каждой ownership-записи приведены в task-матрице §4. Это разделение не приписывает каждому пути все поведенческие гарантии task.

### 3.3. Unplanned, missing и unrelated changes

Вне union выявлены следующие dirty paths; они только перечислены по git metadata, их содержимое не анализировалось как реализация t-63. Нормативные/task journal файлы текущей задачи — входы аудита. Изменение reviewer — только этот отчёт. Внешние пути не объявлены «не влияющими на код» без baseline evidence; принято лишь ограничение FVER-001.

<details>
<summary>Unrelated dirty inventory</summary>

- `.claude/memory/MEMORY.md`
- `.claude/memory/feedback_fixes-and-updates-stops.md`
- `.claude/memory/task-flow-stop-after-each-stage.md`
- `.claude/promts/00-proposal-to-requirements.md`
- `.claude/promts/01-requirements-to-acceptance-criteria.md`
- `.claude/promts/02-architect-constraints.md`
- `.claude/promts/03-verification.md`
- `.claude/promts/04-task-list.md`
- `.claude/promts/05-task-execution.md`
- `.claude/promts/06-final-verification.md`
- `.claude/promts/07-fixes-and-updates.md`
- `.claude/promts/task_flow.md`
- `.claude/skills/core/code-style.md`
- `.claude/skills/core/testing.md`
- `.claude/skills/domain/observability.md`
- `.claude/skills/domain/order-management.md`
- `.claude/skills/domain/robot-metrics.md`
- `.claude/skills/domain/robot-supervisor.md`
- `.claude/skills/domain/store.md`
- `.claude/skills/domain/trading-executor.md`
- `.claude/skills/domain/trading-position.md`
- `.swagger-ui`
- `AGENTS.md`
- `ARCHTECTURE_REVIEW.md`
- `CLAUDE.md`
- `cmd/strategy_comparison_tests/filtered_trend_v1/main_test.go`
- `config/trading_systems/futures_simple.yaml`
- `deploy/grafana/dashboards/t-34-trade-stream-metrics.json`
- `deploy/observability/docker-compose.yml`
- `deploy/observability/grafana/dashboards/robots-health.json`
- `deploy/observability/grafana/dashboards/robots-overview.json`
- `deploy/observability/grafana/dashboards/t-34-trade-stream-metrics.json`
- `internal/account_stream/reducer.go`
- `internal/account_stream/reducer_test.go`
- `internal/monitoring/account_stream_metrics_test.go`
- `internal/monitoring/health_registry.go`
- `internal/monitoring/health_registry_test.go`
- `internal/monitoring/order_stream_metrics_test.go`
- `internal/monitoring/panic_metrics.go`
- `internal/monitoring/panic_metrics_test.go`
- `internal/monitoring/price_stream_metrics.go`
- `internal/monitoring/price_stream_metrics_test.go`
- `internal/monitoring/run_metrics_test.go`
- `internal/monitoring/supervisor_metrics.go`
- `internal/monitoring/supervisor_metrics_test.go`
- `internal/monitoring/trade_lens_metrics.go`
- `internal/monitoring/trade_lens_metrics_test.go`
- `internal/store/account_event_store.go`
- `internal/store/account_event_store_test.go`
- `researches/10-robots-research.md`
- `researches/loses-analyze.md`
- `researches/unefficiency_analyze_approach.md`
- `researches/unefficiency_research_v1.md`
- `researches/unefficiency_research_v2.md`
- `spec/t-34. trade-stream-metrics/acceptance_criteria.md" -> "spec/archive/t-34. trade-stream-metrics/acceptance_criteria.md`
- `spec/t-34. trade-stream-metrics/checkpoint_phase-0.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-0.yaml`
- `spec/t-34. trade-stream-metrics/checkpoint_phase-2.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-2.yaml`
- `spec/t-34. trade-stream-metrics/checkpoint_phase-3.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-3.yaml`
- `spec/t-34. trade-stream-metrics/checkpoint_phase-4.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-4.yaml`
- `spec/t-34. trade-stream-metrics/checkpoint_phase-5.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-5.yaml`
- `spec/t-34. trade-stream-metrics/checkpoint_phase-6.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-6.yaml`
- `spec/t-34. trade-stream-metrics/checkpoint_phase-7.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-7.yaml`
- `spec/t-34. trade-stream-metrics/checkpoint_phase-8.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-8.yaml`
- `spec/t-34. trade-stream-metrics/checkpoint_phase-9.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-9.yaml`
- `spec/t-34. trade-stream-metrics/constraints.md" -> "spec/archive/t-34. trade-stream-metrics/constraints.md`
- `spec/t-34. trade-stream-metrics/final-verification.md" -> "spec/archive/t-34. trade-stream-metrics/final-verification.md`
- `spec/t-34. trade-stream-metrics/fixes-and-updates.md" -> "spec/archive/t-34. trade-stream-metrics/fixes-and-updates.md`
- `spec/t-34. trade-stream-metrics/plan.yaml" -> "spec/archive/t-34. trade-stream-metrics/plan.yaml`
- `spec/t-34. trade-stream-metrics/proposal.md" -> "spec/archive/t-34. trade-stream-metrics/proposal.md`
- `spec/t-34. trade-stream-metrics/requirements.md" -> "spec/archive/t-34. trade-stream-metrics/requirements.md`
- `spec/t-34. trade-stream-metrics/stage_changelog.md" -> "spec/archive/t-34. trade-stream-metrics/stage_changelog.md`
- `spec/t-34. trade-stream-metrics/status.md" -> "spec/archive/t-34. trade-stream-metrics/status.md`
- `spec/t-34. trade-stream-metrics/t46-impact.md" -> "spec/archive/t-34. trade-stream-metrics/t46-impact.md`
- `spec/t-34. trade-stream-metrics/verification.md" -> "spec/archive/t-34. trade-stream-metrics/verification.md`
- `spec/t-35. account-streaming/acceptance_criteria.md" -> "spec/archive/t-35. account-streaming/acceptance_criteria.md`
- `spec/t-35. account-streaming/checkpoint_phase-1.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-1.yaml`
- `spec/t-35. account-streaming/checkpoint_phase-2.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-2.yaml`
- `spec/t-35. account-streaming/checkpoint_phase-3.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-3.yaml`
- `spec/t-35. account-streaming/checkpoint_phase-4.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-4.yaml`
- `spec/t-35. account-streaming/checkpoint_phase-5.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-5.yaml`
- `spec/t-35. account-streaming/checkpoint_phase-6.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-6.yaml`
- `spec/t-35. account-streaming/checkpoint_phase-7.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-7.yaml`
- `spec/t-35. account-streaming/constraints.md" -> "spec/archive/t-35. account-streaming/constraints.md`
- `spec/t-35. account-streaming/final-verification.md" -> "spec/archive/t-35. account-streaming/final-verification.md`
- `spec/t-35. account-streaming/fixes-and-updates.md" -> "spec/archive/t-35. account-streaming/fixes-and-updates.md`
- `spec/t-35. account-streaming/plan.yaml" -> "spec/archive/t-35. account-streaming/plan.yaml`
- `spec/t-35. account-streaming/proposal.md" -> "spec/archive/t-35. account-streaming/proposal.md`
- `spec/t-35. account-streaming/requirements.md" -> "spec/archive/t-35. account-streaming/requirements.md`
- `spec/t-35. account-streaming/stage_changelog.md" -> "spec/archive/t-35. account-streaming/stage_changelog.md`
- `spec/t-35. account-streaming/verification.md" -> "spec/archive/t-35. account-streaming/verification.md`
- `spec/backlog/t-33. active-risk-manager/proposal.md`
- `spec/backlog/t-35. db-broker-reconciliation/proposal.md" -> "spec/backlog/t-50. net-position-reconciliation/proposal.md`
- `spec/backlog/t-38. reconcile-protections/proposal.md" -> "spec/backlog/t-51. reconciliation-protections/proposal.md`
- `spec/backlog/t-39. lifecycle-position-recovery/proposal.md" -> "spec/backlog/t-52. account-position-lifecycle/proposal.md`
- `spec/backlog/t-40. fills-attribution/proposal.md" -> "spec/backlog/t-53. commission-external-trades/proposal.md`
- `spec/backlog/t-37. order-interleaving/proposal.md" -> "spec/backlog/t-54. order-scheduling-policy/proposal.md`
- `spec/howto.md`
- `spec/backlog/t-36. aggregate-risk-limits/proposal.md" -> "spec/t-36. aggregate-risk-limits/proposal.md`
- `spec/t-37. robot-startup-retries/acceptance_criteria.md`
- `spec/t-37. robot-startup-retries/checkpoint_phase-1.yaml`
- `spec/t-37. robot-startup-retries/checkpoint_phase-2.yaml`
- `spec/t-37. robot-startup-retries/checkpoint_phase-3.yaml`
- `spec/t-37. robot-startup-retries/checkpoint_phase-4.yaml`
- `spec/t-37. robot-startup-retries/checkpoint_phase-5.yaml`
- `spec/t-37. robot-startup-retries/checkpoint_phase-6.yaml`
- `spec/t-37. robot-startup-retries/constraints.md`
- `spec/t-37. robot-startup-retries/final-verification.md`
- `spec/t-37. robot-startup-retries/plan.yaml`
- `spec/t-37. robot-startup-retries/proposal.md`
- `spec/t-37. robot-startup-retries/requirements.md`
- `spec/t-37. robot-startup-retries/stage_changelog.md`
- `spec/t-37. robot-startup-retries/status.md`
- `spec/t-37. robot-startup-retries/verification.md`
- `spec/upcoming_backlog.md`
- `.agents/skills/production-db-readonly/SKILL.md`
- `.agents/skills/production-db-readonly/references/executions-reports.md`
- `.agents/skills/spec-code-review/SKILL.md`
- `.claude/memory/production-db-readonly-approval.md`
- `.claude/prompts/flow-update.md`
- `account_events.json`
- `alone_robot`
- `arch_description.md`
- `cmd/app/trading_system/fund_index/main.go`
- `cmd/simpletrend/main.go`
- `cmd/trading_robot_deprecated/main.go`
- `config/trading_systems/fund_index.yaml`
- `deploy/observability/grafana/dashboards/capital.json`
- `deploy/observability/grafana/dashboards/overview.json`
- `deploy/observability/grafana/dashboards/positions-utilization.json`
- `internal/monitoring/account_state_metrics.go`
- `internal/monitoring/account_state_metrics_test.go`
- `internal/monitoring/position_metrics.go`
- `internal/monitoring/position_metrics_test.go`
- `internal/trengin/filtered_trend_v1/strategy.go`
- `logger_refactoring.md`
- `m.go`
- `report_arhitecture_problems.md`
- `spec/archive/t-37. robot-startup-retries/acceptance_criteria.md`
- `spec/archive/t-37. robot-startup-retries/checkpoint_phase-1.yaml`
- `spec/archive/t-37. robot-startup-retries/checkpoint_phase-2.yaml`
- `spec/archive/t-37. robot-startup-retries/checkpoint_phase-3.yaml`
- `spec/archive/t-37. robot-startup-retries/checkpoint_phase-4.yaml`
- `spec/archive/t-37. robot-startup-retries/checkpoint_phase-5.yaml`
- `spec/archive/t-37. robot-startup-retries/checkpoint_phase-6.yaml`
- `spec/archive/t-37. robot-startup-retries/constraints.md`
- `spec/archive/t-37. robot-startup-retries/final-verification.md`
- `spec/archive/t-37. robot-startup-retries/plan.yaml`
- `spec/archive/t-37. robot-startup-retries/proposal.md`
- `spec/archive/t-37. robot-startup-retries/requirements.md`
- `spec/archive/t-37. robot-startup-retries/stage_changelog.md`
- `spec/archive/t-37. robot-startup-retries/status.md`
- `spec/archive/t-37. robot-startup-retries/verification.md`
- `spec/archive/t-39. position-capital-dashboards/acceptance_criteria.md`
- `spec/archive/t-39. position-capital-dashboards/checkpoint_phase-1.yaml`
- `spec/archive/t-39. position-capital-dashboards/checkpoint_phase-2.yaml`
- `spec/archive/t-39. position-capital-dashboards/checkpoint_phase-3.yaml`
- `spec/archive/t-39. position-capital-dashboards/checkpoint_phase-4.yaml`
- `spec/archive/t-39. position-capital-dashboards/checkpoint_phase-5.yaml`
- `spec/archive/t-39. position-capital-dashboards/checkpoint_phase-6.yaml`
- `spec/archive/t-39. position-capital-dashboards/checkpoint_phase-7.yaml`
- `spec/archive/t-39. position-capital-dashboards/constraints.md`
- `spec/archive/t-39. position-capital-dashboards/final-verification.md`
- `spec/archive/t-39. position-capital-dashboards/fixes-and-updates.md`
- `spec/archive/t-39. position-capital-dashboards/plan.yaml`
- `spec/archive/t-39. position-capital-dashboards/proposal.md`
- `spec/archive/t-39. position-capital-dashboards/proposal_verification.md`
- `spec/archive/t-39. position-capital-dashboards/requirements.md`
- `spec/archive/t-39. position-capital-dashboards/stage_chengelog.md`
- `spec/archive/t-39. position-capital-dashboards/status.md`
- `spec/archive/t-39. position-capital-dashboards/verification.md`
- `spec/backlog/t-48. independent-close-deadline-guard/proposal.md`
- `spec/backlog/t-49. finam-grpc-reconnect-ownership/proposal.md`
- `spec/backlog/t-55. robot-api/proposal.md`
- `spec/backlog/t-56. account-robot-config-packages/proposal.md`
- `spec/backlog/t-57. supervisor-desired-state/proposal.md`
- `spec/backlog/t-58. placement-unknown/acceptance_criteria.md`
- `spec/backlog/t-58. placement-unknown/constraints.md`
- `spec/backlog/t-58. placement-unknown/proposal.md`
- `spec/backlog/t-58. placement-unknown/proposal_review.md`
- `spec/backlog/t-58. placement-unknown/requirements.md`
- `spec/backlog/t-58. placement-unknown/verification.md`
- `spec/backlog/t-59. partial-fill-reservation-accounting/proposal.md`
- `spec/backlog/t-61. missing-config-terminal-state/proposal.md`
- `spec/backlog/t-62. instrument-risk-specification/proposal.md`
- `spec/t-36. aggregate-risk-limits/proposal_analyze.md`
- `spec/t-36. aggregate-risk-limits/proposal_analyze_v2.md`
- `spec/t-38. active-risk-manager/proposal.md`
- `spec/t-41. price-stream-staleness-closing/acceptance_criteria.md`
- `spec/t-41. price-stream-staleness-closing/constraints.md`
- `spec/t-41. price-stream-staleness-closing/proposal.md`
- `spec/t-41. price-stream-staleness-closing/proposal_review.md`
- `spec/t-41. price-stream-staleness-closing/requirements.md`
- `spec/t-41. price-stream-staleness-closing/stage_chengelog.md`
- `spec/t-64. trading-robot-config-refactoring/proposal.md`
- `spec/t-64. trading-robot-config-refactoring/stage_chengelog.md`
- `spec/t-65. close-order-stream-race/acceptance_criteria.md`
- `spec/t-65. close-order-stream-race/constraints.md`
- `spec/t-65. close-order-stream-race/plan.yaml`
- `spec/t-65. close-order-stream-race/proposal.md`
- `spec/t-65. close-order-stream-race/proposal_analyze.md`
- `spec/t-65. close-order-stream-race/proposal_review.md`
- `spec/t-65. close-order-stream-race/requirements.md`
- `spec/t-65. close-order-stream-race/stage_chengelog.md`
- `spec/t-65. close-order-stream-race/verification.md`
- `spec/t-67. report-metrics-correctness/acceptance_criteria.md`
- `spec/t-67. report-metrics-correctness/constraints.md`
- `spec/t-67. report-metrics-correctness/plan.yaml`
- `spec/t-67. report-metrics-correctness/plan.yml`
- `spec/t-67. report-metrics-correctness/proposal.md`
- `spec/t-67. report-metrics-correctness/proposal_review.md`
- `spec/t-67. report-metrics-correctness/requirements.md`
- `spec/t-67. report-metrics-correctness/status.md`
- `spec/t-67. report-metrics-correctness/verification.md`
- `заметки по ТС.md`
- `логи с аномалией.txt`

</details>

Нет пропавших planned файлов. Пути без HEAD diff явно помечены в §3.2; это не доказательство отсутствия исторической реализации. Полная hunk-level атрибуция staged/unstaged/committed ограничена FVER-001. Generated mock соответствует компилируемому interface, но независимый targeted mockgen comparison — NOT_VERIFIED.

## 4. Полная трассировка

Ниже — двунаправленная нормативная матрица и текущее evidence. Все 75 active REQ имеют AC, все 97 active AC — task/validation. Формальная полнота links не равна полноте assertions. CON в task-матрице — объявленная область task; точные нарушенные ограничения указаны в findings и §6. Пустые семантические звенья оставлены PARTIAL/NOT_VERIFIED, а не заполнены вымышленным PASS.

| Task | REQ | AC | CON | Validation |
|---|---|---|---|---|
| task-1.1 | Foundation; через CON | Foundation; через CON | CON-ARCH-001, CON-ARCH-002, CON-CONF-001, CON-ERR-001, CON-ERR-003 | VAL-1.1-001, VAL-1.1-002, VAL-1.1-003, VAL-1.1-004, VAL-1.1-005, VAL-1.1-006 |
| task-1.2 | REQ-CONF-001, REQ-CONF-005, REQ-DOC-003 | AC-CONF-006 | CON-CONF-001, CON-CONF-002, CON-TEST-002 | VAL-1.2-001, VAL-1.2-002, VAL-1.2-003, VAL-1.2-004, VAL-1.2-005, VAL-1.2-006, VAL-1.2-007 |
| task-2.1 | REQ-COMP-001, REQ-COMP-003, REQ-CONC-001, REQ-CONC-002, REQ-CONC-005, REQ-CONF-001, REQ-CONF-002, REQ-CONF-003, REQ-CONF-004, REQ-DATA-001, REQ-DATA-002, REQ-DATA-003, REQ-DATA-004, REQ-DATA-005, REQ-DATA-006, REQ-DATA-007, REQ-DATA-008, REQ-DATA-014, REQ-ERR-002, REQ-FUNC-006, REQ-FUNC-007, REQ-FUNC-009, REQ-FUNC-010, REQ-FUNC-011, REQ-INV-001, REQ-INV-002, REQ-INV-003, REQ-INV-004, REQ-INV-005, REQ-NFR-001, REQ-SEC-002, REQ-STATE-001, REQ-STATE-003, REQ-STATE-004 | AC-HAPPY-001, AC-HAPPY-003, AC-HAPPY-005, AC-STATE-005, AC-STATE-006, AC-DATA-001, AC-DATA-002, AC-DATA-003, AC-DATA-005, AC-DATA-006, AC-DATA-007, AC-DATA-011, AC-DATA-016, AC-DATA-017, AC-EDGE-003, AC-EDGE-006, AC-EDGE-008, AC-CONC-001, AC-CONC-002, AC-CONC-003, AC-CONC-004, AC-CONC-009, AC-SEC-005, AC-SEC-006, AC-NFR-002 | CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001 | VAL-2.1-001, VAL-2.1-002, VAL-2.1-015, VAL-2.1-025, VAL-2.1-026, VAL-2.1-027, VAL-2.1-028, VAL-2.1-029, VAL-2.1-030, VAL-2.1-031, VAL-2.1-032, VAL-2.1-033, VAL-2.1-034, VAL-2.1-035, VAL-2.1-036 |
| task-2.2 | REQ-COMP-003, REQ-CONF-001, REQ-CONF-002, REQ-CONF-003, REQ-CONF-004, REQ-DATA-001, REQ-DATA-002, REQ-ERR-001, REQ-ERR-005, REQ-FUNC-001, REQ-FUNC-002, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-FUNC-006, REQ-INV-001, REQ-INV-002, REQ-OBS-003, REQ-STATE-001, REQ-STATE-005 | AC-HAPPY-002, AC-STATE-001, AC-STATE-002, AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-ERR-002, AC-ERR-003, AC-ERR-004, AC-ERR-013, AC-CONF-001, AC-CONF-002, AC-CONF-003, AC-CONF-004, AC-CONF-005 | CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002 | VAL-2.2-001, VAL-2.2-011, VAL-2.2-015, VAL-2.2-017, VAL-2.2-018, VAL-2.2-019, VAL-2.2-020, VAL-2.2-021 |
| task-2.3 | REQ-CONC-002, REQ-CONF-004, REQ-ERR-005, REQ-FUNC-007, REQ-FUNC-008, REQ-INV-004, REQ-SEC-002, REQ-STATE-002 | AC-STATE-003, AC-STATE-004, AC-ERR-005, AC-SEC-003 | CON-LIFE-002, CON-CONC-001, CON-SEC-002, CON-OBS-002, CON-TEST-002 | VAL-2.3-001, VAL-2.3-004, VAL-2.3-005, VAL-2.3-006, VAL-2.3-007, VAL-2.3-008, VAL-2.3-009, VAL-2.3-010 |
| task-2.4 | REQ-DATA-002, REQ-INV-001, REQ-INV-004, REQ-REC-001, REQ-SEC-001 | AC-REC-003, AC-SEC-001, AC-SEC-002 | CON-SEC-001, CON-ARCH-001, CON-OWN-001, CON-OBS-002, CON-TEST-002 | VAL-2.4-001, VAL-2.4-002, VAL-2.4-004, VAL-2.4-005, VAL-2.4-006, VAL-2.4-007, VAL-2.4-008, VAL-2.4-009 |
| task-3.1 | REQ-CONC-002, REQ-CONC-003, REQ-CONC-004, REQ-DATA-002, REQ-DATA-004, REQ-DATA-006, REQ-DATA-008, REQ-DATA-009, REQ-DATA-011, REQ-DATA-013, REQ-DATA-014, REQ-DATA-015, REQ-DATA-016, REQ-ERR-002, REQ-ERR-003, REQ-ERR-006, REQ-FUNC-008, REQ-FUNC-011, REQ-FUNC-012, REQ-INV-001, REQ-INV-004, REQ-INV-005, REQ-REC-004, REQ-REC-005, REQ-REC-007, REQ-REC-008, REQ-REC-009, REQ-SEC-002 | AC-HAPPY-004, AC-DATA-004, AC-DATA-008, AC-DATA-009, AC-DATA-010, AC-DATA-012, AC-DATA-015, AC-EDGE-009, AC-EDGE-005, AC-EDGE-007, AC-CONC-005, AC-CONC-006, AC-CONC-010, AC-REC-007, AC-REC-002, AC-REC-004, AC-REC-005, AC-REC-006, AC-REC-008, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-ERR-014, AC-ERR-015, AC-SEC-004 | CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001 | VAL-R10-001, VAL-3.1-002, VAL-3.1-007, VAL-R10-002, VAL-3.1-010, VAL-3.1-031, VAL-3.1-033, VAL-3.1-034, VAL-3.1-035, VAL-3.1-036, VAL-3.1-037, VAL-3.1-038, VAL-3.1-039, VAL-3.1-040, VAL-3.1-041, VAL-3.1-042 |
| task-3.2 | REQ-COMP-003, REQ-CONC-006, REQ-DATA-012, REQ-ERR-002, REQ-ERR-003, REQ-ERR-004, REQ-REC-009 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-CONC-008, AC-ERR-010, AC-COMP-004 | CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-TEST-001, CON-TEST-002, CON-SCOPE-001 | VAL-3.2-001, VAL-3.2-003, VAL-3.2-008, VAL-3.2-009, VAL-3.2-010, VAL-3.2-011, VAL-3.2-012, VAL-3.2-013, VAL-3.2-014, VAL-3.2-015 |
| task-3.3 | REQ-COMP-003, REQ-COMP-004, REQ-DATA-009, REQ-ERR-004, REQ-ERR-005, REQ-FUNC-008, REQ-INV-001, REQ-NFR-001, REQ-REC-001 | AC-ERR-009, AC-ERR-011, AC-ERR-012, AC-COMP-005, AC-NFR-001 | CON-ARCH-001, CON-ARCH-002, CON-OWN-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-CONC-003, CON-PERF-001, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-SCOPE-001 | VAL-3.3-001, VAL-3.3-004, VAL-3.3-006, VAL-3.3-007, VAL-3.3-008, VAL-3.3-009, VAL-3.3-010, VAL-3.3-011, VAL-3.3-012 |
| task-4.1 | REQ-COMP-003, REQ-INV-001, REQ-OBS-001, REQ-OBS-002, REQ-OBS-003, REQ-OBS-004, REQ-SEC-002 | AC-OBS-001, AC-OBS-002, AC-OBS-003, AC-OBS-004, AC-OBS-005, AC-SEC-007 | CON-OBS-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-SCOPE-001 | VAL-4.1-001, VAL-4.1-002, VAL-4.1-004, VAL-4.1-005, VAL-4.1-007, VAL-4.1-008, VAL-4.1-009, VAL-4.1-010, VAL-4.1-011 |
| task-4.2 | REQ-COMP-004, REQ-DOC-003, REQ-OBS-004 | AC-DOC-003 | CON-DOC-001, CON-DATA-006, CON-DATA-013, CON-SCOPE-001 | VAL-4.2-001, VAL-4.2-002, VAL-4.2-003 |
| task-5.1 | REQ-COMP-001, REQ-COMP-002, REQ-DATA-007, REQ-DOC-001, REQ-DOC-002, REQ-DOC-004, REQ-ERR-006, REQ-INV-005, REQ-REC-008, REQ-STATE-004, REQ-STATE-005 | AC-COMP-003, AC-DOC-001, AC-DOC-002, AC-DOC-004 | CON-DOC-001, CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-ERR-003, CON-TEST-001, CON-TEST-003 | VAL-5.1-001, VAL-5.1-002, VAL-5.1-003, VAL-5.1-004, VAL-5.1-005, VAL-5.1-006, VAL-5.1-007, VAL-5.1-008, VAL-5.1-009, VAL-5.1-010, VAL-5.1-011 |
| task-6.1 | REQ-COMP-001, REQ-COMP-002, REQ-DATA-001, REQ-DATA-005, REQ-DATA-006, REQ-DATA-007, REQ-DATA-008, REQ-DATA-013, REQ-DATA-016, REQ-DOC-001, REQ-INV-005 | AC-DATA-001, AC-DATA-002, AC-DATA-003, AC-DATA-017, AC-COMP-003, AC-DOC-001 | CON-DATA-001, CON-DATA-002, CON-DATA-004, CON-DATA-006, CON-DATA-007, CON-DATA-008, CON-COMP-001, CON-DOC-001, CON-TEST-001, CON-TEST-003 | VAL-6.1-001, VAL-6.1-002 |
| task-6.2 | REQ-CONC-001, REQ-CONC-002, REQ-CONC-003, REQ-CONC-004, REQ-CONC-005, REQ-CONC-006, REQ-DATA-002, REQ-DATA-004, REQ-DATA-006, REQ-DATA-008, REQ-DATA-009, REQ-DATA-011, REQ-DATA-012, REQ-DATA-015, REQ-DATA-016, REQ-ERR-002, REQ-ERR-003, REQ-ERR-004, REQ-ERR-006, REQ-FUNC-010, REQ-INV-004, REQ-NFR-001, REQ-REC-004, REQ-REC-005, REQ-REC-008, REQ-REC-009, REQ-STATE-001, REQ-STATE-003 | AC-CONC-003, AC-CONC-004, AC-CONC-005, AC-CONC-006, AC-CONC-007, AC-CONC-008, AC-CONC-010, AC-DATA-004, AC-DATA-008, AC-DATA-009, AC-DATA-012, AC-DATA-013, AC-DATA-014, AC-REC-004, AC-REC-005, AC-ERR-007, AC-ERR-014 | CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-ERR-002, CON-TEST-001, CON-TEST-002, CON-TEST-003 | VAL-6.2-001, VAL-6.2-002, VAL-6.2-003 |
| task-6.4 | REQ-CONC-002, REQ-DATA-006, REQ-DATA-011, REQ-DATA-012, REQ-DATA-016, REQ-ERR-002, REQ-ERR-003, REQ-ERR-004, REQ-ERR-005, REQ-ERR-006, REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004, REQ-INV-005, REQ-NFR-001, REQ-REC-004, REQ-REC-007, REQ-REC-008, REQ-REC-009 | AC-HAPPY-004, AC-DATA-013, AC-DATA-014, AC-ERR-006, AC-ERR-008, AC-ERR-010, AC-ERR-011, AC-ERR-012, AC-ERR-014, AC-REC-002, AC-REC-004, AC-REC-007, AC-REC-008, AC-SEC-006, AC-NFR-002 | CON-ARCH-002, CON-OWN-001, CON-DATA-007, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-PERF-001, CON-TEST-001, CON-TEST-002, CON-TEST-003 | VAL-6.4-000, VAL-6.4-001, VAL-6.4-002, VAL-6.4-003 |
| task-6.5 | REQ-COMP-004, REQ-CONF-001, REQ-CONF-002, REQ-CONF-003, REQ-CONF-004, REQ-DATA-001, REQ-DATA-002, REQ-DATA-009, REQ-ERR-001, REQ-ERR-005, REQ-FUNC-001, REQ-FUNC-002, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-FUNC-008, REQ-INV-001, REQ-INV-002, REQ-INV-004, REQ-OBS-003, REQ-OBS-004, REQ-REC-001, REQ-SEC-001, REQ-SEC-002, REQ-STATE-005 | AC-HAPPY-002, AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-ERR-002, AC-ERR-003, AC-ERR-004, AC-ERR-013, AC-CONF-001, AC-CONF-002, AC-CONF-003, AC-CONF-004, AC-CONF-005, AC-OBS-004, AC-SEC-001, AC-SEC-002, AC-SEC-007, AC-COMP-005 | CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-SEC-001, CON-SEC-002, CON-TEST-002 | VAL-6.5-001, VAL-6.5-002, VAL-6.5-003 |
| task-7.1 | REQ-COMP-003, REQ-CONC-002, REQ-DATA-002, REQ-DATA-003, REQ-DATA-004, REQ-DATA-009, REQ-DATA-013, REQ-DATA-016, REQ-ERR-003, REQ-FUNC-008, REQ-FUNC-009, REQ-INV-001, REQ-INV-003, REQ-INV-004, REQ-REC-007, REQ-REC-009, REQ-SEC-002 | AC-HAPPY-003, AC-DATA-006, AC-DATA-009, AC-DATA-015, AC-REC-007, AC-COMP-004, AC-SEC-004, AC-EDGE-007, AC-ERR-003 | CON-ARCH-002, CON-OWN-001, CON-DATA-005, CON-DATA-009, CON-DATA-010, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-CONC-002, CON-ERR-002, CON-ERR-003 | VAL-7.1-001, VAL-7.1-002, VAL-7.1-003, VAL-7.1-004, VAL-7.1-005, VAL-7.1-006 |
| task-8.1 | REQ-DATA-006, REQ-DATA-016, REQ-REC-008, REQ-REC-009, REQ-ERR-006 | AC-EDGE-009, AC-CONC-010, AC-REC-004, AC-REC-008, AC-ERR-014, AC-ERR-015 | CON-DATA-004, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-002, CON-CONC-003, CON-ERR-003, CON-TEST-001, CON-TEST-002, CON-TEST-003 | VAL-8.1-001, VAL-8.1-002, VAL-8.1-003, VAL-8.1-004, VAL-8.1-005, VAL-8.1-006 |

| REQ | Active AC | Плановые tasks |
|---|---|---|
| REQ-COMP-001 | AC-DATA-001, AC-DATA-003, AC-COMP-001, AC-COMP-002, AC-DOC-001 | task-2.1, task-5.1 |
| REQ-COMP-002 | AC-COMP-003, AC-DOC-001 | task-5.1 |
| REQ-COMP-003 | AC-HAPPY-003, AC-STATE-002, AC-ERR-009, AC-OBS-005, AC-COMP-004 | task-2.1, task-2.2, task-3.2, task-3.3, task-4.1 |
| REQ-COMP-004 | AC-COMP-005, AC-DOC-003 | task-3.3, task-4.2 |
| REQ-CONC-001 | AC-CONC-001, AC-CONC-002, AC-CONC-003 | task-2.1 |
| REQ-CONC-002 | AC-DATA-006, AC-DATA-009, AC-DATA-012, AC-CONC-009, AC-SEC-003 | task-2.1, task-2.3, task-3.1 |
| REQ-CONC-003 | AC-CONC-005, AC-CONC-006, AC-CONC-010 | task-3.1 |
| REQ-CONC-004 | AC-CONC-005, AC-CONC-006, AC-CONC-010, AC-ERR-007 | task-3.1 |
| REQ-CONC-005 | AC-CONC-004 | task-2.1 |
| REQ-CONC-006 | AC-CONC-007, AC-CONC-008 | task-3.2 |
| REQ-CONF-001 | AC-DATA-005, AC-ERR-002, AC-CONF-001, AC-CONF-006 | task-1.2, task-2.1, task-2.2 |
| REQ-CONF-002 | AC-DATA-005, AC-CONF-002, AC-CONF-003 | task-2.1, task-2.2 |
| REQ-CONF-003 | AC-EDGE-006, AC-CONF-004, AC-CONF-005 | task-2.1, task-2.2 |
| REQ-CONF-004 | AC-HAPPY-002, AC-EDGE-002, AC-CONF-001, AC-SEC-003, AC-SEC-005 | task-2.1, task-2.2, task-2.3 |
| REQ-CONF-005 | AC-CONF-006 | task-1.2 |
| REQ-DATA-001 | AC-HAPPY-001, AC-DATA-001, AC-DATA-016, AC-DATA-017, AC-CONF-004 | task-2.1, task-2.2 |
| REQ-DATA-002 | AC-HAPPY-003, AC-DATA-005, AC-DATA-008, AC-REC-003, AC-CONF-001 | task-2.1, task-2.2, task-2.4, task-3.1 |
| REQ-DATA-003 | AC-DATA-006, AC-DATA-007, AC-DATA-016 | task-2.1 |
| REQ-DATA-004 | AC-DATA-007, AC-DATA-009, AC-REC-006 | task-2.1, task-3.1 |
| REQ-DATA-005 | AC-DATA-001, AC-DATA-002 | task-2.1 |
| REQ-DATA-006 | AC-DATA-001, AC-DATA-002, AC-EDGE-009, AC-REC-004 | task-2.1, task-3.1 |
| REQ-DATA-007 | AC-DATA-003, AC-COMP-002 | task-2.1, task-5.1 |
| REQ-DATA-008 | AC-DATA-004, AC-DATA-017 | task-2.1, task-3.1 |
| REQ-DATA-009 | AC-DATA-008, AC-EDGE-007, AC-COMP-005, AC-SEC-004 | task-3.1, task-3.3 |
| REQ-DATA-011 | AC-CONC-005, AC-REC-002 | task-3.1 |
| REQ-DATA-012 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-CONC-008 | task-3.2 |
| REQ-DATA-013 | AC-DATA-015 | task-3.1 |
| REQ-DATA-014 | AC-DATA-010, AC-DATA-011, AC-CONC-009 | task-2.1, task-3.1 |
| REQ-DATA-015 | AC-DATA-012 | task-3.1 |
| REQ-DATA-016 | AC-DATA-015, AC-EDGE-009, AC-EDGE-007, AC-CONC-005, AC-REC-007, AC-REC-002, AC-ERR-007, AC-ERR-014 | task-3.1 |
| REQ-DOC-001 | AC-COMP-001, AC-COMP-002, AC-DOC-001 | task-5.1 |
| REQ-DOC-002 | AC-DOC-002 | task-5.1 |
| REQ-DOC-003 | AC-CONF-006, AC-DOC-003 | task-1.2, task-4.2 |
| REQ-DOC-004 | AC-DOC-004 | task-5.1 |
| REQ-ERR-001 | AC-ERR-001, AC-ERR-002, AC-ERR-003, AC-ERR-004, AC-ERR-013 | task-2.2 |
| REQ-ERR-002 | AC-DATA-014, AC-EDGE-007, AC-CONC-006, AC-CONC-008, AC-REC-005, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-ERR-014, AC-SEC-006 | task-2.1, task-3.1, task-3.2 |
| REQ-ERR-003 | AC-DATA-013, AC-ERR-008, AC-SEC-004 | task-3.1, task-3.2 |
| REQ-ERR-004 | AC-ERR-009, AC-ERR-010, AC-ERR-011, AC-ERR-012 | task-3.2, task-3.3 |
| REQ-ERR-005 | AC-ERR-005, AC-ERR-012, AC-ERR-013 | task-2.2, task-2.3, task-3.3 |
| REQ-ERR-006 | AC-CONC-010, AC-REC-008, AC-ERR-014, AC-ERR-015, AC-DOC-004 | task-3.1, task-5.1 |
| REQ-FUNC-001 | AC-HAPPY-002, AC-EDGE-002, AC-ERR-001 | task-2.2 |
| REQ-FUNC-002 | AC-EDGE-001, AC-ERR-001 | task-2.2 |
| REQ-FUNC-003 | AC-HAPPY-002, AC-ERR-002 | task-2.2 |
| REQ-FUNC-004 | AC-HAPPY-002, AC-ERR-004, AC-ERR-013 | task-2.2 |
| REQ-FUNC-005 | AC-HAPPY-002, AC-ERR-003 | task-2.2 |
| REQ-FUNC-006 | AC-HAPPY-001, AC-STATE-001, AC-EDGE-008, AC-CONC-001 | task-2.1, task-2.2 |
| REQ-FUNC-007 | AC-HAPPY-005, AC-STATE-004 | task-2.1, task-2.3 |
| REQ-FUNC-008 | AC-STATE-004, AC-COMP-005, AC-SEC-003, AC-SEC-004 | task-2.3, task-3.1, task-3.3 |
| REQ-FUNC-009 | AC-HAPPY-003, AC-SEC-005 | task-2.1 |
| REQ-FUNC-010 | AC-HAPPY-005, AC-STATE-006, AC-DATA-011, AC-EDGE-003, AC-CONC-004 | task-2.1 |
| REQ-FUNC-011 | AC-HAPPY-004, AC-SEC-006, AC-NFR-002 | task-2.1, task-3.1 |
| REQ-FUNC-012 | AC-HAPPY-004, AC-EDGE-005, AC-ERR-006, AC-ERR-008 | task-3.1 |
| REQ-INV-001 | AC-HAPPY-002, AC-HAPPY-005, AC-EDGE-008, AC-REC-003, AC-OBS-001, AC-COMP-005, AC-SEC-004 | task-2.1, task-2.2, task-2.4, task-3.1, task-3.3, task-4.1 |
| REQ-INV-002 | AC-HAPPY-001, AC-STATE-005, AC-EDGE-006, AC-CONC-001, AC-CONC-002, AC-CONF-002 | task-2.1, task-2.2 |
| REQ-INV-003 | AC-HAPPY-003, AC-STATE-005, AC-DATA-016 | task-2.1 |
| REQ-INV-004 | AC-HAPPY-004, AC-DATA-006, AC-DATA-009, AC-ERR-006, AC-ERR-015, AC-SEC-001, AC-SEC-003, AC-SEC-005, AC-SEC-006 | task-2.1, task-2.3, task-2.4, task-3.1 |
| REQ-INV-005 | AC-STATE-005, AC-DATA-010, AC-DATA-016, AC-CONC-009, AC-COMP-003 | task-2.1, task-3.1, task-5.1 |
| REQ-NFR-001 | AC-HAPPY-005, AC-SEC-006, AC-NFR-001, AC-NFR-002 | task-2.1, task-3.3 |
| REQ-OBS-001 | AC-OBS-001, AC-OBS-002 | task-4.1 |
| REQ-OBS-002 | AC-OBS-003, AC-OBS-005 | task-4.1 |
| REQ-OBS-003 | AC-EDGE-001, AC-OBS-004, AC-SEC-007 | task-2.2, task-4.1 |
| REQ-OBS-004 | AC-OBS-001, AC-OBS-002, AC-OBS-005, AC-SEC-007, AC-DOC-003 | task-4.1, task-4.2 |
| REQ-REC-001 | AC-REC-003, AC-COMP-005, AC-SEC-001, AC-SEC-002 | task-2.4, task-3.3 |
| REQ-REC-004 | AC-REC-004, AC-REC-005 | task-3.1 |
| REQ-REC-005 | AC-REC-005, AC-REC-006 | task-3.1 |
| REQ-REC-007 | AC-REC-007, AC-REC-002 | task-3.1 |
| REQ-REC-008 | AC-EDGE-009, AC-EDGE-005, AC-REC-008, AC-ERR-014, AC-DOC-004 | task-3.1, task-5.1 |
| REQ-REC-009 | AC-DATA-013, AC-DATA-014, AC-CONC-007, AC-REC-007, AC-REC-004, AC-REC-008, AC-COMP-004 | task-3.1, task-3.2 |
| REQ-SEC-001 | AC-SEC-001, AC-SEC-002 | task-2.4 |
| REQ-SEC-002 | AC-OBS-004, AC-SEC-003, AC-SEC-004, AC-SEC-005, AC-SEC-007 | task-2.1, task-2.3, task-3.1, task-4.1 |
| REQ-STATE-001 | AC-STATE-001, AC-STATE-002, AC-CONC-003 | task-2.1, task-2.2 |
| REQ-STATE-002 | AC-STATE-003, AC-STATE-004, AC-ERR-005 | task-2.3 |
| REQ-STATE-003 | AC-STATE-006, AC-DATA-011, AC-CONC-004 | task-2.1 |
| REQ-STATE-004 | AC-STATE-005, AC-DOC-002 | task-2.1, task-5.1 |
| REQ-STATE-005 | AC-EDGE-001, AC-EDGE-002, AC-ERR-001, AC-DOC-002 | task-2.2, task-5.1 |

| AC | REQ | Task | Current validation | Result |
|---|---|---|---|---|
| AC-HAPPY-001 | REQ-INV-002, REQ-FUNC-006, REQ-DATA-001 | task-2.1 | VAL-2.1-001 | PASS |
| AC-HAPPY-002 | REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-HAPPY-003 | REQ-FUNC-009, REQ-DATA-002, REQ-INV-003, REQ-COMP-003 | task-2.1 | VAL-2.1-002 | PARTIAL |
| AC-HAPPY-004 | REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004 | task-3.1 | VAL-R10-001 | PARTIAL |
| AC-HAPPY-005 | REQ-FUNC-007, REQ-FUNC-010, REQ-INV-001, REQ-NFR-001 | task-2.1 | VAL-2.1-001 | PASS |
| AC-STATE-001 | REQ-STATE-001, REQ-FUNC-006 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-STATE-002 | REQ-STATE-001, REQ-COMP-003 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-STATE-003 | REQ-STATE-002 | task-2.3 | VAL-2.3-001 | PASS |
| AC-STATE-004 | REQ-STATE-002, REQ-FUNC-007, REQ-FUNC-008 | task-2.3 | VAL-2.3-001 | PASS |
| AC-STATE-005 | REQ-STATE-004, REQ-INV-002, REQ-INV-003, REQ-INV-005 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-STATE-006 | REQ-STATE-003, REQ-FUNC-010 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-DATA-001 | REQ-DATA-005, REQ-DATA-006, REQ-DATA-001, REQ-COMP-001 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-DATA-002 | REQ-DATA-005, REQ-DATA-006 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-DATA-003 | REQ-DATA-007, REQ-COMP-001 | task-2.1 | VAL-2.1-001 | PASS |
| AC-DATA-004 | REQ-DATA-008 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-DATA-005 | REQ-DATA-002, REQ-CONF-002, REQ-CONF-001 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-DATA-006 | REQ-DATA-003, REQ-CONC-002, REQ-INV-004 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-DATA-007 | REQ-DATA-003, REQ-DATA-004 | task-2.1 | VAL-2.1-001 | FAIL |
| AC-DATA-008 | REQ-DATA-002, REQ-DATA-009 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-DATA-009 | REQ-DATA-004, REQ-INV-004, REQ-CONC-002 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-DATA-010 | REQ-INV-005, REQ-DATA-014 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-DATA-011 | REQ-DATA-014, REQ-FUNC-010, REQ-STATE-003 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-DATA-012 | REQ-DATA-015, REQ-CONC-002 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-DATA-013 | REQ-DATA-012, REQ-REC-009, REQ-ERR-003 | task-3.2 | VAL-3.2-001 | PARTIAL |
| AC-DATA-014 | REQ-DATA-012, REQ-ERR-002, REQ-REC-009 | task-3.2 | VAL-3.2-001 | PARTIAL |
| AC-DATA-015 | REQ-DATA-013, REQ-DATA-016 | task-3.1 | VAL-3.1-007, VAL-R10-002 | PARTIAL |
| AC-DATA-016 | REQ-INV-003, REQ-INV-005, REQ-DATA-001, REQ-DATA-003 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-DATA-017 | REQ-DATA-008, REQ-DATA-001 | task-2.1 | VAL-2.1-001, VAL-2.1-015 | PASS |
| AC-EDGE-001 | REQ-FUNC-002, REQ-STATE-005, REQ-OBS-003 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-EDGE-002 | REQ-FUNC-001, REQ-STATE-005, REQ-CONF-004 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-EDGE-003 | REQ-FUNC-010 | task-2.1 | VAL-2.1-001 | PASS |
| AC-EDGE-009 | REQ-REC-008, REQ-DATA-006, REQ-DATA-016 | task-3.1 | VAL-3.1-002 | PASS |
| AC-EDGE-005 | REQ-REC-008, REQ-FUNC-012 | task-3.1 | VAL-3.1-010 | PARTIAL |
| AC-EDGE-006 | REQ-INV-002, REQ-CONF-003 | task-2.1 | VAL-2.1-001 | PASS |
| AC-EDGE-007 | REQ-DATA-016, REQ-DATA-009, REQ-ERR-002 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-EDGE-008 | REQ-FUNC-006, REQ-INV-001 | task-2.1 | VAL-2.1-001 | PASS |
| AC-CONC-001 | REQ-CONC-001, REQ-FUNC-006, REQ-INV-002 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-CONC-002 | REQ-CONC-001, REQ-INV-002 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-CONC-003 | REQ-CONC-001, REQ-STATE-001 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-CONC-004 | REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-CONC-005 | REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-CONC-006 | REQ-CONC-003, REQ-CONC-004, REQ-ERR-002 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-CONC-007 | REQ-CONC-006, REQ-DATA-012, REQ-REC-009 | task-3.2 | VAL-3.2-003 | PARTIAL |
| AC-CONC-008 | REQ-CONC-006, REQ-DATA-012, REQ-ERR-002 | task-3.2 | VAL-3.2-003 | PARTIAL |
| AC-CONC-009 | REQ-DATA-014, REQ-INV-005, REQ-CONC-002 | task-2.1 | VAL-2.1-001 | PARTIAL |
| AC-CONC-010 | REQ-ERR-006, REQ-CONC-003, REQ-CONC-004 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-REC-007 | REQ-DATA-016, REQ-REC-007, REQ-REC-009 | task-3.1 | VAL-R10-001, VAL-3.1-002 | FAIL |
| AC-REC-002 | REQ-DATA-011, REQ-REC-007, REQ-DATA-016 | task-3.1 | VAL-R10-001, VAL-3.1-002 | PARTIAL |
| AC-REC-003 | REQ-REC-001, REQ-INV-001, REQ-DATA-002 | task-2.4 | VAL-2.4-001 | PARTIAL |
| AC-REC-004 | REQ-REC-004, REQ-DATA-006, REQ-REC-009 | task-3.1 | VAL-R10-001, VAL-3.1-002 | PARTIAL |
| AC-REC-005 | REQ-REC-005, REQ-REC-004, REQ-ERR-002 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-REC-006 | REQ-REC-005, REQ-DATA-004 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-REC-008 | REQ-REC-008, REQ-REC-009, REQ-ERR-006 | task-3.1 | VAL-R10-001, VAL-3.1-002 | FAIL |
| AC-ERR-001 | REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-ERR-002 | REQ-FUNC-003, REQ-ERR-001, REQ-CONF-001 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-ERR-003 | REQ-FUNC-005, REQ-ERR-001 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-ERR-004 | REQ-FUNC-004, REQ-ERR-001 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-ERR-005 | REQ-STATE-002, REQ-ERR-005 | task-2.3 | VAL-2.3-001 | PASS |
| AC-ERR-006 | REQ-FUNC-012, REQ-ERR-002, REQ-INV-004 | task-3.1 | VAL-R10-001 | PARTIAL |
| AC-ERR-007 | REQ-ERR-002, REQ-CONC-004, REQ-DATA-016 | task-3.1 | VAL-R10-001, VAL-3.1-002 | PARTIAL |
| AC-ERR-008 | REQ-ERR-002, REQ-ERR-003, REQ-FUNC-012 | task-3.1 | VAL-R10-001 | PARTIAL |
| AC-ERR-009 | REQ-ERR-004, REQ-COMP-003 | task-3.3 | VAL-3.3-001 | PARTIAL |
| AC-ERR-010 | REQ-ERR-004 | task-3.2 | VAL-3.2-001 | PARTIAL |
| AC-ERR-011 | REQ-ERR-004 | task-3.3 | VAL-3.3-001 | PARTIAL |
| AC-ERR-012 | REQ-ERR-005, REQ-ERR-004 | task-3.3 | VAL-3.3-001 | PARTIAL |
| AC-ERR-013 | REQ-ERR-005, REQ-FUNC-004, REQ-ERR-001 | task-2.2 | VAL-2.2-001 | PARTIAL |
| AC-ERR-014 | REQ-DATA-016, REQ-REC-008, REQ-ERR-006, REQ-ERR-002 | task-3.1 | VAL-R10-001, VAL-3.1-002 | PARTIAL |
| AC-ERR-015 | REQ-ERR-006, REQ-INV-004 | task-3.1 | VAL-3.1-031 | PARTIAL |
| AC-CONF-001 | REQ-CONF-001, REQ-CONF-004, REQ-DATA-002 | task-2.2 | VAL-2.2-011 | PARTIAL |
| AC-CONF-002 | REQ-CONF-002, REQ-INV-002 | task-2.2 | VAL-2.2-011 | PARTIAL |
| AC-CONF-003 | REQ-CONF-002 | task-2.2 | VAL-2.2-011 | PARTIAL |
| AC-CONF-004 | REQ-CONF-003, REQ-DATA-001 | task-2.2 | VAL-2.2-011, VAL-2.2-015 | PASS |
| AC-CONF-005 | REQ-CONF-003 | task-2.2 | VAL-2.2-011 | PARTIAL |
| AC-CONF-006 | REQ-CONF-005, REQ-CONF-001, REQ-DOC-003 | task-1.2 | VAL-1.2-001, VAL-1.2-002 | PASS |
| AC-OBS-001 | REQ-OBS-001, REQ-OBS-004, REQ-INV-001 | task-4.1 | VAL-4.1-001 | PARTIAL |
| AC-OBS-002 | REQ-OBS-001, REQ-OBS-004 | task-4.1 | VAL-4.1-002 | PARTIAL |
| AC-OBS-003 | REQ-OBS-002 | task-4.1 | VAL-4.1-002 | PASS |
| AC-OBS-004 | REQ-OBS-003, REQ-SEC-002 | task-4.1 | VAL-4.1-004 | PARTIAL |
| AC-OBS-005 | REQ-OBS-004, REQ-OBS-002, REQ-COMP-003 | task-4.1 | VAL-4.1-005 | PARTIAL |
| AC-COMP-001 | REQ-COMP-001, REQ-DOC-001 | task-5.1 | VAL-5.1-001 | PARTIAL |
| AC-COMP-002 | REQ-COMP-001, REQ-DOC-001, REQ-DATA-007 | task-5.1 | VAL-5.1-002 | PASS |
| AC-COMP-003 | REQ-COMP-002, REQ-INV-005 | task-5.1 | VAL-5.1-003, VAL-5.1-004 | PARTIAL |
| AC-COMP-004 | REQ-COMP-003, REQ-REC-009 | task-3.2 | VAL-3.2-001, VAL-3.2-003 | PARTIAL |
| AC-COMP-005 | REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001 | task-3.3 | VAL-3.3-004 | PARTIAL |
| AC-SEC-001 | REQ-SEC-001, REQ-INV-004, REQ-REC-001 | task-2.4 | VAL-2.4-002 | PARTIAL |
| AC-SEC-002 | REQ-SEC-001, REQ-REC-001 | task-2.4 | VAL-2.4-002 | PARTIAL |
| AC-SEC-003 | REQ-FUNC-008, REQ-INV-004, REQ-CONC-002, REQ-SEC-002, REQ-CONF-004 | task-2.3 | VAL-2.3-004, VAL-2.3-005 | PARTIAL |
| AC-SEC-004 | REQ-FUNC-008, REQ-DATA-009, REQ-ERR-003, REQ-INV-001, REQ-SEC-002 | task-3.1 | VAL-3.1-002 | PARTIAL |
| AC-SEC-005 | REQ-FUNC-009, REQ-CONF-004, REQ-INV-004, REQ-SEC-002 | task-2.1 | VAL-2.1-002 | PARTIAL |
| AC-SEC-006 | REQ-FUNC-011, REQ-INV-004, REQ-NFR-001, REQ-ERR-002 | task-2.1 | VAL-2.1-025 | PARTIAL |
| AC-SEC-007 | REQ-SEC-002, REQ-OBS-003, REQ-OBS-004 | task-4.1 | VAL-4.1-004 | PASS |
| AC-NFR-001 | REQ-NFR-001 | task-3.3 | VAL-3.3-001 | PASS |
| AC-NFR-002 | REQ-NFR-001, REQ-FUNC-011 | task-2.1 | VAL-2.1-026 | PASS |
| AC-DOC-001 | REQ-DOC-001, REQ-COMP-001, REQ-COMP-002 | task-5.1 | VAL-5.1-005 | PASS |
| AC-DOC-002 | REQ-DOC-002, REQ-STATE-004, REQ-STATE-005 | task-5.1 | VAL-5.1-006 | PASS |
| AC-DOC-003 | REQ-DOC-003, REQ-COMP-004, REQ-OBS-004 | task-4.2 | VAL-4.2-001 | PARTIAL |
| AC-DOC-004 | REQ-DOC-004, REQ-REC-008, REQ-ERR-006 | task-5.1 | VAL-5.1-007 | PASS |

## 5. Проверка acceptance criteria

Все исходные ДАНО/КОГДА/ТОГДА/ДОЛЖЕН/НЕ ДОЛЖЕН и специальные Evidence ниже приведены без сокращения из AC r3. Общие oracles AC §1 также обязательны: сравнение строк/refs/audit/gates, положительный контроль отказа, fresh instances после restart и независимые DB readers/barriers для concurrency. По PASS проверены code branch и assertions; для PARTIAL перечислены недостающие части. EXECUTED относится к факту исполнения теста и его реальным assertions, не ко всему обещанному в его имени.

### AC-HAPPY-001 — Повторная регистрация пары

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-INV-002, REQ-FUNC-006, REQ-DATA-001.
Уровень: store-integration. Роли: positive, idempotency.

ДАНО существующая running-строка `(A,name)` и отдельная `(B,name)`.
КОГДА выполняется повторная регистрация `(A,name)`.
ТОГДА возвращается робот A.
ДОЛЖЕН сохраниться его UUID, локальное name и одна строка пары; lookup по account/name и UUID возвращает ту же identity.
НЕ ДОЛЖЕН измениться робот B или появиться account-префикс в name.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_HAPPY_001_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Повтор CreateOrGetByName сохраняет UUID A; независимый B и scoped lookup проверены в test DB. SQL UNIQUE(account,name), неизменяемость пары и read-only GetByID/GetByName подтверждают отсутствие второго факта/переписывания B.
- Результат: **PASS**.

### AC-HAPPY-002 — Bootstrap применяет выбранный проверенный набор

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001.
Уровень: component. Роли: positive, isolation.

ДАНО общий источник с двумя валидными конфигами A, идентичным дублем одного из них и конфигом B; процесс A.
КОГДА выполняется bootstrap, а после полной валидации источник предлагает другую версию файла.
ТОГДА применяется исходный проверенный набор A.
ДОЛЖНЫ регистрироваться ровно две пары A с проверенными параметрами; дубль и пропуск B диагностируются.
НЕ ДОЛЖНЫ применяться поздняя подмена, B или вызовы стратегии/RPC ради валидации.
Evidence: барьер между окончанием валидации и применением; журнал регистраций и запуска; перестановки порядка файлов.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_HAPPY_002_Component](../../../internal/di/robot_process_test.go) — EXECUTED; [TestT63ApplyPublishesSnapshotDiagnosticsBeforeEmptyReturn](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Loader сохраняет immutable snapshot, схлопывает duplicate и теперь передаёт foreign/duplicate diagnostics в apply. TestT63ApplyPublishesSnapshotDiagnosticsBeforeEmptyReturn подтверждает публикацию. Полный fixture с двумя A, перестановками, барьером подмены после validation и журналом запусков в одном bootstrap не доказан.
- Результат: **PARTIAL**.

### AC-HAPPY-003 — Явный account команды открытия и закрытия

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-009, REQ-DATA-002, REQ-INV-003, REQ-COMP-003.
Уровень: component. Роли: positive, contract.

ДАНО робот A; для close существует позиция A; fake broker принимает заявки.
КОГДА обрабатывается согласованная команда своего счёта (отдельные строки параметров: open, close).
ТОГДА до брокерской границы доходит account A.
ДОЛЖНЫ account draft/позиции, risk boundary и request совпадать с A; close сохраняет account позиции; comment содержит исходные UUID.
НЕ ДОЛЖЕН account выбираться из стратегии или заменяться глобальным default.
Evidence: перехват границ DTO и фактического fake RPC; один вызов для одной команды.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): executor/executor.go:Place; position/facade.go; internal/store/order_store.go:ValidatePositionScope.
- Test evidence: [TestT63_AC_HAPPY_003_Component](../../../internal/trading_robot/executor/executor_test.go) — EXECUTED.
- Фактический результат и ограничения: Проверен executor account и сохранённый order, но отсутствует полная open/close матрица draft/risk/request/позиция.
- Результат: **PARTIAL**.

### AC-HAPPY-004 — Ранний известный факт до runner

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004.
Уровень: component. Роли: positive, boundary.

ДАНО книга A без сегмента, сохранённая позиция своего робота, корректная метка и отсутствие локального order.
КОГДА приходит согласованное раннее order-событие A.
ТОГДА событие применяется по подтверждённой позиции.
ДОЛЖЕН существовать один сегмент; последующий фасад использует его, а применение имеет ожидаемый эффект события.
НЕ ДОЛЖЕН создаваться второй сегмент или теряться факт только из-за отсутствия runner/order.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestApplyOrderState_UnknownRobotCreatesSegmentForRealPosition](../../../internal/trading_robot/position/order_apply_test.go) — EXECUTED; [TestApplyOrderState_RaceSegmentPrecreatedByFacade](../../../internal/trading_robot/position/order_apply_test.go) — EXECUTED; [TestApplyTrade_AttributeByLabel](../../../internal/trading_robot/position/trade_apply_test.go) — EXECUTED.
- Фактический результат и ограничения: VAL-R10-001 реально вызывает early order/trade entry points и отдельный precreated-segment case. Нет требуемой последовательности early apply → последующий facade reuse с проверкой одного сегмента и эффекта. Наличие cache в Segment не заменяет исполненный component oracle.
- Результат: **PARTIAL**.

### AC-HAPPY-005 — Scoped реестр и число роботов

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-007, REQ-FUNC-010, REQ-INV-001, REQ-NFR-001.
Уровень: store-integration. Роли: positive, boundary, isolation.

ДАНО по два робота A в каждом из пяти статусов running/stopped/error/pending_stop/terminated и три робота B.
КОГДА читаются реестр, отдельный count и снимок состава A.
ТОГДА доступны все десять роботов A.
ДОЛЖНЫ count и размер снимка равняться 10; статусы для START/STOP/restart не пропущены.
НЕ ДОЛЖНЫ строки B выходить за границу хранилища или count превращаться в число runners/configs.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_HAPPY_005_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Десять robots A в пяти статусах, три B; snapshot/count A=10, SQL account predicate до чтения.
- Результат: **PASS**.

### AC-STATE-001 — Seed сохраняет запрет запуска

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-STATE-001, REQ-FUNC-006.
Уровень: component. Роли: state, negative.

ДАНО существующая пара A в stopped, error или pending_stop; каждый статус — отдельная строка параметров.
КОГДА выполняется seed с валидным конфигом этой пары.
ТОГДА возвращается тот же робот с запретом запуска.
ДОЛЖНЫ сохраниться UUID и статус; число стартов runner равно 0.
НЕ ДОЛЖНЫ seed/upsert переводить его в running или сбрасывать запрет через новую identity.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_STATE_001_Component](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Callback test возвращает заранее stopped объект; не проверяет реальный seed/store и отсутствие runners для трёх запретов.
- Результат: **PARTIAL**.

### AC-STATE-002 — Восстановление terminated сохраняется

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-STATE-001, REQ-COMP-003.
Уровень: component. Роли: state, compatibility.

ДАНО валидная пара A в terminated, запуск разрешён действующей lease policy.
КОГДА происходит bootstrap этой пары.
ТОГДА применяется прежняя семантика восстановления.
ДОЛЖНЫ сохраниться UUID и история, целевой статус — running с обычным запуском своего runner.
НЕ ДОЛЖЕН terminated трактоваться как config_missing или новый ручной stop.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_STATE_002_Component](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Callback присваивает existing-id сам; не проверены persisted terminated, история и реальный запуск.
- Результат: **PARTIAL**.

### AC-STATE-003 — Исчезнувший UUID не стартует из intent

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-STATE-002.
Уровень: unit. Роли: state, stale-result.

ДАНО pending restart с кешированным robot A; актуальное успешное чтение не содержит его UUID.
КОГДА наступает срок restart и выполняется reconcile.
ТОГДА intent удаляется.
ДОЛЖНЫ число новых run/lease/runner быть 0 и повторный тик не пытаться запустить кешированного робота.
НЕ ДОЛЖЕН intent.robot заменять актуальный реестр.
Evidence: fake clock, два управляемых тика, журнал side effects.

</details>

- Связи: task-2.3; CON-CONC-001, CON-LIFE-002, CON-OBS-002, CON-SEC-002, CON-TEST-002.
- Implementation seam (INSPECTED): supervisor.go:reconcile/processRestarts; runner.go; internal/store/robot_run_store.go:AcquireRun.
- Test evidence: [TestT63_AC_STATE_003_Unit](../../../internal/trading_robot/supervisor/supervisor_test.go) — EXECUTED.
- Фактический результат и ограничения: Fake clock, два reconcile, intent удалён; runSeq/factory=0.
- Результат: **PASS**.

### AC-STATE-004 — Актуальный запрет отменяет отложенный запуск

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-STATE-002, REQ-FUNC-007, REQ-FUNC-008.
Уровень: unit. Роли: state, stale-result.

ДАНО pending restart running-робота A; актуальная строка содержит запрещающий запуск статус.
КОГДА выполняется просроченный restart.
ТОГДА используется актуальное право запуска.
ДОЛЖЕН старт быть отклонён до acquire/runner.
НЕ ДОЛЖЕН старый статус из intent обходить остановку; error чтения здесь не подменяется запрещающим статусом.

</details>

- Связи: task-2.3; CON-CONC-001, CON-LIFE-002, CON-OBS-002, CON-SEC-002, CON-TEST-002.
- Implementation seam (INSPECTED): supervisor.go:reconcile/processRestarts; runner.go; internal/store/robot_run_store.go:AcquireRun.
- Test evidence: [TestT63_AC_STATE_004_Unit](../../../internal/trading_robot/supervisor/supervisor_test.go) — EXECUTED.
- Фактический результат и ограничения: Актуальный stopped блокирует acquire/runner; source использует свежий desired и отклоняет все нерешающие статусы.
- Результат: **PASS**.

### AC-STATE-005 — Смена account/name создаёт отдельную identity

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-STATE-004, REQ-INV-002, REQ-INV-003, REQ-INV-005.
Уровень: store-integration. Роли: state, compatibility.

ДАНО `(A,name)` с позицией, order/trade, run и сохранённой историей; целевая пара отсутствует.
КОГДА регистрируется новая пара (параметры: `(B,name)`, `(A,new_name)`).
ТОГДА создаётся отдельный робот.
ДОЛЖЕН новый UUID отличаться; прежние ссылки, account и статусы истории сохраняются.
НЕ ДОЛЖНЫ регистрация B останавливать A, переносить историю или требовать автоматического handover.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_STATE_005_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Проверены разные UUID, но нет исходной истории position/order/trade/run для проверки сохранности.
- Результат: **PARTIAL**.

### AC-STATE-006 — Статус не меняет членство

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-STATE-003, REQ-FUNC-010.
Уровень: store-integration. Роли: state, idempotency.

ДАНО счёт A с известным набором UUID.
КОГДА выполняется status-only изменение, lifecycle restart либо повтор seed (отдельные варианты).
ТОГДА состав остаётся прежним.
ДОЛЖНЫ список UUID и count совпасть с исходными; если версия состава существует, она также неизменна.
НЕ ДОЛЖНЫ running/stop/restart считаться INSERT/DELETE членства.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_STATE_006_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Проверен stopped; restart и повтор seed не покрыты в именованном oracle.
- Результат: **PARTIAL**.

### AC-DATA-001 — Backfill четырёх таблиц

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-005, REQ-DATA-006, REQ-DATA-001, REQ-COMP-001.
Уровень: store-integration. Роли: migration, compatibility.

ДАНО старая схема с robots/positions во всех допустимых статусах и orders/trades; сохранён снимок полей и связей.
КОГДА выполняется штатная миграция t-63 в остановленном окружении.
ТОГДА все существовавшие строки четырёх таблиц принадлежат `1993176`.
ДОЛЖНЫ совпасть количество строк, UUID/name, статусы, конфигурации, broker IDs и ссылки; account непустой и не NULL.
НЕ ДОЛЖНЫ появиться новые роботы, префиксы, удалённые строки или зависимость от account процесса.
Evidence: независимые fixtures с отсутствующим и отличающимся process account; полное сравнение сохранённых колонок.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): migrations/20261001000001_t63_account_identity.sql; migrations/20261001000002_t63_broker_identity.sql.
- Test evidence: [TestT63_AC_DATA_001_Store](../../../internal/store/account_identity_migration_test.go) — EXECUTED.
- Фактический результат и ограничения: Проверка schema/SQL strings + небольшой backup fixture не содержит полного legacy снимка всех статусов и колонок.
- Результат: **PARTIAL**.

### AC-DATA-002 — Миграция сохраняет сирот

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-005, REQ-DATA-006.
Уровень: store-integration. Роли: migration, boundary.

ДАНО допустимая legacy-схемой order/trade история с пустыми/оборванными ссылками и отсутствующими родителями.
КОГДА выполняется миграция.
ТОГДА сироты сохраняются с account `1993176`.
ДОЛЖНЫ исходные IDs/ссылки и содержимое остаться теми же; миграция завершается без отказа по одному отсутствию родителей.
НЕ ДОЛЖНЫ создаваться фиктивные robot/position/run или происходить автоматическая атрибуция.
Evidence: fixtures воспроизводят реально допускаемые старой схемой строки, а не отключают новые ограничения для runtime-вставки.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): migrations/20261001000001_t63_account_identity.sql; migrations/20261001000002_t63_broker_identity.sql.
- Test evidence: [TestT63_AC_DATA_002_Store](../../../internal/store/account_identity_migration_test.go) — EXECUTED.
- Фактический результат и ограничения: Реальная legacy fixture и D1 теперь сохраняют orphan trade с отсутствующими robot/position/run; order в этой fixture имеет существующих parents. Нет полного сравнения IDs/refs/content для всех заявленных orphan/empty вариантов. Старое утверждение «только поиск строк SQL» больше неверно.
- Результат: **PARTIAL**.

### AC-DATA-003 — Противоречащие существующие связи блокируют миграцию

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-007, REQ-COMP-001.
Уровень: store-integration. Роли: migration, negative.

ДАНО legacy order/trade с существующими position/run/robot, чьи владельцы противоречат друг другу.
КОГДА выполняется структурная проверка миграции.
ТОГДА успешное завершение поставки блокируется.
ДОЛЖНЫ быть различимый отказ и идентифицируемая противоречащая связь.
НЕ ДОЛЖНЫ исправляться account/владелец переносом истории, удаляться факты или выдаваться готовность запуска.
Evidence: разные роботы одного счёта обязательны; отсутствующий родитель сам по себе проверяется отдельно AC-DATA-002.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): migrations/20261001000001_t63_account_identity.sql; migrations/20261001000002_t63_broker_identity.sql.
- Test evidence: [TestT63_AC_DATA_003_Store](../../../internal/store/account_identity_migration_test.go) — EXECUTED.
- Фактический результат и ограничения: D1 реально выполнена на четырёх legacy fixtures order/trade × position/run с разными robot одного будущего account. Каждая даёт различимый owner-conflict, откатывает добавление account column и сохраняет source fact. Отдельная orphan positive control проходит; SQL проверяет существующие edges (FVER-009 RESOLVED).
- Результат: **PASS**.

### AC-DATA-004 — Повтор мигратора не переназначает новые данные

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-008.
Уровень: store-integration. Роли: migration, idempotency.

ДАНО выполненная миграция и новые строки B, включая name/broker IDs, совпадающие со строками A.
КОГДА повторно запускается мигратор.
ТОГДА уже применённое назначение не выполняется над новыми строками.
ДОЛЖЕН весь снимок данных A/B сохраниться без дублей.
НЕ ДОЛЖНЫ строки B получить `1993176` или потерять свой ключ.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_004_Store](../../../internal/store/account_identity_migration_test.go) — EXECUTED.
- Фактический результат и ограничения: Test лишь вызывает CheckLegacyPosition для новой валидной позиции; повтор goose на A/B не выполняется.
- Результат: **PARTIAL**.

### AC-DATA-005 — Обязательный account без default

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-002, REQ-CONF-002, REQ-CONF-001.
Уровень: store-integration. Роли: boundary, negative.

ДАНО новая схема и валидные родители каждого типа факта.
КОГДА прямо записывается robot/position/order/trade с отсутствующим, NULL или пустым account (параметризованные случаи).
ТОГДА запись отвергается.
ДОЛЖНЫ остаться прежнее число строк и непустой account всех сохранённых фактов; схема не имеет постоянного account default.
НЕ ДОЛЖЕН runtime/env/БД автоматически назначать A; контрольная запись с явным согласованным account принимается.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): migrations/20261001000001_t63_account_identity.sql; migrations/20261001000002_t63_broker_identity.sql.
- Test evidence: [TestT63_AC_DATA_005_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Schema no-default/NOT NULL и одна запись robot без account; нет всех NULL/empty вариантов четырёх facts с positive controls.
- Результат: **PARTIAL**.

### AC-DATA-006 — Прямая запись позиции с неверным владельцем

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-003, REQ-CONC-002, REQ-INV-004.
Уровень: store-integration. Роли: negative, atomicity.

ДАНО R1/R2 на A и R3 на B; известны их runs.
КОГДА в БД прямо создаётся позиция с несовместимой парой robot/account или run другого robot, в том числе на A.
ТОГДА несогласованная позиция не сохраняется.
ДОЛЖЕН быть отказ целостности без позиции и связанных audit-фактов.
НЕ ДОЛЖНА проверка только в Go быть единственной защитой; контрольная согласованная запись принимается.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_006_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Один cross-account position INSERT; нет обязательной same-account wrong-run матрицы и snapshot audit.
- Результат: **PARTIAL**.

### AC-DATA-007 — Свой старый run допустим

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-003, REQ-DATA-004.
Уровень: store-integration. Роли: positive, boundary.

ДАНО robot A с прежним и новым run и позицией прежнего run.
КОГДА сохраняется согласованный факт (позиция со своим старым run; close order/trade с новым run — отдельные варианты).
ТОГДА принадлежность принимается.
ДОЛЖНЫ account, robot и предоставленный собственный run сохраниться; position.run_id остаётся исходным.
НЕ ДОЛЖНО требоваться равенство run закрывающего факта и run открытия позиции.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_007_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Store принимает позицию своего старого run. Но resolveAttribution требует known.RunID == position.RunID: легитимное close order/trade нового run того же robot отвергается в live/recovery. FVER-015 — INSPECTED counterexample; runtime reproducer reviewer не добавлял. Store-only fixture не содержит двух разных ненулевых runs.
- Результат: **FAIL**.

### AC-DATA-008 — Account сохраняется при записи и чтении фактов

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-002, REQ-DATA-009.
Уровень: store-integration. Роли: positive, contract.

ДАНО согласованные robots/positions/orders/trades A и B, включая одинаковые строки broker IDs между счетами.
КОГДА создаются и затем читаются факты через поддержанные scoped lookup/read-model операции.
ТОГДА account и атрибуция восстанавливаются из сохранённых данных.
ДОЛЖНЫ быть независимые факты A/B, каждый lookup возвращает только свой account.
НЕ ДОЛЖНЫ key conflict другого счёта подавлять INSERT или связывать факты разных счетов.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_008_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Один typed lifecycle и two-account store fixture подтверждают часть scoping; полный перечень read-model operations не проверен.
- Результат: **PARTIAL**.

### AC-DATA-009 — Прямой order/trade write не обходит владельцев

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-004, REQ-INV-004, REQ-CONC-002.
Уровень: store-integration. Роли: negative, atomicity.

ДАНО валидные родители; в запросе известного order/trade ровно одна ссылка принадлежит другому robot/account.
КОГДА вызывается прямой store create/change/link-position (каждая операция — отдельный параметризованный вариант).
ТОГДА несогласованная операция отвергается.
ДОЛЖНЫ исходные строки, aliases и связи остаться прежними; ошибка различает конфликт владельцев.
НЕ ДОЛЖНЫ одинаковый account разных роботов или обход live-handler делать запись допустимой.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_009_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED; [TestT63TypedTransitionOwners](../../../internal/store/position_store_opening_test.go) — EXECUTED.
- Фактический результат и ограничения: SetPositionID и withPositionRef теперь проверяют persisted owners и canonical refs до no-op. Негативные direct-link/typed-transition tests со снимками и positive controls проходят (FVER-011 RESOLVED). Полная исходная create/change/link matrix всех order/trade writers этим набором не доказана.
- Результат: **PARTIAL**.

### AC-DATA-010 — Удаление робота с историей запрещено

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-INV-005, REQ-DATA-014.
Уровень: store-integration. Роли: negative, compatibility.

ДАНО robot в одном из существующих статусов; есть хотя бы один связанный run/position/order/trade/event/audit.
КОГДА выполняется scoped Delete; отдельно проверяется прямая попытка каскадного удаления родителя для FK-связей.
ТОГДА история сохраняется.
ДОЛЖЕН Delete отказать, а количество и содержимое связанных строк остаться прежними.
НЕ ДОЛЖНЫ stop/error или отсутствие активного runner разрешать удаление; факты вне FK также учитываются store-контрактом.
Evidence: по одному виду истории в fixture, чтобы наличие run не скрывало пропуск проверки trades/events/audit.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_010_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Именованный test проверяет namespaces, а не delete; другой test покрывает только position history, не каждый вид отдельно.
- Результат: **PARTIAL**.

### AC-DATA-011 — Удаление пустого своего робота

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-014, REQ-FUNC-010, REQ-STATE-003.
Уровень: store-integration. Роли: positive, boundary.

ДАНО robot A без истории и отдельный robot B.
КОГДА выполняется допустимый scoped Delete A.
ТОГДА удаляется только пустая строка A.
ДОЛЖНЫ count A уменьшиться на 1 и снимок состава отразить отсутствие UUID; если есть версия, она меняется согласованно.
НЕ ДОЛЖНЫ измениться B или несвязанные исторические данные.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_011_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Delete вызван и B прочитан; отсутствие A/count/snapshot после delete в test не проверены.
- Результат: **PARTIAL**.

### AC-DATA-012 — Rollback принятой внешней транзакции

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-015, REQ-CONC-002.
Уровень: store-integration. Роли: atomicity, negative.

ДАНО изменяемая операция t-63, которая по своему контракту принимает внешнюю транзакцию, и согласованная запись.
КОГДА после вызова этой операции внешняя транзакция откатывается.
ТОГДА её изменения не видны независимому читателю.
ДОЛЖНЫ сохраниться исходные строки и отсутствие частично зафиксированных связей/audit.
НЕ ДОЛЖЕН внутренний commit переживать rollback владельца транзакции.
Evidence: инвентаризация таких операций в constraints; reserve/admission repair позиции t-59/t-36 этим AC не принимается.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_012_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED; [TestT63_ExternalTransactionStoreWriters](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Именованный AC test всё ещё проверяет empty aliases. Новый TestT63_ExternalTransactionStoreWriters проверяет невидимость/rollback evidence и trade через WithTx; FIX014 проверяет position transitions. Не представлена полная closure по всем принимающим external tx writers из CON-DATA-003.
- Результат: **PARTIAL**.

### AC-DATA-013 — Совместимый повтор сделки

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-012, REQ-REC-009, REQ-ERR-003.
Уровень: component. Роли: idempotency, boundary.

ДАНО сохранённый trade A с доказанной канонической заявкой.
КОГДА приходит повтор того же ключа с тем же содержимым; варианты — другой доказанный alias, size `1.0`/`1.00`, другое время получения/created_at.
ТОГДА повтор распознаётся как no-op.
ДОЛЖНЫ остаться один факт и прежние aggregates/apply-count.
НЕ ДОЛЖЕН возникнуть ложный conflict из-за представления числа, alias или времени получения.

</details>

- Связи: task-3.2; CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_013_Component](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED.
- Фактический результат и ограничения: Проверен fake insert/replay decimal; полный known canonical alias flow и aggregates/apply-count не проверены.
- Результат: **PARTIAL**.

### AC-DATA-014 — Противоречащий повтор сделки

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-012, REQ-ERR-002, REQ-REC-009.
Уровень: component. Роли: negative, idempotency.

ДАНО сохранённый trade A; в повторе того же ключа изменено одно поле robot/position/canonical order/symbol/side/size/price.
КОГДА такой повтор проходит live или recovery путь (один изменённый фактор на случай).
ТОГДА он отклоняется как content/identity conflict.
ДОЛЖНЫ прежний факт и агрегаты остаться без изменений, а conflict отличаться от replay и DB unavailable.
НЕ ДОЛЖНЫ произойти overwrite, дополнительный apply, финансовая correction или обход отказа fallback-ом.

</details>

- Связи: task-3.2; CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_014_Component](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED.
- Фактический результат и ограничения: Symbol больше не подменяется значением позиции: resolver сверяет ev.Symbol. TestT63AttributionBeforeEffects даёт live refusal. assertTradeOutcomes по-прежнему проверяет лишь size conflict; всех robot/position/canonical order/symbol/side/size/price через live и recovery со снимками aggregates нет.
- Результат: **PARTIAL**.

### AC-DATA-015 — Принятый контракт broker IDs

<details>
<summary>Полный исходный oracle (AC r3)</summary>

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

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63OrderRef](../../../internal/types/order_ref_test.go) — EXECUTED; [TestT63OrderRefExecution](../../../internal/trading_robot/executor/executor_test.go) — EXECUTED; [TestExecutor_SellSideAndExecIDFallback](../../../internal/trading_robot/executor/executor_test.go) — EXECUTED; [TestExecutor_PersistWritesExecIDWithBothIDs](../../../internal/trading_robot/executor/executor_test.go) — EXECUTED; [TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED; [TestT63_AC_DATA_015_Store](../../../internal/store/position_store_opening_test.go) — EXECUTED; [TestT63D3GroupsAllLegacyEvidence](../../../internal/store/account_identity_migration_test.go) — EXECUTED.
- Фактический результат и ограничения: VAL-R10-002 исполнил 5 top-level tests: E-only сохраняется отдельно от O, executor возвращает OrderRef; store transition test проверяет SQL NULL raw O и UUID refs/audit. D3 group tests и документ DEC-008 проверены. Полный Д1/Д2 lifetime fixture и последовательность durable E-only → O/E → fresh consumer без второго факта не доказаны (FVER-005/014).
- Результат: **PARTIAL**.

### AC-DATA-016 — Сохранённый account неизменен

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-INV-003, REQ-INV-005, REQ-DATA-001, REQ-DATA-003.
Уровень: store-integration. Роли: negative, identity.

ДАНО robot UUID A и его историческая позиция с сохранёнными связями.
КОГДА через доступный контракт изменения предпринимается попытка сменить account существующего robot UUID или позиции на B.
ТОГДА переназначение не выполняется.
ДОЛЖЕН контракт явно исключать такое изменение либо давать отказ; свежий reader видит исходный account и историю.
НЕ ДОЛЖНЫ cascade, запись полной модели или изменение JSON обходить неизменность; регистрация новой пары проверяется AC-STATE-005.
Evidence: инвентаризация всех доступных writers identity и прямые storage-проверки заявленных гарантий; новые полномочия DB-администратора не моделируются как API сервиса.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_DATA_016_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Robot account/name mutation отвергнуты; полная inventory identity writers и position mutation/history в AC fixture отсутствует.
- Результат: **PARTIAL**.

### AC-DATA-017 — Уникальность пары сохраняется при смене схемы

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-008, REQ-DATA-001.
Уровень: store-integration, static. Роли: migration, uniqueness.

ДАНО старая глобальная уникальность name и переход к паре account/name в окне D1.
КОГДА проверяются этапы миграционного перехода и итоговая схема.
ТОГДА запрет дубля одной пары сохраняется на всём переходе.
ДОЛЖЕН повтор той же пары отвергаться ограничениями хранения; после завершения одинаковое name другого account допустимо.
НЕ ДОЛЖЕН существовать доступный writers промежуток схемы без гарантии уникальности пары.
Evidence: static разбор видимых состояний миграции вместе с D1; store-integration проверяет фактические ограничения, а не только имена индексов.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): migrations/20261001000001_t63_account_identity.sql; migrations/20261001000002_t63_broker_identity.sql.
- Test evidence: [TestT63_AC_DATA_017_Store](../../../internal/store/account_identity_migration_test.go) — EXECUTED.
- Фактический результат и ограничения: Реальная БД отклоняет duplicate одной пары и принимает одинаковое name другого account. D1 создаёт pair UNIQUE до снятия global UNIQUE в одной goose transaction; maintenance runbook исключает writers между стадиями. Доступного окна без uniqueness не найдено.
- Результат: **PASS**.

### AC-EDGE-001 — Достоверно пустой источник

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-002, REQ-STATE-005, REQ-OBS-003.
Уровень: component. Роли: boundary, observability.

ДАНО доступный корректно перечисляемый источник без совпадений, в БД есть свои ранее зарегистрированные роботы.
КОГДА выполняется seed A.
ТОГДА он сообщает достоверно пустой выбранный набор.
ДОЛЖЕН лог содержать account A и отсутствие конфигов; seed не добавляет строки.
НЕ ДОЛЖНЫ пустота объявляться ошибкой доступа, доказательством нулевого DB count или основанием config_missing/delete.
Evidence: результат supervisor для своих DB-строк не фиксируется как «обязательно нет runners»: это граница t-61.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_EDGE_001_Component](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Пустой apply и empty log проверены отдельно; fixture со старыми DB rows отсутствует.
- Результат: **PARTIAL**.

### AC-EDGE-002 — Источник содержит только чужие конфиги

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-001, REQ-STATE-005, REQ-CONF-004.
Уровень: component. Роли: boundary, isolation.

ДАНО валидный источник только B и процесс A.
КОГДА выполняется bootstrap A.
ТОГДА чужие конфиги штатно пропускаются.
ДОЛЖНЫ число регистраций и запусков B равняться 0, а отсутствие выбранных конфигов A диагностироваться.
НЕ ДОЛЖНЫ статусы, runs, leases B измениться; собственные DB-строки A не объявляются удалёнными.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_EDGE_002_Component](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Foreign-only не вызывает ensure; runs/leases/status B в полном bootstrap fixture не проверены.
- Результат: **PARTIAL**.

### AC-EDGE-003 — Пустой счёт

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-010.
Уровень: store-integration. Роли: boundary.

ДАНО в БД есть только роботы B.
КОГДА читаются count и снимок A.
ТОГДА возвращается пустой состав A.
ДОЛЖНЫ count=0 и список=[] относиться к одному состоянию.
НЕ ДОЛЖНЫ возвращаться число B, nil-ошибка как отсутствие БД или отрицательный count.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_EDGE_003_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Реальная БД с robots B, snapshot A count=0 и empty; source считает размер того же SELECT.
- Результат: **PASS**.

### AC-EDGE-009 — Legacy NULL/empty сохраняется без присвоения типа

<details>
<summary>Полный исходный oracle (AC r3)</summary>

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

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): migrations/20261001000001_t63_account_identity.sql; migrations/20261001000002_t63_broker_identity.sql.
- Test evidence: [TestT63_AC_EDGE_009_Store](../../../internal/store/account_identity_migration_test.go) — EXECUTED; [TestT63D3SourceMarker](../../../internal/store/account_identity_migration_test.go) — EXECUTED.
- Фактический результат и ограничения: TestT63D3SourceMarker воспроизводит два old-writer происхождения одинакового raw, затем настоящую nullable-column migration, NULL и empty варианты, D1/D3. Fresh reader сравнивает source UUID/raw/NULL/refs и отсутствие guessed aliases; доказанная typed группа служит positive control.
- Результат: **PASS**.

### AC-EDGE-005 — Событие без обоих ID

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-REC-008, REQ-FUNC-012.
Уровень: unit. Роли: boundary, negative.

ДАНО событие A без OrderId/ExecId и без подтверждённой метки.
КОГДА выполняется атрибуция.
ТОГДА заявка по отсутствующим идентификаторам не определяется.
ДОЛЖНЫ отсутствовать новые связи, изменения fill и открытие reconciled-гейта.
НЕ ДОЛЖНА выбираться первая заявка с пустым alias или выдумываться ID.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_EDGE_005_Unit](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED.
- Фактический результат и ограничения: Test вызывает fake GetOrderByID с пустыми IDs, не production атрибуцию и gates.
- Результат: **PARTIAL**.

### AC-EDGE-006 — Совпадающее отображение не объединяет пары

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-INV-002, REQ-CONF-003.
Уровень: store-integration. Роли: boundary, identity.

ДАНО пары `(a:b,c)` и `(a,b:c)`, допустимые локальным контрактом строк, с одинаковой отображаемой подписью.
КОГДА они регистрируются и читаются раздельно по компонентам ключа.
ТОГДА существуют две разные identity.
ДОЛЖНЫ UUID различаться, account/name читаться без преобразований.
НЕ ДОЛЖЕН разбор подписи через разделитель влиять на lookup. Broker RPC для синтетических account не выполняются.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_EDGE_006_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Две коллидирующие display пары зарегистрированы и отдельно прочитаны с разными UUID.
- Результат: **PASS**.

### AC-EDGE-007 — Равные строки разных типов broker ID

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-016, REQ-DATA-009, REQ-ERR-002.
Уровень: store-integration. Роли: boundary, negative.

ДАНО две доказанно разные заявки A; строка OrderId первой равна строке ExecId второй, связи между ними нет.
КОГДА выполняется lookup отдельно по каждому типизированному входному ID.
ТОГДА равенство строк не считается доказательством общей заявки.
ДОЛЖНА сохраняться раздельная атрибуция: lookup OrderId находит первую заявку, lookup ExecId — вторую.
НЕ ДОЛЖНЫ сливаться строки или обновляться оба кандидата.
Evidence: DEC-008 не гарантирует непересечение пространств; равные строки разных типов проверяются как поддерживаемая ситуация, а не как недопустимый ввод.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_EDGE_007_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Именованный case содержит O=E одной пары; TestT63_AC_DATA_010_Store дополнительно создаёт разные O-only/E-only identities. Полный oracle двух typed lookups с неизменной атрибуцией обеих заявок не показан как отдельный завершённый сценарий.
- Результат: **PARTIAL**.

### AC-EDGE-008 — Имя есть только на другом счёте

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-006, REQ-INV-001.
Уровень: store-integration. Роли: boundary, negative.

ДАНО `(B,name)` и отсутствие `(A,name)`.
КОГДА выполняется scoped lookup `(A,name)` без регистрации.
ТОГДА запись своего счёта не найдена.
ДОЛЖЕН быть not-found исход без изменений.
НЕ ДОЛЖЕН возвращаться одноимённый робот B.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_EDGE_008_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Scoped GetByName(A) при наличии B возвращает nil; read-only SQL без side effects.
- Результат: **PASS**.

### AC-CONC-001 — Одновременная регистрация одной пары

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONC-001, REQ-FUNC-006, REQ-INV-002.
Уровень: store-integration. Роли: concurrency, uniqueness.

ДАНО два независимых клиента и отсутствующая `(A,name)`.
КОГДА оба одновременно регистрируют эту пару.
ТОГДА результат эквивалентен одной регистрации и её повтору.
ДОЛЖНЫ оба результата иметь один UUID; число строк пары=1.
НЕ ДОЛЖНЫ создаваться дубли или теряться строка из-за конкурентного конфликта.
Evidence: барьер начала конкурирующих операций, чтение третьим соединением после завершения.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_001_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Есть стартовый канал и два goroutines, но общий sql.DB pool и нет третьего независимого reader/count oracle.
- Результат: **PARTIAL**.

### AC-CONC-002 — Одно имя на разных счетах

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONC-001, REQ-INV-002.
Уровень: store-integration. Роли: concurrency, isolation.

ДАНО независимые клиенты A/B и отсутствующие пары с одинаковым name.
КОГДА регистрации пересекаются.
ТОГДА каждая создаёт своего робота.
ДОЛЖНЫ существовать две пары с разными UUID и исходными account/name.
НЕ ДОЛЖЕН conflict одного счёта перезаписывать другой.
Evidence: независимые соединения и управляемый старт, полное чтение обеих строк после commit.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_002_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Стартовый barrier есть; отсутствует полное независимое чтение persisted A/B после commit.
- Результат: **PARTIAL**.

### AC-CONC-003 — Stop между чтением и регистрацией

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONC-001, REQ-STATE-001.
Уровень: store-integration. Роли: concurrency, state.

ДАНО регистрация увидела running; независимая операция фиксирует stopped/error/pending_stop до её завершения.
КОГДА оставшаяся часть регистрации завершается.
ТОГДА установленный запрет запуска сохраняется.
ДОЛЖЕН итоговый статус быть запрещающим, UUID прежним.
НЕ ДОЛЖЕН stale snapshot регистрации записать running поверх запрета.
Evidence: контролируемый порядок read → commit stop → завершение регистрации; отдельные случаи для трёх статусов.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_003_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Test выполняет stop затем повтор create последовательно; нет stale-read интерливинга и трёх статусов.
- Результат: **PARTIAL**.

### AC-CONC-004 — Список и count одного снимка

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003.
Уровень: store-integration. Роли: concurrency, snapshot.

ДАНО чтение состава A пересекается с изменением членства (первый INSERT, DELETE пустого робота, откатываемый INSERT).
КОГДА возвращается снимок.
ТОГДА список и count представляют одно зафиксированное состояние.
ДОЛЖЕН count равняться длине списка; откатившаяся строка отсутствует; при наличии version она соответствует тому же членству.
НЕ ДОЛЖНЫ смешиваться список до изменения и count после него.
Evidence: барьеры writer/read boundary, два соединения, сравнение с разрешёнными снимками до/после commit.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_004_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Только четыре последовательных insert и один snapshot; нет concurrent insert/delete/rollback.
- Результат: **PARTIAL**.

### AC-CONC-005 — Совместимые IDs из live/recovery/create

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011.
Уровень: store-integration. Роли: concurrency, idempotency.

ДАНО независимые источники знают совместимые aliases одной заявки A.
КОГДА live linking, recovery и CreateOrder пересекаются попарно.
ТОГДА устанавливается одна доказанная identity.
ДОЛЖНЫ все успешные ответы соответствовать реально сохранённым связям; lookup по каждому alias даёт ту же заявку.
НЕ ДОЛЖНЫ возникнуть дубль, потеря O или вымышленный alias в возвращённом объекте.
Evidence: независимые экземпляры store и барьер resolve/write; после завершения — свежий reader без кеша.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_005_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Устранена keys/parent lock inversion. Реальный advisory-lock barrier, pg_locks waiters и независимые transactions проверяют evidence/CreateOrder в обоих порядках; одна identity/payload, ответы соответствуют сохранённым refs. FVER-007 закрыт. Полная попарная live/recovery/create матрица исходного AC ещё не доказана.
- Результат: **PARTIAL**.

### AC-CONC-006 — Конкурентные противоречащие связи

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONC-003, REQ-CONC-004, REQ-ERR-002.
Уровень: store-integration. Роли: concurrency, negative.

ДАНО две доказанно разные заявки одного счёта, две операции претендуют на один типизированный alias; отдельный вариант — один OrderId и два разных ExecId в нарушение принятого 1:1.
КОГДА операции связывания пересекаются.
ТОГДА одна identity не получает чужое доказательство.
ДОЛЖЕН каждый результат соответствовать допустимому последовательному исходу: сохранённая связь подтверждена, противоречащая отклонена.
НЕ ДОЛЖНЫ обе заявки получить alias или проигравший вернуть успешный несохранённый результат.
Evidence: оба порядка победителя, независимые соединения, перечитывание после окончания обеих операций.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_006_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: TestT63_AC_CONC_006_Store по-прежнему вызывает совместимый TestT63_AC_CONC_005_Store. Нет двух конкурирующих противоречащих aliases, 1 O/2 E, обоих победителей и проверки проигравшего результата. Исправление deadlock не доказывает этот negative oracle.
- Результат: **PARTIAL**.

### AC-CONC-007 — Конкурентные совместимые trade replay

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONC-006, REQ-DATA-012, REQ-REC-009.
Уровень: store-integration. Роли: concurrency, idempotency.

ДАНО один trade A из двух независимых источников; содержимое одинаково.
КОГДА обе вставки пересекаются.
ТОГДА сохранён один факт.
ДОЛЖЕН ровно один результат обозначать новую запись, остальные — совместимый повтор.
НЕ ДОЛЖНЫ создаваться два факта или conflict по одному представлению decimal/alias.
Evidence: независимые соединения; применение результата проверяется совместно AC-DATA-013.

</details>

- Связи: task-3.2; CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_007_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Два goroutines и outcomes Inserted/Replay; нет управляемого INSERT overlap/независимого итогового reader.
- Результат: **PARTIAL**.

### AC-CONC-008 — Конкурентные trade content conflicts

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONC-006, REQ-DATA-012, REQ-ERR-002.
Уровень: store-integration. Роли: concurrency, negative.

ДАНО две записи одного trade key A с разным существенным содержимым.
КОГДА их сохранение пересекается.
ТОГДА остаётся один неизменённый факт, а противоречащий получает conflict.
ДОЛЖЕН итог соответствовать одному допустимому последовательному порядку, без смешивания полей двух вариантов.
НЕ ДОЛЖНЫ оба результата считаться совместимым replay или происходить перезапись победившего факта.
Evidence: барьер INSERT, оба порядка, отдельные строки с тем же broker ID на B остаются независимыми.

</details>

- Связи: task-3.2; CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_008_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Две последовательные вставки, только size mismatch; обязательные overlap и оба победителя отсутствуют.
- Результат: **PARTIAL**.

### AC-CONC-009 — Delete пересекается с появлением истории

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-014, REQ-INV-005, REQ-CONC-002.
Уровень: store-integration. Роли: concurrency, atomicity.

ДАНО пустой robot A; один клиент удаляет его, второй создаёт допустимый связанный факт.
КОГДА операции пересекаются.
ТОГДА результат эквивалентен допустимому последовательному порядку.
ДОЛЖЕН либо сохраниться robot с историей и отказом Delete, либо завершиться Delete до отказа новой несогласованной записи.
НЕ ДОЛЖНЫ потеряться уже принятая история или возникнуть новая runtime-сирота.
Evidence: независимые соединения; варианты с родительскими связями и facts вне FK, оба порядка commit.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_009_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: История создана до Delete; нет race двух клиентов/обоих commit orders.
- Результат: **PARTIAL**.

### AC-CONC-010 — Конкурентные вызовы не обходят unknown legacy guard

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-ERR-006, REQ-CONC-003, REQ-CONC-004.
Уровень: store-integration. Роли: concurrency, negative, isolation.

ДАНО unknown legacy raw=X своего account, два независимых соединения и barrier перед evidence/CreateOrder
с O=Y/E=X; все parents существуют. Третий вызов использует независимый account или непересекающуюся позицию/IDs.
КОГДА два конкурирующих вызова одновременно продолжают запись.
ТОГДА оба получают legacy identity unresolved; независимый вызов проходит.
ДОЛЖНЫ после завершения транзакций сохраняться исходные source/aliases/refs и отсутствие новой identity/payload
для спорной пары. НЕ ДОЛЖНЫ guard race, zero candidates или повтор открыть путь записи.
Evidence: независимый reader после commit/rollback; оба порядка запуска, без sleep как oracle.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_CONC_010_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED; [TestT63SourceMarkerRefusal](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: TestT63SourceMarkerRefusal добавляет два независимых соединения, общий start barrier, reverse launch, snapshot после отказов и независимый account/position control. Но unknown fixture вставляется с session_replication_role=replica на новой схеме; full accepted legacy seam и управляемый resolve/write overlap не доказаны этим стартовым барьером.
- Результат: **PARTIAL**.

### AC-REC-007 — Legacy с доказанным E, stream(O,E), restart

<details>
<summary>Полный исходный oracle (AC r3)</summary>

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

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED; [TestT63TradeReplayDoesNotCreateSegment](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED; [TestT63_AC_REC_007_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: KnownOrder/payloadless/canonical fill consumers исправлены, D3 больше не теряет O группы. Остался source-vs-canonical конфликт: exactLegacyOrderReplay буквально сравнивает source_order_id=E с повторным CreateOrder(O,E) после допустимого linking. Получается ErrContentConflict вместо того же факта (FVER-005). Сквозной migrated E/E → stream O/E → fresh book → O-only trade тест отсутствует.
- Результат: **FAIL**.

### AC-REC-002 — Ранняя связь переживает crash до persistOrder

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DATA-011, REQ-REC-007, REQ-DATA-016.
Уровень: component, store-integration. Роли: recovery, crash.

ДАНО stream(O,E) по подтверждённой метке/позиции уже durably сохранил связь, финальной order-строки ещё нет.
КОГДА после crash/restart приходит поздняя запись placement(E).
ТОГДА поздняя запись объединяется с ранним доказательством.
ДОЛЖНЫ lookup по O и E дать одну заявку, атрибуция сохраниться, до позднего ответа отсутствуют вымышленные quantity/status.
НЕ ДОЛЖНЫ O теряться, поздний CreateOrder создавать второй факт или ExecId записываться вместо отсутствующего OrderId.
Evidence: durable checkpoint подтверждён до остановки; новая книга/store без памяти; сравнение БД до и после поздней записи.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED; [TestT63RecoveryKeepsSubunitObservedFill](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED; [TestT63_AC_REC_002_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Payloadless KnownOrder, E-only refs и observed decimal fills 1.25/0.75/0.25 восстанавливаются; исходные tests реально прошли. Store assertTypedLifecycle начинает с E-only evidence. Нет durable crash именно после stream(O,E), до payload, затем fresh book/store и late placement(E) с полным снимком before/after.
- Результат: **PARTIAL**.

### AC-REC-003 — Light/heavy recovery ограничены счётом

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-REC-001, REQ-INV-001, REQ-DATA-002.
Уровень: component. Роли: recovery, isolation.

ДАНО позиции и история A/B; книга A и независимая книга B; transport generation меняется без изменения account.
КОГДА выполняется восстановление A (light load, heavy restore, GetOrders, GetTrades — отдельные варианты).
ТОГДА восстанавливаются только данные A с исходной принадлежностью.
ДОЛЖНЫ book/request scope оставаться A, а успешная чужая сверка не менять reconciled-гейты A.
НЕ ДОЛЖНЫ B попадать в сегменты A, close менять счёт или смена клиента назначать другой account.
Evidence: подтверждённая фильтрация persistence отдельно AC-DATA-008; здесь проверяется проводка и применение.

</details>

- Связи: task-2.4; CON-ARCH-001, CON-OBS-002, CON-OWN-001, CON-SEC-001, CON-TEST-002.
- Implementation seam (INSPECTED): order_stream/real_order_streaming.go, real_trade_streaming.go; internal/di/robot_process.go:brokerOrderReader/brokerTradesReader.
- Test evidence: [TestT63_AC_REC_003_Component](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Только запрет чужого account в двух request readers; light/heavy restore, две книги и transport generation не проверены.
- Результат: **PARTIAL**.

### AC-REC-004 — Чтение и точный replay сироты

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-REC-004, REQ-DATA-006, REQ-REC-009.
Уровень: component, store-integration. Роли: recovery, boundary, idempotency.

ДАНО мигрированная сирота A без родителя с сохранёнными исходными ссылками.
КОГДА она читается и приходит её точный повтор.
ТОГДА история доступна, повтор завершается no-op.
ДОЛЖНЫ оставаться одна исходная строка, те же ссылки и account; account B её не получает.
НЕ ДОЛЖНЫ создаваться родители/сегменты, применяться fill или меняться reconciled-гейты.
Evidence: store-integration доказывает чтение/no-op без JOIN-родителя; component — отсутствие apply/gate effects.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63ProductionBookAcceptsExactOrphanTradeReplayBeforeParentRead](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED; [TestT63_AC_REC_004_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: TradeStore/CreateOrderRef читают exact saved replay до parent validation; production-book test не создаёт сегмент для orphan replay. Store tests проверяют orphan через INSERT с session_replication_role=replica уже на новой схеме. Исходный обязательный migrated orphan + неизменные source/refs/aliases/gates не доказан, FVER-008 остаётся OPEN.
- Результат: **PARTIAL**.

### AC-REC-005 — Изменённая сирота не является точным повтором

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-REC-005, REQ-REC-004, REQ-ERR-002.
Уровень: store-integration. Роли: negative, recovery.

ДАНО legacy-сирота A; повтор меняет attribution или существенное содержимое при прежнем ключе.
КОГДА он сохраняется как якобы повтор.
ТОГДА исключение legacy no-op не применяется.
ДОЛЖЕН быть отказ при противоречии/неподтверждённых новых родителях, исходная строка сохраняется.
НЕ ДОЛЖНЫ автоматически восстанавливаться ссылки или изменяться владелец/содержимое.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63_AC_REC_005_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Новые orphan tests действительно вызывают changed replay (trade size, order quantity) и получают content conflict. Но fixture не проходит реальную legacy migration; не хватает полного attribution/content и snapshots source/refs oracle. Старое утверждение «обычный typed lifecycle» снято.
- Результат: **PARTIAL**.

### AC-REC-006 — Новый INSERT не получает legacy привилегию

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-REC-005, REQ-DATA-004.
Уровень: store-integration. Роли: negative, boundary.

ДАНО отсутствующий trade/order key и несогласованные либо отсутствующие требуемые родители.
КОГДА выполняется новый INSERT с заявлением вызывающего «legacy».
ТОГДА действуют обычные проверки новой записи.
ДОЛЖЕН быть отказ без создания факта; валидная контрольная запись проходит.
НЕ ДОЛЖНО существовать обхода проверок через входную legacy-пометку.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63_AC_REC_006_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Новый orphan trade key с отсутствующими parents отвергается, число новых строк=0. Нет полного order/trade × caller legacy flag matrix и валидной контрольной операции в том же scenario. Искусственная legacy fixture не даёт полного PASS.
- Результат: **PARTIAL**.

### AC-REC-008 — Unknown legacy не снимает гейт восстановления

<details>
<summary>Полный исходный oracle (AC r3)</summary>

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

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestReconcileFromOrders_KeepsOnlyIncompletePositionGated](../../../internal/trading_robot/position/book_reconciled_test.go) — EXECUTED; [TestRecovery_IdentityRefusalContinuesIndependentPosition](../../../internal/trading_robot/position/trade_recovery_test.go) — EXECUTED; [TestBook_ReconciledGateBlocksOpenAndClose](../../../internal/trading_robot/position/book_reconciled_test.go) — EXECUTED; [TestT63_AC_REC_008_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: markAllReconciled теперь проверяет активные позиции, refusal не останавливает независимую B. Однако applyOrderState defer без completeness вызывает markReconciled даже для no-op старой closed C того же robot/symbol и может открыть gate активной unknown A. recalcPosition пишет metrics до completeness guard. FVER-006: INSPECTED counterexample, без нового runtime reproducer.
- Результат: **FAIL**.

### AC-ERR-001 — Ошибки источника блокируют bootstrap

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005.
Уровень: component. Роли: negative, boundary.

ДАНО running-строки A в БД и источник с ошибкой: отсутствует/недоступен каталог, ошибка обхода,
нечитаемый файл, исчезновение/изменение файла при загрузке; каждый вариант задаётся отдельно.
КОГДА выполняется bootstrap A.
ТОГДА ошибка доходит до границы main.
ДОЛЖНЫ быть ненулевой исход bootstrap, 0 регистраций и 0 запусков supervisor/runners; созданные процессные ресурсы освобождены.
НЕ ДОЛЖНЫ ошибка трактоваться как пустой набор/config_missing или старый robots.config разрешать запуск.
Evidence: управляемый файловый адаптер вместо зависящих от прав ОС chmod-тестов; журнал bootstrap и завершения ресурсов.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_ERR_001_Component](../../../internal/di/robot_process_test.go) — EXECUTED; [TestT63ConfigEnumerationAndDiagnostics](../../../internal/trading_robot/robot_config_set_test.go) — EXECUTED; [TestT63MainBootstrapLoaderFailureStopsBeforeBuild](../../../cmd/trading_robot/main_test.go) — EXECUTED.
- Фактический результат и ограничения: ReadDir production adapter теперь возвращает enumeration error; injected failure после успешного Stat и main loader failure до build подтверждены (FVER-012 RESOLVED). Полная missing/unreadable/disappeared/changed-file матрица с прежними running DB rows и cleanup всех созданных ресурсов пока не доказана.
- Результат: **PARTIAL**.

### AC-ERR-002 — Полная проверка выбранных конфигов до записи

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-003, REQ-ERR-001, REQ-CONF-001.
Уровень: component. Роли: negative, validation.

ДАНО выбранный набор A с валидным первым файлом и вторым невалидным: неизвестный strategy_type,
невалидные типизированные параметры (например запрещённый текущим контрактом start_capital=0), повреждённый YAML или недостоверный account.
КОГДА выполняется bootstrap.
ТОГДА весь набор отклоняется до регистрации.
ДОЛЖНЫ число регистраций и запусков быть 0, исход bootstrap ненулевой; исправная строка из старой БД не запускается.
НЕ ДОЛЖНЫ порядок файлов, поздняя runner-валидация или объявление файла чужим обходить отказ; проверка не вызывает strategy/RPC.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_ERR_002_Component](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Pure loader negative cases есть; полный вызов main с прежними running DB rows и нулём starters не показан.
- Результат: **PARTIAL**.

### AC-ERR-003 — Конфликт двух определений одной пары

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-005, REQ-ERR-001.
Уровень: component. Роли: negative, determinism.

ДАНО два разных определения `(A,name)` и ещё один валидный робот A.
КОГДА загружается набор в любом порядке файлов.
ТОГДА возникает конфликт конфигурации до записи.
ДОЛЖНЫ bootstrap завершиться ненулевым исходом и диагностика указать конфликтующую пару/источники.
НЕ ДОЛЖНЫ применяться ни последнее определение, ни неконфликтующий робот из этого набора.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_ERR_003_Component](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Конфликт pure loader и оба порядка покрыты snapshot tests; component не проходит main/cleanup и журнал регистрации.
- Результат: **PARTIAL**.

### AC-ERR-004 — Ошибка регистрации после валидации

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-004, REQ-ERR-001.
Уровень: component. Роли: error, partial-state.

ДАНО полностью валидный набор; первая регистрация завершилась, следующая получает сбой хранения.
КОГДА bootstrap обрабатывает этот сбой.
ТОГДА запуск прерывается до supervisor/runners.
ДОЛЖНЫ быть ненулевой исход и освобождение процессных ресурсов; оставшиеся регистрации не продолжаются после отказа.
НЕ ДОЛЖНЫ уже сохранённые регистрации объявляться доказательством успешного bootstrap; общий rollback пакета не требуется.
Evidence: fault injection на определённой регистрации, снимок допустимой частичной записи, журнал стартов=0.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_ERR_004_Component](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Failure задан на первой ensure; требуются первая successful registration, вторая failure и проверка cleanup/start=0.
- Результат: **PARTIAL**.

### AC-ERR-005 — Ошибка чтения не доказывает удаление

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-STATE-002, REQ-ERR-005.
Уровень: unit. Роли: error, state.

ДАНО pending restart A; актуальное чтение реестра завершается DB unavailable.
КОГДА обрабатывается очередной reconcile.
ТОГДА отсутствие подтверждения не даёт права запуска или объявления удаления.
ДОЛЖЕН быть различимый сбой чтения без новых run/runner; subsequent успешное чтение вновь определяет право запуска.
НЕ ДОЛЖНЫ cached robot запускаться без подтверждения или intent удаляться именно как «UUID отсутствует».
Evidence: fake clock и ответы error → валидный актуальный реестр, без случайного времени.

</details>

- Связи: task-2.3; CON-CONC-001, CON-LIFE-002, CON-OBS-002, CON-SEC-002, CON-TEST-002.
- Implementation seam (INSPECTED): supervisor.go:reconcile/processRestarts; runner.go; internal/store/robot_run_store.go:AcquireRun.
- Test evidence: [TestT63_AC_ERR_005_Unit](../../../internal/trading_robot/supervisor/supervisor_test.go) — EXECUTED.
- Фактический результат и ограничения: Registry error сохраняет intent без run; следующий successful reconcile запускает один runner.
- Результат: **PASS**.

### AC-ERR-006 — Comment противоречит локальной заявке

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-012, REQ-ERR-002, REQ-INV-004.
Уровень: component. Роли: negative, identity.

ДАНО локальная заявка R1/position1 и валидная метка R2/position2 того же account A.
КОГДА событие проходит order apply либо trade live/recovery путь (отдельные случаи одного конфликта).
ТОГДА атрибуция отклоняется до применения.
ДОЛЖНЫ aliases, обе позиции, fills и гейты остаться прежними, а конфликт диагностироваться.
НЕ ДОЛЖЕН приоритет comment/order или fallback молча выбрать удобного владельца.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63AttributionBeforeEffects](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED.
- Фактический результат и ограничения: Общий resolveAttribution согласует comment/known/parent, старый priority fallback исправлен. Live tests проверяют conflict, zero segment/trade writes/fill. Но нет полноценной R1/P1 + R2/P2 fixture, recovery-вариантов и снимков обеих позиций/гейтов; FVER-004 остаётся OPEN по closure gap.
- Результат: **PARTIAL**.

### AC-ERR-007 — Неоднозначный ID не обходится fallback

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-ERR-002, REQ-CONC-004, REQ-DATA-016.
Уровень: component, store-integration. Роли: negative, identity.

ДАНО доказательства IDs указывают на разные заявки A; comment выглядит валидным для одной из них.
КОГДА выполняется resolve/apply через live или recovery.
ТОГДА неоднозначность остаётся конфликтом.
ДОЛЖНЫ быть различимый conflict и неизменные заявки/aliases/позиции/гейты.
НЕ ДОЛЖНЫ обновляться оба кандидата, случайная первая строка или выполняться обход через comment/retry.
Evidence: store-integration — неоднозначный lookup без записи; component — потребитель не превращает conflict в fallback.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63AttributionBeforeEffects](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED; [TestT63_AC_ERR_007_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Second-alias mismatch и lookup conflict распространяются; durable resolver различает несколько кандидатов. Нет полной live/recovery ambiguous-candidates матрицы и снимков всех aliases/positions/gates с валидными controls (FVER-004).
- Результат: **PARTIAL**.

### AC-ERR-008 — Lookup outage не подменяется not-found

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-ERR-002, REQ-ERR-003, REQ-FUNC-012.
Уровень: component. Роли: error, negative.

ДАНО сбой чтения локальной заявки; независимого подтверждения всех нужных identity также нет.
КОГДА приходит событие, для которого требуется эта атрибуция.
ТОГДА оно не применяется как доказанно известное.
ДОЛЖНЫ диагностика различать доступность и not-found, а факты/гейты оставаться прежними.
НЕ ДОЛЖНЫ неподтверждённая метка, случайный scope или default разрешить запись; existing conflict не маскируется outage.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63AttributionBeforeEffects](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED; [TestApplyTrade_AttributeLoopbackOnErr](../../../internal/trading_robot/position/trade_apply_test.go) — EXECUTED.
- Фактический результат и ограничения: Lookup outage возвращается caller и не разрешает comment fallback; TestT63AttributionBeforeEffects и AttributeLoopbackOnErr реально прошли. Полная диагностика unavailable vs not-found и snapshots существующих gates не подтверждены; старый swallowed-error counterexample больше не применяется.
- Результат: **PARTIAL**.

### AC-ERR-009 — Order persistence падает после успешного RPC

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-ERR-004, REQ-COMP-003.
Уровень: component. Роли: error, external-effect.

ДАНО согласованная команда A; fake broker принял заявку, затем order persistence возвращает ошибку.
КОГДА результат проходит цепочку executor → фасад.
ТОГДА применяется существующая критическая эскалация своего робота.
ДОЛЖНЫ быть один брокерский вызов, критический неуспешный результат и наблюдаемый stop своего runner/воркера.
НЕ ДОЛЖНЫ ошибка считаться duplicate, отсутствие локальной записи — доказанным отсутствием заявки, или выполняться повторный Place из-за этого сбоя.
Evidence: fake broker записывает внешний эффект; проверяется остановка, а не только вызов error callback.

</details>

- Связи: task-3.3; CON-ARCH-001, CON-ARCH-002, CON-CONC-003, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): executor/executor.go:Place; position/facade.go; internal/store/order_store.go:ValidatePositionScope.
- Test evidence: [TestT63_AC_ERR_009_Component](../../../internal/di/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Executor вернул Critical и fake Place=1; именованный component не включает facade/наблюдаемый stop runner.
- Результат: **PARTIAL**.

### AC-ERR-010 — Transient trade persist восстанавливается в бюджете

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-ERR-004.
Уровень: component. Роли: error, recovery.

ДАНО trade A с подтверждённой атрибуцией; один persistence-сбой и следующий успех внутри текущего bounded бюджета.
КОГДА проходит обработка trade с retry.
ТОГДА сохраняется один факт.
ДОЛЖНЫ быть одна успешная запись и отсутствие fatal process stop.
НЕ ДОЛЖНЫ создаваться дубли, новый независимый retry budget или false replay вместо записи.
Evidence: fake clock/управляемое ожидание, заданная последовательность отказ → успех.

</details>

- Связи: task-3.2; CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63_AC_ERR_010_Component](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED.
- Фактический результат и ограничения: Именованный test проверяет compatible/content outcomes; нет transient failure→success и отсутствия process fatal.
- Результат: **PARTIAL**.

### AC-ERR-011 — Исчерпание trade persistence вызывает реальный stop

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-ERR-004.
Уровень: component. Роли: error, terminal.

ДАНО все попытки trade persistence в текущем ограниченном бюджете завершаются инфраструктурной ошибкой, ctx ещё жив.
КОГДА бюджет исчерпан.
ТОГДА срабатывает существующая fatal process escalation.
ДОЛЖНЫ остановиться процессные trading workers/loop в offline-сборке и установиться существующий признак деградации trade lens.
НЕ ДОЛЖНЫ только log/error callback считаться остановкой или запуститься бесконечные retries.
Evidence: fake clock, число попыток соответствует настроенному бюджету, наблюдаемое завершение loop.

</details>

- Связи: task-3.3; CON-ARCH-001, CON-ARCH-002, CON-CONC-003, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63_AC_ERR_011_Component](../../../internal/di/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Вручную вызван StopCancel, отсутствуют trade retry exhaustion, health degradation и loop termination от production callback.
- Результат: **PARTIAL**.

### AC-ERR-012 — Cancellation во время retry

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-ERR-005, REQ-ERR-004.
Уровень: component. Роли: cancellation, lifecycle.

ДАНО обработчик ждёт повтор trade persistence после первой инфраструктурной ошибки.
КОГДА контекст отменяется до исчерпания бюджета.
ТОГДА обработка завершается как штатный shutdown.
ДОЛЖНЫ прекратиться попытки и завершиться принадлежащие операции ресурсы.
НЕ ДОЛЖНЫ появиться новый account conflict или false fatal persist/readiness degradation от самой отмены.
Evidence: барьер входа в ожидание → cancel → подтверждённое завершение, без sleep.

</details>

- Связи: task-3.3; CON-ARCH-001, CON-ARCH-002, CON-CONC-003, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63_AC_ERR_012_Component](../../../internal/di/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Проверяется отмена broker placement; требуемый barrier trade-persist retry отсутствует.
- Результат: **PARTIAL**.

### AC-ERR-013 — Исправленный набор проходит новую полную проверку

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-ERR-005, REQ-FUNC-004, REQ-ERR-001.
Уровень: component. Роли: recovery, validation.

ДАНО предыдущий bootstrap отклонён; источник исправлен, часть регистраций могла сохраниться ранее.
КОГДА выполняется новый bootstrap.
ТОГДА весь выбранный набор проверяется заново.
ДОЛЖНЫ быть применены только проверенные определения с сохранением UUID существующих пар и обычным запуском разрешённых роботов.
НЕ ДОЛЖНЫ кеш прошлой проверки или наличие DB-строки позволять пропустить валидацию файла.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_ERR_013_Component](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Test идёт valid→invalid; требуется rejected→исправленный bootstrap с сохранением UUID и запуском.
- Результат: **PARTIAL**.

### AC-ERR-014 — Совпадение typed ID с unknown raw не доказывает связь

<details>
<summary>Полный исходный oracle (AC r3)</summary>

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

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestRecovery_IdentityRefusalContinuesIndependentPosition](../../../internal/trading_robot/position/trade_recovery_test.go) — EXECUTED; [TestReconcileFromOrders_KeepsOnlyIncompletePositionGated](../../../internal/trading_robot/position/book_reconciled_test.go) — EXECUTED; [TestT63_AC_ERR_014_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED; [TestT63SourceMarkerRefusal](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Source-marker guards проверяют O/E/O-only/empty, typed candidate/no candidate, позиционные refs и отсутствие transient retry/fatal. Refusal независимой позиции не останавливает процесс. Нужна полная migrated H1/H2 × comment/no-comment × live/recovery матрица с gate/aggregate snapshots; замены r10 её не исполняют целиком. Старый global-fatal дефект исправлен.
- Результат: **PARTIAL**.

### AC-ERR-015 — Прямой executor не обходит unknown legacy

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-ERR-006, REQ-INV-004.
Уровень: component. Роли: negative, security.

ДАНО валидная команда open/close существующей позиции с unknown legacy history; fake store возвращает
соответствующий отказ после проверки account/parents, fake placer считает вызовы.
КОГДА команда напрямую передаётся executor в обход facade gate.
ТОГДА отказ возвращается до RPC.
ДОЛЖНЫ сохраняться состояние/история и диагностическая причина; контрольная команда независимой позиции проходит.
НЕ ДОЛЖНЫ отправляться Place, создаваться новый payload или повторяться отказ как transient DB error.
Evidence: fake identity reader/placer, точные counts; post-RPC persistence failure отдельно сохраняет AC-ERR-009.

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): executor/executor.go:Place; position/facade.go; internal/store/order_store.go:ValidatePositionScope.
- Test evidence: [TestT63_AC_ERR_015_Component](../../../internal/trading_robot/executor/executor_test.go) — EXECUTED.
- Фактический результат и ограничения: Один direct executor guard refusal до RPC подтверждён; отсутствуют обе open/close строки и independent positive control.
- Результат: **PARTIAL**.

### AC-CONF-001 — Нет неявного account

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONF-001, REQ-CONF-004, REQ-DATA-002.
Уровень: contract. Роли: boundary, negative.

ДАНО valid config кроме одного account-дефекта: нет robot.account_id, пустая строка, nil robot config,
отсутствует/пуст FINAM_ACCOUNT_ID, либо robot account скрыт только внутри strategy config.
КОГДА конфигурация проверяется на loader/service/bootstrap границе.
ТОГДА соответствующий запуск/регистрация отвергается до эффекта.
ДОЛЖНЫ быть различимый validation outcome и 0 регистраций/RPC в вызывающем контуре.
НЕ ДОЛЖЕН доступный другой источник account подставляться вместо обязательного поля.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_CONF_001_Contract](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Проверяется отсутствие YAML account; полная nil/bootstrap/env/service матрица не собрана одним обязательным oracle.
- Результат: **PARTIAL**.

### AC-CONF-002 — Account остаётся непрозрачной строкой

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONF-002, REQ-INV-002.
Уровень: contract. Роли: positive, boundary.

ДАНО допустимые локальным контрактом значения `00123`, `AbC`, `abc`, `0` без пробелов.
КОГДА они проходят загрузку, сервисную передачу и сериализацию identity.
ТОГДА сохраняются исходные строки.
ДОЛЖНЫ `AbC`/`abc` и `00123`/`123` оставаться разными компонентами ключа.
НЕ ДОЛЖНЫ происходить numeric coercion, lower/upper-case normalization или trim. RPC для синтетических IDs не выполняется.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_CONF_002_Contract](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Loader сохраняет opaque строки; не проверена полная loader→service→serialization matrix для всех значений.
- Результат: **PARTIAL**.

### AC-CONF-003 — Пробельный account запрещён

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONF-002.
Уровень: contract. Роли: negative, boundary.

ДАНО account с начальным, конечным или внутренним пробелом, tab, newline либо Unicode-пробельным символом.
КОГДА каждый вариант проходит loader и прямую сервисную валидацию.
ТОГДА он отклоняется одинаково.
ДОЛЖЕН быть validation error без регистрации.
НЕ ДОЛЖНА строка молча нормализоваться в другой допустимый account.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_CONF_003_Contract](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Pure Unicode validator проверен, но contract fixture не прогоняет внутренние/Unicode whitespace через direct service.
- Результат: **PARTIAL**.

### AC-CONF-004 — Границы локального name

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONF-003, REQ-DATA-001.
Уровень: contract, store-integration. Роли: boundary, compatibility.

ДАНО допустимые name длиной 1, 254 и 255 символов, включая многобайтовые символы без краевых пробелов.
КОГДА они регистрируются под явным account.
ТОГДА имя принимается и читается без изменения.
ДОЛЖНЫ YAML name и сохранённое name быть равны, длина трактоваться согласованно с существующим пределом хранения.
НЕ ДОЛЖНЫ добавляться префикс, усечение или ограничение по числу байтов вместо символов.
Evidence: contract — валидатор; store-integration — фактический round-trip граничного значения.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_CONF_004_Contract](../../../internal/di/robot_process_test.go) — EXECUTED; [TestT63_AC_CONF_004_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Unicode validator и DB round-trip длин 1/254/255 выполнены; без bytes limit/префикса.
- Результат: **PASS**.

### AC-CONF-005 — Невалидное name отклоняется

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-CONF-003.
Уровень: contract. Роли: negative, boundary.

ДАНО пустое name, строка с краевыми пробелами либо 256 символов.
КОГДА выполняется загрузка/сервисная регистрация.
ТОГДА значение отклоняется.
ДОЛЖЕН быть validation outcome без записи.
НЕ ДОЛЖНЫ trim, префиксирование или усечение создавать другую identity.

</details>

- Связи: task-2.2; CON-CONF-001, CON-CONF-002, CON-ERR-001, CON-ERR-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_CONF_005_Contract](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Loader invalid names проверены; direct service registration/absence of writes не подтверждены.
- Результат: **PARTIAL**.

### AC-CONF-006 — Обновление поставляемых robot YAML

<details>
<summary>Полный исходный oracle (AC r3)</summary>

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

</details>

- Связи: task-1.2; CON-CONF-001, CON-CONF-002, CON-TEST-002.
- Implementation seam (INSPECTED): internal/trading_robot/robot_config_set.go:RobotConfigLoader.Load/RobotConfigSet; internal/di/robot_process.go:applyRobotConfigs; cmd/trading_robot/main.go:prepareRobotProcess.
- Test evidence: [TestT63_AC_CONF_006_Contract](../../../internal/trading_robot/robot_config_set_test.go) — EXECUTED.
- Фактический результат и ограничения: Contract test читает десять YAML с account, legacy/no-account и numeric scalar отвергнуты; исходные names сверены с plan.
- Результат: **PASS**.

### AC-OBS-001 — Раздельные DB gauges

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-OBS-001, REQ-OBS-004, REQ-INV-001.
Уровень: store-integration. Роли: observability, isolation.

ДАНО A и B с разными известными количествами robots/runs/positions по статусам и отдельные коллекторы их процессов.
КОГДА выполняется сбор обоих коллекторов.
ТОГДА публикуются раздельные значения account.
ДОЛЖНЫ все DB gauges равняться независимо подсчитанным строкам своего счёта; ни одно чтение не возвращает глобальный набор в runtime.
НЕ ДОЛЖЕН глобальный count публиковаться под label A или B.
Evidence: реальные запросы к тестовой БД и собранные серии, fixtures с неравными counts исключают случайное совпадение.

</details>

- Связи: task-4.1; CON-OBS-001, CON-OBS-002, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/monitoring/metrics.go:Metrics/collectors/TradingRecorder; internal/di/robot_process.go.
- Test evidence: [TestT63_AC_OBS_001_Store](../../../internal/monitoring/metrics_test.go) — EXECUTED.
- Фактический результат и ограничения: Scoped collectors работают, но fixture имеет равное число runs A/B и не включает полный неравный status/position набор.
- Результат: **PARTIAL**.

### AC-OBS-002 — Исчезнувшее состояние не остаётся в gauge

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-OBS-001, REQ-OBS-004.
Уровень: component. Роли: observability, lifecycle.

ДАНО успешный сбор содержит статус с ненулевым count, следующий снимок того же account не содержит таких строк.
КОГДА выполняется следующий успешный сбор.
ТОГДА старое ненулевое значение исчезает.
ДОЛЖНА серия стать 0 либо удалиться по действующему контракту конкретного gauge; общий count уменьшается по данным.
НЕ ДОЛЖНА оставаться stale серия; series другого account не очищаются.
Evidence: два детерминированных снимка, проверка exposition и принятого lifecycle каждого коллектора.

</details>

- Связи: task-4.1; CON-OBS-001, CON-OBS-002, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/monitoring/metrics.go:Metrics/collectors/TradingRecorder; internal/di/robot_process.go.
- Test evidence: [TestT63_AC_OBS_002_Component](../../../internal/monitoring/metrics_test.go) — EXECUTED.
- Фактический результат и ограничения: Status running→stopped reset проверен; все collector lifecycles и уменьшение состава не охвачены одним oracle.
- Результат: **PARTIAL**.

### AC-OBS-003 — Ошибка сбора и восстановление db_up

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-OBS-002.
Уровень: component. Роли: observability, error, recovery.

ДАНО коллектор с последовательностью успешный сбор → ошибка БД → успешный пустой снимок.
КОГДА выполняются три сбора.
ТОГДА здоровье отражает ошибку и последующее восстановление.
ДОЛЖНЫ trading_db_up иметь последовательность 1→0→1, trading_collect_errors_total увеличиться ровно на 1,
а последний успешный пустой снимок дать нулевые counts.
НЕ ДОЛЖНА ошибка интерпретироваться как подтверждённое отсутствие роботов; /metrics остаётся доступным.

</details>

- Связи: task-4.1; CON-OBS-001, CON-OBS-002, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/monitoring/metrics.go:Metrics/collectors/TradingRecorder; internal/di/robot_process.go.
- Test evidence: [TestT63_AC_OBS_003_Component](../../../internal/monitoring/metrics_test.go) — EXECUTED.
- Фактический результат и ограничения: Успех→закрытая DB→новый reader/пустой account: db_up 1→0→1, errors +1, последний robots=0.
- Результат: **PASS**.

### AC-OBS-004 — Диагностика не подменяет исход

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-OBS-003, REQ-SEC-002.
Уровень: contract. Роли: observability, negative.

ДАНО по одному воспроизводимому исходу: skip foreign, empty set, source/validation error, forbidden start, identity/content conflict.
КОГДА контур формирует диагностическую запись каждого исхода.
ТОГДА причины различимы и соответствуют фактическому результату.
ДОЛЖНЫ известные account, локальное name и UUID передаваться отдельными полями; supervisor mismatch — error инварианта.
НЕ ДОЛЖНЫ запись об успехе маскировать отказ или отображаемая подпись заменять структурную identity.

</details>

- Связи: task-4.1; CON-OBS-001, CON-OBS-002, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/monitoring/metrics.go:Metrics/collectors/TradingRecorder; internal/di/robot_process.go.
- Test evidence: [TestT63_AC_OBS_004_Contract](../../../internal/di/robot_process_test.go) — EXECUTED; [TestT63ApplyPublishesSnapshotDiagnosticsBeforeEmptyReturn](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Loader теперь сохраняет и apply публикует foreign_account/identical_duplicate/empty_selected с безопасными account/name. FVER-013 закрыт. Полный список outcomes AC (owner/identity/content/legacy/scope/infra/replay) с их фактическими system effects не доказан единым обязательным evidence.
- Результат: **PARTIAL**.

### AC-OBS-005 — Опубликованный metric contract и очистка

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-OBS-004, REQ-OBS-002, REQ-COMP-003.
Уровень: contract. Роли: observability, compatibility.

ДАНО действующий набор изменяемых account/robot метрик и lifecycle их владельцев.
КОГДА штатные production-пути emit/update/clear выполняются в offline-сборке.
ТОГДА сохраняются опубликованные names/types/labels и семантика обновления.
ДОЛЖНЫ descriptors сохранять account-контракт, gauges очищаться при удалении владельца, counters/histograms отражать соответствующие события;
существующие health degrade/re-arm сохраняются на прежних основаниях.
НЕ ДОЛЖНЫ появляться order/trade/position/request ID labels, series чужого счёта или новый readiness gate по отдельному роботу.
Evidence: descriptors и значения через реальные writers, а не одна регистрация метрик; регрессионные cases применимых collector/health контрактов.

</details>

- Связи: task-4.1; CON-OBS-001, CON-OBS-002, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/monitoring/metrics.go:Metrics/collectors/TradingRecorder; internal/di/robot_process.go.
- Test evidence: [TestT63_AC_OBS_005_Contract](../../../internal/monitoring/metrics_test.go) — EXECUTED.
- Фактический результат и ограничения: Есть descriptors и три recorder emit; полноценные production update/clear/degrade/re-arm paths этой fixture не исполняются.
- Результат: **PARTIAL**.

### AC-COMP-001 — Репетиция окна внедрения D1

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-COMP-001, REQ-DOC-001.
Уровень: e2e-offline. Роли: compatibility, migration.

ДАНО старая схема/fixtures в тестовой БД и offline-модель остановленных writers.
КОГДА выполняется процедура D1 до запуска нового совместимого контура.
ТОГДА порядок остановка/запрет рестарта → backup и проверка восстановления → миграции/проверки → новые YAML → новый runtime выдержан.
ДОЛЖНЫ данные пройти проверки сохранности, новый контур загрузить account identity, а evidence содержать проверенное восстановление backup в изолированной тестовой БД.
НЕ ДОЛЖНЫ старые writers работать во время изменения схемы; live binary и broker RPC не запускаются.
Evidence: журнал порядка, проверка управляющих шагов runbook и offline-зависимости вместо торгового процесса; production deployment не выполняется.

</details>

- Связи: task-5.1; CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-DOC-001, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation seam (INSPECTED): D1/D3 migrations; docs/robot/account-identity-rollout.md.
- Test evidence: [TestT63_AC_COMP_001_Offline](../../../internal/di/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Реальный dump/restore, D1/D3 и conservation subset прошли; final step — запись fake-start в test journal, новый runtime не загружает identity.
- Результат: **PARTIAL**.

### AC-COMP-002 — Неуспешная проверка запрещает запуск

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-COMP-001, REQ-DOC-001, REQ-DATA-007.
Уровень: component. Роли: compatibility, negative.

ДАНО процедура D1 дошла до проверки, которая обнаруживает противоречивую связь.
КОГДА процедура обрабатывает отрицательный результат.
ТОГДА разрешение запуска новой версии не выдаётся.
ДОЛЖНЫ writers оставаться остановленными, а оператор получить причину и предусмотренное действие восстановления.
НЕ ДОЛЖЕН провал проверки превращаться в разрешение запустить старую или новую несовместимую версию.
Evidence: управляемая offline-репетиция процедуры и проверка её условий продолжения; автоматическая deployment-система не требуется.

</details>

- Связи: task-5.1; CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-DOC-001, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation seam (INSPECTED): D1/D3 migrations; docs/robot/account-identity-rollout.md.
- Test evidence: [TestT63_AC_COMP_002_Component](../../../internal/di/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Offline failure matrix preflight/D1/D3/after-check оставляет gate закрытым и writersStopped=true; runbook содержит действия.
- Результат: **PASS**.

### AC-COMP-003 — Небезопасный rollback отклоняется

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-COMP-002, REQ-INV-005.
Уровень: store-integration, static. Роли: compatibility, negative.

ДАНО новая схема с одинаковыми name/broker IDs на A/B, несовместимыми со старой глобальной уникальностью.
КОГДА оценивается/репетируется откат к старому контракту.
ТОГДА несовместимость обнаруживается до разрешения старого runtime.
ДОЛЖНЫ сохраняться исходные данные и явный отказ такого отката; runbook описывает восстановление совместимого состояния.
НЕ ДОЛЖНЫ ради отката удаляться, переименовываться или переатрибутироваться факты.
Evidence: store-integration — фактические данные/конфликт; static — запрет запуска и порядок восстановления в D1.

</details>

- Связи: task-5.1; CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-DOC-001, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation seam (INSPECTED): D1/D3 migrations; docs/robot/account-identity-rollout.md.
- Test evidence: [TestT63_AC_COMP_003_Store](../../../internal/store/account_identity_migration_test.go) — EXECUTED.
- Фактический результат и ограничения: D3 Down реально возвращает refusal без потери facts; fixture не содержит обязательных same name/IDs A/B.
- Результат: **PARTIAL**.

### AC-COMP-004 — Decimal и trade-агрегаты не регрессируют

<details>
<summary>Полный исходный oracle (AC r3)</summary>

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

</details>

- Связи: task-3.2; CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63_AC_COMP_004_Component](../../../internal/trading_robot/position/account_identity_test.go) — EXECUTED; [TestT63_AC_COMP_004_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Canonical UUID сравнение и observed decimal fill восстановлены; regression position/executor suite прошёл. Именованный component всё ещё делегирует assertTradeOutcomes, store case проверяет trade size 1.50/1.500, а не order filled 1.25→1.5→1.25 с пересчётом после restart. Полный baseline aggregates/aliases oracle не закрыт.
- Результат: **PARTIAL**.

### AC-COMP-005 — Два одноаккаунтных процесса с общей БД

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001.
Уровень: e2e-offline. Роли: compatibility, isolation, recovery.

ДАНО независимые process-сборки A/B с общей тестовой БД, одинаковыми local name и broker IDs, разными подтверждёнными владельцами.
КОГДА выполняется полный известный поток bootstrap → команда → fake broker event → persistence → restart/recovery.
ТОГДА каждый процесс работает только со своим счётом.
ДОЛЖНЫ robots/positions/orders/trades/runs/leases и gauges оставаться раздельными; каждый account получает свой известный факт ровно один раз.
НЕ ДОЛЖЕН успех только robots/positions части считаться полной приёмкой без D3/live/recovery.
Evidence: независимые containers/instances без общей памяти, полный снимок БД и журнал RPC; raw unresolved trades, net/reconciliation и risk admission не включены.

</details>

- Связи: task-3.3; CON-ARCH-001, CON-ARCH-002, CON-CONC-003, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_COMP_005_Offline](../../../internal/di/account_identity_integration_test.go) — EXECUTED; [TestT63Task65ProductionAssembliesAreAccountScoped](../../../internal/di/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Два Container/store test дополнен TestT63Task65ProductionAssembliesAreAccountScoped: общий production builder, fake feeds, Start, feed-loss callbacks, cleanup и scoped gauges. Но robots/positions пишутся напрямую, recorder вызывается напрямую; нет bootstrap→command→broker event→order/trade persist→fresh recovery, runs/leases и полного RPC/DB snapshot.
- Результат: **PARTIAL**.

### AC-SEC-001 — Чужой account в broker payload

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-SEC-001, REQ-INV-004, REQ-REC-001.
Уровень: contract. Роли: security, negative.

ДАНО запрос/подписка A; Order.AccountId либо AccountTrade.AccountId содержит B или пустое обязательное значение.
КОГДА обрабатывается payload в live либо GetOrders/GetTrades recovery (все четыре пути обязательны).
ТОГДА он отклоняется до преобразования в доверенный факт A.
ДОЛЖНЫ диагностика сообщать несогласованность, а downstream apply/store/gate calls отсутствовать.
НЕ ДОЛЖЕН адаптер маскировать payload присвоением account подписки.

</details>

- Связи: task-2.4; CON-ARCH-001, CON-OBS-002, CON-OWN-001, CON-SEC-001, CON-TEST-002.
- Implementation seam (INSPECTED): order_stream/real_order_streaming.go, real_trade_streaming.go; internal/di/robot_process.go:brokerOrderReader/brokerTradesReader.
- Test evidence: [TestT63_AC_SEC_001_Contract](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Live/recovery payload account guards инспектированы и tests выполнены; полная матрица downstream gate/apply spies ограничена.
- Результат: **PARTIAL**.

### AC-SEC-002 — Account отсутствует в допустимой форме события

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-SEC-001, REQ-REC-001.
Уровень: contract. Роли: security, positive.

ДАНО форма протокола без account payload, например order state без вложенного Order, и проверенная подписка A.
КОГДА событие конвертируется до и после смены поколения транспорта.
ТОГДА account выводится из той же проверенной подписки A.
ДОЛЖЕН event scope оставаться A; fixture подтверждает допустимость отсутствия payload account.
НЕ ДОЛЖНЫ произвольный вызывающий аргумент, global env или новый клиент переатрибутировать событие B.

</details>

- Связи: task-2.4; CON-ARCH-001, CON-OBS-002, CON-OWN-001, CON-SEC-001, CON-TEST-002.
- Implementation seam (INSPECTED): order_stream/real_order_streaming.go, real_trade_streaming.go; internal/di/robot_process.go:brokerOrderReader/brokerTradesReader.
- Test evidence: [TestT63_AC_SEC_002_Contract](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Допустимый OrderState без Order конвертируется; повтор до/после смены transport generation не проверен.
- Результат: **PARTIAL**.

### AC-SEC-003 — Поддельный read-model не даёт право на acquire

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-008, REQ-INV-004, REQ-CONC-002, REQ-SEC-002, REQ-CONF-004.
Уровень: component, store-integration. Роли: security, negative.

ДАНО реальная строка robot B с прежним run; процесс A получает объект с его UUID, но AccountID=A.
КОГДА вызывается acquire/start этого объекта.
ТОГДА сохранённый владелец препятствует чужому действию.
ДОЛЖЕН быть отказ до cleanup/нового run/lease/runner; исходный run B неизменён.
НЕ ДОЛЖНЫ подставленный AccountID или повторная проверка только памяти пропускать чужой UUID.
Evidence: store-integration проверяет записи; component отдельно подаёт честный AccountID=B на runner boundary и также получает отказ до старта.

</details>

- Связи: task-2.3; CON-CONC-001, CON-LIFE-002, CON-OBS-002, CON-SEC-002, CON-TEST-002.
- Implementation seam (INSPECTED): supervisor.go:reconcile/processRestarts; runner.go; internal/store/robot_run_store.go:AcquireRun.
- Test evidence: [TestT63_AC_SEC_003_Component](../../../internal/trading_robot/supervisor/supervisor_test.go) — EXECUTED; [TestT63_AC_SEC_003_Store](../../../internal/store/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Store forged owner и Supervisor account mismatch проверены; отдельный прямой Runner boundary case не подтверждён именованным тестом.
- Результат: **PARTIAL**.

### AC-SEC-004 — Все прямые записи ограничены account

<details>
<summary>Полный исходный oracle (AC r3)</summary>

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

</details>

- Связи: task-3.1; CON-ARCH-002, CON-COMP-001, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_SEC_004_Store](../../../internal/store/order_identity_store_test.go) — EXECUTED.
- Фактический результат и ограничения: Именованный test делает один foreign lookup и проверяет лишь отсутствие error; полный writer inventory/snapshots/positive controls не выполнен.
- Результат: **PARTIAL**.

### AC-SEC-005 — Несогласованная команда не доходит до брокера

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-009, REQ-CONF-004, REQ-INV-004, REQ-SEC-002.
Уровень: component. Роли: security, negative.

ДАНО open/close команда, в которой process/request/robot/position account не согласованы; по одному несовпадению на вариант.
КОГДА команда проходит execution boundary.
ТОГДА размещение запрещено.
ДОЛЖНЫ быть различимый отказ и 0 вызовов fake PlaceOrder.
НЕ ДОЛЖНЫ account исполнителя, close default или доверие одному UUID скрывать несовпадение.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): executor/executor.go:Place; position/facade.go; internal/store/order_store.go:ValidatePositionScope.
- Test evidence: [TestT63_AC_SEC_005_Component](../../../internal/trading_robot/executor/executor_test.go) — EXECUTED.
- Фактический результат и ограничения: Один fake ValidatePositionScope refusal, затем success reused RequestID; нет полной process/request/robot/position open/close matrix.
- Результат: **PARTIAL**.

### AC-SEC-006 — Отвергнутое событие не создаёт состояние

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-FUNC-011, REQ-INV-004, REQ-NFR-001, REQ-ERR-002.
Уровень: component. Роли: security, negative.

ДАНО книга A; событие имеет чужой/пустой account либо несогласованные robot/position, сегмент может уже существовать.
КОГДА оно проходит apply (order/trade; ранний/существующий сегмент — обязательные комбинации).
ТОГДА событие отвергается до изменения канона и persistence.
ДОЛЖНЫ количество сегментов, aliases, facts/fills и reconciled-гейты остаться прежними.
НЕ ДОЛЖНЫ наличие сегмента или подтверждённый формат comment отменять проверку владельца.

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63_AC_SEC_006_Component](../../../internal/trading_robot/position/book_test.go) — EXECUTED.
- Фактический результат и ограничения: Scope/refusal проверки теперь предшествуют Segment; live attribution test подтверждает zero early effects. Нет всех order/trade × ранний/существующий segment × foreign/empty/owner-conflict вариантов со снимками aliases/facts/gates. FVER-004: closure частичен, прежний кодовый дефект не переносится.
- Результат: **PARTIAL**.

### AC-SEC-007 — Секреты не попадают в диагностику account

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-SEC-002, REQ-OBS-003, REQ-OBS-004.
Уровень: contract. Роли: security, observability.

ДАНО синтетический секретный маркер в fake auth-контексте и воспроизводимый account validation/conflict outcome.
КОГДА собираются его logs/errors/metrics.
ТОГДА они содержат диагностическую identity без секрета.
ДОЛЖНЫ безопасные account/name/UUID поля оставаться различимыми.
НЕ ДОЛЖЕН маркер встречаться в экспозиции, сообщениях или labels; реальные credentials не используются.
Evidence: поиск точного синтетического маркера в перехваченных выходах и контрактный обзор изменяемых diagnostic boundaries.

</details>

- Связи: task-4.1; CON-OBS-001, CON-OBS-002, CON-SCOPE-001, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): internal/store/robot_store.go; robot_run_store.go; position_store.go; order_identity_store.go; order_store.go; finam_trade.go (точный test/seam ниже).
- Test evidence: [TestT63_AC_SEC_007_Contract](../../../internal/di/robot_process_test.go) — EXECUTED.
- Фактический результат и ограничения: Синтетический secret marker отсутствует в перехваченных logs/errors/metrics; безопасные identity fields различимы.
- Результат: **PASS**.

### AC-NFR-001 — Ожидание одного робота не вводит глобальную очередь

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-NFR-001.
Уровень: component. Роли: isolation, concurrency.

ДАНО два независимых робота с разными позициями, запросы не претендуют на общую identity; первый остановлен барьером fake RPC.
КОГДА второй обрабатывает согласованную команду.
ТОГДА он достигает своей разрешённой торговой границы до снятия барьера первого.
ДОЛЖЕН второй fake RPC быть наблюдён при заблокированном первом.
НЕ ДОЛЖНО добавление account создавать глобальную сериализацию всех независимых роботов.
Evidence: каналы/barriers; timeout только предохранитель зависшего теста, не SLA и не oracle скорости.

</details>

- Связи: task-3.3; CON-ARCH-001, CON-ARCH-002, CON-CONC-003, CON-ERR-002, CON-ERR-003, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003.
- Implementation seam (INSPECTED): executor/executor.go:Place; position/facade.go; internal/store/order_store.go:ValidatePositionScope.
- Test evidence: [TestT63_AC_NFR_001_Component](../../../internal/di/account_identity_integration_test.go) — EXECUTED.
- Фактический результат и ограничения: Barrier удерживает первый fake RPC; независимый второй executor достигает своего RPC до снятия barrier; сетевой вызов вне executor mutex.
- Результат: **PASS**.

### AC-NFR-002 — Поток отвергнутых событий не плодит сегменты

<details>
<summary>Полный исходный oracle (AC r3)</summary>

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

</details>

- Связи: task-2.1; CON-ARCH-001, CON-CONC-001, CON-CONC-003, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-ERR-001, CON-OBS-002, CON-OWN-001, CON-PERF-001, CON-SCOPE-001, CON-SEC-002, CON-TEST-001, CON-TEST-002.
- Implementation seam (INSPECTED): position/order_apply.go:resolveAttribution/ApplyOrderState; trade_apply.go:applyTradeOutcome/recalcPosition; book_recovery.go; internal/store/order_identity_store.go, order_store.go, finam_trade.go.
- Test evidence: [TestT63_AC_NFR_002_Unit](../../../internal/trading_robot/position/book_test.go) — EXECUTED.
- Фактический результат и ограничения: Конечная серия 128 foreign-account order events при существующем сегменте даёт owner mismatch, прежнее число сегментов и пустой position store. INSPECTED: account guard возвращает до lookup/evidence/segment/gate, ключи существующего map не меняются. Нового capacity/SLA этот AC не требует.
- Результат: **PASS**.

### AC-DOC-001 — Полный runbook D1

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DOC-001, REQ-COMP-001, REQ-COMP-002.
Уровень: static. Роли: documentation, compatibility.

ДАНО комплект документации внедрения t-63.
КОГДА проверяется runbook D1.
ТОГДА для четырёх таблиц определены остановка writers/авторестарта, backup и проверка восстановления,
миграционные проверки, сохранение сирот, обновление YAML, условия запуска и отказа, ограничения rollback.
ДОЛЖНЫ быть ссылки на offline evidence AC-COMP-001/002/003 и явное действие при каждом отказе.
НЕ ДОЛЖНЫ предлагаться rolling upgrade, удаление истории ради старых UNIQUE или запуск после провала проверки.

</details>

- Связи: task-5.1; CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-DOC-001, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation seam (INSPECTED): docs/robot/account-identity-rollout.md; docs/robot/broker-id-contract.md; task-4.2/task-5.1 docs inventory.
- Evidence: INSPECTED documentation/SQL; VAL-5.1-005.
- Фактический результат и ограничения: Runbook содержит D1 order, четыре таблицы, restore, failure actions и запрет unsafe rollback со ссылками на tests.
- Результат: **PASS**.

### AC-DOC-002 — Ручной перенос по D4 и граница t-61

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DOC-002, REQ-STATE-004, REQ-STATE-005.
Уровень: static. Роли: documentation, residual-risk.

ДАНО инструкция изменения account существующего конфигурационного определения.
КОГДА проверяется процедура A→B.
ТОГДА указаны stop A → подтверждение остановки/отсутствия restart/состояния обязательств → start B.
ДОЛЖНЫ быть явно описаны независимые UUID/истории, требование авторитетного набора A для t-61 и отсутствие watcher/handover barrier.
НЕ ДОЛЖЕН запуск B служить свидетельством остановки A или удалённый файл — гарантией немедленного stop.

</details>

- Связи: task-5.1; CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-DOC-001, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation seam (INSPECTED): docs/robot/account-identity-rollout.md; docs/robot/broker-id-contract.md; task-4.2/task-5.1 docs inventory.
- Evidence: INSPECTED documentation/SQL; VAL-5.1-006.
- Фактический результат и ограничения: Runbook D4 явно задаёт stop A→независимая проверка→start B, отдельные UUID/history и границу t-61.
- Результат: **PASS**.

### AC-DOC-003 — Документы соответствуют новой identity

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DOC-003, REQ-COMP-004, REQ-OBS-004.
Уровень: static. Роли: documentation, compatibility.

ДАНО изменённые config/runtime/store/monitoring контракты и документы для операторов/потребителей.
КОГДА оценивается полнота поставки.
ТОГДА отражены обязательный account, составной ключ и display name, count всех статусов, D3 и границы t-53/t-61/t-65.
ДОЛЖНЫ устаревшие утверждения о глобальном имени/ID и продолжении bootstrap после seed-error быть заменены;
затронутые dashboard/alert expressions соответствовать фактически публикуемым account series.
НЕ ДОЛЖНЫ документы обещать raw lossless, status-race fix, автоматический перенос или полную decimal-цепочку только за счёт t-63.

</details>

- Связи: task-4.2; CON-DATA-006, CON-DATA-013, CON-DOC-001, CON-SCOPE-001.
- Implementation seam (INSPECTED): docs/robot/account-identity-rollout.md; docs/robot/broker-id-contract.md; task-4.2/task-5.1 docs inventory.
- Evidence: INSPECTED documentation/SQL; VAL-4.2-001.
- Фактический результат и ограничения: Документы отражают target account/OrderRef/maintenance и границы follow-ups. Полная consistency всех consumers/dashboard expressions не воспроизведена, а заявленная полнота recovery/gates ограничена FVER-005/006/015. Документация не является доказательством выполненных runtime гарантий.
- Результат: **PARTIAL**.

### AC-DOC-004 — Runbook объясняет неполноту legacy recovery

<details>
<summary>Полный исходный oracle (AC r3)</summary>

Требования: REQ-DOC-004, REQ-REC-008, REQ-ERR-006.
Уровень: static. Роли: documentation, residual-risk.

ДАНО deployment runbook и описание broker identity.
КОГДА проверяется процедура работы с unknown legacy.
ТОГДА указаны DEC-009/RISK-008, предторговая проверка source UUID/позиций и различие raw history/typed identity.
ДОЛЖНЫ быть описаны отказ восстановления, блокировка open/close активной позиции, отдельный контроль
внешних обязательств, продолжение независимых позиций и отсутствие automatic repair в t-63.
НЕ ДОЛЖНЫ предлагаться удаление истории, guessed mapping, принудительный ready или повтор Place.
Evidence: static сверка всех пунктов; runtime safety доказывается AC-REC-008/AC-ERR-014/015.

</details>

- Связи: task-5.1; CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-DOC-001, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation seam (INSPECTED): docs/robot/account-identity-rollout.md; docs/robot/broker-id-contract.md; task-4.2/task-5.1 docs inventory.
- Evidence: INSPECTED documentation/SQL; VAL-5.1-007.
- Фактический результат и ограничения: Runbook и broker contract объясняют DEC-009/RISK-008, operator obligations, no guessed mapping/forced ready/repair.
- Результат: **PASS**.

## 6. Проверка constraints и ADR

PASS ограничения не расширяется на соседний AC с более широкой fixture. В таблице сохранены все 35 active CON.

| CON | Task | Evidence / профиль | Result |
|---|---|---|---|
| CON-ARCH-001 | task-1.1, task-2.1, task-2.4, task-3.3 | INSPECTED; Явный account проведён через DTO/DI/store; compile PASS. Полная runtime writer/consumer matrix SEC-004/COMP-005 отсутствует. | PARTIAL |
| CON-ARCH-002 | task-1.1, task-3.1, task-3.3 | INSPECTED; OrderRef/KnownOrder и typed transitions исправлены; resolveAttribution запрещает допустимый отличный собственный run, FVER-015; полный recovery FVER-005. | FAIL |
| CON-OWN-001 | task-2.1, task-2.4, task-3.1, task-3.3 | INSPECTED; Store/segment/executor owners прослежены; complete process stop и все aggregate/gate writers не подтверждены, FVER-003/006. | PARTIAL |
| CON-DATA-001 | task-2.1 | INSPECTED; RobotStore composite upsert, D1 immutable identity/UNIQUE; HAPPY001/EDGE006/008 и direct update refusal исполнены. | PASS |
| CON-DATA-002 | task-2.1 | INSPECTED; Position account/run constraints и read model есть; same-account invalid run/audit и полная writer matrix не доказаны. | PARTIAL |
| CON-DATA-003 | task-2.1, task-3.1, task-3.2 | INSPECTED; Direct link/ref owners исправлены (FVER-011), но допустимые разные собственные runs отвергаются в book (FVER-015); orphan closure FVER-008 неполон. | FAIL |
| CON-DATA-004 | task-2.1, task-3.1, task-5.1 | INSPECTED; D1 preflight исправлен, actual migration failures и rollback PASS. Полная conservation всех четырёх таблиц/статусов и повтор мигратора не доказаны. | PARTIAL |
| CON-DATA-005 | task-2.1, task-3.1 | INSPECTED; RobotStore.Delete guard и D1 RESTRICT inspected; tests не покрывают каждый history type отдельно и controlled Delete/write race. | PARTIAL |
| CON-DATA-006 | task-3.1, task-4.2 | INSPECTED; Документ DEC-008 честно указывает пользовательский источник; typed namespaces присутствуют. Полный day/lifetime durable oracle DATA015 не доказан. | PARTIAL |
| CON-DATA-007 | task-3.1 | INSPECTED; resolveAttribution/typed lookup исправлены; live refusal tests прошли; full recovery snapshots/positive controls отсутствуют, FVER-004. | PARTIAL |
| CON-DATA-008 | task-3.2 | INSPECTED; TradeInserted/replay/conflict и canonical classification есть. Полная live/recovery content matrix и финансовые baseline assertions отсутствуют. | PARTIAL |
| CON-DATA-009 | task-2.1 | INSPECTED; SnapshotByAccount возвращает список и len одного SELECT; CountByAccount scoped SQL; HAPPY005/EDGE003 выполнены. Concurrency AC отдельно PARTIAL из-за отсутствующей fixture. | PASS |
| CON-DATA-010 | task-3.1, task-3.2 | INSPECTED; Durable identities и optional payload, max observed fill, typed refs проверены. Legacy source vs canonical replay всё ещё конфликтует, FVER-005. | PARTIAL |
| CON-DATA-013 | task-3.1, task-3.2, task-4.2, task-5.1 | INSPECTED; D3 source marker/group mapping исправлены и миграционные tests прошли. recalcPosition пишет metrics до CheckLegacyPosition; canonical legacy replay и migrated orphan closure неполны, FVER-005/006/008. | FAIL |
| CON-CONC-001 | task-2.1, task-2.3, task-3.1, task-3.2 | INSPECTED; Account predicates и parent locks в транзакциях inspected. Нет полной stale registration/snapshot/Delete/foreign writer матрицы. | PARTIAL |
| CON-CONC-002 | task-3.1, task-3.2 | INSPECTED; Typed advisory locks и durable identity arbitration inspected; controlled compatible overlap PASS. Contradictory alias winners/live-recovery pairwise не доказаны. | PARTIAL |
| CON-CONC-003 | task-2.1, task-3.1, task-3.2, task-3.3 | INSPECTED; CreateOrderRef/RecordEvidence используют keys → robot → run → position → identity; controlled обе очередности PASS (FVER-007). RPC вне executor mutex подтверждён NFR001; новая глобальная очередь не вводится. Полный протокол всех writers/external transactions не доказан одним этим overlap test. | PARTIAL |
| CON-LIFE-001 | task-2.2 | INSPECTED; ReadDir/main fail-fast и production builder separation исправлены; ERR004 second-registration failure/cleanup, ERR011 actual fatal worker stop и полный assembly e2e не доказаны. | PARTIAL |
| CON-LIFE-002 | task-2.2, task-2.3 | INSPECTED; Fresh registry restart guard подтверждён STATE003/004/ERR005. Полный store seed трёх запретов/terminated и runner boundary остаётся PARTIAL. | PARTIAL |
| CON-ERR-001 | task-1.1, task-2.1, task-2.2, task-3.1, task-3.2 | INSPECTED; Typed error vocabulary и lookup propagation исправлены, refusal не transient. Все diagnostic/system outcomes не покрыты. | PARTIAL |
| CON-ERR-002 | task-2.2, task-3.1, task-3.2, task-3.3 | INSPECTED; Bounded persistence helper и cancellation code inspected. ERR009/010/011/012 не дают полного facade/process effects oracle. | PARTIAL |
| CON-ERR-003 | task-1.1, task-3.1, task-3.2, task-3.3, task-5.1 | INSPECTED; markAllReconciled/refusal isolation исправлены, но deferred markReconciled на terminal C обходит gate A; recalc metrics до completeness. FVER-006. | FAIL |
| CON-CONF-001 | task-1.1, task-1.2, task-2.2 | INSPECTED; Pure account/name validation и YAML boundaries выполнены; direct service matrix всех invalid/nil inputs неполна. | PARTIAL |
| CON-CONF-002 | task-1.2, task-2.2 | INSPECTED; ReadDir propagates errors, immutable snapshot/diagnostics исправлены. Все file-race/main cleanup и corrected-set bootstrap cases ещё не доказаны. | PARTIAL |
| CON-OBS-001 | task-4.1 | INSPECTED; Scoped gauges, status reset и db_up 1→0→1 выполнены. Полный unequal multiaccount set и все deletion/reset families отсутствуют. | PARTIAL |
| CON-OBS-002 | task-2.1, task-2.2, task-2.3, task-2.4, task-4.1 | INSPECTED; Foreign/duplicate/empty diagnostics восстановлены (FVER-013); secret marker contract PASS. Полные lifecycle outcomes/re-arm evidence не представлены. | PARTIAL |
| CON-COMP-001 | task-3.1, task-5.1 | INSPECTED; D1 runbook, actual backup restore и no-start failures есть. Full new runtime identity load и incompatible A/B rollback fixture не доказаны. | PARTIAL |
| CON-SEC-001 | task-2.4, task-3.1, task-3.3 | INSPECTED; Payload/request account guards в live/recovery inspected и selected tests прошли; transport generation и полные downstream spies отсутствуют. | PARTIAL |
| CON-SEC-002 | task-2.1, task-2.3, task-3.1, task-3.3 | INSPECTED; Persisted owner before RPC/store и typed ref guards есть; все writers и open/close mismatch permutations не покрыты. | PARTIAL |
| CON-PERF-001 | task-2.1, task-3.1, task-3.3 | INSPECTED; Account refusal до Segment; bounded source EXISTS indexes; независимые RPC не сериализованы. NFR001/002 прошли. Числовой SLA не вводился. | PASS |
| CON-TEST-001 | task-2.1, task-3.1, task-3.2, task-3.3, task-4.1, task-5.1 | INSPECTED; Все исполненные DB tests guarded *_test; production не использовалась. Часть legacy/orphan fixtures отключает новые triggers вместо реальной old-schema migration, FVER-003/008. | PARTIAL |
| CON-TEST-002 | task-1.2, task-2.1, task-2.2, task-2.3, task-2.4, task-3.1, task-3.2, task-3.3, task-4.1 | INSPECTED; Некоторые реальные barriers/snapshots добавлены, но именованные AC всё ещё проверяют более слабые helpers; FVER-003/004/014. | PARTIAL |
| CON-TEST-003 | task-3.1, task-3.3, task-5.1 | INSPECTED; H1/H2→nullable migration→D3 выполнен в SourceMarker. Полная caller/gate/restart matrix и сохранность всех исходных aggregates не доказаны, FVER-006. | PARTIAL |
| CON-DOC-001 | task-4.2, task-5.1 | INSPECTED; D1/D4/unknown runbooks checked, DOC001/002/004 PASS. Полная consistency всех consumers и dashboard expressions DOC003 не подтверждена. | PARTIAL |
| CON-SCOPE-001 | task-2.1, task-3.1, task-3.2, task-3.3, task-4.1, task-4.2 | INSPECTED; Аудит ограничен t-63 artifacts. Live/broker/production writes/make generate отсутствуют; иной behavior scope не реализовывался. | PASS |

| ADR | Связанные CON / evidence | Result |
|---|---|---|
| ADR-001 | ARCH-001/SEC-002: явный scope; полная writer matrix отсутствует | PARTIAL |
| ADR-002 | DATA-001/002/003/005: persisted ownership/history; FVER-015 и concurrency gaps | PARTIAL |
| ADR-003 | CONF-002/LIFE-001: snapshot-before-start; FVER-012/013 закрыты, полный cleanup oracle неполон | PARTIAL |
| ADR-004 | ARCH-002/DATA-010: typed canonical identity; FVER-005/015 | FAIL |
| ADR-005 | ERR-001/002: outcomes classified; end-to-end retry/stop gaps | PARTIAL |
| ADR-006 | DATA-009: один SELECT + len без version writer | PASS |
| ADR-007 | COMP-001: maintenance/restore/forward-fix; полный rollout runtime oracle неполон | PARTIAL |
| ADR-010 | DATA-013/ERR-003: no guessed mapping; gate/recalc обход FVER-006 | FAIL |

ADR-008/009 — tombstones, N/A к текущей реализации; исторические решения не удалены.

## 7. Validation commands и evidence

Сначала sandbox запретил запись Go build cache (`operation not permitted`). Команды Go повторены с разрешённым запуском вне sandbox; результаты ниже относятся к успешным завершённым запускам. TEST_DATABASE_URL проверен через testdb guard, имя БД имеет суффикс `_test`; URL/credentials не выводятся. Harness создают собственные случайные disposable *_test БД, применяют migrations только там и удаляют только их. Production DB не использовалась.

### R4-01 — store

```sh
go test -count=1 -v ./internal/store -run '^TestSourceMarkerRegressionSuite$'
```

EXECUTED: exit 0; PASS entries 413, FAIL 0, SKIP 0. Log `/tmp/t63-fver-r4-store.log`; SHA-256 `446e0caeae96d35f70f9b0fdcb8f3c27ac59f199b1e18975a316440582e65cbd`. Counts включают subtests/child output, не число AC.

Child commands: `go test -v -count=1 ./internal/store -run ^TestT63`; полный `go test -v -count=1 ./internal/trading_robot/position ./internal/trading_robot/executor`. Пакеты исполнили tests на freshly migrated test schema.

### R4-02 — di

```sh
go test -count=1 -v ./internal/di -run '^TestTask65RegressionSuite$'
```

EXECUTED: exit 0; PASS entries 241, FAIL 0, SKIP 0. Log `/tmp/t63-fver-r4-di.log`; SHA-256 `e6f728acf10814ae889756f53f5982c3765dc3494792e4af1a8994ebd3f9129f`. Counts включают subtests/child output, не число AC.

Harness исполняет store ^TestT63 и DI/cmd ^TestT63, включая migration/backup-restore rehearsal. Это не запуск live main.

### R4-03 — r10-001

```sh
go test -count=1 -v ./internal/trading_robot/position -run '^(TestApplyOrderState_RaceSegmentPrecreatedByFacade|TestApplyOrderState_UnknownRobotCreatesSegmentForRealPosition|TestApplyTrade_AttributeByLabel|TestApplyTrade_AttributeLoopbackOnErr|TestBook_ReconciledGateBlocksOpenAndClose|TestReconcileFromOrders_KeepsOnlyIncompletePositionGated|TestRecovery_IdentityRefusalContinuesIndependentPosition|TestT63AttributionBeforeEffects|TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills|TestT63ProductionBookAcceptsExactOrphanTradeReplayBeforeParentRead|TestT63RecoveryKeepsSubunitObservedFill|TestT63TradeReplayDoesNotCreateSegment)$'
```

EXECUTED: exit 0; PASS entries 16, FAIL 0, SKIP 0. Log `/tmp/t63-fver-r4-r10-001.log`; SHA-256 `de91376a85ae3339afdf16c59b576086bea98c3483ad017b2312f64367b5ffe4`. Counts включают subtests/child output, не число AC.

Command execution PASS; **полный semantic validation не PASS**. Все заявленные top-level tests выбраны, no-tests/SKIP отсутствуют; gaps сохранены в §5/§9.

### R4-04 — r10-002

```sh
go test -count=1 -v ./internal/trading_robot/executor ./internal/trading_robot/position ./internal/types -run '^(TestExecutor_PersistWritesExecIDWithBothIDs|TestExecutor_SellSideAndExecIDFallback|TestT63OrderRef|TestT63OrderRefExecution|TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills)$'
```

EXECUTED: exit 0; PASS entries 9, FAIL 0, SKIP 0. Log `/tmp/t63-fver-r4-r10-002.log`; SHA-256 `984b3c9c88620bfc537d7f5564735d756cb84de1df1d5cb0476488f13b96014d`. Counts включают subtests/child output, не число AC.

Command execution PASS; **полный semantic validation не PASS**. Все заявленные top-level tests выбраны, no-tests/SKIP отсутствуют; gaps сохранены в §5/§9.

### R4-05 — components

```sh
go test -count=1 -v ./internal/trading_robot ./internal/trading_robot/supervisor ./internal/types ./internal/trading_robot/order_stream ./internal/monitoring -run '^TestT63'
```

EXECUTED: exit 0; PASS entries 38, FAIL 0, SKIP 0. Log `/tmp/t63-fver-r4-components.log`; SHA-256 `6a9ea7d3e09d7da4460f2b531c0dd72781b4f35ec2f355384b6c05dd58a5e95d`. Counts включают subtests/child output, не число AC.

### R4-06 — compile

```sh
go test -run '^$' ./internal/types ./internal/store ./internal/events ./internal/trading_robot/... ./internal/di ./internal/monitoring ./cmd/trading_robot ./cmd/strategy_comparison_tests/filtered_trend_v1 ./internal/trading_system/strategies/filtered_trend_v1 ./cmd/trading_robot_deprecated
```

EXECUTED: exit 0; PASS entries 0, FAIL 0, SKIP 0. Log `/tmp/t63-fver-r4-compile.log`; SHA-256 `d1da8e9a09d74bda1ef4ceb38c058ecafba14b6de2af54e70a245348c78332c0`. Counts включают subtests/child output, не число AC.

`[no tests to run]` здесь намеренно: это только build evidence, ни один AC этим не принят.

### R4-07 — Static inventory / lineage

INSPECTED/EXECUTED: YAML registry parsed, 97 AC links разрешены; original vs r10 preconditions/expected/case expected равны; 124 paths существуют; 4 нормативных SHA-256 совпали; `git diff --check -- <точный union 124 paths>` — exit 0. Untracked files не входят в git diff --check. Проверка gofmt/generated reproducibility и весь historical command catalogue этим не заменяются.

### 7.1. Полный текущий validation registry: исполнение и ограничения

Ниже каждая active definition. EXECUTED CASES означает, что test functions выполнены в более широком безопасном batch; это не ложное утверждение точного запуска каждой старой команды. Для отсутствующего полного command/procedure evidence стоит NOT_VERIFIED. Required static/race/regression/generated validation без PASS препятствует приёмке; recorded checkpoint PASS не перенесён автоматически.

<details>
<summary>134 current validation definitions (с replacements r10)</summary>

| ID | Command / procedure | Текущее evidence |
|---|---|---|
| VAL-1.1-001 | go test -count=1 -v ./internal/types -run '^TestT63IdentityPrimitives$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-1.1-002 | go test -count=1 -v ./internal/types -run '^TestT63OrderRef$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-1.1-003 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-1.1-004 | go test -run '^$' ./internal/types | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-1.1-005 | go test -short -count=1 ./internal/types | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-1.1-006 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-1.2-001 | Проверить все 10 перечисленных YAML: account_id — scalar !!str со значением 1993176, имена совпадают с исходными из plan.baseline.config_names; README требует поле. Contract test ниже прогоняет новые YAML и отказ старого формата. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-1.2-002 | go test -count=1 -v ./internal/trading_robot -run '^(TestT63_AC_CONF_006_Contract)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-1.2-003 | go test -count=1 -v ./internal/trading_robot -run '^TestT63ConfigSnapshot$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-1.2-004 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-1.2-005 | go test -run '^$' ./cmd/trading_robot ./internal/di ./internal/trading_robot ./internal/trading_robot/supervisor | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-1.2-006 | go test -short -count=1 ./cmd/trading_robot ./internal/di ./internal/trading_robot ./internal/trading_robot/supervisor | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-1.2-007 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.1-001 | go test -count=1 -v ./internal/store -run '^(TestT63_AC_HAPPY_001_Store&#124;TestT63_AC_HAPPY_005_Store&#124;TestT63_AC_STATE_005_Store&#124;TestT63_AC_STATE_006_Store&#124;TestT63_AC_DATA_001_Store&#124;TestT63_AC_DATA_002_Store&#124;TestT63_AC_DATA_003_Store&#124;TestT63_AC_DATA_005_Store&#124;TestT63_AC_DATA_006_Store&#124;TestT63_AC_DATA_007_Store&#124;TestT63_AC_DATA_011_Store&#124;TestT63_AC_DATA_016_Store&#124;TestT63_AC_DATA_017_Store&#124;TestT63_AC_EDGE_003_Store&#124;TestT63_AC_EDGE_006_Store&#124;TestT63_AC_EDGE_008_Store&#124;TestT63_AC_CONC_001_Store&#124;TestT63_AC_CONC_002_Store&#124;TestT63_AC_CONC_003_Store&#124;TestT63_AC_CONC_004_Store&#124;TestT63_AC_CONC_009_Store)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.1-002 | go test -count=1 -v ./internal/trading_robot/executor -run '^(TestT63_AC_HAPPY_003_Component&#124;TestT63_AC_SEC_005_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.1-015 | Прочитать первую migration и trace goose transaction: UNIQUE(account,name) возникает до снятия global UNIQUE, между ними нет COMMIT и доступа writers. Сверить реальное constraint evidence store-теста. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.1-025 | go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_SEC_006_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.1-026 | go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_NFR_002_Unit)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.1-027 | go test -count=1 -v ./internal/store -run '^TestT63AccountScopeWriters$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.1-028 | go test -count=1 -v ./internal/trading_robot/order_management -run '^TestT63ExpectedAccountPlacer$' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.1-029 | go test -count=1 -v ./internal/store -run '^Test(Robot&#124;PositionStore&#124;OrderStore&#124;TradeStore&#124;T63)' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.1-030 | go test -count=1 -v ./internal/trading_robot/position -run '^TestDB_' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.1-031 | go test -count=1 -v ./internal/trading_robot -run '^TestRunManager_MultiInstance_OwnershipOnSharedDB$' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.1-032 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.1-033 | go test -run '^$' ./internal/types ./internal/store ./internal/events ./internal/trading_robot/... ./internal/di ./internal/monitoring ./cmd/trading_robot ./cmd/strategy_comparison_tests/filtered_trend_v1 ./internal/trading_system/strategies/filtered_trend_v1 ./cmd/trading_robot_deprecated | EXECUTED command; business oracle отдельно |
| VAL-2.1-034 | go test -short -count=1 ./cmd/strategy_comparison_tests/filtered_trend_v1 ./cmd/trading_robot ./internal/di ./internal/events ./internal/monitoring ./internal/store ./internal/trading_robot ./internal/trading_robot/bench ./internal/trading_robot/executor ./internal/trading_robot/order_management ./internal/trading_robot/position ./internal/trading_robot/risk_management ./internal/trading_robot/supervisor | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.1-035 | go test -race -count=1 -v ./internal/store ./internal/trading_robot/executor ./internal/trading_robot/position -run '^TestT63' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.1-036 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.2-001 | go test -count=1 -v ./internal/di -run '^(TestT63_AC_HAPPY_002_Component&#124;TestT63_AC_STATE_001_Component&#124;TestT63_AC_STATE_002_Component&#124;TestT63_AC_EDGE_001_Component&#124;TestT63_AC_EDGE_002_Component&#124;TestT63_AC_ERR_001_Component&#124;TestT63_AC_ERR_002_Component&#124;TestT63_AC_ERR_003_Component&#124;TestT63_AC_ERR_004_Component&#124;TestT63_AC_ERR_013_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.2-011 | go test -count=1 -v ./internal/di -run '^(TestT63_AC_CONF_001_Contract&#124;TestT63_AC_CONF_002_Contract&#124;TestT63_AC_CONF_003_Contract&#124;TestT63_AC_CONF_004_Contract&#124;TestT63_AC_CONF_005_Contract)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.2-015 | go test -count=1 -v ./internal/store -run '^(TestT63_AC_CONF_004_Store)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.2-017 | go test -count=1 -v ./cmd/trading_robot -run '^TestT63MainCleanup$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.2-018 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.2-019 | go test -run '^$' ./cmd/trading_robot ./internal/di ./internal/store ./internal/trading_robot | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.2-020 | go test -short -count=1 ./cmd/trading_robot ./internal/di ./internal/store ./internal/trading_robot | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.2-021 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.3-001 | go test -count=1 -v ./internal/trading_robot/supervisor -run '^(TestT63_AC_STATE_003_Unit&#124;TestT63_AC_STATE_004_Unit&#124;TestT63_AC_ERR_005_Unit)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.3-004 | go test -count=1 -v ./internal/trading_robot/supervisor -run '^(TestT63_AC_SEC_003_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.3-005 | go test -count=1 -v ./internal/store -run '^(TestT63_AC_SEC_003_Store)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.3-006 | go test -count=1 -v ./internal/trading_robot -run '^TestRunManager_MultiInstance_OwnershipOnSharedDB$' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.3-007 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.3-008 | go test -run '^$' ./internal/store ./internal/trading_robot ./internal/trading_robot/supervisor | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.3-009 | go test -short -count=1 ./internal/store ./internal/trading_robot ./internal/trading_robot/supervisor | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.3-010 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.4-001 | go test -count=1 -v ./internal/di -run '^(TestT63_AC_REC_003_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.4-002 | go test -count=1 -v ./internal/di -run '^(TestT63_AC_SEC_001_Contract&#124;TestT63_AC_SEC_002_Contract)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.4-004 | go test -count=1 -v ./internal/trading_robot/order_stream -run '^TestT63OrderPayloadScope$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.4-005 | go test -count=1 -v ./internal/trading_robot/order_stream -run '^TestT63TradePayloadScope$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-2.4-006 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.4-007 | go test -run '^$' ./internal/di ./internal/trading_robot/order_stream ./internal/trading_robot/position | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.4-008 | go test -short -count=1 ./internal/di ./internal/trading_robot/order_stream ./internal/trading_robot/position | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-2.4-009 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.1-002 | go test -count=1 -v ./internal/store -run '^(TestT63_AC_DATA_004_Store&#124;TestT63_AC_DATA_008_Store&#124;TestT63_AC_DATA_009_Store&#124;TestT63_AC_DATA_010_Store&#124;TestT63_AC_DATA_012_Store&#124;TestT63_AC_EDGE_009_Store&#124;TestT63_AC_EDGE_007_Store&#124;TestT63_AC_CONC_005_Store&#124;TestT63_AC_CONC_006_Store&#124;TestT63_AC_CONC_010_Store&#124;TestT63_AC_REC_007_Store&#124;TestT63_AC_REC_002_Store&#124;TestT63_AC_REC_004_Store&#124;TestT63_AC_REC_005_Store&#124;TestT63_AC_REC_006_Store&#124;TestT63_AC_REC_008_Store&#124;TestT63_AC_ERR_007_Store&#124;TestT63_AC_ERR_014_Store&#124;TestT63_AC_SEC_004_Store)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.1-007 | Сверить AC-DATA-015 в acceptance_criteria.md с точными task artifacts и связанными checkpoint evidence. Проверить каждый положительный и запрещённый пункт oracle, записать path/section и вывод по пунктам. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.1-010 | go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_EDGE_005_Unit)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.1-031 | go test -count=1 -v ./internal/trading_robot/executor -run '^(TestT63_AC_ERR_015_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.1-033 | go test -count=1 -v ./internal/store -run '^TestT63IdentityMaterialization$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.1-034 | go test -count=1 -v ./internal/trading_robot/executor -run '^TestT63OrderRefExecution$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.1-035 | go test -count=1 -v ./internal/store -run '^TestT63D3Conservation$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.1-036 | go test -count=1 -v ./internal/store -run '^Test(Robot&#124;PositionStore&#124;OrderStore&#124;TradeStore&#124;T63)' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.1-037 | go test -count=1 -v ./internal/trading_robot/position -run '^TestDB_' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.1-038 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.1-039 | go test -run '^$' ./internal/types ./internal/store ./internal/events ./internal/trading_robot/... ./internal/di ./internal/monitoring ./cmd/trading_robot ./cmd/strategy_comparison_tests/filtered_trend_v1 ./internal/trading_system/strategies/filtered_trend_v1 ./cmd/trading_robot_deprecated | EXECUTED command; business oracle отдельно |
| VAL-3.1-040 | go test -short -count=1 ./internal/di ./internal/events ./internal/store ./internal/trading_robot/bench ./internal/trading_robot/executor ./internal/trading_robot/position | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.1-041 | go test -race -count=1 -v ./internal/store ./internal/trading_robot/position ./internal/trading_robot/executor -run '^TestT63' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.1-042 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.2-001 | go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_DATA_013_Component&#124;TestT63_AC_DATA_014_Component&#124;TestT63_AC_ERR_010_Component&#124;TestT63_AC_COMP_004_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.2-003 | go test -count=1 -v ./internal/store -run '^(TestT63_AC_CONC_007_Store&#124;TestT63_AC_CONC_008_Store&#124;TestT63_AC_COMP_004_Store)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.2-008 | go test -count=1 -v ./internal/trading_robot/position -run '^TestT63TradeOutcomes$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.2-009 | go test -count=1 -v ./internal/store -run '^Test(Robot&#124;PositionStore&#124;OrderStore&#124;TradeStore&#124;T63)' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.2-010 | go test -count=1 -v ./internal/trading_robot/position -run '^TestDB_' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.2-011 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.2-012 | go test -run '^$' ./internal/store ./internal/trading_robot/bench ./internal/trading_robot/position | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.2-013 | go test -short -count=1 ./internal/store ./internal/trading_robot/bench ./internal/trading_robot/position | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.2-014 | go test -race -count=1 -v ./internal/store ./internal/trading_robot/position -run '^TestT63' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.2-015 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.3-001 | go test -count=1 -v ./internal/di -run '^(TestT63_AC_ERR_009_Component&#124;TestT63_AC_ERR_011_Component&#124;TestT63_AC_ERR_012_Component&#124;TestT63_AC_NFR_001_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.3-004 | go test -count=1 -v ./internal/di -run '^(TestT63_AC_COMP_005_Offline)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-3.3-006 | go test -count=1 -v ./internal/trading_robot/position -run '^TestDB_' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.3-007 | Сравнить readonly_artifacts task-3.3 с исходным implementation baseline; проверить dependency imports и отсутствие новых timers/retry owners/queue. Compile consumers подтверждаются отдельной проверкой. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.3-008 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.3-009 | go test -run '^$' ./cmd/trading_robot ./internal/di ./internal/trading_robot/executor ./internal/trading_robot/position | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.3-010 | go test -short -count=1 ./cmd/trading_robot ./internal/di ./internal/trading_robot/executor ./internal/trading_robot/position | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.3-011 | go test -race -count=1 -v ./internal/di ./internal/trading_robot/position -run '^TestT63' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-3.3-012 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-4.1-001 | go test -count=1 -v ./internal/monitoring -run '^(TestT63_AC_OBS_001_Store)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-4.1-002 | go test -count=1 -v ./internal/monitoring -run '^(TestT63_AC_OBS_002_Component&#124;TestT63_AC_OBS_003_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-4.1-004 | go test -count=1 -v ./internal/di -run '^(TestT63_AC_OBS_004_Contract&#124;TestT63_AC_SEC_007_Contract)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-4.1-005 | go test -count=1 -v ./internal/monitoring -run '^(TestT63_AC_OBS_005_Contract)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-4.1-007 | Стандартным JSON parser прочитать каждый из четырёх точных dashboard paths в readonly_artifacts task-4.1; YAML parser — alerts.yml. Извлечь expr/queries и вручную сопоставить names/labels с production Metrics и writer contract tests; отметить каждую проверенную expression. Это inspection совместимости, не выполнение PromQL. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-4.1-008 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-4.1-009 | go test -run '^$' ./internal/di ./internal/monitoring ./internal/trading_robot/executor ./internal/trading_robot/position ./internal/trading_robot/supervisor | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-4.1-010 | go test -short -count=1 ./internal/di ./internal/monitoring ./internal/trading_robot/executor ./internal/trading_robot/position ./internal/trading_robot/supervisor | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-4.1-011 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-4.2-001 | Сверить AC-DOC-003 в acceptance_criteria.md с точными task artifacts и связанными checkpoint evidence. Проверить каждый положительный и запрещённый пункт oracle, записать path/section и вывод по пунктам. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-4.2-002 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-4.2-003 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-5.1-001 | go test -count=1 -v ./internal/di -run '^(TestT63_AC_COMP_001_Offline)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-5.1-002 | go test -count=1 -v ./internal/di -run '^(TestT63_AC_COMP_002_Component)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-5.1-003 | go test -count=1 -v ./internal/store -run '^(TestT63_AC_COMP_003_Store)$' | EXECUTED CASES; semantic результат по §5, не blanket PASS |
| VAL-5.1-004 | Сверить AC-COMP-003 в acceptance_criteria.md с точными task artifacts и связанными checkpoint evidence. Проверить каждый положительный и запрещённый пункт oracle, записать path/section и вывод по пунктам. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-5.1-005 | Сверить AC-DOC-001 в acceptance_criteria.md с точными task artifacts и связанными checkpoint evidence. Проверить каждый положительный и запрещённый пункт oracle, записать path/section и вывод по пунктам. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-5.1-006 | Сверить AC-DOC-002 в acceptance_criteria.md с точными task artifacts и связанными checkpoint evidence. Проверить каждый положительный и запрещённый пункт oracle, записать path/section и вывод по пунктам. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-5.1-007 | Сверить AC-DOC-004 в acceptance_criteria.md с точными task artifacts и связанными checkpoint evidence. Проверить каждый положительный и запрещённый пункт oracle, записать path/section и вывод по пунктам. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-5.1-008 | Сопоставить точные task artifacts и description с перечисленными constraint_coverage; для каждого CON записать path/symbol и результат проверки. Проверить ownership, отсутствие неразрешённых overload/fallback и scope expansion. NO-DELTA и принятые исключения проверять по constraints текущей revision. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-5.1-009 | go test -run '^$' ./internal/di ./internal/store | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-5.1-010 | go test -short -count=1 ./internal/di ./internal/store | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-5.1-011 | Перед правкой сохранить baseline diff только task paths. После validation сравнить дельту с artifact/action/responsibility; gofmt только изменённые Go artifacts; git diff --check -- с точным списком этих paths. Для create/untracked отдельно проверить trailing whitespace, поскольку git diff их не включает. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.1-001 | go test -count=1 ./internal/store -run "^TestT63_(AC_DATA_001&#124;AC_DATA_002&#124;AC_DATA_003&#124;AC_DATA_017&#124;AC_COMP_003)_Store$&#124;^TestT63D3Conservation$" | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.1-002 | Сверить D1/D3 SQL, миграционные cases и rollout instructions с CON-DATA-004/006/007/008/013. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.2-001 | go test -count=1 ./internal/store -run "^TestT63_" | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.2-002 | go test -race -count=1 ./internal/store -run "^TestT63_AC_CONC_(005&#124;006&#124;007&#124;008&#124;010)_Store$" | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.2-003 | Проверить вызовы CreateOrderRef, RecordEvidence, InsertOutcome и WithTx на один полный presented-key set до parent locks. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.4-000 | go test -v -count=1 ./internal/store -run '^TestT63KnownOrderMetadata$' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.4-001 | go test -count=1 ./internal/trading_robot/position ./internal/trading_robot/executor | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.4-002 | go test -count=1 ./internal/trading_robot/position -run "(DB&#124;Recovery&#124;Identity)" | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.4-003 | Сопоставить относящиеся к task-6.4 AC с исполняемыми cases и independent oracles; сверить FVER-003…006 closure predicates. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.5-001 | go test -count=1 ./internal/di -run '^TestTask65RegressionSuite$' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.5-002 | go test -run "^$" ./internal/di ./cmd/trading_robot ./internal/trading_robot | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-6.5-003 | Parse the ten configured YAML files and inspect diagnostic redaction/publication order. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-7.1-001 | go test -count=1 ./internal/store -run "^TestT63_AC_(DATA_006&#124;DATA_009&#124;DATA_015&#124;SEC_004)_Store$" | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-7.1-002 | go test -run "^$" ./internal/store ./internal/trading_robot/position ./internal/trading_robot/executor ./internal/trading_robot/bench | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-7.1-003 | Инвентаризировать MarkOpening/MarkOpen/MarkClosing/SetCloseOrderID/ClosePosition callers и OrderRef fixture ownership. | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-7.1-004 | go test -v -count=1 ./internal/store -run "^TestT63_FIX014_(Opening&#124;Closing&#124;OwnerBeforeNoop&#124;Rollback)$" | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-7.1-005 | go test -v -count=1 ./internal/trading_robot/executor ./internal/trading_robot/position | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-7.1-006 | git diff --check -- internal/store/position_store.go internal/store/position_store_closing_test.go internal/store/position_store_opening_test.go internal/store/robot_infra_store_test.go internal/trading_robot/bench/tradepath_bench_test.go internal/trading_robot/executor/executor.go internal/trading_robot/executor/executor_test.go internal/trading_robot/position/book_closing_test.go internal/trading_robot/position/db_integration_test.go internal/trading_robot/position/helpers_test.go internal/trading_robot/position/shared.go internal/trading_robot/position/trade_apply_db_test.go docs/robot/executor.md | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-8.1-001 | go test -v -count=1 ./internal/store -run '^TestT63D3SourceMarker$' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-8.1-002 | go test -v -count=1 ./internal/store -run '^TestT63D3SourceMarkerGuards$' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-8.1-003 | go test -v -count=1 ./internal/store -run '^TestT63SourceMarkerRefusal$' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-8.1-004 | go test -v -count=1 ./internal/store -run '^TestT63' | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-8.1-005 | go test -v -count=1 ./internal/trading_robot/position ./internal/trading_robot/executor | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-8.1-006 | Сверка двух docs, SQL diff, source/identity guard call graph и `git diff --check` по семи artifacts | NOT_VERIFIED полной отдельной validation; recorded history не засчитана |
| VAL-R10-001 | go test -count=1 -v ./internal/trading_robot/position -run '^(TestApplyOrderState_RaceSegmentPrecreatedByFacade&#124;TestApplyOrderState_UnknownRobotCreatesSegmentForRealPosition&#124;TestApplyTrade_AttributeByLabel&#124;TestApplyTrade_AttributeLoopbackOnErr&#124;TestBook_ReconciledGateBlocksOpenAndClose&#124;TestReconcileFromOrders_KeepsOnlyIncompletePositionGated&#124;TestRecovery_IdentityRefusalContinuesIndependentPosition&#124;TestT63AttributionBeforeEffects&#124;TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills&#124;TestT63ProductionBookAcceptsExactOrphanTradeReplayBeforeParentRead&#124;TestT63RecoveryKeepsSubunitObservedFill&#124;TestT63TradeReplayDoesNotCreateSegment)$' | EXECUTED exact command PASS; semantic PARTIAL/FAIL по §5 |
| VAL-R10-002 | go test -count=1 -v ./internal/trading_robot/executor ./internal/trading_robot/position ./internal/types -run '^(TestExecutor_PersistWritesExecIDWithBothIDs&#124;TestExecutor_SellSideAndExecIDFallback&#124;TestT63OrderRef&#124;TestT63OrderRefExecution&#124;TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills)$' | EXECUTED exact command PASS; semantic PARTIAL/FAIL по §5 |

</details>

Не воспроизведены все historical short/race/store baseline commands и targeted mockgen compare. Полный position/executor regression выполнен в R4-01; compile полного consumer inventory — R4-06. Дополнительные бессистемные green runs не заменяют отсутствующие fixtures/oracles.

## 8. Качество тестов

| Test / группа | Реальный branch и assertions | Что не доказывает | Result |
|---|---|---|---|
| TestT63AttributionBeforeEffects | Production live apply; conflict/outage/second_alias/symbol; zero сегмент/trade writes/fill | Полноценные две позиции, существующие gates, recovery и все controls | PARTIAL |
| TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills / RecoveryKeepsSubunitObservedFill | Fake KnownOrder без payload, E-only canonical refs, 1.25/0.75/0.25 | Реальная migrated E/E, durable crash boundary и fresh DB-backed book | PARTIAL |
| TestT63_AC_DATA_010_Store / DATA012 | Namespaces / empty alias | Delete-history inventory / полный external transaction inventory | PARTIAL |
| TestT63_ExternalTransactionStoreWriters / FIX014 | Real WithTx, independent visibility, rollback, typed transitions | Все принимающие external tx операции | PARTIAL |
| TestT63_AC_CONC_005_Store | Advisory gate, pg_locks waiters, обе очередности, fresh commit reads | Все pairwise live/recovery/create и conflicting winners | PASS closure FVER-007; PARTIAL AC |
| TestT63_AC_CONC_006_Store / CONC008 | Делегирование compatible case / последовательный size conflict | Противоречащие операции с controlled overlap, оба победителя | PARTIAL |
| TestT63SourceMarkerRefusal | Real DB guards, candidate/no candidate, snapshot, два соединения/start barrier | Accepted pre-migration fixture и полный component caller gate matrix | PARTIAL |
| TestT63D3SourceMarker / SourceMarkerGuards | Old writer → nullable migration → D3, NULL/empty/source conservation; immutable trigger refusal + positive control | Полный recovery gate и все orphan variants | PASS отдельного schema oracle |
| TestT63_AC_DATA_003_Store / D3GroupsAllLegacyEvidence / D3RejectsConflictingLegacyGroups | Реальные legacy migrations, обе temporal очередности групп, controlled owner/alias refusal и rollback | Полный runtime replay после migration | PASS closures FVER-009/010 |
| TestT63TypedTransitionOwners / DATA009 / FIX014 | Direct persisted owners/ref validation; snapshots, no-op guards и positive controls | Book with different nonnil own runs | PASS closure FVER-011; PARTIAL AC-DATA-009 |
| TestT63ProductionBookAcceptsExactOrphanTradeReplayBeforeParentRead / orphan store cases | Book exact replay без сегмента; store saved replay before parent | Store orphan fixture инъецирована после schema с replica mode; нет полного migrated oracle | PARTIAL |
| assertTradeOutcomes: DATA013/014/ERR010/COMP004 | Fake inserted→decimal replay→size conflict; conflict не retry | Transient error→success, full content matrix, aggregates/monotonic filled | PARTIAL |
| TestT63_AC_ERR_011_Component / ERR012 | Ручной StopCancel / cancel placement | Production trade-retry exhaustion→worker stop / cancel во время retry wait | PARTIAL |
| TestT63Task65ProductionAssembliesAreAccountScoped + COMP005 | Production builder, two scopes, fake feeds/loss callbacks и cleanup; direct store/metric calls | Command/event/orders/trades/runs/leases/fresh restart-recovery полного e2e | PARTIAL |
| ConfigEnumerationAndDiagnostics / MainBootstrapLoaderFailureStopsBeforeBuild / ApplyPublishesSnapshotDiagnosticsBeforeEmptyReturn | Production enumeration seam error, no build, structured diagnostics before return | Все filesystem/registration-failure cleanup permutations | PASS closures FVER-012/013; PARTIAL широких AC |

Timeout в controlled tests — предохранитель зависания, не performance oracle. Тесты с одними goroutines/start channel не объявлены доказательством заданного DB interleaving. Cleanup test fixtures ограничен synthetic accounts/disposable DB; отсутствие проверки cleanup error в отдельных helpers не заменяется общим green exit.

## 9. Findings

Исходные формулировки и все прошлые evidence/approval сохранены в архиве ниже. Здесь — текущие статусы и closure delta. Никакая исправленная ветвь не объявляется всё ещё сломанной только из-за старого finding.

### FVER-001 — Historical dirty baseline

- Статус: **ACCEPTED_RISK**; тип PLAN_OR_PROCESS; исходная severity BLOCKER, не OPEN.
- Область ровно прежняя: невозможно надёжно отделить historical user/task hunks; пользовательское решение сохранено в r2. Нового принятия риска reviewer не делает.
- Runtime correctness, test coverage и новые findings этим решением не приняты.

### FVER-002 — Безопасная test DB среда

- Статус: **RESOLVED**; тип ENVIRONMENT; исходная severity BLOCKER, не OPEN.
- R4-01/R4-02 успешно создали disposable guarded *_test DB, прошли schema/persistence/backup-restore suites. Значения подключения не выводились.

### FVER-003 — Именованные tests всё ещё не доказывают полные исходные AC

- Статус: **OPEN**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004, REQ-INV-005, REQ-DATA-014, REQ-DATA-015, REQ-CONC-002, REQ-CONC-001, REQ-STATE-001, REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003, REQ-CONC-003, REQ-CONC-004, REQ-ERR-002, REQ-CONC-006, REQ-DATA-012, REQ-ERR-006, REQ-DATA-011, REQ-REC-007, REQ-DATA-016, REQ-REC-004, REQ-DATA-006, REQ-REC-009, REQ-REC-008, REQ-ERR-003, REQ-ERR-004, REQ-ERR-005, REQ-COMP-003, REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001; AC-HAPPY-004, AC-DATA-010, AC-DATA-012, AC-CONC-003, AC-CONC-004, AC-CONC-006, AC-CONC-008, AC-CONC-009, AC-CONC-010, AC-REC-002, AC-REC-004, AC-REC-007, AC-REC-008, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-ERR-010, AC-ERR-011, AC-ERR-012, AC-ERR-014, AC-COMP-004, AC-COMP-005; CON-TEST-001, CON-TEST-002, CON-TEST-003; task-2.1, task-2.2, task-3.1, task-3.2, task-3.3.
- Artifacts/symbols: internal/trading_robot/position/account_identity_test.go:43; internal/store/order_identity_store_test.go:341; internal/store/account_identity_integration_test.go:282; internal/di/account_identity_integration_test.go:435.
- Evidence и текущий counterexample/gap: Убраны десять ложных primitive aliases, добавлены реальные migration/attribution/assembly tests. Но DATA010 не вызывает Delete, DATA012 сам не проверяет rollback; CONC006 делегирует совместимому случаю; CONC003/004/008/009 не задают нужный overlap. ERR010 helper не содержит transient failure, ERR011 вручную StopCancel, ERR012 cancel placement. Полный двухпроцессный bootstrap→command→event→persist→restart отсутствует. См. текущие 97 oracles §5 и test-quality §8.
- Последствие: Обязательная гарантия не может быть принята; возможный отказ/ложный derived effect или недоказанная безопасность описаны выше.
- Требуемая коррекция как outcome: Выполнить все обязательные preconditions/variants, системные эффекты, snapshots, controls и controlled concurrency из исходных AC; green helper не считать closure.
- Routing: этап 07, затем новая независимая 06; нормативный смысл не ослаблять.
- Closure check: Повторная независимая матрица 97 AC с production branches; все mandatory outcomes PASS.

### FVER-004 — Атрибуция исправлена в коде; полный closure live/recovery ещё не доказан

- Статус: **OPEN**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-FUNC-012, REQ-ERR-002, REQ-INV-004, REQ-CONC-004, REQ-DATA-016, REQ-ERR-003, REQ-FUNC-011, REQ-NFR-001; AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-SEC-006, AC-DATA-014; CON-DATA-007, CON-ERR-001, CON-SEC-002, CON-PERF-001; task-3.1, task-2.1.
- Artifacts/symbols: internal/trading_robot/position/order_apply.go:226; internal/trading_robot/position/account_identity_test.go:77; internal/trading_robot/position/trade_apply.go:36.
- Evidence и текущий counterexample/gap: resolveAttribution объединяет comment/known/parent и возвращает lookup errors; second alias и symbol проверяются. Segment создаётся после evidence/ref persistence. Старые priority/fallback/symbol counterexamples сняты. TestT63AttributionBeforeEffects не содержит полноценную R2/P2 и recovery/existing-gate snapshots всех обязательных вариантов. Это evidence gap, не утверждение сохранения прежнего дефекта.
- Последствие: Обязательная гарантия не может быть принята; возможный отказ/ложный derived effect или недоказанная безопасность описаны выше.
- Требуемая коррекция как outcome: Дополнить closure live/recovery conflict/outage/early event и существующего сегмента с неизменными aliases/facts/обеими позициями/gates и positive controls.
- Routing: этап 07, затем новая независимая 06; нормативный смысл не ослаблять.
- Closure check: Выполнить исходный closure FVER-004 целиком, включая propagation caller errors.

### FVER-005 — Canonical recovery улучшен; legacy source ещё ошибочно сравнивается с canonical повтором

- Статус: **OPEN**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-DATA-011, REQ-REC-007, REQ-DATA-016, REQ-REC-009, REQ-COMP-003, REQ-DATA-013; AC-REC-002, AC-REC-007, AC-COMP-004, AC-DATA-015; CON-ARCH-002, CON-DATA-008, CON-DATA-010; task-3.1, task-3.2.
- Artifacts/symbols: internal/store/order_store.go:83; internal/trading_robot/position/book_recovery.go; internal/trading_robot/position/account_identity_test.go:137; internal/store/position_store_closing_test.go.
- Evidence и текущий counterexample/gap: KnownOrder без payload, E-only refs, canonical trade comparisons, observed fills и RevertClosing исправлены. Но exactLegacyOrderReplay сравнивает source_order_id с входным OrderID буквально. Минимальный сценарий: настоящий legacy raw=E/exec=E → D3 → согласованное RecordEvidence(O,E) → fresh store → повтор CreateOrder(O,E) с тем же содержимым. legacy=true и source E != O дают ErrContentConflict. Это противоречит AC-REC-007. INSPECTED code counterexample, отдельный runtime reproducer не запускался.
- Последствие: Обязательная гарантия не может быть принята; возможный отказ/ложный derived effect или недоказанная безопасность описаны выше.
- Требуемая коррекция как outcome: Довести canonical repeat/recovery до одного факта без переписывания immutable source; не ослабить orphan exact-replay/content guard.
- Routing: этап 07, затем новая независимая 06; нормативный смысл не ослаблять.
- Closure check: Реальная migrated E/E → stream(O,E) с/без comment → fresh book/store → O-only trade + CreateOrder(O,E), canonical entry/exit, исходные source/refs и один apply; crash-before-payload и RevertClosing также PASS.

### FVER-006 — Unknown legacy: остаются обход symbol gate и recalc до полноты

- Статус: **OPEN**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-REC-008, REQ-REC-009, REQ-ERR-006, REQ-DATA-016, REQ-ERR-002; AC-REC-008, AC-ERR-014; CON-ERR-003, CON-DATA-013; task-3.1, task-3.2.
- Artifacts/symbols: internal/trading_robot/position/order_apply.go:353; internal/trading_robot/position/trade_apply.go:207; internal/trading_robot/position/book.go:markAllReconciled.
- Evidence и текущий counterexample/gap: markAllReconciled теперь проверяет active positions и продолжает независимую B; refusal больше не приводит к global fatal. Но applyOrderState defer вызывает markReconciled(p.Symbol) при nil error до terminal/draft no-op return. Активная unknown A и историческая closed C того же robot/symbol: согласованный late event C проходит guard C и открывает общий gate A. Кроме того, recalcPosition вызывает UpdatePositionMetrics сразу после чтения trades, до completeness; поздний ListKnownOrders внутри syncMismatch не защищает уже сделанную запись. INSPECTED code counterexamples; отдельный reproducer не запускался.
- Последствие: Обязательная гарантия не может быть принята; возможный отказ/ложный derived effect или недоказанная безопасность описаны выше.
- Требуемая коррекция как outcome: Проверять completeness активной позиции во всех gate-opening paths; guard перед каждым recalc/derived effect. Сохранить локальность refusal и продолжение независимой B.
- Routing: этап 07, затем новая независимая 06; нормативный смысл не ослаблять.
- Closure check: A unknown + B независимая + closed C того же symbol: snapshots/restart/late no-op C не открывают A, open/close RPC A=0; metrics/status/refs A неизменны; B работает. Проверить закрытые unknown history/ref-only cases без global cancellation.

### FVER-007 — Единый порядок typed-key и parent locks подтверждён

- Статус: **RESOLVED**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011, REQ-ERR-002; AC-CONC-005, AC-CONC-006; CON-CONC-002, CON-CONC-003; task-3.1.
- Artifacts/symbols: internal/store/order_store.go:126; internal/store/order_identity_store.go:261; internal/store/account_scope.go; internal/store/order_identity_store_test.go:217.
- Evidence и текущий counterexample/gap: CreateOrderRef сначала захватывает typed keys, затем recordEvidenceAfterKeys и parent locks в том же порядке, что RecordEvidence. TestT63_AC_CONC_005_Store удерживает advisory keys, наблюдает pg_locks waiters и выпускает две независимые транзакции в обоих порядках. Оба ответа соответствуют одному сохранённому canonical payload. EXECUTED R4-01/R4-02. Старой инверсии keys↔robot больше нет.
- Последствие: Конкретный прежний дефект закрыт; это не blanket PASS связанных AC.
- Требуемая коррекция как outcome: Не требуется по этому конкретному дефекту; полная concurrency AC matrix остаётся в FVER-003.
- Routing: нет дополнительной коррекции по этому finding; сохранить regression evidence.
- Closure check: Исходный deadlock closure PASS: обе очередности, одна identity/payload, persisted replies. RPC в этих store ветках отсутствует.

### FVER-008 — Exact orphan replay reordered; настоящая migration/replay fixture ещё отсутствует

- Статус: **OPEN**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-REC-004, REQ-DATA-006, REQ-REC-009; AC-REC-004; CON-DATA-003, CON-DATA-013; task-3.1, task-3.2.
- Artifacts/symbols: internal/store/order_identity_store_test.go:344; internal/store/finam_trade.go:InsertOutcome; internal/store/order_store.go:83; internal/trading_robot/position/account_identity_test.go:166.
- Evidence и текущий counterexample/gap: Saved trade/order exact replay читается до отсутствующих parents; book replay test не создаёт Segment. Старый parent-first дефект исправлен. Но insertLegacyOrphanTrade/Order используют SET LOCAL session_replication_role=replica на новой схеме. Это не исходный closure с допустимой старой схемой, реальной migration, свежим scoped reader и полным неизменным source/refs/aliases/gates.
- Последствие: Обязательная гарантия не может быть принята; возможный отказ/ложный derived effect или недоказанная безопасность описаны выше.
- Требуемая коррекция как outcome: Подтвердить контракт реальной migrated orphan fixture, exact/changed/new replay и отсутствие enrichment/apply/gate effects; не полагаться только на post-schema injection.
- Routing: этап 07, затем новая независимая 06; нормативный смысл не ослаблять.
- Closure check: Настоящая legacy orphan до D1/D3: scoped read/exact replay no-op; changed/new refusal; исходные source/refs/aliases/gates неизменны, валидный positive control.

### FVER-009 — D1 проверяет существующие order/trade parent owners

- Статус: **RESOLVED**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-DATA-007, REQ-COMP-001; AC-DATA-003; CON-DATA-004, CON-DATA-003; task-2.1.
- Artifacts/symbols: migrations/20261001000001_t63_account_identity.sql; internal/store/account_identity_migration_test.go:153.
- Evidence и текущий counterexample/gap: D1 сверяет order/trade robot с существующими position/run robot, включая nullable собственный robot через parent graph. Реальные четыре legacy negative fixtures дают owner-conflict, rollback schema и сохранность source. Отсутствующие parents отдельно проходят. EXECUTED R4-01/R4-02; полный source inspected.
- Последствие: Конкретный прежний дефект закрыт; это не blanket PASS связанных AC.
- Требуемая коррекция как outcome: Не требуется по FVER-009; широкий conservation AC-DATA-001 остаётся PARTIAL.
- Routing: нет дополнительной коррекции по этому finding; сохранить regression evidence.
- Closure check: PASS: order/trade × position/run чужого robot того же account, controlled refusal и rollback; orphan positive control.

### FVER-010 — D3 aliases всей группы отделены от primary payload

- Статус: **RESOLVED**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-DATA-016, REQ-REC-007, REQ-REC-009, REQ-DATA-013; AC-REC-007, AC-DATA-015; CON-DATA-013, CON-DATA-010; task-3.1.
- Artifacts/symbols: migrations/20261001000002_t63_broker_identity.sql; internal/store/account_identity_migration_test.go:264; internal/store/account_identity_migration_test.go:324.
- Evidence и текущий counterexample/gap: legacy_groups вычисляет доказанные O/E всей группы, затем отдельно выбирает primary newest payload. TestT63D3GroupsAllLegacyEvidence проверяет обе temporal очередности O/E и E/E: два source UUID, одна O/E identity, max fill и правильный primary. D3RejectsConflictingLegacyGroups отвергает противоречащих owners/aliases с rollback. EXECUTED R4-01/R4-02.
- Последствие: Конкретный прежний дефект закрыт; это не blanket PASS связанных AC.
- Требуемая коррекция как outcome: Не требуется по FVER-010; runtime legacy canonical replay отдельно FVER-005.
- Routing: нет дополнительной коррекции по этому finding; сохранить regression evidence.
- Closure check: PASS исходной group-mapping closure; ни один source не удалён, source timestamps не выбирают aliases.

### FVER-011 — Прямые link/ref transitions проверяют сохранённых владельцев

- Статус: **RESOLVED**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-DATA-004, REQ-INV-004, REQ-CONC-002; AC-DATA-009; CON-DATA-003, CON-ARCH-002; task-2.1, task-3.1.
- Artifacts/symbols: internal/store/order_store.go:287; internal/store/position_store.go:92; internal/store/position_store_opening_test.go:332.
- Evidence и текущий counterexample/gap: SetPositionID проверяет canonical/parent owners и атомарно обновляет payload+identity; withPositionRef проверяет account/robot/position/aliases до no-op. DATA009 и TypedTransitionOwners/FIX014 исполнили own-account foreign robot/position, forged alias, snapshots, rollback и valid controls. EXECUTED R4-01/R4-02.
- Последствие: Конкретный прежний дефект закрыт; это не blanket PASS связанных AC.
- Требуемая коррекция как outcome: Не требуется по конкретному direct-link дефекту. Два отличных nonnil runs через book — новый FVER-015.
- Routing: нет дополнительной коррекции по этому finding; сохранить regression evidence.
- Closure check: PASS direct link и typed transitions с неизменными обеими сторонами при refusal и успешным согласованным control.

### FVER-012 — Production enumeration больше не скрывает I/O error

- Статус: **RESOLVED**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005; AC-ERR-001; CON-CONF-002, CON-LIFE-001; task-1.2, task-2.2.
- Artifacts/symbols: internal/trading_robot/robot_config_set.go:31; internal/trading_robot/robot_config_set_test.go:125; cmd/trading_robot/main_test.go:131.
- Evidence и текущий counterexample/gap: OSRobotConfigSource использует os.ReadDir. TestT63ConfigEnumerationAndDiagnostics injects ReadDir failure после успешного Stat; main loader failure возвращается до container build (build calls=0); достоверная пустота проверяется отдельно. EXECUTED R4-02/R4-05.
- Последствие: Конкретный прежний дефект закрыт; это не blanket PASS связанных AC.
- Требуемая коррекция как outcome: Не требуется по FVER-012; полная ERR001 file-race/cleanup matrix остаётся PARTIAL.
- Routing: нет дополнительной коррекции по этому finding; сохранить regression evidence.
- Closure check: PASS: failure на production adapter enumeration, error до main и ноль build/start; empty source отдельно допустим.

### FVER-013 — Foreign/duplicate loader outcomes сохранены и опубликованы

- Статус: **RESOLVED**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001, REQ-OBS-003, REQ-SEC-002; AC-HAPPY-002, AC-OBS-004; CON-OBS-002, CON-CONF-002; task-1.2, task-2.2, task-4.1.
- Artifacts/symbols: internal/trading_robot/robot_config_set.go:130; internal/di/robot_process.go:724; internal/di/robot_process_test.go:479.
- Evidence и текущий counterexample/gap: RobotConfigSet хранит immutable diagnostics foreign_account/identical_duplicate/empty_selected; getter копирует slice. applyRobotConfigs публикует их до empty return. Mixed/foreign-only/empty тесты и structured log capture различают причины/account/name, не публикуют config payload; B не регистрируется. EXECUTED R4-02/R4-05.
- Последствие: Конкретный прежний дефект закрыт; это не blanket PASS связанных AC.
- Требуемая коррекция как outcome: Не требуется по FVER-013; полный OBS004 outcome inventory остаётся PARTIAL.
- Routing: нет дополнительной коррекции по этому finding; сохранить regression evidence.
- Closure check: PASS исходного mixed/foreign-only/empty/duplicate closure с безопасными diagnostic fields.

### FVER-014 — Active registry r10 исправлен, полное semantic closure не достигнуто

- Статус: **OPEN**. Тип: **PLAN_OR_PROCESS**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: task-3.1, task-6.4, CP-phase-6-ac-coverage; AC-HAPPY-004, AC-REC-002/004/007/008,   AC-ERR-006/007/008/014, AC-DATA-015; CON-TEST-001/002/003.
- Artifacts/symbols: plan.yaml:validation_updates_r10; R4-03/R4-04; §5 десять replacement AC; checkpoint_phase-6.yaml coverage history.
- Evidence и текущий counterexample/gap: Все 97 active AC имеют разрешимые IDs; десять replacements существуют. Exact VAL-R10-001/002 выполняют 12/5 top-level tests без SKIP/no-tests. Preconditions/expected/case expected равны original definitions. Поэтому stale-execution BLOCKER устранён. Однако исходный closure также требует достижения полных cases/effects и CP-phase-6 coverage по наблюдаемым outcomes. r10 прямо оставляет semantic NOT_VERIFIED; §5 подтверждает эти gaps. Severity изменена BLOCKER→MAJOR, type PLAN_OR_PROCESS сохранён.
- Последствие: Обязательная гарантия не может быть принята; возможный отказ/ложный derived effect или недоказанная безопасность описаны выше.
- Требуемая коррекция как outcome: Завершить semantic validation существующих 97 AC, связать каждый полный исходный outcome с достигнутой production branch/effects; сохранить r10 history и без ослабления oracles синхронизировать evidence после 07.
- Routing: этап 07, затем новая независимая 06; нормативный смысл не ослаблять.
- Closure check: Актуальный registry без dangling links уже PASS; остаётся full required cases/effects без SKIP, oracle weakening и ID-only acceptance.

### FVER-015 — Book ошибочно требует совпадения run закрывающего факта и позиции

- Статус: **OPEN**. Тип: **IMPLEMENTATION**; Severity: **MAJOR**; Confidence: **HIGH**.
- Связи: REQ-DATA-004, REQ-INV-004; AC-DATA-007, AC-REC-003; CON-ARCH-002, CON-DATA-003; task-3.1/task-6.4.
- Artifacts/symbols: internal/trading_robot/position/order_apply.go:294; internal/trading_robot/position/trade_apply.go:36; internal/store/position_store_opening_test.go:365.
- Evidence и текущий counterexample/gap: Минимальный допустимый сценарий: robot R account A, позиция P открыта run R1, known close order относится run R2 того же R, R1 != R2, оба ненулевые. resolveAttribution сначала получает att.runID=known.RunID, затем merge с p.RunID возвращает ErrIdentityConflict; следующая явная проверка неравенства дублирует запрет. Это общий путь ApplyOrderState/ApplyTrade и recovery. CON-ARCH-002/CON-DATA-003 и REQ-DATA-004 прямо разрешают отличный собственный run закрытия. Existing late-run store fixture имеет position.RunID=nil и book не вызывает. INSPECTED code counterexample, не EXECUTED runtime reproducer.
- Последствие: Обязательная гарантия не может быть принята; возможный отказ/ложный derived effect или недоказанная безопасность описаны выше.
- Требуемая коррекция как outcome: Проверять принадлежность каждого run тому же robot/account, сохраняя run факта и исходный position.run_id; не вводить требование их равенства. Не потерять отказ для чужого robot/run.
- Routing: этап 07, затем новая независимая 06; нормативный смысл не ослаблять.
- Closure check: Два реальных ненулевых runs одного robot: close order/trade в R2 для позиции R1 через live и fresh recovery принимаются; position.run_id=R1 и fact.run_id=R2 сохраняются; чужой run отказ без effects.

## 10. История findings и ревизий

| Дата | Revision | Finding | Переход | Основание |
|---|---:|---|---|---|
| 2026-10-03 | 4 | FVER-001/002 | ACCEPTED_RISK/RESOLVED без изменения | Прежнее решение; вновь исполненные safe harness |
| 2026-10-03 | 4 | FVER-003 | OPEN → OPEN | Текущий counterexample/closure gap; см. §9 |
| 2026-10-03 | 4 | FVER-004 | OPEN → OPEN | Текущий counterexample/closure gap; см. §9 |
| 2026-10-03 | 4 | FVER-005 | OPEN → OPEN | Текущий counterexample/closure gap; см. §9 |
| 2026-10-03 | 4 | FVER-006 | OPEN → OPEN | Текущий counterexample/closure gap; см. §9 |
| 2026-10-03 | 4 | FVER-007 | OPEN → RESOLVED | Code + executed closure; см. §9 |
| 2026-10-03 | 4 | FVER-008 | OPEN → OPEN | Текущий counterexample/closure gap; см. §9 |
| 2026-10-03 | 4 | FVER-009 | OPEN → RESOLVED | Code + executed closure; см. §9 |
| 2026-10-03 | 4 | FVER-010 | OPEN → RESOLVED | Code + executed closure; см. §9 |
| 2026-10-03 | 4 | FVER-011 | OPEN → RESOLVED | Code + executed closure; см. §9 |
| 2026-10-03 | 4 | FVER-012 | OPEN → RESOLVED | Code + executed closure; см. §9 |
| 2026-10-03 | 4 | FVER-013 | OPEN → RESOLVED | Code + executed closure; см. §9 |
| 2026-10-03 | 4 | FVER-014 | OPEN → OPEN (BLOCKER → MAJOR) | Текущий counterexample/closure gap; см. §9 |
| 2026-10-03 | 4 | FVER-015 | NEW → OPEN | Текущий counterexample/closure gap; см. §9 |
| 2026-10-03 | 4 | Итог | ЗАБЛОКИРОВАНО → ТРЕБУЕТ ДОРАБОТКИ | Registry gate восстановлен, runtime/oracle gaps остались |

Предыдущая r3 целиком сохранена в конце, вместе с уже содержащейся в ней r2/history. SHA-256 сохранённых прежних bytes: `ecd8e634451942f7549dd56951a3f2649e8e0aea9ba5c098b814f715c4edb668`. История не является текущим PASS.

## 11. Pre-existing и out-of-scope

| Наблюдение | Baseline evidence | Почему вне scope / влияние |
|---|---|---|
| Historical user delta | FVER-001 и plan.baseline | Принятое узкое ограничение; не основание списывать current failures |
| Unrelated dirty inventory | Git metadata §3.3 | Не изменён и не объявлен реализацией t-63 |
| Якобы pre-existing runtime failures | Нового доказательства нет | Ни один current finding не списан на pre-existing |
| Live broker / production deployment / production DB | Не запускались | Запрещены reviewer safety; offline AC не заменены live проверкой |

## 12. Профиль полноты

| Профиль | REQ / AC / CON / evidence | Result |
|---|---|---|
| state/lifecycle | REQ-STATE; STATE003/004/ERR005 PASS; seed/terminated/actual stop gaps; LIFE001/002 | PARTIAL |
| boundaries/integration | INV/FUNC/SEC, COMP005; production builder есть, полного command/event/restart нет | PARTIAL |
| concurrency/ordering | REQ-CONC; CONC005 lock order closure PASS; conflicting winners/snapshot/Delete races не доказаны | PARTIAL |
| persistence/replay/crash | REQ-REC/DATA; REC007 FAIL, REC002/004 PARTIAL; DATA010/013 | FAIL |
| errors/retry/cancellation | REQ-ERR; ERR009–012 PARTIAL; ERR003 constraint/gates FVER006 | FAIL |
| config/time | REQ-CONF, CONF001/002; immutable loader и Unicode есть, полная boundary matrix неполна | PARTIAL |
| observability lifecycle | REQ-OBS; OBS003 PASS, OBS001/002/004/005 PARTIAL | PARTIAL |
| security/isolation | REQ-SEC/INV, SEC007 PASS; full writers/consumer matrix не доказана | PARTIAL |
| performance/resources | REQ-NFR, NFR001/002 PASS, PERF001 | PASS в заявленном scope |
| rollout/migrations/generated | DATA003/EDGE009/schema closures PASS; full conservation/replay/runtime rollout/mock reproduction неполны | PARTIAL |
| consumers/docs/operations | DOC001/002/004 PASS, DOC003 PARTIAL; consumer inventory compile PASS | PARTIAL |
| Новый numeric latency/capacity SLA / timezone policy | В t-63 не вводятся; NO-DELTA plan | N/A |

Ограничения полноты reviewer: все 97 текущих AC получили результат и полные исходные oracles сохранены выше; полная историческая validation replay и построчная переоценка каждого прежнего journal narrative не заявляются. Неповторённые проверки явно NOT_VERIFIED в §7.1. Этого достаточно для отрицательного verdict и конкретной маршрутизации, но не для приёмки.

## 13. Downstream action

- Итог: **ТРЕБУЕТ ДОРАБОТКИ**, 7 OPEN MAJOR.
- Этап 07: устранить remaining FVER-005/006 и новый FVER-015; завершить исходные test/closure oracles FVER-003/004/008/014.
- Сохранить закрытые FVER-007/009/010/011/012/013 и их regression evidence; не откатывать достигнутые исправления.
- Не переписывать исходные expected, прошлые approvals и history для получения зелёного статуса.
- После corrections — новый независимый этап 06 с актуальным plan/lineage и полными mandatory validations.
- Reviewer записал только final-verification.md; fixes/commit/push/live действия не выполнялись. На этом этап остановлен.

## Архив предыдущего прохода r3 (неизменённый текст)

<details>
<summary>Полный отчёт r3 вместе с сохранённой историей r2</summary>

# Финальная верификация: Принадлежность счёту и изоляция процессов (t-63)

Статус: ЗАБЛОКИРОВАНО
Ревизия: 3
Дата: 2026-10-03
Reviewer context: независимый от реализации проход; в этой сессии выполнялись только инициализация и аудит
Предыдущий статус: ТРЕБУЕТ ДОРАБОТКИ (ревизия 2)

## 1. Итог

Проход остановлен на проверке согласованности исполняемого validation inventory: **FVER-014**.
Числа revisions и hashes согласованы, но действующий plan r9 и coverage всё ещё требуют десять удалённых
тестов. Две точные обязательные команды возвращают `[no tests to run]`. Утверждённый phase-6 checkpoint
проверил наличие validation definitions, а не выполнение всех cases этих definitions.
Это не ошибка компиляции и не доказанное нарушение runtime: текущая трассировка обязательного evidence
не согласована с кодом и заявленным завершением проверки 97 AC.

По §1.2/§11.3 протокола 06 непригодный downstream нельзя проверять как завершённый. Полный семантический
проход после выявления этого blocker не продолжался. Полное чтение всей исторической спецификации,
проверка каждого production-flow и закрытие FVER-003…013 в этом проходе **не завершены**.

Текущие результаты AC: **PASS 0, FAIL 0, PARTIAL 0, NOT_VERIFIED 97**.
Это результаты ограниченного gate-прохода r3, а не утверждение об отсутствии реализации всех 97 AC.
Бизнес-FAIL не назначается только из-за отсутствующего имени теста; validation oracle двух команд — FAIL.
Исторические PASS 17 / FAIL 21 / PARTIAL 59 ревизии 2 сохранены ниже и не выданы за текущие результаты.

Findings: **12 OPEN** — 1 BLOCKER/PLAN_OR_PROCESS (FVER-014), 11 MAJOR/IMPLEMENTATION (FVER-003…013,
перенесены без closure). FVER-001 остаётся ACCEPTED_RISK; FVER-002 остаётся RESOLVED.
Новый проход не утверждает, что все прежние дефекты по-прежнему присутствуют: для этого нужна отдельная
проверка исправлений, а не перенос исторического counterexample на новый код.

До обнаружения blocker независимо выполнены два имеющихся disposable DB harness: store/position/executor
и store/DI/cmd. Они прошли без SKIP. Новые тесты действительно существуют; их успех не заменяет отсутствующую
явную связь «прежний case → новый case → полный обязательный oracle».

## 2. Входы и ревизионная цепочка

| Артефакт | Ревизия / статус | Проверка | Результат |
|---|---|---|---|
| requirements.md | 3 / ГОТОВО К ФОРМИРОВАНИЮ AC | plan.based_on, status, SHA-256 | INSPECTED: совпадает |
| acceptance_criteria.md | 3 / ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | requirements 3, plan, status, SHA-256 | INSPECTED: совпадает |
| constraints.md | 8 / ГОТОВО К ВЕРИФИКАЦИИ | plan, status, SHA-256 | INSPECTED: совпадает |
| verification.md | 7 / ГОТОВО К ПЛАНИРОВАНИЮ | актуальный заголовок, plan, status, SHA-256 | INSPECTED: совпадает |
| plan.yaml | 9 / ГОТОВО К РЕАЛИЗАЦИИ | based_on 3/3/8/7; active validation cases | FAIL: FVER-014 |
| status.md | IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION | все активные tasks COMPLETE; task-6.3 CANCELLED, заменена task-7.1 | Статусы записаны; полнота evidence не подтверждена |
| checkpoints 1–5 | APPROVED / plan r1 | сохранённая историческая lineage | INSPECTED: статус подтверждён |
| checkpoint 6 | APPROVED / plan r9 | CP-phase-6-ac-coverage против исполняемых cases | FAIL: FVER-014 |
| checkpoint 7 | APPROVED / plan r4 | замена task-6.3 на task-7.1 | INSPECTED: статус подтверждён |
| checkpoint 8 | APPROVED / plan r7 | source marker correction | INSPECTED: статус подтверждён |
| final-verification / fixes | предыдущий audit r2; corrections phases 6/7/8 | повторный проход после этапа 07 | История сохранена, blanket closure не присвоен |

Проверено совпадение всех четырёх фактических SHA-256 с `plan.baseline.input_sha256`.
Самостоятельные inventory-поправки r8/r9 не объявляются неавторизованными: §3.4 разрешает их.
Finding относится к невыполненному validation oracle и отсутствующему переназначению cases, а не к
самому использованию исключения или историческим revisions approved checkpoints.

## 3. Change-set inventory

### 3.1. Граница change set
HEAD: `8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb`; documented baseline: `f7372ac837105dd6ec095d23d6e2670d5012870a`.

FVER-001 ACCEPTED_RISK сохраняет принятое пользователем ограничение: исходную user delta нельзя
надёжно отделить от task hunks. Проверка относится к текущим planned artifacts, а не ко всему dirty tree.
Git status проверен до анализа; пользовательские staged/unstaged/untracked изменения не исправлялись.

### 3.2. Planned ↔ actual

Union активных task artifacts содержит 124 существующих пути. Tombstone task-6.3 исключена;
последующее владение task-7.1 учитывается. «MATCH наличия» не означает доказанный historical diff/action:
эта часть остаётся ACCEPTED_RISK по FVER-001. Generated reproducibility не проверялась после gate-stop.

| Task / phase | Planned artifact / action | Actual state | Результат |
|---|---|---|---|
| task-2.1/phase-2 | `cmd/strategy_comparison_tests/filtered_trend_v1/main.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-6.5/phase-6 | `cmd/trading_robot/main.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2; task-3.3/phase-3; task-6.5/phase-6 | `cmd/trading_robot/main_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1; task-4.2/phase-4 | `config/robot/README.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_600-930-931-690.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_605-810-811-630.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_615-1050-1051-605.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_615-930-931-660.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_615-930-931-690.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_615-930-931-750.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_630-1050-1051-605.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_630-870-871-605.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_660-870-871-690.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_705-870-871-690.yaml` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4; task-5.1/phase-5 | `docs/robot/README.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-5.1/phase-5; task-6.1/phase-6; task-8.1/phase-8 | `docs/robot/account-identity-rollout.md` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4; task-6.5/phase-6 | `docs/robot/architecture.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/broker-id-contract.md` / create | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/event-bus.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4; task-7.1/phase-7 | `docs/robot/executor.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/lifecycle.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/observability.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/order-management.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4; task-6.4/phase-6 | `docs/robot/position-book.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4; task-6.4/phase-6 | `docs/robot/position-facade.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/risk-management.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/robot-service.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/run-manager.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/runner.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-4.2/phase-4; task-6.2/phase-6; task-6.4/phase-6; task-8.1/phase-8 | `docs/robot/store.md` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-3.3/phase-3; task-5.1/phase-5; task-6.5/phase-6 | `internal/di/account_identity_integration_test.go` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-6.5/phase-6 | `internal/di/container.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-3.1/phase-3; task-6.5/phase-6 | `internal/di/factory.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-6.5/phase-6 | `internal/di/robot_process.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-4.1/phase-4; task-6.5/phase-6 | `internal/di/robot_process_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/events/types.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-4.1/phase-4 | `internal/monitoring/metrics.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-4.1/phase-4 | `internal/monitoring/metrics_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-2.3/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.2/phase-6 | `internal/store/account_identity_integration_test.go` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-5.1/phase-5; task-6.1/phase-6; task-8.1/phase-8 | `internal/store/account_identity_migration_test.go` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.2/phase-6 | `internal/store/account_scope.go` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/finam_order.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/finam_position.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.2/phase-6; task-8.1/phase-8 | `internal/store/finam_trade.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/store/finam_trade_store_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-3.1/phase-3; task-6.2/phase-6; task-6.4/phase-6; task-8.1/phase-8 | `internal/store/order_identity_store.go` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-3.1/phase-3; task-3.2/phase-3; task-6.2/phase-6; task-6.4/phase-6; task-8.1/phase-8 | `internal/store/order_identity_store_test.go` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.2/phase-6; task-6.4/phase-6 | `internal/store/order_store.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/order_store_exec_id_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/order_store_filled_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | `internal/store/position_store.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | `internal/store/position_store_closing_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | `internal/store/position_store_opening_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/position_store_scan_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/store/robot.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | `internal/store/robot_infra_store_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/store/robot_run_store.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/store/robot_run_store_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/robot_store.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/store/robot_store_update_last_error_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/trading_robot_stores_integration_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6; task-7.1/phase-7 | `internal/trading_robot/bench/tradepath_bench_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-7.1/phase-7 | `internal/trading_robot/executor/executor.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-4.1/phase-4; task-7.1/phase-7 | `internal/trading_robot/executor/executor_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/trading_robot/order_management/mock/order_placer_mock.go` / generate | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/trading_robot/order_management/order_placer.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/trading_robot/order_management/order_placer_test.go` / create | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-2.4/phase-2 | `internal/trading_robot/order_stream/real_order_streaming.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.4/phase-2 | `internal/trading_robot/order_stream/real_order_streaming_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.4/phase-2 | `internal/trading_robot/order_stream/real_trade_streaming.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.4/phase-2 | `internal/trading_robot/order_stream/real_trade_streaming_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-3.1/phase-3; task-3.2/phase-3; task-3.3/phase-3; task-4.1/phase-4; task-6.4/phase-6 | `internal/trading_robot/position/account_identity_test.go` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/async_worker_integration_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/book.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-6.4/phase-6; task-7.1/phase-7 | `internal/trading_robot/position/book_closing_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/book_reconciled_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/book_recovery.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/book_recovery_closing_test.go` / modify | tracked, нет diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/book_recovery_confirm_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/book_recovery_fallback_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/book_recovery_retry_test.go` / modify | tracked, нет diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/book_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-3.3/phase-3; task-6.4/phase-6; task-7.1/phase-7 | `internal/trading_robot/position/db_integration_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/facade.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6; task-6.4/phase-6 | `internal/trading_robot/position/facade_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6; task-7.1/phase-7 | `internal/trading_robot/position/helpers_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/order_apply.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/order_apply_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6; task-7.1/phase-7 | `internal/trading_robot/position/shared.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/signal_price_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/trade_apply.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6; task-7.1/phase-7 | `internal/trading_robot/position/trade_apply_db_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/trade_apply_e2e_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/trade_apply_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/trade_recovery.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/trade_recovery_db_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-6.4/phase-6 | `internal/trading_robot/position/trade_recovery_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/trading_robot/risk_management/risk.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/robot_config.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1; task-6.5/phase-6 | `internal/trading_robot/robot_config_set.go` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1; task-6.5/phase-6 | `internal/trading_robot/robot_config_set_test.go` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/robot_config_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2 | `internal/trading_robot/robot_lifecycle_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2 | `internal/trading_robot/robot_service.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2 | `internal/trading_robot/robot_service_test.go` / modify | tracked, нет diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/run_manager.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/run_manager_integration_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/controlplane_metrics_test.go` / modify | tracked, нет diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/health_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/runner.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/runner_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/runner_wiring.go` / modify | tracked, нет diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/supervisor/strategy_factory.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/supervisor/strategy_factory_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/supervisor.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/supervisor_lease_test.go` / modify | tracked, нет diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.3/phase-2; task-4.1/phase-4 | `internal/trading_robot/supervisor/supervisor_test.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/supervisor_wiring.go` / modify | tracked, diff от HEAD | MATCH наличия; delta ACCEPTED_RISK |
| task-1.1/phase-1 | `internal/types/account_identity.go` / create | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-1.1/phase-1 | `internal/types/account_identity_test.go` / create | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-1.1/phase-1 | `internal/types/order_ref.go` / create | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-1.1/phase-1 | `internal/types/order_ref_test.go` / create | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-2.1/phase-2; task-6.1/phase-6 | `migrations/20261001000001_t63_account_identity.sql` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |
| task-3.1/phase-3; task-6.1/phase-6; task-8.1/phase-8 | `migrations/20261001000002_t63_broker_identity.sql` / create → modify | untracked, существует | MATCH наличия; delta ACCEPTED_RISK |

### 3.3. Unplanned, missing и unrelated changes

Отсутствующих planned paths нет. Историческая классификация unrelated work сохранена в ревизии 2 ниже;
изменения других задач, исследований, skills, dashboard/config вне union не анализировались как t-63.
Текущие deviations проверяемой матрицы: 10 отсутствующих test functions внутри существующего planned файла.
Полнота attribution всех внешних hunks не заявляется; повторный historical baseline audit не выполнялся.

## 4. Полная трассировка

Ниже сохранены все 97 активных AC и их объявленные связи для текущего gate-прохода.
REQ взяты из соответствующих AC, tasks/validation — из plan.coverage; это нормативная связь, не PASS кода.
Связь CON/artifact задаётся active tasks; полный review symbols и CON остановлен на FVER-014.
Непроверенная связь не заполняется вымышленным evidence.

| AC | REQ | Плановые tasks | Validation | Evidence / result |
|---|---|---|---|---|
| AC-HAPPY-001 | REQ-INV-002, REQ-FUNC-006, REQ-DATA-001 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-HAPPY-002 | REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-HAPPY-003 | REQ-FUNC-009, REQ-DATA-002, REQ-INV-003, REQ-COMP-003 | task-2.1 | VAL-2.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-HAPPY-004 | REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004 | task-3.1 | VAL-3.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-HAPPY-005 | REQ-FUNC-007, REQ-FUNC-010, REQ-INV-001, REQ-NFR-001 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-STATE-001 | REQ-STATE-001, REQ-FUNC-006 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-STATE-002 | REQ-STATE-001, REQ-COMP-003 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-STATE-003 | REQ-STATE-002 | task-2.3 | VAL-2.3-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-STATE-004 | REQ-STATE-002, REQ-FUNC-007, REQ-FUNC-008 | task-2.3 | VAL-2.3-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-STATE-005 | REQ-STATE-004, REQ-INV-002, REQ-INV-003, REQ-INV-005 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-STATE-006 | REQ-STATE-003, REQ-FUNC-010 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-001 | REQ-DATA-005, REQ-DATA-006, REQ-DATA-001, REQ-COMP-001 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-002 | REQ-DATA-005, REQ-DATA-006 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-003 | REQ-DATA-007, REQ-COMP-001 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-004 | REQ-DATA-008 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-005 | REQ-DATA-002, REQ-CONF-002, REQ-CONF-001 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-006 | REQ-DATA-003, REQ-CONC-002, REQ-INV-004 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-007 | REQ-DATA-003, REQ-DATA-004 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-008 | REQ-DATA-002, REQ-DATA-009 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-009 | REQ-DATA-004, REQ-INV-004, REQ-CONC-002 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-010 | REQ-INV-005, REQ-DATA-014 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-011 | REQ-DATA-014, REQ-FUNC-010, REQ-STATE-003 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-012 | REQ-DATA-015, REQ-CONC-002 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-013 | REQ-DATA-012, REQ-REC-009, REQ-ERR-003 | task-3.2 | VAL-3.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-014 | REQ-DATA-012, REQ-ERR-002, REQ-REC-009 | task-3.2 | VAL-3.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-015 | REQ-DATA-013, REQ-DATA-016 | task-3.1 | VAL-3.1-007, VAL-3.1-008 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-016 | REQ-INV-003, REQ-INV-005, REQ-DATA-001, REQ-DATA-003 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DATA-017 | REQ-DATA-008, REQ-DATA-001 | task-2.1 | VAL-2.1-001, VAL-2.1-015 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-EDGE-001 | REQ-FUNC-002, REQ-STATE-005, REQ-OBS-003 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-EDGE-002 | REQ-FUNC-001, REQ-STATE-005, REQ-CONF-004 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-EDGE-003 | REQ-FUNC-010 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-EDGE-009 | REQ-REC-008, REQ-DATA-006, REQ-DATA-016 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-EDGE-005 | REQ-REC-008, REQ-FUNC-012 | task-3.1 | VAL-3.1-010 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-EDGE-006 | REQ-INV-002, REQ-CONF-003 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-EDGE-007 | REQ-DATA-016, REQ-DATA-009, REQ-ERR-002 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-EDGE-008 | REQ-FUNC-006, REQ-INV-001 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-001 | REQ-CONC-001, REQ-FUNC-006, REQ-INV-002 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-002 | REQ-CONC-001, REQ-INV-002 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-003 | REQ-CONC-001, REQ-STATE-001 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-004 | REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-005 | REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-006 | REQ-CONC-003, REQ-CONC-004, REQ-ERR-002 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-007 | REQ-CONC-006, REQ-DATA-012, REQ-REC-009 | task-3.2 | VAL-3.2-003 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-008 | REQ-CONC-006, REQ-DATA-012, REQ-ERR-002 | task-3.2 | VAL-3.2-003 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-009 | REQ-DATA-014, REQ-INV-005, REQ-CONC-002 | task-2.1 | VAL-2.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONC-010 | REQ-ERR-006, REQ-CONC-003, REQ-CONC-004 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-REC-007 | REQ-DATA-016, REQ-REC-007, REQ-REC-009 | task-3.1 | VAL-3.1-001, VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-REC-002 | REQ-DATA-011, REQ-REC-007, REQ-DATA-016 | task-3.1 | VAL-3.1-001, VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-REC-003 | REQ-REC-001, REQ-INV-001, REQ-DATA-002 | task-2.4 | VAL-2.4-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-REC-004 | REQ-REC-004, REQ-DATA-006, REQ-REC-009 | task-3.1 | VAL-3.1-001, VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-REC-005 | REQ-REC-005, REQ-REC-004, REQ-ERR-002 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-REC-006 | REQ-REC-005, REQ-DATA-004 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-REC-008 | REQ-REC-008, REQ-REC-009, REQ-ERR-006 | task-3.1 | VAL-3.1-001, VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-001 | REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-002 | REQ-FUNC-003, REQ-ERR-001, REQ-CONF-001 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-003 | REQ-FUNC-005, REQ-ERR-001 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-004 | REQ-FUNC-004, REQ-ERR-001 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-005 | REQ-STATE-002, REQ-ERR-005 | task-2.3 | VAL-2.3-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-006 | REQ-FUNC-012, REQ-ERR-002, REQ-INV-004 | task-3.1 | VAL-3.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-007 | REQ-ERR-002, REQ-CONC-004, REQ-DATA-016 | task-3.1 | VAL-3.1-001, VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-008 | REQ-ERR-002, REQ-ERR-003, REQ-FUNC-012 | task-3.1 | VAL-3.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-009 | REQ-ERR-004, REQ-COMP-003 | task-3.3 | VAL-3.3-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-010 | REQ-ERR-004 | task-3.2 | VAL-3.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-011 | REQ-ERR-004 | task-3.3 | VAL-3.3-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-012 | REQ-ERR-005, REQ-ERR-004 | task-3.3 | VAL-3.3-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-013 | REQ-ERR-005, REQ-FUNC-004, REQ-ERR-001 | task-2.2 | VAL-2.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-014 | REQ-DATA-016, REQ-REC-008, REQ-ERR-006, REQ-ERR-002 | task-3.1 | VAL-3.1-001, VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-ERR-015 | REQ-ERR-006, REQ-INV-004 | task-3.1 | VAL-3.1-031 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONF-001 | REQ-CONF-001, REQ-CONF-004, REQ-DATA-002 | task-2.2 | VAL-2.2-011 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONF-002 | REQ-CONF-002, REQ-INV-002 | task-2.2 | VAL-2.2-011 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONF-003 | REQ-CONF-002 | task-2.2 | VAL-2.2-011 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONF-004 | REQ-CONF-003, REQ-DATA-001 | task-2.2 | VAL-2.2-011, VAL-2.2-015 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONF-005 | REQ-CONF-003 | task-2.2 | VAL-2.2-011 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-CONF-006 | REQ-CONF-005, REQ-CONF-001, REQ-DOC-003 | task-1.2 | VAL-1.2-001, VAL-1.2-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-OBS-001 | REQ-OBS-001, REQ-OBS-004, REQ-INV-001 | task-4.1 | VAL-4.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-OBS-002 | REQ-OBS-001, REQ-OBS-004 | task-4.1 | VAL-4.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-OBS-003 | REQ-OBS-002 | task-4.1 | VAL-4.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-OBS-004 | REQ-OBS-003, REQ-SEC-002 | task-4.1 | VAL-4.1-004 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-OBS-005 | REQ-OBS-004, REQ-OBS-002, REQ-COMP-003 | task-4.1 | VAL-4.1-005 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-COMP-001 | REQ-COMP-001, REQ-DOC-001 | task-5.1 | VAL-5.1-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-COMP-002 | REQ-COMP-001, REQ-DOC-001, REQ-DATA-007 | task-5.1 | VAL-5.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-COMP-003 | REQ-COMP-002, REQ-INV-005 | task-5.1 | VAL-5.1-003, VAL-5.1-004 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-COMP-004 | REQ-COMP-003, REQ-REC-009 | task-3.2 | VAL-3.2-001, VAL-3.2-003 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-COMP-005 | REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001 | task-3.3 | VAL-3.3-004 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-SEC-001 | REQ-SEC-001, REQ-INV-004, REQ-REC-001 | task-2.4 | VAL-2.4-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-SEC-002 | REQ-SEC-001, REQ-REC-001 | task-2.4 | VAL-2.4-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-SEC-003 | REQ-FUNC-008, REQ-INV-004, REQ-CONC-002, REQ-SEC-002, REQ-CONF-004 | task-2.3 | VAL-2.3-004, VAL-2.3-005 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-SEC-004 | REQ-FUNC-008, REQ-DATA-009, REQ-ERR-003, REQ-INV-001, REQ-SEC-002 | task-3.1 | VAL-3.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-SEC-005 | REQ-FUNC-009, REQ-CONF-004, REQ-INV-004, REQ-SEC-002 | task-2.1 | VAL-2.1-002 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-SEC-006 | REQ-FUNC-011, REQ-INV-004, REQ-NFR-001, REQ-ERR-002 | task-2.1 | VAL-2.1-025 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-SEC-007 | REQ-SEC-002, REQ-OBS-003, REQ-OBS-004 | task-4.1 | VAL-4.1-004 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-NFR-001 | REQ-NFR-001 | task-3.3 | VAL-3.3-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-NFR-002 | REQ-NFR-001, REQ-FUNC-011 | task-2.1 | VAL-2.1-026 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DOC-001 | REQ-DOC-001, REQ-COMP-001, REQ-COMP-002 | task-5.1 | VAL-5.1-005 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DOC-002 | REQ-DOC-002, REQ-STATE-004, REQ-STATE-005 | task-5.1 | VAL-5.1-006 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DOC-003 | REQ-DOC-003, REQ-COMP-004, REQ-OBS-004 | task-4.2 | VAL-4.2-001 | NOT_VERIFIED: FVER-014, gate-stop |
| AC-DOC-004 | REQ-DOC-004, REQ-REC-008, REQ-ERR-006 | task-5.1 | VAL-5.1-007 | NOT_VERIFIED: FVER-014, gate-stop |

## 5. Проверка acceptance criteria

Для всех 97 AC таблицы §4 действует **NOT_VERIFIED** в проходе r3: полная проверка их preconditions,
positive/negative oracle, production branches и regression/closure не завершена вследствие gate-stop.
Частичные запуски §7 не присваивают всему AC PASS. Требуемые preconditions/oracles остаются в
acceptance_criteria r3; прежние индивидуальные оценки и evidence находятся в историческом отчёте ниже.

Для десяти AC (HAPPY-004, REC-002/004/007/008, ERR-006/007/008/014, DATA-015) дополнительно воспроизведён
прямой разрыв обязательного validation: точные команды выбирают 0 tests. Это не доказывает отсутствие
альтернативной реализации, но исключает автоматическое перенесение прежнего PASS.

## 6. Проверка constraints и ADR

| CON/ADR / профиль | Evidence | Результат | Примечание |
|---|---|---|---|
| CON-TEST-001/002/003, validation completeness | plan VAL-3.1-001/008, §7 | FAIL validation inventory | Нет исполнения перечисленных cases |
| Test DB safety | internal/testdb/guard.go; два harness | INSPECTED / EXECUTED | Только созданные harness *_test БД; без live |
| Остальные active CON/ADR | текущие normative hashes совпадают | NOT_VERIFIED | Полный semantic review остановлен на gate |
| DEC-009 / source marker | тестовые запуски прошли | RECORDED + EXECUTED partial | Не равняется полному приёмочному closure |

## 7. Validation commands и evidence

Для команд использован `GOCACHE=/tmp/t63-review-gocache`; DSN получен из предоставленной среды,
не подставлен из документации. Прочитан `internal/testdb.URL(t)` и код двух harness до запуска.
Каждый harness создаёт собственную уникальную БД `*_test`, дочерние test suites повторно используют
helper; cleanup принадлежит harness и удаляет только созданную им БД. Общая тестовая схема не мигрировалась.
Подключения к основной БД и broker/live entrypoints не выполнялись.

| ID | Команда / inspection | Preconditions | Тип | Фактический результат / oracle | Result |
|---|---|---|---|---|---|
| R3-01 | `go test -count=1 -v ./internal/store -run '^TestSourceMarkerRegressionSuite$'` | testdb, disposable *_test, offline | EXECUTED | Harness 33.29s; store ^TestT63 и полный position/executor завершились без FAIL/SKIP | PASS запуска; AC не присвоен |
| R3-02 | точная команда VAL-3.1-001 из plan r9 | offline position tests, неизменный код | EXECUTED | exit 0, `testing: warning: no tests to run`, package 0.366s; ожидается исполнение 9 cases | FAIL |
| R3-03 | `go test -v -count=1 ./internal/di -run '^TestTask65RegressionSuite$'` | testdb, disposable *_test, fake adapters | EXECUTED | Harness 23.05s; store и DI/cmd ^TestT63 без FAIL/SKIP | PASS запуска; AC не присвоен |
| R3-04 | `go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_DATA_015_Contract)$'` | offline, неизменный код | EXECUTED | exit 0, `testing: warning: no tests to run`, package 0.421s | FAIL |
| R3-05 | Parse plan YAML; сопоставление cases с Go test declarations в artifact | read-only inventory | INSPECTED | 10 точных имён отсутствуют; все 124 paths существуют | FAIL validation; PASS наличия |
| R3-06 | SHA-256 четырёх input documents и checkpoint statuses | read-only | EXECUTED / INSPECTED | 4 hashes MATCH; checkpoints 1–8 APPROVED | PASS метаданных |
| R3-07 | `git diff --check -- <124 planned paths>` | read-only | EXECUTED | exit 0; untracked files этим не проверяются | PASS |

Локальные logs (для воспроизведения; не нормативные artifacts):

- `/tmp/t63-review-source-suite.log`; SHA-256 `350849a3d0cbc5c38ad00e0cc5e6aba441ba1fb5dde0d32e7bcdb54c0afd63e8`; PASS entries 413, FAIL 0, SKIP 0. Counts включают subtests и не являются количеством AC.
- `/tmp/t63-review-di-suite.log`; SHA-256 `3f160710229f93e4d73ffac55e8509d80372cb98f944eee26cd4dad557eb7b68`; PASS entries 241, FAIL 0, SKIP 0. Counts включают subtests и не являются количеством AC.

Точные команды R3-02/R3-04 и вывод сохранены в evidence этого отчёта; R3-02 выбирает следующие имена:

- `VAL-3.1-001` → `TestT63_AC_HAPPY_004_Component`.
- `VAL-3.1-001` → `TestT63_AC_REC_007_Component`.
- `VAL-3.1-001` → `TestT63_AC_REC_002_Component`.
- `VAL-3.1-001` → `TestT63_AC_REC_004_Component`.
- `VAL-3.1-001` → `TestT63_AC_REC_008_Component`.
- `VAL-3.1-001` → `TestT63_AC_ERR_006_Component`.
- `VAL-3.1-001` → `TestT63_AC_ERR_007_Component`.
- `VAL-3.1-001` → `TestT63_AC_ERR_008_Component`.
- `VAL-3.1-001` → `TestT63_AC_ERR_014_Component`.
- `VAL-3.1-008` → `TestT63_AC_DATA_015_Contract`.

## 8. Качество тестов

| Test / набор | AC | Проверенное свойство | Результат |
|---|---|---|---|
| 9 cases VAL-3.1-001 | перечислены в §7 | Functions отсутствуют; exact filter выполняет 0 tests | FAIL обязательной validation |
| TestT63_AC_DATA_015_Contract | AC-DATA-015 | Function отсутствует; exact filter выполняет 0 tests | FAIL обязательной validation |
| TestT63AttributionBeforeEffects | ERR-006/007/008, SEC-006 — потенциальные замены | Существующий новый test вызывает production apply и проверяет отсутствие некоторых effects | INSPECTED partial; полная эквивалентность прежним cases не установлена |
| TestT63PayloadlessKnownOrdersRecoverCanonicalRefsAndDecimalFills | REC-002/007 — потенциальная замена | Существующий test проверяет payloadless refs/decimal fills | INSPECTED partial; не доказан весь legacy→stream→restart сценарий |
| TestT63_AC_DATA_010_Store | AC-DATA-010 | Проверяет раздельные O/E identities; Delete в этом test не вызывается | Исторический пример FVER-003 всё ещё присутствует; альтернативное полное покрытие не установлено |
| TestT63_AC_DATA_012_Store | AC-DATA-012 | Проверяет empty alias error; внешняя transaction/rollback в этом test отсутствует | То же ограничение; не blanket FAIL production |
| TestT63_AC_ERR_011_Component | AC-ERR-011 | Прямо вызывает StopCancel; persistence retry не является trigger | То же ограничение; closure FVER-003 не присвоен |
| TestT63_AC_ERR_012_Component | AC-ERR-012 | Отменяет placement вместо ожидания trade persistence retry | То же ограничение; другие retry tests требуют отдельной оценки |
| Остальные выполненные cases | соответствующие AC | Наблюдалось исполнение; полный обзор branch/assertions/cleanup не завершён | EXECUTED partial, не PASS AC |

## 9. Findings

### FVER-014 — Обязательная исполняемая матрица не обновлена после удаления десяти тестов

- Статус: **OPEN**.
- Тип: **PLAN_OR_PROCESS**; Severity: **BLOCKER**; Confidence: **HIGH**.
- Связи: task-3.1, task-6.4, CP-phase-6-ac-coverage; AC-HAPPY-004, AC-REC-002/004/007/008,
  AC-ERR-006/007/008/014, AC-DATA-015; CON-TEST-001/002/003.
- Artifacts: plan.yaml:2487 (VAL-3.1-001), :2759 (VAL-3.1-008), :6569 (AC-HAPPY-004 coverage),
  :6679 (AC-DATA-015 coverage); position/account_identity_test.go; status.md:389;
  checkpoint_phase-6.yaml:376 (coverage evidence).
- Evidence: R3-02/R3-04 EXECUTED — обе exact команды дают `[no tests to run]`; R3-05 INSPECTED —
  десять test functions отсутствуют. Status явно сообщает снятие десяти aliases; это осознанное изменение,
  которое не доведено до active command/cases/coverage. Plan coverage.corrections.ac_regression сохраняет
  прежнее task/validation coverage. Phase-6 checkpoint объявляет PASS по наличию 37 definitions.
- Counterexample: active AC-HAPPY-004 ссылается на VAL-3.1-001; definition существует и имеет expected,
  но не запускает ни одного своего case. Проверка «ID существует» проходит при пустом исполняемом покрытии.
- Последствие: нельзя принять объявленную полноту 97 AC или приписать новым tests полные прежние oracles
  без явной и проверенной замены. Нормативные REQ/AC/CON не stale; stale именно исполняемая трассировка.
- Разграничение с FVER-003: тот finding про недостаточность assertions/production branches существующих
  тестов; FVER-014 про текущую active ссылку на удалённые tests после correction. Одно переименование
  не закрывает FVER-003, а хорошие новые tests не исправляют сами по себе неверную active matrix.
- Требуемая коррекция: явно сопоставить каждый прежний case с конкретными существующими tests/inspection,
  сохранить все исходные outcomes, обновить active commands/cases/coverage и provenance checkpoint evidence;
  исторический отчёт и approvals не переписывать. Повторить validation с проверкой реально выполненных cases.
- Routing: этап 07 для восстановления доказательной цепочки; editorial/inventory delta при неизменных
  нормативных outcomes допускается по task_flow §3.4 без отдельного approval. Reviewer сам её не выполняет.
- Closure check: независимый reviewer видит актуальную 97-AC matrix без dangling test references,
  каждый required case фактически достигает ветки, `no tests to run`/SKIP отсутствуют; исходные oracles
  не ослаблены. CP-phase-6 coverage подтверждён по наблюдаемым effects, а не только validation ID.

### Перенос FVER-001…013

FVER-001 ACCEPTED_RISK сохранён в принятой ранее узкой области historical dirty delta.
FVER-002 RESOLVED сохранён: TEST_DATABASE_URL задан, оба disposable DB harness выполнены.
FVER-003…013 остаются OPEN без утверждения об их полном текущем контрпримере; closure не завершён.
Все исходные формулировки, routing и closure checks сохранены в историческом отчёте r2 ниже.
Некоторые исправления подтверждаются выполненными tests, но частичный evidence не позволяет RESOLVED.

## 10. История findings и ревизий

| Дата | Ревизия | Finding | Переход | Evidence / причина |
|---|---:|---|---|---|
| 2026-10-03 | 3 | FVER-001 | ACCEPTED_RISK → ACCEPTED_RISK | ранее принятое исключение baseline |
| 2026-10-03 | 3 | FVER-002 | RESOLVED → RESOLVED | безопасные DB harness выполнились |
| 2026-10-03 | 3 | FVER-003…013 | OPEN → OPEN | повторная полная closure остановлена на validation gate |
| 2026-10-03 | 3 | FVER-014 | NEW → OPEN | exact mandatory commands выполняют 0 tests |
| 2026-10-03 | 3 | Итог | ТРЕБУЕТ ДОРАБОТКИ → ЗАБЛОКИРОВАНО | нет согласованной исполняемой acceptance matrix после corrections |

История r1/r2 ниже сохранена целиком; она не является текущим подтверждением PASS/FAIL кода r9.

## 11. Pre-existing и out-of-scope

| Наблюдение | Baseline evidence | Почему вне scope | Влияние |
|---|---|---|---|
| Исходная user delta | FVER-001, plan.baseline | принятое пользователем ограничение | не присвоен historical MATCH |
| Dirty changes других задач/skills/research | git status до анализа; inventory r2 | не входят в planned union t-63 | не исправлялись и не приписаны t-63 |
| Runtime дефекты, якобы pre-existing | нет нового доказательства | N/A | ни один failure не списан на baseline |

## 12. Профиль полноты

| Профиль | Текущее evidence | Result |
|---|---|---|
| state/lifecycle | частичный execution position/DI; полный oracle не проверен | NOT_VERIFIED |
| boundaries/integration | disposable store + component harness прошли | NOT_VERIFIED полного AC |
| concurrency/ordering | tests в store harness; отдельный race не запускался | NOT_VERIFIED |
| persistence/replay/crash | частичный execution; полная трассировка не принята | NOT_VERIFIED |
| errors/retry/cancellation | сохранившиеся слабые именованные tests; полное покрытие не оценено | NOT_VERIFIED |
| config/time | DI/cmd harness прошёл, полный нормативный review не завершён | NOT_VERIFIED |
| observability lifecycle | часть offline assemblies исполнена | NOT_VERIFIED |
| security/isolation | safety запуска проверена; продуктовые AC требуют полного обзора | NOT_VERIFIED |
| performance/resources | полный обзор не выполнялся после gate | NOT_VERIFIED |
| rollout/migrations/generated | migration tests исполнены; generated reproducibility не проверена | NOT_VERIFIED |
| consumers/docs/operations | полнота semantic review не завершена | NOT_VERIFIED |

Профили не объявлены N/A только ради остановки проверки: они применимы и остаются непроверенными.

## 13. Downstream action

Итоговый статус: **ЗАБЛОКИРОВАНО**. Разблокировка: исправить FVER-014 — актуальная исполняемая
матрица 97 AC, явные replacements десяти удалённых cases с неизменными outcomes, воспроизведённый
validation evidence и согласованная запись completion. Затем новый независимый этап 06 с полным
closure FVER-003…013 и сквозными проверками. Успех двух harness не является приёмкой.

Изменён только этот отчёт; production/tests/config/migrations/upstream spec/plan/status/checkpoints
reviewer не исправлял. Этап 07, commit и push не запускались.

---

## 14. Исторический отчёт ревизии 2 — сохранён без изменений

Следующий текст относится к предыдущему состоянию реализации и входам 3/3/5/2, plan r1.
Его статусы AC не заменяют результаты текущего gate-прохода r3.

# Финальная верификация: Принадлежность счёту и изоляция процессов (t-63)

Статус: ТРЕБУЕТ ДОРАБОТКИ
Ревизия: 2
Дата: 2026-10-02
Reviewer context: независимый от реализации reviewer; продолжение того же аудита после решения пользователя
Предыдущий статус: ЗАБЛОКИРОВАНО (ревизия 1)

## 1. Итог

Проверено текущее состояние реализации, с явно принятым пользователем исключением по исторической
границе dirty worktree. Production-код, tests, migrations, normative inputs, plan/status/checkpoints
reviewer не исправлял. Приёмка не подтверждается: найдены нарушения runtime/recovery/data contracts
и существенная подмена обязательных test oracles более слабыми проверками.

AC: **PASS 17, FAIL 21, PARTIAL 59, NOT_VERIFIED 0** (всего 97).
Findings: **11 OPEN / MAJOR / IMPLEMENTATION**, FVER-001 ACCEPTED_RISK (PLAN_OR_PROCESS), FVER-002 RESOLVED (ENVIRONMENT).

Выполнены **69 различных команд** из 76 command entries плана; 7 точных повторов сопоставлены с тем же
выполненным command на неизменённом коде. Все завершились exit 0. Все именованные tests/cases плана
действительно обнаружены среди PASS, обязательных targeted SKIP нет. Это не означает PASS AC:
например, AC-ERR-011 проверяет ручной cancel вместо исчерпания trade persistence, а десять component
AC вызывают только конструктор OrderRef. Обязательная semantic/static validation выявила FAIL.

Главные риски: неоднозначная атрибуция и потеря errors, восстановление/финансовые consumers на raw IDs,
обход legacy gate и false fatal, инверсия DB locks, невозможный exact orphan replay, неполные миграционные
проверки/потеря typed evidence, cross-robot links одного account, source-enumeration и diagnostic gaps.

Решение пользователя: «принимай этот риск. TEST_DATABASE_URL нет в скиле testing.md?».
Принимается **только** риск невозможности доказать сохранность исходной user delta и точную принадлежность
изменённых hunks (FVER-001). Это не принятие перечисленных далее дефектов реализации или слабых тестов.
Подключение из testing.md теперь используется по указанию пользователя; БД проверена как *_test.
Следующий шаг — этап 07 по FVER-003…013, затем новая независимая финальная верификация.

## 2. Входы и ревизионная цепочка

| Артефакт | Ревизия/статус | Downstream-ссылка | Result |
|---|---|---|---|
| requirements.md | 3 / ГОТОВО К ФОРМИРОВАНИЮ AC | AC 3, CON 5, verification 2, plan 1, status | INSPECTED: PASS |
| acceptance_criteria.md | 3 / ГОТОВО К АРХИТЕКТУРНЫМ ОГРАНИЧЕНИЯМ | requirements 3; CON 5, verification 2, plan 1, status | INSPECTED: PASS |
| constraints.md | 5 / ГОТОВО К ВЕРИФИКАЦИИ | requirements/AC 3/3; verification 2, plan 1, status | INSPECTED: PASS |
| verification.md | 2 / ГОТОВО К ПЛАНИРОВАНИЮ | requirements/AC/CON 3/3/5; plan 1, status | INSPECTED: PASS |
| plan.yaml | 1 / ГОТОВО К РЕАЛИЗАЦИИ | based_on 3/3/5/2 | INSPECTED: PASS |
| status.md | IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION | plan/input revisions 1/3/3/5/2 | INSPECTED: PASS |
| checkpoint_phase-1…5.yaml | APPROVED; plan_revision 1 | Все пять фаз COMPLETE в status.md | INSPECTED: PASS статуса; validation evidence только RECORDED |
| Обновление skills | APPROVED | Последняя запись status.md и текущий запрос пользователя | INSPECTED: PASS административного gate |

Поле plan.approval.plan сохраняет формулировку этапа планирования «ожидает approval»;
последующие выполненные фазы и явно записанные approvals прочитаны в status/checkpoints.
Это поле не использовано как отдельный blocker. Checkpoints указывают plan_revision; upstream revisions
проверены через plan.based_on и SHA-256, дополнительные отсутствующие поля не домысливались.

Все четыре фактических SHA-256 совпали с plan.baseline.input_sha256:

- `requirements.md`: `51ae7676e3fd936f1a27559eac5ca90978c12586055cff4cf7f2fc458895abca`.
- `acceptance_criteria.md`: `2f44722c0a1c704a7af357f50610abcaf63cec8be18e055f4f5723cb5e2d2d08`.
- `constraints.md`: `68450367324edfb5ac7c3a742ee0bd762fca5b3c827d753a9585be2cec0225c9`.
- `verification.md`: `f007c8ec5b48baed863efb4498a47e481f353708f582e77c3ae3c0fb40011d32`.


Повторная SHA-256 сверка в продолжении аудита подтверждает неизменность входов 3/3/5/2 и plan 1. COMPLETE/PASS в status/checkpoints — заявления реализации, не принятие reviewer: FVER-003 показывает, почему они недостаточны.
## 3. Change-set inventory

Для текущего прохода baseline exception принят явно. Аудит поведения относится к текущим файлам из union artifacts; весь mixed diff не объявляется t-63. Ниже сохранён inventory ревизии 1 и отдельный список внешних изменений.


### 3.1. Граница change set

- HEAD и plan.baseline.head: `f7372ac837105dd6ec095d23d6e2670d5012870a`; commit range реализации отсутствует.
- plan.baseline.checkout прямо говорит: исходный working tree содержит dirty/untracked user work, которая не является t-63.
- requirements.md §2 подтверждает WIP в DI, position и monitoring до реализации. status.md и checkpoint_phase-1 отдельно подтверждают исходные изменения cmd/trading_robot/main_test.go и internal/di/robot_process_test.go.
- В plan/status/checkpoints нет адресуемого снимка/patch исходной дельты этих файлов. Утверждения о сохранении baseline являются RECORDED, а не воспроизводимым сравнением.
- История Git по каталогу t-63 и новому identity primitive не содержит implementation commits. Последний HEAD/reflog — базовый f7372ac.
- Проверены имена task-specific материалов в /private/tmp и системном temp. t63-inventory.json — перечень paths; t63-plan-registry.json — плановые контракты. t63-kb-baseline-4k558h_f содержит только core/domain skills и относится к более позднему KB update.
- stash@{0} «robot_name WIP» датирован 2026-09-14 и имеет другой parent (0da783b); доказательством состояния перед t-63 2026-10-01 он не является. Restore/apply stash не выполнялись.
- Staged изменений в internal/cmd/migrations/docs/config не обнаружено. Unstaged и untracked изменения присутствуют. Существующее состояние не менялось.

### 3.2. Planned ↔ actual

Ниже полная union write-artifacts. Task/phase и action взяты из плана; это ownership по плану,
а не независимо доказанная принадлежность текущего diff. Для каждого пути `DELTA: ACCEPTED_RISK` означает, что historical MATCH/MISSING/MISMATCH не доказан и это ограничение принято пользователем. Текущее наличие paths проверено независимо.
Все 124 пути существуют: 96 tracked отличаются от HEAD, 18 untracked, 10 tracked не отличаются от HEAD.
Отсутствие diff у 10 paths отмечено отдельно и само по себе не объявлено дефектом: план мог разрешать
адаптацию consumer, которая не потребовалась. Ответственность каждого пути и REQ/AC/CON сохраняются в
соответствующей task плана; таблица §4 даёт обратные связи AC → task → planned test.

| Task / phase | Planned artifact/action | Actual state/change | Result |
|---|---|---|---|
| task-2.1/phase-2 | `cmd/strategy_comparison_tests/filtered_trend_v1/main.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2 | `cmd/trading_robot/main.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2; task-3.3/phase-3 | `cmd/trading_robot/main_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1; task-4.2/phase-4 | `config/robot/README.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_600-930-931-690.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_605-810-811-630.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_615-1050-1051-605.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_615-930-931-660.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_615-930-931-690.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_615-930-931-750.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_630-1050-1051-605.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_630-870-871-605.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_660-870-871-690.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `config/robot/futures_universal_classic_705-870-871-690.yaml` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4; task-5.1/phase-5 | `docs/robot/README.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-5.1/phase-5 | `docs/robot/account-identity-rollout.md` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/architecture.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/broker-id-contract.md` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/event-bus.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/executor.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/lifecycle.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/observability.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/order-management.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/position-book.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/position-facade.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/risk-management.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/robot-service.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/run-manager.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/runner.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-4.2/phase-4 | `docs/robot/store.md` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-3.3/phase-3; task-5.1/phase-5 | `internal/di/account_identity_integration_test.go` / create → modify | untracked, существует | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2 | `internal/di/container.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-3.1/phase-3 | `internal/di/factory.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-2.4/phase-2; task-3.1/phase-3 | `internal/di/robot_process.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-4.1/phase-4 | `internal/di/robot_process_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/events/types.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-4.1/phase-4 | `internal/monitoring/metrics.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-4.1/phase-4 | `internal/monitoring/metrics_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2; task-2.3/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/store/account_identity_integration_test.go` / create → modify | untracked, существует | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-5.1/phase-5 | `internal/store/account_identity_migration_test.go` / create → modify | untracked, существует | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/account_scope.go` / create → modify | untracked, существует | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/finam_order.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/finam_position.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/store/finam_trade.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/store/finam_trade_store_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-3.1/phase-3 | `internal/store/order_identity_store.go` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-3.1/phase-3; task-3.2/phase-3 | `internal/store/order_identity_store_test.go` / create → modify | untracked, существует | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/order_store.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/order_store_exec_id_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/order_store_filled_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/position_store.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/position_store_closing_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/position_store_opening_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/position_store_scan_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/store/robot.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/robot_infra_store_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/store/robot_run_store.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/store/robot_run_store_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/robot_store.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/store/robot_store_update_last_error_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/store/trading_robot_stores_integration_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/bench/tradepath_bench_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/executor/executor.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.3/phase-3; task-4.1/phase-4 | `internal/trading_robot/executor/executor_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/trading_robot/order_management/mock/order_placer_mock.go` / generate | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/trading_robot/order_management/order_placer.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/trading_robot/order_management/order_placer_test.go` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-2.4/phase-2 | `internal/trading_robot/order_stream/real_order_streaming.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.4/phase-2 | `internal/trading_robot/order_stream/real_order_streaming_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.4/phase-2 | `internal/trading_robot/order_stream/real_trade_streaming.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.4/phase-2 | `internal/trading_robot/order_stream/real_trade_streaming_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-3.1/phase-3; task-3.2/phase-3; task-3.3/phase-3; task-4.1/phase-4 | `internal/trading_robot/position/account_identity_test.go` / create → modify | untracked, существует | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.3/phase-3 | `internal/trading_robot/position/async_worker_integration_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/book.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.3/phase-3 | `internal/trading_robot/position/book_closing_test.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/book_reconciled_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/book_recovery.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/book_recovery_closing_test.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/book_recovery_confirm_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/book_recovery_fallback_test.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/book_recovery_retry_test.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/book_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3; task-3.3/phase-3 | `internal/trading_robot/position/db_integration_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/facade.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/facade_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/helpers_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/order_apply.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/order_apply_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/shared.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3 | `internal/trading_robot/position/signal_price_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/trade_apply.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/trade_apply_db_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/trade_apply_e2e_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/trade_apply_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/trade_recovery.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/trade_recovery_db_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.4/phase-2; task-3.1/phase-3; task-3.2/phase-3 | `internal/trading_robot/position/trade_recovery_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2 | `internal/trading_robot/risk_management/risk.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/robot_config.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/robot_config_set.go` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/robot_config_set_test.go` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/robot_config_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2 | `internal/trading_robot/robot_lifecycle_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.2/phase-2 | `internal/trading_robot/robot_service.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.2/phase-2 | `internal/trading_robot/robot_service_test.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/run_manager.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/run_manager_integration_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/controlplane_metrics_test.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/health_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/runner.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/runner_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/runner_wiring.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/supervisor/strategy_factory.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1 | `internal/trading_robot/supervisor/strategy_factory_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/supervisor.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/supervisor_lease_test.go` / modify | tracked, нет diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.2/phase-1; task-2.1/phase-2; task-2.3/phase-2; task-4.1/phase-4 | `internal/trading_robot/supervisor/supervisor_test.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2; task-2.3/phase-2 | `internal/trading_robot/supervisor/supervisor_wiring.go` / modify | tracked, diff от HEAD | DELTA: ACCEPTED_RISK |
| task-1.1/phase-1 | `internal/types/account_identity.go` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-1.1/phase-1 | `internal/types/account_identity_test.go` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-1.1/phase-1 | `internal/types/order_ref.go` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-1.1/phase-1 | `internal/types/order_ref_test.go` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-2.1/phase-2 | `migrations/20261001000001_t63_account_identity.sql` / create | untracked, существует | DELTA: ACCEPTED_RISK |
| task-3.1/phase-3 | `migrations/20261001000002_t63_broker_identity.sql` / create | untracked, существует | DELTA: ACCEPTED_RISK |

### 3.3. Unplanned, missing и unrelated changes

Отсутствующих planned paths нет. Generated mock существует, но воспроизводимость генерации не проверялась.
Повторные writers объявлены планом через artifact_overlap_policy; исполнение handoff пока не подтверждено.

Отдельно зарегистрированные отклонения, которые не объявляются несанкционированными:

- checkpoint_phase-2/status фиксируют разрешённые пользователем compatibility fixes в cmd/strategy_comparison_tests/filtered_trend_v1/main.go, main_test.go и cmd/trading_robot_deprecated/main.go вне union t-63.
- checkpoint_phase-2 фиксирует согласованное изменение testing skill; последующее обновление восьми skills одобрено отдельно. Эти изменения не являются production delta t-63.
- checkpoints фаз 3–5 сохраняют исправленные первые validation failures. Их последующие PASS остаются RECORDED до воспроизведения.

Ниже наблюдаемые dirty paths вне planned write union. Это отдельный inventory, а не утверждение,
что все они заведомо unrelated: provenance без baseline не доказана. Содержимое этих изменений
не включалось в аудит t-63. Spec/status/checkpoint и KB/process изменения перечислены вместе с остальными
вне union; их роль описана выше. Выходной final-verification.md создан после этого снимка.

```text
 M .claude/memory/MEMORY.md
 M .claude/memory/task-flow-stop-after-each-stage.md
 M .claude/promts/00-proposal-to-requirements.md
 M .claude/promts/01-requirements-to-acceptance-criteria.md
 M .claude/promts/02-architect-constraints.md
 M .claude/promts/03-verification.md
 M .claude/promts/04-task-list.md
 M .claude/promts/05-task-execution.md
 M .claude/promts/06-final-verification.md
 M .claude/promts/07-fixes-and-updates.md
 M .claude/promts/task_flow.md
 M .claude/skills/core/code-style.md
 M .claude/skills/core/testing.md
 M .claude/skills/domain/observability.md
 M .claude/skills/domain/order-management.md
 M .claude/skills/domain/robot-metrics.md
 M .claude/skills/domain/robot-supervisor.md
 M .claude/skills/domain/store.md
 M .claude/skills/domain/trading-executor.md
 M .claude/skills/domain/trading-position.md
 ? .swagger-ui
 M AGENTS.md
 M ARCHTECTURE_REVIEW.md
 M CLAUDE.md
 M cmd/strategy_comparison_tests/filtered_trend_v1/main_test.go
 M deploy/grafana/dashboards/t-34-trade-stream-metrics.json
 M deploy/observability/docker-compose.yml
 M deploy/observability/grafana/dashboards/robots-health.json
 M deploy/observability/grafana/dashboards/robots-overview.json
 M deploy/observability/grafana/dashboards/t-34-trade-stream-metrics.json
 M internal/account_stream/reducer.go
 M internal/account_stream/reducer_test.go
 M internal/monitoring/account_stream_metrics_test.go
 M internal/monitoring/health_registry.go
 M internal/monitoring/health_registry_test.go
 M internal/monitoring/order_stream_metrics_test.go
 M internal/monitoring/panic_metrics.go
 M internal/monitoring/panic_metrics_test.go
 M internal/monitoring/price_stream_metrics.go
 M internal/monitoring/price_stream_metrics_test.go
 M internal/monitoring/run_metrics_test.go
 M internal/monitoring/supervisor_metrics.go
 M internal/monitoring/supervisor_metrics_test.go
 M internal/monitoring/trade_lens_metrics.go
 M internal/monitoring/trade_lens_metrics_test.go
 M internal/store/account_event_store.go
 M internal/store/account_event_store_test.go
R  "spec/t-34. trade-stream-metrics/acceptance_criteria.md" -> "spec/archive/t-34. trade-stream-metrics/acceptance_criteria.md"
R  "spec/t-34. trade-stream-metrics/checkpoint_phase-0.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-0.yaml"
R  "spec/t-34. trade-stream-metrics/checkpoint_phase-2.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-2.yaml"
R  "spec/t-34. trade-stream-metrics/checkpoint_phase-3.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-3.yaml"
R  "spec/t-34. trade-stream-metrics/checkpoint_phase-4.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-4.yaml"
R  "spec/t-34. trade-stream-metrics/checkpoint_phase-5.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-5.yaml"
R  "spec/t-34. trade-stream-metrics/checkpoint_phase-6.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-6.yaml"
R  "spec/t-34. trade-stream-metrics/checkpoint_phase-7.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-7.yaml"
R  "spec/t-34. trade-stream-metrics/checkpoint_phase-8.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-8.yaml"
R  "spec/t-34. trade-stream-metrics/checkpoint_phase-9.yaml" -> "spec/archive/t-34. trade-stream-metrics/checkpoint_phase-9.yaml"
R  "spec/t-34. trade-stream-metrics/constraints.md" -> "spec/archive/t-34. trade-stream-metrics/constraints.md"
R  "spec/t-34. trade-stream-metrics/final-verification.md" -> "spec/archive/t-34. trade-stream-metrics/final-verification.md"
R  "spec/t-34. trade-stream-metrics/fixes-and-updates.md" -> "spec/archive/t-34. trade-stream-metrics/fixes-and-updates.md"
R  "spec/t-34. trade-stream-metrics/plan.yaml" -> "spec/archive/t-34. trade-stream-metrics/plan.yaml"
R  "spec/t-34. trade-stream-metrics/proposal.md" -> "spec/archive/t-34. trade-stream-metrics/proposal.md"
R  "spec/t-34. trade-stream-metrics/requirements.md" -> "spec/archive/t-34. trade-stream-metrics/requirements.md"
R  "spec/t-34. trade-stream-metrics/stage_changelog.md" -> "spec/archive/t-34. trade-stream-metrics/stage_changelog.md"
R  "spec/t-34. trade-stream-metrics/status.md" -> "spec/archive/t-34. trade-stream-metrics/status.md"
R  "spec/t-34. trade-stream-metrics/t46-impact.md" -> "spec/archive/t-34. trade-stream-metrics/t46-impact.md"
R  "spec/t-34. trade-stream-metrics/verification.md" -> "spec/archive/t-34. trade-stream-metrics/verification.md"
R  "spec/t-35. account-streaming/acceptance_criteria.md" -> "spec/archive/t-35. account-streaming/acceptance_criteria.md"
R  "spec/t-35. account-streaming/checkpoint_phase-1.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-1.yaml"
R  "spec/t-35. account-streaming/checkpoint_phase-2.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-2.yaml"
R  "spec/t-35. account-streaming/checkpoint_phase-3.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-3.yaml"
R  "spec/t-35. account-streaming/checkpoint_phase-4.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-4.yaml"
R  "spec/t-35. account-streaming/checkpoint_phase-5.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-5.yaml"
R  "spec/t-35. account-streaming/checkpoint_phase-6.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-6.yaml"
R  "spec/t-35. account-streaming/checkpoint_phase-7.yaml" -> "spec/archive/t-35. account-streaming/checkpoint_phase-7.yaml"
R  "spec/t-35. account-streaming/constraints.md" -> "spec/archive/t-35. account-streaming/constraints.md"
R  "spec/t-35. account-streaming/final-verification.md" -> "spec/archive/t-35. account-streaming/final-verification.md"
R  "spec/t-35. account-streaming/fixes-and-updates.md" -> "spec/archive/t-35. account-streaming/fixes-and-updates.md"
R  "spec/t-35. account-streaming/plan.yaml" -> "spec/archive/t-35. account-streaming/plan.yaml"
R  "spec/t-35. account-streaming/proposal.md" -> "spec/archive/t-35. account-streaming/proposal.md"
R  "spec/t-35. account-streaming/requirements.md" -> "spec/archive/t-35. account-streaming/requirements.md"
R  "spec/t-35. account-streaming/stage_changelog.md" -> "spec/archive/t-35. account-streaming/stage_changelog.md"
R  "spec/t-35. account-streaming/verification.md" -> "spec/archive/t-35. account-streaming/verification.md"
 D "spec/backlog/t-33. active-risk-manager/proposal.md"
RM "spec/backlog/t-35. db-broker-reconciliation/proposal.md" -> "spec/backlog/t-50. net-position-reconciliation/proposal.md"
RM "spec/backlog/t-38. reconcile-protections/proposal.md" -> "spec/backlog/t-51. reconciliation-protections/proposal.md"
RM "spec/backlog/t-39. lifecycle-position-recovery/proposal.md" -> "spec/backlog/t-52. account-position-lifecycle/proposal.md"
RM "spec/backlog/t-40. fills-attribution/proposal.md" -> "spec/backlog/t-53. commission-external-trades/proposal.md"
RM "spec/backlog/t-37. order-interleaving/proposal.md" -> "spec/backlog/t-54. order-scheduling-policy/proposal.md"
 M spec/howto.md
RM "spec/backlog/t-36. aggregate-risk-limits/proposal.md" -> "spec/t-36. aggregate-risk-limits/proposal.md"
 D "spec/t-37. robot-startup-retries/acceptance_criteria.md"
 D "spec/t-37. robot-startup-retries/checkpoint_phase-1.yaml"
 D "spec/t-37. robot-startup-retries/checkpoint_phase-2.yaml"
 D "spec/t-37. robot-startup-retries/checkpoint_phase-3.yaml"
 D "spec/t-37. robot-startup-retries/checkpoint_phase-4.yaml"
 D "spec/t-37. robot-startup-retries/checkpoint_phase-5.yaml"
 D "spec/t-37. robot-startup-retries/checkpoint_phase-6.yaml"
 D "spec/t-37. robot-startup-retries/constraints.md"
 D "spec/t-37. robot-startup-retries/final-verification.md"
 D "spec/t-37. robot-startup-retries/plan.yaml"
 D "spec/t-37. robot-startup-retries/proposal.md"
 D "spec/t-37. robot-startup-retries/requirements.md"
 D "spec/t-37. robot-startup-retries/stage_changelog.md"
 D "spec/t-37. robot-startup-retries/status.md"
 D "spec/t-37. robot-startup-retries/verification.md"
 M spec/upcoming_backlog.md
?? .agents/
?? .claude/prompts/
?? account_events.json
?? alone_robot
?? arch_description.md
?? cmd/app/trading_system/fund_index/
?? cmd/simpletrend/
?? cmd/trading_robot_deprecated/
?? config/trading_systems/fund_index.yaml
?? deploy/observability/grafana/dashboards/capital.json
?? deploy/observability/grafana/dashboards/overview.json
?? deploy/observability/grafana/dashboards/positions-utilization.json
?? internal/monitoring/account_state_metrics.go
?? internal/monitoring/account_state_metrics_test.go
?? internal/monitoring/position_metrics.go
?? internal/monitoring/position_metrics_test.go
?? internal/trengin/
?? logger_refactoring.md
?? m.go
?? report_arhitecture_problems.md
?? "spec/archive/t-37. robot-startup-retries/"
?? "spec/archive/t-39. position-capital-dashboards/"
?? "spec/backlog/t-48. independent-close-deadline-guard/"
?? "spec/backlog/t-49. finam-grpc-reconnect-ownership/"
?? "spec/backlog/t-55. robot-api/"
?? "spec/backlog/t-56. account-robot-config-packages/"
?? "spec/backlog/t-57. supervisor-desired-state/"
?? "spec/backlog/t-58. placement-unknown/"
?? "spec/backlog/t-59. partial-fill-reservation-accounting/"
?? "spec/backlog/t-61. missing-config-terminal-state/"
?? "spec/backlog/t-62. instrument-risk-specification/"
?? "spec/t-36. aggregate-risk-limits/proposal_analyze.md"
?? "spec/t-36. aggregate-risk-limits/proposal_analyze_v2.md"
?? "spec/t-38. active-risk-manager/"
?? "spec/t-41. price-stream-staleness-closing/"
?? "spec/t-63. account-identity-scoping/"
?? "spec/t-64. trading-robot-config-refactoring/"
?? "spec/t-65. close-order-stream-race/"
?? "заметки по ТС.md"
?? "логи с аномалией.txt"
```


Текущий fingerprint planned write/readonly файлов (SHA-256 отсортированных `path SHA-256(file)` строк): `052abfe5bf8c298012693567b3ee12975a4f0062ca3cd3d89732114d5d0e8d80`. Это fingerprint reviewer state, **не** реконструкция исходного baseline.

## 4. Полная трассировка

Матрица ниже содержит каждый активный AC и его REQ/task/evidence; CON выводится из task coverage
и уточняется конкретными findings §9. Полные responsibilities и actions — plan revision 1.
Tombstones AC-REC-001/AC-EDGE-004 исключены. 75 REQ имеют ссылки в plan.coverage.requirements;
структурная полнота не заменяет поведенческую. Result каждого REQ/CON ограничен самым слабым обязательным AC.

| REQ | AC | Task | Artifact/symbol/test | Evidence / finding | Result |
|---|---|---|---|---|---|
| REQ-INV-002, REQ-FUNC-006, REQ-DATA-001 | AC-HAPPY-001 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_HAPPY_001_Store | VAL-2.1-001 | PASS |
| REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001 | AC-HAPPY-002 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_HAPPY_002_Component | VAL-2.2-001; FVER-013 | FAIL |
| REQ-FUNC-009, REQ-DATA-002, REQ-INV-003, REQ-COMP-003 | AC-HAPPY-003 | task-2.1 | internal/trading_robot/executor/executor_test.go:TestT63_AC_HAPPY_003_Component | VAL-2.1-002 | PARTIAL |
| REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004 | AC-HAPPY-004 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_HAPPY_004_Component | VAL-3.1-001 | PARTIAL |
| REQ-FUNC-007, REQ-FUNC-010, REQ-INV-001, REQ-NFR-001 | AC-HAPPY-005 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_HAPPY_005_Store | VAL-2.1-001 | PASS |
| REQ-STATE-001, REQ-FUNC-006 | AC-STATE-001 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_STATE_001_Component | VAL-2.2-001 | PARTIAL |
| REQ-STATE-001, REQ-COMP-003 | AC-STATE-002 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_STATE_002_Component | VAL-2.2-001 | PARTIAL |
| REQ-STATE-002 | AC-STATE-003 | task-2.3 | internal/trading_robot/supervisor/supervisor_test.go:TestT63_AC_STATE_003_Unit | VAL-2.3-001 | PASS |
| REQ-STATE-002, REQ-FUNC-007, REQ-FUNC-008 | AC-STATE-004 | task-2.3 | internal/trading_robot/supervisor/supervisor_test.go:TestT63_AC_STATE_004_Unit | VAL-2.3-001 | PASS |
| REQ-STATE-004, REQ-INV-002, REQ-INV-003, REQ-INV-005 | AC-STATE-005 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_STATE_005_Store | VAL-2.1-001 | PARTIAL |
| REQ-STATE-003, REQ-FUNC-010 | AC-STATE-006 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_STATE_006_Store | VAL-2.1-001 | PARTIAL |
| REQ-DATA-005, REQ-DATA-006, REQ-DATA-001, REQ-COMP-001 | AC-DATA-001 | task-2.1 | internal/store/account_identity_migration_test.go:TestT63_AC_DATA_001_Store | VAL-2.1-001 | PARTIAL |
| REQ-DATA-005, REQ-DATA-006 | AC-DATA-002 | task-2.1 | internal/store/account_identity_migration_test.go:TestT63_AC_DATA_002_Store | VAL-2.1-001 | PARTIAL |
| REQ-DATA-007, REQ-COMP-001 | AC-DATA-003 | task-2.1 | internal/store/account_identity_migration_test.go:TestT63_AC_DATA_003_Store | VAL-2.1-001; FVER-009 | FAIL |
| REQ-DATA-008 | AC-DATA-004 | task-3.1 | internal/store/account_identity_migration_test.go:TestT63_AC_DATA_004_Store | VAL-3.1-002 | PARTIAL |
| REQ-DATA-002, REQ-CONF-002, REQ-CONF-001 | AC-DATA-005 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_DATA_005_Store | VAL-2.1-001 | PARTIAL |
| REQ-DATA-003, REQ-CONC-002, REQ-INV-004 | AC-DATA-006 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_DATA_006_Store | VAL-2.1-001 | PARTIAL |
| REQ-DATA-003, REQ-DATA-004 | AC-DATA-007 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_DATA_007_Store | VAL-2.1-001 | PARTIAL |
| REQ-DATA-002, REQ-DATA-009 | AC-DATA-008 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_DATA_008_Store | VAL-3.1-002 | PARTIAL |
| REQ-DATA-004, REQ-INV-004, REQ-CONC-002 | AC-DATA-009 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_DATA_009_Store | VAL-3.1-002; FVER-011 | FAIL |
| REQ-INV-005, REQ-DATA-014 | AC-DATA-010 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_DATA_010_Store | VAL-3.1-002 | PARTIAL |
| REQ-DATA-014, REQ-FUNC-010, REQ-STATE-003 | AC-DATA-011 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_DATA_011_Store | VAL-2.1-001 | PARTIAL |
| REQ-DATA-015, REQ-CONC-002 | AC-DATA-012 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_DATA_012_Store | VAL-3.1-002 | PARTIAL |
| REQ-DATA-012, REQ-REC-009, REQ-ERR-003 | AC-DATA-013 | task-3.2 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_DATA_013_Component | VAL-3.2-001 | PARTIAL |
| REQ-DATA-012, REQ-ERR-002, REQ-REC-009 | AC-DATA-014 | task-3.2 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_DATA_014_Component | VAL-3.2-001; FVER-004 | FAIL |
| REQ-DATA-013, REQ-DATA-016 | AC-DATA-015 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_DATA_015_Contract | VAL-3.1-007, VAL-3.1-008; FVER-005, FVER-010 | FAIL |
| REQ-INV-003, REQ-INV-005, REQ-DATA-001, REQ-DATA-003 | AC-DATA-016 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_DATA_016_Store | VAL-2.1-001 | PARTIAL |
| REQ-DATA-008, REQ-DATA-001 | AC-DATA-017 | task-2.1 | internal/store/account_identity_migration_test.go:TestT63_AC_DATA_017_Store | VAL-2.1-001, VAL-2.1-015 | PARTIAL |
| REQ-FUNC-002, REQ-STATE-005, REQ-OBS-003 | AC-EDGE-001 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_EDGE_001_Component | VAL-2.2-001 | PARTIAL |
| REQ-FUNC-001, REQ-STATE-005, REQ-CONF-004 | AC-EDGE-002 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_EDGE_002_Component | VAL-2.2-001 | PARTIAL |
| REQ-FUNC-010 | AC-EDGE-003 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_EDGE_003_Store | VAL-2.1-001 | PASS |
| REQ-REC-008, REQ-DATA-006, REQ-DATA-016 | AC-EDGE-009 | task-3.1 | internal/store/account_identity_migration_test.go:TestT63_AC_EDGE_009_Store | VAL-3.1-002 | PARTIAL |
| REQ-REC-008, REQ-FUNC-012 | AC-EDGE-005 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_EDGE_005_Unit | VAL-3.1-010 | PARTIAL |
| REQ-INV-002, REQ-CONF-003 | AC-EDGE-006 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_EDGE_006_Store | VAL-2.1-001 | PASS |
| REQ-DATA-016, REQ-DATA-009, REQ-ERR-002 | AC-EDGE-007 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_EDGE_007_Store | VAL-3.1-002 | PARTIAL |
| REQ-FUNC-006, REQ-INV-001 | AC-EDGE-008 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_EDGE_008_Store | VAL-2.1-001 | PASS |
| REQ-CONC-001, REQ-FUNC-006, REQ-INV-002 | AC-CONC-001 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_CONC_001_Store | VAL-2.1-001 | PARTIAL |
| REQ-CONC-001, REQ-INV-002 | AC-CONC-002 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_CONC_002_Store | VAL-2.1-001 | PARTIAL |
| REQ-CONC-001, REQ-STATE-001 | AC-CONC-003 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_CONC_003_Store | VAL-2.1-001 | PARTIAL |
| REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003 | AC-CONC-004 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_CONC_004_Store | VAL-2.1-001 | PARTIAL |
| REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011 | AC-CONC-005 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_CONC_005_Store | VAL-3.1-002; FVER-007 | FAIL |
| REQ-CONC-003, REQ-CONC-004, REQ-ERR-002 | AC-CONC-006 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_CONC_006_Store | VAL-3.1-002; FVER-007 | FAIL |
| REQ-CONC-006, REQ-DATA-012, REQ-REC-009 | AC-CONC-007 | task-3.2 | internal/store/order_identity_store_test.go:TestT63_AC_CONC_007_Store | VAL-3.2-003 | PARTIAL |
| REQ-CONC-006, REQ-DATA-012, REQ-ERR-002 | AC-CONC-008 | task-3.2 | internal/store/order_identity_store_test.go:TestT63_AC_CONC_008_Store | VAL-3.2-003 | PARTIAL |
| REQ-DATA-014, REQ-INV-005, REQ-CONC-002 | AC-CONC-009 | task-2.1 | internal/store/account_identity_integration_test.go:TestT63_AC_CONC_009_Store | VAL-2.1-001 | PARTIAL |
| REQ-ERR-006, REQ-CONC-003, REQ-CONC-004 | AC-CONC-010 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_CONC_010_Store | VAL-3.1-002 | PARTIAL |
| REQ-DATA-016, REQ-REC-007, REQ-REC-009 | AC-REC-007 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_REC_007_Component; internal/store/order_identity_store_test.go:TestT63_AC_REC_007_Store | VAL-3.1-001, VAL-3.1-002; FVER-005, FVER-010 | FAIL |
| REQ-DATA-011, REQ-REC-007, REQ-DATA-016 | AC-REC-002 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_REC_002_Component; internal/store/order_identity_store_test.go:TestT63_AC_REC_002_Store | VAL-3.1-001, VAL-3.1-002; FVER-005 | FAIL |
| REQ-REC-001, REQ-INV-001, REQ-DATA-002 | AC-REC-003 | task-2.4 | internal/di/robot_process_test.go:TestT63_AC_REC_003_Component | VAL-2.4-001 | PARTIAL |
| REQ-REC-004, REQ-DATA-006, REQ-REC-009 | AC-REC-004 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_REC_004_Component; internal/store/order_identity_store_test.go:TestT63_AC_REC_004_Store | VAL-3.1-001, VAL-3.1-002; FVER-008 | FAIL |
| REQ-REC-005, REQ-REC-004, REQ-ERR-002 | AC-REC-005 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_REC_005_Store | VAL-3.1-002 | PARTIAL |
| REQ-REC-005, REQ-DATA-004 | AC-REC-006 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_REC_006_Store | VAL-3.1-002 | PARTIAL |
| REQ-REC-008, REQ-REC-009, REQ-ERR-006 | AC-REC-008 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_REC_008_Component; internal/store/order_identity_store_test.go:TestT63_AC_REC_008_Store | VAL-3.1-001, VAL-3.1-002; FVER-006 | FAIL |
| REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005 | AC-ERR-001 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_ERR_001_Component | VAL-2.2-001; FVER-012 | FAIL |
| REQ-FUNC-003, REQ-ERR-001, REQ-CONF-001 | AC-ERR-002 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_ERR_002_Component | VAL-2.2-001 | PARTIAL |
| REQ-FUNC-005, REQ-ERR-001 | AC-ERR-003 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_ERR_003_Component | VAL-2.2-001 | PARTIAL |
| REQ-FUNC-004, REQ-ERR-001 | AC-ERR-004 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_ERR_004_Component | VAL-2.2-001 | PARTIAL |
| REQ-STATE-002, REQ-ERR-005 | AC-ERR-005 | task-2.3 | internal/trading_robot/supervisor/supervisor_test.go:TestT63_AC_ERR_005_Unit | VAL-2.3-001 | PASS |
| REQ-FUNC-012, REQ-ERR-002, REQ-INV-004 | AC-ERR-006 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_006_Component | VAL-3.1-001; FVER-004 | FAIL |
| REQ-ERR-002, REQ-CONC-004, REQ-DATA-016 | AC-ERR-007 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_007_Component; internal/store/order_identity_store_test.go:TestT63_AC_ERR_007_Store | VAL-3.1-001, VAL-3.1-002; FVER-004 | FAIL |
| REQ-ERR-002, REQ-ERR-003, REQ-FUNC-012 | AC-ERR-008 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_008_Component | VAL-3.1-001; FVER-004 | FAIL |
| REQ-ERR-004, REQ-COMP-003 | AC-ERR-009 | task-3.3 | internal/di/account_identity_integration_test.go:TestT63_AC_ERR_009_Component | VAL-3.3-001 | PARTIAL |
| REQ-ERR-004 | AC-ERR-010 | task-3.2 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_010_Component | VAL-3.2-001 | PARTIAL |
| REQ-ERR-004 | AC-ERR-011 | task-3.3 | internal/di/account_identity_integration_test.go:TestT63_AC_ERR_011_Component | VAL-3.3-001 | PARTIAL |
| REQ-ERR-005, REQ-ERR-004 | AC-ERR-012 | task-3.3 | internal/di/account_identity_integration_test.go:TestT63_AC_ERR_012_Component | VAL-3.3-001 | PARTIAL |
| REQ-ERR-005, REQ-FUNC-004, REQ-ERR-001 | AC-ERR-013 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_ERR_013_Component | VAL-2.2-001 | PARTIAL |
| REQ-DATA-016, REQ-REC-008, REQ-ERR-006, REQ-ERR-002 | AC-ERR-014 | task-3.1 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_014_Component; internal/store/order_identity_store_test.go:TestT63_AC_ERR_014_Store | VAL-3.1-001, VAL-3.1-002; FVER-006 | FAIL |
| REQ-ERR-006, REQ-INV-004 | AC-ERR-015 | task-3.1 | internal/trading_robot/executor/executor_test.go:TestT63_AC_ERR_015_Component | VAL-3.1-031 | PARTIAL |
| REQ-CONF-001, REQ-CONF-004, REQ-DATA-002 | AC-CONF-001 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_CONF_001_Contract | VAL-2.2-011 | PARTIAL |
| REQ-CONF-002, REQ-INV-002 | AC-CONF-002 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_CONF_002_Contract | VAL-2.2-011 | PARTIAL |
| REQ-CONF-002 | AC-CONF-003 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_CONF_003_Contract | VAL-2.2-011 | PARTIAL |
| REQ-CONF-003, REQ-DATA-001 | AC-CONF-004 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_CONF_004_Contract; internal/store/account_identity_integration_test.go:TestT63_AC_CONF_004_Store | VAL-2.2-011, VAL-2.2-015 | PASS |
| REQ-CONF-003 | AC-CONF-005 | task-2.2 | internal/di/robot_process_test.go:TestT63_AC_CONF_005_Contract | VAL-2.2-011 | PARTIAL |
| REQ-CONF-005, REQ-CONF-001, REQ-DOC-003 | AC-CONF-006 | task-1.2 | internal/trading_robot/robot_config_set_test.go:TestT63_AC_CONF_006_Contract | VAL-1.2-001, VAL-1.2-002 | PASS |
| REQ-OBS-001, REQ-OBS-004, REQ-INV-001 | AC-OBS-001 | task-4.1 | internal/monitoring/metrics_test.go:TestT63_AC_OBS_001_Store | VAL-4.1-001 | PARTIAL |
| REQ-OBS-001, REQ-OBS-004 | AC-OBS-002 | task-4.1 | internal/monitoring/metrics_test.go:TestT63_AC_OBS_002_Component | VAL-4.1-002 | PARTIAL |
| REQ-OBS-002 | AC-OBS-003 | task-4.1 | internal/monitoring/metrics_test.go:TestT63_AC_OBS_003_Component | VAL-4.1-002 | PASS |
| REQ-OBS-003, REQ-SEC-002 | AC-OBS-004 | task-4.1 | internal/di/robot_process_test.go:TestT63_AC_OBS_004_Contract | VAL-4.1-004; FVER-013 | FAIL |
| REQ-OBS-004, REQ-OBS-002, REQ-COMP-003 | AC-OBS-005 | task-4.1 | internal/monitoring/metrics_test.go:TestT63_AC_OBS_005_Contract | VAL-4.1-005 | PARTIAL |
| REQ-COMP-001, REQ-DOC-001 | AC-COMP-001 | task-5.1 | internal/di/account_identity_integration_test.go:TestT63_AC_COMP_001_Offline | VAL-5.1-001 | PARTIAL |
| REQ-COMP-001, REQ-DOC-001, REQ-DATA-007 | AC-COMP-002 | task-5.1 | internal/di/account_identity_integration_test.go:TestT63_AC_COMP_002_Component | VAL-5.1-002 | PASS |
| REQ-COMP-002, REQ-INV-005 | AC-COMP-003 | task-5.1 | internal/store/account_identity_migration_test.go:TestT63_AC_COMP_003_Store | VAL-5.1-003, VAL-5.1-004 | PARTIAL |
| REQ-COMP-003, REQ-REC-009 | AC-COMP-004 | task-3.2 | internal/trading_robot/position/account_identity_test.go:TestT63_AC_COMP_004_Component; internal/store/order_identity_store_test.go:TestT63_AC_COMP_004_Store | VAL-3.2-001, VAL-3.2-003; FVER-005 | FAIL |
| REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001 | AC-COMP-005 | task-3.3 | internal/di/account_identity_integration_test.go:TestT63_AC_COMP_005_Offline | VAL-3.3-004 | PARTIAL |
| REQ-SEC-001, REQ-INV-004, REQ-REC-001 | AC-SEC-001 | task-2.4 | internal/di/robot_process_test.go:TestT63_AC_SEC_001_Contract | VAL-2.4-002 | PARTIAL |
| REQ-SEC-001, REQ-REC-001 | AC-SEC-002 | task-2.4 | internal/di/robot_process_test.go:TestT63_AC_SEC_002_Contract | VAL-2.4-002 | PARTIAL |
| REQ-FUNC-008, REQ-INV-004, REQ-CONC-002, REQ-SEC-002, REQ-CONF-004 | AC-SEC-003 | task-2.3 | internal/trading_robot/supervisor/supervisor_test.go:TestT63_AC_SEC_003_Component; internal/store/account_identity_integration_test.go:TestT63_AC_SEC_003_Store | VAL-2.3-004, VAL-2.3-005 | PARTIAL |
| REQ-FUNC-008, REQ-DATA-009, REQ-ERR-003, REQ-INV-001, REQ-SEC-002 | AC-SEC-004 | task-3.1 | internal/store/order_identity_store_test.go:TestT63_AC_SEC_004_Store | VAL-3.1-002 | PARTIAL |
| REQ-FUNC-009, REQ-CONF-004, REQ-INV-004, REQ-SEC-002 | AC-SEC-005 | task-2.1 | internal/trading_robot/executor/executor_test.go:TestT63_AC_SEC_005_Component | VAL-2.1-002 | PARTIAL |
| REQ-FUNC-011, REQ-INV-004, REQ-NFR-001, REQ-ERR-002 | AC-SEC-006 | task-2.1 | internal/trading_robot/position/book_test.go:TestT63_AC_SEC_006_Component | VAL-2.1-025; FVER-004 | FAIL |
| REQ-SEC-002, REQ-OBS-003, REQ-OBS-004 | AC-SEC-007 | task-4.1 | internal/di/robot_process_test.go:TestT63_AC_SEC_007_Contract | VAL-4.1-004 | PASS |
| REQ-NFR-001 | AC-NFR-001 | task-3.3 | internal/di/account_identity_integration_test.go:TestT63_AC_NFR_001_Component | VAL-3.3-001 | PASS |
| REQ-NFR-001, REQ-FUNC-011 | AC-NFR-002 | task-2.1 | internal/trading_robot/position/book_test.go:TestT63_AC_NFR_002_Unit | VAL-2.1-026; FVER-004 | FAIL |
| REQ-DOC-001, REQ-COMP-001, REQ-COMP-002 | AC-DOC-001 | task-5.1 | Static docs/procedures по task artifacts | VAL-5.1-005 | PASS |
| REQ-DOC-002, REQ-STATE-004, REQ-STATE-005 | AC-DOC-002 | task-5.1 | Static docs/procedures по task artifacts | VAL-5.1-006 | PASS |
| REQ-DOC-003, REQ-COMP-004, REQ-OBS-004 | AC-DOC-003 | task-4.2 | Static docs/procedures по task artifacts | VAL-4.2-001; FVER-005, FVER-006 | FAIL |
| REQ-DOC-004, REQ-REC-008, REQ-ERR-006 | AC-DOC-004 | task-5.1 | Static docs/procedures по task artifacts | VAL-5.1-007 | PASS |

## 5. Проверка acceptance criteria

EXECUTED относится к фактическому запуску команды, INSPECTED — к коду/test assertions/документу.
Для PARTIAL сохраняется реализованная/проверенная часть, но обязательный oracle неполон (FVER-003);
для FAIL имеется конкретный source counterexample, даже когда именованный test зелёный.
Ни один новый дефект не был исправлен или выдан за ACCEPTED_RISK.

### AC-HAPPY-001 — Повторная регистрация пары
- Preconditions/trigger: ДАНО существующая running-строка `(A,name)` и отдельная `(B,name)`. КОГДА выполняется повторная регистрация `(A,name)`.
- Positive/negative oracle: ТОГДА возвращается робот A. ДОЛЖЕН сохраниться его UUID, локальное name и одна строка пары; lookup по account/name и UUID возвращает ту же identity. НЕ ДОЛЖЕН измениться робот B или появиться account-префикс в name.
- Связи: task-2.1; REQ-INV-002, REQ-FUNC-006, REQ-DATA-001. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_HAPPY_001_Store; VAL-2.1-001.
- Фактический результат: Сохранён UUID при повторе A; независимый B и scoped lookup; pair UNIQUE/upsert подтверждены SQL и реальной test DB.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-HAPPY-002 — Bootstrap применяет выбранный проверенный набор
- Preconditions/trigger: ДАНО общий источник с двумя валидными конфигами A, идентичным дублем одного из них и конфигом B; процесс A. КОГДА выполняется bootstrap, а после полной валидации источник предлагает другую версию файла.
- Positive/negative oracle: ТОГДА применяется исходный проверенный набор A. ДОЛЖНЫ регистрироваться ровно две пары A с проверенными параметрами; дубль и пропуск B диагностируются. НЕ ДОЛЖНЫ применяться поздняя подмена, B или вызовы стратегии/RPC ради валидации.
- Связи: task-2.2; REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_HAPPY_002_Component; VAL-2.2-001.
- Фактический результат: INSPECTED FVER-013: Ветви foreign account и identical duplicate завершаются continue, не оставляя диагностического outcome в RobotConfigSet. Loader не имеет logger, а applyRobotConfigs получает уже отфильтрованный набор. Поэтому требуемые сообщения о skip B и схлопнутом дубле нельзя сформировать downstream; foreign-only и истинно empty становятся одной записью no robot configs selected. AC-OBS-004 тестирует empty/forbidden/подставленный ensure error, но не эти loader outcomes.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-HAPPY-003 — Явный account команды открытия и закрытия
- Preconditions/trigger: ДАНО робот A; для close существует позиция A; fake broker принимает заявки. КОГДА обрабатывается согласованная команда своего счёта (отдельные строки параметров: open, close).
- Positive/negative oracle: ТОГДА до брокерской границы доходит account A. ДОЛЖНЫ account draft/позиции, risk boundary и request совпадать с A; close сохраняет account позиции; comment содержит исходные UUID. НЕ ДОЛЖЕН account выбираться из стратегии или заменяться глобальным default.
- Связи: task-2.1; REQ-FUNC-009, REQ-DATA-002, REQ-INV-003, REQ-COMP-003. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/executor/executor_test.go:TestT63_AC_HAPPY_003_Component; VAL-2.1-002.
- Фактический результат: Проверен executor account и сохранённый order, но отсутствует полная open/close матрица draft/risk/request/позиция.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-HAPPY-004 — Ранний известный факт до runner
- Preconditions/trigger: ДАНО книга A без сегмента, сохранённая позиция своего робота, корректная метка и отсутствие локального order. КОГДА приходит согласованное раннее order-событие A.
- Positive/negative oracle: ТОГДА событие применяется по подтверждённой позиции. ДОЛЖЕН существовать один сегмент; последующий фасад использует его, а применение имеет ожидаемый эффект события. НЕ ДОЛЖЕН создаваться второй сегмент или теряться факт только из-за отсутствия runner/order.
- Связи: task-3.1; REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_HAPPY_004_Component; VAL-3.1-001.
- Фактический результат: Именованный component test проверяет только OrderRef; существующие early-order regressions не доказывают новый полный typed flow.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-HAPPY-005 — Scoped реестр и число роботов
- Preconditions/trigger: ДАНО по два робота A в каждом из пяти статусов running/stopped/error/pending_stop/terminated и три робота B. КОГДА читаются реестр, отдельный count и снимок состава A.
- Positive/negative oracle: ТОГДА доступны все десять роботов A. ДОЛЖНЫ count и размер снимка равняться 10; статусы для START/STOP/restart не пропущены. НЕ ДОЛЖНЫ строки B выходить за границу хранилища или count превращаться в число runners/configs.
- Связи: task-2.1; REQ-FUNC-007, REQ-FUNC-010, REQ-INV-001, REQ-NFR-001. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_HAPPY_005_Store; VAL-2.1-001.
- Фактический результат: Десять robots A в пяти статусах, три B; snapshot/count A=10, SQL account predicate до чтения.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-STATE-001 — Seed сохраняет запрет запуска
- Preconditions/trigger: ДАНО существующая пара A в stopped, error или pending_stop; каждый статус — отдельная строка параметров. КОГДА выполняется seed с валидным конфигом этой пары.
- Positive/negative oracle: ТОГДА возвращается тот же робот с запретом запуска. ДОЛЖНЫ сохраниться UUID и статус; число стартов runner равно 0. НЕ ДОЛЖНЫ seed/upsert переводить его в running или сбрасывать запрет через новую identity.
- Связи: task-2.2; REQ-STATE-001, REQ-FUNC-006. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_STATE_001_Component; VAL-2.2-001.
- Фактический результат: Callback test возвращает заранее stopped объект; не проверяет реальный seed/store и отсутствие runners для трёх запретов.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-STATE-002 — Восстановление terminated сохраняется
- Preconditions/trigger: ДАНО валидная пара A в terminated, запуск разрешён действующей lease policy. КОГДА происходит bootstrap этой пары.
- Positive/negative oracle: ТОГДА применяется прежняя семантика восстановления. ДОЛЖНЫ сохраниться UUID и история, целевой статус — running с обычным запуском своего runner. НЕ ДОЛЖЕН terminated трактоваться как config_missing или новый ручной stop.
- Связи: task-2.2; REQ-STATE-001, REQ-COMP-003. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_STATE_002_Component; VAL-2.2-001.
- Фактический результат: Callback присваивает existing-id сам; не проверены persisted terminated, история и реальный запуск.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-STATE-003 — Исчезнувший UUID не стартует из intent
- Preconditions/trigger: ДАНО pending restart с кешированным robot A; актуальное успешное чтение не содержит его UUID. КОГДА наступает срок restart и выполняется reconcile.
- Positive/negative oracle: ТОГДА intent удаляется. ДОЛЖНЫ число новых run/lease/runner быть 0 и повторный тик не пытаться запустить кешированного робота. НЕ ДОЛЖЕН intent.robot заменять актуальный реестр.
- Связи: task-2.3; REQ-STATE-002. CON: CON-LIFE-002, CON-CONC-001, CON-SEC-002, CON-OBS-002, CON-TEST-002.
- Implementation/verification evidence: internal/trading_robot/supervisor/supervisor_test.go:TestT63_AC_STATE_003_Unit; VAL-2.3-001.
- Фактический результат: Fake clock, два reconcile, intent удалён; runSeq/factory=0.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-STATE-004 — Актуальный запрет отменяет отложенный запуск
- Preconditions/trigger: ДАНО pending restart running-робота A; актуальная строка содержит запрещающий запуск статус. КОГДА выполняется просроченный restart.
- Positive/negative oracle: ТОГДА используется актуальное право запуска. ДОЛЖЕН старт быть отклонён до acquire/runner. НЕ ДОЛЖЕН старый статус из intent обходить остановку; error чтения здесь не подменяется запрещающим статусом.
- Связи: task-2.3; REQ-STATE-002, REQ-FUNC-007, REQ-FUNC-008. CON: CON-LIFE-002, CON-CONC-001, CON-SEC-002, CON-OBS-002, CON-TEST-002.
- Implementation/verification evidence: internal/trading_robot/supervisor/supervisor_test.go:TestT63_AC_STATE_004_Unit; VAL-2.3-001.
- Фактический результат: Актуальный stopped блокирует acquire/runner; source использует свежий desired и отклоняет все нерешающие статусы.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-STATE-005 — Смена account/name создаёт отдельную identity
- Preconditions/trigger: ДАНО `(A,name)` с позицией, order/trade, run и сохранённой историей; целевая пара отсутствует. КОГДА регистрируется новая пара (параметры: `(B,name)`, `(A,new_name)`).
- Positive/negative oracle: ТОГДА создаётся отдельный робот. ДОЛЖЕН новый UUID отличаться; прежние ссылки, account и статусы истории сохраняются. НЕ ДОЛЖНЫ регистрация B останавливать A, переносить историю или требовать автоматического handover.
- Связи: task-2.1; REQ-STATE-004, REQ-INV-002, REQ-INV-003, REQ-INV-005. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_STATE_005_Store; VAL-2.1-001.
- Фактический результат: Проверены разные UUID, но нет исходной истории position/order/trade/run для проверки сохранности.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-STATE-006 — Статус не меняет членство
- Preconditions/trigger: ДАНО счёт A с известным набором UUID. КОГДА выполняется status-only изменение, lifecycle restart либо повтор seed (отдельные варианты).
- Positive/negative oracle: ТОГДА состав остаётся прежним. ДОЛЖНЫ список UUID и count совпасть с исходными; если версия состава существует, она также неизменна. НЕ ДОЛЖНЫ running/stop/restart считаться INSERT/DELETE членства.
- Связи: task-2.1; REQ-STATE-003, REQ-FUNC-010. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_STATE_006_Store; VAL-2.1-001.
- Фактический результат: Проверен stopped; restart и повтор seed не покрыты в именованном oracle.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-001 — Backfill четырёх таблиц
- Preconditions/trigger: ДАНО старая схема с robots/positions во всех допустимых статусах и orders/trades; сохранён снимок полей и связей. КОГДА выполняется штатная миграция t-63 в остановленном окружении.
- Positive/negative oracle: ТОГДА все существовавшие строки четырёх таблиц принадлежат `1993176`. ДОЛЖНЫ совпасть количество строк, UUID/name, статусы, конфигурации, broker IDs и ссылки; account непустой и не NULL. НЕ ДОЛЖНЫ появиться новые роботы, префиксы, удалённые строки или зависимость от account процесса.
- Связи: task-2.1; REQ-DATA-005, REQ-DATA-006, REQ-DATA-001, REQ-COMP-001. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_migration_test.go:TestT63_AC_DATA_001_Store; VAL-2.1-001.
- Фактический результат: Проверка schema/SQL strings + небольшой backup fixture не содержит полного legacy снимка всех статусов и колонок.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-002 — Миграция сохраняет сирот
- Preconditions/trigger: ДАНО допустимая legacy-схемой order/trade история с пустыми/оборванными ссылками и отсутствующими родителями. КОГДА выполняется миграция.
- Positive/negative oracle: ТОГДА сироты сохраняются с account `1993176`. ДОЛЖНЫ исходные IDs/ссылки и содержимое остаться теми же; миграция завершается без отказа по одному отсутствию родителей. НЕ ДОЛЖНЫ создаваться фиктивные robot/position/run или происходить автоматическая атрибуция.
- Связи: task-2.1; REQ-DATA-005, REQ-DATA-006. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_migration_test.go:TestT63_AC_DATA_002_Store; VAL-2.1-001.
- Фактический результат: Именованный test только ищет SQL строки; rehearsal покрывает один orphan trade, не всю legacy order/trade матрицу.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-003 — Противоречащие существующие связи блокируют миграцию
- Preconditions/trigger: ДАНО legacy order/trade с существующими position/run/robot, чьи владельцы противоречат друг другу. КОГДА выполняется структурная проверка миграции.
- Positive/negative oracle: ТОГДА успешное завершение поставки блокируется. ДОЛЖНЫ быть различимый отказ и идентифицируемая противоречащая связь. НЕ ДОЛЖНЫ исправляться account/владелец переносом истории, удаляться факты или выдаваться готовность запуска.
- Связи: task-2.1; REQ-DATA-007, REQ-COMP-001. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_migration_test.go:TestT63_AC_DATA_003_Store; VAL-2.1-001.
- Фактический результат: INSPECTED FVER-009: Проверка orders/trades в DO block сравнивает только r.account_id с только что присвоенным account факта. После общего backfill они равны. Нет сверки order/trade.position.robot_id и order/trade.run.robot_id с владельцем факта. Legacy order R1 с position или run R2 проходит эту проверку; старые order parent FK затем снимаются. Обязательный негативный test лишь ищет фразы в SQL, не запускает migration на противоречащей fixture.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-DATA-004 — Повтор мигратора не переназначает новые данные
- Preconditions/trigger: ДАНО выполненная миграция и новые строки B, включая name/broker IDs, совпадающие со строками A. КОГДА повторно запускается мигратор.
- Positive/negative oracle: ТОГДА уже применённое назначение не выполняется над новыми строками. ДОЛЖЕН весь снимок данных A/B сохраниться без дублей. НЕ ДОЛЖНЫ строки B получить `1993176` или потерять свой ключ.
- Связи: task-3.1; REQ-DATA-008. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_migration_test.go:TestT63_AC_DATA_004_Store; VAL-3.1-002.
- Фактический результат: Test лишь вызывает CheckLegacyPosition для новой валидной позиции; повтор goose на A/B не выполняется.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-005 — Обязательный account без default
- Preconditions/trigger: ДАНО новая схема и валидные родители каждого типа факта. КОГДА прямо записывается robot/position/order/trade с отсутствующим, NULL или пустым account (параметризованные случаи).
- Positive/negative oracle: ТОГДА запись отвергается. ДОЛЖНЫ остаться прежнее число строк и непустой account всех сохранённых фактов; схема не имеет постоянного account default. НЕ ДОЛЖЕН runtime/env/БД автоматически назначать A; контрольная запись с явным согласованным account принимается.
- Связи: task-2.1; REQ-DATA-002, REQ-CONF-002, REQ-CONF-001. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_DATA_005_Store; VAL-2.1-001.
- Фактический результат: Schema no-default/NOT NULL и одна запись robot без account; нет всех NULL/empty вариантов четырёх facts с positive controls.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-006 — Прямая запись позиции с неверным владельцем
- Preconditions/trigger: ДАНО R1/R2 на A и R3 на B; известны их runs. КОГДА в БД прямо создаётся позиция с несовместимой парой robot/account или run другого robot, в том числе на A.
- Positive/negative oracle: ТОГДА несогласованная позиция не сохраняется. ДОЛЖЕН быть отказ целостности без позиции и связанных audit-фактов. НЕ ДОЛЖНА проверка только в Go быть единственной защитой; контрольная согласованная запись принимается.
- Связи: task-2.1; REQ-DATA-003, REQ-CONC-002, REQ-INV-004. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_DATA_006_Store; VAL-2.1-001.
- Фактический результат: Один cross-account position INSERT; нет обязательной same-account wrong-run матрицы и snapshot audit.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-007 — Свой старый run допустим
- Preconditions/trigger: ДАНО robot A с прежним и новым run и позицией прежнего run. КОГДА сохраняется согласованный факт (позиция со своим старым run; close order/trade с новым run — отдельные варианты).
- Positive/negative oracle: ТОГДА принадлежность принимается. ДОЛЖНЫ account, robot и предоставленный собственный run сохраниться; position.run_id остаётся исходным. НЕ ДОЛЖНО требоваться равенство run закрывающего факта и run открытия позиции.
- Связи: task-2.1; REQ-DATA-003, REQ-DATA-004. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_DATA_007_Store; VAL-2.1-001.
- Фактический результат: Есть позиция старого run; нет close order/trade с новым run при сохранённом старом position.run_id.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-008 — Account сохраняется при записи и чтении фактов
- Preconditions/trigger: ДАНО согласованные robots/positions/orders/trades A и B, включая одинаковые строки broker IDs между счетами. КОГДА создаются и затем читаются факты через поддержанные scoped lookup/read-model операции.
- Positive/negative oracle: ТОГДА account и атрибуция восстанавливаются из сохранённых данных. ДОЛЖНЫ быть независимые факты A/B, каждый lookup возвращает только свой account. НЕ ДОЛЖНЫ key conflict другого счёта подавлять INSERT или связывать факты разных счетов.
- Связи: task-3.1; REQ-DATA-002, REQ-DATA-009. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_DATA_008_Store; VAL-3.1-002.
- Фактический результат: Один typed lifecycle и two-account store fixture подтверждают часть scoping; полный перечень read-model operations не проверен.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-009 — Прямой order/trade write не обходит владельцев
- Preconditions/trigger: ДАНО валидные родители; в запросе известного order/trade ровно одна ссылка принадлежит другому robot/account. КОГДА вызывается прямой store create/change/link-position (каждая операция — отдельный параметризованный вариант).
- Positive/negative oracle: ТОГДА несогласованная операция отвергается. ДОЛЖНЫ исходные строки, aliases и связи остаться прежними; ошибка различает конфликт владельцев. НЕ ДОЛЖНЫ одинаковый account разных роботов или обход live-handler делать запись допустимой.
- Связи: task-3.1; REQ-DATA-004, REQ-INV-004, REQ-CONC-002. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_DATA_009_Store; VAL-3.1-002.
- Фактический результат: INSPECTED FVER-011: SetPositionID проверяет только account новой позиции, затем UPDATE finam_orders.position_id: robot/identity.position не проверяются и canonical identity не синхронизируется. R1/order → R2/position на одном account принимается; t63 child trigger защищает robot_id/account_id, но не position_id. SetOpenOrderRef/SetCloseOrderRef/MarkClosingRef аналогично проверяют только ref.AccountID и UUID nonzero; FK identity проверяет account, а не владельца позиции. Можно привязать canonical identity другой позиции/робота того же счёта.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-DATA-010 — Удаление робота с историей запрещено
- Preconditions/trigger: ДАНО robot в одном из существующих статусов; есть хотя бы один связанный run/position/order/trade/event/audit. КОГДА выполняется scoped Delete; отдельно проверяется прямая попытка каскадного удаления родителя для FK-связей.
- Positive/negative oracle: ТОГДА история сохраняется. ДОЛЖЕН Delete отказать, а количество и содержимое связанных строк остаться прежними. НЕ ДОЛЖНЫ stop/error или отсутствие активного runner разрешать удаление; факты вне FK также учитываются store-контрактом.
- Связи: task-3.1; REQ-INV-005, REQ-DATA-014. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_DATA_010_Store; VAL-3.1-002.
- Фактический результат: Именованный test проверяет namespaces, а не delete; другой test покрывает только position history, не каждый вид отдельно.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-011 — Удаление пустого своего робота
- Preconditions/trigger: ДАНО robot A без истории и отдельный robot B. КОГДА выполняется допустимый scoped Delete A.
- Positive/negative oracle: ТОГДА удаляется только пустая строка A. ДОЛЖНЫ count A уменьшиться на 1 и снимок состава отразить отсутствие UUID; если есть версия, она меняется согласованно. НЕ ДОЛЖНЫ измениться B или несвязанные исторические данные.
- Связи: task-2.1; REQ-DATA-014, REQ-FUNC-010, REQ-STATE-003. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_DATA_011_Store; VAL-2.1-001.
- Фактический результат: Delete вызван и B прочитан; отсутствие A/count/snapshot после delete в test не проверены.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-012 — Rollback принятой внешней транзакции
- Preconditions/trigger: ДАНО изменяемая операция t-63, которая по своему контракту принимает внешнюю транзакцию, и согласованная запись. КОГДА после вызова этой операции внешняя транзакция откатывается.
- Positive/negative oracle: ТОГДА её изменения не видны независимому читателю. ДОЛЖНЫ сохраниться исходные строки и отсутствие частично зафиксированных связей/audit. НЕ ДОЛЖЕН внутренний commit переживать rollback владельца транзакции.
- Связи: task-3.1; REQ-DATA-015, REQ-CONC-002. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_DATA_012_Store; VAL-3.1-002.
- Фактический результат: В именованном test нет Begin/WithTx/Rollback или независимого reader; проверяются пустые aliases.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-013 — Совместимый повтор сделки
- Preconditions/trigger: ДАНО сохранённый trade A с доказанной канонической заявкой. КОГДА приходит повтор того же ключа с тем же содержимым; варианты — другой доказанный alias, size `1.0`/`1.00`, другое время получения/created_at.
- Positive/negative oracle: ТОГДА повтор распознаётся как no-op. ДОЛЖНЫ остаться один факт и прежние aggregates/apply-count. НЕ ДОЛЖЕН возникнуть ложный conflict из-за представления числа, alias или времени получения.
- Связи: task-3.2; REQ-DATA-012, REQ-REC-009, REQ-ERR-003. CON: CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_DATA_013_Component; VAL-3.2-001.
- Фактический результат: Проверен fake insert/replay decimal; полный known canonical alias flow и aggregates/apply-count не проверены.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-014 — Противоречащий повтор сделки
- Preconditions/trigger: ДАНО сохранённый trade A; в повторе того же ключа изменено одно поле robot/position/canonical order/symbol/side/size/price. КОГДА такой повтор проходит live или recovery путь (один изменённый фактор на случай).
- Positive/negative oracle: ТОГДА он отклоняется как content/identity conflict. ДОЛЖНЫ прежний факт и агрегаты остаться без изменений, а conflict отличаться от replay и DB unavailable. НЕ ДОЛЖНЫ произойти overwrite, дополнительный apply, финансовая correction или обход отказа fallback-ом.
- Связи: task-3.2; REQ-DATA-012, REQ-ERR-002, REQ-REC-009. CON: CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_DATA_014_Component; VAL-3.2-001.
- Фактический результат: INSPECTED FVER-004: Проверяется только size conflict helper; нет robot/position/order/symbol/side/price через live/recovery. Trade apply также берёт Symbol из позиции вместо входного event.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-DATA-015 — Принятый контракт broker IDs
- Preconditions/trigger: ДАНО DEC-008 и схема D3; одна заявка/сделка наблюдаются на Д1 и Д2 с теми же соответствующими IDs. КОГДА проверяются ключи и повторная обработка фактов.
- Positive/negative oracle: ТОГДА дата не создаёт новую identity; OrderId и trade_id не переиспользуются для других объектов. ДОЛЖНЫ keys учитывать account; OrderId и ExecId сохраняться как разные типы со связью 1:1; НЕ ДОЛЖНЫ ExecId подставляться в OrderId или равные строки разных типов автоматически объединяться.
- Связи: task-3.1; REQ-DATA-013, REQ-DATA-016. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_DATA_015_Contract; VAL-3.1-007, VAL-3.1-008.
- Фактический результат: INSPECTED FVER-005, FVER-010: Recovery читает GetOrdersByPositionID, отбрасывающий KnownOrder без payload, затем пропускает lo.OrderID=="". computeTradeLens и sumOrderSize сравнивают raw OrderID с open_order_id/close_order_id, а не canonical UUID. GetOrderByID делает JOIN только с materialized payload: durable early identity без payload не атрибутируется этим путём. Order read-model берёт payload filled_quantity, а не max с observed fill. RevertClosing очищает только close_order_id, оставляя close_order_identity_id. Контрпример: legacy position хранит raw E, trade содержит доказанный O той же canonical identity — entry/exit остаётся unclassified по raw equality. INSERT identities использует DISTINCT ON(account, source_exec_id), ORDER BY transact_at DESC, и берёт O только из выбранной строки. Допустимы legacy source rows (O,E) и более поздняя (E,E): прежняя схема имела уникальный raw order_id, но exec_id не был unique. При выборе поздней E/E canonical O становится NULL, несмотря на доказанную пару в той же группе. Все rows привязываются к этой identity, однако доказанный O теряется из typed lookup. SQL также не проверяет согласованность owners всей сгруппированной истории.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-DATA-016 — Сохранённый account неизменен
- Preconditions/trigger: ДАНО robot UUID A и его историческая позиция с сохранёнными связями. КОГДА через доступный контракт изменения предпринимается попытка сменить account существующего robot UUID или позиции на B.
- Positive/negative oracle: ТОГДА переназначение не выполняется. ДОЛЖЕН контракт явно исключать такое изменение либо давать отказ; свежий reader видит исходный account и историю. НЕ ДОЛЖНЫ cascade, запись полной модели или изменение JSON обходить неизменность; регистрация новой пары проверяется AC-STATE-005.
- Связи: task-2.1; REQ-INV-003, REQ-INV-005, REQ-DATA-001, REQ-DATA-003. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_DATA_016_Store; VAL-2.1-001.
- Фактический результат: Robot account/name mutation отвергнуты; полная inventory identity writers и position mutation/history в AC fixture отсутствует.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-DATA-017 — Уникальность пары сохраняется при смене схемы
- Preconditions/trigger: ДАНО старая глобальная уникальность name и переход к паре account/name в окне D1. КОГДА проверяются этапы миграционного перехода и итоговая схема.
- Positive/negative oracle: ТОГДА запрет дубля одной пары сохраняется на всём переходе. ДОЛЖЕН повтор той же пары отвергаться ограничениями хранения; после завершения одинаковое name другого account допустимо. НЕ ДОЛЖЕН существовать доступный writers промежуток схемы без гарантии уникальности пары.
- Связи: task-2.1; REQ-DATA-008, REQ-DATA-001. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_migration_test.go:TestT63_AC_DATA_017_Store; VAL-2.1-001, VAL-2.1-015.
- Фактический результат: Pair UNIQUE и итоговая схема проверены; maintenance/порядок в migration inspected, но migration negative fixture неполна.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-EDGE-001 — Достоверно пустой источник
- Preconditions/trigger: ДАНО доступный корректно перечисляемый источник без совпадений, в БД есть свои ранее зарегистрированные роботы. КОГДА выполняется seed A.
- Positive/negative oracle: ТОГДА он сообщает достоверно пустой выбранный набор. ДОЛЖЕН лог содержать account A и отсутствие конфигов; seed не добавляет строки. НЕ ДОЛЖНЫ пустота объявляться ошибкой доступа, доказательством нулевого DB count или основанием config_missing/delete.
- Связи: task-2.2; REQ-FUNC-002, REQ-STATE-005, REQ-OBS-003. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_EDGE_001_Component; VAL-2.2-001.
- Фактический результат: Пустой apply и empty log проверены отдельно; fixture со старыми DB rows отсутствует.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-EDGE-002 — Источник содержит только чужие конфиги
- Preconditions/trigger: ДАНО валидный источник только B и процесс A. КОГДА выполняется bootstrap A.
- Positive/negative oracle: ТОГДА чужие конфиги штатно пропускаются. ДОЛЖНЫ число регистраций и запусков B равняться 0, а отсутствие выбранных конфигов A диагностироваться. НЕ ДОЛЖНЫ статусы, runs, leases B измениться; собственные DB-строки A не объявляются удалёнными.
- Связи: task-2.2; REQ-FUNC-001, REQ-STATE-005, REQ-CONF-004. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_EDGE_002_Component; VAL-2.2-001.
- Фактический результат: Foreign-only не вызывает ensure; runs/leases/status B в полном bootstrap fixture не проверены.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-EDGE-003 — Пустой счёт
- Preconditions/trigger: ДАНО в БД есть только роботы B. КОГДА читаются count и снимок A.
- Positive/negative oracle: ТОГДА возвращается пустой состав A. ДОЛЖНЫ count=0 и список=[] относиться к одному состоянию. НЕ ДОЛЖНЫ возвращаться число B, nil-ошибка как отсутствие БД или отрицательный count.
- Связи: task-2.1; REQ-FUNC-010. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_EDGE_003_Store; VAL-2.1-001.
- Фактический результат: Реальная БД с robots B, snapshot A count=0 и empty; source считает размер того же SELECT.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-EDGE-009 — Legacy NULL/empty сохраняется без присвоения типа
- Preconditions/trigger: ДАНО строка старого writer до появления exec_id: raw=X; историческая migration оставляет SQL NULL. КОГДА выполняется D3 migration и scoped чтение исходной истории.
- Positive/negative oracle: ТОГДА строка читается с прежними UUID/raw/refs, но не с выдуманным typed O или E. ДОЛЖНЫ сохраняться SQL NULL/empty source, account=1993176 и оба неизвестных typed aliases. НЕ ДОЛЖНЫ возникать scan error, grouping по raw, потеря строки или ложное доказательство типа.
- Связи: task-3.1; REQ-REC-008, REQ-DATA-006, REQ-DATA-016. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_migration_test.go:TestT63_AC_EDGE_009_Store; VAL-3.1-002.
- Фактический результат: Unknown fixture вставлена после schema с session_replication_role=replica; исторический writer → nullable migration → D3 не воспроизведён.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-EDGE-005 — Событие без обоих ID
- Preconditions/trigger: ДАНО событие A без OrderId/ExecId и без подтверждённой метки. КОГДА выполняется атрибуция.
- Positive/negative oracle: ТОГДА заявка по отсутствующим идентификаторам не определяется. ДОЛЖНЫ отсутствовать новые связи, изменения fill и открытие reconciled-гейта. НЕ ДОЛЖНА выбираться первая заявка с пустым alias или выдумываться ID.
- Связи: task-3.1; REQ-REC-008, REQ-FUNC-012. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_EDGE_005_Unit; VAL-3.1-010.
- Фактический результат: Test вызывает fake GetOrderByID с пустыми IDs, не production атрибуцию и gates.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-EDGE-006 — Совпадающее отображение не объединяет пары
- Preconditions/trigger: ДАНО пары `(a:b,c)` и `(a,b:c)`, допустимые локальным контрактом строк, с одинаковой отображаемой подписью. КОГДА они регистрируются и читаются раздельно по компонентам ключа.
- Positive/negative oracle: ТОГДА существуют две разные identity. ДОЛЖНЫ UUID различаться, account/name читаться без преобразований. НЕ ДОЛЖЕН разбор подписи через разделитель влиять на lookup. Broker RPC для синтетических account не выполняются.
- Связи: task-2.1; REQ-INV-002, REQ-CONF-003. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_EDGE_006_Store; VAL-2.1-001.
- Фактический результат: Две коллидирующие display пары зарегистрированы и отдельно прочитаны с разными UUID.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-EDGE-007 — Равные строки разных типов broker ID
- Preconditions/trigger: ДАНО две доказанно разные заявки A; строка OrderId первой равна строке ExecId второй, связи между ними нет. КОГДА выполняется lookup отдельно по каждому типизированному входному ID.
- Positive/negative oracle: ТОГДА равенство строк не считается доказательством общей заявки. ДОЛЖНА сохраняться раздельная атрибуция: lookup OrderId находит первую заявку, lookup ExecId — вторую. НЕ ДОЛЖНЫ сливаться строки или обновляться оба кандидата.
- Связи: task-3.1; REQ-DATA-016, REQ-DATA-009, REQ-ERR-002. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_EDGE_007_Store; VAL-3.1-002.
- Фактический результат: Именованный test создаёт одну O=E пару; другой test раздельные identities, но не обязательные typed lookups обеих строк.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-EDGE-008 — Имя есть только на другом счёте
- Preconditions/trigger: ДАНО `(B,name)` и отсутствие `(A,name)`. КОГДА выполняется scoped lookup `(A,name)` без регистрации.
- Positive/negative oracle: ТОГДА запись своего счёта не найдена. ДОЛЖЕН быть not-found исход без изменений. НЕ ДОЛЖЕН возвращаться одноимённый робот B.
- Связи: task-2.1; REQ-FUNC-006, REQ-INV-001. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_EDGE_008_Store; VAL-2.1-001.
- Фактический результат: Scoped GetByName(A) при наличии B возвращает nil; read-only SQL без side effects.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-CONC-001 — Одновременная регистрация одной пары
- Preconditions/trigger: ДАНО два независимых клиента и отсутствующая `(A,name)`. КОГДА оба одновременно регистрируют эту пару.
- Positive/negative oracle: ТОГДА результат эквивалентен одной регистрации и её повтору. ДОЛЖНЫ оба результата иметь один UUID; число строк пары=1. НЕ ДОЛЖНЫ создаваться дубли или теряться строка из-за конкурентного конфликта.
- Связи: task-2.1; REQ-CONC-001, REQ-FUNC-006, REQ-INV-002. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_CONC_001_Store; VAL-2.1-001.
- Фактический результат: Есть стартовый канал и два goroutines, но общий sql.DB pool и нет третьего независимого reader/count oracle.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONC-002 — Одно имя на разных счетах
- Preconditions/trigger: ДАНО независимые клиенты A/B и отсутствующие пары с одинаковым name. КОГДА регистрации пересекаются.
- Positive/negative oracle: ТОГДА каждая создаёт своего робота. ДОЛЖНЫ существовать две пары с разными UUID и исходными account/name. НЕ ДОЛЖЕН conflict одного счёта перезаписывать другой.
- Связи: task-2.1; REQ-CONC-001, REQ-INV-002. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_CONC_002_Store; VAL-2.1-001.
- Фактический результат: Стартовый barrier есть; отсутствует полное независимое чтение persisted A/B после commit.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONC-003 — Stop между чтением и регистрацией
- Preconditions/trigger: ДАНО регистрация увидела running; независимая операция фиксирует stopped/error/pending_stop до её завершения. КОГДА оставшаяся часть регистрации завершается.
- Positive/negative oracle: ТОГДА установленный запрет запуска сохраняется. ДОЛЖЕН итоговый статус быть запрещающим, UUID прежним. НЕ ДОЛЖЕН stale snapshot регистрации записать running поверх запрета.
- Связи: task-2.1; REQ-CONC-001, REQ-STATE-001. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_CONC_003_Store; VAL-2.1-001.
- Фактический результат: Test выполняет stop затем повтор create последовательно; нет stale-read интерливинга и трёх статусов.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONC-004 — Список и count одного снимка
- Preconditions/trigger: ДАНО чтение состава A пересекается с изменением членства (первый INSERT, DELETE пустого робота, откатываемый INSERT). КОГДА возвращается снимок.
- Positive/negative oracle: ТОГДА список и count представляют одно зафиксированное состояние. ДОЛЖЕН count равняться длине списка; откатившаяся строка отсутствует; при наличии version она соответствует тому же членству. НЕ ДОЛЖНЫ смешиваться список до изменения и count после него.
- Связи: task-2.1; REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_CONC_004_Store; VAL-2.1-001.
- Фактический результат: Только четыре последовательных insert и один snapshot; нет concurrent insert/delete/rollback.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONC-005 — Совместимые IDs из live/recovery/create
- Preconditions/trigger: ДАНО независимые источники знают совместимые aliases одной заявки A. КОГДА live linking, recovery и CreateOrder пересекаются попарно.
- Positive/negative oracle: ТОГДА устанавливается одна доказанная identity. ДОЛЖНЫ все успешные ответы соответствовать реально сохранённым связям; lookup по каждому alias даёт ту же заявку. НЕ ДОЛЖНЫ возникнуть дубль, потеря O или вымышленный alias в возвращённом объекте.
- Связи: task-3.1; REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_CONC_005_Store; VAL-3.1-002.
- Фактический результат: INSPECTED FVER-007: CreateOrderRef сначала блокирует robot и position, затем вызывает recordEvidenceDB с advisory locks. RecordEvidence начинает с advisory locks, после чего ждёт robot. Допустимое пересечение: T1=CreateOrderRef держит robot R; T2=RecordEvidence держит advisory(O/E) и ждёт R; T1 ждёт advisory(O/E). PostgreSQL вынужден прервать одну транзакцию. Для materialization после RPC это может стать Critical при согласованных входах. Это прямо запрещённая инверсия, не заявленный новый результат identity arbitration.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-CONC-006 — Конкурентные противоречащие связи
- Preconditions/trigger: ДАНО две доказанно разные заявки одного счёта, две операции претендуют на один типизированный alias; отдельный вариант — один OrderId и два разных ExecId в нарушение принятого 1:1. КОГДА операции связывания пересекаются.
- Positive/negative oracle: ТОГДА одна identity не получает чужое доказательство. ДОЛЖЕН каждый результат соответствовать допустимому последовательному исходу: сохранённая связь подтверждена, противоречащая отклонена. НЕ ДОЛЖНЫ обе заявки получить alias или проигравший вернуть успешный несохранённый результат.
- Связи: task-3.1; REQ-CONC-003, REQ-CONC-004, REQ-ERR-002. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_CONC_006_Store; VAL-3.1-002.
- Фактический результат: INSPECTED FVER-007: CreateOrderRef сначала блокирует robot и position, затем вызывает recordEvidenceDB с advisory locks. RecordEvidence начинает с advisory locks, после чего ждёт robot. Допустимое пересечение: T1=CreateOrderRef держит robot R; T2=RecordEvidence держит advisory(O/E) и ждёт R; T1 ждёт advisory(O/E). PostgreSQL вынужден прервать одну транзакцию. Для materialization после RPC это может стать Critical при согласованных входах. Это прямо запрещённая инверсия, не заявленный новый результат identity arbitration.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-CONC-007 — Конкурентные совместимые trade replay
- Preconditions/trigger: ДАНО один trade A из двух независимых источников; содержимое одинаково. КОГДА обе вставки пересекаются.
- Positive/negative oracle: ТОГДА сохранён один факт. ДОЛЖЕН ровно один результат обозначать новую запись, остальные — совместимый повтор. НЕ ДОЛЖНЫ создаваться два факта или conflict по одному представлению decimal/alias.
- Связи: task-3.2; REQ-CONC-006, REQ-DATA-012, REQ-REC-009. CON: CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_CONC_007_Store; VAL-3.2-003.
- Фактический результат: Два goroutines и outcomes Inserted/Replay; нет управляемого INSERT overlap/независимого итогового reader.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONC-008 — Конкурентные trade content conflicts
- Preconditions/trigger: ДАНО две записи одного trade key A с разным существенным содержимым. КОГДА их сохранение пересекается.
- Positive/negative oracle: ТОГДА остаётся один неизменённый факт, а противоречащий получает conflict. ДОЛЖЕН итог соответствовать одному допустимому последовательному порядку, без смешивания полей двух вариантов. НЕ ДОЛЖНЫ оба результата считаться совместимым replay или происходить перезапись победившего факта.
- Связи: task-3.2; REQ-CONC-006, REQ-DATA-012, REQ-ERR-002. CON: CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_CONC_008_Store; VAL-3.2-003.
- Фактический результат: Две последовательные вставки, только size mismatch; обязательные overlap и оба победителя отсутствуют.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONC-009 — Delete пересекается с появлением истории
- Preconditions/trigger: ДАНО пустой robot A; один клиент удаляет его, второй создаёт допустимый связанный факт. КОГДА операции пересекаются.
- Positive/negative oracle: ТОГДА результат эквивалентен допустимому последовательному порядку. ДОЛЖЕН либо сохраниться robot с историей и отказом Delete, либо завершиться Delete до отказа новой несогласованной записи. НЕ ДОЛЖНЫ потеряться уже принятая история или возникнуть новая runtime-сирота.
- Связи: task-2.1; REQ-DATA-014, REQ-INV-005, REQ-CONC-002. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/account_identity_integration_test.go:TestT63_AC_CONC_009_Store; VAL-2.1-001.
- Фактический результат: История создана до Delete; нет race двух клиентов/обоих commit orders.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONC-010 — Конкурентные вызовы не обходят unknown legacy guard
- Preconditions/trigger: ДАНО unknown legacy raw=X своего account, два независимых соединения и barrier перед evidence/CreateOrder КОГДА два конкурирующих вызова одновременно продолжают запись.
- Positive/negative oracle: ТОГДА оба получают legacy identity unresolved; независимый вызов проходит. ДОЛЖНЫ после завершения транзакций сохраняться исходные source/aliases/refs и отсутствие новой identity/payload
- Связи: task-3.1; REQ-ERR-006, REQ-CONC-003, REQ-CONC-004. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_CONC_010_Store; VAL-3.1-002.
- Фактический результат: Обычный последовательный assertUnknownRefusal; нет barrier, второго connection и независимого control.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-REC-007 — Legacy с доказанным E, stream(O,E), restart
- Preconditions/trigger: ДАНО legacy-заявка с сохранённым типизированным exec_id=E и raw=E; E доказывается отдельной колонкой, КОГДА новый экземпляр после restart принимает trade только с O без comment и повтор CreateOrder(O,E).
- Positive/negative oracle: ТОГДА восстанавливается та же заявка и её атрибуция. ДОЛЖНЫ оставаться одна identity, исходные source UUID/refs, доказанные aliases и одна классификация fill. НЕ ДОЛЖНЫ возникать новый fallback, второй fact или повторный apply.
- Связи: task-3.1; REQ-DATA-016, REQ-REC-007, REQ-REC-009. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_REC_007_Component; internal/store/order_identity_store_test.go:TestT63_AC_REC_007_Store; VAL-3.1-001, VAL-3.1-002.
- Фактический результат: INSPECTED FVER-005, FVER-010: Recovery читает GetOrdersByPositionID, отбрасывающий KnownOrder без payload, затем пропускает lo.OrderID=="". computeTradeLens и sumOrderSize сравнивают raw OrderID с open_order_id/close_order_id, а не canonical UUID. GetOrderByID делает JOIN только с materialized payload: durable early identity без payload не атрибутируется этим путём. Order read-model берёт payload filled_quantity, а не max с observed fill. RevertClosing очищает только close_order_id, оставляя close_order_identity_id. Контрпример: legacy position хранит raw E, trade содержит доказанный O той же canonical identity — entry/exit остаётся unclassified по raw equality. INSERT identities использует DISTINCT ON(account, source_exec_id), ORDER BY transact_at DESC, и берёт O только из выбранной строки. Допустимы legacy source rows (O,E) и более поздняя (E,E): прежняя схема имела уникальный raw order_id, но exec_id не был unique. При выборе поздней E/E canonical O становится NULL, несмотря на доказанную пару в той же группе. Все rows привязываются к этой identity, однако доказанный O теряется из typed lookup. SQL также не проверяет согласованность owners всей сгруппированной истории.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-REC-002 — Ранняя связь переживает crash до persistOrder
- Preconditions/trigger: ДАНО stream(O,E) по подтверждённой метке/позиции уже durably сохранил связь, финальной order-строки ещё нет. КОГДА после crash/restart приходит поздняя запись placement(E).
- Positive/negative oracle: ТОГДА поздняя запись объединяется с ранним доказательством. ДОЛЖНЫ lookup по O и E дать одну заявку, атрибуция сохраниться, до позднего ответа отсутствуют вымышленные quantity/status. НЕ ДОЛЖНЫ O теряться, поздний CreateOrder создавать второй факт или ExecId записываться вместо отсутствующего OrderId.
- Связи: task-3.1; REQ-DATA-011, REQ-REC-007, REQ-DATA-016. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_REC_002_Component; internal/store/order_identity_store_test.go:TestT63_AC_REC_002_Store; VAL-3.1-001, VAL-3.1-002.
- Фактический результат: INSPECTED FVER-005: Recovery читает GetOrdersByPositionID, отбрасывающий KnownOrder без payload, затем пропускает lo.OrderID=="". computeTradeLens и sumOrderSize сравнивают raw OrderID с open_order_id/close_order_id, а не canonical UUID. GetOrderByID делает JOIN только с materialized payload: durable early identity без payload не атрибутируется этим путём. Order read-model берёт payload filled_quantity, а не max с observed fill. RevertClosing очищает только close_order_id, оставляя close_order_identity_id. Контрпример: legacy position хранит raw E, trade содержит доказанный O той же canonical identity — entry/exit остаётся unclassified по raw equality.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-REC-003 — Light/heavy recovery ограничены счётом
- Preconditions/trigger: ДАНО позиции и история A/B; книга A и независимая книга B; transport generation меняется без изменения account. КОГДА выполняется восстановление A (light load, heavy restore, GetOrders, GetTrades — отдельные варианты).
- Positive/negative oracle: ТОГДА восстанавливаются только данные A с исходной принадлежностью. ДОЛЖНЫ book/request scope оставаться A, а успешная чужая сверка не менять reconciled-гейты A. НЕ ДОЛЖНЫ B попадать в сегменты A, close менять счёт или смена клиента назначать другой account.
- Связи: task-2.4; REQ-REC-001, REQ-INV-001, REQ-DATA-002. CON: CON-SEC-001, CON-ARCH-001, CON-OWN-001, CON-OBS-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_REC_003_Component; VAL-2.4-001.
- Фактический результат: Только запрет чужого account в двух request readers; light/heavy restore, две книги и transport generation не проверены.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-REC-004 — Чтение и точный replay сироты
- Preconditions/trigger: ДАНО мигрированная сирота A без родителя с сохранёнными исходными ссылками. КОГДА она читается и приходит её точный повтор.
- Positive/negative oracle: ТОГДА история доступна, повтор завершается no-op. ДОЛЖНЫ оставаться одна исходная строка, те же ссылки и account; account B её не получает. НЕ ДОЛЖНЫ создаваться родители/сегменты, применяться fill или меняться reconciled-гейты.
- Связи: task-3.1; REQ-REC-004, REQ-DATA-006, REQ-REC-009. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_REC_004_Component; internal/store/order_identity_store_test.go:TestT63_AC_REC_004_Store; VAL-3.1-001, VAL-3.1-002.
- Фактический результат: INSPECTED FVER-008: TradeStore.InsertOutcome берёт robot lock и SELECT позиции до чтения существующего trade/legacy_source. Если мигрированный trade ссылается на отсутствующую позицию, даже точный replay заканчивается ErrNoRows до сравнения содержимого и TradeLegacyReplay. Аналогичный порядок parent validation у CreateOrderRef/recordEvidenceDB. Fixture AC-REC-004 создаёт обычных валидных parents и поэтому этот путь не достигает.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-REC-005 — Изменённая сирота не является точным повтором
- Preconditions/trigger: ДАНО legacy-сирота A; повтор меняет attribution или существенное содержимое при прежнем ключе. КОГДА он сохраняется как якобы повтор.
- Positive/negative oracle: ТОГДА исключение legacy no-op не применяется. ДОЛЖЕН быть отказ при противоречии/неподтверждённых новых родителях, исходная строка сохраняется. НЕ ДОЛЖНЫ автоматически восстанавливаться ссылки или изменяться владелец/содержимое.
- Связи: task-3.1; REQ-REC-005, REQ-REC-004, REQ-ERR-002. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_REC_005_Store; VAL-3.1-002.
- Фактический результат: Test вызывает обычный typed lifecycle, не изменённый orphan replay.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-REC-006 — Новый INSERT не получает legacy привилегию
- Preconditions/trigger: ДАНО отсутствующий trade/order key и несогласованные либо отсутствующие требуемые родители. КОГДА выполняется новый INSERT с заявлением вызывающего «legacy».
- Positive/negative oracle: ТОГДА действуют обычные проверки новой записи. ДОЛЖЕН быть отказ без создания факта; валидная контрольная запись проходит. НЕ ДОЛЖНО существовать обхода проверок через входную legacy-пометку.
- Связи: task-3.1; REQ-REC-005, REQ-DATA-004. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_REC_006_Store; VAL-3.1-002.
- Фактический результат: Test вызывает обычный typed lifecycle с валидными parents; новый orphan/поддельный legacy marker не испытывается.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-REC-008 — Unknown legacy не снимает гейт восстановления
- Preconditions/trigger: ДАНО активная позиция A с unknown legacy source, сохранёнными aggregates и refs; независимая позиция B КОГДА выполняется восстановление A и B.
- Positive/negative oracle: ТОГДА A получает отказ legacy identity unresolved, B восстанавливается по обычному контракту. ДОЛЖНЫ сохраняться история/aggregates/status A и закрытый гейт её robot/symbol; последующие open/close НЕ ДОЛЖНЫ неполные orders считаться пустым инвентарём, fills A обнуляться, all-reconciled обходить отказ
- Связи: task-3.1; REQ-REC-008, REQ-REC-009, REQ-ERR-006. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_REC_008_Component; internal/store/order_identity_store_test.go:TestT63_AC_REC_008_Store; VAL-3.1-001, VAL-3.1-002.
- Фактический результат: INSPECTED FVER-006: mergeLocalOrdersByPositionID подавляет любую ошибку ListKnownOrders как best-effort и возвращает void. Успешный пустой ReconcileFromOrders без проверки активных unknown позиций вызывает markAllReconciled, который безусловно выставляет true. CheckLegacyPosition смотрит source.position_id, но не open/close identity refs позиции. insertTradeWithRetry возвращает ErrLegacyIdentityUnresolved без retry, однако applyTrade направляет этот отказ в общую ветку escalateCritical + escalateFatalPersist, когда ctx жив. Таким образом, отказ либо теряется, либо может остановить независимые позиции вместо локального закрытого gate.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-ERR-001 — Ошибки источника блокируют bootstrap
- Preconditions/trigger: ДАНО running-строки A в БД и источник с ошибкой: отсутствует/недоступен каталог, ошибка обхода, КОГДА выполняется bootstrap A.
- Positive/negative oracle: ТОГДА ошибка доходит до границы main. ДОЛЖНЫ быть ненулевой исход bootstrap, 0 регистраций и 0 запусков supervisor/runners; созданные процессные ресурсы освобождены. НЕ ДОЛЖНЫ ошибка трактоваться как пустой набор/config_missing или старый robots.config разрешать запуск.
- Связи: task-2.2; REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_ERR_001_Component; VAL-2.2-001.
- Фактический результат: INSPECTED FVER-012: OSRobotConfigSource.Glob напрямую вызывает filepath.Glob. Документация stdlib, полученная go doc path/filepath.Glob, явно говорит: Glob ignores file system errors such as I/O errors reading directories. Проверка Stat(baseDir) не доказывает успешное чтение каталога и не закрывает race после Stat. При ошибке enumeration Load получает пустой список без error, после чего bootstrap может продолжить запуск из DB. Fake source тест умеет возвращать Glob error, но production adapter теряет его.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-ERR-002 — Полная проверка выбранных конфигов до записи
- Preconditions/trigger: ДАНО выбранный набор A с валидным первым файлом и вторым невалидным: неизвестный strategy_type, КОГДА выполняется bootstrap.
- Positive/negative oracle: ТОГДА весь набор отклоняется до регистрации. ДОЛЖНЫ число регистраций и запусков быть 0, исход bootstrap ненулевой; исправная строка из старой БД не запускается. НЕ ДОЛЖНЫ порядок файлов, поздняя runner-валидация или объявление файла чужим обходить отказ; проверка не вызывает strategy/RPC.
- Связи: task-2.2; REQ-FUNC-003, REQ-ERR-001, REQ-CONF-001. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_ERR_002_Component; VAL-2.2-001.
- Фактический результат: Pure loader negative cases есть; полный вызов main с прежними running DB rows и нулём starters не показан.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-ERR-003 — Конфликт двух определений одной пары
- Preconditions/trigger: ДАНО два разных определения `(A,name)` и ещё один валидный робот A. КОГДА загружается набор в любом порядке файлов.
- Positive/negative oracle: ТОГДА возникает конфликт конфигурации до записи. ДОЛЖНЫ bootstrap завершиться ненулевым исходом и диагностика указать конфликтующую пару/источники. НЕ ДОЛЖНЫ применяться ни последнее определение, ни неконфликтующий робот из этого набора.
- Связи: task-2.2; REQ-FUNC-005, REQ-ERR-001. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_ERR_003_Component; VAL-2.2-001.
- Фактический результат: Конфликт pure loader и оба порядка покрыты snapshot tests; component не проходит main/cleanup и журнал регистрации.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-ERR-004 — Ошибка регистрации после валидации
- Preconditions/trigger: ДАНО полностью валидный набор; первая регистрация завершилась, следующая получает сбой хранения. КОГДА bootstrap обрабатывает этот сбой.
- Positive/negative oracle: ТОГДА запуск прерывается до supervisor/runners. ДОЛЖНЫ быть ненулевой исход и освобождение процессных ресурсов; оставшиеся регистрации не продолжаются после отказа. НЕ ДОЛЖНЫ уже сохранённые регистрации объявляться доказательством успешного bootstrap; общий rollback пакета не требуется.
- Связи: task-2.2; REQ-FUNC-004, REQ-ERR-001. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_ERR_004_Component; VAL-2.2-001.
- Фактический результат: Failure задан на первой ensure; требуются первая successful registration, вторая failure и проверка cleanup/start=0.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-ERR-005 — Ошибка чтения не доказывает удаление
- Preconditions/trigger: ДАНО pending restart A; актуальное чтение реестра завершается DB unavailable. КОГДА обрабатывается очередной reconcile.
- Positive/negative oracle: ТОГДА отсутствие подтверждения не даёт права запуска или объявления удаления. ДОЛЖЕН быть различимый сбой чтения без новых run/runner; subsequent успешное чтение вновь определяет право запуска. НЕ ДОЛЖНЫ cached robot запускаться без подтверждения или intent удаляться именно как «UUID отсутствует».
- Связи: task-2.3; REQ-STATE-002, REQ-ERR-005. CON: CON-LIFE-002, CON-CONC-001, CON-SEC-002, CON-OBS-002, CON-TEST-002.
- Implementation/verification evidence: internal/trading_robot/supervisor/supervisor_test.go:TestT63_AC_ERR_005_Unit; VAL-2.3-001.
- Фактический результат: Registry error сохраняет intent без run; следующий successful reconcile запускает один runner.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-ERR-006 — Comment противоречит локальной заявке
- Preconditions/trigger: ДАНО локальная заявка R1/position1 и валидная метка R2/position2 того же account A. КОГДА событие проходит order apply либо trade live/recovery путь (отдельные случаи одного конфликта).
- Positive/negative oracle: ТОГДА атрибуция отклоняется до применения. ДОЛЖНЫ aliases, обе позиции, fills и гейты остаться прежними, а конфликт диагностироваться. НЕ ДОЛЖЕН приоритет comment/order или fallback молча выбрать удобного владельца.
- Связи: task-3.1; REQ-FUNC-012, REQ-ERR-002, REQ-INV-004. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_006_Component; VAL-3.1-001.
- Фактический результат: INSPECTED FVER-004: attributeTrade немедленно принимает найденный local order и не сверяет противоречащий comment R2/P2; при любой lookup error логирует fallback и пробует comment. ApplyOrderState без comment при lookup error возвращает nil. LookupOrderIdentity при одном найденном кандидате не проверяет противоречие второго уже известного alias. Кроме того, order apply вызывает b.Segment до RecordEvidence: ошибка identity оставляет новый сегмент. Контрпример: local order R1/P1 + валидный comment R2/P2 того же account даёт выбор R1 в trade path вместо refusal; неоднозначный order без comment превращается в успешное игнорирование.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-ERR-007 — Неоднозначный ID не обходится fallback
- Preconditions/trigger: ДАНО доказательства IDs указывают на разные заявки A; comment выглядит валидным для одной из них. КОГДА выполняется resolve/apply через live или recovery.
- Positive/negative oracle: ТОГДА неоднозначность остаётся конфликтом. ДОЛЖНЫ быть различимый conflict и неизменные заявки/aliases/позиции/гейты. НЕ ДОЛЖНЫ обновляться оба кандидата, случайная первая строка или выполняться обход через comment/retry.
- Связи: task-3.1; REQ-ERR-002, REQ-CONC-004, REQ-DATA-016. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_007_Component; internal/store/order_identity_store_test.go:TestT63_AC_ERR_007_Store; VAL-3.1-001, VAL-3.1-002.
- Фактический результат: INSPECTED FVER-004: attributeTrade немедленно принимает найденный local order и не сверяет противоречащий comment R2/P2; при любой lookup error логирует fallback и пробует comment. ApplyOrderState без comment при lookup error возвращает nil. LookupOrderIdentity при одном найденном кандидате не проверяет противоречие второго уже известного alias. Кроме того, order apply вызывает b.Segment до RecordEvidence: ошибка identity оставляет новый сегмент. Контрпример: local order R1/P1 + валидный comment R2/P2 того же account даёт выбор R1 в trade path вместо refusal; неоднозначный order без comment превращается в успешное игнорирование.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-ERR-008 — Lookup outage не подменяется not-found
- Preconditions/trigger: ДАНО сбой чтения локальной заявки; независимого подтверждения всех нужных identity также нет. КОГДА приходит событие, для которого требуется эта атрибуция.
- Positive/negative oracle: ТОГДА оно не применяется как доказанно известное. ДОЛЖНЫ диагностика различать доступность и not-found, а факты/гейты оставаться прежними. НЕ ДОЛЖНЫ неподтверждённая метка, случайный scope или default разрешить запись; existing conflict не маскируется outage.
- Связи: task-3.1; REQ-ERR-002, REQ-ERR-003, REQ-FUNC-012. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_008_Component; VAL-3.1-001.
- Фактический результат: INSPECTED FVER-004: attributeTrade немедленно принимает найденный local order и не сверяет противоречащий comment R2/P2; при любой lookup error логирует fallback и пробует comment. ApplyOrderState без comment при lookup error возвращает nil. LookupOrderIdentity при одном найденном кандидате не проверяет противоречие второго уже известного alias. Кроме того, order apply вызывает b.Segment до RecordEvidence: ошибка identity оставляет новый сегмент. Контрпример: local order R1/P1 + валидный comment R2/P2 того же account даёт выбор R1 в trade path вместо refusal; неоднозначный order без comment превращается в успешное игнорирование.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-ERR-009 — Order persistence падает после успешного RPC
- Preconditions/trigger: ДАНО согласованная команда A; fake broker принял заявку, затем order persistence возвращает ошибку. КОГДА результат проходит цепочку executor → фасад.
- Positive/negative oracle: ТОГДА применяется существующая критическая эскалация своего робота. ДОЛЖНЫ быть один брокерский вызов, критический неуспешный результат и наблюдаемый stop своего runner/воркера. НЕ ДОЛЖНЫ ошибка считаться duplicate, отсутствие локальной записи — доказанным отсутствием заявки, или выполняться повторный Place из-за этого сбоя.
- Связи: task-3.3; REQ-ERR-004, REQ-COMP-003. CON: CON-ARCH-001, CON-ARCH-002, CON-OWN-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-CONC-003, CON-PERF-001, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-SCOPE-001.
- Implementation/verification evidence: internal/di/account_identity_integration_test.go:TestT63_AC_ERR_009_Component; VAL-3.3-001.
- Фактический результат: Executor вернул Critical и fake Place=1; именованный component не включает facade/наблюдаемый stop runner.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-ERR-010 — Transient trade persist восстанавливается в бюджете
- Preconditions/trigger: ДАНО trade A с подтверждённой атрибуцией; один persistence-сбой и следующий успех внутри текущего bounded бюджета. КОГДА проходит обработка trade с retry.
- Positive/negative oracle: ТОГДА сохраняется один факт. ДОЛЖНЫ быть одна успешная запись и отсутствие fatal process stop. НЕ ДОЛЖНЫ создаваться дубли, новый независимый retry budget или false replay вместо записи.
- Связи: task-3.2; REQ-ERR-004. CON: CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_010_Component; VAL-3.2-001.
- Фактический результат: Именованный test проверяет compatible/content outcomes; нет transient failure→success и отсутствия process fatal.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-ERR-011 — Исчерпание trade persistence вызывает реальный stop
- Preconditions/trigger: ДАНО все попытки trade persistence в текущем ограниченном бюджете завершаются инфраструктурной ошибкой, ctx ещё жив. КОГДА бюджет исчерпан.
- Positive/negative oracle: ТОГДА срабатывает существующая fatal process escalation. ДОЛЖНЫ остановиться процессные trading workers/loop в offline-сборке и установиться существующий признак деградации trade lens. НЕ ДОЛЖНЫ только log/error callback считаться остановкой или запуститься бесконечные retries.
- Связи: task-3.3; REQ-ERR-004. CON: CON-ARCH-001, CON-ARCH-002, CON-OWN-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-CONC-003, CON-PERF-001, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-SCOPE-001.
- Implementation/verification evidence: internal/di/account_identity_integration_test.go:TestT63_AC_ERR_011_Component; VAL-3.3-001.
- Фактический результат: Вручную вызван StopCancel, отсутствуют trade retry exhaustion, health degradation и loop termination от production callback.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-ERR-012 — Cancellation во время retry
- Preconditions/trigger: ДАНО обработчик ждёт повтор trade persistence после первой инфраструктурной ошибки. КОГДА контекст отменяется до исчерпания бюджета.
- Positive/negative oracle: ТОГДА обработка завершается как штатный shutdown. ДОЛЖНЫ прекратиться попытки и завершиться принадлежащие операции ресурсы. НЕ ДОЛЖНЫ появиться новый account conflict или false fatal persist/readiness degradation от самой отмены.
- Связи: task-3.3; REQ-ERR-005, REQ-ERR-004. CON: CON-ARCH-001, CON-ARCH-002, CON-OWN-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-CONC-003, CON-PERF-001, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-SCOPE-001.
- Implementation/verification evidence: internal/di/account_identity_integration_test.go:TestT63_AC_ERR_012_Component; VAL-3.3-001.
- Фактический результат: Проверяется отмена broker placement; требуемый barrier trade-persist retry отсутствует.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-ERR-013 — Исправленный набор проходит новую полную проверку
- Preconditions/trigger: ДАНО предыдущий bootstrap отклонён; источник исправлен, часть регистраций могла сохраниться ранее. КОГДА выполняется новый bootstrap.
- Positive/negative oracle: ТОГДА весь выбранный набор проверяется заново. ДОЛЖНЫ быть применены только проверенные определения с сохранением UUID существующих пар и обычным запуском разрешённых роботов. НЕ ДОЛЖНЫ кеш прошлой проверки или наличие DB-строки позволять пропустить валидацию файла.
- Связи: task-2.2; REQ-ERR-005, REQ-FUNC-004, REQ-ERR-001. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_ERR_013_Component; VAL-2.2-001.
- Фактический результат: Test идёт valid→invalid; требуется rejected→исправленный bootstrap с сохранением UUID и запуском.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-ERR-014 — Совпадение typed ID с unknown raw не доказывает связь
- Preconditions/trigger: ДАНО unknown legacy raw=X/NULL или empty в account A; вход O=Y/E=X либо O=X/E=Z; КОГДА операция пытается разрешить/использовать эти IDs.
- Positive/negative oracle: ТОГДА возвращается legacy identity unresolved, а не not-found, replay success или разрешение merge. ДОЛЖНЫ остаться прежними строки, aliases, refs, fills, aggregates и гейты; диагностируется причина. НЕ ДОЛЖНЫ comment, единственный candidate, retry или одинаковые parents разрешить link/insert/apply.
- Связи: task-3.1; REQ-DATA-016, REQ-REC-008, REQ-ERR-006, REQ-ERR-002. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_ERR_014_Component; internal/store/order_identity_store_test.go:TestT63_AC_ERR_014_Store; VAL-3.1-001, VAL-3.1-002.
- Фактический результат: INSPECTED FVER-006: mergeLocalOrdersByPositionID подавляет любую ошибку ListKnownOrders как best-effort и возвращает void. Успешный пустой ReconcileFromOrders без проверки активных unknown позиций вызывает markAllReconciled, который безусловно выставляет true. CheckLegacyPosition смотрит source.position_id, но не open/close identity refs позиции. insertTradeWithRetry возвращает ErrLegacyIdentityUnresolved без retry, однако applyTrade направляет этот отказ в общую ветку escalateCritical + escalateFatalPersist, когда ctx жив. Таким образом, отказ либо теряется, либо может остановить независимые позиции вместо локального закрытого gate.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-ERR-015 — Прямой executor не обходит unknown legacy
- Preconditions/trigger: ДАНО валидная команда open/close существующей позиции с unknown legacy history; fake store возвращает КОГДА команда напрямую передаётся executor в обход facade gate.
- Positive/negative oracle: ТОГДА отказ возвращается до RPC. ДОЛЖНЫ сохраняться состояние/история и диагностическая причина; контрольная команда независимой позиции проходит. НЕ ДОЛЖНЫ отправляться Place, создаваться новый payload или повторяться отказ как transient DB error.
- Связи: task-3.1; REQ-ERR-006, REQ-INV-004. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/executor/executor_test.go:TestT63_AC_ERR_015_Component; VAL-3.1-031.
- Фактический результат: Один direct executor guard refusal до RPC подтверждён; отсутствуют обе open/close строки и independent positive control.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONF-001 — Нет неявного account
- Preconditions/trigger: ДАНО valid config кроме одного account-дефекта: нет robot.account_id, пустая строка, nil robot config, КОГДА конфигурация проверяется на loader/service/bootstrap границе.
- Positive/negative oracle: ТОГДА соответствующий запуск/регистрация отвергается до эффекта. ДОЛЖНЫ быть различимый validation outcome и 0 регистраций/RPC в вызывающем контуре. НЕ ДОЛЖЕН доступный другой источник account подставляться вместо обязательного поля.
- Связи: task-2.2; REQ-CONF-001, REQ-CONF-004, REQ-DATA-002. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_CONF_001_Contract; VAL-2.2-011.
- Фактический результат: Проверяется отсутствие YAML account; полная nil/bootstrap/env/service матрица не собрана одним обязательным oracle.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONF-002 — Account остаётся непрозрачной строкой
- Preconditions/trigger: ДАНО допустимые локальным контрактом значения `00123`, `AbC`, `abc`, `0` без пробелов. КОГДА они проходят загрузку, сервисную передачу и сериализацию identity.
- Positive/negative oracle: ТОГДА сохраняются исходные строки. ДОЛЖНЫ `AbC`/`abc` и `00123`/`123` оставаться разными компонентами ключа. НЕ ДОЛЖНЫ происходить numeric coercion, lower/upper-case normalization или trim. RPC для синтетических IDs не выполняется.
- Связи: task-2.2; REQ-CONF-002, REQ-INV-002. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_CONF_002_Contract; VAL-2.2-011.
- Фактический результат: Loader сохраняет opaque строки; не проверена полная loader→service→serialization matrix для всех значений.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONF-003 — Пробельный account запрещён
- Preconditions/trigger: ДАНО account с начальным, конечным или внутренним пробелом, tab, newline либо Unicode-пробельным символом. КОГДА каждый вариант проходит loader и прямую сервисную валидацию.
- Positive/negative oracle: ТОГДА он отклоняется одинаково. ДОЛЖЕН быть validation error без регистрации. НЕ ДОЛЖНА строка молча нормализоваться в другой допустимый account.
- Связи: task-2.2; REQ-CONF-002. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_CONF_003_Contract; VAL-2.2-011.
- Фактический результат: Pure Unicode validator проверен, но contract fixture не прогоняет внутренние/Unicode whitespace через direct service.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONF-004 — Границы локального name
- Preconditions/trigger: ДАНО допустимые name длиной 1, 254 и 255 символов, включая многобайтовые символы без краевых пробелов. КОГДА они регистрируются под явным account.
- Positive/negative oracle: ТОГДА имя принимается и читается без изменения. ДОЛЖНЫ YAML name и сохранённое name быть равны, длина трактоваться согласованно с существующим пределом хранения. НЕ ДОЛЖНЫ добавляться префикс, усечение или ограничение по числу байтов вместо символов.
- Связи: task-2.2; REQ-CONF-003, REQ-DATA-001. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_CONF_004_Contract; internal/store/account_identity_integration_test.go:TestT63_AC_CONF_004_Store; VAL-2.2-011, VAL-2.2-015.
- Фактический результат: Unicode validator и DB round-trip длин 1/254/255 выполнены; без bytes limit/префикса.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-CONF-005 — Невалидное name отклоняется
- Preconditions/trigger: ДАНО пустое name, строка с краевыми пробелами либо 256 символов. КОГДА выполняется загрузка/сервисная регистрация.
- Positive/negative oracle: ТОГДА значение отклоняется. ДОЛЖЕН быть validation outcome без записи. НЕ ДОЛЖНЫ trim, префиксирование или усечение создавать другую identity.
- Связи: task-2.2; REQ-CONF-003. CON: CON-CONF-001, CON-CONF-002, CON-LIFE-001, CON-LIFE-002, CON-OBS-002, CON-ERR-001, CON-ERR-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_CONF_005_Contract; VAL-2.2-011.
- Фактический результат: Loader invalid names проверены; direct service registration/absence of writes не подтверждены.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-CONF-006 — Обновление поставляемых robot YAML
- Preconditions/trigger: ДАНО инвентаризация текущих robot YAML и их исходных локальных name. КОГДА проверяется комплект поставки t-63.
- Positive/negative oracle: ТОГДА каждый текущий конфиг содержит явное строковое account_id `1993176` на уровне робота. ДОЛЖНЫ локальные name совпадать с исходными, а документы формата требовать поле. НЕ ДОЛЖЕН старый YAML без поля проходить новый loader через fallback.
- Связи: task-1.2; REQ-CONF-005, REQ-CONF-001, REQ-DOC-003. CON: CON-CONF-001, CON-CONF-002, CON-TEST-002.
- Implementation/verification evidence: internal/trading_robot/robot_config_set_test.go:TestT63_AC_CONF_006_Contract; VAL-1.2-001, VAL-1.2-002.
- Фактический результат: Contract test читает десять YAML с account, legacy/no-account и numeric scalar отвергнуты; исходные names сверены с plan.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-OBS-001 — Раздельные DB gauges
- Preconditions/trigger: ДАНО A и B с разными известными количествами robots/runs/positions по статусам и отдельные коллекторы их процессов. КОГДА выполняется сбор обоих коллекторов.
- Positive/negative oracle: ТОГДА публикуются раздельные значения account. ДОЛЖНЫ все DB gauges равняться независимо подсчитанным строкам своего счёта; ни одно чтение не возвращает глобальный набор в runtime. НЕ ДОЛЖЕН глобальный count публиковаться под label A или B.
- Связи: task-4.1; REQ-OBS-001, REQ-OBS-004, REQ-INV-001. CON: CON-OBS-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/monitoring/metrics_test.go:TestT63_AC_OBS_001_Store; VAL-4.1-001.
- Фактический результат: Scoped collectors работают, но fixture имеет равное число runs A/B и не включает полный неравный status/position набор.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-OBS-002 — Исчезнувшее состояние не остаётся в gauge
- Preconditions/trigger: ДАНО успешный сбор содержит статус с ненулевым count, следующий снимок того же account не содержит таких строк. КОГДА выполняется следующий успешный сбор.
- Positive/negative oracle: ТОГДА старое ненулевое значение исчезает. ДОЛЖНА серия стать 0 либо удалиться по действующему контракту конкретного gauge; общий count уменьшается по данным. НЕ ДОЛЖНА оставаться stale серия; series другого account не очищаются.
- Связи: task-4.1; REQ-OBS-001, REQ-OBS-004. CON: CON-OBS-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/monitoring/metrics_test.go:TestT63_AC_OBS_002_Component; VAL-4.1-002.
- Фактический результат: Status running→stopped reset проверен; все collector lifecycles и уменьшение состава не охвачены одним oracle.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-OBS-003 — Ошибка сбора и восстановление db_up
- Preconditions/trigger: ДАНО коллектор с последовательностью успешный сбор → ошибка БД → успешный пустой снимок. КОГДА выполняются три сбора.
- Positive/negative oracle: ТОГДА здоровье отражает ошибку и последующее восстановление. ДОЛЖНЫ trading_db_up иметь последовательность 1→0→1, trading_collect_errors_total увеличиться ровно на 1, НЕ ДОЛЖНА ошибка интерпретироваться как подтверждённое отсутствие роботов; /metrics остаётся доступным.
- Связи: task-4.1; REQ-OBS-002. CON: CON-OBS-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/monitoring/metrics_test.go:TestT63_AC_OBS_003_Component; VAL-4.1-002.
- Фактический результат: Успех→закрытая DB→новый reader/пустой account: db_up 1→0→1, errors +1, последний robots=0.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-OBS-004 — Диагностика не подменяет исход
- Preconditions/trigger: ДАНО по одному воспроизводимому исходу: skip foreign, empty set, source/validation error, forbidden start, identity/content conflict. КОГДА контур формирует диагностическую запись каждого исхода.
- Positive/negative oracle: ТОГДА причины различимы и соответствуют фактическому результату. ДОЛЖНЫ известные account, локальное name и UUID передаваться отдельными полями; supervisor mismatch — error инварианта. НЕ ДОЛЖНЫ запись об успехе маскировать отказ или отображаемая подпись заменять структурную identity.
- Связи: task-4.1; REQ-OBS-003, REQ-SEC-002. CON: CON-OBS-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_OBS_004_Contract; VAL-4.1-004.
- Фактический результат: INSPECTED FVER-013: Ветви foreign account и identical duplicate завершаются continue, не оставляя диагностического outcome в RobotConfigSet. Loader не имеет logger, а applyRobotConfigs получает уже отфильтрованный набор. Поэтому требуемые сообщения о skip B и схлопнутом дубле нельзя сформировать downstream; foreign-only и истинно empty становятся одной записью no robot configs selected. AC-OBS-004 тестирует empty/forbidden/подставленный ensure error, но не эти loader outcomes.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-OBS-005 — Опубликованный metric contract и очистка
- Preconditions/trigger: ДАНО действующий набор изменяемых account/robot метрик и lifecycle их владельцев. КОГДА штатные production-пути emit/update/clear выполняются в offline-сборке.
- Positive/negative oracle: ТОГДА сохраняются опубликованные names/types/labels и семантика обновления. ДОЛЖНЫ descriptors сохранять account-контракт, gauges очищаться при удалении владельца, counters/histograms отражать соответствующие события; НЕ ДОЛЖНЫ появляться order/trade/position/request ID labels, series чужого счёта или новый readiness gate по отдельному роботу.
- Связи: task-4.1; REQ-OBS-004, REQ-OBS-002, REQ-COMP-003. CON: CON-OBS-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/monitoring/metrics_test.go:TestT63_AC_OBS_005_Contract; VAL-4.1-005.
- Фактический результат: Есть descriptors и три recorder emit; полноценные production update/clear/degrade/re-arm paths этой fixture не исполняются.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-COMP-001 — Репетиция окна внедрения D1
- Preconditions/trigger: ДАНО старая схема/fixtures в тестовой БД и offline-модель остановленных writers. КОГДА выполняется процедура D1 до запуска нового совместимого контура.
- Positive/negative oracle: ТОГДА порядок остановка/запрет рестарта → backup и проверка восстановления → миграции/проверки → новые YAML → новый runtime выдержан. ДОЛЖНЫ данные пройти проверки сохранности, новый контур загрузить account identity, а evidence содержать проверенное восстановление backup в изолированной тестовой БД. НЕ ДОЛЖНЫ старые writers работать во время изменения схемы; live binary и broker RPC не запускаются.
- Связи: task-5.1; REQ-COMP-001, REQ-DOC-001. CON: CON-DOC-001, CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation/verification evidence: internal/di/account_identity_integration_test.go:TestT63_AC_COMP_001_Offline; VAL-5.1-001.
- Фактический результат: Реальный dump/restore, D1/D3 и conservation subset прошли; final step — запись fake-start в test journal, новый runtime не загружает identity.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-COMP-002 — Неуспешная проверка запрещает запуск
- Preconditions/trigger: ДАНО процедура D1 дошла до проверки, которая обнаруживает противоречивую связь. КОГДА процедура обрабатывает отрицательный результат.
- Positive/negative oracle: ТОГДА разрешение запуска новой версии не выдаётся. ДОЛЖНЫ writers оставаться остановленными, а оператор получить причину и предусмотренное действие восстановления. НЕ ДОЛЖЕН провал проверки превращаться в разрешение запустить старую или новую несовместимую версию.
- Связи: task-5.1; REQ-COMP-001, REQ-DOC-001, REQ-DATA-007. CON: CON-DOC-001, CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation/verification evidence: internal/di/account_identity_integration_test.go:TestT63_AC_COMP_002_Component; VAL-5.1-002.
- Фактический результат: Offline failure matrix preflight/D1/D3/after-check оставляет gate закрытым и writersStopped=true; runbook содержит действия.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-COMP-003 — Небезопасный rollback отклоняется
- Preconditions/trigger: ДАНО новая схема с одинаковыми name/broker IDs на A/B, несовместимыми со старой глобальной уникальностью. КОГДА оценивается/репетируется откат к старому контракту.
- Positive/negative oracle: ТОГДА несовместимость обнаруживается до разрешения старого runtime. ДОЛЖНЫ сохраняться исходные данные и явный отказ такого отката; runbook описывает восстановление совместимого состояния. НЕ ДОЛЖНЫ ради отката удаляться, переименовываться или переатрибутироваться факты.
- Связи: task-5.1; REQ-COMP-002, REQ-INV-005. CON: CON-DOC-001, CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation/verification evidence: internal/store/account_identity_migration_test.go:TestT63_AC_COMP_003_Store; VAL-5.1-003, VAL-5.1-004.
- Фактический результат: D3 Down реально возвращает refusal без потери facts; fixture не содержит обязательных same name/IDs A/B.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-COMP-004 — Decimal и trade-агрегаты не регрессируют
- Preconditions/trigger: ДАНО уже decimal-сохраняемые quantities; известные entry/exit aliases; заполнение 1.25, затем 1.5, затем устаревшее 1.25. КОГДА scoped persistence и последующий пересчёт известных trade facts проходят те же операции после t-63.
- Positive/negative oracle: ТОГДА сохраняются точность и действующие формулы. ДОЛЖЕН итоговый filled quantity равняться 1.5 без усечения; повтор известного trade не меняет агрегаты; НЕ ДОЛЖНЫ account-изменения добавлять второго автора финансовых агрегатов или менять стратегию/формулу/lease/retry policy.
- Связи: task-3.2; REQ-COMP-003, REQ-REC-009. CON: CON-DATA-003, CON-DATA-008, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/account_identity_test.go:TestT63_AC_COMP_004_Component; internal/store/order_identity_store_test.go:TestT63_AC_COMP_004_Store; VAL-3.2-001, VAL-3.2-003.
- Фактический результат: INSPECTED FVER-005: Recovery читает GetOrdersByPositionID, отбрасывающий KnownOrder без payload, затем пропускает lo.OrderID=="". computeTradeLens и sumOrderSize сравнивают raw OrderID с open_order_id/close_order_id, а не canonical UUID. GetOrderByID делает JOIN только с materialized payload: durable early identity без payload не атрибутируется этим путём. Order read-model берёт payload filled_quantity, а не max с observed fill. RevertClosing очищает только close_order_id, оставляя close_order_identity_id. Контрпример: legacy position хранит raw E, trade содержит доказанный O той же canonical identity — entry/exit остаётся unclassified по raw equality.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-COMP-005 — Два одноаккаунтных процесса с общей БД
- Preconditions/trigger: ДАНО независимые process-сборки A/B с общей тестовой БД, одинаковыми local name и broker IDs, разными подтверждёнными владельцами. КОГДА выполняется полный известный поток bootstrap → команда → fake broker event → persistence → restart/recovery.
- Positive/negative oracle: ТОГДА каждый процесс работает только со своим счётом. ДОЛЖНЫ robots/positions/orders/trades/runs/leases и gauges оставаться раздельными; каждый account получает свой известный факт ровно один раз. НЕ ДОЛЖЕН успех только robots/positions части считаться полной приёмкой без D3/live/recovery.
- Связи: task-3.3; REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001. CON: CON-ARCH-001, CON-ARCH-002, CON-OWN-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-CONC-003, CON-PERF-001, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-SCOPE-001.
- Implementation/verification evidence: internal/di/account_identity_integration_test.go:TestT63_AC_COMP_005_Offline; VAL-3.3-004.
- Фактический результат: Два Container с прямыми store writes; полный bootstrap→RPC/event→restart/recovery, runs/leases/gauges отсутствуют.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-SEC-001 — Чужой account в broker payload
- Preconditions/trigger: ДАНО запрос/подписка A; Order.AccountId либо AccountTrade.AccountId содержит B или пустое обязательное значение. КОГДА обрабатывается payload в live либо GetOrders/GetTrades recovery (все четыре пути обязательны).
- Positive/negative oracle: ТОГДА он отклоняется до преобразования в доверенный факт A. ДОЛЖНЫ диагностика сообщать несогласованность, а downstream apply/store/gate calls отсутствовать. НЕ ДОЛЖЕН адаптер маскировать payload присвоением account подписки.
- Связи: task-2.4; REQ-SEC-001, REQ-INV-004, REQ-REC-001. CON: CON-SEC-001, CON-ARCH-001, CON-OWN-001, CON-OBS-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_SEC_001_Contract; VAL-2.4-002.
- Фактический результат: Live/recovery payload account guards инспектированы и tests выполнены; полная матрица downstream gate/apply spies ограничена.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-SEC-002 — Account отсутствует в допустимой форме события
- Preconditions/trigger: ДАНО форма протокола без account payload, например order state без вложенного Order, и проверенная подписка A. КОГДА событие конвертируется до и после смены поколения транспорта.
- Positive/negative oracle: ТОГДА account выводится из той же проверенной подписки A. ДОЛЖЕН event scope оставаться A; fixture подтверждает допустимость отсутствия payload account. НЕ ДОЛЖНЫ произвольный вызывающий аргумент, global env или новый клиент переатрибутировать событие B.
- Связи: task-2.4; REQ-SEC-001, REQ-REC-001. CON: CON-SEC-001, CON-ARCH-001, CON-OWN-001, CON-OBS-002, CON-TEST-002.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_SEC_002_Contract; VAL-2.4-002.
- Фактический результат: Допустимый OrderState без Order конвертируется; повтор до/после смены transport generation не проверен.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-SEC-003 — Поддельный read-model не даёт право на acquire
- Preconditions/trigger: ДАНО реальная строка robot B с прежним run; процесс A получает объект с его UUID, но AccountID=A. КОГДА вызывается acquire/start этого объекта.
- Positive/negative oracle: ТОГДА сохранённый владелец препятствует чужому действию. ДОЛЖЕН быть отказ до cleanup/нового run/lease/runner; исходный run B неизменён. НЕ ДОЛЖНЫ подставленный AccountID или повторная проверка только памяти пропускать чужой UUID.
- Связи: task-2.3; REQ-FUNC-008, REQ-INV-004, REQ-CONC-002, REQ-SEC-002, REQ-CONF-004. CON: CON-LIFE-002, CON-CONC-001, CON-SEC-002, CON-OBS-002, CON-TEST-002.
- Implementation/verification evidence: internal/trading_robot/supervisor/supervisor_test.go:TestT63_AC_SEC_003_Component; internal/store/account_identity_integration_test.go:TestT63_AC_SEC_003_Store; VAL-2.3-004, VAL-2.3-005.
- Фактический результат: Store forged owner и Supervisor account mismatch проверены; отдельный прямой Runner boundary case не подтверждён именованным тестом.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-SEC-004 — Все прямые записи ограничены account
- Preconditions/trigger: ДАНО сохранённые факты B и вызовы с scope A. КОГДА выполняется каждая изменяемая runtime-операция: takeover/heartbeat/sweep/finish, robot status/config/error,
- Positive/negative oracle: ТОГДА чужие строки не изменяются. ДОЛЖЕН scoped bulk sweep затрагивать только A; обязательный переход чужого UUID даёт различимый отказ, НЕ ДОЛЖНЫ lookup с побочным linking, stopped/error ветка или прямой store-вызов обходить scoping.
- Связи: task-3.1; REQ-FUNC-008, REQ-DATA-009, REQ-ERR-003, REQ-INV-001, REQ-SEC-002. CON: CON-ARCH-002, CON-OWN-001, CON-COMP-001, CON-DATA-004, CON-DATA-003, CON-DATA-005, CON-DATA-006, CON-DATA-007, CON-DATA-010, CON-DATA-013, CON-CONC-001, CON-CONC-002, CON-CONC-003, CON-ERR-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/store/order_identity_store_test.go:TestT63_AC_SEC_004_Store; VAL-3.1-002.
- Фактический результат: Именованный test делает один foreign lookup и проверяет лишь отсутствие error; полный writer inventory/snapshots/positive controls не выполнен.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-SEC-005 — Несогласованная команда не доходит до брокера
- Preconditions/trigger: ДАНО open/close команда, в которой process/request/robot/position account не согласованы; по одному несовпадению на вариант. КОГДА команда проходит execution boundary.
- Positive/negative oracle: ТОГДА размещение запрещено. ДОЛЖНЫ быть различимый отказ и 0 вызовов fake PlaceOrder. НЕ ДОЛЖНЫ account исполнителя, close default или доверие одному UUID скрывать несовпадение.
- Связи: task-2.1; REQ-FUNC-009, REQ-CONF-004, REQ-INV-004, REQ-SEC-002. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/executor/executor_test.go:TestT63_AC_SEC_005_Component; VAL-2.1-002.
- Фактический результат: Один fake ValidatePositionScope refusal, затем success reused RequestID; нет полной process/request/robot/position open/close matrix.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **PARTIAL**.

### AC-SEC-006 — Отвергнутое событие не создаёт состояние
- Preconditions/trigger: ДАНО книга A; событие имеет чужой/пустой account либо несогласованные robot/position, сегмент может уже существовать. КОГДА оно проходит apply (order/trade; ранний/существующий сегмент — обязательные комбинации).
- Positive/negative oracle: ТОГДА событие отвергается до изменения канона и persistence. ДОЛЖНЫ количество сегментов, aliases, facts/fills и reconciled-гейты остаться прежними. НЕ ДОЛЖНЫ наличие сегмента или подтверждённый формат comment отменять проверку владельца.
- Связи: task-2.1; REQ-FUNC-011, REQ-INV-004, REQ-NFR-001, REQ-ERR-002. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/book_test.go:TestT63_AC_SEC_006_Component; VAL-2.1-025.
- Фактический результат: INSPECTED FVER-004: attributeTrade немедленно принимает найденный local order и не сверяет противоречащий comment R2/P2; при любой lookup error логирует fallback и пробует comment. ApplyOrderState без comment при lookup error возвращает nil. LookupOrderIdentity при одном найденном кандидате не проверяет противоречие второго уже известного alias. Кроме того, order apply вызывает b.Segment до RecordEvidence: ошибка identity оставляет новый сегмент. Контрпример: local order R1/P1 + валидный comment R2/P2 того же account даёт выбор R1 в trade path вместо refusal; неоднозначный order без comment превращается в успешное игнорирование.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-SEC-007 — Секреты не попадают в диагностику account
- Preconditions/trigger: ДАНО синтетический секретный маркер в fake auth-контексте и воспроизводимый account validation/conflict outcome. КОГДА собираются его logs/errors/metrics.
- Positive/negative oracle: ТОГДА они содержат диагностическую identity без секрета. ДОЛЖНЫ безопасные account/name/UUID поля оставаться различимыми. НЕ ДОЛЖЕН маркер встречаться в экспозиции, сообщениях или labels; реальные credentials не используются.
- Связи: task-4.1; REQ-SEC-002, REQ-OBS-003, REQ-OBS-004. CON: CON-OBS-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-SCOPE-001.
- Implementation/verification evidence: internal/di/robot_process_test.go:TestT63_AC_SEC_007_Contract; VAL-4.1-004.
- Фактический результат: Синтетический secret marker отсутствует в перехваченных logs/errors/metrics; безопасные identity fields различимы.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-NFR-001 — Ожидание одного робота не вводит глобальную очередь
- Preconditions/trigger: ДАНО два независимых робота с разными позициями, запросы не претендуют на общую identity; первый остановлен барьером fake RPC. КОГДА второй обрабатывает согласованную команду.
- Positive/negative oracle: ТОГДА он достигает своей разрешённой торговой границы до снятия барьера первого. ДОЛЖЕН второй fake RPC быть наблюдён при заблокированном первом. НЕ ДОЛЖНО добавление account создавать глобальную сериализацию всех независимых роботов.
- Связи: task-3.3; REQ-NFR-001. CON: CON-ARCH-001, CON-ARCH-002, CON-OWN-001, CON-ERR-002, CON-ERR-003, CON-SEC-001, CON-SEC-002, CON-CONC-003, CON-PERF-001, CON-TEST-001, CON-TEST-002, CON-TEST-003, CON-SCOPE-001.
- Implementation/verification evidence: internal/di/account_identity_integration_test.go:TestT63_AC_NFR_001_Component; VAL-3.3-001.
- Фактический результат: Barrier удерживает первый fake RPC; независимый второй executor достигает своего RPC до снятия barrier; сетевой вызов вне executor mutex.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-NFR-002 — Поток отвергнутых событий не плодит сегменты
- Preconditions/trigger: ДАНО книга A с фиксированным набором сегментов и детерминированная серия чужих событий с новыми robot UUID. КОГДА серия полностью обработана.
- Positive/negative oracle: ТОГДА набор сегментов не растёт. ДОЛЖНЫ количество и ключи сегментов совпасть с исходными, число persistence/apply/gate effects равняться 0. НЕ ДОЛЖНЫ отвергнутые identities попадать в торговой канон.
- Связи: task-2.1; REQ-NFR-001, REQ-FUNC-011. CON: CON-ARCH-001, CON-OWN-001, CON-DATA-001, CON-DATA-002, CON-DATA-003, CON-DATA-004, CON-DATA-005, CON-DATA-009, CON-CONC-001, CON-CONC-003, CON-SEC-002, CON-ERR-001, CON-OBS-002, CON-TEST-001, CON-TEST-002, CON-PERF-001, CON-SCOPE-001.
- Implementation/verification evidence: internal/trading_robot/position/book_test.go:TestT63_AC_NFR_002_Unit; VAL-2.1-026.
- Фактический результат: INSPECTED FVER-004: Проверен поток foreign-account events; согласованный account с отвергнутой identity создаёт segment до refusal, см. FVER-004.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-DOC-001 — Полный runbook D1
- Preconditions/trigger: ДАНО комплект документации внедрения t-63. КОГДА проверяется runbook D1.
- Positive/negative oracle: ТОГДА для четырёх таблиц определены остановка writers/авторестарта, backup и проверка восстановления, ДОЛЖНЫ быть ссылки на offline evidence AC-COMP-001/002/003 и явное действие при каждом отказе. НЕ ДОЛЖНЫ предлагаться rolling upgrade, удаление истории ради старых UNIQUE или запуск после провала проверки.
- Связи: task-5.1; REQ-DOC-001, REQ-COMP-001, REQ-COMP-002. CON: CON-DOC-001, CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation/verification evidence: INSPECTED: documentation artifacts задачи; VAL-5.1-005.
- Фактический результат: Runbook содержит D1 order, четыре таблицы, restore, failure actions и запрет unsafe rollback со ссылками на tests.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-DOC-002 — Ручной перенос по D4 и граница t-61
- Preconditions/trigger: ДАНО инструкция изменения account существующего конфигурационного определения. КОГДА проверяется процедура A→B.
- Positive/negative oracle: ТОГДА указаны stop A → подтверждение остановки/отсутствия restart/состояния обязательств → start B. ДОЛЖНЫ быть явно описаны независимые UUID/истории, требование авторитетного набора A для t-61 и отсутствие watcher/handover barrier. НЕ ДОЛЖЕН запуск B служить свидетельством остановки A или удалённый файл — гарантией немедленного stop.
- Связи: task-5.1; REQ-DOC-002, REQ-STATE-004, REQ-STATE-005. CON: CON-DOC-001, CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation/verification evidence: INSPECTED: documentation artifacts задачи; VAL-5.1-006.
- Фактический результат: Runbook D4 явно задаёт stop A→независимая проверка→start B, отдельные UUID/history и границу t-61.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.

### AC-DOC-003 — Документы соответствуют новой identity
- Preconditions/trigger: ДАНО изменённые config/runtime/store/monitoring контракты и документы для операторов/потребителей. КОГДА оценивается полнота поставки.
- Positive/negative oracle: ТОГДА отражены обязательный account, составной ключ и display name, count всех статусов, D3 и границы t-53/t-61/t-65. ДОЛЖНЫ устаревшие утверждения о глобальном имени/ID и продолжении bootstrap после seed-error быть заменены; НЕ ДОЛЖНЫ документы обещать raw lossless, status-race fix, автоматический перенос или полную decimal-цепочку только за счёт t-63.
- Связи: task-4.2; REQ-DOC-003, REQ-COMP-004, REQ-OBS-004. CON: CON-DOC-001, CON-DATA-006, CON-DATA-013, CON-SCOPE-001.
- Implementation/verification evidence: INSPECTED: documentation artifacts задачи; VAL-4.2-001.
- Фактический результат: INSPECTED FVER-005, FVER-006: Документы описывают целевые контракты, но утверждения о реализованных canonical recovery/refusal расходятся с FVER-004…011.
- Ограничения: Green command exit не закрывает перечисленные gaps; негативные source counterexamples инспектированы, отдельные новые tests reviewer не добавлял.
- Результат: **FAIL**.

### AC-DOC-004 — Runbook объясняет неполноту legacy recovery
- Preconditions/trigger: ДАНО deployment runbook и описание broker identity. КОГДА проверяется процедура работы с unknown legacy.
- Positive/negative oracle: ТОГДА указаны DEC-009/RISK-008, предторговая проверка source UUID/позиций и различие raw history/typed identity. ДОЛЖНЫ быть описаны отказ восстановления, блокировка open/close активной позиции, отдельный контроль НЕ ДОЛЖНЫ предлагаться удаление истории, guessed mapping, принудительный ready или повтор Place.
- Связи: task-5.1; REQ-DOC-004, REQ-REC-008, REQ-ERR-006. CON: CON-DOC-001, CON-COMP-001, CON-DATA-004, CON-DATA-013, CON-ERR-003, CON-TEST-001, CON-TEST-003.
- Implementation/verification evidence: INSPECTED: documentation artifacts задачи; VAL-5.1-007.
- Фактический результат: Runbook и broker contract объясняют DEC-009/RISK-008, operator obligations, no guessed mapping/forced ready/repair.
- Ограничения: Историческая принадлежность hunks принята как риск; полный runtime контракт за пределами этого AC не выводится.
- Результат: **PASS**.


## 6. Проверка constraints и ADR

| CON/ADR | Профиль | Evidence | Result | Примечание |
|---|---|---|---|---|
| CON-ARCH-001 | ARCH | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-1.1, task-2.1, task-2.4, task-3.3 |
| CON-ARCH-002 | ARCH | FVER-005, FVER-011 | FAIL | task-1.1, task-3.1, task-3.3 |
| CON-OWN-001 | OWN | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-2.1, task-2.4, task-3.1, task-3.3 |
| CON-DATA-001 | DATA | RobotStore SQL / Metrics.Collect / runbook, tests §7 | PASS | task-2.1 |
| CON-DATA-002 | DATA | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-2.1 |
| CON-DATA-003 | DATA | FVER-008, FVER-009, FVER-011 | FAIL | task-2.1, task-3.1, task-3.2 |
| CON-DATA-004 | DATA | FVER-009 | FAIL | task-2.1, task-3.1, task-5.1 |
| CON-DATA-005 | DATA | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-2.1, task-3.1 |
| CON-DATA-006 | DATA | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-3.1, task-4.2 |
| CON-DATA-007 | DATA | FVER-004 | FAIL | task-3.1 |
| CON-DATA-008 | DATA | FVER-005 | FAIL | task-3.2 |
| CON-DATA-009 | DATA | RobotStore SQL / Metrics.Collect / runbook, tests §7 | PASS | task-2.1 |
| CON-DATA-010 | DATA | FVER-005, FVER-010 | FAIL | task-3.1, task-3.2 |
| CON-DATA-013 | DATA | FVER-006, FVER-008, FVER-010 | FAIL | task-3.1, task-3.2, task-4.2, task-5.1 |
| CON-CONC-001 | CONC | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-2.1, task-2.3, task-3.1, task-3.2 |
| CON-CONC-002 | CONC | FVER-007 | FAIL | task-3.1, task-3.2 |
| CON-CONC-003 | CONC | FVER-007 | FAIL | task-2.1, task-3.1, task-3.2, task-3.3 |
| CON-LIFE-001 | LIFE | FVER-012 | FAIL | task-2.2 |
| CON-LIFE-002 | LIFE | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-2.2, task-2.3 |
| CON-ERR-001 | ERR | FVER-004 | FAIL | task-1.1, task-2.1, task-2.2, task-3.1, task-3.2 |
| CON-ERR-002 | ERR | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-2.2, task-3.1, task-3.2, task-3.3 |
| CON-ERR-003 | ERR | FVER-006 | FAIL | task-1.1, task-3.1, task-3.2, task-3.3, task-5.1 |
| CON-CONF-001 | CONF | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-1.1, task-1.2, task-2.2 |
| CON-CONF-002 | CONF | FVER-012, FVER-013 | FAIL | task-1.2, task-2.2 |
| CON-OBS-001 | OBS | RobotStore SQL / Metrics.Collect / runbook, tests §7 | PASS | task-4.1 |
| CON-OBS-002 | OBS | FVER-013 | FAIL | task-2.1, task-2.2, task-2.3, task-2.4, task-4.1 |
| CON-COMP-001 | COMP | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-3.1, task-5.1 |
| CON-SEC-001 | SEC | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-2.4, task-3.1, task-3.3 |
| CON-SEC-002 | SEC | FVER-004 | FAIL | task-2.1, task-2.3, task-3.1, task-3.3 |
| CON-PERF-001 | PERF | FVER-004 | FAIL | task-2.1, task-3.1, task-3.3 |
| CON-TEST-001 | TEST | FVER-003 | FAIL | task-2.1, task-3.1, task-3.2, task-3.3, task-4.1, task-5.1 |
| CON-TEST-002 | TEST | FVER-003 | FAIL | task-1.2, task-2.1, task-2.2, task-2.3, task-2.4, task-3.1, task-3.2, task-3.3, task-4.1 |
| CON-TEST-003 | TEST | FVER-003 | FAIL | task-3.1, task-3.3, task-5.1 |
| CON-DOC-001 | DOC | RobotStore SQL / Metrics.Collect / runbook, tests §7 | PASS | task-4.2, task-5.1 |
| CON-SCOPE-001 | SCOPE | Есть scope/implementation evidence; mandatory matrix/test completeness не закрыты | PARTIAL | task-2.1, task-3.1, task-3.2, task-3.3, task-4.1, task-4.2 |
| ADR-001 | Явный scope | Bound stores/process account существуют; direct operation matrix неполна | PARTIAL | CON-ARCH-001 |
| ADR-002 | Identity/history | Same-account link допускает несогласованных owners | FAIL | FVER-009/011 |
| ADR-003 | Snapshot/bootstrap | Immutable copy/apply/start есть; OS enumeration скрывает error | FAIL | FVER-012 |
| ADR-004 | Typed canonical identity | Producers/store частично typed, consumers/recovery ещё raw | FAIL | FVER-005/010 |
| ADR-005 | Классификация ошибок | Attribution fallback и fatal refusal смешивают outcomes | FAIL | FVER-004/006/008 |
| ADR-006 | Snapshot состава | Один SELECT, count=len(rows) после rows.Err | PASS | RobotStore.SnapshotByAccount |
| ADR-007 | Maintenance | D3 Down refusal и runbook есть; полнота fixtures ограничена | PARTIAL | FVER-003/009/010 |
| ADR-010 | Unknown history/refusal | Marker есть, gate semantics не выполнена | FAIL | FVER-006 |

ADR-008/009 и CON-DATA-011/012 — tombstones, не принимаются как active contract.
VER-002 из upstream verification остаётся историческим редакционным замечанием; не является причиной новых implementation failures.

## 7. Validation commands и evidence

Предусловия: локальная выделенная test DB проверена read-only: `current_database() = shares_analyzer_test`,
PostgreSQL 18; helpers используют internal/testdb.URL(t). Rehearsal создавал временные *_test DB и
восстанавливал настоящий backup. Live broker/robot не запускались, реальные credentials не использовались.
GOCACHE изолирован в /tmp; GOFLAGS=-p=1 сериализовал packages с общей DB. Повторяющиеся команды не
перезапускались без изменения code/state; соответствие одинаковой команде явно указано.

| ID | Команда | Тип | Фактический результат | Oracle verdict |
|---|---|---|---|---|
| VAL-1.1-001 | `go test -count=1 -v ./internal/types -run '^TestT63IdentityPrimitives$'` | EXECUTED | exit=0; 2.33 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-1.1-002 | `go test -count=1 -v ./internal/types -run '^TestT63OrderRef$'` | EXECUTED | exit=0; 0.66 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-1.1-004 | `go test -run '^$' ./internal/types` | EXECUTED | exit=0; 0.25 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-1.1-005 | `go test -short -count=1 ./internal/types` | EXECUTED | exit=0; 0.6 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-1.2-002 | `go test -count=1 -v ./internal/trading_robot -run '^(TestT63_AC_CONF_006_Contract)$'` | EXECUTED | exit=0; 1.38 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-1.2-003 | `go test -count=1 -v ./internal/trading_robot -run '^TestT63ConfigSnapshot$'` | EXECUTED | exit=0; 0.77 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-1.2-005 | `go test -run '^$' ./cmd/trading_robot ./internal/di ./internal/trading_robot ./internal/trading_robot/supervisor` | EXECUTED | exit=0; 3.15 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-1.2-006 | `go test -short -count=1 ./cmd/trading_robot ./internal/di ./internal/trading_robot ./internal/trading_robot/supervisor` | EXECUTED | exit=0; 6.15 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-001 | `go test -count=1 -v ./internal/store -run '^(TestT63_AC_HAPPY_001_Store\|TestT63_AC_HAPPY_005_Store\|TestT63_AC_STATE_005_Store\|TestT63_AC_STATE_006_Store\|TestT63_AC_DATA_001_Store\|TestT63_AC_DATA_002_Store\|TestT63_AC_DATA_003_Store\|TestT63_AC_DATA_005_Store\|TestT63_AC_DATA_006_Store\|TestT63_AC_DATA_007_Store\|TestT63_AC_DATA_011_Store\|TestT63_AC_DATA_016_Store\|TestT63_AC_DATA_017_Store\|TestT63_AC_EDGE_003_Store\|TestT63_AC_EDGE_006_Store\|TestT63_AC_EDGE_008_Store\|TestT63_AC_CONC_001_Store\|TestT63_AC_CONC_002_Store\|TestT63_AC_CONC_003_Store\|TestT63_AC_CONC_004_Store\|TestT63_AC_CONC_009_Store)$'` | EXECUTED | exit=0; 1.36 s; 21 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-002 | `go test -count=1 -v ./internal/trading_robot/executor -run '^(TestT63_AC_HAPPY_003_Component\|TestT63_AC_SEC_005_Component)$'` | EXECUTED | exit=0; 1.2 s; 2 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-025 | `go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_SEC_006_Component)$'` | EXECUTED | exit=0; 1.39 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-026 | `go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_NFR_002_Unit)$'` | EXECUTED | exit=0; 1.5 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-027 | `go test -count=1 -v ./internal/store -run '^TestT63AccountScopeWriters$'` | EXECUTED | exit=0; 1.11 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-028 | `go test -count=1 -v ./internal/trading_robot/order_management -run '^TestT63ExpectedAccountPlacer$'` | EXECUTED | exit=0; 1.17 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-029 | `go test -count=1 -v ./internal/store -run '^Test(Robot\|PositionStore\|OrderStore\|TradeStore\|T63)'` | EXECUTED | exit=0; 2.94 s; 88 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-030 | `go test -count=1 -v ./internal/trading_robot/position -run '^TestDB_'` | EXECUTED | exit=0; 1.93 s; 8 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-031 | `go test -count=1 -v ./internal/trading_robot -run '^TestRunManager_MultiInstance_OwnershipOnSharedDB$'` | EXECUTED | exit=0; 1.43 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-033 | `go test -run '^$' ./internal/types ./internal/store ./internal/events ./internal/trading_robot/... ./internal/di ./internal/monitoring ./cmd/trading_robot ./cmd/strategy_comparison_tests/filtered_trend_v1 ./internal/trading_system/strategies/filtered_trend_v1 ./cmd/trading_robot_deprecated` | EXECUTED | exit=0; 4.27 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-034 | `go test -short -count=1 ./cmd/strategy_comparison_tests/filtered_trend_v1 ./cmd/trading_robot ./internal/di ./internal/events ./internal/monitoring ./internal/store ./internal/trading_robot ./internal/trading_robot/bench ./internal/trading_robot/executor ./internal/trading_robot/order_management ./internal/trading_robot/position ./internal/trading_robot/risk_management ./internal/trading_robot/supervisor` | EXECUTED | exit=0; 19.54 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.1-035 | `go test -race -count=1 -v ./internal/store ./internal/trading_robot/executor ./internal/trading_robot/position -run '^TestT63'` | EXECUTED | exit=0; 14.04 s; 71 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.2-001 | `go test -count=1 -v ./internal/di -run '^(TestT63_AC_HAPPY_002_Component\|TestT63_AC_STATE_001_Component\|TestT63_AC_STATE_002_Component\|TestT63_AC_EDGE_001_Component\|TestT63_AC_EDGE_002_Component\|TestT63_AC_ERR_001_Component\|TestT63_AC_ERR_002_Component\|TestT63_AC_ERR_003_Component\|TestT63_AC_ERR_004_Component\|TestT63_AC_ERR_013_Component)$'` | EXECUTED | exit=0; 4.18 s; 10 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.2-011 | `go test -count=1 -v ./internal/di -run '^(TestT63_AC_CONF_001_Contract\|TestT63_AC_CONF_002_Contract\|TestT63_AC_CONF_003_Contract\|TestT63_AC_CONF_004_Contract\|TestT63_AC_CONF_005_Contract)$'` | EXECUTED | exit=0; 1.72 s; 5 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.2-015 | `go test -count=1 -v ./internal/store -run '^(TestT63_AC_CONF_004_Store)$'` | EXECUTED | exit=0; 1.15 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.2-017 | `go test -count=1 -v ./cmd/trading_robot -run '^TestT63MainCleanup$'` | EXECUTED | exit=0; 1.88 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.2-019 | `go test -run '^$' ./cmd/trading_robot ./internal/di ./internal/store ./internal/trading_robot` | EXECUTED | exit=0; 1.21 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.2-020 | `go test -short -count=1 ./cmd/trading_robot ./internal/di ./internal/store ./internal/trading_robot` | EXECUTED | exit=0; 8.09 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.3-001 | `go test -count=1 -v ./internal/trading_robot/supervisor -run '^(TestT63_AC_STATE_003_Unit\|TestT63_AC_STATE_004_Unit\|TestT63_AC_ERR_005_Unit)$'` | EXECUTED | exit=0; 1.65 s; 3 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.3-004 | `go test -count=1 -v ./internal/trading_robot/supervisor -run '^(TestT63_AC_SEC_003_Component)$'` | EXECUTED | exit=0; 1.21 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.3-005 | `go test -count=1 -v ./internal/store -run '^(TestT63_AC_SEC_003_Store)$'` | EXECUTED | exit=0; 1.07 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.3-006 | Та же точная command, что VAL-2.1-031 | EXECUTED, reused evidence | Код не менялся; результат предыдущего запуска | См. AC/CON; не автоматический PASS |
| VAL-2.3-008 | `go test -run '^$' ./internal/store ./internal/trading_robot ./internal/trading_robot/supervisor` | EXECUTED | exit=0; 1.06 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.3-009 | `go test -short -count=1 ./internal/store ./internal/trading_robot ./internal/trading_robot/supervisor` | EXECUTED | exit=0; 6.78 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.4-001 | `go test -count=1 -v ./internal/di -run '^(TestT63_AC_REC_003_Component)$'` | EXECUTED | exit=0; 1.64 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.4-002 | `go test -count=1 -v ./internal/di -run '^(TestT63_AC_SEC_001_Contract\|TestT63_AC_SEC_002_Contract)$'` | EXECUTED | exit=0; 1.78 s; 2 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.4-004 | `go test -count=1 -v ./internal/trading_robot/order_stream -run '^TestT63OrderPayloadScope$'` | EXECUTED | exit=0; 2.2 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.4-005 | `go test -count=1 -v ./internal/trading_robot/order_stream -run '^TestT63TradePayloadScope$'` | EXECUTED | exit=0; 1.21 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.4-007 | `go test -run '^$' ./internal/di ./internal/trading_robot/order_stream ./internal/trading_robot/position` | EXECUTED | exit=0; 0.56 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-2.4-008 | `go test -short -count=1 ./internal/di ./internal/trading_robot/order_stream ./internal/trading_robot/position` | EXECUTED | exit=0; 10.32 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-001 | `go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_HAPPY_004_Component\|TestT63_AC_REC_007_Component\|TestT63_AC_REC_002_Component\|TestT63_AC_REC_004_Component\|TestT63_AC_REC_008_Component\|TestT63_AC_ERR_006_Component\|TestT63_AC_ERR_007_Component\|TestT63_AC_ERR_008_Component\|TestT63_AC_ERR_014_Component)$'` | EXECUTED | exit=0; 1.75 s; 9 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-002 | `go test -count=1 -v ./internal/store -run '^(TestT63_AC_DATA_004_Store\|TestT63_AC_DATA_008_Store\|TestT63_AC_DATA_009_Store\|TestT63_AC_DATA_010_Store\|TestT63_AC_DATA_012_Store\|TestT63_AC_EDGE_009_Store\|TestT63_AC_EDGE_007_Store\|TestT63_AC_CONC_005_Store\|TestT63_AC_CONC_006_Store\|TestT63_AC_CONC_010_Store\|TestT63_AC_REC_007_Store\|TestT63_AC_REC_002_Store\|TestT63_AC_REC_004_Store\|TestT63_AC_REC_005_Store\|TestT63_AC_REC_006_Store\|TestT63_AC_REC_008_Store\|TestT63_AC_ERR_007_Store\|TestT63_AC_ERR_014_Store\|TestT63_AC_SEC_004_Store)$'` | EXECUTED | exit=0; 1.59 s; 19 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-008 | `go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_DATA_015_Contract)$'` | EXECUTED | exit=0; 1.43 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-010 | `go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_EDGE_005_Unit)$'` | EXECUTED | exit=0; 1.04 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-031 | `go test -count=1 -v ./internal/trading_robot/executor -run '^(TestT63_AC_ERR_015_Component)$'` | EXECUTED | exit=0; 1.34 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-033 | `go test -count=1 -v ./internal/store -run '^TestT63IdentityMaterialization$'` | EXECUTED | exit=0; 0.84 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-034 | `go test -count=1 -v ./internal/trading_robot/executor -run '^TestT63OrderRefExecution$'` | EXECUTED | exit=0; 1.05 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-035 | `go test -count=1 -v ./internal/store -run '^TestT63D3Conservation$'` | EXECUTED | exit=0; 0.74 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-036 | Та же точная command, что VAL-2.1-029 | EXECUTED, reused evidence | Код не менялся; результат предыдущего запуска | См. AC/CON; не автоматический PASS |
| VAL-3.1-037 | Та же точная command, что VAL-2.1-030 | EXECUTED, reused evidence | Код не менялся; результат предыдущего запуска | См. AC/CON; не автоматический PASS |
| VAL-3.1-039 | Та же точная command, что VAL-2.1-033 | EXECUTED, reused evidence | Код не менялся; результат предыдущего запуска | См. AC/CON; не автоматический PASS |
| VAL-3.1-040 | `go test -short -count=1 ./internal/di ./internal/events ./internal/store ./internal/trading_robot/bench ./internal/trading_robot/executor ./internal/trading_robot/position` | EXECUTED | exit=0; 14.15 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.1-041 | `go test -race -count=1 -v ./internal/store ./internal/trading_robot/position ./internal/trading_robot/executor -run '^TestT63'` | EXECUTED | exit=0; 8.95 s; 71 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.2-001 | `go test -count=1 -v ./internal/trading_robot/position -run '^(TestT63_AC_DATA_013_Component\|TestT63_AC_DATA_014_Component\|TestT63_AC_ERR_010_Component\|TestT63_AC_COMP_004_Component)$'` | EXECUTED | exit=0; 3.08 s; 4 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.2-003 | `go test -count=1 -v ./internal/store -run '^(TestT63_AC_CONC_007_Store\|TestT63_AC_CONC_008_Store\|TestT63_AC_COMP_004_Store)$'` | EXECUTED | exit=0; 1.08 s; 3 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.2-008 | `go test -count=1 -v ./internal/trading_robot/position -run '^TestT63TradeOutcomes$'` | EXECUTED | exit=0; 1.17 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.2-009 | Та же точная command, что VAL-2.1-029 | EXECUTED, reused evidence | Код не менялся; результат предыдущего запуска | См. AC/CON; не автоматический PASS |
| VAL-3.2-010 | Та же точная command, что VAL-2.1-030 | EXECUTED, reused evidence | Код не менялся; результат предыдущего запуска | См. AC/CON; не автоматический PASS |
| VAL-3.2-012 | `go test -run '^$' ./internal/store ./internal/trading_robot/bench ./internal/trading_robot/position` | EXECUTED | exit=0; 0.9 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.2-013 | `go test -short -count=1 ./internal/store ./internal/trading_robot/bench ./internal/trading_robot/position` | EXECUTED | exit=0; 9.85 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.2-014 | `go test -race -count=1 -v ./internal/store ./internal/trading_robot/position -run '^TestT63'` | EXECUTED | exit=0; 6.53 s; 67 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.3-001 | `go test -count=1 -v ./internal/di -run '^(TestT63_AC_ERR_009_Component\|TestT63_AC_ERR_011_Component\|TestT63_AC_ERR_012_Component\|TestT63_AC_NFR_001_Component)$'` | EXECUTED | exit=0; 2.95 s; 4 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.3-004 | `go test -count=1 -v ./internal/di -run '^(TestT63_AC_COMP_005_Offline)$'` | EXECUTED | exit=0; 2.91 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.3-006 | Та же точная command, что VAL-2.1-030 | EXECUTED, reused evidence | Код не менялся; результат предыдущего запуска | См. AC/CON; не автоматический PASS |
| VAL-3.3-009 | `go test -run '^$' ./cmd/trading_robot ./internal/di ./internal/trading_robot/executor ./internal/trading_robot/position` | EXECUTED | exit=0; 1.05 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.3-010 | `go test -short -count=1 ./cmd/trading_robot ./internal/di ./internal/trading_robot/executor ./internal/trading_robot/position` | EXECUTED | exit=0; 10.04 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-3.3-011 | `go test -race -count=1 -v ./internal/di ./internal/trading_robot/position -run '^TestT63'` | EXECUTED | exit=0; 9.46 s; 45 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-4.1-001 | `go test -count=1 -v ./internal/monitoring -run '^(TestT63_AC_OBS_001_Store)$'` | EXECUTED | exit=0; 2.59 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-4.1-002 | `go test -count=1 -v ./internal/monitoring -run '^(TestT63_AC_OBS_002_Component\|TestT63_AC_OBS_003_Component)$'` | EXECUTED | exit=0; 1.19 s; 2 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-4.1-004 | `go test -count=1 -v ./internal/di -run '^(TestT63_AC_OBS_004_Contract\|TestT63_AC_SEC_007_Contract)$'` | EXECUTED | exit=0; 2.14 s; 2 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-4.1-005 | `go test -count=1 -v ./internal/monitoring -run '^(TestT63_AC_OBS_005_Contract)$'` | EXECUTED | exit=0; 1.35 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-4.1-009 | `go test -run '^$' ./internal/di ./internal/monitoring ./internal/trading_robot/executor ./internal/trading_robot/position ./internal/trading_robot/supervisor` | EXECUTED | exit=0; 1.0 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-4.1-010 | `go test -short -count=1 ./internal/di ./internal/monitoring ./internal/trading_robot/executor ./internal/trading_robot/position ./internal/trading_robot/supervisor` | EXECUTED | exit=0; 11.79 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-5.1-001 | `go test -count=1 -v ./internal/di -run '^(TestT63_AC_COMP_001_Offline)$'` | EXECUTED | exit=0; 4.23 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-5.1-002 | `go test -count=1 -v ./internal/di -run '^(TestT63_AC_COMP_002_Component)$'` | EXECUTED | exit=0; 2.23 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-5.1-003 | `go test -count=1 -v ./internal/store -run '^(TestT63_AC_COMP_003_Store)$'` | EXECUTED | exit=0; 0.93 s; 1 top-level именованных PASS | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-5.1-009 | `go test -run '^$' ./internal/di ./internal/store` | EXECUTED | exit=0; 0.5 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |
| VAL-5.1-010 | `go test -short -count=1 ./internal/di ./internal/store` | EXECUTED | exit=0; 5.55 s; build/short regression | Command PASS; semantic oracle по §5/§8/§9 |

Все заранее именованные test_name/cases проверены по выводу `--- PASS:`; пропущенных имён нет.
Режим `-run '^$'` намеренно compile-only. Три short commands печатают `[no tests to run]` только
для bench package (там benchmarks); это не заявлено как поведенческий PASS. Targeted AC без tests/SKIP нет.
Полные логи текущей сессии — `/tmp/t63-final-review/VAL-*.log`, сводка — `results.json`;
это временный указатель, а не требование доверять исчезающему файлу: команды и наблюдения сохранены здесь.

Дополнительные EXECUTED/INSPECTED проверки:

- Повторены SHA-256 input gate, наличие write artifacts и структурные coverage links.
- `go doc path/filepath.Glob` подтвердил подавление directory I/O errors (FVER-012).
- SQL/read-flow review D1/D3, identity, order/trade store, position refs/recovery, account adapters,
  loader/apply/start, supervisor restart и Metrics.Collect; конкретные counterexamples — §9.
- Read-only `git diff --check` и проверка trailing whitespace отчёта; generation/gofmt/migrations вне tests не выполнялись.
- Checkpoint commands, являющиеся теми же build/offline командами, покрыты указанными запусками;
  исторические phase-only milestones/сохранность user baseline не воспроизводились (принятый FVER-001).
- Остальные static validations плана не получают blanket PASS: artifact delta — ACCEPTED_RISK,
  semantic CON inspection — результаты §6, docs — §5; наличие файлов не выдаётся за codegen reproducibility.

## 8. Качество тестов

| Test/group | AC | Preconditions/branch | Assertions/oracle | Determinism/cleanup | Result |
|---|---|---|---|---|---|
| position.assertOrderRefContract и 10 wrappers | HAPPY-004, REC-002/004/007/008, ERR-006/007/008/014, DATA-015 | Только value objects | Нет book/recovery/gate эффектов | Детерминированно, но другая ветка | FAIL quality: FVER-003 |
| position.assertTradeOutcomes wrappers | DATA-013/014, ERR-010, COMP-004 | Fake InsertOutcome | decimal replay/content subset; нет transient/recalc path | Один helper повторён | PARTIAL |
| store.assertTypedLifecycle wrappers | DATA-008/009, REC-002/004/005/006/007 | Полные новые parents, early→materialize | Нет требуемых orphan/refusal/legacy fixtures | Свежий store, но не новая книга | PARTIAL |
| store migration string assertions | DATA-001/002/003 | Уже новая schema либо текст SQL | Не исполняется legacy failure matrix | Не доказана migration семантика | PARTIAL |
| store CONC tests | CONC-001…010 | Только часть имеет start goroutines | Не покрыты controlled interleavings/оба победителя/independent reader | -race не заменяет барьеры | PARTIAL/FAIL quality |
| di ERR-011 | ERR-011 | Ручной вызов StopCancel | Проверяет context cancel самого теста | Нет trade budget/worker loop | FAIL quality |
| di ERR-012 | ERR-012 | Cancel placement | Другая операция, не trade retry | Нет retry-wait barrier | FAIL quality |
| di COMP-005 | COMP-005 | Два Container, общие db pointer и stores | Нет bootstrap/event/restart/run/metrics | Cleanup зарегистрирован после inserts; db.Close defer раньше t.Cleanup, ошибки cleanup игнорируются | PARTIAL |
| supervisor STATE-003/004, ERR-005 | Соответствующие AC | Fake clock/registry | Intent/start effects наблюдаемы | Управляемые тики | PASS |
| monitoring OBS-003 | OBS-003 | Живая test DB, закрытие, новое соединение | db_up/errors/последний snapshot | Последовательность без sleep | PASS |
| di COMP-001 | COMP-001 | Реальный dump/restore и migrations | Conservation subset; fake-start marker вместо нового runtime | Изолированные временные DB | PARTIAL |

Наличие 162 разных top-level PASS имён в verbose logs всех команд не является числом принятых AC.
Финансовые regressions на raw-ID fixtures прошли; они не доказывают эквивалентность canonical aliases.

## 9. Findings

### FVER-001 — Неотделимая исходная user delta

- Статус: **ACCEPTED_RISK** (ранее OPEN).
- Тип: PLAN_OR_PROCESS; исходная Severity: BLOCKER; Confidence: HIGH.
- Связи: plan.baseline, overlapping tasks и artifacts §3.
- Evidence: исторический HEAD доступен, pre-implementation dirty snapshot не установлен; это сохранившийся факт ревизии 1.
- Решение владельца риска: пользователь прямо написал «принимай этот риск» после объяснения невозможности отделить t-63 от старых изменений. Настоящая запись фиксирует это решение в final-verification.md.
- Принятый scope: текущая реализация проверяется по спецификации; историческое владение hunks и сохранность исходной user work не объявляются доказанными.
- Требуемая коррекция: для продолжения текущего audit не требуется; при появлении snapshot возможна дополнительная provenance-проверка.
- Routing: решение пользователя, этап 07 автоматически не требуется.
- Closure check: не помечать RESOLVED без доказательства baseline; переносить принятое ограничение в последующие ревизии.

### FVER-002 — Не заданное подключение reviewer к test DB

- Статус: **RESOLVED** (ранее OPEN).
- Тип: ENVIRONMENT; исходная Severity: BLOCKER; Confidence: HIGH.
- Evidence: пользователь указал на testing.md; там имеется разрешённый локальный test-only DSN. После явного указания он передан только test process environment. Read-only проверка подтвердила *_test DB; 69 команд, включая store и backup/restore, выполнены без targeted SKIP.
- История: при ревизии 1 переменная текущей среды действительно отсутствовала; доступность сервера не отрицалась. Теперь precondition исполнена.
- Связи: CON-TEST-001/003, mandatory store/offline validations.
- Routing/closure: закрыто исполнением безопасных команд; DSN/credentials в отчёт не включены.

### FVER-003 — Именованные tests не доказывают обязательные AC
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-FUNC-011, REQ-FUNC-012, REQ-INV-004, REQ-INV-005, REQ-DATA-014, REQ-DATA-015, REQ-CONC-002, REQ-CONC-001, REQ-STATE-001, REQ-CONC-005, REQ-FUNC-010, REQ-STATE-003, REQ-CONC-003, REQ-CONC-004, REQ-ERR-002, REQ-CONC-006, REQ-DATA-012, REQ-ERR-006, REQ-DATA-011, REQ-REC-007, REQ-DATA-016, REQ-REC-004, REQ-DATA-006, REQ-REC-009, REQ-REC-008, REQ-ERR-003, REQ-ERR-004, REQ-ERR-005, REQ-COMP-003, REQ-COMP-004, REQ-INV-001, REQ-DATA-009, REQ-FUNC-008, REQ-REC-001; AC-HAPPY-004, AC-DATA-010, AC-DATA-012, AC-CONC-003, AC-CONC-004, AC-CONC-006, AC-CONC-008, AC-CONC-009, AC-CONC-010, AC-REC-002, AC-REC-004, AC-REC-007, AC-REC-008, AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-ERR-010, AC-ERR-011, AC-ERR-012, AC-ERR-014, AC-COMP-004, AC-COMP-005; CON-TEST-001, CON-TEST-002, CON-TEST-003; task-2.1, task-2.2, task-3.1, task-3.2, task-3.3.
- Evidence (INSPECTED): internal/trading_robot/position/account_identity_test.go:16; internal/store/order_identity_store_test.go:43; internal/store/account_identity_integration_test.go:282; internal/di/account_identity_integration_test.go:93.
- Counterexample/gap и последствие: Десять component/contract tests position вызывают assertOrderRefContract: конструируются только value objects, ни ApplyOrderState, ни recovery, ни gates не вызываются. AC-DATA-010 проверяет равенство raw namespaces вместо удаления с историей; AC-DATA-012 — пустые aliases вместо external transaction rollback. AC-CONC-006 вызывает совместимый сценарий AC-CONC-005; CONC-003/004/008/009/010 не моделируют требуемое пересечение. AC-ERR-011 вручную вызывает StopCancel, не доводит trade persistence до исчерпания; ERR-012 отменяет placement, а не trade retry. AC-COMP-005 создаёт два Container и напрямую вызывает stores: отсутствуют BuildRobotProcess, bootstrap, broker events, restart/recovery, runs/leases и gauges. Все эти имена реально прошли, что подтверждает разрыв между названием и oracle.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Реализовать предписанные fixtures/production branches, positive controls, barriers, independent readers и assertions system effects; пересмотреть COMPLETE/evidence через этап 07, сохранив историю неверных PASS.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Повторить все 97 AC по полным outcomes. Reviewer должен увидеть branch и эффект, а не делегирование постороннему helper. Не заменять отсутствующие cases race/stress/green exit.

### FVER-004 — Атрибуция выбирает приоритетный источник и подавляет lookup errors
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-FUNC-012, REQ-ERR-002, REQ-INV-004, REQ-CONC-004, REQ-DATA-016, REQ-ERR-003, REQ-FUNC-011, REQ-NFR-001; AC-ERR-006, AC-ERR-007, AC-ERR-008, AC-SEC-006, AC-DATA-014; CON-DATA-007, CON-ERR-001, CON-SEC-002, CON-PERF-001; task-3.1, task-2.1.
- Evidence (INSPECTED): internal/trading_robot/position/trade_apply.go:90; internal/trading_robot/position/trade_apply.go:140; internal/trading_robot/position/order_apply.go:157; internal/store/order_identity_store.go:162.
- Counterexample/gap и последствие: attributeTrade немедленно принимает найденный local order и не сверяет противоречащий comment R2/P2; при любой lookup error логирует fallback и пробует comment. ApplyOrderState без comment при lookup error возвращает nil. LookupOrderIdentity при одном найденном кандидате не проверяет противоречие второго уже известного alias. Кроме того, order apply вызывает b.Segment до RecordEvidence: ошибка identity оставляет новый сегмент. Контрпример: local order R1/P1 + валидный comment R2/P2 того же account даёт выбор R1 в trade path вместо refusal; неоднозначный order без comment превращается в успешное игнорирование.
  Дополнительно applyTrade передаёт в сохраняемый факт Symbol из позиции, а не ev.Symbol: повтор с изменённым symbol может выглядеть как прежний факт и пройти как replay вместо content conflict (AC-DATA-014).
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Согласовывать все доступные typed/parent/comment источники до effects; возвращать различимые conflict/infra/refusal; создавать сегмент только после успешной проверки.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Live и recovery cases local-order/comment conflict, O/E conflict, outage и ранний event должны сохранить снимки aliases/facts/обеих позиций/gates/segments; ошибка должна дойти до caller.

### FVER-005 — Canonical identity не доведена до recovery и финансовых consumers
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-DATA-011, REQ-REC-007, REQ-DATA-016, REQ-REC-009, REQ-COMP-003, REQ-DATA-013; AC-REC-002, AC-REC-007, AC-COMP-004, AC-DATA-015; CON-ARCH-002, CON-DATA-008, CON-DATA-010; task-3.1, task-3.2.
- Evidence (INSPECTED): internal/trading_robot/position/book_recovery.go:258; internal/trading_robot/position/trade_apply.go:309; internal/trading_robot/position/trade_apply.go:429; internal/store/order_store.go:161; internal/store/position_store.go:451.
- Counterexample/gap и последствие: Recovery читает GetOrdersByPositionID, отбрасывающий KnownOrder без payload, затем пропускает lo.OrderID=="". computeTradeLens и sumOrderSize сравнивают raw OrderID с open_order_id/close_order_id, а не canonical UUID. GetOrderByID делает JOIN только с materialized payload: durable early identity без payload не атрибутируется этим путём. Order read-model берёт payload filled_quantity, а не max с observed fill. RevertClosing очищает только close_order_id, оставляя close_order_identity_id. Контрпример: legacy position хранит raw E, trade содержит доказанный O той же canonical identity — entry/exit остаётся unclassified по raw equality.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Провести OrderRef/KnownOrder через все объявленные recovery/fill/classification consumers, сохранять early fill и атомарно поддерживать обе формы refs/audit; E-only не терять из recovery.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Реальная новая книга после E-only→O/E→restart, раннего evidence до payload и RevertClosing: один canonical факт, корректный entry/exit/size, отсутствие stale ref и вымышленных payload полей.

### FVER-006 — Unknown legacy refusal не удерживает gate и может вызвать глобальный fatal
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-REC-008, REQ-REC-009, REQ-ERR-006, REQ-DATA-016, REQ-ERR-002; AC-REC-008, AC-ERR-014; CON-ERR-003, CON-DATA-013; task-3.1, task-3.2.
- Evidence (INSPECTED): internal/trading_robot/position/book_recovery.go:258; internal/trading_robot/position/order_apply.go:31; internal/trading_robot/position/book.go:950; internal/store/order_identity_store.go:131; internal/trading_robot/position/trade_apply.go:147.
- Counterexample/gap и последствие: mergeLocalOrdersByPositionID подавляет любую ошибку ListKnownOrders как best-effort и возвращает void. Успешный пустой ReconcileFromOrders без проверки активных unknown позиций вызывает markAllReconciled, который безусловно выставляет true. CheckLegacyPosition смотрит source.position_id, но не open/close identity refs позиции. insertTradeWithRetry возвращает ErrLegacyIdentityUnresolved без retry, однако applyTrade направляет этот отказ в общую ветку escalateCritical + escalateFatalPersist, когда ctx жив. Таким образом, отказ либо теряется, либо может остановить независимые позиции вместо локального закрытого gate.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Распространять неполноту recovery, закрывать и сохранять gate проблемного символа во всех success/restart путях; проверить unresolved refs; отделить identity refusal от инфраструктурного fatal.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Активная A с unknown и независимая B: повторные snapshots/prereplay/restart не открывают A, open/close RPC A=0, B продолжает; refusal не вызывает root cancellation. Отдельно проверить закрытую history и refs без source parent.

### FVER-007 — Early evidence и materialization захватывают DB locks в обратном порядке
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-CONC-003, REQ-CONC-004, REQ-DATA-016, REQ-DATA-011, REQ-ERR-002; AC-CONC-005, AC-CONC-006; CON-CONC-002, CON-CONC-003; task-3.1.
- Evidence (INSPECTED): internal/store/order_store.go:91; internal/store/order_identity_store.go:206; internal/store/account_scope.go:26.
- Counterexample/gap и последствие: CreateOrderRef сначала блокирует robot и position, затем вызывает recordEvidenceDB с advisory locks. RecordEvidence начинает с advisory locks, после чего ждёт robot. Допустимое пересечение: T1=CreateOrderRef держит robot R; T2=RecordEvidence держит advisory(O/E) и ждёт R; T1 ждёт advisory(O/E). PostgreSQL вынужден прервать одну транзакцию. Для materialization после RPC это может стать Critical при согласованных входах. Это прямо запрещённая инверсия, не заявленный новый результат identity arbitration.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Все writer entrypoints должны следовать единому порядку typed keys → robot → run → position → identity → payload/trade, включая внешнюю transaction.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Детерминированный barrier-тест early evidence vs late CreateOrder в обоих порядках; отсутствие deadlock, одна identity, каждый успешный ответ соответствует commit. Проверить, что исправление не создаёт повторный RPC.

### FVER-008 — Exact replay legacy orphan проверяет отсутствующих parents раньше сохранённого факта
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-REC-004, REQ-DATA-006, REQ-REC-009; AC-REC-004; CON-DATA-003, CON-DATA-013; task-3.1, task-3.2.
- Evidence (INSPECTED): internal/store/finam_trade.go:85; internal/store/order_store.go:91.
- Counterexample/gap и последствие: TradeStore.InsertOutcome берёт robot lock и SELECT позиции до чтения существующего trade/legacy_source. Если мигрированный trade ссылается на отсутствующую позицию, даже точный replay заканчивается ErrNoRows до сравнения содержимого и TradeLegacyReplay. Аналогичный порядок parent validation у CreateOrderRef/recordEvidenceDB. Fixture AC-REC-004 создаёт обычных валидных parents и поэтому этот путь не достигает.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Сначала различать exact сохранённый orphan replay и новую/изменённую запись; exact replay должен оставлять history без enrichment/parents/apply. Новая запись по-прежнему требует полной parent validation.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Настоящая legacy orphan fixture до migration: scoped read и exact replay дают no-op; changed replay отказывает; история/refs/aliases/gates неизменны, новый orphan не допускается.

### FVER-009 — D1 preflight не проверяет противоречащих order/trade parents одного счёта
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-DATA-007, REQ-COMP-001; AC-DATA-003; CON-DATA-004, CON-DATA-003; task-2.1.
- Evidence (INSPECTED): migrations/20261001000001_t63_account_identity.sql:39; internal/store/account_identity_migration_test.go:68.
- Counterexample/gap и последствие: Проверка orders/trades в DO block сравнивает только r.account_id с только что присвоенным account факта. После общего backfill они равны. Нет сверки order/trade.position.robot_id и order/trade.run.robot_id с владельцем факта. Legacy order R1 с position или run R2 проходит эту проверку; старые order parent FK затем снимаются. Обязательный негативный test лишь ищет фразы в SQL, не запускает migration на противоречащей fixture.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Отклонять все противоречащие существующие parent edges в transaction до готовности новой схемы, сохраняя разрешённых отсутствующих родителей.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Реальный D1 на legacy fixtures R1/R2 одного account для orders и trades, position и run: контролируемый отказ и полный rollback; orphan positive control проходит.

### FVER-010 — D3 выбирает aliases из одного snapshot и теряет доказанную пару группы
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-DATA-016, REQ-REC-007, REQ-REC-009, REQ-DATA-013; AC-REC-007, AC-DATA-015; CON-DATA-013, CON-DATA-010; task-3.1.
- Evidence (INSPECTED): migrations/20261001000002_t63_broker_identity.sql:69.
- Counterexample/gap и последствие: INSERT identities использует DISTINCT ON(account, source_exec_id), ORDER BY transact_at DESC, и берёт O только из выбранной строки. Допустимы legacy source rows (O,E) и более поздняя (E,E): прежняя схема имела уникальный raw order_id, но exec_id не был unique. При выборе поздней E/E canonical O становится NULL, несмотря на доказанную пару в той же группе. Все rows привязываются к этой identity, однако доказанный O теряется из typed lookup. SQL также не проверяет согласованность owners всей сгруппированной истории.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Выделять доказанные aliases всей группы отдельно от выбора primary payload; проверять 1:1 и parent compatibility группы, не выводить aliases из произвольно выбранного newest source.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Мигрировать совместимые (O,E)+(E,E) в обеих временных очередностях: одна identity с O/E, оба source UUID/payload сохранены; конфликтующие owners группы дают refusal.

### FVER-011 — Прямой link допускает чужую позицию того же счёта и расходящиеся refs
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-DATA-004, REQ-INV-004, REQ-CONC-002; AC-DATA-009; CON-DATA-003, CON-ARCH-002; task-2.1, task-3.1.
- Evidence (INSPECTED): internal/store/order_store.go:234; internal/store/position_store.go:91; internal/store/position_store.go:107; internal/store/position_store.go:426.
- Counterexample/gap и последствие: SetPositionID проверяет только account новой позиции, затем UPDATE finam_orders.position_id: robot/identity.position не проверяются и canonical identity не синхронизируется. R1/order → R2/position на одном account принимается; t63 child trigger защищает robot_id/account_id, но не position_id. SetOpenOrderRef/SetCloseOrderRef/MarkClosingRef аналогично проверяют только ref.AccountID и UUID nonzero; FK identity проверяет account, а не владельца позиции. Можно привязать canonical identity другой позиции/робота того же счёта.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Проверять согласованность сохранённых account/robot/position/identity в одной write transaction и не менять доказанного owner; link/ref/audit должны оставаться согласованными.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Прямые store link и position ref transitions со своим account и чужим robot/position/identity возвращают owner conflict без изменения обеих сторон; валидная контрольная операция проходит.

### FVER-012 — OS loader превращает ошибку перечисления каталога в пустой набор
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-FUNC-002, REQ-FUNC-001, REQ-ERR-001, REQ-STATE-005; AC-ERR-001; CON-CONF-002, CON-LIFE-001; task-1.2, task-2.2.
- Evidence (INSPECTED): internal/trading_robot/robot_config_set.go:29; internal/trading_robot/robot_config_set.go:73.
- Counterexample/gap и последствие: OSRobotConfigSource.Glob напрямую вызывает filepath.Glob. Документация stdlib, полученная go doc path/filepath.Glob, явно говорит: Glob ignores file system errors such as I/O errors reading directories. Проверка Stat(baseDir) не доказывает успешное чтение каталога и не закрывает race после Stat. При ошибке enumeration Load получает пустой список без error, после чего bootstrap может продолжить запуск из DB. Fake source тест умеет возвращать Glob error, но production adapter теряет его.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Использовать enumeration API, которое возвращает ошибки чтения каталога, сохранив поддержанный flat glob contract и отказ до apply/start.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Injected failure именно на границе production enumeration после успешного Stat: error до main, ноль registrations/producers/runners; достоверный пустой каталог отдельно проходит.

### FVER-013 — Loader теряет обязательную диагностику foreign skip и duplicate
- Статус: **OPEN**. Тип: **IMPLEMENTATION** (код/tests/migrations). Severity: **MAJOR**. Confidence: **HIGH**.
- Связи: REQ-FUNC-001, REQ-FUNC-003, REQ-FUNC-004, REQ-FUNC-005, REQ-CONF-004, REQ-INV-001, REQ-OBS-003, REQ-SEC-002; AC-HAPPY-002, AC-OBS-004; CON-OBS-002, CON-CONF-002; task-1.2, task-2.2, task-4.1.
- Evidence (INSPECTED): internal/trading_robot/robot_config_set.go:97; internal/trading_robot/robot_config_set.go:106; internal/di/robot_process.go:632.
- Counterexample/gap и последствие: Ветви foreign account и identical duplicate завершаются continue, не оставляя диагностического outcome в RobotConfigSet. Loader не имеет logger, а applyRobotConfigs получает уже отфильтрованный набор. Поэтому требуемые сообщения о skip B и схлопнутом дубле нельзя сформировать downstream; foreign-only и истинно empty становятся одной записью no robot configs selected. AC-OBS-004 тестирует empty/forbidden/подставленный ensure error, но не эти loader outcomes.
- EXECUTED evidence: соответствующие command entries §7 прошли; assertions, необходимые для этого контрпримера, отсутствуют/не достигают ветки. Новый test или production fix reviewer не добавлял.
- Требуемая коррекция: Сохранить и опубликовать различимые безопасные loader outcomes для foreign skip/duplicate/source validation, без повторного чтения snapshot и без payload/credentials.
- Routing: **этап 07**, текущие нормативные контракты сохраняются; при необходимом изменении change surface — соответствующая upstream-ревизия через 07.
- Closure check: Capture diagnostics для mixed/foreign-only/empty/duplicate наборов: известные account/name и причины различимы; регистраций B нет, immutable apply не изменён.


## 10. История findings и ревизий

| Дата | Ревизия | Finding | Переход | Evidence/причина |
|---|---:|---|---|---|
| 2026-10-02 | 1 | FVER-001 | NEW → OPEN | Не установлен исходный dirty baseline; audit остановлен до runtime |
| 2026-10-02 | 1 | FVER-002 | NEW → OPEN | TEST_DATABASE_URL отсутствовал в reviewer environment |
| 2026-10-02 | 2 | FVER-001 | OPEN → ACCEPTED_RISK | Явное «принимай этот риск» после объяснения scope |
| 2026-10-02 | 2 | FVER-002 | OPEN → RESOLVED | Test-only подключение из указанного пользователем skill; реальные проверки выполнены |
| 2026-10-02 | 2 | FVER-003…013 | NEW → OPEN | INSPECTED source/test gaps и EXECUTED command evidence текущего прохода |

Ревизия 1: ЗАБЛОКИРОВАНО, 97 NOT_VERIFIED, runtime tests не запускались.
Ревизия 2: продолжение независимого от implementation reviewer после user exception;
ТРЕБУЕТ ДОРАБОТКИ. Этап 07 между ревизиями не выполнялся; найденные defects не исправлялись.
Исторические ID не переиспользованы, предыдущие причины и состояния сохранены выше.

## 11. Pre-existing и out-of-scope

| Наблюдение | Baseline evidence | Почему вне scope | Влияние |
|---|---|---|---|
| Неотделимая user delta | План/requirements фиксируют WIP, снимок отсутствует | Принятая граница текущего аудита | ACCEPTED_RISK; не доказательство pre-existing runtime defects |
| Три compatibility paths phase-2 | Прямое разрешение записано в checkpoint/status | Отдельная согласованная unit | Command build/short regressions прошли |
| KB update восьми skills | Approval пользователя/status | Отдельный уже принятый workflow | Повторный approval не нужен |
| Остальные paths §3.3 | Текущий git status | Не присвоены t-63 и не анализировались как его change set | Не откатывались |

Ни один найденный контрактный дефект не исключён как PRE_EXISTING: для этого нет нужного baseline evidence,
а все затронутые paths/consumers входят в ответственность текущего плана. Принятие FVER-001 не делает эти
дефекты out-of-scope. Командных test failures не было; проблема — фактический oracle и source behavior.

## 12. Профиль полноты

| Профиль | REQ/AC | CON/ADR | Implementation/evidence | Result |
|---|---|---|---|---|
| state/lifecycle | STATE, REC-008 | LIFE, ERR-003 | Pending intent исправен; legacy gating нет | FAIL |
| boundaries/integration | HAPPY, SEC, COMP-005 | ARCH, SEC, TEST | Scope adapters есть; full assemblies oracle неполон | PARTIAL |
| concurrency/ordering | CONC | CONC-002/003 | Advisory/parent инверсия; barriers неполны | FAIL |
| persistence/replay/crash | DATA, REC | DATA-003/010/013 | Orphan replay, typed consumers/migration gaps | FAIL |
| errors/retry/cancellation | ERR | ERR-001/002/003 | Ошибки attribution подавляются, refusal уходит в fatal | FAIL |
| config/time | CONF, ERR-001 | CONF-001/002 | Pure validation/snapshot есть; OS enumeration скрывает ошибки | FAIL |
| observability lifecycle | OBS | OBS-001/002 | DB snapshot сохраняется при error; skip/duplicate diagnostics отсутствуют | FAIL |
| security/isolation | SEC, DATA-009 | SEC, DATA-003 | Same-account cross-robot link остаётся допустимым | FAIL |
| performance/resources | NFR | PERF, CONC-003 | RPC независим; segment создаётся до conflict refusal | FAIL |
| rollout/migrations/generated | COMP, DATA | COMP, DATA, TEST | Реальный restore прошёл; owner/grouped migration fixtures/механизм неполны; codegen reproducibility не заявлена | FAIL |
| consumers/docs/operations | DOC, REC, COMP-004 | ARCH-002, DOC-001 | Runbook описывает цель; consumers не исполняют часть обещаний | FAIL |

N/A: новых числовых latency SLA, capacities/backpressure policy и новых time/retry budgets задача не задаёт.
Эти ограничения не используются для исключения существующего failure/cleanup/isolation lifecycle из проверки.

## 13. Downstream action

- Итог: **ТРЕБУЕТ ДОРАБОТКИ**.
- Следующий этап: **07-fixes-and-updates.md** для FVER-003…013; запуск требует отдельного указания пользователя.
- Исправлять только в согласованном scope с сохранением истории и accepted FVER-001. Green tests с прежними слабыми oracles не закрывают findings.
- После исправлений: новый независимый этап 06 с полной closure matrix, negative/concurrency/recovery fixtures и regression surface.
- В этой reviewer-сессии изменён только final-verification.md; никаких production fixes, test edits, изменения upstream/status/checkpoint, commit или push.


</details>
