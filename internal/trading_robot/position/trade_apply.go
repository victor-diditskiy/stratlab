// trade_apply.go — применение фактов исполнений (трейд-лента finam_trades, t-34 phase-4): единый
// идемпотентный путь TradeStreamHandler'а и восстановления ReconcileFromTrades к ядру. Единый автор
// агрегирующих метрик позиции (profit/цены исполнения/slippage, треб. 8/20); статус-лента метрик НЕ пишет.
//
// Поток: атрибуция (task-4.1) → вставка трейда идемпотентно по trade_id (task-4.2) → на точках пересчёта
// (task-4.3) полный детерминированный пересчёт агрегатов из трейдов. Точки: (а) сохранение трейда при
// УЖЕ закрытой позиции (догон задним числом), (б) переход в closed (ClosePosition) — финализация (в
// order_apply.go). Классификация вход/выход — ленивая производная (по order_id ↔ open/close_order_id),
// НЕ хранится, вычисляется на пересчёте (треб. 11).
//
// Консистентность двух лент — per-position мьютекс сегмента (AC-ERR.5, task-4.5); внешних broker-RPC
// под локом нет.
package position

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/attribution"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// syncTolerance — порог полноты/баланса объёмов (R4.2, треб. 12/15/19): tol = 0.01% относительный.
// Сравнение десятичное; база — size (для входа) либо бóльшая из сумм (для баланса сторон).
const syncTolerance = "0.0001"

// ApplyTrade согласует typed lookup, comment и сохранённую позицию до записи факта.
// Ошибки lookup/refusal возвращаются без fallback; broker symbol/side сохраняются из события.
// Только новый committed trade создаёт сегмент и запускает пересчёт. Replay остаётся no-op.
func (b *PositionBook) ApplyTrade(ctx context.Context, ev *events.TradeEvent) error {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return err
	}
	_, err := b.applyTradeOutcome(ctx, ev)
	return err
}

// applyTradeOutcome отличает новое исполнение от replay и стороннего события для recovery.
func (b *PositionBook) applyTradeOutcome(ctx context.Context, ev *events.TradeEvent) (applied bool, outcomeErr error) {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return false, err
	}
	applied, _, outcomeErr = b.applyTradeOutcomeClassified(ctx, ev)
	return applied, outcomeErr
}

