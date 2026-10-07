package store

import (
	"database/sql"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func t67MigrationDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	base := testdb.URL(t)
	u, err := url.Parse(base)
	require.NoError(t, err)
	name := "t67_migration_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	adminURL := *u
	adminURL.Path = "/postgres"
	admin, err := sql.Open("postgres", adminURL.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := admin.Close(); err != nil {
			t.Errorf("close migration admin connection: %v", err)
		}
	})
	require.NoError(t, admin.Ping())
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	t.Cleanup(func() {
		if _, err := admin.Exec(`DROP DATABASE "` + name + `" WITH (FORCE)`); err != nil {
			t.Errorf("drop temporary migration database: %v", err)
		}
	})
	fixtureURL := *u
	fixtureURL.Path = "/" + name
	db, err := sql.Open("postgres", fixtureURL.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close migration connection: %v", err)
		}
	})
	require.NoError(t, db.Ping())
	output, err := t67RunMigration(t, fixtureURL.String(), "20261002000001")
	require.NoError(t, err, output)
	return db, fixtureURL.String()
}

func t67RunMigration(t *testing.T, dsn, version string) (string, error) {
	return t67RunMigrationCommand(t, dsn, "up-to", version)
}

func t67RunMigrationCommand(t *testing.T, dsn, command, version string) (string, error) {
	t.Helper()
	goose, err := exec.LookPath("goose")
	require.NoError(t, err)
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	output, err := exec.Command(goose, "-dir", migrations, "postgres", dsn, command, version).CombinedOutput()
	return string(output), err
}

