// book_recovery.go — восстановление позиций робота в канон книги сегмента (T-23, треб. 4/11/17;
// AC-HAPPY.4/5, AC-EDGE.7/8/10/12; t-27 треб. 5/10/11/12).
//
// Единый алгоритм восстановления (t-27): на рестарте сверяются по брокеру позиции open И closing
// (персистентное закрытие), а также «зависшие» draft — по схеме 26a. Метка заявки
// robotID:positionID:side разбирается с извлечением стороны (N4/N5, AC-EDGE.12): закрывающая заявка — сторона
// противоположная позиции, открывающая — совпадающая.
//
// Сбой GetOrders и сбои персистентности здесь возвращаются ошибкой — критическую эскалацию
// (фатальная остановка робота) выполняет фасад (K1, треб. 12; AC-ERR.2/3).
package position

import (
	"context"
	"strings"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/brokerretry"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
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

// opposite возвращает противоположную сторону ("BUY"↔"SELL") для сверки закрывающей заявки.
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

// Ограниченный retry GetOrders при восстановлении (t-30 треб. 9; AC-HAPPY.5, AC-EDGE.6, AC-ERR.1).
// Единый источник параметров. Семантика (resolved MINOR #2): restoreOrdersMaxAttempts — всего вызовов
// (первый + до 3 ретраев); restoreOrdersBackoff — задержки между попытками [200,400,800]ms; число
// попыток жёстко ограничено и уважает ctx (не растягивает graceful-shutdown).
const (
	restoreOrdersMaxAttempts = 4
	restoreOrdersBackoff0    = 200 * time.Millisecond
	restoreOrdersBackoff1    = 400 * time.Millisecond
	restoreOrdersBackoff2    = 800 * time.Millisecond
)

// restoreOrdersBackoff возвращает задержку перед повтором по номеру failed-попытки (0,1,…).
func restoreOrdersBackoff(attempt int) time.Duration {
	switch attempt {
	case 0:
		return restoreOrdersBackoff0
	case 1:
		return restoreOrdersBackoff1
	default:
		return restoreOrdersBackoff2
	}
}

// RestorePositions восстанавливает на старте позиции робота сегмента (t-27 треб. 5/10/11/12, t-31):
// open|closing сверяются по брокеру (классификация закрывающей и открывающей заявки). Отсутствие дневной
// открывающей заявки для open — доверие персист-состоянию (keep, held), а не phantom; для closing —
// рассинхрон → failed + критическая эскалация. «Зависшие» draft — по брокерскому подтверждению (26a).
// runID фиксируется в сегмент (треб. 17); accountID — счёт брокера. Вызывается фасадом до engine.Run.
// Возвращает ошибку при критическом сбое (GetOrders/персист/рассинхрон closing) — фасад эскалирует (AC-ERR.2/3).
func (s *bookSegment) RestorePositions(ctx context.Context, runID, accountID, symbol string) error {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return err
	}
	s.SetRunID(runID)

	// (a) open|closing позиции символа (t-27): единая сверка по брокеру. Выборка выполняется ДО
	// восстановления draft, чтобы только что переведённые draft→open не были повторно захвачены
	// в сверку и откачены как phantom-open.
	openClosing, err := s.book.positions.GetHeldPositionsByRobot(ctx, s.robotID)
	if err != nil {
		return errors.Wrap(err, "failed to load open/closing positions for restore")
	}
	var target []*store.FinamPosition
	for _, p := range openClosing {
		if p.Symbol == symbol {
			target = append(target, p)
		}
	}
	// Успешный held-снимок подтверждает выход из ambiguity для отсутствующих позиций,
	// даже если далее чтение заявок завершится ошибкой.
	heldIDs := make(map[string]struct{}, len(target))
	for _, p := range target {
		heldIDs[p.ID] = struct{}{}
	}
	s.clearMissingActiveOpenWarnings(symbol, heldIDs)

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
		s.maybeLogEmptyRestore(symbol)
		return nil
	}

	// (d) GetOrders с ограниченным retry (t-30 треб. 9, AC-HAPPY.5/EDGE.6/ERR.1): транзиентные таймауты
	// Finam не роняют старт в CRITICAL. Retryable — DeadlineExceeded/Unavailable/ResourceExhausted; прочие
	// и неотличимые ошибки — одна попытка; ctx-отмена прерывает ретраи (не растягивают graceful-shutdown).
	// CRITICAL-эскалация (фасад.Restore) — только после исчерпания попыток.
	var resp []BrokerOrder
	for attempt := 0; ; attempt++ {
		resp, err = s.book.orders.GetOrders(ctx, accountID)
		if err == nil {
			break
		}
		if attempt >= restoreOrdersMaxAttempts-1 || !brokerretry.IsTransient(ctx, err) {
			return errors.Wrapf(err, "CRITICAL failed to read broker orders for position restore (after %d attempt(s))", attempt+1)
		}
		select {
		case <-ctx.Done():
			return errors.Wrap(ctx.Err(), "CRITICAL failed to read broker orders for position restore (context canceled)")
		case <-time.After(restoreOrdersBackoff(attempt)):
		}
	}

	// (e) По метке robotID:positionID:side индексируем заявки НАШЕГО робота по position_id.
	byPos := make(map[string][]BrokerOrder, len(resp))
	for _, o := range resp {
		if o.ID == "" {
			return errors.Errorf("event_source=position_restore order_source=get_orders row without OrderId (exec_id=%q comment=%q); refusing reconciliation", o.ExecID, o.Comment)
		}
		rid, pid, _, ok := parseOrderLabel(o.Comment)
		if !ok || rid != s.robotID || pid == "" {
			continue
		}
		byPos[pid] = append(byPos[pid], o)
	}

	// (e2) t-43 (T-2, AC-HAPPY.4/5, AC-EDGE.3): fallback-атрибуция по ЛОКАЛЬНОЙ finam_orders. Когда
	// брокерская comment-метка пуста/непарсима или заявка
	// создана, но позиция ещё open (окно «близ создан» после рестарта, баг №1 t-43), привязка заявки
	// к позиции по position_id из локальной БД устоит против пустой метки. Синтезируем BrokerOrder из
	// локальной записи (сторона — из ЛОКАЛЬНОЙ записи, не из метки!) и добавляем в byPos[p.ID], если
	// такого order_id среди брокерских ещё нет (дедуп twins). Локальная запись — источник «активности»
	// заявки: NEW/PARTIALLY трактуем как активную, исполненную (Filled>=Qty) — как FILLED; терминальной
	// никогда не считаем (creation прошёл успешно). Сбой чтения локальных заявок — best-effort: брокерская
	// сверка уже есть, НЕ эскалируем (AC-EDGE.15/П2).
	for _, p := range target {
		if err := s.mergeLocalOrdersByPositionID(ctx, p, byPos); err != nil {
			return err
		}
	}

	// (f) Сверка open|closing позиций (t-27 треб. 10-12).
	for _, p := range target {
		unlock := s.book.lockPosition(p.ID)
		current, readErr := s.book.positions.GetPositionByID(ctx, p.ID)
		if readErr != nil {
			unlock()
			return errors.Wrapf(readErr, "failed to refresh position %s before broker reconciliation", p.ID)
		}
		if current == nil || current.RobotID != s.robotID || current.Symbol != symbol ||
			(current.Status != store.PositionStatusOpen && current.Status != store.PositionStatusClosing && current.Status != store.PositionStatusOpening) {
			s.removeHeldCandidate(p.ID, symbol)
			unlock()
			continue
		}
		if !sameRecoveryCandidate(p, current) {
			s.syncHeldCandidate(current)
			unlock()
			continue
		}
		if err := s.reconcileOpenClosing(ctx, current, byPos); err != nil {
			unlock()
			return err
		}
		unlock()
	}

	// (g) Draft-сверка (26a-i..vi).
	for _, d := range remaining {
		unlock := s.book.lockPosition(d.ID)
		current, readErr := s.book.positions.GetPositionByID(ctx, d.ID)
		if readErr != nil {
			unlock()
			return errors.Wrapf(readErr, "failed to refresh draft position %s before broker reconciliation", d.ID)
		}
		if current == nil || current.RobotID != s.robotID || current.Symbol != symbol || current.Status != store.PositionStatusDraft {
			if current != nil && current.RobotID == s.robotID && current.Symbol == symbol &&
				(current.Status == store.PositionStatusOpen || current.Status == store.PositionStatusClosing || current.Status == store.PositionStatusOpening) {
				s.syncHeldCandidate(current)
			}
			if current == nil || current.RobotID != s.robotID || current.Symbol != symbol || current.Status == store.PositionStatusClosed || current.Status == store.PositionStatusFailed {
				s.removeHeldCandidate(d.ID, symbol)
			}
			unlock()
			continue
		}
		if !sameRecoveryCandidate(d, current) {
			s.segMu.Lock()
			if existing := s.pendingPos[symbol]; existing == nil || existing.ID == d.ID {
				copy := *current
				s.pendingPos[symbol] = &copy
			}
			s.segMu.Unlock()
			unlock()
			continue
		}
		d = current
		order, found := lastMatchingOrder(byPos[d.ID], d.Side)
		if !found {
			// 26a-vi: подтверждающей заявки нет — откат.
			if err := s.restoreRollback(ctx, d, "broker_order_not_found"); err != nil {
				unlock()
				return err
			}
			unlock()
			continue
		}
		switch classifyOrder(order.Status) {
		case brokerFilled:
			if err := s.restoreOpen(ctx, d, order); err != nil {
				unlock()
				return err
			}
		case brokerActive:
			if err := s.restorePending(ctx, d, order); err != nil {
				unlock()
				return err
			}
		default:
			if err := s.restoreRollback(ctx, d, "terminal_not_filled"); err != nil {
				unlock()
				return err
			}
		}
		unlock()
	}
	return nil
}

