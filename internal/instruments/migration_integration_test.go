package instruments_test

import (
	"context"
	"database/sql"
	"encoding/csv"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func instrumentDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	dsn := testdb.URL(t)
	u, err := url.Parse(dsn)
	require.NoError(t, err)
	schema := "t62_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	admin, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	_, err = admin.ExecContext(ctx, `CREATE SCHEMA `+schema)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, e := admin.ExecContext(ctx, `DROP SCHEMA `+schema+` CASCADE`)
		if e != nil {
			t.Error(e)
		}
		if e = admin.Close(); e != nil {
			t.Error(e)
		}
	})
	q := u.Query()
	q.Set("search_path", schema)
	q.Set("statement_timeout", "5000")
	q.Set("lock_timeout", "2000")
	q.Set("connect_timeout", "5")
	u.RawQuery = q.Encode()
	db, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		if e := db.Close(); e != nil {
			t.Error(e)
		}
	})
	_, err = db.ExecContext(ctx, `CREATE TABLE securities (id bigint PRIMARY KEY, supertype text, instrument_type text, instrument_category text, trade_code text, emitent_full_name text, last_day_of_appeal timestamptz, price_step float8)`)
	require.NoError(t, err)
	return db, u.String()
}
func instrumentGoose(t *testing.T, dsn, dir string, args ...string) (string, error) {
	t.Helper()
	binary, err := exec.LookPath("goose")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	command := []string{"-dir", dir, "postgres", dsn}
	command = append(command, args...)
	out, err := exec.CommandContext(ctx, binary, command...).CombinedOutput()
	return string(out), err
}
func instrumentMigrations(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"20261012000001_instrument_step_price.sql", "20261012000002_fill_instrument_step_price.sql"} {
		raw, err := os.ReadFile(filepath.Join("../../migrations", name))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), raw, 0600))
	}
	return dir
}
func instrumentRows(t *testing.T) [][]string {
	t.Helper()
	f, err := os.Open("../../spec/backlog/t-62. instrument-risk-specification/futures-step-price-manifest.csv")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, f.Close()) })
	rows, err := csv.NewReader(f).ReadAll()
	require.NoError(t, err)
	require.Len(t, rows, 161)
	return rows[1:]
}
func insertInstrument(t *testing.T, db *sql.DB, row []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, `INSERT INTO securities (id,trade_code,instrument_type,last_day_of_appeal,price_step,supertype,instrument_category) VALUES ($1,$2,$3,$4,$5,'Фьючерсы','Фьючерс')`, row[0], row[1], row[2], row[3], row[4])
	require.NoError(t, err)
}
func TestInstrumentMigrationResumeAndStore(t *testing.T) {
	t.Parallel()
	db, dsn := instrumentDB(t)
	dir := instrumentMigrations(t)
	out, err := instrumentGoose(t, dsn, dir, "up-to", "20261012000001")
	require.NoError(t, err, out)
	rows := instrumentRows(t)
	legacyID := rows[0][0]
	// Идентификаторы локальной БД не должны совпадать с manifest.
	for i := range rows {
		rows[i][0] = strconv.Itoa(1000000 + i)
	}
	const missing = 70
	for i, row := range rows {
		if i != missing {
			insertInstrument(t, db, row)
		}
	}
	initial, err := store.NewSecurities(db).FindBy(t.Context(), store.SecurityFilter{TradeCode: "CRU6"})
	require.NoError(t, err)
	require.Len(t, initial, 1)
	require.Nil(t, initial[0].StepPrice)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	// Старый manifest id может принадлежать посторонней строке: её менять нельзя.
	_, err = db.ExecContext(ctx, `INSERT INTO securities (id,trade_code,supertype,instrument_type,instrument_category,price_step) VALUES ($1,'OUTSIDE','Акции','share','share',0.01)`, legacyID)
	require.NoError(t, err)
	out, err = instrumentGoose(t, dsn, dir, "up")
	require.Error(t, err, out)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM securities WHERE step_price=1`).Scan(&count))
	require.Equal(t, missing, count)
	insertInstrument(t, db, rows[missing])
	out, err = instrumentGoose(t, dsn, dir, "up")
	require.NoError(t, err, out)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM securities WHERE step_price=1`).Scan(&count))
	require.Equal(t, 160, count)
	outside, err := store.NewSecurities(db).FindBy(ctx, store.SecurityFilter{TradeCode: "OUTSIDE"})
	require.NoError(t, err)
	require.Len(t, outside, 1)
	require.Nil(t, outside[0].StepPrice)
	require.InDelta(t, 0.01, *outside[0].PriceStep, 1e-15)
	// Повтор самого data SQL, а не только goose version skip, доказывает идемпотентность.
	raw, err := os.ReadFile(filepath.Join(dir, "20261012000002_fill_instrument_step_price.sql"))
	require.NoError(t, err)
	up := strings.Split(string(raw), "-- +goose Down")[0]
	statements := regexp.MustCompile(`(?s)WITH updated AS.*?FROM updated;`).FindAllString(up, -1)
	require.Len(t, statements, 160)
	for _, statement := range statements {
		_, err = db.ExecContext(ctx, statement)
		require.NoError(t, err)
	}
	repo := store.NewSecurities(db)
	found, err := repo.FindBy(ctx, store.SecurityFilter{TradeCode: "CRU6"})
	require.NoError(t, err)
	require.Len(t, found, 1)
	require.NotNil(t, found[0].StepPrice)
	require.Equal(t, "1", found[0].StepPrice.String())
	require.InDelta(t, 0.001, *found[0].PriceStep, 1e-15)
	all, err := repo.GetSecurities(ctx, "Фьючерсы")
	require.NoError(t, err)
	require.Len(t, all, 160)
	_, err = db.ExecContext(ctx, `UPDATE securities SET step_price=1.234567890123456789 WHERE trade_code='CRU6'`)
	require.NoError(t, err)
	found, err = repo.FindBy(ctx, store.SecurityFilter{TradeCode: "CRU6"})
	require.NoError(t, err)
	require.True(t, found[0].StepPrice.Equal(decimal.RequireFromString("1.234567890123456789")))
	out, err = instrumentGoose(t, dsn, dir, "down")
	require.Error(t, err, out) // rollback не уничтожает применённую конфигурацию
}
func TestInstrumentMigrationWrongIdentityAndConflict(t *testing.T) {
	t.Parallel()
	db, dsn := instrumentDB(t)
	dir := instrumentMigrations(t)
	out, err := instrumentGoose(t, dsn, dir, "up-to", "20261012000001")
	require.NoError(t, err, out)
	rows := instrumentRows(t)
	for _, row := range rows {
		insertInstrument(t, db, row)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	_, err = db.ExecContext(ctx, `UPDATE securities SET trade_code='WRONG' WHERE id=$1`, rows[0][0])
	require.NoError(t, err)
	out, err = instrumentGoose(t, dsn, dir, "up")
	require.Error(t, err, out)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(step_price) FROM securities`).Scan(&count))
	require.Zero(t, count)
	_, err = db.ExecContext(ctx, `UPDATE securities SET trade_code=$1,step_price=2 WHERE id=$2`, rows[0][1], rows[0][0])
	require.NoError(t, err)
	out, err = instrumentGoose(t, dsn, dir, "up")
	require.Error(t, err, out)
	var value string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT step_price::text FROM securities WHERE id=$1`, rows[0][0]).Scan(&value))
	require.Equal(t, "2", value)
}

