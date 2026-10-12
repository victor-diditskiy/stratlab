# Требования: Восстановление потоков и транспорта Finam (T-41)

Статус: DELTA ДОБАВЛЕНА; ТРЕБУЕТ НЕЗАВИСИМОГО SPEC-03
Ревизия: 4
Изменения ревизии: REQ-REC-010 конкретизирует runtime-публикацию полной generation identity в t-50 и trigger catch-up; предыдущие решения сохранены.

## 1. Резюме

T-41 устраняет неограниченную деградацию доставки Bar/Order/Trade/Account после наблюдаемого transport- или
auth-отказа и вводит управляемую process-wide модель Finam transport. Для Bar stream дополнительно
обнаруживается доказанное молчание внутри торговой сессии; молчание естественно редких Order/Trade/Account
streams отказом не считается. Задача также закрывает unsafe retry размещения, generation fencing,
backpressure, lifecycle и наблюдаемость, но не реализует обязательное закрытие T-48, Account read/freshness
T-50, broker/local net consistency T-73 или durable `placement_unknown` T-69. Account-scoped persisted inventory T-41 потребляет завершённый
account identity schema/store/query contract T-63 и не дублирует его migration/backfill scope.

## 2. Подтверждённая проблема и baseline

| Evidence ID | Подтверждённый факт | Источник | Ограничения/неопределённость |
|---|---|---|---|
| EVD-001 | В инциденте 2026-09-30 десять роботов с открытыми позициями не получали свечи со времени предыдущей сессии; health показывал stale price, но восстановления и close intent не произошло. | `proposal.md`, разделы «Зачем это нужно» и «Что я уже знаю» | Причина отсутствия close целиком не относится к T-41; deadline-владелец — T-48. |
| EVD-002 | Price provider переподписывается при закрытии канала, но не обнаруживает открытый канал без данных; любой bar сбрасывает текущую retry-оценку. | `internal/price/provider/realtime_provider.go`, `proposal_review.md`, карта Price delivery | Half-open нельзя вывести из состояния gRPC channel. |
| EVD-003 | Один блокирующий price subscriber способен остановить dispatch общего символьного потока и reader. | `internal/price/provider/realtime_provider.go`, `proposal_review.md` T41-R10 | Текущий симптом consumer stall неотличим от transport staleness по одной отметке времени. |
| EVD-004 | Внешняя библиотека скрывает terminal outcome Order/Trade streams за callback и внутренним reconnect; первичная Subscribe-ошибка может привести к self-deadlock при вызове `Close` из собственной goroutine. | upstream `go-finam-grpc` v0.8.1 stream implementations; `proposal_review.md` T41-R06 | Исправление только application timeout-wrapper не устраняет ownership-дефект. |
| EVD-005 | Raw client и созданные из него service clients сохраняются несколькими live-потребителями, поэтому атомарная замена клиента и жёсткое fencing сейчас невозможны. | `internal/di/container.go`, price adapter, order placer, real stream adapters, `internal/di/robot_process.go`; T41-R07 | Offline/исследовательские entrypoint могут оставаться legacy-потребителями вне managed live graph. |
| EVD-006 | `ExecutionRequest` не содержит `Intent`; общий TradingGate не проверяется непосредственно перед `PlaceOrder`. | `internal/events/types.go`, position book, executor; T41-R01 | BUY/SELL недостаточно для различения открытия и risk-reducing close. |
| EVD-007 | Mutating `PlaceOrder` обёрнут в generic auth retry, а close path способен вызвать отдельный `PlaceRetry` после недоказанного сетевого исхода. | order placer, position facade, executor; T41-R02 | Ошибка после начала RPC не доказывает отсутствие внешнего side effect. |
| EVD-008 | Текущий sessionizer кэширует готовый boolean, а не интервалы; граница конца сессии фактически допускает inclusive-поведение. | `internal/trading_robot/supervisor/health.go`; T41-R04 | Такой cache нельзя использовать для idle recovery без изменения контракта. |
| EVD-009 | Order/Trade streams могут законно молчать; unary probe не доказывает delivery конкретной server-streaming подписки. | Finam API semantics; T41-R05/D1 | Broker heartbeat отсутствует в используемом API. |
| EVD-010 | Account payload не имеет causal sequence, позволяющего упорядочить unary `GetAccount` и live `SubscribeAccount` frame. | generated Finam API и T-50 contract; T41-R03 | Unary `GetAccount` исключён из catch-up; live freshness требует canonical reducer apply ack. |
| EVD-011 | Startup создаёт client от `context.Background()`, а shutdown не владеет полным lifecycle price provider/client/refresher. | DI factory, `cmd/trading_robot/main.go`; T41-R08 | Частичный startup способен оставить уже созданные ресурсы. |
| EVD-012 | Root module использует `github.com/Ruvad39/go-finam-grpc v0.8.1`; обычный `go test ./...` из root не обходит отдельный nested Go module. | root `go.mod`, Go module semantics; T41-R09 | Nested module требует отдельного build boundary. |
| EVD-013 | Health registry допускает потерю параллельных flags при общем snapshot/mutate/set; store inventory полнее списка активных Runner. | health registry и supervisor paths; T41-R13 | Уже добавленный field-level `SetSupervisorAlive` является незавершённым пользовательским изменением и должен быть сохранён. |
| EVD-014 | Legacy `ReconcileFromTrades` ограничен `sync.Once`, поэтому первый неуспех нельзя корректно повторить; часть Runner имеет собственные периодические account retry. В рабочем дереве уже существует `ReconcileFromTradesForCatchUp` без `sync.Once` с account scope — coordinator-путь T-50 частично реализован (CODE_ONLY, соответствует RECON-REQ-006). | trade recovery и Runner paths; `internal/trading_robot/position/trade_recovery.go:57,65-81`; proposal §2 | T-50 должен остаться единственным владельцем account catch-up/retry; REQ-REC-005/REQ-DATA-003 базис частично CODE_ONLY, PASS не заявлен. |
| EVD-015 | Пререквизит T-63 частично реализован в рабочем дереве: `positionColumns` содержит `account_id`, `FinamPosition` сканирует `AccountID`, `GetHeldPositionsByAccount` читает held inventory по `account_id` (статусы `open/closing/opening`) с вызовами из trade recovery и shared recovery paths. Исходная миграция `20260826000003_create_finam_positions.sql` `account_id` не содержит; в дереве присутствует более поздняя WIP-миграция. PASS T-63 не заявлен; T-63 constraints revision 10 — «ГОТОВО К ВЕРИФИКАЦИИ» и определяют account identity schema, backfill, integrity и account-scoped store contract. | `internal/store/position_store.go:109,112-133,405-425` с вызовами из `trade_recovery.go` и `shared.go`; `migrations/20260826000003_create_finam_positions.sql`; `spec/backlog/t-63. account-identity-scoping/{requirements,acceptance_criteria,constraints}.md` | Process-wide `FINAM_ACCOUNT_ID` не доказывает принадлежность исторической позиции; дублировать migration в T-41 запрещено решением владельца. Граница актуальности: срез рабочего дерева, не HEAD; до независимой верификации T-63 PASS не считается. |

## 3. Термины, участники и владельцы

