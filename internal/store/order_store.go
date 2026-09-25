package store

import (
	"context"
	"database/sql"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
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

const orderColumns = "id, order_id, exec_id, robot_id, run_id, position_id, side, symbol, status, quantity, filled_quantity, transact_at, created_at"

// orderDualKeyWhere — SQL-условие поиска заявки по одному из двух id события (OrderId/ExecId, t-42
// баг №2): `order_id = id OR exec_id = id` для каждого НЕПУСТОГО id события. Пустые id отфильтрованы
// guard'ом ($1/$2 <> ''), чтобы событие без ключей не матчило запись с пустым exec_id (AC-EDGE.1).
func orderDualKeyWhere() string {
	return "(($1 <> '' AND (order_id = $1 OR exec_id = $1)) OR ($2 <> '' AND (order_id = $2 OR exec_id = $2)))"
}

// orderScan сканирует строку в FinamOrder
func orderScan(scanner interface{ Scan(...interface{}) error }) (*FinamOrder, error) {
	var o FinamOrder
	err := scanner.Scan(
		&o.ID, &o.OrderID, &o.ExecID, &o.RobotID, &o.RunID, &o.PositionID, &o.Side, &o.Symbol,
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
			(order_id, exec_id, robot_id, run_id, position_id, side, symbol, status, quantity, filled_quantity, transact_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (order_id) DO NOTHING
		RETURNING id`,
		o.OrderID, o.ExecID, o.RobotID, o.RunID, o.PositionID, o.Side, o.Symbol,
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

// GetOrderByID возвращает сохранённый ордер по ОДНОМУ ИЗ двух биржевых id (OrderId или ExecId)
// события; nil если не найден (t-42, баг №2). Брокер в разных источниках отдаёт id заявки
// несимметрично (на Place часто только ExecId; в stream/GetOrders — связку OrderId|ExecId), поэтому
// матч идёт по обоим полям записи: `order_id = id OR exec_id = id` для каждого непустого id события
// (AC-HAPPY.1). Оба id события пустые → nil (матч невозможен, AC-EDGE.1). При нахождении по одному
// полю, а пустом exec_id записи — дописывает отсутствующий второй id из события (установка связки,
// AC-HAPPY.3); ключ строки order_id не трогается (UNIQUE/идемпотентность целы).
func (s *OrderStore) GetOrderByID(ctx context.Context, orderID, execID string) (*FinamOrder, error) {
	if orderID == "" && execID == "" {
		return nil, nil // нет ни одного ключа для матча (AC-EDGE.1)
	}
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT `+orderColumns+` FROM finam_orders WHERE `+orderDualKeyWhere(), orderID, execID)
	o, err := orderScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get order by %s/%s", orderID, execID)
	}
	// Дописывание связки (AC-HAPPY.3): запись нашлась (например по order_id события), а exec_id в ней
	// ещё пуст — допишем второй id из события, чтобы последующие события по любому ключу находились.
	// CreateOrder пишет пустую строку (''), а не NULL, поэтому условие — empty-or-null.
	if execID != "" && o.ExecID == "" {
		if _, err := db.ExecContext(ctx, `UPDATE finam_orders SET exec_id = $2 WHERE id = $1 AND (exec_id IS NULL OR exec_id = '')`, o.ID, execID); err != nil {
			return nil, errors.Wrapf(err, "failed to link exec_id %s to order %s", execID, o.ID)
		}
		o.ExecID = execID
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

// UpdateOrderFilledQuantity монотонно обновляет исполненный объём (filled_quantity) заявки по
// ОДНОМУ ИЗ двух биржевых id события (t-32 write-through, t-42 баг №2): пишет ТОЛЬКО если новое
// значение больше текущего — идемпотентно и монотонно (повторная/более-старая строка fill не
// откатывает объём назад; AC-EDGE-STREAM.2, AC-EDGE-CLOSE.1). Матч по обоим ключам (order_id/exec_id),
// как в GetOrderByID, атрибуция fill не зависит от того, под каким id записана заявка (AC-HAPPY.4).
// filled_quantity — авторитетный объём открытия/закрытия (размер закрытия берётся из него).
// Несуществующие id — no-op (без ошибки, идемпотентно). Ошибка БД возвращается (AC-ERR.2, эскалация).
func (s *OrderStore) UpdateOrderFilledQuantity(ctx context.Context, orderID, execID string, filled decimal.Decimal) error {
	db := s.getDB(ctx)

	// filled — ДЕСЯТИЧНЫЙ (t-34 §10): передаётся как операнд в числовом сравнении numeric < (монотонно,
	// дробные лоты без потери). decimal.Decimal реализует driver.Valuer → параметр-строка, драйвер
	// приводит к numeric.
	_, err := db.ExecContext(ctx, `
		UPDATE finam_orders SET filled_quantity = $3
		WHERE filled_quantity < $3 AND (`+orderDualKeyWhere()+`)`,
		orderID, execID, filled)
	if err != nil {
		return errors.Wrapf(err, "failed to update filled_quantity on order %s/%s", orderID, execID)
	}
	return nil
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
