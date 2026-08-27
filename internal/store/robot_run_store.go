package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/pkg/errors"
)

// RobotRunStore — репозиторий запусков робота (R2)
type RobotRunStore struct {
	db *sql.DB
}

// NewRobotRunStore создаёт RobotRunStore
func NewRobotRunStore(db *sql.DB) *RobotRunStore {
	return &RobotRunStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста
func (s *RobotRunStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

const robotRunColumns = "id, robot_id, status, started_at, finished_at, exit_reason, initial_balance, final_balance, pnl, error_message, metadata, created_at"

// robotRunScan сканирует строку в RobotRun
func robotRunScan(scanner interface{ Scan(...interface{}) error }) (*RobotRun, error) {
	var r RobotRun
	var metadata []byte
	err := scanner.Scan(
		&r.ID, &r.RobotID, &r.Status, &r.StartedAt, &r.FinishedAt, &r.ExitReason,
		&r.InitialBalance, &r.FinalBalance, &r.Pnl, &r.ErrorMessage, &metadata, &r.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	r.Metadata = metadata
	return &r, nil
}

// CreateRun создаёт запуск робота в статусе started (AC-HAPPY.4).
func (s *RobotRunStore) CreateRun(ctx context.Context, r *RobotRun) error {
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `
		INSERT INTO robot_runs (robot_id, status, started_at, metadata)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		r.RobotID, string(r.Status), r.StartedAt, jsonbParam(r.Metadata),
	)
	if err := row.Scan(&r.ID); err != nil {
		return errors.Wrapf(err, "failed to create robot run for robot %s", r.RobotID)
	}
	return nil
}

// GetRunByID возвращает запуск по id; nil если не найден.
func (s *RobotRunStore) GetRunByID(ctx context.Context, id string) (*RobotRun, error) {
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT `+robotRunColumns+` FROM robot_runs WHERE id = $1`, id)
	run, err := robotRunScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get robot run by id %s", id)
	}
	return run, nil
}

// MarkRunRunning переводит запуск в статус running.
func (s *RobotRunStore) MarkRunRunning(ctx context.Context, id string) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx,
		`UPDATE robot_runs SET status = $1 WHERE id = $2`,
		string(RobotRunRunning), id,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to mark robot run %s running", id)
	}
	return nil
}

// FinishRun завершает запуск: финальный статус, причину/ошибку, время завершения (R2.3, AC-HAPPY.5/6).
func (s *RobotRunStore) FinishRun(ctx context.Context, id string, status RobotRunStatus, exitReason, errorMessage *string, finishedAt time.Time) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		UPDATE robot_runs
		SET status = $1, exit_reason = $2, error_message = $3, finished_at = $4
		WHERE id = $5`,
		string(status), exitReason, errorMessage, finishedAt, id,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to finish robot run %s", id)
	}
	return nil
}

// CloseStuckRuns закрывает «зависшие» running-запуски робота при новом старте (R2, AC-EDGE.4).
// CountByStatus возвращает количество запусков с указанным статусом.
// Если robotID не пуст — только для этого робота; иначе она глобально.
func (s *RobotRunStore) CountByStatus(ctx context.Context, robotID string, status RobotRunStatus) (int64, error) {
	db := s.getDB(ctx)

	var n int64
	var err error
	if robotID != "" {
		err = db.QueryRowContext(ctx,
			`SELECT count(*) FROM robot_runs WHERE robot_id = $1 AND status = $2`,
			robotID, string(status),
		).Scan(&n)
	} else {
		err = db.QueryRowContext(ctx,
			`SELECT count(*) FROM robot_runs WHERE status = $1`,
			string(status),
		).Scan(&n)
	}
	if err != nil {
		return 0, errors.Wrapf(err, "failed to count robot runs by status %s", status)
	}
	return n, nil
}

// Возвращает число закрытых запусков.
func (s *RobotRunStore) CloseStuckRuns(ctx context.Context, robotID string, finishedAt time.Time) (int64, error) {
	db := s.getDB(ctx)

	res, err := db.ExecContext(ctx, `
		UPDATE robot_runs
		SET status = $1, finished_at = $2, exit_reason = $3
		WHERE robot_id = $4 AND status = $5`,
		string(RobotRunCrashed), finishedAt, "interrupted before new run", robotID, string(RobotRunRunning),
	)
	if err != nil {
		return 0, errors.Wrapf(err, "failed to close stuck runs for robot %s", robotID)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// SetRunBalance записывает доступные значения баланса/PnL запуска (на реальном пути NULL).
func (s *RobotRunStore) SetRunBalance(ctx context.Context, id string, initialBalance, finalBalance, pnl interface{}) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		UPDATE robot_runs SET initial_balance = $1, final_balance = $2, pnl = $3 WHERE id = $4`,
		initialBalance, finalBalance, pnl, id,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to set balance for robot run %s", id)
	}
	return nil
}
