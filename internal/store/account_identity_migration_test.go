package store

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func t63OpenDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	require.NoError(t, db.PingContext(t.Context()))
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

func t63MigrationFixtureDB(t *testing.T, initialVersion ...string) (*sql.DB, string) {
	t.Helper()
	baseDSN := testdb.URL(t)
	name := "t63_migration_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	adminDSN := t63MigrationDSN(t, baseDSN, "postgres")
	fixtureDSN := t63MigrationDSN(t, baseDSN, name)
	admin, err := sql.Open("postgres", adminDSN)
	require.NoError(t, err)
	require.NoError(t, admin.Ping())
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	db, err := sql.Open("postgres", fixtureDSN)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	t.Cleanup(func() {
		_ = db.Close()
		_, _ = admin.Exec(`DROP DATABASE IF EXISTS "` + name + `" WITH (FORCE)`)
		_ = admin.Close()
	})
	version := "20260926000002"
	if len(initialVersion) != 0 {
		version = initialVersion[0]
	}
	t63RunMigration(t, fixtureDSN, version)
	return db, fixtureDSN
}

func t63MigrationDSN(t *testing.T, dsn, database string) string {
	t.Helper()
	parsed, err := url.Parse(dsn)
	require.NoError(t, err)
	if parsed.Scheme == "postgres" || parsed.Scheme == "postgresql" {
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
	return strings.TrimSpace(dsn + " dbname=" + database)
}

func t63RunMigration(t *testing.T, dsn, version string) {
	t.Helper()
	output, err := t63RunMigrationResult(t, dsn, version)
	require.NoError(t, err, "goose up-to %s failed: %s", version, output)
}

func t63RunMigrationResult(t *testing.T, dsn, version string) (string, error) {
	t.Helper()
	goose, err := exec.LookPath("goose")
	require.NoError(t, err)
	migrations, err := filepath.Abs("../../migrations")
	require.NoError(t, err)
	cmd := exec.Command(goose, "-dir", migrations, "postgres", dsn, "up-to", version)
	output, err := cmd.CombinedOutput()
	return string(output), err
}

func t63LegacyRobots(t *testing.T, db *sql.DB) (string, string, string, string, string) {
	t.Helper()
	r1, r2, run2 := uuid.NewString(), uuid.NewString(), uuid.NewString()
	p1, p2 := uuid.NewString(), uuid.NewString()
	_, err := db.Exec(`INSERT INTO robots(id,name,strategy_type,symbol,exchange,status)
		VALUES ($1,'t63-migration-r1','t63','X','test','stopped'),($2,'t63-migration-r2','t63','X','test','stopped')`, r1, r2)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO robot_runs(id,robot_id,status) VALUES ($1,$2,'started')`, run2, r2)
	require.NoError(t, err)
	for _, row := range []struct{ id, robot string }{{p1, r1}, {p2, r2}} {
		_, err = db.Exec(`INSERT INTO finam_positions(id,robot_id,symbol,side,status,exchange)
			VALUES ($1,$2,'X','BUY','open','test')`, row.id, row.robot)
		require.NoError(t, err)
	}
	return r1, r2, run2, p1, p2
}

func t63MigrationSQL(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../migrations/20261001000001_t63_account_identity.sql")
	require.NoError(t, err)
	return string(b)
}

func t63D3MigrationSQL(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../migrations/20261001000002_t63_broker_identity.sql")
	require.NoError(t, err)
	return string(b)
}

func TestT63D3Conservation(t *testing.T) {
	db := t63OpenDB(t)
	for _, column := range []string{"source_order_id", "source_exec_id", "identity_id", "legacy_source"} {
		var n int
		require.NoError(t, db.QueryRow(`SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name='finam_orders' AND column_name=$1`, column).Scan(&n))
		require.Equal(t, 1, n)
	}
	var orphaned int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders o LEFT JOIN finam_order_identities i ON i.account_id=o.account_id AND i.id=o.identity_id WHERE i.id IS NULL`).Scan(&orphaned))
	require.Zero(t, orphaned)
	sqlText := t63D3MigrationSQL(t)
	require.Contains(t, sqlText, "source_order_id")
	require.Contains(t, sqlText, "source_exec_id")
	require.Contains(t, sqlText, "unresolved_legacy")
	require.Contains(t, sqlText, "unsafe D3 down migration is forbidden")
}

