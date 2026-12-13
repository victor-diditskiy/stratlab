package simple

import (
	"context"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/filters"
)

func maOpenFilterFixture(t *testing.T, values []float64) (*FuturesSimpleTS, *trading_system.FuturesSimpleConfig) {
	t.Helper()
	prices := make([]store.PriceCandle, 0, len(values))
	for i, value := range values {
		p := simpleCandle(1, 9, 55+i, value)
		prices = append(prices, p)
	}
	// Последние три свечи — открытие в 10:00, закрытие в 10:01, конец истории в 10:02.
	for i := 5; i < len(prices); i++ {
		prices[i] = simpleCandle(1, 10, i-5, values[i])
	}
	ts, cfg := simpleFixture(t, prices)
	cfg.MovingAverageType = "sma"
	cfg.OpenDealTime = 600
	cfg.CloseDealTime = 601
	cfg.OpenFilter = filters.MAHold
	cfg.FilterWindow = 3
	cfg.FilterMA = "sma"
	require.NoError(t, ts.ApplyConfig(cfg))
	return ts, cfg
}

func TestMAReversalOpenFilterLongAndShort(t *testing.T) {
	for _, short := range []bool{false, true} {
		values := []float64{100, 100, 101, 102, 103, 104, 110, 110}
		expected := store.DealTypeLong
		if short {
			values = []float64{100, 100, 99, 98, 97, 96, 90, 90}
			expected = store.DealTypeShort
		}
		ts, _ := maOpenFilterFixture(t, values)
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Len(t, ds, 1)
		require.Equal(t, expected, ds[0].Type)
		require.Equal(t, simpleTime(1, 10, 0), ds[0].InDate)
	}
}

func TestMAReversalOpenFilterExcludesCurrentAndKeepsSchedule(t *testing.T) {
	// Неподходящая свеча 09:57 находится точно на левой границе [09:57,10:00).
	// При ошибочном включении текущей 10:00 эта свеча была бы вытеснена и фильтр пропустил бы вход.
	ts, cfg := maOpenFilterFixture(t, []float64{100, 100, 99, 102, 103, 104, 110, 110})
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, ds)
	cfg.OpenFilter = ""
	require.NoError(t, ts.ApplyConfig(cfg))
	ds, _, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
}

func TestMAReversalOpenFilterUsesSelectedMA(t *testing.T) {
	ts, cfg := maOpenFilterFixture(t, []float64{100, 100, 100, 110, 106, 120, 125, 125})
	cfg.FilterWindow = 1
	cfg.FilterMA = "sma"
	require.NoError(t, ts.ApplyConfig(cfg))
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	// На 09:59 Close=106 выше SMA(105), но ниже EMA(106.666...). Сигнальная MA не меняется.
	cfg.FilterMA = "ema"
	require.NoError(t, ts.ApplyConfig(cfg))
	ds, _, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, ds)
}

func TestMAReversalOpenFilterWarmupAndGaps(t *testing.T) {
	ts, cfg := maOpenFilterFixture(t, []float64{100, 100, 101, 102, 103, 104, 110, 110})
	cfg.FilterWindow = 4 // 09:56 — MA ещё не прогрета.
	require.NoError(t, ts.ApplyConfig(cfg))
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, ds)
}

func TestMAReversalOpenFilterMissingMinute(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 9, 55, 100), simpleCandle(1, 9, 56, 100), simpleCandle(1, 9, 57, 101), simpleCandle(1, 9, 59, 103), simpleCandle(1, 10, 0, 104), simpleCandle(1, 10, 1, 110), simpleCandle(1, 10, 2, 110)}
	ts, cfg := simpleFixture(t, prices)
	cfg.MovingAverageType = "sma"
	cfg.OpenDealTime = 600
	cfg.CloseDealTime = 601
	cfg.OpenFilter = filters.MAHold
	cfg.FilterWindow = 3
	cfg.FilterMA = "sma"
	require.NoError(t, ts.ApplyConfig(cfg))
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, ds)
}

func TestMAReversalOpenFilterIdentityAndValidation(t *testing.T) {
	ts, cfg := maOpenFilterFixture(t, []float64{100, 100, 101, 102, 103, 104, 110, 110})
	cfg.IdempotencyKey = []string{"version"}
	key, params, err := cfg.GenerateKey()
	require.NoError(t, err)
	require.Contains(t, key, "open_filter=ma_hold")
	require.Contains(t, key, "filter_window=3")
	require.Contains(t, key, "filter_ma=sma")
	require.Equal(t, "sma", params["filter_ma"])
	changed := cfg.Clone()
	changed.FilterWindow = 2
	changedKey, _, err := changed.GenerateKey()
	require.NoError(t, err)
	require.NotEqual(t, key, changedKey)
	changed.FilterWindow = 3
	changed.FilterMA = "ema"
	changedKey, _, err = changed.GenerateKey()
	require.NoError(t, err)
	require.NotEqual(t, key, changedKey)
	for _, bad := range []struct {
		name    string
		window  int
		kind    string
		variant string
	}{{"missing", 3, "sma", "ma_reversal"}, {filters.MAHold, 0, "sma", "ma_reversal"}, {filters.MAHold, 3, "", "ma_reversal"}, {filters.MAHold, 3, "sma", "reverse_classic"}} {
		c := cfg.Clone()
		c.OpenFilter = bad.name
		c.FilterWindow = bad.window
		c.FilterMA = bad.kind
		c.LogicVariant = bad.variant
		require.Error(t, ts.ApplyConfig(c))
	}
	// Пустое имя отключает фильтр, остальные поля не влияют даже на identity и fingerprint.
	cfg.OpenFilter = ""
	plain := cfg.Clone()
	plain.FilterWindow = 0
	plain.FilterMA = ""
	k1, p1, err := cfg.GenerateKey()
	require.NoError(t, err)
	k2, p2, err := plain.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, k1, k2)
	require.Equal(t, p1, p2)
	require.NotContains(t, p1, "open_filter")
	require.NotContains(t, p1, "filter_window")
	require.NotContains(t, p1, "filter_ma")
	fp1, err := trading_system.ComputeResultFingerprint(cfg, nil, trading_system.ReportMetricContext{}, nil)
	require.NoError(t, err)
	fp2, err := trading_system.ComputeResultFingerprint(plain, nil, trading_system.ReportMetricContext{}, nil)
	require.NoError(t, err)
	require.Equal(t, fp1, fp2)
	cfg.IdempotencyKey = nil
	cfg.OpenFilter = filters.MAHold
	k1, _, err = cfg.GenerateKey()
	require.NoError(t, err)
	require.Empty(t, k1)
}

