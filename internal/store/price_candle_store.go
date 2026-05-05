package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

// PriceCandleFilter defines filtering criteria for finding candles
type PriceCandleFilter struct {
	Ticker       *string
	Timeframe    *Timeframe
	FromDate     *time.Time
	ToDate       *time.Time
	FromDatetime *time.Time
	ToDatetime   *time.Time
	Limit        int
	Offset       int
	OrderBy      string // e.g., "datetime DESC", "id ASC"
}

// PriceCandleStore defines the interface for price candle storage
//
//go:generate mockgen -destination=mocks/price_candle_store_mock.go -package=mocks -source=$GOFILE
// PriceCandleStoreInterface определяет интерфейс для работы с price_candles
type PriceCandleStoreInterface interface {
	// AddOne adds a single price candle
	AddOne(ctx context.Context, candle *PriceCandle) error

	// AddBatch adds multiple price candles in batch
	AddBatch(ctx context.Context, candles []PriceCandle) error

	// AddBatchIgnoreDuplicates adds multiple price candles, skipping duplicates
	AddBatchIgnoreDuplicates(ctx context.Context, candles []PriceCandle) error

	// GetPriceMaxDate returns the maximum datetime in price_candles
	GetPriceMaxDate(ctx context.Context) (*time.Time, error)

	// FindBy finds price candles based on filter criteria
	FindBy(ctx context.Context, filter PriceCandleFilter) ([]PriceCandle, error)

	// CountBy counts price candles based on filter criteria
	CountBy(ctx context.Context, filter PriceCandleFilter) (int64, error)

	// GetByID retrieves a single candle by ID
	GetByID(ctx context.Context, id int64) (*PriceCandle, error)

	// DeleteByFilter deletes candles matching filter criteria
	DeleteByFilter(ctx context.Context, filter PriceCandleFilter) (int64, error)

	// GetUniqueDatesFromPriceCandles returns unique dates from price_candles for the specified timeframe
	GetUniqueDatesFromPriceCandles(ctx context.Context, timeframe Timeframe) ([]time.Time, error)

	// GetUniqueDatesFromPriceCandlesByTicker returns unique dates from price_candles for the specified ticker and timeframe
	GetUniqueDatesFromPriceCandlesByTicker(ctx context.Context, ticker string, timeframe Timeframe) ([]time.Time, error)
}

// PriceCandleStore is an alias for PriceCandleStoreInterface
type PriceCandleStore = PriceCandleStoreInterface

// PriceCandleStore implements PriceCandleStore for PostgreSQL
type priceCandleStore struct {
	db *sql.DB
}

// NewPriceCandleStore creates a new store instance
func NewPriceCandleStore(db *sql.DB) PriceCandleStore {
	return &priceCandleStore{db: db}
}

// AddOne adds a single price candle
func (s *priceCandleStore) AddOne(ctx context.Context, candle *PriceCandle) error {
	query := `
        INSERT INTO price_candles (
            timeframe, ticker, datetime, date, 
            open, high, low, close, vol, liquidity
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
        RETURNING id
    `

	err := s.db.QueryRowContext(
		ctx, query,
		candle.Timeframe, candle.Ticker, candle.Datetime, candle.Date,
		candle.Open, candle.High, candle.Low, candle.Close,
		candle.Vol, candle.Liquidity,
	).Scan(&candle.ID)

	if err != nil {
		return fmt.Errorf("failed to insert price candle: %w", err)
	}

	return nil
}

