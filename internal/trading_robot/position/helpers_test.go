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
	"net/http/httptest"
	"strings"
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
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// newT65IsolatedMetrics builds the existing metrics contract on a private registry.
// It keeps descriptor assertions independent from process-global Prometheus state.
func newT65IsolatedMetrics(t *testing.T) (string, *monitoring.TradingRecorder) {
	t.Helper()
	metrics := monitoring.NewMetrics(nil, nil, "account-safe")
	recorder := metrics.NewTradingRecorder("account-safe")
	recorder.SignalRejected("robot-safe", "T65@TEST", "already_closed")
	response := httptest.NewRecorder()
	metrics.Handler().ServeHTTP(response, httptest.NewRequest("GET", "/metrics", nil))
	require.Equal(t, 200, response.Code)
	return response.Body.String(), recorder
}

func assertT65MetricLabelsAreBounded(t *testing.T, exposition string) {
	t.Helper()
	line := "trading_signal_rejected_total{account=\"account-safe\",reason=\"already_closed\",robot=\"robot-safe\",symbol=\"T65@TEST\"} 1"
	require.Contains(t, exposition, line)
	for _, forbidden := range []string{"request-id-secret", "position-id-secret", "order-id-secret", "exec-id-secret", "identity-id-secret"} {
		require.NotContains(t, exposition, forbidden)
	}
	require.NotContains(t, exposition, "trading_fast_fill")
	for _, descriptor := range strings.Fields(exposition) {
		require.NotContains(t, descriptor, "IdentityID=")
	}
}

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

	failCreate      error
	failMarkOpen    error
	failMarkFail    error
	failMarkPend    error
	failMarkClose   error
	failRevertClose error // сбой RevertClosing (AC-ERR.4, closing→open при отказе закрывающей заявки)
	failClose       error
	failGetOpen     error
	failGetDrafts   error
	failGetByID     error // сбой GetPositionByID (критическое чтение позиции в applyOpenResult, AC-ERR)
	failCommitted   error
	getByIDHook     func(string)

	countMarkOpen    int // счётчик вызовов MarkOpen (single-author: воркер их НЕ делает, AC-ERR-OPEN.2)
	countClose       int // счётчик вызовов ClosePosition (single-author: воркер их НЕ делает, AC-ERR-OPEN.2)
	committedCalls   int
	committedEffects int // committed mutations; useful as an in-memory audit proxy in ordering tests
	committedBarrier <-chan struct{}
	committedEntered chan<- store.PositionTransitionCommand
}

func newFakePositions() *fakePositions {
	return &fakePositions{pos: map[string]*store.FinamPosition{}}
}

func cloneFakeValue[T any](value *T) *T {
	if value == nil {
		return nil
	}
	v := *value
	return &v
}

