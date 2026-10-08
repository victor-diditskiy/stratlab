// order_stream_handler_test.go — юнит-тесты OrderStreamHandler (t-32, task-4.3/4.4): получение события
// через AccountOrderSubscriber и маршрутизация в ядро ApplyOrderState; nil/ошибочные события игнорируются.
package order_stream

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// fakeApplier — фейк OrderApplier: захватывает события; опциональный сбой для проверки log-and-continue.
type fakeApplier struct {
	mu  sync.Mutex
	evs []events.OrderStateEvent
	err error
}

func (f *fakeApplier) ApplyOrderState(_ context.Context, ev events.OrderStateEvent) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.evs = append(f.evs, ev)
	return f.err
}

func (f *fakeApplier) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.evs)
}

// TestHandler_RoutesEventToApplier — событие заявки счета передаётся в ядро (ApplyOrderState) целиком
// (метка/stатус/объём для монотонного применения, AC-HAPPY-STREAM.3).
func TestHandler_RoutesEventToApplier(t *testing.T) {
	app := &fakeApplier{}
	h := NewOrderStreamHandler(app, zap.NewNop())

	ev := &events.OrderStateEvent{OrderID: "o-1", Comment: "robot-a:pos-1:BUY"}
	h.SendOrderState(context.Background(), ev)

	require.Equal(t, 1, app.count())
	app.mu.Lock()
	assert.Equal(t, "robot-a:pos-1:BUY", app.evs[0].Comment)
	app.mu.Unlock()
}

// TestHandler_NilEventIgnored — nil-событие не доходит до ядра (защита очереди).
func TestHandler_NilEventIgnored(t *testing.T) {
	app := &fakeApplier{}
	h := NewOrderStreamHandler(app, zap.NewNop())
	h.SendOrderState(context.Background(), nil)
	require.Equal(t, 0, app.count())
}

func TestT58HandlerRoutesQuantityFailureWithoutApplyingOrderEvent(t *testing.T) {
	app := &fakeApplier{}
	h := NewOrderStreamHandler(app, zap.NewNop())
	var got *types.QuantityFailure
	h.SetOnQuantityFailure(func(_ context.Context, failure *types.QuantityFailure) { got = failure })
	failure := &types.QuantityFailure{AccountID: "account-a", Source: "live_order_stream", OrderID: "order-a", Reason: "malformed decimal"}

	h.SendOrderState(context.Background(), &events.OrderStateEvent{AccountID: "account-a", OrderID: "order-a", QuantityFailure: failure})

	require.Same(t, failure, got)
	require.Zero(t, app.count(), "invalid quantity must not reach PositionBook as ordinary order state")
}

// TestHandler_ApplierErrorLoggedNotPanic — критический сбой ядра логируется, handler продолжает
// обрабатывать последующие события (не роняет поток подписчика).
func TestHandler_ApplierErrorLoggedNotPanic(t *testing.T) {
	app := &fakeApplier{err: assert.AnError}
	h := NewOrderStreamHandler(app, zap.NewNop())
	h.SendOrderState(context.Background(), &events.OrderStateEvent{OrderID: "o-1"})
	h.SendOrderState(context.Background(), &events.OrderStateEvent{OrderID: "o-2"})
	require.Equal(t, 2, app.count(), "сбой одного события не останавливает обработку")
}

func TestHandler_IdentityErrorLogsRawExecIDWithoutCanonicalExecID(t *testing.T) {
	var output bytes.Buffer
	logger := zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&output), zapcore.ErrorLevel))
	identityErr := &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "order id owner conflict", Diagnostics: &types.IdentityConflictDiagnostics{
		AccountID: "account-1", PositionID: "position-1", RobotID: "robot-1", IdentityID: "identity-1",
		IncomingOrderID: "incoming-O", CanonicalOrderID: "canonical-O", MismatchField: "order_id",
		ExpectedValue: "canonical-O", ActualValue: "incoming-O",
	}}
	app := &fakeApplier{err: fmt.Errorf("wrapped apply: %w", identityErr)}
	h := NewOrderStreamHandler(app, logger)
	h.SendOrderState(context.Background(), &events.OrderStateEvent{AccountID: "account-1", OrderID: "incoming-O", ExecID: "order-stream-operation-E"})

	var fields map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(output.Bytes()), &fields))
	assert.Equal(t, "order stream: failed to apply order state", fields["msg"])
	assert.Equal(t, "order_stream", fields["event_source"])
	assert.Equal(t, "order-stream-operation-E", fields["exec_id"])
	assert.Equal(t, "incoming-O", fields["incoming_order_id"])
	assert.Equal(t, "canonical-O", fields["canonical_order_id"])
	assert.Equal(t, "order_id", fields["mismatch_field"])
	assert.NotContains(t, fields, "canonical_exec_id")
	assert.NotContains(t, fields, "incoming_exec_id")
}
