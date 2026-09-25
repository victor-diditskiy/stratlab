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
- Добавить trading_robot_panic_total{robot_id} (или переиспользовать счётчик крэшей) + обязать лог debug.Stack() под zap.Bool("panic", true) — чтобы паника была видна, а не «ещё одна ошибка».

### A. `robotID` как лейбл (долг M2 — правки интерфейсов `TradingRecorder` и call-site, а не только новые коллекторы)
- `trading_signal_published_total{robot,symbol}`
- `trading_signal_rejected_total{robot,symbol,reason}`
- `execution_*_total{robot,symbol}`
- `trading_order_place_duration_seconds{robot}`
- `trading_position_restore_duration_seconds{robot}`

M2 — конкретные правки call-site факта кода: `SignalPublished(symbol)` без robotID,
`SignalRejected(_ /*robotID*/…)` — robotID отброшен, `Execution*(symbol)`, `OrderPlaceObserve(_ string,…)`
без symbol. Сейчас в T-23 robotID в сигнальных/исполнительных метриках дропается.

### B. Control-plane супервизора
- `trading_reconcile_runs_total`, `trading_reconcile_duration_seconds`, `trading_reconcile_errors_total`
- `robots_desired_running{robot}` (БД, желаемое) **vs** `robots_active{robot}` (реестр, факт) — видно
  расхождение desired↔active
- `trading_robot_start_attempts_total`, `trading_robot_start_errors_total{robot,reason}`, `trading_robot_stop_total{robot,reason}`
- `trading_robot_crash_total{robot,reason}`, `trading_robot_restart_total`, `trading_robot_restart_backoff_seconds{robot}`
- `trading_robot_c4_rejected_total{robot,symbol}`

### C. Liveness/цены (per-symbol, провайдер t-25, всегда с робот-атрибуцией)
- `trading_price_stream_lost_total{robot,symbol}`
- `trading_price_stream_reconnected_total`
- `trading_price_stream_reconnect_exhausted_total`

### D. Учёт запусков (RunManager)
- `robot_runs_active` (gauge по статусам)
- `robot_runs_finished_total{status,exit_reason}`

### E. «Робот жив/мёртв»
- `robot_up{robot}` — gauge'ы состояния роботов **синхронизировать с реестром супервизора**
  (не только со статусом в БД).

### Паники и recovery
- `trading_robot_panic_total{robot}` — паника на per-робот границе (движок/стратегия/фасад/воркер) → краш робота.
- `trading_shared_panic_total{component}` — паника в общем ядре компонента (PositionBook/AsyncBus/Executor/
  провайдер) → fail-fast процесса.

### Итоговое именование (выровнено по схеме `trading_*`)
`trading_robot_active{robot}`, `trading_robot_desired_running{robot}`, `trading_robot_ready{robot}`,
`trading_robot_price_staleness_seconds{robot,symbol}`, `trading_runs_active`,
`trading_runs_finished_total{status,exit_reason}`, `supervisor_reconcile_*` и т.д.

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
`trading_runs_status`, …) и `TradingRecorder` торгового пути — всё в одном реестре. Для бесшовной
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
| 3. Метрики ценового слоя (провайдер, t-25): `trading_price_stream_lost_total{robot,symbol}`, `trading_price_stream_reconnected_total`, `trading_price_stream_reconnect_exhausted_total` | провайдер (t-25) | Атрибуция по роботу в ценовых событиях. |
| 4. Счётчики паник/recovery `trading_robot_panic_total{robot}`, `trading_shared_panic_total{component}` | monitoring / HealthRegistry | Наблюдаемость паник и recovery-событий. |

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

---

## 10. Прод-наблюдаемость: Prometheus + Grafana (стек и дашборды)

Инфраструктура наблюдаемости и дашборды-как-код. Артефакты лежат в `deploy/observability/`
и провижинятся в docker-compose. **Важно:** дашборды рассчитаны на метрики, часть из которых
добавляется в этой задаче (см. §3/требования); до реализации они просто не отдают данных.

