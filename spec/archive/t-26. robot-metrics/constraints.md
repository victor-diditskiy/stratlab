# Ограничения: наблюдаемость роботов — метрики и хелсчеки (t-26)

## Базис (из skills, не переопределяется)
- Паттерны/ошибки/интерфейсы → .claude/skills/core/code-style.md
- Структура пакетов → .claude/skills/core/skeleton.md
- Тесты (testify, интеграционные с БД, паттерн setupTestDB) → .claude/skills/core/testing.md
- async-модель робота → .claude/skills/domain/async-bus.md
- книга позиций/фасад → .claude/skills/domain/trading-position.md
- исполнитель заявок → .claude/skills/domain/trading-executor.md
- домен стратегии/движок → .claude/skills/domain/trading-strategy.md

## Gateway-условие
Эта задача — большой объём наблюдаемости. Прежде чем писать код, выполнить под-этапы **03 (verification)**
и **04 (task-list/план)**: splitting на независимые куски (M2 / control-plane / цены / паники / health /
config), которые можно сдавать отдельными фазами. Не реализовывать всё «одним заходом» без плана.

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `internal/monitoring/metrics.go` — M2-ренейм (`signals_*`/`execution_*`/`async_robot_*`/
  durations → `trading_*`, блок M requirements), новые коллекторы control-plane/health/`db_up`; → AC-HAPPY.1–3,10
- ОБЯЗАН: `internal/monitoring/health_registry.go` (НОВЫЙ) — `HealthRegistry` процесса: слои публикуют
  состояние, супервизор агрегирует per-робот `HealthRecord` и процессный aggregate; → AC-HAPPY.5,6,13, AC-ERR.4
- ОБЯЗАН: `internal/trading_robot/supervisor/supervisor.go` — контроль-плейн метрики
  (`trading_reconcile_*`, `trading_robot_active/desired_running`, `trading_robot_{start,stop,crash,
  restart,restart_backoff,c4_rejected}_*`), агрегация `trading_robot_up`/`trading_robot_ready`,
  чистка лейблов при удалении робота (J.30); → AC-HAPPY.3,12, AC-EDGE.4
- ОБЯЗАН: `internal/price/provider/realtime_provider.go` — `trading_price_stream_{lost,reconnected,
  reconnect_exhausted}_total` на хуках `onLost`/`reconnect`/`MaxAttempts` (без смены поведения); → AC-HAPPY.4
- ОБЯЗАН: `internal/trading_robot/engine/engine.go` — staleness по торговому календарю
  (`AssetsService/Schedule`, кэш, деградация к wall-clock), `trading_robot_price_staleness_seconds`,
  бутстрап-окно при `LastProcessedAt==zero`; → AC-HAPPY.8, AC-EDGE.2, AC-EDGE.3, AC-EDGE.6
- ОБЯЗАН: `internal/config/supervisor.go` (или новый `health.go`) + `internal/di/robot_process.go` —
  блок `health:` (`price_staleness_threshold`, `ready_fatal_window`, `schedule_cache_ttl`,
  `bootstrap_window`, `health_interval`), дефолты, парсинг YAML поверх `RobotProcessConfig`,
  валидация как у `supervisor`; → AC-HAPPY.9, AC-EDGE.5
