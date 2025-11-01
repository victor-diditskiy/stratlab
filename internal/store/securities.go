package store

import (
	"context"
	"database/sql"
	"github.com/pkg/errors"
)

type SecuritiesStore struct {
	db *sql.DB
}

type Security struct {
	ID              int64
	Supertype       string // Тип бумаги
	TradeCode       string // Тикер,
	EmitentFullName string // Название
}

func NewSecurities(db *sql.DB) *SecuritiesStore {
	return &SecuritiesStore{
		db: db,
	}
}

func (s *SecuritiesStore) GetShares(ctx context.Context) ([]*Security, error) {
	query := "select id, supertype, trade_code, emitent_full_name from securities where supertype = $1"

	rows, err := s.db.QueryContext(ctx, query, "Акции")
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get securities")
	}

	var shares []*Security
	for rows.Next() {
		security := &Security{}
		err = rows.Scan(
			&security.ID,
			&security.Supertype,
			&security.TradeCode,
			&security.EmitentFullName,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to scan security")
		}

		shares = append(shares, security)
	}

	return shares, nil
}

func (s *SecuritiesStore) RefreshViews(ctx context.Context, viewName string) error {
	query := "refresh materialized view $1"

	_, err := s.db.ExecContext(ctx, query, viewName)
	if err != nil {
		return errors.Wrapf(err, "failed to refres view %s", viewName)
	}

	return nil
}
