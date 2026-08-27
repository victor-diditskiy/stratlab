package strategy

import (
	"context"
	"errors"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"

	clientmock "github.com/victor-diditskiy/finam-downloader/internal/finam/client/mock"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	ommock "github.com/victor-diditskiy/finam-downloader/internal/trading_system/order_management/mock"
)

const testSymbol = "SBER@MISX"

// ---------- Хелперы ----------

func boolPtr(v bool) *bool { return &v }

// newFilteredTrend создаёт стратегию с замоканным OrderPlacer.
func newFilteredTrend(ctrl *gomock.Controller, shortMA, longMA int) (*FilteredTrendV1, *ommock.MockOrderPlacer) {
	op := ommock.NewMockOrderPlacer(ctrl)
	s := NewFilteredTrendV1(nil, op, testSymbol, shortMA, longMA)
	return s, op
}

// newRunFilteredTrend создаёт стратегию с замоканными провайдером свечей и OrderPlacer.
func newRunFilteredTrend(ctrl *gomock.Controller, shortMA, longMA int) (*FilteredTrendV1, *clientmock.MockLatestCandlesProvider, *ommock.MockOrderPlacer) {
	lcp := clientmock.NewMockLatestCandlesProvider(ctrl)
	op := ommock.NewMockOrderPlacer(ctrl)
	s := NewFilteredTrendV1(lcp, op, testSymbol, shortMA, longMA)
	return s, lcp, op
}

func candleAt(dt time.Time, close float64) *store.PriceCandle {
	return &store.PriceCandle{Datetime: dt, Close: close}
}

// historyFromCloses строит историю свечей с последовательными датами (раз в минуту).
func historyFromCloses(closes ...float64) []*store.PriceCandle {
	history := make([]*store.PriceCandle, 0, len(closes))
	for i, c := range closes {
		history = append(history, candleAt(time.Date(2026, 1, 1, 10, i, 0, 0, time.UTC), c))
	}
	return history
}

func okOrderResult() (*orders.Order, *orders.OrderState, error) {
	return &orders.Order{}, &orders.OrderState{}, nil
}

// ---------- processBar ----------

func TestFilteredTrendV1_ProcessBar_InsufficientHistory(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, _ := newFilteredTrend(ctrl, 5, 10)
	bar := candleAt(time.Now(), 3)

	t.Run("обе MA равны нулю", func(t *testing.T) {
		history := historyFromCloses(1, 2, 3) // len 3 < и shortMA и longMA
		err := s.processBar(context.Background(), history, bar)
		require.NoError(t, err)
		require.Nil(t, s.prevBullish, "базовая линия не должна выставляться при нехватке истории")
	})

	t.Run("shortMA готова, longMA равна нулю", func(t *testing.T) {
		// shortMA=5, longMA=10, история из 7 свечей
		hist := historyFromCloses(1, 2, 3, 4, 5, 6, 7)
		err := s.processBar(context.Background(), hist, bar)
		require.NoError(t, err)
		require.Nil(t, s.prevBullish)
	})
}

func TestFilteredTrendV1_ProcessBar_FirstBarSetsBaseline(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("бычья базовая линия", func(t *testing.T) {
		s, _ := newFilteredTrend(ctrl, 2, 3)
		bar := candleAt(time.Now(), 5)
		hist := historyFromCloses(1, 2, 3, 4, 5) // shortMA=4.5 > longMA=4 → bullish
		err := s.processBar(context.Background(), hist, bar)
		require.NoError(t, err)
		require.NotNil(t, s.prevBullish)
		require.True(t, *s.prevBullish)
		require.False(t, s.hasPosition, "на первой свече сделка не открывается")
	})

	t.Run("медвежья базовая линия", func(t *testing.T) {
		s, _ := newFilteredTrend(ctrl, 2, 3)
		bar := candleAt(time.Now(), 1)
		hist := historyFromCloses(5, 4, 3, 2, 1) // shortMA=1.5 < longMA=2 → bearish
		err := s.processBar(context.Background(), hist, bar)
		require.NoError(t, err)
		require.NotNil(t, s.prevBullish)
		require.False(t, *s.prevBullish)
		require.False(t, s.hasPosition)
	})
}

