package di

import (
	"context"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
	"go.uber.org/zap"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestT53MixedBrokerBatchDurable(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	for _, reverse := range []bool{false, true} {
		t.Run(map[bool]string{false: "invalid_first", true: "valid_first"}[reverse], func(t *testing.T) {
			t.Parallel()
			db := testdb.RawTradeDB(t)
			valid := &v1.AccountTrade{AccountId: "A", TradeId: "Y", Symbol: "SBER@TQBR", Side: v1.Side_SIDE_BUY, Price: &decimalpb.Decimal{Value: "1.00"}, Size: &decimalpb.Decimal{Value: "2"}, Timestamp: timestamppb.New(time.Date(2026, 10, 11, 10, 0, 0, 0, time.UTC))}
			rows := []*v1.AccountTrade{{AccountId: "B", TradeId: "X"}, valid}
			if reverse {
				rows[0], rows[1] = rows[1], rows[0]
			}
			reader := brokerTradesReader{accountID: "A", svc: &t63AccountService{response: &accounts.TradesResponse{Trades: rows}}}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			batch, err := reader.GetTrades(ctx, "A")
			var partial *events.PartialTradeBatchError
			require.ErrorAs(t, err, &partial)
			require.Len(t, batch, 1)
			require.Equal(t, "Y", batch[0].TradeID)

			// Реальный recovery вызывает adapter повторно: partial error не теряет Y даже через Retry.
			for _, legacy := range []bool{false, true} {
				book := position.NewPositionBook("A", nil, nil, nil, risk_management.NewFixedAllocationRisk(), nil, nil)
				stack := buildRawIntakeStack(store.NewRawTradeStore(db), store.NewRawSourcePassStore(db), store.NewRawTradeDispositionStore(db), book, zap.NewNop(), nil)
				stack.wireBook(book)
				book.SetTradeStore(position.BindTradesStore("A", &fakeDITradesStore{}))
				book.SetTradesReader(reader)
				if legacy {
					require.Error(t, book.ReconcileFromTrades(ctx, "A"))
				} else {
					complete, err := book.ReconcileFromTradesForCatchUp(ctx, "A")
					require.Error(t, err)
					require.False(t, complete)
				}
			}
			restored, err := store.NewRawTradeStore(db).GetRawTrade(ctx, "A", "Y")
			require.NoError(t, err)
			require.Equal(t, store.RawAttributionUnresolved, restored.AttributionStatus)
			var count int
			require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM finam_raw_trades WHERE broker_trade_id='X'`).Scan(&count))
			require.Zero(t, count)
			require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM finam_raw_trades WHERE account_id='A' AND broker_trade_id='Y'`).Scan(&count))
			require.Equal(t, 1, count)
			require.NoError(t, db.QueryRowContext(ctx, `SELECT count(*) FROM finam_raw_source_passes WHERE account_id='A' AND outcome='failed'`).Scan(&count))
			require.Equal(t, 2, count)
		})
	}
}
