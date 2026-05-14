package deals

import (
	"fmt"
	"sort"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// DealFactory defines the interface for creating deals with builder pattern
type DealFactory interface {
	// WithRelatedCommission sets relative commission in percentage, where 1 = 100%
	WithRelatedCommission(rate float64) DealFactory
	// WithMarginCommission sets margin commission in % per year, where 1 = 100%
	WithMarginCommission(rate float64) DealFactory
	// WithAbsoluteCommission sets absolute commission per unit
	WithAbsoluteCommission(commission float64) DealFactory
	// WithInPrice sets entry price and date
	WithInPrice(date time.Time, price float64) DealFactory
	// WithOutPrice sets exit price and date
	WithOutPrice(date time.Time, price float64) DealFactory
	// WithSize sets position size
	WithSize(size int64) DealFactory
	// WithPositionPrices sets the price history between entry and exit
	WithPositionPrices(prices []*store.PriceCandle) DealFactory
	// MakeDeal creates a new Deal with all configured parameters
	MakeDeal(ticker string, dealType DealType) (*Deal, error)
	// Reset resets all configured parameters to create a new deal
	Reset() DealFactory
	// Clone creates a copy of the factory with all current settings
	Clone() DealFactory
}

// dealFactory implements the DealFactory interface
type dealFactory struct {
	commissionRate       *float64
	marginCommissionRate *float64
	absoluteCommission   *float64 // Commission per unit
	inDate               *time.Time
	inPrice              *float64
	outDate              *time.Time
	outPrice             *float64
	size                 *int64
	prices               []*store.PriceCandle // Price history between entry and exit
}

// NewFactory creates a new DealFactory instance
func NewFactory() DealFactory {
	return &dealFactory{
		prices: make([]*store.PriceCandle, 0),
	}
}

// WithRelatedCommission sets relative commission in percentage, where 1 = 100%
func (f *dealFactory) WithRelatedCommission(rate float64) DealFactory {
	f.commissionRate = &rate
	return f
}

// WithMarginCommission sets margin commission in % per year, where 1 = 100%
func (f *dealFactory) WithMarginCommission(rate float64) DealFactory {
	f.marginCommissionRate = &rate
	return f
}

// WithAbsoluteCommission sets absolute commission per unit
func (f *dealFactory) WithAbsoluteCommission(commission float64) DealFactory {
	f.absoluteCommission = &commission
	return f
}

// WithInPrice sets entry price and date
func (f *dealFactory) WithInPrice(date time.Time, price float64) DealFactory {
	f.inDate = &date
	f.inPrice = &price
	return f
}

// WithOutPrice sets exit price and date
func (f *dealFactory) WithOutPrice(date time.Time, price float64) DealFactory {
	f.outDate = &date
	f.outPrice = &price
	return f
}

// WithSize sets position size
func (f *dealFactory) WithSize(size int64) DealFactory {
	f.size = &size
	return f
}

// WithPositionPrices sets the price history between entry and exit
func (f *dealFactory) WithPositionPrices(prices []*store.PriceCandle) DealFactory {
	f.prices = prices
	return f
}

// Reset resets all configured parameters to create a new deal
func (f *dealFactory) Reset() DealFactory {
	f.commissionRate = nil
	f.absoluteCommission = nil
	f.inDate = nil
	f.inPrice = nil
	f.outDate = nil
	f.outPrice = nil
	f.size = nil
	f.prices = make([]*store.PriceCandle, 0)
	return f
}

// Clone creates a copy of the factory with all current settings
func (f *dealFactory) Clone() DealFactory {
	clone := &dealFactory{
		prices: make([]*store.PriceCandle, len(f.prices)),
	}

	if f.commissionRate != nil {
		rate := *f.commissionRate
		clone.commissionRate = &rate
	}

	if f.absoluteCommission != nil {
		comm := *f.absoluteCommission
		clone.absoluteCommission = &comm
	}

	if f.marginCommissionRate != nil {
		comm := *f.marginCommissionRate
		clone.marginCommissionRate = &comm
	}

	if f.inDate != nil {
		date := *f.inDate
		clone.inDate = &date
	}

	if f.inPrice != nil {
		price := *f.inPrice
		clone.inPrice = &price
	}

	if f.outDate != nil {
		date := *f.outDate
		clone.outDate = &date
	}

	if f.outPrice != nil {
		price := *f.outPrice
		clone.outPrice = &price
	}

	if f.size != nil {
		s := *f.size
		clone.size = &s
	}

	copy(clone.prices, f.prices)

	return clone
}

// validate checks if all required parameters are set
func (f *dealFactory) validate() error {
	if f.inDate == nil || f.inPrice == nil {
		return fmt.Errorf("no in date or price passed")
	}

	if f.outDate == nil || f.outPrice == nil {
		return fmt.Errorf("no out date or price passed")
	}

	if f.size == nil {
		return fmt.Errorf("no size passed")
	}

	if *f.size <= 0 {
		return fmt.Errorf("size should be greater than 0, got %d", *f.size)
	}

	return nil
}

// calculateCommission calculates total commission for the deal
func (f *dealFactory) calculateCommission(inPrice, outPrice float64, size int64) float64 {
	var commission, realMarginComms float64

	if f.absoluteCommission != nil {
		// Absolute commission per unit multiplied by size
		commission = *f.absoluteCommission * float64(size)
	} else if f.commissionRate != nil {
		// Relative commission: usually paid on both entry and exit
		// Commission = size * rate * (entry price + exit price)
		commission = float64(size) * *f.commissionRate * (inPrice + outPrice)
	}

	if f.marginCommissionRate != nil {
		diffTimestamp := f.outDate.Unix() - f.inDate.Unix()
		diffDays := int(diffTimestamp / (60 * 60 * 24))

		if diffDays > 0 {
			realMarginComms = inPrice * float64(size) * *f.marginCommissionRate / (365 / float64(diffDays))
		}
	}

	return commission + realMarginComms
}

// calculateDailyMFEMAE calculates daily MFE and MAE for each day of holding the position
// f.prices contains minute-level candles, so we aggregate them by day
func (f *dealFactory) calculateDailyMFEMAE(dealType DealType, inPrice float64) (dailyMFE, dailyMAE []float64) {
	if len(f.prices) == 0 {
		return nil, nil
	}

	// Group minute candles by day
	dailyData := make(map[time.Time]struct {
		high float64
		low  float64
	})

	for _, price := range f.prices {
		day := price.Datetime.Truncate(24 * time.Hour)
		if existing, ok := dailyData[day]; ok {
			if price.High > existing.high {
				existing.high = price.High
			}
			if price.Low < existing.low || existing.low == 0 {
				existing.low = price.Low
			}
			dailyData[day] = existing
		} else {
			dailyData[day] = struct {
				high float64
				low  float64
			}{high: price.High, low: price.Low}
		}
	}

	// Sort days and calculate MFE/MAE
	days := make([]time.Time, 0, len(dailyData))
	for day := range dailyData {
		days = append(days, day)
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })

	dailyMFE = make([]float64, 0, len(days))
	dailyMAE = make([]float64, 0, len(days))

	switch dealType {
	case LongType:
		for _, day := range days {
			data := dailyData[day]
			// MFE: profit if exited at high of the day
			mfe := data.high - inPrice
			if mfe < 0 {
				mfe = 0
			}
			dailyMFE = append(dailyMFE, mfe)

			// MAE: loss if exited at low of the day
			mae := inPrice - data.low
			if mae < 0 {
				mae = 0
			}
			dailyMAE = append(dailyMAE, mae)
		}

	case ShortType:
		for _, day := range days {
			data := dailyData[day]
			// MFE: profit if exited at low of the day
			mfe := inPrice - data.low
			if mfe < 0 {
				mfe = 0
			}
			dailyMFE = append(dailyMFE, mfe)

			// MAE: loss if exited at high of the day
			mae := data.high - inPrice
			if mae < 0 {
				mae = 0
			}
			dailyMAE = append(dailyMAE, mae)
		}
	}

	return dailyMFE, dailyMAE
}

