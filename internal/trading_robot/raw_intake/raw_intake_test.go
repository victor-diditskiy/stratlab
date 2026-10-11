// raw_intake_test.go — юнит-тесты durable raw intake и generation/provenance coordinator (t-53,
// phase-2 task-2.1/2.2) на фейках store, без БД:
//   - intake сохраняет факт до атрибуции с provenance (AC-HAPPY-001, REQ-001/017);
//   - совместимый повтор — идемпотентный no-op, различие generation ≠ conflict (AC-EDGE-007);
//   - content conflict — диагностируемый исход без паники, проход продолжается (AC-EDGE-002);
//   - per-fact error isolation: сбой store одного факта не мешает следующим (AC-ERR-001, REQ-006);
//   - coordinator: start/finish pass в durable реестре, отказ записи — деградация (REQ-019, CON-011);
//   - legacy pass без generation (REQ-020), ротация live-сессий (CON-011).
package raw_intake

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// fakeRawTradeStore — фейк RawTradeStore: эмулирует арбитраж IDENTITY-REQ-009 (совместимый повтор /
// content conflict) и fault injection по broker trade id (AC-ERR-001).
type fakeRawTradeStore struct {
	mu      sync.Mutex
	facts   map[string]*store.RawTrade // key: accountID + "/" + brokerTradeID
	failFor map[string]error           // инжектированный сбой вставки по trade id
	calls   int
}

func newFakeRawTradeStore() *fakeRawTradeStore {
	return &fakeRawTradeStore{facts: map[string]*store.RawTrade{}, failFor: map[string]error{}}
}

func (f *fakeRawTradeStore) InsertRawTrade(_ context.Context, accountID string, t *store.RawTrade) (store.RawTradeInsertOutcome, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if err := f.failFor[t.BrokerTradeID]; err != nil {
		return 0, err
	}
	key := accountID + "/" + t.BrokerTradeID
	if stored, ok := f.facts[key]; ok {
		if stored.Symbol == t.Symbol && stored.Side == t.Side && stored.Quantity.Equal(t.Quantity) && stored.Price.Equal(t.Price) {
			return store.RawTradeCompatibleReplay, nil
		}
		return 0, &types.ContentConflictError{Entity: "raw trade", Mismatches: []types.ContentConflictDetail{{
			Field: "price", StoredValue: stored.Price.String(), IncomingValue: t.Price.String(),
		}}}
	}
	c := *t
	f.facts[key] = &c
	return store.RawTradeInserted, nil
}

func (f *fakeRawTradeStore) stored(accountID, tradeID string) *store.RawTrade {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.facts[accountID+"/"+tradeID]
	if !ok {
		return nil
	}
	c := *t
	return &c
}

// fakeSourcePassStore — фейк SourcePassStore с fault injection записи реестра (CON-011).
type fakeSourcePassStore struct {
	mu        sync.Mutex
	passes    []*store.RawSourcePass
	insertErr error
	finishErr error
	finished  map[int64]store.RawPassOutcome
}

func (f *fakeSourcePassStore) InsertSourcePass(_ context.Context, pass *store.RawSourcePass) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.insertErr != nil {
		return f.insertErr
	}
	pass.ID = int64(len(f.passes) + 1)
	f.passes = append(f.passes, pass)
	return nil
}

func (f *fakeSourcePassStore) FinishSourcePass(_ context.Context, _ string, passID int64, outcome store.RawPassOutcome, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.finishErr != nil {
		return f.finishErr
	}
	if f.finished == nil {
		f.finished = map[int64]store.RawPassOutcome{}
	}
	f.finished[passID] = outcome
	return nil
}

func (f *fakeSourcePassStore) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.passes)
}

func (f *fakeSourcePassStore) last() *store.RawSourcePass {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.passes) == 0 {
		return nil
	}
	return f.passes[len(f.passes)-1]
}

func (f *fakeSourcePassStore) outcomeOf(passID int64) (store.RawPassOutcome, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.finished[passID]
	return o, ok
}

// intakeEvent строит событие сделки счёта (как real_trade_streaming.convertTrade).
func intakeEvent(accountID, tradeID string, price float64) *events.TradeEvent {
	return &events.TradeEvent{
		AccountID: accountID, TradeID: tradeID, OrderID: "order-1",
		Comment: "robot-1:pos-1:BUY", Symbol: "SBER@TQBR", Side: v1.Side_SIDE_BUY,
		Price: price, Size: decimal.NewFromInt(2), TransactAt: time.Date(2026, 10, 10, 12, 0, 0, 0, time.UTC),
	}
}

