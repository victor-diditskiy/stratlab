package position

import (
	"context"
	"sync"
	"testing"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// fakeMetrics — фейк metricsRecorder, захватывает вызовы для проверки robotID-лейбла (AC-HAPPY.8).
type fakeMetrics struct {
	mu        sync.Mutex
	published []string
	rejected  []rejCall
	restores  int
}

type rejCall struct {
	robot, symbol, reason string
}

func (m *fakeMetrics) SignalPublished(symbol string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.published = append(m.published, symbol)
}

func (m *fakeMetrics) SignalRejected(robot, symbol, reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rejected = append(m.rejected, rejCall{robot, symbol, reason})
}

func (m *fakeMetrics) PositionRestoreObserve(_ string, _ float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.restores++
}

func (m *fakeMetrics) rej() []rejCall {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]rejCall(nil), m.rejected...)
}

// robotOpenSignal — открывающий сигнал с заполненным RobotID (атрибуция по фасаду, Q5).
func robotOpenSignal(robotID, symbol string, requestID uuid.UUID) *events.StrategySignal {
	return &events.StrategySignal{
		Intent: events.IntentOpen, Symbol: symbol,
		Side: v1.Side_SIDE_BUY, Size: 1, RequestID: requestID, RobotID: robotID,
	}
}

// newTestFacade собирает шину, фасад робота, фейки позиций и метрик.
func newTestFacade(robotID string) (*events.InMemoryBus, *RobotPositionFacade, *fakePositions, *fakeMetrics) {
	bus := events.NewInMemoryBus(zap.NewNop())
	positions := newFakePositions()
	book := NewPositionBook(bus, positions, newFakeLocalOrders(), newFakeOrders(), zap.NewNop())
	f := NewRobotPositionFacade(book, robotID, "acc-1", zap.NewNop())
	f.SetRunID("run-x")
	fm := &fakeMetrics{}
	f.SetMetricsRecorder(fm)
	return bus, f, positions, fm
}

// publishOpen публикует открывающий сигнал и применяет успешный результат через синхронную шину
// (result доставляется фасаду как от Executor).
func publishOpen(t *testing.T, bus *events.InMemoryBus, f *RobotPositionFacade, robotID, symbol string) {
	ctx := context.Background()
	req := uuid.New()
	require.NoError(t, bus.Publish(ctx, robotOpenSignal(robotID, symbol, req)))
	require.NoError(t, bus.Publish(ctx, &events.ExecutionResult{RequestID: req, OrderID: "o-x", Success: true}))
}

// TestFacade_OpenHappyPath — фасад проводит полную цепочку открытия (AC-HAPPY.1/3): сигнал →
// draft → результат → open в памяти.
func TestFacade_OpenHappyPath(t *testing.T) {
	bus, f, _, _ := newTestFacade("robot-a")
	require.NoError(t, f.Start())
	publishOpen(t, bus, f, "robot-a", testSymbol)
	p := f.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpen, p.Status)
}

// TestFacade_StartedGate — до Start() сигнал не обрабатывается, после — обрабатывается (AC-HAPPY.6).
func TestFacade_StartedGate(t *testing.T) {
	bus, f, positions, _ := newTestFacade("robot-a")
	ctx := context.Background()

	require.NoError(t, bus.Publish(ctx, robotOpenSignal("robot-a", testSymbol, uuid.New())))
	d, _ := positions.GetDraftPositionsByRobot(ctx, "robot-a")
	require.Len(t, d, 0, "до Start() сигнал не должен обрабатываться")

	require.NoError(t, f.Start())
	require.NoError(t, bus.Publish(ctx, robotOpenSignal("robot-a", testSymbol, uuid.New())))
	d, _ = positions.GetDraftPositionsByRobot(ctx, "robot-a")
	require.Len(t, d, 1, "после Start() первый сигнал не теряется")
}

// TestFacade_GetPositionAfterStop — GetPosition работает и после Stop (C3, AC-EDGE.5).
func TestFacade_GetPositionAfterStop(t *testing.T) {
	bus, f, _, _ := newTestFacade("robot-a")
	require.NoError(t, f.Start())
	publishOpen(t, bus, f, "robot-a", testSymbol)
	require.NotNil(t, f.GetPosition(testSymbol))
	f.Stop()
	require.NotNil(t, f.GetPosition(testSymbol), "после Stop снапшот остаётся доступен (AC-EDGE.5)")
}

// TestFacade_MetricsRobotID — отклонение учитывается с robotID-лейблом (AC-HAPPY.8, M5).
func TestFacade_MetricsRobotID(t *testing.T) {
	bus, f, _, fm := newTestFacade("robot-a")
	require.NoError(t, f.Start())
	publishOpen(t, bus, f, "robot-a", testSymbol)
	// повторное открытие → гейт duplicate_open в сегменте → фасад считает SignalRejected(robotID,...)
	require.NoError(t, bus.Publish(context.Background(), robotOpenSignal("robot-a", testSymbol, uuid.New())))
	rej := fm.rej()
	require.Len(t, rej, 1)
	require.Equal(t, rejCall{robot: "robot-a", symbol: testSymbol, reason: "duplicate_open"}, rej[0])
}

