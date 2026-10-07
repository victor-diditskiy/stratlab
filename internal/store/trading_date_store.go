package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/pkg/errors"
	"sort"
	"strings"
	"time"
)

type TradingDates struct {
	DatesList []time.Time
	DatesMap  map[string]struct{}
}

type TradingDateStore struct {
	db *sql.DB
}

type tradingDateRow struct {
	date time.Time
}

func buildTradingDates(rows []tradingDateRow) *TradingDates {
	result := &TradingDates{DatesMap: make(map[string]struct{}, len(rows))}
	for _, row := range rows {
		result.DatesList = append(result.DatesList, row.date)
		result.DatesMap[row.date.Format("2006-01-02")] = struct{}{}
	}
	sort.Slice(result.DatesList, func(i, j int) bool {
		return result.DatesList[i].Before(result.DatesList[j])
	})
	return result
}

func NewTradingDateStore(db *sql.DB) *TradingDateStore {
	return &TradingDateStore{
		db: db,
	}
}

func (s *TradingDateStore) AddTradingDates(ctx context.Context, dates []time.Time) error {
	if len(dates) == 0 {
		return nil
	}

	// Удаляем дубликаты из входных данных
	uniqueDates := make(map[time.Time]struct{})
	for _, d := range dates {
		normalized := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		uniqueDates[normalized] = struct{}{}
	}

	// Формируем batch insert
	valueStrings := make([]string, 0, len(uniqueDates))
	valueArgs := make([]interface{}, 0, len(uniqueDates)*2)

	argNum := 1
	for date := range uniqueDates {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d)", argNum, argNum+1))
		valueArgs = append(valueArgs, date, date.Format("2006-01-02"))
		argNum += 2
	}

	query := fmt.Sprintf(
		"INSERT INTO trading_dates (date, string_date) VALUES %s ON CONFLICT (date) DO NOTHING",
		strings.Join(valueStrings, ", "),
	)

	_, err := s.db.ExecContext(ctx, query, valueArgs...)
	if err != nil {
		return errors.Wrap(err, "failed to add trading dates")
	}

	return nil
}

// TradingDatesFilter определяет фильтр для получения торговых дат
type TradingDatesFilter struct {
	From *time.Time // Опционально: только даты >= From
	To   *time.Time // Опционально: только даты <= To
}

func (s *TradingDateStore) GetTradingDatesFiltered(ctx context.Context, filter TradingDatesFilter) (*TradingDates, error) {
	query := "SELECT date, string_date FROM trading_dates WHERE 1=1"
	var args []interface{}
	argNum := 1

	if filter.From != nil {
		query += fmt.Sprintf(" AND date >= $%d", argNum)
		args = append(args, *filter.From)
		argNum++
	}
	if filter.To != nil {
		query += fmt.Sprintf(" AND date <= $%d", argNum)
		args = append(args, *filter.To)
		argNum++
	}

	query += " ORDER BY date ASC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get filtered trading dates")
	}
	defer rows.Close()

	dateRows := make([]tradingDateRow, 0)

	for rows.Next() {
		var date time.Time
		var stringDate string

		err = rows.Scan(&date, &stringDate)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan trading date")
		}

		dateRows = append(dateRows, tradingDateRow{date: date})
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "failed to iterate filtered trading dates")
	}

	return buildTradingDates(dateRows), nil
}

//go:generate mockgen -destination=mocks/trading_date_store_mock.go -package=mocks -source=$GOFILE
type TradingDateStoreInterface interface {
	GetTradingDates(ctx context.Context) (*TradingDates, error)
	GetTradingDatesFiltered(ctx context.Context, filter TradingDatesFilter) (*TradingDates, error)
	AddTradingDates(ctx context.Context, dates []time.Time) error
}

func (s *TradingDateStore) GetTradingDates(ctx context.Context) (*TradingDates, error) {
	query := "SELECT date, string_date FROM trading_dates ORDER BY date ASC"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get trading dates")
	}
	defer rows.Close()

	dateRows := make([]tradingDateRow, 0)

	for rows.Next() {
		var date time.Time
		var stringDate string

		err = rows.Scan(&date, &stringDate)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan trading date")
		}

		dateRows = append(dateRows, tradingDateRow{date: date})
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "failed to iterate trading dates")
	}

	return buildTradingDates(dateRows), nil
}
