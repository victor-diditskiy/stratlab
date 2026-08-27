package engine

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/golang/mock/gomock"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	clientmock "github.com/victor-diditskiy/finam-downloader/internal/finam/client/mock"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

const testSymbol = "SBER@MISX"

var sentinelErr = errors.New("boom")

// ---------- Хелперы ----------

func candleAt(dt time.Time, close float64) *store.PriceCandle {
	return &store.PriceCandle{Datetime: dt, Close: close}
}

// fakeStrategy — ручная реализация Strategy, заменяющая gomock-мок.
// gomock-мок Strategy импортирует пакет engine (из-за типа engine.PriceHistory),
// что создаёт импорт-цикл с white-box-тестами (package engine), поэтому здесь фейк.
type fakeStrategy struct {
	name, symbol string

	mu sync.Mutex
	// handled — свечи, переданные в HandleCandle (в порядке вызовов).
	handled []*store.PriceCandle
	// histLens — длина истории (len(Slice)) в момент каждого вызова.
	histLens []int
	// histKeys — снимок ключей карты истории в момент каждого вызова.
	histKeys [][]string

	err      error
	errTimes int          // вернуть err первые errTimes вызовов, затем nil
	failAt   map[int]bool // если не nil, вернуть err на указанных индексах вызовов (1-based), иначе успех

	emitter PositionEventEmitter // событийный sink, внедряемый движком (для теста эскалации)
}

func (f *fakeStrategy) Name() string      { return f.name }
func (f *fakeStrategy) GetSymbol() string { return f.symbol }

func (f *fakeStrategy) SetPositionEventEmitter(em PositionEventEmitter) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.emitter = em
}

func (f *fakeStrategy) HandleCandle(_ context.Context, h *PriceHistory, c *store.PriceCandle) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.handled = append(f.handled, c)
	f.histLens = append(f.histLens, len(h.Slice))
	keys := make([]string, 0, len(h.Map))
	for k := range h.Map {
		keys = append(keys, k)
	}
	f.histKeys = append(f.histKeys, keys)

	idx := len(f.handled)
	var retErr error
	if f.failAt != nil {
		if f.failAt[idx] {
			retErr = f.err
		}
	} else if f.errTimes > 0 {
		f.errTimes--
		retErr = f.err
	}

	// Эмитируем событие в sink (стратегия вызывает эмиттер в ходе обработки свечи).
	if f.emitter != nil {
		f.emitter.OnOrderPlaced(context.Background(), OrderPlacedEvent{})
	}
	return retErr
}

func (f *fakeStrategy) setErr(e error, times int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err, f.errTimes = e, times
	f.failAt = nil
}

// setFailAt задаёт ошибку на конкретных индексах вызовов HandleCandle (1-based), остальные — успех.
func (f *fakeStrategy) setFailAt(e error, idxs ...int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = e
	f.failAt = make(map[int]bool, len(idxs))
	f.errTimes = 0
	for _, i := range idxs {
		f.failAt[i] = true
	}
}

func (f *fakeStrategy) len() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.handled)
}

// hasKeyAt возвращает true, если в истории на i-м вызове HandleCandle был ключ k.
func (f *fakeStrategy) hasKeyAt(i int, k string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if i < 0 || i >= len(f.histKeys) {
		return false
	}
	for _, key := range f.histKeys[i] {
		if key == k {
			return true
		}
	}
	return false
}

type engineFixture struct {
	e     *engine
	svc   *clientmock.MockAssetService
	prov  *clientmock.MockLatestCandlesProvider
	strat *fakeStrategy
}

func newEngine(ctrl *gomock.Controller) *engineFixture {
	svc := clientmock.NewMockAssetService(ctrl)
	prov := clientmock.NewMockLatestCandlesProvider(ctrl)
	strat := &fakeStrategy{name: "fake", symbol: testSymbol}

	return &engineFixture{
		e:     New(svc, prov, strat),
		svc:   svc,
		prov:  prov,
		strat: strat,
	}
}

