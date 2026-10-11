// late_resolver.go — late resolver задержавшихся unresolved raw-фактов (t-53, phase-3 task-3.2;
// REQ-005/007/012/015/016). Live-события резолвятся существующим resolveAttribution live-пути; resolver
// нужен для фактов, у которых evidence появился ПОСЛЕ durable intake (новая позиция/canonical order
// identity доехали позже): повторное evidence-поиск по account-scoped canonical identity — ТОТ ЖЕ
// lookup, что live-путь (переиспользование resolveAttribution через EvidenceSource; IDENTITY-REQ-005/006,
// ORDERS-REQ-006, CON-005 — comment участвует только как проверяемое evidence и не переопределяет
// canonical identity; broker net/возраст/эвристики не резолвят — REQ-012, AC-EDGE-005; placement_unknown
// без attempt evidence T-69 (verification BLOCKED, её API не существует) остаётся unresolved).
//
// Арбитраж конкурентов (REQ-015, AC-EDGE-006): CAS MarkAttributed(expected=unresolved) — ТОЛЬКО
// победитель выполняет T-34 apply (CON-002: durable attribution до apply, без RPC под локами);
// проигравший перечитывает результат: совместимый evidence — no-op (второй apply НЕ запускается),
// несовместимый — conflict. Ошибка apply после успешной attribution НЕ откатывает attribution:
// partial/unknown outcome логируется (stage="late_apply", REQ-016, AC-OBS-002); crash-safe связь —
// вне scope (T-79, CON-002).
package attribution

