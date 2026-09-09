# Proposal — t-26 robot-metrics: наблюдаемость роботов (метрики и хелсчеки)

> **Выделено из [spec/t-24. multi-robot](../t-24.%20multi-robot/proposal.md).** В t-24 метрики и
> хелсчеки **не дорабатываются** — этот слой перенесён в отдельную задачу t-26.
> Доработка **логера** (единый журнал, лейблы, матрица уровней) **остаётся в t-24**.
> Документ сформирован на основе ВСЕХ материалов t-24: `requirements.md` (R26–R28, R30),
> `proposal.md` (§3.3 «Метрики»/«Хелсчеки»/«Совместимость», §4.3 п.6/7/10), `architecture-proposal.md`
> (Вариант C — метрики мигрируют в supervisor).

## 1. Контекст и цель

В целевой архитектуре t-24 (мульти-робот через супервизор, Вариант C) роботов в одном процессе много,
и нужна наблюдаемость, которая отвечает на два вопроса: **жив ли робот физически** (процесс/горутина
отвечает) и **способен ли он выполнять работу** (цены идут, решения зовутся, сервисы подключены).
Для робота именно **readiness** критична — она закрывает слепую зону «running, но не торгует» (AC-ERR.2).

Метрики торгового пути уже есть на общем `TradingRecorder`, но в T-23 `robotID` в сигнальных/
исполнительных метриках **дропается** (отложенный долг **M2**). Для мульти-робота нужен слой
супервизора + досборка `robotID`-атрибуции + контур хелсчеков.

**Что НЕ входит (остаётся в t-24):** единый журнал, постоянные лейблы `robot_id`/`symbol`/`run_id`,
матрица логов по уровням, перевод ценового провайдера со `stdlib log.Printf` на zap (R29, §4.3 п.8, §6).

## 2. Границы и зависимости

- Базируется на мультисимвольном провайдере (t-25), супервизоре/Runner (t-24), существующих
  `/metrics` (promhttp) и `TradingRecorder`.
- Метрики супервизора/хелсчеки зависят от появления `Supervisor` (реестр активных, цикл реконсиляции)
  и `Runner`/движка хелс-снимка — это ядро реализуется в t-24.
- Часть задачи (M2 — правки интерфейсов `TradingRecorder` и call-site; ценовые метрики `price_stream_*`
  на провайдере) не зависит от супервизора и может идти параллельно.
- **Унификация имён/лейблов всех метрик (Задача 6 §7 t-24) — вне scope:** переименование уже
  отдаваемых метрик ломает Grafana/алерты, поэтому отдельной задачей. Новые метрики t-26 сразу используют
  префикс `trading_*` и лейбл робота `{robot}`.

## 3. Метрики

На общем `TradingRecorder`/реестре, префикс `trading_*`, **однократная** регистрация коллекторов при
старте (иначе `NewTradingRecorder` паникует на дублях). `robot`/`symbol`-лейблы в сигнальных/
исполнительных метриках.

### Отдельно приведет список корнеров из других задач, которые нужно учесть

- Завести метрику-датчик errored роботов (реестр Monitoring.Metrics + TradingRecorder уже есть в процессе) — чтобы «error-тупик» был виден на /metrics, а не только в статусе БД.
- Добавить robot_panic_total{robot_id} (или переиспользовать счётчик крэшей) + обязать лог debug.Stack() под zap.Bool("panic", true) — чтобы паника была видна, а не «ещё одна ошибка».

### A. `robotID` как лейбл (долг M2 — правки интерфейсов `TradingRecorder` и call-site, а не только новые коллекторы)
- `signals_published_total{robot,symbol}`
- `signals_rejected_total{robot,symbol,reason}`
- `execution_*_total{robot,symbol}`
- `order_place_duration_seconds{robot}`
- `position_restore_duration_seconds{robot}`

M2 — конкретные правки call-site факта кода: `SignalPublished(symbol)` без robotID,
`SignalRejected(_ /*robotID*/…)` — robotID отброшен, `Execution*(symbol)`, `OrderPlaceObserve(_ string,…)`
без symbol. Сейчас в T-23 robotID в сигнальных/исполнительных метриках дропается.

### B. Control-plane супервизора
- `reconcile_runs_total`, `reconcile_duration_seconds`, `reconcile_errors_total`
- `robots_desired_running{robot}` (БД, желаемое) **vs** `robots_active{robot}` (реестр, факт) — видно
  расхождение desired↔active
- `robots_start_attempts_total`, `robots_start_errors_total{robot,reason}`, `robots_stop_total{robot,reason}`
- `robots_crash_total{robot,reason}`, `robots_restart_total`, `robots_restart_backoff_seconds{robot}`
- `robots_c4_rejected_total{robot,symbol}`

### C. Liveness/цены (per-symbol, провайдер t-25, всегда с робот-атрибуцией)
- `price_stream_lost_total{robot,symbol}`
- `price_stream_reconnected_total`
- `price_stream_reconnect_exhausted_total`

