# CLAUDE.md

## Язык
Файлы, комментарии, отчёты — русский. Код (переменные, функции, пакеты) — английский.

## Сервис
Название: finam-downloader
Один микросервис. Задачи в рамках этого репо.

## Стек
- Go 1.23.10
- PostgreSQL (хранение цен, momentum-данных)
- goose (миграции)
- pkg/errors (обработка ошибок)

## Структура
```
/cmd/           — точки входа
/internal/
  /collector/   — сбор данных с внешних сервисов
  /consts/      — константы и маппинги
  /finam/       — работа с Finam API
  /moex/        — работа с MOEX API
  /price/       — преобразование цен
  /saver/       — сохранение в файлы
  /store/       — работа с БД (сущности, repository)
  /types/       — типы данных
```

## Skills
| Когда                     | Файл |
|---------------------------|-----|
| Всегда                    | .claude/skills/core/code-style.md |
| Всегда                    | .claude/skills/core/skeleton.md |
| Тесты                     | .claude/skills/core/testing.md |
| Логгер (zap, порядок полей) | .claude/skills/core/logger.md |
| CI/деплой                 | .claude/skills/core/build-infra.md |
| Анализ и исполнение задач | .claude/skills/core/task-analysis.md |
| Хранение данных           | .claude/skills/domain/store.md |
| Finam API                 | .claude/skills/domain/finam.md |
| MOEX API                  | .claude/skills/domain/moex.md |
| Momentum стратегия        | .claude/skills/domain/momentum.md |
| Стратегия робота (T-20/21) | .claude/skills/domain/trading-strategy.md |
| Исполнитель заявок (T-22)  | .claude/skills/domain/trading-executor.md |
| Книга позиций (T-22/23)    | .claude/skills/domain/trading-position.md |
| Async-доставка (T-22)      | .claude/skills/domain/async-bus.md |

## Контекст: экономия
Читай только skills нужные для текущей задачи.
Сброс контекста: CLAUDE.md → skills задачи → plan.yaml → status.md

## Внешние зависимости
- Finam Export API — исторические данные акций
- MOEX ISS API — данные акций и фьючерсов
- PostgreSQL — хранение данных