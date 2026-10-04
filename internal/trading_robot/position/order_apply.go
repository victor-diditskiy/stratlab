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
)

// ReconcileFromOrders — fallback-сверка GetOrders (треб. 20/28/29, AC-HAPPY-STREAM.8): читает брокерские
// заявки счёта и применяет каждую ТОЙ ЖЕ монотонной/идемпотентной логикой, что и live-события стрима
// (ApplyOrderState). Восстанавливает события, пропущенные между реконнектами; классификация — только по
// фактическому статусу заявки, дата (в т.ч. вчерашние) не участвует (треб. 29). Транзиентные сбои
// GetOrders — ограниченный retry (как в restore, book_recovery.go). Ошибка — критическая (эскалация).
func (b *PositionBook) ReconcileFromOrders(ctx context.Context, accountID string) error {
	var resp []BrokerOrder
	var err error
	for attempt := 0; ; attempt++ {
		resp, err = b.orders.GetOrders(ctx, accountID)
		if err == nil {
			break
		}
		if attempt >= restoreOrdersMaxAttempts-1 || !brokerretry.IsTransient(ctx, err) {
			return errors.Wrapf(err, "CRITICAL failed to read broker orders for stream reconcile (after %d attempt(s))", attempt+1)
		}
		select {
		case <-ctx.Done():
			return errors.Wrap(ctx.Err(), "CRITICAL failed to read broker orders for stream reconcile (context canceled)")
		case <-time.After(restoreOrdersBackoff(attempt)):
		}
	}
	// t-32, Раздел 3 (AC-EDGE-RESTORE.1): первая УСПЕШНАЯ GetOrders-сверка снимает гейт reconciled у всех
	// роботов счёта (fallback-сходимость). Ниже применение фактов к событиям дополнительно снимает гейт
	// per-(robotID,symbol) по метке (applyOrderState → markReconciled).
	b.markAllReconciled()
	for _, bo := range resp {
		if err := b.ApplyOrderState(ctx, brokerOrderToEvent(accountID, bo)); err != nil {
			return err
		}
	}
	return nil
}

