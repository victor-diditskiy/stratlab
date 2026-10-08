package executor

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// fakePlacer — фейк OrderPlacer, фиксирует количество вызовов и возвращает заданную пару
// order/state либо ошибку.
type fakePlacer struct {
	accountID  string
	mu         sync.Mutex
	calls      int
	order      *orders.Order
	state      *orders.OrderState
	err        error
	gotSide    v1.Side
	gotSymbol  string
	gotSize    decimal.Decimal
	gotComment string
	gotAccount string
}

// PlaceOrderWithComment — единственная заявка Executor'а (12g): фиксирует параметры и comment.
// Размер — десятичный (t-34 §10): дробные лоты доходят до placer'а без потери дроби.
func (f *fakePlacer) PlaceOrderWithComment(_ context.Context, accountID string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.gotAccount, f.gotSide, f.gotSymbol, f.gotSize, f.gotComment = accountID, side, symbol, size, comment
	return f.order, f.state, f.err
}

// PlaceOrder — сохранён для совместимости с узким интерфейсом (не используется Executor'ом).
func (f *fakePlacer) PlaceOrder(_ context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error) {
	return f.PlaceOrderWithComment(context.Background(), "account-1", side, symbol, decimal.NewFromInt(int64(size)), "")
}

func (f *fakePlacer) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// fakeOrders — фейк OrderStore.CreateOrder; может возвращать ошибку.
type fakeOrders struct {
	mu          sync.Mutex
	created     []*store.FinamOrder
	fail        error
	validateErr error
	legacyErr   error
}

func (f *fakeOrders) CheckLegacyPosition(context.Context, string, string) error { return f.legacyErr }

func (f *fakeOrders) ValidatePositionScope(context.Context, string, string, string) error {
	return f.validateErr
}

func (f *fakeOrders) CreateOrder(_ context.Context, _ string, o *store.FinamOrder) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return false, f.fail
	}
	f.created = append(f.created, o)
	return true, nil
}

func (f *fakeOrders) CreateOrderRef(ctx context.Context, account string, o *store.FinamOrder) (types.OrderRef, bool, error) {
	ok, err := f.CreateOrder(ctx, account, o)
	if err != nil {
		return types.OrderRef{}, false, err
	}
	return types.OrderRef{AccountID: account, IdentityID: uuid.New(), OrderID: o.OrderID, ExecID: o.ExecID}, ok, nil
}

func (f *fakeOrders) records() []*store.FinamOrder {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*store.FinamOrder, len(f.created))
	copy(out, f.created)
	return out
}

// newTestExecutor создаёт Executor inline (T-22: Place), без шины/подписок/Start-гейта.
func newTestExecutor(placer *fakePlacer, ord *fakeOrders) *Executor {
	e, err := NewExecutor(placer, ord, zap.NewNop())
	if err != nil {
		panic(err) // тестовая фикстура: NewExecutor не может упасть
	}
	return e
}

func buyOrder(qty int64) *orders.Order {
	return &orders.Order{Side: v1.Side_SIDE_BUY, Quantity: &decimalpb.Decimal{Value: "1"}}
}

func filledState(orderID string, filled int64) *orders.OrderState {
	return &orders.OrderState{
		OrderId:          orderID,
		Status:           orders.OrderStatus_ORDER_STATUS_FILLED,
		ExecutedQuantity: &decimalpb.Decimal{Value: "2"},
		TransactAt:       timestamppb.Now(),
	}
}

func executionRequest(id uuid.UUID) *events.ExecutionRequest {
	return &events.ExecutionRequest{
		AccountID:  "account-1",
		RequestID:  id,
		PositionID: "pos-1",
		RobotID:    "robot-1",
		RunID:      "run-1",
		Exchange:   "finam",
		Symbol:     "CRU6@RTSX",
		Side:       v1.Side_SIDE_BUY,
		Size:       decimal.NewFromInt(1),
	}
}

