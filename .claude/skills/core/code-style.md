# Core skill: Code style & patterns
_Для AI-агента. Обновлено: 2026-10-02 (t-63: consumer interfaces и identity errors)._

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
Сохраняй классификацию sentinel/typed errors через `errors.Is/As`; wrapping не должен терять причину.
Identity/scope/content/legacy refusal из `internal/types/account_identity.go` не превращай в retryable сбой БД.

## Интерфейсы
Узкие интерфейсы определяются у потребителя; store реализует их методами конкретных структур.
Пример: `orderStore` в `internal/trading_robot/executor/executor.go`; tests используют fakes/gomock.

## Context
Контекст передаётся первым параметром во всех методах store и collector:
```go
func (s *Store) GetMomentumKoefs(ctx context.Context, ticker string) ([]*MomentumKoefs, error)
func Collect(ctx context.Context, securityType exporter.SecurityType, ticker string, from, to time.Time, priceChan chan<- []*store.Price1m) error
```

## Именование
- Типы: `CamelCase` (MomentumKoefs, Price1m, PriceCandle)
- Переменные: `CamelCase`, иногда `snake_case` в SQL (ticker, datetime)
- Интерфейсы: consumer-side, только требуемые потребителю методы
- Константы: `CamelCase` в group const, `UPPER_SNAKE` для значений

## Запрещённые подходы
- Терять причину ошибки при добавлении контекста; специальные sentinel contracts сохранять
- Использовать глобальные переменные для конфигурации
- Хардкодить credentials в коде (FinamToken в consts.go — временно)

## Кодогенерация
- Используется targeted `mockgen`, например для `order_management.OrderPlacer`.
- Source, команда и output должны быть разрешены task artifacts; правила — [[testing]].
- `make generate` запрещён; наличие `go:generate` само по себе не разрешает запуск.

## Линтер
Не обнаружен (нет .golangci.yml)
