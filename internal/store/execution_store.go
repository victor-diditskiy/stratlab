package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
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
		INSERT INTO trading_system_executions (ts_name, idempotency_key, from_date, to_date, total_deals, profit_rel, parameters)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	var parameters []byte
	if exec.Parameters != nil {
		parameters, _ = json.Marshal(exec.Parameters)
	} else {
		parameters = []byte("{}")
	}

	err := db.QueryRowContext(ctx, query,
		exec.TSName,
		exec.IdempotencyKey,
		exec.FromDate,
		exec.ToDate,
		exec.TotalDeals,
		exec.ProfitRel,
		parameters,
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
	_, err = s.labelStore.GetOrCreateLabelValuesBatch(ctx, inputs)
	if err != nil {
		return errors.Wrap(err, "failed to get or create label values batch")
	}

	/**
	 * Целенаправленно отключено сохранение связей прогонов и значений меток, т.к. метки храняться в trading_system_executions.parameters (JSONB)
	 * А метки и значения нужны как справочники
	 *
	// 6. Собираем список labelValueIDs
	labelValueIDs := make([]string, len(labelValueObjects))
	for i, lv := range labelValueObjects {
		labelValueIDs[i] = lv.ID
	}

	// 7. Пакетно создаем связи
	if err := s.labelStore.BindLabelValuesBatch(ctx, exec.ID, labelValueIDs); err != nil {
		return errors.Wrap(err, "failed to bind label values batch")
	}
	*/

	return nil
}

// GetExecutionByIdempotencyKey returns an execution by its idempotency key
func (s *ExecutionStore) GetExecutionByIdempotencyKey(ctx context.Context, tsName string, key string) (*TradingSystemExecution, error) {
	db := s.getDB(ctx)

	query := `
		SELECT id, ts_name, idempotency_key, from_date, to_date, total_deals, profit_rel, created_at, parameters
		FROM trading_system_executions
		WHERE ts_name = $1 and idempotency_key = $2
	`

	exec := &TradingSystemExecution{}
	var parameters []byte
	err := db.QueryRowContext(ctx, query, tsName, key).Scan(
		&exec.ID,
		&exec.TSName,
		&exec.IdempotencyKey,
		&exec.FromDate,
		&exec.ToDate,
		&exec.TotalDeals,
		&exec.ProfitRel,
		&exec.CreatedAt,
		&parameters,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get execution by idempotency key %s", key)
	}

	if parameters != nil {
		_ = json.Unmarshal(parameters, &exec.Parameters)
	}

	return exec, nil
}

// GetExecutionByID returns an execution by its ID
func (s *ExecutionStore) GetExecutionByID(ctx context.Context, id string) (*TradingSystemExecution, error) {
	db := s.getDB(ctx)

	query := `
		SELECT id, ts_name, idempotency_key, from_date, to_date, total_deals, profit_rel, created_at, parameters
		FROM trading_system_executions
		WHERE id = $1
	`

	exec := &TradingSystemExecution{}
	var parameters []byte
	err := db.QueryRowContext(ctx, query, id).Scan(
		&exec.ID,
		&exec.TSName,
		&exec.IdempotencyKey,
		&exec.FromDate,
		&exec.ToDate,
		&exec.TotalDeals,
		&exec.ProfitRel,
		&exec.CreatedAt,
		&parameters,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get execution by id %s", id)
	}

	if parameters != nil {
		_ = json.Unmarshal(parameters, &exec.Parameters)
	}

	return exec, nil
}

// UpdateExecution updates an existing execution
func (s *ExecutionStore) UpdateExecution(ctx context.Context, exec *TradingSystemExecution) error {
	db := s.getDB(ctx)

	query := `
		UPDATE trading_system_executions
		SET total_deals = $1, profit_rel = $2, parameters = $3
		WHERE id = $4
	`

	var parameters []byte
	if exec.Parameters != nil {
		parameters, _ = json.Marshal(exec.Parameters)
	} else {
		parameters = []byte("{}")
	}

	_, err := db.ExecContext(ctx, query,
		exec.TotalDeals,
		exec.ProfitRel,
		parameters,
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
	_, err = db.ExecContext(ctx, `DELETE FROM reports_general WHERE execution_id = ANY($1)`, pq.Array(ids))
	if err != nil {
		return 0, errors.Wrap(err, "failed to delete reports_general")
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

// FindBy returns executions filtered by execution_id, parameters, and ts_name
func (s *ExecutionStore) FindBy(ctx context.Context, filters ExecutionFilters) ([]*TradingSystemExecution, error) {
	db := s.getDB(ctx)

	// Базовый запрос с JOIN к reports_general для получения метрик
	selectCols := "e.id, e.ts_name, e.idempotency_key, e.from_date, e.to_date, e.total_deals, e.profit_rel, e.created_at, e.parameters, " +
		"COALESCE(r.annual_return, 0), COALESCE(r.avg_profit_percent, 0), COALESCE(r.profit_factor, 0), COALESCE(r.max_drawdown_percent, 0), COALESCE(r.deal_count, 0)"

	builder := squirrel.Select(
		selectCols,
	).From("trading_system_executions e").LeftJoin("reports_general r ON e.id = r.execution_id")

	// Фильтр по ExecutionIDs
	if len(filters.ExecutionIDs) > 0 {
		builder = builder.Where("e.id = ANY(?)", pq.Array(filters.ExecutionIDs))
	}

	// Фильтр по TSName
	if filters.TSName != "" {
		builder = builder.Where(squirrel.Eq{"e.ts_name": filters.TSName})
	}

	// Фильтр по IdempotencyKey
	if filters.IdempotencyKey != "" {
		builder = builder.Where(squirrel.Eq{"e.idempotency_key": filters.IdempotencyKey})
	}

	// Фильтр по JSONB parameters - аналогично FindGeneralByV2
	if len(filters.Parameters) > 0 {
		for key, values := range filters.Parameters {
			l := len(values)
			if l > 1 {
				builder = builder.Where(squirrel.Eq{
					fmt.Sprintf("e.parameters ->> '%s'", key): values,
				})
			} else if l == 1 {
				var v interface{}
				// Type assertion
				str, ok := values[0].(string)
				if ok && str != "null" {
					v = fmt.Sprintf("\"%s\"", str)
				} else {
					v = values[0]
				}
				// Проверяем и строку, и массив
				builder = builder.Where(squirrel.Expr(
					fmt.Sprintf("e.parameters @> '{\"%s\": %v}'", key, v),
				))
			} else {
				builder = builder.Where(squirrel.Expr(
					"e.parameters ?? ?", key,
				))
			}
		}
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
		var parameters []byte
		err := rows.Scan(
			&exec.ID, &exec.TSName, &exec.IdempotencyKey, &exec.FromDate, &exec.ToDate,
			&exec.TotalDeals, &exec.ProfitRel, &exec.CreatedAt, &parameters,
			&exec.AnnualReturn, &exec.AvgProfitPercent, &exec.ProfitFactor, &exec.MaxDrawdown, &exec.DealCount,
		)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan execution")
		}
		if parameters != nil {
			_ = json.Unmarshal(parameters, &exec.Parameters)
		}
		executions = append(executions, exec)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating executions")
	}

	return executions, nil
}