func (f *fakePositions) ApplyPositionCommitted(ctx context.Context, command store.PositionTransitionCommand) (store.PositionTransitionResult, error) {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return store.PositionTransitionResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return store.PositionTransitionResult{}, err
	}
	f.mu.Lock()
	f.committedCalls++
	barrier, fail := f.committedBarrier, f.failCommitted
	entered := f.committedEntered
	if fail == nil {
		switch command.Operation {
		case store.PositionTransitionMarkOpening:
			fail = f.failMarkPend
		case store.PositionTransitionMarkOpen:
			f.countMarkOpen++
			fail = f.failMarkOpen
		case store.PositionTransitionMarkFailed:
			fail = f.failMarkFail
		case store.PositionTransitionMarkClosing:
			fail = f.failMarkClose
		case store.PositionTransitionRevertClosing:
			fail = f.failRevertClose
		case store.PositionTransitionClose:
			f.countClose++
			fail = f.failClose
		}
	}
	f.mu.Unlock()
	if entered != nil {
		select {
		case entered <- command:
		case <-ctx.Done():
			return store.PositionTransitionResult{}, ctx.Err()
		}
	}
	if barrier != nil {
		select {
		case <-ctx.Done():
			return store.PositionTransitionResult{}, ctx.Err()
		case <-barrier:
		}
	}
	if fail != nil {
		return store.PositionTransitionResult{}, fail
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	p := f.pos[command.PositionID]
	if p == nil {
		return store.PositionTransitionResult{}, store.ErrPositionNotFound
	}
	if command.RobotID != "" && p.RobotID != command.RobotID {
		return store.PositionTransitionResult{}, &types.OwnerMismatchError{Entity: "fake position robot"}
	}
	for _, ref := range []*types.OrderRef{command.OrderRef, command.ExpectedOrderRef} {
		if ref == nil {
			continue
		}
		if err := ref.Validate(); err != nil {
			return store.PositionTransitionResult{}, err
		}
		if p.AccountID != "" && ref.AccountID != p.AccountID {
			return store.PositionTransitionResult{}, &types.OwnerMismatchError{Entity: "fake position evidence account"}
		}
	}
	changed := true
	checkEvidence := func(identity *uuid.UUID, orderID *string, ref *types.OrderRef) bool {
		if ref == nil {
			return identity == nil && orderID == nil
		}
		if identity == nil || *identity != ref.IdentityID {
			return false
		}
		if ref.OrderID == "" {
			return orderID == nil
		}
		return orderID != nil && *orderID == ref.OrderID
	}
	setEvidence := func(identity **uuid.UUID, orderID **string, ref *types.OrderRef) {
		if ref == nil {
			*identity, *orderID = nil, nil
			return
		}
		i, oid := ref.IdentityID, ref.OrderID
		*identity, *orderID = &i, nil
		if oid != "" {
			*orderID = &oid
		}
	}
	switch command.Operation {
	case store.PositionTransitionMarkOpening:
		if p.Status != store.PositionStatusDraft {
			if p.Status == store.PositionStatusOpening {
				changed = false
				if !checkEvidence(p.OpenOrderIdentityID, p.OpenOrderID, command.OrderRef) {
					return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
				}
			} else {
				return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
			}
		}
		p.Status = store.PositionStatusOpening
		setEvidence(&p.OpenOrderIdentityID, &p.OpenOrderID, command.OrderRef)
	case store.PositionTransitionAcceptOpen:
		if p.Status != store.PositionStatusOpening && p.Status != store.PositionStatusOpen {
			return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
		}
		if checkEvidence(p.OpenOrderIdentityID, p.OpenOrderID, command.OrderRef) {
			changed = false
		} else if p.Status == store.PositionStatusOpening && p.OpenOrderID == nil && p.OpenOrderIdentityID == nil {
			setEvidence(&p.OpenOrderIdentityID, &p.OpenOrderID, command.OrderRef)
		} else {
			return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
		}
	case store.PositionTransitionMarkOpen:
		if p.Status != store.PositionStatusDraft && p.Status != store.PositionStatusOpening {
			if p.Status == store.PositionStatusOpen {
				changed = false
			} else {
				return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
			}
		}
		if p.Status == store.PositionStatusOpen && !checkEvidence(p.OpenOrderIdentityID, p.OpenOrderID, command.OrderRef) {
			return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
		}
		p.Status, p.OpenedAt = store.PositionStatusOpen, command.At
		setEvidence(&p.OpenOrderIdentityID, &p.OpenOrderID, command.OrderRef)
	case store.PositionTransitionMarkFailed:
		if p.Status != store.PositionStatusDraft && p.Status != store.PositionStatusOpening && p.Status != store.PositionStatusOpen {
			if p.Status == store.PositionStatusFailed {
				changed = false
			} else {
				return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
			}
		}
		if command.OrderRef != nil {
			if p.Status == store.PositionStatusFailed && !checkEvidence(p.OpenOrderIdentityID, p.OpenOrderID, command.OrderRef) {
				return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
			}
			setEvidence(&p.OpenOrderIdentityID, &p.OpenOrderID, command.OrderRef)
		}
		p.Status = store.PositionStatusFailed
	case store.PositionTransitionBindOpen, store.PositionTransitionBindClose:
		closeRef := command.Operation == store.PositionTransitionBindClose
		identity, orderID := p.OpenOrderIdentityID, p.OpenOrderID
		if closeRef {
			identity, orderID = p.CloseOrderIdentityID, p.CloseOrderID
		}
		if checkEvidence(identity, orderID, command.OrderRef) {
			changed = false
		} else if identity != nil || orderID != nil {
			return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
		} else if closeRef && p.Status != store.PositionStatusOpen && p.Status != store.PositionStatusClosing {
			return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
		} else if !closeRef && p.Status != store.PositionStatusOpening && p.Status != store.PositionStatusOpen && p.Status != store.PositionStatusClosing {
			return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
		} else {
			setEvidence(&identity, &orderID, command.OrderRef)
			if closeRef {
				p.CloseOrderIdentityID, p.CloseOrderID = identity, orderID
			} else {
				p.OpenOrderIdentityID, p.OpenOrderID = identity, orderID
			}
		}
	case store.PositionTransitionMarkClosing:
		if p.Status != store.PositionStatusOpen {
			if p.Status == store.PositionStatusClosing {
				changed = false
			} else {
				return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
			}
		}
		if p.Status == store.PositionStatusClosing && !checkEvidence(p.CloseOrderIdentityID, p.CloseOrderID, command.OrderRef) {
			return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
		}
		p.Status = store.PositionStatusClosing
		setEvidence(&p.CloseOrderIdentityID, &p.CloseOrderID, command.OrderRef)
	case store.PositionTransitionClose:
		if p.Status != store.PositionStatusDraft && p.Status != store.PositionStatusOpen && p.Status != store.PositionStatusClosing {
			if p.Status == store.PositionStatusClosed {
				changed = false
			} else {
				return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
			}
		}
		if p.Status == store.PositionStatusClosed && !checkEvidence(p.CloseOrderIdentityID, p.CloseOrderID, command.OrderRef) {
			return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
		}
		p.Status = store.PositionStatusClosed
		p.ClosedAt = &command.At
		setEvidence(&p.CloseOrderIdentityID, &p.CloseOrderID, command.OrderRef)
	case store.PositionTransitionRevertClosing:
		if p.Status != store.PositionStatusClosing {
			if p.Status == store.PositionStatusOpen {
				changed = false
			} else {
				return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
			}
		}
		if command.ExpectedOrderRef != nil && !checkEvidence(p.CloseOrderIdentityID, p.CloseOrderID, command.ExpectedOrderRef) {
			return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
		}
		p.Status = store.PositionStatusOpen
		p.CloseOrderIdentityID, p.CloseOrderID = nil, nil
	default:
		return store.PositionTransitionResult{}, &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "unknown fake transition operation"}
	}
	copy := cloneFakePosition(p)
	kind := store.PositionTransitionChanged
	if !changed {
		kind = store.PositionTransitionSameEffect
		if p.Status == store.PositionStatusClosed {
			kind = store.PositionTransitionTerminalNoop
		}
	} else {
		f.committedEffects++
	}
	return store.PositionTransitionResult{Kind: kind, Position: copy}, nil
}

