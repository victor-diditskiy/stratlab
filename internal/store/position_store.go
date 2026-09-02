package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
)

// PositionStore — репозиторий позиций робота (R3); двухфазное создание c enum status
// (треб. 25a/26). Все переходы статуса транзакционны (unit-of-work, решение [F]):
// изменение finam_positions и запись перехода в position_events — в одной sql.Tx (AC-RACE.5).
type PositionStore struct {
	db *sql.DB
}

// NewPositionStore создаёт PositionStore.
func NewPositionStore(db *sql.DB) *PositionStore {
	return &PositionStore{db: db}
}

var (
	// ErrPositionNotFound — позиция с таким id не найдена.
	ErrPositionNotFound = errors.New("position not found")
	// ErrPositionInvalidTransition — переход статуса позиции недопустим.
	ErrPositionInvalidTransition = errors.New("invalid position status transition")
)

// getDB возвращает БД или транзакцию из контекста.
func (s *PositionStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// inTx выполняет fn внутри единой транзакции: при ошибке fn откат, иначе commit.
// tctx несёт транзакцию, поэтому вложенные s.getDB(tctx) пишут в неё.
func (s *PositionStore) inTx(ctx context.Context, fn func(tctx context.Context) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer func() { _ = tx.Rollback() }()

	tctx := WithTx(ctx, tx)
	if err := fn(tctx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}
	return nil
}

const positionColumns = "id, robot_id, run_id, symbol, side, status, opened_at, closed_at, open_order_id, close_order_id, open_price, close_price, commission, pnl, exchange, created_at, updated_at"

// positionScan сканирует строку в FinamPosition.
func positionScan(scanner interface{ Scan(...interface{}) error }) (*FinamPosition, error) {
	var p FinamPosition
	// opened_at может быть NULL (draft-позиция до размещения заявки, треб. 12c/AC-HAPPY.2),
	// поэтому сканируется через sql.NullTime (нельзя писать NULL в time.Time напрямую).
	// Прочие nullable-поля (ClosedAt/order-id/цены) — одиночные указатели, database/sql
	// сам проставляет NULL → nil.
	var openedAt sql.NullTime
	err := scanner.Scan(
		&p.ID, &p.RobotID, &p.RunID, &p.Symbol, &p.Side, &p.Status,
		&openedAt, &p.ClosedAt, &p.OpenOrderID, &p.CloseOrderID,
		&p.OpenPrice, &p.ClosePrice, &p.Commission, &p.Pnl,
		&p.Exchange, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.OpenedAt = openedAt.Time
	return &p, nil
}

// CreatePosition создаёт позицию в заданном статусе и атомарно логирует начальное состояние
// в position_events (→ status). PM создаёт draft без open_order_id до размещения заявки
// (треб. 12c, AC-HAPPY.2); закрытые/открытые позиции (legacy) создаются с соответствующим статусом.
func (s *PositionStore) CreatePosition(ctx context.Context, p *FinamPosition) error {
	return s.inTx(ctx, func(tctx context.Context) error {
		var openedAt interface{}
		if !p.OpenedAt.IsZero() {
			openedAt = p.OpenedAt
		}

		row := s.getDB(tctx).QueryRowContext(tctx, `
			INSERT INTO finam_positions
				(robot_id, run_id, symbol, side, status, opened_at, open_order_id, exchange)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id`,
			p.RobotID, p.RunID, p.Symbol, p.Side, p.Status, openedAt, p.OpenOrderID, p.Exchange,
		)
		if err := row.Scan(&p.ID); err != nil {
			return errors.Wrapf(err, "failed to create position for robot %s", p.RobotID)
		}

		return s.insertEvent(tctx, &PositionEvent{
			PositionID: p.ID,
			RobotID:    p.RobotID,
			RunID:      p.RunID,
			Symbol:     p.Symbol,
			ToStatus:   p.Status,
		})
	})
}

// GetPositionByID возвращает позицию по id; nil если не найдена.
func (s *PositionStore) GetPositionByID(ctx context.Context, id string) (*FinamPosition, error) {
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT `+positionColumns+` FROM finam_positions WHERE id = $1`, id)
	p, err := positionScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get position by id %s", id)
	}
	return p, nil
}

// GetOpenPositionsByRobot возвращает открытые позиции робота (status = 'open') для
// восстановления и обработки (треб. 26, решение [B]).
func (s *PositionStore) GetOpenPositionsByRobot(ctx context.Context, robotID string) ([]*FinamPosition, error) {
	return s.getPositionsByRobotStatus(ctx, robotID, PositionStatusOpen)
}

// GetDraftPositionsByRobot возвращает draft-позиции робота (status = 'draft') для обработки
// «зависших» незавершённых запусков на старте (треб. 26a, AC-EDGE.6).
func (s *PositionStore) GetDraftPositionsByRobot(ctx context.Context, robotID string) ([]*FinamPosition, error) {
	return s.getPositionsByRobotStatus(ctx, robotID, PositionStatusDraft)
}

func (s *PositionStore) getPositionsByRobotStatus(ctx context.Context, robotID, status string) ([]*FinamPosition, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT `+positionColumns+` FROM finam_positions WHERE robot_id = $1 AND status = $2 ORDER BY opened_at`,
		robotID, status,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get positions status %s for robot %s", status, robotID)
	}
	defer rows.Close()

	var positions []*FinamPosition
	for rows.Next() {
		p, err := positionScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan position")
		}
		positions = append(positions, p)
	}
	return positions, rows.Err()
}

