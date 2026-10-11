// raw_intake_metrics_test.go — юнит-тесты счётчиков исходов durable intake (t-53, phase-4 task-4.1;
// REQ-016, CON-008) на фейке store: каждый исход Intake (stored/replay/conflict/…) инкрементирует
// bounded-счётчик с source_kind прохода; nil-рекордер — no-op.
package raw_intake

import (
	"context"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

func metricsTestDecimal() decimal.Decimal { return decimal.NewFromFloat(1) }
func metricsTestTime() time.Time          { return time.Date(2026, 10, 10, 9, 0, 0, 0, time.UTC) }

// recordingIntakeMetrics — фейк IntakeMetrics: собирает (source_kind, outcome) пары.
type recordingIntakeMetrics struct {
	mu       sync.Mutex
	outcomes []string // "source_kind/outcome"
}

func (r *recordingIntakeMetrics) RawIntakeOutcome(sourceKind store.RawSourceKind, outcome string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.outcomes = append(r.outcomes, string(sourceKind)+"/"+outcome)
}

func (r *recordingIntakeMetrics) count(sourceKind, outcome string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, o := range r.outcomes {
		if o == sourceKind+"/"+outcome {
			n++
		}
	}
	return n
}

func (r *recordingIntakeMetrics) total() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.outcomes)
}

func tradeEvent(accountID, tradeID string) *events.TradeEvent {
	return &events.TradeEvent{
		AccountID:  accountID,
		TradeID:    tradeID,
		OrderID:    "ord-1",
		Symbol:     "SBER@RTSX",
		Side:       v1.Side_SIDE_BUY,
		Price:      100,
		Size:       metricsTestDecimal(),
		TransactAt: metricsTestTime(),
	}
}

func TestService_IntakeOutcomesRecorded(t *testing.T) {
	const accountID = "acc-metrics"
	storeFake := newFakeRawTradeStore()
	metrics := &recordingIntakeMetrics{}
	svc := NewService(storeFake, nil)
	svc.SetMetrics(metrics)

	ctx := context.Background()
	// Новый факт → stored (REQ-001).
	_, err := svc.Intake(ctx, accountID, tradeEvent(accountID, "rt-m-1"), store.RawSourceKindLive, nil)
	require.NoError(t, err)
	// Совместимый повтор → replay (IDENTITY-REQ-009).
	_, err = svc.Intake(ctx, accountID, tradeEvent(accountID, "rt-m-1"), store.RawSourceKindCatchUp, nil)
	require.NoError(t, err)
	// Несовместимое содержимое → conflict (AC-EDGE-002).
	conflicting := tradeEvent(accountID, "rt-m-1")
	conflicting.Price = 999
	_, err = svc.Intake(ctx, accountID, conflicting, store.RawSourceKindReplay, nil)
	require.Error(t, err)
	var contentConflict *types.ContentConflictError
	require.ErrorAs(t, err, &contentConflict)

	assert.Equal(t, 1, metrics.count("live", "stored"))
	assert.Equal(t, 1, metrics.count("catch-up", "replay"))
	assert.Equal(t, 1, metrics.count("replay", "conflict"))
	assert.Equal(t, 3, metrics.total(), "каждый исход intake инкрементирует ровно один счётчик")

	// source_kind прохода передаётся в метрику (REQ-017): различие provenance ≠ новый исход-тип.
	assert.Equal(t, 0, metrics.count("catch-up", "stored"))
}

func TestService_SetMetricsNilAndIdempotent(t *testing.T) {
	const accountID = "acc-metrics"
	svc := NewService(newFakeRawTradeStore(), nil)
	// nil — no-op (провязка не выполнена, прежняя семантика без метрик).
	svc.SetMetrics(nil)
	_, err := svc.Intake(context.Background(), accountID, tradeEvent(accountID, "rt-m-2"), store.RawSourceKindLive, nil)
	require.NoError(t, err)

	metrics := &recordingIntakeMetrics{}
	svc.SetMetrics(metrics)
	svc.SetMetrics(nil) // повторный nil НЕ сбрасывает уже подключённый рекордер
	_, err = svc.Intake(context.Background(), accountID, tradeEvent(accountID, "rt-m-3"), store.RawSourceKindLive, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, metrics.total())
}
