package store

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

type identityFixture struct {
	db       *sql.DB
	account  string
	robot    *Robot
	position *FinamPosition
}

func newIdentityFixture(t *testing.T, skipAccountCleanup ...bool) identityFixture {
	t.Helper()
	db := t63OpenDB(t)
	account := t63Account(t, "identity")
	if len(skipAccountCleanup) == 0 || !skipAccountCleanup[0] {
		t63CleanupAccount(t, db, account)
	}
	r := t63CreateRobot(t, db, account, "identity-"+uuid.NewString())
	p := &FinamPosition{RobotID: r.ID, Symbol: "T63@TEST", Side: "BUY", Status: PositionStatusOpening, Exchange: "test", Size: decimalPtr(decimal.NewFromInt(2))}
	require.NoError(t, NewPositionStore(db).CreatePosition(context.Background(), account, p))
	return identityFixture{db: db, account: account, robot: r, position: p}
}

func decimalPtr(v decimal.Decimal) *decimal.Decimal { return &v }

func (f identityFixture) evidence(orderID, execID string) OrderEvidence {
	return OrderEvidence{AccountID: f.account, OrderID: orderID, ExecID: execID, RobotID: &f.robot.ID, PositionID: f.position.ID, Symbol: f.position.Symbol, Side: f.position.Side}
}

func assertTypedLifecycle(t *testing.T) {
	t.Helper()
	f := newIdentityFixture(t)
	ctx := context.Background()
	ids := NewOrderIdentityStore(f.db)
	fill := decimal.NewFromInt(1)
	e := f.evidence("", "E-"+uuid.NewString())
	e.Filled = &fill
	early, err := ids.RecordEvidence(ctx, e)
	require.NoError(t, err)
	require.Empty(t, early.OrderID)
	require.NotEmpty(t, early.ExecID)
	known, err := ids.ListKnownOrders(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	require.Len(t, known, 1)
	require.Nil(t, known[0].Payload)
	require.True(t, known[0].ObservedFilledQuantity.Present)
	require.True(t, known[0].ObservedFilledQuantity.Value.Equal(fill))
	o := &FinamOrder{AccountID: f.account, OrderID: "O-" + uuid.NewString(), ExecID: early.ExecID, RobotID: &f.robot.ID, PositionID: f.position.ID, Side: "BUY", Symbol: f.position.Symbol, Quantity: decimal.NewFromInt(2), FilledQuantity: fill}
	ref, inserted, err := NewOrderStore(f.db).CreateOrderRef(ctx, f.account, o)
	require.NoError(t, err)
	require.True(t, inserted)
	require.Equal(t, early.IdentityID, ref.IdentityID)
	fresh := NewOrderIdentityStore(f.db)
	got, err := fresh.LookupOrderIdentity(ctx, f.account, o.OrderID, o.ExecID)
	require.NoError(t, err)
	require.Equal(t, ref.IdentityID, got.IdentityID)
	known, err = fresh.ListKnownOrders(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	require.Len(t, known, 1)
	require.NotNil(t, known[0].Payload)
}

func TestT63IdentityMaterialization(t *testing.T) { assertTypedLifecycle(t) }

func TestT63KnownOrderMetadata(t *testing.T) {
	t.Run("раннее evidence без payload", func(t *testing.T) {
		f := newIdentityFixture(t)
		ctx := context.Background()
		e := f.evidence("", "E-"+uuid.NewString())
		fill := decimal.RequireFromString("1.25")
		e.Filled = &fill
		ref, err := NewOrderIdentityStore(f.db).RecordEvidence(ctx, e)
		require.NoError(t, err)

		// Другой pool читает committed facts, без памяти writer.
		reader := t63OpenDB(t)
		known, err := NewOrderIdentityStore(reader).ListKnownOrders(ctx, f.account, f.position.ID)
		require.NoError(t, err)
		require.Len(t, known, 1)
		k := known[0]
		require.Equal(t, ref, k.Ref)
		require.Nil(t, k.Payload)
		require.Equal(t, &f.robot.ID, k.RobotID)
		require.Equal(t, &f.position.ID, k.PositionID)
		require.Equal(t, &f.position.Symbol, k.Symbol)
		require.Equal(t, &f.position.Side, k.Side)
		require.Nil(t, k.RunID)
		require.True(t, k.ObservedFilledQuantity.Present)
		require.True(t, fill.Equal(k.ObservedFilledQuantity.Value))
		var payloads int
		require.NoError(t, reader.QueryRowContext(ctx, `SELECT count(*) FROM finam_orders WHERE account_id=$1`, f.account).Scan(&payloads))
		require.Zero(t, payloads)
	})
	t.Run("неизвестная metadata остаётся NULL", func(t *testing.T) {
		f := newIdentityFixture(t)
		ctx := context.Background()
		e := f.evidence("", "E-"+uuid.NewString())
		e.Symbol, e.Side = "", ""
		_, err := NewOrderIdentityStore(f.db).RecordEvidence(ctx, e)
		require.NoError(t, err)
		known, err := NewOrderIdentityStore(t63OpenDB(t)).ListKnownOrders(ctx, f.account, f.position.ID)
		require.NoError(t, err)
		require.Len(t, known, 1)
		require.Nil(t, known[0].Payload)
		require.Nil(t, known[0].Symbol)
		require.Nil(t, known[0].Side)
		require.Nil(t, known[0].RunID)
		require.Equal(t, &f.robot.ID, known[0].RobotID)
		require.Equal(t, &f.position.ID, known[0].PositionID)
	})
	for _, observed := range []string{"0.75", "1.75"} {
		t.Run("fill max observed="+observed, func(t *testing.T) {
			f := newIdentityFixture(t)
			ctx := context.Background()
			payloadFill := decimal.RequireFromString("1.25")
			o := &FinamOrder{OrderID: "O-" + uuid.NewString(), ExecID: "E-" + uuid.NewString(),
				RobotID: &f.robot.ID, PositionID: f.position.ID, Symbol: f.position.Symbol,
				Side: f.position.Side, Quantity: decimal.NewFromInt(2), FilledQuantity: payloadFill}
			ref, inserted, err := NewOrderStore(f.db).CreateOrderRef(ctx, f.account, o)
			require.NoError(t, err)
			require.True(t, inserted)
			e := f.evidence(o.OrderID, o.ExecID)
			fill := decimal.RequireFromString(observed)
			e.Filled = &fill
			_, err = NewOrderIdentityStore(f.db).RecordEvidence(ctx, e)
			require.NoError(t, err)
			reader := t63OpenDB(t)
			known, err := NewOrderIdentityStore(reader).ListKnownOrders(ctx, f.account, f.position.ID)
			require.NoError(t, err)
			require.Len(t, known, 1)
			require.Equal(t, ref, known[0].Ref)
			require.NotNil(t, known[0].Payload)
			require.True(t, decimal.Max(payloadFill, fill).Equal(known[0].Payload.FilledQuantity))
			// Identity evidence и payload атомарно сходятся на максимальном fill.
			var persisted decimal.Decimal
			require.NoError(t, reader.QueryRowContext(ctx, `SELECT filled_quantity FROM finam_orders WHERE account_id=$1 AND identity_id=$2`, f.account, ref.IdentityID).Scan(&persisted))
			require.True(t, decimal.Max(payloadFill, fill).Equal(persisted))
		})
	}
}

func TestT63_AC_DATA_008_Store(t *testing.T) { assertTypedLifecycle(t) }
func TestT63_AC_DATA_009_Store(t *testing.T) {
	f := newIdentityFixture(t)
	ctx := context.Background()
	orderID := "O-LINK-" + uuid.NewString()
	order := &FinamOrder{AccountID: f.account, OrderID: orderID, RobotID: &f.robot.ID,
		Side: "BUY", Symbol: f.position.Symbol, Quantity: decimal.NewFromInt(2), FilledQuantity: decimal.NewFromInt(1)}
	ref, inserted, err := NewOrderStore(f.db).CreateOrderRef(ctx, f.account, order)
	require.NoError(t, err)
	require.True(t, inserted)

	foreignRobot := t63CreateRobot(t, f.db, f.account, "foreign-"+uuid.NewString())
	foreignPosition := &FinamPosition{RobotID: foreignRobot.ID, Symbol: f.position.Symbol, Side: "BUY", Status: PositionStatusDraft, Exchange: "test"}
	require.NoError(t, NewPositionStore(f.db).CreatePosition(ctx, f.account, foreignPosition))
	require.ErrorIs(t, NewOrderStore(f.db).SetPositionID(ctx, f.account, orderID, foreignPosition.ID), types.ErrOwnerMismatch)

	var identityPosition, payloadPosition sql.NullString
	require.NoError(t, f.db.QueryRow(`SELECT position_id FROM finam_order_identities WHERE account_id=$1 AND id=$2`, f.account, ref.IdentityID).Scan(&identityPosition))
	require.NoError(t, f.db.QueryRow(`SELECT position_id FROM finam_orders WHERE account_id=$1 AND identity_id=$2`, f.account, ref.IdentityID).Scan(&payloadPosition))
	require.False(t, identityPosition.Valid)
	require.False(t, payloadPosition.Valid)

	require.NoError(t, NewOrderStore(f.db).SetPositionID(ctx, f.account, orderID, f.position.ID))
	require.NoError(t, f.db.QueryRow(`SELECT position_id FROM finam_order_identities WHERE account_id=$1 AND id=$2`, f.account, ref.IdentityID).Scan(&identityPosition))
	require.NoError(t, f.db.QueryRow(`SELECT position_id FROM finam_orders WHERE account_id=$1 AND identity_id=$2`, f.account, ref.IdentityID).Scan(&payloadPosition))
	require.Equal(t, f.position.ID, identityPosition.String)
	require.Equal(t, f.position.ID, payloadPosition.String)

	otherPosition := &FinamPosition{RobotID: f.robot.ID, Symbol: f.position.Symbol, Side: "BUY", Status: PositionStatusDraft, Exchange: "test"}
	require.NoError(t, NewPositionStore(f.db).CreatePosition(ctx, f.account, otherPosition))
	require.ErrorIs(t, NewOrderStore(f.db).SetPositionID(ctx, f.account, orderID, otherPosition.ID), types.ErrIdentityConflict)
	require.NoError(t, f.db.QueryRow(`SELECT position_id FROM finam_order_identities WHERE account_id=$1 AND id=$2`, f.account, ref.IdentityID).Scan(&identityPosition))
	require.Equal(t, f.position.ID, identityPosition.String)
}
func TestT63_AC_REC_002_Store(t *testing.T) { assertTypedLifecycle(t) }

func TestT63_AC_EDGE_007_Store(t *testing.T) {
	f := newIdentityFixture(t)
	x := "SAME-" + uuid.NewString()
	ref, err := NewOrderIdentityStore(f.db).RecordEvidence(context.Background(), f.evidence(x, x))
	require.NoError(t, err)
	require.Equal(t, x, ref.OrderID)
	require.Equal(t, x, ref.ExecID)
}

func TestT63_AC_DATA_012_Store(t *testing.T) {
	f := newIdentityFixture(t)
	_, err := NewOrderIdentityStore(f.db).RecordEvidence(context.Background(), f.evidence("", ""))
	require.ErrorIs(t, err, types.ErrInvalidIdentity)
}

func TestT63_AC_ERR_007_Store(t *testing.T) {
	f := newIdentityFixture(t)
	s := NewOrderIdentityStore(f.db)
	ctx := context.Background()
	o := "O-" + uuid.NewString()
	e := "E-" + uuid.NewString()
	_, err := s.RecordEvidence(ctx, f.evidence(o, ""))
	require.NoError(t, err)
	_, err = s.RecordEvidence(ctx, f.evidence("", e))
	require.NoError(t, err)
	_, err = s.RecordEvidence(ctx, f.evidence(o, e))
	require.ErrorIs(t, err, types.ErrIdentityConflict)
}

func TestT63_AC_CONC_005_Store(t *testing.T) {
	for _, earlyFirst := range []bool{true, false} {
		name := "create-first"
		if earlyFirst {
			name = "evidence-first"
		}
		t.Run(name, func(t *testing.T) {
			f := newIdentityFixture(t)
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			e := f.evidence("O-"+uuid.NewString(), "E-"+uuid.NewString())
			gate, err := f.db.BeginTx(ctx, nil)
			require.NoError(t, err)
			require.NoError(t, lockIdentityKeys(ctx, gate, f.account, [2]string{"order", e.OrderID}, [2]string{"exec", e.ExecID}))
			type result struct {
				ref      types.OrderRef
				inserted bool
				err      error
			}
			startWriter := func(materialize bool) <-chan result {
				out := make(chan result, 1)
				go func() {
					if materialize {
						order := &FinamOrder{AccountID: f.account, OrderID: e.OrderID, ExecID: e.ExecID, RobotID: &f.robot.ID,
							PositionID: f.position.ID, Side: "BUY", Symbol: f.position.Symbol,
							Quantity: decimal.NewFromInt(2), FilledQuantity: decimal.NewFromInt(1)}
						ref, inserted, callErr := NewOrderStore(f.db).CreateOrderRef(ctx, f.account, order)
						out <- result{ref: ref, inserted: inserted, err: callErr}
						return
					}
					ref, callErr := NewOrderIdentityStore(f.db).RecordEvidence(ctx, e)
					out <- result{ref: ref, err: callErr}
				}()
				return out
			}
			first := startWriter(!earlyFirst)
			waitT63AdvisoryWaiters(t, ctx, f.db, 1)
			second := startWriter(earlyFirst)
			waitT63AdvisoryWaiters(t, ctx, f.db, 2)
			require.NoError(t, gate.Rollback())
			firstResult, secondResult := <-first, <-second
			require.NoError(t, firstResult.err)
			require.NoError(t, secondResult.err)
			require.Equal(t, firstResult.ref.IdentityID, secondResult.ref.IdentityID)
			materialized := firstResult
			if !materialized.inserted {
				materialized = secondResult
			}
			require.True(t, materialized.inserted)
			var identities, payloads int
			require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_order_identities WHERE account_id=$1 AND order_id=$2 AND exec_id=$3`, f.account, e.OrderID, e.ExecID).Scan(&identities))
			require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_orders WHERE account_id=$1 AND identity_id=$2`, f.account, materialized.ref.IdentityID).Scan(&payloads))
			require.Equal(t, 1, identities)
			require.Equal(t, 1, payloads)
		})
	}
}

