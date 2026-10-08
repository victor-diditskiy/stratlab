package position

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// t-43 (T-2, AC-HAPPY.4/5, AC-EDGE.3): восстановление open|closing при ПУСТОЙ/непарсимой брокерской
// comment-метке (баг №2 t-42 — расхождение OrderId/ExecId) или когда заявка создана, но позиция ещё
// open (окно «близ создан», баг №1 t-43). Fallback-атрибуция по ЛОКАЛЬНОЙ finam_orders (position_id)
// синтезирует BrokerOrder и отдаёт его в сверку: локальная заявка — авторитет «активности» стороны.

func TestT65_Recovery_AC_CONC_006(t *testing.T) {
	cases := []struct {
		name   string
		status string
		side   string
		order  BrokerOrder
		final  string
	}{
		{name: "open", status: store.PositionStatusOpen, side: "BUY", order: brokerOrderSide("robot-1", "p-recovery", "o-open", orders.OrderStatus_ORDER_STATUS_FILLED, "BUY", time.Unix(10, 0)), final: store.PositionStatusClosed},
		{name: "closing", status: store.PositionStatusClosing, side: "BUY", order: brokerOrderSide("robot-1", "p-recovery", "o-close", orders.OrderStatus_ORDER_STATUS_NEW, "SELL", time.Unix(10, 0)), final: store.PositionStatusClosed},
		{name: "opening", status: store.PositionStatusOpening, side: "BUY", order: brokerOrderSide("robot-1", "p-recovery", "o-open", orders.OrderStatus_ORDER_STATUS_FILLED, "BUY", time.Unix(10, 0)), final: store.PositionStatusClosed},
		{name: "draft", status: store.PositionStatusDraft, side: "BUY", order: brokerOrderSide("robot-1", "p-recovery", "o-open", orders.OrderStatus_ORDER_STATUS_FILLED, "BUY", time.Unix(10, 0)), final: store.PositionStatusFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			positions := newFakePositions()
			positions.pos["p-recovery"] = &store.FinamPosition{ID: "p-recovery", AccountID: "account-1", RobotID: "robot-1", Symbol: testSymbol, Side: tc.side, Status: tc.status}
			fo := newFakeOrders()
			fo.orders = []BrokerOrder{tc.order}
			entered, release := make(chan struct{}, 1), make(chan struct{})
			fo.getOrdersEntered, fo.getOrdersRelease = entered, release
			seg := newTestBookFull(positions, newFakeLocalOrders(), fo)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- seg.RestorePositions(ctx, "run-1", "account-1", testSymbol) }()
			select {
			case <-entered:
			case <-ctx.Done():
				t.Fatalf("recovery branch %s did not reach broker snapshot barrier: %v", tc.name, ctx.Err())
			}
			positions.mu.Lock()
			positions.pos["p-recovery"].Status = tc.final
			positions.mu.Unlock()
			close(release)
			select {
			case err := <-done:
				require.NoError(t, err)
			case <-ctx.Done():
				t.Fatalf("recovery branch %s did not complete after live fact: %v", tc.name, ctx.Err())
			}
			require.Equal(t, tc.final, positions.get("p-recovery").Status)
			require.Zero(t, positions.committedCalls, "a candidate changed by the live fact must not be applied again")
			require.Zero(t, positions.committedEffects, "no recovery transition means no additional audit effect")
			seg.segMu.Lock()
			_, held := seg.byPos["p-recovery"]
			seg.segMu.Unlock()
			require.False(t, held)
		})
	}
}

