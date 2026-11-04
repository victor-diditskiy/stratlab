// Пакет client содержит интерфейсы сервисов finam.Client, используемые
// потребителями (движок, провайдеры, стратегии), и gomock-моки для них.
//
// Реализации (конкретные gRPC-клиенты finam.AssetServiceClient и т.п.) находятся
// во внешнем пакете github.com/victor-diditskiy/go-finam-grpc и удовлетворяют этим интерфейсам
// структурно.
package client

import (
	"context"
	"time"

	accounts "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	assets "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	orders "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc"
)

//go:generate mockgen -destination=mock/services_mock.go -package=mock -source=$GOFILE
// ВНИМАНИЕ: OrderService.SubscribeTrades (generic grpc.ServerStreamingClient[T]) не парсится mockgen
// v1.6.0 — соответствующий метод в mock/services_mock.go дописан вручную и будет затёрт регенерацией.
// После `go generate` пересоберите его вручную (см. mock), либо обновите toolchain mockgen.

// MarketDataService — интерфейс клиента market data.
// *finam.MarketDataServiceClient удовлетворяет этому интерфейсу,
// а в тестах используется gomock-мок.
type MarketDataService interface {
	GetBars(ctx context.Context, symbol string, tf marketdata.TimeFrame, start, end time.Time) (*marketdata.BarsResponse, error)
	GetHistoryBars(ctx context.Context, symbol string, tf marketdata.TimeFrame, start, end time.Time, limit int) (*marketdata.BarsResponse, error)
	GetLastQuote(ctx context.Context, symbol string) (*marketdata.QuoteResponse, error)
	GetLatestTrades(ctx context.Context, symbol string) (*marketdata.LatestTradesResponse, error)
	GetOrderBook(ctx context.Context, symbol string) (*marketdata.OrderBookResponse, error)
}

// AccountService — интерфейс клиента AccountsService.
// *finam.AccountServiceClient удовлетворяет этому интерфейсу.
type AccountService interface {
	GetAccount(ctx context.Context, accountId string) (*accounts.GetAccountResponse, error)
	GetTrades(ctx context.Context, accountId string, start, end time.Time, limit int32) (*accounts.TradesResponse, error)
	GetTransactions(ctx context.Context, accountId string, start, end time.Time, limit int32) (*accounts.TransactionsResponse, error)
}

// AssetService — интерфейс клиента AssetsService.
// *finam.AssetServiceClient удовлетворяет этому интерфейсу.
type AssetService interface {
	GetTime(ctx context.Context) (time.Time, error)
	GetExchanges(ctx context.Context) (*assets.ExchangesResponse, error)
	GetAssets(ctx context.Context) (*assets.AssetsResponse, error)
	GetAsset(ctx context.Context, accountId, symbol string) (*assets.GetAssetResponse, error)
	GetAssetParams(ctx context.Context, accountId, symbol string) (*assets.GetAssetParamsResponse, error)
	GetSchedule(ctx context.Context, symbol string) (*assets.ScheduleResponse, error)
}

// OrderService — интерфейс клиента OrdersService.
// *finam.OrderServiceClient удовлетворяет этому интерфейсу.
type OrderService interface {
	GetOrders(ctx context.Context, accountId string) (*orders.OrdersResponse, error)
	GetOrder(ctx context.Context, accountId, orderId string) (*orders.OrderState, error)
	CancelOrder(ctx context.Context, accountId, orderId string) (*orders.OrderState, error)
	PlaceOrder(ctx context.Context, order *orders.Order) (*orders.OrderState, error)
	// SubscribeTrades — server-streaming подписка на сделки счёта (t-34, фаза 2, task-2.4; §6). Вендорное
	// сообщение SubscribeTradesResponse несёт пакет сделок Trades []*v1.AccountTrade (пакет accounts, §6).
	// Принадлежит OrdersService (подтверждено по вендорному proto на impl-этапе; план первоначально
	// предполагал AccountsService — §6-верификация предписывала проверить, принадлежность не подтвердилась).
	SubscribeTrades(ctx context.Context, in *orders.SubscribeTradesRequest, opts ...grpc.CallOption) (grpc.ServerStreamingClient[orders.SubscribeTradesResponse], error)
	// Конструкторы ордеров принимают ДЕСЯТИЧНЫЙ объём (t-34 §10): дробные лоты сериализуются
	// в google.type.Decimal (orders.Order.Quantity) без потери дроби. Это интерфейс моков —
	// реальное размещение торгового пути собирает Order в order_management.orderPlacer.
	NewBuyOrder(accountId, symbol string, quantity decimal.Decimal) *orders.Order
	NewSellOrder(accountId, symbol string, quantity decimal.Decimal) *orders.Order
	NewBuyLimitOrder(accountId, symbol string, quantity decimal.Decimal, price float64) *orders.Order
	NewSellLimitOrder(accountId, symbol string, quantity decimal.Decimal, price float64) *orders.Order
}
