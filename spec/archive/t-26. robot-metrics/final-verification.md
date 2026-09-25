# Финальная верификация: наблюдаемость роботов — метрики и хелсчеки (t-26)

Статус: **ПРОЙДЕНО** (build/test/vet по всем пакетам t-26; сверка кода с proposal/requirements/AC/constraints).

Дата: 2026-09-10 · Роль: Specification Reviewer (шаг 6 флоу task_flow.md)

> Замечание: `fixes-and-updates.md` (шаг 7) ещё не сформирован — отсутствие его разделов означает, что
> доработок из шага 7 нет; ревизор сверяет реализацию все 9 фаз с требованиями/AC напрямую.

## База сверки
- proposal.md (M2, blocks B–M, стек Prometheus/Grafana/dashboards-as-code)
- requirements.md (блоки A–M, req 1–34)
- acceptance_criteria.md (11 HAPPY, 6 EDGE, 4 ERR)
- constraints.md
- кодовый артефакт: `internal/monitoring`, `internal/trading_robot/{supervisor,engine,run_manager}`,
  `internal/events`, `internal/price/provider`, `internal/config/health.go`, `internal/di/robot_process.go`,
  `cmd/trading_robot/main.go`, `deploy/observability/**`

## Сводная таблица AC → вердикт

| AC | Вердикт | Доказательство |
|----|---------|----------------|
| HAPPY.1 (M2 robotID) | ✅ | `NewTradingRecorder` (metrics.go:259): сигнальные/исполнительные метрики с `{robot,symbol}`, durations c `{robot}`; call-site передаёт robotID от фасада/исполнителя (робот-атрибуция провязана) |
| HAPPY.2 (trading_* ренейм) | ✅ | Всё — `trading_*` (greр `/metrics`-имён по коду: только `trading_signal_*/execution_*/order_place/position_restore/async_*`); старых `signals_*`/`async_robot_*` нет; gauges без `_total`, counters с `_total` |
| HAPPY.3 (control-plane) | ✅ | supervisor.go: Reconcile (reconcile_runs_total/duration_seconds по `result`, ReconcileError → reconcile_errors_total), SetDesiredRunning/SetActive (desired_running vs active), StartAttempt/Restart/Stop/Crash/StartError/Backoff (start_attempts/total, restart_*, stop_total, crash_total, restart_backoff_seconds), C4Rejected |
| HAPPY.4 (ценовые метрики) | ✅ | price_stream_metrics.go: lost/reconnected/reconnect_exhausted `{robot,symbol}`; реализует provider.PriceStreamMetrics (onLost/reconnect/MaxAttempts хуки) |
| HAPPY.5 (HealthRegistry + robot_ready) | ✅ | health_registry.go: `trading_robot_ready{robot}`; emitHealth (supervisor/health.go) агрегирует из HealthSnapshot движка + реестра (не только БД-статус) |
| HAPPY.6 (HTTP в том же mux) | ✅ | main.go buildMetricsMux: /metrics, /healthz, /readyz, /health/robots в одном mux; TestHealthz_OK/TestHealthRobots_JSON зелёные |
| HAPPY.7 (паник-счётчики) | ✅ | panic_metrics.go IncRobot/IncShared; движок/наблюдатель/forwarder/runSafe/main инкрементят; лог со стеком `debug.Stack()` под `zap.Bool("panic",true)`; test panic_metrics_test.go |
| HAPPY.8 (staleness по календарю) | ✅ | supervisor/health.go: sessionizer (OPEN-сессия по AssetsService/Schedule, кэш TTL); stalenessSeconds; превышение порога в сессию → ready=0; health_test.go |
| HAPPY.9 (health-конфиг) | ✅ | config/health.go + applyHealthBlock (robot_process.go:98) + cfg.Health.Validate (:120); 12 тестов internal/config (вкл. health_test.go) |
| HAPPY.10 (однократная регистрация) | ✅ | Все `New*` регистрируются один раз при старте в общий `m.reg.MustRegister`; один объект на процесс (комментарий metrics.go:258); дубль → паника (ожидаемо) |
| HAPPY.11 (compose поднимает) | ✅* | docker-compose.yml (Prometheus 9091→9090, Grafana 3000), provisioning datasources/dashboards присутствуют; ограничение: manual smoke требуют docker на хосте (в окружении не выполнен — помечено) |
| HAPPY.12 (liveness vs readiness) | ✅ | два отдельных gauge up/ready; emitHealth выставляет Up=1 при `Ready=0` для «слепого» робота; TestEmitHealth_UpReadyDistinct |
| HAPPY.13 (/readyz процессная готовность) | ✅ | main.go /readyz = ProcessReady() (агрегат ProcessHealth); TestReadyz_OK_Then503OnDegradation (деградация AsyncAlive → 503, /healthz жив) |
| HAPPY.14 (runs_active/finished) | ✅ | run_metrics.go: trading_runs_active{status} gauge + trading_runs_finished_total{status,exit_reason}; RunManager SetRunsMetrics провазка (run_manager.go); run_metrics_test.go |
| HAPPY.15 (trading_db_up) | ✅ | metrics.go Collect: dbUp gauge + collect_errors counter (падение БД при Collect → db_up=0, collect_errors++) |
| HAPPY.16 (чистка лейблов) | ✅ | health_registry.go ClearRobot удаляет up/ready/staleness {robot,symbol}; supervisor ResetActiveDesired (J.30) |
| HAPPY.17 (alerts+каталог as-code) | ✅ | alerts.yml содержит все 7 правил K.31 + паник-группу; METRICS.md — двусторонняя сверка с кодом: каталог ⊇ код и код ⊇ каталог (литеральные Name:), 4 duration-метрики динамические подтверждены grep |
| EDGE.1 (shared-stream атрибуция) | ✅ | robot-атрибуция на пути сделки независима от общего ценового стрима (фасад знает robotID); ценовые метрики — {robot,symbol} |
| EDGE.2 (вне сессии не sick) | ✅ | stalenessSeconds вне OPEN → 0; TestStalenessSeconds / TestInSessionAt (CLOSED) |
| EDGE.3 (расписание недоступно) | ✅ | sessionizer деградирует к wall-clock при ошибке; TestSessionizer_CacheAndErrorDegrade |
| EDGE.4 (пустой набор) | ✅ | ResetActiveDesired защищён; пустой реестр — актив/desired/ready отсутствуют без паники |
| EDGE.5 (невалидный health) | ✅ | config/health_test.go + cfg.Health.Validate (<=0 → ошибка старта, не тихий дефолт) |
| EDGE.6 (бутстрап не sick) | ✅ | stalenessSeconds: LastProcessedAt zero в bootstrap-окне → 0, после — время с run start; TestStalenessSeconds |
| ERR.1 (паника при дублях) | ✅ | однократная регистрация через один `New*`; MustRegister на дубле падает громко (по дизайну) |
| ERR.2 (ListRunning ошибка) | ✅ | supervisor.go:390: сбой чтения желаемого → ReconcileError + skip-тик, роботы/процесс живы |
| ERR.3 (скрейп/таргет недоступен) | ✅* | prometheus.yml job finam-downloader → host.docker.internal:9090; alert ScrapeTargetDown (up==0); manual compose — см. HAPPY.11 |
| ERR.4 (деградация → readyz 503) | ✅ | main_test.go TestReadyz_OK_Then503OnDegradation: деградация singleton'а → /readyz 503 при /healthz 200 |

