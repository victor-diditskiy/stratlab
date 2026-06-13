package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/pkg/errors"
)

// ExecutionLabelStore — отдельная структура для работы с метками прогонов
type ExecutionLabelStore struct {
	db *sql.DB
}

// NewExecutionLabelStore создает новый ExecutionLabelStore
func NewExecutionLabelStore(db *sql.DB) *ExecutionLabelStore {
	return &ExecutionLabelStore{db: db}
}

// getDB returns db or transaction from context
func (s *ExecutionLabelStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// GetOrCreateLabel возвращает существующую метку или создает новую
func (s *ExecutionLabelStore) GetOrCreateLabel(ctx context.Context, name string) (*ExecutionLabel, error) {
	db := s.getDB(ctx)

	var label ExecutionLabel
	err := db.QueryRowContext(ctx,
		`INSERT INTO execution_labels (name) VALUES ($1)
		 ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
		 RETURNING id, name, created_at`,
		name,
	).Scan(&label.ID, &label.Name, &label.CreatedAt)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get or create label %s", name)
	}
	return &label, nil
}

// GetLabelByName возвращает метку по имени (без создания)
func (s *ExecutionLabelStore) GetLabelByName(ctx context.Context, name string) (*ExecutionLabel, error) {
	db := s.getDB(ctx)

	var label ExecutionLabel
	err := db.QueryRowContext(ctx,
		`SELECT id, name, created_at FROM execution_labels WHERE name = $1`,
		name,
	).Scan(&label.ID, &label.Name, &label.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get label by name %s", name)
	}
	return &label, nil
}

// GetOrCreateLabelsBatch пакетно возвращает существующие метки или создает новые
// Возвращает слайс в том же порядке, что и входной массив имен
func (s *ExecutionLabelStore) GetOrCreateLabelsBatch(ctx context.Context, names []string) ([]*ExecutionLabel, error) {
	if len(names) == 0 {
		return []*ExecutionLabel{}, nil
	}

	result := make([]*ExecutionLabel, len(names))
	for i, name := range names {
		label, err := s.GetOrCreateLabel(ctx, name)
		if err != nil {
			return nil, err
		}
		result[i] = label
	}
	return result, nil
}

// GetOrCreateLabelValue возвращает существующее значение метки или создает новое
func (s *ExecutionLabelStore) GetOrCreateLabelValue(ctx context.Context, labelID string, value string) (*ExecutionLabelValue, error) {
	db := s.getDB(ctx)

	var labelValue ExecutionLabelValue
	err := db.QueryRowContext(ctx,
		`INSERT INTO execution_label_values (label_id, value) VALUES ($1, $2)
		 ON CONFLICT (label_id, value) DO UPDATE SET label_id = EXCLUDED.label_id
		 RETURNING id, label_id, value, created_at`,
		labelID, value,
	).Scan(&labelValue.ID, &labelValue.LabelID, &labelValue.Value, &labelValue.CreatedAt)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get or create label value %s for label %s", value, labelID)
	}
	return &labelValue, nil
}

// GetLabelValuesByLabelID возвращает все значения для указанной метки
func (s *ExecutionLabelStore) GetLabelValuesByLabelID(ctx context.Context, labelID string) ([]ExecutionLabelValue, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT id, label_id, value, created_at FROM execution_label_values WHERE label_id = $1`,
		labelID,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get label values for label %s", labelID)
	}
	defer rows.Close()

	var values []ExecutionLabelValue
	for rows.Next() {
		var v ExecutionLabelValue
		if err := rows.Scan(&v.ID, &v.LabelID, &v.Value, &v.CreatedAt); err != nil {
			return nil, errors.Wrap(err, "failed to scan label value")
		}
		values = append(values, v)
	}
	return values, nil
}

// LabelValueInput — входные данные для создания значения метки
type LabelValueInput struct {
	LabelID string
	Value   string
}

// GetOrCreateLabelValuesBatch пакетно возвращает существующие значения меток или создает новые
// Возвращает слайс в том же порядке, что и входной слайс
func (s *ExecutionLabelStore) GetOrCreateLabelValuesBatch(ctx context.Context, inputs []LabelValueInput) ([]*ExecutionLabelValue, error) {
	if len(inputs) == 0 {
		return []*ExecutionLabelValue{}, nil
	}

	result := make([]*ExecutionLabelValue, len(inputs))
	for i, input := range inputs {
		labelValue, err := s.GetOrCreateLabelValue(ctx, input.LabelID, input.Value)
		if err != nil {
			return nil, err
		}
		result[i] = labelValue
	}
	return result, nil
}

// BindLabelValue создает связь между прогоном и значением метки
func (s *ExecutionLabelStore) BindLabelValue(ctx context.Context, executionID string, labelValueID string) error {
	db := s.getDB(ctx)

	_, err := db.ExecContext(ctx,
		`INSERT INTO execution_label_bindings (execution_id, label_value_id) VALUES ($1, $2)
		 ON CONFLICT (execution_id, label_value_id) DO NOTHING`,
		executionID, labelValueID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to bind label value %s to execution %s", labelValueID, executionID)
	}
	return nil
}

// BindLabelValuesBatch пакетно создает связи между прогоном и значениями меток
func (s *ExecutionLabelStore) BindLabelValuesBatch(ctx context.Context, executionID string, labelValueIDs []string) error {
	if len(labelValueIDs) == 0 {
		return nil
	}

	for _, labelValueID := range labelValueIDs {
		if err := s.BindLabelValue(ctx, executionID, labelValueID); err != nil {
			return err
		}
	}
	return nil
}

// GetExecutionsByLabel возвращает IDs прогонов с указанной меткой (любое значение) — UC-1
func (s *ExecutionLabelStore) GetExecutionsByLabel(ctx context.Context, labelName string) ([]string, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT DISTINCT b.execution_id
		 FROM execution_label_bindings b
		 JOIN execution_label_values v ON b.label_value_id = v.id
		 JOIN execution_labels l ON v.label_id = l.id
		 WHERE l.name = $1`,
		labelName,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get executions by label %s", labelName)
	}
	defer rows.Close()

	var executionIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Wrap(err, "failed to scan execution ID")
		}
		executionIDs = append(executionIDs, id)
	}
	return executionIDs, nil
}

