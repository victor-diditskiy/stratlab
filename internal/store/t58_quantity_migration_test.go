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

const t58QuantityMigration = "20261001000003"

func t58MigrationDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	base := testdb.URL(t)
	name := "t58_migration_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	adminDSN := t58DSNWithDatabase(t, base, "postgres")
	admin, err := sql.Open("postgres", adminDSN)
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := admin.Close(); err != nil {
			t.Errorf("close T-58 migration admin connection: %v", err)
		}
	})
	require.NoError(t, admin.Ping())
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	t.Cleanup(func() {
		if _, err := admin.Exec(`DROP DATABASE "` + name + `" WITH (FORCE)`); err != nil {
			t.Errorf("drop T-58 disposable migration database: %v", err)
		}
	})
	dsn := t58DSNWithDatabase(t, base, name)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close T-58 migration connection: %v", err)
		}
	})
	require.NoError(t, db.Ping())
	output, err := t58RunMigration(t, dsn, "up-to", "20261001000002")
	require.NoError(t, err, output)
	return db, dsn
}

func t58DSNWithDatabase(t *testing.T, dsn, database string) string {
	t.Helper()
	if parsed, err := url.Parse(dsn); err == nil && (parsed.Scheme == "postgres" || parsed.Scheme == "postgresql") {
		parsed.Path = "/" + database
		return parsed.String()
	}
	fields := strings.Fields(dsn)
	for i, field := range fields {
		if strings.HasPrefix(field, "dbname=") {
			fields[i] = "dbname=" + database
			return strings.Join(fields, " ")
		}
	}
	t.Fatalf("TEST_DATABASE_URL must identify its database with URL path or dbname option")
	return ""
}

func t58RunMigration(t *testing.T, dsn, command, version string) (string, error) {
	t.Helper()
	goose, err := exec.LookPath("goose")
	require.NoError(t, err)
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	output, err := exec.Command(goose, "-dir", migrations, "postgres", dsn, command, version).CombinedOutput()
	return string(output), err
}

