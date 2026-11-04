# Требования: Восстановление потоков и транспорта Finam (T-41)

Статус: DELTA ДОБАВЛЕНА; ТРЕБУЕТ НЕЗАВИСИМОГО SPEC-03
Ревизия: 16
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
История r4: REQ-REC-010 конкретизирует runtime-публикацию полной generation identity в t-50 и trigger catch-up; предыдущие решения сохранены.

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
| EVD-013 | Whole-snapshot health updates требуют проверки каждого writer; `SetSupervisorAlive` уже включён в HEAD и обновляет поле отдельно. | `internal/monitoring/health_registry.go`; T-50 status/final-verification | Это сохранённый baseline, не незавершённый WIP; runtime повторно не проверялся. |
| EVD-014 | `ReconcileFromTradesForCatchUp` без `sync.Once`, coordinator и production source wiring уже входят в HEAD b6cecce; legacy entrypoint по-прежнему отдельный. | `internal/trading_robot/position/trade_recovery.go:65`; `internal/trading_robot/account_reconciler/coordinator.go`; T-50 status/final-verification | T-50 COMPLETE; runtime publisher T-41, scheduler и TTL из этого факта не следуют. Source effects не fenced одной проверкой returned result. |
| EVD-015 | Account identity и `GetHeldPositionsByAccount` включены в HEAD b6cecce; T-63 final-verification r5 имеет «ГОТОВО К ПРИЁМКЕ», status COMPLETE. | `internal/store/position_store.go:405`; `migrations/20261001000001_t63_account_identity.sql`; `spec/backlog/t-63. account-identity-scoping/final-verification.md` | Prerequisite поставлен в код/spec; это не новая runtime-проверка и не подтверждение схемы рабочей БД. T-41 проверяет своего inventory consumer и не повторяет migration/backfill. |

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

Принятые DEC-001…010 сохраняются. Новые неопределённости границ перечислены в §22 и повторном review от 2026-10-11; они не являются принятыми решениями. Ограничения внешнего API отражены как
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
| RISK-001 | Silent half-open Order/Trade нельзя доказать по молчанию; пропущенные факты обнаруживаются catch-up. Account silence также не является transport failure; его freshness должна истекать по policy TTL и не продлевается probe; механизм T-41 определён REQ-REC-012. | Появление broker heartbeat/planned rotation либо иного delivery evidence | Периодический Order/Trade catch-up; Account freshness fail-closed после TTL и live apply ack после восстановления. | T-41/T-50; будущее transport improvement. |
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

N+1 events ОБЯЗАНЫ оставаться в bounded quarantine до fencing N и применения Order/Trade catch-up.
Затем разрешается source-specific merge и dispatch N+1 при ещё закрытом open-gate; live Account frame
может пройти canonical reducer и получить apply ack. Возврат readiness/open — отдельная, последняя
граница после обязательных ack. Ожидать Account apply ack при запрещённом Account dispatch нельзя.
N и N+1 НЕ ДОЛЖНЫ одновременно доставляться business handlers.

Уточнение неуспешной ветки: если Order/Trade catch-up вернул incomplete/error, требуемое применение не
считается завершённым и quarantine не снимается по timeout. Ожидание ограничено общим budget/capacity;
исчерпание завершает recovery наблюдаемым degraded outcome без открытия gate и без бесконечного роста
буфера. Следующая попытка принадлежит прежнему owner/budget. Разрешение live dispatch для лечения
неполного catch-up потребовало бы отдельной дельты поведения и здесь не вводится.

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
Подтверждение приёма в queue, обработки consumer и размещения заявки — разные исходы. Для watermark
обработки нужен ack именно consumer processing/dedup; `void SendPrice` и enqueue его не заменяют.
Ack ссылается на конкретные consumer incarnation, generation и interval. Ack старого/отцепленного
consumer не продвигает watermark нового. Timeout ожидания ack означает неизвестный исход, а не
разрешение повторно вызвать стратегию или broker RPC; сохраняются правила существующего торгового пути.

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

