package attribution

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

type evidenceCallback func(context.Context) (*Evidence, error)

func (f evidenceCallback) ResolveAttributionEvidence(ctx context.Context, _, _, _, _ string) (*Evidence, error) {
	return f(ctx)
}

// SQL CAS победителя фиксируется после чтения resolver, до его conflict CAS.
func TestT53ConflictCASLossPersistsEvidenceSQL(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires test database")
	}
	db := testdb.RawTradeDB(t)
	repo := store.NewRawTradeStore(db)
	service := NewAttributionService(repo, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	const account, trade = "cas-account", "cas-trade"
	_, err := repo.InsertRawTrade(ctx, account, newRawFact(account, trade))
	require.NoError(t, err)
	source := evidenceCallback(func(ctx context.Context) (*Evidence, error) {
		_, err := service.MarkAttributed(ctx, account, trade, store.RawAttributionUnresolved, orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "position", "robot"))
		if err != nil {
			return nil, err
		}
		return nil, &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "competing incompatible evidence"}
	})
	applier := &fakeApplier{}
	outcome, err := NewLateResolver(service, source, applier, nil).Resolve(ctx, account, trade)
	require.NoError(t, err)
	require.Equal(t, ResolvedConflict, outcome)
	require.Zero(t, applier.applyCount())
	restarted := store.NewRawTradeStore(db)
	fact, err := restarted.GetRawTrade(ctx, account, trade)
	require.NoError(t, err)
	require.Equal(t, store.RawAttributionConflict, fact.AttributionStatus)
	history, err := restarted.GetAttributionHistory(ctx, account, trade)
	require.NoError(t, err)
	require.Len(t, history, 2)
	var conflict Evidence
	require.NoError(t, json.Unmarshal(history[1].Evidence, &conflict))
	require.Contains(t, conflict.ConflictReason, "competing incompatible evidence")
}
