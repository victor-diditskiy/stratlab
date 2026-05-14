package trading_system

import (
	"context"
	"fmt"
	"os"

	"github.com/pkg/errors"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"gopkg.in/yaml.v3"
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
	name              TradingSystemName
	tradingDatesStore store.TradingDateStoreInterface
	momentumStore     store.MomentumStoreInterface
	priceStore        store.PriceCandleStoreInterface
	dealFactory       deals.DealFactory
	config            *MomentumConfig
}

// NewMomentumTS creates a new momentum trading system with config from file
func NewMomentumTS(
	configPath string,
	momentumStore store.MomentumStoreInterface,
	priceStore store.PriceCandleStoreInterface,
	tradingDatesStore store.TradingDateStoreInterface,
) (*MomentumTS, error) {
	config, err := loadMomentumConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load momentum config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid momentum config: %w", err)
	}

	return &MomentumTS{
		name:              MomentumSystem,
		momentumStore:     momentumStore,
		priceStore:        priceStore,
		tradingDatesStore: tradingDatesStore,
		dealFactory:       deals.NewFactory(),
		config:            config,
	}, nil
}

// loadMomentumConfig loads MomentumConfig from file
func loadMomentumConfig(path string) (*MomentumConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config MomentumConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	return &config, nil
}

// GetConfig returns the current trading configuration
func (mts *MomentumTS) GetConfig() *MomentumConfig {
	return mts.config
}

// Name returns the trading system name
func (mts *MomentumTS) Name() TradingSystemName {
	return mts.name
}

// Execute implements the TradingSystem interface
func (mts *MomentumTS) Execute(ctx context.Context, tickers []string, from, to time.Time) ([]*deals.Deal, error) {
	config := mts.config

	// Configure deal factory with commission settings
	mts.configureDealFactory(config)

	allDeals := make([]*deals.Deal, 0)

	tradingDates, err := mts.tradingDatesStore.GetTradingDates(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get trading dates")
	}

	capital := *config.StartCapital
	rebalanceDate := from
	for {
		// Get top momentum stocks for the start of interval
		topTickers, err := mts.GetTopMomentumStocks(ctx, rebalanceDate)
		if err != nil {
			return nil, fmt.Errorf("Warning: Could not get top momentum stocks for %s: %v\n", rebalanceDate.Format("2006-01-02"), err)
		}

		if len(topTickers) == 0 {
			rebalanceDate = rebalanceDate.Add(24 * time.Hour)

			if rebalanceDate.Equal(to) || rebalanceDate.After(to) {
				break
			}

			continue
		}

		// Calculate exit date for this rebalance period
		exitDate := mts.getExitDate(rebalanceDate, config.RebalanceDays, to)
		if exitDate == nil {
			break
		}

		var profit float64

		// Create deals for top tickers
		for _, ticker := range topTickers {
			capitalPerPosition := capital / float64(config.TopN)

			// Get entry price
			entryPrice, err := mts.getEntryPrice(ctx, ticker, rebalanceDate)
			if err != nil {
				return nil, fmt.Errorf("Warning: Could not get entry price for %s: %v\n", ticker, err)
			}

			// Get exit price (with fallback to previous days if not found)
			exitPrice, err := mts.getExitPrice(ctx, ticker, *exitDate, entryPrice.Datetime)
			if err != nil {
				return nil, fmt.Errorf("Warning: Could not get exit price for %s: %v\n", ticker, err)
			}

			// Get price history for MFE/MAE calculation
			priceHistory, err := mts.getPriceHistoryForPeriod(ctx, ticker, entryPrice.Datetime, exitPrice.Datetime)
			if err != nil {
				return nil, fmt.Errorf("Warning: Could not get price history for %s: %v\n", ticker, err)
			}

			// Calculate size
			size := int64(capitalPerPosition / entryPrice.Close)

			// Convert deal type string to DealType
			dealType := deals.LongType
			if config.DealType == "short" {
				dealType = deals.ShortType
			}

			// Create deal (MFE and MAE will be calculated by MakeDeal using price history)
			deal, err := mts.dealFactory.
				WithInPrice(entryPrice.Datetime, entryPrice.Close).
				WithOutPrice(exitPrice.Datetime, exitPrice.Close).
				WithSize(size).
				WithPositionPrices(priceHistory).
				MakeDeal(ticker, dealType)

			if err != nil {
				return nil, fmt.Errorf("Warning: Failed to create deal for %s: %v\n", ticker, err)
			}

			profit += deal.Profit
			allDeals = append(allDeals, deal)
		}

		capital += profit

		rebalanceDate = mts.getNextRebalanceDate(tradingDates, config.RebalanceDays, rebalanceDate, to)

		if rebalanceDate.Equal(to) || rebalanceDate.After(to) {
			break
		}
	}

	// Sort deals by date
	sort.Slice(allDeals, func(i, j int) bool {
		return allDeals[i].InDate.Before(allDeals[j].InDate)
	})

	return allDeals, nil
}

func (mts *MomentumTS) getNextRebalanceDate(tradingDates *store.TradingDates, rebalanceInterval int, curDate, to time.Time) time.Time {
	rebalanceDate := curDate.Add(time.Duration(rebalanceInterval) * 24 * time.Hour)
	for {
		_, ok := tradingDates.DatesMap[rebalanceDate.Format(time.RFC3339)]
		if ok {
			return rebalanceDate
		}

		rebalanceDate = rebalanceDate.Add(24 * time.Hour)

		if rebalanceDate.After(to) {
			return to
		}
	}
}

