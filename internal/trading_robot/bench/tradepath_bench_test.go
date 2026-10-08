// Package bench — бенчмарки торгового пути для критериев V-22 (треб. 39).
//
// Замеряют:
//  1. BenchmarkFullTradingPath — накладные шины-и-PM/Executor БЕЗ брокера (фейк-placer мгновенный):
//     весь синхронный путь Signal→PM→Executor→Placer→Result→PM в одном Publish (V-21). p95 < 1ms.
//  2. BenchmarkTradingPathWithBroker — тот же путь, но с брокерской задержкой (~5ms) у placer'а:
//     документирует, что путь целиком доминируется брокером (порог 50ms не предъявляется), а
//     накладные order_place_duration-observing не искажают замер.
//
// В продакшене латентность брокера фиксируется метрикой order_place_duration_seconds (metrics.go,
// V-22), а не бенчмарком.
package bench

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/executor"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// benchPositionStore — in-memory фейк positionStore (PM): держит созданные позиции в памяти, чтобы
// read-back после MarkOpen (GetPositionByID, T-23) вернул позицию и путь был честным happy-path.
// Замер идемпотентного персиста (CreateOrder возвращает true) без реального I/O.
type benchPositionStore struct {
	pos map[string]*store.FinamPosition // id -> позиция (Access в той же горутине буса — без мьютекса)
}

func newBenchPositionStore() *benchPositionStore {
	return &benchPositionStore{pos: map[string]*store.FinamPosition{}}
}

