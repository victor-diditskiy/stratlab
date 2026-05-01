package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/pkg/errors"
	"strings"
)

// SMAStore handles SMA data persistence
type SMAStore struct {
	db *sql.DB
}

// NewSMAStore creates a new SMA store
func NewSMAStore(db *sql.DB) *SMAStore {
	return &SMAStore{db: db}
}

// SaveBatch saves SMA records in batches using UPSERT
func (s *SMAStore) SaveBatch(ctx context.Context, smas []Sma) error {
	if len(smas) == 0 {
		return nil
	}

	const batchSize = 8000 // 8000 * 7 = 56000 params, PostgreSQL max is 65535

	for i := 0; i < len(smas); i += batchSize {
		end := i + batchSize
		if end > len(smas) {
			end = len(smas)
		}

		batch := smas[i:end]
		if err := s.saveBatchInternal(ctx, batch); err != nil {
			return errors.Wrap(err, "failed to save SMA batch")
		}
	}

	return nil
}

func (s *SMAStore) saveBatchInternal(ctx context.Context, smas []Sma) error {
	if len(smas) == 0 {
		return nil
	}

	// Build query for UPSERT
	query := `
		INSERT INTO public.sma (ticker, timeframe_id, period, value, date, created_at)
		VALUES
	`

	var placeholders []string
	var args []interface{}

	for i, sma := range smas {
		placeholders = append(placeholders, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d)",
			i*6+1, i*6+2, i*6+3, i*6+4, i*6+5, i*6+6))
		args = append(args,
			sma.TickerID,
			sma.Timeframe,
			sma.Period,
			sma.Value,
			sma.Date,
			sma.CreatedAt,
		)
	}

	query += strings.Join(placeholders, ", ")
	query += `
		ON CONFLICT (ticker, timeframe_id, period, date)
		DO NOTHING
	`

	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return errors.Wrap(err, "failed to execute batch insert")
	}

	return nil
}

// GetPricesByFilter returns price candles filtered by criteria and sorted by datetime
func (s *SMAStore) GetPricesByFilter(ctx context.Context, filter *PriceFilter) ([]*PriceCandle, error) {
	if filter == nil {
		filter = NewPriceFilter()
	}

	// Always filter by 1d timeframe for SMA calculation
	query := `
		SELECT id, timeframe, ticker, datetime, date, open, high, low, close, vol, liquidity, candle_num
		FROM public.price_candles
		WHERE timeframe = '1d'
	`
	args := []interface{}{}
	argIdx := 1

	// Add ticker filter
	if filter.Ticker != "" {
		query += fmt.Sprintf(" AND ticker = $%d", argIdx)
		args = append(args, filter.Ticker)
		argIdx++
	}

	// Add from date filter
	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND date >= $%d", argIdx)
		args = append(args, filter.FromDate.Format("2006-01-02"))
		argIdx++
	}

	// Add to date filter
	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND date <= $%d", argIdx)
		args = append(args, filter.ToDate.Format("2006-01-02"))
		argIdx++
	}

	// Apply sort order
	switch filter.Sort {
	case SortByDateDesc:
		query += " ORDER BY datetime DESC"
	default:
		query += " ORDER BY datetime ASC"
	}

	// Add limit
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	}

	// Add offset
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get prices with filter")
	}
	defer rows.Close()

	var prices []*PriceCandle
	for rows.Next() {
		var p PriceCandle
		var timeframeStr string

		err := rows.Scan(
			&p.ID,
			&timeframeStr,
			&p.Ticker,
			&p.Datetime,
			&p.Date,
			&p.Open,
			&p.High,
			&p.Low,
			&p.Close,
			&p.Vol,
			&p.Liquidity,
			&p.CandleNum,
		)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan price")
		}

		p.Timeframe = Timeframe(timeframeStr)
		prices = append(prices, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating prices")
	}

	return prices, nil
}

// GetLastDate returns the last calculated date for a ticker/timeframe/period combination
func (s *SMAStore) GetLastDate(ctx context.Context, tickerID string, timeframe Timeframe, period Period) (string, error) {
	query := `
		SELECT TO_CHAR(date, 'YYYY-MM-DD') FROM public.sma
		WHERE ticker = $1 AND timeframe_id = $2 AND period = $3
		ORDER BY date DESC
		LIMIT 1
	`

	var date string
	err := s.db.QueryRowContext(ctx, query, tickerID, timeframe, period).Scan(&date)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return "", nil
		}
		return "", errors.Wrapf(err, "failed to get last date for %s/%s/%d", tickerID, timeframe, period)
	}

	return date, nil
}

// GetAllTickers returns all tickers from securities table
func (s *SMAStore) GetAllTickers(ctx context.Context) ([]string, error) {
	query := `SELECT trade_code FROM public.securities ORDER BY trade_code`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get tickers")
	}
	defer rows.Close()

	var tickers []string
	for rows.Next() {
		var ticker string
		if err := rows.Scan(&ticker); err != nil {
			return nil, errors.Wrap(err, "failed to scan ticker")
		}
		tickers = append(tickers, ticker)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating tickers")
	}

	return tickers, nil
}

// GetSMAByTicker returns all SMA records for a ticker
func (s *SMAStore) GetSMAByTicker(ctx context.Context, ticker string) ([]Sma, error) {
	query := `
		SELECT id, ticker, timeframe_id, period, value, date, created_at
		FROM public.sma
		WHERE ticker = $1
		ORDER BY date ASC
	`

	rows, err := s.db.QueryContext(ctx, query, ticker)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get SMA for ticker %s", ticker)
	}
	defer rows.Close()

	var smas []Sma
	for rows.Next() {
		var sma Sma
		var timeframeStr string

		err := rows.Scan(
			&sma.ID,
			&sma.TickerID,
			&timeframeStr,
			&sma.Period,
			&sma.Value,
			&sma.Date,
			&sma.CreatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan SMA")
		}

		sma.Timeframe = Timeframe(timeframeStr)
		smas = append(smas, sma)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating SMA")
	}

	return smas, nil
}

// GetSMAByFilter returns SMA records filtered by ticker and periods
func (s *SMAStore) GetSMAByFilter(ctx context.Context, filter *GetSMAFilter) ([]Sma, error) {
	if filter == nil || filter.Ticker == "" {
		return nil, errors.New("ticker is required")
	}

	if len(filter.Periods) == 0 {
		return s.GetSMAByTicker(ctx, filter.Ticker)
	}

	// Build query with periods filter
	placeholders := make([]string, len(filter.Periods))
	args := []interface{}{filter.Ticker}
	for i, p := range filter.Periods {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, p)
	}

	query := fmt.Sprintf(`
		SELECT id, ticker, timeframe_id, period, value, date, created_at
		FROM public.sma
		WHERE ticker = $1 AND period IN (%s) AND timeframe_id = '1d'
		ORDER BY date ASC
	`, strings.Join(placeholders, ", "))

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get SMA for ticker %s", filter.Ticker)
	}
	defer rows.Close()

	var smas []Sma
	for rows.Next() {
		var sma Sma
		var timeframeStr string

		err := rows.Scan(
			&sma.ID,
			&sma.TickerID,
			&timeframeStr,
			&sma.Period,
			&sma.Value,
			&sma.Date,
			&sma.CreatedAt,
		)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan SMA")
		}

		sma.Timeframe = Timeframe(timeframeStr)
		smas = append(smas, sma)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating SMA")
	}

	return smas, nil
}
