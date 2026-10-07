package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

func t63OpenDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

func t63Account(t *testing.T, suffix string) string {
	t.Helper()
	return "t63-" + suffix + "-" + uuid.NewString()
}

func t63CleanupAccount(t *testing.T, db *sql.DB, accountID string) {
	t.Helper()
	t.Cleanup(func() {
		statements := []struct {
			query string
			args  []any
		}{
			{`UPDATE finam_positions SET open_order_identity_id=NULL,close_order_identity_id=NULL WHERE account_id=$1`, []any{accountID}},
			{`UPDATE finam_order_identities SET primary_order_row_id=NULL WHERE account_id=$1`, []any{accountID}},
			{`DELETE FROM finam_trades WHERE account_id = $1`, []any{accountID}},
			{`DELETE FROM finam_orders WHERE account_id = $1`, []any{accountID}},
			{`DELETE FROM finam_order_identities WHERE account_id = $1`, []any{accountID}},
			{`DELETE FROM position_events WHERE position_id IN (SELECT id::text FROM finam_positions WHERE account_id = $1)`, []any{accountID}},
			{`DELETE FROM finam_positions WHERE account_id = $1`, []any{accountID}},
			{`DELETE FROM robot_runs WHERE robot_id IN (SELECT id FROM robots WHERE account_id = $1)`, []any{accountID}},
			{`DELETE FROM robots WHERE account_id = $1`, []any{accountID}},
		}
		for _, statement := range statements {
			if _, err := db.Exec(statement.query, statement.args...); err != nil {
				t.Errorf("cleanup account %q with %q: %v", accountID, statement.query, err)
			}
		}
	})
}

func t63CreateRobot(t *testing.T, db *sql.DB, accountID, name string) *Robot {
	t.Helper()
	r, err := NewRobotStore(db).CreateOrGetByName(context.Background(), accountID, &Robot{
		AccountID: accountID, Name: name, StrategyType: "t63", Symbol: "T63@TEST", Exchange: "test",
		Status: RobotStatusRunning, Config: json.RawMessage(`{"version":"1"}`),
	})
	require.NoError(t, err)
	return r
}

func TestT63_AC_HAPPY_001_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a, b := t63Account(t, "a"), t63Account(t, "b")
	t63CleanupAccount(t, db, a)
	t63CleanupAccount(t, db, b)
	ra := t63CreateRobot(t, db, a, "same")
	rb := t63CreateRobot(t, db, b, "same")
	again := t63CreateRobot(t, db, a, "same")
	require.Equal(t, ra.ID, again.ID)
	require.NotEqual(t, ra.ID, rb.ID)
	got, err := NewRobotStore(db).GetByName(ctx, a, "same")
	require.NoError(t, err)
	require.Equal(t, ra.ID, got.ID)
}

func TestT63_AC_HAPPY_005_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a, b := t63Account(t, "registry-a"), t63Account(t, "registry-b")
	t63CleanupAccount(t, db, a)
	t63CleanupAccount(t, db, b)
	statuses := []RobotStatus{RobotStatusRunning, RobotStatusStopped, RobotStatusError, RobotStatusPendingStop, RobotStatusTerminated}
	for _, st := range statuses {
		for i := 0; i < 2; i++ {
			r := t63CreateRobot(t, db, a, uuid.NewString())
			require.NoError(t, NewRobotStore(db).UpdateStatus(ctx, a, r.ID, st, nil))
		}
	}
	for i := 0; i < 3; i++ {
		t63CreateRobot(t, db, b, uuid.NewString())
	}
	snap, err := NewRobotStore(db).SnapshotByAccount(ctx, a)
	require.NoError(t, err)
	require.Equal(t, 10, snap.Count)
	require.Len(t, snap.Robots, 10)
	n, err := NewRobotStore(db).CountByAccount(ctx, a)
	require.NoError(t, err)
	require.EqualValues(t, 10, n)
}

func TestT63_AC_STATE_005_Store(t *testing.T) {
	db := t63OpenDB(t)
	a, b := t63Account(t, "identity-a"), t63Account(t, "identity-b")
	t63CleanupAccount(t, db, a)
	t63CleanupAccount(t, db, b)
	r := t63CreateRobot(t, db, a, "name")
	otherAccount := t63CreateRobot(t, db, b, "name")
	otherName := t63CreateRobot(t, db, a, "new-name")
	require.NotEqual(t, r.ID, otherAccount.ID)
	require.NotEqual(t, r.ID, otherName.ID)
}

func TestT63_AC_STATE_006_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a := t63Account(t, "membership")
	t63CleanupAccount(t, db, a)
	r := t63CreateRobot(t, db, a, "member")
	before, _ := NewRobotStore(db).SnapshotByAccount(ctx, a)
	require.NoError(t, NewRobotStore(db).UpdateStatus(ctx, a, r.ID, RobotStatusStopped, nil))
	after, _ := NewRobotStore(db).SnapshotByAccount(ctx, a)
	require.Equal(t, before.Count, after.Count)
	require.Equal(t, before.Robots[0].ID, after.Robots[0].ID)
}