func TestMAReversalOpenFilterDoesNotBlockClose(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 14, 57, 100), simpleCandle(1, 14, 58, 100), simpleCandle(1, 14, 59, 101), simpleCandle(1, 15, 0, 102), simpleCandle(2, 14, 59, 120), simpleCandle(2, 15, 0, 90), simpleCandle(2, 15, 1, 80)}
	ts, cfg := simpleFixture(t, prices)
	cfg.MovingAverageType = "sma"
	cfg.OpenFilter = filters.MAHold
	cfg.FilterWindow = 1
	cfg.FilterMA = "sma"
	require.NoError(t, ts.ApplyConfig(cfg))
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Equal(t, store.DealTypeLong, ds[0].Type)
	require.Equal(t, prices[3].Datetime, ds[0].InDate)
	require.Equal(t, prices[5].Datetime, ds[0].OutDate)
}

func TestMAReversalOpenFilterResetsAtContractBoundary(t *testing.T) {
	// На B MA готова уже к открытию, но для фильтра нет полного окна прогретых минут.
	values := []float64{100, 100, 101, 102, 103, 50, 51, 52, 53}
	prices := make([]*store.PriceCandle, 0, len(values))
	for i, v := range values {
		p := simpleCandle(1, 9, 56+i, v)
		if i >= 5 {
			p.Ticker = "B"
		}
		prices = append(prices, &p)
	}
	// Разносим расписание, чтобы первая свеча с готовой MA B была моментом открытия.
	prices[7].Datetime = simpleTime(2, 10, 0)
	prices[8].Datetime = simpleTime(2, 10, 1)
	prices[5].Datetime = simpleTime(2, 9, 58)
	prices[6].Datetime = simpleTime(2, 9, 59)
	_, cfg := simpleFixture(t, nil)
	cfg.MovingAverageType = "sma"
	cfg.OpenDealTime = 600
	cfg.CloseDealTime = 601
	cfg.OpenFilter = filters.MAHold
	cfg.FilterWindow = 1
	cfg.FilterMA = "sma"
	step := 1.0
	securities := map[string]*store.Security{"A": {TradeCode: "A", PriceStep: &step}, "B": {TradeCode: "B", PriceStep: &step}}
	ds, _, err := (maReversalV1{}).execute(context.Background(), cfg, prices, securities, "key", deals.NewFactory())
	require.NoError(t, err)
	require.Empty(t, ds)
	cfg.OpenFilter = ""
	ds, _, err = (maReversalV1{}).execute(context.Background(), cfg, prices, securities, "key", deals.NewFactory())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Equal(t, "B", ds[0].Ticker)
	// Нарочно большие разрывы на A не должны использоваться для истории B.
	require.Greater(t, prices[5].Datetime.Sub(prices[4].Datetime), time.Hour)
}

func TestMAReversalOpenFilterExampleConfig(t *testing.T) {
	ts, _ := maOpenFilterFixture(t, []float64{100, 100, 101, 102, 103, 104, 110, 110})
	cfg, err := ts.LoadConfig("../../../../../config/trading_systems/futures_simple_ma_reversal_filtered.yaml")
	require.NoError(t, err)
	require.NoError(t, ts.ApplyConfig(cfg))
	require.Equal(t, filters.MAHold, ts.config.OpenFilter)
	require.Equal(t, "ema", ts.config.FilterMA)
	require.Equal(t, 30, ts.config.FilterWindow)
	require.False(t, ts.ShouldSaveDeals())
	require.False(t, ts.ShouldSaveExecution())
}

func TestMAReversalOpenFilterCloneAndReplay(t *testing.T) {
	ts, _ := maOpenFilterFixture(t, []float64{100, 100, 101, 102, 103, 104, 110, 110})
	expected, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, expected, 1)
	cloned := ts.Clone().(*FuturesSimpleTS)
	cfg := cloned.config.Clone()
	cfg.FilterWindow = 4
	require.NoError(t, cloned.ApplyConfig(cfg))
	blocked, _, err := cloned.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, blocked)
	actual, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Equal(t, expected, actual)
	require.Equal(t, 3, ts.config.FilterWindow)
}