// TestIntake_StoresFactWithProvenanceBeforeAttribution — AC-HAPPY-001 (unit-срез): intake сохраняет
// account-level факт до атрибуции: identity, instrument, side, точные quantity/price, broker time,
// unresolved статус, payload v1 и provenance (source_kind + generation).
func TestIntake_StoresFactWithProvenanceBeforeAttribution(t *testing.T) {
	st := newFakeRawTradeStore()
	svc := NewService(st, zap.NewNop())
	gen := "gen-live-1"
	ev := intakeEvent("acc-1", "tr-1", 100)

	outcome, err := svc.Intake(context.Background(), "acc-1", ev, store.RawSourceKindLive, &gen)
	require.NoError(t, err)
	require.Equal(t, IntakeStored, outcome)

	fact := st.stored("acc-1", "tr-1")
	require.NotNil(t, fact, "факт durable-сохранён до атрибуции")
	require.Equal(t, "acc-1", fact.AccountID)
	require.Equal(t, "tr-1", fact.BrokerTradeID)
	require.NotNil(t, fact.BrokerOrderID)
	require.Equal(t, "order-1", *fact.BrokerOrderID)
	require.Equal(t, "SBER@TQBR", fact.Symbol)
	require.Equal(t, "BUY", fact.Side)
	require.True(t, fact.Quantity.Equal(decimal.NewFromInt(2)), "точный decimal quantity")
	require.True(t, fact.Price.Equal(decimal.NewFromFloat(100)), "точный decimal price")
	require.Equal(t, ev.TransactAt.UTC(), fact.BrokerTransactionAt.UTC())
	require.Equal(t, store.RawAttributionUnresolved, fact.AttributionStatus, "новый факт — unresolved (REQ-004)")
	require.Equal(t, store.RawSourceKindLive, fact.SourceKind)
	require.NotNil(t, fact.GenerationID)
	require.Equal(t, "gen-live-1", *fact.GenerationID)
	require.Equal(t, PayloadVersion, fact.PayloadVersion)
	require.True(t, json.Valid(fact.NormalizedPayload))

	var payload map[string]interface{}
	require.NoError(t, json.Unmarshal(fact.NormalizedPayload, &payload))
	require.Equal(t, "tr-1", payload["trade_id"])
	require.Equal(t, "2", payload["size"], "размер — decimal-строка")
	require.Equal(t, "2026-10-10T12:00:00Z", payload["transact_at"])
}

// TestIntake_CompatibleRepeatAcrossGenerationsIsIdempotentNoOp — AC-EDGE-007 (unit-срез): один trade
// через live, затем через catch-up в НОВОМ generation — совместимый повтор не создаёт новый broker
// fact (store возвращает существующий), различие source_kind/generation ≠ conflict.
func TestIntake_CompatibleRepeatAcrossGenerationsIsIdempotentNoOp(t *testing.T) {
	st := newFakeRawTradeStore()
	svc := NewService(st, zap.NewNop())
	ctx := context.Background()

	genLive, genCatchUp := "gen-live-1", "gen-catch-up-1"
	outcome, err := svc.Intake(ctx, "acc-1", intakeEvent("acc-1", "tr-1", 100), store.RawSourceKindLive, &genLive)
	require.NoError(t, err)
	require.Equal(t, IntakeStored, outcome)

	outcome, err = svc.Intake(ctx, "acc-1", intakeEvent("acc-1", "tr-1", 100), store.RawSourceKindCatchUp, &genCatchUp)
	require.NoError(t, err)
	require.Equal(t, IntakeReplay, outcome, "повтор в новом generation — идемпотентный no-op, не конфликт")

	st.mu.Lock()
	facts := len(st.facts)
	st.mu.Unlock()
	require.Equal(t, 1, facts, "повтор не создаёт новый broker fact (REQ-018)")

	// Первый факт не изменяется: provenance первой попытки сохранён (аддитивная фиксация, REQ-017).
	fact := st.stored("acc-1", "tr-1")
	require.Equal(t, store.RawSourceKindLive, fact.SourceKind)
	require.NotNil(t, fact.GenerationID)
	require.Equal(t, "gen-live-1", *fact.GenerationID)
}

