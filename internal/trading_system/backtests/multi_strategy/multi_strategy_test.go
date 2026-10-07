package multi_strategy

import (
	"context"
	"errors"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"strings"
	"testing"
	"time"
)

type preflightExecutionReader struct {
	executions map[string]*store.TradingSystemExecution
	calls      map[string]int
	err        error
}

func (f *preflightExecutionReader) GetExecutionByID(_ context.Context, id string) (*store.TradingSystemExecution, error) {
	f.calls[id]++
	if f.err != nil {
		return nil, f.err
	}
	return f.executions[id], nil
}

func TestPrepareExecutionRetainsOneSnapshotForEveryInput(t *testing.T) {
	reader := &preflightExecutionReader{executions: map[string]*store.TradingSystemExecution{
		"one": {ID: "one", ResultFingerprint: "fp-one", Parameters: map[string]interface{}{"version": "v1", "nested": map[string]interface{}{"value": "before"}}},
		"two": {ID: "two", ResultFingerprint: "fp-two"},
	}, calls: make(map[string]int)}
	ts := &MultiStrategyTS{executionStore: reader, config: &MultiStrategyConfig{ExecutionIDs: []string{"one", "two"}}}
	ctx, snapshot, err := ts.PrepareExecution(context.Background())
	require.NoError(t, err)
	require.Len(t, snapshot, 2)
	require.Equal(t, 1, reader.calls["one"])
	require.Equal(t, 1, reader.calls["two"])
	reader.executions["one"] = nil
	reader.executions["two"].ResultFingerprint = "changed-after-preflight"
	reader.executions["one"] = &store.TradingSystemExecution{ID: "one", Parameters: map[string]interface{}{"nested": map[string]interface{}{"value": "after"}}}
	fromContext, ok := inputExecutionSnapshot(ctx)
	require.True(t, ok)
	require.Equal(t, "fp-one", fromContext[0].ResultFingerprint)
	require.Equal(t, "fp-two", fromContext[1].ResultFingerprint)
	require.Equal(t, "v1", fromContext[0].Parameters["version"])
	require.Equal(t, "before", fromContext[0].Parameters["nested"].(map[string]interface{})["value"])
}

func TestPrepareExecutionRejectsAnyMissingInput(t *testing.T) {
	reader := &preflightExecutionReader{executions: map[string]*store.TradingSystemExecution{"one": {ID: "one"}}, calls: make(map[string]int)}
	ts := &MultiStrategyTS{executionStore: reader, config: &MultiStrategyConfig{ExecutionIDs: []string{"one", "missing"}}}
	ctx, snapshot, err := ts.PrepareExecution(context.Background())
	require.Error(t, err)
	require.Nil(t, ctx)
	require.Nil(t, snapshot)
	require.Equal(t, 1, reader.calls["one"])
	require.Equal(t, 1, reader.calls["missing"])
	_, ok := inputExecutionSnapshot(context.Background())
	require.False(t, ok)
}

func TestPrepareExecutionPropagatesStoreFailure(t *testing.T) {
	reader := &preflightExecutionReader{calls: make(map[string]int), err: errors.New("store unavailable")}
	ts := &MultiStrategyTS{executionStore: reader, config: &MultiStrategyConfig{ExecutionIDs: []string{"one"}}}
	_, snapshot, err := ts.PrepareExecution(context.Background())
	require.ErrorContains(t, err, "store unavailable")
	require.Nil(t, snapshot)
}

func TestDate(t *testing.T) {
	d := "2026-07-31 00:00:00 +0000 UTC"
	strings.Replace(d, " 00:00:00 +0000 UTC", "", 1)
	tm, err := time.Parse(time.RFC3339, d)
	require.NoError(t, err)
	println(tm.Format(time.RFC3339))
}
