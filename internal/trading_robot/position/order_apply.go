// order_apply.go — применение фактов заявок счёта (т-32, разд. 4, треб. 26-29): единый монотонный/
// идемпотентный путь OrderStreamHandler'а и fallback GetOrders к ядру PositionBook. Стрим — владелец
// финального статуса (open/closed, single-author ADR): воркер пишет только команды/rejection
// (draft/opening/closing/failed/RevertClosing), а здесь по фактическому статусу заявки брокера ставится
// подтверждённый open/closed, stale игнорируются (регресс недопустим), реплей применяется тем же путём
// (вторая позиция не создаётся — применяется к существующей по positionID).
//
// Классификация — ТОЛЬКО по фактическому статусу заявки (AC-HAPPY-STREAM.7): дата заявки (в т.ч.
// вчерашняя) не участвует (треб. 29). Открывающая заявка — сторона == p.Side; закрывающая —
// противоположная (по метке robotID:positionID:side).
package position

import (
	"context"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/brokerretry"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// ReconcileFromOrders — fallback-сверка GetOrders (треб. 20/28/29, AC-HAPPY-STREAM.8): читает брокерские
// заявки счёта и применяет каждую ТОЙ ЖЕ монотонной/идемпотентной логикой, что и live-события стрима
// (ApplyOrderState). Восстанавливает события, пропущенные между реконнектами; классификация — только по
// фактическому статусу заявки, дата (в т.ч. вчерашние) не участвует (треб. 29). Транзиентные сбои
// GetOrders — ограниченный retry (как в restore, book_recovery.go). Ошибка — критическая (эскалация).
func (b *PositionBook) ReconcileFromOrders(ctx context.Context, accountID string) error {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return &ReconciliationError{Stage: ReconciliationApply, Err: err}
	}
	var resp []BrokerOrder
	var err error
	for attempt := 0; ; attempt++ {
		resp, err = b.orders.GetOrders(ctx, accountID)
		if err == nil {
			break
		}
		if attempt >= restoreOrdersMaxAttempts-1 || !brokerretry.IsTransient(ctx, err) {
			return &ReconciliationError{Stage: ReconciliationRead, Err: errors.Wrapf(err, "CRITICAL failed to read broker orders for stream reconcile (after %d attempt(s))", attempt+1)}
		}
		select {
		case <-ctx.Done():
			return &ReconciliationError{Stage: ReconciliationRead, Err: errors.Wrap(ctx.Err(), "CRITICAL failed to read broker orders for stream reconcile (context canceled)")}
		case <-time.After(restoreOrdersBackoff(attempt)):
		}
	}
	return b.applyBrokerOrders(ctx, accountID, resp)
}

// ReconcileFromOrdersForCatchUp выполняет одно чтение; повторами владеет process coordinator.
func (b *PositionBook) ReconcileFromOrdersForCatchUp(ctx context.Context, accountID string) error {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return &ReconciliationError{Stage: ReconciliationApply, Err: err}
	}
	resp, err := b.orders.GetOrders(ctx, accountID)
	if err != nil {
		return &ReconciliationError{Stage: ReconciliationRead, Err: err}
	}
	if err := validateBrokerOrderSnapshot(resp); err != nil {
		return &ReconciliationError{Stage: ReconciliationApply, Err: err}
	}
	for _, brokerOrder := range resp {
		applied, applyErr := b.ApplyOrderStateForCatchUp(ctx, brokerOrderToEvent(accountID, brokerOrder))
		if applyErr != nil {
			return &ReconciliationError{Stage: ReconciliationApply, Err: applyErr}
		}
		if !applied {
			return &ReconciliationError{Stage: ReconciliationApply, Err: ErrUnattributedFact}
		}
	}
	if err := b.markAllReconciled(ctx); err != nil {
		return &ReconciliationError{Stage: ReconciliationApply, Err: err}
	}
	return nil
}

