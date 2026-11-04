# Архитектурные ограничения: Восстановление потоков и транспорта Finam (T-41)

Статус: DELTA ДОБАВЛЕНА; ТРЕБУЕТ НЕЗАВИСИМОГО SPEC-03
Ревизия: 16
Основано на requirements revision: 16
Основано на acceptance criteria revision: 16
Изменения r16: domain predicate отсутствующих local orders перенесён в T-51; T-41 потребляет текущий source outcome.
История r15: принято окно Trades семь суток от фактического старта pass; актуализирован поставленный raw-only API T-53.
История r14: устранены противоречия r12/r13 по retention; проверенный explicit Trades request включён как evidence, подготовлен независимый handoff.
История r13: доступная выдача Finam и перекрёстная сверка вместо требования полной истории по датам.
История r12: raw intake остаётся T-53; принята вся доступная история GetTrades в бюджете 30с/15 RPC.
История r11: метрики stream ingress/processing/backpressure/recovery и Account dedup freshness.
История r10: приняты periodic 30м ±60с, бюджет 30с/15 RPC; добавлена наблюдаемость кастомного клиента.
История r9: пользователь установил Account max_age = 24 часа; успешно обработанные дубликаты обновляют freshness.
История r8: принят DEC-41-013; raw-only late intake отделён от business apply, добавлены проверяемые границы.
История r6 (2026-10-11, детальная проработка): уточнены drain до публикации, cutover при неполном catch-up, ack timeout и достаточность recovery evidence; лишние ownership gates сняты без передачи доменных норм. На момент r6 DEC-41-011/012/013 были открыты; актуальный выбор — в r7.
История r5: уточнены границы activation/apply, доказательство price delivery и сохранение контрактов T-53/T-62; открытые решения не приняты автоматически. Независимый SPEC-03 по дельте не выполнен.
История r4: CON-OWN-006 закрепляет generation publisher, handle binding и порядок вызова T-50; предыдущие ограничения сохранены.

## 1. Базис и применимые skills

| Источник | Что наследуется | Task-specific дельта / конфликт |
|---|---|---|
| `.claude/skills/core/code-style.md` | package boundaries, context/error discipline | Managed lifecycle и typed outcomes не допускают log-and-drop terminal errors. |
| `.claude/skills/core/skeleton.md` | DI, interface-at-consumer, narrow construction seams | Process-wide transport manager создаётся в composition root, consumers получают узкие facade-интерфейсы. |
| `.claude/skills/core/testing.md` | deterministic unit/component tests, безопасная test DB | Нужны fake clock, barriers, fake Recv/Auth/client factory; root и nested module тестируются отдельно. |
| `.claude/skills/domain/finam-grpc-client.md` | Текущий unary/streaming/auth baseline | Skill описывает старый upstream runtime и после реализации обязан быть обновлён по skill-builder; до этого нормативны REQ/AC T-41. |
| `.claude/skills/domain/price-provider.md` | Один shared price stream на symbol и fan-out | Добавляются idle recovery, generation fencing, gap-fill и per-subscriber bounded delivery. |
| `.claude/skills/domain/order-management.md` | Order/Trade apply и существующая catch-up граница | Retry placement удаляется; stream loss/overflow только сигнализируют T-50 coordinator. |
| `.claude/skills/domain/robot-supervisor.md` | Health/readiness и lifecycle роботов | TradingGate отделяется от HTTP readiness; session result становится interval-based. |
| `.claude/skills/domain/robot-metrics.md` | Prometheus naming/cardinality/lifecycle | Добавляются bounded recovery/freshness/generation series и явные production writers. |
| `.claude/skills/domain/trading-executor.md` | Execution pipeline и result propagation | `ExecutionRequest` получает явный intent; placement attempt содержит один mutating RPC. |
| `.claude/skills/domain/trading-position.md` | PositionBook и persisted held states | Account-scoped inventory T-41 потребляет завершённый T-63 store contract и не выводит ownership из process-global account. |
| `spec/backlog/t-63. account-identity-scoping/constraints.md` revision 10 («ГОТОВО К ВЕРИФИКАЦИИ») | Нормативный account identity/schema/store contract prerequisite | T-41 не переносит migration/backfill/store ownership; dependency order закреплён REQ-COMP-010/AC-COMP-010. T-63 COMPLETE по final-verification r5; потребляемое API уже в HEAD b6cecce. Этот review не повторяет runtime validations. |
| `spec/contracts/account-reconciliation/r01.md` (RECON-REQ-005/006, RECON-AC-005/006) | Действующий candidate: generation lock/apply ack/Fresh и catch-up singleflight/budget | T-41 потребляет их ссылками (REQ-CONC-005, REQ-DATA-005, REQ-REC-005); task-local дельты перечислены в requirements. |
| `spec/contracts/broker-transport/r01.md` (TRANSPORT-REQ-001) | Действующий candidate: generic unary auth retry `RetryUnauthenticated` | Дельта T-41 запрещает generic retry для mutating RPC; будущая ревизия контракта обязана это зафиксировать — SPEC-03 pending (requirements, раздел 12). |
| `spec/contracts/order-management/r01.md` (ORDERS-REQ-001/L-001) | Действующий candidate: `PlaceRetry` как поведение-дефект | Дельта T-41 удаляет `PlaceRetry` из live-path; будущая ревизия контракта обязана это зафиксировать — SPEC-03 pending (requirements, раздел 12). |

## 2. Архитектурное резюме

Локальный selective fork `third_party/go-finam-grpc` предоставляет только используемые unary API и
Bar/Order/Trade/Account managed streams. Он выполняет ровно одну попытку Subscribe/Recv, публикует typed event
и terminal outcome и не владеет application retry, TradingGate, readiness или catch-up.

Единственный process-wide `FinamTransportManager` в `internal/finam/transport` владеет auth и transport
generations, client leases, fencing, auth singleflight, correlation/circuit и безопасной заменой transport.
Live consumers получают только узкие manager-backed facades; raw/generated client не выходит из manager.
Price provider владеет local recovery и gap-fill. T-50 coordinator остаётся единственным владельцем account
catch-up. `RobotProcess` владеет запуском, rollback и bounded shutdown всего runtime.

Safety admission реализуется отдельным композиционным `TradingGate`: open требует отсутствия всех blocking
reasons перед подготовкой и непосредственно перед RPC; close разрешён только когда доказано снижение
account-scoped exposure. HTTP readiness остаётся операторским сигналом, а не authorization source.

Account-scoped persisted inventory T-41 реализуется только после завершения ранней schema/store/query части
T-63: persisted account identity robots/positions, integrity/backfill и account-filtered held-position lookup.
T-41 не изменяет этот store contract, а потребляет его через узкий interface для critical stale inventory,
gate/readiness/alert/close-authorization effects. Остальной transport/fork scope не зависит от полного
завершения T-63.

## 3. Архитектурные решения

### ADR-001 — Selective nested module вместо полного upstream mirror

- Контекст: требуется исправлять lifecycle и race непосредственно в библиотеке, не сопровождая неиспользуемые streams.
- Варианты: продолжить внешний dependency; полный mirror; selective nested module.
- Решение: `third_party/go-finam-grpc`, module path `github.com/victor-diditskiy/go-finam-grpc`, package `finam`, root `require v0.0.0` + local `replace`; переносится только фактически используемая surface.
- Причина: сохраняется стабильный import/API contract и последующий перенос в отдельный repository без поддержки Quote/OrderBook/OrderTrade/examples.
- Последствия/риски: две независимые module verification boundaries; provenance/allowlist обязательны.
- Связи: `REQ-COMP-001`—`REQ-COMP-006`, `AC-COMP-001`—`AC-COMP-006`.

### ADR-002 — Fork выполняет одну stream attempt

- Контекст: вложенные retry loops создают двойных владельцев budget и неразрешимые lifecycle races.
- Варианты: retry внутри fork; retry в каждом adapter; one-attempt fork + application owner.
- Решение: fork создаёт один managed stream attempt со states `NEW/RUNNING/TERMINAL/DRAINING/CLOSED`, typed event и ровно одним terminal outcome.
- Причина: retry policy остаётся на уровне, знающем business recovery/evidence.
- Последствия/риски: application manager/providers обязаны обработать каждый terminal outcome.
- Связи: `REQ-INV-001`, `REQ-FUNC-001`, `REQ-FUNC-002`, `REQ-STATE-001`—`REQ-STATE-004`.

### ADR-003 — Один process-wide transport manager

- Контекст: raw client сейчас хранится в DI, price/order/trade/account adapters и placement path.
- Варианты: независимые refreshers; shared raw client; manager с generation-bound capabilities.
- Решение: `FinamTransportManager` — единственный owner Auth/ClientConn; consumers используют leases/facades, связанные с auth/transport generation.
- Причина: единое fencing, singleflight, circuit и make-before-break без обходов.
- Последствия/риски: все live call sites мигрируют атомарно в рамках T-41; offline unary consumers сохраняют узкую compile-compatible facade.
- Связи: `REQ-FUNC-009`—`REQ-FUNC-012`, `REQ-CONC-002`, `REQ-CONC-003`, `REQ-COMP-007`.

### ADR-004 — Retry ownership разделён по уровням

- Контекст: разные recovery outcomes требуют разных evidence и budgets.
- Варианты: общий generic retry; nested retries; отдельный owner на Local/Auth/Transport/Catch-up/Placement.
- Решение: provider владеет Local Stream, manager — Auth/Transport, T-50 — Catch-up; Placement в T-41 не retry-ится.
- Причина: исключаются retry multiplication и duplicate external effect.
- Последствия/риски: terminal error обязан дойти до соответствующего gate/readiness/recovery effect.
- Связи: `REQ-INV-001`, `REQ-INV-003`, `REQ-REC-001`—`REQ-REC-008`, `REQ-ERR-001`—`REQ-ERR-010`.

### ADR-005 — Композиционный TradingGate в нейтральном пакете

- Контекст: position, executor и monitoring должны обновлять независимые причины без import cycle и lost update.
- Варианты: bool readiness; gate в supervisor; нейтральный reason-set package.
- Решение: общий package `internal/trading_robot/tradinggate`; field/reason-level API, snapshots и directional checks.
- Причина: HTTP readiness не является trading authorization; разные owners не перезаписывают причины друг друга.
- Последствия/риски: `ExecutionRequest.Intent` обязателен; close требует account-scoped exposure evidence.
- Связи: `REQ-INV-004`, `REQ-FUNC-013`—`REQ-FUNC-017`, `REQ-CONC-007`, `REQ-CONC-008`.

### ADR-006 — Общий interval-based session checker

- Контекст: supervisor кэширует готовый bool и трактует конец интервала включительно.
- Варианты: исправить bool cache локально; общий immutable interval result.
- Решение: `internal/trading_robot/session` хранит intervals, `ActiveFrom`, `ValidUntil` и вычисляет `[start,end)` для переданного clock `now`.
- Причина: price idle, health и gate получают одинаковую временную семантику.
- Последствия/риски: существующий supervisor sessionizer заменяется, DI schedule adapter сохраняет proto boundary.
- Связи: `REQ-TIME-001`—`REQ-TIME-004`, `AC-TIME-001`—`AC-TIME-004`.

