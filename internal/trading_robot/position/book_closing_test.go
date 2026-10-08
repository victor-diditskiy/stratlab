package position

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// t-27: юнит-тесты closing-флоу книги (fakePositions, без БД).

// TestClose_OrderCreated_ThenClosing — AC-HAPPY.1/AC-HAPPY.2 (t-43, T-1): на IntentClose позиция остаётся
// open в БД и памяти (MarkClosing на сигнале НЕ ставится); транзиент closing фиксируется ТОЛЬКО при успешном
// размещении (applyCloseResult success → open→closing, close_order_id=res.OrderID).
func TestClose_OrderCreated_ThenClosing(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	req, oc, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)
	require.True(t, oc.Published)
	require.NotNil(t, req, "сегмент готовит закрывающий request воркеру")

	// AC-HAPPY.1: на сигнале позиция остаётся open (в БД и памяти) — closing на успехе размещения.
	stored, err := positions.GetPositionByID(ctx, open.ID)
	require.NoError(t, err)
	require.NotNil(t, stored)
	require.Equal(t, store.PositionStatusOpen, stored.Status, "на сигнале позиция остаётся open (closing ставит успех размещения)")
	got := seg.GetPosition(testSymbol)
	require.NotNil(t, got)
	require.Equal(t, store.PositionStatusOpen, got.Status, "снапшот тоже open — closing фиксируется при успехе размещения")

	// AC-HAPPY.2: успешное размещение → open→closing с close_order_id=res.OrderID + снапшот closing.
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-2", OrderRef: testOrderRef("o-2"), Success: true,
	}))
	stored2, _ := positions.GetPositionByID(ctx, open.ID)
	require.NotNil(t, stored2)
	require.Equal(t, store.PositionStatusClosing, stored2.Status, "после успеха размещения позиция closing")
	require.NotNil(t, stored2.CloseOrderID)
	require.Equal(t, "o-2", *stored2.CloseOrderID)
	got2 := seg.GetPosition(testSymbol)
	require.Equal(t, store.PositionStatusClosing, got2.Status, "снапшот отражает closing (AC-HAPPY.2)")
	require.False(t, seg.hasPending(reqClose), "pending снят после применения результата")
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
	require.True(t, oc2.Rejected, "второй open за время закрывающей заявки должен отклоняться")
	require.Equal(t, "duplicate_open", oc2.Reason)
}

// TestBook_ApplyCloseResult_RejectsNonSuccess — AC-ERR.7 (t-43): fail-ветка applyCloseResult удалена;
// фасад НЕ доводит не-успех размещения до книги (терминальный отказ — фасад: эскалация + stay open).
// Если не-success результат всё же попадёт в applyCloseResult (контракт «только success» нарушен), это
// недостоверный успех (пустой OrderID) → критическая ошибка наверх; RevertClosing/переход не выполняются.
func TestBook_ApplyCloseResult_RejectsNonSuccess(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)

	err = seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, Success: false, Reason: "rejected_by_broker",
	})
	require.Error(t, err, "не-success результат не применяется как успех закрытия (AC-ERR.7/AC-EDGE.5)")
	require.True(t, seg.hasPending(reqClose), "ошибочный result сохраняет pending для диагностики/retry")

	stored, _ := positions.GetPositionByID(ctx, open.ID)
	require.Equal(t, store.PositionStatusOpen, stored.Status, "позиция остаётся open (closing не ставился)")
}

// TestBook_ApplyClose_MarkClosingPersistErrorCritical — AC-ERR.4 (t-43): успешное размещение, но сбой
// персиста MarkClosing → критическая ошибка наверх (эскалация), pending НЕ снят до успешного персиста.
func TestBook_ApplyClose_MarkClosingPersistErrorCritical(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)

	positions.failMarkClose = errors.New("db down")
	err = seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-2", OrderRef: testOrderRef("o-2"), Success: true,
	})
	require.Error(t, err, "сбой персиста MarkClosing должен эскалироваться")
	require.True(t, seg.hasPending(reqClose), "pending не снимается до успешного персиста (AC-ERR.4)")
	positions.failMarkClose = nil

	// После снятия сбоя повторное применение успеха доводит до closing.
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-2", OrderRef: testOrderRef("o-2"), Success: true,
	}))
	stored, _ := positions.GetPositionByID(ctx, open.ID)
	require.Equal(t, store.PositionStatusClosing, stored.Status, "после снятия сбоя персиста успех доводит до closing")
}

