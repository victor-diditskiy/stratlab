package position

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

const testSymbol = "CRU6@RTSX"

// fakePositions — in-memory PositionStore-дублёр (юнит-тесты без БД).
type fakePositions struct {
	mu  sync.Mutex
	pos map[string]*store.FinamPosition // id -> позиция
	seq int

	failCreate    error
	failMarkOpen  error
	failMarkFail  error
	failMarkPend  error
	failClose     error
	failGetOpen   error
	failGetDrafts error
}

func newFakePositions() *fakePositions {
	return &fakePositions{pos: map[string]*store.FinamPosition{}}
}

func (f *fakePositions) CreatePosition(_ context.Context, p *store.FinamPosition) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failCreate != nil {
		return f.failCreate
	}
	f.seq++
	p.ID = fmt.Sprintf("pos-%d", f.seq)
	c := *p
	f.pos[p.ID] = &c
	return nil
}

func (f *fakePositions) MarkOpen(_ context.Context, id, openOrderID string, openedAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failMarkOpen != nil {
		return f.failMarkOpen
	}
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	p.Status = store.PositionStatusOpen
	p.OpenOrderID = &openOrderID
	p.OpenedAt = openedAt
	return nil
}

func (f *fakePositions) MarkPending(_ context.Context, id, openOrderID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failMarkPend != nil {
		return f.failMarkPend
	}
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	p.Status = store.PositionStatusPending
	oid := openOrderID
	p.OpenOrderID = &oid
	return nil
}

func (f *fakePositions) MarkFailed(_ context.Context, id, reason string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failMarkFail != nil {
		return f.failMarkFail
	}
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	p.Status = store.PositionStatusFailed
	return nil
}

func (f *fakePositions) ClosePosition(_ context.Context, id, closeOrderID string, closedAt time.Time,
	_, _, _ *decimal.Decimal) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failClose != nil {
		return f.failClose
	}
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	p.Status = store.PositionStatusClosed
	p.CloseOrderID = &closeOrderID
	p.ClosedAt = &closedAt
	return nil
}

func (f *fakePositions) GetOpenPositionsByRobot(_ context.Context, robotID string) ([]*store.FinamPosition, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failGetOpen != nil {
		return nil, f.failGetOpen
	}
	var out []*store.FinamPosition
	for _, p := range f.pos {
		if p.RobotID == robotID && p.Status == store.PositionStatusOpen {
			c := *p
			out = append(out, &c)
		}
	}
	return out, nil
}

func (f *fakePositions) GetDraftPositionsByRobot(_ context.Context, robotID string) ([]*store.FinamPosition, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*store.FinamPosition
	for _, p := range f.pos {
		if p.RobotID == robotID && p.Status == store.PositionStatusDraft {
			c := *p
			out = append(out, &c)
		}
	}
	return out, nil
}

func (f *fakePositions) get(id string) *store.FinamPosition {
	f.mu.Lock()
	defer f.mu.Unlock()
	if p, ok := f.pos[id]; ok {
		c := *p
		return &c
	}
	return nil
}

func (f *fakePositions) all() []*store.FinamPosition {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*store.FinamPosition, 0, len(f.pos))
	for _, p := range f.pos {
		c := *p
		out = append(out, &c)
	}
	return out
}

// fakeOrders — фейк ordersReader: возвращает заданный срез брокерских заявок (26a-i);
// failGetOrders эмулирует сбой GetOrders на старте (AC-EDGE.19/AC-ERR.3).
type fakeOrders struct {
	mu      sync.Mutex
	orders  []BrokerOrder
	failGet error
}

func newFakeOrders() *fakeOrders { return &fakeOrders{} }

// fakeLocalOrders — фейк localOrders: возвращает локальные заявки позиции (finam_orders),
// failGet эмулирует сбой запроса на старте (26a-viii).
type fakeLocalOrders struct {
	mu     sync.Mutex
	orders map[string][]*store.FinamOrder // positionID -> заявки
	fail   error
}

func newFakeLocalOrders() *fakeLocalOrders {
	return &fakeLocalOrders{orders: map[string][]*store.FinamOrder{}}
}

