package deals

import (
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"testing"
	"time"
)

func TestDealFactory_LongPositionWithRelativeCommission(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 150.0).
		WithSize(100).
		WithRelatedCommission(0.001). // 0.1% commission
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Expected calculations
	expectedGrossProfit := (150.0 - 100.0) * 100                           // $5000
	expectedCommission := 100.0 * 0.001 * (100.0 + 150.0)                  // $25
	expectedProfit := expectedGrossProfit - expectedCommission             // $4975
	expectedProfitSingle := (150.0 - 100.0) - (expectedCommission / 100.0) // $49.75
	expectedProfitRel := (expectedProfit / (100.0 * 100.0)) * 100          // 49.75%

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitSingle != expectedProfitSingle {
		t.Errorf("Expected profit single $%.2f, got $%.2f", expectedProfitSingle, deal.ProfitSingle)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected profit rel %.2f%%, got %.2f%%", expectedProfitRel, deal.ProfitRel)
	}

	if deal.Commission != expectedCommission {
		t.Errorf("Expected commission $%.2f, got $%.2f", expectedCommission, deal.Commission)
	}

	if deal.Ticker != "AAPL" {
		t.Errorf("Expected ticker AAPL, got %s", deal.Ticker)
	}

	if deal.Type != LongType {
		t.Errorf("Expected type Long, got %s", deal.Type)
	}

	if deal.Size != 100 {
		t.Errorf("Expected size 100, got %d", deal.Size)
	}
}

func TestDealFactory_LongPositionWithAbsoluteCommission(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 150.0).
		WithSize(100).
		WithAbsoluteCommission(0.15). // $0.15 per share
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Expected calculations
	expectedGrossProfit := (150.0 - 100.0) * 100                  // $5000
	expectedCommission := 0.15 * 100                              // $15
	expectedProfit := expectedGrossProfit - expectedCommission    // $4985
	expectedProfitSingle := (150.0 - 100.0) - 0.15                // $49.85
	expectedProfitRel := (expectedProfit / (100.0 * 100.0)) * 100 // 49.85%

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitSingle != expectedProfitSingle {
		t.Errorf("Expected profit single $%.2f, got $%.2f", expectedProfitSingle, deal.ProfitSingle)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected profit rel %.2f%%, got %.2f%%", expectedProfitRel, deal.ProfitRel)
	}

	if deal.Commission != expectedCommission {
		t.Errorf("Expected commission $%.2f, got $%.2f", expectedCommission, deal.Commission)
	}
}

func TestDealFactory_ShortPositionWithRelativeCommission(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice(inDate, 200.0).
		WithOutPrice(outDate, 150.0).
		WithSize(50).
		WithRelatedCommission(0.001).
		MakeDeal("GOOGL", ShortType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Expected calculations for short position
	expectedGrossProfit := (200.0 - 150.0) * 50                           // $2500
	expectedCommission := 50.0 * 0.001 * (200.0 + 150.0)                  // $17.5
	expectedProfit := expectedGrossProfit - expectedCommission            // $2482.5
	expectedProfitSingle := (200.0 - 150.0) - (expectedCommission / 50.0) // $49.65
	expectedProfitRel := (expectedProfit / (200.0 * 50.0)) * 100          // 24.825%

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitSingle != expectedProfitSingle {
		t.Errorf("Expected profit single $%.2f, got $%.2f", expectedProfitSingle, deal.ProfitSingle)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected profit rel %.2f%%, got %.2f%%", expectedProfitRel, deal.ProfitRel)
	}
}

func TestDealFactory_ShortPositionWithAbsoluteCommission(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice(inDate, 200.0).
		WithOutPrice(outDate, 150.0).
		WithSize(50).
		WithAbsoluteCommission(0.20).
		MakeDeal("GOOGL", ShortType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	expectedGrossProfit := (200.0 - 150.0) * 50                  // $2500
	expectedCommission := 0.20 * 50                              // $10
	expectedProfit := expectedGrossProfit - expectedCommission   // $2490
	expectedProfitSingle := (200.0 - 150.0) - 0.20               // $49.80
	expectedProfitRel := (expectedProfit / (200.0 * 50.0)) * 100 // 24.9%

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitSingle != expectedProfitSingle {
		t.Errorf("Expected profit single $%.2f, got $%.2f", expectedProfitSingle, deal.ProfitSingle)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected profit rel %.2f%%, got %.2f%%", expectedProfitRel, deal.ProfitRel)
	}
}

func TestDealFactory_MissingRequiredFields(t *testing.T) {
	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		setup   func(DealFactory) DealFactory
		wantErr string
	}{
		{
			name: "missing in price",
			setup: func(f DealFactory) DealFactory {
				return f.WithOutPrice(outDate, 150.0).WithSize(100)
			},
			wantErr: "no in date or price passed",
		},
		{
			name: "missing out price",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice(inDate, 100.0).WithSize(100)
			},
			wantErr: "no out date or price passed",
		},
		{
			name: "missing size",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice(inDate, 100.0).WithOutPrice(outDate, 150.0)
			},
			wantErr: "no size passed",
		},
		{
			name: "invalid size - zero",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice(inDate, 100.0).WithOutPrice(outDate, 150.0).WithSize(0)
			},
			wantErr: "size should be greater than 0, got 0",
		},
		{
			name: "invalid size - negative",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice(inDate, 100.0).WithOutPrice(outDate, 150.0).WithSize(-10)
			},
			wantErr: "size should be greater than 0, got -10",
		},
		{
			name: "missing ticker",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice(inDate, 100.0).WithOutPrice(outDate, 150.0).WithSize(100)
			},
			wantErr: "no ticker passed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			factory := NewFactory()
			f := tt.setup(factory)

			var deal *Deal
			var err error

			if tt.name == "missing ticker" {
				deal, err = f.MakeDeal("", LongType)
			} else {
				deal, err = f.MakeDeal("AAPL", LongType)
			}

			if err == nil {
				t.Fatalf("Expected error, got nil")
			}

			if err.Error() != tt.wantErr {
				t.Errorf("Expected error '%s', got '%s'", tt.wantErr, err.Error())
			}

			if deal != nil {
				t.Error("Expected nil deal on error")
			}
		})
	}
}