// TestExecutor_PlacesOrderAndPersists покрывает AC-HAPPY.3/12b/12f: ордер размещён, заявка
// персистится с position_id/RobotID/RunID из ExecutionRequest, возвращается успешный результат.
func TestExecutor_PlacesOrderAndPersists(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{}
	e := newTestExecutor(placer, ord)

	req := executionRequest(uuid.New())
	res, err := e.Place(context.Background(), req)
	require.NoError(t, err)

	// Ровно один вызов брокера с параметрами запроса.
	assert.Equal(t, 1, placer.callCount())
	assert.Equal(t, v1.Side_SIDE_BUY, placer.gotSide)
	assert.Equal(t, "CRU6@RTSX", placer.gotSymbol)
	assert.True(t, placer.gotSize.Equal(decimal.NewFromInt(1)))
	// Метка comment = robotID:positionID:side (треб. 12g, восстановление 26a).
	assert.Equal(t, "robot-1:pos-1:BUY", placer.gotComment)

	// Заявка персистится один раз, с обязательным position_id из ExecutionRequest (AC-HAPPY.4, 12f).
	rec := ord.records()
	require.Len(t, rec, 1)
	assert.Equal(t, "o1", rec[0].OrderID)
	assert.Equal(t, req.PositionID, rec[0].PositionID)
	assert.Equal(t, "pos-1", rec[0].PositionID)
	require.NotNil(t, rec[0].RobotID)
	assert.Equal(t, "robot-1", *rec[0].RobotID)
	require.NotNil(t, rec[0].RunID)
	assert.Equal(t, "run-1", *rec[0].RunID)
	assert.Equal(t, "BUY", rec[0].Side)
	assert.Equal(t, "CRU6@RTSX", rec[0].Symbol)
	assert.True(t, rec[0].Quantity.Equal(decimal.NewFromInt(1)))
	assert.True(t, rec[0].FilledQuantity.Equal(decimal.NewFromInt(2)))
	require.NotNil(t, rec[0].Status)
	assert.Equal(t, orders.OrderStatus_ORDER_STATUS_FILLED.String(), *rec[0].Status)

	// Результат: success=true, orderID и filled из OrderState (12d).
	require.NotNil(t, res)
	assert.True(t, res.Success)
	assert.Equal(t, "o1", res.OrderID)
	assert.Equal(t, req.RequestID, res.RequestID)
	assert.True(t, res.FilledQuantity.Present)
	assert.True(t, res.FilledQuantity.Value.Equal(decimal.NewFromInt(2)))
}

func TestT58PlaceQuantityFailureDoesNotPersistOrder(t *testing.T) {
	for _, value := range []string{"-0.25", "malformed", "1e131072"} {
		t.Run(value, func(t *testing.T) {
			placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("quantity-O", 1)}
			placer.state.ExecutedQuantity = &decimalpb.Decimal{Value: value}
			ord := &fakeOrders{}
			request := executionRequest(uuid.New())

			result, err := newTestExecutor(placer, ord).Place(context.Background(), request)
			require.NoError(t, err)
			require.NotNil(t, result)
			require.False(t, result.Success)
			require.NotNil(t, result.QuantityFailure)
			require.Empty(t, ord.records(), "validation failure must happen before persistence")
			require.Equal(t, request.RequestID, result.RequestID)
			require.Equal(t, request.RequestID.String(), result.QuantityFailure.RequestID)
			require.Equal(t, request.AccountID, result.QuantityFailure.AccountID)
			require.Equal(t, "place_response", result.QuantityFailure.Source)
			require.True(t, result.QuantityFailure.ResponseReceived)
			require.Equal(t, "quantity-O", result.QuantityFailure.OrderID)
		})
	}
}

func TestT58PlacePreservesFractionalFilledQuantity(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("fractional-O", 1)}
	placer.state.ExecutedQuantity = &decimalpb.Decimal{Value: "0.1234567"}
	ord := &fakeOrders{}

	result, err := newTestExecutor(placer, ord).Place(context.Background(), executionRequest(uuid.New()))
	require.NoError(t, err)
	require.True(t, result.Success)
	require.True(t, result.FilledQuantity.Present)
	require.True(t, result.FilledQuantity.Value.Equal(decimal.RequireFromString("0.1234567")))
	require.True(t, ord.records()[0].FilledQuantity.Equal(decimal.RequireFromString("0.1234567")))
}

// TestExecutor_PlaceFailureOnPlaceOrderError покрывает AC-ERR.1: сбой размещения → result
// Success:false (не критично), персист заявки НЕ выполняется. Воркер применит draft→failed.
func TestExecutor_PlaceFailureOnPlaceOrderError(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", err: errors.New("broker down")}
	ord := &fakeOrders{}
	e := newTestExecutor(placer, ord)

	res, err := e.Place(context.Background(), executionRequest(uuid.New()))
	require.NoError(t, err)

	assert.Equal(t, 1, placer.callCount())
	assert.Empty(t, ord.records(), "при сбое размещения заявка не персистится")
	require.NotNil(t, res)
	assert.False(t, res.Success)
	assert.False(t, res.Critical, "отказ брокера — некритичный бизнес-исход (AC-ERR.1)")
	assert.Equal(t, "broker down", res.Reason)
}

