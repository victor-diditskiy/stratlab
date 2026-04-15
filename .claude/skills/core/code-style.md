# Core skill: Code style & patterns
_Для AI-агента. Обновлено: 2026-04-07_

## Версия Go и ключевые зависимости
Go 1.23.10
- github.com/pkg/errors — обработка ошибок
- github.com/lib/pq — PostgreSQL драйвер
- github.com/Masterminds/squirrel — SQL builder

## Структура пакетов
```
/cmd/           — точки входа (finam/*, moex/*, momentum/*)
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

## Обработка ошибок
Sentinel errors + wrapping через `pkg/errors`:
```go
var UndefinedTicker = errors.New("undefined ticker")

func DownloadData(ticker string, from, to time.Time) ([]byte, error) {
    // ...
    if !ok {
        return nil, errors.Wrapf(UndefinedTicker, "failed to find ticker %s at FinamEM map", ticker)
    }
    // ...
    if err != nil {
        return nil, errors.Wrap(err, "failed to export data")
    }
}
```
// Антипаттерн: возвращать ошибки без контекста (`return nil, err`)

## Интерфейсы
Интерфейсы не вынесены в отдельный пакет — определяются там же где используются:
- В `store/store.go` — методы на структуре `Store`
- Пример: `GetMomentumKoefs(ctx context.Context, ticker string) ([]*MomentumKoefs, error)`

## Context
Контекст передаётся первым параметром во всех методах store и collector:
```go
func (s *Store) GetMomentumKoefs(ctx context.Context, ticker string) ([]*MomentumKoefs, error)
func Collect(ctx context.Context, securityType exporter.SecurityType, ticker string, from, to time.Time, priceChan chan<- []*store.Price1m) error
```

## Именование
- Типы: `CamelCase` (MomentumKoefs, Price1m, PriceCandle)
- Переменные: `CamelCase`, иногда `snake_case` в SQL (ticker, datetime)
- Интерфейсы: не используются явно, методы на конкретных типах
- Константы: `CamelCase` в group const, `UPPER_SNAKE` для значений

## Запрещённые подходы
- Возвращать голый `err` без контекста — всегда wrap
- Использовать глобальные переменные для конфигурации
- Хардкодить credentials в коде (FinamToken в consts.go — временно)

## Кодогенерация (отсутствует)
- Нет wire/gen
- Нет mockgen
- Нет protoc

## Линтер
Не обнаружен (нет .golangci.yml)