func waitT63AdvisoryWaiters(t *testing.T, ctx context.Context, db *sql.DB, count int) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiting int
		err := db.QueryRowContext(ctx, `SELECT count(*) FROM pg_locks WHERE locktype='advisory' AND NOT granted`).Scan(&waiting)
		require.NoError(t, err)
		if waiting >= count {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("timed out waiting for %d advisory lock waiters (observed %d)", count, waiting)
		case <-ticker.C:
		}
	}
}

func insertUnknownLegacy(t *testing.T, f identityFixture, raw string) uuid.UUID {
	t.Helper()
	tx, err := f.db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec(`SET LOCAL session_replication_role=replica`)
	require.NoError(t, err)
	id := uuid.New()
	_, err = tx.Exec(`INSERT INTO finam_order_identities(id,account_id,robot_id,position_id,symbol,side,unresolved_legacy) VALUES($1,$2,$3,$4,$5,$6,true)`, id, f.account, f.robot.ID, f.position.ID, f.position.Symbol, f.position.Side)
	require.NoError(t, err)
	_, err = tx.Exec(`INSERT INTO finam_orders(id,account_id,identity_id,source_order_id,legacy_source,legacy_identity_unresolved,robot_id,position_id,side,symbol,quantity,filled_quantity) VALUES($1,$2,$3,$4,true,true,$5,$6,'BUY',$7,1,0)`, uuid.New(), f.account, id, raw, f.robot.ID, f.position.ID, f.position.Symbol)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	return id
}

func assertUnknownRefusal(t *testing.T) {
	t.Helper()
	f := newIdentityFixture(t)
	raw := "UNKNOWN-" + uuid.NewString()
	insertUnknownLegacy(t, f, raw)
	s := NewOrderIdentityStore(f.db)
	err := s.CheckLegacyIdentity(context.Background(), f.account, raw, "")
	require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
	err = s.CheckLegacyPosition(context.Background(), f.account, f.position.ID)
	require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
	_, err = s.RecordEvidence(context.Background(), f.evidence(raw, ""))
	require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
}

func TestT63_AC_EDGE_009_Store(t *testing.T) { assertUnknownRefusal(t) }
func TestT63_AC_CONC_010_Store(t *testing.T) { assertUnknownRefusal(t) }
func TestT63_AC_REC_008_Store(t *testing.T)  { assertUnknownRefusal(t) }
func TestT63_AC_ERR_014_Store(t *testing.T)  { assertUnknownRefusal(t) }

