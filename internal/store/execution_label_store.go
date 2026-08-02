package store

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/lib/pq"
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
// Внимание: этот метод не потокобезопасен сам по себе - используйте GetOrCreateLabelsBatch для пакетных операций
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
// Использует SELECT FOR UPDATE для предотвращения дедлоков при параллельных транзакциях
func (s *ExecutionLabelStore) GetOrCreateLabelsBatch(ctx context.Context, names []string) ([]*ExecutionLabel, error) {
	if len(names) == 0 {
		return []*ExecutionLabel{}, nil
	}

	// Убираем дубликаты, сохраняя порядок первого вхождения
	seen := make(map[string]bool)
	uniqueNames := make([]string, 0, len(names))
	for _, name := range names {
		if !seen[name] {
			seen[name] = true
			uniqueNames = append(uniqueNames, name)
		}
	}

	if len(uniqueNames) == 0 {
		return []*ExecutionLabel{}, nil
	}

	db := s.getDB(ctx)

	// Сортируем имена для детерминированного порядка блокировки (предотвращение дедлоков)
	sort.Strings(uniqueNames)

	// Шаг 1: SELECT FOR UPDATE для захвата блокировок в детерминированном порядке
	// ORDER BY name гарантирует одинаковый порядок захвата блокировок во всех транзакциях
	selectQuery := `
		SELECT id, name, created_at FROM execution_labels
		WHERE name = ANY($1)
		ORDER BY name
		FOR UPDATE`

	rows, err := db.QueryContext(ctx, selectQuery, pq.Array(uniqueNames))
	if err != nil {
		return nil, errors.Wrapf(err, "failed to select labels for update")
	}
	defer rows.Close()

	// Считываем существующие метки
	labelMap := make(map[string]*ExecutionLabel, len(uniqueNames))
	for rows.Next() {
		var label ExecutionLabel
		if err := rows.Scan(&label.ID, &label.Name, &label.CreatedAt); err != nil {
			return nil, errors.Wrap(err, "failed to scan label")
		}
		labelMap[label.Name] = &label
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating labels")
	}

	// Шаг 2: Определяем какие метки нужно создать
	var newNames []string
	for _, name := range uniqueNames {
		if _, ok := labelMap[name]; !ok {
			newNames = append(newNames, name)
		}
	}

	// Шаг 3: Вставляем новые метки (если есть)
	if len(newNames) > 0 {
		// Используем VALUES для пакетной вставки
		valueStrings := make([]string, 0, len(newNames))
		valueArgs := make([]interface{}, 0, len(newNames))
		for i, name := range newNames {
			valueStrings = append(valueStrings, fmt.Sprintf("($%d)", i+1))
			valueArgs = append(valueArgs, name)
		}

		insertQuery := fmt.Sprintf(`
			INSERT INTO execution_labels (name)
			VALUES %s
			RETURNING id, name, created_at`, strings.Join(valueStrings, ", "))

		rows, err := db.QueryContext(ctx, insertQuery, valueArgs...)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to insert new labels")
		}
		defer rows.Close()

		for rows.Next() {
			var label ExecutionLabel
			if err := rows.Scan(&label.ID, &label.Name, &label.CreatedAt); err != nil {
				return nil, errors.Wrap(err, "failed to scan new label")
			}
			labelMap[label.Name] = &label
		}

		if err := rows.Err(); err != nil {
			return nil, errors.Wrap(err, "error iterating new labels")
		}
	}

	// Формируем результат в том же порядке, что и входной массив
	result := make([]*ExecutionLabel, len(names))
	for i, name := range names {
		result[i] = labelMap[name]
	}

	return result, nil
}

