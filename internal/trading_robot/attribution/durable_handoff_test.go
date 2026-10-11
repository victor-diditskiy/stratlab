package attribution

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
)

func TestT53DurableConcurrentHandoff(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	repo := store.NewRawTradeStore(db)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	fact := newRawFact("A", "concurrent")
	_, err := repo.InsertRawTrade(ctx, "A", fact)
	require.NoError(t, err)
	applier := &fakeApplier{}
	source := &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")}
	start := make(chan struct{})
	errs := make(chan error, 8)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			resolver := NewLateResolver(NewAttributionService(store.NewRawTradeStore(db), nil), source, applier, nil)
			_, _, err := resolver.ApplyStored(ctx, "A", "concurrent")
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, 1, applier.applyCount())
	restored, err := store.NewRawTradeStore(db).GetRawTrade(ctx, "A", "concurrent")
	require.NoError(t, err)
	require.Equal(t, store.RawAttributionAttributed, restored.AttributionStatus)
	history, err := repo.GetAttributionHistory(ctx, "A", "concurrent")
	require.NoError(t, err)
	require.Len(t, history, 1)
}

func TestT53InvalidNumericDurableNoApply(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	cases := []struct {
		name, text            string
		present, price, typed bool
	}{
		{"missing", "", false, false, false},
		{"empty", "", true, false, false},
		{"invalid", "abc", true, false, false},
		{"negative", "-1", true, false, false},
		{"integer_domain", "1e131072", true, false, false},
		{"fraction_domain", "1e-16384", true, false, false},
		{"price_missing", "", false, true, false},
		{"price_invalid", "abc", true, true, false},
		{"price_overflow", "1e400", true, true, true},
	}
	db := testdb.RawTradeDB(t)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			ev := &events.TradeEvent{AccountID: "A", TradeID: tc.name, OrderID: "ord-1", Symbol: "SBER@RTSX", TransactAt: time.Now().UTC(), RawNumbers: &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: "1"}, Quantity: events.RawTradeNumber{Present: true, Text: "1"}}}
			number := events.RawTradeNumber{Present: tc.present, Text: tc.text}
			if tc.price {
				ev.RawNumbers.Price = number
			} else {
				ev.RawNumbers.Quantity = number
			}
			_, err := raw_intake.NewService(store.NewRawTradeStore(db), nil).Intake(ctx, "A", ev, store.RawSourceKindLive, nil)
			require.NoError(t, err)
			// Новые экземпляры после durable intake не используют исходное событие.
			repo := store.NewRawTradeStore(db)
			restored, err := repo.GetRawTrade(ctx, "A", tc.name)
			require.NoError(t, err)
			var payload raw_intake.TradePayload
			require.NoError(t, json.Unmarshal(restored.NormalizedPayload, &payload))
			require.Equal(t, ev.RawNumbers, payload.RawNumbers)
			var price, quantity sql.NullString
			require.NoError(t, db.QueryRowContext(ctx, `SELECT price::text, quantity::text FROM finam_raw_trades WHERE account_id=$1 AND broker_trade_id=$2`, "A", tc.name).Scan(&price, &quantity))
			if tc.price {
				require.Equal(t, tc.typed, price.Valid)
			} else {
				require.False(t, quantity.Valid)
			}
			applier := &fakeApplier{}
			source := &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")}
			resolver := NewLateResolver(NewAttributionService(repo, nil), source, applier, nil)
			for i := 0; i < 2; i++ {
				applied, _, err := resolver.ApplyStored(ctx, "A", tc.name)
				require.Error(t, err)
				require.False(t, applied)
			}
			require.Zero(t, applier.applyCount(), "invalid evidence никогда не запускает financial apply")
		})
	}
}

func TestT53DurableExternalDisposition(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	repo := store.NewRawTradeStore(db)
	_, err := repo.InsertRawTrade(ctx, "A", newRawFact("A", "external"))
	require.NoError(t, err)
	service := NewExternalDispositionService(NewAttributionService(repo, nil), store.NewRawTradeDispositionStore(db), nil)
	input := fullDispositionInput("operator-1")
	outcome, err := service.ApplyDisposition(ctx, "A", "external", input)
	require.NoError(t, err)
	require.Equal(t, ExternalApplied, outcome)
	restarted := NewExternalDispositionService(NewAttributionService(store.NewRawTradeStore(db), nil), store.NewRawTradeDispositionStore(db), nil)
	outcome, err = restarted.ApplyDisposition(ctx, "A", "external", input)
	require.NoError(t, err)
	require.Equal(t, ExternalReplay, outcome)
	rejected := fullDispositionInput("operator-rejected")
	for i := 0; i < 2; i++ {
		outcome, err = restarted.ApplyDisposition(ctx, "A", "external", rejected)
		require.Zero(t, outcome)
		var conflict *ExternalDispositionConflictError
		require.ErrorAs(t, err, &conflict)
		require.Equal(t, "operator-1", conflict.ExistingKey)
	}
	outcome, err = restarted.ApplyDisposition(ctx, "A", "external", input)
	require.NoError(t, err)
	require.Equal(t, ExternalReplay, outcome)

	saved, err := store.NewRawTradeDispositionStore(db).GetRawDisposition(ctx, "A", "external", "operator-1")
	require.NoError(t, err)
	require.Equal(t, input.Actor, saved.Actor)
	require.Equal(t, input.Reason, saved.Reason)
	fact, err := repo.GetRawTrade(ctx, "A", "external")
	require.NoError(t, err)
	require.Equal(t, store.RawAttributionExternal, fact.AttributionStatus)
	spy := &fakeApplier{}
	resolver := NewLateResolver(NewAttributionService(repo, nil), &fakeEvidenceSource{}, spy, nil)
	_, _, err = resolver.ApplyStored(ctx, "A", "external")
	require.NoError(t, err)
	require.Zero(t, spy.applyCount())
}