// readErr читает одно значение из errChan с таймаутом.
func readErr(t *testing.T, ch <-chan error) error {
	t.Helper()
	select {
	case err, ok := <-ch:
		if !ok {
			t.Fatal("errChan closed before receiving a value")
		}
		return err
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for error from errChan")
		return nil
	}
}

// waitErrClose дожидается закрытия errChan (потребляя возможные значения) с таймаутом.
func waitErrClose(t *testing.T, ch <-chan error) {
	t.Helper()
	timeout := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-timeout:
			t.Fatal("timeout waiting for errChan to close")
		}
	}
}

// assertNoErrValue проверяет, что errChan не содержит значений и не закрыт (движок жив).
func assertNoErrValue(t *testing.T, ch <-chan error) {
	t.Helper()
	select {
	case v, ok := <-ch:
		t.Fatalf("unexpected value/close on errChan: v=%v ok=%v", v, ok)
	case <-time.After(100 * time.Millisecond):
		// ok — в канале ничего нет
	}
}

// waitHandled дожидается, пока стратегия обработает n свечей.
func waitHandled(t *testing.T, fs *fakeStrategy, n int) {
	t.Helper()
	require.Eventually(t, func() bool { return fs.len() == n }, time.Second, time.Millisecond)
}

// fakeEscalatingSink — событийный sink, который после failAfter вызовов OnOrderPlaced
// эскалирует ошибку через внедрённый движком обработчик SetFailureHandler. Имитирует
// превышение порога последовательных ошибок персистентности реальным StoreEventSink.
type fakeEscalatingSink struct {
	failAfter int

	mu      sync.Mutex
	handler func(error)
	calls   int
}

func (s *fakeEscalatingSink) SetFailureHandler(fn func(error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handler = fn
}

func (s *fakeEscalatingSink) OnOrderPlaced(_ context.Context, _ OrderPlacedEvent) {
	s.mu.Lock()
	s.calls++
	n := s.calls
	h := s.handler
	s.mu.Unlock()
	if h != nil && n >= s.failAfter {
		h(errors.New("persistence boom"))
	}
}

func (s *fakeEscalatingSink) OnPositionOpened(context.Context, PositionOpenedEvent) {}
func (s *fakeEscalatingSink) OnPositionClosed(context.Context, PositionClosedEvent) {}

// ---------- TestEngine_New ----------

func TestEngine_New(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := clientmock.NewMockAssetService(ctrl)
	prov := clientmock.NewMockLatestCandlesProvider(ctrl)
	strat := &fakeStrategy{name: "fake", symbol: testSymbol}

	e := New(svc, prov, strat)

	require.Equal(t, svc, e.assetService)
	require.Equal(t, prov, e.latestCandlesProvider)
	require.Equal(t, strat, e.strategy)
	require.False(t, e.priceChanClosed.Load())
	require.NotNil(t, e.prices)
	require.NotNil(t, e.errChan)
}

// ---------- Run: ошибки при старте ----------

func TestEngine_Run_GetHistoryError(t *testing.T) {
	t.Run("history error -> errChan wrapped, run stops", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().
			ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return(nil, sentinelErr)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		errC := fx.e.Run(ctx, testSymbol)

		err := readErr(t, errC)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to get history for "+testSymbol)

		// run завершился: канал закрыт, флаг установлен, SendPrice — no-op без паники.
		waitErrClose(t, errC)
		require.True(t, fx.e.priceChanClosed.Load())
		require.Zero(t, fx.strat.len(), "стратегия не должна вызываться при ошибке истории")
		fx.e.SendPrice(ctx, candleAt(time.Time{}, 1)) // не должно упасть/заблокироваться
	})

	t.Run("empty history -> no error, loop alive", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().
			ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

		ctx, cancel := context.WithCancel(context.Background())
		errC := fx.e.Run(ctx, testSymbol)

		fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC), 10))
		waitHandled(t, fx.strat, 1)
		require.NotNil(t, fx.strat.histKeys[0], "пустая история должна иметь non-nil Map")

		cancel()
		waitErrClose(t, errC)
	})
}