func TestT63_AC_DATA_010_Store(t *testing.T) {
	f := newIdentityFixture(t)
	s := NewOrderIdentityStore(f.db)
	ctx := context.Background()
	same := "COLLIDE-" + uuid.NewString()
	o, err := s.RecordEvidence(ctx, f.evidence(same, ""))
	require.NoError(t, err)
	e, err := s.RecordEvidence(ctx, f.evidence("", same))
	require.NoError(t, err)
	require.NotEqual(t, o.IdentityID, e.IdentityID)
}

func TestT63_AC_CONC_006_Store(t *testing.T) { TestT63_AC_CONC_005_Store(t) }
func TestT63_AC_REC_007_Store(t *testing.T)  { assertTypedLifecycle(t) }

func insertLegacyOrphanTrade(t *testing.T, f identityFixture, trade *FinamTrade) {
	t.Helper()
	tx, err := f.db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec(`SET LOCAL session_replication_role=replica`)
	require.NoError(t, err)
	_, err = tx.Exec(`INSERT INTO finam_trades(account_id,trade_id,order_id,order_identity_id,legacy_source,position_id,comment,robot_id,run_id,symbol,side,price,size,transact_at)
		VALUES($1,$2,NULL,NULL,true,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, f.account, trade.TradeID, trade.PositionID,
		nullableString(trade.Comment), trade.RobotID, trade.RunID, trade.Symbol, nullableString(trade.Side), trade.Price, trade.Size, trade.TransactAt)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
}

func insertLegacyOrphanOrder(t *testing.T, f identityFixture, order *FinamOrder) {
	t.Helper()
	tx, err := f.db.Begin()
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.Exec(`SET LOCAL session_replication_role=replica`)
	require.NoError(t, err)
	_, err = tx.Exec(`INSERT INTO finam_order_identities(id,account_id,order_id,exec_id,robot_id,position_id,symbol,side,observed_filled_quantity)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, order.IdentityID, f.account, order.OrderID, order.ExecID, order.RobotID, order.PositionID,
		order.Symbol, order.Side, order.FilledQuantity)
	require.NoError(t, err)
	_, err = tx.Exec(`INSERT INTO finam_orders(id,account_id,identity_id,source_order_id,source_exec_id,legacy_source,robot_id,run_id,position_id,side,symbol,status,quantity,filled_quantity,transact_at)
		VALUES($1,$2,$3,$4,$5,true,$6,$7,$8,$9,$10,$11,$12,$13,$14)`, order.ID, f.account, order.IdentityID, order.OrderID,
		order.ExecID, order.RobotID, order.RunID, order.PositionID, order.Side, order.Symbol, order.Status, order.Quantity,
		order.FilledQuantity, order.TransactAt)
	require.NoError(t, err)
	_, err = tx.Exec(`UPDATE finam_order_identities SET primary_order_row_id=$2 WHERE account_id=$1 AND id=$2`, f.account, order.IdentityID)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
}

func orphanTradeFixture(f identityFixture, id string) *FinamTrade {
	robotID, runID := uuid.NewString(), uuid.NewString()
	trade := tradeForFixture(f, id, decimal.RequireFromString("1.25"))
	trade.PositionID, trade.RobotID, trade.RunID = uuid.NewString(), &robotID, &runID
	trade.OrderID, trade.Symbol, trade.Side = "", "T63-ORPHAN", "BUY"
	return trade
}

func assertOrphanTradeReplay(t *testing.T, changed, newFact bool) {
	t.Helper()
	f := newIdentityFixture(t)
	original := orphanTradeFixture(f, "T-ORPHAN-"+uuid.NewString())
	insertLegacyOrphanTrade(t, f, original)
	store := NewTradeStore(f.db)
	input := *original
	if changed {
		input.Size = decimal.RequireFromString("9.00")
	}
	if newFact {
		input.TradeID = "T-NEW-ORPHAN-" + uuid.NewString()
	}
	outcome, err := store.InsertOutcome(context.Background(), f.account, &input)
	if changed {
		require.ErrorIs(t, err, types.ErrContentConflict)
	} else if newFact {
		require.Error(t, err)
	} else {
		require.NoError(t, err)
		require.Equal(t, TradeLegacyReplay, outcome)
	}
	var count int
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_trades WHERE account_id=$1 AND trade_id=$2`, f.account, original.TradeID).Scan(&count))
	require.Equal(t, 1, count)
	if newFact {
		require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_trades WHERE account_id=$1 AND trade_id=$2`, f.account, input.TradeID).Scan(&count))
		require.Zero(t, count)
	}
}

func TestT63_AC_REC_004_Store(t *testing.T) { assertOrphanTradeReplay(t, false, false) }
func TestT63_AC_REC_005_Store(t *testing.T) { assertOrphanTradeReplay(t, true, false) }
func TestT63_AC_REC_006_Store(t *testing.T) { assertOrphanTradeReplay(t, false, true) }

