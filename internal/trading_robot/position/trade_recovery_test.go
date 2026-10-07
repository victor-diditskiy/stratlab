// trade_recovery_test.go — юнит-тесты восстановления исполнений счёта (t-34, task-5.1/AC-HAPPY.9/10,
// AC-ERR.2): одноразовый pull GetTrades, применение тем же ApplyTrade путём, bounded-ретрай транзиентного
// флапа и нефатальная деградация при персистентном сбое. Против фейков, без БД.
package position

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

func TestTradeMatchesKnownOrderDoesNotUseSourceScopedExecID(t *testing.T) {
	identityID := uuid.New()
	trade := &store.FinamTrade{OrderID: "trade-source-id", Size: decimal.NewFromInt(2)}
	canonicalOrderID := "canonical-order-id"

	require.False(t, tradeMatchesKnownOrder(trade, &canonicalOrderID, identityID),
		"Trade.OrderID equal to a different source's ExecID must not count toward coverage")

	trade.OrderID = canonicalOrderID
	require.True(t, tradeMatchesKnownOrder(trade, &canonicalOrderID, identityID),
		"canonical OrderID remains a valid legacy attribution key")

	otherIdentityID := uuid.New()
	trade.OrderIdentityID = &otherIdentityID
	require.False(t, tradeMatchesKnownOrder(trade, &canonicalOrderID, identityID),
		"a conflicting canonical identity must not fall back to OrderID")
	trade.OrderIdentityID = &identityID
	require.True(t, tradeMatchesKnownOrder(trade, &canonicalOrderID, identityID))
}

// fakeTradeSource — фейк tradesReader: возвращает заданный срез трейдов; failGet/failSeq эмулируют сбой
// GetTrades (AC-HAPPY.10: Unavailable ×N → успех; AC-ERR.2: персистентный флап).
type fakeTradeSource struct {
	mu      sync.Mutex
	trades  []*events.TradeEvent
	failGet error   // статический сбой (всегда)
	failSeq []error // последовательные сбои; последний nil ⇒ успех после N транзиентных
	calls   int     // число вызовов GetTrades
}

func newFakeTradeSource() *fakeTradeSource { return &fakeTradeSource{} }

func (f *fakeTradeSource) GetTrades(_ context.Context, _ string) ([]*events.TradeEvent, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.failGet != nil {
		return nil, f.failGet
	}
	if len(f.failSeq) > 0 {
		err := f.failSeq[0]
		f.failSeq = f.failSeq[1:]
		if err != nil {
			return nil, err
		}
	}
	return f.trades, nil
}

// fakeTradeRecoveryRec — фейк tradeRecoveryMetrics со счётчиками (AC-HAPPY.10, §7 recovery-set).
type fakeTradeRecoveryRec struct {
	mu       sync.Mutex
	finished int
	failed   int
	replayed int
	retried  int
	obs      float64
}

func (r *fakeTradeRecoveryRec) TradeRecoveryFinished() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.finished++
}
func (r *fakeTradeRecoveryRec) TradeRecoveryFailed() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failed++
}
func (r *fakeTradeRecoveryRec) TradeRecoveryReplayed() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.replayed++
}
func (r *fakeTradeRecoveryRec) TradeRecoveryRetried(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.retried += n
}
func (r *fakeTradeRecoveryRec) TradeRecoveryObserve(f float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.obs = f
}

// recoveryBook собирает книгу с фейк-трейдлентой, фейк-источником трейдов и фейк-метриками восстановления.
func recoveryBook(t *testing.T, src *fakeTradeSource) (book *PositionBook, rec *fakeTradeRecoveryRec) {
	t.Helper()
	seg, _ := newTestBook()
	book = seg.book
	rec = &fakeTradeRecoveryRec{}
	book.SetTradesReader(src)
	book.SetTradeRecoveryMetrics(rec)
	return book, rec
}

// TestRecovery_AppliesTradesToClosedPosition — AC-HAPPY.9: после «рестарта» закрытая позиция, чьи
// исполнения не были обработаны; ReconcileFromTrades применяет трейды тем же ApplyTrade путём → агрегаты
// сходятся к live-эквиваленту (entry/exit VWAP, profit, slippage), без дублей.
func TestRecovery_AppliesTradesToClosedPosition(t *testing.T) {
	src := newFakeTradeSource()
	book, rec := recoveryBook(t, src)
	ctx := context.Background()

	p := seedClosedPosition(t, book.positions.(*fakePositions), book.localOrders.(*fakeLocalOrders), 5, 5)
	src.trades = []*events.TradeEvent{
		tradeEvent("tr-1", "o-open", "robot-1:"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY),
		tradeEvent("tr-2", "o-open", "robot-1:"+p.ID+":BUY", 101, 3, v1.Side_SIDE_BUY),
		tradeEvent("tr-3", "o-close", "robot-1:"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL),
	}

	require.NoError(t, book.ReconcileFromTrades(ctx, "acc-1"))
	require.Equal(t, 1, src.calls, "GetTrades вызван один раз (одноразовый recovery)")

	trades := book.trades.(*fakeTrades)
	require.NotNil(t, trades.byID("tr-1"))
	require.NotNil(t, trades.byID("tr-2"))
	require.NotNil(t, trades.byID("tr-3"))

	got, _ := book.positions.(*fakePositions).GetPositionByID(ctx, p.ID)
	require.NotNil(t, got)
	require.InEpsilon(t, 100.6, *got.EntryFillPrice, 1e-9, "VWAP входа (100·2+101·3)/5")
	require.InEpsilon(t, 200.0, *got.ExitFillPrice, 1e-9)
	require.InEpsilon(t, (200.0-100.6)*5, *got.Profit, 1e-6, "long profit = (exit−entry)·qty_filled(выхода)")
	require.InEpsilon(t, 0.6, *got.SlippageEntry, 1e-9)
	require.InDelta(t, 0.0, *got.SlippageExit, 1e-9)
	require.Equal(t, 0, rec.retried, "без флапа ретрае нет")
}

