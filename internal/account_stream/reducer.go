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
	"errors"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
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

// AccountStateMetrics — бизнес-gauge среза счёта. Транспортные AccountStreamMetrics намеренно
// не расширяются: lifecycle потока и состояние счёта остаются разными контрактами.
type AccountStateMetrics interface {
	SetEquity(value float64)
	SetUnrealized(value float64)
	SetAvailableCash(value float64)
	ClearAvailableCash()
	SetMarginUsed(value float64)
	ClearMarginUsed()
	SetMaintenanceMargin(value float64)
	ClearMaintenanceMargin()
	SetStateTimestamp(timestampSeconds float64)
	SetPositionNotional(symbol string, value float64)
	ClearPositionNotional()
}

type nopAccountStateMetrics struct{}

func (nopAccountStateMetrics) SetEquity(float64)                   {}
func (nopAccountStateMetrics) SetUnrealized(float64)               {}
func (nopAccountStateMetrics) SetAvailableCash(float64)            {}
func (nopAccountStateMetrics) ClearAvailableCash()                 {}
func (nopAccountStateMetrics) SetMarginUsed(float64)               {}
func (nopAccountStateMetrics) ClearMarginUsed()                    {}
func (nopAccountStateMetrics) SetMaintenanceMargin(float64)        {}
func (nopAccountStateMetrics) ClearMaintenanceMargin()             {}
func (nopAccountStateMetrics) SetStateTimestamp(float64)           {}
func (nopAccountStateMetrics) SetPositionNotional(string, float64) {}
func (nopAccountStateMetrics) ClearPositionNotional()              {}

// AccountSecuritiesReader — минимальный store-контракт для preload/reload instrument metadata.
type AccountSecuritiesReader interface {
	GetSecurities(ctx context.Context, supertype string) ([]*store.Security, error)
}