func TestFilteredTrendV1_ProcessBar_SameTrendNoTrade(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("тренд остаётся бычьим — без сделок", func(t *testing.T) {
		s, _ := newFilteredTrend(ctrl, 2, 3)
		s.prevBullish = boolPtr(true)
		hist := historyFromCloses(1, 2, 3, 4, 5) // bullish
		err := s.processBar(context.Background(), hist, candleAt(time.Now(), 5))
		require.NoError(t, err)
		require.True(t, *s.prevBullish, "направление тренда не меняется")
		require.False(t, s.hasPosition)
	})

	t.Run("тренд остаётся медвежьим — без сделок", func(t *testing.T) {
		s, _ := newFilteredTrend(ctrl, 2, 3)
		s.prevBullish = boolPtr(false)
		hist := historyFromCloses(5, 4, 3, 2, 1) // bearish
		err := s.processBar(context.Background(), hist, candleAt(time.Now(), 1))
		require.NoError(t, err)
		require.False(t, *s.prevBullish)
		require.False(t, s.hasPosition)
	})
}

func TestFilteredTrendV1_ProcessBar_BullishCrossOpenLong(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op := newFilteredTrend(ctrl, 2, 3)
	s.prevBullish = boolPtr(false) // был медвежий тренд

	op.EXPECT().
		PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).
		Return(okOrderResult())

	hist := historyFromCloses(1, 2, 3, 4, 5) // bullish перелом
	err := s.processBar(context.Background(), hist, candleAt(time.Now(), 5))
	require.NoError(t, err)
	require.True(t, s.hasPosition, "после бычьего перелома открывается лонг")
	require.True(t, *s.prevBullish, "после перелома фиксируется новое направление")
}

func TestFilteredTrendV1_ProcessBar_BearishCrossCloseLongThenOpenShort(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op := newFilteredTrend(ctrl, 2, 3)
	s.prevBullish = boolPtr(true)
	s.hasPosition = true // были в лонге

	// Закрытие лонга (SELL) и открытие шорта (SELL) — строго по порядку
	gomock.InOrder(
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(okOrderResult()),
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(okOrderResult()),
	)

	hist := historyFromCloses(5, 4, 3, 2, 1) // bearish перелом
	err := s.processBar(context.Background(), hist, candleAt(time.Now(), 1))
	require.NoError(t, err)
	require.True(t, s.hasPosition, "закрыли лонг и открыли шорт — позиция снова есть")
	require.False(t, *s.prevBullish)
}

func TestFilteredTrendV1_ProcessBar_BearishCrossNoPositionOpenShort(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op := newFilteredTrend(ctrl, 2, 3)
	s.prevBullish = boolPtr(true)
	s.hasPosition = false // позиции нет, просто тренд сменился

	op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(okOrderResult())

	hist := historyFromCloses(5, 4, 3, 2, 1)
	err := s.processBar(context.Background(), hist, candleAt(time.Now(), 1))
	require.NoError(t, err)
	require.True(t, s.hasPosition)
	require.False(t, *s.prevBullish)
}

func TestFilteredTrendV1_ProcessBar_OpenOrderError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op := newFilteredTrend(ctrl, 2, 3)
	s.prevBullish = boolPtr(false)

	op.EXPECT().
		PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).
		Return(nil, nil, errors.New("order rejected"))

	hist := historyFromCloses(1, 2, 3, 4, 5)
	err := s.processBar(context.Background(), hist, candleAt(time.Now(), 5))
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to open position")
	require.False(t, s.hasPosition, "при ошибке открытия позиция не считается открытой")
	// Направление не фиксируется → на следующей свече будет повторная попытка
	require.True(t, *s.prevBullish == false || s.prevBullish == nil)
}

