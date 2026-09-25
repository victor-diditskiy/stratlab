package position

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// logBuf — in-memory zapcore.WriteSyncer, захватывающий строки лога (для Warn-проверок типа AC-EDGE.8).
type logBuf struct {
	mu    sync.Mutex
	lines []string
}

func (b *logBuf) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lines = append(b.lines, string(p))
	return len(p), nil
}

func (b *logBuf) Sync() error { return nil }

func (b *logBuf) all() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, len(b.lines))
	copy(out, b.lines)
	return out
}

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

func (m *fakeMetrics) SignalPublished(robotID, symbol string) {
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

func (m *fakeMetrics) publishedCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.published)
}

// fakeExecutor — фейк orderExecutor (воркер робота вызывает его INLINE, T-22). По умолчанию
// размещение успешно; режимы: critical (персист-сбой: Success:false, Critical:true на каждом вызове),
// reject (отказ брокера: Success:false на каждом вызове), fail (сам Place — ошибка цепочки).
// Для близ-retry (t-43, T-3) — счётчики «первые N вызовов»: rejectN (отказ брокера), criticalN (критический),
// failN (инфра-ошибка через fail); после их исчерпания — success. Place и PlaceRetry считают одни call'ы.
type fakeExecutor struct {
	mu        sync.Mutex
	success   bool
	critical  bool  // если true — каждый вызов критический (existing)
	reject    bool  // если true — каждый вызов отказ (existing)
	fail      error // если != nil — каждый вызов инфра-ошибка (existing)
	rejectN   int   // первые N вызовов → отказ (retriable), далее success (t-43 retry)
	criticalN int   // первые N вызовов → критический, далее success
	failN     int   // первые N вызовов → инфра-ошибка (x.fail), далее success
	calls     int
}

func newSuccessExecutor() *fakeExecutor { return &fakeExecutor{success: true} }

func (x *fakeExecutor) Place(_ context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error) {
	return x.outcome(req)
}

func (x *fakeExecutor) PlaceRetry(_ context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error) {
	return x.outcome(req)
}

func (x *fakeExecutor) outcome(req *events.ExecutionRequest) (*events.ExecutionResult, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.calls++

	// Инфра-ошибка: первые failN вызовов (retriable) — либо постоянный fail при незаданных счётчиках (existing).
	if x.fail != nil {
		if x.failN > 0 {
			x.failN--
			return nil, x.fail
		}
		if x.failN == 0 && x.rejectN == 0 && x.criticalN == 0 && !x.reject && !x.critical {
			return nil, x.fail
		}
	}
	if x.rejectN > 0 { // первые rejectN вызовов — детерминированный отказ (retriable), далее success
		x.rejectN--
		return &events.ExecutionResult{RequestID: req.RequestID, Success: false, Reason: "rejected_by_broker"}, nil
	}
	if x.criticalN > 0 { // первые criticalN вызовов — критический (не retriable), далее success
		x.criticalN--
		return &events.ExecutionResult{RequestID: req.RequestID, Success: false, Critical: true, Reason: "not persisted"}, nil
	}
	if x.critical {
		return &events.ExecutionResult{RequestID: req.RequestID, Success: false, Critical: true, Reason: "not persisted"}, nil
	}
	if x.reject {
		return &events.ExecutionResult{RequestID: req.RequestID, Success: false, Reason: "rejected_by_broker"}, nil
	}
	// success (итог по умолчанию)
	return &events.ExecutionResult{RequestID: req.RequestID, OrderID: "o-x", Success: true}, nil
}

// robotOpenSignal — открывающий сигнал с заполненным RobotID (атрибуция по фасаду, Q5).
func robotOpenSignal(robotID, symbol string, requestID uuid.UUID) *events.StrategySignal {
	return &events.StrategySignal{
		Intent: events.IntentOpen, Symbol: symbol,
		Side: v1.Side_SIDE_BUY, RequestID: requestID, RobotID: robotID,
	}
}

// robotCloseSignal — закрывающий сигнал с заполненными RobotID и PositionID (N5): фасад фильтрует
// по robotID, ядро сегмента валидирует PositionID против открытой позиции (AC-EDGE.4).
func robotCloseSignal(robotID, positionID, symbol string, requestID uuid.UUID) *events.StrategySignal {
	return &events.StrategySignal{
		Intent: events.IntentClose, Symbol: symbol,
		Side: v1.Side_SIDE_SELL, RequestID: requestID,
		RobotID: robotID, PositionID: positionID,
	}
}

