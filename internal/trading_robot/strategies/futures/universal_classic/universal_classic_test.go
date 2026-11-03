package universal_classic

import (
	"context"
	"sort"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	assets "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/genproto/googleapis/type/interval"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	clientmock "github.com/victor-diditskiy/finam-downloader/internal/finam/client/mock"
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

// recordingBus — потокобезопасный фейк шины, собирающий опубликованные сигналы (вместо OrderPlacer-мока).
// В интеграционных тестах движка HandleCandle исполняется в горутине run, поэтому чтение сигналов из
// тестовой горутины идёт через snapshot под мьютексом (иначе -race).
type recordingBus struct {
	mu      sync.Mutex
	signals []*events.StrategySignal
}

func (b *recordingBus) Publish(_ context.Context, ev events.Event) error {
	if s, ok := ev.(*events.StrategySignal); ok {
		b.mu.Lock()
		b.signals = append(b.signals, s)
		b.mu.Unlock()
	}
	return nil
}

// snapshot возвращает копию опубликованных сигналов (чтение из тестовой горутины).
func (b *recordingBus) snapshot() []*events.StrategySignal {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]*events.StrategySignal(nil), b.signals...)
}

// testCfg возвращает базовую конфигурацию стратегии для тестов.
func testCfg() *trading_system.FuturesUniversalClassicConfig {
	return &trading_system.FuturesUniversalClassicConfig{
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

// newSecurities — benign SecurityStore: всегда отдаёт security без LastDayOfAppeal для testTicker.
// Нужен вместо прежнего nil (t-41: securities — обязательная зависимость конструктора, nil → ошибка).
func newSecurities() *fakeSecurities {
	return &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityNoLastDay()}}}
}

// newUC оборачивает обязательный error конструктора: тесты не повторяют nil-проверку securities.
// Параметры robotID/robotName/runID/logger в тестах всегда константны.
func newUC(bt bus, securities securitiesStore, assets scheduleProvider, cfg *trading_system.FuturesUniversalClassicConfig) *FuturesUniversalClassic {
	s, err := NewFuturesUniversalClassic(bt, securities, assets, cfg, "robot-1", "robot-1", "run-1", nil)
	if err != nil {
		panic(err)
	}
	return s
}

func newUniversalClassic(bt *recordingBus) (*FuturesUniversalClassic, *trading_system.FuturesUniversalClassicConfig) {
	cfg := testCfg()
	// dummySched — раннее закрытие не задействовано (config.CloseBeforeNonTradingDayTime == 0).
	return newUC(bt, newSecurities(), dummySched, cfg), cfg
}