### ADR-007 — Bounded fan-out с разными overflow outcomes

- Контекст: медленный consumer не должен блокировать общий Recv, но account facts нельзя молча терять.
- Варианты: blocking dispatch; silent drop; bounded queues с domain-specific outcome.
- Решение: price coalesces только текущий interval; Order/Trade/Account overflow завершает subscription generation и инициирует один T-50 catch-up signal.
- Причина: isolation без скрытой потери safety-critical facts.
- Последствия/риски: queue workers/metrics принадлежат subscription owner и очищаются terminal lifecycle.
- Связи: `REQ-FUNC-018`, `REQ-FUNC-019`, `REQ-NFR-002`—`REQ-NFR-006`.

### ADR-008 — RobotProcess является единым runtime lifecycle owner

- Контекст: частичная сборка/закрытие оставляет риск goroutine и channel leaks.
- Варианты: Close каждого consumer отдельно; registry без порядка; единый bounded owner.
- Решение: `RobotProcess.Close(ctx)` закрывает admission, отменяет producers, drain-ит bounded queues, закрывает manager leases/resources и агрегирует terminal errors.
- Причина: deterministic rollback/startup/shutdown и один deadline owner.
- Последствия/риски: close timeout оставляет runtime terminal/draining и admission closed; T-48 deadline semantics не присваиваются.
- Связи: `REQ-FUNC-020`, `REQ-ERR-010`, `REQ-NFR-001`, `REQ-NFR-007`.

### ADR-009 — Account identity поставляет ранняя часть T-63

- Контекст: baseline positions не имеют persisted account identity, а нормативный schema/backfill/integrity/store contract уже принадлежит T-63.
- Варианты: dependency на T-63; перенос migration в T-41; single-account DB fallback.
- Решение: account-scoped inventory effects T-41 имеют predecessor dependency на завершённую schema/store/query часть T-63; migration/backfill и базовый account-filtered lookup остаются T-63.
- Причина: один владелец schema/store semantics, отсутствие cross-account fallback и конфликтующих migrations.
- Последствия/риски: transport/fork work T-41 может выполняться независимо, но inventory/gate/readiness/alert/close-authorization work и финальная приёмка ждут prerequisite evidence T-63.
- Связи: `REQ-COMP-010`, `AC-HAPPY-008`, `AC-COMP-010`, `DEC-009`.

## 4. Реестр ограничений

| ID | Краткое ограничение | REQ | AC | Источник/причина |
|---|---|---|---|---|
| CON-ARCH-001 | Selective nested module со стабильным path | REQ-COMP-001—006 | AC-COMP-001—006 | ADR-001 |
| CON-ARCH-002 | One-attempt managed stream API | REQ-FUNC-001—002, REQ-STATE-001—004 | AC-HAPPY-001, AC-STATE-001—005 | ADR-002 |
| CON-ARCH-003 | Manager-backed facades, raw client не выходит | REQ-FUNC-009—012, REQ-COMP-007 | AC-HAPPY-004—005, AC-COMP-007 | ADR-003 |
| CON-OWN-001 | Manager — единственный auth/transport owner | REQ-INV-001—002 | AC-CONC-002—003, AC-CONC-009 | ADR-003/004 |
| CON-OWN-002 | Provider — владелец local stream recovery | REQ-FUNC-003—008 | AC-REC-001—002, AC-ERR-010 | ADR-004 |
| CON-OWN-003 | T-50 — единственный catch-up owner | REQ-REC-004—005 | AC-REC-004, AC-REC-009—010 | ADR-004 |
| CON-OWN-004 | TradingGate/health причины обновляются владельцами полей | REQ-FUNC-013—016 | AC-HAPPY-006—007, AC-CONC-007—010 | ADR-005 |
| CON-OWN-005 | RobotProcess — startup/shutdown owner | REQ-FUNC-020 | AC-HAPPY-009—010 | ADR-008 |
| CON-OWN-006 | Generation publisher подаёт identity до stream admission и catch-up trigger | REQ-REC-010, REQ-INV-002 | AC-REC-011 | T-50 integration contract |
| CON-DATA-001 | Immutable generation identity | REQ-DATA-001 | AC-DATA-001 | Fencing |
| CON-DATA-002 | Price merge/dedupe/quarantine | REQ-DATA-002 | AC-DATA-002 | Gap-fill |
| CON-DATA-003 | Source-specific account apply result | REQ-DATA-003—005 | AC-DATA-003—006 | T-50 boundary |
| CON-DATA-004 | Account-scoped persisted inventory потребляет T-63 | REQ-INV-006, REQ-FUNC-017, REQ-COMP-010 | AC-HAPPY-008, AC-COMP-010 | ADR-009 |
| CON-CONC-001 | Atomic same-key subscription creation | REQ-CONC-001 | AC-CONC-001 | Single owner |
| CON-CONC-002 | Singleflight auth/catch-up и serialized replacement | REQ-CONC-002—005 | AC-CONC-002—005 | ADR-003/004 |
| CON-CONC-003 | Generation fencing и activation barrier | REQ-CONC-004, REQ-CONC-006 | AC-CONC-004, AC-CONC-006, AC-CONC-009 | ADR-002/003 |
| CON-CONC-004 | Per-consumer/account isolation | REQ-CONC-008 | AC-CONC-008 | ADR-007 |
| CON-CONC-005 | Field-level atomic health/gate mutation | REQ-CONC-007 | AC-CONC-007 | ADR-005 |
| CON-LIFE-001 | Managed stream state/order/Close contract | REQ-STATE-001—004 | AC-STATE-001—005 | ADR-002 |
| CON-LIFE-002 | Lease-bound make-before-break replacement | REQ-FUNC-011—012, REQ-REC-008 | AC-HAPPY-005, AC-REC-008 | ADR-003 |
| CON-LIFE-003 | Bounded startup rollback/shutdown | REQ-FUNC-020, REQ-NFR-007 | AC-HAPPY-009—010, AC-NFR-007 | ADR-008 |
| CON-LIFE-004 | Account streams живут вне торговой сессии | REQ-COMP-009 | AC-COMP-009 | D1 |
| CON-ERR-001 | Typed error/outcome classification | REQ-ERR-001—006 | AC-ERR-001—006 | ADR-002/004 |
| CON-ERR-002 | Placement — ровно один RPC, без retry | REQ-INV-003, REQ-DATA-006 | AC-DATA-007, AC-ERR-011 | Safety |
| CON-ERR-003 | Auth bounded singleflight/backoff | REQ-ERR-001, REQ-ERR-007 | AC-ERR-001, AC-ERR-007, AC-ERR-013 | ADR-003/004 |
| CON-ERR-004 | Local recovery до transport escalation | REQ-ERR-002, REQ-ERR-006 | AC-ERR-002, AC-ERR-006 | ADR-004 |
| CON-ERR-005 | Consumer stall/overflow отделён от transport | REQ-ERR-008, REQ-FUNC-019 | AC-ERR-008, AC-NFR-003 | ADR-007 |
| CON-ERR-006 | Close timeout возвращает aggregate terminal outcome | REQ-ERR-010 | AC-ERR-012 | ADR-008 |
| CON-CONF-001 | Typed раздельные recovery policies | REQ-CONF-001—004 | AC-CONF-001—003 | Config boundary |
| CON-CONF-002 | Bounded queue/staleness config | REQ-CONF-006—007 | AC-CONF-005—006 | ADR-007 |
| CON-CONF-003 | Full reconnect production default false | REQ-CONF-005, REQ-REC-007 | AC-CONF-004, AC-REC-005 | D2/T-69 |
| CON-TIME-001 | Injected clock и `[start,end)` intervals | REQ-TIME-001—004 | AC-TIME-001—004 | ADR-006 |
| CON-TIME-002 | Bounded gap-fill/horizon/quarantine | REQ-TIME-005 | AC-TIME-005 | Price recovery |
| CON-OBS-001 | Incident transition logging/redaction | REQ-OBS-001—002 | AC-OBS-001—002, AC-OBS-009 | Observability skill |
| CON-OBS-002 | Recovery/generation one-hot metrics lifecycle | REQ-OBS-003—004, REQ-OBS-008 | AC-OBS-003—004, AC-OBS-008 | Metrics lifecycle |
| CON-OBS-003 | Received/delivered/queue metrics | REQ-OBS-005 | AC-OBS-005 | Price diagnosis |
| CON-OBS-004 | Readiness/gate degrade/re-arm | REQ-OBS-006 | AC-OBS-006 | Evidence ownership |
| CON-OBS-005 | Critical stale exposure signal account-scoped | REQ-OBS-007, REQ-COMP-010 | AC-HAPPY-008, AC-OBS-007 | ADR-009 |
| CON-COMP-001 | Selective surface и module identity | REQ-COMP-001—003 | AC-COMP-001—003 | ADR-001 |
| CON-COMP-002 | Provenance, autonomy, independent build | REQ-COMP-004—006 | AC-COMP-004—006 | ADR-001 |
| CON-COMP-003 | Все live consumers проходят manager | REQ-COMP-007 | AC-COMP-007 | ADR-003 |
| CON-COMP-004 | T-48/T-50/T-69 ownership сохранён | REQ-COMP-008 | AC-COMP-008 | Scope |
| CON-COMP-005 | Inventory effects имеют predecessor T-63 без competing store scope | REQ-COMP-010 | AC-HAPPY-008, AC-COMP-010 | ADR-009 |
| CON-SEC-001 | Credentials и payload validation остаются внутри boundary | REQ-SEC-001, REQ-SEC-003—004 | AC-SEC-001, AC-SEC-003—004 | Trust boundary |
| CON-SEC-002 | Account capability fail-closed | REQ-SEC-002, REQ-INV-006, REQ-COMP-010 | AC-HAPPY-008, AC-SEC-002, AC-SEC-004 | ADR-009 |
| CON-PERF-001 | Bounded lifecycle, queues, retries и cleanup | REQ-INV-007, REQ-NFR-001—003, REQ-NFR-005—007 | AC-NFR-001—003, AC-NFR-005—007 | ADR-007/008 |
| CON-PERF-002 | Recv/hot path и scopes изолированы | REQ-NFR-004, REQ-CONC-008 | AC-NFR-004, AC-CONC-008 | ADR-007 |
| CON-TEST-001 | Nested/root contract verification раздельны | REQ-COMP-006 | AC-COMP-006 | ADR-001 |
| CON-TEST-002 | Deterministic fake clock/barrier/client/store seams | REQ-INV-002, REQ-INV-007 | AC-CONC-001—010, AC-TIME-001—005 | Testing skill |
| CON-TEST-003 | Inventory component test потребляет завершённый T-63 store contract | REQ-FUNC-017, REQ-SEC-002, REQ-COMP-010 | AC-HAPPY-008, AC-SEC-002, AC-COMP-010 | ADR-009 |
| CON-DOC-001 | Operator recovery runbook | REQ-DOC-001 | AC-DOC-001 | Operations |
| CON-DOC-002 | Fork maintenance/provenance docs | REQ-DOC-002 | AC-DOC-002 | ADR-001 |
| CON-DOC-003 | Skill-builder update — completion gate | REQ-DOC-003—004 | AC-DOC-003—004 | AGENTS/task-flow |
| CON-SCOPE-001 | Не переносить неиспользуемые streams | REQ-COMP-002 | AC-COMP-002 | User decision |
| CON-SCOPE-002 | Не реализовывать T-48/T-50/T-69 business scope | REQ-COMP-008 | AC-COMP-008 | Neighbor ownership |
| CON-SCOPE-003 | Не публиковать fork и не удалять local replace | REQ-COMP-001, REQ-COMP-005 | AC-COMP-001, AC-COMP-005 | Отдельный будущий шаг |

