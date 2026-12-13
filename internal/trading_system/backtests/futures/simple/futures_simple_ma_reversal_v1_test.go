// Проверки самостоятельной стратегии ma_reversal/1; simpleFixture также используется тестами других вариантов.
package simple

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/price/cache"
	"github.com/victor-diditskiy/finam-downloader/internal/price/gluer"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	dealmocks "github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals/mocks"
)

type simpleSecurities struct {
	store.SecuritiesStoreInterface
	securities []*store.Security
	err        error
}

func (s simpleSecurities) FindBy(context.Context, store.SecurityFilter) ([]*store.Security, error) {
	return s.securities, s.err
}

type simplePrices struct {
	store.PriceCandleStoreInterface
	prices []store.PriceCandle
	err    error
}

func (s simplePrices) FindBy(_ context.Context, f store.PriceCandleFilter) ([]store.PriceCandle, error) {
	var result []store.PriceCandle
	for _, p := range s.prices {
		if p.Ticker == *f.Ticker && !p.Datetime.Before(*f.FromDate) && p.Datetime.Before(*f.ToDate) {
			result = append(result, p)
		}
	}
	return result, s.err
}
func simpleTime(day, hour, minute int) time.Time {
	return time.Date(2026, 11, day, hour, minute, 0, 0, time.FixedZone("MSK", 10800))
}
func simpleCandle(day, hour, minute int, close float64) store.PriceCandle {
	return store.PriceCandle{Ticker: "A", Timeframe: store.Timeframe1m, Datetime: simpleTime(day, hour, minute), Open: close, High: close, Low: close, Close: close}
}
func simpleFixture(t *testing.T, prices []store.PriceCandle) (*FuturesSimpleTS, *trading_system.FuturesSimpleConfig) {
	t.Helper()
	from, to, expiry, step := simpleTime(1, 0, 0), simpleTime(15, 0, 0), simpleTime(20, 0, 0), 1.0
	cfg := &trading_system.FuturesSimpleConfig{Version: "2", InstrumentType: "test", StartCapital: 1000, AllocationPerPosition: 1, DateFrom: &from, DateTo: &to, MovingAverageType: "ema", MovingAveragePeriod: 2, OpenDealTime: 900, CloseDealTime: 900, IdempotencyKey: []string{"version", "moving_average_type", "moving_average_period", "open_deal_time", "close_deal_time"}}
	securities := simpleSecurities{securities: []*store.Security{{TradeCode: "A", Supertype: string(store.FuturesSecurityType), LastDayOfAppeal: &expiry, PriceStep: &step}}}
	ts := &FuturesSimpleTS{name: trading_system.FuturesSimpleSystemName, config: cfg, securityStore: securities, dealFactory: deals.NewFactory()}
	ts.SetGluedPriceCache(cache.NewGluedPriceCachePool(context.Background(), simplePrices{prices: prices}, securities, gluer.New(), from, to))
	return ts, cfg
}
func simpleReversalPrices() []store.PriceCandle {
	return []store.PriceCandle{simpleCandle(1, 14, 58, 100), simpleCandle(1, 14, 59, 100), simpleCandle(1, 15, 0, 110), simpleCandle(2, 15, 0, 120), simpleCandle(3, 15, 0, 90), simpleCandle(3, 15, 1, 80)}
}
func TestFuturesSimpleReversalAndCapital(t *testing.T) {
	ts, _ := simpleFixture(t, simpleReversalPrices())
	result, key, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, key)
	require.Len(t, result, 2)
	require.Equal(t, store.DealTypeLong, result[0].Type)
	require.Equal(t, int64(9), result[0].Size)
	require.InDelta(t, -180.0, result[0].Profit, 1e-9)
	require.Equal(t, simpleTime(1, 15, 0), result[0].InDate)
	require.Equal(t, simpleTime(3, 15, 0), result[0].OutDate)
	require.Equal(t, store.DealTypeShort, result[1].Type)
	require.Equal(t, int64(9), result[1].Size)
	require.InDelta(t, 90.0, result[1].Profit, 1e-9)
	require.InDelta(t, 90.0, result[0].MFE, 1e-9)
	require.InDelta(t, -180.0, result[0].MAE, 1e-9)
	var metadata map[string]any
	require.NoError(t, json.Unmarshal(result[0].Metadata, &metadata))
	require.InDelta(t, 100.0, metadata["moving_average_value"], 1e-9)
	clone := ts.Clone()
	again, _, err := clone.Execute(context.Background())
	require.NoError(t, err)
	require.Equal(t, result, again)
}
func TestFuturesSimpleTimesWarmupAndMissingMinutes(t *testing.T) {
	t.Run("separate exit ignores direction", func(t *testing.T) {
		prices := []store.PriceCandle{simpleCandle(1, 14, 58, 100), simpleCandle(1, 14, 59, 100), simpleCandle(1, 15, 0, 110), simpleCandle(1, 16, 0, 120), simpleCandle(1, 16, 1, 130)}
		ts, cfg := simpleFixture(t, prices)
		cfg.CloseDealTime = 960
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Len(t, ds, 1)
		require.Equal(t, simpleTime(1, 16, 0), ds[0].OutDate)
	})
	t.Run("missing exit keeps single position", func(t *testing.T) {
		prices := simpleReversalPrices()
		prices = append(prices, simpleCandle(4, 16, 0, 100), simpleCandle(4, 16, 1, 100))
		ts, cfg := simpleFixture(t, prices)
		cfg.CloseDealTime = 960
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Len(t, ds, 1)
		require.Equal(t, simpleTime(1, 15, 0), ds[0].InDate)
		require.Equal(t, simpleTime(4, 16, 0), ds[0].OutDate)
	})
	t.Run("no exact minute or no warmup", func(t *testing.T) {
		for _, n := range []int{2, 750} {
			ts, cfg := simpleFixture(t, []store.PriceCandle{simpleCandle(1, 14, 59, 100), simpleCandle(1, 15, 1, 110)})
			cfg.MovingAveragePeriod = n
			ds, _, err := ts.Execute(context.Background())
			require.NoError(t, err)
			require.Empty(t, ds)
		}
		ts, cfg := simpleFixture(t, simpleReversalPrices())
		cfg.MovingAveragePeriod = 750
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Empty(t, ds, "exact entry minutes cannot trade before full warmup")
	})
	t.Run("current close excluded", func(t *testing.T) {
		ts, cfg := simpleFixture(t, simpleReversalPrices())
		cfg.MovingAveragePeriod = 1
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Len(t, ds, 2)
	})
	t.Run("insufficient reversal capital", func(t *testing.T) {
		prices := simpleReversalPrices()
		prices[4] = simpleCandle(3, 15, 0, 1)
		ts, cfg := simpleFixture(t, prices)
		cfg.AbsoluteCommission = 20
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Len(t, ds, 1)
	})
}
func TestFuturesSimpleInputErrors(t *testing.T) {
	for _, change := range []func([]store.PriceCandle){func(p []store.PriceCandle) { p[1].Close = math.NaN() }, func(p []store.PriceCandle) { p[1].Datetime = p[0].Datetime }, func(p []store.PriceCandle) { p[1].High = 1 }} {
		prices := simpleReversalPrices()
		change(prices)
		ts, _ := simpleFixture(t, prices)
		ds, _, err := ts.Execute(context.Background())
		require.Error(t, err)
		require.Nil(t, ds)
	}
	ts, _ := simpleFixture(t, nil)
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, ds)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err = ts.Execute(ctx)
	require.ErrorIs(t, err, context.Canceled)
	ts.securityStore = simpleSecurities{err: errors.New("store unavailable")}
	_, _, err = ts.Execute(context.Background())
	require.ErrorContains(t, err, "store unavailable")
}

