package testdb

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// ReportDB использует общую *_test БД, но собственную schema: public может ещё не иметь T67.
// Копируются только определения таблиц, данные public не читаются и не изменяются.
// Это fixture runtime query-тестов, а не доказательство миграции FK/trigger lifecycle.
func ReportDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := URL(t)
	admin, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, admin.Close()) })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var database string
	require.NoError(t, admin.QueryRowContext(ctx, `SELECT current_database()`).Scan(&database))
	require.True(t, strings.HasSuffix(database, "_test"))
	require.NotEqual(t, "shares_analyzer", database)
	schema := "report_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	_, err = admin.ExecContext(ctx, `CREATE SCHEMA `+schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, err := admin.ExecContext(ctx, `DROP SCHEMA `+schema+` CASCADE`)
		require.NoError(t, err)
	})
	parsed, err := url.Parse(dsn)
	if err == nil && parsed.Hostname() != "" {
		query := parsed.Query()
		query.Set("search_path", schema)
		parsed.RawQuery = query.Encode()
		dsn = parsed.String()
	} else {
		dsn += " search_path=" + schema
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	for _, table := range []string{"trading_system_executions", "reports_general", "reports", "deals", "execution_labels", "execution_label_values", "execution_label_bindings"} {
		_, err = db.ExecContext(ctx, `CREATE TABLE `+table+` (LIKE public.`+table+` INCLUDING ALL)`)
		require.NoError(t, err)
	}
	// LIKE может унаследовать nextval общей sequence; запрещаем такой fixture до INSERT.
	var sequenceDefaults int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_schema=$1 AND column_default LIKE '%nextval(%'`, schema).Scan(&sequenceDefaults))
	require.Zero(t, sequenceDefaults, "fixture must not use inherited sequences")
	var contextPresent, payoffPresent bool
	require.NoError(t, db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=$1 AND table_name='trading_system_executions' AND column_name='metrics_context'),EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=$1 AND table_name='reports_general' AND column_name='payoff_ratio')`, schema).Scan(&contextPresent, &payoffPresent))
	if !contextPresent {
		applyReportFixtureMigration(ctx, t, db, schema, "20261003000101_t67_metric_context_identity.sql")
	}
	if !payoffPresent {
		applyReportFixtureMigration(ctx, t, db, schema, "20261003000102_t67_report_fields.sql")
	}
	applyReportFixtureMigration(ctx, t, db, schema, "20261003000103_t67_canonical_views.sql")
	return db
}

func applyReportFixtureMigration(ctx context.Context, t *testing.T, db *sql.DB, schema, name string) {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	contents, err := os.ReadFile(filepath.Join(filepath.Dir(file), "../../migrations", name))
	require.NoError(t, err)
	up := strings.Split(string(contents), "-- +goose Down")[0]
	up = strings.ReplaceAll(up, "public.", schema+".")
	_, err = db.ExecContext(ctx, up)
	require.NoError(t, err)
}