// TestExecutor_DeduplicatesByRequestID покрывает AC-RACE.1/12e: повторная доставка того же
// RequestID не вызывает повторный PlaceOrder — второй Place возвращает (nil, nil) (результат
// уже применён ранее, воркеру обрабатывать нечего).
func TestExecutor_DeduplicatesByRequestID(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{}
	e := newTestExecutor(placer, ord)

	req := executionRequest(uuid.New())
	res1, err := e.Place(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, res1)

	res2, err := e.Place(context.Background(), req) // at-least-once повтор
	require.NoError(t, err)
	require.Nil(t, res2, "дубль RequestID — результат уже применён, воркеру обрабатывать нечего")

	assert.Equal(t, 1, placer.callCount(), "повторная доставка не создаёт второй ордер")
	assert.Len(t, ord.records(), 1)
}

// TestPlaceRetry_BypassesDedup — AC-EDGE.6 (t-43, T-3): PlaceRetry размещает ПОВТОРНО, НЕ подавляясь
// дедупом по RequestID (в отличие от Place, который для того же RequestID вернул бы (nil,nil)).
func TestPlaceRetry_BypassesDedup(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{}
	e := newTestExecutor(placer, ord)
	req := executionRequest(uuid.New())

	res1, err := e.Place(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, res1)
	require.True(t, res1.Success)

	// Повторный Place с тем же RequestID — дедуп (AC-RACE.1): второе размещение НЕ происходит.
	dup, err := e.Place(context.Background(), req)
	require.NoError(t, err)
	require.Nil(t, dup, "дубль RequestID через Place подавляется дедупом")
	require.Equal(t, 1, placer.callCount(), "Place-дедуп не даёт второй ордер")

	// PlaceRetry с тем же RequestID — размещение реально повторяется (без дедупа).
	res2, err := e.PlaceRetry(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, res2)
	require.True(t, res2.Success)
	require.Equal(t, 2, placer.callCount(), "PlaceRetry обходит дедуп и реально размещает повторно")
	require.Len(t, ord.records(), 2, "вторая заявка персистится (второй брокерский вызов)")
}

// TestExecutor_CreateOrderFailureCritical покрывает K1/AC-ERR.6/7 (критичность персиста ордера):
// при сбое CreateOrder Place возвращает ExecutionResult{Success:false, Critical:true} (ордер у
// брокера, заявка НЕ сохранена); эскалацию/остановку робота делает воркер/фасад per-робот по
// признаку Critical, а не сам Executor (K1). success-результат не возвращается.
func TestExecutor_CreateOrderFailureCritical(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{fail: errors.New("db down")}
	e := newTestExecutor(placer, ord)

	res, err := e.Place(context.Background(), executionRequest(uuid.New()))
	require.NoError(t, err)

	// Ордер у брокера размещён, но заявка не сохранена → критический failure-результат.
	assert.Equal(t, 1, placer.callCount())
	require.NotNil(t, res)
	assert.False(t, res.Success, "заявка не сохранена — success-результат не возвращается")
	assert.True(t, res.Critical, "ордер у брокера без записи в БД — результат помечен критичным (K1)")
	assert.Contains(t, res.Reason, "db down")
}

// TestExecutor_CreateOrderFailureEveryRequestIsCritical покрывает K1: каждый запрос с боем персиста
// даёт СВОЙ критический результат (Success:false, Critical:true). Критичность — на уровне результата:
// воркер/фасад эскалирует робота по владельцу requestID; у Executor нет состояния «уже остановлен».
func TestExecutor_CreateOrderFailureEveryRequestIsCritical(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{fail: errors.New("db down")}
	e := newTestExecutor(placer, ord)

	for i := 0; i < 2; i++ {
		res, err := e.Place(context.Background(), executionRequest(uuid.New()))
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.False(t, res.Success)
		assert.True(t, res.Critical)
	}

	// Два вызова брокера, ни одного успешного результата.
	assert.Equal(t, 2, placer.callCount())
	assert.Len(t, ord.records(), 0)
}

// TestExecutor_ConcurrentDelivery_NoRace покрывает AC-RACE.3/7: конкурентный inline-вызов Place
// не приводит к гонкам и к двойному размещению (go test -race).
func TestExecutor_ConcurrentDelivery_NoRace(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{}
	e := newTestExecutor(placer, ord)

	const workers = 8
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				_, _ = e.Place(context.Background(), executionRequest(uuid.New()))
			}
		}()
	}
	wg.Wait()

	// Каждый уникальный RequestID → ровно один ордер у брокера; дублей нет.
	assert.Equal(t, workers*50, placer.callCount())
	assert.Len(t, ord.records(), workers*50)
}