// applyTradeOutcomeClassified различает replay и факт, который нельзя
// атрибутировать позиции. Live-путь сохраняет прежнее поведение игнорирования
// сторонних сделок; account catch-up обязан сообщить такой факт как неполный.
func (b *PositionBook) applyTradeOutcomeClassified(ctx context.Context, ev *events.TradeEvent) (applied, unattributed bool, outcomeErr error) {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return false, false, err
	}
	var attributedPosition *store.FinamPosition
	defer func() {
		if ev == nil || outcomeErr == nil || b.logger == nil {
			return
		}
		reason := ""
		switch {
		case errors.Is(outcomeErr, types.ErrContentConflict):
			reason = "content_conflict"
		case errors.Is(outcomeErr, types.ErrIdentityConflict):
			reason = "identity_conflict"
		case errors.Is(outcomeErr, types.ErrOwnerMismatch):
			reason = "owner_mismatch"
		}
		if reason == "" {
			return
		}
		fields := []zap.Field{zap.String("account", ev.AccountID), zap.String("expected_account", b.accountID),
			zap.String("trade_id", ev.TradeID), zap.String("order_id", ev.OrderID), zap.String("reason", reason), zap.Error(outcomeErr)}
		var contentConflict *types.ContentConflictError
		if errors.As(outcomeErr, &contentConflict) && len(contentConflict.Mismatches) > 0 {
			fields = append(fields, zap.Any("content_mismatches", contentConflict.Mismatches))
		}
		if attributedPosition != nil {
			fields = append(fields, zap.String("robot_id", attributedPosition.RobotID), zap.String("position_id", attributedPosition.ID))
		}
		b.logger.Error("trade identity refused", fields...)
	}()
	if ev == nil {
		return false, false, errors.New("ApplyTrade: nil trade event")
	}
	if err := types.ValidateAccountID(ev.AccountID); err != nil {
		return false, false, err
	}
	if ev.AccountID != b.accountID {
		return false, false, &types.OwnerMismatchError{Entity: "trade event"}
	}
	if resolver := b.lateResolverOrNil(); resolver != nil && !attribution.IsGuardedApply(ctx, ev) {
		guard, ok := resolver.(interface {
			ApplyStored(context.Context, string, string) (bool, bool, error)
		})
		if !ok {
			return false, false, errors.New("raw trade attribution guard unavailable")
		}
		return guard.ApplyStored(ctx, b.accountID, ev.TradeID)
	}
	trades, err := b.tradeStore()
	if err != nil {
		return false, false, errors.Wrap(err, "CRITICAL failed to apply trade (trade store unwired)")
	}

	att, p, err := b.resolveAttribution(ctx, ev.OrderID, ev.Comment, ev.Symbol, sideString(ev.Side))
	attributedPosition = p
	if err != nil {
		return false, false, err
	}
	if ev.RawNumbers != nil && (p != nil || att.identityID != uuid.Nil) {
		price, quantity, conversionErr := ev.RawNumbers.LegacyValues()
		if conversionErr != nil {
			return false, false, conversionErr
		}
		copyEvent := *ev
		copyEvent.Price, copyEvent.Size = price, quantity
		ev = &copyEvent
	}
	orphanInserted := false
	var unlockPosition func()
	defer func() {
		if unlockPosition != nil {
			unlockPosition()
		}
	}()
	if p == nil {
		// Existing exact orphan replay must be recognized before the missing-position parent check.
		// A new fact still cannot be inserted without a present, fully attributed position.
		if att.identityID == uuid.Nil || att.positionID == "" || att.robotID == "" {
			b.tradeLensOrNil().TradeRejectedExternal("unknown", 1)
			return false, true, nil
		}
		t := &store.FinamTrade{AccountID: b.accountID, TradeID: ev.TradeID, OrderID: ev.OrderID,
			OrderIdentityID: &att.identityID, PositionID: att.positionID, Comment: ev.Comment,
			RobotID: ptrStr(att.robotID), RunID: att.runID, Symbol: ev.Symbol, Side: sideString(ev.Side), Price: ev.Price,
			Size: ev.Size, TransactAt: ev.TransactAt}
		// Exact orphan replay must be checked before a parent read or segment creation, but it
		// still participates in the same per-position order as stream/result applies.
		unlockPosition = b.lockPosition(att.positionID)
		outcome, replayErr := trades.InsertOutcome(ctx, t)
		if replayErr != nil {
			unlockPosition()
			unlockPosition = nil
			if errors.Is(replayErr, store.ErrPositionNotFound) || errors.Is(replayErr, types.ErrNotFound) {
				b.tradeLensOrNil().TradeRejectedExternal("unknown", 1)
				return false, true, nil
			}
			if isIdentityRefusal(replayErr) {
				return false, false, errors.Wrap(replayErr, "orphan trade replay refused")
			}
			return false, false, errors.Wrapf(replayErr, "inspect orphan trade replay %s", ev.TradeID)
		}
		if outcome != store.TradeInserted {
			unlockPosition()
			unlockPosition = nil
			b.tradeLensOrNil().TradeReplayed()
			return false, false, nil
		}
		orphanInserted = true
		p, err = b.positions.GetPositionByID(ctx, att.positionID)
		if err != nil || p == nil {
			unlockPosition()
			unlockPosition = nil
			if err == nil {
				err = types.ErrIdentityConflict
			}
			return true, false, errors.Wrapf(err, "trade %s inserted but its position could not be reread", ev.TradeID)
		}
	}
	if p.ID != att.positionID || p.RobotID != att.robotID {
		return false, false, &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "trade position differs from resolved canonical attribution"}
	}
	var identityID *uuid.UUID
	if att.identityID != uuid.Nil {
		identityID = &att.identityID
	}
	t := &store.FinamTrade{AccountID: b.accountID, TradeID: ev.TradeID, OrderID: ev.OrderID,
		OrderIdentityID: identityID, PositionID: p.ID, Comment: ev.Comment, RobotID: ptrStr(p.RobotID), RunID: att.runID,
		Symbol: ev.Symbol, Side: sideString(ev.Side), Price: ev.Price, Size: ev.Size, TransactAt: ev.TransactAt}
	inserted := orphanInserted
	if !inserted {
		attempts, base, cap := b.tradeRecoveryBudgetOrDef()
		inserted, p, unlockPosition, err = b.insertTradeWithPositionLock(ctx, trades, t, att.positionID, att.robotID,
			attempts, base, cap, b.tradePersistWait)
		if err != nil {
			if ctx.Err() != nil {
				return false, false, errors.Wrap(ctx.Err(), "trade persist aborted during shutdown")
			}
			if isIdentityRefusal(err) {
				return false, false, errors.Wrap(err, "trade identity refused")
			}
			b.tradeLensOrNil().TradePersistFail(att.robotID)
			persistErr := errors.Wrapf(err, "CRITICAL failed to insert trade %s", ev.TradeID)
			b.escalateCritical(persistErr)
			b.escalateFatalPersist(persistErr)
			return false, false, persistErr
		}
		if !inserted {
			b.tradeLensOrNil().TradeReplayed()
			return false, false, nil
		}
	}
	// Только committed новый факт разрешает создание сегмента и финансовый apply.
	seg := b.Segment(att.robotID)
	b.tradeLensOrNil().TradeLagObserve(att.robotID, time.Since(ev.TransactAt).Seconds())
	_, err = seg.recalcPosition(ctx, p.ID, true)
	return true, false, err
}

