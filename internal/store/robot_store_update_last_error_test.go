package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRobotStore_UpdateLastError — точечная запись last_error НЕ трогает status (t-37, R6, AC-HAPPY.6/AC-ERR.2).
// В отличие от MarkError (status+last_error), UpdateLastError оставляет status=running, пока робот ретраит
// с желаемым running.
func TestRobotStore_UpdateLastError(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()

	robot := insertRobot(t, ctx, stores, "robot-last-error")
	assert.Equal(t, RobotStatusRunning, robot.Status)

	// До обновления last_error отсутствует.
	byID, err := stores.Robots.GetByID(ctx, t63TestAccountID, robot.ID)
	require.NoError(t, err)
	assert.Nil(t, byID.LastError)

	// UpdateLastError: пишет причину, НЕ меняет status.
	require.NoError(t, stores.Robots.UpdateLastError(ctx, t63TestAccountID, robot.ID, "price history fetch failed"))
	byID, err = stores.Robots.GetByID(ctx, t63TestAccountID, robot.ID)
	require.NoError(t, err)
	require.NotNil(t, byID)
	assert.Equal(t, RobotStatusRunning, byID.Status, "UpdateLastError не должен менять status")
	require.NotNil(t, byID.LastError)
	assert.Equal(t, "price history fetch failed", *byID.LastError)

	// Повторный вызов перезаписывает последнюю причину (status неизменен).
	require.NoError(t, stores.Robots.UpdateLastError(ctx, t63TestAccountID, robot.ID, "newer cause"))
	byID, err = stores.Robots.GetByID(ctx, t63TestAccountID, robot.ID)
	require.NoError(t, err)
	assert.Equal(t, RobotStatusRunning, byID.Status)
	require.NotNil(t, byID.LastError)
	assert.Equal(t, "newer cause", *byID.LastError)
}
