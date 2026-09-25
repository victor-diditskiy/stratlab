// order_stream_provider_test.go — юнит-тесты OrderStreamProvider (t-32, task-4.1, доработка):
// жизнь стрима = жизнь процесса (Start один раз, идемпотентно; НЕТ owner/refcount по роботам —
// потребитель заявок — PositionBook). Покрывает: идемпотентный Start + подписку process-level хендлера
// (AC-HAPPY-STREAM.1/3), reconnect/backoff ≤ MaxAttempts + единый process-wide onLost
// (AC-HAPPY-STREAM.2, AC-ERR-STREAM.1), subscribe/unsubscribe с очередью на подписчика (треб. 25).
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

// immediateAfter — детерминированный таймер: канал уже закрыт → ожидание backoff мгновенно,
// без реального time.Sleep (по образцу ценового realtime_provider_test.go).
func immediateAfter(time.Duration) <-chan time.Time {
	ch := make(chan time.Time)
	close(ch)
	return ch
}

// fakeStreamHandle — тестовый handle потока заявок.
type fakeStreamHandle struct{ onClose func() }

func (h fakeStreamHandle) Start() {}
func (h fakeStreamHandle) Close() {
	if h.onClose != nil {
		h.onClose()
	}
}

// fakeStreaming — тестовый transport OrderStreaming: создаёт канал событий на каждый поток.
type fakeStreaming struct {
	mu      sync.Mutex
	chans   []chan *events.OrderStateEvent
	created int
}

func newFakeStreaming() *fakeStreaming { return &fakeStreaming{} }

func (f *fakeStreaming) NewOrderStream(_ context.Context, _ string) (OrderStreamHandle, <-chan *events.OrderStateEvent) {
	ch := make(chan *events.OrderStateEvent, 10)
	f.mu.Lock()
	f.chans = append(f.chans, ch)
	f.created = len(f.chans)
	ch0 := ch
	f.mu.Unlock()
	return fakeStreamHandle{}, ch0
}

func (f *fakeStreaming) chanAt(i int) chan *events.OrderStateEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.chans[i]
}

func (f *fakeStreaming) numCreated() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.created
}

func newTestProvider(s *fakeStreaming) *OrderStreamProvider {
	return NewOrderStreamProvider(s,
		WithReconnect(ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 3}),
		WithClock(immediateAfter),
		WithLogger(zap.NewNop()),
	)
}

// spyOrderSubscriber — фейк AccountOrderSubscriber, захватывает события.
type spyOrderSubscriber struct {
	mu   sync.Mutex
	evs  []*events.OrderStateEvent
	done chan struct{}
}

func newSpyOrderSubscriber() *spyOrderSubscriber {
	return &spyOrderSubscriber{done: make(chan struct{})}
}

func (s *spyOrderSubscriber) SendOrderState(_ context.Context, ev *events.OrderStateEvent) {
	s.mu.Lock()
	s.evs = append(s.evs, ev)
	s.mu.Unlock()
	select {
	case s.done <- struct{}{}:
	default:
	}
}

func (s *spyOrderSubscriber) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.evs)
}

// TestProvider_StartIdempotentSubscribesHandlerOnce — Start поднимает стрим счёта ОДИН раз и подписывает
// процессный хендлер (SetOrderHandler → перехват при установлении стрима); повторный Start — no-op
// (новый стрим не создаётся, дубля подписки/доставки нет). Жизнь стрима не зависит от числа роботов.
func TestProvider_StartIdempotentSubscribesHandlerOnce(t *testing.T) {
	tr := newFakeStreaming()
	p := newTestProvider(tr)
	handler := newSpyOrderSubscriber()
	lost := 0
	p.SetOrderHandler(handler)

	require.NoError(t, p.Start("acc-1", func() { lost++ }))
	require.True(t, p.IsRunning("acc-1"))
	require.Equal(t, 1, tr.numCreated(), "первый Start создаёт один стрим")

	ch := tr.chanAt(0)
	ch <- &events.OrderStateEvent{OrderID: "o-1", Comment: "robot-a:pos-1:BUY"}
	require.Eventually(t, func() bool { return handler.count() == 1 }, time.Second, time.Millisecond)

	// Повторный Start того же счёта — идемпотентный no-op, стрим/подписка не дублируются.
	require.NoError(t, p.Start("acc-1", func() { lost++ }))
	require.Equal(t, 1, tr.numCreated(), "повторный Start не создаёт новый стрим")
	require.True(t, p.IsRunning("acc-1"))

	ch <- &events.OrderStateEvent{OrderID: "o-2", Comment: "robot-b:pos-2:BUY"}
	require.Eventually(t, func() bool { return handler.count() == 2 }, time.Second, time.Millisecond)
	require.Never(t, func() bool { return handler.count() > 2 }, 120*time.Millisecond, 20*time.Millisecond,
		"повторный Start не должен дублировать доставку хендлеру")

	// Владельцев/Release нет: стрим гаснет только процессным Stop.
	require.NoError(t, p.Stop("acc-1"))
	require.False(t, p.IsRunning("acc-1"))
	p.Stop()
}

