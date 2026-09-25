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
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
)

const testSymbol = "CRU6@RTSX"

// testRisk возвращает дефолтный риск-слой (сайз 1) для тестов книги (T-32, Раздел 1).
func testRisk() *risk_management.FixedAllocationRisk {
	return risk_management.NewFixedAllocationRisk()
}

// failingRisk — риск-фейк, всегда возвращающий ошибку (AC-ERR-RISK.1: сбой ComputePositionSize →
// детерминированный отказ открытия, не критическая эскалация).
type failingRisk struct{}

func (failingRisk) ComputePositionSize(_ context.Context, _ *risk_management.SizeRequest) (decimal.Decimal, error) {
	return decimal.Zero, errors.New("risk compute failed")
}

// zeroRisk — риск-фейк, возвращающий 0 (AC-EDGE-RISK.1: size==0 → детерминированный отказ открытия).
type zeroRisk struct{}

func (zeroRisk) ComputePositionSize(_ context.Context, _ *risk_management.SizeRequest) (decimal.Decimal, error) {
	return decimal.Zero, nil
}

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
	failRevertClose error // сбой RevertClosing (AC-ERR.4, closing→open при отказе закрывающей заявки)
	failClose       error
	failGetOpen     error
	failGetDrafts   error
	failGetByID     error // сбой GetPositionByID (критическое чтение позиции в applyOpenResult, AC-ERR)

	countMarkOpen int // счётчик вызовов MarkOpen (single-author: воркер их НЕ делает, AC-ERR-OPEN.2)
	countClose    int // счётчик вызовов ClosePosition (single-author: воркер их НЕ делает, AC-ERR-OPEN.2)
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
	f.countMarkOpen++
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

func (f *fakePositions) MarkOpening(_ context.Context, id, openOrderID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failMarkPend != nil {
		return f.failMarkPend
	}
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	p.Status = store.PositionStatusOpening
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

func (f *fakePositions) ClosePosition(_ context.Context, id, closeOrderID string, closedAt time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.countClose++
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

// SetSignalExitPrice пишет signal_exit_price в фейк (t-34 task-1.3/3.2), как store.PositionStore.
func (f *fakePositions) SetSignalExitPrice(_ context.Context, id string, price float64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	pr := price
	p.SignalExitPrice = &pr
	return nil
}

// UpdatePositionMetrics пишет агрегаты позиции в фейк (t-34 task-4.3) — как store.PositionStore.
func (f *fakePositions) UpdatePositionMetrics(_ context.Context, id string, m store.PositionMetrics) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.pos[id]
	if !ok {
		return store.ErrPositionNotFound
	}
	p.EntryFillPrice = m.EntryFillPrice
	p.ExitFillPrice = m.ExitFillPrice
	p.Profit = m.Profit
	p.SlippageEntry = m.SlippageEntry
	p.SlippageExit = m.SlippageExit
	return nil
}

// fakeTrades — in-memory TradeStore-дублёр (t-34 task-4.1): трейд-лента юнит-тестов без БД.
type fakeTrades struct {
	mu     sync.Mutex
	trades []*store.FinamTrade
	fail   error // сбой Insert (AC-ERR.1: критическая эскалация персиста трейда)
}

func newFakeTrades() *fakeTrades { return &fakeTrades{} }

func (f *fakeTrades) Insert(_ context.Context, t *store.FinamTrade) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return false, f.fail
	}
	for _, e := range f.trades {
		if e.TradeID == t.TradeID {
			return false, nil // идемпотентность по trade_id (ON CONFLICT DO NOTHING)
		}
	}
	c := *t
	f.trades = append(f.trades, &c)
	return true, nil
}

func (f *fakeTrades) FindByPositionID(_ context.Context, positionID string) ([]*store.FinamTrade, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*store.FinamTrade
	for _, t := range f.trades {
		if t.PositionID == positionID {
			c := *t
			out = append(out, &c)
		}
	}
	return out, nil
}

