package report

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func t67PublisherDB(t *testing.T) *sql.DB {
	t.Helper()
	u, err := url.Parse(testdb.URL(t))
	require.NoError(t, err)
	adminURL := *u
	adminURL.Path = "/postgres"
	admin, err := sql.Open("postgres", adminURL.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, admin.Close()) })
	name := "t67_publisher_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	t.Cleanup(func() { _, err := admin.Exec(`DROP DATABASE "` + name + `" WITH (FORCE)`); require.NoError(t, err) })
	u.Path = "/" + name
	db, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	goose, err := exec.LookPath("goose")
	require.NoError(t, err)
	migrations, err := filepath.Abs("../../../migrations")
	require.NoError(t, err)
	output, err := exec.Command(goose, "-dir", migrations, "postgres", u.String(), "up-to", "20261003000103").CombinedOutput()
	require.NoError(t, err, string(output))
	return db
}

type failingPublicationReports struct {
	store.ReportStoreInterface
	failure string
	cancel  context.CancelFunc
}

func (s failingPublicationReports) SaveGeneralReport(ctx context.Context, id string, data *store.GeneralReportData) error {
	if s.cancel != nil {
		s.cancel()
	}
	if s.failure == "general" {
		return fmt.Errorf("injected general write failure")
	}
	return s.ReportStoreInterface.SaveGeneralReport(ctx, id, data)
}

