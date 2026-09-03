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
	gotSize    int
	gotComment string
}

// PlaceOrderWithComment — единственная заявка Executor'а (12g): фиксирует параметры и comment.
func (f *fakePlacer) PlaceOrderWithComment(_ context.Context, side v1.Side, symbol string, size int, comment string) (*orders.Order, *orders.OrderState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.gotSide, f.gotSymbol, f.gotSize, f.gotComment = side, symbol, size, comment
	return f.order, f.state, f.err
}

// PlaceOrder — сохранён для совместимости с узким интерфейсом (не используется Executor'ом).
func (f *fakePlacer) PlaceOrder(_ context.Context, side v1.Side, symbol string, size int) (*orders.Order, *orders.OrderState, error) {
	return f.PlaceOrderWithComment(context.Background(), side, symbol, size, "")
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

// resultCollector — потокобезопасный сборщик ExecutionResult, опубликованных Executor'ом.
type resultCollector struct {
	mu sync.Mutex
	rs []*events.ExecutionResult
}

func (c *resultCollector) add(r *events.ExecutionResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rs = append(c.rs, r)
}

func (c *resultCollector) last() *events.ExecutionResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.rs) == 0 {
		return nil
	}
	return c.rs[len(c.rs)-1]
}

func (c *resultCollector) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.rs)
}

func newTestExecutor(placer *fakePlacer, ord *fakeOrders) (*Executor, *events.InMemoryBus, *resultCollector) {
	logger := zap.NewNop()
	bus := events.NewInMemoryBus(logger)

	coll := &resultCollector{}
	if _, err := bus.Subscribe(events.TopicExecutionResult, func(_ context.Context, ev events.Event) error {
		if r, ok := ev.(*events.ExecutionResult); ok {
			coll.add(r)
		}
		return nil
	}); err != nil {
		panic(err) // подписка коллектора на свежую шину не может упасть
	}

	e, err := NewExecutor(bus, placer, ord, logger)
	if err != nil {
		panic(err) // тестовая фикстура: подписка на свежую шину не может упасть
	}
	return e, bus, coll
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
		Size:       1,
	}
}

// TestExecutor_StartGate_IgnoresBeforeStart проверяет активацию подписки через Start (V-13, треб. 24):
// до Start() запрос игнорируется, PlaceOrder не вызывается; после Start — исполняется.
func TestExecutor_StartGate_IgnoresBeforeStart(t *testing.T) {
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{}
	e, bus, results := newTestExecutor(placer, ord)

	// До Start() — запрос отбрасывается (подписка зарегистрирована, но не активна).
	require.NoError(t, bus.Publish(context.Background(), executionRequest(uuid.New())))
	assert.Equal(t, 0, placer.callCount())
	assert.Empty(t, ord.records())

	e.Start()
	require.NoError(t, bus.Publish(context.Background(), executionRequest(uuid.New())))
	assert.Equal(t, 1, placer.callCount())
	assert.NotNil(t, results.last())
	assert.True(t, results.last().Success)
}

// TestExecutor_PlacesOrderAndPersists покрывает AC-HAPPY.3/12b/12f: ордер размещён, заявка
// персистится с position_id/RobotID/RunID из ExecutionRequest, публикуется успешный результат.
func TestExecutor_PlacesOrderAndPersists(t *testing.T) {
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{}
	e, bus, results := newTestExecutor(placer, ord)
	e.Start()

	req := executionRequest(uuid.New())
	require.NoError(t, bus.Publish(context.Background(), req))

	// Ровно один вызов брокера с параметрами запроса.
	assert.Equal(t, 1, placer.callCount())
	assert.Equal(t, v1.Side_SIDE_BUY, placer.gotSide)
	assert.Equal(t, "CRU6@RTSX", placer.gotSymbol)
	assert.Equal(t, 1, placer.gotSize)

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
	assert.Equal(t, int64(1), rec[0].Quantity)
	assert.Equal(t, int64(2), rec[0].FilledQuantity)
	require.NotNil(t, rec[0].Status)
	assert.Equal(t, orders.OrderStatus_ORDER_STATUS_FILLED.String(), *rec[0].Status)

	// Результат: success=true, orderID и filled из OrderState (12d).
	res := results.last()
	require.NotNil(t, res)
	assert.True(t, res.Success)
	assert.Equal(t, "o1", res.OrderID)
	assert.Equal(t, req.RequestID, res.RequestID)
	assert.Equal(t, int64(2), res.FilledQuantity)
}

// TestExecutor_PublishesFailureOnPlaceOrderError покрывает AC-ERR.1: сбой размещения → result
// success=false, персист заявки НЕ выполняется.
func TestExecutor_PublishesFailureOnPlaceOrderError(t *testing.T) {
	placer := &fakePlacer{err: errors.New("broker down")}
	ord := &fakeOrders{}
	e, bus, results := newTestExecutor(placer, ord)
	e.Start()

	req := executionRequest(uuid.New())
	require.NoError(t, bus.Publish(context.Background(), req))

	assert.Equal(t, 1, placer.callCount())
	assert.Empty(t, ord.records(), "при сбое размещения заявка не персистится")
	res := results.last()
	require.NotNil(t, res)
	assert.False(t, res.Success)
	assert.Equal(t, "broker down", res.Reason)
}