func TestFuturesSimpleRolloverThroughRealCache(t *testing.T) {
	for _, missing := range []bool{false, true} {
		name := "next contract"
		if missing {
			name = "missing next prices"
		}
		t.Run(name, func(t *testing.T) {
			prices := []store.PriceCandle{simpleCandle(1, 14, 58, 100), simpleCandle(1, 14, 59, 100), simpleCandle(1, 15, 0, 110), simpleCandle(2, 15, 0, 120), simpleCandle(3, 15, 0, 999)}
			if !missing {
				for i, v := range []float64{50, 50, 60, 70} {
					p := simpleCandle(3, 14, 58+i, v)
					p.Ticker = "B"
					prices = append(prices, p)
				}
			}
			ts, cfg := simpleFixture(t, prices)
			expiryA, expiryB, step := simpleTime(4, 0, 0), simpleTime(10, 0, 0), 1.0
			securities := simpleSecurities{securities: []*store.Security{{TradeCode: "A", Supertype: string(store.FuturesSecurityType), PriceStep: &step, LastDayOfAppeal: &expiryA}, {TradeCode: "B", Supertype: string(store.FuturesSecurityType), PriceStep: &step, LastDayOfAppeal: &expiryB}}}
			ts.securityStore = securities
			standard := cache.NewGluedPriceCachePool(context.Background(), simplePrices{prices: prices}, securities, gluer.New(), *cfg.DateFrom, *cfg.DateTo)
			ts.SetGluedPriceCache(standard)
			// Выбор политики теперь происходит после ApplyConfig, при Execute.
			require.Same(t, standard, ts.gluedPriceCache)
			require.NotSame(t, standard, ts.gluedPriceCache.ForFuturesSimple(true, *cfg.DateFrom, *cfg.DateTo))
			ds, _, err := ts.Execute(context.Background())
			require.NoError(t, err)
			if missing {
				require.Len(t, ds, 1)
			} else {
				require.Len(t, ds, 2)
				require.Equal(t, "B", ds[1].Ticker)
				require.InDelta(t, 60.0, ds[1].InPrice, 1e-9)
			}
			require.Equal(t, "A", ds[0].Ticker)
			require.Equal(t, simpleTime(2, 15, 0), ds[0].OutDate)
			require.InDelta(t, 120.0, ds[0].OutPrice, 1e-9)
		})
	}
}

