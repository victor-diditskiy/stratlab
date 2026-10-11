package attribution

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// Фейки и юнит-тесты статус-машины attribution (t-53, phase-3 task-3.1). Правила переходов фейк
// берёт из store.ValidateRawAttributionTransition (единственный владелец правил) — CAS-семантика
// воспроизводит store: проигравший конкурент получает typed AttributionStatusConflictError и
// историю не пишет. Интеграционные тесты store (история/CAS/триггеры) — finam_raw_trade_attribution_test.go.

func factKey(accountID, brokerTradeID string) string { return accountID + "|" + brokerTradeID }

// fakeAttributionStore — in-memory реализация AttributionStore с CAS-семантикой store.
type fakeAttributionStore struct {
	mu      sync.Mutex
	facts   map[string]*store.RawTrade
	history map[string][]*store.RawAttributionTransition
	// readStatusOverride — эмуляция устаревшего чтения проигравшего CAS-конкурента (AC-EDGE-006):
	// GetRawTrade/GetRawTradesByAccount возвращают переопределённый статус, тогда как CAS
	// арбитражует по фактическому статусу факта (как в реальной гонке: чтение до победителя).
	readStatusOverride map[string]store.RawAttributionStatus
}

func newFakeAttributionStore() *fakeAttributionStore {
	return &fakeAttributionStore{
		facts:              map[string]*store.RawTrade{},
		history:            map[string][]*store.RawAttributionTransition{},
		readStatusOverride: map[string]store.RawAttributionStatus{},
	}
}

// emulateStaleRead включает для факта возврат устаревшего статуса из чтений (проигравший конкурент
// читает факт ДО победы конкурента, а CAS проигрывает по фактическому статусу).
func (f *fakeAttributionStore) emulateStaleRead(accountID, brokerTradeID string, stale store.RawAttributionStatus) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.readStatusOverride[factKey(accountID, brokerTradeID)] = stale
}

// clearStaleRead снимает эмуляцию устаревшего чтения (последующие чтения видят фактический статус).
func (f *fakeAttributionStore) clearStaleRead(accountID, brokerTradeID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.readStatusOverride, factKey(accountID, brokerTradeID))
}

func (f *fakeAttributionStore) viewStatus(fact *store.RawTrade) store.RawAttributionStatus {
	if stale, ok := f.readStatusOverride[factKey(fact.AccountID, fact.BrokerTradeID)]; ok {
		return stale
	}
	return fact.AttributionStatus
}

func (f *fakeAttributionStore) addFact(t *store.RawTrade) {
	f.mu.Lock()
	defer f.mu.Unlock()
	stored := *t
	f.facts[factKey(t.AccountID, t.BrokerTradeID)] = &stored
}

// seedAttributed фиксирует attributed-переход конкурента: фактический статус факта и история.
func (f *fakeAttributionStore) seedAttributed(accountID, brokerTradeID string, ev *Evidence) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := factKey(accountID, brokerTradeID)
	if fact, ok := f.facts[key]; ok {
		fact.AttributionStatus = store.RawAttributionAttributed
	}
	raw, _ := ev.Marshal()
	f.history[key] = append(f.history[key], &store.RawAttributionTransition{
		ID: int64(len(f.history[key]) + 1), AccountID: accountID, BrokerTradeID: brokerTradeID,
		FromStatus: store.RawAttributionUnresolved, ToStatus: store.RawAttributionAttributed,
		Evidence: raw, CreatedAt: time.Now().UTC(),
	})
}

func (f *fakeAttributionStore) GetRawTrade(_ context.Context, accountID, brokerTradeID string) (*store.RawTrade, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fact, ok := f.facts[factKey(accountID, brokerTradeID)]
	if !ok {
		return nil, errors.Wrapf(types.ErrNotFound, "raw trade %s", brokerTradeID)
	}
	stored := *fact
	stored.AttributionStatus = f.viewStatus(fact)
	return &stored, nil
}

func (f *fakeAttributionStore) GetRawTradesByAccount(_ context.Context, accountID string, filter store.RawTradeFilter) ([]*store.RawTrade, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*store.RawTrade
	for _, fact := range f.facts {
		if fact.AccountID != accountID {
			continue
		}
		status := f.viewStatus(fact)
		if filter.AttributionStatus != nil && status != *filter.AttributionStatus {
			continue
		}
		stored := *fact
		stored.AttributionStatus = status
		out = append(out, &stored)
	}
	return out, nil
}

func (f *fakeAttributionStore) GetAttributionHistory(_ context.Context, accountID, brokerTradeID string) ([]*store.RawAttributionTransition, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rows := f.history[factKey(accountID, brokerTradeID)]
	out := make([]*store.RawAttributionTransition, 0, len(rows))
	for _, tr := range rows {
		stored := *tr
		out = append(out, &stored)
	}
	return out, nil
}

