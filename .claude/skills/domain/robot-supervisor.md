# Domain skill: robot-supervisor (control-plane и жизненный цикл run'ов робота)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [robot-lifecycle/r01](../../../spec/contracts/robot-lifecycle/r01.md), [observability/r01](../../../spec/contracts/observability/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-10-02 (t-63: scoped lifecycle и bootstrap)._

## Суть домена
`Supervisor` — **control-plane** мульти-робота: одна горутина `reconcile` по тику приводит фактическое
состояние роботов к желаемому (статусы в БД). `RunManager` — жизненный цикл **run'а** робота (запуск,
финализация, владение/lease). Вместе с `Runner` (сборка и teardown одного робота) образуют слой
супервизора — **не** торговый путь (тот — в [[async-bus]]/[[trading-position]]/[[trading-executor]]).

Этот скил — про дисциплину control-plane: желаемое vs фактическое, авто-рестарт с backoff, lease на run.

## Ключевые сущности

### Supervisor (`internal/trading_robot/supervisor/supervisor.go`)
Интерфейсы:
- `RobotRunner` — `Start(ctx, robot, runID)`, `Stop(reason, err)`, `Done() <-chan RobotTermination`, `Errors()`;
- `RunLifecycle` — см. RunManager ниже;
- `BusCloser` — закрытие async-слоя на graceful-дрейне.

Мапинг состояния внутри `reconcile`:
- `desired` — роботы из БД (по желаемому статусу);
- `active` — фактически запущенные (`active[robotID]` + per-роботные подсостояния);
- `pending` — intent авто-рестарта: `pending[robotID] = {robot, at}` (момент окончания backoff);
- `errored` — робот, исчерпавший лимит backoff-рестартов (остаётся в error до вмешательства, AC-HAPPY.10).

Логика `reconcile` (по частям):
- **Часть B** — авто-рестарт: intent с истёкшим `at` → актуальный robot из scoped registry → `startRobot(robot, false)` (НЕ fresh:
  счётчик последовательных краш-рестартов не сбрасывается — иначе лимит недостижим).
- **Часть A** — старты: желаемое `running`/`terminated`, без active и без intent → `startRobot(robot, true)`;
  `terminated` при успешном старте возвращается в `running` (`MarkRunning`) — желаемое синхронизируется
  с фактом запуска (восстановление после процесса graceful-стопа).
- Явный user-стоп (`stopped`/`pending_stop`) отменяет intent (кроме `error` — его пишет супервизор).
- Control-plane gauge'ы: `ResetActiveDesired()`/`SetActive`/`SetDesiredRunning` — расхождение видно на /metrics.

Ретраи t-37 (AC-HAPPY.1–8, AC-EDGE.5/7):
- `crash`, `lost` и аварийный сбой старта расходуют один бюджет N; `ErrLeaseHeld` и транзиентный
  `MarkRunning` его не расходуют. Owner-guard выполняется до `finalizeAborted`/финализации run.
- Пока `Next()` разрешает рестарт, `UpdateLastError` пишет причину без смены `status=running`;
  `MarkError` + `ErroredHook` + `errored` выполняются только при исчерпании: на N+1-й неудаче,
  после N разрешённых рестартов; N=0 паркует на первой неудаче.
- `scheduleRestart` сравнивает `deps.Now` с `lastCrash`: при интервале ≥ `RestartStableTTL`
  (дефолт 60 минут, >0) `ResetConsecutive()` восстанавливает бюджет, сохраняя шаг backoff.
  Fresh-старт и `stopped`/`last_day` сбрасывают счётчик и шаг; авто-рестарт не сбрасывает их.
- Перед пересчётом каждого тика нужен `ResetRetryGauges()`, при удалении — `ClearRobot`:
  иначе исчезнувший из реестра pending-робот оставит `in_retry=1`. `/readyz` роботами не гейтится.
- Бюджет хранится в памяти процесса. Persistent desired/observed и бюджет после рестарта — t-57;
  нельзя выводить намерение оператора запускать робота из legacy `stopped/error`.

### Runner (`internal/trading_robot/supervisor/runner.go`)
Собирает и запускает одного робота (движок + стратегия + фасад + провайдер цен), держит per-робот ctx,
делает локальный rollback при фataльном сбое старта, `Stop(reason, err)` — локальный teardown
(`cancel()` + `facade.Stop()`), `Done()` — ровно одно итоговое событие терминации.

### RunManager (`internal/trading_robot/run_manager.go`)
```go
type RunLifecycle interface {
    StartRun(ctx, robotID, ownerInstance string, leaseTTL time.Duration, startedAt time.Time) (*store.RobotRun, error)
    MarkRunning(ctx, runID, ownerInstance string) error
    AmIOwner(ctx, runID, ownerInstance string) (bool, error)
    RenewLeases(ctx, runIDs []string, ownerInstance string, leaseTTL time.Duration) ([]string, error)
    SweepExpiredLeases(ctx) (int64, error)
    Finish(ctx, runID string, status store.RobotRunStatus, exitReason, errorMessage *string, finishedAt time.Time) error
}
```
- `StartRun` — через `AcquireRun` (store): атомарный **take-over** истёкшего/NULL-lease и создание нового
  run c `owner_instance`/`lease_until`. Живой run у живого владельца → sentinel `store.ErrLeaseHeld`
  (НЕ оборачивается — `errors.As` должен доставать pq.Error 23505, AC-ERR.3).
