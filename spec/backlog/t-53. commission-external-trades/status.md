# Статус реализации: Внешние сделки и поздняя атрибуция (t-53)

## Итог 2026-10-12 — COMPLETE

Этапы 05/06 завершены; **ГОТОВО К ПРИЁМКЕ** по [финальной проверке](final-verification.md).
План r5 / SPEC-006, REQ r8 (22), AC r6 (18), CON r8 (12). Все 9 tasks и 4 фазы COMPLETE,
checkpoints APPROVED в пределах ранее разрешённого выполнения. Открытых findings нет.
Результат **INTEGRATED** в основном checkout / локальном `master` 2026-10-12.
14 коммитов `32f547d..019c5d4` перенесены fast-forward с базы `b6cecce`; push/rollout не выполнялись.
Финансы B–C — T-77; crash-safe attribution→apply — T-79; T-69 attempt evidence пока fail-closed.

### Итоговая матрица приёмки (единственный актуальный срез)

Все строки PASS; SQL использует только `shares_analyzer_test`, собственные scopes/schema.
Полные пакеты EXEC-026 и целевые store/DI EXEC-027 подтверждают актуальность предыдущих
SQL evidence EXEC-007…025 после последних исправлений; точная область команд ниже.

| AC | REQ | Проверяемый oracle |
|---|---|---|
| AC-HAPPY-001 | REQ-001, REQ-003, REQ-004, REQ-007 | SQL raw→PositionBook, unresolved без effect — PASS |
| AC-HAPPY-002 | REQ-005, REQ-006, REQ-007, REQ-009 | late canonical evidence, SQL gross/replay, CAS — PASS |
| AC-HAPPY-003 | REQ-004, REQ-011 | durable external/replay, без book effect — PASS |
| AC-EDGE-001 | REQ-004, REQ-009, REQ-010 | TestT53QuarantineOverdueSurvivesReplay: 600s/601s, replay не сбрасывает возраст — PASS |
| AC-EDGE-002 | REQ-002, REQ-013, REQ-015 | content comparator, direct guard, SQL conflict CAS — PASS |
| AC-EDGE-003 | REQ-001, REQ-013 | SQL account isolation, T63 scoped guards — PASS |
| AC-EDGE-004 | REQ-006 | mixed broker batch в обоих порядках, coverage failure — PASS |
| AC-ERR-001 | REQ-001, REQ-006 | atomic observation rollback, per-fact отказ и продолжение intake — PASS |
| AC-ERR-002 | REQ-011 | disposition validation SQL, TestExternalDispositionRefusalIsAuditable — PASS |
| AC-OBS-001 | REQ-010, REQ-019 | quarantine reasons/age/report, bounded metric labels — PASS |
| AC-EDGE-005 | REQ-005, REQ-012 | нет evidence → unresolved; поздняя canonical identity → apply — PASS |
| AC-EDGE-006 | REQ-015 | совместимый/несовместимый concurrent resolver, CAS lost evidence — PASS |
| AC-OBS-002 | REQ-016 | TestLateResolverLogsApplyStartAndFailure: start→failure/unknown, correlation, no payload — PASS |
| AC-EDGE-007 | REQ-017, REQ-018, REQ-019 | overlapping passes/restart, replay observation, queued G1 сохраняется после G2 — PASS |
| AC-EDGE-008 | REQ-018, REQ-020 | legacy NULL generation, stale pass не меняет attribution — PASS |
| AC-DATA-001 | REQ-021 | live/GetTrades exact price/quantity/presence → SQL restart — PASS |
| AC-DATA-002 | REQ-002, REQ-021, REQ-022 | 1.0/1.00 replay; missing→zero conflict; legacy reader — PASS |
| AC-DATA-003 | REQ-022 | negative/domain overflow/1e400: durable reason, no apply — PASS |

REQ-008 — account-scoped raw reads доступны downstream; lifecycle/net consumers остаются у владельцев.
REQ-013 — known-trade/account guards T-63 подтверждены EXEC-027.
REQ-014 — T-34 остаётся владельцем fills/VWAP/gross; комиссии/net не добавлены (T-77).
CON-001, CON-002, CON-003, CON-005, CON-006 подтверждены SQL isolation/CAS/guard/recovery;
CON-004 — overdue не меняет attribution; CON-007 — legacy replay/NULL и совместимость;
CON-008, CON-009 — bounded labels, безопасные логи и явные failure/unknown;
CON-010 — external validation/replay; CON-011 — durable source passes и queue generation;
CON-012 — exact numeric envelope и отказ до financial apply. Все CON PASS.
Постоянные обязанности проверены по карте/методике: r01 candidates служат навигацией,
прежние code/spec/docs сохраняют нормативное владение; публикация контрактов T-80 не заявляется.

| Фаза / tasks | Validation | Итог |
|---|---|---|
| 1 / 1.1, 1.2 | VAL-STORE, VAL-RAW-DATA | COMPLETE / PASS |
| 2 / 2.1, 2.2 | VAL-INTAKE, VAL-PROV | COMPLETE / PASS |
| 3 / 3.1, 3.2, 3.3 | VAL-RESOLVER, VAL-EXT | COMPLETE / PASS |
| 4 / 4.1, 4.2 | VAL-OBS, VAL-E2E | COMPLETE / PASS |
| 06 | VAL-FINAL | PASS, FV-001…007 CLOSED |

### Финальное evidence

EXEC-026 — PASS, все шесть пакетов с race:
```sh
go test -mod=readonly -race ./internal/events ./internal/trading_robot/order_stream ./internal/trading_robot/raw_intake ./internal/trading_robot/attribution ./internal/trading_robot/position ./internal/monitoring -count=1 -timeout=180s
```
Времена: events 1.854s, order_stream 3.726s, raw_intake 3.830s, attribution 3.867s,
position 28.386s, monitoring 2.459s.

EXEC-027 — PASS, целевые raw/T63 store и T53 DI:
```sh
go test -mod=readonly -race ./internal/store ./internal/di -run 'TestRawTrade|TestRawSourcePass|TestT53|TestBuildRawIntakeStack|TestT63_AC_(CONC_007|CONC_008|COMP_004|SEC_004|DATA_004)_Store' -count=1 -timeout=120s
```
store 1.864s, di 1.966s. Это не полный runtime suite store/DI.

EXEC-028 — PASS:
```sh
go vet -mod=readonly ./internal/events ./internal/store ./internal/trading_robot/order_stream ./internal/trading_robot/raw_intake ./internal/trading_robot/attribution ./internal/trading_robot/position ./internal/di ./internal/monitoring ./internal/testdb
```
goimports/gofmt изменённых файлов, `git diff --check`, YAML parsing alerts — PASS.
`make lint` недоступен (нет target); `promtool` отсутствует, rule evaluation NOT_RUN.
Deployed alert не проверялся; overdue подтверждён независимым SQL/component oracle.
Полные несвязанные store/DI migration suites не заявляются обязательным пройденным gate.

FV-006: configurable quarantine threshold и overdue report; default 15min alert.
FV-007: source generation фиксируется до async queue, queued G1 не становится G2.
Оба контрпримера закрыты; исходный FAIL G1/G2 и предыдущие FAIL сохранены в отчёте.
После EXEC-026…028 менялась только документация. Финальный snapshot исходников, тестов,
нормативных и итоговых документов: `/private/tmp/t53-final-accepted-20261012/source`,
SHA-256 — `/private/tmp/t53-final-accepted-20261012/manifest.json`.

