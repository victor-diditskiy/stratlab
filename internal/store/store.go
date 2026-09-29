package store

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/pkg/errors"
	"strings"
	"time"
)

// Deprecated: Store — устаревший агрегатор сторов. Позиции/ордера/трейды/исполнения вынесены в
// отдельные сторы, регистрируемые в DI по одному (см. store.PositionStore/OrderStore/TradeStore/
// ExecutionStore и аксессоры Container.Positions()/Orders()/Trades()/Executions()). Оставшиеся поля
// (Reports/Deals/Robots/Runs) сохраняются для переходного периода; новые сторы не добавляйте сюда.
type Store struct {
	db      *sql.DB
	Reports *ReportStore
	Deals   *DealStore
	Robots  *RobotStore    // реестр роботов (R1)
	Runs    *RobotRunStore // история запусков (R2)
}

func NewStore(db *sql.DB) *Store {
	s := &Store{db: db}
	s.Reports = NewReportStore(db)
	s.Deals = NewDealStore(db)
	s.Robots = NewRobotStore(db)
	s.Runs = NewRobotRunStore(db)
	return s
}

type MomentumKoefs struct {
	Date                             string
	Ticker                           string
	Close                            *float64
	SMA5to50, SMA10to100, SMA20to200 *float64
	KoefSma5ToSma20                  *float64
}

type MomentumPrice struct {
	Ticker      string
	OpeningDate *time.Time

	Period7dClosingDate *time.Time
	Period7dOpenPrice   float64
	Period7dClosePrice  float64
	Period7dProfit      float64

	Period14dClosingDate *time.Time
	Period14dOpenPrice   float64
	Period14dClosePrice  float64
	Period14dProfit      float64

	Period30dClosingDate *time.Time
	Period30dOpenPrice   float64
	Period30dClosePrice  float64
	Period30dProfit      float64

	Period90dClosingDate *time.Time
	Period90dOpenPrice   float64
	Period90dClosePrice  float64
	Period90dProfit      float64

	Period180dClosingDate *time.Time
	Period180dOpenPrice   float64
	Period180dClosePrice  float64
	Period180dProfit      float64
}

func (s *Store) GetMomentumKoefs(ctx context.Context, ticker string) ([]*MomentumKoefs, error) {
	query := "select * from momentum where ticker = $1 order by datetime asc"

	rows, err := s.db.QueryContext(ctx, query, ticker)
	defer rows.Close()
	if err != nil {
		return nil, errors.Wrap(err, "failed to get momentum koefs")
	}

	var koefs []*MomentumKoefs
	for rows.Next() {
		koef := &MomentumKoefs{}
		err = rows.Scan(&koef.Ticker, &koef.Date, &koef.SMA5to50, &koef.SMA10to100, &koef.SMA20to200)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan momentum koefs")
		}

		if koef.SMA20to200 == nil {
			continue
		}

		koefs = append(koefs, koef)
	}

	return koefs, nil
}

func (s *Store) GetDailyPricesForTicker(ctx context.Context, ticker string) ([]*Price1m, error) {
	query := "select id, ticker, datetime, open, close, min, max, volume, value from daily_prices where ticker = $1 order by datetime asc"

	rows, err := s.db.QueryContext(ctx, query, ticker)
	if err != nil {
		return nil, errors.Wrapf(err, "failed to get daily prices for ticker %s", ticker)
	}
	defer rows.Close()

	var prices []*Price1m
	for rows.Next() {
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
			&price.Liquidity,
		)
		if err != nil {
			return nil, errors.Wrapf(err, "failed to scan price for ticker %s", ticker)
		}

		prices = append(prices, price)
	}

	return prices, nil
}

func (s *Store) SaveMomentumPrices(ctx context.Context, momentumPrices []*MomentumPrice) error {
	query := `
		insert into momentum_prices (
			ticker,
			opening_date,
			opening_datetime,
			period_7d_closing_date,
            period_7d_open_price,
            period_7d_close_price,
            period_7d_profit,
	        
            period_14d_closing_date,
            period_14d_open_price,
            period_14d_close_price,
            period_14d_profit,
	        
            period_30d_closing_date,
            period_30d_open_price,
            period_30d_close_price,
            period_30d_profit,
	        
            period_90d_closing_date,
            period_90d_open_price,
            period_90d_close_price,
            period_90d_profit,
	        
            period_180d_closing_date,
            period_180d_open_price,
            period_180d_close_price,
            period_180d_profit
) values 
`
	var rows []string
	var args []interface{}
	for i, momentumPrice := range momentumPrices {
		rows = append(rows,
			fmt.Sprintf(
				"($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
				23*i+1,
				23*i+2,
				23*i+3,

				23*i+4,
				23*i+5,
				23*i+6,
				23*i+7,

				23*i+8,
				23*i+9,
				23*i+10,
				23*i+11,

				23*i+12,
				23*i+13,
				23*i+14,
				23*i+15,

				23*i+16,
				23*i+17,
				23*i+18,
				23*i+19,

				23*i+20,
				23*i+21,
				23*i+22,
				23*i+23,
			),
		)

		args = append(args,
			momentumPrice.Ticker,
			momentumPrice.OpeningDate.Format(time.DateOnly),
			momentumPrice.OpeningDate,

			momentumPrice.Period7dClosingDate,
			momentumPrice.Period7dOpenPrice,
			momentumPrice.Period7dClosePrice,
			momentumPrice.Period7dProfit,

			momentumPrice.Period14dClosingDate,
			momentumPrice.Period14dOpenPrice,
			momentumPrice.Period14dClosePrice,
			momentumPrice.Period14dProfit,

			momentumPrice.Period30dClosingDate,
			momentumPrice.Period30dOpenPrice,
			momentumPrice.Period30dClosePrice,
			momentumPrice.Period30dProfit,

			momentumPrice.Period90dClosingDate,
			momentumPrice.Period90dOpenPrice,
			momentumPrice.Period90dClosePrice,
			momentumPrice.Period90dProfit,

			momentumPrice.Period180dClosingDate,
			momentumPrice.Period180dOpenPrice,
			momentumPrice.Period180dClosePrice,
			momentumPrice.Period180dProfit,
		)
	}

	query += strings.Join(rows, ",")
	query += " on conflict do nothing"
	_, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return errors.Wrap(err, "failed to save momentum prices")
	}

	return nil
}
