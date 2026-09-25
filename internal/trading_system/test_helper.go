package trading_system

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

var (
	testDB *sql.DB
)

// SetupTestDB initializes test database connection and schema
func SetupTestDB() (*sql.DB, error) {
	// Get database connection from environment or use default
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		panic("no TEST_DATABASE_URL env found")
	}
	// КРИТИЧНО: SetupTestDB может TRUNCATE-ить таблицы — запрещено на основной БД shares_analyzer / не *_test.
	if dbName, err := url.Parse(dbURL); err == nil {
		if name := strings.TrimPrefix(dbName.Path, "/"); name == "shares_analyzer" || (name != "" && !strings.HasSuffix(name, "_test")) {
			panic(fmt.Sprintf("критично: тестовая БД не может быть %q (только *_test)", name))
		}
	}

	// Connect to database
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Create schema if not exists
	if err := createSchema(db); err != nil {
		return nil, fmt.Errorf("failed to create schema: %w", err)
	}

	// Clean existing data before tests
	if err := truncateAllTables(db); err != nil {
		return nil, fmt.Errorf("failed to truncate tables: %w", err)
	}

	log.Println("Test database setup completed successfully")
	return db, nil
}

// createSchema creates all necessary tables if they don't exist
func createSchema(db *sql.DB) error {
	// Create securities table
	securitiesTable := `
		CREATE TABLE IF NOT EXISTS securities (
			id BIGSERIAL PRIMARY KEY,
			supertype VARCHAR(50) NOT NULL DEFAULT 'stock',
			instrument_type VARCHAR(50) NOT NULL DEFAULT 'common',
			trade_code VARCHAR(50) UNIQUE NOT NULL,
			emitent_full_name VARCHAR(255),
			last_day_of_appeal TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`

	if _, err := db.Exec(securitiesTable); err != nil {
		return fmt.Errorf("failed to create securities table: %w", err)
	}

	// Create raw_prices_1m table
	pricesTable := `
		CREATE TABLE IF NOT EXISTS raw_prices_1m (
			id BIGSERIAL PRIMARY KEY,
			ticker VARCHAR(50) NOT NULL,
			datetime TIMESTAMP NOT NULL,
			open DECIMAL(10,2) NOT NULL,
			high DECIMAL(10,2) NOT NULL,
			low DECIMAL(10,2) NOT NULL,
			close DECIMAL(10,2) NOT NULL,
			vol BIGINT DEFAULT 0,
			liquidity DECIMAL(20,2) DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(ticker, datetime)
		)
	`

	if _, err := db.Exec(pricesTable); err != nil {
		return fmt.Errorf("failed to create raw_prices_1m table: %w", err)
	}

	// Create indexes for prices table
	priceIndexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_prices_ticker ON raw_prices_1m(ticker)",
		"CREATE INDEX IF NOT EXISTS idx_prices_datetime ON raw_prices_1m(datetime)",
		"CREATE INDEX IF NOT EXISTS idx_prices_ticker_datetime ON raw_prices_1m(ticker, datetime)",
	}

	for _, idx := range priceIndexes {
		if _, err := db.Exec(idx); err != nil {
			return fmt.Errorf("failed to create price index: %w", err)
		}
	}

	// Create momentum table
	momentumTable := `
		CREATE TABLE IF NOT EXISTS momentum (
			ticker VARCHAR(50) NOT NULL,
			datetime DATE NOT NULL,
			"5/50" DECIMAL(10,4),
			"10/100" DECIMAL(10,4),
			"20/200" DECIMAL(10,4),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (ticker, datetime)
		)
	`

	if _, err := db.Exec(momentumTable); err != nil {
		return fmt.Errorf("failed to create momentum table: %w", err)
	}

	// Create indexes for momentum table
	momentumIndexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_momentum_ticker ON momentum(ticker)",
		"CREATE INDEX IF NOT EXISTS idx_momentum_datetime ON momentum(datetime)",
	}

	for _, idx := range momentumIndexes {
		if _, err := db.Exec(idx); err != nil {
			return fmt.Errorf("failed to create momentum index: %w", err)
		}
	}

	log.Println("Database schema created successfully")
	return nil
}

// truncateAllTables truncates all test tables
func truncateAllTables(db *sql.DB) error {
	// Order matters due to foreign key constraints
	tables := []string{"momentum", "raw_prices_1m", "securities"}

	for _, table := range tables {
		query := fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table)
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("failed to truncate table %s: %w", table, err)
		}
	}

	log.Println("All tables truncated")
	return nil
}

// CleanupTestDB performs cleanup after tests
func CleanupTestDB(db *sql.DB) error {
	if db == nil {
		return nil
	}

	// Truncate all tables
	if err := truncateAllTables(db); err != nil {
		return fmt.Errorf("failed to truncate tables during cleanup: %w", err)
	}

	// Close database connection
	if err := db.Close(); err != nil {
		return fmt.Errorf("failed to close database connection: %w", err)
	}

	log.Println("Test database cleanup completed successfully")
	return nil
}

// GetTestDB returns the test database connection
func GetTestDB() *sql.DB {
	return testDB
}
