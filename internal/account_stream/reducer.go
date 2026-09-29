// reducer.go — AccountReducer: единственный владелец «текущего состояния» счёта (t-35, require 7-11,
// AC-HAPPY.2/3/7, AC-EDGE.6, AC-ERR.2). Ровно одна горутина на счёт (безопасная генерация seq, без
// гонок на lastState). При старте гидрирует состояние из БД (require 14), сохраняет ТОЛЬКО изменённые
// кадры (дедуп) в account_events и пересчитывает снепшот в той же транзакции (require 10).
//
// Гидрация (ИСПРАВЛЕНИЕ повторной верификации, МИНОР №3): lastState — через GetLatestSnapshot
// (self-heal ребилд от MAX(seq) при потере снепшота), nil только при пустом журнале; lastSeq — всегда
// MAX(seq) (0 при пустом). Это исключает дубль-событие на первом кадре после рестарта в lost-snapshot.
package account_stream

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// AccountEventsWriter — запись/чтение журнала (редуктор); реализация — store.AccountEventStore.
type AccountEventsWriter interface {
	SaveEventAndSnapshot(ctx context.Context, ev *store.AccountEvent, snap *store.AccountSnapshot) error
	MaxSeq(ctx context.Context, accountID string) (int64, error)
}

// AccountSnapshotsReader — чтение актуального снепшота (self-heal); реализация — store.AccountSnapshotStore.
type AccountSnapshotsReader interface {
	GetLatestSnapshot(ctx context.Context, accountID string) (*store.AccountSnapshot, error)
}

// AccountReducerOption — функциональная опция конструктора.
type AccountReducerOption func(*AccountReducer)

// WithTolerance — задаёт пороги детектора изменений (дефолт DefaultTolerance, require 8/constraints).
func WithTolerance(tol Tolerance) AccountReducerOption {
	return func(r *AccountReducer) { r.tol = tol }
}

// WithLogger — задаёт логгер редуктора (nil → zap.NewNop).
func WithReducerLogger(l *zap.Logger) AccountReducerOption {
	return func(r *AccountReducer) {
		if l != nil {
			r.logger = l
		}
	}
}

// WithMetrics — подключает счётчики эффективности дедупликации (EventSaved/EventDeduped по счёту);
// по умолчанию — no-op.
func WithMetrics(m AccountStreamMetrics) AccountReducerOption {
	return func(r *AccountReducer) {
		if m != nil {
			r.metrics = m
		}
	}
}

// AccountReducer — редуктор среза счёта (single-author текущего состояния, require 7). Реализует
// AccountConsumer (провайдер рассылает кадры), обрабатывает их ровно одной горутиной (run).
type AccountReducer struct {
	accountID string
	events    AccountEventsWriter
	snapshots AccountSnapshotsReader
	tol       Tolerance
	logger    *zap.Logger
	metrics   AccountStreamMetrics

	ctx    context.Context
	cancel context.CancelFunc
	queue  chan *AccountState
	wg     sync.WaitGroup

	mu        sync.Mutex
	lastState *AccountState // последнее сохранённое состояние (для дедупа)
	lastSeq   int64         // последний сохранённый seq (генерация seq в редукторе, SQL не используется)
}

