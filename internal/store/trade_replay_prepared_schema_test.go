package store

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// TestT65_TradeReplay_DB_PreparedSchema exercises canonical replay on the prepared schema.
// It uses only an isolated synthetic account and disables FK triggers transaction-locally to
// model a historical trade whose parent position has already disappeared. No migrations or
// database creation are performed.
func TestT65_TradeReplay_DB_PreparedSchema(t *testing.T) {
	f := newIdentityFixture(t)
	ctx := context.Background()
	identities := NewOrderIdentityStore(f.db)
	firstRef, err := identities.RecordEvidence(ctx, f.evidence("O-T65-MAIN-"+uuid.NewString(), ""))
	require.NoError(t, err)
	otherRef, err := identities.RecordEvidence(ctx, f.evidence("O-T65-OTHER-"+uuid.NewString(), ""))
	require.NoError(t, err)

	trade := &FinamTrade{
		AccountID: f.account, TradeID: "T-T65-" + uuid.NewString(), OrderID: firstRef.OrderID,
		OrderIdentityID: &firstRef.IdentityID, PositionID: f.position.ID, RobotID: &f.robot.ID,
		Symbol: f.position.Symbol, Side: "BUY", Price: 101.25,
		Size: decimal.RequireFromString("1.25"), TransactAt: time.Now().UTC(),
	}
	trades := NewTradeStore(f.db)
	outcome, err := trades.InsertOutcome(ctx, f.account, trade)
	require.NoError(t, err)
	require.Equal(t, TradeInserted, outcome)

	tx, err := f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `SET LOCAL session_replication_role=replica`)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `DELETE FROM position_events WHERE position_id=$1`, f.position.ID)
	require.NoError(t, err)
	_, err = tx.ExecContext(ctx, `DELETE FROM finam_positions WHERE account_id=$1 AND id=$2`, f.account, f.position.ID)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	before, err := t65TradeRow(t, f.db, f.account, trade.TradeID)
	require.NoError(t, err)
	replay := *trade
	outcome, err = trades.InsertOutcome(ctx, f.account, &replay)
	require.NoError(t, err)
	require.Equal(t, TradeCompatibleReplay, outcome)

	changed := *trade
	changed.Size = decimal.RequireFromString("9.25")
	_, err = trades.InsertOutcome(ctx, f.account, &changed)
	require.ErrorIs(t, err, types.ErrContentConflict)

	identityConflict := *trade
	identityConflict.OrderIdentityID = &otherRef.IdentityID
	identityConflict.OrderID = otherRef.OrderID
	_, err = trades.InsertOutcome(ctx, f.account, &identityConflict)
	require.ErrorIs(t, err, types.ErrContentConflict)

	newTrade := *trade
	newTrade.TradeID = "T-T65-MISSING-" + uuid.NewString()
	_, err = trades.InsertOutcome(ctx, f.account, &newTrade)
	require.Error(t, err, "a new trade cannot be inserted after its parent position is absent")

	after, err := t65TradeRow(t, f.db, f.account, trade.TradeID)
	require.NoError(t, err)
	require.Equal(t, before, after, "replay and refusals must leave the persisted trade unchanged")
	var count int
	require.NoError(t, f.db.QueryRowContext(ctx,
		`SELECT count(*) FROM finam_trades WHERE account_id=$1 AND trade_id=$2`, f.account, newTrade.TradeID).Scan(&count))
	require.Zero(t, count)
}

func t65TradeRow(t *testing.T, db *sql.DB, accountID, tradeID string) (string, error) {
	t.Helper()
	var row string
	err := db.QueryRow(`SELECT to_jsonb(t)::text FROM finam_trades t WHERE account_id=$1 AND trade_id=$2`, accountID, tradeID).Scan(&row)
	return row, err
}
