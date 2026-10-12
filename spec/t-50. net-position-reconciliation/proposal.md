# Proposal: Единый account catch-up и typed read API (t-50)

Актуализировано: 2026-10-07 — уточнены границы freshness policy и evidence catch-up после итоговой проверки.

## Что нужно сделать

Поставить ранний account-level coordinator для объединённого чтения и применения catch-up, а также
типизированный account-state read API с freshness evidence. Этот результат нужен recovery t-41 и
потребителям `AccountState`; он не подтверждает равенство локальных позиций broker net и не открывает
`net_position_reconciled`.

Основная account-level net-position сверка, state machine, TradingGate и watermark теперь принадлежат
[t-73 — net reconciliation и broker/local watermark](../backlog/t-73.%20net-position-reconciliation/proposal.md).

## Зачем это нужно

Каждый Runner сейчас может независимо читать GetOrders одного счёта и умножать retry при общем отказе.
Единый account coordinator ограничивает retry и согласует применение фактов одного поколения. Typed
read API также позволяет потребителям использовать канонический `AccountState` с проверяемыми версией,
временем получения, временем применения и generation.

## Что уже есть в коде (инвентаризация — НЕ переписывать)
Важно: **order/fill-level реконсиляция уже реализована** (t-30, t-31, t-32). Не путать уровни:
- **order/fill-level (есть):** OrderStreamHandler + `ApplyOrderState` применяют филлы/статусы в ядро
  `PositionBook` **по метке** `robotID:positionID:side` (write-through `filled_quantity`); гейт
  `reconciled[symbol]` блокирует open/close пока символ не сведён (`not_reconciled` режект); при потере
  стрима (onLost) гейт ре-армится и сделан catch-up через `GetOrders` с ограниченным retry. Это закрывает
  рассинхроны, порождённые событиями заявок/филлов с меткой.
- **net-position-level (НЕТ):** `t-35` уже даёт нормализованные broker positions в `AccountState`,
  но сверки агрегатной позиции счёта с суммой книг нет. Нет периодического сравнения, state machine
  результата, freshness/version контракта для сверки и политики резолва дрейфа.

<a id="account-catch-up"></a>

## Ранний этап: единое account-level чтение и применение catch-up

Этот этап перенесён из t-41 (§4 исходного proposal). Каждый Runner сейчас может независимо читать
GetOrders одного счёта и умножать retry при общем отказе. По исходному анализу инцидента в t-41 в окне
последних 2000 записей было 31 одинаковое завершение фоновой конвергенции: 16 Unavailable,
14 DeadlineExceeded и 1 Unknown. Единственный account coordinator устраняет это усиление.

- Один process-level AccountReconciler координирует periodic/startup/reconnect чтения для account ID
  и текущего поколения t-41. Одновременные одинаковые чтения объединяются через singleflight;
  ограниченный snapshot-кэш допускается только с явными freshness/generation границами.
- GetOrders/GetTrades используются через существующие адаптеры и recovery-пути по нуждам конкретного
  потока и являются read sources coordinator catch-up. AccountState поступает только из канонического
  SubscribeAccount → t-35 reducer; unary AccountService.GetAccount не вызывается как catch-up source.
- Результаты GetOrders маршрутизируются по каноническим меткам robotID:positionID:side в существующий
  order/fill контур; trade facts применяются существующими идемпотентными обработчиками. Live Account
  frames проходят только через canonical stream/reducer path и подтверждают account freshness отдельным ack.
  Централизация не переписывает PositionBook и не создаёт второго автора quantity/PnL.
- Order/Trade catch-up имеет один bounded budget, context/deadline и итоговый outcome на
  account/generation. Runner не запускают параллельные retry тех же чтений; ошибка чтения/применения
  сохраняется в per-source outcome.
- Catch-up outcome подтверждается только после явного ack применения каждого требуемого read source
  (Order и Trade). Отдельно для live Account frame `SendAccountState`-подобный enqueue сам по себе не
  является apply ack: ack freshness приходит после проверки generation/валидности и успешного сохранения
  изменённого состояния либо подтверждённого dedup идентичного состояния. Ошибка persistence, drop,
  отмена или устаревшая generation оставляют account freshness неподтверждённой; T-41 не снимает общий
  recovery gate до Order/Trade catch-up и live Account frame ack.
- Успех RPC сам по себе не доказывает полноту catch-up. Для удерживаемых позиций Trade coverage
  проверяется по каждой атрибутированной заявке: сумма `Trade.size` должна совпадать с фактическим
  `filled_quantity` в пределах допуска t-34 0,01%. Ограниченное окно/лимит `GetTrades` не мешают успеху,
  если фактические fills всех удерживаемых заявок покрыты; недостающий объём и неизвестная атрибуция
  оставляют outcome incomplete. Объёмная сверка не доказывает точный состав сделок, если пропуск
  компенсируется лишним трейдом того же объёма.