func (f *fakeLocalOrders) GetOrdersByPositionID(_ context.Context, positionID string) ([]*store.FinamOrder, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return nil, f.fail
	}
	// Копия, чтобы тест не зависел от мутации.
	orig := f.orders[positionID]
	out := make([]*store.FinamOrder, len(orig))
	copy(out, orig)
	return out, nil
}

// addOrder кладёт локальную заявку позиции (side — направление открывающей заявки).
func (f *fakeLocalOrders) addOrder(positionID, orderID, side string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	oid := orderID
	f.orders[positionID] = append(f.orders[positionID], &store.FinamOrder{
		OrderID: orderID, PositionID: positionID, Side: side, Status: &oid,
	})
}

func (f *fakeOrders) GetOrders(_ context.Context, _ string) ([]BrokerOrder, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failGet != nil {
		return nil, f.failGet
	}
	return f.orders, nil
}

// brokerOrder строит BrokerOrder с меткой robotID:positionID:side (12g) и заданным статусом.
func brokerOrder(robotID, positionID, orderID string, status orders.OrderStatus) BrokerOrder {
	return BrokerOrder{
		ID:      orderID,
		Comment: fmt.Sprintf("%s:%s:BUY", robotID, positionID),
		Status:  status,
	}
}

// execSim — симулятор Executor: подписан на execution.request, при получении публикует
// ExecutionResult (эхо RequestID). Позволяет тестировать полный цикл PM без реального Executor.
type execSim struct {
	mu       sync.Mutex
	requests []*events.ExecutionRequest
	success  bool
	orderSeq int
	reply    bool // false — только записать запрос, не публиковать результат (для теста in_flight)
	bus      *events.InMemoryBus
}

func newExecSim(bus *events.InMemoryBus, success bool) *execSim {
	// По умолчанию симулятор отвечает на исполнение результатом; reply=false — только записать
	// запрос (для теста in-flight гейта, когда результат не приходит).
	s := &execSim{success: success, bus: bus, reply: true}
	_, _ = bus.Subscribe(events.TopicExecutionRequest, func(ctx context.Context, ev events.Event) error {
		req, ok := ev.(*events.ExecutionRequest)
		if !ok {
			return nil
		}
		s.mu.Lock()
		s.requests = append(s.requests, req)
		orderID := fmt.Sprintf("order-%d", s.orderSeq)
		s.orderSeq++
		reply := s.reply
		success := s.success
		s.mu.Unlock()

		if !reply {
			return nil
		}
		return bus.Publish(ctx, &events.ExecutionResult{
			RequestID: req.RequestID,
			OrderID:   orderID,
			Success:   success,
			Reason:    reasonFor(success),
		})
	})
	return s
}

func reasonFor(success bool) string {
	if success {
		return "ok"
	}
	return "rejected-by-broker"
}

func (s *execSim) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.requests)
}

// requestPositionID возвращает PositionID i-го зафиксированного ExecutionRequest (связь ордера с
// позицией несёт сам запрос; Executor проставит её при CreateOrder).
func (s *execSim) requestPositionID(i int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i < 0 || i >= len(s.requests) {
		return ""
	}
	return s.requests[i].PositionID
}

