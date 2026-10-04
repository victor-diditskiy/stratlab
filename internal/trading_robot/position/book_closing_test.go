package position

import (
	"context"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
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
	require.False(t, seg.hasPending(reqClose), "pending снят — символ не остаётся заблокированным")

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
func TestBook_CloseHappyPathAcceptedStaysClosing(t *testing.T) {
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
	require.NoError(t, positions.ClosePositionRef(ctx, open.ID, types.OrderRef{AccountID: "account-1", IdentityID: uuid.New(), OrderID: "o-close"}, time.Now().UTC()))

	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-close", OrderRef: testOrderRef("o-close"), Success: true,
	}))
	require.False(t, seg.hasPending(reqClose), "pending снят")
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
	require.False(t, seg.hasPending(reqClose), "pending снят")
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