// calculateMFEMAE calculates Maximum Favorable Excursion and Maximum Adverse Excursion
func (f *dealFactory) calculateMFEMAE(dealType DealType, inPrice float64) (mfe, mfeSingle, mfeRel, mae, maeSingle, maeRel float64, mfeDate, maeDate time.Time) {
	if len(f.prices) == 0 {
		return 0, 0, 0, 0, 0, 0, time.Time{}, time.Time{}
	}

	var maxProfit float64 = 0
	var maxLoss float64 = 0

	switch dealType {
	case LongType:
		// For long positions:
		// MFE = maximum price increase from entry (highest price - entry price)
		// MAE = maximum price decrease from entry (entry price - lowest price)
		highestPrice := inPrice
		lowestPrice := inPrice

		for _, price := range f.prices {
			// Use high price for MFE (favorable movement)
			if price.High > highestPrice {
				highestPrice = price.High
				mfeDate = price.Datetime
			}
			// Use low price for MAE (adverse movement)
			if price.Low < lowestPrice {
				lowestPrice = price.Low
				maeDate = price.Datetime
			}
		}

		// Calculate MFE (maximum profit during trade)
		maxProfit = highestPrice - inPrice

		// Calculate MAE (maximum loss during trade)
		maxLoss = lowestPrice - inPrice

		// Calculate percentages
		if inPrice > 0 {
			mfeSingle = maxProfit
			maeSingle = maxLoss
			mfe = mfeSingle * float64(*f.size)
			mae = maeSingle * float64(*f.size)
			mfeRel = mfeSingle / inPrice * 100
			maeRel = maeSingle / inPrice * 100
		}

	case ShortType:
		// For short positions:
		// MFE = maximum price decrease from entry (entry price - lowest price)
		// MAE = maximum price increase from entry (highest price - entry price)
		highestPrice := inPrice
		lowestPrice := inPrice

		for _, price := range f.prices {
			// Use high price for MAE (adverse movement for shorts)
			if price.High > highestPrice {
				highestPrice = price.High
				maeDate = price.Datetime
			}
			// Use low price for MFE (favorable movement for shorts)
			if price.Low < lowestPrice {
				lowestPrice = price.Low
				mfeDate = price.Datetime
			}
		}

		// Calculate MFE (maximum profit during trade for short)
		maxProfit = inPrice - lowestPrice

		// Calculate MAE (maximum loss during trade for short)
		maxLoss = inPrice - highestPrice

		// Calculate percentages
		if inPrice > 0 {
			mfeSingle = maxProfit
			maeSingle = maxLoss
			mfe = mfeSingle * float64(*f.size)
			mae = maeSingle * float64(*f.size)
			mfeRel = mfeSingle / inPrice * 100
			maeRel = maeSingle / inPrice * 100
		}
	}

	return
}

