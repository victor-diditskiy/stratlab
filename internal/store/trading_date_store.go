package store

import (
	"context"
	"database/sql"
	"github.com/pkg/errors"
	"time"
)

type TradingDatesContainer struct {
	DatesList []time.Time
	DatesMap  map[time.Time]int
	NewDates  []time.Time
}

type TradingDateStore struct {
	db *sql.DB
}

func NewTradingDateStore(db *sql.DB) *TradingDateStore {
	return &TradingDateStore{
		db: db,
	}
}

func (s *TradingDateStore) AddTradingDates(ctx context.Context, dates []time.Time) error {
	return nil
}

func (s *TradingDateStore) GetTradingDates(ctx context.Context) (*TradingDatesContainer, error) {
	query := "select * from trading_dates"

	rows, err := s.db.QueryContext(ctx, query)
	defer rows.Close()
	if err != nil {
		return nil, errors.Wrap(err, "failed to get trading dates")
	}

	cont := &TradingDatesContainer{
		DatesMap: make(map[time.Time]int),
	}
	for rows.Next() {
		var date *time.Time
		err = rows.Scan(date)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan date")
		}

		cont.DatesList = append(cont.DatesList)
		cont.DatesMap[*date] = len(cont.DatesList) - 1
	}

	return cont, nil
}
