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
	CreatePosition(ctx context.Context, p *store.FinamPosition) error // впишет size/signal_entry_price (t-34)
	MarkOpen(ctx context.Context, id, openOrderID string, openedAt time.Time) error
	MarkOpening(ctx context.Context, id, openOrderID string) error // draft→opening (t-32)
	MarkFailed(ctx context.Context, id, reason string) error
	// (t-34) ClosePosition НЕ пишет close_price/commission/pnl (единый автор — трейд-лента).
	ClosePosition(ctx context.Context, id string, closeOrderID string, closedAt time.Time) error
	// SetSignalExitPrice пишет signal_exit_price на ПРИНЯТОМ close-сигнале (t-34 task-3.2; §7) — НЕ в MarkClosing.
	SetSignalExitPrice(ctx context.Context, id string, price float64) error
	// UpdatePositionMetrics пишет агрегаты позиции из трейд-ленты (t-34 task-4.3; NULL-поля → SQL NULL).
	UpdatePositionMetrics(ctx context.Context, id string, m store.PositionMetrics) error
	GetOpenPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error)
	GetDraftPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error)
	GetPositionByID(ctx context.Context, id string) (*store.FinamPosition, error)

	// t-27/t-32: персистентные транзиенты.
	MarkClosing(ctx context.Context, id, closeOrderID string, requestedAt time.Time) error       // open→closing
	RevertClosing(ctx context.Context, id string) error                                          // closing→open
	SetCloseOrderID(ctx context.Context, id, closeOrderID string) error                          // id у уже-closing, без аудита
	GetHeldPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error) // open|closing|opening
}

// localOrders — чтение/запись ЛОКАЛЬНЫХ заявок позиции (finam_orders). Реализуется *store.OrderStore.
// Чтение — для корнер-кейса восстановления draft (26a-viii) и расчёта остатка (closeSizeOfLocked);
// WriteThroughFill — монотонный write-through исполненного объёма заявки со стрима/GetOrders
// (t-32, треб. 15, AC-EDGE-STREAM.2): остаток позиции = filled(открывающей) − Σfilled(закрывающих).
type localOrders interface {
	GetOrdersByPositionID(ctx context.Context, positionID string) ([]*store.FinamOrder, error)
	// UpdateOrderFilledQuantity — монотонный write-through исполненного объёма заявки; filled —
	// ДЕСЯТИЧНЫЙ (t-34 §10, дробные лоты).
	UpdateOrderFilledQuantity(ctx context.Context, orderID, execID string, filled decimal.Decimal) error
	// GetOrderByID возвращает строку заявки из finam_orders по ОДНОМУ ИЗ двух биржевых id события
	// (OrderId/ExecId; nil при отсутствии) — фолбэк атрибуции события стрима при пустой comment-метке
	// (t-42, баг №2: брокер отдаёт id заявки несимметрично, поэтому матч по обоим; executor пишет
	// robot_id/position_id/side при создании заявки, связь ордер↔позиция восстанавливается из БД).
	GetOrderByID(ctx context.Context, orderID, execID string) (*store.FinamOrder, error)
}

// tradesStore — трейд-лента (finam_trades, t-34 task-4.1/4.2): идемпотентная вставка по trade_id
// (ON CONFLICT DO NOTHING) и выборка трейдов позиции для пересчёта агрегатов. Реализуется *store.TradeStore.
type tradesStore interface {
	Insert(ctx context.Context, t *store.FinamTrade) (inserted bool, err error)
	FindByPositionID(ctx context.Context, positionID string) ([]*store.FinamTrade, error)
}

// tradesReader — восстановление исполнений счёта (t-34, task-5.1/AC-HAPPY.9): одноразовый pull
// заявок-исполнений счёта за окно (GetTrades), приведённый к списку событий трейд-ленты. Реализация
// адаптера над client.AccountService.GetTrades + конвертацией AccountTrade→TradeEvent живёт в DI
// (фаза 6); nil на компоненте — восстановление не провязано (no-op).
type tradesReader interface {
	GetTrades(ctx context.Context, accountID string) ([]*events.TradeEvent, error)
}

// tradeRecoveryMetrics — наблюдаемость восстановления исполнений (t-34, task-5.1/AC-HAPPY.10, §7):
// завершённые проходы/ошибки/догон, ретраируемые попытки GetTrades, длительность recovery. No-op по
// умолчанию (провязка на TradingRecorder в DI - фаза 6/наблюдаемость). Recovery process-wide, robot-лейбла нет.
type tradeRecoveryMetrics interface {
	TradeRecoveryFinished()      // завершённый проход
	TradeRecoveryFailed()        // проход с ошибкой/деградацией (AC-ERR.2)
	TradeRecoveryReplayed()      // догнанный/дедуплицированный трейд после рестарта
	TradeRecoveryRetried(n int)  // суммарное число ретраируемых попыток GetTrades
	TradeRecoveryObserve(seconds float64) // длительность прохода
}

// nopTradeRecovery — пустая реализация tradeRecoveryMetrics по умолчанию (метрики не собираются).
type nopTradeRecovery struct{}

func (nopTradeRecovery) TradeRecoveryFinished()                       {}
func (nopTradeRecovery) TradeRecoveryFailed()                         {}
func (nopTradeRecovery) TradeRecoveryReplayed()                       {}
func (nopTradeRecovery) TradeRecoveryRetried(int)                     {}
func (nopTradeRecovery) TradeRecoveryObserve(float64)                 {}