// AddBatch adds multiple price candles in batch using COPY protocol for optimal performance
func (s *priceCandleStore) AddBatch(ctx context.Context, candles []PriceCandle) error {
	if len(candles) == 0 {
		return nil
	}

	// Using COPY protocol for better batch insertion performance
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	sq := pq.CopyIn(
		"price_candles",
		"timeframe", "ticker", "datetime", "date",
		"open", "high", "low", "close", "vol", "liquidity",
	)
	stmt, err := tx.PrepareContext(ctx, sq)
	if err != nil {
		return fmt.Errorf("failed to prepare copy statement: %w", err)
	}

	for _, candle := range candles {
		_, err := stmt.ExecContext(ctx,
			candle.Timeframe, candle.Ticker, candle.Datetime, candle.Date,
			candle.Open, candle.High, candle.Low, candle.Close,
			candle.Vol, candle.Liquidity,
		)
		if err != nil {
			return fmt.Errorf("failed to execute copy statement: %w", err)
		}
	}

	_, err = stmt.ExecContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to flush copy statement: %w", err)
	}

	err = stmt.Close()
	if err != nil {
		return fmt.Errorf("failed to close statement: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// AddBatchIgnoreDuplicates adds multiple price candles, skipping duplicates
// Uses single INSERT with multiple VALUES for better performance
func (s *priceCandleStore) AddBatchIgnoreDuplicates(ctx context.Context, candles []PriceCandle) error {
	if len(candles) == 0 {
		return nil
	}

	// Build single INSERT with multiple VALUES
	query := "INSERT INTO price_candles (timeframe, ticker, datetime, date, open, high, low, close, vol, liquidity, candle_num) VALUES "

	var args []interface{}
	var placeholders []string

	for i, c := range candles {
		offset := i * 11
		placeholders = append(placeholders, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			offset+1, offset+2, offset+3, offset+4, offset+5, offset+6, offset+7, offset+8, offset+9, offset+10, offset+11))
		args = append(args, c.Timeframe, c.Ticker, c.Datetime, c.Date, c.Open, c.High, c.Low, c.Close, c.Vol, c.Liquidity, c.CandleNum)
	}

	query += strings.Join(placeholders, ", ") + " ON CONFLICT DO NOTHING"

	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to insert candles: %w", err)
	}

	return nil
}

// GetPriceMaxDate returns the maximum datetime in price_candles
func (s *priceCandleStore) GetPriceMaxDate(ctx context.Context) (*time.Time, error) {
	query := "SELECT MAX(datetime) FROM price_candles"

	var result *time.Time
	err := s.db.QueryRowContext(ctx, query).Scan(&result)
	if err != nil {
		return nil, fmt.Errorf("failed to get max date: %w", err)
	}

	return result, nil
}

func (s *priceCandleStore) FindBy(ctx context.Context, filter PriceCandleFilter) ([]PriceCandle, error) {
	query, args := s.buildFindQuery(filter)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query price candles: %w", err)
	}
	defer rows.Close()

	var candles []PriceCandle
	for rows.Next() {
		var candle PriceCandle
		var date time.Time // Use time.Time to scan the date column
		err := rows.Scan(
			&candle.ID, &candle.Timeframe, &candle.Ticker,
			&candle.Datetime, &date, &candle.Open,
			&candle.High, &candle.Low, &candle.Close,
			&candle.Vol, &candle.Liquidity,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		// Format date as YYYY-MM-DD
		candle.Date = date.Format("2006-01-02")
		candles = append(candles, candle)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return candles, nil
}

// CountBy counts price candles based on filter criteria
func (s *priceCandleStore) CountBy(ctx context.Context, filter PriceCandleFilter) (int64, error) {
	// Build query without LIMIT/OFFSET for counting
	filter.Limit = 0
	filter.Offset = 0

	query, args := s.buildCountQuery(filter)

	var count int64
	err := s.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count price candles: %w", err)
	}

	return count, nil
}

// GetByID retrieves a single candle by ID
func (s *priceCandleStore) GetByID(ctx context.Context, id int64) (*PriceCandle, error) {
	query := `
        SELECT id, timeframe, ticker, datetime, date,
               open, high, low, close, vol, liquidity
        FROM price_candles
        WHERE id = $1
    `

	var candle PriceCandle
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&candle.ID, &candle.Timeframe, &candle.Ticker,
		&candle.Datetime, &candle.Date, &candle.Open,
		&candle.High, &candle.Low, &candle.Close,
		&candle.Vol, &candle.Liquidity,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get price candle by id: %w", err)
	}

	return &candle, nil
}

