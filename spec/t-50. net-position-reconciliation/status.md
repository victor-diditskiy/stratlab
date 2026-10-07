# Статус: Единый account catch-up и typed read API (t-50)

Общий статус: COMPLETE
Текущий этап: 06 — ГОТОВО К ПРИЁМКЕ; COR-003 завершён.
Последнее обновление: 2026-10-07

## Текущий прогресс

- 2026-10-07: пользователь поручил сначала исправить перенос в t-50 worktree и актуализировать задачу. Создан изолированный `/private/tmp/t50-master-integration-20261007`, ветка `codex/t50-master-integration`; `master` HEAD `8980ccf` слит в него без изменения основного checkout. Baseline документов COR-002: `/private/tmp/t50-cor003-integration-baseline/source-docs/`; конфликтные стороны CHANGELOG/order_apply и source/master trade_recovery сохранены в sibling directories.
- Слияние разрешено в `CHANGELOG.md` и `internal/trading_robot/position/order_apply.go`: сохранены t-50 process catch-up и t-74 OrderID-only identity; добавлен общий preflight GetOrders snapshot до первого application side effect. В `trade_recovery.go` удалено сопоставление Trade.OrderID с operation ExecID.
- F-06 исправлен: Trade attribution использует OrderIdentityID/canonical OrderID без ExecID fallback; оба GetOrders recovery пути проверяют snapshot до применения. Независимый SPEC-007 — PASS без findings на master HEAD a693d041366c16cb82c2489e814d3ea7bffe212a.
- 2026-10-07: plan r5 исправлен после проверки структуры: AC coverage и VAL-SOURCE-ADAPTERS находились вне записи `task-2.1`; YAML теперь валиден, AC-EDGE-007 закреплён за task и фазой. Комментарии Order/Trade DTO синхронизированы с правилом ExecID-only diagnostics.
- После коммитов task-2.1 (`381f638`), task-2.2 (`7e4f578`) и checkpoint (`d4a4ad6`) интеграционная ветка синхронизирована с текущим master `08e679c`; конфликты `CHANGELOG.md`/`shared.go` разрешены, итоговый merge `2f66d2d` fast-forward перенесён в master. `go test ./internal/trading_robot/position -count=1` и `git diff --check` прошли. Push не выполнялся.
- Незакоммиченный WIP основного checkout сохранён: t-41 документы в stash `stash@{0}`, t-69 файлы восстановлены как локальные изменения; исходные t-50 proposal и конфликтные baseline сохранены в `/private/tmp/t50-master-checkout-wip-20261007/` и `/private/tmp/t50-t41-stash-conflicts/`. Текущий master checkout по-прежнему содержит посторонний unstaged/untracked WIP.
- Финальные validations на изолированной ветке codex/t50-finalize от master HEAD a693d041366c16cb82c2489e814d3ea7bffe212a: полный position suite, DB-backed Trade coverage через internal/testdb.URL(t), целевой DI process test, account_stream (изолированный запуск), account_reconciler, monitoring SetSupervisorAlive test и go build ./... — PASS. DB tests использовали test helper с *_test guard. При первом параллельном запуске DB suites один account_stream test упал; отдельный повтор account_stream завершился PASS.
- Дополнительный полный `go test ./internal/monitoring -count=1` завершился FAIL в двух DB-backed тестах метрик: ожидали ноль роботов, но получили 116 из общей тестовой БД. Эта проверка не входит в VAL-FINAL; suite и данные не изменялись. Целевой тест SetSupervisorAlive прошёл.
- Перенос в master 2026-10-07: task-2.2 коммиты `705fc88` и `c34b4a3` применены без потери незакоммиченного WIP. `go test ./internal/trading_robot/position -count=1`, process catch-up tests и compile-only DI/account/coordinator suites — PASS. Дублирующий `uuid` import, возникший из-за разницы версий теста, устранён в `c34b4a3`.
- Незакоммиченный WIP исходного master checkout не переносился. Метод HealthRegistry.SetSupervisorAlive перенесён в изолированную ветку по поручению пользователя; он атомарно обновляет только SupervisorAlive. Добавлен unit test, который проверяет сохранение остальных readiness flags.