- ОБЯЗАН: `cmd/trading_robot/main.go` — `startMetricsServer`: `/healthz`, `/readyz` (503 при деградации
  singleton'ов), `/health/robots` в **тот же mux**, что и `/metrics`; → AC-HAPPY.6,13, AC-ERR.4
- ОБЯЗАН (M2 call-site): `internal/trading_robot/position/facade.go`, `internal/trading_robot/executor/
  executor.go` — в `metricsRecorder` провазки `robotID` (`SignalPublished(robotID,symbol)`,
  `Execution*(robotID,symbol)`, `OrderPlaceObserve(robotID,…)`, `PositionRestoreObserve(robotID,…)`); → AC-HAPPY.1
- НЕ ДОЛЖЕН: менять метрики-искомые имена обратно; старые имена (`signals_*`, `execution_*`,
  `async_robot_*`, `trading_robot_runs_*`) НЕ эмиттятся → AC-HAPPY.2
- НЕ ДОЛЖЕН: менять поведение воркерной модели/книги/исполнителя — только провазки robotID и метрики
  (constraints T-22/T-23: сегмент не держит шину, Executor не подписчик) → не регрессия торгового пути
- НЕ ДОЛЖЕН: единый журнал/лейблы логов/матрицу уровней — это **в t-24** (вне scope t-26)

### Компоненты
- ОБЯЗАН: `TradingRecorder` — однократная регистрация в общий `reg` (`NewMetrics`/`NewTradingRecorder`),
  без дублей на старте; gauge'ы по удалённому роботу обнуляются (J.30); → AC-HAPPY.10, AC-HAPPY.16
- ОБЯЗАН: `HealthRegistry` — контракт `/health/robots` (JSON: `robot_id`, `phase`, `up`, `ready`,
  `lastProcessedAt`, `staleness_seconds`, backoff) и `/readyz` (критические singleton'ы);
  двухплоскостная модель `trading_robot_up`/`trading_robot_ready`; → req 15–17, AC-HAPPY.12,13
- ОБЯЗАН: счётчики паник — `trading_robot_panic_total{robot}` в точки recover движка/воркера,
  `trading_shared_panic_total{component}` в общем ядре (книга/async/executor/провайдер/supervisor-runSafe/
  main-last-resort); лог со стеком под `zap.Bool("panic", true)`; → AC-HAPPY.7, AC-ERR.4
- ОБЯЗАН: `trading_db_up`/`trading_collect_errors_total` в `Metrics.Collect` (различие «БД упала»
  vs «0 роботов»); → requirements I, AC-HAPPY.15

### Тестирование
- ОБЯЗАН: unit на M2-атрибуцию (call-site фасада/исполнителя отдают robotID лейблом); → AC-HAPPY.1,2
- ОБЯЗАН: unit на control-plane метрики супервизора (фейки deps) и HealthRegistry-агрегацию; → AC-HAPPY.3,5,12
- ОБЯЗАН: unit провайдера для `trading_price_stream_*` (фейковый реконнект/onLost); → AC-HAPPY.4
- ОБЯЗАН: unit staleness с фейковым `ScheduleProvider` и инъекцией часов (в т.ч. CLOSED-сессия,
  ошибка расписания → wall-clock, бутстрап при zero); → AC-HAPPY.8, AC-EDGE.2, AC-EDGE.3, AC-EDGE.6
- ОБЯЗАН: integration (`httptest` на mux) `/healthz`,`/readyz`(503),`/health/robots` — в тот же mux,
  что и `/metrics`; → AC-HAPPY.6,13, AC-ERR.4
- ОБЯЗАН: unit `ApplyProcessConfig` для блока `health:` (дефолты, невалидные значения → ошибка); → AC-HAPPY.9, AC-EDGE.5
- ОБЯЗАН: тесты на счётчики паник (инъекция паники в recover-границу); → AC-HAPPY.7
- НЕ ОБЯЗАН: e2e всего торгового пути (вне scope t-26; при необходимости — в доработках Шаг 7)

## Область изменений
- Создать: `internal/monitoring/health_registry.go`; `internal/config/health.go` (если не в supervisor.go);
  `deploy/observability/**` (docker-compose, prometheus/alerts.yml, grafana/provisioning, борды, METRICS.md — уже созданы)
- Изменить: `internal/monitoring/metrics.go`(+test), `internal/trading_robot/supervisor/supervisor.go`,
  `internal/price/provider/realtime_provider.go`, `internal/trading_robot/engine/engine.go`,
  `internal/config/supervisor.go`, `internal/di/robot_process.go`, `cmd/trading_robot/main.go`,
  `internal/trading_robot/position/facade.go`, `internal/trading_robot/executor/executor.go`,
  `internal/events/async_bus.go` (счётчики паник/работники)
- Не трогать: ядро книги позиций/сегмента (логика восстановления/применения) — только провазки robotID
  в метрики; `internal/trading_system/**` (legacy-путь A) — вне таска; невидимое поведение реконсиляции/backoff —
  только добавить метрики; `cmd/finam/*`, `cmd/moex/*`, экспортёры, коллекторы — вне scope.
