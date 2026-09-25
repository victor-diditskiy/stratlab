# stage_changelog — t-21. robot-refactoring

Статус по этапам флоу разработки (`.claude/promts/task_flow.md`).

- [x] Шаг 1. Определён текущий этап реализации
- [x] Шаг 2.1. Формирование документации: 00-proposal-to-requirements
- [x] Шаг 2.2. Формирование документации: 01-requirements-to-acceptance-criteria
- [x] Шаг 2.3. Формирование документации: 02-architect-constraints
- [x] Шаг 3. Верификация: 03-verification (см. `verification.md`)
- [x] Шаг 4. Построение плана: 04-task-list (см. `plan.yaml`)
- [ ] Шаг 5. Реализация: 05-task-execution (фаза 0 выполнена — ждёт подтверждения, см. `checkpoint_phase-0.yaml`)
- [ ] Шаг 6. Доработки: 06-fixes-and-updates

## Заметки

- Задача выбрана: **t-21. robot-refactoring** (ветка `release/robot-refactoring`).
- Пока нет `requirements`, `acceptance criteria`, `architect constraints` — начинаем с Шага 2.

### Повторная сверка требований с кодом (2026-08-28)
Найдено и учтено в `requirements.md`:
- **Ордера**: удаление `sink.go` теряло персистентность `finam_orders`+связку order↔position → владелец записи ордеров — **Executor** (12a).
- **Blast radius**: `cmd/strategy_comparison_tests/futures_simple/main.go` использует
  `engine.New`/`universal_classic` → включён в скоуп обновления (24a); уточнено в разд. 2.
- **Stale в proposal**: «упростить EngineConfig» — типа `EngineConfig` в коде нет (в требования не внесено).
- **Семантика ExecutionResult** = «ордер размещён», не гарантия fill (12b).
- **Маппинг `position.Side`→`v1.Side`** для закрытия в стратегии (14).
- **Метрики §8** — новая поверхность в `internal/monitoring/metrics.go` (30).
- Проверено (без противоречий): символ `rc.Symbol`==`CRU6@RTSX`, только `universal_classic`
  реализует `engine.Strategy`, флаги save_deals/save_execution не активны.

### Третий проход (сверка сигнатур, 2026-08-28)
- **robotID/runID/exchange** решено переносить **в событие `ExecutionRequest`** (а не в
  конструкторы): Executor остаётся `NewExecutor(bus, orderPlacer, logger)` и читает атрибуты
  из события; PM заполняет их при публикации (12a).
- **Связка order↔position** — владелец PM (создаёт позицию по `ExecutionResult`, затем
  `SetPositionID`); Executor создаёт строку ордера без `position_id` (12b/12c).
- **Переносимые файлы**: к engine/strategies/order_management добавлены `robot_service.go`,
  `run_manager.go`, `robot_config.go`, `helper`; обновляются импорты в `di/container.go` (треб. 1).
- **Остаточный риск gap_2** (краш между PlaceOrder и персистом) зафиксирован как известное
  ограничение, не регресс.
- Проверено: price provider не зависит от engine (интерфейс `RealtimePriceSubscriber.SendPrice`).

### Правка: двухфазное создание позиции + единый enum status (2026-08-28)
По указанию пользователя изменён владелец/момент создания позиции и модель состояния:
- **Единый enum `status`: draft / open / closed / failed** (open вместо persisted, failed —
  новый при сбое); `is_open` **удаляется**. Миграция колонки (25a).
- PM создаёт позицию в `finam_positions` **до** `ExecutionRequest` в `status = draft`
  **без `open_order_id`**, по `ExecutionResult.success` переводит в `status = open` и
  проставляет `open_order_id` (`MarkOpen(id, openOrderID)`) + связка `SetPositionID`;
  при `ExecutionResult.failure` — снятие гейта + `status = failed` (12c).
- `PositionStore` расширяется методами: `CreatePosition(status=draft)`, `MarkOpen`,
  `MarkFailed`, `GetDraftPositionsByRobot`, `GetOpenPositionsByRobot` по `status=open` (26).
- «Зависшие» draft-строки обрабатываются Restore'ом на старте (26a).
- Остаточное окно краша сужается (обновлён блок qoute при треб. 11).

### Открытые вопросы — решить на этапе проектирования (2026-08-28)
Решением пользователя A–D паркуются до фазы design (критичных для скоупа нет, но снять их нужно до кода):
- **A.** Источник `exchange` для PositionManager (конструктор `robot.Exchange` или дефолт `"finam"`); нужен и для draft-позиции, и для заполнения `ExecutionRequest`.
- **B.** Миграция: удаление `is_open` ломает `idx_finam_positions_robot_status` (robot_id, is_open) и `CountByIsOpen` — дроп/пересоздание индекса на (robot_id, status), замена/удаление `CountByIsOpen`.
- **C.** `opened_at` при draft (NOT NULL DEFAULT NOW(); времени открытия до размещения нет) — NOW() на draft или ослабить NOT NULL и проставлять на `open`.
- **D.** Корреляция: `ExecutionRequest`/`ExecutionResult` несут `RequestID` + `OrderID`, чтобы PM однозначно сопоставлял результат с draft-строкой (не только по символу).

### Явные требования на историю изменений позиции (issue_5, 2026-08-28)
Добавлены требования **26b–26f**: неизменяемый журнал `position_events` (append-only),
состав записи (position_id/robot_id/run_id/symbol, переход from_status→to_status, ts,
request_id/order_id), писатель — PM (атомарно с переходом), читабельность история
(запросы на чтение по position_id/robot_id/symbol), начальное состояние для
восстановленных позиций. Источник истины — `finam_positions`; `position_events` — audit-trail.

### Проход «противоречия/недостатки» (2026-08-28)
- Устранено противоречие: паркинг [D] дублировал уточнение A1 — [D] переформулирован (только
  перенос `OrderID` в `MarkOpen`; корреляция по `RequestID` — в A1).
- 12c уточнён: двухфазное стадирование (draft→open) — только open-путь; закрытие обновляет
  существующую open-позицию через `ClosePosition` (→closed).
- Добавлены open-вопросы **[E]** семантика `PM.GetPosition` для in-flight и **[F]**
  транзакционность перехода + аудита (unit-of-work) для 26d.
- **Defect-нумерации исправлен (V-11, 2026-08-30):** требования перенумерованы последовательно
  1–40 без дублей («3», «15», «27», «28» и др.), включая под-пункты (12a–12e, 24a, 25a, 26a–26f,
  29a–29j) и все внешние ссылки (proposal, acceptance, constraints, verification).

### Доработка acceptance_criteria.md (по t-20, 2026-08-28)
- Добавлена вводная секция: t-20 AC (R1–R6) остаются базовой системой; t-21 AC — дельты
  рефакторинга; внешние ссылки помечаются `t-20:AC-...` (устранены коллизии с локальной нумерацией).