## 5. Components, ownership и dependencies

### CON-ARCH-001 — Selective fork boundary

ОБЯЗАН: nested module иметь собственные `go.mod`, `go.sum`, license, provenance/allowlist и contract tests;
root подключает его по стабильному module path через local `replace`.
НЕ ДОЛЖЕН: module импортировать packages микросервиса либо включать Quote/OrderBook/OrderTrade/examples без
нового фактического consumer.
Причина: автономный перенос и ограниченная цена сопровождения.
Связи: `REQ-COMP-001`—`REQ-COMP-006`, `ADR-001`.

### CON-ARCH-002 — Managed stream contract

ОБЯЗАН: каждый Bar/Order/Trade/Account managed stream публиковать immutable event с payload, `ReceivedAt`,
account и тремя generations, а затем ровно один typed terminal outcome.
НЕ ДОЛЖЕН: fork самостоятельно retry-ить Subscribe/Recv либо применять application health/gate policy.
Причина: one-attempt primitive и единый retry owner.
Связи: `REQ-FUNC-001`, `REQ-FUNC-002`, `REQ-DATA-001`, `ADR-002`.

### CON-ARCH-003 — Manager-backed consumer interfaces

ОБЯЗАН: `internal/finam/transport` предоставлять узкие unary/stream/placement facades и generation-bound
leases; DI передаёт consumers только их.
НЕ ДОЛЖЕН: `*finam.Client`, generated service client, JWT или mutable connection выходить в live graph.
Причина: исключить обход fencing/replacement.
Связи: `REQ-FUNC-012`, `REQ-COMP-003`, `REQ-COMP-007`, `ADR-003`.

### CON-OWN-001 — Auth/transport ownership

ОБЯЗАН: один `FinamTransportManager` владеть auth refresh, ClientConn generation, replacement serialization,
correlation window и circuit state process-wide.
НЕ ДОЛЖЕН: adapter/provider создавать собственный client/refresher/full reconnect.
Причина: singleflight и отсутствие competing owners.
Связи: `REQ-INV-001`, `REQ-CONC-002`, `REQ-CONC-003`, `ADR-003`.

### CON-OWN-002 — Local stream ownership

ОБЯЗАН: price/order/trade/account provider владеть только recovery своей subscription generation и
эскалировать manager-у correlation evidence после local budget.
НЕ ДОЛЖЕН: provider заменять process transport или сбрасывать чужие budgets.
Причина: recovery level isolation.
Связи: `REQ-REC-001`, `REQ-REC-002`, `REQ-ERR-002`, `ADR-004`.

### CON-OWN-003 — Catch-up ownership

ОБЯЗАН: T-41 передавать account generation/loss/overflow evidence единственному T-50 coordinator и ждать
его typed apply result для re-arm.
НЕ ДОЛЖЕН: T-41 реализовывать второй Order/Trade catch-up loop, вызывать unary `AccountService.GetAccount`
как catch-up source или объявлять unary probe business freshness. Account freshness подтверждается только
live frame и apply ack canonical reducer.
Причина: сохранение T-50 ownership.
Связи: `REQ-REC-004`—`REQ-REC-006`, `REQ-COMP-008`, `ADR-004`.

### CON-OWN-004 — Gate/health field ownership

ОБЯЗАН: каждый owner изменять только принадлежащий reason key через атомарный field-level setter;
`SetSupervisorAlive` сохраняется для совместимости.
НЕ ДОЛЖЕН: owner заменять whole snapshot и стирать независимые причины.
Причина: lost-update prevention.
Связи: `REQ-FUNC-016`, `REQ-CONC-007`, `ADR-005`.

### CON-OWN-005 — Runtime lifecycle ownership

ОБЯЗАН: `RobotProcess` регистрировать созданные ресурсы сразу и выполнять reverse-order rollback/Close(ctx).
НЕ ДОЛЖЕН: partial startup оставлять goroutine, lease, queue worker или metric series.
Причина: единый bounded lifecycle.
Связи: `REQ-FUNC-020`, `AC-HAPPY-009`, `AC-HAPPY-010`, `ADR-008`.

### CON-OWN-006 — Generation publication и T-50 trigger

ОБЯЗАН: один runtime owner координировать публикацию полной auth/transport/subscription identity; handle
фиксирует snapshot до доставки кадров; stream cutover/потеря инициирует только T-50 coordinator.
НЕ ДОЛЖЕН: Account adapter, reducer или Runner самостоятельно генерировать generation, пропускать default
identity как current либо запускать параллельный catch-up.
Причина: единое fencing и предсказуемый порядок readiness effects.
Связи: `REQ-REC-010`, `REQ-INV-001/002`, `AC-REC-011`, `CON-OWN-001/003`.

## 6. Data, store и migrations

### CON-DATA-001 — Immutable identity

ОБЯЗАН: event/outcome/lease/catch-up result копировать account/auth/transport/subscription generations при
создании и не читать их позднее из mutable manager state.
НЕ ДОЛЖЕН: late object старого generation менять business state, freshness, readiness или запускать RPC.
Причина: hard fencing.
Связи: `REQ-INV-002`, `REQ-DATA-001`, `AC-CONC-009`.

### CON-DATA-002 — Price merge identity

ОБЯЗАН: merge использовать symbol/timeframe/interval identity, применять history/live duplicate один раз,
карантинить новое live generation до gap-fill и активировать его одним barrier.
НЕ ДОЛЖЕН: replay/invalid payload улучшать freshness.
Причина: monotonic recovery.
Связи: `REQ-DATA-002`, `REQ-FUNC-004`—`REQ-FUNC-008`, `AC-DATA-002`.

### CON-DATA-003 — Account apply result boundary

ОБЯЗАН: T-50 result перечислять Order/Trade per-source read/apply success и generations; re-arm catch-up
допустим только после полного актуального result. Account freshness требует отдельного live frame apply ack.
НЕ ДОЛЖЕН: partial catch-up либо unary Account response маскироваться как live Account freshness.
Причина: разделение transport/data evidence.
Связи: `REQ-DATA-003`—`REQ-DATA-005`, `AC-DATA-003`—`AC-DATA-006`.

### CON-DATA-004 — Account-scoped held inventory

ОБЯЗАН: critical exposure inventory читать held positions по явному `account_id` из schema/store contract и
проверять принадлежность position/robot активному capability.
НЕ ДОЛЖЕН: глобальный `FINAM_ACCOUNT_ID`, robot-only lookup либо предположение «один account на DB»
приписывать legacy position текущему account.
Причина: иначе возможны cross-account gate/alert/close effects.
Связи: `REQ-INV-006`, `REQ-FUNC-017`, `REQ-SEC-002`, `REQ-COMP-010`, `AC-HAPPY-008`, `ADR-009`.

Миграции T-41: N/A. Schema/backfill/index/FK и базовый account-filtered held-position lookup остаются
целиком в T-63; T-41 начинает inventory effects только после evidence завершённого prerequisite contract.

## 7. Concurrency, ordering и external I/O

### CON-CONC-001 — Atomic stream creation

ОБЯЗАН: manager/provider резервировать один owner для `(stream kind, account, symbol/timeframe)` до Subscribe;
concurrent Start присоединяется либо получает существующий handle.
НЕ ДОЛЖЕН: network `Subscribe` выполняться под shared map mutex.
Причина: один stream без глобальной сериализации I/O.
Связи: `REQ-CONC-001`, `AC-CONC-001`.

### CON-CONC-002 — Singleflight и serialization

ОБЯЗАН: auth singleflight иметь process scope, catch-up singleflight — `(account,generation)`, transport
replacement — один serialized owner; ожидания прерываются context.
НЕ ДОЛЖЕН: независимый account/consumer блокироваться чужим handler/store I/O.
Причина: storm prevention и scope isolation.
Связи: `REQ-CONC-002`—`REQ-CONC-005`, `REQ-CONC-008`.

### CON-CONC-003 — Fencing и activation ordering

ОБЯЗАН: различать publication/fencing, допуск dispatch и re-arm readiness. Сначала создать/quarantine
N+1, закрыть open admission, fence N на source effect boundary и опубликовать актуальную identity;
после Order/Trade catch-up разрешить merge/dispatch N+1 при закрытом open-gate. Только затем отдельный
live Account apply ack позволяет снять соответствующий reason. Нельзя ждать этого ack до допуска
кадра в reducer. Cancel/drain N не подменяет fencing и имеет свой bound; timer/callback сверяет identity.
Old Order/Trade source сериализуется с cutover на границе business effects: post-check coordinator
сам по себе недостаточен (RECON-REQ-006). Отзыв новых apply и ожидание уже допущенных apply — разные
действия. Полный effect scope включает SQL commit, in-memory apply, metrics и gate updates владельца,
а не только вход в метод. При неизвестном исходе/timeout drain current N+1 не публикуется как успешно
активированный; degraded сохраняется. Не держать общий manager/map mutex во время ожидания или I/O;
граница account-local, сетевое чтение не выполняется внутри DB transaction.

Если catch-up incomplete/error, quarantine и gate не снимаются по истечению времени. У операции конечный
budget, при исчерпании — terminal/degraded outcome. Новый режим «dispatch до complete для исцеления
catch-up» не включён: он потребовал бы отдельно согласованного source-ordering контракта.
НЕ ДОЛЖЕН: старый timer/outcome/lease воздействовать после cutover.
Причина: ровно один active business source.
Связи: `REQ-INV-008`, `REQ-CONC-004`, `REQ-CONC-006`, `AC-CONC-006`, `AC-CONC-009`.

### CON-CONC-004 — Delivery isolation

ОБЯЗАН: Recv выполнять только bounded enqueue; worker/queue scoped per consumer либо account stream owner.
НЕ ДОЛЖЕН: handler, gap-fill, catch-up или store I/O выполняться под manager/provider shared lock.
Причина: hot-path progress.
Связи: `REQ-FUNC-018`, `REQ-CONC-008`, `REQ-NFR-004`.

### CON-CONC-005 — Atomic reason mutation

ОБЯЗАН: health/gate registry сериализовать изменение одного reason/field и выдавать immutable snapshot.
НЕ ДОЛЖЕН: read-modify-write whole struct терять concurrent update другого owner.
Причина: независимые причины обязаны сохраняться.
Связи: `REQ-CONC-007`, `AC-CONC-007`.

