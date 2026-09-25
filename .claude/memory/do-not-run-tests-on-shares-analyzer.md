---
name: do-not-run-tests-on-shares-analyzer
description: ЗАПРЕЩЕНО запускать интеграционные тесты на shares_analyzer; только shares_analyzer_test
type: feedback
---

# ЗАПРЕЩЕНО запускать тесты на shares_analyzer

**Никогда не выполняй интеграционные go-тесты (store/../../`*_integration_test.go`, db_integration и т.п.)
с `TEST_DATABASE_URL` на `shares_analyzer`.**

`shares_analyzer` — рабочая БД бектестов/данных (deals, reports, trading_system_executions, position_events,
цены). Интеграционные тесты пишут и удаляют реальные строки: cleanup хелпера `setupRobotInfraTestDB`
(`.claude/../internal/store/robot_infra_store_test.go`) делает `DELETE FROM robots` по ВСЕМ строкам, каскадом
снося `robot_runs`/`finam_positions`/`finam_orders`, и `TestDB_*` в position тоже выполняют DELETE. Запуск на
`shares_analyzer` = уничтожение данных.

**Правильно:** интеграционные тесты — только на тестовой БД **`shares_analyzer_test`** (или иной явно
выделенной). Перед запуском проверь, что `TEST_DATABASE_URL` указывает на тестовую БД, а не на `shares_analyzer`.

**Enforcement в коде (реализовано):** интеграционные хелперы получают DSN ТОЛЬКО через
`internal/testdb.URL(t)` — fail-fast: `t.Skip` при пустой переменной, `t.Fatal` (до подключения) при
`shares_analyzer` или БД без суффикса `_test`. Хелперы охвачены: все store `setup*TestDB`,
`position/db_integration_test.setupDBTestDB`, `trading_robot/robot_lifecycle_test.setupLifecycleTestDB`,
api/monitoring/trading_dates; `trading_system/test_helper.go` — inline-гардом (production-файл, без `testing`).
Не вводи новые `os.Getenv("TEST_DATABASE_URL")` — используй `testdb.URL(t)`.

**Проверки перед запуском** (в любом порядке/по наличию):
- `grep -n 'TEST_DATABASE_URL|shares_analyzer'` по скиллу `core/testing.md`, `CLAUDE.md`, `Makefile` — убедиться,
  что целевая БД тестовая.
- `psql -h localhost -p 5432 -d postgres -c '\l'` — подтвердить имя БД перед установкой переменной.

Правильные команды:
```bash
export TEST_DATABASE_URL="postgresql://localhost:5432/shares_analyzer_test?sslmode=disable"
go test ./internal/store/... ./internal/trading_robot/position/ -run 'TestDB_|TestPositionStore_'
```

**Почему (контекст, 2026-09-16):** был прогон на `shares_analyzer` (см. t-43); на тот момент `robots/
positions/orders/runs` оказались 0, но риск реального удаления данных бектестов недопустим.

Примеры связанных instruction: [[dont-do-make-generate]] (аналогичный жесткий запрет на разрушающее действие).