func TestEngine_Run_GetTimeError(t *testing.T) {
	t.Run("errChan gets broker time error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().
			ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, sentinelErr)

		ctx, cancel := context.WithCancel(context.Background())
		errC := fx.e.Run(ctx, testSymbol)

		err := readErr(t, errC)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to get broker time")

		cancel()
		waitErrClose(t, errC)
	})

	t.Run("get time error -> run stops (wrap error sent)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().
			ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, sentinelErr)

		ctx, cancel := context.WithCancel(context.Background())
		errC := fx.e.Run(ctx, testSymbol)

		// Ошибка времени брокера фатальна: движок завершается, errChan закрывается.
		readErr(t, errC)
		waitErrClose(t, errC)
		require.True(t, fx.e.priceChanClosed.Load())
		require.Zero(t, fx.strat.len(), "стратегия не вызывается при ошибке GetTime")

		cancel()
	})
}

// ---------- Run: поток новых свечей ----------

func TestEngine_Run_NewCandleFlow(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Minute)

	// шаг: отправка свечей и ожидание их обработки стратегией.
	steps := func(t *testing.T, fx *engineFixture, candles ...*store.PriceCandle) {
		t.Helper()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		errC := fx.e.Run(ctx, testSymbol)
		for _, c := range candles {
			fx.e.SendPrice(ctx, c)
		}
		waitHandled(t, fx.strat, len(candles))
		cancel() // останавливаем движок
		waitErrClose(t, errC)
	}

	t.Run("first candle -> not added to history, still handled", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		fx := newEngine(ctrl)
		fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

		c1 := candleAt(t0, 1)
		steps(t, fx, c1)
		require.Equal(t, []*store.PriceCandle{c1}, fx.strat.handled)
		require.Equal(t, []int{0}, fx.strat.histLens, "первая свеча не добавляется в историю")
	})

	t.Run("second distinct candle -> added to history", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		fx := newEngine(ctrl)
		fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

		c1, c2 := candleAt(t0, 1), candleAt(t1, 2)
		steps(t, fx, c1, c2)
		require.Equal(t, []*store.PriceCandle{c1, c2}, fx.strat.handled)
		require.Equal(t, []int{0, 1}, fx.strat.histLens, "вторая свеча добавляется в историю перед вызовом стратегии")
	})

	t.Run("duplicate datetime -> not added again, still handled", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		fx := newEngine(ctrl)
		fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

		c1, c2, c3 := candleAt(t0, 1), candleAt(t1, 2), candleAt(t1, 3) // c3 — дубликат даты c2
		steps(t, fx, c1, c2, c3)
		require.Equal(t, []*store.PriceCandle{c1, c2, c3}, fx.strat.handled, "дубликат всё равно передаётся стратегии")
		require.Equal(t, []int{0, 1, 1}, fx.strat.histLens, "дубликат даты не добавляется в историю повторно")
	})
}

// ---------- Run: фильтр исторических свечей ----------

