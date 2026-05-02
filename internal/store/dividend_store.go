package store

import (
	"context"
	"database/sql"
	"time"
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
		INSERT INTO planned_dividends (ticker, company_name, amount, currency, cut_off_date, payment_date, last_trading_date, quarter, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (ticker, cut_off_date) DO UPDATE SET
			company_name = EXCLUDED.company_name,
			amount = EXCLUDED.amount,
			currency = EXCLUDED.currency,
			payment_date = EXCLUDED.payment_date,
			last_trading_date = EXCLUDED.last_trading_date,
			quarter = EXCLUDED.quarter,
			updated_at = EXCLUDED.updated_at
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
		SELECT id, ticker, company_name, amount, currency, cut_off_date, payment_date, last_trading_date, quarter, created_at, updated_at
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
		SELECT id, ticker, company_name, amount, currency, cut_off_date, payment_date, last_trading_date, quarter, created_at, updated_at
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