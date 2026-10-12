# Требования: Durable placement attempts и безопасный retry (t-69)

> Наследуется из объединённой постановки t-58 и в ревизии 2 приведено к модели доменных контрактов
> ([карта](../../contracts/README.md)): decimal producer path и guard размещения заменены ссылками на
> order-management/identity r01, формула sizing исключена, дельты привязаны к domain_id. Нормы COR-001
> (REQ-REC-005/AC-REC-005/CON-OWN-004) восстановлены по [integration-contract-t50.md](integration-contract-t50.md)
> и ожидают независимой проверки. Исторический verification остаётся BLOCKED и не является проверкой ревизии 2.

Статус: РЕВИЗИЯ 2; ГОТОВО К НЕЗАВИСИМОЙ ПРОВЕРКЕ SPEC-03
Ревизия: 2
Изменения ревизии: 2026-10-10 — доменные дубли заменены ссылками (ORDERS-REQ-003/005, ORDERS-AC-003/005,
IDENTITY-REQ-010/AC-010); формула sizing исключена (REQ-FUNC-008 — только attempt-boundary); владельцы
action-gate и attempt-дельты привязаны к domain_id; восстановлен REQ-REC-005 (COR-001); pinned-ревизии
зависимостей актуализированы (identity r01, t-41 r4, t-65 r3). Детали — [fixes-and-updates.md](fixes-and-updates.md).

## 1. Резюме

Ошибка или потеря ответа mutating broker RPC не доказывает, что заявка не была принята. T-69 вводит
постоянную identity попытки размещения, доказательный outcome `accepted|rejected|placement_unknown`,
адресную сверку и запрет повторной отправки, пока отсутствие внешнего эффекта не доказано. Сквозное
сохранение дробного исполненного количества принадлежит t-58 и регулируется контрактом
[order-management r01](../../contracts/order-management/r01.md) (ORDERS-REQ-003/ORDERS-REQ-005);
t-69 только потребляет decimal-значение в границе attempt/evidence. Риск-резервы, broker-net reconciliation
и общая транспортная политика остаются у смежных задач. Дельта попытки размещения закреплена за доменом
order-management; ClientOrderId uniqueness — смежная дельта identity.

## 2. Подтверждённая проблема и baseline

| Evidence ID | Подтверждённый факт | Источник | Ограничения/неопределённость |
|---|---|---|---|
| EVD-001 | Close-путь способен повторить placement на уровне facade, а auth-wrapper — mutating RPC внутри вызова. | `proposal_review.md`, SCR-58-002; `facade.go`, `order_placer.go`, `refresh.go` | Evidence относится к dirty checkout, проверенному 2026-10-02. |
| EVD-002 | Process-local `seen` и pending-gates не переживают restart/takeover; `PlaceRetry` обходит `seen`. | proposal §«Что уже есть в коде»; SCR-58-001/002 | In-memory защита допустима только как оптимизация. |
| EVD-003 | Ошибка placement сворачивается в `Success:false`; open-книга и пустой recovery snapshot могут дать `opening→failed`. | SCR-58-006; `book.go`, `book_recovery.go` | Текущий контракт не читает durable attempt outcome. |
| EVD-004 | Finam API содержит `ClientOrderId` ≤20 и `Comment` ≤128 символов; `GetOrder` принимает только broker `OrderId`. | proposal §API; SCR-58-003; vendored proto | Idempotency, scope/TTL client ID и полнота terminal history не подтверждены. |
| EVD-005 | Broker IDs появляются в ответе до локальной записи; при ошибке store они могут остаться только в памяти. | SCR-58-004; `executor.go`, order identity store | Commit IDs нельзя предполагать без подтверждения persistence. |
| EVD-006 | Fill-путь содержит `int64`, `IntPart()` и silent parse-to-zero; ранний cumulative fill может быть затёрт поздней materialization. | SCR-58-005; events/stream/GetOrders/recovery/store | Единицы quantity определяет t-62. Исторический baseline: T-58 реализована, норма покрыта order-management r01 (ORDERS-REQ-003/005); для t-69 релевантно только attempt-boundary потребление decimal. |
| EVD-007 | Order/trade stream и recovery уже применяют известные order/fill facts. | proposal §«Что уже есть в коде» | Путь переиспользуется с typed identity и ordering t-65. |
| EVD-008 | T-41, t-63 и t-65 изменяют transport retry, account/OrderRef и ordering той же поверхности. | SCR-58-007; связанные спецификации | Их WIP не считается реализованным baseline t-69. |