func TestDealFactory_InvalidPrices(t *testing.T) {
	factory := NewFactory()
	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		inPrice  float64
		outPrice float64
		wantErr  string
	}{
		{
			name:     "zero in price",
			inPrice:  0,
			outPrice: 150.0,
			wantErr:  "invalid in price: 0.00, must be greater than 0",
		},
		{
			name:     "negative in price",
			inPrice:  -100.0,
			outPrice: 150.0,
			wantErr:  "invalid in price: -100.00, must be greater than 0",
		},
		{
			name:     "zero out price",
			inPrice:  100.0,
			outPrice: 0,
			wantErr:  "invalid out price: 0.00, must be greater than 0",
		},
		{
			name:     "negative out price",
			inPrice:  100.0,
			outPrice: -150.0,
			wantErr:  "invalid out price: -150.00, must be greater than 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deal, err := factory.
				WithInPrice(inDate, tt.inPrice).
				WithOutPrice(outDate, tt.outPrice).
				WithSize(100).
				MakeDeal("AAPL", LongType)

			if err == nil {
				t.Fatal("Expected error, got nil")
			}

			if err.Error() != tt.wantErr {
				t.Errorf("Expected error '%s', got '%s'", tt.wantErr, err.Error())
			}

			if deal != nil {
				t.Error("Expected nil deal on error")
			}
		})
	}
}

func TestDealFactory_WithMFEAndMAE(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	prices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 110.0, Low: 95.0, Close: 105.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 120.0, Low: 105.0, Close: 115.0},
		{Datetime: time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC), High: 115.0, Low: 90.0, Close: 95.0},
		{Datetime: time.Date(2023, 5, 1, 0, 0, 0, 0, time.UTC), High: 100.0, Low: 85.0, Close: 88.0},
	}

	deal, err := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 150.0).
		WithSize(100).
		WithRelatedCommission(0.001).
		WithPositionPrices(prices).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// For long position: MFE = highest price - entry price, MAE = entry price - lowest price
	expectedMFE := 120.0 - 100.0           // $20
	expectedMFERel := (20.0 / 100.0) * 100 // 20%
	expectedMAE := 100.0 - 85.0            // $15
	expectedMAERel := (15.0 / 100.0) * 100 // 15%

	if deal.MFE != expectedMFE {
		t.Errorf("Expected MFE $%.2f, got $%.2f", expectedMFE, deal.MFE)
	}

	if deal.MFERel != expectedMFERel {
		t.Errorf("Expected MFERel %.2f%%, got %.2f%%", expectedMFERel, deal.MFERel)
	}

	if deal.MAE != expectedMAE {
		t.Errorf("Expected MAE $%.2f, got $%.2f", expectedMAE, deal.MAE)
	}

	if deal.MAERel != expectedMAERel {
		t.Errorf("Expected MAERel %.2f%%, got %.2f%%", expectedMAERel, deal.MAERel)
	}
}

