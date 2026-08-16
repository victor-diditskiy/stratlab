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

// SaveGeneralReport saves a general report to the database
func (s *ReportStore) SaveGeneralReport(ctx context.Context, executionID string, data *GeneralReportData) error {
	db := s.getDB(ctx)

	query := `
		INSERT INTO reports_general (
			execution_id,
			total_profit, total_commission, total_commission_percent,
			total_slippage, total_slippage_percent,
			profit_percent, total_mfe, total_mae,
			total_mfe_percent, total_mae_percent,
			annual_return, monthly_return,
			deal_count, avg_profit, avg_profit_percent,
			win_count, win_percent, total_win_profit,
			avg_win_profit, avg_win_percent, max_consecutive_wins,
			lose_count, lose_percent, total_loss,
			avg_loss, avg_loss_percent, max_consecutive_losses,
			max_drawdown, max_drawdown_date, max_drawdown_percent,
	        max_drawdown_period_days, max_drawdown_period_start, max_drawdown_period_end,
			fixed_max_drawdown, fixed_max_drawdown_date, fixed_max_drawdown_percent,
			profit_factor, recovery_factor, fixed_recovery_factor, win_rate,
			sharpe_ratio, sortino_ratio,
			win_loss_ratio, max_win_to_avg_win, calmar_ratio,
			avg_mfe, avg_mae,
			consecutive_loss_drag, std_dev, std_negative_dev,
				semideviation, upside_semideviation, downside_semideviation, deviation_stability
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15, $16, $17, $18, $19,
			$20, $21, $22, $23, $24, $25, $26, $27, $28, $29,
			$30, $31, $32, $33, $34, $35, $36, $37, $38, $39, $40,
			$41, $42, $43, $44, $45, $46, $47, $48, $49,
			$50, $51, $52, $53, $54, $55
		)
		ON CONFLICT (execution_id) DO UPDATE SET
			total_profit = EXCLUDED.total_profit,
			total_commission = EXCLUDED.total_commission,
			total_commission_percent = EXCLUDED.total_commission_percent,
			total_slippage = EXCLUDED.total_slippage,
			total_slippage_percent = EXCLUDED.total_slippage_percent,
			profit_percent = EXCLUDED.profit_percent,
			total_mfe = EXCLUDED.total_mfe,
			total_mae = EXCLUDED.total_mae,
			total_mfe_percent = EXCLUDED.total_mfe_percent,
			total_mae_percent = EXCLUDED.total_mae_percent,
			annual_return = EXCLUDED.annual_return,
			monthly_return = EXCLUDED.monthly_return,
			deal_count = EXCLUDED.deal_count,
			avg_profit = EXCLUDED.avg_profit,
			avg_profit_percent = EXCLUDED.avg_profit_percent,
			win_count = EXCLUDED.win_count,
			win_percent = EXCLUDED.win_percent,
			total_win_profit = EXCLUDED.total_win_profit,
			avg_win_profit = EXCLUDED.avg_win_profit,
			avg_win_percent = EXCLUDED.avg_win_percent,
			max_consecutive_wins = EXCLUDED.max_consecutive_wins,
			lose_count = EXCLUDED.lose_count,
			lose_percent = EXCLUDED.lose_percent,
			total_loss = EXCLUDED.total_loss,
			avg_loss = EXCLUDED.avg_loss,
			avg_loss_percent = EXCLUDED.avg_loss_percent,
			max_consecutive_losses = EXCLUDED.max_consecutive_losses,
			max_drawdown = EXCLUDED.max_drawdown,
			max_drawdown_date = EXCLUDED.max_drawdown_date,
			max_drawdown_percent = EXCLUDED.max_drawdown_percent,
	        max_drawdown_period_days = EXCLUDED.max_drawdown_period_days, 
	 		max_drawdown_period_start = EXCLUDED.max_drawdown_period_start, 
			max_drawdown_period_end = EXCLUDED.max_drawdown_period_end,
			fixed_max_drawdown = EXCLUDED.fixed_max_drawdown,
			fixed_max_drawdown_date = EXCLUDED.fixed_max_drawdown_date,
			fixed_max_drawdown_percent = EXCLUDED.fixed_max_drawdown_percent,
			profit_factor = EXCLUDED.profit_factor,
			recovery_factor = EXCLUDED.recovery_factor,
			fixed_recovery_factor = EXCLUDED.fixed_recovery_factor,
			win_rate = EXCLUDED.win_rate,
			sharpe_ratio = EXCLUDED.sharpe_ratio,
			sortino_ratio = EXCLUDED.sortino_ratio,
			win_loss_ratio = EXCLUDED.win_loss_ratio,
			max_win_to_avg_win = EXCLUDED.max_win_to_avg_win,
			calmar_ratio = EXCLUDED.calmar_ratio,
			avg_mfe = EXCLUDED.avg_mfe,
			avg_mae = EXCLUDED.avg_mae,
			consecutive_loss_drag = EXCLUDED.consecutive_loss_drag,
			std_dev = EXCLUDED.std_dev,
			std_negative_dev = EXCLUDED.std_negative_dev,
				semideviation = EXCLUDED.semideviation,
				upside_semideviation = EXCLUDED.upside_semideviation,
				downside_semideviation = EXCLUDED.downside_semideviation,
				deviation_stability = EXCLUDED.deviation_stability,
			created_at = NOW()
	`

	_, err := db.ExecContext(ctx, query,
		executionID,
		data.TotalProfit, data.TotalCommission, data.TotalCommissionPercent,
		data.TotalSlippage, data.TotalSlippagePercent,
		data.ProfitPercent, data.TotalMFE, data.TotalMAE,
		data.TotalMFEPercent, data.TotalMAEPercent,
		data.AnnualReturn, data.MonthlyReturn,
		data.DealCount, data.AvgProfit, data.AvgProfitPercent,
		data.WinCount, data.WinPercent, data.TotalWinProfit,
		data.AvgWinProfit, data.AvgWinPercent, data.MaxConsecutiveWins,
		data.LoseCount, data.LosePercent, data.TotalLoss,
		data.AvgLoss, data.AvgLossPercent, data.MaxConsecutiveLosses,
		data.MaxDrawdown, data.MaxDrawdownDate, data.MaxDrawdownPercent,
		data.MaxDrawdownPeriodDays, data.MaxDrawdownPeriodStart, data.MaxDrawdownPeriodEnd,
		data.FixedMaxDrawdown, data.FixedMaxDrawdownDate, data.FixedMaxDrawdownPercent,
		data.ProfitFactor, data.RecoveryFactor, data.FixedRecoveryFactor, data.WinRate,
		data.SharpeRatio, data.SortinoRatio,
		data.WinLossRatio, data.MaxWinToAvgWin, data.CalmarRatio,
		data.AvgMFE, data.AvgMAE,
		data.ConsecutiveLossDrag, data.StdDev, data.StdNegativeDev,
		data.Semideviation, data.UpsideSemideviation, data.DownsideSemideviation, data.DeviationStability,
	)

	if err != nil {
		return errors.Wrap(err, "failed to save general report")
	}

	return nil
}