- COR-001 остаётся закрытым по прежнему evidence. Новый correction cycle COR-002 открыт поручением пользователя «исправь все найденные проблемы»; журнал и границы: [fixes-and-updates.md](fixes-and-updates.md).
- F-01 подтверждён как runtime-owner t-41 и не переносится в t-50. F-02 пересмотрен по требованиям t-34: отсутствие cursor не блокирует volume coverage. Реализована сверка суммы Trade.size с фактическим filled_quantity каждой заявки всех удерживаемых позиций счёта; planned position.size не подменяет fill при частичном исполнении.
- F-03: удалён `TestT50BulkCatchUpDoesNotResolveTargetedAttemptQuery`, который создавал независимый hardcoded goroutine и не проверял production resolver boundary. Статический caller review не нашёл targeted resolver в t-50; production resolver остаётся t-69.
- F-04/F-05: proposal уточнён по владельцам TTL/admission; COR-002 проверки прошли только на его исходном target tree и не являются evidence для integration tree.
- COR-002 остаётся историческим. COR-003 закрыт после SPEC-007 PASS, обязательных validations и финального 06; production обязанности t-41/t-69 и net reconciliation t-73 остаются вне scope T-50.
- Снимок документов/code до COR-002: `/private/tmp/t50-cor002-baseline/`; HEAD на входе `df29e1613310362f7995a7c519d2df2f9da24ff5`. `internal/monitoring/health_registry.go` содержал пользовательское unstaged изменение; оно сохранено и не редактировалось.

- Correction cycle `COR-001` CLOSED: [fixes-and-updates.md](fixes-and-updates.md). Пользователь уточнил порядок: принять t-50 до runtime-работ t-41/t-69; их отдельные integration handoff добавлены, t-50 сохраняет все REQ/AC.
- REQ/AC закрепляют apply ack для идентичного live Account frame, сохранение receive timestamp через очереди и полную auth/transport/subscription identity от t-41.
- SPEC-001-F01, SPEC-002-F01, SPEC-003-F01 и SPEC-005-F01 нормативно закрыты. SPEC-004 подтвердил полную generation identity; последующая author-side сверка выявила, что r4 явно запрещала freshness ack старого кадра, но не изменение им canonical payload/version или persisted event/snapshot. Delta исправлена в REQ/AC/CON r5/r5/r4; независимый SPEC-005 подтвердил её без новых findings.
- Основной scope: Order/Trade account catch-up, canonical AccountState read/freshness; net/watermark/gate принадлежат t-73.
- Решение пользователя: вариант A — unary `AccountService.GetAccount` не является catch-up source; readiness требует Order/Trade apply outcome и отдельный live Account frame apply ack текущего поколения.

## Baseline и сохранённый WIP

