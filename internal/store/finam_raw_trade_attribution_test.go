package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	stderrors "errors"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// Интеграционные тесты статус-машины attribution и истории переходов (t-53, phase-3 task-3.1):
// история пишется АТОМАРНО с CAS-переходом (REQ-004/009/015), правила переходов фиксируют
// разрешённые/запрещённые переходы typed-ошибкой, возраст факта не меняется переходами
// (REQ-009/CON-004, AC-EDGE-001). Запуск: TEST_DATABASE_URL (только тестовая БД).

// setupAttributionTestFact вставляет валидный raw-факт и возвращает момент первого durable intake.
func setupAttributionTestFact(t *testing.T, stores *RawTradeStore, accountID, tradeID string, receivedAt time.Time) time.Time {
	t.Helper()
	outcome, err := stores.InsertRawTrade(context.Background(), accountID, newRawTrade(tradeID, receivedAt))
	require.NoError(t, err)
	require.Equal(t, RawTradeInserted, outcome)
	return receivedAt
}

func orderEvidenceJSON(orderID, identityID, positionID, robotID string) json.RawMessage {
	return json.RawMessage(`{"source":"order_identity","order_id":"` + orderID + `","identity_id":"` +
		identityID + `","position_id":"` + positionID + `","robot_id":"` + robotID + `"}`)
}

// TestRawTradeStore_AttributionHistory_WrittenOnEveryTransition — task-3.1/REQ-009: каждый переход
// статуса фиксируется в истории атомарно с CAS (evidence-переходы и легаси-переход без evidence);
// история сохраняет первоначальные переходы при позднем contradictory evidence.
func TestRawTradeStore_AttributionHistory_WrittenOnEveryTransition(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	receivedAt := time.Now().UTC().Truncate(time.Microsecond)
	setupAttributionTestFact(t, stores, accountID, "rt-hist", receivedAt)

	ev := orderEvidenceJSON("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")
	attributed, err := stores.MarkAttributedWithEvidence(ctx, accountID, "rt-hist", RawAttributionUnresolved, ev)
	require.NoError(t, err)
	assert.Equal(t, RawAttributionAttributed, attributed.AttributionStatus)

	// Позднее contradictory evidence: attributed → conflict (REQ-011); первоначальный переход
	// сохраняется в истории (REQ-009).
	conflictEv := json.RawMessage(`{"source":"order_identity","conflict_reason":"incompatible late evidence"}`)
	conflicted, err := stores.MarkConflictWithEvidence(ctx, accountID, "rt-hist", RawAttributionAttributed, conflictEv)
	require.NoError(t, err)
	assert.Equal(t, RawAttributionConflict, conflicted.AttributionStatus)

	// Легаси-переход без evidence (старый CAS-метод) тоже пишет историю (evidence=NULL).
	_, err = stores.MarkConflict(ctx, accountID, "rt-hist", RawAttributionConflict)
	require.NoError(t, err, "conflict→conflict не блокируется (новые противоречивые evidence дописываются)")

	history, err := stores.GetAttributionHistory(ctx, accountID, "rt-hist")
	require.NoError(t, err)
	require.Len(t, history, 3, "история переходов пишется при каждом изменении статуса")
	assert.Equal(t, RawAttributionUnresolved, history[0].FromStatus)
	assert.Equal(t, RawAttributionAttributed, history[0].ToStatus)
	assert.JSONEq(t, string(ev), string(history[0].Evidence))
	assert.Equal(t, RawAttributionAttributed, history[1].FromStatus)
	assert.Equal(t, RawAttributionConflict, history[1].ToStatus)
	assert.JSONEq(t, string(conflictEv), string(history[1].Evidence))
	assert.Equal(t, RawAttributionConflict, history[2].FromStatus)
	assert.Equal(t, RawAttributionConflict, history[2].ToStatus)
	assert.Nil(t, history[2].Evidence, "легаси-переход без evidence — NULL evidence")
	assert.False(t, history[0].CreatedAt.IsZero())
	// Упорядочивание истории по времени записи.
	assert.True(t, !history[0].CreatedAt.After(history[2].CreatedAt))
}