func TestT67MigrationsPreserveLegacyAndGuardDown(t *testing.T) {
	db, dsn := t67MigrationDB(t)
	executionID := uuid.NewString()
	_, err := db.Exec(`INSERT INTO trading_system_executions(id,ts_name,idempotency_key,from_date,to_date,profit_rel)
		VALUES ($1,'t67-test','key','2026-01-01','2026-01-02',0.01)`, executionID)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO reports_general(execution_id,win_rate,math_expectation) VALUES ($1,1.25,9.5)`, executionID)
	require.NoError(t, err)
	output, err := t67RunMigration(t, dsn, "20261003000103")
	require.NoError(t, err, output)
	// Проверяем точность нового canonical fraction после schema transition.
	_, err = db.Exec(`UPDATE trading_system_executions SET profit_rel=0.0001 WHERE id=$1`, executionID)
	require.NoError(t, err)
	var payoff, profitRel string
	require.NoError(t, db.QueryRow(`SELECT payoff_ratio::text FROM reports_general WHERE execution_id=$1`, executionID).Scan(&payoff))
	require.Equal(t, "1.2500", payoff)
	require.NoError(t, db.QueryRow(`SELECT profit_rel::text FROM trading_system_executions WHERE id=$1`, executionID).Scan(&profitRel))
	require.Equal(t, "0.0001", profitRel)
	var columnScale sql.NullInt64
	require.NoError(t, db.QueryRow(`SELECT numeric_scale FROM information_schema.columns WHERE table_schema='public' AND table_name='trading_system_executions' AND column_name='profit_rel'`).Scan(&columnScale))
	require.False(t, columnScale.Valid, "fraction column must be unconstrained numeric")
	var schemaCount int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name='trading_system_executions' AND column_name IN ('metrics_contract_version','result_fingerprint','metrics_context','metrics_provenance','metrics_legacy_raw')`).Scan(&schemaCount))
	require.Equal(t, 5, schemaCount)
	var legacyMath sql.NullString
	require.NoError(t, db.QueryRow(`SELECT metrics_legacy_raw #>> '{general,math_expectation}' FROM trading_system_executions WHERE id=$1`, executionID).Scan(&legacyMath))
	require.False(t, legacyMath.Valid, "removed math_expectation must not survive in the legacy snapshot")
	_, err = db.Exec(`UPDATE trading_system_executions SET metrics_legacy_raw='{}' WHERE id=$1`, executionID)
	require.Error(t, err, "legacy raw snapshot must be immutable")
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name='deals' AND column_name='report_ordinal'`).Scan(&schemaCount))
	require.Equal(t, 1, schemaCount)
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM pg_indexes WHERE schemaname='public' AND indexname='uq_executions_result_identity'`).Scan(&schemaCount))
	require.Equal(t, 1, schemaCount)
	var mathCount int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name='reports_general' AND column_name='math_expectation'`).Scan(&mathCount))
	require.Zero(t, mathCount)
	var canonicalProfit sql.NullString
	require.NoError(t, db.QueryRow(`SELECT profit_percent::text FROM reports_general_canonical WHERE execution_id=$1`, executionID).Scan(&canonicalProfit))
	require.False(t, canonicalProfit.Valid, "legacy default must not become a canonical zero")
	_, err = db.Exec(`UPDATE trading_system_executions SET metrics_provenance='{"general.profit_percent":{"state":"canonical"}}' WHERE id=$1`, executionID)
	require.NoError(t, err)
	require.NoError(t, db.QueryRow(`SELECT profit_percent::text FROM reports_general_canonical WHERE execution_id=$1`, executionID).Scan(&canonicalProfit))
	require.True(t, canonicalProfit.Valid)

	_, err = db.Exec(`UPDATE trading_system_executions SET metrics_contract_version='t67-v1',metrics_provenance='{"general.profit_percent":{"state":"canonical"}}' WHERE id=$1`, executionID)
	require.NoError(t, err)
	output, err = t67RunMigrationCommand(t, dsn, "down-to", "20261002000001")
	require.Error(t, err)
	require.Contains(t, output, "t-67 report fields DOWN refused")
	require.NoError(t, db.QueryRow(`SELECT payoff_ratio::text FROM reports_general WHERE execution_id=$1`, executionID).Scan(&payoff))
	require.Equal(t, "1.2500", payoff, "refused DOWN must preserve schema and data")
}

func TestT67MigrationsDownBeforeCurrentWrites(t *testing.T) {
	db, dsn := t67MigrationDB(t)
	_, err := db.Exec(`CREATE UNIQUE INDEX t67_unrelated_unique ON trading_system_executions(id,ts_name)`)
	require.NoError(t, err)
	id := uuid.NewString()
	_, err = db.Exec(`INSERT INTO trading_system_executions(id,ts_name,idempotency_key,from_date,to_date,profit_rel)
		VALUES ($1,'legacy','legacy-key','2026-01-01','2026-01-03',NULL)`, id)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO reports_general(execution_id,win_rate,math_expectation,consecutive_loss_drag)
		VALUES ($1,1.25,99,NULL)`, id)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO reports(execution_id,report_type,data) VALUES ($1,'capital','[{"capital":100,"profit_percent":0}]')`, id)
	require.NoError(t, err)
	var beforeGeneral, beforeCapital string
	require.NoError(t, db.QueryRow(`SELECT (to_jsonb(g)-'math_expectation')::text FROM reports_general g WHERE execution_id=$1`, id).Scan(&beforeGeneral))
	require.NoError(t, db.QueryRow(`SELECT to_jsonb(r)::text FROM reports r WHERE execution_id=$1`, id).Scan(&beforeCapital))
	output, err := t67RunMigration(t, dsn, "20261003000103")
	require.NoError(t, err, output)
	var fingerprint, rawCapital string
	require.NoError(t, db.QueryRow(`SELECT result_fingerprint,(metrics_legacy_raw->'capital'->0)::text FROM trading_system_executions WHERE id=$1`, id).Scan(&fingerprint, &rawCapital))
	require.Equal(t, "legacy:"+id, fingerprint)
	require.JSONEq(t, beforeCapital, rawCapital)
	var barsCount int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM information_schema.columns WHERE table_name='reports_general'
		AND column_name IN ('avg_bars','median_bars','min_bars','max_bars','avg_win_bars','avg_loss_bars')`).Scan(&barsCount))
	require.Equal(t, 6, barsCount)
	var unrelatedIndex string
	require.NoError(t, db.QueryRow(`SELECT indexname FROM pg_indexes WHERE indexname='t67_unrelated_unique'`).Scan(&unrelatedIndex))
	for name, mutation := range map[string]string{
		"identity":       `UPDATE trading_system_executions SET result_fingerprint='changed' WHERE id=$1`,
		"unknown reason": `UPDATE trading_system_executions SET metrics_provenance=jsonb_set(metrics_provenance,'{execution.profit_rel,reason}','"new evidence"') WHERE id=$1`,
		"parameters":     `UPDATE trading_system_executions SET parameters='{"changed":true}' WHERE id=$1`,
		"capital":        `UPDATE reports SET data='[]' WHERE execution_id=$1`,
		"bars":           `UPDATE reports_general SET avg_bars=1.5 WHERE execution_id=$1`,
		"mean":           `UPDATE reports_general SET avg_profit=NULL WHERE execution_id=$1`,
	} {
		t.Run(name, func(t *testing.T) {
			tx, err := db.Begin()
			require.NoError(t, err)
			t.Cleanup(func() {
				if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
					t.Errorf("rollback guard fixture: %v", err)
				}
			})
			_, err = tx.Exec(mutation, id)
			require.NoError(t, err)
			_, err = tx.Exec(`SELECT public.t67_assert_legacy_down()`)
			require.ErrorContains(t, err, "DOWN refused")
		})
	}
	output, err = t67RunMigrationCommand(t, dsn, "down-to", "20261002000001")
	require.NoError(t, err, output)
	var afterGeneral, afterCapital string
	require.NoError(t, db.QueryRow(`SELECT (to_jsonb(g)-'math_expectation')::text FROM reports_general g WHERE execution_id=$1`, id).Scan(&afterGeneral))
	require.NoError(t, db.QueryRow(`SELECT to_jsonb(r)::text FROM reports r WHERE execution_id=$1`, id).Scan(&afterCapital))
	require.JSONEq(t, beforeGeneral, afterGeneral)
	require.JSONEq(t, beforeCapital, afterCapital)
	var lostMath float64
	require.NoError(t, db.QueryRow(`SELECT math_expectation FROM reports_general WHERE execution_id=$1`, id).Scan(&lostMath))
	require.Zero(t, lostMath)
	var profit sql.NullFloat64
	require.NoError(t, db.QueryRow(`SELECT profit_rel FROM trading_system_executions WHERE id=$1`, id).Scan(&profit))
	require.False(t, profit.Valid)
}