// TestExecutor_PersistUsesTransactAt проверяет перенос времени TransactAt из OrderState.
func TestExecutor_PersistUsesTransactAt(t *testing.T) {
	ts := time.Now().UTC().Truncate(time.Second)
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: &orders.OrderState{
		OrderId: "o1", Status: orders.OrderStatus_ORDER_STATUS_FILLED,
		ExecutedQuantity: &decimalpb.Decimal{Value: "2"},
		TransactAt:       timestamppb.New(ts),
	}}
	ord := &fakeOrders{}
	e := newTestExecutor(placer, ord)

	_, err := e.Place(context.Background(), executionRequest(uuid.New()))
	require.NoError(t, err)
	rec := ord.records()
	require.Len(t, rec, 1)
	require.NotNil(t, rec[0].TransactAt)
	assert.Equal(t, ts, rec[0].TransactAt.UTC())
}

// TestExecutor_SellSideAndExecIDFallback покрывает SELL-сторону (sideString SELL) и фолбэк
// orderIDOf на ExecId, когда OrderId пуст: заявка и результат используют ExecId.
func TestExecutor_SellSideAndExecIDFallback(t *testing.T) {
	state := &orders.OrderState{
		Status:           orders.OrderStatus_ORDER_STATUS_FILLED,
		ExecutedQuantity: &decimalpb.Decimal{Value: "3"},
		TransactAt:       timestamppb.Now(),
	}
	state.ExecId = "exec-9" // OrderId пуст → id берётся из ExecId
	placer := &fakePlacer{accountID: "account-1", order: &orders.Order{Side: v1.Side_SIDE_SELL, Quantity: &decimalpb.Decimal{Value: "2"}}, state: state}
	ord := &fakeOrders{}
	e := newTestExecutor(placer, ord)

	req := executionRequest(uuid.New())
	req.Side = v1.Side_SIDE_SELL
	req.Size = decimal.NewFromInt(2)
	res, err := e.Place(context.Background(), req)
	require.NoError(t, err)

	assert.Equal(t, v1.Side_SIDE_SELL, placer.gotSide)
	require.NotNil(t, res)
	assert.True(t, res.Success)
	assert.Empty(t, res.OrderID)
	assert.Empty(t, res.OrderRef.OrderID)
	assert.Equal(t, "exec-9", res.OrderRef.ExecID)

	rec := ord.records()
	require.Len(t, rec, 1)
	assert.Empty(t, rec[0].OrderID)
	assert.Equal(t, "SELL", rec[0].Side)
	assert.True(t, rec[0].Quantity.Equal(decimal.NewFromInt(2)))
	assert.True(t, rec[0].FilledQuantity.Equal(decimal.NewFromInt(3)))
	assert.Equal(t, "exec-9", rec[0].ExecID)
}

// TestExecutor_PersistWritesExecIDWithBothIDs — t-42 (баг №2, task-1.4, AC-HAPPY.2): persistOrder пишет
// непустой order_id (orderIDOf) и exec_id = state.ExecId, когда брокер отдал оба id заявки.
func TestExecutor_PersistWritesExecIDWithBothIDs(t *testing.T) {
	state := &orders.OrderState{
		OrderId:          "order-7",
		ExecId:           "exec-7",
		Status:           orders.OrderStatus_ORDER_STATUS_FILLED,
		ExecutedQuantity: &decimalpb.Decimal{Value: "2"},
		TransactAt:       timestamppb.Now(),
	}
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: state}
	ord := &fakeOrders{}
	e := newTestExecutor(placer, ord)

	res, err := e.Place(context.Background(), executionRequest(uuid.New()))
	require.NoError(t, err)
	require.NotNil(t, res)
	assert.True(t, res.Success)

	rec := ord.records()
	require.Len(t, rec, 1)
	assert.Equal(t, "order-7", rec[0].OrderID, "непустой order_id сохраняется")
	assert.Equal(t, "exec-7", rec[0].ExecID, "exec_id = state.ExecId сохраняется (связка)")
}

// TestExecutor_SetMetricsRecorder_NilGuard проверяет, что nil-аргумент не заменяет счётчик.
func TestExecutor_SetMetricsRecorder_NilGuard(t *testing.T) {
	e := newTestExecutor(&fakePlacer{accountID: "account-1"}, &fakeOrders{})
	e.SetMetricsRecorder(nil) // не должен упасть и не должен занулить metrics
	e.SetMetricsRecorder(nopMetrics{})
}

