# Core skill: Project skeleton
_Для AI-агента. Обновлено: 2026-09-12_

## Точки входа (cmd/)

Актуальная структура (после рефакторингов T-21…T-32; команды `finam/download_*` и
`moex/download_*` удалены, экспорт переехал в export-команды):

| Команда | Назначение |
|---------|------------|
| finam/export_target_ticker | Экспорт цен целевого тикера с Finam |
| finam/export_daily_prices_for_target_ticker | Дневные цены целевого тикера |
| finam/export_daily_prices_for_list_tickers | Дневные цены списка тикеров |
| finam/export_list_tickers | Экспорт списка тикеров |
| finam/check_shares_for_finam_code | Проверка соответствия тикеров EM-кодам Finam |
| moex/candles_counter | Подсчёт свечей |
| moex/export_contecanated_futures_history | Экспорт склеенных (union) фьючерсов |
| momentum/classic | Расчёт momentum стратегии |
| app/matador | Консольное TUI-приложение (загрузка цен, SMA, дивиденды) |
| app/scenario | Прогон сценариев ТС |
| app/trading_system/{momentum,futures/*, fund_index, div_farming*}| Запуск отдельных ТС |
| app/feature_importance/{malaschitz,wlattner} | Анализ важности признаков |
| api | HTTP API |
| trading_robot | Мульти-робот с супервизором (реальная торговля) |
| trading_robot_deprecated | Устаревший односимвольный вариант |
| strategy_comparison_tests/* | Сверка бектестов со стратегией робота |

## Типичный паттерн cmd/*
```go
func main() {
    ctx := context.Background()
    db, err := sql.Open("postgres", "postgresql://...")
    // Инициализация store
    // Вызов логики из collector
    // Сохранение через store
}
```

## Типичный паттерн collector
```go
func Collect(ctx context.Context, ...) error {
    // Цикл по датам/страницам
    // Запрос к внешнему API
    // Парсинг ответа
    // Отправка в канал или сохранение
}
```

## Типичный паттерн store
```go
type Store struct { db *sql.DB }

func (s *Store) GetSomething(ctx context.Context, ...) ([]*Something, error)
func (s *Store) SaveSomething(ctx context.Context, ...) error
```

## Запуск локально
```bash
go run cmd/app/matador/main.go        # консольное TUI-приложение
go run cmd/trading_robot/main.go      # торговый робот
go run cmd/api/main.go                # HTTP API
```

## Аргументы
Большинство cmd принимают даты и тикеры через переменные в коде (хардкод).