// byID возвращает трейд по trade_id (для ассертов).
func (f *fakeTrades) byID(tradeID string) *store.FinamTrade {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, t := range f.trades {
		if t.TradeID == tradeID {
			c := *t
			return &c
		}
	}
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

func (f *fakePositions) GetHeldPositionsByRobot(_ context.Context, robotID string) ([]*store.FinamPosition, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []*store.FinamPosition
	for _, p := range f.pos {
		if p.RobotID == robotID && (p.Status == store.PositionStatusOpen ||
			p.Status == store.PositionStatusClosing || p.Status == store.PositionStatusOpening) {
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
// failGetByID эмулирует критический сбой чтения (AC-ERR-OPEN.4: applyOpenResult после успеха).
func (f *fakePositions) GetPositionByID(ctx context.Context, id string) (*store.FinamPosition, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failGetByID != nil {
		return nil, f.failGetByID
	}
	if p, ok := f.pos[id]; ok {
		c := *p
		return &c, nil
	}
	return nil, nil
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
// failGet эмулирует сбой GetOrders на старте (AC-EDGE.19/AC-ERR.3); failSeq — последовательные
// ошибки для тестов retry (t-30): исчерпавшись (вплоть до успеха) — возвращает orders.
type fakeOrders struct {
	mu      sync.Mutex
	orders  []BrokerOrder
	failGet error   // статический сбой (всегда)
	failSeq []error // последовательные сбои; последний nil ⇒ успех после N транзиентных
	calls   int     // число вызовов GetOrders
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
	for i, o := range orig {
		c := *o
		out[i] = &c
	}
	return out, nil
}

// GetOrderByID возвращает локальную заявку по ОДНОМУ из двух id события (OrderId/ExecId; nil при
// отсутствии) — фолбэк атрибуции события при пустом comment (ApplyOrderState, t-42 баг №2).
// Ищет по всем позициям, как UpdateOrderFilledQuantity.
func (f *fakeLocalOrders) GetOrderByID(_ context.Context, orderID, execID string) (*store.FinamOrder, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return nil, f.fail
	}
	for _, orders := range f.orders {
		for _, o := range orders {
			if (orderID != "" && (o.OrderID == orderID || o.ExecID == orderID)) ||
				(execID != "" && (o.OrderID == execID || o.ExecID == execID)) {
				c := *o
				return &c, nil
			}
		}
	}
	return nil, nil
}

// UpdateOrderFilledQuantity — монотонный write-through объёма заявки в фейке (t-32, треб. 15, t-42
// баг №2): матч по одному из двух id (order_id/exec_id), пишет filled только при росте (идемпотентно);
// неизвестный id — no-op (как store.OrderStore). Сравнение — десятичное (t-34 §10).
func (f *fakeLocalOrders) UpdateOrderFilledQuantity(_ context.Context, orderID, execID string, filled decimal.Decimal) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, orders := range f.orders {
		for _, o := range orders {
			if (orderID != "" && (o.OrderID == orderID || o.ExecID == orderID)) ||
				(execID != "" && (o.OrderID == execID || o.ExecID == execID)) {
				if filled.GreaterThan(o.FilledQuantity) {
					o.FilledQuantity = filled
				}
				return nil
			}
		}
	}
	return nil
}

// addOrder кладёт локальную заявку позиции (side — направление заявки; filled — исполненный объём,
// используется тестами размера закрытия AC-EDGE-CLOSE.1).
func (f *fakeLocalOrders) addOrder(positionID, orderID, side string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	oid := orderID
	f.orders[positionID] = append(f.orders[positionID], &store.FinamOrder{
		OrderID: orderID, PositionID: positionID, Side: side, Status: &oid,
	})
}

// addOrderFilled — то же, но с явным исполненным объёмом (filled) для тестов закрытия.
func (f *fakeLocalOrders) addOrderFilled(positionID, orderID, side string, filled int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	oid := orderID
	f.orders[positionID] = append(f.orders[positionID], &store.FinamOrder{
		OrderID: orderID, PositionID: positionID, Side: side, Status: &oid, FilledQuantity: decimal.NewFromInt(filled),
	})
}

// addAttrOrder кладёт локальную заявку с полной атрибуцией (RobotID/PositionID/Side + исполненный объём) —
// как executor пишет при создании заявки (атрибуция трейда по order_id, task-4.1/AC-HAPPY.3).
func (f *fakeLocalOrders) addAttrOrder(positionID, orderID, side, robotID string, filled int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	oid := orderID
	f.orders[positionID] = append(f.orders[positionID], &store.FinamOrder{
		OrderID: orderID, ExecID: orderID + "-x", PositionID: positionID, Side: side,
		Status: &oid, RobotID: ptrStr(robotID), FilledQuantity: decimal.NewFromInt(filled),
	})
}

func (f *fakeOrders) GetOrders(_ context.Context, _ string) ([]BrokerOrder, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.failGet != nil {
		return nil, f.failGet
	}
	if len(f.failSeq) > 0 {
		err := f.failSeq[0]
		f.failSeq = f.failSeq[1:]
		if err != nil {
			return nil, err
		}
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
		RequestID: requestID,
	}
}

func closeSignal(symbol string, requestID uuid.UUID) *events.StrategySignal {
	return &events.StrategySignal{
		Intent:    events.IntentClose,
		Symbol:    symbol,
		Side:      v1.Side_SIDE_SELL,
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
