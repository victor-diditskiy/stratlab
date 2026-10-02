package deals

import (
	"encoding/json"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"testing"
	"time"
)

func TestDealFactory_LongPositionWithRelativeCommission(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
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
	expectedProfitRel := expectedProfit / (100.0 * 100.0)                  // 0.4975

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitSingle != expectedProfitSingle {
		t.Errorf("Expected profit single $%.2f, got $%.2f", expectedProfitSingle, deal.ProfitSingle)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected profit rel %.4f, got %.4f", expectedProfitRel, deal.ProfitRel)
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		WithAbsoluteCommission(0.15). // $0.15 per share
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Expected calculations
	expectedGrossProfit := (150.0 - 100.0) * 100               // $5000
	expectedCommission := 0.15 * 100                           // $15
	expectedProfit := expectedGrossProfit - expectedCommission // $4985
	expectedProfitSingle := (150.0 - 100.0) - 0.15             // $49.85
	expectedProfitRel := expectedProfit / (100.0 * 100.0)      // 0.4985

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitSingle != expectedProfitSingle {
		t.Errorf("Expected profit single $%.2f, got $%.2f", expectedProfitSingle, deal.ProfitSingle)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected profit rel %.4f, got %.4f", expectedProfitRel, deal.ProfitRel)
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 200.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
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
	expectedProfitRel := expectedProfit / (200.0 * 50.0)                  // 0.24825

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitSingle != expectedProfitSingle {
		t.Errorf("Expected profit single $%.2f, got $%.2f", expectedProfitSingle, deal.ProfitSingle)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected profit rel %.5f, got %.5f", expectedProfitRel, deal.ProfitRel)
	}
}

func TestDealFactory_ShortPositionWithAbsoluteCommission(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 200.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(50).
		WithAbsoluteCommission(0.20).
		MakeDeal("GOOGL", ShortType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	expectedGrossProfit := (200.0 - 150.0) * 50                // $2500
	expectedCommission := 0.20 * 50                            // $10
	expectedProfit := expectedGrossProfit - expectedCommission // $2490
	expectedProfitSingle := (200.0 - 150.0) - 0.20             // $49.80
	expectedProfitRel := expectedProfit / (200.0 * 50.0)       // 0.249

	if deal.Profit != expectedProfit {
		t.Errorf("Expected profit $%.2f, got $%.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitSingle != expectedProfitSingle {
		t.Errorf("Expected profit single $%.2f, got $%.2f", expectedProfitSingle, deal.ProfitSingle)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected profit rel %.4f, got %.4f", expectedProfitRel, deal.ProfitRel)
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
				return f.WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).WithSize(100)
			},
			wantErr: "no in candles passed",
		},
		{
			name: "missing out price",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).WithSize(100)
			},
			wantErr: "no out candles passed",
		},
		{
			name: "missing size",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}})
			},
			wantErr: "no size passed",
		},
		{
			name: "invalid size - zero",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).WithSize(0)
			},
			wantErr: "size should be greater than 0, got 0",
		},
		{
			name: "invalid size - negative",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).WithSize(-10)
			},
			wantErr: "size should be greater than 0, got -10",
		},
		{
			name: "missing ticker",
			setup: func(f DealFactory) DealFactory {
				return f.WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).WithSize(100)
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
				WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: tt.inPrice}}).
				WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: tt.outPrice}}).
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		WithRelatedCommission(0.001).
		WithPositionPrices(prices).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// For long position: MFE = highest price - entry price, MAE = lowest price - entry price (negative)
	// MFE = (120 - 100) * 100 = 2000
	// MAE = (85 - 100) * 100 = -1500
	expectedMFE := (120.0 - 100.0) * 100 // $2000
	expectedMFERel := 20.0 / 100.0       // 0.20
	expectedMAE := (85.0 - 100.0) * 100  // -$1500
	expectedMAERel := -15.0 / 100.0      // -0.15

	if deal.MFE != expectedMFE {
		t.Errorf("Expected MFE $%.2f, got $%.2f", expectedMFE, deal.MFE)
	}

	if deal.MFERel != expectedMFERel {
		t.Errorf("Expected MFERel %.2f, got %.2f", expectedMFERel, deal.MFERel)
	}

	if deal.MAE != expectedMAE {
		t.Errorf("Expected MAE $%.2f, got $%.2f", expectedMAE, deal.MAE)
	}

	if deal.MAERel != expectedMAERel {
		t.Errorf("Expected MAERel %.2f, got %.2f", expectedMAERel, deal.MAERel)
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 200.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(50).
		WithAbsoluteCommission(0.15).
		WithPositionPrices(prices).
		MakeDeal("GOOGL", ShortType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// For short position: MFE = entry price - lowest price, MAE = entry price - highest price (negative)
	// MFE = (200 - 165) * 50 = $1750
	// MAE = (200 - 220) * 50 = -$1000
	expectedMFE := (200.0 - 165.0) * 50 // $1750
	expectedMFERel := 35.0 / 200.0      // 0.175
	expectedMAE := (200.0 - 220.0) * 50 // -$1000
	expectedMAERel := -20.0 / 200.0     // -0.10

	if deal.MFE != expectedMFE {
		t.Errorf("Expected MFE $%.2f, got $%.2f", expectedMFE, deal.MFE)
	}

	if deal.MFERel != expectedMFERel {
		t.Errorf("Expected MFERel %.3f, got %.3f", expectedMFERel, deal.MFERel)
	}

	if deal.MAE != expectedMAE {
		t.Errorf("Expected MAE $%.2f, got $%.2f", expectedMAE, deal.MAE)
	}

	if deal.MAERel != expectedMAERel {
		t.Errorf("Expected MAERel %.2f, got %.2f", expectedMAERel, deal.MAERel)
	}
}

func TestDealFactory_Reset(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// Configure factory
	factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 200.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 250.0}}).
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 80.0}}).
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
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
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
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

