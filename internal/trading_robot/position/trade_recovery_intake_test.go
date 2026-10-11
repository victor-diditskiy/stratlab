// trade_recovery_intake_test.go — юнит-тесты врезки durable raw intake в catch-up-проход (t-53,
// phase-2 task-2.1/2.2): intake факта ДО apply (CON-002), per-fact error isolation для нового raw
// ledger без изменения семантики завершения T-34 apply (REQ-006/CON-006), неатрибутированный факт
// durable-сохранён, но book не меняет (CON-003, AC-EDGE-004), исход pass'а в реестре (REQ-019).
package position

import (
	"context"
	"errors"
	"sync"
	"testing"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
)

// t53FakeIntakeGateway — фейк rawIntakeGateway: фиксирует открытые pass'ы (source_kind), intake
// факты, инжектируемые per-fact сбои и общий журнал порядка intake/apply.
type t53FakeIntakeGateway struct {
	mu       sync.Mutex
	kind     store.RawSourceKind
	scopes   []*t53FakeIntakeScope
	failFor  map[string]error // fault injection по trade id (AC-ERR-001)
	order    []string         // журнал "intake:<id>" / "apply:<id>" / "pass:<outcome>"
	finished []store.RawPassOutcome
}

func (g *t53FakeIntakeGateway) OpenPass(_ context.Context, _ string, kind store.RawSourceKind) raw_intake.IntakeScope {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.kind = kind
	s := &t53FakeIntakeScope{gw: g}
	g.scopes = append(g.scopes, s)
	return s
}

func (g *t53FakeIntakeGateway) log(step string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.order = append(g.order, step)
}

func (g *t53FakeIntakeGateway) logSnapshot() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.order...)
}

func (g *t53FakeIntakeGateway) finishedSnapshot() []store.RawPassOutcome {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]store.RawPassOutcome(nil), g.finished...)
}

// t53FakeIntakeScope — фейк raw_intake.IntakeScope одного pass'а.
type t53FakeIntakeScope struct {
	gw    *t53FakeIntakeGateway
	taken []string
}

func (s *t53FakeIntakeScope) Intake(_ context.Context, _ string, ev *events.TradeEvent) error {
	s.gw.log("intake:" + ev.TradeID)
	s.gw.mu.Lock()
	s.taken = append(s.taken, ev.TradeID)
	fail := s.gw.failFor[ev.TradeID]
	s.gw.mu.Unlock()
	return fail
}

func (s *t53FakeIntakeScope) Finish(_ context.Context, outcome store.RawPassOutcome) {
	s.gw.mu.Lock()
	s.gw.finished = append(s.gw.finished, outcome)
	s.gw.mu.Unlock()
}

// t53SequencingTrades — обёртка fakeTrades с журналом порядка применений (T-34 apply остаётся
// прежним: вставка в finam_trades только доказанной атрибуции).
type t53SequencingTrades struct {
	*fakeTrades
	gw *t53FakeIntakeGateway
}

func (s *t53SequencingTrades) InsertOutcome(ctx context.Context, t *store.FinamTrade) (store.TradeInsertOutcome, error) {
	s.gw.log("apply:" + t.TradeID)
	return s.fakeTrades.InsertOutcome(ctx, t)
}

// TestT53CatchUpRawIntake_IntakesBeforeApply_PerFactIsolation — REQ-001/006 (catch-up-ветка):
// каждый факт проходит durable intake ДО apply; отказ intake одного факта (fault injection) НЕ
// прерывает intake следующих фактов; отказавший факт не применяется, итог прохода — failed.
func TestT53CatchUpRawIntake_IntakesBeforeApply_PerFactIsolation(t *testing.T) {
	src := newFakeTradeSource()
	book, rec := recoveryBook(t, src)
	p := seedClosedPosition(t, book.positions.(*fakePositions), book.localOrders.(*fakeLocalOrders), 5, 5)

	gw := &t53FakeIntakeGateway{failFor: map[string]error{"tr-1": errors.New("raw ledger unavailable")}}
	book.SetRawIntake(gw)
	trades := &t53SequencingTrades{fakeTrades: newFakeTrades(), gw: gw}
	book.trades = trades

	src.trades = []*events.TradeEvent{
		tradeEvent("tr-1", "o-open", "robot-1:"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY),
		tradeEvent("tr-2", "o-close", "robot-1:"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL),
	}

	require.Error(t, book.reconcileFromTrades(context.Background(), "account-1", src, rec, false))

	// Порядок: intake каждого факта ДО его apply; отказ intake tr-1 не прервал обработку tr-2.
	require.Equal(t, []string{"intake:tr-1", "intake:tr-2", "apply:tr-2"}, gw.logSnapshot(),
		"durable intake до атрибуции/apply (CON-002); per-fact error isolation (REQ-006)")

	// Существующая семантика T-34 apply не изменена: применён только durable-сохранённый факт.
	require.Nil(t, trades.byID("tr-1"), "отказ durable intake запрещает apply")
	require.NotNil(t, trades.byID("tr-2"))

	// Provenance pass'а — catch-up; per-fact отказ intake сохраняет failed outcome (REQ-019).
	require.Equal(t, store.RawSourceKindCatchUp, gw.kind)
	require.Equal(t, []store.RawPassOutcome{store.RawPassFailed}, gw.finishedSnapshot())
	require.Zero(t, rec.finished, "ошибка intake не подтверждает complete")
}