// TestBook_CloseHappyPathAcceptedStaysClosing — AC-HAPPY-OPEN.5 / AC-EDGE-STREAM.3: «принятый»
// ExecutionResult (Success=true) по закрывающей заявке НЕ доводит closing→closed — это делает
// только OrderStreamHandler по полному fill (single-author). Позиция остаётся closing в каноне и БД.
func TestT65_Result_AC_HAPPY_001_CloseResultOnlyClosing(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)

	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-2", OrderRef: testOrderRef("o-2"), Success: true,
	}))

	// Позиция остаётся closing (не closed): воркер не пишет финальный статус (AC-ERR-OPEN.2).
	got := seg.GetPosition(testSymbol)
	require.NotNil(t, got, "принятое закрытие не убирает позицию из канона (ждёт fill-подтверждения стрима)")
	require.Equal(t, store.PositionStatusClosing, got.Status)
	stored, _ := positions.GetPositionByID(ctx, open.ID)
	require.NotNil(t, stored)
	require.Equal(t, store.PositionStatusClosing, stored.Status, "в БД closing, closed ставит стрим")
}

func TestT65_Result_AC_STATE_001_SameEvidenceClosingIsNoop(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)
	requestID := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(requestID, open.ID))
	require.NoError(t, err)
	ref := testOrderRef("close-order")
	result := &events.ExecutionResult{RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true}
	require.NoError(t, seg.HandleExecutionResult(ctx, result))
	before, err := positions.GetPositionByID(ctx, open.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusClosing, before.Status)
	committedCallsBefore := positions.committedCalls

	seg.segMu.Lock()
	seg.pending[testSymbol] = pendingEntry{requestID: requestID, positionID: open.ID, intent: events.IntentClose}
	seg.segMu.Unlock()
	require.NoError(t, seg.HandleExecutionResult(ctx, result))
	after, err := positions.GetPositionByID(ctx, open.ID)
	require.NoError(t, err)
	require.Equal(t, before.Status, after.Status)
	require.Equal(t, *before.CloseOrderIdentityID, *after.CloseOrderIdentityID)
	require.False(t, seg.hasPending(requestID))
	require.Equal(t, committedCallsBefore+1, positions.committedCalls, "same evidence проверяется одной committed no-op operation")
}

func TestT65_Result_AC_STATE_002_ConflictingCloseEvidence(t *testing.T) {
	for _, status := range []string{store.PositionStatusClosing, store.PositionStatusClosed} {
		for _, evidenceCase := range []string{"different", "empty"} {
			t.Run(status+"/"+evidenceCase, func(t *testing.T) {
				seg, positions := newTestBook()
				ctx := context.Background()
				position := openHeldPosition(t, seg)
				originalRef := testOrderRef("original-close")
				stored, err := positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
					PositionID: position.ID, RobotID: seg.robotID, Operation: store.PositionTransitionMarkClosing,
					OrderRef: &originalRef,
				})
				require.NoError(t, err)
				if status == store.PositionStatusClosed {
					stored, err = positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
						PositionID: position.ID, RobotID: seg.robotID, Operation: store.PositionTransitionClose,
						OrderRef: &originalRef, At: time.Now().UTC(),
					})
					require.NoError(t, err)
				}
				seg.segMu.Lock()
				if status == store.PositionStatusClosed {
					seg.removeCanonicalPositionLocked(position.ID, position.Symbol)
				} else {
					seg.syncCanonicalPositionLocked(stored.Position)
				}
				seg.pending[position.Symbol] = pendingEntry{requestID: uuid.New(), positionID: position.ID, intent: events.IntentClose}
				pendingRequest := seg.pending[position.Symbol].requestID
				seg.segMu.Unlock()

				var resultRef types.OrderRef
				resultRef = testOrderRef("different-close")
				if evidenceCase == "empty" {
					resultRef = types.OrderRef{}
				}
				err = seg.HandleExecutionResult(ctx, &events.ExecutionResult{
					RequestID: pendingRequest, OrderID: resultRef.OrderID, OrderRef: resultRef, Success: true,
				})
				require.Error(t, err)
				after, readErr := positions.GetPositionByID(ctx, position.ID)
				require.NoError(t, readErr)
				require.Equal(t, status, after.Status)
				require.NotNil(t, after.CloseOrderIdentityID)
				require.Equal(t, originalRef.IdentityID, *after.CloseOrderIdentityID)
				require.Equal(t, originalRef.OrderID, *after.CloseOrderID)
				require.True(t, seg.hasPending(pendingRequest), "conflict сохраняет pending")
			})
		}
	}
}