> Именование новых метрик нормализовано к префиксу `trading_*` (в т.ч. `trading_reconcile_*`,
> `trading_robot_*`, `trading_price_stream_*`, `trading_shared_*`) — финальные имена в requirements.md
> (§B/§C/§D) и каталоге `deploy/observability/METRICS.md`. Пометки ниже («НОВЫЕ») — добавочный объём
> этой задачи к уже реализованным (f57be75).

### 10.1 Общий перечень метрик (по группам)

**G1. Реестр и учёт роботов (БД-gauges, скрейп — уже есть).**
`trading_robots_status{status}`, `trading_robots`, `trading_robots_open_positions`,
`trading_robots_closed_positions`, `trading_runs_status{status}`, `trading_runs_active`,
`trading_runs_errored`.

**G2. Путь сделки (сигналы/исполнение; уже есть, +роботID-атрибуция M2).**
`trading_signal_published_total{robot,symbol}`, `trading_signal_rejected_total{robot,symbol,reason}`,
`trading_execution_requests_total{robot,symbol}`, `trading_execution_success_total{robot,symbol}`,
`trading_execution_failure_total{robot,symbol}`, `trading_order_place_duration_seconds{robot}`,
`trading_position_restore_duration_seconds{robot}`.

**G3. Async-слой робота (уже есть).**
`trading_async_queue_depth{robot}`, `trading_async_in_flight{robot}`, `trading_async_hold{robot}`,
`trading_async_applied_total{robot}`, `trading_async_worker_duration_seconds{robot}`,
`trading_robot_errored_total{robot}`.

**G4. Control-plane супервизора (НОВЫЕ).**
`trading_reconcile_runs_total{result}`, `trading_reconcile_duration_seconds{result}`, `trading_reconcile_errors_total`,
`trading_robot_desired_running{robot}` против `trading_robot_active{robot}`,
`trading_robot_start_attempts_total`, `trading_robot_start_errors_total{robot,reason}`, `trading_robot_stop_total{robot,reason}`,
`trading_robot_crash_total{robot,reason}`, `trading_robot_restart_total`, `trading_robot_restart_backoff_seconds{robot}`,
`trading_robot_c4_rejected_total{robot,symbol}`.

**G5. Ценовой слой — провайдер (НОВЫЕ).**
`trading_price_stream_lost_total{robot,symbol}`, `trading_price_stream_reconnected_total{robot,symbol}`,
`trading_price_stream_reconnect_exhausted_total{robot,symbol}`.

**G6. Здоровье/готовность (НОВЫЕ).**
`trading_robot_ready{robot}`, `trading_robot_price_staleness_seconds{robot,symbol}`.

**G7. Паники/recovery (НОВЫЕ).**
`trading_robot_panic_total{robot}`, `trading_shared_panic_total{component}`.

**G8. Учёт запусков RunManager (НОВЫЕ, доп.).**
`trading_runs_active` (gauge по статусам), `trading_runs_finished_total{status,exit_reason}`.

### 10.2 Анализ текущего функционала → какие метрики добавить (gap)

| Группа | Что уже есть в коде | Долг/добавка в t-26 | Источник |
|---|---|---|---|
| G1 | `trading_robots_*`, `trading_runs_status/total`, `trading_runs_errored` | достаточны (история/админка) | — |
| G2 | сигналы/исполнение, но **без `robot`** (T-23 дропал robotID) | **M2:** добавить измерение `robot` | `TradingRecorder` call-site (фасад/исполнитель/async) |
| G3 | async-метрики с `robot` + `trading_robot_errored_total` | достаточно | f57be75 |
| G4 | нет control-plane | все `reconcile_*`/`robots_*` (ЖЦ/backoff/C4) | супервизор `reconcile`/`startRobot`/`onTerm` |
| G5 | провайдер имеет `onLost`/`reconnect`/MaxAttempts, но без метрик | `price_stream_*` | хуки провайдера (t-25) |
| G6 | `Engine.HealthSnapshot()` есть (задел t-24) | `robot_ready`, staleness по календарю | движок + супервизор |
| G7 | recover на 3 границах есть (t-24/Задача 5) | `trading_robot_panic_total`/`trading_shared_panic_total` | точки recover |
| G8 | `RobotRunManager` статусы есть в БД | `runs_finished_total` | RunManager |

