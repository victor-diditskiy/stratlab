# Ревью proposal t-41 против исходного кода

Дата: 2026-10-01

Режим: повторный цикл, анализ и однозначные уточнения спецификации

Проверено: текущий proposal, production wiring, четыре stream provider, price delivery,
order placement, health/readiness, upstream go-finam-grpc v0.8.1, связанные t-48/t-50/t-69/t-49.

## Итог

После внесённых уточнений и выбора простых вариантов D1/D2 proposal готов для следующего шага проектирования
requirements/AC. Открытых продуктовых решений по результатам этого review не осталось. Локальный selective
fork технически реализуем, реально используемые интерфейсы можно сохранить на миграционный период. Полную
совместимость upstream поддерживать не нужно. Production full reconnect при этом является осознанно
отложенным rollout: механизм реализуется и тестируется в T-41, но включается только после durable-фазы t-69.

Критические гарантии теперь сформулированы на правильных границах: terminal outcome managed stream,
три generation, hard fencing старого клиента, финальная проверка TradingGate перед PlaceOrder, отсутствие
автоматического повтора mutating RPC, activation barrier make-before-break и отдельный live freshness ack t-50.

## Карта существенных путей

| Гарантия | Текущий путь | Существующее место | Пробел / целевое место |
|---|---|---|---|
| Price delivery | Finam BarStream → adapter → RealtimeProvider → subscriber queue → Engine | adapter.go, realtime_provider.go | terminal outcome, valid received-at, idle/session timer, gap-fill, per-consumer backpressure |
| Order facts | OrderStream → provider → OrderStreamHandler → PositionBook | real_order_streaming.go, order_stream_provider.go | скрытый vendor retry, нет generation/outcome, blocking queue |
| Trade facts | TradeStream → provider → TradeStreamHandler → store/book | real_trade_streaming.go, trade_stream_provider.go | те же lifecycle-пробелы; recovery замаскирован sync.Once |
| Account facts | AccountStream → provider → reducer → event/snapshot store | account_streaming.go, account_stream_provider.go, reducer.go | нет causal sequence stream↔GetAccount; freshness нельзя восстанавливать unary probe |
| Placement | signal → PositionBook → Executor → OrderPlacer → PlaceOrder | book.go, facade.go, executor.go, order_placer.go | gate TOCTOU; generic auth retry и close retry могут повторить неизвестный исход |
| Client lifecycle | BuildContainer → raw client/service clients → main shutdown | factory.go, container.go, robot_process.go, main.go | raw client утечка из manager boundary; client/refresher не закрываются |

## Замечания

### T41-R01 — TradingGate не имел исполнимой финальной границы

- Тип: пробел постановки + риск изменения. Приоритет: критический.
- Доказательство: PositionBook проверяет только локальный reconciled до подготовки запроса
  (internal/trading_robot/position/book.go:520 и :654), затем Executor вызывает брокера
  (internal/trading_robot/executor/executor.go:160) без проверки общего gate.
  ExecutionRequest не содержит intent (internal/events/types.go:89), а BUY/SELL не различает open/close.
- Контрпример: open прошёл ранний gate; до Executor.Place transport/catch-up деградировал; старый запрос
  всё равно вызывает PlaceOrder.
- Риск без закрытия: новый open во время неизвестного account/transport state; HTTP readiness защиты не даёт.
- Простое решение: добавить Intent в ExecutionRequest, повторно проверить композиционный gate в Executor.
  Ограничение: необходимо перечислить и закрыть прямые live-вызовы OrderPlacer.
- Полноценное решение: ранняя проверка в PositionBook + обязательная финальная capability-check в Executor/
  transport manager; reason keys принадлежат отдельным доменам.
- Рекомендация/владелец: T-41, совместно с t-50/t-69 для их reason keys.
- Приёмка: деградация между HandleStrategySignal и Executor.Place даёт zero broker calls для open,
  а доказанный risk-reducing close проходит directional policy.
- Статус: уточнено в proposal §2.1 и тестовых сценариях.