// TestT53CatchUpRawIntake_UnattributedFactStoredWithoutBookEffect — AC-HAPPY-001/AC-EDGE-004
// (catch-up-срез): неатрибутируемый факт durable-intaken (intake до apply), но book не меняется:
// строка finam_trades не создаётся, итог прохода остаётся неполным (T-50 predicate сохранён,
// CON-003/CON-006), исход pass'а — failed (refusal).
func TestT53CatchUpRawIntake_UnattributedFactStoredWithoutBookEffect(t *testing.T) {
	src := newFakeTradeSource()
	book, rec := recoveryBook(t, src)

	gw := &t53FakeIntakeGateway{}
	book.SetRawIntake(gw)
	trades := &t53SequencingTrades{fakeTrades: newFakeTrades(), gw: gw}
	book.trades = trades

	src.trades = []*events.TradeEvent{
		tradeEvent("tr-unattr", "unknown-order", "", 100, 1, v1.Side_SIDE_BUY),
	}

	err := book.reconcileFromTrades(context.Background(), "account-1", src, rec, false)
	require.Error(t, err, "неатрибутированный факт не завершает catch-up успехом (AC-EDGE-004, T-50)")

	// Durable intake выполнен ДО apply-классификации: факт сохранён в raw ledger.
	require.Equal(t, []string{"intake:tr-unattr"}, gw.logSnapshot(),
		"raw intake гарантирует durable сохранение даже без атрибуции (REQ-001)")

	// Robot-эффектов нет (CON-003): строка трейда не создана; raw факт не доказывает fill coverage.
	require.Nil(t, trades.byID("tr-unattr"), "raw intake не создаёт robot fact (CON-003)")
	require.Equal(t, 0, rec.replayed, "raw факт не считается применённым fill (AC-EDGE-004)")

	// Проход завершился refusal'ом → pass failed (REQ-019); прежний incomplete-итог T-50 сохранён.
	require.Equal(t, []store.RawPassOutcome{store.RawPassFailed}, gw.finishedSnapshot())
	require.Equal(t, 1, rec.failed)
	require.Zero(t, rec.finished)
}

// TestT53CatchUpRawIntake_ReadFailureFinishesPassFailed — AC-EDGE-008 (unit-срез реестра): pass
// открыт ДО GetTrades, неудачный read — наблюдаемый failed-проход в реестре (не silent success).
func TestT53CatchUpRawIntake_ReadFailureFinishesPassFailed(t *testing.T) {
	src := newFakeTradeSource()
	book, rec := recoveryBook(t, src)

	gw := &t53FakeIntakeGateway{}
	book.SetRawIntake(gw)
	src.failGet = errors.New("broker down")

	err := book.reconcileFromTrades(context.Background(), "account-1", src, rec, false)
	require.Error(t, err)
	require.Empty(t, gw.logSnapshot(), "без фактов нет и intake-вызовов")
	require.Equal(t, []store.RawPassOutcome{store.RawPassFailed}, gw.finishedSnapshot(),
		"неудачный проход зафиксирован в durable реестре (REQ-019)")
}

// TestT53CatchUpWithoutIntakeKeepsLegacySemantics — без провязки intake (DI — task-4.2) catch-up
// живёт по прежней семантике T-34: без pass'ов, без intake-вызовов, без паник (CON-003/CON-006).
func TestT53CatchUpWithoutIntakeKeepsLegacySemantics(t *testing.T) {
	src := newFakeTradeSource()
	book, rec := recoveryBook(t, src)
	p := seedClosedPosition(t, book.positions.(*fakePositions), book.localOrders.(*fakeLocalOrders), 5, 5)
	src.trades = []*events.TradeEvent{
		tradeEvent("tr-1", "o-open", "robot-1:"+p.ID+":BUY", 100, 5, v1.Side_SIDE_BUY),
	}

	require.NoError(t, book.reconcileFromTrades(context.Background(), "account-1", src, rec, false))
	require.NotNil(t, book.trades.(*fakeTrades).byID("tr-1"), "apply-путь работает как прежде")
	require.Equal(t, 1, rec.finished)
}

func TestT53CatchUpPartialBatchPreservesValidFacts(t *testing.T) {
	t.Parallel()
	for _, retry := range []bool{false, true} {
		name := "catchup"
		if retry {
			name = "legacy_retry"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			src := newFakeTradeSource()
			book, rec := recoveryBook(t, src)
			valid := tradeEvent("valid", "unknown-order", "", 100, 1, v1.Side_SIDE_BUY)
			src.failGet = &events.PartialTradeBatchError{Trades: []*events.TradeEvent{valid}, Cause: errors.New("foreign account rejected")}
			gw := &t53FakeIntakeGateway{}
			book.SetRawIntake(gw)
			require.Error(t, book.reconcileFromTrades(context.Background(), "account-1", src, rec, retry))
			require.Equal(t, []string{"intake:valid"}, gw.logSnapshot())
			require.Equal(t, []store.RawPassOutcome{store.RawPassFailed}, gw.finishedSnapshot())
			require.Zero(t, rec.finished)
			require.Nil(t, book.trades.(*fakeTrades).byID("valid"))
		})
	}
}