// TestRawTradeStore_AttributionTransitionRules — правила статус-машины (task-3.1, REQ-004/011,
// CON-004): разрешённые переходы фиксируются, запрещённые — typed RawAttributionTransitionError
// без изменения статуса и без записи истории.
func TestRawTradeStore_AttributionTransitionRules(t *testing.T) {
	// Чистые правила переходов (без БД — единственный владелец правил: store).
	allowed := [][2]RawAttributionStatus{
		{RawAttributionUnresolved, RawAttributionAttributed},
		{RawAttributionUnresolved, RawAttributionExternal},
		{RawAttributionUnresolved, RawAttributionConflict},
		{RawAttributionAttributed, RawAttributionConflict},
		{RawAttributionExternal, RawAttributionConflict},
		{RawAttributionConflict, RawAttributionConflict}, // новые противоречивые evidence не блокируются
	}
	for _, tr := range allowed {
		assert.NoError(t, ValidateRawAttributionTransition(tr[0], tr[1]), "переход %s→%s должен быть разрешён", tr[0], tr[1])
	}
	forbidden := [][2]RawAttributionStatus{
		{RawAttributionAttributed, RawAttributionUnresolved},
		{RawAttributionAttributed, RawAttributionAttributed},
		{RawAttributionAttributed, RawAttributionExternal},
		{RawAttributionExternal, RawAttributionUnresolved},
		{RawAttributionExternal, RawAttributionAttributed},
		{RawAttributionExternal, RawAttributionExternal},
		{RawAttributionConflict, RawAttributionUnresolved},
		{RawAttributionConflict, RawAttributionAttributed},
		{RawAttributionConflict, RawAttributionExternal},
		{RawAttributionUnresolved, RawAttributionUnresolved},
	}
	for _, tr := range forbidden {
		err := ValidateRawAttributionTransition(tr[0], tr[1])
		require.Error(t, err, "переход %s→%s должен быть запрещён", tr[0], tr[1])
		var transitionErr *RawAttributionTransitionError
		assert.True(t, stderrors.As(err, &transitionErr), "typed-ошибка запрещённого перехода, got %v", err)
	}
}

func TestRawTradeStore_AttributionTransitionRules_RejectedWithoutSideEffects(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	setupAttributionTestFact(t, stores, accountID, "rt-rules", time.Now().UTC())

	_, err := stores.MarkAttributedWithEvidence(ctx, accountID, "rt-rules", RawAttributionAttributed, orderEvidenceJSON("o", "i", "p", "r"))
	require.Error(t, err, "attributed→attributed запрещён")
	var transitionErr *RawAttributionTransitionError
	require.True(t, stderrors.As(err, &transitionErr))

	fact, err := stores.GetRawTrade(ctx, accountID, "rt-rules")
	require.NoError(t, err)
	assert.Equal(t, RawAttributionUnresolved, fact.AttributionStatus, "запрещённый переход не меняет статус")

	history, err := stores.GetAttributionHistory(ctx, accountID, "rt-rules")
	require.NoError(t, err)
	assert.Empty(t, history, "запрещённый переход не пишет историю")
}

// TestRawTradeStore_AttributionHistory_CASLoserNoHistoryRow — REQ-015: проигравший CAS-конкурент
// не применяет переход и не пишет историю; typed-ошибка содержит текущий (победивший) статус.
func TestRawTradeStore_AttributionHistory_CASLoserNoHistoryRow(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	setupAttributionTestFact(t, stores, accountID, "rt-cas-hist", time.Now().UTC())

	winnerEv := orderEvidenceJSON("ord-w", "22222222-2222-2222-2222-222222222222", "pos-w", "robot-w")
	_, err := stores.MarkAttributedWithEvidence(ctx, accountID, "rt-cas-hist", RawAttributionUnresolved, winnerEv)
	require.NoError(t, err)

	loserEv := orderEvidenceJSON("ord-l", "33333333-3333-3333-3333-333333333333", "pos-l", "robot-l")
	loser, err := stores.MarkAttributedWithEvidence(ctx, accountID, "rt-cas-hist", RawAttributionUnresolved, loserEv)
	require.Nil(t, loser)
	require.Error(t, err)
	var statusConflict *AttributionStatusConflictError
	require.True(t, stderrors.As(err, &statusConflict), "проигравший — typed attribution status conflict, got %v", err)
	assert.Equal(t, RawAttributionAttributed, statusConflict.Current)

	history, err := stores.GetAttributionHistory(ctx, accountID, "rt-cas-hist")
	require.NoError(t, err)
	require.Len(t, history, 1, "проигравший конкурент не пишет строку истории")
	assert.JSONEq(t, string(winnerEv), string(history[0].Evidence))
}