// TestIntake_ContentConflictIsDiagnosticOutcomeNotPanic — AC-EDGE-002 (unit-срез): несовместимое
// содержимое — диагностируемый typed conflict-исход; первый факт не изменяется; следующие
// независимые facts продолжают сохраняться.
func TestIntake_ContentConflictIsDiagnosticOutcomeNotPanic(t *testing.T) {
	st := newFakeRawTradeStore()
	svc := NewService(st, zap.NewNop())
	ctx := context.Background()

	gen := "gen-1"
	outcome, err := svc.Intake(ctx, "acc-1", intakeEvent("acc-1", "tr-1", 100), store.RawSourceKindLive, &gen)
	require.NoError(t, err)
	require.Equal(t, IntakeStored, outcome)

	outcome, err = svc.Intake(ctx, "acc-1", intakeEvent("acc-1", "tr-1", 101), store.RawSourceKindLive, &gen)
	require.Equal(t, IntakeConflict, outcome, "конфликт — диагностируемый исход")
	require.Error(t, err)
	var contentConflict *types.ContentConflictError
	require.ErrorAs(t, err, &contentConflict, "typed ContentConflictError, не паника")
	require.NotEmpty(t, contentConflict.Mismatches)

	// Проход продолжается: независимый факт получает отдельную попытку (REQ-006).
	outcome, err = svc.Intake(ctx, "acc-1", intakeEvent("acc-1", "tr-2", 100), store.RawSourceKindLive, &gen)
	require.NoError(t, err)
	require.Equal(t, IntakeStored, outcome)

	// Конфликтный факт не переписан.
	require.True(t, st.stored("acc-1", "tr-1").Price.Equal(decimal.NewFromFloat(100)))
}

// TestIntake_StoreErrorDoesNotStopFollowingFacts — AC-ERR-001 (unit-срез per-fact error isolation):
// сбой store на одном факте возвращается вызывающему (проход решает изоляцию), следующие
// независимые facts продолжают обрабатываться.
func TestIntake_StoreErrorDoesNotStopFollowingFacts(t *testing.T) {
	st := newFakeRawTradeStore()
	st.failFor["tr-1"] = errors.New("raw ledger down")
	svc := NewService(st, zap.NewNop())
	ctx := context.Background()
	gen := "gen-1"

	_, err := svc.Intake(ctx, "acc-1", intakeEvent("acc-1", "tr-1", 100), store.RawSourceKindCatchUp, &gen)
	require.Error(t, err, "отказ intake одного факта наблюдаем")

	outcome, err := svc.Intake(ctx, "acc-1", intakeEvent("acc-1", "tr-2", 100), store.RawSourceKindCatchUp, &gen)
	require.NoError(t, err)
	require.Equal(t, IntakeStored, outcome, "следующий независимый факт обрабатывается")
}

// TestIntake_RejectsInvalidEvents — nil-событие, чужой account и пустой broker trade id отклоняются
// до store (REQ-001: стабильный broker trade ID обязателен).
func TestIntake_RejectsInvalidEvents(t *testing.T) {
	st := newFakeRawTradeStore()
	svc := NewService(st, zap.NewNop())
	ctx := context.Background()
	gen := "gen-1"

	_, err := svc.Intake(ctx, "acc-1", nil, store.RawSourceKindLive, &gen)
	require.Error(t, err)

	_, err = svc.Intake(ctx, "acc-1", intakeEvent("acc-1", "", 100), store.RawSourceKindLive, &gen)
	require.Error(t, err, "пустой broker trade id отклоняется")

	ev := intakeEvent("acc-other", "tr-1", 100)
	_, err = svc.Intake(ctx, "acc-1", ev, store.RawSourceKindLive, &gen)
	require.Error(t, err, "чужой account отклоняется (account scope)")

	require.Zero(t, st.calls, "невалидные события не доходят до store")
}

// TestCoordinator_BeginFinishPassRecordsOutcome — REQ-019: coordinator выпускает generation и
// фиксирует pass в durable реестре (running → completed); повторный Finish — идемпотентный no-op.
func TestCoordinator_BeginFinishPassRecordsOutcome(t *testing.T) {
	ps := &fakeSourcePassStore{}
	c := NewCoordinator(ps, zap.NewNop())
	ctx := context.Background()

	pass := c.BeginPass(ctx, "acc-1", store.RawSourceKindCatchUp)
	require.NotNil(t, pass)
	require.Equal(t, 1, ps.count(), "pass записан в durable реестр outcome=running")
	rec := ps.last()
	require.Equal(t, store.RawPassRunning, rec.Outcome)
	require.Nil(t, rec.FinishedAt)
	require.Equal(t, store.RawSourceKindCatchUp, rec.SourceKind)
	require.NotNil(t, rec.GenerationID)
	require.NotEmpty(t, *rec.GenerationID, "coordinator выпускает новый generation_id")
	require.Equal(t, *rec.GenerationID, *pass.GenerationID())

	pass.Finish(ctx, store.RawPassCompleted)
	got, ok := ps.outcomeOf(pass.registryID)
	require.True(t, ok)
	require.Equal(t, store.RawPassCompleted, got)

	// Идемпотентность: повторный finish (в т.ч. другим исходом) — no-op.
	pass.Finish(ctx, store.RawPassFailed)
	got, _ = ps.outcomeOf(pass.registryID)
	require.Equal(t, store.RawPassCompleted, got, "сохранённый исход не заменяется")
}

