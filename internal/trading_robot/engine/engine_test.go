package engine

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	clientmock "github.com/victor-diditskiy/finam-downloader/internal/finam/client/mock"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	mock_store "github.com/victor-diditskiy/finam-downloader/internal/store/mocks"
	"github.com/victor-diditskiy/finam-downloader/internal/tools"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
)

const testSymbol = "SBER@MISX"

var sentinelErr = errors.New("boom")

// Compile-time интерфейсные утверждения (AC-HAPPY.3/N2, constraints «Компоненты»): per-робот фасад
// OBЕЗАН реализовывать оба интерфейса движка — positionManager (GetPosition) и fatalHandlerSetter
// (SetFatalHandler). Статическая гарантия поверх runtime fail-fast в New (M6/AC-ERR.3): фасад без
// этих методов не скомпилируется, а не упадёт только при старте робота.
var _ positionManager = (*position.RobotPositionFacade)(nil)
var _ fatalHandlerSetter = (*position.RobotPositionFacade)(nil)

// ---------- Хелперы ----------

func candleAt(dt time.Time, close float64) *store.PriceCandle {
	return &store.PriceCandle{Datetime: dt, Close: close}
}

func openPos() *store.FinamPosition {
	return &store.FinamPosition{Side: "BUY", Status: store.PositionStatusOpen}
}

// closingPos — held-позиция в процессе персистентного закрытия (t-27, AC-EDGE.16).
func closingPos() *store.FinamPosition {
	return &store.FinamPosition{ID: "pos-closing", Side: "BUY", Status: store.PositionStatusClosing}
}

// fakeStrategy — ручная реализация Strategy (вместо gomock-мока: тип engine.PriceHistory
// в сигнатуре создал бы импорт-цикл с white-box-тестами). Фиксирует свечу, позицию,
// длину истории и ключи карты на каждый вызов; умеет падать по счётчику/по индексам.
type fakeStrategy struct {
	name string

	mu        sync.Mutex
	handled   []*store.PriceCandle
	positions []*store.FinamPosition
	histLens  []int
	histKeys  [][]string

	warmUpCalls int
	warmUpNow   []time.Time
	warmUpHists []*PriceHistory
	warmUpErr   error // если != nil, WarmUp возвращает его (AC-ERR.1: нефатален для движка)

	err      error
	errTimes int          // вернуть err первые errTimes вызовов, затем nil
	failAt   map[int]bool // если не nil, вернуть err на указанных индексах вызовов (1-based)
	panicOn  bool         // Задача 5: паниковать в HandleCandle (проверка crash-barrier движка)
}

func (f *fakeStrategy) Name() string { return f.name }

// WarmUp — спай (t-41, треб. 7): фиксирует число вызовов, переданное время и историю; при
// warmUpErr != nil возвращает ошибку — движок должен продолжить (AC-ERR.1).
func (f *fakeStrategy) WarmUp(ctx context.Context, history *PriceHistory, now time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.warmUpCalls++
	f.warmUpNow = append(f.warmUpNow, now)
	f.warmUpHists = append(f.warmUpHists, history)
	if f.warmUpErr != nil {
		return f.warmUpErr
	}
	return nil
}

// warmUpSnapshot отдаёт снапшот спай-учёта WarmUp.
func (f *fakeStrategy) warmUpSnapshot() (calls int, hists []*PriceHistory, nows []time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.warmUpCalls, append([]*PriceHistory(nil), f.warmUpHists...), append([]time.Time(nil), f.warmUpNow...)
}

