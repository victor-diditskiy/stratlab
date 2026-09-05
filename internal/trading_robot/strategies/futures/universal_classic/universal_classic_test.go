package universal_classic

import (
	"context"
	"testing"
	"time"

	assets "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/type/interval"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

const testTicker = "SiH6"

// Временные окна стратегии — минуты от 00:00.
const (
	winStart      = 600  // 10:00 — StartWindow
	winEnd        = 630  // 10:30 — EndWindow
	winOpen       = 660  // 11:00 — OpenDealTime
	winClose      = 720  // 12:00 — CloseDealTime
	winEarlyClose = 1350 // 22:30 — досрочное закрытие перед неторговым днём
)

// session строит сессию расписания заданного типа с интервалом [start, end).
func session(typ string, start, end time.Time) *assets.ScheduleResponse_Sessions {
	return &assets.ScheduleResponse_Sessions{
		Type: typ,
		Interval: &interval.Interval{
			StartTime: timestamppb.New(start),
			EndTime:   timestamppb.New(end),
		},
	}
}

// stubSchedule — фейк scheduleProvider, возвращающий заранее заданное расписание/ошибку.
type stubSchedule struct {
	resp *assets.ScheduleResponse
	err  error
}

func (s *stubSchedule) GetSchedule(_ context.Context, _ string) (*assets.ScheduleResponse, error) {
	return s.resp, s.err
}

// dummySched — default-расписание для тестов, где раннее закрытие не задействовано
// (config.CloseBeforeNonTradingDayTime == 0 → GetSchedule не вызывается).
var dummySched = &stubSchedule{}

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

// testCfg возвращает базовую конфигурацию стратегии для тестов.
func testCfg() *trading_system.FuturesSimpleConfig {
	return &trading_system.FuturesSimpleConfig{
		StartWindowTime: winStart,
		EndWindowTime:   winEnd,
		OpenDealTime:    winOpen,
		CloseDealTime:   winClose,
		// BUY при koef >= 0.5, SELL при koef <= -0.5; между ними сторона не
		// определена → сделка пропускается.
		LongThreshold:  0.5,
		ShortThreshold: -0.5,
	}
}

func newUniversalClassic(bt *recordingBus) (*FuturesUniversalClassic, *trading_system.FuturesSimpleConfig) {
	cfg := testCfg()
	// nil-сеcurities: проверка LastDayOfAppeal пропускается (fail-open) — существующие
	// сценарии открытия/закрытия не зависят от SecurityStore. dummySched — раннее закрытие
	// не задействовано (config.CloseBeforeNonTradingDayTime == 0). robotID/runID — N1 (атрибуция).
	return NewFuturesUniversalClassic(bt, nil, dummySched, cfg, "robot-1", "run-1", nil), cfg
}

// fakeSecurities — фейк SecurityStore: возвращает заранее заданный результат по TradeCode,
// считает вызовы FindBy (для проверки кеширования) и может вернуть ошибку.
type fakeSecurities struct {
	set       map[string][]*store.Security // результат по trade code (nil-срез = не найден)
	err       error                        // если задан — возвращается вместо результата
	findCalls int                          // число вызовов FindBy
}

func (f *fakeSecurities) FindBy(_ context.Context, fl store.SecurityFilter) ([]*store.Security, error) {
	f.findCalls++
	if f.err != nil {
		return nil, f.err
	}
	return f.set[fl.TradeCode], nil
}

// securityWithLastDay возвращает security с заданным LastDayOfAppeal.
func securityWithLastDay(t time.Time) *store.Security {
	return &store.Security{TradeCode: testTicker, LastDayOfAppeal: &t}
}

// securityNoLastDay возвращает security без LastDayOfAppeal (торги бессрочны / не заполнен).
func securityNoLastDay() *store.Security {
	return &store.Security{TradeCode: testTicker, LastDayOfAppeal: nil}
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

// TestUniversalClassic_SignalAttributionN1 — N1/Q5 + N5: StrategySignal несёт RobotID всегда,
// PositionID — ТОЛЬКО на IntentClose (id открытой позиции из снапшота); на IntentOpen PositionID пуст.
func TestUniversalClassic_SignalAttributionN1(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt) // robotID="robot-1" (N1)

	startHist := smaHist(100)
	bullish := smaHist(150) // endSMA=150 → koef=0.5 → BUY
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winEnd, 100), nil, false))

	// Открытие: RobotID заполнен, PositionID пуст (N5: только на close).
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 100), nil, false))
	openSig, ok := lastSignalOf(bt, events.IntentOpen)
	require.True(t, ok)
	require.Equal(t, "robot-1", openSig.RobotID, "открывающий сигнал атрибутирован роботу (N1/Q5)")
	require.Equal(t, "", openSig.PositionID, "на IntentOpen PositionID не заполняется (N5)")

	// Закрытие позиции с известным ID: RobotID + PositionID == position.ID (AC-EDGE.4).
	pos := &store.FinamPosition{ID: "pos-77", Side: "BUY", Status: store.PositionStatusOpen}
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winClose, 100), pos, false))
	closeSig, ok := lastSignalOf(bt, events.IntentClose)
	require.True(t, ok)
	require.Equal(t, "robot-1", closeSig.RobotID, "закрывающий сигнал атрибутирован роботу (N1/Q5)")
	require.Equal(t, "pos-77", closeSig.PositionID, "close несёт id открытой позиции (N5/AC-EDGE.4)")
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

