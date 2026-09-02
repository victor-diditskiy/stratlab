# Требования: Рефакторинг торгового робота в event-driven (eventual) архитектуру (T-21)

## Резюме задачи

Перевести живого торгового робота (`cmd/trading_robot/main.go`, компоненты сейчас в
`internal/trading_system/...`) с монолитного orchestrator-bootstrap на
event-driven (eventual) архитектуру c in-memory Event Bus. Ослабить связность (стратегия
перестаёт ходить напрямую в брокер), развести обязанности: `PositionManager` (позиции,
риск, источник истины), `Executor` (исполнение), `Engine` (поток данных), `Strategy`
(сигналы). Сохранить все существующие контракты: статусы робота R1–R6 и AC-* из t-20.
Код робота переносится в `internal/trading_robot`; исследовательский стек
(`internal/trading_system/backtests/*`, `statistic`, `deals`, `report`) не затрагивается.

> **issue_4 (поддержка нескольких стратегий, смена без перекомпиляции) — вне скоупа T-21.**
> Отдельная задача (реестр стратегий по `strategy_type`); рефакторинг сохраняет единственную
> стратегию `universal_classic`. Не реализуется здесь. → proposal §2.1/§12

## Уточнения

- [Q1]: В `StrategySignal` (§3.2) нет поля `RequestID`, но гейт §4.2 использует
  `ev.RequestID` — как быть?
  - [A1]: Добавить поле `RequestID` (uuid) в `StrategySignal`. `PositionManager`
    сохраняет `RequestID` в `pending[symbol]` и сопоставляет с `ExecutionRequest`/
    `ExecutionResult` (сквозная трассировка сигнал → исполнение).
- [Q2]: В таблице событий указаны подписчики `monitoring`/`analytics`, но sink
  удаляется и «наблюдатели позже» — кто реально подписывается сейчас?
  - [A2]: В этом рефакторинге на события подписываются только внутренние компоненты
    — `PositionManager` и `Executor`. Мониторинг/analytics-подписчики — будущее; шина
    no-op для неиспользуемых топиков. Персистентность позиций идёт напрямую через
    `PositionManager → store` (не через события).
- [Q3]: `issue_5` («нет истории изменений позиций») и пометка store «вариант A» —
  менять ли схему БД?
  - [A3]: Да, добавить новую таблицу аудита позиционных событий (`position_events`) +
    goose-миграцию в дополнение к существующей `finam_positions`. `finam_positions`
    остаётся каноническим состоянием (источник истины), `position_events` —
    неизменяемый журнал переходов (audit-trail).

## Финальные требования

**Пакет и структура**
1. Код робота переносится механическим `git mv` в `internal/trading_robot` без
   изменения логики (этап 0): `engine`, `strategies/.../universal_classic`,
   `order_management`, а также `robot_service.go`, `run_manager.go`, `robot_config.go`,
   `helper` (RobotLogger и вспомогательные). Импорты обновляются: `cmd/trading_robot/main.go`
   и `internal/di/container.go` начинают импортировать новые пути.
2. Исследовательский стек (`internal/trading_system/backtests/*`, `statistic`,
   `deals`, `report`, сценарии из `cmd/simpletrend`, `cmd/app/trading_system`) не
   затрагивается рефакторингом — **кроме** `cmd/strategy_comparison_tests/futures_simple`,
   который является реальным потребителем `engine.New`/`universal_classic` и должен
   быть обновлён (см. требование 24a).
3. Перенос должен быть выполнен первой задачей.

**Event Bus и типы событий**
4. Создать `internal/events`: in-memory Event Bus (`Publish`/`Subscribe`) и типы
   `Event` (базовый `Topic() string`, `Timestamp() time.Time`). Конструктор
   `NewInMemoryBus(logger)` принимает общий `*zap.Logger` — шина логирует публикацию/приём
   на `debug` (29a/29i); базовый `Event` не несёт `request_id`.

   **Синхронность доставки фиксируется явно (V-21).** По умолчанию `Publish` вызывает
   обработчики подписчиков в той же горутине (синхронная доставка): это намеренно — при
   синхронной шине цепочка `Signal → PM → Executor → Result` детерминирована и исполняется
   в одном вызове `HandleCandle`, что минимизирует риск регресса и гонок; «асинхронность»
   здесь композиционная (развязка компонентов), а не по потокам/очередям. **Принятое
   техническое решение (tech debt / TODO):** перевод шины на асинхронную доставку
   (очередь/горутина на топик `execution.result` или целиком) — **вне скоупа T-21**, выносится
   отдельной задачей и должно быть зафиксировано TODO-комментарием в `bus.go` (например,
   `// TODO(robot-refactoring): async delivery — out of scope T-21`); до этого синхронная
   доставка и корректный порядок блокировок PM (механика V-20 в треб. 31) обязательны.
5. Создать события: `StrategySignal`, `ExecutionRequest`, `ExecutionResult`,
   `PositionEvent` с маппингом на топики (`strategy.signal`, `execution.request`,
   `execution.result`, `position.updated`).
6. `StrategySignal` содержит `Intent` (`IntentOpen`/`IntentClose`), `Symbol`, `Side`,
   `Size`, `Price *float64`, `Confidence`, `Reason`, `Timestamp` и поле
   `RequestID` (uuid) (уточнение A1).
7. В рефакторинге на события подписываются только `PositionManager` и `Executor`;
   для остальных топиков шина no-op (уточнение A2).

**PositionManager**
8. Создать `internal/trading_robot/position/manager.go`: подписка на `StrategySignal`,
   риск/валидация, состояние позиции в памяти, источник истины позиции, восстановление.