func TestFilteredTrendV1_ProcessBar_CloseOrderError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, op := newFilteredTrend(ctrl, 2, 3)
	s.prevBullish = boolPtr(true)
	s.hasPosition = true

	op.EXPECT().
		PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).
		Return(nil, nil, errors.New("close failed"))

	hist := historyFromCloses(5, 4, 3, 2, 1)
	err := s.processBar(context.Background(), hist, candleAt(time.Now(), 1))
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to close position")
	require.True(t, s.hasPosition, "при ошибке закрытия позиция остаётся открытой")
	require.True(t, *s.prevBullish, "направление при ошибке не переключается — будет повтор")
}

// ---------- openPosition ----------

func TestFilteredTrendV1_OpenPosition(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("открытие лонга", func(t *testing.T) {
		s, op := newFilteredTrend(ctrl, 2, 3)
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).Return(okOrderResult())
		err := s.openPosition(context.Background(), true, 100)
		require.NoError(t, err)
		require.True(t, s.hasPosition)
	})

	t.Run("открытие шорта", func(t *testing.T) {
		s, op := newFilteredTrend(ctrl, 2, 3)
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(okOrderResult())
		err := s.openPosition(context.Background(), false, 100)
		require.NoError(t, err)
		require.True(t, s.hasPosition)
	})

	t.Run("позиция уже открыта — ошибка", func(t *testing.T) {
		s, _ := newFilteredTrend(ctrl, 2, 3)
		s.hasPosition = true
		err := s.openPosition(context.Background(), true, 100)
		require.EqualError(t, err, "position already open")
		require.True(t, s.hasPosition)
	})

	t.Run("ошибка размещения заявки — позиция не открывается", func(t *testing.T) {
		s, op := newFilteredTrend(ctrl, 2, 3)
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).
			Return(nil, nil, errors.New("no funds"))
		err := s.openPosition(context.Background(), true, 100)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to place order")
		require.False(t, s.hasPosition)
	})
}

// ---------- closePosition ----------

func TestFilteredTrendV1_ClosePosition(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("закрытие лонга (SELL)", func(t *testing.T) {
		s, op := newFilteredTrend(ctrl, 2, 3)
		s.hasPosition = true
		// в лонге, тренд сменился на медвежий (isBullish=false) → закрываем SELL
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_SELL, testSymbol, 1).Return(okOrderResult())
		err := s.closePosition(context.Background(), false, 100)
		require.NoError(t, err)
		require.False(t, s.hasPosition)
	})

	t.Run("закрытие шорта (BUY)", func(t *testing.T) {
		s, op := newFilteredTrend(ctrl, 2, 3)
		s.hasPosition = true
		// в шорте, тренд сменился на бычий (isBullish=true) → закрываем BUY
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).Return(okOrderResult())
		err := s.closePosition(context.Background(), true, 100)
		require.NoError(t, err)
		require.False(t, s.hasPosition)
	})

	t.Run("закрытие без позиции — ошибка", func(t *testing.T) {
		s, _ := newFilteredTrend(ctrl, 2, 3)
		err := s.closePosition(context.Background(), true, 100)
		require.EqualError(t, err, " position not opened")
		require.False(t, s.hasPosition)
	})

	t.Run("ошибка размещения заявки — позиция остаётся", func(t *testing.T) {
		s, op := newFilteredTrend(ctrl, 2, 3)
		s.hasPosition = true
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).
			Return(nil, nil, errors.New("close rejected"))
		err := s.closePosition(context.Background(), true, 100)
		require.Error(t, err)
		require.True(t, s.hasPosition)
	})
}

// ---------- placeOrder ----------

