package multi_strategy

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

type preflightIdentityStore struct {
	t        *testing.T
	lookups  int
	onLookup func(string)
	winner   *store.TradingSystemExecution
}

func (s *preflightIdentityStore) BeginTx(context.Context) (*sql.Tx, error) {
	s.t.Fatal("preflight/cache scenario must not begin a transaction")
	return nil, fmt.Errorf("unexpected transaction")
}
func (s *preflightIdentityStore) CreateExecutionWithIdentity(context.Context, *store.TradingSystemExecution) (*store.TradingSystemExecution, bool, error) {
	s.t.Fatal("preflight/cache scenario must not write")
	return nil, false, fmt.Errorf("unexpected write")
}
func (s *preflightIdentityStore) GetExecutionByIdentity(_ context.Context, _, _, fingerprint string) (*store.TradingSystemExecution, error) {
	s.lookups++
	if s.onLookup != nil {
		s.onLookup(fingerprint)
	}
	return s.winner, nil
}

// Включает реальный MultiStrategy.Execute без persistence для проверки nested inputs.
type preflightInvocation struct {
	*MultiStrategyTS
	persist bool
	after   func()
}

func (m *preflightInvocation) ShouldSaveExecution() bool { return m.persist }
func (m *preflightInvocation) PrepareExecution(ctx context.Context) (context.Context, []*store.TradingSystemExecution, error) {
	prepared, snapshot, err := m.MultiStrategyTS.PrepareExecution(ctx)
	if err == nil && m.after != nil {
		m.after()
	}
	return prepared, snapshot, err
}

type snapshotNestedTS struct {
	trading_system.TradingSystem
	config  *trading_system.FuturesUniversalClassicConfig
	execute func(*trading_system.FuturesUniversalClassicConfig) ([]*store.Deal, string, error)
}

func (s *snapshotNestedTS) Clone() trading_system.TradingSystem {
	return &snapshotNestedTS{config: &trading_system.FuturesUniversalClassicConfig{}, execute: s.execute}
}
func (s *snapshotNestedTS) GetConfig() interface{} { return s.config }
func (s *snapshotNestedTS) ApplyConfig(config interface{}) error {
	s.config = config.(*trading_system.FuturesUniversalClassicConfig)
	return nil
}
func (s *snapshotNestedTS) Execute(context.Context) ([]*store.Deal, string, error) {
	return s.execute(s.config)
}

func TestMultiStrategyExecutorPreflightBeforeCacheAndNested(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 2)
	rate, commission := 0.0, 0.0
	newMulti := func(reader *preflightExecutionReader) *MultiStrategyTS {
		return &MultiStrategyTS{name: trading_system.MultiStrategySystemName, executionStore: reader,
			config:      &MultiStrategyConfig{StartCapital: 100000, AllocationPerPosition: 1, RiskFreeRate: &rate, AbsoluteCommission: &commission, DateFrom: &from, DateTo: &to, ExecutionIDs: []string{"one", "two"}},
			dealFactory: deals.NewFactory()}
	}
	newReader := func() *preflightExecutionReader {
		return &preflightExecutionReader{calls: map[string]int{}, executions: map[string]*store.TradingSystemExecution{
			"one": {ID: "one", FromDate: from, ToDate: to, Parameters: map[string]interface{}{"version": "first"}},
			"two": {ID: "two", FromDate: from, ToDate: to, Parameters: map[string]interface{}{"version": "second"}},
		}}
	}
	t.Run("missing ID rejects cached result before any nested call", func(t *testing.T) {
		reader := newReader()
		delete(reader.executions, "two")
		m := newMulti(reader)
		m.futuresUniversalClassicTS = &snapshotNestedTS{execute: func(*trading_system.FuturesUniversalClassicConfig) ([]*store.Deal, string, error) {
			t.Fatal("nested execution before complete preflight")
			return nil, "", nil
		}}
		cache := &preflightIdentityStore{t: t, winner: &store.TradingSystemExecution{ID: "cached"}}
		executor := trading_system.NewTradingSystemExecutor(cache, nil, nil, nil, nil)
		result, err := executor.Execute(context.Background(), m)
		require.ErrorContains(t, err, "two")
		require.Nil(t, result)
		require.Zero(t, cache.lookups)
		require.Equal(t, map[string]int{"one": 1, "two": 1}, reader.calls)
	})
	t.Run("cache uses preflight fingerprint without fetching calendar", func(t *testing.T) {
		reader := newReader()
		m := newMulti(reader)
		metricContext, err := trading_system.AdaptMetricsConfig(m.config)
		require.NoError(t, err)
		expected, err := trading_system.ComputeResultFingerprint(m.config, nil, metricContext, []*store.TradingSystemExecution{reader.executions["one"], reader.executions["two"]})
		require.NoError(t, err)
		cache := &preflightIdentityStore{t: t, winner: &store.TradingSystemExecution{ID: "cached"}, onLookup: func(fingerprint string) {
			require.Equal(t, map[string]int{"one": 1, "two": 1}, reader.calls)
			require.Equal(t, expected, fingerprint)
		}}
		invocation := &preflightInvocation{MultiStrategyTS: m, persist: true, after: func() { reader.executions = map[string]*store.TradingSystemExecution{} }}
		result, err := trading_system.NewTradingSystemExecutor(cache, nil, nil, nil, nil).Execute(context.Background(), invocation)
		require.NoError(t, err)
		require.True(t, result.IsSkipped)
		require.Equal(t, "cached", result.Execution.ID)
		require.Equal(t, 1, cache.lookups)
	})
	t.Run("nested calls reuse complete snapshot after source changes", func(t *testing.T) {
		reader := newReader()
		m := newMulti(reader)
		var versions []string
		m.futuresUniversalClassicTS = &snapshotNestedTS{execute: func(config *trading_system.FuturesUniversalClassicConfig) ([]*store.Deal, string, error) {
			versions = append(versions, config.Version)
			require.Equal(t, from, *config.DateFrom)
			require.Equal(t, to, *config.DateTo)
			in := &store.PriceCandle{Datetime: from, Close: 1}
			out := &store.PriceCandle{Datetime: to, Close: 1.1}
			return []*store.Deal{{Ticker: config.Version, Type: deals.LongType, InDate: from, OutDate: to, InPrice: 1, InPrices: []*store.PriceCandle{in}, OutPrices: []*store.PriceCandle{out}, Profit: 10}}, "", nil
		}}
		invocation := &preflightInvocation{MultiStrategyTS: m, after: func() { reader.executions["one"] = nil; reader.executions["two"].Parameters["version"] = "changed" }}
		result, err := trading_system.NewTradingSystemExecutor(nil, nil, nil, nil, nil).Execute(context.Background(), invocation)
		require.NoError(t, err)
		require.Len(t, result.Deals, 2)
		require.Equal(t, []string{"first", "second"}, versions)
		require.Equal(t, map[string]int{"one": 1, "two": 1}, reader.calls)
		require.Equal(t, "first", result.Deals[0].Ticker)
		require.Equal(t, "second", result.Deals[1].Ticker)
	})
}
