// trade_stream_intake_test.go — юнит-тесты врезки durable raw intake в live-путь (t-53, phase-2
// task-2.1/2.2): intake факта ДО apply (CON-002), per-fact error isolation (REQ-006 — отказ intake
// запрещает apply этого факта), и наблюдатель live-сессий провайдера (generation per pass/reconnect,
// CON-011). На фейках, без БД.
package order_stream

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// t53SpyApplier — фейк TradeApplier с журналом порядка (intake должен предшествовать apply).
type t53SpyApplier struct {
	mu  sync.Mutex
	log func(string)
	err error
}

func (a *t53SpyApplier) ApplyTrade(_ context.Context, ev *events.TradeEvent) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.log != nil {
		a.log("apply:" + ev.TradeID)
	}
	return a.err
}

// t53SpyIntake — фейк TradeRawIntake с журналом порядка и инжектируемым сбоем (per-fact isolation).
type t53SpyIntake struct {
	mu  sync.Mutex
	log func(string)
	err error
}

func (i *t53SpyIntake) IntakeLive(_ context.Context, ev *events.TradeEvent) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.log != nil {
		i.log("intake:" + ev.TradeID)
	}
	return i.err
}

func t53StreamEvent(tradeID string) *events.TradeEvent {
	return &events.TradeEvent{AccountID: "acc-1", TradeID: tradeID, OrderID: "o-1",
		Symbol: "SBER@TQBR", Side: v1.Side_SIDE_BUY}
}

// TestT53SendTrade_IntakesFactBeforeApply — AC-HAPPY-001 (live-срез): durable intake выполняется
// ПЕРЕД существующим apply-путём T-34; семантика apply не изменена (CON-003/CON-006).
func TestT53SendTrade_IntakesFactBeforeApply(t *testing.T) {
	var mu sync.Mutex
	var order []string
	appendLog := func(step string) {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, step)
	}
	applier := &t53SpyApplier{log: appendLog}
	intake := &t53SpyIntake{log: appendLog}
	h := NewTradeStreamHandler(applier, zap.NewNop())
	h.SetTradeRawIntake(intake)

	h.SendTrade(context.Background(), t53StreamEvent("tr-1"))

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, []string{"intake:tr-1", "apply:tr-1"}, order,
		"durable intake факта — до apply-пути (CON-002)")
}

// Ошибка A запрещает apply A, но не мешает intake и apply следующего B.
func TestT53SendTrade_IntakeErrorBlocksOnlyFailedFact(t *testing.T) {
	t.Parallel()
	var order []string
	appendLog := func(step string) { order = append(order, step) }
	applier := &t53SpyApplier{log: appendLog}
	intake := &t53SpyIntake{log: appendLog, err: fmt.Errorf("raw ledger down")}
	h := NewTradeStreamHandler(applier, zap.NewNop())
	h.SetTradeRawIntake(intake)
	h.SendTrade(context.Background(), t53StreamEvent("tr-1"))
	intake.err = nil
	h.SendTrade(context.Background(), t53StreamEvent("tr-2"))
	require.Equal(t, []string{"intake:tr-1", "intake:tr-2", "apply:tr-2"}, order)
}

// TestT53SendTrade_WithoutIntakeKeepsLegacyPath — без провязки intake (DI — task-4.2) live-путь
// живёт по прежней семантике T-34 (CON-003/CON-006).
func TestT53SendTrade_WithoutIntakeKeepsLegacyPath(t *testing.T) {
	var mu sync.Mutex
	var order []string
	appendLog := func(step string) {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, step)
	}
	applier := &t53SpyApplier{log: appendLog}
	h := NewTradeStreamHandler(applier, zap.NewNop())

	h.SendTrade(context.Background(), t53StreamEvent("tr-1"))
	h.SendTrade(context.Background(), nil) // nil-событие игнорируется как прежде

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, []string{"apply:tr-1"}, order)
}