func TestFuturesSimpleValidationAndIdentity(t *testing.T) {
	ts, cfg := simpleFixture(t, simpleReversalPrices())
	original := cfg.Clone()
	for _, change := range []func(*trading_system.FuturesSimpleConfig){
		func(c *trading_system.FuturesSimpleConfig) { c.Version = "1" }, func(c *trading_system.FuturesSimpleConfig) { c.MovingAverageType = "other" }, func(c *trading_system.FuturesSimpleConfig) { c.MovingAveragePeriod = 0 },
		func(c *trading_system.FuturesSimpleConfig) { c.OpenDealTime = -1 }, func(c *trading_system.FuturesSimpleConfig) { c.CloseDealTime = 1440 }, func(c *trading_system.FuturesSimpleConfig) { c.DateTo = c.DateFrom },
		func(c *trading_system.FuturesSimpleConfig) { c.StartCapital = math.Inf(1) }, func(c *trading_system.FuturesSimpleConfig) { c.AllocationPerPosition = 0 }, func(c *trading_system.FuturesSimpleConfig) { c.AbsoluteCommission = -1 }, func(c *trading_system.FuturesSimpleConfig) { c.LongThreshold = 0.1 },
	} {
		bad := original.Clone()
		change(bad)
		require.Error(t, bad.Validate())
		require.Error(t, ts.ApplyConfig(bad))
		_, _, err := bad.GenerateKey()
		require.Error(t, err)
	}
	a, _, err := original.GenerateKey()
	require.NoError(t, err)
	changed := original.Clone()
	changed.MovingAverageType = "sma"
	b, _, err := changed.GenerateKey()
	require.NoError(t, err)
	require.NotEqual(t, a, b)
	for _, minute := range []int{0, 1439} {
		valid := original.Clone()
		valid.OpenDealTime = minute
		valid.CloseDealTime = minute
		require.NoError(t, valid.Validate())
	}
}

