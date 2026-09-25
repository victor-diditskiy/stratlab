package events

import (
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTradeEvent_FieldsAndDecimal — t-34 (task-2.1, R4.1/§10): TradeEvent несёт цену как float64 и
// размер как decimal.Decimal без потери дроби; направление — только хранение (Ревизия 3).
func TestTradeEvent_FieldsAndDecimal(t *testing.T) {
	ts := time.Date(2026, 9, 17, 10, 30, 0, 0, time.UTC)
	ev := &TradeEvent{
		AccountID:  "acc-1",
		TradeID:    "tr-1",
		OrderID:    "order-1",
		Comment:    "robot-1:pos-1:BUY",
		Symbol:     "CRU6@RTSX",
		Side:       v1.Side_SIDE_BUY,
		Price:      123.45,
		Size:       decimal.NewFromFloat(2.5),
		TransactAt: ts,
	}

	require.NotNil(t, ev)
	assert.Equal(t, "acc-1", ev.AccountID)
	assert.Equal(t, "tr-1", ev.TradeID)
	assert.Equal(t, "order-1", ev.OrderID)
	assert.Equal(t, "robot-1:pos-1:BUY", ev.Comment)
	assert.Equal(t, "CRU6@RTSX", ev.Symbol)
	assert.Equal(t, v1.Side_SIDE_BUY, ev.Side)
	assert.Equal(t, 123.45, ev.Price, "цена — float, не через decimal")
	assert.True(t, ev.Size.Equal(decimal.NewFromFloat(2.5)), "дробный размер сохранён без потери (§10)")
	assert.Equal(t, ts, ev.TransactAt)
}

// TestTradeEvent_SizeZero_DecimalCorrect — размер по умолчанию — число, а не nil-указатель (трейд-лента
// на decimal-арифметике не должна натыкаться на cmp с nil).
func TestTradeEvent_SizeZero_DecimalCorrect(t *testing.T) {
	ev := &TradeEvent{TradeID: "tr-2", Size: decimal.Zero}
	require.NotNil(t, ev)
	assert.True(t, ev.Size.Equal(decimal.Zero))
	assert.Equal(t, "0", ev.Size.String())
}
