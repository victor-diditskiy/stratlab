# CLAUDE.md

## Язык
Файлы, комментарии, отчёты — русский. Код (переменные, функции, пакеты) — английский.

## Сервис
Название: finam-downloader
Один микросервис. Задачи в рамках этого репо.

## Стек
- Go 1.23.10
- PostgreSQL (хранение цен, momentum-данных); **goose** (миграции); **lib/pq**, **squirrel** (БД)
- **pkg/errors** (обработка ошибок)
- **go.uber.org/zap** + **lumberjack.v2** (логирование, ротация); порядок полей — `orderedCore`
- **github.com/Ruvad39/go-finam-grpc + github.com/FinamWeb/finam-trade-api** (gRPC Trade API)
- **testify** + **gomock/mockgen** (тесты; моки — `make mock`), **bubbletea** (TUI), **shopspring/decimal**

## Структура
```
/cmd/                  — точки входа
  /api/                — HTTP API (swagger)
  /app/                — matador (TUI), scenario, запуск отдельных ТС
  /moex/, /finam/, /momentum/ — экспорт/расчёты
/internal/
  /collector/          — сбор данных (Finam Export HTTP)
  /consts/             — константы и маппинги
  /finam/              — Finam API: Export HTTP (downloader/exporter/scanner) + gRPC client (services)
  /moex/               — MOEX API (exporter/parser)
  /price/              — loader, candle_calculator, gluer, cache, provider (realtime + история)
  /events/             — async-bus и события торгового пути
  /di/                 — DI-контейнер API и бэктестов (factory.go)
  /store/              — БД (сущности, repository)
  /trading_system/     — ТС и бектесты (+ report, deals, indicators, strategy)
  /scenario/           — движок сценариев ТС
  /sma/, /momentum/, /dividend/ — расчёты и загрузка данных
  /console/            — TUI-экраны (matador: menu, sma, dividends, ...)
  /saver/, /types/, /config/, /trading_dates/, /tools/, /debug/, /tariff/, /trengin/
```

## Skills
| Когда                     | Файл |
|---------------------------|-----|
| Всегда; Go-код — также MCP gopls | .claude/skills/core/code-style.md |
| Всегда                    | .claude/skills/core/skeleton.md |
| Тесты                     | .claude/skills/core/testing.md |
| Логгер (zap, порядок полей) | .claude/skills/core/logger.md |
| CI/деплой                 | .claude/skills/core/build-infra.md |
| Анализ и исполнение задач | .claude/skills/core/task-analysis.md |
| Комит (разделение по задачам) | .claude/skills/core/git-commit.md |
| Ведение CHANGELOG при комите | .claude/skills/core/changelog.md |
| Хранение данных           | .claude/skills/domain/store.md |
| Finam Export API (HTTP)   | .claude/skills/domain/finam.md |
| Finam gRPC Trade API      | .claude/skills/domain/finam-grpc-client.md |
| MOEX API                  | .claude/skills/domain/moex.md |
| Momentum стратегия        | .claude/skills/domain/momentum.md |
| SMA                       | .claude/skills/domain/sma.md |
| Бектест ТС (TradingSystem) | .claude/skills/trading_system_backtest.md |
| Отчёты ТС                 | .claude/skills/domain/reports.md |
| Дивиденды                 | .claude/skills/domain/dividends.md |
| Консольное приложение (TUI) | .claude/skills/domain/console-app.md |
| Провайдер цен (T-25/29)     | .claude/skills/domain/price-provider.md |
| Детальное ревью постановки против кода | .agents/skills/spec-code-review/SKILL.md |
| Чтение основной БД после апрува в треде | .agents/skills/production-db-readonly/SKILL.md |

## Рабочий процесс и восстановление

Вход в работу и восстановление контекста — [AGENTS.md](AGENTS.md).
Выбор процесса — [spec/howto.md](spec/howto.md); отложенная работа — `spec/upcoming_backlog.md`.
Читай только skills затрагиваемых областей.

## Разработка (команды)
```bash
go build ./...                                  # сборка
go test ./internal/trading_system/... ./internal/price/provider/...  # юнит (фейки)
export TEST_DATABASE_URL="postgresql://localhost:5432/shares_analyzer_test?sslmode=disable"  # ⚠️ ТОЛЬКО тестовая БД, НИКОГДА shares_analyzer (данные бектестов!)
go test ./internal/store/...                    # интеграционные (реальная БД)
make mock                                       # генерация gomock-моков
make migrate-up / make create-migration NAME=...   # миграции (goose)
```
Бэктесты запускаются через `cmd/app/trading_system/*`.

## Внешние зависимости
- Finam Export API (HTTP) — исторические данные акций (бектест)
- Finam Trade API (gRPC) — исторические цены и справочник инструментов
- MOEX ISS API — данные акций и фьючерсов
- smart-lab.ru — дивиденды (парсер)
- PostgreSQL — хранение данных

## Навигация по постоянным обязательствам

[Карта доменов](spec/contracts/README.md) и [методика](spec/contracts/maintenance.md) применяются
выбранным flow; читать relevant skills по установленной области. Непокрытая обязанность сохраняет
прежние код/spec/docs-источники по переходному правилу. Появление карты не снимает прежние нормы.