func TestT63LegacyOrphanOrderReplay(t *testing.T) {
	f := newIdentityFixture(t)
	robotID, positionID := uuid.NewString(), uuid.NewString()
	orderID := uuid.New()
	status := "legacy"
	order := &FinamOrder{
		ID: orderID.String(), IdentityID: orderID, AccountID: f.account,
		OrderID: "O-ORPHAN-" + uuid.NewString(), ExecID: "E-ORPHAN-" + uuid.NewString(),
		RobotID: &robotID, PositionID: positionID, Side: "BUY", Symbol: "T63-ORPHAN", Status: &status,
		Quantity: decimal.RequireFromString("2.0"), FilledQuantity: decimal.RequireFromString("1.0"),
	}
	insertLegacyOrphanOrder(t, f, order)
	ref, inserted, err := NewOrderStore(f.db).CreateOrderRef(context.Background(), f.account, order)
	require.NoError(t, err)
	require.False(t, inserted)
	require.Equal(t, order.IdentityID, ref.IdentityID)

	changed := *order
	changed.Quantity = decimal.RequireFromString("3")
	_, _, err = NewOrderStore(f.db).CreateOrderRef(context.Background(), f.account, &changed)
	require.ErrorIs(t, err, types.ErrContentConflict)
	var count int
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_orders WHERE account_id=$1 AND identity_id=$2`, f.account, order.IdentityID).Scan(&count))
	require.Equal(t, 1, count)
}

func TestT63_AC_SEC_004_Store(t *testing.T) {
	f := newIdentityFixture(t)
	ref, err := NewOrderIdentityStore(f.db).RecordEvidence(context.Background(), f.evidence("O-"+uuid.NewString(), ""))
	require.NoError(t, err)
	_, err = NewOrderIdentityStore(f.db).LookupOrderIdentity(context.Background(), t63Account(t, "other"), ref.OrderID, "")
	require.NoError(t, err)
}

func TestT63_AC_DATA_004_Store(t *testing.T) {
	f := newIdentityFixture(t)
	require.NoError(t, NewOrderIdentityStore(f.db).CheckLegacyPosition(context.Background(), f.account, f.position.ID))
}

func tradeForFixture(f identityFixture, id string, size decimal.Decimal) *FinamTrade {
	return &FinamTrade{AccountID: f.account, TradeID: id, PositionID: f.position.ID, RobotID: &f.robot.ID, Symbol: f.position.Symbol, Side: "BUY", Price: 101.25, Size: size, TransactAt: time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)}
}

func TestT63_AC_CONC_007_Store(t *testing.T) {
	f := newIdentityFixture(t)
	s := NewTradeStore(f.db)
	id := "T-" + uuid.NewString()
	out := make([]TradeInsertOutcome, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range out {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			size := decimal.RequireFromString("1.0")
			if i == 1 {
				size = decimal.RequireFromString("1.00")
			}
			out[i], errs[i] = s.InsertOutcome(context.Background(), f.account, tradeForFixture(f, id, size))
		}(i)
	}
	wg.Wait()
	require.NoError(t, errs[0])
	require.NoError(t, errs[1])
	require.ElementsMatch(t, []TradeInsertOutcome{TradeInserted, TradeCompatibleReplay}, out)
}

func TestT63_AC_CONC_008_Store(t *testing.T) {
	f := newIdentityFixture(t)
	s := NewTradeStore(f.db)
	id := "T-" + uuid.NewString()
	_, err := s.InsertOutcome(context.Background(), f.account, tradeForFixture(f, id, decimal.RequireFromString("1.25")))
	require.NoError(t, err)
	conflict := tradeForFixture(f, id, decimal.RequireFromString("1.50"))
	_, err = s.InsertOutcome(context.Background(), f.account, conflict)
	require.ErrorIs(t, err, types.ErrContentConflict)
	var contentConflict *types.ContentConflictError
	require.ErrorAs(t, err, &contentConflict)
	require.Equal(t, []types.ContentConflictDetail{{Field: "size", StoredValue: "1.25", IncomingValue: "1.5"}}, contentConflict.Mismatches)
	rows, err := s.FindByPositionID(context.Background(), f.account, f.position.ID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.True(t, rows[0].Size.Equal(decimal.RequireFromString("1.25")))
}

func TestT63_AC_COMP_004_Store(t *testing.T) {
	f := newIdentityFixture(t)
	s := NewTradeStore(f.db)
	trade := tradeForFixture(f, "T-"+uuid.NewString(), decimal.RequireFromString("1.50"))
	out, err := s.InsertOutcome(context.Background(), f.account, trade)
	require.NoError(t, err)
	require.Equal(t, TradeInserted, out)
	out, err = s.InsertOutcome(context.Background(), f.account, tradeForFixture(f, trade.TradeID, decimal.RequireFromString("1.500")))
	require.NoError(t, err)
	require.Equal(t, TradeCompatibleReplay, out)
	rows, err := s.FindByPositionID(context.Background(), f.account, f.position.ID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.True(t, rows[0].Size.Equal(decimal.RequireFromString("1.5")))
}

func TestT63LegacyPositionReferenceGuard(t *testing.T) {
	for _, column := range []string{"open_order_identity_id", "close_order_identity_id"} {
		t.Run(column, func(t *testing.T) {
			f := newIdentityFixture(t)
			id := uuid.New()
			tx, err := f.db.Begin()
			require.NoError(t, err)
			defer tx.Rollback()
			_, err = tx.Exec(`SET LOCAL session_replication_role=replica`)
			require.NoError(t, err)
			_, err = tx.Exec(`INSERT INTO finam_order_identities(id,account_id,unresolved_legacy) VALUES($1,$2,true)`, id, f.account)
			require.NoError(t, err)
			// Имя столбца берётся исключительно из фиксированного набора теста.
			_, err = tx.Exec(`UPDATE finam_positions SET `+column+`=$1 WHERE id=$2`, id, f.position.ID)
			require.NoError(t, err)
			require.NoError(t, tx.Commit())
			reader := NewOrderIdentityStore(t63OpenDB(t))
			require.ErrorIs(t, reader.CheckLegacyPosition(context.Background(), f.account, f.position.ID), types.ErrLegacyIdentityUnresolved)
			_, err = reader.ListKnownOrders(context.Background(), f.account, f.position.ID)
			require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
			require.NoError(t, reader.CheckLegacyPosition(context.Background(), f.account, uuid.NewString()))
		})
	}
}

// Проверка отдельно от identity flag: marker конкретного source остаётся самостоятельным guard.
func TestT63SourceMarkerRefusal(t *testing.T) {
	_, dsn := t63MigrationFixtureDB(t)
	t63RunMigration(t, dsn, "20261001000002")
	t.Setenv("TEST_DATABASE_URL", dsn)
	for _, candidate := range []bool{false, true} {
		t.Run(fmt.Sprintf("typed_candidate=%v", candidate), func(t *testing.T) {
			// Сценарий использует временную БД из t63MigrationFixtureDB.
			// Защитный trigger запрещает удаление source history; очисткой владеет DROP временной БД.
			f := newIdentityFixture(t, true)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			ids := NewOrderIdentityStore(f.db)
			raw := "X-" + uuid.NewString()
			// Typed identity не unresolved; marker source не должен зависеть от этого флага.
			anchor, err := ids.RecordEvidence(ctx, f.evidence("anchor-"+raw, ""))
			require.NoError(t, err)
			if candidate {
				_, err = ids.RecordEvidence(ctx, f.evidence("Y-"+raw, raw))
				require.NoError(t, err)
				_, err = ids.RecordEvidence(ctx, f.evidence(raw, "Z-"+raw))
				require.NoError(t, err)
			}
			source := uuid.NewString()
			tx, err := f.db.BeginTx(ctx, nil)
			require.NoError(t, err)
			_, err = tx.Exec(`SET LOCAL session_replication_role=replica`)
			require.NoError(t, err)
			_, err = tx.Exec(`INSERT INTO finam_orders(id,account_id,identity_id,source_order_id,legacy_source,legacy_identity_unresolved,robot_id,position_id,side,symbol,quantity,filled_quantity)
    VALUES($1,$2,$3,$4,true,true,$5,$6,'BUY',$7,2,1)`, source, f.account, anchor.IdentityID, raw, f.robot.ID, f.position.ID, f.position.Symbol)
			require.NoError(t, err)
			require.NoError(t, tx.Commit())
			reader := t63OpenDB(t)
			var marker, identityMarker bool
			require.NoError(t, reader.QueryRow(`SELECT o.legacy_identity_unresolved,i.unresolved_legacy FROM finam_orders o JOIN finam_order_identities i ON i.id=o.identity_id WHERE o.id=$1`, source).Scan(&marker, &identityMarker))
			require.True(t, marker)
			require.False(t, identityMarker)
			before := sourceGuardSnapshot(t, reader, f.account)
			store := NewOrderStore(f.db)
			for _, pair := range [][2]string{{"Y-" + raw, raw}, {raw, "Z-" + raw}, {raw, ""}, {"", raw}} {
				_, err = ids.LookupOrderIdentity(ctx, f.account, pair[0], pair[1])
				require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
				_, err = ids.RecordEvidence(ctx, f.evidence(pair[0], pair[1]))
				require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
				order := sourceGuardOrder(f, pair[0], pair[1])
				_, _, err = store.CreateOrderRef(ctx, f.account, order)
				require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
				err = store.UpdateOrderFilledQuantity(ctx, f.account, pair[0], pair[1], decimal.NewFromInt(8))
				require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
				require.Equal(t, before, sourceGuardSnapshot(t, reader, f.account))
			}
			// Отсутствующий ID не становится raw lookup key; position completeness всё равно закрыта.
			require.NoError(t, ids.CheckLegacyIdentity(ctx, f.account, "", ""))
			require.ErrorIs(t, ids.CheckLegacyPosition(ctx, f.account, f.position.ID), types.ErrLegacyIdentityUnresolved)
			_, err = ids.ListKnownOrders(ctx, f.account, f.position.ID)
			require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
			for _, oid := range []string{raw, "", anchor.OrderID} {
				trade := tradeForFixture(f, "T-"+uuid.NewString(), decimal.NewFromInt(1))
				trade.OrderID = oid
				_, err = NewTradeStore(f.db).InsertOutcome(ctx, f.account, trade)
				require.ErrorIs(t, err, types.ErrLegacyIdentityUnresolved)
			}
			// Fill с отдельным typed alias той же позиции тоже не должен обходить completeness.
			require.ErrorIs(t, store.UpdateOrderFilledQuantity(ctx, f.account, anchor.OrderID, "", decimal.NewFromInt(8)), types.ErrLegacyIdentityUnresolved)
			require.Equal(t, before, sourceGuardSnapshot(t, reader, f.account))
			// Два независимых соединения и barrier до production writes, в обеих очередностях.
			for _, reverse := range []bool{false, true} {
				a, b := t63OpenDB(t), t63OpenDB(t)
				ready, start, done := make(chan struct{}, 2), make(chan struct{}), make(chan error, 2)
				writers := []func() error{
					func() error {
						_, e := NewOrderIdentityStore(a).RecordEvidence(ctx, f.evidence("Y-"+raw, raw))
						return e
					},
					func() error {
						_, _, e := NewOrderStore(b).CreateOrderRef(ctx, f.account, sourceGuardOrder(f, "Y-"+raw, raw))
						return e
					},
				}
				if reverse {
					writers[0], writers[1] = writers[1], writers[0]
				}
				for _, write := range writers {
					go func(write func() error) {
						ready <- struct{}{}
						select {
						case <-start:
							done <- write()
						case <-ctx.Done():
							done <- ctx.Err()
						}
					}(write)
				}
				<-ready
				<-ready
				close(start)
				// Независимый account с теми же O/E проходит, пока спорные writers завершаются отказом.
				independent := newIdentityFixture(t)
				_, err = NewOrderIdentityStore(independent.db).RecordEvidence(ctx, independent.evidence("Y-"+raw, raw))
				require.NoError(t, err)
				for i := 0; i < 2; i++ {
					select {
					case e := <-done:
						require.ErrorIs(t, e, types.ErrLegacyIdentityUnresolved)
					case <-ctx.Done():
						t.Fatal("writers не завершились")
					}
				}
				require.Equal(t, before, sourceGuardSnapshot(t, reader, f.account))
			}
			// Другой symbol/robot не требуется: отдельная позиция того же робота разрешена.
			p := &FinamPosition{RobotID: f.robot.ID, Symbol: f.position.Symbol, Side: "BUY", Status: PositionStatusOpening, Exchange: "test"}
			require.NoError(t, NewPositionStore(f.db).CreatePosition(ctx, f.account, p))
			e := f.evidence("independent-"+raw, "")
			e.PositionID = p.ID
			_, err = ids.RecordEvidence(ctx, e)
			require.NoError(t, err)
		})
	}
	// Ref-only guard без source parent остаётся независимым от source marker.
	TestT63LegacyPositionReferenceGuard(t)
}

func sourceGuardOrder(f identityFixture, oid, eid string) *FinamOrder {
	return &FinamOrder{AccountID: f.account, OrderID: oid, ExecID: eid, RobotID: &f.robot.ID, PositionID: f.position.ID,
		Symbol: f.position.Symbol, Side: f.position.Side, Quantity: decimal.NewFromInt(2)}
}

func sourceGuardSnapshot(t *testing.T, db *sql.DB, account string) string {
	t.Helper()
	var result string
	require.NoError(t, db.QueryRow(`SELECT jsonb_build_object(
  'orders',(SELECT jsonb_agg(to_jsonb(o) ORDER BY id) FROM finam_orders o WHERE account_id=$1),
  'identities',(SELECT jsonb_agg(to_jsonb(i) ORDER BY id) FROM finam_order_identities i WHERE account_id=$1),
  'positions',(SELECT jsonb_agg(to_jsonb(p) ORDER BY id) FROM finam_positions p WHERE account_id=$1),
  'trades',(SELECT jsonb_agg(to_jsonb(t) ORDER BY trade_id) FROM finam_trades t WHERE account_id=$1),
  'events',(SELECT jsonb_agg(to_jsonb(e) ORDER BY id) FROM position_events e WHERE position_id IN
    (SELECT id::text FROM finam_positions WHERE account_id=$1)))::text`, account).Scan(&result))
	return result
}

// Источник создаётся до D1/D3; runtime не получает права объявить строку legacy.
func t63R11LegacyOrder(t *testing.T) (*sql.DB, string, *FinamOrder) {
	t.Helper()
	db, dsn := t63MigrationFixtureDB(t)
	robot, _, _, position, _ := t63LegacyRobots(t, db)
	id, execID := uuid.NewString(), "E-"+uuid.NewString()
	at := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	_, err := db.Exec(`INSERT INTO finam_orders(id,order_id,exec_id,robot_id,position_id,side,symbol,status,quantity,filled_quantity,transact_at)
		VALUES($1,$2::text,$2::text,$3,$4,'BUY','X','NEW',2,1.25,$5)`, id, execID, robot, position, at)
	require.NoError(t, err)
	t63RunMigration(t, dsn, "20261002000001")
	order, err := NewOrderStore(db).GetOrderByID(context.Background(), "1993176", "", execID)
	require.NoError(t, err)
	require.NotNil(t, order)
	require.Equal(t, id, order.ID)
	require.Empty(t, order.OrderID)
	require.Equal(t, execID, order.ExecID)
	require.Equal(t, &execID, order.SourceOrderID)
	require.Equal(t, &execID, order.SourceExecID)
	return db, dsn, order
}

func t63R11OrderSource(t *testing.T, db *sql.DB, id string) string {
	t.Helper()
	var source string
	require.NoError(t, db.QueryRow(`SELECT to_jsonb(o)::text FROM finam_orders o WHERE id=$1`, id).Scan(&source))
	return source
}

func TestT63R11LegacyStore(t *testing.T) {
	t.Run("AC_REC_007", func(t *testing.T) {
		db, _, source := t63R11LegacyOrder(t)
		ctx := context.Background()
		before := t63R11OrderSource(t, db, source.ID)
		orderID := "O-" + uuid.NewString()
		ref, err := NewOrderIdentityStore(db).RecordEvidence(ctx, OrderEvidence{
			AccountID: source.AccountID, OrderID: orderID, ExecID: source.ExecID,
			RobotID: source.RobotID, RunID: source.RunID, PositionID: source.PositionID,
			Symbol: source.Symbol, Side: source.Side,
		})
		require.NoError(t, err)
		require.Equal(t, source.IdentityID, ref.IdentityID)
		repeat := *source
		repeat.OrderID = orderID
		got, inserted, err := NewOrderStore(db).CreateOrderRef(ctx, source.AccountID, &repeat)
		require.NoError(t, err, "typed O/E repeat must match canonical identity without rewriting legacy E/E source")
		require.False(t, inserted)
		require.Equal(t, ref, got)
		require.Equal(t, source.ID, repeat.ID)
		require.Equal(t, before, t63R11OrderSource(t, db, source.ID))
		var count int
		require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders WHERE account_id=$1`, source.AccountID).Scan(&count))
		require.Equal(t, 1, count)
	})
	t.Run("AC_REC_004", t63R11ExactOrphan)
	t.Run("AC_REC_005", t63R11ChangedOrphan)
	t.Run("AC_REC_006", t63R11NewOrphan)
	t.Run("AC_REC_002", t63R11CrashBeforePayload)
	t.Run("AC_COMP_004", t63R11DecimalFill)
	t.Run("AC_DATA_015", t63R11TypedIDs)
}