// GetGeneralReport returns a general report by execution ID
func (s *ReportStore) GetGeneralReport(ctx context.Context, executionID string) (*GeneralReportData, error) {
	db := s.getDB(ctx)

	query := `
		SELECT
			total_profit, total_commission, total_commission_percent,
			total_slippage, total_slippage_percent,
			profit_percent, total_mfe, total_mae,
			total_mfe_percent, total_mae_percent,
			annual_return, monthly_return,
			deal_count, avg_profit, avg_profit_percent,
			win_count, win_percent, total_win_profit,
			avg_win_profit, avg_win_percent, max_consecutive_wins,
			lose_count, lose_percent, total_loss,
			avg_loss, avg_loss_percent, max_consecutive_losses,
			max_drawdown, max_drawdown_date, max_drawdown_percent,
			max_drawdown_period_days, max_drawdown_period_start, max_drawdown_period_end,
			fixed_max_drawdown, fixed_max_drawdown_date, fixed_max_drawdown_percent,
			profit_factor, recovery_factor, fixed_recovery_factor, win_rate,
			sharpe_ratio, sortino_ratio,
			win_loss_ratio, max_win_to_avg_win, calmar_ratio,
			avg_mfe, avg_mae,
			consecutive_loss_drag, std_dev, std_negative_dev,
				semideviation, upside_semideviation, downside_semideviation, deviation_stability
		FROM reports_general
		WHERE execution_id = $1
		LIMIT 1
	`

	var data GeneralReportData
	var maxDrawdownDate, fixedMaxDrawdownDate sql.NullTime
	var maxDrawdownPeriodStart, maxDrawdownPeriodEnd sql.NullTime

	err := db.QueryRowContext(ctx, query, executionID).Scan(
		&data.TotalProfit, &data.TotalCommission, &data.TotalCommissionPercent,
		&data.TotalSlippage, &data.TotalSlippagePercent,
		&data.ProfitPercent, &data.TotalMFE, &data.TotalMAE,
		&data.TotalMFEPercent, &data.TotalMAEPercent,
		&data.AnnualReturn, &data.MonthlyReturn,
		&data.DealCount, &data.AvgProfit, &data.AvgProfitPercent,
		&data.WinCount, &data.WinPercent, &data.TotalWinProfit,
		&data.AvgWinProfit, &data.AvgWinPercent, &data.MaxConsecutiveWins,
		&data.LoseCount, &data.LosePercent, &data.TotalLoss,
		&data.AvgLoss, &data.AvgLossPercent, &data.MaxConsecutiveLosses,
		&data.MaxDrawdown, &maxDrawdownDate, &data.MaxDrawdownPercent,
		&data.MaxDrawdownPeriodDays, &maxDrawdownPeriodStart, &maxDrawdownPeriodEnd,
		&data.FixedMaxDrawdown, &fixedMaxDrawdownDate, &data.FixedMaxDrawdownPercent,
		&data.ProfitFactor, &data.RecoveryFactor, &data.FixedRecoveryFactor, &data.WinRate,
		&data.SharpeRatio, &data.SortinoRatio,
		&data.WinLossRatio, &data.MaxWinToAvgWin, &data.CalmarRatio,
		&data.AvgMFE, &data.AvgMAE,
		&data.ConsecutiveLossDrag, &data.StdDev, &data.StdNegativeDev,
		&data.Semideviation, &data.UpsideSemideviation, &data.DownsideSemideviation, &data.DeviationStability,
	)

	if err == errNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get general report for execution %s", executionID)
	}

	if maxDrawdownDate.Valid {
		data.MaxDrawdownDate = maxDrawdownDate.Time
	}
	if fixedMaxDrawdownDate.Valid {
		data.FixedMaxDrawdownDate = fixedMaxDrawdownDate.Time
	}
	if maxDrawdownPeriodStart.Valid {
		data.MaxDrawdownPeriodStart = maxDrawdownPeriodStart.Time
	}
	if maxDrawdownPeriodEnd.Valid {
		data.MaxDrawdownPeriodEnd = maxDrawdownPeriodEnd.Time
	}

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
		builder = builder.GroupBy("r.id, e.ts_name, e.idempotency_key")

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
	"win_count":                  true,
	"win_percent":                true,
	"total_win_profit":           true,
	"avg_win_profit":             true,
	"avg_win_percent":            true,
	"max_consecutive_wins":       true,
	"lose_count":                 true,
	"lose_percent":               true,
	"total_loss":                 true,
	"avg_loss":                   true,
	"avg_loss_percent":           true,
	"max_consecutive_losses":     true,
	"max_drawdown":               true,
	"max_drawdown_percent":       true,
	"max_drawdown_period_days":   true,
	"max_drawdown_period_start":  true,
	"max_drawdown_period_end":    true,
	"fixed_max_drawdown":         true,
	"fixed_max_drawdown_percent": true,
	"profit_factor":              true,
	"recovery_factor":            true,
	"fixed_recovery_factor":      true,
	"win_rate":                   true,
	"sharpe_ratio":               true,
	"sortino_ratio":              true,
	"win_loss_ratio":             true,
	"math_expectation":           true,
	"max_win_to_avg_win":         true,
	"calmar_ratio":               true,
	"avg_mfe":                    true,
	"avg_mae":                    true,
	"consecutive_loss_drag":      true,
	"std_dev":                    true,
	"std_negative_dev":           true,
	"semideviation":              true,
	"upside_semideviation":       true,
	"downside_semideviation":     true,
	"deviation_stability":        true,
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
	if batchSize == 0 {
		batchSize = 1000 // значение по умолчанию
	}

	// Базовый запрос с join к executions для получения ts_name и idempotency_key
	builder := squirrel.Select(
		"r.id", "r.execution_id", "e.ts_name", "e.idempotency_key", "r.created_at",
		"r.total_profit", "r.total_commission", "r.total_commission_percent",
		"r.total_slippage", "r.total_slippage_percent",
		"r.profit_percent", "r.total_mfe", "r.total_mae",
		"r.total_mfe_percent", "r.total_mae_percent",
		"r.annual_return", "r.monthly_return",
		"r.deal_count", "r.avg_profit", "r.avg_profit_percent",
		"r.win_count", "r.win_percent", "r.total_win_profit",
		"r.avg_win_profit", "r.avg_win_percent", "r.max_consecutive_wins",
		"r.lose_count", "r.lose_percent", "r.total_loss",
		"r.avg_loss", "r.avg_loss_percent", "r.max_consecutive_losses",
		"r.max_drawdown", "r.max_drawdown_date", "r.max_drawdown_percent",
		"r.max_drawdown_period_days", "r.max_drawdown_period_start", "r.max_drawdown_period_end",
		"r.fixed_max_drawdown", "r.fixed_max_drawdown_date", "r.fixed_max_drawdown_percent",
		"r.profit_factor", "r.recovery_factor", "r.fixed_recovery_factor", "r.win_rate",
		"r.sharpe_ratio", "r.sortino_ratio",
		"r.win_loss_ratio", "r.max_win_to_avg_win", "r.calmar_ratio",
		"r.avg_mfe", "r.avg_mae",
		"r.consecutive_loss_drag", "r.std_dev", "r.std_negative_dev",
		"r.semideviation", "r.upside_semideviation", "r.downside_semideviation", "r.deviation_stability",
		"e.parameters",
	).From("reports_general r").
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

	// Фильтр по JSONB parameters - для каждой пары ключ-значение используем ?
	// PostgreSQL JSONB containment: parameters @> '{"key": "value"}'
	// Поддерживаем как строковые значения, так и массивы: '{"ts": "futures"}' или '{"ts": ["futures"]}'
	// При нескольких значениях используем OR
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
				} else if values[0] == nil {
					v = "null"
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
		builder = builder.Where("r.created_at < ?", filters.Cursor)
	}

	if filters.ByMetrics != nil {
		byMetrics := filters.ByMetrics

		// ProfitPercent
		if byMetrics.ProfitPercent != nil {
			if byMetrics.ProfitPercent.LTE != nil {
				builder = builder.Where("r.profit_percent <= ?", *byMetrics.ProfitPercent.LTE)
			}
			if byMetrics.ProfitPercent.GTE != nil {
				builder = builder.Where("r.profit_percent >= ?", *byMetrics.ProfitPercent.GTE)
			}
		}

		// AnnualReturn
		if byMetrics.AnnualReturn != nil {
			if byMetrics.AnnualReturn.LTE != nil {
				builder = builder.Where("r.annual_return <= ?", *byMetrics.AnnualReturn.LTE)
			}
			if byMetrics.AnnualReturn.GTE != nil {
				builder = builder.Where("r.annual_return >= ?", *byMetrics.AnnualReturn.GTE)
			}
		}

		// AvgProfitPercent
		if byMetrics.AvgProfitPercent != nil {
			if byMetrics.AvgProfitPercent.LTE != nil {
				builder = builder.Where("r.avg_profit_percent <= ?", *byMetrics.AvgProfitPercent.LTE)
			}
			if byMetrics.AvgProfitPercent.GTE != nil {
				builder = builder.Where("r.avg_profit_percent >= ?", *byMetrics.AvgProfitPercent.GTE)
			}
		}

		// DealCount
		if byMetrics.DealCount != nil {
			if byMetrics.DealCount.LTE != nil {
				builder = builder.Where("r.deal_count <= ?", *byMetrics.DealCount.LTE)
			}
			if byMetrics.DealCount.GTE != nil {
				builder = builder.Where("r.deal_count >= ?", *byMetrics.DealCount.GTE)
			}
		}

		// ProfitFactor
		if byMetrics.ProfitFactor != nil {
			if byMetrics.ProfitFactor.LTE != nil {
				builder = builder.Where("r.profit_factor <= ?", *byMetrics.ProfitFactor.LTE)
			}
			if byMetrics.ProfitFactor.GTE != nil {
				builder = builder.Where("r.profit_factor >= ?", *byMetrics.ProfitFactor.GTE)
			}
		}

		// RecoveryFactor
		if byMetrics.RecoveryFactor != nil {
			if byMetrics.RecoveryFactor.LTE != nil {
				builder = builder.Where("r.recovery_factor <= ?", *byMetrics.RecoveryFactor.LTE)
			}
			if byMetrics.RecoveryFactor.GTE != nil {
				builder = builder.Where("r.recovery_factor >= ?", *byMetrics.RecoveryFactor.GTE)
			}
		}

		// MaxDrawdownPercent
		if byMetrics.MaxDrawdownPercent != nil {
			if byMetrics.MaxDrawdownPercent.LTE != nil {
				builder = builder.Where("r.max_drawdown_percent <= ?", *byMetrics.MaxDrawdownPercent.LTE)
			}
			if byMetrics.MaxDrawdownPercent.GTE != nil {
				builder = builder.Where("r.max_drawdown_percent >= ?", *byMetrics.MaxDrawdownPercent.GTE)
			}
		}

		// FixedMaxDrawdownPercent
		if byMetrics.FixedMaxDrawdownPercent != nil {
			if byMetrics.FixedMaxDrawdownPercent.LTE != nil {
				builder = builder.Where("r.fixed_max_drawdown_percent <= ?", *byMetrics.FixedMaxDrawdownPercent.LTE)
			}
			if byMetrics.FixedMaxDrawdownPercent.GTE != nil {
				builder = builder.Where("r.fixed_max_drawdown_percent >= ?", *byMetrics.FixedMaxDrawdownPercent.GTE)
			}
		}

		// MaxDrawdownPeriodDays
		if byMetrics.MaxDrawdownPeriodDays != nil {
			if byMetrics.MaxDrawdownPeriodDays.LTE != nil {
				builder = builder.Where("r.max_drawdown_period_days <= ?", *byMetrics.MaxDrawdownPeriodDays.LTE)
			}
			if byMetrics.MaxDrawdownPeriodDays.GTE != nil {
				builder = builder.Where("r.max_drawdown_period_days >= ?", *byMetrics.MaxDrawdownPeriodDays.GTE)
			}
		}
	}

	// Order и Limit
	builder = builder.OrderBy("r.created_at DESC").Limit(uint64(batchSize + 1)) // +1 чтобы определить есть ли следующая страница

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
	var lastCreatedAt string

	for rows.Next() {
		r := &GeneralReport{}
		var maxDrawdownDate, fixedMaxDrawdownDate sql.NullTime
		var parameters sql.NullString
		err := rows.Scan(
			&r.ID, &r.ExecutionID, &r.TSName, &r.IdempotencyKey, &r.CreatedAt,
			&r.Data.TotalProfit, &r.Data.TotalCommission, &r.Data.TotalCommissionPercent,
			&r.Data.TotalSlippage, &r.Data.TotalSlippagePercent,
			&r.Data.ProfitPercent, &r.Data.TotalMFE, &r.Data.TotalMAE,
			&r.Data.TotalMFEPercent, &r.Data.TotalMAEPercent,
			&r.Data.AnnualReturn, &r.Data.MonthlyReturn,
			&r.Data.DealCount, &r.Data.AvgProfit, &r.Data.AvgProfitPercent,
			&r.Data.WinCount, &r.Data.WinPercent, &r.Data.TotalWinProfit,
			&r.Data.AvgWinProfit, &r.Data.AvgWinPercent, &r.Data.MaxConsecutiveWins,
			&r.Data.LoseCount, &r.Data.LosePercent, &r.Data.TotalLoss,
			&r.Data.AvgLoss, &r.Data.AvgLossPercent, &r.Data.MaxConsecutiveLosses,
			&r.Data.MaxDrawdown, &maxDrawdownDate, &r.Data.MaxDrawdownPercent,
			&r.Data.MaxDrawdownPeriodDays, &r.Data.MaxDrawdownPeriodStart, &r.Data.MaxDrawdownPeriodEnd,
			&r.Data.FixedMaxDrawdown, &fixedMaxDrawdownDate, &r.Data.FixedMaxDrawdownPercent,
			&r.Data.ProfitFactor, &r.Data.RecoveryFactor, &r.Data.FixedRecoveryFactor, &r.Data.WinRate,
			&r.Data.SharpeRatio, &r.Data.SortinoRatio,
			&r.Data.WinLossRatio, &r.Data.MaxWinToAvgWin, &r.Data.CalmarRatio,
			&r.Data.AvgMFE, &r.Data.AvgMAE,
			&r.Data.ConsecutiveLossDrag, &r.Data.StdDev, &r.Data.StdNegativeDev,
			&r.Data.Semideviation, &r.Data.UpsideSemideviation, &r.Data.DownsideSemideviation, &r.Data.DeviationStability,
			&parameters,
		)
		if err != nil {
			return nil, "", errors.Wrap(err, "failed to scan general report v2")
		}
		if maxDrawdownDate.Valid {
			r.Data.MaxDrawdownDate = maxDrawdownDate.Time
		}
		if fixedMaxDrawdownDate.Valid {
			r.Data.FixedMaxDrawdownDate = fixedMaxDrawdownDate.Time
		}
		// Парсим parameters если есть
		if parameters.Valid {
			_ = json.Unmarshal([]byte(parameters.String), &r.Parameters)
		}

		// Сохраняем курсор для следующей страницы
		lastCreatedAt = r.CreatedAt.Format(time.RFC3339Nano)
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
		nextCursor = lastCreatedAt
	}

	return reports, nextCursor, nil
}