func TestEngine_Run_HistoricalCandleSkipped(t *testing.T) {
	broker := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	cFresh := candleAt(time.Date(2026, 1, 1, 13, 0, 0, 0, time.UTC), 11)
	cHist := candleAt(time.Date(2026, 1, 1, 11, 0, 0, 0, time.UTC), 9)
	cFresh2 := candleAt(time.Date(2026, 1, 1, 13, 30, 0, 0, time.UTC), 12)

	t.Run("candle before brokerTime -> not passed to strategy, added to history", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(broker, nil).AnyTimes()

		ctx, cancel := context.WithCancel(context.Background())
		errC := fx.e.Run(ctx, testSymbol)

		fx.e.SendPrice(ctx, cFresh) // первый: обрабатывается, в историю не добавляется
		fx.e.SendPrice(ctx, cHist)  // историческая: НЕ в стратегию, но добавляется в историю
		fx.e.SendPrice(ctx, cFresh2)

		waitHandled(t, fx.strat, 2)
		// Обработаны только cFresh и cFresh2; cHist не попала в стратегию.
		require.Equal(t, []*store.PriceCandle{cFresh, cFresh2}, fx.strat.handled)
		// В момент обработки cFresh2 история содержит cHist (добавлена в историю при пропуске).
		require.True(t, fx.strat.hasKeyAt(1, cHist.Datetime.Format(time.RFC3339)))
		require.Equal(t, []int{0, 2}, fx.strat.histLens, "cHist + cFresh2 в истории к моменту обработки cFresh2")

		cancel()
		waitErrClose(t, errC)
	})

	t.Run("candle equal to brokerTime -> handled (only Before is filtered)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(broker, nil).AnyTimes()

		ctx, cancel := context.WithCancel(context.Background())
		errC := fx.e.Run(ctx, testSymbol)

		fx.e.SendPrice(ctx, candleAt(broker, 10)) // Datetime == brokerTime → не Before → обрабатывается
		waitHandled(t, fx.strat, 1)

		cancel()
		waitErrClose(t, errC)
	})
}

// ---------- Run: out-of-order свеча ----------