func TestT65_Result_AC_STATE_003_IncompatibleCloseStatus(t *testing.T) {
	for _, status := range []string{store.PositionStatusDraft, store.PositionStatusOpening, store.PositionStatusFailed, "missing"} {
		t.Run(status, func(t *testing.T) {
			seg, positions := newTestBook()
			ctx := context.Background()
			position := openHeldPosition(t, seg)
			seg.segMu.Lock()
			seg.pending[testSymbol] = pendingEntry{requestID: uuid.New(), positionID: position.ID, intent: events.IntentClose}
			requestID := seg.pending[testSymbol].requestID
			seg.segMu.Unlock()
			if status == "missing" {
				positions.mu.Lock()
				delete(positions.pos, position.ID)
				positions.mu.Unlock()
			} else {
				positions.mu.Lock()
				positions.pos[position.ID].Status = status
				positions.mu.Unlock()
				seg.segMu.Lock()
				seg.syncCanonicalPositionLocked(positions.get(position.ID))
				seg.segMu.Unlock()
			}

			err := seg.HandleExecutionResult(ctx, &events.ExecutionResult{
				RequestID: requestID, OrderID: "close-order", OrderRef: testOrderRef("close-order"), Success: true,
			})
			require.Error(t, err)
			after, readErr := positions.GetPositionByID(ctx, position.ID)
			require.NoError(t, readErr)
			if status == "missing" {
				require.Nil(t, after)
			} else {
				require.Equal(t, status, after.Status)
			}
			require.True(t, seg.hasPending(requestID), "несовместимое состояние сохраняет pending")
		})
	}
}

func TestT65_Result_AC_EDGE_002_EmptyCloseEvidenceRejected(t *testing.T) {
	for _, status := range []string{store.PositionStatusOpen, store.PositionStatusClosing, store.PositionStatusClosed} {
		t.Run(status, func(t *testing.T) {
			seg, positions, position, requestID, _ := t65CloseResultFixture(t, status)
			err := seg.HandleExecutionResult(context.Background(), &events.ExecutionResult{
				RequestID: requestID, Success: true,
			})
			require.Error(t, err)
			require.True(t, seg.hasPending(requestID))
			after, readErr := positions.GetPositionByID(context.Background(), position.ID)
			require.NoError(t, readErr)
			require.Equal(t, status, after.Status)
		})
	}
}

func TestT65_Result_AC_EDGE_003_ClosedCleanupIsIdempotent(t *testing.T) {
	seg, positions, position, requestID, ref := t65CloseResultFixture(t, store.PositionStatusClosed)
	require.Nil(t, seg.GetPosition(position.Symbol), "fixture starts outside both held indexes")
	require.NoError(t, seg.HandleExecutionResult(context.Background(), &events.ExecutionResult{
		RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true,
	}))
	require.Nil(t, seg.GetPosition(position.Symbol), "terminal replay must not recreate held state")
	require.False(t, seg.hasPending(requestID))
	after, err := positions.GetPositionByID(context.Background(), position.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusClosed, after.Status)
}

func TestT65_Result_AC_ERR_001_ClosedPostCheck(t *testing.T) {
	t65AssertInvalidTransitionPostCheck(t, store.PositionStatusClosed)
}

func TestT65_Result_AC_ERR_002_ClosingPostCheck(t *testing.T) {
	t65AssertInvalidTransitionPostCheck(t, store.PositionStatusClosing)
}

func t65AssertInvalidTransitionPostCheck(t *testing.T, status string) {
	t.Helper()
	seg, positions, position, requestID, ref := t65CloseResultFixture(t, status)
	positions.mu.Lock()
	positions.failCommitted = errors.Wrap(store.ErrPositionInvalidTransition, "concurrent transition")
	positions.mu.Unlock()
	err := seg.HandleExecutionResult(context.Background(), &events.ExecutionResult{
		RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true,
	})
	require.NoError(t, err, "wrapped invalid-transition с same evidence является безопасным no-op")
	require.False(t, seg.hasPending(requestID))
	after, readErr := positions.GetPositionByID(context.Background(), position.ID)
	require.NoError(t, readErr)
	require.Equal(t, status, after.Status)
}

