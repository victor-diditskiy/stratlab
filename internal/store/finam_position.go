package store

import (
	"time"

	"github.com/shopspring/decimal"
)

// FinamPosition — запись об открытой/закрытой позиции робота (R3)
type FinamPosition struct {
	ID           string           // uuid
	RobotID      string           // связь на робота
	RunID        *string          // связь на запуск
	Symbol       string           // тикер@борд
	Side         string           // сторона открытия позиции (BUY/SELL из proto)
	IsOpen       bool             // отличимость открытой позиции для восстановления (R3.4)
	OpenedAt     time.Time        // время открытия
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