type instrumentMetadata struct {
	supertype string
	priceStep *float64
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

// WithAccountStateMetrics подключает account-level gauges; по умолчанию используется no-op.
func WithAccountStateMetrics(m AccountStateMetrics) AccountReducerOption {
	return func(r *AccountReducer) {
		if m != nil {
			r.stateMetrics = m
		}
	}
}

// WithAccountSecurities подключает источник instrument metadata для расчёта notional.
func WithAccountSecurities(securities AccountSecuritiesReader) AccountReducerOption {
	return func(r *AccountReducer) { r.securities = securities }
}

// AccountReducer — редуктор среза счёта (single-author текущего состояния, require 7). Реализует
// AccountConsumer (провайдер рассылает кадры), обрабатывает их ровно одной горутиной (run).
type AccountReducer struct {
	accountID    string
	events       AccountEventsWriter
	snapshots    AccountSnapshotsReader
	tol          Tolerance
	logger       *zap.Logger
	metrics      AccountStreamMetrics
	stateMetrics AccountStateMetrics
	securities   AccountSecuritiesReader

	instruments     map[string]instrumentMetadata
	reloadAttempted map[string]struct{}
	warnedSymbols   map[string]struct{}
	liveNotional    map[string]struct{}

	ctx    context.Context
	cancel context.CancelFunc
	queue  chan *AccountFrame
	wg     sync.WaitGroup

	generationMu    sync.RWMutex
	mu              sync.Mutex
	lastState       *AccountState // последнее сохранённое состояние (для дедупа)
	lastSeq         int64         // последний сохранённый seq (генерация seq в редукторе, SQL не используется)
	version         uint64
	identity        GenerationIdentity
	currentIdentity GenerationIdentity
	receivedAt      time.Time
	applyAt         time.Time
	fresh           bool
}

// NewAccountReducer создаёт редуктор счёта. accountID — FINAM_ACCOUNT_ID (атрибуция журнала).
func NewAccountReducer(accountID string, events AccountEventsWriter, snapshots AccountSnapshotsReader, opts ...AccountReducerOption) *AccountReducer {
	ctx, cancel := context.WithCancel(context.Background())
	r := &AccountReducer{
		accountID:       accountID,
		events:          events,
		snapshots:       snapshots,
		tol:             DefaultTolerance(),
		logger:          zap.NewNop(),
		metrics:         nopAccountStreamMetrics{},
		stateMetrics:    nopAccountStateMetrics{},
		instruments:     make(map[string]instrumentMetadata),
		reloadAttempted: make(map[string]struct{}),
		warnedSymbols:   make(map[string]struct{}),
		liveNotional:    make(map[string]struct{}),
		ctx:             ctx,
		cancel:          cancel,
		queue:           make(chan *AccountFrame, 100),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// SendAccountState — приём кадра от провайдера (AccountConsumer): ставит в очередь воркера.
// Не блокирует провайдера при медленном персисте (буфер 100); при остановке — кадр отбрасывается.
func (r *AccountReducer) SendAccountState(_ context.Context, st *AccountState) {
	r.SendAccountFrame(context.Background(), newAccountFrame(st))
}

// SendAccountFrame принимает неизменяемый envelope и ждёт место в очереди или отмену.
func (r *AccountReducer) SendAccountFrame(ctx context.Context, frame *AccountFrame) {
	if frame == nil {
		return
	}
	select {
	case r.queue <- frame:
	case <-ctx.Done():
	case <-r.ctx.Done():
	}
}

// ApplyAccountFrame ждёт завершения reducer apply, в том числе dedup; отмена до ack не даёт freshness.
func (r *AccountReducer) ApplyAccountFrame(ctx context.Context, frame *AccountFrame) (ApplyOutcome, error) {
	if frame == nil {
		return ApplyRejected, errors.New("nil account frame")
	}
	frame.ctx = ctx
	frame.ack = make(chan ApplyOutcome, 1)
	select {
	case r.queue <- frame:
	case <-ctx.Done():
		return ApplyRejected, ctx.Err()
	case <-r.ctx.Done():
		return ApplyRejected, context.Canceled
	}
	select {
	case outcome := <-frame.ack:
		if outcome == ApplyRejected {
			return outcome, errors.New("account frame was not applied")
		}
		return outcome, nil
	case <-ctx.Done():
		return ApplyRejected, ctx.Err()
	case <-r.ctx.Done():
		return ApplyRejected, context.Canceled
	}
}

// AccountRead — coherent immutable view канонического состояния и его freshness evidence.
type AccountRead struct {
	AccountID             string
	State                 *AccountState
	Identity              GenerationIdentity
	CurrentIdentity       GenerationIdentity
	Version               uint64
	ReceivedAt, AppliedAt time.Time
	Fresh                 bool
}

func (r *AccountReducer) ReadAccountState() AccountRead {
	r.mu.Lock()
	defer r.mu.Unlock()
	return AccountRead{AccountID: r.accountID, State: cloneAccountState(r.lastState), Identity: r.identity, CurrentIdentity: r.currentIdentity, Version: r.version, ReceivedAt: r.receivedAt, AppliedAt: r.applyAt, Fresh: r.fresh}
}

// SetGenerationIdentity обновляет активную identity от владельца t-41.
func (r *AccountReducer) SetGenerationIdentity(identity GenerationIdentity) {
	r.generationMu.Lock()
	defer r.generationMu.Unlock()
	r.mu.Lock()
	r.currentIdentity = identity
	r.fresh = false
	r.mu.Unlock()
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
	r.stateMetrics.ClearPositionNotional()
}

// run — ровно одна горутина на счёт (require 7): гидрация при старте, затем обработка кадров.
func (r *AccountReducer) run() {
	defer r.wg.Done()
	if err := r.reloadSecurities(r.ctx); err != nil {
		r.logger.Warn("не удалось загрузить metadata инструментов; notional работает fail-open",
			zap.String("account", r.accountID), zap.Error(err))
	}
	r.hydrate(r.ctx)
	for {
		select {
		case <-r.ctx.Done():
			// Provider должен быть остановлен первым. Незавершённые кадры при отмене не подтверждаем.
			for {
				select {
				case frame := <-r.queue:
					if frame != nil {
						if frame.ack != nil {
							frame.ack <- ApplyRejected
						} else {
							r.processFrame(context.Background(), frame)
						}
					}
				default:
					return
				}
			}
		case frame := <-r.queue:
			if r.ctx.Err() != nil && frame != nil && frame.ack == nil {
				r.processFrame(context.Background(), frame)
			} else {
				r.processFrame(r.ctx, frame)
			}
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
			r.emitStateMetrics(ctx, st, snap.CalculatedAt)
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
	r.version = uint64(seq)
	r.mu.Unlock()
	r.logger.Info("редуктор счёта гидрирован", zap.String("account", r.accountID), zap.Int64("last_seq", seq))
}

// process — обработка одного кадра: дедуп, при изменении — сохранение event+snapshot одной транзакцией.
func (r *AccountReducer) process(ctx context.Context, st *AccountState) {
	r.processFrame(ctx, newAccountFrame(st))
}

func (r *AccountReducer) processFrame(ctx context.Context, frame *AccountFrame) {
	if frame == nil {
		return
	}
	if frame.ctx != nil {
		ctx = frame.ctx
	}
	if err := ctx.Err(); err != nil {
		if frame.ack != nil {
			frame.ack <- ApplyRejected
		}
		return
	}
	r.generationMu.RLock()
	defer r.generationMu.RUnlock()
	st := frame.State
	receivedAt := frame.ReceivedAt
	if receivedAt.IsZero() {
		receivedAt = time.Now().UTC()
	}
	if st == nil {
		st = &AccountState{}
	}
	r.mu.Lock()
	currentIdentity := r.currentIdentity
	r.mu.Unlock()
	if frame.Identity != currentIdentity {
		if frame.ack != nil {
			frame.ack <- ApplyRejected
		}
		return
	}
	// Account gauges отражают каждый доставленный кадр, включая дедуплицированный.
	r.emitStateMetrics(ctx, st, receivedAt)

	r.mu.Lock()
	lastState := r.lastState
	lastSeq := r.lastSeq
	r.mu.Unlock()

	// Дедуп: идентичный кадр не персистим (AC-HAPPY.3/AC-EDGE.6). Никаких гонок — один воркер.
	if lastState != nil && !lastState.Changed(st, r.tol) {
		r.metrics.EventDeduped(r.accountID)
		r.mu.Lock()
		r.identity = frame.Identity
		r.receivedAt = receivedAt
		r.applyAt = time.Now().UTC()
		r.fresh = true
		r.mu.Unlock()
		if frame.ack != nil {
			frame.ack <- ApplyDeduplicated
		}
		return
	}

	seq := lastSeq + 1
	payload, err := st.Serialize()
	if err != nil {
		r.logger.Error("не удалось сериализовать срез счёта; кадр пропущен", zv(err), zap.String("account", r.accountID))
		if frame.ack != nil {
			frame.ack <- ApplyRejected
		}
		return
	}

	ev := &store.AccountEvent{
		AccountID:  r.accountID,
		Seq:        seq,
		OccurredAt: receivedAt,
		Payload:    payload,
	}
	snap := &store.AccountSnapshot{
		Seq:              seq,
		Equity:           st.Equity,
		UnrealizedProfit: st.UnrealizedProfit,
		Payload:          payload, // единая сериализация (снепшот == payload события)
		CalculatedAt:     receivedAt,
	}
	if err := r.events.SaveEventAndSnapshot(ctx, ev, snap); err != nil {
		// AC-ERR.2: ошибка персиста не роняет стрим; состояние НЕ продвигаем (следующий изменённый кадр
		// повторит тот же seq — без разрыва монотонности).
		r.logger.Error("не удалось сохранить событие счёта; состояние не продвинуто",
			zv(err), zap.String("account", r.accountID), zap.Int64("seq", seq))
		if frame.ack != nil {
			frame.ack <- ApplyRejected
		}
		return
	}

	r.metrics.EventSaved(r.accountID)
	r.mu.Lock()
	r.lastSeq = seq
	r.lastState = cloneAccountState(st)
	r.version = uint64(seq)
	r.identity = frame.Identity
	r.receivedAt = receivedAt
	r.applyAt = time.Now().UTC()
	r.fresh = true
	r.mu.Unlock()
	if frame.ack != nil {
		frame.ack <- ApplyPersisted
	}
}

func (r *AccountReducer) emitStateMetrics(ctx context.Context, st *AccountState, stateTime time.Time) {
	r.stateMetrics.SetEquity(st.Equity.InexactFloat64())
	r.stateMetrics.SetUnrealized(st.UnrealizedProfit.InexactFloat64())
	r.stateMetrics.SetStateTimestamp(float64(stateTime.UnixNano()) / float64(time.Second))

	switch st.Portfolio {
	case PortfolioMC:
		if st.PortfolioMC != nil {
			r.stateMetrics.SetAvailableCash(st.PortfolioMC.AvailableCash.InexactFloat64())
			r.stateMetrics.SetMarginUsed(st.PortfolioMC.InitialMargin.InexactFloat64())
			r.stateMetrics.SetMaintenanceMargin(st.PortfolioMC.MaintenanceMargin.InexactFloat64())
		} else {
			r.clearBranchMetrics()
		}
	case PortfolioFORTS:
		if st.PortfolioFORTS != nil {
			r.stateMetrics.SetAvailableCash(st.PortfolioFORTS.AvailableCash.InexactFloat64())
			r.stateMetrics.SetMarginUsed(st.PortfolioFORTS.MoneyReserved.InexactFloat64())
			r.stateMetrics.ClearMaintenanceMargin()
		} else {
			r.clearBranchMetrics()
		}
	default:
		r.clearBranchMetrics()
	}

	r.emitPositionNotional(ctx, st.Positions)
}

func (r *AccountReducer) clearBranchMetrics() {
	r.stateMetrics.ClearAvailableCash()
	r.stateMetrics.ClearMarginUsed()
	r.stateMetrics.ClearMaintenanceMargin()
}

func (r *AccountReducer) emitPositionNotional(ctx context.Context, positions []*Position) {
	values := make(map[string]decimal.Decimal)
	invalid := make(map[string]struct{})
	for _, position := range positions {
		if position == nil {
			continue
		}
		symbol := normalizeAccountSymbol(position.Symbol)
		if symbol == "" {
			continue
		}
		meta, ok := r.instrumentForSymbol(ctx, symbol)
		if !ok {
			invalid[symbol] = struct{}{}
			delete(values, symbol)
			continue
		}

		contribution := position.Quantity.Mul(position.CurrentPrice)
		if meta.supertype == string(store.FuturesSecurityType) {
			if !validPriceStep(meta.priceStep) {
				invalid[symbol] = struct{}{}
				delete(values, symbol)
				r.warnSymbolOnce(symbol, "некорректный price_step; notional фьючерса пропущен")
				continue
			}
			contribution = contribution.Div(decimal.NewFromFloat(*meta.priceStep))
		}
		if _, bad := invalid[symbol]; !bad {
			values[symbol] = values[symbol].Add(contribution)
		}
	}

	nextLive := make(map[string]struct{}, len(values))
	for symbol, value := range values {
		r.stateMetrics.SetPositionNotional(symbol, value.Abs().InexactFloat64())
		nextLive[symbol] = struct{}{}
	}
	for symbol := range r.liveNotional {
		if _, ok := nextLive[symbol]; !ok {
			r.stateMetrics.SetPositionNotional(symbol, 0)
		}
	}
	r.liveNotional = nextLive
}

func (r *AccountReducer) instrumentForSymbol(ctx context.Context, symbol string) (instrumentMetadata, bool) {
	if meta, ok := r.instruments[symbol]; ok {
		return meta, true
	}
	if _, attempted := r.reloadAttempted[symbol]; attempted {
		return instrumentMetadata{}, false
	}
	r.reloadAttempted[symbol] = struct{}{}
	if err := r.reloadSecurities(ctx); err != nil {
		r.warnSymbolOnce(symbol, "lazy reload securities завершился ошибкой; notional пропущен", zap.Error(err))
		return instrumentMetadata{}, false
	}
	if meta, ok := r.instruments[symbol]; ok {
		return meta, true
	}
	r.warnSymbolOnce(symbol, "инструмент отсутствует в securities; notional пропущен")
	return instrumentMetadata{}, false
}

func (r *AccountReducer) reloadSecurities(ctx context.Context) error {
	if r.securities == nil {
		return nil
	}
	all := make([]*store.Security, 0)
	for _, supertype := range []store.SecurityType{store.FuturesSecurityType, store.SharesSecurityType} {
		securities, err := r.securities.GetSecurities(ctx, string(supertype))
		if err != nil {
			return err
		}
		all = append(all, securities...)
	}

	next := make(map[string]instrumentMetadata, len(all))
	duplicates := make(map[string]struct{})
	for _, security := range all {
		if security == nil {
			continue
		}
		symbol := normalizeAccountSymbol(security.TradeCode)
		if symbol == "" {
			continue
		}
		if _, exists := next[symbol]; exists {
			duplicates[symbol] = struct{}{}
			delete(next, symbol)
			continue
		}
		if _, duplicate := duplicates[symbol]; duplicate {
			continue
		}
		next[symbol] = instrumentMetadata{supertype: security.Supertype, priceStep: security.PriceStep}
	}
	for symbol := range duplicates {
		r.warnSymbolOnce(symbol, "неоднозначный trade_code исключён из securities map")
	}
	r.instruments = next
	return nil
}

func (r *AccountReducer) warnSymbolOnce(symbol, message string, fields ...zap.Field) {
	if _, warned := r.warnedSymbols[symbol]; warned {
		return
	}
	r.warnedSymbols[symbol] = struct{}{}
	fields = append([]zap.Field{zap.String("account", r.accountID), zap.String("symbol", symbol)}, fields...)
	r.logger.Warn(message, fields...)
}

func normalizeAccountSymbol(symbol string) string {
	if index := strings.IndexByte(symbol, '@'); index >= 0 {
		return symbol[:index]
	}
	return symbol
}

func validPriceStep(priceStep *float64) bool {
	return priceStep != nil && !math.IsNaN(*priceStep) && !math.IsInf(*priceStep, 0) && *priceStep > 0
}

// zv — сокращение zap-ошибки.
func zv(err error) zap.Field { return zap.Error(err) }