// TestBook_Restore_CloseOrderViaLocalFallback_ActiveToClosing — AC-HAPPY.5: open-позиция + ЛОКАЛЬНАЯ
// закрывающая заявка (NEW, не исполнена), брокерская метка пуста (не атрибутируется по comment) →
// заявка находится по position_id → позиция доводится до closing + close_order_id, БЕЗ failed и БЕЗ
// повторного размещения.
func TestBook_Restore_CloseOrderViaLocalFallback_ActiveToClosing(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	// Брокерский срез содержит заявку, но комментарий пуст → по метке роботу не атрибутируется.
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{{ID: "close-1", Comment: "", Status: orders.OrderStatus_ORDER_STATUS_NEW, TransactAt: time.Now().UTC()}}
	lo := newFakeLocalOrders()
	lo.addOrder("pos-c", "close-1", "SELL")
	seg := newTestBookFull(positions, lo, fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusClosing, stored.Status, "локальная активная закрывающая заявка → closing, не failed")
	require.NotNil(t, stored.CloseOrderID)
	require.Equal(t, "close-1", *stored.CloseOrderID)
	require.NotNil(t, seg.GetPosition(testSymbol), "held-closing")
}

// TestBook_Restore_CloseOrderViaLocalFallback_FilledToClosed — AC-HAPPY.4: локальная закрывающая заявка
// ИСПОЛНЕНА (Filled==Qty) → позиция closed (даже при пустой брокерской метке).
func TestBook_Restore_CloseOrderViaLocalFallback_FilledToClosed(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{{ID: "close-1", Comment: "garbage-label", Status: orders.OrderStatus_ORDER_STATUS_FILLED, TransactAt: time.Now().UTC()}}
	lo := newFakeLocalOrders()
	lo.orders["pos-c"] = append(lo.orders["pos-c"], &store.FinamOrder{
		OrderID: "close-1", PositionID: "pos-c", Side: "SELL", Quantity: decimal.NewFromInt(10), FilledQuantity: decimal.NewFromInt(10), FilledQuantityPresent: true,
	})
	seg := newTestBookFull(positions, lo, fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusClosed, stored.Status, "локальная исполненная закрывающая заявка → closed")
	require.NotNil(t, stored.CloseOrderID)
	require.Equal(t, "close-1", *stored.CloseOrderID)
	require.Nil(t, seg.GetPosition(testSymbol))
}

// TestBook_Restore_FallbackDedupeAgainstBroker — двойник (твин): одна и та же заявка присутствует и у
// брокера (метка парсима), и локально. Слияние НЕ добавляет дубля (order_id уже в byPos) — позиция
// классифицируется единожды по брокерской заявке.
func TestBook_Restore_FallbackDedupeAgainstBroker(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusOpen, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "close-1", orders.OrderStatus_ORDER_STATUS_NEW, "SELL", time.Now().UTC())}
	lo := newFakeLocalOrders()
	lo.addOrder("pos-c", "close-1", "SELL") // твин той же заявки
	seg := newTestBookFull(positions, lo, fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusClosing, stored.Status)
	require.NotNil(t, stored.CloseOrderID)
	require.Equal(t, "close-1", *stored.CloseOrderID)
	// В каноне одна held-closing (не задваивается).
	got := seg.GetPosition(testSymbol)
	require.NotNil(t, got)
	require.Equal(t, store.PositionStatusClosing, got.Status)
}

// TestBook_Restore_LocalIdentityLookupErrorNoTransition — identity read failure must not be
// converted into an untyped broker-ID transition.
func TestBook_Restore_LocalIdentityLookupErrorNoTransition(t *testing.T) {
	positions := newPositionsWith("pos-c", store.PositionStatusClosing, "BUY")
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrderSide("robot-1", "pos-c", "close-1", orders.OrderStatus_ORDER_STATUS_NEW, "SELL", time.Now().UTC())}
	lo := newFakeLocalOrders()
	lo.fail = errors.New("db down")
	seg := newTestBookFull(positions, lo, fo)

	require.Error(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol),
		"ошибка чтения canonical identity не должна приводить к raw-id transition")
	stored, _ := positions.GetPositionByID(context.Background(), "pos-c")
	require.Equal(t, store.PositionStatusClosing, stored.Status, "сверка прошла по брокерской заявке")
	require.Nil(t, stored.CloseOrderID, "ошибка canonical lookup не должна писать raw close order id")
}
