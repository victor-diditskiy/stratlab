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