// TestNewFuturesUniversalClassic_NilSecurities — securities обязательная зависимость (t-41, AC-EDGE.3):
// nil-store в рантайме невозможен, конструктор возвращает ошибку сборки.
func TestNewFuturesUniversalClassic_NilSecurities(t *testing.T) {
	bt := &recordingBus{}
	s, err := NewFuturesUniversalClassic(bt, nil, dummySched, testCfg(), "robot-1", "robot-1", "run-1", nil)
	require.Error(t, err, "nil securities обязателен → ошибка сборки")
	require.Contains(t, err.Error(), "securities store is mandatory")
	require.Nil(t, s, "при ошибке сборки стратегия не создаётся")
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

// phOnDay строит историю свечей за день dayOffset с заданными ценами по минутам (сортировка по минуте).
// Помощник для TestWarmUp (t-41): окна стратегии лежат по минутам, удобно задавать цены в мапе.
func phOnDay(dayOffset int, closesByMin map[int]float64) *engine.PriceHistory {
	ph := &engine.PriceHistory{Map: make(map[string]*store.PriceCandle)}
	mins := make([]int, 0, len(closesByMin))
	for m := range closesByMin {
		mins = append(mins, m)
	}
	sort.Ints(mins)
	for _, m := range mins {
		c := candleAt(dayOffset, m, closesByMin[m])
		ph.Slice = append(ph.Slice, c)
		ph.Map[c.Datetime.Format(time.RFC3339)] = c
	}
	return ph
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
	sigs := bus.snapshot()
	for i := len(sigs) - 1; i >= 0; i-- {
		if sigs[i].Intent == intent {
			return sigs[i], true
		}
	}
	return nil, false
}

func forwardAll(bus *recordingBus) (opens, closes int) {
	for _, s := range bus.snapshot() {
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

func TestUniversalClassic_LateOpenSignal(t *testing.T) {
	t.Parallel()

	bt := &recordingBus{}
	core, logs := observer.New(zapcore.ErrorLevel)
	cfg := testCfg()
	s, err := NewFuturesUniversalClassic(bt, newSecurities(), dummySched, cfg, "robot-1", "robot-1", "run-1", zap.New(core))
	require.NoError(t, err)

	bullish := smaHist(150)
	require.NoError(t, s.HandleCandle(context.Background(), smaHist(100), candleAt(0, winStart, 100), nil, false))
	require.NoError(t, s.HandleCandle(context.Background(), bullish, candleAt(0, winEnd, 100), nil, false))
	require.NoError(t, s.HandleCandle(context.Background(), bullish, candleAt(0, winOpen+6, 100), nil, false))

	require.Equal(t, 1, countIntent(bt, events.IntentOpen), "опоздавший сигнал открытия публикуется")
	entries := logs.All()
	require.Len(t, entries, 1, "задержка больше пяти минут логируется без ошибки стратегии")
	require.Equal(t, "trading signal processed more than five minutes after scheduled time", entries[0].Message)
	require.Equal(t, "open", entries[0].ContextMap()["signal"])
	require.EqualValues(t, 6, entries[0].ContextMap()["delay_minutes"])
}

func TestUniversalClassic_LateCloseSignal(t *testing.T) {
	t.Parallel()

	bt := &recordingBus{}
	core, logs := observer.New(zapcore.ErrorLevel)
	s, err := NewFuturesUniversalClassic(bt, newSecurities(), dummySched, testCfg(), "robot-1", "robot-1", "run-1", zap.New(core))
	require.NoError(t, err)
	require.NotNil(t, s)

	require.NoError(t, s.HandleCandle(context.Background(), historyFromCloses(100, 100, 100, 100, 100, 100), candleAt(0, winClose+6, 100), openPos("BUY"), false))

	require.Equal(t, 1, countIntent(bt, events.IntentClose), "опоздавший сигнал закрытия публикуется")
	entries := logs.All()
	require.Len(t, entries, 1, "задержка больше пяти минут логируется без ошибки стратегии")
	require.Equal(t, "close", entries[0].ContextMap()["signal"])
	require.EqualValues(t, 6, entries[0].ContextMap()["delay_minutes"])
}

func TestUniversalClassic_SignalDelayThresholdIsStrictlyMoreThanFiveMinutes(t *testing.T) {
	t.Parallel()

	bt := &recordingBus{}
	core, logs := observer.New(zapcore.ErrorLevel)
	s, err := NewFuturesUniversalClassic(bt, newSecurities(), dummySched, testCfg(), "robot-1", "robot-1", "run-1", zap.New(core))
	require.NoError(t, err)

	require.NoError(t, s.HandleCandle(context.Background(), historyFromCloses(100, 100, 100, 100, 100, 100), candleAt(0, winClose+5, 100), openPos("BUY"), false))

	require.Equal(t, 1, countIntent(bt, events.IntentClose), "пороговая задержка не блокирует закрытие")
	require.Empty(t, logs.All(), "ровно пять минут не логируется как ошибка")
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
	for _, sig := range bt.snapshot() {
		if sig.Intent == events.IntentClose {
			closes++
		}
	}
	require.Zero(t, closes, "закрытие с неизвестной стороной позиции не публикуется")
}

// ---------- Сценарий 6: закрытие только для status = open (26g) ----------

// TestUniversalClassic_NoCloseForOpening — по opening-позиции (активная неисполненная заявка,
// t-32: ранее pending) закрытие НЕ генерируется на CloseDealTime (26g, треб. 14): нет исполнения.
func TestUniversalClassic_NoCloseForOpening(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	// status = opening (восстановленная позиция с активной заявкой) — закрытие не публикуется.
	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winClose, 100), &store.FinamPosition{Side: "BUY", Status: store.PositionStatusOpening}, false))

	closes := 0
	for _, sig := range bt.snapshot() {
		if sig.Intent == events.IntentClose {
			closes++
		}
	}
	require.Zero(t, closes, "закрытие по opening-позиции не публикуется (26g)")
}

