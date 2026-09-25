# Ограничения: учёт цен сигнала и фактического исполнения, проскальзывание и доходность (t-34)

## Базис (из skills, не переопределяется)
- Паттерны → `.claude/skills/core/code-style.md` (Go, errors.Wrap, интерфейсы там же где используются, ctx первым аргументом).
- Структура → `.claude/skills/core/skeleton.md` (точки входа `cmd/`, пакеты `internal/`).
- Тесты → `.claude/skills/core/testing.md` (testify, только реальная БД, `TEST_DATABASE_URL`).

> Скиллы `domain/store.md` и `domain/finam.md` описывают историческую часть (export/MOEX) и **не покрывают**
> подсистему `trading_robot` (order_stream, position book, monitoring, risk, order_management). Специфика ниже —
> из фактического кода этой подсистемы.

## Специфика задачи

### 1. Атрибуция и классификация трейдов

- **ОБЯЗАН:** `TradeEvent` нести `OrderID` и `Comment`; атрибуция — каскад: сначала `order_id` → локальная
  `finam_orders` (как `ApplyOrderState` в `order_apply.go` использует `localOrders.GetOrderByID`), при неудаче —
  метка `Comment` (`robotID:positionID:side`) в `internal/events/trade_event.go` → AC-HAPPY.3/4, AC-EDGE.8.
- **ОБЯЗАН:** классификация «вход/выход» — по `order_id` ↔ `open_order_id`/`close_order_id` позиции (производная,
  не хранится, на каждом пересчёте) → AC-HAPPY.5, AC-EDGE.1.
- **НЕ ДОЛЖЕН:** использовать `AccountTrade.Side` в атрибуции/классификации (снято) → AC-EDGE.1.
- **ОБЯЗАН:** трейд всегда с `position_id NOT NULL`; нерезолвимое ни `order_id`, ни меткой — отбросить с лог.
  `finam_trades` — без FK (FK запрещены правилами микросервисов) → AC-EDGE.8, AC-EDGE.12.

### 2. Модель данных и персистентность

- **ОБЯЗАН:** новая таблица `finam_trades` (append-only): `trade_id` PK UNIQUE (идемпотентность
  `ON CONFLICT DO NOTHING`), `order_id` и `position_id` индексы, `comment`, `robot_id/run_id`, `symbol/side`
  (side — только хранение), `price`, `size` (оба — `decimal.Decimal`, R4.1; `size` дробный, источник
  `AccountTrade.Size`), `transact_at` → AC-HAPPY.3, AC-EDGE.10/12.
- **ОБЯЗАН:** `finam_positions` — добавить `size`, `signal_entry_price`, `signal_exit_price`, `entry_fill_price`,
  `exit_fill_price`, `profit`, `slippage_entry`, `slippage_exit` (цены/`slippage`/`profit` — `decimal.Decimal`, R4.1);
  `pnl → profit` — аддитивная миграция (`pnl` сразу НЕ удалять); `close_price`/`open_price` НЕ удалять и НЕ писать
  (сохранить для читателей, req 9; DROP — отдельной обратно-совместимой миграцией) → AC-HAPPY.6/7.
- **НЕ ДОЛЖЕН:** добавлять `finam_orders.price` (заявки рыночные, цена не несётся; исполнение — через трейды) → AC-EDGE.2.
- **НЕ ДОЛЖЕН:** удалять колонку `pnl` в этой задаче (отдельная миграция, обратная совместимость) → AC-HAPPY.6.
- **НЕ ДОЛЖЕН:** менять статусную модель заявки/позиции (dr org./closing/closed/failed — как есть) → AC-HAPPY.6.

### 3. Запись метрик — единый автор (трейд-лента)

- **ОБЯЗАН:** `profit`/цены исполнения/`slippage` пишет только `ApplyTrade` (трейд-лента).
- **ОБЯЗАН:** `ClosePosition` убрать запись `close_price/commission/pnl` (остаётся `status/closed_at/close_order_id`)
  и упростить сигнатуру (без `closePrice/commission/pnl`) → AC-HAPPY.7.