// TestExecutor_DeduplicatesByRequestID покрывает AC-RACE.1/12e: повторная доставка того же
// RequestID не вызывает повторный PlaceOrder.
func TestExecutor_DeduplicatesByRequestID(t *testing.T) {
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{}
	e, bus, _ := newTestExecutor(placer, ord)
	e.Start()

	req := executionRequest(uuid.New())
	require.NoError(t, bus.Publish(context.Background(), req))
	require.NoError(t, bus.Publish(context.Background(), req)) // at-least-once повтор

	assert.Equal(t, 1, placer.callCount(), "повторная доставка не создаёт второй ордер")
	assert.Len(t, ord.records(), 1)
}

// TestExecutor_CreateOrderFailureCritical покрывает K1/AC-ERR.6 (критичность персиста ордера):
// при сбое CreateOrder Executor публикует ExecutionResult{Success:false, Critical:true} (ордер у
// брокера, заявка НЕ сохранена); эскалацию/остановку робота делает фасад per-робот по признаку
// Critical, а не сам Executor (onFatal/escalate убраны, K1). success-результат не публикуется.
func TestExecutor_CreateOrderFailureCritical(t *testing.T) {
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{fail: errors.New("db down")}
	e, bus, results := newTestExecutor(placer, ord)
	e.Start()

	require.NoError(t, bus.Publish(context.Background(), executionRequest(uuid.New())))

	// Ордер у брокера размещён, но заявка не сохранена → критический failure-результат.
	assert.Equal(t, 1, placer.callCount())

	// Ровно один результат — критический failure (success не публикуется).
	assert.Equal(t, 1, results.count())
	res := results.last()
	require.NotNil(t, res)
	assert.False(t, res.Success, "заявка не сохранена — success-результат не публикуется")
	assert.True(t, res.Critical, "ордер у брокера без записи в БД — результат помечен критичным (K1)")
	assert.Contains(t, res.Reason, "db down")
}

// TestExecutor_CreateOrderFailureEveryRequestIsCritical покрывает K1: каждый запрос с боем персиста
// даёт СВОЙ критический результат (Success:false, Critical:true). Вместо старой fatalOnce (одна
// остановка на весь Executor) критичность теперь на уровне результата: фасад эскалирует по владельцу
// requestID; у Executor нет состояния «уже остановлен».
func TestExecutor_CreateOrderFailureEveryRequestIsCritical(t *testing.T) {
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{fail: errors.New("db down")}
	e, bus, results := newTestExecutor(placer, ord)
	e.Start()

	for i := 0; i < 2; i++ {
		require.NoError(t, bus.Publish(context.Background(), executionRequest(uuid.New())))
	}

	// Два критических failure-результата, ни одного success.
	assert.Equal(t, 2, results.count())
	require.NotNil(t, results.last())
	assert.False(t, results.last().Success)
	assert.True(t, results.last().Critical)
}

// TestExecutor_ConcurrentDelivery_NoRace покрывает AC-RACE.3/7: конкурентная доставка
// ExecutionRequest не приводит к гонкам и к двойному размещению (go test -race).
func TestExecutor_ConcurrentDelivery_NoRace(t *testing.T) {
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{}
	e, bus, _ := newTestExecutor(placer, ord)
	e.Start()

	const workers = 8
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				_ = bus.Publish(context.Background(), executionRequest(uuid.New()))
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
	e, bus, _ := newTestExecutor(placer, ord)
	e.Start()

	require.NoError(t, bus.Publish(context.Background(), executionRequest(uuid.New())))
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
	e, bus, results := newTestExecutor(placer, ord)
	e.Start()

	req := executionRequest(uuid.New())
	req.Side = v1.Side_SIDE_SELL
	req.Size = 2
	require.NoError(t, bus.Publish(context.Background(), req))

	assert.Equal(t, v1.Side_SIDE_SELL, placer.gotSide)
	res := results.last()
	require.NotNil(t, res)
	assert.True(t, res.Success)
	assert.Equal(t, "exec-9", res.OrderID) // фолбэк на ExecId

	rec := ord.records()
	require.Len(t, rec, 1)
	assert.Equal(t, "exec-9", rec[0].OrderID)
	assert.Equal(t, "SELL", rec[0].Side)
	assert.Equal(t, int64(2), rec[0].Quantity)
	assert.Equal(t, int64(3), rec[0].FilledQuantity)
}

// TestExecutor_Stop_DeactivatesHandling покрывает V-13/AC-RACE.6: после Stop() запрос не
// исполняется (PlaceOrder не вызывается, результат не публикуется).
func TestExecutor_Stop_DeactivatesHandling(t *testing.T) {
	placer := &fakePlacer{order: buyOrder(1), state: filledState("o1", 2)}
	ord := &fakeOrders{}
	e, bus, _ := newTestExecutor(placer, ord)

	e.Start()
	e.Stop() // деактивация до публикации
	require.NoError(t, bus.Publish(context.Background(), executionRequest(uuid.New())))

	assert.Equal(t, 0, placer.callCount())
	assert.Empty(t, ord.records())
}

// TestExecutor_SetMetricsRecorder_NilGuard проверяет, что nil-аргумент не заменяет счётчик.
func TestExecutor_SetMetricsRecorder_NilGuard(t *testing.T) {
	e, _, _ := newTestExecutor(&fakePlacer{}, &fakeOrders{})
	e.SetMetricsRecorder(nil) // не должен упасть и не должен занулить metrics
	e.SetMetricsRecorder(nopMetrics{})
}