// configureDealFactory sets up the deal factory with commission settings
func (mts *MomentumTS) configureDealFactory(config *MomentumConfig) {
	mts.dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		mts.dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
	if config.CommissionRate != nil {
		mts.dealFactory.WithRelatedCommission(*config.CommissionRate)
	}
}

// getExitDate returns the exit date for a given entry date
func (mts *MomentumTS) getExitDate(entryDate time.Time, intervalDays int, maxDate time.Time) *time.Time {
	exitDate := entryDate.AddDate(0, 0, intervalDays)
	if exitDate.After(maxDate) {
		return nil
	}
	return &exitDate
}

// getEntryPrice gets the entry price for a ticker at a specific date using FindBy
func (mts *MomentumTS) getEntryPrice(ctx context.Context, ticker string, entryDate time.Time) (*store.PriceCandle, error) {
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		FromDate: &entryDate,
		ToDate:   &entryDate,
		Limit:    1,
		OrderBy:  "datetime ASC",
	}

	candles, err := mts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get entry price for %s at %v: %w", ticker, entryDate, err)
	}

	if len(candles) == 0 {
		return nil, fmt.Errorf("no price found for %s on %v", ticker, entryDate)
	}

	return &candles[0], nil
}

// getExitPrice gets the exit price for a ticker at a specific date with fallback using FindBy
func (mts *MomentumTS) getExitPrice(ctx context.Context, ticker string, exitDate, entryDate time.Time) (*store.PriceCandle, error) {
	// Try to get price at exit date
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		FromDate: &exitDate,
		ToDate:   &exitDate,
		Limit:    1,
		OrderBy:  "datetime ASC",
	}

	candles, err := mts.priceStore.FindBy(ctx, filter)
	if err == nil && len(candles) > 0 {
		return &candles[0], nil
	}

	// If no price found, iterate backwards up to 5 days
	for i := 1; i <= 30; i++ {
		previousDate := exitDate.AddDate(0, 0, -i)

		// Don't go before entry date
		if previousDate.Before(entryDate) {
			break
		}

		filter = store.PriceCandleFilter{
			Ticker:   &tickerFilter,
			FromDate: &previousDate,
			ToDate:   &previousDate,
			Limit:    1,
			OrderBy:  "datetime ASC",
		}

		candles, err = mts.priceStore.FindBy(ctx, filter)
		if err == nil && len(candles) > 0 {
			fmt.Printf("Info: Using price from %s instead of %s for exit of %s\n",
				previousDate.Format("2006-01-02"), exitDate.Format("2006-01-02"), ticker)
			return &candles[0], nil
		}
	}

	return nil, fmt.Errorf("no exit price found for %s between %v and %v", ticker, entryDate, exitDate)
}

// getPriceHistoryForPeriod gets all prices between entry and exit dates returning []*store.PriceCandle
func (mts *MomentumTS) getPriceHistoryForPeriod(ctx context.Context, ticker string, entryDate, exitDate time.Time) ([]*store.PriceCandle, error) {
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		FromDate: &entryDate,
		ToDate:   &exitDate,
		OrderBy:  "datetime ASC",
	}

	candles, err := mts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get price history for %s: %w", ticker, err)
	}

	// Convert to pointers
	result := make([]*store.PriceCandle, len(candles))
	for i := range candles {
		result[i] = &candles[i]
	}

	return result, nil
}

// GetTopMomentumStocks returns the top N stocks by momentum for the start date
func (mts *MomentumTS) GetTopMomentumStocks(ctx context.Context, date time.Time, config *TradingConfig) ([]string, error) {
	if config == nil {
		return nil, fmt.Errorf("trading config is nil")
	}

	var allMomentums []*store.Momentum
	var err error

	/**
	blackList := lo.MapKeys(config.Blacklist, func(item string, index int) R {

	})
	*/

	// Convert config MomentumRatio to store.MomentumRatio
	storeRatio := store.MomentumRatio(config.MomentumRatio)

	// Try to get momentum data for the specific start date with filter by Ratio
	filter := store.NewMomentumFilter().
		WithDateRange(date, date).
		WithRatios([]store.MomentumRatio{storeRatio})

	allMomentums, err = mts.momentumStore.GetBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get momentum data for %s: %w", date.Format("2006-01-02"), err)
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

	// Filter out blacklisted tickers
	if len(config.Blacklist) > 0 {
		blacklistMap := make(map[string]struct{}, len(config.Blacklist))
		for _, t := range config.Blacklist {
			blacklistMap[t] = struct{}{}
		}

		filtered := make([]TickerMomentum, 0, len(tickerMomentums))
		for _, tm := range tickerMomentums {
			if _, blocked := blacklistMap[tm.Ticker]; !blocked {
				filtered = append(filtered, tm)
			}
		}
		tickerMomentums = filtered
	}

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
		// Use the Value field - ratio is already filtered in the query
		momentumValue := momentum.Value

		// Check if momentum meets entry criteria
		if config.MinMomentumValue == nil || momentumValue >= *config.MinMomentumValue {
			if config.MaxMomentumValue == nil || momentumValue <= *config.MaxMomentumValue {
				// If ticker appears multiple times, take the latest value
				if existing, exists := tickerMap[momentum.Ticker]; !exists || momentumValue > existing {
					tickerMap[momentum.Ticker] = momentumValue
				}
			}
		}
	}

	return tickerMap
}

// GetMomentumHistory returns the momentum history for a ticker
func (mts *MomentumTS) GetMomentumHistory(ctx context.Context, ticker string, from, to time.Time) ([]*store.Momentum, error) {
	filter := store.NewMomentumFilter().
		WithTickers([]string{ticker}).
		WithDateRange(from, to)

	return mts.momentumStore.GetBy(ctx, filter)
}
