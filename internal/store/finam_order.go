package store

import "time"

// FinamOrder — запись о размещённом ордере (R3.3).
//
// PositionID обязателен (string, NOT NULL в БД). В новом флоу каждая заявка принадлежит
// позиции: открывающая — draft.ID, закрывающая — openPos.ID; PositionID приносится в
// ExecutionRequest.PositionID и проставляется при CreateOrder (атомарно). Legacy-sink
// (order-first) на этапе создания открывающего ордера позиции ещё не имеет и передаёт "" —
// связь он проставляет позже через SetPositionID (OnPositionOpened/OnPositionClosed).
type FinamOrder struct {
	ID             string  // uuid
	OrderID        string  // биржевой id ордера; ключ идемпотентности (AC-EDGE.5)
	RobotID        *string // связь на робота
	RunID          *string // связь на запуск
	PositionID     string  // связь на позицию (обязательно; "" — legacy, до пост-хок связки)
	Side           string  // из orders.Order.Side
	Symbol         string
	Status         *string    // из OrderState.Status на момент размещения (AC-EDGE.3)
	Quantity       int64      // запрошенный объём
	FilledQuantity int64      // исполненный объём из OrderState.ExecutedQuantity на момент размещения
	TransactAt     *time.Time // из OrderState.TransactAt
	CreatedAt      time.Time
}