func (b *PositionBook) applyBrokerOrders(ctx context.Context, accountID string, resp []BrokerOrder) error {
	if err := validateBrokerOrderSnapshot(resp); err != nil {
		return &ReconciliationError{Stage: ReconciliationApply, Err: err}
	}
	for _, bo := range resp {
		ev := brokerOrderToEvent(accountID, bo)
		if err := b.ApplyOrderState(ctx, ev); err != nil {
			return &ReconciliationError{Stage: ReconciliationApply, Err: errors.Wrapf(err,
				"event_source=get_orders_recovery account_id=%q order_id=%q exec_id=%q comment=%q broker_status=%q filled_quantity=%d transact_at=%q accept_at=%q",
				ev.AccountID, ev.OrderID, ev.ExecID, ev.Comment, ev.Status.String(), ev.FilledQuantity,
				ev.TransactAt.UTC().Format(time.RFC3339Nano), ev.AcceptAt.UTC().Format(time.RFC3339Nano))}
		}
	}
	// t-32, Раздел 3 (AC-EDGE-RESTORE.1): только полностью применённая GetOrders-сверка снимает гейт
	// reconciled у всех роботов счёта. Ошибка применения хотя бы одного факта не должна открывать торговлю
	// по одному лишь успешному чтению snapshot.
	if err := b.markAllReconciled(ctx); err != nil {
		return &ReconciliationError{Stage: ReconciliationApply, Err: err}
	}
	return nil
}

// validateBrokerOrderSnapshot checks the whole snapshot before any order fact is applied.
// A row without the canonical OrderId cannot be attributed safely under t-74, and applying
// preceding rows before discovering it would leave a partial catch-up side effect.
func validateBrokerOrderSnapshot(orders []BrokerOrder) error {
	for _, order := range orders {
		if order.ID == "" {
			return errors.Errorf("event_source=get_orders_recovery snapshot contains order without OrderId; refusing to apply partial snapshot and open reconciled gate (exec_id=%q comment=%q)", order.ExecID, order.Comment)
		}
	}
	return nil
}

// ReconcileSymbol — фоновая сверка ОДНОГО символа робота (t-32, task-5.4): тяжёлое GetOrders-восстановление
// (RestorePositions, включая opening-ветку task-5.3) БЕЗ эскалации — ошибка возвращается, конвергенция
// НЕ фатальна. Успех (в т.ч. пустой активный инвентарь) снимает гейт reconciled символа (AC-EDGE-RESTORE.1).
func (b *PositionBook) ReconcileSymbol(ctx context.Context, robotID, accountID, symbol string) error {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return err
	}
	seg, ok := b.segmentOf(robotID)
	if !ok {
		return nil
	}
	if err := seg.RestorePositions(ctx, seg.runID, accountID, symbol); err != nil {
		return err
	}
	return b.markReconciledIfComplete(ctx, seg, symbol)
}

// ResetGate ре-армирует гейт reconciled ОДНОГО робота (t-32, task-5.4): снимает подтверждение
// сведённости у всех символов с активным инвентарём (AC-EDGE-RESTORE.3: потеря стрима → гейт снова
// закрывается до повторной сходимости). Одиночный вариант — для точечного ре-арма; process-wide потерю
// стрима счёта обрабатывает ResetAllGates (потребитель заявок — position manager, не робот).
func (b *PositionBook) ResetGate(robotID string) {
	if seg, ok := b.segmentOf(robotID); ok {
		seg.resetReconciled()
	}
}

// ResetAllGates ре-армирует гейт reconciled у ВСЕХ роботов счёта (process-wide потеря стрима заявок,
// AC-EDGE-RESTORE.3): снимает подтверждение сведённости у всех сегментов — символы с активным инвентарём
// снова закрыты до повторной сходимости (GetOrders fallback, ReconcileFromOrders). Вызывается единым
// process-wide onLost обработчика заявок счёта (потребитель — PositionBook, а не конкретный робот).
func (b *PositionBook) ResetAllGates() {
	b.mu.Lock()
	segs := make([]*bookSegment, 0, len(b.segments))
	for _, seg := range b.segments {
		segs = append(segs, seg)
	}
	b.mu.Unlock()
	for _, seg := range segs {
		seg.resetReconciled()
	}
}

// markAllReconciled снимает гейт reconciled у всех роботов счёта после успешной GetOrders-сверки.
func (b *PositionBook) markAllReconciled(ctx context.Context) error {
	b.mu.Lock()
	segs := make([]*bookSegment, 0, len(b.segments))
	for _, seg := range b.segments {
		segs = append(segs, seg)
	}
	b.mu.Unlock()
	type checkedGate struct {
		seg      *bookSegment
		symbol   string
		snapshot gateCheckSnapshot
	}
	var checked []checkedGate
	for _, seg := range segs {
		for symbol, snapshot := range seg.completenessSnapshots() {
			complete, err := b.checkCompleteness(ctx, seg, symbol, snapshot)
			if err != nil {
				return err
			}
			if complete {
				checked = append(checked, checkedGate{seg, symbol, snapshot})
			}
		}
	}
	for _, gate := range checked {
		gate.seg.commitCompleteness(gate.symbol, gate.snapshot)
	}
	return nil
}

