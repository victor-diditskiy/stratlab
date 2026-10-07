package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestT67DealOrdinalRoundTripAndRollback(t *testing.T) {
	db, dsn := t67MigrationDB(t)
	output, err := t67RunMigration(t, dsn, "20261003000103")
	require.NoError(t, err, output)
	_, err = db.Exec(`INSERT INTO securities(id,trade_code,emitent_full_name,currency) VALUES(nextval('securities_id_seq'),'TEST','Test security','RUB')`)
	require.NoError(t, err)
	ctx := context.Background()
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	execution, err := NewExecutionStore(db).CreateExecution(ctx, &TradingSystemExecution{TSName: "ordinal", IdempotencyKey: "ordinal-key", FromDate: day, ToDate: day.AddDate(0, 0, 2)})
	require.NoError(t, err)
	makeDeal := func(ordinal *int) *Deal {
		return &Deal{ExecutionID: execution.ID, ReportOrdinal: ordinal, Ticker: "TEST", Type: DealTypeLong,
			InDate: day, OutDate: day.Add(time.Hour), InPrice: 100, OutPrice: 101, Size: 1,
			Profit: 1, ProfitRel: 0.0001, MFEDate: day, MAEDate: day}
	}
	store := NewDealStore(db)
	two, zero, one := 2, 0, 1
	require.NoError(t, store.SaveDeals(ctx, []*Deal{makeDeal(&two), makeDeal(&zero), makeDeal(&one), makeDeal(nil)}))
	loaded, err := store.FindBy(ctx, DealFilter{ExecutionID: execution.ID})
	require.NoError(t, err)
	require.Len(t, loaded, 4)
	for i := 0; i < 3; i++ {
		require.NotNil(t, loaded[i].ReportOrdinal)
		require.Equal(t, i, *loaded[i].ReportOrdinal)
		require.Equal(t, 0.0001, loaded[i].ProfitRel)
	}
	require.Nil(t, loaded[3].ReportOrdinal)
	encoded, err := json.Marshal(loaded[3])
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"report_ordinal":null`)
	require.Error(t, store.SaveDeals(ctx, []*Deal{makeDeal(&zero)}))
	negative := -1
	require.Error(t, store.SaveDeals(ctx, []*Deal{makeDeal(&negative)}))
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			t.Errorf("rollback ordinal fixture: %v", err)
		}
	})
	three := 3
	require.NoError(t, store.SaveDeals(WithTx(ctx, tx), []*Deal{makeDeal(&three)}))
	require.NoError(t, tx.Rollback())
	loaded, err = store.FindBy(ctx, DealFilter{ExecutionID: execution.ID})
	require.NoError(t, err)
	require.Len(t, loaded, 4, "rollback и constraint failures не оставляют новых строк")
}
