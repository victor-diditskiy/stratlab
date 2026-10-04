package account_stream

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// fakeEvents — фейк AccountEventsWriter (in-memory журнал).
type fakeEvents struct {
	mu        sync.Mutex
	events    []*store.AccountEvent
	snapshots []*store.AccountSnapshot
	errOnNext bool // следующий SaveEventAndSnapshot вернёт ошибку (симуляция сбоя БД)
}

func (f *fakeEvents) SaveEventAndSnapshot(_ context.Context, ev *store.AccountEvent, snap *store.AccountSnapshot) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.errOnNext {
		f.errOnNext = false
		return errors.New("db down (simulated)")
	}
	f.events = append(f.events, ev)
	f.snapshots = append(f.snapshots, snap)
	return nil
}

func (f *fakeEvents) MaxSeq(_ context.Context, _ string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var max int64
	for _, e := range f.events {
		if e.Seq > max {
			max = e.Seq
		}
	}
	return max, nil
}

func (f *fakeEvents) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.events)
}

func (f *fakeEvents) seqAt(i int) int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.events[i].Seq
}

// presetSeq подкладывает историю до seq N (для теста монотонности после рестарта, AC-HAPPY.7).
func (f *fakeEvents) presetSeq(n int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := int64(1); i <= n; i++ {
		f.events = append(f.events, &store.AccountEvent{Seq: i})
	}
}

// fakeSnapshots — фейк AccountSnapshotsReader: возвращает настраиваемый снепшот (payload последнего
// состояния для гидрированного дедупа; при потере — self-heal возвращает ребилт из события).
type fakeSnapshots struct {
	mu   sync.Mutex
	snap *store.AccountSnapshot
	err  error
}

type accountStateMetricsSpy struct {
	mu                sync.Mutex
	equity            []float64
	unrealized        []float64
	availableCash     []float64
	marginUsed        []float64
	maintenanceMargin []float64
	timestamps        []float64
	notional          map[string][]float64
	clearAvailable    int
	clearMargin       int
	clearMaintenance  int
	clearNotional     int
}

func newAccountStateMetricsSpy() *accountStateMetricsSpy {
	return &accountStateMetricsSpy{notional: make(map[string][]float64)}
}

func (s *accountStateMetricsSpy) SetEquity(v float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.equity = append(s.equity, v)
}
func (s *accountStateMetricsSpy) SetUnrealized(v float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unrealized = append(s.unrealized, v)
}
func (s *accountStateMetricsSpy) SetAvailableCash(v float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.availableCash = append(s.availableCash, v)
}
func (s *accountStateMetricsSpy) ClearAvailableCash() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clearAvailable++
}
func (s *accountStateMetricsSpy) SetMarginUsed(v float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.marginUsed = append(s.marginUsed, v)
}
func (s *accountStateMetricsSpy) ClearMarginUsed() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clearMargin++
}
func (s *accountStateMetricsSpy) SetMaintenanceMargin(v float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.maintenanceMargin = append(s.maintenanceMargin, v)
}
func (s *accountStateMetricsSpy) ClearMaintenanceMargin() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clearMaintenance++
}
func (s *accountStateMetricsSpy) SetStateTimestamp(v float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.timestamps = append(s.timestamps, v)
}
func (s *accountStateMetricsSpy) SetPositionNotional(symbol string, v float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notional[symbol] = append(s.notional[symbol], v)
}
func (s *accountStateMetricsSpy) ClearPositionNotional() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clearNotional++
}

type fakeAccountSecurities struct {
	mu     sync.Mutex
	loads  int
	err    error
	byLoad []map[string][]*store.Security
}

func (f *fakeAccountSecurities) GetSecurities(_ context.Context, supertype string) ([]*store.Security, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	load := f.loads / 2
	f.loads++
	if f.err != nil {
		return nil, f.err
	}
	if len(f.byLoad) == 0 {
		return nil, nil
	}
	if load >= len(f.byLoad) {
		load = len(f.byLoad) - 1
	}
	return f.byLoad[load][supertype], nil
}

func decimalValue(value string) decimal.Decimal {
	return decimal.RequireFromString(value)
}