- **НЕ ДОЛЖЕН:** статус-лента (`order_apply.go`, статусные переходы) трогать колонки метрик → AC-HAPPY.7.
- **Уточнение «точка (б)» vs «единый автор» (снимает кажущееся противоречие):** «точка пересчёта (б) = переход
  в `closed`» относится к **когда** запускается пересчёт (триггер на закрытии), а «единый автор» — к **кто**
  вычисляет и пишет метрические колонки. Переход (`ClosePosition`) сам метрики НЕ считает и НЕ пишет (только
  `status/closed_at/close_order_id`); на этом переходе (та же транзакция или сразу после) запускается
  **recalc-модуль трейд-ленты** — единственный путь вычисления и записи `entry_fill/exit_fill/profit/slippage`
  из полного набора трейдов (тот же, что в точке (а)). Поэтому на точке (б) агрегаты **вычисляются и пишутся**
  (не остаются NULL), если есть классифицированные трейды; NULL уместен только при их отсутствии (норма,
  §4/AC-EDGE.3/4) либо до съезда закрывающих трейдов (догон точкой (а) перепишет финал).

### 4. Две точки пересчёта и сериализация

- **ОБЯЗАН:** полный детерминированный пересчёт по Decimal·tol (R4.2/req 15): VWAP по стороне,
  `profit = (exit−entry)·qty_filled` / `(entry−exit)·qty_filled`, `slippage = |fill − signal|` (модуль, всегда ≥ 0,
  как комиссия, R4.2) ровно на двух точках: (а) сохранение трейда при уже закрытой позиции, (б) переход в `closed`
  (`ClosePosition`) → AC-HAPPY.6/8, AC-EDGE.1/5.
- **НЕ ДОЛЖЕН:** поддерживать промежуточные агрегаты открытой позиции (NULL — норма), кроме точек пересчёта → AC-EDGE.3/4.
- **ОБЯЗАН (вариант а):** простановка связи заявки (`MarkOpen`/`MarkClosing`/`SetCloseOrderID`/`SetPositionID`)
  запускает **классификационный проход БЕЗ записи агрегатов** (классификация трейдов в производные баки
  «вход/выход»); агрегаты пишутся только на точках пересчёта (§5/§7) → AC-EDGE.1.
- **ОБЯЗАН:** сериализовать `ApplyOrderState` и `ApplyTrade` на позицию per-position мьютексом в `bookSegment`;
  фиксированный порядок захвата; **без внешних RPC под локом** (broker вызовы вне мьютекса) → AC-ERR.5.
- **Механизм сериализации двух лент под per-position мьютексом (AC-ERR.5):**
  - `bookSegment` держит карту per-position мьютексов (key = `positionID`), создаваемых лениво при первом обращении.
  - Обе ленты (`ApplyOrderState` и `ApplyTrade`) выполняют локальную мутацию позиции (in-memory объект +
    транзакция персиста в БД) **под мьютексом позиции** — read-modify-write целиком под локом.
  - **Внешний broker-RPC под локом НЕ выполняется**: если под мьютексом нужно значение, которое получается только
    из брокера, применяется протокол «prepare → release → call → re-acquire → re-check»: (1) под локом готовится
    запрос и снимается снапшот последнего известного состояния; (2) мьютекс освобождается, RPC идёт наружу;
    (3) после ответа мьютекс захватывается снова, позиция перечитывается (re-check актуальности), и результат
    RPC применяется только если состояние не устарело. Гонка «ответ пришёл, а событие уже обработано» исключается
    повторной проверкой.
  - **Единый порядок захвата** для исключения deadlock'а: мьютексы захватываются строго в возрастающем порядке
    `positionID` (сортируем перед взятием нескольких), повторный захват того же мьютекса не допускается
    (не-reentrant).
  - Идемпотентность применяемых операций (`ON CONFLICT DO NOTHING` по `trade_id`; переходы по статусу) делает
    повторное применение после re-check безопасным → финал не зависит от порядка прихода лент (AC-EDGE.1/AC-ERR.5).
  - `-race`: тест AC-ERR.5 под `-race` гоняет `ApplyOrderState` и `ApplyTrade` по одной позиции конкурентно и
    проверяет отсутствие lost-update (применение в едином порядке, без внешних RPC под локом).
  - Требование удержания мьютекса не должно «проспать» событие прошедшее мимо: событие, пришедшее пока RPC был
    вне лоха, ставится в очередь воркера позиции и обрабатывается после re-acquire; очередь — FIFO по времени
    прихода, порядок обработки одной позиции детерминирован.