## 8. Lifecycle, DI и background work

### CON-LIFE-001 — Managed stream lifecycle

ОБЯЗАН: transition table ограничить states `NEW/RUNNING/TERMINAL/DRAINING/CLOSED`; Start идемпотентен только
в допустимых states, Close идемпотентен и сохраняет единственный terminal outcome/channel order.
НЕ ДОЛЖЕН: Close повторно закрывать channel либо запускать broker RPC.
Причина: race-safe stream primitive.
Связи: `REQ-STATE-001`—`REQ-STATE-004`, `AC-STATE-001`—`AC-STATE-005`.

### CON-LIFE-002 — Transport leases

ОБЯЗАН: каждый facade call/stream attempt держать lease конкретного transport generation; старый connection
закрывается только после cutover и bounded drain leases.
НЕ ДОЛЖЕН: replacement повторять in-flight `PlaceOrder`.
Причина: safe make-before-break.
Связи: `REQ-FUNC-011`, `REQ-FUNC-012`, `REQ-REC-008`, `AC-REC-008`.

### CON-LIFE-003 — Startup/shutdown

ОБЯЗАН: startup валидировать config/credentials до side effects; rollback и shutdown используют caller
deadline, закрывают admission до producers и возвращают aggregate error.
НЕ ДОЛЖЕН: ожидать goroutine/consumer под shared lock.
Причина: bounded lifecycle без self-deadlock.
Связи: `REQ-FUNC-020`, `REQ-ERR-010`, `REQ-NFR-007`, `ADR-008`.

### CON-LIFE-004 — Off-session account streams

ОБЯЗАН: Order/Trade/Account streams оставаться активными вне основной торговой сессии; terminal/auth recovery
продолжаются.
НЕ ДОЛЖЕН: отсутствие account events запускать reconnect.
Причина: late fills/state и решение D1.
Связи: `REQ-FUNC-010`, `REQ-COMP-009`, `AC-EDGE-003`, `AC-COMP-009`.

## 9. Error propagation, retry и recovery

### CON-ERR-001 — Typed classification

ОБЯЗАН: terminal outcome сохранять source, gRPC/context class, generations, owner deadline и cancellation
cause; caller переводит его в local recovery, auth, transport, configuration либо normal shutdown effect.
НЕ ДОЛЖЕН: critical outcome завершаться только логом.
Причина: end-to-end escalation.
Связи: `REQ-ERR-001`—`REQ-ERR-006`, `AC-ERR-001`—`AC-ERR-006`.

### CON-ERR-002 — Placement safety

ОБЯЗАН: `PlaceOrder` выполнить ровно один RPC на attempt и вернуть typed known-failed/unknown outcome;
`ExecutionRequest` несёт `Intent` и проходит две directional gate checks.
НЕ ДОЛЖЕН: `RetryUnauthenticated`, `PlaceRetry` либо caller автоматически повторять начатый RPC.
Причина: duplicate order risk и T-69 crash boundary.
Связи: `REQ-INV-003`, `REQ-FUNC-013`—`REQ-FUNC-015`, `REQ-DATA-006`, `AC-ERR-011`.

### CON-ERR-003 — Auth recovery

ОБЯЗАН: manager выполнять один capped backoff+jitter Auth loop, присоединять concurrent failures и re-arm
только после new auth generation, affected streams и required catch-up ack.
НЕ ДОЛЖЕН: повторный `Unauthenticated` текущего auth generation создавать refresh loop либо возвращать старый JWT.
Причина: bounded auth recovery.
Связи: `REQ-FUNC-009`, `REQ-REC-003`, `REQ-ERR-001`, `REQ-ERR-007`.

### CON-ERR-004 — Local/transport escalation

ОБЯЗАН: transient stream error сначала исчерпать только local budget; manager коррелирует исчерпания разных
streams и при разрешённой policy открывает transport circuit/replacement.
НЕ ДОЛЖЕН: один consumer stall или одна local ошибка немедленно заменять transport.
Причина: bounded escalation без storm.
Связи: `REQ-ERR-002`, `REQ-ERR-006`, `REQ-STATE-005`, `REQ-STATE-006`.

### CON-ERR-005 — Consumer pressure

ОБЯЗАН: price pressure дать bounded stall/coalesce outcome; account pressure завершить generation и передать
loss evidence T-50.
НЕ ДОЛЖЕН: pressure классифицироваться как auth/transport failure либо молча терять account event.
Причина: ADR-007.
Связи: `REQ-FUNC-018`, `REQ-FUNC-019`, `REQ-ERR-008`, `REQ-NFR-002`, `REQ-NFR-003`.

### CON-ERR-006 — Close timeout

ОБЯЗАН: timeout оставить owner в terminal/draining, admission closed, вернуть aggregate observable outcome.
НЕ ДОЛЖЕН: timeout провоцировать повторный channel close или broker call.
Причина: shutdown safety.
Связи: `REQ-ERR-010`, `AC-ERR-012`.

## 10. Configuration и time

### CON-CONF-001 — Recovery policies

ОБЯЗАН: typed config раздельно задавать Local/Auth/Transport `max_attempts`, total deadline, operation timeout,
initial/cap backoff, jitter/stability; Transport также correlation window/cooldown.
НЕ ДОЛЖЕН: zero/negative давать implicit infinity; invalid config отклоняется до live startup.
Причина: bounded recovery.
Связи: `REQ-CONF-001`—`REQ-CONF-004`, `AC-CONF-001`—`AC-CONF-003`.

### CON-CONF-002 — Queue и staleness config

ОБЯЗАН: config валидировать capacity/high-watermark/enqueue/callback timeout и согласовать `IdleTimeout` с
health threshold одним source/validation.
НЕ ДОЛЖЕН: отсутствующее поле создавать unbounded queue/wait.
Причина: deterministic capacity и health.
Связи: `REQ-CONF-006`, `REQ-CONF-007`, `AC-CONF-005`, `AC-CONF-006`.

### CON-CONF-003 — Full reconnect rollout guard

ОБЯЗАН: код реализовать/test-ировать full reconnect, но default и production config оставить
`FullReconnectEnabled=false` до T-69; при необходимости replacement admission остаётся закрытым/degraded.
НЕ ДОЛЖЕН: transport success сам включать production flag.
Причина: решение D2 и unknown placement boundary.
Связи: `REQ-CONF-005`, `REQ-REC-007`, `AC-CONF-004`, `AC-REC-005`.

### CON-TIME-001 — Clock/session contract

ОБЯЗАН: общий checker использовать injected clock, immutable intervals `[start,end)`, `ActiveFrom` и
`ValidUntil`; после valid boundary пересчитывать schedule. Ошибка schedule переводит price idle policy в
fail-safe «сессия открыта», устанавливает отдельную degradation reason и использует один bounded recovery.
НЕ ДОЛЖЕН: кэшировать bool независимо от requested `now`.
Причина: единая boundary semantics.
Связи: `REQ-TIME-001`, `REQ-TIME-002`, `REQ-TIME-003`, `REQ-TIME-004`, `REQ-ERR-009`, `ADR-006`.

### CON-TIME-002 — Idle и gap-fill bounds

ОБЯЗАН: idle срабатывать при `age >= IdleTimeout`, где base=max(ActiveFrom, subscription start, valid receive);
gap-fill имеет deadline/page/horizon/quarantine bounds.
НЕ ДОЛЖЕН: закрытая сессия старить stream либо bootstrap грузить unlimited history.
Причина: отсутствие false reconnect и unbounded recovery.
Связи: `REQ-FUNC-003`, `REQ-TIME-001`, `REQ-TIME-004`, `REQ-TIME-005`.

## 11. Observability

### CON-OBS-001 — Recovery logs

ОБЯЗАН: incident owner эмитить один WARN start, DEBUG attempts, один INFO recovered или ERROR terminal,
с bounded scope/account/symbol/code/generations/attempt/duration/outcome.
НЕ ДОЛЖЕН: логировать JWT/API key/error payload с secret либо дублировать одну ошибку слоями.
Причина: диагностичность без leakage/noise.
Связи: `REQ-OBS-001`, `REQ-OBS-002`, `AC-OBS-001`, `AC-OBS-002`, `AC-OBS-009`.

### CON-OBS-002 — Recovery metrics lifecycle

ОБЯЗАН: owner обновлять one-hot `healthy|degraded|recovering|exhausted`, attempts и current generations;
обнулять previous state и удалять series при owner removal.
НЕ ДОЛЖЕН: labels содержать incident/request/order/run ID или error text; `account` первый dynamic label в account-scoped метриках; process-level исключение — REQ-OBS-008.
Причина: bounded cardinality и корректный lifecycle.
Связи: `REQ-OBS-003`, `REQ-OBS-004`, `REQ-OBS-008`.

### CON-OBS-003 — Price delivery diagnostics

ОБЯЗАН: production path раздельно обновлять last received, per-consumer last delivered, queue depth/age,
handler duration и idle count.
НЕ ДОЛЖЕН: delivery lag менять transport freshness.
Причина: различать half-open transport и slow consumer.
Связи: `REQ-FUNC-006`, `REQ-OBS-005`, `AC-HAPPY-002`, `AC-OBS-005`.

### CON-OBS-004 — Readiness/gate lifecycle

ОБЯЗАН: recovery/exhaustion и stale held exposure устанавливать собственные reasons; re-arm только по
актуальному generation/freshness/catch-up ack.
НЕ ДОЛЖЕН: unary probe, stream Start или HTTP readiness сами разрешать open placement.
Причина: evidence-based recovery.
Связи: `REQ-INV-004`, `REQ-OBS-006`, `AC-OBS-006`.

### CON-OBS-005 — Critical exposure signal

ОБЯЗАН: signal получать account-scoped persisted+in-memory held inventory и публиковать bounded account,
robot, symbol, position и age; T-48 overdue остаётся отдельным signal.
НЕ ДОЛЖЕН: использовать position другого/неустановленного account.
Причина: cross-account safety.
Связи: `REQ-FUNC-017`, `REQ-OBS-007`, `REQ-COMP-010`, `AC-HAPPY-008`, `AC-OBS-007`, `ADR-009`.

## 12. Compatibility, rollout и rollback

### CON-COMP-001 — Module/API compatibility

ОБЯЗАН: local module сохранить module/package identity и реально используемые constructors/options/unary/types;
legacy API допустим только как migration/offline boundary.
НЕ ДОЛЖЕН: финальный live graph использовать legacy raw constructors.
Причина: compile-compatible перенос без вечного dual path.
Связи: `REQ-COMP-001`—`REQ-COMP-003`, `ADR-001`.

### CON-COMP-002 — Provenance/autonomy

ОБЯЗАН: fork включать MIT license, upstream URL/base release, last checked, allowlist и fork changelog;
root/nested build and tests независимы.
НЕ ДОЛЖЕН: selective sync расширять surface без consumer evidence.
Причина: дешёвое сопровождение.
Связи: `REQ-COMP-004`—`REQ-COMP-006`, `ADR-001`.