func TestFilteredTrendV1_PlaceOrder(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("успешное размещение", func(t *testing.T) {
		s, op := newFilteredTrend(ctrl, 2, 3)
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).Return(okOrderResult())
		err := s.placeOrder(context.Background(), v1.Side_SIDE_BUY, 1)
		require.NoError(t, err)
	})

	t.Run("ошибка в OrderPlacer", func(t *testing.T) {
		s, op := newFilteredTrend(ctrl, 2, 3)
		op.EXPECT().PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).
			Return(nil, nil, errors.New("network error"))
		err := s.placeOrder(context.Background(), v1.Side_SIDE_BUY, 1)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to place order for SBER@MISX")
	})
}

// ---------- OnBar / GetPriceChannel ----------

func TestFilteredTrendV1_OnBar_GetPriceChannel(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, _ := newFilteredTrend(ctrl, 2, 3)
	s.priceCh = make(chan provider.BarEvent, 1)

	ev := provider.BarEvent{Ticker: testSymbol, Candle: candleAt(time.Now(), 5)}
	s.OnBar(context.Background(), ev)

	ch := s.GetPriceChannel()
	require.NotNil(t, ch)
	select {
	case got := <-ch:
		require.Equal(t, ev, got)
	case <-time.After(time.Second):
		t.Fatal("событие не доставлено в канал")
	}
}

// ---------- Run ----------

func TestFilteredTrendV1_Run_ReturnsNilWhenChannelNil(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, lcp, _ := newRunFilteredTrend(ctrl, 2, 3)
	s.priceMu.Lock()
	s.priceCh = nil
	s.priceMu.Unlock()

	// Провайдер не должен вызываться, если канал не установлен
	lcp.EXPECT().ForLastDays(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

	err := s.Run(context.Background())
	require.NoError(t, err)
}

func TestFilteredTrendV1_Run_ProviderError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, lcp, _ := newRunFilteredTrend(ctrl, 2, 3)

	lcp.EXPECT().
		ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return(nil, errors.New("no candles"))

	err := s.Run(context.Background())
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to fetch latest candles from provider")
}

func TestFilteredTrendV1_Run_ChannelClosed(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, lcp, _ := newRunFilteredTrend(ctrl, 2, 3)

	lcp.EXPECT().
		ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return([]*store.PriceCandle{}, nil)

	ch := make(chan provider.BarEvent)
	close(ch)
	s.priceMu.Lock()
	s.priceCh = ch
	s.priceMu.Unlock()

	done := make(chan error, 1)
	go func() { done <- s.Run(context.Background()) }()

	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(2 * time.Second):
		t.Fatal("Run не завершился при закрытом канале")
	}
}

func TestFilteredTrendV1_Run_ContextCancelled(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, lcp, _ := newRunFilteredTrend(ctrl, 2, 3)

	lcp.EXPECT().
		ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return([]*store.PriceCandle{}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	cancel()

	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(2 * time.Second):
		t.Fatal("Run не завершился по отмене контекста")
	}
}

func TestFilteredTrendV1_Run_SkipsErrorEvents(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, lcp, _ := newRunFilteredTrend(ctrl, 2, 3)

	lcp.EXPECT().
		ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return([]*store.PriceCandle{}, nil)

	// Ошибка в событии НЕ должна приводить к падению Run или к заявкам
	ch := make(chan provider.BarEvent, 2)
	s.priceMu.Lock()
	s.priceCh = ch
	s.priceMu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()

	ch <- provider.BarEvent{Ticker: testSymbol, Error: errors.New("stream hiccup")}
	// Даём Run обработать событие с ошибкой
	time.Sleep(50 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(2 * time.Second):
		t.Fatal("Run не завершился")
	}
	// заявок быть не должно — иначе gomock упадёт на Finish
}

