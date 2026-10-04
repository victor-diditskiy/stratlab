# Ограничения: robot-startup-retries — единый бюджет N ретраев + дефер MarkError (t-37)

## Базис (из skills, не переопределяется)
- Паттерны → .claude/skills/core/code-style.md
- Структура → .claude/skills/core/skeleton.md
- Тесты → .claude/skills/core/testing.md

## Специфика задачи

### Структура (новые/изменяемые файлы)

**`internal/trading_robot/supervisor/supervisor.go`** — ядро изменения:
- ОБЯЗАН: **общий хелпер дефер-финализации** для `onTerm` (crash/lost) и `failStart` — единый путь:
  `finishRun(crashed)` + `UpdateLastError` при остатке бюджета + `scheduleRestart`; без `MarkError` пока есть
  остаток → AC-HAPPY.1/3/6, AC-EDGE.2. Хелпер вызывает финальный `MarkError` ТОЛЬКО когда бюджет исчерпан.
- ОБЯЗАН: **перенос `MarkError` в исчерпанную ветку `scheduleRestart`**; сигнатура `scheduleRestart`
  расширяется причиной/`last_error` последней неудачи (сейчас — только `*store.Robot`) → AC-HAPPY.5.
- ОБЯЗАН: новое пер-робот поле `lastCrash time.Time` и логика дозаправки бюджета по
  `restart_stable_ttl` (T, часы `deps.Now`); сброс `lastCrash` на fresh-старте/буте и `stopped`/`last_day` →
  AC-HAPPY.4, AC-EDGE.1/3.
- ОБЯЗАН: на каждом reconcile-тике пересчёт `trading_robot_in_retry`/`trading_robot_retry_budget_remaining`
  через `s.metrics.SetInRetry/SetRetryBudget`; очистка label-сетов в `ClearRobot` (J.30) → AC-HAPPY.7, AC-EDGE.7.
- НЕ ДОЛЖЕН: вводить фазовый маркер «старт vs работа», отдельные бюджеты, второй backoff, guard
  reconcile-STOP, `SetRobotsStableOK` → R1/R8/R9.
- НЕ ДОЛЖЕН: изменять семантику `stopped`/`last_day` (парковка без ретраев), `lease_lost` (без
  MarkError/backoff), `ErrLeaseHeld`/транзиентный `MarkRunning` (не тратят бюджет) → AC-EDGE.3/4/2.
- ОБЯЗАН (сохранить): owner-guard через `AmIOwner` ДО финализации (t-30) → AC-ERR.3.

**`internal/trading_robot/supervisor/backoff.go`**:
- ОБЯЗАН: поддержать дозаправку по T (сброс счётчика `consecutive` при T стабильности); сохранить
  экспоненциальную семантику `Next()`/`limit` и `Reset()` для fresh/stopped/last_day → AC-HAPPY.4, AC-EDGE.5.
- НЕ ДОЛЖЕН: ломать bounded-лимит (последовательные краши должны парковаться) → AC-EDGE.8.

**`internal/config/supervisor.go`**:
- ОБЯЗАН: новое поле `RestartStableTTL time.Duration` (дефолт 60 мин), raw `restart_stable_ttl` в
  `rawSupervisorConfig`/`ApplyYAML`, проверка `> 0` в `Validate` → R11, AC-HAPPY.4, AC-EDGE.5.
- НЕ ДОЛЖЕН: переименовывать/ломать `restart_backoff_limit/step/max` (backward-compat, `restart_backoff_limit`
  остаётся единым N) → R11.

**`internal/monitoring/supervisor_metrics.go`** (и nop-интерфейс `supervisor.go`):
- ОБЯЗАН: новые gauge `trading_robot_in_retry`, `trading_robot_retry_budget_remaining`; методы
  `SetInRetry(robotID, v)`/`SetRetryBudget(robotID, v)` на `supervisorMetrics` + `nopSupervisorMetrics` →
  AC-HAPPY.7, AC-EDGE.7.
- НЕ ДОЛЖЕН: вводить `trading_robot_any_in_retry` (отклонено) или процессный /readyz-флаг → R7/R8.

