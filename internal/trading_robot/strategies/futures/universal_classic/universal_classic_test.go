package universal_classic

import (
	"context"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

const testTicker = "SiH6"

// Временные окна стратегии — минуты от 00:00.
const (
	winStart = 600 // 10:00 — StartWindow
	winEnd   = 630 // 10:30 — EndWindow
	winOpen  = 660 // 11:00 — OpenDealTime
	winClose = 720 // 12:00 — CloseDealTime
)

var testSymbol = testTicker + "@RTSX"

// recordingBus — фейк шины, собирающий опубликованные сигналы (вместо OrderPlacer-мока).
type recordingBus struct {
	signals []*events.StrategySignal
}

func (b *recordingBus) Publish(_ context.Context, ev events.Event) error {
	if s, ok := ev.(*events.StrategySignal); ok {
		b.signals = append(b.signals, s)
	}
	return nil
}

func newUniversalClassic(bt *recordingBus) (*FuturesUniversalClassic, *trading_system.FuturesSimpleConfig) {
	cfg := &trading_system.FuturesSimpleConfig{
		StartWindowTime: winStart,
		EndWindowTime:   winEnd,
		OpenDealTime:    winOpen,
		CloseDealTime:   winClose,
		// BUY при koef >= 0.5, SELL при koef <= -0.5; между ними сторона не
		// определена → сделка пропускается.
		LongThreshold:  0.5,
		ShortThreshold: -0.5,
	}
	return NewFuturesUniversalClassic(bt, cfg, nil), cfg
}

// candleAt возвращает свечу на день dayOffset (от 2026-01-05) и минуту от 00:00.
func candleAt(dayOffset, mins int, close float64) *store.PriceCandle {
	return &store.PriceCandle{
		Ticker:   testTicker,
		Datetime: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC).AddDate(0, 0, dayOffset).Add(time.Duration(mins) * time.Minute),
		Close:    close,
	}
}

// historyFromCloses строит историю с равными ценами: SMA окон совпадают → koef = 0.
func historyFromCloses(closes ...float64) *engine.PriceHistory {
	ph := &engine.PriceHistory{
		Map:   make(map[string]*store.PriceCandle),
		Slice: make([]*store.PriceCandle, 0, len(closes)),
	}
	for i, c := range closes {
		ph.Slice = append(ph.Slice, candleAt(0, i, c))
	}
	return ph
}

// smaHist строит историю из однородных цен: CalculateSMA вернёт ровно closeVal.
func smaHist(closeVal float64) *engine.PriceHistory {
	ph := &engine.PriceHistory{
		Map:   make(map[string]*store.PriceCandle),
		Slice: make([]*store.PriceCandle, 0, 6),
	}
	for i := 0; i < 6; i++ {
		ph.Slice = append(ph.Slice, candleAt(0, i, closeVal))
	}
	return ph
}

// openPos возвращает открытую позицию заданной стороны (для передачи в HandleCandle).
func openPos(side string) *store.FinamPosition {
	return &store.FinamPosition{Side: side, Status: store.PositionStatusOpen}
}

// lastSignalOf возвращает последний сигнал заданного интента.
func lastSignalOf(bus *recordingBus, intent events.Intent) (*events.StrategySignal, bool) {
	for i := len(bus.signals) - 1; i >= 0; i-- {
		if bus.signals[i].Intent == intent {
			return bus.signals[i], true
		}
	}
	return nil, false
}

func forwardAll(bus *recordingBus) (opens, closes int) {
	for _, s := range bus.signals {
		switch s.Intent {
		case events.IntentOpen:
			opens++
		case events.IntentClose:
			closes++
		}
	}
	return opens, closes
}

// ---------- Сценарий 1: пропущена свеча StartWindow ----------

func TestUniversalClassic_SkipStartWindowCandle(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.Nil(t, s.state.startWindowSMA)

	// EndWindow приходит, но startWindowSMA == nil → koef не вычисляется (nil-guard).
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winEnd, 100), nil, false))
	require.Nil(t, s.state.koef)

	// OpenDealTime: koef == nil → блок пропущен, сигнала нет.
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winOpen, 100), nil, false))

	// CloseDealTime: нет открытой позиции → закрытие не публикуется (и нет ошибки).
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winClose, 100), nil, false))

	opens, closes := forwardAll(bt)
	require.Zero(t, opens)
	require.Zero(t, closes)
}

// ---------- Сценарий 2: пропущена свеча EndWindow ----------

func TestUniversalClassic_SkipEndWindowCandle(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winStart, 100), nil, false))
	require.NotNil(t, s.state.startWindowSMA)

	// EndWindow-свечи нет → endWindowSMA и koef не установлены.
	require.Nil(t, s.state.endWindowSMA)
	require.Nil(t, s.state.koef)

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winOpen, 100), nil, false))

	opens, closes := forwardAll(bt)
	require.Zero(t, opens)
	require.Zero(t, closes)
}

// ---------- Сценарий 3: пропущена свеча OpenDealTime ----------

func TestUniversalClassic_SkipOpenDealTimeCandle(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winStart, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winEnd, 100), nil, false))
	require.NotNil(t, s.state.koef)

	// OpenDealTime-свечи нет → открывающий сигнал НЕ публиковался.
	opens, _ := forwardAll(bt)
	require.Zero(t, opens)
}

