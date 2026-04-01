package trading_system

import (
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"sort"
	"time"
)

// TickerMomentum represents a ticker with its momentum value for sorting
type TickerMomentum struct {
	Ticker   string
	Momentum float64
}

// MomentumTS implements the TradingSystem interface
type MomentumTS struct {
	name         TradingSystemName
	momentumRepo store.MomentumRepository
	priceStore   store.RawPrice1MStore
	dealFactory  deals.DealFactory
}

// NewMomentumTS creates a new momentum trading system
func NewMomentumTS(momentumRepo store.MomentumRepository, priceStore store.RawPrice1MStore) *MomentumTS {
	return &MomentumTS{
		name:         MomentumSystem,
		momentumRepo: momentumRepo,
		priceStore:   priceStore,
		dealFactory:  deals.NewFactory(),
	}
}

// Name returns the trading system name
func (mts *MomentumTS) Name() TradingSystemName {
	return mts.name
}

// Execute implements the TradingSystem interface
func (mts *MomentumTS) Execute(ctx context.Context, tickers []string, from, to time.Time, config *TradingConfig) ([]*deals.Deal, error) {
	// Validate config
	if config == nil {
		return nil, fmt.Errorf("trading config is nil")
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid trading config: %w", err)
	}

	// Configure deal factory with commission settings
	mts.configureDealFactory(config)

	// Get rebalance dates based on the date range and interval
	rebalanceDates := mts.getRebalanceDates(from, to, config.RebalanceInterval)

	allDeals := make([]*deals.Deal, 0)

	// Process each rebalance date
	for _, rebalanceDate := range rebalanceDates {
		// Get top momentum stocks for the start of interval
		topTickers, err := mts.GetTopMomentumStocks(ctx, rebalanceDate, config)
		if err != nil {
			fmt.Printf("Warning: Could not get top momentum stocks for %s: %v\n", rebalanceDate.Format("2006-01-02"), err)
			continue
		}

		if len(topTickers) == 0 {
			continue
		}

		// Calculate exit date for this rebalance period
		exitDate := mts.getExitDate(rebalanceDate, config.RebalanceInterval, to)

		// Create deals for top tickers
		for _, ticker := range topTickers {
			// Get entry price
			entryPrice, err := mts.getEntryPrice(ctx, ticker, rebalanceDate)
			if err != nil {
				fmt.Printf("Warning: Could not get entry price for %s: %v\n", ticker, err)
				continue
			}

			// Get exit price (with fallback to previous days if not found)
			exitPrice, err := mts.getExitPrice(ctx, ticker, exitDate, entryPrice.Datetime)
			if err != nil {
				fmt.Printf("Warning: Could not get exit price for %s: %v\n", ticker, err)
				continue
			}

			// Get price history for MFE/MAE calculation
			priceHistory, err := mts.getPriceHistoryForPeriod(ctx, ticker, entryPrice.Datetime, exitPrice.Datetime)
			if err != nil {
				fmt.Printf("Warning: Could not get price history for %s: %v\n", ticker, err)
				continue
			}

			// Create deal (MFE and MAE will be calculated by MakeDeal using price history)
			deal, err := mts.dealFactory.
				WithInPrice(entryPrice.Datetime, entryPrice.Close).
				WithOutPrice(exitPrice.Datetime, exitPrice.Close).
				WithSize(config.Size).
				WithPositionPrices(priceHistory).
				MakeDeal(ticker, config.DealType)

			if err != nil {
				fmt.Printf("Warning: Failed to create deal for %s: %v\n", ticker, err)
				continue
			}

			allDeals = append(allDeals, deal)
		}
	}

	// Sort deals by date
	sort.Slice(allDeals, func(i, j int) bool {
		return allDeals[i].InDate.Before(allDeals[j].InDate)
	})

	return allDeals, nil
}

// configureDealFactory sets up the deal factory with commission settings
func (mts *MomentumTS) configureDealFactory(config *TradingConfig) {
	mts.dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		mts.dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
	if config.CommissionRate != nil {
		mts.dealFactory.WithRelatedCommission(*config.CommissionRate)
	}
}

// getRebalanceDates returns a list of rebalance dates between from and to dates
func (mts *MomentumTS) getRebalanceDates(from, to time.Time, interval time.Duration) []time.Time {
	var dates []time.Time

	current := from
	for current.Before(to) || current.Equal(to) {
		dates = append(dates, current)
		current = current.Add(interval)
	}

	return dates
}

// getExitDate returns the exit date for a given entry date
func (mts *MomentumTS) getExitDate(entryDate time.Time, interval time.Duration, maxDate time.Time) time.Time {
	exitDate := entryDate.Add(interval)
	if exitDate.After(maxDate) {
		return maxDate
	}
	return exitDate
}

// getEntryPrice gets the entry price for a ticker at a specific date using GetPricesByFilter
func (mts *MomentumTS) getEntryPrice(ctx context.Context, ticker string, entryDate time.Time) (*store.Price1m, error) {
	filter := store.NewPriceFilter().
		WithTicker(ticker).
		WithDateRange(entryDate, entryDate).
		WithPagination(1, 0)

	prices, err := mts.priceStore.GetPricesByFilter(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get entry price for %s at %v: %w", ticker, entryDate, err)
	}

	if len(prices) == 0 {
		return nil, fmt.Errorf("no price found for %s on %v", ticker, entryDate)
	}

	return prices[0], nil
}