func (f *fakeAttributionStore) mark(_ context.Context, accountID, brokerTradeID string, expected, next store.RawAttributionStatus, evidence json.RawMessage) (*store.RawTrade, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := factKey(accountID, brokerTradeID)
	fact, ok := f.facts[key]
	if !ok {
		return nil, errors.Wrapf(types.ErrNotFound, "raw trade %s", brokerTradeID)
	}
	// Правила переходов — единый владелец: store (task-3.1).
	if err := store.ValidateRawAttributionTransition(expected, next); err != nil {
		return nil, err
	}
	// CAS по ФАКТИЧЕСКОМУ статусу (не по readStatusOverride — как реальный UPDATE ... WHERE).
	if fact.AttributionStatus != expected {
		return nil, &store.AttributionStatusConflictError{
			AccountID: accountID, BrokerTradeID: brokerTradeID, Expected: expected, Current: fact.AttributionStatus,
		}
	}
	fact.AttributionStatus = next
	f.history[key] = append(f.history[key], &store.RawAttributionTransition{
		ID: int64(len(f.history[key]) + 1), AccountID: accountID, BrokerTradeID: brokerTradeID,
		FromStatus: expected, ToStatus: next, Evidence: evidence, CreatedAt: time.Now().UTC(),
	})
	stored := *fact
	return &stored, nil
}

func (f *fakeAttributionStore) MarkAttributedWithEvidence(ctx context.Context, accountID, brokerTradeID string, expected store.RawAttributionStatus, evidence json.RawMessage) (*store.RawTrade, error) {
	return f.mark(ctx, accountID, brokerTradeID, expected, store.RawAttributionAttributed, evidence)
}

func (f *fakeAttributionStore) MarkConflictWithEvidence(ctx context.Context, accountID, brokerTradeID string, expected store.RawAttributionStatus, evidence json.RawMessage) (*store.RawTrade, error) {
	return f.mark(ctx, accountID, brokerTradeID, expected, store.RawAttributionConflict, evidence)
}

func (f *fakeAttributionStore) MarkExternalWithDisposition(ctx context.Context, accountID, brokerTradeID string, expected store.RawAttributionStatus, evidence json.RawMessage) (*store.RawTrade, error) {
	return f.mark(ctx, accountID, brokerTradeID, expected, store.RawAttributionExternal, evidence)
}

func newRawFact(accountID, tradeID string) *store.RawTrade {
	return &store.RawTrade{
		AccountID:           accountID,
		BrokerTradeID:       tradeID,
		BrokerOrderID:       nil,
		Symbol:              "SBER@RTSX",
		Side:                "BUY",
		Quantity:            decimal.NewFromFloat(10),
		Price:               decimal.NewFromFloat(123.45),
		BrokerTransactionAt: time.Now().UTC().Add(-time.Minute),
		FirstReceivedAt:     time.Now().UTC().Add(-time.Hour),
		SourceKind:          store.RawSourceKindCatchUp,
		AttributionStatus:   store.RawAttributionUnresolved,
		PayloadVersion:      1,
		NormalizedPayload:   json.RawMessage(`{"trade_id":"` + tradeID + `","order_id":"ord-1","comment":"","symbol":"SBER@RTSX","side":"BUY","price":123.45,"size":"10","transact_at":"2026-10-10T09:00:00Z"}`),
	}
}

// TestAttributionService_MarksWriteHistory — task-3.1: каждый переход через AttributionService несёт
// evidence и фиксируется в истории вместе с CAS (REQ-004/009).
func TestAttributionService_MarksWriteHistory(t *testing.T) {
	fake := newFakeAttributionStore()
	svc := NewAttributionService(fake, nil)
	const accountID, tradeID = "acc-1", "rt-1"
	fake.addFact(newRawFact(accountID, tradeID))
	ctx := context.Background()

	ev := &Evidence{Source: EvidenceSourceOrderIdentity, OrderID: "ord-1",
		IdentityID: "11111111-1111-1111-1111-111111111111", RobotID: "robot-1", PositionID: "pos-1"}
	attributed, err := svc.MarkAttributed(ctx, accountID, tradeID, store.RawAttributionUnresolved, ev)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionAttributed, attributed.AttributionStatus)

	conflictEv := &Evidence{Source: EvidenceSourceOrderIdentity, OrderID: "ord-1", ConflictReason: "incompatible evidence"}
	conflicted, err := svc.MarkConflict(ctx, accountID, tradeID, store.RawAttributionAttributed, conflictEv)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionConflict, conflicted.AttributionStatus)

	history, err := svc.trades.GetAttributionHistory(ctx, accountID, tradeID)
	require.NoError(t, err)
	require.Len(t, history, 2, "история переходов пишется при каждом переходе (task-3.1)")
	assert.Equal(t, store.RawAttributionAttributed, history[0].ToStatus)
	var stored Evidence
	require.NoError(t, json.Unmarshal(history[0].Evidence, &stored))
	assert.Equal(t, ev.CompatKey(), stored.CompatKey())
	assert.Equal(t, "incompatible evidence", func() string {
		var parsed Evidence
		_ = json.Unmarshal(history[1].Evidence, &parsed)
		return parsed.ConflictReason
	}())
}