type tradeIdentity struct {
	robotID    string
	runID      *string
	positionID string
	side       string
	identityID uuid.UUID
}

// insertTradeWithRetry — bounded-ретрай вставки трейда (t-34/8.3, AC-ERR.1): attempts попыток с
// экспоненциальным backoff base→×2, cap (из конфига recovery, 8.6) перед фатальной эскалацией
// (escalateFatalPersist). Идемпотентность по trade_id сохраняется: ON CONFLICT DO NOTHING — вставка
// возвращает (false, nil), что для нас корректный дедуп, его не ретраируем.
func insertTradeWithRetry(ctx context.Context, trades tradesStore, t *store.FinamTrade, attempts int, base, cap time.Duration) (bool, error) {
	return insertTradeWithRetryWait(ctx, trades, t, attempts, base, cap, nil)
}

// insertTradeWithPositionLock owns one attempt at a time. On retry it releases the shared
// position lock before waiting, then reacquires and rereads the scoped position before inserting.
// A successful insert returns with the lock held so the caller can apply aggregates atomically
// with respect to order/result transitions. Duplicate and error outcomes return unlocked.
func (b *PositionBook) insertTradeWithPositionLock(ctx context.Context, trades tradesStore, trade *store.FinamTrade,
	positionID, robotID string, attempts int, base, cap time.Duration,
	wait func(context.Context, time.Duration) error) (bool, *store.FinamPosition, func(), error) {
	if wait == nil {
		wait = waitTradePersistRetry
	}
	if attempts <= 0 {
		attempts = 3
	}
	backoff := base
	unlock := b.lockPosition(positionID)
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			unlock()
			return false, nil, nil, err
		}
		current, err := b.positions.GetPositionByID(ctx, positionID)
		if err != nil {
			unlock()
			return false, nil, nil, errors.Wrapf(err, "reread position %s before trade attempt", positionID)
		}
		if current == nil || current.ID != positionID || current.RobotID != robotID || current.AccountID != b.accountID {
			unlock()
			return false, nil, nil, &types.IdentityError{Kind: types.ErrIdentityConflict,
				Reason: "trade position owner changed before insert attempt"}
		}
		outcome, insertErr := trades.InsertOutcome(ctx, trade)
		if insertErr == nil {
			if outcome != store.TradeInserted {
				unlock()
				return false, current, nil, nil
			}
			return true, current, unlock, nil
		}
		if isIdentityRefusal(insertErr) || attempt == attempts {
			unlock()
			return false, nil, nil, insertErr
		}
		unlock()
		if waitErr := wait(ctx, backoff); waitErr != nil {
			return false, nil, nil, waitErr
		}
		backoff *= 2
		if backoff > cap {
			backoff = cap
		}
		unlock = b.lockPosition(positionID)
	}
	unlock()
	return false, nil, nil, errors.New("unreachable: insertTradeWithPositionLock loop exhausted")
}

func waitTradePersistRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func insertTradeWithRetryWait(ctx context.Context, trades tradesStore, t *store.FinamTrade, attempts int, base, cap time.Duration, wait func(context.Context, time.Duration) error) (bool, error) {
	if wait == nil {
		wait = waitTradePersistRetry
	}
	if attempts <= 0 {
		attempts = 3
	}
	backoff := base
	for i := 1; i <= attempts; i++ {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		outcome, err := trades.InsertOutcome(ctx, t)
		if err == nil {
			return outcome == store.TradeInserted, nil
		}
		if isIdentityRefusal(err) {
			return false, err
		}
		if i == attempts {
			return false, err
		}
		if err := wait(ctx, backoff); err != nil {
			return false, err
		}
		backoff *= 2
		if backoff > cap {
			backoff = cap
		}
	}
	return false, errors.New("unreachable: insertTradeWithRetry loop exhausted")
}

// ——— Пересчёт агрегатов (task-4.3) ———

// tradeLens — результат пересчёта: посчитанные метрики позиции, суммы классифицированных трейдов
// и сводка неклассифицированных (для метрик треб. 21 / п.9 ревью).
type tradeLens struct {
	metrics  store.PositionMetrics
	entryQty decimal.Decimal // Σ size трейдов открывающей (для полноты/баланса)
	exitQty  decimal.Decimal // Σ size трейдов закрывающей
	entryOK  bool            // есть классифицированные входные трейды
	exitOK   bool            // есть классифицированные выходные трейды
	// Неклассифицированные трейды (order_id не совпал ни с open, ни с close): только хранятся,
	// в метрики/сверку не входят (треб. 11); объём — для diagnostics (треб. 21).
	unclassifiedN   int     // число неклассифицированных
	unclassifiedQty float64 // Σ их size
}

