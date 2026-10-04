# Статус t-37 (robot-startup-retries)

Статус: `COMPLETE`. Итоговая приёмка: `PASS`; задача закрыта и архивирована 2026-09-30
по запросу пользователя. Все 17 задач шести фаз завершены.

## Закрытие и архивирование — 2026-09-30

Каталог: `spec/archive/t-37. robot-startup-retries/`.
`final-verification.md` подтверждает соответствие R1–R11 и всем AC, включая
пост-верификационные правки B1/B2/B3/B5. Прежняя запись об ожидании Step 6
устарела; открытых доработок t-37 нет. Checkpoint фазы 6 принят запросом на закрытие.

Повторная проверка перед архивированием:

- PASS: `go test -race ./internal/trading_robot/... ./internal/events/... ./internal/config/... ./internal/monitoring/... ./internal/di/...`.
- PASS: `go build ./internal/config/... ./internal/store/... ./internal/monitoring/... ./internal/trading_robot/... ./internal/di/... ./cmd/trading_robot/...`.
- PASS: `go vet ./internal/config/... ./internal/monitoring/... ./internal/trading_robot/supervisor/...`.
- PASS: `git diff --check`.
- Интеграционные тесты БД в этом прогоне пропущены (`TEST_DATABASE_URL` явно отключён).
  Успешный прогон `UpdateLastError` на `shares_analyzer_test` зафиксирован в
  `checkpoint_phase-6.yaml` и `final-verification.md`; повторно он не выполнялся.
- Общие `go build ./...` и `go vet ./...` повторно не запускались; ранее зафиксированные
  несвязанные ошибки вне области t-37 не считаются устранёнными.

По флоу `.claude/promts/skill-builder/sb-update.md` обновлён скил
`.claude/skills/domain/robot-supervisor.md`: единый бюджет, отложенный `MarkError`,
дозаправка без сброса шага, очистка retry gauge и граница persistence
(AC-HAPPY.1–8, AC-EDGE.5/7).
Отложенные G-1/G-8(a) и продолжение по desired/observed зарегистрированы в
`spec/upcoming_backlog.md`; актуальные задачи продолжения — t-55/t-57.

## Задачи и статус

| Задача | Статус | Артефакт |
|---|---|---|
| task-1.1 config RestartStableTTL | COMPLETE | internal/config/supervisor.go |
| task-1.2 config unit | COMPLETE | internal/config/supervisor_test.go |
| task-2.1 store UpdateLastError | COMPLETE | internal/store/robot_store.go |
| task-2.2 store integration | COMPLETE | internal/store/robot_store_update_last_error_test.go |
| task-2.3 RobotService+интерфейс+фейки | COMPLETE | robot_service.go, supervisor.go, supervisor_test.go |
| task-3.1 метрики gauge+интерфейс+ClearRobot | COMPLETE | supervisor_metrics.go, supervisor.go, controlplane_metrics_test.go |
| task-3.2 метрики unit | COMPLETE | supervisor_metrics_test.go |
| task-3.3 readyz-регрессия (health не меняется) | COMPLETE | health_registry_test.go |
| task-4.1 backoff ResetConsecutive/Remaining | COMPLETE | backoff.go |
| task-4.2 backoff unit | COMPLETE | backoff_test.go |
| task-5.1 дефер MarkError + общий хелпер | COMPLETE | supervisor.go |
| task-5.2 lastCrash/T + RestartStableTTL deps | COMPLETE | supervisor.go |
| task-5.3 пересчёт gauge per-тик | COMPLETE | supervisor.go |
| task-5.4 лог last_error | COMPLETE | supervisor.go, di/robot_process.go |
| task-5.5 unit супервизора t-37 | COMPLETE | supervisor_test.go |
| task-6.1 проводка RestartStableTTL | COMPLETE | supervisor_wiring.go |
| task-6.2 сборка/тесты/сверка AC | COMPLETE | — |

## Сверка AC (task-6.2)

Все AC имеют покрытие тестами (supervisor unit / monitoring unit / store integration / health regression):
- AC-HAPPY.1-7 — supervisor_test.go + supervisor_metrics_test.go
- AC-HAPPY.8 — health_registry_test.go (readyz не гейтится)
- AC-HAPPY.9 / AC-ERR.4 — лог last_error (zap.Stringp) в reconcile и seed
- AC-EDGE.1-8 — supervisor_test.go (T-дозаправка, N=0, stopped/last_day, lease_lost, ручной стоп, J.30, хронический)
- AC-ERR.1 / AC-ERR.2 — фейки с принудительными сбоями MarkError/UpdateLastError → Warn, процесс жив
- AC-ERR.3 — owner-guard (существующая регрессия t-30)

## Прогоны
- `go test -race ./internal/trading_robot/... ./internal/events/... ./internal/config/... ./internal/monitoring/...` — ok
- `go test ./internal/di/...` — ok
- `go test ./internal/store/... -run UpdateLastError` (shares_analyzer_test) — ok
- `go build ./internal/{config,store,monitoring,trading_robot,di}/... ./cmd/trading_robot/...` — ok

Примечание: предсуществующие поломки сборки `internal/trengin/...` и
`internal/trading_system/backtests/fund/index_outsiders` (вне скоупа t-37, незакоммиченные директории) не затрагиваются.