func (b *PositionBook) checkCompleteness(ctx context.Context, seg *bookSegment, symbol string, snapshot gateCheckSnapshot) (bool, error) {
	for _, id := range snapshot.ids {
		if err := b.localOrders.CheckLegacyPosition(ctx, id); err != nil {
			if isIdentityRefusal(err) {
				seg.invalidateGate(symbol)
				return false, nil
			}
			return false, errors.Wrapf(err, "check position completeness before reconcile gate for %s", id)
		}
	}
	return true, nil
}

func (b *PositionBook) markReconciledIfComplete(ctx context.Context, seg *bookSegment, symbol string) error {
	snapshot := seg.completenessSnapshot(symbol)
	complete, err := b.checkCompleteness(ctx, seg, symbol, snapshot)
	if err != nil {
		return err
	}
	if complete {
		seg.commitCompleteness(symbol, snapshot)
	}
	return nil
}

// brokerOrderToEvent приводит срез брокерской заявки (GetOrders) к событию стрима — единый инпут
// ApplyOrderState: fallback и live-стрим применяются одним путём (треб. 28/29).
func brokerOrderToEvent(accountID string, bo BrokerOrder) events.OrderStateEvent {
	return events.OrderStateEvent{
		AccountID:      accountID,
		OrderID:        bo.ID,
		ExecID:         bo.ExecID, // raw ExecId контекст операции GetOrders; не используется для identity
		Comment:        bo.Comment,
		Status:         bo.Status,
		FilledQuantity: bo.FilledQuantity,
		TransactAt:     bo.TransactAt,
		AcceptAt:       bo.AcceptAt,
	}
}

// nowUTC — текущее время UTC (единая точка для временных меток, проставляемых из стрима при отсутствии
// TransactAt/AcceptAt).
func nowUTC() time.Time { return time.Now().UTC() }

// upsertHeld кладёт (или обновляет) подтверждённую held-позицию в канон сегмента: у уже-находящейся
// записи обновляет сам объект ПО МЕСТУ (byPos и bySymbol ссылаются на один объект — замена *cur=*p
// видна обоим представлениям, status opening→open подтверждением стрима), иначе добавляет.
// Single-author: стрим — единственный владелец подтверждающего перехода, конфликта записи нет.
func (s *bookSegment) upsertHeld(p *store.FinamPosition) {
	s.segMu.Lock()
	if cur, ok := s.byPos[p.ID]; ok {
		*cur = *p
		s.segMu.Unlock()
		s.syncPositionSizeMetric(p.Symbol)
		return
	}
	s.byPos[p.ID] = p
	s.bySymbol[p.Symbol] = append(s.bySymbol[p.Symbol], p)
	delete(s.pendingPos, p.Symbol)
	s.segMu.Unlock()
	s.syncPositionSizeMetric(p.Symbol)
}

// ApplyOrderState согласует OrderId, comment и сохранённого owner до записи evidence/ref.
// Operation ExecId не участвует в identity. Сегмент создаётся только после принятого evidence;
// lookup error и конфликт источников возвращаются без fallback, fill apply или status transition.
func (b *PositionBook) ApplyOrderState(ctx context.Context, ev events.OrderStateEvent) error {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return err
	}
	_, err := b.applyOrderState(ctx, ev)
	return err
}

// ApplyOrderStateForCatchUp сообщает, разрешён ли факт в позицию; отсутствие attribution не считается успехом.
func (b *PositionBook) ApplyOrderStateForCatchUp(ctx context.Context, ev events.OrderStateEvent) (bool, error) {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return false, err
	}
	return b.applyOrderState(ctx, ev)
}

