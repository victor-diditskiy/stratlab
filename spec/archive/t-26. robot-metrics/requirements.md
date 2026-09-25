# Требования: наблюдаемость роботов — метрики и хелсчеки (t-26)

## Резюме задачи

Построить полноценную наблюдаемость мульти-робота (супервизор, t-24/т-28): каждый робот
атрибутируется лейблом `robot` в метриках торгового пути (закрытие долга M2), добавляется
control-plane метрики супервизора и ценового слоя, а также контур хелсчеков — общий `HealthRegistry`,
HTTP-эндпоинты `/healthz` (liveness), `/readyz` (readiness) и per-робот `/health/robots`, gauge
`trading_robot_ready{robot}` и staleness цен по торговому календарю. Часть метрик торгового пути
(некоторые коллекторы `TradingRecorder`, async-метрики, `trading_robot_errored_total`) уже в коде
(коммит f57be75) — остаток дорабатывается по этому документу. Также добавляется health-конфиг
(пороги staleness/ready) с дефолтами.

## Уточнения

- [Q1] Т.к. часть t-26 уже закоммичена, какой объём остатка в работу?
  [A1] **Весь остаток из proposal**: M2 (robotID-атрибуция) + метрики супервизора + ценовые метрики +
  паник-счётчики + HealthRegistry/`/healthz`/`/readyz`/`/health/robots`/`robot_ready` + staleness +
  health-конфиг.
- [Q2] Как считать staleness цен (движок отдаёт только `lastProcessedAt`, без календаря)?
  [A2] **По торговому календарю** (`AssetsService/Schedule`, сессии OPEN/CLOSED, как у стратегии
  `universal_classic`): робот считается sick по staleness только если свежая минута отсутствует,
  когда наступила торговая сессия для этого символа. Вне торговой сессии — не считается sick.
- [Q3] M2 меняет уже отдаваемые сигнальные/исполнительные метрики. Как с совместимостью?
  [A3] Исходно решено было «добавить `robot` как доп. лейбл к тем же именам» ({symbol}→{robot,symbol}).
  **Решение пересмотрено** в пользу **полной унификации нейминга** (блок M): метрики пути сделки
  переименовываются к шаблону `trading_*` (`trading_signal_*`, `trading_execution_*`, durations).
  Т.к. стек Prometheus/Grafana в этом репо строится с нуля в t-26, старых потребителей нет — ренейм
  безопасен и не требует алиасов/миграции.
- [Q4] Где экспонировать health-эндпоинты?
  [A4] **В тот же mux/порт, что и `/metrics`** (`startMetricsServer`, порт `METRIC_PORT`/`:9090`).

## Финальные требования

### A. M2 — robotID-атрибуция метрик торгового пути (правки интерфейсов + call-site)

1. Метрики пути сделки **переименовываются** к схеме `trading_*` (ренейм, а не только добавление лейбла —
   полная унификация, блок M) и получают измерение `robot`: `trading_signal_published_total{robot,symbol}`,
   `trading_signal_rejected_total{robot,symbol,reason}`, `trading_execution_requests_total{robot,symbol}`,
   `trading_execution_success_total{robot,symbol}`, `trading_execution_failure_total{robot,symbol}`,
   `trading_order_place_duration_seconds{robot}`, `trading_position_restore_duration_seconds{robot}`.
2. Call-site «Факт-кода» провазывает `robotID`: `SignalPublished(symbol)` больше не вызывается без
   robotID — во все сигнальные/исполнительные методы `TradingRecorder` передаётся `robotID`
   (от `PositionManager`/фасада/исполнителя, где есть контекст робота). Отброшенный в T-23
   `/ *robotID*/` больше не дропается.
3. Атрибуция доступна на всём пути робота: фасад (PositionManager) знает `robotID`; Executor получает
   `robotID` через сигнал/фасад; `OrderPlaceObserve`, `PositionRestoreObserve` принимают `robotID`.