func TestFuturesSimpleCausalityCommissionAndShort(t *testing.T) {
	t.Run("future does not change completed trade", func(t *testing.T) {
		ts, _ := simpleFixture(t, simpleReversalPrices())
		before, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		prices := simpleReversalPrices()
		prices[5] = simpleCandle(3, 15, 1, 70)
		changed, _ := simpleFixture(t, prices)
		after, _, err := changed.Execute(context.Background())
		require.NoError(t, err)
		require.Equal(t, before[0], after[0])
		require.NotEqual(t, before[1].Profit, after[1].Profit)
	})
	t.Run("commission changes reversal size", func(t *testing.T) {
		ts, cfg := simpleFixture(t, simpleReversalPrices())
		cfg.AbsoluteCommission = 2
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Len(t, ds, 2)
		require.InDelta(t, 18.0, ds[0].Commission, 1e-9)
		require.InDelta(t, -198.0, ds[0].Profit, 1e-9)
		require.Equal(t, int64(8), ds[1].Size)
	})
	t.Run("short symmetry", func(t *testing.T) {
		prices := simpleReversalPrices()
		prices[2] = simpleCandle(1, 15, 0, 90)
		prices[3] = simpleCandle(2, 15, 0, 80)
		prices[4] = simpleCandle(3, 15, 0, 110)
		prices[5] = simpleCandle(3, 15, 1, 120)
		ts, _ := simpleFixture(t, prices)
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Len(t, ds, 2)
		require.Equal(t, store.DealTypeShort, ds[0].Type)
		require.Equal(t, store.DealTypeLong, ds[1].Type)
		require.InDelta(t, -220.0, ds[0].Profit, 1e-9)
		require.Equal(t, int64(7), ds[1].Size)
	})
	t.Run("equal price retains position", func(t *testing.T) {
		prices := simpleReversalPrices()
		prices[3] = simpleCandle(2, 15, 0, 110)
		ts, cfg := simpleFixture(t, prices)
		cfg.MovingAveragePeriod = 1
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Len(t, ds, 2)
		require.Equal(t, simpleTime(3, 15, 0), ds[0].OutDate)
	})
	t.Run("overnight separate times", func(t *testing.T) {
		prices := []store.PriceCandle{simpleCandle(1, 14, 58, 100), simpleCandle(1, 14, 59, 100), simpleCandle(1, 15, 0, 110), simpleCandle(2, 10, 0, 120), simpleCandle(2, 10, 1, 100)}
		ts, cfg := simpleFixture(t, prices)
		cfg.CloseDealTime = 600
		ds, _, err := ts.Execute(context.Background())
		require.NoError(t, err)
		require.Len(t, ds, 1)
		require.Equal(t, simpleTime(2, 10, 0), ds[0].OutDate)
	})
}

func TestFuturesSimpleConcurrentClones(t *testing.T) {
	ts, _ := simpleFixture(t, simpleReversalPrices())
	expected, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	results := make(chan error, 8)
	for i := 0; i < 8; i++ {
		clone := ts.Clone()
		go func() {
			ds, _, err := clone.Execute(context.Background())
			if err == nil && (len(ds) != 2 || ds[0].Profit != expected[0].Profit || ds[1].Profit != expected[1].Profit) {
				err = errors.New("clone result differs")
			}
			results <- err
		}()
	}
	for i := 0; i < 8; i++ {
		require.NoError(t, <-results)
	}
}

