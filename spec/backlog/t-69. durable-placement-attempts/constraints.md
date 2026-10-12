# Архитектурные ограничения: Durable placement attempts и безопасный retry (t-69)

> Унаследовано из объединённой постановки t-58 и в ревизии 2 приведено к модели доменных контрактов:
> decimal producer path — [order-management r01](../../contracts/order-management/r01.md), guard размещения —
> [identity r01](../../contracts/identity/r01.md), проекция gate в позицию —
> [position-lifecycle r01](../../contracts/position-lifecycle/r01.md). T-69 владеет attempt lifecycle/outcome/
> evidence/resolver как дельта order-management. Зависимости актуализированы (identity r01, t-41 r4, t-65 r3).

Статус: РЕВИЗИЯ 2; ГОТОВО К НЕЗАВИСИМОЙ ПРОВЕРКЕ SPEC-03
Ревизия: 2
Основано на requirements revision: 2
Основано на acceptance criteria revision: 2
Изменения ревизии: 2026-10-10 — §1 перепривязан на доменные контракты; CON-COMP-002 актуализирован;
добавлен CON-OWN-004 (COR-001); VER-findings распределены по владельцам (§22). Детали —
[fixes-and-updates.md](fixes-and-updates.md).

## 1. Базис и применимые источники

Нормативный базис — доменные контракты [spec/contracts](../../contracts/README.md) (кандидаты r01,
интегрированы, не опубликованы); core-skills остаются практикой реализации. Дельты t-69 по `domain_id`:
order-management — attempt lifecycle/outcome/resolver/persisted gate; identity — ClientOrderId uniqueness
и account scope; position-lifecycle — проекция held/blocked в позицию; observability — метрики/логи
attempt; robot-lifecycle — DI/запуск resolver в RobotProcess.

| Источник | Что наследуется | Task-specific дельта / конфликт |
|---|---|---|
| core/code-style | Context first, wrapped errors, consumer-local interfaces, no global config | Placement error становится typed outcome; raw error не определяет reject. |
| core/skeleton | DI в composite root, store поверх sql.DB | Добавляются process-wide attempt store и resolver. |
| core/testing | Узкие fakes, barriers/clocks, test DB через internal/testdb.URL(t) | Обязательны controlled crash boundaries и RPC counters; live broker запрещён. |
| [order-management r01](../../contracts/order-management/r01.md) | Placement executor/placer, order-state/GetOrders recovery, decimal quantity (ORDERS-REQ-003..009), пределы L-001/L-006 | Durable attempt/outcome/resolver — дельта order-management; retry по L-001/L-005 небезопасен и заменяется t-69. |
| [identity r01](../../contracts/identity/r01.md) | Account/robot scope, typed OrderRef, placement guard (IDENTITY-REQ-010/AC-010), provenance | ClientOrderId attempt-уникальность — смежная дельта identity. |
| [position-lifecycle r01](../../contracts/position-lifecycle/r01.md) | Book/facade transitions, recovery, held-состояние, single terminal writer (POSITIONS-CON-001/002) | Durable attempt gate приоритетнее pending/empty-snapshot heuristic; facade retry удаляется. |
| [trade-accounting r01](../../contracts/trade-accounting/r01.md) | Trade facts и close sizing | t-69 не пересчитывает close size; сохраняет переданное T-76 quantity. |
| [broker-transport r01](../../contracts/broker-transport/r01.md) | gRPC, reconnect/auth recovery | t-41 managed transport (requirements r4; stage-03 не закрыт) — вход; generic mutating retry запрещён. |
| domain/store, domain/finam-grpc-client | Repository/transactions, FK-safe tests; узкие API interfaces, secret boundary | Новый append-only attempt audit и CAS transitions; GetOrder только при известном OrderId; внешний API contract gated. |
| identity r01 / t-41 r4 / t-65 r3 | Account+OrderRef / transport / terminal ordering | Итоговые signatures — вход; dirty WIP сам по себе не baseline. |

## 2. Архитектурное резюме

Executor остаётся единственным владельцем mutating placement, но право на RPC получает через durable
attempt store. Store атомарно создаёт prepared, затем единожды переводит её в dispatching; transaction
заканчивается до network I/O. После неоднозначного ответа attempt становится placement_unknown, а
process-wide per-account resolver выполняет только bounded reads и передаёт доказанные order/fill facts в
общий order application path. PositionBook остаётся единственным автором position status и снимает durable
action-gate только по доказанному outcome/order evidence.

## 3. Архитектурные решения

### ADR-001 — Отдельный placement-attempt journal

- Контекст: finam_orders существует только после broker identity, а lost response может её не дать.
- Варианты: расширить finam_orders; хранить in-memory intent; отдельный durable journal.
- Решение: отдельные placement_attempts и append-only placement_attempt_events, связанные с account,
  position, logical request и при наличии с typed order identity t-63 (identity r01).
- Причина: pre-dispatch факт и crash windows должны существовать до broker order.
- Последствия/риски: additive migration и forward-fix rollback; reservation tables не затрагиваются.
- Связи: REQ-DATA-001..004, REQ-REC-001, AC-DATA-001..003, AC-REC-001/002.

### ADR-002 — Executor mutates, resolver only reads

