package trading_system

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

var (
	_ MetricsConfigSource     = (*SimpleConfig)(nil)
	_ MetricsConfigSource     = (*MomentumConfig)(nil)
	_ MetricsConfigSource     = (*DivFarmingConfig)(nil)
	_ MetricsConfigSource     = (*DivFarmingLongConfig)(nil)
	_ MetricsConfigSource     = (*DivFarmingMomentumConfig)(nil)
	_ MetricsConfigSource     = (*FuturesUniversalClassicConfig)(nil)
	_ MetricsConfigSource     = (*FuturesRTCConfig)(nil)
	_ MetricsConfigSource     = (*FundIndexConfig)(nil)
	_ MetricsConfigSource     = (*TrendCheckConfig)(nil)
	_ MetricsConfigSource     = (*SimpleTrendConfig)(nil)
	_ MetricsConfigSource     = (*FilteredTrendV1Config)(nil)
	_ IdempotencyKeyRetriever = (*SimpleConfig)(nil)
	_ IdempotencyKeyRetriever = (*MomentumConfig)(nil)
	_ IdempotencyKeyRetriever = (*DivFarmingConfig)(nil)
	_ IdempotencyKeyRetriever = (*DivFarmingLongConfig)(nil)
	_ IdempotencyKeyRetriever = (*DivFarmingMomentumConfig)(nil)
	_ IdempotencyKeyRetriever = (*FuturesUniversalClassicConfig)(nil)
	_ IdempotencyKeyRetriever = (*FuturesRTCConfig)(nil)
	_ IdempotencyKeyRetriever = (*FundIndexConfig)(nil)
	_ IdempotencyKeyRetriever = (*TrendCheckConfig)(nil)
	_ IdempotencyKeyRetriever = (*SimpleTrendConfig)(nil)
	_ IdempotencyKeyRetriever = (*FilteredTrendV1Config)(nil)
)

func TestAdaptMetricsConfigSupportsAllTradingSystemConfigs(t *testing.T) {
	zero, capital := 0.0, 100_000.0
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 5)
	dateFrom, dateTo := from, to
	tests := []struct {
		name   string
		config MetricsConfigSource
	}{
		{name: "simple", config: &SimpleConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: &dateFrom, DateTo: &dateTo}},
		{name: "momentum", config: &MomentumConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: &dateFrom, DateTo: &dateTo}},
		{name: "div farming", config: &DivFarmingConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: from, DateTo: to}},
		{name: "div farming long", config: (*DivFarmingLongConfig)(&DivFarmingConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: from, DateTo: to})},
		{name: "div farming momentum", config: (*DivFarmingMomentumConfig)(&DivFarmingConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: from, DateTo: to})},
		{name: "futures simple", config: &FuturesUniversalClassicConfig{RiskFreeRate: &zero, StartCapital: capital, DateFrom: &dateFrom, DateTo: &dateTo}},
		{name: "futures rtc", config: (*FuturesRTCConfig)(&FuturesUniversalClassicConfig{RiskFreeRate: &zero, StartCapital: capital, DateFrom: &dateFrom, DateTo: &dateTo})},
		{name: "fund index", config: &FundIndexConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: &dateFrom, DateTo: &dateTo}},
		{name: "trend check", config: &TrendCheckConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: &dateFrom, DateTo: &dateTo}},
		{name: "simple trend", config: (*SimpleTrendConfig)(&TrendCheckConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: &dateFrom, DateTo: &dateTo})},
		{name: "filtered trend v1", config: (*FilteredTrendV1Config)(&TrendCheckConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: &dateFrom, DateTo: &dateTo})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := AdaptMetricsConfig(tt.config)
			require.NoError(t, err)
			require.Equal(t, "t67-v1", string(context.Version))
			require.NotNil(t, context.RiskFreeRate)
			require.Zero(t, *context.RiskFreeRate)
			for _, invalid := range []*float64{nil, floatPointer(math.NaN()), floatPointer(math.Inf(1)), floatPointer(math.Inf(-1)), floatPointer(-1), floatPointer(-1.1)} {
				setConfigRate(tt.config, invalid)
				_, err := AdaptMetricsConfig(tt.config)
				require.Error(t, err)
			}
		})
	}
}

func TestAdaptMetricsConfigRejectsMissingAndInvalidRates(t *testing.T) {
	tests := []struct {
		name string
		rate *float64
	}{
		{name: "missing"},
		{name: "minus one", rate: floatPointer(-1)},
		{name: "below minus one", rate: floatPointer(-1.1)},
		{name: "nan", rate: floatPointer(math.NaN())},
		{name: "positive infinity", rate: floatPointer(math.Inf(1))},
		{name: "negative infinity", rate: floatPointer(math.Inf(-1))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := AdaptMetricsConfig(&SimpleConfig{RiskFreeRate: tt.rate})
			require.Error(t, err)
		})
	}
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	_, err := AdaptMetricsConfig(&SimpleConfig{RiskFreeRate: floatPointer(0), StartCapital: floatPointer(100), DateFrom: &from, DateTo: &to})
	require.NoError(t, err)
}

