package position

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/types"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func TestT65_Recovery_AC_CONC_005(t *testing.T) {
	for _, status := range []string{store.PositionStatusOpen, store.PositionStatusClosing} {
		t.Run(status, func(t *testing.T) {
			positions := newPositionsWith("p-heavy-stale", status, "BUY")
			positions.pos["p-heavy-stale"].AccountID = "account-1"
			fo := newFakeOrders()
			entered, release := make(chan struct{}, 1), make(chan struct{})
			fo.getOrdersEntered, fo.getOrdersRelease = entered, release
			seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

			done := make(chan error, 1)
			go func() { done <- seg.RestorePositions(context.Background(), "run-1", "account-1", testSymbol) }()
			<-entered // held candidate list уже прочитан; broker RPC всё ещё не завершён
			positions.mu.Lock()
			positions.pos["p-heavy-stale"].Status = store.PositionStatusClosed
			positions.mu.Unlock()
			close(release)
			require.NoError(t, <-done)
			require.Equal(t, store.PositionStatusClosed, positions.get("p-heavy-stale").Status)
			require.Equal(t, 0, positions.committedCalls, "stale candidate must not cause a recovery transition")
			require.Zero(t, positions.committedEffects, "stale snapshot must not create an audit effect")
			seg.segMu.Lock()
			_, inCanon := seg.byPos["p-heavy-stale"]
			seg.segMu.Unlock()
			require.False(t, inCanon, "closed candidate must not be reinserted into held canon")
		})
	}
}

func TestT65_Recovery_AC_REC_003(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	p := &store.FinamPosition{ID: "p-recovery-replay", AccountID: "account-1", RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpen}
	positions.pos[p.ID] = p
	seg.addOpen(p)
	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(p.ID, "BUY", orders.OrderStatus_ORDER_STATUS_FILLED, 3)))
	knownBefore, err := seg.book.localOrders.LookupKnownOrder(ctx, "o-x", "")
	require.NoError(t, err)
	require.NotNil(t, knownBefore)
	effectsBefore := positions.committedEffects
	fo := seg.book.orders.(*fakeOrders)
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", p.ID, "o-x", orders.OrderStatus_ORDER_STATUS_FILLED, "BUY", time.Unix(100, 0))}
	require.NoError(t, seg.RestorePositions(ctx, "run-1", "account-1", testSymbol))
	first := positions.get(p.ID)
	require.NoError(t, seg.RestorePositions(ctx, "run-1", "account-1", testSymbol))
	second := positions.get(p.ID)
	knownAfter, err := seg.book.localOrders.LookupKnownOrder(ctx, "o-x", "")
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusOpen, second.Status)
	require.Equal(t, first.OpenOrderIdentityID, second.OpenOrderIdentityID)
	require.Equal(t, knownBefore.Ref, knownAfter.Ref)
	require.Equal(t, effectsBefore, positions.committedEffects, "compatible replay must not add an audit effect")
	seg.segMu.Lock()
	require.Len(t, seg.byPos, 1)
	seg.segMu.Unlock()
}

func TestT65_Recovery_AC_REC_004(t *testing.T) {
	seg, positions := newTestBook()
	p := &store.FinamPosition{ID: "p-terminal-replay", AccountID: "account-1", RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpen}
	positions.pos[p.ID] = p
	ref := testOrderRef("o-close-canonical")
	_, err := positions.ApplyPositionCommitted(context.Background(), store.PositionTransitionCommand{
		PositionID: p.ID, RobotID: p.RobotID, Operation: store.PositionTransitionClose, OrderRef: &ref, At: time.Unix(100, 0),
	})
	require.NoError(t, err)
	effectsBefore := positions.committedEffects
	closed := positions.get(p.ID)
	unlock := seg.book.lockPosition(p.ID)
	err = seg.restoreCloseClosed(context.Background(), closed, brokerOrderSide("robot-1", p.ID, "o-close-stale", orders.OrderStatus_ORDER_STATUS_FILLED, "SELL", time.Unix(90, 0)))
	unlock()
	require.ErrorIs(t, err, store.ErrPositionTransitionConflict)
	require.Equal(t, store.PositionStatusClosed, positions.get(p.ID).Status)
	require.Equal(t, ref.IdentityID, *positions.get(p.ID).CloseOrderIdentityID)
	require.Equal(t, effectsBefore, positions.committedEffects, "conflicting stale fact must not add an audit effect")
}

