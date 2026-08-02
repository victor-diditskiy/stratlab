package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/pkg/errors"
)

// FeatureImportanceStore реализует интерфейс FeatureImportanceStoreInterface
type FeatureImportanceStore struct {
	db *sql.DB
}

// NewFeatureImportanceStore создаёт новый FeatureImportanceStore
func NewFeatureImportanceStore(db *sql.DB) *FeatureImportanceStore {
	return &FeatureImportanceStore{db: db}
}

// getDB returns db or transaction from context
func (s *FeatureImportanceStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// SaveFeatureImportance сохраняет или обновляет feature importance
func (s *FeatureImportanceStore) SaveFeatureImportance(ctx context.Context, fi *FeatureImportance) error {
	// Сериализуем data в JSON
	dataJSON, err := json.Marshal(fi.Data)
	if err != nil {
		return errors.Wrap(err, "failed to marshal feature importance data")
	}

	// Сериализуем parameters в JSON
	parametersJSON, err := json.Marshal(fi.Parameters)
	if err != nil {
		return errors.Wrap(err, "failed to marshal parameters")
	}

	db := s.getDB(ctx)

	query := `
		INSERT INTO feature_importance (ts_name, type, metric_name, parameters, distribution, data, execution_count, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err = db.ExecContext(ctx, query,
		fi.TSName,
		fi.Type,
		fi.MetricName,
		parametersJSON,
		fi.Distribution,
		dataJSON,
		fi.ExecutionCount,
		time.Now(),
	)
	if err != nil {
		return errors.Wrap(err, "failed to save feature importance")
	}

	return nil
}

// GetFeatureImportance возвращает feature importance по фильтрам
func (s *FeatureImportanceStore) GetFeatureImportance(ctx context.Context, filters FeatureImportanceFilters) (*FeatureImportance, error) {
	// Сериализуем parameters для запроса
	parametersJSON, err := json.Marshal(filters.Parameters)
	if err != nil {
		return nil, errors.Wrap(err, "failed to marshal parameters")
	}

	db := s.getDB(ctx)

	var result FeatureImportance
	var typeVal, metricNameVal string
	var parametersJSONOut []byte
	var dataJSON []byte

	// Формируем запрос с учётом фильтра по metricName
	query := `
		SELECT id, ts_name, type, metric_name, parameters, data, execution_count, created_at, updated_at
		FROM feature_importance
		WHERE ts_name = $1 and metric_name = $2 and parameters = $3 and distribution = $4
	`
	args := []interface{}{filters.TSName, filters.MetricName, parametersJSON, filters.Distribution}

	err = db.QueryRowContext(ctx, query, args...).Scan(
		&result.ID,
		&result.TSName,
		&typeVal,
		&metricNameVal,
		&parametersJSONOut,
		&dataJSON,
		&result.ExecutionCount,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get feature importance")
	}

	result.Type = typeVal
	result.MetricName = metricNameVal

	// Десериализуем parameters
	if err := json.Unmarshal(parametersJSONOut, &result.Parameters); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal parameters")
	}

	// Десериализуем data
	if err := json.Unmarshal(dataJSON, &result.Data); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal data")
	}

	return &result, nil
}
