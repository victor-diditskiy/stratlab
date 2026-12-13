package scenario

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	simplebacktest "github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/simple"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/universal_classic"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	tsfactory "github.com/victor-diditskiy/finam-downloader/internal/trading_system/factory"
)

type futuresSimpleScenarioExecutor struct {
	mu      sync.Mutex
	periods []int
	froms   []time.Time
	deals   []int
}

func (e *futuresSimpleScenarioExecutor) Execute(ctx context.Context, ts trading_system.TradingSystem) (*trading_system.ExecutionResult, error) {
	result, err := trading_system.NewTradingSystemExecutor(nil, nil, nil, nil, nil).Execute(ctx, ts)
	if err != nil {
		return nil, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	cfg := ts.GetConfig().(*trading_system.FuturesSimpleConfig)
	e.periods = append(e.periods, cfg.MovingAveragePeriod)
	e.froms = append(e.froms, *cfg.DateFrom)
	e.deals = append(e.deals, len(result.Deals))
	return result, nil
}

type simpleScenarioSecurities struct {
	store.SecuritiesStoreInterface
	security *store.Security
}

func (s simpleScenarioSecurities) FindBy(_ context.Context, f store.SecurityFilter) ([]*store.Security, error) {
	if f.InstrumentType != "CNY" {
		return nil, nil
	}
	return []*store.Security{s.security}, nil
}

type simpleScenarioPrices struct {
	store.PriceCandleStoreInterface
	prices []store.PriceCandle
}

func (s simpleScenarioPrices) FindBy(_ context.Context, f store.PriceCandleFilter) ([]store.PriceCandle, error) {
	var result []store.PriceCandle
	for _, p := range s.prices {
		if p.Ticker == *f.Ticker && !p.Datetime.Before(*f.FromDate) && p.Datetime.Before(*f.ToDate) {
			result = append(result, p)
		}
	}
	return result, nil
}
func TestFuturesSimpleScenario(t *testing.T) {
	expiry, step := time.Date(2025, 3, 20, 0, 0, 0, 0, time.UTC), 1.0
	securities := simpleScenarioSecurities{security: &store.Security{TradeCode: "A", Supertype: string(store.FuturesSecurityType), PriceStep: &step, LastDayOfAppeal: &expiry}}
	var prices []store.PriceCandle
	start := time.Date(2025, 1, 3, 2, 30, 0, 0, time.FixedZone("MSK", 10800))
	for i := 0; i < 752; i++ {
		close := 100.0
		if i >= 750 {
			close = 110
		}
		prices = append(prices, store.PriceCandle{Ticker: "A", Timeframe: store.Timeframe1m, Datetime: start.Add(time.Duration(i) * time.Minute), Open: close, High: close, Low: close, Close: close})
	}
	simple, err := simplebacktest.NewFuturesSimpleTS("../../config/trading_systems/futures_simple.yaml", securities, deals.NewFactory(), nil, nil, nil)
	require.NoError(t, err)
	simpleConfig := simple.GetConfig().(*trading_system.FuturesSimpleConfig).Clone()
	originalPeriod := simpleConfig.MovingAveragePeriod
	simpleConfig.EnableSavingExecution = false
	simpleConfig.EnableSavingDeals = false
	require.NoError(t, simple.ApplyConfig(simpleConfig))
	classic, err := universal_classic.NewFuturesUniversalClassicTS("../../config/trading_systems/futures_universal_classic.yaml", nil, deals.NewFactory(), nil, nil, nil)
	require.NoError(t, err)
	factory := tsfactory.NewFactory(simple, classic)
	config, err := Load("../../config/scenario/futures_simple.yaml")
	require.NoError(t, err)
	// Дата scenario должна дойти до клона, а не оставаться в исходном ApplyConfig.
	config.DateFrom = "2025-01-02"
	recorder := &futuresSimpleScenarioExecutor{}
	executor := NewExecutorWithTSExecutor(securities, nil, simpleScenarioPrices{prices: prices}, recorder, factory)
	selected, err := executor.getTSByName("FuturesSimple")
	require.NoError(t, err)
	require.Same(t, simple, selected)
	selected, err = executor.getTSByName("FuturesUniversalClassic")
	require.NoError(t, err)
	require.Same(t, classic, selected)
	require.NoError(t, executor.Execute(context.Background(), config))
	require.Equal(t, []int{750}, recorder.periods)
	require.Equal(t, []int{1}, recorder.deals)
	require.Equal(t, 2, recorder.froms[0].Day())
	require.Equal(t, 1, simple.GetConfig().(*trading_system.FuturesSimpleConfig).DateFrom.Day())
	clone := simple.Clone()
	require.NoError(t, ApplyParams(clone.GetConfig(), map[string]interface{}{"moving_average_period": 3}))
	require.Equal(t, 3, clone.GetConfig().(*trading_system.FuturesSimpleConfig).MovingAveragePeriod)
	require.Equal(t, originalPeriod, simple.GetConfig().(*trading_system.FuturesSimpleConfig).MovingAveragePeriod)
}

// Реальный executor возвращает вычисленный результат без сохранённого Execution.
func TestFuturesSimpleDailyScenarioWithoutSaving(t *testing.T) {
	expiry, step := time.Date(2025, 3, 20, 0, 0, 0, 0, time.UTC), 1.0
	securities := simpleScenarioSecurities{security: &store.Security{TradeCode: "A", Supertype: string(store.FuturesSecurityType), PriceStep: &step, LastDayOfAppeal: &expiry}}
	var prices []store.PriceCandle
	start := time.Date(2025, 1, 3, 9, 0, 0, 0, time.FixedZone("MSK", 10800))
	for i := 0; i < 60; i++ {
		close := 100.0
		if i >= 6 {
			close = 110
		}
		if i >= 20 {
			close = 120
		}
		dt := start.Add(time.Duration(i) * time.Minute)
		prices = append(prices, store.PriceCandle{Ticker: "A", Timeframe: store.Timeframe1m, Datetime: dt, Date: dt.Format(time.DateOnly), Open: close, High: close, Low: close, Close: close})
	}
	simple, err := simplebacktest.NewFuturesSimpleTS("../../config/trading_systems/futures_simple.yaml", securities, deals.NewFactory(), nil, nil, nil)
	require.NoError(t, err)
	config, err := Load("../../config/scenario/futures_simple_daily_window.yaml")
	require.NoError(t, err)
	recorder := &futuresSimpleScenarioExecutor{}
	executor := NewExecutorWithTSExecutor(securities, nil, simpleScenarioPrices{prices: prices}, recorder, tsfactory.NewFactory(simple))
	require.NoError(t, executor.Execute(context.Background(), config))
	require.Equal(t, []int{1}, recorder.deals)
}