func TestT63_AC_DATA_001_Store(t *testing.T) {
	db := t63OpenDB(t)
	for _, table := range []string{"robots", "finam_positions", "finam_orders", "finam_trades"} {
		var nullable string
		require.NoError(t, db.QueryRow(`SELECT is_nullable FROM information_schema.columns WHERE table_schema='public' AND table_name=$1 AND column_name='account_id'`, table).Scan(&nullable))
		require.Equal(t, "NO", nullable)
	}
	sqlText := t63MigrationSQL(t)
	for _, table := range []string{"robots", "finam_positions", "finam_orders", "finam_trades"} {
		require.Contains(t, sqlText, "UPDATE public."+table+" SET account_id = '1993176'")
	}
}

func TestT63_AC_DATA_002_Store(t *testing.T) {
	sqlText := t63MigrationSQL(t)
	require.NotContains(t, sqlText, "FOREIGN KEY (position_id)")
	require.NotContains(t, sqlText, "FOREIGN KEY (robot_id, account_id) REFERENCES public.robots(id, account_id) ON DELETE CASCADE")
	require.Contains(t, sqlText, "Existing owners должны быть согласованы")

	t.Run("absent legacy parents survive D1", func(t *testing.T) {
		db, dsn := t63MigrationFixtureDB(t)
		r1, _, _, p1, _ := t63LegacyRobots(t, db)
		orphanRobotID, orphanPositionID := uuid.NewString(), uuid.NewString()
		_, err := db.Exec(`INSERT INTO finam_orders(order_id,robot_id,position_id,side,symbol)
			VALUES ('orphan-order',$1,$2,'BUY','X')`, r1, p1)
		require.NoError(t, err)
		_, err = db.Exec(`INSERT INTO finam_trades(trade_id,order_id,position_id,robot_id,run_id,symbol,side,price,size,transact_at)
			VALUES ('orphan-trade','orphan-order',$1,$2,$3,'X','BUY',1,1,NOW())`, orphanPositionID, orphanRobotID, uuid.NewString())
		require.NoError(t, err)
		t63RunMigration(t, dsn, "20261001000001")
		var orderAccount, tradeAccount string
		require.NoError(t, db.QueryRow(`SELECT account_id FROM finam_orders WHERE order_id='orphan-order'`).Scan(&orderAccount))
		require.NoError(t, db.QueryRow(`SELECT account_id FROM finam_trades WHERE trade_id='orphan-trade'`).Scan(&tradeAccount))
		require.Equal(t, "1993176", orderAccount)
		require.Equal(t, "1993176", tradeAccount)
	})
}

func TestT63_AC_DATA_003_Store(t *testing.T) {
	for _, entity := range []string{"order", "trade"} {
		for _, edge := range []string{"position", "run"} {
			t.Run(entity+"_"+edge+"_owner_conflict", func(t *testing.T) {
				db, dsn := t63MigrationFixtureDB(t)
				r1, _, run2, p1, p2 := t63LegacyRobots(t, db)
				positionID := p1
				runID := any(nil)
				if edge == "position" {
					positionID = p2
				} else {
					runID = run2
				}
				var err error
				if entity == "order" {
					_, err = db.Exec(`INSERT INTO finam_orders(order_id,robot_id,run_id,position_id,side,symbol)
						VALUES ('conflict-order',$1,$2,$3,'BUY','X')`, r1, runID, positionID)
				} else {
					_, err = db.Exec(`INSERT INTO finam_trades(trade_id,order_id,position_id,robot_id,run_id,symbol,side,price,size,transact_at)
						VALUES ('conflict-trade','conflict-order',$1,$2,$3,'X','BUY',1,1,NOW())`, positionID, r1, runID)
				}
				require.NoError(t, err)
				output, migrationErr := t63RunMigrationResult(t, dsn, "20261001000001")
				require.Error(t, migrationErr)
				want := "inconsistent order/trade " + edge + " owner"
				require.Contains(t, output, want)
				var accountColumnCount, facts int
				require.NoError(t, db.QueryRow(`SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name='robots' AND column_name='account_id'`).Scan(&accountColumnCount))
				require.Zero(t, accountColumnCount, "D1 failure must roll back schema changes")
				if entity == "order" {
					require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders WHERE order_id='conflict-order'`).Scan(&facts))
				} else {
					require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_trades WHERE trade_id='conflict-trade'`).Scan(&facts))
				}
				require.Equal(t, 1, facts, "D1 failure must preserve source fact")
			})
		}
	}
}