// t-27: юнит-тесты восстановления open|closing по брокеру (fakePositions + fakeOrders, без БД).
// Позицию кладём прямо в канон фейка (ID/статус/сторона); стороны: позиция BUY → открывающая заявка
// side=BUY, закрывающая заявка side=SELL.

func newPositionsWith(id, status, side string) *fakePositions {
	positions := newFakePositions()
	positions.pos[id] = &store.FinamPosition{ID: id, RobotID: "robot-1", Symbol: testSymbol, Status: status, Side: side}
	return positions
}

// TestBook_RecoverClosing_FilledCloseToClosed — AC-HAPPY.4: закрывающая заявка FILLED доводит closing|open → closed.
func TestBook_RecoverClosing_FilledCloseToClosed(t *testing.T) {
	for _, st := range []string{store.PositionStatusClosing, store.PositionStatusOpen} {
		t.Run(st, func(t *testing.T) {
			positions := newPositionsWith("pos-c", st, "BUY")
			fo := newFakeOrders()
			fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "close-1", orders.OrderStatus_ORDER_STATUS_FILLED, "SELL", time.Now().UTC())}
			seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

			require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
			stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
			require.Equal(t, store.PositionStatusClosed, stored.Status, "закрывающая заявка → closed")
			require.NotNil(t, stored.CloseOrderID)
			require.Equal(t, "close-1", *stored.CloseOrderID)
			require.Nil(t, seg.GetPosition(testSymbol), "закрытая позиция не в held")
		})
	}
}

// TestBook_RecoverClosing_ActiveCloseTrusted — AC-HAPPY.5: активная закрывающая заявка → closing + close_order_id
// (SetCloseOrderID), БЕЗ повторного размещения; позиция остаётся held-closing.
func TestBook_RecoverClosing_ActiveCloseTrusted(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusClosing, "BUY")
	positions.pos["pos-c"].CloseOrderID = nil // уже-closing без ордера
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "close-new", orders.OrderStatus_ORDER_STATUS_NEW, "SELL", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusClosing, stored.Status)
	require.NotNil(t, stored.CloseOrderID, "SetCloseOrderID проставлен")
	require.Equal(t, "close-new", *stored.CloseOrderID)

	got := seg.GetPosition(testSymbol)
	require.NotNil(t, got, "held-closing сохраняется (блокирует open)")
	require.Equal(t, store.PositionStatusClosing, got.Status)
}

// TestBook_RecoverOpen_ActiveCloseBringsToClosing — AC-HAPPY.5 для open: открытая позиция + активный
// закрывающая заявка → переводится в closing (MarkClosing), остаётся held.
func TestBook_RecoverOpen_ActiveCloseBringsToClosing(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "close-new", orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED, "SELL", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusClosing, stored.Status, "open + активная закрывающая заявка → closing")
	require.NotNil(t, stored.CloseOrderID)
	require.Equal(t, "close-new", *stored.CloseOrderID)
	require.NotNil(t, seg.GetPosition(testSymbol), "held-closing")
}

// TestBook_RecoverClosing_NoCloseOpenFilled_RevertToOpen — AC-HAPPY.6: closing без эффективной закрывающей заявки, но открывающий FILLED → позиция подтверждена открытой → RevertClosing к open.
func TestBook_RecoverClosing_NoCloseOpenFilled_RevertToOpen(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusClosing, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "open-1", orders.OrderStatus_ORDER_STATUS_FILLED, "BUY", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "нет закрывающей заявки, открывающая подтверждена → open")
	require.Nil(t, stored.CloseOrderID, "revert чистит close_order_id (Q5)")
	require.NotNil(t, seg.GetPosition(testSymbol))
}

