# Ограничения: instance-lease — защита от двух рантаймов (t-28)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md (pkg/errors + sentinel, ctx первым параметром)
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md (store — только реальная БД, TEST_DATABASE_URL)
- Логгер → .claude/skills/core/logger.md (zap, порядок полей)

## Специфика задачи

### Структура (новые/изменяемые файлы)
- ОБЯЗАН: `migrations/2026MMDD000001_add_robot_run_lease.sql` (номер — по факту на дату) —
  nullable-колонки `owner_instance text`, `lease_until timestamptz`; pre-clean живых run'ов
  (crashed, pre_lease_cleanup) ДО создания `CREATE UNIQUE INDEX robot_runs_one_live_per_robot
  ON public.robot_runs (robot_id) WHERE status IN ('started','running')`; Down — drop в обратном
  порядке; формат по конвенции репозитория: `-- +goose StatementBegin/StatementEnd`, схема
  `public.` → AC-EDGE.1, AC-EDGE.9, AC-EDGE.10
- ОБЯЗАН: `internal/store/robot_run.go` — поля `OwnerInstance *string`, `LeaseUntil *time.Time`
  в RobotRun; дополнить `robotRunColumns`/`robotRunScan` (robot_run_store.go:29-44)
- ОБЯЗАН: `internal/store/robot_run_store.go` — методы `AcquireRun`, `RenewLeases`,
  `SweepExpiredLeases`, `MarkRunRunningGuarded`; sentinel `ErrLeaseHeld`;
  `FinishRun` — `lease_until = NULL`, owner_instance НЕ обнуляется → AC-HAPPY.1/2/3/4/5
- ОБЯЗАН: удалить `CreateRun` и `CloseStuckRuns` из robot_run_store.go — единственный
  вызыватель RunManager.StartRun переходит на AcquireRun; тесты переводятся на lease-off
  (leaseTTL<=0 → (NULL, NULL))
- ОБЯЗАН: `internal/trading_robot/run_manager.go` — StartRun(ctx, robotID, ownerInstance,
  leaseTTL, startedAt); guarded MarkRunning; sentinel `ErrLeaseLost`; ErrLeaseHeld пробрасывать
  БЕЗ pkg/errors.Wrap (errors.As по 23505 должен достать сквозь цепочку) → AC-ERR.3
- ОБЯЗАН: `internal/trading_robot/supervisor/supervisor.go` —
  (1) расширение RunLifecycle (StartRun/MarkRunning новые сигнатуры + RenewLeases);
  (2) SupervisorDeps: InstanceID, LeaseTTL;
  (3) reconcile: в начале тика heartbeat (RenewLeases, lease-on и len(active)>0) →
  непродлённые id → Stop(ReasonLeaseLost); затем глобальный sweep (SweepExpiredLeases, lease-on);
  (4) startRobot: ветка ErrLeaseHeld ПЕРЕД общим Error-логом, rate-limit 30s/robotID, без failStart
  → AC-HAPPY.2/10, AC-HAPPY.5, AC-ERR.1/2/3
- ОБЯЗАН: `internal/trading_robot/supervisor/runner.go` — новый `ReasonLeaseLost TerminationReason`
  рядом с существующими (не переиспользовать ReasonLost — он семантика потери ценового стрима)
- ОБЯЗАН: `internal/trading_robot/supervisor/supervisor.go` onTerm — отдельная ветка
  ReasonLeaseLost: Finish(crashed, lease_lost) + delete(pending/errored) НЕТ — просто возврат;
  БЕЗ MarkError, БЕЗ scheduleRestart → AC-HAPPY.11, AC-EDGE.4
- ОБЯЗАН: `internal/di/robot_process.go` — `newInstanceID()` (`<uuid>@<host>:<pid>`,
  google/uuid уже в go.mod) → в `NewSupervisorWithProcessDeps`; env `ROBOT_LEASE_TTL`
  (по аналогии с ROBOT_CONF_INTERVAL, robot_process.go:85-89)
- ОБЯЗАН: `internal/trading_robot/supervisor/supervisor_wiring.go` — расширяется параметром
  instanceID и проводит его в SupervisorDeps.InstanceID (SupervisorDeps собирается ЗДЕСЬ,
  а не в BuildRobotProcess; без этого lease молча выключен навсегда) → AC-HAPPY.8/9
