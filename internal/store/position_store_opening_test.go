package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Интеграционные тесты персистентного транзиента opening (t-32) в store (finam_positions /
// position_events): MarkOpening из draft (идемпотентен, недопустимый from), MarkOpen/MarkFailed
// из расширенных fromStatuses, ClosePosition из opening — ошибка. Запуск: нужен TEST_DATABASE_URL
// (как robot_infra_store_test.go); хелперы setupRobotInfraTestDB/insertRobot/strPtr — из этого пакета.

// TestPositionStore_MarkOpeningIdempotentAndInvalid — draft→opening идемпотентен (повторный вызов —
// no-op без дубля аудита); из не-draft — ошибка.
func TestPositionStore_MarkOpeningIdempotentAndInvalid(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-opening-idem")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, pos))

	require.NoError(t, positions.MarkOpening(ctx, pos.ID, "o1"))
	require.NoError(t, positions.MarkOpening(ctx, pos.ID, "o1"), "повторный MarkOpening — идемпотентен (AC-EDGE.10)")

	op, err := positions.GetPositionByID(ctx, pos.ID)
	require.NoError(t, err)
	require.NotNil(t, op)
	assert.Equal(t, PositionStatusOpening, op.Status)
	require.NotNil(t, op.OpenOrderID)
	assert.Equal(t, "o1", *op.OpenOrderID)

	events, err := positions.GetPositionEventsByPositionID(ctx, pos.ID)
	require.NoError(t, err)
	require.Len(t, events, 2, "создание + opening; повторный no-op не пишет аудит")

	// Из non-draft (open) MarkOpening — недопустим.
	require.NoError(t, positions.MarkOpen(ctx, pos.ID, "o2", time.Now().UTC()))
	err = positions.MarkOpening(ctx, pos.ID, "o3")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPositionInvalidTransition, "MarkOpening только из draft")
}

// TestPositionStore_MarkOpenFromOpening — opening → open разрешён (single-author, t-32): подтверждённая
// open из персистентного транзиента открытия.
func TestPositionStore_MarkOpenFromOpening(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-opening-open")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, pos))
	require.NoError(t, positions.MarkOpening(ctx, pos.ID, "") )

	require.NoError(t, positions.MarkOpen(ctx, pos.ID, "o1", time.Now().UTC()))

	op, err := positions.GetPositionByID(ctx, pos.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusOpen, op.Status)
}

// TestPositionStore_MarkFailedFromOpening — opening → failed разрешён (t-32): открывающая заявка
// отклонена, транзиент откатывается в failed.
func TestPositionStore_MarkFailedFromOpening(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-opening-fail")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, pos))
	require.NoError(t, positions.MarkOpening(ctx, pos.ID, "o1"))

	require.NoError(t, positions.MarkFailed(ctx, pos.ID, "order-rejected"))

	op, err := positions.GetPositionByID(ctx, pos.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusFailed, op.Status)
}

// TestPositionStore_ClosePositionFromOpeningError — ClosePosition НЕ из opening (AC-EDGE-OPEN.3):
// opening закрывается только через open (single-author), прямой близ по opening — ошибка.
func TestPositionStore_ClosePositionFromOpeningError(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-opening-close")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, pos))
	require.NoError(t, positions.MarkOpening(ctx, pos.ID, "o1"))

	err := positions.ClosePosition(ctx, pos.ID, "c1", time.Now().UTC(),)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPositionInvalidTransition, "ClosePosition из opening недопустима (AC-EDGE-OPEN.3)")
}