- **ОБЯЗАН:** терминальное закрытие `FILLED/EXECUTED` переводит позицию в `closed` статус-лентой **мгновенно**
  (без трейдов); исполненный объём/`profit`/`slippage` и **сверка объёмов + потенциальный алерт** — позже, на
  догонке трейдов закрывающей заявки (AC-HAPPY.8/grace). Согласованность **по трейдам**: `Σ size` открывающей
  (`order_id == open_order_id`) ≈ `Σ size` закрывающей (`order_id == close_order_id`), порог
  `|Σ вх − Σ вых| ≤ 0.0001·max(Σ вх, Σ вых)` (Decimal, tol = 0.01%, R4.2/req 15) — трейд-аналог
  `open_order.filled == close_order.quantity`. Рассинхрон (на заполнении трейдов) → лог ERROR + критическая
  эскалация (вместо тихого реверта в `open`/молчаливого закрытия) → треб. 19, §13.3.
- **НЕ ДОЛЖЕН:** эскалировать по рассинхрону объёмов преждевременно, пока трейды закрывающей не доехали
  (order-стрим и trade-стрим — независимые подписки без общего порядка) — служба grace/повторная сверка;
  корнер и порядок догона — отложенная задача (proposal §15, requirements «Отложенные задачи»).
- **Бюджет координации recovery с grace (Доработка 3):** `recovery_retry_budget ≤ grace` — терпеливый ретрай
  восстановления не должен «подвешивать» эскалацию за пределы grace. Порядок догона: терминальное закрытие →
  статус-лента `ClosePosition` (мгновенно, точка (б)) → ждём инвариант §9 в grace-период → grace истёк →
  `ReconcileFromTrades` (bounded-ретрай, §6) → повторная сверка инварианта → не полно → реальный разрыв →
  `trading_trade_unconverged` + эскалация (критическая при объёмном рассинхроне, иначе ERROR, AC-ERR.3).
  Бюджет закладывается в конфиг (recovery) в T-34; реализация grace-границы — T-38/T-39.

### 5. Сигнал с ценой (universal_classic)

- **ОБЯЗАН:** сигнал стратегии несёт `close`-цену свечи, на которой отправлен сигнал (одинаково вход и выход);
  `signal_entry_price` — при создании `draft`, `signal_exit_price` — при инициировании выхода (`onCloseSignal`,
  операция `SetSignalExitPrice`), **НЕ на `MarkClosing`** (R4.3, t-43: `closing` ставится на размещении close-ордера);
  при `RevertClosing` не очищается → AC-HAPPY.1/2, AC-EDGE.7.
- **ОБЯЗАН:** цена сигнала в заявку **не передаётся** (рыночные заявки) → AC-HAPPY.1, AC-EDGE.2.
- **ОБЯЗАН (предусловие, вне скоупа правок T-34):** брокерский `Order.Quantity` — дробный
  (`google.type.Decimal`), поэтому объём заявки строится из дробного `size` **без округления**: заявка собирается
  с дробным `Quantity` напрямую (НЕ через `NewBuyOrder(... int)` внешнего клиента — хардкодит int);
  интерфейсы размещения несут `quantity` как `decimal.Decimal`, `RiskManager.ComputePositionSize` возвращает
  дробный размер. Относится к `risk_management`/`order_management`/`executor` → AC-HAPPY.1, AC-EDGE.6.
