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
	return s.db.BeginTx(ctx, nil)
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

// CreateExecutionWithIdentity atomically arbitrates duplicate result publication.
// On a winner conflict it returns the committed identity without inserting a second row.
func (s *ExecutionStore) CreateExecutionWithIdentity(ctx context.Context, exec *TradingSystemExecution) (*TradingSystemExecution, bool, error) {
	db := s.getDB(ctx)
	parameters, err := json.Marshal(exec.Parameters)
	if err != nil {
		return nil, false, errors.Wrap(err, "failed to encode execution parameters")
	}
	var metricContext []byte
	if exec.MetricsContext != nil {
		metricContext, err = json.Marshal(exec.MetricsContext)
		if err != nil {
			return nil, false, errors.Wrap(err, "failed to encode metric context")
		}
	}
	provenance := exec.MetricsProvenance
	if provenance == nil {
		provenance = MetricsProvenance{}
	}
	provenanceJSON, err := json.Marshal(provenance)
	if err != nil {
		return nil, false, errors.Wrap(err, "failed to encode metric provenance")
	}
	query := `INSERT INTO trading_system_executions
		(ts_name,idempotency_key,result_fingerprint,from_date,to_date,total_deals,profit_rel,parameters,metrics_contract_version,metrics_context,metrics_provenance)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT (ts_name,idempotency_key,result_fingerprint) DO NOTHING
		RETURNING id,created_at`
	err = db.QueryRowContext(ctx, query, exec.TSName, exec.IdempotencyKey, exec.ResultFingerprint,
		exec.FromDate, exec.ToDate, exec.TotalDeals, exec.ProfitRel, string(parameters),
		nullableMetricsVersion(exec.MetricsContractVersion), nullableJSON(metricContext), string(provenanceJSON)).Scan(&exec.ID, &exec.CreatedAt)
	if err == nil {
		if err := s.bindLabelsToExecution(ctx, exec); err != nil {
			return nil, false, errors.Wrap(err, "failed to bind labels to identity execution")
		}
		return exec, true, nil
	}
	if err != sql.ErrNoRows {
		return nil, false, errors.Wrap(err, "failed to insert execution identity")
	}
	winner, err := s.GetExecutionByIdentity(ctx, exec.TSName, exec.IdempotencyKey, exec.ResultFingerprint)
	if err != nil {
		return nil, false, err
	}
	if winner == nil {
		return nil, false, fmt.Errorf("execution identity conflict without visible winner")
	}
	return winner, false, nil
}

func nullableMetricsVersion(version MetricsContractVersion) interface{} {
	if version == "" {
		return nil
	}
	return string(version)
}

func nullableJSON(value []byte) interface{} {
	if len(value) == 0 {
		return nil
	}
	return string(value)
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
	found, err := s.GetExecutionsByIdempotencyKey(ctx, tsName, key)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, nil
	}
	if len(found) > 1 {
		return nil, fmt.Errorf("ambiguous legacy execution identity for ts_name=%q idempotency_key=%q: %d rows", tsName, key, len(found))
	}
	return found[0], nil
}

// GetExecutionByIdentity reads only a complete, current result identity.
func (s *ExecutionStore) GetExecutionByIdentity(ctx context.Context, tsName, key, fingerprint string) (*TradingSystemExecution, error) {
	return s.getExecution(ctx, `WHERE ts_name=$1 AND idempotency_key=$2 AND result_fingerprint=$3`, tsName, key, fingerprint)
}

func (s *ExecutionStore) getExecution(ctx context.Context, where string, args ...interface{}) (*TradingSystemExecution, error) {
	db := s.getDB(ctx)
	query := `SELECT id,ts_name,idempotency_key,from_date,to_date,total_deals,CASE WHEN metrics_provenance->'execution.profit_rel'->>'state'='canonical' THEN profit_rel ELSE NULL END,created_at,parameters,result_fingerprint,metrics_contract_version,metrics_context,metrics_provenance FROM trading_system_executions ` + where
	exec := &TradingSystemExecution{}
	var params, metricContext, provenance []byte
	var version, fingerprint sql.NullString
	err := db.QueryRowContext(ctx, query, args...).Scan(&exec.ID, &exec.TSName, &exec.IdempotencyKey, &exec.FromDate, &exec.ToDate, &exec.TotalDeals, &exec.ProfitRel, &exec.CreatedAt, &params, &fingerprint, &version, &metricContext, &provenance)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "failed to get execution by full identity")
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &exec.Parameters); err != nil {
			return nil, errors.Wrap(err, "failed to decode execution parameters")
		}
	}
	exec.ResultFingerprint = fingerprint.String
	if version.Valid {
		exec.MetricsContractVersion = MetricsContractVersion(version.String)
	}
	if len(metricContext) > 0 {
		if err := json.Unmarshal(metricContext, &exec.MetricsContext); err != nil {
			return nil, errors.Wrap(err, "failed to decode execution metric context")
		}
	}
	if len(provenance) > 0 {
		if err := json.Unmarshal(provenance, &exec.MetricsProvenance); err != nil {
			return nil, errors.Wrap(err, "failed to decode execution metric provenance")
		}
	}
	return exec, nil
}