- Контекст: facade/auth retry способны повторить внешний side effect.
- Варианты: broker retry wrapper; retry facade; durable sender плюс read-only resolver.
- Решение: Executor выполняет единственный claimed RPC; transport не replay closure. Resolver не имеет
  mutating placer capability и разрешает attempt через evidence store/order applier.
- Причина: capability boundary делает второй placement архитектурно недоступным.
- Последствия/риски: PlaceRetry удаляется; новый attempt создаётся только после persisted rejected.
- Связи: REQ-INV-001/002, REQ-ERR-003/004, AC-CONC-001, AC-ERR-001/003.

### ADR-003 — Correlation без обещания broker idempotency

- Контекст: client ID есть в proto, но server semantics и terminal history не подтверждены.
- Варианты: resend по client ID; comment-only lookup; stable client ID + versioned token + fail-safe gate.
- Решение: client_order_id формата p1 + первые 18 base32-символов SHA-256(attempt UUID), ровно 20 ASCII;
  comment формата v2:robotID:positionID:side:clientID; legacy трёхчастный comment поддерживается.
- Причина: deterministic correlation с DB collision guard без exactly-once обещания.
- Последствия/риски: positive match разрешает accepted; empty/not-found не разрешает rejected без
  EXT-69-001/002. Алгоритм и test vectors — compatibility contract.
- Связи: REQ-DATA-003, REQ-COMP-001, REQ-CONF-002, AC-DATA-002, AC-CONF-002, AC-COMP-001.

### ADR-004 — Decimal canonical type

- Контекст: DTO теряют дробь через int64/IntPart и invalid→zero.
- Варианты: scaled integer; string; decimal.Decimal в domain/store boundaries.
- Решение: decimal.Decimal — canonical domain type; broker decimal парсится один раз с value/error.
- Причина: NUMERIC store и ExecutionRequest уже используют decimal; новый scale contract не нужен.
- Последствия/риски: меняются shared DTO/call sites; invalid input fail-closed.
- Связи: REQ-INV-003, REQ-DATA-005/006, REQ-ERR-005, AC-DATA-004/005, AC-ERR-004.

### ADR-005 — Process-wide per-account resolver lifecycle

- Контекст: unknown разрешается после stop runner и не блокирует независимые позиции.
- Варианты: per-robot goroutine; tick PositionBook; один process-wide account worker.
- Решение: один resolver на RobotProcess/account, запускаемый после store/book wiring и останавливаемый
  process ctx; работу он claim-ит bounded per attempt, position effect применяет через узкий consumer.
- Причина: account-scoped query, runner-independent recovery, bounded goroutines.
- Последствия/риски: takeover опирается на DB claims.
- Связи: REQ-REC-003, REQ-NFR-001/002, AC-REC-004, AC-NFR-001/002.

## 4. Реестр ограничений

| ID | Краткое ограничение | REQ | AC | Источник |
|---|---|---|---|---|
| CON-ARCH-001 | Shared types не зависят от executor/position/store | FUNC/STATE | STATE-001, COMP-002 | ADR-001 |
| CON-OWN-001 | Executor — единственный mutating sender | INV-001 | CONC-001, ERR-001 | ADR-002 |
| CON-OWN-002 | PositionBook — единственный writer position status | CONC-004 | CONC-004 | t-65 |
| CON-OWN-003 | Resolver — read-only owner unknown recovery | REC-003 | REC-004 | ADR-005 |
| CON-OWN-004 | Bulk catch-up не разрешает attempt | REC-005 | REC-005 | COR-001 |
| CON-DATA-001 | Additive attempt/audit schema | DATA-001..004 | DATA-001..003 | ADR-001 |
| CON-DATA-002 | Atomic CAS transition+audit | STATE/CONC | STATE-001, CONC-001 | ADR-001 |
| CON-DATA-003 | Stable bounded client correlation | DATA-003 | DATA-002, CONF-002 | ADR-003 |
| CON-DATA-004 | Decimal/evidence monotonicity | INV-003, DATA-005/006 | DATA-004/005 | ADR-004 |
| CON-CONC-001 | DB claim guards cross-process sender | INV-001 | CONC-001 | ADR-001 |
| CON-CONC-002 | No lock across broker I/O | CONC-003 | CONC-003 | position skill |
| CON-CONC-003 | Unified order evidence apply | CONC-002/004 | CONC-002/004 | t-65 |
| CON-LIFE-001 | Per-account resolver DI/start/stop | REC-003 | REC-004, NFR-001 | ADR-005 |
| CON-ERR-001 | Allowlist classifier; ambiguity→unknown | FUNC-003/004 | HAPPY-002/003 | DEC-001 |
| CON-ERR-002 | No mutating retry capability | ERR-003 | ERR-001 | ADR-002 |
| CON-ERR-003 | Bounded read resolver | ERR-004 | ERR-003 | ADR-005 |
| CON-ERR-004 | Accepted+persist failure remains unknown | ERR-002 | ERR-002 | ADR-001 |
| CON-CONF-001 | Typed finite config + clock | CONF-001 | CONF-001 | core |
| CON-OBS-001 | Metrics/log writers and low cardinality | OBS-001..003 | OBS-001 | monitoring |
| CON-OBS-002 | Degraded gate and proof-only re-arm | OBS-004 | OBS-002 | DEC-001 |
| CON-COMP-001 | Legacy/new comment; additive rollout | COMP-001 | COMP-001 | ADR-003 |
| CON-COMP-002 | Consume identity r01 / t-41 r4 / t-65 r3 | COMP-002..004 | COMP-002 | SCR-58-007 |
| CON-COMP-003 | Unknown cannot release reservation | COMP-005 | COMP-003 | t-59 boundary |
| CON-SEC-001 | Account validation and redaction | SEC-001..003 | SEC-001/002 | t-63 |
| CON-PERF-001 | Bounded per-account work and cleanup | NFR-001/002 | NFR-001/002 | ADR-005 |
| CON-TEST-001 | Deterministic broker/store/clock seams | cross-cutting | dynamic AC | testing |
| CON-TEST-002 | Test DB/migration safety | DATA/CONC | DATA/CONC/REC | testing |
| CON-DOC-001 | Runbook and API evidence register | DOC-001/002 | DOC-001/002 | requirements |
| CON-SCOPE-001 | Adjacent ownership is excluded | scope | deferred | ownership |

