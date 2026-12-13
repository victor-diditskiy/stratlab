package simple

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func reverseClassicFixture(t *testing.T, prices []store.PriceCandle) *FuturesSimpleTS {
	t.Helper()
	ts, cfg := simpleFixture(t, prices)
	cfg.LogicVariant = "reverse_classic"
	cfg.LogicRevision = 1
	cfg.MovingAverageType = "sma"
	cfg.MovingAveragePeriod = 2
	cfg.OpenDealTime = 600
	cfg.CloseDealTime = 660
	cfg.AbsoluteCommission = 1
	require.NoError(t, ts.ApplyConfig(cfg))
	return ts
}

func reverseClassicSignalPrices() []store.PriceCandle {
	return []store.PriceCandle{simpleCandle(1, 9, 58, 100), simpleCandle(1, 9, 59, 100), simpleCandle(1, 10, 0, 110), simpleCandle(1, 10, 5, 120), simpleCandle(1, 10, 10, 90), simpleCandle(1, 10, 15, 100)}
}

func TestReverseClassicClosesAndReverses(t *testing.T) {
	for _, kind := range []string{"sma", "ema"} {
		t.Run(kind, func(t *testing.T) {
			prices := reverseClassicSignalPrices()
			ts := reverseClassicFixture(t, prices)
			cfg := ts.config.Clone()
			cfg.MovingAverageType = kind
			require.NoError(t, ts.ApplyConfig(cfg))
			ds, key, err := ts.Execute(context.Background())
			require.NoError(t, err)
			require.Len(t, ds, 2)
			require.Contains(t, key, "logic_variant=reverse_classic")
			// Повторный long-сигнал на 120 не сдвигает исходный вход 110.
			require.Equal(t, store.DealTypeLong, ds[0].Type)
			require.Equal(t, prices[2].Datetime, ds[0].InDate)
			require.Equal(t, prices[4].Datetime, ds[0].OutDate)
			require.Equal(t, int64(9), ds[0].Size)
			require.InDelta(t, -189, ds[0].Profit, 1e-9)
			// Реализованный капитал 811 определяет размер новой short-позиции: floor(811/90)=9.
			require.Equal(t, store.DealTypeShort, ds[1].Type)
			require.Equal(t, prices[4].Datetime, ds[1].InDate)
			require.Equal(t, prices[5].Datetime, ds[1].OutDate)
			require.Equal(t, int64(9), ds[1].Size)
			require.InDelta(t, -99, ds[1].Profit, 1e-9)
			var metadata map[string]any
			require.NoError(t, json.Unmarshal(ds[0].Metadata, &metadata))
			require.InDelta(t, 100, metadata["moving_average_value"], 0)
		})
	}
}

func TestReverseClassicEqualityAndInitialShort(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 9, 58, 100), simpleCandle(1, 9, 59, 100), simpleCandle(1, 10, 0, 100), simpleCandle(1, 10, 5, 90), simpleCandle(1, 10, 10, 95), simpleCandle(1, 11, 0, 80)}
	ts := reverseClassicFixture(t, prices)
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Equal(t, store.DealTypeShort, ds[0].Type)
	require.Equal(t, prices[3].Datetime, ds[0].InDate)
	require.Equal(t, prices[5].Datetime, ds[0].OutDate)
	require.InDelta(t, 99, ds[0].Profit, 1e-9)
}

func TestReverseClassicHoldsAcrossDays(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 14, 58, 100), simpleCandle(1, 14, 59, 100), simpleCandle(1, 15, 0, 110), simpleCandle(2, 10, 1, 120), simpleCandle(2, 15, 0, 130), simpleCandle(3, 15, 0, 140)}
	ts := reverseClassicFixture(t, prices)
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Equal(t, prices[2].Datetime, ds[0].InDate)
	require.Equal(t, prices[5].Datetime, ds[0].OutDate)
}

func TestReverseClassicTimesDoNotAffectAnything(t *testing.T) {
	ts := reverseClassicFixture(t, reverseClassicSignalPrices())
	cfg := ts.config.Clone()
	cfg.IdempotencyKey = append(cfg.IdempotencyKey, "open_deal_time", "close_deal_time")
	require.NoError(t, ts.ApplyConfig(cfg))
	expected, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	key, params, err := cfg.GenerateKey()
	require.NoError(t, err)
	fingerprint, err := trading_system.ComputeResultFingerprint(cfg, nil, trading_system.ReportMetricContext{}, nil)
	require.NoError(t, err)
	require.NotContains(t, params, "open_deal_time")
	require.NotContains(t, params, "close_deal_time")
	for _, times := range [][2]int{{900, 601}, {0, 1439}, {-1, 99999}} {
		changed := cfg.Clone()
		changed.OpenDealTime = times[0]
		changed.CloseDealTime = times[1]
		require.NoError(t, changed.Validate())
		actualKey, actualParams, err := changed.GenerateKey()
		require.NoError(t, err)
		actualFingerprint, err := trading_system.ComputeResultFingerprint(changed, nil, trading_system.ReportMetricContext{}, nil)
		require.NoError(t, err)
		require.Equal(t, key, actualKey)
		require.Equal(t, params, actualParams)
		require.Equal(t, fingerprint, actualFingerprint)
		require.NoError(t, ts.ApplyConfig(changed))
		actual, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Equal(t, expected, actual)
	}
}

func TestReverseClassicContractBoundaryResetsMA(t *testing.T) {
	values := []float64{100, 100, 110, 120, 90, 90, 100, 110}
	prices := make([]*store.PriceCandle, 0, len(values))
	for i, value := range values {
		p := simpleCandle(1, 10, i, value)
		if i >= 4 {
			p.Ticker = "B"
		}
		prices = append(prices, &p)
	}
	ts := reverseClassicFixture(t, nil)
	step := 1.0
	securities := map[string]*store.Security{"A": {TradeCode: "A", PriceStep: &step}, "B": {TradeCode: "B", PriceStep: &step}}
	ds, _, err := (reverseClassicV1{}).execute(context.Background(), ts.config, prices, securities, "key", deals.NewFactory())
	require.NoError(t, err)
	require.Len(t, ds, 2)
	require.Equal(t, prices[2].Datetime, ds[0].InDate)
	require.Equal(t, prices[3].Datetime, ds[0].OutDate)
	require.Equal(t, prices[6].Datetime, ds[1].InDate)
	require.Equal(t, prices[7].Datetime, ds[1].OutDate)
}

func TestReverseClassicIdentityAndConfig(t *testing.T) {
	ts := reverseClassicFixture(t, reverseClassicSignalPrices())
	cfg := ts.config.Clone()
	key, params, err := cfg.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, "reverse_classic", params["logic_variant"])
	cfg.LogicVariant = "last_day_reverse"
	other, _, err := cfg.GenerateKey()
	require.NoError(t, err)
	require.NotEqual(t, key, other)
	cfg.LogicVariant = "reverse_classic"
	cfg.LogicRevision = 2
	require.Error(t, cfg.Validate())
	loaded, err := ts.LoadConfig("../../../../../config/trading_systems/futures_simple_reverse_classic.yaml")
	require.NoError(t, err)
	require.NoError(t, ts.ApplyConfig(loaded))
	require.False(t, ts.ShouldSaveDeals())
	require.False(t, ts.ShouldSaveExecution())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ds, key, err := ts.Execute(ctx)
	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, ds)
	require.Empty(t, key)
}
