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
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
)

// benchPositionStore — in-memory фейк positionStore (PM): только необходимые методы, без I/O.
type benchPositionStore struct{}

func (benchPositionStore) CreatePosition(ctx context.Context, p *store.FinamPosition) error {
	return nil
}
func (benchPositionStore) MarkOpen(ctx context.Context, id, openOrderID string, openedAt time.Time) error {
	return nil
}
func (benchPositionStore) MarkPending(ctx context.Context, id, openOrderID string) error { return nil }
func (benchPositionStore) MarkFailed(ctx context.Context, id, reason string) error       { return nil }
func (benchPositionStore) ClosePosition(ctx context.Context, id, closeOrderID string, closedAt time.Time, closePrice, commission, pnl *decimal.Decimal) error {
	return nil
}
func (benchPositionStore) GetOpenPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error) {
	return nil, nil
}
func (benchPositionStore) GetDraftPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error) {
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

// benchOrderStore — in-memory фейк orderStore (Executor): CreateOrder без I/O.
type benchOrderStore struct{}

func (benchOrderStore) CreateOrder(ctx context.Context, o *store.FinamOrder) (bool, error) {
	// Возвращаем true — строка «создана» (идемпотентный персист).
	return true, nil
}

// stubPlacer — фейк OrderPlacer (интерфейс Executor): немедленный возврат валидного состояния.
type stubPlacer struct{}

func (stubPlacer) PlaceOrderWithComment(_ context.Context, side v1.Side, symbol string, size int, comment string) (*orders.Order, *orders.OrderState, error) {
	return &orders.Order{}, &orders.OrderState{OrderId: "bench-order", Status: orders.OrderStatus_ORDER_STATUS_FILLED}, nil
}

// sleepPlacer — фейк OrderPlacer с фиксированной «брокерской» задержкой (~5ms).
type sleepPlacer struct{ d time.Duration }

func (p sleepPlacer) PlaceOrderWithComment(_ context.Context, side v1.Side, symbol string, size int, comment string) (*orders.Order, *orders.OrderState, error) {
	time.Sleep(p.d)
	return &orders.Order{}, &orders.OrderState{OrderId: "bench-order", Status: orders.OrderStatus_ORDER_STATUS_FILLED}, nil
}

// harness связывает PM + Executor на одной синхронной шине (как в cmd/trading_robot).
func harness(tb testing.TB, placer executorOrderPlacer) (*events.InMemoryBus, *position.Manager, *executor.Executor) {
	tb.Helper()
	bus := events.NewInMemoryBus(zap.NewNop())
	pm := position.NewManager(bus, benchPositionStore{}, benchLocalOrders{}, benchOrdersReader{}, "robot", "run", "finam", "", zap.NewNop())
	ex := executor.NewExecutor(bus, placer, benchOrderStore{}, zap.NewNop())
	pm.Start()
	ex.Start()
	return bus, pm, ex
}

// executorOrderPlacer — узкий интерфейс placer'а, совместимый с Executor'ом (12g).
type executorOrderPlacer interface {
	PlaceOrderWithComment(ctx context.Context, side v1.Side, symbol string, size int, comment string) (*orders.Order, *orders.OrderState, error)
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
// обойти гейт open/symbol в PM) и отчитывает p95 в мс.
func runOpenPath(b *testing.B, bus *events.InMemoryBus) {
	b.Helper()
	ctx := context.Background()
	b.ResetTimer()
	d := make([]time.Duration, 0, b.N)
	for i := 0; i < b.N; i++ {
		sig := &events.StrategySignal{
			Intent:    events.IntentOpen,
			Symbol:    fmt.Sprintf("B%06d", i),
			Side:      v1.Side_SIDE_BUY,
			Size:      1,
			RequestID: uuid.New(),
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

// BenchmarkFullTradingPath — накладные шины-и-PM/Executor без брокера (критерий 39: p95 < 1ms).
func BenchmarkFullTradingPath(b *testing.B) {
	bus, _, _ := harness(b, stubPlacer{})
	runOpenPath(b, bus)
}

// BenchmarkTradingPathWithBroker — путь целиком с брокерской задержкой (~5ms); документирует,
// что измерение не искажается замером order_place_duration и доминируется брокером.
func BenchmarkTradingPathWithBroker(b *testing.B) {
	bus, _, _ := harness(b, sleepPlacer{d: 5 * time.Millisecond})
	runOpenPath(b, bus)
}
