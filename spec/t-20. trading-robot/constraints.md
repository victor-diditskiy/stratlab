# Ограничения: Инфраструктура вокруг торгового робота (t-20)

## Базис (из skills, не переопределяется)
- Паттерны → `.claude/skills/core/code-style.md`
- Структура → `.claude/skills/core/skeleton.md`
- Тесты → `.claude/skills/core/testing.md`
- Домен хранилища → `.claude/skills/domain/store.md`
- Домен движка/стратегий → `.claude/skills/trading_system_backtest.md`

## Специфика задачи

### Принципы
- Вся персистентность — на **реальном пути** (engine + order_management + finam client). `internal/finam/broker` и `internal/trengin` НЕ затрагиваются.
- Интерфейс `Strategy` и `engine.Engine` НЕ перепроектируются. Расширение — добавлением новых подключаемых钩уков/интерфейсов, а не изменением существующего контракта.
- Источник истины открытых позиций и конфига — БД (`finam_positions`, `robots.config`). Сверки с биржей НЕТ.
- Правило: не копировать спекулятивные структуры из `proposal.md` (RecoveryManager с десятками методов, ExchangeClient, FinamOrderWrapper-дубликаты, CustomDecimal) — строим по фактическому коду и требованиям.

### Структура (новые/изменяемые файлы)

**Создать (конфигурация):**
- ОБЯЗАН: `internal/trading_system/robot_config.go` — структура `RobotConfig`: robot-метаданные (name, strategy_type, symbol, exchange) на верхнем уровне + вложенный `Config *FuturesSimpleConfig` (yaml-тег `config`). → R1.6, R1.4, AC-HAPPY.1
- ОБЯЗАН: загрузчик `LoadRobotConfig(path) (*RobotConfig, error)` рядом с `config_loader.go`; при необходимости mapper RobotConfig↔JSON для `robots.config`. → R1.6, R1.7
- ОБЯЗАН: добавить `json`-теги в `FuturesSimpleConfig` (в дополнение к `yaml`) для JSONB round-trip. → R1.7, AC-HAPPY.1
- НЕ ДОЛЖЕН: выносить robot-метаданные в FuturesSimpleConfig (стратегический конфиг остаётся чистым) — смешение ролей, конфликт name/label.

**Создать (хранилище, internal/store):**
- Сущности (в `internal/store/`, по паттерну проекта): `Robot`, `RobotRun`, `FinamPosition`, `FinamOrder`. → R1–R3
- ОБЯЗАН: goose-миграции для таблиц `robots`, `robot_runs`, `finam_positions`, `finam_orders`, `strategy_snapshots` (последняя — схема, не заполняется). → R1–R3, R7, AC-HAPPY.1–11
- ОБЯЗАН: CHECK-констрейнты статусов: robots.status ∈ {stopped, running, error, pending_stop}; robot_runs.status ∈ {started, running, stopped, crashed, completed}. → R1, R2
- ОБЯЗАН: уникальный индекс `robots.name` (ключ саморегистрации/идемпотентности). → R1.4, AC-HAPPY.2, AC-ERR.2
- ОБЯЗАН: уникальный ключ для идемпотентности `finam_orders` по биржевому `order_id` (dedupe at-least-once). → AC-EDGE.5, AC-ERR.3
- НЕ ДОЛЖЕН: использовать `CustomDecimal`/XML-обёртки decimal из proposal — use `github.com/shopspring/decimal` напрямую (SQL-совместим). → P11
- НЕ ДОЛЖЕН: копировать CHECK-констрейнты `finam_orders` из proposal (`ORDER_TYPE_*`) — значения привести к фактическим сохраняемым enum-строкам из proto (`orders.Order`/`OrderState`). → P10

**Создать (рантайм робота):**
- ОБЯЗАН: репозиторий/сервис робота: find-or-create по `name` (саморегистрация), update status, update config. → R1, R4, AC-HAPPY.1–2, AC-ERR.1–2
- ОБЯЗАН: хуки/сабжект публикации событий (open/close position, order placed) из движка/стратегии → персистентность (мидлвара, без изменения Strategy). → R3, AC-HAPPY.7–9, AC-ERR.3
- ОБЯЗАН: менеджер запусков: создаёт `robot_runs`, закрывает «зависшие» running-запуски при старте (AC-EDGE.4), завершает при stop/crash. → R2, AC-HAPPY.4–6, AC-EDGE.4, AC-ERR.6
- ОБЯЗАН: восстановление открытых позиций из `finam_positions` при старте и передача их роботу (без повторного открытия). → R4, R7, AC-HAPPY.10–11, AC-HAPPY.14, AC-EDGE.1
- ОБЯЗАН: сверка и обновление `robots.config` при перезапуске (Comparison по конфигу; невалидный → не применять, робот в error). → R1.8, AC-HAPPY.15, AC-EDGE.8, AC-ERR.7

**Создать (логирование и мониторинг):**
- ОБЯЗАН: логгер с мультивыводом (stdout + файл) и ротацией (размер/бэкапы/возраст), JSON, per-robot путь: **`go.uber.org/zap`** (JSON-энкодер + `zapcore.NewMultiWriteSyncer` для stdout+файл) в связке с **`gopkg.in/natefinch/lumberjack.v2`** (ротация: MaxSize/MaxBackups/MaxAge/Compress); per-robot — отдельный lumberjack.Logger/zap-логгер на робота. → R5, AC-HAPPY.12
- ОБЯЗАН: Prometheus-клиент (`prometheus/client_golang` + `promhttp`), `/metrics`: статус-гейдж по роботам, счётчики запусков/ошибок, позиций, PnL. → R6, AC-HAPPY.13, AC-EDGE.7

