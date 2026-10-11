# Observability — наблюдаемость робота

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [observability/r01](../../spec/contracts/observability/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Метрики, здоровье, управление и журналирование. Задача t-26 (метрики торгового пути), общая инфраструктура процесса.

## 1. Метрики (Prometheus)

- Экспонируются на `/metrics` по схеме `trading_*`.
- Покрывают **торговый путь**: события шины, размещённые заявки, статусы позиций и фактические
  `ExecutionRequest`/`ExecutionResult` outcomes. Placement-unknown resolver остаётся t-58.
- `Metrics` / `TradingRecorder` / `RunMetrics` — счётчики и гистограммы пути.
- Каждый `Metrics` читает только свой account. DB gauges публикуются одним успешным snapshot: ошибка
  сохраняет последние значения, даёт `trading_db_up=0` и `collect_errors+1`; следующий успешный пустой
  snapshot очищает stale series и возвращает `db_up=1`.
- `account` — первый dynamic label у account/robot series. Broker order/trade/position/request IDs не
  добавляются в labels.

## 2. Health и управление

- Liveness/readiness — живость процесса и готовность принимать торговлю.
- Управление роботами — через желаемое состояние в БД (см. [robot-service.md](robot-service.md)), не через runtime-команды.

## 3. Журналирование (zap)

- `go.uber.org/zap` + `lumberjack.v2` (ротация файлов).
- Порядок полей — `orderedCore` (логер-инфраструктура).
- Уровни: `Warn` на нефатальные сбои (например, сбой `WarmUp` в [engine.md](engine.md#3-warmup-t-41)), `Error` на эскалации.
- Известные account, локальное name и UUID пишутся отдельными structured fields. Credentials, auth
  context, полный config/payload и секреты не включаются в errors или exposition.

## 4. Трейд-лента: метрики, readiness, дашборд (t-34)

Добавляет наблюдаемость исполнений (цены/проскальзывание/доходность), атрибуции, сходимости двух лент и
восстановления. Состав и обоснование опциональности — в `spec/t-34` constraints §7.

- **Здоровье стрима** {account}: `trading_trade_stream_lost_total`, `trading_trade_stream_reconnected_total`,
  `trading_trade_stream_reconnect_exhausted_total` (реализация `monitoring.TradeStreamMetrics`, регистрируется один
  раз при старте через `Metrics.NewTradeStreamMetrics`, подключается в `TradeStreamProvider.SetTradeStreamMetrics`).
  Потеря/реконнект/исчерпание атрибутируются **счётом** (потребитель трейд-ленты — процесс, а не робот).
- **Восстановление** (`ReconcileFromTrades`, регистрируется в `TradingRecorder`/`metrics.go`):
  `trading_trade_recovery_retried_total` (счётчик ретраируемых попыток `GetTrades` сверх первой),
  `trading_trade_recovery_duration_seconds` (длительность восстановления). Process-wide, robot-лейбла нет.
- **Качество исполнения** {robot,symbol}: histogram `trading_slippage_entry`/`trading_slippage_exit`
  (модуль `|fill − signal|`, ≥0), histogram `trading_profit`; gauge `trading_positions_partial_entry`
  (`|вход − size| > tol`, WARN); gauge `trading_positions_unconverged`.
- **Атрибуция/классификация** {robot,method=order_id|comment}: `trading_trades_attributed_total`,
  `trading_trades_rejected_external_total`, gauge `trading_trades_unclassified`, `trading_trades_replayed_total`.
- **Сходимость/сверка**: `trading_volume_mismatch_total` (рассинхрон вход!=выход), `trading_partial_entry_total`.
- **Персист**: `trading_trade_persist_fail_total` (фатальный сбой вставки → критическая остановка).
- **Задержка и очередь**: `trading_trade_lag_seconds` (transact_at → обработка), `trading_position_event_queue_depth`
  (contention per-position мьютекса двух лент).

> Перечисленные в этой секции `trading_*`-метрики — целевой наблюдаемый контур (см. `spec/t-34 constraints §7`).
> В коде к текущему моменту **зарегистрированы** потokовые счётчики `trading_trade_stream_*` (три counter {account})
> и восстановительные `trading_trade_recovery_retried_total` / `trading_trade_recovery_duration_seconds`; прочие
> (slippage/profit/атрибуция/лаг и т.п.) описаны в дашборде и подключаются по мере готовности соответствующих
> обработчиков.

### Readiness
- Потеря трейд-стрима **нефатальна** (fallback `GetTrades`) → влияет на readiness, не на liveness.
- `/readyz`: `trade_stream_exhausted`; «закрытые позиции, не сведённые дольше grace» (`unconverged`) — порог/grace
  задаётся конфигом (сходимость и grace-политика остаются за t-38/t-39).
- Сводка `/health/robots` per-робот: число неклассифицированных трейдов и `unconverged`.

### Dashboard
Grafana-дашборд `deploy/observability/grafana/dashboards/t-34-trade-stream-metrics.json` (один на сервис;
монтируется compose'ом observability-стека, см. скилл `observability`) покрывает все вышеуказанные метрики
(в т.ч. `trading_trade_recovery_retried_total`).

## 5. Связанные

- [architecture.md](architecture.md), [event-bus.md](event-bus.md) — где рождаются события пути.
- [executor.md](executor.md) — 3-исходовая модель и метрики исходов.
- [order-management.md](order-management.md#6-трейд-лента-только-исполнения-t-34) — трейд-лента и метрики.
- Задачи: t-26, t-34 (трейд-лента/наблюдаемость).


### Quarantine raw trades (T53)

`trading_raw_quarantine_age_seconds{account,status}` показывает возраст старейшего unresolved/conflict
от первого durable intake. Правило `RawTradeQuarantineOverdue` в
`deploy/observability/prometheus/alerts.yml` срабатывает при возрасте больше 900 секунд;
порог настраивается в выражении правила. Alert не переводит сделку в external и не разрешает apply.
`QuarantineReport` использует тот же порог 15 минут и возвращает `Overdue` и
`AlertThresholdSeconds`; `QuarantineReportWithThreshold` принимает иной положительный порог.
При настройке отчёта и Prometheus согласуйте их пороги. Конкретная причина и broker trade ID
доступны в отчёте, IDs не добавляются в metric labels. Применение alert config к работающему
Prometheus — отдельная эксплуатационная операция, не часть проверки на тестовой БД.
