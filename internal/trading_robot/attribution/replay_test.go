package attribution

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
)

func TestT53ResolverReplayProvenanceAfterRestart(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires test database")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	repo := store.NewRawTradeStore(db)
	_, err := repo.InsertRawTrade(ctx, "A", newRawFact("A", "replayed"))
	require.NoError(t, err)
	first, err := repo.GetRawTrade(ctx, "A", "replayed")
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		// Каждый раз новый resolver/store, без переиспользования состояния прохода.
		repo := store.NewRawTradeStore(db)
		resolver := NewLateResolver(NewAttributionService(repo, nil), &fakeEvidenceSource{}, &fakeApplier{}, nil)
		resolver.SetReplayRecorder(NewReplayRecorder(repo, raw_intake.NewCoordinator(store.NewRawSourcePassStore(db), nil)))
		summary := resolver.ResolvePending(ctx, "A", 100)
		require.Equal(t, 1, summary.NoEvidence)
		require.Zero(t, summary.Errors)
	}
	var attempts, generations int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*), count(DISTINCT o.generation_id)
 FROM finam_raw_trade_observations o JOIN finam_raw_source_passes p
 ON p.account_id=o.account_id AND p.generation_id=o.generation_id
 WHERE o.account_id='A' AND o.broker_trade_id='replayed' AND o.source_kind='replay'
 AND p.source_kind='replay' AND p.outcome='completed' AND o.outcome='replay_attempt'`).Scan(&attempts, &generations))
	require.Equal(t, 2, attempts)
	require.Equal(t, 2, generations)
	after, err := repo.GetRawTrade(ctx, "A", "replayed")
	require.NoError(t, err)
	require.Equal(t, first.FirstReceivedAt, after.FirstReceivedAt)
	require.JSONEq(t, string(first.NormalizedPayload), string(after.NormalizedPayload))
	require.Equal(t, store.RawAttributionUnresolved, after.AttributionStatus)
}

type refusedReplayStore struct{}

func (refusedReplayStore) RecordReplayObservation(context.Context, string, string, string) error {
	return context.DeadlineExceeded
}

func TestT53ReplayObservationFailureRefusesApply(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires test database")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	repo := store.NewRawTradeStore(db)
	_, err := repo.InsertRawTrade(ctx, "A", newRawFact("A", "failed"))
	require.NoError(t, err)
	applier := &fakeApplier{}
	resolver := NewLateResolver(NewAttributionService(repo, nil), &fakeEvidenceSource{ev: orderEvidence("ord-1", "i", "p", "r")}, applier, nil)
	passes := store.NewRawSourcePassStore(db)
	resolver.SetReplayRecorder(NewReplayRecorder(refusedReplayStore{}, raw_intake.NewCoordinator(passes, nil)))
	summary := resolver.ResolvePending(ctx, "A", 100)
	require.Equal(t, 1, summary.Errors)
	require.Zero(t, applier.applyCount())
	records, err := passes.GetSourcePassesByAccount(ctx, "A", 10)
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, store.RawPassFailed, records[0].Outcome)
	require.NotNil(t, records[0].FinishedAt)
}