9. PositionManager — единственный источник истины позиции; стратегия не хранит
   позиционного состояния. Стратегия получает позицию аргументом `HandleCandle`.
10. In-flight гейт `pending[symbol]` (симметричный для open/close) ставится до
    публикации `ExecutionRequest` и снимается по `ExecutionResult`; дубли
    (duplicate_open/no_position/in_flight) отклоняются с метрикой.
    **(решение [D])** запись `pending[symbol]` хранит связку `requestID` **и** `positionID`
    (созданного draft); при `onExecutionResult` корреляция выполняется **по `RequestID`** (A1),
    из записи извлекается `positionID`, и `OrderID` переносится в `MarkOpen(positionID, OrderID)`
    (простановка `finam_positions.open_order_id`, см. 12c) — это механизм переноса `open_order_id`.
11. Восстановление позиций (`Restore(ctx, symbol)`) из БД до старта торговли; после
    рестарта нет повторного открытия (закрывает gap_2 / AC-ERR.3, AC-HAPPY.10-11).

    > **Остаточное окно (сужается двухфазным созданием, см. 12c/25a/26a):** благодаря
    > `status=draft` позиция существует в БД уже до размещения ордера, поэтому краш
    > «после `PlaceOrder`, до перехода в `open`» оставляет draft-строку, которую
    > восстановление обрабатывает (26a), а не теряет. Полный reconcile по брокерским
    > позициям — вне скоупа (отдельная задача); точное правило по draft-строкам — этап
    > проектирования (26a).

**Executor**
12. Создать `internal/trading_robot/executor/executor.go`: подписка на
    `ExecutionRequest`, размещение ордеров через `OrderPlacer`, публикация
    `ExecutionResult`. Подписка Executor активируется до `engine.Run` (12a → привязка
    к последовательности запуска, требования 24/§6).

12a. **`ExecutionRequest` несёт `RobotID`, `RunID`, `Exchange`** (помимо исполняемых
    параметров symbol/side/size). Их заполняет PositionManager при публикации (решение
    по повторной сверке). Конструктор `NewExecutor(bus, orderPlacer, orders, logger)` —
    принимает узкую персистентность заявок (`OrderStore.CreateOrder`): без неё персист ордера
    (12b) на стороне Executor невозможен (отклонение от раннего варианта `(bus, orderPlacer,
    logger)` зафиксировано решением на этапе исполнения T-21); робочие атрибуты Executor читает
    из полезной нагрузки события.

12b. **Персистентность ордеров — владелец Executor** (перенос из удаляемого sink):
    после размещения ордера Executor сохраняет его в `finam_orders`
    (`OrderStore.CreateOrder`), беря `RobotID`/`RunID`/`PositionID` из `ExecutionRequest` —
    `PositionID` обязателен и проставляется при создании заявки (см. 12f) — сохраняет
    контракты AC-EDGE.3/5. **Персист ордера КРИТИЧЕН** (AC-ERR.7): `ExecutionResult{success}`
    публикуется только если строка заявки сохранена; при сбое `CreateOrder` после размещения
    ордера Executor немедленно останавливает робота (CRITICAL, fatalOnce) и публикует
    `ExecutionResult{success: false}` (PM → `draft→failed`, в отличие от критичной только позиции
    в AC-ERR.3 — здесь критичен и персист размещённого ордера: ордер у брокера без записи в
    `finam_orders` — рассинхронизация, при которой роботу нельзя продолжать торговлю).

12c. **Двухфазное создание позиции — владелец PositionManager.** PM создаёт позицию
    в `finam_positions` в `status = draft` **до** публикации `ExecutionRequest`
    (open side, symbol, robot/run/exchange), **без `open_order_id`**. По
    `ExecutionResult.success` переводит её в `status = open` и связывает открывающий ордер:
    заполняет `finam_positions.open_order_id` (метод PositionStore `MarkOpen(id, openOrderID)`).
    Обратная связь заявки (`finam_orders.position_id`) устанавливается **при `CreateOrder`** —
    Executor берёт её из `ExecutionRequest.PositionID` (атомарно с заявкой, без пост-хок
    `SetPositionID` це почвы PM). При `ExecutionResult.failure` (PlaceOrder вернул ошибку) PM
    снимает `pending`-гейт и переводит draft-строку в `status = failed` (новый статус).
    Executor лишь создаёт строку ордера (12b), позицию не создаёт и статус не меняет. Позиция
    существует в БД до исполнения — закрывает «окно» краша между размещением ордера и фиксацией
    позиции. Двухфазное стадирование (`draft → open`) относится к **открытию**; при **закрытии**
    новый draft не создаётся — PM обновляет существующую `open`-позицию через `ClosePosition`
    (→ `closed`).

12f. **`PositionID` заявки — обязательное поле.** Каждая заявка принадлежит позиции: открывающая —
    `draft.ID`, закрывающая — `openPos.ID`; PM заполняет `ExecutionRequest.PositionID` (обязательно).
    `FinamOrder.PositionID` — `string` (не указатель), колонка `finam_orders.position_id` — `NOT NULL`
    (`VARCHAR(100)`, FK к `finam_positions(id)` снят — строковая ссылка, консистентна с
    `open_order_id`/`close_order_id`; referential integrity — на уровне приложения). Инвариант:
    заявка без позиции невозможна по построению. **Legacy-sink** (order-first, треб. 27 — удаляется)
    на создании открывающего ордера позиции ещё не имеет и передаёт `""` в `position_id`, связывая
    заявку пост-хок через `SetPositionID` (до своего удаления) — разрыв обратной совместимости
    с прежним поведением синка является намеренным (решение на этапе исполнения T-21).