func TestT65_Result_AC_ERR_003_IncompatiblePostCheckPreservesError(t *testing.T) {
	for _, status := range []string{store.PositionStatusFailed, store.PositionStatusOpening, store.PositionStatusClosing, store.PositionStatusClosed, "missing"} {
		t.Run(status, func(t *testing.T) {
			seg, positions, position, requestID, ref := t65CloseResultFixture(t, store.PositionStatusClosing)
			if status == "missing" {
				positions.mu.Lock()
				delete(positions.pos, position.ID)
				positions.mu.Unlock()
			} else if status != store.PositionStatusClosing {
				positions.mu.Lock()
				positions.pos[position.ID].Status = status
				positions.mu.Unlock()
			}
			if status == store.PositionStatusClosing || status == store.PositionStatusClosed {
				otherRef := testOrderRef("other-close")
				positions.mu.Lock()
				positions.pos[position.ID].CloseOrderIdentityID = &otherRef.IdentityID
				positions.pos[position.ID].CloseOrderID = &otherRef.OrderID
				positions.mu.Unlock()
			}
			positions.mu.Lock()
			positions.failCommitted = errors.Wrap(store.ErrPositionInvalidTransition, "concurrent transition")
			positions.mu.Unlock()
			err := seg.HandleExecutionResult(context.Background(), &events.ExecutionResult{
				RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true,
			})
			require.ErrorIs(t, err, store.ErrPositionInvalidTransition)
			require.True(t, seg.hasPending(requestID))
		})
	}
}

func TestT65_Result_AC_ERR_004_InfrastructureErrorIsNotTerminalNoop(t *testing.T) {
	seg, positions, position, requestID, ref := t65CloseResultFixture(t, store.PositionStatusClosed)
	positions.mu.Lock()
	positions.failCommitted = errors.New("commit failed")
	positions.mu.Unlock()
	err := seg.HandleExecutionResult(context.Background(), &events.ExecutionResult{
		RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true,
	})
	require.Error(t, err)
	require.NotErrorIs(t, err, store.ErrPositionInvalidTransition)
	require.True(t, seg.hasPending(requestID))
	after, readErr := positions.GetPositionByID(context.Background(), position.ID)
	require.NoError(t, readErr)
	require.Equal(t, store.PositionStatusClosed, after.Status)
}

func TestT65_Result_AC_ERR_005_CancellationKeepsPending(t *testing.T) {
	seg, _, position, requestID, ref := t65CloseResultFixture(t, store.PositionStatusOpen)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true,
	})
	require.ErrorIs(t, err, context.Canceled)
	require.True(t, seg.hasPending(requestID))
	require.Equal(t, store.PositionStatusOpen, seg.GetPosition(position.Symbol).Status)
}

func TestT65_Result_AC_OBS_001_LateTerminalResultLog(t *testing.T) {
	seg, _, _, requestID, ref := t65CloseResultFixture(t, store.PositionStatusClosed)
	core, observed := observer.New(zap.InfoLevel)
	seg.book.logger = zap.New(core)
	require.NoError(t, seg.HandleExecutionResult(context.Background(), &events.ExecutionResult{
		RequestID: requestID, OrderID: ref.OrderID, OrderRef: ref, Success: true,
	}))
	records := observed.FilterMessage("late close result observed terminal position").All()
	require.Len(t, records, 1)
	fields := records[0].ContextMap()
	require.Equal(t, "closed", fields["status"])
	require.Equal(t, "already_closed", fields["outcome"])
	require.Equal(t, "account-1", fields["account_id"])
	require.Equal(t, requestID.String(), fields["request_id"])
	require.Empty(t, observed.FilterLevelExact(zap.WarnLevel).All(), "штатный late result не логируется как conflict")
}

func TestT65_Result_AC_OBS_002_EvidenceConflictLog(t *testing.T) {
	seg, _, _, requestID, _ := t65CloseResultFixture(t, store.PositionStatusClosing)
	core, observed := observer.New(zap.WarnLevel)
	seg.book.logger = zap.New(core)
	otherRef := testOrderRef("other-close")
	err := seg.HandleExecutionResult(context.Background(), &events.ExecutionResult{
		RequestID: requestID, OrderID: otherRef.OrderID, OrderRef: otherRef, Success: true,
	})
	require.Error(t, err)
	records := observed.FilterMessage("position execution result conflict").All()
	require.Len(t, records, 1)
	fields := records[0].ContextMap()
	require.Equal(t, "closing", fields["status"])
	require.Equal(t, "state_evidence_conflict", fields["outcome"])
	require.Equal(t, "account-1", fields["account_id"])
	require.NotContains(t, fields, "payload")
	require.NotContains(t, fields, "credentials")
}