func cloneFakePosition(p *store.FinamPosition) *store.FinamPosition {
	if p == nil {
		return nil
	}
	c := *p
	c.RunID = cloneFakeValue(p.RunID)
	c.ClosedAt = cloneFakeValue(p.ClosedAt)
	c.OpenOrderID = cloneFakeValue(p.OpenOrderID)
	c.CloseOrderID = cloneFakeValue(p.CloseOrderID)
	c.OpenOrderIdentityID = cloneFakeValue(p.OpenOrderIdentityID)
	c.CloseOrderIdentityID = cloneFakeValue(p.CloseOrderIdentityID)
	c.OpenPrice = cloneFakeValue(p.OpenPrice)
	c.ClosePrice = cloneFakeValue(p.ClosePrice)
	c.Commission = cloneFakeValue(p.Commission)
	c.Pnl = cloneFakeValue(p.Pnl)
	c.Size = cloneFakeValue(p.Size)
	c.SignalEntryPrice = cloneFakeValue(p.SignalEntryPrice)
	c.SignalExitPrice = cloneFakeValue(p.SignalExitPrice)
	c.EntryFillPrice = cloneFakeValue(p.EntryFillPrice)
	c.ExitFillPrice = cloneFakeValue(p.ExitFillPrice)
	c.Profit = cloneFakeValue(p.Profit)
	c.SlippageEntry = cloneFakeValue(p.SlippageEntry)
	c.SlippageExit = cloneFakeValue(p.SlippageExit)
	return &c
}

