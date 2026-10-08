package position

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type ambientTxConnector struct{}

func (ambientTxConnector) Connect(context.Context) (driver.Conn, error) { return ambientTxConn{}, nil }
func (ambientTxConnector) Driver() driver.Driver                        { return ambientTxDriver{} }

type ambientTxDriver struct{}

func (ambientTxDriver) Open(string) (driver.Conn, error) { return ambientTxConn{}, nil }

type ambientTxConn struct{}

func (ambientTxConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected SQL in ambient transaction guard test")
}
func (ambientTxConn) Close() error              { return nil }
func (ambientTxConn) Begin() (driver.Tx, error) { return ambientTx{}, nil }
func (ambientTxConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return ambientTx{}, nil
}

type ambientTx struct{}

func (ambientTx) Commit() error   { return nil }
func (ambientTx) Rollback() error { return nil }

func newAmbientTxContext(t *testing.T) context.Context {
	t.Helper()
	db := sql.OpenDB(ambientTxConnector{})
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	tx, err := db.BeginTx(context.Background(), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	return store.WithTx(context.Background(), tx)
}

func TestT65_Runtime_AC_DATA_006(t *testing.T) {
	ctx := newAmbientTxContext(t)
	seg, positions := newTestBook()
	book := seg.book
	stored := &store.FinamPosition{ID: "ambient-canon", RobotID: seg.robotID, Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpen}
	require.NoError(t, positions.CreatePosition(context.Background(), stored))
	seg.addOpen(stored)
	seg.segMu.Lock()
	seg.pending["pending-symbol"] = pendingEntry{}
	seg.pendingPos["pending-position-symbol"] = &store.FinamPosition{ID: "pending-position", Status: store.PositionStatusDraft}
	seg.reconciled["reconciled-symbol"] = true
	seg.segMu.Unlock()
	beforePositions := positions.all()
	book.SetTradesReader(nil)
	book.tradeRecoveryOnce.Do(func() {})

	tests := []struct {
		name string
		run  func() error
	}{
		{"strategy_signal_before_nil_request", func() error { _, _, err := seg.HandleStrategySignal(ctx, nil); return err }},
		{"execution_result_before_unknown_request", func() error { return seg.HandleExecutionResult(ctx, nil) }},
		{"apply_order_state", func() error { return book.ApplyOrderState(ctx, events.OrderStateEvent{}) }},
		{"apply_order_state_catch_up", func() error { _, err := book.ApplyOrderStateForCatchUp(ctx, events.OrderStateEvent{}); return err }},
		{"apply_trade", func() error { return book.ApplyTrade(ctx, nil) }},
		{"apply_trade_outcome_direct", func() error { _, err := book.applyTradeOutcome(ctx, nil); return err }},
		{"apply_trade_outcome_recovery_direct", func() error { _, _, err := book.applyTradeOutcomeClassified(ctx, nil); return err }},
		{"restore_positions_before_run_id", func() error { return seg.RestorePositions(ctx, "run-1", "account-1", testSymbol) }},
		{"load_held_before_store", func() error { return seg.LoadHeld(ctx, testSymbol) }},
		{"reconcile_orders_before_reader", func() error { return book.ReconcileFromOrders(ctx, "account-1") }},
		{"reconcile_orders_catch_up_before_reader", func() error { return book.ReconcileFromOrdersForCatchUp(ctx, "account-1") }},
		{"reconcile_symbol_before_missing_segment", func() error { return book.ReconcileSymbol(ctx, "missing", "account-1", testSymbol) }},
		{"reconcile_trades_before_nil_reader_and_once", func() error { return book.ReconcileFromTrades(ctx, "account-1") }},
		{"reconcile_trades_catch_up_before_nil_reader", func() error { _, err := book.ReconcileFromTradesForCatchUp(ctx, "account-1"); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, tt.run(), store.ErrPositionAmbientTransaction)
		})
	}
	if reader, ok := book.orders.(*fakeOrders); ok {
		reader.mu.Lock()
		require.Zero(t, reader.calls, "ambient refusal must precede every GetOrders call")
		reader.mu.Unlock()
	}
	require.Equal(t, beforePositions, positions.all(), "ambient transaction refusal must not change fake store state")
	seg.segMu.Lock()
	defer seg.segMu.Unlock()
	require.Equal(t, []*store.FinamPosition{stored}, seg.bySymbol[testSymbol], "canon must be unchanged")
	require.Contains(t, seg.pending, "pending-symbol")
	require.Contains(t, seg.pendingPos, "pending-position-symbol")
	require.True(t, seg.reconciled["reconciled-symbol"], "reconciliation gate must be unchanged")
}

func TestT65_Runtime_CatchUpAmbientTransaction(t *testing.T) {
	ctx := newAmbientTxContext(t)
	orders := newFakeOrders()
	book := NewPositionBook("account-1", newFakePositions(), newFakeLocalOrders(), orders, testRisk(), nil, zap.NewNop())
	trades := &fakeTradeSource{}
	book.SetTradesReader(trades)
	book.tradeRecoveryOnce.Do(func() {})

	err := book.ReconcileFromOrdersForCatchUp(ctx, "account-1")
	require.ErrorIs(t, err, store.ErrPositionAmbientTransaction)
	_, err = book.ApplyOrderStateForCatchUp(ctx, events.OrderStateEvent{})
	require.ErrorIs(t, err, store.ErrPositionAmbientTransaction)
	_, err = book.ReconcileFromTradesForCatchUp(ctx, "account-1")
	require.ErrorIs(t, err, store.ErrPositionAmbientTransaction)
	orders.mu.Lock()
	require.Zero(t, orders.calls, "catch-up guard must precede broker reads")
	orders.mu.Unlock()
	trades.mu.Lock()
	require.Zero(t, trades.calls, "catch-up guard must precede trade reads")
	trades.mu.Unlock()
}

func TestT65_Runtime_FakeCommittedPositionOutcome(t *testing.T) {
	positions := newFakePositions()
	p := &store.FinamPosition{RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusDraft}
	require.NoError(t, positions.CreatePosition(context.Background(), p))
	ref := testOrderRef("open-order")
	command := store.PositionTransitionCommand{PositionID: p.ID, RobotID: p.RobotID,
		Operation: store.PositionTransitionMarkOpening, OrderRef: &ref}
	result, err := positions.ApplyPositionCommitted(context.Background(), command)
	require.NoError(t, err)
	require.Equal(t, store.PositionTransitionChanged, result.Kind)
	require.NotNil(t, result.Position)
	require.Equal(t, store.PositionStatusOpening, result.Position.Status)
	*result.Position.OpenOrderID = "mutated-result"
	stored, err := positions.GetPositionByID(context.Background(), p.ID)
	require.NoError(t, err)
	require.Equal(t, "open-order", *stored.OpenOrderID, "returned snapshots must not alias fake state")

	result, err = positions.ApplyPositionCommitted(context.Background(), command)
	require.NoError(t, err)
	require.Equal(t, store.PositionTransitionSameEffect, result.Kind)
	other := testOrderRef("other-open-order")
	command.OrderRef = &other
	result, err = positions.ApplyPositionCommitted(context.Background(), command)
	require.ErrorIs(t, err, store.ErrPositionTransitionConflict)
	require.Empty(t, result.Kind)
	require.Nil(t, result.Position)
}