Уточнение границы apply: проверка identity только после возврата source callback не обеспечивает
REQ-INV-002. Cutover ОБЯЗАН быть сериализован с допуском Order/Trade business apply и его незавершёнными
effects; old source, задержанный между read и apply, не получает разрешение примениться после fencing.
Начало cutover закрывает допуск новых apply N, но не объявляет уже начатую запись завершённой.
Атомарная публикация N+1 как current разрешена только после завершения допущенных business apply N;
при исчерпании drain deadline либо неизвестном исходе записи переход не считается успешным, admission
остаётся закрытым. Committed до публикации факты не откатываются. Старый source, ещё не вошедший в apply,
отклоняется; изменения счёта B не ждут account-local drain счёта A. Одна отмена context без проверки/сериализации на effect
boundary недостаточна. Это интеграционная обязанность T-41 поверх coordinator T-50, не второй catch-up.
Исключение для raw-only intake старого Trade принято: REQ-COMP-013, DEC-41-013; business fencing сохраняется.

Успешная смена credentials увеличивает auth generation; замена client/ClientConn увеличивает transport
generation; каждое новое account stream handle, включая local resubscribe, получает новую subscription
generation. Publisher ОБЯЗАН атомарно опубликовать новый snapshot до допуска кадров нового handle. Каждый
handle фиксирует snapshot при открытии и прикладывает его ко всем кадрам/terminal outcomes; поздний кадр
старого handle не перечитывает текущую identity и не может получить новое поколение.

Startup и каждый recovery incident от Order/Trade/Account stream loss/overflow либо auth/transport/subscription
cutover ОБЯЗАНЫ инициировать один T-50 coordinator call для соответствующей полной identity; дублирующие
signals одного incident должны coalesce в один вызов.
Присоединение к уже начатому pass не доказывает покрытие более позднего incident. Result сохраняет
identity/revision реальной работы, а не присоединившегося caller. Если входы incident не покрыты
текущим pass, нужен последующий реальный read/apply через тот же coordinator до снятия reason;
отображение handles/incident определено REQ-REC-013 (DEC-41-012 принято). T-41 ОБЯЗАНА проверить identity после catch-up до снятия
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

В новых account-scoped Vec metrics `account` ОБЯЗАН быть первым dynamic label; consumer имеет bounded identity, а
incident/request/order/run ID и error text запрещены как labels. Изменение существующего label set требует
нового metric name и синхронной миграции dashboard/alert consumer.
Исключение по scope: process-level client RPC и агрегаты catch-up REQ-OBS-009/010 не имеют account label;
managed-stream метрики REQ-OBS-011 используют bounded account scope и не дублируют process counters.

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

### REQ-COMP-011 — Сохранение raw trade boundary T-53

При совместной интеграции T-41 ОБЯЗАНА сохранить raw envelope до legacy numeric conversion в live и
GetTrades path: presence, исходные numeric strings и parse outcome не восстанавливаются из float64/zero.
Durable intake, attribution и robot apply остаются у T-53/T-34; raw success не является T-50 completeness.
Per-pass provenance T-53 и transport/auth/subscription identity T-41 — разные значения; их равенство
или числовое упорядочение НЕ ДОЛЖНЫ использоваться для допуска effects. Идентификатор source pass
закрепляется за своим событием/handle до очереди; поздний callback не выбирает текущий pass другого handle.
Окончание старого handle не завершает pass нового. Shutdown hooks имеют bounded context.
Это сохранение принятой дельты T-53, не заявление о готовности её WIP; raw-only late intake — §22.

### REQ-COMP-012 — Граница с T-62

T-41 поставляет bounded generation-bound Asset facade; instrument identity/quantity units, metadata
validation/version/freshness и опциональный provider принадлежат T-62. Transport validation не подменяет
их lot/step/default conversion и не ставит готовность T-62 условием сохранения raw Trade. Новый provider,
если принят в T-62, ОБЯЗАН входить в inventory live consumers manager; новый RPC добавляется в selective
surface только по фактическому consumer. T-41 и T-62 не являются взаимными блокирующими зависимостями.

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
- Для production-интеграции recovery T-41 используется уже поставленный account catch-up coordinator T-50; полный
  net/watermark scope T-73 не является предпосылкой managed lifecycle.