// TestUniversalClassic_NoCloseForDraft — по draft-статусу закрытие не генерируется (26g).
func TestUniversalClassic_NoCloseForDraft(t *testing.T) {
	bt := &recordingBus{}
	s, _ := newUniversalClassic(bt)

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winClose, 100), &store.FinamPosition{Side: "BUY", Status: store.PositionStatusDraft}, false))

	closes := 0
	for _, sig := range bt.snapshot() {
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
	s := newUC(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityWithLastDay(lastDay)}}}, dummySched, testCfg())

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
	s := newUC(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityWithLastDay(lastDay)}}}, dummySched, testCfg())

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

// ---------- Сценарий: форс-закрытие в последний день на 15:00 (t-46) ----------

func countIntent(bus *recordingBus, intent events.Intent) int {
	n := 0
	for _, s := range bus.snapshot() {
		if s.Intent == intent {
			n++
		}
	}
	return n
}

// TestUniversalClassic_ForceCloseOnLastDayAfter15 — на 15:00 (MSK) последнего дня при ОТКРЫТОЙ позиции
// стратегия размещает ровно один форс-IntentClose (страховка от брошенной позиции на экспирации);
// повторные свечи на той же позиции не дублируют сигнал (one-shot флаг forceCloseSent).
func TestUniversalClassic_ForceCloseOnLastDayAfter15(t *testing.T) {
	bt := &recordingBus{}
	lastDay := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	s := newUC(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityWithLastDay(lastDay)}}}, dummySched, testCfgWithCloseDealTime(engine.LastDayForceCloseMinute+2))
	ctx := context.Background()
	pos := &store.FinamPosition{ID: "pos-42", Side: "BUY", Status: store.PositionStatusOpen}

	// 15:00 MSK; штатное закрытие настроено позже, чтобы изолировать форс-закрытие.
	require.NoError(t, s.HandleCandle(ctx, smaHist(100), candleAt(0, engine.LastDayForceCloseMinute, 100), pos, false))
	require.Equal(t, 1, countIntent(bt, events.IntentClose), "форс-закрытие публикует ровно один IntentClose на 15:00")
	closeSig, ok := lastSignalOf(bt, events.IntentClose)
	require.True(t, ok)
	require.Equal(t, testSymbol, closeSig.Symbol)
	require.Equal(t, v1.Side_SIDE_SELL, closeSig.Side, "сторона закрытия обратна открытию (BUY→SELL)")
	require.Equal(t, "pos-42", closeSig.PositionID)

	// 15:01 — one-shot: повторный IntentClose не публикуется.
	require.NoError(t, s.HandleCandle(ctx, smaHist(100), candleAt(0, engine.LastDayForceCloseMinute+1, 100), pos, false))
	require.Equal(t, 1, countIntent(bt, events.IntentClose), "one-shot флаг: без повторных IntentClose")
}

// TestUniversalClassic_NoForceCloseBefore15 — до 15:00 форс-закрытия нет (ждём штатного CloseDealTime).
func TestUniversalClassic_NoForceCloseBefore15(t *testing.T) {
	bt := &recordingBus{}
	lastDay := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	s := newUC(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityWithLastDay(lastDay)}}}, dummySched, testCfgWithCloseDealTime(engine.LastDayForceCloseMinute+2))
	ctx := context.Background()
	pos := openPos("BUY")

	require.NoError(t, s.HandleCandle(ctx, smaHist(100), candleAt(0, 14*60, 100), pos, false)) // 14:00
	require.Zero(t, countIntent(bt, events.IntentClose), "до 15:00 форс-закрытие не публикуется")
}

