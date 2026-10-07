cycle_id: COR-001
state: CLOSED
fixes: [FIX-001, FIX-002, FIX-003]
scope: "Довести t-50 phase-2 VAL-CATCHUP-JOINT до PASS без ослабления REQ/AC: process concurrency/outcomes и контрактные границы generation lifecycle t-41 и targeted query t-69. Runtime-реализации t-41/t-69 и их собственные plan gates выполняются отдельно."
approval: "2026-10-06, пользователь: «проработай и выполняй» после перечисления blockers фазы 2."

## FIX-001 | phase joint validation не подтверждает process concurrency | результат: одна process assembly объединяет конкурирующие catch-up вызовы; проверены оба источника, ошибки чтения/применения, account ack и readiness | impact: status/checkpoint и process tests; REQ/AC/CON без изменения | task-2.1 / T50-EV-COR-001-01 | VERIFIED

## FIX-002 | t-41 runtime owner не входит в t-50 | результат: t-50 принимает полную identity, фиксирует её на stream handle и fences старый результат; в t-41 добавлены draft REQ-REC-010 / AC-REC-011 / CON-OWN-006 для реального publisher и trigger; handoff: [integration-contract-t50.md](../t-41.%20price-stream-staleness-closing/integration-contract-t50.md) | impact: AC/REQ/CON t-50 без изменения; plan t-50 r3 проверяет consumer boundary через generation-provider contract fake, не объявляя production lifecycle t-41 завершённым; нормативная delta t-41 остаётся отдельной обязанностью | t-50 / VAL-CATCHUP-JOINT PASS (`T50-EV-COR-001-02`); runtime t-41 — отдельно | VERIFIED; цикл закрыт в `final-verification.md`

## FIX-003 | AC-EDGE-004: bulk catch-up не подменяет targeted attempt outcome | результат: в t-69 добавлены draft REQ-REC-005 / AC-REC-005 / CON-OWN-004 и handoff [integration-contract-t50.md](../backlog/t-69.%20durable-placement-attempts/integration-contract-t50.md), фиксирующие независимое владение attempt evidence и проверку bulk/targeted race | impact: AC/REQ/CON t-50 без изменения; plan t-50 r3 проверяет границу через contract fake; нормативная delta t-69 остаётся отдельной обязанностью, фактический resolver принимается отдельно | t-50 / VAL-CATCHUP-JOINT PASS (`T50-EV-COR-001-02`); runtime t-69 — отдельно | VERIFIED; цикл закрыт в `final-verification.md`

### Статический разбор и границы

- t-41 имеет proposal и REQ/AC/CON; `task.md` добавлен при восстановлении flow. Независимый SPEC-03 verification и `plan.yaml` отсутствуют; код generation lifecycle отсутствует, а `SetAccountGenerationIdentity` вызывается только тестом.
- t-69 находится в `spec/backlog/`; `task.md` добавлен при восстановлении flow. Requirements/AC/constraints помечены унаследованными и требующими ревизии, а verification прежней объединённой постановки заблокирована findings VER-001—006. В runtime есть контракт `OrderService.GetOrder`, но нет attempt resolver/placement lifecycle, который его вызывает.
- T-50 requirements/AC/constraints остаются r5/r5/r4. Исправления не объявляются принятыми нормативными решениями, пока не пройдены соответствующие full-flow stages и обязательный независимый SPEC-03.

## Выполнено в COR-001

- `RealAccountStreaming` теперь считывает identity один раз при создании stream handle; каждый его кадр сохраняет это поколение. Добавлен тест late response после subscription cutover.
- Process-level tests подтверждают singleflight конкурирующих consumers, per-source read/apply outcomes, fail-closed readiness и отдельный Account frame ack.
- Evidence: `T50-EV-COR-001-01`, `/private/tmp/t50-cor001-integrated-20261006.tgz`, SHA-256 `597ea7ac61fa5796b53eef7cd3da453c1401552cde5f9d6e03494ecd33f3e9fc`; `go test ./internal/account_stream ./internal/trading_robot/account_reconciler -count=1`, targeted t-50 DI tests, DI compile-only и `git diff --check` — PASS.
- Перед синхронизацией status и этого журнала сохранён snapshot: `/private/tmp/t50-cor001-status-sync-baseline/current-docs.tgz`, SHA-256 `bddd35465a6de76b0048b80a6c83295407b882c90533144e3277f021994e091a`.
- Перед изменением порядка внешних зависимостей в плане и добавлением task handoff artifacts сохранён snapshot: `/private/tmp/t50-ordering-baseline/docs.tgz`, SHA-256 `3e1c117535ae56a68591b6f173e25fa191104301f870f3132db49df5f13c0283`.
- Phase-2 contract evidence сохранено в `/private/tmp/t50-phase2-contract-validation-20261006.tgz`, SHA-256 `958c77057d27b876b6e62b1afef31b9905d01a3420fc047bb99db6ba52605ced`; `VAL-CATCHUP-JOINT` прошла.
- Пользователь одобрил восстановление exporter API и устранение оставшихся compile blockers. `VAL-FINAL` PASS, все FIX VERIFIED; COR-001 закрыт по `T50-EV-FINAL-01`, `/private/tmp/t50-final-verified-20261006.tgz`, SHA-256 `fd87645bc9275f463ce60fe53094efb691dc1cae11eec4df2b8db8454041f542`.