12g. **Метка заявки (comment) для восстановления позиции.** Executor при размещении открывающей
    заявки **формирует comment** `robotID:positionID:side` (значения из `ExecutionRequest`:
    `RobotID`, `PositionID`, `Side`) и применяет его к `orders.Order.Comment` (максимум 128 символов,
    `*pb.Order` после `NewBuyOrder`/`NewSellOrder`, до `PlaceOrder`). Формат — съёмный идентификатор
    связи «заявка ↔ позиция»: `robot_id`, `position_id` (draft.ID открывающей позиции), `side`.
    Используется на старте для восстановления draft-позиций по брокерским заявкам (см. 26a).
    Простановка не меняет семантику `ExecutionResult.success` (12d «ордер принят», а не заполнен) —
    comment лишь восстановительно-диагностический тег.
    **`OrderPlacer` расширяется методом `GetOrders(ctx, accountId)`** (чтение брокерских заявок
    счёта), которым PM пользуется при восстановлении draft-позиций (26a-ii). Сигнатура
    `OrderPlacer.PlaceOrder(ctx, side, symbol, size)` **не меняется** (её используют независимые
    потребители, в т.ч. исследовательский `filtered_trend_v1` — вне скоупа, треб. 2/24a); добавление
    `GetOrders` не ломает вызовы `PlaceOrder`, но требует дополнить `GetOrders`-стабом реализацию
    `filtered_trend_v1`/регенерировать mock (`order_management/mock/order_placer_mock.go`) — узкий
    скоуп-риппл вне `futures_simple` (подтверждён на этапе исполнения).

12d. **Семантика `ExecutionResult`**: `success` означает «ордер размещён/принят»
    (`PlaceOrder` вернул `OrderState`), а **не** гарантию заполнения — стрима
    исполнений нет, `FilledQuantity` может быть 0/partial (соответствует текущему
    поведению, где позиция фиксируется по факту размещения). Метрики/тесты именовать
    соответственно.
12e. **Идемпотентность исполнения**: один `RequestID` → ровно один `PlaceOrder` у брокера
    (дедуп ExecutionRequest на стороне Executor). PM-гейт `pending` не защищает от дублей
    на стороне Executor при at-least-once доставке — требуется собственная защита Executor
    (см. AC-RACE.1). PM игнорирует `ExecutionResult` с неизвестным `RequestID` (AC-RACE.2).

**Strategy (universal_classic)**
13. Сигнатура конструктора меняется: `NewFuturesUniversalClassic(bus, config, logger)` вместо
    `(orderPlacer, config)`; поле `bus` вместо `orderPlacer`/`emitter`, поле `logger` вместо
    stdlib `log` (стратегия обязана логировать через zap — 29a/29b).
14. `HandleCandle(ctx, history, latestCandle, position *store.FinamPosition)`; стратегия
    решает по входной позиции и публикует `StrategySignal{Intent: ...}` (открытие и
    закрытие — единое событие с разным Intent, закрывает gap_1). Закрытие генерируется **только**
    для `position.Status == open` (не для `draft`/`pending`) — см. 26g.
15. Для определения стороны закрытия стратегия использует `position.Side` (строка
    `"BUY"/"SELL"`) с маппингом в `v1.Side` по образцу `posToOrder` (restore.go) —
    ранее сторона бралась из `state.openOrder.Side`.
16. Удалить прямой вызов `PlaceOrder` и `emit()` из стратегии.

**Engine**
17. Убрать `sink`/`restorer`, `SetRobotEventSink`, `RestoreOpenPositions`; добавить
    `WireFatal(ex)`; движок получает `logger` и ссылку на `position.Manager` в конструкторе
    `engine.New(assetService, latestCandlesProvider, strategy, positionManager, logger)`
    — stdlib `log` из движка удаляется (29a/29b).
18. Движок подтягивает позицию из `position.Manager` (передан в конструктор `engine.New(..., pm, logger)`)
    и передаёт её в `HandleCandle` (ребро `engine→PM` в диаграмме 3.4 proposal). `WireFatal(ex)`
    связывает эскалацию Executor в `errChan`; эскалация PM провязывается движком из конструктора
    (см. требования 21–23).
19. Движок вызывает `HandleCandle` не чаще раза в минуту (dedupe fill-свечей): повторные
    свечи той же минуты не приводят к повторному решению; каждый dedupe-пропуск логируется
    на `debug` (не `info` — шумовой риск, несколько fill-свечей в минуту). Агрегация
    fill-свечей в реальную M1 OHLC — вне скоупа (отдельная задача).
20. Пороги эскалации стратегии сохраняются; `ctx.Done` — штатная остановка. Пороговая
    эскалация стратегии (AC-ERR.2) логируется из движка как `error` с
    `zap.Bool("critical", true)` и текстом `CRITICAL` (маркер критичности не теряется).

**Эскалация ошибок AC-ERR (gap_3)**
21. Компоненты принимают колбэк фатальной ошибки через `SetFatalHandler(func(error))`
    (PositionManager, Executor), провязанный в движок → `errChan`.
22. Критическая ошибка позиции ([CRITICAL ...]) останавливает робота сразу; пороговые
    (после N) — по достижении порога; `fatalOnce sync.Once` для защиты errChan.
23. Сохраняется поведение статусов робота: `crashed` по `errCh err!=nil`,
    `stopped` по закрытию `errCh`; graceful drain (ожидание закрытия errCh) до
    финализации статусов, повторный сигнал/таймаут — принудительный выход.