// TestUniversalClassic_NoForceCloseNonLastDay — в обычный день форс-закрытия нет даже на 15:00.
func TestUniversalClassic_NoForceCloseNonLastDay(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityNoLastDay()}}}, dummySched, testCfgWithCloseDealTime(engine.LastDayForceCloseMinute+2))
	ctx := context.Background()
	pos := openPos("BUY")

	require.NoError(t, s.HandleCandle(ctx, smaHist(100), candleAt(0, engine.LastDayForceCloseMinute, 100), pos, false))
	require.Zero(t, countIntent(bt, events.IntentClose), "не в последний день форс-закрытия нет")
}

// TestUniversalClassic_ForceCloseWorksOnCachedCandle — форс-закрытие НЕ отменяется переигранной
// свечой (cachedCandle=true): на экспирации обязаны закрыть, а не дожидаться нового исполнения.
func TestUniversalClassic_ForceCloseWorksOnCachedCandle(t *testing.T) {
	bt := &recordingBus{}
	lastDay := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	s := newUC(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityWithLastDay(lastDay)}}}, dummySched, testCfgWithCloseDealTime(engine.LastDayForceCloseMinute+2))
	ctx := context.Background()
	pos := openPos("BUY")

	require.NoError(t, s.HandleCandle(ctx, smaHist(100), candleAt(0, engine.LastDayForceCloseMinute, 100), pos, true))
	require.Equal(t, 1, countIntent(bt, events.IntentClose), "форс-закрытие работает на переигранной свече")
}

// ---------- Корнеры: кеширование security и ошибки SecurityStore ----------

// TestUniversalClassic_NoLastDayOfAppealOpens — LastDayOfAppeal не заполнен → открытие разрешено.
func TestUniversalClassic_NoLastDayOfAppealOpens(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityNoLastDay()}}}, dummySched, testCfg())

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
	s := newUC(bt, fake, dummySched, testCfg())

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
	s := newUC(bt, &fakeSecurities{set: map[string][]*store.Security{}}, dummySched, testCfg())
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
	s := newUC(bt, &fakeSecurities{set: map[string][]*store.Security{testTicker: {securityNoLastDay(), securityNoLastDay()}}}, dummySched, testCfg())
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
	s := newUC(bt, &fakeSecurities{err: errors.New("db down")}, dummySched, testCfg())
	ctx := context.Background()

	err := s.HandleCandle(ctx, smaHist(100), candleAt(0, winStart, 100), nil, false)
	require.Error(t, err)
	require.Contains(t, err.Error(), "db down")
	opens, _ := forwardAll(bt)
	require.Zero(t, opens)
}

// ---------- Сценарий: раннее закрытие перед неторговым днём (по расписанию finam) ----------

func testCfgWithCloseDealTime(closeDealTime int) *trading_system.FuturesUniversalClassicConfig {
	cfg := testCfg()
	cfg.CloseDealTime = closeDealTime
	return cfg
}

func testCfgEarlyClose() *trading_system.FuturesUniversalClassicConfig {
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
	s := newUC(bt, newSecurities(), &stubSchedule{resp: &assets.ScheduleResponse{
		Sessions: []*assets.ScheduleResponse_Sessions{session("CLOSED", nextDay, nextDay.Add(24*time.Hour))},
	}}, testCfgEarlyClose())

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
	s := newUC(bt, newSecurities(), &stubSchedule{resp: &assets.ScheduleResponse{
		Sessions: []*assets.ScheduleResponse_Sessions{session("OPEN", nextDay, nextDay.Add(24*time.Hour))},
	}}, testCfgWithCloseDealTime(winEarlyClose+1))

	hist := historyFromCloses(100, 100, 100, 100, 100, 100)
	ctx := context.Background()

	require.NoError(t, s.HandleCandle(ctx, hist, candleAt(0, winEarlyClose, 100), openPos("BUY"), false))

	_, ok := lastSignalOf(bt, events.IntentClose)
	require.False(t, ok, "если завтра торги есть, раннее закрытие в 22:30 не публикуется")
}