func TestEngine_Run_OutOfOrderCandle(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return([]*store.PriceCandle{}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	c1 := candleAt(base, 1)
	c2 := candleAt(base.Add(time.Minute), 2)
	c3 := candleAt(base.Add(-time.Minute), 3) // приходит раньше c1 по времени

	ctx, cancel := context.WithCancel(context.Background())
	errC := fx.e.Run(ctx, testSymbol)
	for _, c := range []*store.PriceCandle{c1, c2, c3} {
		fx.e.SendPrice(ctx, c)
	}
	waitHandled(t, fx.strat, 3)
	require.Equal(t, []int{0, 1, 2}, fx.strat.histLens, "каждая новая свеча добавляется в историю без паники (порядок не важен)")
	require.Len(t, fx.strat.handled, 3)

	cancel()
	waitErrClose(t, errC)
}

// ---------- Run: ошибка стратегии ----------

// TestEngine_Run_HandleCandleError — одиночные ошибки стратегии НЕ останавливают движок
// (эскалация пороговая): 2 ошибки < defaultStrategyErrorThreshold → в errChan ничего нет.
func TestEngine_Run_HandleCandleError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return([]*store.PriceCandle{}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()
	fx.strat.setErr(sentinelErr, 100) // стратегия падает на каждой свече

	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithCancel(context.Background())
	errC := fx.e.Run(ctx, testSymbol)
	fx.e.SendPrice(ctx, candleAt(base, 1))
	fx.e.SendPrice(ctx, candleAt(base.Add(time.Minute), 2))

	waitHandled(t, fx.strat, 2)
	assertNoErrValue(t, errC) // ниже порога: в errChan ничего не уходит (только в лог)

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_Run_HandleCandleError_EscalatesAfterThreshold — при достижении
// strategyErrThreshold последовательных ошибок стратегии движок останавливается и
// ошибка уходит в errChan (AC-ERR: робот переходит в статус error).
func TestEngine_Run_HandleCandleError_EscalatesAfterThreshold(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return([]*store.PriceCandle{}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()
	fx.strat.setErr(sentinelErr, 100) // падает всегда

	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithCancel(context.Background())
	errC := fx.e.Run(ctx, testSymbol)
	for i := 0; i < fx.e.strategyErrThreshold; i++ { // ровно threshold свечей → последняя достигает порога
		fx.e.SendPrice(ctx, candleAt(base.Add(time.Duration(i)*time.Minute), float64(i+1)))
	}

	err := readErr(t, errC)
	require.Error(t, err)
	require.Contains(t, err.Error(), "consecutive times, aborting", "сообщение эскалации о последовательных сбоях")
	waitErrClose(t, errC)
	cancel()
}

// TestEngine_Run_HandleCandleError_ResetsOnSuccess — успешная обработка свечи сбрасывает
// счётчик последовательных ошибок: две серии меньше порога (через успех) не эскалируют.
func TestEngine_Run_HandleCandleError_ResetsOnSuccess(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return([]*store.PriceCandle{}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

	threshold := 3
	fx.e.strategyErrThreshold = threshold
	// Ошибка на 1,2 (серия1), успех на 3 (сброс), ошибка на 4,5 (серия2). Без сброса
	// суммарно было бы 4 >= 3 → эскалация; со сбросом каждая серия < порога.
	fx.strat.setFailAt(sentinelErr, 1, 2, 4, 5)

	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithCancel(context.Background())
	errC := fx.e.Run(ctx, testSymbol)
	for i := 0; i < 5; i++ {
		fx.e.SendPrice(ctx, candleAt(base.Add(time.Duration(i)*time.Minute), float64(i+1)))
	}

	waitHandled(t, fx.strat, 5)
	assertNoErrValue(t, errC) // последовательные серии < порога → эскалации нет

	cancel()
	waitErrClose(t, errC)
}

// TestStoreEventSink_FailureThreshold — пороговая эскалация персистентности: до порога
// onFatal не вызывается, на пороге — ровно один раз (fatalOnce), success сбрасывает счётчик.
func TestStoreEventSink_FailureThreshold(t *testing.T) {
	s := NewStoreEventSink(&store.Store{}, "robot", nil, "finam", zap.NewNop())
	s.failureThreshold = 3

	var fatal []error
	s.SetFailureHandler(func(err error) { fatal = append(fatal, err) })

	s.failure("op-a", errors.New("e1"))
	s.failure("op-b", errors.New("e2"))
	require.Len(t, fatal, 0, "до порога onFatal не вызывается")

	s.failure("op-c", errors.New("e3")) // достигаем порога
	s.failure("op-d", errors.New("e4")) // после порога — не дублирует
	require.Len(t, fatal, 1, "onFatal вызывается ровно один раз")
	require.Contains(t, fatal[0].Error(), "3 consecutive times")

	// success сбрасывает счётчик — новые одиночные сбои снова не эскалируют.
	s.success()
	s.failure("op-x", errors.New("e5"))
	s.failure("op-y", errors.New("e6"))
	require.Len(t, fatal, 1)
}

// fakePositionWriter — ручной фейк positionWriter для теста критического пути: принудительно
// возвращает ошибку в CreatePosition, имитируя сбой БД при сохранении открытой позиции.
type fakePositionWriter struct {
	createErr   error
	createCalls int
}

func (f *fakePositionWriter) CreatePosition(_ context.Context, _ *store.FinamPosition) error {
	f.createCalls++
	return f.createErr
}

func (f *fakePositionWriter) ClosePosition(_ context.Context, _ string, _ string, _ time.Time, _, _, _ *decimal.Decimal) error {
	return nil
}

func (f *fakePositionWriter) GetOpenPositionsByRobot(_ context.Context, _ string) ([]*store.FinamPosition, error) {
	return nil, nil
}

// fakeOrderWriter — ручной успешный фейк orderWriter (в критическом тесте не задействуется:
// OnPositionOpened возвращается на ошибке CreatePosition до связывания ордера).
type fakeOrderWriter struct{}

func (f *fakeOrderWriter) CreateOrder(_ context.Context, _ *store.FinamOrder) (bool, error) {
	return true, nil
}

func (f *fakeOrderWriter) SetPositionID(_ context.Context, _, _ string) error {
	return nil
}

// TestStoreEventSink_CriticalCallsFatalImmediately — критическая ошибка персистентности позиции
// вызывает onFatal СРАЗУ (не дожидаясь порога) ровно один раз (fatalOnce). Смена поведения
// AC-ERR.3: сбой сохранения позиции = фатальный немедленный стоп робота.
func TestStoreEventSink_CriticalCallsFatalImmediately(t *testing.T) {
	s := NewStoreEventSink(&store.Store{}, "robot", nil, "finam", zap.NewNop())

	var fatal []error
	s.SetFailureHandler(func(err error) { fatal = append(fatal, err) })

	s.critical("failed to persist open position", errors.New("db down"))
	require.Len(t, fatal, 1, "onFatal вызывается сразу, без порога")
	require.Contains(t, fatal[0].Error(), "CRITICAL persistence")

	s.critical("failed to persist closed position", errors.New("db down"))
	require.Len(t, fatal, 1, "повторный critical не дублирует (fatalOnce)")
}

// TestStoreEventSink_PositionSaveError_EscalatesImmediately — сбой сохранения ОТКРЫТОЙ позиции
// (CreatePosition) на первом же событии приводит к немедленному вызову onFatal (critical в
// OnPositionOpened). Ключевой сценарий AC-ERR.3: позиция исполнена брокером, но не записана в
// БД → робот должен остановиться, а не тихо рассинхронизироваться до порога.
func TestStoreEventSink_PositionSaveError_EscalatesImmediately(t *testing.T) {
	pos := &fakePositionWriter{createErr: errors.New("connection refused")}
	s := &StoreEventSink{
		positions:        pos,
		orders:           &fakeOrderWriter{},
		robotID:          "robot",
		exchange:         "finam",
		logger:           zap.NewNop(),
		openPosID:        map[string]string{},
		failureThreshold: defaultSinkErrorThreshold,
	}

	var fatal []error
	s.SetFailureHandler(func(err error) { fatal = append(fatal, err) })

	openOrder := &orders.Order{Side: v1.Side_SIDE_BUY, Symbol: "SBER@MISX"}
	openState := &orders.OrderState{OrderId: "open-1"}
	s.OnPositionOpened(context.Background(), PositionOpenedEvent{
		Symbol: "SBER@MISX", Side: v1.Side_SIDE_BUY, Order: openOrder, State: openState,
	})

	require.Equal(t, 1, pos.createCalls, "CreatePosition вызывается один раз")
	require.Len(t, fatal, 1, "сбой сохранения позиции сразу останавливает робота (без порога)")
	require.Contains(t, fatal[0].Error(), "failed to persist open position")
	require.Contains(t, fatal[0].Error(), "CRITICAL persistence")
}

// TestEngine_Run_SinkEscalation — персистентная эскалация sink (через внедрённый движком
// SetFailureHandler) останавливает движок и уходит в errChan: робот переходит в error
// при систематическом сбое персистентности сделок (AC-ERR).
func TestEngine_Run_SinkEscalation(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return([]*store.PriceCandle{}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

	sink := &fakeEscalatingSink{failAfter: 1} // эскалирует на первом же событии
	fx.e.SetRobotEventSink(sink)

	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithCancel(context.Background())
	errC := fx.e.Run(ctx, testSymbol)
	fx.e.SendPrice(ctx, candleAt(base, 1))

	err := readErr(t, errC)
	require.Error(t, err)
	require.Contains(t, err.Error(), "persistence boom")
	waitErrClose(t, errC)
	cancel()
}

// ---------- Run: отмена контекста ----------

func TestEngine_Run_ContextCancellation(t *testing.T) {
	t.Run("clean exit, channels closed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

		ctx, cancel := context.WithCancel(context.Background())
		errC := fx.e.Run(ctx, testSymbol)
		cancel()

		waitErrClose(t, errC)
		require.True(t, fx.e.priceChanClosed.Load())
		require.Zero(t, fx.strat.len())
	})

	t.Run("sendcandle after cancel -> no-op", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

		cancelled, cancel := context.WithCancel(context.Background())
		_ = fx.e.Run(cancelled, testSymbol)
		cancel()
		time.Sleep(20 * time.Millisecond)

		// отменённый контекст + закрытый канал → SendPrice не блокирует и не паникует.
		fx.e.SendPrice(cancelled, candleAt(time.Now(), 1))
		require.Zero(t, fx.strat.len())
	})
}

// ---------- Run: движок жив без свечей ----------

func TestEngine_Run_NoCandle_StillAlive(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
		Return([]*store.PriceCandle{}, nil).Times(1)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).Times(1)

	ctx, cancel := context.WithCancel(context.Background())
	errC := fx.e.Run(ctx, testSymbol)

	// run добрался до цикла (getHistory и GetTime вызваны — Times(1)) и не завершился сам.
	time.Sleep(50 * time.Millisecond)
	assertNoErrValue(t, errC)
	require.Zero(t, fx.strat.len())

	cancel()
	waitErrClose(t, errC)
}

// ---------- SendPrice ----------

func TestEngine_SendPrice_AfterClose(t *testing.T) {
	t.Run("flag set -> no-op no panic", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.e.priceChanClosed.Store(true)

		fx.e.SendPrice(context.Background(), nil)                      // nil-защита
		fx.e.SendPrice(context.Background(), candleAt(time.Time{}, 1)) // закрытый канал
		require.Zero(t, fx.strat.len())
	})

	t.Run("nil candle -> no-op, nothing delivered", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

		ctx, cancel := context.WithCancel(context.Background())
		errC := fx.e.Run(ctx, testSymbol)
		fx.e.SendPrice(ctx, nil) // до закрытия nil-свеча не должна уйти в движок
		time.Sleep(30 * time.Millisecond)
		require.Zero(t, fx.strat.len())

		cancel()
		waitErrClose(t, errC)
	})
}

