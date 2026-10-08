package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func t58QuantityOrder(f identityFixture, fill decimal.Decimal, present bool) *FinamOrder {
	return &FinamOrder{
		AccountID: f.account, OrderID: "t58-O-" + uuid.NewString(), ExecID: "t58-E-" + uuid.NewString(),
		RobotID: &f.robot.ID, PositionID: f.position.ID, Symbol: f.position.Symbol, Side: "BUY",
		Quantity: decimal.NewFromInt(10), FilledQuantity: fill, FilledQuantityPresent: present,
	}
}

func TestT58StoreOptionalObservationAndMax(t *testing.T) {
	ctx := context.Background()
	f := newIdentityFixture(t)
	orders := NewOrderStore(f.db)
	identities := NewOrderIdentityStore(f.db)

	// Новый payload без quantity содержит storage default 0, но это не broker evidence.
	absent := t58QuantityOrder(f, decimal.Zero, false)
	ref, inserted, err := orders.CreateOrderRef(ctx, f.account, absent)
	require.NoError(t, err)
	require.True(t, inserted)
	checkAbsent := func() {
		t.Helper()
		var observed sql.NullString
		require.NoError(t, f.db.QueryRow(`SELECT observed_filled_quantity::text FROM finam_order_identities WHERE account_id=$1 AND id=$2`, f.account, ref.IdentityID).Scan(&observed))
		require.False(t, observed.Valid)
		known, err := identities.LookupKnownOrder(ctx, f.account, absent.OrderID, absent.ExecID)
		require.NoError(t, err)
		require.False(t, known.ObservedFilledQuantity.Present)
		got, err := orders.GetOrderByID(ctx, f.account, absent.OrderID, absent.ExecID)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.False(t, got.FilledQuantityPresent)
		require.True(t, got.FilledQuantity.IsZero())
		listed, err := identities.ListKnownOrders(ctx, f.account, f.position.ID)
		require.NoError(t, err)
		var matched *KnownOrder
		for i := range listed {
			if listed[i].Ref.IdentityID == ref.IdentityID {
				matched = &listed[i]
			}
		}
		require.NotNil(t, matched)
		require.False(t, matched.ObservedFilledQuantity.Present)
		require.NotNil(t, matched.Payload)
		require.False(t, matched.Payload.FilledQuantityPresent)
		direct, err := orders.GetOrdersByPositionID(ctx, f.account, f.position.ID)
		require.NoError(t, err)
		var directMatch *FinamOrder
		for _, candidate := range direct {
			if candidate.IdentityID == ref.IdentityID {
				directMatch = candidate
			}
		}
		require.NotNil(t, directMatch)
		require.False(t, directMatch.FilledQuantityPresent)
	}
	checkAbsent()

	// Replaying a zero-valued default does not manufacture an observation.
	_, inserted, err = orders.CreateOrderRef(ctx, f.account, &FinamOrder{
		AccountID: f.account, OrderID: absent.OrderID, ExecID: absent.ExecID,
		RobotID: absent.RobotID, PositionID: absent.PositionID, Symbol: absent.Symbol, Side: absent.Side,
		Quantity: absent.Quantity, FilledQuantity: decimal.Zero,
	})
	require.NoError(t, err)
	require.False(t, inserted)
	checkAbsent()

	// Explicit zero remains an observation even though its numeric payload is zero.
	explicitZero := t58QuantityOrder(f, decimal.Zero, true)
	zeroRef, inserted, err := orders.CreateOrderRef(ctx, f.account, explicitZero)
	require.NoError(t, err)
	require.True(t, inserted)
	zeroKnown, err := identities.LookupKnownOrder(ctx, f.account, explicitZero.OrderID, explicitZero.ExecID)
	require.NoError(t, err)
	require.True(t, zeroKnown.ObservedFilledQuantity.Present)
	require.True(t, zeroKnown.ObservedFilledQuantity.Value.IsZero())
	zeroPayload, err := orders.GetOrderByID(ctx, f.account, explicitZero.OrderID, explicitZero.ExecID)
	require.NoError(t, err)
	require.Equal(t, zeroRef.IdentityID, zeroPayload.IdentityID)
	require.True(t, zeroPayload.FilledQuantityPresent)

	// Early evidence survives lower materialization and every writer keeps the max in both rows.
	early := f.evidence("t58-early-O-"+uuid.NewString(), "t58-early-E-"+uuid.NewString())
	four := decimal.RequireFromString("4.25")
	early.Filled = &four
	earlyRef, err := identities.RecordEvidence(ctx, early)
	require.NoError(t, err)
	late := &FinamOrder{AccountID: f.account, OrderID: early.OrderID, ExecID: early.ExecID,
		RobotID: early.RobotID, PositionID: early.PositionID, Symbol: early.Symbol, Side: early.Side,
		Quantity: decimal.NewFromInt(10), FilledQuantity: decimal.NewFromInt(2)}
	gotRef, inserted, err := orders.CreateOrderRef(ctx, f.account, late)
	require.NoError(t, err)
	require.True(t, inserted)
	require.Equal(t, earlyRef.IdentityID, gotRef.IdentityID)
	require.True(t, late.FilledQuantity.Equal(four))
	require.True(t, late.FilledQuantityPresent)
	assertT58FillRows(t, f.db, f.account, earlyRef.IdentityID, four)

	repeated := *late
	repeated.FilledQuantity = decimal.RequireFromString("4.5")
	_, inserted, err = orders.CreateOrderRef(ctx, f.account, &repeated)
	require.NoError(t, err)
	require.False(t, inserted)
	assertT58FillRows(t, f.db, f.account, earlyRef.IdentityID, decimal.RequireFromString("4.5"))

	stale := decimal.RequireFromString("3.5")
	staleEvidence := early
	staleEvidence.Filled = &stale
	_, err = identities.RecordEvidence(ctx, staleEvidence)
	require.NoError(t, err)
	zero := decimal.Zero
	zeroEvidence := early
	zeroEvidence.Filled = &zero
	_, err = identities.RecordEvidence(ctx, zeroEvidence)
	require.NoError(t, err)
	_, inserted, err = orders.CreateOrderRef(ctx, f.account, &FinamOrder{
		AccountID: f.account, OrderID: early.OrderID, ExecID: early.ExecID,
		RobotID: early.RobotID, PositionID: early.PositionID, Symbol: early.Symbol, Side: early.Side,
		Quantity: late.Quantity,
	})
	require.NoError(t, err)
	require.False(t, inserted)
	require.NoError(t, orders.UpdateOrderFilledQuantity(ctx, f.account, early.OrderID, "", decimal.RequireFromString("3.75")))
	assertT58FillRows(t, f.db, f.account, earlyRef.IdentityID, decimal.RequireFromString("4.5"))

	larger := decimal.RequireFromString("4.75")
	largerEvidence := early
	largerEvidence.Filled = &larger
	_, err = identities.RecordEvidence(ctx, largerEvidence)
	require.NoError(t, err)
	assertT58FillRows(t, f.db, f.account, earlyRef.IdentityID, larger)
	readDB := t63OpenDB(t)
	readOrder, err := NewOrderStore(readDB).GetOrderByID(ctx, f.account, early.OrderID, early.ExecID)
	require.NoError(t, err)
	require.True(t, readOrder.FilledQuantityPresent)
	require.True(t, readOrder.FilledQuantity.Equal(larger))
}