- **НЕ ДОЛЖЕН:** затрагивать стратегии вне `universal_classic` → AC-HAPPY.1/2.

### 6. Восстановление исполнений

- **ОБЯЗАН:** `ReconcileFromTrades` — одноразовый `AccountsService/Trades` (клиент `AccountService.GetTrades`),
  отсев по `position_id`, дедуп по `trade_id`, применение тем же `ApplyTrade` путём, финальный пересчёт →
  AC-HAPPY.9/10, AC-ERR.2.
- **ОБЯЗАН (Доработка 2):** `GetTrades` оборачивается в **общий `brokerretry.Retry`** с bounded-окном (~3–4 попытки,
  base 300ms→×2, cap 8s; параметры — конфиг recovery). Транзиентный флап брокера (Unavailable/DeadlineExceeded/
  Canceled/ResourceExhausted) **ретраится, а не роняет** recovery немедленным «история недоступна»; после
  исчерпания окна — нефатально (AC-ERR.2): деградация до частичных/NULL через позиционную сверку (T-38/T-39),
  live-путь продолжается. Ретраируемые попытки → метрика `trading_trade_recovery_retried_total` (и
  `duration_seconds`). **Бюджет ≤ grace** (Доработка 3, §4).
- **ОБЯЗАН (Доработка 1 — единый источник):** классификатор «транзиентный broker-gRPC» и ретрай выносятся из
  `engine/startup_retry.go` (приватные `isTransientBrokerError`/`retryBrokerCall`) в общий пакет
  `internal/trading_robot/brokerretry`: контракт `IsTransient(ctx, err)` — gRPC-коды
  Unavailable/DeadlineExceeded/Canceled/ResourceExhausted через `status.FromError` + `pkg/errors` `Cause()`-цепочку,
  `false` при `ctx.Err()` (стоп не маскируется); `Retry(ctx, logger, name, attempts, base, cap, fn)` — экспоненциальный
  backoff, уважение `ctx.Done`, bounds окна, Warn-лог на каждую ретраируемую попытку (call/attempt/backoff).
  Унифицировать `isRetryableOrderErr` (`position/book_recovery.go`) — почти идентичен, но локальный и **без `Canceled`**.
  Единый источник исключает рассинхрон признака транзиентности между `engine`, `book_recovery` и `trade_recovery`.
  **Граница скоупа:** вынос — отдельным мини-PR **до** phase-5; t-34 (task-5.1) лишь зависит от готового пакета.
- **НЕ ДОЛЖЕН:** блокировать реализацию/деплой на параметрах/пагинации `Trades` — это не открытое допущение, а
  подтверждённое поведение брокера (R4.6): `OrderId` совпадает со стримом заявок, метка `Comment` переносится;
  окно ~24 ч best-effort (жёстко не завязываемся) + возможные повторы известных трейдов → **дедуп по `trade_id`
  обязателен**; полнота сбойных/ночных окон зависит от T-38/T-39 (позиционная сверка) → AC-HAPPY.9, AC-ERR.2.

### 7. Наблюдаемость (метрики и хелсчеки)

Метрики/хелсчеки трейд-ленты — в скоупе T-34 (как и обновление docs/, треб. 20). По образцу существующих
`PriceStreamMetrics`{robot,symbol}/`OrderStreamMetrics`{account}/`TradingRecorder`; регистрация — через общий
`Monitoring` в `/metrics`.

- **ОБЯЗАН — здоровье трейд-стрима** (лейбл {account}, аналог OrderStreamMetrics):
  `trading_trade_stream_lost_total{account}`, `trading_trade_stream_reconnected_total{account}`,
  `trading_trade_stream_reconnect_exhausted_total{account}`.
- **ОБЯЗАН — качество исполнения** ({robot,symbol}): histogram `trading_slippage_entry`/`trading_slippage_exit`
  (модуль, всегда ≥0, ревизия §1-треб6), histogram `trading_profit`; gauge `trading_positions_partial_entry{robot}`
  (`|вход − size| > 0.0001·size`, WARN, AC-EDGE.5).