func (f *fakePositions) CreatePosition(_ context.Context, p *store.FinamPosition) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failCreate != nil {
		return f.failCreate
	}
	f.seq++
	p.ID = fmt.Sprintf("pos-%d", f.seq)
	if p.AccountID == "" {
		p.AccountID = "account-1"
	}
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
	calls  int
}

func newFakeTrades() *fakeTrades { return &fakeTrades{} }

func (f *fakeTrades) InsertOutcome(_ context.Context, t *store.FinamTrade) (store.TradeInsertOutcome, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.fail != nil {
		return 0, f.fail
	}
	for _, e := range f.trades {
		if e.TradeID == t.TradeID {
			if e.PositionID != t.PositionID || e.Symbol != t.Symbol || e.Side != t.Side || e.Price != t.Price || !e.Size.Equal(t.Size) {
				return 0, &types.ContentConflictError{Entity: "trade"}
			}
			return store.TradeCompatibleReplay, nil
		}
	}
	c := *t
	f.trades = append(f.trades, &c)
	return store.TradeInserted, nil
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
	p.CloseOrderIdentityID = nil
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
	hook := f.getByIDHook
	f.getByIDHook = nil
	f.mu.Unlock()
	if hook != nil {
		hook(id)
	}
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
	mu               sync.Mutex
	orders           []BrokerOrder
	failGet          error   // статический сбой (всегда)
	failSeq          []error // последовательные сбои; последний nil ⇒ успех после N транзиентных
	calls            int     // число вызовов GetOrders
	getOrdersEntered chan struct{}
	getOrdersRelease <-chan struct{}
}

func newFakeOrders() *fakeOrders { return &fakeOrders{} }

// fakeLocalOrders — фейк localOrders: возвращает локальные заявки позиции (finam_orders),
// failGet эмулирует сбой запроса на старте (26a-viii).
type fakeLocalOrders struct {
	known  map[uuid.UUID]store.KnownOrder
	legacy map[string]error
	mu     sync.Mutex
	orders map[string][]*store.FinamOrder // positionID -> заявки
	fail   error
}

func newFakeLocalOrders() *fakeLocalOrders {
	return &fakeLocalOrders{orders: map[string][]*store.FinamOrder{}, known: map[uuid.UUID]store.KnownOrder{}, legacy: map[string]error{}}
}

func observedFillInt(value int64) types.OptionalDecimal {
	return types.ObservedDecimal(decimal.NewFromInt(value))
}

func observedFillDecimal(value decimal.Decimal) types.OptionalDecimal {
	return types.ObservedDecimal(value)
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
			if (orderID != "" && o.OrderID == orderID) ||
				(execID != "" && o.ExecID == execID) {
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
			if (orderID != "" && o.OrderID == orderID) ||
				(execID != "" && o.ExecID == execID) {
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
		ID: uuid.NewString(), AccountID: "account-1", IdentityID: uuid.New(), OrderID: orderID, PositionID: positionID, Side: side, Status: &oid,
	})
}