func t65CloseResultFixture(t *testing.T, status string) (*bookSegment, *fakePositions, *store.FinamPosition, uuid.UUID, types.OrderRef) {
	t.Helper()
	seg, positions := newTestBook()
	position := openHeldPosition(t, seg)
	ref := testOrderRef("close-order")
	if status != store.PositionStatusOpen {
		result, err := positions.ApplyPositionCommitted(context.Background(), store.PositionTransitionCommand{
			PositionID: position.ID, RobotID: seg.robotID, Operation: store.PositionTransitionMarkClosing, OrderRef: &ref,
		})
		require.NoError(t, err)
		if status == store.PositionStatusClosed {
			result, err = positions.ApplyPositionCommitted(context.Background(), store.PositionTransitionCommand{
				PositionID: position.ID, RobotID: seg.robotID, Operation: store.PositionTransitionClose,
				OrderRef: &ref, At: time.Unix(100, 0).UTC(),
			})
			require.NoError(t, err)
			seg.segMu.Lock()
			seg.removeCanonicalPositionLocked(position.ID, position.Symbol)
			seg.segMu.Unlock()
		} else {
			seg.segMu.Lock()
			seg.syncCanonicalPositionLocked(result.Position)
			seg.segMu.Unlock()
		}
	}
	requestID := uuid.New()
	seg.segMu.Lock()
	seg.pending[position.Symbol] = pendingEntry{requestID: requestID, positionID: position.ID, intent: events.IntentClose}
	seg.segMu.Unlock()
	return seg, positions, position, requestID, ref
}

// TestClose_StreamClosedBeforeApply_MarkClosingSkipped — AC-EDGE-STREAM-CLOSE (t-43, T-1): гонка — стрим
// (др. горутина) уже исполнил близ (позиция closed) до применения успеха размещения. applyCloseResult НЕ
// вызывает MarkClosing (допустим только из open) → нет ErrPositionInvalidTransition/ложной эскалации;
// pending снят, позиция остаётся closed.
func TestClose_StreamClosedBeforeApply_MarkClosingSkipped(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)

	// Стрим исполнил близ до применения результата успеха (позиция → closed).
	closeRef := testOrderRef("o-close")
	require.NoError(t, positions.ClosePositionRef(ctx, open.ID, closeRef, time.Now().UTC()))

	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-close", OrderRef: closeRef, Success: true,
	}))
	require.False(t, seg.hasPending(reqClose), "совпадающее committed close evidence разрешает exact cleanup")
	stored, _ := positions.GetPositionByID(ctx, open.ID)
	require.Equal(t, store.PositionStatusClosed, stored.Status, "остаётся closed — MarkClosing из closed не вызывается")
}

// TestClose_EmptyOrderID_Skipped — AC-EDGE.5 (t-43): Success=true с пустым OrderID — недостоверный успех,
// closing на пустом close_order_id не фиксируется → критическая ошибка наверх (фасад эскалирует).
func TestClose_EmptyOrderID_Skipped(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)

	err = seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, Success: true, // OrderID пуст
	})
	require.Error(t, err, "пустой OrderID при Success — недостоверный успех → эскалация (AC-EDGE.5)")
	require.True(t, seg.hasPending(reqClose), "недостоверный успех сохраняет pending")
	stored, _ := positions.GetPositionByID(ctx, open.ID)
	require.Equal(t, store.PositionStatusOpen, stored.Status, "closing на пустом ордере не фиксируется")
}

// openHeldPosition сидирует подтверждённую open-позицию символа в БД fakePositions и канон сегмента
// (как её поставил бы OrderStreamHandler по завершённому fill при single-author). Хелпер близ-тестов:
// воркер-путь больше не доводит позицию до open (только до opening), поэтому open-позицию в юнит-тесте
// без стрима получают прямым сидированием.
func openHeldPosition(t *testing.T, seg *bookSegment) *store.FinamPosition {
	ctx := context.Background()
	positions := seg.book.positions
	p := &store.FinamPosition{
		RobotID: seg.robotID, Symbol: testSymbol, Side: "BUY",
		Status: store.PositionStatusOpen, Exchange: "finam", OpenedAt: time.Now().UTC(),
	}
	require.NoError(t, positions.CreatePosition(ctx, p))
	fresh, err := positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	require.NotNil(t, fresh)
	seg.addOpen(fresh)
	// Стрим, подтвердивший open, также снимает гейт reconciled (AC-EDGE-RESTORE.1) — иначе последующие
	// close/duplicate-сигналы блокировались бы общим not_reconciled, а не частными гейтами.
	seg.markReconciled(testSymbol)
	return fresh
}
