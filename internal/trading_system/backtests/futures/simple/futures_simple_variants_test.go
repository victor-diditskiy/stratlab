package simple

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/universal_classic"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func dailyFixture(t *testing.T) (*FuturesSimpleTS, *trading_system.FuturesSimpleConfig, []*store.PriceCandle) {
	t.Helper()
	var prices []store.PriceCandle
	for i := 0; i < 60; i++ {
		close := 100.0
		if i >= 6 {
			close = 110
		}
		if i >= 20 {
			close = 120
		}
		p := simpleCandle(1, 9, i, close)
		p.Date = p.Datetime.Format(time.DateOnly)
		prices = append(prices, p)
	}
	ts, c := simpleFixture(t, prices)
	c.LogicVariant = "daily_window"
	c.LogicRevision = 1
	c.MovingAverageType = ""
	c.MovingAveragePeriod = 0
	c.StartWindowTime = 545
	c.EndWindowTime = 550
	c.OpenDealTime = 551
	c.CloseDealTime = 560
	c.LongThreshold = .01
	c.ShortThreshold = -.01
	c.IdempotencyKey = []string{"version"}
	require.NoError(t, ts.ApplyConfig(c))
	var pointers []*store.PriceCandle
	for i := range prices {
		pointers = append(pointers, &prices[i])
	}
	return ts, c, pointers
}

func TestFuturesSimpleVariantsCanonicalIdentity(t *testing.T) {
	ts, old := simpleFixture(t, simpleReversalPrices())
	old.IdempotencyKey = []string{"version"}
	explicit := old.Clone()
	explicit.LogicVariant = "ma_reversal"
	explicit.LogicRevision = 1
	key, params, err := old.GenerateKey()
	require.NoError(t, err)
	other, otherParams, err := explicit.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, key, other)
	require.Equal(t, params, otherParams)
	require.Equal(t, "ma_reversal", params["logic_variant"])
	require.Equal(t, 2, params["moving_average_period"])
	require.Empty(t, old.LogicVariant)
	fp, err := trading_system.ComputeResultFingerprint(old, nil, trading_system.ReportMetricContext{}, nil)
	require.NoError(t, err)
	fp2, err := trading_system.ComputeResultFingerprint(explicit, nil, trading_system.ReportMetricContext{}, nil)
	require.NoError(t, err)
	require.Equal(t, fp, fp2)
	explicit.MovingAveragePeriod = 3
	_, changed, err := explicit.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, 3, changed["moving_average_period"])
	fp2, err = trading_system.ComputeResultFingerprint(explicit, nil, trading_system.ReportMetricContext{}, nil)
	require.NoError(t, err)
	require.NotEqual(t, fp, fp2)
	for _, bad := range []struct {
		name     string
		revision int
	}{{"ma_reversal", 0}, {"", 1}, {"missing", 1}, {"ma_reversal", 2}} {
		c := old.Clone()
		c.LogicVariant = bad.name
		c.LogicRevision = bad.revision
		require.Error(t, ts.ApplyConfig(c))
		_, _, err = c.GenerateKey()
		require.Error(t, err)
	}
	old.IdempotencyKey = nil
	key, _, err = old.GenerateKey()
	require.NoError(t, err)
	require.Empty(t, key)
}

func TestFuturesSimpleDailyWindowOracle(t *testing.T) {
	ts, c, prices := dailyFixture(t)
	ds, key, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Contains(t, key, "logic_variant=daily_window")
	require.Equal(t, store.DealTypeLong, ds[0].Type)
	require.Equal(t, simpleTime(1, 9, 11), ds[0].InDate)
	require.Equal(t, simpleTime(1, 9, 20), ds[0].OutDate)
	require.InDelta(t, 110.0, ds[0].InPrice, 0)
	require.InDelta(t, 120.0, ds[0].OutPrice, 0)
	require.Equal(t, int64(9), ds[0].Size)
	require.InDelta(t, 90.0, ds[0].Profit, 1e-9)
	require.JSONEq(t, `{"signal_at":"2026-11-01T09:10:00+03:00","start_window_sma":100,"end_window_sma":108,"koef":0.08,"short_threshold":-0.01,"long_threshold":0.01,"sma_period":5,"sma_sample_count":{"start_window":5,"end_window":5},"strategy_version":"1"}`, string(ds[0].Metadata))
	securities, err := ts.securityStore.FindBy(context.Background(), store.SecurityFilter{})
	require.NoError(t, err)
	classic := c.Normalized().ClassicConfig()
	before, _, err := universal_classic.ExecutePrices(context.Background(), classic, prices, map[string]*store.Security{"A": securities[0]}, deals.NewFactory(), "baseline", false)
	require.NoError(t, err)
	require.Equal(t, before, ds)
	// Отдельный вход Classic остаётся доступен, а ма-реверс не принимает его параметры.
	legacy, err := universal_classic.NewFuturesUniversalClassicTS("../../../../../config/trading_systems/futures_universal_classic.yaml", ts.securityStore, deals.NewFactory(), nil, nil, nil)
	require.NoError(t, err)
	require.NoError(t, legacy.ApplyConfig(&classic))
	legacy.SetGluedPriceCache(ts.gluedPriceCache)
	actual, _, err := legacy.Execute(context.Background())
	require.NoError(t, err)
	require.Equal(t, ds, actual)
	c.LogicVariant = "ma_reversal"
	require.Error(t, c.Validate())
}

