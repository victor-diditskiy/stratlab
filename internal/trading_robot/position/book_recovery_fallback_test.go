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
