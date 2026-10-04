package order_management

import (
	"context"
	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/Ruvad39/go-finam-grpc"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

//go:generate mockgen -destination=mock/order_placer_mock.go -package=mock -source=$GOFILE

type OrderPlacer interface {
	// ValidateAccount проверяет account до любых эффектов, используя неизменный scope placer.
	ValidateAccount(expectedAccount string) error
	PlaceOrder(ctx context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error)
	// PlaceOrderWithComment размещает заявку с меткой (треб. 12g, AC-HAPPY.17): comment
	// `robotID:positionID:side` использовавается при восстановлении позиции через поиск
	// брокерской заявки (PМ, треб. 26a). Размер — десятичный (t-34 §10): дробные лоты доходят
	// до брокера без потери дроби. Сигнатура PlaceOrder без comment сохраняется (целочисленная) —
	// её используют независимые потребители (в т.ч. исследовательский filtered_trend_v1).
	PlaceOrderWithComment(ctx context.Context, expectedAccount string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error)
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

// buildOrder создаёт рыночную заявку на покупку/продажу с ДЕСЯТИЧНЫМ объёмом (t-34 §10).
// Quantity сериализуется в google.type.Decimal (единственная точка конверсии decimal → брокерского
// Decimal) — дробные лоты доходят без потери дроби; вендорные NewBuyOrder/NewSellOrder (int) НЕ
// используются, т.к. отбросили бы дробную часть.
func (o *orderPlacer) buildOrder(side v1.Side, symbol string, size decimal.Decimal) *orders.Order {
	order := &orders.Order{
		Type:      orders.OrderType_ORDER_TYPE_MARKET, // по рынку
		AccountId: o.accountID,
		Symbol:    symbol,
		Quantity:  decToGdec(size),
	}
	if side == v1.Side_SIDE_BUY {
		order.Side = v1.Side_SIDE_BUY
	} else {
		order.Side = v1.Side_SIDE_SELL
	}
	return order
}

func (o *orderPlacer) PlaceOrder(ctx context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error) {
	return o.place(ctx, o.buildOrder(side, symbol, decimal.NewFromInt(int64(size))))
}

// PlaceOrderWithComment размещает заявку с меткой comment = robotID:positionID:side (треб. 12g):
// метка проставляется на orders.Order.Comment для восстановления позиции через поиск брокерской
// заявки на старте (треб. 26a). Размер — десятичный (t-34 §10). Простановка не меняет семантику успеха (12d).
func (o *orderPlacer) PlaceOrderWithComment(ctx context.Context, expectedAccount string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	if err := o.ValidateAccount(expectedAccount); err != nil {
		return nil, nil, err
	}
	order := o.buildOrder(side, symbol, size)
	order.Comment = comment // связь заявка↔позиция (robotID:positionID:side)
	return o.place(ctx, order)
}

// decToGdec конвертирует shopspring decimal в google.type.Decimal (строковый value).
func decToGdec(d decimal.Decimal) *decimalpb.Decimal {
	return &decimalpb.Decimal{Value: d.String()}
}

func (o *orderPlacer) place(ctx context.Context, order *orders.Order) (*orders.Order, *orders.OrderState, error) {
	// Ограничиваем время ожидания ответа брокера, чтобы стратегия не зависла навсегда в
	// ожидании исполнения (AC-ERR): движок не может прервать текущий HandleCandle извне.
	// Замыкание создаёт свежий контекст с таймаутом для каждой попытки.
	var orderState *orders.OrderState
	err := finamclient.RetryUnauthenticated(ctx, o.finamClient, 1, func() error {
		placeCtx, cancel := context.WithTimeout(ctx, config.OrderPlaceTimeout)
		defer cancel()
		var e error
		orderState, e = o.finamClient.NewOrderServiceClient().PlaceOrder(placeCtx, order)
		return e
	})
	if err != nil {
		return nil, nil, errors.Wrapf(err, "failed to place order %s, side %s, size %s", order.Symbol, order.Side, order.Quantity)
	}
	return order, orderState, nil
}

// GetOrders возвращает заявки счёта через OrdersService (для восстановления, треб. 26a-i).
// Свежий JWT на случай протухшего токена между тиками рефрешера (реактивный refresh+retry).
func (o *orderPlacer) GetOrders(ctx context.Context, accountId string) (*orders.OrdersResponse, error) {
	var resp *orders.OrdersResponse
	err := finamclient.RetryUnauthenticated(ctx, o.finamClient, 1, func() error {
		var e error
		resp, e = o.finamClient.NewOrderServiceClient().GetOrders(ctx, accountId)
		return e
	})
	return resp, err
}

// ValidateAccount — чистая проверка; account задаётся один раз при создании placer.
func (o *orderPlacer) ValidateAccount(expectedAccount string) error {
	if err := types.ValidateAccountID(o.accountID); err != nil {
		return err
	}
	if err := types.ValidateAccountID(expectedAccount); err != nil {
		return err
	}
	if expectedAccount != o.accountID {
		return &types.OwnerMismatchError{Entity: "order placer"}
	}
	return nil
}