// newTestFacade собирает AsyncBus (T-22), фасад робота (владеет воркером), фейки позиций и метрик.
// Воркер исполняет цепочку асинхронно — тесты ждут через Eventually; t.Cleanup закрывает шину.
func newTestFacade(t *testing.T, robotID string) (*events.AsyncBus, *RobotPositionFacade, *fakePositions, *fakeMetrics, *fakeExecutor) {
	t.Helper()
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), time.Second) })
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	ex := newSuccessExecutor()
	f := NewRobotPositionFacade(book, asyncBus, ex, robotID, robotID, "acc-1", zap.NewNop())
	f.SetRunID("run-x")
	fm := &fakeMetrics{}
	f.SetMetricsRecorder(fm)
	return asyncBus, f, positions, fm, ex
}

// publishOpen публикует открывающий сигнал и ждёт, пока воркер доведёт цепочку до позиции в каноне
// (сигнал → segment request → executor inline → apply open). По single-author (t-32) воркер оставляет
// позицию opening (held) — финальный open подтвердит OrderStreamHandler; здесь проверяем held-opening.
func publishOpen(t *testing.T, bus *events.AsyncBus, f *RobotPositionFacade, robotID, symbol string) {
	t.Helper()
	require.NoError(t, bus.Publish(context.Background(), robotOpenSignal(robotID, symbol, uuid.New())))
	require.Eventually(t, func() bool {
		p := f.GetPosition(symbol)
		return p != nil && p.Status == store.PositionStatusOpening
	}, time.Second, time.Millisecond, "воркер должен довести цепочку до held-opening в каноне")
}

// TestFacade_OpenHappyPath — фасад проводит полную цепочку открытия (AC-HAPPY.1/3/6): сигнал →
// draft → Executor inline → open в каноне сегмента.
func TestFacade_OpenHappyPath(t *testing.T) {
	bus, f, _, _, _ := newTestFacade(t, "robot-a")
	require.NoError(t, f.Start())
	publishOpen(t, bus, f, "robot-a", testSymbol)
}

// TestFacade_StartedGate — до Start() робот не зарегистрирован: сигнал игнорируется (AC-EDGE.2);
// после Start — обрабатывается (AC-HAPPY.6). Воркер доводит цепочку до открытой позиции (draft→open),
// поэтому проверяем итог через GetPosition, а не промежуточный draft.
func TestFacade_StartedGate(t *testing.T) {
	bus, f, _, _, _ := newTestFacade(t, "robot-a")
	ctx := context.Background()

	require.NoError(t, bus.Publish(ctx, robotOpenSignal("robot-a", testSymbol, uuid.New())))
	time.Sleep(30 * time.Millisecond)
	require.Nil(t, f.GetPosition(testSymbol), "до Start() робот неизвестен роутеру — сигнал не обрабатывается")

	require.NoError(t, f.Start())
	require.NoError(t, bus.Publish(ctx, robotOpenSignal("robot-a", testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p := f.GetPosition(testSymbol)
		return p != nil && p.Status == store.PositionStatusOpening
	}, time.Second, time.Millisecond, "после Start() первый сигнал не теряется")
}

// TestFacade_GetPositionAfterStop — GetPosition работает и после Stop (C3, AC-EDGE.5).
func TestFacade_GetPositionAfterStop(t *testing.T) {
	bus, f, _, _, _ := newTestFacade(t, "robot-a")
	require.NoError(t, f.Start())
	publishOpen(t, bus, f, "robot-a", testSymbol)
	require.NotNil(t, f.GetPosition(testSymbol))
	f.Stop()
	require.NotNil(t, f.GetPosition(testSymbol), "после Stop снапшот остаётся доступен (AC-EDGE.5)")
}

// TestFacade_MetricsRobotID — отклонение учитывается с robotID-лейблом (AC-HAPPY.8, M5).
func TestFacade_MetricsRobotID(t *testing.T) {
	bus, f, _, fm, _ := newTestFacade(t, "robot-a")
	require.NoError(t, f.Start())
	publishOpen(t, bus, f, "robot-a", testSymbol)
	// Stream-событие по метке снимает гейт reconciled (AC-EDGE-RESTORE.1) — повторное открытие блокируется
	// частным гейтом held (duplicate_open), а не общим not_reconciled (AC-EDGE-RESTORE.9).
	f.book.Segment("robot-a").markReconciled(testSymbol)
	// повторное открытие → гейт duplicate_open в сегменте → фасад считает SignalRejected(robotID,...)
	require.NoError(t, bus.Publish(context.Background(), robotOpenSignal("robot-a", testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		return len(fm.rej()) == 1
	}, time.Second, time.Millisecond, "gейт duplicate_open должен посчитать SignalRejected")
	require.Equal(t, rejCall{robot: "robot-a", symbol: testSymbol, reason: "duplicate_open"}, fm.rej()[0])
}

// TestFacade_TwoRobotsIndependence — два фасада на одной AsyncBus/книге, один символ: каждый открывает
// свою позицию; сигнал чужого/неизвестного робота игнорируется ВСЕМИ фасадами (AC-EDGE.1, AC-EDGE.11).
func TestFacade_TwoRobotsIndependence(t *testing.T) {
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), time.Second) })
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	fa := NewRobotPositionFacade(book, asyncBus, newSuccessExecutor(), "robot-a", "robot-a", "acc-1", zap.NewNop())
	fa.SetRunID("run-a")
	fb := NewRobotPositionFacade(book, asyncBus, newSuccessExecutor(), "robot-b", "robot-b", "acc-1", zap.NewNop())
	fb.SetRunID("run-b")
	require.NoError(t, fa.Start())
	require.NoError(t, fb.Start())

	publishOpen(t, asyncBus, fa, "robot-a", testSymbol)
	publishOpen(t, asyncBus, fb, "robot-b", testSymbol)

	pa, pb := fa.GetPosition(testSymbol), fb.GetPosition(testSymbol)
	require.NotNil(t, pa)
	require.NotNil(t, pb)
	require.NotEqual(t, pa.ID, pb.ID)

	beforeA := len(fa.seg.bySymbol[testSymbol])
	beforeB := len(fb.seg.bySymbol[testSymbol])
	require.NoError(t, asyncBus.Publish(context.Background(), robotOpenSignal("robot-unknown", testSymbol, uuid.New())))
	time.Sleep(30 * time.Millisecond)
	require.Len(t, fa.seg.bySymbol[testSymbol], beforeA, "чужой сигнал игнорируется фасадом A")
	require.Len(t, fb.seg.bySymbol[testSymbol], beforeB, "чужой сигнал игнорируется фасадом B")
}

