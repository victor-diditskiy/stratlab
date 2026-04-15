# Domain skill: Finam API
_Для AI-агента. Обновлено: 2026-04-08_

## Суть домена
Скачивание исторических данных акций с Finam (finam.ru/export).

## Внешняя зависимость
- Finam Export API: https://export.finam.ru/export9.out
- Требует токен (FinamToken в consts.go)
- Требует EM-код для каждого тикера (FinamEM map в consts.go)

## Как работает
```go
func DownloadData(ticker string, from, to time.Time) ([]byte, error) {
    em, ok := consts.FinamEM[ticker]
    if !ok {
        return nil, errors.Wrapf(UndefinedTicker, "failed to find ticker %s", ticker)
    }
    finamURL := fmt.Sprintf("%s?%s&%s&em=%d&token=%s", ...)
    resp, err := http.Get(finamURL)
    // ...
}
```

## Поддерживаемые тикеры
- ~300 тикеров в FinamEM map (SBER, LKOH, GAZP, и др.)
- Список активных тикеров в Tickers слайсе (consts.go)

## Где живёт код
- Downloader: internal/finam/downloader/downloader.go
- Константы: internal/consts/consts.go
- Экспортёр: internal/finam/exporter/exporter.go
- Точка входа: cmd/finam/download_ticker_history/main.go

## Грабли
- Токен и EM-коды — хардкод в consts.go
- Нет rate limiting — возможны 429 ошибки
- Данные приходят как TXT/CSV — нужен парсинг