func TestDealFactory_ShortPositionWithMFEAndMAE(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	prices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 210.0, Low: 190.0, Close: 195.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 205.0, Low: 180.0, Close: 185.0},
		{Datetime: time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC), High: 195.0, Low: 170.0, Close: 175.0},
		{Datetime: time.Date(2023, 5, 1, 0, 0, 0, 0, time.UTC), High: 220.0, Low: 165.0, Close: 210.0},
	}

	deal, err := factory.
		WithInPrice(inDate, 200.0).
		WithOutPrice(outDate, 150.0).
		WithSize(50).
		WithAbsoluteCommission(0.15).
		WithPositionPrices(prices).
		MakeDeal("GOOGL", ShortType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// For short position: MFE = entry price - lowest price, MAE = highest price - entry price
	expectedMFE := 200.0 - 165.0           // $35
	expectedMFERel := (35.0 / 200.0) * 100 // 17.5%
	expectedMAE := 220.0 - 200.0           // $20
	expectedMAERel := (20.0 / 200.0) * 100 // 10%

	if deal.MFE != expectedMFE {
		t.Errorf("Expected MFE $%.2f, got $%.2f", expectedMFE, deal.MFE)
	}

	if deal.MFERel != expectedMFERel {
		t.Errorf("Expected MFERel %.2f%%, got %.2f%%", expectedMFERel, deal.MFERel)
	}

	if deal.MAE != expectedMAE {
		t.Errorf("Expected MAE $%.2f, got $%.2f", expectedMAE, deal.MAE)
	}

	if deal.MAERel != expectedMAERel {
		t.Errorf("Expected MAERel %.2f%%, got %.2f%%", expectedMAERel, deal.MAERel)
	}
}

func TestDealFactory_Reset(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// Configure factory
	factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 150.0).
		WithSize(100).
		WithRelatedCommission(0.001)

	// Reset factory
	factory.Reset()

	// Try to create deal without configuration
	deal, err := factory.MakeDeal("AAPL", LongType)

	if err == nil {
		t.Fatal("Expected error after reset, got nil")
	}

	if deal != nil {
		t.Error("Expected nil deal after reset")
	}

	// Verify factory can be reconfigured
	deal, err = factory.
		WithInPrice(inDate, 200.0).
		WithOutPrice(outDate, 250.0).
		WithSize(50).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to recreate deal after reset: %v", err)
	}

	if deal.InPrice != 200.0 {
		t.Errorf("Expected in price 200.0, got %.2f", deal.InPrice)
	}

	if deal.Size != 50 {
		t.Errorf("Expected size 50, got %d", deal.Size)
	}
}

func TestDealFactory_Clone(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// Configure original factory
	original := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 150.0).
		WithSize(100).
		WithRelatedCommission(0.001)

	// Clone the factory
	cloned := original.Clone()

	// Create deals from both factories
	originalDeal, err := original.MakeDeal("AAPL", LongType)
	if err != nil {
		t.Fatalf("Failed to create original deal: %v", err)
	}

	clonedDeal, err := cloned.MakeDeal("AAPL", LongType)
	if err != nil {
		t.Fatalf("Failed to create cloned deal: %v", err)
	}

	// Verify both deals are identical
	if originalDeal.Profit != clonedDeal.Profit {
		t.Errorf("Expected same profit, original: $%.2f, cloned: $%.2f", originalDeal.Profit, clonedDeal.Profit)
	}

	if originalDeal.Commission != clonedDeal.Commission {
		t.Errorf("Expected same commission, original: $%.2f, cloned: $%.2f", originalDeal.Commission, clonedDeal.Commission)
	}

	// Modify cloned factory and verify original remains unchanged
	cloned.WithSize(200)
	clonedDeal, _ = cloned.MakeDeal("AAPL", LongType)

	if originalDeal.Size == clonedDeal.Size {
		t.Error("Expected different sizes after modifying clone")
	}
}

func TestDealFactory_NoCommission(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 150.0).
		WithSize(100).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	expectedProfit := (150.0 - 100.0) * 100 // $5000

	if deal.Commission != 0 {
		t.Errorf("Expected commission 0, got $%.2f", deal.Commission)
	}

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitSingle != 50.0 {
		t.Errorf("Expected profit single $50.00, got $%.2f", deal.ProfitSingle)
	}
}

func TestDealFactory_LossPosition(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 80.0).
		WithSize(100).
		WithRelatedCommission(0.001).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	expectedGrossProfit := (80.0 - 100.0) * 100                // -$2000
	expectedCommission := 100.0 * 0.001 * (100.0 + 80.0)       // $18
	expectedProfit := expectedGrossProfit - expectedCommission // -$2018

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.Profit >= 0 {
		t.Error("Expected negative profit for loss position")
	}

	if deal.ProfitRel >= 0 {
		t.Error("Expected negative profit percentage for loss position")
	}
}

func TestDealFactory_EmptyPricesSlice(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	emptyPrices := []*store.PriceCandle{}

	deal, err := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 150.0).
		WithSize(100).
		WithPositionPrices(emptyPrices).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal with empty prices: %v", err)
	}

	// MFE and MAE should be 0 for empty price history
	if deal.MFE != 0 {
		t.Errorf("Expected MFE 0, got $%.2f", deal.MFE)
	}

	if deal.MAE != 0 {
		t.Errorf("Expected MAE 0, got $%.2f", deal.MAE)
	}
}

func TestDealFactory_WithPositionPricesNil(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 150.0).
		WithSize(100).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// MFE and MAE should be 0 when no prices provided
	if deal.MFE != 0 {
		t.Errorf("Expected MFE 0, got $%.2f", deal.MFE)
	}

	if deal.MAE != 0 {
		t.Errorf("Expected MAE 0, got $%.2f", deal.MAE)
	}
}
