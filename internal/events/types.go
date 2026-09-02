package events

import (
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/google/uuid"
)

// Топики in-memory шины (треб. 5).
const (
	TopicStrategySignal   = "strategy.signal"
	TopicExecutionRequest = "execution.request"
	TopicExecutionResult  = "execution.result"
	TopicPositionUpdated  = "position.updated"
)

// Intent — намерение стратегии: открыть или закрыть позицию (gap_1, треб. 6).
type Intent int

const (
	// IntentOpen — сигнал на открытие позиции.
	IntentOpen Intent = iota + 1
	// IntentClose — сигнал на закрытие позиции.
	IntentClose
)

// Event — базовый интерфейс события in-memory шины (треб. 4).
type Event interface {
	// Topic возвращает топик, на который публикуется событие.
	Topic() string
	// Timestamp возвращает момент события.
	Timestamp() time.Time
}

// EventBase — носитель отметки времени события, реализующий контракт Event.Timestamp.
// Встраивается во все события; время создаётся издателем либо проставляется шиной при
// публикации (stampIfZero), если не задано.
type EventBase struct {
	ts time.Time
}

// Timestamp возвращает момент события (часть контракта Event).
func (b *EventBase) Timestamp() time.Time { return b.ts }

// SetTimestamp задаёт момент события.
func (b *EventBase) SetTimestamp(t time.Time) { b.ts = t }

// StrategySignal — намерение стратегии открыть/закрыть позицию (треб. 6, A1).
// Публикуется стратегией на топик TopicStrategySignal; подписчик — PositionManager.
type StrategySignal struct {
	EventBase
	Intent     Intent
	Symbol     string
	Side       v1.Side
	Size       int
	Price      *float64
	Confidence float64
	Reason     string
	RequestID  uuid.UUID
}

// Topic возвращает топик сигнала стратегии.
func (s *StrategySignal) Topic() string { return TopicStrategySignal }

// ExecutionRequest — запрос на размещение ордера (треб. 12a).
// Публикуется PositionManager на топик TopicExecutionRequest; подписчик — Executor.
// Помимо исполняемых параметров несёт робочие атрибуты (RobotID/RunID/Exchange), которые
// Executor использует для персиста заявки (треб. 12b), а также RequestID — сквозной id
// корреляции сигнал→исполнение (A1, треб. 12e/AC-RACE.1): Executor дедуплицирует по нему и
// эхом возвращает в ExecutionResult.RequestID, чтобы PM сопоставил результат с draft-строкой.
// PositionID — id позиции, к которой принадлежит ордер (draft.ID при открытии; openPos.ID при
// закрытии). Заполняется PM (единственным владельцем позиций) и проставляется Executor'ом в
// finam_orders.position_id при CreateOrder — связывание order↔position выполняется на создании
// заявки (атомарно), без пост-хок SetPositionID (решение, принятое на этапе исполнения T-21).
type ExecutionRequest struct {
	EventBase
	RequestID  uuid.UUID
	PositionID string
	RobotID    string
	RunID      string
	Exchange   string
	Symbol     string
	Side       v1.Side
	Size       int
}

// Topic возвращает топик запроса на исполнение.
func (r *ExecutionRequest) Topic() string { return TopicExecutionRequest }

// ExecutionResult — результат размещения ордера (треб. 12, 12d, 12e).
// Публикуется Executor на топик TopicExecutionResult; подписчик — PositionManager.
// Success = «ордер размещён/принят», а не гарантия fill (FilledQuantity может быть 0/partial).
type ExecutionResult struct {
	EventBase
	RequestID      uuid.UUID
	OrderID        string
	Success        bool
	FilledQuantity int64
	Reason         string
}

// Topic возвращает топик результата исполнения.
func (r *ExecutionResult) Topic() string { return TopicExecutionResult }

// PositionEvent — событие изменения позиции (треб. 26b–26f; топик position.updated).
// В текущем рефакторинге на него никто не подписан (no-op): персистентность позиции идёт
// напрямую через PositionManager→store (A2); мониторинг/analytics — будущее.
type PositionEvent struct {
	EventBase
	PositionID string
	RobotID    string
	Symbol     string
	Status     string
}

// Topic возвращает топик события позиции.
func (p *PositionEvent) Topic() string { return TopicPositionUpdated }