| Термин/участник | Определение | Владеет чем |
|---|---|---|
| Managed stream | Одна one-attempt Bar/Order/Trade/Account подписка с типизированными events и единственным terminal outcome. | Собственным lifecycle и каналами, но не reconnect-policy. |
| Subscription generation | Идентичность одной попытки подписки в рамках auth/transport generation. | Stream provider. |
| Auth generation | Идентичность набора credentials после успешного JWT refresh. | Finam transport manager. |
| Transport generation | Идентичность одного client/ClientConn и его lifecycle context. | Finam transport manager. |
| Client view | Узкая generation-bound возможность выполнить разрешённый RPC без доступа к raw/generated client. | Finam transport manager. |
| Stream provider | Application-владелец подписки для symbol/account stream. | Local reconnect, idle policy и delivery boundary. |
| Finam transport manager | Единственный process-wide владелец client, auth refresh, generation cutover и transport recovery. | Auth/transport recovery, leases, admission и lifecycle. |
| Account catch-up coordinator | Узкий контракт ранней T-50 для чтения и применения Order/Trade snapshots; Account freshness подтверждается отдельно live frame ack. | Catch-up singleflight, retry и consistency result. |
| TradingGate | Внутренний композиционный запрет/разрешение опасных trading capabilities. | Каждый домен — только своими reason keys. |
| Transport freshness | Свежесть валидного frame, принятого от broker stream до application queues. | Stream/provider boundary. |
| Delivery freshness | Свежесть frame, успешно переданного конкретному consumer. | Per-consumer delivery boundary. |
| Gap-fill | Ограниченное монотонное восстановление завершённых price intervals между watermark и live generation. | Price provider с history API. |
| Activation barrier | Запрет доставки нового поколения business handlers до fencing старого, catch-up/merge и соответствующих ack. | Recovery orchestration. |
| Placement attempt | Одна доменная попытка размещения, которой в T-41 соответствует не более одного сетевого `PlaceOrder`. | Executor/placement boundary; durable outcome — T-69. |
| Risk-reducing close | Intent уменьшить точно известную persisted позицию без смены знака/увеличения exposure. | Directional TradingGate и position guards. |

## 4. Принятые решения и допущения

| ID | Решение/допущение | Источник/статус | Следствие или способ проверки |
|---|---|---|---|
| DEC-001 | Order/Trade/Account silence не является failure evidence; heartbeat и planned rotation не входят в T-41. | D1, принято владельцем | REQ-FUNC-010, RISK-001. |
| DEC-002 | Full reconnect реализуется, но production default остаётся выключенным до durable-фазы T-69. | D2, принято владельцем | REQ-CONF-005, REQ-REC-007, RISK-002. |
| DEC-003 | Fork является selective nested module с path `github.com/victor-diditskiy/go-finam-grpc`; полная upstream API compatibility не требуется. | Решение владельца в proposal | REQ-COMP-001—REQ-COMP-006. |
| DEC-004 | Вынос fork в отдельный репозиторий выполняется отдельной будущей задачей. | Решение владельца | RISK-004; T-41 обязана сохранить переносимость API/module path. |
| DEC-005 | T-41 поглощает transport/lifecycle scope T-49. | proposal | Отдельная runtime-реализация T-49 не создаётся. |
| DEC-006 | Единственный production account catch-up предоставляет ранний coordinator T-50; временный дубликат в T-41 запрещён. | proposal и T-50 | REQ-REC-004—REQ-REC-006. |
| DEC-007 | Обязательное закрытие и wall-clock deadline остаются в T-48; unknown placement и safe retry — в T-69. | proposal и связанные задачи | REQ-INV-003, REQ-COMP-008, scope. |
| DEC-008 | Финальное обновление domain skill является обязательной частью завершения T-41. | решение владельца | REQ-DOC-003—REQ-DOC-004. |
| DEC-009 | Account identity schema/store/query часть T-63 является ранней зависимостью account-scoped persisted inventory T-41; T-41 не переносит и не дублирует migration/backfill T-63. | Вариант 1, принят владельцем после architectural review | REQ-COMP-010; порядок поставки раздела 19. |
| DEC-010 | Unary `AccountService.GetAccount` исключён из T-50 catch-up; Order/Trade catch-up не подменяет canonical live Account frame и его apply ack. | Вариант A, принят владельцем 2026-10-05 | REQ-DATA-004/005, REQ-REC-004/005/010, AC-DATA-004—006, AC-REC-004/011. |

Неподтверждённых допущений, меняющих нормативный контракт, нет. Ограничения внешнего API отражены как
evidence и остаточные риски, а не как скрытые предположения.

## 5. Область задачи

### Входит

- selective local fork и one-attempt managed lifecycle Bar/Order/Trade/Account streams;
- managed process-wide client/auth/transport generations, local/auth/full recovery и fencing;
- миграция live graph с raw/generated clients на generation-bound access;
- session-aware price idle detection, bounded gap-fill и сохранение symbol subscribers;
- delivery/backpressure policy для price и account-level streams;
- orchestration единого T-50 catch-up и activation barrier;
- directional TradingGate, `ExecutionRequest.Intent` и устранение generic placement retry;
- startup rollback, bounded shutdown, health/readiness, metrics, logs и operator documentation;
- обязательное обновление domain skill после подтверждённой реализации.

### Не входит

- persisted deadline, wall-clock/price close triggers и гарантия обязательного закрытия — владелец T-48;
- AccountReconciler и freshness/read API — T-50; net/watermark consistency — T-73;
- durable attempt, `placement_unknown`, targeted reconciliation и safe placement retry — владелец T-69;
- торговые risk-policy, правила формирования open/close signal и автоматические корректирующие сделки;
- heartbeat/planned rotation естественно молчащих streams;
- account identity schema/backfill/integrity и базовые account-scoped position store queries — владелец T-63;
- публикация fork, release process и перенос в отдельный репозиторий;
- полная совместимость с неиспользуемой поверхностью upstream.

### Остаточные риски

| ID | Риск | До какого события действует | Наблюдаемость/mitigation | Владелец |
|---|---|---|---|---|
| RISK-001 | Silent half-open Order/Trade нельзя доказать по молчанию; пропущенные факты обнаруживаются catch-up. Account silence также не является transport failure; его freshness истекает по t-50 TTL и не продлевается probe. | Появление broker heartbeat/planned rotation либо иного delivery evidence | Периодический Order/Trade catch-up; Account freshness fail-closed после TTL и live apply ack после восстановления. | T-41/T-50; будущее transport improvement. |
| RISK-002 | При необходимости full reconnect production может оставаться degraded длительно. | Приёмка durable-фазы T-69 и отдельное включение флага | Placement admission закрыт; alert/readiness/exhausted state; local reconnect и auth refresh продолжаются. | T-69 + rollout. |
| RISK-003 | T-41 не гарантирует закрытие позиции без цены и не ограничивает market exposure wall-clock deadline. | Приёмка T-48 | Critical stale-position alert; T-48 независимо исполняет deadline guard. | T-48. |
| RISK-004 | Local fork до публикации сопровождается внутри monorepo. | Отдельная миграция в репозиторий | Стабильный module path, provenance/allowlist и автономный CI nested module. | Будущая задача fork release. |
| RISK-005 | Без полного T-73 нельзя доказать broker/local net consistency. | Приёмка T-73 | Gate остаётся закрытым по принадлежащим T-73 reason keys. | T-73. |

## 6. Инварианты

### REQ-INV-001 — Единственный владелец retry на уровне

Для Local Stream, Auth, Transport, Catch-up и Placement ОБЯЗАН существовать ровно один владелец retry-policy;
ни managed library, ни соседний уровень НЕ ДОЛЖНЫ создавать вложенный цикл того же уровня.

### REQ-INV-002 — Жёсткое generation fencing

После публикации нового auth, transport или subscription generation события, terminal outcomes, leases и
catch-up results предыдущего соответствующего поколения НЕ ДОЛЖНЫ изменять business state, readiness,
freshness или инициировать новый broker RPC.

### REQ-INV-003 — Не более одного mutating RPC на attempt

Один placement attempt ОБЯЗАН инициировать не более одного сетевого `PlaceOrder`; любой исход после начала RPC,
не доказывающий отсутствие side effect, НЕ ДОЛЖЕН автоматически повторяться в T-41.

### REQ-INV-004 — TradingGate не выводится из HTTP readiness

Разрешение dangerous trading capability ОБЯЗАНО определяться внутренним композиционным TradingGate; успешный
`/readyz`, unary probe, auth refresh или открытие stream сами по себе НЕ ДОЛЖНЫ разрешать open placement.

### REQ-INV-005 — Freshness только из валидного evidence