- **ОБЯЗАН — атрибуция/классификация** (де-риск D2: доставка OrderId/Comment):
  `trading_trades_attributed_total{robot,method=order_id|comment}`, `trading_trades_rejected_external_total{robot}`,
  gauge `trading_trades_unclassified{robot}`, `trading_trades_replayed_total` (ON CONFLICT DO NOTHING) →
  AC-HAPPY.3/4, AC-EDGE.8/10.
- **ОБЯЗАН — сходимость/сверка** (треб.19): gauge `trading_positions_unconverged{robot}` (полнота §9 не достигнута,
  трейды ещё в пути/разрыв), `trading_volume_mismatch_total{robot}` (рассинхрон вход!=выход, AC-ERR.6),
  `trading_partial_entry_total{robot}` (WARN, вход != size; счётчик-скорость — в отличие от gauge
  `trading_positions_partial_entry` выше (состояние открытых позиций): разводятся как «скорость vs состояние»).
- **ОБЯЗАН — восстановление** (`ReconcileFromTrades`): `trading_trade_recovery_total`,
  `trading_trade_recovery_errors_total`, `trading_trade_recovery_duration_seconds`,
  `trading_trade_recovery_retried_total` (счётчик ретраируемых попыток GetTrades, Доработка 2),
  `trading_trade_recovery_replayed_total` (догон/дедуп после рестарта) → AC-HAPPY.9/10, AC-ERR.2.
- **ОБЯЗАН — персист:** `trading_trade_persist_fail_total{robot}` (фатальный сбой вставки трейда, AC-ERR.1).
- **ОБЯЗАН `trading_trade_lag_seconds`** (transact_at → обработка): диагностика задержки/backlog'а и «трейдов в
  пути». Требует монотонный локальный источник времени (`transact_at` — брокерские распределённые часы → шум) и
  аккуратные бакеты гистограммы. (Опциональность снята — делаем.)
- **ОБЯЗАН `trading_position_event_queue_depth`** (глубина FIFO-очереди позиции; contention per-position мьютекса,
  AC-ERR.5): видит накопление очереди сериализации двух лент, дополняет gauge `unconverged`. Инструментирует
  in-memory очередь (небольшие накладные на горячем пути приняты). (Опциональность снята — делаем.)
- **Хелсчеки — readiness vs liveness при флапе (Доработка 4):** после t-45 робот **не крашится** на транзиентном
  флапе (движок терпеливо ретраит старт, стрим реконнектится) → **liveness (`/healthz`) НЕ трогаем** — остаётся
  зелёной при живом процессе независимо от флапа (`/healthz = OK`). Деградацию трейд-ленты несёт **readiness**:
  `/readyz = KO` при `trade_stream_exhausted` — **ОБЯЗАН**; «закрытые позиции, не сведённые дольше grace»
  (`unconverged`) — **ОБЯЗАН** (порог/grace — конфиг; сходимость и grace-политика за T-38/T-39); `recovery_pending`
  (recovery в процессе/исчерпан). В сводку (аналог `/health/robots`) per-робот: число неклассифицированных
  трейдов и `unconverged` — **ОБЯЗАН**. Принцип: loss/деградация стрима → readiness-деградация, не liveness —
  это единственный ранний индикатор деградации трейд-ленты (иначе невидима до отчётной сверки). (Треб. 21.)
- **Дашборд Grafana** (новый, в составе T-34):
  `deploy/observability/grafana/dashboards/t-34-trade-stream-metrics.json` (монтируется compose'ом
  observability-стека, см. скилл `observability`) — все `trading_trade_*`/`trading_slippage_*`
  /`trading_positions_unconverged`/`trading_volume_mismatch_total`/`trading_trade_recovery_retried_total` и пр.
  (треб. 21).

### Компоненты (границы)

