package simple

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestFuturesSimpleEmptyExecution(t *testing.T) {
	// Прямой Execute не обходит валидацию конфигурации.
	ts := &FuturesSimpleTS{}
	result, key, err := ts.Execute(context.Background())
	require.Error(t, err)
	require.Nil(t, result)
	require.Empty(t, key)
}

func TestFuturesSimpleConfigAndClone(t *testing.T) {
	ts, err := NewFuturesSimpleTS("../../../../../config/trading_systems/futures_simple.yaml", nil, deals.NewFactory(), nil, nil, nil)
	require.NoError(t, err)
	require.Equal(t, trading_system.FuturesSimpleSystemName, ts.Name())
	cloned := ts.Clone().(*FuturesSimpleTS)
	require.Equal(t, ts.Name(), cloned.Name())
	require.Equal(t, ts.config, cloned.config)
	require.NotSame(t, ts.config, cloned.config)
	cloned.config.IdempotencyKey[0] = "start_capital"
	*cloned.config.Label = "clone"
	*cloned.config.DateFrom = cloned.config.DateFrom.AddDate(1, 0, 0)
	*cloned.config.RiskFreeRate = 0.25
	require.Equal(t, "version", ts.config.IdempotencyKey[0])
	require.Equal(t, "my-strategies", *ts.config.Label)
	require.Equal(t, 2025, ts.config.DateFrom.Year())
	require.InDelta(t, 0.15, *ts.config.RiskFreeRate, 1e-9)
	_, _, err = ts.config.GenerateKey()
	require.NoError(t, err)
	_, err = trading_system.AdaptMetricsConfig(ts.config)
	require.NoError(t, err)
	require.Error(t, ts.ApplyConfig(&trading_system.FuturesUniversalClassicConfig{}))
	require.NoError(t, cloned.ApplyConfig(cloned.config))
	_, err = ts.LoadConfig("missing-futures-simple.yaml")
	require.Error(t, err)
}