// addOrderFilled — то же, но с явным исполненным объёмом (filled) для тестов закрытия.
func (f *fakeLocalOrders) addOrderFilled(positionID, orderID, side string, filled int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	oid := orderID
	f.orders[positionID] = append(f.orders[positionID], &store.FinamOrder{
		ID: uuid.NewString(), AccountID: "account-1", IdentityID: uuid.New(), OrderID: orderID, PositionID: positionID, Side: side, Status: &oid, FilledQuantity: decimal.NewFromInt(filled), FilledQuantityPresent: true,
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
		Status: &oid, RobotID: ptrStr(robotID), FilledQuantity: decimal.NewFromInt(filled), FilledQuantityPresent: true,
	})
}

func (f *fakeOrders) GetOrders(ctx context.Context, _ string) ([]BrokerOrder, error) {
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
	ordersSnapshot := append([]BrokerOrder(nil), f.orders...)
	entered, release := f.getOrdersEntered, f.getOrdersRelease
	f.mu.Unlock()
	if entered != nil {
		select {
		case entered <- struct{}{}:
		case <-ctx.Done():
			f.mu.Lock()
			return nil, ctx.Err()
		}
	}
	if release != nil {
		select {
		case <-release:
		case <-ctx.Done():
			f.mu.Lock()
			return nil, ctx.Err()
		}
	}
	f.mu.Lock()
	return ordersSnapshot, nil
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

func testOrderRef(orderID string) types.OrderRef {
	return types.OrderRef{AccountID: "account-1", IdentityID: uuid.New(), OrderID: orderID}
}

func (s *fakePositions) MarkOpenRef(ctx context.Context, id string, ref types.OrderRef, at time.Time) error {

	if err := ref.Validate(); err != nil {
		return err
	}
	if err := s.MarkOpen(ctx, id, ref.OrderID, at); err != nil {
		return err
	}
	return s.SetOpenOrderRef(ctx, id, ref)
}

func (s *fakePositions) MarkOpeningRef(ctx context.Context, id string, ref *types.OrderRef) error {
	if ref == nil {
		return s.MarkOpening(ctx, id, "")
	}
	if err := ref.Validate(); err != nil {
		return err
	}
	if err := s.MarkOpening(ctx, id, ref.OrderID); err != nil {
		return err
	}
	return s.SetOpenOrderRef(ctx, id, *ref)
}

func (s *fakePositions) MarkClosingRef(ctx context.Context, id string, ref types.OrderRef, at time.Time) error {

	if err := ref.Validate(); err != nil {
		return err
	}
	if err := s.MarkClosing(ctx, id, ref.OrderID, at); err != nil {
		return err
	}
	return s.SetCloseOrderRef(ctx, id, ref)
}

func (s *fakePositions) ClosePositionRef(ctx context.Context, id string, ref types.OrderRef, at time.Time) error {

	if err := ref.Validate(); err != nil {
		return err
	}
	if err := s.ClosePosition(ctx, id, ref.OrderID, at); err != nil {
		return err
	}
	return s.SetCloseOrderRef(ctx, id, ref)
}

func (s *fakePositions) SetCloseOrderIDRef(ctx context.Context, id string, ref types.OrderRef) error {

	if err := ref.Validate(); err != nil {
		return err
	}
	if err := s.SetCloseOrderID(ctx, id, ref.OrderID); err != nil {
		return err
	}
	return s.SetCloseOrderRef(ctx, id, ref)
}

func (s *fakePositions) SetOpenOrderRef(ctx context.Context, id string, ref types.OrderRef) error {
	if err := ref.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pos[id]
	if p == nil {
		return store.ErrPositionNotFound
	}
	if p.AccountID != "" && p.AccountID != ref.AccountID {
		return &types.OwnerMismatchError{Entity: "fake position"}
	}
	p.OpenOrderIdentityID = &ref.IdentityID
	p.OpenOrderID = nil
	if ref.OrderID != "" {
		oid := ref.OrderID
		p.OpenOrderID = &oid
	}
	return nil
}

func (s *fakePositions) SetCloseOrderRef(ctx context.Context, id string, ref types.OrderRef) error {
	if err := ref.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pos[id]
	if p == nil {
		return store.ErrPositionNotFound
	}
	if p.AccountID != "" && p.AccountID != ref.AccountID {
		return &types.OwnerMismatchError{Entity: "fake position"}
	}
	p.CloseOrderIdentityID = &ref.IdentityID
	p.CloseOrderID = nil
	if ref.OrderID != "" {
		oid := ref.OrderID
		p.CloseOrderID = &oid
	}
	return nil
}

// knownLocked синхронизирует настоящие payload fixtures с отдельным identity read-model.
func (f *fakeLocalOrders) knownLocked() {
	if f.known == nil {
		f.known = map[uuid.UUID]store.KnownOrder{}
	}
	for _, rows := range f.orders {
		for _, o := range rows {
			if o.IdentityID == uuid.Nil {
				o.IdentityID = uuid.New()
			}
			account := o.AccountID
			if account == "" {
				account = "account-1"
			}
			k := f.known[o.IdentityID]
			k.Ref = types.OrderRef{AccountID: account, IdentityID: o.IdentityID, OrderID: o.OrderID, ExecID: o.ExecID}
			k.Payload = o
			if o.PositionID != "" {
				k.PositionID = ptrStr(o.PositionID)
			}
			if o.RobotID != nil {
				k.RobotID = o.RobotID
			}
			if o.RunID != nil {
				k.RunID = o.RunID
			}
			if o.Side != "" {
				k.Side = ptrStr(o.Side)
			}
			if o.Symbol != "" {
				k.Symbol = ptrStr(o.Symbol)
			}
			if o.FilledQuantityPresent || !o.FilledQuantity.IsZero() {
				k.ObservedFilledQuantity = optionalMax(k.ObservedFilledQuantity, o.FilledQuantity)
			}
			f.known[o.IdentityID] = k
		}
	}
}

func (f *fakeLocalOrders) lookupKnownLocked(oid, eid string) (*store.KnownOrder, error) {
	if f.fail != nil {
		return nil, f.fail
	}
	f.knownLocked()
	var found *store.KnownOrder
	for _, k := range f.known {
		if (oid != "" && k.Ref.OrderID == oid) || (eid != "" && k.Ref.ExecID == eid) {
			if found != nil && found.Ref.IdentityID != k.Ref.IdentityID {
				return nil, types.ErrIdentityAmbiguous
			}
			if (oid != "" && k.Ref.OrderID != "" && k.Ref.OrderID != oid) || (eid != "" && k.Ref.ExecID != "" && k.Ref.ExecID != eid) {
				return nil, types.ErrIdentityConflict
			}
			c := k
			found = &c
		}
	}
	return found, nil
}

func (f *fakeLocalOrders) LookupKnownOrder(_ context.Context, oid, eid string) (*store.KnownOrder, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lookupKnownLocked(oid, eid)
}
func (f *fakeLocalOrders) CheckLegacyPosition(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return f.fail
	}
	return f.legacy[id]
}
func (f *fakeLocalOrders) ListKnownOrders(_ context.Context, id string) ([]store.KnownOrder, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return nil, f.fail
	}
	if err := f.legacy[id]; err != nil {
		return nil, err
	}
	f.knownLocked()
	var result []store.KnownOrder
	for _, k := range f.known {
		if k.PositionID != nil && *k.PositionID == id {
			result = append(result, k)
		}
	}
	return result, nil
}
func (f *fakeLocalOrders) RecordEvidence(_ context.Context, e store.OrderEvidence) (types.OrderRef, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.legacy[e.PositionID]; err != nil {
		return types.OrderRef{}, err
	}
	k, err := f.lookupKnownLocked(e.OrderID, e.ExecID)
	if err != nil {
		return types.OrderRef{}, err
	}
	if k == nil {
		if e.OrderID == "" && e.ExecID == "" {
			return types.OrderRef{}, types.ErrInvalidIdentity
		}
		account := e.AccountID
		if account == "" {
			account = "account-1"
		}
		k = &store.KnownOrder{Ref: types.OrderRef{AccountID: account, IdentityID: uuid.New()}}
	}
	for _, pair := range [][2]*string{{k.RobotID, e.RobotID}, {k.RunID, e.RunID}, {k.PositionID, ptrStr(e.PositionID)}, {k.Symbol, ptrStr(e.Symbol)}, {k.Side, ptrStr(e.Side)}} {
		if pair[0] != nil && pair[1] != nil && *pair[1] != "" && *pair[0] != *pair[1] {
			return types.OrderRef{}, types.ErrIdentityConflict
		}
	}
	if e.OrderID != "" {
		k.Ref.OrderID = e.OrderID
	}
	if e.ExecID != "" {
		k.Ref.ExecID = e.ExecID
	}
	if e.RobotID != nil {
		k.RobotID = e.RobotID
	}
	if e.RunID != nil {
		k.RunID = e.RunID
	}
	if e.PositionID != "" {
		k.PositionID = ptrStr(e.PositionID)
	}
	if e.Symbol != "" {
		k.Symbol = ptrStr(e.Symbol)
	}
	if e.Side != "" {
		k.Side = ptrStr(e.Side)
	}
	if e.Filled != nil {
		k.ObservedFilledQuantity = optionalMax(k.ObservedFilledQuantity, *e.Filled)
	}
	f.known[k.Ref.IdentityID] = *k
	return k.Ref, nil
}