### T41-R02 — Текущий код уже повторяет mutating RPC при недоказанном исходе

- Тип: существующий дефект кода, обязательный для безопасного rollout. Приоритет: критический.
- Доказательство: orderPlacer.place оборачивает PlaceOrder в RetryUnauthenticated(..., 1, ...)
  (internal/trading_robot/order_management/order_placer.go:79); close-path имеет отдельный
  PlaceRetry (internal/trading_robot/position/facade.go:295, internal/trading_robot/executor/executor.go:148).
- Контрпример: брокер принял заявку, ответ потерян/timeout; generic retry или close retry отправляет вторую.
- Риск без закрытия: двойное открытие/закрытие и смена знака позиции.
- Простое решение: один сетевой PlaceOrder на attempt, любой недоказанный сетевой исход без retry;
  до t-69 процесс остаётся degraded.
- Полноценное решение: durable attempt/placement_unknown и targeted reconciliation t-69.
- Рекомендация/владелец: удалить generic mutating retry в T-41; full reconnect держать выключенным в
  production до durable-фазы t-69.
- Приёмка: Unauthenticated, timeout и reset после начала RPC не создают второй вызов.
- Статус: закрыто решением D2 — принят простой rollout barrier.

### T41-R03 — Catch-up и make-before-break не имели causal activation barrier

- Тип: пробел постановки + межзадачное противоречие. Приоритет: высокий.
- Доказательство: прежний текст разрешал вернуть readiness после GetAccount; t-50 требует, чтобы unary
  probe/catch-up не продлевал account freshness и после generation change ожидался новый live frame
  (spec/backlog/t-50.../proposal.md:111 и :123-128). У account payload нет broker sequence.
- Контрпример: N+1 stream уже выдаёт кадр, затем применяется более старый GetAccount response; gate
  открывается на регрессировавшем состоянии.
- Риск без закрытия: ложная свежесть и открытие по несогласованному account state.
- Простое решение: quarantine N+1, catch-up, idempotent merge; account gate ждать первого успешно
  применённого live frame N+1.
- Полноценное решение: broker causal sequence/watermark, если API когда-либо его предоставит.
- Рекомендация/владелец: activation orchestration — T-41; применение/ack/freshness — ранний t-50.
- Приёмка: старый catch-up игнорируется; GetAccount без live frame не снимает account_state_stale.
- Статус: уточнено в proposal §2.

### T41-R04 — Граница сессии давала ложный reconnect на открытии

- Тип: corner case постановки + подтверждённое ограничение кода. Приоритет: высокий.
- Доказательство: текущий sessionizer кэширует готовый bool (health.go:26-29, :48-53).
  Старый last bar ночью значительно старше IdleTimeout; простая проверка в момент открытия немедленно
  классифицирует stream как idle.
- Риск без закрытия: ежедневный reconnect storm на открытии и при внутридневных перерывах.
- Простое решение: кэшировать интервалы, вне сессии ставить timer на ближайшую границу, после открытия
  считать age от ActiveFrom.
- Полноценное решение: общий interval-based checker для health/provider с calendar edge cases.
- Рекомендация/владелец: T-41; текущий sessionizer не переиспользовать без рефакторинга.
- Приёмка: ночь/перерыв не создают reconnect; первый timeout не раньше ActiveFrom + IdleTimeout.
- Статус: уточнено в proposal §1.

### T41-R05 — Silent half-open Order/Trade/Account нельзя вывести из отсутствия событий

- Тип: непроверенное протокольное допущение / продуктовый выбор. Приоритет: высокий.
- Доказательство: providers реагируют на закрытие application channel (order_stream_provider.go:420-440
  и аналоги), а для Order/Trade отсутствие событий нормально. Unary probe доказывает доступность сервиса,
  но не delivery конкретной подписки.
- Риск без закрытия: спецификация обещает восстановить зависший stream, который не умеет обнаружить;
  потерянные Order/Trade facts проявятся только catch-up, а Account freshness станет stale по TTL.
- Простое решение: честно не считать молчание отказом; Order/Trade correctness закрывать periodic catch-up t-50,
  Account admission — fail-closed по freshness до нового live apply ack.