**`internal/monitoring/health_registry.go`**:
- НЕ ДОЛЖЕН: добавлять `RobotsStableOK`/`SetRobotsStableOK` в `ProcessHealth`/`Ready()` — `/readyz` НЕ
  гейтится роботами → AC-HAPPY.8 (дельта: файл не меняется).

**`internal/store/robot_store.go`** (+ интерфейс `RobotState` в супервизоре):
- ОБЯЗАН: точечный метод `UpdateLastError(ctx, robotID, message)` — UPDATE только `last_error` (не `status`)
  → AC-HAPPY.6, AC-ERR.2.
- НЕ ДОЛЖЕН: менять семантику `MarkError`/`MarkStopped`/`finishRun` (status-флипы) → AC-EDGE.3/4/5.

**`internal/di/robot_process.go:568`**, **`internal/trading_robot/supervisor/supervisor.go:429`**:
- ОБЯЗАН: добавить `zap.Stringp("last_error", r.LastError)` в оба лога «не запускается» → AC-HAPPY.9,
  AC-ERR.4.

**Проводка (`internal/trading_robot/supervisor/supervisor_wiring.go`, `internal/di/…`)**:
- ОБЯЗАН: провазать `RestartStableTTL` из cfg в супервизор (для дозаправки) и `UpdateLastError` в
  `RobotState`-слой → AC-HAPPY.4/6.

### Компоненты
- ОБЯЗАН: пер-робот состояние бюджета: существующий `RestartBackoff` + поле `lastCrash` (момент последнего
  аварийного терма) — где и как хранить (внутри `RestartBackoff` или `runnerHandle`/карте супервизора) — на
  усмотрение impl, но часы строго `deps.Now` (тестируемость) → AC-HAPPY.4, AC-EDGE.1.
- ОБЯЗАН: общий хелпер дефер-финализации (один для `onTerm`+`failStart`) → AC-HAPPY.3/6, AC-ERR.3.
- НЕ ДОЛЖЕН: вводить новый статус робота / фазовый маркер → R1/R5.

### Тестирование
- ОБЯЗАН: unit-тесты супервизора на фейках (`supervisor_test.go`): дефер (бюджет>0), парковка после N,
  дозаправка по T через управление `deps.Now`, N=0, `lost`=тот же N, отслеживание new metrics →
  AC-HAPPY.1-7, AC-EDGE.1/2/5, AC-ERR.1/2.
- ОБЯЗАН: unit-тест метрик (`supervisor_metrics_test.go`): значения `in_retry`/`retry_budget_remaining`,
  пересчёт по тику и очистка label-сетов (J.30) → AC-HAPPY.7, AC-EDGE.7.
- ОБЯЗАН: store/integration `UpdateLastError` за `testdb.URL(t)` (только `*_test` БД): меняет `last_error`,
  НЕ меняет `status` → AC-HAPPY.6.
- ОБЯЗАН: health_registry unit-тест: `/readyz` не зависит от роботов → AC-HAPPY.8.

## Область изменений
Создать: `constraints.md` (этот), `requirements.md`, `acceptance_criteria.md` (созданы выше).
Изменить:
- `internal/trading_robot/supervisor/supervisor.go` — дефер, общий хелпер, перенос MarkError, lastCrash/T, метрики.
- `internal/trading_robot/supervisor/backoff.go` — дозаправка по T (с сохранением bounded).
- `internal/config/supervisor.go` — `RestartStableTTL` (+ raw/Validate).
- `internal/monitoring/supervisor_metrics.go` — gauge in_retry/retry_budget_remaining + SetInRetry/SetRetryBudget.
- `internal/store/robot_store.go` — `UpdateLastError`.
- `internal/trading_robot/supervisor/supervisor_wiring.go`, `internal/di/…` — проводка stableTTL/UpdateLastError.
- `internal/di/robot_process.go`, `internal/trading_robot/supervisor/supervisor.go` — лог `last_error`.
Не трогать:
- `internal/monitoring/health_registry.go` — без изменений (readyz не гейтится роботами).
- Брокерские клиенты, `engine.go`/`startup_retry.go` — движковый ретрай вне ядра t-37.
- Семантика не-аварийных термов (`stopped`/`last_day`/`lease_lost`), `run_manager.go` — не меняются.