func sameRecoveryCandidate(snapshot, current *store.FinamPosition) bool {
	if snapshot == nil || current == nil || snapshot.ID != current.ID || snapshot.RobotID != current.RobotID ||
		snapshot.Symbol != current.Symbol || snapshot.Status != current.Status {
		return false
	}
	return sameOptionalString(snapshot.OpenOrderID, current.OpenOrderID) &&
		sameOptionalUUID(snapshot.OpenOrderIdentityID, current.OpenOrderIdentityID) &&
		sameOptionalString(snapshot.CloseOrderID, current.CloseOrderID) &&
		sameOptionalUUID(snapshot.CloseOrderIdentityID, current.CloseOrderIdentityID)
}

func sameOptionalString(a, b *string) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func sameOptionalUUID(a, b *uuid.UUID) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// maybeLogEmptyRestore — одноразовый Info «на момент старта позиций нет» для ТЯЖЁЛОЙ GetOrders-сверки
// (t-44): конвергенция ходит периодически (каждые ~30-60с), потому светимся только при ПЕРВОМ пустом
// снимке символа за жизнь сегмента (флаг restoreEmptyLogged), дальше — тихо. Guard — segMu: сегмент
// виден из горутин старта (facade.Restore) и фоновой сверки (converge). Поведение не меняет.
func (s *bookSegment) maybeLogEmptyRestore(symbol string) {
	s.segMu.Lock()
	already := s.restoreEmptyLogged
	s.restoreEmptyLogged = true
	s.segMu.Unlock()
	if already {
		return
	}
	s.book.logger.Info("heavy restore: no positions for symbol at startup",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", symbol))
}

// mergeLocalOrdersByPositionID — t-43 (T-2): fallback-атрибуция заявок позиции по ЛОКАЛЬНОЙ finam_orders.
// Для позиции p читаем все её заявки GetOrdersByPositionID(p.ID) и синтезируем BrokerOrder из каждой записи
// (дедуп: order_id уже присутствующий в byPos[p.ID] — твин брокерской заявки — пропускаем). Сторона берётся
// из ЛОКАЛЬНОЙ записи (lo.Side), а не из метки comment: пустую/непарсимую метку это обходит (баг №2 t-42).
// Классификация синтеза — по исполненности (NEW/PARTIALLY → активная, Filled>=Qty → FILLED), никогда
// терминальная: локальная запись создаётся только успешным размещением (AC-HAPPY.4/5, AC-EDGE.3).
func (s *bookSegment) mergeLocalOrdersByPositionID(ctx context.Context, p *store.FinamPosition, byPos map[string][]BrokerOrder) error {
	local, err := s.book.localOrders.ListKnownOrders(ctx, p.ID)
	if err != nil {
		return errors.Wrapf(err, "failed to list canonical local orders for position %s", p.ID)
	}
	existing := make(map[uuid.UUID]bool, len(byPos[p.ID]))
	existingOrderIDs := make(map[string]bool, len(byPos[p.ID]))
	for _, o := range byPos[p.ID] {
		if o.IdentityID != uuid.Nil {
			existing[o.IdentityID] = true
		}
		if o.ID != "" {
			existingOrderIDs[o.ID] = true
		}
	}
	for _, known := range local {
		if known.PositionID == nil || *known.PositionID != p.ID {
			return &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "listed order attribution differs from position"}
		}
		if known.Side == nil || *known.Side == "" || (known.Symbol != nil && *known.Symbol != p.Symbol) {
			return &types.IdentityError{Kind: types.ErrLegacyIdentityUnresolved, Reason: "known local order metadata is incomplete"}
		}
		if known.Ref.OrderID == "" {
			return errors.Errorf("local recovery order for position %s has no OrderId; ExecId cannot identify an order across sources", p.ID)
		}
		if existing[known.Ref.IdentityID] || (known.Ref.OrderID != "" && existingOrderIDs[known.Ref.OrderID]) {
			continue
		}
		added := s.knownOrderToBrokerOrder(p, known)
		byPos[p.ID] = append(byPos[p.ID], added)
		existing[known.Ref.IdentityID] = true
	}
	return nil
}

