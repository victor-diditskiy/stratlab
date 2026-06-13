package store

import (
	"context"
	"database/sql"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// ExecutionStore provides methods for working with trading system executions
type ExecutionStore struct {
	db         *sql.DB
	labelStore *ExecutionLabelStore
}

// NewExecutionStore creates a new ExecutionStore
func NewExecutionStore(db *sql.DB) *ExecutionStore {
	return &ExecutionStore{
		db:         db,
		labelStore: NewExecutionLabelStore(db),
	}
}

// BeginTx starts a new transaction
func (s *ExecutionStore) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return s.db.Begin()
}

// dbQuerier интерфейс для работы с БД (支持 *sql.DB и *sql.Tx)
type dbQuerier interface {
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
	QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)
}

// getDB returns db or transaction from context
func (s *ExecutionStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// CreateExecution creates a new trading system execution
func (s *ExecutionStore) CreateExecution(ctx context.Context, exec *TradingSystemExecution) (*TradingSystemExecution, error) {
	db := s.getDB(ctx)

	query := `
		INSERT INTO trading_system_executions (ts_name, idempotency_key, from_date, to_date, total_deals, profit_rel)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at
	`

	err := db.QueryRowContext(ctx, query,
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

	// Связываем метки с прогоном
	if err := s.bindLabelsToExecution(ctx, exec); err != nil {
		return nil, errors.Wrap(err, "failed to bind labels to execution")
	}

	return exec, nil
}

// bindLabelsToExecution связывает метки с прогоном на основе idempotencyKey
// Алгоритм:
// 1. Парсить idempotency_key (формат: key1=value1;key2=value2;...)
// 2. Собрать список имён меток
// 3. Пакетно получить/создать метки (GetOrCreateLabelsBatch)
// 4. Собрать map[labelID]value
// 5. Пакетно получить/создать значения меток (GetOrCreateLabelValuesBatch)
// 6. Собрать список labelValueIDs
// 7. Пакетно создать связи (BindLabelValuesBatch)
func (s *ExecutionStore) bindLabelsToExecution(ctx context.Context, exec *TradingSystemExecution) error {
	if exec.IdempotencyKey == "" {
		return nil
	}

	// 1. Парсим idempotencyKey
	labelMap := ParseIdempotencyKey(exec.IdempotencyKey)
	if len(labelMap) == 0 {
		return nil
	}

	// 2. Собираем список имён меток (сохраняем порядок)
	labelNames := make([]string, 0, len(labelMap))
	for name := range labelMap {
		labelNames = append(labelNames, name)
	}

	// 3. Пакетно получаем/создаем метки
	labels, err := s.labelStore.GetOrCreateLabelsBatch(ctx, labelNames)
	if err != nil {
		return errors.Wrap(err, "failed to get or create labels batch")
	}

	// 4. Собираем слайс inputs для значений меток (в том же порядке)
	inputs := make([]LabelValueInput, len(labelNames))
	for i, name := range labelNames {
		inputs[i] = LabelValueInput{
			LabelID: labels[i].ID,
			Value:   labelMap[name],
		}
	}

	// 5. Пакетно получаем/создаем значения меток
	labelValueObjects, err := s.labelStore.GetOrCreateLabelValuesBatch(ctx, inputs)
	if err != nil {
		return errors.Wrap(err, "failed to get or create label values batch")
	}

	// 6. Собираем список labelValueIDs
	labelValueIDs := make([]string, len(labelValueObjects))
	for i, lv := range labelValueObjects {
		labelValueIDs[i] = lv.ID
	}

	// 7. Пакетно создаем связи
	if err := s.labelStore.BindLabelValuesBatch(ctx, exec.ID, labelValueIDs); err != nil {
		return errors.Wrap(err, "failed to bind label values batch")
	}

	return nil
}

// GetExecutionByIdempotencyKey returns an execution by its idempotency key
func (s *ExecutionStore) GetExecutionByIdempotencyKey(ctx context.Context, key string) (*TradingSystemExecution, error) {
	db := s.getDB(ctx)

	query := `
		SELECT id, ts_name, idempotency_key, from_date, to_date, total_deals, profit_rel, created_at
		FROM trading_system_executions
		WHERE idempotency_key = $1
	`

	exec := &TradingSystemExecution{}
	err := db.QueryRowContext(ctx, query, key).Scan(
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
	db := s.getDB(ctx)

	query := `
		SELECT id, ts_name, idempotency_key, from_date, to_date, total_deals, profit_rel, created_at
		FROM trading_system_executions
		WHERE id = $1
	`

	exec := &TradingSystemExecution{}
	err := db.QueryRowContext(ctx, query, id).Scan(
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
	db := s.getDB(ctx)

	query := `
		UPDATE trading_system_executions
		SET total_deals = $1, profit_rel = $2
		WHERE id = $3
	`

	_, err := db.ExecContext(ctx, query,
		exec.TotalDeals,
		exec.ProfitRel,
		exec.ID,
	)
	if err != nil {
		return errors.Wrapf(err, "failed to update execution %s", exec.ID)
	}

	return nil
}

// DeleteBatch deletes executions by IDs (cascades to deals, reports, and label bindings via FK)
func (s *ExecutionStore) DeleteBatch(ctx context.Context, ids []string) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	db := s.getDB(ctx)

	// Удаляем связанные данные в правильном порядке (сначала дочерние таблицы)
	// Удаляем deals
	_, err := db.ExecContext(ctx, `DELETE FROM deals WHERE execution_id = ANY($1)`, pq.Array(ids))
	if err != nil {
		return 0, errors.Wrap(err, "failed to delete deals")
	}

	// Удаляем execution_label_bindings (имеет CASCADE, но удаляем явно)
	_, err = db.ExecContext(ctx, `DELETE FROM execution_label_bindings WHERE execution_id = ANY($1)`, pq.Array(ids))
	if err != nil {
		return 0, errors.Wrap(err, "failed to delete execution label bindings")
	}

	// Удаляем отчеты
	_, err = db.ExecContext(ctx, `DELETE FROM reports WHERE execution_id = ANY($1)`, pq.Array(ids))
	if err != nil {
		return 0, errors.Wrap(err, "failed to delete reports")
	}

	// Удаляем сами прогоны
	query := `DELETE FROM trading_system_executions WHERE id = ANY($1)`
	result, err := db.ExecContext(ctx, query, pq.Array(ids))
	if err != nil {
		return 0, errors.Wrap(err, "failed to delete executions")
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, errors.Wrap(err, "failed to get rows affected")
	}

	return int(affected), nil
}

// FindBy returns executions filtered by execution_id, labels, and label_values
func (s *ExecutionStore) FindBy(ctx context.Context, filters ExecutionFilters) ([]*TradingSystemExecution, error) {
	db := s.getDB(ctx)

	// Базовый запрос
	// Используем DISTINCT когда есть фильтры по меткам, чтобы избежать дубликатов
	selectCols := "e.id, e.ts_name, e.idempotency_key, e.from_date, e.to_date, e.total_deals, e.profit_rel, e.created_at"
	if len(filters.LabelNames) > 0 || len(filters.LabelValues) > 0 {
		selectCols = "DISTINCT e.id, e.ts_name, e.idempotency_key, e.from_date, e.to_date, e.total_deals, e.profit_rel, e.created_at"
	}

	builder := squirrel.Select(
		selectCols,
	).From("trading_system_executions e")

	if len(filters.LabelNames) > 0 || len(filters.LabelValues) > 0 {
		builder = builder.Join("execution_label_bindings b ON e.id = b.execution_id").
			Join("execution_label_values v ON b.label_value_id = v.id").
			Join("execution_labels l ON v.label_id = l.id")
	}

	var eqLabels squirrel.Eq
	var orLabelVals squirrel.Or

	// Фильтр по именам меток
	if len(filters.LabelNames) > 0 {
		eqLabels = squirrel.Eq{"l.name": filters.LabelNames}
	}

	// Фильтр по значениям меток
	if len(filters.LabelValues) > 0 {
		for _, lv := range filters.LabelValues {
			parts := strings.SplitN(lv, ":", 2)
			if len(parts) == 2 {
				orLabelVals = append(orLabelVals, squirrel.And{squirrel.Eq{"l.name": parts[0]}, squirrel.Eq{"v.value": parts[1]}})
			}
		}
	}

	if eqLabels != nil && len(orLabelVals) > 0 {
		builder = builder.Where(squirrel.Or{eqLabels, orLabelVals})
	} else if eqLabels != nil {
		builder = builder.Where(eqLabels)
	} else if len(orLabelVals) > 0 {
		builder = builder.Where(orLabelVals)
	}

	// Фильтр по ExecutionID
	if filters.ExecutionID != "" {
		builder = builder.Where(squirrel.Eq{"e.id": filters.ExecutionID})
	}

	// Фильтр по TSName
	if filters.TSName != "" {
		builder = builder.Where(squirrel.Eq{"e.ts_name": filters.TSName})
	}

	// GROUP BY нужен когда есть метки
	if len(filters.LabelNames) > 0 || len(filters.LabelValues) > 0 {
		builder = builder.GroupBy("e.id, e.ts_name, e.idempotency_key, e.from_date, e.to_date, e.total_deals, e.profit_rel, e.created_at")
	}

	// Order и Limit
	builder = builder.OrderBy("e.created_at DESC")

	if filters.Limit > 0 {
		builder = builder.Limit(uint64(filters.Limit))
	}

	queryStr, args, err := builder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "failed to build query")
	}

	rows, err := db.QueryContext(ctx, queryStr, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get filtered executions")
	}
	defer rows.Close()

	var executions []*TradingSystemExecution
	for rows.Next() {
		exec := &TradingSystemExecution{}
		err := rows.Scan(&exec.ID, &exec.TSName, &exec.IdempotencyKey, &exec.FromDate, &exec.ToDate, &exec.TotalDeals, &exec.ProfitRel, &exec.CreatedAt)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan execution")
		}
		executions = append(executions, exec)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating executions")
	}

	return executions, nil
}
