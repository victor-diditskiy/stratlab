# Критерии приёмки: Durable placement attempts и безопасный retry (t-69)

> Унаследовано из объединённой постановки t-58; в ревизии 2 приведено к модели доменных контрактов:
> producer-части decimal заменены ссылками на [order-management r01](../../contracts/order-management/r01.md)
> (ORDERS-AC-003/005/REQ-004), guard размещения — на [identity r01](../../contracts/identity/r01.md)
> (IDENTITY-AC-010), формула sizing исключена. Восстановленные и изменённые AC ожидают независимой
> проверки SPEC-03; исторический статус ниже не означает, что t-69 прошла gates.

Статус: РЕВИЗИЯ 2; ГОТОВО К НЕЗАВИСИМОЙ ПРОВЕРКЕ SPEC-03
Ревизия: 2
Основано на requirements revision: 2
Изменения ревизии: 2026-10-10 — producer-части AC-DATA-004/005 и AC-ERR-004 заменены ссылками на
ORDERS-AC-003/005/REQ-004; AC-HAPPY-004 переопределён как attempt-boundary (без формулы sizing);
добавлен AC-REC-005 (COR-001); матрица и профиль синхронизированы. Детали —
[fixes-and-updates.md](fixes-and-updates.md).

## 1. Стратегия приёмки

- Главные риски — повтор mutating RPC, ложный `rejected`, потеря дробного fill и обход gate после crash.
- State/error/concurrency проверяются детерминированно на fake broker/store, barriers и injectable clock.
- Persistence/uniqueness/crash recovery требуют store-integration только с `*_test`; API/DTO/metrics — contract.
- Реальный брокер не вызывается. EXT-69-001/002 проверяются static evidence register; отсутствие evidence
  проверяет fail-safe baseline, а не подменяется manual trading.

## 2. Матрица покрытия требований

