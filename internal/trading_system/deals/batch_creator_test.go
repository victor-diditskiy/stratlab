package deals

import (
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"math"
	"testing"
	"time"
)

func TestBatchDealCreator_AddDeals(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	commissionRate := 0.001

	inCandles := []*store.PriceCandle{{Datetime: inDate, Close: 100.0}}
	outCandles := []*store.PriceCandle{{Datetime: outDate, Close: 150.0}}

	err := creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, &commissionRate, nil, nil, inCandles, outCandles)
	if err != nil {
		t.Fatalf("Failed to add deal: %v", err)
	}

	inCandles2 := []*store.PriceCandle{{Datetime: inDate, Close: 200.0}}
	outCandles2 := []*store.PriceCandle{{Datetime: outDate, Close: 150.0}}

	err = creator.AddDeal("GOOGL", ShortType, inDate, outDate, 200.0, 150.0, 50, nil, nil, nil, inCandles2, outCandles2)
	if err != nil {
		t.Fatalf("Failed to add deal: %v", err)
	}

	deals := creator.GetDeals()
	if len(deals) != 2 {
		t.Errorf("Expected 2 deals, got %d", len(deals))
	}

	if deals[0].Ticker != "AAPL" {
		t.Errorf("Expected first deal ticker AAPL, got %s", deals[0].Ticker)
	}

	if deals[1].Ticker != "GOOGL" {
		t.Errorf("Expected second deal ticker GOOGL, got %s", deals[1].Ticker)
	}
}

func TestBatchDealCreator_TotalProfit(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	commissionRate := 0.001

	// Add profitable deal
	err := creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, &commissionRate, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Failed to add AAPL deal: %v", err)
	}

	// Add losing deal
	err = creator.AddDeal("MSFT", LongType, inDate, outDate, 100.0, 80.0, 50, &commissionRate, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Failed to add MSFT deal: %v", err)
	}

	totalProfit := creator.GetTotalProfit()

	// Calculate expected profit
	// AAPL: (150-100)*100 - (100*0.001*(100+150)) = 5000 - 25 = 4975
	// MSFT: (80-100)*50 - (50*0.001*(100+80)) = -1000 - 9 = -1009
	expectedTotal := 4975.0 - 1009.0 // 3966

	if totalProfit != expectedTotal {
		t.Errorf("Expected total profit $%.2f, got $%.2f", expectedTotal, totalProfit)
	}
}

func TestBatchDealCreator_ProfitSummary(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	commissionRate := 0.001

	// Add winning deals
	creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, &commissionRate, nil, nil, nil, nil)
	creator.AddDeal("GOOGL", ShortType, inDate, outDate, 200.0, 150.0, 50, &commissionRate, nil, nil, nil, nil)

	// Add losing deal
	creator.AddDeal("MSFT", LongType, inDate, outDate, 100.0, 90.0, 100, &commissionRate, nil, nil, nil, nil)

	summary := creator.GetProfitSummary()

	if summary["total_deals"] != 3 {
		t.Errorf("Expected total deals 3, got %d", summary["total_deals"])
	}

	if summary["wins"] != 2 {
		t.Errorf("Expected wins 2, got %d", summary["wins"])
	}

	if summary["losses"] != 1 {
		t.Errorf("Expected losses 1, got %d", summary["losses"])
	}

	expectedWinRate := (2.0 / 3.0) * 100
	actualWinRate := summary["win_rate"].(float64)
	if math.Round(actualWinRate) != math.Round(expectedWinRate) {
		t.Errorf("Expected win rate %.1f%%, got %.1f%%", expectedWinRate, actualWinRate)
	}

	if summary["max_win"].(float64) <= 0 {
		t.Error("Expected positive max win")
	}

	// Fix: Check for negative max loss
	maxLoss := summary["max_loss"].(float64)
	if maxLoss >= 0 {
		t.Errorf("Expected negative max loss, got %.2f", maxLoss)
	}
}

