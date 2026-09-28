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

const robotColumns = "id, name, strategy_type, symbol, exchange, status, config, metadata, last_run_at, last_error, created_at, updated_at"

// robotScan сканирует строку в Robot
func robotScan(scanner interface{ Scan(...interface{}) error }) (*Robot, error) {
	var r Robot
	var config, metadata []byte
	var lastRunAt *time.Time
	var lastError *string
	err := scanner.Scan(
		&r.ID, &r.Name, &r.StrategyType, &r.Symbol, &r.Exchange, &r.Status,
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
func (s *RobotStore) CreateOrGetByName(ctx context.Context, r *Robot) (*Robot, error) {
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `
		INSERT INTO robots (name, strategy_type, symbol, exchange, status, config, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (name) DO UPDATE SET
			strategy_type = EXCLUDED.strategy_type,
			symbol        = EXCLUDED.symbol,
			exchange      = EXCLUDED.exchange,
			status        = EXCLUDED.status,
			config        = EXCLUDED.config,
			metadata      = EXCLUDED.metadata,
			updated_at    = NOW()
		RETURNING `+robotColumns,
		r.Name, r.StrategyType, r.Symbol, r.Exchange, string(r.Status),
		configParam(r.Config), configParam(r.Metadata),
	)
	robot, err := robotScan(row)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to create or get robot by name %s", r.Name)
	}
	return robot, nil
}

// Create — создаёт робота; при дубликате name возвращает ошибку.
func (s *RobotStore) Create(ctx context.Context, r *Robot) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		INSERT INTO robots (id, name, strategy_type, symbol, exchange, status, config, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		r.ID, r.Name, r.StrategyType, r.Symbol, r.Exchange, string(r.Status),
		configParam(r.Config), configParam(r.Metadata),
	)
	if err != nil {
		return errors.Wrapf(err, "failed to create robot %s", r.Name)
	}
	return nil
}

// GetByID возвращает робота по id; nil если не найден.
func (s *RobotStore) GetByID(ctx context.Context, id string) (*Robot, error) {
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT `+robotColumns+` FROM robots WHERE id = $1`, id)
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
func (s *RobotStore) GetByName(ctx context.Context, name string) (*Robot, error) {
	db := s.getDB(ctx)

	row := db.QueryRowContext(ctx, `SELECT `+robotColumns+` FROM robots WHERE name = $1`, name)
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
func (s *RobotStore) Update(ctx context.Context, r *Robot) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		UPDATE robots SET
			strategy_type = $1, symbol = $2, exchange = $3, status = $4,
			config = $5, metadata = $6, updated_at = NOW()
		WHERE id = $7`,
		r.StrategyType, r.Symbol, r.Exchange, string(r.Status),
		configParam(r.Config), configParam(r.Metadata), r.ID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update robot %s", r.ID)
	}
	return nil
}

// UpdateStatus переводит робота в новый статус с опциональным сообщением об ошибке (R1.3).
func (s *RobotStore) UpdateStatus(ctx context.Context, id string, status RobotStatus, lastError *string) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		UPDATE robots SET status = $1, last_error = $2, updated_at = NOW()
		WHERE id = $3`,
		string(status), lastError, id,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update robot %s status to %s", id, status)
	}
	return nil
}

// UpdateLastError обновляет ТОЛЬКО текст последней ошибки робота, НЕ трогая status (t-37, R6, AC-HAPPY.6/AC-ERR.2).
// Точка использования — супервизор при аварийном терме с остатком бюджета: оператор видит причину краха,
// пока робот ретраит с желаемым running (status остаётся running, что и отличает от MarkError).
func (s *RobotStore) UpdateLastError(ctx context.Context, id, message string) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		UPDATE robots SET last_error = $1, updated_at = NOW()
		WHERE id = $2`,
		message, id,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update robot %s last_error", id)
	}
	return nil
}

// UpdateConfig сохраняет актуальную стратегическую конфигурацию робота (R1.7/1.8).
func (s *RobotStore) UpdateConfig(ctx context.Context, id string, config json.RawMessage) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `
		UPDATE robots SET config = $1, updated_at = NOW()
		WHERE id = $2`,
		configParam(config), id,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update robot %s config", id)
	}
	return nil
}

// List возвращает всех роботов.
func (s *RobotStore) List(ctx context.Context) ([]*Robot, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx, `SELECT `+robotColumns+` FROM robots ORDER BY name`)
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
func (s *RobotStore) ListByIDs(ctx context.Context, ids []string) ([]*Robot, error) {
	if len(ids) == 0 {
		return []*Robot{}, nil
	}
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT `+robotColumns+` FROM robots WHERE id = ANY($1) ORDER BY name`,
		pq.Array(ids),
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
func (s *RobotStore) Delete(ctx context.Context, id string) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx, `DELETE FROM robots WHERE id = $1`, id)
	if err != nil {
		return errors.Wrapf(err, "failed to delete robot %s", id)
	}
	return nil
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
