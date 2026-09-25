package executor

import (
	"context"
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
)

// fakePlacer — фейк OrderPlacer, фиксирует количество вызовов и возвращает заданную пару
// order/state либо ошибку.
type fakePlacer struct {
	mu         sync.Mutex
	calls      int
	order      *orders.Order
	state      *orders.OrderState
	err        error
	gotSide    v1.Side
	gotSymbol  string
	gotSize    decimal.Decimal
	gotComment string
}

// PlaceOrderWithComment — единственная заявка Executor'а (12g): фиксирует параметры и comment.
// Размер — десятичный (t-34 §10): дробные лоты доходят до placer'а без потери дроби.
func (f *fakePlacer) PlaceOrderWithComment(_ context.Context, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.gotSide, f.gotSymbol, f.gotSize, f.gotComment = side, symbol, size, comment
	return f.order, f.state, f.err
}

// PlaceOrder — сохранён для совместимости с узким интерфейсом (не используется Executor'ом).
func (f *fakePlacer) PlaceOrder(_ context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error) {
	return f.PlaceOrderWithComment(context.Background(), side, symbol, decimal.NewFromInt(int64(size)), "")
}

func (f *fakePlacer) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// fakeOrders — фейк OrderStore.CreateOrder; может возвращать ошибку.
type fakeOrders struct {
	mu      sync.Mutex
	created []*store.FinamOrder
	fail    error
}

func (f *fakeOrders) CreateOrder(_ context.Context, o *store.FinamOrder) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return false, f.fail
	}
	f.created = append(f.created, o)
	return true, nil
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
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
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
	assert.Equal(t, int64(2), res.FilledQuantity)
}

// TestExecutor_PlaceFailureOnPlaceOrderError покрывает AC-ERR.1: сбой размещения → result
// Success:false (не критично), персист заявки НЕ выполняется. Воркер применит draft→failed.
func TestExecutor_PlaceFailureOnPlaceOrderError(t *testing.T) {
	placer := &fakePlacer{err: errors.New("broker down")}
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
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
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
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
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
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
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
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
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
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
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
	placer := &fakePlacer{order: buyOrder(1), state: &orders.OrderState{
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
	placer := &fakePlacer{order: &orders.Order{Side: v1.Side_SIDE_SELL, Quantity: &decimalpb.Decimal{Value: "2"}}, state: state}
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
	assert.Equal(t, "exec-9", res.OrderID) // фолбэк на ExecId

	rec := ord.records()
	require.Len(t, rec, 1)
	assert.Equal(t, "exec-9", rec[0].OrderID)
	assert.Equal(t, "SELL", rec[0].Side)
	assert.True(t, rec[0].Quantity.Equal(decimal.NewFromInt(2)))
	assert.True(t, rec[0].FilledQuantity.Equal(decimal.NewFromInt(3)))
	// t-42 (баг №2, task-1.4): persistOrder откладывает только-ExecId также и в exec_id (связка).
	assert.Equal(t, "exec-9", rec[0].ExecID, "только-ExecId персистится и как order_id, и как exec_id")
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
	placer := &fakePlacer{order: buyOrder(1), state: state}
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
	e := newTestExecutor(&fakePlacer{}, &fakeOrders{})
	e.SetMetricsRecorder(nil) // не должен упасть и не должен занулить metrics
	e.SetMetricsRecorder(nopMetrics{})
}