func TestBatchDealCreator_WithMFEAndMAE(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	prices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 110.0, Low: 95.0, Close: 105.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 120.0, Low: 105.0, Close: 115.0},
	}

	err := creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, nil, nil, prices, nil, nil)
	if err != nil {
		t.Fatalf("Failed to add deal with prices: %v", err)
	}

	deals := creator.GetDeals()
	if len(deals) != 1 {
		t.Fatalf("Expected 1 deal, got %d", len(deals))
	}

	deal := deals[0]

	if deal.MFE == 0 {
		t.Error("Expected MFE to be calculated, got 0")
	}

	if deal.MAE == 0 {
		t.Error("Expected MAE to be calculated, got 0")
	}

	// MFE = (120 - 100) * 100 = 2000
	// MAE = (95 - 100) * 100 = -500 (отрицательный - убыток)
	expectedMFE := 20.0 * 100
	if deal.MFE != expectedMFE {
		t.Errorf("Expected MFE $%.2f, got $%.2f", expectedMFE, deal.MFE)
	}

	expectedMAE := -5.0 * 100
	if deal.MAE != expectedMAE {
		t.Errorf("Expected MAE $%.2f, got $%.2f", expectedMAE, deal.MAE)
	}
}

func TestBatchDealCreator_RiskMetricsSummary(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	prices1 := []*store.PriceCandle{
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 110.0, Low: 95.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 120.0, Low: 105.0},
	}

	prices2 := []*store.PriceCandle{
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 210.0, Low: 190.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 205.0, Low: 180.0},
	}

	creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, nil, nil, prices1, nil, nil)
	creator.AddDeal("GOOGL", ShortType, inDate, outDate, 200.0, 150.0, 50, nil, nil, prices2, nil, nil)
	creator.AddDeal("MSFT", LongType, inDate, outDate, 300.0, 350.0, 75, nil, nil, nil, nil, nil) // No price data

	riskSummary := creator.GetRiskMetricsSummary()

	if riskSummary["total_deals_analyzed"] != 2 {
		t.Errorf("Expected total deals analyzed 2, got %d", riskSummary["total_deals_analyzed"])
	}

	avgMFE := riskSummary["avg_mfe"].(float64)
	if avgMFE <= 0 {
		t.Errorf("Expected positive average MFE, got %.2f", avgMFE)
	}

	avgMAE := riskSummary["avg_mae"].(float64)
	if avgMAE >= 0 {
		t.Errorf("Expected negative average MAE, got %.2f", avgMAE)
	}

	maxMFE := riskSummary["max_mfe"].(float64)
	if maxMFE <= 0 {
		t.Errorf("Expected positive max MFE, got %.2f", maxMFE)
	}

	maxMAE := riskSummary["max_mae"].(float64)
	if maxMAE >= 0 {
		t.Errorf("Expected negative max MAE, got %.2f", maxMAE)
	}
}

func TestBatchDealCreator_MultipleDealsWithDifferentCommissions(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	relativeCommission := 0.001
	absoluteCommission := 0.15

	// Deal with relative commission
	creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, &relativeCommission, nil, nil, nil, nil)

	// Deal with absolute commission
	creator.AddDeal("GOOGL", LongType, inDate, outDate, 200.0, 250.0, 50, nil, &absoluteCommission, nil, nil, nil)

	// Deal with no commission
	creator.AddDeal("MSFT", LongType, inDate, outDate, 300.0, 350.0, 75, nil, nil, nil, nil, nil)

	deals := creator.GetDeals()

	if len(deals) != 3 {
		t.Fatalf("Expected 3 deals, got %d", len(deals))
	}

	// Verify commissions are calculated correctly
	expectedCommission1 := 100.0 * 0.001 * (100.0 + 150.0) // $25
	if deals[0].Commission != expectedCommission1 {
		t.Errorf("Deal 1: Expected commission $%.2f, got $%.2f", expectedCommission1, deals[0].Commission)
	}

	expectedCommission2 := 0.15 * 50 // $7.5
	if deals[1].Commission != expectedCommission2 {
		t.Errorf("Deal 2: Expected commission $%.2f, got $%.2f", expectedCommission2, deals[1].Commission)
	}

	if deals[2].Commission != 0 {
		t.Errorf("Deal 3: Expected commission 0, got $%.2f", deals[2].Commission)
	}
}

