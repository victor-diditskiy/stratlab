// Пакет client содержит интерфейсы сервисов finam.Client, используемые
// потребителями (движок, провайдеры, стратегии), и gomock-моки для них.
//
// Реализации (конкретные gRPC-клиенты finam.AssetServiceClient и т.п.) находятся
// во внешнем пакете github.com/Ruvad39/go-finam-grpc и удовлетворяют этим интерфейсам
// структурно.
package client

import (
	"context"
	"time"

	accounts "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	assets "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	orders "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
)

//go:generate mockgen -destination=mock/services_mock.go -package=mock -source=$GOFILE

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
	NewBuyOrder(accountId, symbol string, quantity int) *orders.Order
	NewSellOrder(accountId, symbol string, quantity int) *orders.Order
	NewBuyLimitOrder(accountId, symbol string, quantity int, price float64) *orders.Order
	NewSellLimitOrder(accountId, symbol string, quantity int, price float64) *orders.Order
}
