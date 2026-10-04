package order_stream

import (
	"bytes"
	"context"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"testing"

	orders_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConvertOrderState_CarriesBothIDs — t-42 (баг №2, task-1.3, AC-HAPPY.1): convertOrderState кладёт
// в событие и OrderId, и ExecId заявки (связка OrderId/ExecId), чтобы падение атрибуции по любому
// ключу находило локальную заявку (записанную под OrderId или ExecId).
func TestConvertOrderState_CarriesBothIDs(t *testing.T) {
	ev := convertOrderState("acc-1", &orders_service.OrderState{
		OrderId: "order-1",
		ExecId:  "exec-1",
	})
	require.NotNil(t, ev)
	assert.Equal(t, "acc-1", ev.AccountID)
	assert.Equal(t, "order-1", ev.OrderID)
	assert.Equal(t, "exec-1", ev.ExecID)

	// Событие без ExecId — поле пустое (не паника), OrderId по-прежнему несётся.
	ev2 := convertOrderState("acc-1", &orders_service.OrderState{OrderId: "order-2"})
	require.NotNil(t, ev2)
	assert.Equal(t, "order-2", ev2.OrderID)
	assert.Empty(t, ev2.ExecID)
}

func TestT63OrderPayloadScope(t *testing.T) {
	t.Run("matching embedded order", func(t *testing.T) {
		ev, err := validateAndConvertOrderState("account-a", &orders_service.OrderState{
			OrderId: "order-a", Order: &orders_service.Order{AccountId: "account-a"},
		})
		require.NoError(t, err)
		require.Equal(t, "account-a", ev.AccountID)
	})
	for _, payload := range []string{"", "account-b"} {
		t.Run("refuse_"+payload, func(t *testing.T) {
			ev, err := validateAndConvertOrderState("account-a", &orders_service.OrderState{
				OrderId: "order-b", Order: &orders_service.Order{AccountId: payload},
			})
			require.Error(t, err)
			require.Nil(t, ev)
		})
	}
	t.Run("account-less protocol form inherits subscription", func(t *testing.T) {
		ev, err := validateAndConvertOrderState("account-a", &orders_service.OrderState{OrderId: "state-only"})
		require.NoError(t, err)
		require.Equal(t, "account-a", ev.AccountID)
	})
}

func TestT63R11LiveOrderScope(t *testing.T) {
	t.Run("AC_SEC_001", func(t *testing.T) {
		for _, account := range []string{"", "B", "A"} {
			t.Run("payload_"+account, func(t *testing.T) {
				var logs bytes.Buffer
				core := zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&logs), zap.WarnLevel)
				adapter := NewRealOrderStreaming(nil, zap.New(core))
				out := make(chan *events.OrderStateEvent, 1)
				callback := adapter.eventCallback(context.Background(), "A", out)
				callback(&orders_service.OrderState{OrderId: "O", Order: &orders_service.Order{AccountId: account}})
				if account != "A" {
					require.Empty(t, out)
					require.Equal(t, 1, bytes.Count(logs.Bytes(), []byte("\n")))
					require.Contains(t, logs.String(), "account mismatch")
				} else {
					require.Len(t, out, 1)
					ev := <-out
					require.Equal(t, "A", ev.AccountID)
					require.Zero(t, logs.Len())
				}
			})
		}

	})
}
func TestT63R11AccountlessGeneration(t *testing.T) {
	t.Run("AC_SEC_002", func(t *testing.T) {
		ctx := context.Background()
		out := make(chan *events.OrderStateEvent, 3)
		first := NewRealOrderStreaming(nil, zap.NewNop()).eventCallback(ctx, "A", out)
		second := NewRealOrderStreaming(nil, zap.NewNop()).eventCallback(ctx, "A", out)
		// Два разных transport adapters одной проверенной подписки; callback не принимает произвольный account.
		for _, callback := range []func(*orders_service.OrderState){first, second} {
			callback(&orders_service.OrderState{OrderId: "state-only"})
			ev := <-out
			require.Equal(t, "A", ev.AccountID)
		}
		separate := NewRealOrderStreaming(nil, zap.NewNop()).eventCallback(ctx, "B", out)
		separate(&orders_service.OrderState{OrderId: "B-only"})
		require.Equal(t, "B", (<-out).AccountID)
		first(&orders_service.OrderState{OrderId: "still-A"})
		require.Equal(t, "A", (<-out).AccountID)

	})
}