| Requirement | Acceptance criteria | Роли сценариев | Уровень | Статус |
|---|---|---|---|---|
| REQ-INV-001 | AC-CONC-001, AC-ERR-001 | concurrency + negative | component | покрыто |
| REQ-INV-002 | AC-EDGE-001, AC-REC-002 | negative + recovery | component | покрыто |
| REQ-INV-003 | AC-DATA-004, AC-DATA-005, AC-ERR-004 | boundary + ordering + error | contract/component | покрыто (attempt-boundary; producer path — ORDERS-AC-003/005, order-management r01) |
| REQ-INV-004 | AC-SEC-001, AC-COMP-002 | security + compatibility | component/contract | покрыто (attempt/recovery boundary; guard размещения — IDENTITY-AC-010, identity r01) |
| REQ-INV-005 | AC-EDGE-002, AC-CONC-002 | partial + ordering | component | покрыто |
| REQ-FUNC-001 | AC-HAPPY-001, AC-HAPPY-002, AC-HAPPY-003 | all outcomes | unit/component | покрыто |
| REQ-FUNC-002 | AC-HAPPY-001 | positive | component | покрыто |
| REQ-FUNC-003 | AC-HAPPY-002, AC-EDGE-002 | positive + negative | component | покрыто |
| REQ-FUNC-004 | AC-HAPPY-003, AC-ERR-001 | positive + error | component | покрыто |
| REQ-FUNC-005 | AC-HAPPY-003, AC-EDGE-001 | positive + no-proof | component | покрыто |
| REQ-FUNC-006 | AC-HAPPY-003, AC-EDGE-001 | identity + external gate | contract/component | покрыто |
| REQ-FUNC-007 | AC-HAPPY-003, AC-CONC-002 | positive + permutations | component | покрыто |
| REQ-FUNC-008 | AC-HAPPY-004 | attempt boundary (вход T-76) | unit | покрыто |
| REQ-STATE-001 | AC-STATE-001 | valid/invalid/idempotent | unit/store-integration | покрыто |
| REQ-STATE-002 | AC-DATA-001, AC-REC-001 | positive + crash | component/store-integration | покрыто |
| REQ-STATE-003 | AC-REC-002 | restart negative | store-integration | покрыто |
| REQ-STATE-004 | AC-STATE-002, AC-COMP-003 | lifecycle + consumer | component/contract | покрыто |
| REQ-CONC-001 | AC-CONC-001 | controlled overlap | store-integration | покрыто |
| REQ-CONC-002 | AC-CONC-002, AC-DATA-005 | permutations | component | покрыто |
| REQ-CONC-003 | AC-CONC-003 | isolation | component | покрыто |
| REQ-CONC-004 | AC-CONC-004, AC-COMP-002 | stale/terminal + contract | component/contract | покрыто |
| REQ-DATA-001 | AC-DATA-001 | atomic precondition | store-integration | покрыто |
| REQ-DATA-002 | AC-HAPPY-002, AC-DATA-003 | identity + audit | store-integration | покрыто |
| REQ-DATA-003 | AC-DATA-002 | limits/uniqueness | contract/store-integration | покрыто |
| REQ-DATA-004 | AC-DATA-003 | persistence | store-integration | покрыто |
| REQ-DATA-005 | AC-DATA-004 | decimal end-to-end | contract/component | покрыто |
| REQ-DATA-006 | AC-DATA-005 | monotonic ordering | component/store-integration | покрыто |
| REQ-REC-001 | AC-REC-001, AC-REC-002 | crash boundaries | store-integration/component | покрыто |
| REQ-REC-002 | AC-REC-003 | empty snapshot | component | покрыто |
| REQ-REC-003 | AC-REC-004 | runner stop/takeover | component | покрыто |
| REQ-REC-004 | AC-REC-004, AC-CONC-002 | late/replay | component | покрыто |
| REQ-REC-005 | AC-REC-005 | bulk/targeted isolation | contract/component | покрыто |
| REQ-ERR-001 | AC-DATA-001 | pre-dispatch failure | component | покрыто |
| REQ-ERR-002 | AC-ERR-002 | DB failure/restart | component/store-integration | покрыто |
| REQ-ERR-003 | AC-ERR-001 | retry prohibition | component | покрыто |
| REQ-ERR-004 | AC-ERR-003 | exhaustion/cancel | unit/component | покрыто |
| REQ-ERR-005 | AC-ERR-004 | invalid input | contract/component | покрыто |
| REQ-ERR-006 | AC-EDGE-002 | partial terminal | component | покрыто |
| REQ-CONF-001 | AC-CONF-001 | zero/min/budget | unit | покрыто |
| REQ-CONF-002 | AC-CONF-002 | N-1/N/N+1 | contract | покрыто |
| REQ-OBS-001 | AC-OBS-001 | log contract | contract | покрыто |
| REQ-OBS-002 | AC-OBS-001 | metric update/labels | contract | покрыто |
| REQ-OBS-003 | AC-OBS-001 | gauge/counter lifecycle | contract | покрыто |
| REQ-OBS-004 | AC-OBS-002 | degrade/re-arm | component | покрыто |
| REQ-SEC-001 | AC-SEC-001 | untrusted input | component | покрыто |
| REQ-SEC-002 | AC-SEC-002 | redaction | contract/static | покрыто |
| REQ-SEC-003 | AC-SEC-001 | account/environment | component | покрыто |
| REQ-NFR-001 | AC-NFR-001 | capacity/lifecycle | component | покрыто |
| REQ-NFR-002 | AC-NFR-002, AC-CONC-003 | backpressure/isolation | component | покрыто |
| REQ-COMP-001 | AC-COMP-001 | legacy/new | contract | покрыто |
| REQ-COMP-002 | AC-COMP-002, AC-SEC-001 | identity r01/account | contract/component | покрыто |
| REQ-COMP-003 | AC-COMP-002, AC-ERR-001 | t-41/one RPC | contract/component | покрыто |
| REQ-COMP-004 | AC-COMP-002, AC-CONC-004 | t-65/terminal owner | contract/component | покрыто |
| REQ-COMP-005 | AC-COMP-003 | downstream fail-safe | contract | покрыто |
| REQ-DOC-001 | AC-DOC-001 | runbook | static | покрыто |
| REQ-DOC-002 | AC-DOC-002 | evidence register | static | покрыто |

## 3. Основные сценарии

### AC-HAPPY-001 — Доказанное принятие заявки
Требования: `REQ-FUNC-001`, `REQ-FUNC-002`
Уровень: component

ДАНО persisted attempt в `dispatching` и fake broker возвращает identity принятой заявки
КОГДА placement result сохраняется и передаётся order path
ТОГДА outcome равен `accepted`, order identity применена один раз, action-gate остаётся до order/fill evidence
ДОЛЖЕН существовать сохранённый accepted evidence
НЕ ДОЛЖЕН результат означать full fill или разрешать второй placement.

Оракул: outcome, audit, число применений order fact и RPC.
Детерминизм/evidence: fake broker и spy consumer.

### AC-HAPPY-002 — Доказанный reject и новая attempt
Требования: `REQ-FUNC-001`, `REQ-FUNC-003`, `REQ-DATA-002`
Уровень: component + store-integration

