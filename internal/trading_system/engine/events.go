package engine

import (
	"context"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
)

// PositionEventEmitter — опциональный приёмник событий стратегии (R3).
// Движок внедряет его в стратегию через PositionEventEmitterSetter; стратегия вызывает
// методы в точках размещения ордера и открытия/закрытия позиции. Позволяет персистентно
// фиксировать позиции и ордера в БД, не перепроектируя Strategy/Engine.
type PositionEventEmitter interface {
	// OnOrderPlaced вызывается после успешного размещения любого ордера.
	OnOrderPlaced(ctx context.Context, ev OrderPlacedEvent)
	// OnPositionOpened вызывается после открытия позиции открывающим ордером.
	OnPositionOpened(ctx context.Context, ev PositionOpenedEvent)
	// OnPositionClosed вызывается после закрытия позиции закрывающим ордером.
	OnPositionClosed(ctx context.Context, ev PositionClosedEvent)
}

// PositionEventEmitterSetter — стратегия, которая способна принять эмиттер событий.
// Реализуется опционально; движок вызывает метод сразу после старта, если он объявлен.
type PositionEventEmitterSetter interface {
	SetPositionEventEmitter(em PositionEventEmitter)
}

// OrderPlacedEvent — событие размещения ордера.
type OrderPlacedEvent struct {
	Symbol string
	Side   v1.Side
	Order  *orders.Order
	State  *orders.OrderState
}

// PositionOpenedEvent — событие открытия позиции.
type PositionOpenedEvent struct {
	Symbol string
	Side   v1.Side
	Order  *orders.Order
	State  *orders.OrderState
}

// PositionClosedEvent — событие закрытия позиции.
type PositionClosedEvent struct {
	Symbol string
	Side   v1.Side
	Order  *orders.Order
	State  *orders.OrderState
}
