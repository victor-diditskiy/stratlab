# Критерии приёмки: наблюдаемость роботов — метрики и хелсчеки (t-26)

Формат: КОГДА / ТОГДА / ДОЛЖЕН. Каждый AC независимо тестируем, фокус на поведении.
Область: требования A–H (requirements.md) + §10 proposal (стек Prometheus/Grafana).

## Happy path

### AC-HAPPY.1 [M2 — robotID в метриках торгового пути]
КОГДА PositionManager/фасад публикует принятый сигнал и Executor исполняет заявку (успех/отказ),
а PositionManager восстанавливает позицию на старте робота
ТОГДА все метрики торгового пути эмиттятся с лейблом `robot` (вдобавок к `symbol`)
ДОЛЖЕН появиться временной ряд с обоими измерениями: `trading_signal_published_total{robot,symbol}`,
`trading_signal_rejected_total{robot,symbol,reason}`, `trading_execution_requests_total{robot,symbol}`,
`trading_execution_success_total{robot,symbol}`, `trading_execution_failure_total{robot,symbol}`,
`trading_order_place_duration_seconds{robot}`, `trading_position_restore_duration_seconds{robot}`.
Тест: unit (TradingRecorder call-site), integration.

### AC-HAPPY.2 [M2 — единый шаблон trading_* (полная унификация)]
КОГДА метрики пути сделки эмиттятся с лейблом `robot`
ТОГДА они используют единый шаблон `trading_*` (блок M требований): `trading_signal_*`,
`trading_execution_*`, `trading_order_place_duration_seconds`, `trading_position_restore_duration_seconds`,
`trading_async_*`
ДОЛЖЕН ОТСУТСТВОВАТЬ ренейм-лаг: старые имена (`signals_published_total`, `execution_*_total`,
`async_robot_*`, `order_place_duration_seconds` без `trading_`) НЕ эмиттятся; прод-стек строится заново,
поэтому внешних потребителей старых имён нет.
Тест: integration (греп `/metrics` — только `trading_*`-имена пути сделки), review.

### AC-HAPPY.3 [Control-plane метрики супервизора]
КОГДА супервизор выполняет тик реконсиляции (успешный/ошибочный), стартует/стопит робота,
планирует авто-рестарт по backoff и обрабатывает краш
ТОГДА эмиттятся метрики control-plane
ДОЛЖЕН появиться набор: `trading_reconcile_runs_total{result}`,
`trading_reconcile_duration_seconds{result}`, `trading_reconcile_errors_total`,
`trading_robot_desired_running{robot}` против `trading_robot_active{robot}`,
`trading_robot_start_attempts_total`, `trading_robot_start_errors_total{robot,reason}`,
`trading_robot_stop_total{robot,reason}`, `trading_robot_crash_total{robot,reason}`,
`trading_robot_restart_total`, `trading_robot_restart_backoff_seconds{robot}`,
`trading_robot_c4_rejected_total{robot,symbol}`.
Тест: unit (supervisor c фейками деps), integration.

### AC-HAPPY.4 [Ценовые метрики провайдера]
КОГДА ценовой стрим символа потерян / переподключён / исчерпал попытки (`onLost`/`reconnect`/MaxAttempts)
ТОГДА провайдер эмиттит события на всех владельцев символа
ДОЛЖЕН появиться рост `trading_price_stream_lost_total{robot,symbol}` на потерю,
`trading_price_stream_reconnected_total{robot,symbol}` на успешный реконнект и
`trading_price_stream_reconnect_exhausted_total{robot,symbol}` на исчерпание попыток.
Тест: unit (провайдер, фейковый реконнект).

### AC-HAPPY.5 [HealthRegistry и robot_ready]
КОГДА робот в фазе running, цены свежи (staleness в пределах порога в торговую сессию),
подписка+фасад активны, нет фатальных ошибок в пределах окна и робот не в backoff
ТОГДА супервизор агрегирует per-робот готовность
ДОЛЖЕН быть gauge `trading_robot_ready{robot} == 1`, синхронизированный с реестром супервизора и
хелс-снимком движка (а не только со статусом БД).
Тест: unit (supervisor aggregation + фейк HealthSnapshot), integration.

