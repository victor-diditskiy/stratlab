package position

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// t-27: юнит-тесты восстановления open|closing по брокеру (fakePositions + fakeOrders, без БД).
// Позицию кладём прямо в канон фейка (ID/статус/сторона); стороны: позиция BUY → открывающая заявка
// side=BUY, близ-заявка side=SELL.

func newPositionsWith(id, status, side string) *fakePositions {
	positions := newFakePositions()
	positions.pos[id] = &store.FinamPosition{ID: id, RobotID: "robot-1", Symbol: testSymbol, Status: status, Side: side}
	return positions
}

// TestBook_RecoverClosing_FilledCloseToClosed — AC-HAPPY.4: близ-ордер FILLED доводит closing|open → closed.
func TestBook_RecoverClosing_FilledCloseToClosed(t *testing.T) {
	for _, st := range []string{store.PositionStatusClosing, store.PositionStatusOpen} {
		t.Run(st, func(t *testing.T) {
			positions := newPositionsWith("pos-c", st, "BUY")
			fo := newFakeOrders()
			fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "close-1", orders.OrderStatus_ORDER_STATUS_FILLED, "SELL", time.Now().UTC())}
			seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

			require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
			stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
			require.Equal(t, store.PositionStatusClosed, stored.Status, "fill близ → closed")
			require.NotNil(t, stored.CloseOrderID)
			require.Equal(t, "close-1", *stored.CloseOrderID)
			require.Nil(t, seg.GetPosition(testSymbol), "закрытая позиция не в held")
		})
	}
}

// TestBook_RecoverClosing_ActiveCloseTrusted — AC-HAPPY.5: активный близ-ордер → closing + close_order_id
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
// близ-ордер → переводится в closing (MarkClosing), остаётся held.
func TestBook_RecoverOpen_ActiveCloseBringsToClosing(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "close-new", orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED, "SELL", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusClosing, stored.Status, "open + активный близ → closing")
	require.NotNil(t, stored.CloseOrderID)
	require.Equal(t, "close-new", *stored.CloseOrderID)
	require.NotNil(t, seg.GetPosition(testSymbol), "held-closing")
}

// TestBook_RecoverClosing_NoCloseOpenFilled_RevertToOpen — AC-HAPPY.6: closing без эффективного близ-
// ордера, но открывающий FILLED → позиция подтверждена открытой → RevertClosing к open.
func TestBook_RecoverClosing_NoCloseOpenFilled_RevertToOpen(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusClosing, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "open-1", orders.OrderStatus_ORDER_STATUS_FILLED, "BUY", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusOpen, stored.Status, "нет близ, открывающая подтверждена → open")
	require.Nil(t, stored.CloseOrderID, "revert чистит close_order_id (Q5)")
	require.NotNil(t, seg.GetPosition(testSymbol))
}

// TestBook_RecoverOpen_PhantomWithoutOrders — AC-EDGE.11: open без близ- и открывающего ордера →
// phantom-open → MarkFailed, убрана из held.
func TestBook_RecoverOpen_PhantomWithoutOrders(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	seg := newTestBookFull(positions, newFakeLocalOrders(), newFakeOrders())

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusFailed, stored.Status, "phantom-open → failed")
	require.Nil(t, seg.GetPosition(testSymbol), "убрана из held")
}

// TestBook_RecoverLastCloseByTransactAt — AC-EDGE.1: несколько близ-заявок, классификация по последней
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
	require.Equal(t, store.PositionStatusClosing, stored.Status, "берётся последняя близ-заявка (NEW)")
	require.Equal(t, "close-new", *stored.CloseOrderID)
}

// TestBook_RecoverCloseDirectionMismatch — AC-EDGE.3/треб. 11: заявка side == Side позиции НЕ считается
// близом (это открывающая); с FILLED подтверждает open, близ не закрывает.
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

// TestBook_RecoverForeignRobotIgnored — AC-EDGE.8/треб. 12: близ-ордер чужого robotID не влияет;
// открывающего подтверждения нет → phantom-open.
func TestBook_RecoverForeignRobotIgnored(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-OTHER", "pos-c", "alien", orders.OrderStatus_ORDER_STATUS_FILLED, "SELL", time.Now().UTC())}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusFailed, stored.Status, "чужой близ игнорируется → phantom-open")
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
// близ-ордера нет → консервативно остаёмся open (не откатываем), held сохраняется.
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
