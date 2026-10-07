package trading_system

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

type t67DirectConfig struct {
	values MetricsConfigValues
	calls  int
}

func (c *t67DirectConfig) ReportMetricsConfig() MetricsConfigValues { return c.values }
func (c *t67DirectConfig) GenerateKey() (string, map[string]interface{}, error) {
	c.calls++
	return "user-key", nil, nil
}

type t67DirectTS struct {
	config *t67DirectConfig
	t      *testing.T
	calls  int
	save   bool
	facts  []*store.Deal
}

func (s *t67DirectTS) GetConfig() interface{}    { return s.config }
func (s *t67DirectTS) Name() TradingSystemName   { return "direct-test" }
func (s *t67DirectTS) ShouldSaveDeals() bool     { return false }
func (s *t67DirectTS) ShouldSaveExecution() bool { return s.save }
func (s *t67DirectTS) Execute(ctx context.Context) ([]*store.Deal, string, error) {
	require.True(s.t, report.IsManagedExecution(ctx))
	require.Equal(s.t, s.calls+1, s.config.calls, "GenerateKey precedes each strategy execution exactly once")
	s.calls++
	if s.facts == nil {
		s.facts = []*store.Deal{{Profit: 1}}
	}
	return s.facts, "", nil
}

type t67DirectDates struct{ dates []time.Time }

type t67CountingPrices struct {
	mockPriceCandleStore
	calls int
}

func (s *t67CountingPrices) FindBy(ctx context.Context, filter store.PriceCandleFilter) ([]store.PriceCandle, error) {
	s.calls++
	return s.mockPriceCandleStore.FindBy(ctx, filter)
}

func (s t67DirectDates) GetTradingDates(context.Context) (*store.TradingDates, error) {
	return &store.TradingDates{DatesList: s.dates}, nil
}
func (s t67DirectDates) GetTradingDatesFiltered(context.Context, store.TradingDatesFilter) (*store.TradingDates, error) {
	return &store.TradingDates{DatesList: s.dates}, nil
}
func (t67DirectDates) AddTradingDates(context.Context, []time.Time) error { return nil }

type t67DirectFailReports struct {
	store.ReportStoreInterface
	failGeneral bool
}

func (s t67DirectFailReports) SaveGeneralReport(ctx context.Context, id string, data *store.GeneralReportData) error {
	if s.failGeneral {
		return errors.New("injected direct general report failure")
	}
	return s.ReportStoreInterface.SaveGeneralReport(ctx, id, data)
}

func t67DirectDatabase(t *testing.T) *sql.DB {
	t.Helper()
	base, err := url.Parse(testdb.URL(t))
	require.NoError(t, err)
	adminURL := *base
	adminURL.Path = "/postgres"
	admin, err := sql.Open("postgres", adminURL.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, admin.Close()) })
	name := "t67_direct_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := admin.Exec(`DROP DATABASE "` + name + `" WITH (FORCE)`)
		require.NoError(t, err)
	})
	base.Path = "/" + name
	db, err := sql.Open("postgres", base.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	goose, err := exec.LookPath("goose")
	require.NoError(t, err)
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	output, err := exec.Command(goose, "-dir", migrations, "postgres", base.String(), "up-to", "20261003000103").CombinedOutput()
	require.NoError(t, err, string(output))
	return db
}

func TestT67DirectExecutionScope(t *testing.T) {
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(1, 0, 0)
	capital, rate := 100.0, 0.0
	ts := &t67DirectTS{t: t, config: &t67DirectConfig{values: MetricsConfigValues{StartCapital: &capital, RiskFreeRate: &rate, From: &from, To: &to}}}
	ctx := context.Background()
	facts, key, err := executeDirect(ctx, ts, nil, nil, PublicationDependencies{})
	require.NoError(t, err)
	require.Equal(t, "user-key", key)
	require.Equal(t, 1, ts.calls)
	require.Len(t, facts, 1)
	require.NotNil(t, facts[0].ReportOrdinal)
	require.Zero(t, *facts[0].ReportOrdinal)
	require.False(t, report.IsManagedExecution(ctx), "scope cannot leak into caller context")
	ts.config.values.RiskFreeRate = nil
	_, _, err = executeDirect(ctx, ts, nil, nil, PublicationDependencies{})
	require.Error(t, err)
	require.Equal(t, 1, ts.calls, "invalid metrics must fail before strategy")
}

