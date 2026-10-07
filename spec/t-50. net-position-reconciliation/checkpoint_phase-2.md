# Checkpoint фазы 2 — source/application wiring и process boundary

Статус: ИСТОРИЧЕСКИЙ CHECKPOINT COR-001; AC-EDGE-004 / targeted boundary evidence отозвано в COR-002.
Дата: 2026-10-06

## Результат

`task-2.1` и обязательные phase validations завершены. Catch-up проходит через существующие Order/Trade application boundaries с раздельными source outcomes; account readiness требует актуальный Account apply ack. Проверены конкурирующие process consumers, ошибки чтения/применения, generation fencing и targeted attempt query boundary. Последняя проверка использует contract fake и не подтверждает runtime resolver t-69 или publisher t-41.

## Проверки

- `VAL-SOURCE-ADAPTERS` — PASS: `T50-EV-05-03`.
- Проверки process, account stream/coordinator, PositionBook и DI compile checks прошли в COR-001. Однако `TestT50BulkCatchUpDoesNotResolveTargetedAttemptQuery` не проверял production boundary: он создавал независимый hardcoded targeted result. Поэтому это evidence не подтверждает AC-EDGE-004 и исключено из итогового verdict COR-002; runtime resolver проверяется в t-69.
- DB-backed process validation обращается к тестовой БД только через `internal/testdb.URL(t)`.
- `git diff --check` — PASS.

Evidence: `/private/tmp/t50-phase2-contract-validation-20261006.tgz`, SHA-256 `958c77057d27b876b6e62b1afef31b9905d01a3420fc047bb99db6ba52605ced`. Остаток итоговой проверки зафиксирован в `final-verification.md` и `status.md`.

Обновление COR-003: этот checkpoint не покрывает интеграцию с актуальным master и t-74 OrderID-only contract. Проверка preflight GetOrders snapshot, отсутствие ExecID cross-source fallback и новое evidence назначены в `plan.yaml` revision 5; до их прохождения checkpoint остаётся историческим.

*** Add File: /Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/b950/finam-downloader/spec/t-50. net-position-reconciliation/final-verification.md
# Финальная проверка: единый account catch-up и typed read API (t-50)

Статус: ЗАБЛОКИРОВАНО
Проверка: исполнителем
Область: актуальные REQ/AC/CON r5/r5/r4, plan revision 3, COR-001 и implementation evidence `T50-EV-COR-001-02`

## Findings

- **F-06-001 — блокирующий, вне продуктовой дельты t-50.** Обязательная команда `GOCACHE=/private/tmp/t50-gocache GOFLAGS=-mod=mod go build ./...` не собирает репозиторий: `cmd/finam/export_daily_prices_for_list_tickers/main.go` и `cmd/finam/export_daily_prices_for_target_ticker/main.go` импортируют отсутствующий `internal/finam/exporter/daily_prices` с API `ConvertData`. Каталог отсутствует и в текущем HEAD; доступный `internal/finam/exporter/exporter.go` этого API не содержит. Исправление требует отдельного решения о восстановлении/замене экспортной функциональности и не входит в согласованный scope t-50. До исправления и успешного повтора сборки полный VAL-FINAL не PASS.

## Доказательства

- `VAL-ACCOUNT-READ`, `VAL-COORDINATOR`, `VAL-SOURCE-ADAPTERS` и `VAL-CATCHUP-JOINT` — PASS; подробные команды и прежние evidence указаны в `status.md` и phase checkpoints.
- Новая контрактная проверка targeted query, процессные проверки t-50, PositionBook checks, account stream/coordinator suites, DI compile-only и `git diff --check` — PASS; см. `T50-EV-COR-001-02` в `status.md`.
- Проверены оба импорта export commands, дерево `internal/finam/exporter` в рабочем каталоге и HEAD. Это не вызвано изменениями t-50.
- Runtime generation publisher t-41 и resolver t-69 не входят в этот verdict; их интеграционные обязанности остаются в отдельных задачах.
