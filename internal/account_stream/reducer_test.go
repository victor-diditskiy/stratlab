package account_stream

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/shopspring/decimal"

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