4. Унификация имён (ренейм `signals_*`/`execution_*`/`async_robot_*`/durations → `trading_*`, а также
   `trading_robot_runs_*`→`trading_runs_*` и снятие `_total` с gauge'ов) — НЕ вне scope: включено в эту
   задачу (блок M, решение «полная унификация»). Т.к. стек Prometheus/Grafana строится с нуля в t-26,
   старых потребителей нет.

### B. Control-plane метрики супервизора (префикс `trading_*`)

> Именование новых метрик нормализовано к префиксу `trading_*` (в т.ч. `trading_reconcile_*`,
> `trading_robot_*`, `trading_price_stream_*`, `trading_shared_*`) — по итоговому соглашению §3 proposal.
> Они ещё не эмиттятся, поэтому переименования совместимость не ломают.

5. Контроль-плейн супервизора эмиттит (in-memory, обновляются из горутины цикла `Run`/реконсиляции):
   `trading_reconcile_runs_total{result}` (успешный/ошибочный тик),
   `trading_reconcile_duration_seconds{result}`, `trading_reconcile_errors_total`.
6. Желаемое vs фактическое: `trading_robot_desired_running{robot}` (из БД `ListRunning`) против
   `trading_robot_active{robot}` (из реестра `active`) — расхождение видно на `/metrics`.
7. Жизненный цикл робота: `trading_robot_start_attempts_total`, `trading_robot_start_errors_total{robot,reason}`,
   `trading_robot_stop_total{robot,reason}`, `trading_robot_crash_total{robot,reason}`,
   `trading_robot_restart_total`, `trading_robot_restart_backoff_seconds{robot}` (текущая backoff-задержка).
8. `trading_robot_c4_rejected_total{robot,symbol}` — отвергнутые C4-сигналы (расхождение
   «робот торгует символ, в который провайдер/фасад не пускают»).

### C. Ценовые метрики (провайдер, per-symbol, robot-атрибуция)

9. Провайдер цен (t-25) эмиттит: `trading_price_stream_lost_total{robot,symbol}`,
   `trading_price_stream_reconnected_total{robot,symbol}`,
   `trading_price_stream_reconnect_exhausted_total{robot,symbol}`.
   Источник — существующие `onLost`/`reconnect`/`MaxAttempts` хуки (без смены поведения).
10. Атрибуция по роботу: один символ → несколько подписчиков; событие потери/реконнекта раздаётся всем
    владельцам символа (как уже делает `onLost`-рассылка).

### D. Счётчики паник/recovery

11. `trading_robot_panic_total{robot}` — паника на per-робот границе (движок/стратегия/фасад/воркер) →
    инкремент + recover (существующие `runSafe`/`safeSignal`/recover движка — точка инкремента).
12. `trading_shared_panic_total{component}` — паника в общем ядре компонента (PositionBook/AsyncBus/
    Executor/провайдер) → fail-fast процесса (panic-барьер main/`runSupervisor`).
13. Паника логируется со стеком (`debug.Stack`) под `zap.Bool("panic", true)` — не «ещё одна ошибка».

### E. HealthRegistry и HTTP-хелсчеки

14. Общий `HealthRegistry` (один на процесс): слои публикуют состояние; супервизор агрегирует в
    per-робот `HealthRecord` и процессный aggregate; экспозиция через Prometheus + HTTP.
15. **Двухплоскостная модель робота**: `trading_robot_up{robot}` (liveness — физически жив: фаза
    running/stopping, процесс отвечает, робот в реестре) И `trading_robot_ready{robot}` (readiness —
    способен выполнять работу). Оба синхронизируются с реестром супервизора и хелс-снимком движка
    (не только со статусом БД).
16. Gauge `trading_robot_ready{robot}` (0/1) = `фаза=running && цены свежи && подписка+фасад активны &&
    нет фатальных в пределах порога && не в backoff`.
17. HTTP-эндпоинты — **в тот же mux, что и `/metrics`** (`startMetricsServer`, порт `METRIC_PORT`):
    - `/healthz` (liveness процесса): supervisor-loop жив и процесс отвечает → 200.
    - `/readyz` (readiness процесса): 200 только когда критичные singleton'ы в норме (БД ping,
      брокер-коннект + `order_place_duration`, async-bus не closed и воркеры живы, PositionBook доступен,
      провайдер глобально не исчерпал реконнекты, reconcile жив) → иначе **503** (не ready).
    - `/health/robots` (per-робот сводка): JSON `robot_id`, `phase`, `up` (0/1), `ready` (0/1),
      `lastProcessedAt`, `staleness_seconds`, признак backoff. Контракт фиксируется задачей (для
      алертинга/UI).

### F. Staleness цен по торговому календарю

