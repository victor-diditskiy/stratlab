package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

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
		"r.id", "r.execution_id", "e.ts_name", "r.report_type", "r.data", "e.idempotency_key", "r.created_at", "e.metrics_context", "e.metrics_provenance",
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
		r, err := scanCanonicalReport(rows)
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

// SaveGeneralReport saves a general report to the database
func (s *ReportStore) SaveGeneralReport(ctx context.Context, executionID string, data *GeneralReportData) error {
	if data == nil {
		return errors.New("general report is required")
	}
	columns := append([]string{"execution_id"}, generalMetricColumns...)
	values := append([]any{executionID}, generalMetricValues(data)...)
	updates := make([]string, 0, len(generalMetricColumns))
	for _, column := range generalMetricColumns {
		updates = append(updates, column+" = EXCLUDED."+column)
	}
	query, args, err := squirrel.Insert("reports_general").Columns(columns...).Values(values...).
		Suffix("ON CONFLICT (execution_id) DO UPDATE SET " + strings.Join(updates, ", ")).
		PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return errors.Wrap(err, "build general report insert")
	}
	_, err = s.getDB(ctx).ExecContext(ctx, query, args...)
	return errors.Wrap(err, "save general report")
}

// GetGeneralReport читает только доказанные канонические значения; неизвестные остаются NULL.
func (s *ReportStore) GetGeneralReport(ctx context.Context, executionID string) (*GeneralReportData, error) {
	query := "SELECT " + strings.Join(generalMetricColumns, ", ") + ", metric_provenance FROM reports_general_canonical WHERE execution_id = $1"
	var data GeneralReportData
	var rawProvenance []byte
	targets := append(generalMetricTargets(&data), &rawProvenance)
	err := s.getDB(ctx).QueryRowContext(ctx, query, executionID).Scan(targets...)
	if err == errNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrap(err, "get canonical general report")
	}
	var provenance MetricsProvenance
	if len(rawProvenance) > 0 {
		if err := json.Unmarshal(rawProvenance, &provenance); err != nil {
			return nil, errors.Wrap(err, "decode report provenance")
		}
	}
	generalReportReasons(&data, provenance)
	normalizeGeneralReportDates(&data)
	return &data, nil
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
	IDs         []string // ids: [report_id, ...]
	ReportType  string
	Limit       int
}