ДАНО attempt получила явный broker reject без order identity/fill
КОГДА policy разрешает повтор logical intent
ТОГДА первая attempt остаётся `rejected`, а новая получает отдельные attempt/client IDs
ДОЛЖЕН сохраниться audit обеих attempt под одним intent
НЕ ДОЛЖНА история первой attempt перезаписываться.

Оракул: две identity, два outcome, один RPC на каждую.
Детерминизм/evidence: fake broker и тестовая БД.

### AC-HAPPY-003 — Resolver находит заявку потерянного ответа
Требования: `REQ-FUNC-001`, `REQ-FUNC-004`, `REQ-FUNC-005`, `REQ-FUNC-006`, `REQ-FUNC-007`
Уровень: component

ДАНО unknown attempt; broker `OrderId` неизвестен, а bounded query возвращает единственный matching
account/client ID/symbol/side/quantity order
КОГДА resolver применяет result
ТОГДА outcome становится `accepted`, broker identity/order fact применяется один раз
ДОЛЖЕН сохраниться источник resolution
НЕ ДОЛЖЕН выполняться новый `PlaceOrder` или прямой terminal transition позиции.

Оракул: outcome, audit, consumer spy, ноль mutating RPC resolver.
Детерминизм/evidence: fixture query response.

### AC-HAPPY-004 — Сохранение переданного close quantity
Требования: `REQ-FUNC-008`
Уровень: unit

ДАНО T-76 передаёт close quantity Q (table cases: Q>0, Q=0, размер отсутствует)
КОГДА t-69 сохраняет attempt
ТОГДА persisted attempt/evidence содержит Q без изменения и без пересчёта из order fills
ДОЛЖЕН при Q=0 либо отсутствующем размере mutating RPC быть запрещён, а intent — маршрутизирован в
unknown/resolution без размещения
НЕ ДОЛЖЕН размер пересчитываться из order fills в t-69.

Оракул: persisted quantity equality и число RPC.
Детерминизм/evidence: table-driven exact decimals; расчёт размера проверяется приёмкой T-76
(trade-accounting) и в t-69 не повторяется.

## 4. Состояния и переходы

### AC-STATE-001 — Матрица valid, idempotent и invalid transitions
Требования: `REQ-STATE-001`
Уровень: unit + store-integration

ДАНО все строки transition table requirements и по одному неуказанному/регрессивному переходу
КОГДА transition запрашивается дважды
ТОГДА valid transition сохраняется один раз, exact replay не создаёт второй audit fact, invalid отклоняется
ДОЛЖЕН persisted state совпадать с audit
НЕ ДОЛЖЕН доказанный outcome регрессировать.

Оракул: state и audit до/после.
Детерминизм/evidence: table-driven cases, тестовая БД.

### AC-STATE-002 — Action-gate до order resolution
Требования: `REQ-STATE-004`
Уровень: component

ДАНО unknown либо accepted-active attempt позиции
КОГДА приходит повторный конфликтующий signal
ТОГДА signal подавляется; после доказанного terminal/no-residual evidence тот же класс действия re-arm
ДОЛЖЕН gate отражать текущий lifecycle
НЕ ДОЛЖЕН один accepted response сам снять gate.

Оракул: suppressed/allowed commands и persisted state.
Детерминизм/evidence: fake clock, без sleep.

## 5. Данные и persistence

### AC-DATA-001 — Обязательная запись до RPC
Требования: `REQ-DATA-001`, `REQ-STATE-002`, `REQ-ERR-001`
Уровень: component + store-integration

ДАНО store поочерёдно отклоняет каждое обязательное поле/commit `prepared`
КОГДА placement запрошен
ТОГДА возвращается диагностируемая pre-dispatch error
ДОЛЖЕН broker spy иметь 0 RPC
НЕ ДОЛЖНО появиться фиктивное accepted/unknown evidence.

Оракул: DB rows/audit и RPC counter.
Детерминизм/evidence: fault injection по точкам commit.

### AC-DATA-002 — Stable client ID и collision
Требования: `REQ-DATA-003`
Уровень: contract + store-integration

ДАНО повторная генерация одной identity, две разные attempt и принудительная collision в одном account
КОГДА client ID сохраняется
ТОГДА одна identity даёт тот же ID, разные — разные, collision отклоняется до RPC
ДОЛЖНА действовать uniqueness минимум внутри account
НЕ ДОЛЖЕН collision замещать существующую attempt.

Оракул: equality/uniqueness и RPC=0 при collision.
Детерминизм/evidence: фиксированные identity fixtures.

