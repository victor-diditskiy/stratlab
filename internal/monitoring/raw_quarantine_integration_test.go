package monitoring

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
)

func TestT53QuarantineReasonsFromDurableFacts(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires test database")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	repo := store.NewRawTradeStore(db)
	intake := raw_intake.NewService(repo, nil)
	event := &events.TradeEvent{AccountID: "A", TradeID: "missing", Symbol: "SBER@RTSX", TransactAt: time.Now().UTC(), RawNumbers: &events.RawTradeNumbers{
		Price: events.RawTradeNumber{Present: true, Text: "1"}, Quantity: events.RawTradeNumber{},
	}}
	_, err := intake.Intake(ctx, "A", event, store.RawSourceKindLive, nil)
	require.NoError(t, err)
	event.TradeID = "conflicting"
	event.RawNumbers.Quantity = events.RawTradeNumber{Present: true, Text: "1"}
	_, err = intake.Intake(ctx, "A", event, store.RawSourceKindLive, nil)
	require.NoError(t, err)
	event.RawNumbers.Price.Text = "2"
	_, err = intake.Intake(ctx, "A", event, store.RawSourceKindCatchUp, nil)
	require.Error(t, err)
	metrics := NewMetrics(nil, nil, "A").NewRawIntakeMetrics("A", store.NewRawTradeStore(db), nil)
	report, err := metrics.QuarantineReport(ctx, "A")
	require.NoError(t, err)
	require.Len(t, report.Facts, 2)
	reasons := map[string]string{}
	for _, fact := range report.Facts {
		reasons[fact.BrokerTradeID] = fact.Cause
	}
	require.Equal(t, "quantity missing", reasons["missing"])
	require.Equal(t, "raw content conflicts with first durable fact", reasons["conflicting"])
}

// Контролируемое время: crossing threshold меняет indication, но не durable status/возраст.
func TestT53QuarantineOverdueSurvivesReplay(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires test database")
	}
	for _, conflict := range []bool{false, true} {
		t.Run(map[bool]string{false: "unresolved", true: "conflict"}[conflict], func(t *testing.T) {
			t.Parallel()
			db := testdb.RawTradeDB(t)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			repo := store.NewRawTradeStore(db)
			intake := raw_intake.NewService(repo, nil)
			event := &events.TradeEvent{AccountID: "A", TradeID: "age", Symbol: "SBER@RTSX", TransactAt: time.Now().UTC(), RawNumbers: &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: "1"}, Quantity: events.RawTradeNumber{Present: true, Text: "1"}}}
			_, err := intake.Intake(ctx, "A", event, store.RawSourceKindLive, nil)
			require.NoError(t, err)
			status := store.RawAttributionUnresolved
			if conflict {
				_, err = repo.MarkConflictWithEvidence(ctx, "A", "age", status, []byte(`{"source":"order_identity","conflict_reason":"test refusal"}`))
				require.NoError(t, err)
				status = store.RawAttributionConflict
			}
			first, err := repo.GetRawTrade(ctx, "A", "age")
			require.NoError(t, err)
			metrics := NewMetrics(nil, nil, "A").NewRawIntakeMetrics("A", repo, nil)
			threshold := 10 * time.Minute
			before, err := metrics.quarantineReportAt(ctx, "A", threshold, first.FirstReceivedAt.Add(threshold))
			require.NoError(t, err)
			require.False(t, before.Overdue)
			require.Len(t, before.Facts, 1)
			require.False(t, before.Facts[0].Overdue)
			_, err = intake.Intake(ctx, "A", event, store.RawSourceKindCatchUp, nil)
			require.NoError(t, err)
			after, err := metrics.quarantineReportAt(ctx, "A", threshold, first.FirstReceivedAt.Add(threshold+time.Second))
			require.NoError(t, err)
			require.True(t, after.Overdue)
			require.True(t, after.Facts[0].Overdue)
			require.Equal(t, 601.0, after.Facts[0].AgeSeconds)
			require.Equal(t, 600.0, after.AlertThresholdSeconds)
			require.Equal(t, status, after.Facts[0].Status)
			restored, err := store.NewRawTradeStore(db).GetRawTrade(ctx, "A", "age")
			require.NoError(t, err)
			require.Equal(t, first.FirstReceivedAt, restored.FirstReceivedAt)
			require.Equal(t, status, restored.AttributionStatus)
			_, err = metrics.QuarantineReportWithThreshold(ctx, "A", 0)
			require.Error(t, err)
		})
	}
}