Transport и delivery freshness ОБЯЗАНЫ продлеваться только соответствующим валидным frame/доставкой; replay,
probe, catch-up без live ack и невалидный payload НЕ ДОЛЖНЫ продлевать freshness.

### REQ-INV-006 — Account isolation

Поколения, recovery incidents, catch-up, gate reasons, queues, inventory и наблюдаемость ОБЯЗАНЫ сохранять
account identity; событие одного account НЕ ДОЛЖНО менять состояние другого account.

### REQ-INV-007 — Bounded recovery

Каждая recovery-операция, ожидание сети, queue admission, drain и shutdown ОБЯЗАНЫ иметь конечную границу по
budget/deadline/capacity и прерываться lifecycle cancellation; скрытый бесконечный цикл запрещён.

### REQ-INV-008 — Один активный business source

Для одного stream key business handlers ОБЯЗАНЫ получать события не более чем от одного активированного
subscription generation; make-before-break НЕ ДОЛЖЕН создавать двойную live delivery.

## 7. Функциональные требования

### REQ-FUNC-001 — Managed stream events

Каждая Bar/Order/Trade/Account подписка ОБЯЗАНА предоставлять payload вместе с `ReceivedAt`, auth,
transport и subscription generations; `ReceivedAt` фиксируется после успешного Recv и до application queues.

### REQ-FUNC-002 — Managed stream terminal outcome

Каждая попытка Subscribe/Recv ОБЯЗАНА опубликовать ровно один типизированный terminal outcome для initial
Subscribe error, EOF, remote error, caller cancellation, cutover или shutdown; поглощать исход только логом
запрещено.

### REQ-FUNC-003 — Price idle recovery

Если внутри торговой сессии возраст transport freshness достиг `IdleTimeout`, общий stream символа ОБЯЗАН
начать один bounded local recovery, сохранив owners/subscribers; до границы timeout recovery по молчанию
запрещён.

### REQ-FUNC-004 — Валидность price frame

Price frame продлевает transport freshness только если payload декодирован, соответствует ожидаемым
symbol/timeframe, имеет ненулевой broker timestamp, конечные положительные OHLC и неотрицательный volume;
невалидный frame ОБЯЗАН быть отвергнут без продления freshness.

### REQ-FUNC-005 — Replay price frames

Повторное обновление текущего бара с тем же broker timestamp ДОПУСКАЕТСЯ; bar старше последнего принятого
timestamp ОБЯЗАН считаться replay и НЕ ДОЛЖЕН продлевать freshness или регрессировать watermark.

### REQ-FUNC-006 — Раздельная price freshness

Provider ОБЯЗАН независимо публиковать время последнего валидного принятого bar и последнего успешно
доставленного bar для каждого consumer, чтобы transport stall не смешивался с consumer stall.

### REQ-FUNC-007 — Price gap-fill

После смены price subscription generation provider ОБЯЗАН ограниченно восстановить только завершённые
intervals после последнего доставленного завершённого watermark и монотонно объединить history с
quarantined live data до возврата price readiness.

### REQ-FUNC-008 — Неразрешённый price gap

При превышении deadline/page/horizon/buffer bound gap-fill ОБЯЗАН завершиться как `gap_unresolved`; live
transport может оставаться подключённым, но price readiness и соответствующий TradingGate reason НЕ ДОЛЖНЫ
сниматься.

### REQ-FUNC-009 — Auth refresh semantics

`Unauthenticated` ОБЯЗАН завершать текущую подписку и направляться единому auth coordinator; успешный refresh
создаёт новое auth generation, а затронутые streaming RPC ОБЯЗАНЫ быть созданы заново с новым JWT.

### REQ-FUNC-010 — Silence account-level streams

Отсутствие Order/Trade/Account events внутри или вне торговой сессии НЕ ДОЛЖНО само по себе запускать
reconnect или объявлять подписку healthy; terminal/auth/consumer/correlated transport evidence обрабатывается
независимо от времени сессии.

### REQ-FUNC-011 — Process-wide transport replacement

При включённом full reconnect и подтверждённом условии эскалации manager ОБЯЗАН закрыть new placement
admission, подготовить и проверить N+1, атомарно опубликовать его, fence N и инициировать catch-up N+1;
частично опубликованное поколение запрещено.

### REQ-FUNC-012 — Generation-bound client access

Live-потребитель ОБЯЗАН выполнять unary RPC только через узкую generation-bound capability; сохранённая
capability после callback/cutover ОБЯЗАНА отказать до broker call и НЕ ДОЛЖНА раскрывать raw client,
ClientConn или generated service client.

### REQ-FUNC-013 — Directional gate checks

Open intent ОБЯЗАН пройти TradingGate до создания draft и повторно непосредственно перед `PlaceOrder`;
разрешение ранней проверки НЕ ДОЛЖНО переноситься через последующую деградацию.

### REQ-FUNC-014 — Явный execution intent

Каждый live `ExecutionRequest` ОБЯЗАН содержать явный intent, достаточный для различения open и
risk-reducing close; live graph НЕ ДОЛЖЕН обходить финальную gate-проверку прямым placement-вызовом.

### REQ-FUNC-015 — Risk-reducing close

Stale/reconciliation reason сам по себе НЕ ДОЛЖЕН блокировать доказанный risk-reducing close, но close
разрешается только для совпадающей persisted position при отсутствии несовместимого close/placement in-flight
или `placement_unknown`; остальные position/placement guards сохраняются.

### REQ-FUNC-016 — Field ownership TradingGate

Каждый transport/catch-up/price/account/placement владелец ОБЯЗАН устанавливать и снимать только свои reason
keys; снятие одного reason НЕ ДОЛЖНО стирать причины другого владельца.

### REQ-FUNC-017 — Store-backed critical exposure

Critical `in-session stale price + held position` ОБЯЗАН определяться по account-scoped persisted inventory
статусов `opening/open/closing` с последним успешно прочитанным snapshot как fallback; отсутствие активного
Runner НЕ ДОЛЖНО скрывать exposure.

### REQ-FUNC-018 — Price subscriber isolation

Если очередь одного price consumer заполнена различными intervals и coalesce невозможен, ОБЯЗАН
деградировать только этот consumer с owner notification; общий symbol stream, reader и другие consumers
НЕ ДОЛЖНЫ блокироваться или reconnect-иться.

### REQ-FUNC-019 — Account-level overflow

Order/Trade/Account event НЕ ДОЛЖЕН молча отбрасываться: capacity overflow ОБЯЗАН завершить текущий
subscription generation как `consumer_stall`, сохранить readiness false и запросить единый T-50 catch-up,
не классифицируя событие как transport failure.

### REQ-FUNC-020 — Startup и shutdown ownership

Runtime owner ОБЯЗАН владеть manager, providers, subscribers, catch-up и managed goroutines; partial startup
откатывает созданные ресурсы, а bounded shutdown запрещает новые placement/RPC и завершает ресурсы в порядке,
не допускающем работу после manager drain.

## 8. Состояния и переходы

### REQ-STATE-001 — Managed stream state machine

Managed stream ОБЯЗАН иметь наблюдаемые состояния `NEW`, `RUNNING`, `TERMINAL`, `DRAINING`, `CLOSED`;
неописанный переход ОБЯЗАН завершаться стабильной lifecycle error без создания ресурса.

### REQ-STATE-002 — Start semantics

Первый допустимый `Start` переводит `NEW → RUNNING`; concurrent/repeated `Start` в `RUNNING` является
идемпотентным no-op, а `Start` после `TERMINAL`, `DRAINING` или `CLOSED` ОБЯЗАН вернуть `ErrStreamClosed`.

### REQ-STATE-003 — Close semantics

`Close` до Start, во время Subscribe/Recv/delivery и после terminal outcome ОБЯЗАН быть конкурентно
идемпотентным; истечение его deadline оставляет наблюдаемое `DRAINING/TERMINAL`, но НЕ ДОЛЖНО приводить к
повторному закрытию каналов.