### AC-DATA-003 — Полный audit evidence
Требования: `REQ-DATA-002`, `REQ-DATA-004`
Уровень: store-integration

ДАНО transitions unknown→accepted и два attempt одного intent
КОГДА evidence фиксируется
ТОГДА audit каждой записи содержит все поля REQ-DATA-004 и отдельную identity
ДОЛЖЕН хронологически сохраняться источник/причина
НЕ ДОЛЖНЫ записи attempts сливаться.

Оракул: persisted audit projection.
Детерминизм/evidence: injectable clock/version.

### AC-DATA-004 — Exact decimal attempt quantity
Требования: `REQ-INV-003`, `REQ-DATA-005`
Уровень: component + store-integration; producer path — order-management r01 (ORDERS-AC-003), dependency

ДАНО подтверждённое producer-значение filled quantity `0.5` (норма и oracle producer path — ORDERS-AC-003)
КОГДА t-69 сохраняет attempt и передаёт значение в outcome/evidence после reload или recovery
ТОГДА persisted и восстановленное значение строго равно decimal `0.5`
ДОЛЖНА сохраняться исходная точность без преобразования
НЕ ДОЛЖНЫ появляться ноль, integer truncation или повторный пересчёт producer quantity.

Оракул: exact decimal equality attempt/evidence values в t-69; producer path отдельно доказан
order-management r01 (ORDERS-AC-003, final verification T-58 PASS) и в t-69 не проверяется повторно.
Детерминизм/evidence: фиксированная decimal fixture.

### AC-DATA-005 — Resolver не понижает уже сохранённый fill
Требования: `REQ-DATA-006`, `REQ-CONC-002`, `REQ-INV-003`
Уровень: component + store-integration; monotonic producer update — order-management r01 (ORDERS-AC-005)

ДАНО canonical identity уже содержит cumulative fill=4 (норма монотонного максимума — ORDERS-AC-005),
а resolver получает поздний snapshot=0 / replay evidence
КОГДА t-69 разрешает outcome и восстанавливает attempt
ТОГДА сохранённое/recovered cumulative остаётся 4 и attempt evidence ссылается на актуальную версию факта
ДОЛЖЕН итог оставаться равным 4 при повторе resolver
НЕ ДОЛЖНЫ cumulative=4 и trades суммироваться повторно.

Оракул: exact persisted/recovered fill и отсутствие повторного применения в t-69 path.
Детерминизм/evidence: barriers/replay fixtures; producer ordering проверен ORDERS-AC-005 (T-58) и в t-69
не повторяется.

## 6. Граничные случаи

### AC-EDGE-001 — Empty/not-found/TTL не доказывают absence
Требования: `REQ-INV-002`, `REQ-FUNC-005`, `REQ-FUNC-006`
Уровень: component

ДАНО unknown attempt без `OrderId` и неподтверждённые ASM-001/002
КОГДА resolver получает empty, single not-found и переводит clock через retry/TTL boundary
ТОГДА outcome/gate остаются unknown/held во всех точках `<T|=T|>T`
ДОЛЖНА появиться age/exhaustion диагностика
НЕ ДОЛЖЕН выполняться resend.

Оракул: state, clock-driven diagnostics, RPC count.
Детерминизм/evidence: injectable clock.

### AC-EDGE-002 — Partial fill с terminal cancel/reject
Требования: `REQ-INV-005`, `REQ-FUNC-003`, `REQ-ERR-006`
Уровень: component

ДАНО attempt имеет positive fill 4 и поздний cancel/reject остатка
КОГДА terminal status применяется
ТОГДА fill 4 сохраняется, outcome не означает отсутствия external effect, residual определяется отдельно
ДОЛЖЕН evidence оставаться монотонным
НЕ ДОЛЖЕН outcome стать plain `rejected` с нулевым effect.

Оракул: outcome, fill, residual evidence.
Детерминизм/evidence: fixed event sequence.

## 7. Конкурентность и isolation

### AC-CONC-001 — Два sender одной attempt
Требования: `REQ-INV-001`, `REQ-CONC-001`
Уровень: store-integration + component

ДАНО два процесса одновременно claim одну prepared attempt
КОГДА barrier отпускает оба
ТОГДА ровно один получает право dispatch и broker spy видит один RPC
ДОЛЖЕН проигравший наблюдать durable state
НЕ ДОЛЖЕН process-local cache быть единственным oracle.

Оракул: claim results, state, RPC=1.
Детерминизм/evidence: controlled barrier; `-race` дополнительно.