**Интеграция (cmd/trading_robot/main.go)**
24. Последовательность запуска (порядок важен — см. ниже) и активация подписок (V-13):
    корневой context → валидация env → di → конфиг → логгер → `EnsureRunning` (R1) →
    `StartRun`/`MarkRunning` (R2) →
    1. `events.NewInMemoryBus(logger)`;
    2. `position.NewManager(bus, ..., robotID, runID, exchange, logger)` — конструктор
       регистрирует подписку PM на `strategy.signal` и `execution.result`;
    3. `pm.Restore(ctx, symbol)` — восстановление позиций (в т.ч. обработка «зависших» draft);
    4. `executor.NewExecutor(bus, orderPlacer, orders, logger)` — конструктор регистрирует подписку
       Executor на `execution.request`; `orders` — узкая персистентность заявок (12b/12f);
    5. `universal_classic.NewFuturesUniversalClassic(bus, config, logger)`;
    6. `engine.New(..., pm, logger)` + `eng.WireFatal(ex)`;
    7. **активация подписок (`pm.Start()`, `ex.Start()`)** — ДО `engine.Run`: гарантирует, что PM
       и Executor уже подписаны и обрабатывают события, когда движок начнёт публиковать сигналы;
       первый `StrategySignal` не теряется (AC-HAPPY.10, AC-RACE.6);
    8. `engine.Run` → `errCh` → price_provider → metrics → shutdown-цикл.
    `Stop()` PM/Executor — в graceful shutdown (разд. 7): дождаться завершения текущих обработчиков
    (дрейн in-flight) до финализации статусов (AC-RACE.6). Убеждение: подписки регистрируются в
    конструкторах `New*`, но **активация обработки — только через явные `Start()` до `engine.Run`**,
    чтобы порядок был детерминирован и тестируем (V-13).
24a. **Обновить `cmd/strategy_comparison_tests/futures_simple/main.go`** под новую
    сигнатуру `universal_classic.NewFuturesUniversalClassic(bus, config, logger)` и
    `HandleCandle(..., position)` (этапы 4/5). Харнесс поднимается на bus: вместо мока
    `OrderPlacer` он подписывается на `strategy.signal` и рекордит интенты (open/close),
    по которым строит пары сделок в `buildTrades`. Это не только правка сигнатур, а замена
    механизма записи (placer→bus-сигналы). Файл компилируется и корректно работает.
    Это единственное отступление от «сквозной контекст вне скоупа».

**Данные и аудит (issue_5, уточнение A3)**
25. **Новая goose-миграция** `position_events` — неизменяемый журнал переходов позиции
    (audit-trail) в дополнение к `finam_positions`. `finam_positions` остаётся
    каноническим состоянием (источник истины).
25a. **Единый enum-статус позиции.** `FinamPosition` получает поле `status` со значениями
    `draft` / `pending` / `open` / `closed` / `failed` (решение: единый enum, состояния `pending`
    и `failed` — новые). Булев `is_open` **удаляется** — он полностью дублируется enum `status`:
    открытой считается **строго** `status = open` (ни `draft`, ни `pending` открытыми не являются).
    goose-миграция добавляет колонку `status`, мигрирует/удаляет `is_open` (колонка — `VARCHAR(20)`
    без CHECK, добавление значения `pending` отдельной миграции не требует). `position_events`
    логирует переходы `draft → open → closed`, `draft → failed` и `draft → pending`. Реализует
    двухфазное создание из 12c.

    **Семантика `pending`.** `pending` — позиция с **размещённой, но не исполненной** открывающей
    заявкой у брокера (`NEW`/`PARTIALLY_FILLED` на момент восстановления). Как и `draft`, не является
    открытой позицией (не источник истины по цене), НО несёт знание об **открытой неисполненной
    заявке**: возвращается из `PM.GetPosition` не-nil и блокирует новое открытие (стратегия не
    публикует `IntentOpen` при `position != nil`), чтобы робот не выставил вторую открывающую заявку
    по восстановленному символу (26g). В live-пути `pending` не производится (по 12d успех = заявка
    принята → `draft → open` сразу); `pending` возникает только при **восстановлении**: draft, у
    которого у брокера найдена активная неисполненная заявка (26a-v). Дальнейший исход `pending`
    (→ `open`/`failed`/`closed`) — по последующему reconcile (вне скоупа T-21) или вручную; стратегия
    по `pending` закрытие не инициирует (закрытие — только для `status = open`, треб. 26g).

    **Семантика `draft` (устраняет неоднозначность).** `draft` — это **не открытая позиция**:
    запись создана в `finam_positions`, но открывающая заявка ещё **не размещена/не исполнена**
    (PM создал draft до `Publish(execution.request)`, `open_order_id` отсутствует). Позиция
    становится открытой только по `ExecutionResult.success` → `MarkOpen` (`status = open`,
    `open_order_id` проставлен). Следствия:
    - **`opened_at` семантически = время фактического открытия**, поэтому на draft **не
      проставляется** и заполняется при переводе в `open` (`MarkOpen`) — решение [C]:
      колонка nullable, проставляется на `open`;
    - `PM.GetPosition` (для `HandleCandle`) возвращает для draft **`nil`** (не-открытую), а не
      «пред-открытую» позицию — решение [E]: стратегия при in-flight-открытии видит отсутствие
      открытой позиции, а от повторного открытия защищают dedupe движка + in-flight гейт `pending`.

    **Решение [B] — история колонки `is_open`.** При удалении `is_open` существующий индекс
    `idx_finam_positions_robot_open (robot_id, is_open)` пересоздаётся на `(robot_id, status)`;
    `PositionStore.CountByIsOpen` (по булеву) заменяется запросом по `status = open`
    (`GetOpenPositionsByRobot`, п. 26); на `(robot_id, status)` для быстрого `Restore` —
    планируется частичный индекс по открытым (`status = 'open'`).
