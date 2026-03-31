package trading_system

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// DBHelper provides helper functions for test database operations
type DBHelper struct {
	db *sql.DB
}

// NewDBHelper creates a new DBHelper
func NewDBHelper(db *sql.DB) *DBHelper {
	return &DBHelper{db: db}
}

// InsertSecurity inserts a security record
func (h *DBHelper) InsertSecurity(ticker, supertype, instrumentType, emitentFullName string) error {
	query := `
		INSERT INTO securities (trade_code, supertype, instrument_type, emitent_full_name)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (trade_code) DO NOTHING
	`

	_, err := h.db.Exec(query, ticker, supertype, instrumentType, emitentFullName)
	return err
}

// InsertMomentum inserts momentum data
func (h *DBHelper) InsertMomentum(ticker string, date time.Time, ratio5_50, ratio10_100, ratio20_200 *float64) error {
	query := `
		INSERT INTO momentum (ticker, datetime, "5/50", "10/100", "20/200")
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (ticker, datetime) DO UPDATE SET
			"5/50" = EXCLUDED."5/50",
			"10/100" = EXCLUDED."10/100",
			"20/200" = EXCLUDED."20/200"
	`

	_, err := h.db.Exec(query, ticker, date, ratio5_50, ratio10_100, ratio20_200)
	return err
}

// InsertPrice inserts price data
func (h *DBHelper) InsertPrice(ticker string, datetime time.Time, open, high, low, close float64, vol int64) error {
	query := `
		INSERT INTO raw_prices_1m (ticker, datetime, open, high, low, close, vol)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (ticker, datetime) DO UPDATE SET
			open = EXCLUDED.open,
			high = EXCLUDED.high,
			low = EXCLUDED.low,
			close = EXCLUDED.close,
			vol = EXCLUDED.vol
	`

	_, err := h.db.Exec(query, ticker, datetime, open, high, low, close, vol)
	return err
}

// SecurityExists checks if a security exists
func (h *DBHelper) SecurityExists(ticker string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM securities WHERE trade_code = $1`
	err := h.db.QueryRow(query, ticker).Scan(&count)
	return count > 0, err
}

// GetSecurity returns security by ticker
func (h *DBHelper) GetSecurity(ticker string) (id int64, tradeCode string, err error) {
	query := `SELECT id, trade_code FROM securities WHERE trade_code = $1`
	err = h.db.QueryRow(query, ticker).Scan(&id, &tradeCode)
	return
}

// GetMomentumCount returns number of momentum records
func (h *DBHelper) GetMomentumCount() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM momentum`
	err := h.db.QueryRow(query).Scan(&count)
	return count, err
}

// GetPriceCount returns number of price records
func (h *DBHelper) GetPriceCount() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM raw_prices_1m`
	err := h.db.QueryRow(query).Scan(&count)
	return count, err
}

// GetDealCount returns number of deals (if you have a deals table)
func (h *DBHelper) GetDealCount() (int, error) {
	// This would depend on your deals table structure
	// For now, return 0 as deals are not stored in DB
	return 0, nil
}

// ClearTable truncates a specific table
func (h *DBHelper) ClearTable(tableName string) error {
	query := fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", tableName)
	_, err := h.db.Exec(query)
	return err
}

// WaitForDB waits for database to be ready
func (h *DBHelper) WaitForDB(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for database")
		default:
			if err := h.db.PingContext(ctx); err == nil {
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
}