### AC-CONC-002 — Перестановки placement/live/query/replay
Требования: `REQ-CONC-002`, `REQ-INV-005`, `REQ-FUNC-007`, `REQ-REC-004`
Уровень: component

ДАНО один order/fill evidence доступен из response, stream, query и replay
КОГДА источники применяются во всех попарно значимых порядках и с controlled overlap
ТОГДА outcome/fill/audit эквивалентны одному допустимому последовательному итогу
ДОЛЖЕН fact примениться один раз
НЕ ДОЛЖНЫ возникать lost update или terminal regression.

Оракул: canonical final snapshot.
Детерминизм/evidence: barriers, без sleep.

### AC-CONC-003 — Изоляция независимых позиций
Требования: `REQ-CONC-003`, `REQ-NFR-002`
Уровень: component

ДАНО позиция A удерживается stalled resolver, позиция B имеет независимый valid action
КОГДА обе обрабатываются одновременно
ТОГДА A остаётся safely gated, B достигает ожидаемого outcome
ДОЛЖНА account/position identity оставаться раздельной
НЕ ДОЛЖЕН backlog A глобально блокировать B.

Оракул: progress/state обеих позиций.
Детерминизм/evidence: barrier блокирует только A.

### AC-CONC-004 — Поздний result после terminal evidence t-65
Требования: `REQ-CONC-004`, `REQ-COMP-004`
Уровень: component

ДАНО position/order уже имеет terminal evidence по t-65, затем приходит stale placement result
КОГДА result применяется
ТОГДА attempt audit обновляется только допустимым evidence
ДОЛЖЕН position status остаться terminal
НЕ ДОЛЖЕН resolver повторно писать `closed` или регрессировать status.

Оракул: position/outcome snapshots и terminal-writer spy.
Детерминизм/evidence: controlled order.

## 8. Restart, recovery и replay

### AC-REC-001 — Crash до dispatching
Требования: `REQ-REC-001`, `REQ-STATE-002`
Уровень: store-integration + component

ДАНО crash после persisted prepared, но до claim
КОГДА новый process выполняет recovery
ТОГДА он может ровно один раз claim и send
ДОЛЖЕН audit содержать один dispatch
НЕ ДОЛЖНО быть 0 или 2 RPC после успешного recovery.

Оракул: durable state/audit, RPC=1.
Детерминизм/evidence: crash hook до claim.

### AC-REC-002 — Crash после dispatching
Требования: `REQ-REC-001`, `REQ-STATE-003`, `REQ-INV-002`
Уровень: store-integration + component

ДАНО crash в каждом окне: после dispatching до RPC; после RPC до response; после response до evidence commit
КОГДА recovery загружает attempt
ТОГДА во всех трёх окнах она unknown и resolver-only
ДОЛЖЕН gate сохраняться
НЕ ДОЛЖЕН recovery повторять mutating RPC.

Оракул: state/gate и RPC delta=0 после restart.
Детерминизм/evidence: fault hooks по границам.

### AC-REC-003 — Empty snapshot неизвестного open
Требования: `REQ-REC-002`
Уровень: component

ДАНО `opening` position с unknown attempt
КОГДА restart reconciliation получает empty GetOrders/history
ТОГДА position остаётся held/opening и resolver продолжает bounded cycle
ДОЛЖЕН сохраняться action-gate
НЕ ДОЛЖЕН вызываться `opening→failed`.

Оракул: position state, resolver scheduling, transition spy.
Детерминизм/evidence: empty fixture/fake clock.

### AC-REC-004 — Stop runner, takeover и late evidence
Требования: `REQ-REC-003`, `REQ-REC-004`
Уровень: component

ДАНО runner A остановлен с unknown attempt account X, runner B/takeover использует иную current config
КОГДА поздний matching live fact приходит и replay повторяет его
ТОГДА recovery использует account X, разрешает attempt один раз
ДОЛЖЕН replay быть no-op по эффекту
НЕ ДОЛЖНЫ TTL/generation/config перепривязать attempt или вызвать send.

Оракул: account used, outcome/audit, RPC count.
Детерминизм/evidence: fixed config generations/events.

### AC-REC-005 — Bulk catch-up не разрешает attempt
Требования: `REQ-REC-005`
Уровень: contract + component

ДАНО unknown attempt позиции P и параллельно выполняемый account-level bulk catch-up t-50 с per-source
outcome
КОГДА bulk result не содержит доказательства конкретной attempt (совпадение позиции, account snapshot
или bulk order/trade result)
ТОГДА attempt остаётся unknown, action-gate сохраняется, mutating RPC не выполняется
ДОЛЖЕН targeted resolver применять только собственное доказательство attempt
НЕ ДОЛЖЕН bulk outcome подменять outcome attempt либо снимать gate.