func TestBatchDealCreator_EmptyBatch(t *testing.T) {
	creator := NewBatchDealCreator()

	deals := creator.GetDeals()
	if len(deals) != 0 {
		t.Errorf("Expected empty deals slice, got %d deals", len(deals))
	}

	totalProfit := creator.GetTotalProfit()
	if totalProfit != 0 {
		t.Errorf("Expected total profit 0, got %.2f", totalProfit)
	}

	profitSummary := creator.GetProfitSummary()
	if profitSummary["total_deals"] != 0 {
		t.Errorf("Expected total deals 0, got %d", profitSummary["total_deals"])
	}

	riskSummary := creator.GetRiskMetricsSummary()
	if riskSummary["total_deals_analyzed"] != 0 {
		t.Errorf("Expected total deals analyzed 0, got %d", riskSummary["total_deals_analyzed"])
	}
}

func TestBatchDealCreator_AddDealWithError(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// Try to add deal with missing in price (should fail)
	err := creator.AddDeal("AAPL", LongType, inDate, outDate, 0, 150.0, 100, nil, nil, nil, nil, nil)
	if err == nil {
		t.Error("Expected error for invalid in price, got nil")
	}

	// Verify no deal was added
	deals := creator.GetDeals()
	if len(deals) != 0 {
		t.Errorf("Expected 0 deals after error, got %d", len(deals))
	}

	// Add a valid deal after error
	err = creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Failed to add valid deal: %v", err)
	}

	deals = creator.GetDeals()
	if len(deals) != 1 {
		t.Errorf("Expected 1 deal after valid addition, got %d", len(deals))
	}
}

func TestBatchDealCreator_MixedDealTypes(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// Add long positions
	creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, nil, nil, nil, nil, nil)
	creator.AddDeal("MSFT", LongType, inDate, outDate, 200.0, 250.0, 50, nil, nil, nil, nil, nil)

	// Add short positions
	creator.AddDeal("GOOGL", ShortType, inDate, outDate, 300.0, 250.0, 75, nil, nil, nil, nil, nil)
	creator.AddDeal("AMZN", ShortType, inDate, outDate, 400.0, 350.0, 60, nil, nil, nil, nil, nil)

	deals := creator.GetDeals()

	if len(deals) != 4 {
		t.Fatalf("Expected 4 deals, got %d", len(deals))
	}

	// Verify long positions
	if deals[0].Type != LongType {
		t.Error("First deal should be long")
	}
	if deals[1].Type != LongType {
		t.Error("Second deal should be long")
	}

	// Verify short positions
	if deals[2].Type != ShortType {
		t.Error("Third deal should be short")
	}
	if deals[3].Type != ShortType {
		t.Error("Fourth deal should be short")
	}

	// Verify profit calculations
	if deals[0].Profit <= 0 {
		t.Error("Long AAPL should be profitable")
	}
	if deals[1].Profit <= 0 {
		t.Error("Long MSFT should be profitable")
	}
	if deals[2].Profit <= 0 {
		t.Error("Short GOOGL should be profitable")
	}
	if deals[3].Profit <= 0 {
		t.Error("Short AMZN should be profitable")
	}
}

func TestBatchDealCreator_ProfitSummaryWithNoDeals(t *testing.T) {
	creator := NewBatchDealCreator()

	summary := creator.GetProfitSummary()

	if summary["total_deals"] != 0 {
		t.Errorf("Expected total deals 0, got %d", summary["total_deals"])
	}

	if summary["wins"] != 0 {
		t.Errorf("Expected wins 0, got %d", summary["wins"])
	}

	if summary["losses"] != 0 {
		t.Errorf("Expected losses 0, got %d", summary["losses"])
	}

	// Check that these fields are nil when no deals
	if _, ok := summary["win_rate"]; ok {
		t.Error("Expected win_rate to be nil when no deals, but it exists")
	}

	if _, ok := summary["max_win"]; ok {
		t.Error("Expected max_win to be nil when no deals, but it exists")
	}

	if _, ok := summary["max_loss"]; ok {
		t.Error("Expected max_loss to be nil when no deals, but it exists")
	}

	if _, ok := summary["avg_profit"]; ok {
		t.Error("Expected avg_profit to be nil when no deals, but it exists")
	}
}

