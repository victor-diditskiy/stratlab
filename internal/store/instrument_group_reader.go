package store

import (
	"context"
	"database/sql"
	"sort"
	"strings"
	"time"

	"github.com/pkg/errors"
)

// InstrumentGroupReader читает только значения, нужные выбору группы в Matador.
// Общие Security и FindBy сохраняют прежнюю семантику.
type InstrumentGroupReader struct {
	db *sql.DB
}

func NewInstrumentGroupReader(db *sql.DB) *InstrumentGroupReader {
	return &InstrumentGroupReader{db: db}
}

// InstrumentTypes возвращает непустые типы внутри точного supertype.
func (r *InstrumentGroupReader) InstrumentTypes(ctx context.Context, supertype string) ([]string, error) {
	if supertype == "" {
		return nil, errors.New("supertype is required")
	}
	return r.values(ctx, `SELECT DISTINCT instrument_type FROM public.securities
		WHERE supertype = $1 AND instrument_type IS NOT NULL`, supertype)
}

// InstrumentTickers заново получает тикеры точной пары без фильтра по сроку обращения.
func (r *InstrumentGroupReader) InstrumentTickers(ctx context.Context, supertype, instrumentType string) ([]string, error) {
	if supertype == "" || strings.TrimSpace(instrumentType) == "" {
		return nil, errors.New("supertype and instrument_type are required")
	}
	return r.values(ctx, `SELECT DISTINCT trade_code FROM public.securities
		WHERE supertype = $1 AND instrument_type = $2 AND trade_code IS NOT NULL`, supertype, instrumentType)
}

func (r *InstrumentGroupReader) values(ctx context.Context, query string, args ...any) (values []string, err error) {
	if r == nil || r.db == nil {
		return nil, errors.New("instrument group database is unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrap(err, "read instrument group")
	}
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			err = errors.Wrap(closeErr, "close instrument group rows")
		}
	}()
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, errors.Wrap(err, "scan instrument group value")
		}
		if strings.TrimSpace(value) != "" {
			values = append(values, value)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "iterate instrument group values")
	}
	sort.Strings(values)
	return values, nil
}