18. `trading_robot_price_staleness_seconds{robot,symbol}` — время с последнего ценового бара (свежая
    минута) от движка (`HealthSnapshot.LastProcessedAt`/последняя цена); учитывается **только в торговую
    сессию** символа (по `AssetsService/Schedule`, сессии OPEN; CLOSED/вне сессии — не считать sick).
19. Расписание запрашивается с кэшем (не на каждый тик/скрейп), источник тот же, что у стратегии;
    при недоступности расписания — деградация к wall-clock (не к молчанию).
20. **Бутстрап/прогрев**: пока `HealthSnapshot.LastProcessedAt == zero` (свечей ещё не было / идёт
    history-replay), робот НЕ помечается sick по времени — staleness считается только по отсутствию
    прогресса дольше бутстрап-окна, чтобы робот не «слепнул» сразу после старта.
21. Стальность тянется в `robot_ready`: превышение порога в сессию → `trading_robot_ready=0`
    (робот «running, но слеп»).

### G. Конфигурация health (пороги/интервалы)

22. Добавляется блок `health:` в конфиг процесса, парсится тем же механизмом, что `supervisor:`
    (yaml-блок поверх `RobotProcessConfig`); поля с дефолтами:
    - `price_staleness_threshold` (порог staleness в торговую сессию, напр. `5m`);
    - `ready_fatal_window` (окно удержания «нет фатальных», напр. `1m`);
    - `schedule_cache_ttl` (TTL кэша расписания, напр. `5m`);
    - `bootstrap_window` (окно прогрева робота при `LastProcessedAt == zero`, напр. `2m`);
    - `health_interval` (период пересчёта process-агрегата/свежести, напр. `reconcile_interval`).
23. Несуществующий/невалидный `health:` — дефолты; невалидные значения (<=0) — ошибка старта
    (по аналогии с `supervisor.Validate`/AC-HAPPY.18). `main`/`ApplyProcessConfig` применяет блок.

### H. Совместимость и интеграция

24. Однократная регистрация всех новых коллекторов при старте (в тот же `reg`/`Metrics`), без паники
    дублей; регистрируются в `NewMetrics`/`NewSupervisorMetrics`/`NewHealthRegistry`, не в рантайме.
25. Существующие БД-gauge'ы (`trading_robots_status`, `trading_runs_status`, …) сохраняются — новые
    supervisor/health-метрики in-memory их дополняют, а не заменяют.
26. Кардинальность лейблов ограничена числом **живых** роботов × символов; см. J.30 (чистка при удалении).
27. Совместимость при полной унификации: уже эмиттящиеся метрики (`signals_*`, `execution_*`,
    `async_robot_*`, durations, `trading_robot_runs_*`, `trading_robot_errors_total`) переименовываются к
    схеме `trading_*` (блок M). Старые имена НЕ эмиттятся и НЕ поддерживаются — наблюдение
    Prometheus/Grafana в этом репо создаётся вновь в t-26, поэтому внешних потребителей старых имён нет.

### I. Доступность источника данных (БД/скрейп)