// TestFacade_CriticalEscalationPerRobot — критический исход (Success:false, Critical:true) от
// Executor'а робота A эскалирует/останавливает ТОЛЬКО A; робот B не затронут (K1, AC-ERR.6/7,
// треб. 23/AC-ERR.8). У A воркер получает Critical → ошибка цепочки → onFatal A.
func TestFacade_CriticalEscalationPerRobot(t *testing.T) {
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), time.Second) })
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	exA := &fakeExecutor{critical: true}
	fa := NewRobotPositionFacade(book, asyncBus, exA, "robot-a", "robot-a", "acc-1", zap.NewNop())
	fa.SetRunID("run-a")
	exB := newSuccessExecutor()
	fb := NewRobotPositionFacade(book, asyncBus, exB, "robot-b", "robot-b", "acc-1", zap.NewNop())
	fb.SetRunID("run-b")
	require.NoError(t, fa.Start())
	require.NoError(t, fb.Start())

	var muA, muB sync.Mutex
	var aErr, bErr error
	fa.SetFatalHandler(func(e error) { muA.Lock(); aErr = e; muA.Unlock() })
	fb.SetFatalHandler(func(e error) { muB.Lock(); bErr = e; muB.Unlock() })

	// A открывает → Executor возвращает Critical (order placed, not persisted) → воркер A эскалирует.
	require.NoError(t, asyncBus.Publish(context.Background(), robotOpenSignal("robot-a", testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		muA.Lock()
		defer muA.Unlock()
		return aErr != nil
	}, time.Second, time.Millisecond, "воркер A должен эскалировать по критическому персист-сбою размещения")
	// B открывает нормально (success-воркер) и не эскалирует.
	require.NoError(t, asyncBus.Publish(context.Background(), robotOpenSignal("robot-b", testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p := fb.GetPosition(testSymbol)
		return p != nil && p.Status == store.PositionStatusOpening
	}, time.Second, time.Millisecond, "робот B открывает позицию — его воркер жив")
	muB.Lock()
	require.Nil(t, bErr, "робот B не эскалирует по чужому критическому результату")
	muB.Unlock()
}

// TestFacade_RestoreThroughFacade — Restore через фасад восстанавливает позицию и считает метрику
// длительности (треб. 10, AC-HAPPY.4). open-позиция подтверждается открывающей FILLED-заявкой
// (t-27 треб. 12/AC-EDGE.12), иначе была бы откачена как phantom-open.
func TestFacade_RestoreThroughFacade(t *testing.T) {
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), time.Second) })
	positions := newFakePositions()
	positions.pos["pos-open"] = &store.FinamPosition{
		ID: "pos-open", RobotID: "robot-a", Symbol: testSymbol, Status: store.PositionStatusOpen, Side: "BUY",
	}
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-a", "pos-open", "o-open", orders.OrderStatus_ORDER_STATUS_FILLED)}
	book := NewPositionBook(positions, newFakeLocalOrders(), fo, testRisk(), nil, zap.NewNop())
	f := NewRobotPositionFacade(book, asyncBus, newSuccessExecutor(), "robot-a", "robot-a", "acc-1", zap.NewNop())
	f.SetRunID("run-x")
	fm := &fakeMetrics{}
	f.SetMetricsRecorder(fm)

	require.NoError(t, f.Restore(context.Background(), testSymbol))
	require.NotNil(t, f.GetPosition(testSymbol))
	require.Equal(t, 1, fm.restores, "метрика длительности восстановления посчитана")
}

