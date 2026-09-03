// book_recovery.go — восстановление позиций робота в канон книги сегмента (T-23, треб. 4/11/17;
// AC-HAPPY.4/5, AC-EDGE.7/8/10/12).
//
// В отличие от старого менеджера, ВСЕ функции пишут результат в канон сегмента
// (byPos[positionID] + индекс bySymbol[]) через bookSegment.addOpen, а НЕ в старые
// symbol-ключевые карты (N3). Метка заявки robotID:positionID:side разбирается с извлечением
// стороны, которая используется как доп. сверка направления с d.Side (N4, AC-EDGE.12): заявка
// противоположной стороны не считается открывающей.
//
// Сбой GetOrders и сбои персистентности здесь возвращаются ошибкой — критическую эскалацию
// (фатальная остановка робота) выполняет фасад (K1, треб. 12).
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

// RestorePositions восстанавливает на старте позиции робота сегмента (треб. 11/17, AC-EDGE.4/6):
// открытые поднимаются в канон как есть; «зависшие» draft — по брокерскому подтверждению (GetOrders
// + метка comment). runID фиксируется в сегмент (треб. 17: при рестарте новый run, тот же сегмент);
// accountID — счёт брокера (константа процесса, B5). Вызывается фасадом до engine.Run.
// Возвращает ошибку при критическом сбое (GetOrders/персист) — фасад эскалирует (AC-ERR.2).
func (s *bookSegment) RestorePositions(ctx context.Context, runID, accountID, symbol string) error {
	s.SetRunID(runID)

	// (a) Открытые позиции — в канон как есть (AC-HAPPY.4, треб. 11).
	open, err := s.book.positions.GetOpenPositionsByRobot(ctx, s.robotID)
	if err != nil {
		return errors.Wrap(err, "failed to load open positions for restore")
	}
	for _, p := range open {
		if p.Symbol != symbol || p.Status != store.PositionStatusOpen {
			continue
		}
		s.addOpen(p)
		s.book.logger.Info("position restored",
			zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
			zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
			zap.String("side", p.Side), zap.String("status", p.Status))
	}

	// (b) «Зависшие» draft: сначала локальная заявка (26a-viii), затем брокерская сверка (26a-i..vi).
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
	// remaining — draft-позиции символа без ЛОКАЛЬНОЙ открывающей заявки (не восстановлены в (b)).
	// Пустой remaining означает: все draft уже обработаны (восстановлены в open или отброшены) —
	// брокерская сверка (GetOrders, 26a-i) не нужна, выходим сразу.
	if len(remaining) == 0 {
		return nil
	}

	// 26a-i: брокерская сверка только для draft без локальной открывающей заявки. Сбой GetOrders
	// критичен (потеряли бы реально открытую позицию) — возвращаем ошибку → фасад останавливает.
	resp, err := s.book.orders.GetOrders(ctx, accountID)
	if err != nil {
		return errors.Wrap(err, "CRITICAL failed to read broker orders for position restore")
	}

	// 26a-ii: по метке robotID:positionID:side индексируем заявки НАШЕГО робота по position_id.
	byPos := make(map[string]BrokerOrder, len(resp))
	sideOf := make(map[string]string, len(resp))
	for _, o := range resp {
		rid, pid, side, ok := parseOrderLabel(o.Comment)
		if !ok || rid != s.robotID || pid == "" {
			continue
		}
		byPos[pid] = o
		sideOf[pid] = side
	}

	for _, d := range remaining {
		order, found := byPos[d.ID]
		if !found {
			// 26a-vi: подтверждающей заявки нет — откат.
			if err := s.restoreRollback(ctx, d, "broker_order_not_found"); err != nil {
				return err
			}
			continue
		}
		// N4/AC-EDGE.12: сверка direction метки с d.Side — при несоответствии заявка не считается
		// открывающей (не-подтверждение → откат).
		if side := sideOf[d.ID]; side != "" && side != d.Side {
			if err := s.restoreRollback(ctx, d, "direction_mismatch"); err != nil {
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