// TestRecovery_DedupTradeID — AC-HAPPY.9: трейд, уже применённый live, при recovery не дублируется
// (идемпотентность по trade_id) — повторный вызов ApplyTrade/восстановления не плодит строку.
func TestRecovery_DedupTradeID(t *testing.T) {
	src := newFakeTradeSource()
	book, _ := recoveryBook(t, src)
	ctx := context.Background()

	p := seedClosedPosition(t, book.positions.(*fakePositions), book.localOrders.(*fakeLocalOrders), 5, 5)
	ev := tradeEvent("tr-dup", "o-open", "robot-1:"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY)
	// Live-путь уже применил этот трейд.
	require.NoError(t, book.ApplyTrade(ctx, ev))
	src.trades = []*events.TradeEvent{ev}

	require.NoError(t, book.ReconcileFromTrades(ctx, "acc-1"))

	trades := book.trades.(*fakeTrades)
	cnt := 0
	trades.mu.Lock()
	for _, x := range trades.trades {
		if x.TradeID == "tr-dup" {
			cnt++
		}
	}
	trades.mu.Unlock()
	require.Equal(t, 1, cnt, "дубль trade_id не плодит строку при recovery")
}

func TestRecovery_UnattributedTradeDoesNotReportSuccess(t *testing.T) {
	src := newFakeTradeSource()
	book, rec := recoveryBook(t, src)
	src.trades = []*events.TradeEvent{
		tradeEvent("tr-unattributed", "unknown-order", "", 100, 1, v1.Side_SIDE_BUY),
	}

	err := book.ReconcileFromTrades(context.Background(), "acc-1")
	require.Error(t, err, "неатрибутируемый факт не должен завершать Trade source успехом")
	var reconciliationErr *ReconciliationError
	require.ErrorAs(t, err, &reconciliationErr)
	require.Equal(t, ReconciliationApply, reconciliationErr.Stage)
	require.Equal(t, 1, rec.failed)
	require.Zero(t, rec.finished)
}

func TestTradeCoverageDoesNotFallbackFromOrderIDToExecID(t *testing.T) {
	identityID := uuid.New()
	orderID := "canonical-order"
	trade := &store.FinamTrade{OrderID: "broker-exec-id"}

	require.False(t, tradeMatchesKnownOrder(trade, &orderID, identityID),
		"legacy trade order_id containing ExecID must not count as canonical order coverage")
	trade.OrderID = orderID
	require.True(t, tradeMatchesKnownOrder(trade, &orderID, identityID))
}

// TestRecovery_TransientFlap_ThenSuccess — AC-HAPPY.10: GetTrades на recovery-пути возвращает транзиентную
// ошибку (Unavailable) один раз, затем успех → bounded-ретрай через brokerretry.Retry сходится без
// деградации; retried_total инкрементирован на число ретраируемых попыток.
func TestRecovery_TransientFlap_ThenSuccess(t *testing.T) {
	src := newFakeTradeSource()
	book, rec := recoveryBook(t, src)
	ctx := context.Background()

	p := seedClosedPosition(t, book.positions.(*fakePositions), book.localOrders.(*fakeLocalOrders), 5, 5)
	src.failSeq = []error{status.Error(codes.Unavailable, "broker flap")}
	src.trades = []*events.TradeEvent{
		tradeEvent("tr-e", "o-open", "robot-1:"+p.ID+":BUY", 100, 5, v1.Side_SIDE_BUY),
		tradeEvent("tr-x", "o-close", "robot-1:"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL),
	}

	require.NoError(t, book.ReconcileFromTrades(ctx, "acc-1"), "флап ретраится, recovery сходится")
	require.Equal(t, 2, src.calls, "1 транзиентный сбой + успех")
	require.Equal(t, 1, rec.retried, "одна ретраируемая попытка зафиксирована")
	require.Positive(t, rec.obs, "длительность recovery записана")

	got, _ := book.positions.(*fakePositions).GetPositionByID(ctx, p.ID)
	require.NotNil(t, got)
	require.InEpsilon(t, 100, *got.EntryFillPrice, 1e-9, "исполнения применены после флапа (VWAP=100)")
}