func (f *fakeStrategy) HandleCandle(ctx context.Context, history *PriceHistory, latestCandle *store.PriceCandle, position *store.FinamPosition, cachedCandle bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	// Задача 5: имитация паники стратегии в решении (движок обязан эскалировать, а не продолжить).
	if f.panicOn {
		panic("fakeStrategy boom")
	}

	// Исторические (cached) свечи «в решения не идут» (AC-HAPPY.16) — как реальная стратегия,
	// фейк их пропускает. Это ключевой для отладки фиче: движок передаёт cachedCandle,
	// а решение о пропуске — всегда на стороне стратегии.
	if cachedCandle {
		return nil
	}

	f.handled = append(f.handled, latestCandle)
	f.positions = append(f.positions, position)
	f.histLens = append(f.histLens, len(history.Slice))
	keys := make([]string, 0, len(history.Map))
	for k := range history.Map {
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

// positionAt возвращает позицию, переданную в HandleCandle на i-м вызове (0-based).
func (f *fakeStrategy) positionAt(i int) *store.FinamPosition {
	f.mu.Lock()
	defer f.mu.Unlock()
	if i < 0 || i >= len(f.positions) {
		return nil
	}
	return f.positions[i]
}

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

// fakePosManager — ручной PM: возвращает позицию и (опционально) реализует
// SetFatalHandler, имитируя позиционный менеджер с эскалацией в движок (AC-ERR.5).
type fakePosManager struct {
	mu      sync.Mutex
	pos     *store.FinamPosition
	gets    int
	handler func(error) // колбэк, установленный движком через SetFatalHandler
}

func (p *fakePosManager) GetPosition(_ string) *store.FinamPosition {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.gets++
	return p.pos
}

func (p *fakePosManager) setPosition(pos *store.FinamPosition) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pos = pos
}

func (p *fakePosManager) SetFatalHandler(fn func(error)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handler = fn
}

// trigger вызывает колбэк фатальной ошибки, установленный движком (симуляция эскалации PM).
func (p *fakePosManager) trigger(err error) {
	p.mu.Lock()
	h := p.handler
	p.mu.Unlock()
	if h != nil {
		h(err)
	}
}

// plainPosManager — тривиальный positionManager БЕЗ SetFatalHandler: не является фасадом/PM,
// для движка Не fails-fast (M6/AC-ERR.3): эскалацию провязать нельзя.
type plainPosManager struct{}

func (plainPosManager) GetPosition(_ string) *store.FinamPosition { return nil }

type engineFixture struct {
	e     *engine
	sec   *mock_store.MockSecuritiesStoreInterface
	svc   *clientmock.MockAssetService
	prov  *clientmock.MockLatestCandlesProvider
	strat *fakeStrategy
	pm    *fakePosManager
}

// newEngineFixture собирает фикстуру движка БЕЗ настройки FindBy: тест сам задаёт
// поведение SecurityStore через sec.EXPECT().FindBy(...).
func newEngineFixture(ctrl *gomock.Controller) *engineFixture {
	svc := clientmock.NewMockAssetService(ctrl)
	prov := clientmock.NewMockLatestCandlesProvider(ctrl)
	strat := &fakeStrategy{name: "fake"}
	pm := &fakePosManager{}
	sec := mock_store.NewMockSecuritiesStoreInterface(ctrl)

	// fakePosManager реализует fatalHandlerSetter → New не может вернуть ошибку (fail-fast проходит).
	e, err := New(sec, svc, prov, strat, pm, zap.NewNop())
	if err != nil {
		panic(err)
	}
	return &engineFixture{
		e:     e,
		sec:   sec,
		svc:   svc,
		prov:  prov,
		strat: strat,
		pm:    pm,
	}
}

// newEngine возвращает фикстуру, где SecurityStore по testSymbol отдаёт «безвредный»
// security без LastDayOfAppeal (движок не блокируется и не останавливается по дате).
func newEngine(ctrl *gomock.Controller) *engineFixture {
	fx := newEngineFixture(ctrl)
	fx.sec.EXPECT().
		FindBy(gomock.Any(), store.SecurityFilter{TradeCode: tools.GetTickerFromSymbol(testSymbol)}).
		Return([]*store.Security{{TradeCode: testSymbol}}, nil).AnyTimes()
	return fx
}

// newEngineWithSecurities возвращает фикстуру, где FindBy отдаёт ровно заданные securities.
// Используется для тестов last_day_of_appeal и корнеров getSecurity.
func newEngineWithSecurities(ctrl *gomock.Controller, securities []*store.Security) *engineFixture {
	fx := newEngineFixture(ctrl)
	fx.sec.EXPECT().
		FindBy(gomock.Any(), store.SecurityFilter{TradeCode: tools.GetTickerFromSymbol(testSymbol)}).
		Return(securities, nil).AnyTimes()
	return fx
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

// waitBizStop дожидается типизированного бизнес-стопа BizStop в errChan (Q7, AC-ERR.2/EDGE.6):
// значение ДО закрытия канала, затем канал закрывается. Любое другое значение или пустой
// close — фейл (классифицировались бы супервизором как crash/stopped, а не last_day).
func waitBizStop(t *testing.T, ch <-chan error) {
	t.Helper()
	err := readErr(t, ch)
	var bs *BizStop
	require.True(t, errors.As(err, &bs),
		"ожидался BizStop в errChan, получено: %v (%T)", err, err)
	waitErrClose(t, ch)
}

// waitHandled дожидается, пока стратегия обработает n свечей.
func waitHandled(t *testing.T, fs *fakeStrategy, n int) {
	t.Helper()
	require.Eventually(t, func() bool { return fs.len() == n }, time.Second, time.Millisecond)
}

// startWithEmptyHistory настраивает моки: пустая история + заданное время брокера,
// возвращает отменяемый контекст и канал ошибок запущенного движка.
func startWithEmptyHistory(t *testing.T, fx *engineFixture, brokerTime time.Time) (context.Context, context.CancelFunc, <-chan error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	fx.prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		Return([]*store.PriceCandle{}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(brokerTime, nil).AnyTimes()
	errC := fx.e.Run(ctx, testSymbol)
	return ctx, cancel, errC
}

// ---------- TestEngine_New ----------

func TestEngine_New(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := clientmock.NewMockAssetService(ctrl)
	prov := clientmock.NewMockLatestCandlesProvider(ctrl)
	strat := &fakeStrategy{name: "fake"}
	pm := &fakePosManager{}
	sec := mock_store.NewMockSecuritiesStoreInterface(ctrl)

	e, err := New(sec, svc, prov, strat, pm, zap.NewNop())
	require.NoError(t, err)

	require.Equal(t, sec, e.securities, "SecurityStore провязывается в конструктор")
	require.Equal(t, svc, e.assetService)
	require.Equal(t, prov, e.latestCandlesProvider)
	require.Equal(t, strat, e.strategy)
	require.Equal(t, pm, e.positions, "PM провязывается в конструктор (треб. 18)")
	require.NotNil(t, e.logger)
	require.False(t, e.priceChanClosed.Load())
	require.NotNil(t, e.prices)
	require.NotNil(t, e.errChan)
	// Эскалация PM провязывается из конструктора (AC-ERR.5): движок установил колбэк.
	require.NotNil(t, pm.handler, "PM должен получить колбэк фатальной ошибки от движка")
}

// TestEngine_New_FailFastNotFatalSetter покрывает M6/AC-ERR.3: New с positions, НЕ реализующим
// fatalHandlerSetter (не фасад/PM), возвращает ошибку вместо молчаливого игнорирования.
func TestEngine_New_FailFastNotFatalSetter(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	svc := clientmock.NewMockAssetService(ctrl)
	prov := clientmock.NewMockLatestCandlesProvider(ctrl)
	strat := &fakeStrategy{name: "fake"}
	sec := mock_store.NewMockSecuritiesStoreInterface(ctrl)

	// Простой positionManager без SetFatalHandler — эскалацию провязать нельзя (не фасад/PM).
	e, err := New(sec, svc, prov, strat, plainPosManager{}, zap.NewNop())
	require.Error(t, err, "positions без fatalHandlerSetter должен дать ошибку (fail-fast)")
	require.Nil(t, e, "движок не создаётся при fail-fast")
}

// TestEngine_New_WiresPositionManagerFatal — эскалация PM из конструктора: вызов pm.trigger
// (симуляция критической/пороговой ошибки позиции) останавливает движок через errChan (AC-ERR.5).
func TestEngine_New_WiresPositionManagerFatal(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	_, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	require.Eventually(t, func() bool { return fx.pm.handler != nil }, time.Second, time.Millisecond)
	// trigger вызывается в горутине: escalate отправляет в небуферизованный errChan и ждёт читателя.
	go fx.pm.trigger(sentinelErr)

	err := readErr(t, errC)
	require.ErrorIs(t, err, sentinelErr, "фатальная ошибка PM уходит в errChan")
	// Эскалация инициирована вне run-горутины (обработчик PM): errChan закрывает штатный
	// выход по ctx.Done, поэтому останавливаем движок и дожидаемся закрытия канала.
	cancel()
	waitErrClose(t, errC)
}

// ---------- Run: ошибки при старте ----------

func TestEngine_Run_GetHistoryError(t *testing.T) {
	t.Run("history error -> errChan wrapped, run stops", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().
			ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
			Return(nil, sentinelErr)

		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		errC := fx.e.Run(ctx, testSymbol)

		err := readErr(t, errC)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to get history for "+testSymbol)

		waitErrClose(t, errC)
		require.True(t, fx.e.priceChanClosed.Load())
		require.Zero(t, fx.strat.len(), "стратегия не должна вызываться при ошибке истории")
		fx.e.SendPrice(ctx, candleAt(time.Time{}, 1)) // не должно упасть/заблокироваться
	})

	t.Run("empty history -> no error, loop alive", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
		defer cancel()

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
			ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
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

	t.Run("get time error -> run stops", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		fx.prov.EXPECT().
			ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, sentinelErr)

		ctx, cancel := context.WithCancel(context.Background())
		errC := fx.e.Run(ctx, testSymbol)

		readErr(t, errC)
		waitErrClose(t, errC)
		require.True(t, fx.e.priceChanClosed.Load())
		require.Zero(t, fx.strat.len(), "стратегия не вызывается при ошибке GetTime")

		cancel()
	})
}

// ---------- Run: WarmUp на старте (t-41) ----------

// TestEngine_Run_WarmUpCalledOnce (AC-HAPPY.3): после getHistory+GetTime движок вызывает
// WarmUp(ctx, history, brokerTime) ровно один раз до первого live-решения и передаёт брокерское
// время (дату для фильтра дня), а не системное.
func TestEngine_Run_WarmUpCalledOnce(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	brokerTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	fx.prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		Return([]*store.PriceCandle{{Datetime: brokerTime.Add(-time.Hour), Close: 100}}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(brokerTime, nil).AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errC := fx.e.Run(ctx, testSymbol)

	require.Eventually(t, func() bool {
		calls, _, _ := fx.strat.warmUpSnapshot()
		return calls == 1
	}, time.Second, time.Millisecond)
	calls, hists, nows := fx.strat.warmUpSnapshot()
	require.Equal(t, 1, calls, "WarmUp вызывается ровно один раз")
	require.Len(t, nows, 1)
	require.Equal(t, brokerTime, nows[0], "передаётся брокерское время, не системное")
	require.Len(t, hists, 1, "передаётся загруженная история")
	require.Len(t, hists[0].Slice, 1)

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_Run_WarmUpErrorNotFatal (AC-ERR.1): ошибка WarmUp не роняет движок — Warn + продолжение;
// HandleCandle пересчитает стейт на live-свечах (нет эскалации/остановки).
func TestEngine_Run_WarmUpErrorNotFatal(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.strat.warmUpErr = errors.New("warmup boom")
	brokerTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	fx.prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		Return([]*store.PriceCandle{{Datetime: brokerTime.Add(-time.Hour), Close: 100}}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(brokerTime, nil).AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errC := fx.e.Run(ctx, testSymbol)

	// WarmUp вернул ошибку, но движок обрабатывает live-свечу и не эскалирует.
	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 1, 12, 1, 0, 0, time.UTC), 10))
	waitHandled(t, fx.strat, 1)
	require.Len(t, fx.strat.handled, 1, "движок продолжает работу после ошибки WarmUp")
	assertNoErrValue(t, errC)

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_Run_WarmUpSkippedOnZeroBrokerTime (AC-ERR.2): GetTime без ошибки возвращает zero —
// WarmUp не вызывается (условие !brokerTime.IsZero()), движок продолжает live-пересчёт как сейчас.
func TestEngine_Run_WarmUpSkippedOnZeroBrokerTime(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	fx.prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		Return([]*store.PriceCandle{{Datetime: time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC), Close: 100}}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errC := fx.e.Run(ctx, testSymbol)

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC), 10))
	waitHandled(t, fx.strat, 1)

	calls, _, _ := fx.strat.warmUpSnapshot()
	require.Zero(t, calls, "при zero brokerTime WarmUp не вызывается")

	cancel()
	waitErrClose(t, errC)
}

