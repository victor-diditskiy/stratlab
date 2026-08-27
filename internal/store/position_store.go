package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
)

// PositionStore — репозиторий позиций робота (R3)
type PositionStore struct {
	db *sql.DB
}

// NewPositionStore создаёт PositionStore
func NewPositionStore(db *sql.DB) *PositionStore {
	return &PositionStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста
func (s *PositionStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

const positionColumns = "id, robot_id, run_id, symbol, side, is_open, opened_at, closed_at, open_order_id, close_order_id, open_price, close_price, commission, pnl, exchange, created_at, updated_at"

// positionScan сканирует строку в FinamPosition
func positionScan(scanner interface{ Scan(...interface{}) error }) (*FinamPosition, error) {
	var p FinamPosition
	err := scanner.Scan(
		&p.ID, &p.RobotID, &p.RunID, &p.Symbol, &p.Side, &p.IsOpen,
		&p.OpenedAt, &p.ClosedAt, &p.OpenOrderID, &p.CloseOrderID,
		&p.OpenPrice, &p.ClosePrice, &p.Commission, &p.Pnl,
		&p.Exchange, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreatePosition фиксирует открытие позиции (R3.1, AC-HAPPY.7).
func (s *PositionStore) CreatePosition(ctx context.Context, p *FinamPosition) error {
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `
		INSERT INTO finam_positions
			(robot_id, run_id, symbol, side, is_open, opened_at, open_order_id, exchange)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		p.RobotID, p.RunID, p.Symbol, p.Side, p.IsOpen, p.OpenedAt, p.OpenOrderID, p.Exchange,
	)
	if err := row.Scan(&p.ID); err != nil {
		return errors.Wrapf(err, "failed to create position for robot %s", p.RobotID)
	}
	return nil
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

// GetOpenPositionsByRobot возвращает открытые позиции робота для восстановления (R4.1, AC-HAPPY.10/14).
func (s *PositionStore) GetOpenPositionsByRobot(ctx context.Context, robotID string) ([]*FinamPosition, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT `+positionColumns+` FROM finam_positions WHERE robot_id = $1 AND is_open = TRUE ORDER BY opened_at`,
		robotID,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get open positions for robot %s", robotID)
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

// CountByIsOpen возвращает количество открытых (isOpen=true) или закрытых позиций.
func (s *PositionStore) CountByIsOpen(ctx context.Context, isOpen bool) (int64, error) {
	db := s.getDB(ctx)

	var n int64
	err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM finam_positions WHERE is_open = $1`, isOpen,
	).Scan(&n)
	if err != nil {
		return 0, errors.Wrap(err, "failed to count positions by is_open")
	}
	return n, nil
}

// ClosePosition закрывает позицию: закрывающий ордер, время, доступные данные (R3.2, AC-HAPPY.8).
// Цена закрытия/комиссия/PnL передаются как *decimal.Decimal (на реальном пути NULL).
func (s *PositionStore) ClosePosition(ctx context.Context, id string, closeOrderID string, closedAt time.Time,
	closePrice, commission, pnl *decimal.Decimal) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		UPDATE finam_positions
		SET is_open = FALSE, closed_at = $2, close_order_id = $3,
			close_price = $4, commission = $5, pnl = $6, updated_at = NOW()
		WHERE id = $1`,
		id, closedAt, closeOrderID, closePrice, commission, pnl,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to close position %s", id)
	}
	return nil
}
