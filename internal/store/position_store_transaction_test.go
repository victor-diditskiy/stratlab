package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestT65_Store_CommittedTransitionCommitErrorReturnsNoOutcome(t *testing.T) {
	commitErr := errors.New("simulated commit failure")
	outcome, err := positionTransitionCommittedOutcome(PositionTransitionResult{
		Kind:     PositionTransitionChanged,
		Position: &FinamPosition{ID: "uncommitted", Status: PositionStatusFailed},
	}, commitErr)
	require.ErrorIs(t, err, commitErr)
	assert.Empty(t, outcome.Kind)
	assert.Nil(t, outcome.Position, "a failed commit must not publish a usable position snapshot")
}

func TestT65_Store_CommittedTransitionRejectsAmbientTransaction(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	tx, err := f.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	command := PositionTransitionCommand{
		PositionID: f.position.ID,
		RobotID:    f.robot.ID,
		Operation:  PositionTransitionMarkFailed,
		Reason:     "ambient guard",
	}
	result, err := s.ApplyPositionCommitted(WithTx(ctx, tx), f.account, command)
	require.ErrorIs(t, err, ErrPositionAmbientTransaction)
	assert.Empty(t, result.Kind)
	assert.Nil(t, result.Position)
	var one int
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT 1`).Scan(&one), "caller transaction remains open and usable")
	assert.Equal(t, 1, one)
}

func TestT65_Store_CommittedTransitionOutcomeAfterCommit(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	closeRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-committed-result")
	command := PositionTransitionCommand{
		PositionID: f.position.ID,
		RobotID:    f.robot.ID,
		Operation:  PositionTransitionMarkClosing,
		OrderRef:   &closeRef,
		At:         time.Unix(1700000012, 0).UTC(),
	}
	result, err := s.ApplyPositionCommitted(ctx, f.account, command)
	require.NoError(t, err)
	require.Equal(t, PositionTransitionChanged, result.Kind)
	require.NotNil(t, result.Position)
	assert.Equal(t, PositionStatusClosing, result.Position.Status)
	assert.Equal(t, &closeRef.IdentityID, result.Position.CloseOrderIdentityID)
	committed, err := s.GetPositionByID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	assert.Equal(t, result.Position, committed, "returned snapshot is the committed authoritative row")

	before := t63TransitionSnapshot(t, f.db, f.account)
	result, err = s.ApplyPositionCommitted(ctx, f.account, command)
	require.NoError(t, err)
	require.Equal(t, PositionTransitionSameEffect, result.Kind)
	require.NotNil(t, result.Position)
	assert.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account), "same-effect outcome does not update audit/timestamps")

	command.Operation = PositionTransitionClose
	command.At = time.Unix(1700000014, 0).UTC()
	result, err = s.ApplyPositionCommitted(ctx, f.account, command)
	require.NoError(t, err)
	require.Equal(t, PositionTransitionChanged, result.Kind)
	require.Equal(t, PositionStatusClosed, result.Position.Status)
	before = t63TransitionSnapshot(t, f.db, f.account)
	result, err = s.ApplyPositionCommitted(ctx, f.account, command)
	require.NoError(t, err)
	require.Equal(t, PositionTransitionTerminalNoop, result.Kind)
	assert.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account), "terminal replay does not add audit or touch updated_at")
}

func TestT65_Store_CommittedTransitionConflictReturnsNoOutcome(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	first := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-committed-conflict-a")
	second := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-committed-conflict-b")
	command := PositionTransitionCommand{
		PositionID: f.position.ID,
		RobotID:    f.robot.ID,
		Operation:  PositionTransitionMarkClosing,
		OrderRef:   &first,
		At:         time.Unix(1700000013, 0).UTC(),
	}
	_, err := s.ApplyPositionCommitted(ctx, f.account, command)
	require.NoError(t, err)
	command.OrderRef = &second
	result, err := s.ApplyPositionCommitted(ctx, f.account, command)
	require.ErrorIs(t, err, ErrPositionTransitionConflict)
	assert.Empty(t, result.Kind)
	assert.Nil(t, result.Position, "failed call must not leak a usable snapshot")
}

func TestT65_Store_CommittedTransitionAcceptOpenResultDoesNotSetTerminalState(t *testing.T) {
	f, s, ref := t63TransitionFixture(t, PositionStatusOpening)
	result, err := s.ApplyPositionCommitted(context.Background(), f.account, PositionTransitionCommand{
		PositionID: f.position.ID,
		RobotID:    f.robot.ID,
		Operation:  PositionTransitionAcceptOpen,
		OrderRef:   &ref,
	})
	require.NoError(t, err)
	require.Equal(t, PositionTransitionChanged, result.Kind, "first accepted open result atomically binds its evidence")
	require.NotNil(t, result.Position)
	assert.Equal(t, &ref.IdentityID, result.Position.OpenOrderIdentityID)
	assert.Equal(t, PositionStatusOpening, result.Position.Status)
	events, err := s.GetPositionEventsByPositionID(context.Background(), f.account, f.position.ID)
	require.NoError(t, err)
	assert.Len(t, events, 1, "evidence binding is not a status/audit transition")

	beforeReplay := t63TransitionSnapshot(t, f.db, f.account)
	result, err = s.ApplyPositionCommitted(context.Background(), f.account, PositionTransitionCommand{
		PositionID: f.position.ID, RobotID: f.robot.ID, Operation: PositionTransitionAcceptOpen, OrderRef: &ref,
	})
	require.NoError(t, err)
	require.Equal(t, PositionTransitionSameEffect, result.Kind)
	assert.Equal(t, beforeReplay, t63TransitionSnapshot(t, f.db, f.account), "same accepted evidence is a true no-op")

	otherRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-accept-open-other")
	result, err = s.ApplyPositionCommitted(context.Background(), f.account, PositionTransitionCommand{
		PositionID: f.position.ID, RobotID: f.robot.ID, Operation: PositionTransitionAcceptOpen, OrderRef: &otherRef,
	})
	require.ErrorIs(t, err, ErrPositionTransitionConflict)
	assert.Empty(t, result.Kind)
	assert.Nil(t, result.Position)
}

func TestT65_Store_CommittedTransitionBindsCloseEvidenceWithoutAudit(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	ref := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-bind-close")
	eventsBefore, err := s.GetPositionEventsByPositionID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	command := PositionTransitionCommand{PositionID: f.position.ID, RobotID: f.robot.ID,
		Operation: PositionTransitionBindClose, OrderRef: &ref}
	result, err := s.ApplyPositionCommitted(ctx, f.account, command)
	require.NoError(t, err)
	require.Equal(t, PositionTransitionChanged, result.Kind)
	require.Equal(t, PositionStatusOpen, result.Position.Status)
	require.Equal(t, &ref.IdentityID, result.Position.CloseOrderIdentityID)
	eventsAfter, err := s.GetPositionEventsByPositionID(ctx, f.account, f.position.ID)
	require.NoError(t, err)
	require.Equal(t, eventsBefore, eventsAfter, "evidence-only binding must not create a status audit")

	result, err = s.ApplyPositionCommitted(ctx, f.account, command)
	require.NoError(t, err)
	require.Equal(t, PositionTransitionSameEffect, result.Kind)
	other := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-bind-close-other")
	command.OrderRef = &other
	result, err = s.ApplyPositionCommitted(ctx, f.account, command)
	require.ErrorIs(t, err, ErrPositionTransitionConflict)
	assert.Empty(t, result.Kind)
	assert.Nil(t, result.Position)
}

func TestT65_Store_CommittedTransitionRevertRequiresExpectedCloseEvidence(t *testing.T) {
	f, s, _ := t63TransitionFixture(t, PositionStatusOpen)
	ctx := context.Background()
	closeRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-revert-expected")
	otherRef := t63PositionRef(t, f.db, s, f.account, f.position.ID, "t65-revert-other")
	_, err := s.ApplyPositionCommitted(ctx, f.account, PositionTransitionCommand{
		PositionID: f.position.ID,
		RobotID:    f.robot.ID,
		Operation:  PositionTransitionMarkClosing,
		OrderRef:   &closeRef,
		At:         time.Unix(1700000015, 0).UTC(),
	})
	require.NoError(t, err)
	before := t63TransitionSnapshot(t, f.db, f.account)
	command := PositionTransitionCommand{
		PositionID:       f.position.ID,
		RobotID:          f.robot.ID,
		Operation:        PositionTransitionRevertClosing,
		ExpectedOrderRef: &otherRef,
	}
	result, err := s.ApplyPositionCommitted(ctx, f.account, command)
	require.ErrorIs(t, err, ErrPositionTransitionConflict)
	assert.Empty(t, result.Kind)
	assert.Equal(t, before, t63TransitionSnapshot(t, f.db, f.account))

	command.ExpectedOrderRef = &closeRef
	result, err = s.ApplyPositionCommitted(ctx, f.account, command)
	require.NoError(t, err)
	require.Equal(t, PositionTransitionChanged, result.Kind)
	assert.Equal(t, PositionStatusOpen, result.Position.Status)
}