func TestDealFactory_WithMarginCommission(t *testing.T) {
	factory := NewFactory()

	// Position held for 30 days
	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 31, 0, 0, 0, 0, time.UTC) // 30 days later

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		WithMarginCommission(0.25). // 25% per year
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Calculate expected margin commission
	// margin = inPrice * size * rate * (days / 365)
	// margin = 100 * 100 * 0.25 * (30 / 365) = 205.4794520547945
	expectedMarginCommission := 100.0 * 100.0 * 0.25 * (30.0 / 365.0)

	// Use tolerance for float comparison
	if deal.Commission < expectedMarginCommission-0.01 || deal.Commission > expectedMarginCommission+0.01 {
		t.Errorf("Expected margin commission $%.2f, got $%.2f", expectedMarginCommission, deal.Commission)
	}
}

func TestDealFactory_WithMarginCommissionAndRelativeCommission(t *testing.T) {
	factory := NewFactory()

	// Position held for 60 days
	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 3, 2, 0, 0, 0, 0, time.UTC) // 60 days later

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		WithRelatedCommission(0.001). // 0.1% relative commission
		WithMarginCommission(0.25).   // 25% per year
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Relative commission = size * rate * (inPrice + outPrice)
	expectedRelCommission := 100.0 * 0.001 * (100.0 + 150.0) // $25

	// Margin commission = inPrice * size * rate * (days / 365)
	expectedMarginCommission := 100.0 * 100.0 * 0.25 * (60.0 / 365.0) // ~410.96

	expectedTotalCommission := expectedRelCommission + expectedMarginCommission

	// Use tolerance for float comparison
	if deal.Commission < expectedTotalCommission-0.01 || deal.Commission > expectedTotalCommission+0.01 {
		t.Errorf("Expected total commission $%.2f, got $%.2f", expectedTotalCommission, deal.Commission)
	}
}

func TestDealFactory_WithMarginCommissionZeroDays(t *testing.T) {
	factory := NewFactory()

	// Same day - 0 days
	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		WithMarginCommission(0.25). // 25% per year
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Margin commission should be 0 when diffDays <= 0
	if deal.Commission != 0 {
		t.Errorf("Expected 0 commission for 0 days, got $%.2f", deal.Commission)
	}
}