// TestRawTradeStore_AttributionTransitions_KeepFirstReceivedAt — REQ-009/CON-004/AC-EDGE-001:
// evidence-переходы статус-машины не меняют первый durable intake (возраст quarantine не сбрасывается
// replay/resolver retry).
func TestRawTradeStore_AttributionTransitions_KeepFirstReceivedAt(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	firstReceived := time.Now().UTC().Truncate(time.Microsecond)
	setupAttributionTestFact(t, stores, accountID, "rt-age-ev", firstReceived)

	attributed, err := stores.MarkAttributedWithEvidence(ctx, accountID, "rt-age-ev", RawAttributionUnresolved,
		orderEvidenceJSON("ord-age", "44444444-4444-4444-4444-444444444444", "pos-age", "robot-age"))
	require.NoError(t, err)
	assert.Equal(t, firstReceived.Unix(), attributed.FirstReceivedAt.Unix(), "attribution не сбрасывает возраст (CON-004)")

	conflicted, err := stores.MarkConflictWithEvidence(ctx, accountID, "rt-age-ev", RawAttributionAttributed,
		json.RawMessage(`{"source":"order_identity","conflict_reason":"contradictory evidence"}`))
	require.NoError(t, err)
	assert.Equal(t, firstReceived.Unix(), conflicted.FirstReceivedAt.Unix(), "conflict-переход не сбрасывает возраст (AC-EDGE-001)")

	fact, err := stores.GetRawTrade(ctx, accountID, "rt-age-ev")
	require.NoError(t, err)
	assert.Equal(t, firstReceived.Unix(), fact.FirstReceivedAt.Unix())
}

// TestRawTradeStore_MarkExternalWithDisposition_History — REQ-011 (task-3.3 store-часть): переход в
// external с disposition-evidence фиксируется в истории; external поверх attributed запрещён правилами
// статус-машины (конфликт → conflict, а не замена).
func TestRawTradeStore_MarkExternalWithDisposition_History(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	setupAttributionTestFact(t, stores, accountID, "rt-ext", time.Now().UTC())

	dispEv := json.RawMessage(`{"source":"external_disposition","disposition_key":"operator-1","actor":"operator-a","reason":"подтверждено отсутствие robot attribution"}`)
	external, err := stores.MarkExternalWithDisposition(ctx, accountID, "rt-ext", RawAttributionUnresolved, dispEv)
	require.NoError(t, err)
	assert.Equal(t, RawAttributionExternal, external.AttributionStatus)

	// external→attributed запрещён (заменённое решение потребовало бы аудированного разрешения).
	_, err = stores.MarkAttributedWithEvidence(ctx, accountID, "rt-ext", RawAttributionExternal, orderEvidenceJSON("o", "i", "p", "r"))
	require.Error(t, err)
	require.ErrorIs(t, err, ErrRawAttributionTransitionForbidden)

	// Несовместимое позднее robot evidence после external disposition → conflict (REQ-011).
	conflicted, err := stores.MarkConflictWithEvidence(ctx, accountID, "rt-ext", RawAttributionExternal,
		orderEvidenceJSON("ord-robot", "55555555-5555-5555-5555-555555555555", "pos-robot", "robot-robot"))
	require.NoError(t, err)
	assert.Equal(t, RawAttributionConflict, conflicted.AttributionStatus)

	history, err := stores.GetAttributionHistory(ctx, accountID, "rt-ext")
	require.NoError(t, err)
	require.Len(t, history, 2)
	assert.Equal(t, RawAttributionExternal, history[0].ToStatus)
	assert.JSONEq(t, string(dispEv), string(history[0].Evidence))
	assert.Equal(t, RawAttributionExternal, history[1].FromStatus)
	assert.Equal(t, RawAttributionConflict, history[1].ToStatus)
}

// TestRawTradeStore_AttributionHistory_InvalidEvidence — evidence должен быть валидным JSON-документом.
func TestRawTradeStore_AttributionHistory_InvalidEvidence(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	stores := NewRawTradeStore(db)
	setupAttributionTestFact(t, stores, accountID, "rt-bad-ev", time.Now().UTC())

	_, err := stores.MarkAttributedWithEvidence(ctx, accountID, "rt-bad-ev", RawAttributionUnresolved, json.RawMessage(`{invalid`))
	require.Error(t, err)
	var scopeErr *types.ScopeError
	assert.True(t, stderrors.As(err, &scopeErr), "typed-ошибка валидации evidence, got %v", err)

	fact, err := stores.GetRawTrade(ctx, accountID, "rt-bad-ev")
	require.NoError(t, err)
	assert.Equal(t, RawAttributionUnresolved, fact.AttributionStatus)
}
