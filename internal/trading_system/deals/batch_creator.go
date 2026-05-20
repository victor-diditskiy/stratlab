package deals

import (
	"fmt"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"time"
)

// BatchDealCreator provides functionality for creating multiple deals
type BatchDealCreator struct {
	factory DealFactory
	deals   []*Deal
}

// NewBatchDealCreator creates a new batch deal creator
func NewBatchDealCreator() *BatchDealCreator {
	return &BatchDealCreator{
		factory: NewFactory(),
		deals:   make([]*Deal, 0),
	}
}

// AddDeal adds a deal to the batch with automatic profit calculation
func (b *BatchDealCreator) AddDeal(ticker string, dealType DealType, inDate, outDate time.Time, inPrice, outPrice float64, size int64, commissionRate, absoluteCommissionPerShare *float64, prices []*store.PriceCandle, inCandles, outCandles []*store.PriceCandle) error {

	// Reset factory
	b.factory.Reset()

	// Configure the deal
	// If inCandles/outCandles are provided, use them; otherwise create from date/price
	if len(inCandles) > 0 {
		b.factory.WithInPrice(inCandles)
	} else {
		// Fallback: create single candle from date and price
		b.factory.WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: inPrice}})
	}
	if len(outCandles) > 0 {
		b.factory.WithOutPrice(outCandles)
	} else {
		// Fallback: create single candle from date and price
		b.factory.WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: outPrice}})
	}
	b.factory.WithSize(size)

	// Set commission
	if commissionRate != nil {
		b.factory.WithRelatedCommission(*commissionRate)
	}
	if absoluteCommissionPerShare != nil {
		b.factory.WithAbsoluteCommission(*absoluteCommissionPerShare)
	}

	// Set price history for MFE/MAE calculation
	if len(prices) > 0 {
		b.factory.WithPositionPrices(prices)
	}

	// Create the deal (profit, MFE, MAE are calculated automatically)
	deal, err := b.factory.MakeDeal(ticker, dealType)
	if err != nil {
		return err
	}

	b.deals = append(b.deals, deal)
	return nil
}

// GetDeals returns all created deals
func (b *BatchDealCreator) GetDeals() []*Deal {
	return b.deals
}

// GetTotalProfit returns the total profit from all deals
func (b *BatchDealCreator) GetTotalProfit() float64 {
	total := 0.0
	for _, deal := range b.deals {
		total += deal.Profit
	}
	return total
}

// GetRiskMetricsSummary returns a summary of risk metrics
func (b *BatchDealCreator) GetRiskMetricsSummary() map[string]interface{} {
	summary := make(map[string]interface{})

	var totalMFE, totalMAE float64
	var maxMFE, maxMAE float64
	var dealsWithMFE int

	for _, deal := range b.deals {
		if deal.MFE != 0 || deal.MAE != 0 {
			dealsWithMFE++
			totalMFE += deal.MFE
			totalMAE += deal.MAE

			if deal.MFE > maxMFE {
				maxMFE = deal.MFE
			}
			if deal.MAE < maxMAE { // MAE отрицательный, поэтому берем минимум
				maxMAE = deal.MAE
			}
		}
	}

	summary["total_deals_analyzed"] = dealsWithMFE
	if dealsWithMFE > 0 {
		summary["avg_mfe"] = totalMFE / float64(dealsWithMFE)
		summary["avg_mae"] = totalMAE / float64(dealsWithMFE)
	}

	if len(b.deals) > 0 {
		summary["max_mfe"] = maxMFE
		summary["max_mae"] = maxMAE
	}

	return summary
}

// GetProfitSummary returns a summary of profits
func (b *BatchDealCreator) GetProfitSummary() map[string]interface{} {
	summary := make(map[string]interface{})

	totalProfit := 0.0
	wins := 0
	losses := 0
	maxWin := 0.0
	maxLoss := 0.0

	for _, deal := range b.deals {
		totalProfit += deal.Profit
		if deal.Profit > 0 {
			wins++
			if deal.Profit > maxWin {
				maxWin = deal.Profit
			}
		} else if deal.Profit < 0 {
			losses++
			if deal.Profit < maxLoss {
				maxLoss = deal.Profit
			}
		}
	}

	summary["total_profit"] = totalProfit
	summary["total_deals"] = len(b.deals)
	summary["wins"] = wins
	summary["losses"] = losses
	if len(b.deals) > 0 {
		summary["win_rate"] = float64(wins) / float64(len(b.deals)) * 100
	}
	if len(b.deals) > 0 {
		summary["max_win"] = maxWin
		summary["max_loss"] = maxLoss
		summary["avg_profit"] = totalProfit / float64(len(b.deals))
	}

	return summary
}

