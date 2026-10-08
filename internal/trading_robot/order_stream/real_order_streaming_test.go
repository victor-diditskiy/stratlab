package order_stream

import (
	"bytes"
	"context"
	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"testing"

	orders_service "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
)

// TestConvertOrderState_CarriesOrderIDAndRawOperationExecID проверяет, что конвертер сохраняет OrderId
// для order identity и raw ExecId конкретной операции только как диагностический контекст.
func TestConvertOrderState_CarriesOrderIDAndRawOperationExecID(t *testing.T) {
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

func TestT58LiveInvalidFilledQuantityEmitsTypedFailureOnly(t *testing.T) {
	for _, value := range []string{"malformed", "-0.5", "1e131072"} {
		t.Run(value, func(t *testing.T) {
			out := make(chan *events.OrderStateEvent, 1)
			callback := NewRealOrderStreaming(nil, zap.NewNop()).eventCallback(context.Background(), "account-a", out)
			callback(&orders_service.OrderState{OrderId: "order-a", ExecId: "exec-a",
				ExecutedQuantity: &decimalpb.Decimal{Value: value}})

			require.Len(t, out, 1)
			event := <-out
			require.NotNil(t, event.QuantityFailure)
			require.False(t, event.FilledQuantity.Present)
			require.Equal(t, "account-a", event.QuantityFailure.AccountID)
			require.Equal(t, "live_order_stream", event.QuantityFailure.Source)
			require.Equal(t, "order-a", event.QuantityFailure.OrderID)
			require.Equal(t, "exec-a", event.QuantityFailure.ExecID)
			var failure *types.QuantityFailure
			require.ErrorAs(t, event.QuantityFailure, &failure)
		})
	}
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