- `MarkRunning` — owner-guard: `started→running` только если run принадлежит текущему владельцу;
  промах → sentinel `ErrLeaseLost` (не ошибка робота).
- `AmIOwner` — проверка владения ДО финализации/teardown (t-30 req 3–6): только владелец живого run'а
  пишет финальный статус run'а и `robots.status`.
- `RenewLeases` — heartbeat: продлевает lease живых активных run'ов; непродлённые (зачищены/перезахвачены)
  отсутствуют в результате → вызыватель трактует как потерю lease.
- `SweepExpiredLeases` — зачистка живых run'ов с истёкшим lease только своего account (t-63).
- `Finish` — финализация run'а статусом/причиной.

Сентинели владения: `store.ErrLeaseHeld` (живой чужой run) и `ErrLeaseLost` (run больше не мой).

## Метрики (t-26)
`runsMetrics` (реализует `*monitoring.RunMetrics`, внедряется `SetRunsMetrics`, nil → no-op):
`RunActive(status, ±1)`, `RunFinished(status, reason)`. Прод-вызыватель активных-gauge — супервизор.
Подробнее — [[robot-metrics]].

## Порядок остановки (важно)
`asyncBus.Close(ctx, GracefulShutdownTimeout)` **ДО** `RunManager.Finish`/`MarkStopped` — иначе in-flight
асинхронного воркера не доигрывается (см. [[async-bus]]).

## Грабли
- Один process assembly обслуживает один обязательный непрозрачный account без trim/coercion/env fallback
  внутри домена. Robot key — `(account_id, name)`, UUID — ключ истории; display не используется для lookup.
- `RobotConfigLoader` проверяет строковый account до фильтрации чужих YAML; выбранный набор проходит
  полную pure validation и semantic dedup. `RobotConfigSet.Configs()` возвращает глубокие копии.
- Bootstrap: один immutable snapshot → build/apply → `RobotProcess.Start` с producers/recovery.
  Первая seed/apply error запрещает start; уже выполненные регистрации не откатываются пакетно (t-56).
  `Close` идемпотентен и нужен при ошибке до `Supervisor.Run`; `StopCancel` провязывается до producers.
- Pending restart не стартует из cached robot: успешный absent/запрещающий status удаляет intent,
  ошибка registry сохраняет intent без старта, account mismatch отказывает до acquire/runner.
- `NewRunManager(accountID, runs)` фиксирует scope для acquire/renew/sweep/finish; UUID не обходит scope.
  Смена account создаёт другого робота; отсутствие YAML не доказывает остановку прежнего (t-61).
- Account handover/maintenance выполняются по [runbook t-63](../../../docs/robot/account-identity-rollout.md).
- Супервизор — **единственный** прод-вызыватель `StartRun→MarkRunning`; run-сага (StartRun→MarkRunning→
  Finish+MarkStopped/MarkError) размазана по супервизору — менять с осторожностью (задел: машина run'а).
- Head-костыли: `reconcile` — джамбо из нескольких частей/маппингов; добавлять фазы с AC-правилами аккуратно.
- Owner-guard на финализации: использовать `AmIOwner` ДО `Finish`/`Mark*` (после — статус не live, промах).
- `ErrLeaseHeld`/`ErrLeaseLost` — sentinel; сравнивать через `errors.Is`, не оборачивать `ErrLeaseHeld`.
- Паника супервизора валит весь процесс — на периметре `runSafe` существует (recover per-step).
- Не путать одним названием: `Robots` (таблица/статусы) vs `Runs` (robot_runs, lease).

## Где живёт код
- `internal/trading_robot/supervisor/supervisor.go` (reconcile, startRobot, `NewSupervisor*`, `ErroredHook`),
  `runner.go`, `runner_wiring.go`;
- `internal/trading_robot/run_manager.go`, `robot_service.go` (`RobotService` — статусы робота,
  `MarkError`/`Finish`);
- store: `internal/store/robot_run_store.go` (`AcquireRun`, `MarkRunRunningGuarded`, `AmIOwner`,
  `RenewLeases`, `SweepExpiredLeases`, `FinishRun`), `internal/store/robot_run.go` (статусы).
- Провязка: `internal/di/robot_process.go` (`BuildRobotProcess`), `internal/di/factory.go`.

## Тестирование
- Unit: `supervisor_test.go` (reconcile-фазы, авто-рестарт/backoff/errored, terminate→running),
  `runner_test.go`, `robot_lifecycle_test.go` (RunManager: StartRun/MarkRunning/AmIOwner/Renew/Sweep/Finish).
- Интеграция: `run_manager_integration_test.go` — реальная БД за `TEST_DATABASE_URL`.
