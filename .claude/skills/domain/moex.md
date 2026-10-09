# Domain skill: MOEX API

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [reference-data/r01](../../../spec/contracts/reference-data/r01.md), [market-data/r01](../../../spec/contracts/market-data/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-09-12_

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
- Exporter: internal/moex/exporter/exporter.go (`SecurityType`, `ExportData`, мок `internal/moex/exporter/mock`)
- Parser: internal/moex/parser/parser.go (`ParseMoexRow`)
- Потребители (пакет `internal/moex/collector` удалён при рефакторинге):
  - загрузка цен: internal/price/loader/loader.go, internal/price/provider/provider.go (+ converter.go)
  - TUI: internal/console/matador/* (imports internal/moex)
  - специфичные команды: cmd/moex/candles_counter, cmd/moex/export_contecanated_futures_history

## Грабли
- Пагинация через offset (параметр start в URL)
- Batch = 500 записей (MoexEntriesBatch)
- Retry до 10 раз при ошибках
- Пропускать дубликаты по datetime