### REQ-STATE-004 — Channel ordering

При terminal transition владелец stream ОБЯЗАН прекратить payload publication, закрыть events channel,
затем опубликовать единственный buffered terminal value и закрыть done channel.

### REQ-STATE-005 — Recovery state machine

Recovery scope ОБЯЗАН иметь состояния `HEALTHY`, `DEGRADED`, `RECOVERING`, `EXHAUSTED`; возврат в `HEALTHY`
разрешён только после относящегося к scope stability/catch-up/freshness evidence.

### REQ-STATE-006 — Transport circuit

После исчерпания full reconnect generation transport circuit ОБЯЗАН перейти в cooldown/open state;
параллельные callers присоединяются к нему и НЕ ДОЛЖНЫ создавать дополнительные clients до разрешённой пробы.

| Объект | Из | Событие | В | Обязательный outcome |
|---|---|---|---|---|
| Managed stream | NEW | Start accepted | RUNNING | Ровно одна attempt goroutine. |
| Managed stream | RUNNING | EOF/error/cancel | TERMINAL | Один terminal outcome; новых payload нет. |
| Managed stream | NEW/RUNNING/TERMINAL | Close | DRAINING/CLOSED | Cancel и bounded wait; повтор безопасен. |
| Managed stream | TERMINAL/CLOSED | Start | без перехода | `ErrStreamClosed`, без нового RPC. |
| Recovery | HEALTHY | First failure | DEGRADED/RECOVERING | Gate/readiness reason установлен. |
| Recovery | RECOVERING | Подтверждённая стабильность | HEALTHY | Budget reset и только принадлежащие reasons сняты. |
| Recovery | RECOVERING | Budget exhausted | EXHAUSTED | Critical outcome; скрытого retry нет. |
| Transport circuit | EXHAUSTED | Cooldown не истёк | OPEN | Callers join/no-op, новый client не создаётся. |

## 9. Конкурентность и порядок событий

### REQ-CONC-001 — Атомарное создание подписки

Concurrent Start/Run одного account/symbol key ОБЯЗАН оставить ровно один зарегистрированный stream;
проигравшие уже созданные resources ОБЯЗАНЫ быть отменены и bounded закрыты.

### REQ-CONC-002 — Auth singleflight

Concurrent `Unauthenticated` одного auth generation ОБЯЗАНЫ расходовать одну refresh operation; waiters
получают один результат и НЕ ДОЛЖНЫ расходовать дополнительные attempts.

### REQ-CONC-003 — Recovery serialization

Auth refresh и transport replacement НЕ ДОЛЖНЫ выполняться как конкурирующие state transitions; запросы во
время активного incident ОБЯЗАНЫ присоединяться либо получить его итог.

### REQ-CONC-004 — Timer fencing

Callback idle timer или recovery completion старого subscription generation НЕ ДОЛЖЕН инициировать
reconnect, сбросить budget или изменить состояние нового generation.

### REQ-CONC-005 — Catch-up singleflight

Singleflight catch-up по ключу `(account,generation)`, follower cancellation и бюджет повторов нормирует
постоянный контракт account-reconciliation: RECON-REQ-006/RECON-AC-006
(`spec/contracts/account-reconciliation/r01.md`); здесь не дублируется.
Task-local дельта: providers и Runner ОБЯЗАНЫ подавать запросы через единственный coordinator T-50 и
НЕ ДОЛЖНЫ запускать параллельные обходы тех же источников в обход coordinator.

### REQ-CONC-006 — Make-before-break ordering

N+1 events ОБЯЗАНЫ оставаться в bounded quarantine до fencing N и применения catch-up; после activation они
сливаются source-specific идемпотентно, а N и N+1 НЕ ДОЛЖНЫ одновременно доставляться business handlers.

### REQ-CONC-007 — Field-level health updates

Параллельные writers health/readiness ОБЯЗАНЫ сохранять изменения независимых fields/reasons; общий
snapshot-mutate-replace НЕ ДОЛЖЕН затирать concurrent update.

### REQ-CONC-008 — Разные consumers и accounts

Медленный consumer или recovery одного account/symbol НЕ ДОЛЖЕН удерживать application lock либо
неограниченно задерживать независимые consumers/accounts; общими могут быть только явно process-wide auth/
transport operations.

| Раннее событие | Позднее событие | Допустимый итог |
|---|---|---|
| Frame N | Публикация N+1 | Frame N, пришедший после cutover, игнорируется. |
| Catch-up result N | Публикация N+1 | Result N не меняет readiness/gate N+1. |
| Order/Trade catch-up N+1 success | Live Account frame N+1 | Order/Trade catch-up завершается отдельно; `account_state_stale` снимается только после live frame apply ack. |
| Live frame N+1 в quarantine | Catch-up N+1 | Frame сливается после catch-up согласно source ordering; до этого business dispatch запрещён. |
| Subscribe accepted | Немедленная ошибка | Attempt не считается стабильным, backoff/budget не сбрасывается. |
| Ранняя gate allow | Последующая деградация | Финальная проверка запрещает open и broker call отсутствует. |

## 10. Данные, persistence и atomicity

### REQ-DATA-001 — Generation identity

Каждый stream event, terminal outcome и catch-up result ОБЯЗАН нести account и применимые auth/transport/
subscription generations как immutable identity, а не извлекать их позднее из mutable current state.

### REQ-DATA-002 — Price merge identity

Единицей дедупликации history/live price является `(account scope, symbol, timeframe, broker timestamp)`;
слияние НЕ ДОЛЖНО повторно доставлять уже подтверждённо обработанный interval.

### REQ-DATA-003 — Source-specific account merge

Order snapshot/state ОБЯЗАН применяться без регресса broker state и cumulative filled quantity, а Trade —
идемпотентно по trade identity; частичное применение НЕ ДОЛЖНО объявляться успешным catch-up.

### REQ-DATA-004 — Order/Trade catch-up result

Catch-up result ОБЯЗАН содержать account, поколения и отдельный read/apply status для Order и Trade sources;
общий catch-up success допустим только после подтверждения применения обоих обязательных источников. Live
Account frame не является read source этого catch-up и подтверждается отдельным apply ack по REQ-DATA-005.

### REQ-DATA-005 — Live account freshness

Generation lock, apply ack и Fresh-семантика account frame нормированы постоянным контрактом
account-reconciliation: RECON-REQ-005/RECON-AC-005 (`spec/contracts/account-reconciliation/r01.md`);
здесь не дублируются.
Task-local дельта: после generation change Account freshness остаётся stale до успешного применения
валидного live Account frame текущего generation; unary `AccountService.GetAccount` не вызывается как
catch-up source и не снимает этот reason; apply ack live frame предоставляется canonical t-35 reducer.
Публикация production generation identity — отдельная дельта REQ-REC-010.

### REQ-DATA-006 — Placement crash boundary

До durable T-69 ошибка/timeout/cancel после начала `PlaceOrder` ОБЯЗАНА сохраняться как недоказанный исход
текущего процесса: она НЕ ДОЛЖНА преобразовываться в `Success:false` либо разрешение retry.

## 11. Restart, recovery, replay и late events

### REQ-REC-001 — Local stream recovery

Channel close, `Unavailable`, `Internal`, transport reset или price idle evidence ОБЯЗАНЫ сначала использовать
bounded local resubscribe с текущими auth/transport generations, если error classification это допускает.

### REQ-REC-002 — Stability confirmation

Local/auth recovery НЕ ДОЛЖЕН сбрасывать attempts после одного accepted Subscribe; стабильность требует
первого валидного frame либо для законно молчащего Order/Trade stream — успешного bounded probe и
Order/Trade catch-up при открытом stream в течение `StabilityWindow`. Для Account успешный probe может
подтвердить только transport stability; отсутствие live frame сохраняет `account_state_stale` до его apply
ack, а unary `GetAccount` не используется для catch-up.

### REQ-REC-003 — Auth recovery