func TestFuturesSimpleFactoryErrorDiscardsPartialResult(t *testing.T) {
	ts, _ := simpleFixture(t, simpleReversalPrices())
	ctrl := gomock.NewController(t)
	factory := dealmocks.NewMockDealFactory(ctrl)
	ts.dealFactory = factory
	factory.EXPECT().Clone().Return(factory)
	factory.EXPECT().Reset().Return(factory).AnyTimes()
	factory.EXPECT().WithAbsoluteCommission(gomock.Any()).Return(factory).AnyTimes()
	factory.EXPECT().WithInPrice(gomock.Any()).Return(factory).AnyTimes()
	factory.EXPECT().WithOutPrice(gomock.Any()).Return(factory).AnyTimes()
	factory.EXPECT().WithPositionPrices(gomock.Any()).Return(factory).AnyTimes()
	factory.EXPECT().WithBars(gomock.Any()).Return(factory).AnyTimes()
	factory.EXPECT().WithSize(gomock.Any()).Return(factory).AnyTimes()
	factory.EXPECT().WithSecurity(gomock.Any()).Return(factory).AnyTimes()
	factory.EXPECT().WithMetadata(gomock.Any()).Return(factory).AnyTimes()
	failure := errors.New("factory failed after first close")
	gomock.InOrder(factory.EXPECT().MakeDeal(gomock.Any(), gomock.Any()).Return(&store.Deal{Profit: 1}, nil), factory.EXPECT().MakeDeal(gomock.Any(), gomock.Any()).Return(nil, failure))
	ds, key, err := ts.Execute(context.Background())
	require.ErrorIs(t, err, failure)
	require.Nil(t, ds)
	require.Empty(t, key)
}

type simpleIdentitySpy struct {
	*store.ExecutionStore
	calls int
}

func (s *simpleIdentitySpy) GetExecutionByIdentity(context.Context, string, string, string) (*store.TradingSystemExecution, error) {
	s.calls++
	return &store.TradingSystemExecution{}, nil
}
func TestFuturesSimpleExecutorBoundary(t *testing.T) {
	ts, cfg := simpleFixture(t, simpleReversalPrices())
	rate := 0.15
	cfg.RiskFreeRate = &rate
	executor := trading_system.NewTradingSystemExecutor(nil, nil, nil, nil, nil)
	result, err := executor.Execute(context.Background(), ts)
	require.NoError(t, err)
	require.Len(t, result.Deals, 2)
	require.False(t, result.IsSkipped)
	spy := &simpleIdentitySpy{}
	executor = trading_system.NewTradingSystemExecutor(spy, nil, nil, nil, nil)
	cfg.EnableSavingExecution = true
	cfg.Version = "1"
	result, err = executor.Execute(context.Background(), ts)
	require.Error(t, err)
	require.Nil(t, result)
	require.Zero(t, spy.calls, "legacy config must fail before identity lookup")
}

func TestFuturesSimpleTimeRepresentationAndRange(t *testing.T) {
	original := simpleReversalPrices()
	ts, _ := simpleFixture(t, original)
	expected, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	converted := append([]store.PriceCandle(nil), original...)
	for i := range converted {
		converted[i].Datetime = converted[i].Datetime.In(time.UTC)
	}
	utc, _ := simpleFixture(t, converted)
	actual, _, err := utc.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, actual, len(expected))
	for i := range actual {
		require.True(t, expected[i].InDate.Equal(actual[i].InDate))
		require.True(t, expected[i].OutDate.Equal(actual[i].OutDate))
		require.InDelta(t, expected[i].Profit, actual[i].Profit, 1e-9)
	}
	ts, cfg := simpleFixture(t, original)
	from := simpleTime(2, 0, 0)
	cfg.DateFrom = &from
	actual, _, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, actual, "bars before DateFrom cannot warm up the average")
	seconds := append([]store.PriceCandle(nil), original...)
	for i := range seconds {
		seconds[i].Datetime = seconds[i].Datetime.Add(13 * time.Second)
	}
	ts, _ = simpleFixture(t, seconds)
	actual, _, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, actual, len(expected))
	for i := range actual {
		require.Equal(t, expected[i].InDate.Add(13*time.Second), actual[i].InDate)
		require.InDelta(t, expected[i].Profit, actual[i].Profit, 1e-9)
	}
}

func TestFuturesSimpleAverageTypeChangesTrades(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 14, 57, 100), simpleCandle(1, 14, 58, 200), simpleCandle(1, 14, 59, 300), simpleCandle(1, 15, 0, 300), simpleCandle(2, 15, 0, 260), simpleCandle(2, 15, 1, 250)}
	ts, cfg := simpleFixture(t, prices)
	cfg.MovingAveragePeriod = 3
	ema, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ema, 1)
	cfg.MovingAverageType = "sma"
	sma, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, sma, 2)
	require.Equal(t, store.DealTypeShort, sma[1].Type)
}

