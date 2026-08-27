package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	_ "github.com/lib/pq"
)

// setupRobotInfraTestDB подключает integration-тесты к реальной тестовой БД.
// Скипается в short mode и при отсутствии TEST_DATABASE_URL.
func setupRobotInfraTestDB(t *testing.T) (*sql.DB, func()) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")
	require.NoError(t, db.Ping(), "Failed to ping test database")

	cleanup := func() {
		_, _ = db.Exec("DELETE FROM robots") // каскадно удаляет runs/positions/orders
		db.Close()
	}
	return db, cleanup
}

// insertRobot хелпер создаёт робота напрямую в БД для зависимых сценариев.
func insertRobot(t *testing.T, ctx context.Context, stores *Store, name string) *Robot {
	robot, err := stores.Robots.CreateOrGetByName(ctx, &Robot{
		Name:         name,
		StrategyType: "FuturesUniversalClassic",
		Symbol:       "CRU6@RTSX",
		Exchange:     "finam",
		Status:       RobotStatusRunning,
		Config:       json.RawMessage(`{"version":"1"}`),
	})
	require.NoError(t, err, "failed to create robot")
	require.NotNil(t, robot)
	return robot
}

func TestRobotStore_RegisterSelfAndReuse(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()

	// Первый запуск — саморегистрация (AC-HAPPY.1)
	robot, err := stores.Robots.CreateOrGetByName(ctx, &Robot{
		Name:         "robot-a",
		StrategyType: "FuturesUniversalClassic",
		Symbol:       "CRU6@RTSX",
		Exchange:     "finam",
		Status:       RobotStatusRunning,
		Config:       json.RawMessage(`{"version":"1"}`),
	})
	require.NoError(t, err)
	require.NotNil(t, robot)
	assert.Equal(t, "robot-a", robot.Name)
	assert.Equal(t, RobotStatusRunning, robot.Status)
	assert.Equal(t, "CRU6@RTSX", robot.Symbol)

	// Повторный запуск с тем же name — без дубликата (AC-HAPPY.2, AC-ERR.2)
	again, err := stores.Robots.CreateOrGetByName(ctx, &Robot{
		Name:         "robot-a",
		StrategyType: "FuturesUniversalClassic",
		Symbol:       "CRU6@RTSX",
		Exchange:     "finam",
		Status:       RobotStatusRunning,
		Config:       json.RawMessage(`{"version":"2"}`),
	})
	require.NoError(t, err)
	assert.Equal(t, robot.ID, again.ID, "повторный запуск должен переиспользовать ту же запись")

	all, err := stores.Robots.List(ctx)
	require.NoError(t, err)
	count := 0
	for _, r := range all {
		if r.Name == "robot-a" {
			count++
		}
	}
	assert.Equal(t, 1, count, "должна остаться ровно одна запись по name")

	// Обновление статуса (R1.3)
	err = stores.Robots.UpdateStatus(ctx, robot.ID, RobotStatusError, strPtr("boom"))
	require.NoError(t, err)
	byID, err := stores.Robots.GetByID(ctx, robot.ID)
	require.NoError(t, err)
	require.NotNil(t, byID)
	assert.Equal(t, RobotStatusError, byID.Status)
	require.NotNil(t, byID.LastError)
	assert.Equal(t, "boom", *byID.LastError)
}

func TestRobotStore_GetByNameMissing(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()

	got, err := stores.Robots.GetByName(ctx, "нет-такого")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestRobotRunStore_Lifecycle(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "run-robot")

	// Создание запуска (AC-HAPPY.4)
	run := &RobotRun{
		RobotID:   robot.ID,
		Status:    RobotRunStarted,
		StartedAt: time.Now().UTC(),
	}
	err := stores.Runs.CreateRun(ctx, run)
	require.NoError(t, err)
	require.NotEmpty(t, run.ID)

	got, err := stores.Runs.GetRunByID(ctx, run.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, RobotRunStarted, got.Status)

	// Переход в running
	err = stores.Runs.MarkRunRunning(ctx, run.ID)
	require.NoError(t, err)

	// Штатная остановка (AC-HAPPY.5): статус stopped, баланс/PnL недоступны (NULL)
	finishedAt := time.Now().UTC()
	err = stores.Runs.FinishRun(ctx, run.ID, RobotRunStopped, strPtr("stop"), nil, finishedAt)
	require.NoError(t, err)

	final, err := stores.Runs.GetRunByID(ctx, run.ID)
	require.NoError(t, err)
	assert.Equal(t, RobotRunStopped, final.Status)
	require.NotNil(t, final.FinishedAt)
	assert.Nil(t, final.InitialBalance)

	// Зависший running-запуск закрывается при новом старте (AC-EDGE.4)
	stuck := &RobotRun{RobotID: robot.ID, Status: RobotRunRunning, StartedAt: time.Now().UTC()}
	require.NoError(t, stores.Runs.CreateRun(ctx, stuck))
	n, err := stores.Runs.CloseStuckRuns(ctx, robot.ID, time.Now().UTC())
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)

	stuckFinal, err := stores.Runs.GetRunByID(ctx, stuck.ID)
	require.NoError(t, err)
	assert.Equal(t, RobotRunCrashed, stuckFinal.Status)
}