func reducerWithStateMetrics(metrics *accountStateMetricsSpy) (*AccountReducer, *fakeEvents) {
	events := &fakeEvents{}
	r := NewAccountReducer("acc-test", events, &fakeSnapshots{}, WithAccountStateMetrics(metrics))
	return r, events
}

func (f *fakeSnapshots) GetLatestSnapshot(_ context.Context, _ string) (*store.AccountSnapshot, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	return f.snap, nil
}

func (f *fakeSnapshots) set(snap *store.AccountSnapshot) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.snap = snap
}

func newReducer(ev AccountEventsWriter, snap AccountSnapshotsReader) *AccountReducer {
	return NewAccountReducer("acc-test", ev, snap)
}

// TestReducer_PersistsChangedAndDedupIdentical — изменённый кадр пишет событие (AC-HAPPY.2), идентичный
// пропускается (AC-HAPPY.3); seq монотонен.
func TestReducer_PersistsChangedAndDedupIdentical(t *testing.T) {
	ctx := context.Background()
	ev := &fakeEvents{}
	r := newReducer(ev, &fakeSnapshots{})
	r.Start()
	defer r.Stop()

	r.SendAccountState(ctx, frame("1000"))
	require.Eventually(t, func() bool { return ev.count() == 1 }, time.Second, 5*time.Millisecond)
	assert.Equal(t, int64(1), ev.seqAt(0))

	r.SendAccountState(ctx, frame("1000")) // идентичный кадр — не изменение
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, 1, ev.count(), "идентичный кадр не персистится (AC-HAPPY.3)")

	r.SendAccountState(ctx, frame("1005"))
	require.Eventually(t, func() bool { return ev.count() == 2 }, time.Second, 5*time.Millisecond)
	assert.Equal(t, int64(2), ev.seqAt(1), "seq монотонен (AC-HAPPY.7)")
	// снепшот payload == событие payload (единая сериализация), seq = чекпоинт последнего события.
	ev.mu.Lock()
	snap := ev.snapshots[len(ev.snapshots)-1]
	ev.mu.Unlock()
	require.NotNil(t, snap)
	assert.Equal(t, int64(2), snap.Seq)
	assert.Equal(t, ev.seqAt(1), snap.Seq)
	assert.Equal(t, string(eventsPayloadLast(ev)), string(snap.Payload), "снепшот.payload == payload события (AC-HAPPY.4)")
}

// frameFlat — кадр флэтового счёта (позиция с quantity=0, equity/cash константы), меняется ТОЛЬКО
// current_price (котировочный шум) — модель price-jitter из дампа account_events.
func frameFlat(currentPrice string) *AccountState {
	d, _ := decimal.NewFromString(currentPrice)
	return &AccountState{
		Equity:           decimal.RequireFromString("122475.02"),
		UnrealizedProfit: decimal.Zero,
		Positions: []*Position{
			{Symbol: "CRZ6@RTSX", Quantity: decimal.Zero, AveragePrice: decimal.Zero, CurrentPrice: d},
		},
		Cash: []*Money{{Currency: "RUB", Units: 122475, Nanos: 20000000}},
	}
}

// TestReducer_PriceJitterFlatNotPersisted — на флэтовом счёте изменение только current_price не создаёт
// событий (дедуп по экономическому срезу); первое событие есть, последующие jitter-кадры игнорируются.
func TestReducer_PriceJitterFlatNotPersisted(t *testing.T) {
	ctx := context.Background()
	ev := &fakeEvents{}
	r := newReducer(ev, &fakeSnapshots{})
	r.Start()
	defer r.Stop()

	r.SendAccountState(ctx, frameFlat("12.843"))
	require.Eventually(t, func() bool { return ev.count() == 1 }, time.Second, 5*time.Millisecond)

	// jitter туда-сюда по current_price при quantity=0, equity/cash константны → событий нет.
	r.SendAccountState(ctx, frameFlat("12.844"))
	r.SendAccountState(ctx, frameFlat("12.843"))
	r.SendAccountState(ctx, frameFlat("12.845"))
	r.SendAccountState(ctx, frameFlat("12.844"))
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, 1, ev.count(), "price-jitter флэта не персистится")
}