// ---------- Run: поток новых свечей ----------

func TestEngine_Run_NewCandleFlow(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Minute)

	steps := func(t *testing.T, fx *engineFixture, candles ...*store.PriceCandle) {
		t.Helper()
		ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
		defer cancel()
		for _, c := range candles {
			fx.e.SendPrice(ctx, c)
		}
		waitHandled(t, fx.strat, len(candles))
		cancel()
		waitErrClose(t, errC)
	}

	t.Run("first candle -> not added to history, still handled", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		fx := newEngine(ctrl)

		c1 := candleAt(t0, 1)
		steps(t, fx, c1)
		require.Equal(t, []*store.PriceCandle{c1}, fx.strat.handled)
		require.Equal(t, []int{0}, fx.strat.histLens, "первая свеча не добавляется в историю")
	})

	t.Run("second distinct candle -> added to history", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		fx := newEngine(ctrl)

		c1, c2 := candleAt(t0, 1), candleAt(t1, 2)
		steps(t, fx, c1, c2)
		require.Equal(t, []*store.PriceCandle{c1, c2}, fx.strat.handled)
		require.Equal(t, []int{0, 1}, fx.strat.histLens, "вторая свеча добавляется в историю перед вызовом стратегии")
	})
}

// ---------- Run: dedupe решений раз в минуту (треб. 19, AC-HAPPY.6/16) ----------

