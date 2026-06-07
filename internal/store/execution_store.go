package store

import (
	"context"
	"database/sql"

	"github.com/pkg/errors"
)

// ExecutionStore provides methods for working with trading system executions
type ExecutionStore struct {
	db *sql.DB
}

// NewExecutionStore creates a new ExecutionStore
func NewExecutionStore(db *sql.DB) *ExecutionStore {
	return &ExecutionStore{db: db}
}

// CreateExecution creates a new trading system execution
func (s *ExecutionStore) CreateExecution(ctx context.Context, exec *TradingSystemExecution) (*TradingSystemExecution, error) {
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

// GetExecutionByIdempotencyKey returns an execution by its idempotency key
func (s *ExecutionStore) GetExecutionByIdempotencyKey(ctx context.Context, key string) (*TradingSystemExecution, error) {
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

// GetExecutionByID returns an execution by its ID
func (s *ExecutionStore) GetExecutionByID(ctx context.Context, id string) (*TradingSystemExecution, error) {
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

// UpdateExecution updates an existing execution
func (s *ExecutionStore) UpdateExecution(ctx context.Context, exec *TradingSystemExecution) error {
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