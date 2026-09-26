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

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// syncTolerance — порог полноты/баланса объёмов (R4.2, треб. 12/15/19): tol = 0.01% относительный.
// Сравнение десятичное; база — size (для входа) либо бóльшая из сумм (для баланса сторон).
const syncTolerance = "0.0001"

// ApplyTrade применяет факт исполнения (стрим сделок/восстановление) к позиции сегмента нужного робота.
// Каскад атрибуции (task-4.1, треб. 10): order_id → localOrders.GetOrderByID; фолбэк — метка comment
// (robotID:positionID:side) через parseOrderLabel. Side в атрибуции НЕ участвует (AC-EDGE.11).
// Нерезолвимое обоими способами → лог сторонней сделки, строка НЕ создаётся (AC-EDGE.8). Ошибка —
// только при критическом сбое персиста/пересчёта (AC-ERR.1) либо невосстановимом рассинхроне (AC-ERR.6).
func (b *PositionBook) ApplyTrade(ctx context.Context, ev *events.TradeEvent) error {
	if ev == nil {
		return errors.New("ApplyTrade: nil trade event")
	}
	trades, err := b.tradeStore()
	if err != nil {
		return errors.Wrap(err, "CRITICAL failed to apply trade (trade store unwired)")
	}

	att, ok := b.attributeTrade(ctx, ev)
	if !ok {
		b.tradeLensOrNil().TradeRejectedExternal("unknown", 1) // сторонний/нерезолвимый (AC-EDGE.8, треб. 21); robot неизвестен
		b.logger.Info("external trade ignored (not attributable)",
			zap.String("trade_id", ev.TradeID), zap.String("order_id", ev.OrderID),
			zap.String("symbol", ev.Symbol), zap.String("comment", ev.Comment))
		return nil
	}

	seg, known := b.segmentOf(att.robotID)
	if !known {
		// Легитимность метки по позиции в БД (как ApplyOrderState): если позиция существует и RobotID
		// совпадает — создаём сегмент (Segment идемпотентен); чужая/отсутствующая — прежний ignored (AC-EDGE.8).
		p, err := b.positions.GetPositionByID(ctx, att.positionID)
		if err != nil {
			return errors.Wrapf(err, "failed to read position %s for unknown-robot trade event", att.positionID)
		}
		if p == nil || p.RobotID == "" || p.RobotID != att.robotID {
			b.logger.Debug("trade ignored: unknown robot (position not confirmed)",
				zap.String("robot_id", att.robotID), zap.String("position_id", att.positionID),
				zap.String("order_id", ev.OrderID), zap.String("trade_id", ev.TradeID))
			return nil
		}
		seg = b.Segment(att.robotID)
	}
	return seg.applyTrade(ctx, ev, att, trades)
}

// tradeIdentity — результат атрибуции трейда: робот и позиция, к которым он отнесён.
type tradeIdentity struct {
	robotID    string
	positionID string
}

// attributeTrade реализует каскад атрибуции (task-4.1, треб. 10): приоритет order_id→localOrders,
// фолбэк — метка comment. Возвращает (identity, true) либо (zero, false) для сторонней сделки.
// Сбой чтения локальной заявки — НЕ эскалация (best-effort, AC-ERR.4): переходим к фолбэку по метке.
func (b *PositionBook) attributeTrade(ctx context.Context, ev *events.TradeEvent) (tradeIdentity, bool) {
	// (1) order_id → локальная finam_orders (executor пишет robot_id/position_id/side при создании заявки);
	o, err := b.localOrders.GetOrderByID(ctx, ev.OrderID, "")
	if err == nil && o != nil && o.RobotID != nil && o.PositionID != "" {
		b.tradeLensOrNil().TradeAttributed(*o.RobotID, "order_id") // приоритет каскада (треб. 10)
		return tradeIdentity{robotID: *o.RobotID, positionID: o.PositionID}, true
	}
	if err != nil {
		// Сбой чтения БД — не эскалируем: пробуем фолбэк по метке (AC-ERR.4); если метка тоже не
		// резолвится — сойдётся фоновой сверкой, критической остановки нет.
		b.logger.Warn("trade attribute: local order lookup failed, fallback to label",
			zap.String("order_id", ev.OrderID), zap.String("trade_id", ev.TradeID), zap.Error(err))
	}

	// (2) Фолбэк — метка comment robotID:positionID:side; позиция существует (AC-HAPPY.4).
	if robotID, positionID, _, ok := parseOrderLabel(ev.Comment); ok && robotID != "" && positionID != "" {
		if p, gerr := b.positions.GetPositionByID(ctx, positionID); gerr == nil && p != nil && p.RobotID == robotID {
			b.tradeLensOrNil().TradeAttributed(robotID, "comment") // фолбэк каскада (треб. 10)
			return tradeIdentity{robotID: robotID, positionID: positionID}, true
		}
	}
	return tradeIdentity{}, false
}