// CountByStatus возвращает количество позиций заданного статуса (замена CountByIsOpen, [B]).
func (s *PositionStore) CountByStatus(ctx context.Context, status string) (int64, error) {
	db := s.getDB(ctx)

	var n int64
	err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM finam_positions WHERE status = $1`, status,
	).Scan(&n)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to count positions by status %s", status)
	}
	return n, nil
}

// MarkOpen переводит draft → open, проставляет open_order_id и opened_at, атомарно с записью
// аудита (треб. 12c/26, решение [D]). Идемпотентен (AC-EDGE.10): повторный вызов для уже
// открытой позиции — no-op; переход не из draft — ошибка.
func (s *PositionStore) MarkOpen(ctx context.Context, id, openOrderID string, openedAt time.Time) error {
	return s.transition(ctx, id, PositionStatusOpen, func(tctx context.Context, p *FinamPosition) error {
		res, err := s.getDB(tctx).ExecContext(tctx, `
			UPDATE finam_positions
			SET status = $2, open_order_id = $3, opened_at = $4, updated_at = NOW()
			WHERE id = $1`,
			id, PositionStatusOpen, openOrderID, openedAt,
		)
		if err != nil {
			return errors.Wrapf(err, "failed to mark position %s open", id)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return errors.Wrapf(ErrPositionNotFound, "position %s to open", id)
		}
		return nil
	}, openOrderID, nil)
}

// MarkFailed переводит draft → failed (сбой исполнения или откат «зависшего» draft, AC-ERR.1/26a),
// атомарно с записью аудита. Идемпотентен для already-failed; переход не из draft — ошибка.
// reason используется только для логируемого/диагностируемого смысла, в БД не хранится.
func (s *PositionStore) MarkFailed(ctx context.Context, id, reason string) error {
	return s.transition(ctx, id, PositionStatusFailed, func(tctx context.Context, p *FinamPosition) error {
		res, err := s.getDB(tctx).ExecContext(tctx, `
			UPDATE finam_positions SET status = $2, updated_at = NOW() WHERE id = $1`,
			id, PositionStatusFailed,
		)
		if err != nil {
			return errors.Wrapf(err, "failed to mark position %s failed", id)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return errors.Wrapf(ErrPositionNotFound, "position %s to fail", id)
		}
		return nil
	}, "", ptrStr(reason))
}

// MarkPending переводит draft → pending (восстановление позиции по активной неисполненной
// брокерской заявке NEW/PARTIALLY_FILLED, треб. 26a-iv/AC-EDGE.16): pending — персистентный
// «открытый in-flight», ТС знает об открытой заявке и не открывает новую позицию (26g).
// Проставляет open_order_id (биржевой id найденного ордера). Идемпотентен для already-pending;
// переход не из draft — ошибка.
func (s *PositionStore) MarkPending(ctx context.Context, id, openOrderID string) error {
	return s.transition(ctx, id, PositionStatusPending, func(tctx context.Context, p *FinamPosition) error {
		res, err := s.getDB(tctx).ExecContext(tctx, `
			UPDATE finam_positions
			SET status = $2, open_order_id = $3, updated_at = NOW()
			WHERE id = $1`,
			id, PositionStatusPending, openOrderID,
		)
		if err != nil {
			return errors.Wrapf(err, "failed to mark position %s pending", id)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return errors.Wrapf(ErrPositionNotFound, "position %s to pending", id)
		}
		return nil
	}, openOrderID, nil)
}

// ClosePosition закрывает позицию (status = 'closed') с закрывающим ордером/временем и данными,
// атомарно с записью аудита open → closed (треб. 26, [F]; AC-HAPPY.5/AC-RACE.5).
// Цена закрытия/комиссия/PnL передаются как *decimal.Decimal (на реальном пути NULL).
// Идемпотентен для уже закрытой позиции.
func (s *PositionStore) ClosePosition(ctx context.Context, id string, closeOrderID string, closedAt time.Time,
	closePrice, commission, pnl *decimal.Decimal) error {
	return s.transition(ctx, id, PositionStatusClosed, func(tctx context.Context, p *FinamPosition) error {
		res, err := s.getDB(tctx).ExecContext(tctx, `
			UPDATE finam_positions
			SET status = $2, closed_at = $3, close_order_id = $4,
				close_price = $5, commission = $6, pnl = $7, updated_at = NOW()
			WHERE id = $1`,
			id, PositionStatusClosed, closedAt, closeOrderID, closePrice, commission, pnl,
		)
		if err != nil {
			return errors.Wrapf(err, "failed to close position %s", id)
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return errors.Wrapf(ErrPositionNotFound, "position %s to close", id)
		}
		return nil
	}, closeOrderID, nil)
}

// transition — общий транзакционный переход статуса: проверка допустимости, применение
// изменения (apply), атомарная запись аудита from→to. Идемпотентность для to-status.
// orderID/requestID прокидываются в аудит-запись при наличии.
func (s *PositionStore) transition(ctx context.Context, id, toStatus string, apply func(tctx context.Context, p *FinamPosition) error, orderID string, requestID *string) error {
	return s.inTx(ctx, func(tctx context.Context) error {
		p, err := s.GetPositionByID(tctx, id)
		if err != nil {
			return err
		}
		if p == nil {
			return errors.Wrapf(ErrPositionNotFound, "position %s", id)
		}
		if p.Status == toStatus {
			return nil // идемпотентно: повторная доставка не ломает статус (AC-EDGE.10)
		}
		if p.Status != PositionStatusDraft && p.Status != PositionStatusOpen {
			return errors.Wrapf(ErrPositionInvalidTransition, "from %s to %s", p.Status, toStatus)
		}

		if err := apply(tctx, p); err != nil {
			return err
		}

		var orderIDPtr *string
		if orderID != "" {
			orderIDPtr = ptrStr(orderID)
		}
		return s.insertEvent(tctx, &PositionEvent{
			PositionID: p.ID,
			RobotID:    p.RobotID,
			RunID:      p.RunID,
			Symbol:     p.Symbol,
			FromStatus: p.Status,
			ToStatus:   toStatus,
			RequestID:  requestID,
			OrderID:    orderIDPtr,
		})
	})
}

// insertEvent добавляет запись в position_events (audit-trail, append-only).
func (s *PositionStore) insertEvent(ctx context.Context, ev *PositionEvent) error {
	_, err := s.getDB(ctx).ExecContext(ctx, `
		INSERT INTO position_events
			(position_id, robot_id, run_id, symbol, from_status, to_status, request_id, order_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		ev.PositionID, ev.RobotID, ev.RunID, ev.Symbol, nullableStr(ev.FromStatus),
		ev.ToStatus, ev.RequestID, ev.OrderID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to write position event for position %s", ev.PositionID)
	}
	return nil
}