func TestT63D3GroupsAllLegacyEvidence(t *testing.T) {
	for _, latest := range []string{"proved-pair", "same-id-pair"} {
		t.Run("latest_"+latest, func(t *testing.T) {
			db, dsn := t63MigrationFixtureDB(t)
			r1, _, _, p1, _ := t63LegacyRobots(t, db)
			t63RunMigration(t, dsn, "20261001000001")
			pairID, sameID := uuid.NewString(), uuid.NewString()
			pairTime, sameTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
			if latest == "proved-pair" {
				pairTime, sameTime = sameTime, pairTime
			}
			insert := func(id, orderID string, at time.Time, filled int) {
				t.Helper()
				_, err := db.Exec(`INSERT INTO finam_orders(id,account_id,order_id,exec_id,robot_id,position_id,side,symbol,quantity,filled_quantity,transact_at,created_at)
					VALUES ($1,'1993176',$2,'legacy-E',$3,$4,'BUY','X',3,$5,$6,$6)`, id, orderID, r1, p1, filled, at)
				require.NoError(t, err)
			}
			insert(pairID, "legacy-O", pairTime, 1)
			insert(sameID, "legacy-E", sameTime, 3)
			unknownID := uuid.NewString()
			_, err := db.Exec(`INSERT INTO finam_orders(id,account_id,order_id,robot_id,position_id,side,symbol,quantity,filled_quantity)
				VALUES ($1,'1993176','unknown-raw',$2,$3,'BUY','X',2,2)`, unknownID, r1, p1)
			require.NoError(t, err)
			t63RunMigration(t, dsn, "20261001000002")

			var identities, history int
			require.NoError(t, db.QueryRow(`SELECT count(DISTINCT identity_id),count(*) FROM finam_orders WHERE source_exec_id='legacy-E'`).Scan(&identities, &history))
			require.Equal(t, 1, identities)
			require.Equal(t, 2, history)
			var orderAlias, execAlias, primaryID string
			var unresolved bool
			var observed decimal.Decimal
			require.NoError(t, db.QueryRow(`SELECT order_id,exec_id,primary_order_row_id::text,unresolved_legacy,observed_filled_quantity
				FROM finam_order_identities WHERE account_id='1993176' AND exec_id='legacy-E'`).Scan(&orderAlias, &execAlias, &primaryID, &unresolved, &observed))
			require.Equal(t, "legacy-O", orderAlias)
			require.Equal(t, "legacy-E", execAlias)
			require.False(t, unresolved)
			require.Equal(t, int64(3), observed.IntPart())
			wantPrimary := sameID
			if latest == "proved-pair" {
				wantPrimary = pairID
			}
			require.Equal(t, wantPrimary, primaryID, "primary payload selection is independent from alias aggregation")
			var sourceIDs int
			require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders WHERE id IN ($1,$2) AND source_order_id IS NOT NULL AND legacy_source`, pairID, sameID).Scan(&sourceIDs))
			require.Equal(t, 2, sourceIDs, "all legacy rows and source aliases remain available")
			var rawOrder, unknownIdentity string
			require.NoError(t, db.QueryRow(`SELECT source_order_id,identity_id::text FROM finam_orders WHERE id=$1`, unknownID).Scan(&rawOrder, &unknownIdentity))
			require.Equal(t, unknownID, unknownIdentity)
			var unknownOrder, unknownExec sql.NullString
			var unknownUnresolved bool
			require.NoError(t, db.QueryRow(`SELECT order_id,exec_id,unresolved_legacy FROM finam_order_identities WHERE id=$1`, unknownID).Scan(&unknownOrder, &unknownExec, &unknownUnresolved))
			require.Equal(t, "unknown-raw", rawOrder)
			require.False(t, unknownOrder.Valid)
			require.False(t, unknownExec.Valid)
			require.True(t, unknownUnresolved)
		})
	}
}

func TestT63D3RejectsConflictingLegacyGroups(t *testing.T) {
	for _, conflict := range []string{"owners", "proved-aliases"} {
		t.Run(conflict, func(t *testing.T) {
			db, dsn := t63MigrationFixtureDB(t)
			r1, r2, _, p1, p2 := t63LegacyRobots(t, db)
			t63RunMigration(t, dsn, "20261001000001")
			first, second := uuid.NewString(), uuid.NewString()
			firstOrder, secondOrder := "legacy-O", "legacy-E"
			secondRobot, secondPosition := r1, p1
			if conflict == "owners" {
				secondRobot, secondPosition = r2, p2
			} else {
				secondOrder = "other-O"
			}
			for _, row := range []struct{ id, order, robot, position string }{
				{first, firstOrder, r1, p1}, {second, secondOrder, secondRobot, secondPosition},
			} {
				_, err := db.Exec(`INSERT INTO finam_orders(id,account_id,order_id,exec_id,robot_id,position_id,side,symbol,quantity,filled_quantity)
					VALUES ($1,'1993176',$2,'legacy-E',$3,$4,'BUY','X',1,1)`, row.id, row.order, row.robot, row.position)
				require.NoError(t, err)
			}
			output, err := t63RunMigrationResult(t, dsn, "20261001000002")
			require.Error(t, err)
			if conflict == "owners" {
				require.Contains(t, output, "conflicting legacy identity group owners")
			} else {
				require.Contains(t, output, "conflicting proved legacy O/E pairs")
			}
			var identityTable, unchanged int
			require.NoError(t, db.QueryRow(`SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name='finam_order_identities'`).Scan(&identityTable))
			require.Zero(t, identityTable, "failed D3 must roll back schema and identity writes")
			require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders WHERE id IN ($1,$2)`, first, second).Scan(&unchanged))
			require.Equal(t, 2, unchanged)
		})
	}
}

