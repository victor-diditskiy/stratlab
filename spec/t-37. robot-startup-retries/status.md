# Статус t-37 (robot-startup-retries)

Статус: РЕАЛИЗОВАНО (Step 5 done). Переход к Step 6 (финальная верификация) — по подтверждению.

## Задачи и статус

| Задача | Статус | Артефакт |
|---|---|---|
| task-1.1 config RestartStableTTL | DONE | internal/config/supervisor.go |
| task-1.2 config unit | DONE | internal/config/supervisor_test.go |
| task-2.1 store UpdateLastError | DONE | internal/store/robot_store.go |
| task-2.2 store integration | DONE | internal/store/robot_store_update_last_error_test.go |
| task-2.3 RobotService+интерфейс+фейки | DONE | robot_service.go, supervisor.go, supervisor_test.go |
| task-3.1 метрики gauge+интерфейс+ClearRobot | DONE | supervisor_metrics.go, supervisor.go, controlplane_metrics_test.go |
| task-3.2 метрики unit | DONE | supervisor_metrics_test.go |
| task-3.3 readyz-регрессия (health не меняется) | DONE | health_registry_test.go |
| task-4.1 backoff ResetConsecutive/Remaining | DONE | backoff.go |
| task-4.2 backoff unit | DONE | backoff_test.go |
| task-5.1 дефер MarkError + общий хелпер | DONE | supervisor.go |
| task-5.2 lastCrash/T + RestartStableTTL deps | DONE | supervisor.go |
| task-5.3 пересчёт gauge per-тик | DONE | supervisor.go |
| task-5.4 лог last_error | DONE | supervisor.go, di/robot_process.go |
| task-5.5 unit супервизора t-37 | DONE | supervisor_test.go |
| task-6.1 проводка RestartStableTTL | DONE | supervisor_wiring.go |
| task-6.2 сборка/тесты/сверка AC | DONE | — |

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