func TestEngine_Run_DedupeSameMinute_SingleDecision(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	base := time.Date(2026, 1, 1, 10, 30, 0, 0, time.UTC)
	// Две fill-свечи ОДНОЙ минуты: HandleCandle вызывается только для первой (AC-HAPPY.6),
	// вторая не приводит к повторному решению; точный дубль даты не добавляется в историю повторно.
	c1 := candleAt(base, 1)
	c2 := candleAt(base.Add(30*time.Second), 2) // та же минута, другая секунда

	fx.e.SendPrice(ctx, c1)
	fx.e.SendPrice(ctx, c2)

	waitHandled(t, fx.strat, 1)
	require.Equal(t, []*store.PriceCandle{c1}, fx.strat.handled, "повторная свеча минуты не вызывает решение (dedupe)")
	require.Equal(t, []int{0}, fx.strat.histLens)

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_Run_DedupeNextMinuteUntouched — dedupe блокирует только текущую минуту: свеча следующей
// минуты снова обрабатывается.
func TestEngine_Run_DedupeNextMinuteUntouched(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	base := time.Date(2026, 1, 1, 10, 30, 0, 0, time.UTC)
	c1 := candleAt(base, 1)
	c2 := candleAt(base.Add(time.Minute), 2)

	fx.e.SendPrice(ctx, c1)
	fx.e.SendPrice(ctx, candleAt(base.Add(30*time.Second), 9)) // та же минута — dedupe
	fx.e.SendPrice(ctx, c2)                                    // следующая минута — обрабатывается

	waitHandled(t, fx.strat, 2)
	require.Equal(t, []*store.PriceCandle{c1, c2}, fx.strat.handled)

	cancel()
	waitErrClose(t, errC)
}

// ---------- Run: позиция из PM передаётся в HandleCandle (треб. 18, AC-EDGE.4) ----------

func TestEngine_Run_PositionFromManager(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	// Нет открытой позиции в PM → стратегия получает nil.
	fx.pm.setPosition(nil)
	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC), 1))
	waitHandled(t, fx.strat, 1)
	require.Nil(t, fx.strat.positionAt(0), "без позиции в PM стратегия получает nil")

	// Открытая позиция восстановлена в PM → стратегия получает снапшот (не повторяет open).
	fx.pm.setPosition(openPos())
	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 1, 10, 1, 0, 0, time.UTC), 2))
	waitHandled(t, fx.strat, 2)
	require.Equal(t, openPos(), fx.strat.positionAt(1), "AC-EDGE.4: открытая позиция передаётся в HandleCandle")

	cancel()
	waitErrClose(t, errC)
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
		ctx, cancel, errC := startWithEmptyHistory(t, fx, broker)
		defer cancel()

		fx.e.SendPrice(ctx, cFresh) // первый: обрабатывается, в историю не добавляется
		fx.e.SendPrice(ctx, cHist)  // историческая: НЕ в стратегию, но добавляется в историю
		fx.e.SendPrice(ctx, cFresh2)

		waitHandled(t, fx.strat, 2)
		require.Equal(t, []*store.PriceCandle{cFresh, cFresh2}, fx.strat.handled)
		require.True(t, fx.strat.hasKeyAt(1, cHist.Datetime.Format(time.RFC3339)))
		require.Equal(t, []int{0, 2}, fx.strat.histLens, "cHist + cFresh2 в истории к моменту обработки cFresh2")

		cancel()
		waitErrClose(t, errC)
	})

	t.Run("candle equal to brokerTime -> handled (only Before is filtered)", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		ctx, cancel, errC := startWithEmptyHistory(t, fx, broker)
		defer cancel()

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
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	c1 := candleAt(base, 1)
	c2 := candleAt(base.Add(time.Minute), 2)
	c3 := candleAt(base.Add(-time.Minute), 3) // приходит раньше c1 по времени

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
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()
	fx.strat.setErr(sentinelErr, 100) // стратегия падает на каждой свече

	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	fx.e.SendPrice(ctx, candleAt(base, 1))
	fx.e.SendPrice(ctx, candleAt(base.Add(time.Minute), 2))

	waitHandled(t, fx.strat, 2)
	assertNoErrValue(t, errC) // ниже порога: в errChan ничего не уходит (только в лог)

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_Run_HandleCandleError_EscalatesAfterThreshold — при достижении
// strategyErrThreshold последовательных ошибок стратегии движок останавливается и
// ошибка уходит в errChan (AC-ERR.2: робот переходит в статус error).
func TestEngine_Run_HandleCandleError_EscalatesAfterThreshold(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()
	fx.strat.setErr(sentinelErr, 100) // падает всегда

	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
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
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	threshold := 3
	fx.e.strategyErrThreshold = threshold
	// Ошибка на 1,2 (серия1), успех на 3 (сброс), ошибка на 4,5 (серия2). Без сброса
	// суммарно было бы 4 >= 3 → эскалация; со сбросом каждая серия < порога.
	fx.strat.setFailAt(sentinelErr, 1, 2, 4, 5)

	base := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		fx.e.SendPrice(ctx, candleAt(base.Add(time.Duration(i)*time.Minute), float64(i+1)))
	}

	waitHandled(t, fx.strat, 5)
	assertNoErrValue(t, errC) // последовательные серии < порога → эскалации нет

	cancel()
	waitErrClose(t, errC)
}