// recalcPosition — полный детерминированный пересчёт агрегатов позиции из трейд-ленты на точке
// пересчёта (t-34 task-4.3, треб. 12; idempotent по trade_id). Агрегаты пишутся ТОЛЬКО для закрытой
// позиции (NULL-семантика открытой/draft→failed, AC-EDGE.3/4); пустой набор трейдов — корректный вход.
// escalate=true — после записи проверяется рассинхрон объёмов открытия/закрытия по трейдам ПОСЛЕ
// сходимости полноты (AC-ERR.6/треб. 19): только когда обе стороны представлены трейдами И полнота
// выходной заявки достигнута по инварианту §9 (Σ exit == filled закрывающей в пределах tol). Пустая
// сторона (трейды в пути, AC-EDGE.13) — НЕ эскалация; значение точки (б) эскалации НЕ подлежит
// (передаётся escalate=false из applyCloseFilled).
func (s *bookSegment) recalcPosition(ctx context.Context, positionID string, escalate bool) (tradeLens, error) {
	var lens tradeLens
	p, err := s.book.positions.GetPositionByID(ctx, positionID)
	if err != nil {
		return lens, errors.Wrapf(err, "failed to read position %s for recalc", positionID)
	}
	if p == nil || p.Status != store.PositionStatusClosed {
		return lens, nil // агрегаты NULL до закрытия (AC-EDGE.3); нет позиции — no-op
	}
	// Unknown history/ref запрещает любые derived reads/writes и quality/health effects.
	if err := s.book.localOrders.CheckLegacyPosition(ctx, positionID); err != nil {
		return lens, errors.Wrapf(err, "check position completeness before recalc for %s", positionID)
	}
	// Нил-безопасный доступ к трейд-ленте (п.1 logs_panic_research.md): в отличие от ApplyTrade
	// используется защищённый tradeStore() вместо прямого s.book.trades — отсутствие провязки
	// (unit/регресс DI/subset) возвращает ошибку, а НЕ роняет процесс nil-паникой на закрытии (AC-ERR.1).
	st, err := s.book.tradeStore()
	if err != nil {
		return lens, err
	}
	trades, err := st.FindByPositionID(ctx, positionID)
	if err != nil {
		return lens, errors.Wrapf(err, "failed to read trades for position %s recalc", positionID)
	}
	lens = computeTradeLens(p, trades)
	if err := s.book.positions.UpdatePositionMetrics(ctx, positionID, lens.metrics); err != nil {
		return lens, errors.Wrapf(err, "failed to write position metrics for %s", positionID)
	}

	// Наблюдаемость трейд-ленты (t-34, task-6.4/треб. 21): неклассифицированные, качество исполнения,
	// частичное открытие. Только закрытая позиция (мы здесь по инварианту p.Status == closed).
	// 8.4: состояния унклассифицированности/частичности — Game Set-семантика (gauge 1/0), не внеш. Inc:
	// факт «не сведено» должен отображаться только пока оно актуально, а не накапливаться (п.9 ревью).
	rec := s.book.tradeLensOrNil()
	// (8.4/§9): текущее ЧИСЛО неклассифицированных трейдов позиции (Set, не Inc) — уровень отражает объём.
	rec.TradeUnclassified(p.RobotID, lens.unclassifiedN)
	if lens.metrics.SlippageEntry != nil && lens.metrics.SlippageExit != nil && lens.metrics.Profit != nil {
		// (t-34/8.5): lag отсюда убран — наблюдается на применяющем пути (applyTrade, TradeLagObserve).
		rec.TradeQualityObserve(p.RobotID, p.Symbol, *lens.metrics.SlippageEntry, *lens.metrics.SlippageExit, *lens.metrics.Profit)
	}
	if p.Size != nil && lens.entryOK {
		// Частичное открытие (AC-EDGE.13/треб. 15): |Σ входных − size| > tol·size → WARN, не эскалация.
		lensAbs, sizeAbs := lens.entryQty.Abs(), p.Size.Abs()
		lensF, _ := lensAbs.Float64()
		sizeF, _ := sizeAbs.Float64()
		rec.TradePartialEntrySet(p.RobotID, math.Abs(lensF-sizeF) > 0.0001*sizeF) // Set-состояние (8.4)
	}

	// Сходимость полноты и баланс сторон (AC-ERR.6/треб. 19): рассинхрон после сходимости — реальный
	// разрыв (эскалация); фиксируем и в метриках (volume_mismatch + unconverged).
	if escalate && s.syncMismatch(ctx, p, trades, lens) {
		rec.TradeVolumeMismatch(p.RobotID)
		rec.TradeUnconvergedSet(p.RobotID, true) // 8.4: gauge Set-state, не Inc
		syncErr := errors.Errorf(
			"CRITICAL trade volume sync mismatch position %s: sum_entry=%s sum_exit=%s",
			positionID, lens.entryQty.String(), lens.exitQty.String())
		s.book.escalateCritical(syncErr) // → readiness-деградация TradeLensOK=false (Доработка 4)
		return lens, syncErr
	}
	// (t-34/8.2): сходимость трейд-ленты → ре-арм readiness-флага TradeLensOK=true (SetOnTradeLensHealthy).
	// На эскалированном пути флаг НЕ сбрасывается сюда — эскалация всегда возвращается раньше.
	rec.TradeUnconvergedSet(p.RobotID, false)
	s.book.tradeLensHealthyOrNil()
	return lens, nil
}

