package store

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Интеграционные тесты write-through filled_quantity (t-32, task-2.3): монотонное обновление
// исполненного объёма заявки по order_id. Запуск: нужен TEST_DATABASE_URL (как robot_infra_store_test.go).

// TestOrderStore_UpdateOrderFilledQuantity_MonotoneAndIdempotent — filled_quantity обновляется
// монотонно (растёт), повторная/более-старая строка fill не откатывает объём (AC-EDGE-STREAM.2,
// AC-EDGE-CLOSE.1); несуществующий order_id — no-op без ошибки.
func TestOrderStore_UpdateOrderFilledQuantity_MonotoneAndIdempotent(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	orders := NewOrderStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "ord-filled")

	o := &FinamOrder{
		OrderID:        "exchange-fill-1",
		RobotID:        &robot.ID,
		Symbol:         "CRU6@RTSX",
		Side:           "BUY",
		Status:         strPtr("NEW"),
		Quantity:       decimal.NewFromInt(5),
		FilledQuantity: decimal.NewFromInt(1),
	}
	ok, err := orders.CreateOrder(ctx, testAccountID(t), o)
	require.NoError(t, err)
	assert.True(t, ok)

	// Частичный fill: монотонный рост 1 → 3.
	require.NoError(t, orders.UpdateOrderFilledQuantity(ctx, testAccountID(t), o.OrderID, "", decimal.NewFromInt(3)))
	got, err := orders.GetOrderByID(ctx, testAccountID(t), o.OrderID, "")
	require.NoError(t, err)
	assert.True(t, got.FilledQuantity.Equal(decimal.NewFromInt(3)))

	// Идемпотентность: повторного того же значения — no-op.
	require.NoError(t, orders.UpdateOrderFilledQuantity(ctx, testAccountID(t), o.OrderID, "", decimal.NewFromInt(3)))
	got, err = orders.GetOrderByID(ctx, testAccountID(t), o.OrderID, "")
	require.NoError(t, err)
	assert.True(t, got.FilledQuantity.Equal(decimal.NewFromInt(3)))

	// Монотонность: более-старая/меньшая строка fill НЕ откатывает объём назад.
	require.NoError(t, orders.UpdateOrderFilledQuantity(ctx, testAccountID(t), o.OrderID, "", decimal.NewFromInt(2)))
	got, err = orders.GetOrderByID(ctx, testAccountID(t), o.OrderID, "")
	require.NoError(t, err)
	assert.True(t, got.FilledQuantity.Equal(decimal.NewFromInt(3)), "меньшее значение не откатывает filled (монотонность)")

	// Несуществующий order_id — no-op (без ошибки).
	require.NoError(t, orders.UpdateOrderFilledQuantity(ctx, testAccountID(t), "exchange-missing", "", decimal.NewFromInt(5)))
}
