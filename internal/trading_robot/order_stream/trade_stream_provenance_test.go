package order_stream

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

type delayedRawSubscriber struct {
	gateway *raw_intake.Gateway
	started chan struct{}
	release chan struct{}
	results chan error
}

func (s *delayedRawSubscriber) SendTrade(ctx context.Context, event *events.TradeEvent) {
	if event.TradeID == "first" {
		close(s.started)
		select {
		case <-s.release:
		case <-ctx.Done():
			return
		}
	}
	s.results <- s.gateway.IntakeLive(ctx, event)
}

// G1 события ждут consumer, пока reader уже открыл G2: provenance должен остаться G1.
func TestT53QueuedLiveTradeKeepsSourceGeneration(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires test database")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	trades := store.NewRawTradeStore(db)
	passes := store.NewRawSourcePassStore(db)
	gateway := raw_intake.NewGateway(raw_intake.NewService(trades, nil), raw_intake.NewCoordinator(passes, nil))
	transport := newFakeTradeStreaming()
	provider := newTestTradeProvider(transport)
	handler := &delayedRawSubscriber{gateway: gateway, started: make(chan struct{}), release: make(chan struct{}), results: make(chan error, 3)}
	provider.SetTradeHandler(handler)
	provider.SetLivePassObserver(gateway)
	require.NoError(t, provider.Start("A", nil))
	defer func() { require.NoError(t, provider.Stop()) }()
	records, err := passes.GetSourcePassesByAccount(ctx, "A", 10)
	require.NoError(t, err)
	require.Len(t, records, 1)
	firstGeneration := *records[0].GenerationID
	event := func(id string) *events.TradeEvent {
		return &events.TradeEvent{AccountID: "A", TradeID: id, Symbol: "SBER@RTSX", TransactAt: time.Now().UTC(), RawNumbers: &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: "1"}, Quantity: events.RawTradeNumber{Present: true, Text: "1"}}}
	}
	transport.chanAt(0) <- event("first")
	select {
	case <-handler.started:
	case <-ctx.Done():
		t.Fatal("consumer did not block")
	}
	transport.chanAt(0) <- event("queued")
	close(transport.chanAt(0))
	var secondGeneration string
	require.Eventually(t, func() bool {
		records, err := passes.GetSourcePassesByAccount(ctx, "A", 10)
		if err != nil || len(records) != 2 {
			return false
		}
		secondGeneration = *records[0].GenerationID
		return secondGeneration != firstGeneration
	}, 3*time.Second, time.Millisecond)
	close(handler.release)
	transport.chanAt(1) <- event("new-generation")
	for i := 0; i < 3; i++ {
		select {
		case err := <-handler.results:
			require.NoError(t, err)
		case <-ctx.Done():
			t.Fatal("intake did not finish")
		}
	}
	for _, id := range []string{"first", "queued"} {
		fact, err := store.NewRawTradeStore(db).GetRawTrade(ctx, "A", id)
		require.NoError(t, err)
		require.Equal(t, firstGeneration, *fact.GenerationID, "G1 event must not inherit G2 from consumer time")
	}
	fact, err := trades.GetRawTrade(ctx, "A", "new-generation")
	require.NoError(t, err)
	require.Equal(t, secondGeneration, *fact.GenerationID)
}