// GetOrCreateLabelValue возвращает существующее значение метки или создает новое
// Внимание: этот метод не потокобезопасен сам по себе - используйте GetOrCreateLabelValuesBatch для пакетных операций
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
// Использует SELECT FOR UPDATE для предотвращения дедлоков при параллельных транзакциях
func (s *ExecutionLabelStore) GetOrCreateLabelValuesBatch(ctx context.Context, inputs []LabelValueInput) ([]*ExecutionLabelValue, error) {
	if len(inputs) == 0 {
		return []*ExecutionLabelValue{}, nil
	}

	// Убираем дубликаты, сохраняя порядок первого вхождения
	seen := make(map[string]bool)
	uniqueInputs := make([]LabelValueInput, 0, len(inputs))
	for _, input := range inputs {
		key := input.LabelID + "::" + input.Value
		if !seen[key] {
			seen[key] = true
			uniqueInputs = append(uniqueInputs, input)
		}
	}

	if len(uniqueInputs) == 0 {
		return []*ExecutionLabelValue{}, nil
	}

	db := s.getDB(ctx)

	// Сортируем для детерминированного порядка блокировки (предотвращение дедлоков)
	// Сортируем по label_id затем по value
	sort.Slice(uniqueInputs, func(i, j int) bool {
		if uniqueInputs[i].LabelID != uniqueInputs[j].LabelID {
			return uniqueInputs[i].LabelID < uniqueInputs[j].LabelID
		}
		return uniqueInputs[i].Value < uniqueInputs[j].Value
	})

	// Шаг 1: SELECT FOR UPDATE для захвата блокировок в детерминированном порядке
	// ORDER BY label_id, value гарантирует одинаковый порядок захвата блокировок
	// Используем CTE с UNNEST для формирования списка пар, затем JOIN
	selectQuery := `
		WITH pairs AS (
			SELECT unnest($1::uuid[]) AS label_id, unnest($2::text[]) AS value
		)
		SELECT e.id, e.label_id, e.value, e.created_at
		FROM execution_label_values e
		JOIN pairs ON e.label_id = pairs.label_id AND e.value = pairs.value
		ORDER BY e.label_id, e.value
		FOR UPDATE`

	labelIDs := make([]string, len(uniqueInputs))
	values := make([]string, len(uniqueInputs))
	for i, input := range uniqueInputs {
		labelIDs[i] = input.LabelID
		values[i] = input.Value
	}

	rows, err := db.QueryContext(ctx, selectQuery, pq.Array(labelIDs), pq.Array(values))
	if err != nil {
		return nil, errors.Wrapf(err, "failed to select label values for update")
	}
	defer rows.Close()

	// Считываем существующие значения
	valueMap := make(map[string]*ExecutionLabelValue, len(uniqueInputs))
	for rows.Next() {
		var lv ExecutionLabelValue
		if err := rows.Scan(&lv.ID, &lv.LabelID, &lv.Value, &lv.CreatedAt); err != nil {
			return nil, errors.Wrap(err, "failed to scan label value")
		}
		valueMap[lv.LabelID+"::"+lv.Value] = &lv
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating label values")
	}

	// Шаг 2: Определяем какие значения нужно создать
	var newInputs []LabelValueInput
	for _, input := range uniqueInputs {
		key := input.LabelID + "::" + input.Value
		if _, ok := valueMap[key]; !ok {
			newInputs = append(newInputs, input)
		}
	}

	// Шаг 3: Вставляем новые значения (если есть)
	if len(newInputs) > 0 {
		valueStrings := make([]string, 0, len(newInputs))
		valueArgs := make([]interface{}, 0, len(newInputs)*2)
		for i, input := range newInputs {
			valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d)", i*2+1, i*2+2))
			valueArgs = append(valueArgs, input.LabelID, input.Value)
		}

		insertQuery := fmt.Sprintf(`
			INSERT INTO execution_label_values (label_id, value)
			VALUES %s
			RETURNING id, label_id, value, created_at`, strings.Join(valueStrings, ", "))

		rows, err := db.QueryContext(ctx, insertQuery, valueArgs...)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to insert new label values")
		}
		defer rows.Close()

		for rows.Next() {
			var lv ExecutionLabelValue
			if err := rows.Scan(&lv.ID, &lv.LabelID, &lv.Value, &lv.CreatedAt); err != nil {
				return nil, errors.Wrap(err, "failed to scan new label value")
			}
			valueMap[lv.LabelID+"::"+lv.Value] = &lv
		}

		if err := rows.Err(); err != nil {
			return nil, errors.Wrap(err, "error iterating new label values")
		}
	}

	// Формируем результат в том же порядке, что и входной массив
	result := make([]*ExecutionLabelValue, len(inputs))
	for i, input := range inputs {
		result[i] = valueMap[input.LabelID+"::"+input.Value]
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