// TestBook_RecoverOpen_KeptHeldWhenNoTodayOrders — AC-HAPPY.1/t-31: open без дневных заявок (закрывающей и
// открывающей в срезе GetOrders нет — заявки вчерашние, вне текущего дня) → доверие персист-состоянию,
// позиция остаётся open (held), НЕ failed. Фикс бага «вчерашняя open → failed» (раньше — phantom-open).
func TestBook_RecoverOpen_KeptHeldWhenNoTodayOrders(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	seg := newTestBookFull(positions, newFakeLocalOrders(), newFakeOrders())

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "open без дневных заявок остаётся open, не failed")
	require.NotNil(t, seg.GetPosition(testSymbol), "позиция остаётся в held (keep)")
}

// TestBook_RecoverLastCloseByTransactAt — AC-EDGE.1: несколько закрывающих заявок, классификация по последней
// по TransactAt (поздний активный NEW перекрывает ранний FILLED → closing, не closed).
func TestBook_RecoverLastCloseByTransactAt(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	base := time.Now().UTC()
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{
		brokerOrderSide("robot-1", "pos-c", "close-old", orders.OrderStatus_ORDER_STATUS_FILLED, "SELL", base.Add(-time.Hour)),
		brokerOrderSide("robot-1", "pos-c", "close-new", orders.OrderStatus_ORDER_STATUS_NEW, "SELL", base),
	}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusClosing, stored.Status, "берётся последняя закрывающая заявка (NEW)")
	require.Equal(t, "close-new", *stored.CloseOrderID)
}

// TestBook_RecoverCloseDirectionMismatch — AC-EDGE.3/треб. 11: заявка side == Side позиции НЕ считается
// закрывающей заявкой (это открывающая); с FILLED подтверждает open, закрывающая заявка не закрывает.
func TestBook_RecoverCloseDirectionMismatch(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "buy-filled", orders.OrderStatus_ORDER_STATUS_FILLED, "BUY", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "BUY-заявка не закрывает BUY-позицию; подтверждает open")
	require.Nil(t, stored.CloseOrderID)
	require.NotNil(t, seg.GetPosition(testSymbol))
}

// TestBook_RecoverForeignRobotIgnored — AC-EDGE.8/треб. 12: закрывающая заявка чужого robotID не влияет;
// своей открывающей в дневном срезе нет → доверие персист-состоянию, позиция остаётся open (held), НЕ failed.
func TestBook_RecoverForeignRobotIgnored(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-OTHER", "pos-c", "alien", orders.OrderStatus_ORDER_STATUS_FILLED, "SELL", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "чужая закрывающая заявка игнорируется → open (keep), не failed")
	require.NotNil(t, seg.GetPosition(testSymbol), "позиция остаётся в held")
}

// TestBook_RecoverGetOrdersNotCalledWhenNothingToCheck — AC-EDGE.15/треб. 12b: нет open/closing/draft —
// GetOrders НЕ вызывается (даже если он упал бы) — робот стартует.
func TestBook_RecoverGetOrdersNotCalledWhenNothingToCheck(t *testing.T) {
	positions := newPositionsWith("pos-d", store.PositionStatusDraft, "BUY") // draft с локальной заявки восстановится
	lo := newFakeLocalOrders()
	lo.addOrder("pos-d", "o-local", "BUY")
	fo := newFakeOrders()
	fo.failGet = errors.New("broker down")
	seg := newTestBookFull(positions, lo, fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol),
		"GetOrders не вызывается, когда сверять нечего → недоступность брокера не мешает старту")
	require.NotNil(t, seg.GetPosition(testSymbol), "draft восстановлен локальной заявкой")
}

// TestBook_RecoverGetOrdersErrorCritical — AC-ERR.2: есть open|closing, а GetOrders падает → критическая
// ошибка наверх (потенциально реальная позиция не теряется молча).
func TestBook_RecoverGetOrdersErrorCritical(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusClosing, "BUY")
	fo := newFakeOrders()
	fo.failGet = errors.New("broker down")
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.Error(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
}