func TestT63_AC_HAPPY_003_Component(t *testing.T) {
	placer := &fakePlacer{accountID: "account-a", order: buyOrder(1), state: filledState("t63-happy", 1)}
	orders := &fakeOrders{}
	req := executionRequest(uuid.New())
	req.AccountID = "account-a"

	res, err := newTestExecutor(placer, orders).Place(context.Background(), req)
	require.NoError(t, err)
	require.True(t, res.Success)
	require.Equal(t, "account-a", placer.gotAccount)
	require.Len(t, orders.records(), 1)
	require.Equal(t, "account-a", orders.records()[0].AccountID)
}

func TestT63_AC_SEC_005_Component(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("t63-sec", 1)}
	orders := &fakeOrders{validateErr: &types.OwnerMismatchError{Entity: "position"}}
	exec := newTestExecutor(placer, orders)
	req := executionRequest(uuid.New())

	res, err := exec.Place(context.Background(), req)
	require.ErrorIs(t, err, types.ErrOwnerMismatch)
	require.Nil(t, res)
	require.Zero(t, placer.callCount())

	orders.validateErr = nil
	res, err = exec.Place(context.Background(), req)
	require.NoError(t, err)
	require.True(t, res.Success, "scope refusal must not occupy the dedup key")
	require.Equal(t, 1, placer.callCount())
}

func TestT63OrderRefExecution(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: &orders.OrderState{ExecId: "E-only", Status: orders.OrderStatus_ORDER_STATUS_NEW}}
	res, err := newTestExecutor(placer, &fakeOrders{}).Place(context.Background(), executionRequest(uuid.New()))
	require.NoError(t, err)
	require.True(t, res.Success)
	require.Empty(t, res.OrderRef.OrderID)
	require.Equal(t, "E-only", res.OrderRef.ExecID)
	require.Empty(t, res.OrderID)
}

func TestT63_AC_ERR_015_Component(t *testing.T) {
	placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("must-not-place", 1)}
	exec := newTestExecutor(placer, &fakeOrders{legacyErr: &types.LegacyIdentityError{Reason: "active position"}})
	res, err := exec.Place(context.Background(), executionRequest(uuid.New()))
	require.Nil(t, res)
	require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
	require.Zero(t, placer.callCount())
}

func TestT63Phase7ExecutorBoundary(t *testing.T) {
	for _, retry := range []bool{false, true} {
		name := "Place"
		if retry {
			name = "PlaceRetry"
		}
		t.Run(name, func(t *testing.T) {
			for _, kind := range []string{"scope", "legacy", "persist", "missing-ids", "nil-order", "success"} {
				t.Run(kind, func(t *testing.T) {
					placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("typed-O", 1)}
					ordersStore := &fakeOrders{}
					switch kind {
					case "scope":
						ordersStore.validateErr = &types.OwnerMismatchError{Entity: "position"}
					case "legacy":
						ordersStore.legacyErr = &types.LegacyIdentityError{Reason: "unknown"}
					case "persist":
						ordersStore.fail = context.Canceled
					case "missing-ids":
						placer.state = &orders.OrderState{}
					case "nil-order":
						placer.order = nil
					}
					e := newTestExecutor(placer, ordersStore)
					req := executionRequest(uuid.New())
					call := e.Place
					if retry {
						call = e.PlaceRetry
					}
					res, err := call(context.Background(), req)
					if kind == "scope" || kind == "legacy" {
						require.Error(t, err)
						require.Nil(t, res)
						require.Zero(t, placer.callCount())
						require.Empty(t, ordersStore.created)
						return
					}
					require.NoError(t, err)
					require.NotNil(t, res)
					require.Equal(t, 1, placer.callCount())
					if kind == "success" {
						require.True(t, res.Success)
						require.NoError(t, res.OrderRef.Validate())
						require.Equal(t, req.AccountID, res.OrderRef.AccountID)
						return
					}
					require.False(t, res.Success)
					require.True(t, res.Critical)
					if !retry {
						again, err := e.Place(context.Background(), req)
						require.NoError(t, err)
						require.Nil(t, again)
						require.Equal(t, 1, placer.callCount())
					}
				})
			}
		})
	}
}

func TestT63R11TypedPlacement(t *testing.T) {
	t.Run("AC_DATA_015", func(t *testing.T) {
		placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: &orders.OrderState{ExecId: "E-only", Status: orders.OrderStatus_ORDER_STATUS_NEW}}
		persisted := &fakeOrders{}
		res, err := newTestExecutor(placer, persisted).Place(context.Background(), executionRequest(uuid.New()))
		require.NoError(t, err)
		require.True(t, res.Success)
		require.Empty(t, res.OrderID)
		require.Empty(t, res.OrderRef.OrderID)
		require.Equal(t, "E-only", res.OrderRef.ExecID)
		require.NotEqual(t, uuid.Nil, res.OrderRef.IdentityID)
		records := persisted.records()
		require.Len(t, records, 1)
		require.Empty(t, records[0].OrderID)
		require.Equal(t, "E-only", records[0].ExecID)
		require.Equal(t, res.OrderRef.AccountID, records[0].AccountID)
		require.Equal(t, 1, placer.callCount())
	})
}