Успешный JWT refresh ОБЯЗАН пересоздать все затронутые account-level streams, при необходимости stale price
stream, и инициировать один Order/Trade catch-up; auth readiness до его завершения остаётся false. Account
freshness остаётся отдельным обязательством до live frame apply ack текущего generation.

### REQ-REC-004 — Catch-up orchestration

После запуска нового Order/Trade/Account generation T-41 ОБЯЗАНА вызвать единственный coordinator T-50 для
Order/Trade catch-up и сохранить соответствующий transport/catch-up reason до apply-ack актуального
generation. Account freshness reason снимается отдельно только по live Account frame apply ack текущего
generation; Order/Trade catch-up ack не снимает его.

### REQ-REC-005 — Повторяемость catch-up

Bounded повтор failed source и запрет необратимой пометки «выполнен» после первой ошибки нормирует
постоянный контракт account-reconciliation: RECON-REQ-006/RECON-AC-006
(`spec/contracts/account-reconciliation/r01.md`); здесь не дублируется.
Task-local дельта: повтор выполняется только через coordinator T-50 (REQ-CONC-005); отсутствующий или
неуспешно применённый Account frame оставляет account freshness stale и не заменяется unary read.

### REQ-REC-006 — Probe не является recovery evidence данных

Успешный control unary RPC ДОПУСКАЕТСЯ как transport stability evidence, но НЕ ДОЛЖЕН применять business
payload, обновлять account/price freshness или сам по себе открывать TradingGate.

### REQ-REC-007 — Production barrier full reconnect

При `FullReconnectEnabled=false` условие process-wide replacement ОБЯЗАНО закрыть placement admission и
перевести manager в degraded/exhausted без создания N+1 и автоматического закрытия старого ClientConn;
local resubscribe и auth refresh остаются доступны.

### REQ-REC-008 — Enabled full reconnect

При явно включённом механизме replacement ОБЯЗАН учитывать in-flight read-only и placement раздельно,
запретить новые leases N, активировать N+1 через barrier и завершить streams/context/ClientConn N в bounded
порядке; незавершённый placement НЕ ДОЛЖЕН автоматически отменяться или повторяться.

### REQ-REC-009 — Process restart boundary

Process restart очищает только process-local incidents, generations, timers и queues; persisted positions/
orders/trades остаются источником recovery, а разрешение open требует повторного актуального catch-up/
freshness evidence.

### REQ-REC-010 — Runtime publication generation identity и запуск T-50

Production runtime ОБЯЗАН иметь одного generation publisher, связанного с фактическим auth manager,
transport manager и владельцами account subscriptions. До запуска Account stream publisher ОБЯЗАН передать
RobotProcess и всем трём account boundaries (stream adapter, canonical reducer и catch-up coordinator)
начальную полную identity; отсутствие publisher или ещё не опубликованная identity ОБЯЗАНЫ оставлять account
freshness и readiness закрытыми.

Все три generation counter ОБЯЗАНЫ начинаться с ненулевого значения; `0` зарезервирован как uninitialized.
Consumer НЕ ДОЛЖЕН считать default/нулевую identity валидной current identity.

Успешная смена credentials увеличивает auth generation; замена client/ClientConn увеличивает transport
generation; каждое новое account stream handle, включая local resubscribe, получает новую subscription
generation. Publisher ОБЯЗАН атомарно опубликовать новый snapshot до допуска кадров нового handle. Каждый
handle фиксирует snapshot при открытии и прикладывает его ко всем кадрам/terminal outcomes; поздний кадр
старого handle не перечитывает текущую identity и не может получить новое поколение.

Startup и каждый recovery incident от Order/Trade/Account stream loss/overflow либо auth/transport/subscription
cutover ОБЯЗАНЫ инициировать один T-50 coordinator call для соответствующей полной identity; дублирующие
signals одного incident должны coalesce в один вызов. T-41 ОБЯЗАНА проверить identity после catch-up до снятия
причин degraded; Order/Trade apply acknowledgement не заменяет live Account frame apply ack. Старое поколение,
отсутствующий publisher, ошибка публикации или гонка cutover ОБЯЗАНЫ завершаться fail-closed без допуска
старого результата к readiness.

## 12. Ошибки, retry, cancellation и escalation

### REQ-ERR-001 — `Unauthenticated`

Первый `Unauthenticated` текущего auth generation ОБЯЗАН эскалировать в общий auth recovery без local retry со
старым JWT; повтор после refresh завершается terminal auth incident либо одной разрешённой transport
эскалацией в общем budget.

### REQ-ERR-002 — Transient transport errors

`Unavailable`, transport reset и допустимый `Internal` ОБЯЗАНЫ использовать local budget, а в process-wide
reconnect эскалируются только при неуспешном bounded probe той же service family либо коррелированном отказе
нескольких families.

### REQ-ERR-003 — Deadline ownership

`DeadlineExceeded` ОБЯЗАН классифицироваться по владельцу истёкшего deadline; истечение process/shutdown
context НЕ ДОЛЖНО считаться broker failure либо запускать recovery.

### REQ-ERR-004 — Ожидаемая cancellation

`Canceled`/`context.Canceled` вследствие caller cancel, cutover или shutdown ОБЯЗАН завершать попытку без
WARN/ERROR и без нового retry.

### REQ-ERR-005 — Terminal/configuration errors

`NotFound`, `InvalidArgument` и `PermissionDenied` ОБЯЗАНЫ завершаться terminal/configuration incident без
сетевого retry; readiness/gate остаются degraded до исправления конфигурации или нового operator action.

### REQ-ERR-006 — Unknown error

Пустой/неразобранный `Unknown` ДОПУСКАЕТ только bounded transient retry в текущем budget, после чего ОБЯЗАН
дать диагностический terminal outcome, а не бесконечный цикл.

### REQ-ERR-007 — Auth service unavailable

Transient failure `AuthService.Auth` ОБЯЗАН использовать один process-wide capped backoff с jitter; новые
auth failures присоединяются, cancellation немедленно прекращает ожидание, exhaustion создаёт один critical
outcome и НЕ ДОЛЖНО возвращать streams к старому JWT.

### REQ-ERR-008 — Consumer stall classification

Queue/handler timeout ОБЯЗАН классифицироваться как consumer stall, а не transport failure; он НЕ ДОЛЖЕН
сам по себе запускать auth refresh или full reconnect.

### REQ-ERR-009 — Schedule unavailable

При ошибке schedule checker price idle policy ОБЯЗАНА fail-safe считать сессию открытой, публиковать отдельную
причину деградации и выполнять bounded recovery; каждый timer tick НЕ ДОЛЖЕН создавать независимый retry.

### REQ-ERR-010 — Close timeout

Если bounded Close/rollback/shutdown не завершился к deadline, runtime ОБЯЗАН вернуть агрегированный
наблюдаемый terminal outcome и оставить admission закрытым; принудительное повторное закрытие channel либо
новый broker RPC после drain запрещены.

| Класс | Владелец retry | Terminal/degraded effect | Re-arm |
|---|---|---|---|
| Unauthenticated | Auth manager | Auth/catch-up reasons; terminal после budget | New auth generation + streams + catch-up. |
| Unavailable/reset/Internal | Stream provider, затем transport manager | Local degraded; возможно exhausted | Stability evidence текущего/new transport. |
| Caller/shutdown cancel | Нет | Штатное terminal завершение | Новый отдельно созданный lifecycle. |
| InvalidArgument/PermissionDenied/NotFound | Нет | Configuration incident | Исправление конфигурации/operator action. |
| Consumer stall | Delivery owner | Consumer либо subscription degraded | Reattach/gap-fill или catch-up. |
| Gap unresolved | Price recovery | Price readiness/gate closed | Новый bounded gap-fill с достаточным evidence. |
| Placement outcome unknown | Нет в T-41 | Admission degraded; no retry | Durable T-69 reconciliation. |