### CON-COMP-003 — Live graph migration

ОБЯЗАН: price, Order/Trade/Account, placement, auth refresh, DI/runtime перейти на manager facades в одной
current revision.
НЕ ДОЛЖЕН: остаться второй live client/refresher/reconnect owner.
Причина: manager boundary иначе не доказана.
Связи: `REQ-COMP-007`, `AC-COMP-007`.

### CON-COMP-004 — Neighbor contracts

ОБЯЗАН: T-41 предоставлять generations/loss evidence/hooks T-48/T-50/T-69.
НЕ ДОЛЖЕН: реализовывать close deadline, net consistency/catch-up business merge или durable placement outcome.
Причина: ownership соседних задач.
Связи: `REQ-COMP-008`, `AC-COMP-008`.

### CON-COMP-005 — T-63 prerequisite boundary

ОБЯЗАН: dependency graph ставить завершённую schema/store/query часть T-63 predecessor-ом только для
account-scoped inventory, critical stale exposure и производных gate/readiness/alert/close-authorization
effects T-41; consumed revision/evidence фиксируются до начала этих изменений и их приёмки.
НЕ ДОЛЖЕН: остальной transport/fork scope ждать полного T-63, а T-41 — содержать competing migration,
backfill, базовый account-filtered query, robot-only/global-account fallback или single-account DB assumption.
Причина: один schema/store owner при минимальной delivery coupling.
Связи: `REQ-COMP-010`, `AC-HAPPY-008`, `AC-COMP-010`, `ADR-009`.

Rollout: nested module verification → root compile migration без raw live clients → production deploy с
`FullReconnectEnabled=false`. Rollback runtime возможен только совместимым code rollback; local module files
и config defaults не меняют schema. Inventory-dependent work начинается после отдельного T-63 prerequisite
checkpoint/evidence; rollback schema и compatibility остаются contract T-63.

## 13. Security, trust boundaries и account isolation

### CON-SEC-001 — Credentials и broker payload

ОБЯЗАН: API key/JWT оставаться внутри manager/auth boundary; broker payload валидируется до freshness/apply/gate;
missing/invalid credentials fail closed до side effects.
НЕ ДОЛЖЕН: client view/event/error/log/metric раскрывать secret либо улучшать health по invalid payload.
Причина: trust boundary.
Связи: `REQ-SEC-001`, `REQ-SEC-003`, `REQ-SEC-004`.

### CON-SEC-002 — Account capability

ОБЯЗАН: stream/unary/catch-up/placement и inventory принимать явную account identity capability и проверять
environment/account до broker/store effect.
НЕ ДОЛЖЕН: implicit global account подменять ownership persisted fact.
Причина: fail-closed account isolation.
Связи: `REQ-INV-006`, `REQ-SEC-002`, `REQ-COMP-010`, `AC-HAPPY-008`, `AC-SEC-002`, `ADR-009`.

## 14. Performance, backpressure и resources

### CON-PERF-001 — Bounds и cleanup

ОБЯЗАН: retry, queue, quarantine, map, timer, goroutine, drain и shutdown иметь config/lifecycle bound; owner
очищает resources и metric series terminally.
НЕ ДОЛЖЕН: repeated recovery накапливать завершённые incidents/generations/workers.
Причина: bounded failure mode.
Связи: `REQ-INV-007`, `REQ-NFR-001`—`REQ-NFR-003`, `REQ-NFR-005`—`REQ-NFR-007`.

### CON-PERF-002 — Scope isolation

ОБЯЗАН: workers/queues/locks быть минимально scoped по manager, account, stream key и consumer.
НЕ ДОЛЖЕН: slow consumer/account/symbol глобально сериализовать независимые Recv/delivery/recovery.
Причина: hot-path isolation.
Связи: `REQ-CONC-008`, `REQ-NFR-004`, `AC-CONC-008`, `AC-NFR-004`.

## 15. Test architecture

### CON-TEST-001 — Module boundaries

ОБЯЗАН: nested module отдельно проверять managed stream state/order/races и root — manager/provider/wiring;
оба набора запускаются без live Finam.
НЕ ДОЛЖЕН: root-only success считаться evidence nested module.
Причина: два `go.mod`.
Связи: `REQ-COMP-006`, `AC-COMP-006`.

### CON-TEST-002 — Deterministic seams

ОБЯЗАН: interfaces предоставлять fake Auth/Recv/client factory/clock/ticker/barrier/queue/catch-up/gate;
concurrency tests задают interleaving, `-race` только дополняет их.
НЕ ДОЛЖЕН: production код содержать test-mode behavior либо тест обращаться к live endpoint/credentials.
Причина: безопасные наблюдаемые oracles.
Связи: все `AC-CONC-*`, `AC-REC-*`, `AC-ERR-*`, `AC-TIME-*`, core testing skill.

### CON-TEST-003 — Inventory consumer seam

ОБЯЗАН: `AC-HAPPY-008`/`AC-SEC-002` потреблять завершённый T-63 account-scoped schema/store/query contract и
использовать только test DB через `internal/testdb.URL(t)` с `_test` suffix; `AC-COMP-010` статически
проверяет predecessor evidence и отсутствие competing scope.
НЕ ДОЛЖЕН: fixture приписывать account позиции только in-memory, подменять query process-global account или
запускаться на `shares_analyzer`.
Причина: иначе oracle не проверяет persistence isolation.
Связи: `REQ-FUNC-017`, `REQ-SEC-002`, `REQ-COMP-010`, `AC-HAPPY-008`, `AC-COMP-010`, `ADR-009`.

## 16. Документация и эксплуатация

### CON-DOC-001 — Operator contract

ОБЯЗАН: runbook различать local/auth/full recovery, terminal/configuration, consumer stall, silent hang,
`gap_unresolved`, production-off reconnect и operator action.
НЕ ДОЛЖЕН: обещать обнаружение silent account stream hang по молчанию.
Связи: `REQ-DOC-001`, `AC-DOC-001`.

### CON-DOC-002 — Fork maintenance contract

ОБЯЗАН: fork docs описывать supported surface, добавление метода только по consumer need, allowlist sync и
перенос в отдельный repository без import change.
НЕ ДОЛЖЕН: обещать полную upstream compatibility.
Связи: `REQ-DOC-002`, `AC-DOC-002`.

### CON-DOC-003 — Domain skill completion gate

ОБЯЗАН: после implementation checkpoint approval в отдельном skill-builder step обновить
`.claude/skills/domain/finam-grpc-client.md` по фактически подтверждённому contract и сверить смежные skills.
НЕ ДОЛЖЕН: T-41 получить COMPLETE со skill, называющим старый upstream runtime-реализацией.
Связи: `REQ-DOC-003`, `REQ-DOC-004`, `AC-DOC-003`, `AC-DOC-004`.

## 17. Change surface