Оракул: attempt outcome/audit и RPC=0 при bulk-only evidence.
Детерминизм/evidence: contract fake bulk catch-up параллельно targeted resolver; граница t-50 —
[integration-contract-t50.md](integration-contract-t50.md).

## 9. Ошибки, retry, cancellation и escalation

### AC-ERR-001 — Unauthenticated/timeout/reconnect не replay mutating call
Требования: `REQ-INV-001`, `REQ-FUNC-004`, `REQ-ERR-003`, `REQ-COMP-003`
Уровень: component

ДАНО fake transport поочерёдно возвращает Unauthenticated, timeout, EOF и reconnect signal после входа в call
КОГДА placement выполняется
ТОГДА каждый attempt даёт unknown и ровно один mutating RPC
ДОЛЖЕН auth/connection recovery происходить отдельно
НЕ ДОЛЖНЫ facade/generic wrappers replay closure.

Оракул: per-attempt RPC count=1 и outcome.
Детерминизм/evidence: table-driven fake transport.

### AC-ERR-002 — Accepted response и ошибка local persistence
Требования: `REQ-ERR-002`
Уровень: component + store-integration

ДАНО broker accepted с IDs, а evidence commit падает до подтверждения
КОГДА bounded persist исчерпан и process restart
ТОГДА attempt остаётся unknown, после matching query/live evidence становится accepted
ДОЛЖЕН известный in-memory evidence использоваться только до crash
НЕ ДОЛЖНЫ IDs считаться durable до commit или запускаться resend.

Оракул: persisted state до/после restart и RPC delta.
Детерминизм/evidence: store fault injection.

### AC-ERR-003 — Resolver exhaustion и cancellation
Требования: `REQ-ERR-004`
Уровень: unit + component

ДАНО resolver budget N и отдельный cancelled context
КОГДА query N раз возвращает retriable error либо context cancels до следующей попытки
ТОГДА calls равны N в первом случае и прекращаются сразу во втором; outcome/gate остаются unknown
ДОЛЖНА появиться различимая exhaustion/cancel диагностика
НЕ ДОЛЖЕН выполняться mutating RPC.

Оракул: query count, state, diagnostic kind.
Детерминизм/evidence: fake clock/context.

### AC-ERR-004 — Invalid decimal fail-closed (attempt boundary)
Требования: `REQ-ERR-005`, `REQ-INV-003`
Уровень: component; producer parsing — order-management r01 (ORDERS-AC-003 / ORDERS-AC-004)

ДАНО producer path вернул QuantityFailure/validated error для malformed/overflow/empty decimal
(норма и oracle — ORDERS-AC-003/ORDERS-AC-004; в t-69 не повторяются)
КОГДА attempt/evidence/resolver получают этот failure
ТОГДА state/fill/gate не разрешаются, placement и resolution не выполняются
ДОЛЖНА создаться error diagnostic
НЕ ДОЛЖНО значение превращаться в 0 или разрешать new placement/release.

Оракул: unchanged snapshot, diagnostics, RPC=0 в t-69 path.
Детерминизм/evidence: fixture failure от producer boundary.

## 10. Конфигурация и время

### AC-CONF-001 — Bounds resolver config
Требования: `REQ-CONF-001`
Уровень: unit

ДАНО absent, zero, negative, minimum positive и valid resolver bounds
КОГДА config валидируется
ТОГДА лишь конечные positive values запускают bounded resolver
ДОЛЖЕН invalid config fail closed либо использовать явно документированный finite default
НЕ ДОЛЖЕН включаться unbounded loop/resend.

Оракул: validation/effective config и capped calls.
Детерминизм/evidence: table-driven.

### AC-CONF-002 — Client ID/comment N-1, N, N+1
Требования: `REQ-CONF-002`, `REQ-DATA-003`
Уровень: contract

ДАНО client IDs длиной 19/20/21 и comments 127/128/129
КОГДА payload валидируется
ТОГДА N-1/N принимаются, N+1 отклоняются до adapter call
ДОЛЖНЫ точные значения сохраняться без silent truncation
НЕ ДОЛЖЕН invalid payload вызвать RPC.

Оракул: validation result, exact payload, RPC count.
Детерминизм/evidence: fixed UTF-8/ASCII length fixtures по contract units.

## 11. Наблюдаемость

### AC-OBS-001 — Logs и metric lifecycle
Требования: `REQ-OBS-001`, `REQ-OBS-002`, `REQ-OBS-003`
Уровень: contract