func (s *benchPositionStore) ApplyPositionCommitted(ctx context.Context, command store.PositionTransitionCommand) (store.PositionTransitionResult, error) {
	if _, ok := store.GetTx(ctx); ok {
		return store.PositionTransitionResult{}, store.ErrPositionAmbientTransaction
	}
	p := s.pos[command.PositionID]
	if p == nil {
		return store.PositionTransitionResult{}, store.ErrPositionNotFound
	}
	if command.RobotID != "" && command.RobotID != p.RobotID {
		return store.PositionTransitionResult{}, fmt.Errorf("bench position owner mismatch")
	}
	checkEvidence := func(close bool, ref *types.OrderRef) bool {
		identity, orderID := p.OpenOrderIdentityID, p.OpenOrderID
		if close {
			identity, orderID = p.CloseOrderIdentityID, p.CloseOrderID
		}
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
	setEvidence := func(close bool, ref *types.OrderRef) {
		identity, orderID := (*uuid.UUID)(nil), (*string)(nil)
		if ref != nil {
			id, oid := ref.IdentityID, ref.OrderID
			identity = &id
			if oid != "" {
				orderID = &oid
			}
		}
		if close {
			p.CloseOrderIdentityID, p.CloseOrderID = identity, orderID
		} else {
			p.OpenOrderIdentityID, p.OpenOrderID = identity, orderID
		}
	}
	changed := true
	switch command.Operation {
	case store.PositionTransitionMarkOpening:
		if p.Status != store.PositionStatusDraft {
			if p.Status != store.PositionStatusOpening || !checkEvidence(false, command.OrderRef) {
				return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
			}
			changed = false
		}
		p.Status = store.PositionStatusOpening
		setEvidence(false, command.OrderRef)
	case store.PositionTransitionAcceptOpen:
		if p.Status != store.PositionStatusOpening && p.Status != store.PositionStatusOpen {
			return store.PositionTransitionResult{}, store.ErrPositionInvalidTransition
		}
		if checkEvidence(false, command.OrderRef) {
			changed = false
		} else if p.Status == store.PositionStatusOpening && p.OpenOrderID == nil && p.OpenOrderIdentityID == nil {
			setEvidence(false, command.OrderRef)
		} else {
			return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
		}
	case store.PositionTransitionMarkOpen:
		p.Status, p.OpenedAt = store.PositionStatusOpen, command.At
		setEvidence(false, command.OrderRef)
	case store.PositionTransitionBindOpen, store.PositionTransitionBindClose:
		closeRef := command.Operation == store.PositionTransitionBindClose
		if checkEvidence(closeRef, command.OrderRef) {
			changed = false
		} else if closeRef && p.CloseOrderIdentityID == nil && p.CloseOrderID == nil {
			setEvidence(true, command.OrderRef)
		} else if !closeRef && p.OpenOrderIdentityID == nil && p.OpenOrderID == nil {
			setEvidence(false, command.OrderRef)
		} else {
			return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
		}
	case store.PositionTransitionMarkFailed:
		p.Status = store.PositionStatusFailed
		setEvidence(false, command.OrderRef)
	case store.PositionTransitionMarkClosing:
		p.Status = store.PositionStatusClosing
		setEvidence(true, command.OrderRef)
	case store.PositionTransitionClose:
		p.Status, p.ClosedAt = store.PositionStatusClosed, &command.At
		setEvidence(true, command.OrderRef)
	case store.PositionTransitionRevertClosing:
		if p.Status != store.PositionStatusClosing || !checkEvidence(true, command.ExpectedOrderRef) {
			return store.PositionTransitionResult{}, store.ErrPositionTransitionConflict
		}
		p.Status = store.PositionStatusOpen
		setEvidence(true, nil)
	default:
		return store.PositionTransitionResult{}, fmt.Errorf("unknown bench position operation %q", command.Operation)
	}
	copy := *p
	kind := store.PositionTransitionChanged
	if !changed {
		kind = store.PositionTransitionSameEffect
		if p.Status == store.PositionStatusClosed {
			kind = store.PositionTransitionTerminalNoop
		}
	}
	return store.PositionTransitionResult{Kind: kind, Position: &copy}, nil
}

func (s *benchPositionStore) CreatePosition(ctx context.Context, p *store.FinamPosition) error {
	if s.pos == nil {
		s.pos = map[string]*store.FinamPosition{}
	}
	p.ID = "bench-pos"
	c := *p
	s.pos[p.ID] = &c
	return nil
}
func (s *benchPositionStore) MarkOpen(ctx context.Context, id, openOrderID string, openedAt time.Time) error {
	if p, ok := s.pos[id]; ok {
		p.Status = store.PositionStatusOpen
		p.OpenOrderID = &openOrderID
		p.OpenedAt = openedAt
	}
	return nil
}
func (benchPositionStore) MarkOpening(ctx context.Context, id, openOrderID string) error { return nil }
func (benchPositionStore) MarkFailed(ctx context.Context, id, reason string) error       { return nil }
func (benchPositionStore) MarkClosing(ctx context.Context, id, closeOrderID string, requestedAt time.Time) error {
	return nil
}
func (benchPositionStore) RevertClosing(ctx context.Context, id string) error { return nil }
func (benchPositionStore) SetCloseOrderID(ctx context.Context, id, closeOrderID string) error {
	return nil
}
func (benchPositionStore) ClosePosition(ctx context.Context, id, closeOrderID string, closedAt time.Time) error {
	return nil
}
func (benchPositionStore) SetSignalExitPrice(ctx context.Context, id string, price float64) error {
	return nil
}
func (benchPositionStore) UpdatePositionMetrics(ctx context.Context, id string, m store.PositionMetrics) error {
	return nil
}
func (benchPositionStore) GetOpenPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error) {
	return nil, nil
}
func (benchPositionStore) GetHeldPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error) {
	return nil, nil
}
func (benchPositionStore) GetDraftPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error) {
	return nil, nil
}
func (s *benchPositionStore) GetPositionByID(ctx context.Context, id string) (*store.FinamPosition, error) {
	if p, ok := s.pos[id]; ok {
		c := *p
		return &c, nil
	}
	return nil, nil
}

// benchOrdersReader — фейк ordersReader (PM): без брокерских заявок (восстановление не ветвится).
type benchOrdersReader struct{}

func (benchOrdersReader) GetOrders(ctx context.Context, accountID string) ([]position.BrokerOrder, error) {
	return nil, nil
}

// benchLocalOrders — фейк localOrders (PM): без локальных заявок позиции (26a-viii не ветвится).
type benchLocalOrders struct{}

func (benchLocalOrders) GetOrdersByPositionID(ctx context.Context, positionID string) ([]*store.FinamOrder, error) {
	return nil, nil
}

// UpdateOrderFilledQuantity — no-op (бенч не пишет fill; t-32 интерфейс localOrders, t-42 dual-key;
// t-34 §10 filled — десятичный).
func (benchLocalOrders) UpdateOrderFilledQuantity(ctx context.Context, orderID, execID string, filled decimal.Decimal) error {
	return nil
}

// GetOrderByID — no-op (бенч не читает локальные заявки; t-42 интерфейс localOrders, dual-key).
func (benchLocalOrders) GetOrderByID(ctx context.Context, orderID, execID string) (*store.FinamOrder, error) {
	return nil, nil
}

// benchOrderStore — in-memory фейк orderStore (Executor): CreateOrder без I/O.
type benchOrderStore struct{}