// TestUniversalClassic_EarlyCloseOnFridayWhenTradingTomorrow — в пятницу позиция закрывается
// перед выходными независимо от того, что расписание сообщает о торгах на следующий день.
func TestUniversalClassic_EarlyCloseOnFridayWhenTradingTomorrow(t *testing.T) {
	bt := &recordingBus{}
	// candleAt(4, ...) — пятница 2026-01-09; расписание содержит субботнюю сессию.
	nextDay := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	s := newUC(bt, newSecurities(), &stubSchedule{resp: &assets.ScheduleResponse{
		Sessions: []*assets.ScheduleResponse_Sessions{session("OPEN", nextDay, nextDay.Add(24*time.Hour))},
	}}, testCfgEarlyClose())

	err := s.HandleCandle(context.Background(), historyFromCloses(100, 100, 100, 100, 100, 100), candleAt(4, winEarlyClose, 101), openPos("BUY"), false)
	require.NoError(t, err)

	signals := bt.snapshot()
	require.Len(t, signals, 1, "закрывающая ветка пятницы не должна публиковать дублирующий сигнал")
	require.Equal(t, events.IntentClose, signals[0].Intent)
	require.Equal(t, v1.Side_SIDE_SELL, signals[0].Side)
	require.Equal(t, testSymbol, signals[0].Symbol)
}

// TestUniversalClassic_NoEarlyCloseOnThursdayWhenTradingTomorrow — в четверг ветка пятницы
// не срабатывает, если на следующий день расписание подтверждает торговую сессию.
func TestUniversalClassic_NoEarlyCloseOnThursdayWhenTradingTomorrow(t *testing.T) {
	bt := &recordingBus{}
	// candleAt(3, ...) — четверг 2026-01-08; расписание содержит пятничную сессию.
	nextDay := time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC)
	s := newUC(bt, newSecurities(), &stubSchedule{resp: &assets.ScheduleResponse{
		Sessions: []*assets.ScheduleResponse_Sessions{session("OPEN", nextDay, nextDay.Add(24*time.Hour))},
	}}, testCfgWithCloseDealTime(winEarlyClose+1))

	err := s.HandleCandle(context.Background(), historyFromCloses(100, 100, 100, 100, 100, 100), candleAt(3, winEarlyClose, 101), openPos("BUY"), false)
	require.NoError(t, err)
	require.Zero(t, countIntent(bt, events.IntentClose), "в четверг перед торговой пятницей досрочное закрытие не публикуется")
}

// TestUniversalClassic_EarlyCloseDisabled — config.CloseBeforeNonTradingDayTime == 0
// → раннее закрытие выключено (GetSchedule даже не запрашивается).
func TestUniversalClassic_EarlyCloseDisabled(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, newSecurities(), dummySched, testCfgWithCloseDealTime(winEarlyClose+1))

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

// ---------- TestWarmUp (t-41, треб. 8) ----------

// day0 — базовый торговый день тестов (2026-01-05, candleAt day offset 0).
var day0 = time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)

// TestWarmUp_FullWindows — оба окна в истории за now-день (AC-HAPPY.2, AC-EDGE.7): SMA+индексы+koef
// предвычислены; koef = (end-start)/start.
func TestWarmUp_FullWindows(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, newSecurities(), dummySched, testCfg())
	ctx := context.Background()
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)

	// start-окно (600=10:00) на индексе 5: SMA по 5 предшествующим (595-599)=100.
	// end-окно (630=10:30) на индексе 11: SMA по 6-10 (625-629)=101.
	hist := phOnDay(0, map[int]float64{
		595: 100, 596: 100, 597: 100, 598: 100, 599: 100, 600: 100,
		625: 101, 626: 101, 627: 101, 628: 101, 629: 101, 630: 101,
	})

	require.NoError(t, s.WarmUp(ctx, hist, now))
	require.NotNil(t, s.state.startWindowSMA)
	require.NotNil(t, s.state.endWindowSMA)
	require.InDelta(t, 100.0, *s.state.startWindowSMA, 1e-9)
	require.InDelta(t, 101.0, *s.state.endWindowSMA, 1e-9)
	require.NotNil(t, s.state.koef, "обе SMA есть → koef предвычислен до live-решения")
	require.InDelta(t, (101.0-100.0)/100.0, *s.state.koef, 1e-9)
	require.NotNil(t, s.state.startWindowIdx)
	require.Equal(t, 5, *s.state.startWindowIdx)
	require.NotNil(t, s.state.endWindowIdx)
	require.Equal(t, 11, *s.state.endWindowIdx)
}