`*` — пункты, требующие ручного smoke на хосте с docker (compose-подъём). Код/конфиги валидны, см. ниже.

## Автоматические проверки (выполнены)
- `go build ./cmd/trading_robot ./internal/{monitoring,di,trading_robot,events,price/provider}` — **OK**
- `go test` по тем же пакетам — **зелёные** (monitoring 17, supervisor 65, engine 33, provider 54, config 12,
  trading_robot 14, events 31, cmd/trading_robot 4 — интеграционные хелсчеки)
- `go vet` по пакетам t-26 — **чисто**
- Валидность YAML-артефактов observability (gopkg.in/yaml.v3) и JSON-бордов — **OK**
- Каталог METRICS.md ↔ код: двусторонняя сверка `comm` — расхождений нет

> `go build ./...` по всему репо падает только в несвязанных untracked-экспериментах
> (`cmd/app/trading_system/fund_index`, `internal/trengin`, `cmd/trading_robot_deprecated`,
> `cmd/app/feature_importance`, `strategy_comparison_tests`), в область t-26 не входящих.

## Чек-файлы фаз (по флоу)
Все 9 checkpoint_phase-{1..9}.yaml — status DONE; stage_changelog шаги 1–6 закрыты; артефакты
(deploy/observability/{docker-compose.yml,prometheus/*,grafana/**}) на месте.

## Ограничения / требующие ручной приёмки
- AC-HAPPY.11 / AC-ERR.3: `docker compose up -d` не выполнялся (нет docker в окружении). Конфиги
  отревьюены и валидны; smoke — на сопровождении (см. checkpoint_phase-9 criteria).