// positionEventScan сканирует строку position_events в PositionEvent (треб. 26b–26f).
// from_status у начального события создания — NULL, поэтому сканируется через sql.NullString
// (нельзя писать NULL в string напрямую); остальные nullable-поля (run_id/request_id/order_id) —
// одиночные указатели, database/sql сам ставит NULL → nil.
func positionEventScan(scanner interface{ Scan(...interface{}) error }) (*PositionEvent, error) {
	var e PositionEvent
	var fromStatus sql.NullString
	err := scanner.Scan(
		&e.ID, &e.PositionID, &e.RobotID, &e.RunID, &e.Symbol,
		&fromStatus, &e.ToStatus, &e.EventTime, &e.RequestID, &e.OrderID,
	)
	if err != nil {
		return nil, err
	}
	e.FromStatus = fromStatus.String
	return &e, nil
}

// GetPositionEventsByPositionID возвращает историю переходов позиции (чтение, т.к. восстановить
// последовательность изменений — треб. 26e; источник истины всё равно finam_positions).
func (s *PositionStore) GetPositionEventsByPositionID(ctx context.Context, positionID string) ([]*PositionEvent, error) {
	return s.queryEvents(ctx, `WHERE position_id = $1 ORDER BY event_time`, positionID)
}

func (s *PositionStore) queryEvents(ctx context.Context, where string, args ...interface{}) ([]*PositionEvent, error) {
	db := s.getDB(ctx)
	rows, err := db.QueryContext(ctx, `
		SELECT id, position_id, robot_id, run_id, symbol, from_status, to_status, event_time, request_id, order_id
		FROM position_events `+where, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to query position events")
	}
	defer rows.Close()

	var out []*PositionEvent
	for rows.Next() {
		e, err := positionEventScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan position event")
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func nullableStr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ptrStr(s string) *string { return &s }