func TestInstrumentMigrationIdentityGuards(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change string
	}{
		{"wrong_expiration", "UPDATE securities SET last_day_of_appeal=last_day_of_appeal + interval '1 day' WHERE id=$1"},
		{"null_expiration", "UPDATE securities SET last_day_of_appeal=NULL WHERE id=$1"},
		{"wrong_class", "UPDATE securities SET supertype='Акции' WHERE id=$1"},
		{"duplicate_pair", "INSERT INTO securities (id, trade_code, last_day_of_appeal, supertype) SELECT 9999999, trade_code, last_day_of_appeal, supertype FROM securities WHERE id=$1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, dsn := instrumentDB(t)
			dir := instrumentMigrations(t)
			out, err := instrumentGoose(t, dsn, dir, "up-to", "20261012000001")
			require.NoError(t, err, out)
			rows := instrumentRows(t)
			for _, row := range rows {
				insertInstrument(t, db, row)
			}
			_, err = db.ExecContext(t.Context(), tc.change, rows[0][0])
			require.NoError(t, err)
			out, err = instrumentGoose(t, dsn, dir, "up")
			require.Error(t, err, out)
			var count int
			require.NoError(t, db.QueryRowContext(t.Context(), "SELECT count(step_price) FROM securities").Scan(&count))
			require.Zero(t, count)
		})
	}
}