func TestComputeResultFingerprintIncludesEffectiveContextAndInputs(t *testing.T) {
	zero, capital := 0.0, 1000.0
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 2)
	cfg := &SimpleConfig{RiskFreeRate: &zero, StartCapital: &capital, DateFrom: &from, DateTo: &to}
	metricContext, err := AdaptMetricsConfig(cfg)
	require.NoError(t, err)
	metricContext.Calendar = &store.MetricCalendar{Dates: []time.Time{from, to}, Source: "trading_dates"}
	params := map[string]interface{}{"risk_free_rate": 0.0, "metrics_contract_version": "t67-v1"}
	input := &store.TradingSystemExecution{ID: "source-1", TSName: "source", IdempotencyKey: "source-key", ResultFingerprint: "source-fp", Parameters: map[string]interface{}{"version": "v1"}}
	first, err := ComputeResultFingerprint(cfg, params, metricContext, []*store.TradingSystemExecution{input})
	require.NoError(t, err)
	second, err := ComputeResultFingerprint(cfg, map[string]interface{}{"metrics_contract_version": "t67-v1", "risk_free_rate": 0.0}, metricContext, []*store.TradingSystemExecution{input})
	require.NoError(t, err)
	require.Equal(t, first, second, "map insertion order must not change the digest")

	changedRate := metricContext
	changedRate.RiskFreeRate = floatPointer(0.15)
	otherRate, err := ComputeResultFingerprint(cfg, params, changedRate, []*store.TradingSystemExecution{input})
	require.NoError(t, err)
	require.NotEqual(t, first, otherRate)
	changedSource := *input
	changedSource.ResultFingerprint = "another-source-result"
	otherSource, err := ComputeResultFingerprint(cfg, params, metricContext, []*store.TradingSystemExecution{&changedSource})
	require.NoError(t, err)
	require.NotEqual(t, first, otherSource)
	for name, change := range map[string]func(*ReportMetricContext){
		"version": func(c *ReportMetricContext) { c.Version = "next" },
		"capital": func(c *ReportMetricContext) { c.StartCapital = floatPointer(2000) },
		"from":    func(c *ReportMetricContext) { date := from.Add(time.Hour); c.From = &date },
		"to":      func(c *ReportMetricContext) { date := to.Add(time.Hour); c.To = &date },
	} {
		t.Run(name, func(t *testing.T) {
			changed := metricContext
			change(&changed)
			digest, err := ComputeResultFingerprint(cfg, params, changed, []*store.TradingSystemExecution{input})
			require.NoError(t, err)
			require.NotEqual(t, first, digest)
		})
	}
	otherID := *input
	otherID.ID = "source-2"
	digest, err := ComputeResultFingerprint(cfg, params, metricContext, []*store.TradingSystemExecution{&otherID})
	require.NoError(t, err)
	require.NotEqual(t, first, digest)
	changedConfig := *cfg
	changedConfig.Size = 100
	digest, err = ComputeResultFingerprint(&changedConfig, params, metricContext, []*store.TradingSystemExecution{input})
	require.NoError(t, err)
	require.NotEqual(t, first, digest, "поле вне GenerateKey влияет на identity")
	metadataOnly := *cfg
	metadataOnly.EnableSavingExecution = true
	metadataOnly.EnableSavingDeals = true
	metadataOnly.IdempotencyKey = []string{"label"}
	changedSnapshot := metricContext
	changedSnapshot.Calendar = nil
	changedSnapshot.FactsPersisted = true
	changedSnapshot.InputOrderPersisted = true
	digest, err = ComputeResultFingerprint(&metadataOnly, map[string]interface{}{"label": "different"}, changedSnapshot, []*store.TradingSystemExecution{input})
	require.NoError(t, err)
	require.Equal(t, first, digest)
	zone := time.FixedZone("UTC+3", 3*60*60)
	localFrom, localTo := from.In(zone), to.In(zone)
	localConfig := *cfg
	localConfig.DateFrom = &localFrom
	localConfig.DateTo = &localTo
	localContext := metricContext
	localContext.From = &localFrom
	localContext.To = &localTo
	digest, err = ComputeResultFingerprint(&localConfig, params, localContext, []*store.TradingSystemExecution{input})
	require.NoError(t, err)
	require.Equal(t, first, digest)
}