- Исходный HEAD: `50add9a09cd38daf4a9acc7ebc52adf76971e91f`.
- Снимок pre-flow WIP: `/private/tmp/t50-taskflow-baseline-20261005.tgz`; SHA-256 `a861c38de2271060bdaa1c7fe9e409d068befb28a96ef4dc1631c1a62e5e2e4b`.
- Снимок включает исходные версии текущих t-50 proposal/review, связанные t-41 proposal/requirements/AC/constraints/review/stage log и t-73 proposal. На момент baseline t-50 и t-73 документы были untracked, а указанные t-41 документы — изменённый WIP относительно HEAD.
- Snapshot перед синхронизацией status и correction log: `/private/tmp/t50-cor001-status-sync-baseline/current-docs.tgz`, SHA-256 `bddd35465a6de76b0048b80a6c83295407b882c90533144e3277f021994e091a`.
- Snapshot перед изменением порядка внешних зависимостей в плане и добавлением task handoff artifacts: `/private/tmp/t50-ordering-baseline/docs.tgz`, SHA-256 `3e1c117535ae56a68591b6f173e25fa191104301f870f3132db49df5f13c0283`.
- Snapshot перед добавлением конкретных runtime integration REQ/AC/CON в t-41/t-69: `/private/tmp/t41-t69-runtime-req-baseline/current.tgz`, SHA-256 `b54d8ab048610b3f1dda1118156a1ffaf82308e4c6b695c338d5f68ef40e41e5`.
- Непосредственно перед редакцией по SPEC-003 текущие REQ/AC/CON, verification и status сохранены в `/private/tmp/t50-spec003-authoring-baseline/`.
- Непосредственно перед редакцией по SPEC-005 документы текущего SPEC-004 сохранены в `/private/tmp/t50-spec004-authoring-baseline/`.
- Сохранять все исходные пользовательские изменения; destructive reset/clean не использовать.

## Проверки и approvals

- До этапа 03 требования прослежены по текущим Order/Trade recovery и Account stream/reducer путям; отдельные команды тестов не запускались.
- Независимый SPEC-001 трассировал Order/Trade recovery, Account stream/reducer, ограничение GetTrades, targeted query t-69 и границу t-73. Для неизменённых областей SPEC-002/003 используют его evidence; повторная проверка этих путей не выполнялась.
- SPEC-001: verdict `ТРЕБУЕТ ДОРАБОТКИ`, SPEC-001-F01 — не хватало AC для apply ack идентичного live Account frame после reducer dedup. Исправлено в REQ/AC r2 и закрыто нормативно независимым SPEC-002.
- SPEC-002 проверил delta r2 и выявил SPEC-002-F01: normative REQ/AC/CON не гарантировали receive timestamp до очередей, хотя reducer назначал `time.Now()` при обработке. Evidence snapshot: `/private/tmp/t50-spec002-review-20261005.tgz`, SHA-256 `66f440ec35e61732e891ae6ec5e24b02f66b2315de962ab82bcf6f2fce13de03`.
- SPEC-002-F01 исправлен в requirements r3, AC r3 и constraints r2. Независимый SPEC-003 проверил delta и выявил SPEC-003-F01: t-50 не различал auth/transport/subscription generations, поэтому задержанный кадр прежней локальной подписки мог подтвердить freshness при неизменном transport generation.
- SPEC-003-F01 исправлен в requirements r4, AC r4 и constraints r3; добавлен AC-EDGE-006 для старой subscription generation после переподписки. SPEC-004 подтвердил согласованность с fencing/apply ack t-41 и не нашёл новых findings.
- Перед фиксацией перехода к планированию сверены t-41 REQ-INV-002 и AC-CONC-009: old-generation frame должен быть no-op для business state. Автор добавил в r5 явный запрет менять payload/version и persisted event/snapshot, а AC-EDGE-006 проверяет нулевой state/evidence/event delta до нового current-generation frame. Независимый SPEC-005 подтвердил delta; verification.md сохраняет SPEC-005 и историю SPEC-004/003/002.
- Этап 03 завершён: SPEC-005 `ГОТОВО К ПЛАНИРОВАНИЮ`.
- Составлен `plan.yaml` revision 1 на базе SPEC-005. Перед созданием снимок `status.md` и отметка об отсутствии plan.yaml сохранены в `/private/tmp/t50-plan-baseline/`.
- План разделяет account frame/read API, coordinator core и process/source wiring; назначает каждому AC task/phase validation, не дублируя проверку. Фактические тесты и сборка не запускались на этапе 04.
- Пользователь одобрил полный execution plan 2026-10-06 («одобряю»); задачи task-1.1 и task-1.2 начаты. Baseline до реализации: `/private/tmp/t50-execution-baseline/`; снимок status и отсутствия plan до approval: `/private/tmp/t50-plan-baseline/`.
- Scope-кодовые пакеты были чисты перед стартом; посторонние изменения в spec/backlog и других задачах сохранены без изменений.

