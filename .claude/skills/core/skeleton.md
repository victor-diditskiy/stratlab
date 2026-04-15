# Core skill: Project skeleton
_Для AI-агента. Обновлено: 2026-04-08_

## Точки входа (cmd/)

| Команда | Назначение |
|---------|------------|
| finam/download_ticker_history | Скачать историю тикера с Finam |
| finam/download_all_shares_history | Скачать историю всех акций |
| finam/export_* | Экспорт данных |
| moex/download_shares_price_history | Скачать цены акций MOEX |
| moex/download_futures_price_history | Скачать цены фьючерсов MOEX |
| moex/candles_counter | Подсчёт свечей |
| moex/export_contecanated_futures_history | Экспорт фьючерсов |
| momentum/classic | Расчёт momentum стратегии |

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
go run cmd/finam/download_ticker_history/main.go
```

## Аргументы
Большинство cmd принимают даты и тикеры через переменные в коде (хардкод).