// ---------- Сценарий: не открываем в последний день обращения фьючерса (LastDayOfAppeal) ----------

func TestUniversalClassic_NoOpenOnLastDayOfAppeal(t *testing.T) {
	bt := &recordingBus{}
	// LastDayOfAppeal == дата свечи candleAt (2026-01-05).
	lastDay := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	s := NewFuturesUniversalClassic(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityWithLastDay(lastDay)}}}, dummySched, testCfg(), "robot-1", "run-1", nil)

	startHist := smaHist(100)
	bullish := smaHist(150) // koef = 0.5 → сторона BUY, открытие готово к публикации
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winEnd, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 100), nil, false))

	opens, _ := forwardAll(bt)
	require.Zero(t, opens, "в последний день обращения открытие не публикуется")
}

func TestUniversalClassic_OpenBeforeLastDayOfAppeal(t *testing.T) {
	bt := &recordingBus{}
	// LastDayOfAppeal на другой день — открытие разрешено.
	lastDay := time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC)
	s := NewFuturesUniversalClassic(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityWithLastDay(lastDay)}}}, dummySched, testCfg(), "robot-1", "run-1", nil)

	startHist := smaHist(100)
	bullish := smaHist(150)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winEnd, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 100), nil, false))

	openSig, ok := lastSignalOf(bt, events.IntentOpen)
	require.True(t, ok, "не в последний день обращения открытие публикуется")
	require.Equal(t, testSymbol, openSig.Symbol)
}

// ---------- Корнеры: кеширование security и ошибки SecurityStore ----------

// TestUniversalClassic_NoLastDayOfAppealOpens — LastDayOfAppeal не заполнен → открытие разрешено.
func TestUniversalClassic_NoLastDayOfAppealOpens(t *testing.T) {
	bt := &recordingBus{}
	s := NewFuturesUniversalClassic(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityNoLastDay()}}}, dummySched, testCfg(), "robot-1", "run-1", nil)

	startHist := smaHist(100)
	bullish := smaHist(150)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winEnd, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 100), nil, false))

	openSig, ok := lastSignalOf(bt, events.IntentOpen)
	require.True(t, ok, "без LastDayOfAppeal открытие публикуется (fail-open)")
	require.Equal(t, v1.Side_SIDE_BUY, openSig.Side)
}

// TestUniversalClassic_SecurityCachedOnce — security извлекается из SecurityStore один раз
// и кешируется на весь жизненный цикл стратегии.
func TestUniversalClassic_SecurityCachedOnce(t *testing.T) {
	bt := &recordingBus{}
	fake := &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityNoLastDay()}}}
	s := NewFuturesUniversalClassic(bt, fake, dummySched, testCfg(), "robot-1", "run-1", nil)

	startHist := smaHist(100)
	bullish := smaHist(150)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, startHist, candleAt(0, winStart, 100), nil, false))
	require.NotNil(t, s.state.security, "security извлечён и закеширован")
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winEnd, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winOpen, 100), nil, false))
	require.NoError(t, s.HandleCandle(ctx, bullish, candleAt(0, winClose, 100), openPos("BUY"), false))

	require.Equal(t, 1, fake.findCalls, "security запрашивается из store ровно один раз")
}

// TestUniversalClassic_SecurityNotFound — security не найден по TradeCode → ошибка, сигнала нет.
func TestUniversalClassic_SecurityNotFound(t *testing.T) {
	bt := &recordingBus{}
	// В наборе нет testTicker → FindBy возвращает пустой слайс.
	s := NewFuturesUniversalClassic(bt, &fakeSecurities{set: map[string][]*store.Security{}}, dummySched, testCfg(), "robot-1", "run-1", nil)
	ctx := context.Background()

	err := s.HandleCandle(ctx, smaHist(100), candleAt(0, winStart, 100), nil, false)
	require.Error(t, err)
	require.Contains(t, err.Error(), "no securities")
	opens, _ := forwardAll(bt)
	require.Zero(t, opens)
}

// TestUniversalClassic_MultipleSecuritiesFound — более одного security по TradeCode → ошибка.
func TestUniversalClassic_MultipleSecuritiesFound(t *testing.T) {
	bt := &recordingBus{}
	s := NewFuturesUniversalClassic(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityNoLastDay(), securityNoLastDay()}}}, dummySched, testCfg(), "robot-1", "run-1", nil)
	ctx := context.Background()

	err := s.HandleCandle(ctx, smaHist(100), candleAt(0, winStart, 100), nil, false)
	require.Error(t, err)
	require.Contains(t, err.Error(), "too many")
	opens, _ := forwardAll(bt)
	require.Zero(t, opens)
}