func TestBatchDealCreator_RiskMetricsWithNoDeals(t *testing.T) {
	creator := NewBatchDealCreator()

	riskSummary := creator.GetRiskMetricsSummary()

	if riskSummary["total_deals_analyzed"] != 0 {
		t.Errorf("Expected total deals analyzed 0, got %d", riskSummary["total_deals_analyzed"])
	}

	// Check that these fields are nil when no deals
	if _, ok := riskSummary["avg_mfe"]; ok {
		t.Error("Expected avg_mfe to be nil when no deals, but it exists")
	}

	if _, ok := riskSummary["avg_mae"]; ok {
		t.Error("Expected avg_mae to be nil when no deals, but it exists")
	}

	if _, ok := riskSummary["max_mfe"]; ok {
		t.Error("Expected max_mfe to be nil when no deals, but it exists")
	}

	if _, ok := riskSummary["max_mae"]; ok {
		t.Error("Expected max_mae to be nil when no deals, but it exists")
	}
}

func TestBatchDealCreator_RiskMetricsWithMixedData(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// Deal with price data
	pricesWithData := []*store.PriceCandle{
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 110.0, Low: 95.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 120.0, Low: 105.0},
	}
	creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, nil, nil, pricesWithData, nil, nil)

	// Deal without price data
	creator.AddDeal("MSFT", LongType, inDate, outDate, 200.0, 250.0, 50, nil, nil, nil, nil, nil)

	riskSummary := creator.GetRiskMetricsSummary()

	// Should only count deals with price data
	if riskSummary["total_deals_analyzed"] != 1 {
		t.Errorf("Expected total deals analyzed 1, got %d", riskSummary["total_deals_analyzed"])
	}

	avgMFE := riskSummary["avg_mfe"].(float64)
	// MFE = (120 - 100) * 100 = 2000
	expectedMFE := 20.0 * 100
	if avgMFE != expectedMFE {
		t.Errorf("Expected avg MFE $%.2f, got $%.2f", expectedMFE, avgMFE)
	}

	avgMAE := riskSummary["avg_mae"].(float64)
	// MAE = (95 - 100) * 100 = -500
	expectedMAE := -5.0 * 100
	if avgMAE != expectedMAE {
		t.Errorf("Expected avg MAE $%.2f, got $%.2f", expectedMAE, avgMAE)
	}
}

func TestBatchDealCreator_ResetBetweenAdds(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// Add first deal
	err := creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Failed to add first deal: %v", err)
	}

	// Add second deal with different parameters
	err = creator.AddDeal("GOOGL", ShortType, inDate, outDate, 200.0, 150.0, 50, nil, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Failed to add second deal: %v", err)
	}

	deals := creator.GetDeals()

	if len(deals) != 2 {
		t.Fatalf("Expected 2 deals, got %d", len(deals))
	}

	// Verify each deal has correct parameters
	if deals[0].Ticker != "AAPL" || deals[0].Type != LongType {
		t.Error("First deal parameters incorrect")
	}

	if deals[1].Ticker != "GOOGL" || deals[1].Type != ShortType {
		t.Error("Second deal parameters incorrect")
	}
}

func TestBatchDealCreator_GetDealsCopy(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	creator.AddDeal("AAPL", LongType, inDate, outDate, 100.0, 150.0, 100, nil, nil, nil, nil, nil)

	deals1 := creator.GetDeals()
	deals2 := creator.GetDeals()

	// Verify we get the same slice reference
	if &deals1[0] != &deals2[0] {
		t.Error("GetDeals should return reference to internal slice")
	}

	// Modify the returned slice
	deals1[0].Profit = 9999.0

	// Verify the internal slice was modified
	deals3 := creator.GetDeals()
	if deals3[0].Profit != 9999.0 {
		t.Error("Modifying returned slice should modify internal deals")
	}
}

func TestBatchDealCreator_AddLargeNumberOfDeals(t *testing.T) {
	creator := NewBatchDealCreator()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	numDeals := 100

	for i := 0; i < numDeals; i++ {
		ticker := "STOCK" + string(rune('A'+i%26))
		err := creator.AddDeal(ticker, LongType, inDate, outDate, 100.0, 110.0, 100, nil, nil, nil, nil, nil)
		if err != nil {
			t.Fatalf("Failed to add deal %d: %v", i, err)
		}
	}

	deals := creator.GetDeals()
	if len(deals) != numDeals {
		t.Errorf("Expected %d deals, got %d", numDeals, len(deals))
	}

	// Verify total profit calculation works with many deals
	totalProfit := creator.GetTotalProfit()
	if totalProfit <= 0 {
		t.Errorf("Expected positive total profit, got %.2f", totalProfit)
	}
}
