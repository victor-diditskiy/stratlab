package events

import (
	"context"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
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
//
// RobotID заполняет стратегия (robotID из БД, A1/Q2) — фасад/ядро фильтруют по нему свои события
// (Q5): пустой/чужой RobotID игнорируется всеми фасадами (AC-EDGE.11, K5).
// PositionID заполняется ТОЛЬКО на IntentClose (N5): id открытой позиции из снапшота GetPosition.
// Ядро сегмента валидирует его против актуальной открытой позиции робота (AC-EDGE.4); на открытии
// PositionID не передаётся (пустая строка = не задан).
type StrategySignal struct {
	EventBase
	Intent     Intent
	Symbol     string
	Side       v1.Side
	Price      *float64
	Confidence float64
	Reason     string
	RequestID  uuid.UUID
	RobotID    string
	RobotName  string
	PositionID string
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
// Size — десятичный размер (t-34, §10): дробные лоты проходят через весь конвейер без потери
// дроби; цены — отдельные float-поля. Направление — в Side.
type ExecutionRequest struct {
	EventBase
	AccountID  string
	RequestID  uuid.UUID
	PositionID string
	RobotID    string
	RobotName  string
	RunID      string
	Exchange   string
	Symbol     string
	Side       v1.Side
	Size       decimal.Decimal
}

// Topic возвращает топик запроса на исполнение.
func (r *ExecutionRequest) Topic() string { return TopicExecutionRequest }

// ExecutionResult — результат размещения ордера (треб. 12, 12d, 12e).
// Публикуется Executor на топик TopicExecutionResult; подписчик — PositionManager.
// Success = «ордер размещён/принят», а не гарантия fill (FilledQuantity может быть 0/partial).
//
// Critical — признак КРИТИЧЕСКОГО сбоя (K1/K2, треб. 6/12): Executor ставит true, когда ордер
// у брокера, но его НЕ удалось сохранить в finam_orders (продолжение торговли с рассинхронизацией
// недопустимо, AC-ERR.6). При обычном сбое размещения (заявка НЕ ушла брокеру) Critical == false →
// draft→failed без остановки. Фасад при Success == false && Critical эскалирует робота per-робот.
type ExecutionResult struct {
	EventBase
	RequestID       uuid.UUID
	OrderID         string
	OrderRef        types.OrderRef
	Success         bool
	Critical        bool
	FilledQuantity  types.OptionalDecimal
	QuantityFailure *types.QuantityFailure
	Reason          string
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
	RobotName  string
	Symbol     string
	Status     string
}

// Topic возвращает топик события позиции.
func (p *PositionEvent) Topic() string { return TopicPositionUpdated }

// OrderStateEvent — факт заявки счёта (t-32, разд. 4, треб. 24-29). Приходит со стрима заявок
// (OrderStreamProvider) либо из fallback-сверки GetOrders — единый инпут OrderStreamHandler.
// Несёт источник истины брокера: id, статус, аттрибуционную метку, исполненный объём и временные
// метки. От обработчика не зависит (пакет events не знает про позиционную книгу): OrderStreamHandler
// разбирает метку comment=robotID:positionID:side и маршрутизирует в сегмент нужного робота
// (AC-HAPPY-STREAM.3). FilledQuantity — авторитет объёма открытия/частичного закрытия
// (AC-EDGE-CLOSE.1): по событию открывающей заявки (settled fill>0) ставится open.
type OrderStateEvent struct {
	AccountID       string                 // счёт, к которому относится заявка (контекст подписки)
	OrderID         string                 // биржевой id заявки
	ExecID          string                 // альтернативный биржевой id (исполнение); связка OrderId/ExecId (t-42, баг №2)
	Comment         string                 // метка robotID:positionID:side (12g)
	Status          orders.OrderStatus     // фактический статус заявки у брокера
	FilledQuantity  types.OptionalDecimal  // точное optional-наблюдение из OrderState.ExecutedQuantity
	QuantityFailure *types.QuantityFailure // отдельный transport failure; handler не применяет как обычный order event
	TransactAt      time.Time              // время выставления
	AcceptAt        time.Time              // время принятия (fallback метки)
}

// AccountOrderSubscriber — подписчик событий заявок счёта (аналог RealtimePriceSubscriber цен; t-32,
// треб. 25). Обработчик (OrderStreamHandler) подписывается через OrderStreamProvider на поток заявок
// счёта; провайдер доставляет OrderStateEvent через очередь/воркера на подписчика. SendOrderState
// обязана вернуться (ack) — синхронный вызов в горутине воркера подписчика.
type AccountOrderSubscriber interface {
	SendOrderState(ctx context.Context, ev *OrderStateEvent)
}