func TestDealFactory_DailyMFEMAE_LongPosition(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 5, 0, 0, 0, 0, time.UTC)

	// Minute candles for multiple days
	// Day 1 (Jan 1): high=110, low=95 -> MFE=10, MAE=5
	// Day 2 (Jan 2): high=120, low=90 -> MFE=20, MAE=10
	// Day 3 (Jan 3): high=115, low=85 -> MFE=15, MAE=15
	prices := []*store.PriceCandle{
		// Day 1 - multiple minutes
		{Datetime: time.Date(2023, 1, 1, 9, 30, 0, 0, time.UTC), High: 105.0, Low: 98.0, Close: 100.0},
		{Datetime: time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC), High: 110.0, Low: 95.0, Close: 105.0},
		{Datetime: time.Date(2023, 1, 1, 10, 30, 0, 0, time.UTC), High: 108.0, Low: 97.0, Close: 102.0},
		// Day 2
		{Datetime: time.Date(2023, 1, 2, 9, 30, 0, 0, time.UTC), High: 115.0, Low: 92.0, Close: 110.0},
		{Datetime: time.Date(2023, 1, 2, 10, 0, 0, 0, time.UTC), High: 120.0, Low: 90.0, Close: 115.0},
		{Datetime: time.Date(2023, 1, 2, 10, 30, 0, 0, time.UTC), High: 118.0, Low: 95.0, Close: 100.0},
		// Day 3
		{Datetime: time.Date(2023, 1, 3, 9, 30, 0, 0, time.UTC), High: 115.0, Low: 85.0, Close: 90.0},
		{Datetime: time.Date(2023, 1, 3, 10, 0, 0, 0, time.UTC), High: 110.0, Low: 88.0, Close: 95.0},
	}

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 110.0}}).
		WithSize(100).
		WithPositionPrices(prices).
		WithDailyMFEMAE().
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Check DailyMFE (daily high - entry price)
	if len(deal.DailyMFE) != 3 {
		t.Fatalf("Expected 3 daily MFE values, got %d", len(deal.DailyMFE))
	}

	// Day 1: max high = 110, MFE = 110 - 100 = 10
	if deal.DailyMFE[0] != 10.0 {
		t.Errorf("Expected DailyMFE[0] = 10.0, got %.2f", deal.DailyMFE[0])
	}

	// Day 2: max high = 120, MFE = 120 - 100 = 20
	if deal.DailyMFE[1] != 20.0 {
		t.Errorf("Expected DailyMFE[1] = 20.0, got %.2f", deal.DailyMFE[1])
	}

	// Day 3: max high = 115, MFE = 115 - 100 = 15
	if deal.DailyMFE[2] != 15.0 {
		t.Errorf("Expected DailyMFE[2] = 15.0, got %.2f", deal.DailyMFE[2])
	}

	// Check DailyMAE (entry price - daily low)
	// Day 1: min low = 95, MAE = 100 - 95 = 5
	if deal.DailyMAE[0] != 5.0 {
		t.Errorf("Expected DailyMAE[0] = 5.0, got %.2f", deal.DailyMAE[0])
	}

	// Day 2: min low = 90, MAE = 100 - 90 = 10
	if deal.DailyMAE[1] != 10.0 {
		t.Errorf("Expected DailyMAE[1] = 10.0, got %.2f", deal.DailyMAE[1])
	}

	// Day 3: min low = 85, MAE = 100 - 85 = 15
	if deal.DailyMAE[2] != 15.0 {
		t.Errorf("Expected DailyMAE[2] = 15.0, got %.2f", deal.DailyMAE[2])
	}
}

func TestDealFactory_DailyMFEMAE_ShortPosition(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 3, 0, 0, 0, 0, time.UTC)

	// Entry price = 200 for short
	prices := []*store.PriceCandle{
		// Day 1: high=210, low=190 -> MFE = 200-190=10, MAE = 210-200=10
		{Datetime: time.Date(2023, 1, 1, 9, 30, 0, 0, time.UTC), High: 210.0, Low: 195.0, Close: 200.0},
		{Datetime: time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC), High: 205.0, Low: 190.0, Close: 195.0},
		// Day 2: high=220, low=180 -> MFE = 200-180=20, MAE = 220-200=20
		{Datetime: time.Date(2023, 1, 2, 9, 30, 0, 0, time.UTC), High: 220.0, Low: 185.0, Close: 200.0},
		{Datetime: time.Date(2023, 1, 2, 10, 0, 0, 0, time.UTC), High: 215.0, Low: 180.0, Close: 190.0},
	}

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 200.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 180.0}}).
		WithSize(50).
		WithPositionPrices(prices).
		WithDailyMFEMAE().
		MakeDeal("GOOGL", ShortType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Check DailyMFE for short (entry - daily low)
	if len(deal.DailyMFE) != 2 {
		t.Fatalf("Expected 2 daily MFE values, got %d", len(deal.DailyMFE))
	}

	// Day 1: min low = 190, MFE = 200 - 190 = 10
	if deal.DailyMFE[0] != 10.0 {
		t.Errorf("Expected DailyMFE[0] = 10.0, got %.2f", deal.DailyMFE[0])
	}

	// Day 2: min low = 180, MFE = 200 - 180 = 20
	if deal.DailyMFE[1] != 20.0 {
		t.Errorf("Expected DailyMFE[1] = 20.0, got %.2f", deal.DailyMFE[1])
	}

	// Check DailyMAE for short (daily high - entry)
	// Day 1: max high = 210, MAE = 210 - 200 = 10
	if deal.DailyMAE[0] != 10.0 {
		t.Errorf("Expected DailyMAE[0] = 10.0, got %.2f", deal.DailyMAE[0])
	}

	// Day 2: max high = 220, MAE = 220 - 200 = 20
	if deal.DailyMAE[1] != 20.0 {
		t.Errorf("Expected DailyMAE[1] = 20.0, got %.2f", deal.DailyMAE[1])
	}
}