// ReconcileSymbol — фоновая сверка ОДНОГО символа робота (t-32, task-5.4): тяжёлое GetOrders-восстановление
// (RestorePositions, включая opening-ветку task-5.3) БЕЗ эскалации — ошибка возвращается, конвергенция
// НЕ фатальна. Успех (в т.ч. пустой активный инвентарь) снимает гейт reconciled символа (AC-EDGE-RESTORE.1).
func (b *PositionBook) ReconcileSymbol(ctx context.Context, robotID, accountID, symbol string) error {
	seg, ok := b.segmentOf(robotID)
	if !ok {
		return nil
	}
	if err := seg.RestorePositions(ctx, seg.runID, accountID, symbol); err != nil {
		return err
	}
	seg.markReconciled(symbol)
	return nil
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
func (b *PositionBook) markAllReconciled() {
	b.mu.Lock()
	segs := make([]*bookSegment, 0, len(b.segments))
	for _, seg := range b.segments {
		segs = append(segs, seg)
	}
	b.mu.Unlock()
	for _, seg := range segs {
		seg.markAllReconciled()
	}
}

// brokerOrderToEvent приводит срез брокерской заявки (GetOrders) к событию стрима — единый инпут
// ApplyOrderState: fallback и live-стрим применяются одним путём (треб. 28/29).
func brokerOrderToEvent(accountID string, bo BrokerOrder) events.OrderStateEvent {
	return events.OrderStateEvent{
		AccountID:      accountID,
		OrderID:        bo.ID,
		ExecID:         bo.ExecID, // связка OrderId/ExecId (t-42, баг №2): единый инпут с live-стримом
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

// ApplyOrderState применяет факт заявки счёта (стрим/GetOrders) к позиции сегмента нужного робота
// (треб. 24-26). Разбирает метку comment=robotID:positionID:side; робот неизвестен/метка не парсится/
// чужой робот → log + ignore без создания позиции (AC-EDGE-STREAM.1). Применение — монотонное
// (applyOrderState). Возвращает ошибку только при критическом сбое персиста перехода (фасад эскалирует).
func (b *PositionBook) ApplyOrderState(ctx context.Context, ev events.OrderStateEvent) error {
	robotID, positionID, side, ok := parseOrderLabel(ev.Comment)
	if !ok || robotID == "" || positionID == "" || side == "" {
		// Метка из comment недоступна: промежуточное событие стрима брокер может прислать без вложенного
		// order (OrderState.Order опционален, proto opt → convertOrderState даёт пустую comment), либо
		// брокер вообще не эхоит comment. Fallback — локальная finam_orders: executor пишет
		// robot_id/position_id/side при создании заявки (треб. 12b/12f), так что атрибуция не зависит от
		// брокера. Сбой чтения БД НЕ эскалируем — восстановление метки best-effort: позиция всё равно
		// сходится стримом с comment или фоновой сверкой GetOrders (ReconcileFromOrders/ReconcileSymbol).
		o, err := b.localOrders.GetOrderByID(ctx, ev.OrderID, ev.ExecID)
		if err == nil && o != nil && o.RobotID != nil && o.PositionID != "" && o.Side != "" {
			robotID, positionID, side = *o.RobotID, o.PositionID, o.Side
		} else {
			if err != nil {
				b.logger.Warn("order event not attributable: comment absent, local order lookup failed",
					zap.String("order_id", ev.OrderID), zap.String("status", ev.Status.String()), zap.Error(err))
			} else {
				b.logger.Debug("order event not attributable: comment absent and no local order",
					zap.String("order_id", ev.OrderID),
					zap.String("status", ev.Status.String()),
					zap.String("comment", ev.Comment),
					zap.Int64("filled_quantity", ev.FilledQuantity))
			}
			return nil
		}
	}
	seg, known := b.segmentOf(robotID)
	if !known {
		// Баг №3 (t-42): ранние prereplay-события на старте приходят до регистрации робота (создания его
		// сегмента фасадом). Раньше они молча терялись в `ignored: unknown robot`. Теперь подтверждаем
		// легитимность метки по позиции в БД: если позиция существует и RobotID == robotID — создаём
		// сегмент (Segment идемпотентен, фасад при старте переиспользует тот же сегмент) и применяем
		// событие монотонно (AC-HAPPY.5/6). Чужая/отсутствующая позиция — прежний `ignored`, сегмент не
		// плодится от мусорных меток (AC-EDGE-STREAM.1, AC-EDGE.3); сбой чтения позиции возвращается
		// ошибкой, событие не теряется тихо (AC-ERR.1).
		p, err := b.positions.GetPositionByID(ctx, positionID)
		if err != nil {
			return errors.Wrapf(err, "failed to read position %s for unknown-robot order event", positionID)
		}
		if p == nil || p.RobotID == "" || p.RobotID != robotID {
			b.logger.Debug("order event ignored: unknown robot (position not confirmed)",
				zap.String("robot_id", robotID), zap.String("position_id", positionID), zap.String("order_id", ev.OrderID))
			return nil
		}
		seg = b.Segment(robotID)
	}
	return seg.applyOrderState(ctx, ev, positionID, side)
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
func (s *bookSegment) applyOrderState(ctx context.Context, ev events.OrderStateEvent, positionID, side string) error {
	// t-34 task-4.5 (AC-ERR.5): per-position мьютекс сериализует с trade-стримом — обе ленты по одной
	// позиции не теряют обновлений друг друга; внешних broker-RPC под локом нет.
	unlock := s.lockPosition(positionID)
	defer unlock()

	s.segMu.Lock()
	p := s.byPos[positionID]
	s.segMu.Unlock()

	if p == nil {
		// Позиция не в каноне сегмента (например, ещё не сконвергирована/восстановленная) — читаем из БД
		// как источник истины; неизвестная позиция робота → ignore (AC-EDGE-STREAM.1).
		var err error
		p, err = s.book.positions.GetPositionByID(ctx, positionID)
		if err != nil {
			return errors.Wrapf(err, "failed to read position %s for order stream", positionID)
		}
		if p == nil {
			s.book.logger.Debug("order event ignored: unknown position",
				zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("position_id", positionID), zap.String("order_id", ev.OrderID))
			return nil
		}
	}

	// t-32, Раздел 3 (AC-EDGE-RESTORE.1): событие стрима по метке робота — сходимость символа позиции:
	// снимает гейт reconciled (per-(robotID,symbol); роботы по символу не «делят» гейт).
	s.markReconciled(p.Symbol)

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
	if ev.FilledQuantity > 0 {
		if err := s.book.localOrders.UpdateOrderFilledQuantity(ctx, ev.OrderID, ev.ExecID, decimal.NewFromInt(ev.FilledQuantity)); err != nil {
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
			return s.applyOpenFilled(ctx, p, ev, positionID)
		}
		return s.applyCloseFilled(ctx, p, ev, positionID)
	case brokerActive:
		// Активная (NEW/PARTIALLY_FILLED): открытие в процессе — opening held (no-op);
		// закрытие в процессе — closing held (no-op). Регресса нет.
		// t-32 task-5.3: открывающий PARTIALLY_FILLED с fill>0 — позиция реально (частично) открыта
		// (AC-HAPPY-RESTORE.6): opening→open с фактич. fill, иначе «застревает» в opening.
		if p.Status == store.PositionStatusOpening && ev.FilledQuantity > 0 {
			return s.applyOpenFilled(ctx, p, ev, positionID)
		}
		if p.Status == store.PositionStatusOpen || p.Status == store.PositionStatusOpening ||
			p.Status == store.PositionStatusClosing {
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
				return s.applyOpenTerminal(ctx, p, positionID)
			}
			return nil
		}
		// Терминальная закрывающая: отказ/неисполнение закрытия → closing → open (RevertClosing,
		// AC-EDGE-STREAM.3); close_order_id очищен; частичный неисполненный остаток — в open.
		if p.Status == store.PositionStatusClosing {
			return s.applyCloseRejected(ctx, p, positionID)
		}
		return nil
	}
}

// applyOpenFilled — открывающая заявка FILLED/EXECUTED (AC-HAPPY-STREAM.4): opening → open (MarkOpen);
// уже open → no-op (монотонно, без регресса).
func (s *bookSegment) applyOpenFilled(ctx context.Context, p *store.FinamPosition, ev events.OrderStateEvent, positionID string) error {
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
	if err := s.book.positions.MarkOpen(ctx, positionID, ev.OrderID, openedAt); err != nil {
		return errors.Wrapf(err, "failed to mark position %s open (stream filled)", positionID)
	}
	restored, err := s.readPosition(ctx, positionID)
	if err != nil {
		return err
	}
	s.upsertHeld(restored)
	s.book.logger.Info("position open confirmed by stream fill",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", restored.Symbol), zap.String("position_id", positionID),
		zap.String("order_id", ev.OrderID), zap.String("status", store.PositionStatusOpen))
	return nil
}

// applyOpenTerminal — терминальная неисполненная открывающая заявка (phantom-open): opening → failed.
// Позиция удаляется из held (AC-HAPPY-STREAM.4).
func (s *bookSegment) applyOpenTerminal(ctx context.Context, p *store.FinamPosition, positionID string) error {
	if err := s.book.positions.MarkFailed(ctx, positionID, "open_not_confirmed"); err != nil {
		return errors.Wrapf(err, "failed to mark phantom open position %s failed", positionID)
	}
	s.removeFromHeld(positionID)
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
func (s *bookSegment) applyCloseFilled(ctx context.Context, p *store.FinamPosition, ev events.OrderStateEvent, positionID string) error {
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
	if err := s.book.positions.ClosePosition(ctx, positionID, ev.OrderID, closedAt); err != nil {
		return errors.Wrapf(err, "failed to close position %s (stream close filled)", positionID)
	}
	s.removeFromHeld(positionID)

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
	orders, err := s.book.localOrders.GetOrdersByPositionID(ctx, p.ID)
	if err != nil {
		return decimal.Zero, decimal.Zero, errors.Wrapf(err, "failed to read orders for position %s", p.ID)
	}
	openFilled = decimal.Zero
	closedTotal = decimal.Zero
	for _, o := range orders {
		switch o.Side {
		case p.Side:
			if o.FilledQuantity.GreaterThan(openFilled) {
				openFilled = o.FilledQuantity
			}
		case opposite(p.Side):
			closedTotal = closedTotal.Add(o.FilledQuantity)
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
func (s *bookSegment) applyCloseRejected(ctx context.Context, p *store.FinamPosition, positionID string) error {
	if err := s.book.positions.RevertClosing(ctx, positionID); err != nil {
		return errors.Wrapf(err, "failed to revert rejected close position %s to open", positionID)
	}
	s.segMu.Lock()
	if in := s.byPos[positionID]; in != nil {
		in.Status = store.PositionStatusOpen
		in.CloseOrderID = nil
	}
	s.segMu.Unlock()
	s.syncPositionSizeMetric(p.Symbol)
	s.book.logger.Warn("close order rejected, position reverted to open + critical escalation (stream)",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", positionID),
		zap.String("status", store.PositionStatusOpen))
	return errors.Errorf("close order rejected for closing position %s: escalation (T-4)", positionID)
}