// TestRecovery_PersistentFlap_NonFatal — AC-ERR.2: персистентный флап GetTrades после исчерпания
// bounded-ретрая → возврат ошибки (НЕ паника/остановка), процесс жив; live-обработка не затронута.
func TestRecovery_PersistentFlap_NonFatal(t *testing.T) {
	src := newFakeTradeSource()
	book, rec := recoveryBook(t, src)
	ctx := context.Background()

	seedClosedPosition(t, book.positions.(*fakePositions), book.localOrders.(*fakeLocalOrders), 5, 5)
	src.failGet = status.Error(codes.Unavailable, "broker down forever")

	err := book.ReconcileFromTrades(ctx, "acc-1")
	require.Error(t, err, "после bounded-ретрая возвращается последняя ошибка (нефатально для процесса)")
	require.Equal(t, tradeRecoveryMaxAttempts, src.calls, "исчерпано ровно attempts попыток")
	require.Equal(t, tradeRecoveryMaxAttempts-1, rec.retried, "все промежуточные попытки = ретраи")
	require.Positive(t, rec.obs)
}

// TestRecovery_OncePerProcess — одноразовость: повторный вызов ReconcileFromTrades не тянет GetTrades снова.
func TestRecovery_OncePerProcess(t *testing.T) {
	src := newFakeTradeSource()
	book, _ := recoveryBook(t, src)
	ctx := context.Background()

	p := seedClosedPosition(t, book.positions.(*fakePositions), book.localOrders.(*fakeLocalOrders), 5, 5)
	src.trades = []*events.TradeEvent{
		tradeEvent("tr-o", "o-close", "robot-1:"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL),
	}
	require.NoError(t, book.ReconcileFromTrades(ctx, "acc-1"))
	require.NoError(t, book.ReconcileFromTrades(ctx, "acc-1"), "повтор — no-op")
	require.Equal(t, 1, src.calls, "GetTrades тянется ровно один раз за жизнь книги")
}

// TestRecovery_NoSource_Noop — источник не провязан (фаза 6) → метод no-op, нефатально.
func TestRecovery_NoSource_Noop(t *testing.T) {
	seg, _ := newTestBook()
	require.NoError(t, seg.book.ReconcileFromTrades(context.Background(), "acc-1"), "без источника — no-op")
}

// Отказ одной позиции не прерывает независимый факт; replay/external не считаются applied.
func TestRecovery_IdentityRefusalContinuesIndependentPosition(t *testing.T) {
	src := newFakeTradeSource()
	book, rec := recoveryBook(t, src)
	positions := book.positions.(*fakePositions)
	a := seedOpenPosition(t, positions, nil)
	b := seedOpenPosition(t, positions, nil)
	writer := &refusingRecoveryTrades{fakeTrades: newFakeTrades(), refusedPosition: a.ID}
	book.trades = writer
	book.SetTradeRecoveryBudget(3, 0, 0)
	var critical, fatal bool
	book.SetOnCriticalTrade(func(error) { critical = true })
	book.SetOnFatalPersist(func(error) { fatal = true })
	accepted := tradeEvent("independent", "order-b", "robot-1:"+b.ID+":BUY", 100, 1, v1.Side_SIDE_BUY)
	src.trades = []*events.TradeEvent{
		tradeEvent("refused", "order-a", "robot-1:"+a.ID+":BUY", 100, 1, v1.Side_SIDE_BUY),
		accepted, accepted,
		tradeEvent("external", "external-order", "", 100, 1, v1.Side_SIDE_BUY),
	}
	require.ErrorIs(t, book.ReconcileFromTrades(context.Background(), "account-1"), types.ErrLegacyIdentityUnresolved)
	require.Equal(t, 1, writer.refusedCalls, "детерминированный refusal без retry")
	require.Nil(t, writer.byID("refused"))
	require.NotNil(t, writer.byID("independent"))
	require.Nil(t, writer.byID("external"))
	require.Equal(t, 1, rec.replayed, "только новое независимое исполнение")
	require.Equal(t, 1, rec.failed)
	require.Zero(t, rec.finished)
	require.False(t, critical)
	require.False(t, fatal)
}

type refusingRecoveryTrades struct {
	*fakeTrades
	refusedPosition string
	refusedCalls    int
}

func (s *refusingRecoveryTrades) InsertOutcome(ctx context.Context, trade *store.FinamTrade) (store.TradeInsertOutcome, error) {
	if trade.PositionID == s.refusedPosition {
		s.refusedCalls++
		return 0, &types.LegacyIdentityError{Reason: "неразрешённая история тестовой позиции"}
	}
	return s.fakeTrades.InsertOutcome(ctx, trade)
}
