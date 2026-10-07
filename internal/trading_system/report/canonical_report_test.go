package report

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

func TestT67CanonicalReport(t *testing.T) {
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	calendar := []time.Time{from, from.AddDate(0, 0, 1), from.AddDate(0, 0, 2)}
	list := []*deals.Deal{
		{InDate: from, OutDate: from, Profit: -10, ProfitRel: -.1},
		{InDate: calendar[1], OutDate: calendar[2], Profit: 18, ProfitRel: .2},
	}
	gen := NewReportGenerator(nil)
	rate := 0.0
	cfg := &GeneralReportConfig{RiskFreeRate: &rate, DealList: list, StartCapital: 100, From: from, To: from.AddDate(1, 0, 0), TradingDates: calendar}
	data, err := gen.generateGeneralReport(cfg)
	require.NoError(t, err)
	require.NotNil(t, data.SharpeRatio)
	require.InDelta(t, math.Sqrt(12), *data.SharpeRatio, 1e-12)
	require.InDelta(t, math.Sqrt(84), *data.SortinoRatio, 1e-12)
	require.InDelta(t, .08, *data.ProfitPercent, 1e-12)
	require.InDelta(t, .8, *data.CalmarRatio, 1e-12)
	require.Equal(t, 1.5, *data.AvgBars)
	require.Equal(t, 1.5, *data.MedianBars)
	require.Equal(t, 0, *data.BreakEvenCount)
	require.Equal(t, 1.8, *data.PayoffRatio)
	require.Nil(t, data.StdNegativeDev)
	require.Equal(t, "insufficient_samples", data.UnavailableReasons["std_negative_dev"])
	require.Equal(t, from, list[0].OutDate, "calculation must not reorder caller facts")
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"std_negative_dev":null`)
	require.NotContains(t, string(raw), "math_expectation")
	require.NotContains(t, string(raw), "win_rate")
	capital, err := gen.generateCapitalReport(&CapitalReportConfig{DealList: list, StartCapital: 100, From: cfg.From, To: cfg.To, TradingDates: calendar})
	require.NoError(t, err)
	require.Len(t, capital.CapitalCurve, 3)
	require.InDelta(t, -.1, *capital.CapitalCurve[0].ProfitPercent, 1e-12)
	require.Equal(t, 0.0, *capital.CapitalCurve[1].ProfitPercent)
	require.InDelta(t, .2, *capital.CapitalCurve[2].ProfitPercent, 1e-12)
	require.Equal(t, "-10,000%", capitalReportToRaw(capital)[1][3])
	require.Equal(t, "N/A", formatNullableFloat(data.StdNegativeDev))
}

func TestT67EmptyReportAndInvalidEquity(t *testing.T) {
	gen := NewReportGenerator(nil)
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	rate := 0.0
	cfg := &GeneralReportConfig{RiskFreeRate: &rate, StartCapital: 100, From: from, To: from.AddDate(1, 0, 0), TradingDates: []time.Time{from, from.AddDate(0, 0, 1)}}
	data, err := gen.generateGeneralReport(cfg)
	require.NoError(t, err)
	require.Equal(t, 0, *data.DealCount)
	require.Equal(t, 0.0, *data.TotalProfit)
	require.Equal(t, 0.0, *data.StdDev)
	require.Nil(t, data.SharpeRatio)
	require.Nil(t, data.AvgProfit)
	require.Nil(t, data.PayoffRatio)
	require.Nil(t, data.AvgBars)
	require.Nil(t, data.WinPercent)
	require.Nil(t, data.MaxDrawdownDate)
	require.Equal(t, "zero_denominator", data.UnavailableReasons["sharpe_ratio"])
	capital, err := gen.generateCapitalReport(&CapitalReportConfig{StartCapital: 100, From: cfg.From, To: cfg.To, TradingDates: cfg.TradingDates})
	require.NoError(t, err)
	require.Len(t, capital.CapitalCurve, 2)
	require.Equal(t, 100.0, capital.CapitalCurve[0].Capital)
	cfg.DealList = []*deals.Deal{{InDate: from, OutDate: from, Profit: -100}}
	data, err = gen.generateGeneralReport(cfg)
	require.NoError(t, err)
	require.Nil(t, data.StdDev)
	require.Equal(t, "invalid_equity", data.UnavailableReasons["std_dev"])
	require.Equal(t, -1.0, *data.AnnualReturn)
	cfg.TradingDates = nil
	_, err = gen.generateGeneralReport(cfg)
	require.Error(t, err, "missing calendar cannot fall back to deal dates")
}

func TestT67CSVFractionAndNullablePresentation(t *testing.T) {
	require.Equal(t, ": +1,000%, -2,000%", formatDailyPercentSlice([]float64{1, -2}, 100))
	require.Equal(t, "N/A", formatDailyPercentSlice([]float64{1}, 0))
	require.InDelta(t, .105, parsePercent("+10,500%"), 1e-12)
	zero := 0.0
	require.Equal(t, "0,000%", formatNullablePercent(&zero))
	require.Equal(t, "N/A", formatNullablePercent(nil))
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	input := []*deals.Deal{{InDate: from.AddDate(0, 0, 1), InPrice: 100, ProfitRel: .01, DailyMFE: []float64{1}}, {InDate: from, InPrice: 100, ProfitRel: 0}}
	originalFirst := input[0]
	raw, err := NewReportGenerator(nil).generateDealListReport(&DealListReportConfig{DealList: input})
	require.NoError(t, err)
	require.Same(t, originalFirst, input[0])
	require.Equal(t, "+1,000%", raw[2][10])
	require.Equal(t, ": +1,000%", raw[2][19])
}

func TestT67CSVFieldCatalogPresentationAcrossReportKinds(t *testing.T) {
	profit, fraction, ratio, bars := 50.0, .5, 3.0, 1.5
	data := &store.GeneralReportData{
		TotalProfit: &profit, ProfitPercent: &fraction, ProfitFactor: &ratio, AvgBars: &bars,
	}
	general := generalReportToRaw(data)
	valueFor := func(rows RawReport, name string) string {
		for _, row := range rows {
			if len(row) > 1 && row[0] == name {
				return row[1]
			}
		}
		t.Fatalf("missing report row %q", name)
		return ""
	}
	require.Equal(t, "+50,000", valueFor(general, "Чистый П/У"))
	require.Equal(t, "+50,000%", valueFor(general, "Чистый П/У %"))
	require.Equal(t, "+3,000", valueFor(general, "Профит фактор"))
	require.NotContains(t, valueFor(general, "Профит фактор"), "%")
	require.Equal(t, "+1,500", valueFor(general, "Среднее число баров"))
	require.Equal(t, "N/A", valueFor(general, "Коэф. Шарпа"))

	capital := capitalReportToRaw(&store.CapitalReportData{CapitalCurve: []store.CapitalPoint{{Capital: 150, ProfitRub: 50, ProfitPercent: &fraction}}})
	require.Equal(t, "+50,000", capital[1][2])
	require.Equal(t, "+50,000%", capital[1][3])

	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	deal := &deals.Deal{InDate: from, OutDate: from, InPrice: 100, Profit: 50, ProfitRel: fraction, DailyMFE: []float64{5}}
	dealRows, err := NewReportGenerator(nil).generateDealListReport(&DealListReportConfig{DealList: []*deals.Deal{deal}})
	require.NoError(t, err)
	require.Equal(t, "+50,000%", dealRows[1][10])
	require.Equal(t, ": +5,000%", dealRows[1][19])

	batchRows, err := NewReportGenerator(nil).GenerateBatchReport(&GeneralBatchReportConfig{Batches: []GeneralBatchReportItem{{Code: "fixture", Data: data}}})
	require.NoError(t, err)
	batchValueFor := func(name string) string {
		for _, row := range batchRows {
			if len(row) > 1 && row[0] == name {
				return row[1]
			}
		}
		t.Fatalf("missing batch row %q", name)
		return ""
	}
	require.Equal(t, "+50,000%", batchValueFor("Чистый П/У %"))
	require.Equal(t, "+3,000", batchValueFor("Профит фактор"))
}
