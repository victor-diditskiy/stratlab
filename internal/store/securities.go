package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/pkg/errors"
	"time"
)

type SecuritiesStore struct {
	db *sql.DB
}

type Security struct {
	ID              int64
	Supertype       string     // Тип бумаги
	InstrumentType  string     // Тип инструмента
	TradeCode       string     // Тикер,
	EmitentFullName *string    // Название
	LastDayOfAppeal *time.Time // Название
}

func NewSecurities(db *sql.DB) *SecuritiesStore {
	return &SecuritiesStore{
		db: db,
	}
}

func (s *SecuritiesStore) GetSecurities(ctx context.Context, supertype string) ([]*Security, error) {
	query := "select id, supertype, instrument_type, trade_code, emitent_full_name, last_day_of_appeal from securities where supertype = $1"

	rows, err := s.db.QueryContext(ctx, query, supertype)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get securities")
	}

	var shares []*Security
	for rows.Next() {
		security := &Security{}
		err = rows.Scan(
			&security.ID,
			&security.Supertype,
			&security.InstrumentType,
			&security.TradeCode,
			&security.EmitentFullName,
			&security.LastDayOfAppeal,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to scan security")
		}

		shares = append(shares, security)
	}

	return shares, nil
}

func (s *SecuritiesStore) RefreshViews(ctx context.Context, viewName string) error {
	query := fmt.Sprintf("refresh materialized view %s", viewName)

	_, err := s.db.ExecContext(ctx, query)
	if err != nil {
		return errors.Wrapf(err, "failed to refresh view %s", viewName)
	}

	return nil
}
