// Package executor — Executor, единственный исполнитель заявок робота (T-21, треб. 12/12a–12f,
// 21–23, 31; AC-HAPPY.3, AC-EDGE.5/9/10, AC-RACE.1/3/7, AC-ERR.1/7/8).
//
// Executor подписан на execution.request: получает ExecutionRequest от PositionManager,
// размещает ордер у брокера через OrderPlacer, персистит строку заявки в finam_orders
// (с обязательным position_id из ExecutionRequest.PositionID — связывание order↔position на
// создании заявки, без пост-хок SetPositionID, реш. [G]) и публикует ExecutionResult.
//
// Semantics результата: success публикуется ТОЛЬКО если заявка и размещена, и УСПЕШНО сохранена
// в finam_orders. Сбой персиста ордера — КРИТИЧЕН (AC-ERR.6/7): размещённый у брокера ордер без
// строки в БД — рассинхронизация, при которой роботу нельзя продолжать торговлю. Executor сам
// НЕ останавливает робота (K1): он публикует ExecutionResult{Success:false, Critical:true}, а
// остановку выполняет PM/фасад per-робот по этому признаку (AC-ERR.6), переводя draft→failed и
// снимая pending.
//
// Идемпотентность исполнения (AC-RACE.1, треб. 12e): дедупликация по RequestID чисто на стороне
// Executor — один RequestID → ровно один PlaceOrder у брокера, при at-least-once доставке
// повторная обработка того же запроса не создаёт двойной ордер.
//
// Механика блокировок (V-20, треб. 31): sync.Mutex закрывает только память (idempotency-набор,
// started) и никогда не удерживается поверх медленных вызовов (PlaceOrder, SQL, Publish с
// синхронной доставкой) — иначе в синхронной цепочке Signal→PM→Executor→Result повторный Lock()
// даёт самодедлок. PlaceOrder/SQL/Publish — вне лока.
package executor

import (
	"context"
	"fmt"
	"sync"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/victor-diditskiy/finam-downloader/internal/config"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// orderPlacer — размещение ордеров у брокера (реализуется order_management.OrderPlacer).
// Executor размещает заявку с меткой comment (треб. 12g, AC-HAPPY.17): единственный, кто знает
// robotID/positionID/side (из ExecutionRequest) — он формирует comment и передаёт в placer.
type orderPlacer interface {
	PlaceOrderWithComment(ctx context.Context, side v1.Side, symbol string, size int, comment string) (*orders.Order, *orders.OrderState, error)
}

// orderStore — узкая персистентность заявок в finam_orders (реализуется *store.OrderStore).
// Персист ордера КРИТИЧЕН (AC-ERR.7): success-результат публикуется только после успешного
// CreateOrder; при сбое сохранения размещённого ордера робот немедленно останавливается.
type orderStore interface {
	CreateOrder(ctx context.Context, o *store.FinamOrder) (bool, error)
}

// bus — шина событий (реализуется *events.InMemoryBus).
type bus interface {
	Publish(ctx context.Context, ev events.Event) error
	Subscribe(topic string, h events.Handler) (events.Subscription, error)
}

// metricsRecorder — счётчики исполнения (новая поверхность, треб. 30, phase-7). По умолчанию no-op
// (провязка в monitoring/metrics.go — на этапе метрик; счётчик execution_failure_total — AC-ERR.1).
type metricsRecorder interface {
	ExecutionRequested(symbol string)
	ExecutionSucceeded(symbol string)
	ExecutionFailed(symbol string)
	OrderPlaceObserve(symbol string, seconds float64)
}

// nopMetrics — пустая реализация metricsRecorder по умолчанию.
type nopMetrics struct{}

func (nopMetrics) ExecutionRequested(string)         {}
func (nopMetrics) ExecutionSucceeded(string)         {}
func (nopMetrics) ExecutionFailed(string)            {}
func (nopMetrics) OrderPlaceObserve(string, float64) {}

// Executor — единственный исполнитель заявок (треб. 12). ОБЩИЙ на процесс (A2): started/Start/Stop и
// метрики — процессные (M4, треб. 35); per-роботная семантика общего Executor — будущий задел (T-24),
// поведение в T-23 не меняется. Эскалацию Executor НЕ выполняет (K1): при критическом сбое персиста
// размещённого ордера он публикует ExecutionResult{Success:false, Critical:true}, а остановку робота
// делает фасад per-робот по этому признаку (AC-ERR.6).
type Executor struct {
	bus     bus
	placer  orderPlacer
	orders  orderStore
	logger  *zap.Logger
	metrics metricsRecorder

	mu      sync.Mutex
	started bool
	seen    map[uuid.UUID]struct{} // RequestID -> уже обработан (идемпотентность AC-RACE.1)
}

// NewExecutor создаёт Executor и регистрирует подписку на execution.request (треб. 12a/24;
// активация обработки — через Start(), V-13). Примечание (реш. на этапе исполнения T-21):
// в отличие от требования 12a/24 (вариант без store), Executor принимает orderStore — без неё
// НЕВОЗМОЖЕН персист ордера (треб. 12b/AC-HAPPY.3): строка заявки пишется из ExecutionRequest
// с обязательным PositionID (12f). Инъекция store в конструктор — единый паттерн с
// position.NewPositionBook(bus, positions, localOrders, orders, ...). logger необязателен.
func NewExecutor(bus bus, placer orderPlacer, orders orderStore, logger *zap.Logger) (*Executor, error) {
	e := &Executor{
		bus:     bus,
		placer:  placer,
		orders:  orders,
		logger:  logger,
		metrics: nopMetrics{},
		seen:    map[uuid.UUID]struct{}{},
	}
	// Ошибка подписки не подавляется: робот, стартующий без обработчика Executor'а, молча не
	// размещал бы ордера. Subscribe возвращает ошибку при пустом топике/нил-хендлере — тут
	// структурно недостижимо, но контрактный сбой обязан всплыть наружу, а не уснуть.
	if _, err := bus.Subscribe(events.TopicExecutionRequest, e.handleExecutionRequest); err != nil {
		return nil, errors.Wrap(err, "failed to subscribe executor to execution.request")
	}
	return e, nil
}

// SetMetricsRecorder заменяет счётчик исполнения (по умолчанию no-op). Планируется к провязке
// в monitoring/metrics.go на этапе метрик (треб. 30).
func (e *Executor) SetMetricsRecorder(r metricsRecorder) {
	if r == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.metrics = r
}

// Start активирует обработку подписанных событий (V-13, треб. 24 step 7).
func (e *Executor) Start() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.started = true
}