// localOrderToBrokerOrder синтезирует BrokerOrder из локальной записи finam_orders: id из OrderID,
// comment = s.robotID:p.ID:lo.Side (чтобы orderSide() работала на стороне из ЛОКАЛЬНОЙ записи), статус по
// исполненности (NEW/PARTIALLY → активная, Filled>=Qty → FILLED), время транзакции (TransactAt → CreatedAt).
func (s *bookSegment) localOrderToBrokerOrder(positionID string, lo *store.FinamOrder) BrokerOrder {
	side := strings.ToUpper(lo.Side)
	if side == "" {
		side = "BUY"
	}
	out := BrokerOrder{
		IdentityID:     lo.IdentityID,
		ID:             lo.OrderID,
		ExecID:         lo.ExecID, // source-scoped operation identity; retained for diagnostics/recovery
		Comment:        s.robotID + ":" + positionID + ":" + side,
		Status:         orders.OrderStatus_ORDER_STATUS_NEW,
		FilledQuantity: types.OptionalDecimal{Value: lo.FilledQuantity, Present: lo.FilledQuantityPresent},
	}
	if ts := lo.TransactAt; ts != nil && !ts.IsZero() {
		out.TransactAt = ts.UTC()
	} else {
		out.TransactAt = lo.CreatedAt.UTC()
	}
	// Десятичное сравнение исполненности (t-34 §10): точность для дробных лотов.
	if lo.FilledQuantityPresent && lo.Quantity.Sign() > 0 && lo.FilledQuantity.GreaterThanOrEqual(lo.Quantity) {
		out.Status = orders.OrderStatus_ORDER_STATUS_FILLED
	} else if lo.FilledQuantityPresent && lo.FilledQuantity.Sign() > 0 {
		out.Status = orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED
	}
	return out
}

func (s *bookSegment) knownOrderToBrokerOrder(p *store.FinamPosition, known store.KnownOrder) BrokerOrder {
	if known.Payload != nil {
		return s.localOrderToBrokerOrder(p.ID, known.Payload)
	}
	filled := knownOrderFill(known)
	filledPresent := known.ObservedFilledQuantity.Present || (known.Payload != nil && known.Payload.FilledQuantityPresent)
	out := BrokerOrder{
		IdentityID: known.Ref.IdentityID, ID: known.Ref.OrderID, ExecID: known.Ref.ExecID,
		Comment:        s.robotID + ":" + p.ID + ":" + *known.Side,
		Status:         orders.OrderStatus_ORDER_STATUS_NEW,
		FilledQuantity: types.OptionalDecimal{Value: filled, Present: filledPresent},
	}
	if filledPresent && filled.Sign() > 0 {
		out.Status = orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED
	}
	return out
}

// LoadHeld выполняет ЛЁГКУЮ неблокирующую загрузку held (open|closing|opening) + draft символа в сегмент
// (t-32, task-5.1, AC-HAPPY-RESTORE.1): БЕЗ GetOrders/стрим-запросов — старт не блокируется брокером.
// Восстановленные held-позиции ложатся в канон (heldOfLocked работает, части прежнего тяжелого восстановления
// не выполняется — сходимость даёт фоновая конвергенция task-5.4), draft — в pendingPos (блок открытия).
// runID фиксируется фасадом; гейт reconciled перевооружается самим фактом загрузки активного инвентаря
// (на свежем сегменте reconciled пуст → held/draft-символ не сведён; пустой инвентарь — сведён сразу).
func (s *bookSegment) LoadHeld(ctx context.Context, symbol string) error {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return err
	}
	held, err := s.book.positions.GetHeldPositionsByRobot(ctx, s.robotID)
	if err != nil {
		return errors.Wrap(err, "failed to load held positions for light restore")
	}
	var open, closing, opening int
	for _, p := range held {
		if p.Symbol != symbol || p.ID == "" {
			continue
		}
		unlock := s.book.lockPosition(p.ID)
		current, readErr := s.book.positions.GetPositionByID(ctx, p.ID)
		if readErr != nil {
			unlock()
			return errors.Wrapf(readErr, "failed to refresh held position %s for light restore", p.ID)
		}
		if current == nil || current.RobotID != s.robotID || current.Symbol != symbol ||
			(current.Status != store.PositionStatusOpen && current.Status != store.PositionStatusClosing && current.Status != store.PositionStatusOpening) {
			s.removeHeldCandidate(p.ID, symbol)
			unlock()
			continue
		}
		s.syncHeldCandidate(current)
		unlock()
		switch current.Status {
		case store.PositionStatusOpen:
			open++
		case store.PositionStatusClosing:
			closing++
		case store.PositionStatusOpening:
			opening++
		}
	}

	drafts, err := s.book.positions.GetDraftPositionsByRobot(ctx, s.robotID)
	if err != nil {
		return errors.Wrap(err, "failed to load draft positions for light restore")
	}
	draftCount := 0
	for _, d := range drafts {
		if d.Symbol != symbol || d.ID == "" {
			continue
		}
		unlock := s.book.lockPosition(d.ID)
		current, readErr := s.book.positions.GetPositionByID(ctx, d.ID)
		if readErr != nil {
			unlock()
			return errors.Wrapf(readErr, "failed to refresh draft position %s for light restore", d.ID)
		}
		if current == nil || current.RobotID != s.robotID || current.Symbol != symbol || current.Status != store.PositionStatusDraft {
			if current != nil && current.RobotID == s.robotID && current.Symbol == symbol &&
				(current.Status == store.PositionStatusOpen || current.Status == store.PositionStatusClosing || current.Status == store.PositionStatusOpening) {
				s.syncHeldCandidate(current)
			}
			if current == nil || current.RobotID != s.robotID || current.Symbol != symbol || current.Status == store.PositionStatusClosed || current.Status == store.PositionStatusFailed {
				s.removeHeldCandidate(d.ID, symbol)
			}
			unlock()
			continue
		}
		s.segMu.Lock()
		// Не перезаписываем маркер более нового candidate, опубликованный после list snapshot.
		if existing := s.pendingPos[symbol]; existing == nil || existing.ID == d.ID {
			copy := *current
			s.pendingPos[symbol] = &copy // блок открытия по символу (26g) до сходимости
			draftCount++
		}
		s.segMu.Unlock()
		unlock()
	}

	// Наблюдаемость восстановления (t-44): лёгкая загрузка held+draft на старте. Один Info — видно, что
	// робот поднял позиции из БД в канон (со счётчиками), либо что позиций нет (без потик-шума сверки).
	if open+closing+opening+draftCount > 0 {
		s.book.logger.Info("light restore: positions loaded into canon",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
			zap.String("symbol", symbol),
			zap.Int("open", open), zap.Int("closing", closing), zap.Int("opening", opening), zap.Int("draft", draftCount))
	} else {
		s.book.logger.Info("light restore: no positions for symbol at startup",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
			zap.String("symbol", symbol))
	}
	return nil
}

// syncHeldCandidate применяет только актуальный persistent snapshot к in-memory канону.
func (s *bookSegment) syncHeldCandidate(p *store.FinamPosition) {
	s.segMu.Lock()
	s.syncCanonicalPositionLocked(p)
	if p.Status == store.PositionStatusOpen || p.Status == store.PositionStatusClosing {
		if pending := s.pendingPos[p.Symbol]; pending != nil && pending.ID == p.ID {
			delete(s.pendingPos, p.Symbol)
		}
	}
	s.segMu.Unlock()
	s.syncPositionSizeMetric(p.Symbol)
}