// TestWarmUp_PartialStartOnly — только StartWindow в истории (AC-HAPPY.1, треб. 4.6): startWindowSMA(+idx)
// восстановлен, koef == nil (EndWindow придёт live и досчитает). Флагманский путь фичи.
func TestWarmUp_PartialStartOnly(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, newSecurities(), dummySched, testCfg())
	ctx := context.Background()
	now := time.Date(2026, 1, 5, 11, 0, 0, 0, time.UTC) // после Start, до End

	hist := phOnDay(0, map[int]float64{595: 100, 596: 100, 597: 100, 598: 100, 599: 100, 600: 100})

	require.NoError(t, s.WarmUp(ctx, hist, now))
	require.NotNil(t, s.state.startWindowSMA)
	require.InDelta(t, 100.0, *s.state.startWindowSMA, 1e-9)
	require.Equal(t, 5, *s.state.startWindowIdx)
	require.Nil(t, s.state.endWindowSMA, "EndWindow ещё не в истории")
	require.Nil(t, s.state.koef, "частичный прогрев: koef остаётся nil")
}

// TestWarmUp_EmptyHistory — nil/пустая история (AC-EDGE.2): return nil без изменения стейта.
func TestWarmUp_EmptyHistory(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, newSecurities(), dummySched, testCfg())
	ctx := context.Background()
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)

	require.NoError(t, s.WarmUp(ctx, nil, now))
	require.NoError(t, s.WarmUp(ctx, &engine.PriceHistory{Map: map[string]*store.PriceCandle{}}, now))
	require.Nil(t, s.state.startWindowSMA)
	require.Nil(t, s.state.endWindowSMA)
	require.Nil(t, s.state.koef)
}

// TestWarmUp_OtherDaySkips — вчерашняя история (AC-EDGE.1) и утро без now-даты: фильтр дня → no-op.
func TestWarmUp_OtherDaySkips(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, newSecurities(), dummySched, testCfg())
	ctx := context.Background()
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC) // day0

	// последняя свеча — вчера (day -1) → день != now → чужим днём не греем.
	histYesterday := phOnDay(-1, map[int]float64{595: 100, 596: 100, 597: 100, 598: 100, 599: 100, 600: 100})
	require.NoError(t, s.WarmUp(ctx, histYesterday, now))
	require.Nil(t, s.state.startWindowSMA, "вчерашняя история не греется")
	require.Nil(t, s.state.koef)
	require.Nil(t, s.state.security, "до подтверждения дня security не устанавливается")

	// утро: now уже day0, но в истории нет свечей day0 (последняя вчера) → no-op.
	s2 := newUC(bt, newSecurities(), dummySched, testCfg())
	require.NoError(t, s2.WarmUp(ctx, histYesterday, now))
	require.Nil(t, s2.state.startWindowSMA)
}