// TestProvider_StartBeforeHandlerSubscribed — Start поднял стрим до регистрации хендлера; последующий
// SetOrderHandler провязывает хендлер на уже активный стрим (идемпотентно, без дубля).
func TestProvider_StartBeforeHandlerSubscribed(t *testing.T) {
	tr := newFakeStreaming()
	p := newTestProvider(tr)

	require.NoError(t, p.Start("acc-1", func() {}))
	require.Equal(t, 1, tr.numCreated())

	handler := newSpyOrderSubscriber()
	p.SetOrderHandler(handler)

	tr.chanAt(0) <- &events.OrderStateEvent{OrderID: "o-1", Comment: "robot-a:pos-1:BUY"}
	require.Eventually(t, func() bool { return handler.count() == 1 }, time.Second, time.Millisecond,
		"хендлер подписан на уже активный стрим")

	// Повторная регистрация того же хендлера — идемпотентно, без дубля.
	p.SetOrderHandler(handler)
	tr.chanAt(0) <- &events.OrderStateEvent{OrderID: "o-2", Comment: "robot-a:pos-2:BUY"}
	require.Eventually(t, func() bool { return handler.count() == 2 }, time.Second, time.Millisecond)
	require.Never(t, func() bool { return handler.count() > 2 }, 120*time.Millisecond, 20*time.Millisecond)

	require.NoError(t, p.Stop("acc-1"))
	p.Stop()
}

// TestProvider_ReconnectExhaustsCallsOnLost — AC-HAPPY-STREAM.2/AC-ERR-STREAM.1: при исчерпании попыток
// переподключения (после разрыва) провайдер зовёт единый process-wide onLost и перестаёт быть запущенным.
func TestProvider_ReconnectExhaustsCallsOnLost(t *testing.T) {
	tr := newFakeStreaming()
	p := NewOrderStreamProvider(tr,
		WithReconnect(ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 2}),
		WithClock(immediateAfter),
		WithLogger(zap.NewNop()),
	)
	var mu sync.Mutex
	lost := 0
	onLost := func() { mu.Lock(); lost++; mu.Unlock() }

	require.NoError(t, p.Start("acc-1", onLost))
	require.True(t, p.IsRunning("acc-1"))

	// Последовательно закрываем каждый новый канал, провоцируя разрывы до исчерпания MaxAttempts (2).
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
	// Созданные потоки = 1 первичный + MaxAttempts попыток.
	require.Equal(t, 3, tr.numCreated(), "первичный + попытки переподключения")
	p.Stop()
}

// TestProvider_ReconnectsWithoutExhausting — после разрыва провайдер переподключается и поток снова жив
// (пока попытки не исчерпаны); process-wide onLost НЕ вызывается при успешном переподключении.
func TestProvider_ReconnectsWithoutExhausting(t *testing.T) {
	tr := newFakeStreaming()
	p := NewOrderStreamProvider(tr,
		WithReconnect(ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 5}),
		WithClock(immediateAfter),
		WithLogger(zap.NewNop()),
	)
	lost := 0

	require.NoError(t, p.Start("acc-1", func() { lost++ }))

	close(tr.chanAt(0))
	// Провайдер переподключился (попытки не исчерпаны) — поток снова запущен, onLost не вызван.
	require.Eventually(t, func() bool { return tr.numCreated() >= 2 }, time.Second, time.Millisecond)
	require.True(t, p.IsRunning("acc-1"), "после успешного переподключения поток жив")
	require.Equal(t, 0, lost, "onLost не вызывается при успешном переподключении")
	p.Stop()
}

// TestProvider_SubscribeQueueDelivers — подписчик получает события заявок счёта через очередь/воркера
// (треб. 25, AC-HAPPY-STREAM.3 трансп) в порядке поступления.
func TestProvider_SubscribeQueueDelivers(t *testing.T) {
	tr := newFakeStreaming()
	p := newTestProvider(tr)
	spy := newSpyOrderSubscriber()

	require.NoError(t, p.Start("acc-1", func() {}))
	require.NoError(t, p.Subscribe(spy, "acc-1"))

	ch := tr.chanAt(0)
	ch <- &events.OrderStateEvent{OrderID: "o-1", Comment: "robot-a:pos-1:BUY"}
	ch <- &events.OrderStateEvent{OrderID: "o-2", Comment: "robot-a:pos-1:SELL"}

	require.Eventually(t, func() bool { return spy.count() == 2 }, time.Second, time.Millisecond)
	spy.mu.Lock()
	assert.Equal(t, "o-1", spy.evs[0].OrderID)
	assert.Equal(t, "o-2", spy.evs[1].OrderID)
	spy.mu.Unlock()

	// Повторная подписка ТОГО ЖЕ subscriber — идемпотентный no-op, не дублирует доставку.
	require.NoError(t, p.Subscribe(spy, "acc-1"), "повторная подписка того же subscriber — no-op (idempotent)")

	// Событие после идемпотентной повторной подписки НЕ доставляется дважды.
	ch <- &events.OrderStateEvent{OrderID: "o-3", Comment: "robot-a:pos-1:BUY"}
	require.Never(t, func() bool { return spy.count() > 3 }, 120*time.Millisecond, 20*time.Millisecond)
	require.NoError(t, p.Unsubscribe(spy, "acc-1"))
	p.Stop()
}