func TestFilteredTrendV1_Run_FullFlow_BullishCrossOpenLong(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	s, lcp, op := newRunFilteredTrend(ctrl, 2, 3)

	// Начальная история: 6 свечей, медвежий тренд (shortMA=5.5 < longMA=6)
	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	history := []*store.PriceCandle{
		candleAt(base, 10),
		candleAt(base.Add(time.Minute), 9),
		candleAt(base.Add(2*time.Minute), 8),
		candleAt(base.Add(3*time.Minute), 7),
		candleAt(base.Add(4*time.Minute), 6),
		candleAt(base.Add(5*time.Minute), 5),
	}
	lcp.EXPECT().
		ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return(history, nil)

	buySignal := make(chan struct{}, 1)
	op.EXPECT().
		PlaceOrder(gomock.Any(), v1.Side_SIDE_BUY, testSymbol, 1).
		DoAndReturn(func(context.Context, v1.Side, string, int) (*orders.Order, *orders.OrderState, error) {
			buySignal <- struct{}{}
			return okOrderResult()
		})

	ch := make(chan provider.BarEvent, 4)
	s.priceMu.Lock()
	s.priceCh = ch
	s.priceMu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()

	// Свеча 1: первый бар — фиксируем медвежью базу, сделки нет
	ch <- provider.BarEvent{Ticker: testSymbol, Candle: candleAt(base.Add(6*time.Minute), 5)}
	// Свеча 2: бычий перелом → открытие лонга (BUY)
	ch <- provider.BarEvent{Ticker: testSymbol, Candle: candleAt(base.Add(7*time.Minute), 20)}

	select {
	case <-buySignal:
		// заявка на покупку размещена
	case <-time.After(2 * time.Second):
		t.Fatal("не дождались открытия лонга")
	}

	cancel()
	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(2 * time.Second):
		t.Fatal("Run не завершился после отмены")
	}
	require.True(t, s.hasPosition)
}

// ---------- Helpers ----------

func TestHelper_CalculateMA(t *testing.T) {
	h := historyFromCloses(1, 2, 3, 4)

	t.Run("пустая история", func(t *testing.T) {
		require.Zero(t, calculateMA(nil, 2))
	})

	t.Run("история короче периода", func(t *testing.T) {
		require.Zero(t, calculateMA(historyFromCloses(1, 2), 3))
	})

	t.Run("период равен длине истории", func(t *testing.T) {
		require.Equal(t, 2.5, calculateMA(h, 4)) // (1+2+3+4)/4
	})

	t.Run("обычный расчёт последних N свечей", func(t *testing.T) {
		require.Equal(t, 3.5, calculateMA(h, 2)) // (3+4)/2
	})

	t.Run("single candle period 1", func(t *testing.T) {
		require.Equal(t, 42.0, calculateMA(historyFromCloses(42), 1))
	})
}

func TestHelper_HasPriceInHistory(t *testing.T) {
	dt := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	h := &PriceHistory{Map: make(map[string]*store.PriceCandle)}
	h.Map[dt.Format(time.RFC3339)] = candleAt(dt, 5)

	require.True(t, hasPriceInHistory(h, candleAt(dt, 5)))
	require.False(t, hasPriceInHistory(h, candleAt(dt.Add(time.Minute), 5)))
}

func TestHelper_AddPriceToHistory(t *testing.T) {
	dt := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	h := &PriceHistory{Map: make(map[string]*store.PriceCandle)}

	addPriceToHistory(h, candleAt(dt, 5))
	require.Len(t, h.Slice, 1)
	require.Len(t, h.Map, 1)

	t.Run("повторная вставка той же свечи игнорируется", func(t *testing.T) {
		addPriceToHistory(h, candleAt(dt, 5))
		require.Len(t, h.Slice, 1)
		require.Len(t, h.Map, 1)
	})

	t.Run("добавление новой свечи", func(t *testing.T) {
		addPriceToHistory(h, candleAt(dt.Add(time.Minute), 6))
		require.Len(t, h.Slice, 2)
		require.Len(t, h.Map, 2)
	})
}