### Требуемые ревизии доменных контрактов (будущая дельта, не действующая норма)

Дельта T-41 отменяет/сужает пункты действующих кандидатов доменных контрактов. Оформляется как требование
к их будущим ревизиям по независимому SPEC-03, а не как уже внесённая норма; до публикации таких ревизий
кандидаты остаются действующими по переходному правилу методики, а противоречие при реализации разрешается
в пользу требований T-41:

- TRANSPORT-REQ-001 (`spec/contracts/broker-transport/r01.md`) нормирует generic unary auth retry
  (`RetryUnauthenticated`) без исключения для mutating RPC. T-41 (REQ-INV-003, REQ-ERR-001, REQ-DATA-006)
  запрещает generic retry для mutating `PlaceOrder`: auth retry допустим только для read-only unary,
  а исход после начала mutating RPC не повторяется автоматически.
- ORDERS-REQ-001 / ORDERS-L-001 (`spec/contracts/order-management/r01.md`) фиксируют `PlaceRetry` как
  текущее поведение-дефект (L-001). T-41 удаляет `PlaceRetry` из live-path (CON-ERR-002, AC-ERR-011);
  будущая ревизия order-management обязана описывать placement без close retry.

## 13. Конфигурация и граничные значения

### REQ-CONF-001 — Разделённые recovery policies

Конфигурация ОБЯЗАНА раздельно задавать Local Stream, Auth и Transport recovery budgets; один набор значений
НЕ ДОЛЖЕН неявно управлять несколькими уровнями.

### REQ-CONF-002 — Полнота budget

Каждый recovery policy ОБЯЗАН иметь конечные `max_attempts`, общий deadline, operation timeout, initial/cap
backoff и stability window; transport policy дополнительно имеет correlation window и circuit cooldown.

### REQ-CONF-003 — Zero/negative semantics

Zero/negative production value ОБЯЗАН либо однозначно отключать документированный уровень, либо отклоняться
startup validation; значение НЕ ДОЛЖНО означать случайный бесконечный retry.

### REQ-CONF-004 — Backward compatibility конфигурации

Отсутствующие новые поля ОБЯЗАНЫ получать один документированный безопасный default; inconsistent значения,
включая `max < initial`, non-positive timeout и unbounded queue, отклоняются до live startup.

### REQ-CONF-005 — Full reconnect default

До подтверждённой durable-фазы T-69 production default и production-конфигурация ОБЯЗАНЫ иметь
`FullReconnectEnabled=false`; включение требует отдельного rollout change.

### REQ-CONF-006 — Queue bounds

Price и Order/Trade/Account delivery ОБЯЗАНЫ иметь валидируемые capacity, high-watermark, enqueue и callback
timeouts; отсутствующее значение НЕ ДОЛЖНО создавать unbounded queue или wait.

### REQ-CONF-007 — Price staleness consistency

`IdleTimeout` и health price staleness threshold ОБЯЗАНЫ иметь единый источник либо startup validation,
исключающий противоречивые оценки одного возраста.

### REQ-TIME-001 — Idle boundary

Price stream считается idle ровно при `age >= IdleTimeout`; при `< IdleTimeout` recovery по молчанию
запрещён, а равенство порогу ОБЯЗАНО давать тот же результат независимо от timer scheduling jitter.

### REQ-TIME-002 — Session intervals

Торговые интервалы ОБЯЗАНЫ иметь семантику `[start, end)` в timezone расписания: в `start` сессия открыта,
в `end` закрыта; checker пересчитывает состояние для переданного `now`, а не кэширует готовый bool.

### REQ-TIME-003 — `ActiveFrom` и `ValidUntil`

Session result ОБЯЗАН предоставлять начало текущего активного интервала и ближайшую границу валидности;
после `ValidUntil` старый result НЕ ДОЛЖЕН использоваться без пересчёта.

### REQ-TIME-004 — Открытие после паузы

После ночи или внутридневного перерыва freshness age ОБЯЗАН отсчитываться от максимума `ActiveFrom`, времени
старта подписки и последнего валидного receive; reconnect из-за бара прошлой сессии раньше полного
`IdleTimeout` запрещён.

### REQ-TIME-005 — Gap-fill bounds

Gap-fill ОБЯЗАН иметь конечные deadline, page count, horizon и live quarantine capacity; при отсутствии
watermark используется bounded bootstrap, а не загрузка неограниченной истории.

## 14. Наблюдаемость

### REQ-OBS-001 — Recovery transition logs

Один incident ОБЯЗАН давать один WARN начала, DEBUG/metrics для промежуточных attempts, один INFO recovery
либо один ERROR exhaustion/terminal configuration и rate-limited summary продолжения; одна физическая ошибка
НЕ ДОЛЖНА дублироваться слоями.

### REQ-OBS-002 — Log context и redaction

Recovery log ОБЯЗАН содержать incident scope, account/symbol, gRPC code, применимые generations, attempt,
next retry, duration и outcome, но НЕ ДОЛЖЕН содержать JWT, API key или secret-derived values.

### REQ-OBS-003 — Recovery state metric

Recovery state ОБЯЗАН публиковаться как one-hot gauge конечного набора `healthy|degraded|recovering|exhausted`;
при переходе предыдущая series обнуляется, а удалённый owner очищает принадлежащие series.

### REQ-OBS-004 — Attempts и generations

Наблюдаемость ОБЯЗАНА раздельно отражать recovery attempts по scope/reason и текущие auth/transport/
subscription generations без high-cardinality identifiers.

### REQ-OBS-005 — Price receive/delivery

Для price stream ОБЯЗАНЫ быть доступны last received и last delivered timestamps, idle timeout count и
per-consumer queue depth/age/handler duration, позволяющие различить transport и consumer stall.

### REQ-OBS-006 — Readiness lifecycle

Process readiness ОБЯЗАНА становиться false на active recovery/exhaustion и после grace при in-session stale
held position; re-arm допускается только после соответствующих актуальных recovery/catch-up/freshness ack.

### REQ-OBS-007 — Critical stale exposure

Состояние `held position + in-session stale price` ОБЯЗАНО создавать alertable signal с account, bounded
robot identity, symbol, position и age; deadline/overdue сигнал T-48 остаётся отдельным.

### REQ-OBS-008 — Metric cardinality и совместимость

Во всех новых Vec metrics `account` ОБЯЗАН быть первым dynamic label; consumer имеет bounded identity, а
incident/request/order/run ID и error text запрещены как labels. Изменение существующего label set требует
нового metric name и синхронной миграции dashboard/alert consumer.

## 15. Security, trust boundaries и account isolation

### REQ-SEC-001 — Credential boundary

API key и JWT ОБЯЗАНЫ оставаться внутри auth/client boundary; client view, events, errors, logs и metrics НЕ
ДОЛЖНЫ раскрывать credentials или давать потребителю возможность подменить их.

### REQ-SEC-002 — Account authorization

Каждый account-scoped stream, unary RPC, catch-up и placement ОБЯЗАН использовать account identity
активного capability; несоответствие account/environment завершается fail-closed до broker side effect.

### REQ-SEC-003 — Untrusted broker payload

Broker payload ОБЯЗАН пройти structural и domain validation до freshness/gate/apply effects; nil,
неполный или несогласованный payload НЕ ДОЛЖЕН улучшать health либо readiness.

### REQ-SEC-004 — Missing credentials

Отсутствующий/невалидный API key или невозможность подтвердить auth ОБЯЗАНЫ завершить startup/recovery как
configuration/auth incident с закрытыми placement admission и TradingGate, без retry с пустыми credentials.

## 16. Производительность, backpressure и ресурсы

### REQ-NFR-001 — Bounded goroutine lifecycle

Каждый stream, refresher, recovery incident, queue worker и timer ОБЯЗАН принадлежать lifecycle owner и
завершаться при Close/cancel; repeated recovery НЕ ДОЛЖЕН давать неограниченный рост goroutines/resources.

### REQ-NFR-002 — Price coalescing limit

