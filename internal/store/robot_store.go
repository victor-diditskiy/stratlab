package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// RobotStore — репозиторий роботов в реестре (R1)
type RobotStore struct {
	db *sql.DB
}

// NewRobotStore создаёт RobotStore
func NewRobotStore(db *sql.DB) *RobotStore {
	return &RobotStore{db: db}
}

// getDB возвращает БД или транзакцию из контекста
func (s *RobotStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

const robotColumns = "id, account_id, name, strategy_type, symbol, exchange, status, config, metadata, last_run_at, last_error, created_at, updated_at"

// robotScan сканирует строку в Robot
func robotScan(scanner interface{ Scan(...interface{}) error }) (*Robot, error) {
	var r Robot
	var config, metadata []byte
	var lastRunAt *time.Time
	var lastError *string
	err := scanner.Scan(
		&r.ID, &r.AccountID, &r.Name, &r.StrategyType, &r.Symbol, &r.Exchange, &r.Status,
		&config, &metadata, &lastRunAt, &lastError, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	r.Config = json.RawMessage(config)
	r.Metadata = json.RawMessage(metadata)
	r.LastRunAt = lastRunAt
	r.LastError = lastError
	return &r, nil
}

// CreateOrGetByName — саморегистрация робота (R1.4, AC-HAPPY.1/2, AC-ERR.2).
// Вставляет запись по уникальному name; при существующем name обновляет поля и
// статус до running, не создавая дубликат. Возвращает итоговую запись.
func (s *RobotStore) CreateOrGetByName(ctx context.Context, accountID string, r *Robot) (*Robot, error) {
	if err := validateEntityAccount(accountID, r.AccountID); err != nil {
		return nil, err
	}
	r.AccountID = accountID
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `
		INSERT INTO robots (account_id, name, strategy_type, symbol, exchange, status, config, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (account_id, name) DO UPDATE SET
			strategy_type = EXCLUDED.strategy_type,
			symbol        = EXCLUDED.symbol,
			exchange      = EXCLUDED.exchange,
			status        = CASE
				WHEN robots.status IN ('stopped', 'error', 'pending_stop') THEN robots.status
				ELSE EXCLUDED.status
			END,
			config        = EXCLUDED.config,
			metadata      = EXCLUDED.metadata,
			updated_at    = NOW()
		RETURNING `+robotColumns,
		accountID, r.Name, r.StrategyType, r.Symbol, r.Exchange, string(r.Status),
		configParam(r.Config), configParam(r.Metadata),
	)
	robot, err := robotScan(row)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to create or get robot by name %s", r.Name)
	}
	return robot, nil
}

// Create — создаёт робота; при дубликате name возвращает ошибку.
func (s *RobotStore) Create(ctx context.Context, accountID string, r *Robot) error {
	if err := validateEntityAccount(accountID, r.AccountID); err != nil {
		return err
	}
	r.AccountID = accountID
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		INSERT INTO robots (id, account_id, name, strategy_type, symbol, exchange, status, config, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		r.ID, accountID, r.Name, r.StrategyType, r.Symbol, r.Exchange, string(r.Status),
		configParam(r.Config), configParam(r.Metadata),
	)
	if err != nil {
		return errors.Wrapf(err, "failed to create robot %s", r.Name)
	}
	return nil
}

// GetByID возвращает робота по id; nil если не найден.
func (s *RobotStore) GetByID(ctx context.Context, accountID, id string) (*Robot, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT `+robotColumns+` FROM robots WHERE account_id = $1 AND id = $2`, accountID, id)
	robot, err := robotScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get robot by id %s", id)
	}
	return robot, nil
}

// GetByName возвращает робота по name; nil если не найден.
func (s *RobotStore) GetByName(ctx context.Context, accountID, name string) (*Robot, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT `+robotColumns+` FROM robots WHERE account_id = $1 AND name = $2`, accountID, name)
	robot, err := robotScan(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, errors.Wrapf(err, "failed to get robot by name %s", name)
	}
	return robot, nil
}

// Update обновляет изменяемые поля робота (кроме id/name/created_at).
func (s *RobotStore) Update(ctx context.Context, accountID string, r *Robot) error {
	if err := validateEntityAccount(accountID, r.AccountID); err != nil {
		return err
	}
	db := s.getDB(ctx)

	result, err := db.ExecContext(ctx, `
		UPDATE robots SET
			strategy_type = $1, symbol = $2, exchange = $3, status = $4,
			config = $5, metadata = $6, updated_at = NOW()
		WHERE account_id = $7 AND id = $8`,
		r.StrategyType, r.Symbol, r.Exchange, string(r.Status),
		configParam(r.Config), configParam(r.Metadata), accountID, r.ID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update robot %s", r.ID)
	}
	return requireAffectedScope(result, "robot")
}

