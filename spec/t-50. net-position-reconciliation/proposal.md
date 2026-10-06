# Proposal: Единый account catch-up и typed read API (t-50)

Статус: BACKLOG / PROPOSAL. Актуализировано: 2026-10-05 — основная net-сверка вынесена в t-73.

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
- Успех RPC сам по себе не доказывает полноту catch-up. Для каждого источника фиксируется граница
  покрытия и признак усечения/неполного окна; текущий `GetTrades` recovery ограничен окном и лимитом,
  поэтому при невозможности подтвердить, что пропусков нет, результат остаётся incomplete и не
  подтверждает readiness или net-сверку.
- T-41 владеет auth refresh, транспортом и его поколениями. Catch-up передаёт auth-отказ координатору
  t-41 и не создаёт собственный auth/reconnect loop. Результат старого поколения не применяется как
  подтверждение восстановления нового; после переключения требуется catch-up текущего поколения.
- Readiness recovery использует успешное применение фактов, а не только успешный RPC. T-41 объединяет
  успешный Order/Trade catch-up с отдельным live Account frame apply ack; успех Order/Trade catch-up сам
  по себе не подтверждает account freshness и не объявляет net_position_reconciled.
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
- Гидратированный snapshot после рестарта остаётся неподтверждённым для admission до live-подтверждения
  актуального поколения. Потеря связи, смена поколения, отсутствие подтверждения, превышение настроенного
  `account_state_max_age` или несведённость дают **fail-closed для open**; close не блокируется этим gate.
- `account_state_max_age` — обязательный положительный параметр account-level YAML policy. Freshness
  отсчитывается строго от времени приёма последнего применённого валидного кадра текущего connection
  generation. Факт открытого соединения, keepalive, readiness или отсутствие изменений счёта не продлевают
  freshness сами по себе.
- T-35 остаётся источником состояния, [t-41](../t-41.%20price-stream-staleness-closing/proposal.md#managed-transport)
  предоставляет transport lifecycle/generation, а t-50
  реализует согласованный read API и условия восстановления gate. T-36 потребляет их без второго reader.
  В первой версии отдельный probe/catch-up для продления freshness молчащего потока не вводится: после
  TTL open остаётся заблокированным до нового валидного кадра текущего поколения и успешной сверки.
  Это сознательный безопасный отказ, даже если фактически здоровый, но молчащий поток снижает доступность.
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
- молчание сверх TTL закрывает open-gate, keepalive/readiness/probe TTL не продлевают;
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