// TestFacade_CloseAcceptedStaysClosing — закрытие через фасад с валидацией PositionID (AC-HAPPY.2/N5):
// «принятый» результат (success) оставляет позицию closing (single-author) — closed поставит стрим.
// Открытая позиция сидируется напрямую (воркер не доводит до open).
func TestFacade_CloseAcceptedStaysClosing(t *testing.T) {
	bus, f, _, _, _ := newTestFacade(t, "robot-a")
	require.NoError(t, f.Start())

	open := openHeldPosition(t, f.seg)
	// Stream-событие снимает гейт reconciled (AC-EDGE-RESTORE.1) — иначе close блокировался бы not_reconciled.
	f.seg.markReconciled(testSymbol)
	require.NoError(t, bus.Publish(context.Background(), robotCloseSignal("robot-a", open.ID, testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p := f.GetPosition(testSymbol)
		return p != nil && p.Status == store.PositionStatusClosing
	}, time.Second, time.Millisecond, "принятое закрытие → позиция closing (fill подтвердит стрим)")
}

// execCalls — конкурентно-безопасное чтение числа вызовов fakeExecutor.
func execCalls(ex *fakeExecutor) int {
	ex.mu.Lock()
	defer ex.mu.Unlock()
	return ex.calls
}

// TestFacade_CloseRetry_ReplacesOnce — AC-EDGE.6 (t-43, T-3): детерминированный отказ брокера запускает retry;
// повторная попытка PlaceRetry реально переразмещает (счётчик вызовов растёт до 2), успех доводит позицию до closing.
func TestFacade_CloseRetry_ReplacesOnce(t *testing.T) {
	bus, f, _, _, ex := newTestFacade(t, "robot-a")
	ex.rejectN = 1 // 1-я Place → отказ (retriable), 2-я PlaceRetry → success
	require.NoError(t, f.Start())

	open := openHeldPosition(t, f.seg)
	f.seg.markReconciled(testSymbol)
	require.NoError(t, bus.Publish(context.Background(), robotCloseSignal("robot-a", open.ID, testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p := f.GetPosition(testSymbol)
		return p != nil && p.Status == store.PositionStatusClosing
	}, time.Second, time.Millisecond, "после retry успех → позиция closing")

	require.Equal(t, 2, execCalls(ex), "1 Place (отказ) + 1 PlaceRetry (успех) — retry реально переразмещает")
}

// TestFacade_CloseRetry_ExhaustEscalates — AC-ERR.1 (t-43, T-3): исчерпание N=3 попыток (все «заявка не
// создана», не Critical) → критическая эскалация робота; позиция остаётся open; близ не исполнен.
func TestFacade_CloseRetry_ExhaustEscalates(t *testing.T) {
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), time.Second) })
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	ex := &fakeExecutor{reject: true} // постоянный отказ брокера
	f := NewRobotPositionFacade(book, asyncBus, ex, "robot-a", "robot-a", "acc-1", zap.NewNop())
	f.SetRunID("run-a")
	require.NoError(t, f.Start())
	var mu sync.Mutex
	var fatal error
	f.SetFatalHandler(func(e error) { mu.Lock(); fatal = e; mu.Unlock() })

	open := openHeldPosition(t, f.seg)
	f.seg.markReconciled(testSymbol)
	require.NoError(t, asyncBus.Publish(context.Background(), robotCloseSignal("robot-a", open.ID, testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return fatal != nil
	}, time.Second, time.Millisecond, "исчерпание retry → критическая эскалация робота")

	require.Equal(t, closePlaceMaxAttempts, execCalls(ex), "ровно N=3 реальных попыток размещения")
	p := f.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpen, p.Status, "позиция остаётся open, близ не исполнен")

	// F.2/AC-ERR.1: после критической эскалации близ-retry pending[symbol] снят фасадом — символ не заблокирован.
	f.seg.segMu.Lock()
	_, pendingLeft := f.seg.pending[testSymbol]
	f.seg.segMu.Unlock()
	require.False(t, pendingLeft, "поле исчерпания retry pending для символа снято фасадом (AC-ERR.1)")
}

