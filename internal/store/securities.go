package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/pkg/errors"
	"time"
)

// SecuritiesStoreInterface интерфейс для работы с таблицей securities
//
//go:generate mockgen -destination=mocks/securities_store_mock.go -package=mocks -source=$GOFILE
type SecuritiesStoreInterface interface {
	GetSecurities(ctx context.Context, supertype string) ([]*Security, error)
	RefreshViews(ctx context.Context, viewName string) error
	GetAllTickers(ctx context.Context) ([]string, error)
}

// SecuritiesStore хранилище для ценных бумаг
type SecuritiesStore struct {
	db *sql.DB
}

// Ensure SecuritiesStore реализует интерфейс
var _ SecuritiesStoreInterface = (*SecuritiesStore)(nil)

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

// GetAllTickers возвращает все тикеры из securities
func (s *SecuritiesStore) GetAllTickers(ctx context.Context) ([]string, error) {
	query := `SELECT trade_code FROM securities WHERE trade_code IS NOT NULL`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickers []string
	for rows.Next() {
		var ticker string
		if err := rows.Scan(&ticker); err != nil {
			return nil, err
		}
		tickers = append(tickers, ticker)
	}

	return tickers, rows.Err()
}