func TestT67DirectExecutionPublicationRollbackAndReplay(t *testing.T) {
	db := t67DirectDatabase(t)
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 2)
	capital, rate := 100.0, 0.0
	config := &t67DirectConfig{values: MetricsConfigValues{StartCapital: &capital, RiskFreeRate: &rate, From: &from, To: &to}}
	deal := &store.Deal{InDate: from, OutDate: to, Profit: 1}
	ts := &t67DirectTS{t: t, config: config, save: true, facts: []*store.Deal{deal}}
	dates := t67DirectDates{dates: []time.Time{from, from.AddDate(0, 0, 1), to}}
	executions := store.NewExecutionStore(db)
	reports := store.NewReportStore(db)
	generator := report.NewReportGenerator(t67DirectFailReports{ReportStoreInterface: reports, failGeneral: true})
	deps := PublicationDependencies{TradingDates: dates, Generator: generator}

	_, _, err := executeDirect(context.Background(), ts, executions, nil, deps)
	require.ErrorContains(t, err, "injected direct general report failure")
	var count int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM trading_system_executions`).Scan(&count))
	require.Zero(t, count, "failed direct report write must roll back execution")
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports_general`).Scan(&count))
	require.Zero(t, count)
	require.Equal(t, 1, ts.calls)

	deps.Generator = report.NewReportGenerator(t67DirectFailReports{ReportStoreInterface: reports})
	facts, key, err := executeDirect(context.Background(), ts, executions, nil, deps)
	require.NoError(t, err)
	require.Equal(t, "user-key", key)
	require.Len(t, facts, 1)
	require.NotNil(t, facts[0].ReportOrdinal)
	require.Zero(t, *facts[0].ReportOrdinal)
	require.Nil(t, deal.ReportOrdinal, "publication metadata must not mutate strategy-owned facts")
	require.Empty(t, deal.ExecutionID)
	require.Equal(t, 2, ts.calls)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM trading_system_executions`).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports_general`).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports WHERE report_type='capital'`).Scan(&count))
	require.Equal(t, 1, count)

	facts, key, err = executeDirect(context.Background(), ts, executions, nil, deps)
	require.NoError(t, err)
	require.Equal(t, "user-key", key)
	require.Empty(t, facts, "a replay returns saved result without rerunning strategy")
	require.Equal(t, 2, ts.calls)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM trading_system_executions`).Scan(&count))
	require.Equal(t, 1, count)
}

func TestT67SimpleDirectEntryUsesSharedPublisherAndReplay(t *testing.T) {
	db := t67DirectDatabase(t)
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 2)
	capital, rate := 100.0, 0.0
	prices := &t67CountingPrices{}
	ts := &SimpleTS{
		name: SimpleTradingSystemName,
		config: &SimpleConfig{
			DateFrom: &from, DateTo: &to, StartCapital: &capital, RiskFreeRate: &rate,
			Size: 1, RebalanceDays: 1, DealType: "long", EnableSavingExecution: true,
			IdempotencyKey: []string{"date_from"}, Tickers: []string{"T67"},
		},
		priceStore:  prices,
		dealFactory: deals.NewFactory(),
		executions:  store.NewExecutionStore(db),
		publication: PublicationDependencies{
			TradingDates: t67DirectDates{dates: []time.Time{from, from.AddDate(0, 0, 1), to}},
			Generator:    report.NewReportGenerator(store.NewReportStore(db)),
		},
	}

	facts, err := ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, facts)
	require.Equal(t, 1, prices.calls)
	var executionID string
	require.NoError(t, db.QueryRow(`SELECT id FROM trading_system_executions WHERE ts_name=$1`, string(SimpleTradingSystemName)).Scan(&executionID))
	var generalCount, capitalCount int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports_general WHERE execution_id=$1`, executionID).Scan(&generalCount))
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports WHERE execution_id=$1 AND report_type='capital'`, executionID).Scan(&capitalCount))
	require.Equal(t, 1, generalCount)
	require.Equal(t, 1, capitalCount)

	facts, err = ts.Execute(context.Background())
	require.NoError(t, err)
	require.Empty(t, facts)
	require.Equal(t, 1, prices.calls, "identity replay must return before calling the strategy")
	var executionCount int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM trading_system_executions WHERE ts_name=$1`, string(SimpleTradingSystemName)).Scan(&executionCount))
	require.Equal(t, 1, executionCount)
}

func TestT67LegacyWriterCloneIsolation(t *testing.T) {
	rate, capital := .15, 100.0
	first := &MomentumTS{config: &MomentumConfig{RiskFreeRate: &rate, StartCapital: &capital, Blacklist: []string{"one"}}}
	second := first.Clone().(*MomentumTS)
	*second.config.RiskFreeRate = 0
	*second.config.StartCapital = 200
	second.config.Blacklist[0] = "two"
	require.Equal(t, .15, *first.config.RiskFreeRate)
	require.Equal(t, 100.0, *first.config.StartCapital)
	require.Equal(t, []string{"one"}, first.config.Blacklist)
	long := &DivFarmingLongTS{config: &DivFarmingLongConfig{RiskFreeRate: &rate}}
	longCopy := long.Clone().(*DivFarmingLongTS)
	*longCopy.config.RiskFreeRate = 0
	require.Equal(t, .15, *long.config.RiskFreeRate)
	momentum := &DivFarmingMomentumTS{config: &DivFarmingMomentumConfig{RiskFreeRate: &rate}}
	momentumCopy := momentum.Clone().(*DivFarmingMomentumTS)
	*momentumCopy.config.RiskFreeRate = 0
	require.Equal(t, .15, *momentum.config.RiskFreeRate)
}
