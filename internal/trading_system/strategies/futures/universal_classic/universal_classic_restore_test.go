package universal_classic

import (
	"context"
	"testing"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
)

// TestUniversalClassic_RestorePosition_NoReopen проверяет, что после инжекции восстановленной
// открытой позиции сигнал на открытие НЕ размещает новый ордер (R3.4, AC-HAPPY.10/11).
func TestUniversalClassic_RestorePosition_NoReopen(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op, _ := newUniversalClassic(ctrl)

	// Открытие повторно НЕ происходит (PlaceOrder не вызывается на OpenDealTime).
	// Ожидается только закрывающий ордер (противоположная сторона).
	op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).
		Return(&orders.Order{Side: v1.Side_SIDE_SELL, Symbol: testSymbol}, &orders.OrderState{OrderId: "close-1"}, nil).Times(1)

	ctx := context.Background()

	// Восстанавливаем открытую BUY-позицию (как после перезапуска с открытой позицией).
	restoredOrder := &orders.Order{Side: v1.Side_SIDE_BUY, Symbol: testSymbol}
	restoredState := &orders.OrderState{OrderId: "open-1"}
	require.NoError(t, s.RestorePosition(ctx, restoredOrder, restoredState))
	require.NotNil(t, s.state.openOrder, "восстановленное состояние должно быть внедрено")
	require.Equal(t, v1.Side_SIDE_BUY, s.state.openOrder.Side)

	// Полный день: start→end→open→close.
	// На OpenDealTime openOrder != nil → открывающий ордер не ставится; закрытие происходит.
	startHist := smaHist(100)
	bullish := smaHist(150) // koef=0.5 → BUY, но т.к. позиция открыта — открытие пропускается
	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100)))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winEnd, 100)))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 100)))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winClose, 100)))

	// Позиция закрыта — состояние очищено.
	require.Nil(t, s.state.openOrder, "после закрытия восстановленная позиция снята")
}
