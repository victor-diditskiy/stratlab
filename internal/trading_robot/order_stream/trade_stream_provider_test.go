// trade_stream_provider_test.go — юнит-тесты TradeStreamProvider (t-34, фаза 2, task-2.2): жизнь
// стрима = жизнь процесса (Start один раз, идемпотентно; НЕТ owner/refcount — потребитель сделок —
// трейд-лента). Покрывает: идемпотентный Start + подписку process-level хендлера, reconnect/backoff
// ≤ MaxAttempts + единый process-wide onLost, subscribe/unsubscribe с очередью (AC-HAPPY-STREAM.9,
// AC-ERR-STREAM.1). По образцу order_stream_provider_test.go.
package order_stream

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
)

// fakeTradeStreamHandle — тестовый handle потока сделок.
type fakeTradeStreamHandle struct{ onClose func() }

func (h fakeTradeStreamHandle) Start() {}
func (h fakeTradeStreamHandle) Close() {
	if h.onClose != nil {
		h.onClose()
	}
}

// fakeTradeStreaming — тестовый transport TradeStreaming: создаёт канал событий на каждый поток.
type fakeTradeStreaming struct {
	mu      sync.Mutex
	chans   []chan *events.TradeEvent
	created int
}

func newFakeTradeStreaming() *fakeTradeStreaming { return &fakeTradeStreaming{} }

func (f *fakeTradeStreaming) NewTradeStream(_ context.Context, _ string) (TradeStreamHandle, <-chan *events.TradeEvent) {
	ch := make(chan *events.TradeEvent, 10)
	f.mu.Lock()
	f.chans = append(f.chans, ch)
	f.created = len(f.chans)
	ch0 := ch
	f.mu.Unlock()
	return fakeTradeStreamHandle{}, ch0
}

func (f *fakeTradeStreaming) chanAt(i int) chan *events.TradeEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.chans[i]
}

func (f *fakeTradeStreaming) numCreated() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.created
}

func newTestTradeProvider(s *fakeTradeStreaming) *TradeStreamProvider {
	return NewTradeStreamProvider(s,
		WithTradeReconnect(ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 3}),
		WithTradeClock(immediateAfter),
		WithTradeLogger(zap.NewNop()),
	)
}

// spyTradeSubscriber — фейк AccountTradeSubscriber, захватывает события.
type spyTradeSubscriber struct {
	mu   sync.Mutex
	evs  []*events.TradeEvent
	done chan struct{}
}

func newSpyTradeSubscriber() *spyTradeSubscriber {
	return &spyTradeSubscriber{done: make(chan struct{})}
}

func (s *spyTradeSubscriber) SendTrade(_ context.Context, ev *events.TradeEvent) {
	s.mu.Lock()
	s.evs = append(s.evs, ev)
	s.mu.Unlock()
	select {
	case s.done <- struct{}{}:
	default:
	}
}

func (s *spyTradeSubscriber) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.evs)
}

// TestTradeProvider_StartIdempotentSubscribesHandlerOnce — Start поднимает стрим сделок ОДИН раз и подписывает
// процессный хендлер (SetTradeHandler → перехват при установлении стрима); повторный Start — no-op (новый
// стрим не создаётся, дубля подписки/доставки нет). Жизнь стрима не зависит от числа роботов.
func TestTradeProvider_StartIdempotentSubscribesHandlerOnce(t *testing.T) {
	tr := newFakeTradeStreaming()
	p := newTestTradeProvider(tr)
	handler := newSpyTradeSubscriber()
	lost := 0
	p.SetTradeHandler(handler)

	require.NoError(t, p.Start("acc-1", func() { lost++ }))
	require.True(t, p.IsRunning("acc-1"))
	require.Equal(t, 1, tr.numCreated(), "первый Start создаёт один стрим")

	ch := tr.chanAt(0)
	ch <- &events.TradeEvent{TradeID: "tr-1", OrderID: "o-1", Comment: "robot-a:pos-1:BUY"}
	require.Eventually(t, func() bool { return handler.count() == 1 }, time.Second, time.Millisecond)

	// Повторный Start того же счёта — идемпотентный no-op.
	require.NoError(t, p.Start("acc-1", func() { lost++ }))
	require.Equal(t, 1, tr.numCreated(), "повторный Start не создаёт новый стрим")
	require.True(t, p.IsRunning("acc-1"))

	ch <- &events.TradeEvent{TradeID: "tr-2", OrderID: "o-2", Comment: "robot-b:pos-2:BUY"}
	require.Eventually(t, func() bool { return handler.count() == 2 }, time.Second, time.Millisecond)
	require.Never(t, func() bool { return handler.count() > 2 }, 120*time.Millisecond, 20*time.Millisecond,
		"повторный Start не должен дублировать доставку хендлеру")

	require.NoError(t, p.Stop("acc-1"))
	require.False(t, p.IsRunning("acc-1"))
	p.Stop()
}