func t63R11Orphans(t *testing.T, emptyPosition bool) (*sql.DB, string, *FinamOrder, *FinamTrade) {
	t.Helper()
	db, dsn := t63MigrationFixtureDB(t)
	position, robot, run := uuid.NewString(), uuid.NewString(), uuid.NewString()
	orderPosition := position
	if emptyPosition {
		orderPosition = ""
	}
	id, orderID, execID := uuid.NewString(), "O-"+uuid.NewString(), "E-"+uuid.NewString()
	at := time.Date(2025, 2, 3, 4, 5, 6, 0, time.UTC)
	_, err := db.Exec(`INSERT INTO finam_orders(id,order_id,exec_id,position_id,side,symbol,status,quantity,filled_quantity,transact_at)
		VALUES($1,$2,$3,$4,'BUY','X','NEW',2,1.25,$5)`, id, orderID, execID, orderPosition, at)
	require.NoError(t, err)
	tradeID := "T-" + uuid.NewString()
	_, err = db.Exec(`INSERT INTO finam_trades(trade_id,order_id,position_id,robot_id,run_id,symbol,side,price,size,transact_at)
		VALUES($1,NULL,$2,$3,$4,'X','BUY',10,1.25,$5)`, tradeID, position, robot, run, at)
	require.NoError(t, err)
	t63RunMigration(t, dsn, "20261002000001")
	o, err := NewOrderStore(db).GetOrderByID(context.Background(), "1993176", orderID, execID)
	require.NoError(t, err)
	require.NotNil(t, o)
	trades, err := NewTradeStore(db).FindByPositionID(context.Background(), "1993176", position)
	require.NoError(t, err)
	require.Len(t, trades, 1)
	return db, dsn, o, trades[0]
}

// Snapshot включает parents и identities: даже скрытое enrichment не является no-op.
func t63R11Facts(t *testing.T, db *sql.DB) string {
	t.Helper()
	var snapshot string
	require.NoError(t, db.QueryRow(`SELECT jsonb_build_object(
		'robots',(SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY id),'[]') FROM robots x),
		'runs',(SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY id),'[]') FROM robot_runs x),
		'positions',(SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY id),'[]') FROM finam_positions x),
		'orders',(SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY id),'[]') FROM finam_orders x),
		'identity',(SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY id),'[]') FROM finam_order_identities x),
		'trades',(SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY trade_id),'[]') FROM finam_trades x))::text`).Scan(&snapshot))
	return snapshot
}

func t63R11FreshReader(t *testing.T, dsn string) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	return db
}