// TestFacade_CloseCriticalNotRetried — AC-ERR.2 (t-43, T-3): !Success && Critical (ордер у брокера, но не в
// БД — рассинхронизация) → retry НЕ запускается, немедленная критическая эскалация (ровно 1 вызов).
func TestFacade_CloseCriticalNotRetried(t *testing.T) {
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), time.Second) })
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	ex := &fakeExecutor{critical: true}
	f := NewRobotPositionFacade(book, asyncBus, ex, "robot-a", "robot-a", "acc-1", zap.NewNop())
	f.SetRunID("run-a")
	require.NoError(t, f.Start())
	var mu sync.Mutex
	var fatal error
	f.SetFatalHandler(func(e error) { mu.Lock(); fatal = e; mu.Unlock() })

	open := openHeldPosition(t, f.seg)
	f.seg.markReconciled(testSymbol)
	require.NoError(t, asyncBus.Publish(context.Background(), robotCloseSignal("robot-a", open.ID, testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return fatal != nil
	}, time.Second, time.Millisecond, "Critical → эскалация без retry")

	require.Equal(t, 1, execCalls(ex), "при !Success && Critical retry не запускается (1 вызов)")
}

// TestFacade_CloseRetry_WarnLogOnRetry — AC-EDGE.8 (t-43, T-3.4): при retriable-попытке пишется лог Warn
// с полем номера попытки (attempt) и reason перед backoff.
func TestFacade_CloseRetry_WarnLogOnRetry(t *testing.T) {
	buf := &logBuf{}
	core := zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), buf, zapcore.WarnLevel)
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), time.Second) })
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	ex := &fakeExecutor{rejectN: 1}
	f := NewRobotPositionFacade(book, asyncBus, ex, "robot-a", "robot-a", "acc-1", zap.New(core))
	f.SetRunID("run-a")
	require.NoError(t, f.Start())

	open := openHeldPosition(t, f.seg)
	f.seg.markReconciled(testSymbol)
	require.NoError(t, asyncBus.Publish(context.Background(), robotCloseSignal("robot-a", open.ID, testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p := f.GetPosition(testSymbol)
		return p != nil && p.Status == store.PositionStatusClosing
	}, time.Second, time.Millisecond, "после retry успех → closing")

	var found bool
	for _, l := range buf.all() {
		if strings.Contains(l, "close order placement retriable failure") && strings.Contains(l, `"attempt":1`) {
			found = true
		}
	}
	require.True(t, found, "на retriable-попытке должна быть Warn-запись с номером попытки (AC-EDGE.8)")

	// F.1/final-verification: Warn-лог должен нести поле backoff (задержка до следующей попытки).
	var backoffFound bool
	for _, l := range buf.all() {
		if strings.Contains(l, "close order placement retriable failure") && strings.Contains(l, `"backoff":`) {
			backoffFound = true
		}
	}
	require.True(t, backoffFound, "Warn-лог близ-retry должен содержать поле backoff (AC-EDGE.8)")
}