// TestBook_RecoverOpen_ActiveOpenOrderKeptWarn — AC-EDGE.13/треб. 12 п.3: активный открывающий ордер,
// закрывающей заявки нет → консервативно остаёмся open (не откатываем), held сохраняется.
func TestBook_RecoverOpen_ActiveOpenOrderKeptWarn(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "open-new", orders.OrderStatus_ORDER_STATUS_NEW, "BUY", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "активная открывающая не откатывает open")
	require.NotNil(t, seg.GetPosition(testSymbol), "held сохраняется")
}

func TestBook_RecoverOpen_ActiveOpenOrderWarnDeduplicatedByEpisode(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "open-new", orders.OrderStatus_ORDER_STATUS_NEW, "BUY", time.Now().UTC())}
	core := newCountingInfoCore()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), fo, testRisk(), nil, zap.New(core))
	seg := book.Segment("robot-1")

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.NoError(t, seg.RestorePositions(context.Background(), "run-2", "acc-1", testSymbol), "restart robot keeps the segment episode")
	require.Equal(t, 1, core.count(activeOpenWarnMessage))

	fo.orders[0].Status = orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED
	require.NoError(t, seg.RestorePositions(context.Background(), "run-2", "acc-1", testSymbol))
	require.Equal(t, 2, core.count(activeOpenWarnMessage), "order status change starts a new warning state")
	fo.orders[0].ExecID = "open-operation-2"
	require.NoError(t, seg.RestorePositions(context.Background(), "run-2", "acc-1", testSymbol))
	require.Equal(t, 2, core.count(activeOpenWarnMessage), "source-scoped ExecID alone does not start a new warning state")
	fo.orders[0].FilledQuantity = types.ObservedDecimal(decimal.NewFromInt(1))
	require.NoError(t, seg.RestorePositions(context.Background(), "run-2", "acc-1", testSymbol))
	require.Equal(t, 3, core.count(activeOpenWarnMessage), "fill change starts a new warning state even when status is unchanged")

	fo.orders[0].ID = "open-new-2"
	require.NoError(t, seg.RestorePositions(context.Background(), "run-2", "acc-1", testSymbol))
	require.Equal(t, 4, core.count(activeOpenWarnMessage), "order ID change is observable")

	fo.orders[0].Status = orders.OrderStatus_ORDER_STATUS_FILLED
	require.NoError(t, seg.RestorePositions(context.Background(), "run-2", "acc-1", testSymbol), "confirmed open exits ambiguity")
	fo.orders[0].Status = orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED
	require.NoError(t, seg.RestorePositions(context.Background(), "run-2", "acc-1", testSymbol))
	require.Equal(t, 5, core.count(activeOpenWarnMessage), "same state after a confirmed exit is a new episode")

	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status)
	require.NotNil(t, seg.GetPosition(testSymbol), "deduplication preserves held membership")

	fo.failGet = errors.New("broker unavailable")
	require.Error(t, seg.RestorePositions(context.Background(), "run-3", "acc-1", testSymbol))
	fo.failGet = nil
	require.NoError(t, seg.RestorePositions(context.Background(), "run-3", "acc-1", testSymbol))
	require.Equal(t, 5, core.count(activeOpenWarnMessage), "GetOrders error does not clear the active episode")

	newBook := NewPositionBook("account-1", positions, newFakeLocalOrders(), fo, testRisk(), nil, zap.New(core))
	require.NoError(t, newBook.Segment("robot-1").RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.Equal(t, 6, core.count(activeOpenWarnMessage), "new process segment logs its first observation")
}

func TestBook_RecoverOpen_ActiveOpenOrderWarnResetWhenMissingFromHeldSnapshot(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "open-new", orders.OrderStatus_ORDER_STATUS_NEW, "BUY", time.Now().UTC())}
	core := newCountingInfoCore()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), fo, testRisk(), nil, zap.New(core))
	seg := book.Segment("robot-1")

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	delete(positions.pos, "pos-c") // успешный held snapshot подтверждает выход из эпизода
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	positions.pos["pos-c"] = &store.FinamPosition{ID: "pos-c", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusOpen, Side: "BUY"}
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))

	require.Equal(t, 2, core.count(activeOpenWarnMessage), "reappearing held position is a new episode")
}