## 3. Термины, участники и владельцы

| Термин/участник | Определение | Владеет чем |
|---|---|---|
| logical intent | Намерение открыть/закрыть позицию; новый attempt допустим лишь после доказанного reject предыдущего. | Trading flow сервиса |
| placement attempt | Постоянная попытка с собственной identity и не более чем одним mutating `PlaceOrder`. | t-69 (дельта order-management) |
| outcome | `accepted`, `rejected` либо `placement_unknown`. | t-69 |
| `accepted` | Доказано принятие заявки; не означает полного исполнения. | t-69, далее order/fill path |
| `rejected` | Доказано отсутствие принятой заявки и положительного fill этой attempt. | t-69 |
| `placement_unknown` | Внешний эффект мог состояться, но accepted/rejected не доказан. | t-69 resolver/operator |
| action-gate | Постоянный запрет конфликтующего действия позиции. | persisted gate до доказанного outcome — t-69 (дельта order-management); проекция held/blocked в позицию — position-lifecycle (POSITIONS-CON-001/002) |
| evidence | Сохранённый факт, достаточный для outcome transition либо применения fill. | t-69; raw late trades — t-53 |
| resolver | Bounded и cancellation-aware сверка конкретной attempt. | t-69 |
| transport | Connection/auth recovery без владения бизнес-повтором placement. | t-41 |
| OrderRef/account identity | Typed broker-order identity и явная принадлежность счёту. | t-63 (преемник — identity r01) |
| reservation accounting | Резервирование, fill/release capacity. | t-36/t-59 |

Привязка дельт t-69 к `domain_id` (карта [spec/contracts/README.md](../../contracts/README.md)):

| Дельта | domain_id |
|---|---|
| Durable attempt lifecycle, outcome, resolver, persisted action-gate | order-management (кандидат [r01](../../contracts/order-management/r01.md)) |
| ClientOrderId uniqueness и корреляция в account scope | identity (кандидат [r01](../../contracts/identity/r01.md)); guard размещения — IDENTITY-REQ-010/AC-010 |
| Проекция held/blocked-состояния и gate в позицию | position-lifecycle (кандидат [r01](../../contracts/position-lifecycle/r01.md), POSITIONS-CON-001/002) |
| Метрики/логи attempt, unknown gauge, alerts | observability |
| DI/запуск/остановка resolver в RobotProcess | robot-lifecycle |

## 4. Принятые решения и допущения

| ID | Решение/допущение | Источник/статус | Следствие или способ проверки |
|---|---|---|---|
| DEC-001 | Недоказанный исход остаётся unknown; timeout/TTL/пустой snapshot не разрешают resend. | proposal R1/R3, review | REQ-INV-002, REQ-ERR-004 |
| DEC-002 | Один attempt допускает не более одного mutating RPC. | proposal R2, SCR-58-002 | REQ-INV-001, REQ-ERR-003 |
| DEC-003 | T-69 владеет lifecycle/persistence/audit attempt; t-59 — reservation schema/accounting. | SCR-58-001 | REQ-DATA-001, scope |
| DEC-004 | Attempt использует stable client ID и versioned comment token, но не обещает exactly-once. | proposal R2/R3 | REQ-DATA-003, REQ-COMP-001 |
| DEC-005 | T-69 потребляет exact decimal quantity из t-58 без преобразования; producer parsing/persistence принадлежит t-58 и регулируется order-management r01 (ORDERS-REQ-003/005). | proposal decimal, SCR-58-005 | REQ-INV-003, REQ-DATA-005/006 |
| DEC-006 | T-69 потребляет account/OrderRef identity r01 (преемник t-63), transport boundary t-41 r4 и ordering t-65 r3. | SCR-58-007 | REQ-COMP-002..004 |
| ASM-001 | Scope, TTL, duplicate behavior и echo `ClientOrderId` не подтверждены. | EXT-69-001 | Проверить official contract/sandbox; до этого RISK-001 и запрет resend. |
| ASM-002 | Полнота/retention terminal orders/executions query API не подтверждены. | EXT-69-002 | Проверить official contract/sandbox; empty/not-found не есть absence proof. |