26. PositionManager пишет позиции (расширить `PositionStore` методами):
    - `CreatePosition(status=draft)`, **без `open_order_id`** — до `ExecutionRequest`;
    - `MarkOpen(id, openOrderID)` — по `ExecutionResult.success`: статус `open` + простановка
      `open_order_id` (+ связка `SetPositionID`);
    - `MarkFailed(id)` и снятие гейта — по `ExecutionResult.failure` → `status = failed`;
    - `ClosePosition(id, closeOrderID, ...)` → `status = closed` — по закрытию;
    - `GetOpenPositionsByRobot` — только `status = open` (восстановление);
    - `GetDraftPositionsByRobot` — для обработки draft на старте;
    - дополнительно логирует переходы в `position_events`;
    - **(решение [F]) все переходы статуса (`MarkOpen`, `MarkFailed`, `ClosePosition`, откат draft)
      выполняются транзакционным store-методом (unit-of-work): переход в `finam_positions` и запись
      соответствующего перехода в `position_events` — в одной `sql.Tx`, атомарно (AC-RACE.5);
      одиночные методы переписываются на транзакционные/`*Tx`-варианты.
26a. **Восстановление «зависших» draft-позиций — с учётом брокерского подтверждения (уточнено
    доработкой fixes-and-updates).** Стандартный `Restore` поднимает только открытые
    (`status = open`) позиции. Отдельно PM на старте (до `engine.Run`) обрабатывает оставшиеся
    `draft`-строки незавершённого запуска. Для каждой draft СНАЧАЛА проверяется **локальная
    заявка по позиции** (`finam_orders.position_id = draft.ID`), затем — брокерская сверка:
      (i)  проверка локальных заявок позиции (`OrderStore.GetOrdersByPositionID(position_id)`),
           корнер-кейс «заявка размещена и сохранена в БД, но `MarkOpen` не успел обновить
           `status`/`open_order_id`»: при совпадении направления (`FinamOrder.Side == position.Side`,
           т.е. это открывающая заявка) PM переводит `draft → open` (`MarkOpen(id, orderID,
           openedAt)`; `opened_at` — из `FinamOrder.TransactAt`, иначе `now`) и возвращает позицию
           открытой — без обращения к брокеру;
      (ii) если локальной открывающей заявки нет — вызывается `OrderPlacer.GetOrders(accountId)`
           (заявки счёта через OrderPlacer, см. 12g);
      (iii) для каждой заявки парсится `Comment` (формат `robotID:positionID:side`, см. 12g) и
           сопоставляется с draft по полному совпадению `robot_id` И `position_id`;
      (iv) найденная исполненная заявка (`OrderStatus = FILLED` для обычных, `EXECUTED` для
           SL/TP; по решению заказчика оба статуса **трактуются равнозначно** как «исполнено»,
           МИНОР-3 — при реализации условия пометить равнозначность комментарием в коде) → PM
           переводит `draft → open` (`MarkOpen(id, orderID, openedAt)`); `opened_at`
           берётся из брокерской метки заявки (`OrderState.TransactAt`/`AcceptAt` при наличии),
           иначе `time.Now()` — позиция реально открыта у брокера и откатываться не должна;
      (v)  найденная активная, но неисполненная заявка (`NEW`/`PARTIALLY_FILLED`) → draft
           переводится в **`pending`** (`MarkPending(id)`, см. 25a/26g) — статус «заявка размещена,
           но не исполнена»: знание об открытой неисполненной заявке, блокирующее новое открытие
           (стратегия не открывает новую, 26g); источник истины — брокер;
      (vi) найденная заявка в **терминальном неисполненном** статусе (`CANCELED`/`REJECTED`/
           `EXPIRED`/`FAILED`/`DENIED_BY_BROKER`/`REJECTED_BY_EXCHANGE`) → трактуется как «нет
           подтверждения» (не исполнена и уже не исполнится) → откат `draft → failed
           (restart_aborted)`;
      (vii) подтверждающей заявки нет (нет локальных заявок совпадающего направления, нет
           брокерских заявок или нет совпадения по comment) → откат `draft → failed
           (restart_aborted)`.
    Сбой `GetOrders` на старте — **критическая ошибка восстановления**: без ответа брокера нельзя
    достоверно классифицировать draft (неизвестно, размещена/исполнена заявка или нет), поэтому PM
    вызывает `SetFatalHandler([CRITICAL ...])` и робот останавливается (AC-ERR.3) — торговля не
    начинается с неопределённым состоянием draft; fail-safe откат неприменим (откатить без проверки
    брокера — потерять реально открытую позицию). Перевод в `open` возможен только по подтверждённому
    брокерскому ордеру; полный брокерский reconcile по-прежнему вне скоупа (см. треб. 11, AC-EDGE.7);
    здесь — узкий случай именно наших заявок с comment.

**Требования к истории изменений позиции (issue_5)**
26b. **Неизменяемый журнал позиционных событий `position_events`** — полная история переходов
    жизненного цикла позиции (audit-trail), дополняющая каноническое состояние `finam_positions`.
    Каждая запись неизменяема (append-only, без UPDATE/DELETE).