func TestDealFactory_DailyMFEMAE_EmptyPrices(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 5, 0, 0, 0, 0, time.UTC)

	// No price history
	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 110.0}}).
		WithSize(100).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	if deal.DailyMFE != nil {
		t.Errorf("Expected DailyMFE nil, got %v", deal.DailyMFE)
	}

	if deal.DailyMAE != nil {
		t.Errorf("Expected DailyMAE nil, got %v", deal.DailyMAE)
	}
}

func TestDealFactory_DailyMFEMAE_NegativeMovement(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC)

	// Price always below entry (for long) - should return 0 for MFE
	// Entry = 100, daily high = 95, daily low = 85
	prices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 1, 1, 9, 30, 0, 0, time.UTC), High: 95.0, Low: 88.0, Close: 90.0},
		{Datetime: time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC), High: 92.0, Low: 85.0, Close: 88.0},
	}

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 90.0}}).
		WithSize(100).
		WithPositionPrices(prices).
		WithDailyMFEMAE().
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// For long: daily high (95) - entry (100) = -5, should be 0
	if deal.DailyMFE[0] != 0.0 {
		t.Errorf("Expected DailyMFE = 0 for negative movement, got %.2f", deal.DailyMFE[0])
	}

	// MAE should be calculated normally: entry (100) - daily low (85) = 15
	if deal.DailyMAE[0] != 15.0 {
		t.Errorf("Expected DailyMAE = 15.0, got %.2f", deal.DailyMAE[0])
	}
}

func TestDealFactory_DailyMFEMAE_SingleMinuteCandle(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC)

	// Single minute candle for a day
	prices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC), High: 110.0, Low: 95.0, Close: 105.0},
	}

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 110.0}}).
		WithSize(100).
		WithPositionPrices(prices).
		WithDailyMFEMAE().
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Day 1: high=110, low=95
	// MFE = 110 - 100 = 10
	if deal.DailyMFE[0] != 10.0 {
		t.Errorf("Expected DailyMFE = 10.0, got %.2f", deal.DailyMFE[0])
	}

	// MAE = 100 - 95 = 5
	if deal.DailyMAE[0] != 5.0 {
		t.Errorf("Expected DailyMAE = 5.0, got %.2f", deal.DailyMAE[0])
	}
}

func TestDealFactory_Slippage_LongPosition(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 1, 14, 0, 0, 0, time.UTC)

	// Entry: 10:00, expected price = 100
	// Candles after entry with volumes (for slippage calculation)
	// First candle: High=101 (worst for LONG), Vol=50
	// Second candle: High=102, Vol=50
	// Total volume = 100, size = 100
	// Avg price = (101*50 + 102*50) / 100 = 101.5
	// Slippage = (101.5 - 100) * 100 = 150
	inCandles := []*store.PriceCandle{
		{Datetime: inDate, Close: 100.0, High: 100.0, Low: 100.0, Vol: 0}, // Entry candle (no volume)
		{Datetime: time.Date(2023, 1, 1, 10, 30, 0, 0, time.UTC), High: 101.0, Low: 99.0, Vol: 50},
		{Datetime: time.Date(2023, 1, 1, 11, 0, 0, 0, time.UTC), High: 102.0, Low: 100.0, Vol: 50},
	}

	outCandles := []*store.PriceCandle{
		{Datetime: outDate, Close: 150.0, High: 150.0, Low: 150.0, Vol: 0}, // Exit candle
		{Datetime: time.Date(2023, 1, 1, 14, 30, 0, 0, time.UTC), High: 152.0, Low: 148.0, Vol: 50},
	}

	deal, err := factory.
		WithInPrice(inCandles).
		WithOutPrice(outCandles).
		WithSize(100).
		WithSlippage().
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Entry slippage: (101.5 - 100) * 100 = 150
	// Exit slippage: (150 - 150) * 100 = 0 (price matches exactly)
	expectedSlippageIn := 150.0
	expectedTotalSlippage := 150.0
	expectedSlippageRel := 150.0 / (100.0 * 100.0) // 0.015

	if deal.SlippageIn != expectedSlippageIn {
		t.Errorf("Expected SlippageIn %.2f, got %.2f", expectedSlippageIn, deal.SlippageIn)
	}

	if deal.Slippage != expectedTotalSlippage {
		t.Errorf("Expected Slippage %.2f, got %.2f", expectedTotalSlippage, deal.Slippage)
	}

	if deal.SlippageRel != expectedSlippageRel {
		t.Errorf("Expected SlippageRel %.3f, got %.3f", expectedSlippageRel, deal.SlippageRel)
	}

	// Check that Profit accounts for slippage
	// Gross profit = (150 - 100) * 100 = 5000
	// Commission = 100 * 0.001 * (100 + 150) = 25 (default relative commission is 0 when not set)
	// Slippage = 150
	// Net profit = 5000 - 25 - 150 = 4825
	// ProfitRel = 4850 / 10000 = 0.485
	expectedProfit := 5000.0 - 150.0 // Without commission (not set), just slippage
	expectedProfitRel := expectedProfit / (100.0 * 100.0)

	if deal.Profit != expectedProfit {
		t.Errorf("Expected Profit %.2f, got %.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected ProfitRel %.3f, got %.3f", expectedProfitRel, deal.ProfitRel)
	}
}

