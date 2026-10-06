package account_stream

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// immediateAfter — детерминированный таймер: канал уже закрыт → ожидание backoff мгновенно (по образцу
// order_stream_provider_test.go / ценового реального провайдера).
func immediateAfter(time.Duration) <-chan time.Time {
	ch := make(chan time.Time)
	close(ch)
	return ch
}

// fakeAccountHandle — тестовый handle потока счёта.
type fakeAccountHandle struct{ onClose func() }

func (h fakeAccountHandle) Start() {}
func (h fakeAccountHandle) Close() {
	if h.onClose != nil {
		h.onClose()
	}
}

// fakeAccountStreaming — тестовый транспорт AccountStreaming: создаёт канал кадров на каждый поток.
type fakeAccountStreaming struct {
	mu      sync.Mutex
	chans   []chan *AccountFrame
	created int
}

func newFakeAccountStreaming() *fakeAccountStreaming { return &fakeAccountStreaming{} }

func (f *fakeAccountStreaming) NewAccountStream(_ context.Context, _ string) (AccountStreamHandle, <-chan *AccountFrame) {
	ch := make(chan *AccountFrame, 10)
	f.mu.Lock()
	f.chans = append(f.chans, ch)
	f.created = len(f.chans)
	f.mu.Unlock()
	return fakeAccountHandle{}, ch
}

func (f *fakeAccountStreaming) chanAt(i int) chan *AccountFrame {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.chans[i]
}

func (f *fakeAccountStreaming) numCreated() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.created
}

func newTestAccountProvider(s *fakeAccountStreaming) *AccountStreamProvider {
	return NewAccountStreamProvider(s,
		WithReconnect(ReconnectConfig{InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond, MaxAttempts: 2}),
		WithClock(immediateAfter),
		WithLogger(zap.NewNop()),
	)
}

// spyConsumer — фейк AccountConsumer, захватывает кадры.
type spyConsumer struct {
	mu     sync.Mutex
	states []*AccountState
}

func (c *spyConsumer) SendAccountState(_ context.Context, st *AccountState) {
	c.mu.Lock()
	c.states = append(c.states, st)
	c.mu.Unlock()
}

func (c *spyConsumer) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.states)
}

func frame(equity string) *AccountState {
	d, _ := decimal.NewFromString(equity)
	return &AccountState{Equity: d, Positions: []*Position{}, Cash: []*Money{}}
}

// metricsSpy — фейк AccountStreamMetrics.
type metricsSpy struct {
	mu      sync.Mutex
	lost    int
	rec     int
	exh     int
	saved   int
	deduped int
}

func (m *metricsSpy) StreamLost(string)               { m.mu.Lock(); m.lost++; m.mu.Unlock() }
func (m *metricsSpy) StreamReconnected(string)        { m.mu.Lock(); m.rec++; m.mu.Unlock() }
func (m *metricsSpy) StreamReconnectExhausted(string) { m.mu.Lock(); m.exh++; m.mu.Unlock() }
func (m *metricsSpy) EventSaved(string)               { m.mu.Lock(); m.saved++; m.mu.Unlock() }
func (m *metricsSpy) EventDeduped(string)             { m.mu.Lock(); m.deduped++; m.mu.Unlock() }

func (m *metricsSpy) counts() (lost, rec, exh int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lost, m.rec, m.exh
}

func (m *metricsSpy) eventCounts() (saved, deduped int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.saved, m.deduped
}

// TestAccountProvider_StartIdempotentDelivers — Start поднимает поток ОДИН раз (повторный Start — no-op,
// стрим не дублируется); кадры доставляются редуктору (AC-HAPPY.1). Жизнь стрима = жизнь процесса.
func TestAccountProvider_StartIdempotentDelivers(t *testing.T) {
	tr := newFakeAccountStreaming()
	p := newTestAccountProvider(tr)
	cons := &spyConsumer{}
	lost := 0

	require.NoError(t, p.Start("acc-1", cons, func() { lost++ }))
	require.NoError(t, p.Start("acc-1", cons, func() { lost++ })) // идемпотентен
	require.True(t, p.IsRunning("acc-1"))
	require.Equal(t, 1, tr.numCreated(), "повторный Start не создаёт второй стрим")

	tr.chanAt(0) <- newAccountFrame(frame("1000"))
	require.Eventually(t, func() bool { return cons.count() == 1 }, time.Second, 5*time.Millisecond)
	assert.Zero(t, lost)
}