// tradeLensMetrics — наблюдаемость трейд-ленты (t-34, task-6.4/треб. 21, AC-ERR.1/6): качество
// исполнения, атрибуция/классификация, сходимость/сверка, персист. No-op по умолчанию (провязка на
// monitoring.TradeLensMetrics в DI - фаза 6).
//
// Подписи robot/symbol-aware по схеме constraints §7 (норматив): лейблы {robot}/{robot,symbol}.
type tradeLensMetrics interface {
	TradeAttributed(robotID, method string)   // атрибуция по методу (order_id|comment)
	TradeRejectedExternal(robotID string, n int64) // сторонний/нерезолвимый трейд (robot неизвестен → "unknown")
	// TradeUnclassified — текущее ЧИСЛО неклассифицированных трейдов позиции (8.4/§9, gauge, Set не Inc):
	// выставляется на пересчёте. Счёт (не bool) — чтобы уровень отражал объём, а не только факт присутствия.
	TradeUnclassified(robotID string, count int)
	TradeReplayed()                           // дубль trade_id (реплей) — без robot-лейбла (приказ §7)
	TradePersistFail(robotID string)          // фатальный сбой персиста (AC-ERR.1)
	TradeVolumeMismatch(robotID string)       // рассинхрон сумм после сходимости (AC-ERR.6)
	TradePartialEntrySet(robotID string, partial bool)  // Set-состояние частичного открытия (8.4, gauge)
	TradeUnconvergedSet(robotID string, unconverged bool) // Set-состояние «не сведена и после recovery» (8.4, gauge)
	TradeLagObserve(robotID string, seconds float64) // задержка исполнение−сигнал на применяющем пути (8.5)
	TradeQualityObserve(robotID, symbol string, entry, exit, profit float64) // качество закрытой позиции (без lag)
	TradeQueueDepth(robotID, symbol string, depth int) // глубина FIFO-очереди позиции (§7)
}

// nopTradeLens — пустая реализация tradeLensMetrics по умолчанию.
type nopTradeLens struct{}

func (nopTradeLens) TradeAttributed(string, string)                  {}
func (nopTradeLens) TradeRejectedExternal(string, int64)             {}
func (nopTradeLens) TradeUnclassified(string, int)                   {}
func (nopTradeLens) TradeReplayed()                                  {}
func (nopTradeLens) TradePersistFail(string)                         {}
func (nopTradeLens) TradeVolumeMismatch(string)                      {}
func (nopTradeLens) TradePartialEntrySet(string, bool)               {}
func (nopTradeLens) TradeUnconvergedSet(string, bool)                {}
func (nopTradeLens) TradeLagObserve(string, float64)                 {}
func (nopTradeLens) TradeQualityObserve(string, string, float64, float64, float64) {}
func (nopTradeLens) TradeQueueDepth(string, string, int)             {}

// ordersReader — чтение брокерских заявок счёта для восстановления draft (треб. 12g/26a-i).
// Узкий срез order_management.OrderPlacer.GetOrders, приведённый к DTO-срезу в адаптере main.go
// (V-17): пакет не зависит от grpc-контейнера ответа, а лишь от минимального среза заявки.
type ordersReader interface {
	GetOrders(ctx context.Context, accountID string) ([]BrokerOrder, error)
}

// BrokerOrder — минимальный срез брокерской заявки, нужный для классификации draft при
// восстановлении (26a-iii..v): id, метка comment (12g), статус, временные метки и исполненный
// объём заявки.
type BrokerOrder struct {
	ID             string             // биржевой id ордера
	ExecID         string             // альтернативный биржевой id (исполнение); связка OrderId/ExecId (t-42, баг №2)
	Comment        string             // метка robotID:positionID:side (формуется Executor'ом, 12g)
	Status         orders.OrderStatus // статус заявки из OrderState.Status
	TransactAt     time.Time          // метка времени заявки (26a-iii: opened_at при наличии)
	AcceptAt       time.Time          // метка принятия заявки (fallback opened_at)
	FilledQuantity int64              // исполненный объём заявки (t-32: авторитет для размера закрытия)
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
// t-26 (M2, AC-HAPPY.1): ВСЕ методы несут robotID как значение-лейбл на общем TradingRecorder
// (сигналы/восстановление атрибутируются роботом; отдельный рекордер на робота не создаём).
// SignalRejected/PositionRestoreObserve принимают robotID, фасад форсирует f.robotID.
type metricsRecorder interface {
	SignalPublished(robotID, symbol string)
	SignalRejected(robotID, symbol, reason string)
	PositionRestoreObserve(robotID string, seconds float64)
}

// nopMetrics — пустая реализация metricsRecorder по умолчанию.
type nopMetrics struct{}

func (nopMetrics) SignalPublished(string, string)        {}
func (nopMetrics) SignalRejected(string, string, string) {}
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

// ptrFloat возвращает указатель на float64 (для *float64-полей позиции signal_*_price); nil при nil-входе.
func ptrFloat(v *float64) *float64 {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}

// ptrStr возвращает указатель на строку (для *string-полей позиции/трейда).
func ptrStr(s string) *string { return &s }

func reasonOrDef(reason, def string) string {
	if reason == "" {
		return def
	}
	return reason
}