func TestDealFactory_Slippage_ShortPosition(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 1, 14, 0, 0, 0, time.UTC)

	// For SHORT: sell at Low (worst price when selling)
	// Entry: 10:00, expected price = 100
	// First candle: Low=99 (worst for SHORT sell), Vol=50
	// Second candle: Low=98, Vol=50
	// Total volume = 100
	// Avg price = (99*50 + 98*50) / 100 = 98.5
	// Slippage = (100 - 98.5) * 100 = 150
	// Exit: 14:00, expected price = 50
	// First candle: Low=48, Vol=50 (14:30)
	// Second candle: Low=47, Vol=50 (15:00)
	// Avg exit price = (48+47)/2 = 47.5
	// Slippage = (50 - 47.5) * 100 = 250
	inCandles := []*store.PriceCandle{
		{Datetime: inDate, Close: 100.0, High: 100.0, Low: 100.0, Vol: 0}, // Entry candle (no volume)
		{Datetime: time.Date(2023, 1, 1, 10, 30, 0, 0, time.UTC), High: 101.0, Low: 99.0, Vol: 50},
		{Datetime: time.Date(2023, 1, 1, 11, 0, 0, 0, time.UTC), High: 100.0, Low: 98.0, Vol: 50},
	}

	outCandles := []*store.PriceCandle{
		{Datetime: outDate, Close: 50.0, High: 50.0, Low: 50.0, Vol: 0}, // Exit candle
		{Datetime: time.Date(2023, 1, 1, 14, 30, 0, 0, time.UTC), High: 52.0, Low: 48.0, Vol: 50},
		{Datetime: time.Date(2023, 1, 1, 15, 0, 0, 0, time.UTC), High: 51.0, Low: 47.0, Vol: 50},
	}

	deal, err := factory.
		WithInPrice(inCandles).
		WithOutPrice(outCandles).
		WithSize(100).
		WithSlippage().
		MakeDeal("AAPL", ShortType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Entry slippage for SHORT: (100 - 98.5) * 100 = 150
	// Exit slippage for SHORT: (50 - 47.5) * 100 = 250
	expectedSlippageIn := 150.0
	expectedSlippageOut := 250.0
	expectedTotalSlippage := 400.0

	if deal.SlippageIn != expectedSlippageIn {
		t.Errorf("Expected SlippageIn %.2f, got %.2f", expectedSlippageIn, deal.SlippageIn)
	}

	if deal.SlippageOut != expectedSlippageOut {
		t.Errorf("Expected SlippageOut %.2f, got %.2f", expectedSlippageOut, deal.SlippageOut)
	}

	if deal.Slippage != expectedTotalSlippage {
		t.Errorf("Expected Slippage %.2f, got %.2f", expectedTotalSlippage, deal.Slippage)
	}

	// Check that Profit accounts for slippage
	// Gross profit for SHORT = (100 - 50) * 100 = 5000
	// Slippage = 400
	// Net profit = 5000 - 400 = 4600
	// ProfitRel = 4600 / 10000 = 0.46
	expectedProfit := 5000.0 - 400.0
	expectedProfitRel := expectedProfit / (100.0 * 100.0)

	if deal.Profit != expectedProfit {
		t.Errorf("Expected Profit %.2f, got %.2f", expectedProfit, deal.Profit)
	}

	if deal.ProfitRel != expectedProfitRel {
		t.Errorf("Expected ProfitRel %.2f, got %.2f", expectedProfitRel, deal.ProfitRel)
	}
}

func TestDealFactory_Slippage_Disabled(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 1, 14, 0, 0, 0, time.UTC)

	// Entry and exit candles without volume data
	inCandles := []*store.PriceCandle{
		{Datetime: inDate, Close: 100.0, High: 100.0, Low: 100.0, Vol: 0},
	}
	outCandles := []*store.PriceCandle{
		{Datetime: outDate, Close: 150.0, High: 150.0, Low: 150.0, Vol: 0},
	}

	// Without WithSlippage()
	deal, err := factory.
		WithInPrice(inCandles).
		WithOutPrice(outCandles).
		WithSize(100).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Slippage should be 0 when not enabled
	if deal.Slippage != 0 {
		t.Errorf("Expected Slippage 0, got %.2f", deal.Slippage)
	}

	if deal.SlippageRel != 0 {
		t.Errorf("Expected SlippageRel 0, got %.2f", deal.SlippageRel)
	}
}