func TestPositionStore_OpenCloseAndRecovery(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-robot")

	// Открытие позиции (AC-HAPPY.7)
	pos := &FinamPosition{
		RobotID:     robot.ID,
		Symbol:      "CRU6@RTSX",
		Side:        "BUY",
		IsOpen:      true,
		OpenedAt:    time.Now().UTC(),
		OpenOrderID: strPtr("order-1"),
		Exchange:    "finam",
	}
	err := stores.Positions.CreatePosition(ctx, pos)
	require.NoError(t, err)
	require.NotEmpty(t, pos.ID)

	// Восстановление открытых позиций (AC-HAPPY.10/14)
	open, err := stores.Positions.GetOpenPositionsByRobot(ctx, robot.ID)
	require.NoError(t, err)
	require.Len(t, open, 1)
	assert.True(t, open[0].IsOpen)
	assert.Equal(t, "BUY", open[0].Side)

	// Закрытие позиции с недоступными данными (цена/комиссия/PnL = NULL на реальном пути, AC-HAPPY.8)
	closePrice := decimal.NewFromFloat(100.5)
	commission := decimal.NewFromFloat(1.2)
	pnl := decimal.NewFromFloat(50.0)
	err = stores.Positions.ClosePosition(ctx, pos.ID, "order-2", time.Now().UTC(), &closePrice, &commission, &pnl)
	require.NoError(t, err)

	closed, err := stores.Positions.GetPositionByID(ctx, pos.ID)
	require.NoError(t, err)
	require.NotNil(t, closed)
	assert.False(t, closed.IsOpen)
	assert.Equal(t, "BUY", closed.Side)
	require.NotNil(t, closed.CloseOrderID)
	assert.Equal(t, "order-2", *closed.CloseOrderID)
	require.NotNil(t, closed.ClosePrice)
	assert.True(t, closePrice.Equal(*closed.ClosePrice))

	// После закрытия открытых позиций для восстановления нет (AC-EDGE.1)
	open, err = stores.Positions.GetOpenPositionsByRobot(ctx, robot.ID)
	require.NoError(t, err)
	assert.Len(t, open, 0)
}

func TestPositionStore_CloseKeepsNullOnRealPath(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-null")

	// Открытие без заданных полей
	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "SELL", OpenedAt: time.Now().UTC(), Exchange: "finam"}
	require.NoError(t, stores.Positions.CreatePosition(ctx, pos))

	// Закрытие с NULL-данными (реальный путь)
	err := stores.Positions.ClosePosition(ctx, pos.ID, "order-9", time.Now().UTC(), nil, nil, nil)
	require.NoError(t, err)

	closed, err := stores.Positions.GetPositionByID(ctx, pos.ID)
	require.NoError(t, err)
	assert.False(t, closed.IsOpen)
	assert.Nil(t, closed.ClosePrice)
	assert.Nil(t, closed.Commission)
	assert.Nil(t, closed.Pnl)
}

func TestOrderStore_IdempotentByOrderID(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "ord-robot")

	o := &FinamOrder{
		OrderID:        "exchange-order-1",
		RobotID:        &robot.ID,
		Symbol:         "CRU6@RTSX",
		Side:           "BUY",
		Status:         strPtr("NEW"),
		Quantity:       1,
		FilledQuantity: 1,
	}
	ok, err := stores.Orders.CreateOrder(ctx, o)
	require.NoError(t, err)
	assert.True(t, ok, "первая вставка должна пройти")
	require.NotEmpty(t, o.ID)

	// Повторная доставка того же ордера — без дубликата (AC-EDGE.5)
	dup := &FinamOrder{
		OrderID:        "exchange-order-1",
		Symbol:         "CRU6@RTSX",
		Side:           "BUY",
		Status:         strPtr("NEW"),
		Quantity:       1,
		FilledQuantity: 1,
	}
	ok, err = stores.Orders.CreateOrder(ctx, dup)
	require.NoError(t, err)
	assert.False(t, ok, "повторная вставка должна быть подавлена уникальным ключом")

	got, err := stores.Orders.GetOrderByID(ctx, "exchange-order-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, o.ID, got.ID, "должна сохраниться ровно одна запись")
}

func strPtr(s string) *string { return &s }