### D. Учёт запусков (RunManager)
- `robot_runs_active` (gauge по статусам)
- `robot_runs_finished_total{status,exit_reason}`

### E. «Робот жив/мёртв»
- `robot_up{robot}` — gauge'ы состояния роботов **синхронизировать с реестром супервизора**
  (не только со статусом в БД).

### Паники и recovery
- `robot_panic_total{robot}` — паника на per-робот границе (движок/стратегия/фасад/воркер) → краш робота.
- `shared_panic_total{component}` — паника в общем ядре компонента (PositionBook/AsyncBus/Executor/
  провайдер) → fail-fast процесса.

### Итоговое именование (выровнено по схеме `trading_*`)
`trading_robots_active{robot}`, `trading_robots_desired_running{robot}`, `trading_robot_ready{robot}`,
`trading_robot_price_staleness_seconds{robot,symbol}`, `trading_robot_runs_active`,
`trading_robot_runs_finished_total{status,exit_reason}`, `supervisor_reconcile_*` и т.д.

## 4. Хелсчеки

**Две плоскости:** *Liveness* — процесс/горутина отвечает; *Readiness* — способен выполнять работу.
Критична readiness (слепая зона «running, но не торгует»).

**Механизм:** общий `HealthRegistry` (один на процесс) — каждый слой публикует своё состояние,
супервизор агрегирует в per-робот `HealthRecord` и процессный aggregate, экспонирует через Prometheus +
HTTP `/healthz` (liveness), `/readyz` (readiness), per-робот `/health/robots` — **в тот же mux**, что и
`/metrics` (`startMetricsServer`), чтобы blackbox/Grafana пробы бились в тот же эндпоинт, что и скрейп.

- **Engine (per-робот):** свежесть цен `engine_price_staleness_seconds{robot,symbol}` (превышение порога
  по таймфрейму в торговую сессию → degraded/sick); живость решений (последняя обработанная минута /
  counter processed); errCh открыт (не терминация); контекст жив. **Хелс-снимок движка** (свежесть цен /
  `lastProcessedAt`, живость решений) экспонируется движком и агрегируется супервизором.
- **Runner:** метрик не эмиттит (тонкий адаптер без своей горутины/состояния). Видимые факты принадлежат
  владельцам: фаза ЖЦ `created/running/stopping/stopped/crashed/lost` — это наблюдение супервизора по
  реестру и наблюдателям на `errCh`/`onLost`; подписка/`onLost` — от провайдера (t-25); Restore и
  последняя фатальная эскалация — от фасада/движка. Всё уходит в `TradingRecorder`/`HealthRegistry`
  напрямую от владельцев фактов.
- **Supervisor (процесс):** reconcile жив (последний успешный прогон, интервал, независшая длительность);
  консистентность реестра с БД (`desired`: robots running из БД vs `active`: реестр — расхождение →
  degraded); общие singleton'ы (AsyncBus не closed и воркеры живы, PositionBook доступен, БД ping,
  брокер-коннект + `order_place_duration`, провайдер не исчерпал реконнекты глобально); роботы в backoff
  рестарта → «не готовы к старту».
- **Otop-level:** `/healthz` — процесс жив (supervisor-loop работает); `/readyz` — процесс готов торговать
  (БД/брокер/провайдер/reconcile в норме); `robot_ready{robot}` 0/1 =
  `фаза=running && цены свежи && подписка+фасад активны && нет фатальных (в пределах порога) && не в backoff`.

**Пороги staleness / условия `robot_ready`** — параметризованы с дефолтами (Q3): контракт фиксируется
этой задачей, значения тюнятся конфигом (`health:` блок, см. §6).

**Контур хелсчеков vs Prometheus/Grafana — два дополняющих контура:**
- **Внутренние метрики (источник истины «изнутри»):** `robot_ready{robot}`, `robots_active{robot}` vs
  `robots_desired_running{robot}`, `engine_price_staleness_seconds{robot,symbol}`, фазы ЖЦ — семплируются
  supervisor'ом, попадают в алерты.
- **Внешние зонды (проверка «снаружи»):** `blackbox_exporter` / Grafana Synthetic Monitoring
  (`probe_success`) ходят на `/healthz` и `/readyz` — подтверждают, что процесс отвечает и сам объявляет
  готовность.
- **Алерт-правила (Prometheus alerting):** `robot_ready == 0` (робот не готов), `robots_active <
  robots_desired_running` (реестр разошёлся с желаемым), `engine_price_staleness > threshold` (робот
  «слеп»), `changes(robot_ready) > N` (флап/рестарт-цикл).

**Нюанс:** не полагаться только на `up`/`probe_success` — они ловят «процесс мёртв/эндпоинт не отвечает»,
но не «робот running, а слеп». Именно для этого `robot_ready` и staleness — внутренние метрики
супервизора (а не только скрап-статус).

## 5. Совместимость с текущей наблюдаемостью

