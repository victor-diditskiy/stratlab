package store

import (
	"context"
	"database/sql"

	"github.com/pkg/errors"
)

// OrderStore — репозиторий ордеров робота (R3.3)
type OrderStore struct {
	db *sql.DB
}

// NewOrderStore создаёт OrderStore
func NewOrderStore(db *sql.DB) *OrderStore {
	return &OrderStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста
func (s *OrderStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

const orderColumns = "id, order_id, robot_id, run_id, position_id, side, symbol, status, quantity, filled_quantity, transact_at, created_at"

// orderScan сканирует строку в FinamOrder
func orderScan(scanner interface{ Scan(...interface{}) error }) (*FinamOrder, error) {
	var o FinamOrder
	err := scanner.Scan(
		&o.ID, &o.OrderID, &o.RobotID, &o.RunID, &o.PositionID, &o.Side, &o.Symbol,
		&o.Status, &o.Quantity, &o.FilledQuantity, &o.TransactAt, &o.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// CreateOrder идемпотентно сохраняет ордер по биржевому order_id (R3.3, AC-EDGE.5).
// Повторная доставка того же ордера не создаёт дубликат; returns ok=false если запись уже была.
func (s *OrderStore) CreateOrder(ctx context.Context, o *FinamOrder) (ok bool, err error) {
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `
		INSERT INTO finam_orders
			(order_id, robot_id, run_id, position_id, side, symbol, status, quantity, filled_quantity, transact_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (order_id) DO NOTHING
		RETURNING id`,
		o.OrderID, o.RobotID, o.RunID, o.PositionID, o.Side, o.Symbol,
		o.Status, o.Quantity, o.FilledQuantity, o.TransactAt,
	)
	err = row.Scan(&o.ID)
	if err == sql.ErrNoRows { // конфликт по order_id — запись уже существовала
		return false, nil
	}
	if err != nil {
		return false, errors.Wrapf(err, "failed to create order %s", o.OrderID)
	}
	return true, nil
}

// GetOrderByID возвращает сохранённый ордер по order_id; nil если не найден.
func (s *OrderStore) GetOrderByID(ctx context.Context, orderID string) (*FinamOrder, error) {
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT `+orderColumns+` FROM finam_orders WHERE order_id = $1`, orderID)
	o, err := orderScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get order by order_id %s", orderID)
	}
	return o, nil
}

// GetOrdersByPositionID возвращает локальные заявки позиции (finam_orders.position_id = id),
// упорядоченные по времени создания. Используется PositionManager при восстановлении draft в
// корнер-кейсе «заявка размещена и сохранена, но MarkOpen не успел обновить статус/open_order_id»
// (26a-viii): по локальной заявке позиция восстанавливается без обращения к брокеру.
func (s *OrderStore) GetOrdersByPositionID(ctx context.Context, positionID string) ([]*FinamOrder, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT `+orderColumns+` FROM finam_orders WHERE position_id = $1 ORDER BY created_at ASC`,
		positionID,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get orders by position_id %s", positionID)
	}
	defer rows.Close()

	var out []*FinamOrder
	for rows.Next() {
		o, err := orderScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan order")
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// SetPositionID связывает ордер с позицией по биржевому order_id (R3.3).
// Используется после создания позиции, чтобы открывающий/закрывающий ордер
// ссылался на неё, — ордер может быть создан раньше самой позиции.
func (s *OrderStore) SetPositionID(ctx context.Context, orderID, positionID string) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `UPDATE finam_orders SET position_id = $2 WHERE order_id = $1`, orderID, positionID)
	if err != nil {
		return errors.Wrapf(err, "failed to set position_id %s on order %s", positionID, orderID)
	}
	return nil
}
