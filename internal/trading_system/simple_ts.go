package trading_system

import (
	"context"
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"sort"
	"time"
)

// SimpleTS implements a simple trading system that trades tickers from config
type SimpleTS struct {
	name        TradingSystemName
	priceStore  store.PriceCandleStoreInterface
	dealFactory deals.DealFactory
}

// NewSimpleTS creates a new SimpleTS instance
func NewSimpleTS(priceStore store.PriceCandleStoreInterface) *SimpleTS {
	return &SimpleTS{
		name:        SimpleTradingSystemName,
		priceStore:  priceStore,
		dealFactory: deals.NewFactory(),
	}
}

// Name returns the trading system name
func (sts *SimpleTS) Name() TradingSystemName {
	return sts.name
}

// Execute executes the simple trading system
// It creates deals for all configured tickers using entry and exit prices from the date range
func (sts *SimpleTS) Execute(ctx context.Context, tickers []string, from, to time.Time, config *TradingConfig) ([]*deals.Deal, error) {
	// Validate config
	if config == nil {
		return nil, fmt.Errorf("trading config is nil")
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid trading config: %w", err)
	}

	// Use tickers from config if provided, otherwise use tickers from parameter
	tradeTickers := config.Tickers
	if len(tradeTickers) == 0 {
		tradeTickers = tickers
	}

	if len(tradeTickers) == 0 {
		return nil, fmt.Errorf("no tickers provided")
	}

	// Configure deal factory
	sts.configureDealFactory(config)

	allDeals := make([]*deals.Deal, 0)

	// For SimpleTS: create a deal for each ticker using first and last available prices
	for _, ticker := range tradeTickers {
		deal, err := sts.createDealForTicker(ctx, ticker, from, to, config)
		if err != nil {
			fmt.Printf("Warning: Could not create deal for %s: %v\n", ticker, err)
			continue
		}

		if deal != nil {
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
func (sts *SimpleTS) configureDealFactory(config *TradingConfig) {
	sts.dealFactory.Reset()

	if config.AbsoluteCommission != nil {
		sts.dealFactory.WithAbsoluteCommission(*config.AbsoluteCommission)
	}
	if config.CommissionRate != nil {
		sts.dealFactory.WithRelatedCommission(*config.CommissionRate)
	}
}

// createDealForTicker creates a single deal for a ticker
func (sts *SimpleTS) createDealForTicker(ctx context.Context, ticker string, from, to time.Time, config *TradingConfig) (*deals.Deal, error) {
	// Get entry price (first available price at or after from)
	entryPrice, err := sts.getEntryPrice(ctx, ticker, from)
	if err != nil {
		return nil, fmt.Errorf("failed to get entry price: %w", err)
	}

	// Get exit price (last available price at or before to)
	exitPrice, err := sts.getExitPrice(ctx, ticker, to)
	if err != nil {
		return nil, fmt.Errorf("failed to get exit price: %w", err)
	}

	// Get price history for MFE/MAE calculation
	priceHistory, err := sts.getPriceHistory(ctx, ticker, entryPrice.Datetime, exitPrice.Datetime)
	if err != nil {
		return nil, fmt.Errorf("failed to get price history: %w", err)
	}

	// Create deal
	deal, err := sts.dealFactory.
		WithInPrice(entryPrice.Datetime, entryPrice.Close).
		WithOutPrice(exitPrice.Datetime, exitPrice.Close).
		WithSize(config.Size).
		WithPositionPrices(priceHistory).
		MakeDeal(ticker, config.DealType)

	if err != nil {
		return nil, fmt.Errorf("failed to create deal: %w", err)
	}

	return deal, nil
}

// getEntryPrice gets the first price at or after the specified date
func (sts *SimpleTS) getEntryPrice(ctx context.Context, ticker string, from time.Time) (*store.PriceCandle, error) {
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		FromDate: &from,
		Limit:    1,
		OrderBy:  "datetime ASC",
	}

	candles, err := sts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get entry price: %w", err)
	}

	if len(candles) == 0 {
		return nil, fmt.Errorf("no price found for %s from %v", ticker, from)
	}

	return &candles[0], nil
}

// getExitPrice gets the last price at or before the specified date
func (sts *SimpleTS) getExitPrice(ctx context.Context, ticker string, to time.Time) (*store.PriceCandle, error) {
	tickerFilter := ticker
	toDate := time.Date(to.Year(), to.Month(), to.Day(), 23, 59, 59, 0, time.UTC)
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		ToDate:   &toDate,
		Limit:    1,
		OrderBy:  "datetime DESC",
	}

	candles, err := sts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get exit price: %w", err)
	}

	if len(candles) == 0 {
		return nil, fmt.Errorf("no price found for %s before %v", ticker, to)
	}

	return &candles[0], nil
}

// getPriceHistory gets all prices between entry and exit dates
func (sts *SimpleTS) getPriceHistory(ctx context.Context, ticker string, entryDate, exitDate time.Time) ([]*store.PriceCandle, error) {
	tickerFilter := ticker
	filter := store.PriceCandleFilter{
		Ticker:   &tickerFilter,
		FromDate: &entryDate,
		ToDate:   &exitDate,
		OrderBy:  "datetime ASC",
	}

	candles, err := sts.priceStore.FindBy(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get price history: %w", err)
	}

	// Convert to pointers
	result := make([]*store.PriceCandle, len(candles))
	for i := range candles {
		result[i] = &candles[i]
	}

	return result, nil
}