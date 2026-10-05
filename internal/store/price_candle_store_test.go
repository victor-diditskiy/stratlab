package store

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

var testTime = time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)

func priceTestTicker(t testing.TB, prefix string) string {
	t.Helper()
	return testFixtureTicker(t, prefix)
}

func priceTestTimeframe(t testing.TB) Timeframe {
	t.Helper()
	return Timeframe("t71_" + testFixturePrefix(t))
}

func priceCandleFixtures(t testing.TB) []PriceCandle {
	t.Helper()
	tickerA, tickerG := priceTestTicker(t, "A"), priceTestTicker(t, "G")
	return []PriceCandle{
		{
			Timeframe: Timeframe1h,
			Ticker:    tickerA,
			Datetime:  testTime,
			Date:      testTime.Format("2006-01-02"),
			Open:      150.0,
			High:      152.0,
			Low:       149.0,
			Close:     151.5,
			Vol:       1000000,
			Liquidity: 151500000,
		},
		{
			Timeframe: Timeframe1h,
			Ticker:    tickerA,
			Datetime:  testTime.Add(1 * time.Hour),
			Date:      testTime.Add(1 * time.Hour).Format("2006-01-02"),
			Open:      151.5,
			High:      153.0,
			Low:       151.0,
			Close:     152.8,
			Vol:       1200000,
			Liquidity: 183360000,
		},
		{
			Timeframe: Timeframe1h,
			Ticker:    tickerA,
			Datetime:  testTime.Add(2 * time.Hour),
			Date:      testTime.Add(2 * time.Hour).Format("2006-01-02"),
			Open:      152.8,
			High:      154.0,
			Low:       152.5,
			Close:     153.5,
			Vol:       1100000,
			Liquidity: 168850000,
		},
		{
			Timeframe: Timeframe1d,
			Ticker:    tickerA,
			Datetime:  testTime.Add(3 * time.Hour),
			Date:      testTime.Format("2006-01-02"),
			Open:      149.0,
			High:      154.0,
			Low:       148.0,
			Close:     153.5,
			Vol:       5000000,
			Liquidity: 767500000,
		},
		{
			Timeframe: Timeframe1h,
			Ticker:    tickerG,
			Datetime:  testTime,
			Date:      testTime.Format("2006-01-02"),
			Open:      140.0,
			High:      142.0,
			Low:       139.0,
			Close:     141.5,
			Vol:       800000,
			Liquidity: 113200000,
		},
	}
}

// setupTestDB creates a test database connection and prepares test data
func setupTestDB(t *testing.T) (*sql.DB, func()) {
	// Skip integration tests in short mode
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Get DSN from environment variable
	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	// Verify connection
	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	tickers := []string{priceTestTicker(t, "A"), priceTestTicker(t, "G"), priceTestTicker(t, "M"), priceTestTicker(t, "I")}
	for _, ticker := range tickers {
		_, err := db.Exec(`
            INSERT INTO securities (id, trade_code, isin, emitent_full_name, list_section, npp, supertype, instrument_type, instrument_category, registry_number, nominal, currency, issue_amount)
            VALUES (nextval('securities_id_seq'), $1, $1, 'Store test fixture', 'MAIN', 1, 'common', 'stock', 'equity', 'TEST', 1, 'USD', 1000000)
        `, ticker)
		require.NoError(t, err, "Failed to insert test security")
	}

	// Cleanup function
	cleanup := func() {
		for _, ticker := range tickers {
			if _, err := db.Exec("DELETE FROM price_candles WHERE ticker = $1", ticker); err != nil {
				t.Errorf("cleanup test candles for %q: %v", ticker, err)
			}
		}
		for i := len(tickers) - 1; i >= 0; i-- {
			if _, err := db.Exec("DELETE FROM securities WHERE trade_code = $1", tickers[i]); err != nil {
				t.Errorf("cleanup test security %q: %v", tickers[i], err)
			}
		}
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	}

	return db, cleanup
}

