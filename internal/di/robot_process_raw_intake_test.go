// robot_process_raw_intake_test.go — DI-тест проводки пути t-53 (phase-4 task-4.2; AC-HAPPY-001,
// VAL-E2E wiring-часть): buildRawIntakeStack собирает stores → raw_intake Gateway → attribution и
// провязывает стек в PositionBook (catch-up intake + late resolver) и trade stream (live intake +
// ротация live-pass) ДО старта трафика. Все зависимости — фейки store/транспорта, без БД и сети.
package di

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/monitoring"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_stream"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/position"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// getMetricsBody читает экспозицию /metrics общего реестра процесса.
func getMetricsBody(t *testing.T, m *monitoring.Metrics) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, req)
	return rec.Body.String()
}

const diTestAccount = "acc-di"

// fakeDIRawTradeStore — фейк raw trade ledger (raw_intake.RawTradeStore + attribution.AttributionStore)
// с подсчётом вызовов (доказательство провязки resolver'а и intake).
type fakeDIRawTradeStore struct {
	mu                      sync.Mutex
	inserted                []*store.RawTrade
	attributionReads        int
	markAttributed          int
	getRawTradesByAccountFn func(filter store.RawTradeFilter) ([]*store.RawTrade, error)
}

func (f *fakeDIRawTradeStore) InsertRawTrade(_ context.Context, accountID string, t *store.RawTrade) (store.RawTradeInsertOutcome, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := *t
	c.AccountID = accountID
	f.inserted = append(f.inserted, &c)
	return store.RawTradeInserted, nil
}

func (f *fakeDIRawTradeStore) GetRawTrade(context.Context, string, string) (*store.RawTrade, error) {
	return nil, types.ErrNotFound
}

func (f *fakeDIRawTradeStore) GetRawTradesByAccount(_ context.Context, _ string, filter store.RawTradeFilter) ([]*store.RawTrade, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.attributionReads++
	if f.getRawTradesByAccountFn != nil {
		return f.getRawTradesByAccountFn(filter)
	}
	return nil, nil
}

func (f *fakeDIRawTradeStore) GetAttributionHistory(context.Context, string, string) ([]*store.RawAttributionTransition, error) {
	return nil, nil
}

func (f *fakeDIRawTradeStore) MarkAttributedWithEvidence(context.Context, string, string, store.RawAttributionStatus, json.RawMessage) (*store.RawTrade, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.markAttributed++
	return nil, types.ErrNotFound
}

func (f *fakeDIRawTradeStore) MarkConflictWithEvidence(context.Context, string, string, store.RawAttributionStatus, json.RawMessage) (*store.RawTrade, error) {
	return nil, types.ErrNotFound
}

func (f *fakeDIRawTradeStore) MarkExternalWithDisposition(context.Context, string, string, store.RawAttributionStatus, json.RawMessage) (*store.RawTrade, error) {
	return nil, types.ErrNotFound
}

func (f *fakeDIRawTradeStore) insertedCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.inserted)
}

// fakeDISourcePassStore — фейк durable реестра source passes (REQ-019): фиксирует проходы и исходы.
type fakeDISourcePassStore struct {
	mu     sync.Mutex
	starts []*store.RawSourcePass
	finish map[int64]store.RawPassOutcome
}

func (f *fakeDISourcePassStore) InsertSourcePass(_ context.Context, pass *store.RawSourcePass) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	pass.ID = int64(len(f.starts) + 1)
	c := *pass
	f.starts = append(f.starts, &c)
	return nil
}

func (f *fakeDISourcePassStore) FinishSourcePass(_ context.Context, _ string, passID int64, outcome store.RawPassOutcome, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.finish == nil {
		f.finish = map[int64]store.RawPassOutcome{}
	}
	f.finish[passID] = outcome
	return nil
}

func (f *fakeDISourcePassStore) startsByKind(kind store.RawSourceKind) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, p := range f.starts {
		if p.SourceKind == kind {
			n++
		}
	}
	return n
}

// fakeRIDispositionStore — фейк audit-реестра dispositions (attribution.DispositionStore).
type fakeRIDispositionStore struct{}

func (fakeRIDispositionStore) InsertDisposition(context.Context, string, *store.RawTradeDisposition) (store.RawDispositionInsertOutcome, error) {
	return store.RawDispositionInserted, nil
}
func (fakeRIDispositionStore) GetRawDisposition(context.Context, string, string, string) (*store.RawTradeDisposition, error) {
	return nil, types.ErrNotFound
}
func (fakeRIDispositionStore) GetDispositionsByAccount(context.Context, string, store.RawDispositionFilter) ([]*store.RawTradeDisposition, error) {
	return nil, nil
}

// fakeDITradeApplier — фейк apply-пути trade stream handler (эффекты не проверяем: apply — T-34).
type fakeDITradeApplier struct{}

