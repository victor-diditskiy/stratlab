// coordinator.go — generation/provenance coordinator source passes (t-53, phase-2 task-2.2;
// REQ-017–020, CON-011). При старте каждого прохода источника (live-сессия стрима, catch-up-проход,
// replay) coordinator выпускает новый account-scoped generation_id (uuid) и записывает pass в durable
// реестр finam_raw_source_passes (outcome=running); по завершении проход фиксирует outcome
// (completed/failed) идемпотентно. Фиксация персистентна — логи не единственный носитель (REQ-019).
//
// Границы (CON-011): generation_id — отдельное per-pass понятие provenance, независимое от поколений
// координатора account catch-up (RECON-REQ-005/006); отказ записи в реестр или падение процесса между
// проходом и фиксацией — диагностическая деградация: проход продолжается, effects/outcome не меняются,
// durable raw intake не ослабляется. Legacy policy (REQ-020): pass без generation создаётся только
// явным BeginLegacyPass; coordinator никогда не выдумывает идентификатор; факты такого прохода
// хранятся с NULL generation и не доказывают coverage. Overlapping generations наблюдаемы в реестре
// (AC-EDGE-007/008): ротация live-сессии завершает прежний pass как failed и открывает новый.
package raw_intake

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// SourcePassStore — узкий интерфейс потребителя durable реестра source passes (phase-1 task-1.1).
// Реализация — *store.RawSourcePassStore.
type SourcePassStore interface {
	InsertSourcePass(ctx context.Context, pass *store.RawSourcePass) error
	FinishSourcePass(ctx context.Context, accountID string, passID int64, outcome store.RawPassOutcome, finishedAt time.Time) error
}

// Coordinator — выпускает generation_id и ведёт durable реестр source passes (REQ-019).
type Coordinator struct {
	passes SourcePassStore
	logger *zap.Logger
}

// NewCoordinator создаёт coordinator provenance-проходов. logger необязателен (nil → nop).
func NewCoordinator(passes SourcePassStore, logger *zap.Logger) *Coordinator {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Coordinator{passes: passes, logger: logger}
}

// BeginPass открывает проход источника: новый generation_id (uuid) + durable запись outcome=running
// (REQ-019). Отказ записи в реестр — диагностическая деградация (CON-011): возвращается pass без
// durable записи (registryID=0), проход продолжается, effects/outcome не меняются.
func (c *Coordinator) BeginPass(ctx context.Context, accountID string, sourceKind store.RawSourceKind) *Pass {
	gen := uuidNew()
	return c.begin(ctx, accountID, sourceKind, &gen)
}

// BeginLegacyPass — явно заданная compatibility policy для прохода без generation (REQ-020):
// generation остаётся NULL, coordinator не выдумывает идентификатор; факты такого прохода
// помечаются отсутствующим provenance и не доказывают live/catch-up/replay coverage.
func (c *Coordinator) BeginLegacyPass(ctx context.Context, accountID string, sourceKind store.RawSourceKind) *Pass {
	return c.begin(ctx, accountID, sourceKind, nil)
}

func (c *Coordinator) begin(ctx context.Context, accountID string, sourceKind store.RawSourceKind, generationID *string) *Pass {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	p := &Pass{accountID: accountID, sourceKind: sourceKind, generationID: generationID, coord: c}
	rec := &store.RawSourcePass{AccountID: accountID, SourceKind: sourceKind, GenerationID: generationID, Outcome: store.RawPassRunning}
	if err := c.passes.InsertSourcePass(ctx, rec); err != nil {
		// CON-011: отказ записи реестра — диагностическая деградация; проход продолжается.
		c.logger.Warn("source pass registry write failed; pass continues (diagnostic degradation)",
			zap.String("stage", "raw_intake"), zap.String("account", accountID),
			zap.String("source_kind", string(sourceKind)), zap.Error(err))
		return p
	}
	p.registryID = rec.ID
	c.logger.Info("source pass started",
		zap.String("stage", "raw_intake"), zap.String("account", accountID),
		zap.String("source_kind", string(sourceKind)), generationIDField(generationID),
		zap.Int64("pass_id", rec.ID), zap.String("outcome", string(store.RawPassRunning)))
	return p
}

// Pass — активный source pass с фиксированным provenance (source_kind, generation_id). Все intake
// вызовы прохода несут provenance pass'а (REQ-017); Finish фиксирует outcome в durable реестре.
type Pass struct {
	registryID   int64 // 0 — durable записи нет (отказ реестра, деградация CON-011)
	accountID    string
	sourceKind   store.RawSourceKind
	generationID *string // nil — legacy pass без generation (REQ-020)
	coord        *Coordinator
	finishOnce   sync.Once
}

// SourceKind возвращает source_kind прохода (live/catch-up/replay, REQ-017).
func (p *Pass) SourceKind() store.RawSourceKind { return p.sourceKind }

// GenerationID возвращает generation_id прохода; nil — legacy pass без generation (REQ-020).
func (p *Pass) GenerationID() *string { return p.generationID }