## 5. Область задачи

### Входит

- Сохранение exact decimal quantity в attempt/evidence и его потребление resolver; producer path
  (live/GetOrders parsing, upstream persistence, ранний cumulative fill) регулирует order-management r01
  (ORDERS-REQ-003/005) и не дублируется в t-69.
- Постоянная identity, state machine, evidence и audit placement attempt.
- Outcome classification, per-position action-gate, один mutating RPC, resolver и crash/restart/takeover.
- Интеграция с account/OrderRef identity r01 (преемник t-63), transport t-41 r4 и ordering t-65 r3.

### Не входит

- Sizing, units и risk-policy — t-36/t-62; расчёт размера close-заявки по Trade facts — trade-accounting (T-76).
- Schema/accounting risk-reservations и capacity — t-59.
- Общий broker-net reconciler/watermark — t-73/t-51.
- Durable raw trade inbox и универсальная late attribution — t-53.
- Общая очередь заявок по символу — t-54.
- Компенсирующие сделки, outbox/message broker и server-side Finam — вне t-69.

### Остаточные риски

| ID | Риск | До какого события действует | Наблюдаемость/mitigation | Владелец |
|---|---|---|---|---|
| RISK-001 | Без подтверждённой семантики client ID unknown может требовать ручного разрешения. | EXT-69-001 закрыт evidence | Возраст/число unknown, audit; resend запрещён | t-69/operator/Finam |
| RISK-002 | Неполная terminal history не доказывает отсутствие заявки. | EXT-69-002 закрыт evidence | Unknown сохраняется; age alert | t-69/operator/Finam |
| RISK-003 | До t-59 outcome не управляет фактической reservation capacity. | Поставка t-59 | Release по timeout запрещён | t-59 |
| RISK-004 | До t-53 late trade без identity может ждать атрибуции. | Поставка t-53 | Broker net не считается proof attempt | t-53 |

## 6. Инварианты

### REQ-INV-001 — Единственный mutating effect attempt

Для одной placement attempt система ОБЯЗАНА инициировать не более одного mutating `PlaceOrder` независимо
от auth error, reconnect, timeout, cancellation, повторного сигнала, restart или takeover.

### REQ-INV-002 — Fail-safe при отсутствии доказательства

Если наличие либо отсутствие внешнего эффекта не доказано, система ОБЯЗАНА сохранять
`placement_unknown` и action-gate; время ожидания, empty/not-found, исчерпание retry и смена владельца
НЕ ДОЛЖНЫ считаться доказательством отсутствия заявки.

### REQ-INV-003 — Точность исполненного количества (attempt boundary)

Точность broker quantity и cumulative fill на producer path регулирует контракт
[order-management r01](../../contracts/order-management/r01.md) — ORDERS-REQ-003 (decimal producer path)
и ORDERS-REQ-005 (монотонный максимум); t-69 эти нормы не дублирует. В границах t-69: attempt, persisted
evidence и resolver ОБЯЗАНЫ потреблять полученное decimal-значение без усечения дроби, silent parse-to-zero
и двойного суммирования cumulative order fact с отдельными trade facts.

### REQ-INV-004 — Изоляция счёта (attempt/recovery boundary)

Guard размещения (bound account, persisted position/robot, unresolved legacy до RPC) регулирует
[identity r01](../../contracts/identity/r01.md) — IDENTITY-REQ-010 / IDENTITY-AC-010. В границах t-69:
создание, отправка, resolution и recovery attempt ОБЯЗАНЫ использовать сохранённый в attempt account;
несовпадение account attempt/position/robot/request завершается без broker RPC; recovery и takeover
не перепривязывают attempt к текущей конфигурации.

### REQ-INV-005 — Evidence сильнее эвристики отсутствия