func countPriceTestRows(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var count int64
	err := db.QueryRow(`SELECT count(*) FROM price_candles WHERE ticker IN ($1, $2, $3, $4)`,
		priceTestTicker(t, "A"), priceTestTicker(t, "G"), priceTestTicker(t, "M"), priceTestTicker(t, "I")).Scan(&count)
	require.NoError(t, err)
	return count
}

// TestAddOne tests adding a single price candle
func TestAddOne(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	testCandle := PriceCandle{
		Timeframe: Timeframe1h,
		Ticker:    priceTestTicker(t, "M"),
		Datetime:  testTime,
		Date:      testTime.Format("2006-01-02"),
		Open:      100.0,
		High:      105.0,
		Low:       99.0,
		Close:     102.5,
		Vol:       500000,
		Liquidity: 51250000,
	}

	// Test adding candle
	err := store.AddOne(ctx, &testCandle)
	assert.NoError(t, err)
	assert.NotZero(t, testCandle.ID)

	// Verify candle was inserted
	inserted, err := store.GetByID(ctx, testCandle.ID)
	assert.NoError(t, err)
	assert.NotNil(t, inserted)
	assert.Equal(t, testCandle.Ticker, inserted.Ticker)
	assert.Equal(t, testCandle.Close, inserted.Close)
	assert.Equal(t, testCandle.Timeframe, inserted.Timeframe)
}

// TestAddOneWithNonExistentTicker tests foreign key constraint
func TestAddOneWithNonExistentTicker(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	testCandle := PriceCandle{
		Timeframe: Timeframe1h,
		Ticker:    priceTestTicker(t, "N"),
		Datetime:  testTime,
		Date:      testTime.Format("2006-01-02"),
		Open:      100.0,
		High:      105.0,
		Low:       99.0,
		Close:     102.5,
		Vol:       500000,
		Liquidity: 51250000,
	}

	// Test adding candle with non-existent ticker should fail
	err := store.AddOne(ctx, &testCandle)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "foreign key")
}

// TestAddBatch tests adding multiple price candles in batch
func TestAddBatch(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Test adding batch
	err := store.AddBatch(ctx, priceCandleFixtures(t))
	assert.NoError(t, err)

	// Verify all candles were inserted
	count := countPriceTestRows(t, db)
	assert.Equal(t, int64(len(priceCandleFixtures(t))), count)

	// Verify each candle
	for _, expected := range priceCandleFixtures(t) {
		filter := PriceCandleFilter{
			Ticker:    &expected.Ticker,
			Timeframe: &expected.Timeframe,
		}
		candles, err := store.FindBy(ctx, filter)
		assert.NoError(t, err)
		assert.NotEmpty(t, candles)

		// Find matching candle by datetime
		found := false
		for _, actual := range candles {
			if actual.Datetime.Equal(expected.Datetime) {
				found = true
				assert.Equal(t, expected.Open, actual.Open)
				assert.Equal(t, expected.High, actual.High)
				assert.Equal(t, expected.Low, actual.Low)
				assert.Equal(t, expected.Close, actual.Close)
				assert.Equal(t, expected.Vol, actual.Vol)
				assert.Equal(t, expected.Liquidity, actual.Liquidity)
				break
			}
		}
		assert.True(t, found, "Candle not found for ticker %s at time %v", expected.Ticker, expected.Datetime)
	}
}

// TestAddBatchWithInvalidTicker tests batch insert with invalid ticker
func TestAddBatchWithInvalidTicker(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	invalidCandles := []PriceCandle{
		{
			Timeframe: Timeframe1h,
			Ticker:    priceTestTicker(t, "X"),
			Datetime:  testTime,
			Date:      testTime.Format("2006-01-02"),
			Open:      100.0,
			High:      105.0,
			Low:       99.0,
			Close:     102.5,
			Vol:       500000,
			Liquidity: 51250000,
		},
	}

	// Test adding batch with invalid ticker should fail
	err := store.AddBatch(ctx, invalidCandles)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "foreign key")
}