// TestReducer_MetricsSavedAndDeduped — счётчики EventSaved/EventDeduped по счёту: изменённый кадр → saved,
// идентичный/jitter-кадр → deduped (эффективность дедупликации в метриках).
func TestReducer_MetricsSavedAndDeduped(t *testing.T) {
	ctx := context.Background()
	ev := &fakeEvents{}
	ms := &metricsSpy{}
	r := NewAccountReducer("acc-m", ev, &fakeSnapshots{}, WithMetrics(ms))
	r.Start()
	defer r.Stop()

	r.SendAccountState(ctx, frame("1000"))
	require.Eventually(t, func() bool { return ev.count() == 1 }, time.Second, 5*time.Millisecond)

	r.SendAccountState(ctx, frame("1000")) // дедуп (идентичен последнему)
	r.SendAccountState(ctx, frame("1000"))
	r.SendAccountState(ctx, frame("1005")) // изменение → saved
	r.SendAccountState(ctx, frame("1005")) // дедуп
	time.Sleep(50 * time.Millisecond)

	saved, deduped := ms.eventCounts()
	assert.Equal(t, 2, saved, "изменённые кадры сохранены")
	assert.Equal(t, 3, deduped, "идентичные кадры отброшены")
}

func eventsPayloadLast(ev *fakeEvents) []byte {
	ev.mu.Lock()
	defer ev.mu.Unlock()
	return ev.events[len(ev.events)-1].Payload
}

// TestReducer_HydratesSeqFromMaxSeqAndDedupAfterRestart — после рестарта редуктор гидрирует
// lastSeq=MAX(seq)=5 и lastState из снепшота; идентичный кадр дедуплицируется, изменённый пишется с
// seq=6 (без конфликта UNIQUE; AC-HAPPY.7).
func TestReducer_HydratesSeqFromMaxSeqAndDedupAfterRestart(t *testing.T) {
	ctx := context.Background()
	ev := &fakeEvents{}
	ev.presetSeq(5) // история до seq 5

	lastState := frame("1000")
	payload, err := lastState.Serialize()
	require.NoError(t, err)
	snaps := &fakeSnapshots{}
	snaps.set(&store.AccountSnapshot{Seq: 5, Payload: payload})

	r := newReducer(ev, snaps)
	r.Start()
	defer r.Stop()

	r.SendAccountState(ctx, frame("1000")) // идентичен гидрированному lastState → пропуск
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, 5, ev.count(), "идентичный кадр после рестарта пропускается (AC-HAPPY.7/AC-EDGE.6)")

	r.SendAccountState(ctx, frame("1200")) // изменение → seq = MAX+1 = 6
	require.Eventually(t, func() bool { return ev.count() == 6 }, time.Second, 5*time.Millisecond)
	assert.Equal(t, int64(6), ev.seqAt(5), "следующий изменённый кадр: seq=MAX+1 (AC-HAPPY.7)")
}

// TestReducer_LostSnapshotHydrationDedup — потеря снепшота, но журнал с событиями: гидрация lastState
// идёт через GetLatestSnapshot (self-heal ребилд от MAX(seq)); первый кадр, равный последнему событию,
// НЕ пишет дубль-событие (ИСПРАВЛЕНИЕ МИНОР №3, AC-EDGE.6).
func TestReducer_LostSnapshotHydrationDedup(t *testing.T) {
	ctx := context.Background()
	ev := &fakeEvents{}
	ev.presetSeq(3) // журнал с событиями до seq 3, снепшот «потерян»

	// self-heal: GetLatestSnapshot возвращает снепшот, ребилт из последнего события (payload == события seq 3).
	last := frame("500")
	payload, err := last.Serialize()
	require.NoError(t, err)
	snaps := &fakeSnapshots{}
	snaps.set(&store.AccountSnapshot{Seq: 3, Payload: payload})

	r := newReducer(ev, snaps)
	r.Start()
	defer r.Stop()

	r.SendAccountState(ctx, frame("500")) // равен последнему сохранённому → не дубль
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, 3, ev.count(), "после рестарта с потерянным снепшотом первый кадр не образует дубль-событие")
}