- ОБЯЗАН: `internal/config/supervisor.go` — поле LeaseTTL, дефолт 120s
  (DefaultSupervisorConfig), валидация `LeaseTTL >= 3*IntervalReconcile`, rawSupervisorConfig
  `lease_ttl` rawDuration
- НЕ ДОЛЖЕН: добавлять метрики, MetricsRecorder в SupervisorDeps, collector/metrics.go —
  вне скоупа (requirements, требование 12)
- НЕ ДОЛЖЕН: трогать `gracefulShutdown`/`finishRun` логику супервизора — release идёт через
  существующий FinishRun; graceful-оптимизация (обнуление lease без финализации) — v1.1
- НЕ ДОЛЖЕН: вводить process-level advisory lock / флаг on-off lease-режима — бэклог
  (требования 9 и 12)

### Компоненты
- ОБЯЗАН: атомарность AcquireRun — три шага (sweep per-robot → INSERT → RETURNING) в ОДНОЙ
  транзакции; предикат зачистки `lease_until IS NULL OR lease_until < now()`; INSERT ставит
  lease через `now() + make_interval(secs => $3)` — часы БД (§5.0 proposal) → AC-HAPPY.1, AC-EDGE.6
- ОБЯЗАН: `RenewLeases` возвращает []string продлённых id (`RETURNING id`), НЕ счётчик → AC-HAPPY.2
- ОБЯЗАН: owner-guard MarkRunning: `UPDATE ... WHERE id=$1 AND owner_instance=$2 AND
  status='started'`; 0 строк → (false, nil), не ошибка → AC-HAPPY.4, AC-EDGE.7
- ОБЯЗАН: lease-off (InstanceID=""): единый путь кода, разница в данных — AcquireRun при
  leaseTTL<=0 пишет (NULL, NULL); supervisor не вызывает heartbeat/sweep → AC-HAPPY.9
- ОБЯЗАН: rate-limiter конфликта — in-memory map[robotID]last-лог (в горутине супервизора,
  без мьютекса — одногорутинный control-plane); источник времени — injectable-часы
  супервизора (deps.Now), НЕ прямой time.Now() (иначе тест AC-HAPPY.10 нестабилен:
  тест двигает фейковые часы, без sleep) → AC-HAPPY.10
- ОБЯЗАН: идемпотентность release — FinishRun по id не вредит, если run уже зачищен соседом
  (крэshed→crashed перезапись допустима) → AC-EDGE.4

### Тестирование
- ОБЯЗАН: store — интеграционные на реальной БД (testing.md): AC-HAPPY.1-5, AC-EDGE.1/2/3/5/7/9,
  AC-ERR.3; конкурентный тест AcquireRun — две горутины, ровно один успех (AC-EDGE.3)
- ОБЯЗАН: supervisor — unit на фейках RunLifecycle/RobotState (паттерн существующих
  supervisor-тестов): AC-HAPPY.6/10/11, AC-EDGE.4/8, AC-ERR.1/2/4/6
- ОБЯЗАН: config/di — unit: AC-HAPPY.8, AC-ERR.5
- ОБЯЗАН: тест ErrLeaseHeld без оборачивания: errors.Is(err, ErrLeaseHeld) после прохождения
  через RunManager (wrap не должен ломать sentinel) → AC-ERR.3

## Область изменений
Создать:
- `migrations/2026MMDD000001_add_robot_run_lease.sql`

Изменить:
- `internal/store/robot_run.go`, `internal/store/robot_run_store.go`
- `internal/trading_robot/run_manager.go`
- `internal/trading_robot/supervisor/supervisor.go`, `internal/trading_robot/supervisor/runner.go`,
  `internal/trading_robot/supervisor/supervisor_wiring.go`
- `internal/di/robot_process.go`, `internal/config/supervisor.go`
- тесты соответствующих пакетов

Не трогать:
- `internal/trading_robot/supervisor/runner.go` teardown-логика (Stop/observe) — только
  добавление константы ReasonLeaseLost
- `internal/monitoring/*` — метрики вне скоупа
- `internal/trading_robot/robot_service.go` (SeedRobots/EnsureRunning) — саморегистрация
  вне скоупа (требование 12)
- существующие t-24 сценарии разделения потоков (shared-stream) — не пересекаются с lease