func TestEngine_SendPrice_CancelledContext(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		fx.e.SendPrice(ctx, candleAt(time.Time{}, 1))
		close(done)
	}()

	select {
	case <-done:
		// SendPrice вернулся без блокировки
	case <-time.After(time.Second):
		t.Fatal("SendPrice заблокировался на отменённом контексте")
	}
	require.Zero(t, fx.strat.len())
}

// ---------- getHistory ----------

func TestEngine_GetHistory(t *testing.T) {
	t.Run("builds Slice+Map keyed by RFC3339", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		prov := clientmock.NewMockLatestCandlesProvider(ctrl)
		e := &engine{latestCandlesProvider: prov}

		c1 := candleAt(time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC), 1)
		c2 := candleAt(time.Date(2026, 1, 1, 10, 1, 0, 0, time.UTC), 2)
		prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{c1, c2}, nil)

		ph, err := e.getHistory(context.Background(), testSymbol)
		require.NoError(t, err)
		require.Len(t, ph.Slice, 2)
		require.Equal(t, c1, ph.Slice[0])
		require.Equal(t, c2, ph.Slice[1])
		require.Len(t, ph.Map, 2)
		require.Equal(t, c1, ph.Map[c1.Datetime.Format(time.RFC3339)])
		require.Equal(t, c2, ph.Map[c2.Datetime.Format(time.RFC3339)])
	})

	t.Run("provider error -> wrapped error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		prov := clientmock.NewMockLatestCandlesProvider(ctrl)
		e := &engine{latestCandlesProvider: prov}
		prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return(nil, sentinelErr)

		ph, err := e.getHistory(context.Background(), testSymbol)
		require.Error(t, err)
		require.Nil(t, ph)
		require.Contains(t, err.Error(), "failed to fetch latest candles")
	})

	t.Run("empty result -> non-nil empty Map", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		prov := clientmock.NewMockLatestCandlesProvider(ctrl)
		e := &engine{latestCandlesProvider: prov}
		prov.EXPECT().ForLastDays(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, int64(5)).
			Return([]*store.PriceCandle{}, nil)

		ph, err := e.getHistory(context.Background(), testSymbol)
		require.NoError(t, err)
		require.Empty(t, ph.Slice)
		require.NotNil(t, ph.Map)
	})
}