// Finish фиксирует исход завершённого прохода в durable реестре (REQ-019): completed/failed.
// Идемпотентно (первый вызов wins; повторный — no-op, в т.ч. после ротации live-сессии). Отказ
// записи — диагностическая деградация (CON-011): логируется, effects прохода не меняются.
func (p *Pass) Finish(ctx context.Context, outcome store.RawPassOutcome) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	p.finishOnce.Do(func() {
		if p.registryID == 0 {
			// Реестр недоступен с начала прохода — фиксировать некуда (деградация уже залогирована).
			return
		}
		if err := p.coord.passes.FinishSourcePass(ctx, p.accountID, p.registryID, outcome, time.Now().UTC()); err != nil {
			p.coord.logger.Warn("source pass finish registry write failed (diagnostic degradation)",
				zap.String("stage", "raw_intake"), zap.String("account", p.accountID),
				zap.String("source_kind", string(p.sourceKind)), generationIDField(p.generationID),
				zap.Int64("pass_id", p.registryID), zap.String("outcome", string(outcome)), zap.Error(err))
			return
		}
		p.coord.logger.Info("source pass finished",
			zap.String("stage", "raw_intake"), zap.String("account", p.accountID),
			zap.String("source_kind", string(p.sourceKind)), generationIDField(p.generationID),
			zap.Int64("pass_id", p.registryID), zap.String("outcome", string(outcome)))
	})
}

// IntakeScope — provenance-зафиксированный скоуп одного прохода: intake фактов с (source_kind,
// generation_id) pass'а и финализация pass'а. Потребители (position/order_stream) зависят от
// интерфейса, реализация — *PassScope.
type IntakeScope interface {
	// Intake сохраняет факт с provenance pass'а; ошибку возвращает вызывающему проходу
	// (per-fact error isolation — REQ-006). Robot-эффектов нет (CON-003).
	Intake(ctx context.Context, accountID string, ev *events.TradeEvent) error
	// Finish фиксирует исход прохода (REQ-019); идемпотентно.
	Finish(ctx context.Context, outcome store.RawPassOutcome)
}

// PassScope — реализация IntakeScope поверх Service+Pass.
type PassScope struct {
	svc  *Service
	pass *Pass
}

// Intake сохраняет факт с provenance pass'а (REQ-017). Per-fact error isolation остаётся за
// вызывающим проходом (REQ-006); robot-эффектов нет (CON-003).
func (s *PassScope) Intake(ctx context.Context, accountID string, ev *events.TradeEvent) error {
	_, err := s.svc.Intake(ctx, accountID, ev, s.pass.SourceKind(), s.pass.GenerationID())
	return err
}

// Finish фиксирует исход прохода в durable реестре (REQ-019, CON-011).
func (s *PassScope) Finish(ctx context.Context, outcome store.RawPassOutcome) {
	s.pass.Finish(ctx, outcome)
}

// LivePassKeeper — текущий live-проход на счёт с ротацией по live-сессиям стрима (CON-011:
// generation per pass/reconnect). Каждая сессия (Start / успешный reconnect) — новый pass с новым
// generation_id; прежний незавершённый pass завершается как failed (стрим потерян). Реализует
// order_stream.TradeLivePassObserver структурно (без импорта order_stream).
type LivePassKeeper struct {
	coord   *Coordinator
	mu      sync.Mutex
	current map[string]*Pass
}

// NewLivePassKeeper создаёт keeper текущих live-проходов.
func NewLivePassKeeper(coord *Coordinator) *LivePassKeeper {
	return &LivePassKeeper{coord: coord, current: map[string]*Pass{}}
}

// BeginLivePass открывает новую live-сессию счёта: прежний незавершённый pass завершается failed,
// новый получает свежий generation_id (CON-011).
func (k *LivePassKeeper) BeginLivePass(ctx context.Context, accountID string) *Pass {
	k.mu.Lock()
	old := k.current[accountID]
	k.mu.Unlock()
	if old != nil {
		old.Finish(context.WithoutCancel(ctx), store.RawPassFailed)
	}
	p := k.coord.BeginPass(ctx, accountID, store.RawSourceKindLive)
	k.mu.Lock()
	k.current[accountID] = p
	k.mu.Unlock()
	return p
}

// CurrentOrBegin возвращает текущий live-pass счёта. При отсутствии (наблюдатель live-сессий ещё не
// провязан, DI — task-4.2) pass открывается лениво: durable intake живых фактов не пропускается и
// не помечается отсутствующим provenance (REQ-020 применяется только к явной legacy policy).
func (k *LivePassKeeper) CurrentOrBegin(ctx context.Context, accountID string) *Pass {
	k.mu.Lock()
	p := k.current[accountID]
	k.mu.Unlock()
	if p != nil {
		return p
	}
	return k.BeginLivePass(ctx, accountID)
}

// FinishCurrent завершает текущий live-pass счёта (штатная остановка стрима / исчерпание reconnect).
func (k *LivePassKeeper) FinishCurrent(accountID string, outcome store.RawPassOutcome) {
	k.mu.Lock()
	p := k.current[accountID]
	delete(k.current, accountID)
	k.mu.Unlock()
	if p != nil {
		p.Finish(context.Background(), outcome)
	}
}