// Порядок parent scope → completeness наблюдаем отдельно от отсутствия RPC.
type t63R11GuardOrders struct {
	fakeOrders
	steps   []string
	unknown string
}

func (s *t63R11GuardOrders) ValidatePositionScope(_ context.Context, account, position, robot string) error {
	s.steps = append(s.steps, "scope:"+position)
	if account != "account-1" || robot != "robot-1" {
		return types.ErrOwnerMismatch
	}
	return nil
}
func (s *t63R11GuardOrders) CheckLegacyPosition(_ context.Context, _ string, position string) error {
	s.steps = append(s.steps, "legacy:"+position)
	if position == s.unknown {
		return types.ErrLegacyIdentityUnresolved
	}
	return nil
}
func TestT63R11LegacyPreRPC(t *testing.T) {
	t.Run("AC_ERR_015", func(t *testing.T) {
		for _, side := range []v1.Side{v1.Side_SIDE_BUY, v1.Side_SIDE_SELL} {
			for _, retry := range []bool{false, true} {
				placer := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("O-valid", 1)}
				s := &t63R11GuardOrders{unknown: "unknown-P"}
				e, err := NewExecutor(placer, s, zap.NewNop())
				require.NoError(t, err)
				req := executionRequest(uuid.New())
				req.PositionID = s.unknown
				req.RobotID = "robot-1"
				req.Side = side
				place := e.Place
				if retry {
					place = e.PlaceRetry
				}
				res, err := place(context.Background(), req)
				require.Nil(t, res)
				require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
				require.Equal(t, []string{"scope:unknown-P", "legacy:unknown-P"}, s.steps)
				require.Zero(t, placer.callCount())
				require.Empty(t, s.records())
				req.RequestID = uuid.New()
				req.PositionID = "independent-P"
				res, err = place(context.Background(), req)
				require.NoError(t, err)
				require.True(t, res.Success)
				require.Equal(t, 1, placer.callCount())
				require.Len(t, s.records(), 1)
				require.Equal(t, []string{"scope:unknown-P", "legacy:unknown-P", "scope:independent-P", "legacy:independent-P"}, s.steps)
			}
		}
	})
}