func (fakeDITradeApplier) ApplyTrade(context.Context, *events.TradeEvent) error { return nil }

// fakeDITradeStreaming — фейк транспорта потока сделок (Start без реального стрима).
type fakeDITradeStreaming struct{}

func (fakeDITradeStreaming) NewTradeStream(context.Context, string) (order_stream.TradeStreamHandle, <-chan *events.TradeEvent) {
	return fakeDITradeHandle{}, make(chan *events.TradeEvent)
}

type fakeDITradeHandle struct{}

func (fakeDITradeHandle) Start() {}
func (fakeDITradeHandle) Close() {}

// fakeDITradesStore — фейк трейд-ленты книги (scopedTradesStore, coverage-путь).
type fakeDITradesStore struct{}

func (fakeDITradesStore) InsertOutcome(context.Context, string, *store.FinamTrade) (store.TradeInsertOutcome, error) {
	return store.TradeInserted, nil
}
func (fakeDITradesStore) FindByPositionID(context.Context, string, string) ([]*store.FinamTrade, error) {
	return nil, nil
}

// fakeDITradesReader — фейк источника GetTrades recovery/catch-up.
type fakeDITradesReader struct{}

func (fakeDITradesReader) GetTrades(context.Context, string) ([]*events.TradeEvent, error) {
	return nil, nil
}

func diTestTradeEvent() *events.TradeEvent {
	return &events.TradeEvent{
		AccountID:  diTestAccount,
		TradeID:    "rt-di-1",
		OrderID:    "ord-di-1",
		Symbol:     "SBER@RTSX",
		Side:       v1.Side_SIDE_BUY,
		Price:      100,
		Size:       decimal.NewFromFloat(1),
		TransactAt: time.Date(2026, 10, 10, 9, 0, 0, 0, time.UTC),
	}
}

// TestBuildRawIntakeStack_WireTradeStream — live-путь провязан ДО старта трафика: SendTrade хендлера
// сохраняет факт в raw ledger ДО apply (AC-HAPPY-001 wiring) с provenance live-прохода; наблюдатель
// live-сессий провайдера открывает pass на Start (новый generation, CON-011) и фиксирует completed
// на штатном Stop (REQ-019).
func TestBuildRawIntakeStack_WireTradeStream(t *testing.T) {
	trades := &fakeDIRawTradeStore{}
	passes := &fakeDISourcePassStore{}
	metrics := monitoring.NewMetrics(nil, nil, diTestAccount)
	stack := buildRawIntakeStack(trades, passes, &fakeRIDispositionStore{},
		position.NewPositionBook(diTestAccount, nil, nil, nil, risk_management.NewFixedAllocationRisk(), nil, nil),
		zap.NewNop(), metrics.NewRawIntakeMetrics(diTestAccount, nil, nil))

	handler := order_stream.NewTradeStreamHandler(&fakeDITradeApplier{}, zap.NewNop())
	provider := order_stream.NewTradeStreamProvider(&fakeDITradeStreaming{}, order_stream.WithTradeLogger(zap.NewNop()))
	stack.wireTradeStream(provider, handler)

	// Live-факт: durable intake до apply — факт в raw ledger (AC-HAPPY-001 wiring-часть).
	handler.SendTrade(context.Background(), stack.gateway.CaptureLiveTrade(context.Background(), diTestAccount, diTestTradeEvent()))
	require.Equal(t, 1, trades.insertedCount(), "live-факт сохранён в raw ledger до атрибуции")
	fact := trades.inserted[0]
	assert.Equal(t, diTestAccount, fact.AccountID)
	assert.Equal(t, store.RawSourceKindLive, fact.SourceKind, "provenance live-прохода (REQ-017)")
	assert.NotNil(t, fact.GenerationID, "generation_id per live-pass (CON-011)")
	assert.Equal(t, store.RawAttributionUnresolved, fact.AttributionStatus, "новый факт — unresolved (REQ-004)")
	assert.Equal(t, 1, passes.startsByKind(store.RawSourceKindLive), "live-проход открыт лениво keeper'ом")

	// Ротация live-pass у провайдера: Start — новый pass; Stop — outcome completed (REQ-019/CON-011).
	require.NoError(t, provider.Start(diTestAccount, nil))
	require.NoError(t, provider.Stop(diTestAccount))
	require.GreaterOrEqual(t, passes.startsByKind(store.RawSourceKindLive), 2, "Start стрима открыл новый live-pass")
	assert.Equal(t, store.RawPassCompleted, passes.finish[2], "штатная остановка live-сессии — completed")
}

