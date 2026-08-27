package store

import "time"

// FinamOrder — запись о размещённом ордере (R3.3)
type FinamOrder struct {
	ID             string  // uuid
	OrderID        string  // биржевой id ордера; ключ идемпотентности (AC-EDGE.5)
	RobotID        *string // связь на робота
	RunID          *string // связь на запуск
	PositionID     *string // связь на позицию
	Side           string  // из orders.Order.Side
	Symbol         string
	Status         *string    // из OrderState.Status на момент размещения (AC-EDGE.3)
	Quantity       int64      // запрошенный объём
	FilledQuantity int64      // исполненный объём из OrderState.ExecutedQuantity на момент размещения
	TransactAt     *time.Time // из OrderState.TransactAt
	CreatedAt      time.Time
}