## 5. Components, ownership и dependencies

### CON-ARCH-001 — Направление зависимостей

ОБЯЗАН: новый internal/types/placement.go содержать outcome/state/attempt value types без зависимости от
executor, position, store и Finam proto; adapters конвертируют proto на границе.
НЕ ДОЛЖЕН: store импортировать executor/position либо resolver импортировать concrete PositionBook.
Причина: исключить cycle и сохранить consumer-side interfaces.
Связи: REQ-FUNC-001, REQ-STATE-001, AC-STATE-001, AC-COMP-002.

### CON-OWN-001 — Единственный mutating sender

ОБЯЗАН: executor.Executor через узкий attempt-store interface создать/claim attempt и ровно один раз вызвать
single-shot placer.
НЕ ДОЛЖЕН: facade, resolver, position recovery или transport иметь PlaceRetry/replay capability.
Причина: архитектурное доказательство RPC≤1.
Связи: REQ-INV-001, REQ-ERR-003, AC-CONC-001, AC-ERR-001, ADR-002.

### CON-OWN-002 — Single writer position state

ОБЯЗАН: resolver передавать order/fill facts в существующий PositionBook order application seam; только
PositionBook/t-65 ordering меняет status.
НЕ ДОЛЖЕН: resolver напрямую вызывать MarkOpen/MarkFailed/ClosePosition либо писать terminal status.
Причина: отсутствие второго terminal writer.
Связи: REQ-FUNC-007, REQ-CONC-004, AC-CONC-004.

### CON-OWN-003 — Владелец unknown recovery

ОБЯЗАН: process-wide resolver владеть scheduling/budget read-only reconciliation; store владеет persisted
outcome, Executor — initial transition, PositionBook — gate projection.
НЕ ДОЛЖЕН: lifecycle resolver зависеть от RobotPositionFacade/runner.
Причина: recovery после stop/takeover.
Связи: REQ-REC-003/004, AC-REC-004, ADR-005.

### CON-OWN-004 — Изоляция targeted resolution от bulk catch-up

ОБЯЗАН: targeted resolver владеть собственной attempt identity, критериями coverage/freshness и outcome;
bulk outcome t-50 ограничен его REQ/AC и не несёт attempt-specific proof.
НЕ ДОЛЖЕН: account-level bulk catch-up разрешать конкретную placement attempt по совпадению позиции,
account snapshot или bulk result, подменять targeted outcome либо снимать gate.
Причина: bulk snapshot не доказывает исход конкретной заявки (COR-001).
Связи: REQ-REC-005, AC-REC-005, [integration-contract-t50.md](integration-contract-t50.md).

## 6. Data, store и migrations

### CON-DATA-001 — Placement schema

ОБЯЗАН: additive goose migration создать:

- placement_attempts: UUID id; immutable account/robot/run/position/request/intent/symbol/side/quantity;
  client ID/comment; state; optional typed order identity; gate release marker; timestamps/version;
- placement_attempt_events: append-only from/to state, source/reason, broker aliases, decimal fill,
  transport/auth generation, evidence timestamp/version;
- unique account+client ID, account-scoped owner FKs и partial unique open gate по account+position;
- indexes account+state+updated_at и account+position.

НЕ ДОЛЖЕН: migration создавать reservation/capacity fields, переписывать legacy orders или удалять данные.
Причина: pre-broker journal, account isolation, bounded scan.
Связи: REQ-DATA-001..004, REQ-STATE-004, AC-DATA-001..003.

### CON-DATA-002 — Atomic transitions

ОБЯЗАН: store выполнять state CAS с expected state/version и append audit в одной transaction; claim —
условный prepared→dispatching с проверкой affected row. Commit dispatching завершается до RPC.
НЕ ДОЛЖЕН: process-local mutex/lease/TTL заменять DB claim либо возвращать dispatching в prepared.
Причина: cross-process single sender и crash boundary.
Связи: REQ-STATE-001..003, REQ-CONC-001, AC-STATE-001, AC-CONC-001, AC-REC-001/002.

### CON-DATA-003 — Correlation и typed identity

ОБЯЗАН: correlation следовать ADR-003; finam_order_identities/evidence DTO поддерживают account-scoped client
ID и optional link attempt→OrderRef; collision завершается до claim/RPC.
НЕ ДОЛЖЕН: client ID подменять OrderId namespace или считаться absence proof.
Причина: адресность без ложной idempotency.
Связи: REQ-DATA-003, REQ-FUNC-005/006, AC-DATA-002, AC-HAPPY-003.