28. `trading_db_up` (0/1): 0 при падении БД на `Collect()`/ping; плюс `trading_collect_errors_total`.
    Разграничивает «БД упала» (пустые БД-gauge'ы) от «0 роботов» — пустой дашборд не читается как
    здоровое отсутствие данных.

### J. Учёт запусков и чистота лейблов

29. RunManager эмиттит `trading_runs_active` (gauge по статусам) и
    `trading_runs_finished_total{status,exit_reason}`.
30. In-memory gauge'ы (up/ready/active/staleness/backoff) чистятся/зануляются при удалении робота из
    реестра — кардинальность ограничена числом живых роботов, а не накопленных за всё время (иначе
    месячный рост label-миров на перезапускаемых/удаляемых роботах).

### K. Алерты (инфра, as-code)

31. Alert-правила Prometheus — файл `deploy/observability/prometheus/alerts.yml` (монтируется в
    prometheus): `trading_robot_ready == 0`, `trading_robot_active < trading_robot_desired_running`,
    `trading_robot_price_staleness_seconds > порог`, `changes(trading_robot_ready[...]) > N` (флап/цикл
    рестартов), рост `trading_reconcile_errors_total`, `trading_db_up == 0`,
    `up{job="finam-downloader"} == 0` (скрейп/blackbox). Правила + борды — как код в репо.

### L. Справочник метрик

32. Каталог `deploy/observability/METRICS.md` — полный справочник метрик (имя, тип, лейблы, help) —
    единый источник для бордов и алерт-правил.

### M. Унификация нейминга метрик (полная, включая существующие)

33. Единый шаблон (закрепляется для ВСЕХ метрик процесса):
    - **Префикс `trading_`** — у каждой метрики домена;
    - **`robot` в единственном числе** — у per-robot метрик (есть лейбл `{robot}`): `trading_robot_*`;
    - **множественное `robots`/`runs`** — у агрегатов популяции (gauge `{status}`, без лейбла robot):
      `trading_robots_status`, `trading_runs_status`;
    - **`_total` — ТОЛЬКО на counters** (с gauge'ов снимается); `_seconds` — на длительностях;
      `_status{status}` — на gauge-распределениях по статусу.
34. Карта переименований (старое → целевое), уже эмиттящиеся метрики кода:
    - `signals_published_total` → `trading_signal_published_total{robot,symbol}`
    - `signals_rejected_total` → `trading_signal_rejected_total{robot,symbol,reason}`
    - `execution_requests_total` → `trading_execution_requests_total{robot,symbol}`
    - `execution_success_total` → `trading_execution_success_total{robot,symbol}`
    - `execution_failure_total` → `trading_execution_failure_total{robot,symbol}`
    - `order_place_duration_seconds` → `trading_order_place_duration_seconds{robot}`
    - `position_restore_duration_seconds` → `trading_position_restore_duration_seconds{robot}`
    - `async_robot_queue_depth` → `trading_async_queue_depth{robot}`
    - `async_robot_in_flight` → `trading_async_in_flight{robot}`
    - `async_robot_hold` → `trading_async_hold{robot}`
    - `async_robot_applied_total` → `trading_async_applied_total{robot}`
    - `async_robot_worker_duration_seconds` → `trading_async_worker_duration_seconds{robot}`
    - `trading_robot_runs_status{status}` → `trading_runs_status{status}`
    - `trading_robot_runs_total` (gauge) → `trading_runs_active{status}` (объединено с planned)
    - `trading_robot_errors_total` (gauge) → `trading_runs_errored`
    - `trading_robot_runs_finished_total` (planned) → `trading_runs_finished_total{status,exit_reason}`
    - `trading_robots_active` (new) → `trading_robot_active` (per-robot, sing.)
    - `trading_robots_desired_running` (new) → `trading_robot_desired_running` (per-robot, sing.)
    - `trading_robots_total` (gauge) → `trading_robots`
35. Сохраняются без изменений: `trading_robots_status`, `trading_robots_open_positions`,
    `trading_robots_closed_positions`, `trading_robot_errored_total{robot}`, все новые метрики контроль-
    плейна/здоровья/паник/цен уже соответствуют шаблону (`trading_robot_ready`, `trading_robot_up`,
    `trading_robot_price_staleness_seconds`, `trading_reconcile_*`, `trading_robot_panic_total`,
    `trading_shared_panic_total`, `trading_price_stream_*`, `trading_runs_finished_total`, `trading_db_up`).

## Область изменений

- Домены этого сервиса:
  - `internal/monitoring/` — `metrics.go` (M2, новые коллекторы, `HealthRegistry`);
  - `internal/trading_robot/supervisor/` — control-plane метрики, агрегация health, `robot_ready`;
  - `internal/trading_robot/engine/` — staleness по календарю поверх `HealthSnapshot`;
  - `internal/price/provider/` — ценовые метрики на хуках `onLost`/`reconnect`;
  - `internal/config/` + `internal/di/` — блок `health:`;
  - `cmd/trading_robot/main.go` — `startMetricsServer` (healthz/readyz/health-robots в тот же mux);
  - call-site `TradingRecorder` (фасад/исполнитель/async-слой) — провазки `robotID`.
- Зависимости от других сервисов (для информации, НЕ реализовывать):
  - `AssetsService/Schedule` (Finam assets) — торговое расписание для staleness по календарю
    (тот же источник, что и стратегия `universal_classic`).
  - Prometheus/Grafana (внешние) — скрейп `/metrics`; blackbox/`probe_success` на `/healthz`/`/readyz`.
