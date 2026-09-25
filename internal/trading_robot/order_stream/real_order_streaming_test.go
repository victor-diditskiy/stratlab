package order_stream

import (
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
