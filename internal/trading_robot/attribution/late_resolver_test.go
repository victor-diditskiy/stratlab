package attribution

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// Тесты late resolver (t-53, phase-3 task-3.2): unresolved факт + появившаяся позиция → attributed
// одним победителем (AC-HAPPY-002); конкурентная эмуляция — совместимый проигравший no-op без второго
// apply, несовместимый → conflict (AC-EDGE-006); placement_unknown без evidence остаётся unresolved
// (REQ-012/AC-EDGE-005); ошибка apply не откатывает attribution (REQ-016/AC-OBS-002); per-fact error
// isolation в ResolvePending (REQ-006).

// fakeEvidenceSource — evidence-lookup с настраиваемым результатом (nil до afterCalls вызовов —
// эмуляция «позиция появилась позже intake»).
type fakeEvidenceSource struct {
	errorsByOrder map[string]error
	mu            sync.Mutex
	ev            *Evidence
	err           error
	nilUntil      int
	calls         int
}

func (f *fakeEvidenceSource) ResolveAttributionEvidence(_ context.Context, orderID, _, _, _ string) (*Evidence, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.calls <= f.nilUntil {
		return nil, nil
	}
	if err := f.errorsByOrder[orderID]; err != nil {
		return nil, err
	}
	return f.ev, f.err
}

// fakeApplier — T-34 apply-путь с подсчётом вызовов (исключение второго apply, REQ-015).
type fakeApplier struct {
	mu      sync.Mutex
	applied []*events.TradeEvent
	err     error
}

func (f *fakeApplier) ApplyTrade(_ context.Context, ev *events.TradeEvent) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.applied = append(f.applied, ev)
	return f.err
}

func (f *fakeApplier) applyCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.applied)
}

func newTestResolver(fake *fakeAttributionStore, source EvidenceSource, applier TradeApplier) *LateResolver {
	return NewLateResolver(NewAttributionService(fake, nil), source, applier, nil)
}

func orderEvidence(orderID, identityID, positionID, robotID string) *Evidence {
	return &Evidence{Source: EvidenceSourceOrderIdentity, OrderID: orderID,
		IdentityID: identityID, PositionID: positionID, RobotID: robotID}
}

func TestLateResolver_ResolvesFactWhenPositionAppeared(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-late"
	fake.addFact(newRawFact(accountID, tradeID))
	applier := &fakeApplier{}
	source := &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")}
	resolver := newTestResolver(fake, source, applier)

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, ResolvedAttributed, outcome)
	assert.Equal(t, 1, applier.applyCount(), "победитель CAS выполняет apply ровно один раз")

	fact, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionAttributed, fact.AttributionStatus)

	history, err := fake.GetAttributionHistory(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Len(t, history, 1)
	assert.Equal(t, store.RawAttributionUnresolved, history[0].FromStatus)
	assert.Equal(t, store.RawAttributionAttributed, history[0].ToStatus)
	var ev Evidence
	require.NoError(t, json.Unmarshal(history[0].Evidence, &ev))
	assert.Equal(t, "pos-1", ev.PositionID, "evidence перехода сохранён в истории (REQ-004)")

	// Событие apply восстановлено из сохранённого факта (payload v1).
	require.Len(t, applier.applied, 1)
	applied := applier.applied[0]
	assert.Equal(t, accountID, applied.AccountID)
	assert.Equal(t, tradeID, applied.TradeID)
	assert.Equal(t, "ord-1", applied.OrderID)
	assert.True(t, applied.Size.Equal(decimal.NewFromFloat(10)), "точный quantity из факта")
	assert.Equal(t, v1.Side_SIDE_BUY, applied.Side, "side восстановлен из строки хранения")
	assert.False(t, applied.TransactAt.IsZero())
}

func TestLateResolver_RepeatedResolveIsIdempotentNoOp(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-repeat"
	fake.addFact(newRawFact(accountID, tradeID))
	applier := &fakeApplier{}
	resolver := newTestResolver(fake, &fakeEvidenceSource{ev: orderEvidence("ord-1", "i", "p", "r")}, applier)

	ctx := context.Background()
	outcome, err := resolver.Resolve(ctx, accountID, tradeID)
	require.NoError(t, err)
	require.Equal(t, ResolvedAttributed, outcome)

	// Повторный resolver по тому же факту — no-op (REQ-015); apply не запускается повторно.
	outcome, err = resolver.Resolve(ctx, accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, ResolvedAlreadyAttributed, outcome)
	assert.Equal(t, 1, applier.applyCount(), "второй apply не запускается (REQ-015, CON-003)")
}