func TestT58StoreEvidenceAndPayloadUpdateAreAtomic(t *testing.T) {
	ctx := context.Background()
	f := newIdentityFixture(t)
	order := t58QuantityOrder(f, decimal.RequireFromString("1.25"), true)
	ref, inserted, err := NewOrderStore(f.db).CreateOrderRef(ctx, f.account, order)
	require.NoError(t, err)
	require.True(t, inserted)

	suffix := uuid.NewString()
	functionName := "t58_fail_payload_" + strings.ReplaceAll(suffix, "-", "")
	triggerName := "t58_fail_payload_update_" + strings.ReplaceAll(suffix, "-", "")
	accountLiteral := strings.ReplaceAll(f.account, "'", "''")
	_, err = f.db.Exec(fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF NEW.account_id = '%s' AND NEW.filled_quantity > OLD.filled_quantity THEN
				RAISE EXCEPTION 'forced T-58 payload failure';
			END IF;
			RETURN NEW;
		END $$`, functionName, accountLiteral))
	require.NoError(t, err)
	_, err = f.db.Exec(fmt.Sprintf(`CREATE TRIGGER %s BEFORE UPDATE ON finam_orders FOR EACH ROW EXECUTE FUNCTION %s()`, triggerName, functionName))
	require.NoError(t, err)
	t.Cleanup(func() {
		if _, dropErr := f.db.Exec(fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON finam_orders`, triggerName)); dropErr != nil {
			t.Errorf("drop T-58 test trigger: %v", dropErr)
		}
		if _, dropErr := f.db.Exec(fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, functionName)); dropErr != nil {
			t.Errorf("drop T-58 test function: %v", dropErr)
		}
	})

	newFill := decimal.RequireFromString("2.25")
	evidence := f.evidence(order.OrderID, order.ExecID)
	evidence.Filled = &newFill
	_, err = NewOrderIdentityStore(f.db).RecordEvidence(ctx, evidence)
	require.Error(t, err)
	assertT58FillRows(t, f.db, f.account, ref.IdentityID, order.FilledQuantity)
}