func TestDealFactory_Slippage_InsufficientVolume(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 1, 14, 0, 0, 0, time.UTC)

	// Total volume after entry = 50, but size = 100
	// Should return 0 slippage
	inCandles := []*store.PriceCandle{
		{Datetime: inDate, Close: 100.0, High: 100.0, Low: 100.0, Vol: 0},
		{Datetime: time.Date(2023, 1, 1, 10, 30, 0, 0, time.UTC), High: 101.0, Low: 99.0, Vol: 50},
	}
	outCandles := []*store.PriceCandle{
		{Datetime: outDate, Close: 150.0, High: 150.0, Low: 150.0, Vol: 0},
	}

	deal, err := factory.
		WithInPrice(inCandles).
		WithOutPrice(outCandles).
		WithSize(100).
		WithSlippage().
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Slippage should be 0 when insufficient volume
	if deal.Slippage != 0 {
		t.Errorf("Expected Slippage 0 for insufficient volume, got %.2f", deal.Slippage)
	}
}

func TestDealFactory_Slippage_EmptyPrices(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 1, 14, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		WithSlippage().
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Slippage should be 0 with no price history
	if deal.Slippage != 0 {
		t.Errorf("Expected Slippage 0 for empty prices, got %.2f", deal.Slippage)
	}
}

func TestDealFactory_Slippage_Reset(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 1, 14, 0, 0, 0, time.UTC)

	inCandles := []*store.PriceCandle{
		{Datetime: inDate, Close: 100.0, High: 100.0, Low: 100.0, Vol: 0},
		{Datetime: time.Date(2023, 1, 1, 10, 30, 0, 0, time.UTC), High: 101.0, Low: 99.0, Vol: 50},
	}
	outCandles := []*store.PriceCandle{
		{Datetime: outDate, Close: 150.0, High: 150.0, Low: 150.0, Vol: 0},
	}

	// Enable slippage
	factory.
		WithInPrice(inCandles).
		WithOutPrice(outCandles).
		WithSize(100).
		WithSlippage()

	// Reset factory
	factory.Reset()

	// Create deal without slippage
	deal, err := factory.
		WithInPrice(inCandles).
		WithOutPrice(outCandles).
		WithSize(100).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Slippage should be 0 after reset
	if deal.Slippage != 0 {
		t.Errorf("Expected Slippage 0 after reset, got %.2f", deal.Slippage)
	}
}

func TestDealFactory_Slippage_Clone(t *testing.T) {
	factory := NewFactory()

	inDate := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 1, 1, 14, 0, 0, 0, time.UTC)

	inCandles := []*store.PriceCandle{
		{Datetime: inDate, Close: 100.0, High: 100.0, Low: 100.0, Vol: 0},
		{Datetime: time.Date(2023, 1, 1, 10, 30, 0, 0, time.UTC), High: 101.0, Low: 99.0, Vol: 50},
	}
	outCandles := []*store.PriceCandle{
		{Datetime: outDate, Close: 150.0, High: 150.0, Low: 150.0, Vol: 0},
	}

	// Enable slippage
	original := factory.
		WithInPrice(inCandles).
		WithOutPrice(outCandles).
		WithSize(100).
		WithSlippage()

	// Clone the factory
	cloned := original.Clone()

	// Create deal from original
	originalDeal, err := original.MakeDeal("AAPL", LongType)
	if err != nil {
		t.Fatalf("Failed to create original deal: %v", err)
	}

	// Create deal from cloned
	clonedDeal, err := cloned.MakeDeal("AAPL", LongType)
	if err != nil {
		t.Fatalf("Failed to create cloned deal: %v", err)
	}

	// Both should have slippage calculated
	if originalDeal.Slippage != clonedDeal.Slippage {
		t.Errorf("Expected same slippage, original: %.2f, cloned: %.2f", originalDeal.Slippage, clonedDeal.Slippage)
	}
}

func TestDealFactory_WithExecutionID(t *testing.T) {
	factory := NewFactory()

	executionID := "550e8400-e29b-41d4-a716-446655440000"

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		WithExecutionID(executionID).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	if deal.ExecutionID != executionID {
		t.Errorf("Expected execution ID %s, got %s", executionID, deal.ExecutionID)
	}
}