### Компоненты (интерфейсы/структуры)
- ОБЯЗАН: `RobotConfig` (см. выше). → R1.6
- ОБЯЗАН: интерфейс сохранения событий (например `RobotEventSink`): `OnPositionOpened/OnPositionClosed/OnOrderPlaced` — вызывается движком, реализуется на store. → R3, AC-HAPPY.7–9
- ОБЯЗАН: репозиторий роботов `RobotRepository` (Create/GetByID/GetByName/Update/UpdateStatus/List/Delete). → R1, R4
- ОБЯЗАН: репозиторий запусков `RobotRunRepository`; позиций/ордеров `PositionRepository`/`OrderRepository`. → R2, R3
- НЕ ОБЯЗАН: интерфейсы `ExchangeClient`, `RecoveryManager` (по proposal) — их функциональность сводится к store-восстановлению и укладывается в сервис робота. → P2, P1

### Тестирование
- ОБЯЗАН: integration-тесты репозиториев/миграций против реальной БД (`TEST_DATABASE_URL`) — саморегистрация, идемпотентность name, запуски, позиции/ордера, restart. → AC-HAPPY.1–11, AC-EDGE.1–6, AC-ERR.1–6
- ОБЯЗАН: unit-тесты логики саморегистрации/восстановления/конфиг-сверки с замоками внешних зависимостей (gomock, как в engine_test). → AC-HAPPY.15, AC-EDGE.8, AC-ERR.7
- ОБЯЗАН: unit-тест применения ротации и мультивывода к логгеру. → AC-HAPPY.12
- ОБЯЗАН: integration HTTP-тест `/metrics`. → AC-HAPPY.13, AC-EDGE.7
- ОБЯЗАН: unit-тест mapper RobotConfig↔JSON↔FuturesSimpleConfig. → R1.6, R1.7

### Решения по итогам верификации (закрытые пункты)
- **Баланс/PnL/цена-закрытия/комиссия на реальном пути = NULL.** Синхронный `PlaceOrder` не даёт цены исполнения, комиссии и баланса (нет сверки с биржей, нет подписки на стрим сделок). Новый источник (`GetAccount`/`GetTrades`) в скоуп t-20 НЕ вводится. Поля остаются NULL и выставляются при наличии данных; это согласовано с AC-EDGE.2 и AC-HAPPY.5. Метрика PnL (R6.3) выставляется по данным БД при их наличии. → AC-HAPPY.8, R2.3, R6.3
- **AC-EDGE.3 трактуется как «статус и объём на момент размещения»** из `OrderState`. Подписка на стрим обновлений статуса ордеров в скоуп НЕ включается. → AC-EDGE.3
- **Восстановление позиции — инжекция через опциональный интерфейс.** Вводится новый опциональный интерфейс (например `RestorePosition(ctx, openSide, openOrder, openState) error` или сеттер восстановленного открытого состояния), который реализует `FuturesUniversalClassic`; движок при старте, обнаружив открытую позицию в `finam_positions`, вызывает его до начала торговли. Это заполняет приватное состояние стратегии (`f.state.openOrder`), так что условие повторного открытия (`openOrder == nil`) корректно срабатывает без перепроектирования `Strategy`. → R4.2, AC-HAPPY.10–11, AC-HAPPY.14
- **События позиции — опциональный хук в стратегии.** Добавляется опциональный интерфейс-хук событий (например `PositionEventEmitter`/`OnPositionOpened/OnPositionClosed/OnOrderPlaced`), реализуемый `FuturesUniversalClassic` и вызываемый стратегией в точках открытия/закрытия; движок перенаправляет события в `RobotEventSink` для персистентности. Критерий «открыто/закрыто» определяется стратегией по её фактическому состоянию позиции, а не эвристикой по стороне ордера. → R3.1, R3.5, AC-HAPPY.7–9
- **Новые внешние зависимости:** `gopkg.in/natefinch/lumberjack.v2`, `github.com/prometheus/client_golang`, `github.com/shopspring/decimal` — добавить в go.mod и регенерировать vendor (GOFLAGS=-mod=vendor). Отдельный шаг в плане. → R5, R6.2
- **Тестирование:** движок/логика робота — unit на gomock (как существующий `engine_test`); store — integration на реальной БД (`TEST_DATABASE_URL`). Расхождение со skills (testing.md/code-style.md) носит справочный характер и не меняет требований. → Типы тестов в AC

## Область изменений
**Создать:**
- `internal/trading_system/robot_config.go` (+ загрузчик), json-теги в `ts_config.go`
- `internal/store/`: Robot, RobotRun, FinamPosition, FinamOrder + репозитории
- goose-миграции (robots, robot_runs, finam_positions, finam_orders, strategy_snapshots)
- хуки событий позиций/ордеров в механике движка; менеджер запусков; восстановление позиций
- логгер с ротацией и мультивыводом; Prometheus `/metrics`
- обновить `config/robot/futures_universal_classic_v1.yaml` под формат RobotConfig

**Изменить:**
- `internal/trading_system/ts_config.go` (json-теги FuturesSimpleConfig)
- `internal/trading_system/engine/engine.go` и/или оркестратор (`cmd/trading_robot`) — подключение саморегистрации, запусков, событий, восстановления
- `cmd/trading_robot/main.go` — запуск робота через реестр/менеджер

**Не трогать:**
- `internal/finam/broker`, `internal/trengin` — вне скоупа
- интерфейсы `Strategy`, `engine.Engine` — не перепроектируем
- логика сигналов бектестов, deal-фабрики, gluer — не трогаем