func TestT58StoreRejectsInvalidBeforeMutation(t *testing.T) {
	ctx := context.Background()
	f := newIdentityFixture(t)
	orders := NewOrderStore(f.db)
	identities := NewOrderIdentityStore(f.db)
	bad := decimal.RequireFromString("-0.25")
	evidence := f.evidence("t58-invalid-O-"+uuid.NewString(), "t58-invalid-E-"+uuid.NewString())
	evidence.Filled = &bad
	_, err := identities.RecordEvidence(ctx, evidence)
	require.Error(t, err)
	var count int
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_order_identities WHERE account_id=$1 AND order_id=$2`, f.account, evidence.OrderID).Scan(&count))
	require.Zero(t, count)

	order := t58QuantityOrder(f, bad, true)
	_, _, err = orders.CreateOrderRef(ctx, f.account, order)
	require.Error(t, err)
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_order_identities WHERE account_id=$1 AND order_id=$2`, f.account, order.OrderID).Scan(&count))
	require.Zero(t, count)
	tooLarge := decimal.RequireFromString("1e131072")
	order = t58QuantityOrder(f, tooLarge, true)
	_, _, err = orders.CreateOrderRef(ctx, f.account, order)
	require.Error(t, err)
	require.NoError(t, f.db.QueryRow(`SELECT count(*) FROM finam_order_identities WHERE account_id=$1 AND order_id=$2`, f.account, order.OrderID).Scan(&count))
	require.Zero(t, count)

	valid := decimal.RequireFromString("1.125")
	evidence.Filled = &valid
	ref, err := identities.RecordEvidence(ctx, evidence)
	require.NoError(t, err)
	validOrder := &FinamOrder{AccountID: f.account, OrderID: evidence.OrderID, ExecID: evidence.ExecID,
		RobotID: evidence.RobotID, PositionID: evidence.PositionID, Symbol: evidence.Symbol, Side: evidence.Side,
		Quantity: decimal.NewFromInt(10), FilledQuantity: valid}
	_, inserted, err := orders.CreateOrderRef(ctx, f.account, validOrder)
	require.NoError(t, err)
	require.True(t, inserted)
	require.Error(t, orders.UpdateOrderFilledQuantity(ctx, f.account, evidence.OrderID, "", bad))
	assertT58FillRows(t, f.db, f.account, ref.IdentityID, valid)
}

func TestT58StoreCallerTransactionRollbackAndConcurrentMax(t *testing.T) {
	ctx := context.Background()
	f := newIdentityFixture(t)
	orders := NewOrderStore(f.db)
	identities := NewOrderIdentityStore(f.db)
	order := t58QuantityOrder(f, decimal.RequireFromString("1.25"), true)
	ref, inserted, err := orders.CreateOrderRef(ctx, f.account, order)
	require.NoError(t, err)
	require.True(t, inserted)
	baseline := decimal.RequireFromString("1.25")

	tx, err := f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	next := decimal.RequireFromString("7.75")
	_, err = identities.RecordEvidence(WithTx(ctx, tx), OrderEvidence{
		AccountID: f.account, OrderID: order.OrderID, ExecID: order.ExecID,
		RobotID: order.RobotID, PositionID: order.PositionID, Symbol: order.Symbol, Side: order.Side, Filled: &next,
	})
	require.NoError(t, err)
	require.NoError(t, tx.Rollback())
	assertT58FillRows(t, f.db, f.account, ref.IdentityID, baseline)

	values := []decimal.Decimal{decimal.RequireFromString("2.125"), decimal.RequireFromString("5.875")}
	readers := []*sql.DB{t63OpenDB(t), t63OpenDB(t)}
	start := make(chan struct{})
	var wg sync.WaitGroup
	errCh := make(chan error, len(values))
	for i, value := range values {
		value := value
		reader := readers[i]
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errCh <- NewOrderStore(reader).UpdateOrderFilledQuantity(ctx, f.account, order.OrderID, "", value)
		}()
	}
	close(start)
	wg.Wait()
	close(errCh)
	for writeErr := range errCh {
		require.NoError(t, writeErr)
	}
	assertT58FillRows(t, f.db, f.account, ref.IdentityID, decimal.RequireFromString("5.875"))
}

func assertT58FillRows(t *testing.T, db *sql.DB, account string, identityID uuid.UUID, want decimal.Decimal) {
	t.Helper()
	var observed, payload decimal.Decimal
	require.NoError(t, db.QueryRow(`SELECT observed_filled_quantity FROM finam_order_identities WHERE account_id=$1 AND id=$2`, account, identityID).Scan(&observed))
	require.NoError(t, db.QueryRow(`SELECT filled_quantity FROM finam_orders WHERE account_id=$1 AND identity_id=$2`, account, identityID).Scan(&payload))
	require.True(t, observed.Equal(want), "identity evidence must equal max observation")
	require.True(t, payload.Equal(want), "materialized payload must equal max observation")
}
