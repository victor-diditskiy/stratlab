package store

import (
	"context"
	"database/sql"
	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/finam"
	"time"
)

var DuplicateError = errors.New("duplicate price error")

type RawPrice1MStore struct {
	db *sql.DB
}

func NewRawPrice(db *sql.DB) *RawPrice1MStore {
	return &RawPrice1MStore{
		db: db,
	}
}

func (s *RawPrice1MStore) SavePrice(ctx context.Context, row *finam.ExportRow) error {
	query := "INSERT INTO raw_prices_1m (ticker, datetime, open, high, low, close, volume) values ($1, $2, $3, $4, $5, $6, $7)"

	_, err := s.db.ExecContext(ctx, query, row.Ticker, row.Datetime, row.Open, row.High, row.Low, row.Close, row.Vol)
	if err != nil {
		return errors.Wrap(err, "failed to save price")
	}

	return nil
}

func (s *RawPrice1MStore) GetLatestPriceBeforeDate(ctx context.Context, ticker string, maxDate time.Time) (*Price1m, error) {
	query := "select * from public.raw_prices_1m where ticker = $1 and datetime < $2 order by datetime desc limit 1"

	rows, err := s.db.QueryContext(ctx, query, ticker, maxDate)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get latest price for ticker %s", ticker)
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