- T-41 владеет auth refresh, транспортом и его поколениями. Catch-up передаёт auth-отказ координатору
  t-41 и не создаёт собственный auth/reconnect loop. Результат старого поколения не применяется как
  подтверждение восстановления нового; после переключения требуется catch-up текущего поколения.
- T-50 выдаёт outcome применения Order/Trade источников и отдельное evidence live Account frame.
  T-41 владеет production lifecycle, вызовами catch-up и своим transport readiness; этот proposal
  не заявляет, что production readiness уже интегрирована. Успешный outcome t-50 сам по себе не
  объявляет `net_position_reconciled`.
- Probe/keepalive и факт живого соединения не обновляют freshness account payload. Данные проходят
  канонический reducer/read contract. Для risk admission сохраняется строгая политика t-36 R1:
  один unary probe не заменяет применённый валидный кадр актуального поколения.
- Targeted query t-69 не подменяется закэшированным bulk-ответом. Он может переиспользовать транспорт
  и бюджет чтений, сохраняя собственные требования к свежести, полноте и доказательству исхода попытки.
- Логи дают один итог чтения/применения с account/generation; транспортный инцидент и auth-логи
  остаются у t-41. Никаких request/order IDs в labels метрик.

Этап поставляется до полного net/watermark контура и active risk-manager. Его транспортная интеграция
использует контракт t-41, а не требует завершения всей t-41. T-41, в свою очередь, может проверить
managed streams с fake catch-up, но production интеграция использует единственный coordinator t-50.
Раннее объединение чтений использует существующий process account ID; зависимость от t-63 относится
к последующей net-сверке account-scoped локальных позиций, а не ко всем работам t-50.

### Проверки раннего этапа

- N Runner одновременно запрашивают один account snapshot — выполняется одно совместимое чтение;
  разные accounts/generations не смешиваются.
- Startup, live и recovery не применяют один order/trade факт повторно; сохраняется attribution.
- Смена поколения во время медленного запроса не восстанавливает readiness по старому результату.
- Ошибка применения после успешного RPC остаётся ошибкой catch-up; partial recovery не объявляется полным.
- Постановка live Account frame в очередь без последующего apply ack не подтверждает account freshness;
  ошибка сохранения, отмена и старая generation оставляют freshness неподтверждённой, даже если
  Order/Trade catch-up завершился.
- Общий отказ создаёт один bounded retry-loop и итоговый лог; cancel прекращает работу без утечки.
- Targeted query получает требуемую свежесть и не считает пустой bulk-кэш доказательством отсутствия заявки.
- Успешный transport probe не делает старый account payload свежим и не открывает net/risk gate.

<a id="account-state-read"></a>

## Typed account-state read API и freshness evidence (перенесено из t-36 R1)

- Канонический live-источник — последний нормализованный `AccountState` из `t-35`, а не `start_capital`
  робота и не отдельный запрос к брокеру.
- Read API возвращает equity, cash, portfolio/margin и позиции как типизированные decimal значения;
  формулу сайзинга и распределение капитала он не реализует.
- API выдаёт один immutable/coherent snapshot: payload, version, receive time, apply/ack time,
  connection generation и validation status относятся к одному кадру и не читаются из независимых
  обновляемых полей.
- Risk-state раздельно содержит `account_id`, версию сохранённого состояния, время получения последнего
  валидного кадра на входе адаптера (до очередей), время его применения и connection generation.
  Возраст данных не отсчитывается заново при обработке задержанного кадра. Freshness относится к
  применённому согласованному срезу: свежий кадр в очереди не делает старый payload актуальным.
- Время приёма и generation передаются вместе с кадром через очередь провайдера и очередь редуктора;
  timestamp при dequeue не заменяет время входа кадра. T-41 владеет назначением generation, а источник
  account frames должен сохранить metadata до передачи в T-50.
- Срез допускается к сравнению только при подтверждённой полноте и валидности instrument identity и
  quantity. Нормализация отсутствующего или невалидного quantity в ноль не является доказательством
  нулевой broker-позиции. Если upstream не сохраняет различие между нулём и отсутствующим/невалидным
  значением, срез остаётся несопоставимым и потребители fail-closed.
- Идентичный валидный кадр обновляет подтверждение freshness после применения, даже если дедуп t-35
  не создаёт новый account event. `account_events.seq` не заменяет время получения или broker watermark.
- Гидратированный snapshot после рестарта не имеет live evidence текущего поколения. T-50 хранит исходное
  время получения и время успешного применения кадра; срок допустимой свежести и admission принадлежат
  потребителю t-36. T-50 не вводит собственный `account_state_max_age`, YAML policy или open-gate. Потеря
  связи и смена поколения делают прежнее evidence непригодным.