// Source marker проверяется на истории до nullable exec_id, а не на готовой runtime schema.
func TestT63D3SourceMarker(t *testing.T) {
	for _, history := range []struct{ name, orderID, execID string }{
		{"E-only до exec_id", "", "X"},
		{"O/E до exec_id", "X", "Z"},
	} {
		for _, emptyExec := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/empty=%v", history.name, emptyExec), func(t *testing.T) {
				db, dsn := t63MigrationFixtureDB(t, "20260912000001")
				robot, _, _, position, _ := t63LegacyRobots(t, db)
				unknown, empty := uuid.NewString(), uuid.NewString()
				// Исторический executor 41f7a98:orderIDOf сохранял O, иначе E в одну колонку.
				raw := history.orderID
				if raw == "" {
					raw = history.execID
				}
				require.Equal(t, "X", raw, "разные broker facts дали одинаковый persisted input")
				for _, row := range []struct{ id, raw string }{{unknown, raw}, {empty, ""}} {
					// Оба реальных происхождения старого writer сохраняли одинаковый raw без типа.
					_, err := db.Exec(`INSERT INTO finam_orders(id,order_id,robot_id,position_id,side,symbol,quantity,filled_quantity)
       VALUES($1,$2,$3,$4,'BUY','X',3,2)`, row.id, row.raw, robot, position)
					require.NoError(t, err)
				}
				t63RunMigration(t, dsn, "20260916000001")
				var nullable sql.NullString
				require.NoError(t, db.QueryRow(`SELECT exec_id FROM finam_orders WHERE id=$1`, unknown).Scan(&nullable))
				require.False(t, nullable.Valid, "nullable migration не выдумывает exec_id")
				if emptyExec {
					_, err := db.Exec(`UPDATE finam_orders SET exec_id='' WHERE id IN ($1,$2)`, unknown, empty)
					require.NoError(t, err)
				}
				t63RunMigration(t, dsn, "20261001000001")
				pair, same := uuid.NewString(), uuid.NewString()
				for i, row := range []struct{ id, raw string }{{pair, "O"}, {same, "E"}} {
					at := time.Date(2025, 1, 1+i, 0, 0, 0, 0, time.UTC)
					if emptyExec {
						at = time.Date(2025, 1, 2-i, 0, 0, 0, 0, time.UTC)
					}
					_, err := db.Exec(`INSERT INTO finam_orders(id,account_id,order_id,exec_id,robot_id,position_id,side,symbol,quantity,filled_quantity,transact_at)
      VALUES($1,'1993176',$2,'E',$3,$4,'BUY','X',3,$5,$6)`, row.id, row.raw, robot, position, i+1, at)
					require.NoError(t, err)
				}
				// Отдельная E-only группа, без доказанного O из соседней source строки.
				eOnly := uuid.NewString()
				_, err := db.Exec(`INSERT INTO finam_orders(id,account_id,order_id,exec_id,robot_id,position_id,side,symbol)
					VALUES($1,'1993176','E-only','E-only',$2,$3,'BUY','X')`, eOnly, robot, position)
				require.NoError(t, err)
				_, err = db.Exec(`UPDATE finam_positions SET open_order_id='X',entry_fill_price=12,profit=7 WHERE id=$1`, position)
				require.NoError(t, err)
				before := sourceMarkerSnapshot(t, db, false)
				var positionBefore string
				require.NoError(t, db.QueryRow(`SELECT to_jsonb(p)::text FROM finam_positions p WHERE id=$1`, position).Scan(&positionBefore))
				t63RunMigration(t, dsn, "20261001000002")
				reader, err := sql.Open("postgres", dsn)
				require.NoError(t, err)
				defer reader.Close()
				require.Equal(t, before, sourceMarkerSnapshot(t, reader, true), "source UUID/raw/NULL/refs/facts сохранены")
				var positionAfter string
				require.NoError(t, reader.QueryRow(`SELECT (to_jsonb(p)-'open_order_identity_id'-'close_order_identity_id')::text FROM finam_positions p WHERE id=$1`, position).Scan(&positionAfter))
				require.Equal(t, positionBefore, positionAfter)
				for _, id := range []string{unknown, empty} {
					var marker, identityMarker bool
					var o, e sql.NullString
					var ref string
					require.NoError(t, reader.QueryRow(`SELECT s.legacy_identity_unresolved,i.unresolved_legacy,i.order_id,i.exec_id,i.id::text
       FROM finam_orders s JOIN finam_order_identities i ON i.id=s.identity_id WHERE s.id=$1`, id).Scan(&marker, &identityMarker, &o, &e, &ref))
					require.True(t, marker)
					require.True(t, identityMarker)
					require.False(t, o.Valid)
					require.False(t, e.Valid)
					require.Equal(t, id, ref)
				}
				var typedCount int
				var o, e string
				var filled decimal.Decimal
				require.NoError(t, reader.QueryRow(`SELECT count(*) FROM finam_orders WHERE id IN ($1,$2) AND NOT legacy_identity_unresolved`, pair, same).Scan(&typedCount))
				require.Equal(t, 2, typedCount)
				require.NoError(t, reader.QueryRow(`SELECT order_id,exec_id,observed_filled_quantity FROM finam_order_identities WHERE exec_id='E'`).Scan(&o, &e, &filled))
				require.Equal(t, "O", o)
				require.Equal(t, "E", e)
				require.True(t, filled.Equal(decimal.NewFromInt(2)))
				var openRef string
				require.NoError(t, reader.QueryRow(`SELECT open_order_identity_id::text FROM finam_positions WHERE id=$1`, position).Scan(&openRef))
				require.Equal(t, unknown, openRef)
				var eOnlyMarker bool
				var eOnlyOrder sql.NullString
				require.NoError(t, reader.QueryRow(`SELECT s.legacy_identity_unresolved,i.order_id FROM finam_orders s
					JOIN finam_order_identities i ON i.id=s.identity_id WHERE s.id=$1`, eOnly).Scan(&eOnlyMarker, &eOnlyOrder))
				require.False(t, eOnlyMarker)
				require.False(t, eOnlyOrder.Valid, "E-only source не выдумывает O")
			})
		}
	}
}