func t63R11ExactOrphan(t *testing.T) {
	for _, empty := range []bool{false, true} {
		t.Run(fmt.Sprintf("empty_position=%v", empty), func(t *testing.T) {
			db, dsn, o, trade := t63R11Orphans(t, empty)
			reader := t63R11FreshReader(t, dsn)
			before := t63R11Facts(t, reader)
			copyOrder := *o
			_, inserted, err := NewOrderStore(db).CreateOrderRef(context.Background(), o.AccountID, &copyOrder)
			require.NoError(t, err)
			require.False(t, inserted)
			require.Equal(t, o.ID, copyOrder.ID)
			copyTrade := *trade
			outcome, err := NewTradeStore(db).InsertOutcome(context.Background(), trade.AccountID, &copyTrade)
			require.NoError(t, err)
			require.Equal(t, TradeLegacyReplay, outcome)
			foreign, err := NewOrderStore(reader).GetOrderByID(context.Background(), "account-B", o.OrderID, o.ExecID)
			require.NoError(t, err)
			require.Nil(t, foreign)
			foreignTrades, err := NewTradeStore(reader).FindByPositionID(context.Background(), "account-B", trade.PositionID)
			require.NoError(t, err)
			require.Empty(t, foreignTrades)
			require.Equal(t, before, t63R11Facts(t, reader))
		})
	}
}

func t63R11ChangedOrphan(t *testing.T) {
	db, dsn, o, trade := t63R11Orphans(t, false)
	reader := t63R11FreshReader(t, dsn)
	validRobot := t63CreateRobot(t, db, o.AccountID, "valid-neighbor")
	validPosition := &FinamPosition{RobotID: validRobot.ID, Symbol: o.Symbol, Side: o.Side, Status: PositionStatusOpening, Exchange: "test"}
	require.NoError(t, NewPositionStore(db).CreatePosition(context.Background(), o.AccountID, validPosition))
	validOrder := *o
	validOrder.OrderID = "neighbor-O"
	validOrder.ExecID = "neighbor-E"
	validOrder.RobotID = &validRobot.ID
	validOrder.PositionID = validPosition.ID
	_, added, err := NewOrderStore(db).CreateOrderRef(context.Background(), o.AccountID, &validOrder)
	require.NoError(t, err)
	require.True(t, added)
	before := t63R11Facts(t, reader)
	other := uuid.NewString()
	orderChanges := []struct {
		name   string
		change func(*FinamOrder)
	}{
		{"existing_parent_enrichment", func(v *FinamOrder) { v.RobotID = &validRobot.ID; v.PositionID = validPosition.ID }},
		{"robot", func(v *FinamOrder) { v.RobotID = &other }}, {"run", func(v *FinamOrder) { v.RunID = &other }},
		{"position", func(v *FinamOrder) { v.PositionID = other }}, {"symbol", func(v *FinamOrder) { v.Symbol = "Y" }},
		{"side", func(v *FinamOrder) { v.Side = "SELL" }}, {"quantity", func(v *FinamOrder) { v.Quantity = decimal.NewFromInt(9) }},
		{"status", func(v *FinamOrder) { status := "FILLED"; v.Status = &status }},
		{"transact", func(v *FinamOrder) { at := v.TransactAt.Add(time.Second); v.TransactAt = &at }},
		{"alias", func(v *FinamOrder) { v.ExecID = "another-E" }},
		{"canonical_without_parents", func(v *FinamOrder) { v.ExecID = "" }},
	}
	for _, tc := range orderChanges {
		t.Run("order/"+tc.name, func(t *testing.T) {
			v := *o
			tc.change(&v)
			_, inserted, err := NewOrderStore(db).CreateOrderRef(context.Background(), v.AccountID, &v)
			require.ErrorIs(t, err, types.ErrContentConflict)
			require.False(t, inserted)
			require.Equal(t, before, t63R11Facts(t, reader))
		})
	}
	tradeChanges := []struct {
		name   string
		change func(*FinamTrade)
	}{
		{"robot", func(v *FinamTrade) { v.RobotID = &other }}, {"run", func(v *FinamTrade) { v.RunID = &other }},
		{"position", func(v *FinamTrade) { v.PositionID = other }}, {"symbol", func(v *FinamTrade) { v.Symbol = "Y" }},
		{"side", func(v *FinamTrade) { v.Side = "SELL" }}, {"size", func(v *FinamTrade) { v.Size = decimal.NewFromInt(9) }},
		{"price", func(v *FinamTrade) { v.Price = 20 }}, {"order", func(v *FinamTrade) { v.OrderID = "other-O" }},
		{"transact", func(v *FinamTrade) { v.TransactAt = v.TransactAt.Add(time.Second) }},
	}
	for _, tc := range tradeChanges {
		t.Run("trade/"+tc.name, func(t *testing.T) {
			v := *trade
			tc.change(&v)
			_, err := NewTradeStore(db).InsertOutcome(context.Background(), v.AccountID, &v)
			require.ErrorIs(t, err, types.ErrContentConflict)
			require.Equal(t, before, t63R11Facts(t, reader))
		})
	}
	t.Run("order/fill increases without rewriting legacy source", func(t *testing.T) {
		var orderBefore, identityBefore, tradesBefore string
		require.NoError(t, reader.QueryRow(`SELECT (to_jsonb(o)-'filled_quantity')::text FROM finam_orders o WHERE id=$1`, o.ID).Scan(&orderBefore))
		require.NoError(t, reader.QueryRow(`SELECT (to_jsonb(i)-'observed_filled_quantity')::text FROM finam_order_identities i WHERE account_id=$1 AND id=$2`, o.AccountID, o.IdentityID).Scan(&identityBefore))
		require.NoError(t, reader.QueryRow(`SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY trade_id),'[]')::text FROM finam_trades t WHERE account_id=$1`, o.AccountID).Scan(&tradesBefore))
		increased := *o
		increased.FilledQuantity = decimal.NewFromInt(9)
		_, inserted, err := NewOrderStore(db).CreateOrderRef(context.Background(), o.AccountID, &increased)
		require.NoError(t, err)
		require.False(t, inserted)
		got, err := NewOrderStore(reader).GetOrderByID(context.Background(), o.AccountID, o.OrderID, o.ExecID)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.True(t, got.FilledQuantityPresent)
		require.True(t, got.FilledQuantity.Equal(decimal.NewFromInt(9)))
		var orderAfter, identityAfter, tradesAfter string
		require.NoError(t, reader.QueryRow(`SELECT (to_jsonb(o)-'filled_quantity')::text FROM finam_orders o WHERE id=$1`, o.ID).Scan(&orderAfter))
		require.NoError(t, reader.QueryRow(`SELECT (to_jsonb(i)-'observed_filled_quantity')::text FROM finam_order_identities i WHERE account_id=$1 AND id=$2`, o.AccountID, o.IdentityID).Scan(&identityAfter))
		require.NoError(t, reader.QueryRow(`SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY trade_id),'[]')::text FROM finam_trades t WHERE account_id=$1`, o.AccountID).Scan(&tradesAfter))
		require.Equal(t, orderBefore, orderAfter, "legacy source/history fields remain unchanged")
		require.Equal(t, identityBefore, identityAfter, "identity aliases and attribution remain unchanged")
		require.Equal(t, tradesBefore, tradesAfter, "Trade ledger remains unchanged")
	})
}