- T-35 остаётся источником состояния, [t-41](../t-41.%20price-stream-staleness-closing/proposal.md#managed-transport)
  предоставляет transport lifecycle/generation, t-50 — согласованный read API и freshness evidence,
  а t-36 — TTL policy и admission. Один probe не заменяет применённый валидный кадр; при отсутствии
  свежего кадра потребитель применяет собственную fail-closed policy.
- Расчёт читает decimal из канонического payload или типизированного in-memory `AccountState`, а не
  полагается на округлённую материализованную колонку `account_snapshots.equity`.

Параметр account_state_max_age принадлежит policy t-36 и передаётся явно. Разработка reader не зависит
от готового admission: семантика версий/времени проверяется отдельно. Публикация состояния, принятого
для admission, подключается к account-level протоколу t-59 при интеграции t-36.

Проверки reader:

- идентичный применённый live-кадр обновляет freshness без нового account event;
- задержанный кадр сохраняет receive time, а свежий кадр в очереди не омолаживает старый payload;
- отсутствующее/невалидное quantity и неполный frame не трактуются как подтверждённая нулевая позиция;
- читатель получает согласованные payload/version/timestamps/generation из одного snapshot;
- unary GetAccount не вызывается как catch-up source; успешный Order/Trade catch-up и живой transport без
  применённого Account frame не обновляют account freshness;
- hydration, reconnect и поздний кадр старого поколения не дают нового live-подтверждения;
- consumer t-36 применяет собственный TTL к неизменному receive evidence; keepalive/readiness/probe
  не продлевают возраст payload;
- decimal equity читается без усечения материализованной колонкой.

## Зависимости и границы

- **t-41** владеет auth refresh, transport lifecycle и generations. Catch-up согласует интерфейс с t-41,
  но может быть реализован до завершения всей t-41.
- **t-35** остаётся каноническим источником `AccountState`; t-50 не создаёт второй account-state или
  параллельный positions/portfolio reader.
- **t-36** задаёт `account_state_max_age` и потребляет typed read API/freshness непосредственно перед
  admission; t-50 не реализует sizing, budget или gate.
- **t-69** владеет targeted resolution исхода конкретной placement attempt; bulk cache t-50 не заменяет
  требования targeted query.
- **t-73** потребляет ранний read API/account freshness для net-position сверки и watermark. Успех t-50
  сам по себе не означает `net_position_reconciled`.
- Account-scoped local positions для net comparison требуют t-63; ранний coordinator использует
  существующий process account ID и не ждёт t-63.

T-50 не сравнивает broker net с локальными позициями, не реализует watermark и не публикует
`net_position_reconciled`; эти результаты принадлежат t-73. Самостоятельный typed read/freshness
контракт остаётся полезен t-36 и recovery t-41 до готовности t-73.

Не входят: сравнение Σ локальных позиций с broker net, broker/local watermark, net gate, reservation
accounting, price/FX/margin evaluation, transport/auth ownership и placement resolver.

## Граница с T-41 r16 — синхронизация 2026-10-12

[Сверка принятого scope session3](../t-41.%20price-stream-staleness-closing/scope-review-session3.md)
уточняет поставку потребителя; завершённый COR-003 T-50 не переоткрывается.

- T-50 поставляет coordinator, per-source success/incomplete/error/stale и typed live Account evidence.
  Runtime publisher, общий account epoch трёх handles, periodic/event trigger и контроль возраста
  evidence реализует T-41. T-50 не приписываются уже реализованные scheduler или TTL policy.
- T-41 применяет принятые cadence/bounds и freshness по REQ-REC-012/014/015 r16; новое событие recovery
  не завершается результатом старого pass. При миграции adapters остаётся один coordinator/retry owner,
  а общий бюджет учитывает фактические RPC всех источников и повторов.
- Business apply/cutover barrier — интеграционная обязанность T-41 (REQ-REC-010): проверки Result.Stale
  после source callback недостаточно. Допущенные effects должны закончиться до успешной публикации
  нового поколения; timeout/unknown write не считаются drain. T-50 не создаёт второго автора state/PnL.
- Domain predicate отсутствующих local pending orders и targeted GetOrder —
  [T-51 R2/R3](../backlog/t-51.%20reconciliation-protections/proposal.md); durable history progress —
  [T-82](../backlog/t-82.%20durable-trade-history-recovery/proposal.md). Они не являются новыми
  предпосылками приёмки T-41 и не переопределяют исторический PASS T-50.
- Новый runtime результат owner → handles → coordinator/reducer → readiness проверяется в T-41;
  компонентная приёмка T-50 не заменяет эту интеграционную проверку.
