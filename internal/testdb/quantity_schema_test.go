package testdb

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

// Исследование T58: только метаданные и SELECT внутри read-only транзакции тестовой БД.
func TestT58QuantitySchemaResearch(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires test database")
	}
	db, err := sql.Open("postgres", URL(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	require.NoError(t, err)
	defer tx.Rollback()
	var database, readOnly string
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT current_database(),current_setting('transaction_read_only')`).Scan(&database, &readOnly))
	require.True(t, strings.HasSuffix(database, "_test"))
	require.NotEqual(t, "shares_analyzer", database)
	require.Equal(t, "on", readOnly)
	t.Logf("database=%s read_only=%s", database, readOnly)
	rows, err := tx.QueryContext(ctx, `SELECT c.relname,a.attname,format_type(a.atttypid,a.atttypmod) FROM pg_attribute a JOIN pg_class c ON c.oid=a.attrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND c.relname IN ('finam_orders','finam_order_identities') AND a.attname IN ('quantity','filled_quantity','observed_filled_quantity') ORDER BY c.relname,a.attname`)
	require.NoError(t, err)
	for rows.Next() {
		var table, column, kind string
		require.NoError(t, rows.Scan(&table, &column, &kind))
		t.Logf("%s.%s: %s", table, column, kind)
	}
	require.NoError(t, rows.Err())
	require.NoError(t, rows.Close())
	var applied bool
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT is_applied FROM goose_db_version WHERE version_id=20261001000003 ORDER BY id DESC LIMIT 1),false)`).Scan(&applied))
	var limited, unbounded string
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT 0.1234567::numeric(20,6)::text,0.1234567::numeric::text`).Scan(&limited, &unbounded))
	t.Logf("t58 migration applied=%t; numeric(20,6)=%s; numeric=%s", applied, limited, unbounded)
	require.Equal(t, "0.123457", limited)
	require.Equal(t, "0.1234567", unbounded)
	require.NoError(t, tx.Commit())
}
