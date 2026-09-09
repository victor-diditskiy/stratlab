package store

import (
	"time"

	"github.com/shopspring/decimal"
)

// Статусы позиции (единый enum, треб. 25a). Булев is_open удаляется: открытой считается
// строго status = PositionStatusOpen. draft — НЕ открытая позиция (заявка на открытие
// ещё не размещена/не исполнена); pending — позиция с активной неисполненной заявкой на
// открытие (см. PositionStatusPending).
const (
	PositionStatusDraft   = "draft"   // создана до размещения открывающей заявки (AC-HAPPY.2)
	PositionStatusPending = "pending" // активная неисполненная заявка на открытие (NEW/PARTIALLY_FILLED,
	// 26a-iv/AC-EDGE.16): ТС знает об открытой заявке и не открывает новую позицию
	PositionStatusOpen   = "open"   // открыта по ExecutionResult.success (MarkOpen)
	PositionStatusClosed = "closed" // закрыта (ClosePosition)
	PositionStatusFailed = "failed" // сбой исполнения / откат «зависшего» draft (AC-ERR.1, 26a)
	PositionStatusClosing = "closing" // персистентный transient «близ-ордер размещён/размещается, позиция
	// ещё не закрыта» (t-27): переход до размещения close-ордера, восстановление на рестарте (треб. 1)
)

// FinamPosition — запись о позиции робота (R3); статус выражается полем Status.
type FinamPosition struct {
	ID           string           // uuid
	RobotID      string           // связь на робота
	RunID        *string          // связь на запуск
	Symbol       string           // тикер@борд
	Side         string           // сторона открытия позиции (BUY/SELL из proto)
	Status       string           // единый enum: draft/pending/open/closed/failed/closing (треб. 25a, t-27)
	OpenedAt     time.Time        // время открытия; на draft NULL, проставляется при open ([C])
	ClosedAt     *time.Time       // время закрытия
	OpenOrderID  *string          // биржевой id открывающего ордера
	CloseOrderID *string          // биржевой id закрывающего ордера
	OpenPrice    *decimal.Decimal // на реальном пути NULL
	ClosePrice   *decimal.Decimal // на реальном пути NULL
	Commission   *decimal.Decimal // на реальном пути NULL
	Pnl          *decimal.Decimal // на реальном пути NULL
	Exchange     string           // исполнительная площадка, по умолчанию "finam"
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// PositionEvent — запись неизменяемого (append-only) журнала переходов позиции
// (треб. 26b–26f, таблица position_events). Не источник истины — только audit-trail.
type PositionEvent struct {
	ID         string
	PositionID string
	RobotID    string
	RunID      *string
	Symbol     string
	FromStatus string // для начального события создания может быть пустой
	ToStatus   string
	EventTime  time.Time
	RequestID  *string
	OrderID    *string
}
