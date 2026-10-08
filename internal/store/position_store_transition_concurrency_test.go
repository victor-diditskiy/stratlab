package store

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestT65_Store_AC_DATA_003(t *testing.T) {
	t65RunCloseRace(t)
	t65RunNonCloseRace(t)
}

func TestT65_Store_AC_CONC_008(t *testing.T) {
	t65RunCloseRace(t)
}

func t65RunCloseRace(t *testing.T) {
	t.Helper()
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	closeRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-close-race")
	tx, err := f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, s.MarkClosingRef(WithTx(ctx, tx), f.account, f.position.ID, closeRef, time.Unix(1700000010, 0).UTC()))

	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		close(started)
		done <- s.ClosePositionRef(ctx, f.account, f.position.ID, closeRef, time.Unix(1700000011, 0).UTC())
	}()
	<-started
	select {
	case err := <-done:
		_ = tx.Rollback()
		t.Fatalf("same-position writer returned before prior transaction released its row lock: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	require.NoError(t, tx.Commit())
	require.NoError(t, <-done)

	position, err := s.GetPositionByID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	require.Equal(t, PositionStatusClosed, position.Status)
	events, err := s.GetPositionEventsByPositionID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	assert.Len(t, events, 3, "create + open→closing + closing→closed; replay adds no event")
	assert.Equal(t, PositionStatusClosing, events[2].FromStatus)
	assert.Equal(t, PositionStatusClosed, events[2].ToStatus)
}

func t65RunNonCloseRace(t *testing.T) {
	t.Helper()
	f, s, _ := t63TransitionFixture(t, PositionStatusOpening)
	ctx := context.Background()
	failTx, err := f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	openRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-open-race")
	require.NoError(t, s.MarkFailed(WithTx(ctx, failTx), f.account, f.position.ID, "terminal failure"))

	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		close(started)
		done <- s.MarkOpenRef(ctx, f.account, f.position.ID, openRef, time.Unix(1700000020, 0).UTC())
	}()
	<-started
	select {
	case err := <-done:
		_ = failTx.Rollback()
		t.Fatalf("competing non-close writer returned before prior transaction released its row lock: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	require.NoError(t, failTx.Commit())
	require.ErrorIs(t, <-done, ErrPositionInvalidTransition, "late open must re-evaluate the committed failed status")

	position, err := s.GetPositionByID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	require.Equal(t, PositionStatusFailed, position.Status)
	events, err := s.GetPositionEventsByPositionID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	assert.Len(t, events, 2, "only create + opening→failed are audited")
	assert.Equal(t, PositionStatusOpening, events[1].FromStatus)
	assert.Equal(t, PositionStatusFailed, events[1].ToStatus)
}

func TestT65_Store_IndependentPositionsSharedParents(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()
	ctx := context.Background()
	stores := NewStore(db)
	positions := NewPositionStore(db)
	accountID := testAccountID(t)
	robot := insertRobot(t, ctx, stores, "t65-shared-parent")
	run, err := stores.Runs.AcquireRun(ctx, accountID, robot.ID, "t65-shared-parent", time.Minute, time.Now().UTC())
	require.NoError(t, err)
	makePosition := func(symbol string) *FinamPosition {
		p := &FinamPosition{RobotID: robot.ID, RunID: &run.ID, Symbol: symbol, Side: "BUY", Status: PositionStatusDraft, Exchange: "test"}
		require.NoError(t, positions.CreatePosition(ctx, accountID, p))
		return p
	}
	first := makePosition("T65A@TEST")
	second := makePosition("T65B@TEST")

	firstTx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.NoError(t, positions.MarkFailed(WithTx(ctx, firstTx), accountID, first.ID, "first"))

	secondStarted := make(chan struct{})
	secondDone := make(chan error, 1)
	go func() {
		close(secondStarted)
		secondDone <- positions.MarkFailed(ctx, accountID, second.ID, "second")
	}()
	<-secondStarted
	select {
	case err := <-secondDone:
		if err != nil {
			_ = firstTx.Rollback()
		}
		require.NoError(t, err, "independent position must finish while first position locks remain held")
	case <-time.After(2 * time.Second):
		_ = firstTx.Rollback()
		err := <-secondDone
		require.NoError(t, err)
		t.Fatal("transition for a second position waited on shared robot/run parents")
	}
	require.NoError(t, firstTx.Commit())

	for _, id := range []string{first.ID, second.ID} {
		position, err := positions.GetPositionByID(ctx, accountID, id)
		require.NoError(t, err)
		require.Equal(t, PositionStatusFailed, position.Status)
	}
}
