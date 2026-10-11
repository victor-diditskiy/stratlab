package raw_intake

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func TestT53NumericEvidenceDurable(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	cases := []struct {
		name, price, quantity string
		invalidQuantity       bool
		overflow              bool
	}{
		{"precise", "9007199254740993.01", "0.000000000000000001", false, false},
		{"negative", "1", "-1", true, false},
		{"sql_integer", "1", "1e131072", true, false},
		{"sql_fraction", "1", "1e-16384", true, false},
		{"float_overflow", "1e400", "1", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			ev := intakeEvent("numeric-account", tc.name, 0)
			ev.RawNumbers = &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: tc.price}, Quantity: events.RawTradeNumber{Present: true, Text: tc.quantity}}
			repo := store.NewRawTradeStore(db)
			svc := NewService(repo, nil)
			gen := "g1"
			_, err := svc.Intake(ctx, ev.AccountID, ev, store.RawSourceKindLive, &gen)
			require.NoError(t, err)
			// Новые экземпляры service/store читают durable payload, не исходный event.
			restored, err := store.NewRawTradeStore(db).GetRawTrade(ctx, ev.AccountID, ev.TradeID)
			require.NoError(t, err)
			payload, err := ParseTradePayload(restored.NormalizedPayload)
			require.NoError(t, err)
			require.Equal(t, ev.RawNumbers, payload.RawNumbers)
			var quantity sql.NullString
			require.NoError(t, db.QueryRowContext(ctx, `SELECT quantity::text FROM finam_raw_trades WHERE account_id=$1 AND broker_trade_id=$2`, ev.AccountID, ev.TradeID).Scan(&quantity))
			require.Equal(t, !tc.invalidQuantity, quantity.Valid)
			if tc.overflow {
				_, _, err = payload.RawNumbers.LegacyValues()
				require.ErrorContains(t, err, "finite float64")
			}
			gen = "g2"
			outcome, err := NewService(store.NewRawTradeStore(db), nil).Intake(ctx, ev.AccountID, ev, store.RawSourceKindCatchUp, &gen)
			require.NoError(t, err)
			require.Equal(t, IntakeReplay, outcome)
			var count int
			require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM finam_raw_trade_observations WHERE account_id=$1 AND broker_trade_id=$2`, ev.AccountID, ev.TradeID).Scan(&count))
			require.Equal(t, 2, count)
		})
	}
}

func TestT53NumericReplayAndFairResolver(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	repo := store.NewRawTradeStore(db)
	svc := NewService(repo, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ev := intakeEvent("replay-account", "trade", 0)
	ev.RawNumbers = &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: "1.0"}, Quantity: events.RawTradeNumber{Present: true, Text: "1"}}
	_, err := svc.Intake(ctx, ev.AccountID, ev, store.RawSourceKindLive, nil)
	require.NoError(t, err)
	ev.RawNumbers.Price.Text = "1.00"
	outcome, err := svc.Intake(ctx, ev.AccountID, ev, store.RawSourceKindCatchUp, nil)
	require.NoError(t, err)
	require.Equal(t, IntakeReplay, outcome)
	saved, err := repo.GetRawTrade(ctx, ev.AccountID, ev.TradeID)
	require.NoError(t, err)
	payload, err := ParseTradePayload(saved.NormalizedPayload)
	require.NoError(t, err)
	require.Equal(t, "1.0", payload.RawNumbers.Price.Text)
	ev2 := *ev
	ev2.TradeID = "second"
	_, err = svc.Intake(ctx, ev.AccountID, &ev2, store.RawSourceKindLive, nil)
	require.NoError(t, err)
	first, err := repo.GetRawTradesByAccount(ctx, ev.AccountID, store.RawTradeFilter{ForResolution: true, Limit: 1})
	require.NoError(t, err)
	require.Len(t, first, 1)
	second, err := store.NewRawTradeStore(db).GetRawTradesByAccount(ctx, ev.AccountID, store.RawTradeFilter{ForResolution: true, Limit: 1})
	require.NoError(t, err)
	require.Len(t, second, 1)
	require.NotEqual(t, first[0].BrokerTradeID, second[0].BrokerTradeID)
	ev.RawNumbers.Price.Text = "2"
	_, err = svc.Intake(ctx, ev.AccountID, ev, store.RawSourceKindLive, nil)
	require.Error(t, err)
	saved, err = repo.GetRawTrade(ctx, ev.AccountID, ev.TradeID)
	require.NoError(t, err)
	require.Equal(t, store.RawAttributionConflict, saved.AttributionStatus)
}

func TestT53ObservationFailureRollsBackFact(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := db.ExecContext(ctx, `ALTER TABLE finam_raw_trade_observations RENAME TO unavailable_observations`)
	require.NoError(t, err)
	svc := NewService(store.NewRawTradeStore(db), nil)
	_, err = svc.Intake(ctx, "A", intakeEvent("A", "rollback", 1), store.RawSourceKindLive, nil)
	require.Error(t, err)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM finam_raw_trades`).Scan(&count))
	require.Zero(t, count)
	_, err = db.ExecContext(ctx, `ALTER TABLE unavailable_observations RENAME TO finam_raw_trade_observations`)
	require.NoError(t, err)
	_, err = svc.Intake(ctx, "A", intakeEvent("A", "rollback", 1), store.RawSourceKindCatchUp, nil)
	require.NoError(t, err)
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM finam_raw_trades`).Scan(&count))
	require.Equal(t, 1, count)
}

func TestT53DurableSourcePass(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	coord := NewCoordinator(store.NewRawSourcePassStore(db), nil)
	pass := coord.BeginPass(ctx, "A", store.RawSourceKindCatchUp)
	pass.Finish(ctx, store.RawPassFailed)
	var outcome string
	require.NoError(t, db.QueryRowContext(ctx, `SELECT outcome FROM finam_raw_source_passes WHERE account_id=$1 AND generation_id=$2`, "A", *pass.GenerationID()).Scan(&outcome))
	require.Equal(t, "failed", outcome)
}

// После рестарта следующие 100 попыток включают факт за первой полной страницей.
func TestT53ResolverFairnessBeyondFullPage(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	svc := NewService(store.NewRawTradeStore(db), nil)
	for i := 0; i < 101; i++ {
		ev := intakeEvent("fair-account", fmt.Sprintf("trade-%03d", i), 1)
		_, err := svc.Intake(ctx, ev.AccountID, ev, store.RawSourceKindLive, nil)
		require.NoError(t, err)
	}
	filter := store.RawTradeFilter{ForResolution: true, Limit: 100}
	first, err := store.NewRawTradeStore(db).GetRawTradesByAccount(ctx, "fair-account", filter)
	require.NoError(t, err)
	require.Len(t, first, 100)
	seen := make(map[string]bool, 101)
	for _, fact := range first {
		seen[fact.BrokerTradeID] = true
	}
	second, err := store.NewRawTradeStore(db).GetRawTradesByAccount(ctx, "fair-account", filter)
	require.NoError(t, err)
	require.Len(t, second, 100)
	for _, fact := range second {
		seen[fact.BrokerTradeID] = true
	}
	require.Len(t, seen, 101)
}

func TestT53OverlappingPassesRemainLinkedAfterRestart(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	gateway := NewGateway(NewService(store.NewRawTradeStore(db), nil), NewCoordinator(store.NewRawSourcePassStore(db), nil))
	first := gateway.OpenPass(ctx, "A", store.RawSourceKindLive)
	second := gateway.OpenPass(ctx, "A", store.RawSourceKindCatchUp)
	ev := intakeEvent("A", "overlap", 1)
	require.NoError(t, first.Intake(ctx, "A", ev))
	fact, err := store.NewRawTradeStore(db).GetRawTrade(ctx, "A", ev.TradeID)
	require.NoError(t, err)
	require.NoError(t, second.Intake(ctx, "A", ev))
	_, err = store.NewRawTradeStore(db).MarkAttributed(ctx, "A", ev.TradeID, store.RawAttributionUnresolved)
	require.NoError(t, err)
	// Старый ещё открытый pass не сбрасывает уже принятое attribution.
	require.NoError(t, first.Intake(ctx, "A", ev))
	second.Finish(ctx, store.RawPassCompleted)
	first.Finish(ctx, store.RawPassFailed)
	restored, err := store.NewRawTradeStore(db).GetRawTrade(ctx, "A", ev.TradeID)
	require.NoError(t, err)
	require.Equal(t, fact.FirstReceivedAt, restored.FirstReceivedAt)
	require.Equal(t, store.RawAttributionAttributed, restored.AttributionStatus)
	var linked int
	require.NoError(t, db.QueryRowContext(ctx, `SELECT count(DISTINCT o.generation_id) FROM finam_raw_trade_observations o JOIN finam_raw_source_passes p ON p.account_id=o.account_id AND p.generation_id=o.generation_id AND p.source_kind=o.source_kind WHERE o.account_id=$1 AND o.broker_trade_id=$2 AND p.outcome IN ('completed','failed')`, "A", ev.TradeID).Scan(&linked))
	require.Equal(t, 2, linked)
	passes, err := store.NewRawSourcePassStore(db).GetSourcePassesByAccount(ctx, "A", 10)
	require.NoError(t, err)
	require.Len(t, passes, 2)
}

func TestT53MissingToZeroIsDurableConflict(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ev := intakeEvent("A", "missing-zero", 1)
	ev.RawNumbers = &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: "1"}}
	svc := NewService(store.NewRawTradeStore(db), nil)
	_, err := svc.Intake(ctx, "A", ev, store.RawSourceKindLive, nil)
	require.NoError(t, err)
	ev.RawNumbers.Quantity = events.RawTradeNumber{Present: true, Text: "0"}
	_, err = svc.Intake(ctx, "A", ev, store.RawSourceKindCatchUp, nil)
	require.Error(t, err)
	saved, err := store.NewRawTradeStore(db).GetRawTrade(ctx, "A", ev.TradeID)
	require.NoError(t, err)
	require.Equal(t, store.RawAttributionConflict, saved.AttributionStatus)
	payload, err := ParseTradePayload(saved.NormalizedPayload)
	require.NoError(t, err)
	require.False(t, payload.RawNumbers.Quantity.Present)
	var quantity sql.NullString
	require.NoError(t, db.QueryRowContext(ctx, `SELECT quantity::text FROM finam_raw_trades WHERE account_id=$1 AND broker_trade_id=$2`, "A", ev.TradeID).Scan(&quantity))
	require.False(t, quantity.Valid)
}