// getExitPrice gets the exit price for a ticker at a specific date with fallback using GetPricesByFilter
func (mts *MomentumTS) getExitPrice(ctx context.Context, ticker string, exitDate, entryDate time.Time) (*store.Price1m, error) {
	// Try to get price at exit date
	filter := store.NewPriceFilter().
		WithTicker(ticker).
		WithDateRange(exitDate, exitDate).
		WithPagination(1, 0)

	prices, err := mts.priceStore.GetPricesByFilter(ctx, filter)
	if err == nil && len(prices) > 0 {
		return prices[0], nil
	}

	// If no price found, iterate backwards up to 5 days
	for i := 1; i <= 5; i++ {
		previousDate := exitDate.AddDate(0, 0, -i)

		// Don't go before entry date
		if previousDate.Before(entryDate) {
			break
		}

		filter = store.NewPriceFilter().
			WithTicker(ticker).
			WithDateRange(previousDate, previousDate).
			WithPagination(1, 0)

		prices, err = mts.priceStore.GetPricesByFilter(ctx, filter)
		if err == nil && len(prices) > 0 {
			fmt.Printf("Info: Using price from %s instead of %s for exit of %s\n",
				previousDate.Format("2006-01-02"), exitDate.Format("2006-01-02"), ticker)
			return prices[0], nil
		}
	}

	return nil, fmt.Errorf("no exit price found for %s between %v and %v", ticker, entryDate, exitDate)
}

// getPriceHistoryForPeriod gets all prices between entry and exit dates returning []*store.Price1m
func (mts *MomentumTS) getPriceHistoryForPeriod(ctx context.Context, ticker string, entryDate, exitDate time.Time) ([]*store.Price1m, error) {
	prices, err := mts.priceStore.GetPricesInRange(ctx, ticker, entryDate, exitDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get price history for %s: %w", ticker, err)
	}

	return prices, nil
}

// GetTopMomentumStocks returns the top N stocks by momentum for the start date
func (mts *MomentumTS) GetTopMomentumStocks(ctx context.Context, date time.Time, config *TradingConfig) ([]string, error) {
	if config == nil {
		return nil, fmt.Errorf("trading config is nil")
	}

	var allMomentums []*store.Momentum
	var err error

	// Try to get momentum data for the specific start date
	filter := store.NewMomentumFilter().
		WithDateRange(date, date)

	allMomentums, err = mts.momentumRepo.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get momentum data for %s: %w", date.Format("2006-01-02"), err)
	}

	// If no data on exact date, iterate over next dates up to 5 days
	if len(allMomentums) == 0 {
		for i := 1; i <= 5; i++ {
			nextDate := date.AddDate(0, 0, i)
			filter = store.NewMomentumFilter().
				WithDateRange(nextDate, nextDate)

			allMomentums, err = mts.momentumRepo.Find(ctx, filter)
			if err != nil {
				continue
			}

			if len(allMomentums) > 0 {
				fmt.Printf("Info: No momentum data on %s, using data from %s\n",
					date.Format("2006-01-02"), nextDate.Format("2006-01-02"))
				break
			}
		}
	}

	if len(allMomentums) == 0 {
		return []string{}, nil
	}

	// Build map of ticker to momentum value
	tickerMomentumMap := mts.buildTickerMomentumMap(allMomentums, config)

	if len(tickerMomentumMap) == 0 {
		return []string{}, nil
	}

	// Convert map to slice for sorting
	tickerMomentums := make([]TickerMomentum, 0, len(tickerMomentumMap))
	for ticker, momentum := range tickerMomentumMap {
		tickerMomentums = append(tickerMomentums, TickerMomentum{
			Ticker:   ticker,
			Momentum: momentum,
		})
	}

	// Sort by momentum descending
	sort.Slice(tickerMomentums, func(i, j int) bool {
		return tickerMomentums[i].Momentum > tickerMomentums[j].Momentum
	})

	// Get top N
	topTickerMomentums := tickerMomentums
	if config.TopN > 0 && config.TopN < len(topTickerMomentums) {
		topTickerMomentums = tickerMomentums[:config.TopN]
	}

	// Extract tickers
	tickers := make([]string, len(topTickerMomentums))
	for i, tm := range topTickerMomentums {
		tickers[i] = tm.Ticker
	}

	return tickers, nil
}

// buildTickerMomentumMap creates a map of ticker to momentum value from momentum records
func (mts *MomentumTS) buildTickerMomentumMap(momentums []*store.Momentum, config *TradingConfig) map[string]float64 {
	tickerMap := make(map[string]float64)

	for _, momentum := range momentums {
		var value *float64

		// Get the momentum value based on configured ratio
		switch config.MomentumRatio {
		case Ratio5_50:
			value = momentum.Ratio5_50
		case Ratio10_100:
			value = momentum.Ratio10_100
		case Ratio20_200:
			value = momentum.Ratio20_200
		default:
			value = momentum.Ratio20_200
		}

		// Check if value exists and meets thresholds
		if value != nil {
			momentumValue := *value

			// Check if momentum meets entry criteria
			if momentumValue >= config.MinMomentumValue {
				if config.MaxMomentumValue == nil || momentumValue <= *config.MaxMomentumValue {
					// If ticker appears multiple times, take the latest value
					if existing, exists := tickerMap[momentum.Ticker]; !exists || momentumValue > existing {
						tickerMap[momentum.Ticker] = momentumValue
					}
				}
			}
		}
	}

	return tickerMap
}

// GetMomentumHistory returns the momentum history for a ticker
func (mts *MomentumTS) GetMomentumHistory(ctx context.Context, ticker string, from, to time.Time) ([]*store.Momentum, error) {
	filter := store.NewMomentumFilter().
		WithTickers(ticker).
		WithDateRange(from, to)

	return mts.momentumRepo.Find(ctx, filter)
}