// TestAddBatchEmpty tests adding empty batch
func TestAddBatchEmpty(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	err := store.AddBatch(ctx, []PriceCandle{})
	assert.NoError(t, err)

	ticker := priceTestTicker(t, "A")
	count, err := store.CountBy(ctx, PriceCandleFilter{Ticker: &ticker})
	assert.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

// TestFindBy tests finding candles with various filters
func TestFindBy(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Insert test data
	err := store.AddBatch(ctx, priceCandleFixtures(t))
	require.NoError(t, err)

	tests := []struct {
		name     string
		filter   PriceCandleFilter
		expected int
		validate func(t *testing.T, candles []PriceCandle)
	}{
		{
			name: "Find by ticker",
			filter: PriceCandleFilter{
				Ticker: stringPtr(priceTestTicker(t, "A")),
			},
			expected: 4, // 3 from 1h + 1 from 1d
			validate: func(t *testing.T, candles []PriceCandle) {
				for _, c := range candles {
					assert.Equal(t, priceTestTicker(t, "A"), c.Ticker)
				}
			},
		},
		{
			name: "Find by timeframe within owned ticker",
			filter: PriceCandleFilter{
				Ticker:    stringPtr(priceTestTicker(t, "A")),
				Timeframe: timeframePtr(Timeframe1h),
			},
			expected: 3,
			validate: func(t *testing.T, candles []PriceCandle) {
				for _, c := range candles {
					assert.Equal(t, Timeframe1h, c.Timeframe)
				}
			},
		},
		{
			name: "Find by ticker and timeframe",
			filter: PriceCandleFilter{
				Ticker:    stringPtr(priceTestTicker(t, "A")),
				Timeframe: timeframePtr(Timeframe1h),
			},
			expected: 3,
			validate: func(t *testing.T, candles []PriceCandle) {
				for _, c := range candles {
					assert.Equal(t, priceTestTicker(t, "A"), c.Ticker)
					assert.Equal(t, Timeframe1h, c.Timeframe)
				}
			},
		},
		{
			name: "Find by date range within owned ticker",
			filter: PriceCandleFilter{
				Ticker:   stringPtr(priceTestTicker(t, "A")),
				FromDate: &testTime,
				ToDate:   timePtr(testTime.Add(2 * time.Hour)),
			},
			expected: 4,
			validate: func(t *testing.T, candles []PriceCandle) {
				for _, c := range candles {
					assert.Equal(t, testTime.Format("2006-01-02"), c.Date)
				}
			},
		},
		{
			name: "Find by datetime range within owned ticker",
			filter: PriceCandleFilter{
				Ticker:       stringPtr(priceTestTicker(t, "A")),
				FromDatetime: &testTime,
				ToDatetime:   timePtr(testTime.Add(1 * time.Hour)),
			},
			expected: 2,
			validate: func(t *testing.T, candles []PriceCandle) {
				for _, c := range candles {
					assert.True(t, c.Datetime.After(testTime.Add(-1*time.Second)))
					assert.True(t, c.Datetime.Before(testTime.Add(1*time.Hour+1*time.Second)))
				}
			},
		},
		{
			name: "Find with limit",
			filter: PriceCandleFilter{
				Ticker: stringPtr(priceTestTicker(t, "A")),
				Limit:  2,
			},
			expected: 2,
		},
		{
			name: "Find with offset",
			filter: PriceCandleFilter{
				Ticker: stringPtr(priceTestTicker(t, "A")),
				Offset: 2,
				Limit:  10,
			},
			expected: 2, // 4 total - 2 offset = 2 remaining
		},
		{
			name: "Find with order by",
			filter: PriceCandleFilter{
				Ticker:  stringPtr(priceTestTicker(t, "A")),
				OrderBy: "datetime ASC",
			},
			expected: 4,
			validate: func(t *testing.T, candles []PriceCandle) {
				for i := 1; i < len(candles); i++ {
					assert.True(t, candles[i-1].Datetime.Before(candles[i].Datetime) ||
						candles[i-1].Datetime.Equal(candles[i].Datetime))
				}
			},
		},
		{
			name: "Find with no results",
			filter: PriceCandleFilter{
				Ticker: stringPtr(priceTestTicker(t, "N")),
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candles, err := store.FindBy(ctx, tt.filter)
			assert.NoError(t, err)
			assert.Len(t, candles, tt.expected)

			if tt.validate != nil {
				tt.validate(t, candles)
			}
		})
	}
}

// TestCountBy tests counting candles with various filters
func TestCountBy(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Insert test data
	err := store.AddBatch(ctx, priceCandleFixtures(t))
	require.NoError(t, err)

	tests := []struct {
		name     string
		filter   PriceCandleFilter
		expected int64
	}{
		{
			name:     "Count all includes owned candles",
			filter:   PriceCandleFilter{},
			expected: 5,
		},
		{
			name: "Count by ticker",
			filter: PriceCandleFilter{
				Ticker: stringPtr(priceTestTicker(t, "A")),
			},
			expected: 4,
		},
		{
			name: "Count by timeframe within owned ticker",
			filter: PriceCandleFilter{
				Ticker:    stringPtr(priceTestTicker(t, "A")),
				Timeframe: timeframePtr(Timeframe1h),
			},
			expected: 3,
		},
		{
			name: "Count by ticker and timeframe",
			filter: PriceCandleFilter{
				Ticker:    stringPtr(priceTestTicker(t, "A")),
				Timeframe: timeframePtr(Timeframe1h),
			},
			expected: 3,
		},
		{
			name: "Count by date range within owned ticker",
			filter: PriceCandleFilter{
				Ticker:   stringPtr(priceTestTicker(t, "A")),
				FromDate: &testTime,
				ToDate:   timePtr(testTime.Add(2 * time.Hour)),
			},
			expected: 4,
		},
		{
			name: "Count with no results",
			filter: PriceCandleFilter{
				Ticker: stringPtr(priceTestTicker(t, "N")),
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			count, err := store.CountBy(ctx, tt.filter)
			assert.NoError(t, err)
			if tt.filter.Ticker == nil && tt.filter.Timeframe == nil && tt.filter.FromDate == nil && tt.filter.ToDate == nil {
				assert.GreaterOrEqual(t, count, tt.expected, "global count includes all test-owned rows")
			} else {
				assert.Equal(t, tt.expected, count)
			}
		})
	}
}

// TestGetByID tests retrieving a candle by ID
func TestGetByID(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Insert test data
	testCandle := priceCandleFixtures(t)[0]
	err := store.AddOne(ctx, &testCandle)
	require.NoError(t, err)
	require.NotZero(t, testCandle.ID)

	// Test get existing candle
	found, err := store.GetByID(ctx, testCandle.ID)
	assert.NoError(t, err)
	assert.NotNil(t, found)
	assert.Equal(t, testCandle.ID, found.ID)
	assert.Equal(t, testCandle.Ticker, found.Ticker)
	assert.Equal(t, testCandle.Timeframe, found.Timeframe)
	assert.Equal(t, testCandle.Open, found.Open)
	assert.Equal(t, testCandle.High, found.High)
	assert.Equal(t, testCandle.Low, found.Low)
	assert.Equal(t, testCandle.Close, found.Close)
	assert.Equal(t, testCandle.Vol, found.Vol)
	assert.Equal(t, testCandle.Liquidity, found.Liquidity)
	assert.True(t, testCandle.Datetime.Equal(found.Datetime))

	// Test get non-existent candle
	notFound, err := store.GetByID(ctx, 99999)
	assert.NoError(t, err)
	assert.Nil(t, notFound)
}

// TestDeleteByFilter tests deleting candles by filter
func TestDeleteByFilter(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Insert test data
	err := store.AddBatch(ctx, priceCandleFixtures(t))
	require.NoError(t, err)

	// Verify initial count
	initialCount := countPriceTestRows(t, db)
	require.Equal(t, int64(5), initialCount)

	tests := []struct {
		name        string
		filter      PriceCandleFilter
		expectedDel int64
		expectedRem int64
	}{
		{
			name: "Delete by ticker",
			filter: PriceCandleFilter{
				Ticker: stringPtr(priceTestTicker(t, "A")),
			},
			expectedDel: 4,
			expectedRem: 1,
		},
		{
			name: "Delete by timeframe",
			filter: PriceCandleFilter{
				Timeframe: timeframePtr(Timeframe1h),
			},
			expectedDel: 4,
			expectedRem: 1,
		},
		{
			name: "Delete by date range within one owned ticker",
			filter: PriceCandleFilter{
				Ticker:   stringPtr(priceTestTicker(t, "A")),
				FromDate: &testTime,
				ToDate:   timePtr(testTime),
			},
			expectedDel: 4,
			expectedRem: 1,
		},
		{
			name: "Delete with no matches",
			filter: PriceCandleFilter{
				Ticker: stringPtr(priceTestTicker(t, "N")),
			},
			expectedDel: 0,
			expectedRem: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset data for each test
			_, err := db.Exec("DELETE FROM price_candles WHERE ticker IN ($1, $2, $3, $4)",
				priceTestTicker(t, "A"), priceTestTicker(t, "G"), priceTestTicker(t, "M"), priceTestTicker(t, "I"))
			require.NoError(t, err)

			err = store.AddBatch(ctx, priceCandleFixtures(t))
			require.NoError(t, err)

			// Perform deletion
			deleted, err := store.DeleteByFilter(ctx, tt.filter)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedDel, deleted)

			// Verify remaining count
			remaining := countPriceTestRows(t, db)
			assert.Equal(t, tt.expectedRem, remaining)
		})
	}
}