// newTestPM собирает шину, PM и фейки.
func newTestPM(t *testing.T, simSuccess bool) (*events.InMemoryBus, *Manager, *fakePositions, *execSim) {
	t.Helper()
	bus := events.NewInMemoryBus(zap.NewNop())
	positions := newFakePositions()
	m := NewManager(bus, positions, newFakeLocalOrders(), newFakeOrders(), "robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	sim := newExecSim(bus, simSuccess)
	m.Start()
	return bus, m, positions, sim
}

func openSignal(symbol string, requestID uuid.UUID) *events.StrategySignal {
	return &events.StrategySignal{
		Intent:    events.IntentOpen,
		Symbol:    symbol,
		Side:      v1.Side_SIDE_BUY,
		Size:      1,
		RequestID: requestID,
	}
}

func closeSignal(symbol string, requestID uuid.UUID) *events.StrategySignal {
	return &events.StrategySignal{
		Intent:    events.IntentClose,
		Symbol:    symbol,
		Side:      v1.Side_SIDE_SELL,
		Size:      1,
		RequestID: requestID,
	}
}

// TestManager_OpenHappyPath — открытие: draft → ExecutionRequest → success → open в памяти и БД
// (AC-HAPPY.2, AC-EDGE.3), связка обоих и очистка pending.
func TestManager_OpenHappyPath(t *testing.T) {
	ctx := context.Background()
	bus, m, positions, sim := newTestPM(t, true)

	rid := uuid.New()
	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, rid)))

	require.Equal(t, 1, sim.count(), "один ExecutionRequest отправлен")
	all := positions.all()
	require.Len(t, all, 1)
	assert.Equal(t, store.PositionStatusOpen, all[0].Status)
	require.NotNil(t, all[0].OpenOrderID)
	assert.Equal(t, "order-0", *all[0].OpenOrderID)
	// Связь ордер↔позиция несёт сам запрос: ExecutionRequest.PositionID = id позиции; Executor
	// проставит его в finam_orders при CreateOrder (без пост-хок SetPositionID).
	posID := all[0].ID
	assert.Equal(t, posID, sim.requestPositionID(0), "открывающий запрос несёт PositionID позиции")

	// GetPosition отдаёт открытую позицию (AC-RACE.4).
	p := m.GetPosition(testSymbol)
	require.NotNil(t, p)
	assert.Equal(t, "BUY", p.Side)
	assert.Equal(t, store.PositionStatusOpen, p.Status)
}

// TestManager_RejectDuplicateOpen — повторный OPEN при уже открытой позиции отклоняется
// (AC-EDGE.1), второй ExecutionRequest не публикуется.
func TestManager_RejectDuplicateOpen(t *testing.T) {
	ctx := context.Background()
	bus, _, _, sim := newTestPM(t, true)

	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	assert.Equal(t, 1, sim.count(), "дубль OPEN отклонён, второй ордер не размещён")
}