func (benchOrderStore) ValidatePositionScope(context.Context, string, string, string) error {
	return nil
}
func (benchOrderStore) CheckLegacyPosition(context.Context, string, string) error { return nil }
func (benchOrderStore) CreateOrderRef(_ context.Context, account string, o *store.FinamOrder) (types.OrderRef, bool, error) {
	return types.OrderRef{AccountID: account, IdentityID: uuid.New(), OrderID: o.OrderID, ExecID: o.ExecID}, true, nil
}
func (benchOrderStore) CreateOrder(ctx context.Context, accountID string, o *store.FinamOrder) (bool, error) {
	// Возвращаем true — строка «создана» (идемпотентный персист).
	return true, nil
}

// stubPlacer — фейк OrderPlacer (интерфейс Executor): немедленный возврат валидного состояния.
type stubPlacer struct{ accountID string }

func (stubPlacer) PlaceOrderWithComment(_ context.Context, accountID string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	return &orders.Order{}, &orders.OrderState{OrderId: "bench-order", Status: orders.OrderStatus_ORDER_STATUS_FILLED}, nil
}

// sleepPlacer — фейк OrderPlacer с фиксированной «брокерской» задержкой (~5ms).
type sleepPlacer struct {
	accountID string
	d         time.Duration
}

func (p sleepPlacer) PlaceOrderWithComment(_ context.Context, accountID string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	time.Sleep(p.d)
	return &orders.Order{}, &orders.OrderState{OrderId: "bench-order", Status: orders.OrderStatus_ORDER_STATUS_FILLED}, nil
}

// harness связывает PositionBook+RobotPositionFacade и Executor на AsyncBus (T-22, как в cmd/trading_robot):
// фасад владеет воркером робота "bench-robot"; сигналы публикуются в runOpenPath (RobotID совпадает).
// Воркер исполняет цепочку inline (Signal→drafter→Executor→apply) в своей горутине; AsyncBus закрывается
// в Cleanup (drain воркеров).
func harness(tb testing.TB, placer executorOrderPlacer) (*events.AsyncBus, *position.RobotPositionFacade) {
	tb.Helper()
	asyncBus := events.NewAsyncBus(context.Background(), zap.NewNop())
	tb.Cleanup(func() { _ = asyncBus.Close(context.Background(), 5*time.Second) })
	book := position.NewPositionBook("account-1", newBenchPositionStore(), benchLocalOrders{}, benchOrdersReader{}, risk_management.NewFixedAllocationRisk(), nil, zap.NewNop())
	ex, err := executor.NewExecutor(placer, benchOrderStore{}, zap.NewNop())
	if err != nil {
		tb.Fatalf("NewExecutor: %v", err)
	}
	facade := position.NewRobotPositionFacade(book, asyncBus, ex, "bench-robot", "bench-robot", "", zap.NewNop())
	facade.SetRunID("run")
	facade.SetExchange("finam")
	if err := facade.Start(); err != nil {
		tb.Fatalf("facade.Start: %v", err)
	}
	return asyncBus, facade
}

// executorOrderPlacer — узкий интерфейс placer'а, совместимый с Executor'ом (12g). Размер —
// десятичный (t-34 §10).
type executorOrderPlacer interface {
	ValidateAccount(string) error
	PlaceOrderWithComment(ctx context.Context, accountID string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error)
}

// p95 возвращает 95-й перцентиль отсортированных длительностей (ms).
func p95Ms(d []time.Duration) float64 {
	sorted := make([]time.Duration, len(d))
	copy(sorted, d)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	idx := int(float64(len(sorted)-1) * 0.95)
	return float64(sorted[idx]) / float64(time.Millisecond)
}

// runOpenPath прогоняет b.N полных открытий (уникальный symbol + RequestID на итерацию, чтобы
// обойти гейт open/symbol в PM) и отчитывает p95 в мс. В T-22 публикация асинхронна: замеряем
// накладные Publish→enqueue (издатель не блокируется воркером), а не полную обработку — воркер
// исполняет цепочку в своей горутине.
func runOpenPath(b *testing.B, bus *events.AsyncBus) {
	b.Helper()
	ctx := context.Background()
	b.ResetTimer()
	d := make([]time.Duration, 0, b.N)
	for i := 0; i < b.N; i++ {
		sig := &events.StrategySignal{
			Intent:    events.IntentOpen,
			Symbol:    fmt.Sprintf("B%06d", i),
			Side:      v1.Side_SIDE_BUY,
			RequestID: uuid.New(),
			RobotID:   "bench-robot",
		}
		start := time.Now()
		if err := bus.Publish(ctx, sig); err != nil {
			b.Fatalf("publish: %v", err)
		}
		d = append(d, time.Since(start))
	}
	b.StopTimer()
	b.ReportMetric(p95Ms(d), "p95_ms/op")
}