// TestAttributionService_MarkExternal_WritesDispositionEvidence — REQ-011: external устанавливается
// только через CAS с disposition-evidence (путь ExternalDispositionService, task-3.3).
func TestAttributionService_MarkExternal_WritesDispositionEvidence(t *testing.T) {
	fake := newFakeAttributionStore()
	svc := NewAttributionService(fake, nil)
	const accountID, tradeID = "acc-1", "rt-ext"
	fake.addFact(newRawFact(accountID, tradeID))

	ev := &Evidence{Source: EvidenceSourceExternalDisposition, DispositionKey: "operator-1", Actor: "operator-a", Reason: "нет robot attribution"}
	external, err := svc.MarkExternal(context.Background(), accountID, tradeID, store.RawAttributionUnresolved, ev)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionExternal, external.AttributionStatus)

	history, err := svc.trades.GetAttributionHistory(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.Len(t, history, 1)
	var stored Evidence
	require.NoError(t, json.Unmarshal(history[0].Evidence, &stored))
	assert.Equal(t, "operator-1", stored.DispositionKey)
}

// TestAttributionService_ForbiddenTransitionTypedError — запрещённые переходы статус-машины —
// typed RawAttributionTransitionError (attributed→unresolved, external→attributed).
func TestAttributionService_ForbiddenTransitionTypedError(t *testing.T) {
	fake := newFakeAttributionStore()
	svc := NewAttributionService(fake, nil)
	const accountID, tradeID = "acc-1", "rt-forbidden"
	fake.addFact(newRawFact(accountID, tradeID))
	ctx := context.Background()

	ev := &Evidence{Source: EvidenceSourceOrderIdentity, OrderID: "ord-1"}
	_, err := svc.MarkAttributed(ctx, accountID, tradeID, store.RawAttributionAttributed, ev)
	require.Error(t, err, "attributed→attributed запрещён")
	var transitionErr *store.RawAttributionTransitionError
	require.True(t, errors.As(err, &transitionErr), "typed-ошибка запрещённого перехода, got %v", err)

	// Факт не изменён, история не записана.
	fact, err := svc.GetRawTrade(ctx, accountID, tradeID)
	require.NoError(t, err)
	assert.Equal(t, store.RawAttributionUnresolved, fact.AttributionStatus)
	history, err := svc.trades.GetAttributionHistory(ctx, accountID, tradeID)
	require.NoError(t, err)
	assert.Empty(t, history)
}

// TestAttributionService_LatestAttributionEvidence — REQ-015: evidence последнего attributed-перехода
// доступна проигравшему конкуренту для сравнения совместимости; отсутствие history — nil.
func TestAttributionService_LatestAttributionEvidence(t *testing.T) {
	fake := newFakeAttributionStore()
	svc := NewAttributionService(fake, nil)
	const accountID, tradeID = "acc-1", "rt-latest"
	fake.addFact(newRawFact(accountID, tradeID))

	ev, err := svc.LatestAttributionEvidence(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	assert.Nil(t, ev, "attributed-переходов в истории нет — nil")

	winner := &Evidence{Source: EvidenceSourceOrderIdentity, OrderID: "ord-1",
		IdentityID: "11111111-1111-1111-1111-111111111111", RobotID: "robot-1", PositionID: "pos-1"}
	fake.seedAttributed(accountID, tradeID, winner)

	ev, err = svc.LatestAttributionEvidence(context.Background(), accountID, tradeID)
	require.NoError(t, err)
	require.NotNil(t, ev)
	assert.Equal(t, winner.CompatKey(), ev.CompatKey())
}

// TestEvidence_CompatKey — REQ-015: одинаковый canonical evidence → один ключ совместимости;
// различие identity/robot/position/ключа disposition — различный ключ (несовместимое evidence).
func TestEvidence_CompatKey(t *testing.T) {
	base := &Evidence{Source: EvidenceSourceOrderIdentity, IdentityID: "id-1", PositionID: "pos-1", RobotID: "robot-1"}
	same := &Evidence{Source: EvidenceSourceOrderIdentity, IdentityID: "id-1", PositionID: "pos-1", RobotID: "robot-1", Side: "BUY", Symbol: "SBER@RTSX"}
	assert.Equal(t, base.CompatKey(), same.CompatKey(), "дополнительные поля не меняют ключ совместимости")

	different := &Evidence{Source: EvidenceSourceOrderIdentity, IdentityID: "id-2", PositionID: "pos-1", RobotID: "robot-1"}
	assert.NotEqual(t, base.CompatKey(), different.CompatKey())

	disp := &Evidence{Source: EvidenceSourceExternalDisposition, DispositionKey: "k1"}
	assert.NotEqual(t, base.CompatKey(), disp.CompatKey())
}