Источник live-трейд-ленты проектируется **строго по аналогии с уже существующими провайдерами стримов**
(`OrderStreaming`/`OrderStreamProvider`/`RealOrderStreaming` в `order_stream/`: интерфейс стрима → handle + канал
событий, вендорный адаптер «callback → канал», провайдер per-аккаунт с reconnect/backoff):

- `TradeStreaming` interface (по образцу `OrderStreaming` в `order_stream/order_stream_provider.go`):
  `NewTradeStream(ctx, accountID) (TradeStreamHandle, <-chan *events.TradeEvent)`;
  `TradeStreamHandle` = `Start()/Close()`. Канал закрывается на терминальном выходе стрима или `Close` —
  провайдер по закрытию канала переподключается (reconnect ≤ MaxAttempts).
- `RealTradeStreaming` — вендорный адаптер (по образцу `RealOrderStreaming`/`convertOrderState` в
  `real_order_streaming.go`): вызывает источник стрима трейдов счёта и конвертирует приходящую сделку в
  `TradeEvent` (`order_id`, `comment`, `price`/`price_nano`, `size`/`quantity`, `side` (только хранение),
  `transact_at`, `trade_id` — дедуп). Мост callback→канал и границы reconnect — как в `NewOrderStream`.
- `TradeStreamProvider` — один на счёт (по образцу `OrderStreamProvider`): reconnect+backoff
  (options `WithReconnect/WithClock/WithLogger`), `onLost`-эскалация потери потока, жизнь = процесс.
  Проводка в DI: `NewRealTradeStreaming(client, logger)` + `NewTradeStreamProvider(...)`, подписка в
  `robot_process.go` → AC-HAPPY.9.
- Модель работы стрима: (а) **live-путь** — мгновенный приход следок счёта на подписке; (б) **recovery-путь** —
  разовый pull `client.AccountService.GetTrades(ctx, accountID, start, end, limit)` (уже объявлен в
  `internal/finam/client/services.go`), применяется тем же `ApplyTrade` путём с дедупом по `trade_id`.
  Два источника НЕ дублируют друг друга: live подписывает новые следки, recovery закрывает разрывы после рестарта.
- **Подтверждено (вручную):** стрим-метод трейдов — `OrdersService.SubscribeTrades`
  (proto `/grpc.tradeapi.v1.orders.OrdersService/SubscribeTrades`, server-streaming, отдаёт `Trade` с `OrderId`/`Comment`).
  В `Ruvad39/go-finam-grpc@v0.8.1` метод не обёрнут (только унарные), поэтому `RealTradeStreaming` строит запрос
  напрямую через proto `orders.OrdersServiceClient`; внутренний интерфейс `TradeStreaming`/`real_trade_streaming.go`
  при этом не меняется. live-путь собирается; pull-восстановление через `GetTrades` — резерв/recovery после рестарта.
- Метрики потери/реконнекта потока трейдов — account-уровень, по образцу `OrderStreamMetrics`
  (`trading_trade_stream_lost_total{account}` и т.п.), регистрация через общий `Metrics`/`TradingRecorder`.
- `bookSegment` — per-position мьютексы (map positionID→mutex) для двух лент → AC-ERR.5.
- `positionStore`-интерфейс (`position/shared.go`) — сигнатуры `CreatePosition` (+size, +signal_entry_price),
  `MarkClosing` (без цены, R4.3), новая операция `SetSignalExitPrice` (вызывается на `onCloseSignal`), `ClosePosition`
  (упрощена) → AC-HAPPY.1/2/7.

### Тестирование
- **ОБЯЗАН** (реальная БД): `ApplyTrade` — атрибуция `order_id`/метка, сторонний отброс, идемпотентность
  `trade_id`, `position_id NOT NULL` → AC-HAPPY.3/4, AC-EDGE.8/10/12.
- **ОБЯЗАН:** классификация вход/выход + recalc VWAP/profit/slippage на закрытии; поздний трейд после `closed`
  → AC-HAPPY.5/6/8.