func TestT53DurableResolverReachesFact101(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	repo := store.NewRawTradeStore(db)
	for i := 0; i < 101; i++ {
		fact := newRawFact("A", fmt.Sprintf("fair-%03d", i))
		if i < 100 {
			payload, err := raw_intake.ParseTradePayload(fact.NormalizedPayload)
			require.NoError(t, err)
			payload.OrderID = ""
			fact.NormalizedPayload, err = json.Marshal(payload)
			require.NoError(t, err)
		}
		_, err := repo.InsertRawTrade(ctx, "A", fact)
		require.NoError(t, err)
	}
	source := &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")}
	spy := &fakeApplier{}
	resolver := NewLateResolver(NewAttributionService(repo, nil), source, spy, nil)
	first := resolver.ResolvePending(ctx, "A", 100)
	require.Equal(t, 100, first.NoEvidence)
	require.Zero(t, spy.applyCount())
	restarted := NewLateResolver(NewAttributionService(store.NewRawTradeStore(db), nil), source, spy, nil)
	second := restarted.ResolvePending(ctx, "A", 100)
	require.Equal(t, 1, second.Attributed)
	require.Zero(t, second.Errors)
	require.Equal(t, 1, spy.applyCount())
	last, err := repo.GetRawTrade(ctx, "A", "fair-100")
	require.NoError(t, err)
	require.Equal(t, store.RawAttributionAttributed, last.AttributionStatus)
}

func TestT53DurableIncompatibleConcurrentHandoff(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	repo := store.NewRawTradeStore(db)
	_, err := repo.InsertRawTrade(ctx, "A", newRawFact("A", "conflicting"))
	require.NoError(t, err)
	spy := &fakeApplier{}
	start := make(chan struct{})
	errs := make(chan error, 2)
	for _, position := range []string{"position-1", "position-2"} {
		go func() {
			<-start
			source := &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", position, "robot-1")}
			resolver := NewLateResolver(NewAttributionService(store.NewRawTradeStore(db), nil), source, spy, nil)
			_, err := resolver.Resolve(ctx, "A", "conflicting")
			errs <- err
		}()
	}
	close(start)
	for i := 0; i < 2; i++ {
		require.NoError(t, <-errs)
	}
	require.Equal(t, 1, spy.applyCount())
	fact, err := repo.GetRawTrade(ctx, "A", "conflicting")
	require.NoError(t, err)
	require.Equal(t, store.RawAttributionConflict, fact.AttributionStatus)
	history, err := repo.GetAttributionHistory(ctx, "A", "conflicting")
	require.NoError(t, err)
	require.Len(t, history, 2)
}

func TestT53LegacyPayloadExplicitAfterRestart(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	original := newRawFact("A", "legacy")
	_, err := store.NewRawTradeStore(db).InsertRawTrade(ctx, "A", original)
	require.NoError(t, err)
	saved, err := store.NewRawTradeStore(db).GetRawTrade(ctx, "A", "legacy")
	require.NoError(t, err)
	payload, err := raw_intake.ParseTradePayload(saved.NormalizedPayload)
	require.NoError(t, err)
	require.True(t, payload.LegacyNormalized)
	require.Nil(t, payload.RawNumbers)
	require.Nil(t, saved.GenerationID)
	require.JSONEq(t, string(original.NormalizedPayload), string(saved.NormalizedPayload))
	spy := &fakeApplier{}
	source := &fakeEvidenceSource{ev: orderEvidence("ord-1", "11111111-1111-1111-1111-111111111111", "pos-1", "robot-1")}
	for i := 0; i < 2; i++ {
		resolver := NewLateResolver(NewAttributionService(store.NewRawTradeStore(db), nil), source, spy, nil)
		_, _, err := resolver.ApplyStored(ctx, "A", "legacy")
		require.NoError(t, err)
	}
	require.Equal(t, 1, spy.applyCount())
	require.Equal(t, 123.45, spy.applied[0].Price)
}