// TestWarmUp_MixedDays — смесь вчера+сегодня (AC-EDGE.7): фильтр берёт только день последней свечи (day0).
func TestWarmUp_MixedDays(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, newSecurities(), dummySched, testCfg())
	ctx := context.Background()
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)

	// вчера «загрязняем» теми же минутами с другими ценами — в стейт не должны попасть.
	hist := phOnDay(0, map[int]float64{595: 100, 596: 100, 597: 100, 598: 100, 599: 100, 600: 100})
	hist.Slice = append([]*store.PriceCandle{
		candleAt(-1, 595, 200), candleAt(-1, 596, 200), candleAt(-1, 597, 200),
		candleAt(-1, 598, 200), candleAt(-1, 599, 200), candleAt(-1, 600, 200),
	}, hist.Slice...)

	require.NoError(t, s.WarmUp(ctx, hist, now))
	require.NotNil(t, s.state.startWindowSMA)
	require.InDelta(t, 100.0, *s.state.startWindowSMA, 1e-9, "окна считаются только за день последней свечи")
}

// TestWarmUp_SecurityByTicker — state.security == nil → setSecurityBy по ticker первой свечи дня (треб. 4.3).
func TestWarmUp_SecurityByTicker(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, newSecurities(), dummySched, testCfg())
	ctx := context.Background()
	now := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)

	hist := phOnDay(0, map[int]float64{595: 100, 596: 100, 597: 100, 598: 100, 599: 100, 600: 100})
	require.NoError(t, s.WarmUp(ctx, hist, now))
	require.NotNil(t, s.state.security, "security устанавливается по ticker")
}

// TestWarmUp_Idempotent — повторный вызов (AC-EDGE.6): пересчёт по тем же правилам, состояние не
// задваивается (значения перезаписываются консистентно).
func TestWarmUp_Idempotent(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, newSecurities(), dummySched, testCfg())
	ctx := context.Background()
	now := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC)

	hist := phOnDay(0, map[int]float64{
		595: 100, 596: 100, 597: 100, 598: 100, 599: 100, 600: 100,
		630: 101,
	})

	require.NoError(t, s.WarmUp(ctx, hist, now))
	firstKoef := *s.state.koef
	require.NoError(t, s.WarmUp(ctx, hist, now))
	require.InDelta(t, firstKoef, *s.state.koef, 0, "идемпотентно: повторный вызов не меняет koef")
	require.NotNil(t, s.state.startWindowSMA)
}

// TestWarmUp_DeadZone — StartWindow отсутствует в истории и в будущем (AC-EDGE.8): start/koef остаются
// nil без ошибки (день не сохраняется; задокументированное ограничение).
func TestWarmUp_DeadZone(t *testing.T) {
	bt := &recordingBus{}
	s := newUC(bt, newSecurities(), dummySched, testCfg())
	ctx := context.Background()
	now := time.Date(2026, 1, 5, 10, 5, 0, 0, time.UTC) // mid-session, сразу после Start (10:00)

	// свечи только ПОСЛЕ Start (600 отсутствует) — мёртвая зона [Start, Start+лаг).
	hist := phOnDay(0, map[int]float64{601: 100, 602: 100, 603: 100})
	require.NoError(t, s.WarmUp(ctx, hist, now))
	require.Nil(t, s.state.startWindowSMA, "StartWindow не в истории и не в будущем → не восстанавливается")
	require.Nil(t, s.state.koef)
}

// ---------- Интеграция: движок + реальная стратегия (t-41) ----------

// fakePositions — минимальный positionManager/fatalHandlerSetter для движка: без позиции (open разрешён).
type fakePositions struct{}

func (fakePositions) GetPosition(string) *store.FinamPosition { return nil }
func (fakePositions) SetFatalHandler(func(error))             {}