| Путь | Действие | Ответственность изменения | Связи |
|---|---|---|---|
| `third_party/go-finam-grpc/go.mod` | создать | Автономный nested module | CON-ARCH-001 |
| `third_party/go-finam-grpc/go.sum` | создать | Nested dependencies | CON-ARCH-001 |
| `third_party/go-finam-grpc/LICENSE` | создать | MIT provenance | CON-COMP-002 |
| `third_party/go-finam-grpc/UPSTREAM.md` | создать | Base URL/tag/commit/last checked | CON-COMP-002 |
| `third_party/go-finam-grpc/UPSTREAM_FILES.md` | создать | Selective file/symbol allowlist | CON-COMP-002, CON-SCOPE-001 |
| `third_party/go-finam-grpc/CHANGELOG.fork.md` | создать | Local fixes history | CON-COMP-002 |
| `third_party/go-finam-grpc/{account,account_stream,asset,bar_stream,cast,client,errors,logger,marketdata,options,order,order_stream,token,trade_stream}.go` | создать | Перенос используемой upstream surface | CON-ARCH-001, CON-COMP-001 |
| `third_party/go-finam-grpc/managed_stream.go` | создать | Shared state/event/outcome primitive | CON-ARCH-002, CON-LIFE-001 |
| `third_party/go-finam-grpc/managed_stream_test.go` | создать | Contract/state/order/race tests | CON-TEST-001, CON-TEST-002 |
| `go.mod` | изменить | `require v0.0.0` и local replace, убрать старый runtime dependency | CON-ARCH-001 |
| `go.sum` | изменить | Root dependency graph | CON-ARCH-001 |
| `internal/finam/transport/manager.go` | создать | Auth/transport generations, leases, circuit | CON-OWN-001, CON-LIFE-002 |
| `internal/finam/transport/client_view.go` | создать | Узкие manager-backed unary/stream facades | CON-ARCH-003 |
| `internal/finam/transport/recovery.go` | создать | Classification/budgets/singleflight/escalation | CON-ERR-001, CON-ERR-003, CON-ERR-004 |
| `internal/finam/transport/errors.go` | создать | Typed terminal outcomes/errors | CON-ERR-001 |
| `internal/finam/transport/manager_test.go` | создать | Cutover/lease/fencing/singleflight/circuit tests | CON-TEST-002 |
| `internal/finam/client/services.go` | изменить | Unary facade compatibility без raw live ownership | CON-ARCH-003, CON-COMP-003 |
| `internal/finam/client/refresh.go` | изменить | Удалить competing refresher из live graph | CON-OWN-001, CON-COMP-003 |
| `internal/finam/client/refresh_test.go` | изменить | Зафиксировать migration boundary | CON-COMP-001 |
| `internal/price/provider/adapter.go` | изменить | Manager-backed Bar stream/unary history | CON-ARCH-003, CON-OWN-002 |
| `internal/price/provider/provider.go` | изменить | Subscriber lifecycle/metrics contract | CON-CONC-004, CON-OBS-003 |
| `internal/price/provider/realtime_provider.go` | изменить | Idle recovery, validation, generations, gap-fill, queues | CON-DATA-002, CON-TIME-002, CON-ERR-005 |
| `internal/price/provider/realtime_provider_test.go` | изменить | Idle/gap/replay/fencing/backpressure tests | CON-TEST-002 |
| `internal/price/provider/provider_test.go` | изменить | Fan-out/cleanup tests | CON-PERF-001, CON-PERF-002 |
| `internal/price/provider/latest_candles_provider_test.go` | изменить | Local module/facade contract | CON-COMP-003 |
| `internal/trading_robot/order_stream/real_order_streaming.go` | изменить | Managed Order stream adapter | CON-ARCH-003, CON-LIFE-004 |
| `internal/trading_robot/order_stream/real_trade_streaming.go` | изменить | Managed Trade stream adapter | CON-ARCH-003, CON-LIFE-004 |
| `internal/trading_robot/order_stream/real_order_streaming_test.go` | изменить | Terminal/overflow/fencing tests | CON-TEST-002 |
| `internal/trading_robot/order_stream/real_trade_streaming_test.go` | изменить | Terminal/overflow/fencing tests | CON-TEST-002 |
| `internal/trading_robot/order_stream/order_stream_provider.go` | изменить | Local recovery + T-50 loss signal | CON-OWN-002, CON-OWN-003 |
| `internal/trading_robot/order_stream/trade_stream_provider.go` | изменить | Local recovery + T-50 loss signal | CON-OWN-002, CON-OWN-003 |
| `internal/trading_robot/order_stream/order_stream_provider_test.go` | изменить | Retry/overflow/isolation tests | CON-ERR-004, CON-ERR-005 |
| `internal/trading_robot/order_stream/trade_stream_provider_test.go` | изменить | Retry/overflow/isolation tests | CON-ERR-004, CON-ERR-005 |
| `internal/account_stream/account_streaming.go` | изменить | Managed Account stream facade | CON-ARCH-003, CON-LIFE-004 |
| `internal/account_stream/account_stream_provider.go` | изменить | Local recovery/overflow/T-50 signal | CON-OWN-002, CON-OWN-003 |
| `internal/account_stream/account_stream_provider_test.go` | изменить | Terminal/overflow/off-session tests | CON-ERR-005, CON-LIFE-004 |
| `internal/events/types.go` | изменить | Execution intent/generation/loss event contracts | CON-DATA-001, CON-ERR-002 |
| `internal/trading_robot/tradinggate/gate.go` | создать | Compositional reason-set/directional gate | CON-OWN-004 |
| `internal/trading_robot/tradinggate/gate_test.go` | создать | Atomic reasons/directional boundary | CON-TEST-002 |
| `internal/trading_robot/session/checker.go` | создать | Interval result/cache/timezone boundary | CON-TIME-001 |
| `internal/trading_robot/session/checker_test.go` | создать | `[start,end)`, ValidUntil, failure tests | CON-TEST-002 |
| `internal/trading_robot/supervisor/health.go` | изменить | Использовать общий session checker, убрать bool cache | CON-TIME-001 |
| `internal/trading_robot/supervisor/health_test.go` | изменить | Boundary/cache/degradation tests | CON-TIME-001 |
| `internal/trading_robot/order_management/order_placer.go` | изменить | Один PlaceOrder без RetryUnauthenticated | CON-ERR-002 |
| `internal/trading_robot/order_management/order_placer_test.go` | создать | One-RPC/unknown outcome tests | CON-ERR-002, CON-TEST-002 |
| `internal/trading_robot/executor/executor.go` | изменить | Intent + dual gate; не скрывать placement error | CON-ERR-002, CON-OWN-004 |
| `internal/trading_robot/executor/executor_test.go` | изменить | Gate TOCTOU/intent/error tests | CON-TEST-002 |
| `internal/trading_robot/position/facade.go` | изменить | Удалить PlaceRetry, directional close evidence | CON-ERR-002, CON-DATA-004 |
| `internal/trading_robot/position/facade_test.go` | изменить | Close/open gate и no-retry tests | CON-TEST-002 |
| `internal/trading_robot/position/book.go` | изменить | Held exposure inventory/gate reasons | CON-DATA-004, CON-OBS-005 |
| `internal/trading_robot/position/book_test.go` | изменить | In-memory exposure behavior | CON-OBS-005 |
| `internal/store/position_store.go` | не трогать в T-41 | Account-scoped held query поставляет prerequisite T-63; T-41 только потребляет interface | CON-COMP-005, CON-DATA-004 |
| `internal/store/position_store_closing_test.go` | не трогать в T-41 | Schema/store isolation evidence принадлежит T-63 | CON-COMP-005, CON-TEST-003 |
| `internal/config/recovery.go` | изменить | Typed Local/Auth/Transport policies | CON-CONF-001, CON-CONF-003 |
| `internal/config/recovery_test.go` | изменить | Defaults/bounds/zero-negative validation | CON-CONF-001, CON-CONF-003 |
| `internal/config/health.go` | изменить | Idle/health consistency config | CON-CONF-002 |
| `internal/config/health_test.go` | изменить | Staleness validation | CON-CONF-002 |
| `config/robot/README.md` | изменить | Recovery/queue/full reconnect fields/operator defaults | CON-CONF-001—003, CON-DOC-001 |
| `internal/monitoring/health_registry.go` | изменить | Field/reason setters, preserve SetSupervisorAlive | CON-OWN-004, CON-CONC-005 |
| `internal/monitoring/health_registry_test.go` | изменить | Concurrent/lost-update/re-arm tests | CON-CONC-005, CON-OBS-004 |
| `internal/monitoring/metrics.go` | изменить | Register recovery/generation collectors | CON-OBS-002 |
| `internal/monitoring/metrics_test.go` | изменить | Schema/cardinality/lifecycle tests | CON-OBS-002 |
| `internal/monitoring/price_stream_metrics.go` | изменить | Received/delivered/queue/recovery writers | CON-OBS-002, CON-OBS-003 |
| `internal/monitoring/price_stream_metrics_test.go` | изменить | Metric lifecycle/cardinality | CON-OBS-002, CON-OBS-003 |
| `internal/monitoring/order_stream_metrics.go` | изменить | Recovery/generation/overflow writers | CON-OBS-002 |
| `internal/monitoring/order_stream_metrics_test.go` | изменить | Metric lifecycle/cardinality | CON-OBS-002 |
| `internal/monitoring/trade_stream_metrics.go` | изменить | Recovery/generation/overflow writers | CON-OBS-002 |
| `internal/monitoring/trade_stream_metrics_test.go` | создать | Metric lifecycle/cardinality | CON-OBS-002 |
| `internal/monitoring/account_stream_metrics.go` | изменить | Recovery/generation/overflow writers | CON-OBS-002 |
| `internal/monitoring/account_stream_metrics_test.go` | изменить | Metric lifecycle/cardinality | CON-OBS-002 |
| `internal/di/container.go` | изменить | Создать/хранить manager, убрать raw client | CON-ARCH-003, CON-OWN-001 |
| `internal/di/factory.go` | изменить | Передать facades/gate/session/config | CON-ARCH-003, CON-OWN-004 |
| `internal/di/robot_process.go` | изменить | Unified startup/rollback/Close(ctx) | CON-OWN-005, CON-LIFE-003 |
| `internal/di/robot_process_test.go` | изменить | Partial startup/shutdown/leak tests | CON-TEST-002 |
| `cmd/trading_robot/main.go` | изменить | Manager lifecycle/config validation/aggregate close | CON-LIFE-003 |
| `cmd/trading_robot/main_test.go` | изменить | Wiring/config/close tests без live trading | CON-TEST-002 |
| `internal/trading_system/strategies/filtered_trend_v1/strategy.go` | изменить | Перевести фактический unary import на local module/facade | CON-COMP-003 |
| `deploy/observability/METRICS.md` | изменить | Metric schema/semantics/runbook | CON-OBS-001—005, CON-DOC-001 |
| `deploy/observability/prometheus/alerts.yml` | изменить | Recovery exhaustion/critical stale alerts | CON-OBS-004, CON-OBS-005 |
| `deploy/observability/grafana/dashboards/robots-health.json` | изменить | Recovery/freshness/exposure panels | CON-OBS-002—005 |
| `.claude/skills/domain/finam-grpc-client.md` | изменить только skill-builder step | Итоговый подтверждённый transport contract | CON-DOC-003 |

### Generated/mocks

- Generated protobuf artifacts не переносятся и не регенерируются: fork использует существующий published
  `github.com/FinamWeb/finam-trade-api` dependency.
- Новые gomock artifacts не обязательны: предпочтительны узкие handwritten fakes для clock/Recv/client factory.
- На этом этапе генерацию не запускать; `make generate` запрещён. Если planner докажет необходимость mockgen,
  используется только разрешённый `make mock` workflow после сверки skill.

### Миграции и порядок выкладки

- Собственная migration T-41 отсутствует: сначала принимается account-identity schema/store/query часть T-63,
  затем T-41 реализует account-scoped inventory consumers/effects.
- Planner ОБЯЗАН выразить этот predecessor edge только для inventory-dependent work и финальной приёмки T-41;
  transport/fork work не блокируется полным T-63.
- Любой перенос migration/backfill/query ownership в T-41 является новой нормативной ревизией и запрещён
  текущими `REQ-COMP-010`, `AC-COMP-010`, `ADR-009`, `CON-COMP-005`.

## 18. Явно запрещённые изменения

- `CON-SCOPE-001`: НЕ ДОЛЖЕН переноситься или сопровождаться Quote/OrderBook/OrderTrade/examples и иной
  неиспользуемый upstream surface — отсутствует consumer и это увеличивает цену selective sync.
- `CON-SCOPE-002`: НЕ ДОЛЖНА T-41 реализовывать T-48 close deadline, T-73 net consistency/business merge или
  T-69 durable placement outcome — она поставляет только transport/generation/loss/gate primitives.
- `CON-SCOPE-003`: НЕ ДОЛЖНА T-41 публиковать module в отдельный repository либо удалять local replace — это
  отдельный будущий rollout шаг.
- `CON-COMP-005`: T-41 НЕ ДОЛЖНА добавлять competing account migration/backfill/query ownership,
  global-account/robot-only fallback или ослаблять account isolation; prerequisite поставляет T-63.

## 19. Трассировка REQ/AC → constraints

Полная per-REQ связь `REQ → AC` наследуется из раздела 2 `acceptance_criteria.md` revision 6; ниже каждая
нормативная группа дополнительно привязана к task-specific архитектурному контракту. Account-scoped inventory
покрыт явным prerequisite contract T-63. Новая runtime-generation delta отдельно ожидает SPEC-03.