func TestFuturesSimpleInvalidSourceMetadata(t *testing.T) {
	for _, change := range []func(*store.Security){
		func(s *store.Security) { s.PriceStep = nil }, func(s *store.Security) { v := 0.0; s.PriceStep = &v },
		func(s *store.Security) { v := math.NaN(); s.PriceStep = &v }, func(s *store.Security) { s.LastDayOfAppeal = nil },
		func(s *store.Security) { s.TradeCode = "" },
	} {
		ts, _ := simpleFixture(t, simpleReversalPrices())
		sec := ts.securityStore.(simpleSecurities)
		change(sec.securities[0])
		ds, _, err := ts.Execute(context.Background())
		require.Error(t, err)
		require.Nil(t, ds)
	}
	ts, cfg := simpleFixture(t, simpleReversalPrices())
	sec := ts.securityStore.(simpleSecurities)
	want := errors.New("price store unavailable")
	ts.SetGluedPriceCache(cache.NewGluedPriceCachePool(context.Background(), simplePrices{err: want}, sec, gluer.New(), *cfg.DateFrom, *cfg.DateTo))
	ds, _, err := ts.Execute(context.Background())
	require.ErrorIs(t, err, want)
	require.Nil(t, ds)
}

func TestFuturesSimpleTwoReversals(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 14, 59, 100)}
	for i, close := range []float64{110, 120, 90, 80, 100} {
		prices = append(prices, simpleCandle(i+1, 15, 0, close))
	}
	prices = append(prices, simpleCandle(5, 15, 1, 105))
	ts, cfg := simpleFixture(t, prices)
	cfg.MovingAveragePeriod = 1
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 3)
	for i, want := range []struct {
		in, out int
		kind    store.DealType
		size    int64
		profit  float64
	}{{1, 3, store.DealTypeLong, 9, -180}, {3, 5, store.DealTypeShort, 9, -90}, {5, 5, store.DealTypeLong, 7, 35}} {
		require.Equal(t, want.kind, ds[i].Type)
		require.Equal(t, simpleTime(want.in, 15, 0), ds[i].InDate)
		out := simpleTime(want.out, 15, 0)
		if i == 2 {
			out = out.Add(time.Minute)
		}
		require.Equal(t, out, ds[i].OutDate)
		require.Equal(t, want.size, ds[i].Size)
		require.InDelta(t, want.profit, ds[i].Profit, 1e-9)
		require.Zero(t, ds[i].Commission)
		require.Zero(t, ds[i].Slippage)
	}
}

func TestFuturesSimpleBoundaryTimesAndDateTo(t *testing.T) {
	for _, minute := range []int{0, 1439} {
		t.Run(simpleTime(2, minute/60, minute%60).Format("15:04"), func(t *testing.T) {
			entry := simpleCandle(2, minute/60, minute%60, 110)
			previous := entry
			previous.Datetime = entry.Datetime.Add(-time.Minute)
			previous.Open, previous.High, previous.Low, previous.Close = 100, 100, 100, 100
			exit := entry
			exit.Datetime = entry.Datetime.Add(time.Minute)
			after := exit
			after.Datetime = exit.Datetime.Add(time.Minute)
			after.Open, after.High, after.Low, after.Close = 999, 999, 999, 999
			ts, cfg := simpleFixture(t, []store.PriceCandle{previous, entry, exit, after})
			cfg.OpenDealTime, cfg.CloseDealTime = minute, minute
			cfg.MovingAveragePeriod = 1
			cfg.DateTo = &after.Datetime
			ds, _, err := ts.Execute(context.Background())
			require.NoError(t, err)
			require.Len(t, ds, 1)
			require.Equal(t, entry.Datetime, ds[0].InDate)
			require.Equal(t, exit.Datetime, ds[0].OutDate)
			require.InDelta(t, 110.0, ds[0].OutPrice, 1e-9)
		})
	}
}