26c. **Каждая запись `position_events` содержит**: `position_id`, `robot_id`, `run_id`, `symbol`,
    переход `from_status → to_status` (`draft→open`, `open→closed`, `draft→failed`),
    временную метку события, и (при наличии) `request_id`/`order_id` для трассируемости
    (решает дефект «нет истории изменений позиций» — issue_5).
26d. **Писатель — PositionManager**: PM логирует запись в `position_events` при каждом переходе
    состояния (draft-создание, `MarkOpen`, `MarkFailed`, `ClosePosition`), атомарно с самим
    переходом в `finam_positions` (в одной транзакции/логической связке).
26e. **История читабельна**: `position_events` позволяет восстановить последовательность
    изменений по `position_id`/`robot_id`/`symbol` (запросы только на чтение); используется
    для аудита и отладки, не является источником истины позиции (источник истины — `finam_positions`).
26f. **Начальное состояние**: запись в `position_events` заводится и для позиции, восстановленной
    из `finam_positions` на старте (логируется факт восстановления), сохраняя полноту истории.

26g. **`pending` как persistent in-flight open (защита от двойного открытия).** Статус `pending`
    (см. 25a) создаётся PM при восстановлении для draft с активной неисполненной открывающей заявкой
    (`MarkPending(id)`, транзакционно с аудитом `draft → pending`). Следствия:
    - `PM.GetPosition(symbol)` для `pending` возвращает **не-nil** позицию (в отличие от `nil` для
      `draft`, решение [E]) — стратегия видит «есть открытая неисполненная заявка» и **не публикует
      `IntentOpen`** (`position != nil` в `HandleCandle`), тем самым не открывает новую позицию по
      восстановленному символу (закрывает двойное открытие на старте);
    - стратегия инициирует **закрытие только для `status = open`**: ветка `IntentClose` в
      `HandleCandle` выполняется при `position != nil && position.Status == open` (уточнение
      треб. 14/15); по `pending` (и по `draft`) закрытие не генерируется — нет фактического
      исполнения;
    - PM дополнительно отклоняет `IntentClose` без открытой позиции (reason `no_position`) — как и
      сейчас (`onCloseSignal`), что страхует от закрытия по `pending`.

**Удаление**
27. Удалить `internal/trading_robot(→trading_system)/engine/sink.go`, `restore.go`,
    `events.go` (логика перенесена в PositionManager).
28. Удалить/переписать связанные тесты и моки: `engine/sinktest/`,
    `restore_open_positions_test.go`, `engine/mock/position_event_emitter_mock.go`,
    `engine_test.go` (эмиттер → Bus), `universal_classic_events_test.go`,
    `universal_classic_restore_test.go`; `order_management/mock/order_placer_mock.go`
    перенести под `executor`.

**Логирование (контракт R5 из t-20, усиливается)**
29a. **Единый логгер для всех компонентов робота**: движок, стратегия (`universal_classic`),
    PositionManager, Executor, шина (`events`), эскалация — пишут через общий `*zap.Logger`
    (JSON, stdout+файл, ротация per-robot) из `helper.NewRobotLogger`/`DefaultLogConfig`;
    stdlib `log.Printf` из стратегии/движка удаляется. Логгер создаётся один раз в
    `cmd/trading_robot/main.go` и передаётся в конструкторы **всех** компонентов:
    `events.NewInMemoryBus(logger)`, `position.NewManager(..., logger)`,
    `executor.NewExecutor(..., logger)`, `universal_classic.NewFuturesUniversalClassic(bus, config, logger)`,
    `engine.New(..., pm, logger)`.
29b. **Поддержка смысла текущих логов**: логи ТС/стратегии (окна SMA, koef, пропуск открытия,
    open/close заявка) и движка (запуск, остановка, историческая свеча, ошибка обработки свечи,
    dedupe-пропуск) переносятся в zap 1-в-1 по смыслу, без потери информации.
29c. **Обязательные поля-контекст**: `robot_id`, `run_id`, `request_id`, `symbol`, `side`,
    `order_id`, `position_id`, `from_status`/`to_status` — где уместно; сквозная трассировка
    сигнал→исполнение по `request_id` (A1).
29d. **Новые логи позиции**: создание (`CreatePosition`: position_id, symbol, side, status=`draft`)
    и обновление/переход (`draft→open`, `open→closed`, `draft→failed` с `from_status→to_status`
    и `order_id`).
29e. **Новые логи заявок**: создание заявки Executor'ом (`PlaceOrder`: order_id, symbol, side,
    size) и результат исполнения (`ExecutionResult`: success, order_id, filled_quantity;
    при failure — причина).
29f. **Новые логи потока/шины**: публикация `StrategySignal` (intent, side, request_id),
    приём сигнала PM, отклонение сигнала (reason: `in_flight`/`duplicate_open`/`no_position`),
    публикация/приём `ExecutionRequest`, эскалация (`CRITICAL`/порог с маркером `critical`).
    Также логируются **дубли и идемпотентность**: игнор `ExecutionResult` с неизвестным
    `RequestID` (AC-RACE.2) и дедуп повторного `ExecutionRequest` (AC-RACE.1/AC-EDGE.10) —
    `warn` с `request_id`, чтобы молчаливые отбраковки были диагностируемыми.
29g. **Уровни**: info — сигналы/ордера/позиции/жизненный цикл/восстановление; warn — транзитные
    сбои, повторные/отклонённые сигналы, дубли, partial fill и сбой персиста ордера; debug —
    dedupe-пропуск, историческая свеча, публикация/приём на шине и латентность обработки; error —
    сбои операций; критическая эскалация сохраняет `zap.Bool("critical", true)` (перенос
    sink-логики, AC-ERR.3).
