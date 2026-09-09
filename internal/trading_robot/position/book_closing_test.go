package position

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// t-27: юнит-тесты closing-флоу книги (fakePositions, без БД).

// TestBook_CloseMarksClosingBeforePlacement — AC-HAPPY.1/треб. 6: на IntentClose позиция в БД
// переводится open→closing ДО возврата request; GetPosition отражает held-closing.
func TestBook_CloseMarksClosingBeforePlacement(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, oc, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)
	require.True(t, oc.Published)

	// В БД позиция уже closing (MarkClosing до размещения).
	stored, err := positions.GetPositionByID(ctx, open.ID)
	require.NoError(t, err)
	require.NotNil(t, stored)
	require.Equal(t, store.PositionStatusClosing, stored.Status, "позиция должна быть closing до размещения близ")

	// GetPosition возвращает held-closing (не nil).
	got := seg.GetPosition(testSymbol)
	require.NotNil(t, got)
	require.Equal(t, store.PositionStatusClosing, got.Status, "AC-HAPPY.3: closing видится held")
}

// TestBook_HeldClosingBlocksOpen — AC-EDGE.6/треб. 9: held-closing блокирует новый open.
func TestBook_HeldClosingBlocksOpen(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	_, oc, err := seg.HandleStrategySignal(ctx, closeSig(uuid.New(), open.ID))
	require.NoError(t, err)
	require.True(t, oc.Published)

	// AC-EDGE.6: «и нет pending» — снимаем pending по символу (как у восстановленной closing-позиции
	// после рестарта), а held-closing в каноне остаётся. Тогда open должен отклоняться по held-гейту.
	seg.segMu.Lock()
	delete(seg.pending, testSymbol)
	seg.segMu.Unlock()

	_, oc2, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc2.Rejected, "второй open за время близ должен отклоняться")
	require.Equal(t, "duplicate_open", oc2.Reason)
}

// TestBook_MarkClosingErrorCriticalWithoutPending — AC-EDGE.7/треб. 6: сбой MarkClosing → критическая
// ошибка, близ не публикуется, pending снят (rollback), повторный близ не отклоняется как in_flight.
func TestBook_MarkClosingErrorCriticalWithoutPending(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	positions.failMarkClose = errors.New("db down")

	_, oc, err := seg.HandleStrategySignal(ctx, closeSig(uuid.New(), open.ID))
	require.Error(t, err, "сбой MarkClosing должен эскалироваться")
	require.False(t, oc.Published, "при сбое MarkClosing близ не публикуется")

	// Позиция осталась open (переход не применён), pending снят → повторный близ валиден.
	stored, _ := positions.GetPositionByID(ctx, open.ID)
	require.Equal(t, store.PositionStatusOpen, stored.Status)
	positions.failMarkClose = nil
	_, oc2, err := seg.HandleStrategySignal(ctx, closeSig(uuid.New(), open.ID))
	require.NoError(t, err)
	require.True(t, oc2.Published, "после rollback pending снят → повторное закрытие валидно")
}

// TestBook_ApplyCloseRevertsToOpenOnFailure — AC-HAPPY.6/треб. 7: отказ близ → RevertClosing (open),
// close_order_id очищен, позиция остаётся в каноне и БД как open.
func TestBook_ApplyCloseRevertsToOpenOnFailure(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)

	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-2", Success: false, Reason: "rejected_by_broker",
	}))

	got := seg.GetPosition(testSymbol)
	require.NotNil(t, got)
	require.Equal(t, store.PositionStatusOpen, got.Status, "после отказа близ позиция снова open")
	require.Nil(t, got.CloseOrderID, "close_order_id очищен (Q5)")

	stored, _ := positions.GetPositionByID(ctx, open.ID)
	require.Equal(t, store.PositionStatusOpen, stored.Status, "в БД тоже open после RevertClosing")
}

// TestBook_ApplyClosePersistErrorCritical — AC-ERR.4: сбой RevertClosing при отказе близ → ошибка
// наверх (эскалация), pending не снят до успешного персиста.
func TestBook_ApplyClosePersistErrorCritical(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)

	positions.failRevertClose = errors.New("db down")
	err = seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, Success: false,
	})
	require.Error(t, err, "сбой персиста RevertClosing должен эскалироваться")
	require.True(t, seg.hasPending(reqClose), "pending не снимается до успешного персиста (AC-ERR.4)")
}

// TestBook_CloseHappyPathClosingToClosed — AC-HAPPY.2/треб. 7: успешный близ доводит closing→closed,
// позиция убирается из канона.
func TestBook_CloseHappyPathClosingToClosed(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)

	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-2", Success: true,
	}))

	require.Nil(t, seg.GetPosition(testSymbol), "после закрытия позиции в каноне нет (AC-HAPPY.2)")
	stored, _ := positions.GetPositionByID(ctx, open.ID)
	require.NotNil(t, stored)
	require.Equal(t, store.PositionStatusClosed, stored.Status, "close → closed")
	require.NotNil(t, stored.CloseOrderID)
	require.Equal(t, "o-2", *stored.CloseOrderID)
}

// openHeldPosition открывает позицию и доводит её до open в каноне (хелпер close-тестов).
func openHeldPosition(t *testing.T, seg *bookSegment) *store.FinamPosition {
	ctx := context.Background()
	reqOpen := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqOpen, OrderID: "o-1", Success: true,
	}))
	open := seg.GetPosition(testSymbol)
	require.NotNil(t, open)
	return open
}
