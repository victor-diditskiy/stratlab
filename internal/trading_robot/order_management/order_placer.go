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
	// PlaceOrderWithComment размещает заявку с меткой (треб. 12g, AC-HAPPY.17): comment
	// `robotID:positionID:side` использовавается при восстановлении позиции через поиск
	// брокерской заявки (PМ, треб. 26a). Сигнатура PlaceOrder без comment сохраняется — её
	// используют независимые потребители (в т.ч. исследовательский filtered_trend_v1).
	PlaceOrderWithComment(ctx context.Context, side v1.Side, symbol string, size int, comment string) (*orders.Order, *orders.OrderState, error)
	// GetOrders возвращает заявки счёта (для восстановления позиции, треб. 26a-i/AC-EDGE.15-19).
	GetOrders(ctx context.Context, accountId string) (*orders.OrdersResponse, error)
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

// buildOrder создаёт рыночную заявку на покупку/продажу через go-finam клиент.
func (o *orderPlacer) buildOrder(side v1.Side, symbol string, size int) *orders.Order {
	if side == v1.Side_SIDE_BUY {
		return o.finamClient.NewOrderServiceClient().NewBuyOrder(o.accountID, symbol, size)
	}
	return o.finamClient.NewOrderServiceClient().NewSellOrder(o.accountID, symbol, size)
}

func (o *orderPlacer) PlaceOrder(ctx context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error) {
	return o.place(ctx, o.buildOrder(side, symbol, size))
}

// PlaceOrderWithComment размещает заявку с меткой comment = robotID:positionID:side (треб. 12g):
// метка проставляется на orders.Order.Comment для восстановления позиции через поиск брокерской
// заявки на старте (треб. 26a). Простановка не меняет семантику успеха (12d).
func (o *orderPlacer) PlaceOrderWithComment(ctx context.Context, side v1.Side, symbol string, size int, comment string) (*orders.Order, *orders.OrderState, error) {
	order := o.buildOrder(side, symbol, size)
	order.Comment = comment // связь заявка↔позиция (robotID:positionID:side)
	return o.place(ctx, order)
}

func (o *orderPlacer) place(ctx context.Context, order *orders.Order) (*orders.Order, *orders.OrderState, error) {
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

// GetOrders возвращает заявки счёта через OrdersService (для восстановления, треб. 26a-i).
func (o *orderPlacer) GetOrders(ctx context.Context, accountId string) (*orders.OrdersResponse, error) {
	return o.finamClient.NewOrderServiceClient().GetOrders(ctx, accountId)
}
