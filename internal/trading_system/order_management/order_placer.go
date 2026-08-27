package order_management

import (
	"context"
	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/Ruvad39/go-finam-grpc"
	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
)

//go:generate mockgen -destination=mock/order_placer_mock.go -package=mock -source=$GOFILE

type OrderPlacer interface {
	PlaceOrder(ctx context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error)
}

type orderPlacer struct {
	finamClient *finam.Client
	accountID   string
}

func NewOrderPlacer(finamClient *finam.Client, account string) OrderPlacer {
	return &orderPlacer{
		finamClient: finamClient,
		accountID:   account,
	}
}

func (o *orderPlacer) PlaceOrder(ctx context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error) {
	var order *orders.Order
	if side == v1.Side_SIDE_BUY {
		order = o.finamClient.NewOrderServiceClient().NewBuyOrder(o.accountID, symbol, size)
	} else {
		order = o.finamClient.NewOrderServiceClient().NewSellOrder(o.accountID, symbol, size)
	}

	// Ограничиваем время ожидания ответа брокера, чтобы стратегия не зависла навсегда в
	// ожидании исполнения (AC-ERR): движок не может прервать текущий HandleCandle извне.
	placeCtx, cancel := context.WithTimeout(ctx, config.OrderPlaceTimeout)
	defer cancel()
	orderState, err := o.finamClient.NewOrderServiceClient().PlaceOrder(placeCtx, order)
	if err != nil {
		return nil, nil, errors.Wrapf(err, "failed to place order %s, side %s, size %s", order.Symbol, order.Side, order.Quantity)
	}

	return order, orderState, nil
}
