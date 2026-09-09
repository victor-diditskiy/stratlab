// book_recovery.go — восстановление позиций робота в канон книги сегмента (T-23, треб. 4/11/17;
// AC-HAPPY.4/5, AC-EDGE.7/8/10/12; t-27 треб. 5/10/11/12).
//
// Единый алгоритм восстановления (t-27): на рестарте сверяются по брокеру позиции open И closing
// (персистентное закрытие), а также «зависшие» draft — по схеме 26a. Метка заявки
// robotID:positionID:side разбирается с извлечением стороны (N4/N5, AC-EDGE.12): близ-заявка — сторона
// противоположная позиции, открывающая — совпадающая.
//
// Сбой GetOrders и сбои персистентности здесь возвращаются ошибкой — критическую эскалацию
// (фатальная остановка робота) выполняет фасад (K1, треб. 12; AC-ERR.2/3).
package position

import (
	"context"
	"strings"
	"time"

	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// parseOrderLabel разбирает метку заявки robotID:positionID:side (12g). В отличие от устаревшего
// parseComment (который игнорировал сторону), извлекает side для сверки направления при
// восстановлении (N4, AC-EDGE.12). ok=false при несоответствии формата.
func parseOrderLabel(comment string) (robotID, positionID, side string, ok bool) {
	parts := strings.Split(comment, ":")
	if len(parts) != 3 {
		return "", "", "", false
	}
	return parts[0], parts[1], parts[2], true
}

// orderSide возвращает сторону заявки из её метки robotID:positionID:side; "" если не разобралась.
func orderSide(o BrokerOrder) string {
	_, _, side, ok := parseOrderLabel(o.Comment)
	if !ok {
		return ""
	}
	return side
}

// orderTime возвращает время заявки для выбора «последней»: TransactAt, fallback AcceptAt.
func orderTime(o BrokerOrder) time.Time {
	if !o.TransactAt.IsZero() {
		return o.TransactAt
	}
	return o.AcceptAt
}

// opposite возвращает противоположную сторону ("BUY"↔"SELL") для сверки близ-заявки.
func opposite(side string) string {
	switch side {
	case "BUY":
		return "SELL"
	case "SELL":
		return "BUY"
	}
	return side
}

// lastMatchingOrder возвращает заявку списка (все наши заявки позиции), чья сторона == wantSide,
// позднейшую по времени (TransactAt/AcceptAt) — «последняя заявка» (AC-EDGE.1/треб. 11).
func lastMatchingOrder(orders []BrokerOrder, wantSide string) (BrokerOrder, bool) {
	var best *BrokerOrder
	for i := range orders {
		o := &orders[i]
		if orderSide(*o) != wantSide {
			continue
		}
		if best == nil || orderTime(*o).After(orderTime(*best)) {
			best = o
		}
	}
	if best == nil {
		return BrokerOrder{}, false
	}
	return *best, true
}

// RestorePositions восстанавливает на старте позиции робота сегмента (t-27 треб. 5/10/11/12 + 26a):
// open|closing сверяются по брокеру (классификация близ- и открывающей заявки), «зависшие» draft —
// по брокерскому подтверждению. runID фиксируется в сегмент (треб. 17); accountID — счёт брокера.
// Вызывается фасадом до engine.Run. Возвращает ошибку при критическом сбое (GetOrders/персист) —
// фасад эскалирует (AC-ERR.2/3).
func (s *bookSegment) RestorePositions(ctx context.Context, runID, accountID, symbol string) error {
	s.SetRunID(runID)

	// (a) open|closing позиции символа (t-27): единая сверка по брокеру. Выборка выполняется ДО
	// восстановления draft, чтобы только что переведённые draft→open не были повторно захвачены
	// в сверку и откачены как phantom-open.
	openClosing, err := s.book.positions.GetClosingOrOpenPositionsByRobot(ctx, s.robotID)
	if err != nil {
		return errors.Wrap(err, "failed to load open/closing positions for restore")
	}
	var target []*store.FinamPosition
	for _, p := range openClosing {
		if p.Symbol == symbol {
			target = append(target, p)
		}
	}

	// (b) draft-позиции символа: сначала локальная заявка позиции (26a-viii), потом брокерская сверка.
	drafts, err := s.book.positions.GetDraftPositionsByRobot(ctx, s.robotID)
	if err != nil {
		return errors.Wrap(err, "failed to load draft positions for restore")
	}
	var remaining []*store.FinamPosition
	for _, d := range drafts {
		if d.Symbol != symbol {
			continue
		}
		restored, err := s.tryRestoreFromLocalOrder(ctx, d)
		if err != nil {
			return err
		}
		if !restored {
			remaining = append(remaining, d)
		}
	}

	// (c) Ранний выход: если сверять нечего (нет open|closing и нет draft без локальной заявки) —
	// GetOrders НЕ вызываем (AC-EDGE.15/П2): робот стартует при недоступном брокере.
	if len(target) == 0 && len(remaining) == 0 {
		return nil
	}

	// (d) GetOrders ровно один раз. Сбой критичен (потеряли бы реально открытую/закрываемую позицию).
	resp, err := s.book.orders.GetOrders(ctx, accountID)
	if err != nil {
		return errors.Wrap(err, "CRITICAL failed to read broker orders for position restore")
	}

	// (e) По метке robotID:positionID:side индексируем заявки НАШЕГО робота по position_id.
	byPos := make(map[string][]BrokerOrder, len(resp))
	for _, o := range resp {
		rid, pid, _, ok := parseOrderLabel(o.Comment)
		if !ok || rid != s.robotID || pid == "" {
			continue
		}
		byPos[pid] = append(byPos[pid], o)
	}

	// (f) Сверка open|closing позиций (t-27 треб. 10-12).
	for _, p := range target {
		if err := s.reconcileOpenClosing(ctx, p, byPos); err != nil {
			return err
		}
	}

	// (g) Draft-сверка (26a-i..vi).
	for _, d := range remaining {
		order, found := lastMatchingOrder(byPos[d.ID], d.Side)
		if !found {
			// 26a-vi: подтверждающей заявки нет — откат.
			if err := s.restoreRollback(ctx, d, "broker_order_not_found"); err != nil {
				return err
			}
			continue
		}
		switch classifyOrder(order.Status) {
		case brokerFilled:
			if err := s.restoreOpen(ctx, d, order); err != nil {
				return err
			}
		case brokerActive:
			if err := s.restorePending(ctx, d, order); err != nil {
				return err
			}
		default:
			if err := s.restoreRollback(ctx, d, "terminal_not_filled"); err != nil {
				return err
			}
		}
	}
	return nil
}

// reconcileOpenClosing классифицирует одну open|closing позицию по брокерским заявкам (t-27 треб. 10-12):
//  1. эффективный близ-ордер (side = opposite(Side), последний по времени):
//     - FILLED/EXECUTED → ClosePosition (closed), удалить из held;
//     - активный → привести к closing + close_order_id (SetCloseOrderID) БЕЗ повторного размещения;
//     - терминальный/отсутствует → перейти к (2);
//  2. сверка открывающего ордера (side == Side, последний по времени):
//     - FILLED/EXECUTED → подтверждена открытой → open;
//     - активный → консервативно остаёмся held (open|closing) + Warn (не откатываем);
//     - отсутствует/терминальный → phantom-open → MarkFailed(open_not_confirmed), удалить из held.
func (s *bookSegment) reconcileOpenClosing(ctx context.Context, p *store.FinamPosition, byPos map[string][]BrokerOrder) error {
	// (1) Релевантный близ-ордер.
	if closeOrder, ok := lastMatchingOrder(byPos[p.ID], opposite(p.Side)); ok {
		switch classifyOrder(closeOrder.Status) {
		case brokerFilled:
			return s.restoreCloseClosed(ctx, p, closeOrder)
		case brokerActive:
			return s.restoreCloseActive(ctx, p, closeOrder)
		default:
			// терминальный-неисполненный близ — неэффективен, переходим к открывающему (2).
		}
	}

	// (2) Сверка открывающего ордера.
	if openOrder, ok := lastMatchingOrder(byPos[p.ID], p.Side); ok {
		switch classifyOrder(openOrder.Status) {
		case brokerFilled:
			return s.restoreOpenConfirmed(ctx, p)
		case brokerActive:
			return s.restoreOpenActiveWarn(ctx, p, openOrder)
		default:
			return s.restorePhantomOpen(ctx, p)
		}
	}
	// Открывающего ордера нет вовсе — phantom-open.
	return s.restorePhantomOpen(ctx, p)
}

// readPosition читает позицию из БД как источник истины после перехода.
func (s *bookSegment) readPosition(ctx context.Context, id string) (*store.FinamPosition, error) {
	p, err := s.book.positions.GetPositionByID(ctx, id)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to read position %s after restore", id)
	}
	if p == nil {
		return nil, errors.Errorf("restored position %s not found", id)
	}
	return p, nil
}