// computeTradeLens считает агрегаты позиции из классифицированных трейдов (закрытая позиция).
// Классификация канонична по identity при наличии обеих ссылок; raw OrderID остаётся совместимым
// fallback для сохранённых legacy trade rows без identity link.
func computeTradeLens(p *store.FinamPosition, trades []*store.FinamTrade) tradeLens {
	var lens tradeLens
	var entry, exit []*store.FinamTrade
	for _, t := range trades {
		switch {
		case tradeMatchesOrder(t, p.OpenOrderID, p.OpenOrderIdentityID):
			entry = append(entry, t)
		case tradeMatchesOrder(t, p.CloseOrderID, p.CloseOrderIdentityID):
			exit = append(exit, t)
		default: // неклассифицированный — только хранение (AC-EDGE.1); учитываем для diagnostics (треб. 11/21)
			lens.unclassifiedN++
			q, _ := t.Size.Float64()
			lens.unclassifiedQty += q
		}
	}

	if vw, qty, ok := vwap(entry); ok {
		lens.entryOK, lens.entryQty = true, qty
		v := vw
		lens.metrics.EntryFillPrice = &v
		if p.SignalEntryPrice != nil {
			sp := math.Abs(vw - *p.SignalEntryPrice)
			lens.metrics.SlippageEntry = &sp
		}
	}
	if vw, qty, ok := vwap(exit); ok {
		lens.exitOK, lens.exitQty = true, qty
		v := vw
		lens.metrics.ExitFillPrice = &v
		if p.SignalExitPrice != nil {
			sp := math.Abs(vw - *p.SignalExitPrice)
			lens.metrics.SlippageExit = &sp
		}
		// profit по фактически исполненному объёму выхода (qty_filled); long (exit−entry)·q,
		// short (entry−exit)·q (треб. 7/AC-HAPPY.6). Без entryVWAP (нет входных трейдов) — profit NULL.
		if lens.metrics.EntryFillPrice != nil {
			eq, _ := qty.Float64()
			var pr float64
			if p.Side == "SELL" {
				pr = (*lens.metrics.EntryFillPrice - vw) * eq
			} else {
				pr = (vw - *lens.metrics.EntryFillPrice) * eq
			}
			lens.metrics.Profit = &pr
		}
	}
	return lens
}

// vwap возвращает средневзвешенную по объёму цену набора трейдов (float) и суммарный объём (decimal).
// Пустой набор → has=false (метрики стороны остаются NULL, AC-EDGE.13).
func vwap(trades []*store.FinamTrade) (vw float64, qty decimal.Decimal, has bool) {
	var num decimal.Decimal
	qty = decimal.Zero
	for _, t := range trades {
		num = num.Add(decimal.NewFromFloat(t.Price).Mul(t.Size))
		qty = qty.Add(t.Size)
	}
	if qty.Sign() <= 0 {
		return 0, decimal.Zero, false
	}
	v, _ := num.Div(qty).Float64()
	return v, qty, true
}

