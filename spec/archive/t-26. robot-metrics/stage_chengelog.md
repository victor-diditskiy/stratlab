# stage_changelog — t-26. robot-metrics

Отслеживание прогресса по этапам флоу `task_flow.md`.

Задача: наблюдаемость роботов — метрики (с атрибуцией robotID) и хелсчеки (liveness/readiness).

> Примечание: часть работы уже закоммичена в `f57be75` («[monitoring] feat: метрики торгового пути
> и dedup async-bus (t-26)»). Это учитываю при формировании документации.

| # | Этап | Статус | Примечания |
|---|------|--------|------------|
| 1 | Определение этапа / выбор задачи | ✅ | Выбрана t-26 из spec/ |
| 2.1 | 00 — proposal → requirements | ✅ | requirements.md создан (4 уточнения); proposal дополнен §10 (стек Prometheus/Grafana, docker-compose, dashboards-as-code, перечень метрик, gap-анализ) |
| 2.2 | 01 — requirements → acceptance criteria | ✅ | acceptance_criteria.md создан (11 HAPPY, 5 EDGE, 3 ERR) + критический разбор: добавлены AC-HAPPY.12–16, AC-EDGE.6, AC-ERR.4; имена нормализованы под trading_* |
| 2.2b | Разбор/доработка (по запросу) | ✅ | requirements блоки I–L (db_up, liveness up, runs_active, чистка лейблов, алерты, справочник); alerts.yml, METRICS.md, Make-таргеты, дашборды приведены к trading_* |
| 2.2c | Унификация нейминга (по запросу) | ✅ | решение «полная унификация»; блок M требований (правила+карта ренейма); signals_*/execution_*/async_robot_*/durations/trading_robot_runs_*→trading_* применены к требованиям, AC, proposal, METRICS.md, дашбордам, alerts.yml; gauge'ы без _total |
| 2.3 | 02 — architect constraints | ✅ | constraints.md создан (структура/компоненты/тесты/область изменений; gateway-условие: сначала 03+04) |
| 3 | 03 — verification | ✅ | verification.md создан; добавлен AC-HAPPY.17 (K/L), нумерация AC-EDGE упорядочена; статус «ГОТОВО К РЕАЛИЗАЦИИ» |
| 4 | 04 — task list (план) | ✅ | plan.yaml создан (9 фаз: health-конфиг → M2/унификация → control-plane → цены → паники → runs/db_up → HealthRegistry+staleness → HTTP-хелсчеки → observability as-code) |
| 5 | 05 — реализация | ✅ | phase-1 ✅ + phase-2 ✅ (M2: robotID-атрибуция + унификация trading_*) + phase-3 ✅ (control-plane супервизора) + phase-4 ✅ (ценовые метрики) + phase-5 ✅ (счётчики паник: trading_robot_panic_total{robot} + trading_shared_panic_total{component}; лог со стеком zap.Bool('panic',true)) + phase-6 ✅ (RunManager trading_runs_active/finished_total + trading_db_up/collect_errors в Collect) + phase-7 ✅ (HealthRegistry + up/ready + staleness по календарю с sessionizer) + phase-8 ✅ (HTTP-хелсчеки /healthz /readyz /health/robots в том же mux, что и /metrics; httptest) + phase-9 ✅ (alerts.yml по K.31, METRICS.md полный каталог — двусторонняя сверка с кодом, review compose/dashboards). Чекпоинты phase-5..9.yam |
| 6 | 06 — финальная верификация | ✅ | final-verification.md создан: сверка кода с proposal/requirements/AC/constraints по всем 21 AC (11 HAPPY + 6 EDGE + 4 ERR) — все ✅; go build+test+vet по пакетам t-26 зелёные; YAML/JSON observability валидны; METRICS.md ↔ код двусторонне сверен; alerts.yml покрывает K.31. Ручной compose-smoke (HAPPY.11/ERR.3) на хосте с docker — на сопровождении |
| 7 | 07 — доработки | ✅ (N/A) | fixes-and-updates.md не создавался: финальная верификация (шаг 6) не выявила проблем (все 21 AC ✅). По флоу шаг 7 блокирован отсутствием входного файла; задача закрыта по решению пользователя «заверши задачу». Единственный открытый пункт — ручной compose-smoke (AC-HAPPY.11/ERR.3) на хосте с docker при развёртывании |
| Итог | — | ✅ | t-26 завершена: 9 фаз реализованы, чекпоинты phase-1..9 DONE, final-verification.md «ПРОЙДЕНО», журнал закрыт. Готово к коммиту (кроме ручного compose-smoke на сопровождении) |