const activeOpenWarnMessage = "position has active open order without effective close order; kept held"

func TestBook_RecoverOpen_ActiveOpenOrderWarnTracksCloseResolution(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	positions.pos["pos-c"].OpenOrderID = ptrStr("open-stored-1")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{
		brokerOrderSide("robot-1", "pos-c", "open-new", orders.OrderStatus_ORDER_STATUS_NEW, "BUY", time.Now().UTC()),
		brokerOrderSide("robot-1", "pos-c", "close-canceled", orders.OrderStatus_ORDER_STATUS_CANCELED, "SELL", time.Now().UTC()),
	}
	core := newCountingInfoCore()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), fo, testRisk(), nil, zap.New(core))
	seg := book.Segment("robot-1")

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.Equal(t, 1, core.count(activeOpenWarnMessage))
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.Equal(t, 1, core.count(activeOpenWarnMessage), "identical close resolution is suppressed")

	positions.pos["pos-c"].OpenOrderID = ptrStr("open-stored-2")
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.Equal(t, 2, core.count(activeOpenWarnMessage), "persisted open order ID change is observable")

	fo.orders[1].Status = orders.OrderStatus_ORDER_STATUS_REJECTED
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.Equal(t, 3, core.count(activeOpenWarnMessage), "close status change is observable")
	fo.orders[1].ID = "close-rejected-2"
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.Equal(t, 4, core.count(activeOpenWarnMessage), "close order ID change is observable")

	fo.orders = fo.orders[:1]
	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.Equal(t, 5, core.count(activeOpenWarnMessage), "close resolution change is observable")
}

// TestBook_RecoverOpen_YesterdayOpenKeptHeld — AC-HAPPY.1/t-31 (регресс бага): open-позиция с OpenOrderID от
// вчера, дневной срез GetOrders пуст (заявки вчерашние, вне текущего дня) → доверие персист-состоянию:
// позиция остаётся open (held), MarkFailed НЕ вызывается.
func TestBook_RecoverOpen_YesterdayOpenKeptHeld(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	oid := "open-yesterday"
	positions.pos["pos-c"].OpenOrderID = &oid
	fo := newFakeOrders() // дневной срез пуст
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "вчерашняя open остаётся open, не failed")
	require.NotNil(t, stored.OpenOrderID, "open_order_id не затирается")
	require.NotNil(t, seg.GetPosition(testSymbol), "позиция остаётся в held")
}

// TestBook_RecoverClosing_TerminalCloseEscalatesToOpen — t-43 (T-4.1, баг (c), AC-EDGE.2/t-31): closing +
// видимая сегодня терминальная закрывающая заявка (CANCELED) → RevertClosing → open + критическая эскалация
// (ошибка). Прямого closing→failed НЕТ (T-4.2): позиция возвращается в open (held), не в failed.
func TestBook_RecoverClosing_TerminalCloseEscalatesToOpen(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusClosing, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "close-cxl", orders.OrderStatus_ORDER_STATUS_CANCELED, "SELL", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	err := seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol)
	require.Error(t, err, "closing + терминальная закрывающая заявка → критическая эскалация (T-4.1)")
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "T-4: RevertClosing → open, НЕ failed")
	require.Nil(t, stored.CloseOrderID, "revert чистит close_order_id")
	require.NotNil(t, seg.GetPosition(testSymbol), "held-open, не в тупике")
}

// TestBook_RecoverClosing_NoEvidenceEscalatesToOpen — t-43 (T-4.2): closing без близ- и открывающих сегодня
// (пустой дневной срез) → рассинхрон: RevertClosing → open + ошибка (эскалация). Контраст с open — тот же
// срез, open-позиция остаётся open (TestBook_RecoverOpen_KeptHeldWhenNoTodayOrders).
func TestBook_RecoverClosing_NoEvidenceEscalatesToOpen(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusClosing, "BUY")
	fo := newFakeOrders() // пустой дневной срез
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	err := seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol)
	require.Error(t, err, "closing без свидетельств → критическая эскалация (T-4.2)")
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "RevertClosing → open, НЕ failed")
	require.NotNil(t, seg.GetPosition(testSymbol), "held-open")
}

