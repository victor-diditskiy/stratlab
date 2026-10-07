package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestExecutionIdentityRollbackRestartAndNullableMetadata(t *testing.T) {
	db, dsn := t67MigrationDB(t)
	output, err := t67RunMigration(t, dsn, "20261003000103")
	require.NoError(t, err, output)
	ctx := context.Background()
	writer := NewExecutionStore(db)
	newExecution := func() *TradingSystemExecution {
		return &TradingSystemExecution{TSName: "recovery", IdempotencyKey: "recovery-key", ResultFingerprint: "complete-identity",
			FromDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), ToDate: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
			MetricsProvenance: MetricsProvenance{"execution.profit_rel": {State: "unknown", Reason: MetricReasonMissingProvenance}}}
	}
	tx, err := writer.BeginTx(ctx)
	require.NoError(t, err)
	first, inserted, err := writer.CreateExecutionWithIdentity(WithTx(ctx, tx), newExecution())
	require.NoError(t, err)
	require.True(t, inserted)
	require.NoError(t, tx.Rollback())
	missing, err := writer.GetExecutionByIdentity(ctx, "recovery", "recovery-key", "complete-identity")
	require.NoError(t, err)
	require.Nil(t, missing)
	tx, err = writer.BeginTx(ctx)
	require.NoError(t, err)
	committed, inserted, err := writer.CreateExecutionWithIdentity(WithTx(ctx, tx), newExecution())
	require.NoError(t, err)
	require.True(t, inserted)
	require.NoError(t, tx.Commit())
	require.NotEqual(t, first.ID, committed.ID)
	// Новое соединение не имеет памяти writer; исход подтверждается только persistence.
	readerDB, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := readerDB.Close(); err != nil {
			t.Errorf("close restarted reader: %v", err)
		}
	})
	reader := NewExecutionStore(readerDB)
	replayed, err := reader.GetExecutionByIdentity(ctx, "recovery", "recovery-key", "complete-identity")
	require.NoError(t, err)
	require.Equal(t, committed.ID, replayed.ID)
	require.Nil(t, replayed.ProfitRel)
	require.Equal(t, committed.MetricsProvenance, replayed.MetricsProvenance)
	encoded, err := json.Marshal(replayed)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"profit_rel":null`)
	byKey, err := reader.GetExecutionByIdempotencyKey(ctx, "recovery", "recovery-key")
	require.NoError(t, err)
	require.Equal(t, replayed, byKey)
	zero := 0.0
	replayed.ProfitRel = &zero
	require.NoError(t, reader.UpdateExecution(ctx, replayed))
	byID, err := reader.GetExecutionByID(ctx, replayed.ID)
	require.NoError(t, err)
	// Запись числа через legacy CRUD не доказывает единицы: даже ноль остаётся unknown.
	require.Nil(t, byID.ProfitRel)
	_, err = readerDB.Exec(`UPDATE trading_system_executions SET metrics_provenance='{"execution.profit_rel":{"state":"canonical","source":"fixture"}}' WHERE id=$1`, replayed.ID)
	require.NoError(t, err)
	byID, err = reader.GetExecutionByID(ctx, replayed.ID)
	require.NoError(t, err)
	require.NotNil(t, byID.ProfitRel)
	require.Zero(t, *byID.ProfitRel)
	require.NoError(t, reader.UpdateExecution(ctx, byID))
	byID, err = reader.GetExecutionByID(ctx, replayed.ID)
	require.NoError(t, err)
	require.NotNil(t, byID.ProfitRel, "an unchanged value retains its canonical evidence")
	require.Zero(t, *byID.ProfitRel)
	// Изменение значения legacy CRUD сбрасывает устаревшее canonical evidence.
	changed := 0.25
	byID.ProfitRel = &changed
	require.NoError(t, reader.UpdateExecution(ctx, byID))
	byID, err = reader.GetExecutionByID(ctx, replayed.ID)
	require.NoError(t, err)
	require.Nil(t, byID.ProfitRel)
	require.Equal(t, MetricReasonMissingProvenance, byID.MetricsProvenance["execution.profit_rel"].Reason)
}

func TestExecutionIdentityArbitratesConcurrentWriters(t *testing.T) {
	db, dsn := t67MigrationDB(t)
	output, err := t67RunMigration(t, dsn, "20261003000103")
	require.NoError(t, err, output)
	store := NewExecutionStore(db)
	start := make(chan struct{})
	results := make(chan struct {
		exec     *TradingSystemExecution
		inserted bool
		err      error
	}, 2)
	key, fingerprint := "identity-"+uuid.NewString(), "fingerprint-"+uuid.NewString()
	for range 2 {
		go func() {
			<-start
			tx, err := store.BeginTx(context.Background())
			if err != nil {
				results <- struct {
					exec     *TradingSystemExecution
					inserted bool
					err      error
				}{err: err}
				return
			}
			ctx := WithTx(context.Background(), tx)
			exec, inserted, err := store.CreateExecutionWithIdentity(ctx, &TradingSystemExecution{
				TSName: "identity-test", IdempotencyKey: key, ResultFingerprint: fingerprint,
				FromDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), ToDate: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
				Parameters: map[string]interface{}{"risk_free_rate": 0.15}, MetricsContractVersion: MetricsContractV1,
				MetricsContext: &MetricsContext{Version: MetricsContractV1, RiskFreeRate: floatPointer(0.15), StartCapital: floatPointer(1000), From: timePointer(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)), To: timePointer(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))},
			})
			if err == nil && inserted {
				_, err = tx.ExecContext(ctx, `INSERT INTO reports(execution_id,report_type,data) VALUES ($1,'capital','[{"capital":1000}]')`, exec.ID)
			}
			if err == nil && inserted {
				err = tx.Commit()
			} else if rollbackErr := tx.Rollback(); err == nil {
				err = rollbackErr
			}
			results <- struct {
				exec     *TradingSystemExecution
				inserted bool
				err      error
			}{exec, inserted, err}
		}()
	}
	close(start)
	first, second := <-results, <-results
	require.NoError(t, first.err)
	require.NoError(t, second.err)
	require.NotEqual(t, first.inserted, second.inserted, "exactly one worker must publish")
	require.Equal(t, first.exec.ID, second.exec.ID)
	var reportsCount int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM reports WHERE execution_id=$1`, first.exec.ID).Scan(&reportsCount))
	require.Equal(t, 1, reportsCount, "один атомарно опубликованный набор отчётов")

	other := &TradingSystemExecution{TSName: "identity-test", IdempotencyKey: key, ResultFingerprint: fingerprint + "-different", FromDate: first.exec.FromDate, ToDate: first.exec.ToDate, MetricsContractVersion: MetricsContractV1}
	_, inserted, err := store.CreateExecutionWithIdentity(context.Background(), other)
	require.NoError(t, err)
	require.True(t, inserted, "same key with a different full identity must remain distinct")
	loaded, err := store.GetExecutionByIdentity(context.Background(), "identity-test", key, fingerprint)
	require.NoError(t, err)
	require.Equal(t, first.exec.ID, loaded.ID)
	require.Equal(t, MetricsContractV1, loaded.MetricsContractVersion)
}

func TestLegacyExecutionLookupReportsAmbiguity(t *testing.T) {
	db, dsn := t67MigrationDB(t)
	output, err := t67RunMigration(t, dsn, "20261003000103")
	require.NoError(t, err, output)
	store := NewExecutionStore(db)
	key := "legacy-" + uuid.NewString()
	for range 2 {
		_, err := store.CreateExecution(context.Background(), &TradingSystemExecution{TSName: "legacy-test", IdempotencyKey: key, FromDate: time.Now(), ToDate: time.Now().Add(time.Hour)})
		require.NoError(t, err)
	}
	_, err = store.GetExecutionByIdempotencyKey(context.Background(), "legacy-test", key)
	require.ErrorContains(t, err, "ambiguous legacy execution identity")
}

func floatPointer(v float64) *float64    { return &v }
func timePointer(v time.Time) *time.Time { return &v }
