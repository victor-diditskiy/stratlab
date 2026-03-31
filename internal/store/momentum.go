package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// MomentumRepository defines the interface for momentum data operations
type MomentumRepository interface {
	// Find retrieves momentum records based on the provided filter
	Find(ctx context.Context, filter *MomentumFilter) ([]*Momentum, error)

	// FindOne retrieves a single momentum record based on the provided filter
	FindOne(ctx context.Context, filter *MomentumFilter) (*Momentum, error)

	// Count returns the count of records matching the filter
	Count(ctx context.Context, filter *MomentumFilter) (int64, error)

	// Refresh refreshes the materialized view data
	Refresh(ctx context.Context, concurrently bool) error

	// GetStats retrieves statistics about the momentum data
	GetStats(ctx context.Context) (map[string]interface{}, error)
}

type momentumRepository struct {
	db *sql.DB
}

// Momentum represents the materialized view public.momentum
type Momentum struct {
	Ticker      string   `json:"ticker" db:"ticker"`
	Datetime    string   `json:"datetime" db:"datetime"`
	Ratio5_50   *float64 `json:"ratio_5_50" db:"5/50"`
	Ratio10_100 *float64 `json:"ratio_10_100" db:"10/100"`
	Ratio20_200 *float64 `json:"ratio_20_200" db:"20/200"`
}

// TableName returns the table name for the Momentum model
func (Momentum) TableName() string {
	return "momentum"
}

// CustomCondition represents a custom SQL condition
type CustomCondition struct {
	SQL   string      // SQL condition with %d placeholder for parameter index
	Value interface{} // Value to bind to the condition
}

// MomentumFilter represents filter parameters for querying momentum data
type MomentumFilter struct {
	// Ticker filters
	Tickers []string `json:"tickers"` // List of tickers to filter by (OR condition)

	// Date range filters
	FromDate *time.Time `json:"from_date"` // Start date (inclusive)
	ToDate   *time.Time `json:"to_date"`   // End date (inclusive)

	// Ratio filters for 5/50
	MinRatio5_50 *float64 `json:"min_ratio_5_50"` // Minimum value for 5/50 ratio
	MaxRatio5_50 *float64 `json:"max_ratio_5_50"` // Maximum value for 5/50 ratio

	// Ratio filters for 10/100
	MinRatio10_100 *float64 `json:"min_ratio_10_100"` // Minimum value for 10/100 ratio
	MaxRatio10_100 *float64 `json:"max_ratio_10_100"` // Maximum value for 10/100 ratio

	// Ratio filters for 20/200
	MinRatio20_200 *float64 `json:"min_ratio_20_200"` // Minimum value for 20/200 ratio
	MaxRatio20_200 *float64 `json:"max_ratio_20_200"` // Maximum value for 20/200 ratio

	// Custom conditions for complex queries
	Conditions []CustomCondition `json:"-"`

	// Sorting
	SortBy    string `json:"sort_by"`    // Column to sort by (ticker, datetime, 5/50, 10/100, 20/200)
	SortOrder string `json:"sort_order"` // ASC or DESC

	// Pagination
	Limit  int `json:"limit"`  // Maximum number of records to return
	Offset int `json:"offset"` // Number of records to skip
}

// NewMomentumFilter creates a new filter with default values
func NewMomentumFilter() *MomentumFilter {
	return &MomentumFilter{
		SortOrder: "ASC",
		Limit:     100,
	}
}

// WithTickers adds ticker filter
func (f *MomentumFilter) WithTickers(tickers ...string) *MomentumFilter {
	f.Tickers = tickers
	return f
}

// WithDateRange adds date range filter
func (f *MomentumFilter) WithDateRange(fromDate, toDate time.Time) *MomentumFilter {
	f.FromDate = &fromDate
	f.ToDate = &toDate
	return f
}

// WithRatio5_50 adds 5/50 ratio range filter
func (f *MomentumFilter) WithRatio5_50(min, max float64) *MomentumFilter {
	f.MinRatio5_50 = &min
	f.MaxRatio5_50 = &max
	return f
}

// WithRatio10_100 adds 10/100 ratio range filter
func (f *MomentumFilter) WithRatio10_100(min, max float64) *MomentumFilter {
	f.MinRatio10_100 = &min
	f.MaxRatio10_100 = &max
	return f
}

// WithRatio20_200 adds 20/200 ratio range filter
func (f *MomentumFilter) WithRatio20_200(min, max float64) *MomentumFilter {
	f.MinRatio20_200 = &min
	f.MaxRatio20_200 = &max
	return f
}

// WithSort adds sorting
func (f *MomentumFilter) WithSort(sortBy, sortOrder string) *MomentumFilter {
	f.SortBy = sortBy
	f.SortOrder = sortOrder
	return f
}

