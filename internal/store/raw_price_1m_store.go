package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/finam"
	"strings"
	"time"
)

var DuplicateError = errors.New("duplicate price error")

type RawPrice1MStore interface {
	SaveFinamPriceToPrice1m(ctx context.Context, row *finam.ExportRow) error
	SavePrice1m(ctx context.Context, price *Price1m) error
	SaveFinamToPrices1m(ctx context.Context, rows []*finam.ExportRow) error
	SavePrices1m(ctx context.Context, price []*Price1m) error
	GetLatestPriceBeforeDate(ctx context.Context, ticker string, maxDate time.Time) (*Price1m, error)
	GetPrices(ctx context.Context, ticker string) ([]*Price1m, error)
	GetPricesByFilter(ctx context.Context, filter *PriceFilter) ([]*Price1m, error)
	GetPricesInRange(ctx context.Context, ticker string, from, to time.Time) ([]*Price1m, error)
	CalculateDailyPrice(ctx context.Context, ticker string, date time.Time) (*Price1m, error)
	SaveDailyPrice(ctx context.Context, row *Price1m) error
	SaveDailyPrices(ctx context.Context, prices []*Price1m) error
}

type rawPrice1MStore struct {
	db *sql.DB
}

func NewRawPrice(db *sql.DB) *rawPrice1MStore {
	return &rawPrice1MStore{
		db: db,
	}
}

func (s *rawPrice1MStore) SaveFinamPriceToPrice1m(ctx context.Context, row *finam.ExportRow) error {
	query := "INSERT INTO raw_prices_1m (ticker, datetime, open, high, low, close, volume) values ($1, $2, $3, $4, $5, $6, $7)"

	_, err := s.db.ExecContext(ctx, query, row.Ticker, row.Datetime, row.Open, row.High, row.Low, row.Close, row.Vol)
	if err != nil {
		return errors.Wrap(err, "failed to save price")
	}

	return nil
}

func (s *rawPrice1MStore) SavePrice1m(ctx context.Context, price *Price1m) error {
	query := "INSERT INTO raw_prices_1m (ticker, datetime, open, high, low, close, volume, value) values ($1, $2, $3, $4, $5, $6, $7, $8) on conflict do nothing"

	_, err := s.db.ExecContext(ctx, query, price.Ticker, price.Datetime, price.Open, price.High, price.Low, price.Close, price.Vol, price.Liquidity)
	if err != nil {
		return errors.Wrap(err, "failed to save price")
	}

	return nil
}

func (s *rawPrice1MStore) SaveFinamToPrices1m(ctx context.Context, rows []*finam.ExportRow) error {
	query := "INSERT INTO raw_prices_1m (ticker, datetime, open, high, low, close, volume) values "

	var values []string
	var args []interface{}
	for i, row := range rows {
		values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d)", 7*i+1, 7*i+2, 7*i+3, 7*i+4, 7*i+5, 7*i+6, 7*i+7))
		args = append(args, row.Ticker, row.Datetime, row.Open, row.High, row.Low, row.Close, row.Vol)
	}

	query += strings.Join(values, ",")

	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return errors.Wrap(err, "failed to save price")
	}

	return nil
}

func (s *rawPrice1MStore) SavePrices1m(ctx context.Context, price []*Price1m) error {
	query := "INSERT INTO raw_prices_1m (ticker, datetime, open, high, low, close, volume, value) values "

	var values []string
	var args []interface{}
	for i, row := range price {
		values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)", 8*i+1, 8*i+2, 8*i+3, 8*i+4, 8*i+5, 8*i+6, 8*i+7, 8*i+8))
		args = append(args, row.Ticker, row.Datetime, row.Open, row.High, row.Low, row.Close, row.Vol, row.Liquidity)
	}

	query += strings.Join(values, ",")
	query += " on conflict do nothing"

	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return errors.Wrap(err, "failed to save price")
	}

	return nil
}