### Поставка 2026-10-12

По запросу пользователя «комить и перености в основной чекаут, обнови upcoming-backlog».
Девять task-коммитов, отдельные сопутствующие исправления, knowledge и checkpoint.
215 файлов кода/tests/migrations/observability сверены SHA-256 с проверенным snapshot:
несовпадений нет; runtime evidence EXEC-026…028 сохраняет актуальность, повтор не требовался.
Резервная копия прежних файлов: `/private/tmp/t53-integration-20261012/before`.
Чужой WIP и staged изменения сохранены; T-82 в основном backlog сохранена.

## История исполнения (не текущий статус)

Ниже сохранены прежние IN_PROGRESS/FAIL/NOT_RUN и промежуточные матрицы;
они заменены итоговым срезом выше, а не выданы за успешные проверки.

## Актуальный срез 2026-10-12

Этап **05 IN_PROGRESS**, план r5 одобрен пользователем; REQ r8 / AC r6 / CON r8,
независимая документарная проверка SPEC-006. Работа выполняется только в текущем worktree e276;
эти изменения реализации в основной checkout не переносились. Коммиты и rollout не выполнялись.

Реализованы исходные numeric envelope/payload v2, NULL для invalid typed values, deferred T-34
conversion, atomic fact+observation, общий attribution CAS live/catch-up/resolver, per-fact refusal,
обработка mixed-account batch, durable ротация очереди, bounded DB/RPC calls и shutdown registry.
Quarantine report теперь заполняет возраст; `/metrics` обновляет quarantine при scrape и отдельно
показывает ошибку чтения. Финансовые фазы B–C принадлежат T-77; crash-safe apply — T-79.

Целевые runtime проверки прошли, но **вся задача не COMPLETE**: итоговая сверка всех AC/CON
ещё не закрыта. Store компилируется; полные position и monitoring прошли с race.
Полные runtime store/DI не подтверждены; точные границы последних прогонов ниже.
Прежние NOT_RUN/E2BIG ниже относятся к истории, а не к текущему состоянию среды.

