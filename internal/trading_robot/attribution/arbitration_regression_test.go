package attribution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

func TestLateResolverConflictCASLossPreservesEvidence(t *testing.T) {
	t.Parallel()
	fake := newFakeAttributionStore()
	const account, trade = "acc-1", "review-race"
	fake.addFact(newRawFact(account, trade))
	fake.seedAttributed(account, trade, orderEvidence("ord-1", "i", "p", "r"))
	fake.emulateStaleRead(account, trade, store.RawAttributionUnresolved)
	source := &fakeEvidenceSource{err: &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "contradictory evidence"}}
	applier := &fakeApplier{}
	resolver := newTestResolver(fake, source, applier)
	outcome, err := resolver.Resolve(context.Background(), account, trade)
	require.NoError(t, err)
	require.Equal(t, ResolvedConflict, outcome, "contradictory evidence must survive concurrent attributed winner")
	require.Zero(t, applier.applyCount())
	fake.clearStaleRead(account, trade)
	fact, err := fake.GetRawTrade(context.Background(), account, trade)
	require.NoError(t, err)
	require.Equal(t, store.RawAttributionConflict, fact.AttributionStatus)
	history, err := fake.GetAttributionHistory(context.Background(), account, trade)
	require.NoError(t, err)
	require.Len(t, history, 2)
	var evidence Evidence
	require.NoError(t, json.Unmarshal(history[1].Evidence, &evidence))
	require.Contains(t, evidence.ConflictReason, "contradictory evidence")

}
func TestRejectedDispositionReplayStaysRejected(t *testing.T) {
	t.Parallel()
	fake := newFakeAttributionStore()
	const account, trade = "acc-1", "review-disposition"
	fake.addFact(newRawFact(account, trade))
	svc := NewExternalDispositionService(NewAttributionService(fake, nil), newFakeDispositionStore(), nil)
	_, err := svc.ApplyDisposition(context.Background(), account, trade, fullDispositionInput("accepted"))
	require.NoError(t, err)
	_, err = svc.ApplyDisposition(context.Background(), account, trade, fullDispositionInput("rejected"))
	require.Error(t, err)
	_, err = svc.ApplyDisposition(context.Background(), account, trade, fullDispositionInput("rejected"))
	require.Error(t, err, "replaying rejected disposition must remain rejected")
}