// TestManager_RejectInFlight — пока открытие in-flight, второй сигнал отклоняется (AC-EDGE.2/3).
func TestManager_RejectInFlight(t *testing.T) {
	ctx := context.Background()
	bus := events.NewInMemoryBus(zap.NewNop())
	positions := newFakePositions()
	m := NewManager(bus, positions, newFakeLocalOrders(), newFakeOrders(), "robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	sim := newExecSim(bus, true)
	sim.reply = false // результат не публикуется — pending остаётся
	m.Start()

	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	assert.Equal(t, 1, sim.count(), "второй ордер in-flight не публикуется")
}

// TestManager_CloseHappyPath — закрытие: open есть → ClosePosition (AC-HAPPY.8, AC-EDGE.12),
// позиция уходит из открытых; закрывающий ордер связан с позицией (обратная связь, AC-HAPPY.5/8).
func TestManager_CloseHappyPath(t *testing.T) {
	ctx := context.Background()
	bus, m, positions, sim := newTestPM(t, true)

	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	require.NoError(t, bus.Publish(ctx, closeSignal(testSymbol, uuid.New())))
	assert.Equal(t, 2, sim.count())

	openAll := positions.all()
	require.Len(t, openAll, 1)
	posID := openAll[0].ID

	assert.Nil(t, m.GetPosition(testSymbol), "после закрытия открытой позиции нет")
	all := positions.all()
	require.Len(t, all, 1)
	assert.Equal(t, store.PositionStatusClosed, all[0].Status)
	require.NotNil(t, all[0].CloseOrderID)
	assert.Equal(t, "order-1", *all[0].CloseOrderID)

	// Оба запроса (открытие/закрытие) несут PositionID одной позиции — связь создаётся при
	// CreateOrder (AC-HAPPY.5/8, AC-EDGE.5), пост-хок связку PM не делает.
	assert.Equal(t, posID, sim.requestPositionID(0), "открывающий запрос несёт PositionID позиции")
	assert.Equal(t, posID, sim.requestPositionID(1), "закрывающий запрос несёт PositionID позиции")
}

// TestManager_CloseRejectNoPosition — закрытие без открытой позиции отклоняется (AC-EDGE.2).
func TestManager_CloseRejectNoPosition(t *testing.T) {
	ctx := context.Background()
	bus, _, _, sim := newTestPM(t, true)

	require.NoError(t, bus.Publish(ctx, closeSignal(testSymbol, uuid.New())))
	assert.Zero(t, sim.count(), "закрытие без позиции не отправляет ордер")
}

// TestManager_OpenFailureMarkFailed — failure при открытии: draft → failed, pending снят (AC-ERR.1).
func TestManager_OpenFailureMarkFailed(t *testing.T) {
	ctx := context.Background()
	bus, m, positions, sim := newTestPM(t, false)

	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	assert.Nil(t, m.GetPosition(testSymbol), "позиция не открыта")
	all := positions.all()
	require.Len(t, all, 1)
	assert.Equal(t, store.PositionStatusFailed, all[0].Status)

	// pending снят: повторный OPEN (успешный) проходит.
	sim.success = true
	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	assert.Equal(t, 2, sim.count())
}

// TestManager_CloseFailureKeepsOpen — failure при закрытии: позиция остаётся открытой (сохранение).
func TestManager_CloseFailureKeepsOpen(t *testing.T) {
	ctx := context.Background()
	bus, m, positions, sim := newTestPM(t, true)

	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	sim.success = false
	require.NoError(t, bus.Publish(ctx, closeSignal(testSymbol, uuid.New())))

	assert.NotNil(t, m.GetPosition(testSymbol), "позиция остаётся открытой")
	all := positions.all()
	require.Len(t, all, 1)
	assert.Equal(t, store.PositionStatusOpen, all[0].Status)
}

// TestManager_StartedGate — до Start() сигналы не обрабатываются (V-13, AC-HAPPY.10).
func TestManager_StartedGate(t *testing.T) {
	ctx := context.Background()
	bus := events.NewInMemoryBus(zap.NewNop())
	positions := newFakePositions()
	m := NewManager(bus, positions, newFakeLocalOrders(), newFakeOrders(), "robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	sim := newExecSim(bus, true)

	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	assert.Zero(t, sim.count(), "до Start() сигнал не уходит в исполнение")

	m.Start()
	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	assert.Equal(t, 1, sim.count(), "после Start() сигнал обработан")

	m.Stop()
	require.NoError(t, bus.Publish(ctx, closeSignal(testSymbol, uuid.New())))
	assert.Equal(t, 1, sim.count(), "после Stop() сигнал не обрабатывается")
}

// TestManager_RestoreLoadsOpenAndRollsBackDrafts — открытые подняты в память, «зависшие» draft
// откачены в failed(restart_aborted) (AC-HAPPY.1, AC-EDGE.6, правило 26a).
func TestManager_RestoreLoadsOpenAndRollsBackDrafts(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	// Открытая позиция уже в БД (как после рестарта).
	require.NoError(t, positions.CreatePosition(ctx, &store.FinamPosition{
		RobotID: "robot-1", Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpen, Exchange: "finam",
	}))
	// «Зависший» draft незавершённого запуска.
	require.NoError(t, positions.CreatePosition(ctx, &store.FinamPosition{
		RobotID: "robot-1", Symbol: testSymbol, Side: "SELL", Status: store.PositionStatusDraft, Exchange: "finam",
	}))

	m := NewManager(events.NewInMemoryBus(zap.NewNop()), positions,
		newFakeLocalOrders(), newFakeOrders(), "robot-1", "run-1", "finam", "acc-1", zap.NewNop())

	require.NoError(t, m.Restore(ctx, testSymbol))

	open := m.GetPosition(testSymbol)
	require.NotNil(t, open, "открытая позиция поднята в память")
	assert.Equal(t, "BUY", open.Side)

	drafts, err := positions.GetDraftPositionsByRobot(ctx, "robot-1")
	require.NoError(t, err)
	assert.Empty(t, drafts, "draft откачен — больше не числится draft")

	all := positions.all()
	var rolledBack bool
	for _, p := range all {
		if p.Status == store.PositionStatusFailed {
			rolledBack = true
		}
	}
	assert.True(t, rolledBack, "зависший draft переведён в failed (26a)")
}

// createDraft кладёт draft-позицию робота и возвращает её id (для тестов восстановления).
func createDraft(t *testing.T, positions *fakePositions, symbol string) string {
	t.Helper()
	p := &store.FinamPosition{
		RobotID: "robot-1", Symbol: symbol, Side: "BUY", Status: store.PositionStatusDraft, Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(context.Background(), p))
	return p.ID
}

// TestManager_Restore_BrokerFilledToOpen — draft с исполненной брокерской заявкой (FILLED)
// переводится в open и поднимается в память (26a-iii); opened_at берётся из TransactAt.
func TestManager_Restore_BrokerFilledToOpen(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	pid := createDraft(t, positions, testSymbol)

	opened := time.Now().UTC().Truncate(time.Second)
	fo := newFakeOrders()
	bo := brokerOrder("robot-1", pid, "ord-filled", orders.OrderStatus_ORDER_STATUS_FILLED)
	bo.TransactAt = opened
	fo.orders = []BrokerOrder{bo}

	m := newRestoreTestPM(t, positions, fo)
	require.NoError(t, m.Restore(ctx, testSymbol))

	p := positions.get(pid)
	require.NotNil(t, p)
	assert.Equal(t, store.PositionStatusOpen, p.Status)
	require.NotNil(t, p.OpenOrderID)
	assert.Equal(t, "ord-filled", *p.OpenOrderID)
	assert.Equal(t, opened, p.OpenedAt, "opened_at из брокерской метки заявки")

	pos := m.GetPosition(testSymbol)
	require.NotNil(t, pos, "восстановленная открытая позиция в памяти")
	assert.Equal(t, store.PositionStatusOpen, pos.Status)
}

// TestManager_Restore_BrokerActiveToPending — draft с активной неисполненной заявкой (NEW)
// переводится в pending (26a-iv); GetPosition возвращает не-nil (26g), новое открытие блокируется.
func TestManager_Restore_BrokerActiveToPending(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	pid := createDraft(t, positions, testSymbol)

	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-1", pid, "ord-new", orders.OrderStatus_ORDER_STATUS_NEW)}

	bus, m, sim := newRestoreTestPMFull(t, positions, fo)
	require.NoError(t, m.Restore(ctx, testSymbol))

	p := positions.get(pid)
	require.NotNil(t, p)
	assert.Equal(t, store.PositionStatusPending, p.Status)
	require.NotNil(t, p.OpenOrderID)

	// GetPosition отдаёт pending-позицию не-nil (26g) — стратегия не откроет новую.
	pp := m.GetPosition(testSymbol)
	require.NotNil(t, pp)
	assert.Equal(t, store.PositionStatusPending, pp.Status)

	// Новый IntentOpen по восстановленному символу блокируется (open_pending) — второй ордер не уходит.
	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	assert.Zero(t, sim.count(), "открытие блокировано pending-позицией (26g)")
}

// TestManager_Restore_TerminalRollsBack — draft с терминальной неисполненной заявкой (CANCELED)
// откатывается в failed (26a-v).
func TestManager_Restore_TerminalRollsBack(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	pid := createDraft(t, positions, testSymbol)

	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-1", pid, "ord-canceled", orders.OrderStatus_ORDER_STATUS_CANCELED)}

	m := newRestoreTestPM(t, positions, fo)
	require.NoError(t, m.Restore(ctx, testSymbol))

	p := positions.get(pid)
	require.NotNil(t, p)
	assert.Equal(t, store.PositionStatusFailed, p.Status, "терминальная неисполненная заявка — откат")
	assert.Nil(t, m.GetPosition(testSymbol))
}

// TestManager_Restore_NoBrokerOrderRollsBack — draft без подтверждающей заявки откатывается
// в failed (26a-vi).
func TestManager_Restore_NoBrokerOrderRollsBack(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	pid := createDraft(t, positions, testSymbol)

	m := newRestoreTestPM(t, positions, newFakeOrders()) // брокерских заявок нет
	require.NoError(t, m.Restore(ctx, testSymbol))

	p := positions.get(pid)
	require.NotNil(t, p)
	assert.Equal(t, store.PositionStatusFailed, p.Status, "нет подтверждающей заявки — откат (26a-vi)")
}

// TestManager_Restore_GetOrdersErrorCritical — сбой GetOrders на старте — критическая ошибка:
// возвращается err и робот останавливается (AC-EDGE.19/AC-ERR.3).
func TestManager_Restore_GetOrdersErrorCritical(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	createDraft(t, positions, testSymbol)

	fo := newFakeOrders()
	fo.failGet = errors.New("broker down")

	m := newRestoreTestPM(t, positions, fo)
	calls := 0
	m.SetFatalHandler(func(error) { calls++ })

	err := m.Restore(ctx, testSymbol)
	require.Error(t, err)
	assert.Equal(t, 1, calls, "сбой GetOrders — критическая остановка (AC-ERR.3)")
}

// TestManager_Restore_CommentMismatchRollsBack — заявка с чужим robotID/positionID не считается
// подтверждением (26a-ii): draft откатывается.
func TestManager_Restore_CommentMismatchRollsBack(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	createDraft(t, positions, testSymbol)

	fo := newFakeOrders()
	fo.orders = []BrokerOrder{{ID: "o1", Comment: "other-robot:other-pos:BUY", Status: orders.OrderStatus_ORDER_STATUS_FILLED}}

	m := newRestoreTestPM(t, positions, fo)
	require.NoError(t, m.Restore(ctx, testSymbol))

	assert.Nil(t, m.GetPosition(testSymbol), "заявка чужого робота не поднимает open")
	drafts, err := positions.GetDraftPositionsByRobot(ctx, "robot-1")
	require.NoError(t, err)
	assert.Empty(t, drafts, "draft откатывается, т.к. по нему нет подтверждающей заявки (26a-ii/vi)")
}

// TestManager_Restore_LocalOrderToOpen — корнер-кейс 26a-viii: заявка размещена и сохранена в
// finam_orders (position_id = draft.ID), но MarkOpen не успел обновить статус/open_order_id.
// По ЛОКАЛЬНОЙ заявке совпадающего направления позиция восстанавливается в open БЕЗ обращения к
// брокеру: open_order_id берётся из локальной заявки.
func TestManager_Restore_LocalOrderToOpen(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	pid := createDraft(t, positions, testSymbol) // draft Side = BUY

	lo := newFakeLocalOrders()
	lo.addOrder(pid, "loc-order-1", "BUY") // направление совпадает с draft

	m := NewManager(events.NewInMemoryBus(zap.NewNop()), positions, lo, newFakeOrders(),
		"robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	require.NoError(t, m.Restore(ctx, testSymbol))

	p := positions.get(pid)
	require.NotNil(t, p)
	assert.Equal(t, store.PositionStatusOpen, p.Status, "draft поднят в open по локальной заявке")
	require.NotNil(t, p.OpenOrderID)
	assert.Equal(t, "loc-order-1", *p.OpenOrderID)

	pos := m.GetPosition(testSymbol)
	require.NotNil(t, pos, "восстановленная позиция в памяти")
	assert.Equal(t, store.PositionStatusOpen, pos.Status)
}

// TestManager_Restore_LocalOrderWrongDirection — локальная заявка с НЕсовпадающим направлением
// (например, закрывающая/чужая) не поднимает draft в open: восстановление переходит к брокерской
// сверке, а при отсутствии подтверждения откатывается в failed (26a-viii → 26a-vi).
func TestManager_Restore_LocalOrderWrongDirection(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	pid := createDraft(t, positions, testSymbol) // draft Side = BUY

	lo := newFakeLocalOrders()
	lo.addOrder(pid, "loc-close", "SELL") // направление НЕ совпадает с открывающим

	m := NewManager(events.NewInMemoryBus(zap.NewNop()), positions, lo, newFakeOrders(),
		"robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	require.NoError(t, m.Restore(ctx, testSymbol))

	p := positions.get(pid)
	require.NotNil(t, p)
	assert.Equal(t, store.PositionStatusFailed, p.Status,
		"заявка не в ту сторону не считается подтверждением открытия — draft откатан")
	assert.Nil(t, m.GetPosition(testSymbol))
}

// newRestoreTestPM строит менеджер над общим fakePositions (с draft-ом) и заданным fakeOrders.
func newRestoreTestPM(t *testing.T, positions *fakePositions, fo *fakeOrders) *Manager {
	t.Helper()
	m := NewManager(events.NewInMemoryBus(zap.NewNop()), positions, newFakeLocalOrders(), fo,
		"robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	return m
}

// newRestoreTestPMFull — как newRestoreTestPM, но возвращает шину и execSim (для теста гейта).
func newRestoreTestPMFull(t *testing.T, positions *fakePositions, fo *fakeOrders) (*events.InMemoryBus, *Manager, *execSim) {
	t.Helper()
	bus := events.NewInMemoryBus(zap.NewNop())
	m := NewManager(bus, positions, newFakeLocalOrders(), fo, "robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	sim := newExecSim(bus, true)
	m.Start()
	return bus, m, sim
}

// TestManager_EscalationCriticalOnce — критическая ошибка MarkOpen останавливает робота ровно
// один раз (fatalOnce, AC-ERR.3).
func TestManager_EscalationCriticalOnce(t *testing.T) {
	ctx := context.Background()
	bus := events.NewInMemoryBus(zap.NewNop())
	positions := newFakePositions()
	positions.failMarkOpen = errors.New("db down")
	m := NewManager(bus, positions, newFakeLocalOrders(), newFakeOrders(), "robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	_ = newExecSim(bus, true)

	calls := 0
	var mu sync.Mutex
	m.SetFatalHandler(func(err error) {
		mu.Lock()
		calls++
		mu.Unlock()
	})
	m.Start()

	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, 1, calls, "fatalOnce: ровно одна остановка при критической ошибке")
	assert.Nil(t, m.GetPosition(testSymbol))
}

// TestManager_EscalationThreshold — пороговая (некритичная) эскалация останавливает робота один
// раз (AC-ERR.4). С перемещением связывания order↔позиция в Executor (phase-4) у PM в прод-флоу
// нет не-критичных операций персиста, но механика порогового пути проверяется напрямую
// (сохраняется как контракт 21–23, эскалация некритичных — порог N, затем fatalOnce).
func TestManager_EscalationThreshold(t *testing.T) {
	positions := newFakePositions()
	m := NewManager(events.NewInMemoryBus(zap.NewNop()), positions, newFakeLocalOrders(), newFakeOrders(), "robot-1", "run-1", "finam", "acc-1", zap.NewNop())

	calls := 0
	var mu sync.Mutex
	m.SetFatalHandler(func(error) {
		mu.Lock()
		calls++
		mu.Unlock()
	})

	for i := 0; i < defaultFatalThreshold; i++ {
		m.escalate(false, errors.New("non-critical persistence error"))
	}
	mu.Lock()
	defer mu.Unlock()
	// Порог defaultFatalThreshold = 3 достигнут → ровно одна остановка (fatalOnce).
	assert.Equal(t, 1, calls, "по исчерпании порога — одна остановка (AC-ERR.4)")
}

// TestManager_ConcurrentTradePath_NoRace проверяет отсутствие data race и самодедлока на
// синхронной шине при конкурентной доставке StrategySignal (AC-RACE.3/7, V-20/V-21).
// Множество горутин шлют OPEN конкурентно на один символ: только первый проходит in-flight-гейт,
// остальные отклоняются (duplicate_open/in_flight) — ровно одна открытая позиция. Прогон под -race.
func TestManager_ConcurrentTradePath_NoRace(t *testing.T) {
	ctx := context.Background()
	bus, m, positions, sim := newTestPM(t, true)

	const goroutines = 8
	const perGoroutine = 50

	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perGoroutine; i++ {
				_ = bus.Publish(ctx, openSignal(testSymbol, uuid.New()))
			}
		}()
	}
	wg.Wait()

	// In-flight гейт пропускает ровно одно открытие на символ.
	assert.Equal(t, 1, sim.count(), "ровно один ордер размещён при конкурентных OPEN (AC-RACE.1/7)")
	open, err := positions.GetOpenPositionsByRobot(ctx, "robot-1")
	require.NoError(t, err)
	assert.Len(t, open, 1, "ровно одна открытая позиция после конкурентных сигналов")

	// После открытия — GETPosition в конкурентных горутинах (AC-RACE.4).
	var wg2 sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			for i := 0; i < 100; i++ {
				p := m.GetPosition(testSymbol)
				if p != nil {
					assert.Equal(t, store.PositionStatusOpen, p.Status)
				}
			}
		}()
	}
	wg2.Wait()
}

// TestManager_UnknownRequestResultIgnored — ExecutionResult с неизвестным RequestID игнорируется,
// гейт/позиция не ломаются (AC-RACE.2).
func TestManager_UnknownRequestResultIgnored(t *testing.T) {
	ctx := context.Background()
	bus, m, _, _ := newTestPM(t, true)

	require.NoError(t, bus.Publish(ctx, &events.ExecutionResult{
		RequestID: uuid.New(),
		OrderID:   "ghost",
		Success:   true,
	}))
	assert.Nil(t, m.GetPosition(testSymbol), "неизвестный результат не создаёт позицию")
}

// TestManager_UnknownIntentRejected — неизвестный Intent отклоняется без публикации (треб. 10).
func TestManager_UnknownIntentRejected(t *testing.T) {
	ctx := context.Background()
	bus, _, _, sim := newTestPM(t, true)

	require.NoError(t, bus.Publish(ctx, &events.StrategySignal{
		Intent:    events.Intent(999),
		Symbol:    testSymbol,
		RequestID: uuid.New(),
	}))
	assert.Zero(t, sim.count(), "неизвестный Intent не уходит в исполнение")
}

// TestManager_NonSignalOnTopicNoop — не-стратегическое событие на топике signal — no-op.
func TestManager_NonSignalOnTopicNoop(t *testing.T) {
	ctx := context.Background()
	bus, _, _, sim := newTestPM(t, true)

	// Publish PositionEvent на топик execution.result и strategy.signal — тип не совпадает → no-op.
	require.NoError(t, bus.Publish(ctx, &events.PositionEvent{PositionID: "x", Symbol: testSymbol, Status: "open"}))
	require.NoError(t, bus.Publish(ctx, &events.PositionEvent{Symbol: testSymbol}))
	assert.Zero(t, sim.count())
}

// TestManager_RestoreError — ошибка чтения открытых позиций при Restore эскалируется (AC-ERR.3).
func TestManager_RestoreError(t *testing.T) {
	ctx := context.Background()
	positions := newFakePositions()
	positions.failGetOpen = errors.New("read db down")
	m := NewManager(events.NewInMemoryBus(zap.NewNop()), positions,
		newFakeLocalOrders(), newFakeOrders(), "robot-1", "run-1", "finam", "acc-1", zap.NewNop())

	calls := 0
	m.SetFatalHandler(func(error) { calls++ })
	err := m.Restore(ctx, testSymbol)
	require.Error(t, err)
	assert.Equal(t, 1, calls, "ошибка восстановления — критическая остановка")
}

// TestManager_SetMetricsRecorder — установка счётчика (nil — no-op, не паника).
func TestManager_SetMetricsRecorder(t *testing.T) {
	m := NewManager(events.NewInMemoryBus(zap.NewNop()), newFakePositions(), newFakeLocalOrders(), newFakeOrders(),
		"robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	m.SetMetricsRecorder(nil)
	m.SetMetricsRecorder(nopMetrics{})
	m.SetMetricsRecorder(nopMetrics{})

	// Прогон сигнала, чтобы счётчик вызывался без паники.
	ctx := context.Background()
	bus := events.NewInMemoryBus(zap.NewNop())
	positions := newFakePositions()
	m2 := NewManager(bus, positions, newFakeLocalOrders(), newFakeOrders(), "robot-1", "run-1", "finam", "acc-1", zap.NewNop())
	_ = newExecSim(bus, true)
	m2.Start()
	require.NoError(t, bus.Publish(ctx, openSignal(testSymbol, uuid.New())))
}