// WithPagination adds pagination
func (f *MomentumFilter) WithPagination(limit, offset int) *MomentumFilter {
	f.Limit = limit
	f.Offset = offset
	return f
}

// WithCustomCondition adds a custom SQL condition
func (f *MomentumFilter) WithCustomCondition(sql string, value interface{}) *MomentumFilter {
	f.Conditions = append(f.Conditions, CustomCondition{
		SQL:   sql,
		Value: value,
	})
	return f
}

// NewMomentumRepository creates a new instance of MomentumRepository
func NewMomentumRepository(db *sql.DB) MomentumRepository {
	return &momentumRepository{
		db: db,
	}
}

// Find retrieves momentum records based on the provided filter
func (r *momentumRepository) Find(ctx context.Context, filter *MomentumFilter) ([]*Momentum, error) {
	// Start building the query
	query := `
		SELECT ticker, datetime, "5/50", "10/100", "20/200"
		FROM momentum
		WHERE 1=1
	`

	var args []interface{}
	var conditions []string

	// Add ticker conditions
	if len(filter.Tickers) > 0 {
		placeholders := make([]string, len(filter.Tickers))
		for i, ticker := range filter.Tickers {
			placeholders[i] = fmt.Sprintf("$%d", len(args)+1+i)
			args = append(args, ticker)
		}
		conditions = append(conditions, fmt.Sprintf("ticker IN (%s)", strings.Join(placeholders, ", ")))
	}

	// Add date range conditions
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("datetime >= $%d", len(args)+1))
		args = append(args, filter.FromDate.Format("2006-01-02"))
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("datetime <= $%d", len(args)+1))
		args = append(args, filter.ToDate.Format("2006-01-02"))
	}

	// Add ratio filters
	if filter.MinRatio5_50 != nil {
		conditions = append(conditions, fmt.Sprintf(`"5/50" >= $%d`, len(args)+1))
		args = append(args, *filter.MinRatio5_50)
	}

	if filter.MaxRatio5_50 != nil {
		conditions = append(conditions, fmt.Sprintf(`"5/50" <= $%d`, len(args)+1))
		args = append(args, *filter.MaxRatio5_50)
	}

	if filter.MinRatio10_100 != nil {
		conditions = append(conditions, fmt.Sprintf(`"10/100" >= $%d`, len(args)+1))
		args = append(args, *filter.MinRatio10_100)
	}

	if filter.MaxRatio10_100 != nil {
		conditions = append(conditions, fmt.Sprintf(`"10/100" <= $%d`, len(args)+1))
		args = append(args, *filter.MaxRatio10_100)
	}

	if filter.MinRatio20_200 != nil {
		conditions = append(conditions, fmt.Sprintf(`"20/200" >= $%d`, len(args)+1))
		args = append(args, *filter.MinRatio20_200)
	}

	if filter.MaxRatio20_200 != nil {
		conditions = append(conditions, fmt.Sprintf(`"20/200" <= $%d`, len(args)+1))
		args = append(args, *filter.MaxRatio20_200)
	}

	// Add custom conditions
	if len(filter.Conditions) > 0 {
		for _, cond := range filter.Conditions {
			conditions = append(conditions, fmt.Sprintf(cond.SQL, len(args)+1))
			args = append(args, cond.Value)
		}
	}

	// Combine all conditions
	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}

	// Add sorting
	if filter.SortBy != "" {
		// Validate sort column to prevent SQL injection
		validSortColumns := map[string]bool{
			"ticker": true, "datetime": true, "5/50": true, "10/100": true, "20/200": true,
		}
		if validSortColumns[filter.SortBy] {
			query += fmt.Sprintf(" ORDER BY %s", filter.SortBy)
			if filter.SortOrder != "" && strings.ToUpper(filter.SortOrder) == "DESC" {
				query += " DESC"
			} else {
				query += " ASC"
			}
		} else {
			query += " ORDER BY ticker, datetime"
		}
	} else {
		query += " ORDER BY ticker, datetime"
	}

	// Add pagination
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", len(args)+1)
		args = append(args, filter.Limit)

		if filter.Offset > 0 {
			query += fmt.Sprintf(" OFFSET $%d", len(args)+1)
			args = append(args, filter.Offset)
		}
	}

	// Execute query
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query momentum data: %w", err)
	}
	defer rows.Close()

	var momentumList []*Momentum

	for rows.Next() {
		momentum := &Momentum{}
		err := rows.Scan(
			&momentum.Ticker,
			&momentum.Datetime,
			&momentum.Ratio5_50,
			&momentum.Ratio10_100,
			&momentum.Ratio20_200,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan momentum row: %w", err)
		}
		momentumList = append(momentumList, momentum)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating momentum rows: %w", err)
	}

	return momentumList, nil
}