- Полноценное решение: heartbeat от брокера либо planned rotation с jitter + catch-up.
- Рекомендация/владелец: не вводить idle-эвристику; Order/Trade correctness обеспечивает периодический catch-up
  t-50, Account freshness — t-50 typed read contract и live apply ack.
- Приёмка: формулировка и alert различают terminal failure, freshness degradation и недоказанный silent hang.
- Статус: закрыто решением D1 — принят простой вариант.

### T41-R06 — ManagedStream lifecycle был неоднозначен

- Тип: пробел постановки. Приоритет: высокий.
- Доказательство: upstream вызывает Close из собственной subscribeAndListen при ошибке Subscribe
  (bar_stream.go:149-157, order_stream.go:110-118), а Close ждёт done той же goroutine
  (bar_stream.go:105-114) — self-deadlock. В прежнем интерфейсе было неясно, где возвращается initial error,
  кто и в каком порядке закрывает channels.
- Риск без закрытия: дедлок, double-close, потерянный terminal outcome, повторный Start создаёт goroutine.
- Простое решение: формальная state machine и buffered one-value Done.
- Полноценное решение: единый generic core четырёх streams с race/leak contract tests.
- Рекомендация/владелец: локальный модуль T-41.
- Приёмка: Subscribe error/EOF/cancel/Close публикуют один outcome; concurrent Start/Close проходит -race.
- Статус: уточнено в proposal §1.3.

### T41-R07 — Callback ClientView сам по себе не обеспечивает fencing

- Тип: архитектурный риск. Приоритет: высокий.
- Доказательство: текущие адаптеры сохраняют raw client/generated clients
  (adapter.go:19-27, order_placer.go:30-39, robot_process.go:300-304 и :435-449).
  В Go соглашение «не сохранять interface из callback» технически не запрещает retention.
- Риск без закрытия: после cutover старый consumer начинает новый RPC на N.
- Простое решение: narrow method view без выдачи raw/generated client; view проверяет generation на каждый call.
- Полноценное решение: generation-bound in-flight registry, drain/reject и hard close old Conn.
- Рекомендация/владелец: T-41 transport manager + миграция всех перечисленных consumers.
- Приёмка: сохранённый старый view после cutover возвращает ErrGenerationDraining, broker call отсутствует.
- Статус: уточнено в proposal §1.2 и migration inventory.

### T41-R08 — Startup/shutdown не владели client lifecycle

- Тип: существующий lifecycle-дефект. Приоритет: высокий.
- Доказательство: client создаётся с context.Background() (internal/di/factory.go:238); main останавливает
  account streams (cmd/trading_robot/main.go:102-121), но не price provider и не Client.Close.
- Риск без закрытия: JWT refresher, Recv/backoff goroutine и ClientConn переживают shutdown/частичный startup.
- Простое решение: идемпотентный RobotProcess.Close(ctx) с manager в конце.
- Полноценное решение: transactional startup rollback + единый runtime owner всех providers/reconciler/client.
- Рекомендация/владелец: T-41 composition root.
- Приёмка: сбой на каждом startup step и cancel в каждой lifecycle фазе не оставляют goroutine/Conn.
- Статус: уточнено в proposal §4.1.

### T41-R09 — Подключение nested local module было недоопределено

- Тип: пробел build/release постановки. Приоритет: средний.
- Доказательство: root сейчас требует старый module path; все production импорты указывают
  github.com/Ruvad39/go-finam-grpc. Root go test ./... не обходит отдельный nested module.
- Риск без закрытия: fork собран не тем path, случайно продолжает использовать upstream либо его тесты не идут.
- Простое решение: новый require v0.0.0 + local replace, миграция импортов, две CI working directories.
- Полноценное решение: после стабилизации отдельный repo/tag и удаление replace.
- Рекомендация/владелец: T-41; публикация — отдельная будущая задача.
- Приёмка: root graph содержит только новый module path; оба модуля отдельно проходят test/race.
- Статус: уточнено в proposal §1.3.