func TestT63_AC_DATA_005_Store(t *testing.T) {
	db := t63OpenDB(t)
	var defaults int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name IN ('robots','finam_positions','finam_orders','finam_trades') AND column_name='account_id' AND (is_nullable <> 'NO' OR column_default IS NOT NULL)`).Scan(&defaults))
	require.Zero(t, defaults)
	_, err := db.Exec(`INSERT INTO robots (name,strategy_type,symbol,exchange,status) VALUES ($1,'t63','X','test','running')`, uuid.NewString())
	require.Error(t, err)
}

func TestT63_AC_DATA_006_Store(t *testing.T) {
	db := t63OpenDB(t)
	a, b := t63Account(t, "owner-a"), t63Account(t, "owner-b")
	t63CleanupAccount(t, db, a)
	t63CleanupAccount(t, db, b)
	r := t63CreateRobot(t, db, a, "owner")
	_, err := db.Exec(`INSERT INTO finam_positions(account_id,robot_id,symbol,side,status,exchange) VALUES ($1,$2,'X','BUY','draft','test')`, b, r.ID)
	require.Error(t, err)
}

func TestT63_AC_DATA_007_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a := t63Account(t, "old-run")
	t63CleanupAccount(t, db, a)
	r := t63CreateRobot(t, db, a, "owner")
	runs := NewRobotRunStore(db)
	oldRun, err := runs.AcquireRun(ctx, a, r.ID, "", 0, time.Now())
	require.NoError(t, err)
	require.NoError(t, runs.FinishRun(ctx, a, oldRun.ID, RobotRunStopped, nil, nil, time.Now()))
	p := &FinamPosition{RobotID: r.ID, RunID: &oldRun.ID, Symbol: "X", Side: "BUY", Status: PositionStatusDraft, Exchange: "test"}
	require.NoError(t, NewPositionStore(db).CreatePosition(ctx, a, p))
	got, err := NewPositionStore(db).GetPositionByID(ctx, a, p.ID)
	require.NoError(t, err)
	require.Equal(t, oldRun.ID, *got.RunID)
}

func TestT63_AC_DATA_011_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a, b := t63Account(t, "delete-a"), t63Account(t, "delete-b")
	t63CleanupAccount(t, db, a)
	t63CleanupAccount(t, db, b)
	r := t63CreateRobot(t, db, a, "empty")
	rb := t63CreateRobot(t, db, b, "keep")
	require.NoError(t, NewRobotStore(db).Delete(ctx, a, r.ID))
	got, _ := NewRobotStore(db).GetByID(ctx, b, rb.ID)
	require.NotNil(t, got)
}

func TestT63_AC_DATA_016_Store(t *testing.T) {
	db := t63OpenDB(t)
	a := t63Account(t, "immutable")
	t63CleanupAccount(t, db, a)
	r := t63CreateRobot(t, db, a, "immutable")
	_, err := db.Exec(`UPDATE robots SET account_id=$1 WHERE id=$2`, a+"-other", r.ID)
	require.Error(t, err)
	_, err = db.Exec(`UPDATE robots SET name='changed' WHERE id=$1`, r.ID)
	require.Error(t, err)
}

func TestT63_AC_EDGE_003_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a, b := t63Account(t, "empty-a"), t63Account(t, "only-b")
	t63CleanupAccount(t, db, a)
	t63CleanupAccount(t, db, b)
	t63CreateRobot(t, db, b, "b")
	s, err := NewRobotStore(db).SnapshotByAccount(ctx, a)
	require.NoError(t, err)
	require.Zero(t, s.Count)
	require.Empty(t, s.Robots)
}

func TestT63_AC_EDGE_006_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a1, a2 := "a:b", "a"
	t63CleanupAccount(t, db, a1)
	t63CleanupAccount(t, db, a2)
	r1 := t63CreateRobot(t, db, a1, "c")
	r2 := t63CreateRobot(t, db, a2, "b:c")
	require.NotEqual(t, r1.ID, r2.ID)
	g1, _ := NewRobotStore(db).GetByName(ctx, a1, "c")
	g2, _ := NewRobotStore(db).GetByName(ctx, a2, "b:c")
	require.Equal(t, r1.ID, g1.ID)
	require.Equal(t, r2.ID, g2.ID)
}

func TestT63_AC_EDGE_008_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a, b := t63Account(t, "lookup-a"), t63Account(t, "lookup-b")
	t63CleanupAccount(t, db, a)
	t63CleanupAccount(t, db, b)
	t63CreateRobot(t, db, b, "same")
	got, err := NewRobotStore(db).GetByName(ctx, a, "same")
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestT63_AC_CONC_001_Store(t *testing.T) { t63ConcurrentRegistration(t, false) }
func TestT63_AC_CONC_002_Store(t *testing.T) { t63ConcurrentRegistration(t, true) }

func t63ConcurrentRegistration(t *testing.T, differentAccounts bool) {
	db := t63OpenDB(t)
	a, b := t63Account(t, "conc-a"), t63Account(t, "conc-b")
	if !differentAccounts {
		b = a
	}
	t63CleanupAccount(t, db, a)
	if b != a {
		t63CleanupAccount(t, db, b)
	}
	start := make(chan struct{})
	out := make(chan *Robot, 2)
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, account := range []string{a, b} {
		wg.Add(1)
		go func(account string) {
			defer wg.Done()
			<-start
			r, err := NewRobotStore(db).CreateOrGetByName(context.Background(), account, &Robot{Name: "same", StrategyType: "t63", Symbol: "X", Exchange: "test", Status: RobotStatusRunning})
			out <- r
			errs <- err
		}(account)
	}
	close(start)
	wg.Wait()
	close(out)
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	var rs []*Robot
	for r := range out {
		rs = append(rs, r)
	}
	require.Len(t, rs, 2)
	if differentAccounts {
		require.NotEqual(t, rs[0].ID, rs[1].ID)
	} else {
		require.Equal(t, rs[0].ID, rs[1].ID)
	}
}

func TestT63_AC_CONC_003_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a := t63Account(t, "stop")
	t63CleanupAccount(t, db, a)
	r := t63CreateRobot(t, db, a, "same")
	require.NoError(t, NewRobotStore(db).UpdateStatus(ctx, a, r.ID, RobotStatusStopped, nil))
	again := t63CreateRobot(t, db, a, "same")
	require.Equal(t, RobotStatusStopped, again.Status)
}

func TestT63_AC_CONC_004_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a := t63Account(t, "snapshot")
	t63CleanupAccount(t, db, a)
	for i := 0; i < 4; i++ {
		t63CreateRobot(t, db, a, uuid.NewString())
	}
	s, err := NewRobotStore(db).SnapshotByAccount(ctx, a)
	require.NoError(t, err)
	require.Equal(t, s.Count, len(s.Robots))
}

func TestT63_AC_CONC_009_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a := t63Account(t, "delete-history")
	t63CleanupAccount(t, db, a)
	r := t63CreateRobot(t, db, a, "history")
	p := &FinamPosition{RobotID: r.ID, Symbol: "X", Side: "BUY", Status: PositionStatusDraft, Exchange: "test", Size: ptrDecimal(decimal.NewFromInt(1))}
	require.NoError(t, NewPositionStore(db).CreatePosition(ctx, a, p))
	require.Error(t, NewRobotStore(db).Delete(ctx, a, r.ID))
	got, _ := NewRobotStore(db).GetByID(ctx, a, r.ID)
	require.NotNil(t, got)
}

func TestT63AccountScopeWriters(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a, b := t63Account(t, "writers-a"), t63Account(t, "writers-b")
	t63CleanupAccount(t, db, a)
	t63CleanupAccount(t, db, b)
	r := t63CreateRobot(t, db, a, "writer")
	require.Error(t, NewRobotStore(db).UpdateStatus(ctx, b, r.ID, RobotStatusStopped, nil))
	p := &FinamPosition{RobotID: r.ID, Symbol: "X", Side: "BUY", Status: PositionStatusDraft, Exchange: "test"}
	require.NoError(t, NewPositionStore(db).CreatePosition(ctx, a, p))
	require.Error(t, NewPositionStore(db).MarkOpening(ctx, b, p.ID, "x"))
	o := &FinamOrder{OrderID: uuid.NewString(), RobotID: &r.ID, PositionID: p.ID, Side: "BUY", Symbol: "X", Quantity: decimal.NewFromInt(1)}
	_, err := NewOrderStore(db).CreateOrder(ctx, b, o)
	require.ErrorIs(t, err, types.ErrOwnerMismatch)
}

func TestT63_ExternalTransactionStoreWriters(t *testing.T) {
	f := newIdentityFixture(t)
	ctx := context.Background()
	ids := NewOrderIdentityStore(f.db)
	evidence := f.evidence("O-EXTERNAL-"+uuid.NewString(), "E-EXTERNAL-"+uuid.NewString())
	tx, err := f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	_, err = ids.RecordEvidence(WithTx(ctx, tx), evidence)
	require.NoError(t, err)
	var count int
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_order_identities WHERE account_id=$1 AND order_id=$2`, f.account, evidence.OrderID).Scan(&count))
	require.Zero(t, count, "writer must not independently commit caller WithTx")
	require.NoError(t, tx.Rollback())

	trade := tradeForFixture(f, "T-EXTERNAL-"+uuid.NewString(), decimal.RequireFromString("1.25"))
	tx, err = f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	outcome, err := NewTradeStore(f.db).InsertOutcome(WithTx(ctx, tx), f.account, trade)
	require.NoError(t, err)
	require.Equal(t, TradeInserted, outcome)
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_trades WHERE account_id=$1 AND trade_id=$2`, f.account, trade.TradeID).Scan(&count))
	require.Zero(t, count, "trade writer must not independently commit caller WithTx")
	require.NoError(t, tx.Rollback())
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_trades WHERE account_id=$1 AND trade_id=$2`, f.account, trade.TradeID).Scan(&count))
	require.Zero(t, count)

	tx, err = f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	outcome, err = NewTradeStore(f.db).InsertOutcome(WithTx(ctx, tx), f.account, trade)
	require.NoError(t, err)
	require.Equal(t, TradeInserted, outcome)
	require.NoError(t, tx.Commit())
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_trades WHERE account_id=$1 AND trade_id=$2`, f.account, trade.TradeID).Scan(&count))
	require.Equal(t, 1, count)
}

func TestT63_AC_CONF_004_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	accountID := t63Account(t, "unicode-name")
	t63CleanupAccount(t, db, accountID)
	robotStore := NewRobotStore(db)
	for _, length := range []int{1, 254, 255} {
		name := strings.Repeat("я", length)
		created, err := robotStore.CreateOrGetByName(ctx, accountID, &Robot{
			AccountID: accountID, Name: name, StrategyType: "t63", Symbol: "X", Exchange: "test", Status: RobotStatusRunning,
		})
		require.NoError(t, err)
		got, err := robotStore.GetByID(ctx, accountID, created.ID)
		require.NoError(t, err)
		require.Equal(t, name, got.Name)
		require.Equal(t, length, len([]rune(got.Name)))
	}
}

func TestT63_AC_SEC_003_Store(t *testing.T) {
	db := t63OpenDB(t)
	ctx := context.Background()
	a, b := t63Account(t, "forged-a"), t63Account(t, "owner-b")
	t63CleanupAccount(t, db, a)
	t63CleanupAccount(t, db, b)
	robot := t63CreateRobot(t, db, b, "foreign")
	runs := NewRobotRunStore(db)
	original, err := runs.AcquireRun(ctx, b, robot.ID, "owner-b", time.Minute, time.Now())
	require.NoError(t, err)

	_, err = runs.AcquireRun(ctx, a, robot.ID, "owner-a", time.Minute, time.Now())
	require.Error(t, err)
	got, err := runs.GetRunByID(ctx, b, original.ID)
	require.NoError(t, err)
	require.Equal(t, original.ID, got.ID)
	require.Equal(t, "owner-b", *got.OwnerInstance)
	require.Equal(t, RobotRunStarted, got.Status)
}

func ptrDecimal(v decimal.Decimal) *decimal.Decimal { return &v }

func TestT63R11RunProvenanceStore(t *testing.T) {
	t.Run("AC_DATA_007", func(t *testing.T) {
		db, dsn, source := t63R11LegacyOrder(t)
		ctx := context.Background()
		runs := NewRobotRunStore(db)
		old, err := runs.AcquireRun(ctx, source.AccountID, *source.RobotID, "", 0, time.Now().UTC())
		require.NoError(t, err)
		require.NoError(t, runs.FinishRun(ctx, source.AccountID, old.ID, RobotRunStopped, nil, nil, time.Now().UTC()))
		current, err := runs.AcquireRun(ctx, source.AccountID, *source.RobotID, "", 0, time.Now().UTC())
		require.NoError(t, err)
		require.NotEqual(t, old.ID, current.ID)
		p := &FinamPosition{RobotID: *source.RobotID, RunID: &old.ID, Symbol: source.Symbol, Side: source.Side, Status: PositionStatusOpen, Exchange: "test"}
		require.NoError(t, NewPositionStore(db).CreatePosition(ctx, source.AccountID, p))
		closeOrder := &FinamOrder{AccountID: source.AccountID, OrderID: "close-R2", ExecID: "close-E2", RobotID: source.RobotID, RunID: &current.ID, PositionID: p.ID, Side: "SELL", Symbol: source.Symbol, Quantity: decimal.NewFromInt(1)}
		ref, added, err := NewOrderStore(db).CreateOrderRef(ctx, source.AccountID, closeOrder)
		require.NoError(t, err)
		require.True(t, added)
		closeTrade := &FinamTrade{AccountID: source.AccountID, TradeID: "close-T2", OrderID: closeOrder.OrderID, OrderIdentityID: &ref.IdentityID, RobotID: source.RobotID, RunID: &current.ID, PositionID: p.ID, Side: "SELL", Symbol: source.Symbol, Price: 12, Size: decimal.NewFromInt(1), TransactAt: time.Now().UTC()}
		outcome, err := NewTradeStore(db).InsertOutcome(ctx, source.AccountID, closeTrade)
		require.NoError(t, err)
		require.Equal(t, TradeInserted, outcome)
		reader := t63R11FreshReader(t, dsn)
		got, err := NewPositionStore(reader).GetPositionByID(ctx, source.AccountID, p.ID)
		require.NoError(t, err)
		require.Equal(t, &old.ID, got.RunID)
		persisted, err := NewOrderStore(reader).GetOrderByID(ctx, source.AccountID, closeOrder.OrderID, "")
		require.NoError(t, err)
		require.Equal(t, &current.ID, persisted.RunID)
		trades, err := NewTradeStore(reader).FindByPositionID(ctx, source.AccountID, p.ID)
		require.NoError(t, err)
		require.Len(t, trades, 1)
		require.Equal(t, &current.ID, trades[0].RunID)
		for _, account := range []string{source.AccountID, "foreign-B"} {
			foreign := t63CreateRobot(t, db, account, "foreign-"+account)
			run, err := runs.AcquireRun(ctx, account, foreign.ID, "", 0, time.Now().UTC())
			require.NoError(t, err)
			before := t63R11Facts(t, reader)
			badOrder := *closeOrder
			badOrder.OrderID = "bad-O-" + account
			badOrder.ExecID = "bad-E-" + account
			badOrder.RunID = &run.ID
			_, added, err := NewOrderStore(db).CreateOrderRef(ctx, source.AccountID, &badOrder)
			require.ErrorIs(t, err, types.ErrOwnerMismatch)
			require.False(t, added)
			badTrade := *closeTrade
			badTrade.TradeID = "bad-T-" + account
			badTrade.RunID = &run.ID
			_, err = NewTradeStore(db).InsertOutcome(ctx, source.AccountID, &badTrade)
			require.ErrorIs(t, err, types.ErrOwnerMismatch)
			require.Equal(t, before, t63R11Facts(t, reader))
		}
	})
}

// Отдельная disposable БД и независимый reader для persisted contract matrix.
func t63R14ContractDB(t *testing.T) (*sql.DB, *sql.DB) {
	t.Helper()
	db, dsn := t63MigrationFixtureDB(t, "20261002000001")
	reader, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })
	return db, reader
}
func t63R14Snapshot(t *testing.T, db *sql.DB) string {
	t.Helper()
	var out string
	require.NoError(t, db.QueryRow(`SELECT jsonb_build_object(
 'snapshots',(SELECT jsonb_agg(to_jsonb(s) ORDER BY id) FROM strategy_snapshots s),
 'robots',(SELECT jsonb_agg(to_jsonb(r) ORDER BY id) FROM robots r),
 'runs',(SELECT jsonb_agg(to_jsonb(r) ORDER BY id) FROM robot_runs r),
 'positions',(SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM finam_positions p),
 'orders',(SELECT jsonb_agg(to_jsonb(o) ORDER BY id) FROM finam_orders o),
 'trades',(SELECT jsonb_agg(to_jsonb(t) ORDER BY trade_id) FROM finam_trades t),
 'identities',(SELECT jsonb_agg(to_jsonb(i) ORDER BY id) FROM finam_order_identities i),
 'events',(SELECT jsonb_agg(to_jsonb(e) ORDER BY id) FROM position_events e))::text`).Scan(&out))
	return out
}

type t63R14History struct {
	robot    *Robot
	run      *RobotRun
	position *FinamPosition
	order    *FinamOrder
	trade    *FinamTrade
	ref      types.OrderRef
}

func t63R14SeedHistory(t *testing.T, db *sql.DB, account string) t63R14History {
	t.Helper()
	ctx := context.Background()
	h := t63R14History{}
	h.robot = t63CreateRobot(t, db, account, "same")
	var err error
	h.run, err = NewRobotRunStore(db).AcquireRun(ctx, account, h.robot.ID, "owner", time.Hour, time.Now().UTC())
	require.NoError(t, err)
	h.position = &FinamPosition{AccountID: account, RobotID: h.robot.ID, RunID: &h.run.ID, Symbol: "X", Side: "BUY", Status: PositionStatusDraft, Exchange: "test", Size: decimalPtr(decimal.NewFromInt(2))}
	require.NoError(t, NewPositionStore(db).CreatePosition(ctx, account, h.position))
	h.order = &FinamOrder{AccountID: account, OrderID: "O", ExecID: "E", RobotID: &h.robot.ID, RunID: &h.run.ID, PositionID: h.position.ID, Symbol: "X", Side: "BUY", Quantity: decimal.NewFromInt(2)}
	h.ref, _, err = NewOrderStore(db).CreateOrderRef(ctx, account, h.order)
	require.NoError(t, err)
	h.trade = &FinamTrade{AccountID: account, TradeID: "T", OrderID: "O", OrderIdentityID: &h.ref.IdentityID, RobotID: &h.robot.ID, RunID: &h.run.ID, PositionID: h.position.ID, Symbol: "X", Side: "BUY", Price: 100, Size: decimal.NewFromInt(1), TransactAt: time.Unix(100, 0).UTC()}
	outcome, err := NewTradeStore(db).InsertOutcome(ctx, account, h.trade)
	require.NoError(t, err)
	require.Equal(t, TradeInserted, outcome)
	return h
}
func t63R14Membership(t *testing.T, db *sql.DB, account string) []string {
	t.Helper()
	s, err := NewRobotStore(db).SnapshotByAccount(context.Background(), account)
	require.NoError(t, err)
	ids := make([]string, 0, len(s.Robots))
	for _, r := range s.Robots {
		require.Equal(t, account, r.AccountID)
		ids = append(ids, r.ID)
	}
	require.Equal(t, len(ids), s.Count)
	n, err := NewRobotStore(db).CountByAccount(context.Background(), account)
	require.NoError(t, err)
	require.EqualValues(t, len(ids), n)
	return ids
}
func TestT63R11StoreContracts(t *testing.T) {
	t.Run("AC_DATA_010", t63R14HistoryDelete)
	t.Run("AC_DATA_009", t63R14WriterParents)
	t.Run("AC_SEC_004", t63R14ForeignWrites)
	t.Run("AC_DATA_012", t63R14ExternalTransactions)
	t.Run("AC_DATA_008", t63R14ScopedReads)
	t.Run("AC_DATA_016", t63R14ImmutableOwner)
	ctx := context.Background()
	t.Run("AC_STATE_005", func(t *testing.T) {
		for _, account := range []string{"A", "B"} {
			t.Run(account, func(t *testing.T) {
				db, reader := t63R14ContractDB(t)
				h := t63R14SeedHistory(t, db, "A")
				before := sourceGuardSnapshot(t, reader, "A")
				runBefore, err := NewRobotRunStore(reader).GetRunByID(ctx, "A", h.run.ID)
				require.NoError(t, err)
				name := "same"
				if account == "A" {
					name = "new-name"
				}
				r := t63CreateRobot(t, db, account, name)
				require.NotEqual(t, h.robot.ID, r.ID)
				require.Equal(t, before, sourceGuardSnapshot(t, reader, "A"))
				got, err := NewRobotStore(reader).GetByID(ctx, "A", h.robot.ID)
				require.NoError(t, err)
				require.Equal(t, h.robot, got)
				runAfter, err := NewRobotRunStore(reader).GetRunByID(ctx, "A", h.run.ID)
				require.NoError(t, err)
				require.Equal(t, runBefore, runAfter)
			})
		}
	})
	t.Run("AC_STATE_006", func(t *testing.T) {
		for _, variant := range []string{"status", "restart", "seed"} {
			t.Run(variant, func(t *testing.T) {
				db, reader := t63R14ContractDB(t)
				h := t63R14SeedHistory(t, db, "A")
				t63CreateRobot(t, db, "A", "second")
				before := t63R14Membership(t, reader, "A")
				switch variant {
				case "status":
					require.NoError(t, NewRobotStore(db).UpdateStatus(ctx, "A", h.robot.ID, RobotStatusStopped, nil))
				case "restart":
					require.NoError(t, NewRobotRunStore(db).FinishRun(ctx, "A", h.run.ID, RobotRunStopped, nil, nil, time.Now().UTC()))
					next, err := NewRobotRunStore(db).AcquireRun(ctx, "A", h.robot.ID, "next", time.Hour, time.Now().UTC())
					require.NoError(t, err)
					require.NotEqual(t, h.run.ID, next.ID)
				case "seed":
					require.Equal(t, h.robot.ID, t63CreateRobot(t, db, "A", "same").ID)
				}
				require.ElementsMatch(t, before, t63R14Membership(t, reader, "A"))
			})
		}
	})
	t.Run("AC_DATA_005", func(t *testing.T) {
		db, reader := t63R14ContractDB(t)
		h := t63R14SeedHistory(t, db, "A")
		var defaults int
		require.NoError(t, reader.QueryRow(`SELECT count(*) FROM information_schema.columns WHERE table_schema='public' AND table_name IN ('robots','finam_positions','finam_orders','finam_trades') AND column_name='account_id' AND (is_nullable <> 'NO' OR column_default IS NOT NULL)`).Scan(&defaults))
		require.Zero(t, defaults)
		cases := []struct {
			table, cols, values string
			args                []any
		}{
			{"robots", "name,strategy_type,symbol,exchange,status", "'new','test','X','test','stopped'", nil},
			{"finam_positions", "robot_id,symbol,side,status,exchange", "$1,'X','BUY','draft','test'", []any{h.robot.ID}},
			{"finam_orders", "source_order_id,robot_id,position_id,symbol,side,quantity,identity_id", "'O',$1,$2,'X','BUY',1,$3", []any{h.robot.ID, h.position.ID, h.ref.IdentityID}},
			{"finam_trades", "trade_id,robot_id,position_id,symbol,side,price,size,transact_at", "'new-T',$1,$2,'X','BUY',100,1,now()", []any{h.robot.ID, h.position.ID}},
		}
		for _, tc := range cases {
			for _, account := range []string{"omitted", "NULL", "''", "'A'"} {
				t.Run(tc.table+"/"+account, func(t *testing.T) {
					before := t63R14Snapshot(t, reader)
					cols, values := tc.cols, tc.values
					if account != "omitted" {
						cols += ",account_id"
						values += "," + account
					}
					_, err := db.Exec("INSERT INTO "+tc.table+"("+cols+") VALUES("+values+")", tc.args...)
					if account == "'A'" {
						require.NoError(t, err)
						require.NotEqual(t, before, t63R14Snapshot(t, reader))
					} else {
						require.Error(t, err)
						require.Equal(t, before, t63R14Snapshot(t, reader))
					}
				})
			}
		}
	})
	t.Run("AC_DATA_006", func(t *testing.T) {
		db, reader := t63R14ContractDB(t)
		a, b := t63R14SeedHistory(t, db, "A"), t63R14SeedHistory(t, db, "B")
		r2 := t63CreateRobot(t, db, "A", "other")
		run2, err := NewRobotRunStore(db).AcquireRun(ctx, "A", r2.ID, "owner", time.Hour, time.Now().UTC())
		require.NoError(t, err)
		for _, tc := range []struct{ name, account, robot, run string }{{"foreign_robot", "A", b.robot.ID, b.run.ID}, {"same_account_wrong_run", "A", a.robot.ID, run2.ID}, {"foreign_run", "A", a.robot.ID, b.run.ID}, {"valid", "A", a.robot.ID, a.run.ID}} {
			t.Run(tc.name, func(t *testing.T) {
				before := t63R14Snapshot(t, reader)
				_, err := db.Exec(`INSERT INTO finam_positions(account_id,robot_id,run_id,symbol,side,status,exchange) VALUES($1,$2,$3,'Y','BUY','draft','test')`, tc.account, tc.robot, tc.run)
				if tc.name == "valid" {
					require.NoError(t, err)
				} else {
					require.Error(t, err)
					require.Equal(t, before, t63R14Snapshot(t, reader))
				}
			})
		}
	})
	t.Run("AC_DATA_011", func(t *testing.T) {
		db, reader := t63R14ContractDB(t)
		b := t63R14SeedHistory(t, db, "B")
		a := t63CreateRobot(t, db, "A", "empty")
		before := sourceGuardSnapshot(t, reader, "B")
		require.Len(t, t63R14Membership(t, reader, "A"), 1)
		require.NoError(t, NewRobotStore(db).Delete(ctx, "A", a.ID))
		got, err := NewRobotStore(reader).GetByID(ctx, "A", a.ID)
		require.NoError(t, err)
		require.Nil(t, got)
		require.Empty(t, t63R14Membership(t, reader, "A"))
		require.Equal(t, before, sourceGuardSnapshot(t, reader, "B"))
		require.Equal(t, []string{b.robot.ID}, t63R14Membership(t, reader, "B"))
	})
	t.Run("AC_EDGE_007", func(t *testing.T) {
		db, reader := t63R14ContractDB(t)
		a := t63R14SeedHistory(t, db, "A")
		other := t63CreateRobot(t, db, "A", "other")
		p := &FinamPosition{RobotID: other.ID, Symbol: "Y", Side: "BUY", Status: PositionStatusDraft, Exchange: "test"}
		require.NoError(t, NewPositionStore(db).CreatePosition(ctx, "A", p))
		ref, _, err := NewOrderStore(db).CreateOrderRef(ctx, "A", &FinamOrder{OrderID: "other-O", ExecID: "O", RobotID: &other.ID, PositionID: p.ID, Symbol: "Y", Side: "BUY", Quantity: decimal.NewFromInt(1)})
		require.NoError(t, err)
		require.NotEqual(t, a.ref.IdentityID, ref.IdentityID)
		before := t63R14Snapshot(t, reader)
		o, err := NewOrderStore(reader).LookupKnownOrder(ctx, "A", "O", "")
		require.NoError(t, err)
		e, err := NewOrderStore(reader).LookupKnownOrder(ctx, "A", "", "O")
		require.NoError(t, err)
		require.Equal(t, a.ref.IdentityID, o.Ref.IdentityID)
		require.Equal(t, &a.robot.ID, o.RobotID)
		require.Equal(t, ref.IdentityID, e.Ref.IdentityID)
		require.Equal(t, &other.ID, e.RobotID)
		require.Equal(t, before, t63R14Snapshot(t, reader))
	})
	t.Run("AC_SEC_003", func(t *testing.T) {
		db, reader := t63R14ContractDB(t)
		b := t63R14SeedHistory(t, db, "B")
		before := t63R14Snapshot(t, reader)
		forged := *b.robot
		forged.AccountID = "A"
		_, err := NewRobotRunStore(db).AcquireRun(ctx, forged.AccountID, forged.ID, "intruder", time.Hour, time.Now().UTC())
		require.ErrorIs(t, err, types.ErrOwnerMismatch)
		require.Equal(t, before, t63R14Snapshot(t, reader))
		own := t63CreateRobot(t, db, "A", "same")
		run, err := NewRobotRunStore(db).AcquireRun(ctx, "A", own.ID, "owner", time.Hour, time.Now().UTC())
		require.NoError(t, err)
		require.Equal(t, own.ID, run.RobotID)
	})
}

func t63R14WaitBlocked(t *testing.T, db *sql.DB, pid int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	require.Eventually(t, func() bool {
		var waiting bool
		err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks WHERE pid=$1 AND NOT granted)`, pid).Scan(&waiting)
		return err == nil && waiting
	}, 3*time.Second, time.Millisecond, "второй writer должен реально ждать SQL lock")
}
func t63R14Tx(t *testing.T, db *sql.DB) (*sql.Tx, int) {
	t.Helper()
	tx, err := db.BeginTx(context.Background(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	var pid int
	require.NoError(t, tx.QueryRow(`SELECT pg_backend_pid()`).Scan(&pid))
	return tx, pid
}
func TestT63R11Concurrency(t *testing.T) {
	t.Run("AC_CONC_009", t63R14DeleteRace)
	t.Run("AC_CONC_010", t63R14UnknownRace)
	t.Run("AC_CONC_005", t63R14CompatibleIdentityWriters)
	t.Run("AC_CONC_006", t63R14CompetingIdentityWriters)
	t.Run("AC_CONC_007", func(t *testing.T) { t63R14TradeWriters(t, false) })
	t.Run("AC_CONC_008", func(t *testing.T) { t63R14TradeWriters(t, true) })
	ctx := context.Background()
	for _, ac := range []string{"AC_CONC_001", "AC_CONC_002"} {
		t.Run(ac, func(t *testing.T) {
			db, reader := t63R14ContractDB(t)
			tx1, _ := t63R14Tx(t, db)
			tx2, pid2 := t63R14Tx(t, db)
			register := func(tx *sql.Tx, account string) (*Robot, error) {
				return NewRobotStore(db).CreateOrGetByName(WithTx(ctx, tx), account, &Robot{Name: "same", StrategyType: "test", Symbol: "X", Exchange: "test", Status: RobotStatusRunning})
			}
			first, err := register(tx1, "A")
			require.NoError(t, err)
			account2 := "A"
			if ac == "AC_CONC_002" {
				account2 = "B"
			}
			type result struct {
				r   *Robot
				err error
			}
			done := make(chan result, 1)
			go func() { r, e := register(tx2, account2); done <- result{r, e} }()
			if ac == "AC_CONC_001" {
				t63R14WaitBlocked(t, reader, pid2)
				require.NoError(t, tx1.Commit())
			}
			var second result
			select {
			case second = <-done:
			case <-time.After(3 * time.Second):
				t.Fatal("registration did not finish")
			}
			require.NoError(t, second.err)
			require.NoError(t, tx2.Commit())
			if ac == "AC_CONC_002" {
				require.NoError(t, tx1.Commit())
				require.NotEqual(t, first.ID, second.r.ID)
			} else {
				require.Equal(t, first.ID, second.r.ID)
			}
			for _, r := range []*Robot{first, second.r} {
				got, err := NewRobotStore(reader).GetByName(ctx, r.AccountID, "same")
				require.NoError(t, err)
				require.Equal(t, r.ID, got.ID)
				require.Equal(t, "same", got.Name)
				require.Equal(t, r.AccountID, got.AccountID)
				require.Equal(t, []string{r.ID}, t63R14Membership(t, reader, r.AccountID))
			}
		})
	}
	t.Run("AC_CONC_003", func(t *testing.T) {
		for _, status := range []RobotStatus{RobotStatusStopped, RobotStatusError, RobotStatusPendingStop} {
			t.Run(string(status), func(t *testing.T) {
				db, reader := t63R14ContractDB(t)
				old := t63CreateRobot(t, db, "A", "same")
				require.Equal(t, RobotStatusRunning, old.Status)
				stop, _ := t63R14Tx(t, db)
				seed, pid := t63R14Tx(t, db)
				require.NoError(t, NewRobotStore(db).UpdateStatus(WithTx(ctx, stop), "A", old.ID, status, nil))
				// Production использует единственный upsert: ожидание row lock — точка сериализации stale registration.
				type result struct {
					r   *Robot
					err error
				}
				done := make(chan result, 1)
				go func() { r, e := NewRobotStore(db).CreateOrGetByName(WithTx(ctx, seed), "A", old); done <- result{r, e} }()
				t63R14WaitBlocked(t, reader, pid)
				require.NoError(t, stop.Commit())
				var resultValue result
				select {
				case resultValue = <-done:
				case <-time.After(3 * time.Second):
					t.Fatal("seed blocked")
				}
				require.NoError(t, resultValue.err)
				require.NoError(t, seed.Commit())
				require.Equal(t, status, resultValue.r.Status)
				got, err := NewRobotStore(reader).GetByID(ctx, "A", old.ID)
				require.NoError(t, err)
				require.Equal(t, status, got.Status)
				require.Equal(t, old.ID, got.ID)
			})
		}
	})
	t.Run("AC_CONC_004", func(t *testing.T) {
		for _, mode := range []string{"insert", "delete", "rollback"} {
			t.Run(mode, func(t *testing.T) {
				db, reader := t63R14ContractDB(t)
				var old *Robot
				if mode == "delete" {
					old = t63CreateRobot(t, db, "A", "same")
				}
				before := t63R14Membership(t, reader, "A")
				tx, _ := t63R14Tx(t, db)
				tctx := WithTx(ctx, tx)
				var inserted *Robot
				if mode == "delete" {
					require.NoError(t, NewRobotStore(db).Delete(tctx, "A", old.ID))
				} else {
					var err error
					inserted, err = NewRobotStore(db).CreateOrGetByName(tctx, "A", &Robot{Name: "same", StrategyType: "test", Symbol: "X", Exchange: "test", Status: RobotStatusStopped})
					require.NoError(t, err)
				}
				require.ElementsMatch(t, before, t63R14Membership(t, reader, "A"), "reader при незавершённом writer видит только committed snapshot")
				if mode == "rollback" {
					require.NoError(t, tx.Rollback())
					require.ElementsMatch(t, before, t63R14Membership(t, reader, "A"))
				} else {
					require.NoError(t, tx.Commit())
					after := t63R14Membership(t, reader, "A")
					if mode == "delete" {
						require.Empty(t, after)
					} else {
						require.Equal(t, []string{inserted.ID}, after)
					}
				}
			})
		}
	})
}

func t63R14ScopedReads(t *testing.T) {
	db, reader := t63R14ContractDB(t)
	ctx := context.Background()
	histories := []t63R14History{t63R14SeedHistory(t, db, "A"), t63R14SeedHistory(t, db, "B")}
	require.NotEqual(t, histories[0].ref.IdentityID, histories[1].ref.IdentityID)
	for _, h := range histories {
		t.Run(h.robot.AccountID, func(t *testing.T) {
			account := h.robot.AccountID
			rs, ps, os, ts := NewRobotStore(reader), NewPositionStore(reader), NewOrderStore(reader), NewTradeStore(reader)
			byID, err := rs.GetByID(ctx, account, h.robot.ID)
			require.NoError(t, err)
			require.Equal(t, h.robot, byID)
			byName, err := rs.GetByName(ctx, account, "same")
			require.NoError(t, err)
			require.Equal(t, byID, byName)
			list, err := rs.List(ctx, account)
			require.NoError(t, err)
			require.Equal(t, []*Robot{byID}, list)
			list, err = rs.ListByIDs(ctx, account, []string{histories[0].robot.ID, histories[1].robot.ID})
			require.NoError(t, err)
			require.Equal(t, []*Robot{byID}, list)
			require.Equal(t, []string{h.robot.ID}, t63R14Membership(t, reader, account))
			run, err := NewRobotRunStore(reader).GetRunByID(ctx, account, h.run.ID)
			require.NoError(t, err)
			require.Equal(t, h.robot.ID, run.RobotID)
			pos, err := ps.GetPositionByID(ctx, account, h.position.ID)
			require.NoError(t, err)
			require.Equal(t, account, pos.AccountID)
			require.Equal(t, h.robot.ID, pos.RobotID)
			require.Equal(t, &h.run.ID, pos.RunID)
			draft, err := ps.GetDraftPositionsByRobot(ctx, account, h.robot.ID)
			require.NoError(t, err)
			require.Equal(t, []*FinamPosition{pos}, draft)
			count, err := ps.CountByStatus(ctx, account, PositionStatusDraft)
			require.NoError(t, err)
			require.EqualValues(t, 1, count)
			audit, err := ps.GetPositionEventsByPositionID(ctx, account, pos.ID)
			require.NoError(t, err)
			require.Len(t, audit, 1)
			require.Equal(t, pos.ID, audit[0].PositionID)
			require.Equal(t, h.robot.ID, audit[0].RobotID)
			foreignAudit, err := ps.GetPositionEventsByPositionID(ctx, "foreign", pos.ID)
			require.NoError(t, err)
			require.Empty(t, foreignAudit)
			for _, alias := range [][2]string{{"O", ""}, {"", "E"}, {"O", "E"}} {
				row, err := os.GetOrderByID(ctx, account, alias[0], alias[1])
				require.NoError(t, err)
				require.Equal(t, account, row.AccountID)
				require.Equal(t, h.position.ID, row.PositionID)
				require.Equal(t, &h.robot.ID, row.RobotID)
				require.Equal(t, &h.run.ID, row.RunID)
				require.Equal(t, h.ref.IdentityID, row.IdentityID)
				known, err := os.LookupKnownOrder(ctx, account, alias[0], alias[1])
				require.NoError(t, err)
				require.Equal(t, h.ref, known.Ref)
				require.Equal(t, &h.position.ID, known.PositionID)
				require.Equal(t, &h.robot.ID, known.RobotID)
			}
			rows, err := os.GetOrdersByPositionID(ctx, account, pos.ID)
			require.NoError(t, err)
			require.Len(t, rows, 1)
			require.Equal(t, account, rows[0].AccountID)
			known, err := os.ListKnownOrders(ctx, account, pos.ID)
			require.NoError(t, err)
			require.Len(t, known, 1)
			require.Equal(t, h.ref, known[0].Ref)
			trades, err := ts.FindByPositionID(ctx, account, pos.ID)
			require.NoError(t, err)
			require.Len(t, trades, 1)
			require.Equal(t, account, trades[0].AccountID)
			require.Equal(t, h.position.ID, trades[0].PositionID)
			require.Equal(t, &h.robot.ID, trades[0].RobotID)
			require.Equal(t, &h.ref.IdentityID, trades[0].OrderIdentityID)
			require.NoError(t, NewPositionStore(db).MarkOpenRef(ctx, account, pos.ID, h.ref, time.Unix(200, 0).UTC()))
			for _, read := range []func(context.Context, string, string) ([]*FinamPosition, error){ps.GetOpenPositionsByRobot, ps.GetHeldPositionsByRobot} {
				rows, err := read(ctx, account, h.robot.ID)
				require.NoError(t, err)
				require.Len(t, rows, 1)
				require.Equal(t, account, rows[0].AccountID)
				require.Equal(t, pos.ID, rows[0].ID)
			}
		})
	}
}
func t63R14ImmutableOwner(t *testing.T) {
	for _, variant := range []string{"robot_model", "robot_scope", "robot_sql", "position_sql", "config", "transition"} {
		t.Run(variant, func(t *testing.T) {
			db, reader := t63R14ContractDB(t)
			h := t63R14SeedHistory(t, db, "A")
			ctx := context.Background()
			before := t63R14Snapshot(t, reader)
			var err error
			switch variant {
			case "robot_model":
				r := *h.robot
				r.AccountID = "B"
				err = NewRobotStore(db).Update(ctx, "A", &r)
			case "robot_scope":
				r := *h.robot
				r.AccountID = "B"
				err = NewRobotStore(db).Update(ctx, "B", &r)
			case "robot_sql":
				_, err = db.Exec(`UPDATE robots SET account_id='B' WHERE id=$1`, h.robot.ID)
			case "position_sql":
				_, err = db.Exec(`UPDATE finam_positions SET account_id='B' WHERE id=$1`, h.position.ID)
			case "config":
				err = NewRobotStore(db).UpdateConfig(ctx, "A", h.robot.ID, json.RawMessage(`{"account_id":"B"}`))
			case "transition":
				err = NewPositionStore(db).MarkOpeningRef(ctx, "B", h.position.ID, nil)
			}
			if variant == "config" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				require.Equal(t, before, t63R14Snapshot(t, reader))
			}
			robot, err := NewRobotStore(reader).GetByID(ctx, "A", h.robot.ID)
			require.NoError(t, err)
			require.Equal(t, "A", robot.AccountID)
			pos, err := NewPositionStore(reader).GetPositionByID(ctx, "A", h.position.ID)
			require.NoError(t, err)
			require.Equal(t, "A", pos.AccountID)
			require.Equal(t, h.robot.ID, pos.RobotID)
			require.Equal(t, &h.run.ID, pos.RunID)
			orders, err := NewOrderStore(reader).GetOrdersByPositionID(ctx, "A", pos.ID)
			require.NoError(t, err)
			require.Len(t, orders, 1)
			require.Equal(t, h.ref.IdentityID, orders[0].IdentityID)
		})
	}
}

// Inventory публичных writers: каждый вызов получает scope отдельно от persisted UUID.
var t63R14WriterNames = []string{
	"robot_create", "robot_upsert", "robot_update", "robot_status", "robot_config", "robot_error", "robot_delete",
	"run_acquire", "run_running", "run_renew", "run_sweep", "run_finish", "run_balance",
	"position_create", "position_open", "position_opening", "position_failed", "position_closing", "position_closed", "position_revert", "position_exit_price", "position_metrics", "position_open_ref", "position_close_ref", "position_close_id",
	"order_create", "order_evidence", "order_fill", "order_link", "trade_insert",
}

func t63R14Writer(t *testing.T, db *sql.DB, name string, h t63R14History) (func(context.Context, string) error, bool) {
	t.Helper()
	ctx := context.Background()
	rs, ps, os, runs := NewRobotStore(db), NewPositionStore(db), NewOrderStore(db), NewRobotRunStore(db)
	switch name {
	case "order_link":
		_, err := db.Exec(`UPDATE finam_order_identities SET position_id=NULL WHERE id=$1`, h.ref.IdentityID)
		require.NoError(t, err)
		_, err = db.Exec(`UPDATE finam_orders SET position_id='' WHERE identity_id=$1`, h.ref.IdentityID)
		require.NoError(t, err)
	case "robot_delete":
		h.robot = t63CreateRobot(t, db, h.robot.AccountID, "empty")
	case "run_acquire", "run_sweep":
		_, err := db.Exec(`UPDATE robot_runs SET lease_until=now()-interval '1 hour' WHERE id=$1`, h.run.ID)
		require.NoError(t, err)
	case "position_closing", "position_closed", "position_revert", "position_close_id":
		require.NoError(t, ps.MarkOpenRef(ctx, h.robot.AccountID, h.position.ID, h.ref, time.Unix(200, 0).UTC()))
		closeRef, err := NewOrderIdentityStore(db).RecordEvidence(ctx, OrderEvidence{AccountID: h.robot.AccountID, OrderID: "close", ExecID: "close-E", RobotID: &h.robot.ID, PositionID: h.position.ID, Side: "SELL", Symbol: "X"})
		require.NoError(t, err)
		h.ref = closeRef
		if name != "position_closing" {
			require.NoError(t, ps.MarkClosingRef(ctx, h.robot.AccountID, h.position.ID, h.ref, time.Unix(201, 0).UTC()))
		}
	}
	noop := name == "run_finish" || name == "run_balance" || name == "position_exit_price" || name == "position_metrics" || name == "run_running" || name == "run_renew" || name == "run_sweep" || name == "order_fill"
	return func(ctx context.Context, scope string) error {
		switch name {
		case "robot_create":
			r := *h.robot
			r.ID = uuid.NewString()
			r.Name = "new"
			return rs.Create(ctx, scope, &r)
		case "robot_upsert":
			r := *h.robot
			r.Name = "new"
			_, err := rs.CreateOrGetByName(ctx, scope, &r)
			return err
		case "robot_update":
			r := *h.robot
			r.AccountID = scope
			r.StrategyType = "changed"
			return rs.Update(ctx, scope, &r)
		case "robot_status":
			return rs.UpdateStatus(ctx, scope, h.robot.ID, RobotStatusStopped, nil)
		case "robot_config":
			return rs.UpdateConfig(ctx, scope, h.robot.ID, json.RawMessage(`{"changed":true}`))
		case "robot_error":
			return rs.UpdateLastError(ctx, scope, h.robot.ID, "test failure")
		case "robot_delete":
			return rs.Delete(ctx, scope, h.robot.ID)
		case "run_acquire":
			_, err := runs.AcquireRun(ctx, scope, h.robot.ID, "new-owner", time.Hour, time.Now().UTC())
			return err
		case "run_running":
			ok, err := runs.MarkRunRunningGuarded(ctx, scope, h.run.ID, "owner")
			if scope == h.robot.AccountID {
				require.True(t, ok)
			} else {
				require.False(t, ok)
			}
			return err
		case "run_renew":
			ids, err := runs.RenewLeases(ctx, scope, []string{h.run.ID}, "owner", 2*time.Hour)
			if scope == h.robot.AccountID {
				require.Equal(t, []string{h.run.ID}, ids)
			} else {
				require.Empty(t, ids)
			}
			return err
		case "run_sweep":
			n, err := runs.SweepExpiredLeases(ctx, scope)
			if scope == h.robot.AccountID {
				require.EqualValues(t, 1, n)
			} else {
				require.Zero(t, n)
			}
			return err
		case "run_finish":
			return runs.FinishRun(ctx, scope, h.run.ID, RobotRunStopped, nil, nil, time.Unix(300, 0).UTC())
		case "run_balance":
			return runs.SetRunBalance(ctx, scope, h.run.ID, 100, 110, 10)
		case "position_create":
			p := &FinamPosition{RobotID: h.robot.ID, RunID: &h.run.ID, Symbol: "Y", Side: "BUY", Status: PositionStatusDraft, Exchange: "test"}
			return ps.CreatePosition(ctx, scope, p)
		case "position_open":
			return ps.MarkOpenRef(ctx, scope, h.position.ID, h.ref, time.Unix(300, 0).UTC())
		case "position_opening":
			return ps.MarkOpeningRef(ctx, scope, h.position.ID, &h.ref)
		case "position_failed":
			return ps.MarkFailed(ctx, scope, h.position.ID, "test")
		case "position_closing":
			return ps.MarkClosingRef(ctx, scope, h.position.ID, h.ref, time.Unix(300, 0).UTC())
		case "position_closed":
			return ps.ClosePositionRef(ctx, scope, h.position.ID, h.ref, time.Unix(300, 0).UTC())
		case "position_revert":
			return ps.RevertClosing(ctx, scope, h.position.ID)
		case "position_exit_price":
			return ps.SetSignalExitPrice(ctx, scope, h.position.ID, 110)
		case "position_metrics":
			price := 110.0
			return ps.UpdatePositionMetrics(ctx, scope, h.position.ID, PositionMetrics{Profit: &price})
		case "position_open_ref":
			return ps.SetOpenOrderRef(ctx, scope, h.position.ID, h.ref)
		case "position_close_ref":
			return ps.SetCloseOrderRef(ctx, scope, h.position.ID, h.ref)
		case "position_close_id":
			return ps.SetCloseOrderIDRef(ctx, scope, h.position.ID, h.ref)
		case "order_create":
			o := *h.order
			o.AccountID = scope
			o.OrderID = "new-O"
			o.ExecID = "new-E"
			_, _, err := os.CreateOrderRef(ctx, scope, &o)
			return err
		case "order_evidence":
			_, err := os.RecordEvidence(ctx, OrderEvidence{AccountID: scope, OrderID: "new-O", ExecID: "new-E", RobotID: &h.robot.ID, RunID: &h.run.ID, PositionID: h.position.ID, Symbol: "X", Side: "BUY"})
			return err
		case "order_fill":
			return os.UpdateOrderFilledQuantity(ctx, scope, "O", "E", decimal.NewFromInt(1))
		case "order_link":
			return os.SetPositionID(ctx, scope, "O", h.position.ID)
		case "trade_insert":
			trade := *h.trade
			trade.AccountID = scope
			trade.TradeID = "new-T"
			_, err := NewTradeStore(db).InsertOutcome(ctx, scope, &trade)
			return err
		}
		panic("unknown writer")
	}, noop
}
func t63R14ForeignWrites(t *testing.T) {
	for _, name := range t63R14WriterNames {
		t.Run(name, func(t *testing.T) {
			db, reader := t63R14ContractDB(t)
			h := t63R14SeedHistory(t, db, "B")
			write, noop := t63R14Writer(t, db, name, h)
			before := t63R14Snapshot(t, reader)
			err := write(context.Background(), "A")
			if noop {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
			require.Equal(t, before, t63R14Snapshot(t, reader))
			require.NoError(t, write(context.Background(), "B"))
		})
	}
}
func t63R14ExternalTransactions(t *testing.T) {
	for _, name := range t63R14WriterNames {
		if name == "run_acquire" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			db, reader := t63R14ContractDB(t)
			h := t63R14SeedHistory(t, db, "A")
			write, _ := t63R14Writer(t, db, name, h)
			before := t63R14Snapshot(t, reader)
			tx, _ := t63R14Tx(t, db)
			require.NoError(t, write(WithTx(context.Background(), tx), "A"))
			require.Equal(t, before, t63R14Snapshot(t, reader), "uncommitted rows/refs/audit не видны reader")
			require.NoError(t, tx.Rollback())
			require.Equal(t, before, t63R14Snapshot(t, reader))
			tx, _ = t63R14Tx(t, db)
			require.NoError(t, write(WithTx(context.Background(), tx), "A"))
			require.NoError(t, tx.Commit())
			if name != "position_close_id" {
				require.NotEqual(t, before, t63R14Snapshot(t, reader), "positive commit должен сохранить эффект")
			}
		})
	}
}

