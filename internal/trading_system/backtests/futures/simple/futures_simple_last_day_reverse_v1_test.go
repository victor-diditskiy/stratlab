package simple

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func lastDayReverseFixture(t *testing.T, prices []store.PriceCandle) *FuturesSimpleTS {
	t.Helper()
	ts, cfg := simpleFixture(t, prices)
	cfg.LogicVariant = "last_day_reverse"
	cfg.LogicRevision = 1
	cfg.MovingAverageType = "sma"
	cfg.MovingAveragePeriod = 2
	cfg.OpenDealTime = 600
	cfg.CloseDealTime = 660
	cfg.AbsoluteCommission = 1
	require.NoError(t, ts.ApplyConfig(cfg))
	return ts
}

func lastDayReverseCount(t *testing.T, d *store.Deal) int {
	t.Helper()
	var metadata struct {
		Count int `json:"intraday_reversals"`
	}
	require.NoError(t, json.Unmarshal(d.Metadata, &metadata))
	return metadata.Count
}

func TestLastDayReverseReplacesEntry(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 9, 58, 100), simpleCandle(1, 9, 59, 100), simpleCandle(1, 10, 0, 110), simpleCandle(1, 10, 5, 90), simpleCandle(1, 10, 7, 100), simpleCandle(1, 10, 8, 90), simpleCandle(1, 10, 20, 120), simpleCandle(1, 11, 0, 130), simpleCandle(1, 11, 1, 130)}
	ts := lastDayReverseFixture(t, prices)
	ds, key, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Contains(t, key, "logic_variant=last_day_reverse")
	require.Equal(t, store.DealTypeLong, ds[0].Type)
	require.Equal(t, prices[6].Datetime, ds[0].InDate)
	require.Equal(t, prices[7].Datetime, ds[0].OutDate)
	require.Equal(t, int64(8), ds[0].Size)
	// Действующий factory берёт absolute commission один раз на контракт: 8*(130-120)-8.
	require.InDelta(t, 72, ds[0].Profit, 1e-9)
	require.Equal(t, 2, lastDayReverseCount(t, ds[0]))
	require.Equal(t, 1, ds[0].Bars)
	require.JSONEq(t, `{"moving_average_type":"sma","moving_average_period":2,"moving_average_value":95,"intraday_reversals":2}`, string(ds[0].Metadata))
}

func TestLastDayReverseShortAndClosePrecedence(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 9, 58, 100), simpleCandle(1, 9, 59, 100), simpleCandle(1, 10, 0, 110), simpleCandle(1, 10, 5, 90), simpleCandle(1, 11, 0, 120), simpleCandle(1, 11, 1, 120)}
	ts := lastDayReverseFixture(t, prices)
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Equal(t, store.DealTypeShort, ds[0].Type)
	require.Equal(t, prices[3].Datetime, ds[0].InDate)
	require.Equal(t, 1, lastDayReverseCount(t, ds[0]))
	require.InDelta(t, -341, ds[0].Profit, 1e-9)
}

func TestLastDayReverseCounterResetsAndTerminal(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 9, 58, 100), simpleCandle(1, 9, 59, 100), simpleCandle(1, 10, 0, 110), simpleCandle(1, 10, 5, 90), simpleCandle(1, 11, 0, 80), simpleCandle(2, 10, 0, 100), simpleCandle(2, 10, 1, 110), simpleCandle(2, 10, 2, 120)}
	ts := lastDayReverseFixture(t, prices)
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 2)
	require.Equal(t, 1, lastDayReverseCount(t, ds[0]))
	require.Equal(t, 0, lastDayReverseCount(t, ds[1]))
	require.Equal(t, prices[5].Datetime, ds[1].InDate)
	require.Equal(t, prices[7].Datetime, ds[1].OutDate)
}

func TestLastDayReverseIdentityAndValidation(t *testing.T) {
	ts := lastDayReverseFixture(t, simpleReversalPrices())
	c := ts.config.Clone()
	key, params, err := c.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, "last_day_reverse", params["logic_variant"])
	c.LogicVariant = "ma_reversal"
	old, _, err := c.GenerateKey()
	require.NoError(t, err)
	require.NotEqual(t, old, key)
	c.LogicVariant = "last_day_reverse"
	c.LogicRevision = 2
	require.Error(t, c.Validate())
	c.LogicRevision = 1
	c.MovingAveragePeriod = 0
	require.Error(t, c.Validate())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ds, key, err := ts.Execute(ctx)
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, ds)
	require.Empty(t, key)
}