// GetExecutionsByLabelWithValue возвращает IDs прогонов с меткой имеющей конкретное значение — UC-2
func (s *ExecutionLabelStore) GetExecutionsByLabelWithValue(ctx context.Context, labelName string, value string) ([]string, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT DISTINCT b.execution_id
		 FROM execution_label_bindings b
		 JOIN execution_label_values v ON b.label_value_id = v.id
		 JOIN execution_labels l ON v.label_id = l.id
		 WHERE l.name = $1 AND v.value = $2`,
		labelName, value,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get executions by label %s with value %s", labelName, value)
	}
	defer rows.Close()

	var executionIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Wrap(err, "failed to scan execution ID")
		}
		executionIDs = append(executionIDs, id)
	}
	return executionIDs, nil
}

// GetExecutionsByLabels возвращает IDs прогонов с указанными метками и значениями — UC-3
// labels: map[labelName]value
func (s *ExecutionLabelStore) GetExecutionsByLabels(ctx context.Context, labels map[string]string) ([]string, error) {
	if len(labels) == 0 {
		return nil, nil
	}

	// Динамически строим запрос - каждая пара метка-значение в скобках
	// Используем GROUP BY чтобы найти execution с несколькими метками
	var conditions []string
	var args []interface{}
	argIndex := 1

	for labelName, value := range labels {
		conditions = append(conditions, fmt.Sprintf("(l.name = $%d AND v.value = $%d)", argIndex, argIndex+1))
		args = append(args, labelName, value)
		argIndex += 2
	}

	query := fmt.Sprintf(`SELECT b.execution_id
		FROM execution_label_bindings b
		JOIN execution_label_values v ON b.label_value_id = v.id
		JOIN execution_labels l ON v.label_id = l.id
		WHERE %s
		GROUP BY b.execution_id
		HAVING COUNT(*) = %d`, strings.Join(conditions, " OR "), len(labels))

	db := s.getDB(ctx)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get executions by labels")
	}
	defer rows.Close()

	var executionIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Wrap(err, "failed to scan execution ID")
		}
		executionIDs = append(executionIDs, id)
	}
	return executionIDs, nil
}

// Placeholder function - to be implemented when needed
func (s *ExecutionLabelStore) GetExecutionsByLabelValue(ctx context.Context, labelValueID string) ([]string, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT execution_id FROM execution_label_bindings WHERE label_value_id = $1`,
		labelValueID,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get executions by label value %s", labelValueID)
	}
	defer rows.Close()

	var executionIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Wrap(err, "failed to scan execution ID")
		}
		executionIDs = append(executionIDs, id)
	}
	return executionIDs, nil
}

// GetAll returns all execution labels
func (s *ExecutionLabelStore) GetAll(ctx context.Context) ([]ExecutionLabel, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT id, name, created_at FROM execution_labels ORDER BY name`,
	)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get all labels")
	}
	defer rows.Close()

	var labels []ExecutionLabel
	for rows.Next() {
		var label ExecutionLabel
		if err := rows.Scan(&label.ID, &label.Name, &label.CreatedAt); err != nil {
			return nil, errors.Wrap(err, "failed to scan label")
		}
		labels = append(labels, label)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating labels")
	}

	return labels, nil
}

// LabelWithValue представляет метку с её значением
type LabelWithValue struct {
	LabelName string
	Value     string
}

// GetLabelsByExecutionID возвращает все метки и их значения для указанного execution
func (s *ExecutionLabelStore) GetLabelsByExecutionID(ctx context.Context, executionID string) ([]LabelWithValue, error) {
	db := s.getDB(ctx)

	rows, err := db.QueryContext(ctx,
		`SELECT l.name, v.value
		 FROM execution_label_bindings b
		 JOIN execution_label_values v ON b.label_value_id = v.id
		 JOIN execution_labels l ON v.label_id = l.id
		 WHERE b.execution_id = $1`,
		executionID,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get labels for execution %s", executionID)
	}
	defer rows.Close()

	var labels []LabelWithValue
	for rows.Next() {
		var l LabelWithValue
		if err := rows.Scan(&l.LabelName, &l.Value); err != nil {
			return nil, errors.Wrap(err, "failed to scan label with value")
		}
		labels = append(labels, l)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating labels")
	}

	return labels, nil
}

func init() {
	_ = time.Time{}
}
