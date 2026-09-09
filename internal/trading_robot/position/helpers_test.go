// helpers_test.go — общие фейки и хелперы юнит-тестов пакета position (T-23).
//
// Вынесены из удалённого manager_test.go: используются сразу несколькими тестами —
// book_test.go и facade_test.go. Здесь живут in-memory дублёры персистентности
// (fakePositions/fakeLocalOrders/fakeOrders), конструкторы тестовых сигналов
// (openSignal/closeSignal) и вспомогательные сценарии.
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
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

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
	failMarkClose   error
	failRevertClose error // сбой RevertClosing (AC-ERR.4, closing→open при отказе близ)
	failClose       error
	failGetOpen     error
	failGetDrafts   error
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

func (f *fakePositions) MarkClosing(_ context.Context, id, closeOrderID string, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failMarkClose != nil {
		return f.failMarkClose
	}
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	if p.Status != store.PositionStatusOpen {
		return store.ErrPositionInvalidTransition
	}
	p.Status = store.PositionStatusClosing
	if closeOrderID != "" {
		oid := closeOrderID
		p.CloseOrderID = &oid
	}
	return nil
}

func (f *fakePositions) RevertClosing(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failRevertClose != nil {
		return f.failRevertClose
	}
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	if p.Status != store.PositionStatusClosing {
		return store.ErrPositionInvalidTransition
	}
	p.Status = store.PositionStatusOpen
	p.CloseOrderID = nil
	return nil
}

func (f *fakePositions) SetCloseOrderID(_ context.Context, id, closeOrderID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	if p.Status != store.PositionStatusClosing {
		return nil // как WHERE status=closing: чужие/не-closing не трогаем
	}
	if p.CloseOrderID != nil && *p.CloseOrderID == closeOrderID {
		return nil // идемпотентно по уже-проставленному id
	}
	oid := closeOrderID
	p.CloseOrderID = &oid
	return nil
}

func (f *fakePositions) GetClosingOrOpenPositionsByRobot(_ context.Context, robotID string) ([]*store.FinamPosition, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*store.FinamPosition
	for _, p := range f.pos {
		if p.RobotID == robotID && (p.Status == store.PositionStatusOpen || p.Status == store.PositionStatusClosing) {
			c := *p
			out = append(out, &c)
		}
	}
	return out, nil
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

// GetPositionByID — чтение позиции по id (интерфейс positionStore, треб. 4). Возвращает копию
// из канона фейка; неизвестный id → (nil, nil) — соответствует поведению store.PositionStore.
func (f *fakePositions) GetPositionByID(_ context.Context, id string) (*store.FinamPosition, error) {
	return f.get(id), nil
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

// brokerOrder строит BrokerOrder с меткой robotID:positionID:side (12g) и заданным статусом (сторона BUY).
func brokerOrder(robotID, positionID, orderID string, status orders.OrderStatus) BrokerOrder {
	return BrokerOrder{
		ID:      orderID,
		Comment: fmt.Sprintf("%s:%s:BUY", robotID, positionID),
		Status:  status,
	}
}

// brokerOrderSide то же, что brokerOrder, но с явной стороной и временной меткой (t-27 сверка
// направления/выбор «последней» заявки).
func brokerOrderSide(robotID, positionID, orderID string, status orders.OrderStatus, side string, transactAt time.Time) BrokerOrder {
	return BrokerOrder{
		ID:         orderID,
		Comment:    fmt.Sprintf("%s:%s:%s", robotID, positionID, side),
		Status:     status,
		TransactAt: transactAt,
	}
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

// createDraft кладёт draft-позицию робота и возвращает её id (для тестов восстановления).
func createDraft(t *testing.T, positions *fakePositions, symbol string) string {
	t.Helper()
	p := &store.FinamPosition{
		RobotID: "robot-1", Symbol: symbol, Side: "BUY", Status: store.PositionStatusDraft, Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(context.Background(), p))
	return p.ID
}