// OnLiveSessionStart — реализация order_stream.TradeLivePassObserver: старт live-сессии (Start или
// успешный reconnect) — новый source pass.
func (k *LivePassKeeper) OnLiveSessionStart(ctx context.Context, accountID string) {
	k.BeginLivePass(ctx, accountID)
}

// OnLiveSessionEnd — реализация order_stream.TradeLivePassObserver: конец live-сессии (штатная
// остановка → completed; исчерпание reconnect → failed).
func (k *LivePassKeeper) OnLiveSessionEnd(accountID string, outcome store.RawPassOutcome) {
	k.FinishCurrent(accountID, outcome)
}

// Gateway — intake-шлюз торгового пути (t-53 phase-2): связывает Service (task-2.1) и Coordinator
// (task-2.2). DI (task-4.2) провязывает один Gateway одновременно как position.rawIntakeGateway /
// order_stream.TradeRawIntake (IntakeLive) и order_stream.TradeLivePassObserver (OnLiveSession*).
type Gateway struct {
	svc   *Service
	coord *Coordinator
	live  *LivePassKeeper
}

// NewGateway создаёт intake-шлюз поверх service и coordinator.
func NewGateway(svc *Service, coord *Coordinator) *Gateway {
	return &Gateway{svc: svc, coord: coord, live: NewLivePassKeeper(coord)}
}

// OpenPass открывает проход источника (catch-up/replay): pass с новым generation_id фиксируется в
// durable реестре (REQ-019). Возвращает скоуп с фиксированным provenance; никогда не nil (CON-011:
// отказ реестра — деградация, durable intake продолжается).
func (g *Gateway) OpenPass(ctx context.Context, accountID string, sourceKind store.RawSourceKind) IntakeScope {
	return &PassScope{svc: g.svc, pass: g.coord.BeginPass(ctx, accountID, sourceKind)}
}

// OpenLegacyPass — явно заданная compatibility policy для фактов без generation (REQ-020):
// generation остаётся NULL; такие факты не доказывают coverage.
func (g *Gateway) OpenLegacyPass(ctx context.Context, accountID string, sourceKind store.RawSourceKind) IntakeScope {
	return &PassScope{svc: g.svc, pass: g.coord.BeginLegacyPass(ctx, accountID, sourceKind)}
}

// IntakeLive — live-срез шлюза (order_stream.TradeRawIntake): intake факта с provenance текущей
// live-сессии счёта (source_kind=live, generation pass'а; ротация сессий — у наблюдателя провайдера).
func (g *Gateway) IntakeLive(ctx context.Context, ev *events.TradeEvent) error {
	if ev == nil {
		return nil
	}
	if ev.SourcePass == nil {
		// Совместимость старого delivery: отсутствующую source generation не выдумываем.
		pass := g.coord.BeginLegacyPass(ctx, ev.AccountID, store.RawSourceKindLive)
		_, err := g.svc.Intake(ctx, ev.AccountID, ev, store.RawSourceKindLive, nil)
		outcome := store.RawPassCompleted
		if err != nil {
			outcome = store.RawPassFailed
		}
		pass.Finish(context.WithoutCancel(ctx), outcome)
		return err
	}
	if ev.SourcePass.AccountID != ev.AccountID {
		return errors.New("live source pass account does not match trade")
	}
	_, err := g.svc.Intake(ctx, ev.AccountID, ev, store.RawSourceKindLive, ev.SourcePass.GenerationID)
	return err
}

// CaptureLiveTrade вызывается reader до subscriber queue: immutable снимок source pass.
func (g *Gateway) CaptureLiveTrade(ctx context.Context, accountID string, event *events.TradeEvent) *events.TradeEvent {
	if event == nil {
		return nil
	}
	pass := g.live.CurrentOrBegin(ctx, accountID)
	copyEvent := *event
	provenance := &events.TradeSourcePass{AccountID: accountID}
	if generation := pass.GenerationID(); generation != nil {
		value := *generation
		provenance.GenerationID = &value
	}
	copyEvent.SourcePass = provenance
	return &copyEvent
}

// OnLiveSessionStart делегирует keeper'у: старт live-сессии → новый pass (CON-011).
func (g *Gateway) OnLiveSessionStart(ctx context.Context, accountID string) {
	g.live.OnLiveSessionStart(ctx, accountID)
}

// OnLiveSessionEnd — делегация keeper'у: завершение live-сессии с фиксацией outcome.
func (g *Gateway) OnLiveSessionEnd(accountID string, outcome store.RawPassOutcome) {
	g.live.OnLiveSessionEnd(accountID, outcome)
}

// generationIDField — лог-поле generation_id: пустая строка явно помечает отсутствующий provenance
// (legacy, REQ-020).
func generationIDField(gen *string) zap.Field {
	if gen == nil {
		return zap.String("generation_id", "")
	}
	return zap.String("generation_id", *gen)
}

// uuidNew — точка генерации generation_id (uuid, паттерн репо); вынесена для читаемости coordinator.
func uuidNew() string { return uuid.NewString() }
