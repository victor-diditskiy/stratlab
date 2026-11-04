package finam

import (
	"context"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	accounts_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	marketdata_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	orders_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
)

// NewBarAttempt subscribes once to bars. Reconnect policy belongs to its caller.
func (c *Client) NewBarAttempt(ctx context.Context, symbol string, timeframe marketdata_service.TimeFrame, identity StreamIdentity) *ManagedStream[*Bar] {
	service := marketdata_service.NewMarketDataServiceClient(c.conn)
	return NewManagedStream(ctx, ManagedStreamConfig[*Bar]{
		Source: "bar", Identity: identity, Buffer: 100,
		Subscribe: func(ctx context.Context) (StreamRecv[*Bar], error) {
			stream, err := service.SubscribeBars(ctx, &marketdata_service.SubscribeBarsRequest{Symbol: symbol, Timeframe: timeframe})
			if err != nil {
				return nil, err
			}
			var pending []*Bar
			return func(ctx context.Context) (*Bar, error) {
				for len(pending) == 0 {
					response, err := stream.Recv()
					if err != nil {
						return nil, err
					}
					if response == nil {
						continue
					}
					for _, bar := range response.GetBars() {
						if bar == nil {
							continue
						}
						pending = append(pending, &Bar{Symbol: symbol, Timeframe: timeframe, Timestamp: bar.GetTimestamp(), Open: bar.GetOpen(), High: bar.GetHigh(), Low: bar.GetLow(), Close: bar.GetClose(), Volume: bar.GetVolume()})
					}
				}
				bar := pending[0]
				pending = pending[1:]
				return bar, nil
			}, nil
		},
	})
}

// NewAccountAttempt subscribes once to account state. Reconnect policy belongs to its caller.
func (c *Client) NewAccountAttempt(ctx context.Context, accountID string, identity StreamIdentity) *ManagedStream[*accounts_service.GetAccountResponse] {
	service := accounts_service.NewAccountsServiceClient(c.conn)
	return NewManagedStream(ctx, ManagedStreamConfig[*accounts_service.GetAccountResponse]{
		Source: "account", Identity: identity, Buffer: 100,
		Subscribe: func(ctx context.Context) (StreamRecv[*accounts_service.GetAccountResponse], error) {
			stream, err := service.SubscribeAccount(ctx, &accounts_service.GetAccountRequest{AccountId: accountID})
			if err != nil {
				return nil, err
			}
			return func(ctx context.Context) (*accounts_service.GetAccountResponse, error) {
				for {
					response, err := stream.Recv()
					if err != nil || response != nil {
						return response, err
					}
				}
			}, nil
		},
	})
}

// NewOrderAttempt subscribes once to order state. Reconnect policy belongs to its caller.
func (c *Client) NewOrderAttempt(ctx context.Context, accountID string, identity StreamIdentity) *ManagedStream[*orders_service.OrderState] {
	service := orders_service.NewOrdersServiceClient(c.conn)
	return NewManagedStream(ctx, ManagedStreamConfig[*orders_service.OrderState]{
		Source: "order", Identity: identity, Buffer: 100,
		Subscribe: func(ctx context.Context) (StreamRecv[*orders_service.OrderState], error) {
			stream, err := service.SubscribeOrders(ctx, &orders_service.SubscribeOrdersRequest{AccountId: accountID})
			if err != nil {
				return nil, err
			}
			var pending []*orders_service.OrderState
			return func(ctx context.Context) (*orders_service.OrderState, error) {
				for len(pending) == 0 {
					response, err := stream.Recv()
					if err != nil {
						return nil, err
					}
					if response != nil {
						pending = append(pending, response.GetOrders()...)
					}
				}
				order := pending[0]
				pending = pending[1:]
				return order, nil
			}, nil
		},
	})
}

// NewTradeAttempt subscribes once to account trades. Reconnect policy belongs to its caller.
func (c *Client) NewTradeAttempt(ctx context.Context, accountID string, identity StreamIdentity) *ManagedStream[*v1.AccountTrade] {
	service := orders_service.NewOrdersServiceClient(c.conn)
	return NewManagedStream(ctx, ManagedStreamConfig[*v1.AccountTrade]{
		Source: "trade", Identity: identity, Buffer: 100,
		Subscribe: func(ctx context.Context) (StreamRecv[*v1.AccountTrade], error) {
			stream, err := service.SubscribeTrades(ctx, &orders_service.SubscribeTradesRequest{AccountId: accountID})
			if err != nil {
				return nil, err
			}
			var pending []*v1.AccountTrade
			return func(ctx context.Context) (*v1.AccountTrade, error) {
				for len(pending) == 0 {
					response, err := stream.Recv()
					if err != nil {
						return nil, err
					}
					if response != nil {
						pending = append(pending, response.GetTrades()...)
					}
				}
				trade := pending[0]
				pending = pending[1:]
				return trade, nil
			}, nil
		},
	})
}