func (s *rawPrice1MStore) GetLatestPriceBeforeDate(ctx context.Context, ticker string, maxDate time.Time) (*Price1m, error) {
	query := "select * from public.raw_prices_1m where ticker = $1 and datetime < $2 order by datetime desc limit 1"

	rows, err := s.db.QueryContext(ctx, query, ticker, maxDate)
	defer rows.Close()
	if err != nil {
		return nil, errors.Wrapf(err, "fyyailed to get latest price for ticker %s", ticker)
	}

	if rows.Next() {
		price := &Price1m{}
		err = rows.Scan(
			&price.ID,
			&price.Ticker,
			&price.Datetime,
			&price.Open,
			&price.Close,
			&price.Low,
			&price.High,
			&price.Vol,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to scan price for ticker %s", ticker)
		}

		return price, nil
	}

	return nil, nil
}

func (s *rawPrice1MStore) GetPrices(ctx context.Context, ticker string) ([]*Price1m, error) {
	query := "select * from public.raw_prices_1m where ticker = $1 order by datetime asc"

	rows, err := s.db.QueryContext(ctx, query, ticker)
	defer rows.Close()
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get latest price for ticker %s", ticker)
	}

	var prices []*Price1m
	for rows.Next() {
		price := &Price1m{}
		err = rows.Scan(
			&price.ID,
			&price.Ticker,
			&price.Datetime,
			&price.Open,
			&price.Close,
			&price.Low,
			&price.High,
			&price.Vol,
			&price.Liquidity,
			&price.CandleNum,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to scan price for ticker %s", ticker)
		}

		prices = append(prices, price)
	}

	return prices, nil
}

// GetPricesByFilter retrieves prices based on the provided filter
func (s *rawPrice1MStore) GetPricesByFilter(ctx context.Context, filter *PriceFilter) ([]*Price1m, error) {
	if filter == nil {
		filter = NewPriceFilter()
	}

	query := "SELECT id, ticker, datetime, open, close, low, high, vol, liquidity FROM public.raw_prices_1m WHERE 1=1"
	args := []interface{}{}
	argCount := 1

	// Add ticker filter
	if filter.Ticker != "" {
		query += fmt.Sprintf(" AND ticker = $%d", argCount)
		args = append(args, filter.Ticker)
		argCount++
	}

	// Add date range filters
	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND datetime >= $%d", argCount)
		args = append(args, *filter.FromDate)
		argCount++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND datetime <= $%d", argCount)
		args = append(args, *filter.ToDate)
		argCount++
	}

	// Add sorting
	query += " ORDER BY datetime ASC"

	// Add pagination
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, filter.Limit)
		argCount++

		if filter.Offset > 0 {
			query += fmt.Sprintf(" OFFSET $%d", argCount)
			args = append(args, filter.Offset)
		}
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to query prices with filter")
	}
	defer rows.Close()

	var prices []*Price1m
	for rows.Next() {
		price := &Price1m{}
		err = rows.Scan(
			&price.ID,
			&price.Ticker,
			&price.Datetime,
			&price.Open,
			&price.Close,
			&price.Low,
			&price.High,
			&price.Vol,
			&price.Liquidity,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to scan price row")
		}
		prices = append(prices, price)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrapf(err, "error iterating price rows")
	}

	return prices, nil
}