// ---------- Run: отмена контекста ----------

func TestEngine_Run_ContextCancellation(t *testing.T) {
	t.Run("clean exit, channels closed", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		_, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})

		cancel()
		waitErrClose(t, errC)
		require.True(t, fx.e.priceChanClosed.Load())
		require.Zero(t, fx.strat.len())
	})

	t.Run("sendcandle after cancel -> no-op", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		fx := newEngine(ctrl)
		cancelled, cancel := context.WithCancel(context.Background())
		fx.prov.EXPECT().
			ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
			Return([]*store.PriceCandle{}, nil)
		fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).AnyTimes()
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
	fx.prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		Return([]*store.PriceCandle{}, nil).Times(1)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(time.Time{}, nil).Times(1)

	ctx, cancel := context.WithCancel(context.Background())
	errC := fx.e.Run(ctx, testSymbol)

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
		ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
		defer cancel()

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
		e := &engine{latestCandlesProvider: prov, logger: zap.NewNop()}

		c1 := candleAt(time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC), 1)
		c2 := candleAt(time.Date(2026, 1, 1, 10, 1, 0, 0, time.UTC), 2)
		prov.EXPECT().ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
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
		e := &engine{latestCandlesProvider: prov, logger: zap.NewNop()}
		prov.EXPECT().ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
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
		e := &engine{latestCandlesProvider: prov, logger: zap.NewNop()}
		prov.EXPECT().ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
			Return([]*store.PriceCandle{}, nil)

		ph, err := e.getHistory(context.Background(), testSymbol)
		require.NoError(t, err)
		require.Empty(t, ph.Slice)
		require.NotNil(t, ph.Map)
	})
}