// TestAccountProvider_ReconnectRestoresOnFrame — после закрытия канала провайдер переподключается
// (новый стрим + метрика StreamReconnected), кадры снова доставляются (AC-HAPPY.8). Кадр = соединение
// живо → сброс счётчика попыток.
func TestAccountProvider_ReconnectRestoresOnFrame(t *testing.T) {
	tr := newFakeAccountStreaming()
	p := newTestAccountProvider(tr)
	defer p.Stop()
	cons := &spyConsumer{}
	ms := &metricsSpy{}
	p.SetAccountStreamMetrics(ms)
	rearm := 0
	p.SetOnReconnected(func() { rearm++ }) // t-35, AC-HAPPY.9: re-arm readiness на успешный reconnect

	require.NoError(t, p.Start("acc-1", cons, nil))
	tr.chanAt(0) <- newAccountFrame(frame("1000"))
	require.Eventually(t, func() bool { return cons.count() == 1 }, time.Second, 5*time.Millisecond)

	close(tr.chanAt(0)) // терминальный выход → reconnect
	require.Eventually(t, func() bool { return tr.numCreated() >= 2 }, time.Second, 5*time.Millisecond)

	tr.chanAt(1) <- newAccountFrame(frame("1001"))
	require.Eventually(t, func() bool { return cons.count() >= 2 }, time.Second, 5*time.Millisecond)
	_, rec, _ := ms.counts()
	assert.GreaterOrEqual(t, rec, 1, "успешный reconnect эмитит StreamReconnected")
	assert.GreaterOrEqual(t, rearm, 1, "успешный reconnect вызывает колбэк re-arm (SetAccountStreamOK(true))")
}

// TestAccountProvider_ReconnectExhaustedOnLost — закрытие канала без восстановления до MaxAttempts →
// onLost (процессный) + метрика StreamReconnectExhausted + процесс НЕ падает (AC-ERR.1/AC-HAPPY.8).
func TestAccountProvider_ReconnectExhaustedOnLost(t *testing.T) {
	tr := newFakeAccountStreaming()
	p := newTestAccountProvider(tr) // MaxAttempts=2
	defer p.Stop()
	cons := &spyConsumer{}
	ms := &metricsSpy{}
	p.SetAccountStreamMetrics(ms)
	onLostCalled := 0

	require.NoError(t, p.Start("acc-1", cons, func() { onLostCalled++ }))

	// Закрываем каналы последовательно: каждый цикл reconnect создаёт новый канал.
	close(tr.chanAt(0))
	require.Eventually(t, func() bool { return tr.numCreated() >= 2 }, time.Second, 5*time.Millisecond)
	close(tr.chanAt(1))
	require.Eventually(t, func() bool { return tr.numCreated() >= 3 }, time.Second, 5*time.Millisecond)
	close(tr.chanAt(2)) // третье закрытие превышает MaxAttempts=2 → исчерпание

	require.Eventually(t, func() bool { return !p.IsRunning("acc-1") }, time.Second, 5*time.Millisecond)
	require.Eventually(t, func() bool { return onLostCalled >= 1 }, time.Second, 5*time.Millisecond)
	_, _, exh := ms.counts()
	assert.GreaterOrEqual(t, exh, 1, "исчерпание эмитит StreamReconnectExhausted")
}

// TestAccountProvider_NoDataOnStartNoCrash — старт без данных/кадра не падает и не шлёт ошибок до
// появления кадра (AC-ERR.5): поток жив (IsRunning), кадры доставляются при появлении.
func TestAccountProvider_NoDataOnStartNoCrash(t *testing.T) {
	tr := newFakeAccountStreaming()
	p := newTestAccountProvider(tr)
	defer p.Stop()
	cons := &spyConsumer{}
	require.NoError(t, p.Start("acc-1", cons, nil))
	require.True(t, p.IsRunning("acc-1"))

	tr.chanAt(0) <- newAccountFrame(frame("10"))
	require.Eventually(t, func() bool { return cons.count() == 1 }, time.Second, 5*time.Millisecond)
}