// TestConcurrentOperations tests concurrent access to the store
func TestConcurrentOperations(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Test concurrent batch inserts
	const numGoroutines = 10
	const candlesPerGoroutine = 10

	errChan := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(goroutineID int) {
			candles := make([]PriceCandle, candlesPerGoroutine)
			baseTime := time.Now()

			for j := 0; j < candlesPerGoroutine; j++ {
				// Create unique datetime for each candle using goroutine ID and index
				uniqueDatetime := baseTime.Add(time.Duration(goroutineID*candlesPerGoroutine+j) * time.Second)

				candles[j] = PriceCandle{
					Timeframe: Timeframe1m,
					Ticker:    priceTestTicker(t, "M"), // Use existing ticker
					Datetime:  uniqueDatetime,
					Date:      uniqueDatetime.Format("2006-01-02"),
					Open:      float64(j),
					High:      float64(j + 1),
					Low:       float64(j - 1),
					Close:     float64(j),
					Vol:       int64(j * 1000),
					Liquidity: float64(j * 1000),
				}
			}
			errChan <- store.AddBatch(ctx, candles)
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < numGoroutines; i++ {
		err := <-errChan
		assert.NoError(t, err)
	}

	// Verify total count
	total := countPriceTestRows(t, db)
	expectedTotal := int64(numGoroutines * candlesPerGoroutine)
	assert.Equal(t, expectedTotal, total, "Expected %d candles, got %d", expectedTotal, total)
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func timeframePtr(t Timeframe) *Timeframe {
	return &t
}

func timePtr(t time.Time) *time.Time {
	return &t
}

// TestGetUniqueDatesFromPriceCandles_HappyPath tests getting unique dates from price_candles
func TestGetUniqueDatesFromPriceCandles_HappyPath(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Insert test candles with different dates
	testTimeframe := priceTestTimeframe(t)
	candles := []PriceCandle{
		{
			Timeframe: testTimeframe,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      150.0,
			High:      152.0,
			Low:       149.0,
			Close:     151.5,
			Vol:       1000000,
			Liquidity: 151500000,
		},
		{
			Timeframe: testTimeframe,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 15, 11, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      151.5,
			High:      153.0,
			Low:       151.0,
			Close:     152.5,
			Vol:       1100000,
			Liquidity: 167750000,
		},
		{
			Timeframe: testTimeframe,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 16, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-16",
			Open:      152.5,
			High:      154.0,
			Low:       152.0,
			Close:     153.5,
			Vol:       1200000,
			Liquidity: 184200000,
		},
		{
			Timeframe: Timeframe1h, // Different timeframe
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 17, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-17",
			Open:      153.5,
			High:      155.0,
			Low:       153.0,
			Close:     154.5,
			Vol:       1300000,
			Liquidity: 200850000,
		},
	}

	err := store.AddBatch(ctx, candles)
	require.NoError(t, err)

	// Get unique dates for 1m timeframe
	dates, err := store.GetUniqueDatesFromPriceCandles(ctx, testTimeframe)
	assert.NoError(t, err)
	assert.Len(t, dates, 2)

	// Verify dates are sorted
	if len(dates) >= 2 {
		assert.True(t, dates[0].Before(dates[1]) || dates[0].Equal(dates[1]))
	}
}

// TestGetUniqueDatesFromPriceCandles_NoRowsForOwnedTimeframe scopes the global query to a unique timeframe.
func TestGetUniqueDatesFromPriceCandles_NoRowsForOwnedTimeframe(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	dates, err := store.GetUniqueDatesFromPriceCandles(ctx, priceTestTimeframe(t))
	assert.NoError(t, err)
	assert.Empty(t, dates)
}

// TestGetUniqueDatesFromPriceCandles_NoMatchingTimeframe tests when no candles match the timeframe
func TestGetUniqueDatesFromPriceCandles_NoMatchingTimeframe(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Insert candles with different timeframe
	candles := []PriceCandle{
		{
			Timeframe: Timeframe1h,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      150.0,
			High:      152.0,
			Low:       149.0,
			Close:     151.5,
			Vol:       1000000,
			Liquidity: 151500000,
		},
	}

	err := store.AddBatch(ctx, candles)
	require.NoError(t, err)

	// Try to get dates for different timeframe
	dates, err := store.GetUniqueDatesFromPriceCandles(ctx, priceTestTimeframe(t))
	assert.NoError(t, err)
	assert.Empty(t, dates)
}

// TestGetUniqueDatesFromPriceCandles_SingleDate tests when all candles are on the same date
func TestGetUniqueDatesFromPriceCandles_SingleDate(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Use a test-owned timeframe so the global query is isolated to this fixture.
	testTimeframe := priceTestTimeframe(t)
	// Insert multiple candles on the same date
	candles := []PriceCandle{
		{
			Timeframe: testTimeframe,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 15, 9, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      150.0,
			High:      152.0,
			Low:       149.0,
			Close:     151.5,
			Vol:       1000000,
			Liquidity: 151500000,
		},
		{
			Timeframe: testTimeframe,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      151.5,
			High:      153.0,
			Low:       151.0,
			Close:     152.5,
			Vol:       1100000,
			Liquidity: 167750000,
		},
		{
			Timeframe: testTimeframe,
			Ticker:    priceTestTicker(t, "G"),
			Datetime:  time.Date(2024, 1, 15, 11, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      140.0,
			High:      142.0,
			Low:       139.0,
			Close:     141.5,
			Vol:       800000,
			Liquidity: 113200000,
		},
	}

	err := store.AddBatch(ctx, candles)
	require.NoError(t, err)

	// Get unique dates - should be only one
	dates, err := store.GetUniqueDatesFromPriceCandles(ctx, testTimeframe)
	assert.NoError(t, err)
	assert.Len(t, dates, 1)
}

// TestGetUniqueDatesFromPriceCandlesByTicker_HappyPath tests getting unique dates filtered by ticker
func TestGetUniqueDatesFromPriceCandlesByTicker_HappyPath(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Insert test candles for two different tickers
	candles := []PriceCandle{
		{
			Timeframe: Timeframe1m,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      150.0,
			High:      152.0,
			Low:       149.0,
			Close:     151.5,
			Vol:       1000000,
			Liquidity: 151500000,
		},
		{
			Timeframe: Timeframe1m,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 16, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-16",
			Open:      151.5,
			High:      153.0,
			Low:       151.0,
			Close:     152.5,
			Vol:       1100000,
			Liquidity: 167750000,
		},
		{
			Timeframe: Timeframe1m,
			Ticker:    priceTestTicker(t, "G"),
			Datetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      140.0,
			High:      142.0,
			Low:       139.0,
			Close:     141.5,
			Vol:       900000,
			Liquidity: 127350000,
		},
	}

	err := store.AddBatch(ctx, candles)
	require.NoError(t, err)

	// Get unique dates for AAPL - should return 2 dates
	datesAAPL, err := store.GetUniqueDatesFromPriceCandlesByTicker(ctx, priceTestTicker(t, "A"), Timeframe1m)
	assert.NoError(t, err)
	assert.Len(t, datesAAPL, 2)

	// Get unique dates for GOOGL - should return 1 date
	datesGOOGL, err := store.GetUniqueDatesFromPriceCandlesByTicker(ctx, priceTestTicker(t, "G"), Timeframe1m)
	assert.NoError(t, err)
	assert.Len(t, datesGOOGL, 1)

	// Verify dates are sorted
	if len(datesAAPL) >= 2 {
		assert.True(t, datesAAPL[0].Before(datesAAPL[1]) || datesAAPL[0].Equal(datesAAPL[1]))
	}
}

// TestGetUniqueDatesFromPriceCandlesByTicker_EmptyTable tests when price_candles is empty
func TestGetUniqueDatesFromPriceCandlesByTicker_EmptyTable(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Get unique dates for non-existent ticker - should return empty slice
	dates, err := store.GetUniqueDatesFromPriceCandlesByTicker(ctx, priceTestTicker(t, "A"), Timeframe1m)
	assert.NoError(t, err)
	assert.Len(t, dates, 0)
}

// TestGetUniqueDatesFromPriceCandlesByTicker_NoMatchingTicker tests when no candles match the ticker
func TestGetUniqueDatesFromPriceCandlesByTicker_NoMatchingTicker(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Insert candles for AAPL
	candles := []PriceCandle{
		{
			Timeframe: Timeframe1m,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      150.0,
			High:      152.0,
			Low:       149.0,
			Close:     151.5,
			Vol:       1000000,
			Liquidity: 151500000,
		},
	}

	err := store.AddBatch(ctx, candles)
	require.NoError(t, err)

	// Get unique dates for non-existent ticker - should return empty slice
	dates, err := store.GetUniqueDatesFromPriceCandlesByTicker(ctx, priceTestTicker(t, "T"), Timeframe1m)
	assert.NoError(t, err)
	assert.Len(t, dates, 0)
}

// TestGetUniqueDatesFromPriceCandlesByTicker_DifferentTimeframe tests filtering by both ticker and timeframe
func TestGetUniqueDatesFromPriceCandlesByTicker_DifferentTimeframe(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	store := NewPriceCandleStore(db)
	ctx := context.Background()

	// Insert candles with different timeframes
	candles := []PriceCandle{
		{
			Timeframe: Timeframe1m,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      150.0,
			High:      152.0,
			Low:       149.0,
			Close:     151.5,
			Vol:       1000000,
			Liquidity: 151500000,
		},
		{
			Timeframe: Timeframe1h,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-15",
			Open:      150.0,
			High:      152.0,
			Low:       149.0,
			Close:     151.5,
			Vol:       1000000,
			Liquidity: 151500000,
		},
		{
			Timeframe: Timeframe1m,
			Ticker:    priceTestTicker(t, "A"),
			Datetime:  time.Date(2024, 1, 16, 10, 0, 0, 0, time.UTC),
			Date:      "2024-01-16",
			Open:      151.5,
			High:      153.0,
			Low:       151.0,
			Close:     152.5,
			Vol:       1100000,
			Liquidity: 167750000,
		},
	}

	err := store.AddBatch(ctx, candles)
	require.NoError(t, err)

	// Get unique dates for 1m timeframe - should return 2 dates
	dates1m, err := store.GetUniqueDatesFromPriceCandlesByTicker(ctx, priceTestTicker(t, "A"), Timeframe1m)
	assert.NoError(t, err)
	assert.Len(t, dates1m, 2)

	// Get unique dates for 1h timeframe - should return 1 date
	dates1h, err := store.GetUniqueDatesFromPriceCandlesByTicker(ctx, priceTestTicker(t, "A"), Timeframe1h)
	assert.NoError(t, err)
	assert.Len(t, dates1h, 1)
}