func (s *ExecutionStore) GetExecutionsByIdempotencyKey(ctx context.Context, tsName, key string) ([]*TradingSystemExecution, error) {
	db := s.getDB(ctx)
	rows, err := db.QueryContext(ctx, `SELECT id,ts_name,idempotency_key,from_date,to_date,total_deals,CASE WHEN metrics_provenance->'execution.profit_rel'->>'state'='canonical' THEN profit_rel ELSE NULL END,created_at,parameters,result_fingerprint,metrics_contract_version,metrics_context,metrics_provenance FROM trading_system_executions WHERE ts_name=$1 AND idempotency_key=$2 ORDER BY created_at,id`, tsName, key)
	if err != nil {
		return nil, errors.Wrap(err, "failed to list executions by idempotency key")
	}
	defer rows.Close()
	var result []*TradingSystemExecution
	for rows.Next() {
		e := &TradingSystemExecution{}
		var params, ctxBytes, provenance []byte
		var version, fingerprint sql.NullString
		if err := rows.Scan(&e.ID, &e.TSName, &e.IdempotencyKey, &e.FromDate, &e.ToDate, &e.TotalDeals, &e.ProfitRel, &e.CreatedAt, &params, &fingerprint, &version, &ctxBytes, &provenance); err != nil {
			return nil, err
		}
		if len(params) > 0 {
			if err := json.Unmarshal(params, &e.Parameters); err != nil {
				return nil, errors.Wrap(err, "failed to decode execution parameters")
			}
		}
		e.ResultFingerprint = fingerprint.String
		if version.Valid {
			e.MetricsContractVersion = MetricsContractVersion(version.String)
		}
		if len(ctxBytes) > 0 {
			if err := json.Unmarshal(ctxBytes, &e.MetricsContext); err != nil {
				return nil, err
			}
		}
		if len(provenance) > 0 {
			if err := json.Unmarshal(provenance, &e.MetricsProvenance); err != nil {
				return nil, errors.Wrap(err, "failed to decode execution metric provenance")
			}
		}
		result = append(result, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// GetExecutionByID returns an execution by its ID
func (s *ExecutionStore) GetExecutionByID(ctx context.Context, id string) (*TradingSystemExecution, error) {
	return s.getExecution(ctx, `WHERE id=$1`, id)
}

// UpdateExecution updates an existing execution
func (s *ExecutionStore) UpdateExecution(ctx context.Context, exec *TradingSystemExecution) error {
	db := s.getDB(ctx)

	query := `
		UPDATE trading_system_executions
		SET total_deals = $1, profit_rel = $2, parameters = $3,
		    metrics_provenance = CASE
		        WHEN profit_rel IS DISTINCT FROM $2 THEN
		            COALESCE(metrics_provenance, '{}'::jsonb) || jsonb_build_object(
		                'execution.profit_rel', jsonb_build_object('state', 'unknown', 'reason', 'missing_provenance'))
		        ELSE metrics_provenance
		    END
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
	selectCols := "e.id, e.ts_name, e.idempotency_key, e.from_date, e.to_date, e.total_deals, CASE WHEN e.metrics_provenance -> 'execution.profit_rel' ->> 'state'='canonical' THEN e.profit_rel END, e.created_at, e.parameters, e.result_fingerprint,e.metrics_contract_version,e.metrics_context,e.metrics_provenance, " +
		"r.annual_return, r.avg_profit_percent, r.profit_factor, r.max_drawdown_percent, r.deal_count"

	builder := squirrel.Select(
		selectCols,
	).From("trading_system_executions e").LeftJoin("reports_general_canonical r ON e.id = r.execution_id")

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

	builder, err := applyGeneralParameters(builder, filters.Parameters)
	if err != nil {
		return nil, err
	}

	// Order и Limit
	builder = builder.OrderBy("e.created_at DESC", "e.id DESC")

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
		var parameters, metricContext, provenance []byte
		var fingerprint, version sql.NullString
		err := rows.Scan(
			&exec.ID, &exec.TSName, &exec.IdempotencyKey, &exec.FromDate, &exec.ToDate,
			&exec.TotalDeals, &exec.ProfitRel, &exec.CreatedAt, &parameters,
			&fingerprint, &version, &metricContext, &provenance,
			&exec.AnnualReturn, &exec.AvgProfitPercent, &exec.ProfitFactor, &exec.MaxDrawdown, &exec.DealCount,
		)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan execution")
		}
		exec.ResultFingerprint = fingerprint.String
		exec.MetricsContractVersion = MetricsContractVersion(version.String)
		for _, item := range []struct {
			raw    []byte
			target any
		}{{parameters, &exec.Parameters}, {metricContext, &exec.MetricsContext}, {provenance, &exec.MetricsProvenance}} {
			if len(item.raw) > 0 {
				if err := json.Unmarshal(item.raw, item.target); err != nil {
					return nil, errors.Wrap(err, "decode execution list metadata")
				}
			}
		}
		executions = append(executions, exec)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating executions")
	}

	return executions, nil
}