// t53PassSpyStreaming — фейк TradeStreaming: каждый NewTradeStream возвращает новый канал (для
// эмуляции reconnect).
type t53PassSpyStreaming struct {
	mu      sync.Mutex
	chans   []chan *events.TradeEvent
	created int
}

func (s *t53PassSpyStreaming) NewTradeStream(_ context.Context, _ string) (TradeStreamHandle, <-chan *events.TradeEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := make(chan *events.TradeEvent)
	s.chans = append(s.chans, ch)
	s.created++
	return t53PassStreamHandle{}, ch
}

func (s *t53PassSpyStreaming) channel(i int) chan *events.TradeEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.chans[i]
}

// t53PassStreamHandle — no-op TradeStreamHandle.
type t53PassStreamHandle struct{}

func (t53PassStreamHandle) Start() {}
func (t53PassStreamHandle) Close() {}

// t53PassObserverSpy — шпион TradeLivePassObserver с фиксацией (account, outcome).
type t53PassObserverSpy struct {
	mu     sync.Mutex
	starts []string
	ends   []t53PassEnd
}

type t53PassEnd struct {
	account string
	outcome store.RawPassOutcome
}

func (o *t53PassObserverSpy) OnLiveSessionStart(_ context.Context, accountID string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.starts = append(o.starts, accountID)
}

func (o *t53PassObserverSpy) OnLiveSessionEnd(accountID string, outcome store.RawPassOutcome) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.ends = append(o.ends, t53PassEnd{account: accountID, outcome: outcome})
}

func (o *t53PassObserverSpy) startSnapshot() []string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]string(nil), o.starts...)
}

func (o *t53PassObserverSpy) endSnapshot() []t53PassEnd {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]t53PassEnd(nil), o.ends...)
}

// TestT53TradeProvider_LivePassObserverStartStop — CON-011 (unit-срез): старт live-сессии → новый
// source pass; штатная остановка → outcome=completed.
func TestT53TradeProvider_LivePassObserverStartStop(t *testing.T) {
	obs := &t53PassObserverSpy{}
	p := NewTradeStreamProvider(&t53PassSpyStreaming{}, WithTradeLogger(zap.NewNop()))
	p.SetLivePassObserver(obs)

	require.NoError(t, p.Start("acc-1", nil))
	require.Equal(t, []string{"acc-1"}, obs.startSnapshot(), "старт live-сессии — новый source pass")

	require.NoError(t, p.Stop("acc-1"))
	require.Equal(t, []t53PassEnd{{account: "acc-1", outcome: store.RawPassCompleted}}, obs.endSnapshot(),
		"штатная остановка live-сессии — outcome=completed")
}

// TestT53TradeProvider_LivePassObserverRotatesOnReconnect — CON-011 (unit-срез): успешный
// reconnect — новая live-сессия → второй OnLiveSessionStart (новый generation pass'а).
func TestT53TradeProvider_LivePassObserverRotatesOnReconnect(t *testing.T) {
	spy := &t53PassSpyStreaming{}
	obs := &t53PassObserverSpy{}
	after := func(time.Duration) <-chan time.Time {
		ch := make(chan time.Time, 1)
		ch <- time.Time{}
		return ch
	}
	p := NewTradeStreamProvider(spy, WithTradeClock(after), WithTradeLogger(zap.NewNop()))
	p.SetLivePassObserver(obs)

	require.NoError(t, p.Start("acc-1", nil))
	spy.mu.Lock()
	first := spy.chans[0]
	spy.mu.Unlock()

	close(first) // терминальный выход стрима → reconnect (часы готовы — backoff мгновенный)
	require.Eventually(t, func() bool {
		return len(obs.startSnapshot()) == 2
	}, 2*time.Second, 5*time.Millisecond, "успешный reconnect — новая live-сессия (новый pass)")
	require.Equal(t, []string{"acc-1", "acc-1"}, obs.startSnapshot())

	require.NoError(t, p.Stop("acc-1"))
	require.Equal(t, []t53PassEnd{{account: "acc-1", outcome: store.RawPassCompleted}}, obs.endSnapshot())
}
