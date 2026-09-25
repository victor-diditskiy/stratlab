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
	// Свеча открытия close=123.45 — сигнал должен нести именно её close; закрытие (winClose) — 200.
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 123.45), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winClose, 200), openPos("BUY"), false))

	require.Len(t, bt.signals, 2)
	require.Equal(t, events.IntentOpen, bt.signals[0].Intent)
	require.Equal(t, v1.Side_SIDE_BUY, bt.signals[0].Side)
	require.Equal(t, testSymbol, bt.signals[0].Symbol)
	// t-34 (task-3.1): сигнал несёт close-цену свечи сигнала (вход и выход одинаково, треб. 5/§5).
	require.NotNil(t, bt.signals[0].Price, "open-сигнал несёт close-цену")
	require.Equal(t, 123.45, *bt.signals[0].Price, "close-цена свечи открытия (не SMA/koef)")

	require.Equal(t, events.IntentClose, bt.signals[1].Intent)
	require.Equal(t, v1.Side_SIDE_SELL, bt.signals[1].Side)
	require.Equal(t, testSymbol, bt.signals[1].Symbol)
	require.NotNil(t, bt.signals[1].Price, "close-сигнал несёт close-цену")
	require.Equal(t, 200.0, *bt.signals[1].Price, "close-цена свечи закрытия")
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