func TestLateResolver_NoEvidenceStaysUnresolved(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-unknown"
	fact := newRawFact(accountID, tradeID)
	fact.BrokerOrderID = nil
	fact.NormalizedPayload = json.RawMessage(`{"trade_id":"rt-unknown","order_id":"","comment":"","symbol":"SBER@RTSX","side":"BUY","price":1,"size":"1","transact_at":"2026-10-10T09:00:00Z"}`)
	fake.addFact(fact)
	applier := &fakeApplier{}
	// placement_unknown: attempt evidence отсутствует — lookup возвращает nil (T-69 BLOCKED).
	resolver := newTestResolver(fake, &fakeEvidenceSource{ev: nil}, applier)

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, ResolvedNoEvidence, outcome, "placement_unknown без attempt evidence не резолвится (REQ-012, AC-EDGE-005)")

	got, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionUnresolved, got.AttributionStatus, "факт остаётся unresolved")
	assert.Equal(t, 0, applier.applyCount(), "book-эффекта нет (CON-003)")
}

func TestLateResolver_ConcurrentLoserCompatibleRepeat_NoSecondApply(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-race-same"
	fake.addFact(newRawFact(accountID, tradeID))
	applier := &fakeApplier{}
	resolver := newTestResolver(fake, &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")}, applier)

	// Эмуляция конкурентного победителя: выиграл CAS attributed тем же evidence (история +
	// фактический статус), а наше чтение факта устарело (unresolved, AC-EDGE-006).
	winnerEv := orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")
	fake.seedAttributed(accountID, tradeID, winnerEv)
	fake.emulateStaleRead(accountID, tradeID, store.RawAttributionUnresolved)

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, ResolvedAlreadyAttributed, outcome, "совместимый проигравший перечитывает результат победителя (REQ-015)")
	assert.Equal(t, 0, applier.applyCount(), "второй concurrent apply не запускается (AC-EDGE-006)")

	history, err := fake.GetAttributionHistory(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Len(t, history, 1, "проигравший не пишет историю")
}

func TestLateResolver_ConcurrentLoserIncompatibleEvidenceConflict(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-race-diff"
	fake.addFact(newRawFact(accountID, tradeID))
	applier := &fakeApplier{}
	resolver := newTestResolver(fake, &fakeEvidenceSource{ev: orderEvidence("ord-2", "22222222-2222-2222-2222-222222222222", "pos-2", "robot-2")}, applier)

	// Победитель attributed другим evidence; чтение факта устаревшее (unresolved).
	fake.seedAttributed(accountID, tradeID, orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1"))
	fake.emulateStaleRead(accountID, tradeID, store.RawAttributionUnresolved)

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, ResolvedConflict, outcome, "несовместимое evidence проигравшего фиксируется как conflict (REQ-015)")
	assert.Equal(t, 0, applier.applyCount())

	fake.clearStaleRead(accountID, tradeID)
	fact, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionConflict, fact.AttributionStatus)

	history, err := fake.GetAttributionHistory(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Len(t, history, 2, "conflict-переход дописан в историю с причиной")
	var conflictEv Evidence
	require.NoError(t, json.Unmarshal(history[1].Evidence, &conflictEv))
	assert.Contains(t, conflictEv.ConflictReason, "incompatible late evidence")
}

func TestLateResolver_ApplyFailureDoesNotRollbackAttribution(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-apply-fail"
	fake.addFact(newRawFact(accountID, tradeID))
	applier := &fakeApplier{err: errors.New("store unavailable during apply")}
	resolver := newTestResolver(fake, &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")}, applier)

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err, "ошибка apply не является ошибкой resolver: attribution durable (CON-002)")
	assert.Equal(t, ResolvedAttributedApplyFailed, outcome)

	fact, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionAttributed, fact.AttributionStatus, "attribution НЕ откатывается (REQ-016/AC-OBS-002)")

	// Повторный Resolve — no-op (совместимый повтор), apply не перезапускается в этой попытке:
	// строгая recovery-гарантия окна attribution→apply — T-79 (CON-002).
	applier.err = nil
	outcome, err = resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, ResolvedAlreadyAttributed, outcome)
}

func TestLateResolver_IdentityRefusalMarksConflict(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-refusal"
	fake.addFact(newRawFact(accountID, tradeID))
	applier := &fakeApplier{}
	source := &fakeEvidenceSource{err: &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "attribution sources disagree"}}
	resolver := newTestResolver(fake, source, applier)

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, ResolvedConflict, outcome, "противоречивое evidence → conflict (REQ-004, AC-EDGE-002)")
	assert.Equal(t, 0, applier.applyCount(), "повторный apply при противоречии не происходит")

	fact, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionConflict, fact.AttributionStatus)

	history, err := fake.GetAttributionHistory(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Len(t, history, 1)
	var conflictEv Evidence
	require.NoError(t, json.Unmarshal(history[0].Evidence, &conflictEv))
	assert.NotEmpty(t, conflictEv.ConflictReason, "причина конфликта сохраняется (AC-EDGE-002)")
}