// ---------- getSecurity ----------

func TestEngine_GetSecurity(t *testing.T) {
	ctx := context.Background()

	t.Run("single security returned", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		sm := mock_store.NewMockSecuritiesStoreInterface(ctrl)
		want := &store.Security{TradeCode: testSymbol, LastDayOfAppeal: &lDayForTest}
		sm.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{TradeCode: testSymbol}).
			Return([]*store.Security{want}, nil)

		e := &engine{securities: sm, logger: zap.NewNop()}
		got, err := e.getSecurity(ctx, testSymbol)
		require.NoError(t, err)
		require.Equal(t, want, got, "ровно один security возвращается как есть")
	})

	t.Run("no securities -> error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		sm := mock_store.NewMockSecuritiesStoreInterface(ctrl)
		sm.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{TradeCode: testSymbol}).
			Return([]*store.Security{}, nil)

		e := &engine{securities: sm, logger: zap.NewNop()}
		_, err := e.getSecurity(ctx, testSymbol)
		require.Error(t, err)
		require.Contains(t, err.Error(), "no securities")
	})

	t.Run("too many securities -> error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		sm := mock_store.NewMockSecuritiesStoreInterface(ctrl)
		sm.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{TradeCode: testSymbol}).
			Return([]*store.Security{{TradeCode: testSymbol}, {TradeCode: testSymbol}}, nil)

		e := &engine{securities: sm, logger: zap.NewNop()}
		_, err := e.getSecurity(ctx, testSymbol)
		require.Error(t, err)
		require.Contains(t, err.Error(), "too many")
	})

	t.Run("store error -> wrapped error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		sm := mock_store.NewMockSecuritiesStoreInterface(ctrl)
		sm.EXPECT().FindBy(gomock.Any(), store.SecurityFilter{TradeCode: testSymbol}).
			Return(nil, sentinelErr)

		e := &engine{securities: sm, logger: zap.NewNop()}
		_, err := e.getSecurity(ctx, testSymbol)
		require.Error(t, err)
		require.Contains(t, err.Error(), "failed to find security")
		require.ErrorIs(t, err, sentinelErr)
	})
}

// ---------- isLastDayOfAppeal ----------

// lDayForTest — дата «последнего дня обращения», используемая в тестах.
var lDayForTest = time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)

func secWithLastDay(t time.Time) *store.Security {
	return &store.Security{TradeCode: testSymbol, LastDayOfAppeal: &t}
}

func TestEngine_IsLastDayOfAppeal(t *testing.T) {
	e := &engine{logger: zap.NewNop()}

	require.False(t, e.isLastDayOfAppeal(nil, lDayForTest), "nil security -> не last day")
	require.False(t, e.isLastDayOfAppeal(&store.Security{TradeCode: testSymbol}, lDayForTest),
		"LastDayOfAppeal не заполнен -> не last day")

	other := lDayForTest.AddDate(0, 0, 3)
	require.False(t, e.isLastDayOfAppeal(secWithLastDay(other), lDayForTest), "другой день -> не last day")

	require.True(t, e.isLastDayOfAppeal(secWithLastDay(lDayForTest), lDayForTest), "тот же день -> last day")

	// Сравнение по календарной дате: время суток свечи не влияет.
	require.True(t, e.isLastDayOfAppeal(secWithLastDay(lDayForTest), lDayForTest.Add(11*time.Hour)),
		"та же дата, другое время суток -> всё равно last day")
}

// ---------- Run: stop по last day of appeal ----------

// TestEngine_Run_LastDayOfAppeal_NoPosition_Stops — при наступлении последнего дня обращения
// без открытой позиции движок отправляет типизированный бизнес-стоп BizStop (AC-ERR.2/EDGE.6:
// супервизор финализирует last_day как stopped без авто-рестарта) и НЕ вызывает стратегию
// (не нужно открывать в последний день).
func TestEngine_Run_LastDayOfAppeal_NoPosition_Stops(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngineWithSecurities(ctrl, []*store.Security{secWithLastDay(lDayForTest)})
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC), 1))

	waitBizStop(t, errC) // значение BizStop ДО закрытия канала, не краш и не пустой stopped
	require.True(t, fx.e.priceChanClosed.Load())
	require.Zero(t, fx.strat.len(), "без позиции в last day движок останавливается до вызова стратегии")
}

