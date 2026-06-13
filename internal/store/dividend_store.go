package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"
)

//go:generate go run go.uber.org/mock/mockgen -destination=mocks/dividend_store_mock.go -package=mock_store -source=dividend_store.go

// DividendStore интерфейс для работы с дивидендами
type DividendStore interface {
	// SaveDividends сохраняет или обновляет записи дивидендов (upsert по ticker + cut_off_date)
	SaveDividends(ctx context.Context, dividends []*Dividend) error

	// GetDividendsByTicker возвращает все дивиденды для указанного тикера
	GetDividendsByTicker(ctx context.Context, ticker string) ([]*Dividend, error)

	// GetUpcomingDividends возвращает upcoming дивиденды (cut_off_date >= now)
	GetUpcomingDividends(ctx context.Context) ([]*Dividend, error)

	// GetBy возвращает дивиденды по фильтру
	GetBy(ctx context.Context, filter DividendFilter) ([]*Dividend, error)
}

// dividendStoreImpl реализация DividendStore
type dividendStoreImpl struct {
	db *sql.DB
}

// NewDividendStore создает новый DividendStore
func NewDividendStore(db *sql.DB) DividendStore {
	return &dividendStoreImpl{db: db}
}

// SaveDividends сохраняет или обновляет записи дивидендов
func (s *dividendStoreImpl) SaveDividends(ctx context.Context, dividends []*Dividend) error {
	if len(dividends) == 0 {
		return nil
	}

	query := `
		INSERT INTO planned_dividends (ticker, company_name, amount, currency, cut_off_date, payment_date, last_trading_date, quarter, updated_at, profit)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (ticker, cut_off_date) DO UPDATE SET
			company_name = EXCLUDED.company_name,
			amount = EXCLUDED.amount,
			currency = EXCLUDED.currency,
			payment_date = EXCLUDED.payment_date,
			last_trading_date = EXCLUDED.last_trading_date,
			quarter = EXCLUDED.quarter,
			updated_at = EXCLUDED.updated_at,
			profit = EXCLUDED.profit
	`

	for _, d := range dividends {
		_, err := s.db.ExecContext(ctx, query,
			d.Ticker,
			d.CompanyName,
			d.Amount,
			d.Currency,
			d.CutOffDate,
			d.PaymentDate,
			d.LastTradingDate,
			d.Quarter,
			time.Now(),
			d.Profit,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// GetDividendsByTicker возвращает все дивиденды для тикера
func (s *dividendStoreImpl) GetDividendsByTicker(ctx context.Context, ticker string) ([]*Dividend, error) {
	query := `
		SELECT id, ticker, company_name, amount, profit, currency, cut_off_date, payment_date, last_trading_date, quarter, created_at, updated_at
		FROM planned_dividends
		WHERE ticker = $1
		ORDER BY cut_off_date DESC
	`

	rows, err := s.db.QueryContext(ctx, query, ticker)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dividends []*Dividend
	for rows.Next() {
		var d Dividend
		err := rows.Scan(
			&d.ID,
			&d.Ticker,
			&d.CompanyName,
			&d.Amount,
			&d.Profit,
			&d.Currency,
			&d.CutOffDate,
			&d.PaymentDate,
			&d.LastTradingDate,
			&d.Quarter,
			&d.CreatedAt,
			&d.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		dividends = append(dividends, &d)
	}

	return dividends, rows.Err()
}

// GetUpcomingDividends возвращает upcoming дивиденды
func (s *dividendStoreImpl) GetUpcomingDividends(ctx context.Context) ([]*Dividend, error) {
	query := `
		SELECT id, ticker, company_name, amount, profit, currency, cut_off_date, payment_date, last_trading_date, quarter, created_at, updated_at
		FROM planned_dividends
		WHERE cut_off_date >= CURRENT_DATE
		ORDER BY cut_off_date ASC
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dividends []*Dividend
	for rows.Next() {
		var d Dividend
		err := rows.Scan(
			&d.ID,
			&d.Ticker,
			&d.CompanyName,
			&d.Amount,
			&d.Profit,
			&d.Currency,
			&d.CutOffDate,
			&d.PaymentDate,
			&d.LastTradingDate,
			&d.Quarter,
			&d.CreatedAt,
			&d.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		dividends = append(dividends, &d)
	}

	return dividends, rows.Err()
}

// GetBy возвращает дивиденды по фильтру
func (s *dividendStoreImpl) GetBy(ctx context.Context, filter DividendFilter) ([]*Dividend, error) {
	query := `
		SELECT pd.id, pd.ticker, pd.company_name, pd.amount, pd.profit, pd.currency, pd.cut_off_date, pd.payment_date, pd.last_trading_date, pd.quarter, pd.created_at, pd.updated_at
		FROM planned_dividends pd
	`
	args := []interface{}{}
	argIndex := 1

	// Если указан брокер, делаем join с margin_trading_support
	if filter.Broker != "" {
		query += fmt.Sprintf(" INNER JOIN margin_trading_support mts ON pd.ticker = mts.ticker AND mts.broker = $%d", argIndex)
		args = append(args, filter.Broker)
		argIndex++
	}

	query += " WHERE 1=1"

	if filter.Ticker != "" {
		query += fmt.Sprintf(" AND pd.ticker = $%d", argIndex)
		args = append(args, filter.Ticker)
		argIndex++
	}

	if len(filter.Tickers) > 0 {
		query += fmt.Sprintf(" AND pd.ticker = ANY($%d)", argIndex)
		args = append(args, pq.Array(filter.Tickers))
		argIndex++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND pd.cut_off_date >= $%d", argIndex)
		args = append(args, *filter.FromDate)
		argIndex++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND pd.cut_off_date <= $%d", argIndex)
		args = append(args, *filter.ToDate)
		argIndex++
	}

	if filter.CutOffDate != nil {
		query += fmt.Sprintf(" AND pd.cut_off_date = $%d", argIndex)
		args = append(args, *filter.CutOffDate)
		argIndex++
	}

	if filter.Currency != "" {
		query += fmt.Sprintf(" AND pd.currency = $%d", argIndex)
		args = append(args, filter.Currency)
		argIndex++
	}

	if filter.Quarter != "" {
		query += fmt.Sprintf(" AND pd.quarter = $%d", argIndex)
		args = append(args, filter.Quarter)
		argIndex++
	}

	if filter.MinAmount != nil {
		query += fmt.Sprintf(" AND pd.amount >= $%d", argIndex)
		args = append(args, *filter.MinAmount)
		argIndex++
	}

	if filter.MaxAmount != nil {
		query += fmt.Sprintf(" AND pd.amount <= $%d", argIndex)
		args = append(args, *filter.MaxAmount)
		argIndex++
	}

	// ORDER BY
	orderField := string(filter.OrderBy)
	if orderField == "" {
		orderField = string(OrderByCutOffDate)
	}
	orderDir := string(filter.OrderDirection)
	if orderDir == "" {
		orderDir = string(OrderDesc)
	}
	query += fmt.Sprintf(" ORDER BY pd.%s %s", orderField, orderDir)

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", filter.Limit)
	}

	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET %d", filter.Offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dividends []*Dividend
	for rows.Next() {
		var d Dividend
		err := rows.Scan(
			&d.ID,
			&d.Ticker,
			&d.CompanyName,
			&d.Amount,
			&d.Profit,
			&d.Currency,
			&d.CutOffDate,
			&d.PaymentDate,
			&d.LastTradingDate,
			&d.Quarter,
			&d.CreatedAt,
			&d.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		dividends = append(dividends, &d)
	}

	return dividends, rows.Err()
}