### T41-R10 — Price backpressure не определял исход очереди из разных минут

- Тип: пробел delivery policy + существующий дефект кода. Приоритет: высокий.
- Доказательство: dispatchBar блокируется на send (realtime_provider.go:652-659), а worker синхронно
  вызывает consumer (:662-678). Coalesce только той же минуты не помогает, если queue полна разными минутами.
- Риск без закрытия: один зависший робот ослепляет всех подписчиков символа и сам reader; transport idle
  ошибочно диагностируется поверх consumer stall.
- Простое решение: bounded enqueue; при невозможности coalesce деградировать/отцепить только subscriber.
- Полноценное решение: per-subscriber queue state, owner callback, gap-fill при reattach, queue/handler metrics.
- Рекомендация/владелец: T-41 price provider.
- Приёмка: зависший A не задерживает B и reader; общий stream не reconnect-ится.
- Статус: уточнено в proposal §1.5.

### T41-R11 — Gap-fill не имел конечной и однозначной границы

- Тип: пробел постановки. Приоритет: средний.
- Доказательство: broker присылает replay текущих/прошлых свечей, engine дедуплицирует по минуте; без правила
  completed/current и лимита live quarantine нельзя доказать монотонное восстановление.
- Риск без закрытия: бесконечный recovery, двойная обработка минуты либо открытие gate при дыре.
- Простое решение: fill только completed intervals после watermark, bounded pages/deadline/buffer.
- Полноценное решение: source-aware merge history/live и explicit gap_unresolved.
- Рекомендация/владелец: T-41 price provider/adapter.
- Приёмка: overlap history/live даёт одну обработку key; overflow/limit сохраняет gate closed.
- Статус: уточнено в proposal §1.

### T41-R12 — Retry budgets разных уровней могли вложиться снова

- Тип: риск изменения. Приоритет: средний.
- Доказательство: сейчас retry одновременно есть в vendor stream, providers, RetryUnauthenticated,
  Runner reconcile и close retry. Один расширенный ReconnectConfig не объясняет, чей MaxAttempts.
- Риск без закрытия: произведение попыток, log/request storm и преждевременный reset после accepted Subscribe.
- Простое решение: отдельные Local/Auth/Transport configs и один owner на уровень.
- Полноценное решение: общая recovery state machine с incident singleflight, stability reset и circuit.
- Рекомендация/владелец: T-41; catch-up budget остаётся t-50, placement — t-69.
- Приёмка: waiter singleflight не расходует attempt; immediate error продолжает backoff; zero config валидируется.
- Статус: уточнено в proposal §1.5.

### T41-R13 — Readiness writers и источник открытой позиции требовали уточнения

- Тип: риск конкурентного изменения + пробел данных. Приоритет: средний.
- Доказательство: HealthRegistry хранит один ProcessHealth; старый snapshot→SetProcess мог затереть другой
  writer. Добавленный SetSupervisorAlive исправляет только один field. Runner inventory не охватывает
  остановленного робота с persisted held position.
- Риск без закрытия: ложный /readyz=ok и отсутствие критического stale-position alert.
- Простое решение: field-level setters и store query held positions.
- Полноценное решение: typed compositional health/gate registry с отдельными owners/reasons.
- Рекомендация/владелец: T-41; сохранить уже внесённый SetSupervisorAlive, добавить новые поля без общего setter.
- Приёмка: конкурентные setters не теряют флаги; stopped runner + persisted open участвует в alert.
- Статус: source-уточнение внесено; часть code defect уже исправлена до этого review.

### T41-R14 — Observability state и consumer identity были неоднозначны

- Тип: пробел наблюдаемости. Приоритет: средний.
- Доказательство: gauge recovery_state без state label/описанного числового enum не интерпретируем;
  queue depth без consumer не находит зависшего робота общего символа.