29h. **Без секретов**: токены/ключи в логи не попадают (правило микросервисов); ошибки и
    метаданные — без раскрытия чувствительных данных.
29i. **Инвентарь логов** (анализ обязательных добавлений/переносов):

    | Компонент | Событие | Поля | Уровень |
    |---|---|---|---|
    | стратегия | окна SMA/koef, пропуск открытия | symbol, side, time | info |
    | стратегия | публикация `StrategySignal` open/close | request_id, intent, symbol, side, size, price, confidence, reason, time | info |
    | движок | запуск/остановка, канал цен закрыт, история, прерывание обработки | symbol | info |
    | движок | историческая свеча | symbol, time, brokerTime | debug |
    | движок | dedupe-пропуск повторной свечи минуты | symbol, minute | debug |
    | движок | ошибка обработки свечи | symbol, err | error |
    | движок | пороговая эскалация стратегии (AC-ERR.2) | critical, err, symbol | error/critical |
    | PM | восстановление на старте (AC-HAPPY.1) | robot_id, symbol, count, duration_ms | info |
    | PM | обработка «зависших» draft на старте (AC-EDGE.6) | position_id, symbol, decision | warn |
    | PM | создание позиции (draft) | position_id, symbol, side, request_id | info |
    | PM | переход позиции | position_id, from_status→to_status, order_id | info |
    | PM | отклонённый сигнал | symbol, reason, request_id | warn |
    | PM | игнор `ExecutionResult` с неизвестным request_id (AC-RACE.2) | request_id, symbol | warn |
    | PM/Executor | эскалация | critical, err | error/critical |
    | Executor | создание заявки | order_id, symbol, side, size | info |
    | Executor | результат исполнения | request_id, order_id, success, filled_quantity | info/warn |
    | Executor | partial/нулевой fill без подтверждения (AC-EDGE.9) | order_id, filled_quantity, side, size | warn |
    | Executor | сбой персиста ордера `CreateOrder` (AC-ERR.7, критично → стоп) | order_id, symbol, err | error/critical |
    | Executor | дедуп повторного `ExecutionRequest` (AC-RACE.1/AC-EDGE.10) | request_id, symbol | warn |
    | шина | публикация/приём события | topic | debug |
    | шина | событие обработано — латентность по топику (29j) | topic, duration_ms | debug |

    > `request_id` на шине не логируется — базовый `Event` не несёт этого поля; сквозной
    > `request_id` логируется на конкретных издателях/подписчиках (стратегия, PM, Executor).
    > Dedupe-пропуск и историческая свеча — на `debug` (не `info`): при нескольких fill-свечах
    > в минуту уровень `info` заливает лог.
29j. **Латентность обработки событий по топикам**: шина логирует задержку обработки события
    (время между публикацией и завершением обработки подписчиком/подписчиками) в разрезе
    каждого топика — поля `topic`, `duration_ms` — на уровне `debug`. Служит для диагностики
    узких мест обработки в текущей (синхронной) доставке; при переводе на асинхронную
    доставку (V-21) — визуализацией и через метрику `event_bus_latency`, отложенную как задел (см. 30).

**Метрики**
30. Метрики: `signals_published_total`, `signals_rejected_total`,
    `execution_requests_total`, `execution_success_total`, `execution_failure_total`,
    `position_restore_duration` (histogram), `order_place_duration` (histogram — латентность
    запросов к брокеру, см. V-22).
    Метрика `event_bus_latency` **откладывается как задел под асинхронную доставку (V-23)**:
    на синхронной шине (V-21) она ≈ 0 и не информативна, поэтому в текущем рефакторинге не
    регистрируется; держится в инвентаре как намеренный future-задел — она станет актуальной
    после перевода шины на асинхронную доставку (TODO в `bus.go`). Сейчас латентность
    обработки по топикам логируется в логах (29j).
    Все перечисленные метрики — **новая поверхность** в `internal/monitoring/metrics.go`
    (сейчас их нет в коде), определить регистрацию/сбор заново.

**Тесты**
31. Юнит: events (80%), position (85%), executor (80%), universal_classic (75%), engine
    (70%). Интеграционные: e2e путь `Signal(Open)→PM→Executor→OrderPlacer→ExecutionResult→PM`
    (включая персистентность ордера в `finam_orders` + связку order↔position через
    Executor), закрытие (`Signal(Close)→PM→Executor`), восстановление без повторного OPEN,
    эскалация (N сбоев / критическая ошибка → errCh), graceful shutdown (с дрейном
    Executor/PM). Гонки: `go test -race` по `position`/`executor`/`events` при конкурентной
    доставке `StrategySignal`/`ExecutionResult` (AC-RACE.3); включает проверку самодедлока PM
    на синхронной шине (V-20) — тест полного торгового пути не должен зависнуть/упасть с `-race`.

    **Механика блокировок PM (V-20, снять до написания кода).** In-memory `sync.Mutex` закрывает
    только изменяемую память PM (`pending`, открытые позиции) и никогда не удерживается поверх
    медленных вызовов (`PlaceOrder`, SQL, `Publish` с синхронной доставкой) — иначе синхронная
    цепочка `Publish(ExecutionRequest)` → `PlaceOrder` → `Publish(ExecutionResult)` →
    `onExecutionResult` выполняется в одной горутине движка и повторный `Lock()` на не-reentrant
    мьютексе даёт самодедлок, а также блокирует конкурентные обращения на время
    `OrderPlaceTimeout`. Обязательный порядок:
      - `onStrategySignal`: (1) короткий `Lock` — проверить гейты (in_flight / duplicate_open /
        no_position) и поставить `pending[symbol] = RequestID`, `Unlock` **до** любых публикаций
        и сети; (2) вне лока `CreatePosition(status=draft)` (SQL, медленный); (3) короткий `Lock`
        на случай прихода `ExecutionResult` в окне, `Unlock`; (4) вне лока
        `Publish(ExecutionRequest)`.
      - `onExecutionResult` — **отдельная** короткая критическая секция (свой `Lock`/`Unlock`
        вокруг сверки `RequestID` с `pending`, `MarkOpen`/снятия `pending`); повторный `Lock()`
        безопасен, т.к. предыдущий уже отпущен.
      - `GetPosition` (в `HandleCandle`, AC-RACE.4) — короткая секция чтения; никогда не
        блокируется на сети/БД.
    Установка `pending` обязана произойти **до** `Publish(ExecutionRequest)` (под тем коротким
    локом), чтобы конкурентный второй сигнал той же минуты увидел гейт и не ушёл вторым
    ордером.

