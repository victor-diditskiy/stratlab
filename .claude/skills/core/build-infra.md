# Core skill: Сборка и инфраструктура
_Для AI-агента. Обновлено: 2026-09-12_

## Ключевые команды
```bash
# Сборка
go build ./...
# или по группам
go build ./cmd/finam/...
go build ./cmd/moex/... ./cmd/momentum/...
go build ./cmd/trading_robot/... ./internal/trading_robot/...

# Тесты
go test ./internal/store/... -v        # требует TEST_DATABASE_URL
go test ./internal/trading_robot/... ./internal/events/...   # юнит на фейках
go test -race ./internal/trading_robot/...
```

## Кодогенерация
**mockgen (gomock) есть.** Моки генерируются через `go:generate` и собираются командой
`make mock` (алиас `make generate`); результат — в `<package>/mocks/` (см. `internal/mocks`,
`internal/price/gluer/mocks`, `internal/dividend/planner/mocks`, `internal/trading_system/mocks`).
wire/protoc — нет.

## Makefile: основные цели
```bash
make mock                 # генерация gomock-моков
make create-migration NAME=...   # новая goose-миграция
make migrate-up / migrate-down
make test-db-create / test-db-drop / test-db-migrate-up / test-db-reset
make swagger / swagger-ui        # генерация swagger-документации и UI (cmd/api)
make observability-up / -down / -logs   # локальный observability-стек (deploy/observability)
```

## Конфигурация
Подключение к БД хардкодится в cmd:
```go
sql.Open("postgres", "postgresql://localhost:5432/shares_analyzer?sslmode=disable")
```

## Локальный запуск
```bash
# Поднять PostgreSQL
docker run -d -p 5432:5432 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=shares_analyzer postgres:15

# Применить миграции
make migrate-up

# Запустить команду (примеры)
go run cmd/app/matador/main.go
go run cmd/trading_robot/main.go
```

## Миграции БД
```bash
# Создать миграцию
make create-migration NAME=add_users_table

# Применить
make migrate-up

# Откатить
make migrate-down
```
Инструмент: goose. Миграции в ./migrations/

## Наблюдаемость (deploy/observability)
- `deploy/observability/` — локальный стэк (метрики/алерты поверх `internal/monitoring`).
- Запуск: `make observability-up`, остановка `make observability-down`, логи `make observability-logs`.

## CI/CD
Не настроен — нет GitHub Actions, GitLab CI (в репо только Makefile-таргеты и deploy/).

## Что НЕЛЬЗЯ делать
- Менять connstring не меняя переменные в cmd/* — при next pull сломается
- Добавлять зависимости без проверки go mod tidy