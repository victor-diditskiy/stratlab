# Domain skill: MOEX API
_Для AI-агента. Обновлено: 2026-04-08_

## Суть домена
Скачивание исторических данных акций и фьючерсов с Московской биржи (moex.com).

## Внешняя зависимость
- MOEX ISS API: http://iss.moex.com/iss/engines/{engine}/markets/{market}/securities/{ticker}/candles.json
- Бесплатный, без токена
- Параметры: engine (stock/futures), market (shares/forts), interval (1=1мин, 24=1день)

## Как работает
```go
func requestPrices(securityType exporter.SecurityType, ticker string, date string, offset int) ([]*store.Price1m, error) {
    moexRes, err := exporter.ExportData(securityType, ticker, date, offset)
    // Парсинг JSON ответа
    for _, datum := range moexRes.Candles.Data {
        price, err := parser.ParseMoexRow(ticker, datum.([]interface{}))
        // ...
    }
}
```

## Типы ценных бумаг
- Shares (акции): engine=stock, market=shares
- Futures (фьючерсы): engine=futures, market=forts

## Где живёт код
- Collector: internal/moex/collector/collector.go
- Exporter: internal/moex/exporter/exporter.go
- Parser: internal/moex/parser/parser.go
- Точки входа: cmd/moex/download_*.go

## Грабли
- Пагинация через offset (параметр start в URL)
- Batch = 500 записей (MoexEntriesBatch)
- Retry до 10 раз при ошибках
- Пропускать дубликаты по datetime