### CON-DATA-004 — Decimal boundary и monotonic attempt evidence

ОБЯЗАН: T-69 хранить и передавать quantity попытки/evidence как decimal.Decimal без потери точности;
attempt resolver обязан потреблять monotonic fill facts, поставленные по контракту
[order-management r01](../../contracts/order-management/r01.md) (ORDERS-REQ-003/005; producer —
реализованная T-58).
НЕ ДОЛЖЕН: attempt/store/resolver path преобразовывать exact decimal в integer, понижать уже сохранённый
cumulative fill или превращать malformed upstream fact в zero.
Владелец broker parsing, live/GetOrders DTO, producer persistence и early-fill ordering — order-management
r01; t-69 не дублирует producer repair.
Причина: durable attempt использует точное количество и evidence, не дублируя producer repair.
Связи: REQ-INV-003 (boundary), REQ-DATA-005/006, REQ-ERR-005, AC-DATA-004/005, AC-ERR-004.

### Migration/rollback contract

Migration ОБЯЗАНА применяться после identity-схемы t-63 (преемник — identity r01) и до runtime t-69. Новый runtime fail-fast при отсутствии schema.
Down после записанных attempts НЕ ДОЛЖЕН удалять evidence: применяется forward-fix exception по образцу t-63.

## 7. Concurrency, ordering и external I/O

### CON-CONC-001 — Cross-process claim

ОБЯЗАН: unique open-gate и CAS claim сериализовать attempts account/position; loser rereads state без broker call.
НЕ ДОЛЖЕН: Executor.seen быть safety proof; допустим лишь bounded cache после durable check.
Причина: restart/takeover.
Связи: REQ-INV-001, REQ-CONC-001, AC-CONC-001.

### CON-CONC-002 — Lock/I/O boundary

ОБЯЗАН: DB transaction и segMu завершаться до network wait; после I/O state reread/CAS проверяет stale result.
Lock order: DB claim → commit → network → DB evidence → короткий segMu apply.
НЕ ДОЛЖЕН: network I/O выполняться под DB lock или segMu.
Причина: отсутствие deadlock/global stall.
Связи: REQ-CONC-003, REQ-NFR-002, AC-CONC-003.

### CON-CONC-003 — Order evidence ordering

ОБЯЗАН: response/stream/query/replay использовать общий idempotent evidence-store + PositionBook apply path
с typed OrderRef и monotonic fill; terminal ordering наследуется t-65.
НЕ ДОЛЖЕН: source-specific handler регрессировать outcome/position или повторно суммировать fill.
Причина: event permutations.
Связи: REQ-CONC-002/004, REQ-REC-004, AC-CONC-002/004, AC-DATA-005.

## 8. Lifecycle, DI и background work

### CON-LIFE-001 — Resolver lifecycle

ОБЯЗАН: RobotProcess composite root создать resolver на account, внедрить store/order reader/applier,
запустить после store/book construction и остановить через process ctx с bounded drain. Start/Stop idempotent;
bootstrap переводит orphan dispatching в observable unknown и сканирует persisted backlog. Nil required deps —
constructor error до side effects.
НЕ ДОЛЖЕН: stop/restart runner останавливать account resolver или терять durable backlog.
Причина: unknown survives runner.
Связи: REQ-REC-003, REQ-NFR-001, AC-REC-004, AC-NFR-001.

## 9. Error propagation, retry и recovery

### CON-ERR-001 — Outcome classifier

ОБЯЗАН: classifier использовать allowlist not_sent/explicit broker reject; после durable dispatch любой
неизвестный transport/API error даёт unknown. Positive identity/fill имеет приоритет.
НЕ ДОЛЖЕН: raw error, cancel/reject после fill или empty snapshot давать rejected.
Причина: fail-safe policy.
Связи: REQ-FUNC-003/004, REQ-INV-005, AC-HAPPY-002/003, AC-EDGE-002.

### CON-ERR-002 — Single-shot transport

ОБЯЗАН: mutating OrderPlacer вызвать Finam PlaceOrder один раз под deadline; Unauthenticated возвращается
Executor без RetryUnauthenticated replay. Auth recovery обслуживает будущие calls/read path.
НЕ ДОЛЖЕН: generic transport retry принимать mutating closure.
Причина: один RPC attempt.
Связи: REQ-ERR-003, AC-ERR-001, ADR-002.

### CON-ERR-003 — Resolver retry

ОБЯЗАН: read-only query использовать единый config budget/backoff/context; exhaustion/cancel оставляет
unknown/gate и distinct diagnostic. Positive match разрешается; negative result — лишь при доказанном EXT.
НЕ ДОЛЖЕН: query error превращаться в resend permission.
Причина: bounded fail-safe recovery.
Связи: REQ-ERR-004, REQ-INV-002, AC-ERR-003, AC-EDGE-001.

### CON-ERR-004 — Response persistence failure

ОБЯЗАН: broker success bounded сохранять identity/evidence; до commit attempt остаётся dispatching/unknown.
После failure facade получает typed unknown, не critical-retry signal.
НЕ ДОЛЖЕН: volatile ID считаться durable или очищать gate.
Причина: response→DB crash window.
Связи: REQ-ERR-002, REQ-REC-001, AC-ERR-002.

## 10. Configuration и time

### CON-CONF-001 — Typed resolver config