Сейчас в коде уже есть `/metrics` (Prometheus text, promhttp) c gauge'ами из БД (`trading_robots_status`,
`trading_robot_runs_status`, …) и `TradingRecorder` торгового пути — всё в одном реестре. Для бесшовной
интеграции:

- **Именование — префикс `trading_*`:** предложенные метрики выровнять по существующей схеме (см. §3).
- **Реальное время vs БД-поллинг:** существующие `Collect()`-gauge'ы роботов читаются из БД на скрейп
  (статус/история, не живость); новые supervisor-метрики (`active`/`ready`/staleness) — in-memory,
  обновляются супервизором непрерывно. Это дополнение, а не замена БД-gauge'ов (БД нужна для
  истории/админки).
- **Однократная регистрация:** новые supervisor-коллекторы регистрировать один раз при старте
  (в `NewMetrics`/`NewSupervisorMetrics` в тот же `reg`), не в рантайме.
- **`/healthz`, `/readyz` — в тот же mux** `startMetricsServer` (или отдельный порт), чтобы пробы бились
  в тот же эндпоинт, что и скрейп.
- **Кардинальность:** лейблы `robot`/`symbol` ограничены числом роботов/символов (без взрыва); Grafana
  агрегирует по `$robot`.

## 6. Конфигурация

На пороги хелсчеков (staleness/ready) и интервалы — конфигурируемые параметры с дефолтами (Q2/Q3).
В `internal/config` сейчас только `GracefulShutdownTimeout` и `OrderPlaceTimeout` — параметров нет.
Добавить блок конфига процесса (yaml/env), напр. `supervisor:` (`interval_reconcile`,
`restart_backoff_step/max/limit`) и `health:` (пороги staleness/ready) — все с дефолтами. *(Интервалы
реконсиляции потребляют supervisor в t-24; здесь фиксируется только `health:`-часть для хелсчеков и
staleness.)*

## 7. Изменения кода

| Изменение | Где | Цель |
|---|---|---|
| 1. `HealthRegistry` + HTTP `/healthz`, `/readyz`, per-робот `/health/robots` (в тот же mux `startMetricsServer`) | supervisor / monitoring | Liveness+readiness: `robot_ready`, staleness, фазы, desired↔active. |
| 2. Метрики супервизора (control-plane + per-робот; префикс `trading_*`), `robotID`-лейблы в сигнальных/исполнительных метриках (долг M2) | `internal/monitoring/metrics.go` + call-site `TradingRecorder` | Атрибуция по роботу; reconcile/старты/стопы/краши/restart/backoff/C4. **M2 — правки интерфейсов `TradingRecorder` и call-site** (`SignalPublished(symbol)` без robotID, `SignalRejected(_ /*robotID*/…)`, `Execution*(symbol)`, `OrderPlaceObserve(_ string,…)` без symbol), а не только новые коллекторы. |
| 3. Метрики ценового слоя (провайдер, t-25): `price_stream_lost_total{robot,symbol}`, `price_stream_reconnected_total`, `price_stream_reconnect_exhausted_total` | провайдер (t-25) | Атрибуция по роботу в ценовых событиях. |
| 4. Счётчики паник/recovery `robot_panic_total{robot}`, `shared_panic_total{component}` | monitoring / HealthRegistry | Наблюдаемость паник и recovery-событий. |

Хелс-снимок движка (свежесть цен / `lastProcessedAt`, живость решений) — экспонируется движком
(интерфейс `engine.Engine`, t-24 §4.1 п.1) и агрегируется супервизором; в этой задаче — построение
наблюдаемости поверх этого снимка.

## 8. Критерий готовности

- Каждый робот атрибутирован лейблом `robot` (`{robot, symbol}` где применимо) в сигнальных/
  исполнительных/супервизорных метриках; M2 закрыт (robotID больше не дропается).
- `/healthz`, `/readyz`, `/health/robots` отдают корректные liveness/readiness; `robot_ready{robot}`
  отражает реальную готовность, а не только статус в БД.
- Стальность цен (`engine_price_staleness_seconds`) детектирует «running, но слеп» робота.
- Однократная регистрация коллекторов — без паники дублей; кардинальность лейблов ограничена.
- Алерт-правила собираются из внутренних метрик супервизора + внешних зондов blackbox.

## 9. Исключения / что остаётся в других задачах

- **Единый журнал**, лейблы `robot_id`/`symbol`/`run_id`, матрица логов по уровням, перевод провайдера со
  `stdlib log` на zap — **в t-24**.
- Само ядро multi-робота (Runner, Supervisor-реконсиляция, Bootstrap, классификация терминаций) — в t-24.
- Унификация имён/лейблов уже отдаваемых метрик (Задача 6 §7 t-24) — отдельная задача, вне scope.
- Очистка `Executor.seen`, Fills-атрибуция, DB↔broker, риск-лимиты, order-interleaving, фабрика
  стратегий — вне scope (Отложенные задачи t-24).
