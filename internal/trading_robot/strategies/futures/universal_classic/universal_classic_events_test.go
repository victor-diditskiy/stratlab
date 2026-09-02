package universal_classic

import (
	"context"
	"testing"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
)

// TestUniversalClassic_PublishesOpenThenCloseSignals проверяет, что за полный торговый день
// стратегия публикует на шину ровно два сигнала: IntentOpen (BUY) и затем IntentClose (SELL)
// — сторона закрытия обратна стороне открытия (треб. 14/16, gap_1, AC-EDGE.12).
func TestUniversalClassic_PublishesOpenThenCloseSignals(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	startHist := smaHist(100)
	bullish := smaHist(150) // koef=0.5 → BUY

	ctx := context.Background()
	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winEnd, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winClose, 100), openPos("BUY"), false))

	require.Len(t, bt.signals, 2)
	require.Equal(t, events.IntentOpen, bt.signals[0].Intent)
	require.Equal(t, v1.Side_SIDE_BUY, bt.signals[0].Side)
	require.Equal(t, testSymbol, bt.signals[0].Symbol)

	require.Equal(t, events.IntentClose, bt.signals[1].Intent)
	require.Equal(t, v1.Side_SIDE_SELL, bt.signals[1].Side)
	require.Equal(t, testSymbol, bt.signals[1].Symbol)
}

// TestUniversalClassic_NoCloseWithoutPosition проверяет: на CloseDealTime без открытой позиции
// закрытие НЕ публикуется (нечего закрывать) — и это НЕ ошибка (gap_1, стратегия не владеет позицией).
func TestUniversalClassic_NoCloseWithoutPosition(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winClose, 100), nil, false))
	require.Empty(t, bt.signals)
}