// calculateProfit calculates profit metrics including commission in per-unit profit
func (f *dealFactory) calculateProfit(dealType DealType, inPrice, outPrice float64, size int64, totalCommission float64) (profitSingle, profit, profitRel float64) {
	var grossProfitSingle float64
	var grossProfit float64

	switch dealType {
	case LongType:
		// Gross profit per unit before commission
		grossProfitSingle = outPrice - inPrice
		grossProfit = grossProfitSingle * float64(size)

	case ShortType:
		// Gross profit per unit before commission
		grossProfitSingle = inPrice - outPrice
		grossProfit = grossProfitSingle * float64(size)

	default:
		return 0, 0, 0
	}

	// Use commission from DealFactory features - no need to calculate commission per unit separately
	// Profit per unit after commission is gross profit per unit minus commission per unit
	// Commission per unit is derived from the commission calculation method
	var commissionPerUnit float64
	if f.absoluteCommission != nil {
		// For absolute commission, commission per unit is the absolute commission value
		commissionPerUnit = *f.absoluteCommission
	} else if f.commissionRate != nil {
		// For relative commission, commission per unit = totalCommission / size
		commissionPerUnit = totalCommission / float64(size)
	}

	// Profit per unit after commission
	profitSingle = grossProfitSingle - commissionPerUnit

	// Total profit after commission
	profit = grossProfit - totalCommission

	// Calculate profit percentage based on initial investment
	// Simple calculation using entry price * size regardless of deal type
	initialInvestment := inPrice * float64(size)

	if initialInvestment > 0 {
		profitRel = (profit / initialInvestment) * 100
	}

	return profitSingle, profit, profitRel
}