### AC-HAPPY.6 [HTTP-хелсчеки в том же mux]
КОГДА процесс запущен и `startMetricsServer` поднял HTTP-сервер на порту `METRIC_PORT`
ТОГДА в том же mux, что и `/metrics`, доступны эндпоинты
ДОЛЖЕН быть HTTP 200 на `/healthz` (liveness), `/readyz` (readiness) и `/health/robots` (per-робот
сводка) — чёрные зонды blackbox/Grafana бьются туда же, что и скрейп.
Тест: integration (httptest на mux).

### AC-HAPPY.7 [Счетчики паник]
КОГДА паника происходит на per-робот границе (движок/стратегия/фасад/воркер) или в общем ядре
(PositionBook/AsyncBus/Executor/провайдер), и существующий recover срабатывает
ТОГДА инкрементируется счётчик и логируется стек
ДОЛЖЕН вырасти `trading_robot_panic_total{robot}` (per-робот) или `trading_shared_panic_total{component}`
(общее), а в лог попасть `debug.Stack()` под `zap.Bool("panic", true)`.
Тест: unit (инъекция паники в recover-границу).

### AC-HAPPY.8 [Staleness по торговому календарю]
КОГДА наступила торговая сессия символа (сессия OPEN по `AssetsService/Schedule`) и свежая минута
не приходит дольше порога `price_staleness_threshold`
ТОГДА движок/супервизор считают staleness
ДОЛЖЕН расти `trading_robot_price_staleness_seconds{robot,symbol}`, и при превышении порога
`trading_robot_ready{robot} == 0` («running, но слеп»).
Тест: unit (фейк schedule, инъекция часов).

### AC-HAPPY.9 [Health-конфиг парсится и валидируется]
КОГДА в файле конфига процесса задан блок `health:` с валидными значениями
ТОГДА он применяется к `RobotProcessConfig` (наряду с блоком `supervisor:`)
ДОЛЖНЫ примениться пороги/интервалы; отсутствие блока — только дефолты (не ошибка).
Тест: unit (ApplyProcessConfig + health block).

### AC-HAPPY.10 [Однократная регистрация коллекторов]
КОГДА процесс стартует и регистрирует метрики/хелсчеки
ТОГДА новые коллекторы регистрируются один раз при старте в общий `reg`/`Metrics`
ДОЛЖЕН отсутствовать паттерн дублей (`MustRegister` не паникует на повторной регистрации при подъёме
одного процесса).
Тест: unit (дважды вызванный конструктор → паника дублей как ожидаемая/изолированная), review.

### AC-HAPPY.11 [docker-compose поднимает стек]
КОГДА выполняется `docker compose -f deploy/observability/docker-compose.yml up -d`
ТОГДА поднимаются контейнеры prometheus и grafana с провижинингом
ДОЛЖЕН открываться `/metrics` Prometheus (host:9091), скрейп `host.docker.internal:9090`, и Grafana
(host:3000) с авто-импортированными дашбордами (datasource `finam-prom` + дашборды из provisioning).
Тест: manual (compose), review конфигов.

