package universal_classic

import (
	"context"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/engine"
	ommock "github.com/victor-diditskiy/finam-downloader/internal/trading_system/order_management/mock"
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

func newUniversalClassic(ctrl *gomock.Controller) (*FuturesUniversalClassic, *ommock.MockOrderPlacer, *trading_system.FuturesSimpleConfig) {
	op := ommock.NewMockOrderPlacer(ctrl)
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
	return NewFuturesUniversalClassic(op, cfg), op, cfg
}

// candleAt возвращает свечу на день dayOffset (от 2026-01-05) и минуту от 00:00.
func candleAt(dayOffset, mins int, close float64) *store.PriceCandle {
	return &store.PriceCandle{
		Ticker:   testTicker,
		Datetime: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC).AddDate(0, 0, dayOffset).Add(time.Duration(mins) * time.Minute),
		Close:    close,
	}
}

// historyFromCloses строит историю с равными ценами: SMA стартового и конечного окна
// совпадают → koef = 0 → сторона детерминированно BUY.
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

// smaHist строит историю из однородных цен: CalculateSMA вернёт ровно closeVal,
// что позволяет независимо задавать SMA стартового и конечного окна.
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

// handleDayWithHist прогоняет полный торговый день (start→end→open→close) и возвращает
// ошибку со свечи CloseDealTime. startHist используется для стартового окна, endHist — для
// конечного (их SMA задают koef → сторону открытия сделки).
func handleDayWithHist(t *testing.T, s *FuturesUniversalClassic, startHist, endHist *engine.PriceHistory, day int) error {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(day, winStart, 100)))
	require.NoError(t, s.HandleCandle(ctx, endHist, candleAt(day, winEnd, 100)))
	require.NoError(t, s.HandleCandle(ctx, endHist, candleAt(day, winOpen, 100)))
	return s.HandleCandle(ctx, endHist, candleAt(day, winClose, 100))
}

// ---------- Сценарий 1: пропущена свеча StartWindow ----------

func TestUniversalClassic_SkipStartWindowCandle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op, _ := newUniversalClassic(ctrl)

	// Сделка не должна открываться вовсе.
	op.EXPECT().PlaceOrder(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	// StartWindow-свечи нет → startWindowSMA не установлен.
	require.Nil(t, s.state.startWindowSMA)

	// EndWindow приходит, но startWindowSMA == nil → koef не вычисляется (nil-guard).
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winEnd, 100)))
	require.Nil(t, s.state.koef)

	// OpenDealTime: koef == nil → блок пропущен, ордер не ставится.
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winOpen, 100)))
	require.Nil(t, s.state.openOrder)

	// CloseDealTime: нет открытой позиции → ошибка.
	err := s.HandleCandle(ctx, hist, candleAt(0, winClose, 100))
	require.Error(t, err)
	require.Contains(t, err.Error(), "no open order")
}

// ---------- Сценарий 2: пропущена свеча EndWindow ----------

func TestUniversalClassic_SkipEndWindowCandle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op, _ := newUniversalClassic(ctrl)

	op.EXPECT().PlaceOrder(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	// StartWindow приходит → startWindowSMA установлен.
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winStart, 100)))
	require.NotNil(t, s.state.startWindowSMA)

	// EndWindow-свечи нет → endWindowSMA и koef не установлены.
	require.Nil(t, s.state.endWindowSMA)
	require.Nil(t, s.state.koef)

	// OpenDealTime: koef == nil → сделка не открывается.
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winOpen, 100)))
	require.Nil(t, s.state.openOrder)

	// CloseDealTime: нет открытой позиции → ошибка.
	err := s.HandleCandle(ctx, hist, candleAt(0, winClose, 100))
	require.Error(t, err)
	require.Contains(t, err.Error(), "no open order")
}

// ---------- Сценарий 3: пропущена свеча OpenDealTime ----------

func TestUniversalClassic_SkipOpenDealTimeCandle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op, _ := newUniversalClassic(ctrl)

	op.EXPECT().PlaceOrder(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	// Стартовое и конечное окна приходят → koef вычислен, но...
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winStart, 100)))
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winEnd, 100)))
	require.NotNil(t, s.state.koef)

	// OpenDealTime-свечи нет → открывающий ордер НЕ ставился.
	require.Nil(t, s.state.openOrder)

	// CloseDealTime: открытой позиции нет → ошибка.
	err := s.HandleCandle(ctx, hist, candleAt(0, winClose, 100))
	require.Error(t, err)
	require.Contains(t, err.Error(), "no open order")
}

// ---------- Сценарий 4: пропущена свеча CloseDealTime ----------

func TestUniversalClassic_SkipCloseDealTimeCandle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op, _ := newUniversalClassic(ctrl)

	buyOrder := &orders.Order{Side: v1.Side_SIDE_BUY}
	buyState := &orders.OrderState{}

	// Ожидается ТОЛЬКО открывающий ордер (SELL на закрытие не должен случиться).
	op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).
		Return(buyOrder, buyState, nil).Times(1)

	bulish := smaHist(150) // endSMA=150 → koef=0.5 → BUY
	startHist := smaHist(100)
	ctx := context.Background()

	// start → end → open: koef вычислен (0.5 ≥ 0.5 → BUY), сделка открыта.
	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100)))
	require.NoError(t, s.HandleCandle(ctx, bulish, candleAt(0, winEnd, 100)))
	require.NoError(t, s.HandleCandle(ctx, bulish, candleAt(0, winOpen, 100)))
	require.NotNil(t, s.state.openOrder)
	require.Equal(t, v1.Side_SIDE_BUY, s.state.openOrder.Side)

	// CloseDealTime-свечи нет → закрывающий ордер не ставился (PlaceOrder вызван ровно 1 раз).
}