// FindBy returns reports filtered by execution_id, labels, and label_values
func (s *ReportStore) FindBy(ctx context.Context, filters ReportFilters) ([]*Report, error) {
	db := s.getDB(ctx)

	// Базовый запрос с join к executions
	// Используем DISTINCT когда есть фильтры по меткам, чтобы избежать дубликатов
	selectCols := "r.id, r.execution_id, e.ts_name, r.report_type, r.data, e.idempotency_key, r.created_at, e.metrics_context, e.metrics_provenance"
	if len(filters.LabelNames) > 0 || len(filters.LabelValues) > 0 {
		selectCols = "DISTINCT r.id, r.execution_id, e.ts_name, r.report_type, r.data, e.idempotency_key, r.created_at, e.metrics_context, e.metrics_provenance"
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

	uniqueLabelNames := make(map[string]struct{})
	var eqLabels squirrel.Eq
	var orLabelVals squirrel.Or
	// Фильтр по именам меток - join + ANY
	if len(filters.LabelNames) > 0 {
		// builder = builder.Where("l.name = ANY(?::text[])", pq.StringArray(filters.LabelNames))
		eqLabels = squirrel.Eq{"l.name": filters.LabelNames}
		for _, name := range filters.LabelNames {
			uniqueLabelNames[name] = struct{}{}
		}
	}

	// Фильтр по значениям меток - прямое сравнение name и value
	if len(filters.LabelValues) > 0 {
		// Создаем условия вида (l.name = 'name1' AND v.value = 'value1') OR (l.name = 'name2' AND v.value = 'value2')

		for _, lv := range filters.LabelValues {
			parts := strings.SplitN(lv, ":", 2)
			if len(parts) == 2 {
				orLabelVals = append(orLabelVals, squirrel.And{squirrel.Eq{"l.name": parts[0]}, squirrel.Eq{"v.value": parts[1]}})
				uniqueLabelNames[parts[0]] = struct{}{}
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

	// Фильтр по IDs
	if len(filters.IDs) > 0 {
		builder = builder.Where(squirrel.Eq{"r.id": filters.IDs})
	}

	// GROUP BY нужен когда есть метки (после WHERE)
	if len(filters.LabelNames) > 0 || len(filters.LabelValues) > 0 {
		builder = builder.GroupBy("r.id, e.id")

		builder = builder.Having(squirrel.Eq{"count(*)": len(uniqueLabelNames)})
	}

	// Фильтр по ReportType (по умолчанию general)
	if filters.ReportType != "" {
		builder = builder.Where(squirrel.Eq{"r.report_type": filters.ReportType})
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
		r, err := scanCanonicalReport(rows)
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

// allowedMetrics contains the list of allowed metric columns for GetMetricDistribution
// These are all numeric columns from reports_general table (excluding pk/fk/date columns)
var allowedMetrics = map[string]bool{
	"total_profit":               true,
	"total_commission":           true,
	"total_commission_percent":   true,
	"total_slippage":             true,
	"total_slippage_percent":     true,
	"profit_percent":             true,
	"total_mfe":                  true,
	"total_mae":                  true,
	"total_mfe_percent":          true,
	"total_mae_percent":          true,
	"annual_return":              true,
	"monthly_return":             true,
	"deal_count":                 true,
	"avg_profit":                 true,
	"avg_profit_percent":         true,
	"avg_bars":                   true,
	"median_bars":                true,
	"min_bars":                   true,
	"max_bars":                   true,
	"win_count":                  true,
	"win_percent":                true,
	"total_win_profit":           true,
	"avg_win_profit":             true,
	"avg_win_percent":            true,
	"max_consecutive_wins":       true,
	"avg_win_bars":               true,
	"lose_count":                 true,
	"lose_percent":               true,
	"total_loss":                 true,
	"avg_loss":                   true,
	"avg_loss_percent":           true,
	"max_consecutive_losses":     true,
	"avg_loss_bars":              true,
	"max_drawdown":               true,
	"max_drawdown_percent":       true,
	"fixed_max_drawdown":         true,
	"fixed_max_drawdown_percent": true,
	"consecutive_loss_drag":      true,
	"max_drawdown_period_days":   true,
	"profit_factor":              true,
	"recovery_factor":            true,
	"fixed_recovery_factor":      true,
	"payoff_ratio":               true,
	"sharpe_ratio":               true,
	"sortino_ratio":              true,
	"calmar_ratio":               true,
	"win_loss_ratio":             true,
	"max_win_to_avg_win":         true,
	"avg_mfe":                    true,
	"avg_mae":                    true,
	"std_dev":                    true,
	"std_negative_dev":           true,
	"semideviation":              true,
	"upside_semideviation":       true,
	"downside_semideviation":     true,
	"deviation_stability":        true,
	"break_even_count":           true,
	"break_even_percent":         true,
}

// IsSupportedReportMetric reports whether a metric can be queried from the canonical report projection.
func IsSupportedReportMetric(metricName string) bool {
	if metricName == "win_rate" {
		metricName = "payoff_ratio"
	}
	return allowedMetrics[metricName]
}

// UUID regex pattern
var uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// FindGeneralByV2 returns general reports filtered by JSONB parameters (no label joins)
// Returns reports, nextCursor (empty if no more data), error
func (s *ReportStore) FindGeneralByV2(ctx context.Context, filters GeneralReportFiltersV2) ([]*GeneralReport, string, error) {
	db := s.getDB(ctx)

	// Валидация execution_id как UUID
	if filters.ExecutionID != "" && !uuidRegex.MatchString(filters.ExecutionID) {
		// Невалидный UUID - возвращаем пустой результат
		return nil, "", nil
	}

	// Определяем batch size: если BatchSize задан, используем его, иначе Limit
	batchSize := filters.Limit
	if filters.BatchSize > 0 {
		batchSize = filters.BatchSize
	}
	if batchSize <= 0 {
		batchSize = 1000 // значение по умолчанию
	}

	// Базовый запрос с join к executions для получения ts_name и idempotency_key
	columns := []string{"r.id", "r.execution_id", "e.ts_name", "e.idempotency_key", "r.created_at"}
	for _, column := range generalMetricColumns {
		columns = append(columns, "r."+column)
	}
	columns = append(columns, "e.parameters", "e.metrics_context", "e.metrics_provenance")
	builder := squirrel.Select(columns...).From("reports_general_canonical r").
		Join("trading_system_executions e ON r.execution_id = e.id")

	// Фильтр по ExecutionID
	if filters.ExecutionID != "" {
		builder = builder.Where(squirrel.Eq{"r.execution_id": filters.ExecutionID})
	}

	// Фильтр по TSName
	if filters.TSName != "" {
		builder = builder.Where(squirrel.Eq{"e.ts_name": filters.TSName})
	}

	// Фильтр по IDs
	if len(filters.IDs) > 0 {
		builder = builder.Where(squirrel.Eq{"r.id": filters.IDs})
	}

	builder, err := applyGeneralParameters(builder, filters.Parameters)
	if err != nil {
		return nil, "", err
	}

	// Фильтр по FromDate
	if filters.FromDate != nil {
		builder = builder.Where("e.from_date >= ?", *filters.FromDate)
	}

	// Фильтр по ToDate
	if filters.ToDate != nil {
		builder = builder.Where("e.to_date <= ?", *filters.ToDate)
	}

	// Cursor-based пагинация по created_at
	if filters.Cursor != "" {
		parts := strings.SplitN(filters.Cursor, "|", 2)
		date, err := time.Parse(time.RFC3339Nano, parts[0])
		if err != nil {
			return nil, "", errors.Wrap(err, "invalid report cursor date")
		}
		if len(parts) == 2 {
			if !uuidRegex.MatchString(parts[1]) {
				return nil, "", errors.New("invalid report cursor ID")
			}
			builder = builder.Where("(r.created_at,r.id) < (?,?::uuid)", date, parts[1])
		} else {
			builder = builder.Where("r.created_at < ?", date)
		}
	}

	builder = applyGeneralMetrics(builder, filters.ByMetrics)

	// Order и Limit
	builder = builder.OrderBy("r.created_at DESC", "r.id DESC").Limit(uint64(batchSize + 1)) // +1 чтобы определить есть ли следующая страница

	queryStr, args, err := builder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, "", errors.Wrap(err, "failed to build query")
	}

	rows, err := db.QueryContext(ctx, queryStr, args...)
	if err != nil {
		return nil, "", errors.Wrap(err, "failed to get filtered general reports v2")
	}
	defer rows.Close()

	var reports []*GeneralReport

	for rows.Next() {
		r := &GeneralReport{}
		var parameters, metricContext, provenance []byte
		targets := []any{&r.ID, &r.ExecutionID, &r.TSName, &r.IdempotencyKey, &r.CreatedAt}
		targets = append(targets, generalMetricTargets(&r.Data)...)
		targets = append(targets, &parameters, &metricContext, &provenance)
		if err := rows.Scan(targets...); err != nil {
			return nil, "", errors.Wrap(err, "scan canonical general report")
		}
		for _, item := range []struct {
			raw    []byte
			target any
		}{
			{parameters, &r.Parameters}, {metricContext, &r.MetricsContext}, {provenance, &r.MetricsProvenance},
		} {
			if len(item.raw) > 0 {
				if err := json.Unmarshal(item.raw, item.target); err != nil {
					return nil, "", errors.Wrap(err, "decode general report metadata")
				}
			}
		}

		normalizeGeneralReportDates(&r.Data)
		generalReportReasons(&r.Data, r.MetricsProvenance)

		// Сохраняем курсор для следующей страницы
		reports = append(reports, r)
	}

	if err := rows.Err(); err != nil {
		return nil, "", errors.Wrap(err, "error iterating general reports v2")
	}

	// Определяем есть ли следующая страница
	var nextCursor string
	if len(reports) > batchSize {
		// Убираем лишнюю запись и возвращаем курсор
		reports = reports[:batchSize]
		nextCursor = reports[len(reports)-1].CreatedAt.Format(time.RFC3339Nano) + "|" + reports[len(reports)-1].ID
	}

	return reports, nextCursor, nil
}

// GetMetricDistribution returns distribution statistics for a metric
func (s *ReportStore) GetMetricDistribution(ctx context.Context, metricName string, filters GeneralReportFiltersV2, direction string) (*MetricDistribution, error) {
	// Временный alias разрешается в то же canonical поле.
	if metricName == "win_rate" {
		metricName = "payoff_ratio"
	}
	// Validate metric name (whitelist)
	if !IsSupportedReportMetric(metricName) {
		return nil, errors.Errorf("invalid metric name: %s", metricName)
	}

	db := s.getDB(ctx)

	// Validate direction
	directionClause := ""
	if direction == "DESC" {
		directionClause = "DESC"
	} else if direction != "" && direction != "ASC" {
		return nil, errors.Errorf("invalid direction: %s", direction)
	}

	// Build query with filters
	builder := squirrel.Select(
		fmt.Sprintf("count(DISTINCT %s)", metricName),
		fmt.Sprintf("count(%s)", metricName),
		fmt.Sprintf("min(%s)", metricName),
		fmt.Sprintf("max(%s)", metricName),
		fmt.Sprintf("PERCENTILE_CONT(0.001) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.005) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.01) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.05) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.1) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.15) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.25) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.35) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.65) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.75) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.85) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.99) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.995) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
		fmt.Sprintf("PERCENTILE_CONT(0.999) WITHIN GROUP (ORDER BY %s %s)", metricName, directionClause),
	).From("reports_general_canonical r").
		Join("trading_system_executions e ON r.execution_id = e.id")

	// Фильтр по ExecutionID
	if filters.ExecutionID != "" {
		builder = builder.Where(squirrel.Eq{"r.execution_id": filters.ExecutionID})
	}

	// Фильтр по TSName
	if filters.TSName != "" {
		builder = builder.Where(squirrel.Eq{"e.ts_name": filters.TSName})
	}

	builder, err := applyGeneralParameters(builder, filters.Parameters)
	if err != nil {
		return nil, err
	}
	builder = applyGeneralMetrics(builder, filters.ByMetrics)
	if len(filters.IDs) > 0 {
		builder = builder.Where(squirrel.Eq{"r.id": filters.IDs})
	}

	// Фильтр по FromDate
	if filters.FromDate != nil {
		builder = builder.Where("e.from_date >= ?", *filters.FromDate)
	}

	// Фильтр по ToDate
	if filters.ToDate != nil {
		builder = builder.Where("e.to_date <= ?", *filters.ToDate)
	}

	if filters.ExecutionID != "" {
		builder = builder.Where(squirrel.Eq{"r.execution_id": filters.ExecutionID})
	}

	if filters.TSName != "" {
		builder = builder.Where(squirrel.Eq{"e.ts_name": filters.TSName})
	}

	if len(filters.IDs) > 0 {
		builder = builder.Where(squirrel.Eq{"r.id": filters.IDs})
	}

	queryStr, args, err := builder.PlaceholderFormat(squirrel.Dollar).ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "failed to build query")
	}

	var result MetricDistribution
	err = db.QueryRowContext(ctx, queryStr, args...).Scan(
		&result.UniqueCount,
		&result.Total,
		&result.Min,
		&result.Max,
		&result.P001,
		&result.P005,
		&result.P01,
		&result.P05,
		&result.P10,
		&result.P15,
		&result.P25,
		&result.P35,
		&result.P50,
		&result.P65,
		&result.P75,
		&result.P85,
		&result.P90,
		&result.P95,
		&result.P99,
		&result.P995,
		&result.P999,
	)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get metric distribution for %s", metricName)
	}

	return &result, nil
}
