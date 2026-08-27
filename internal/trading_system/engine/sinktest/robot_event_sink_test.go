// Package sinktest — интеграционные тесты персистентности событий (R3).
// Вынесен в отдельный пакет, чтобы не зависеть от некомпилирующихся WIP-тестов пакета engine.
package sinktest

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/engine"
)

func setupSinkTestDB(t *testing.T) (*store.Store, *sql.DB) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM robots") // каскадно чистит runs/positions/orders
		db.Close()
	})
	st := store.NewStore(db)
	_, _ = db.Exec("DELETE FROM robots")
	return st, db
}

// orderCount возвращает число сохранённых ордеров робота (для проверки идемпотентности).
func orderCount(t *testing.T, db *sql.DB, robotID string) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(
		`SELECT count(*) FROM finam_orders WHERE robot_id = $1`, robotID,
	).Scan(&n))
	return n
}

// TestStoreEventSink_PersistsPositionAndOrders проверяет сквозную персистентность событий
// открытия/закрытия позиции и ордеров в БД с привязкой к роботу/запуску (R3, AC-HAPPY.7/8).
func TestStoreEventSink_PersistsPositionAndOrders(t *testing.T) {
	st, db := setupSinkTestDB(t)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, &store.Robot{
		Name: "sink-robot", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run := &store.RobotRun{RobotID: robot.ID, Status: store.RobotRunStarted, StartedAt: time.Now().UTC()}
	require.NoError(t, st.Runs.CreateRun(ctx, run))

	runID := run.ID
	sink := engine.NewStoreEventSink(st, robot.ID, &runID, "finam", nil)

	const symbol = "CRU6@RTSX"
	openOrder := &orders.Order{Side: v1.Side_SIDE_BUY, Symbol: symbol}
	openState := &orders.OrderState{OrderId: "open-1", Status: orders.OrderStatus_ORDER_STATUS_FILLED}
	closeOrder := &orders.Order{Side: v1.Side_SIDE_SELL, Symbol: symbol}
	closeState := &orders.OrderState{OrderId: "close-1", Status: orders.OrderStatus_ORDER_STATUS_FILLED}

	// Открытие сделки.
	sink.OnOrderPlaced(ctx, engine.OrderPlacedEvent{Symbol: symbol, Side: v1.Side_SIDE_BUY, Order: openOrder, State: openState})
	sink.OnPositionOpened(ctx, engine.PositionOpenedEvent{Symbol: symbol, Side: v1.Side_SIDE_BUY, Order: openOrder, State: openState})

	// Идемпотентность: повторная доставка того же события открытия не создаёт дубликат.
	sink.OnOrderPlaced(ctx, engine.OrderPlacedEvent{Symbol: symbol, Side: v1.Side_SIDE_BUY, Order: openOrder, State: openState})

	// Закрытие сделки.
	sink.OnOrderPlaced(ctx, engine.OrderPlacedEvent{Symbol: symbol, Side: v1.Side_SIDE_SELL, Order: closeOrder, State: closeState})
	sink.OnPositionClosed(ctx, engine.PositionClosedEvent{Symbol: symbol, Side: v1.Side_SIDE_SELL, Order: closeOrder, State: closeState})

	// Ордеров ровно 2, несмотря на повторную доставку открывающего (источник: AC-EDGE.5).
	assert.Equal(t, 2, orderCount(t, db, robot.ID))

	// Позиция ровно одна и закрыта, с привязкой открывающего/закрывающего ордера.
	openPos, err := st.Positions.GetOpenPositionsByRobot(ctx, robot.ID)
	require.NoError(t, err)
	assert.Empty(t, openPos, "закрытая позиция не должна числиться открытой")

	// Проверяем позицию по id, полученному из открывающего ордера.
	openOrderRow, err := st.Orders.GetOrderByID(ctx, "open-1")
	require.NoError(t, err)
	require.NotNil(t, openOrderRow, "открывающий ордер должен быть сохранён")
	require.NotNil(t, openOrderRow.PositionID, "открывающий ордер должен быть связан с позицией")

	pos, err := st.Positions.GetPositionByID(ctx, *openOrderRow.PositionID)
	require.NoError(t, err)
	require.NotNil(t, pos)
	assert.Equal(t, symbol, pos.Symbol)
	assert.Equal(t, "BUY", pos.Side)
	assert.False(t, pos.IsOpen, "позиция должна быть закрыта")
	require.NotNil(t, pos.OpenOrderID, "должен быть открывающий ордер")
	assert.Equal(t, "open-1", *pos.OpenOrderID)
	require.NotNil(t, pos.CloseOrderID, "должен быть закрывающий ордер")
	assert.Equal(t, "close-1", *pos.CloseOrderID)
	assert.Equal(t, robot.ID, pos.RobotID)
	require.NotNil(t, pos.RunID)
	assert.Equal(t, run.ID, *pos.RunID)

	// Закрывающий ордер также связан с той же позицией.
	closeOrderRow, err := st.Orders.GetOrderByID(ctx, "close-1")
	require.NoError(t, err)
	require.NotNil(t, closeOrderRow)
	assert.Equal(t, *openOrderRow.PositionID, *closeOrderRow.PositionID)
}

// TestStoreEventSink_ClosesRestoredPosition проверяет сценарий рестарта: открытая позиция
// восстановлена из БД (не проходила OnPositionOpened в этом процессе), и её закрытие по
// расписанию всё равно применилось к БД (источник истины — БД, фолбэк в sink).
// Регрессия: ранее восстановленная позиция не закрывалась (is_open оставалась TRUE).
func TestStoreEventSink_ClosesRestoredPosition(t *testing.T) {
	st, _ := setupSinkTestDB(t)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, &store.Robot{
		Name: "sink-restored", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run := &store.RobotRun{RobotID: robot.ID, Status: store.RobotRunStarted, StartedAt: time.Now().UTC()}
	require.NoError(t, st.Runs.CreateRun(ctx, run))
	runID := run.ID

	// Открытая позиция уже лежит в БД (как после рестарта) — OnPositionOpened не вызывался.
	openPos := &store.FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		IsOpen: true, OpenedAt: time.Now().UTC(), OpenOrderID: sp("open-1"), Exchange: "finam"}
	require.NoError(t, st.Positions.CreatePosition(ctx, openPos))

	// Создаём sink ЗАНОВО (имитация нового процесса): его память пуста.
	sink := engine.NewStoreEventSink(st, robot.ID, &runID, "finam", nil)

	const symbol = "CRU6@RTSX"
	closeOrder := &orders.Order{Side: v1.Side_SIDE_SELL, Symbol: symbol}
	closeState := &orders.OrderState{OrderId: "close-1", Status: orders.OrderStatus_ORDER_STATUS_FILLED}

	// Закрытие: сначала ордер, затем позиция — как эмитит стратегия.
	sink.OnOrderPlaced(ctx, engine.OrderPlacedEvent{Symbol: symbol, Side: v1.Side_SIDE_SELL, Order: closeOrder, State: closeState})
	sink.OnPositionClosed(ctx, engine.PositionClosedEvent{Symbol: symbol, Side: v1.Side_SIDE_SELL, Order: closeOrder, State: closeState})

	// Нет открытых позиций — восстановленная позиция была закрыта (было: оставалась открытой).
	openAfter, err := st.Positions.GetOpenPositionsByRobot(ctx, robot.ID)
	require.NoError(t, err)
	assert.Empty(t, openAfter, "восстановленная позиция должна быть закрыта по БД-фолбэку")

	pos, err := st.Positions.GetPositionByID(ctx, openPos.ID)
	require.NoError(t, err)
	require.NotNil(t, pos)
	assert.False(t, pos.IsOpen)
	require.NotNil(t, pos.CloseOrderID)
	assert.Equal(t, "close-1", *pos.CloseOrderID, "закрывающий ордер связан")

	// Закрывающий ордер связан с той же позицией (было: PositionID = nil).
	closeOrderRow, err := st.Orders.GetOrderByID(ctx, "close-1")
	require.NoError(t, err)
	require.NotNil(t, closeOrderRow)
	require.NotNil(t, closeOrderRow.PositionID, "закрывающий ордер должен ссылаться на позицию")
	assert.Equal(t, openPos.ID, *closeOrderRow.PositionID)
}

func sp(s string) *string { return &s }
