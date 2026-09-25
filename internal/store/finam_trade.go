package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
)

// FinamTrade — запись трейд-ленты (spec/t-34, task-1.2; append-only таблица finam_trades).
// Единый автор исполнений для метрик агрегирующего уровня (треб. 20): трейд пишется ОДИН раз
// (идемпотентно по trade_id), все агрегаты (VWAP/profit/slippage) строятся по этой ленте.
// Цена — float (R4.1), размер — decimal NUMERIC (§10: магнитуда, направление — Side).
// position_id NOT NULL (без FK — позиция может быть удалена; лента остаётся источником истины).
type FinamTrade struct {
	TradeID    string           // биржевой id сделки (ключ идемпотентности, UNIQUE)
	OrderID    string           // биржевой id заявки (атрибуция order_id → позиция)
	PositionID string           // id позиции (обязателен)
	Comment    string           // метка robotID:positionID:side (фолбэк атрибуции)
	RobotID    *string          // атрибуция робота (nullable)
	RunID      *string          // запуск робота (nullable)
	Symbol     string           // тикер@борд
	Side       string           // сторона сделки (только хранение; классификация — по order_id)
	Price      float64          // цена исполнения (R4.1: float)
	Size       decimal.Decimal  // объём сделки (§10: decimal, магнитуда)
	TransactAt time.Time        // момент сделки
	CreatedAt  time.Time        // момент вставки
}

// TradeStore — репозиторий трейд-ленты (finam_trades).
type TradeStore struct {
	db *sql.DB
}

// NewTradeStore создаёт TradeStore.
func NewTradeStore(db *sql.DB) *TradeStore {
	return &TradeStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста.
func (s *TradeStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

const tradeColumns = "trade_id, order_id, position_id, comment, robot_id, run_id, symbol, side, price, size, transact_at, created_at"

// tradeScan сканирует строку в FinamTrade (NUMERIC size → decimal.Decimal через sql.Scanner).
func tradeScan(scanner interface{ Scan(...interface{}) error }) (*FinamTrade, error) {
	var t FinamTrade
	err := scanner.Scan(
		&t.TradeID, &t.OrderID, &t.PositionID, &t.Comment, &t.RobotID, &t.RunID, &t.Symbol, &t.Side,
		&t.Price, &t.Size, &t.TransactAt, &t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Insert идемпотентно сохраняет трейд по биржевому trade_id (task-1.2; AC-EDGE.12 — дубликат сделки
// из разных источников/реплей не плодит вторую запись). insert=true если запись реально создана,
// false — если trade_id уже существовал (DO NOTHING).
func (s *TradeStore) Insert(ctx context.Context, t *FinamTrade) (inserted bool, err error) {
	res, err := s.getDB(ctx).ExecContext(ctx, `
		INSERT INTO finam_trades
			(trade_id, order_id, position_id, comment, robot_id, run_id, symbol, side, price, size, transact_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (trade_id) DO NOTHING`,
		t.TradeID, t.OrderID, t.PositionID, t.Comment, t.RobotID, t.RunID, t.Symbol, t.Side,
		t.Price, t.Size, t.TransactAt)
	if err != nil {
		return false, errors.Wrapf(err, "failed to insert trade %s", t.TradeID)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// FindByPositionID возвращает трейды позиции, упорядоченные по времени сделки.
// Используется для пересчёта агрегатов позиции (VWAP по стороне, phase-4) и восстановления.
func (s *TradeStore) FindByPositionID(ctx context.Context, positionID string) ([]*FinamTrade, error) {
	rows, err := s.getDB(ctx).QueryContext(ctx,
		`SELECT `+tradeColumns+` FROM finam_trades WHERE position_id = $1 ORDER BY transact_at ASC`,
		positionID)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get trades by position_id %s", positionID)
	}
	defer rows.Close()

	var out []*FinamTrade
	for rows.Next() {
		t, err := tradeScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan trade")
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// FindByOrderID возвращает трейды, атрибутированные на заявку (order_id). Нужно для восстановления
// исполнений (ReconcileFromTrades) и проверки, что трейд уже применён (дедуп по позиции/заявке).
func (s *TradeStore) FindByOrderID(ctx context.Context, orderID string) ([]*FinamTrade, error) {
	rows, err := s.getDB(ctx).QueryContext(ctx,
		`SELECT `+tradeColumns+` FROM finam_trades WHERE order_id = $1 ORDER BY transact_at ASC`,
		orderID)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get trades by order_id %s", orderID)
	}
	defer rows.Close()

	var out []*FinamTrade
	for rows.Next() {
		t, err := tradeScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan trade")
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