// TestTradeProvider_StartBeforeHandlerSubscribed — Start поднял стрим до регистрации хендлера; последующий
// SetTradeHandler провязывает хендлер на уже активный стрим (идемпотентно, без дубля).
func TestTradeProvider_StartBeforeHandlerSubscribed(t *testing.T) {
	tr := newFakeTradeStreaming()
	p := newTestTradeProvider(tr)

	require.NoError(t, p.Start("acc-1", func() {}))
	require.Equal(t, 1, tr.numCreated())

	handler := newSpyTradeSubscriber()
	p.SetTradeHandler(handler)

	tr.chanAt(0) <- &events.TradeEvent{TradeID: "tr-1", OrderID: "o-1"}
	require.Eventually(t, func() bool { return handler.count() == 1 }, time.Second, time.Millisecond,
		"хендлер подписан на уже активный стрим")

	p.SetTradeHandler(handler)
	tr.chanAt(0) <- &events.TradeEvent{TradeID: "tr-2", OrderID: "o-2"}
	require.Eventually(t, func() bool { return handler.count() == 2 }, time.Second, time.Millisecond)
	require.Never(t, func() bool { return handler.count() > 2 }, 120*time.Millisecond, 20*time.Millisecond)

	require.NoError(t, p.Stop("acc-1"))
	p.Stop()
}

// TestTradeProvider_ReconnectExhaustsCallsOnLost — AC-ERR-STREAM.1: при исчерпании попыток переподключения
// (после разрыва) провайдер зовёт единый process-wide onLost и перестаёт быть запущенным.
func TestTradeProvider_ReconnectExhaustsCallsOnLost(t *testing.T) {
	tr := newFakeTradeStreaming()
	p := NewTradeStreamProvider(tr,
		WithTradeReconnect(ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 2}),
		WithTradeClock(immediateAfter),
		WithTradeLogger(zap.NewNop()),
	)
	var mu sync.Mutex
	lost := 0
	onLost := func() { mu.Lock(); lost++; mu.Unlock() }

	require.NoError(t, p.Start("acc-1", onLost))
	require.True(t, p.IsRunning("acc-1"))

	closedIdx := 0
	deadline := time.Now().Add(3 * time.Second)
	for p.IsRunning("acc-1") {
		mu.Lock()
		n := tr.numCreated()
		mu.Unlock()
		if n > closedIdx {
			close(tr.chanAt(closedIdx))
			closedIdx++
			continue
		}
		if time.Now().After(deadline) {
			t.Fatal("провайдер не остановился после исчерпания попыток переподключения")
		}
		time.Sleep(2 * time.Millisecond)
	}

	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return lost == 1
	}, time.Second, time.Millisecond, "onLost (process-wide) должен быть вызван после исчерпания попыток")

	require.False(t, p.IsRunning("acc-1"), "поток гасится после исчерпания попыток")
	require.Equal(t, 3, tr.numCreated(), "первичный + попытки переподключения")
	p.Stop()
}

// TestTradeProvider_ReconnectsWithoutExhausting — после разрыва провайдер переподключается и поток снова жив
// (пока попытки не исчерпаны); process-wide onLost НЕ вызывается при успешном переподключении.
func TestTradeProvider_ReconnectsWithoutExhausting(t *testing.T) {
	tr := newFakeTradeStreaming()
	p := NewTradeStreamProvider(tr,
		WithTradeReconnect(ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 5}),
		WithTradeClock(immediateAfter),
		WithTradeLogger(zap.NewNop()),
	)
	lost := 0

	require.NoError(t, p.Start("acc-1", func() { lost++ }))

	close(tr.chanAt(0))
	require.Eventually(t, func() bool { return tr.numCreated() >= 2 }, time.Second, time.Millisecond)
	require.True(t, p.IsRunning("acc-1"), "после успешного переподключения поток жив")
	require.Equal(t, 0, lost, "onLost не вызывается при успешном переподключении")
	p.Stop()
}

// TestTradeProvider_SubscribeQueueDelivers — подписчик получает события сделок счёта через очередь/воркера
// в порядке поступления (треб. 25; AC-HAPPY-STREAM.9 трансп).
func TestTradeProvider_SubscribeQueueDelivers(t *testing.T) {
	tr := newFakeTradeStreaming()
	p := newTestTradeProvider(tr)
	spy := newSpyTradeSubscriber()

	require.NoError(t, p.Start("acc-1", func() {}))
	require.NoError(t, p.Subscribe(spy, "acc-1"))

	ch := tr.chanAt(0)
	ch <- &events.TradeEvent{TradeID: "tr-1", OrderID: "o-1", Side: 0}
	ch <- &events.TradeEvent{TradeID: "tr-2", OrderID: "o-2", Side: 0}

	require.Eventually(t, func() bool { return spy.count() == 2 }, time.Second, time.Millisecond)
	spy.mu.Lock()
	assert.Equal(t, "tr-1", spy.evs[0].TradeID)
	assert.Equal(t, "tr-2", spy.evs[1].TradeID)
	spy.mu.Unlock()

	require.NoError(t, p.Subscribe(spy, "acc-1"), "повторная подписка того же subscriber — no-op (idempotent)")

	ch <- &events.TradeEvent{TradeID: "tr-3", OrderID: "o-3"}
	require.Never(t, func() bool { return spy.count() > 3 }, 120*time.Millisecond, 20*time.Millisecond)
	require.NoError(t, p.Unsubscribe(spy, "acc-1"))
	p.Stop()
}