// GetMetricDistribution returns distribution statistics for a metric
func (s *ReportStore) GetMetricDistribution(ctx context.Context, metricName string, filters GeneralReportFiltersV2, direction string) (*MetricDistribution, error) {
	// Validate metric name (whitelist)
	if !allowedMetrics[metricName] {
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
		fmt.Sprintf("max(%s)", metricName),
		fmt.Sprintf("min(%s)", metricName),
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
	).From("reports_general r").
		Join("trading_system_executions e ON r.execution_id = e.id")

	// Фильтр по ExecutionID
	if filters.ExecutionID != "" {
		builder = builder.Where(squirrel.Eq{"r.execution_id": filters.ExecutionID})
	}

	// Фильтр по TSName
	if filters.TSName != "" {
		builder = builder.Where(squirrel.Eq{"e.ts_name": filters.TSName})
	}

	// Фильтр по JSONB parameters
	if len(filters.Parameters) > 0 {
		for key, values := range filters.Parameters {
			l := len(values)
			if l > 1 {
				builder = builder.Where(squirrel.Eq{
					fmt.Sprintf("e.parameters ->> '%s'", key): values,
				})
			} else if l == 1 {
				var v interface{}
				str, ok := values[0].(string)
				if ok && str != "null" {
					v = fmt.Sprintf("\"%s\"", str)
				} else {
					v = values[0]
				}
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