ДАНО attempt проходит dispatching→unknown→accepted и один suppressed resend
КОГДА telemetry собирается
ТОГДА logs содержат безопасную correlation/reasons; unknown gauge меняется 0→1→0; counters растут один раз
ДОЛЖНЫ series очищаться при remove metric owner
НЕ ДОЛЖНЫ labels содержать request/attempt/order IDs, comment или credentials.

Оракул: captured structured logs и metric families.
Детерминизм/evidence: isolated registry.

### AC-OBS-002 — Degrade и re-arm
Требования: `REQ-OBS-004`
Уровень: component

ДАНО position входит в unknown
КОГДА operator state читается до и после доказанного resolution
ТОГДА gate сначала degraded/blocked, затем re-armed; независимая position остаётся serviceable
ДОЛЖЕН re-arm совпасть с persisted resolution
НЕ ДОЛЖНЫ TTL/empty query снять degrade.

Оракул: operator health view, gate и state.
Детерминизм/evidence: fake clock.

## 12. Совместимость и consumers

### AC-COMP-001 — Новый и legacy comment
Требования: `REQ-COMP-001`
Уровень: contract

ДАНО valid versioned token, valid legacy `robotID:positionID:side` и malformed token
КОГДА parser выполняет attribution
ТОГДА оба valid формата атрибутируются, malformed отклоняется
ДОЛЖЕН новый формат сохранять attempt identity
НЕ ДОЛЖЕН legacy comment сам по себе доказывать safe resend.

Оракул: parsed identity/confidence.
Детерминизм/evidence: golden fixtures.

### AC-COMP-002 — Итоговый контракт identity/t-41/t-65
Требования: `REQ-INV-004`, `REQ-CONC-004`, `REQ-COMP-002`, `REQ-COMP-003`, `REQ-COMP-004`
Уровень: contract + component

ДАНО актуальные контракты identity r01 (кандидат), t-41 requirements r4 (stage-03 не закрыт), t-65
requirements r3 (delta verification PENDING)
КОГДА placement/recovery integration собирается и выполняет accepted/unknown paths
ТОГДА explicit account/typed OrderRef проходят end-to-end, transport не владеет retry, terminal writer один
ДОЛЖНЫ consumed signatures/revisions быть зафиксированы (identity r01, t-41 r4, t-65 r3)
НЕ ДОЛЖНЫ появиться raw unscoped identity или второй `closed` transition.

Оракул: compile-time contracts, adapter spies, final state.
Детерминизм/evidence: offline component fixtures.

### AC-COMP-003 — Unknown не разрешает capacity release
Требования: `REQ-STATE-004`, `REQ-COMP-005`
Уровень: contract

ДАНО persisted unknown outcome и потребитель t-36/t-59 contract fixture
КОГДА consumer читает outcome после restart/TTL
ТОГДА release permission отсутствует; доказанный partial cancel содержит лишь подтверждённый residual
ДОЛЖЕН evidence оставаться читаемым
НЕ ДОЛЖЕН timeout/crash превращаться в release signal.

Оракул: serialized consumer projection/decision fixture.
Детерминизм/evidence: contract fixtures без реализации accounting.

## 13. Security, trust boundaries и account isolation

### AC-SEC-001 — Чужой account/environment и malformed evidence
Требования: `REQ-INV-004`, `REQ-SEC-001`, `REQ-SEC-003`, `REQ-COMP-002`
Уровень: component

ДАНО request/evidence с чужим account, environment, malformed ID либо несовпадающим symbol/side/quantity
КОГДА create/claim/resolver вызывается
ТОГДА input отклоняется fail-closed и audit содержит безопасную причину
ДОЛЖНЫ state исходной attempt/position остаться неизменными
НЕ ДОЛЖЕН выполняться broker RPC или config-based rebind.

Оракул: state/audit и RPC=0.
Детерминизм/evidence: table-driven trust-boundary fixtures.

### AC-SEC-002 — Secrets не попадают в telemetry/evidence
Требования: `REQ-SEC-002`
Уровень: contract + static

ДАНО synthetic credential/token markers в error context
КОГДА errors, evidence, logs и metrics формируются
ТОГДА markers отсутствуют, а generation/reason сохраняют диагностическую ценность
ДОЛЖЕН static inventory запрещать secret-derived labels/fields
НЕ ДОЛЖНЫ реальные credentials использоваться в fixtures.

Оракул: поиск markers в captured artifacts/schema.
Детерминизм/evidence: synthetic values.

## 14. Performance, backpressure и ресурсы

