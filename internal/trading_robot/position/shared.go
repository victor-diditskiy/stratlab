// shared.go — общие декларации пакета position (T-23), разделяемые ядром PositionBook,
// сегментами bookSegment (book.go/book_recovery.go) и per-робот фасадом RobotPositionFacade.
//
// Раньше эти интерфейсы/структуры/хелперы жили в manager.go как часть единого PositionManager.
// После редукции (T-23, task-7.3) старый Manager удалён, а общая «грамматика» позиции (узкие
// интерфейсы персистентности, in-flight pending, метрики, восстановление draft) вынесена сюда,
// чтобы book/facade/recovery не дублировали одни и те же объявления.
package position

import (
	"context"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// defaultFatalThreshold — число последовательных НЕКРИТИЧЕСКИХ ошибок персистентности
// (связывание ордера SetPositionID), после которого фасад останавливает робота (gap_3, AC-ERR.4).
const defaultFatalThreshold = 3

// positionStore — узкая персистентность позиций (слой store: PositionStore).
// Выделена интерфейсом для юнит-тестирования без реальной БД.
type positionStore interface {
	CreatePosition(ctx context.Context, p *store.FinamPosition) error
	MarkOpen(ctx context.Context, id, openOrderID string, openedAt time.Time) error
	MarkPending(ctx context.Context, id, openOrderID string) error
	MarkFailed(ctx context.Context, id, reason string) error
	ClosePosition(ctx context.Context, id string, closeOrderID string, closedAt time.Time,
		closePrice, commission, pnl *decimal.Decimal) error
	GetOpenPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error)
	GetDraftPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error)
	GetPositionByID(ctx context.Context, id string) (*store.FinamPosition, error)

	// t-27: персистентное закрытие.
	MarkClosing(ctx context.Context, id, closeOrderID string, requestedAt time.Time) error       // open→closing
	RevertClosing(ctx context.Context, id string) error                                          // closing→open
	SetCloseOrderID(ctx context.Context, id, closeOrderID string) error                          // id у уже-closing, без аудита
	GetClosingOrOpenPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error) // open|closing
}

// localOrders — чтение ЛОКАЛЬНЫХ заявок позиции (finam_orders) для корнер-кейса восстановления
// draft (26a-viii): заявка ушла брокеру и сохранена в БД, но MarkOpen не успел обновить
// статус/open_order_id. Реализуется *store.OrderStore.GetOrdersByPositionID.
type localOrders interface {
	GetOrdersByPositionID(ctx context.Context, positionID string) ([]*store.FinamOrder, error)
}

// ordersReader — чтение брокерских заявок счёта для восстановления draft (треб. 12g/26a-i).
// Узкий срез order_management.OrderPlacer.GetOrders, приведённый к DTO-срезу в адаптере main.go
// (V-17): пакет не зависит от grpc-контейнера ответа, а лишь от минимального среза заявки.
type ordersReader interface {
	GetOrders(ctx context.Context, accountID string) ([]BrokerOrder, error)
}

// BrokerOrder — минимальный срез брокерской заявки, нужный для классификации draft при
// восстановлении (26a-iii..v): id, метка comment (12g), статус и временные метки заявки.
type BrokerOrder struct {
	ID         string             // биржевой id ордера
	Comment    string             // метка robotID:positionID:side (формуется Executor'ом, 12g)
	Status     orders.OrderStatus // статус заявки из OrderState.Status
	TransactAt time.Time          // метка времени заявки (26a-iii: opened_at при наличии)
	AcceptAt   time.Time          // метка принятия заявки (fallback opened_at)
}

// pendingEntry — запись in-flight гейта pending[symbol] (решение [D], треб. 10).
// Хранит корреляцию по RequestID (A1) и id созданного draft-позиции; intent различает открытие
// (после успеха — MarkOpen) от закрытия (после успеха — ClosePosition существующей позиции).
type pendingEntry struct {
	requestID  uuid.UUID
	positionID string // draft-позиция (open) или существующая open-позиция (close)
	intent     events.Intent
	side       v1.Side // сторона открытия (для снапшота в память после open)
}

// metricsRecorder — счётчики сигналов и восстановления (новая поверхность, треб. 30, phase-7/9).
// По умолчанию no-op; провязка в monitoring/metrics.go через SetMetricsRecorder (phase-9).
//
// SignalRejected принимает robotID как значение-лейбл (M5/C2, треб. 11/30): фасад форсирует
// robotID первого аргумента на общем TradingRecorder; отдельный рекордер на робота не создаём.
type metricsRecorder interface {
	SignalPublished(symbol string)
	SignalRejected(robotID, symbol, reason string)
	PositionRestoreObserve(symbol string, seconds float64)
}

// nopMetrics — пустая реализация metricsRecorder по умолчанию.
type nopMetrics struct{}

func (nopMetrics) SignalPublished(string)                 {}
func (nopMetrics) SignalRejected(string, string, string)  {}
func (nopMetrics) PositionRestoreObserve(string, float64) {}

// brokerOutcome — исход классификации брокерской заявки при восстановлении (26a-iii..v).
type brokerOutcome int

const (
	brokerTerminal brokerOutcome = iota // терминальный неисполненный / неклассифицируемый → откат
	brokerFilled                        // FILLED/EXECUTED → open
	brokerActive                        // NEW/PARTIALLY_FILLED → pending
)

// classifyOrder разбивает статус заявки на исход восстановления. FILLED/EXECUTED трактуются
// РАВНОЗНАЧНО как «исполнено» (МИНОР-3, решение заказчика); NEW/PARTIALLY_FILLED — активная
// неисполненная; прочие (терминальные неисполненные: CANCELED/REJECTED/EXPIRED/FAILED/
// DENIED_BY_BROKER/REJECTED_BY_EXCHANGE и т.п.) — «нет подтверждения».
func classifyOrder(s orders.OrderStatus) brokerOutcome {
	switch s {
	case orders.OrderStatus_ORDER_STATUS_FILLED, orders.OrderStatus_ORDER_STATUS_EXECUTED:
		return brokerFilled
	case orders.OrderStatus_ORDER_STATUS_NEW, orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED:
		return brokerActive
	default:
		return brokerTerminal
	}
}

// sideString приводит v1.Side к строке хранения "BUY"/"SELL".
func sideString(s v1.Side) string {
	switch s {
	case v1.Side_SIDE_BUY:
		return "BUY"
	case v1.Side_SIDE_SELL:
		return "SELL"
	default:
		return "UNSPECIFIED"
	}
}

func reasonOrDef(reason, def string) string {
	if reason == "" {
		return def
	}
	return reason
}