func TestFuturesSimpleDailyWindowIncompleteExit(t *testing.T) {
	for _, tp := range []bool{true, false} {
		for _, capacity := range []int{25, 80} {
			ts, c, all := dailyFixture(t)
			c.CloseDealTime = 600
			threshold := .05
			if tp {
				c.TakeProfit = &threshold
			} else {
				threshold = .5
				c.StopLoss = &threshold
			}
			prices := make([]*store.PriceCandle, 25, capacity)
			copy(prices, all)
			secs, err := ts.securityStore.FindBy(context.Background(), store.SecurityFilter{})
			require.NoError(t, err)
			ds, key, err := (dailyWindowV1{}).execute(context.Background(), c.Normalized(), prices, map[string]*store.Security{"A": secs[0]}, "key", deals.NewFactory())
			require.ErrorContains(t, err, "incomplete TP/SL exit window")
			require.Nil(t, ds)
			require.Empty(t, key)
		}
	}
}

func TestFuturesSimpleVariantSwitchAndRange(t *testing.T) {
	ts, daily, _ := dailyFixture(t)
	expected, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	ma := daily.Clone()
	ma.LogicVariant = "ma_reversal"
	ma.ClassicStrategyVersion = ""
	ma.StartWindowTime = 0
	ma.EndWindowTime = 0
	ma.LongThreshold = 0
	ma.ShortThreshold = 0
	ma.MovingAverageType = "ema"
	ma.MovingAveragePeriod = 2
	require.NoError(t, ts.ApplyConfig(ma))
	_, _, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.NoError(t, ts.ApplyConfig(daily))
	again, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Equal(t, expected, again)
	narrow := daily.Clone()
	end := simpleTime(1, 9, 15)
	narrow.DateTo = &end
	require.NoError(t, ts.ApplyConfig(narrow))
	empty, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, empty)
	require.NoError(t, ts.ApplyConfig(daily))
	again, _, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.Equal(t, expected, again)
	for _, c := range []*trading_system.FuturesSimpleConfig{ma, daily} {
		c := c.Clone()
		t.Run(c.LogicVariant, func(t *testing.T) {
			t.Parallel()
			clone := ts.Clone()
			require.NoError(t, clone.ApplyConfig(c))
			a, _, err := clone.Execute(context.Background())
			require.NoError(t, err)
			b, _, err := clone.Execute(context.Background())
			require.NoError(t, err)
			require.Equal(t, a, b)
		})
	}
}

func TestFuturesSimpleVariantColdRangeAndExamples(t *testing.T) {
	for _, name := range []string{"futures_simple.yaml", "futures_simple_daily_window.yaml"} {
		cfg, err := trading_system.LoadFuturesSimpleConfig("../../../../../config/trading_systems/" + name)
		require.NoError(t, err)
		require.NoError(t, cfg.Validate())
	}
	ts, full, _ := dailyFixture(t)
	narrow := full.Clone()
	end := simpleTime(1, 9, 15)
	narrow.DateTo = &end
	require.NoError(t, ts.ApplyConfig(narrow))
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, ds)
	require.NoError(t, ts.ApplyConfig(full))
	ds, _, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	empty := full.Clone()
	from := simpleTime(2, 0, 0)
	empty.DateFrom = &from
	require.NoError(t, ts.ApplyConfig(empty))
	ds, _, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, ds)
	require.NoError(t, ts.ApplyConfig(full))
	ds, _, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
}

func TestFuturesSimpleDailyWindowFullExitsAndClock(t *testing.T) {
	for _, takeProfit := range []bool{true, false} {
		ts, c, prices := dailyFixture(t)
		c.CloseDealTime = 600
		threshold := .05
		expected := 90.0
		if takeProfit {
			c.TakeProfit = &threshold
		} else {
			threshold = -.05
			c.StopLoss = &threshold
			expected = -90
			for i := 20; i < len(prices); i++ {
				prices[i].Open = 100
				prices[i].High = 100
				prices[i].Low = 100
				prices[i].Close = 100
			}
		}
		secs, err := ts.securityStore.FindBy(context.Background(), store.SecurityFilter{})
		require.NoError(t, err)
		byTicker := map[string]*store.Security{"A": secs[0]}
		normalized := c.Normalized()
		actual, _, err := (dailyWindowV1{}).execute(context.Background(), normalized, prices, byTicker, "key", deals.NewFactory())
		require.NoError(t, err)
		require.Len(t, actual, 1)
		require.Equal(t, simpleTime(1, 9, 20), actual[0].OutDate)
		require.InDelta(t, expected, actual[0].Profit, 1e-9)
		legacy, _, err := universal_classic.ExecutePrices(context.Background(), normalized.ClassicConfig(), prices, byTicker, deals.NewFactory(), "key", false)
		require.NoError(t, err)
		require.Equal(t, legacy, actual)
		// Те же мгновения в UTC не попадают в заданное локальное окно Classic.
		for _, p := range prices {
			p.Datetime = p.Datetime.UTC()
		}
		actual, _, err = (dailyWindowV1{}).execute(context.Background(), normalized, prices, byTicker, "key", deals.NewFactory())
		require.NoError(t, err)
		require.Empty(t, actual)
	}
}
