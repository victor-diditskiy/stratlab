package simple

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/report"
)

func TestFuturesSimpleVariantsPersistence(t *testing.T) {
	// Хелпер проверяет testdb.URL и создаёт отдельную БД с применёнными миграциями.
	db := simpleDatabase(t)
	_, err := db.ExecContext(context.Background(), `INSERT INTO securities (id,trade_code,supertype,instrument_type,price_step) VALUES (990088,'A','Фьючерсы','test',1)`)
	require.NoError(t, err)
	var legacyID string
	require.NoError(t, db.QueryRowContext(context.Background(), `INSERT INTO trading_system_executions (ts_name,idempotency_key,from_date,to_date,parameters,result_fingerprint) VALUES ('FuturesSimple','legacy-sl88','2026-11-01','2026-11-15','{"version":1}','legacy-sl88') RETURNING id`).Scan(&legacyID))
	var legacyBefore []byte
	require.NoError(t, db.QueryRowContext(context.Background(), `SELECT to_jsonb(e) FROM trading_system_executions e WHERE id=$1`, legacyID).Scan(&legacyBefore))
	defer func() {
		var after []byte
		require.NoError(t, db.QueryRowContext(context.Background(), `SELECT to_jsonb(e) FROM trading_system_executions e WHERE id=$1`, legacyID).Scan(&after))
		require.JSONEq(t, string(legacyBefore), string(after))
	}()
	executions := store.NewExecutionStore(db)
	reports := store.NewReportStore(db)
	dates := []time.Time{}
	for day := 1; day <= 15; day++ {
		dates = append(dates, simpleTime(day, 0, 0))
	}
	executor := trading_system.NewTradingSystemExecutor(executions, store.NewDealStore(db), reports, report.NewReportGenerator(reports), simpleDates{dates: dates})
	ma, maCfg := simpleFixture(t, simpleReversalPrices())
	daily, dailyCfg, _ := dailyFixture(t)
	for _, item := range []struct {
		ts    *FuturesSimpleTS
		cfg   *trading_system.FuturesSimpleConfig
		field string
	}{{ma, maCfg, "moving_average_period"}, {daily, dailyCfg, "long_threshold"}} {
		t.Run(item.field, func(t *testing.T) {
			cfg := item.cfg.Clone()
			cfg.IdempotencyKey = []string{"version"}
			cfg.EnableSavingExecution = true
			cfg.EnableSavingDeals = true
			rate := .15
			cfg.RiskFreeRate = &rate
			require.NoError(t, item.ts.ApplyConfig(cfg))
			result, err := executor.Execute(context.Background(), item.ts)
			require.NoError(t, err)
			require.NotNil(t, result.Execution)
			var before []byte
			require.NoError(t, db.QueryRowContext(context.Background(), `SELECT parameters FROM trading_system_executions WHERE id=$1`, result.Execution.ID).Scan(&before))
			var params map[string]interface{}
			require.NoError(t, json.Unmarshal(before, &params))
			require.Equal(t, cfg.Normalized().LogicVariant, params["logic_variant"])
			require.InDelta(t, 1.0, params["logic_revision"], 0)
			_, expected, err := cfg.GenerateKey()
			require.NoError(t, err)
			encoded, err := json.Marshal(expected)
			require.NoError(t, err)
			var expectedJSON map[string]interface{}
			require.NoError(t, json.Unmarshal(encoded, &expectedJSON))
			for field, value := range expectedJSON {
				require.Equal(t, value, params[field], field)
			}
			repeat, err := executor.Execute(context.Background(), item.ts)
			require.NoError(t, err)
			require.True(t, repeat.IsSkipped)
			require.Equal(t, result.Execution.ID, repeat.Execution.ID)
			if item.field == "moving_average_period" {
				cfg.MovingAveragePeriod++
			} else {
				cfg.LongThreshold = .02
			}
			require.NoError(t, item.ts.ApplyConfig(cfg))
			changed, err := executor.Execute(context.Background(), item.ts)
			require.NoError(t, err)
			require.NotEqual(t, result.Execution.ID, changed.Execution.ID)
			require.NotEqual(t, result.Execution.ResultFingerprint, changed.Execution.ResultFingerprint)
			var after []byte
			require.NoError(t, db.QueryRowContext(context.Background(), `SELECT parameters FROM trading_system_executions WHERE id=$1`, result.Execution.ID).Scan(&after))
			require.JSONEq(t, string(before), string(after))
			var newParams []byte
			require.NoError(t, db.QueryRowContext(context.Background(), `SELECT parameters FROM trading_system_executions WHERE id=$1`, changed.Execution.ID).Scan(&newParams))
			var got map[string]interface{}
			require.NoError(t, json.Unmarshal(newParams, &got))
			require.NotEqual(t, params[item.field], got[item.field])
		})
	}
}

func simpleDatabase(t *testing.T) *sql.DB {
	t.Helper()
	base, err := url.Parse(testdb.URL(t))
	require.NoError(t, err)
	adminURL := *base
	adminURL.Path = "/postgres"
	admin, err := sql.Open("postgres", adminURL.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, admin.Close()) })
	name := "t67_direct_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	_, err = admin.ExecContext(context.Background(), `CREATE DATABASE "`+name+`"`)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := admin.ExecContext(context.Background(), `DROP DATABASE "`+name+`" WITH (FORCE)`)
		require.NoError(t, err)
	})
	base.Path = "/" + name
	db, err := sql.Open("postgres", base.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	goose, err := exec.LookPath("goose")
	require.NoError(t, err)
	migrations, err := filepath.Abs("../../../../../migrations")
	require.NoError(t, err)
	output, err := exec.CommandContext(context.Background(), goose, "-dir", migrations, "postgres", base.String(), "up-to", "20261003000103").CombinedOutput()
	require.NoError(t, err, string(output))
	return db
}

type simpleDates struct{ dates []time.Time }

func (s simpleDates) GetTradingDates(context.Context) (*store.TradingDates, error) {
	return &store.TradingDates{DatesList: s.dates}, nil
}
func (s simpleDates) GetTradingDatesFiltered(context.Context, store.TradingDatesFilter) (*store.TradingDates, error) {
	return &store.TradingDates{DatesList: s.dates}, nil
}
func (simpleDates) AddTradingDates(context.Context, []time.Time) error { return nil }
