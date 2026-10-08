// Package executor — Executor, единственный исполнитель заявок робота (T-21, треб. 12/12a–12f,
// 21–23, 31; AC-HAPPY.3, AC-EDGE.5/9/10, AC-RACE.1/3/7, AC-ERR.1/7/8).
//
// Executor вызывается ВОРКЕРОМ РОБОТА inline (T-22): получает готовый ExecutionRequest от сегмента,
// размещает ордер у брокера через OrderPlacer, персистит строку заявки в finam_orders (с обязательным
// position_id из ExecutionRequest.PositionID — связывание order↔position на создании заявки, без
// пост-хок SetPositionID, реш. [G]) и возвращает ExecutionResult как value-object (НЕ публикует).
//
// Semantics результата: success возвращается ТОЛЬКО если заявка и размещена, и УСПЕШНО сохранена
// в finam_orders. Сбой персиста ордера — КРИТИЧЕН (AC-ERR.6/7): размещённый у брокера ордер без
// строки в БД — рассинхронизация, при которой роботу нельзя продолжать торговлю. Executor сам
// НЕ останавливает робота (K1): он возвращает ExecutionResult{Success:false, Critical:true}, а
// остановку выполняет воркер/фасад per-робот по этому признаку (AC-ERR.6/7, треб. 23).
//
// Идемпотентность исполнения (AC-RACE.1, треб. 12e): дедупликация по RequestID чисто на стороне
// Executor — один RequestID → ровно один PlaceOrder у брокера, при at-least-once доставке
// повторная обработка того же запроса не создаёт двойной ордер.
//
// Механика блокировок (V-20, треб. 31): sync.Mutex закрывает только память (idempotency-набор) и
// никогда не удерживается поверх медленных вызовов (PlaceOrder, SQL) — иначе в цепочке воркера
// повторный Lock() даёт самодедлок. PlaceOrder/SQL — вне лока.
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
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// orderPlacer — размещение ордеров у брокера (реализуется order_management.OrderPlacer).
// Executor размещает заявку с меткой comment (треб. 12g, AC-HAPPY.17): единственный, кто знает
// robotID/positionID/side (из ExecutionRequest) — он формирует comment и передаёт в placer.
type orderPlacer interface {
	ValidateAccount(expectedAccount string) error
	// PlaceOrderWithComment размещает заявку с десятичным размером (t-34 §10): дробные лоты
	// доходят до брокера без потери дроби (размер — decimal, направление — side).
	PlaceOrderWithComment(ctx context.Context, expectedAccount string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error)
}

// orderStore — узкая персистентность заявок в finam_orders (реализуется *store.OrderStore).
// Персист ордера КРИТИЧЕН (AC-ERR.7): success-результат публикуется только после успешного
// CreateOrder; при сбое сохранения размещённого ордера робот немедленно останавливается.
type orderStore interface {
	ValidatePositionScope(ctx context.Context, accountID, positionID, robotID string) error
	CheckLegacyPosition(ctx context.Context, accountID, positionID string) error
	CreateOrderRef(ctx context.Context, accountID string, o *store.FinamOrder) (types.OrderRef, bool, error)
}

// metricsRecorder — счётчики исполнения (новая поверхность, треб. 30, phase-7). По умолчанию no-op
// (провязка в monitoring/metrics.go — на этапе метрик; счётчик execution_failure_total — AC-ERR.1).
//
// t-26 (M2, AC-HAPPY.1): ВСЕ методы несут robotID (из ExecutionRequest, треб. A.3): исполнитель —
// общий на процесс, robotID исполнитель знает из req.RobotID, поэтому атрибуция не теряется.
type metricsRecorder interface {
	ExecutionRequested(robotID, symbol string)
	ExecutionSucceeded(robotID, symbol string)
	ExecutionFailed(robotID, symbol string)
	OrderPlaceObserve(robotID string, seconds float64)
}

// nopMetrics — пустая реализация metricsRecorder по умолчанию.
type nopMetrics struct{}

func (nopMetrics) ExecutionRequested(string, string) {}
func (nopMetrics) ExecutionSucceeded(string, string) {}
func (nopMetrics) ExecutionFailed(string, string)    {}
func (nopMetrics) OrderPlaceObserve(string, float64) {}