Baseline перенесённого WIP: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t53-code-transfer-w70obdll`.
Baseline первого исполнения: `/private/tmp/t53-execution-baseline-xu05_534`;
baseline этого продолжения: `/private/tmp/t53-resume-baseline-nziuhzgc`.
Снимок runtime-кода и спецификации: `/private/tmp/t53-exec-verified-f9kbvkek` (manifest SHA-256;
состав обновлён после последних legacy/provenance/recovery проверок). Документы статуса после снимка
уточняются редакционно; нормативные REQ/AC/CON не изменены.

### Проверки текущей реализации

| Evidence | Результат и точная область |
|---|---|
| EXEC-004 | PASS: целевой race-прогон 7 пакетов, команда ниже. Raw SQL выполнялся на отдельных schema в `*_test`, не SKIP. |
| EXEC-005 | PASS: `go vet -mod=readonly` тех же 7 пакетов + `./internal/testdb`, повторён после goimports. |
| EXEC-006 | PASS: все `TestRawTrade*` и `TestRawSourcePass*` через явный список production store Go + `finam_raw_*test.go`; полный пакет этим НЕ проверен. Список — `store-test-files.txt` в evidence snapshot. |
| EXEC-007 | PASS: `TestT53AdapterNumericDurability` — 18 подслучаев live/GetTrades → SQL → новый store/resolver → apply spy; exact/zero/missing/empty/bad/negative/SQL domain/float overflow. |
| EXEC-008 | PASS: `TestT53MixedBrokerBatchDurable` — оба порядка X/Y, реальный adapter и оба recovery входа; Y один durable fact, X отсутствует, оба прохода failed. |
| EXEC-009 | PASS: SQL CAS: 8 совместимых resolver → 1 apply; 2 несовместимых → conflict/history и 1 apply. 101-й fact с evidence применяется после нового resolver при limit=100. |
| EXEC-010 | PASS: overlapping source passes связаны с одним fact после нового store; external disposition/replay сохранены без apply; raw→PositionBook entry/exit даёт gross 500, повтор его не меняет. Смежные known-trade/position stores в gross-сценарии — фейки. |
| EXEC-011 | PASS: полный `TestT63R11LegacyRecovery`. Fixture нового placement исправлен на opening: T-65 запрещает привязывать новое evidence к уже open без прежней identity; production guard не ослаблен. |
| EXEC-012 | PASS: полные пакеты events/order_stream/raw_intake/attribution. Полный monitoring в том же запуске — FAIL, см. ограничения ниже. |
| EXEC-014 | PASS: полные raw_intake/attribution с race после legacy-reader; missing→zero сохраняет NULL/original evidence и conflict. Повторный recovery после отказа observation-write сохраняет fact; stale pass не сбрасывает attribution. |
| EXEC-015 | PASS: отдельные known-trade guards T-63 (CONC-007/CONC-008/COMP-004/SEC-004/DATA-004) через явный список файлов; исходный full store build failure этим не устранён. |
| EXEC-013 | PASS: goimports/gofmt и `git diff --check`. `make lint` — недоступен: такого target нет; это не PASS lint. |

Команда EXEC-004:
```sh
go test -mod=readonly -race ./internal/events ./internal/trading_robot/order_stream ./internal/trading_robot/raw_intake ./internal/trading_robot/attribution ./internal/trading_robot/position ./internal/di ./internal/monitoring -run 'TestRawTradeNumbers|TestT53|TestLateResolver|TestExternalDispositionService|TestBuildRawIntakeStack|TestCoordinator|TestIntake|TestRawIntake|TestService_|TestGateway_|TestLivePassKeeper|TestAttributionService|TestEvidence_' -count=1 -timeout=120s
```
После добавления двух последних SQL-сценариев отдельно PASS с `-race`:
```sh
go test -mod=readonly -race ./internal/trading_robot/attribution -run 'TestT53DurableResolverReachesFact101|TestT53DurableIncompatibleConcurrentHandoff' -count=1 -timeout=90s
```

### Матрица плана и оставшаяся работа

| Validation | Статус |
|---|---|
| VAL-RAW-DATA | Целевые AC-DATA-001/002/003 подтверждены EXEC-004/007/014; окончательная сверка всей дельты остаётся в 06. |
| VAL-STORE | Raw store PASS EXEC-006; known-trade compatibility отдельно EXEC-015. Компиляция полного пакета восстановлена 2026-10-12; runtime полного пакета не проверен. См. дополнение ниже. |
| VAL-INTAKE | Целевые сценарии PASS EXEC-004/008; окончательное покрытие всех failure/recovery oracle ещё не закрыто. |
| VAL-PROV | SQL fact→G1/G2/registry и stale attribution PASS EXEC-010/014. |
| VAL-RESOLVER | Concurrent/fairness/late evidence PASS EXEC-004/009; итоговая сверка со всеми связанными AC остаётся. |
| VAL-EXT | Durable disposition/replay и component refusal PASS EXEC-004/010. |
| VAL-OBS | Целевые метрики, scrape, report, logs PASS EXEC-004; общий monitoring suite PASS с race/count=2 после исправления fixtures 2026-10-12. |
| VAL-E2E | Полный SQL raw→identity→known trades→PositionBook gross/replay/external PASS EXEC-019. Ранний EXEC-010 с фейками сохраняется как component evidence. |
| VAL-FINAL | NOT_RUN: этап 05 ещё не закрыт. |

Tasks/phases не получают COMPLETE только по зелёному узкому набору. Следующий шаг — закрыть
недостающие oracle в этой таблице и восстановить широкую регрессию в изолированной среде,
затем актуализировать checkpoints и выполнить 06. Дополнительный approval на тесты не требуется.

### Препятствия полной регрессии (исходный срез; актуализация 2026-10-12 ниже)

- `go test -mod=readonly ./internal/store -run '^$'` — BUILD FAILED: `report_test.go:73` и далее
  используют float literals вместо `*float64`; прежние report fixtures несовместимы с текущей
  моделью T-67. Файл не изменён этой задачей. Явный raw-only file list даёт полезное, но ограниченное evidence.
- `go test -mod=readonly ./internal/trading_robot/position -count=1 -timeout=180s` — FAIL:
  `TestT58RoundTripPlaceStoreIndependentReadAndRecoveryProjection`, `db_integration_test.go:207`:
  прочитанная из SQL FilledQuantity не равна `0.1234567`. Проверка presence проходит.
  Возможна старая NUMERIC(20,6) test schema: T-58 снимает scale миграцией `20261001000003`;
  это гипотеза до проверки test schema, не доказанный дефект T-53. Оракул точности не ослаблен.
- Полный monitoring — FAIL: два теста ожидают пустую БД (`trading_robots 0`), общая тестовая
  схема содержит 148 robots. Очистка чужих fixtures и изменение общей схемы не выполнялись.
- По предыдущему прогону полный DI: дочерний task65 go test без `-mod=readonly` упирается в vendor;
  общая схема не имеет T-53 tables. Текущие T-53 DI-тесты используют isolated schema и PASS.
- go.mod/go.sum и зависимости не менялись. Основная БД/live broker не использовались.

### Прежняя шапка статуса — историческая запись

Текущий этап: 05 завершён (реализация) — IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION;
06 ЗАБЛОКИРОВАНА средовым blocker: все validations NOT_RUN (Bash/E2BIG), tasks не COMPLETE
Общий статус: план r2 одобрен, based_on SPEC-004; постановка requirements r6 / AC r4 / constraints r6.
Все 4 фазы (9 tasks) реализованы БЕЗ прогона проверок по явному решению пользователя (см. историю
2026-10-10 и checkpoint_phase-1…4.md). Для закрытия задачи нужно: восстановить shell (git worktree
prune + перезапуск Claude Code), затем миграции на test-БД, go build/go test всех затронутых пакетов,
прогоны VAL-STORE/VAL-INTAKE/VAL-PROV/VAL-RESOLVER/VAL-EXT/VAL-OBS/VAL-E2E, закрытие tasks/checkpoints
и финальная верификация 06 (VAL-FINAL).

После применения методики T-80 документальная область T-53 уточнена: task-local REQ/AC/CON оставлены
для raw intake, quarantine, late attribution, resolver diagnostics и concurrent resolver arbitration
(`REQ-015`, `AC-EDGE-006`, `CON-002`); действующие identity, order, trade-accounting, reconciliation,
position и observability обязанности адресуются контрактами своих доменов. REQ-001/003 зарегистрированы
как `CODE_DIFF` к `TRADES-REQ-001`; реализации raw intake ещё нет. Смысл требований r2 и результат
SPEC-002 не изменены.

COR-001 закрыт: SPEC-002 имеет PASS. По COR-002 пользователь выбрал минимальный disposition contract
для F-002 и полный generation/provenance contract для F-003. До независимого SPEC-003 r3 не готова
к планированию.

2026-10-10: редакционно-уточняющий цикл COR-003 (FIX-003, CLOSED) синхронизировал документацию r3
без изменения нормативного смысла и без повышения ревизий; повторная независимая проверка не требуется.
В открытые пункты SPEC-003 добавлена проверка generation-handoff: отношение `generation_id`
(REQ-017, CON-011) к поколениям координатора account catch-up (`RECON-REQ-005/006`,
`account-reconciliation/r01`) не установлено.


## Исходное состояние и baseline

- Проверенный runtime baseline: HEAD c36f3fe; относительно 187cda7 изменились только T-58 FilledQuantityPresent handling в trade_apply.go и trade_recovery.go; целевые source files чистые в проверенном срезе. Изменение учтено как отдельная dependency/input delta и не меняет T-34 apply ownership.
- После baseline в локальный `master` интегрирован T-80; его изменения относятся к методике, контрактам и
  task documentation, runtime source baseline T-53 не изменён. Актуальный task snapshot — текущий `master`.
- Релевантные исходники trade_apply.go, trade_recovery.go, order_apply.go, finam_trade.go и
  trade stream handler не имеют локальных изменений в проверенном checkout.
- Исходный proposal перед созданием документов сохранён в
  /private/tmp/t53-proposal-baseline-20261008.md; его предшествующая дельта относительно HEAD
  принадлежит текущей редакции proposal T-53 и не перезаписана.
- В целевом каталоге до этого продолжения был только изменённый proposal; прочий WIP checkout не
  включён в baseline задачи.

## Проверка исходного потока

- Статическая инспекция live TradeStreamHandler → PositionBook.ApplyTrade → resolveAttribution:
  атрибуция предшествует insert; если пригодной позиции/identity нет, событие классифицируется как
  unattributed и не попадает в account-level trade store. Узкий orphan path сохраняет только уже
  доказанную identity.
- Статическая инспекция catch-up: GetTrades вызывает общий apply path; unattributed/identity refusal
  оставляет catch-up incomplete, вместо успешного подтверждения полного покрытия.
- TradeStore.InsertOutcome обеспечивает account-scoped arbitration известных facts, сравнение
  содержимого и отказ при конфликте. Это не raw inbox.
- По T-50 requirements/constraints и final verification, unknown relation/full per-order fill coverage
  остаётся SourceIncomplete; T-53 сохраняет эту границу и не трактует raw intake как подтверждение
  attribution или robot fill coverage.
- T-34 и T-63 имеют завершённые final-verification; T-69 verification BLOCKED. По свежему T-65
  status.md задача IN_PROGRESS и task-1.1 COMPLETE в отдельном code worktree; соответствующий diff не
  находится в основном checkout и не меняет проверенный здесь source baseline.

## Evidence

| Evidence ID | Validation | Способ | Результат |
|---|---|---|---|
| EVD-T53-00-001 | Проверка flow, WIP и baseline | git rev-parse HEAD; git status --short для целевых артефактов и релевантных исходников; копия proposal в /private/tmp/t53-proposal-baseline-20261008.md | PASS |
| EVD-T53-00-002 | Инвентаризация live/catch-up/store пути | Статическое чтение trade_stream_handler.go, trade_apply.go, order_apply.go, trade_recovery.go, finam_trade.go | PASS; runtime suite не запускался |
| EVD-T53-00-003 | Уточнение attribution status и age | Решение пользователя от 2026-10-08: status и возраст разделены; external требует явного подтверждения, age не переводит status | PASS |
| EVD-T53-00-004 | Согласование с T-50 coverage boundary | Статическое чтение T-50 requirements/constraints/final-verification и process catch-up caller | PASS; T-50 predicate сохранён |
| EVD-T53-00-005 | Актуальность source inventory и границы T-78 | Сравнение целевых source files от исходного HEAD 187cda7 до текущего HEAD c36f3fe; обновлён reviewer handoff по T-78 proposal | PASS; source inventory актуален, T-78 только optional order evidence; raw trade intake не зависит от неё |
| EVD-T53-DOC-001 | Структурная проверка спецификации | git diff --check целевой папки; git diff --no-index --check /dev/null по новым Markdown artifacts | PASS; no whitespace diagnostics, для no-index diff exit 1 означает наличие нового файла |
| EVD-T53-03-002 | Независимая проверка delta COR-001 (SPEC-002) | Независимое чтение REQ/AC/CON r2, T-34 apply/recovery и T-79/backlog graph в основном checkout; точный SHA review не был зафиксирован, source baseline delta проверен отдельно в EVD-T53-03-003 | PASS по delta; F-002/F-003 остаются открытыми; тесты не запускались |
| EVD-T53-03-003 | Проверка source delta T-58 к T-34/T-50 boundary | Независимое сравнение trade_apply.go и trade_recovery.go между baseline 187cda7 и HEAD c36f3fe; статическая сверка FilledQuantityPresent/ObservedFilledQuantity с T-50 REQ-003 и T-53 AC-EDGE-004 | PASS: unknown fill остаётся incomplete, apply ownership/crash boundary не меняются; тесты не запускались |
| EVD-T53-03-004 | SPEC-003: независимая проверка delta COR-002 + COR-003 | Независимый reviewer-контекст: чтение REQ/AC/CON r3, proposal, fixes-and-updates, verification, 6 доменных контрактов r01, исходников live/catch-up/replay пути (trade_apply.go, trade_recovery.go, finam_trade.go, trade_stream_handler.go). Bash/shell в сессии проверяющего недоступен: git-команды и тесты не выполнялись | ГОТОВО К ПЛАНИРОВАНИЮ; findings F-004/F-005/F-006 (MINOR), блокирующих нет; CODE_DIFF к TRADES-REQ-001 подтверждён; generation-handoff подтверждён как реальный открытый пункт |
| EVD-T53-03-005 | SPEC-004: независимая проверка delta r5→r6 (durable реестр source passes) + plan r2 | Независимый reviewer-контекст: чтение REQ/AC/CON в актуальных ревизиях, plan.yaml r2, verification, status, fixes-and-updates, account-reconciliation/r01 (RECON-REQ-003/005/006), maintenance.md; семантическая сверка дельты r5→r6 | ГОТОВО К ПЛАНИРОВАНИЮ; findings F-007…F-011 (MINOR) применены; противоречий реестра с REQ-017/018/020 и RECON-границей не найдено; статическое чтение, git/тесты не выполнялись |

## История

- 2026-10-08: пользователь выбрал раздельные attribution status и возраст; requirements завершены.
- 2026-10-08: уточнено, что raw intake, attribution и T-50 per-order fill coverage остаются разными
  outcomes; T-50 incomplete predicate не ослаблялся.
- 2026-10-08: requirements r1, AC r1 и constraints r1 готовы. Handoff SPEC-001 подготовлен; результат
  03 не выдан в авторском контексте, планирование не начиналось.
- 2026-10-08: продолжение в основном checkout подтвердило отсутствие изменений целевых runtime source files с исходного code baseline. Handoff дополнен контрактной границей нового proposal T-78; независимая проверка всё ещё ожидается.

- 2026-10-08: независимый SPEC-001 завершён в основном checkout (HEAD 4d211b4). Verdict: ТРЕБУЕТ ДОРАБОТКИ; findings SPEC-001…003 записаны в verification.md. Подтверждены границы T-50/T-78/T-34/T-63 и downstream задач; тесты не запускались. Следующий шаг — закрыть неопределённости operator disposition и source provenance, уточнить конкурентный resolver contract и повторить независимый review по delta.

- 2026-10-08: по решению пользователя открыт COR-001/FIX-001: простой атомарный арбитраж concurrent resolver; T-53 явно не обещает crash-safe exactly-once между attribution и T-34 apply; доступные partial/unknown outcomes логируются. Снимки исходных артефактов r1 сохранены в /private/tmp/t53-*-pre-cor001-20261008.md. REQ/AC/CON обновлены до r2; handoff SPEC-002 по delta COR-001 завершён с PASS; F-002/F-003 остаются открыты. Findings авторизации disposition и source generation из SPEC-001 остаются открыты. Полноценный протокол вынесен в новый backlog proposal T-79.

- 2026-10-08: независимый SPEC-002 дал PASS по delta COR-001; доказательство EVD-T53-03-002. Исходные F-002/F-003 остаются blocker; T-79 добавлена в backlog и dependency graph.

- 2026-10-08: узкая независимая проверка T-58 source delta подтвердила fail-closed T-50 coverage и неизменность T-34 apply/crash boundary; EVD-T53-03-003.
- 2026-10-10: повторный review по методике T-80 разделил delegated domain obligations и task-local
  raw-intake/late-attribution delta. COR-001 синхронизирован с PASS SPEC-002; F-002/F-003 сохранены.
- 2026-10-10: по решению пользователя открыт COR-002/FIX-002: F-002 уточнён минимальным disposition
  contract, F-003 детализирован account-scoped generation/provenance contract; REQ/AC/CON повышены до r3.
  Независимый SPEC-003 обязателен.
- 2026-10-10: редакционно-уточняющий цикл COR-003/FIX-003 закрыт: входы constraints.md исправлены на r3,
  дата approval COR-002 синхронизирована с историей, формулировка FIX-001 уточнена (для COR-001
  выполнялся SPEC-002, этап 02), мягкие дубли IDENTITY-REQ-009 в REQ-002/REQ-007/CON-001 и AC-EDGE-003
  сокращены до ссылок, в перечень task-local областей добавлен concurrent resolver arbitration
  (REQ-015/AC-EDGE-006/CON-002), в REQ-006/CON-006 зафиксирована граница per-fact error isolation с
  TRADES-REQ-007, в constraints.md зафиксирован целевой владелец raw intake (будущая редакция TRADES).
  Ревизии r3 и нормативный смысл не изменены. Этап 03 сохранён; SPEC-003 дополнительно проверяет
  generation-handoff REQ-017/CON-011 к RECON-REQ-005/006.
- 2026-10-10: независимый SPEC-003 завершён (EVD-T53-03-004): ГОТОВО К ПЛАНИРОВАНИЮ по delta
  COR-002. F-001/F-002/F-003 подтверждены закрытыми; блокирующих findings нет. Минорные findings:
  F-004 — CON-008 сохраняет отменённую лексику «уполномоченное disposition» (переформулировать через
  REQ-011/CON-010), F-005 — provenance per-attempt нужно явно объявить аддитивным (фраза в REQ-017,
  различие generation ≠ conflict), F-006 — декларация SPEC-003 в нормативном тексте REQ-017/CON-011
  переносится в раздел открытых вопросов. Generation-handoff подтверждён как реальный открытый пункт
  (RECON-REQ-005/006 не совпадают 1:1 с generation_id T-53) — решение пользователя до реализации.
  Следующий шаг: approval перехода к 04 (планирование).
- 2026-10-10: пользователь одобрил переход к 04 и применение минорных findings. F-004 — CON-008
  переформулирован через REQ-011/CON-010 (редакционное). F-005 — REQ-017 дополнен аддитивной
  семантикой provenance дословно по предписанию SPEC-003; requirements повышены до r4
  (независимой проверкой дельты является сам SPEC-003); AC не изменялись, ссылка AC/constraints
  на ревизию requirements синхронизирована. F-006 — декларация handoff перенесена из REQ-017/CON-011
  в «Решения и открытые вопросы» (редакционное). Этап 04 начат: планирование plan.yaml.
- 2026-10-10: plan.yaml r1 составлен (4 фазы, 9 tasks, 8 validations, based_on SPEC-003) и одобрен
  пользователем. Одновременно решён generation-handoff: `generation_id` T-53 — отдельное per-pass
  понятие provenance, независимое от RECON-REQ-005/006; связывание не требуется, дельта к
  account-reconciliation не нужна. Решение зафиксировано: requirements r5 (REQ-017 + «Решения»),
  constraints r4 (CON-011). Повторный независимый 03 не требуется: решение пользователя по открытому
  пункту, предвосхищённому и проверенному SPEC-003, других нормативных изменений нет. Этап 05 начат.
- 2026-10-10: пользователь выбрал полноценное решение provenance в T-53 (вместо выноса в отдельную
  задачу): фиксация проходов персистентна. requirements r6 (REQ-019 — durable реестр source passes),
  AC r4 (оракулы AC-EDGE-007/008 усилены реестром), constraints r5→r6, plan.yaml r2 (task-1.1 —
  таблица реестра, task-2.2 — запись, VAL-PROV оракул). Повторная независимая проверка дельты
  SPEC-004 (EVD-T53-03-005): ГОТОВО К ПЛАНИРОВАНИЮ, мажоров нет; минорные F-007…F-011 применены
  (VAL-FINAL ревизии, наблюдаемость реестра в VAL-OBS, retention и граница отказа записи в CON-011
  r6, дубль строки r3 в AC). plan based_on → SPEC-004.
- 2026-10-10: по явному решению пользователя реализация продолжается без shell (окружение не
  восстановлено): код/тесты пишутся инструментами редактирования, все validations NOT_RUN до
  восстановления, tasks не закрываются COMPLETE без прогона проверок. Начата phase-1
  (task-1.1 миграция+store, task-1.2 disposition/audit).
- 2026-10-10 (phase-1): task-1.1/task-1.2 реализованы БЕЗ прогона проверок (Bash недоступен).
  Созданы: migrations/20261010000001_t53_finam_raw_intake.sql (finam_raw_trades + finam_raw_source_passes
  + триггер immutable first_received_at), migrations/20261010000002_t53_finam_raw_dispositions.sql;
  internal/store/finam_raw_trade.go (арбитраж IDENTITY-REQ-009: ON CONFLICT DO NOTHING + сверка
  содержимого; typed ContentConflictError; CAS-переходы статусов с AttributionStatusConflictError),
  finam_raw_source_pass.go (реестр REQ-019, идемпотентный finish, конфликт исходов),
  finam_raw_trade_disposition.go (идемпотентность по (account, trade, disposition_key), конфликт без
  замены, обязательные поля source/actor/time/reason), finam_raw_trade_store_test.go (тесты НЕ
  запускались). VAL-STORE: NOT_RUN до восстановления окружения; tasks 1.1/1.2 не COMPLETE.
  Интерпретации исполнителя: symbol вместо тикер+ISIN (как в finam_trades); typed CAS-ошибка в
  internal/store (task-local дельта CON-002); FK dispositions→raw trades; повторный finish pass с тем
  же outcome — no-op. Спот-проверка чтением миграции и store — паттерны репозитория соблюдены.
- 2026-10-10 (phase-2): task-2.1/task-2.2 реализованы БЕЗ прогона проверок. Новый пакет
  internal/trading_robot/raw_intake/ (Service.Intake до атрибуции, IntakeStored/Replay/Conflict,
  payload v1; Coordinator: per-pass generation uuid + durable реестр passes, идемпотентный Finish,
  деградация при отказе записи, LivePassKeeper с ротацией live-сессий, BeginLegacyPass по REQ-020;
  Gateway — единая точка провязки для DI). Врезки: trade_stream_handler.go (SetTradeRawIntake, intake
  ПЕРЕД ApplyTrade в SendTrade), trade_stream_provider.go (TradeLivePassObserver: Start/reconnect →
  pass, исчерпание reconnect → failed, stop → completed), position/shared.go + book.go (consumer-
  интерфейс rawIntakeGateway + SetRawIntake), trade_recovery.go (pass открыт ДО GetTrades — failed
  read наблюдаем; deferred Finish c WithoutCancel; per-fact intake ПЕРЕД applyTradeOutcomeClassified).
  CON-003/CON-006 проверены: intake пишет только в raw ledger; точки завершения T-34 по ordinary
  error/refusal сохранены дословно (trade_recovery.go:227,246,275,286); T-50 predicate не тронут.
  Тесты: raw_intake (11), order_stream intake-тесты, trade_recovery intake-тесты — НЕ запускались.
  Попутная механическая правка: trade_recovery_test.go — удалён дублирующийся import uuid (pre-existing
  compile-брейк, семантики не касается). Спот-проверка чтением reconcileFromTrades — врезка
  корректна. VAL-INTAKE/VAL-PROV: NOT_RUN; tasks 2.1/2.2 не COMPLETE.
- 2026-10-10 (phase-3): task-3.1/3.2/3.3 реализованы БЕЗ прогона проверок. Миграция
  20261010000003_t53_raw_trade_attribution_history.sql (история переходов, FK на raw trades);
  internal/store/finam_raw_trade_attribution.go (ValidateRawAttributionTransition — единственный
  владелец правил: unresolved→attributed/external/conflict, attributed/external→conflict,
  conflict→conflict; обратные — typed RawAttributionTransitionError; CAS+INSERT истории в одной
  транзакции; MarkAttributedWithEvidence/MarkConflictWithEvidence/MarkExternalWithDisposition);
  новый пакет internal/trading_robot/attribution/ (AttributionService, LateResolver — CAS-гейт:
  только победитель запускает T-34 apply, проигравший перечитывает результат и сверяет CompatKey
  истории (REQ-015); ExternalDispositionService — идемпотентность по disposition key, конфликт без
  замены, external поверх attributed → conflict). Evidence-lookup переиспользован БЕЗ дублирования:
  PositionBook.ResolveAttributionEvidence вызывает приватный resolveAttribution как чистый поиск;
  порог резолвера жёстче live-пути (без broker order id не резолвится, CON-005). Точка входа
  resolver'а: best-effort ResolvePending после успешного catch-up (trade_recovery.go). Тесты НЕ
  запускались; VAL-RESOLVER/VAL-EXT NOT_RUN; tasks 3.1/3.2/3.3 не COMPLETE. Окно «победитель упал до
  apply» — осознанная граница REQ-007/CON-002 (T-79), зафиксирована в комментариях.
- 2026-10-10 (phase-4, реализация завершена): task-4.1/4.2 реализованы БЕЗ прогона проверок.
  internal/monitoring/raw_intake.go (6 метрик trading_raw_* с bounded labels — тест label-схемы
  доказывает отсутствие broker IDs/generation_id; pull-gauge quarantine; QuarantineReport с реестром
  source passes — F-008 SPEC-004; деградация чтения не маскируется — CON-009), DI-проводка в
  internal/di/ (factory.go:66-68, container.go, robot_process.go: buildRawIntakeStack/wireBook/
  wireTradeStream, валидатор фатален при пропуске store'ов, RawIntake/RawDisposition экспонированы),
  apply_unknown исход для late-apply (REQ-016). Дефекты, найденные и исправленные при верификации
  чтением: задвоенный tail-блок raw_intake_test.go, маппинг content_conflict→conflict метрики intake.
  VAL-OBS/VAL-E2E NOT_RUN; tasks 4.1/4.2 не COMPLETE. Созданы checkpoint_phase-1…4.md с итогом
  «РЕАЛИЗОВАНО, НЕ ЗАКРЫТО — validations NOT_RUN». Статус задачи:
  IMPLEMENTATION_COMPLETE_AWAITING_FINAL_VERIFICATION; 06 блокирована средовым blocker до
  восстановления shell. CODE_DIFF к TRADES-REQ-001 закрывается реализацией, но runtime-evidence для
  него появится только в 06 после прогона проверок.
- 2026-10-10 (phase-3): task-3.1/task-3.2/task-3.3 реализованы БЕЗ прогона проверок (Bash недоступен).
  Созданы: migrations/20261010000003_t53_raw_trade_attribution_history.sql (история переходов, FK →
  finam_raw_trades, evidence JSONB NULLable); internal/store/finam_raw_trade_attribution.go (правила
  статус-машины ValidateRawAttributionTransition — единственный владелец правил; CAS
  MarkAttributedWithEvidence/MarkConflictWithEvidence/MarkExternalWithDisposition с АТОМАРНОЙ записью
  истории в одной транзакции via withTx; GetAttributionHistory; typed
  RawAttributionTransitionError); GetAttributionHistory выбирается по (account, trade) с
  упорядочиванием. Легаси CAS-методы phase-1 (MarkAttributed/MarkConflict/MarkExternal) перенаправлены
  на единый путь — история пишется при КАЖДОМ переходе (evidence=NULL). Переходы: unresolved→
  attributed/external/conflict; attributed/external→conflict; conflict→conflict (дописывание новых
  противоречивых evidence без блокировки; разрешение конфликта — вне scope T-53). Запрещённые
  (attributed→unresolved, external→attributed, *→external поверх доказанного и т.п.) — typed error.
  Новый пакет internal/trading_robot/attribution/: AttributionService (evidence-переходы поверх store
  CAS; LatestAttributionEvidence для арбитража REQ-015), LateResolver (Resolve/ResolvePending,
  outcome-типы, PendingSummary), ExternalDispositionService (ApplyDisposition, typed
  ExternalDispositionConflictError по CON-010). Переиспользование evidence-lookup: приватный
  resolveAttribution НЕ дублирован — position/trade_attribution.go даёт адаптер
  PositionBook.ResolveAttributionEvidence (тот же порог «достаточного evidence», что apply-путь);
  raw_intake payload v1 экспортирован (TradePayload + ParseTradePayload) для восстановления
  OrderID/Comment из NormalizedPayload. Apply-эффект: только победитель CAS вызывает
  PositionBook.ApplyTrade (TradeApplier-интерфейс) reconstructed TradeEvent; проигравший перечитывает
  результат — совместимый evidence (CompatKey: source+identity+position+robot+disposition_key) —
  no-op БЕЗ второго apply, несовместимый → conflict; ошибка apply не откатывает attribution
  (stage="late_apply", REQ-016/AC-OBS-002). CON-002: CAS+история коммитятся отдельной транзакцией
  store ДО apply — сетевых RPC под локами нет; crash-safe окно attribution→apply — T-79.
  Точка входа: position/trade_recovery.go — после успешного catch-up-прохода (без refusal,
  после TradeRecoveryFinished) best-effort ResolvePending(limit=100); nil-провязка (SetLateAttributionResolver,
  DI task-4.2) — resolver не запускается; ошибки не портят проход (REQ-006). Тесты: store
  finam_raw_trade_attribution_test.go (7 интеграционных), attribution attribution_test.go/
  late_resolver_test.go/external_disposition_test.go (фейки, конкурентная эмуляция через
  stale-read + реальный CAS-проигрыш) — НЕ запускались. VAL-ATTR/VAL-RESOLVER/VAL-DISP: NOT_RUN;
  tasks 3.1/3.2/3.3 не COMPLETE. На phase-4: наблюдаемость/отчёт (AC-OBS-001), DI-провязка (task-4.2),
  validations.
- 2026-10-10: BLOCKER этапа 05 — Bash недоступен во всей сессии: spawn /bin/zsh падает E2BIG
  (sandbox-профиль раздут зарегистрированными git worktrees; «command line plus environment exceed
  OS exec argument limit»). Затронуты все 9 tasks: без shell невозможны go build, go test, миграции
  goose и назначенные validations (VAL-STORE требует test-БД), а task не может быть COMPLETE без
  пройденных task-проверок. Необходимое действие пользователя (вне сессии): `git worktree remove`/
  `git worktree prune` для ненужных worktrees и перезапуск Claude Code, либо ослабление sandbox
  (/sandbox). Независимая документарная работа (00–04) завершена.
- 2026-10-10 (phase-4): task-4.1/task-4.2 реализованы БЕЗ прогона проверок (Bash недоступен, E2BIG).
  Метрики (internal/monitoring/raw_intake.go, recorder по образцу TradingRecorder — один на процесс,
  создаётся в DI): trading_raw_intake_total{account,source_kind,outcome} (stored/replay/conflict/
  owner_mismatch/rejected/normalize_failed/store_error), trading_raw_attribution_total{account,outcome}
  (attributed/attributed_apply_failed/no_evidence/conflict/already_attributed/already_conflict/error),
  trading_raw_late_apply_total{account,outcome} (ok/error/unknown — REQ-016), trading_raw_disposition_
  total{account,outcome} (applied/replay/conflict_recorded/rejected/disposition_conflict), pull-gauge
  trading_raw_quarantine_facts/_age_seconds{account,status} (unresolved/conflict; возраст от
  first_received_at; обновляются pull'ом из store при чтении отчёта и явным RefreshQuarantine, по
  образцу Collect). Label-схема: ТОЛЬКО {account,status,source_kind,outcome} — broker/order/trade/
  transaction IDs и generation_id в labels отсутствуют (CON-008/OBS-REQ-001, строковый тест по
  дескрипторам). Отчёт: RawIntakeMetrics.QuarantineReport(ctx, accountID) — агрегат статусов/возрастов,
  bounded-детализация фактов с причиной (unresolved — «нет evidence»; conflict — ConflictReason из
  последней записи истории переходов), provenance (REQ-017/020) и реестр source passes (REQ-019,
  правка F-008 SPEC-004, VAL-OBS). Новые store-методы чтения (без миграций):
  RawTradeStore.QuarantineSummary (SQL GROUP BY по unresolved/conflict) и
  RawSourcePassStore.GetSourcePassesByAccount. Логи REQ-016: phase-2/3 покрывали stage/outcome/
  correlation; дополнено — исход «apply_unknown» для late apply при timeout/cancellation (результат
  неизвестен, лог Warn, attribution не откатывается), recovery retries уже логируются (brokerretry),
  расхождение attribution↔apply — apply_failed/apply_unknown/conflict-логи. Врезки метрик через узкие
  consumer-интерфейсы (без импорта monitoring): raw_intake.Service.SetMetrics, attribution.LateResolver
  .SetMetrics (attribution+late apply), attribution.ExternalDispositionService.SetMetrics; nil — no-op.
  DI (task-4.2): store'ы phase-1 создаются в factory.go (rawTradeStore/rawSourcePassStore/
  rawTradeDispositionStore), передаются через RobotProcessDependencies (обязательные, проверяются в
  validateRobotProcessDependencies); buildRawIntakeStack (robot_process.go) собирает Service/
  Coordinator/Gateway + AttributionService/LateResolver(EvidenceSource и TradeApplier — ТА ЖЕ книга)/
  ExternalDispositionService и провязывает: wireBook (book.SetRawIntake + book.SetLateAttributionResolver)
  и wireTradeStream (tradeStreamHandler.SetTradeRawIntake + tradeStreamProvider.SetLivePassObserver) —
  ДО старта трафика (Start в main после сборки). RobotProcess.RawIntake (метрики/отчёт) и
  RobotProcess.RawDisposition (операторский путь) экспонированы. Nil-защита phase-2/3 сохранена.
  Тесты: monitoring raw_intake_test.go (label-схема/инкременты/gauge/отчёт на фейках),
  raw_intake raw_intake_metrics_test.go, attribution attribution_metrics_test.go (attributed/no_evidence/
  conflict/error/already_*; late apply ok/error/unknown; disposition 5 исходов), di
  robot_process_raw_intake_test.go (live-intake+live-pass ротация, catch-up pass+resolver провязка,
  метрики в /metrics, обязательность t-53 store'ов в bundle), store finam_raw_trade_quarantine_test.go
  (интеграционные) — НЕ запускались. VAL-OBS: NOT_RUN (VAL-E2E — phase-level, требует VAL-INTAKE/
  VAL-RESOLVER на test-БД). Tasks 4.1/4.2 не COMPLETE. Интерпретации исполнителя: gauge-подход —
  pull on read (по образцу DB-коллекторов metrics.go), а не события; отчёт включает broker trade ID
  для correlation оператора (в отчёте допустим, запрещён только в labels — REQ-010/CON-008);
  outcome-наборы счётчиков — надмножество минимума плана (добавлены bounded диагностические исходы);
  флаг-конфиг для пути не вводился (spec не требует).

## Документарная проверка выделения фаз B–C — 2026-10-11

Проверены все 14 файлов каталога: proposal/task, requirements, acceptance_criteria,
constraints, plan, proposal_review, verification, fixes-and-updates, status и четыре checkpoints.
Финансовые требования, allocation, комиссии, net PnL и их наблюдаемость/приёмка находятся
в T-81 (впоследствии объединена с T-77 и удалена). В T-53 они остаются только
явной границей вне scope; существующий gross PnL и отсутствие его изменения до attribution
сохранены как обязательства совместимости. В плане нет финансовых tasks/validations.

Исправлены оставшиеся адреса владельца T-77 → T-81 в proposal, REQ-014/scope,
CON-007/внешних зависимостях и VAL-FINAL. Отдельная T-77 основного checkout не изменена.
Ревизии поведения и прежние approvals/PASS не переоформлялись: исправлены ссылки после
переименования новой задачи, поведение T-53 не менялось. Снимок до правки: `/var/folders/rk/c54jcbyn6yq2pk1v_6v72_3h0000gn/T/t53-bc-doc-audit-qmti4gwi`.
Это проверка документации, не независимый этап 03 или runtime-проверка.

## Итог review 2026-10-11

Документы уточнены по принятому полноценному raw-контракту; SCR-T53-015 — решение принято,
реализация не выполнена. Findings SCR-T53-012/013/014/016/017/020 остаются незакрытыми кодом.
Проверка всей перенесённой дельты B–C не обнаружила: реализация T-81 не перенесена и не заявляется.
Документарные проверки и границы evidence — proposal_review.md. Runtime validations NOT_RUN.

## Подготовка повторного этапа 03 — 2026-10-11

Авторская структурная проверка: 22 REQ имеют явные ссылки из AC; 17 AC присутствуют в плане,
неизвестных AC-ID нет. План r3 разобран Ruby Psych/YAML: 4 фазы, 9 validations. Исправлена
относительная ссылка proposal → t-63. Это не независимый verdict и не проверка реализации.
Для SPEC-005 ожидается отдельный reviewer context; запрос разрешения на агента отправлен.

## 2026-10-11 — объединение финансовых постановок

По решению пользователя уточнения T-81 перенесены в T-77; нормативные ссылки T-53 и
backlog обновлены. T-81 удалена по запросу пользователя как дубликат. Предыдущие записи о разделении задач
являются историей. Это смена адреса владельца без изменения raw scope или verdict SPEC-005.

## Выполнение плана r5 — первый шаг

- Добавлен исходный numeric envelope в TradeEvent и broker converter: presence/text сохраняются
  до legacy conversion; durable payload v2 и отложенный financial handoff ещё не завершены.
- Live handler запрещает apply факта при отказе intake; тест проверяет продолжение следующего факта.
- Begin/Finish source-pass registry ограничены timeout 5 секунд, включая detached shutdown context.
- EVD-T53-EXEC-001: `go test -mod=readonly ./internal/events -run TestRawTradeNumbers` — PASS:
  missing/empty/bad/negative, SQL-domain границы, точный decimal, finite float64 overflow.
  Это unit evidence, не доказательство durable restart AC-DATA-003.
- EVD-T53-EXEC-002: `go vet -mod=readonly ./internal/events` — PASS; gofmt, diff-check — PASS.
- EVD-T53-EXEC-003: unit suites order_stream/raw_intake — BUILD FAILED до тестов:
  internal/store/deal_store.go:92/189 использует отсутствующий Deal.ReportOrdinal. Оба файла
  совпадают с HEAD; основной checkout имеет ту же ошибку. Запрошено отдельное исправление
  базовой ошибки; без него связанные task validations заблокированы, tasks не COMPLETE.
- `make lint` — NOT_RUN как lint-проверка: Makefile не содержит target lint (exit 2).
- В текущем worktree неполный vendor; для проверок используется `-mod=readonly` без изменения
  go.mod/зависимостей. Для cache при необходимости используется разрешённый запуск вне sandbox.
- DB/live не запускались. Последующие зависимые этапы не объявлены выполненными.

Снимок проверенных events-входов EVD-T53-EXEC-001/002: `/private/tmp/t53-exec001-evidence-zri5s7rh`.


## Исправление регрессионных тестов и исследование T58 — 2026-10-12

По поручению пользователя выполнено в текущем worktree; основной checkout не изменялся.

- Исправлены все 11 тестов `internal/store/report_test.go`: nullable поля, PayoffRatio,
  доли вместо процентов, положительная magnitude drawdown, явный canonical provenance.
  Проверено различие доказанного нуля, NULL и числа без provenance.
  Полный store теперь компилируется; все 11 report-тестов PASS.
- Report fixture использует уникальную временную schema внутри общей `_test` БД и определения
  таблиц без строк public. Существующие T67 migrations применяются только к fixture schema;
  public и goose ledger не меняются. Унаследованные sequence defaults запрещены до INSERT.
  Это runtime query evidence, не проверка полного migration/FK/trigger lifecycle.
- Monitoring переведён на общую тестовую БД: уникальные account IDs, account-scoped cleanup,
  отсутствие CREATE DATABASE/goose и общей очистки robots. Ошибки cleanup видимы.
  Sentinel-тест подтверждает сохранность другого account/robot/position.
  Полный пакет PASS с `-race -count=2 -timeout=180s` после финальных изменений.
- `go vet -mod=readonly ./internal/store ./internal/monitoring ./internal/testdb` — PASS.
  goimports применён к изменённым Go-файлам. Makefile не содержит lint target; lint не заявляется.
- T58 исследована read-only в `shares_analyzer_test`: quantity/filled_quantity у finam_orders
  и observed_filled_quantity у finam_order_identities имеют numeric(20,6).
  Миграция 20261001000003 не применена. SELECT подтверждает округление 0.1234567 → 0.123457;
  unrestricted numeric сохраняет 0.1234567. Причина прежнего SQL precision failure подтверждена.
  Исследование: `go test -mod=readonly ./internal/testdb -run TestT58QuantitySchemaResearch -v -count=1`.
  Рекомендация — отдельно обновить схему тестовой БД существующей миграцией T58 и повторить
  round-trip проверку с безопасным fixture. Миграция public не выполнялась, oracle не ослаблен.

Защита: testdb.URL до соединения, проверка фактического current_database, суффикс `_test`,
запрет shares_analyzer; ограниченные таймауты. Рабочая БД и live broker не использовались.
Полная runtime-регрессия store/position/DI и финальная матрица AC остаются незавершёнными.
T53 остаётся IN_PROGRESS / этап 05; это дополнение не объявляет задачу COMPLETE.


## Продолжение T53 — 2026-10-12, после применения T58 в тестовой БД

Реализация production T53 в этом продолжении не менялась. Изменены интеграционные fixtures
position и добавлен сквозной SQL oracle; основной checkout не менялся.

| Evidence | Результат и область |
|---|---|
| EXEC-016 | PASS: `TestT58RoundTripPlaceStoreIndependentReadAndRecoveryProjection`, в том числе race. Точное заполненное количество сохраняется, читается независимым соединением и проходит recovery projection/RestorePositions. Проверка schema показала applied=true для 20261001000003; filled_quantity/observed_filled_quantity — numeric. Сам исполнитель миграцию не запускал. |
| EXEC-017 | PASS: `go test -mod=readonly -race ./internal/events ./internal/trading_robot/order_stream ./internal/trading_robot/raw_intake ./internal/trading_robot/attribution -count=1 -timeout=180s`. Полные четыре пакета. |
| EXEC-018 | PASS: `go test -mod=readonly -race ./internal/store -run '^TestRaw(Trade|SourcePass)' -count=1 -timeout=120s`. Обычный полный package build, без прежнего file-list обхода. |
| EXEC-019 | PASS: `go test -mod=readonly -race ./internal/trading_robot/position -run '^TestT53RawToSQLPositionBook$' -count=1 -timeout=60s`. Реальные raw/identity/position/known-trade stores; unresolved до evidence не создаёт known trade; late evidence → apply; entry/exit дают gross 500; новый resolver не дублирует два исполнения; external не меняет known trades/PnL. Raw таблицы — отдельная schema той же тестовой БД; production stores — общий public с уникальным account. |
| EXEC-020 | PASS: `go test -mod=readonly -race ./internal/trading_robot/position -count=1 -timeout=180s`, 26.797s. Полный пакет после исправления account в fake orders. Последнее дополнение external в EXEC-019 проверено отдельным прогоном; остальной код после full run не менялся. |
| EXEC-021 | PASS: `go test -mod=readonly -race ./internal/trading_robot/position ./internal/di -run 'TestT53|TestBuildRawIntakeStack|TestT58RoundTripPlaceStoreIndependentReadAndRecoveryProjection' -count=1 -timeout=120s`. Не полный DI suite. |
| EXEC-022 | PASS: `go vet -mod=readonly` для events/store/order_stream/raw_intake/attribution/position/di/monitoring/testdb; goimports и diff whitespace check. |

Удалена предварительная очистка общего account-1 из setupDBTestDB. DB fixtures в
`db_integration_test.go`, `trade_apply_db_test.go`, `trade_apply_e2e_test.go`,
`trade_recovery_db_test.go` используют уникальный account, общий helper адресной cleanup с
проверкой ошибок и таймаутом; fake trade/order account согласован с fixture. Round-trip T58
также изолирован. Полный position runtime подтверждает совместимость этих изменений.

Остаётся итоговая сверка REQ/AC/CON и закрытие phase checkpoints. Полные runtime store/DI
не заявляются: migration suites включают создание отдельных БД и goose/дочерние go-процессы;
их перенос на общую тестовую БД не выполнен. Их отсутствие нельзя подменять целевым PASS.
Статус остаётся 05 IN_PROGRESS; этап 06 ещё не выполнен.


## Исправления findings финального ревью — 2026-10-12

Основание: пользователь «проанализируй дефейты и исправь». Исходные контрпримеры
FV-001…005 сохранены в final-verification.md; production и regression tests исправлены
в текущем worktree. REQ/AC/CON не ослаблены, T77/T79 scope не перенесён в T53.

- FV-001: внешний ApplyTrade при подключённом resolver проходит raw guard. Только resolver
  выдаёт приватный context marker на точный event для внутреннего T34 apply без рекурсии.
  SQL oracle проверяет external/conflict/unresolved/отсутствующий raw fact, отсутствие новых
  known trades/PnL и успешное применение доказанного факта.
- FV-002: bounded retry conflict CAS сохраняет противоречивое evidence при изменении статуса
  конкурентом. Unit и SQL oracle проверяют победивший attributed → conflict, историю и no apply.
- FV-003: ExternalReplay определяется key принятого external transition, а не наличием audit row.
  Повтор отклонённого key остаётся typed conflict; принятый key остаётся replay. Unit + SQL PASS.
- FV-004: ResolvePending фиксирует replay pass и fact-pass observation до попытки применения;
  сохранённые payload/first_received_at не меняются. Ошибка observation не даёт apply, проход failed;
  registry failure остаётся диагностической деградацией. DI подключает recorder обязательно.
- FV-005: quarantine показывает numeric/content-conflict причины из durable evidence.
  Дополнительно price1e400 сохраняет причину finite-float64 отказа вместе с точным SQL decimal;
  diagnostic numeric_error не входит в comparator broker content. Добавлен apply_started log,
  проверены start→failure, correlation и отсутствие raw payload в логах.

EXEC-023 — PASS: `go test -mod=readonly -race ./internal/events ./internal/trading_robot/order_stream ./internal/trading_robot/raw_intake ./internal/trading_robot/attribution ./internal/trading_robot/position ./internal/monitoring -count=1 -timeout=180s`.
Полные шесть пакетов; position 32.869s, monitoring 2.603s. После добавления log oracle и редакции
разделителя numeric reason полный attribution/raw_intake race повторён — PASS (2.205s/1.743s).

EXEC-024 — PASS: raw store (`TestRawTrade|TestRawSourcePass`) с race; DI
`go test -mod=readonly -race ./internal/di -run 'TestT53|TestBuildRawIntakeStack' -count=1 -timeout=120s`.
Первый совместный store/DI запуск выявил отсутствующий decimal import в новом DI assertion;
import исправлен, DI повторён PASS. Это не скрывает первоначальный BUILD FAIL.

EXEC-025 — PASS: `go vet -mod=readonly` для events/store/order_stream/raw_intake/attribution/
position/di/monitoring/testdb после исправления import; goimports изменённых файлов, diff --check.
Только тестовая БД, без public migrations, основной checkout не изменялся.

Закрытие конкретных findings не является заявлением COMPLETE всей T53: итоговая матрица
REQ/AC/CON, phase checkpoints и общая приёмка остаются отдельным незавершённым результатом.

Повторная проверка исправлений агентом подтвердила закрытие FV-001…005 без новых findings
в correction scope. COR-004/FIX-004 CLOSED; исходные FAIL сохранены в final-verification.md.
Проверенный post-fix manifest: `/private/tmp/t53-correction-verified-dt8c7lu6/manifest.json`.
Это SHA-256 файлов source/test девяти пакетов и REQ/AC/CON/plan; само по себе не копия исходников.
Общая T53 остаётся IN_PROGRESS до завершения полной матрицы и checkpoints.