ОБЯЗАН: internal/config предоставить PlacementResolverConfig с finite defaults для interval, max attempts,
backoff base/cap, query limit и max concurrency; validation до Start. Zero/absent YAML использует defaults,
negative и cap<base fail-fast. Resolver принимает clock/ticker seam.
НЕ ДОЛЖЕН: package globals/hardcoded retry быть вторым источником; wall clock не является proof outcome.
Причина: deterministic bounded policy.
Связи: REQ-CONF-001, AC-CONF-001.

## 11. Observability

### CON-OBS-001 — Metrics и logs

ОБЯЗАН: TradingRecorder реализовать low-cardinality unknown gauge, resolution/suppressed-retry counters и age
observation; writers находятся в transition/resolver paths. Labels — account/outcome/reason class, не IDs/comment.
Remove process очищает gauge series. Correlation IDs допустимы только structured log fields.
НЕ ДОЛЖЕН: metric регистрироваться без writer/reset lifecycle.
Причина: operator evidence.
Связи: REQ-OBS-001..003, AC-OBS-001.

### CON-OBS-002 — Degrade/re-arm

ОБЯЗАН: persisted action-gate быть источником degraded status позиции; resolution transaction — единственный
re-arm trigger. Global readiness не понижается только из-за isolated unknown.
НЕ ДОЛЖЕН: TTL/query exhaustion/runner stop re-arm gate.
Причина: availability without safety loss.
Связи: REQ-OBS-004, AC-OBS-002.

## 12. Compatibility, rollout и rollback

### CON-COMP-001 — Comment/event compatibility

ОБЯЗАН: parser принимать legacy 3-part и new v2 5-part comments; stream/query DTO переносит client ID, но
legacy event без него сохраняет attribution без safe-resend semantics.
НЕ ДОЛЖЕН: rollout требовать destructive backfill comments.
Причина: rolling compatibility.
Связи: REQ-COMP-001, AC-COMP-001.

### CON-COMP-002 — Связанные контракты и ревизии

ОБЯЗАН: implementation compile against identity r01 (кандидат, не опубликован; преемник t-63 r3 по
переходному правилу методики), t-65 requirements r3 (delta verification PENDING) и t-41 requirements r4
(независимый stage-03 не закрыт — VER-002), сохраняя account, typed identity и terminal ordering. До
закрытия соответствующих upstream gates включение приёмки против этих зависимостей остаётся заблокированным;
rebase conflict signatures возвращается в verification, не обходится raw-string adapter.
НЕ ДОЛЖЕН: t-69 создавать альтернативные transport retry, OrderRef или terminal writer.
Причина: overlapping WIP.
Связи: REQ-COMP-002..004, AC-COMP-002.

### CON-COMP-003 — Downstream risk projection

ОБЯЗАН: read model различать accepted/rejected/unknown и confirmed fill/residual; unknown не содержит release
permission. T-69 не пишет reservation state.
НЕ ДОЛЖЕН: TTL/crash/error map to capacity release.
Причина: consumer t-36/t-59.
Связи: REQ-COMP-005, AC-COMP-003.

## 13. Security, trust boundaries и account isolation

### CON-SEC-001 — Account-scoped trust boundary

ОБЯЗАН: adapter/store/resolver/Executor валидировать account/environment и parent attribution до query/claim/RPC;
DB keys/FK включают account. Client ID/comment/decimal/status считаются untrusted. Credentials остаются в Finam
client boundary; evidence/logs/metrics хранят лишь generation/class.
НЕ ДОЛЖЕН: current config перепривязывать attempt либо secret попадать в errors/fixtures.
Причина: identity r01 (преемник t-63) and broker boundary.
Связи: REQ-INV-004, REQ-SEC-001..003, AC-SEC-001/002.

## 14. Performance, backpressure и resources

### CON-PERF-001 — Bounded isolation

ОБЯЗАН: resolver иметь worker/concurrency cap, bounded page/query limit и один scheduled item на attempt;
durable DB backlog — source of truth, не unbounded memory queue. Stop отменяет timers/workers; ошибка одной
attempt/account не останавливает другие.
НЕ ДОЛЖЕН: capacity exhaustion drop evidence или разрешать placement.
Причина: resource safety.
Связи: REQ-NFR-001/002, AC-NFR-001/002, ADR-005.

## 15. Test architecture

### CON-TEST-001 — Deterministic seams

ОБЯЗАН: Executor/Resolver зависеть от consumer-local interfaces для attempt store, single-shot placer,
order reader, evidence applier, clock/ticker; fakes считают calls, barriers фиксируют interleavings/crash hooks.
НЕ ДОЛЖЕН: production code иметь test-only branch или AC использовать sleep/live broker.
Причина: core/testing.
Связи: AC-HAPPY-001..004, AC-STATE-001/002, AC-CONC-001..004, AC-REC-001..005,
AC-ERR-001..004, AC-NFR-001/002.

### CON-TEST-002 — Store/migration safety

ОБЯЗАН: schema, partial unique, CAS/audit, collision и crash recovery проверяться через
internal/testdb.URL(t) и DB *_test; fixtures создают t-63 parents и очищаются FK-safe.
НЕ ДОЛЖЕН: test читать direct env DSN, использовать shares_analyzer или выдавать SKIP за PASS.
Причина: core/testing.
Связи: AC-DATA-001..003, AC-CONC-001, AC-REC-001/002.