func TestDealFactory_WithExecutionID_AfterReset(t *testing.T) {
	factory := NewFactory()

	executionID := "550e8400-e29b-41d4-a716-446655440000"

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// First deal with execution ID
	_, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		WithExecutionID(executionID).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create first deal: %v", err)
	}

	// Reset and create second deal without execution ID
	factory.Reset()

	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		MakeDeal("GOOGL", LongType)

	if err != nil {
		t.Fatalf("Failed to create second deal: %v", err)
	}

	// Second deal should not have execution ID
	if deal.ExecutionID != "" {
		t.Errorf("Expected empty execution ID after reset, got %s", deal.ExecutionID)
	}
}

func TestDealFactory_WithExecutionID_Clone(t *testing.T) {
	factory := NewFactory()

	executionID := "550e8400-e29b-41d4-a716-446655440000"

	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// Set execution ID
	factory.WithExecutionID(executionID)

	// Clone
	clonedFactory := factory.Clone()

	// Create deal with cloned factory
	deal, err := clonedFactory.
		WithInPrice([]*store.PriceCandle{{Datetime: inDate, Close: 100.0}}).
		WithOutPrice([]*store.PriceCandle{{Datetime: outDate, Close: 150.0}}).
		WithSize(100).
		MakeDeal("AAPL", LongType)

	if err != nil {
		t.Fatalf("Failed to create deal: %v", err)
	}

	// Cloned factory should have execution ID
	if deal.ExecutionID != executionID {
		t.Errorf("Expected execution ID %s, got %s", executionID, deal.ExecutionID)
	}
}

func TestDealFactory_Metadata_DefensiveCopies(t *testing.T) {
	metadata := json.RawMessage(`{"signal_at":"2026-10-02T14:00:00Z","nested":{"count":5}}`)
	factory := NewFactory().
		WithInPrice([]*store.PriceCandle{{Close: 100}}).
		WithOutPrice([]*store.PriceCandle{{Close: 110}}).
		WithSize(1).
		WithMetadata(metadata)

	cloned := factory.Clone()
	metadata[2] = 'X'

	deal, err := factory.MakeDeal("SBER", LongType)
	if err != nil {
		t.Fatalf("MakeDeal() error = %v", err)
	}
	if !json.Valid(deal.Metadata) {
		t.Fatalf("deal metadata was aliased with input: %q", deal.Metadata)
	}

	deal.Metadata[2] = 'Y'
	secondDeal, err := factory.MakeDeal("SBER", LongType)
	if err != nil {
		t.Fatalf("second MakeDeal() error = %v", err)
	}
	if !json.Valid(secondDeal.Metadata) {
		t.Fatalf("factory metadata was aliased with deal: %q", secondDeal.Metadata)
	}

	originalFactory := factory.(*dealFactory)
	clonedFactory := cloned.(*dealFactory)
	originalFactory.metadata[2] = 'Z'
	if !json.Valid(clonedFactory.metadata) {
		t.Fatalf("clone metadata was aliased with original: %q", clonedFactory.metadata)
	}
}

func TestDealFactory_Metadata_ValidationAndReset(t *testing.T) {
	factory := NewFactory().
		WithInPrice([]*store.PriceCandle{{Close: 100}}).
		WithOutPrice([]*store.PriceCandle{{Close: 110}}).
		WithSize(1).
		WithMetadata(json.RawMessage(`{"broken":`))

	if _, err := factory.MakeDeal("SBER", LongType); err == nil {
		t.Fatal("MakeDeal() expected invalid metadata error")
	}

	factory.Reset()
	deal, err := factory.
		WithInPrice([]*store.PriceCandle{{Close: 100}}).
		WithOutPrice([]*store.PriceCandle{{Close: 110}}).
		WithSize(1).
		MakeDeal("SBER", LongType)
	if err != nil {
		t.Fatalf("MakeDeal() after Reset error = %v", err)
	}
	if len(deal.Metadata) != 0 {
		t.Fatalf("Metadata after Reset = %q, want empty", deal.Metadata)
	}
}