func sourceMarkerSnapshot(t *testing.T, db *sql.DB, migrated bool) string {
	t.Helper()
	oid, eid := "order_id", "exec_id"
	if migrated {
		oid, eid = "source_order_id", "source_exec_id"
	}
	// Имена столбцов — закрытый набор, не внешние входы.
	query := `SELECT COALESCE(jsonb_agg(jsonb_build_object('id',id,'account',account_id,'raw',` + oid + `,'exec',` + eid + `,
 'robot',robot_id,'run',run_id,'position',position_id,'side',side,'symbol',symbol,'status',status,
 'quantity',quantity,'filled',filled_quantity,'transact',transact_at,'created',created_at) ORDER BY id),'[]'::jsonb)::text FROM finam_orders`
	var result string
	require.NoError(t, db.QueryRow(query).Scan(&result))
	return result
}

func TestT63D3SourceMarkerGuards(t *testing.T) {
	db, dsn := t63MigrationFixtureDB(t)
	robot, _, _, position, _ := t63LegacyRobots(t, db)
	t63RunMigration(t, dsn, "20261001000001")
	unknown, typed := uuid.NewString(), uuid.NewString()
	_, err := db.Exec(`INSERT INTO finam_orders(id,account_id,order_id,exec_id,robot_id,position_id,side,symbol)
 VALUES($1,'1993176','unknown',NULL,$3,$4,'BUY','X'),($2,'1993176','O','E',$3,$4,'BUY','X')`, unknown, typed, robot, position)
	require.NoError(t, err)
	t63RunMigration(t, dsn, "20261001000002")
	reader, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer reader.Close()
	snapshot := func() string {
		var v string
		require.NoError(t, reader.QueryRow(`SELECT jsonb_agg(to_jsonb(o) ORDER BY id)::text FROM finam_orders o`).Scan(&v))
		return v
	}
	before := snapshot()
	cases := []struct {
		name, query string
		args        []any
	}{
		{"insert true", `INSERT INTO finam_orders(account_id,identity_id,source_order_id,position_id,side,symbol,legacy_identity_unresolved) VALUES('1993176',$1,'new',$2,'BUY','X',true)`, []any{typed, position}},
		{"true to false", `UPDATE finam_orders SET legacy_identity_unresolved=false WHERE id=$1`, []any{unknown}},
		{"false to true", `UPDATE finam_orders SET legacy_identity_unresolved=true WHERE id=$1`, []any{typed}},
		{"raw", `UPDATE finam_orders SET source_order_id='replacement' WHERE id=$1`, []any{unknown}},
		{"exec", `UPDATE finam_orders SET source_exec_id='E-new' WHERE id=$1`, []any{unknown}},
		{"account", `UPDATE finam_orders SET account_id='another' WHERE id=$1`, []any{unknown}},
		{"parent", `UPDATE finam_orders SET position_id=NULL WHERE id=$1`, []any{unknown}},
		{"identity", `UPDATE finam_orders SET identity_id=$2 WHERE id=$1`, []any{unknown, typed}},
		{"fill", `UPDATE finam_orders SET filled_quantity=99 WHERE id=$1`, []any{unknown}},
		{"delete", `DELETE FROM finam_orders WHERE id=$1`, []any{unknown}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tx, e := db.Begin()
			require.NoError(t, e)
			_, e = tx.Exec(tc.query, tc.args...)
			require.Error(t, e)
			require.Contains(t, e.Error(), "t63:", "отказ trigger, не случайная FK ошибка")
			require.NoError(t, tx.Rollback())
			require.Equal(t, before, snapshot())
		})
	}
	for _, idx := range []string{"idx_t63_unknown_source_raw", "idx_t63_unknown_source_position"} {
		var def, predicate string
		require.NoError(t, reader.QueryRow(`SELECT pg_get_indexdef(indexrelid),pg_get_expr(indpred,indrelid) FROM pg_index WHERE indexrelid=$1::regclass`, idx).Scan(&def, &predicate))
		require.Equal(t, "legacy_identity_unresolved", predicate)
		require.Contains(t, def, "USING btree (account_id,")
	}
	_, err = db.Exec(`UPDATE finam_orders SET filled_quantity=2 WHERE id=$1`, typed)
	require.NoError(t, err)
	var fill decimal.Decimal
	require.NoError(t, reader.QueryRow(`SELECT filled_quantity FROM finam_orders WHERE id=$1`, typed).Scan(&fill))
	require.True(t, fill.Equal(decimal.NewFromInt(2)))
	var nullable, def string
	require.NoError(t, reader.QueryRow(`SELECT is_nullable,column_default FROM information_schema.columns WHERE table_name='finam_orders' AND column_name='legacy_identity_unresolved'`).Scan(&nullable, &def))
	require.Equal(t, "NO", nullable)
	require.Equal(t, "false", def)
}

