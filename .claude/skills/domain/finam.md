# Domain skill: Finam API

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [market-data/r01](../../../spec/contracts/market-data/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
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
- Scanner: internal/finam/scanner/
- Клиент (gRPC, потоковые свечи, latest_candles_provider): internal/finam/client/ (services.go, latest_candles_provider.go)
- Точки входа: cmd/finam/export_* (export_target_ticker, export_daily_prices_for_target_ticker,
  export_daily_prices_for_list_tickers, export_list_tickers) + check_shares_for_finam_code
- Потребители вне finam: internal/collector/collector.go (Collect через downloader),
  internal/price/provider/adapter.go и latest_candles_provider.go (транспорт робота)

## Грабли
- Токен и EM-коды — хардкод в consts.go
- Нет rate limiting — возможны 429 ошибки
- Данные приходят как TXT/CSV — нужен парсинг