Contract tests покрывают exact decimal, length 19/20/21 и 127/128/129, legacy/new comments, metric labels и
consumer projection. Race run только дополняет barriers.

## 16. Документация и эксплуатация

### CON-DOC-001 — Операторский контракт

ОБЯЗАН: runbook описать unknown lookup, proof sources, age/exhaustion alert, re-arm и запрет resend; evidence
register фиксирует EXT-69-001/002 source/version/date/negative result.
НЕ ДОЛЖЕН: grace period описываться как absence proof.
Причина: operational safety.
Связи: REQ-DOC-001/002, AC-DOC-001/002.

## 17. Change surface

> Примечание r2: строки с decimal-производителем (`internal/events/types.go`, order_stream, order_store,
> order_identity_store и их тесты) унаследованы от объединённой постановки t-58; producer path реализован
> T-58 и регулируется order-management r01 (ORDERS-REQ-003/005). В границах t-69 эти файлы затрагиваются
> только в attempt-boundary части (client ID, attempt link, потребление decimal без преобразования);
> полный inventory consumers — VER-003, этап 02 планирования.

| Путь | Действие | Ответственность изменения | Связи |
|---|---|---|---|
| migrations/20261002000001_t69_placement_attempts.sql | создать | Attempts/audit, client identity, indexes/FK/forward-fix | CON-DATA-001..003 |
| internal/types/placement.go | создать | Outcome/state/attempt types | CON-ARCH-001 |
| internal/types/placement_test.go | создать | Enum/transition/correlation vectors | CON-TEST-001 |
| internal/store/placement_attempt_store.go | создать | Prepare/claim/transition/audit/backlog/gate CAS | CON-DATA-001/002 |
| internal/store/placement_attempt_store_test.go | создать | Schema/store/claim/crash evidence | CON-TEST-002 |
| internal/store/order_identity_store.go | изменить | Client ID lookup, attempt link, monotonic fill | CON-DATA-003/004 |
| internal/store/order_identity_store_test.go | изменить | Collision/client lookup/monotonic cases | CON-TEST-002 |
| internal/store/finam_order.go | изменить | Client ID payload | CON-DATA-003 |
| internal/store/order_store.go | изменить | Materialization with monotonic evidence | CON-DATA-004 |
| internal/store/order_store_filled_test.go | изменить | Early fill/materialization/restart | AC-DATA-005 |
| internal/events/types.go | изменить | Typed outcome/attempt/decimal/client ID | CON-ARCH-001, CON-DATA-004 |
| internal/trading_robot/placement/correlation.go | создать | Encoder/parser/matcher ADR-003 | CON-DATA-003, CON-COMP-001 |
| internal/trading_robot/placement/correlation_test.go | создать | Golden/bounds/legacy fixtures | AC-DATA-002, AC-CONF-002, AC-COMP-001 |
| internal/trading_robot/placement/resolver.go | создать | Process-wide bounded read-only resolver | CON-OWN-003, CON-LIFE-001 |
| internal/trading_robot/placement/resolver_test.go | создать | Empty/late/exhaustion/isolation | AC-HAPPY-003, AC-EDGE-001, AC-ERR-003, AC-NFR-001/002 |
| internal/trading_robot/executor/executor.go | изменить | Prepare/claim/classifier/one RPC/typed result | CON-OWN-001, CON-ERR-001/004 |
| internal/trading_robot/executor/executor_test.go | изменить | Outcome/RPC/crash/store failure/decimal | AC-HAPPY-001/002, AC-ERR-001/002 |
| internal/trading_robot/order_management/order_placer.go | изменить | Single-shot Place, client ID/comment, read queries | CON-ERR-002, CON-DATA-003 |
| internal/trading_robot/order_management/order_placer_test.go | изменить | RPC/account/payload/bounds | AC-ERR-001, AC-CONF-002, AC-SEC-001 |
| internal/trading_robot/order_management/mock/order_placer_mock.go | регенерировать | Updated interface mock | CON-TEST-001 |
| internal/trading_robot/order_stream/real_order_streaming.go | изменить | Client ID + strict decimal | CON-DATA-003/004 |
| internal/trading_robot/order_stream/real_order_streaming_test.go | изменить | Decimal/client ID/invalid fixtures | AC-DATA-004, AC-ERR-004 |
| internal/trading_robot/position/shared.go | изменить | Decimal/client broker DTO, attempt interfaces | CON-ARCH-001 |
| internal/trading_robot/position/book.go | изменить | Durable gate and typed outcome | CON-OWN-002, CON-OBS-002 |
| internal/trading_robot/position/book_test.go | изменить | Gate/outcome/isolation | AC-STATE-002, AC-CONC-003 |
| internal/trading_robot/position/facade.go | изменить | Remove close retry; typed outcome | CON-OWN-001, CON-ERR-002 |
| internal/trading_robot/position/facade_test.go | изменить | Suppression/no retry/unknown | AC-ERR-001, AC-OBS-002 |
| internal/trading_robot/position/book_recovery.go | изменить | Attempt-aware empty snapshot/decimal/residual | CON-DATA-004, CON-ERR-003 |
| internal/trading_robot/position/book_recovery_confirm_test.go | изменить | Empty-first/visible-later/restart | AC-REC-002/003 |
| internal/trading_robot/position/book_recovery_closing_test.go | изменить | Partial/residual close | AC-HAPPY-004, AC-EDGE-002 |
| internal/trading_robot/position/order_apply.go | изменить | Unified evidence resolution | CON-CONC-003 |
| internal/trading_robot/position/order_apply_test.go | изменить | Permutations/stale terminal/decimal | AC-CONC-002/004 |
| internal/config/placement_resolver.go | создать | Typed defaults/validation | CON-CONF-001 |
| internal/config/placement_resolver_test.go | создать | absent/zero/negative/min/cap | AC-CONF-001 |
| internal/monitoring/metrics.go | изменить | Unknown/resolution/suppressed metrics | CON-OBS-001 |
| internal/monitoring/metrics_test.go | изменить | Update/reset/labels | AC-OBS-001 |
| internal/di/robot_process.go | изменить | Store/resolver/config/metrics/query DTO wiring | CON-LIFE-001, CON-COMP-002 |
| internal/di/robot_process_test.go | изменить | Start/stop/nil deps/offline integration | AC-COMP-002, AC-REC-004 |
| internal/di/placement_integration_test.go | создать | Account isolation end-to-end offline | AC-SEC-001, AC-COMP-002 |
| docs/robot/executor.md | изменить | Typed outcome/one RPC/attempt ownership | CON-DOC-001 |
| docs/robot/order-management.md | изменить | Client correlation/API gate | CON-DOC-001 |
| docs/robot/position-book.md | изменить | Durable gate/recovery | CON-DOC-001 |
| docs/robot/placement-unknown-runbook.md | создать | Operator lookup/escalation/re-arm | AC-DOC-001 |
| docs/robot/finam-placement-contract.md | создать | EXT-69-001/002 evidence register | AC-DOC-002 |
| .claude/skills/domain/trading-executor.md | изменить после финального checkpoint | Skill-builder sync | AGENTS завершение |
| .claude/skills/domain/order-management.md | изменить после финального checkpoint | Skill-builder sync | AGENTS завершение |
| .claude/skills/domain/trading-position.md | изменить после финального checkpoint | Skill-builder sync | AGENTS завершение |