// TestCoordinator_RegistryWriteFailureIsDegradation — CON-011: отказ записи реестра —
// диагностическая деградация: pass продолжается (GenerationID выдан), Finish не паникует,
// последующие проходы работают.
func TestCoordinator_RegistryWriteFailureIsDegradation(t *testing.T) {
	ps := &fakeSourcePassStore{insertErr: errors.New("registry down")}
	c := NewCoordinator(ps, zap.NewNop())
	ctx := context.Background()

	pass := c.BeginPass(ctx, "acc-1", store.RawSourceKindLive)
	require.NotNil(t, pass)
	require.Zero(t, ps.count(), "запись в реестр не удалась")
	require.NotNil(t, pass.GenerationID(), "generation выдан несмотря на деградацию")
	require.Zero(t, pass.registryID)

	require.NotPanics(t, func() { pass.Finish(ctx, store.RawPassCompleted) })

	// Проход продолжается: следующий проход с восстановленным реестром работает штатно.
	ps.insertErr = nil
	next := c.BeginPass(ctx, "acc-1", store.RawSourceKindLive)
	require.Equal(t, 1, ps.count())
	next.Finish(ctx, store.RawPassCompleted)
	got, ok := ps.outcomeOf(next.registryID)
	require.True(t, ok)
	require.Equal(t, store.RawPassCompleted, got)
}

// TestCoordinator_LegacyPassKeepsMissingProvenance — REQ-020: legacy pass без generation создаётся
// только явно; coordinator не выдумывает идентификатор.
func TestCoordinator_LegacyPassKeepsMissingProvenance(t *testing.T) {
	ps := &fakeSourcePassStore{}
	c := NewCoordinator(ps, zap.NewNop())

	pass := c.BeginLegacyPass(context.Background(), "acc-1", store.RawSourceKindReplay)
	require.NotNil(t, pass)
	require.Nil(t, pass.GenerationID(), "generation остаётся отсутствующим provenance")
	rec := ps.last()
	require.NotNil(t, rec)
	require.Nil(t, rec.GenerationID, "в реестре NULL generation")
}

// TestLivePassKeeper_RotatesPassPerLiveSession — CON-011: каждая live-сессия (реконнект) — новый
// pass с новым generation_id; прежний незавершённый pass завершается failed; overlapping generations
// наблюдаемы в реестре (AC-EDGE-007).
func TestLivePassKeeper_RotatesPassPerLiveSession(t *testing.T) {
	ps := &fakeSourcePassStore{}
	k := NewLivePassKeeper(NewCoordinator(ps, zap.NewNop()))
	ctx := context.Background()

	p1 := k.BeginLivePass(ctx, "acc-1")
	p2 := k.BeginLivePass(ctx, "acc-1") // реконнект live-сессии → ротация
	require.NotEqual(t, *p1.GenerationID(), *p2.GenerationID(), "новая сессия — новый generation")
	got, ok := ps.outcomeOf(p1.registryID)
	require.True(t, ok)
	require.Equal(t, store.RawPassFailed, got, "стрим потерян — прежний pass failed")

	require.Equal(t, p2, k.CurrentOrBegin(ctx, "acc-1"), "текущий pass не меняется без новой сессии")
	k.FinishCurrent("acc-1", store.RawPassCompleted)
	got, ok = ps.outcomeOf(p2.registryID)
	require.True(t, ok)
	require.Equal(t, store.RawPassCompleted, got, "штатная остановка — completed")
}

