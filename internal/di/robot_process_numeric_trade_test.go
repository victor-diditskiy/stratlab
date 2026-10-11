package di

import (
	"context"
	"database/sql"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/accounts"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/attribution"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_stream"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Один fixture проходит оба production adapters; ожидаемые числа заданы независимо от converter.
func TestT53AdapterNumericDurability(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("requires isolated test schema")
	}
	db := testdb.RawTradeDB(t)
	cases := []struct {
		name, price, quantity string
		missing, refused      bool
	}{
		{"precise", "123.456789012345678901", "0.000000000000000001", false, false},
		{"zero", "0", "0", false, false},
		{"missing", "1", "", true, true},
		{"empty", "1", "", false, true},
		{"invalid", "1", "bad", false, true},
		{"negative", "1", "-1", false, true},
		{"integer_domain", "1", "1e131072", false, true},
		{"fraction_domain", "1", "1e-16384", false, true},
		{"float_overflow", "1e400", "1", false, true},
	}
	for _, mode := range []string{"live", "get_trades"} {
		for _, tc := range cases {
			t.Run(mode+"/"+tc.name, func(t *testing.T) {
				t.Parallel()
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				id := mode + "-" + tc.name
				row := &v1.AccountTrade{AccountId: "A", TradeId: id, OrderId: "ord-1", Symbol: "SBER@TQBR", Side: v1.Side_SIDE_BUY, Price: &decimalpb.Decimal{Value: tc.price}, Timestamp: timestamppb.New(time.Date(2026, 10, 11, 10, 0, 0, 0, time.UTC))}
				if !tc.missing {
					row.Size = &decimalpb.Decimal{Value: tc.quantity}
				}
				ev, err := order_stream.ValidateTradeEvent("A", row)
				require.NoError(t, err)
				source := store.RawSourceKindLive
				if mode == "get_trades" {
					reader := brokerTradesReader{accountID: "A", svc: &t63AccountService{response: &accounts.TradesResponse{Trades: []*v1.AccountTrade{row}}}}
					batch, err := reader.GetTrades(ctx, "A")
					require.NoError(t, err)
					require.Len(t, batch, 1)
					ev = batch[0]
					source = store.RawSourceKindCatchUp
				}
				_, err = raw_intake.NewService(store.NewRawTradeStore(db), nil).Intake(ctx, "A", ev, source, nil)
				require.NoError(t, err)
				fact, err := store.NewRawTradeStore(db).GetRawTrade(ctx, "A", id)
				require.NoError(t, err)
				payload, err := raw_intake.ParseTradePayload(fact.NormalizedPayload)
				require.NoError(t, err)
				require.Equal(t, &events.RawTradeNumbers{Price: events.RawTradeNumber{Present: true, Text: tc.price}, Quantity: events.RawTradeNumber{Present: !tc.missing, Text: tc.quantity}}, payload.RawNumbers)
				if tc.name == "float_overflow" {
					require.Equal(t, "price exceeds finite float64 domain", payload.NumericError)
					require.True(t, fact.Price.Equal(decimal.RequireFromString("1e400")))
				}
				if tc.name == "precise" || tc.name == "zero" {
					require.Equal(t, tc.price, fact.Price.String())
					require.Equal(t, tc.quantity, fact.Quantity.String())
				}
				assertT53StoredNumericHandoff(ctx, t, db, id, tc.refused)
			})
		}
	}
}

type t53NumericApplySpy struct{ calls int }

func (s *t53NumericApplySpy) ApplyTrade(context.Context, *events.TradeEvent) error {
	s.calls++
	return nil
}
func (s *t53NumericApplySpy) ResolveAttributionEvidence(context.Context, string, string, string, string) (*attribution.Evidence, error) {
	return &attribution.Evidence{Source: attribution.EvidenceSourceOrderIdentity, OrderID: "ord-1", IdentityID: "11111111-1111-1111-1111-111111111111", PositionID: "position", RobotID: "robot"}, nil
}
func assertT53StoredNumericHandoff(ctx context.Context, t *testing.T, db *sql.DB, id string, refused bool) {
	t.Helper()
	spy := &t53NumericApplySpy{}
	resolver := attribution.NewLateResolver(attribution.NewAttributionService(store.NewRawTradeStore(db), nil), spy, spy, nil)
	applied, _, err := resolver.ApplyStored(ctx, "A", id)
	if refused {
		require.Error(t, err)
		require.False(t, applied)
		require.Zero(t, spy.calls)
		return
	}
	require.NoError(t, err)
	require.True(t, applied)
	require.Equal(t, 1, spy.calls)
	applied, _, err = resolver.ApplyStored(ctx, "A", id)
	require.NoError(t, err)
	require.False(t, applied)
	require.Equal(t, 1, spy.calls)
}