// NewAccountReducer создаёт редуктор счёта. accountID — FINAM_ACCOUNT_ID (атрибуция журнала).
func NewAccountReducer(accountID string, events AccountEventsWriter, snapshots AccountSnapshotsReader, opts ...AccountReducerOption) *AccountReducer {
	ctx, cancel := context.WithCancel(context.Background())
	r := &AccountReducer{
		accountID: accountID,
		events:    events,
		snapshots: snapshots,
		tol:       DefaultTolerance(),
		logger:    zap.NewNop(),
		metrics:   nopAccountStreamMetrics{},
		ctx:       ctx,
		cancel:    cancel,
		queue:     make(chan *AccountState, 100),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// SendAccountState — приём кадра от провайдера (AccountConsumer): ставит в очередь воркера.
// Не блокирует провайдера при медленном персисте (буфер 100); при остановке — кадр отбрасывается.
func (r *AccountReducer) SendAccountState(_ context.Context, st *AccountState) {
	select {
	case r.queue <- st:
	case <-r.ctx.Done():
	}
}

// Start запускает единственную горутину обработки (после гидрации состояния из БД).
func (r *AccountReducer) Start() {
	r.wg.Add(1)
	go r.run()
}

// Stop останавливает воркер и дожидается его завершения.
func (r *AccountReducer) Stop() {
	r.cancel()
	r.wg.Wait()
}

// run — ровно одна горутина на счёт (require 7): гидрация при старте, затем обработка кадров.
func (r *AccountReducer) run() {
	defer r.wg.Done()
	r.hydrate(r.ctx)
	for {
		select {
		case <-r.ctx.Done():
			return
		case st := <-r.queue:
			r.process(r.ctx, st)
		}
	}
}

// hydrate — восстановление lastSeq/lastState из БД БЕЗ вызовов к брокеру (require 14).
// lastState — через GetLatestSnapshot (self-heal, nil только при пустом журнале); lastSeq — MAX(seq).
func (r *AccountReducer) hydrate(ctx context.Context) {
	snap, err := r.snapshots.GetLatestSnapshot(ctx, r.accountID)
	switch {
	case err != nil:
		r.logger.Error("не удалось гидратировать снепшот счёта; дедуп от последнего события неактивен",
			zap.String("account", r.accountID), zap.Error(err))
	case snap != nil:
		if st, derr := Deserialize(snap.Payload); derr == nil {
			r.mu.Lock()
			r.lastState = st
			r.mu.Unlock()
		} else {
			r.logger.Warn("не удалось распарсить payload снепшота; дедуп от последнего события неактивен",
				zap.String("account", r.accountID), zap.Error(derr))
		}
	}

	seq, err := r.events.MaxSeq(ctx, r.accountID)
	if err != nil {
		r.logger.Error("не удалось получить MAX(seq); seq начнётся с 1",
			zap.String("account", r.accountID), zap.Error(err))
		seq = 0
	}
	r.mu.Lock()
	r.lastSeq = seq
	r.mu.Unlock()
	r.logger.Info("редуктор счёта гидрирован", zap.String("account", r.accountID), zap.Int64("last_seq", seq))
}

// process — обработка одного кадра: дедуп, при изменении — сохранение event+snapshot одной транзакцией.
func (r *AccountReducer) process(ctx context.Context, st *AccountState) {
	r.mu.Lock()
	lastState := r.lastState
	lastSeq := r.lastSeq
	r.mu.Unlock()

	// Дедуп: идентичный кадр не персистим (AC-HAPPY.3/AC-EDGE.6). Никаких гонок — один воркер.
	if lastState != nil && !lastState.Changed(st, r.tol) {
		r.metrics.EventDeduped(r.accountID)
		return
	}

	seq := lastSeq + 1
	occurredAt := time.Now().UTC() // proto времени среза не даёт; ставится в reducer (require 12)
	payload, err := st.Serialize()
	if err != nil {
		r.logger.Error("не удалось сериализовать срез счёта; кадр пропущен", zv(err), zap.String("account", r.accountID))
		return
	}

	ev := &store.AccountEvent{
		AccountID:  r.accountID,
		Seq:        seq,
		OccurredAt: occurredAt,
		Payload:    payload,
	}
	snap := &store.AccountSnapshot{
		Seq:              seq,
		Equity:           st.Equity,
		UnrealizedProfit: st.UnrealizedProfit,
		Payload:          payload, // единая сериализация (снепшот == payload события)
		CalculatedAt:     occurredAt,
	}
	if err := r.events.SaveEventAndSnapshot(ctx, ev, snap); err != nil {
		// AC-ERR.2: ошибка персиста не роняет стрим; состояние НЕ продвигаем (следующий изменённый кадр
		// повторит тот же seq — без разрыва монотонности).
		r.logger.Error("не удалось сохранить событие счёта; состояние не продвинуто",
			zv(err), zap.String("account", r.accountID), zap.Int64("seq", seq))
		return
	}

	r.mu.Lock()
	r.lastSeq = seq
	r.lastState = st
	r.mu.Unlock()
	r.metrics.EventSaved(r.accountID)
}

// zv — сокращение zap-ошибки.
func zv(err error) zap.Field { return zap.Error(err) }