func TestT67PublisherCancellationDuringPublicationRollsBack(t *testing.T) {
	db := t67PublisherDB(t)
	executions := store.NewExecutionStore(db)
	reports := store.NewReportStore(db)
	ctx, cancel := context.WithCancel(context.Background())
	rate, capital := 0.0, 100.0
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	publisher := NewPublisher(executions, nil, NewReportGenerator(failingPublicationReports{
		ReportStoreInterface: reports,
		cancel:               cancel,
	}))

	_, _, err := publisher.Publish(ctx, &store.TradingSystemExecution{
		TSName: "cancel-during-publication", IdempotencyKey: "cancel", ResultFingerprint: "cancel",
		MetricsContext: &store.MetricsContext{
			Version: store.MetricsContractV1, RiskFreeRate: &rate, StartCapital: &capital,
			From: &from, To: &to,
			Calendar: &store.MetricCalendar{Source: "fixture", Dates: []time.Time{from}},
		},
	}, nil, false)
	require.ErrorIs(t, err, context.Canceled)
	var count int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM trading_system_executions`).Scan(&count))
	require.Zero(t, count, "cancellation after identity insert must roll back publication")
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports_general`).Scan(&count))
	require.Zero(t, count)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports WHERE report_type='capital'`).Scan(&count))
	require.Zero(t, count)
}
func (s failingPublicationReports) SaveCapitalReport(ctx context.Context, id string, data *store.CapitalReportData) error {
	if s.failure == "capital" {
		return fmt.Errorf("injected capital write failure")
	}
	return s.ReportStoreInterface.SaveCapitalReport(ctx, id, data)
}

func TestT67PublisherAtomicityAndIdentity(t *testing.T) {
	db := t67PublisherDB(t)
	executions := store.NewExecutionStore(db)
	reports := store.NewReportStore(db)
	candidate := func(key string) *store.TradingSystemExecution {
		from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		to := from.AddDate(1, 0, 0)
		capital, rate := 100.0, 0.0
		return &store.TradingSystemExecution{TSName: "publisher", IdempotencyKey: key, ResultFingerprint: key, Parameters: map[string]interface{}{"risk_free_rate": rate},
			MetricsContext: &store.MetricsContext{Version: store.MetricsContractV1, StartCapital: &capital, RiskFreeRate: &rate, From: &from, To: &to,
				Calendar: &store.MetricCalendar{Source: "fixture", Dates: []time.Time{from, from.AddDate(0, 0, 1)}}}}
	}
	ctx := context.Background()
	for _, stage := range []string{"general", "capital"} {
		t.Run("rollback "+stage, func(t *testing.T) {
			p := NewPublisher(executions, nil, NewReportGenerator(failingPublicationReports{ReportStoreInterface: reports, failure: stage}))
			_, _, err := p.Publish(ctx, candidate(stage), nil, false)
			require.ErrorContains(t, err, "injected")
			var count int
			require.NoError(t, db.QueryRow(`SELECT count(*) FROM trading_system_executions WHERE idempotency_key=$1`, stage).Scan(&count))
			require.Zero(t, count)
			require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports_general`).Scan(&count))
			require.Zero(t, count)
		})
	}
	p := NewPublisher(executions, nil, NewReportGenerator(reports))
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, _, err := p.Publish(cancelled, candidate("cancelled"), nil, false)
	require.ErrorIs(t, err, context.Canceled)
	input := candidate("concurrent")
	before, err := json.Marshal(input)
	require.NoError(t, err)
	var wg sync.WaitGroup
	start := make(chan struct{})
	ids := make([]string, 2)
	skips := make([]bool, 2)
	errs := make([]error, 2)
	for i := range ids {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			var published *store.TradingSystemExecution
			published, skips[i], errs[i] = p.Publish(ctx, input, nil, false)
			if published != nil {
				ids[i] = published.ID
			}
		}(i)
	}
	close(start)
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, ids[0], ids[1])
	require.NotEqual(t, skips[0], skips[1])
	after, err := json.Marshal(input)
	require.NoError(t, err)
	require.Equal(t, before, after)
	var count int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM trading_system_executions`).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports_general`).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports WHERE report_type='capital'`).Scan(&count))
	require.Equal(t, 1, count)
	data, err := reports.GetGeneralReport(ctx, ids[0])
	require.NoError(t, err)
	require.NotNil(t, data.TotalProfit)
	require.Zero(t, *data.TotalProfit)
	require.Nil(t, data.SharpeRatio)
	saved, err := executions.GetExecutionByIdentity(ctx, input.TSName, input.IdempotencyKey, input.ResultFingerprint)
	require.NoError(t, err)
	require.Equal(t, store.MetricsContractV1, saved.MetricsContractVersion)
	require.Equal(t, "zero_denominator", string(saved.MetricsProvenance["general.sharpe_ratio"].Reason))
	require.Equal(t, "canonical", saved.MetricsProvenance["execution.profit_rel"].State)
	require.NotNil(t, saved.ProfitRel)
	require.Zero(t, *saved.ProfitRel)
	// Повтор не заменяет snapshot первым увиденным новым календарём.
	input.MetricsContext.Calendar.Source = "changed"
	repeated, skipped, err := p.Publish(ctx, input, nil, false)
	require.NoError(t, err)
	require.True(t, skipped)
	require.Equal(t, "fixture", repeated.MetricsContext.Calendar.Source)
}

func TestT67PublisherDealsAndFailureRollback(t *testing.T) {
	db := t67PublisherDB(t)
	_, err := db.Exec(`INSERT INTO securities(id,trade_code,emitent_full_name,currency) VALUES(nextval('securities_id_seq'),'TEST','Test security','RUB')`)
	require.NoError(t, err)
	executions := store.NewExecutionStore(db)
	reportStore := store.NewReportStore(db)
	dealStore := store.NewDealStore(db)
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(1, 0, 0)
	rate, capital := 0.0, 100.0
	input := &store.TradingSystemExecution{TSName: "facts", IdempotencyKey: "facts", ResultFingerprint: "facts", MetricsContext: &store.MetricsContext{
		Version: store.MetricsContractV1, RiskFreeRate: &rate, StartCapital: &capital, From: &from, To: &to, Calendar: &store.MetricCalendar{Source: "fixture", Dates: []time.Time{from}},
	}}
	facts := []*store.Deal{{Ticker: "TEST", Type: store.DealTypeLong, InDate: from, OutDate: from, InPrice: 100, OutPrice: 150, Size: 1, Profit: 50, ProfitRel: .5, MFEDate: from, MAEDate: from}}
	ctx := context.Background()
	failing := NewPublisher(executions, dealStore, NewReportGenerator(failingPublicationReports{ReportStoreInterface: reportStore, failure: "capital"}))
	_, _, err = failing.Publish(ctx, input, facts, true)
	require.ErrorContains(t, err, "injected")
	var count int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM deals`).Scan(&count))
	require.Zero(t, count)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM trading_system_executions`).Scan(&count))
	require.Zero(t, count)
	publisher := NewPublisher(executions, dealStore, NewReportGenerator(reportStore))
	execution, skipped, err := publisher.Publish(ctx, input, facts, true)
	require.NoError(t, err)
	require.False(t, skipped)
	require.Equal(t, .5, *execution.ProfitRel)
	require.True(t, execution.MetricsContext.FactsPersisted)
	require.Equal(t, "canonical", execution.MetricsProvenance["facts.deals"].State)
	require.Empty(t, facts[0].ExecutionID)
	require.Nil(t, facts[0].ReportOrdinal)
	saved, err := dealStore.FindBy(ctx, store.DealFilter{ExecutionID: execution.ID})
	require.NoError(t, err)
	require.Len(t, saved, 1)
	require.Equal(t, 0, *saved[0].ReportOrdinal)
	require.Equal(t, 50.0, saved[0].Profit)
	require.Equal(t, .5, saved[0].ProfitRel)
	list, err := executions.FindBy(ctx, store.ExecutionFilters{ExecutionIDs: []string{execution.ID}})
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, .5, *list[0].ProfitRel)
	require.Equal(t, .5, *list[0].AnnualReturn)
	require.Equal(t, 1, *list[0].DealCount)
	require.Equal(t, execution.MetricsProvenance, list[0].MetricsProvenance)
	require.Equal(t, store.MetricsContractV1, list[0].MetricsContractVersion)
}
