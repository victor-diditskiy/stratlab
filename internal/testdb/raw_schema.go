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

// isolatedRawSchema использует только проверенную *_test БД и собственную schema каждого теста.
func RawTradeDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := URL(t)
	admin, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, admin.Close()) })
	schema := "t53_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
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
	for _, name := range []string{"20261010000001_t53_finam_raw_intake.sql", "20261010000002_t53_finam_raw_dispositions.sql", "20261010000003_t53_raw_trade_attribution_history.sql", "20261011000001_t53_raw_numeric_evidence.sql"} {
		_, helperPath, _, ok := runtime.Caller(0)
		require.True(t, ok)
		migration, err := os.ReadFile(filepath.Join(filepath.Dir(helperPath), "../../migrations", name))
		require.NoError(t, err)
		up := strings.Split(string(migration), "-- +goose Down")[0]
		up = strings.ReplaceAll(up, "public.", schema+".")
		_, err = db.ExecContext(ctx, up)
		require.NoError(t, err)
	}
	return db
}