func TestFuturesSimpleCalendarBoundaryAndNearestContract(t *testing.T) {
	for _, next := range []string{"available", "missing prices", "missing contract"} {
		t.Run(next, func(t *testing.T) {
			// D−1 — воскресенье 2026-11-08: A завершается в пятницу,
			// граница остаётся в 00:00 МСК независимо от часа LastDayOfAppeal.
			prices := []store.PriceCandle{simpleCandle(6, 14, 58, 100), simpleCandle(6, 14, 59, 100), simpleCandle(6, 15, 0, 110), simpleCandle(6, 23, 59, 120), simpleCandle(8, 0, 0, 999)}
			expiryA, expiryB, expiryC, step := simpleTime(9, 18, 30), simpleTime(12, 0, 0), simpleTime(20, 0, 0), 1.0
			securities := simpleSecurities{securities: []*store.Security{{TradeCode: "A", Supertype: string(store.FuturesSecurityType), PriceStep: &step, LastDayOfAppeal: &expiryA}}}
			if next != "missing contract" {
				securities.securities = append(securities.securities,
					&store.Security{TradeCode: "C", Supertype: string(store.FuturesSecurityType), PriceStep: &step, LastDayOfAppeal: &expiryC},
					&store.Security{TradeCode: "B", Supertype: string(store.FuturesSecurityType), PriceStep: &step, LastDayOfAppeal: &expiryB})
				for i, close := range []float64{50, 50, 60, 70} {
					p := simpleCandle(9, 14, 58+i, close)
					p.Ticker = "C"
					prices = append(prices, p)
					if next == "available" {
						p.Ticker = "B"
						prices = append(prices, p)
					}
				}
				before := simpleCandle(6, 15, 0, 1000)
				before.Ticker = "B"
				prices = append([]store.PriceCandle{before}, prices...)
			}
			ts, cfg := simpleFixture(t, prices)
			ts.securityStore = securities
			ts.SetGluedPriceCache(cache.NewGluedPriceCachePool(context.Background(), simplePrices{prices: prices}, securities, gluer.New(), *cfg.DateFrom, *cfg.DateTo))
			ds, _, err := ts.Execute(context.Background())
			require.NoError(t, err)
			count := 1
			if next == "available" {
				count = 2
				require.Len(t, ds, count)
				require.Equal(t, "B", ds[1].Ticker)
				require.Equal(t, simpleTime(9, 15, 0), ds[1].InDate)
				require.InDelta(t, 60.0, ds[1].InPrice, 1e-9)
			}
			require.Len(t, ds, count)
			require.Equal(t, "A", ds[0].Ticker)
			require.Equal(t, simpleTime(6, 23, 59), ds[0].OutDate)
			require.InDelta(t, 120.0, ds[0].OutPrice, 1e-9)
			require.InDelta(t, 90.0, ds[0].Profit, 1e-9)
		})
	}
}

// ma_reversal сохраняет запланированный вход, несмотря на внутридневные пересечения.
func TestMAReversalIgnoresIntradayCrossing(t *testing.T) {
	prices := []store.PriceCandle{simpleCandle(1, 9, 58, 100), simpleCandle(1, 9, 59, 100), simpleCandle(1, 10, 0, 110), simpleCandle(1, 10, 5, 90), simpleCandle(1, 11, 0, 80), simpleCandle(1, 11, 1, 80)}
	ts, cfg := simpleFixture(t, prices)
	cfg.MovingAverageType = "sma"
	cfg.OpenDealTime = 600
	cfg.CloseDealTime = 660
	cfg.AbsoluteCommission = 1
	require.NoError(t, ts.ApplyConfig(cfg))
	ds, _, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Len(t, ds, 1)
	require.Equal(t, store.DealTypeLong, ds[0].Type)
	require.Equal(t, prices[2].Datetime, ds[0].InDate)
	require.Equal(t, prices[4].Datetime, ds[0].OutDate)
	require.InDelta(t, -279, ds[0].Profit, 1e-9)
}