// TestFacade_ChainErrorEscalatesPerRobot — ошибка цепочки воркера робота A (сбой Executor'а на
// этапе размещения) эскалирует критически ТОЛЬКО A; робот B (свой рабочий Executor) не затронут
// (треб. 23/AC-ERR.8, AC-ERR.6). Ошибка цепочки из любого звена — onFatal per-робот.
func TestFacade_ChainErrorEscalatesPerRobot(t *testing.T) {
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), time.Second) })
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	exA := &fakeExecutor{fail: errors.New("chain failed")} // сбой цепочки A (напр. Executor.Place error)
	fa := NewRobotPositionFacade(book, asyncBus, exA, "robot-a", "robot-a", "acc-1", zap.NewNop())
	fa.SetRunID("run-a")
	exB := newSuccessExecutor()
	fb := NewRobotPositionFacade(book, asyncBus, exB, "robot-b", "robot-b", "acc-1", zap.NewNop())
	fb.SetRunID("run-b")
	require.NoError(t, fa.Start())
	require.NoError(t, fb.Start())

	var muA, muB sync.Mutex
	var aErr, bErr error
	fa.SetFatalHandler(func(e error) { muA.Lock(); aErr = e; muA.Unlock() })
	fb.SetFatalHandler(func(e error) { muB.Lock(); bErr = e; muB.Unlock() })

	require.NoError(t, asyncBus.Publish(context.Background(), robotOpenSignal("robot-a", testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		muA.Lock()
		defer muA.Unlock()
		return aErr != nil
	}, time.Second, time.Millisecond, "фасад робота A эскалирует по ошибке цепочки (Executor сбой по требованию 23)")
	// B открывает позицию нормально и не эскалирует по чужой ошибке цепочки.
	require.NoError(t, asyncBus.Publish(context.Background(), robotOpenSignal("robot-b", testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p := fb.GetPosition(testSymbol)
		return p != nil && p.Status == store.PositionStatusOpening
	}, time.Second, time.Millisecond, "робот B открывает позицию — его воркер жив")
	muB.Lock()
	require.Nil(t, bErr, "робот B не эскалирует по чужой ошибке цепочки")
	muB.Unlock()
}

// TestFacade_EmptyRobotIDIgnored — пустой StrategySignal.RobotID игнорируется ВСЕМИ фасадами
// (K5, AC-EDGE.11): ни один сегмент не создаёт позицию (роутер AsyncBus игнорирует пустой robotID).
func TestFacade_EmptyRobotIDIgnored(t *testing.T) {
	bus, f, positions, _, _ := newTestFacade(t, "robot-a")
	require.NoError(t, f.Start())
	ctx := context.Background()

	require.NoError(t, bus.Publish(ctx, &events.StrategySignal{
		Intent: events.IntentOpen, Symbol: testSymbol,
		Side: v1.Side_SIDE_BUY, RequestID: uuid.New(), RobotID: "",
	}))
	time.Sleep(30 * time.Millisecond)
	d, _ := positions.GetDraftPositionsByRobot(ctx, "robot-a")
	require.Len(t, d, 0, "пустой RobotID не создаёт draft (K5, AC-EDGE.11)")
	require.Nil(t, f.GetPosition(testSymbol))
}

// TestFacade_ConcurrentTwoRobots — конкуретная публикация двумя роботами на общую AsyncBus
// (AC-EDGE.9): инварианты сегментов не нарушаются (у каждого робота ≤1 открытая на символ,
// повторные open отклоняются гейтом duplicate_open). Запустить под -race.
func TestFacade_ConcurrentTwoRobots(t *testing.T) {
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(context.Background(), time.Second) })
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	fa := NewRobotPositionFacade(book, asyncBus, newSuccessExecutor(), "robot-a", "robot-a", "acc-1", zap.NewNop())
	fa.SetRunID("run-a")
	fb := NewRobotPositionFacade(book, asyncBus, newSuccessExecutor(), "robot-b", "robot-b", "acc-1", zap.NewNop())
	fb.SetRunID("run-b")
	require.NoError(t, fa.Start())
	require.NoError(t, fb.Start())

	const n = 100
	var wg sync.WaitGroup
	for _, robot := range []string{"robot-a", "robot-b"} {
		wg.Add(1)
		go func(robot string) {
			defer wg.Done()
			for i := 0; i < n; i++ {
				_ = asyncBus.Publish(context.Background(), robotOpenSignal(robot, testSymbol, uuid.New()))
			}
		}(robot)
	}
	wg.Wait()

	// Инвариант v1: ≤1 открытая на (robotID,symbol); повторные open отклоняются гейтом duplicate_open.
	require.Eventually(t, func() bool {
		fa.seg.segMu.Lock()
		defer fa.seg.segMu.Unlock()
		fb.seg.segMu.Lock()
		defer fb.seg.segMu.Unlock()
		return len(fa.seg.bySymbol[testSymbol]) == 1 && len(fb.seg.bySymbol[testSymbol]) == 1
	}, time.Second, time.Millisecond)
	require.NotNil(t, fa.GetPosition(testSymbol))
	require.NotNil(t, fb.GetPosition(testSymbol))
}