## Этап 05 — текущий инкремент

- Фаза 1 завершена и APPROVED по полному разрешению плана; checkpoint: [checkpoint_phase-1.md](checkpoint_phase-1.md). `task-1.1`/`VAL-ACCOUNT-READ` и `task-1.2`/`VAL-COORDINATOR` — PASS.

- Введён `AccountFrame` с `ReceivedAt` и полной `GenerationIdentity`; adapter фиксирует время до нормализации proto и получает identity через supplier от t-41. Provider ждёт reducer apply outcome; reducer отбрасывает старую identity, хранит version/evidence отдельно от payload и выдаёт immutable `AccountRead`. Идентичный кадр получает ack после reducer dedup без новой записи; failed persist/rejected identity не двигают read evidence.
- `account_reconciler.Coordinator` встроен в process DI и вызывается при startup и потере Order/Trade stream. Он объединяет вызовы по account+трём поколениям, ограничивает общий deadline/attempt rounds, различает read/apply outcomes и проверяет identity после источников. Order применяет через существующий `ApplyOrderState`; Trade — через `ApplyTrade`. Строгий catch-up отказан при неатрибутируемом Order. **Историческое состояние до COR-002:** bounded `GetTrades` всегда завершался incomplete из-за предположения, что требуется API coverage boundary. `ReconcileSymbol` оставлен с собственным targeted исходом.
- Подтверждённые проверки: `env GOCACHE=/private/tmp/t50-gocache GOFLAGS=-mod=mod go test ./internal/account_stream ./internal/trading_robot/account_reconciler` — PASS; `env GOCACHE=/private/tmp/t50-gocache GOFLAGS=-mod=mod go test ./internal/trading_robot/position -run 'TestApplyOrderState_UnknownRobot|TestReconcileFromOrdersFallback|TestRecovery_'` — PASS; `env GOCACHE=/private/tmp/t50-gocache GOFLAGS=-mod=mod go test ./internal/di -run '^$'` — PASS (compile only); `git diff --check` — PASS.
- Дополнительные проверки 2026-10-06: `GOCACHE=/private/tmp/t50-gocache GOFLAGS=-mod=mod go test ./internal/account_stream -run '^TestReducerIntegration_'` — PASS через `internal/testdb.URL(t)` на изолированной тестовой БД; `GOCACHE=/private/tmp/t50-gocache GOFLAGS=-mod=mod go test ./internal/trading_robot/position -run 'TestApplyOrderState_UnknownRobotIgnoredFor|TestReconcileFromOrdersFallback|TestRecovery_'` — PASS; coordinator tests и DI compile-only — PASS; `git diff --check` — PASS.
- `GOCACHE=/private/tmp/t50-gocache GOFLAGS=-mod=mod go test ./internal/di -run '^TestT63Task65ProductionAssembliesAreAccountScoped$' -count=1` — PASS на тестовой БД. Подтверждены account-scoped assembly, process startup и stream-loss callback; тест отдельно не утверждает t-50 catch-up outcomes/readiness.
- Evidence `T50-EV-05-02`: проверенное состояние текущего интегрированного среза сохранено в `/private/tmp/t50-phase1-integrated-20261006.tgz` (SHA-256 `3db350c0558cc140c77f61abb4c5ad7f9fe8c50f641e86440d77452b610c1642`). Evidence покрывает перечисленные account/coordinator/позиционные unit checks и DI compile-only; полные DB-backed и process integration validations остаются незапущенными.
- Полный тестовый запуск `./internal/di` ранее был прерван без вывода; этот запуск не заменяет целевые проверки. Новые DB-backed и process-level проверки ниже выполнены отдельно.
- `VAL-SOURCE-ADAPTERS` — PASS в COR-001 по тогдашнему контракту: `T50-EV-05-03` покрывает прежний incomplete outcome, отказ неатрибутируемого Order/чужого Trade, read/apply failures и существующие идемпотентные Order/Trade пути. Этот evidence не является validation нового volume coverage COR-002.
- `T50-EV-05-03`: `GOCACHE=/private/tmp/t50-gocache GOFLAGS=-mod=mod go test ./internal/di -run '^TestT50RobotProcessCatchUpKeepsSourceOutcomesAndAccountAckSeparate$' -count=1` — PASS на `*_test` БД; `go test ./internal/trading_robot/position -run 'TestRecovery_DedupTradeID|TestApplyTrade_IdempotentTradeID|TestApplyOrderState_UnknownRobotIgnoredForMissingPosition|TestReconcileFromOrdersFallback' -count=1` — PASS; `go test ./internal/account_stream ./internal/trading_robot/account_reconciler` — PASS; `go test ./internal/di -run '^$'` — PASS (compile-only); `git diff --check` — PASS. Состояние кода сохранено в `/private/tmp/t50-task05-phase1-validation-20261006.tgz` (SHA-256 `84f9d5dc4d80b8680b88063918e69066923f05f3509d62109125b0999a8d9e9b`).
- `T50-EV-05-04`: `go test ./internal/di -run '^TestT63Task65ProductionAssembliesAreAccountScoped$' -count=1` — PASS на `*_test` БД; подтверждает production assembly, startup и stream-loss callback. Совместно с новым T50 process test проверены фактические caller/DI outcomes, source read/apply errors и отдельный live Account ack.
- `FIX-001` COR-001: process concurrency и результаты источников (singleflight, ошибки чтения/применения, отдельный Account ack и readiness) проверены в `T50-EV-COR-001-01`; фазовый joint verdict закрыт в `T50-EV-COR-001-02`.
- По разрешению пользователя от 2026-10-06 восстановлен отсутствовавший `internal/finam/exporter/daily_prices`, ранее блокировавший обязательную сборку: daily OHLC агрегируется по ticker/date, volume суммируется, liquidity считается как сумма `Close * Vol`; consumers используют прежний `ConvertData` API.