// TestBook_RecoverClosing_RevertFailureNotMasked — AC-ERR.2/t-31 (обновлён на T-4): при closing-рассинхроне
// сбой RevertClosing (персист) не маскируется — обёрнутая ошибка уходит наверх (эскалация), статус не меняется.
func TestBook_RecoverClosing_RevertFailureNotMasked(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusClosing, "BUY")
	positions.failRevertClose = errors.New("db down")
	fo := newFakeOrders() // пустой дневной срез
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	err := seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol)
	require.Error(t, err, "сбой RevertClosing при рассинхроне → ошибка наверх")
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusClosing, stored.Status, "при сбое персиста статус не меняется")
}

// TestBook_RecoverOpen_TerminalCloseKeepsOpen — AC-EDGE.3/t-31: open + видимая сегодня терминальная
// закрывающая заявка (CANCELED) → отказ закрытия, статус не меняется: переход к сверке открывающей;
// позиция остаётся open (held), в failed НЕ переходит.
func TestBook_RecoverOpen_TerminalCloseKeepsOpen(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "close-cxl", orders.OrderStatus_ORDER_STATUS_CANCELED, "SELL", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "open + терминальная закрывающая → остаётся open, не failed")
	require.NotNil(t, seg.GetPosition(testSymbol), "позиция остаётся в held")
}

// TestBook_RecoverOpen_TerminalOpenPhantom — AC-EDGE.4/t-31: терминальная открывающая заявка ВИДНА сегодня
// (REJECTED, same-day явный отказ) → phantom-open → MarkFailed, убрана из held (поведение t-27 сохранено).
func TestBook_RecoverOpen_TerminalOpenPhantom(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "open-rej", orders.OrderStatus_ORDER_STATUS_REJECTED, "BUY", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusFailed, stored.Status, "терминальная открывающая сегодня → phantom failed")
	require.Nil(t, seg.GetPosition(testSymbol), "убрана из held")
}