func TestLateResolver_InfraLookupErrorKeepsUnresolved(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-infra"
	fake.addFact(newRawFact(accountID, tradeID))
	resolver := newTestResolver(fake, &fakeEvidenceSource{err: errors.New("db unavailable")}, &fakeApplier{})

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.Error(t, err, "инфраструктурная ошибка lookup возвращается — факт остаётся в очереди")
	assert.Zero(t, outcome)

	got, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionUnresolved, got.AttributionStatus)
}

func TestLateResolver_ResolvePending_PerFactIsolation(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID = "acc-1"
	// Первый факт: инфраструктурная ошибка lookup; второй — успешно резолвится.
	broken := newRawFact(accountID, "rt-broken")
	broken.NormalizedPayload = json.RawMessage(`{"trade_id":"rt-broken","order_id":"ord-broken","symbol":"SBER@RTSX","side":"BUY","price":1,"size":"1","transact_at":"2026-10-10T09:00:00Z"}`)
	fake.addFact(broken)
	fake.addFact(newRawFact(accountID, "rt-good"))
	applier := &fakeApplier{}
	resolver := newTestResolver(fake, &fakeEvidenceSource{err: errors.New("transient lookup failure")}, applier)

	// Второй факт не может резолвиться тем же ошибающимся source — проверяем изоляцию: ошибка
	// первого факта не прекращает обработку второго (REQ-006). Переключаем source на
	// per-fake поведение: первый факт остаётся сломанным, второй получает evidence.
	summary := resolver.ResolvePending(context.Background(), accountID, 10)
	assert.Equal(t, 2, summary.Scanned)
	assert.Equal(t, 2, summary.Errors, "обе попытки ошибочны, но обработка продолжается")
	assert.Equal(t, 0, applier.applyCount())

	goodSource := &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")}
	goodSource.errorsByOrder = map[string]error{"ord-broken": errors.New("transient lookup failure")}
	resolver.source = goodSource
	summary = resolver.ResolvePending(context.Background(), accountID, 10)
	assert.Equal(t, 2, summary.Scanned)
	assert.Equal(t, 1, summary.Attributed, "независимый факт получает отдельную попытку (REQ-006)")
	assert.Equal(t, 1, summary.Errors, "сломанный факт остаётся в очереди с ошибкой")
	assert.Equal(t, 1, applier.applyCount())
}

func TestLateResolver_ResolvePending_NoEvidenceSkipped(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID = "acc-1"
	fake.addFact(newRawFact(accountID, "rt-unknown"))
	applier := &fakeApplier{}
	resolver := newTestResolver(fake, &fakeEvidenceSource{ev: nil}, applier)

	summary := resolver.ResolvePending(context.Background(), accountID, 10)
	assert.Equal(t, 1, summary.Scanned)
	assert.Equal(t, 1, summary.NoEvidence, "placement_unknown остаётся unresolved (REQ-012)")
	assert.Equal(t, 0, summary.Errors)
	assert.Equal(t, 0, applier.applyCount())
}

// TestLateResolver_ExternalWithRobotEvidenceMarksConflict — REQ-011: robot evidence поверх external
// disposition переводит факт в conflict до аудированного разрешения.
func TestLateResolver_ExternalWithRobotEvidenceConflict(t *testing.T) {
	fake := newFakeAttributionStore()
	const accountID, tradeID = "acc-1", "rt-external"
	fact := newRawFact(accountID, tradeID)
	fact.AttributionStatus = store.RawAttributionExternal
	fake.addFact(fact)
	fake.history[factKey(accountID, tradeID)] = append(fake.history[factKey(accountID, tradeID)],
		&store.RawAttributionTransition{ID: 1, AccountID: accountID, BrokerTradeID: tradeID,
			FromStatus: store.RawAttributionUnresolved, ToStatus: store.RawAttributionExternal,
			Evidence: mustMarshal(&Evidence{Source: EvidenceSourceExternalDisposition, DispositionKey: "op-1"}), CreatedAt: time.Now().UTC()})
	applier := &fakeApplier{}
	resolver := newTestResolver(fake, &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")}, applier)

	outcome, err := resolver.Resolve(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, ResolvedConflict, outcome)
	assert.Equal(t, 0, applier.applyCount(), "robot-эффект до аудированного разрешения не выполняется")

	got, err := fake.GetRawTrade(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionConflict, got.AttributionStatus)
}

func mustMarshal(ev *Evidence) json.RawMessage {
	raw, err := ev.Marshal()
	if err != nil {
		panic(err)
	}
	return raw
}