// applyTrade — монотонное применение одного факта исполнения к позиции сегмента (под per-position
// локом). Вставка идемпотентна по trade_id (AC-EDGE.10): дубль из другого источника/реплея не плодит
// строку. position_id NOT NULL — всегда (инвариант AC-EDGE.12). На трейде закрытой позиции — точка
// пересчёта (а) «догон» с проверкой рассинхрона объёмов (AC-ERR.6).
func (s *bookSegment) applyTrade(ctx context.Context, ev *events.TradeEvent, att tradeIdentity, trades tradesStore) error {
	unlock := s.lockPosition(att.positionID) // сериализация с order-стримом (AC-ERR.5)
	defer unlock()

	p, err := s.book.positions.GetPositionByID(ctx, att.positionID)
	if err != nil {
		return errors.Wrapf(err, "failed to read position %s for trade", att.positionID)
	}
	if p == nil {
		s.book.logger.Debug("trade ignored: unknown position",
			zap.String("robot_id", s.robotID), zap.String("position_id", att.positionID),
			zap.String("order_id", ev.OrderID), zap.String("trade_id", ev.TradeID))
		return nil
	}

	t := &store.FinamTrade{
		TradeID:    ev.TradeID,
		OrderID:    ev.OrderID,
		PositionID: att.positionID,
		Comment:    ev.Comment,
		RobotID:    ptrStr(p.RobotID),
		RunID:      p.RunID,
		Symbol:     p.Symbol,
		Side:       sideString(ev.Side),
		Price:      ev.Price,
		Size:       ev.Size,
		TransactAt: ev.TransactAt,
	}
	// (t-34/8.3, AC-ERR.1): персист трейда — bounded-ретрай перед фатальной эскалацией. Параметры — из
	// конфига recovery (8.6); классификация транзиентности DB-INSERT для общего brokerretry.Retry (gRPC-коды)
	// — задел T-38/T-39, сейчас ретраим все ошибки в bounded-окне (факт не теряется на единичном флапе БД).
	trAttempts, trBase, trCap := s.book.tradeRecoveryBudgetOrDef()
	inserted, err := insertTradeWithRetry(ctx, trades, t, trAttempts, trBase, trCap)
	if err != nil {
		if ctx.Err() != nil {
			// (§9/MINOR): отмена контекста во время ретрая = штатная остановка процесса (cancel → graceful),
			// а НЕ фатальный сбой персиста. Эскалировать стоп/readiness тут ложно: процесс и так гасится —
			// просто возвращаем ошибку отмены без «фальшивого» фатального стопа (AC-ERR.1 остаётся для
			// реального исчерпания bounded-окна на живом процессе).
			return errors.Wrap(ctx.Err(), "trade persist aborted during shutdown")
		}
		s.book.tradeLensOrNil().TradePersistFail(s.robotID)              // фатальный сбой персиста (AC-ERR.1, треб. 21)
		persistErr := errors.Wrapf(err, "CRITICAL failed to insert trade %s", ev.TradeID) // AC-ERR.1
		s.book.escalateCritical(persistErr)                             // → readiness-деградация TradeLensOK=false (Доработка 4)
		// 8.1 (AC-ERR.1): после bounded-ретрая персист так и не удался — РЕАЛЬНАЯ остановка процесса
		// (root cancel → graceful), а не только readiness. Факт исполнения не теряется молча.
		s.book.escalateFatalPersist(persistErr)
		return persistErr
	}
	if !inserted {
		s.book.tradeLensOrNil().TradeReplayed() // дубль trade_id — реплей/дедуп (AC-EDGE.10)
		return nil // дубль trade_id — уже применён (AC-EDGE.10)
	}

	// (t-34/8.5): задержка «исполнение − сигнал» наблюдается на ПРИМЕНЯЮЩЕМ пути (приход трейда), а не на
	// пересчёте — так латентность исполнения отражается в момент факта, а не ретропиксельно (п.8 ревью).
	s.book.tradeLensOrNil().TradeLagObserve(s.robotID, time.Since(ev.TransactAt).Seconds())

	// Точка пересчёта (а): сохранение трейда при УЖЕ закрытой позиции — догон финальных значений
	// (треб. 12, AC-HAPPY.8). Здесь же — проверка рассинхрона объёмов ПОСЛЕ сходимости полноты
	// (треб. 19/AC-ERR.6): escalate=true (в отличие от точки (б), где трейды ещё могут быть в пути).
	if p.Status == store.PositionStatusClosed {
		if _, err := s.recalcPosition(ctx, att.positionID, true); err != nil {
			return err
		}
	}
	return nil
}

