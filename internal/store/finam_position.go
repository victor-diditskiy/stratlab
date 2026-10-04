package store

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Статусы позиции (единый enum, треб. 25a). Булев is_open удаляется: открытой считается
// строго status = PositionStatusOpen. draft — НЕ открытая позиция (заявка на открытие ещё
// не размещена); opening — персистентный transient (t-32): открывающая заявка размещена/
// размещается, позиция ещё не подтверждена open (см. PositionStatusOpening).
const (
	PositionStatusDraft   = "draft"   // создана до размещения открывающей заявки (AC-HAPPY.2)
	PositionStatusOpening = "opening" // персистентный transient «открывающая заявка размещена/размещается,
	// позиция ещё не подтверждена open» (t-32): фиксируется ДО размещения открывающего ордера; ТС знает
	// об открытой заявке и не открывает новую позицию. Переходы: draft→opening, opening→open, opening→failed.
	PositionStatusOpen    = "open"    // открыта по подтверждённому fill (MarkOpen)
	PositionStatusClosed  = "closed"  // закрыта (ClosePosition)
	PositionStatusFailed  = "failed"  // сбой исполнения / откат «зависшего» draft (AC-ERR.1, 26a)
	PositionStatusClosing = "closing" // персистентный transient «близ-ордер размещён/размещается, позиция
	// ещё не закрыта» (t-27): переход до размещения close-ордера, восстановление на рестарте (треб. 1)
)

// FinamPosition — запись о позиции робота (R3); статус выражается полем Status.
type FinamPosition struct {
	ID                   string     // uuid
	AccountID            string     // неизменный scope счёта
	RobotID              string     // связь на робота
	RunID                *string    // связь на запуск
	Symbol               string     // тикер@борд
	Side                 string     // сторона открытия позиции (BUY/SELL из proto)
	Status               string     // единый enum: draft/opening/open/closed/failed/closing (треб. 25a, t-27, t-32)
	OpenedAt             time.Time  // время открытия; на draft NULL, проставляется при open ([C])
	ClosedAt             *time.Time // время закрытия
	OpenOrderID          *string    // биржевой id открывающего ордера
	CloseOrderID         *string    // биржевой id закрывающего ордера
	OpenOrderIdentityID  *uuid.UUID
	CloseOrderIdentityID *uuid.UUID
	OpenPrice            *decimal.Decimal // на реальном пути NULL
	ClosePrice           *decimal.Decimal // на реальном пути NULL (НЕ пишется ClosePosition, t-34; совместимость читателей)
	Commission           *decimal.Decimal // на реальном пути NULL (НЕ пишется ClosePosition, t-34)
	Pnl                  *decimal.Decimal // на реальном пути NULL (сохранён аддитивно, t-34)
	Exchange             string           // исполнительная площадка, по умолчанию "finam"
	// Поля модели исполнений (t-34, task-1.3/phase-3): размер и цены сигнала/исполнения + агрегаты.
	Size             *decimal.Decimal // магнитуда открытия (decimal §10), определяется до draft (task-3.2)
	SignalEntryPrice *float64         // close-цена свечи сигнала открытия
	SignalExitPrice  *float64         // close-цена свечи сигнала закрытия (пишется SetSignalExitPrice, task-3.2)
	EntryFillPrice   *float64         // VWAP входа из трейд-ленты (recalc)
	ExitFillPrice    *float64         // VWAP выхода из трейд-ленты (recalc)
	Profit           *float64         // profit из трейдов на закрытии (recalc; единый автор — трейд-лента)
	SlippageEntry    *float64         // |entry_fill − signal_entry| (recalc)
	SlippageExit     *float64         // |exit_fill − signal_exit| (recalc)
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// PositionMetrics — агрегаты позиции, пересчитываемые ТРЕЙД-лентой (t-34, task-4.3; единый автор —
// трейд-лента, треб. 8/20). NULL-семантика: пока позиция не закрыта — все поля NULL (норма);
// на закрытии/догоне считаются из трейдов (пересчёт идемпотентен по trade_id).
type PositionMetrics struct {
	EntryFillPrice *float64 // VWAP входа из трейдов открывающей заявки
	ExitFillPrice  *float64 // VWAP выхода из трейдов закрывающей заявки
	Profit         *float64 // (exit−entry)·qty_filled long / (entry−exit)·qty_filled short; qty_filled — объём выхода
	SlippageEntry  *float64 // |entry_fill − signal_entry| (≥ 0)
	SlippageExit   *float64 // |exit_fill − signal_exit| (≥ 0)
}

// PositionEvent — запись неизменяемого (append-only) журнала переходов позиции
// (треб. 26b–26f, таблица position_events). Не источник истины — только audit-trail.
type PositionEvent struct {
	ID              string
	AccountID       string
	PositionID      string
	RobotID         string
	RunID           *string
	Symbol          string
	FromStatus      string // для начального события создания может быть пустой
	ToStatus        string
	EventTime       time.Time
	RequestID       *string
	OrderID         *string
	OrderIdentityID *uuid.UUID
}