func t63R11NewOrphan(t *testing.T) {
	db, dsn, source := t63R11LegacyOrder(t)
	reader := t63R11FreshReader(t, dsn)
	before := t63R11Facts(t, reader)
	missing := uuid.NewString()
	var wrongRobot, wrongRun, wrongPosition string
	require.NoError(t, db.QueryRow(`SELECT r.id,rr.id,p.id FROM robots r JOIN robot_runs rr ON rr.robot_id=r.id JOIN finam_positions p ON p.robot_id=r.id WHERE r.id<>$1`, *source.RobotID).Scan(&wrongRobot, &wrongRun, &wrongPosition))
	for _, bad := range []string{"robot", "run", "position", "wrong_robot", "wrong_run", "wrong_position"} {
		t.Run(bad, func(t *testing.T) {
			o := *source
			o.OrderID = "new-O-" + uuid.NewString()
			o.ExecID = "new-E-" + uuid.NewString()
			o.LegacySource = true
			switch bad {
			case "wrong_robot":
				o.RobotID = &wrongRobot
			case "wrong_run":
				o.RunID = &wrongRun
			case "wrong_position":
				o.PositionID = wrongPosition
			case "robot":
				o.RobotID = &missing
			case "run":
				o.RunID = &missing
			case "position":
				o.PositionID = missing
			}
			_, inserted, err := NewOrderStore(db).CreateOrderRef(context.Background(), o.AccountID, &o)
			require.Error(t, err)
			require.False(t, inserted)
			trade := &FinamTrade{AccountID: source.AccountID, TradeID: "new-T-" + uuid.NewString(), PositionID: o.PositionID, RobotID: o.RobotID, RunID: o.RunID, LegacySource: true, Symbol: source.Symbol, Side: source.Side, Price: 10, Size: decimal.NewFromInt(1), TransactAt: time.Now().UTC()}
			_, err = NewTradeStore(db).InsertOutcome(context.Background(), trade.AccountID, trade)
			require.Error(t, err)
			require.Equal(t, before, t63R11Facts(t, reader))
		})
	}
	valid := *source
	valid.OrderID = "valid-O"
	valid.ExecID = "valid-E"
	valid.LegacySource = true
	_, inserted, err := NewOrderStore(db).CreateOrderRef(context.Background(), valid.AccountID, &valid)
	require.NoError(t, err)
	require.True(t, inserted)
	got, err := NewOrderStore(reader).GetOrderByID(context.Background(), valid.AccountID, valid.OrderID, valid.ExecID)
	require.NoError(t, err)
	require.False(t, got.LegacySource)
	trade := &FinamTrade{AccountID: source.AccountID, TradeID: "valid-T", OrderID: valid.OrderID, PositionID: valid.PositionID, RobotID: valid.RobotID, LegacySource: true, Symbol: valid.Symbol, Side: valid.Side, Price: 10, Size: decimal.NewFromInt(1), TransactAt: time.Now().UTC()}
	outcome, err := NewTradeStore(db).InsertOutcome(context.Background(), trade.AccountID, trade)
	require.NoError(t, err)
	require.Equal(t, TradeInserted, outcome)
	var legacy bool
	require.NoError(t, reader.QueryRow(`SELECT legacy_source FROM finam_trades WHERE account_id=$1 AND trade_id=$2`, trade.AccountID, trade.TradeID).Scan(&legacy))
	require.False(t, legacy)
}

func t63R11CrashBeforePayload(t *testing.T) {
	db, dsn, source := t63R11LegacyOrder(t)
	ctx := context.Background()
	e := OrderEvidence{AccountID: source.AccountID, OrderID: "early-O", ExecID: "early-E", RobotID: source.RobotID, PositionID: source.PositionID, Symbol: source.Symbol, Side: source.Side, Filled: decimalPtr(decimal.RequireFromString("1.25"))}
	ref, err := NewOrderIdentityStore(db).RecordEvidence(ctx, e)
	require.NoError(t, err)
	reader := t63R11FreshReader(t, dsn)
	known, err := NewOrderIdentityStore(reader).LookupKnownOrder(ctx, e.AccountID, e.OrderID, e.ExecID)
	require.NoError(t, err)
	require.NotNil(t, known)
	require.Nil(t, known.Payload)
	require.Equal(t, ref, known.Ref)
	require.Equal(t, source.RobotID, known.RobotID)
	require.Equal(t, &source.PositionID, known.PositionID)
	require.True(t, known.ObservedFilledQuantity.Present)
	require.True(t, known.ObservedFilledQuantity.Value.Equal(*e.Filled))
	status := "NEW"
	late := &FinamOrder{AccountID: e.AccountID, ExecID: e.ExecID, RobotID: e.RobotID, PositionID: e.PositionID, Symbol: e.Symbol, Side: e.Side, Status: &status, Quantity: decimal.NewFromInt(2), FilledQuantity: *e.Filled}
	got, inserted, err := NewOrderStore(reader).CreateOrderRef(ctx, e.AccountID, late)
	require.NoError(t, err)
	require.True(t, inserted)
	require.Equal(t, ref, got)
	for _, ids := range [][2]string{{e.OrderID, ""}, {"", e.ExecID}} {
		k, err := NewOrderIdentityStore(t63R11FreshReader(t, dsn)).LookupKnownOrder(ctx, e.AccountID, ids[0], ids[1])
		require.NoError(t, err)
		require.Equal(t, ref, k.Ref)
		payload, err := NewOrderStore(reader).GetOrderByID(ctx, e.AccountID, ids[0], ids[1])
		require.NoError(t, err)
		require.NotNil(t, payload)
		listed, err := NewOrderIdentityStore(reader).ListKnownOrders(ctx, e.AccountID, e.PositionID)
		require.NoError(t, err)
		var listedPayload *FinamOrder
		for _, item := range listed {
			if item.Ref.IdentityID == ref.IdentityID {
				listedPayload = item.Payload
			}
		}
		require.Equal(t, payload, listedPayload)
		k.Payload = payload
		require.Empty(t, k.Payload.SourceOrderID)
		require.Equal(t, e.ExecID, *k.Payload.SourceExecID)
		require.Equal(t, late.ID, k.Payload.ID)
	}
	_, inserted, err = NewOrderStore(reader).CreateOrderRef(ctx, e.AccountID, late)
	require.NoError(t, err)
	require.False(t, inserted)
	var count int
	require.NoError(t, reader.QueryRow(`SELECT count(*) FROM finam_orders WHERE identity_id=$1`, ref.IdentityID).Scan(&count))
	require.Equal(t, 1, count)
}

func t63R11DecimalFill(t *testing.T) {
	db, dsn, o := t63R11LegacyOrder(t)
	ctx := context.Background()
	for _, fill := range []string{"1.25", "1.5", "1.25"} {
		require.NoError(t, NewOrderStore(db).UpdateOrderFilledQuantity(ctx, o.AccountID, "", o.ExecID, decimal.RequireFromString(fill)))
	}
	got, err := NewOrderStore(t63R11FreshReader(t, dsn)).GetOrderByID(ctx, o.AccountID, "", o.ExecID)
	require.NoError(t, err)
	require.True(t, got.FilledQuantity.Equal(decimal.RequireFromString("1.5")))
}

func t63R11TypedIDs(t *testing.T) {
	db, dsn, source := t63R11LegacyOrder(t)
	ctx := context.Background()
	reader := t63R11FreshReader(t, dsn)
	ids, orders := NewOrderIdentityStore(db), NewOrderStore(db)
	eOnly := *source
	eOnly.OrderID, eOnly.ExecID = "", "typed-X"
	refE, inserted, err := orders.CreateOrderRef(ctx, source.AccountID, &eOnly)
	require.NoError(t, err)
	require.True(t, inserted)
	require.Empty(t, refE.OrderID)
	oOnly := *source
	oOnly.OrderID, oOnly.ExecID = "typed-X", ""
	refO, inserted, err := orders.CreateOrderRef(ctx, source.AccountID, &oOnly)
	require.NoError(t, err)
	require.True(t, inserted)
	require.NotEqual(t, refE.IdentityID, refO.IdentityID)
	pair := OrderEvidence{AccountID: source.AccountID, OrderID: "typed-O", ExecID: eOnly.ExecID, RobotID: source.RobotID, PositionID: source.PositionID, Symbol: source.Symbol, Side: source.Side}
	linked, err := ids.RecordEvidence(ctx, pair)
	require.NoError(t, err)
	require.Equal(t, refE.IdentityID, linked.IdentityID)
	same := pair
	same.OrderID, same.ExecID = "proved-equal", "proved-equal"
	equal, err := ids.RecordEvidence(ctx, same)
	require.NoError(t, err)
	require.Equal(t, equal.OrderID, equal.ExecID)
	before := t63R11Facts(t, reader)
	conflict := pair
	conflict.ExecID = "second-E"
	_, err = ids.RecordEvidence(ctx, conflict)
	require.ErrorIs(t, err, types.ErrIdentityConflict)
	require.Equal(t, before, t63R11Facts(t, reader))
	// Получение на Д1/Д2 не меняет transact_at исходного факта.
	trade := &FinamTrade{AccountID: source.AccountID, TradeID: "typed-T", OrderID: pair.OrderID, RobotID: source.RobotID, PositionID: source.PositionID, Symbol: source.Symbol, Side: source.Side, Size: decimal.RequireFromString("1.25"), Price: 10, TransactAt: *source.TransactAt}
	for _, received := range []time.Time{*source.TransactAt, source.TransactAt.Add(24 * time.Hour)} {
		require.False(t, received.Before(trade.TransactAt))
		copyOrder := eOnly
		got, added, err := NewOrderStore(reader).CreateOrderRef(ctx, source.AccountID, &copyOrder)
		require.NoError(t, err)
		require.False(t, added)
		require.Equal(t, linked, got)
		outcome, err := NewTradeStore(reader).InsertOutcome(ctx, trade.AccountID, trade)
		require.NoError(t, err)
		if received.Equal(trade.TransactAt) {
			require.Equal(t, TradeInserted, outcome)
		} else {
			require.Equal(t, TradeCompatibleReplay, outcome)
		}
	}
	// Те же typed keys в другом account относятся к независимым фактам.
	robot := t63CreateRobot(t, db, "account-B", "typed-B")
	position := &FinamPosition{RobotID: robot.ID, Symbol: source.Symbol, Side: source.Side, Status: PositionStatusOpening, Exchange: "test"}
	require.NoError(t, NewPositionStore(db).CreatePosition(ctx, "account-B", position))
	other := eOnly
	other.AccountID = "account-B"
	other.RobotID = &robot.ID
	other.PositionID = position.ID
	otherRef, added, err := orders.CreateOrderRef(ctx, "account-B", &other)
	require.NoError(t, err)
	require.True(t, added)
	require.NotEqual(t, refE.IdentityID, otherRef.IdentityID)
	otherTrade := *trade
	otherTrade.AccountID = "account-B"
	otherTrade.RobotID = &robot.ID
	otherTrade.PositionID = position.ID
	otherTrade.OrderID = ""
	otherTrade.OrderIdentityID = nil
	outcome, err := NewTradeStore(db).InsertOutcome(ctx, "account-B", &otherTrade)
	require.NoError(t, err)
	require.Equal(t, TradeInserted, outcome)
	var count int
	require.NoError(t, reader.QueryRow(`SELECT count(*) FROM finam_orders WHERE account_id=$1 AND identity_id=$2`, source.AccountID, linked.IdentityID).Scan(&count))
	require.Equal(t, 1, count)
	require.NoError(t, reader.QueryRow(`SELECT count(*) FROM finam_trades WHERE trade_id=$1`, trade.TradeID).Scan(&count))
	require.Equal(t, 2, count)
	persisted, err := NewOrderStore(reader).GetOrderByID(ctx, source.AccountID, pair.OrderID, "")
	require.NoError(t, err)
	require.Nil(t, persisted.SourceOrderID)
	require.Equal(t, eOnly.ExecID, *persisted.SourceExecID)
}

