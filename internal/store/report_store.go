package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

// alias for sql.ErrNoRows
var errNoRows = sql.ErrNoRows

// ReportStore provides methods for working with reports
type ReportStore struct {
	db *sql.DB
}

// NewReportStore creates a new ReportStore
func NewReportStore(db *sql.DB) *ReportStore {
	return &ReportStore{db: db}
}

// getDB returns db or transaction from context
func (s *ReportStore) getDB(ctx context.Context) dbQuerier {
	if tx, ok := GetTx(ctx); ok {
		return tx
	}
	return s.db
}

// SaveReport saves a report to the database
func (s *ReportStore) SaveReport(ctx context.Context, report *Report) error {
	db := s.getDB(ctx)

	query := `
		INSERT INTO reports (execution_id, report_type, data)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	err := db.QueryRowContext(ctx, query,
		report.ExecutionID,
		report.ReportType,
		report.Data,
	).Scan(&report.ID, &report.CreatedAt)

	if err != nil {
		return errors.Wrap(err, "failed to save report")
	}

	return nil
}

// GetReportsByExecutionID returns all reports for a given execution ID
func (s *ReportStore) GetReportsByExecutionID(ctx context.Context, executionID string) ([]*Report, error) {
	db := s.getDB(ctx)

	query := squirrel.Select(
		"r.id", "r.execution_id", "e.ts_name", "r.report_type", "r.data", "e.idempotency_key", "r.created_at",
	).From("reports r").
		Join("trading_system_executions e ON r.execution_id = e.id").
		Where("r.execution_id = ?", executionID).
		OrderBy("r.created_at")

	sql, args, err := query.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "failed to build query")
	}

	rows, err := db.QueryContext(ctx, sql, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get reports for execution %s", executionID)
	}
	defer rows.Close()

	var reports []*Report
	for rows.Next() {
		r := &Report{}
		err := rows.Scan(&r.ID, &r.ExecutionID, &r.TSName, &r.ReportType, &r.Data, &r.IdempotencyKey, &r.CreatedAt)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan report")
		}
		reports = append(reports, r)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating reports")
	}

	return reports, nil
}

// GetReportByExecutionIDAndType returns a report for a given execution ID and type
func (s *ReportStore) GetReportByExecutionIDAndType(ctx context.Context, executionID string, reportType ReportType) (*Report, error) {
	db := s.getDB(ctx)

	query := squirrel.Select(
		"r.id", "r.execution_id", "e.ts_name", "r.report_type", "r.data", "e.idempotency_key", "r.created_at",
	).From("reports r").
		Join("trading_system_executions e ON r.execution_id = e.id").
		Where("r.execution_id = ? AND r.report_type = ?", executionID, reportType).
		Limit(1)

	sql, args, err := query.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "failed to build query")
	}

	r := &Report{}
	err = db.QueryRowContext(ctx, sql, args...).Scan(
		&r.ID,
		&r.ExecutionID,
		&r.TSName,
		&r.ReportType,
		&r.Data,
		&r.IdempotencyKey,
		&r.CreatedAt,
	)

	if err == errNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get report for execution %s and type %s", executionID, reportType)
	}

	return r, nil
}

// SaveGeneralReport saves a general report to the database
func (s *ReportStore) SaveGeneralReport(ctx context.Context, executionID string, data *GeneralReportData) error {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return errors.Wrap(err, "failed to marshal general report data")
	}

	report := &Report{
		ExecutionID: executionID,
		ReportType:  ReportTypeGeneral,
		Data:        dataJSON,
	}

	return s.SaveReport(ctx, report)
}

// SaveCapitalReport saves a capital report to the database
func (s *ReportStore) SaveCapitalReport(ctx context.Context, executionID string, data *CapitalReportData) error {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return errors.Wrap(err, "failed to marshal capital report data")
	}

	report := &Report{
		ExecutionID: executionID,
		ReportType:  ReportTypeCapital,
		Data:        dataJSON,
	}

	return s.SaveReport(ctx, report)
}

// SaveDealListReport saves a deal list report to the database
func (s *ReportStore) SaveDealListReport(ctx context.Context, executionID string, data *DealListReportData) error {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return errors.Wrap(err, "failed to marshal deal list report data")
	}

	report := &Report{
		ExecutionID: executionID,
		ReportType:  ReportTypeDealList,
		Data:        dataJSON,
	}

	return s.SaveReport(ctx, report)
}

// SaveDivDispersionReport saves a dividend dispersion report to the database
func (s *ReportStore) SaveDivDispersionReport(ctx context.Context, executionID string, data *DivDispersionReportData) error {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return errors.Wrap(err, "failed to marshal div dispersion report data")
	}

	report := &Report{
		ExecutionID: executionID,
		ReportType:  ReportTypeDivDispersion,
		Data:        dataJSON,
	}

	return s.SaveReport(ctx, report)
}

// ReportFilters defines filters for getting reports
type ReportFilters struct {
	ExecutionID string
	LabelNames  []string // labels: [label_name, ...]
	LabelValues []string // label_values: [label_name:value, ...]
	TSName      string
	Limit       int
}

// FindBy returns reports filtered by execution_id, labels, and label_values
func (s *ReportStore) FindBy(ctx context.Context, filters ReportFilters) ([]*Report, error) {
	db := s.getDB(ctx)

	// Базовый запрос с join к executions
	// Используем DISTINCT когда есть фильтры по меткам, чтобы избежать дубликатов
	selectCols := "r.id, r.execution_id, e.ts_name, r.report_type, r.data, e.idempotency_key, r.created_at"
	if len(filters.LabelNames) > 0 || len(filters.LabelValues) > 0 {
		selectCols = "DISTINCT r.id, r.execution_id, e.ts_name, r.report_type, r.data, e.idempotency_key, r.created_at"
	}

	builder := squirrel.Select(
		selectCols,
	).From("reports r").
		Join("trading_system_executions e ON r.execution_id = e.id")

	if len(filters.LabelNames) > 0 || len(filters.LabelValues) > 0 {
		builder = builder.Join("execution_label_bindings b ON e.id = b.execution_id").
			Join("execution_label_values v ON b.label_value_id = v.id").
			Join("execution_labels l ON v.label_id = l.id")
	}

	var eqLabels squirrel.Eq
	var orLabelVals squirrel.Or
	// Фильтр по именам меток - join + ANY
	if len(filters.LabelNames) > 0 {
		// builder = builder.Where("l.name = ANY(?::text[])", pq.StringArray(filters.LabelNames))
		eqLabels = squirrel.Eq{"l.name": filters.LabelNames}
	}

	// Фильтр по значениям меток - прямое сравнение name и value
	if len(filters.LabelValues) > 0 {
		// Создаем условия вида (l.name = 'name1' AND v.value = 'value1') OR (l.name = 'name2' AND v.value = 'value2')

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
		builder = builder.Where(squirrel.Eq{"r.execution_id": filters.ExecutionID})
	}

	// Фильтр по TSName
	if filters.TSName != "" {
		builder = builder.Where(squirrel.Eq{"e.ts_name": filters.TSName})
	}

	// GROUP BY нужен когда есть метки (после WHERE)
	if len(filters.LabelNames) > 0 || len(filters.LabelValues) > 0 {
		builder = builder.GroupBy("r.id, e.ts_name, e.idempotency_key")
	}

	// Order и Limit
	builder = builder.OrderBy("created_at DESC")

	if filters.Limit > 0 {
		builder = builder.Limit(uint64(filters.Limit))
	}

	queryStr, args, err := builder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "failed to build query")
	}

	rows, err := db.QueryContext(ctx, queryStr, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get filtered reports")
	}
	defer rows.Close()

	var reports []*Report
	for rows.Next() {
		r := &Report{}
		err := rows.Scan(&r.ID, &r.ExecutionID, &r.TSName, &r.ReportType, &r.Data, &r.IdempotencyKey, &r.CreatedAt)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan report")
		}
		reports = append(reports, r)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating reports")
	}

	return reports, nil
}
