package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
)

// SecuritiesStoreInterface интерфейс для работы с таблицей securities
//
//go:generate mockgen -destination=mocks/securities_store_mock.go -package=mocks -source=$GOFILE
type SecuritiesStoreInterface interface {
	GetSecurities(ctx context.Context, supertype string) ([]*Security, error)
	RefreshViews(ctx context.Context, viewName string) error
	GetAllTickers(ctx context.Context) ([]string, error)
	FindBy(ctx context.Context, filter SecurityFilter) ([]*Security, error)
}

// SecurityFilter фильтр для поиска ценных бумаг
type SecurityFilter struct {
	Supertype           string     // Тип бумаги (акции, фьючерсы)
	TradeCode           string     // Тикер
	InstrumentType      string     // Тип инструмента
	InstrumentCategory  string     // Категория инструмента
	LastDayOfAppealFrom *time.Time // Последний день торгов от
	LastDayOfAppealTo   *time.Time // Последний день торгов до
}

// SecuritiesStore хранилище для ценных бумаг
type SecuritiesStore struct {
	db *sql.DB
}

// Ensure SecuritiesStore реализует интерфейс
var _ SecuritiesStoreInterface = (*SecuritiesStore)(nil)

type Security struct {
	ID                 int64
	Supertype          string           // Тип бумаги
	InstrumentType     string           // Тип инструмента
	InstrumentCategory string           // Категория инструмента
	TradeCode          string           // Тикер,
	EmitentFullName    *string          // Название
	LastDayOfAppeal    *time.Time       // Название
	PriceStep          *float64         // Шаг цены
	StepPrice          *decimal.Decimal // Денежная стоимость шага; NULL означает неизвестное значение
}

type SecurityType string

const (
	SharesSecurityType  SecurityType = "Акции"
	FuturesSecurityType SecurityType = "Фьючерсы"
	IndexSecurityType   SecurityType = "Индексы"
)

func NewSecurities(db *sql.DB) *SecuritiesStore {
	return &SecuritiesStore{
		db: db,
	}
}

func (s *SecuritiesStore) GetSecurities(ctx context.Context, supertype string) ([]*Security, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	query := "select id, supertype, instrument_type, trade_code, emitent_full_name, last_day_of_appeal, price_step, step_price from securities where supertype = $1"

	rows, err := s.db.QueryContext(ctx, query, supertype)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get securities")
	}

	defer rows.Close()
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
			&security.PriceStep,
			&security.StepPrice,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to scan security")
		}

		shares = append(shares, security)
	}

	return shares, rows.Err()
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

// FindBy возвращает ценные бумаги по фильтру
func (s *SecuritiesStore) FindBy(ctx context.Context, filter SecurityFilter) ([]*Security, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	query := "select id, supertype, instrument_type, instrument_category, trade_code, emitent_full_name, last_day_of_appeal, price_step, step_price from securities where 1=1"
	args := []interface{}{}
	argIndex := 1

	if filter.Supertype != "" {
		query += fmt.Sprintf(" and supertype = $%d", argIndex)
		args = append(args, filter.Supertype)
		argIndex++
	}

	if filter.TradeCode != "" {
		query += fmt.Sprintf(" and trade_code = $%d", argIndex)
		args = append(args, filter.TradeCode)
		argIndex++
	}

	if filter.InstrumentType != "" {
		query += fmt.Sprintf(" and instrument_type = $%d", argIndex)
		args = append(args, filter.InstrumentType)
		argIndex++
	}

	if filter.InstrumentCategory != "" {
		query += fmt.Sprintf(" and instrument_category = $%d", argIndex)
		args = append(args, filter.InstrumentCategory)
		argIndex++
	}

	if filter.LastDayOfAppealFrom != nil {
		query += fmt.Sprintf(" and last_day_of_appeal >= $%d", argIndex)
		args = append(args, filter.LastDayOfAppealFrom)
		argIndex++
	}

	if filter.LastDayOfAppealTo != nil {
		query += fmt.Sprintf(" and last_day_of_appeal <= $%d", argIndex)
		args = append(args, filter.LastDayOfAppealTo)
		argIndex++
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to find securities by filter")
	}
	defer rows.Close()

	var securities []*Security
	for rows.Next() {
		security := &Security{}
		err = rows.Scan(
			&security.ID,
			&security.Supertype,
			&security.InstrumentType,
			&security.InstrumentCategory,
			&security.TradeCode,
			&security.EmitentFullName,
			&security.LastDayOfAppeal,
			&security.PriceStep,
			&security.StepPrice,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to scan security")
		}
		securities = append(securities, security)
	}

	return securities, rows.Err()
}