func optionalMax(current types.OptionalDecimal, value decimal.Decimal) types.OptionalDecimal {
	if !current.Present || value.GreaterThan(current.Value) {
		return types.OptionalDecimal{Value: value, Present: true}
	}
	return current
}

// t63R12Check управляет только read-only completeness seam; состояние сценария защищает сам callback.
type t63R12Check struct {
	localOrders
	check func(context.Context, string) error
}

func (s *t63R12Check) CheckLegacyPosition(ctx context.Context, id string) error {
	return s.check(ctx, id)
}

// t63R12BeginCheck фиксирует check → действие → release без sleep и без утечки горутины при failure.
func t63R12BeginCheck(t *testing.T, seg *bookSegment, symbol string) (context.Context, func()) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	var once sync.Once
	base := seg.book.localOrders
	seg.book.localOrders = &t63R12Check{localOrders: base, check: func(ctx context.Context, id string) error {
		if id != t63R12ActiveID(seg, symbol) {
			return base.CheckLegacyPosition(ctx, id)
		}
		once.Do(func() { close(entered) })
		select {
		case <-release:
			return base.CheckLegacyPosition(ctx, id)
		case <-ctx.Done():
			return ctx.Err()
		}
	}}
	go func() { done <- seg.book.markReconciledIfComplete(ctx, seg, symbol) }()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("completeness branch не достигнута")
	}
	return ctx, func() {
		close(release)
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-ctx.Done():
			t.Fatal("completeness не завершилась")
		}
	}
}

func t63R12ActiveID(seg *bookSegment, symbol string) string {
	seg.segMu.Lock()
	defer seg.segMu.Unlock()
	for _, p := range seg.byPos {
		if p.Symbol == symbol {
			return p.ID
		}
	}
	return ""
}

func t63R12Gate(seg *bookSegment, symbol string) bool {
	seg.segMu.Lock()
	defer seg.segMu.Unlock()
	return seg.reconciled[symbol]
}

// markReconciled — совместимый setup старых тестов через настоящий completeness path.
func (s *bookSegment) markReconciled(symbol string) {
	if err := s.book.markReconciledIfComplete(context.Background(), s, symbol); err != nil {
		panic(err)
	}
}