### Generated/mocks

- Только internal/trading_robot/order_management/mock/order_placer_mock.go после изменения source interface.
- На этом этапе генерацию не запускать. Planner объявляет action generate, загружает workflow и использует
  make mock; make generate запрещён.
- Vendored proto/generated Finam files не изменяются.

### Миграции и порядок выкладки

- t-63 schema → t-69 additive schema → t-69 runtime → observability/alerts.
- Старый runtime не должен работать параллельно с включённым t-69 mutating sender.
- Runtime rollback допустим только до первого t-69 placement; после evidence — forward-fix.

## 18. Явно запрещённые изменения

- CON-SCOPE-001: НЕ ДОЛЖНЫ изменяться reservation tables/accounting, risk sizing, broker-net reconciler,
  raw trade inbox, symbol scheduling или compensating trades — владельцы t-36/t-59/t-73/t-51/t-53/t-54.
- CON-SCOPE-002: НЕ ДОЛЖНЫ изменяться vendored proto/generated Finam clients или объявляться broker
  idempotency/absence guarantees без EXT evidence.
- CON-SCOPE-003: НЕ ДОЛЖНЫ удаляться legacy comment parsing, t-63 OrderRef/account checks или t-65 ordering.
- CON-SCOPE-004: НЕ ДОЛЖНЫ запускаться live robot/broker RPC, production DB migrations либо make generate.

## 19. Трассировка REQ/AC → constraints

