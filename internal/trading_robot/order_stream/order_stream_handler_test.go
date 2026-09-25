// order_stream_handler_test.go — юнит-тесты OrderStreamHandler (t-32, task-4.3/4.4): получение события
// через AccountOrderSubscriber и маршрутизация в ядро ApplyOrderState; nil/ошибочные события игнорируются.
package order_stream

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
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

// TestHandler_ApplierErrorLoggedNotPanic — критический сбой ядра логируется, handler продолжает
// обрабатывать последующие события (не роняет поток подписчика).
func TestHandler_ApplierErrorLoggedNotPanic(t *testing.T) {
	app := &fakeApplier{err: assert.AnError}
	h := NewOrderStreamHandler(app, zap.NewNop())
	h.SendOrderState(context.Background(), &events.OrderStateEvent{OrderID: "o-1"})
	h.SendOrderState(context.Background(), &events.OrderStateEvent{OrderID: "o-2"})
	require.Equal(t, 2, app.count(), "сбой одного события не останавливает обработку")
}
