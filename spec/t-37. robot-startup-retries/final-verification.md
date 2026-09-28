# Финальная верификация: robot-startup-retries (t-37)

Статус: ✅ УСПЕХ — реализация соответствует требованиям R1–R11, AC и constraints; тесты зелёные.

## Верификация против requirements.md (R1–R11)

| Требование | Реализация | Статус |
|---|---|---|
| R1 единый бюджет N, один backoff, lost=тот же | один `backoffFor` на робота; `finalizeAborted`→`scheduleRestart` общий для crash/lost/failStart; никакого фазового маркера | ✅ |
| R2 дефер MarkError (A1): finishRun(crashed), desired=running, pending, MarkError только в исчерпанной ветке, общий хелпер | `finalizeAborted` (onTerm+reconcile сбоя старта); `scheduleRestart(ctx, robot, emsg)` — MarkError в `!allow`-ветке с реальной причиной; при остатке — только UpdateLastError | ✅ |
| R3 терминальная парковка | MarkError + ErroredHook + Error-лог + `errored[id]=true`, авто-рестарт стоп (bounded); reconcile A/B не воскрешает (`errored` check сохранён) | ✅ |
| R4 дозаправка через T | `RestartStableTTL` (60м), `lastCrash` (deps.Now), T-проверка в scheduleRestart, `ResetConsecutive`; сброс на fresh/stopped/last_day | ✅ |
| R5 семантика не-аварийных термов | stopped/last_day (MarkStopped+Reset без ретраев), lease_lost (без MarkError/backoff), ErrLeaseHeld/транз. MarkRunning (не тратят) — не изменены | ✅ |
| R6 причина при живом running | `UpdateLastError` на каждый аварийный терм при остатке бюджета, status не трогает (отличие от MarkError) | ✅ |
| R7 компенсирующая наблюдаемость per-робот | `trading_robot_in_retry`, `trading_robot_retry_budget_remaining`, SetInRetry/SetRetryBudget, J.30 (пересчёт per-тик + ClearRobot); переиспользуем restart_total/errored_total/backoff_seconds; any_in_retry НЕ введён | ✅ |
| R8 /readyz не гейтится | `health_registry.go` НЕ изменён; `Ready()` не зависит от роботов; регрессия AC-HAPPY.8 | ✅ |
| R9 reconcile-STOP не нужен | желаемое остаётся running весь ретрай → STOP'овский цикл пуст; тест DeferMarkError_RestartSurvivesReconcile | ✅ |
| R10 видимость причины в логах | `zap.Stringp("last_error", …)` в reconcile (supervisor.go) и seed (di/robot_process.go) | ✅ |
| R11 конфиг backward-compat | `restart_backoff_limit` остаётся N; новый `restart_stable_ttl` (дефолт 60м, Validate>0); N=0 → недозаправляемый нулевой бюджет | ✅ |

## Верификация против acceptance_criteria.md

- **AC-HAPPY.1/2/3** — defer, lost=тот же бюджет, успешный рестарт без reconcile-STOP: `TestSupervisor_DeferMarkError_RestartSurvivesReconcile`, `TestSupervisor_Lost_UsesSameBudget`, `TestSupervisor_AutoRestartAfterCrash`. ✅
- **AC-HAPPY.4** — T-дозаправка: `TestSupervisor_TRefill_BudgetAfterStable`. ✅
- **AC-HAPPY.5** — парковка ровно после N (по семантике Next): `TestSupervisor_TerminalParking_AfterN`, `TestSupervisor_BackoffLimit_StaysError`. ✅
- **AC-HAPPY.6** — UpdateLastError без смены status: unit `DeferMarkError…` + store integration `TestRobotStore_UpdateLastError`. ✅
- **AC-HAPPY.7** — метрики флапа per-робот: `TestSupervisorMetrics_RetryGauges`, `TestSupervisor_Metrics_InRetryRecalculatedPerTick`. ✅
- **AC-HAPPY.8** — /readyz не гейтится: `TestHealthRegistry_RobotsDoNotGateReady`. ✅
- **AC-HAPPY.9** — причина в логах: zap.Stringp(last_error) в reconcile+seed. ✅
- **AC-EDGE.1** — одиночный крах после >T не паркует: `TestSupervisor_TRefill_BudgetAfterStable`. ✅
- **AC-EDGE.2** — sync-сбой тратит бюджет; ErrLeaseHeld/транз. не тратят: `TestSupervisor_Reconcile_StartFailure_DeferredMarkError`, `TestSupervisor_Start_ErrLeaseHeld_NoEngineNoStatus`, `TestSupervisor_Start_MarkRunning_Transient*` (t-30). ✅
- **AC-EDGE.3** — stopped/last_day штатная парковка без ретраев: `TestSupervisor_Stop_…` (t-24/33), onTerm сохранён. ✅
- **AC-EDGE.4** — lease_lost без MarkError/backoff: onTerm ReasonLeaseLost сохранён + lease-тесты t-28/t-30. ✅
- **AC-EDGE.5** — N=0: `TestSupervisor_BackoffLimitZero_ImmediatePark`. ✅
- **AC-EDGE.6** — ручной стоп отменяет pending: reconcile 479-490 сохранён + `TestSupervisor_…` (t-24). ✅
- **AC-EDGE.7** — J.30 очистка/пересчёт: `TestSupervisorMetrics_RetryGauges`, `TestSupervisor_Metrics_InRetryRecalculatedPerTick`. ✅
- **AC-EDGE.8** — хронически битый → парковка с финальным last_error: `TestSupervisor_TerminalParking_AfterN`. ✅
- **AC-ERR.1** — сбой MarkError на парковке: `TestSupervisor_TerminalMarkErrorErr_ProcessAlive`. ✅
- **AC-ERR.2** — сбой UpdateLastError при дефере: `TestSupervisor_UpdateLastErrorErr_DeferContinues`. ✅
- **AC-ERR.3** — сбой AmIOwner: owner-guard сохранён + тесты t-30. ✅
- **AC-ERR.4** — nil LastError: zap.Stringp nil-безопасно. ✅