### Фаза 2 и итоговая проверка COR-001 (историческое evidence; итоговый COMPLETE отозван в COR-002)

Пользователь уточнил, что runtime t-41/t-69 выполняется отдельно, а t-50 принимается раньше. Plan revision 3 отделяет компонентную приёмку t-50 от последующей runtime-интеграции. В t-41 добавлены draft REQ-REC-010 / AC-REC-011 / CON-OWN-006 для publisher и generation lifecycle; в t-69 — draft REQ-REC-005 / AC-REC-005 / CON-OWN-004 для targeted query isolation.

COR-001 подтвердил process singleflight и раздельные outcomes; current identity и Account apply ack; fencing старых generation results; ошибки чтения/применения. Заявленная тогда контрактная изоляция targeted attempt query исключена из evidence в COR-002: тест не вызывал resolver. DB-backed проверки COR-001 использовали только `internal/testdb.URL(t)` на `*_test` БД. FIX-002/003 не доказывают runtime готовность t-41/t-69.

- Целевые process/account-stream/coordinator suites, проверки PositionBook и DI compile-only прошли в COR-001; `git diff --check` — PASS. Тест `TestT50BulkCatchUpDoesNotResolveTargetedAttemptQuery` также завершался PASS, но его результат не доказывает AC-EDGE-004; подробность в checkpoint phase 2 и COR-002.
- Проверка `GOCACHE=/private/tmp/t50-gocache GOFLAGS=-mod=mod go build ./internal/finam/exporter/daily_prices ./cmd/finam/export_daily_prices_for_target_ticker ./cmd/finam/export_daily_prices_for_list_tickers` — PASS; новый API и оба consumer command компилируются. `git diff --check` — PASS.
- Evidence сборки exporter и его consumers: `T50-EV-06-01`, `/private/tmp/t50-final-validation-20261006.tgz`, SHA-256 `9e0fb10f5e0c6dfc7926d6612f829fc3b76a092fdcebcf435ebd5c922ebf6ab8`.
- На момент COR-001 сборка после исправления feature importance, Matador security-type screen и `HealthRegistry.SetSupervisorAlive` завершилась PASS. Это историческая проверка прежнего WIP, не доказательство текущего COMPLETE.
- `.gitignore` скрывал source каталоги с именами `matador` и `daily_prices`; добавлены точечные исключения для `internal/console/matador/` и `internal/finam/exporter/daily_prices/`, чтобы source files были видимы в diff.
- Итоговое evidence полного состояния: `T50-EV-FINAL-01`, `/private/tmp/t50-final-verified-20261006.tgz`, SHA-256 `fd87645bc9275f463ce60fe53094efb691dc1cae11eec4df2b8db8454041f542`.
- COR-001 был закрыт по прежним требованиям и evidence; его общий COMPLETE отозван после findings COR-002. Runtime wiring/resolver t-41/t-69 остаются отдельными задачами.