Broker identity, положительный fill или другое доказательство эффекта НЕ ДОЛЖНЫ понижаться до `rejected`
из-за позднего reject/cancel, пустого snapshot либо локальной ошибки.

## 7. Функциональные требования

### REQ-FUNC-001 — Типизированный outcome

Placement result ОБЯЗАН различать `accepted`, `rejected` и `placement_unknown`; общие boolean-флаги
НЕ ДОЛЖНЫ быть единственным источником решения о retry или переходе позиции.

### REQ-FUNC-002 — Accepted

При доказанном принятии система ОБЯЗАНА сохранить `accepted` и передать order/fill facts в typed order path;
accepted НЕ ДОЛЖЕН означать полный fill или автоматическое снятие gate.

### REQ-FUNC-003 — Rejected

`rejected` ДОПУСКАЕТСЯ только для доказанной неотправки до `dispatching` либо явного broker reject без
order identity и положительного fill; иной ошибочный/неполный ответ ОБЯЗАН дать unknown.

### REQ-FUNC-004 — Placement unknown

Timeout, EOF, cancellation/connection loss после возможного dispatch и неподтверждённая запись accepted
response ОБЯЗАНЫ оставлять unknown до нового evidence.

### REQ-FUNC-005 — Targeted reconciliation

Resolver ОБЯЗАН сверять конкретную attempt по account и broker identity, client ID либо доказанно однозначной
correlation; свободный comment без symbol/side/quantity НЕ ДОЛЖЕН быть достаточным.

### REQ-FUNC-006 — Query identity

При известном `OrderId` resolver ОБЯЗАН использовать адресный lookup; без него допускается лишь источник с
доказанной применимой полнотой, иначе outcome остаётся unknown.

### REQ-FUNC-007 — Применение найденной заявки

Найденные order/fill facts ОБЯЗАНЫ применяться через общий live/recovery path идемпотентно по typed identity;
resolver НЕ ДОЛЖЕН становиться вторым автором terminal position status.

### REQ-FUNC-008 — Quantity повторного close (граница T-76)

Размер close-заявки рассчитывает T-76 по Trade facts (trade-accounting); пересчёт размера из order fills
вне scope t-69. T-69 ОБЯЗАНА сохранять переданное T-76 quantity в durable intent/attempt без изменения;
при нулевом или отсутствующем размере mutating RPC ЗАПРЕЩЁН, а intent ОБЯЗАН маршрутизироваться в
unknown/resolution без размещения.

## 8. Состояния и переходы

| Текущее | Следующее | Условие | Запрещённый эффект |
|---|---|---|---|
| новый intent | `prepared` | Identity и обязательные данные сохранены | RPC при ошибке записи |
| `prepared` | `dispatching` | Единственный успешный claim перед transport call | Возврат в prepared после claim |
| `dispatching` | `accepted` | Evidence принятия/наличия | Считать полным fill |
| `dispatching` | `rejected` | Proof непринятия, нет fill/identity | Reject по общему `err` |
| `dispatching` | `placement_unknown` | RPC мог начаться, исход не доказан | Resend |
| `placement_unknown` | `accepted` | Положительное order/fill evidence | Регресс |
| `placement_unknown` | `rejected` | Absence proof по подтверждённому API contract | Решение по TTL/not-found |

### REQ-STATE-001 — Durable lifecycle

Attempt ОБЯЗАН следовать таблице; неуказанные переходы и регресс из доказанного outcome запрещены.

### REQ-STATE-002 — Prepared

`prepared` ОБЯЗАНО означать, что RPC запрещён; только единственный успешно claimed переход в
`dispatching` разрешает вызов.

### REQ-STATE-003 — Dispatching после crash

Attempt в `dispatching` без terminal evidence после restart ОБЯЗАНА считаться unknown даже если RPC мог
не начаться; повторная отправка запрещена.

### REQ-STATE-004 — Lifecycle action-gate

Неразрешённая attempt и accepted, но активная/неисполненная заявка ОБЯЗАНЫ удерживать gate до evidence,
разрешающего следующее конфликтующее действие.

## 9. Конкурентность и порядок событий

### REQ-CONC-001 — Единственный sender