Price queue ДОПУСКАЕТ вытеснение только более старого update того же текущего interval; разные intervals НЕ
ДОЛЖНЫ молча coalesce/drop, а исчерпание capacity даёт bounded consumer stall.

### REQ-NFR-003 — Non-dropping account delivery

Order/Trade/Account queues ОБЯЗАНЫ быть bounded, но capacity pressure НЕ ДОЛЖНО приводить к silent loss;
subscription termination и catch-up являются обязательным outcome.

### REQ-NFR-004 — Hot-path isolation

Stream Recv/dispatch НЕ ДОЛЖЕН неограниченно ждать consumer handler, сетевой recovery или store I/O;
bounded handoff сохраняет progress независимых subscribers.

### REQ-NFR-005 — Retry storm prevention

Backoff ОБЯЗАН иметь cap, jitter и общий operation deadline; full reconnect circuit и singleflight ОБЯЗАНЫ
ограничивать создание clients, Auth requests и stream subscriptions при длительном отказе.

### REQ-NFR-006 — Bounded in-memory state

Maps generations/incidents/owners, quarantine buffers и metric series ОБЯЗАНЫ очищаться после owner removal/
terminal lifecycle и НЕ ДОЛЖНЫ расти от завершённых incidents либо stale generations.

### REQ-NFR-007 — Bounded shutdown

Shutdown/rollback ОБЯЗАН завершаться к переданному deadline даже при зависшем consumer/Recv; ожидание
goroutine под shared state lock запрещено как наблюдаемый источник взаимной блокировки.

## 17. Совместимость и влияние на потребителей

### REQ-COMP-001 — Module identity

Локальный nested module ОБЯЗАН иметь path `github.com/victor-diditskiy/go-finam-grpc`, package name `finam`
и подключаться root module локальной заменой до его отдельной публикации.

### REQ-COMP-002 — Selective supported surface

Fork ОБЯЗАН поддерживать только фактически используемые Client/Auth/options/lifecycle, unary MarketData/
Orders/Account/Asset API, типы и Bar/Order/Trade/Account streams; неиспользуемые Quote/OrderBook/OrderTrade,
examples и прочая upstream surface НЕ ДОЛЖНЫ считаться поддерживаемым контрактом.

### REQ-COMP-003 — Legacy migration boundary

Используемые legacy constructors/options/unary access/stream constructors ДОПУСКАЮТСЯ только для compile-
совместимой поэтапной миграции и offline entrypoints; финальный managed live graph ОБЯЗАН использовать
managed constructors и НЕ ДОЛЖЕН удерживать raw/generated clients.

### REQ-COMP-004 — Автономность модуля

Nested module НЕ ДОЛЖЕН импортировать packages микросервиса или содержать trading/readiness/retry-budget
policy приложения; его перенос в одноимённый repository не должен требовать смены import path/API.

### REQ-COMP-005 — Provenance и selective sync

Fork ОБЯЗАН сохранять исходную MIT license, upstream URL/base tag-or-commit/last checked release, allowlist
перенесённых files/symbols и журнал fork changes; upstream update НЕ ДОЛЖЕН расширять surface за allowlist
без нового фактического consumer.

### REQ-COMP-006 — Nested build boundary

Root и nested modules ОБЯЗАНЫ независимо проходить свои build/verification commands; успешная root-only
проверка НЕ ДОЛЖНА считаться evidence корректности nested module.

### REQ-COMP-007 — Миграция всех live consumers

Price, Order/Trade/Account adapters, placement, DI/runtime и auth refresh ОБЯЗАНЫ перейти под manager boundary;
ни один live consumer НЕ ДОЛЖЕН сохранить самостоятельный client/refresher/reconnect owner.

### REQ-COMP-008 — Сохранение соседних контрактов

T-41 НЕ ДОЛЖНА изменять ownership T-48/T-50/T-69/T-73: close deadline принадлежит T-48, Account read/freshness
— T-50, broker/local net consistency — T-73, placement outcome — T-69; recovery предоставляет generations,
loss evidence и вызовы coordinator.

### REQ-COMP-009 — Поведение account streams вне сессии

Order/Trade/Account subscriptions ОБЯЗАНЫ оставаться активными вне основной сессии для late fills/state;
auth/terminal recovery сохраняется, а absence events остаётся допустимым.

### REQ-COMP-010 — Account identity prerequisite

Account-scoped persisted inventory и производные от него gate, readiness, alert или close-authorization
effects ОБЯЗАНЫ использовать завершённый schema/store/query contract ранней части T-63, в котором
принадлежность robot и position к account является persisted и проверяемой. Эти effects НЕ ДОЛЖНЫ быть
реализованы, включены или приняты до выполнения зависимости и НЕ ДОЛЖНЫ использовать вместо неё global
`FINAM_ACCOUNT_ID`, robot-only lookup либо допущение «один account на DB».

## 18. Документация и эксплуатация

### REQ-DOC-001 — Operator recovery contract

Документация ОБЯЗАНА различать local/auth/full recovery, terminal failure, consumer stall, недоказанный silent
hang, `gap_unresolved`, production-off full reconnect и действия оператора для exhausted/configuration state.

### REQ-DOC-002 — Fork maintenance contract

Документация fork ОБЯЗАНА описывать supported surface, добавление нового метода только по consumer need,
selective upstream sync и последующий перенос без обещания полной upstream compatibility.

### REQ-DOC-003 — Обновление domain skill

После реализации и финальной верификации T-41, но до COMPLETE, `.claude/skills/domain/finam-grpc-client.md`
ОБЯЗАН быть обновлён по skill-builder flow и описывать только фактически подтверждённые interfaces/lifecycle.

### REQ-DOC-004 — Согласованность skill

Обновлённый skill ОБЯЗАН различать JWT refresh, streaming RPC recreation и ClientConn replacement, описывать
три generations, retry ownership, catch-up/fencing, local fork и redaction; он НЕ ДОЛЖЕН противоречить skills
price-provider, order-management и robot-supervisor либо называть старый upstream runtime-реализацией.

## 19. Зависимости и порядок поставки

- T-41 потребляет существующие contracts price/order/trade/account providers и поглощает T-49.
- До реализации и приёмки account-scoped persisted inventory, critical stale exposure, производных gate,
  readiness, alert и close-authorization effects ОБЯЗАНА завершиться ранняя schema/store/query часть T-63:
  persisted account identity robots/positions, integrity/backfill и account-filtered held-position lookup.
  Остальной transport/fork scope T-41 не обязан ждать полного завершения T-63.
- Migration/backfill/integrity и базовый account-scoped position store contract остаются scope T-63; T-41
  потребляет их и НЕ ДОЛЖНА создавать competing migration или fallback на process-global account.
- Для production-интеграции recovery T-41 требуется ранний account catch-up coordinator T-50; полный
  net/watermark scope T-73 не является предпосылкой managed lifecycle.
- T-48 может развиваться независимо и позднее потребляет восстановление price и directional close gate.
- T-69 не блокирует реализацию full reconnect, но блокирует его production enablement; unsafe generic
  placement retry устраняется уже в T-41.
- T-36/T-50 потребляют generation/loss evidence; transport success не заменяет их freshness/consistency.
- Публикация local fork и удаление local replace выполняются только отдельной будущей задачей.

## 20. Трассировка источников