func (b *PositionBook) applyOrderState(ctx context.Context, ev events.OrderStateEvent) (bool, error) {
	if err := types.ValidateAccountID(ev.AccountID); err != nil {
		return false, err
	}
	if ev.AccountID != b.accountID {
		return false, &types.OwnerMismatchError{Entity: "order event"}
	}
	if ev.OrderID == "" {
		b.logger.Debug("order state ignored: missing OrderId; attempt attribution is unavailable",
			zap.String("event_source", "order_stream"), zap.String("account_id", ev.AccountID),
			zap.String("exec_id", ev.ExecID), zap.String("comment", ev.Comment), zap.String("reason", "missing_order_id"))
		return false, nil
	}
	att, p, err := b.resolveAttribution(ctx, ev.OrderID, ev.Comment, "", "")
	if err != nil {
		return false, err
	}
	if p == nil {
		return false, nil
	}
	seg := b.Segment(att.robotID)
	unlock := seg.lockPosition(p.ID)
	defer unlock()
	// Attribution is repeated under the shared position ordering. The first lookup only identifies
	// the key; it is never authority for a write after waiting on that key.
	lockedAtt, lockedPosition, err := b.resolveAttribution(ctx, ev.OrderID, ev.Comment, "", "")
	if err != nil {
		return false, err
	}
	if lockedPosition == nil || lockedPosition.ID != p.ID || lockedAtt.robotID != att.robotID || lockedAtt.positionID != att.positionID {
		return false, types.ErrIdentityConflict
	}
	if err := b.localOrders.CheckLegacyPosition(ctx, lockedPosition.ID); err != nil {
		return false, err
	}
	var filled *decimal.Decimal
	if ev.FilledQuantity.Present {
		value := ev.FilledQuantity.Value
		filled = &value
	}
	ref, err := b.localOrders.RecordEvidence(ctx, store.OrderEvidence{AccountID: b.accountID,
		OrderID: ev.OrderID, RobotID: &lockedAtt.robotID, PositionID: lockedPosition.ID,
		RunID: lockedAtt.runID, Symbol: lockedPosition.Symbol, Side: lockedAtt.side, Filled: filled})
	if err != nil {
		return false, errors.Wrap(err, "record order event identity")
	}
	if err := seg.applyOrderStateLocked(ctx, ev, lockedPosition.ID, lockedAtt.side, ref); err != nil {
		return false, err
	}
	return true, nil
}

func stringPointerValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// resolveAttribution согласует независимые источники до evidence и создания сегмента.
// Ошибка lookup никогда не означает отсутствие заявки и не разрешает comment fallback.
func (b *PositionBook) resolveAttribution(ctx context.Context, oid, comment, symbol, side string) (tradeIdentity, *store.FinamPosition, error) {
	var att tradeIdentity
	known, err := b.localOrders.LookupKnownOrder(ctx, oid, "")
	if err != nil {
		return att, nil, errors.Wrap(err, "lookup event identity")
	}
	robotID, positionID, labelSide, labelOK := parseOrderLabel(comment)
	merge := func(dst *string, value, field string) error {
		if value == "" {
			return nil
		}
		if *dst != "" && *dst != value {
			identityID, canonicalOrderID := "", ""
			if known != nil {
				identityID = known.Ref.IdentityID.String()
				canonicalOrderID = known.Ref.OrderID
			}
			diagnostics := &types.IdentityConflictDiagnostics{
				AccountID: b.accountID, PositionID: att.positionID, RobotID: att.robotID, RunID: stringPointerValue(att.runID),
				Symbol: symbol, Side: att.side, IdentityID: identityID, IncomingOrderID: oid, CanonicalOrderID: canonicalOrderID, MismatchField: field,
				ExpectedValue: *dst, ActualValue: value,
			}
			return &types.IdentityError{Kind: types.ErrIdentityConflict, Diagnostics: diagnostics, Reason: "event attribution sources disagree"}
		}
		*dst = value
		return nil
	}
	att.side = side
	if labelOK {
		att.robotID, att.positionID = robotID, positionID
		if err := merge(&att.side, labelSide, "side"); err != nil {
			return att, nil, err
		}
	}
	if known != nil {
		if known.Ref.AccountID != b.accountID {
			return att, nil, &types.OwnerMismatchError{Entity: "order identity"}
		}
		for _, pair := range [][2]string{{oid, known.Ref.OrderID}} {
			if pair[0] != "" && pair[1] != "" && pair[0] != pair[1] {
				return att, nil, &types.IdentityError{Kind: types.ErrIdentityConflict, Diagnostics: &types.IdentityConflictDiagnostics{
					AccountID: b.accountID, PositionID: att.positionID, RobotID: att.robotID, Symbol: symbol, Side: att.side,
					IdentityID: known.Ref.IdentityID.String(), IncomingOrderID: oid, CanonicalOrderID: known.Ref.OrderID, MismatchField: "order_id",
					ExpectedValue: known.Ref.OrderID, ActualValue: oid,
				}, Reason: "incoming OrderId differs from canonical order identity"}
			}
		}
		for _, item := range []struct {
			dst   *string
			src   *string
			field string
		}{{&att.robotID, known.RobotID, "robot_id"}, {&att.positionID, known.PositionID, "position_id"}, {&att.side, known.Side, "side"}, {&symbol, known.Symbol, "symbol"}} {
			if item.src != nil {
				if err := merge(item.dst, *item.src, item.field); err != nil {
					return att, nil, err
				}
			}
		}
		att.identityID = known.Ref.IdentityID
		// Run заявки — происхождение факта, а не run открытия позиции.
		att.runID = known.RunID
	}
	if att.positionID == "" {
		return att, nil, nil
	}
	p, err := b.positions.GetPositionByID(ctx, att.positionID)
	if err != nil {
		return att, nil, errors.Wrap(err, "read event position")
	}
	if p == nil {
		return att, nil, nil
	}
	if p.AccountID != b.accountID {
		return att, nil, &types.OwnerMismatchError{Entity: "event position"}
	}
	if err := merge(&att.robotID, p.RobotID, "robot_id"); err != nil {
		return att, nil, err
	}
	if err := merge(&symbol, p.Symbol, "symbol"); err != nil {
		return att, nil, err
	}
	if att.side != "BUY" && att.side != "SELL" {
		return att, nil, types.ErrInvalidIdentity
	}
	return att, p, nil
}