func TestDealFactory_FixedSlippage_LongShortAndCommission(t *testing.T) {
	tests := []struct {
		name     string
		dealType DealType
		inPrice  float64
		outPrice float64
	}{
		{name: "long", dealType: LongType, inPrice: 100, outPrice: 110},
		{name: "short", dealType: ShortType, inPrice: 110, outPrice: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const (
				size       = int64(4)
				fixed      = 1.5
				commission = 2.0
			)
			deal, err := NewFactory().
				WithInPrice([]*store.PriceCandle{{Close: tt.inPrice}}).
				WithOutPrice([]*store.PriceCandle{{Close: tt.outPrice}}).
				WithSize(size).
				WithAbsoluteCommission(commission).
				WithFixedSlippagePerContract(fixed).
				MakeDeal("SBER", tt.dealType)
			if err != nil {
				t.Fatalf("MakeDeal() error = %v", err)
			}

			if deal.SlippageIn != fixed*float64(size) || deal.SlippageOut != fixed*float64(size) {
				t.Fatalf("side slippage = (%v, %v), want (%v, %v)", deal.SlippageIn, deal.SlippageOut, fixed*float64(size), fixed*float64(size))
			}
			if deal.Slippage != fixed*float64(size)*2 {
				t.Fatalf("Slippage = %v, want %v", deal.Slippage, fixed*float64(size)*2)
			}
			if deal.SlippageInRel != fixed/tt.inPrice || deal.SlippageOutRel != fixed/tt.outPrice {
				t.Fatalf("relative side slippage = (%v, %v)", deal.SlippageInRel, deal.SlippageOutRel)
			}
			if deal.SlippageRel != fixed*2/tt.inPrice {
				t.Fatalf("SlippageRel = %v, want %v", deal.SlippageRel, fixed*2/tt.inPrice)
			}
			if deal.Commission != commission*float64(size) {
				t.Fatalf("Commission = %v, want %v", deal.Commission, commission*float64(size))
			}
			if deal.Profit != 20 || deal.ProfitSingle != 5 {
				t.Fatalf("profit = (%v, %v), want (20, 5)", deal.Profit, deal.ProfitSingle)
			}
		})
	}
}

func TestDealFactory_FixedSlippage_ValidationAndZero(t *testing.T) {
	newFactory := func() DealFactory {
		return NewFactory().
			WithInPrice([]*store.PriceCandle{{Close: 100}}).
			WithOutPrice([]*store.PriceCandle{{Close: 110}}).
			WithSize(2)
	}

	if _, err := newFactory().WithFixedSlippagePerContract(-1).MakeDeal("SBER", LongType); err == nil {
		t.Fatal("MakeDeal() expected negative fixed slippage error")
	}
	if _, err := newFactory().WithSlippage().WithFixedSlippagePerContract(1).MakeDeal("SBER", LongType); err == nil {
		t.Fatal("MakeDeal() expected conflicting slippage modes error")
	}
	deal, err := newFactory().WithFixedSlippagePerContract(0).MakeDeal("SBER", LongType)
	if err != nil {
		t.Fatalf("MakeDeal() with zero fixed slippage error = %v", err)
	}
	if deal.Slippage != 0 || deal.Profit != 20 || deal.ProfitSingle != 10 {
		t.Fatalf("zero fixed slippage changed baseline: %+v", deal)
	}
}

func TestDealFactory_FixedSlippage_ResetAndClone(t *testing.T) {
	factory := NewFactory().
		WithInPrice([]*store.PriceCandle{{Close: 100}}).
		WithOutPrice([]*store.PriceCandle{{Close: 110}}).
		WithSize(2).
		WithFixedSlippagePerContract(1)
	cloned := factory.Clone()

	originalFactory := factory.(*dealFactory)
	clonedFactory := cloned.(*dealFactory)
	*originalFactory.fixedSlippagePerContract = 3
	cloneDeal, err := cloned.MakeDeal("SBER", LongType)
	if err != nil {
		t.Fatalf("clone MakeDeal() error = %v", err)
	}
	if cloneDeal.Slippage != 4 {
		t.Fatalf("clone Slippage = %v, want 4", cloneDeal.Slippage)
	}

	factory.Reset()
	resetDeal, err := factory.
		WithInPrice([]*store.PriceCandle{{Close: 100}}).
		WithOutPrice([]*store.PriceCandle{{Close: 110}}).
		WithSize(2).
		MakeDeal("SBER", LongType)
	if err != nil {
		t.Fatalf("MakeDeal() after Reset error = %v", err)
	}
	if resetDeal.Slippage != 0 || resetDeal.ProfitSingle != 10 {
		t.Fatalf("Reset retained fixed slippage: %+v", resetDeal)
	}
	if clonedFactory.fixedSlippagePerContract == originalFactory.fixedSlippagePerContract {
		t.Fatal("clone fixed slippage pointer aliases original")
	}
}

func TestDealFactory_FixedSlippage_DoesNotUsePriceStep(t *testing.T) {
	priceStep := 0.01
	deal, err := NewFactory().
		WithInPrice([]*store.PriceCandle{{Close: 100}}).
		WithOutPrice([]*store.PriceCandle{{Close: 101}}).
		WithSize(1).
		WithSecurity(&store.Security{Supertype: string(store.FuturesSecurityType), PriceStep: &priceStep}).
		WithFixedSlippagePerContract(0.5).
		MakeDeal("Si", LongType)
	if err != nil {
		t.Fatalf("MakeDeal() error = %v", err)
	}
	if deal.SlippageIn != 0.5 || deal.SlippageOut != 0.5 || deal.Slippage != 1 {
		t.Fatalf("fixed slippage was converted by price step: %+v", deal)
	}
}
