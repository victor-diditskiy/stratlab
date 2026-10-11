package position

import (
	"context"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/attribution"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
)

// Реальный raw store и PositionBook; смежное known-trade хранилище — существующий fake.
func TestT53RawToPositionBookGross(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	book, _ := recoveryBook(t, newFakeTradeSource())
	repo := store.NewRawTradeStore(db)
	intake := raw_intake.NewService(repo, nil)
	resolver := attribution.NewLateResolver(attribution.NewAttributionService(repo, nil), book, book, nil)
	ev := tradeEvent("entry", "o-open", "", 0, 0, v1.Side_SIDE_BUY)
	ev.RawNumbers = &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: "100.00"}, Quantity: events.RawTradeNumber{Present: true, Text: "5"}}
	_, err := intake.Intake(ctx, "account-1", ev, store.RawSourceKindLive, nil)
	require.NoError(t, err)
	_, unattributed, err := resolver.ApplyStored(ctx, "account-1", "entry")
	require.NoError(t, err)
	require.True(t, unattributed)
	require.Nil(t, book.trades.(*fakeTrades).byID("entry"))
	p := seedClosedPosition(t, book.positions.(*fakePositions), book.localOrders.(*fakeLocalOrders), 5, 5)
	applied, unattributed, err := resolver.ApplyStored(ctx, "account-1", "entry")
	require.NoError(t, err)
	require.True(t, applied)
	require.False(t, unattributed)
	exit := tradeEvent("exit", "o-close", "", 0, 0, v1.Side_SIDE_SELL)
	exit.RawNumbers = &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: "200"}, Quantity: events.RawTradeNumber{Present: true, Text: "5"}}
	_, err = intake.Intake(ctx, "account-1", exit, store.RawSourceKindCatchUp, nil)
	require.NoError(t, err)
	_, _, err = resolver.ApplyStored(ctx, "account-1", "exit")
	require.NoError(t, err)
	got, err := book.positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	require.NotNil(t, got.Profit)
	require.Equal(t, 500.0, *got.Profit)
	applied, _, err = resolver.ApplyStored(ctx, "account-1", "exit")
	require.NoError(t, err)
	require.False(t, applied)
	got, err = book.positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	require.Equal(t, 500.0, *got.Profit)
}