// TestGateway_IntakeLiveUsesCurrentPassAndRotatesOnSessionStart — live-срез шлюза: intake фактов
// одной live-сессии несёт один generation; OnLiveSessionStart (реконнект) ротирует pass.
func TestGateway_IntakeLiveUsesCurrentPassAndRotatesOnSessionStart(t *testing.T) {
	st := newFakeRawTradeStore()
	ps := &fakeSourcePassStore{}
	gw := NewGateway(NewService(st, zap.NewNop()), NewCoordinator(ps, zap.NewNop()))
	ctx := context.Background()

	require.NoError(t, gw.IntakeLive(ctx, gw.CaptureLiveTrade(ctx, "acc-1", intakeEvent("acc-1", "tr-1", 100))))
	require.NoError(t, gw.IntakeLive(ctx, gw.CaptureLiveTrade(ctx, "acc-1", intakeEvent("acc-1", "tr-2", 101))))
	f1 := st.stored("acc-1", "tr-1")
	f2 := st.stored("acc-1", "tr-2")
	require.Equal(t, store.RawSourceKindLive, f1.SourceKind)
	require.Equal(t, *f1.GenerationID, *f2.GenerationID, "одна live-сессия — один generation")

	firstGeneration := *f1.GenerationID
	gw.OnLiveSessionStart(ctx, "acc-1") // реконнект: ротация pass'а
	require.NoError(t, gw.IntakeLive(ctx, gw.CaptureLiveTrade(ctx, "acc-1", intakeEvent("acc-1", "tr-3", 102))))
	f3 := st.stored("acc-1", "tr-3")
	require.NotEqual(t, firstGeneration, *f3.GenerationID, "новая live-сессия — новый generation (CON-011)")
}

// TestGateway_OpenPassCatchUpProvenanceAndFinish — catch-up/replay-срез шлюза: intake с provenance
// pass'а (source_kind + generation) и финализация в durable реестре.
func TestGateway_OpenPassCatchUpProvenanceAndFinish(t *testing.T) {
	st := newFakeRawTradeStore()
	ps := &fakeSourcePassStore{}
	gw := NewGateway(NewService(st, zap.NewNop()), NewCoordinator(ps, zap.NewNop()))
	ctx := context.Background()

	scope := gw.OpenPass(ctx, "acc-1", store.RawSourceKindCatchUp)
	require.NoError(t, scope.Intake(ctx, "acc-1", intakeEvent("acc-1", "tr-1", 100)))
	fact := st.stored("acc-1", "tr-1")
	require.Equal(t, store.RawSourceKindCatchUp, fact.SourceKind)
	require.NotNil(t, fact.GenerationID)
	require.NotEmpty(t, *fact.GenerationID)

	scope.Finish(ctx, store.RawPassCompleted)
	pass := ps.last()
	require.NotNil(t, pass)
	got, ok := ps.outcomeOf(pass.ID)
	require.True(t, ok)
	require.Equal(t, store.RawPassCompleted, got)
}

// TestGateway_OpenLegacyPassStoresNullGeneration — AC-EDGE-008 (legacy policy): факты явно заданного
// legacy pass хранятся с NULL generation (coordinator не выдумывает идентификатор).
func TestGateway_OpenLegacyPassStoresNullGeneration(t *testing.T) {
	st := newFakeRawTradeStore()
	ps := &fakeSourcePassStore{}
	gw := NewGateway(NewService(st, zap.NewNop()), NewCoordinator(ps, zap.NewNop()))

	scope := gw.OpenLegacyPass(context.Background(), "acc-1", store.RawSourceKindReplay)
	require.NoError(t, scope.Intake(context.Background(), "acc-1", intakeEvent("acc-1", "tr-legacy", 100)))
	fact := st.stored("acc-1", "tr-legacy")
	require.NotNil(t, fact)
	require.Nil(t, fact.GenerationID, "NULL generation — отсутствующий provenance (REQ-020)")
	require.Equal(t, store.RawSourceKindReplay, fact.SourceKind)
}

func TestGatewayLegacyLiveKeepsMissingGeneration(t *testing.T) {
	t.Parallel()
	st := newFakeRawTradeStore()
	ps := &fakeSourcePassStore{}
	gw := NewGateway(NewService(st, nil), NewCoordinator(ps, nil))
	require.NoError(t, gw.IntakeLive(context.Background(), intakeEvent("A", "legacy", 1)))
	require.Nil(t, st.stored("A", "legacy").GenerationID)
}

func TestGatewayCapturedLivePassRejectsOtherAccount(t *testing.T) {
	t.Parallel()
	st := newFakeRawTradeStore()
	gateway := NewGateway(NewService(st, nil), NewCoordinator(&fakeSourcePassStore{}, nil))
	ctx := context.Background()
	event := gateway.CaptureLiveTrade(ctx, "A", intakeEvent("B", "foreign", 1))
	require.Error(t, gateway.IntakeLive(ctx, event))
	require.Nil(t, st.stored("B", "foreign"))
}