| Requirements | Acceptance criteria | Constraints / baseline | Статус |
|---|---|---|---|
| REQ-INV-001—003 | AC-REC-001, AC-CONC-002, AC-REC-004, AC-ERR-011, AC-DATA-007 | CON-OWN-001—003, CON-ERR-002 | покрыто |
| REQ-INV-004—005 | AC-HAPPY-001—002, AC-HAPPY-006, AC-DATA-006, AC-REC-006 | CON-OWN-004, CON-DATA-001—003, CON-OBS-003—004 | покрыто |
| REQ-INV-006 | AC-HAPPY-008, AC-SEC-004, AC-CONC-008 | CON-DATA-004, CON-SEC-002, CON-TEST-003, CON-COMP-005 | покрыто через prerequisite T-63 |
| REQ-INV-007—008 | AC-ERR-007, AC-NFR-005, AC-NFR-007, AC-CONC-006, AC-CONC-009 | CON-PERF-001, CON-CONC-003 | покрыто |
| REQ-FUNC-001—002 | AC-HAPPY-001, AC-DATA-001, AC-STATE-004 | CON-ARCH-002, CON-DATA-001, CON-LIFE-001 | покрыто |
| REQ-FUNC-003—008 | AC-TIME-001, AC-TIME-004, AC-EDGE-001—002, AC-HAPPY-002—003, AC-OBS-005, AC-ERR-010 | CON-OWN-002, CON-DATA-002, CON-TIME-002, CON-OBS-003 | покрыто |
| REQ-FUNC-009—012 | AC-HAPPY-004—005, AC-ERR-001, AC-COMP-007, AC-CONC-009 | CON-ARCH-003, CON-OWN-001, CON-ERR-003, CON-LIFE-002 | покрыто |
| REQ-FUNC-013—016 | AC-HAPPY-006—007, AC-CONC-007, AC-CONC-010 | CON-OWN-004, CON-ERR-002, CON-CONC-005 | покрыто |
| REQ-FUNC-017 | AC-HAPPY-008 | CON-DATA-004, CON-OBS-005, CON-TEST-003, CON-COMP-005 | покрыто через prerequisite T-63 |
| REQ-FUNC-018—020 | AC-NFR-002—004, AC-REC-009, AC-HAPPY-009—010 | CON-ERR-005, CON-PERF-001—002, CON-OWN-005, CON-LIFE-003 | покрыто |
| REQ-STATE-001—004 | AC-STATE-001—005 | CON-ARCH-002, CON-LIFE-001 | покрыто |
| REQ-STATE-005—006 | AC-STATE-006—008 | CON-ERR-003—004, CON-CONF-001, CON-CONF-003 | покрыто |
| REQ-CONC-001—008 | AC-CONC-001—010 | CON-CONC-001—005, CON-TEST-002 | покрыто |
| REQ-DATA-001—002 | AC-DATA-001—002 | CON-DATA-001—002 | покрыто |
| REQ-DATA-003—005 | AC-DATA-003—006 | CON-DATA-003, CON-OWN-003 | покрыто |
| REQ-DATA-006 | AC-DATA-007, AC-ERR-011 | CON-ERR-002, CON-COMP-004 | покрыто в границе T-41/T-69 |
| REQ-REC-001—006 | AC-REC-001—004, AC-REC-006, AC-REC-010 | CON-OWN-001—003, CON-ERR-003—005 | покрыто |
| REQ-REC-007—009 | AC-REC-005, AC-HAPPY-005, AC-REC-007—008 | CON-CONF-003, CON-LIFE-002—003, CON-COMP-004 | покрыто |
| REQ-REC-010 | AC-REC-011 | CON-OWN-006, CON-OWN-001/003 | новая delta; SPEC-03 pending |
| REQ-ERR-001—010 | AC-ERR-001—013 | CON-ERR-001—006, CON-TEST-002 | покрыто |
| REQ-CONF-001—007 | AC-CONF-001—006 | CON-CONF-001—003 | покрыто |
| REQ-TIME-001—005 | AC-TIME-001—005 | CON-TIME-001—002 | покрыто |
| REQ-OBS-001—006, REQ-OBS-008 | AC-OBS-001—006, AC-OBS-008—009 | CON-OBS-001—004 | покрыто |
| REQ-OBS-007 | AC-HAPPY-008, AC-OBS-007 | CON-OBS-005, CON-DATA-004, CON-COMP-005 | покрыто через prerequisite T-63 |
| REQ-SEC-001, REQ-SEC-003—004 | AC-SEC-001, AC-SEC-003—004 | CON-SEC-001 | покрыто |
| REQ-SEC-002 | AC-HAPPY-008, AC-SEC-002 | CON-SEC-002, CON-DATA-004, CON-TEST-003, CON-COMP-005 | покрыто через prerequisite T-63 |
| REQ-NFR-001—007 | AC-NFR-001—007 | CON-PERF-001—002, CON-ERR-005, CON-LIFE-003 | покрыто |
| REQ-COMP-001—007, REQ-COMP-009 | AC-COMP-001—007, AC-COMP-009 | CON-ARCH-001—003, CON-COMP-001—003, CON-LIFE-004 | покрыто |
| REQ-COMP-008 | AC-COMP-008 | CON-COMP-004, CON-SCOPE-002 | покрыто |
| REQ-COMP-010 | AC-HAPPY-008, AC-COMP-010 | CON-DATA-004, CON-OBS-005, CON-SEC-002, CON-TEST-003, CON-COMP-005 | покрыто через prerequisite T-63 |
| REQ-DOC-001—004 | AC-DOC-001—004 | CON-DOC-001—003 | покрыто |

Явное раскрытие ID, которые выше входят в диапазоны (нужно для однозначной машинной трассировки):

| Requirements | Acceptance criteria | Constraints / baseline | Статус |
|---|---|---|---|
| REQ-INV-005, REQ-FUNC-005, REQ-FUNC-007 | AC-HAPPY-003, AC-EDGE-002 | CON-DATA-001—002, CON-TIME-002, CON-OBS-003 | покрыто |
| REQ-FUNC-014 | AC-HAPPY-007 | CON-OWN-004, CON-ERR-002 | покрыто |
| REQ-STATE-002, REQ-STATE-003 | AC-STATE-002, AC-STATE-003 | CON-LIFE-001 | покрыто |
| REQ-DATA-004 | AC-DATA-004, AC-DATA-005 | CON-DATA-003, CON-OWN-003 | покрыто |
| REQ-REC-005, REQ-REC-009 | AC-REC-002, AC-REC-003 | CON-OWN-002—003, CON-ERR-003, CON-LIFE-003 | покрыто |
| REQ-ERR-003, REQ-ERR-004, REQ-ERR-005 | AC-ERR-003, AC-ERR-004, AC-ERR-005 | CON-ERR-001, CON-LIFE-003 | покрыто |
| REQ-ERR-009 | AC-ERR-009 | CON-TIME-001, CON-ERR-004 | покрыто |
| REQ-CONF-002, REQ-CONF-003 | AC-CONF-002 | CON-CONF-001 | покрыто |
| REQ-TIME-002, REQ-TIME-003 | AC-TIME-002, AC-TIME-003 | CON-TIME-001 | покрыто |
| REQ-STATE-005—006 | AC-STATE-007, AC-STATE-008 | CON-ERR-004, CON-CONF-003 | покрыто |
| REQ-CONC-003, REQ-CONC-005 | AC-CONC-003, AC-CONC-005 | CON-CONC-002 | покрыто |
| REQ-OBS-003—004 | AC-OBS-004 | CON-OBS-002 | покрыто |
| REQ-COMP-003 | AC-COMP-003 | CON-COMP-001 | покрыто |
| REQ-NFR-006 | AC-NFR-006 | CON-PERF-001 | покрыто |

## 20. Реализуемость и зависимости

| Зависимость/риск | Проверка | Результат | Влияние |
|---|---|---|---|
| Local selective fork | Сопоставлены все импорты старого module и upstream v0.8.1 files | Реализуемо без Quote/OrderBook/OrderTrade/examples | Нет blocker |
| Raw client elimination | Проверены DI, price, Order/Trade/Account, placement, refresh call sites | Реализуемо через manager facades | Широкая, но конечная migration surface |
| Retry ownership | Прослежен placement и stream/auth paths | `RetryUnauthenticated`/`PlaceRetry` обязаны быть удалены | Нет blocker |
| Session boundary | Проверен cached bool в supervisor | Общий interval checker устраняет inclusive end/stale cache | Нет blocker |
| Account-scoped persisted inventory | Проверены schema, `store.FinamPosition`, `PositionStore`, T-63 constraints r10 и DEC-009 | Prerequisite T-63 включён в HEAD b6cecce; final-verification r5 — ГОТОВО К ПРИЁМКЕ; новая интеграция consumer T-41 ещё не проверена | CON-COMP-005; blocker закрыт |
| T-50 catch-up | Сверены требования T-41 и соседний ownership | T-50 COMPLETE; повторно используется coordinator, effect fencing/production publisher — дельта T-41 | Не ждать повторной реализации T-50 |
| T-69 full reconnect | Сверены D2/config/placement boundary | Реализация допустима, production enablement запрещён | Residual degraded risk принят |
| T-48 close deadline | Сверен deferred scope | Не является частью T-41 | Отдельный alert/reason namespace |

## 21. Профиль полноты архитектуры

| Аспект | Применим | CON / почему N/A |
|---|---|---|
| Components/ownership | да | CON-ARCH-001—003, CON-OWN-001—005 |
| Data/migrations | да | CON-DATA-001—004, CON-COMP-005; migration/store prerequisite поставляет T-63 |
| Concurrency/I/O | да | CON-CONC-001—005 |
| Lifecycle/DI/background | да | CON-LIFE-001—004 |
| Errors/recovery | да | CON-ERR-001—006 |
| Config/time | да | CON-CONF-001—003, CON-TIME-001—002 |
| Observability | да | CON-OBS-001—005 |
| Security/trust/account isolation | да | CON-SEC-001—002, CON-COMP-005; persisted isolation потребляет T-63 |
| Performance/backpressure/resources | да | CON-PERF-001—002 |
| Test architecture | да | CON-TEST-001—003 |
| Compatibility/rollout/docs | да | CON-COMP-001—005, CON-DOC-001—003, CON-SCOPE-001—003 |

## 22. Открытые вопросы и блокеры

- ADR-005/006: дополнительного approval о владельце helper package не требуется. Выбранные пакеты
  и task-local owner T-41 сохраняются; нормы соседних доменов и их reason keys не перераспределяются.
  Будущая передача постоянной нормы не блокирует текущую постановку. Realtime schedule не покрыт
  reference-data/r01 — учитывать task-local fallback вместо вымышленного доменного владельца.
- Дельта к действующим кандидатам доменных контрактов broker-transport (TRANSPORT-REQ-001) и
  order-management (ORDERS-REQ-001/L-001) ожидает независимого SPEC-03; до публикации их будущих ревизий
  кандидаты остаются действующими по переходному правилу (requirements, раздел 12).
