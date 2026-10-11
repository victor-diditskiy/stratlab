// finam_raw_trade_quarantine_test.go — интеграционные тесты чтения quarantine/reестра source passes
// (t-53, phase-4 task-4.1; REQ-009/010/019, VAL-OBS) на реальной тестовой БД:
//   - QuarantineSummary: агрегат unresolved/conflict по счёту с возрастом старейшего от
//     first_received_at; attributed/external не попадают в quarantine (REQ-010);
//   - GetSourcePassesByAccount: account-scoped чтение реестра, упорядочивание от новых, limit
//     (REQ-019, AC-EDGE-003).
//
// Запуск: TEST_DATABASE_URL (только тестовая БД; testdb.URL fail-fast внутри setupRawTradeTestDB).
package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRawTradeStore_QuarantineSummary(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	trades := NewRawTradeStore(db)
	now := time.Now().UTC().Truncate(time.Microsecond)
	oldest := now.Add(-2 * time.Hour)

	// Два unresolved-факта: старейший определяет min(first_received_at) статуса (REQ-009).
	_, err := trades.InsertRawTrade(ctx, accountID, newRawTrade("rt-q-u1", oldest))
	require.NoError(t, err)
	_, err = trades.InsertRawTrade(ctx, accountID, newRawTrade("rt-q-u2", now.Add(-time.Minute)))
	require.NoError(t, err)
	// Conflict-факт (CAS unresolved→conflict).
	_, err = trades.InsertRawTrade(ctx, accountID, newRawTrade("rt-q-c", now.Add(-time.Hour)))
	require.NoError(t, err)
	_, err = trades.MarkConflict(ctx, accountID, "rt-q-c", RawAttributionUnresolved)
	require.NoError(t, err)
	// Attributed-факт — НЕ в quarantine (REQ-010: quarantine только unresolved/conflict).
	_, err = trades.InsertRawTrade(ctx, accountID, newRawTrade("rt-q-a", now))
	require.NoError(t, err)
	_, err = trades.MarkAttributed(ctx, accountID, "rt-q-a", RawAttributionUnresolved)
	require.NoError(t, err)

	summary, err := trades.QuarantineSummary(ctx, accountID)
	require.NoError(t, err)
	require.Len(t, summary, 2, "только unresolved и conflict-статусы в агрегате")

	byStatus := map[RawAttributionStatus]RawQuarantineStatus{}
	for _, s := range summary {
		byStatus[s.Status] = s
	}
	unresolved := byStatus[RawAttributionUnresolved]
	assert.Equal(t, int64(2), unresolved.Count)
	require.NotNil(t, unresolved.OldestFirstReceivedAt, "возраст quarantine считается от первого durable intake")
	assert.WithinDuration(t, oldest, *unresolved.OldestFirstReceivedAt, time.Second,
		"старейший unresolved — по first_received_at (REQ-009); replay/retry его не сбрасывают")

	conflict := byStatus[RawAttributionConflict]
	assert.Equal(t, int64(1), conflict.Count)
	require.NotNil(t, conflict.OldestFirstReceivedAt)
	assert.WithinDuration(t, now.Add(-time.Hour), *conflict.OldestFirstReceivedAt, time.Second)

	// Account-scoped: факты другого счёта не видны в агрегате (AC-EDGE-003).
	other := accountID + "-q-other"
	_, err = trades.InsertRawTrade(ctx, other, newRawTrade("rt-q-foreign", now))
	require.NoError(t, err)
	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM finam_raw_trade_dispositions WHERE account_id=$1`, other); err != nil {
			t.Errorf("cleanup dispositions other: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM finam_raw_trades WHERE account_id=$1`, other); err != nil {
			t.Errorf("cleanup trades other: %v", err)
		}
	})
	scoped, err := trades.QuarantineSummary(ctx, accountID)
	require.NoError(t, err)
	var unresolvedCount int64
	for _, s := range scoped {
		if s.Status == RawAttributionUnresolved {
			unresolvedCount = s.Count
		}
	}
	assert.Equal(t, int64(2), unresolvedCount, "агрегат счёта A не включает факты счёта B")
}

func TestRawSourcePassStore_GetSourcePassesByAccount(t *testing.T) {
	db, accountID := setupRawTradeTestDB(t)
	ctx := context.Background()
	passes := NewRawSourcePassStore(db)

	// Два live-прохода (перекрытие поколений, CON-011) и один catch-up legacy без generation (REQ-020).
	live1 := &RawSourcePass{AccountID: accountID, SourceKind: RawSourceKindLive,
		GenerationID: ptrString("gen-live-1"), StartedAt: time.Now().UTC().Add(-3 * time.Hour)}
	require.NoError(t, passes.InsertSourcePass(ctx, live1))
	live2 := &RawSourcePass{AccountID: accountID, SourceKind: RawSourceKindLive,
		GenerationID: ptrString("gen-live-2"), StartedAt: time.Now().UTC().Add(-time.Hour)}
	require.NoError(t, passes.InsertSourcePass(ctx, live2))
	legacy := &RawSourcePass{AccountID: accountID, SourceKind: RawSourceKindCatchUp, StartedAt: time.Now().UTC()}
	require.NoError(t, passes.InsertSourcePass(ctx, legacy))
	// Первый live-проход завершён (ротация сессии) — исход виден в реестре (REQ-019).
	require.NoError(t, passes.FinishSourcePass(ctx, accountID, live1.ID, RawPassFailed, time.Now().UTC()))

	got, err := passes.GetSourcePassesByAccount(ctx, accountID, 0)
	require.NoError(t, err)
	require.Len(t, got, 3, "все проходы счёта в реестре (overlapping generations наблюдаемы, AC-EDGE-007)")
	assert.Equal(t, legacy.ID, got[0].ID, "упорядочивание от новых к старым (started_at DESC)")
	assert.Equal(t, live2.ID, got[1].ID)
	assert.Equal(t, RawPassRunning, got[1].Outcome, "незавершённый pass остаётся running")
	assert.Nil(t, got[1].FinishedAt)
	assert.Equal(t, live1.ID, got[2].ID)
	assert.Equal(t, RawPassFailed, got[2].Outcome)
	require.NotNil(t, got[2].FinishedAt)
	assert.Nil(t, got[0].GenerationID, "legacy pass без generation (REQ-020): идентификатор не выдуман")

	// Limit ограничивает выборку (последние проходы первыми).
	limited, err := passes.GetSourcePassesByAccount(ctx, accountID, 2)
	require.NoError(t, err)
	require.Len(t, limited, 2)
	assert.Equal(t, legacy.ID, limited[0].ID)
	assert.Equal(t, live2.ID, limited[1].ID)

	// Account-scoped: чужие проходы не видны (AC-EDGE-003).
	other := accountID + "-passes-other"
	otherPass := &RawSourcePass{AccountID: other, SourceKind: RawSourceKindLive, StartedAt: time.Now().UTC()}
	require.NoError(t, passes.InsertSourcePass(ctx, otherPass))
	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM finam_raw_source_passes WHERE account_id=$1`, other); err != nil {
			t.Errorf("cleanup passes other: %v", err)
		}
	})
	scoped, err := passes.GetSourcePassesByAccount(ctx, accountID, 0)
	require.NoError(t, err)
	assert.Len(t, scoped, 3, "чужой счёт не виден в scoped чтении")
}
