# Proposal: Восстановление потоков и транспорта Finam (t-41)

## Решения пользователя 2026-10-11 — r7

**DEC-41-011 ПРИНЯТО:** полноценное durable history recovery выделено в
[T-82](../backlog/t-82.%20durable-trade-history-recovery/proposal.md); T-41 ограничена минимальным
runtime recovery ниже. T-82 не является условием завершения T-41.
**DEC-41-012 ПРИНЯТО простое решение:** единый account recovery epoch и пересоздание всех трёх
Order/Trade/Account handles при account recovery; новый Account apply ack обязателен.
Приняты решения постановки, не реализация и не runtime PASS. DEC-41-013 ПРИНЯТО пользователем
2026-10-11: рекомендованный raw-only intake позднего Trade с исходным provenance; последующий
актуальный resolver получает новый apply permit. Нормативная редакция — r13.


Статус: PROPOSAL. Актуализировано: 2026-10-01 — выбран узкий локальный fork `go-finam-grpc`,
transport scope t-49 поглощён t-41, D1/D2 приняты в простом варианте.

## Актуальность постановки на 2026-10-11

Повторный [spec-code-review](proposal_review.md#review-20261011) сопоставил HEAD b6cecce,
основной checkout, session1 T-53 и session2 T-62. История до ответа пользователя: REQ/AC/CON уточнены до r6; тогда открытые границы —
DEC-41-011 (scheduler/TTL), DEC-41-012 (scope generations), DEC-41-013 (late Trade raw-only).
Утверждения ниже о «периодическом catch-up/TTL T-50» — прежнее ожидаемое разделение, а не факт
поставки: coordinator/read API T-50 готовы, scheduler и TTL из них не следуют. D1 не отменён;
его исполнимое распределение ожидает решения. T-63 уже включена в HEAD, migration не повторяется.
T-53 raw envelope/provenance и будущий T-62 Asset consumer сохраняются по REQ-COMP-011/012;
они не становятся частью собственной бизнес-логики T-41. Runtime не проверялся и не изменялся.
Детальное сравнение простых и полноценных решений, scope/рисков и приёмки —
[проработка замечаний](proposal_review.md#detailed-solutions). ADR-005/006 не требуют нового выбора
helper owner: T-41 сохраняет task-local ownership, будущая публикация доменных норм отдельна.

## Что нужно сделать

Восстанавливать доставку Bar/Order/Trade/Account streams после наблюдаемого transport- или auth-отказа,
а для Bar stream также после доказанного молчания внутри торговой сессии. Для естественно молчащих
Order/Trade/Account streams отсутствие событий само по себе не является доказательством зависания и не
запускает reconnect. Order/Trade facts восстанавливает периодический catch-up t-50; Account freshness
ограничивается t-50 TTL и подтверждается только live frame apply ack. Heartbeat и planned rotation в t-41
не вводятся (принятое решение D1).
Для каждой подписки нужен один владелец reconnect, проверяемый terminal outcome и безопасный lifecycle.
На уровне процесса нужны единый auth coordinator, поколения транспорта, bounded backoff и защита от
массового повторения запросов. Price provider обнаруживает молчание внутри торговой сессии, сохраняет
подписчиков при recovery и отличает потерю связи от блокировки доставки consumer.

Дефекты зависимости исправляются в узком автономном локальном Go-модуле `third_party/go-finam-grpc`.
Модуль содержит только реально используемые Client/Auth, unary API и Bar/Order/Trade/Account streams;
неиспользуемые Quote/OrderBook/OrderTrade streams и сервисы не копируются и не сопровождаются. Новые методы
добавляются по фактической потребности. Вынос локального модуля в отдельный репозиторий — отдельная задача
после стабилизации API и lifecycle, не часть t-41.

T-41 включает managed transport и исправление lifecycle зависимости, ранее выделенные в
[t-49](../backlog/t-49.%20finam-grpc-reconnect-ownership/proposal.md). Отдельная реализация t-49 не нужна.

Владельцы смежных контрактов:

- [t-48](../backlog/t-48.%20independent-close-deadline-guard/proposal.md) — вся семантика обязательного
  закрытия: persisted deadline, свечной и wall-clock триггеры, replay/stale-price аудит и overdue alerts;
- [t-50](../t-50.%20net-position-reconciliation/proposal.md#account-catch-up) — единое чтение и
  применение account catch-up и freshness; net consistency/watermark belongs to t-73 and is not a t-41 prerequisite; t-41 инициирует catch-up
  после смены поколения и потребляет его результат;
- [t-69](../backlog/t-69.%20durable-placement-attempts/proposal.md) — исход размещения и безопасный повтор заявки.
  Transport retry не разрешает автоматически повторять PlaceOrder.

## Зачем это нужно

30 сентября 2026 года десять роботов с открытыми позициями перестали получать свечи после 23:49 предыдущего
дня. Во время следующей торговой сессии роботы оставались `up=true`, но имели `ready=false` и большую
задержку последней цены. Одновременно Finam gRPC возвращал `DeadlineExceeded`, `Unavailable` и
`connection reset by peer` при фоновой сверке заявок. Ни один робот не сформировал закрывающий сигнал:
в журнале отсутствовали как `IntentClose`, так и попытки разместить закрывающие заявки. Текущая проверка
здоровья только отображает устаревание цен, но не восстанавливает зависший поток, а штатное закрытие зависит
от получения свечи ровно в настроенную минуту. В результате временный сетевой сбой превращается в
неограниченный рыночный риск и требует ручного вмешательства.

## Что я уже знаю о реализации

- Ценовой поток общий для всех роботов одного символа; восстановление должно выполняться один раз на символ,
  сохраняя владельцев и подписчиков.
- Нужен контроль отсутствия баров только внутри торговой сессии, чтобы не создавать переподключения ночью и
  в выходные.
- Обнаруженное устаревание должно быть активным сигналом восстановления, а не только значением health-метрики.
- Причина исходного инцидента включает зависимость закрытия от точной минуты свечи; исправление deadline
  и защита close-пути целиком принадлежат t-48, безопасный placement retry — t-69.
- Если поток не удалось восстановить, наличие открытой позиции должно повышать критичность сбоя и быть видно
  в readiness/алертинге.
- Периодическое чтение заявок координируется на уровне счёта ранним этапом t-50; t-41 не создаёт
  параллельный AccountReconciler или второй источник account-state.
- Успешный transport probe не открывает торговлю: readiness и внутренний TradingGate возвращаются только
  после подтверждённого применения catch-up актуального поколения.
- Full reconnect не разрешает повторять mutating RPC. До готовности t-69 новые placement блокируются,
  а неизвестный исход не интерпретируется как безопасная ошибка для retry.
- Исходная внешняя библиотека используется только как upstream-reference для выбранного API. Полная
  совместимость со всем публичным API upstream и сопровождение неиспользуемых streams не являются целью.

### Обязательная инвентаризация миграции

Замена клиента не считается выполненной, пока из production graph удалены все долгоживущие ссылки на
`*finam.Client` и созданные из него generated service clients. В текущем коде это как минимум:

- `internal/di/container.go`: публичный `FinamClient()`;
- `internal/price/provider/adapter.go`: сохранённые `*finam.Client` и `MarketDataServiceClient`;
- `internal/trading_robot/order_management/order_placer.go`: `*finam.Client`, реактивный
  `RetryUnauthenticated` и создание `OrderServiceClient` на каждый вызов;
- `internal/trading_robot/order_stream/real_{order,trade}_streaming.go` и
  `internal/account_stream/account_streaming.go`;
- `internal/di/robot_process.go`: долгоживущие `AccountServiceClient` и `AssetServiceClient`;
- `internal/finam/client/refresh.go`: самостоятельный владелец auth refresh/retry.

Compile-совместимость legacy API локального модуля нужна только для контролируемой поэтапной миграции.
Финальный production wiring не получает raw client или generated client; исследовательские/offline entrypoint,
если они сохраняют legacy API, явно не входят в managed live graph и покрываются compile-test отдельно.

## Детализация предлагаемого решения

### 1. Активное обнаружение зависшего потока цен

#### Решаемая проблема

Текущий ценовой provider начинает переподключение только после закрытия канала баров. При half-open gRPC-
соединении канал остаётся открытым, но данные больше не поступают. Горутина чтения продолжает ждать канал,
роботы остаются `up=true`, а существующая health-проверка лишь выставляет `ready=false`. Никакого действия,
восстанавливающего транспорт, это состояние не вызывает.

#### Способ решения

У каждого общего символьного потока нужен idle-контроль времени последнего валидного бара. Если во время
торговой сессии баров нет дольше установленного порога, поток считается потерянным независимо от состояния
канала. Provider закрывает старый транспорт, создаёт новый и применяет существующую bounded reconnect-
политику. Вне торговой сессии таймаут не должен инициировать переподключение. Поскольку поток общий для всех
роботов символа, восстановление выполняется один раз на символ с сохранением owners и subscribers.

Эскиз расширения конфигурации:

```go
type ReconnectConfig struct {
	InitialBackoff   time.Duration
	MaxBackoff       time.Duration
	MaxAttempts      int
	IdleTimeout      time.Duration
	StabilityWindow  time.Duration
	OperationTimeout time.Duration
	CircuitCooldown  time.Duration
}
```

`IdleTimeout` задаёт максимальное допустимое отсутствие валидных баров в открытой торговой сессии. Его
значение должно быть согласовано с `health.price_staleness_threshold`, чтобы provider и health не давали
противоречивые оценки одному состоянию. Граница едина: timeout наступил при
`now.Sub(lastValidReceivedAt) >= IdleTimeout`.

Валидный бар для transport freshness — успешно декодированный payload ожидаемого symbol/timeframe с
ненулевым broker timestamp, конечными положительными OHLC и неотрицательным volume. Повторное обновление
текущей свечи с тем же timestamp допустимо; кадр старше последнего принятого broker timestamp считается
replay и не продлевает freshness. `last_received_bar` обновляется до очередей, `last_delivered_bar` — только
после успешной передачи consumer.

Provider не должен самостоятельно угадывать торговые часы. Ему требуется инъекция уже используемой в
супервизоре проверки расписания:

```go
type SessionState struct {
	InSession  bool
	ActiveFrom time.Time
	ValidUntil time.Time
}

type TradingSessionChecker interface {
	State(ctx context.Context, symbol string, now time.Time) (SessionState, error)
}
```

Checker кэширует интервалы расписания и вычисляет состояние для переданного `now` на каждом вызове; кэшировать
готовый bool запрещено, иначе TTL может перекрыть границу открытия/закрытия сессии. Текущий
`supervisor.sessionizer` из `internal/trading_robot/supervisor/health.go` кэширует именно bool и поэтому не
может быть переиспользован как есть: t-41 выносит общий interval-based checker и переводит на него health и
provider. Интервалы имеют семантику `[start, end)`; `ValidUntil` — ближайшая граница, после которой состояние
нужно пересчитать, `ActiveFrom` — начало текущего открытого интервала.

Вне сессии provider не опрашивает schedule каждые `IdleTimeout`: следующий timer ставится на `ValidUntil`.
После открытия сессии freshness age отсчитывается от `max(ActiveFrom, subscriptionStartedAt,
lastValidReceivedAt)`, поэтому старая свеча предыдущей сессии не вызывает reconnect прямо на границе открытия;
первая idle-проверка выполняется не раньше `ActiveFrom + IdleTimeout`. Это же правило действует после
внутридневного перерыва. Ошибка расписания возвращается отдельно и деградирует к безопасному варианту:
считать сессию открытой и пытаться восстановить поток, одновременно публикуя причину schedule unavailable;
повторы schedule/reconnect при этом ограничены общим budget/circuit, а не запускаются каждым timer tick.

Idle timer принадлежит одной reader goroutine. Reset использует обязательный `Stop`/drain/reset; callback
старого timer или старого subscription generation не может инициировать reconnect новой подписки.

Цикл чтения должен реагировать как на закрытый канал, так и на отсутствие данных:

```go
for {
	select {
	case <-s.ctx.Done():
		return
	case bar, ok := <-s.barChan:
		if !ok {
			if !s.reconnect(reconnectChannelClosed) {
				return
			}
			continue
		}
		if s.isValidBar(bar) {
			s.resetIdleTimer()
			s.dispatchBar(bar)
		}
	case <-s.idleTimer.C:
		state, err := s.session.State(s.ctx, s.symbol, s.now())
		if err != nil || state.InSession {
			if !s.reconnect(reconnectIdleTimeout) {
				return
			}
		}
		s.armIdleTimer(state)
	}
}
```

В этом эскизе `reconnectChannelClosed` и `reconnectIdleTimeout` различают причины восстановления для логов и
метрик. Сам reconnect должен заменять транспорт без удаления общего символьного объекта, иначе потеряются
owners/subscribers и роботы не получат данные после восстановления.

После восстановления stream выполняется gap-fill от watermark последнего доставленного завершённого бара
до начала нового live-generation через существующий history API. Исторические и live-бары сливаются
монотонно и идемпотентно по symbol/timeframe/timestamp; live-кадры нового поколения временно буферизуются
в bounded очереди. До завершения gap-fill price readiness не возвращается. Если gap нельзя доказанно
закрыть, stream может продолжать принимать данные, но TradingGate остаётся деградированным.

Gap-fill имеет конечные deadline, число страниц и максимальный горизонт. Он запрашивает только завершённые
интервалы после последнего доставленного завершённого бара; текущая формирующаяся свеча остаётся live-данным.
При отсутствии watermark применяется обычный bootstrap/history path, а не неограниченная загрузка. Для одного
timestamp финализированный history bar заменяет промежуточные обновления, но событие не доставляется consumer
второй раз после подтверждённой обработки. Переполнение буфера live-кадров или достижение лимита history
завершает recovery как `gap_unresolved`: новый transport может оставаться подключённым, но gate символа и
readiness не открываются.

### 1.1. Обновление JWT при восстановлении стрима

#### Решаемая проблема

`go-finam-grpc` хранит основной API-ключ и получает по нему короткоживущий JWT. Библиотека умеет обновлять
JWT в фоне и через публичный `Client.JwtRefresh`, однако новый JWT применяется только к новым RPC. Уже
открытый server-streaming RPC продолжает жить с авторизацией, установленной при подписке. Поэтому одно
обновление `TokenAgent` не оживляет зависший или авторизационно устаревший поток.

#### Способ решения

Idle timeout сам по себе не доказывает проблему авторизации и не должен принудительно вызывать `JwtRefresh`.
Первый шаг — локально пересоздать streaming RPC с текущим auth generation. Только terminal outcome
`Unauthenticated` передаётся общему auth coordinator, который singleflight-операцией обновляет JWT и
пересоздаёт затронутые подписки:

```text
idle-timeout / channel closed / Unavailable
  → локальная новая подписка с текущим auth generation

Unauthenticated
  → общий auth coordinator → Client.JwtRefresh(ctx)
  → auth generation N+1
  → новые streaming RPC используют JWT N+1
  → Order/Trade catch-up актуального поколения
  → отдельно дождаться live Account frame apply ack этого поколения
```

Прямой refresh из отдельного provider запрещён. Периодический и реактивный refresh используют один
сериализованный механизм клиента; `RefreshAuth` и полная замена транспорта не могут выполняться параллельно.
Периодический refresh обновляет credentials для будущих RPC, но не объявляет уже открытые streams
восстановленными и сам по себе не обновляет freshness/readiness.

Локальный fork обязан позволять отключить собственный фоновый refresher либо передать его scheduling
`FinamTransportManager`. В одном процессе существует ровно один владелец периодического refresh; его
goroutine завершается по lifecycle context клиента и гарантированно остановлена после `Client.Close`.

### 1.2. Полная замена Finam client/соединения

#### Решаемая проблема

Публичного метода переподключения `grpc.ClientConn` в `go-finam-grpc` нет. `JwtRefresh` меняет только JWT, а
вендорный reconnect стрима повторяет подписку на том же `finam.Client` и том же соединении. Если одновременно
не работают стримы и unary RPC возвращают `Unavailable`, `DeadlineExceeded` или connection reset, локального
пересоздания `BarStream` может быть недостаточно.

#### Способ решения

Нужен второй уровень recovery — атомарная замена process-wide Finam transport:

```text
локальный refresh/reconnect исчерпан
  + контрольный unary RPC также неуспешен
  → закрыть новые placement и readiness, запретить новые lease поколения N
  → создать finam.Client поколения N+1 из исходного API-ключа
  → получить новый JWT
  → поднять streams N+1 и атомарно опубликовать новое поколение
  → отменить streams/context N и закрыть старый ClientConn
  → вызвать coordinator t-50 для catch-up GetOrders/GetTrades поколения N+1
  → применить quarantined Order/Trade events и получить их apply ack
  → дождаться валидного live Account frame N+1 и apply ack canonical reducer
  → снять соответствующие recovery reasons и разрешить open только при выполнении остальных gates
```

Композиция владеет заменяемым клиентом через `FinamTransportManager`. Raw `*finam.Client` не выдаётся
долгоживущим потребителям: иначе после cutover они смогут начать новый RPC на старом generation.
Unary-вызовы выполняются через короткоживущий generation-bound lease/closure менеджера, а stream создаётся
только фабрикой менеджера. После начала drain старого поколения новые lease для него запрещены.

`TransportInfo` содержит `AuthGeneration` и `TransportGeneration`; `TransportExecutor.Do(ctx, fn)`
передаёт `ClientView` только на время callback. Это не только соглашение с вызывающим кодом: `ClientView`
не экспортирует `*finam.Client`, `grpc.ClientConn` или generated service clients, а предоставляет узкие
методы конкретных разрешённых RPC. Каждый вызов регистрируется менеджером как generation-bound in-flight
операция и непосредственно перед началом RPC проверяет, что generation ещё принимает новые вызовы.
Сохранённое вызывающим кодом значение view после выхода из callback отвечает `ErrGenerationDraining` и не
может начать RPC на старом соединении.

На cutover менеджер блокирует новые mutating RPC старого поколения, создаёт и проверяет N+1, атомарно
публикует N+1, отменяет streams/context N и закрывает его `ClientConn`. Read-only и mutating in-flight
считаются отдельно: read-only ограниченно дренируются/отменяются, placement следует специальной политике
ниже. Кадры, terminal outcome и catch-up result поколения N после публикации N+1 игнорируются.

Full reconnect singleflight для процесса. Он разрешён после исчерпания локального reconnect и неуспешного
bounded read-only probe того же service family либо при коррелированном отказе нескольких service families
в настраиваемом окне. Решение учитывает gRPC connectivity state, но один `READY` или один успешный probe не
считается доказательством доставки stream. Probe не применяет business payload и не обновляет freshness.
Одиночный stale price stream не перезапускает Order/Trade/Account streams. На время cutover process
readiness и открывающая часть TradingGate закрыты.

In-flight `PlaceOrder` нельзя отменять и повторять как обычный unary RPC. До приёмки t-69 full
reconnect либо ждёт завершения зарегистрированных placement в пределах deadline, либо оставляет процесс
деградированным без автоматического повтора. После t-69 незавершённый вызов получает persisted
`placement_unknown` и разрешается только reconciliation-процедурой t-69.

Текущий `order_management.orderPlacer` вызывает mutating `PlaceOrder` внутри
`RetryUnauthenticated(..., 1, ...)`, а close-path дополнительно вызывает `Executor.PlaceRetry` после любой
обычной ошибки. Оба поведения несовместимы с этой гарантией. В managed live path один placement attempt
выполняет ровно один сетевой `PlaceOrder`; `Unauthenticated`, timeout, `Unavailable`, cancel или разрыв после
начала RPC не дают права повторить его. Auth recovery влияет только на последующие операции. Политика
production cutover зафиксирована решением D2: full reconnect реализуется и тестируется в t-41, но остаётся
выключенным в production до durable-фазы t-69. Временный неперсистентный флаг в t-41 не считается
полноценной заменой t-69.

До готовности t-69 production-конфигурация обязана иметь `TransportRecovery.FullReconnectEnabled=false`.
При условии, которое потребовало бы полной замены клиента, manager закрывает admission новых placement,
переходит в явно degraded/exhausted state и не закрывает старый ClientConn автоматически. Локальная
переподписка stream и единый auth refresh остаются включёнными. После приёмки durable attempt/
`placement_unknown` t-69 флаг может быть включён отдельным rollout-изменением.

<a id="managed-transport"></a>

### 1.3. Managed streams и безопасный lifecycle

При первичной ошибке Subscribe текущая библиотека может вызвать Close из собственной goroutine и
заблокироваться на ожидании её завершения. Внутренний бесконечный reconnect скрывает terminal outcome
и конкурирует с provider recovery. Фоновый JWT-refresher также должен останавливаться вместе с
контекстом поколения, а не только с ClientConn. Эти дефекты исправляются в t-41, не откладываются
в отдельную t-49 и не считаются закрытыми одним внешним timeout-wrapper.

#### Принятое решение: узкий локальный fork

T-41 создаёт автономный локальный Go-модуль `third_party/go-finam-grpc`, подключённый из основного
`go.mod` через `replace`. Module path сразу задаётся как `github.com/victor-diditskiy/go-finam-grpc`,
package name остаётся `finam`. Поэтому последующий вынос в одноимённый отдельный репозиторий сводится к
публикации версии, обновлению `require` и удалению `replace`, а не к новой миграции импортов/API. В рамках
t-41 root-модуль меняет импорты с `github.com/Ruvad39/go-finam-grpc` на новый module path, удаляет прежний
`require` и использует явную локальную связку:

```go
require github.com/victor-diditskiy/go-finam-grpc v0.0.0
replace github.com/victor-diditskiy/go-finam-grpc => ./third_party/go-finam-grpc
```

Сам вынос и публикация модуля находятся вне t-41; фиктивная внешняя версия до публикации не используется.

Fork не является полным зеркалом upstream. Поддерживаемая поверхность ограничена кодом, который реально
использует этот микросервис:

- `Client`, TokenAgent/Auth, options и lifecycle;
- используемые unary-клиенты MarketData, Orders, Account и Asset;
- типы и преобразования, необходимые этим клиентам;
- managed Bar/Order/Trade/Account streams;
- legacy-совместимые конструкторы и методы только для текущей миграции.

QuoteStream, OrderBookStream, OrderTradeStream, examples и иные неиспользуемые API не копируются и не
сопровождаются. Если позже появляется новый потребитель, нужный метод переносится либо реализуется напрямую
поверх generated Finam gRPC client вместе с тестом; весь upstream-сервис ради одного метода не импортируется.
Полная API-совместимость с произвольными потребителями `github.com/Ruvad39/go-finam-grpc` не заявляется.

Модуль не импортирует пакеты `finam-downloader`, не содержит торговых правил, readiness, retry budget или
метрики роботов. Конвертация transport DTO в `store`/`events` остаётся в адаптерах приложения. Это сохраняет
границу модуля и позволяет позднее перенести каталог в отдельный репозиторий без циклических зависимостей.

#### Сопровождение и selective upstream sync

В локальном модуле обязательны исходный MIT `LICENSE` без замены copyright notice, `UPSTREAM.md`,
`UPSTREAM_FILES.md` и `CHANGELOG.fork.md`.
`UPSTREAM.md` фиксирует URL, исходные tag/commit и последний проверенный upstream release;
`UPSTREAM_FILES.md` — allowlist исходных файлов/символов. Обновление upstream выполняется сравнением только
этой allowlist между старым base и новым tag. Изменения неиспользуемых streams игнорируются.

Локальный diff должен быть сосредоточен в новых managed/lifecycle-файлах; upstream-derived файлы не
переименовываются, не получают массового форматирования и меняются минимально. Каждое перенесённое исправление
имеет отдельный commit и запись о происхождении. CI отдельно собирает локальный модуль, запускает его
contract/race/leak tests и compile-test всей поддерживаемой поверхности, используемой приложением. Обычный
root `go test ./...` не считается проверкой nested module: CI явно запускает команды и из корня, и из
`third_party/go-finam-grpc`.

Совместимость проверяется относительно фактических потребителей проекта, а не всего upstream API.
Сохраняются `NewClient`, используемые options, unary service constructors, `Client.Close`, `JwtRefresh`,
`TokenAgent`, `Bar` и текущие stream-конструкторы на период миграции. Старые stream API помечаются deprecated
и делегируют новому one-attempt core; новый production wiring использует только managed constructors.

#### Целевой контракт stream

Внешний владелец должен получать канал событий и однократный результат завершения:

```go
type StreamEvent[T any] struct {
	Payload                T
	ReceivedAt             time.Time
	AuthGeneration         uint64
	TransportGeneration    uint64
	SubscriptionGeneration uint64
}

type StreamTermination struct {
	Code                   codes.Code
	Cause                  error
	Reason                 TerminationReason
	AuthGeneration         uint64
	TransportGeneration    uint64
	SubscriptionGeneration uint64
}

type ManagedStream[T any] interface {
	Events() <-chan StreamEvent[T]
	Done() <-chan StreamTermination
	Start(ctx context.Context) error
	Close(ctx context.Context) error
}
```

`Start` идемпотентно переводит `NEW → RUNNING`; его error означает только синхронный lifecycle/configuration
reject до запуска goroutine. Ошибка первичного `Subscribe`, EOF, gRPC-ошибка, явная отмена и внутренний
terminal outcome публикуются в buffered `Done` ровно одним значением, после чего канал закрывается.
`Events` закрывается владельцем stream раньше `Done`; после terminal outcome payload не публикуется.
Повторный `Start` в `RUNNING` возвращает nil как идемпотентный no-op и никогда не создаёт вторую goroutine.
Повторный `Start` после terminal/close возвращает `ErrStreamClosed` и не переиспользует объект: reconnect
всегда создаёт новое subscription generation.

Ошибка не должна только логироваться и поглощаться внутренней goroutine. Внешний provider по outcome решает:
переподписаться локально, запросить auth recovery, заменить transport generation или завершиться.

Контракт различает auth generation, поколение клиента и поколение конкретной подписки. `ReceivedAt`
фиксируется инъецированным clock непосредственно после успешного `Recv`, до application queues. Низкий слой
проверяет nil/структурную декодируемость, а доменный адаптер проверяет bar/account/order/trade invariants до
продления freshness; transport timestamp не превращает невалидный payload в валидный. Локальная
переподписка должна быть видна t-50 даже без замены ClientConn. Потеря подписки инвалидирует прежнее
подтверждение; кадры и terminal outcome старой подписки не изменяют состояние новой. Время приёма
валидного кадра и все три generation всегда передаются вместе с payload, а не хранятся только в mutable
состоянии provider.

#### Безопасный lifecycle

Из `subscribeAndListen` нельзя вызывать `Close()` собственного stream. Он только возвращает ошибку в
управляющий цикл. `Close` должен быть:

- идемпотентным при конкурентных вызовах;
- bounded переданным context/deadline;
- безопасным до `Start`, во время `Subscribe`, `Recv`, callback и после terminal outcome;
- без ожидания goroutine под mutex;
- с однозначным владельцем закрытия каналов.

`Close(ctx)` сначала отменяет attempt context, затем ждёт только собственные goroutine в пределах переданного
deadline. Истечение deadline возвращает ошибку и оставляет состояние terminal/draining наблюдаемым; оно не
даёт права закрыть channel второй раз. `TerminationReason` как минимум различает `eof`, `remote_error`,
`subscribe_error`, `consumer_stall`, `caller_cancel`, `manager_cutover` и `shutdown`, чтобы shutdown не
попадал в incident/retry.

Создание stream по `symbol`/`accountID` выполняется атомарно. При конкурентном старте остаётся один ресурс;
проигравшие `ClientStream` отменяются и полностью закрываются. Повторный `Start` не создаёт вторую goroutine.

Каждое поколение `finam.Client` получает отменяемый lifecycle context. Порядок остановки:

```text
запретить новые RPC старого generation
→ отменить/закрыть streams
→ cancel client context
→ Client.Close
→ дождаться только управляемых goroutine
```

Для каждого поколения клиента создаётся отдельный отменяемый context. Callback API, скрывающий
terminal outcome и сохраняющий внутренний бесконечный retry, не удовлетворяет целевому контракту.
Переход Bar/Order/Trade/Account streams выполняется совместно либо по явно проверенному migration plan:
существующие attribution, recovery/catch-up и владельцы подписок должны сохраняться на каждом этапе.

### 1.4. Координированный auth-recovery всех process-wide стримов

#### Решаемая проблема

При истечении или инвалидировании JWT `OrderStream`, `TradeStream` и `AccountStream` одновременно получают
`Unauthenticated: Invalid access key`. В текущем `go-finam-grpc` каждый stream независимо запускает свой
reconnect с одинаковым начальным backoff и повторяет подписку с JWT, который уже находится в `TokenAgent`.
Реактивный `JwtRefresh` при этом не вызывается. Несколько стримов синхронно используют один невалидный токен,
создают массовые ошибки и увеличивают нагрузку на брокера.

Если в тот же период недоступен `AuthService.Auth`, отдельные reconnect-циклы принципиально не могут
восстановить авторизацию: новый JWT получить невозможно, но каждый stream продолжает собственные попытки.
Наблюдавшийся сценарий:

```text
OrderStream + TradeStream + AccountStream
  → одновременно Unauthenticated
  → три независимых reconnect через 2s с прежним JWT
  → AuthService.Auth возвращает Unavailable/timeout
  → новые независимые reconnect и лог-шторм
```

#### Способ решения

Любой `Unauthenticated` от process-wide stream должен передаваться единому `FinamTransportManager`.
Managed stream завершает попытку и передаёт outcome provider; новая auth-подписка ждёт результата
общей операции. Первый поток запускает refresh, остальные присоединяются к нему через singleflight:

```text
первый stream получил Unauthenticated
  → остановить reconnect с текущим auth generation
  → FinamTransportManager.RefreshAuth(singleflight)
  → остальные Unauthenticated ждут тот же результат
```

При успешном refresh создаётся новое auth generation и пересоздаются все затронутые подписки:

```text
JwtRefresh успешен
  → auth generation N+1
  → пересоздать OrderStream
  → пересоздать TradeStream
  → пересоздать AccountStream
  → при необходимости пересоздать stale PriceStream
  → вызвать GetOrders/GetTrades catch-up через coordinator t-50
  → отдельно дождаться валидного live Account frame нового поколения и apply ack canonical reducer
  → проверить сходимость
  → снять auth/transport/catch-up reasons;
    общий open-gate отдельно ждёт live freshness t-50
```

Новая подписка обязана использовать JWT поколения N+1. События и результаты reconnect старого поколения
после переключения игнорируются. Auth/transport readiness нельзя возвращать только по факту успешного
`AuthService.Auth`: сначала должны быть подняты стримы и завершён catch-up. Общий open-gate дополнительно
подчиняется live freshness t-50.

Интерфейс координатора должен различать token generation и полную transport generation:

```go
type AuthRecoveryResult struct {
	AuthGeneration      uint64
	TransportGeneration uint64
	FullReconnect       bool
}

type FinamTransportManager interface {
	Info() TransportInfo
	Do(ctx context.Context, fn func(ClientView) error) error
	RefreshAuth(ctx context.Context, reason string) (AuthRecoveryResult, error)
	Reconnect(ctx context.Context, reason string) (AuthRecoveryResult, error)
}
```

Обычный `Unauthenticated` сначала вызывает `RefreshAuth` без замены `grpc.ClientConn`. Полный `Reconnect`
выполняется только если refresh исчерпан или контрольные unary RPC подтверждают общую деградацию соединения.
Обе операции проходят через одну recovery state machine: параллельные вызовы присоединяются к текущему
incident, а `RefreshAuth` не может гоняться с созданием transport generation N+1.

#### Общий backoff при недоступном AuthService

Если `AuthService.Auth` возвращает `Unavailable`, `DeadlineExceeded`, connection reset или timeout, процесс
должен иметь один общий auth-recovery цикл с bounded exponential backoff и jitter:

```text
2s → 4s → 8s → 16s → 30s → 60s (cap)
```

На время backoff:

- process readiness = false;
- отдельные streams не выполняют собственные auth-reconnect;
- новые `Unauthenticated` присоединяются к текущему recovery;
- ошибки агрегируются по одной попытке поколения, а не логируются каждым stream;
- отмена process context немедленно прекращает ожидание.

После успешного получения JWT координатор единым поколением поднимает потоки и запускает catch-up. Если
bounded-бюджет исчерпан, состояние остаётся явно деградированным и создаётся один критический алерт; скрытого
возврата к reconnect со старым JWT быть не должно.

#### Политика вне торговой сессии

Session-aware idle-timeout относится к price stream: отсутствие свечей ночью ожидаемо и не должно вызывать
переподключение. `OrderStream`, `TradeStream` и `AccountStream` нельзя полностью отключать вне торговой
сессии, потому что поздние fill, изменения заявок и состояния счёта могут приходить после основной сессии.

Для account-level streams вне сессии применяется та же корректная авторизация, но более спокойная политика:

- поток остаётся подписанным;
- `Unauthenticated` запускает единый auth-recovery;
- недоступность AuthService использует общий capped backoff, а не частые stream-local retry;
- отсутствие событий само по себе не считается зависанием;
- после восстановления выполняется Order/Trade catch-up; Account freshness отдельно подтверждается live frame
  и apply ack canonical reducer.

#### Требование к границе `go-finam-grpc`

Managed stream локального модуля выполняет одну попытку Subscribe/Recv без внутреннего reconnect. Для `Unauthenticated`
он завершает подписку и передаёт terminal outcome внешнему provider, который обращается к общему auth
coordinator. Для `Unavailable` provider выполняет локальный bounded transport reconnect. Если
одновременно деградировали несколько разных сервисов либо контрольный unary RPC неуспешен, ошибка повышается
до process-wide `Reconnect`.

### 1.5. Единое владение retry и подтверждение стабильности соединения

#### Решаемая проблема

Сейчас retry вложены друг в друга: библиотека переподписывается внутри, providers выполняют свой
reconnect, unary RPC отдельно обновляют JWT, а Runner повторяют GetOrders. Целевой managed-контракт
отдаёт terminal outcome наружу и убирает внутренний retry. Общая операция recovery имеет один бюджет;
создание RPC само по себе не доказывает стабильность потока.

#### Способ решения

Для каждого уровня recovery назначается ровно один владелец и отдельный валидируемый budget:

- stream provider владеет жизненным циклом подписки, локальным transport-reconnect и idle-timeout;
- `FinamTransportManager` один на процесс владеет auth refresh и полной заменой transport generation;
- `AccountReconciler` раннего этапа t-50 владеет Order/Trade catch-up и retry этих unary-чтений; Account
  freshness подтверждается отдельно canonical live-frame apply ack;
- Runner и доменные компоненты получают итог состояния, но не создают параллельные сетевые retry;
- библиотека/managed adapter выполняет одну попытку Subscribe/Recv, без скрытого reconnect;
- стратегия и close guard не выполняют transport recovery; placement retry регулирует t-69.

Один `ReconnectConfig` provider не используется как неявный глобальный конфиг всех уровней. Конфигурация
разделяет как минимум `LocalStreamRecovery`, `AuthRecovery` и `TransportRecovery`; для каждого заданы
`max_attempts`, общий `deadline`, backoff/cap, `stability_window`, а для transport — `circuit_cooldown` и
окно корреляции service families. Нулевые/отрицательные production-значения не получают случайную семантику
«бесконечно»: они либо явно запрещают уровень, либо отклоняются при startup validation. Attempt списывается
на завершившийся неуспехом сетевой шаг, а не на присоединившегося singleflight waiter. Сброс budget происходит
только после подтверждения стабильности ниже.

Reconnect считается успешным не после создания RPC, а только после одного из подтверждений:

- получено первое валидное сообщение нового поколения;
- для допустимо молчащего Order/Trade stream выполнен bounded probe/catch-up; для Account stream успешный
  probe подтверждает только transport stability и не заменяет live frame apply ack;
- stream остаётся открытым в течение настраиваемого `StabilityWindow` и контрольный unary RPC успешен;
  для Account это только transport stability evidence, не account freshness.

До подтверждения стабильности backoff и счётчик попыток не сбрасываются. При кратком цикле
`Subscribe accepted → immediate error` задержка продолжает расти. После стабильной работы счётчик можно
обнулить. Backoff должен иметь full jitter и общий deadline/budget операции; все ожидания прерываются через
`ctx.Done`, для сетевых операций обязательны конечные timeout.

Классификация исходов должна быть явной:

- `Unauthenticated` → общий auth recovery, без локального повтора со старым JWT;
- `Unavailable`, `Internal`, transport reset → локальный reconnect, затем эскалация при корреляции сервисов;
- `DeadlineExceeded` → учитывать, чей deadline истёк; process shutdown не считать сбоем брокера;
- `Canceled`/`context.Canceled` при остановке → штатное завершение без WARN/ERROR;
- `NotFound`, `InvalidArgument`, `PermissionDenied` → terminal/configuration incident без retry;
- повторный `Unauthenticated` после refresh → terminal auth incident либо одна управляемая эскалация
  в замену клиента в общем бюджете, без нового бесконечного цикла;
- пустой `Unknown` → ограниченный retry как неизвестный transient только в рамках общего бюджета, затем
  диагностический terminal outcome.

Полная замена клиента должна иметь cooldown/circuit breaker: после исчерпания поколения новые вызывающие
не запускают немедленно ещё одну замену, а присоединяются к состоянию `OPEN` до следующей разрешённой
пробы. Это предотвращает цикл создания `ClientConn`, JWT-refresher и комплектов stream goroutine при
длительной недоступности Finam.

Создание одного stream по ключу `symbol`/`accountID` должно быть атомарным по контракту §1.3. Сейчас несколько provider
реализуют схему `проверить карту → отпустить lock → создать и Start stream → повторно проверить карту`.
Проигравшая конкурентная goroutine не во всех реализациях закрывает уже запущенный stream, из-за чего
возможны невидимые дубли подписок и утечки goroutine. Нужен keyed singleflight либо запись placeholder
`STARTING` под lock; любой проигравший ресурс обязательно получает `cancel` и дожидается `Close`.

Остановка provider и низкоуровневого stream использует единый lifecycle-контракт §1.3, включая
владение каналами и запрет ожидания goroutine/consumer под mutex.

Наконец, отсутствие цены нужно разделять на две причины: транспорт не получил новый bar и provider получил
bar, но не смог доставить его consumer. Текущая блокирующая отправка в заполненную очередь подписчика может
остановить `dispatchBar` и создать внешне тот же симптом staleness при исправном gRPC. Для t-41 обязательно
контролировать возраст `last_received_bar` отдельно от `last_delivered_bar`, глубину/возраст очереди и время
вызова `SendPrice`; зависший consumer изолируется отменяемым bounded enqueue/worker и эскалируется как
consumer stall.

Минимальная delivery policy входит в t-41: отдельная price queue подписчика хранит bounded
latest-value/coalesced обновления и может вытеснить только более старое обновление той же свечи. Если очередь
заполнена различными минутами и coalesce невозможен, деградирует только этот subscriber/robot: enqueue
завершается bounded `consumer_stall`, вызывается его owner callback, а общий symbol stream и остальные
подписчики продолжают получать бары. Для повторного присоединения consumer выполняется его gap-fill; transport
reconnect из-за этого не запускается.

Order/Trade/Account события молча не отбрасываются. Переполнение их bounded queue завершает текущее
subscription generation с причиной `consumer_stall`, сохраняет readiness=false и запускает catch-up t-50.
Consumer stall никогда не классифицируется как transport failure и сам по себе не создаёт full reconnect.
Размеры очередей, enqueue/callback timeout и high-watermark конфигурируются и валидируются; метрики позволяют
отличить queue wait от времени handler/application.

<a id="catch-up-integration"></a>

### 2. Интеграция с account catch-up t-50

После запуска нового поколения Order/Trade/Account streams менеджер инициирует Order/Trade catch-up через
узкий контракт [раннего этапа t-50](../t-50.%20net-position-reconciliation/proposal.md#account-catch-up).
T-50 объединяет конкурентные чтения, применяет факты существующими order/trade обработчиками и возвращает
результат с account ID и generation. Unary `AccountService.GetAccount` не является catch-up source. Account
state поступает только через live `SubscribeAccount` и canonical t-35 reducer; reducer подтверждает apply
ack отдельно от результата Order/Trade catch-up. Результат старого поколения не восстанавливает readiness
нового. Ошибка применения фактов не маскируется успешным transport probe.

T-41 владеет транспортной частью readiness и оркестрацией запуска; t-50 — результатом применения и
согласованности данных. Transport healthy сам по себе не открывает TradingGate. Успешный unary probe
или StabilityWindow не продлевает freshness risk-state без доказанного актуального payload.
Ранний catch-up t-50 поставляется отдельно от полного net/watermark этапа: для проверки transport
recovery не требуется ждать active risk-manager или завершения t-73. В production интеграции
используется единственный coordinator t-50, а не временная дублирующая реализация в t-41.

Успех catch-up означает успешные GetOrders/GetTrades и подтверждённое применение каждого результата
соответствующим handler. Order reconcile открывает свой recovery gate только после применения всего
snapshot; trade recovery должна быть повторяемой после ошибки, а не `sync.Once`. AccountReducer возвращает
отдельный completion/error либо иной явный ack для валидного live frame текущего поколения. Unary
`GetAccount` не читается и не применяется как account source. Общая readiness остаётся закрытой, пока не
подтверждены Order/Trade catch-up и live Account apply; частичный успех не маскирует ошибку.

Результат содержит account ID, auth/transport/subscription generations и отдельный status каждого источника.
Результат устаревшего поколения не меняет readiness. Одновременные запросы catch-up одного account/generation
объединяются координатором; providers и Runner не запускают параллельные обходы.

Make-before-break использует явный activation barrier, а не сразу направляет два поколения в business
handlers:

```text
создать transport N+1
→ поднять streams N+1 в quarantine и bounded-буфер
→ закрыть open-gate и атомарно опубликовать transport N+1 для новых unary
→ прекратить/отфильтровать N
→ выполнить и применить catch-up N+1
→ слить buffered events через source-specific idempotency/ordering
→ активировать live dispatch N+1
→ снять только те gate reasons, для которых есть отдельный ack
```

Order snapshot/state применяется монотонно по broker state и cumulative filled quantity, trade —
идемпотентно по trade ID. Account payload API не предоставляет отдельного unary catch-up контракта:
`AccountService.GetAccount` не вызывается координатором и не является источником AccountState. Согласно
контракту t-50 `account-state-read`, после смены поколения причина `account_state_stale` снимается только
после получения и успешного применения валидного live Account frame поколения N+1. Если такой кадр не
приходит, Order/Trade catch-up может завершиться, но общий open-gate остаётся закрытым.

### 2.1. Внутренний TradingGate

HTTP `/readyz` остаётся внешним индикатором и не является торговым запретом. Общий TradingGate композиционный:
каждый владелец устанавливает/снимает только свои reason keys, не перезаписывая причины других задач. T-41
публикует `transport_recovering`, `account_catchup_pending`, `price_stale` и generation; t-50 сохраняет
`account_state_stale`/`net_not_reconciled`, t-69 — `placement_unknown`. Во всех этих состояниях новые
открытия запрещены.

Проверка gate выполняется минимум дважды: рано в PositionBook до создания draft и окончательно в Executor
непосредственно перед `PlaceOrder`. Иначе деградация между подготовкой `ExecutionRequest` и сетевым вызовом
даёт TOCTOU-обход. Для этого `ExecutionRequest` получает явный `Intent`; направление BUY/SELL не позволяет
надёжно отличить open от risk-reducing close. Долгоживущий запрос не «замораживает» старое разрешение gate.
Прямой legacy `OrderPlacer.PlaceOrder` не используется live-роботом в обход финальной проверки.

Risk-reducing close не должен автоматически блокироваться общим `not_reconciled`. Он разрешается только для
точно известной persisted позиции при совпадении position ID, отсутствии close/placement in-flight и
`placement_unknown`; прочие position/order guards сохраняются. T-48 потребляет этот directional gate для
обязательного закрытия, а t-69 определяет допустимость повтора размещения. Transport/readiness recovery
никогда не превращает неизвестный результат `PlaceOrder` в разрешение повторить заявку.

### 3. Ограничение шума в логах

#### Решаемая проблема

Сейчас одна физическая неисправность логируется на нескольких слоях. `JwtRefresh` пишет ошибку внутри себя,
`runJwtRefresher` повторно пишет ту же ошибку, каждый вендорный stream пишет пару `ERROR + WARN` на каждую
попытку, а каждый Runner добавляет большой stack trace итоговой ошибки `GetOrders`. При длительном отказе
полезный переход состояния теряется среди повторов. Во время исходного инцидента основной лог также
заполнялся успешным telemetry-событием редуктора счёта. В текущем коде этот per-event success log уже
удалён; t-41 не должна возвращать его при переносе reducer/stream wiring.

#### Способ решения

Логировать нужно переходы recovery state machine, а не каждый внутренний повтор каждого потребителя:

```text
HEALTHY → DEGRADED → RECOVERING → HEALTHY
                            └──→ EXHAUSTED
```

- первый отказ поколения — один `WARN` с `incident_id`, scope, gRPC code и номером generation;
- промежуточные попытки — метрика/`DEBUG`, без stack trace и без дублирования одной ошибки на слоях;
- восстановление — один `INFO` с длительностью, числом попыток и catch-up result;
- исчерпание общего бюджета либо terminal/configuration error — один `ERROR` со stack trace;
- продолжающийся инцидент — rate-limited summary, например не чаще одного раза в минуту, с количеством
  подавленных повторов и временем следующей попытки;
- штатные `Canceled` при shutdown и ожидаемое молчание вне сессии — не выше `DEBUG`;
- секреты, JWT и API key не включаются ни в ошибку, ни в поля лога.

Recovery-логи агрегируются координатором t-41. Низкий слой возвращает ошибку владельцу recovery и не
логирует её повторно. Логи зависимости направляются в контролируемый handler либо отключаются в
managed-режиме; типизированный terminal outcome заменяет разбор текстовых логов библиотеки.

Успешная обработка account events отражается метрикой и при необходимости периодическим агрегированным
DEBUG-summary, но не логом на каждый кадр. Аудитные события изменения бизнес-состояния позиции/заявки
остаются несэмплированными.

Для корреляции без умножения строк нужны поля:

```text
incident_id, recovery_scope, account/symbol, grpc_code,
auth_generation, transport_generation, attempt, next_retry_at,
suppressed_count, duration, outcome
```

Кардинальность Prometheus должна оставаться ограниченной: `incident_id`, текст ошибки, robot/run ID не
используются как labels. Число попыток, подавленных логов и текущее состояние recovery отражаются отдельными
counter/gauge метриками.

### 4. Health, readiness и алертинг

#### Решаемая проблема

Текущее состояние `ready=false` заметно только в per-robot health, тогда как процессный `/readyz` продолжает
отвечать `ok`. Открытая позиция при устаревших ценах не отличается по критичности от неактивного робота без
позиции.

#### Способ решения

Нужно ввести отдельное критическое состояние `open position + in-session + stale prices`. Оно должно:

- инициировать idle-recovery символьного потока;
- делать process readiness отрицательным после заданного grace-периода;
- создавать алерт с robot, symbol, position и возрастом последней цены;
- передавать сведения о деградации потребителям; контроль невыполненного deadline и его критический
  алерт принадлежат t-48.

Признак принадлежащей роботу открытой позиции берётся из account-scoped persisted store-запроса всех held
статусов (`opening/open/closing`) с последним успешно прочитанным snapshot как fallback, а не только из
health активного Runner: остановленный или ещё не поднятый Runner не должен скрывать рыночную экспозицию.
PositionBook служит быстрым кэшем, но не единственным источником process-wide inventory; broker AccountState
добавляет сигнал неизвестной/внешней экспозиции, но не подставляет robot/position identity.
Readiness и TradingGate обновляются атомарными field-level setters; схема
`ProcessSnapshot → mutate → SetProcess` запрещена, поскольку она затирает параллельные stream-флаги.
Все новые setters имеют конкурентные тесты; T-41 добавляет отдельные transport/price/order readiness fields,
а не переиспользует `BrokerOK` с несколькими авторами.

T-41 не формирует IntentClose и не хранит deadline позиции. Вся семантика обязательного закрытия
по свече и wall clock находится в t-48. Даже если транспорт не удалось восстановить, t-48 может
инициировать штатный close через доступный orders API с сохранением order/placement guards.

Новые метрики следуют существующей account-scoped схеме и не меняют label set уже опубликованной метрики
на месте. При несовместимой схеме вводится новое имя и выполняется миграция dashboards/alerts.
Рекомендуемый минимальный набор:

```text
trading_price_stream_idle_timeout_total{account,symbol}
trading_stream_recovery_attempts_total{account,stream,scope,reason}
trading_stream_recovery_state{account,stream,scope,state}
trading_stream_generation{account,stream,kind}
trading_price_stream_last_received_timestamp_seconds{account,symbol}
trading_price_stream_last_delivered_timestamp_seconds{account,symbol}
trading_stream_consumer_queue_depth{account,stream,key,consumer}
trading_robot_open_position_stale{account,robot,symbol}
```

`trading_stream_recovery_state` — one-hot gauge для конечного набора `healthy|degraded|recovering|exhausted`;
при переходе прежняя series обнуляется. `consumer` — bounded identity (`robot` для price, имя process-level
handler для account streams), а не request/order/incident ID. Во всех Vec-метриках `account` остаётся первым
динамическим label. Изменение уже опубликованного label set выполняется только под новым metric name с
одновременной миграцией dashboards/alerts.

### 4.1. Startup, rollback и shutdown composition root

Сейчас клиент создаётся в `BuildContainer` с `context.Background()`, а `cmd/trading_robot/main.go` останавливает
три account provider, но не вызывает `RealtimePriceCandleProvider.Stop` и `finam.Client.Close`. T-41 делает
`RobotProcess`/отдельный runtime owner единственным владельцем manager и предоставляет bounded идемпотентный
`Close(ctx)`.

При частичном startup любой уже созданный client, refresher, stream, reducer и goroutine откатываются в
обратном порядке. Штатный shutdown выполняет:

```text
закрыть admission новых open/placement
→ остановить Supervisor/Runner и price subscribers
→ остановить Bar/Order/Trade/Account providers и producer callbacks
→ дренировать application queues/reducer в пределах deadline
→ отменить AccountReconciler
→ FinamTransportManager.Close: streams → generation context → Client.Close
→ дождаться всех учтённых goroutine
```

Ни startup rollback, ни shutdown не используют `context.WithoutCancel` без отдельного bounded shutdown
context. Фоновая reconcile, пережившая process cancel, не может начать RPC после manager drain.

### 5. Проверки и сценарии

Обязательный сценарий t-41:

```text
price stream замолкает внутри сессии
→ idle detection отделяет transport stall от consumer stall
→ выполняется bounded recovery с единым auth coordinator
→ providers используют новое поколение и сохраняют подписчиков
→ catch-up t-50 применяет факты актуального поколения
→ восстанавливаются доставка и соответствующие компоненты readiness
```

Исходный сценарий «потеря цен → overdue close → closed» перенесён в интеграционную приёмку t-48.
T-41 проверяет восстановление транспорта независимо от торгового решения о закрытии.

Дополнительно должны быть проверены:

- молчание потока вне сессии не вызывает reconnect;
- только валидный не-replay бар сбрасывает idle-таймер;
- N роботов одного символа создают один reconnect;
- owners/subscribers сохраняются после замены транспорта;
- idle-reconnect без `Unauthenticated` не обновляет JWT и создаёт подписку с текущим auth generation;
- `Unauthenticated` запускает один общий refresh, а новая подписка использует auth generation N+1;
- ошибка `JwtRefresh` расходует общий bounded-бюджет и не создаёт бесконечный цикл;
- исчерпание локального reconnect и сбой контрольного unary RPC запускают одну process-wide замену клиента;
- новое поколение клиента поднимает все process-wide streams и выполняет catch-up до снятия transport/
  catch-up reasons; общий open-gate дополнительно ждёт live account freshness по t-50;
- события старого transport generation после переключения игнорируются;
- отмена client context останавливает фоновый JWT-refresher;
- `Close` безопасен до Start, во время Subscribe/Recv/callback и после terminal outcome; нет ожидания под mutex;
- application backoff не сбрасывается до подтверждения стабильности;
- retry providers и account coordinator объединены и не умножаются на число Runner;
- `InvalidArgument`/`PermissionDenied` не получают дополнительный application retry, пустой `Unknown`
  ограничен общим бюджетом;
- cooldown transport circuit breaker не допускает шторм создания клиентов и goroutine;
- конкурентный `Start/Run` одного account/symbol оставляет ровно один stream и закрывает проигравшие ресурсы;
- повторный конкурентный wrapper-`Close` идемпотентен и ограничен deadline;
- transport stall отличается от заполненной очереди или зависшего `SendPrice`, consumer stall не запускает
  бессмысленный reconnect транспорта;
- одновременный `Unauthenticated` трёх account-level streams запускает ровно один `JwtRefresh`;
- ни один stream не переподписывается со старым auth generation;
- успешный refresh пересоздаёт Order/Trade/Account streams и запускает единый catch-up;
- недоступный AuthService создаёт один общий bounded backoff вместо трёх независимых reconnect-циклов;
- новые auth-сбои во время backoff присоединяются к текущему singleflight recovery;
- transport/catch-up readiness остаётся false до завершения stream startup и catch-up, а общий open-gate —
  также до отдельного live freshness evidence t-50;
- вне торговой сессии отсутствие account-событий не запускает reconnect, но `Unauthenticated` обрабатывается;
- внутри торговой сессии одно лишь отсутствие Order/Trade/Account событий также не запускает reconnect;
  пропущенные Order/Trade facts обнаруживает и применяет периодический единый catch-up t-50, Account freshness
  истекает по TTL и не обновляется до live frame apply ack;
- после исчерпания auth-recovery создаётся один критический исход без лог-шторма;
- исчерпание reconnect при открытой позиции отражается в readiness и алертинге;
- один account-level отказ создаёт один WARN начала, rate-limited summary и один итоговый INFO/ERROR;
- ошибки refresh не дублируются одновременно библиотекой, refresher и координатором;
- shutdown/cancel не создаёт WARN/ERROR;
- высокочастотные успешные события счёта не заполняют основной incident log;
- остановка процесса во время idle-reconnect не оставляет горутин и проходит с `-race`;
- каждый Bar/Order/Trade/Account stream возвращает terminal outcome ровно один раз при EOF, отмене,
  ошибке первоначального Subscribe и ошибке Recv;
- первоначальная ошибка Subscribe не вызывает self-deadlock; конкурентные Close не дают double-close;
- Subscribe accepted → immediate error не сбрасывает backoff; cancel прерывает Subscribe/Recv/backoff;
- NotFound/InvalidArgument/PermissionDenied не ретраятся; повторный Unauthenticated после refresh
  не создаёт цикл со старым JWT;
- process-wide смена поколения запрещает новые RPC старого клиента и завершает JWT-refresher;
- при `FullReconnectEnabled=false` условие полной замены закрывает placement admission и оставляет процесс
  degraded без создания N+1/закрытия старого ClientConn; локальный reconnect и auth refresh продолжают работать;
- локальная переподписка без замены ClientConn меняет subscription generation; старые кадры и
  terminal outcome не изменяют состояние новой подписки;
- migration plan сохраняет recovery всех streams: Order/Trade восстанавливаются через t-50 catch-up,
  Account freshness — через live frame и apply ack canonical reducer;
- catch-up result старого поколения не восстанавливает readiness; ошибка t-50 сохраняет деградацию;
- transport probe не обновляет время актуальности старого account payload и не открывает risk gate;
- ошибка применения Order/Trade snapshot оставляет catch-up незавершённым; ошибка Account frame apply ack
  оставляет `account_state_stale` и общий open-gate закрытым;
- неудачный первый trade catch-up можно безопасно повторить; `sync.Once` не маскирует ошибку;
- одинаковый broker timestamp текущей свечи допустим, replay более старого бара не продлевает freshness;
- reconnect выполняет gap-fill и не возвращает price readiness до монотонного слияния history/live;
- schedule cache пересчитывает `InSession(now)` на границах интервала и не кэширует готовый bool;
- timeout срабатывает на границе `age >= IdleTimeout`; старый timer/generation не reconnect-ит новый stream;
- выход из ночной/внутридневной паузы даёт полный `IdleTimeout` от `ActiveFrom`, а не немедленный reconnect
  из-за возраста последней свечи предыдущей сессии;
- price consumer stall использует bounded coalescing, account consumer stall не теряет события молча;
- consumer stall одного price subscriber не блокирует reader и других роботов общего символа;
- деградация между созданием `ExecutionRequest` и `Executor.Place` запрещает open на финальной проверке;
- `PlaceOrder` не оборачивается в generic auth/transport retry; один attempt создаёт не более одного RPC;
- make-before-break не доставляет одновременно два поколения в business handlers, а overflow quarantine
  buffer оставляет gate закрытым;
- unary `GetAccount` не вызывается как catch-up source и не меняет состояние; без live account-frame нового
  поколения и его apply ack `account_state_stale` остаётся;
- partial startup и shutdown во время Subscribe/Recv/catch-up закрывают manager/client/refresher без
  `context.WithoutCancel`-операций после drain;
- local fork compile-test покрывает весь реально используемый legacy API и не требует неиспользуемых streams;
- обновление upstream сравнивает только allowlist `UPSTREAM_FILES.md` и не расширяет поддерживаемую поверхность;
- lifecycle/reconnect тесты локального модуля и приложения проходят многократно с `-race` и проверкой
  утечек goroutine; production terminal behavior не эмулируется одним ручным закрытием fake-channel.

## Принятые решения после ревью

### D1. Silent half-open естественно молчащих account-level streams

У Order/Trade streams допустимы долгие периоды без сообщений, поэтому idle timeout даёт ложные reconnect.
Успешный unary probe проверяет transport/service, но не доказывает, что конкретный server-streaming RPC ещё
доставляет события. Политика t-41 обязана честно различать «stream terminal outcome наблюдаем» и
«silent half-open не доказан».

Принят простой вариант: зависание не определяется по молчанию; correctness обеспечивает периодический единый
catch-up t-50, а stream пересоздаётся только по terminal/auth/consumer/correlated transport evidence.
Broker-supported heartbeat или planned rotation могут быть отдельным будущим улучшением при появлении
доказанной необходимости и не входят в t-41.

### D2. Production full reconnect до durable t-69

Без persisted attempt и `placement_unknown` timeout/cancel/закрытие старого ClientConn не доказывает, была ли
заявка принята брокером. T-41 не должна изобретать неполный in-memory resolver.

Принят простой вариант: production full reconnect не активируется до приёмки durable-фазы t-69. Manager
закрывает admission и остаётся degraded, не закрывая старое соединение автоматически. T-41 реализует и
тестирует механизм под выключенным production feature flag; включение разрешается после durable
intent/attempt, unknown outcome и targeted reconciliation t-69.

Оба решения не разрешают текущий `RetryUnauthenticated`/`PlaceRetry` после недоказанного сетевого исхода.

## Обязательный завершающий этап: обновление domain-skill по Finam gRPC

После реализации и финальной верификации t-41 обязательно обновить существующий проектный skill
`.claude/skills/domain/finam-grpc-client.md`. Это самостоятельный завершающий артефакт задачи, а не побочная
правка в ходе реализации: skill должен описывать подтверждённое итоговое поведение кода, а не предварительный
дизайн proposal. T-41 не получает итоговый статус COMPLETE, пока эта задача не выполнена и не проверена.

### Решаемая проблема

Текущий skill описывает сервисные клиенты, DI и базовую авторизацию, но не фиксирует фактическую модель
короткоживущего JWT, различие unary/streaming RPC, поколения авторизации и транспорта, а также правила
координированного recovery. Без этого следующий разработчик может ошибочно считать, что `JwtRefresh`
автоматически обновляет уже открытые стримы, добавить второй независимый reconnect-контур или снова создать
массовые retry всех account-level streams с одним невалидным токеном.

### Что должно войти в skill

- жизненный цикл `finam.Client`: API-key → `AuthService.Auth` → JWT → `TokenAgent` → `PerRPCCredentials`;
- периодический и реактивный JWT refresh, их назначение и stopping condition;
- различие unary RPC и server-streaming RPC: новый JWT применяется только к новому RPC;
- правило пересоздания streaming RPC после refresh;
- разделение `AuthGeneration` и `TransportGeneration`;
- обязанности `FinamTransportManager`, singleflight и общий auth-backoff;
- уровни recovery: локальный stream reconnect → общий auth refresh → полная замена `finam.Client`;
- политика price stream внутри/вне торговой сессии;
- политика Order/Trade/Account streams вне торговой сессии;
- контракт вызова catch-up t-50 и проверки его generation перед возвратом readiness;
- классификация `Unauthenticated`, `Unavailable`, `DeadlineExceeded`, `Canceled`, `NotFound`;
- lifecycle контекста клиента и порядок остановки stream → cancel → `Client.Close`;
- запрет вложенных конкурирующих reconnect-контуров;
- managed-stream контракт, `StreamEvent`/terminal outcome и правила трёх generations;
- выбранный узкий локальный модуль `third_party/go-finam-grpc` и его поддерживаемая API-поверхность;
- правило не сопровождать неиспользуемые streams и порядок добавления нового метода по потребности;
- selective upstream sync через `UPSTREAM.md`/`UPSTREAM_FILES.md` и фиксацию происхождения изменений;
- границу legacy compatibility API и обязательный managed API для production wiring;
- требования к логам, метрикам и тестам recovery без публикации секретов.

### Структура и критерии качества

Skill должен остаться компактным entrypoint без копирования proposal или документации SDK. В основной файл
попадают только факты и инварианты, которые меняют инженерные решения. Если подробная таблица ошибок,
диаграмма поколений или процедура диагностики заметно раздувают entrypoint, их следует вынести в
`references/transport-recovery.md` и дать точную ссылку, когда эту reference читать.

Перед обновлением нужно сверить skill с фактически реализованными интерфейсами и тестами. После обновления:

1. проверить отсутствие противоречий с `domain/price-provider.md`, `domain/order-management.md` и
   `domain/robot-supervisor.md`;
2. проверить, что skill не содержит API или гарантий, которых нет в итоговом коде;
3. убедиться, что описание точно различает refresh JWT, пересоздание RPC и замену `ClientConn`;
4. выполнить предусмотренную проектом проверку skill-builder и зафиксировать новые доменные грабли;
5. при наличии валидатора формата skill запустить его для каталога skill.

### Момент выполнения

Обновление skill выполняется только после последнего checkpoint и апрува реализации, в соответствии с
финальным шагом AGENTS.md и `.claude/promts/skill-builder/sb-update.md`. До этого этапа в plan должна быть
явно выделена обязательная отдельная задача с артефактом `.claude/skills/domain/finam-grpc-client.md` и,
только если это действительно потребуется по объёму,
`.claude/skills/domain/references/transport-recovery.md`. Acceptance criteria этой задачи включают
прохождение skill-builder flow, сверку с фактическими интерфейсами локального модуля и отсутствие старых
утверждений о внешней библиотеке как runtime-реализации.

## Предлагаемый порядок реализации

1. **Локальный модуль и compatibility baseline.** Создать selective fork, зафиксировать provenance/
   allowlist, перенести только используемый API и доказать compile-совместимость текущих потребителей.
2. **Managed lifecycle.** Реализовать общий one-attempt core, terminal outcome, `StreamEvent`, безопасные
   Start/Close, Client/JWT lifecycle и legacy adapters без скрытого reconnect.
3. **Общий recovery.** Реализовать generation-bound transport access, auth/reconnect singleflight, bounded
   backoff, stability confirmation, замену клиента, circuit breaker и классификацию исходов.
4. **Catch-up и placement boundaries.** Подключить ранний coordinator t-50, ack применения и generation
   fencing; запретить unsafe retry mutating RPC, добавить выключенный production feature flag full reconnect
   и зафиксировать его включение только после приёмки durable-фазы t-69.
5. **Providers и TradingGate.** Перевести Bar/Order/Trade/Account, добавить session-aware idle detection,
   gap-fill, сохранение subscribers, backpressure policy и directional gate.
6. **Наблюдаемость и приёмка.** Проверить transport/readiness сценарии, selective upstream sync, отмену,
   `-race` и утечки.
7. **Обновление skill.** После финального checkpoint и апрува обязательно обновить
   `.claude/skills/domain/finam-grpc-client.md` по skill-builder flow; только затем закрыть t-41.

Это фазы одной задачи, а не новая независимая t-49. Ранние исправления можно принимать отдельно,
но завершение t-41 требует всех гарантий managed transport. Незавершённая фаза не объявляется
доказательством полного отсутствия скрытого reconnect или lifecycle-дефектов.

## Границы и зависимости

- T-41 — единственный владелец transport recovery, включая поглощённую t-49. Runtime-реализация — узкий
  локальный модуль; правка module cache или внешней зависимости без provenance/тестов результатом не считается.
- Вынос локального модуля в отдельный репозиторий, его публикация и release process выполняются отдельной
  задачей после стабилизации API; t-41 обязана лишь сохранить автономность модуля для такого переноса.
- T-50 владеет account catch-up/read API/freshness; её ранний coordinator нужен для интеграционной
  приёмки t-41. T-73 владеет net/watermark, но не является предпосылкой managed streams.
- T-48 владеет всеми deadline/close правилами и не ожидает завершения всей t-41 для wall-clock guard.
  Совместный сценарий восстановления цен и закрытия проверяется при интеграции в t-48.
- T-69 владеет placement outcome и safe retry. Восстановление транспорта не разрешает повтор PlaceOrder;
  production full reconnect остаётся выключенным до приёмки durable-фазы t-69.
- T-36/t-50 потребляют generation/loss evidence t-41; свежесть данных не выводится из одного healthy RPC.
- Не входят торговые правила открытия/закрытия, persisted deadline, самостоятельный account reconciler,
  risk-policy, вычисление broker/local watermark и автоматические корректирующие сделки.

## r9 — Account freshness: 24 часа, принято пользователем

Account max_age = 24 часа (86400 секунд). Отсчёт от ReceivedAt успешно обработанного кадра
текущего поколения, включая дубликаты без записи в БД. При возрасте >= 24ч состояние stale;
смена поколения требует нового Account ack. Это не интервал periodic catch-up.
Решение пользователя не является выводом о гарантированной частоте брокерских сообщений.
Компромисс: при молчании текущего потока age-проверка может не отклонять старое состояние до 24ч;
другие recovery/gate причины продолжают действовать независимо.
Остались periodic interval/budgets и raw bounds, затем независимый SPEC-03 r9.
Код/config runtime не менялись; это уточнение постановки. Runtime/tests NOT_RUN.

## r10 — Приняты cadence/budget и метрики клиента

Пользователь принял periodic 30м, jitter ±60с, общий pass deadline 30с и максимум 15 RPC attempts,
включая повторы. Добавлены REQ/AC-REC-014, REQ-OBS-009/010, AC-OBS-010/011, CON-OBS-006:
RPC counts, latency, errors, stream lifecycle и budget exhaustion. Account freshness остаётся 24ч.
Открыты raw-only queue/timeout bounds; независимый SPEC-03 r10 ещё предстоит.
Это постановка; runtime код/config не менялись, tests/broker/DB NOT_RUN в этом проходе.

## r11 — Метрики streams, 2026-10-12

По запросу пользователя добавлены REQ-OBS-011/012, AC-OBS-012/013, CON-OBS-007: ingress vs
processing, dedup/late/raw-only, очереди, current evidence/awaiting, recovery до readiness и Account
freshness. Process-level RPC без account label явно отделены от account-scoped series (REQ-OBS-008).
Existing metrics сохраняются, новые имена только для новой семантики; новые silence policies не вводятся.
Реализация не выполнялась; runtime/tests NOT_RUN. Независимый SPEC-03 r11 предстоит; raw bounds открыты.

## r12 — Граница raw intake и вся доступная история, 2026-10-12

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
