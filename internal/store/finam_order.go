package store

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// FinamOrder — запись о размещённом ордере (R3.3).
//
// PositionID обязателен (string, NOT NULL в БД). В новом флоу каждая заявка принадлежит
// позиции: открывающая — draft.ID, закрывающая — openPos.ID; PositionID приносится в
// ExecutionRequest.PositionID и проставляется при CreateOrder (атомарно). Legacy-sink
// (order-first) на этапе создания открывающего ордера позиции ещё не имеет и передаёт "" —
// связь он проставляет позже через SetPositionID (OnPositionOpened/OnPositionClosed).
type FinamOrder struct {
	ID             string // uuid
	AccountID      string // неизменный scope счёта
	IdentityID     uuid.UUID
	OrderID        string  // typed broker OrderId; пусто для E-only
	ExecID         string  // typed broker ExecId
	SourceOrderID  *string // исходное legacy-значение, не broker alias
	SourceExecID   *string // исходное legacy-значение, не broker alias
	LegacySource   bool
	RobotID        *string // связь на робота
	RunID          *string // связь на запуск
	PositionID     string  // связь на позицию (обязательно; "" — legacy, до пост-хок связки)
	Side           string  // из orders.Order.Side
	Symbol         string
	Status         *string         // из OrderState.Status на момент размещения (AC-EDGE.3)
	Quantity       decimal.Decimal // запрошенный объём (t-34 §10: дробные лоты, колонка NUMERIC)
	FilledQuantity decimal.Decimal // исполненный объём из OrderState.ExecutedQuantity на момент размещения
	// FilledQuantityPresent отделяет broker observation от нулевого payload default.
	// Ненулевой legacy value также считается observation при записи для совместимости.
	FilledQuantityPresent bool
	TransactAt            *time.Time // из OrderState.TransactAt
	CreatedAt             time.Time
}