При конкурирующих process/recovery только один участник ДОПУСКАЕТСЯ к `dispatching` и RPC; проигравшие claim
ОБЯЗАНЫ наблюдать состояние без side effect.

### REQ-CONC-002 — Порядок live/query/result

Любой порядок placement response, live order/trade, resolver result и replay ОБЯЗАН давать эквивалентный
evidence/outcome без дубля fill, lost update и terminal regression.

### REQ-CONC-003 — Изоляция позиций

Gate ОБЯЗАН блокировать только конфликтующие действия позиции/account; unknown одной позиции НЕ ДОЛЖЕН без
доказанной зависимости останавливать независимые позиции.

### REQ-CONC-004 — Ordering position state

Position transitions ОБЯЗАНЫ сохранять t-65; совпадение position/status без identity attempt/order НЕ ДОЛЖНО
разрешать или завершать другую attempt.

## 10. Данные, persistence и atomicity

### REQ-DATA-001 — Запись до side effect

До RPC ОБЯЗАНЫ быть постоянно сохранены account, robot, position, symbol, side, intent/request ID, attempt ID,
quantity, client ID и `prepared`; ошибка записи запрещает отправку.

### REQ-DATA-002 — Identity intent и attempt

Intent и attempt ОБЯЗАНЫ иметь раздельную identity; новый разрешённый attempt НЕ ДОЛЖЕН скрывать историю
предыдущего.

### REQ-DATA-003 — Broker correlation

Attempt ОБЯЗАНА иметь стабильный детерминированный `client_order_id` ≤20 символов, уникальный минимум в
account scope; collision выявляется до RPC и завершает операцию без отправки.

### REQ-DATA-004 — Audit evidence

Outcome transition ОБЯЗАН сохранять attempt/account, источник evidence, время/версию сверки, broker IDs,
client ID, executed quantity, transport/auth generation и причину.

### REQ-DATA-005 — Decimal в attempt/evidence boundary

Producer-контракт decimal (parsing broker facts, stream/query DTO, producer persistence) регулирует
[order-management r01](../../contracts/order-management/r01.md) — ORDERS-REQ-003 / ORDERS-AC-003; t-69 его
не дублирует. В границах t-69: placement attempt, persisted evidence и resolver ОБЯЗАНЫ представлять
полученное quantity точным decimal; промежуточное целочисленное представление или повторное преобразование
запрещено.

### REQ-DATA-006 — Сохранение cumulative fill в attempt evidence

Монотонный максимум cumulative fill на store-уровне регулирует ORDERS-REQ-005 / ORDERS-AC-005
([order-management r01](../../contracts/order-management/r01.md)). В границах t-69: resolver и attempt
evidence ОБЯЗАны сохранять максимальный подтверждённый cumulative fill, поставленный по контракту
order-management; меньший поздний snapshot НЕ ДОЛЖЕН понижать attempt projection или повторно суммировать
cumulative quantity с trade facts. Producer-side materialization/monotonic update не дублируется в t-69.

## 11. Restart, recovery, replay и late events

### REQ-REC-001 — Crash boundaries

Crash до `dispatching` допускает последующий единственный claim/send; crash после durable `dispatching`,
до RPC, между RPC/response либо до commit response восстанавливается как unknown без resend.

### REQ-REC-002 — Unknown open и пустой snapshot

`opening` с unresolved attempt ОБЯЗАНА оставаться held/opening при пустом snapshot; `failed` допустим лишь
после сохранённого reject без fill.

### REQ-REC-003 — Независимость resolver от runner

Recovery ОБЯЗАН продолжаться после stop runner, restart и takeover; смена transport generation/lease/TTL не
перепривязывает account и не разрешает send.

### REQ-REC-004 — Late evidence

Late live order/fill ОБЯЗАН разрешать attempt до/после materialization broker order; replay evidence
обязан быть idempotent.

### REQ-REC-005 — Изоляция targeted resolution от bulk catch-up (COR-001)