func (s *rawPrice1MStore) CalculateDailyPrice(ctx context.Context, ticker string, date time.Time) (*Price1m, error) {
	query := `
with daily_price as (
	select rpm.ticker, to_char(rpm.datetime, 'yyyy-mm-dd') as price_date, max(rpm.datetime) as datetime,  min(low) as low, max(high) as high
	from raw_prices_1m rpm 
	where rpm.ticker = $1 and to_char(rpm.datetime, 'yyyy-mm-dd') = $2
	group by rpm.ticker, to_char(rpm.datetime, 'yyyy-mm-dd')
	)
select d.ticker, d.datetime, low, high, (
				select r1.open 
				from raw_prices_1m as r1 
				where r1.ticker = d.ticker 
					and (r1.datetime between d.price_date::date and d.price_date::date + interval '1 day')
				order by r1.datetime asc
				limit 1
			) as open,
			(
				select r1.close 
				from raw_prices_1m as r1 
				where r1.ticker = d.ticker 
					and (r1.datetime between d.price_date::date and d.price_date::date + interval '1 day')
				order by r1.datetime desc
				limit 1
			) as close,
			(
				select sum(r1.volume)
				from raw_prices_1m as r1 
				where r1.ticker = d.ticker 
					and (r1.datetime between d.price_date::date and d.price_date::date + interval '1 day')
			) as volume
from daily_price as d
`

	dailyDate := date.Format(time.DateOnly)
	rows, err := s.db.QueryContext(ctx, query, ticker, dailyDate)
	defer rows.Close()
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get daily price for ticker %s", ticker)
	}

	if rows.Next() {
		price := &Price1m{}
		err = rows.Scan(
			&price.Ticker,
			&price.Datetime,
			&price.Low,
			&price.High,
			&price.Open,
			&price.Close,
			&price.Vol,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to scan price for ticker %s", ticker)
		}

		price.Liquidity = float64(price.Vol) * price.Close
		return price, nil
	}

	return nil, fmt.Errorf("no daily price for ticker %s and date %s", ticker, dailyDate)
}

func (s *rawPrice1MStore) SaveDailyPrice(ctx context.Context, row *Price1m) error {
	query := "INSERT INTO daily_prices (ticker, datetime, open, high, low, close, volume, liquidity) values ($1, $2, $3, $4, $5, $6, $7, $8)"

	_, err := s.db.ExecContext(ctx, query, row.Ticker, row.Datetime, row.Open, row.High, row.Low, row.Close, row.Vol, row.Liquidity)
	if err != nil {
		return errors.Wrap(err, "failed to save daily price")
	}

	return nil
}

func (s *rawPrice1MStore) SaveDailyPrices(ctx context.Context, prices []*Price1m) error {
	query := "INSERT INTO daily_prices (ticker, datetime, open, high, low, close, volume, liquidity) values "

	var values []string
	var args []interface{}
	for i, price := range prices {
		values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)", 8*i+1, 8*i+2, 8*i+3, 8*i+4, 8*i+5, 8*i+6, 8*i+7, 8*i+8))
		args = append(args, price.Ticker, price.Datetime, price.Open, price.High, price.Low, price.Close, price.Vol, price.Liquidity)
	}

	query += strings.Join(values, ",")

	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return errors.Wrap(err, "failed to save daily prices")
	}

	return nil
}

// GetPriceAtTime gets the nearest price to a specific time with time shift
func (s *rawPrice1MStore) GetPriceAtTime(ctx context.Context, ticker string, targetTime time.Time, timeShift time.Duration) (*Price1m, error) {
	// Apply time shift
	adjustedTime := targetTime.Add(timeShift)

	// Find the nearest price before or at the adjusted time
	query := `
		SELECT id, ticker, datetime, open, close, low, high, vol, liquidity
		FROM public.raw_prices_1m
		WHERE ticker = $1 AND datetime <= $2
		ORDER BY datetime DESC
		LIMIT 1
	`

	var price Price1m
	err := s.db.QueryRowContext(ctx, query, ticker, adjustedTime).Scan(
		&price.ID,
		&price.Ticker,
		&price.Datetime,
		&price.Open,
		&price.Close,
		&price.Low,
		&price.High,
		&price.Vol,
		&price.Liquidity,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("no price found for %s before %v", ticker, adjustedTime)
		}
		return nil, errors.Wrapf(err, "failed to get price for %s at %v", ticker, adjustedTime)
	}

	return &price, nil
}

// GetPricesInRange gets all prices between from and to dates
func (s *rawPrice1MStore) GetPricesInRange(ctx context.Context, ticker string, from, to time.Time) ([]*Price1m, error) {
	filter := NewPriceFilter().
		WithTicker(ticker).
		WithDateRange(from, to)

	return s.GetPricesByFilter(ctx, filter)
}