// TestUniversalClassic_SecurityStoreError — ошибка SecurityStore при FindBy → ошибка.
func TestUniversalClassic_SecurityStoreError(t *testing.T) {
	bt := &recordingBus{}
	s := NewFuturesUniversalClassic(bt, &fakeSecurities{err: errors.New("db down")}, dummySched, testCfg(), "robot-1", "run-1", nil)
	ctx := context.Background()

	err := s.HandleCandle(ctx, smaHist(100), candleAt(0, winStart, 100), nil, false)
	require.Error(t, err)
	require.Contains(t, err.Error(), "db down")
	opens, _ := forwardAll(bt)
	require.Zero(t, opens)
}

// ---------- Сценарий: раннее закрытие перед неторговым днём (по расписанию finam) ----------

func testCfgEarlyClose() *trading_system.FuturesSimpleConfig {
	cfg := testCfg()
	cfg.CloseBeforeNonTradingDayTime = winEarlyClose
	return cfg
}

// TestUniversalClassic_EarlyCloseWhenNoTradingTomorrow — на 22:30 с открытой позицией
// и отсутствием торгов по расписанию на следующий день публикуется досрочное закрытие.
func TestUniversalClassic_EarlyCloseWhenNoTradingTomorrow(t *testing.T) {
	bt := &recordingBus{}
	// Сессия типа CLOSED на следующий день → торгов завтра нет (CLOSED игнорируется).
	nextDay := time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)
	s := NewFuturesUniversalClassic(bt, nil, &stubSchedule{resp: &assets.ScheduleResponse{
		Sessions: []*assets.ScheduleResponse_Sessions{session("CLOSED", nextDay, nextDay.Add(24*time.Hour))},
	}}, testCfgEarlyClose(), "robot-1", "run-1", nil)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winEarlyClose, 100), openPos("BUY"), false))

	closeSig, ok := lastSignalOf(bt, events.IntentClose)
	require.True(t, ok, "при отсутствии торгов завтра срабатывает раннее закрытие в 22:30")
	require.Equal(t, v1.Side_SIDE_SELL, closeSig.Side, "сторона закрытия обратна открытию")
	require.Equal(t, testSymbol, closeSig.Symbol)
	require.Nil(t, s.state.koef, "после раннего закрытия koef сбрасывается")
}

// TestUniversalClassic_NoEarlyCloseWhenTradingTomorrow — если завтра торги есть,
// раннее закрытие в 22:30 НЕ публикуется (позиция остаётся до CloseDealTime).
func TestUniversalClassic_NoEarlyCloseWhenTradingTomorrow(t *testing.T) {
	bt := &recordingBus{}
	nextDay := time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)
	s := NewFuturesUniversalClassic(bt, nil, &stubSchedule{resp: &assets.ScheduleResponse{
		Sessions: []*assets.ScheduleResponse_Sessions{session("OPEN", nextDay, nextDay.Add(24*time.Hour))},
	}}, testCfgEarlyClose(), "robot-1", "run-1", nil)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winEarlyClose, 100), openPos("BUY"), false))

	_, ok := lastSignalOf(bt, events.IntentClose)
	require.False(t, ok, "если завтра торги есть, раннее закрытие в 22:30 не публикуется")
}

// TestUniversalClassic_EarlyCloseDisabled — config.CloseBeforeNonTradingDayTime == 0
// → раннее закрытие выключено (GetSchedule даже не запрашивается).
func TestUniversalClassic_EarlyCloseDisabled(t *testing.T) {
	bt := &recordingBus{}
	s := NewFuturesUniversalClassic(bt, nil, dummySched, testCfg(), "robot-1", "run-1", nil)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	// 22:30 с открытой позицией, но фича выключена (CloseBeforeNonTradingDayTime == 0).
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winEarlyClose, 100), openPos("BUY"), false))

	_, ok := lastSignalOf(bt, events.IntentClose)
	require.False(t, ok, "при выключенной фиче раннее закрытие не публикуется")
}

// TestUniversalClassic_ClosedSessionDoesNotCount — сессия Type == "CLOSED" не считается
// торговлей завтра, даже если её интервал покрывает следующий день (в отличие от OPEN).
func TestUniversalClassic_ClosedSessionDoesNotCount(t *testing.T) {
	nextDay := time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)
	iv := session("OPEN", nextDay, nextDay.Add(24*time.Hour))
	dayOf := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)

	closed := &FuturesUniversalClassic{assets: &stubSchedule{resp: &assets.ScheduleResponse{
		Sessions: []*assets.ScheduleResponse_Sessions{{Type: "CLOSED", Interval: iv.Interval}},
	}}}
	got, err := closed.hasTradingTomorrow(context.Background(), testSymbol, dayOf)
	require.NoError(t, err)
	require.False(t, got, "CLOSED-сессия не считается торговлей завтра")

	open := &FuturesUniversalClassic{assets: &stubSchedule{resp: &assets.ScheduleResponse{
		Sessions: []*assets.ScheduleResponse_Sessions{{Type: "OPEN", Interval: iv.Interval}},
	}}}
	got, err = open.hasTradingTomorrow(context.Background(), testSymbol, dayOf)
	require.NoError(t, err)
	require.True(t, got, "OPEN-сессия считается торговлей завтра")
}