## COR-002 — текущий correction cycle

- Документационные corrections внесены: устранены устаревшие утверждения о t-50-owned TTL/open gate, уточнены владельцы t-41/t-69 и внесены findings F-01…F-05 в журнал.
- Кодовая коррекция завершена: Trade recovery возвращает coverage outcome; DI выдаёт `SourceApplied` только при совпадении объёмов по каждой положительной заявке. Account-wide held-position query исключает зависимость от in-memory robot segments. Недостающий объём, неизвестный fill/identity и отсутствие order linkage сохраняют incomplete.
- Task-2.1 / FIX-005 и FIX-006 завершены: ложный targeted-query test удалён, граница сверена; proposal согласован с t-36 freshness policy.
- Task-2.2 / FIX-004: реализация и behavior validation выполнены. `TestDB_TradeCatchUpCoverageUsesPerOrderFills` проверяет partial open по фактическому fill, per-order anti-netting, нулевой fill без трейдов и положительный Trade против нулевого fill. `TestT50RobotProcessCatchUpKeepsSourceOutcomesAndAccountAckSeparate` подтверждает связку source outcome и отдельного Account apply ack.
- Проверки 2026-10-07 после SPEC-006-F01 коррекции: `GOCACHE=/private/tmp/t50-cor002-gocache GOFLAGS=-mod=mod go test ./internal/di -run '^TestT50RobotProcessCatchUpKeepsSourceOutcomesAndAccountAckSeparate$' -count=1` — PASS; `GOCACHE=/private/tmp/t50-cor002-gocache GOFLAGS=-mod=mod go test ./internal/trading_robot/position -run '^TestDB_TradeCatchUpCoverageUsesPerOrderFills$' -count=1` — PASS на `*_test` БД; `GOCACHE=/private/tmp/t50-cor002-gocache GOFLAGS=-mod=mod go build ./...` — PASS; `git diff --check` — PASS.
- `rg` по `internal/di` и `internal/trading_robot` не нашёл targeted attempt resolver/caller в t-50. SPEC-006-F01 исправлен в REQ/AC/CON/code/test; независимый reviewer подтвердил PASS. Полная сборка и обе целевые проверки повторены после последней кодовой коррекции; COR-002 закрыт.
- `T50-EV-COR-002-02`: current worktree `HEAD df29e1613310362f7995a7c519d2df2f9da24ff5` + scoped COR-002 diff; две целевые проверки, `go build ./...`, `git diff --check` и независимый SPEC-006 PASS.
- `T50-EV-FINAL-01` — исторический архив WIP, не подтверждающий текущий target tree; его заменяет итоговое COR-002 evidence `T50-EV-COR-002-02`.