// Executor — единственный исполнитель заявок (треб. 12). ОБЩИЙ на процесс (A2): метрики — процессные
// (M4, треб. 35); per-роботная семантика общего Executor — будущий задел (T-24), поведение в T-23 не
// меняется. В T-22 Executor перестал быть подписчиком execution.request и вызывается ВОРКЕРОМ РОБОТА
// INLINE (Place): на входе — готовый ExecutionRequest от сегмента, на выходе — исход размещения
// (ExecutionResult как value-object, НЕ публикуется). Эскалацию Executor НЕ выполняет (K1): при
// критическом сбое персиста размещённого ордера возвращает ExecutionResult{Success:false, Critical:true},
// а остановку робота делает воркер/фасад per-робот по этому признаку (AC-ERR.6/7, треб. 23).
type Executor struct {
	placer  orderPlacer
	orders  orderStore
	logger  *zap.Logger
	metrics metricsRecorder

	mu   sync.Mutex
	seen map[uuid.UUID]struct{} // RequestID -> уже обработан (идемпотентность AC-RACE.1)
}

// NewExecutor создаёт Executor. Примечание (реш. на этапе исполнения T-21): в отличие от требования
// 12a/24 (вариант без store), Executor принимает orderStore — без неё НЕВОЗМОЖЕН персист ордера
// (треб. 12b/AC-HAPPY.3): строка заявки пишется из ExecutionRequest с обязательным PositionID (12f).
// logger необязателен. Подписки на шину НЕТ — Executor вызывается воркером робота inline (T-22).
func NewExecutor(placer orderPlacer, orders orderStore, logger *zap.Logger) (*Executor, error) {
	return &Executor{
		placer:  placer,
		orders:  orders,
		logger:  logger,
		metrics: nopMetrics{},
		seen:    map[uuid.UUID]struct{}{},
	}, nil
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

// Place размещает ордер inline (вызывается воркером робота в его горутине), персистит заявку и
// возвращает готовый исход размещения (ExecutionResult value-object, НЕ публикуется — цепочка в
// одной горутине, VАРИАНТ A/Q6). Идемпотентность по RequestID (AC-RACE.1): помечаем запрос
// обработанным до PlaceOrder, чтобы повторная доставка (at-least-once) не создала двойной ордер;
// дубль → (nil, nil) — воркеру обрабатывать нечего (результат уже применён). PlaceOrder/SQL — вне лока.
//
// Исход в res: Success — принято + заявка сохранена; отклонение (не ушло брокеру, AC-ERR.1) —
// Success:false, Critical:false; КРИТИЧЕСКИЙ сбой персиста размещённого ордера (AC-ERR.3/7) —
// Success:false, Critical:true → воркер/фасад эскалирует робота. Функция сама error не возвращает:
// все исходы (в т.ч. отказ брокера) — детерминированные бизнес-исходы, а не ошибки цепочки.
func (e *Executor) Place(ctx context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error) {
	if err := e.placer.ValidateAccount(req.AccountID); err != nil {
		return nil, errors.Wrap(err, "execution process account validation failed")
	}
	if err := e.orders.ValidatePositionScope(ctx, req.AccountID, req.PositionID, req.RobotID); err != nil {
		return nil, errors.Wrap(err, "execution request scope validation failed")
	}
	if err := e.orders.CheckLegacyPosition(ctx, req.AccountID, req.PositionID); err != nil {
		return nil, errors.Wrap(err, "execution request legacy identity guard failed")
	}
	// (1) Короткий Lock — дедуп по RequestID ДО сети (AC-RACE.1).
	e.mu.Lock()
	if _, dup := e.seen[req.RequestID]; dup {
		e.mu.Unlock()
		e.logger.Debug("duplicate execution request ignored",
			zap.String("robot_id", req.RobotID), zap.String("robot_name", req.RobotName), zap.String("run_id", req.RunID),
			zap.String("request_id", req.RequestID.String()), zap.String("symbol", req.Symbol))
		return nil, nil
	}
	e.seen[req.RequestID] = struct{}{}
	metrics := e.metrics
	e.mu.Unlock()
	return e.place(ctx, req, metrics)
}

// PlaceRetry размещает близ-ордер ПОВТОРНО БЕЗ подавления дубликатом по RequestID (t-43, T-3/AC-EDGE.6):
// фасад зовёт его ТОЛЬКО после подтверждённого «заявка не создана» (err != nil ИЛИ !Success && !Critical)
// и строго последовательно — повторного двойного размещения не возникает. Обычный Place и его дедуп не
// меняются (дедуп продолжает защищать at-least-once-доставку исходного логического запроса). В остальном
// поведение идентично Place (размещение + персист + результат).
func (e *Executor) PlaceRetry(ctx context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error) {
	if err := e.placer.ValidateAccount(req.AccountID); err != nil {
		return nil, errors.Wrap(err, "execution process account validation failed")
	}
	if err := e.orders.ValidatePositionScope(ctx, req.AccountID, req.PositionID, req.RobotID); err != nil {
		return nil, errors.Wrap(err, "execution retry scope validation failed")
	}
	if err := e.orders.CheckLegacyPosition(ctx, req.AccountID, req.PositionID); err != nil {
		return nil, errors.Wrap(err, "execution retry legacy identity guard failed")
	}
	e.mu.Lock()
	metrics := e.metrics
	e.mu.Unlock()
	return e.place(ctx, req, metrics)
}

// place — общий внутренний путь размещения/персиста для Place и PlaceRetry (вызывается вне RequestID-дедупа).
func (e *Executor) place(ctx context.Context, req *events.ExecutionRequest, metrics metricsRecorder) (*events.ExecutionResult, error) {
	metrics.ExecutionRequested(req.RobotID, req.Symbol)

	// (2) Вне лока — размещение ордера у брокера (таймаут ограничен OrderPlaceTimeout).
	// Латентность запроса к брокеру фиксируется в order_place_duration (треб. 30, V-22).
	// Метка заявки comment = robotID:positionID:side формируется Executor'ом (треб. 12g) —
	// единственным, кто знает robotID/positionID/side из ExecutionRequest; используется при
	// восстановлении позиции через поиск брокерской заявки (треб. 26a).
	comment := fmt.Sprintf("%s:%s:%s", req.RobotID, req.PositionID, sideString(req.Side))
	placeCtx, cancel := context.WithTimeout(ctx, config.OrderPlaceTimeout)
	placeStart := time.Now()
	order, state, err := e.placer.PlaceOrderWithComment(placeCtx, req.AccountID, req.Side, req.Symbol, req.Size, comment)
	cancel()
	metrics.OrderPlaceObserve(req.RobotID, time.Since(placeStart).Seconds())
	if err != nil {
		// AC-ERR.1: сбой размещения → result{success:false}; воркер применит draft→failed.
		metrics.ExecutionFailed(req.RobotID, req.Symbol)
		e.logger.Warn("order placement failed",
			zap.String("robot_id", req.RobotID), zap.String("robot_name", req.RobotName), zap.String("run_id", req.RunID),
			zap.String("request_id", req.RequestID.String()), zap.String("symbol", req.Symbol),
			zap.String("side", sideString(req.Side)), zap.String("size", req.Size.String()), zap.Error(err))
		return &events.ExecutionResult{
			RequestID: req.RequestID,
			Success:   false,
			Reason:    err.Error(),
		}, nil
	}
	filled, quantityErr := quantityFromOrderState(state, req.AccountID, "place_response", true)
	if quantityErr != nil {
		metrics.ExecutionFailed(req.RobotID, req.Symbol)
		var failure *types.QuantityFailure
		if errors.As(quantityErr, &failure) {
			failure.RequestID = req.RequestID.String()
			if state != nil {
				failure.OrderID = state.GetOrderId()
				failure.ExecID = state.GetExecId()
			}
		}
		e.logger.Error("order placement returned invalid filled quantity",
			zap.String("account", req.AccountID), zap.String("request_id", req.RequestID.String()),
			zap.String("source", "place_response"), zap.Error(quantityErr))
		return &events.ExecutionResult{RequestID: req.RequestID, Success: false,
			QuantityFailure: failure, Reason: quantityErr.Error()}, nil
	}

	// (3) Вне лока — персист заявки (12b/12f): position_id из ExecutionRequest — атомарно с заявкой.
	// Персист КРИТИЧЕН (AC-ERR.7): success возвращается только если строка заявки сохранена. Ордер
	// уже размещён у брокера, но при сбое сохранения продолжение торговли с рассинхронизацией
	// (ордер без записи в finam_orders) недопустимо — немедленный Critical-исход.
	ref, err := e.persistOrder(ctx, req, order, state, filled)
	if err != nil {
		metrics.ExecutionFailed(req.RobotID, req.Symbol)
		// K1/AC-ERR.6/7: ордер размещён у брокера, но заявка НЕ сохранена — КРИТИЧЕСКИЙ сбой
		// (рассинхронизация: ордер без записи в finam_orders). Executor сам не останавливает робота —
		// возвращает Success:false, Critical:true, а воркер/фасад эскалирует робота per-робот.
		e.logger.Error("CRITICAL order placed but not persisted",
			zap.String("robot_id", req.RobotID), zap.String("robot_name", req.RobotName), zap.String("run_id", req.RunID),
			zap.String("request_id", req.RequestID.String()), zap.String("symbol", req.Symbol), zap.Error(err))
		return &events.ExecutionResult{
			RequestID: req.RequestID,
			Success:   false,
			Critical:  true,
			Reason:    fmt.Sprintf("order placed but not persisted: %v", err),
		}, nil
	}

	// (4) Исход успеха (12d: success = задача принята + заявка сохранена).
	metrics.ExecutionSucceeded(req.RobotID, req.Symbol)
	e.logger.Info("order placed",
		zap.String("robot_id", req.RobotID), zap.String("robot_name", req.RobotName), zap.String("run_id", req.RunID),
		zap.String("request_id", req.RequestID.String()),
		zap.String("order_id", ref.OrderID), zap.String("exec_id", ref.ExecID),
		zap.String("symbol", req.Symbol), zap.String("side", sideString(req.Side)),
		zap.String("size", req.Size.String()), zap.String("position_id", req.PositionID))
	return &events.ExecutionResult{
		RequestID:      req.RequestID,
		OrderID:        ref.OrderID,
		OrderRef:       ref,
		Success:        true,
		FilledQuantity: filled,
	}, nil
}

// persistOrder сохраняет заявку в finam_orders по данным Order/OrderState и ExecutionRequest.
// Возвращает ошибку при сбое CreateOrder (критично — см. Place/AC-ERR.7).
func (e *Executor) persistOrder(ctx context.Context, req *events.ExecutionRequest, order *orders.Order, state *orders.OrderState, filled types.OptionalDecimal) (types.OrderRef, error) {
	if order == nil || state == nil || (state.OrderId == "" && state.ExecId == "") {
		return types.OrderRef{}, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "broker response has no OrderId or ExecId"}
	}
	status := ordersStatusString(state)
	o := &store.FinamOrder{
		AccountID:             req.AccountID,
		OrderID:               state.OrderId,
		ExecID:                state.ExecId, // связка OrderId/ExecId (t-42, баг №2): атрибуция по любому ключу
		RobotID:               strPtr(req.RobotID),
		RunID:                 strPtr(req.RunID),
		PositionID:            req.PositionID,
		Side:                  sideString(req.Side),
		Symbol:                req.Symbol,
		Status:                &status,
		Quantity:              gdecToDecimal(order.Quantity),
		FilledQuantity:        filled.Value,
		FilledQuantityPresent: filled.Present,
		TransactAt:            tsToTimePtr(state.TransactAt),
	}
	ref, _, err := e.orders.CreateOrderRef(ctx, req.AccountID, o)
	if err != nil {
		return types.OrderRef{}, errors.Wrapf(err, "failed to persist order %s/%s", o.OrderID, o.ExecID)
	}
	if err := ref.Validate(); err != nil {
		return types.OrderRef{}, err
	}
	if ref.AccountID != req.AccountID {
		return types.OrderRef{}, &types.OwnerMismatchError{Entity: "persisted order"}
	}
	if (state.OrderId != "" && ref.OrderID != state.OrderId) || (state.ExecId != "" && ref.ExecID != state.ExecId) {
		return types.OrderRef{}, &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "persisted broker aliases differ from response"}
	}
	return ref, nil
}

// orderIDOf возвращает только typed OrderId. ExecId никогда не подставляется в namespace O.
func orderIDOf(state *orders.OrderState) string {
	if state == nil {
		return ""
	}
	return state.OrderId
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

// gdecToDecimal конвертирует google-type decimal (строка value) в shopspring decimal (t-34 §10:
// дробные лоты персистятся в NUMERIC без потери). nil/пустая строка → decimal.Zero.
func gdecToDecimal(d *decimalpb.Decimal) decimal.Decimal {
	if d == nil || d.Value == "" {
		return decimal.Zero
	}
	dec, err := decimal.NewFromString(d.Value)
	if err != nil {
		return decimal.Zero
	}
	return dec
}

func quantityFromOrderState(state *orders.OrderState, accountID, source string, responseReceived bool) (types.OptionalDecimal, error) {
	if state == nil || state.GetExecutedQuantity() == nil {
		return types.ParseOptionalQuantity(nil, accountID, source, responseReceived)
	}
	raw := state.GetExecutedQuantity().GetValue()
	return types.ParseOptionalQuantity(&raw, accountID, source, responseReceived)
}
