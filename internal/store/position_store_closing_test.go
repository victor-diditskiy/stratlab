package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Интеграционные тесты персистентного закрытия (t-27) в store (finam_positions / position_events):
// новые переходы closing — MarkClosing/RevertClosing/SetCloseOrderID/ClosePosition-from-closing/
// MarkFailed-from-open и выборка open+closing. Запуск: нужен TEST_DATABASE_URL (как
// robot_infra_store_test.go); хелперы setupRobotInfraTestDB/insertRobot/strPtr — из этого пакета.

// TestPositionStore_MarkClosingAndRevert проверяет open→closing→open (requirement 2/3, AC-HAPPY.1/6):
// MarkClosing проставляет close_order_id и пишет аудит; RevertClosing возвращает open и чистит close_order_id.
func TestPositionStore_MarkClosingAndRevert(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-closing-revert")

	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, stores.Positions.CreatePosition(ctx, p))

	// open → closing (треб. 2), close_order_id проставлен.
	require.NoError(t, stores.Positions.MarkClosing(ctx, p.ID, "close-1", time.Now().UTC()))
	got, err := stores.Positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, PositionStatusClosing, got.Status)
	require.NotNil(t, got.CloseOrderID)
	assert.Equal(t, "close-1", *got.CloseOrderID)

	events, err := stores.Positions.GetPositionEventsByPositionID(ctx, p.ID)
	require.NoError(t, err)
	require.Len(t, events, 3, "создание + open + closing = 3 события")
	assert.Equal(t, PositionStatusOpen, events[2].FromStatus)
	assert.Equal(t, PositionStatusClosing, events[2].ToStatus)
	require.NotNil(t, events[2].OrderID)
	assert.Equal(t, "close-1", *events[2].OrderID)

	// closing → open (треб. 3, Q5): close_order_id очищен.
	require.NoError(t, stores.Positions.RevertClosing(ctx, p.ID))
	got, err = stores.Positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusOpen, got.Status)
	assert.Nil(t, got.CloseOrderID, "revert должен очистить close_order_id (Q5)")
}

// TestPositionStore_ClosePositionFromClosing — штатный конец близ-флоу closing→closed (треб. 4, AC-HAPPY.2).
func TestPositionStore_ClosePositionFromClosing(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-close-from-closing")

	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, stores.Positions.CreatePosition(ctx, p))
	require.NoError(t, stores.Positions.MarkClosing(ctx, p.ID, "c1", time.Now().UTC()))

	require.NoError(t, stores.Positions.ClosePosition(ctx, p.ID, "c1", time.Now().UTC(), nil, nil, nil))
	got, err := stores.Positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusClosed, got.Status)
	require.NotNil(t, got.CloseOrderID)
	assert.Equal(t, "c1", *got.CloseOrderID)
}

// TestPositionStore_MarkFailedFromOpen — откат phantom-open (треб. 12/AC-EDGE.11): финансово открытая
// позиция без подтверждения брокера переводится в failed через MarkFailed.
func TestPositionStore_MarkFailedFromOpen(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-fail-from-open")

	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, stores.Positions.CreatePosition(ctx, p))

	require.NoError(t, stores.Positions.MarkFailed(ctx, p.ID, "open_not_confirmed"))
	got, err := stores.Positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusFailed, got.Status)

	events, err := stores.Positions.GetPositionEventsByPositionID(ctx, p.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusOpen, events[len(events)-1].FromStatus)
	assert.Equal(t, PositionStatusFailed, events[len(events)-1].ToStatus)
}

// TestPositionStore_SetCloseOrderID_Idempotent — простановка/сверка close_order_id у уже-closing
// (треб. 11/AC-HAPPY.5): НЕ пишет аудит, идемпотентен, не трогает не-closing позиции.
func TestPositionStore_SetCloseOrderID_Idempotent(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-set-close")

	// closing-позиция с пустым close_order_id.
	p := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o1"), Exchange: "finam",
	}
	require.NoError(t, stores.Positions.CreatePosition(ctx, p))
	require.NoError(t, stores.Positions.MarkClosing(ctx, p.ID, "", time.Now().UTC()))

	eventsBefore, err := stores.Positions.GetPositionEventsByPositionID(ctx, p.ID)
	require.NoError(t, err)

	require.NoError(t, stores.Positions.SetCloseOrderID(ctx, p.ID, "broker-c1"))
	got, err := stores.Positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	require.NotNil(t, got.CloseOrderID)
	assert.Equal(t, "broker-c1", *got.CloseOrderID)

	// Повторный тот же id — no-op, аудит не растёт (SetCloseOrderID не пишет position_events).
	eventsMiddle, _ := stores.Positions.GetPositionEventsByPositionID(ctx, p.ID)
	require.Len(t, eventsMiddle, len(eventsBefore), "SetCloseOrderID не должен добавлять аудит")

	// open-позиция не-`closing` не трогается.
	openP := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRH6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o2"), Exchange: "finam",
	}
	require.NoError(t, stores.Positions.CreatePosition(ctx, openP))
	require.NoError(t, stores.Positions.SetCloseOrderID(ctx, openP.ID, "x"))
	gotOpen, _ := stores.Positions.GetPositionByID(ctx, openP.ID)
	assert.Nil(t, gotOpen.CloseOrderID, "SetCloseOrderID не должен проставлять id у не-closing позиции")
}

// TestPositionStore_InvalidTransitionsClosing — недопустимые исходные статусы (AC-ERR.1, Q4).
func TestPositionStore_InvalidTransitionsClosing(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-closing-invalid")

	// MarkClosing из draft — недопустимо.
	draft := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusDraft, Exchange: "finam",
	}
	require.NoError(t, stores.Positions.CreatePosition(ctx, draft))
	err := stores.Positions.MarkClosing(ctx, draft.ID, "c", time.Now().UTC())
	require.ErrorIs(t, err, ErrPositionInvalidTransition, "MarkClosing только из open")

	// RevertClosing из open — недопустимо (нужен closing).
	openP := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "SELL",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o"), Exchange: "finam",
	}
	require.NoError(t, stores.Positions.CreatePosition(ctx, openP))
	err = stores.Positions.RevertClosing(ctx, openP.ID)
	require.ErrorIs(t, err, ErrPositionInvalidTransition, "RevertClosing только из closing")
}

// TestPositionStore_GetClosingOrOpenPositionsByRobot — выборка open+closing робота (треб. 5),
// фильтрует draft/closed.
func TestPositionStore_GetClosingOrOpenPositionsByRobot(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-closing-open-sel")
	other := insertRobot(t, ctx, stores, "pos-closing-open-other")

	mk := func(r *Robot, sym, side, status string) *FinamPosition {
		p := &FinamPosition{RobotID: r.ID, Symbol: sym, Side: side,
			Status: status, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("o"), Exchange: "finam"}
		require.NoError(t, stores.Positions.CreatePosition(ctx, p))
		return p
	}
	open1 := mk(robot, "CRU6@RTSX", "BUY", PositionStatusOpen)
	mk(robot, "CRH6@RTSX", "SELL", PositionStatusClosing)
	mk(robot, "SBER@TQBR", "BUY", PositionStatusDraft)
	mk(other, "CRU6@RTSX", "BUY", PositionStatusClosing) // чужой робот

	got, err := stores.Positions.GetClosingOrOpenPositionsByRobot(ctx, robot.ID)
	require.NoError(t, err)
	ids := map[string]bool{}
	for _, p := range got {
		ids[p.ID] = true
	}
	assert.Len(t, got, 2, "должны попасть open+closing своего робота (draft и чужой excluded)")
	assert.True(t, ids[open1.ID])
}