// ---------- Сценарий: пропуск сделки при koef между порогами ----------

func TestUniversalClassic_SkipDealWhenKoefBetweenThresholds(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op, _ := newUniversalClassic(ctrl)

	// Сделка не должна открываться (side == UNSPECIFIED → без ордера).
	op.EXPECT().PlaceOrder(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

	// koef = (120-100)/100 = 0.2 → 0.2 < 0.5 (Long) и 0.2 > -0.5 (Short) → сторона не определена.
	startHist := smaHist(100)
	neutral := smaHist(120)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100)))
	require.NoError(t, s.HandleCandle(ctx, neutral, candleAt(0, winEnd, 100)))
	require.NotNil(t, s.state.koef)
	require.Equal(t, v1.Side_SIDE_UNSPECIFIED, s.getOpenSide())

	// OpenDealTime: сторона не определена → открывающий ордер НЕ ставится.
	require.NoError(t, s.HandleCandle(ctx, neutral, candleAt(0, winOpen, 100)))
	require.Nil(t, s.state.openOrder)

	// CloseDealTime: открытой позиции нет → ошибка.
	err := s.HandleCandle(ctx, neutral, candleAt(0, winClose, 100))
	require.Error(t, err)
	require.Contains(t, err.Error(), "no open order")
}

// ---------- Сценарий 5: три последовательные разносторонние сделки ----------

func TestUniversalClassic_ThreeConsecutiveDeals(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op, _ := newUniversalClassic(ctrl)

	buyOrder := &orders.Order{Side: v1.Side_SIDE_BUY}
	buyState := &orders.OrderState{}
	sellOrder := &orders.Order{Side: v1.Side_SIDE_SELL}
	sellState := &orders.OrderState{}

	// Пара mock-вызовов: BUY-ордера (открытие/закрытие) и SELL-ордера.
	op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).
		Return(buyOrder, buyState, nil).Times(3)
	op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).
		Return(sellOrder, sellState, nil).Times(3)

	// startSMA всегда 100. endSMA задаёт сторону открытия:
	//   bearish: endSMA=40  → koef=(40-100)/100=-0.6 ≤ ShortThreshold → SELL
	//   bullish: endSMA=150 → koef=(150-100)/100= 0.5 ≥ LongThreshold → BUY
	startHist := smaHist(100)
	bearish := smaHist(40)  // SELL-день
	bullish := smaHist(150) // BUY-день

	// Три последовательные сделки с чередованием стороны открытия: Buy → Sell → Buy.
	days := []struct {
		side v1.Side
		hist *engine.PriceHistory
	}{
		{v1.Side_SIDE_BUY, bullish},
		{v1.Side_SIDE_SELL, bearish},
		{v1.Side_SIDE_BUY, bullish},
	}

	for i, d := range days {
		err := handleDayWithHist(t, s, startHist, d.hist, i)
		require.NoError(t, err, "день %d: закрытие сделки не должно падать", i)
		require.NotNil(t, s.state.openOrder, "день %d: ожидалась открытая позиция после close", i)
		require.Equal(t, d.side, s.state.openOrder.Side,
			"день %d: сторона открытой сделки", i)
	}
}

// Дополнительная явная проверка чередования: полная последовательность ордеров
// Buy(открытие) → Sell(закрытие) → Sell(открытие) → Buy(закрытие) → Buy(открытие) → Sell(закрытие).
func TestUniversalClassic_ThreeConsecutiveDeals_OrderFlow(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op, _ := newUniversalClassic(ctrl)

	buyOrder := &orders.Order{Side: v1.Side_SIDE_BUY}
	buyState := &orders.OrderState{}
	sellOrder := &orders.Order{Side: v1.Side_SIDE_SELL}
	sellState := &orders.OrderState{}

	startHist := smaHist(100)
	bearish := smaHist(40)
	bullish := smaHist(150)

	// гомock.InOrder: строгая последовательность размещения ордеров.
	gomock.InOrder(
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).Return(buyOrder, buyState, nil),
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(sellOrder, sellState, nil),
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(sellOrder, sellState, nil),
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).Return(buyOrder, buyState, nil),
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).Return(buyOrder, buyState, nil),
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(sellOrder, sellState, nil),
	)

	// День 1 — BUY: open BUY, close SELL.
	require.NoError(t, handleDayWithHist(t, s, startHist, bullish, 0))
	// День 2 — SELL: open SELL, close BUY.
	require.NoError(t, handleDayWithHist(t, s, startHist, bearish, 1))
	// День 3 — BUY: open BUY, close SELL.
	require.NoError(t, handleDayWithHist(t, s, startHist, bullish, 2))
}