// Stop деактивирует обработку событий (graceful shutdown, треб. 23/24; AC-RACE.6).
func (e *Executor) Stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.started = false
}

// handleExecutionRequest — вход подписки execution.request (треб. 12/12e).
func (e *Executor) handleExecutionRequest(ctx context.Context, ev events.Event) error {
	req, ok := ev.(*events.ExecutionRequest)
	if !ok {
		return nil
	}
	e.onExecutionRequest(ctx, req)
	return nil
}

// onExecutionRequest размещает ордер, персистит заявку и публикует ExecutionResult (V-20).
// Идемпотентность по RequestID (AC-RACE.1): помечаем запрос обработанным до PlaceOrder, чтобы
// повторная доставка (at-least-once) не создала двойной ордер. PlaceOrder/SQL/Publish — вне лока.
func (e *Executor) onExecutionRequest(ctx context.Context, req *events.ExecutionRequest) {
	if !e.isStarted() {
		return
	}

	// (1) Короткий Lock — дедуп и счётчик ДО публикаций/сети (AC-RACE.1).
	e.mu.Lock()
	if _, dup := e.seen[req.RequestID]; dup {
		e.mu.Unlock()
		e.logger.Debug("duplicate execution request ignored",
			zap.String("request_id", req.RequestID.String()), zap.String("symbol", req.Symbol))
		return
	}
	e.seen[req.RequestID] = struct{}{}
	metrics := e.metrics
	e.mu.Unlock()
	metrics.ExecutionRequested(req.Symbol)

	// (2) Вне лока — размещение ордера у брокера (таймаут ограничен OrderPlaceTimeout).
	// Латентность запроса к брокеру фиксируется в order_place_duration (треб. 30, V-22).
	// Метка заявки comment = robotID:positionID:side формируется Executor'ом (треб. 12g) —
	// единственным, кто знает robotID/positionID/side из ExecutionRequest; используется при
	// восстановлении позиции через поиск брокерской заявки (треб. 26a).
	comment := fmt.Sprintf("%s:%s:%s", req.RobotID, req.PositionID, sideString(req.Side))
	placeCtx, cancel := context.WithTimeout(ctx, config.OrderPlaceTimeout)
	placeStart := time.Now()
	order, state, err := e.placer.PlaceOrderWithComment(placeCtx, req.Side, req.Symbol, req.Size, comment)
	cancel()
	metrics.OrderPlaceObserve(req.Symbol, time.Since(placeStart).Seconds())
	if err != nil {
		// AC-ERR.1: сбой размещения → result{success:false}; PM переведёт draft→failed.
		metrics.ExecutionFailed(req.Symbol)
		e.logger.Warn("order placement failed",
			zap.String("request_id", req.RequestID.String()), zap.String("symbol", req.Symbol),
			zap.String("side", sideString(req.Side)), zap.Int("size", req.Size), zap.Error(err))
		_ = e.bus.Publish(ctx, &events.ExecutionResult{
			RequestID: req.RequestID,
			Success:   false,
			Reason:    err.Error(),
		})
		return
	}

	// (3) Вне лока — персист заявки (12b/12f): position_id из ExecutionRequest — атомарно с заявкой.
	// Персист КРИТИЧЕН (AC-ERR.7): success публикуется только если строка заявки сохранена. Ордер
	// уже размещён у брокера, но при сбое сохранения продолжение торговли с рассинхронизацией
	// (ордер без записи в finam_orders) недопустимо — немедленный стоп + failure-результат.
	if err := e.persistOrder(ctx, req, order, state); err != nil {
		metrics.ExecutionFailed(req.Symbol)
		// K1/AC-ERR.6: ордер размещён у брокера, но заявка НЕ сохранена — КРИТИЧЕСКИЙ сбой
		// (рассинхронизация: ордер без записи в finam_orders). Executor сам не останавливает робота —
		// публикует ExecutionResult{Success:false, Critical:true}, остановку делает фасад per-робот
		// по этому признаку (эскалация убрана из общего Executor, K1).
		e.logger.Error("CRITICAL order placed but not persisted",
			zap.String("request_id", req.RequestID.String()), zap.String("symbol", req.Symbol), zap.Error(err))
		_ = e.bus.Publish(ctx, &events.ExecutionResult{
			RequestID: req.RequestID,
			Success:   false,
			Critical:  true,
			Reason:    fmt.Sprintf("order placed but not persisted: %v", err),
		})
		return
	}

	// (4)н Публикация результата исполения (12d: success = задача принята + заявка сохранена).
	metrics.ExecutionSucceeded(req.Symbol)
	e.logger.Info("order placed",
		zap.String("request_id", req.RequestID.String()),
		zap.String("order_id", orderIDOf(state)),
		zap.String("symbol", req.Symbol), zap.String("side", sideString(req.Side)),
		zap.Int("size", req.Size), zap.String("position_id", req.PositionID))
	_ = e.bus.Publish(ctx, &events.ExecutionResult{
		RequestID:      req.RequestID,
		OrderID:        orderIDOf(state),
		Success:        true,
		FilledQuantity: gdecToInt64(state.ExecutedQuantity),
	})
}