// TestReducer_PersistErrorDoesNotAdvance — ошибка записи откатывает/не продвигает seq: следующий
// изменённый кадр пишется с тем же seq (AC-ERR.2), стрим не падает.
func TestReducer_PersistErrorDoesNotAdvance(t *testing.T) {
	ctx := context.Background()
	ev := &fakeEvents{errOnNext: true}
	r := newReducer(ev, &fakeSnapshots{})
	r.Start()
	defer r.Stop()

	r.SendAccountState(ctx, frame("100"))
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, 0, ev.count(), "персист упал — событие не сохранено, чтение продолжается (AC-ERR.2)")

	r.SendAccountState(ctx, frame("200")) // следующий изменённый кадр повторяет seq=1
	require.Eventually(t, func() bool { return ev.count() == 1 }, time.Second, 5*time.Millisecond)
	assert.Equal(t, int64(1), ev.seqAt(0), "state не продвинут при ошибке; повтор с seq=1")
}

func TestReducer_EmitsMetricsBeforeDedupAndUsesSingleReceivedAt(t *testing.T) {
	metrics := newAccountStateMetricsSpy()
	r, events := reducerWithStateMetrics(metrics)
	st := frame("1000")

	r.process(context.Background(), st)
	r.process(context.Background(), st)

	assert.Equal(t, 1, events.count(), "второй кадр дедуплицирован только после gauge emission")
	require.Len(t, metrics.equity, 2)
	require.Len(t, metrics.timestamps, 2)
	events.mu.Lock()
	firstEvent := events.events[0]
	firstSnapshot := events.snapshots[0]
	events.mu.Unlock()
	assert.Equal(t, firstEvent.OccurredAt, firstSnapshot.CalculatedAt)
	assert.InDelta(t, float64(firstEvent.OccurredAt.UnixNano())/float64(time.Second), metrics.timestamps[0], 1e-6)
}

func TestReducer_EmitsPortfolioBranchesAsFullSlice(t *testing.T) {
	metrics := newAccountStateMetricsSpy()
	r, _ := reducerWithStateMetrics(metrics)

	r.process(context.Background(), &AccountState{
		Equity: decimalValue("100"), UnrealizedProfit: decimalValue("2"), Portfolio: PortfolioMC,
		PortfolioMC: &PortfolioMCValues{AvailableCash: decimalValue("80"), InitialMargin: decimalValue("20"), MaintenanceMargin: decimalValue("10")},
	})
	r.process(context.Background(), &AccountState{
		Equity: decimalValue("101"), UnrealizedProfit: decimalValue("3"), Portfolio: PortfolioFORTS,
		PortfolioFORTS: &PortfolioFORTSValues{AvailableCash: decimalValue("70"), MoneyReserved: decimalValue("30")},
	})
	r.process(context.Background(), &AccountState{Equity: decimalValue("102"), Portfolio: PortfolioUnset})

	assert.Equal(t, []float64{80, 70}, metrics.availableCash)
	assert.Equal(t, []float64{20, 30}, metrics.marginUsed)
	assert.Equal(t, []float64{10}, metrics.maintenanceMargin)
	assert.Equal(t, 1, metrics.clearAvailable)
	assert.Equal(t, 1, metrics.clearMargin)
	assert.Equal(t, 2, metrics.clearMaintenance, "FORTS и unset удаляют maintenance series")
	assert.Equal(t, []float64{2, 3, 0}, metrics.unrealized, "unrealized эмитится для любой ветки")
}