func t63R14HistoryDelete(t *testing.T) {
	for i, kind := range []string{"run", "position", "order", "trade", "event", "snapshot"} {
		t.Run(kind, func(t *testing.T) {
			db, dsn := t63MigrationFixtureDB(t)
			robot, position := uuid.NewString(), uuid.NewString()
			statuses := []string{"running", "stopped", "error", "pending_stop", "terminated"}
			_, err := db.Exec(`INSERT INTO robots(id,name,strategy_type,symbol,exchange,status) VALUES($1,'history','test','X','test',$2)`, robot, statuses[i%len(statuses)])
			require.NoError(t, err)
			switch kind {
			case "run":
				_, err = db.Exec(`INSERT INTO robot_runs(robot_id,status) VALUES($1,'stopped')`, robot)
			case "position":
				_, err = db.Exec(`INSERT INTO finam_positions(id,robot_id,symbol,side,status,exchange) VALUES($1,$2,'X','BUY','closed','test')`, position, robot)
			case "order":
				_, err = db.Exec(`INSERT INTO finam_orders(order_id,exec_id,robot_id,position_id,symbol,side) VALUES('O','E',$1,$2,'X','BUY')`, robot, position)
			case "trade":
				_, err = db.Exec(`INSERT INTO finam_trades(trade_id,robot_id,position_id,symbol,side,price,size,transact_at) VALUES('T',$1,$2,'X','BUY',100,1,now())`, robot, position)
			case "event":
				_, err = db.Exec(`INSERT INTO position_events(robot_id,position_id,symbol,to_status) VALUES($1,$2,'X','closed')`, robot, position)
			case "snapshot":
				_, err = db.Exec(`INSERT INTO strategy_snapshots(robot_id,payload) VALUES($1,'{}')`, robot)
			}
			require.NoError(t, err)
			t63RunMigration(t, dsn, "20261002000001")
			reader, err := sql.Open("postgres", dsn)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, reader.Close()) })
			before := t63R14Snapshot(t, reader)
			require.ErrorContains(t, NewRobotStore(db).Delete(context.Background(), "1993176", robot), "history prevents delete")
			require.Equal(t, before, t63R14Snapshot(t, reader))
			_, err = db.Exec(`DELETE FROM robots WHERE id=$1`, robot)
			require.ErrorContains(t, err, "history prevents delete")
			require.Equal(t, before, t63R14Snapshot(t, reader))
		})
	}
}
func t63R14WriterParents(t *testing.T) {
	t.Run("canonical_reference", t63R14CanonicalTradeInput)
	for _, operation := range []string{"create_order", "evidence", "trade", "link"} {
		t.Run(operation, func(t *testing.T) {
			db, reader := t63R14ContractDB(t)
			a, b := t63R14SeedHistory(t, db, "A"), t63R14SeedHistory(t, db, "B")
			other := t63CreateRobot(t, db, "A", "other")
			run, err := NewRobotRunStore(db).AcquireRun(context.Background(), "A", other.ID, "owner", time.Hour, time.Now().UTC())
			require.NoError(t, err)
			p := &FinamPosition{RobotID: other.ID, RunID: &run.ID, Symbol: "X", Side: "BUY", Status: PositionStatusDraft, Exchange: "test"}
			require.NoError(t, NewPositionStore(db).CreatePosition(context.Background(), "A", p))
			for _, field := range []string{"robot", "position", "run", "account", "canonical"} {
				if operation == "link" && field != "position" {
					continue
				}
				if field == "canonical" && operation != "trade" {
					continue
				}
				t.Run(field, func(t *testing.T) {
					ctx := context.Background()
					order := *a.order
					order.OrderID = "new-O"
					order.ExecID = "new-E"
					trade := *a.trade
					trade.TradeID = "new-T"
					scope := "A"
					switch field {
					case "robot":
						order.RobotID = &other.ID
						trade.RobotID = &other.ID
					case "position":
						order.PositionID = p.ID
						trade.PositionID = p.ID
					case "run":
						order.RunID = &run.ID
						trade.RunID = &run.ID
					case "account":
						scope = "B"
						order.AccountID = "B"
						trade.AccountID = "B"
					case "canonical":
						trade.OrderIdentityID = &b.ref.IdentityID
					}
					before := t63R14Snapshot(t, reader)
					var err error
					switch operation {
					case "create_order":
						_, _, err = NewOrderStore(db).CreateOrderRef(ctx, scope, &order)
					case "evidence":
						_, err = NewOrderStore(db).RecordEvidence(ctx, OrderEvidence{AccountID: scope, OrderID: order.OrderID, ExecID: order.ExecID, RobotID: order.RobotID, RunID: order.RunID, PositionID: order.PositionID, Symbol: order.Symbol, Side: order.Side})
					case "trade":
						_, err = NewTradeStore(db).InsertOutcome(ctx, scope, &trade)
					case "link":
						err = NewOrderStore(db).SetPositionID(ctx, scope, "O", p.ID)
					}
					require.Error(t, err)
					require.True(t, errors.Is(err, types.ErrOwnerMismatch) || errors.Is(err, types.ErrIdentityConflict) || errors.Is(err, types.ErrNotFound), "typed ownership/identity refusal: %v", err)
					require.Equal(t, before, t63R14Snapshot(t, reader))
				})
			}
			ctx := context.Background()
			switch operation {
			case "create_order":
				o := *a.order
				o.OrderID = "valid-O"
				o.ExecID = "valid-E"
				_, _, err = NewOrderStore(db).CreateOrderRef(ctx, "A", &o)
			case "evidence":
				_, err = NewOrderStore(db).RecordEvidence(ctx, OrderEvidence{AccountID: "A", OrderID: "valid-O", ExecID: "valid-E", RobotID: &a.robot.ID, PositionID: a.position.ID, RunID: &a.run.ID, Symbol: "X", Side: "BUY"})
			case "trade":
				tr := *a.trade
				tr.TradeID = "valid-T"
				_, err = NewTradeStore(db).InsertOutcome(ctx, "A", &tr)
			case "link":
				err = NewOrderStore(db).SetPositionID(ctx, "A", "O", a.position.ID)
			}
			require.NoError(t, err)
		})
	}
}