// removeHeldCandidate compare-and-deletes только маркеры конкретной позиции, не чужую замену.
func (s *bookSegment) removeHeldCandidate(positionID, symbol string) {
	s.segMu.Lock()
	if current := s.byPos[positionID]; current != nil {
		delete(s.byPos, positionID)
		s.bySymbol[current.Symbol] = removeByID(s.bySymbol[current.Symbol], positionID)
	}
	if pending := s.pendingPos[symbol]; pending != nil && pending.ID == positionID {
		delete(s.pendingPos, symbol)
	}
	s.segMu.Unlock()
	s.syncPositionSizeMetric(symbol)
}

// reconcileOpenClosing классифицирует одну open|closing|opening позицию по брокерским заявкам
// (t-27 треб. 10-12, t-31: доверие персист-состоянию для open без дневных заявок, рассинхрон closing →
// failed + эскалация; t-32 task-5.3: ветка opening → reconcileOpening).
// Позиция `opening` обрабатывается ОТДЕЛЬНО (открывающий ордер FILLED/ACTIVE/settled-partial/terminal);
// для open|closing — прежняя логика:
//  1. эффективная закрывающая заявка (side = opposite(Side), последний по времени):
//     - FILLED/EXECUTED → ClosePosition (closed), удалить из held;
//     - активная → привести к closing + close_order_id (SetCloseOrderID) БЕЗ повторного размещения;
//     - терминальная → для closing → restoreCloseTerminal (t-43 T-4: RevertClosing → open +
//     критическая эскалация, НЕ failed — прямого closing→failed не вводим T-4.2);
//     для open → отказ закрытия, статус не меняется → перейти к (2);
//  2. сверка открывающего ордера (side == Side, последний по времени):
//     - FILLED/EXECUTED → подтверждена открытой → open;
//     - активная → консервативно остаёмся held (open|closing) + Warn (не откатываем);
//     - терминальная (видна сегодня) → phantom-open → MarkFailed(open_not_confirmed), удалить из held;
//     - отсутствует вовсе → доверие персист-состоянию (open → keep, held) / рассинхрон (closing → failed +
//     эскалация) → restoreKeptHeld.
func (s *bookSegment) reconcileOpenClosing(ctx context.Context, p *store.FinamPosition, byPos map[string][]BrokerOrder) (resultErr error) {
	ambiguous := false
	defer func() {
		if resultErr == nil && !ambiguous {
			s.clearActiveOpenWarning(p.ID)
		}
	}()
	// (0) t-32 task-5.3: opening-ветка восстанавливается по ОТКРЫВАЮЩЕЙ заявке (сторона == p.Side);
	// прежняя логика (закрывающая/открывающая) — только для open|closing.
	if p.Status == store.PositionStatusOpening {
		return s.reconcileOpening(ctx, p, byPos)
	}

	// (1) Релевантная закрывающая заявка.
	closeResolution := "not_found"
	var closeOrder BrokerOrder
	if candidate, ok := lastMatchingOrder(byPos[p.ID], opposite(p.Side)); ok {
		closeOrder = candidate
		switch classifyOrder(closeOrder.Status) {
		case brokerFilled:
			return s.restoreCloseClosed(ctx, p, closeOrder)
		case brokerActive:
			return s.restoreCloseActive(ctx, p, closeOrder)
		default:
			// терминальная-неисполненная закрывающая заявка: не довела до closed/active-trusted.
			if p.Status == store.PositionStatusClosing {
				// closing: штатно принятый, но не исполненный близ → RevertClosing → open + критическая
				// эскалация (t-43 T-4.1, баг (c); прямого closing→failed нет — T-4.2).
				return s.restoreCloseTerminal(ctx, p)
			}
			// open: терминальная закрывающая заявка — просто неудачная попытка закрытия, позиция
			// остаётся open → сверка открывающей (2).
			closeResolution = "terminal_not_filled"
		}
	}

	// (2) Сверка открывающего ордера.
	openOrder, ok := lastMatchingOrder(byPos[p.ID], p.Side)
	if ok {
		switch classifyOrder(openOrder.Status) {
		case brokerFilled:
			return s.restoreOpenConfirmed(ctx, p, openOrder)
		case brokerActive:
			ambiguous = true
			return s.restoreOpenActiveWarn(ctx, p, openOrder, closeOrder, closeResolution)
		default:
			// открывающая заявка видна сегодня и терминальна — same-day явный отказ → phantom.
			return s.restorePhantomOpen(ctx, p)
		}
	}
	// Открывающей заявки в сегодняшнем срезе НЕТ вовсе (заявка старше дня) — не признак phantom:
	// доверяем персист-состоянию (open → keep) или трактуем как рассинхрон (closing → failed + эскалация).
	return s.restoreKeptHeld(ctx, p)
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

func (s *bookSegment) applyRecoveryTransition(ctx context.Context, p *store.FinamPosition, operation store.PositionTransitionOperation, ref, expected *types.OrderRef, at time.Time, reason string) (*store.FinamPosition, error) {
	result, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: p.ID, RobotID: s.robotID, Operation: operation, OrderRef: ref,
		ExpectedOrderRef: expected, At: at, Reason: reason,
	})
	if err != nil {
		return nil, err
	}
	if result.Position == nil || result.Position.ID != p.ID || result.Position.RobotID != s.robotID {
		return nil, store.ErrPositionTransitionConflict
	}
	return result.Position, nil
}

func recoveryCloseRef(p *store.FinamPosition) *types.OrderRef {
	if p == nil || p.CloseOrderIdentityID == nil {
		return nil
	}
	ref := types.OrderRef{AccountID: p.AccountID, IdentityID: *p.CloseOrderIdentityID}
	if p.CloseOrderID != nil {
		ref.OrderID = *p.CloseOrderID
	}
	return &ref
}