Targeted resolver ОБЯЗАН владеть собственной attempt identity, критериями coverage/freshness и outcome.
Account-level bulk catch-up t-50 (per-source outcome) НЕ ДОЛЖЕН разрешать конкретную placement attempt по
совпадению позиции, account snapshot или bulk order/trade result; bulk snapshot НЕ ДОЛЖЕН считаться
доказательством принятия либо отсутствия конкретной attempt. При отсутствии доказательства исхода attempt
остаётся `placement_unknown` с сохранением action-gate. Граница интеграции —
[integration-contract-t50.md](integration-contract-t50.md).

## 12. Ошибки, retry, cancellation и escalation

| Класс | Outcome/эффект | Retry | Эскалация |
|---|---|---|---|
| Validation/persist до dispatching | no RPC, доказанная неотправка | после исправления — новый разрешённый claim | error/operator |
| Timeout/EOF/cancel/reconnect после dispatching | unknown, gate сохранён | mutating retry запрещён; bounded read resolver | age alert/operator |
| Unauthenticated placement | исход не доказан | auth recovery отдельно, closure не replay | resolver/operator |
| Accepted + local persist failure | unknown до commit evidence | bounded persist/read resolution | diagnostics/operator |
| Invalid decimal | fail-closed, fact не применяется | повторное получение evidence | metric/operator |
| Exhausted resolver budget | unknown, gate сохранён | следующий bounded cycle по policy | age alert/operator |

### REQ-ERR-001 — Ошибка pre-dispatch

Ошибка validation/persistence до `dispatching` ОБЯЗАНА завершаться без RPC и диагностируемо.

### REQ-ERR-002 — Ошибка persistence после response

При accepted response и неподтверждённой записи система ОБЯЗАНА сохранить unknown, bounded повторять запись
известного evidence и после crash искать по стабильной correlation.

### REQ-ERR-003 — Запрет вложенного mutating retry

Auth refresh, reconnect, facade и generic retry НЕ ДОЛЖНЫ replay `PlaceOrder` closure attempt; transport
recovery выполняется отдельно.

### REQ-ERR-004 — Ограниченная read-only сверка

Resolver retry ОБЯЗАН быть bounded/cancellation-aware; исчерпание сохраняет unknown/gate и создаёт диагностику.

### REQ-ERR-005 — Invalid decimal (attempt boundary)

Parsing и классификация невалидного decimal на producer path регулирует ORDERS-REQ-003/REQ-004
(QuantityFailure, fail-closed) — [order-management r01](../../contracts/order-management/r01.md). В границах
t-69 полученный validation failure ОБЯЗАН оставаться fail-closed: он не подменяется нулём и НЕ ДОЛЖЕН
разрешать transition, release или placement.

### REQ-ERR-006 — Partial fill и reject/cancel

При fill>0 поздний reject/cancel НЕ ДОЛЖЕН означать отсутствие эффекта; исполненная и доказанно неисполненная
части учитываются раздельно.

## 13. Конфигурация и граничные значения

### REQ-CONF-001 — Bounds resolver

Retry interval, budget и query bounds resolver ОБЯЗАНЫ иметь конечные положительные значения из одного
источника; absent/zero/negative НЕ ДОЛЖНЫ включать unbounded retry или resend.

### REQ-CONF-002 — API limits correlation

Client ID/comment ОБЯЗАНЫ соблюдать лимиты 20/128 на граничных значениях; превышение завершается до RPC.

### Время и timezone

REQ-TIME N/A: календарной семантики нет. Duration относится лишь к bounded resolver/observability и никогда
не является proof outcome; audit timestamp следует действующему контракту сервиса.

## 14. Наблюдаемость

### REQ-OBS-001 — Correlated logs

Lifecycle/error/resolution event ОБЯЗАН связывать account, robot, position, intent, attempt и order без
credentials; причина перехода и источник evidence обязательны.

### REQ-OBS-002 — Метрики outcome и resolver

Метрики ОБЯЗАНЫ отражать число/возраст unknown, outcomes resolver и suppressed mutating retries; request,
attempt/order IDs и comment запрещены как labels.

### REQ-OBS-003 — Lifecycle метрик

Unknown gauge увеличивается при входе, уменьшается при resolution и очищается при удалении metric owner;
counters suppressed retries/outcomes только растут.

### REQ-OBS-004 — Degrade и re-arm