| Requirement | Acceptance criteria | Constraints / baseline | Статус |
|---|---|---|---|
| REQ-INV-001/002/005, REQ-FUNC-001..007 | AC-HAPPY-001..003, AC-EDGE-001/002, AC-ERR-001 | CON-OWN-001/002, CON-ERR-001..004 | покрыто |
| REQ-INV-003, REQ-DATA-005/006, REQ-ERR-005 | AC-DATA-004/005, AC-ERR-004 | CON-DATA-004, ADR-004 | покрыто |
| REQ-INV-004, REQ-SEC-001..003 | AC-SEC-001/002 | CON-SEC-001 | покрыто |
| REQ-FUNC-008 | AC-HAPPY-004 | CON-CONC-003, CON-DATA-004 | покрыто |
| REQ-STATE-001..004 | AC-STATE-001/002, AC-REC-001/002 | CON-DATA-001/002, CON-OBS-002 | покрыто |
| REQ-CONC-001..004 | AC-CONC-001..004 | CON-CONC-001..003, CON-OWN-002 | покрыто |
| REQ-DATA-001..004 | AC-DATA-001..003 | CON-DATA-001..003 | покрыто |
| REQ-REC-001..005 | AC-REC-001..005 | CON-DATA-002, CON-LIFE-001, CON-ERR-003/004, CON-OWN-004 | покрыто |
| REQ-ERR-001..004/006 | AC-DATA-001, AC-ERR-001..003, AC-EDGE-002 | CON-ERR-001..004 | покрыто |
| REQ-CONF-001/002 | AC-CONF-001/002 | CON-CONF-001, CON-DATA-003 | покрыто |
| REQ-OBS-001..004 | AC-OBS-001/002 | CON-OBS-001/002 | покрыто |
| REQ-NFR-001/002 | AC-NFR-001/002, AC-CONC-003 | CON-PERF-001, CON-LIFE-001 | покрыто |
| REQ-COMP-001 | AC-COMP-001 | CON-COMP-001, ADR-003 | покрыто |
| REQ-COMP-002..004 | AC-COMP-002, AC-CONC-004 | CON-COMP-002 | покрыто |
| REQ-COMP-005 | AC-COMP-003 | CON-COMP-003 | покрыто |
| REQ-DOC-001/002 | AC-DOC-001/002 | CON-DOC-001 | покрыто |
| Все dynamic AC | соответствующие AC | CON-TEST-001; store cases — CON-TEST-002 | покрыто |
| REQ-FUNC-002, REQ-FUNC-004, REQ-FUNC-006 | AC-HAPPY-001, AC-HAPPY-003 | CON-ERR-001/003, CON-OWN-002 | покрыто явно |
| REQ-STATE-002, REQ-STATE-003, REQ-REC-002 | AC-REC-002, AC-REC-003 | CON-DATA-002, CON-ERR-003 | покрыто явно |
| REQ-DATA-002, REQ-DATA-004, REQ-DATA-006 | AC-DATA-003, AC-DATA-005 | CON-DATA-001/002/004 | покрыто явно |
| REQ-ERR-006 | AC-EDGE-002 | CON-ERR-001, CON-DATA-004 | покрыто явно |
| REQ-OBS-002, REQ-OBS-003 | AC-OBS-001 | CON-OBS-001 | покрыто явно |
| REQ-SEC-002, REQ-SEC-003 | AC-SEC-001, AC-SEC-002 | CON-SEC-001 | покрыто явно |
| REQ-COMP-003, REQ-COMP-004 | AC-COMP-002, AC-CONC-004 | CON-COMP-002, CON-OWN-002 | покрыто явно |
| REQ-DOC-002 | AC-DOC-002 | CON-DOC-001 | покрыто явно |
| REQ-NFR-002 | AC-NFR-002 | CON-PERF-001 | покрыто явно |

## 20. Реализуемость и зависимости

| Зависимость/риск | Проверка | Результат | Влияние |
|---|---|---|---|
| identity r01 (кандидат, преемник t-63 r3) | Кандидат сверен на T, не опубликован; dirty interfaces/migrations inspected | Реализуемо; consume r01 по переходному правилу | Публикация/rebase gate |
| t-41 transport r4 | Независимый stage-03 не закрыт (VER-002) | Локализуется в mutating adapter | Read retry остаётся; gate до закрытия stage-03 |
| t-65 ordering r3 | Delta verification PENDING | Реализуемо через common apply | Direct resolver writes forbidden; gate до закрытия delta verification |
| EXT-69-001 | Vendored field/limit only | Server semantics unknown | No absence proof |
| EXT-69-002 | GetOrder требует OrderId; history unknown | Empty result insufficient | Unknown/operator mitigation |
| Dirty checkout | User WIP overlaps surface | Не blocker authoring | Не откатывать unrelated |
| Import graph | Shared types + local interfaces | Cycle не нужен | CON-ARCH-001 |
| Safe tests | Existing fakes/testdb/metrics registry | Все AC offline | Нет manual-only safety AC |

## 21. Профиль полноты архитектуры

| Аспект | Применим | CON / почему N/A |
|---|---|---|
| Components/ownership | да | CON-ARCH-001, CON-OWN-001..004 |
| Data/migrations | да | CON-DATA-001..004 |
| Concurrency/I/O | да | CON-CONC-001..003 |
| Lifecycle/DI/background | да | CON-LIFE-001 |
| Errors/recovery | да | CON-ERR-001..004 |
| Config/time | частично | CON-CONF-001; calendar/timezone N/A |
| Observability | да | CON-OBS-001/002 |
| Security/trust/account | да | CON-SEC-001 |
| Performance/backpressure | да | CON-PERF-001 |
| Test architecture | да | CON-TEST-001/002 |
| Compatibility/rollout/docs | да | CON-COMP-001..003, CON-DOC-001 |

## 22. Открытые вопросы и блокеры

Унаследованные VER-findings исторического verification распределены адресно (предположения не выдаются
за факты; «владелец не назначен» фиксируется явно):

- VER-001 (environment заявлен security boundary, identity model отсутствует) — BLOCKER для
  REQ-SEC-003/CON-SEC-001/AC-SEC-001. Владелец не назначен: выбор trust model (явная immutable environment
  identity либо нормативный single-environment `prod`) принадлежит владельцу security-модели; до решения
  действует fail-closed трактовка.
- VER-003 (change surface и interface handoff не покрывают всех consumers) — владелец: планирование t-69
  (этап 02: полный inventory implementers/mocks/consumers и точный Executor→placer handoff до plan).
- VER-004 (safe explicit broker reject без внешнего evidence/allowlist) — владелец: EXT evidence research
  (EXT-69-001/002, AC-DOC-002); до evidence действует fail-safe baseline — unknown вместо rejected.
- VER-006 (WARN-storm неизменного recovery incident) — не принадлежит t-58/t-69 (lifecycle warnings
  recovery-инкаенда книги); владелец не назначен, кандидаты — position-lifecycle/observability по решению
  владельца карты доменов; не блокирует attempt-нормы t-69, остаётся открытым GAP.
- EXT-69-001/002 остаются evidence gates и residual risks, но не блокируют fail-safe архитектуру.