// Проверяется conservation всех исходных столбцов, а не только количество строк.
func TestT63R11MigrationContracts(t *testing.T) {
	t.Run("AC_DATA_001", t63R14MigrationConservation)
	t.Run("AC_DATA_002", func(t *testing.T) {
		db, dsn := t63MigrationFixtureDB(t)
		at := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
		for i, position := range []string{"", uuid.NewString()} {
			_, err := db.Exec(`INSERT INTO finam_orders(id,order_id,exec_id,position_id,side,symbol,status,quantity,filled_quantity,transact_at)
    VALUES($1,$2,$3,$4,'BUY','X','NEW',2,1.25,$5)`, uuid.NewString(), fmt.Sprintf("orphan-O-%d", i), fmt.Sprintf("orphan-E-%d", i), position, at)
			require.NoError(t, err)
		}
		for i, order := range []any{nil, "", "missing-order"} {
			var run any = uuid.NewString()
			if i == 0 {
				run = nil
			}
			_, err := db.Exec(`INSERT INTO finam_trades(trade_id,order_id,position_id,robot_id,run_id,symbol,side,price,size,transact_at)
    VALUES($1,$2,$3,$4,$5,'X','BUY',10.125,1.25,$6)`, fmt.Sprintf("orphan-T-%d", i), order, uuid.NewString(), uuid.NewString(), run, at)
			require.NoError(t, err)
		}
		snapshot := func(migrated bool) string {
			orderExpr, tradeExpr := "to_jsonb(o)", "to_jsonb(t)"
			if migrated {
				orderExpr = `(to_jsonb(o)-'account_id'-'identity_id'-'legacy_source'-'legacy_identity_unresolved'-'source_order_id'-'source_exec_id') || jsonb_build_object('order_id',o.source_order_id,'exec_id',o.source_exec_id)`
				tradeExpr = `to_jsonb(t)-'account_id'-'order_identity_id'-'legacy_source'`
			}
			var value string
			require.NoError(t, db.QueryRow(`SELECT jsonb_build_object('orders',(SELECT jsonb_agg(`+orderExpr+` ORDER BY o.id) FROM finam_orders o),'trades',(SELECT jsonb_agg(`+tradeExpr+` ORDER BY t.trade_id) FROM finam_trades t),'robots',(SELECT count(*) FROM robots),'runs',(SELECT count(*) FROM robot_runs),'positions',(SELECT count(*) FROM finam_positions))::text`).Scan(&value))
			return value
		}
		before := snapshot(false)
		t63RunMigration(t, dsn, "20261002000001")
		require.JSONEq(t, before, snapshot(true))
		var wrong int
		require.NoError(t, db.QueryRow(`SELECT (SELECT count(*) FROM finam_orders WHERE account_id <> '1993176' OR NOT legacy_source)+(SELECT count(*) FROM finam_trades WHERE account_id <> '1993176' OR NOT legacy_source)`).Scan(&wrong))
		require.Zero(t, wrong)
	})
}