func TestReducer_PositionNotionalFormulasAndNormalization(t *testing.T) {
	priceStep := 10.0
	zeroStep := 0.0
	negativeStep := -1.0
	nanStep := math.NaN()
	infStep := math.Inf(1)
	tests := []struct {
		name       string
		metadata   map[string]instrumentMetadata
		positions  []*Position
		symbol     string
		want       float64
		wantAbsent bool
	}{
		{
			name:     "futures net with own prices",
			metadata: map[string]instrumentMetadata{"CRU6": {supertype: string(store.FuturesSecurityType), priceStep: &priceStep}},
			positions: []*Position{
				{Symbol: "CRU6@RTSX", Quantity: decimalValue("2"), CurrentPrice: decimalValue("100")},
				{Symbol: "CRU6@RTSX", Quantity: decimalValue("-1"), CurrentPrice: decimalValue("80")},
			},
			symbol: "CRU6", want: 12,
		},
		{
			name:      "share ignores price step",
			metadata:  map[string]instrumentMetadata{"SBER": {supertype: string(store.SharesSecurityType), priceStep: &priceStep}},
			positions: []*Position{{Symbol: "SBER@TQBR", Quantity: decimalValue("3"), CurrentPrice: decimalValue("250")}},
			symbol:    "SBER", want: 750,
		},
		{
			name:      "invalid futures step",
			metadata:  map[string]instrumentMetadata{"CRU6": {supertype: string(store.FuturesSecurityType)}},
			positions: []*Position{{Symbol: "CRU6", Quantity: decimalValue("1"), CurrentPrice: decimalValue("100")}},
			symbol:    "CRU6", wantAbsent: true,
		},
		{
			name:      "zero futures step",
			metadata:  map[string]instrumentMetadata{"CRU6": {supertype: string(store.FuturesSecurityType), priceStep: &zeroStep}},
			positions: []*Position{{Symbol: "CRU6", Quantity: decimalValue("1"), CurrentPrice: decimalValue("100")}},
			symbol:    "CRU6", wantAbsent: true,
		},
		{
			name:      "negative futures step",
			metadata:  map[string]instrumentMetadata{"CRU6": {supertype: string(store.FuturesSecurityType), priceStep: &negativeStep}},
			positions: []*Position{{Symbol: "CRU6", Quantity: decimalValue("1"), CurrentPrice: decimalValue("100")}},
			symbol:    "CRU6", wantAbsent: true,
		},
		{
			name:      "nan futures step",
			metadata:  map[string]instrumentMetadata{"CRU6": {supertype: string(store.FuturesSecurityType), priceStep: &nanStep}},
			positions: []*Position{{Symbol: "CRU6", Quantity: decimalValue("1"), CurrentPrice: decimalValue("100")}},
			symbol:    "CRU6", wantAbsent: true,
		},
		{
			name:      "infinite futures step",
			metadata:  map[string]instrumentMetadata{"CRU6": {supertype: string(store.FuturesSecurityType), priceStep: &infStep}},
			positions: []*Position{{Symbol: "CRU6", Quantity: decimalValue("1"), CurrentPrice: decimalValue("100")}},
			symbol:    "CRU6", wantAbsent: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics := newAccountStateMetricsSpy()
			r, _ := reducerWithStateMetrics(metrics)
			r.instruments = tt.metadata
			r.process(context.Background(), &AccountState{Positions: tt.positions})
			if tt.wantAbsent {
				assert.Empty(t, metrics.notional[tt.symbol])
				return
			}
			require.Len(t, metrics.notional[tt.symbol], 1)
			assert.InDelta(t, tt.want, metrics.notional[tt.symbol][0], 1e-9)
		})
	}
}

func TestReducer_PositionNotionalOrderIndependentAndStaleZero(t *testing.T) {
	metrics := newAccountStateMetricsSpy()
	r, _ := reducerWithStateMetrics(metrics)
	r.instruments["SBER"] = instrumentMetadata{supertype: string(store.SharesSecurityType)}
	positions := []*Position{
		{Symbol: "SBER", Quantity: decimalValue("2"), CurrentPrice: decimalValue("100")},
		{Symbol: "SBER", Quantity: decimalValue("-1"), CurrentPrice: decimalValue("50")},
	}
	r.process(context.Background(), &AccountState{Positions: positions})
	r.process(context.Background(), &AccountState{Positions: []*Position{positions[1], positions[0]}})
	r.process(context.Background(), &AccountState{Positions: []*Position{}})

	assert.Equal(t, []float64{150, 150, 0}, metrics.notional["SBER"])
}

