# Каталог метрик finam-downloader

Единый справочник метрик процесса (prometheus). Группы соответствуют requirements t-26.
`job = "finam-downloader"`.

## Схема нейминга (требования t-26, блок M)
- Префикс **`trading_`** у всех метрик домена.
- **`trading_robot_*`** — per-robot метрики (есть лейбл `{robot}`), единственное число.
- **`trading_robots_*` / `trading_runs_*`** — агрегаты популяции (gauge `{status}`, без лейбла robot).
- **`_total` — только на counters**; **`_seconds`** — на длительностях; **`_status{status}`** — распределение.
- Полная унификация включает ренейм уже эмиттящихся метрик (стек строится заново в t-26).

## G1. Реестр и учёт роботов (БД-gauge, на скрейп — есть)
| Метрика | Тип | Лейблы | Значение |
|---|---|---|---|
| `trading_robots_status` | gauge | `status` | число роботов по статусу |
| `trading_robots` | gauge | — | всего зарегистрировано роботов |
| `trading_robots_open_positions` | gauge | — | открытых позиций |
| `trading_robots_closed_positions` | gauge | — | закрытых позиций |
| `trading_runs_status` | gauge | `status` | запуски по статусу (текущее; сумма = всего) |
| `trading_runs_errored` | gauge | — | запуски в состоянии crashed |

## G2. Путь сделки (сигналы/исполнение; `robot`-лейбл = M2)
| Метрика | Тип | Лейблы |
|---|---|---|
| `trading_signal_published_total` | counter | `robot,symbol` |
| `trading_signal_rejected_total` | counter | `robot,symbol,reason` |
| `trading_execution_requests_total` | counter | `robot,symbol` |
| `trading_execution_success_total` | counter | `robot,symbol` |
| `trading_execution_failure_total` | counter | `robot,symbol` |
| `trading_order_place_duration_seconds` | histogram | `robot` |
| `trading_position_restore_duration_seconds` | histogram | `robot` |

## G3. Async-слой робота (есть)
| Метрика | Тип | Лейблы |
|---|---|---|
| `trading_async_queue_depth` | gauge | `robot` |
| `trading_async_in_flight` | gauge | `robot` |
| `trading_async_hold` | gauge | `robot` |
| `trading_async_applied_total` | counter | `robot` |
| `trading_async_worker_duration_seconds` | histogram | `robot` |
| `trading_robot_errored_total` | counter | `robot` |

## G4. Control-plane супервизора (новые, `trading_*`)
| Метрика | Тип | Лейблы |
|---|---|---|
| `trading_reconcile_runs_total` | counter | `result` (success/error) |
| `trading_reconcile_duration_seconds` | histogram | `result` |
| `trading_reconcile_errors_total` | counter | — |
| `trading_robot_desired_running` | gauge | `robot` (из БД ListRunning) |
| `trading_robot_active` | gauge | `robot` (реестр активных) |
| `trading_robot_start_attempts_total` | counter | — |
| `trading_robot_start_errors_total` | counter | `robot,reason` |
| `trading_robot_stop_total` | counter | `robot,reason` |
| `trading_robot_crash_total` | counter | `robot,reason` |
| `trading_robot_restart_total` | counter | — |
| `trading_robot_restart_backoff_seconds` | gauge | `robot` |
| `trading_robot_c4_rejected_total` | counter | `robot,symbol` |

## G5. Ценовой слой (новые, провайдер)
| Метрика | Тип | Лейблы |
|---|---|---|
| `trading_price_stream_lost_total` | counter | `robot,symbol` |
| `trading_price_stream_reconnected_total` | counter | `robot,symbol` |
| `trading_price_stream_reconnect_exhausted_total` | counter | `robot,symbol` |

## G6. Здоровье/готовность (новые)
| Метрика | Тип | Лейблы | Примечание |
|---|---|---|---|
| `trading_robot_up` | gauge | `robot` | liveness: фаза running/stopping, в реестре |
| `trading_robot_ready` | gauge | `robot` | readiness: способен работать |
| `trading_robot_price_staleness_seconds` | gauge | `robot,symbol` | staleness в торговую сессию |

## G7. Паники/recovery (новые)
| Метрика | Тип | Лейблы |
|---|---|---|
| `trading_robot_panic_total` | counter | `robot` |
| `trading_shared_panic_total` | counter | `component` |

## G8. Учёт запусков RunManager (новые)
| Метрика | Тип | Лейблы |
|---|---|---|
| `trading_runs_active` | gauge | `status` |
| `trading_runs_finished_total` | counter | `status,exit_reason` |

## I. Доступность источника (новые)
| Метрика | Тип | Лейблы | Примечание |
|---|---|---|---|
| `trading_db_up` | gauge | — | 1 — БД жива; 0 — БД недоступна на Collect/ping |
| `trading_collect_errors_total` | counter | — | ошибки сбора БД-gauge'ов |

## Авто (client_golang)
- `go_*` (GC/goroutines/heap), `process_*` (CPU/RSS/FD), `promhttp_*`.
- `up{job="finam-downloader"}` — доступность скрейп-таргета.
