package scenario

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

type futuresSimpleScenarioExecutor struct {
	mu      sync.Mutex
	windows []int
}

func (e *futuresSimpleScenarioExecutor) Execute(ctx context.Context, ts trading_system.TradingSystem) (*trading_system.ExecutionResult, error) {
	result, _, err := ts.Execute(ctx)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	e.windows = append(e.windows, ts.GetConfig().(*trading_system.FuturesSimpleConfig).StartWindowTime)
	e.mu.Unlock()
	return &trading_system.ExecutionResult{Deals: result, Execution: &store.TradingSystemExecution{TSName: string(ts.Name())}}, nil
}

func TestFuturesSimpleScenario(t *testing.T) {
	simple, err := trading_system.NewFuturesSimpleTS("../../config/trading_systems/futures_simple.yaml", nil, deals.NewFactory(), nil, nil, nil)
	require.NoError(t, err)
	classic, err := trading_system.NewFuturesUniversalClassicTS("../../config/trading_systems/futures_universal_classic.yaml", nil, deals.NewFactory(), nil, nil, nil)
	require.NoError(t, err)
	factory := tsfactory.NewFactory(simple, classic)
	config, err := Load("../../config/scenario/futures_simple.yaml")
	require.NoError(t, err)
	recorder := &futuresSimpleScenarioExecutor{}
	executor := NewExecutorWithTSExecutor(nil, nil, nil, recorder, factory)
	selected, err := executor.getTSByName("FuturesSimple")
	require.NoError(t, err)
	require.Same(t, simple, selected)
	selected, err = executor.getTSByName("FuturesUniversalClassic")
	require.NoError(t, err)
	require.Same(t, classic, selected)
	require.NoError(t, executor.Execute(context.Background(), config))
	require.ElementsMatch(t, []int{605, 615}, recorder.windows)
	require.Equal(t, 605, simple.GetConfig().(*trading_system.FuturesSimpleConfig).StartWindowTime)
	clone := simple.Clone()
	require.NoError(t, ApplyParams(clone.GetConfig(), map[string]interface{}{"threshold_alive_period": 3}))
	require.Equal(t, 3, clone.GetConfig().(*trading_system.FuturesSimpleConfig).ThresholdAlivePeriod)
	require.Zero(t, simple.GetConfig().(*trading_system.FuturesSimpleConfig).ThresholdAlivePeriod)
}