// TestFacade_TwoRobotsIndependence — два фасада на одной шине/книге, один символ: каждый открывает
// свою позицию; сигнал чужого/неизвестного робота игнорируется ВСЕМИ фасадами (AC-EDGE.1, AC-EDGE.11).
func TestFacade_TwoRobotsIndependence(t *testing.T) {
	bus := events.NewInMemoryBus(zap.NewNop())
	positions := newFakePositions()
	book := NewPositionBook(bus, positions, newFakeLocalOrders(), newFakeOrders(), zap.NewNop())
	fa := NewRobotPositionFacade(book, "robot-a", "acc-1", zap.NewNop())
	fa.SetRunID("run-a")
	fb := NewRobotPositionFacade(book, "robot-b", "acc-1", zap.NewNop())
	fb.SetRunID("run-b")
	require.NoError(t, fa.Start())
	require.NoError(t, fb.Start())

	publishOpen(t, bus, fa, "robot-a", testSymbol)
	publishOpen(t, bus, fb, "robot-b", testSymbol)

	pa, pb := fa.GetPosition(testSymbol), fb.GetPosition(testSymbol)
	require.NotNil(t, pa)
	require.NotNil(t, pb)
	require.NotEqual(t, pa.ID, pb.ID)

	beforeA := len(fa.seg.bySymbol[testSymbol])
	beforeB := len(fb.seg.bySymbol[testSymbol])
	require.NoError(t, bus.Publish(context.Background(), robotOpenSignal("robot-unknown", testSymbol, uuid.New())))
	require.Len(t, fa.seg.bySymbol[testSymbol], beforeA, "чужой сигнал игнорируется фасадом A")
	require.Len(t, fb.seg.bySymbol[testSymbol], beforeB, "чужой сигнал игнорируется фасадом B")
}

// TestFacade_ForeignResultIgnored — ExecutionResult с чужым requestID не меняет состояние и не
// эскалирует даже при Critical (AC-EDGE.2, K2).
func TestFacade_ForeignResultIgnored(t *testing.T) {
	bus, f, _, _ := newTestFacade("robot-a")
	require.NoError(t, f.Start())
	ctx := context.Background()

	var fatalErr error
	f.SetFatalHandler(func(e error) { fatalErr = e })

	require.NoError(t, bus.Publish(ctx, &events.ExecutionResult{
		RequestID: uuid.New(), OrderID: "o-foreign", Success: false, Critical: true,
	}))
	assert.Nil(t, fatalErr, "чужой requestID не должен эскалировать")
	assert.Nil(t, f.GetPosition(testSymbol))
}

// TestFacade_CriticalEscalationPerRobot — критический результат (Success=false, Critical=true) по
// requestID робота A эскалирует/останавливает ТОЛЬКО A; робот B не затронут (K1, AC-ERR.6).
func TestFacade_CriticalEscalationPerRobot(t *testing.T) {
	bus := events.NewInMemoryBus(zap.NewNop())
	positions := newFakePositions()
	book := NewPositionBook(bus, positions, newFakeLocalOrders(), newFakeOrders(), zap.NewNop())
	fa := NewRobotPositionFacade(book, "robot-a", "acc-1", zap.NewNop())
	fa.SetRunID("run-a")
	fb := NewRobotPositionFacade(book, "robot-b", "acc-1", zap.NewNop())
	fb.SetRunID("run-b")
	require.NoError(t, fa.Start())
	require.NoError(t, fb.Start())
	ctx := context.Background()

	// A начинает открытие → у A есть pending с requestID reqA (у B этого requestID нет).
	reqA := uuid.New()
	require.NoError(t, bus.Publish(ctx, robotOpenSignal("robot-a", testSymbol, reqA)))

	var aErr, bErr error
	fa.SetFatalHandler(func(e error) { aErr = e })
	fb.SetFatalHandler(func(e error) { bErr = e })

	require.NoError(t, bus.Publish(ctx, &events.ExecutionResult{
		RequestID: reqA, Success: false, Critical: true,
	}))
	require.Error(t, aErr, "владелец requestID эскалирует критически")
	require.Nil(t, bErr, "робот B (не владелец) не эскалирует по чужому критическому результату")
}

// TestFacade_RestoreThroughFacade — Restore через фасад восстанавливает позицию и считает метрику
// длительности (треб. 10, AC-HAPPY.4).
func TestFacade_RestoreThroughFacade(t *testing.T) {
	bus := events.NewInMemoryBus(zap.NewNop())
	positions := newFakePositions()
	positions.pos["pos-open"] = &store.FinamPosition{
		ID: "pos-open", RobotID: "robot-a", Symbol: testSymbol, Status: store.PositionStatusOpen, Side: "BUY",
	}
	book := NewPositionBook(bus, positions, newFakeLocalOrders(), newFakeOrders(), zap.NewNop())
	f := NewRobotPositionFacade(book, "robot-a", "acc-1", zap.NewNop())
	f.SetRunID("run-x")
	fm := &fakeMetrics{}
	f.SetMetricsRecorder(fm)

	require.NoError(t, f.Restore(context.Background(), testSymbol))
	require.NotNil(t, f.GetPosition(testSymbol))
	require.Equal(t, 1, fm.restores, "метрика длительности восстановления посчитана")
}
