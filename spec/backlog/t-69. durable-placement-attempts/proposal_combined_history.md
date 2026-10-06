# Proposal: Неопределённый исход размещения заявки и безопасный повтор (t-58)

> Историческая исходная постановка до разделения. Содержит обе области — раннюю decimal-фазу t-58 и
> durable placement stage t-69; не является нормативной постановкой ни одной из задач.

Статус: BACKLOG / PROPOSAL. Приоритет: P0 — безопасность реальных заявок.
Актуализировано: 2026-10-02 — по результатам code review против текущего placement/order/recovery пути.

## Источники

- [Архитектурное ревью — ошибка размещения не доказывает отсутствие заявки](../../../ARCHTECTURE_REVIEW.md#placement-unknown).
- [Архитектурное ревью — порядок P0-улучшений](../../../ARCHTECTURE_REVIEW.md#placement-safety-p0).
- [Анализ t-36, замечание 3](../../t-36.%20aggregate-risk-limits/proposal_analyze.md#placement-unknown).
- [t-36 — агрегатные риск-лимиты](../../t-36.%20aggregate-risk-limits/proposal.md), R4 и зависимости.
- [t-41 — managed transport и запрет generic retry mutating RPC](../../t-41.%20price-stream-staleness-closing/proposal.md#managed-transport).
- [t-63 — account scope и typed order identity](../../t-63.%20account-identity-scoping/proposal.md).
- [t-65 — ordering результата размещения и order stream](../../t-65.%20close-order-stream-race/proposal.md).

## Что нужно сделать

Выделить неопределённый исход отправки заявки в самостоятельный контракт `placement_unknown`.
Timeout, EOF, отмена контекста после возможной отправки или разрыв соединения не должны автоматически
означать, что брокер отклонил заявку. Правило применяется и к open, и к close, включая повторное
закрытие, восстановление после рестарта и takeover другим процессом.

До обращения к брокеру сохранять идентичность и состояние попытки размещения. После неопределённого
исхода сначала выполнять адресную сверку с брокером и только по доказанному результату разрешать
следующее действие. Повторная доставка intent и конкурентное восстановление не должны создавать
вторую заявку по ещё не разрешённой попытке. Если доказать отсутствие заявки нельзя, сохранять
неопределённость и блокировку конфликтующего действия с операторской диагностикой.

Задача предоставляет постоянный, проверяемый исход размещения для риск-контура t-36 и владеет schema/store
самой placement-attempt, её состояниями, доказательствами и resolver. Расчёт размера и решение
CheckAndReserve остаются в t-36; schema/store, первичная запись и бухгалтерия именно risk-reservation при
partial fill/release принадлежат t-59. Проверка и запись reservation выполняются одной транзакцией
t-36/t-59; broker RPC всегда находится вне неё.

## Зачем это нужно

В текущем коде ошибка `PlaceOrderWithComment` превращается в `Success:false`. Для open книга может
перевести позицию в `failed`, хотя заявка уже принята брокером. Для close фасад повторяет размещение:
первая заявка может исполниться вместе со второй и перевести позицию через ноль.

Риск усиливается при падении процесса: `Executor.seen` и pending-гейты находятся в памяти. После
рестарта нельзя использовать их как доказательство того, что внешнего эффекта не было. В t-36 та же
неопределённость способна привести к преждевременному освобождению reservation и повторному расходованию
лимита счёта.

## Что уже есть в коде

- [Executor.Place](../../../internal/trading_robot/executor/executor.go) подавляет повтор `RequestID`
  через process-local `seen`; `PlaceRetry` обходит этот дедуп.
- [RobotPositionFacade.placeCloseWithRetry](../../../internal/trading_robot/position/facade.go)
  считает `err != nil` либо `!Success && !Critical` основанием для повторной закрывающей заявки.
- [PositionBook.applyOpenResult](../../../internal/trading_robot/position/book.go) при неуспехе
  переводит позицию в `failed` и снимает pending.
- `Executor` отличает критическую ошибку сохранения уже размещённой заявки, но успешное принятие
  брокером и состояние локального персиста ещё не представлены независимыми фактами.
- [OrderPlacer](../../../internal/trading_robot/order_management/order_placer.go) передаёт comment
  `robotID:positionID:side`; это связь заявки с позицией, но не уникальный идентификатор попытки.
- `OrderPlacer.place` оборачивает mutating RPC в `RetryUnauthenticated(..., 1, ...)`, поэтому один вызов
  Executor сейчас может выполнить два `PlaceOrder`; внешний close retry образует второй уровень повторов.
- Broker proto уже содержит `Order.ClientOrderId` с лимитом 20 символов, но код его не задаёт и не переносит
  в `OrderStateEvent`, `BrokerOrder` или постоянную identity попытки. `GetOrder` принимает только broker
  `OrderId`; при потерянном ответе этого ID ещё нет, поэтому поиск по client ID требует доказанной полноты
  `GetOrders`/истории либо другого подтверждённого API-контракта.
- Order-stream, trade-stream и [recovery](../../../internal/trading_robot/position/book_recovery.go)
  уже умеют применять известные заявки/исполнения. Этот путь нужно переиспользовать.

<a id="decimal-fill-path"></a>

## Ранний этап: сквозная точность исполненных quantities

Из t-36 R2 перенесено устранение потерь дроби в ExecutionResult, OrderStateEvent, GetOrders/BrokerOrder,
live/recovery и записи filled_quantity. На всём пути используется decimal.Decimal; промежуточный int64
и IntPart() запрещены. Уже точные trade facts и готовый order/fill контур переиспользуются.
Это самостоятельная фаза приёмки внутри t-58, отдельный t-NN не создаётся.

- Проверить адаптеры, события, executor results, persisted facts и recovery; одна величина исполнения
  должна сохраняться без усечения и повторного суммирования cumulative order и отдельных trade facts.
- Невалидный broker decimal не превращается молча в ноль: parse/validation error сохраняет fail-closed
  состояние и диагностику, не разрешает status transition, release или повтор заявки.
- Ранний order-state может сохранить cumulative fill до materialization `finam_orders`; позднее создание
  payload использует максимум уже наблюдённого и нового cumulative значения, не затирая ранний fill.
- Сценарий fill=0.5 проходит live, GetOrders и restart/recovery с тем же quantity.
- После входа 10 и подтверждённого close 4 остаток для следующего действия равен 6.
- Live/recovery дубли и порядок доставки не меняют итог; атомарную reservation бухгалтерию проверяет t-59.
- T-62 определяет единицы broker quantity/lot/multiplier и шаг, эта фаза исправляет представление фактов.

Фаза нужна net-сверке t-50, accounting t-59 и safe close retry самой t-58. Она не зависит от t-36,
net gate или risk reservations и поставляется до использования исполнений этими контурами.

## Проверенная поверхность Finam API и безопасный baseline

- В vendored proto `Order.ClientOrderId` объявлен как уникальный идентификатор длиной не более 20 символов;
  `Comment` допускает до 128 символов. Это подтверждает наличие полей, но не доказывает broker-side
  идемпотентность повторного `PlaceOrder`, срок уникальности и полноту выдачи терминальных заявок.
- `GetOrder(account, orderID)` адресуется только по broker `OrderId`. После потери ответа попытка знает
  собственный client ID/comment, но ещё не знает `OrderId`; поэтому одиночный `GetOrder` не является
  resolver этого окна.
- Без подтверждённой гарантии поиска/идемпотентности автоматический resend неизвестной попытки запрещён.
  Полезный безопасный результат задачи при этом сохраняется: обнаруженная заявка разрешается как accepted,
  явный broker reject — как rejected, а недоказанное отсутствие остаётся unknown с операторской диагностикой.
- До requirements нужно зафиксировать evidence по sandbox/официальному контракту: echo client ID в
  Place/GetOrders/order stream, область и срок уникальности, видимость terminal/filled/cancelled заявок,
  поведение дубликата client ID. Отсутствующая гарантия явно отмечается как ограничение, а не заменяется
  ожиданием grace-периода.

## Требования

### R1. Разделение исходов

- Контракт размещения использует типизированный outcome, а не сочетание `Success/Critical`, и явно
  различает `accepted`, `rejected` и `placement_unknown`.
- `accepted` означает подтверждённое принятие заявки; это не означает полного исполнения.
- `rejected` допустим только при доказанном непринятии/неотправке заявки. Классификация ошибок
  основывается на проверенном allowlist семантики API и стадии попытки, а не на одном факте `err != nil`.
  Локальная validation/persist-ошибка до durable перехода в `dispatching` является доказательством
  `not_sent` и разрешает outcome `rejected`; явный broker reject без идентификатора и fill также может
  стать `rejected`; все прочие неоднозначные ответы — unknown.
- Timeout, EOF и потеря ответа после возможной отправки дают `placement_unknown`.
- Любой доказанный broker order identity либо положительный executed quantity означает наличие внешнего
  эффекта и не может классифицироваться как `rejected`, даже если ответ имеет terminal cancel/reject status.
- Успешный ответ брокера с ошибкой записи в БД не превращается в `rejected`: durable attempt остаётся
  `dispatching/placement_unknown`, известные в памяти broker IDs используются для bounded повторной записи,
  а после crash заявка восстанавливается по стабильному client ID/comment. Нельзя утверждать, что broker IDs
  сохранены, если commit их записи не подтверждён.
- Отмена или reject после partial fill не доказывают отсутствие внешнего эффекта: исполненная часть
  сохраняется, отдельно подтверждается неисполненный остаток.

### R2. Постоянная идентичность и состояние попытки

- До внешнего side effect записываются account, robot, position, symbol, side, intent/request ID,
  идентификатор попытки, quantity и состояние размещения. Ошибка этой записи запрещает отправку.
- Минимальная state machine: `prepared → dispatching → accepted|rejected|placement_unknown` и
  `placement_unknown → accepted|rejected` только с новым доказательством. `prepared` означает, что RPC ещё
  запрещён; процесс атомарно и единожды переводит строку в `dispatching` до входа в transport call.
  Crash после этого перехода консервативно даёт unknown, даже если фактический RPC мог не начаться.
- Один attempt выполняет не более одного mutating `PlaceOrder` RPC. `RetryUnauthenticated`, transport
  reconnect и facade retry не могут повторно вызвать PlaceOrder внутри той же попытки. После доказанного
  reject политика может создать новый attempt с новым attempt/client ID под тем же logical intent.
- T-58 владеет таблицей/репозиторием placement-attempt и аудитом переходов. `finam_orders` и typed
  `OrderRef` t-63 хранят подтверждённые broker facts; reservation schema/accounting остаются t-59.
- Account приходит по явному ExecutionRequest-контракту t-63. До создания попытки и broker RPC
  проверяется process/request/robot/position account; retry и targeted recovery используют account
  исходной сохранённой попытки. Смена transport generation, runner или конфигурации не перепривязывает attempt.
- Логический intent и отдельная попытка различаются: разрешённый повтор после доказанного отказа
  имеет собственную корреляцию и не маскирует предшествующую попытку.
- Уникальные ограничения и атомарный claim обеспечивают не более одной attempt, не разрешившей следующее
  конфликтующее действие позиции, и не более одного sender для attempt. Placement-outcome `accepted` сам
  по себе не снимает action-gate: активная/неисполненная заявка удерживает его до order/fill evidence.
  In-memory `seen` может остаться только bounded оптимизацией; lease takeover, смена transport generation
  или истечение TTL не переводят `dispatching` обратно в `prepared`.
- Crash после записи до отправки и crash после отправки до записи ответа восстанавливаются
  консервативно. Недоказанная попытка не возвращается автоматически в состояние «можно отправить».
- Каждая attempt получает стабильный broker `client_order_id` длиной не более 20 символов с DB uniqueness
  минимум в account scope. Алгоритм кодирования детерминирован, collision проверяется до RPC. Comment получает
  versioned backward-compatible attempt token; parser принимает legacy `robotID:positionID:side` и новый
  формат, не ломая существующую атрибуцию. Ни одно из полей само по себе не объявляется exactly-once.

### R3. Адресная сверка и безопасный повтор

- После `placement_unknown` выполняется targeted reconciliation конкретной попытки: по broker ID,
  client-order ID либо доказанно однозначной корреляции.
- Client-order ID и attempt token проходят через PlaceOrder, Place response, order stream, GetOrders DTO,
  store evidence и recovery. При уже известном broker OrderId используется `GetOrder`; без него выполняется
  bounded поиск в источнике, для которого доказана видимость terminal orders, и сопоставляются account,
  symbol, side и quantity, а не только свободный comment.
- Сверка учитывает активные и терминальные заявки и исполнения; одного списка активных заявок
  недостаточно. Пустой ответ, одиночный `not found` или истечение grace-периода сами по себе не
  доказывают непринятие из-за возможной задержки видимости.
- Критерий подтверждённого отсутствия формулируется на основе реальных гарантий API. При отсутствии
  такого критерия результат остаётся unknown, автоматический повтор запрещён.
- Retry адресного чтения ограничен и отменяем. Исчерпание бюджета сверки даёт диагностику и сохраняет
  блокировку, а не разрешает повтор размещения.
- Подтверждённая заявка применяется через существующие order/fill-пути. Live-событие, ответ сверки и
  повторный recovery обрабатываются идемпотентно по typed `OrderRef`/attempt и не регрессируют подтверждённое
  состояние. Late live fact способен разрешить attempt даже до materialization `finam_orders`.
- Перед допустимым повтором close заново определяется оставшийся объём с учётом всех подтверждённых
  исполнений: `max(open_filled - confirmed_close_filled, 0)` в broker quantity units; исходный size не
  отправляется вслепую. Нулевая величина завершает действие без нового RPC.

### R4. Книга, закрытия и восстановление

- Unknown-open не становится доказанно `failed`, unknown-close не снимает защиту от дублирующего close.
- Пустой GetOrders/history snapshot для `opening` с unresolved attempt не вызывает существующий
  `failOpeningUnconfirmed`; position остаётся held/opening, а resolver продолжает работу. Явный reject без
  fill может перевести open в failed только после сохранения доказательства на attempt.
- Повтор сигнала, рестарт робота/процесса и смена владельца не обходят постоянный гейт попытки.
- Гейт блокирует конфликтующие действия по затронутой позиции; независимые позиции не блокируются
  без причины. Восстановление unknown должно продолжаться и после остановки породившего его runner.
- Разрешённость close при stale risk-state в t-36 не разрешает дублирование уже отправленного
  unknown-close. При неопределённости сначала устанавливается факт исполнения предыдущей попытки.
- Сохраняются доказательства разрешения: источник, время/версия сверки, broker IDs, исполненный
  объём, client-order ID, transport/auth generation, причина перехода и идентификатор попытки.
- Результат размещения, order/trade stream и recovery сохраняют ordering/terminal-evidence гарантии t-65:
  совпадение только position/status не подменяет доказательство той же attempt/order identity.

### R5. Контракт с t-36 и наблюдаемость

- T-58 предоставляет читаемый после рестарта исход попытки и доказательства его изменения. T-36
  связывает первичную reservation с intent/attempt; t-59 идемпотентно применяет fill/release к capacity.
- Unknown, crash и TTL не являются разрешением освободить capacity. Доказанный cancel освобождает
  только неисполненную часть; фактическая экспозиция учитывается отдельно в t-36.
- Логи связывают account/robot/position/intent/attempt/order; метрики показывают количество и возраст
  unknown, исходы сверки и подавленные повторы. Request/order IDs не используются как labels метрик.

## Проверки и критерий приёмки

- Брокер принял open, ответ потерян: позиция не объявляется failed, повторного размещения нет;
  обнаруженная заявка применяется один раз.
- Брокер принял close, ответ потерян: facade/transport не создают второй close и не переворачивают позицию.
- Брокер подтвердил непринятие: разрешённый политикой повтор сохраняет отдельную попытку и корреляцию.
- Первый запрос сверки пустой, заявка появляется позднее: до подтверждения повтор не размещается.
- Заявка успела исполниться и исчезла из активного списка: история/исполнения предотвращают дубль.
- Partial fill с последующей отменой сохраняется; повтор close ограничен подтверждённым остатком.
- Crash в окнах «запись → отправка», «отправка → ответ» и «ответ → персист» не даёт слепого повтора.
- Crash после `prepared`, но до `dispatching`, допускает единственный claim/send; crash после durable
  `dispatching`, но до фактического RPC, остаётся unknown и не разрешает автоматический send.
- Два процесса после takeover/recovery не отправляют одну unresolved-попытку дважды.
- Чужой account в request не создаёт attempt и не вызывает PlaceOrder. Close и recovery после
  появления нового робота (B, name) сохраняют account старой позиции/attempt (A, name).
- Live-событие и результат targeted query приходят в любом порядке без дубля или регрессии состояния.
- Ошибка записи принятой заявки не приводит к повтору; ошибка записи намерения запрещает первую отправку.
- `Unauthenticated`, timeout и reconnect приводят максимум к одному PlaceOrder на attempt; auth recovery
  происходит отдельно и не переигрывает mutating closure.
- Client-order ID/comment новой attempt проходят Place/GetOrders/live/recovery; legacy comment продолжает
  разбираться. Пустой GetOrders при unresolved open не вызывает `opening → failed`.
- Невалидный decimal и ранний cumulative fill до materialization не превращаются в ноль и не теряются;
  `0.5` остаётся `0.5` после любого порядка live/GetOrders/persist/restart.
- Истечение TTL, исчерпание retry сверки и остановка runner сохраняют unknown и возможность диагностики.
- Контракт для t-36/t-59 не выдаёт разрешение освободить резерв по timeout/TTL; интеграционные проверки
  фактической capacity и partial-fill accounting выполняются в t-59.

## Зависимости и границы

- T-58 реализуется независимо от active risk-manager; сначала принимает decimal-фазу, затем
  исправляет опасный retry open/close. Account-scoped attempt использует identity из
  [t-63](../t-63.%20account-identity-scoping/proposal.md); decimal-фаза не ждёт её миграций.
  Для [t-36](../../t-36.%20aggregate-risk-limits/proposal.md) это обязательная предпосылка безопасного
  lifecycle reservations, а не необязательное улучшение после включения лимитов.
- [t-51 — протекции сверки](../t-51.%20reconciliation-protections/proposal.md) пересекается по targeted
  query, recent-order protection и in-flight resolution. Для неопределённого размещения владельцем
  протокола является t-58; общий reconciliation-контур должен переиспользовать его, не создавать второй.
- [t-50 — net-position reconciliation](../../t-50.%20net-position-reconciliation/proposal.md) остаётся
  отдельным уровнем: совпадение broker net не доказывает исход конкретной заявки.
- [t-59 — partial-fill reservation accounting](../t-59.%20partial-fill-reservation-accounting/proposal.md)
  потребляет доказанный исход t-58 и освобождает только подтверждённый неисполненный остаток.
- [t-54 — порядок заявок](../t-54.%20order-scheduling-policy/proposal.md) не заменяет постоянную
  идемпотентность и доказательства безопасного retry; общая очередь символа в t-58 не вводится.
- [t-41 — транспорт и владение reconnect](../../t-41.%20price-stream-staleness-closing/proposal.md#managed-transport) не поглощается этой
  задачей. T-41 удаляет generic placement retry и оставляет full reconnect выключенным до durable-фазы
  t-58; итоговая интеграция обязана иметь одного владельца attempt и ровно один mutating RPC на attempt.
- [t-65 — close/order-stream race](../../t-65.%20close-order-stream-race/proposal.md) владеет ordering
  position transitions и evidence-aware terminal cleanup. T-58 потребляет эти гарантии и добавляет durable
  attempt gate/resolver, не вводя второго автора `closed` и не откатывая per-position/DB serialization.
- Не входят: формула sizing, risk-policy, бухгалтерия reservations/capacity, общий broker-net reconciler,
  manifests роботов, автоматические компенсирующие сделки и универсальный message broker/outbox.
- Постоянный журнал попыток ограничен торговым путём этого микросервиса. До завершения requirements нужно
  приложить evidence по client-order ID/истории Finam API; неподтверждённые гарантии оформляются как
  fail-safe ограничение без автоматического retry, а не как предположение реализации.

## Сложность

Высокая. Основная сложность — доказуемое разрешение неопределённости на границе PostgreSQL и брокера,
согласование live/recovery и безопасный close retry без ложного обещания exactly-once.
