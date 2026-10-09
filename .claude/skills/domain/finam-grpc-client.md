# Domain skill: finam-grpc-client (gRPC-клиент Finam Trade API)

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [broker-transport/r01](../../../spec/contracts/broker-transport/r01.md), [identity/r01](../../../spec/contracts/identity/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->
_Для AI-агента. Обновлено: 2026-09-12 (по коду: internal/finam/client, adapter, сборка в di)._

## Суть домена
Тонкая обёртка над **gRPC-клиентом Finam Trade API** (внешний пакет `github.com/Ruvad39/go-finam-grpc`):
сервисы MarketData/Orders/Assets/Account и «последние свечи». Здесь определяются **интерфейсы** сервисов,
которые потребляют движок, провайдеры и стратегии, + гомок-моки. Это транспорт торгового робота
(в отличие от `[[finam]]`, который про устаревший HTTP Export API для исторических данных бектеста).

Ключевое: реализация — конкретные gRPC-клиенты `finam.AssetServiceClient` и т.п. из внешнего пакета,
которые **удовлетворяют интерфейсам структурно** (без собственного кода реализации).

## Ключевые сущности (`internal/finam/client/services.go`)

```go
//go:generate mockgen -destination=mock/services_mock.go -package=mock -source=$GOFILE
```
Интерфейсы (реализации — `*finam.*ServiceClient` из go-finam-grpc):
- `MarketDataService` — `GetBars`, `GetHistoryBars(symbol, tf, start, end, limit)`, `GetLastQuote`,
  `GetLatestTrades`, `GetOrderBook`.
- `AccountService` — `GetAccount`, `GetTrades(acct, start, end, limit)`, `GetTransactions`.
- `AssetService` — `GetTime`, `GetExchanges`, `GetAssets`, `GetAsset`, `GetAssetParams`,
  `GetSchedule(symbol)` (расписание торгов — для staleness, см. [[robot-supervisor]]).
- `OrderService` — `GetOrders(acct)`, `GetOrder(acct, orderId)`, `CancelOrder`, `PlaceOrder(order)`,
  конструкторы заявок `NewBuyOrder/NewSellOrder/NewBuyLimitOrder/NewSellLimitOrder`.
- `LatestCandlesProvider` — провайдер последних свечей (прогрев движка).

## Реальный адаптер (`internal/price/provider/adapter.go`)
`RealClientAdapter` (создаётся `NewRealClientAdapter(client *finam.Client)`) — мост между внешним
`*finam.Client` и `store.PriceCandle`:
- `NewBarStreamWithChannel(ctx, symbol, timeframe)` → потоковые минус-свечи `finam.Bar → store.PriceCandle`.
- `GetBars` / `GetHistoryBars` (авто-разбиение периода под ограничение глубины).
- `GetLastQuote`, `GetOrderBook`.
- Конвертации: `toStoreTimeframe` (Finam TF → `store.Timeframe`), `normalizeTicker`
  (`"SBER@MISX"` → `"SBER"`), `newPriceCandle` — ликвидность (оборот ₽) ≈ `close × vol`.

`internal/price/provider/latest_candles_provider.go` — отдельный провайдер последних свечей
(`NewLatestCandlesProvider(adapter)`).

## Сборка и аутентификация (`internal/di/factory.go`)
```go
finamClient, err := finam.NewClient(context.Background(), apiKey) // apiKey = os.Getenv("FINAM_API_KEY")
finamClient.NewAccountServiceClient()
clientAdapter         := provider.NewRealClientAdapter(finamClient)
latestCandlesProvider := provider.NewLatestCandlesProvider(clientAdapter)
realTimeCandlesProvider := provider.NewRealtimePriceCandleProvider(clientAdapter)
orderStreamProvider   := order_stream.NewOrderStreamProvider(order_stream.NewRealOrderStreaming(finamClient, nil))
```
- **Инициализация только при `FINAM_API_KEY != ""`** — остальные команды (без ключа) не создают клиент
  и не ходят в сеть. Ключ берётся из env, НЕ логируется ([[logger]]: не светить секреты).
- Регистрируются в DI: `finamClient`, `clientAdapter`, `latestCandlesProvider`,
  `realTimeCandlesProvider`, `orderStreamProvider`.
- Потребители сервисов: движок/провайдеры через узкие интерфейсы `finamclient.*`:
  `AssetService` (getSchedule), `LatestCandlesProvider` (`internal/di/robot_process.go`).

## Где живёт код
- `internal/finam/client/services.go` — интерфейсы сервисов,
  `internal/finam/client/latest_candles_provider.go`,
  `internal/finam/client/mock/services_mock.go` (gomock, `make mock`).
- `internal/price/provider/adapter.go` — `RealClientAdapter` (конвертация в `store.PriceCandle`)
  и `internal/price/provider/latest_candles_provider.go`.
- Сборка/провязка: `internal/di/factory.go`, `internal/di/robot_process.go`, `internal/di/container.go`
  (`Container.FinamClient()`/`ClientAdapter()`/`LatestCandlesProvider()`).

## Грабли
- **Интерфейс, а не конкретика:** потребители зависят от `finamclient.MarketDataService` и т.п., а не от
  `*finam.Client` — так в тестах подставляется gomock-мок. Не ломать эту границу.
- После правки интерфейсов в `services.go` — перегенерировать мок: `go:generate` + `make mock`.
- Адаптер конвертирует домен брокера → `store.*`: не протаскивать `finam.Bar`/`marketdata.Bar` наружу.
- `normalizeTicker` — тикер с суффиксом биржи (`SBER@MISX`) нормализовать до кода инструмента.
- Клиент создаётся один на процесс (в DI) при наличии ключа; при отсутствии `FINAM_API_KEY` — гонять
  команды, не ходящие в сеть, без ошибок.
- Прямых `_test.go` в `internal/finam/client` нет — покрытие через потребителей (provider/engine) с моками.

## Тестирование
- Мок `MockMarketDataService`/`MockOrderService`/… из `mock/services_mock.go` (gomock) — для юнит-тестов
  провайдера цен/движка/стратегий.
- Конвертации (`toStoreTimeframe`, `normalizeTicker`, `newPriceCandle`) — юнит в `internal/price/provider/`.

## Смежно
- Потоковые свечи поверх адаптера — [[price-provider]];
- заявки/поток счёта (`OrderService`) — [[order-management]] (`OrderPlacer` поверх `OrderServiceClient`);
- расписание (`GetSchedule`) для hearthbeat/staleness — [[robot-supervisor]];
- устаревший HTTP Export API (исторические данные бектеста) — `[[finam]]`.