// MakeDeal creates a new Deal with all configured parameters and calculates profit including commission
func (f *dealFactory) MakeDeal(ticker string, dealType DealType) (*Deal, error) {
	if ticker == "" {
		return nil, fmt.Errorf("no ticker passed")
	}

	if dealType == "" {
		return nil, fmt.Errorf("no deal type passed")
	}

	if err := f.validate(); err != nil {
		return nil, err
	}

	// Get values from pointers
	inPrice := *f.inPrice
	outPrice := *f.outPrice
	size := *f.size

	// Validate prices
	if inPrice <= 0 {
		return nil, fmt.Errorf("invalid in price: %.2f, must be greater than 0", inPrice)
	}

	if outPrice <= 0 {
		return nil, fmt.Errorf("invalid out price: %.2f, must be greater than 0", outPrice)
	}

	// Calculate total commission
	totalCommission := f.calculateCommission(inPrice, outPrice, size)

	// Calculate profit metrics (profit per unit includes commission)
	profitSingle, profit, profitRel := f.calculateProfit(dealType, inPrice, outPrice, size, totalCommission)

	// Calculate MFE and MAE if price history is available
	mfe, mfeSingle, mfeRel, mae, maeSingle, maeRel, mfeDate, maeDate := f.calculateMFEMAE(dealType, inPrice)

	// Calculate daily MFE and MAE
	dailyMFE, dailyMAE := f.calculateDailyMFEMAE(dealType, inPrice)

	// Create the deal with calculated values
	deal := &Deal{
		Ticker:       ticker,
		Type:         dealType,
		InDate:       *f.inDate,
		OutDate:      *f.outDate,
		InPrice:      inPrice,
		OutPrice:     outPrice,
		Commission:   totalCommission,
		Size:         size,
		ProfitSingle: profitSingle,
		Profit:       profit,
		ProfitRel:    profitRel,
		MFE:          mfe,
		MFESingle:    mfeSingle,
		MFERel:       mfeRel,
		MFEDate:      mfeDate,
		MAE:          mae,
		MAESingle:    maeSingle,
		MAERel:       maeRel,
		MAEDate:      maeDate,
		DailyMFE:     dailyMFE,
		DailyMAE:     dailyMAE,
	}

	return deal, nil
}