Unresolved attempt ОБЯЗАНА отмечать degraded-состояние action-gate для оператора; re-arm допустим после
resolution. Глобальная readiness может оставаться true, если независимые позиции безопасно обслуживаются.

## 15. Security, trust boundaries и account isolation

### REQ-SEC-001 — Недоверенные broker facts

Broker IDs, client ID, comment, status и decimal ОБЯЗАНЫ пройти validation/account correlation до mutation;
malformed или чужие данные завершаются fail-closed.

### REQ-SEC-002 — Credentials

Credentials/auth tokens НЕ ДОЛЖНЫ попадать в evidence, logs или metric labels; generation допустима только
как нечувствительная correlation metadata.

### REQ-SEC-003 — Чужой account/environment

Несовпадение или невозможность доказать принадлежность ОБЯЗАНЫ блокировать claim/mutation/RPC без
перепривязки к текущей конфигурации.

## 16. Производительность, backpressure и ресурсы

### REQ-NFR-001 — Bounded resolver work

Concurrency queries, размер поиска, retry budget и in-memory correlation ОБЯЗАНЫ быть bounded без unbounded
goroutines, queues или maps.

### REQ-NFR-002 — Изоляция backlog

Недоступный resolver одной attempt/account НЕ ДОЛЖЕН нарушать safety/progress независимых позиций; при
capacity exhaustion unsafe sends запрещены, evidence не теряется.

## 17. Совместимость и влияние на потребителей

### REQ-COMP-001 — Comment compatibility

Versioned attempt token ОБЯЗАН поддерживать новые заявки, parser — legacy `robotID:positionID:side`; legacy
comment без unique evidence НЕ ДОЛЖЕН разрешать resend.

### REQ-COMP-002 — Account и OrderRef (identity)

T-69 ОБЯЗАНА потреблять explicit account и typed `OrderRef` по [identity r01](../../contracts/identity/r01.md)
(кандидат, не опубликован; преемник t-63 revision 3 по переходному правилу методики); raw неaccount-scoped
identity НЕ ДОЛЖНА становиться новым persistent contract.

### REQ-COMP-003 — Transport t-41

Интеграция ОБЯЗАНА потреблять актуальные требования t-41 (requirements revision 4; независимый stage-03
не закрыт — VER-002): transport владеет connection/auth recovery, attempt — бизнес-повтором и лимитом
одного mutating RPC.

### REQ-COMP-004 — Ordering t-65

Интеграция ОБЯЗАНА потреблять t-65 requirements revision 3 (delta verification PENDING); resolver НЕ ДОЛЖЕН
вводить второго автора `closed` или обходить per-position/DB ordering.

### REQ-COMP-005 — Risk consumers

T-69 ОБЯЗАНА давать после restart читаемые outcome/evidence t-36/t-59; unknown/crash/TTL НЕ ДОЛЖНЫ означать
release capacity.

## 18. Документация и эксплуатация

### REQ-DOC-001 — Operator runbook

Документация ОБЯЗАНА описывать безопасный поиск attempt, unknown/age alerts, допустимое resolution evidence
и запрет ручного resend без доказанного reject.

### REQ-DOC-002 — External evidence register

Проверка EXT-69-001/002 ОБЯЗАНА фиксировать источник, версию/дату и доказанные гарантии; отсутствующая
гарантия остаётся risk, а не заменяется grace-period.

## 19. Зависимости и порядок поставки

- Decimal-контракт потребляется по order-management r01 (ORDERS-REQ-003/005) и не зависит от миграций t-36/t-59.
- Durable attempt интегрируется поверх identity r01 (кандидат, преемник t-63 r3 по переходному правилу),
  t-41 (requirements r4; независимый stage-03 не закрыт — VER-002) и t-65 (requirements r3; delta
  verification PENDING); перед реализацией сверяются итоговые signatures и после rebase повторяются
  safety-проверки.
- Targeted resolution изолируется от bulk catch-up t-50 по REQ-REC-005 / AC-REC-005 / CON-OWN-004
  (восстановлено из COR-001, [integration-contract-t50.md](integration-contract-t50.md)).