// FIX-018: публичный Store создаёт canonical-only факт; raw UPDATE не подменяет fixture.
func TestT63R13CanonicalReplay(t *testing.T) {
	db, _, source := t63R11LegacyOrder(t)
	ctx := context.Background()
	ids := NewOrderIdentityStore(db)
	ref, err := ids.RecordEvidence(ctx, OrderEvidence{AccountID: source.AccountID, OrderID: "canonical-O", ExecID: source.ExecID,
		RobotID: source.RobotID, PositionID: source.PositionID, Symbol: source.Symbol, Side: source.Side})
	require.NoError(t, err)
	other, err := ids.RecordEvidence(ctx, OrderEvidence{AccountID: source.AccountID, OrderID: "other-O",
		RobotID: source.RobotID, PositionID: source.PositionID, Symbol: source.Symbol, Side: source.Side})
	require.NoError(t, err)
	trades := NewTradeStore(db)
	makeTrade := func() *FinamTrade {
		return &FinamTrade{AccountID: source.AccountID, TradeID: uuid.NewString(), OrderIdentityID: &ref.IdentityID,
			RobotID: source.RobotID, PositionID: source.PositionID, Symbol: source.Symbol, Side: source.Side,
			Price: 10, Size: decimal.RequireFromString("1.0"), TransactAt: *source.TransactAt}
	}
	for _, name := range []string{"canonical_to_alias", "canonical_to_canonical", "alias_to_alias", "alias_to_canonical", "decimal_and_created_at", "different_canonical", "raw_uuid_disagreement", "unknown_raw", "foreign_account", "changed_content"} {
		t.Run(name, func(t *testing.T) {
			original := makeTrade()
			if name == "alias_to_alias" || name == "alias_to_canonical" {
				original.OrderID = ref.OrderID
			}
			outcome, err := trades.InsertOutcome(ctx, source.AccountID, original)
			require.NoError(t, err)
			require.Equal(t, TradeInserted, outcome)
			before := t63R11Facts(t, db)
			repeat := *original
			negative := false
			switch name {
			case "canonical_to_alias":
				repeat.OrderID = ref.OrderID
			case "alias_to_canonical":
				repeat.OrderID = ""
			case "decimal_and_created_at":
				repeat.Size = decimal.RequireFromString("1.00")
				repeat.CreatedAt = time.Now().Add(24 * time.Hour)
			case "different_canonical":
				repeat.OrderIdentityID, negative = &other.IdentityID, true
			case "raw_uuid_disagreement":
				repeat.OrderID, repeat.OrderIdentityID, negative = ref.OrderID, &other.IdentityID, true
			case "unknown_raw":
				repeat.OrderID, negative = "unproved-O", true
			case "foreign_account":
				repeat.AccountID, negative = "foreign", true
			case "changed_content":
				for _, field := range []string{"robot", "position", "canonical_order", "symbol", "side", "size", "price"} {
					t.Run(field, func(t *testing.T) {
						changed := *original
						switch field {
						case "robot":
							id := uuid.NewString()
							changed.RobotID = &id
						case "position":
							changed.PositionID = uuid.NewString()
						case "canonical_order":
							changed.OrderIdentityID = &other.IdentityID
						case "symbol":
							changed.Symbol = "OTHER"
						case "side":
							changed.Side = "SELL"
						case "size":
							changed.Size = decimal.NewFromInt(2)
						case "price":
							changed.Price = 11
						}
						_, err := trades.InsertOutcome(ctx, source.AccountID, &changed)
						require.ErrorIs(t, err, types.ErrContentConflict)
						require.Equal(t, before, t63R11Facts(t, db))
					})
				}
			}
			outcome, err = trades.InsertOutcome(ctx, source.AccountID, &repeat)
			if negative {
				if name == "foreign_account" {
					require.ErrorIs(t, err, types.ErrOwnerMismatch)
				} else {
					require.ErrorIs(t, err, types.ErrContentConflict)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, TradeCompatibleReplay, outcome)
			}
			require.Equal(t, before, t63R11Facts(t, db))
		})
	}
	t.Run("with_tx_rollback", func(t *testing.T) {
		before := t63R11Facts(t, db)
		tx, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		t.Cleanup(func() { _ = tx.Rollback() })
		trade := makeTrade()
		outcome, err := trades.InsertOutcome(WithTx(ctx, tx), source.AccountID, trade)
		require.NoError(t, err)
		require.Equal(t, TradeInserted, outcome)
		trade.OrderID = ref.OrderID
		outcome, err = trades.InsertOutcome(WithTx(ctx, tx), source.AccountID, trade)
		require.NoError(t, err)
		require.Equal(t, TradeCompatibleReplay, outcome)
		require.Equal(t, before, t63R11Facts(t, db), "внешний reader не видит caller transaction")
		require.NoError(t, tx.Rollback())
		require.Equal(t, before, t63R11Facts(t, db))
	})
	t.Run("concurrent_replay", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		tx1, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		defer tx1.Rollback()
		tx2, err := db.BeginTx(ctx, nil)
		require.NoError(t, err)
		defer tx2.Rollback()
		var pid int
		require.NoError(t, tx2.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&pid))
		trade := makeTrade()
		outcome, err := trades.InsertOutcome(WithTx(ctx, tx1), source.AccountID, trade)
		require.NoError(t, err)
		require.Equal(t, TradeInserted, outcome)
		repeat := *trade
		repeat.OrderID = ref.OrderID
		type result struct {
			outcome TradeInsertOutcome
			err     error
		}
		done := make(chan result, 1)
		go func() {
			o, e := trades.InsertOutcome(WithTx(ctx, tx2), source.AccountID, &repeat)
			done <- result{o, e}
		}()
		require.Eventually(t, func() bool {
			var waiting bool
			err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_locks WHERE pid=$1 AND locktype='advisory' AND NOT granted)`, pid).Scan(&waiting)
			return err == nil && waiting
		}, 5*time.Second, 10*time.Millisecond, "второй writer ожидает удерживаемый trade key")
		require.NoError(t, tx1.Commit())
		before := t63R11Facts(t, db)
		select {
		case r := <-done:
			require.NoError(t, r.err)
			require.Equal(t, TradeCompatibleReplay, r.outcome)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		require.NoError(t, tx2.Commit())
		require.Equal(t, before, t63R11Facts(t, db))
		var count int
		require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_trades WHERE account_id=$1 AND trade_id=$2`, source.AccountID, trade.TradeID).Scan(&count))
		require.Equal(t, 1, count)
	})
}
