package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/pkg/errors"
	"strings"
	"time"
)

type Store struct {
	db *sql.DB
}

type MomentumKoefs struct {
	Date                             string
	Ticker                           string
	Close                            float64
	SMA5to50, SMA10to100, SMA20to200 float64
	KoefSma5ToSma20                  float64
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) GetMomentumKoefs(ctx context.Context, dates []time.Time) (map[string][]*MomentumKoefs, error) {
	query := `
select to_char(ps.datetime, 'yyyy-mm-dd'), ps.ticker, dp.close,
	round(CAST(float8 ((ps.sma5-ps.sma50)/ps.sma5*100) as numeric), 2) as "5/50", 
		round(CAST(float8 ((ps.sma10-ps.sma100)/ps.sma10*100) as numeric), 2) as "10/100", 
		round(CAST(float8 ((ps.sma20-ps.sma200)/ps.sma20*100) as numeric), 2) as "20/200",
		round(CAST(float8 ((round(CAST(float8 ((ps.sma5-ps.sma50)/ps.sma5*100) as numeric), 2))/round(CAST(float8 ((ps.sma20-ps.sma200)/ps.sma20*100) as numeric), 2)) as numeric), 2) as "sma5-20"
from prices_sma ps 
left join daily_prices dp on ps.ticker = dp.ticker
left join shares_daily_median_value sml on sml.ticker  = ps.ticker and ps.datetime = dp.datetime 
where to_char(ps.datetime, 'yyyy-mm-dd') in (%s)
and (
	sml.value > 25000000
	and ((ps.sma20-ps.sma200)/ps.sma20*100) > 0
	and ((ps.sma10-ps.sma100)/ps.sma10*100) > 0
	and ((ps.sma5-ps.sma50)/ps.sma5*100) > 0
	and round(CAST(float8 ((round(CAST(float8 ((ps.sma5-ps.sma50)/ps.sma5*100) as numeric), 2))/round(CAST(float8 ((ps.sma20-ps.sma200)/ps.sma20*100) as numeric), 2)) as numeric), 2) < 10
)

`

	var argIncrements []string
	var args []interface{}
	for _, date := range dates {
		argIncrements = append(argIncrements, fmt.Sprintf("$%d", len(args)+1))
		args = append(args, date.Format(time.DateOnly))
	}

	query = fmt.Sprintf(query, strings.Join(argIncrements, ","))

	rows, err := s.db.QueryContext(ctx, query, args...)
	defer rows.Close()
	if err != nil {
		return nil, errors.Wrap(err, "failed to get momentum koefs")
	}

	m := make(map[string][]*MomentumKoefs)
	for rows.Next() {
		koef := &MomentumKoefs{}
		err = rows.Scan(&koef.Date, &koef.Ticker, &koef.Close, &koef.SMA5to50, &koef.SMA10to100, &koef.SMA20to200, &koef.KoefSma5ToSma20)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan momentum koefs")
		}

		koefList, ok := m[koef.Date]
		if !ok {
			koefList = make([]*MomentumKoefs, 0)
		}

		koefList = append(koefList, koef)
		m[koef.Date] = koefList
	}

	return m, nil
}