// segmentOf возвращает сегмент робота БЕЗ создания (роутинг заявок не должен плодить сегменты
// для неизвестных/чужих роботов — они игнорируются, AC-EDGE-STREAM.1).
func (b *PositionBook) segmentOf(robotID string) (*bookSegment, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	seg, ok := b.segments[robotID]
	return seg, ok
}

// hasRobot сообщает, существует ли сегмент робота (без его создания). Используется тестами.
func (b *PositionBook) hasRobot(robotID string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.segments[robotID]
	return ok
}

// applyOrderState — монотонное применение одного факта заявки к позиции сегмента (single-author).
// Инвариант: регресс подтверждённого статуса недопустим (stale игнорируются); уже-в-целевом → no-op;
// вторая позиция НЕ создаётся (применяется к существующей по positionID, реплей 27).
func (s *bookSegment) applyOrderStateLocked(ctx context.Context, ev events.OrderStateEvent, positionID, side string, ref types.OrderRef) (err error) {
	// Caller owns the shared position lock. This locked helper never reacquires it.
	p, err := s.book.positions.GetPositionByID(ctx, positionID)
	if err != nil {
		return errors.Wrapf(err, "failed to re-read position %s for order stream", positionID)
	}
	if p == nil {
		s.book.logger.Debug("order event ignored: unknown position",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("position_id", positionID), zap.String("order_id", ev.OrderID))
		return nil
	}
	if p.AccountID != s.book.accountID || p.RobotID != s.robotID || p.ID != positionID {
		return &types.OwnerMismatchError{Entity: "order event position"}
	}

	// t-32, Раздел 3 (AC-EDGE-RESTORE.1): событие стрима по метке робота подтверждает сходимость символа
	// только после успешного применения. Ошибка персиста/write-through не должна открывать торговый гейт.
	defer func() {
		if err == nil {
			err = s.book.markReconciledIfComplete(ctx, s, p.Symbol)
		}
	}()

	// Монотонность (треб. 18/26/29): применяем переходы только для транзиентных статусов
	// (opening/open/closing). Терминальные (closed/failed) и draft — no-op: реплей/re-delivery
	// закрытой/отклонённой позиции не регрессирует и не создаёт вторую позицию (AC-HAPPY-STREAM.6/7).
	switch p.Status {
	case store.PositionStatusOpening, store.PositionStatusOpen, store.PositionStatusClosing:
	default:
		s.book.logger.Debug("order event ignored: terminal/draft position (no-op)",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("position_id", positionID),
			zap.String("order_id", ev.OrderID), zap.String("status", string(p.Status)))
		return nil
	}

	// Write-through исполненного объёма (треб. 15/AC-EDGE-STREAM.2): факт fill заявки, пришедший со
	// стрима/GetOrders, персистится в finam_orders монотонно (UpdateOrderFilledQuantity идемпотентен,
	// пишет только при росте; десятичный, t-34 §10) — остаток позиции (openFilled − ΣcloseFilled)
	// вычислим из заявок без потери дроби.
	if ev.FilledQuantity.Present {
		if err := s.book.localOrders.UpdateOrderFilledQuantity(ctx, ev.OrderID, "", ev.FilledQuantity.Value); err != nil {
			return errors.Wrapf(err, "failed to write filled quantity for order %s", ev.OrderID)
		}
	}

	// Сторона заявки из метки: определяем открывающая она или закрывающая относительно позиции.
	var opening bool
	switch side {
	case p.Side:
		opening = true
	case opposite(p.Side):
		opening = false
	default:
		s.book.logger.Debug("order event ignored: unmatched side",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("position_id", positionID),
			zap.String("side", side), zap.String("pos_side", p.Side), zap.String("order_id", ev.OrderID))
		return nil
	}

	switch classifyOrder(ev.Status) {
	case brokerFilled:
		if opening {
			return s.applyOpenFilled(ctx, p, ev, positionID, ref)
		}
		return s.applyCloseFilled(ctx, p, ev, positionID, ref)
	case brokerActive:
		// Активная (NEW/PARTIALLY_FILLED): открытие в процессе — opening held (no-op);
		// закрытие в процессе — closing held (no-op). Регресса нет.
		// t-32 task-5.3: открывающий PARTIALLY_FILLED с fill>0 — позиция реально (частично) открыта
		// (AC-HAPPY-RESTORE.6): opening→open с фактич. fill, иначе «застревает» в opening.
		if p.Status == store.PositionStatusOpening && ev.FilledQuantity.Present && ev.FilledQuantity.Value.Sign() > 0 {
			return s.applyOpenFilled(ctx, p, ev, positionID, ref)
		}
		if p.Status == store.PositionStatusOpen || p.Status == store.PositionStatusOpening ||
			p.Status == store.PositionStatusClosing {
			operation := store.PositionTransitionBindOpen
			if !opening {
				operation = store.PositionTransitionBindClose
			}
			bound, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
				PositionID: positionID, RobotID: s.robotID, Operation: operation, OrderRef: &ref,
			})
			if err != nil {
				return err
			}
			if bound.Position == nil || bound.Position.ID != positionID || bound.Position.RobotID != s.robotID || bound.Position.Status != p.Status {
				return store.ErrPositionTransitionConflict
			}
			s.segMu.Lock()
			s.syncCanonicalPositionLocked(bound.Position)
			s.segMu.Unlock()
			s.book.logger.Debug("order stream: active order, position held (no-op)",
				zap.String("robot_id", s.robotID),
				zap.String("robot_name", s.robotName),
				zap.String("position_id", positionID),
				zap.String("order_id", ev.OrderID),
				zap.String("status", string(p.Status)),
			)
		}
		return nil
	default: // brokerTerminal (CANCELED/REJECTED/EXPIRED/FAILED/...)
		if opening {
			// Терминальная неисполненная открывающая: opening → failed (phantom-open). Уже подтверждённый
			// open НЕ регрессируем (stale/старая заявка не откатывает по-подтверждённое, треб. 29).
			if p.Status == store.PositionStatusOpening {
				return s.applyOpenTerminal(ctx, p, positionID, ref)
			}
			return nil
		}
		// Терминальная закрывающая: отказ/неисполнение закрытия → closing → open (RevertClosing,
		// AC-EDGE-STREAM.3); close_order_id очищен; частичный неисполненный остаток — в open.
		if p.Status == store.PositionStatusClosing {
			return s.applyCloseRejected(ctx, p, positionID, ref)
		}
		return nil
	}
}