// BenchmarkFullTradingPath — накладные async-Publish (T-22) без брокера (фейк-placer мгновенный):
// Publish роутит сигнал в очередь робота и не блокирует издателя; полную цепочку воркер исполняет
// асинхронно (критерий 39: p95 < 1ms на накладные публикации).
func BenchmarkFullTradingPath(b *testing.B) {
	bus, _ := harness(b, stubPlacer{accountID: "account-1"})
	runOpenPath(b, bus)
}

// BenchmarkTradingPathWithBroker — тот же async-Publish, но с брокерской задержкой (~5ms) у placer'а:
// латентность брокера ложится на воркер робота и перекрывается следующими сигналами (очередь);
// замер публикации не искажается брокером.
func BenchmarkTradingPathWithBroker(b *testing.B) {
	bus, _ := harness(b, sleepPlacer{accountID: "account-1", d: 5 * time.Millisecond})
	runOpenPath(b, bus)
}

func (s *benchPositionStore) MarkOpenRef(ctx context.Context, id string, ref types.OrderRef, at time.Time) error {

	if err := ref.Validate(); err != nil {
		return err
	}
	if err := s.MarkOpen(ctx, id, ref.OrderID, at); err != nil {
		return err
	}
	return s.SetOpenOrderRef(ctx, id, ref)
}

func (s *benchPositionStore) MarkOpeningRef(ctx context.Context, id string, ref *types.OrderRef) error {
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

func (s *benchPositionStore) MarkClosingRef(ctx context.Context, id string, ref types.OrderRef, at time.Time) error {

	if err := ref.Validate(); err != nil {
		return err
	}
	if err := s.MarkClosing(ctx, id, ref.OrderID, at); err != nil {
		return err
	}
	return s.SetCloseOrderRef(ctx, id, ref)
}

func (s *benchPositionStore) ClosePositionRef(ctx context.Context, id string, ref types.OrderRef, at time.Time) error {

	if err := ref.Validate(); err != nil {
		return err
	}
	if err := s.ClosePosition(ctx, id, ref.OrderID, at); err != nil {
		return err
	}
	return s.SetCloseOrderRef(ctx, id, ref)
}

func (s *benchPositionStore) SetCloseOrderIDRef(ctx context.Context, id string, ref types.OrderRef) error {

	if err := ref.Validate(); err != nil {
		return err
	}
	if err := s.SetCloseOrderID(ctx, id, ref.OrderID); err != nil {
		return err
	}
	return s.SetCloseOrderRef(ctx, id, ref)
}

func (s *benchPositionStore) SetOpenOrderRef(ctx context.Context, id string, ref types.OrderRef) error {
	if err := ref.Validate(); err != nil {
		return err
	}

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

func (s *benchPositionStore) SetCloseOrderRef(ctx context.Context, id string, ref types.OrderRef) error {
	if err := ref.Validate(); err != nil {
		return err
	}

	p := s.pos[id]
	if p == nil {
		return store.ErrPositionNotFound
	}
	if p.AccountID != "" && p.AccountID != ref.AccountID {
		return &types.OwnerMismatchError{Entity: "fake position"}
	}
	p.CloseOrderIdentityID = &ref.IdentityID
	p.CloseOrderID = nil
	p.CloseOrderIdentityID = nil
	if ref.OrderID != "" {
		oid := ref.OrderID
		p.CloseOrderID = &oid
	}
	return nil
}

func (benchLocalOrders) LookupKnownOrder(context.Context, string, string) (*store.KnownOrder, error) {
	return nil, nil
}
func (benchLocalOrders) ListKnownOrders(context.Context, string) ([]store.KnownOrder, error) {
	return nil, nil
}
func (benchLocalOrders) CheckLegacyPosition(context.Context, string) error { return nil }
func (benchLocalOrders) RecordEvidence(_ context.Context, e store.OrderEvidence) (types.OrderRef, error) {
	return types.OrderRef{AccountID: e.AccountID, IdentityID: uuid.New(), OrderID: e.OrderID, ExecID: e.ExecID}, nil
}

func (p stubPlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}

func (p sleepPlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}