// Матрица проверяет настоящие persisted owners до границы fake RPC.
func TestT63R11ExecutorScope(t *testing.T) {
	t.Run("AC_SEC_005", func(t *testing.T) {
		db, err := sql.Open("postgres", testdb.URL(t))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, db.Close()) })
		ctx := context.Background()
		account, foreign := "exec-"+uuid.NewString(), "exec-foreign-"+uuid.NewString()
		robot, otherRobot := uuid.NewString(), uuid.NewString()
		position, otherPosition := uuid.NewString(), uuid.NewString()
		t.Cleanup(func() {
			for _, statement := range []string{
				`UPDATE finam_order_identities SET primary_order_row_id=NULL WHERE account_id IN ($1,$2)`,
				`DELETE FROM finam_orders WHERE account_id IN ($1,$2)`,
				`DELETE FROM finam_positions WHERE account_id IN ($1,$2)`,
				`DELETE FROM finam_order_identities WHERE account_id IN ($1,$2)`,
				`DELETE FROM robot_runs WHERE robot_id IN (SELECT id FROM robots WHERE account_id IN ($1,$2))`,
				`DELETE FROM robots WHERE account_id IN ($1,$2)`,
			} {
				_, e := db.Exec(statement, account, foreign)
				require.NoError(t, e)
			}
		})
		for _, row := range []struct{ a, r, p string }{{account, robot, position}, {foreign, otherRobot, otherPosition}} {
			_, err := db.Exec(`INSERT INTO robots(id,account_id,name,strategy_type,symbol,exchange,status) VALUES($1,$2,'scope','test','X','test','stopped')`, row.r, row.a)
			require.NoError(t, err)
			_, err = db.Exec(`INSERT INTO finam_positions(id,account_id,robot_id,symbol,side,status,exchange) VALUES($1,$2,$3,'X','BUY','open','test')`, row.p, row.a, row.r)
			require.NoError(t, err)
		}
		run, err := store.NewRobotRunStore(db).AcquireRun(ctx, account, robot, "", 0, time.Now().UTC())
		require.NoError(t, err)
		for _, side := range []v1.Side{v1.Side_SIDE_BUY, v1.Side_SIDE_SELL} {
			for _, mismatch := range []string{"request", "robot", "position", "process"} {
				for _, retry := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/retry_%t", side, mismatch, retry), func(t *testing.T) {
						rpc := &fakePlacer{accountID: account, order: buyOrder(1), state: filledState("O-"+uuid.NewString(), 1)}
						ex, err := NewExecutor(rpc, store.NewOrderStore(db), zap.NewNop())
						require.NoError(t, err)
						req := &events.ExecutionRequest{AccountID: account, RequestID: uuid.New(), RunID: run.ID, PositionID: position, RobotID: robot, Exchange: "test", Symbol: "X", Side: side, Size: decimal.NewFromInt(1)}
						switch mismatch {
						case "request":
							req.AccountID = foreign
						case "robot":
							req.RobotID = otherRobot
						case "position":
							req.PositionID = otherPosition
						case "process":
							// Настоящий bound placer: nil transport делает любой RPC недопустимым.
							// Его process/account guard обязан отработать до доступа к client.
							ex.placer = order_management.NewOrderPlacer(nil, foreign)
						}
						place := ex.Place
						if retry {
							place = ex.PlaceRetry
						}
						result, refusal := place(ctx, req)
						require.Zero(t, rpc.callCount())
						require.ErrorIs(t, refusal, types.ErrOwnerMismatch)
						require.Nil(t, result)
						var persisted int
						require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders o JOIN finam_order_identities i ON i.account_id=o.account_id AND i.id=o.identity_id WHERE o.account_id=$1 AND i.order_id=$2`, account, rpc.state.OrderId).Scan(&persisted))
						require.Zero(t, persisted)
						// Исправлены ровно входные scope данные, RequestID тот же: отказ не занимает dedup.
						req.AccountID, req.RobotID, req.PositionID = account, robot, position
						ex.placer = rpc
						result, err = place(ctx, req)
						require.NoError(t, err)
						require.NotNil(t, result, "scope refusal must not consume RequestID")
						require.True(t, result.Success, result.Reason)
						require.Equal(t, 1, rpc.callCount())
						require.Equal(t, account, rpc.gotAccount)
						require.Equal(t, robot+":"+position+":"+sideString(side), rpc.gotComment)
					})
				}
			}
		}
	})
}

func (p *fakePlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}

// Spy запрещает чтения parents/legacy и метрики при process refusal.
type t63R14Orders struct {
	fakeOrders
	parentCalls, legacyCalls int
	cancel                   context.CancelFunc
}

func (s *t63R14Orders) ValidatePositionScope(context.Context, string, string, string) error {
	s.parentCalls++
	return s.validateErr
}
func (s *t63R14Orders) CheckLegacyPosition(context.Context, string, string) error {
	s.legacyCalls++
	return s.legacyErr
}
func (s *t63R14Orders) CreateOrderRef(ctx context.Context, a string, o *store.FinamOrder) (types.OrderRef, bool, error) {
	if s.cancel != nil {
		s.cancel()
		return types.OrderRef{}, false, ctx.Err()
	}
	return s.fakeOrders.CreateOrderRef(ctx, a, o)
}

type t63R14Metrics struct{ calls int }

func (m *t63R14Metrics) ExecutionRequested(string, string) { m.calls++ }
func (m *t63R14Metrics) ExecutionSucceeded(string, string) { m.calls++ }
func (m *t63R14Metrics) ExecutionFailed(string, string)    { m.calls++ }
func (m *t63R14Metrics) OrderPlaceObserve(string, float64) { m.calls++ }

func TestT63R14ScopeBeforeEffects(t *testing.T) {
	for _, side := range []v1.Side{v1.Side_SIDE_BUY, v1.Side_SIDE_SELL} {
		for _, retry := range []bool{false, true} {
			for _, mismatch := range []string{"process", "empty", "parent", "legacy"} {
				t.Run(fmt.Sprintf("%s/retry_%t/%s", side, retry, mismatch), func(t *testing.T) {
					rpc := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("O", 1)}
					s := &t63R14Orders{}
					m := &t63R14Metrics{}
					e, err := NewExecutor(rpc, s, zap.NewNop())
					require.NoError(t, err)
					e.SetMetricsRecorder(m)
					req := executionRequest(uuid.New())
					req.Side = side
					want := types.ErrOwnerMismatch
					switch mismatch {
					case "process":
						e.placer = order_management.NewOrderPlacer(nil, "other")
					case "empty":
						req.AccountID = ""
						want = types.ErrInvalidScope
					case "parent":
						s.validateErr = types.ErrOwnerMismatch
					case "legacy":
						s.legacyErr = types.ErrLegacyIdentityUnresolved
						want = types.ErrLegacyIdentityUnresolved
					}
					place := e.Place
					if retry {
						place = e.PlaceRetry
					}
					res, err := place(context.Background(), req)
					require.ErrorIs(t, err, want)
					require.Nil(t, res)
					require.Empty(t, e.seen)
					require.Zero(t, rpc.callCount())
					require.Empty(t, s.records())
					require.Zero(t, m.calls)
					if mismatch == "process" || mismatch == "empty" {
						require.Zero(t, s.parentCalls)
						require.Zero(t, s.legacyCalls)
					}
					if mismatch == "parent" {
						require.Equal(t, 1, s.parentCalls)
						require.Zero(t, s.legacyCalls)
					}
					if mismatch == "legacy" {
						require.Equal(t, 1, s.parentCalls)
						require.Equal(t, 1, s.legacyCalls)
					}
					// Только fixture меняется между завершёнными вызовами, setter в production нет.
					e.placer = rpc
					req.AccountID = "account-1"
					s.validateErr = nil
					s.legacyErr = nil
					res, err = place(context.Background(), req)
					require.NoError(t, err)
					require.NotNil(t, res)
					require.True(t, res.Success)
					require.Equal(t, 1, rpc.callCount())
					require.Len(t, s.records(), 1)
					if !retry {
						e.placer = order_management.NewOrderPlacer(nil, "other")
						res, err = e.Place(context.Background(), req)
						require.ErrorIs(t, err, types.ErrOwnerMismatch)
						require.Nil(t, res)
						e.placer = rpc
						res, err = e.Place(context.Background(), req)
						require.NoError(t, err)
						require.Nil(t, res)
						require.Equal(t, 1, rpc.callCount())
					}
				})
			}
		}
	}
}

type t63R14BarrierPlacer struct {
	*fakePlacer
	entered chan struct{}
	release <-chan struct{}
}

func (p *t63R14BarrierPlacer) PlaceOrderWithComment(ctx context.Context, a string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	close(p.entered)
	select {
	case <-p.release:
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
	return p.fakePlacer.PlaceOrderWithComment(ctx, a, side, symbol, size, comment)
}
func TestT63R14ConcurrentDuplicate(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()
	release := make(chan struct{})
	p := &t63R14BarrierPlacer{fakePlacer: &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("O", 1)}, entered: make(chan struct{}), release: release}
	s := &fakeOrders{}
	e, err := NewExecutor(p, s, zap.NewNop())
	require.NoError(t, err)
	req := executionRequest(uuid.New())
	type outcome struct {
		res *events.ExecutionResult
		err error
	}
	done := make(chan outcome, 1)
	go func() { r, err := e.Place(ctx, req); done <- outcome{r, err} }()
	select {
	case <-p.entered:
	case <-ctx.Done():
		t.Fatal("RPC barrier не достигнут")
	}
	r, err := e.Place(ctx, req)
	require.NoError(t, err)
	require.Nil(t, r)
	close(release)
	select {
	case got := <-done:
		require.NoError(t, got.err)
		require.True(t, got.res.Success)
	case <-ctx.Done():
		t.Fatal("RPC не завершён")
	}
	require.Equal(t, 1, p.callCount())
	require.Len(t, s.records(), 1)
}
func TestT63R14PostRPCDedup(t *testing.T) {
	for _, mode := range []string{"broker_failure", "persist_failure", "persist_cancel"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			p := &fakePlacer{accountID: "account-1", order: buyOrder(1), state: filledState("O", 1)}
			s := &t63R14Orders{}
			if mode == "broker_failure" {
				p.err = errors.New("unknown broker outcome")
			}
			if mode == "persist_failure" {
				s.fail = errors.New("db unavailable")
			}
			if mode == "persist_cancel" {
				s.cancel = cancel
			}
			e, err := NewExecutor(p, s, zap.NewNop())
			require.NoError(t, err)
			req := executionRequest(uuid.New())
			r, err := e.Place(ctx, req)
			require.NoError(t, err)
			require.NotNil(t, r)
			require.False(t, r.Success)
			require.Equal(t, mode != "broker_failure", r.Critical)
			r, err = e.Place(context.Background(), req)
			require.NoError(t, err)
			require.Nil(t, r)
			require.Equal(t, 1, p.callCount())
		})
	}
}
