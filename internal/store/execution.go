package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/pkg/errors"
)

type TradingSystemExecution struct {
	ID             string    `json:"id"`
	TSName         string    `json:"ts_name"`
	IdempotencyKey string    `json:"idempotency_key"`
	FromDate       time.Time `json:"from_date"`
	ToDate         time.Time `json:"to_date"`
	TotalDeals     int       `json:"total_deals"`
	ProfitRel      float64   `json:"profit_rel"`
	CreatedAt      time.Time `json:"created_at"`
}

func (s *Store) CreateExecution(ctx context.Context, exec *TradingSystemExecution) (*TradingSystemExecution, error) {
	query := `
		INSERT INTO trading_system_executions (ts_name, idempotency_key, from_date, to_date, total_deals, profit_rel)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err := s.db.QueryRowContext(ctx, query,
		exec.TSName,
		exec.IdempotencyKey,
		exec.FromDate,
		exec.ToDate,
		exec.TotalDeals,
		exec.ProfitRel,
	).Scan(&exec.ID, &exec.CreatedAt)

	if err != nil {
		return nil, errors.Wrap(err, "failed to create execution")
	}

	return exec, nil
}

func (s *Store) GetExecutionByIdempotencyKey(ctx context.Context, key string) (*TradingSystemExecution, error) {
	query := `
		SELECT id, ts_name, idempotency_key, from_date, to_date, total_deals, profit_rel, created_at
		FROM trading_system_executions
		WHERE idempotency_key = $1
	`

	exec := &TradingSystemExecution{}
	err := s.db.QueryRowContext(ctx, query, key).Scan(
		&exec.ID,
		&exec.TSName,
		&exec.IdempotencyKey,
		&exec.FromDate,
		&exec.ToDate,
		&exec.TotalDeals,
		&exec.ProfitRel,
		&exec.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get execution by idempotency key %s", key)
	}

	return exec, nil
}

func (s *Store) GetExecutionByID(ctx context.Context, id string) (*TradingSystemExecution, error) {
	query := `
		SELECT id, ts_name, idempotency_key, from_date, to_date, total_deals, profit_rel, created_at
		FROM trading_system_executions
		WHERE id = $1
	`

	exec := &TradingSystemExecution{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&exec.ID,
		&exec.TSName,
		&exec.IdempotencyKey,
		&exec.FromDate,
		&exec.ToDate,
		&exec.TotalDeals,
		&exec.ProfitRel,
		&exec.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get execution by id %s", id)
	}

	return exec, nil
}

func (s *Store) UpdateExecution(ctx context.Context, exec *TradingSystemExecution) error {
	query := `
		UPDATE trading_system_executions
		SET total_deals = $1, profit_rel = $2
		WHERE id = $3
	`

	_, err := s.db.ExecContext(ctx, query,
		exec.TotalDeals,
		exec.ProfitRel,
		exec.ID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update execution %s", exec.ID)
	}

	return nil
}