# Core skill: Сборка и инфраструктура
_Для AI-агента. Обновлено: 2026-04-08_

## Ключевые команды
```bash
# Сборка
go build ./cmd/finam/...
go build ./cmd/moex/...
go build ./cmd/momentum/...

# Тесты
export TEST_DATABASE_URL="postgresql://localhost:5432/shares_analyzer?sslmode=disable"
go test ./internal/store/... -v
```

## Кодогенерация
Отсутствует — нет wire, mockgen, protoc.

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

# Запустить команду
go run cmd/finam/download_ticker_history/main.go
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

## CI/CD
Не настроен — нет GitHub Actions, GitLab CI.

## Что НЕЛЬЗЯ делать
- Менять connstring не меняя переменные в cmd/* — при next pull сломается
- Добавлять зависимости без проверки go mod tidy