- **ОБЯЗАН:** ленивая классификация, порядок «трейд → заявка» (финал не зависит от порядка) → AC-EDGE.1.
- **ОБЯЗАН:** NULL-семантика (`draft→failed` без филлов; открытая позиция) → AC-EDGE.3/4.
- **ОБЯЗАН:** частичное закрытие (`вход != выход`, `qty_filled < size`, WARN) → AC-EDGE.5.
- **ОБЯЗАН:** конкуренция лент под per-position мьютексом с `-race` → AC-ERR.5.
- **ОБЯЗАН:** миграции — интеграционный тест схемы (`finam_trades`, колонки позиции, `close_price`/`pnl`
  сохранены — не удалены в T-34, req 9) → AC-EDGE.12.

## Область изменений

**Создать:**
- `internal/events/trade_event.go` — тип `TradeEvent`.
- `internal/trading_robot/order_stream/trade_stream_provider.go` — `TradeStreamProvider` (+`TradeStreaming`).
- `internal/trading_robot/order_stream/real_trade_streaming.go` — адаптер `SubscribeTrades → TradeEvent`.
- `internal/trading_robot/position/trade_apply.go` — `bookSegment.ApplyTrade` (атрибуция, классификация, recalc).
- `internal/trading_robot/position/trade_recovery.go` — `ReconcileFromTrades` (GetTrades через `brokerretry.Retry`).
- `internal/trading_robot/brokerretry/` — общий хелпер «транзиентный broker-gRPC → ретрай с backoff»
  (`IsTransient`/`Retry`, Доработка 1; **отдельный мини-PR перед phase-5** — t-34 лишь зависит от готового пакета;
  юнит-тесты категоризации и backoff — здесь же, в одном месте).
- `internal/store/finam_trade.go` — сущность и repo `finam_trades`.
- миграция(и) goose: `finam_trades` + колонки позиции (без удаления `close_price`/`pnl`).
- тесты: `trade_stream_provider_test.go`, `trade_apply_test.go`, `trade_recovery_test.go`, store/migration-тесты.

**Изменить:**
- `internal/trading_robot/position/shared.go`, `book.go` — интерфейс `positionStore`, per-position мьютексы.
- `internal/store/position_store.go` — колонки/скан, `CreatePosition` (+size/+signal_entry_price), `MarkClosing`
  (без цены), `SetSignalExitPrice` (новая, на `onCloseSignal`), `ClosePosition` (упрощение).
- `internal/trading_robot/order_stream/order_stream_provider.go` — только если потребуется общий каркас провайдера;
  иначе не трогать.
- `internal/di/robot_process.go` — сборка/подписка `TradeStreamProvider`.
- `internal/trading_robot/strategies/futures/universal_classic/...` — сигнал с `close`-ценой (вход/выход).
- моки/тесты пакета `position` под изменённые сигнатуры.
- `internal/trading_robot/engine/startup_retry.go`, `internal/trading_robot/position/book_recovery.go` — перевод
  `isTransientBrokerError`/`retryBrokerCall`/`isRetryableOrderErr` на общий `brokerretry` (Доработка 1; в рамках
  мини-PR выноса перед phase-5, не внутри phase-1..6 — граница скоупа по Доработке 5).
- `docs/` — актуализировать архитектурные диаграммы и описания потоков торгового робота под трейд-ленту
  (`finam_trades`, `TradeStreamProvider`/`TradeStreaming`/`RealTradeStreaming`, `ApplyTrade`, per-position
  сериализация двух лент, метрики потока трейдов, единый автор метрик); обновление — в той же итерации,
  что и реализация (треб. 20).

**Не трогать:**
- `internal/trading_robot/position/order_apply.go` — логика статус-ленты (кроме обязательного снятия записи
  метрик из `ClosePosition` и **замены частичного-revert-в-open на эскалацию при рассинхроне объёмов**,
  треб.19/§13.3).
- Статусная модель заявки/позиции (`opening/open/closing/closed/failed`).
- `finam_orders` (без `price`), `internal/price/provider`, MOEX/momentum, прочие стратегии — вне скоупа.