// UpdateStatus переводит робота в новый статус с опциональным сообщением об ошибке (R1.3).
func (s *RobotStore) UpdateStatus(ctx context.Context, accountID, id string, status RobotStatus, lastError *string) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	db := s.getDB(ctx)

	result, err := db.ExecContext(ctx, `
		UPDATE robots SET status = $1, last_error = $2, updated_at = NOW()
		WHERE account_id = $3 AND id = $4`,
		string(status), lastError, accountID, id,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update robot %s status to %s", id, status)
	}
	return requireAffectedScope(result, "robot")
}

// UpdateLastError обновляет ТОЛЬКО текст последней ошибки робота, НЕ трогая status (t-37, R6, AC-HAPPY.6/AC-ERR.2).
// Точка использования — супервизор при аварийном терме с остатком бюджета: оператор видит причину краха,
// пока робот ретраит с желаемым running (status остаётся running, что и отличает от MarkError).
func (s *RobotStore) UpdateLastError(ctx context.Context, accountID, id, message string) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	db := s.getDB(ctx)

	result, err := db.ExecContext(ctx, `
		UPDATE robots SET last_error = $1, updated_at = NOW()
		WHERE account_id = $2 AND id = $3`,
		message, accountID, id,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update robot %s last_error", id)
	}
	return requireAffectedScope(result, "robot")
}

// UpdateConfig сохраняет актуальную стратегическую конфигурацию робота (R1.7/1.8).
func (s *RobotStore) UpdateConfig(ctx context.Context, accountID, id string, config json.RawMessage) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	db := s.getDB(ctx)

	result, err := db.ExecContext(ctx, `
		UPDATE robots SET config = $1, updated_at = NOW()
		WHERE account_id = $2 AND id = $3`,
		configParam(config), accountID, id,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update robot %s config", id)
	}
	return requireAffectedScope(result, "robot")
}

// List возвращает всех роботов.
func (s *RobotStore) List(ctx context.Context, accountID string) ([]*Robot, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx, `SELECT `+robotColumns+` FROM robots WHERE account_id = $1 ORDER BY name`, accountID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to list robots")
	}
	defer rows.Close()

	var robots []*Robot
	for rows.Next() {
		robot, err := robotScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan robot")
		}
		robots = append(robots, robot)
	}
	return robots, rows.Err()
}

// ListByIDs возвращает роботов с указанными id (для метрик по множеству).
func (s *RobotStore) ListByIDs(ctx context.Context, accountID string, ids []string) ([]*Robot, error) {
	if err := validateAccountID(accountID); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []*Robot{}, nil
	}
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT `+robotColumns+` FROM robots WHERE account_id = $1 AND id = ANY($2) ORDER BY name`,
		accountID, pq.Array(ids),
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to list robots by ids")
	}
	defer rows.Close()

	var robots []*Robot
	for rows.Next() {
		robot, err := robotScan(rows)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan robot")
		}
		robots = append(robots, robot)
	}
	return robots, rows.Err()
}

// Delete удаляет робота со связанными данными (каскадно).
func (s *RobotStore) Delete(ctx context.Context, accountID, id string) error {
	if err := validateAccountID(accountID); err != nil {
		return err
	}
	db := s.getDB(ctx)
	result, err := db.ExecContext(ctx, `DELETE FROM robots WHERE account_id = $1 AND id = $2`, accountID, id)
	if err != nil {
		return errors.Wrapf(err, "failed to delete robot %s", id)
	}
	return requireAffectedScope(result, "robot")
}

func (s *RobotStore) CountByAccount(ctx context.Context, accountID string) (int64, error) {
	if err := validateAccountID(accountID); err != nil {
		return 0, err
	}
	var count int64
	if err := s.getDB(ctx).QueryRowContext(ctx, `SELECT count(*) FROM robots WHERE account_id = $1`, accountID).Scan(&count); err != nil {
		return 0, errors.Wrap(err, "failed to count robots by account")
	}
	return count, nil
}

type RobotSnapshot struct {
	Robots []*Robot
	Count  int
}

func (s *RobotStore) SnapshotByAccount(ctx context.Context, accountID string) (RobotSnapshot, error) {
	robots, err := s.List(ctx, accountID)
	if err != nil {
		return RobotSnapshot{}, err
	}
	return RobotSnapshot{Robots: robots, Count: len(robots)}, nil
}

// jsonbParam приводит JSONB к параметру SQL (NULL для пустого).
func jsonbParam(raw json.RawMessage) interface{} {
	if len(raw) == 0 || strings.TrimSpace(string(raw)) == "" {
		return nil
	}
	return string(raw)
}

// configParam — алиас jsonbParam для конфигурации робота.
func configParam(raw json.RawMessage) interface{} { return jsonbParam(raw) }