// applyOpenFilled — открывающая заявка FILLED/EXECUTED (AC-HAPPY-STREAM.4): opening → open (MarkOpen);
// уже open → no-op (монотонно, без регресса).
func (s *bookSegment) applyOpenFilled(ctx context.Context, p *store.FinamPosition, ev events.OrderStateEvent, positionID string, ref types.OrderRef) error {
	if p.Status == store.PositionStatusOpen {
		s.book.logger.Debug("order stream: open already confirmed (no-op)",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("position_id", positionID), zap.String("order_id", ev.OrderID))
		return nil
	}
	openedAt := ev.TransactAt
	if openedAt.IsZero() {
		openedAt = ev.AcceptAt
	}
	if openedAt.IsZero() {
		openedAt = nowUTC()
	}
	result, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: positionID, RobotID: s.robotID, Operation: store.PositionTransitionMarkOpen,
		OrderRef: &ref, At: openedAt,
	})
	if err != nil {
		return errors.Wrapf(err, "failed to mark position %s open (stream filled)", positionID)
	}
	restored := result.Position
	if restored == nil || restored.Status != store.PositionStatusOpen || restored.ID != positionID || restored.RobotID != s.robotID {
		return store.ErrPositionTransitionConflict
	}
	s.segMu.Lock()
	s.syncCanonicalPositionLocked(restored)
	s.segMu.Unlock()
	s.syncPositionSizeMetric(restored.Symbol)
	s.book.logger.Info("position open confirmed by stream fill",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", restored.Symbol), zap.String("position_id", positionID),
		zap.String("order_id", ev.OrderID), zap.String("status", store.PositionStatusOpen))
	return nil
}