- Добавлены: AC-HAPPY.10 (event bus publish/subscribe, неподписанные топики no-op),
  AC-HAPPY.11 (полный e2e торговый путь).
- Добавлены edge: AC-EDGE.9 (частичное заполнение/отменённый ордер, semantics 12d),
  AC-EDGE.10 (повторная доставка ExecutionResult, идемпотентность), AC-EDGE.11
  (открыл-закрыл-снова открыл — отдельные записи).
- Добавлен AC-ERR.7 (некритичность сбоя персиста ордера Executor'ом, пороговая эскалация).

### Проход «гонки/консистентность» (2026-08-28)
Добавлен раздел «Гонки и консистентность» + edge-кейсы:
- AC-RACE.1 Executor: один ExecutionRequest (по RequestID) = один ордер у брокера (нет двойного исполнения —
  гейт PM не защищает сторону Executor).
- AC-RACE.2 Игнор ExecutionResult для неизвестного RequestID (гейт/позиция не ломаются).
- AC-RACE.3 Нет data races при конкурентной доставке Signal/Result (go test -race).
- AC-RACE.4 Консистентный снапшот `PM.GetPosition` (нет полуобновлённых полей; уточняет [E]).
- AC-RACE.5 Транзакционность перехода + аудит (состояние и position_events не расходятся; уточняет [F]).
- AC-RACE.6 Graceful shutdown дрейнает Executor/PM (нет висящих горутин/in-flight).
- AC-EDGE.12 Закрывающая сторона = обратная открывающей (по position.Side).
- AC-EDGE.13 Потеря сделки при in-flight на следующей минуте (допустима, backstop).

### Блок «Логирование» (по указанию пользователя, 2026-08-28)
Доработана постановка: перевод ВСЕХ компонентов робота (существующих/обновляемых/новых) на zap JSON
(stdout+файл, ротация); поддержка смысла текущих логов ТС/движка без потери; новые логи позиции
(создание+переход), заявок (создание+исполнение) и потока/шины (сигнал→исполнение, dedupe, эскалация);
поля robot_id/run_id/request_id/symbol/side/order_id/position_id/from_status→to_status; маркер
`critical`; без секретов.
- requirements.md: добавлены 29a–29j (включая таблицу-инвентарь логов; 29j — латентность по топикам).
- acceptance_criteria.md: AC-HAPPY.12–15 (JSON логи, позиция, заявки, трассировка request_id),
  AC-EDGE.14 (без секретов), AC-ERR.8 (критический маркер).
- constraints.md: блок «Логирование» (ОБЯЗАН/НЕ ДОЛЖЕН).

### Решения по верификации (2026-08-29)
- **AC-HAPPY.16 добавлен**: dedupe-пропуск и «историческая свеча» логируются на `debug` (не `info`),
  чтобы поток fill-свечей не заливал лог.
- **issue_4 (одна стратегия) зафиксирован как вне скоупа T-21** (отдельная задача — реестр
  стратегий по `strategy_type`): proposal §2.1/§12, requirements «Резюме», constraints «НЕ ДОЛЖЕН».

### Фиксация механики V-20 (самодедлок PM, 2026-08-30)
По уточнению пользователя: синхронная шина + in-flight-гейт могут дать самодедлок, если
`onStrategySignal` держит не-reentrant `m.mu` поверх `Publish(ExecutionRequest)` →
`PlaceOrder` → `Publish(ExecutionResult)` → `onExecutionResult` (повторный `Lock()`).
- Зафиксировано в **треб. 31**: мьютекс закрывает только память PM; `pending` ставится под
  коротким `Lock` **до** какого-либо `Publish`/сети; `CreatePosition(draft)` (SQL), `PlaceOrder`
  и `Publish` — вне лока (несколько коротких секций); `onExecutionResult` и `GetPosition` —
  отдельные короткие критические секции (AC-RACE.4, AC-RACE.3 — race/дедлок-тест).
- `verification.md`: V-20 отмечен ✅ (механика зафиксирована; реализация — этап кода),
  вынесен из «Критически (остаётся открытым)» в «Выполнено», убран из списка нерешённых в выводах.

### Фиксация V-21 (синхронность доставки шины, 2026-08-30)
По указанию пользователя синхронность доставки шины зафиксирована **явно** + добавлена
необходимость пометить решение о переводе на асинхронную работу как tech debt:
- **requirements 4**: синхронная доставка намеренна (детерминизм, композиционная развязка);
  асинхронный перевод — вне скоупа T-21, TODO-комментарий в `bus.go`
  (`// TODO(robot-refactoring): async delivery — out of scope T-21`).
- **constraints** «Компоненты»: ОБЯЗАН синхронная (та же горутина) детерминированная доставка.
- **proposal 3.3** (комментарий в интерфейсе `Bus`) и **§12** (строка сводки решений).
- **verification.md**: V-21 отмечен ✅, добавлен в «Выполнено» и таблицу статусов.
- TODO-комментарий о переходе на асинхронность размещается непосредственно в коде `bus.go`
  при реализации (требование фиксации tech debt, не только в доке).

### V-20: явные критерии + описание решения в архитектуре (2026-08-30)
По указанию пользователя для V-20 добавлены явные критерии и архитектурное описание решения:
- **proposal §4.2**: псевдокод `onStrategySignal` переписан — лок закрывает только гейты+`pending`,
  `Unlock` до публикаций/сети, внешние шаги (risk, `CreatePosition(draft)`, `Publish`) вне лока,
  `onExecutionResult` — отдельная короткая секция; добавлен подраздел **«Решение V-20: механика
  блокировок PositionManager (самодедлок)»** с пошаговым порядком (1–6) и инвариантом «`pending`
  до `Publish`».
- **acceptance_criteria.md**: добавлены **AC-RACE.7** (нет самодедлока на синхронной шине,
  race/дедлок-тест, V-21) и **AC-RACE.8** (lock только на памяти, `PlaceOrder`/SQL/`Publish` вне
  лока, `GetPosition` не блокируется; конкретизация AC-RACE.3/4, механика V-20).
- **verification.md**: V-20 («механика блокировок в архитектуре») и V-30 (AC на самодедлок/лок)
  отмечены ✅, добавлены в «Выполнено» и таблицу статусов.

### V-20→constraints, V-22/V-23/V-24/V-25 (2026-08-30)
По указанию пользователя:
- **V-20 в constraints.md**: добавлен bullet «ОБЯЗАН (V-20, механика блокировок)» — mutex только
  на памяти, `pending` до `Publish`, сеть/SQL вне лока, кор. секции `onExecutionResult`/`GetPosition`.
- **V-22**: `OrderPlaceTimeout` = **5s** (в коде 10s → привести); латентность меряет **весь путь
  целиком** + **отдельно** запросы к брокеру (`order_place_duration`); накладные шины-и-PM p95 < 1ms.
  Зафиксировано в requirements 30/39, proposal §8/§12, constraints «Производительность», verification.
- **V-23 (пересмотрено)**: `event_bus_latency` НЕ удаляется — остаётся **задел под асинхронную
  доставку** (V-21): не регистрируется сейчас, будущая метрика после async (TODO в `bus.go`).
  Обновлены треб. 30, proposal §8/§12, constraints, verification.
- **V-24**: подтверждено — проблемы нет (эскалация 4.3 корректна, без изменений).
- **V-25**: разъяснена суть проблемы (миграции спроектированы, но блокированы [B] — индекс
  `(robot_id,is_open)`→`(robot_id,status)` + `CountByIsOpen`; [C] — `opened_at` при draft); открыто —
  снять до миграции вместе с V-12.

### Снятие [B]/[C]/[E]; семантика draft; роли PM/Executor (2026-08-30)
По указанию пользователя:
- **`is_open` удаляется** (валидировано): вводится enum `status` (draft/open/closed/failed),
  открытой считается строго `status = open` — булев `is_open` избыточен. **Решение [B]** снято:
  индекс `idx_finam_positions_robot_open (robot_id, is_open)` пересоздаётся на `(robot_id, status)`
  (частичный по открытым), `CountByIsOpen` заменяется `GetOpenPositionsByRobot` по `status = open`.
- **Семантика draft уточнена**: draft — **не открытая позиция**, это запись в `finam_positions`,
  по которой открывающая заявка ещё **не размещена/не исполнена** (создаётся PM до
  `Publish(execution.request)`, без `open_order_id`). **Решение [C]**: `opened_at` семантически =
  время открытия → проставляется на `open` (nullable), не на draft. **Решение [E]**: `PM.GetPosition`
  для draft возвращает `nil` (не-открытую); защита от повторного открытия — dedupe движка + гейт `pending`.
- **Роли PM/Executor разведены явно** (constraints «Компоненты», треб. 12c, AC-HAPPY.2): PM —
  единственный владелец позиций (создаёт draft, переводит status по `ExecutionResult`, но НЕ
  размещает ордер через `OrderPlacer`); Executor — единственный исполнитель заявок и владелец
  записи ордера в `finam_orders` (без `position_id`), позицию не создаёт и статус не меняет.
- Зафиксировано в требования 25a, constraints «Persist и данные»/«Компоненты», acceptance AC-HAPPY.2;
  verification: V-25 → [B]/[C]/[E] решены, остаются [F]/[26a].

### Фиксация V-13 (порядок инициализации, 2026-08-30)
По указанию пользователя зафиксирован порядок запуска с явной активацией подписок:
- **requirements 24**: пошаговая последовательность — подписки PM (`strategy.signal`,
  `execution.result`) и Executor (`execution.request`) регистрируются в конструкторах `New*`;
  активация обработки — через явные `pm.Start()`/`ex.Start()` **до** `engine.Run` (первый
  `StrategySignal` не теряется; AC-HAPPY.10, AC-RACE.6); `Stop()` — в graceful shutdown (дрейн
  in-flight). Один шаг = один пронумерованный пункт последовательности.
- **proposal §6**: в перечень шагов добавлен шаг «Активация подписок `pm.Start()`, `ex.Start()` до
  `engine.Run`» + комментарий V-13; фрагмент `main.go` дополнен вызовами `pm.Start()`/`ex.Start()`
  перед `eng.Run`.
- **verification.md**: V-13 отмечен ✅ (порядок зафиксирован), добавлен в «Выполнено» и таблицу
  статусов (дубль строки убран), убран из «Критически открыто»/«Средние»/вывода.

### Снятие открытых вопросов A/D/F/26a (2026-08-30)
По указанию пользователя сняты оставшиеся парковавшиеся вопросы этапа проектирования:
- **[A] Источник `exchange`** — решено: из конфигурации `robot.Exchange`, передаётся в
  `NewManager(bus, store, robotID, runID, exchange, logger)`; пустое → fallback `"finam"`.
  Используется для draft-позиции и заполнения `ExecutionRequest` (proposal §6/snippet уже согласован).
- **[D] Простановка `open_order_id`** — решено (треб. 10/12c): запись `pending[symbol]` хранит
  связку `requestID`+`positionID`; корреляция по `RequestID` (A1) → `MarkOpen(positionID, OrderID)`.
- **[F] Транзакционность перехода + аудита** — решено (треб. 26): транзакционный store-метод
  (unit-of-work) — переход в `finam_positions` + запись `position_events` в одной `sql.Tx` (AC-RACE.5).
- **[26a] Правило reconcile «зависших» draft** — решено (треб. 26a): без полного брокерского reconcile
  (вне скоупа) PM откатывает draft на старте — `draft→failed`, причина `restart_aborted` (атомарно с
  `position_events`); повторное открытие по следующему сигналу корректно.
- verification.md: V-12/V-25 → «все вопросы [A]–[F] и 26a сняты», V-12 отмечен ✅, критичных открытых
  пунктов не осталось.

### Фаза 0: перенос пакета в internal/trading_robot (2026-08-31)
Выполнена фаза 0 (задачи 0.1 + 0.2 плана) механическим `git mv` без изменения логики
(треб. 1–3, 38; AC-EDGE.7). Подробности и верификация — `checkpoint_phase-0.yaml`.

- Перенесены в `internal/trading_robot`: `engine`, `order_management`,
  `strategies/futures/universal_classic`, `helper`, а также корневые `robot_config.go`,
  `robot_service.go`, `run_manager.go` и их тесты `robot_config_test.go`, `robot_lifecycle_test.go`.
- Корневые файлы сменили `package trading_system` → `package trading_robot`; `FuturesSimpleConfig`
  остаётся в `internal/trading_system` и квалифицируется через `trading_system.` (механическое
  следствие разъединения пакетов).
- Обновлены импорты потребителей: `cmd/trading_robot/main.go`, `internal/di/container.go`,
  `internal/di/factory.go`, `cmd/strategy_comparison_tests/futures_simple/main.go`,
  `internal/trading_system/strategies/filtered_trend_v1/{strategy.go,strategy_test.go}`
  (research-стратегия импортирует `order_management`), `cmd/trading_robot_deprecated/main.go`,
  `internal/trading_robot/engine/{mock,sinktest}`.
- Исследовательский стек (`backtests`, `statistic`, `deals`, `report`, `momentum`,
  `strategies/filtered_trend_v1`, `indicators`) и прочие `cmd/*` не затронуты логически (только
  механическая правка импорта `order_management` в `filtered_trend_v1`, необходимость переноса).
- Сборка: `go build ./internal/trading_robot/... ./internal/di/... ./cmd/trading_robot/...` — зелёная;
  `go vet` роботных пакетов — чисто; `gofmt` — чисто.
- Pre-existing (НЕ вызваны фазой 0): репозиторий на этой ветке и до переноса не собирается
  целиком (`go build ./...`) из-за WIP/исследовательских ошибок: `backtests/fund/index_outsiders`,
  `cmd/app/trading_system/fund_index`, `cmd/app/feature_importance/wlattner`,
  `internal/trengin/filtered_trend_v1`, `cmd/trading_robot_deprecated`. Тесты `filtered_trend_v1`
  (calculateMA panic) и `TestUniversalClassic_ThreeConsecutiveDeals` падают и до переноса
  (мой дифф — только импорты+gofmt, поведение идентично).

### Фаза 1: инфраструктура Event Bus (internal/events, 2026-08-31)
Выполнена фаза 1 (задачи 1.1–1.3 плана): новый домен `internal/events` — синхронная
in-memory шина и типы событий (треб. 4–7, 29a/29i/29j; AC-HAPPY.10, AC-RACE.3).
Подробности и верификация — `checkpoint_phase-1.yaml`.

- `internal/events/types.go`: базовый `Event{Topic(), Timestamp()}` + `EventBase` (носитель
  времени), топики strategy.signal/execution.request/execution.result/position.updated;
  `StrategySignal{Intent, ..., RequestID uuid}` (A1), `ExecutionRequest{RobotID,RunID,Exchange,...}`
  (12a), `ExecutionResult` (12d/12e), `PositionEvent` (position.updated — подписчиков нет, A2).
- `internal/events/bus.go`: `NewInMemoryBus(logger)`, `Publish`/`Subscribe`/`Unsubscribe`,
  синхронная детерминированная доставка (та же горутина, V-21), no-op неподписанных топиков,
  `TODO async delivery — out of scope T-21`, debug-логи публикации и латентности по топикам
  (29i/29j), auto-stamp времени.
- `internal/events/bus_test.go`: доставка/no-op/множество подписчиков/Unsubscribe/ошибка/
  синхронность/авто-stamp/резолв Topic/валидация + race-тест на конкурентную доставку.
- Верификация: `go test -race -cover ./internal/events/...` — ok, покрытие **100%** (цель 80%);
  `go build` — зелёная; `gofmt` — чисто.
- Потребители (PM/Executor/стратегия) появляются в phase-3/4/5; на этом этапе пакет самодостаточен.

### Фаза 2: данные и аудит (enum-status позиции + position_events, 2026-08-31)
Выполнена фаза 2 (задачи 2.1–2.6 плана): двухфазная позиция (draft→open/closed/failed) и
неизменяемый журнал переходов (треб. 25/25a/26/26b–26f, A3, [B]–[F]; AC-HAPPY.2/4/9,
AC-RACE.5, AC-EDGE.10, AC-ERR.1; V-22 треб. 39). Подробности — `checkpoint_phase-2.yaml`.

- `migrations/20260831000001_add_position_status.sql`: `status` (draft/open/closed/failed)
  вместо `is_open`; миграция `is_open→status`; `opened_at` nullable (проставляется на open, [C]);
  индекс `(robot_id, is_open)` → `(robot_id, status)` частичный по открытым ([B]); `is_open` удалён.
- `migrations/20260831000002_create_position_events.sql`: append-only журнал переходов
  (position_id/robot_id/run_id/symbol, from→to status, ts, request_id/order_id) без UPDATE/DELETE;
  индексы по position_id/robot_id/symbol для чтения истории (26e).
- `internal/store/finam_position.go`: `IsOpen bool` → `Status string` + константы
  PositionStatusDraft/Open/Closed/Failed; добавлен `PositionEvent`.
- `internal/store/position_store.go`: `CreatePosition` (в т.ч. draft без open_order_id),
  `MarkOpen(id, openOrderID, openedAt)` (+opened_at), `MarkFailed(id)`, `ClosePosition(...)→closed`,
  `GetOpenPositionsByRobot` (status=open), `GetDraftPositionsByRobot`, `CountByStatus`; общий helper
  `transition` → `inTx` — переход и `insertEvent` (audit) в одной `sql.Tx` (решение [F], AC-RACE.5);
  сентинелы `ErrPositionNotFound`, `ErrPositionInvalidTransition`; идемпотентность переходов (AC-EDGE.10).
- `internal/config/timeout.go`: `OrderPlaceTimeout` 10s → **5s** (V-22, треб. 39); graceful shutdown — 5s.
- Обновлены потребители `Status`-модели: `engine/sink.go` (Status вместо IsOpen),
  `monitoring/metrics.go` (`CountByStatus` вместо `CountByIsOpen`), тесты
  `metrics_test.go`, `sinktest/robot_event_sink_test.go`, `restore_open_positions_test.go`.
- Интеграционные тесты store: `robot_infra_store_test.go` переведён на Status-модель +
  добавлены двухфазный переход с чтением аудита, идемпотентность/недопустимые переходы,
  draft→failed (AC-RACE.5/AC-EDGE.10/AC-ERR.1). Скипаются без `TEST_DATABASE_URL`.
- Сборка: `go build ./internal/store/... ./internal/trading_robot/... ./internal/monitoring/...
  ./internal/events/... ./internal/di/... ./cmd/trading_robot/...` — зелёная; `go vet` роботных и
  store-пакетов — чисто; `gofmt` — чисто; `go test -short` затронутых пакетов — ok.
- Pre-existing (НЕ вызваны фазой 2): `TestUniversalClassic_SkipDealWhenKoefBetweenThresholds` и
  `TestUniversalClassic_ThreeConsecutiveDeals` падают (стратегические тесты на мок-ордерах;
  стратегические файлы — перемещённый фаза-0 контент без content-правок); vot-замечание
  `report.go 'avg_loss_bars'`.

### Фаза 3: PositionManager — единственный источник истины позиции (2026-08-31)
Выполнена фаза 3 (задачи 3.1–3.7 плана): новый самодостаточный пакет
`internal/trading_robot/position` — PM владеет жизненным циклом позиции в памяти и БД
(треб. 8–11, 12c/26a, 21–23, 31; решения A1/[D]/[E]/[F]; AC-HAPPY.1/2, AC-EDGE.1/2/3/4/6,
AC-RACE.2/4/7/8, AC-ERR.1/3/4/8). Подробности — `checkpoint_phase-3.yaml`.

- `internal/trading_robot/position/manager.go`: `NewManager(bus, positions, robotID, runID,
  exchange, logger)` (без orderStore — решение [G], см. запись ниже) — подписки на strategy.signal/
  execution.result; pending-гейт `pending[symbol]` (связка requestID+positionID, [D]) ставится до
  Publish и снимается по ExecutionResult; двухфазное создание (draft→MarkOpen/open_order_id по
  success; MarkFailed по failure; close через ClosePosition без draft, 12c; связывание заявки с
  позицией (position_id) — при CreateOrder в Executor'е из ExecutionRequest.PositionID, пост-хок
  SetPositionID в PM отсутствует [G]); `Restore(ctx, symbol)` (поднятие open + откат draft→failed
  restart_aborted, правило 26a, 26f); `GetPosition(symbol)` (снапшот памяти, nil для draft, [E]);
  `SetFatalHandler` с escalate critical/порог(3)/fatalOnce (AC-ERR.3/4/8); механика V-20 (mutex только
  на памяти, SQL/Publish вне лока) в комментариях пакета.
- **Коррекция фазы 1:** `internal/events/types.go` — в `ExecutionRequest` добавлен `RequestID`
  (uuid.UUID). Необходимо по треб. 12e/AC-RACE.1 (Executor дедуплицирует по RequestID и эхом
  возвращает в ExecutionResult); PM заполняет его из StrategySignal.
- `internal/trading_robot/position/manager_test.go`: fakePositions/fakeOrders, симулятор Executor
  (execSim) на шине; кейсы открытия/закрытия, отклонений (in_flight/duplicate_open/no_position),
  failure→failed, close-failure сохраняет open, Start/Stop-гейт (V-13), Restore+откат draft,
  эскалация (critical/порог), неизвестный RequestID (AC-RACE.2), неизвестный Intent, no-op
  не-событий, ошибка Restore, SetMetricsRecorder, конкурентный полный путь (AC-RACE.7).
- Верификация: `go test -race ./internal/trading_robot/position/...` — ok, **покрытие 85.6%**
  (цель 85%, треб. 31), без дедлока; `go build`/`go vet`/`gofmt` — чисто; events — 100%.
- PM самодостаточен: потребители (движок/Executor/стратегия) появляются в phase-4/5/8; на этом
  этапе от phase-3 не требуется правки смежных файлов (кроме коррекции events, см. выше).
  Провязка SetFatalHandler→errChan и pm.Start() в запуске — этап интеграции.

### Решение по этапу исполнения: обязательный PositionID заявки (2026-08-31, посл. в фазе 3)
По прямому решению пользователя (переопределяет предыдущий выбор «отложить до удаления sink»)
введён обязательный `PositionID` заявки сразу, с намеренным разрывом обратной совместимости
легаси-синка. Корректировка «Связывание order↔position выполняет ТОЛЬКО PM» из phase-3 отменена:
связывание — при `CreateOrder` в Executor'е (solution [G], треб. 12f). Изменения:

- `internal/store/finam_order.go`: `FinamOrder.PositionID` из `*string` → `string` (обязательное).
- `migrations/20260831000003_make_finam_orders_position_id_mandatory.sql` (новая): снятие FK
  `finam_orders_position_id_fkey`, `position_id UUID→VARCHAR(100)`, backfill `''` вместо NULL,
  `SET NOT NULL`. Down — возврат FK с `USING (NULLIF(position_id,'')::uuid)`.
- `internal/events/types.go` (`ExecutionRequest`): добавлено обязательное поле `PositionID`
  (открывающая — `draft.ID`, закрывающая — `openPos.ID`); PM больше не хранит orderStore.
- `internal/trading_robot/position/manager.go`: убраны `orderStore`/`orders`/все вызовы
  `SetPositionID` (applyOpenResult/applyCloseResult); `PositionID` уходит в `ExecutionRequest`;
  контракт: Executor проставляет `position_id` при `CreateOrder`.
- `internal/trading_robot/engine/sink.go` (легаси, до удаления по треб. 27): `OnOrderPlaced`
  передаёт `position_id = ''` (order-first: на создании открывающего ордера позиции ещё нет),
  связь проставляется пост-хок через `SetPositionID`; удалён блок `resolveOpenPosition`-связывания
  при создании ордера. `SetPositionID` в store сохранён — используется только синком.
- `internal/trading_robot/engine/sinktest/robot_event_sink_test.go`: assertions под обязательный
  `PositionID` (NotEmpty вместо NotNil, без разыменования).
- Документация (треб. 12b/12c + новая 12f, constraints, AC-HAPPY.3/4/11, plan phase-1/3/4,
  checkpoint_phase-3) приведена к новому решению [G].
- Верификация: `go test -race ./internal/trading_robot/position/...` — ok, покрытие **85.4%**;
  `go test -short ./internal/...` (store/engine/sinktest) — ok; `go vet`/`gofmt` — чисто.
  Применение миграции к `TEST_DATABASE_URL` — на интеграционном прогоне (здесь env не задан).

### Фаза 4: Executor — единственный исполнитель заявок (2026-08-31)
Выполнена фаза 4 (задачи 4.1–4.5 плана): новый самодостаточный пакет
`internal/trading_robot/executor` — Executor владеет исполнением заявок: подписка на
`execution.request`, размещение через `OrderPlacer`, персист заявки в `finam_orders` с
обязательным `position_id`, публикация `ExecutionResult` (треб. 12/12a–12f, 21–23, 31;
решение [G]; AC-HAPPY.3, AC-EDGE.5/9/10, AC-RACE.1/3/7, AC-ERR.1/4/7/8). Подробности —
`checkpoint_phase-4.yaml`.

- `internal/trading_robot/executor/executor.go`: `NewExecutor(bus, orderPlacer, orders, logger)` \
  (подписка на execution.request в конструкторе, активация через `Start()`/`Stop()`, V-13);
  `onExecutionRequest` — (1) короткий Lock: дедуп по `RequestID` + started-гейт, (2) вне лока
  `PlaceOrder` (OrderPlaceTimeout), (3) вне лока персист заявки, (4) публикация `ExecutionResult`;
  идемпотентность по `RequestID` (AC-RACE.1/12e, seen-набор под mutex, mark до PlaceOrder);
  персист ордера c ОБЯЗАТЕЛЬНЫМ `position_id` из `ExecutionRequest.PositionID` (12b/12f, связывание
  order↔position — при CreateOrder, без пост-хок SetPositionID [G]); сбой `CreateOrder` НЕ критичен
  (AC-ERR.7: пороговая эскалация defaultFatalThreshold=3, результат всё равно success), `fatalOnce`;
  только некритичная ветка (критична позиция в PM, AC-ERR.3), маркер critical сохранён (AC-ERR.8);
  `metricsRecorder` (ExecutionRequested/Succeeded/Failed) с no-op дефолтом (провязка — phase-7);
  механика V-20 в комментариях пакета.
- **Отклонение сигнатуры (этап исполнения T-21):** треб. 12a/24 фиксировали
  `NewExecutor(bus, orderPlacer, logger)`, но персист ордера (12b) на стороне Executor без
  инъекции персистентности заявок невозможен — конструктор расширен до
  `NewExecutor(bus, orderPlacer, orders, logger)` (узкая `orderStore: CreateOrder`), единый DI с
  `position.NewManager`. Требования 12a/24 и plan task-4.1 обновлены.
- `internal/trading_robot/executor/executor_test.go`: fakePlacer/fakeOrders + результат-коллектор
  на шине; кейсы Start-гейт (V-13), happy-path персиста (12b/12f/AC-HAPPY.3), сбой размещения
  (AC-ERR.1), дедуп (AC-RACE.1), некритичность сбоя персиста + пороговая эскалация (AC-ERR.4/7),
  конкурентная доставка (AC-RACE.3/7), SELL/ExecId-фолбэк, TransactAt, Stop, nil-guard метрик.
- Верификация: `go test -race ./internal/trading_robot/executor/...` — ok, **покрытие 90.3%**
  (цель 80%, треб. 31), без гонок; `go build`/`go vet`/`gofmt` по trading_robot — чисто;
  short-тесты events/position/engine/store/sinktest — ok (не регрессированы). `go build ./...`
  имеет pre-existing поломки в WIP-пакетах (wlattner/fund_index/trading_robot_deprecated/trengin/
  backtests/fund) — не из этой фазы.
- Executor самодостаточен: потребители (движок WireFatal/ex, di, cmd/trading_robot main) — этап
  интеграции (phase-5/8, треб. 24); на этом этапе смежные пакеты не затронуты.

### Решение по этапу исполнения: сбой персиста ордера — КРИТИЧЕН (2026-08-31, посл. в фазе 4)
По прямому указанию пользователя изменена семантика AC-ERR.7 с «некритичности» на «критичность»
сбоя персиста ордера Executor'ом (решение [H]). Ранее: `CreateOrder` после размещения — некритичен
(пороговая эскалация, результат всё равно success, позиция переходила в open). Теперь:

- **Исполнение:** `success` публикуется ТОЛЬКО если заявка сохранена в `finam_orders`. При сбое
  `CreateOrder` после `PlaceOrder` Executor немедленно вызывает `onFatal` (CRITICAL + fatalOnce,
  стоп робота), НЕ публикует success и публикует failure-результат (PM → `draft→failed`, pending
  снимается, нет «зависшего» in-flight). Пороговая машинерия Executor (`defaultFatalThreshold`,
  `consecutiveF`, `escalate(critical,..)`) удалена — порог остаётся только у PM (AC-ERR.4).
- **Обоснование:** размещённый у брокера ордер без строки в `finam_orders` — рассинхронизация,
  при которой продолжение торговли недопустимо; робот hard-stops для ручной сверки.
- **Тесты:** `TestExecutor_CreateOrderFailureNonCritical`/`EscalatesAfterThreshold` заменены на
  `TestExecutor_CreateOrderFailureCritical` и `TestExecutor_FatalOnceNotReactivated`;
  покрытие executor 91.0% (цель 80%).
- **Документация:** requirements 12b + таблица логов, constraints (логирование critical),
  AC-ERR.4/7, plan task-4.4/4.5 + checkpoint-критерии, checkpoint_phase-4 — синхронизированы.

### Фаза 5: стратегия FuturesUniversalClassic через Bus (2026-08-31)
Выполнена фаза 5 (задачи 5.1–5.5 плана): стратегия переведена на слабо-связанную публикацию
единого события через шину, позицию больше не владеет и не хранит (gap_1, треб. 13–16, 24a;
решение [H]; AC-HAPPY.3, AC-EDGE.8/12, AC-RACE.7). Подробности — `checkpoint_phase-5.yaml`.

- `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go`: конструктор
  `NewFuturesUniversalClassic(bus bus, config, logger)` — узкая `bus{Publish}` (треб. 13/24a, V-17),
  OrderPlacer/engine/asset-зависимости удалены. `HandleCandle(ctx, history, latestCandle, position)`
  получает позицию извне (треб. 14, gap_1) и НЕ хранит её; публикует `StrategySignal{Intent, Side,
  Size, RequestID}` (A1, треб. 6/14/16): открытие при `position==nil` и koef за порогом, закрытие при
  `position!=nil` стороной, обратной `position.Side` (треб. 15, AC-EDGE.12); окна SMA/koef с
  nil-гвардами и сбросом после отыгрыша. Логи через zap (треб. 29a/29b).
- `universal_classic_test.go` / `universal_classic_events_test.go`: `recordingBus` фейк шины вместо
  OrderPlacer-мока; окна winStart=600/winEnd=630/winOpen=660/winClose=720, пороги Long=0.5/Short=-0.5;
  кейсы пропуска свечей, koef между порогами, полный день, закрытие SELL/неизвестной стороны,
  повторное открытие при открытой позиции. Удалён `universal_classic_restore_test.go` (concern
  покрыт параметром position, кейс NoReopenWhenPositionOpen).
- `cmd/strategy_comparison_tests/futures_simple/main.go` (треб. 24a): вместо движка/OrderPlacer-мока
  `runBacktest` строит `events.NewInMemoryBus`, подписывает `signalRecorder` на strategy.signal,
  дёргает `HandleCandle` и ведёт синтетическую позицию (IntentOpen→open, IntentClose→nil);
  `buildTrades`/`compareDealsToTrades`/`writeTrades`/`dealsEqual` без изменений.
  `main_test.go`: удалены тесты удалённых харнесс-компонентов (TestCandlesProvider_*,
  TestRecordingOrderPlacer_RecordsOrder), оставлены чистые функции (buildTrades/dealsEqual/
  compareDealsToTrades), добавлен TestSignalRecorder_RecordsSignalFromBus.
- Верификация: `go test -cover ./internal/trading_robot/strategies/futures/universal_classic/...` —
  ok, **покрытие 87.5%** (цель 75%, треб. 31); `go test -count=1 ./cmd/strategy_comparison_tests/
  futures_simple/...` — ok; `go build`/`go vet`/`gofmt` по strategies/trading_robot/events/store —
  чисто; `go test -race ./internal/trading_robot/...` — без гонок (AC-RACE.7); short-тесты
  events/position/engine/store/sinktest — не регрессированы. `go build ./...` имеет pre-existing
  поломки в WIP-пакетах — не из этой фазы.
- Стратегия самодостаточна через HandleCandle; движок и диалоговые потребители
  (engine.Strategy/New, cmd/trading_robot main, futuresSimpleTS) — этап интеграции (phase-6/7,
  треб. 24). cmd/trading_robot/main.go намеренно сломан до phase-7.

### Фаза 6: упрощение Engine (WireFatal, pm, dedupe) (2026-08-31)
Выполнена фаза 6 (задачи 6.1–6.5 плана): движок переведён на целевую архитектуру — позиция и
исполнение вне его компетенции, эскалация PM/Executor в errChan, dedupe решений 1/мин
(треб. 17–20, 21; V-10; AC-HAPPY.6/16, AC-EDGE.4, AC-ERR.2/5). Подробности — `checkpoint_phase-6.yaml`.

- `internal/trading_robot/engine/engine.go`: `New(assetService, latestCandlesProvider, strategy,
  positionManager, logger)` (V-10, треб. 17/18); узкие `positionManager{GetPosition}` /
  `fatalHandlerSetter{SetFatalHandler}` (V-17); `WireFatal(ex)` (треб. 18); эскалация PM из
  конструктора (AC-ERR.5). В `run()`: dedupe-минута (handle one decision/min, debug-пропуск,
  треб. 19/AC-HAPPY.6/16), исторические свечи (Before brokerTime) исключены на debug,
  `position := e.positions.GetPosition(symbol)` → в `HandleCandle` (треб. 18, AC-EDGE.4),
  пороговая эскалация стратегии с CRITICAL-логом (AC-ERR.2/треб. 20), stdlib `log` удалён
  (29a/29b), лог через zap.
- `internal/trading_robot/engine/strategy.go`: `HandleCandle(ctx, history, latestCandle, position)`
  — целевая четырёхаргументная сигнатура (gap_1, треб. 14/18).
- **Удалено (треб. 17):** `sink.go`, `restore.go`, `events.go` (PositionEventEmitter +
  OrderPlaced/PositionOpened/PositionClosedEvent), `mock/position_event_emitter_mock.go`,
  `sinktest/robot_event_sink_test.go`, `restore_open_positions_test.go`, `SetRobotEventSink`,
  `RestoreOpenPositions`, `defaultSinkErrorThreshold`.
- `internal/trading_robot/engine/engine_test.go`: переписан под новую сигнатуру без эмиттера —
  `fakeStrategy` (4-арг + захват позиции), `fakePosManager` (GetPosition+SetFatalHandler+trigger),
  `fakeFatalSetter` (аналог Executor); кейсы New/PM-эскалация из конструктора/WireFatal/dedupe
  1/мин/позиция из PM/пороговая эскалация+сброс/historical/out-of-order/context cancel/SendPrice
  edge/getHistory.
- Верификация: `go test -race ./internal/trading_robot/engine/...` — ok, **покрытие 95.1%**
  (цель 70%, треб. 31), без гонок; `go build`/`go vet`/`gofmt` по engine/trading_robot/events/store —
  чисто; position/executor/universal_classic/futures_simple — не регрессированы; events/store
  short — ok. `cmd/trading_robot/main.go` стоит на удалённых символах — намеренно сломан до
  интеграции phase-7 (треб. 24). `go build ./...` — pre-existing поломки в WIP-пакетах, не из фазы.

### Фаза 7: интеграция cmd/trading_robot/main.go (2026-09-01)
Выполнены задачи 7.1–7.3 плана: живой робот переведён на целевую архитектуру — полная
последовательность запуска (треб. 24, V-13), graceful shutdown с дрейном PM/Executor, статусы
R1–R6 сохранены. Задача 7.4 (e2e с реальной БД) гейтится на `TEST_DATABASE_URL`. Подробности —
`checkpoint_phase-7.yaml`.

- `cmd/trading_robot/main.go` — переписан: `bus := events.NewInMemoryBus(logger)` →
  `pm := position.NewManager(bus, c.Store().Positions, robot.ID, run.ID, robot.Exchange, logger)`
  → `pm.Restore(rc.Symbol)` (восстановление open + откат draft, AC-EDGE.4/6) →
  `ex := executor.NewExecutor(bus, orderPlacer, c.Store().Orders, logger)` (персист критичен,
  AC-ERR.7) → `strategy := universal_classic.NewFuturesUniversalClassic(bus, rc.Config, logger)`
  → `eng := engine.New(assetSvc, candles, strategy, pm, logger)` + `eng.WireFatal(ex)` (AC-ERR.5) →
  **`pm.Start(); ex.Start()` ДО `eng.Run`** (V-13, треб. 24 п.7) → провайдер цен → `/metrics`
  (R6) → shutdown-цикл с барьером drained-errCh и `pm.Stop()/ex.Stop()` перед финализацией
  статусов stopped (AC-RACE.6). `sink`/`SetRobotEventSink`/`RestoreOpenPositions` исключены.
- **Верификация:** `go build ./cmd/trading_robot/...` — компилируется (закрыт разрыв, введённый
  на phase-5/6); `go vet`/`gofmt` — чисто; короткие и race-тесты trading_robot/events/store/
  engine/strategies — зелёные, не регрессированы. `go build ./...` падает только в pre-existing
  WIP-пакетах (wlattner/fund_index/trading_robot_deprecated/trengin/backtests/fund) — не из фазы.
- **Отложено (7.4):** e2e полного пути (Signal→PM→Executor→OrderPlacer→Result→PM c персистом и
  связкой order↔position, закрытие, восстановление без повторного OPEN, эскалация, partial fill,
  AC-EDGE.9/13) требует реальной PostgreSQL и гейта `TEST_DATABASE_URL`, который в этой сессии не
  задан (как и в phase-3). Прогон — отдельно с заданным env; компонентные unit/race-тесты
  (PM/Executor/Engine/events/store) покрывают логику полного пути.

### Фаза 8: удаление sink/restore/events и устаревших тестов/моков (2026-09-01)
Задачи 8.1/8.2 плана уже выполнены на фазе 6 (task-6.1) и фазе 5 — удаление не потребовало новых
правок движка; задача 8.3 разрешена осознанным отклонением. Подробности — `checkpoint_phase-8.yaml`.

- **8.1 (done, на phase-6/task-6.1):** `engine/sink.go`, `restore.go`, `events.go`,
  `SetRobotEventSink`, `RestoreOpenPositions`, `PositionEventEmitter`/`RobotEventSink` удалены
  (треб. 17/27); остаточных ссылок в коде нет.
- **8.2 (done, на phase-5/6):** удалены `engine/sinktest/`, `engine/mock/position_event_emitter_mock.go`,
  `restore_open_positions_test.go` (6-я), `universal_classic_restore_test.go` (5-я); `engine_test.go`
  переписан на Bus/PM-сигнатуру (6-я); `universal_classic_events_test.go` переписан на bus-путь
  (5-я) — не устарел, оставлен валидным (треб. 28).
- **8.3 (deviation):** `order_management/mock/order_placer_mock.go` НЕ перенесён под executor — его
  реально потребляет отдельная подсистема `internal/trading_system/strategies/filtered_trend_v1`;
  перенос сломал бы её тесты (gomock-мок привязан к `order_management.OrderPlacer`, а не к узкому
  `executor.orderPlacer`). Executor тестируется узким `fakePlacer` (phase-4, V-17). Обоснование — в
  checkpoint/notes.
- **Верификация:** `go build ./internal/trading_robot/... ./internal/events/... ./internal/store/...`
  — зелёная; `go test -short ./internal/trading_robot/... ./internal/events/... ./internal/store/...`
  — ok; `go test -race engine/position/executor/strategies` — ok, без гонок; `go vet`/`gofmt` — чисто;
  `cmd/trading_robot` собран на целевой архитектуре. `go build ./...` падает только в pre-existing
  WIP-пакетах (wlattner/fund_index/trading_robot_deprecated/backtests/fund/trengin) — не из фазы.

### Фаза 9: метрики торгового пути, латентность и финальная верификация (2026-09-01)
Задачи 9.1–9.4 плана. Подробности — `checkpoint_phase-9.yaml`.

- **9.1 (done):** в `internal/monitoring/metrics.go` добавлен `TradingRecorder` + `NewTradingRecorder()`
  (единый `/metrics`, т.е. наряду с существующими gauges R6.3): `signals_published_total`,
  `signals_rejected_total{reason}`, `execution_requests_total`, `execution_success_total`,
  `execution_failure_total`, `position_restore_duration_seconds` (hist), `order_place_duration_seconds`
  (hist). Инкременты в PM (`SignalPublished/Rejected`, `PositionRestoreObserve` в `Restore`) и Executor
  (`ExecutionRequested/Succeeded/Failed`, `OrderPlaceObserve` у `PlaceOrder`). Провязка в
  `cmd/trading_robot/main.go` (`pm.SetMetricsRecorder(rec); ex.SetMetricsRecorder(rec)`). Юнит-тест
  `TestTradingRecorder_EmitsMetrics` (без БД) — счётчики попадают в `/metrics`.
- **9.2 (done):** латентность по топикам — debug-логи 29i/29j (`event publish`/`event processed` +
  `duration_ms`) в `bus.go` уже есть; метрика `event_bus_latency` НЕ регистрируется (V-23 future-задел,
  TODO-комментарий про async в bus.go).
- **9.3 (done):** `internal/trading_robot/bench/tradepath_bench_test.go` — bench-харнесс PM+Executor на
  синхронной шине с фейками store/placer. `BenchmarkFullTradingPath`: **p95 = 0.006 мс < 1 мс** (треб. 39);
  `BenchmarkTradingPathWithBroker` (~5 мс у placer): p95 = 9.4 мс — путь доминируется брокером.
  `OrderPlaceTimeout` подтверждён = 5 s (config/timeout.go).
- **9.4 (done):** починена недоделанная правка `cmd/strategy_comparison_tests/futures_simple/main.go`
  (обрывок zap-логирования → `zap.NewNop()`; файл в «Области изменений» T-21) — теперь собирается и
  тесты зелёные. Критерии успеха 33–40 верифицированы (чек-лист в checkpoint).
- **Верификация:** `go build`+`go test -race` области изменений T-21 (trading_robot/..., events,
  monitoring, store, cmd/trading_robot, futures_simple) — зелёные, без гонок; `go vet`/`gofmt` — чисто.
  `go build ./...` падает только в untracked-pre-existing WIP-пакетах (wlattner/fund_index/
  trading_robot_deprecated/backtests/fund/trengin) — вне области изменений T-21.
- **Открытый вопрос (не блокер 33–40):** `futures_simple` харнесс кормит multi-контрактный glued-поток
  в symbol-agnostic торговую стратегию → 0 сигналов (koef вне порогов). Решение по этому орфанину
  (per-contract feed vs. smoke-run) — на усмотрение владельца.

### Фаза 10: восстановление позиции через поиск заявки у брокера (comment) (2026-09-01)
Задачи 10.1–10.6 плана (доработка fixes-and-updates). Подробности — `checkpoint_phase-10.yaml`.

- **10.1 (done):** `OrderPlacer` расширен `PlaceOrderWithComment(ctx, side, symbol, size, comment)` и
  `GetOrders(ctx, accountId)` (сигнатура `PlaceOrder` не меняется); `executor` формирует comment
  `robotID:positionID:side` из `ExecutionRequest` (12g) и перешёл на `PlaceOrderWithComment`; mock
  регенерирован; `filtered_trend_v1` дополнен GetOrders-стабом (узкий скоуп-риппл). Порядок успеха
  `ac_order_id` фолбэк на `ExecId` при пустом `OrderId` (orderIDOf).
- **10.2 (done):** добавлен `PositionStatusPending = "pending"` (25a); `PositionStore.MarkPending(id,
  openOrderID)` — транзакционный draft→pending с аудитом (миграция не требуется: VARCHAR без CHECK);
  `positionStore`-интерфейс дополнен.
- **10.3 (done):** `PM.Restore` переписан на восстановление draft с **локальной заявки по позиции** и
  брокерским подтверждением. Добавлен `OrderStore.GetOrdersByPositionID(position_id)` (локальные
  заявки `finam_orders`). Для каждой draft СНАЧАЛА `tryRestoreFromLocalOrder` (26a-i, корнер-кейс
  «заявка размещена и сохранена в БД, но `MarkOpen` не успел обновить статус»: при совпадении
  направления → `MarkOpen` БЕЗ обращения к брокеру, AC-EDGE.21), затем — брокерская сверка:
  `GetOrders(account)` + разбор comment `robotID:positionID:side` (индекс byPos), классификация
  `classifyOrder` (FILLED/EXECUTED равнозначны «исполнено» — МИНОР-3; NEW/PARTIALLY_FILLED→pending;
  терминальные неисполненные→откат; нет заявки/чужой comment→откат; сбой GetOrders→критично, стоп).
  `restoreOpen`/`restorePending`/`restoreRollback`; `opened_at` из TransactAt→AcceptAt→now. `GetPosition`
  возвращает восстановленную pending-позицию (не-nil, 26g); `onOpenSignal` блокирует открытие по
  `pending` (reason `open_pending`).
- **10.4 (done):** `universal_classic` закрытие — только для `position.Status == open` (26g, треб. 14);
  по pending/draft закрытие не генерируется.
- **10.5 (done):** `main.go` передаёт адаптер `brokerOrderReader` над `OrderPlacer.GetOrders` (V-17) +
  accountID в `NewManager`; приводится `*orders.OrdersResponse → []position.BrokerOrder`.
- **10.6 (done):** тесты восстановления (FILLED→open с opened_at из метки / NEW→pending + гейт
  открытия / CANCELED→откат / нет заявки→откат / сбой GetOrders→стоп / чужой comment→откат /
  **Restore_LocalOrderToOpen** (draft + локальная заявка → open по локальной, AC-EDGE.21) /
  **Restore_LocalOrderWrongDirection** (заявка в другую сторону не подтверждение → откат)),
  стратегия NoCloseForPending/NoCloseForDraft, executor fakePlacer на `PlaceOrderWithComment`,
  bench обновлён под новую сигнатуру.
- **Верификация:** `go build`+`go test -race` области изменений T-21 (trading_robot/..., cmd/trading_robot)
  — зелёные, без гонок; `go vet`/`gofmt` — чисто. `go build ./...` падает только в untracked
  pre-existing WIP-пакетах (вне области изменений T-21). Интеграционные тесты store с
  `TEST_DATABASE_URL` пропускаются (env не задан) — как на прошлых фазах.
- **Замечание:** транзакционный `MarkPending` (draft→pending) покрыт юнит-тестом на уровне менеджера
  и по контракту `transition()` (как MarkFailed); интеграционный (с БД) — при наличии
  `TEST_DATABASE_URL`.
