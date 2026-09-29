package store

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Интеграционные тесты двойного ключа заявки OrderId/ExecId (t-42, баг №2, task-1.1/1.2):
// колонка exec_id присутствует, CreateOrder сохраняет оба id, UNIQUE(order_id) цел,
// повторный CreateOrder идемпотентен. Запуск: нужен TEST_DATABASE_URL (как robot_infra_store_test.go).

// TestOrderStore_CreateOrder_StoresBothIDs — заявка сохраняется с непустым order_id и exec_id
// (AC-HAPPY.2); повторный CreateOrder с тем же order_id не плодит дубль (AC-ERR.3).
func TestOrderStore_CreateOrder_StoresBothIDs(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	orders := NewOrderStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "dual-key")

	o := &FinamOrder{
		OrderID:        "dual-order-1",
		ExecID:         "dual-exec-1",
		RobotID:        &robot.ID,
		Symbol:         "CRU6@RTSX",
		Side:           "BUY",
		Status:         strPtr("NEW"),
		Quantity:       decimal.NewFromInt(5),
		FilledQuantity: decimal.Zero,
	}
	ok, err := orders.CreateOrder(ctx, o)
	require.NoError(t, err)
	assert.True(t, ok)

	got, err := orders.GetOrderByID(ctx, o.OrderID, "")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "dual-exec-1", got.ExecID, "exec_id сохранён в записи")
	assert.Equal(t, "dual-order-1", got.OrderID)

	// UNIQUE(order_id): повторный CreateOrder с тем же order_id — ok=false, без дубля (AC-ERR.3).
	dup := &FinamOrder{
		OrderID: "dual-order-1",
		ExecID:  "dual-exec-1",
		RobotID: &robot.ID,
		Symbol:  "CRU6@RTSX",
		Side:    "BUY",
	}
	ok, err = orders.CreateOrder(ctx, dup)
	require.NoError(t, err)
	assert.False(t, ok, "повторный order_id не создаёт дубль")
}

// TestOrderStore_GetOrderByID_MatchesEitherID — т-42 баг №2, AC-HAPPY.1/3/4: заявка сохранена под
// ExecId (persist-фолбэк на размещении, когда OrderId ещё пуст), а событие стрима несёт связку
// OrderId+ExecId. Матч по ExecId события против order_id записи находит заявку (AC-HAPPY.1);
// отсутствующий exec_id в записи дописывается (связка, AC-HAPPY.3); write-through fill по связке
// нашёл и монотонно обновил запись (AC-HAPPY.4).
func TestOrderStore_GetOrderByID_MatchesEitherID(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	orders := NewOrderStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "dual-match")

	// Запись сохранена под ExecId (order_id = ExecId), exec_id пуст (историческая/фолбэк-запись).
	o := &FinamOrder{
		OrderID:  "exec-fallback-1",
		RobotID:  &robot.ID,
		Symbol:   "CRU6@RTSX",
		Side:     "BUY",
		Quantity: decimal.NewFromInt(5),
	}
	ok, err := orders.CreateOrder(ctx, o)
	require.NoError(t, err)
	assert.True(t, ok)

	// Событие несёт OrderId (настоящий) и ExecID — матч по ExecId события против order_id записи.
	got, err := orders.GetOrderByID(ctx, "real-order-1", "exec-fallback-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "exec-fallback-1", got.OrderID, "заявка под ExecId найдена по ExecId события (AC-HAPPY.1)")

	// Связка дописана (AC-HAPPY.3): exec_id в записи заполнен из события.
	got, err = orders.GetOrderByID(ctx, "exec-fallback-1", "")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "exec-fallback-1", got.ExecID, "exec_id дописан из события")

	// Write-through fill по связке обоих id события (AC-HAPPY.4) — запись найдена и монотонно обновлена.
	require.NoError(t, orders.UpdateOrderFilledQuantity(ctx, "real-order-1", "exec-fallback-1", decimal.NewFromInt(3)))
	got, err = orders.GetOrderByID(ctx, "exec-fallback-1", "")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.True(t, got.FilledQuantity.Equal(decimal.NewFromInt(3)), "write-through по обоим ключам обновил объём")
}

// TestOrderStore_CreateOrder_EmptyExecID — exec_id nullable: заявка без ExecId сохраняется
// корректно (Историческая/легарси-запись; AC-EDGE.2 — NULL без backfill).
func TestOrderStore_CreateOrder_EmptyExecID(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	orders := NewOrderStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "dual-key-null")

	o := &FinamOrder{
		OrderID: "null-exec-order",
		RobotID: &robot.ID,
		Symbol:  "CRU6@RTSX",
		Side:    "BUY",
	}
	ok, err := orders.CreateOrder(ctx, o)
	require.NoError(t, err)
	assert.True(t, ok)

	got, err := orders.GetOrderByID(ctx, o.OrderID, "")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Empty(t, got.ExecID, "без ExecId — exec_id пуст (NULL)")
}