func TestReducer_HydrationSeedsMetricsWithSnapshotTimestamp(t *testing.T) {
	metrics := newAccountStateMetricsSpy()
	state := &AccountState{
		Equity: decimalValue("500"), UnrealizedProfit: decimalValue("7"), Portfolio: PortfolioMC,
		PortfolioMC: &PortfolioMCValues{AvailableCash: decimalValue("400"), InitialMargin: decimalValue("100"), MaintenanceMargin: decimalValue("50")},
		Positions:   []*Position{{Symbol: "SBER@TQBR", Quantity: decimalValue("2"), CurrentPrice: decimalValue("100")}},
	}
	payload, err := state.Serialize()
	require.NoError(t, err)
	calculatedAt := time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)
	snapshots := &fakeSnapshots{snap: &store.AccountSnapshot{Payload: payload, CalculatedAt: calculatedAt}}
	r := NewAccountReducer("acc-test", &fakeEvents{}, snapshots, WithAccountStateMetrics(metrics))
	r.instruments["SBER"] = instrumentMetadata{supertype: string(store.SharesSecurityType)}

	r.hydrate(context.Background())

	assert.Equal(t, []float64{500}, metrics.equity)
	assert.Equal(t, []float64{7}, metrics.unrealized)
	assert.Equal(t, []float64{400}, metrics.availableCash)
	assert.Equal(t, []float64{100}, metrics.marginUsed)
	assert.Equal(t, []float64{50}, metrics.maintenanceMargin)
	assert.Equal(t, []float64{200}, metrics.notional["SBER"])
	assert.Equal(t, []float64{float64(calculatedAt.Unix())}, metrics.timestamps)
}

func TestReducer_LazyReloadOnceFindsNewSymbol(t *testing.T) {
	metrics := newAccountStateMetricsSpy()
	securities := &fakeAccountSecurities{byLoad: []map[string][]*store.Security{
		{},
		{string(store.SharesSecurityType): {{TradeCode: "SBER", Supertype: string(store.SharesSecurityType)}}},
	}}
	r, _ := reducerWithStateMetrics(metrics)
	r.securities = securities
	require.NoError(t, r.reloadSecurities(context.Background()))

	state := &AccountState{Positions: []*Position{{Symbol: "SBER@TQBR", Quantity: decimalValue("2"), CurrentPrice: decimalValue("100")}}}
	r.process(context.Background(), state)
	r.process(context.Background(), state)

	assert.Equal(t, []float64{200, 200}, metrics.notional["SBER"])
	assert.Equal(t, 4, securities.loads, "startup preload + ровно один lazy reload")
}

func TestReducer_UnknownDuplicateAndReloadErrorSkipNotional(t *testing.T) {
	t.Run("duplicate trade code", func(t *testing.T) {
		metrics := newAccountStateMetricsSpy()
		securities := &fakeAccountSecurities{byLoad: []map[string][]*store.Security{{
			string(store.SharesSecurityType): {
				{TradeCode: "SBER", Supertype: string(store.SharesSecurityType)},
				{TradeCode: "SBER", Supertype: string(store.SharesSecurityType)},
			},
		}}}
		r, _ := reducerWithStateMetrics(metrics)
		r.securities = securities
		require.NoError(t, r.reloadSecurities(context.Background()))
		r.process(context.Background(), &AccountState{Positions: []*Position{{Symbol: "SBER", Quantity: decimalValue("1"), CurrentPrice: decimalValue("100")}}})
		r.process(context.Background(), &AccountState{Positions: []*Position{{Symbol: "SBER", Quantity: decimalValue("1"), CurrentPrice: decimalValue("100")}}})
		assert.Empty(t, metrics.notional["SBER"])
		assert.Equal(t, 4, securities.loads, "startup preload + один lazy reload, затем negative set")
	})

	t.Run("reload error is fail open and attempted once", func(t *testing.T) {
		metrics := newAccountStateMetricsSpy()
		securities := &fakeAccountSecurities{err: errors.New("securities unavailable")}
		r, _ := reducerWithStateMetrics(metrics)
		r.securities = securities
		state := &AccountState{Positions: []*Position{{Symbol: "UNKNOWN", Quantity: decimalValue("1"), CurrentPrice: decimalValue("100")}}}
		r.process(context.Background(), state)
		r.process(context.Background(), state)
		assert.Empty(t, metrics.notional["UNKNOWN"])
		assert.Equal(t, 1, securities.loads, "ошибка на первом запросе завершает reload; повторов для symbol нет")
	})
}

func TestReducer_StopDrainsQueueCleansNotionalAndIsIdempotent(t *testing.T) {
	metrics := newAccountStateMetricsSpy()
	r, events := reducerWithStateMetrics(metrics)
	r.Start()
	r.SendAccountState(context.Background(), frame("100"))
	r.Stop()
	r.Stop()

	assert.Equal(t, 1, events.count(), "принятый до Stop кадр дренирован")
	assert.Equal(t, 2, metrics.clearNotional, "повторная cleanup безопасна")
}
