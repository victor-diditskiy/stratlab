package universal_classic

import (
	"context"
	"testing"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/engine"
	enginemock "github.com/victor-diditskiy/finam-downloader/internal/trading_system/engine/mock"
)

// TestUniversalClassic_EmitsOpenAndCloseEvents проверяет, что при открытии и закрытии сделки
// стратегия эмитит события ордера и позиции в внедрённый эмиттер (R3, AC-HAPPY.7/8).
// При отсутствии эмиттера (nil) вызовов не происходит — поведение стратегии не меняется.
func TestUniversalClassic_EmitsOpenAndCloseEvents(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	s, op, _ := newUniversalClassic(ctrl)

	// Эмиттер событий
	em := enginemock.NewMockPositionEventEmitter(ctrl)

	buyOrder := &orders.Order{Side: v1.Side_SIDE_BUY, Symbol: testSymbol}
	buyState := &orders.OrderState{OrderId: "open-1"}
	sellOrder := &orders.Order{Side: v1.Side_SIDE_SELL, Symbol: testSymbol}
	sellState := &orders.OrderState{OrderId: "close-1"}

	gomock.InOrder(
		// Открытие: сначала ордер, затем позиция открыта.
		em.EXPECT().OnOrderPlaced(gomock.Any(), gomock.Any()).Do(func(_ context.Context, ev engine.OrderPlacedEvent) {
			require.Equal(t, testSymbol, ev.Symbol)
			require.Equal(t, v1.Side_SIDE_BUY, ev.Side)
			require.Same(t, buyOrder, ev.Order)
			require.Same(t, buyState, ev.State)
		}),
		em.EXPECT().OnPositionOpened(gomock.Any(), gomock.Any()).Do(func(_ context.Context, ev engine.PositionOpenedEvent) {
			require.Equal(t, testSymbol, ev.Symbol)
			require.Equal(t, v1.Side_SIDE_BUY, ev.Side)
		}),
		// Закрытие: сначала ордер, затем позиция закрыта.
		em.EXPECT().OnOrderPlaced(gomock.Any(), gomock.Any()).Do(func(_ context.Context, ev engine.OrderPlacedEvent) {
			require.Equal(t, v1.Side_SIDE_SELL, ev.Side)
			require.Same(t, sellOrder, ev.Order)
		}),
		em.EXPECT().OnPositionClosed(gomock.Any(), gomock.Any()).Do(func(_ context.Context, ev engine.PositionClosedEvent) {
			require.Equal(t, testSymbol, ev.Symbol)
			require.Equal(t, v1.Side_SIDE_SELL, ev.Side)
			require.Same(t, sellOrder, ev.Order)
		}),
	)

	// Открывающий BUY, закрывающий SELL.
	op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).Return(buyOrder, buyState, nil).Times(1)
	op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(sellOrder, sellState, nil).Times(1)

	s.SetPositionEventEmitter(em)

	startHist := smaHist(100)
	bullish := smaHist(150) // koef=0.5 → BUY
	require.NoError(t, handleDayWithHist(t, s, startHist, bullish, 0))
}

// TestUniversalClassic_NoEmitterDoesNotEmit проверяет, что без эмиттера стратегия работает
// штатно (вызов эмиттера с nil не паникует и ничего не эмитит).
func TestUniversalClassic_NoEmitterDoesNotEmit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	s, op, _ := newUniversalClassic(ctrl)
	// Эмиттер не внедряем — остаётся nil.

	buyOrder := &orders.Order{Side: v1.Side_SIDE_BUY, Symbol: testSymbol}
	buyState := &orders.OrderState{OrderId: "open-1"}
	sellOrder := &orders.Order{Side: v1.Side_SIDE_SELL, Symbol: testSymbol}
	sellState := &orders.OrderState{OrderId: "close-1"}

	op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).Return(buyOrder, buyState, nil).Times(1)
	op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(sellOrder, sellState, nil).Times(1)

	startHist := smaHist(100)
	bullish := smaHist(150)
	require.NoError(t, handleDayWithHist(t, s, startHist, bullish, 0))
}