### AC-NFR-001 — Bounded work и cleanup
Требования: `REQ-NFR-001`
Уровень: component

ДАНО attempts больше configured concurrency/query/cache capacity
КОГДА resolver backlog обрабатывается и затем owners завершаются
ТОГДА active work не превышает bounds, excess остаётся safely queued/degraded, timers/workers/cache keys очищаются
ДОЛЖЕН каждый unresolved state сохраняться durable
НЕ ДОЛЖЕН возникать unbounded growth.

Оракул: injected scheduler counters и resource snapshot.
Детерминизм/evidence: fixed capacity/barriers.

### AC-NFR-002 — Capacity exhaustion сохраняет safety
Требования: `REQ-NFR-002`
Уровень: component

ДАНО resolver capacity исчерпана account A и есть action account B
КОГДА B поступает в систему
ТОГДА B обслуживается либо получает определённый bounded backpressure, а unknown A сохраняет gate/evidence
ДОЛЖНА диагностика различать capacity exhaustion
НЕ ДОЛЖЕН overflow разрешать unsafe send или терять evidence.

Оракул: per-account progress, state, diagnostics.
Детерминизм/evidence: fixed capacity.

## 15. Документация и эксплуатация

### AC-DOC-001 — Проверка operator runbook
Требования: `REQ-DOC-001`
Уровень: static

ДАНО готовая эксплуатационная документация
КОГДА её сверяют с outcome/state contract
ТОГДА она содержит поиск по безопасной correlation, unknown/age alerts, допустимый evidence и запрет resend
ДОЛЖЕН быть описан путь escalation/re-arm
НЕ ДОЛЖЕН TTL/grace-period называться proof.

Оракул: checklist всех обязательных пунктов.
Детерминизм/evidence: static review.

### AC-DOC-002 — External API evidence register
Требования: `REQ-DOC-002`
Уровень: static

ДАНО результат исследования EXT-69-001/002 либо подтверждённое отсутствие гарантии
КОГДА evidence register проверяется
ТОГДА он содержит источник, версию/дату и точные доказанные/недоказанные semantics
ДОЛЖЕН fail-safe baseline соответствовать результату
НЕ ДОЛЖНА неподтверждённая гарантия превращаться в automatic resend.

Оракул: register checklist и mapping на ASM/RISK.
Детерминизм/evidence: immutable document references; live trading не требуется.

## 16. Требования к тестовой среде и безопасности

- Реальная БД — только `*_test` через `internal/testdb.URL(t)`; `shares_analyzer` запрещена.
- Live broker/trading calls и запуск `cmd/trading_robot` запрещены.
- Broker проверяется deterministic fakes/contract fixtures; credentials только synthetic.
- Время управляется injectable clock; concurrency — barriers/hooks без `sleep`.
- `-race` дополняет, но не заменяет AC-CONC-001/002.

## 17. Deferred scope и осознанные ограничения проверки

| Пункт | Почему не проверяется в этой задаче | Владелец | Текущее mitigation/evidence |
|---|---|---|---|
| Reservation capacity accounting | Не входит в t-69 | t-59 | AC-COMP-003 проверяет только contract/no-release |
| Broker-net reconciliation | Не доказывает конкретную attempt | t-73/t-51 | Targeted attempt evidence |
| Durable raw late-trade inbox | Отдельный lifecycle | t-53 | Late identified fact покрыт AC-REC-004 |
| Server semantics ClientOrderId/history | Внешний contract | Finam/t-69 research | AC-DOC-002 + fail-safe AC-EDGE-001 |
| Quantity unit/lot multiplier | Отдельный владелец | t-62 | Проверяется точность, не conversion formula |

## 18. Gaps входных требований

- Нет.

## 19. Профиль полноты AC

| Аспект | Применим | AC / почему N/A |
|---|---|---|
| Happy + prohibited effect | да | AC-HAPPY-001..004 |
| State machine | да | AC-STATE-001/002 |
| Boundaries | да | AC-EDGE-001/002, AC-CONF-001/002 |
| Concurrency/isolation | да | AC-CONC-001..004 |
| Persistence/replay/crash | да | AC-DATA-001..005, AC-REC-001..005 |
| Errors/retry/cancellation | да | AC-ERR-001..004 |
| Config/time | да частично | AC-CONF-001/002; календарь N/A |
| Observability lifecycle | да | AC-OBS-001/002 |
| Security/trust/account | да | AC-SEC-001/002 |
| Performance/backpressure | да | AC-NFR-001/002 |
| Consumers/docs | да | AC-COMP-001..003, AC-DOC-001/002 |