// TestEngine_Run_LastDayOfAppeal_OpenPosition_Before10_Continues — c открытой позицией в
// последний день до 10:00 движок продолжает работать: стратегия вызывается (чтобы успеть закрыться).
func TestEngine_Run_LastDayOfAppeal_OpenPosition_Before10_Continues(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngineWithSecurities(ctrl, []*store.Security{secWithLastDay(lDayForTest)})
	fx.pm.setPosition(openPos())
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC), 1))

	waitHandled(t, fx.strat, 1)
	require.Equal(t, openPos(), fx.strat.positionAt(0), "AC-EDGE.4: позиция передаётся в стратегию")
	assertNoErrValue(t, errC) // движок жив

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_Run_LastDayOfAppeal_OpenPosition_After10_Continues — c открытой позицией в последний
// день ПОСЛЕ 10:00 движок НЕ останавливает робота (t-46): конфиги закрывают на своём
// close_deal_time (11:00–12:30 MSK), движок ждёт штатного закрытия. Жёсткого кила в 11:00 больше нет.
func TestEngine_Run_LastDayOfAppeal_OpenPosition_After10_Continues(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngineWithSecurities(ctrl, []*store.Security{secWithLastDay(lDayForTest)})
	fx.pm.setPosition(openPos())
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 11, 0, 0, 0, time.UTC), 1))

	waitHandled(t, fx.strat, 1) // стратегия вызывается (шанс закрыться на CloseDealTime)
	require.Equal(t, openPos(), fx.strat.positionAt(0), "AC-EDGE.4: позиция передаётся в стратегию")
	assertNoErrValue(t, errC) // движок жив — НЕ BizStop, НЕ CRITICAL

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_Run_LastDayOfAppeal_OpenPosition_After15_Continues_ThenClosingTerminal — на 15:00 (MSK)
// при ОТКРЫТОЙ позиции движок продолжает работать (форс-закрытие размещает сама стратегия — у движка
// нет доступа к шине заявок); на следующей свече, когда книга перевела позицию в closing, движок
// терминирует last_day (in-flight close доверен брокеру) — runtime ограничен, без вечного круговорота.
func TestEngine_Run_LastDayOfAppeal_OpenPosition_After15_Continues_ThenClosingTerminal(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngineWithSecurities(ctrl, []*store.Security{secWithLastDay(lDayForTest)})
	fx.pm.setPosition(openPos())
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 15, 0, 0, 0, time.UTC), 1))

	waitHandled(t, fx.strat, 1) // 15:00, open: движок продолжает (стратегия разместит IntentClose)
	assertNoErrValue(t, errC)

	// Форс-закрытие перевело позицию в closing; следующий тик ≥15:00 — терминал last_day.
	fx.pm.setPosition(closingPos())
	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 15, 1, 0, 0, time.UTC), 1))

	waitBizStop(t, errC) // закрытие идёт/доверено брокеру — корректный last_day-стоп
	require.True(t, fx.e.priceChanClosed.Load())
}

// TestEngine_Run_LastDayOfAppeal_Closing_After10_Continues — held-closing в последний день на 11:00
// (t-46) НЕ останавливает движок: он ждёт штатного завершения закрытия (переход в nil), после чего
// завершается last_day. Раньше движок килял closing уже близ-идущей веткой на 11:00.
func TestEngine_Run_LastDayOfAppeal_Closing_After10_Continues(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngineWithSecurities(ctrl, []*store.Security{secWithLastDay(lDayForTest)})
	fx.pm.setPosition(closingPos())
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 11, 0, 0, 0, time.UTC), 1))
	waitHandled(t, fx.strat, 1) // движок продолжает, стратегия вызывается
	assertNoErrValue(t, errC)   // не BizStop на 11:00 для closing

	// Книга подтвердила закрытие (fill) — позиция ушла в nil: движок завершается штатно.
	fx.pm.setPosition(nil)
	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 11, 1, 0, 0, time.UTC), 1))
	waitBizStop(t, errC)
	require.True(t, fx.e.priceChanClosed.Load())
}

// TestEngine_Run_LastDayOfAppeal_Closing_After15_Stops — на 15:00 (MSK) позиция всё ещё closing
// (долгий/зависший филл): движок терминирует last_day (in-flight close доверен брокеру), чтобы робот
// не крутился вечно. Терминал по closing на 15:00 — вместо прежнего жёсткого кила в 11:00, бросавшего
// позицию открытой.
func TestEngine_Run_LastDayOfAppeal_Closing_After15_Stops(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngineWithSecurities(ctrl, []*store.Security{secWithLastDay(lDayForTest)})
	fx.pm.setPosition(closingPos())
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 15, 0, 0, 0, time.UTC), 1))

	waitBizStop(t, errC) // корректный last_day-стоп (НЕ crash), терминал по closing на 15:00
	require.True(t, fx.e.priceChanClosed.Load())
	require.Zero(t, fx.strat.len(), "closing на 15:00 завершает движок до вызова стратегии")
}

