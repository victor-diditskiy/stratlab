package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

type t67ContractFixture struct {
	Execution struct {
		TSName            string   `json:"ts_name"`
		IdempotencyKey    string   `json:"idempotency_key"`
		ResultFingerprint string   `json:"result_fingerprint"`
		FromDate          string   `json:"from_date"`
		ToDate            string   `json:"to_date"`
		StartCapital      float64  `json:"start_capital"`
		RiskFreeRate      float64  `json:"risk_free_rate"`
		CalendarSource    string   `json:"calendar_source"`
		Calendar          []string `json:"calendar"`
		Deals             []struct {
			InDate    string  `json:"in_date"`
			OutDate   string  `json:"out_date"`
			Profit    float64 `json:"profit"`
			ProfitRel float64 `json:"profit_rel"`
		}
	} `json:"execution"`
	Expected struct {
		ProfitPercent    float64  `json:"profit_percent"`
		AnnualReturn     float64  `json:"annual_return"`
		PayoffRatio      *float64 `json:"payoff_ratio"`
		AvgBars          float64  `json:"avg_bars"`
		Version          string   `json:"metrics_contract_version"`
		RiskFreeRate     float64  `json:"risk_free_rate"`
		CalendarSource   string   `json:"calendar_source"`
		ProvenanceSource string   `json:"provenance_source"`
	} `json:"expected"`
}

func TestT67SharedMetricContractFixtureThroughPublisherStoreAndAPI(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	fixtureBytes, err := os.ReadFile("../../testdata/t67_report_contract.json")
	require.NoError(t, err)
	var fixture t67ContractFixture
	require.NoError(t, json.Unmarshal(fixtureBytes, &fixture))
	parseTime := func(value string) time.Time {
		parsed, parseErr := time.Parse(time.RFC3339, value)
		require.NoError(t, parseErr)
		return parsed
	}
	from, to := parseTime(fixture.Execution.FromDate), parseTime(fixture.Execution.ToDate)
	calendar := make([]time.Time, 0, len(fixture.Execution.Calendar))
	for _, date := range fixture.Execution.Calendar {
		calendar = append(calendar, parseTime(date))
	}
	rate, capital := fixture.Execution.RiskFreeRate, fixture.Execution.StartCapital
	execution := &store.TradingSystemExecution{
		TSName: fixture.Execution.TSName, IdempotencyKey: fixture.Execution.IdempotencyKey,
		ResultFingerprint: fixture.Execution.ResultFingerprint,
		MetricsContext: &store.MetricsContext{Version: store.MetricsContractV1, RiskFreeRate: &rate,
			StartCapital: &capital, From: &from, To: &to,
			Calendar: &store.MetricCalendar{Source: fixture.Execution.CalendarSource, Dates: calendar}},
	}
	dealFacts := make([]*deals.Deal, 0, len(fixture.Execution.Deals))
	for _, item := range fixture.Execution.Deals {
		dealFacts = append(dealFacts, &deals.Deal{Ticker: "T67FIX", Type: store.DealTypeLong,
			InDate: parseTime(item.InDate), OutDate: parseTime(item.OutDate), Profit: item.Profit,
			ProfitRel: item.ProfitRel})
	}
	_, err = db.Exec(`INSERT INTO securities(id,trade_code,emitent_full_name,currency) VALUES(nextval('securities_id_seq'),'T67FIX','T67 fixture security','RUB')`)
	require.NoError(t, err)
	executionStore, reportStore, dealStore := store.NewExecutionStore(db), store.NewReportStore(db), store.NewDealStore(db)
	publisher := report.NewPublisher(executionStore, dealStore, report.NewReportGenerator(reportStore))
	published, replayed, err := publisher.Publish(context.Background(), execution, dealFacts, true)
	require.NoError(t, err)
	require.False(t, replayed)
	require.NotEmpty(t, published.ID)

	server := httptest.NewServer(NewServer(executionStore, nil, reportStore, dealStore, nil))
	defer server.Close()
	request, err := http.NewRequest(http.MethodGet, server.URL+"/api/v2/reports/general?execution_id="+published.ID, nil)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()
	require.Equal(t, http.StatusOK, response.StatusCode)
	var actual GetGeneralReportsResponse
	require.NoError(t, json.NewDecoder(response.Body).Decode(&actual))
	require.Len(t, actual.Reports, 1)
	item := actual.Reports[0]
	require.InDelta(t, fixture.Expected.ProfitPercent, *item.ProfitPercent, 1e-12)
	require.InDelta(t, fixture.Expected.AnnualReturn, *item.AnnualReturn, 1e-12)
	require.Nil(t, item.PayoffRatio)
	require.InDelta(t, fixture.Expected.AvgBars, *item.AvgBars, 1e-12)
	require.Equal(t, fixture.Expected.Version, string(item.MetricsContractVersion))
	require.InDelta(t, fixture.Expected.RiskFreeRate, *item.RiskFreeRate, 1e-12)
	require.Equal(t, fixture.Expected.CalendarSource, item.MetricsContext.Calendar.Source)
	require.Equal(t, "canonical", item.MetricsProvenance["general.profit_percent"].State)
	require.Equal(t, fixture.Expected.ProvenanceSource, item.MetricsProvenance["general.profit_percent"].Source)
}
