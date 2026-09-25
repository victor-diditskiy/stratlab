// real_trade_streaming_test.go — юнит-тесты конвертации сделки → TradeEvent (t-34, фаза 2, task-2.3,
// AC-HAPPY.3/AC-HAPPY.9 трансп). По образцу real_order_streaming_test.go.
package order_stream

import (
	"testing"
	"time"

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
	assert.Equal(t, 123.45, ev.Price, "цена — float64 (R4.1)")
	assert.True(t, ev.Size.Equal(decimal.NewFromFloat(2.5)), "дробный размер сохранён без потери (§10)")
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
	assert.Equal(t, 0.00012345, ev.Price)
	assert.True(t, ev.Size.Equal(decimal.NewFromFloat(0.000005)), "очень малый дробный размер без потери")
}
