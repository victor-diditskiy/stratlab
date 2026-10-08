package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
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

func TestT63_AC_DATA_017_Store(t *testing.T) {
	db := t63OpenDB(t)
	accountA, accountB := t63Account(t, "unique-a"), t63Account(t, "unique-b")
	t63CleanupAccount(t, db, accountA)
	t63CleanupAccount(t, db, accountB)
	t63CreateRobot(t, db, accountA, "same")
	t63CreateRobot(t, db, accountB, "same")
	_, err := db.Exec(`INSERT INTO robots(account_id,name,strategy_type,symbol,exchange,status) VALUES ($1,'same','t63','X','test','running')`, accountA)
	require.Error(t, err)

	var constraintCount int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM pg_constraint WHERE conrelid='public.robots'::regclass AND contype='u' AND conname='uq_robots_account_name'`).Scan(&constraintCount))
	require.Equal(t, 1, constraintCount)
}

func t63GooseDownSQL(t *testing.T, migration string) string {
	t.Helper()
	parts := strings.Split(migration, "-- +goose Down")
	require.Len(t, parts, 2)
	down := parts[1]
	begin := strings.Index(down, "-- +goose StatementBegin")
	end := strings.Index(down, "-- +goose StatementEnd")
	require.GreaterOrEqual(t, begin, 0)
	require.Greater(t, end, begin)
	return strings.TrimSpace(down[begin+len("-- +goose StatementBegin") : end])
}

func TestT63_AC_COMP_003_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	accountID := t63Account(t, "rollback-refusal")
	t63CleanupAccount(t, db, accountID)
	robot := t63CreateRobot(t, db, accountID, "rollback-refusal")
	positionID := uuid.NewString()
	_, err := db.Exec(`INSERT INTO finam_positions(id,account_id,robot_id,symbol,side,status,exchange) VALUES ($1,$2,$3,'T63@TEST','BUY','opening','test')`, positionID, accountID, robot.ID)
	require.NoError(t, err)
	transactAt := time.Now().UTC()
	order := &FinamOrder{
		AccountID: accountID, OrderID: "O-" + uuid.NewString(), ExecID: "E-" + uuid.NewString(),
		RobotID: &robot.ID, PositionID: positionID, Side: "BUY", Symbol: "T63@TEST",
		Quantity: decimal.NewFromInt(1), FilledQuantity: decimal.NewFromInt(1), TransactAt: &transactAt,
	}
	ref, inserted, err := NewOrderStore(db).CreateOrderRef(ctx, accountID, order)
	require.NoError(t, err)
	require.True(t, inserted)
	require.NotEqual(t, uuid.Nil, ref.IdentityID)

	var beforeOrders, beforeIdentities int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders WHERE account_id=$1`, accountID).Scan(&beforeOrders))
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_order_identities WHERE account_id=$1`, accountID).Scan(&beforeIdentities))

	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	_, downErr := tx.ExecContext(ctx, t63GooseDownSQL(t, t63D3MigrationSQL(t)))
	require.Error(t, downErr)
	require.Contains(t, downErr.Error(), "unsafe D3 down migration is forbidden")
	require.NoError(t, tx.Rollback())

	var afterOrders, afterIdentities int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders WHERE account_id=$1`, accountID).Scan(&afterOrders))
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_order_identities WHERE account_id=$1`, accountID).Scan(&afterIdentities))
	require.Equal(t, beforeOrders, afterOrders)
	require.Equal(t, beforeIdentities, afterIdentities)
	known, err := NewOrderIdentityStore(db).ListKnownOrders(ctx, accountID, positionID)
	require.NoError(t, err)
	require.Len(t, known, 1)
	require.Equal(t, ref.IdentityID, known[0].Ref.IdentityID)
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

// Оркестратор создаёт только свою БД через testdb helper; дочерние suites повторно проходят testdb.URL.
// Имя намеренно вне ^TestT63, чтобы package regression не вызывала сама себя.
func TestSourceMarkerRegressionSuite(t *testing.T) {
	_, dsn := t63MigrationFixtureDB(t)
	t63RunMigration(t, dsn, "20261002000001")
	for _, args := range [][]string{
		{"test", "-v", "-count=1", "./internal/store", "-run", "^TestT63"},
		{"test", "-v", "-count=1", "./internal/trading_robot/position", "./internal/trading_robot/executor"},
	} {
		cmd := exec.Command("go", args...)
		cmd.Dir = "../.."
		cmd.Env = append(os.Environ(), "TEST_DATABASE_URL="+dsn)
		output, err := cmd.CombinedOutput()
		t.Logf("%s\n%s", strings.Join(args, " "), strings.ReplaceAll(string(output), dsn, "[test DSN]"))
		require.NoError(t, err)
		require.NotContains(t, string(output), "--- SKIP:")
	}
}

// Registry фиксирует named cases approved r11. Будущие группы запускаются только
// своим task filter; отсутствующий subcase не считается успешной validation.
type t63R11Target struct{ pkg, function, subtest string }
type t63R11Case struct {
	ac, group string
	targets   []t63R11Target
}

var t63R11Cases = []t63R11Case{
	{ac: "AC-HAPPY-002", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_HAPPY_002"},
	}},
	{ac: "AC-HAPPY-003", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_HAPPY_003"},
	}},
	{ac: "AC-HAPPY-004", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_HAPPY_004"},
	}},
	{ac: "AC-STATE-001", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_STATE_001"},
	}},
	{ac: "AC-STATE-002", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_STATE_002"},
	}},
	{ac: "AC-STATE-005", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_STATE_005"},
	}},
	{ac: "AC-STATE-006", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_STATE_006"},
	}},
	{ac: "AC-DATA-001", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11MigrationContracts", subtest: "AC_DATA_001"},
	}},
	{ac: "AC-DATA-002", group: "G1", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11MigrationContracts", subtest: "AC_DATA_002"},
	}},
	{ac: "AC-DATA-004", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11MigrationContracts", subtest: "AC_DATA_004"},
	}},
	{ac: "AC-DATA-005", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_DATA_005"},
	}},
	{ac: "AC-DATA-006", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_DATA_006"},
	}},
	{ac: "AC-DATA-007", group: "G3", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11RunProvenanceStore", subtest: "AC_DATA_007"},
		{pkg: "./internal/trading_robot/position", function: "TestT63R11RunProvenance", subtest: "AC_DATA_007"},
	}},
	{ac: "AC-DATA-008", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_DATA_008"},
	}},
	{ac: "AC-DATA-009", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_DATA_009"},
	}},
	{ac: "AC-DATA-010", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_DATA_010"},
	}},
	{ac: "AC-DATA-011", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_DATA_011"},
	}},
	{ac: "AC-DATA-012", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_DATA_012"},
	}},
	{ac: "AC-DATA-013", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_DATA_013"},
	}},
	{ac: "AC-DATA-014", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_DATA_014"},
	}},
	{ac: "AC-DATA-015", group: "G1", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11LegacyStore", subtest: "AC_DATA_015"},
		{pkg: "./internal/trading_robot/position", function: "TestT63R11LegacyRecovery", subtest: "AC_DATA_015"},
		{pkg: "./internal/trading_robot/executor", function: "TestT63R11TypedPlacement", subtest: "AC_DATA_015"},
	}},
	{ac: "AC-DATA-016", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_DATA_016"},
	}},
	{ac: "AC-EDGE-001", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_EDGE_001"},
	}},
	{ac: "AC-EDGE-002", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_EDGE_002"},
	}},
	{ac: "AC-EDGE-005", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_EDGE_005"},
	}},
	{ac: "AC-EDGE-007", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_EDGE_007"},
	}},
	{ac: "AC-CONC-001", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_001"},
	}},
	{ac: "AC-CONC-002", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_002"},
	}},
	{ac: "AC-CONC-003", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_003"},
	}},
	{ac: "AC-CONC-004", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_004"},
	}},
	{ac: "AC-CONC-005", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_005"},
	}},
	{ac: "AC-CONC-006", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_006"},
	}},
	{ac: "AC-CONC-007", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_007"},
	}},
	{ac: "AC-CONC-008", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_008"},
	}},
	{ac: "AC-CONC-009", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_009"},
	}},
	{ac: "AC-CONC-010", group: "G6", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11Concurrency", subtest: "AC_CONC_010"},
	}},
	{ac: "AC-REC-007", group: "G1", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11LegacyStore", subtest: "AC_REC_007"},
		{pkg: "./internal/trading_robot/position", function: "TestT63R11LegacyRecovery", subtest: "AC_REC_007"},
	}},
	{ac: "AC-REC-002", group: "G1", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11LegacyStore", subtest: "AC_REC_002"},
		{pkg: "./internal/trading_robot/position", function: "TestT63R11LegacyRecovery", subtest: "AC_REC_002"},
	}},
	{ac: "AC-REC-003", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_REC_003"},
	}},
	{ac: "AC-REC-004", group: "G1", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11LegacyStore", subtest: "AC_REC_004"},
		{pkg: "./internal/trading_robot/position", function: "TestT63R11LegacyRecovery", subtest: "AC_REC_004"},
	}},
	{ac: "AC-REC-005", group: "G1", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11LegacyStore", subtest: "AC_REC_005"},
		{pkg: "./internal/trading_robot/position", function: "TestT63R11LegacyRecovery", subtest: "AC_REC_005"},
	}},
	{ac: "AC-REC-006", group: "G1", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11LegacyStore", subtest: "AC_REC_006"},
		{pkg: "./internal/trading_robot/position", function: "TestT63R11LegacyRecovery", subtest: "AC_REC_006"},
	}},
	{ac: "AC-REC-008", group: "G2", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Completeness", subtest: "AC_REC_008"},
	}},
	{ac: "AC-ERR-001", group: "G7", targets: []t63R11Target{
		{pkg: "./cmd/trading_robot", function: "TestT63R11MainBootstrap", subtest: "AC_ERR_001"},
	}},
	{ac: "AC-ERR-002", group: "G7", targets: []t63R11Target{
		{pkg: "./cmd/trading_robot", function: "TestT63R11MainBootstrap", subtest: "AC_ERR_002"},
	}},
	{ac: "AC-ERR-003", group: "G7", targets: []t63R11Target{
		{pkg: "./cmd/trading_robot", function: "TestT63R11MainBootstrap", subtest: "AC_ERR_003"},
	}},
	{ac: "AC-ERR-004", group: "G7", targets: []t63R11Target{
		{pkg: "./cmd/trading_robot", function: "TestT63R11MainBootstrap", subtest: "AC_ERR_004"},
	}},
	{ac: "AC-ERR-006", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_ERR_006"},
	}},
	{ac: "AC-ERR-007", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_ERR_007"},
	}},
	{ac: "AC-ERR-008", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_ERR_008"},
	}},
	{ac: "AC-ERR-009", group: "G8", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11RetryLifecycle", subtest: "AC_ERR_009"},
	}},
	{ac: "AC-ERR-010", group: "G8", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11RetryWait", subtest: "AC_ERR_010"},
		{pkg: "./internal/di", function: "TestT63R11RetryLifecycle", subtest: "AC_ERR_010"},
	}},
	{ac: "AC-ERR-011", group: "G8", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11RetryWait", subtest: "AC_ERR_011"},
		{pkg: "./internal/di", function: "TestT63R11RetryLifecycle", subtest: "AC_ERR_011"},
	}},
	{ac: "AC-ERR-012", group: "G8", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11RetryWait", subtest: "AC_ERR_012"},
		{pkg: "./internal/di", function: "TestT63R11RetryLifecycle", subtest: "AC_ERR_012"},
	}},
	{ac: "AC-ERR-013", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_ERR_013"},
	}},
	{ac: "AC-ERR-014", group: "G2", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Completeness", subtest: "AC_ERR_014"},
	}},
	{ac: "AC-ERR-015", group: "G2", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/executor", function: "TestT63R11LegacyPreRPC", subtest: "AC_ERR_015"},
	}},
	{ac: "AC-CONF-001", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_CONF_001"},
		{pkg: "./cmd/trading_robot", function: "TestT63R11MainBootstrap", subtest: "AC_CONF_001"},
	}},
	{ac: "AC-CONF-002", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_CONF_002"},
	}},
	{ac: "AC-CONF-003", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_CONF_003"},
	}},
	{ac: "AC-CONF-005", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_CONF_005"},
	}},
	{ac: "AC-OBS-001", group: "G9", targets: []t63R11Target{
		{pkg: "./internal/monitoring", function: "TestT63R11ScopedMetrics", subtest: "AC_OBS_001"},
	}},
	{ac: "AC-OBS-002", group: "G9", targets: []t63R11Target{
		{pkg: "./internal/monitoring", function: "TestT63R11ScopedMetrics", subtest: "AC_OBS_002"},
	}},
	{ac: "AC-OBS-004", group: "G7", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11Bootstrap", subtest: "AC_OBS_004"},
		{pkg: "./cmd/trading_robot", function: "TestT63R11MainBootstrap", subtest: "AC_OBS_004"},
		{pkg: "./internal/trading_robot/position", function: "TestT63R11TradeDiagnostics", subtest: "AC_OBS_004"},
		{pkg: "./internal/trading_robot/supervisor", function: "TestT63R11SupervisorDiagnostics", subtest: "AC_OBS_004"},
	}},
	{ac: "AC-OBS-005", group: "G9", targets: []t63R11Target{
		{pkg: "./internal/monitoring", function: "TestT63R11ScopedMetrics", subtest: "AC_OBS_005"},
		{pkg: "./internal/di", function: "TestT63R11ProcessLifecycle", subtest: "AC_OBS_005"},
	}},
	{ac: "AC-COMP-001", group: "G9", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11ProcessLifecycle", subtest: "AC_COMP_001"},
	}},
	{ac: "AC-COMP-003", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11MigrationContracts", subtest: "AC_COMP_003"},
	}},
	{ac: "AC-COMP-004", group: "G1", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11LegacyStore", subtest: "AC_COMP_004"},
		{pkg: "./internal/trading_robot/position", function: "TestT63R11LegacyRecovery", subtest: "AC_COMP_004"},
	}},
	{ac: "AC-COMP-005", group: "G9", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11ProcessLifecycle", subtest: "AC_COMP_005"},
	}},
	{ac: "AC-SEC-001", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11StreamScope", subtest: "AC_SEC_001"},
		{pkg: "./internal/trading_robot/order_stream", function: "TestT63R11LiveOrderScope", subtest: "AC_SEC_001"},
		{pkg: "./internal/trading_robot/order_stream", function: "TestT63R11LiveTradeScope", subtest: "AC_SEC_001"},
	}},
	{ac: "AC-SEC-002", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/di", function: "TestT63R11StreamScope", subtest: "AC_SEC_002"},
		{pkg: "./internal/trading_robot/order_stream", function: "TestT63R11AccountlessGeneration", subtest: "AC_SEC_002"},
	}},
	{ac: "AC-SEC-003", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_SEC_003"},
		{pkg: "./internal/trading_robot/supervisor", function: "TestT63R11RunnerScope", subtest: "AC_SEC_003"},
	}},
	{ac: "AC-SEC-004", group: "G5", targets: []t63R11Target{
		{pkg: "./internal/store", function: "TestT63R11StoreContracts", subtest: "AC_SEC_004"},
	}},
	{ac: "AC-SEC-005", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/executor", function: "TestT63R11ExecutorScope", subtest: "AC_SEC_005"},
	}},
	{ac: "AC-SEC-006", group: "G4", targets: []t63R11Target{
		{pkg: "./internal/trading_robot/position", function: "TestT63R11Attribution", subtest: "AC_SEC_006"},
	}},
}

func t63R11CheckEvents(output []byte, expected []string) error {
	decoder := json.NewDecoder(strings.NewReader(string(output)))
	run, passed := map[string]bool{}, map[string]bool{}
	for {
		var event struct{ Action, Test string }
		err := decoder.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("invalid go test event: %w", err)
		}
		switch event.Action {
		case "run":
			run[event.Test] = true
		case "pass":
			passed[event.Test] = true
		case "skip", "fail":
			return fmt.Errorf("required child result %s: %s", event.Action, event.Test)
		}
	}
	for _, name := range expected {
		if !run[name] || !passed[name] {
			return fmt.Errorf("required test did not run and pass: %s", name)
		}
	}
	return nil
}

func TestCorrectionR11DispatcherEvents(t *testing.T) {
	good := `{"Action":"run","Test":"T"}
{"Action":"run","Test":"T/C"}
{"Action":"pass","Test":"T/C"}
{"Action":"pass","Test":"T"}`
	require.NoError(t, t63R11CheckEvents([]byte(good), []string{"T", "T/C"}))
	for _, tc := range []struct{ name, output string }{
		{"empty", ""}, {"package success only", `{"Action":"pass"}`},
		{"missing subcase", `{"Action":"run","Test":"T"}{"Action":"pass","Test":"T"}`},
		{"skip", good + `{"Action":"skip","Test":"T/C/required"}`},
		{"failure", good + `{"Action":"fail"}`}, {"invalid event", "not json"},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Error(t, t63R11CheckEvents([]byte(tc.output), []string{"T", "T/C"})) })
	}
}

func t63R11RunTarget(t *testing.T, dsn string, target t63R11Target, race bool) {
	t.Helper()
	args := []string{"test", "-json", "-count=1"}
	if race {
		args = append(args, "-race")
	}
	args = append(args, target.pkg, "-run", "^"+target.function+"$/^"+target.subtest+"$")
	cmd := exec.Command("go", args...)
	cmd.Dir = "../.."
	cmd.Env = append(os.Environ(), "TEST_DATABASE_URL="+dsn)
	output, err := cmd.CombinedOutput()
	redacted := strings.ReplaceAll(string(output), dsn, "[test DSN]")
	t.Logf("%s\n%s", strings.Join(args, " "), redacted)
	require.NoError(t, err)
	require.NoError(t, t63R11CheckEvents(output, []string{target.function, target.function + "/" + target.subtest}))
}

// Название не входит в ^TestT63: child filters не могут вызвать dispatcher рекурсивно.
func TestCorrectionR11Suite(t *testing.T) {
	_, dsn := t63MigrationFixtureDB(t)
	t63RunMigration(t, dsn, "20261002000001")
	for _, tc := range t63R11Cases {
		t.Run(tc.ac, func(t *testing.T) {
			for _, target := range tc.targets {
				t63R11RunTarget(t, dsn, target, false)
			}
		})
	}
	t.Run("Race", func(t *testing.T) {
		for _, tc := range t63R11Cases {
			if tc.group != "G2" && tc.group != "G4" && tc.group != "G6" && tc.group != "G8" && tc.group != "G9" {
				continue
			}
			t.Run(tc.ac, func(t *testing.T) {
				for _, target := range tc.targets {
					t63R11RunTarget(t, dsn, target, true)
				}
			})
		}
	})
	t.Run("Components", func(t *testing.T) {
		args := []string{"test", "-json", "-count=1", "./internal/trading_robot", "./internal/trading_robot/supervisor", "./internal/types", "./internal/trading_robot/order_stream", "./internal/monitoring", "-run", "^TestT63"}
		cmd := exec.Command("go", args...)
		cmd.Dir = "../.."
		cmd.Env = append(os.Environ(), "TEST_DATABASE_URL="+dsn)
		output, err := cmd.CombinedOutput()
		t.Log(strings.ReplaceAll(string(output), dsn, "[test DSN]"))
		require.NoError(t, err)
		require.NoError(t, t63R11CheckEvents(output, []string{"TestT63OrderRef"}))
	})
}

// Проверяется conservation всех исходных столбцов, а не только количество строк.
func TestT63R11MigrationContracts(t *testing.T) {
	t.Run("AC_DATA_001", t63R14MigrationConservation)
	t.Run("AC_DATA_004", t63R14MigrationRepeat)
	t.Run("AC_COMP_003", t63R14DowngradeRefusal)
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
		for i := 0; i < 3; i++ {
			var position string
			require.NoError(t, db.QueryRow(`SELECT position_id FROM finam_trades WHERE trade_id=$1`, fmt.Sprintf("orphan-T-%d", i)).Scan(&position))
			got, err := NewTradeStore(db).FindByPositionID(context.Background(), "1993176", position)
			require.NoError(t, err)
			require.Len(t, got, 1)
			foreign, err := NewTradeStore(db).FindByPositionID(context.Background(), "account-B", position)
			require.NoError(t, err)
			require.Empty(t, foreign)
		}
		for i := 0; i < 2; i++ {
			oid, eid := fmt.Sprintf("orphan-O-%d", i), fmt.Sprintf("orphan-E-%d", i)
			got, err := NewOrderStore(db).GetOrderByID(context.Background(), "1993176", oid, eid)
			require.NoError(t, err)
			require.NotNil(t, got)
			require.Equal(t, "1993176", got.AccountID)
			foreign, err := NewOrderStore(db).GetOrderByID(context.Background(), "account-B", oid, eid)
			require.NoError(t, err)
			require.Nil(t, foreign)
		}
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
func t63R14MigrationRepeat(t *testing.T) {
	db, dsn := t63MigrationFixtureDB(t, "20261002000001")
	t63R14SeedHistory(t, db, "1993176")
	t63R14SeedHistory(t, db, "B")
	before := t63R14Snapshot(t, db)
	var state string
	require.NoError(t, db.QueryRow(`SELECT jsonb_agg(to_jsonb(v) ORDER BY id)::text FROM goose_db_version v`).Scan(&state))
	t63RunMigration(t, dsn, "20261002000001")
	require.Equal(t, before, t63R14Snapshot(t, db))
	var after string
	require.NoError(t, db.QueryRow(`SELECT jsonb_agg(to_jsonb(v) ORDER BY id)::text FROM goose_db_version v`).Scan(&after))
	require.Equal(t, state, after)
}
func t63R14DowngradeRefusal(t *testing.T) {
	db, reader := t63R14ContractDB(t)
	t63R14SeedHistory(t, db, "A")
	t63R14SeedHistory(t, db, "B")
	before := t63R14Snapshot(t, reader)
	tx, err := db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec(t63GooseDownSQL(t, t63D3MigrationSQL(t)))
	require.ErrorContains(t, err, "unsafe D3 down migration is forbidden")
	require.NoError(t, tx.Rollback())
	require.Equal(t, before, t63R14Snapshot(t, reader))
}