// syncMismatch — рассинхрон объёмов открытия/закрытия по трейдам ПОСЛЕ сходимости полноты (AC-ERR.6,
// треб. 15/19). Возвращает true только при: обе стороны представлены классифицированными трейдами И
// полнота выходной заявки достигнута по инварианту §9 (Σ exit == filled закрывающей в пределах tol,
// где filled — write-through из статус-ленты, терминально известная мгновенно). Пока инвариант не
// выполнен — трейды считаются ещё в пути (AC-EDGE.13), сверка/эскалация откладываются.
func (s *bookSegment) syncMismatch(ctx context.Context, p *store.FinamPosition, trades []*store.FinamTrade, lens tradeLens) bool {
	if !lens.entryOK || !lens.exitOK {
		return false
	}
	// Инвариант §9 (треб. 19): полнота прихода трейдов закрывающей заявки
	// |Σ size(exit) − filled(close_order)| ≤ 0.0001·filled, где filled — исполненный объём закрывающей
	// заявки из локальной finam_orders (write-through статус-ленты; терминально известен мгновенно).
	closeFilled, err := s.closeOrderFilled(ctx, p)
	if err != nil || closeFilled.Sign() <= 0 {
		return false // данных о полноте нет — не эскалируем (трейды могут быть в пути, AC-EDGE.13)
	}
	sumExit := sumOrderSize(trades, p.CloseOrderID, p.CloseOrderIdentityID)
	tolFilled := closeFilled.Mul(decimal.RequireFromString(syncTolerance))
	if sumExit.Sub(closeFilled).Abs().GreaterThan(tolFilled) {
		return false // выходные трейды ещё не доехали — эскалацию откладываем
	}
	// После сходимости полноты — сам баланс объёмов (AC-ERR.6/треб. 15): |Σвх − Σвых| > 0.0001·max.
	base := maxDec(lens.entryQty, lens.exitQty)
	if base.Sign() <= 0 {
		return false
	}
	tol := base.Mul(decimal.RequireFromString(syncTolerance))
	diff := lens.entryQty.Sub(lens.exitQty).Abs()
	return diff.GreaterThan(tol)
}

// closeOrderFilled — исполненный объём закрывающей заявки позиции (сторона, противоположная p.Side),
// из write-through finam_orders (статус-лента знает его терминально, треб. 19).
func (s *bookSegment) closeOrderFilled(ctx context.Context, p *store.FinamPosition) (decimal.Decimal, error) {
	orders, err := s.book.localOrders.ListKnownOrders(ctx, p.ID)
	if err != nil {
		return decimal.Zero, errors.Wrapf(err, "failed to read orders for convergence check position %s", p.ID)
	}
	var closeFilled decimal.Decimal
	for _, o := range orders {
		if o.Side != nil && *o.Side == opposite(p.Side) && knownOrderFill(o).GreaterThan(closeFilled) {
			closeFilled = knownOrderFill(o)
		}
	}
	return closeFilled, nil
}

func knownOrderFill(order store.KnownOrder) decimal.Decimal {
	var filled decimal.Decimal
	if order.ObservedFilledQuantity.Present {
		filled = order.ObservedFilledQuantity.Value
	}
	if order.Payload != nil && order.Payload.FilledQuantityPresent && order.Payload.FilledQuantity.GreaterThan(filled) {
		filled = order.Payload.FilledQuantity
	}
	return filled
}

// sumOrderSize суммирует объёмы трейдов, чей order_id совпадает с заданным (открывающей/закрывающей).
func sumOrderSize(trades []*store.FinamTrade, orderID *string, identityID *uuid.UUID) decimal.Decimal {
	var sum decimal.Decimal
	for _, t := range trades {
		if tradeMatchesOrder(t, orderID, identityID) {
			sum = sum.Add(t.Size)
		}
	}
	return sum
}

func tradeMatchesOrder(trade *store.FinamTrade, orderID *string, identityID *uuid.UUID) bool {
	if trade == nil {
		return false
	}
	if identityID != nil && trade.OrderIdentityID != nil {
		return *identityID == *trade.OrderIdentityID
	}
	return orderID != nil && *orderID != "" && trade.OrderID == *orderID
}

func maxDec(a, b decimal.Decimal) decimal.Decimal {
	if a.GreaterThanOrEqual(b) {
		return a
	}
	return b
}
