# Ограничения: Рефакторинг торгового робота в event-driven (eventual) архитектуру (T-21)

## Базис (из skills, не переопределяется)
- Паттерны → `.claude/skills/core/code-style.md`
- Структура → `.claude/skills/core/skeleton.md`
- Тесты → `.claude/skills/core/testing.md`

> Это дельта: только специфика T-21. Общие паттерны (pkg/errors wrap, ctx первым,
> интерфейсы рядом с использованием, testify + реальная БД, миграции goose) — из базиса.
> Стек: Go 1.23.10, pkg/errors, lib/pq, goose.

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/events/bus.go` — in-memory Event Bus. → AC-HAPPY.10
- ОБЯЗАН: `internal/events/types.go` — `Event`, `StrategySignal` (с `Intent`, `RequestID`), `ExecutionRequest`, `ExecutionResult`, `PositionEvent`. → AC-HAPPY.2/3/10
- ОБЯЗАН: `internal/trading_robot/position/manager.go` — PositionManager. → AC-HAPPY.2/4, AC-EDGE.1/2/3, AC-ERR.3, AC-RACE.2
- ОБЯЗАН: `internal/trading_robot/executor/executor.go` — Executor (дедуп по `RequestID`). → AC-RACE.1, AC-ERR.7
- ОБЯЗАН: `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go` — новая сигнатура. → AC-EDGE.12
- ОБЯЗАН: `internal/trading_robot/engine/engine.go` + `engine/strategy.go` — `WireFatal`, dedupe. → AC-HAPPY.6, AC-ERR.2/5, AC-RACE.3
- ОБЯЗАН: перенос `robot_service.go`, `run_manager.go`, `robot_config.go`, `helper` в `internal/trading_robot`.
- ОБЯЗАН: goose-миграции: колонка `status` в `finam_positions` (draft/open/closed/failed), удаление `is_open`, новая таблица `position_events`. → AC-HAPPY.2/4, AC-RACE.5
- НЕ ДОЛЖЕН: трогать `internal/trading_system/backtests/*`, `statistic`, `deals`, `report`, сценарии `cmd/simpletrend`, `cmd/app/trading_system` — вне скоупа (исследовательский стек).
- НЕ ДОЛЖЕН: сохранять/удалять `engine/sink.go`, `restore.go`, `events.go` до этапа 7 (после переноса всей логики в PM/Executor) — иначе теряется персистентность.
- НЕ ДОЛЖЕН: реализовывать множественность стратегий (issue_4, смена стратегии без перекомпиляции) — вне скоупа T-21, отдельная задача (реестр стратегий по `strategy_type`). → proposal §2.1
- ОБЯЗАН: `order_management/order_placer.go` — проставлять `orders.Order.Comment = "robotID:positionID:side"`
  на открывающую заявку (после `NewBuyOrder`/`NewSellOrder`, до `PlaceOrder`). → AC-HAPPY.17
- ОБЯЗАН: `order_management.OrderPlacer` **дополняется методом `GetOrders(ctx, accountId)`** (чтение
  заявок счёта) — используется PM при восстановлении; сигнатура `PlaceOrder(ctx, side, symbol, size)`
  НЕ меняется (её используют независимые потребители, в т.ч. `filtered_trend_v1` — вне скоупа).
  → AC-HAPPY.17, AC-EDGE.15
- ОБЯЗАН: comment `robotID:positionID:side` **формируется в Executor** (из `ExecutionRequest`) и
  применяется к `orders.Order.Comment` до `PlaceOrder`. → AC-HAPPY.17
- ОБЯЗАН: `executor/executor.go` (+ фейки в `executor_test.go`/`bench`) — формирование comment из
  `ExecutionRequest`. → AC-HAPPY.17
- ОБЯЗАН: `position/manager.go` — в `Restore` заменить безусловный откат draft на поиск связанной
  заявки через `OrderPlacer.GetOrders` + парсинг comment. → AC-EDGE.15/16/17/18/19
- ОБЯЗАН: mock `order_management/mock/order_placer_mock.go` — регенерировать (метод `GetOrders`);
  `filtered_trend_v1` дополнить `GetOrders`-стабом в `recordingOrderPlacer` (узкий скоуп-риппл вне
  `futures_simple` — подтверждён на этапе исполнения). → AC-HAPPY.17
- НЕ ОБЯЗАН: goose-миграция (comment живёт на стороне брокера `orders.Order.Comment`; восстановление
  заполняет существующее `finam_positions.open_order_id` — схема не меняется).

### Компоненты
- ОБЯЗАН: `events.Bus` = `Publish(ctx, Event) error`, `Subscribe(topic string, handler) (Subscription, error)`; in-memory, **синхронная (та же горутина) детерминированная доставка** — фиксируется явно (V-21); неподписанные топики — no-op. Перевод на асинхронную доставку — вне скоупа T-21, фиксируется TODO-комментарием в `bus.go`. → AC-HAPPY.10
- ОБЯЗАН: `Event` базовый — `Topic() string`, `Timestamp() time.Time`.
- ОБЯЗАН: `StrategySignal` содержит `Intent` (Open/Close), `Symbol`, `Side`, `Size`, `Price *float64`, `Confidence`, `Reason`, `Timestamp`, `RequestID (uuid)`. → AC-HAPPY.2
- ОБЯЗАН: `engine.Strategy.HandleCandle(ctx, history *PriceHistory, latestCandle *store.PriceCandle, position *store.FinamPosition) error` — стратегия не хранит позицию. → AC-HAPPY.5, AC-EDGE.4
- ОБЯЗАН: `position.Manager` — **единственный владелец позиций**: создаёт `draft` (без
  `open_order_id`) до `Publish(execution.request)` (позиция существует в БД до исполнения),
  по `ExecutionResult.success` переводит `draft→open` (`MarkOpen(id, openOrderID)`); обратная
  связь заявки (`finam_orders.position_id`) — при `CreateOrder` из `ExecutionRequest.PositionID`,
  пост-хок `SetPositionID` PM не вызывает; по failure — `draft→failed`; `pending[symbol]` ставится
  до `ExecutionRequest`, снимается по результату; откат на failure. **PM позицию НЕ размещает через
  `OrderPlacer`.** → AC-EDGE.3, AC-ERR.1/3, AC-HAPPY.2/4
- ОБЯЗАН: `executor.Executor` — **единственный исполнитель заявок** (и владелец записи ордера):
  идемпотентен по `RequestID` (один `PlaceOrder` на запрос), размещает ордер у брокера через
  `OrderPlacer`, пишет строку ордера в `finam_orders` из `ExecutionRequest`, включая обязательный
  `PositionID` (`finam_orders.position_id`, NOT NULL); саму позицию НЕ создаёт и НЕ меняет статус.
  → AC-RACE.1, AC-HAPPY.3, AC-ERR.7
- ОБЯЗАН: `engine.New(..., pm, logger)` — `positionManager` передаётся в конструктор движка (V-10),
  движок берёт позицию через `GetPosition` для `HandleCandle`; `engine.WireFatal(ex)` — провязка
  эскалации Executor в `errChan` (эскалация PM — движок держит pm из конструктора и провязывает
  в `Run`); `fatalOnce` защищает небуферизованный `errChan`. → AC-ERR.5
- ОБЯЗАН: движок вызывает `HandleCandle` не чаще раза в минуту (`handledMinute` вместе с `brokerTime`-фильтром). → AC-HAPPY.6
- ОБЯЗАН: `position`/`executor` мутируют состояние под `sync.Mutex`; `ExecutionResult` для неизвестного `RequestID` игнорируется. → AC-RACE.2/3
- ОБЯЗАН (V-20, механика блокировок): в PM `sync.Mutex` закрывает **только изменяемую память**
  (`pending`, открытые позиции) и никогда не удерживается поверх медленных вызовов
  (`PlaceOrder`, SQL-персист, `Publish` на синхронной шине) — иначе не-reentrant mutex даёт
  самодедлок на цепочке `onStrategySignal → Publish` → Executor → `Publish(execution.result)` →
  `onExecutionResult` (повторный `Lock()` той же горутиной) и блокирует конкурентные обращения
  на время `OrderPlaceTimeout`. Порядок: короткий `Lock` (гейты + `pending[symbol]=RequestID`) →
  `Unlock` **до** публикаций/сети; внешние шаги (`CreatePosition(draft)`, `Publish(execution.request)`)
  вне лока; `onExecutionResult` и `GetPosition` — отдельные короткие критические секции;
  `pending` ставится строго **до** `Publish(execution.request)`. → AC-RACE.3/4/7/8
- ОБЯЗАН: переходы позиции (`draft→open`, `open→closed`, `draft→failed`) атомарны с записью `position_events` (транзакция/unit-of-work). → AC-RACE.5
- ОБЯЗАН: формат comment строго `robot_id:position_id:side` (разделитель `:`, side как `position.Side`
  — `BUY`/`SELL`); длина ≤ 128 символов. Заявка считается связанной с draft ТОЛЬКО при полном
  совпадении `robot_id` И `position_id`; частичное/чужое совпадение → заявка игнорируется. → AC-EDGE.15/18
- ОБЯЗАН: восстановительное правило draft (переопределяет безусловный откат 26a): `FILLED`/`EXECUTED`
  → `MarkOpen(id, orderID, openedAt)`; `NEW`/`PARTIALLY_FILLED` → **`MarkPending(id)`** (статус
  `pending`); терминальный неисполненный (`CANCELED`/`REJECTED`/`EXPIRED`/`FAILED`/
  `DENIED_BY_BROKER`/`REJECTED_BY_EXCHANGE`) → откат `draft→failed`; нет заявки/нет совпадения →
  откат `draft→failed`. `FILLED`/`EXECUTED` **равнозначны** как «исполнено» (МИНОР-3) — пометить
  комментарием в коде условия. `opened_at` — из `OrderState.TransactAt`/`AcceptAt` при наличии, иначе
  `time.Now()`. → AC-EDGE.15/16/17/18
- ОБЯЗАН: `MarkPending(id)` — транзакционный переход `draft → pending` (атомарно с аудитом
  `position_events`), как прочие переходы (AC-RACE.5). → AC-EDGE.16
- ОБЯЗАН: `PM.GetPosition(symbol)` для `pending` возвращает **не-nil** позицию (стратегия не
  открывает новую); для `draft` — `nil` (решение [E]). → AC-EDGE.16/20, AC-RACE.4
- ОБЯЗАН: стратегия инициирует закрытие **только для `status = open`** (ветка close при
  `position != nil && position.Status == open`); по `pending`/`draft` — без close и без open.
  → AC-EDGE.20, треб. 14/15/26g
- ОБЯЗАН: PM для восстановления использует **`OrderPlacer.GetOrders`** и владеет `accountID`
  (инъекция в конструктор/контекст PM). → AC-EDGE.15
- ОБЯЗАН: сбой `GetOrders` на старте — **критическая эскалация** `SetFatalHandler([CRITICAL ...])`,
  стоп робота (восстановление — критическая операция; без брокера нельзя классифицировать draft);
  fail-safe откат НЕ применяется. → AC-EDGE.19, AC-ERR.3/8
- ОБЯЗАН (V-20 / AC-RACE.8): `GetOrders` — внешний сетевой вызов; выполняется вне критических секций
  PM (лок никогда не удерживается поверх брокерского вызова); на вызов установлен таймаут (правило
  микросервисов: все исходящие вызовы с таймаутом). → AC-RACE.8, AC-EDGE.19
- ОБЯЗАН: простановка comment не меняет семантику `ExecutionResult.success` (12d «ордер принят», а
  не заполнен) — comment лишь восстановительно-диагностический тег. → AC-HAPPY.17, AC-EDGE.9

### Persist и данные
- ОБЯЗАН: `AbstractPosition`-состояние выражается `status` enum: `draft`/`pending`/`open`/`closed`/
  `failed`; открытой считается строго `status = open` (ни `draft`, ни `pending` — не открыты);
  `is_open` удаляется (дублирует enum); `open_order_id` и `opened_at` проставляются на `open` (не на
  draft/pending); индекс `(robot_id,is_open)` пересоздаётся на `(robot_id,status)` (частичный по
  открытым); `CountByIsOpen` заменяется `GetOpenPositionsByRobot` по `status=open`. Статус —
  `VARCHAR(20)` без CHECK → добавление `pending` не требует миграции; `position_events` добавляет
  переход `draft → pending`. → AC-HAPPY.4, AC-EDGE.16, треб. 25a/26g
- ОБЯЗАН: **семантика `draft`** — дафт-запись это **не открытая позиция** (заявка на открытие ещё
  не размещена/не исполнена): создаётся PM до `Publish(execution.request)` без `open_order_id`;
  `PM.GetPosition` возвращает для draft `nil` (не-открытую); от повторного открытия защищают
  dedupe + in-flight гейт `pending`. → AC-HAPPY.2, AC-EDGE.4, AC-RACE.4
- ОБЯЗАН: восстановление поднимает `status=open`; отдельный проход по «зависшим» `draft` до `engine.Run`. → AC-EDGE.4/6
- ОБЯЗАН: `position_events` — append-only журнал (без UPDATE/DELETE). → треб. 26b, AC-RACE.5

### Производительность и метрики (V-22 / V-23)
- ОБЯЗАН (V-22): `OrderPlaceTimeout` = **5s** (в коде сейчас 10s в `internal/config/timeout.go` —
  при реализации привести к 5s). → AC-HAPPY.3, AC-ERR.1
- ОБЯЗАН (V-22): метрики латентности меряют **весь торговый путь целиком**
  (`HandleCandle → Signal → PM → Executor → OrderPlacer → Result → PM`) и **отдельно** запросы
  к брокеру (`order_place_duration` histogram); накладные шины-и-PM (без брокера) — p95 < 1ms.
  Порог 50ms ко всему пути НЕ предъявляется (брокер ≫ 50ms). → критерий успеха (треб. 39)
- ОБЯЗАН (V-23): метрика `event_bus_latency` **не регистрируется** в текущем (синхронном) режиме,
  но **держится как задел под асинхронную доставку** (V-21): фиксируется в инвентаре метрик как
  future / tech debt; реализация — при переводе шины на async (TODO в `bus.go`). Сейчас
  латентность по топикам — логи (29j). → треб. 30, proposal §8

### Логирование (R5 из t-20, контракт усиливается)
- ОБЯЗАН: все компоненты (движок, стратегия, PM, Executor, шина, эскалация) пишут через общий
  `*zap.Logger` (JSON, stdout+файл, ротация per-robot из `helper.NewRobotLogger`/`DefaultLogConfig`);
  stdlib `log.Printf` из стратегии/движка удаляется. → AC-HAPPY.12, т-20:R5
- ОБЯЗАН: общий `logger` инжектится в конструкторы ВСЕХ компонентов:
  `NewInMemoryBus(logger)`, `NewManager(..., logger)`, `NewExecutor(..., logger)`,
  `NewFuturesUniversalClassic(bus, config, logger)`, `engine.New(..., pm, logger)`. → AC-HAPPY.12
- ОБЯЗАН: перенос текущих логов (ТС/стратегия: окна SMA/koef/open-close; движок: запуск/стоп/
  свеча/ошибка/канал цен/история) в zap 1-в-1 по смыслу. → AC-HAPPY.12/14
- ОБЯЗАН: поле-контекст `request_id` на цепочке сигнал→исполнение, `robot_id`/`run_id` где уместно. → AC-HAPPY.15
- ОБЯЗАН: логи создания/перехода позиции (`position_id`, `from_status→to_status`, order_id). → AC-HAPPY.13
- ОБЯЗАН: логи создания/исполнения заявки (`order_id`, symbol, side, size; success, filled_quantity). → AC-HAPPY.14
- ОБЯЗАН: логи публикации `StrategySignal` (request_id, intent, side) и восстановления на старте
  (кол-во поднятых позиций / обработанных draft). → AC-HAPPY.15, AC-HAPPY.1, AC-EDGE.6
- ОБЯЗАН: логировать дубли/идемпотентность (`ExecutionResult` с неизвестным request_id,
  повторный `ExecutionRequest`) и partial fill — `warn`. Сбой персиста ордера (`CreateOrder`) —
  `error` с маркером `critical` (КРИТИЧЕН, AC-ERR.7). → AC-RACE.1/2, AC-EDGE.9/10, AC-ERR.7
- ОБЯЗАН: dedupe-пропуск движка и историческая свеча — на `debug` (шумовой риск). → AC-HAPPY.6
- ОБЯЗАН: сохранить `zap.Bool("critical", true)`/`CRITICAL` при переносе эскалации sink→PM/Executor
  и для пороговой эскалации стратегии в движке. → AC-ERR.8/2
- НЕ ДОЛЖЕН: логировать токены/ключи/чувствительные данные. → AC-EDGE.14
- НЕ ДОЛЖЕН: шина логировать `request_id` (базовый `Event` его не несёт) — только topic на debug.
- ОБЯЗАН: лог обработки draft на старте с исходом (`restored_as_open`/`kept_draft_in_flight`/
  `rolled_back`; поля `position_id`, `symbol`, `decision`; `warn`/`info`). → AC-HAPPY.13, AC-EDGE.6
- ОБЯЗАН: сбой `GetOrders` на старте — `error` c `zap.Bool("critical", true)` и текстом `CRITICAL`.
  → AC-EDGE.19, AC-ERR.8
- НЕ ДОЛЖЕН: логировать токены/чувствительные данные (accountID сам по себе не секрет, но токен —
  нет). → AC-EDGE.14

### Тестирование
- ОБЯЗАН: unit `position`/`executor` с моками шины/OrderPlacer (общие юнит-паттерны из code-style/testing). → AC-EDGE.1/2/3, AC-RACE.1/2, AC-ERR.1/7
- ОБЯЗАН: integration `store` против реальной БД (`TEST_DATABASE_URL`), включая миграции статуса и `position_events`. → AC-HAPPY.2/4/9, AC-RACE.5, AC-ERR.3
- ОБЯЗАН: `go test -race` по `position`/`executor`/`events`. → AC-RACE.3
- ОБЯЗАН: обновить `cmd/strategy_comparison_tests/futures_simple/main.go` (компилируется). → AC-EDGE.8
- ОБЯЗАН: unit executor/placer — на открывающей заявке `order.Comment == robotID:positionID:side`
  (фейк placer'а фиксирует переданный comment). → AC-HAPPY.17
- ОБЯЗАН: unit парсера comment — валидный / невалидный формат / чужие `robot_id` или `position_id`
  (не совпадают → заявка не связана). → AC-EDGE.15/18
- ОБЯЗАН: unit/integration `Manager.Restore` с фейком `GetOrders`: draft+`FILLED`→`MarkOpen` (не failed);
  draft+`NEW`/`PARTIALLY_FILLED`→не тронут; draft+терминальный неисполненный→откат; draft без
  совпадения→откат; ошибка `GetOrders`→эскалация (стоп). → AC-EDGE.15/16/17/18/19
- ОБЯЗАН: проверка, что `GetOrders` не вызывается под локом PM (V-20/AC-RACE.8); `go test -race`
  по `position`/`executor` сохранён. → AC-RACE.8
- НЕ ДОЛЖЕН: использовать моки БД — только реальную БД (`TEST_DATABASE_URL`); брокер — фейк/mock
  `OrderService` (`services_mock.go`). → AC-EDGE.15/16/17/18/19

## Область изменений
- **Создать:**
  - `internal/events/bus.go`, `internal/events/types.go`
  - `internal/trading_robot/position/manager.go`
  - `internal/trading_robot/executor/executor.go`
  - goose-миграции: `xxx_add_status_to_finam_positions.sql` (+ удаление `is_open`), `xxx_create_position_events.sql`
- **Изменить:**
  - `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go`
  - `internal/trading_robot/engine/engine.go`, `engine/strategy.go`
  - `internal/trading_robot/order_management/order_placer.go` (перенос; consumer — executor)
  - `internal/trading_robot/robot_service.go`, `run_manager.go`, `robot_config.go`, `helper`
  - `internal/store/finam_position.go` (поле `status`), `position_store.go` (методы двухфазного создания)
  - `cmd/trading_robot/main.go` (последовательность запуска)
  - `cmd/strategy_comparison_tests/futures_simple/main.go` (новая сигнатура)
  - `internal/di/container.go` (новые импорты)
- **Изменить (доработка — восстановление через comment):**
  - `internal/trading_robot/order_management/order_placer.go` (метод `GetOrders` + применение comment до `PlaceOrder`)
  - `internal/trading_robot/executor/executor.go` (+ `executor_test.go`, `bench`) — формирование comment из `ExecutionRequest`
  - `internal/trading_robot/position/manager.go` (+ manager-тесты) — восстановление draft через `OrderPlacer.GetOrders` + парсинг comment
  - `cmd/trading_robot/main.go` — инъекция `accountID`/placer'а с `GetOrders` в PM
  - `internal/trading_robot/order_management/mock/order_placer_mock.go` — регенерация (метод `GetOrders`)
- **Риппл (узкий, подтверждён):** `filtered_trend_v1` — добавить `GetOrders`-стаб в
  `recordingOrderPlacer` (`strategy.go` вызовы `PlaceOrder` 4-арг не меняются); остальной
  исследовательский стек — не трогать (треб. 2/24a).
- **Не трогать:**
  - `internal/trading_system/backtests/*`, `statistic`, `deals`, `report` — исследовательский стек, вне скоупа
  - `cmd/simpletrend`, `cmd/app/trading_system`, прочие `cmd/strategy_comparison_tests/*` — вне скоупа (кроме `futures_simple`)
  - `internal/monitoring` — только добавляются новые метрики (не ломать существующие)
  - `internal/price/provider` — UNCHANGED (движок остаётся имплементацией `RealtimePriceSubscriber`)