// persistOrder сохраняет заявку в finam_orders по данным Order/OrderState и ExecutionRequest.
// Возвращает ошибку при сбое CreateOrder (критично — см. onExecutionRequest/AC-ERR.7).
func (e *Executor) persistOrder(ctx context.Context, req *events.ExecutionRequest, order *orders.Order, state *orders.OrderState) error {
	status := ordersStatusString(state)
	o := &store.FinamOrder{
		OrderID:        orderIDOf(state),
		RobotID:        strPtr(req.RobotID),
		RunID:          strPtr(req.RunID),
		PositionID:     req.PositionID,
		Side:           sideString(req.Side),
		Symbol:         req.Symbol,
		Status:         &status,
		Quantity:       gdecToInt64(order.Quantity),
		FilledQuantity: gdecToInt64(state.ExecutedQuantity),
		TransactAt:     tsToTimePtr(state.TransactAt),
	}
	if _, err := e.orders.CreateOrder(ctx, o); err != nil {
		return errors.Wrapf(err, "failed to persist order %s", o.OrderID)
	}
	return nil
}

func (e *Executor) isStarted() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.started
}

// orderIDOf возвращает биржевой id ордера из состояния (ключ идемпотентности finam_orders.order_id).
// При отсутствии OrderId фолбэк на ExecId (идентификатор исполнения) — заявка/результат несут
// единый id и после исполнения (AC-EDGE: прежний сойдёт, когда брокер отдаёт только ExecId).
func orderIDOf(state *orders.OrderState) string {
	if state == nil {
		return ""
	}
	if state.OrderId != "" {
		return state.OrderId
	}

	return state.ExecId
}

// sideString приводит v1.Side к хранимой форме "BUY"/"SELL" (прочее — "UNSPECIFIED").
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

// ordersStatusString возвращает строковое представление статуса заявки (лучше логирования).
func ordersStatusString(state *orders.OrderState) string {
	if state == nil {
		return ""
	}
	return state.Status.String()
}

// strPtr возвращает указатель на строку (для *string-полей FinamOrder).
func strPtr(s string) *string { return &s }

// tsToTimePtr конвертирует proto-timestamp в *time.Time (nil при отсутствии времени).
func tsToTimePtr(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime().UTC()
	return &t
}

// gdecToInt64 конвертирует google-type decimal (строка value) в int64 (ДЕС.часть отбрасывается).
func gdecToInt64(d *decimalpb.Decimal) int64 {
	if d == nil || d.Value == "" {
		return 0
	}
	dec, err := decimal.NewFromString(d.Value)
	if err != nil {
		return 0
	}
	return dec.IntPart()
}