// restoreCloseClosed — близ-ордер FILLED/EXECUTED (AC-HAPPY.4): позиция закрыта на момент рестарта.
func (s *bookSegment) restoreCloseClosed(ctx context.Context, p *store.FinamPosition, closeOrder BrokerOrder) error {
	closedAt := time.Now().UTC()
	if !closeOrder.TransactAt.IsZero() {
		closedAt = closeOrder.TransactAt.UTC()
	}
	if err := s.book.positions.ClosePosition(ctx, p.ID, closeOrder.ID, closedAt, nil, nil, nil); err != nil {
		return errors.Wrapf(err, "failed to close restored position %s", p.ID)
	}
	s.removeFromHeld(p.ID)
	s.book.logger.Info("position restored to closed (broker close filled)",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", closeOrder.ID), zap.String("status", store.PositionStatusClosed))
	return nil
}

// restoreCloseActive — близ-ордер активен (NEW/PARTIALLY_FILLED): доверяем паркованному ордеру БЕЗ
// повторного размещения (AC-HAPPY.5, Q1). Позиция — closing (для open → MarkClosing), close_order_id
// проставляется (для уже-closing → SetCloseOrderID). Held-позиция остаётся (блокирует новый open).
func (s *bookSegment) restoreCloseActive(ctx context.Context, p *store.FinamPosition, closeOrder BrokerOrder) error {
	if p.Status != store.PositionStatusClosing {
		if err := s.book.positions.MarkClosing(ctx, p.ID, closeOrder.ID, time.Now().UTC()); err != nil {
			return errors.Wrapf(err, "failed to mark restored position %s closing", p.ID)
		}
	} else if err := s.book.positions.SetCloseOrderID(ctx, p.ID, closeOrder.ID); err != nil {
		return errors.Wrapf(err, "failed to set close order id for restored closing position %s", p.ID)
	}
	restored, err := s.readPosition(ctx, p.ID)
	if err != nil {
		return err
	}
	s.addClosing(restored)
	s.book.logger.Info("position restored to closing (broker close order active, trusted)",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", closeOrder.ID), zap.String("status", store.PositionStatusClosing))
	return nil
}

// restoreOpenConfirmed — открывающий ордер FILLED/EXECUTED, эффективного близ-ордера нет: позиция
// подтверждена открытой (AC-EDGE.12). closing → open (RevertClosing), open остаётся.
func (s *bookSegment) restoreOpenConfirmed(ctx context.Context, p *store.FinamPosition) error {
	if p.Status == store.PositionStatusClosing {
		if err := s.book.positions.RevertClosing(ctx, p.ID); err != nil {
			return errors.Wrapf(err, "failed to revert restored position %s to open", p.ID)
		}
	}
	restored, err := s.readPosition(ctx, p.ID)
	if err != nil {
		return err
	}
	s.addOpen(restored)
	s.book.logger.Info("position restored to open (broker open order filled)",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("status", store.PositionStatusOpen))
	return nil
}

// restoreOpenActiveWarn — открывающий ордер активен, эффективного близ-ордера нет: неоднозначно.
// Консервативно НЕ откатываем и НЕ закрываем — остаёмся held (open|closing) с Warn-логом
// (AC-EDGE.13, треб. 12 п.3).
func (s *bookSegment) restoreOpenActiveWarn(ctx context.Context, p *store.FinamPosition, openOrder BrokerOrder) error {
	restored, err := s.readPosition(ctx, p.ID)
	if err != nil {
		return err
	}
	if restored.Status == store.PositionStatusClosing {
		s.addClosing(restored)
	} else {
		s.addOpen(restored)
	}
	s.book.logger.Warn("position has active open order without effective close order; kept held",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", openOrder.ID), zap.String("status", restored.Status))
	return nil
}

// restorePhantomOpen — открывающего подтверждения нет (отсутствует или терминальный-неисполненный):
// phantom-open (AC-EDGE.11, треб. 12 п.2). open → MarkFailed; closing → сначала RevertClosing (близ
// неэффективен), затем MarkFailed. Позиция удаляется из held.
func (s *bookSegment) restorePhantomOpen(ctx context.Context, p *store.FinamPosition) error {
	if p.Status == store.PositionStatusClosing {
		if err := s.book.positions.RevertClosing(ctx, p.ID); err != nil {
			return errors.Wrapf(err, "failed to revert closing position %s before phantom rollback", p.ID)
		}
	}
	if err := s.book.positions.MarkFailed(ctx, p.ID, "open_not_confirmed"); err != nil {
		return errors.Wrapf(err, "failed to mark phantom open position %s failed", p.ID)
	}
	s.removeFromHeld(p.ID)
	s.book.logger.Warn("phantom open position rolled back on restart",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("reason", "open_not_confirmed"))
	return nil
}

// addClosing кладёт closing-позицию в held (канон byPos/bySymbol, статус closing) без повторного
// размещения; дедуп по positionID (ипдемпотентность повторного Restore, AC-EDGE.4).
func (s *bookSegment) addClosing(p *store.FinamPosition) {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	if _, ok := s.byPos[p.ID]; ok {
		return
	}
	s.byPos[p.ID] = p
	s.bySymbol[p.Symbol] = append(s.bySymbol[p.Symbol], p)
	delete(s.pendingPos, p.Symbol)
}

// removeFromHeld удаляет позицию из канона сегмента (byPos/bySymbol) — для закрытой/failed.
func (s *bookSegment) removeFromHeld(id string) {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	if p, ok := s.byPos[id]; ok {
		s.bySymbol[p.Symbol] = removeByID(s.bySymbol[p.Symbol], id)
		delete(s.byPos, id)
	}
}

// tryRestoreFromLocalOrder восстанавливает draft в open по ЛОКАЛЬНОЙ заявке позиции
// (finam_orders.position_id = draft.ID) с совпадающим направлением (26a-viii, корнер-кейс
// «MarkOpen не успел»). Записывает в канон сегмента (N3). Возвращает true, если восстановлена.
func (s *bookSegment) tryRestoreFromLocalOrder(ctx context.Context, d *store.FinamPosition) (bool, error) {
	orders, err := s.book.localOrders.GetOrdersByPositionID(ctx, d.ID)
	if err != nil {
		return false, errors.Wrapf(err, "failed to read local orders for position %s", d.ID)
	}
	for _, o := range orders {
		if o.Side != d.Side {
			continue // сверка направления (26a-viii): только открывающая заявка той же стороны
		}
		openedAt := time.Now().UTC()
		if o.TransactAt != nil {
			openedAt = o.TransactAt.UTC()
		}
		if err := s.book.positions.MarkOpen(ctx, d.ID, o.OrderID, openedAt); err != nil {
			return false, errors.Wrapf(err, "failed to open restored position %s from local order", d.ID)
		}
		// Источник истины — позиция из БД после MarkOpen (аналогично applyOpenResult): не пересоздаём
		// структуру в памяти, а читаем обновлённую (status/open_order_id/opened_at) из хранилища.
		p, err := s.book.positions.GetPositionByID(ctx, d.ID)
		if err != nil {
			return false, errors.Wrapf(err, "failed to read restored position %s after open", d.ID)
		}
		if p == nil {
			return false, errors.Errorf("restored position %s not found after open", d.ID)
		}
		s.addOpen(p)
		s.book.logger.Info("draft restored to open (local persisted order)",
			zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
			zap.String("symbol", p.Symbol), zap.String("position_id", d.ID),
			zap.String("order_id", o.OrderID), zap.String("status", store.PositionStatusOpen))
		return true, nil
	}
	return false, nil
}

// restoreOpen переводит draft → open с opened_at из брокерской метки и записывает в канон сегмента.
func (s *bookSegment) restoreOpen(ctx context.Context, d *store.FinamPosition, o BrokerOrder) error {
	openedAt := o.TransactAt
	if openedAt.IsZero() {
		openedAt = o.AcceptAt
	}
	if openedAt.IsZero() {
		openedAt = time.Now().UTC()
	}
	if err := s.book.positions.MarkOpen(ctx, d.ID, o.ID, openedAt); err != nil {
		return errors.Wrapf(err, "failed to open restored position %s", d.ID)
	}
	// Источник истины — позиция из БД после MarkOpen (аналогично applyOpenResult): читаем обновлённую
	// (status/open_order_id/opened_at) вместо ручного дублирования полей в памяти.
	p, err := s.book.positions.GetPositionByID(ctx, d.ID)
	if err != nil {
		return errors.Wrapf(err, "failed to read restored position %s after open", d.ID)
	}
	if p == nil {
		return errors.Errorf("restored position %s not found after open", d.ID)
	}
	s.addOpen(p)
	s.book.logger.Info("draft restored to open (broker filled)",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", d.ID),
		zap.String("order_id", o.ID), zap.String("status", store.PositionStatusOpen))
	return nil
}

// restorePending переводит draft → pending (активная неисполненная заявка, 26g) в pendingPos —
// стратегия не открывает новую позицию по этому символу.
func (s *bookSegment) restorePending(ctx context.Context, d *store.FinamPosition, o BrokerOrder) error {
	if err := s.book.positions.MarkPending(ctx, d.ID, o.ID); err != nil {
		return errors.Wrapf(err, "failed to mark restored position %s pending", d.ID)
	}
	// Источник истины — позиция из БД после MarkPending (status/open_order_id): читаем обновлённую
	// вместо ручного дублирования полей.
	p, err := s.book.positions.GetPositionByID(ctx, d.ID)
	if err != nil {
		return errors.Wrapf(err, "failed to read restored position %s after pending", d.ID)
	}
	if p == nil {
		return errors.Errorf("restored position %s not found after pending", d.ID)
	}
	s.segMu.Lock()
	s.pendingPos[p.Symbol] = p
	s.segMu.Unlock()
	s.book.logger.Warn("draft restored to pending (open order active)",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", d.ID),
		zap.String("order_id", o.ID), zap.String("status", store.PositionStatusPending))
	return nil
}

// restoreRollback переводит draft → failed (restart_aborted): нет брокерского подтверждения (26a-v/vi).
func (s *bookSegment) restoreRollback(ctx context.Context, d *store.FinamPosition, reason string) error {
	if err := s.book.positions.MarkFailed(ctx, d.ID, "restart_aborted"); err != nil {
		return errors.Wrapf(err, "failed to rollback stuck draft position %s", d.ID)
	}
	s.book.logger.Warn("stuck draft rolled back on restart",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("symbol", d.Symbol), zap.String("position_id", d.ID),
		zap.String("reason", reason))
	return nil
}