## COR-002 — исправление итоговых findings (CLOSED)

```yaml
cycle_id: COR-002
state: CLOSED
fixes: [FIX-004, FIX-005, FIX-006, FIX-007, FIX-008]
scope: "Исправить документацию/evidence t-50 и собственные кодовые/validation дефекты по findings F-01…F-05; не переносить production lifecycle t-41 или resolver t-69 в t-50; Trade completeness доказывается per-order volume parity с фактическими fills удерживаемых позиций."
approval: "2026-10-07, пользователь: «исправь все найденные проблемы — сначала документацию, потом код, следу task-flow»"
```

| FIX | Источник | Результат | Impact | Task/evidence | Статус |
|---|---|---|---|---|---|
| FIX-004 | F-02: production Trade source всегда `SourceIncomplete` | Подключить симметричный per-order volume coverage по удерживаемым позициям, включая нулевые fills, с t-34 tolerance 0,01%; не покрытый объём/неизвестные fills или identity остаются incomplete | REQ-003/007; отдельные ордера, partial fills, excess trades и отсутствие взаимозачёта | COR-002 task-2.2; SPEC-006 и `final-verification.md` | VERIFIED |
| FIX-005 | F-03: targeted-query тест не вызывал production boundary | Удалён ложный PASS-тест; просмотр caller path подтвердил, что t-50 не вызывает targeted resolver и не выдаёт attempt outcome; runtime resolver проверяет t-69 | План/validation/evidence t-50; runtime t-69 вне scope | `internal/di/robot_process_account_catchup_test.go`; caller search | VERIFIED (граница t-50) |
| FIX-006 | F-04: proposal расходился с t-36 policy/admission и текущим контрактом | Согласовать proposal: t-50 выдаёт freshness evidence, t-36 владеет TTL/admission; убрать статус BACKLOG/PROPOSAL из активной задачи | Документация t-50 | `proposal.md`; статическая сверка proposal/REQ/CON и ссылок | VERIFIED |
| FIX-007 | F-05: final verification/evidence не привязаны к target tree | Отозвать прежнее COMPLETE; повторить проверки на текущем worktree и различить historical archive от текущего evidence | status/final evidence | `T50-EV-COR-002-02` в `status.md` | VERIFIED |
| FIX-008 | F-01: production lifecycle wiring отсутствует | Не дублировать t-41 runtime работу; сохранить handoff и статус отдельного t-41 gate | Без изменения кода t-50; t-41 AC-REC-011 остаётся обязательным там | t-41 `integration-contract-t50.md` / AC-REC-011 | NO_CHANGE; owner confirmed |

### Порядок COR-002

1. Документационные изменения выполнены до code changes: proposal, review, status, final verification и plan.
2. REQ/AC/CON уточнены в r6/r6/r5, чтобы зафиксировать t-34 volume oracle и границу held positions. Независимая SPEC-006 проверка выявила и помогла закрыть AC ambiguity; повторная SPEC-006 проверка подтвердила согласованность delta.
3. Кодовая correction удаляет ложный targeted-query test. Для FIX-004 полнота определяется по фактическим fills удерживаемых позиций согласно t-34; отсутствие cursor само по себе не является blocker. `SourceIncomplete` сохраняется при непокрытом объёме или невозможности проверить ожидаемый fill/identity.
4. SPEC-006-F01 исправлен и независимо перепроверен. Целевые checks, полная сборка и exact-worktree diff review закрыли FIX-004/007; итоговое evidence — `T50-EV-COR-002-02` в `status.md` и `final-verification.md`.

## COR-003 — интеграция с актуальным master и t-74 identity contract (CLOSED)

cycle_id: COR-003
state: CLOSED
fixes: [FIX-009, FIX-010]
scope: "Синхронизировать T-50 с master и соблюдать t-74 OrderID/OrderIdentityID-only attribution; по отдельному поручению пользователя перенести HealthRegistry.SetSupervisorAlive из сохранённого WIP как необходимую зависимость полной сборки. Остальные пользовательские изменения не переносить."
approval: "2026-10-07, пользователь: «сделай изменения сначала в ворктрее, исправь конфликты и актуализируй задачу»; дополнено: «перенеси себе этот метод и завершай t-50»"

| FIX | Источник | Результат | Impact | Task/evidence | Статус |
|---|---|---|---|---|---|
| FIX-009 | F-06: Trade coverage использовал ExecID fallback; GetOrders catch-up не preflight-ил snapshot | Canonical OrderIdentityID/OrderID; полный preflight обычного и process GetOrders пути до применения; fail-closed outcome/gate | REQ/AC/CON r7/r7/r6; task-2.1/2.2; VAL-SOURCE-ADAPTERS | T50-EV-COR-003-SPEC-007-01; T50-EV-COR-003-VAL-FINAL-01 | VERIFIED |
| FIX-010 | VAL-FINAL блокировался вызовами отсутствующего HealthRegistry.SetSupervisorAlive в cmd/trading_robot | Перенести только nil-safe mutex-protected setter и добавить тест сохранения остальных readiness flags; прочий кодовый WIP не переносить | internal/monitoring/health_registry.go и тест; CHANGELOG; полная сборка | T50-EV-COR-003-VAL-FINAL-01 | VERIFIED |

Все FIX COR-003 проверены; финальный статус и результаты приведены в final-verification.md. COR-002 evidence остаётся историческим и не использовано вместо COR-003 проверки.
