// real_trade_streaming_test.go — юнит-тесты конвертации сделки → TradeEvent (t-34, фаза 2, task-2.3,
// AC-HAPPY.3/AC-HAPPY.9 трансп). По образцу real_order_streaming_test.go.
package order_stream

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TestConvertTrade_Full — полная конвертация: поля сделки (id, заявки, метка, символ, направление) и,
// главное, R4.1/§10: цена — float, размер — decimal без потери дроби (дробные лоты).
func TestConvertTrade_Full(t *testing.T) {
	ts := time.Date(2026, 9, 17, 10, 30, 0, 0, time.UTC)
	trade := &v1.AccountTrade{
		TradeId:   "tr-1",
		OrderId:   "order-1",
		Comment:   "robot-1:pos-1:BUY",
		Symbol:    "CRU6@RTSX",
		Side:      v1.Side_SIDE_BUY,
		Price:     &decimalpb.Decimal{Value: "123.45"},
		Size:      &decimalpb.Decimal{Value: "2.5"},
		Timestamp: timestamppb.New(ts),
	}

	ev := convertTrade("acc-1", trade)
	require.NotNil(t, ev)
	assert.Equal(t, "acc-1", ev.AccountID)
	assert.Equal(t, "tr-1", ev.TradeID)
	assert.Equal(t, "order-1", ev.OrderID)
	assert.Equal(t, "robot-1:pos-1:BUY", ev.Comment)
	assert.Equal(t, "CRU6@RTSX", ev.Symbol)
	assert.Equal(t, v1.Side_SIDE_BUY, ev.Side)
	require.NotNil(t, ev.RawNumbers)
	price, quantity, err := ev.RawNumbers.LegacyValues()
	require.NoError(t, err)
	assert.Equal(t, 123.45, price)
	assert.Zero(t, ev.Price, "legacy conversion отложена до apply")
	assert.True(t, quantity.Equal(decimal.NewFromFloat(2.5)), "дробный размер сохранён без потери (§10)")
	assert.Equal(t, ts.UTC(), ev.TransactAt)
}

// TestConvertTrade_Minimal_AndNil — отсутствующие поля (nil Size/Timestamp/decimal) не роняют конвертацию:
// размер — decimal.Zero (не nil-указатель), цена — 0, время — zero; nil-сделка — nil.
func TestConvertTrade_Minimal_AndNil(t *testing.T) {
	// Сделка только с ids, без price/size/timestamp.
	ev := convertTrade("acc-1", &v1.AccountTrade{TradeId: "tr-2", OrderId: "o-2"})
	require.NotNil(t, ev)
	assert.Equal(t, "tr-2", ev.TradeID)
	assert.Equal(t, "o-2", ev.OrderID)
	assert.Equal(t, 0.0, ev.Price)
	assert.True(t, ev.Size.Equal(decimal.Zero), "отсутствующий размер — decimal.Zero, арифметика безопасна")
	assert.True(t, ev.TransactAt.IsZero(), "отсутствующий timestamp — zero (не паника)")

	// nil-сделка → nil (не шлём).
	assert.Nil(t, convertTrade("acc-1", nil))
}

// TestConvertTrade_FractionalSize — дробный размер переносится точно (t-34 §10); цена тоже дробная.
func TestConvertTrade_FractionalSize(t *testing.T) {
	ev := convertTrade("acc-1", &v1.AccountTrade{
		TradeId: "tr-3", Price: &decimalpb.Decimal{Value: "0.00012345"}, Size: &decimalpb.Decimal{Value: "0.000005"},
	})
	require.NotNil(t, ev)
	price, quantity, err := ev.RawNumbers.LegacyValues()
	require.NoError(t, err)
	assert.Equal(t, 0.00012345, price)
	assert.True(t, quantity.Equal(decimal.NewFromFloat(0.000005)), "очень малый дробный размер без потери")
}

func TestT63TradePayloadScope(t *testing.T) {
	ev, err := ValidateTradeEvent("account-a", &v1.AccountTrade{AccountId: "account-a", TradeId: "trade-a"})
	require.NoError(t, err)
	require.Equal(t, "account-a", ev.AccountID)

	for _, payload := range []string{"", "account-b"} {
		ev, err = ValidateTradeEvent("account-a", &v1.AccountTrade{AccountId: payload, TradeId: "rejected"})
		require.Error(t, err)
		require.Nil(t, ev)
	}
}

func TestT63R11LiveTradeScope(t *testing.T) {
	t.Run("AC_SEC_001", func(t *testing.T) {
		for _, account := range []string{"", "B", "A"} {
			t.Run("payload_"+account, func(t *testing.T) {
				var logs bytes.Buffer
				core := zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&logs), zap.WarnLevel)
				adapter := NewRealTradeStreaming(nil, zap.New(core))
				out := make(chan *events.TradeEvent, 1)
				callback := adapter.eventCallback(context.Background(), "A", out)
				callback(&v1.AccountTrade{AccountId: account, TradeId: "T"})
				if account != "A" {
					require.Empty(t, out)
					require.Equal(t, 1, bytes.Count(logs.Bytes(), []byte("\n")))
					require.Contains(t, logs.String(), "account mismatch")
				} else {
					require.Len(t, out, 1)
					require.Equal(t, "A", (<-out).AccountID)
					require.Zero(t, logs.Len())
				}
			})
		}

	})
}