func t63R14CanonicalTradeInput(t *testing.T) {
	for _, raw := range []bool{false, true} {
		for _, owner := range []string{"foreign", "other_robot", "matching"} {
			t.Run(fmt.Sprintf("raw_%t_%s", raw, owner), func(t *testing.T) {
				db, reader := t63R14ContractDB(t)
				a, b := t63R14SeedHistory(t, db, "A"), t63R14SeedHistory(t, db, "B")
				other := t63CreateRobot(t, db, "A", "other")
				p := &FinamPosition{RobotID: other.ID, Symbol: "X", Side: "BUY", Status: PositionStatusDraft, Exchange: "test"}
				require.NoError(t, NewPositionStore(db).CreatePosition(context.Background(), "A", p))
				ref, err := NewOrderIdentityStore(db).RecordEvidence(context.Background(), OrderEvidence{AccountID: "A", OrderID: "other-O", RobotID: &other.ID, PositionID: p.ID, Symbol: "X", Side: "BUY"})
				require.NoError(t, err)
				tr := *a.trade
				tr.TradeID = "new-T"
				if !raw {
					tr.OrderID = ""
				}
				switch owner {
				case "foreign":
					tr.OrderIdentityID = &b.ref.IdentityID
				case "other_robot":
					tr.OrderIdentityID = &ref.IdentityID
				}
				before := t63R14Snapshot(t, reader)
				tx, _ := t63R14Tx(t, db)
				outcome, err := NewTradeStore(db).InsertOutcome(WithTx(context.Background(), tx), "A", &tr)
				if owner == "matching" {
					require.NoError(t, err)
					require.Equal(t, TradeInserted, outcome)
				} else {
					require.ErrorIs(t, err, types.ErrIdentityConflict)
				}
				require.NoError(t, tx.Commit(), "typed refusal не оставляет частичной записи в transaction caller")
				if owner == "matching" {
					rows, err := NewTradeStore(reader).FindByPositionID(context.Background(), "A", a.position.ID)
					require.NoError(t, err)
					require.Len(t, rows, 2)
					require.Equal(t, &a.ref.IdentityID, tr.OrderIdentityID)
				} else {
					require.Equal(t, before, t63R14Snapshot(t, reader))
				}
			})
		}
	}
}