**Открытые вопросы (все сняты на этапе проектирования — см. под-пункты и треб. 25a/26/26a)**
32. Парковавшиеся вопросы A–F, 26a и их решения (историческая сводка; решения зафиксированы в
    соответствующих требованиях):
    - **[A] Источник `exchange` для PositionManager** — **решено**: берётся из конфигурации робота
      `robot.Exchange` и передаётся в конструктор `NewManager(bus, store, robotID, runID, exchange, logger)`
      (см. proposal §6/snippet); при пустом значении — дефолт `"finam"`. Используется и для
      draft-позиции, и для заполнения `ExecutionRequest`.
    - **[B] Миграция при удалении `is_open`** — **решено (см. 25a)**: индекс
      `idx_finam_positions_robot_open (robot_id, is_open)` пересоздаётся на `(robot_id, status)`
      (частичный по открытым); `CountByIsOpen` заменяется `GetOpenPositionsByRobot` по `status = open`.
    - **[C] `opened_at` при draft** — **решено (см. 25a)**: draft — не открытая позиция,
      `opened_at` семантически = время открытия → на draft не проставляется (nullable),
      заполняется при `MarkOpen` (перевод в `open`).
    - **[D] Простановка `open_order_id`** — **решено (см. 10/12c)**: запись `pending[symbol]`
      хранит связку `requestID`+`positionID`; корреляция по `RequestID` (A1) → `MarkOpen(positionID, OrderID)`
      проставляет `finam_positions.open_order_id`.
    - **[E] Семантика `PM.GetPosition` для in-flight** — **решено (см. 25a)**: draft — это
      не открытая позиция, поэтому `PM.GetPosition` возвращает для draft **`nil`** (не-открытую),
      а не «пред-открытую»; от повторного открытия защищают dedupe движка + in-flight гейт
      `pending` (неявное допущение снято).
    - **[F] Транзакционность перехода + аудита** — **решено (см. 26)**: все переходы статуса
      делаются транзакционным store-методом (unit-of-work) — переход в `finam_positions` + запись
      `position_events` в одной `sql.Tx`, атомарно (AC-RACE.5).

**Критерии успеха**
33. Все существующие контракты сохранены (статусы R1–R6, AC-*).
34. Стратегия не зависит от `OrderPlacer`; закрытие работает через
    `StrategySignal.Intent = IntentClose` (gap_1).
35. PositionManager — единственный источник истины; после рестарта нет повторного
    открытия (gap_2).
36. Эскалация AC-ERR работает для стратегии, позиций и исполнения (gap_3).
37. Все удалённые файлы и связанные тесты/моки удалены (i3).
38. Робот в `internal/trading_robot`; бэктесты/статистика не затронуты.
39. Юнит/интеграционные тесты проходят. Метрики-критерии (V-22):
    - накладные шины-и-PM (без брокера): p95 latency < 1ms;
    - компания **весь торговый путь целиком** (`HandleCandle → Signal → PM → Executor →
      OrderPlacer → Result → PM → возврат`), включая брокерский вызов;
    - **отдельно** латентность запросов к брокеру (`PlaceOrder`) через `order_place_duration`;
    `OrderPlaceTimeout` = **5s** (текущее в коде 10s — при реализации привести к 5s).
    Порог 50ms не предъявляется как SLO ко всему пути (брокер ≫ 50ms); вместо него — измерение
    пути целиком + отдельно брокера.

**Поставка**
40. Поэтапные отдельные «зелёные» PR (этапы 0–8 по §9 proposal), а не big-bang одним
    коммитом; каждый этап откатываем.

## Область изменений

- Домены этого сервиса:
  - store (позиции `finam_positions`: enum `status` draft/open/closed/failed + миграция колонки,
    удаление `is_open`, расширение `PositionStore` методами двухфазного создания; новая
    таблица аудита `position_events` — неизменяемая история изменений позиции + миграция;
    ордера `finam_orders` — остаются, теперь пишет Executor)
  - engine (рефакторинг потока данных)
  - strategy / universal_classic (сигналы через Bus)
  - order_management (OrderPlacer, consumer — executor)
  - события/шина (новый домен `internal/events`)
  - cmd/trading_robot (интеграция)
  - cmd/strategy_comparison_tests/futures_simple (обновление под новую сигнатуру)
  - мониторинг (новые метрики)
- Зависимости от других сервисов (для информации, не реализовывать):
  - Finam GRPC Trade API (ордера, сторона/сделки, asset service)
  - только этот микросервис; прочие соседние точки входа (`cmd/app/trading_system`,
    `cmd/simpletrend`) не затрагиваются.