import (
	"context"
	stderrors "errors"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/pkg/errors"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/raw_intake"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// EvidenceSource — evidence-lookup live-пути (task-3.2): переиспользует ТОЧНО ту же логику, которой
// trade_apply.go resolveAttribution связывает trade с позицией (canonical order identity по
// IDENTITY-REQ-005/006, order evidence по ORDERS-REQ-006). Реализация — *position.PositionBook
// (адаптер над приватным resolveAttribution). nil evidence — достаточного evidence нет (факт
// остаётся unresolved, REQ-012); identity/owner refusal — противоречивое evidence (conflict, AC-EDGE-002).
type EvidenceSource interface {
	ResolveAttributionEvidence(ctx context.Context, orderID, comment, symbol, side string) (*Evidence, error)
}

// TradeApplier — T-34 apply-путь, единственный владелец robot effects (CON-003). Реализация —
// *position.PositionBook.ApplyTrade (тот же apply-путь, что live/catch-up).
type TradeApplier interface {
	ApplyTrade(ctx context.Context, ev *events.TradeEvent) error
}

// ResolveOutcome — исход попытки Resolve одного факта.
type ResolveOutcome uint8

const (
	// ResolvedAttributed — attribution зафиксирована (CAS), T-34 apply выполнен.
	ResolvedAttributed ResolveOutcome = iota + 1
	// ResolvedAttributedApplyFailed — attribution durable, apply вернул ошибку (не откатывается,
	// REQ-016/AC-OBS-002; crash-safe связь — T-79).
	ResolvedAttributedApplyFailed
	// ResolvedNoEvidence — достаточного evidence нет (в т.ч. placement_unknown без attempt evidence,
	// REQ-012/AC-EDGE-005): факт остаётся unresolved.
	ResolvedNoEvidence
	// ResolvedConflict — противоречивое evidence: факт переведён в conflict (REQ-004, AC-EDGE-002).
	ResolvedConflict
	// ResolvedAlreadyAttributed — совместимый повтор: победитель CAS уже attributed тем же evidence
	// (REQ-015 no-op; второй apply не запускается).
	ResolvedAlreadyAttributed
	// ResolvedAlreadyConflict — факт уже в conflict (разрешение — вне scope T-53).
	ResolvedAlreadyConflict
)

// String — человекочитаемое имя исхода (логи, REQ-016).
func (o ResolveOutcome) String() string {
	switch o {
	case ResolvedAttributed:
		return "attributed"
	case ResolvedAttributedApplyFailed:
		return "attributed_apply_failed"
	case ResolvedNoEvidence:
		return "no_evidence"
	case ResolvedConflict:
		return "conflict"
	case ResolvedAlreadyAttributed:
		return "already_attributed"
	case ResolvedAlreadyConflict:
		return "already_conflict"
	default:
		return "unknown"
	}
}

// PendingSummary — сводка прохода ResolvePending (best-effort, per-fact error isolation REQ-006).
type PendingSummary struct {
	Scanned         int
	Attributed      int
	ApplyFailed     int
	NoEvidence      int
	Conflicted      int
	AlreadyResolved int
	Errors          int
}

// LateResolver — потребитель unresolved-фактов raw ledger (task-3.2).
type LateResolver struct {
	replay  *ReplayRecorder
	attr    *AttributionService
	source  EvidenceSource
	applier TradeApplier
	metrics ResolverMetrics
	logger  *zap.Logger
}

// ResolverMetrics — узкий интерфейс счётчиков переходов attribution и исходов позднего apply
// (t-53 phase-4 task-4.1; REQ-016, CON-008): реализация — *monitoring.RawIntakeMetrics (DI —
// task-4.2); nil — no-op. Аргументы — только bounded-категории исходов; broker IDs в labels
// запрещены (CON-008, OBS-REQ-001).
type ResolverMetrics interface {
	// RawAttributionOutcome — исход попытки late-атрибуции (attributed/no_evidence/conflict/…).
	RawAttributionOutcome(outcome string)
	// RawLateApplyOutcome — исход позднего T-34 apply (ok/error/unknown, REQ-016).
	RawLateApplyOutcome(outcome string)
}

// SetMetrics подключает счётчики (DI — task-4.2). Идемпотентно; nil — no-op.
func (r *LateResolver) SetMetrics(m ResolverMetrics) {
	if m == nil {
		return
	}
	r.metrics = m
}

// NewLateResolver создаёт late resolver. logger необязателен (nil → nop).
func NewLateResolver(attr *AttributionService, source EvidenceSource, applier TradeApplier, logger *zap.Logger) *LateResolver {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &LateResolver{attr: attr, source: source, applier: applier, logger: logger}
}

// Resolve выполняет одну попытку поздней атрибуции факта (task-3.2). Факт в статусе attributed/
// conflict — идемпотентный no-op (повторы не перезапускают apply, REQ-015); external с найденным
// robot evidence — противоречивое позднее evidence → conflict (REQ-011). Ошибка возврата — только
// инфраструктурная; факт при ней остаётся в текущем статусе.
func (r *LateResolver) Resolve(ctx context.Context, accountID, brokerTradeID string) (ResolveOutcome, error) {
	if err := types.ValidateAccountID(accountID); err != nil {
		return 0, err
	}
	fact, err := r.attr.GetRawTrade(ctx, accountID, brokerTradeID)
	if err != nil {
		return 0, err
	}
	outcome, rerr := r.resolveFact(ctx, fact)
	r.recordOutcome(outcome, rerr)
	return outcome, rerr
}

// ResolvePending обрабатывает unresolved-факты счёта с durable ротацией попыток —
// точка входа после catch-up, включая неполный проход (позиции могли доехать). Per-fact error isolation
// (REQ-006): ошибка одного факта логируется и не прекращает обработку следующих; pass вызывающего
// не портится. limit ограничивает объём прохода (<=0 — без ограничения).
func (r *LateResolver) ResolvePending(ctx context.Context, accountID string, limit int) PendingSummary {
	var summary PendingSummary
	if err := types.ValidateAccountID(accountID); err != nil {
		summary.Errors++
		return summary
	}
	pass := r.beginReplay(ctx, accountID)
	defer pass.finish(ctx, &summary)
	facts, err := r.attr.UnresolvedFacts(ctx, accountID, limit)
	if err != nil {
		r.logger.Warn("late resolver: failed to read unresolved facts",
			zap.String("stage", "late_resolver"), zap.String("account", accountID), zap.Error(err))
		summary.Errors++
		return summary
	}
	for _, fact := range facts {
		if fact == nil {
			continue
		}
		summary.Scanned++
		if err := pass.observe(ctx, fact); err != nil {
			summary.Errors++
			r.logOutcome(zap.WarnLevel, fact, "replay_observation_error", err)
			continue
		}
		outcome, err := r.resolveFact(ctx, fact)
		r.recordOutcome(outcome, err)
		if ctx.Err() != nil {
			// Остановка процесса: оставшиеся факты остаются unresolved до следующего прохода.
			r.logger.Info("late resolver: pass interrupted by shutdown",
				zap.String("stage", "late_resolver"), zap.String("account", accountID), zap.Error(ctx.Err()))
			return summary
		}
		switch {
		case err != nil:
			summary.Errors++
			r.logOutcome(zap.WarnLevel, fact, "error", err)
		case outcome == ResolvedAttributed:
			summary.Attributed++
		case outcome == ResolvedAttributedApplyFailed:
			summary.ApplyFailed++
		case outcome == ResolvedNoEvidence:
			summary.NoEvidence++
		case outcome == ResolvedConflict:
			summary.Conflicted++
		default:
			summary.AlreadyResolved++
		}
	}
	return summary
}

// resolveFact — одна попытка атрибуции одного факта (текущий статус учитывается: правилами
// статус-машины store разрешены unresolved→attributed/external/conflict, attributed/external→conflict).
func (r *LateResolver) resolveFact(ctx context.Context, fact *store.RawTrade) (ResolveOutcome, error) {
	switch fact.AttributionStatus {
	case store.RawAttributionUnresolved:
		// целевой статус late resolver'а
	case store.RawAttributionAttributed:
		// Новое evidence сверяется с сохранённым; второй apply запрещён.
	case store.RawAttributionExternal:
		// external разрешён только disposition; robot evidence против него → conflict (REQ-011).
	case store.RawAttributionConflict:
		return ResolvedAlreadyConflict, nil
	}

	payload, err := raw_intake.ParseTradePayload(fact.NormalizedPayload)
	if err != nil {
		return 0, errors.Wrap(err, "late resolver: parse stored payload")
	}
	if payload.RawNumbers != nil {
		// Повтор invalid факта не должен превращать прежний отказ в success.
		if _, err := payload.RawNumbers.Price.Decimal(); err != nil {
			return 0, err
		}
		if _, err := payload.RawNumbers.Quantity.Decimal(); err != nil {
			return 0, err
		}
	}
	orderID := payload.OrderID
	if orderID == "" && fact.BrokerOrderID != nil {
		orderID = *fact.BrokerOrderID
	}
	if orderID == "" {
		// Поздняя атрибуция опирается на canonical order identity (CON-005, IDENTITY-REQ-005/006):
		// факт без broker order id не резолвится ни по comment, ни по возрасту, ни по broker net —
		// остаётся unresolved (та же семантика, что live-путь: без canonical identity trade не
		// применяется к book, trade_apply.go).
		r.logOutcome(zap.InfoLevel, fact, "no_evidence", nil)
		return ResolvedNoEvidence, nil
	}
	ev, err := r.source.ResolveAttributionEvidence(ctx, orderID, payload.Comment, fact.Symbol, fact.Side)
	if err != nil {
		if isIdentityRefusal(err) {
			// Противоречивое evidence (comment против canonical identity, owner mismatch и т.п.) —
			// conflict с фиксацией причины (REQ-004, AC-EDGE-002); повторный apply не происходит.
			conflictEv := &Evidence{Source: EvidenceSourceOrderIdentity, OrderID: orderID,
				Symbol: fact.Symbol, Side: fact.Side, ConflictReason: err.Error()}
			return r.markConflict(ctx, fact, conflictEv, fact.AttributionStatus)
		}
		// Инфраструктурная ошибка lookup не означает отсутствие заявки (семантика live-пути):
		// факт остаётся unresolved до следующего прохода (REQ-012).
		return 0, errors.Wrap(err, "late resolver: evidence lookup")
	}
	if ev == nil {
		// Достаточного evidence нет: placement_unknown без attempt evidence (T-69 verification BLOCKED)
		// остаётся unresolved — не резолвится (REQ-012, AC-EDGE-005, CON-005).
		r.logOutcome(zap.InfoLevel, fact, "no_evidence", nil)
		return ResolvedNoEvidence, nil
	}
	if fact.AttributionStatus == store.RawAttributionExternal {
		// Несовместимое позднее robot evidence после external disposition → conflict до
		// аудированного разрешения (REQ-011); сохранённое disposition не заменяется (CON-010).
		ev.ConflictReason = "robot order identity evidence contradicts external disposition"
		return r.markConflict(ctx, fact, ev, fact.AttributionStatus)
	}

	if fact.AttributionStatus == store.RawAttributionAttributed {
		if payload.RawNumbers != nil {
			if _, _, err := payload.RawNumbers.LegacyValues(); err != nil {
				return 0, err
			}
		}
		return r.resolveLoser(ctx, fact, ev, &store.AttributionStatusConflictError{Current: store.RawAttributionAttributed})
	}

	// CAS unresolved→attributed (task-3.1): только победитель выполняет apply (REQ-015, CON-002).
	_, err = r.attr.MarkAttributed(ctx, fact.AccountID, fact.BrokerTradeID, fact.AttributionStatus, ev)
	if err == nil {
		r.logOutcome(zap.InfoLevel, fact, "attributed", nil)
		return r.applyResolved(ctx, fact, payload, orderID)
	}
	var statusConflict *store.AttributionStatusConflictError
	if stderrors.As(err, &statusConflict) {
		return r.resolveLoser(ctx, fact, ev, statusConflict)
	}
	return 0, err
}

// resolveLoser — арбитраж проигравшего CAS-конкурента (REQ-015, AC-EDGE-006): перечитывает
// сохранённый результат; совместимый evidence — совместимый повтор (no-op, REQ-015; второй apply
// НЕ запускается), несовместимый — conflict (REQ-015). Прикладной эффект делает только победитель
// CAS (CON-002), поэтому двойной apply исключён и identity-идемпотентностью T-34.
func (r *LateResolver) resolveLoser(ctx context.Context, fact *store.RawTrade, ev *Evidence, casErr *store.AttributionStatusConflictError) (ResolveOutcome, error) {
	switch casErr.Current {
	case store.RawAttributionAttributed:
		winnerEv, err := r.attr.LatestAttributionEvidence(ctx, fact.AccountID, fact.BrokerTradeID)
		if err != nil {
			return 0, err
		}
		if winnerEv != nil && winnerEv.CompatKey() == ev.CompatKey() {
			// Тот же факт, то же evidence: совместимый повтор (REQ-015) — no-op.
			r.logOutcome(zap.InfoLevel, fact, "compatible_replay", nil)
			return ResolvedAlreadyAttributed, nil
		}
		incompatible := *ev
		if winnerEv != nil {
			incompatible.ConflictReason = "incompatible late evidence: winner attributed " + winnerEv.CompatKey()
		} else {
			incompatible.ConflictReason = "incompatible late evidence: attributed without comparable evidence"
		}
		// expected — фактический победивший статус (устаревший из чтения не совпадёт с CAS).
		return r.markConflict(ctx, fact, &incompatible, casErr.Current)
	case store.RawAttributionExternal:
		// Robot evidence противоречит external disposition → conflict (REQ-011).
		ev.ConflictReason = "robot order identity evidence contradicts external disposition"
		return r.markConflict(ctx, fact, ev, casErr.Current)
	case store.RawAttributionConflict:
		// Конфликт уже зафиксирован; новые противоречивые evidence дописываются в историю
		// (запись conflict-переходов не блокируется; разрешение — вне scope T-53).
		return r.markConflict(ctx, fact, ev, casErr.Current)
	default:
		// Статус вернулся к unresolved (не должен происходить при допустимых переходах):
		// повтор не выполняется в этой попытке — факт остаётся в очереди.
		r.logOutcome(zap.WarnLevel, fact, "loser_unexpected_status", nil)
		return ResolvedNoEvidence, nil
	}
}

// markConflict переводит факт в conflict от ожидаемого статуса (unresolved/attributed/external→conflict,
// conflict→conflict — дописывание evidence; REQ-004/011). CAS-проигравший перечитывает результат.
func (r *LateResolver) markConflict(ctx context.Context, fact *store.RawTrade, ev *Evidence, expected store.RawAttributionStatus) (ResolveOutcome, error) {
	for attempt := 0; attempt < 4; attempt++ {
		_, err := r.attr.MarkConflict(ctx, fact.AccountID, fact.BrokerTradeID, expected, ev)
		if err == nil {
			r.logOutcome(zap.WarnLevel, fact, "conflict", nil)
			return ResolvedConflict, nil
		}
		var statusConflict *store.AttributionStatusConflictError
		if !stderrors.As(err, &statusConflict) {
			return 0, err
		}
		// Противоречие не становится совместимым от победы другого CAS.
		// Повтор сохраняет evidence даже поверх уже установленного conflict.
		expected = statusConflict.Current
	}
	return 0, errors.New("late resolver: conflict arbitration did not converge")
}

// applyResolved — T-34 apply после durable attribution (CON-002/REQ-007, AC-HAPPY-002): attribution
// уже закоммичена отдельной CAS-транзакцией store, лока store/PositionBook под apply нет; событие
// восстанавливается из сохранённого факта (единая нормализация payload v1) и применяется тем же
// apply-путём, что live (identity-идемпотентность T-34 исключает двойной эффект при совместимом
// повторе). Ошибка apply НЕ откатывает attribution: outcome логируется (stage="late_apply",
// REQ-016, AC-OBS-002); строгая crash-safe гарантия — T-79 (CON-002).
func (r *LateResolver) applyResolved(ctx context.Context, fact *store.RawTrade, payload *raw_intake.TradePayload, orderID string) (ResolveOutcome, error) {
	ev := &events.TradeEvent{
		RawNumbers: payload.RawNumbers,
		AccountID:  fact.AccountID,
		TradeID:    fact.BrokerTradeID,
		OrderID:    orderID,
		Comment:    payload.Comment,
		Symbol:     fact.Symbol,
		Side:       storageSideToV1(fact.Side),
		Price:      payload.Price,
		Size:       fact.Quantity,
		TransactAt: fact.BrokerTransactionAt,
	}
	var applyErr error
	if ev.RawNumbers != nil {
		ev.Price, ev.Size, applyErr = ev.RawNumbers.LegacyValues()
	}
	if applyErr == nil {
		r.logApply(zap.InfoLevel, fact, "apply_started", nil)
		applyErr = r.applier.ApplyTrade(context.WithValue(ctx, guardedApplyKey{}, ev), ev)
	}
	if err := applyErr; err != nil {
		if ctx.Err() != nil {
			// REQ-016/AC-OBS-002: timeout/cancellation — исход apply НЕИЗВЕСТЕН (attribution уже
			// durable): отдельный bounded-исход «unknown» + структурированный лог; расхождение между
			// сохранённой attribution и apply остаётся диагностируемым (CON-009). Лог не утверждает
			// успешный apply при неизвестном результате.
			if r.metrics != nil {
				r.metrics.RawLateApplyOutcome("unknown")
			}
			r.logApply(zap.WarnLevel, fact, "apply_unknown", err)
			return ResolvedAttributedApplyFailed, nil
		}
		if r.metrics != nil {
			r.metrics.RawLateApplyOutcome("error")
		}
		r.logApply(zap.ErrorLevel, fact, "apply_failed", err)
		return ResolvedAttributedApplyFailed, nil
	}
	if r.metrics != nil {
		r.metrics.RawLateApplyOutcome("ok")
	}
	r.logApply(zap.InfoLevel, fact, "applied", nil)
	return ResolvedAttributed, nil
}

// recordOutcome — инкремент счётчика переходов attribution (task-4.1): ошибка попытки — bounded
// «error», иначе имя исхода ResolveOutcome.String() (bounded-набор значений).
func (r *LateResolver) recordOutcome(outcome ResolveOutcome, err error) {
	if r.metrics == nil {
		return
	}
	if err != nil {
		r.metrics.RawAttributionOutcome("error")
		return
	}
	if outcome == ResolvedAttributedApplyFailed {
		r.metrics.RawAttributionOutcome("attributed")
		return
	}
	r.metrics.RawAttributionOutcome(outcome.String())
}

// storageSideToV1 восстанавливает v1.Side из строки хранения "BUY"/"SELL" (обратное rawSideString
// intake; TradeEvent.Side — только хранение направления, Ревизия 3). Прочее — нулевое значение
// enum (Side_SIDE_UNSPECIFIED — proto3 default, как в rawSideString intake).
func storageSideToV1(side string) v1.Side {
	switch side {
	case "BUY":
		return v1.Side_SIDE_BUY
	case "SELL":
		return v1.Side_SIDE_SELL
	default:
		return v1.Side(0)
	}
}

// isIdentityRefusal отделяет доказанный отказ evidence-lookup (противоречивое evidence) от
// инфраструктурного сбоя — тот же состав kinds, что position.isIdentityRefusal (t-34).
func isIdentityRefusal(err error) bool {
	for _, kind := range []error{types.ErrInvalidScope, types.ErrOwnerMismatch,
		types.ErrInvalidIdentity, types.ErrIdentityAmbiguous, types.ErrIdentityConflict,
		types.ErrContentConflict, types.ErrLegacyIdentityUnresolved} {
		if stderrors.Is(err, kind) {
			return true
		}
	}
	return false
}

// logOutcome — структурированный лог late resolver (REQ-016): correlation account/trade,
// stage="late_resolver", outcome; без сырого payload (REQ-016, CON-009).
func (r *LateResolver) logOutcome(level zapcore.Level, fact *store.RawTrade, outcome string, err error) {
	fields := []zap.Field{
		zap.String("stage", "late_resolver"),
		zap.String("account", fact.AccountID),
		zap.String("trade_id", fact.BrokerTradeID),
		zap.String("outcome", outcome),
	}
	if err != nil {
		fields = append(fields, zap.Error(err))
	}
	if ce := r.logger.Check(level, "late attribution outcome"); ce != nil {
		ce.Write(fields...)
	}
}

// logApply — структурированный лог apply после durable attribution (AC-OBS-002): stage="late_apply",
// outcome (applied/apply_failed); полный raw payload не логируется (REQ-016, CON-009).
func (r *LateResolver) logApply(level zapcore.Level, fact *store.RawTrade, outcome string, err error) {
	fields := []zap.Field{
		zap.String("stage", "late_apply"),
		zap.String("account", fact.AccountID),
		zap.String("trade_id", fact.BrokerTradeID),
		zap.String("outcome", outcome),
	}
	if err != nil {
		fields = append(fields, zap.Error(err))
	}
	if ce := r.logger.Check(level, "late attribution apply outcome"); ce != nil {
		ce.Write(fields...)
	}
}

// ApplyStored — общий guarded handoff live/catch-up через durable attribution CAS.
func (r *LateResolver) ApplyStored(ctx context.Context, accountID, tradeID string) (bool, bool, error) {
	outcome, err := r.Resolve(ctx, accountID, tradeID)
	if err != nil {
		return false, false, err
	}
	switch outcome {
	case ResolvedAttributed:
		return true, false, nil
	case ResolvedAlreadyAttributed:
		return false, false, nil
	case ResolvedNoEvidence:
		return false, true, nil
	default:
		return false, false, errors.New("raw trade handoff refused or apply failed")
	}
}