func t63R14MigrationConservation(t *testing.T) {
	for _, process := range []string{"absent", "B"} {
		t.Run(process, func(t *testing.T) {
			t.Setenv("FINAM_ACCOUNT_ID", process)
			if process == "absent" {
				require.NoError(t, os.Unsetenv("FINAM_ACCOUNT_ID"))
			}
			db, dsn := t63MigrationFixtureDB(t)
			robotStatuses := []string{"running", "stopped", "error", "pending_stop", "terminated"}
			for i, status := range []string{"draft", "opening", "open", "closing", "closed", "failed"} {
				robot, position, run := uuid.NewString(), uuid.NewString(), uuid.NewString()
				oid, eid := fmt.Sprintf("O-%d", i), fmt.Sprintf("E-%d", i)
				_, err := db.Exec(`INSERT INTO robots(id,name,strategy_type,symbol,exchange,status,config,metadata) VALUES($1,$2,'test','X','test',$3,'{"a":1}','{"m":2}')`, robot, fmt.Sprintf("legacy-%d", i), robotStatuses[i%len(robotStatuses)])
				require.NoError(t, err)
				_, err = db.Exec(`INSERT INTO robot_runs(id,robot_id,status) VALUES($1,$2,'stopped')`, run, robot)
				require.NoError(t, err)
				_, err = db.Exec(`INSERT INTO finam_positions(id,robot_id,run_id,symbol,side,status,exchange,open_order_id,size,signal_entry_price) VALUES($1,$2,$3,'X','BUY',$4,'test',$5,2,100)`, position, robot, run, status, oid)
				require.NoError(t, err)
				_, err = db.Exec(`INSERT INTO finam_orders(order_id,exec_id,robot_id,run_id,position_id,symbol,side,quantity,filled_quantity,status) VALUES($1,$2,$3,$4,$5,'X','BUY',2,1,'NEW')`, oid, eid, robot, run, position)
				require.NoError(t, err)
				_, err = db.Exec(`INSERT INTO finam_trades(trade_id,order_id,robot_id,run_id,position_id,symbol,side,price,size,transact_at) VALUES($1,$2,$3,$4,$5,'X','BUY',100,1,$6)`, fmt.Sprintf("T-%d", i), oid, robot, run, position, time.Unix(100, 0).UTC())
				require.NoError(t, err)
			}
			snapshot := func(migrated bool) string {
				robot, position, order, trade := "to_jsonb(r)", "to_jsonb(p)", "to_jsonb(o)", "to_jsonb(t)"
				if migrated {
					robot += "-'account_id'"
					position += "-'account_id'-'open_order_identity_id'-'close_order_identity_id'"
					trade += "-'account_id'-'order_identity_id'-'legacy_source'"
					order = "(to_jsonb(o)-'account_id'-'identity_id'-'legacy_source'-'legacy_identity_unresolved'-'source_order_id'-'source_exec_id') || jsonb_build_object('order_id',o.source_order_id,'exec_id',o.source_exec_id)"
				}
				var value string
				require.NoError(t, db.QueryRow(`SELECT jsonb_build_object('robots',(SELECT jsonb_agg(`+robot+` ORDER BY id) FROM robots r),'positions',(SELECT jsonb_agg(`+position+` ORDER BY id) FROM finam_positions p),'orders',(SELECT jsonb_agg(`+order+` ORDER BY id) FROM finam_orders o),'trades',(SELECT jsonb_agg(`+trade+` ORDER BY trade_id) FROM finam_trades t),'runs',(SELECT jsonb_agg(to_jsonb(r) ORDER BY id) FROM robot_runs r))::text`).Scan(&value))
				return value
			}
			before := snapshot(false)
			t63RunMigration(t, dsn, "20261002000001")
			require.JSONEq(t, before, snapshot(true))
			for _, table := range []string{"robots", "finam_positions", "finam_orders", "finam_trades"} {
				var count, wrong int
				require.NoError(t, db.QueryRow(`SELECT count(*),count(*) FILTER(WHERE account_id IS NULL OR account_id<>'1993176') FROM `+table).Scan(&count, &wrong))
				require.Equal(t, 6, count)
				require.Zero(t, wrong)
			}
		})
	}
}