// DeleteByFilter deletes candles matching filter criteria
func (s *priceCandleStore) DeleteByFilter(ctx context.Context, filter PriceCandleFilter) (int64, error) {
	query, args := s.buildDeleteQuery(filter)

	result, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("failed to delete price candles: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return rowsAffected, nil
}

// GetUniqueDatesFromPriceCandles returns unique dates from price_candles for the specified timeframe
func (s *priceCandleStore) GetUniqueDatesFromPriceCandles(ctx context.Context, timeframe Timeframe) ([]time.Time, error) {
	query := `
		SELECT DISTINCT DATE(datetime AT TIME ZONE 'Europe/Moscow') as trade_date
		FROM price_candles
		WHERE timeframe = $1
		ORDER BY trade_date ASC
	`

	rows, err := s.db.QueryContext(ctx, query, timeframe)
	if err != nil {
		return nil, fmt.Errorf("failed to get unique dates from price_candles: %w", err)
	}
	defer rows.Close()

	var dates []time.Time
	for rows.Next() {
		var date time.Time
		if err := rows.Scan(&date); err != nil {
			return nil, fmt.Errorf("failed to scan date: %w", err)
		}
		dates = append(dates, date)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate dates: %w", err)
	}

	return dates, nil
}

// GetUniqueDatesFromPriceCandlesByTicker returns unique dates from price_candles for the specified ticker and timeframe
func (s *priceCandleStore) GetUniqueDatesFromPriceCandlesByTicker(ctx context.Context, ticker string, timeframe Timeframe) ([]time.Time, error) {
	query := `
		SELECT DISTINCT DATE(datetime AT TIME ZONE 'Europe/Moscow') as trade_date
		FROM price_candles
		WHERE ticker = $1 AND timeframe = $2
		ORDER BY trade_date ASC
	`

	rows, err := s.db.QueryContext(ctx, query, ticker, timeframe)
	if err != nil {
		return nil, fmt.Errorf("failed to get unique dates from price_candles for ticker %s: %w", ticker, err)
	}
	defer rows.Close()

	var dates []time.Time
	for rows.Next() {
		var date time.Time
		if err := rows.Scan(&date); err != nil {
			return nil, fmt.Errorf("failed to scan date: %w", err)
		}
		dates = append(dates, date)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate dates: %w", err)
	}

	return dates, nil
}

// buildFindQuery builds the SELECT query with filters
func (s *priceCandleStore) buildFindQuery(filter PriceCandleFilter) (string, []interface{}) {
	query := `
        SELECT id, timeframe, ticker, datetime, date,
               open, high, low, close, vol, liquidity
        FROM price_candles
        WHERE 1=1
    `
	args := []interface{}{}
	argCounter := 1

	// Add filters
	query, args, argCounter = s.addFilters(query, args, argCounter, filter)

	// Add ORDER BY
	if filter.OrderBy != "" {
		query += fmt.Sprintf(" ORDER BY %s", filter.OrderBy)
	} else {
		query += " ORDER BY datetime DESC"
	}

	// Add LIMIT
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argCounter)
		args = append(args, filter.Limit)
		argCounter++
	}

	// Add OFFSET
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argCounter)
		args = append(args, filter.Offset)
	}

	return query, args
}

// buildCountQuery builds the COUNT query with filters
func (s *priceCandleStore) buildCountQuery(filter PriceCandleFilter) (string, []interface{}) {
	query := `
        SELECT COUNT(*)
        FROM price_candles
        WHERE 1=1
    `
	args := []interface{}{}
	argCounter := 1

	query, args, _ = s.addFilters(query, args, argCounter, filter)

	return query, args
}

// buildDeleteQuery builds the DELETE query with filters
func (s *priceCandleStore) buildDeleteQuery(filter PriceCandleFilter) (string, []interface{}) {
	query := `
        DELETE FROM price_candles
        WHERE 1=1
    `
	args := []interface{}{}
	argCounter := 1

	query, args, _ = s.addFilters(query, args, argCounter, filter)

	return query, args
}

// addFilters adds all filters to the query
func (s *priceCandleStore) addFilters(query string, args []interface{}, argCounter int, filter PriceCandleFilter) (string, []interface{}, int) {
	if filter.Ticker != nil {
		query += fmt.Sprintf(" AND ticker = $%d", argCounter)
		args = append(args, *filter.Ticker)
		argCounter++
	}

	if filter.Timeframe != nil {
		query += fmt.Sprintf(" AND timeframe = $%d", argCounter)
		args = append(args, *filter.Timeframe)
		argCounter++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND date >= $%d", argCounter)
		args = append(args, *filter.FromDate)
		argCounter++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND date <= $%d", argCounter)
		args = append(args, *filter.ToDate)
		argCounter++
	}

	if filter.FromDatetime != nil {
		query += fmt.Sprintf(" AND datetime >= $%d", argCounter)
		args = append(args, *filter.FromDatetime)
		argCounter++
	}

	if filter.ToDatetime != nil {
		query += fmt.Sprintf(" AND datetime <= $%d", argCounter)
		args = append(args, *filter.ToDatetime)
		argCounter++
	}

	return query, args, argCounter
}