func t63R14TradeWriters(t *testing.T, conflict bool) {
	for _, winner := range []int{0, 1} {
		t.Run(fmt.Sprint(winner), func(t *testing.T) {
			db, reader := t63R14ContractDB(t)
			a, b := t63R14SeedHistory(t, db, "A"), t63R14SeedHistory(t, db, "B")
			beforeB := sourceGuardSnapshot(t, reader, "B")
			first, second := *a.trade, *a.trade
			first.TradeID = "contended"
			second.TradeID = "contended"
			second.Size = decimal.RequireFromString("1.00")
			second.OrderID = ""
			if conflict {
				second.Price = 101
				second.Size = decimal.NewFromInt(2)
			}
			if winner == 1 {
				first, second = second, first
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			tx1, _ := t63R14Tx(t, db)
			tx2, pid := t63R14Tx(t, db)
			outcome, err := NewTradeStore(db).InsertOutcome(WithTx(ctx, tx1), "A", &first)
			require.NoError(t, err)
			require.Equal(t, TradeInserted, outcome)
			type result struct {
				outcome TradeInsertOutcome
				err     error
			}
			done := make(chan result, 1)
			go func() {
				out, e := NewTradeStore(reader).InsertOutcome(WithTx(ctx, tx2), "A", &second)
				done <- result{out, e}
			}()
			t63R14WaitBlocked(t, reader, pid)
			independent := *b.trade
			independent.TradeID = "contended"
			outcome, err = NewTradeStore(reader).InsertOutcome(ctx, "B", &independent)
			require.NoError(t, err)
			require.Equal(t, TradeInserted, outcome)
			require.NoError(t, tx1.Commit())
			var got result
			select {
			case got = <-done:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			if conflict {
				require.ErrorIs(t, got.err, types.ErrContentConflict)
				require.NoError(t, tx2.Rollback())
			} else {
				require.NoError(t, got.err)
				require.Equal(t, TradeCompatibleReplay, got.outcome)
				require.NoError(t, tx2.Commit())
			}
			rows, err := NewTradeStore(reader).FindByPositionID(ctx, "A", a.position.ID)
			require.NoError(t, err)
			require.Len(t, rows, 2)
			found := 0
			for _, row := range rows {
				if row.TradeID == "contended" {
					found++
					require.Equal(t, first.Price, row.Price)
					require.True(t, first.Size.Equal(row.Size))
					require.Equal(t, &a.ref.IdentityID, row.OrderIdentityID)
				}
			}
			require.Equal(t, 1, found)
			// B был независим; первоначальный факт остаётся неизменным, добавлен только свой contended.
			require.NotEqual(t, beforeB, sourceGuardSnapshot(t, reader, "B"))
			brows, err := NewTradeStore(reader).FindByPositionID(ctx, "B", b.position.ID)
			require.NoError(t, err)
			require.Len(t, brows, 2)
			for _, row := range brows {
				require.Equal(t, 100.0, row.Price)
				require.True(t, row.Size.Equal(decimal.NewFromInt(1)))
			}
		})
	}
}
func t63R14CompatibleIdentityWriters(t *testing.T) {
	for _, pair := range [][2]string{{"live", "recovery"}, {"live", "create"}, {"recovery", "create"}} {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s_%s_reverse_%t", pair[0], pair[1], reverse), func(t *testing.T) {
				db, reader := t63R14ContractDB(t)
				h := t63R14SeedHistory(t, db, "A")
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				evidence := OrderEvidence{AccountID: "A", OrderID: "new-O", ExecID: "new-E", RobotID: &h.robot.ID, PositionID: h.position.ID, RunID: &h.run.ID, Symbol: "X", Side: "BUY"}
				early := evidence
				early.OrderID = ""
				seed, err := NewOrderIdentityStore(db).RecordEvidence(ctx, early)
				require.NoError(t, err)
				write := func(ctx context.Context, mode string) (types.OrderRef, error) {
					switch mode {
					case "live":
						return NewOrderStore(db).RecordEvidence(ctx, evidence)
					case "recovery":
						return NewOrderIdentityStore(reader).RecordEvidence(ctx, evidence)
					default:
						o := *h.order
						o.OrderID = evidence.OrderID
						o.ExecID = evidence.ExecID
						ref, _, err := NewOrderStore(reader).CreateOrderRef(ctx, "A", &o)
						return ref, err
					}
				}
				if reverse {
					pair[0], pair[1] = pair[1], pair[0]
				}
				tx1, _ := t63R14Tx(t, db)
				tx2, pid := t63R14Tx(t, db)
				first, err := write(WithTx(ctx, tx1), pair[0])
				require.NoError(t, err)
				type result struct {
					ref types.OrderRef
					err error
				}
				done := make(chan result, 1)
				go func() { ref, e := write(WithTx(ctx, tx2), pair[1]); done <- result{ref, e} }()
				t63R14WaitBlocked(t, reader, pid)
				require.NoError(t, tx1.Commit())
				var second result
				select {
				case second = <-done:
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				require.NoError(t, second.err)
				require.NoError(t, tx2.Commit())
				require.Equal(t, seed.IdentityID, first.IdentityID)
				require.Equal(t, first, second.ref)
				for _, alias := range [][2]string{{"new-O", ""}, {"", "new-E"}} {
					known, err := NewOrderStore(reader).LookupKnownOrder(ctx, "A", alias[0], alias[1])
					require.NoError(t, err)
					require.Equal(t, first, known.Ref)
					payload, err := NewOrderStore(reader).GetOrderByID(ctx, "A", alias[0], alias[1])
					require.NoError(t, err)
					if pair[0] == "create" || pair[1] == "create" {
						require.NotNil(t, payload)
						require.Equal(t, first.IdentityID, payload.IdentityID)
					} else {
						require.Nil(t, payload)
					}
				}
				var n int
				require.NoError(t, reader.QueryRow(`SELECT count(*) FROM finam_order_identities WHERE account_id='A' AND (order_id='new-O' OR exec_id='new-E')`).Scan(&n))
				require.Equal(t, 1, n)
			})
		}
	}
}
func t63R14CompetingIdentityWriters(t *testing.T) {
	for _, mode := range []string{"same_E", "same_O"} {
		for _, winner := range []int{0, 1} {
			t.Run(fmt.Sprintf("%s_%d", mode, winner), func(t *testing.T) {
				db, reader := t63R14ContractDB(t)
				h := t63R14SeedHistory(t, db, "A")
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				evidence := []OrderEvidence{{AccountID: "A", OrderID: "O1", ExecID: "contended-E", RobotID: &h.robot.ID, PositionID: h.position.ID, Symbol: "X", Side: "BUY"}, {AccountID: "A", OrderID: "O2", ExecID: "contended-E", RobotID: &h.robot.ID, PositionID: h.position.ID, Symbol: "X", Side: "BUY"}}
				if mode == "same_E" {
					for _, ev := range evidence {
						ev.ExecID = ""
						_, err := NewOrderIdentityStore(db).RecordEvidence(ctx, ev)
						require.NoError(t, err)
					}
				} else {
					evidence[0].OrderID = "contended-O"
					evidence[1].OrderID = "contended-O"
					evidence[0].ExecID = "E1"
					evidence[1].ExecID = "E2"
				}
				tx1, _ := t63R14Tx(t, db)
				tx2, pid := t63R14Tx(t, db)
				ref, err := NewOrderIdentityStore(db).RecordEvidence(WithTx(ctx, tx1), evidence[winner])
				require.NoError(t, err)
				done := make(chan error, 1)
				go func() {
					_, err := NewOrderIdentityStore(reader).RecordEvidence(WithTx(ctx, tx2), evidence[1-winner])
					done <- err
				}()
				t63R14WaitBlocked(t, reader, pid)
				require.NoError(t, tx1.Commit())
				select {
				case err = <-done:
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				require.ErrorIs(t, err, types.ErrIdentityConflict)
				require.NoError(t, tx2.Rollback())
				for _, alias := range [][2]string{{ref.OrderID, ""}, {"", ref.ExecID}} {
					got, err := NewOrderIdentityStore(reader).LookupOrderIdentity(ctx, "A", alias[0], alias[1])
					require.NoError(t, err)
					require.Equal(t, ref, *got)
				}
				var n int
				require.NoError(t, reader.QueryRow(`SELECT count(*) FROM finam_order_identities WHERE account_id='A' AND order_id=$1 AND exec_id=$2`, ref.OrderID, ref.ExecID).Scan(&n))
				require.Equal(t, 1, n)
			})
		}
	}
}

func t63R14DeleteRace(t *testing.T) {
	for _, history := range []string{"position_fk", "order_without_fk"} {
		for _, deleteFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s_delete_%t", history, deleteFirst), func(t *testing.T) {
				db, reader := t63R14ContractDB(t)
				robot := t63CreateRobot(t, db, "A", "empty")
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				remove := func(ctx context.Context) error { return NewRobotStore(db).Delete(ctx, "A", robot.ID) }
				insert := func(ctx context.Context) error {
					if history == "position_fk" {
						return NewPositionStore(reader).CreatePosition(ctx, "A", &FinamPosition{RobotID: robot.ID, Symbol: "X", Side: "BUY", Status: PositionStatusDraft, Exchange: "test"})
					}
					_, _, err := NewOrderStore(reader).CreateOrderRef(ctx, "A", &FinamOrder{RobotID: &robot.ID, OrderID: "O", ExecID: "E", Symbol: "X", Side: "BUY", Quantity: decimal.NewFromInt(1)})
					return err
				}
				first, second := insert, remove
				if deleteFirst {
					first, second = remove, insert
				}
				tx1, _ := t63R14Tx(t, db)
				tx2, pid := t63R14Tx(t, db)
				require.NoError(t, first(WithTx(ctx, tx1)))
				done := make(chan error, 1)
				go func() { done <- second(WithTx(ctx, tx2)) }()
				t63R14WaitBlocked(t, reader, pid)
				require.NoError(t, tx1.Commit())
				var err error
				select {
				case err = <-done:
				case <-ctx.Done():
					t.Fatal(ctx.Err())
				}
				require.Error(t, err)
				require.NoError(t, tx2.Rollback())
				got, err := NewRobotStore(reader).GetByID(ctx, "A", robot.ID)
				require.NoError(t, err)
				var positions, orders int
				require.NoError(t, reader.QueryRow(`SELECT (SELECT count(*) FROM finam_positions WHERE robot_id=$1),(SELECT count(*) FROM finam_orders WHERE robot_id=$1)`, robot.ID).Scan(&positions, &orders))
				if deleteFirst {
					require.Nil(t, got)
					require.Zero(t, positions)
					require.Zero(t, orders)
				} else {
					require.NotNil(t, got)
					if history == "position_fk" {
						require.Equal(t, 1, positions)
					} else {
						require.Equal(t, 1, orders)
					}
				}
			})
		}
	}
}
func t63R14UnknownRace(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprint(reverse), func(t *testing.T) {
			db, dsn := t63MigrationFixtureDB(t)
			robot, _, _, position, _ := t63LegacyRobots(t, db)
			_, err := db.Exec(`INSERT INTO finam_orders(order_id,robot_id,position_id,side,symbol,quantity) VALUES('unknown-X',$1,$2,'BUY','X',1)`, robot, position)
			require.NoError(t, err)
			t63RunMigration(t, dsn, "20261002000001")
			reader, err := sql.Open("postgres", dsn)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, reader.Close()) })
			ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			before := sourceGuardSnapshot(t, reader, "1993176")
			gate, _ := t63R14Tx(t, db)
			require.NoError(t, lockIdentityKeys(ctx, gate, "1993176", [2]string{"order", "Y"}, [2]string{"exec", "unknown-X"}))
			tx1, pid1 := t63R14Tx(t, db)
			tx2, pid2 := t63R14Tx(t, db)
			evidence := func(ctx context.Context) error {
				_, err := NewOrderIdentityStore(db).RecordEvidence(ctx, OrderEvidence{AccountID: "1993176", OrderID: "Y", ExecID: "unknown-X", RobotID: &robot, PositionID: position, Symbol: "X", Side: "BUY"})
				return err
			}
			materialize := func(ctx context.Context) error {
				_, _, err := NewOrderStore(reader).CreateOrderRef(ctx, "1993176", &FinamOrder{OrderID: "Y", ExecID: "unknown-X", RobotID: &robot, PositionID: position, Symbol: "X", Side: "BUY", Quantity: decimal.NewFromInt(1)})
				return err
			}
			first, second := evidence, materialize
			if reverse {
				first, second = second, first
			}
			done1, done2 := make(chan error, 1), make(chan error, 1)
			go func() { done1 <- first(WithTx(ctx, tx1)) }()
			t63R14WaitBlocked(t, reader, pid1)
			go func() { done2 <- second(WithTx(ctx, tx2)) }()
			t63R14WaitBlocked(t, reader, pid2)
			own := t63CreateRobot(t, db, "B", "independent")
			_, err = NewOrderIdentityStore(reader).RecordEvidence(ctx, OrderEvidence{AccountID: "B", OrderID: "Y", ExecID: "unknown-X", RobotID: &own.ID, Symbol: "X", Side: "BUY"})
			require.NoError(t, err)
			require.NoError(t, gate.Rollback())
			// После первого отказа освобождаем его transaction locks, затем завершается второй writer.
			select {
			case err = <-done1:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
			require.NoError(t, tx1.Commit())
			select {
			case err = <-done2:
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
			require.NoError(t, tx2.Commit())
			require.Equal(t, before, sourceGuardSnapshot(t, reader, "1993176"))
		})
	}
}