**Вывод gap-анализа:** ядро торговых метрик уже реализовано (G1–G3); основной объём t-26 — это
**G4 (control-plane), G5 (цены), G6 (здоровье), G7 (паники)** и **M2** для G2. Коммит f57be75 уже закрыл
`robot_errored` и async-метрики G3.

### 10.3 docker-compose (Prometheus + Grafana)

Файл: `deploy/observability/docker-compose.yml`; строка запуска в шапке файла.

- **prometheus** (`prom/prometheus:v2.53.0`), host-порт **9091 → 9090** (9090 на хосте занят самим
  приложением: `METRIC_PORT`, default `:9090`). `extra_hosts: host.docker.internal:host-gateway`,
  скрейп `host.docker.internal:9090/metrics` (приложение живёт на хосте, вне compose). TTL 30d.
- **grafana** (`grafana/grafana:11.1.0`), host-порт **3000**; admin/admin, запрет sign-up.
- volume-связки: `./prometheus/prometheus.yml`, `./grafana/provisioning` → `/etc/grafana/provisioning`,
  `./grafana/dashboards` → `/var/lib/grafana/dashboards`, плюс named volume для данных.

### 10.4 Дашборды как код и импорт в Grafana

Механизм — штатный **Grafana provisioning** (без ручного импорта в UI):

1. **Datasource** `grafana/provisioning/datasources/datasources.yml` → монтируется в
   `/etc/grafana/provisioning/datasources/`: `uid: finam-prom`, `url: http://prometheus:9090`,
   `isDefault: true`.
2. **Provider дашбордов** `grafana/provisioning/dashboards/dashboards.yml` → в
   `/etc/grafana/provisioning/dashboards/`: `type: file`, `path: /var/lib/grafana/dashboards`.
3. **JSON-борды** `grafana/dashboards/*.json` → в `/var/lib/grafana/dashboards`, провайдер авто-импортирует
   при старте и при изменении файлов (`updateIntervalSeconds: 30`).

Так борды редактируются в репо (git), провижинятся автоматически и не теряются при пересоздании
контейнера. Дашборды ссылаются на datasource по `uid: finam-prom`.

### 10.5 Борды и ключевые метрики → основной дашборд

**Ключевые метрики (выделены как «сердце» наблюдаемости):**
`trading_robot_ready{robot}`, `trading_robot_active{robot}` vs
`trading_robot_desired_running{robot}`, `rate(trading_signal_published_total)`, `rate(trading_execution_success_total)`,
`trading_runs_errored`, `trading_robot_errored_total`, `rate(trading_robot_crash_total)`,
`trading_robot_restart_backoff_seconds`, `trading_robot_price_staleness_seconds`, `rate(trading_price_stream_lost_total)`,
`rate(trading_reconcile_errors_total)`, `trading_robots_status`, `trading_runs_finished_total`.

**Основной дашборд «Trading Robots — Overview»** (`grafana/dashboards/robots-overview.json`, uid
`finam-robots-overview`):
- Карточки: готовые роботы (`count(robot_ready==1)`/total), роботы в error-тупике, reconcil-ошибки.
- **Active vs Desired running** — расхождение желаемого↔факт.
- **Сигналы**: published / rejected by symbol+reason.
- **Исполнение**: success/fail rate.
- **Краши и backoff**: crash-rate, текущая backoff-задержка.
- **Staleness цен** и **потери ценового потока** — «робот running, но слеп».
- Статусы роботов (БД) — bar.
- шаблон переменной `$robot` (label_values) для фильтрации по роботу.

**Доп. дашборд «Robot Health & Readiness»** (`grafana/dashboards/robots-health.json`, uid
`finam-robots-health`): `robot_ready` по роботам (цветовые статусы), staleness, паники
(`trading_robot_panic_total`/`trading_shared_panic_total`), исчерпание реконнектов, `runs_finished_total{status,exit_reason}`,
gauge активных роботов.

**Планируемые далее** (описаны, при необходимости — отдельными бордами): per-символьная сводка потока
(G5 детально), async-очередь (G3), order/position-длительности (гистограммы G2).