// FindOne retrieves a single momentum record based on the provided filter
func (r *momentumRepository) FindOne(ctx context.Context, filter *MomentumFilter) (*Momentum, error) {
	// Set limit to 1
	filter.Limit = 1

	results, err := r.Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, nil
	}

	return results[0], nil
}

// Count returns the count of records matching the filter
func (r *momentumRepository) Count(ctx context.Context, filter *MomentumFilter) (int64, error) {
	// Start building the query
	query := `
		SELECT COUNT(*)
		FROM momentum
		WHERE 1=1
	`

	var args []interface{}
	var conditions []string

	// Add ticker conditions
	if len(filter.Tickers) > 0 {
		placeholders := make([]string, len(filter.Tickers))
		for i, ticker := range filter.Tickers {
			placeholders[i] = fmt.Sprintf("$%d", len(args)+1+i)
			args = append(args, ticker)
		}
		conditions = append(conditions, fmt.Sprintf("ticker IN (%s)", strings.Join(placeholders, ", ")))
	}

	// Add date range conditions
	if filter.FromDate != nil {
		conditions = append(conditions, fmt.Sprintf("datetime >= $%d", len(args)+1))
		args = append(args, filter.FromDate.Format("2006-01-02"))
	}

	if filter.ToDate != nil {
		conditions = append(conditions, fmt.Sprintf("datetime <= $%d", len(args)+1))
		args = append(args, filter.ToDate.Format("2006-01-02"))
	}

	// Add ratio filters
	if filter.MinRatio5_50 != nil {
		conditions = append(conditions, fmt.Sprintf(`"5/50" >= $%d`, len(args)+1))
		args = append(args, *filter.MinRatio5_50)
	}

	if filter.MaxRatio5_50 != nil {
		conditions = append(conditions, fmt.Sprintf(`"5/50" <= $%d`, len(args)+1))
		args = append(args, *filter.MaxRatio5_50)
	}

	if filter.MinRatio10_100 != nil {
		conditions = append(conditions, fmt.Sprintf(`"10/100" >= $%d`, len(args)+1))
		args = append(args, *filter.MinRatio10_100)
	}

	if filter.MaxRatio10_100 != nil {
		conditions = append(conditions, fmt.Sprintf(`"10/100" <= $%d`, len(args)+1))
		args = append(args, *filter.MaxRatio10_100)
	}

	if filter.MinRatio20_200 != nil {
		conditions = append(conditions, fmt.Sprintf(`"20/200" >= $%d`, len(args)+1))
		args = append(args, *filter.MinRatio20_200)
	}

	if filter.MaxRatio20_200 != nil {
		conditions = append(conditions, fmt.Sprintf(`"20/200" <= $%d`, len(args)+1))
		args = append(args, *filter.MaxRatio20_200)
	}

	// Add custom conditions
	if len(filter.Conditions) > 0 {
		for _, cond := range filter.Conditions {
			conditions = append(conditions, fmt.Sprintf(cond.SQL, len(args)+1))
			args = append(args, cond.Value)
		}
	}

	// Combine all conditions
	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}

	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count momentum records: %w", err)
	}

	return count, nil
}

// Refresh refreshes the materialized view data
func (r *momentumRepository) Refresh(ctx context.Context, concurrently bool) error {
	var query string

	if concurrently {
		// CONCURRENTLY allows refreshing without locking reads
		// Note: Requires a unique index on the materialized view
		query = "REFRESH MATERIALIZED VIEW CONCURRENTLY momentum"
	} else {
		query = "REFRESH MATERIALIZED VIEW momentum"
	}

	_, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to refresh materialized view momentum: %w", err)
	}

	return nil
}

// GetStats retrieves statistics about the momentum data
func (r *momentumRepository) GetStats(ctx context.Context) (map[string]interface{}, error) {
	query := `
		SELECT 
			COUNT(*) as total_records,
			COUNT(DISTINCT ticker) as unique_tickers,
			MIN(datetime) as earliest_date,
			MAX(datetime) as latest_date
		FROM momentum
	`

	var totalRecords, uniqueTickers int64
	var earliestDate, latestDate sql.NullString

	err := r.db.QueryRowContext(ctx, query).Scan(
		&totalRecords,
		&uniqueTickers,
		&earliestDate,
		&latestDate,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get momentum stats: %w", err)
	}

	stats := map[string]interface{}{
		"total_records":  totalRecords,
		"unique_tickers": uniqueTickers,
		"earliest_date":  nil,
		"latest_date":    nil,
	}

	if earliestDate.Valid {
		stats["earliest_date"] = earliestDate.String
	}

	if latestDate.Valid {
		stats["latest_date"] = latestDate.String
	}

	return stats, nil
}