// ---------- Сценарий: пропуск открытия при koef между порогами ----------

func TestUniversalClassic_SkipDealWhenKoefBetweenThresholds(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	// koef = (120-100)/100 = 0.2 → 0.2 < 0.5 (Long) и > -0.5 (Short) → сторона не определена.
	startHist := smaHist(100)
	neutral := smaHist(120)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, neutral, candleAt(0, winEnd, 100), nil, false))
	require.NotNil(t, s.state.koef)
	require.Equal(t, v1.Side_SIDE_UNSPECIFIED, s.getOpenSide())

	// OpenDealTime: сторона не определена → сигнал открытия НЕ публикуется.
	require.NoError(t, s.HandleCandle(ctx, neutral, candleAt(0, winOpen, 100), nil, false))

	opens, _ := forwardAll(bt)
	require.Zero(t, opens)
}

// ---------- Сценарий 4: полный день — открытие и закрытие ----------

func TestUniversalClassic_OpenThenClose(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	startHist := smaHist(100)
	bullish := smaHist(150) // endSMA=150 → koef=0.5 → BUY

	ctx := context.Background()
	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winEnd, 100), nil, false))

	// OpenDealTime: нет позиции → публикуется IntentOpen BUY; окна SMA сбрасываются.
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 100), nil, false))
	openSig, ok := lastSignalOf(bt, events.IntentOpen)
	require.True(t, ok, "ожидался IntentOpen")
	require.Equal(t, testSymbol, openSig.Symbol)
	require.Equal(t, v1.Side_SIDE_BUY, openSig.Side)
	require.Equal(t, size, openSig.Size)
	require.NotEqual(t, uuid.Nil, openSig.RequestID, "каждый сигнал несёт уникальный RequestID")
	require.Nil(t, s.state.startWindowSMA)
	require.Nil(t, s.state.endWindowSMA)

	// CloseDealTime: есть открытая BUY-позиция → публикуется IntentClose SELL (обратная сторона).
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winClose, 100), openPos("BUY"), false))
	closeSig, ok := lastSignalOf(bt, events.IntentClose)
	require.True(t, ok, "ожидался IntentClose")
	require.Equal(t, testSymbol, closeSig.Symbol)
	require.Equal(t, v1.Side_SIDE_SELL, closeSig.Side, "AC-EDGE.12: сторона закрытия обратна открытию")
	require.Nil(t, s.state.koef, "после закрытия koef сбрасывается")
}

// ---------- Сценарий: не открываем повторно, если позиция уже открыта ----------

func TestUniversalClassic_NoReopenWhenPositionOpen(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	startHist := smaHist(100)
	bullish := smaHist(150)
	ctx := context.Background()

	// Полный день с уже открытой BUY-позицией (восстановлена), переданной в HandleCandle:
	// на OpenDealTime position != nil → открытие НЕ публикуется; на close → закрытие.
	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100), openPos("BUY"), false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winEnd, 100), openPos("BUY"), false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 100), openPos("BUY"), false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winClose, 100), openPos("BUY"), false))

	opens, closes := forwardAll(bt)
	require.Zero(t, opens, "при открытой позиции повторное открытие не публикуется (gap_1)")
	require.Equal(t, 1, closes)
}

// ---------- Сценарий 5: закрытие с SELL-позиции (обратная сторона) ----------

func TestUniversalClassic_CloseSellPositionUsesBuy(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	// Позиция SELL → закрытие BUY.
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winClose, 100), openPos("SELL"), false))
	closeSig, ok := lastSignalOf(bt, events.IntentClose)
	require.True(t, ok)
	require.Equal(t, v1.Side_SIDE_BUY, closeSig.Side)
}

// ---------- Сценарий: неизвестная сторона позиции → закрытие пропускается ----------

func TestUniversalClassic_UnknownPositionSideSkipsClose(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winClose, 100), openPos("FOO"), false))

	closes := 0
	for _, sig := range bt.signals {
		if sig.Intent == events.IntentClose {
			closes++
		}
	}
	require.Zero(t, closes, "закрытие с неизвестной стороной позиции не публикуется")
}

// ---------- Сценарий 6: закрытие только для status = open (26g) ----------

// TestUniversalClassic_NoCloseForPending — по pending-позиции (активная неисполненная заявка)
// закрытие НЕ генерируется на CloseDealTime (26g, треб. 14): нет фактического исполнения.
func TestUniversalClassic_NoCloseForPending(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	// status = pending (восстановленная позиция с активной заявкой) — закрытие не публикуется.
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winClose, 100), &store.FinamPosition{Side: "BUY", Status: store.PositionStatusPending}, false))

	closes := 0
	for _, sig := range bt.signals {
		if sig.Intent == events.IntentClose {
			closes++
		}
	}
	require.Zero(t, closes, "закрытие по pending-позиции не публикуется (26g)")
}

// TestUniversalClassic_NoCloseForDraft — по draft-статусу закрытие не генерируется (26g).
func TestUniversalClassic_NoCloseForDraft(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winClose, 100), &store.FinamPosition{Side: "BUY", Status: store.PositionStatusDraft}, false))

	closes := 0
	for _, sig := range bt.signals {
		if sig.Intent == events.IntentClose {
			closes++
		}
	}
	require.Zero(t, closes, "закрытие по draft не публикуется (26g)")
}
