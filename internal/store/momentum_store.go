package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/pkg/errors"
)

// MomentumStoreInterface интерфейс для работы с таблицей momentums
type MomentumStoreInterface interface {
	SaveMomentumBatch(ctx context.Context, data []Momentum) error
	GetExistingKeys(ctx context.Context, ticker string) (map[string]bool, error)
	GetBy(ctx context.Context, filter *MomentumFilter) ([]*Momentum, error)
}

// MomentumStore реализует интерфейс MomentumStoreInterface
type MomentumStore struct {
	db *sql.DB
}

// NewMomentumStore создает новый MomentumStore
func NewMomentumStore(db *sql.DB) *MomentumStore {
	return &MomentumStore{db: db}
}

// SaveMomentumBatch сохраняет momentum данные пачками
func (s *MomentumStore) SaveMomentumBatch(ctx context.Context, data []Momentum) error {
	if len(data) == 0 {
		return nil
	}

	const batchSize = 8000

	for i := 0; i < len(data); i += batchSize {
		end := i + batchSize
		if end > len(data) {
			end = len(data)
		}

		batch := data[i:end]
		if err := s.saveBatchInternal(ctx, batch); err != nil {
			return errors.Wrap(err, "failed to save momentum batch")
		}
	}

	return nil
}

func (s *MomentumStore) saveBatchInternal(ctx context.Context, data []Momentum) error {
	if len(data) == 0 {
		return nil
	}

	query := `
		INSERT INTO public.momentums (ticker, datetime, date, code, value, created_at)
		VALUES
	`

	var placeholders []string
	var args []interface{}

	for i, m := range data {
		placeholders = append(placeholders, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d)",
			i*6+1, i*6+2, i*6+3, i*6+4, i*6+5, i*6+6))

		date, err := time.Parse(time.DateOnly, m.Date)
		if err != nil {
			return errors.Wrapf(err, "failed to parse date: %s", m.Date)
		}

		args = append(args,
			m.Ticker,
			m.Datetime,
			date,
			m.Ratio,
			m.Value,
			time.Now(),
		)
	}

	query += strings.Join(placeholders, ", ")
	query += `
		ON CONFLICT (ticker, datetime, code)
		DO NOTHING
	`

	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return errors.Wrap(err, "failed to execute batch insert")
	}

	return nil
}

// GetExistingKeys возвращает существующие ключи (date+code) для тикера
func (s *MomentumStore) GetExistingKeys(ctx context.Context, ticker string) (map[string]bool, error) {
	query := `
		SELECT CONCAT(date, '|', code) as key
		FROM public.momentums
		WHERE ticker = $1
	`

	rows, err := s.db.QueryContext(ctx, query, ticker)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get existing keys for ticker %s", ticker)
	}
	defer rows.Close()

	keys := make(map[string]bool)
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, errors.Wrap(err, "failed to scan key")
		}
		keys[key] = true
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating keys")
	}

	return keys, nil
}

// GetBy returns momentum data filtered by the given filter
func (s *MomentumStore) GetBy(ctx context.Context, filter *MomentumFilter) ([]*Momentum, error) {
	query := `SELECT id, ticker, datetime, date, code, value FROM public.momentums WHERE 1=1`
	var args []interface{}
	argIdx := 1

	if len(filter.Tickers) > 0 {
		query += fmt.Sprintf(" AND ticker = ANY($%d)", argIdx)
		args = append(args, pq.Array(filter.Tickers))
		argIdx++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND datetime >= $%d", argIdx)
		args = append(args, *filter.FromDate)
		argIdx++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND datetime <= $%d", argIdx)
		args = append(args, *filter.ToDate)
		argIdx++
	}

	if len(filter.Ratios) > 0 {
		query += fmt.Sprintf(" AND code = ANY($%d)", argIdx)
		// Convert MomentumRatio to string slice
		ratioStrs := make([]string, len(filter.Ratios))
		for i, r := range filter.Ratios {
			ratioStrs[i] = string(r)
		}
		args = append(args, pq.Array(ratioStrs))
		argIdx++
	}

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", filter.Limit)
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET %d", filter.Offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to query momentum data")
	}
	defer rows.Close()

	result := []*Momentum{}
	for rows.Next() {
		var m Momentum
		if err := rows.Scan(&m.ID, &m.Ticker, &m.Datetime, &m.Date, &m.Ratio, &m.Value); err != nil {
			return nil, errors.Wrap(err, "failed to scan momentum")
		}
		result = append(result, &m)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "error iterating momentum rows")
	}

	return result, nil
}