func TestAdaptMetricsConfigSnapshotsInputs(t *testing.T) {
	rate, capital := 0.1, 10.0
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	config := &SimpleConfig{RiskFreeRate: &rate, StartCapital: &capital, DateFrom: &from, DateTo: &to}
	context, err := AdaptMetricsConfig(config)
	require.NoError(t, err)
	rate, capital = 0.2, 20
	from = from.AddDate(1, 0, 0)
	require.Equal(t, 0.1, *context.RiskFreeRate)
	require.Equal(t, 10.0, *context.StartCapital)
	require.Equal(t, 2026, context.From.Year())
}

func TestAdaptMetricsConfigRejectsInvalidCapitalAndDates(t *testing.T) {
	rate := 0.0
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	tests := []struct {
		name    string
		capital float64
		from    *time.Time
		to      *time.Time
	}{
		{name: "zero capital", capital: 0, from: &from, to: &to},
		{name: "negative capital", capital: -1, from: &from, to: &to},
		{name: "nan capital", capital: math.NaN(), from: &from, to: &to},
		{name: "infinite capital", capital: math.Inf(1), from: &from, to: &to},
		{name: "missing from", capital: 10, to: &to},
		{name: "missing to", capital: 10, from: &from},
		{name: "equal dates", capital: 10, from: &from, to: &from},
		{name: "reversed dates", capital: 10, from: &to, to: &from},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := AdaptMetricsConfig(&SimpleConfig{RiskFreeRate: &rate, StartCapital: &tt.capital, DateFrom: tt.from, DateTo: tt.to})
			require.Error(t, err)
		})
	}
}

func TestGetIdempotencyKeyCallsGeneratorBeforeAddingMetricsParams(t *testing.T) {
	rate, capital := 0.0, 10.0
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	config := &metricsKeyConfig{
		values: MetricsConfigValues{RiskFreeRate: &rate, StartCapital: &capital, From: &from, To: &to},
	}
	key, params, err := getIdempotencyKey(config)
	require.NoError(t, err)
	require.Equal(t, "user-key", key)
	require.Equal(t, 1, config.calls)
	require.Equal(t, 0.0, params["risk_free_rate"])
	require.Equal(t, "t67-v1", params["metrics_contract_version"])
}

func TestGetIdempotencyKeyRejectsSupportedConfigWithoutGenerator(t *testing.T) {
	rate, capital := 0.0, 10.0
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	config := metricsOnlyConfig{values: MetricsConfigValues{RiskFreeRate: &rate, StartCapital: &capital, From: &from, To: &to}}
	_, _, err := getIdempotencyKey(config)
	require.Error(t, err)
}

func TestNewConfigGenerateKeyAndParameters(t *testing.T) {
	rate, capital := 0.0, 100.0
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	simple := &SimpleConfig{Size: 25, IdempotencyKey: []string{"size"}, RiskFreeRate: &rate, StartCapital: &capital, DateFrom: &from, DateTo: &to}
	key, params, err := simple.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, "size=25", key)
	require.Equal(t, int64(25), params["size"])

	key, params, err = getIdempotencyKey(simple)
	require.NoError(t, err)
	require.Equal(t, "size=25", key)
	require.Equal(t, int64(25), params["size"])
	require.Equal(t, 0.0, params["risk_free_rate"])
	require.Equal(t, "t67-v1", params["metrics_contract_version"])

	momentum := &MomentumConfig{TopN: 7, IdempotencyKey: []string{"top_n"}}
	key, params, err = momentum.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, "top_n=7", key)
	require.Equal(t, int64(7), params["top_n"])
}

func TestMetricRateSurvivesConfigClone(t *testing.T) {
	rate := 0.125
	tests := []struct {
		name  string
		clone func() *float64
	}{
		{name: "futures simple", clone: func() *float64 { return (&FuturesUniversalClassicConfig{RiskFreeRate: &rate}).Clone().RiskFreeRate }},
		{name: "fund index", clone: func() *float64 { return (&FundIndexConfig{RiskFreeRate: &rate}).Clone().RiskFreeRate }},
		{name: "trend check", clone: func() *float64 { return (&TrendCheckConfig{RiskFreeRate: &rate}).Clone().RiskFreeRate }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cloned := tt.clone()
			require.NotNil(t, cloned)
			require.Equal(t, rate, *cloned)
		})
	}
}

type metricsKeyConfig struct {
	values MetricsConfigValues
	calls  int
}

func (c *metricsKeyConfig) ReportMetricsConfig() MetricsConfigValues { return c.values }
func (c *metricsKeyConfig) GenerateKey() (string, map[string]interface{}, error) {
	c.calls++
	return "user-key", nil, nil
}

type metricsOnlyConfig struct{ values MetricsConfigValues }

func (c metricsOnlyConfig) ReportMetricsConfig() MetricsConfigValues { return c.values }

func floatPointer(value float64) *float64 { return &value }

func setConfigRate(config MetricsConfigSource, rate *float64) {
	field := reflect.ValueOf(config).Elem().FieldByName("RiskFreeRate")
	field.Set(reflect.ValueOf(rate))
}