- T-48 может развиваться независимо и позднее потребляет восстановление price и directional close gate.
- T-69 не блокирует реализацию full reconnect, но блокирует его production enablement; unsafe generic
  placement retry устраняется уже в T-41.
- T-36/T-50 потребляют generation/loss evidence; transport success не заменяет их freshness/consistency.
- Публикация local fork и удаление local replace выполняются только отдельной будущей задачей.

- T-53 и T-62 требуют контрактной координации, не ожидания полного завершения обеих задач:
  `REQ-COMP-011/012`. Изменения T-53 в DI/trade provider/recovery нельзя затереть переносом T-41;
  точный handoff и сравненный WIP — [proposal_review.md](proposal_review.md#review-20261011).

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
| architectural BLOCKER-001 / EVD-015 / DEC-009 | baseline/decision/dependency | Исторический baseline не имел account identity; выбран ранний prerequisite T-63 без переноса migration в T-41 | REQ-INV-006, REQ-FUNC-017, REQ-OBS-007, REQ-SEC-002, REQ-COMP-010 | покрыто; consumed T-63 constraints r10 («ГОТОВО К ВЕРИФИКАЦИИ»); T-63 COMPLETE по final-verification r5; повторный runtime PASS этим review не заявляется |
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

- ADR-005/006 не блокируют T-41: task-local owner реализации TradingGate и session checker уже T-41.
  Helper packages остаются выбранными ADR; policy/reason owners соседей не меняются. Публикация
  будущей постоянной нормы проходит методику контрактов отдельно и не требует сейчас нового выбора
  домена или второго runtime owner. `reference-data/r01` исключает realtime schedule из своего
  покрытия; автоматически передавать туда эту норму нельзя.
- Дельта к действующим кандидатам доменных контрактов broker-transport (TRANSPORT-REQ-001) и
  order-management (ORDERS-REQ-001/L-001) ожидает независимого SPEC-03 — см. раздел 12.

- Исторический review до ответа пользователя обнаружил открытые решения: DEC-41-011 (scheduler/TTL и владелец),
  DEC-41-012 (scope subscription identity), DEC-41-013 (raw-only late Trade). Варианты и последствия —
  [proposal_review.md](proposal_review.md#decisions-20261011). До ответа пользователя спорный вариант
  не становится нормой; AC-EDGE-003 и затронутые generation/raw AC не объявляются готовыми.
- AC-CONC-009/REQ-REC-010 требуют проверки effect boundary, а не только `Result.Stale`.
  RECON-REQ-006 сохраняет своё фактическое ограничение; stronger T-41 integration не заявляется готовой.

## 23. Область изменений

- Домены этого сервиса: local Finam client module; DI/runtime lifecycle; Bar/Order/Trade/Account streaming;
  auth/transport recovery; price delivery/history/session schedule; account catch-up integration; placement
  boundary; TradingGate; health/readiness/metrics/logging; operator/project documentation и domain skill.
- Внутренние task dependencies: ранняя schema/store/query часть T-63 перед account-scoped inventory effects;
  contracts T-48/T-50/T-69 сохраняют указанное ownership.
- Внешние зависимости: Finam gRPC API как trust boundary/upstream source. Изменение Finam backend или других
  сервисов не требуется.

## Решения пользователя 2026-10-11 — r7

**DEC-41-011 ПРИНЯТО:** полноценное durable history recovery выделено в
[T-82](../backlog/t-82.%20durable-trade-history-recovery/proposal.md); T-41 ограничена минимальным
runtime recovery ниже. T-82 не является условием завершения T-41.
**DEC-41-012 ПРИНЯТО простое решение:** единый account recovery epoch и пересоздание всех трёх
Order/Trade/Account handles при account recovery; новый Account apply ack обязателен.
Приняты решения постановки, не реализация и не runtime PASS. DEC-41-013 ПРИНЯТО пользователем
2026-10-11: рекомендованный raw-only intake позднего Trade с исходным provenance; последующий
актуальный resolver получает новый apply permit. Нормативная редакция — r16.

### REQ-REC-012 — Ограниченное восстановление T-41

T-41 ОБЯЗАНА вызывать существующий coordinator T-50 из единой periodic/event orchestration с
конечным budget, coalescing и shutdown cancellation. Каждый реальный source pass ОБЯЗАН вычислять
новый end окна на старте; retries сохраняют окно, overlap дедуплицируется. Retention брокера сам по себе не даёт incomplete: доступная выдача сверяется с локальными facts
по REQ-REC-015. Неразрешённые обязательства/ошибки дают incomplete/degraded, не universal history success. Durable cursor, pagination с
restart recovery и доказательство всей доступной истории принадлежат T-82.
Account freshness ОБЯЗАНА учитывать возраст ReceivedAt успешно применённого текущего frame:
max_age = 24 часа (86400 секунд), принято пользователем; возраст >= max_age означает stale; probe/queue/persisted reread не освежают timestamp.
Невалидное/будущее время не даёт fresh. Policy принадлежит T-36, но работающий T-36 не prerequisite;
Account TTL зафиксирован: 24 часа. Periodic catch-up: 30 минут с jitter ±60 секунд;
общий бюджет каждого реального account catch-up pass — 30 секунд и 15 broker RPC attempts.
Успешно обработанный дубликат текущего поколения ОБЯЗАН обновлять ReceivedAt/freshness даже без
записи event/snapshot. Последний persisted timestamp НЕ ДОЛЖЕН подменять время такого кадра.
24 часа — длительность, не календарные сутки; смена поколения по-прежнему требует нового Account ack.

### REQ-REC-013 — Единое поколение счёта

Любое восстановление Order/Trade/Account ОБЯЗАНО отзывать общий account subscription epoch,
пересоздавать все три handles и получать новый Account reducer ack после catch-up/dispatch.
Связанные callbacks одного incident coalesce; ожидаемое закрытие старых handles не порождает
рекурсивный reconnect. Новый реальный incident не закрывается успехом старого pass.
Локальное account recovery НЕ ДОЛЖНО повышать process auth/transport counters; global auth change
сохраняет fencing всех затронутых handles, включая price. Порядок fence/drain/publication REQ-REC-010
сохраняется. Periodic catch-up без stream recovery сам по себе не требует пересоздания handles.

### REQ-COMP-013 — Принятый raw-only late Trade

После fencing старый Trade ОБЯЗАН передаваться в lossless raw intake T-53, если account подтверждён
payload/subscription evidence. Исходные numerical strings/presence и immutable transport/pass provenance
сохраняются; current generation/pass подставлять запрещено. Отсутствующий provenance отражается явно
как неразрешённый, без attribution/apply; недоказанный account не попадает в ledger другого счёта.
Разрешены только идемпотентные raw insert/dedup и provenance/diagnostic outcome. Старый callback
НЕ ДОЛЖЕН менять orders/positions, финансовые расчёты, freshness/gates/readiness, запускать inline
resolver/ApplyTrade или broker RPC. Late End закрывает только исходный pass, никогда текущий N+1.
Позже актуальный resolver/catch-up проверяет attribution/external disposition и получает новый
apply permit по REQ-REC-010; исходный generation ID не становится разрешением на business apply.
Ошибка/unknown raw persist не даёт business success; повтор идемпотентен. Ошибка одного payload
не теряет прочие валидные facts batch. T-41 использует bounded raw intake T-53 без отдельной очереди; overflow/shutdown/persist
failure явно диагностируются как неподтверждённый intake, а не полнота recovery. Redaction сохраняется.
Гарантия не распространяется на crash до durable intake и не закрывает окно T-79.

### REQ-REC-014 — Periodic cadence и общий бюджет прохода

ПРИНЯТО пользователем: интервал 30 минут, jitter ±60 секунд, deadline 30 секунд, максимум 15 RPC.
Account-local scheduler выбирает смещение в диапазоне [-60с, +60с] для следующего periodic tick
от предыдущего запланированного tick (29–31 минута); пропущенные ticks не накапливаются.
Startup/loss trigger не ждёт periodic tick. Один реальный pass обслуживает joined callers без
сброса бюджета; новая попытка/страница/source не получает отдельные дополнительные 30с/15 RPC.
Deadline отсчитывается от старта реального pass по монотонным часам, включает ожидания, backoff,
source read и apply. Каждый unary RPC имеет timeout не больше оставшегося deadline.
15 — общий предел фактически начатых broker RPC attempts обоих sources, включая retries/pages,
а не 15 на метод. Расход слота атомарен перед отправкой: 16-й запрос запрещён даже при concurrency.
Вложенные broker вызовы, выполняемые для этого pass, также расходуют его бюджет; скрытые retries
транспорта запрещены без учёта каждого attempt. DB-запросы и frames уже открытого stream не RPC attempts.
Независимые price/stream/auth recovery имеют свои бюджеты, не расходуют чужой account pass;
если pass ожидает shared refresh, ожидание входит в его deadline. Бюджет pass не заменяет global quota.
15-й запрос может завершить pass успешно, если все обязательные результаты получены до deadline;
если нужен 16-й либо deadline исчерпан, результат incomplete/degraded с причиной rpc_budget/deadline.
При deadline отменяется дальнейшая работа; неизвестный исход уже начатой записи не объявляется
rollback/success, применяются effect barrier и unknown-outcome правила REQ-REC-010.
Числа задаются конфигурацией с указанными defaults и startup validation; выбранные настройки
не доказывают, что любой объём broker history помещается в pass (граница T-82 сохраняется).

### REQ-OBS-009 — Метрики RPC кастомного клиента

Все исходящие broker RPC кастомного клиента, включая auth, unary sources, probes и Subscribe,
ОБЯЗАНЫ проходить одну инструментируемую transport boundary. Метрики не дублируют один attempt
между wrapper/interceptor; retry учитывается отдельным attempt. Уже существующие collectors сохраняются.

| Метрика | Тип | Семантика |
|---|---|---|
| `ozon_finam_client_rpc_started_total` | counter | Один increment на фактическое начало RPC attempt |
| `ozon_finam_client_rpc_completed_total` | counter | Один terminal outcome на attempt, labels `code`, `reason` |
| `ozon_finam_client_rpc_duration_seconds` | histogram | Unary: от начала attempt до результата/error; stream: lifetime до terminal, различаются `rpc_type` |
| `ozon_finam_client_rpc_in_flight` | gauge | Начатые, ещё не завершённые attempts/streams; освобождается на всех terminal paths |
| `ozon_finam_client_rpc_errors_total` | counter | Один неуспешный terminal outcome; те же `code`, `reason`; не дополнительный retry |
| `ozon_finam_client_stream_first_message_duration_seconds` | histogram | От открытия stream attempt до первого сообщения, только если сообщение получено |
| `ozon_finam_client_stream_messages_total` | counter | Полученные сообщения до application dedup; label `direction` из фиксированного набора |

Общие labels: `method` из конечного allowlist gRPC methods и `rpc_type` (`unary`, `stream`).
`code` — конечный набор gRPC status codes; `reason` — `success`, `remote_error`, `deadline`,
`caller_cancel`, `shutdown`, `eof`, `transport_error`, `unknown`. Нормальный EOF — успешное
завершение RPC, но не доказательство здорового бесконечного stream; reconnect решает recovery owner.
Expected shutdown/caller cancellation выделяются из remote failures в панелях/error rate.
Ошибка открытия stream завершает attempt один раз; успешное открытие не завершает lifetime.
Первое сообщение не равно завершению handshake; Recv latency не выдаётся за unary RPC latency.
Обёртка Send/Recv/Close/context cancellation арбитрирует один terminal observation, без двойного
error counter и без утечек in-flight; instrumentation не добавляет retries и не удерживает locks в I/O.
Labels НЕ содержат account, robot, symbol, generation, request ID, URL, error text или секреты.
Histogram имеет не более 12 buckets; unary и stream lifetime используют подходящие раздельные границы.
Отклонение до отправки (например, rpc_budget) не увеличивает started/errors broker RPC.

### REQ-OBS-010 — Метрики catch-up budget и эксплуатационное описание

Для account catch-up публикуются `ozon_finam_catchup_passes_total{outcome,reason}`,
`ozon_finam_catchup_pass_duration_seconds{outcome}` и `ozon_finam_catchup_pass_rpc_attempts{outcome}`.
Outcome: `success`, `incomplete`, `error`, `cancelled`; reason — ограниченный перечислимый набор,
включая `rpc_budget`, `deadline`, `source_incomplete`, `source_error`, `stale_generation`, `shutdown`,
`none`, `unknown`. Joined callers не создают дополнительные observations прохода.
Histograms — не более 12 buckets; account/pass/generation IDs не labels.
Документация метрик и dashboard ОБЯЗАНЫ показывать RPC rate, error rate по code/reason,
unary p50/p95/p99, streams in-flight/terminal outcomes и catch-up budget exhaustion.
Stream lifetime не смешивается с unary latency. Панели различают отсутствие данных и нулевые ошибки.
Связи: REQ-REC-014, REQ-OBS-008, AC-OBS-010/011, CON-OBS-006.

### REQ-OBS-011 — Диагностика managed streams

Метрики ОБЯЗАНЫ различать broker ingress, application delivery, processing и readiness. Типы потоков:
`price`, `order`, `trade`, `account`. RPC lifecycle/error/timing из REQ-OBS-009 используется повторно;
новые business-stream counters не объявляются дополнительными RPC attempts.
Все имена ниже имеют префикс `ozon_finam_stream_`. Общие labels: bounded configured `account`, затем
`kind`; для process-shared price scope фиксированное `account="shared"`, кадр ingress считается один раз,
а не на каждого подписчика. Per-consumer наблюдения имеют bounded configured consumer slot, не run ID.
Symbol/handle/generation/pass/incident ID в новых labels запрещены; точная identity остаётся в redacted logs.

| Суффикс метрики | Тип | Значение и место обновления |
|---|---|---|
| `active_handles` | gauge | Фактически открытые handles, включая draining старого поколения; active не означает ready |
| `subscriptions{state}` | gauge | Количество логических подписок в mutually exclusive `opening`, `recovering`, `ready`, `degraded`, `closed`; сумма сохраняет учёт каждой подписки |
| `received_total` | counter | Все data frames на raw Recv до валидации, dedup и application queue, включая late/invalid |
| `processed_total{outcome}` | counter | Один terminal processing outcome: `applied`, `deduped`, `raw_only`, `rejected`, `error`; queue overflow отдельно |
| `rejected_total{reason}` | counter | Подмножество received, отклонённое с конечной причиной `stale_generation`, `invalid_payload`, `account_mismatch`, `overflow`, `shutdown`; не двойной processed outcome |
| `queue_messages{stage}` | gauge | Суммарная depth стадии `dispatch`, `quarantine`, `raw_intake`; не число RPC |
| `queue_capacity_messages{stage}` | gauge | Суммарная текущая capacity тех же queues для интерпретации saturation |
| `queue_oldest_age_seconds{stage}` | gauge | Максимальный возраст ожидающего кадра среди queues scope; 0 только для пустых очередей |
| `queue_wait_seconds{stage}` | histogram | От enqueue до dequeue, отдельно от handler time |
| `processing_duration_seconds{outcome}` | histogram | От начала handler до его ack/error, включая нужный persist; raw success отдельно от business apply |
| `queue_overflows_total{stage,action}` | counter | Overflow с фиксированной принятой action `reject`, `replace`, `degrade`; метрика не разрешает новую drop policy |
| `recovery_attempts_total{reason}` | counter | Реальные попытки managed recovery; coalesced запросы не новые попытки |
| `recoveries_total{outcome,reason}` | counter | Завершение incident `success`, `exhausted`, `cancelled`; причина ограниченного набора |
| `recovery_duration_seconds{outcome}` | histogram | От начала incident до readiness текущего поколения либо terminal failure, не только Subscribe success |

Для cohort с несколькими handles метрики `receive_age_seconds_max` и `process_age_seconds_max`
показывают максимальный возраст соответственно последнего валидного текущего frame и успешного ack
по подпискам, для которых эти evidence уже есть. Счётчики-gauges `awaiting_first_frame` и
`awaiting_first_ack` явно показывают подписки без evidence; отсутствие sample не равно возрасту 0.
Один активный symbol не скрывает молчащий другой: нельзя использовать общий last=max(timestamp).
Отдельный `awaiting_first_age_seconds_max{stage}` показывает максимальное время ожидания первого
frame/ack. Для per-consumer diagnostics действуют те же правила агрегации; прошлое поколение не
обновляет текущие age gauges. Raw received_total при этом фиксирует физическое получение late frame.
Смена поколения сбрасывает evidence в awaiting, а не в ложное fresh. Empty scope удаляется;
reconnect не сбрасывает накопленные counters процесса и не создаёт generation-labelled series.
Histogram buckets <=12; queue/processing секунды и счётчики сообщений документируются раздельно.

### REQ-OBS-012 — Account freshness, dedup и диагностические панели

Account успешный dedup текущего поколения обновляет process age так же, как applied frame;
ошибка persist, старый frame и raw-only Trade не обновляют Account freshness. Для Account доступны
`ozon_finam_account_freshness_age_seconds` (только при наличии ack текущего поколения),
`ozon_finam_account_freshness_max_age_seconds` (=86400),
`ozon_finam_account_freshness_valid` (0/1) и `ozon_finam_account_awaiting_ack` (0/1), labels только account.
Age вычисляется от ReceivedAt успешно обработанного frame; задержка обработки не делает старый frame
свежим. Persisted event/snapshot timestamp не заменяет этот источник.
Панели показывают ingress rate vs processing rate, dedup/raw-only/reject/error rates, queue saturation,
oldest age, processing p95/p99, current-evidence age/awaiting, recovery duration/outcomes и active handles.
Доля dedup вычисляется относительно applied+deduped, zero denominator отображается как нет данных.
При error/stale raw-only counter не интерпретируется как successful business recovery.

Диагностика обязана различать:
- Нет received и растёт receive age: отсутствие доставки; для тихих Order/Trade/Account это ещё не
  доказательство transport failure. Самостоятельный alert «нет Trade» запрещён без принятой policy.
- Received растёт, queue/oldest age растут, ack не движется: downstream stall/backpressure.
- Dedup растёт и Account age мал: поток доставляет frames, редкие записи БД нормальны.
- Late/stale callbacks растут после reconnect: транспортный шум/fencing, не свежесть нового поколения.
- Subscribe успешен, awaiting ack/recovery остаётся: recovery не завершён.

Existing price session-aware stale rules сохраняются; raw silence вне торговой сессии не объявляется
аварией автоматически. Account invalid/age>=24ч отображается отдельно от transport loss. Thresholds
новых warning alerts, кроме принятых policy, не выдумываются: dashboards и diagnostic queries входят
в поставку, новые автоматические reconnect/gate действия из метрик не создаются.
Связи: REQ-OBS-005/008/009, REQ-COMP-013, AC-OBS-012/013, CON-OBS-007.

### REQ-REC-015 — Доступная выдача и перекрёстная сверка

GetOrders ОБЯЗАН читать всю доступную выдачу без дат; AccountsService.Trades — всю доступную
выдачу за последние семь суток от фактического старта pass, с merge локальных durable facts.
Для Trades end=время старта фактического source pass в UTC, start=end−168 часов. Retry сохраняет
границы pass; следующий pass пересчитывает обе. Это скользящие семь суток, не начало недели
и не время construction процесса. Прежний выбор без lookback уточнён пользователем 2026-10-12. Успех не требует полного календарного архива: правила r13 ниже.
Исчезновение resolved старого объекта не ошибка; отсутствие pending объекта не terminal proof.
Domain-проверка отсутствующих local orders и targeted resolver принадлежат T-51; T-41 потребляет
существующий verdict T-50/T-53 без обещания исправить domain predicate. Net-сверка остаётся T-73.
Рабочий explicit interval + limit=1000 подтверждён E41-API-20261012-01. Проверка nil interval/limit=0
не обязательна для этого варианта. Если реализация выбирает иной режим, его семантика подтверждается
до wiring; protobuf defaults сами по себе не доказывают «всю историю». Бюджет REQ-REC-014 сохраняется.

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