// TestEngineIntegration_PartialWarmupOpens (AC-HAPPY.1): движок стартует mid-session после StartWindow до
// EndWindow → WarmUp восстанавливает startWindowSMA (частичный прогрев), live-EndWindow досчитывает koef,
// на OpenDealTime (live, не cached) публикуется open-сигнал.
func TestEngineIntegration_PartialWarmupOpens(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	bt := &recordingBus{}
	strategy := newUC(bt, newSecurities(), dummySched, testCfg())

	svc := clientmock.NewMockAssetService(ctrl)
	prov := clientmock.NewMockLatestCandlesProvider(ctrl)

	brokerTime := time.Date(2026, 1, 5, 10, 15, 0, 0, time.UTC) // между Start(10:00) и End(10:30)
	hist := phOnDay(0, map[int]float64{595: 100, 596: 100, 597: 100, 598: 100, 599: 100, 600: 100})
	prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		Return(hist.Slice, nil)
	svc.EXPECT().GetTime(gomock.Any()).Return(brokerTime, nil).AnyTimes()

	eng, err := engine.New(newSecurities(), svc, prov, strategy, fakePositions{}, zap.NewNop())
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errC := eng.Run(ctx, testSymbol)

	// Live-свечи 10:24-10:29 (624-629) ценой 150: первая (624) в историю не попадает (движок не добавляет
	// свечу после рестарта при prevPrice==nil), поэтому для 5 предшествующих EndWindow шлём 6 свечей.
	for m := 624; m <= 629; m++ {
		eng.SendPrice(ctx, candleAt(0, m, 150))
	}
	// Live-EndWindow 10:30 (630) ценой 150 → koef = (150-100)/100 = 0.5.
	eng.SendPrice(ctx, candleAt(0, winEnd, 150))
	// Live-OpenDeal 11:00 (660) → koef наличие → BUY open.
	eng.SendPrice(ctx, candleAt(0, winOpen, 150))

	require.Eventually(t, func() bool {
		_, ok := lastSignalOf(bt, events.IntentOpen)
		return ok
	}, time.Second, time.Millisecond)

	openSig, ok := lastSignalOf(bt, events.IntentOpen)
	require.True(t, ok, "после частичного прогрева open-сигнал публикуется на OpenDealTime")
	require.Equal(t, v1.Side_SIDE_BUY, openSig.Side)

	cancel()
	drainEngineErr(t, errC)
}

// drainEngineErr дожидается закрытия errChan движка (потребляя возможные значения).
func drainEngineErr(t *testing.T, ch <-chan error) {
	t.Helper()
	timer := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-timer:
			t.Fatal("engine errChan not closed")
		}
	}
}

// TestEngineIntegration_OpenDealInHistorySkipped (AC-EDGE.5): рестарт в минуту OpenDealTime, свеча
// открытия уже в истории → hasPriceInHistory пропускает её live → открытие в этот день НЕ публикуется
// (принятый край: штатно свеча OpenDeal свежее лага брокера и идёт live).
func TestEngineIntegration_OpenDealInHistorySkipped(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	bt := &recordingBus{}
	strategy := newUC(bt, newSecurities(), dummySched, testCfg())
	svc := clientmock.NewMockAssetService(ctrl)
	prov := clientmock.NewMockLatestCandlesProvider(ctrl)

	brokerTime := time.Date(2026, 1, 5, 10, 35, 0, 0, time.UTC) // после End(10:30), до Open(11:00)
	// История содержит оба окна (start/end → koef=0.5) И свечу открытия 660.
	hist := phOnDay(0, map[int]float64{
		595: 100, 596: 100, 597: 100, 598: 100, 599: 100, 600: 100,
		625: 150, 626: 150, 627: 150, 628: 150, 629: 150, 630: 150,
		660: 150,
	})
	prov.EXPECT().
		ForPreviousPeriod(gomock.Any(), testSymbol, marketdata.TimeFrame_TIME_FRAME_M1, gomock.Any(), gomock.Any()).
		Return(hist.Slice, nil)
	svc.EXPECT().GetTime(gomock.Any()).Return(brokerTime, nil).AnyTimes()

	eng, err := engine.New(newSecurities(), svc, prov, strategy, fakePositions{}, zap.NewNop())
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errC := eng.Run(ctx, testSymbol)

	// Свеча открытия уже в истории → дедуп → HandleCandle не вызывается → open не публикуется.
	eng.SendPrice(ctx, candleAt(0, winOpen, 150))
	require.Never(t, func() bool {
		_, ok := lastSignalOf(bt, events.IntentOpen)
		return ok
	}, 300*time.Millisecond, 20*time.Millisecond, "свеча OpenDeal в истории не инициирует открытие (AC-EDGE.5)")

	cancel()
	drainEngineErr(t, errC)
}