// TestEngine_Run_NotLastDayOfAppeal_Continues — до наступления последнего дня обращения движок
// работает штатно (свеча обрабатывается стратегией, errChan пуст).
func TestEngine_Run_NotLastDayOfAppeal_Continues(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngineWithSecurities(ctrl, []*store.Security{secWithLastDay(lDayForTest.AddDate(0, 0, 3))})
	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Time{})
	defer cancel()

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC), 1))

	waitHandled(t, fx.strat, 1)
	assertNoErrValue(t, errC)

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_StrategyPanic_Crashes — Задача 5, п.1 (per-robot crash barrier): паника стратегии в
// HandleCandle эскалируется в errChan ЗНАЧЕНИЕМ (+close), а НЕ тихим close-без-значения. Наблюдатель
// (r.observe) классифицирует значение как ReasonCrash (backoff + авто-рестарт), а закрытие-без-значения
// ушло бы в stopped/lost.
func TestEngine_StrategyPanic_Crashes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	fx := newEngine(ctrl)
	fx.strat.panicOn = true

	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC))
	defer cancel()

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC), 10))

	err := readErr(t, errC) // значение ДО закрытия канала
	require.Error(t, err)
	require.Contains(t, err.Error(), "strategy panic")
}

// TestEngine_HealthSnapshot — R6.28/AC-HAPPY.12: снимок отражает факты владельца —
// до Run: nil-состояние (LastProcessedAt zero, LoopAlive false, ErrChOpen false, ContextDone false);
// после обработки свечи: LastProcessedAt заполнен, LoopAlive true; после отмены ctx: ContextDone true;
// после терминации движка: ErrChOpen false, LoopAlive false.
func TestEngine_HealthSnapshot(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	fx := newEngine(ctrl)

	// До Run — факты отсутствия запуска.
	h := fx.e.HealthSnapshot()
	require.True(t, h.LastProcessedAt.IsZero(), "до Run свечей не было")
	require.False(t, h.LoopAlive)
	require.False(t, h.ErrChOpen)
	require.False(t, h.ContextDone)

	ctx, cancel, errC := startWithEmptyHistory(t, fx, time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC))
	defer cancel()

	// После Run: цикл жив, errChan открыт, контекст не отменён.
	h = fx.e.HealthSnapshot()
	require.True(t, h.LoopAlive)
	require.True(t, h.ErrChOpen)
	require.False(t, h.ContextDone)

	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC), 10))
	waitHandled(t, fx.strat, 1)

	require.Eventually(t, func() bool {
		return !fx.e.HealthSnapshot().LastProcessedAt.IsZero()
	}, time.Second, time.Millisecond, "после обработки свечи LastProcessedAt заполнен")

	// Отмена контекста → ContextDone; движок завершается → LoopAlive false, ErrChOpen false.
	cancel()
	waitErrClose(t, errC)

	require.Eventually(t, func() bool {
		h := fx.e.HealthSnapshot()
		return !h.LoopAlive && !h.ErrChOpen && h.ContextDone
	}, time.Second, time.Millisecond,
		"после остановки: LoopAlive=false, ErrChOpen=false, ContextDone=true")
}

// TestEngine_Run_DedupeHistoryToNow (AC-EDGE.4): live-свеча, уже присутствующая в истории (to=now),
// пропускается через hasPriceInHistory — HandleCandle не вызывается (не дублируется решение).
func TestEngine_Run_DedupeHistoryToNow(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	brokerTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	// Свеча УЖЕ в истории и не cached (datetime == brokerTime → не Before брокера): если бы не дедуп,
	// она была бы обработана. Наличие в истории → пропуск.
	inHist := candleAt(brokerTime, 5)
	fx.prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		Return([]*store.PriceCandle{{Datetime: inHist.Datetime, Close: 5}}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(brokerTime, nil).AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errC := fx.e.Run(ctx, testSymbol)

	fx.e.SendPrice(ctx, inHist)
	require.Never(t, func() bool { return fx.strat.len() > 0 }, 300*time.Millisecond, 20*time.Millisecond,
		"свеча в истории не должна звать HandleCandle (дедуп to=now)")

	cancel()
	waitErrClose(t, errC)
}

// TestEngine_Run_ClampWarnStillProcesses (AC-EDGE.9): при старте посреди дня история непустая, но
// последняя свеча старее now-3h (кламп to=now) → движок Warn (не ошибка) и продолжает live-пересчёт.
func TestEngine_Run_ClampWarnStillProcesses(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	fx := newEngine(ctrl)
	brokerTime := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	stale := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC) // старее now-3h (wall-clock резко позже)
	fx.prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		Return([]*store.PriceCandle{{Datetime: stale, Close: 5}}, nil)
	fx.svc.EXPECT().GetTime(gomock.Any()).Return(brokerTime, nil).AnyTimes()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errC := fx.e.Run(ctx, testSymbol)

	// Движок не роняет робота несмотря на подозрение на кламп: обрабатывает live-свечу.
	fx.e.SendPrice(ctx, candleAt(time.Date(2026, 1, 1, 12, 1, 0, 0, time.UTC), 10))
	waitHandled(t, fx.strat, 1)
	assertNoErrValue(t, errC)

	cancel()
	waitErrClose(t, errC)
}