- Постановка пока не готова к планированию: независимый SPEC-03 r14; конкретные API/handoff риски перечислены в spec-review-handoff.md — см. [review](proposal_review.md#review-20261011). Прежний BLOCKER-001 не переоткрывается.

### BLOCKER-001 — RESOLVED: account-scoped persisted inventory пересекается с T-63

- Исходный конфликт: baseline T-41 не хранит account identity positions, а schema/store/backfill contract
  принадлежит T-63.
- Решение владельца: вариант 1 — ранняя schema/store/query часть T-63 является predecessor-ом только для
  inventory-dependent effects T-41; migration/backfill/query ownership не переносится.
- Нормативное закрепление: requirements revision 2 (`DEC-009`, `REQ-COMP-010`), acceptance criteria revision 2
  (`AC-HAPPY-008`, `AC-COMP-010`), `ADR-009`, `CON-COMP-005`.
- Остаточный delivery risk: inventory-dependent tasks и финальная приёмка T-41 ждут prerequisite evidence
  T-63; transport/fork scope может выполняться независимо.
- Срез 2026-10-10 был устаревшим: на HEAD b6cecce T-63 уже включена и имеет final-verification r5.
  Prerequisite не создаётся заново; сохраняются account-scoped consumer tests T-41 и запрет competing migration.

## 23. Уточнение межзадачных границ r5

`REQ-COMP-011/012` и `AC-COMP-011/012`: T-53 сохраняет raw intake/provenance/attribution,
T-62 — instrument semantics/metadata provider, T-41 — managed transport и lifecycle.
T-53 source-pass ID не становится RECON identity. Hooks start/end должны быть handle-bound;
текущий account-keyed keeper WIP не доказывает совместимость с make-before-break.
T-41 не реализует raw ledger, resolver, instrument catalog или valuation вместо этих владельцев.
T-53/T-62 — контрактные связи; совместная приёмка изменяемой границы обязательна при интеграции.

Price ack (`AC-HAPPY-002/003`): per-consumer delivery/processed watermark не выводится из void
`Engine.SendPrice`; отказ и успешное принятие должны различаться. Точный private API выбирается при
реализации, но queue enqueue/strategy completion не смешиваются. Речь о delivery/history, не о новом
протоколе durable exactly-once торговых решений.

ADR-005/006 уточнены как task-local решения реализации T-41, без нового этапа/approval о helper
package. Постоянные нормы не переданы автоматически reference-data или risk-admission; их публикация
следует методике контрактов. Это снятие искусственного blocker, не принятие новой domain policy.

## Решения пользователя 2026-10-11 — r7

**DEC-41-011 ПРИНЯТО:** полноценное durable history recovery выделено в
[T-82](../backlog/t-82.%20durable-trade-history-recovery/proposal.md); T-41 ограничена минимальным
runtime recovery ниже. T-82 не является условием завершения T-41.
**DEC-41-012 ПРИНЯТО простое решение:** единый account recovery epoch и пересоздание всех трёх
Order/Trade/Account handles при account recovery; новый Account apply ack обязателен.
Приняты решения постановки, не реализация и не runtime PASS. DEC-41-013 ПРИНЯТО пользователем
2026-10-11: рекомендованный raw-only intake позднего Trade с исходным provenance; последующий
актуальный resolver получает новый apply permit. Нормативная редакция — r16.

### CON-REC-012 — Владельцы и принятый компромисс

Один account epoch используется всеми тремя account handles и RECON identity; независимые
per-handle recovery generations не являются выбранной моделью. Сохраняются immutable provenance,
effect barrier и bounded orchestration. Принятый компромисс: дополнительные Subscribe/catch-up,
расход quota и сброс freshness здорового Account; тихий новый Account продлевает блокировку open.
T-82 владеет durable source progress, T-53 — raw ledger, T-73 — net watermark, T-79 — robot apply.
T-41 не создаёт дубли этих механизмов и не зависит от исполнения T-36 ради age predicate.

### CON-DATA-006 — Разделение raw intake и business apply

DEC-41-013 — узкое исключение из запрета эффектов старого поколения: допускаются только immutable
raw insert/dedup и provenance/diagnostic outcome T-53. REQ-INV-002 и CON-DATA-001 продолжают запрещать
старые business effects и RPC. Transport callback не вызывает business handler через общий raw API;
pass token передаётся явно, CurrentOrBegin/FinishCurrent не подменяют provenance старого callback.
Пределы raw intake/DB timeout/Finish задаются владельцем T-53; T-41 сохраняет bounded handoff
и transport shutdown без отдельной raw очереди. Отдельный raw ledger,
бесконечный drain и перенос обязанностей T-79/T-82 в T-41 запрещены.
Связи: REQ-COMP-011/013, AC-COMP-013, REQ-REC-010.

Account max_age = 24 часа по решению пользователя; это длительность от ReceivedAt последнего
успешно обработанного текущего кадра, включая dedup. Persisted event/snapshot не является TTL clock.

### CON-OBS-006 — Единая instrumentation boundary

Один owner в кастомном клиенте владеет attempt metrics; exporter использует существующий registry
без повторной регистрации collectors на reconnect. Broker RPC budget и started counter наблюдают
одну фактическую dispatch boundary, включая retries. Метрики сами не меняют retry/admission policy.
Unary timing заканчивается на return; stream lifetime — один раз на terminal/cancellation, не на
возврате Subscribe. Нельзя получать статистику RPC из business-event persistence после dedup.
Схемы новых метрик имеют префикс ozon_, ограниченные labels и <=12 histogram buckets;
существующие metric names/labels не ломаются. Норма пока task-local T-41; автоматической передачи
постоянных обязанностей broker-transport/observability не происходит.
Связи: REQ-REC-014, REQ-OBS-009/010, AC-REC-014, AC-OBS-010/011.

### CON-OBS-007 — Владельцы stream наблюдений

Recv boundary владеет raw received, reducer/handler — processing outcome/ack, bounded queue —
depth/oldest/wait/overflow, recovery owner — attempts/readiness duration. Нельзя собирать эти фазы из
числа persisted events: dedup не пишет БД. Account freshness exporter читает подтверждённый reducer
snapshot, а не pre-persist gauges. Processing errors и reject reasons имеют конечный классификатор.
Raw metrics и current-generation freshness — разные observers; stale callback не освежает current.
Process-shared streams не копируют ingress на каждый account. Агрегаты нескольких handles используют
max age и awaiting count, не timestamp последнего самого активного handle. Детальная identity — в
логах; bounded consumer slots и account scopes ограничивают cardinality. Новая instrumentation
переиспользует collectors при совпадающей семантике и сохраняет совместимость существующих метрик.
Связи: REQ-OBS-011/012, AC-OBS-012/013, CON-OBS-002/003/006.

## История r12 — заменена уточнением r13 и REQ-REC-015; не текущая норма

Исправлено избыточное расширение T-41: raw intake/store/attribution, timeout DB-записей и Finish
при shutdown принадлежат T-53 (constraints, распределение владельцев и уточнения CON-002/006/011).
Отдельную raw-only очередь и её capacity/DB timeout/drain T-41 не проектирует и не требует как
самостоятельное открытое решение. T-41 передаёт исходный envelope/pass token в T-53, сохраняет
bounded transport handoff/shutdown и не запускает business apply старого поколения. Если интеграция
выявит недостающий API T-53, фиксируется конкретный контрактный gap у владельца, не второй intake.

Пользователь выбрал всю доступную брокерскую историю GetTrades, без искусственного lookback.
На каждом реальном pass upper bound фиксируется на старте; начало — самая ранняя доступная по
контракту брокера история. Поддерживаемое представление запроса «вся история» проверяется по API,
произвольная дата начала не подставляется. Повторное чтение дедуплицируется T-53; retry сохраняет bounds.
30с/15 RPC остаются жёстким общим бюджетом. Если API ограничивает выдачу/retention или все страницы
не получены в бюджете, coverage неполно: incomplete/degraded, не success на последней усечённой странице.
Доступная история не означает историю за пределами retention брокера. Durable cursor/progress,
продолжение между проходами/после restart и полноценное доказательство pagination boundary — T-82.
T-41 не обязана доставить полный механизм T-82: поставляет полный доступный запрос и честную оценку
его ограничений. Риск выбора: повторные большие чтения могут постоянно исчерпывать бюджет и держать
recovery incomplete до T-82; уменьшать глубину молча или открывать gate по недоказанному coverage нельзя.

Открытых числовых решений о raw intake/lookback у T-41 больше нет. Предстоят проверка API GetTrades
на выразимость полного запроса и усечение, проверка интеграционного контракта T-53 и независимый
SPEC-03 r12. Реализация/runtime tests этим уточнением не выполнялись.

## r13 — Конкретный Finam API и перекрёстная сверка, 2026-10-12

Основание: vendored FinamWeb tradeapi в основном checkout, accounts_service.pb.go TradesRequest/
TradesResponse и orders_service.pb.go OrdersRequest/OrdersResponse. GetOrders: account_id → orders;
дат, limit, cursor и pagination metadata нет. AccountsService.Trades (GetTrades в Ruvad39 wrapper):
account_id, limit, interval → trades; next_page/cursor/has_more/total нет. Wrapper всегда создаёт Interval;
структура proto сама не доказывает, что nil Interval/limit=0 означает всю доступную выдачу: точную
server semantics нужно подтвердить документацией, без предположения о «20 страницах».
Проверка go doc была недоступна, сигнатуры прочитаны из vendor основного checkout; live API не вызывался.

Принято уточнение пользователя: Finam в неопределённый момент убирает старые объекты, включая
вчерашние заявки. Catch-up читает всю доступную выдачу и перекрёстно проверяет с durable локальными
фактами; не требует восстановления календарного архива и не связывает success с датой retention.
Старые нормативные формулировки r12 о доказательстве полного временного coverage заменены этим правилом.

Перекрёстная сверка:
1. GetOrders account snapshot + AccountsService.Trades доступная выдача читаются в бюджете 30с/15 RPC;
   базовый проход — два source RPC без retries. Конкретные дополнительные запросы расходуют тот же бюджет;
   не вводить выдуманную пагинацию. Dates технического запроса, если API требует их, не evidence completeness.
2. Merge с локальными persisted orders/fills/raw facts по account и broker identity. Присутствующий
   broker object обновляет evidence по существующим монотонным правилам; dedup T-53 сохраняется.
3. Исчезновение локально terminal/resolved order или уже сохранённой сделки из API не удаляет их,
   не отменяет исполнения, не означает ошибку catch-up и не создаёт вечный degraded только из-за retention.
4. Для pending/active/ambiguous local order отсутствие в GetOrders не доказывает cancel/reject/fill.
   Сопоставить имеющиеся order/trade evidence; при необходимости доступен точечный GetOrder(account,id),
   но даже NotFound сам по себе не terminal proof. Не разрешать новые placement/retry по одному отсутствию.
5. Известный executed quantity сопоставляется с суммой сохранённых уникальных fills; unresolved missing
   fills/противоречивые evidence/неразрешённый attribution дают конкретный incomplete по контракту T-50/T-53.
   Совпадение known fills не доказывает отсутствие неизвестных external trades; raw evidence остаётся T-53.
6. Success означает успешную обработку доступной выдачи и выполнение существующих критериев сверки
   релевантного локального состояния. Это НЕ полнота всей когда-либо существовавшей истории брокера.
   Budget/read/apply errors остаются error/incomplete. Ровно limit строк — сигнал возможного ограничения,
   а не доказательство утраты истории; отсутствие cursor не выдумывает следующую страницу.
7. Account snapshot используется только в пределах существующего Account evidence/ack контракта;
   общая broker/local net reconciliation и external exposure policy остаются T-73, не переносятся в T-41.

Известный риск сохраняется: сделка, не сохранённая локально и уже удалённая из доступной broker выдачи,
не восстанавливается ни датой начала, ни cursor. T-82 также не может гарантировать её возврат; source
progress — история наблюдений, не доказательство полноты изменчивого брокерского архива.
T-41 сохраняет границу T-50/T-53; отдельный новый resolver или net engine не вводится.

## r16 — Перенос отсутствующих local orders в T-51

2026-10-12 пользователь перенёс domain-проверку отсутствующих в GetOrders локальных заявок в
[T-51, уточнение R2/R3](../backlog/t-51.%20reconciliation-protections/proposal.md).
T-51 сохраняет P1 и существующий порядок. Новое блокирующее ребро T-51 → T-41 не вводится.
В T-41 остаются вызов текущего source contract и корректное потребление его результатов с fencing.
T-41 не реализует targeted GetOrder/resolver и не обещает устранение существующего domain gap.
Прежние предложения r13…r15 о реализации этой проверки внутри T-41 заменены данным переносом.