| Источник/ID | Тип | Пункт/проблема | Покрытие | Статус |
|---|---|---|---|---|
| proposal: постановка и инцидент / EVD-001—003 | baseline/target | Stale Bar stream, общий symbol stream, consumer stall | REQ-FUNC-003—008, REQ-FUNC-018, REQ-OBS-005—007 | покрыто |
| proposal §1 | target | Session-aware idle, valid/replay bar, gap-fill | REQ-FUNC-003—008, REQ-TIME-001—005 | покрыто |
| proposal §1.1 | target | JWT refresh не меняет открытый RPC | REQ-FUNC-009, REQ-REC-003, REQ-ERR-001/007 | покрыто |
| proposal §1.2 | target/decision | Client generation replacement, fencing, placement boundary | REQ-INV-002/003, REQ-FUNC-011/012, REQ-REC-007/008 | покрыто |
| proposal §1.3 | target/decision | Selective fork, managed lifecycle и provenance | REQ-FUNC-001/002, REQ-STATE-001—004, REQ-COMP-001—006 | покрыто |
| proposal §1.4 | target | Process-wide auth recovery и account streams вне сессии | REQ-FUNC-009/010, REQ-CONC-002/003, REQ-COMP-009 | покрыто |
| proposal §1.5 | target | Retry ownership, stability, backpressure | REQ-INV-001/007, REQ-REC-001/002, REQ-ERR-001—010, REQ-NFR-001—007 | покрыто |
| proposal §2 | dependency/target | T-50 catch-up и activation barrier | REQ-CONC-005/006, REQ-DATA-003—005, REQ-REC-004—006 | покрыто |
| proposal §2.1 | target | Directional TradingGate и Intent | REQ-FUNC-013—017, REQ-INV-004 | покрыто |
| proposal §3 | target | Transition logs и suppression | REQ-OBS-001/002/004 | покрыто |
| proposal §4/4.1 | target | Readiness, metrics, inventory, startup/shutdown | REQ-FUNC-017/020, REQ-OBS-003—008, REQ-NFR-007 | покрыто |
| T41-R01 / EVD-006 | review | Финальная исполнимая gate boundary | REQ-FUNC-013—016 | покрыто |
| T41-R02 / EVD-007 / D2 | review/decision | Unsafe mutating retry | REQ-INV-003, REQ-DATA-006, REQ-CONF-005 | покрыто |
| T41-R03 / EVD-010 | review | Causal activation barrier account | REQ-CONC-006, REQ-DATA-004/005 | покрыто |
| T41-R04 / EVD-008 | review | Session opening false reconnect | REQ-TIME-001—004, REQ-ERR-009 | покрыто |
| T41-R05 / EVD-009 / D1 | review/decision | Silent half-open account streams | REQ-FUNC-010, RISK-001 | покрыто с остаточным риском |
| T41-R06 / EVD-004 | review | Managed lifecycle ambiguity/deadlock | REQ-FUNC-002, REQ-STATE-001—004, REQ-ERR-010 | покрыто |
| T41-R07 / EVD-005 | review | ClientView retention/fencing | REQ-INV-002, REQ-FUNC-012, REQ-COMP-007 | покрыто |
| T41-R08 / EVD-011 | review | Startup/shutdown ownership | REQ-FUNC-020, REQ-NFR-001/007 | покрыто |
| T41-R09 / EVD-012 | review | Nested module build wiring | REQ-COMP-001—006 | покрыто |
| T41-R10 / EVD-003 | review | Price backpressure across intervals | REQ-FUNC-018, REQ-NFR-002/004 | покрыто |
| T41-R11 | review | Gap-fill bounds/merge | REQ-FUNC-007/008, REQ-DATA-002, REQ-TIME-005 | покрыто |
| T41-R12 | review | Multiplicative retry budgets | REQ-INV-001/007, REQ-CONF-001—004, REQ-NFR-005 | покрыто |
| T41-R13 / EVD-013 | review | Readiness writers и persisted inventory | REQ-FUNC-016/017, REQ-CONC-007, REQ-OBS-006/007 | покрыто |
| T41-R14 | review | State metric/consumer identity | REQ-OBS-003—005/008 | покрыто |
| T41-R15 / DEC-008 | review/decision | Обязательное обновление skill | REQ-DOC-003/004 | покрыто |
| architectural BLOCKER-001 / EVD-015 / DEC-009 | baseline/decision/dependency | Persisted inventory не имеет account identity; выбран ранний prerequisite T-63 без переноса migration в T-41 | REQ-INV-006, REQ-FUNC-017, REQ-OBS-007, REQ-SEC-002, REQ-COMP-010 | покрыто; consumed T-63 constraints r10 («ГОТОВО К ВЕРИФИКАЦИИ»); реализация T-63 в рабочем дереве частичная, PASS не заявлен |
| T-48 | outside scope | Deadline и обязательное закрытие | RISK-003, REQ-COMP-008 | deferred владельцу |
| T-50 | dependency/outside scope | Order/Trade catch-up implementation и Account read/freshness | REQ-REC-004—006, REQ-REC-010, RISK-001 | runtime publisher/trigger и production integration проверяются AC-REC-011 |
| T-73 | dependency/outside scope | Broker/local net consistency, watermark и net gate | RISK-005 | Open gate остаётся закрытым до доказанной net-сверки |
| T-69 | dependency/outside scope | Durable unknown outcome и safe retry | REQ-INV-003, REQ-REC-007/008, RISK-002 | barrier покрыт; durable scope deferred |
| T-49 | absorbed scope | Reconnect ownership/lifecycle | REQ-INV-001, REQ-STATE-001—006 | поглощено T-41 |
| T-63 | prerequisite/outside scope | Persisted account identity robots/positions, backfill/integrity и account-filtered held inventory query | REQ-COMP-010; REQ-INV-006, REQ-FUNC-017, REQ-OBS-007, REQ-SEC-002 | ранняя зависимость принята; implementation остаётся владельцу T-63 |

## 21. Профиль полноты

| Аспект | Применим | Где покрыт / почему N/A |
|---|---|---|
| State/lifecycle | да | REQ-STATE-001—006, REQ-FUNC-020, REQ-REC-010 |
| Границы | да | REQ-CONF-003/004/006, REQ-TIME-001—005, REQ-FUNC-004/008 |
| Concurrency/ordering | да | REQ-CONC-001—008, REQ-REC-010 и event-order matrix |
| Persistence/replay | да | REQ-DATA-001—006, REQ-REC-009/010 |
| Errors/retry/cancellation | да | REQ-ERR-001—010, REQ-REC-010 и error outcome table |
| Config/time | да | REQ-CONF-001—007, REQ-TIME-001—005 |
| Observability | да | REQ-OBS-001—008 |
| Security/trust/account isolation | да | REQ-INV-006, REQ-SEC-001—004 |
| Performance/backpressure/resources | да | REQ-NFR-001—007, REQ-FUNC-018/019 |
| Consumers/docs/operations | да | REQ-COMP-001—010, REQ-DOC-001—004 |

## 22. Открытые вопросы

- Владелец session checker (ADR-006, interval-based checker) не назначен картой доменов: кандидаты —
  `reference-data` (торговый календарь/расписание) и `robot-lifecycle` (supervisor health/readiness).
  Решение требуется до/в SPEC-03; до него package `internal/trading_robot/session` остаётся task-local
  обязанностью T-41, без переноса в доменный контракт.
- Владелец пакета TradingGate (ADR-005, композитный gate) не определён картой доменов: admission-часть
  частично пересекается с `risk-admission`, при этом reason keys transport/catch-up/price/account
  распределены по владельцам корректно (REQ-FUNC-016). Решение о владельце пакета требуется до/в SPEC-03.
- Дельта к действующим кандидатам доменных контрактов broker-transport (TRANSPORT-REQ-001) и
  order-management (ORDERS-REQ-001/L-001) ожидает независимого SPEC-03 — см. раздел 12.

## 23. Область изменений

- Домены этого сервиса: local Finam client module; DI/runtime lifecycle; Bar/Order/Trade/Account streaming;
  auth/transport recovery; price delivery/history/session schedule; account catch-up integration; placement
  boundary; TradingGate; health/readiness/metrics/logging; operator/project documentation и domain skill.
- Внутренние task dependencies: ранняя schema/store/query часть T-63 перед account-scoped inventory effects;
  contracts T-48/T-50/T-69 сохраняют указанное ownership.
- Внешние зависимости: Finam gRPC API как trust boundary/upstream source. Изменение Finam backend или других
  сервисов не требуется.