- T-36/t-59 потребляют outcome/evidence; reservation accounting не переносится в t-69.
- T-73/t-51 могут переиспользовать evidence, но broker net не разрешает attempt.
- EXT-69-001/002 не блокируют fail-safe поставку, но блокируют automatic absence proof/resend.

## 20. Трассировка источников

| Источник/ID | Тип | Пункт/проблема | Покрытие | Статус |
|---|---|---|---|---|
| proposal R1 | target | accepted/rejected/unknown | REQ-FUNC-001..004, REQ-INV-005 | покрыто |
| proposal R2 | target/decision | Identity/state/account/one RPC | REQ-STATE-001..004, REQ-DATA-001..004, REQ-INV-001/004 | покрыто |
| proposal R3 | target/assumption | Resolver/safe retry | REQ-FUNC-005..008, REQ-ERR-004, ASM-001/002 | покрыто |
| proposal R4 | target | Book/recovery/gate | REQ-REC-001..004, REQ-CONC-003/004 | покрыто |
| proposal R5 | target/boundary | Risk contract/observability | REQ-COMP-005, REQ-OBS-001..004 | покрыто |
| proposal decimal | target | Decimal/early evidence | REQ-INV-003 (boundary), REQ-DATA-005/006, REQ-ERR-005 (boundary); producer path — ORDERS-REQ-003/005, order-management r01 | покрыто (attempt-boundary) |
| proposal checks | target | Crash/concurrency/lost response/partial/legacy | REQ-*; будущие AC | покрыто |
| SCR-58-001 | finding | Attempt owner/crash state | DEC-003, REQ-STATE-001..003, REQ-DATA-001 | покрыто |
| SCR-58-002 | finding | Nested mutating retry | DEC-002, REQ-INV-001, REQ-ERR-003 | покрыто |
| SCR-58-003, EXT-69-001/002 | finding/ASM | Client ID/API gates | ASM-001/002, REQ-DATA-003, RISK-001/002 | fail-safe |
| SCR-58-004 | finding | Accepted + DB failure | REQ-ERR-002, REQ-REC-001/004 | покрыто |
| SCR-58-005 | finding | Silent zero/overwrite | producer-path finding перенесён в t-58 review (proposal_review.md t-58, SCR-58-005) и покрыт ORDERS-REQ-003/005; в t-69 — attempt-boundary REQ-DATA-005/006, REQ-ERR-005 | покрыто по границе |
| SCR-58-006 | finding | Empty snapshot→failed | REQ-REC-002, REQ-INV-002 | покрыто |
| SCR-58-007 | dependency | t-41/t-63/t-65 | REQ-COMP-002..004, §19 | покрыто |
| t-53/t-50/t-51/t-59/t-62 | boundary | Смежные владельцы | scope, RISK-003/004, REQ-REC-005 (t-50), §19 | deferred |

## 21. Профиль полноты

| Аспект | Применим | Где покрыт / почему N/A |
|---|---|---|
| State/lifecycle | да | REQ-STATE-001..004 |
| Границы | да | REQ-FUNC-008, REQ-CONF-001/002, REQ-DATA-003/006 |
| Concurrency/ordering | да | REQ-CONC-001..004 |
| Persistence/replay | да | REQ-DATA-001..006, REQ-REC-001..005 |
| Errors/retry/cancellation | да | REQ-ERR-001..006 |
| Config/time | частично | REQ-CONF-001/002; calendar/timezone N/A |
| Observability | да | REQ-OBS-001..004 |
| Security/trust/account | да | REQ-SEC-001..003 |
| Performance/backpressure | да | REQ-NFR-001/002 |
| Consumers/docs/operations | да | REQ-COMP-001..005, REQ-DOC-001/002 |

## 22. Открытые вопросы

- Нет блокирующих продуктовых вопросов. EXT-69-001/002 — внешние evidence gates: отрицательный или
  отсутствующий ответ сохраняет fail-safe baseline без automatic resend.

## 23. Область изменений

- Домены сервиса: trading executor, order management, position book/recovery, order/trade events,
  placement-attempt/order identity persistence, Finam adapters, DI/config, observability, docs.
- Внешние зависимости: Finam Orders API только как источник evidence; другие сервисы и Finam не изменяются.