// Example usage demonstrating MFE and MAE calculation
func ExampleUsage() {
	factory := NewFactory()

	// Set up dates
	inDate := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)

	// Create price history between entry and exit
	prices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC), High: 105.0, Low: 98.0, Close: 102.0},
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 110.0, Low: 101.0, Close: 108.0},
		{Datetime: time.Date(2023, 2, 15, 0, 0, 0, 0, time.UTC), High: 115.0, Low: 107.0, Close: 112.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 120.0, Low: 111.0, Close: 118.0},
		{Datetime: time.Date(2023, 3, 15, 0, 0, 0, 0, time.UTC), High: 125.0, Low: 116.0, Close: 122.0},
		{Datetime: time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC), High: 118.0, Low: 105.0, Close: 110.0},
		{Datetime: time.Date(2023, 5, 1, 0, 0, 0, 0, time.UTC), High: 112.0, Low: 102.0, Close: 108.0},
	}

	// Example 1: Long position with price history
	fmt.Println("=== Example 1: Long Position with MFE/MAE Calculation ===")
	longDeal, err := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 150.0).
		WithSize(100).
		WithRelatedCommission(0.001).
		WithPositionPrices(prices).
		MakeDeal("AAPL", LongType)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Ticker: %s\n", longDeal.Ticker)
		fmt.Printf("Type: %s\n", longDeal.Type)
		fmt.Printf("Entry: $%.2f, Exit: $%.2f\n", longDeal.InPrice, longDeal.OutPrice)
		fmt.Printf("Size: %d shares\n", longDeal.Size)
		fmt.Printf("\nProfit Metrics:\n")
		fmt.Printf("  Net profit: $%.2f (%.2f%%)\n", longDeal.Profit, longDeal.ProfitRel)
		fmt.Printf("  Commission: $%.2f\n", longDeal.Commission)
		fmt.Printf("\nRisk Metrics:\n")
		fmt.Printf("  MFE (Maximum Favorable Excursion): $%.2f (%.2f%%)\n", longDeal.MFE, longDeal.MFERel)
		fmt.Printf("  MAE (Maximum Adverse Excursion): $%.2f (%.2f%%)\n", longDeal.MAE, longDeal.MAERel)
		fmt.Printf("\nExplanation: During the trade, the price reached as high as $%.2f (+%.2f%%) and as low as $%.2f (-%.2f%%)\n",
			longDeal.InPrice+longDeal.MFE, longDeal.MFERel,
			longDeal.InPrice-longDeal.MAE, longDeal.MAERel)
	}

	// Example 2: Short position with price history
	fmt.Println("\n=== Example 2: Short Position with MFE/MAE Calculation ===")
	factory.Reset()

	shortPrices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC), High: 205.0, Low: 195.0, Close: 198.0},
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 210.0, Low: 190.0, Close: 195.0},
		{Datetime: time.Date(2023, 2, 15, 0, 0, 0, 0, time.UTC), High: 198.0, Low: 180.0, Close: 185.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 190.0, Low: 170.0, Close: 175.0},
		{Datetime: time.Date(2023, 3, 15, 0, 0, 0, 0, time.UTC), High: 178.0, Low: 160.0, Close: 165.0},
		{Datetime: time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC), High: 168.0, Low: 150.0, Close: 155.0},
	}

	shortDeal, err := factory.
		WithInPrice(inDate, 200.0).
		WithOutPrice(outDate, 150.0).
		WithSize(50).
		WithAbsoluteCommission(0.15).
		WithPositionPrices(shortPrices).
		MakeDeal("GOOGL", ShortType)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Ticker: %s\n", shortDeal.Ticker)
		fmt.Printf("Type: %s\n", shortDeal.Type)
		fmt.Printf("Entry: $%.2f, Exit: $%.2f\n", shortDeal.InPrice, shortDeal.OutPrice)
		fmt.Printf("Size: %d shares\n", shortDeal.Size)
		fmt.Printf("\nProfit Metrics:\n")
		fmt.Printf("  Net profit: $%.2f (%.2f%%)\n", shortDeal.Profit, shortDeal.ProfitRel)
		fmt.Printf("  Commission: $%.2f\n", shortDeal.Commission)
		fmt.Printf("\nRisk Metrics:\n")
		fmt.Printf("  MFE (Maximum Favorable Excursion): $%.2f (%.2f%%)\n", shortDeal.MFE, shortDeal.MFERel)
		fmt.Printf("  MAE (Maximum Adverse Excursion): $%.2f (%.2f%%)\n", shortDeal.MAE, shortDeal.MAERel)
		fmt.Printf("\nExplanation: During the short trade, the price moved favorably down to $%.2f (%.2f%% profit potential) and adversely up to $%.2f (%.2f%% loss potential)\n",
			shortDeal.InPrice-shortDeal.MFE, shortDeal.MFERel,
			shortDeal.InPrice+shortDeal.MAE, shortDeal.MAERel)
	}

	// Example 3: Long position with price history showing both MFE and MAE
	fmt.Println("\n=== Example 3: Long Position with Volatile Price1m History ===")
	factory.Reset()

	volatilePrices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC), High: 110.0, Low: 95.0, Close: 102.0},
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 108.0, Low: 85.0, Close: 90.0},
		{Datetime: time.Date(2023, 2, 15, 0, 0, 0, 0, time.UTC), High: 95.0, Low: 80.0, Close: 85.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 92.0, Low: 82.0, Close: 88.0},
		{Datetime: time.Date(2023, 3, 15, 0, 0, 0, 0, time.UTC), High: 105.0, Low: 87.0, Close: 103.0},
		{Datetime: time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC), High: 112.0, Low: 100.0, Close: 110.0},
	}

	volatileDeal, err := factory.
		WithInPrice(inDate, 100.0).
		WithOutPrice(outDate, 110.0).
		WithSize(100).
		WithRelatedCommission(0.001).
		WithPositionPrices(volatilePrices).
		MakeDeal("TSLA", LongType)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Ticker: %s\n", volatileDeal.Ticker)
		fmt.Printf("Type: %s\n", volatileDeal.Type)
		fmt.Printf("Entry: $%.2f, Exit: $%.2f\n", volatileDeal.InPrice, volatileDeal.OutPrice)
		fmt.Printf("Final profit: $%.2f (%.2f%%)\n", volatileDeal.Profit, volatileDeal.ProfitRel)
		fmt.Printf("Maximum Favorable Excursion: $%.2f (%.2f%%)\n", volatileDeal.MFE, volatileDeal.MFERel)
		fmt.Printf("Maximum Adverse Excursion: $%.2f (%.2f%%)\n", volatileDeal.MAE, volatileDeal.MAERel)
		fmt.Printf("\nRisk/Reward Analysis:\n")
		fmt.Printf("  Potential max profit if exited at peak: $%.2f (%.2f%%)\n", volatileDeal.MFE, volatileDeal.MFERel)
		fmt.Printf("  Maximum drawdown during trade: $%.2f (%.2f%%)\n", volatileDeal.MAE, volatileDeal.MAERel)
		fmt.Printf("  Risk/Reward Ratio (MAE/MFE): %.2f\n", volatileDeal.MAE/volatileDeal.MFE)
	}
}