func TestT58MigrationPreservesFactsAndRejectsDown(t *testing.T) {
	db, dsn := t58MigrationDB(t)
	var serverVersion string
	require.NoError(t, db.QueryRow(`SELECT current_setting('server_version')`).Scan(&serverVersion))
	require.True(t, strings.HasPrefix(serverVersion, "14."), "expected PostgreSQL 14, got %s", serverVersion)

	robotID, positionID, identityID, orderID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	_, err := db.Exec(`INSERT INTO robots(id,name,strategy_type,symbol,exchange,status,account_id)
		VALUES ($1,'t58-migration','t58','T58@TEST','test','stopped','t58-account')`, robotID)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO finam_positions(id,robot_id,symbol,side,status,account_id)
		VALUES ($1,$2,'T58@TEST','BUY','open','t58-account')`, positionID, robotID)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO finam_order_identities(id,account_id,order_id,robot_id,position_id,symbol,side,observed_filled_quantity)
		VALUES ($1,'t58-account','t58-order',$2,$3,'T58@TEST','BUY',0.123456)`, identityID, robotID, positionID.String())
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO finam_orders(id,account_id,identity_id,source_order_id,robot_id,position_id,side,symbol,status,quantity,filled_quantity)
		VALUES ($1,'t58-account',$2,'t58-order',$3,$4::text,'BUY','T58@TEST','FILLED',2,0.123456)`, orderID, identityID, robotID, positionID)
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE finam_order_identities SET primary_order_row_id=$2 WHERE id=$1`, identityID, orderID)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO finam_order_identities(id,account_id,order_id,robot_id,position_id,symbol,side,observed_filled_quantity)
		VALUES ($1,'t58-account','t58-absent',$2,$3::text,'T58@TEST','BUY',NULL)`, uuid.New(), robotID, positionID)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO finam_trades(trade_id,order_id,position_id,robot_id,symbol,side,price,size,transact_at,account_id)
		VALUES ('t58-trade','t58-order',$1,$2,'T58@TEST','BUY',100,1.234567,'2026-10-01T00:00:00Z','t58-account')`, positionID, robotID)
	require.NoError(t, err)

	output, err := t58RunMigration(t, dsn, "up-to", t58QuantityMigration)
	require.NoError(t, err, output)
	var legacyOrderFill, legacyIdentityFill string
	require.NoError(t, db.QueryRow(`SELECT filled_quantity::text FROM finam_orders WHERE id=$1`, orderID).Scan(&legacyOrderFill))
	require.Equal(t, "0.123456", legacyOrderFill, "migration must preserve the legacy order fill")
	require.NoError(t, db.QueryRow(`SELECT observed_filled_quantity::text FROM finam_order_identities WHERE id=$1`, identityID).Scan(&legacyIdentityFill))
	require.Equal(t, "0.123456", legacyIdentityFill, "migration must preserve the legacy identity evidence")
	for _, column := range []struct{ table, name string }{{"finam_orders", "filled_quantity"}, {"finam_order_identities", "observed_filled_quantity"}} {
		var precision, scale sql.NullInt64
		require.NoError(t, db.QueryRow(`SELECT numeric_precision,numeric_scale FROM information_schema.columns
			WHERE table_schema='public' AND table_name=$1 AND column_name=$2`, column.table, column.name).Scan(&precision, &scale))
		require.False(t, precision.Valid, "%s.%s must be unconstrained NUMERIC precision", column.table, column.name)
		require.False(t, scale.Valid, "%s.%s must be unconstrained NUMERIC scale", column.table, column.name)
	}

	largestValue := strings.Repeat("9", 131072) + "." + strings.Repeat("9", 16383)
	for _, value := range []string{"0.1234567", "1e131071", "1e-16383", largestValue} {
		for _, target := range []struct {
			table, column string
			id            uuid.UUID
		}{
			{"finam_orders", "filled_quantity", orderID},
			{"finam_order_identities", "observed_filled_quantity", identityID},
		} {
			_, err = db.Exec(`UPDATE `+target.table+` SET `+target.column+`=$1::numeric WHERE id=$2`, value, target.id)
			require.NoError(t, err, target.table+"."+target.column+" value "+value)
			var exact bool
			err = db.QueryRow(`SELECT `+target.column+`=$1::numeric FROM `+target.table+` WHERE id=$2`, value, target.id).Scan(&exact)
			require.NoError(t, err)
			require.True(t, exact, target.table+"."+target.column+" must preserve exact numeric value")
		}
	}

	var absent sql.NullString
	require.NoError(t, db.QueryRow(`SELECT observed_filled_quantity::text FROM finam_order_identities WHERE order_id='t58-absent'`).Scan(&absent))
	require.False(t, absent.Valid, "NULL identity observation must remain absent")
	var preservedOrder, preservedIdentity string
	require.NoError(t, db.QueryRow(`SELECT id::text FROM finam_orders WHERE identity_id=$1 AND source_order_id='t58-order'`, identityID).Scan(&preservedOrder))
	require.Equal(t, orderID.String(), preservedOrder)
	require.NoError(t, db.QueryRow(`SELECT order_id FROM finam_order_identities WHERE id=$1`, identityID).Scan(&preservedIdentity))
	require.Equal(t, "t58-order", preservedIdentity)
	var tradeSize string
	require.NoError(t, db.QueryRow(`SELECT size::text FROM finam_trades WHERE trade_id='t58-trade' AND account_id='t58-account'`).Scan(&tradeSize))
	require.Equal(t, "1.234567", tradeSize)

	output, err = t58RunMigration(t, dsn, "down-to", "20261001000002")
	require.Error(t, err)
	require.Contains(t, output, "T-58 exact decimal DOWN migration is forbidden")
	var version int64
	require.NoError(t, db.QueryRow(`SELECT version_id FROM goose_db_version WHERE is_applied ORDER BY id DESC LIMIT 1`).Scan(&version))
	require.EqualValues(t, 20261001000003, version)
	for _, column := range []struct{ table, name string }{{"finam_orders", "filled_quantity"}, {"finam_order_identities", "observed_filled_quantity"}} {
		var precision, scale sql.NullInt64
		require.NoError(t, db.QueryRow(`SELECT numeric_precision,numeric_scale FROM information_schema.columns
			WHERE table_schema='public' AND table_name=$1 AND column_name=$2`, column.table, column.name).Scan(&precision, &scale))
		require.False(t, precision.Valid, "%s.%s type must remain unchanged after refused DOWN", column.table, column.name)
		require.False(t, scale.Valid, "%s.%s type must remain unchanged after refused DOWN", column.table, column.name)
	}
	var exactAfterDownRefusal bool
	require.NoError(t, db.QueryRow(`SELECT filled_quantity=$1::numeric FROM finam_orders WHERE id=$2`, largestValue, orderID).Scan(&exactAfterDownRefusal))
	require.True(t, exactAfterDownRefusal, "refused down must preserve schema/data state")
}