func TestLastDayReverseWaitsForFirstDirection(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 9, 58, 100), simpleCandle(1, 9, 59, 100), simpleCandle(1, 10, 0, 100), simpleCandle(1, 10, 5, 110), simpleCandle(1, 11, 0, 120), simpleCandle(1, 11, 1, 120)}
	ts := lastDayReverseFixture(t, prices)
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Equal(t, prices[3].Datetime, ds[0].InDate)
	require.Equal(t, 0, lastDayReverseCount(t, ds[0]))
}

func TestLastDayReverseOvernightAndEqualTimes(t *testing.T) {
	for _, same := range []bool{false, true} {
		t.Run(map[bool]string{false: "overnight", true: "equal_times"}[same], func(t *testing.T) {
			prices := []store.PriceCandle{simpleCandle(1, 14, 58, 100), simpleCandle(1, 14, 59, 100), simpleCandle(1, 15, 0, 110), simpleCandle(2, 10, 5, 90), simpleCandle(2, 11, 0, 80), simpleCandle(2, 15, 0, 90), simpleCandle(2, 15, 1, 95)}
			ts := lastDayReverseFixture(t, prices)
			cfg := ts.config.Clone()
			cfg.OpenDealTime = 900
			if same {
				cfg.CloseDealTime = 900
			}
			require.NoError(t, ts.ApplyConfig(cfg))
			ds, _, err := ts.Execute(context.Background())
			require.NoError(t, err)
			require.Len(t, ds, 2)
			require.Equal(t, prices[3].Datetime, ds[0].InDate)
			require.Equal(t, 1, lastDayReverseCount(t, ds[0]))
			require.Equal(t, 0, lastDayReverseCount(t, ds[1]))
			closeIndex := 4
			if same {
				closeIndex = 5
			}
			require.Equal(t, prices[closeIndex].Datetime, ds[0].OutDate)
		})
	}
}

func TestLastDayReverseExampleConfig(t *testing.T) {
	ts := lastDayReverseFixture(t, simpleReversalPrices())
	cfg, err := ts.LoadConfig("../../../../../config/trading_systems/futures_simple_last_day_reverse.yaml")
	require.NoError(t, err)
	require.NoError(t, ts.ApplyConfig(cfg))
	require.Equal(t, "last_day_reverse", ts.config.LogicVariant)
	require.False(t, ts.ShouldSaveDeals())
	require.False(t, ts.ShouldSaveExecution())
}

func TestLastDayReverseEMA(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 9, 58, 100), simpleCandle(1, 9, 59, 100), simpleCandle(1, 10, 0, 110), simpleCandle(1, 10, 5, 90), simpleCandle(1, 10, 20, 120), simpleCandle(1, 11, 0, 130), simpleCandle(1, 11, 1, 130)}
	ts := lastDayReverseFixture(t, prices)
	cfg := ts.config.Clone()
	cfg.MovingAverageType = "ema"
	require.NoError(t, ts.ApplyConfig(cfg))
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Equal(t, prices[4].Datetime, ds[0].InDate)
	require.Equal(t, 2, lastDayReverseCount(t, ds[0]))
}

func TestLastDayReverseReplacesIntradayCrossing(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 9, 58, 100), simpleCandle(1, 9, 59, 100), simpleCandle(1, 10, 0, 110), simpleCandle(1, 10, 5, 90), simpleCandle(1, 11, 0, 80), simpleCandle(1, 11, 1, 80)}
	ts := lastDayReverseFixture(t, prices)
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Equal(t, store.DealTypeShort, ds[0].Type)
	require.Equal(t, prices[3].Datetime, ds[0].InDate)
	require.Equal(t, prices[4].Datetime, ds[0].OutDate)
	require.InDelta(t, 99, ds[0].Profit, 1e-9)
	cfg := ts.config.Clone()
	cfg.LogicVariant = "ma_traversal"
	require.Error(t, cfg.Validate())
}