// applyOpenTerminal — терминальная неисполненная открывающая заявка (phantom-open): opening → failed.
// Позиция удаляется из held (AC-HAPPY-STREAM.4).
func (s *bookSegment) applyOpenTerminal(ctx context.Context, p *store.FinamPosition, positionID string, ref types.OrderRef) error {
	result, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: positionID, RobotID: s.robotID, Operation: store.PositionTransitionMarkFailed,
		OrderRef: &ref, Reason: "open_not_confirmed",
	})
	if err != nil {
		return errors.Wrapf(err, "failed to mark phantom open position %s failed", positionID)
	}
	if result.Position == nil || result.Position.ID != positionID || result.Position.RobotID != s.robotID || result.Position.Status != store.PositionStatusFailed {
		return store.ErrPositionTransitionConflict
	}
	s.segMu.Lock()
	s.removeCanonicalPositionLocked(positionID, p.Symbol)
	s.segMu.Unlock()
	s.syncPositionSizeMetric(p.Symbol)
	s.book.logger.Warn("position rolled back to failed (opening order terminal/unfilled)",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", positionID),
		zap.String("reason", "open_not_confirmed"))
	return nil
}

// applyCloseFilled — закрывающая заявка FILLED/EXECUTED → position closed (ClosePosition, удалить из held,
// AC-HAPPY-STREAM.5, треб. 19/R4.3). Закрытие по статусу закрывающей заявки FILLED/EXECUTED — финально и
// мгновенно (статус-лента), НЕЗАВИСИМО от полноты объёма: прежний «тихий реверт частично закрытой позиции
// в open» (AC-EDGE-STREAM.2) ЗАМЕНЁН на закрытие + диагностику рассинхрона объёмов на догоне трейдов
// (t-34 task-4.4, AC-EDGE.5/AC-EDGE.13, треб. 15/19). Остаток = filled(открывающей) − Σfilled(закрывающих).
func (s *bookSegment) applyCloseFilled(ctx context.Context, p *store.FinamPosition, ev events.OrderStateEvent, positionID string, ref types.OrderRef) error {
	openFilled, closedTotal, err := s.fillBreakdown(ctx, p)
	if err != nil {
		return err
	}
	closedAt := ev.TransactAt
	if closedAt.IsZero() {
		closedAt = ev.AcceptAt
	}
	if closedAt.IsZero() {
		closedAt = nowUTC()
	}
	result, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: positionID, RobotID: s.robotID, Operation: store.PositionTransitionClose,
		OrderRef: &ref, At: closedAt,
	})
	if err != nil {
		return errors.Wrapf(err, "failed to close position %s (stream close filled)", positionID)
	}
	if result.Position == nil || result.Position.ID != positionID || result.Position.RobotID != s.robotID || result.Position.Status != store.PositionStatusClosed {
		return store.ErrPositionTransitionConflict
	}
	s.segMu.Lock()
	s.removeCanonicalPositionLocked(positionID, p.Symbol)
	s.segMu.Unlock()
	s.syncPositionSizeMetric(p.Symbol)

	// Точка пересчёта (б): переход в closed — финализация агрегатов из трейд-ленты (t-34 task-4.3,
	// AC-HAPPY.6). Значение в момент ClosePosition НЕ подлежит эскалации при рассинхроне (треб. 19: трейды
	// закрывающей могут быть ещё в пути — финал и критическая эскалация выполняются на догоне (а),
	// escalate=false здесь).
	if _, err := s.recalcPosition(ctx, positionID, false); err != nil {
		return err
	}

	if openFilled.Sign() > 0 && closedTotal.LessThan(openFilled) {
		// Частичное закрытие (Σfill закрывающих < объёма открывающей): рассинхрон объёмов входа/выхода.
		// Метрики/агрегаты посчитаны честно по фактическому объёму выхода; финальная сверка и КРИТИЧЕСКАЯ
		// эскалация — на догоне трейдов (AC-EDGE.5, треб. 19): остаток открывающей мог исполниться отдельными
		// трейдами, ещё не доехавшими (две независимые ленты).
		s.book.logger.Warn("close order filled with volume mismatch (partial close): escalate on trade catch-up",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
			zap.String("symbol", p.Symbol), zap.String("position_id", positionID),
			zap.String("order_id", ev.OrderID), zap.String("open_filled", openFilled.String()), zap.String("close_filled", closedTotal.String()))
		return nil
	}

	s.book.logger.Info("position closed by stream close fill",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", positionID),
		zap.String("order_id", ev.OrderID), zap.String("status", store.PositionStatusClosed))
	return nil
}

