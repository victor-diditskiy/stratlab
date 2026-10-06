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