- Риск без закрытия: dashboard показывает число без семантики, alert нельзя привязать к consumer.
- Простое решение: one-hot finite state label; bounded consumer identity.
- Полноценное решение: те же метрики плюс transition counters/durations и dashboard migration.
- Рекомендация/владелец: T-41 monitoring; account — первый dynamic label.
- Приёмка: descriptor-тесты label order/cardinality; предыдущая state series обнуляется.
- Статус: уточнено в proposal §4.

### T41-R15 — Domain skill был устаревшим относительно выбранного fork

- Тип: документационный риск. Приоритет: средний.
- Доказательство: .claude/skills/domain/finam-grpc-client.md всё ещё утверждает, что runtime-реализация —
  внешний Ruvad39 client и один process client без managed generations.
- Риск без закрытия: следующая работа вернёт raw client/двойной retry или неверно поймёт JWT refresh.
- Простое решение: обновить skill после реализации.
- Полноценное решение: компактный skill + reference transport recovery, сверенные с кодом/test contracts.
- Рекомендация/владелец: обязательная последняя задача T-41 по skill-builder flow.
- Приёмка: skill не описывает несуществующие гарантии и согласован с price/order/supervisor skills.
- Статус: уже закреплено как обязательный артефакт; без него T-41 не COMPLETE.

## Решения пользователя

| ID | Решение | Риск без закрытия | Принято | Полноценная альтернатива | Статус и компромисс |
|---|---|---|---|---|---|
| D1 | Как обнаруживать silent half-open Order/Trade/Account | Обещание восстановления недоказуемо; missed events видны лишь catch-up | Не считать молчание отказом, correctness через periodic t-50 catch-up | Heartbeat или planned rotation+jitter+catch-up | ПРИНЯТО: меньше churn; stream не объявляется доказанно healthy только по тишине |
| D2 | Разрешать ли full reconnect до durable t-69 | Закрытие Conn может оставить unknown и последующий дубль | Production full reconnect выключен до приёмки durable-фазы t-69; процесс остаётся degraded | T-69 durable attempt/unknown/targeted reconciliation | ПРИНЯТО: безопасный rollout barrier ценой более долгой деградации |
| D3 | Нужен ли unary `GetAccount` как catch-up source | Второй account source расходится с canonical freshness и не имеет causal ordering с live stream | Исключить unary из catch-up; Account freshness подтверждать live frame apply ack | Отдельное unary recovery evidence с отдельно определённым apply effect | ПРИНЯТО: вариант A; один canonical AccountState path |

## Выполненные уточнения proposal

- добавлена полная migration inventory raw/generated client consumers;
- определены session boundaries, ActiveFrom/ValidUntil, timer semantics и bounded gap-fill;
- усилен generation fencing: narrow method view, per-call guard и in-flight registry;
- зафиксирована точная lifecycle state machine managed streams и terminal channel ordering;
- описаны nested-module require/replace, лицензия и отдельный CI nested module;
- разделены Local/Auth/Transport budgets;
- добавлены activation barrier и согласование live account freshness с t-50;
- добавлена финальная проверка directional TradingGate и Intent в ExecutionRequest;
- определены per-subscriber price stall и недропаемые account events;
- определены store-backed exposure inventory, metric state encoding и полный startup/shutdown owner;
- D1/D2 зафиксированы в простом варианте и добавлены их регрессионные сценарии.

## Границы проверки

- Это review постановки, не реализация T-41: локальный модуль, manager и новые тесты не создавались.
- Тесты в этом цикле не запускались: изменения только Markdown; выводы о коде статические.
- Содержимое рабочих секретов, live Finam API и рабочая БД не использовались.
- В checkout есть многочисленные пользовательские изменения вне T-41; они не изменялись и не откатывались.

## Уточнение решения от 2026-10-05

Пользователь выбрал вариант A для границы Account catch-up: unary `AccountService.GetAccount` исключён из
T-50 catch-up. Coordinator возвращает Order/Trade per-source result; Account freshness подтверждается
отдельно только live frame текущего поколения и apply ack canonical t-35 reducer. Решение отражено в DEC-010,
REQ-DATA-004/005, REQ-REC-003/004/005, AC-DATA-004/005/006 и AC-REC-004, а также в proposal и constraints.