### AC-HAPPY.12 [Liveness и readiness разделены]
КОГДА робот физически жив (фаза running/stopping, в реестре активных), но по какой-то причине не готов
(цены не свежи/фатальная в окне/backoff)
ТОГДА публикуются обе метрики
ДОЛЖЕН быть `trading_robot_up{robot} == 1` (liveness) при том же `trading_robot_ready{robot} == 0`
(readiness) — «жив, но не готов» различимо, а не слито.
Тест: unit (два gauge'а, фейковый реестр).

### AC-HAPPY.13 [/readyz отражает процессную готовность]
КОГДА все критические singleton'ы процесса в норме (БД ping, брокер-коннект, async-bus не closed и
воркеры живы, PositionBook доступен, провайдер глобально не исчерпал реконнекты, reconcile жив)
ТОГДА `/readyz` в том же mux, что и `/metrics`
ДОЛЖЕН вернуть HTTP 200; при деградации любого из singleton'ов — НЕ 200 (503).
Тест: integration (httptest на mux с фейковыми состояниями singleton'ов).

### AC-HAPPY.14 [Учёт запусков RunManager]
КОГДА робот стартует/завершается (любой статус и exit_reason)
ТОГДА RunManager эмиттит счётчик и gauge
ДОЛЖНЫ появиться `trading_runs_finished_total{status,exit_reason}` (счётчик) и
`trading_runs_active` (gauge по статусам).
Тест: unit (RunManager), integration.

### AC-HAPPY.15 [trading_db_up разграничивает падение БД от 0 роботов]
КОГДА БД недоступна при `Collect()` и при этом в реестре есть/нет роботов
ТОГДА падение БД помечается отдельно от «пустого» состояния
ДОЛЖЕН быть `trading_db_up == 0` и рост `trading_collect_errors_total` при падении БД, и
`trading_db_up == 1` при живой БД с нулём роботов (пустой дашборд ≠ «здоровый ноль»).
Тест: unit (фейк Store с ошибкой), integration.

### AC-HAPPY.16 [Чистка лейблов при удалении робота]
КОГДА робот удаляется из реестра (прекращает существовать)
ТОГДА in-memory gauge'ы (up/ready/active/staleness/backoff) его label-сета обнуляются/удаляются
ДОЛЖЕН исчезнуть временной ряд робота (не копить label-сеты мёртвых роботов месяцами) — кардинальность
ограничена числом живых роботов.
Тест: unit (реестр мутирует: add→remove), review кардинальности.

### AC-HAPPY.17 [Observability-артефакты as-code (алерты + справочник)]
КОГДА репо содержит observability-стек (docker-compose, prometheus/alerts.yml, grafana-provisioning, борды)
и каталог метрик как код
ТОГДА alert-правила и справочник являются частью репо и соответствуют требованиям K–L
ДОЛЖЕН `deploy/observability/prometheus/alerts.yml` содержать правила из требования K.31
(`trading_robot_ready == 0`, `trading_robot_active < desired_running`, staleness>порог, флап/цикл рестартов,
рост `trading_reconcile_errors_total`, `trading_db_up == 0`, `up{job="finam-downloader"} == 0`), а
`deploy/observability/METRICS.md` покрывать каждую метрику репо (имя, тип, лейблы, help) из блоков A–M.
Тест: review (правила ≙ K.31; каталог ≙ фактическим метрикам кода), manual compose-скрейп.

## Edge cases

### AC-EDGE.1 [robotID-атрибуция при shared-stream]
КОГДА несколько роботов подписаны на один символ (shared-stream, t-24) и они публикуют сигналы
ТОГДА каждый сигнал атрибутируется своим `robot`
ДОЛЖНЫ появиться отдельные ряды `{robot=A,symbol=S}` и `{robot=B,symbol=S}`, а НЕ слиться в один —
атрибуция по роботу не теряется из-за общего ценового потока.
Тест: integration (2 робота / 1 символ).

### AC-EDGE.2 [robot_ready при отсутствии фатальных/не-свежих]
КОГДА робот running, но цены не свежи ВНЕ торговой сессии (ночь/выходной/сессия CLOSED)
ТОГДА staleness по календарю не считается
ДОЛЖЕН `trading_robot_ready{robot}` оставаться готовым (staleness игнорируется вне OPEN-сессии),
а NЕ падать в 0 из-за отсутствия баров в неторговое время.
Тест: unit (фейк schedule CLOSED, инъекция часов).

### AC-EDGE.3 [До недоступности расписания]
КОГДА `AssetsService/Schedule` недоступен (ошибка/таймаут) при расчёте staleness
ТОГДА staleness не должен молчать и не должен ронять расчёт
ДОЛЖЕН degrade к wall-clock basis (считать по `lastProcessedAt` от now) с залогированным предупреждением.
Тест: unit (schedule возвращает ошибку).

### AC-EDGE.4 [Пустой набор роботов]
КОГДА в реестре нет ни одного робота (живое желаемое состояние пусто)
ТОГДА control-plane/health-метрики эмиттятся корректно
ДОЛЖЕН быть 0 итоговый на `trading_robot_active`/`desired_running`/`ready` и отсутствовать паника/ошибка.
Тест: integration (пустая БД).

### AC-EDGE.5 [Невалидный/частичный health-блок]
КОГДА в YAML блока `health:` поле с <=0 или некорректным значением
ТОГДА применяется валидация по аналогии с `supervisor`
ДОЛЖЕН возвращать ошибку старта (AC-HAPPY.9-стиль), а НЕ тихий дефолт; кардинальность лейблов
ограничена (число роботов × символов).
Тест: unit (ApplyProcessConfig), review.

### AC-EDGE.6 [Бутстрап/прогрев робота не sick сразу]
КОГДА `HealthSnapshot.LastProcessedAt == zero` (свечей ещё не было / идёт history-replay) и свежий бар
не приходит
ТОГДА staleness по времени НЕ помечает робота sick в течение `bootstrap_window`
ДОЛЖЕН `trading_robot_ready{robot}` оставаться 1 в окне прогрева, а после превышения окна без прогресса —
перейти в 0 (не «слепнуть» мгновенно на старте).
Тест: unit (инъекция часов, LastProcessedAt zero).

## Ошибки

### AC-ERR.1 [Паника при регистрации дублей коллекторов]
КОГДА два экземпляра одного набора коллекторов (M2/control-plane/health) регистрируются в один
`prometheus.Registry`
ТОГДА `MustRegister` паникует на дубле
ДОЛЖЕН дубль быть исключён (однократная регистрация через один `New*`/`NewSupervisorMetrics`/
`NewHealthRegistry`) — паника недостижима в штатном старте; если происходит — процесс падает громко,
а не тихо дублирует.
Тест: unit, review.

### AC-ERR.2 [Ошибка чтения желаемого состояния при реконсиляции]
КОГДА `Robots.ListRunning` возвращает ошибку на тике реконсиляции
ТОГДА тик прерывается
ДОЛЖЕН инкрементироваться `reconcile_errors_total`, метрики желаемого состояния не обновляться
(старые значения остаются), и процесс/остальные роботы оставаться живыми.
Тест: unit (фейк Robots c ошибкой).

### AC-ERR.3 [Недоступность /metrics-таргета для Prometheus]
КОГДА приложение недоступно на хосте `host.docker.internal:9090`
ТОГДА Prometheus не получает данные
ДОЛЖЕН таргет `finam-downloader` показывать состояние down в `/targets` (без падения остальных
контейнеров), а дашборды — отсутствие данных (не «фальшивые нули»).
Тест: manual (compose при выключенном приложении), review.

### AC-ERR.4 [Деградация критического singleton'а → /readyz 503]
КОГДА один из критических singleton'ов недоступен (БД ping падает, async-bus closed/воркер не жив,
PositionBook недоступен, провайдер глобально исчерпал реконнекты, reconcile не выполнялся дольше порога)
ТОГДА процесс не может работать
ДОЛЖЕН `/readyz` вернуть 503 (и, для БД, `trading_db_up == 0`), `/healthz` при этом продолжать 200
(liveness отделён от readiness) — blackbox видит «жив, но не готов», а не «мёртв».
Тест: integration (httptest на mux, принудительная деградация singleton'а).

## Skills для impl-агента
- core/code-style — всегда
- core/testing — всегда
- domain/trading-position — M2 в фасаде (robotID PositionManager)
- domain/trading-executor — M2 в Executor (execution_*, order_place_duration)
- domain/async-bus — рикордер async-метрик и robot-атрибуция
- domain/trading-strategy — staleness по календарю в движке (поверх HealthSnapshot/Schedule)