// fillBreakdown раскладывает исполненные объёмы позиции по заявкам (write-through filled, треб. 15):
// openFilled — объём открывающей заявки (сторона == p.Side); closedTotal — Σ объёмов закрывающих
// (противоположная сторона). Остаток = openFilled − closedTotal.
func (s *bookSegment) fillBreakdown(ctx context.Context, p *store.FinamPosition) (openFilled, closedTotal decimal.Decimal, err error) {
	orders, err := s.book.localOrders.ListKnownOrders(ctx, p.ID)
	if err != nil {
		return decimal.Zero, decimal.Zero, errors.Wrapf(err, "failed to read orders for position %s", p.ID)
	}
	openFilled = decimal.Zero
	closedTotal = decimal.Zero
	for _, o := range orders {
		if o.Side == nil {
			return decimal.Zero, decimal.Zero, &types.IdentityError{Kind: types.ErrLegacyIdentityUnresolved, Reason: "known order has no side attribution"}
		}
		filled := knownOrderFill(o)
		switch *o.Side {
		case p.Side:
			if filled.GreaterThan(openFilled) {
				openFilled = filled
			}
		case opposite(p.Side):
			closedTotal = closedTotal.Add(filled)
		}
	}
	return openFilled, closedTotal, nil
}

// applyCloseRejected — терминальная неисполненная закрывающая заявка (отказ/без сделок): closing → open
// (RevertClosing), close_order_id очищен (AC-EDGE-STREAM.3). Уже open → no-op.
// applyCloseRejected — терминальная-неисполненная закрывающая заявка (REJECTED/CANCELED с fill=0) для
// closing-позиции: штатно принятый, но не исполненный близ. t-43 (T-4.1, баг (c)): единая семантика со
// сверка-путём — RevertClosing → open (позиция снова открыта, НЕ failed — прямого closing→failed нет,
// T-4.2) + КРИТИЧЕСКАЯ эскалация: возвращаем ошибку (вместо прежнего тихого nil), выше по цепочке
// ApplyOrderState она эскалирует робота (фасад останавливает) для ручного разбора.
func (s *bookSegment) applyCloseRejected(ctx context.Context, p *store.FinamPosition, positionID string, ref types.OrderRef) error {
	result, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: positionID, RobotID: s.robotID, Operation: store.PositionTransitionRevertClosing,
		ExpectedOrderRef: &ref,
	})
	if err != nil {
		return errors.Wrapf(err, "failed to revert rejected close position %s to open", positionID)
	}
	if result.Position == nil || result.Position.ID != positionID || result.Position.RobotID != s.robotID || result.Position.Status != store.PositionStatusOpen {
		return store.ErrPositionTransitionConflict
	}
	s.segMu.Lock()
	s.syncCanonicalPositionLocked(result.Position)
	s.segMu.Unlock()
	s.syncPositionSizeMetric(p.Symbol)
	s.book.logger.Warn("close order rejected, position reverted to open + critical escalation (stream)",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", positionID),
		zap.String("status", store.PositionStatusOpen))
	return errors.Errorf("close order rejected for closing position %s: escalation (T-4)", positionID)
}