// Точный fill сравнивается после нормализации; изменение только источникового ExecID не повторяет WARN.
func TestBook_RecoverOpen_ActiveOpenOrderWarnExactFillAndFields(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	positions.pos["pos-c"].OpenOrderID = ptrStr("stored-open")
	positions.pos["pos-c"].CloseOrderID = ptrStr("stored-close")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{
		brokerOrderSide("robot-1", "pos-c", "open-1", orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED, "BUY", time.Now().UTC()),
		brokerOrderSide("robot-1", "pos-c", "close-1", orders.OrderStatus_ORDER_STATUS_CANCELED, "SELL", time.Now().UTC()),
	}
	fo.orders[0].ExecID = "open-operation"
	fo.orders[1].ExecID = "close-operation"
	core, logs := observer.New(zap.WarnLevel)
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), fo, testRisk(), nil, zap.New(core))
	seg := book.Segment("robot-1")
	for _, gate := range []bool{false, true} {
		seg.reconciled[testSymbol] = gate
		for _, tc := range []struct {
			fill    string
			integer int64
			want    int
		}{
			{"0.100000000000000001", 0, 1},
			{"0.1000000000000000010", 0, 1},
			{"0.100000000000000002", 0, 2},
			{"1", 1, 3},
			{"1.000", 0, 3},
		} {
			fo.orders[0].FilledQuantity = types.ObservedDecimal(decimal.RequireFromString(tc.fill))
			require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
			entries := logs.FilterMessage(activeOpenWarnMessage).All()
			require.Len(t, entries, tc.want)
			fields := entries[len(entries)-1].ContextMap()
			require.Equal(t, "position_restore", fields["event_source"])
			require.Equal(t, "get_orders", fields["exec_id_source"])
			require.Equal(t, "open-1", fields["order_id"])
			require.Equal(t, "open-operation", fields["exec_id"])
			require.Equal(t, "pos-c", fields["position_id"])
			require.Equal(t, store.PositionStatusOpen, fields["position_status"])
			require.Equal(t, orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED.String(), fields["open_order_status"])
			wantFill := "1"
			if tc.want < 3 {
				wantFill = decimal.RequireFromString(tc.fill).String()
			}
			require.Equal(t, wantFill, fields["filled_quantity"])
			require.Equal(t, "terminal_not_filled", fields["close_order_resolution"])
			require.Equal(t, "close-1", fields["close_order_id"])
			require.Equal(t, "close-operation", fields["close_order_exec_id"])
			require.Equal(t, "get_orders", fields["close_order_exec_id_source"])
			require.Equal(t, orders.OrderStatus_ORDER_STATUS_CANCELED.String(), fields["close_order_status"])
			require.Equal(t, gate, seg.reconciled[testSymbol])
			require.Equal(t, store.PositionStatusOpen, seg.GetPosition(testSymbol).Status)
			require.Equal(t, "stored-open", *positions.pos["pos-c"].OpenOrderID)
			require.Equal(t, "stored-close", *positions.pos["pos-c"].CloseOrderID)
		}
		fo.orders[0].ExecID = "next-open-operation"
		fo.orders[1].ExecID = "next-close-operation"
		require.NoError(t, seg.RestorePositions(context.Background(), "run-2", "acc-1", testSymbol))
		require.Equal(t, 3, logs.FilterMessage(activeOpenWarnMessage).Len())
		logs.TakeAll()
		fo.orders[0].ExecID = "open-operation"
		fo.orders[1].ExecID = "close-operation"
	}
}

// Ошибка чтения или неуспешная попытка выхода не завершают уже наблюдаемый эпизод.
func TestBook_RecoverOpen_ActiveOpenOrderWarnPreservedOnPersistenceError(t *testing.T) {
	for _, failure := range []string{"read", "write"} {
		t.Run(failure, func(t *testing.T) {
			positions := newPositionsWith("pos-c", store.PositionStatusClosing, "BUY")
			positions.pos["pos-c"].CloseOrderID = ptrStr("stored-close")
			fo := newFakeOrders()
			fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "open-1", orders.OrderStatus_ORDER_STATUS_NEW, "BUY", time.Now().UTC())}
			core, logs := observer.New(zap.WarnLevel)
			book := NewPositionBook("account-1", positions, newFakeLocalOrders(), fo, testRisk(), nil, zap.New(core))
			seg := book.Segment("robot-1")
			restore := func() error { return seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol) }
			require.NoError(t, restore())
			sentinel := errors.New("ошибка хранилища")
			if failure == "read" {
				positions.failGetByID = sentinel
			} else {
				positions.failRevertClose = sentinel
				fo.orders[0].Status = orders.OrderStatus_ORDER_STATUS_FILLED
			}
			require.ErrorIs(t, restore(), sentinel)
			require.Equal(t, store.PositionStatusClosing, positions.pos["pos-c"].Status)
			require.Equal(t, "stored-close", *positions.pos["pos-c"].CloseOrderID)
			require.NotNil(t, seg.GetPosition(testSymbol))
			positions.failGetByID = nil
			positions.failRevertClose = nil
			fo.orders[0].Status = orders.OrderStatus_ORDER_STATUS_NEW
			require.NoError(t, restore())
			require.Equal(t, 1, logs.FilterMessage(activeOpenWarnMessage).Len())
			// Изменение статуса позиции при том же broker snapshot наблюдаемо отдельно.
			positions.pos["pos-c"].Status = store.PositionStatusOpen
			require.NoError(t, restore())
			require.Equal(t, 2, logs.FilterMessage(activeOpenWarnMessage).Len())
			require.Equal(t, store.PositionStatusOpen, logs.FilterMessage(activeOpenWarnMessage).All()[1].ContextMap()["position_status"])
		})
	}
}
