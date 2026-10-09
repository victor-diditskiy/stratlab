# Domain skill: robot-metrics (наблюдаемость торгового пути)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [observability/r01](../../../spec/contracts/observability/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-10-02 (t-63: scoped DB snapshot; account-first labels сохранены)._

## Суть домена
Наблюдаемость роботов: Prometheus-метрики экспонируются на `/metrics`, делятся на **два уровня**:

1. **Состояние (gauge из БД)** — `internal/monitoring/metrics.go` (`Metrics`): опрос БД в `Collect()`,
   срез «сколько роботов/запусков/позиций и в каком статусе». Это читаемое из БД состояние системы.
2. **События (counter/histogram in-memory)** — `TradingRecorder` (+ `RunMetrics`): инкременты торгового
   пути и жизненного цикла run'ов, т.е. то, что «произошло» в рантайме.

Единый шаблон имён (t-26, M2): префикс `trading_*`; суффикс `_total` — только на counters;
`_seconds` — на длительностях; gauge — без `_total`. Счётчики пути несут лейбл `robot`
(робот-источник) поверх `symbol`.

## Ключевые сущности

### Metrics (`internal/monitoring/metrics.go`)
```go
m := monitoring.NewMetrics(store, positions, accountID) // свой prometheus.Registry
m.Collect(ctx)                      // опрос БД, наполнение
m.Handler()                         // promhttp /metrics
rec := m.NewTradingRecorder(accountID) // events-счётчики в ТОТ ЖЕ реестр
rm := m.NewRunMetrics()             // metrika запусков
```
- DB-коллекторы: `trading_robots_status{status}`, `trading_robots`, `trading_runs_status{status}`,
  `trading_runs_errored`, `trading_robots_open_positions`, `trading_robots_closed_positions`.
- **Здоровье сбора:** `trading_db_up` (1 если Collect успешен, 0 при падении БД) + `trading_collect_errors_total`
  — разграничение «БД упала» от «0 роботов» (AC-HAPPY.15). Ошибки БД не роняют /metrics.

### TradingRecorder (события торгового пути, `NewTradingRecorder`)
Реализует узкие интерфейсы `metricsRecorder` (Executor), `asyncMetrics` (AsyncBus) и провайдер:
- сигналы: `trading_signal_published_total{robot,symbol}`,
  `trading_signal_rejected_total{robot,symbol,reason}`;
- исполнение: `trading_execution_requests_total{robot,symbol}`,
  `trading_execution_success_total{robot,symbol}`, `trading_execution_failure_total{robot,symbol}`;
- латентности (histogram): `trading_position_restore_duration_seconds{robot}`,
  `trading_order_place_duration_seconds{robot}`, `trading_async_worker_duration_seconds{robot}`;
- async-слой: `trading_async_queue_depth{robot}` (gauge), `trading_async_in_flight{robot}` (gauge 1/0),
  `trading_async_hold{robot}` (gauge 1/0), `trading_async_applied_total{robot}`;
- control-plane: `trading_robot_errored_total{robot}` (из `ErroredHook` супервизора).

⚠️ **`NewTradingRecorder()` обязан вызываться один раз на процесс** (повторный → дубли коллекторов +
panic). Создаётся в main/di и провазывается в PM/Executor/AsyncBus через `SetMetricsRecorder`/
`SetAsyncMetrics`. По умолчанию на компонентах — no-op (`nopMetrics`).

### RunMetrics (`internal/monitoring/run_metrics.go`)
`m.NewRunMetrics()` — `trading_runs_active{status}` (gauge активных запусков) +
`trading_runs_finished_total{status,exit_reason}`. Внедряется в RunManager через `SetRunsMetrics` (nil → no-op);
пустая причина финализации нормализуется к `"unknown"`. Подробнее — [[robot-supervisor]].

## Куда внедряется (wiring)
- Executor: `SetMetricsRecorder` (ExecutionRequested/Succeeded/Failed, OrderPlaceObserve).
- AsyncBus: `SetAsyncMetrics` ДО `RegisterRobot` (QueueDepth/InFlight/Hold/Applied/WorkerObserve).
- Позиции: `PositionRestoreObserve`; супервизор: `RobotErrored`, gauge'ы active/desired.
- `/metrics`: `cmd/trading_robot/main.go` — `startMetricsServer`/`buildMetricsMux` (адрес реестра
  реализуется `*Metrics`).

## Грабли
- DB list/count фильтруются по account в store/SQL; Prometheus label не обеспечивает изоляцию.
  `Collect` сериализован: robots/runs/positions сначала собираются полностью, затем публикуются.
- При любой ошибке сбора последние успешные gauges сохраняются, `db_up=0`, collect_errors +1.
  Следующий полный успех, включая пустой snapshot, очищает stale series и возвращает `db_up=1`.
- Account, локальное name и UUID диагностируются раздельно; не добавляй broker order/trade/position/
  request IDs в новые labels. Полный payload, credentials и auth context не логируются.
- **Один `NewTradingRecorder`/`NewMetrics` на процесс** — дубли коллекторов → panic.
- `accountID` обязателен в `NewMetrics` и robot-scope helper-фабриках. `account` — первый
  **динамический** Vec-label; `ConstLabels` не используется. Emit/delete передают полный
  label-set с `accountID` первым; порядок проверяется descriptor-тестом, а не text exposition.
- Метрики — процессные; per-роботная атрибуция через **лейбл**, а не через per-robot объекты метрик.
- `robotID` у сигналов/исполнения брать из события/запроса per-call (не `.With(robot_id)` в общих
  синглтонах — см. [[logger]]).
- DB-коллекторы — срез, события — инкременты: `trading_runs_active` (RunManager) дополняет
  `trading_runs_status` (БД), не дублирует.
- Дропы ценового стрима (T-29) — отдельные коллекторы ещё не внедрены; готовишь их — по образцу
  `metricsRecorder`/`SetMetricsRecorder` (без импорта monitoring в provider).

## Тестирование
- `internal/monitoring/metrics_test.go`: состав/значения DB-коллекторов, db_up на ошибке БД,
  `TestMetricsHandler_ExposesRobotMetrics`.
- Провязка узких интерфейсов проверяется в `async_bus_test`, `executor_test` (spy-рекордеры).

## Смежно
- Async-слой и его метрики — [[async-bus]]; жизненные циклы run'ов — [[robot-supervisor]].
- Локальный стек: `deploy/observability/` (`make observability-up`).