// Example batch usage with MFE/MAE
func ExampleBatchUsage() {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 16, 0, 0, 0, time.UTC)

	commissionRate := 0.001
	absoluteCommission := 0.15

	// Create price histories for different deals
	prices1 := []*store.PriceCandle{
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 110.0, Low: 95.0, Close: 105.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 120.0, Low: 105.0, Close: 115.0},
	}

	prices2 := []*store.PriceCandle{
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 190.0, Low: 170.0, Close: 180.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 185.0, Low: 160.0, Close: 170.0},
	}

	// Create in/out candles for slippage calculation
	inCandles1 := []*store.PriceCandle{
		{Datetime: inDate, High: 101.0, Low: 99.0, Close: 100.0, Vol: 1000},
		{Datetime: inDate.Add(10 * time.Minute), High: 102.0, Low: 99.5, Close: 101.0, Vol: 500},
	}
	outCandles1 := []*store.PriceCandle{
		{Datetime: outDate, High: 151.0, Low: 149.0, Close: 150.0, Vol: 1000},
		{Datetime: outDate.Add(10 * time.Minute), High: 152.0, Low: 149.5, Close: 151.0, Vol: 500},
	}

	inCandles2 := []*store.PriceCandle{
		{Datetime: inDate, High: 201.0, Low: 199.0, Close: 200.0, Vol: 1000},
	}
	outCandles2 := []*store.PriceCandle{
		{Datetime: outDate, High: 151.0, Low: 149.0, Close: 150.0, Vol: 1000},
	}

	// Add multiple deals with price history for MFE/MAE calculation
	creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, &commissionRate, nil, prices1, inCandles1, outCandles1)
	creator.AddDeal("GOOGL", ShortType, inDate, outDate, 200.0, 150.0, 50, nil, &absoluteCommission, prices2, inCandles2, outCandles2)
	creator.AddDeal("MSFT", LongType, inDate, outDate, 300.0, 350.0, 75, &commissionRate, nil, nil, nil, nil)

	deals := creator.GetDeals()
	fmt.Printf("Created %d deals\n", len(deals))
	fmt.Printf("Total profit: $%.2f\n", creator.GetTotalProfit())

	// Show profit summary
	profitSummary := creator.GetProfitSummary()
	fmt.Printf("\nProfit Summary:\n")
	fmt.Printf("  Total Deals: %d\n", profitSummary["total_deals"])
	fmt.Printf("  Wins: %d\n", profitSummary["wins"])
	fmt.Printf("  Losses: %d\n", profitSummary["losses"])
	fmt.Printf("  Win Rate: %.1f%%\n", profitSummary["win_rate"])
	fmt.Printf("  Average Profit: $%.2f\n", profitSummary["avg_profit"])

	// Show risk metrics summary
	riskSummary := creator.GetRiskMetricsSummary()
	fmt.Printf("\nRisk Metrics Summary:\n")
	fmt.Printf("  Deals with price data: %d\n", riskSummary["total_deals_analyzed"])
	fmt.Printf("  Average MFE: $%.2f\n", riskSummary["avg_mfe"])
	fmt.Printf("  Average MAE: $%.2f\n", riskSummary["avg_mae"])
	fmt.Printf("  Max MFE: $%.2f\n", riskSummary["max_mfe"])
	fmt.Printf("  Max MAE: $%.2f\n", riskSummary["max_mae"])

	// Show individual deal details with MFE/MAE
	fmt.Printf("\nIndividual Deal Details:\n")
	for i, deal := range deals {
		fmt.Printf("%d. %s (%s): Entry $%.2f → Exit $%.2f\n", i+1, deal.Ticker, deal.Type, deal.InPrice, deal.OutPrice)
		fmt.Printf("   Profit: $%.2f (%.2f%%) | Commission: $%.2f\n", deal.Profit, deal.ProfitRel, deal.Commission)
		if deal.MFE > 0 || deal.MAE > 0 {
			fmt.Printf("   MFE: $%.2f (%.2f%%) | MAE: $%.2f (%.2f%%)\n", deal.MFE, deal.MFERel, deal.MAE, deal.MAERel)
		}
	}
}