## Верификация против constraints.md

- supervisor.go: общий хелпер, перенос MarkError в scheduleRestart (сигнатура +ctx/+emsg), lastCrash/T, пересчёт gauge per-тик + ClearRobot — реализовано. ✅
- НЕ введены: фазовый маркер, отдельные бюджеты, второй backoff, guard reconcile-STOP, `SetRobotsStableOK`, `any_in_retry`. ✅
- Семантики stopped/last_day/lease_lost/ErrLeaseHeld/транз. MarkRunning не изменены; owner-guard сохранён. ✅
- backoff.go: ResetConsecutive (дозаправка) + сохранение bounded/Reset. ✅
- config/supervisor.go: RestartStableTTL + raw + Validate>0; ключи backoff_* не переименованы. ✅
- supervisor_metrics.go: in_retry/retry_budget + SetInRetry/SetRetryBudget + nop + интерфейс; any_in_retry/readyz-флаг нет. ✅
- health_registry.go: НЕ изменён (readyz не гейтится). ✅
- store: UpdateLastError (только last_error); MarkError/MarkStopped/finishRun не тронуты. ✅
- Логи last_error: supervisor.go + di/robot_process.go. ✅
- Проводка RestartStableTTL в SupervisorDeps (wiring/di) + UpdateLastError в RobotState (RobotService). ✅

## Прогоны (итог)

- `go test -race ./internal/trading_robot/... ./internal/events/... ./internal/config/... ./internal/monitoring/...` — **ok**
- `go test ./internal/di/...` — **ok**
- `go test ./internal/store/... -run UpdateLastError` (shares_analyzer_test) — **ok**
- `go vet` (config/monitoring/supervisor) — без находок (кроме предсуществующего report.go json-tag вне скоупа)
- `go build` релевантных пакетов + `cmd/trading_robot` — **ok**; gofmt применён

## Замечание (вне скоупа)
Предсуществующие поломки сборки `internal/trengin/…` и `internal/trading_system/backtests/fund/index_outsiders`
(незакоммиченные новые директории) к t-37 не относятся и не затрагиваются.

## Пост-верификационные правки (детальный анализ итогового решения)

Применены по итогам детального анализа против архитектуры/кодовой базы и документации (B1–B5; B4 — предсущ.
доки корня, вне скоупа; B6 — задокументированное поведение, без изменений):

- **B1** — устаревшие комментарии `startRobot`/`onTerm` приведены к реальному (деферному) поведению MarkError.
- **B2** — `docs/robot/lifecycle.md`: переход `сбой старта → Finish(crashed)+scheduleRestart (дефер MarkError, t-37)`;
  легенда backoff/error уточнена (status=running на ретраях, `last_error` вместо MarkError, MarkError+error на исчерпании,
  T-дозаправка).
- **B3** — J.30 для новых gauge флапа доведён до конца: добавлен `ResetRetryGauges()` (GaugeVec-Reset как у
  `ResetActiveDesired`), вызывается per-тик в reconcile ДО пересчёта. Робот, пропавший из реестра пока в `pending`
  (удалённый из БД), не оставляет «залипший» `in_retry=1`. Метод добавлен в интерфейс `supervisorMetrics`,
  `nopSupervisorMetrics` (supervisor.go) и `spyMetrics` (controlplane_metrics_test.go).
- **B5** — guard `RestartStableTTL > 0` в условии T-дозаправки `scheduleRestart` (защита от непроинициализированных
  deps: TTL<=0 ⇒ дозаправку не даём).
- Прогоны после правок: `go test -race ./internal/trading_robot/supervisor/... ./internal/monitoring/...` — **ok**;
  gofmt применён. Статус УСПЕХ сохранён.