// restoreCloseClosed — закрывающая заявка FILLED/EXECUTED (AC-HAPPY.4): позиция закрыта на момент рестарта.
func (s *bookSegment) restoreCloseClosed(ctx context.Context, p *store.FinamPosition, closeOrder BrokerOrder) error {
	ref, err := s.orderRefForPosition(ctx, p, closeOrder, opposite(p.Side))
	if err != nil {
		return err
	}
	closedAt := time.Now().UTC()
	if !closeOrder.TransactAt.IsZero() {
		closedAt = closeOrder.TransactAt.UTC()
	}
	if _, err := s.applyRecoveryTransition(ctx, p, store.PositionTransitionClose, &ref, nil, closedAt, ""); err != nil {
		return errors.Wrapf(err, "failed to close restored position %s", p.ID)
	}
	s.removeFromHeld(p.ID)
	s.book.logger.Info("position restored to closed (broker close filled)",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", closeOrder.ID), zap.String("status", store.PositionStatusClosed))
	return nil
}

// restoreCloseActive — закрывающая заявка активен (NEW/PARTIALLY_FILLED): доверяем паркованному ордеру БЕЗ
// повторного размещения (AC-HAPPY.5, Q1). Позиция — closing (для open → MarkClosing), close_order_id
// проставляется (для уже-closing → SetCloseOrderID). Held-позиция остаётся (блокирует новый open).
func (s *bookSegment) restoreCloseActive(ctx context.Context, p *store.FinamPosition, closeOrder BrokerOrder) error {
	ref, err := s.orderRefForPosition(ctx, p, closeOrder, opposite(p.Side))
	if err != nil {
		return err
	}
	if p.Status != store.PositionStatusClosing {
		if _, err := s.applyRecoveryTransition(ctx, p, store.PositionTransitionMarkClosing, &ref, nil, time.Now().UTC(), ""); err != nil {
			return errors.Wrapf(err, "failed to mark restored position %s closing", p.ID)
		}
	} else if _, err := s.applyRecoveryTransition(ctx, p, store.PositionTransitionBindClose, &ref, nil, time.Time{}, ""); err != nil {
		return errors.Wrapf(err, "failed to set close order id for restored closing position %s", p.ID)
	}
	restored, err := s.readPosition(ctx, p.ID)
	if err != nil {
		return err
	}
	s.addClosing(restored)
	s.book.logger.Info("position restored to closing (broker close order active, trusted)",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", closeOrder.ID), zap.String("status", store.PositionStatusClosing))
	return nil
}

// restoreOpenConfirmed — открывающий ордер FILLED/EXECUTED, эффективной закрывающей заявки нет: позиция
// подтверждена открытой (AC-EDGE.12). closing → open (RevertClosing), open остаётся.
//
// Лог пишем только при фактическом изменении/добавлении:
//   - closing → open (reverted) — реальный переход статуса → Info безусловно;
//   - уже-open — addOpen вернёт true только при ПЕРВОМ попадании позиции в канон (старт/рестарт процесса,
//     возврат после removeFromHeld) → Info «подтверждена открытой»;
//   - уже-open, позиция уже в held (идемпотентный дедуп addOpen, false) — повторное подтверждение
//     фоновой сверки (каждые ~30с) НЕ логируем: это чистый no-op, шум не нужен.
func (s *bookSegment) restoreOpenConfirmed(ctx context.Context, p *store.FinamPosition, openOrder BrokerOrder) error {
	reverted := false
	if p.Status == store.PositionStatusClosing {
		expected := recoveryCloseRef(p)
		updated, err := s.applyRecoveryTransition(ctx, p, store.PositionTransitionRevertClosing, nil, expected, time.Time{}, "")
		if err != nil {
			return errors.Wrapf(err, "failed to revert restored position %s to open", p.ID)
		}
		reverted = true
		p = updated
	}
	restored, err := s.readPosition(ctx, p.ID)
	if err != nil {
		return err
	}
	if reverted {
		s.addOpen(restored)
		s.book.logger.Info("position restored to open (broker open order filled)",
			zap.String("event_source", "position_restore"), zap.String("exec_id_source", "get_orders"),
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
			zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
			zap.String("order_id", openOrder.ID), zap.String("exec_id", openOrder.ExecID),
			zap.String("broker_status", openOrder.Status.String()),
			zap.String("filled_quantity", brokerOrderFilledQuantity(openOrder).String()),
			zap.String("position_status", store.PositionStatusOpen))
		return nil
	}
	if !s.addOpen(restored) {
		return nil // уже в held — подтверждение без изменений, лог не нужен
	}
	s.book.logger.Info("position confirmed open (broker open order filled)",
		zap.String("event_source", "position_restore"), zap.String("exec_id_source", "get_orders"),
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", openOrder.ID), zap.String("exec_id", openOrder.ExecID),
		zap.String("broker_status", openOrder.Status.String()),
		zap.String("filled_quantity", brokerOrderFilledQuantity(openOrder).String()),
		zap.String("position_status", store.PositionStatusOpen))
	return nil
}

// restoreOpenActiveWarn — открывающий ордер активен, эффективной закрывающей заявки нет: неоднозначно.
// Консервативно НЕ откатываем и НЕ закрываем — остаёмся held (open|closing) с Warn-логом
// (AC-EDGE.13, треб. 12 п.3).
func (s *bookSegment) restoreOpenActiveWarn(ctx context.Context, p *store.FinamPosition, openOrder, closeOrder BrokerOrder, closeResolution string) error {
	restored, err := s.readPosition(ctx, p.ID)
	if err != nil {
		return err
	}
	if restored.Status == store.PositionStatusClosing {
		s.addClosing(restored)
	} else {
		s.addOpen(restored)
	}
	state := activeOpenWarnState{
		Symbol: p.Symbol, PositionStatus: restored.Status,
		BrokerOrderID: openOrder.ID, BrokerOrderStatus: openOrder.Status.String(),
		BrokerFilledQty: brokerOrderFilledQuantity(openOrder).String(),
		CloseResolution: closeResolution, CloseOrderID: closeOrder.ID,
		CloseOrderStatus: closeOrder.Status.String(),
	}
	if restored.OpenOrderID != nil {
		state.PositionOpenID = *restored.OpenOrderID
	}
	if !s.shouldLogActiveOpenWarning(p.ID, state) {
		return nil
	}
	fields := []zap.Field{
		zap.String("event_source", "position_restore"), zap.String("exec_id_source", "get_orders"),
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", openOrder.ID), zap.String("exec_id", openOrder.ExecID),
		zap.String("open_order_status", openOrder.Status.String()),
		zap.String("filled_quantity", brokerOrderFilledQuantity(openOrder).String()),
		zap.Time("transact_at", openOrder.TransactAt), zap.Time("accept_at", openOrder.AcceptAt),
		zap.String("position_status", restored.Status),
		zap.String("close_order_resolution", closeResolution),
	}
	if closeResolution == "terminal_not_filled" {
		fields = append(fields,
			zap.String("close_order_id", closeOrder.ID), zap.String("close_order_exec_id", closeOrder.ExecID),
			zap.String("close_order_status", closeOrder.Status.String()), zap.String("close_order_exec_id_source", "get_orders"))
	}
	s.book.logger.Warn("position has active open order without effective close order; kept held", fields...)
	return nil
}

func (s *bookSegment) shouldLogActiveOpenWarning(positionID string, state activeOpenWarnState) bool {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	if s.activeOpenWarnLast == nil {
		s.activeOpenWarnLast = map[string]activeOpenWarnState{}
	}
	if previous, ok := s.activeOpenWarnLast[positionID]; ok && previous == state {
		return false
	}
	s.activeOpenWarnLast[positionID] = state
	return true
}

func (s *bookSegment) clearActiveOpenWarning(positionID string) {
	s.segMu.Lock()
	delete(s.activeOpenWarnLast, positionID)
	s.segMu.Unlock()
}

func (s *bookSegment) clearMissingActiveOpenWarnings(symbol string, heldIDs map[string]struct{}) {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	for positionID, state := range s.activeOpenWarnLast {
		if state.Symbol != symbol {
			continue
		}
		if _, exists := heldIDs[positionID]; !exists {
			delete(s.activeOpenWarnLast, positionID)
		}
	}
}

// restorePhantomOpen — открывающая заявка ВИДНА сегодня и терминальна (REJECTED/CANCELED): same-day явный
// отказ открытия → phantom-open (AC-EDGE.11, треб. 12 п.2). open → MarkFailed; closing → сначала RevertClosing
// (закрывающая заявка неэффективна), затем MarkFailed. Позиция удаляется из held. Отсутствие открывающей
// вовсе сюда НЕ попадает — это restoreKeptHeld (t-31).
func (s *bookSegment) restorePhantomOpen(ctx context.Context, p *store.FinamPosition) error {
	if p.Status == store.PositionStatusClosing {
		updated, err := s.applyRecoveryTransition(ctx, p, store.PositionTransitionRevertClosing, nil, recoveryCloseRef(p), time.Time{}, "")
		if err != nil {
			return errors.Wrapf(err, "failed to revert closing position %s before phantom rollback", p.ID)
		}
		p = updated
	}
	if _, err := s.applyRecoveryTransition(ctx, p, store.PositionTransitionMarkFailed, nil, nil, time.Time{}, "open_not_confirmed"); err != nil {
		return errors.Wrapf(err, "failed to mark phantom open position %s failed", p.ID)
	}
	s.removeFromHeld(p.ID)
	s.book.logger.Warn("phantom open position rolled back on restart",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("reason", "open_not_confirmed"))
	return nil
}

// restoreKeptHeld — открывающей заявки в сегодняшнем срезе НЕТ (заявка старше текущего дня и не видна
// дневному GetOrders), закрывающей заявки тоже нет (ветка закрывающей заявки уже отработана на шаге 1:
// терминальная закрывающая заявка для closing → failInconsistentClosing, для open → сверка открывающей/keep).
// Поведение зависит от статуса:
//   - open   → доверяем персист-состоянию (позиция открыта), остаёмся held; НЕ переводим в failed
//     (это и есть фикс бага «вчерашняя open → failed»);
//   - closing → рассинхрон (closing требует размещённой закрывающей заявки, а её и открывающей не видно):
//     RevertClosing → open + возврат критической ошибки → выше по цепочке RestorePositions вернёт её, фасад
//     эскалирует критически (t-43 T-4; прямого closing→failed нет — T-4.2). Не оставляем в тупике и не в failed.
func (s *bookSegment) restoreKeptHeld(ctx context.Context, p *store.FinamPosition) error {
	restored, err := s.readPosition(ctx, p.ID)
	if err != nil {
		return err
	}
	if restored.Status == store.PositionStatusClosing {
		return s.restoreCloseTerminal(ctx, p)
	}
	s.addOpen(restored)
	// t-42 (баг №4, task-3.1, AC-EDGE.4/5): фоновая сверка held ходит каждую минуту — info-подтверждение
	// выдаём только при ИЗМЕНЕНИИ статуса ИЛИ filled_quantity с прошлого тика; повторное подтверждение
	// того же состояния — тихо (без info). filled_quantity позиции = объём открывающей заявки (write-through,
	// fillBreakdown); изменение любого из них — снова info. Снимает регулярный спам `kept held`.
	filled, _, err := s.fillBreakdown(ctx, restored)
	if err != nil {
		return errors.Wrapf(err, "failed to compute filled for kept-held position %s", p.ID)
	}
	if s.confirmChanged(restored.ID, restored.Status, filled) {
		s.book.logger.Info("restore: open position kept held (no broker evidence of close)",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
			zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
			zap.String("status", restored.Status))
	}
	return nil
}

// confirmChanged возвращает true, если state позиции ИЗМЕНИЛСЯ с прошлого подтверждения сверки
// (status ИЛИ filled_quantity; AC-EDGE.4); фиксирует новое состояние и при повторном совпадении даёт
// false — чтобы не писать info на каждое тик сверки неизменной held-позиции (AC-EDGE.5, баг №4).
func (s *bookSegment) confirmChanged(id, status string, filled decimal.Decimal) bool {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	prev, ok := s.confirmLast[id]
	if ok && prev.Status == status && prev.Filled == filled {
		return false
	}
	s.confirmLast[id] = restoreConfirmState{Status: status, Filled: filled}
	return true
}

// restoreCloseTerminal — t-43 (T-4.1, баг (c)): closing-позиция с терминальной-неисполненной закрывающей
// заявкой (или вовсе без эффективной) — штатно принятый, но не исполненный близ. Прямого перехода
// closing→failed НЕ вводим (T-4.2: MarkFailed не имеет closing в from-statuses, это и есть баг №1):
// RevertClosing → open (позиция снова открыта, не тупик, не failed) + критическая ошибка → RestorePositions
// вернёт её, фасад эскалирует (AC-ERR.3) и робот останавливается для ручного разбора.
func (s *bookSegment) restoreCloseTerminal(ctx context.Context, p *store.FinamPosition) error {
	updated, err := s.applyRecoveryTransition(ctx, p, store.PositionTransitionRevertClosing, nil, recoveryCloseRef(p), time.Time{}, "")
	if err != nil {
		return errors.Wrapf(err, "failed to revert terminal-close position %s to open", p.ID)
	}
	s.addOpen(updated)
	orderID := ""
	if p.CloseOrderID != nil {
		orderID = *p.CloseOrderID
	}
	s.book.logger.Warn("close order terminal, position reverted to open + critical escalation",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", orderID), zap.String("status", store.PositionStatusOpen))
	return errors.Errorf("terminal close order for closing position %s: escalation (T-4)", p.ID)
}

// reconcileOpening классифицирует одну opening-позицию по открывающему ордеру (t-32 task-5.3):
//   - FILLED/EXECUTED → opening→open, объём = полный fill (AC-HAPPY-RESTORE.4);
//   - PARTIALLY_FILLED с fill>0 (settled-partial) → opening→open с фактич. fill (AC-HAPPY-RESTORE.6);
//   - NEW (активная, fill=0) → остаётся opening, held-блок, повторного размещения нет (AC-HAPPY-RESTORE.5);
//   - терминальная неисполненная (fill=0) ИЛИ нет открывающей вовсе → opening→failed + критическая ошибка
//     (AC-EDGE-RESTORE.7).
//
// Примечание: «PARTIALLY_FILLED-в-процессе» (AC-5) vs «settled-partial» (AC-6) по одному статусу заявки
// неразличимы — принято: открывающий PARTIALLY_FILLED с fill>0 трактуется как реально (частично) открытый
// (позиция закрываема, не «застревает» в opening); fill=0 (NEW) остаётся opening.
func (s *bookSegment) reconcileOpening(ctx context.Context, p *store.FinamPosition, byPos map[string][]BrokerOrder) error {
	openOrder, ok := lastMatchingOrder(byPos[p.ID], p.Side)
	if !ok {
		return s.failOpeningUnconfirmed(ctx, p)
	}
	switch classifyOrder(openOrder.Status) {
	case brokerFilled:
		return s.restoreOpeningToOpen(ctx, p, openOrder)
	case brokerActive:
		if brokerOrderHasFill(openOrder) {
			return s.restoreOpeningToOpen(ctx, p, openOrder)
		}
		return s.restoreOpening(ctx, p, openOrder)
	default:
		return s.failOpeningUnconfirmed(ctx, p)
	}
}

func brokerOrderHasFill(order BrokerOrder) bool {
	return order.FilledQuantity.Present && order.FilledQuantity.Value.Sign() > 0
}

func brokerOrderFilledQuantity(order BrokerOrder) decimal.Decimal {
	if order.FilledQuantity.Present {
		return order.FilledQuantity.Value
	}
	return decimal.Zero
}

// restoreOpeningToOpen — открывающий ордер opening-позиции исполнен полностью либо частично с фактическим
// fill (FILLED/EXECUTED или PARTIALLY_FILLED fill>0): opening→open (AC-HAPPY-RESTORE.4/6). Объём
// восстановленного open — filled_quantity открывающего (write-through): остаток закрытия вычислим из заявок.
func (s *bookSegment) restoreOpeningToOpen(ctx context.Context, p *store.FinamPosition, openOrder BrokerOrder) error {
	ref, err := s.orderRefForPosition(ctx, p, openOrder, p.Side)
	if err != nil {
		return err
	}
	filled := openOrder.FilledQuantity
	if filled.Present {
		if err := s.book.localOrders.UpdateOrderFilledQuantity(ctx, openOrder.ID, "", filled.Value); err != nil {
			return errors.Wrapf(err, "failed to write opening filled quantity for position %s", p.ID)
		}
	}
	openedAt := openOrder.TransactAt
	if openedAt.IsZero() {
		openedAt = openOrder.AcceptAt
	}
	if openedAt.IsZero() {
		openedAt = time.Now().UTC()
	}
	updated, err := s.applyRecoveryTransition(ctx, p, store.PositionTransitionMarkOpen, &ref, nil, openedAt, "")
	if err != nil {
		return errors.Wrapf(err, "failed to mark restored opening position %s open", p.ID)
	}
	restored := updated
	s.addOpen(restored)
	s.book.logger.Info("opening position restored to open (broker open filled)",
		zap.String("event_source", "position_restore"), zap.String("exec_id_source", "get_orders"),
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", openOrder.ID), zap.String("exec_id", openOrder.ExecID),
		zap.String("broker_status", openOrder.Status.String()),
		zap.String("filled_quantity", filled.Value.String()),
		zap.String("position_status", store.PositionStatusOpen))
	return nil
}

// restoreOpening — активная неисполненная открывающая (NEW, fill=0): opening остаётся opening, held-блок
// сохраняется (AC-HAPPY-RESTORE.5); повторного размещения нет. Источник истины — позиция из БД.
func (s *bookSegment) restoreOpening(ctx context.Context, p *store.FinamPosition, openOrder BrokerOrder) error {
	restored, err := s.readPosition(ctx, p.ID)
	if err != nil {
		return err
	}
	s.addOpening(restored)
	s.book.logger.Warn("opening position kept opening (broker open order active)",
		zap.String("event_source", "position_restore"), zap.String("exec_id_source", "get_orders"),
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
		zap.String("order_id", openOrder.ID), zap.String("exec_id", openOrder.ExecID),
		zap.String("broker_status", openOrder.Status.String()),
		zap.String("filled_quantity", brokerOrderFilledQuantity(openOrder).String()),
		zap.String("position_status", store.PositionStatusOpening))
	return nil
}

// failOpeningUnconfirmed — opening без подтверждающей открывающей (терминальная с 0 fill / нет вовсе):
// рассинхрон/phantom → opening→failed + критическая ошибка (AC-EDGE-RESTORE.7). Контраст: open → keep,
// closing → closing→failed (прежние ветки). Удаление из held; выше RestorePositions вернёт ошибку, фасад
// эскалирует критически (AC-ERR.2/3).
func (s *bookSegment) failOpeningUnconfirmed(ctx context.Context, p *store.FinamPosition) error {
	if _, err := s.applyRecoveryTransition(ctx, p, store.PositionTransitionMarkFailed, nil, nil, time.Time{}, "open_not_confirmed"); err != nil {
		return errors.Wrapf(err, "failed to mark unconfirmed opening position %s failed", p.ID)
	}
	s.removeFromHeld(p.ID)
	return errors.Errorf("unconfirmed opening position %s: no filled/live open order", p.ID)
}

// addClosing кладёт closing-позицию в held (канон byPos/bySymbol, статус closing) без повторного
// размещения; дедуп по positionID (ипдемпотентность повторного Restore, AC-EDGE.4). Возвращает true,
// если позиция добавлена сейчас, false — уже лежала в каноне (идемпотентный no-op).
func (s *bookSegment) addClosing(p *store.FinamPosition) bool {
	s.segMu.Lock()
	if _, ok := s.byPos[p.ID]; ok {
		s.segMu.Unlock()
		return false
	}
	s.byPos[p.ID] = p
	s.bySymbol[p.Symbol] = append(s.bySymbol[p.Symbol], p)
	delete(s.pendingPos, p.Symbol)
	s.segMu.Unlock()
	s.syncPositionSizeMetric(p.Symbol)
	return true
}

// removeFromHeld удаляет позицию из канона сегмента (byPos/bySymbol) — для закрытой/failed.
func (s *bookSegment) removeFromHeld(id string) {
	s.segMu.Lock()
	var symbol string
	if p, ok := s.byPos[id]; ok {
		symbol = p.Symbol
		s.bySymbol[p.Symbol] = removeByID(s.bySymbol[p.Symbol], id)
		delete(s.byPos, id)
	}
	s.segMu.Unlock()
	if symbol != "" {
		s.syncPositionSizeMetric(symbol)
	}
}

// tryRestoreFromLocalOrder восстанавливает draft в open по ЛОКАЛЬНОЙ заявке позиции
// (finam_orders.position_id = draft.ID) с совпадающим направлением (26a-viii, корнер-кейс
// «MarkOpen не успел»). Записывает в канон сегмента (N3). Возвращает true, если восстановлена.
func (s *bookSegment) tryRestoreFromLocalOrder(ctx context.Context, d *store.FinamPosition) (bool, error) {
	unlock := s.book.lockPosition(d.ID)
	defer unlock()
	current, err := s.book.positions.GetPositionByID(ctx, d.ID)
	if err != nil {
		return false, errors.Wrapf(err, "failed to refresh draft position %s before local recovery", d.ID)
	}
	if current == nil || current.RobotID != s.robotID || current.Status != store.PositionStatusDraft {
		return false, nil
	}
	d = current
	orders, err := s.book.localOrders.ListKnownOrders(ctx, d.ID)
	if err != nil {
		return false, errors.Wrapf(err, "failed to read local orders for position %s", d.ID)
	}
	for _, known := range orders {
		if known.PositionID == nil || *known.PositionID != d.ID {
			return false, &types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "local order is listed under a different position"}
		}
		if known.Side == nil || *known.Side == "" {
			return false, &types.IdentityError{Kind: types.ErrLegacyIdentityUnresolved, Reason: "local order side attribution is unknown"}
		}
		if *known.Side != d.Side {
			continue // сверка направления (26a-viii): только открывающая заявка той же стороны
		}
		if known.Ref.OrderID == "" {
			return false, errors.Errorf("local recovery order for draft %s has no OrderId; ExecId cannot identify an order across sources", d.ID)
		}
		ref := known.Ref
		if err := ref.Validate(); err != nil {
			return false, errors.Wrap(err, "local recovery order has no canonical identity")
		}
		openedAt := time.Now().UTC()
		if known.Payload != nil && known.Payload.TransactAt != nil {
			openedAt = known.Payload.TransactAt.UTC()
		}
		updated, err := s.applyRecoveryTransition(ctx, d, store.PositionTransitionMarkOpen, &ref, nil, openedAt, "")
		if err != nil {
			return false, errors.Wrapf(err, "failed to open restored position %s from local order", d.ID)
		}
		// Источник истины — позиция из БД после MarkOpen (аналогично applyOpenResult): не пересоздаём
		// структуру в памяти, а читаем обновлённую (status/open_order_id/opened_at) из хранилища.
		s.addOpen(updated)
		s.book.logger.Info("draft restored to open (local persisted order)",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
			zap.String("symbol", updated.Symbol), zap.String("position_id", d.ID),
			zap.String("order_id", ref.OrderID), zap.String("status", store.PositionStatusOpen))
		return true, nil
	}
	return false, nil
}

// restoreOpen переводит draft → open с opened_at из брокерской метки и записывает в канон сегмента.
func (s *bookSegment) restoreOpen(ctx context.Context, d *store.FinamPosition, o BrokerOrder) error {
	ref, err := s.orderRefForPosition(ctx, d, o, d.Side)
	if err != nil {
		return err
	}
	openedAt := o.TransactAt
	if openedAt.IsZero() {
		openedAt = o.AcceptAt
	}
	if openedAt.IsZero() {
		openedAt = time.Now().UTC()
	}
	updated, err := s.applyRecoveryTransition(ctx, d, store.PositionTransitionMarkOpen, &ref, nil, openedAt, "")
	if err != nil {
		return errors.Wrapf(err, "failed to open restored position %s", d.ID)
	}
	// Источник истины — позиция из БД после MarkOpen (аналогично applyOpenResult): читаем обновлённую
	// (status/open_order_id/opened_at) вместо ручного дублирования полей в памяти.
	p := updated
	s.addOpen(p)
	s.book.logger.Info("draft restored to open (broker filled)",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", d.ID),
		zap.String("order_id", o.ID), zap.String("status", store.PositionStatusOpen))
	return nil
}

// restorePending переводит draft → opening (активная неисполненная заявка, 26g) в openingHold — стратегия
// не открывает новую позицию по этому символу. (t-32: статус открывающего ордера — opening.)
func (s *bookSegment) restorePending(ctx context.Context, d *store.FinamPosition, o BrokerOrder) error {
	ref, err := s.orderRefForPosition(ctx, d, o, d.Side)
	if err != nil {
		return err
	}
	updated, err := s.applyRecoveryTransition(ctx, d, store.PositionTransitionMarkOpening, &ref, nil, time.Time{}, "")
	if err != nil {
		return errors.Wrapf(err, "failed to mark restored position %s opening", d.ID)
	}
	// Источник истины — позиция из БД после MarkOpening (status/open_order_id): читаем обновлённую
	// вместо ручного дублирования полей.
	p := updated
	s.segMu.Lock()
	s.pendingPos[p.Symbol] = p
	s.segMu.Unlock()
	s.book.logger.Warn("draft restored to opening (open order active)",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", d.ID),
		zap.String("order_id", o.ID), zap.String("status", store.PositionStatusOpening))
	return nil
}

// orderRefForPosition разрешает broker OrderId в canonical identity перед любым persisted transition.
// Если identity ещё не записана, используется только проверенная attribution из уже выбранной
// позиции; конфликт или ошибка reader не превращаются в raw-ID fallback.
func (s *bookSegment) orderRefForPosition(ctx context.Context, p *store.FinamPosition, order BrokerOrder, side string) (types.OrderRef, error) {
	if order.ID == "" {
		return types.OrderRef{}, recoveryOrderError(types.ErrInvalidIdentity, p, order, side)
	}
	known, err := s.book.localOrders.LookupKnownOrder(ctx, order.ID, "")
	if err != nil {
		return types.OrderRef{}, recoveryOrderError(err, p, order, side)
	}
	if known != nil {
		if known.Ref.AccountID != s.book.accountID ||
			(known.RobotID != nil && *known.RobotID != p.RobotID) ||
			(known.PositionID != nil && *known.PositionID != p.ID) ||
			(known.Side != nil && *known.Side != side) ||
			(known.Symbol != nil && *known.Symbol != p.Symbol) {
			return types.OrderRef{}, recoveryOrderError(&types.IdentityError{Kind: types.ErrIdentityConflict, Reason: "recovery order attribution conflicts with position"}, p, order, side)
		}
		return known.Ref, nil
	}
	if order.IdentityID != uuid.Nil {
		ref := types.OrderRef{AccountID: s.book.accountID, IdentityID: order.IdentityID, OrderID: order.ID}
		if err := ref.Validate(); err != nil {
			return types.OrderRef{}, recoveryOrderError(err, p, order, side)
		}
		return ref, nil
	}
	ref, err := s.book.localOrders.RecordEvidence(ctx, store.OrderEvidence{
		AccountID: s.book.accountID, OrderID: order.ID,
		// Broker snapshot и UUID-метка не доказывают run размещения заявки.
		// Неизвестное происхождение остаётся NULL до validated evidence.
		RobotID: &p.RobotID, PositionID: p.ID, Symbol: p.Symbol, Side: side,
	})
	if err != nil {
		return types.OrderRef{}, recoveryOrderError(err, p, order, side)
	}
	return ref, nil
}

func recoveryOrderError(err error, p *store.FinamPosition, order BrokerOrder, side string) error {
	return errors.Wrapf(err,
		"event_source=position_restore exec_id_source=get_orders operation=resolve_order_identity account_id=%q robot_id=%q position_id=%q symbol=%q side=%q order_id=%q exec_id=%q status=%q filled_quantity=%q transact_at=%q accept_at=%q",
		p.AccountID, p.RobotID, p.ID, p.Symbol, side, order.ID, order.ExecID, order.Status.String(),
		brokerOrderFilledQuantity(order).String(), order.TransactAt.UTC().Format(time.RFC3339Nano),
		order.AcceptAt.UTC().Format(time.RFC3339Nano))
}

// restoreRollback переводит draft → failed (restart_aborted): нет брокерского подтверждения (26a-v/vi).
func (s *bookSegment) restoreRollback(ctx context.Context, d *store.FinamPosition, reason string) error {
	if _, err := s.applyRecoveryTransition(ctx, d, store.PositionTransitionMarkFailed, nil, nil, time.Time{}, "restart_aborted"); err != nil {
		return errors.Wrapf(err, "failed to rollback stuck draft position %s", d.ID)
	}
	s.book.logger.Warn("stuck draft rolled back on restart",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("symbol", d.Symbol), zap.String("position_id", d.ID),
		zap.String("reason", reason))
	return nil
}