// TestBuildRawIntakeStack_WireBook — catch-up-путь книги провязан: проход GetTrades открывает
// catch-up pass в реестре (SetRawIntake) и запускает late resolver по unresolved-фактам
// (SetLateAttributionResolver — атрибуция читает ledger). Coverage-ошибка после resolver'а —
// ожидаемая (positions reader не настроен в этом тесте), она не отменяет доказательство провязки.
func TestBuildRawIntakeStack_WireBook(t *testing.T) {
	trades := &fakeDIRawTradeStore{}
	passes := &fakeDISourcePassStore{}
	book := position.NewPositionBook(diTestAccount, nil, nil, nil, risk_management.NewFixedAllocationRisk(), nil, nil)
	metrics := monitoring.NewMetrics(nil, nil, diTestAccount)
	stack := buildRawIntakeStack(trades, passes, &fakeRIDispositionStore{}, book, zap.NewNop(),
		metrics.NewRawIntakeMetrics(diTestAccount, nil, nil))
	stack.wireBook(book)

	book.SetTradeStore(position.BindTradesStore(diTestAccount, &fakeDITradesStore{}))
	book.SetTradesReader(&fakeDITradesReader{})

	_, err := book.ReconcileFromTradesForCatchUp(context.Background(), diTestAccount)
	require.Error(t, err, "coverage-проверка без positions reader ожидаемо падает — доказывает, что проход дошёл до конца")
	assert.Contains(t, err.Error(), "account-wide held-position reader")

	assert.Equal(t, 1, passes.startsByKind(store.RawSourceKindCatchUp), "catch-up pass открыт ДО GetTrades (REQ-019, AC-EDGE-008)")
	assert.Equal(t, store.RawPassCompleted, passes.finish[1], "проход без ошибок — completed")
	assert.GreaterOrEqual(t, trades.attributionReads, 1, "late resolver после успешного catch-up читает unresolved-факты (SetLateAttributionResolver)")
	assert.Zero(t, trades.markAttributed, "unresolved-фактов нет — apply не запускается")
	assert.Zero(t, trades.insertedCount(), "пустой GetTrades не создаёт фактов")
}

// TestBuildRawIntakeStack_MetricsWired — счётчики исходов intake/resolver/disposition провязаны в
// общий реестр /metrics (task-4.1): live intake инкрементирует trading_raw_intake_total.
func TestBuildRawIntakeStack_MetricsWired(t *testing.T) {
	trades := &fakeDIRawTradeStore{}
	passes := &fakeDISourcePassStore{}
	metrics := monitoring.NewMetrics(nil, nil, diTestAccount)
	stack := buildRawIntakeStack(trades, passes, &fakeRIDispositionStore{},
		position.NewPositionBook(diTestAccount, nil, nil, nil, risk_management.NewFixedAllocationRisk(), nil, nil),
		zap.NewNop(), metrics.NewRawIntakeMetrics(diTestAccount, nil, nil))
	handler := order_stream.NewTradeStreamHandler(&fakeDITradeApplier{}, zap.NewNop())
	provider := order_stream.NewTradeStreamProvider(&fakeDITradeStreaming{}, order_stream.WithTradeLogger(zap.NewNop()))
	stack.wireTradeStream(provider, handler)

	handler.SendTrade(context.Background(), stack.gateway.CaptureLiveTrade(context.Background(), diTestAccount, diTestTradeEvent()))
	body := getMetricsBody(t, metrics)
	require.Contains(t, body, `trading_raw_intake_total{account="`+diTestAccount+`",outcome="stored",source_kind="live"} 1`)
}

// TestValidateRobotProcessDependencies_RequiresRawIntakeStores — t-53 store'ы обязательны в bundle
// процесса (путь включается всегда; провал сборки без них — фатален, а не тихий no-op): пропуски
// ловятся валидатором до сборки, а зависимости выше по порядку проверяются первыми.
func TestValidateRobotProcessDependencies_RequiresRawIntakeStores(t *testing.T) {
	base := RobotProcessDependencies{
		Store:            &store.Store{},
		Positions:        &store.PositionStore{},
		Orders:           &store.OrderStore{},
		Trades:           &store.TradeStore{},
		Securities:       &store.SecuritiesStore{},
		AccountEvents:    &store.AccountEventStore{},
		AccountSnapshots: &store.AccountSnapshotStore{},
	}
	require.ErrorContains(t, validateRobotProcessDependencies(base), "raw trades store is required")
	base.RawTrades = store.NewRawTradeStore(nil)
	require.ErrorContains(t, validateRobotProcessDependencies(base), "raw source passes store is required")
	base.RawSourcePasses = store.NewRawSourcePassStore(nil)
	require.ErrorContains(t, validateRobotProcessDependencies(base), "raw trade dispositions store is required")
	base.RawDispositions = store.NewRawTradeDispositionStore(nil)
	// После t-53 store'ов валидация доходит до прежних обязательных зависимостей (порядок не сломан).
	require.ErrorContains(t, validateRobotProcessDependencies(base), "order placer is required")
}

func (f *fakeDIRawTradeStore) RecordReplayObservation(context.Context, string, string, string) error {
	return nil
}