// insertTradeWithRetry — bounded-ретрай вставки трейда (t-34/8.3, AC-ERR.1): attempts попыток с
// экспоненциальным backoff base→×2, cap (из конфига recovery, 8.6) перед фатальной эскалацией
// (escalateFatalPersist). Идемпотентность по trade_id сохраняется: ON CONFLICT DO NOTHING — вставка
// возвращает (false, nil), что для нас корректный дедуп, его не ретраируем.
func insertTradeWithRetry(ctx context.Context, trades tradesStore, t *store.FinamTrade, attempts int, base, cap time.Duration) (bool, error) {
	if attempts <= 0 {
		attempts = 3
	}
	backoff := base
	for i := 1; i <= attempts; i++ {
		inserted, err := trades.Insert(ctx, t)
		if err == nil {
			return inserted, nil
		}
		if i == attempts {
			return false, err
		}
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		case <-time.After(backoff):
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
	metrics store.PositionMetrics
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
// Классификация — производная (треб. 11): entry = order_id == open_order_id, exit = order_id ==
// close_order_id; неклассифицированные трейды в метрики не входят (пока связи нет — только сохраняются).
func computeTradeLens(p *store.FinamPosition, trades []*store.FinamTrade) tradeLens {
	var lens tradeLens
	var openOrderID, closeOrderID string
	if p.OpenOrderID != nil {
		openOrderID = *p.OpenOrderID
	}
	if p.CloseOrderID != nil {
		closeOrderID = *p.CloseOrderID
	}
	var entry, exit []*store.FinamTrade
	for _, t := range trades {
		switch {
		case openOrderID != "" && t.OrderID == openOrderID:
			entry = append(entry, t)
		case closeOrderID != "" && t.OrderID == closeOrderID:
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
	sumExit := sumOrderSize(trades, p.CloseOrderID)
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
	orders, err := s.book.localOrders.GetOrdersByPositionID(ctx, p.ID)
	if err != nil {
		return decimal.Zero, errors.Wrapf(err, "failed to read orders for convergence check position %s", p.ID)
	}
	var closeFilled decimal.Decimal
	for _, o := range orders {
		if o.Side == opposite(p.Side) && o.FilledQuantity.GreaterThan(closeFilled) {
			closeFilled = o.FilledQuantity
		}
	}
	return closeFilled, nil
}

// sumOrderSize суммирует объёмы трейдов, чей order_id совпадает с заданным (открывающей/закрывающей).
func sumOrderSize(trades []*store.FinamTrade, orderID *string) decimal.Decimal {
	if orderID == nil || *orderID == "" {
		return decimal.Zero
	}
	var sum decimal.Decimal
	for _, t := range trades {
		if t.OrderID == *orderID {
			sum = sum.Add(t.Size)
		}
	}
	return sum
}

func maxDec(a, b decimal.Decimal) decimal.Decimal {
	if a.GreaterThanOrEqual(b) {
		return a
	}
	return b
}
