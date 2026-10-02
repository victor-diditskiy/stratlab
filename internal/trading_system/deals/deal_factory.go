package deals

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"sync"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/tariff/margin"
)

// DealFactory defines the interface for creating deals with builder pattern
type DealFactory interface {
	// WithRelatedCommission sets relative commission in percentage, where 1 = 100%
	WithRelatedCommission(rate float64) DealFactory
	// WithMarginCommission sets margin commission in % per year, where 1 = 100%
	WithMarginCommission(rate float64) DealFactory
	// WithAbsoluteCommission sets absolute commission per unit
	WithAbsoluteCommission(commission float64) DealFactory
	// WithAlfaBroker enables Alfa client tariffs for margin commission calculation
	WithAlfaBroker(enabled bool) DealFactory
	// WithInPrice sets entry candles slice (first element is entry candle with date and price)
	WithInPrice(candles []*store.PriceCandle) DealFactory
	// WithOutPrice sets exit candles slice (first element is exit candle with date and price)
	WithOutPrice(candles []*store.PriceCandle) DealFactory
	// WithSize sets position size
	WithSize(size int64) DealFactory
	// WithPositionPrices sets the price history between entry and exit
	WithPositionPrices(prices []*store.PriceCandle) DealFactory
	// WithSlippage enables slippage calculation based on volume
	WithSlippage() DealFactory
	// WithFixedSlippagePerContract sets slippage per contract for each side of the deal
	WithFixedSlippagePerContract(value float64) DealFactory
	// WithMetadata sets arbitrary JSON metadata copied into the resulting deal
	WithMetadata(metadata json.RawMessage) DealFactory
	// WithSecurity sets security information (type and price step)
	WithSecurity(security *store.Security) DealFactory
	// WithExecutionID sets the execution ID for the deal
	WithExecutionID(id string) DealFactory
	// WithDailyMFEMAE enables daily MFE/MAE calculation (expensive, used only by DivFarming)
	WithDailyMFEMAE() DealFactory
	// WithMAEMFE sets pre-calculated MFE and MAE values (used for optimization)
	WithMAEMFE(mfe float64, mfeDate time.Time, mae float64, maeDate time.Time) DealFactory
	// WithBars sets quantity bars on deal
	WithBars(bars int) DealFactory
	// MakeDeal creates a new Deal with all configured parameters
	MakeDeal(ticker string, dealType DealType) (*Deal, error)
	// Reset resets all configured parameters to create a new deal
	Reset() DealFactory
	// Clone creates a copy of the factory with all current settings
	Clone() DealFactory
}

// dealFactory implements the DealFactory interface
type dealFactory struct {
	commissionRate              *float64
	marginCommissionRate        *float64
	absoluteCommission          *float64             // Commission per unit
	useAlfaBroker               bool                 // Use Alfa client tariffs for margin commission
	inCandles                   []*store.PriceCandle // Entry candles (first element is entry candle)
	outCandles                  []*store.PriceCandle // Exit candles (first element is exit candle)
	size                        *int64
	prices                      []*store.PriceCandle // Price history between entry and exit (for MFE/MAE)
	slippageEnabled             bool                 // Enable slippage calculation
	fixedSlippagePerContract    *float64             // Slippage per contract for one execution side
	metadata                    json.RawMessage
	securityType                store.SecurityType
	priceStep                   *float64 // Price step from security
	executionID                 string   // Execution ID for storing deals
	calculateDailyMFEMAEEnabled bool     // Enable daily MFE/MAE calculation (expensive, used only by DivFarming)
	providedMFE                 *float64 // Pre-calculated MFE (total, for all contracts)
	providedMFEDate             time.Time
	providedMAE                 *float64 // Pre-calculated MAE (total, for all contracts)
	providedMAEDate             time.Time
	bars                        int // Bars on deal
	m                           sync.Mutex
}

// NewFactory creates a new DealFactory instance
func NewFactory() DealFactory {
	return &dealFactory{
		prices: make([]*store.PriceCandle, 0),
	}
}

// MakeDeal creates a new Deal with all configured parameters and calculates profit including commission
func (f *dealFactory) MakeDeal(ticker string, dealType DealType) (*Deal, error) {
	f.m.Lock()
	defer f.m.Unlock()

	if ticker == "" {
		return nil, fmt.Errorf("no ticker passed")
	}

	if dealType == "" {
		return nil, fmt.Errorf("no deal type passed")
	}

	if err := f.validate(); err != nil {
		return nil, err
	}

	// Get values from candles (first element contains entry/exit date and price)
	inDate := getFirstPrice(f.inCandles).Datetime
	outDate := getFirstPrice(f.outCandles).Datetime
	inPrice := getFirstPrice(f.inCandles).Close
	outPrice := getFirstPrice(f.outCandles).Close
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

	// Calculate slippage before profit (since profit depends on it)
	slippageIn, slippageOut, slippageInRel, slippageOutRel, totalSlippage, totalSlippageRel := f.calculateSlippage(dealType)

	// Calculate profit metrics (profit per unit includes commission and slippage)
	profitSingle, profit, profitRel := f.calculateProfit(dealType, inPrice, outPrice, size, totalCommission, totalSlippage)

	// Calculate MFE and MAE - use provided values or calculate from price history
	var mfe, mfeSingle, mfeRel, mae, maeSingle, maeRel float64
	var mfeDate, maeDate time.Time

	if f.providedMFE != nil && f.providedMAE != nil {
		// Use pre-calculated values from trading system
		// providedMFE/MAE are totals, convert to single and relative
		mfeSingle = *f.providedMFE
		maeSingle = *f.providedMAE
		mfe = mfeSingle * float64(size)
		mae = maeSingle * float64(size)
		if inPrice > 0 {
			mfeRel = mfeSingle / inPrice
			maeRel = maeSingle / inPrice
		}
		// Apply price type conversion
		mfe = f.calculatePriceBySecurityType(mfe)
		mfeSingle = f.calculatePriceBySecurityType(mfeSingle)
		mfeDate = f.providedMFEDate
		mae = f.calculatePriceBySecurityType(mae)
		maeSingle = f.calculatePriceBySecurityType(maeSingle)
		maeDate = f.providedMAEDate
	} else {
		// Calculate from price history (for backward compatibility)
		mfe, mfeSingle, mfeRel, mae, maeSingle, maeRel, mfeDate, maeDate = f.calculateMFEMAE(dealType, inPrice)
	}

	// Calculate daily MFE and MAE only if enabled (expensive operation, used only by DivFarming)
	var dailyMFE, dailyMAE []float64
	if f.calculateDailyMFEMAEEnabled {
		dailyMFE, dailyMAE = f.calculateDailyMFEMAE(dealType, inPrice)
	}

	// Create the deal with calculated values
	deal := &Deal{
		ExecutionID:    f.executionID,
		Ticker:         ticker,
		Type:           dealType,
		InDate:         inDate,
		OutDate:        outDate,
		InPrice:        inPrice,
		OutPrice:       outPrice,
		Commission:     totalCommission,
		Size:           size,
		ProfitSingle:   profitSingle,
		Profit:         profit,
		ProfitRel:      profitRel,
		MFE:            mfe,
		MFESingle:      mfeSingle,
		MFERel:         mfeRel,
		MFEDate:        mfeDate,
		MAE:            mae,
		MAESingle:      maeSingle,
		MAERel:         maeRel,
		MAEDate:        maeDate,
		DailyMFE:       dailyMFE,
		DailyMAE:       dailyMAE,
		Slippage:       totalSlippage,
		SlippageRel:    totalSlippageRel,
		SlippageIn:     slippageIn,
		SlippageInRel:  slippageInRel,
		SlippageOut:    slippageOut,
		SlippageOutRel: slippageOutRel,
		Metadata:       append(json.RawMessage(nil), f.metadata...),

		InPrices:  f.inCandles,
		OutPrices: f.outCandles,
		History:   f.prices,
		Bars:      f.bars,
	}

	return deal, nil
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

// WithAlfaBroker enables Alfa client tariffs for margin commission calculation
func (f *dealFactory) WithAlfaBroker(enabled bool) DealFactory {
	f.useAlfaBroker = enabled
	return f
}

// WithInPrice sets entry candles slice (first element is entry candle with date and price)
func (f *dealFactory) WithInPrice(candles []*store.PriceCandle) DealFactory {
	f.inCandles = candles
	return f
}

// WithOutPrice sets exit candles slice (first element is exit candle with date and price)
func (f *dealFactory) WithOutPrice(candles []*store.PriceCandle) DealFactory {
	f.outCandles = candles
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

// WithSlippage enables slippage calculation based on volume
func (f *dealFactory) WithSlippage() DealFactory {
	f.slippageEnabled = true
	return f
}

// WithFixedSlippagePerContract sets slippage per contract for each side of the deal.
func (f *dealFactory) WithFixedSlippagePerContract(value float64) DealFactory {
	f.fixedSlippagePerContract = &value
	return f
}

// WithMetadata stores a defensive copy of arbitrary JSON metadata.
func (f *dealFactory) WithMetadata(metadata json.RawMessage) DealFactory {
	f.metadata = append(json.RawMessage(nil), metadata...)
	return f
}

// WithSecurity sets security information (type and price step)
func (f *dealFactory) WithSecurity(security *store.Security) DealFactory {
	if security != nil {
		f.securityType = store.SecurityType(security.Supertype)
		f.priceStep = security.PriceStep
	}
	return f
}

// WithExecutionID sets the execution ID for the deal
func (f *dealFactory) WithExecutionID(id string) DealFactory {
	f.executionID = id
	return f
}

// WithDailyMFEMAE enables daily MFE/MAE calculation (expensive, used only by DivFarming)
func (f *dealFactory) WithDailyMFEMAE() DealFactory {
	f.calculateDailyMFEMAEEnabled = true
	return f
}

// WithMAEMFE sets pre-calculated MFE and MAE values (used for optimization)
func (f *dealFactory) WithMAEMFE(mfe float64, mfeDate time.Time, mae float64, maeDate time.Time) DealFactory {
	f.providedMFE = &mfe
	f.providedMFEDate = mfeDate
	f.providedMAE = &mae
	f.providedMAEDate = maeDate
	return f
}

func (f *dealFactory) WithBars(bars int) DealFactory {
	f.bars = bars
	return f
}

// Reset resets all configured parameters to create a new deal
func (f *dealFactory) Reset() DealFactory {
	f.commissionRate = nil
	f.absoluteCommission = nil
	f.useAlfaBroker = false
	f.inCandles = nil
	f.outCandles = nil
	f.size = nil
	f.prices = make([]*store.PriceCandle, 0)
	f.slippageEnabled = false
	f.fixedSlippagePerContract = nil
	f.metadata = nil
	f.executionID = ""
	f.calculateDailyMFEMAEEnabled = false
	f.providedMFE = nil
	f.providedMAE = nil
	return f
}

// Clone creates a copy of the factory with all current settings
func (f *dealFactory) Clone() DealFactory {
	clone := &dealFactory{
		prices:                      make([]*store.PriceCandle, len(f.prices)),
		inCandles:                   make([]*store.PriceCandle, len(f.inCandles)),
		outCandles:                  make([]*store.PriceCandle, len(f.outCandles)),
		useAlfaBroker:               f.useAlfaBroker,
		calculateDailyMFEMAEEnabled: f.calculateDailyMFEMAEEnabled,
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

	if f.size != nil {
		s := *f.size
		clone.size = &s
	}

	clone.slippageEnabled = f.slippageEnabled
	if f.fixedSlippagePerContract != nil {
		value := *f.fixedSlippagePerContract
		clone.fixedSlippagePerContract = &value
	}
	clone.metadata = append(json.RawMessage(nil), f.metadata...)
	clone.executionID = f.executionID
	clone.providedMFE = f.providedMFE
	clone.providedMAE = f.providedMAE

	copy(clone.prices, f.prices)
	copy(clone.inCandles, f.inCandles)
	copy(clone.outCandles, f.outCandles)

	return clone
}

// validate checks if all required parameters are set
func (f *dealFactory) validate() error {
	if len(f.inCandles) == 0 {
		return fmt.Errorf("no in candles passed")
	}

	if len(f.outCandles) == 0 {
		return fmt.Errorf("no out candles passed")
	}

	if f.size == nil {
		return fmt.Errorf("no size passed")
	}

	if *f.size <= 0 {
		return fmt.Errorf("size should be greater than 0, got %d", *f.size)
	}

	if len(f.metadata) > 0 && !json.Valid(f.metadata) {
		return fmt.Errorf("invalid deal metadata JSON")
	}

	if f.fixedSlippagePerContract != nil && *f.fixedSlippagePerContract < 0 {
		return fmt.Errorf("fixed slippage per contract should not be negative, got %f", *f.fixedSlippagePerContract)
	}

	if f.slippageEnabled && f.fixedSlippagePerContract != nil {
		return fmt.Errorf("volume and fixed slippage modes cannot be used together")
	}

	return nil
}

// calculateCommission calculates total commission for the deal
func (f *dealFactory) calculateCommission(inPrice, outPrice float64, size int64) float64 {
	var commission, realMarginComms float64

	inPrice = f.calculatePriceBySecurityType(inPrice)
	outPrice = f.calculatePriceBySecurityType(outPrice)

	if f.absoluteCommission != nil {
		// Absolute commission per unit multiplied by size
		commission = *f.absoluteCommission * float64(size)
	} else if f.commissionRate != nil {
		// Relative commission: usually paid on both entry and exit
		// Commission = size * rate * (entry price + exit price)
		commission = float64(size) * *f.commissionRate * (inPrice + outPrice)
	}

	// Маржинальная комиссия
	// Взаимоисключающие: если useAlfaBroker == true, НЕ используем marginCommissionRate
	if f.useAlfaBroker {
		// Используем тарифы Alfa для маржинальной комиссии
		if len(f.inCandles) > 0 && len(f.outCandles) > 0 {
			inDate := getFirstPrice(f.inCandles).Datetime
			outDate := getFirstPrice(f.outCandles).Datetime
			diffTimestamp := outDate.Unix() - inDate.Unix()
			diffDays := int(diffTimestamp / (60 * 60 * 24))

			if diffDays > 0 {
				positionValue := inPrice * float64(size)
				realMarginComms = margin.CalculateAlfaMarginCommission(positionValue, diffDays)
			}
		}
	} else if f.marginCommissionRate != nil && len(f.inCandles) > 0 && len(f.outCandles) > 0 {
		// Стандартный расчёт маржинальной комиссии по процентной ставке
		inDate := getFirstPrice(f.inCandles).Datetime
		outDate := getFirstPrice(f.outCandles).Datetime
		diffTimestamp := outDate.Unix() - inDate.Unix()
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

	var dailyCandlesLen int
	switch f.prices[0].Timeframe {
	case store.Timeframe1d:
		dailyCandlesLen = 1
	case store.Timeframe1h:
		dailyCandlesLen = 60
	case store.Timeframe5m, store.Timeframe15m:
		dailyCandlesLen = 15
	}

	// Group minute candles by day using int64 (unix timestamp of day) as key
	dailyData := make(map[int64]struct {
		high float64
		low  float64
	}, dailyCandlesLen)

	for _, price := range f.prices {
		day := price.Datetime.Unix() / 86400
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
	days := make([]int64, 0, len(dailyData))
	for day := range dailyData {
		days = append(days, day)
	}
	sort.Slice(days, func(i, j int) bool { return days[i] < days[j] })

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

			mfe = f.calculatePriceBySecurityType(mfe)
			dailyMFE = append(dailyMFE, mfe)

			// MAE: loss if exited at low of the day

			mae := inPrice - data.low
			if mae < 0 {
				mae = 0
			}

			mae = f.calculatePriceBySecurityType(mae)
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

			mfe = f.calculatePriceBySecurityType(mfe)
			dailyMFE = append(dailyMFE, mfe)

			// MAE: loss if exited at high of the day
			mae := data.high - inPrice
			if mae < 0 {
				mae = 0
			}

			mae = f.calculatePriceBySecurityType(mae)
			dailyMAE = append(dailyMAE, mae)
		}
	}

	return dailyMFE, dailyMAE
}

func (f *dealFactory) calculatePriceBySecurityType(price float64) float64 {
	if f.priceStep == nil {
		return price
	}

	switch f.securityType {
	case store.FuturesSecurityType:
		return price / *f.priceStep // Convert to futures price
	default:
		return price
	}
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
			if price.Datetime.After(getFirstPrice(f.outCandles).Datetime) {
				break
			}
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
		}

	case ShortType:
		// For short positions:
		// MFE = maximum price decrease from entry (entry price - lowest price)
		// MAE = maximum price increase from entry (highest price - entry price)
		highestPrice := inPrice
		lowestPrice := inPrice

		for _, price := range f.prices {
			if price.Datetime.After(getFirstPrice(f.outCandles).Datetime) {
				break
			}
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
		}
	}

	mfeRel = mfeSingle / inPrice
	maeRel = maeSingle / inPrice

	mfe = f.calculatePriceBySecurityType(mfe)
	mfeSingle = f.calculatePriceBySecurityType(mfeSingle)
	mae = f.calculatePriceBySecurityType(mae)
	maeSingle = f.calculatePriceBySecurityType(maeSingle)

	return
}

// calculateProfit calculates profit metrics including commission and slippage in per-unit profit
func (f *dealFactory) calculateProfit(dealType DealType, inPrice, outPrice float64, size int64, totalCommission, totalSlippage float64) (profitSingle, profit, profitRel float64) {
	var grossProfitSingle float64
	var grossProfit float64

	inPrice = f.calculatePriceBySecurityType(inPrice)
	outPrice = f.calculatePriceBySecurityType(outPrice)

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

	// Subtract slippage from profit
	slippagePerUnit := totalSlippage / float64(size)

	// Profit per unit after commission and slippage
	profitSingle = grossProfitSingle - commissionPerUnit - slippagePerUnit

	// Total profit after commission and slippage
	profit = grossProfit - totalCommission - totalSlippage

	// Calculate profit percentage based on initial investment
	// Simple calculation using entry price * size regardless of deal type
	initialInvestment := inPrice * float64(size)

	if initialInvestment > 0 {
		profitRel = profit / initialInvestment
	}

	return profitSingle, profit, profitRel
}

// calculateSideSlippage calculates slippage for one side of the deal (entry or exit)
// It uses the worst price (High for LONG, Low for SHORT) to simulate market impact
// candles parameter: slice where first element is the entry/exit candle
func (f *dealFactory) calculateSideSlippage(candles []*store.PriceCandle, expectedPrice float64, size int64, dealType DealType) float64 {
	if len(candles) == 0 || size <= 0 {
		return 0
	}

	remainingSize := size
	var filledPrice float64
	var totalVolume int64

	for _, candle := range candles {
		if totalVolume >= size {
			break
		}

		available := min(candle.Vol, remainingSize)

		var price float64
		if dealType == LongType {
			// For LONG: buy at High (worst price when buying)
			price = candle.High
		} else {
			// For SHORT: sell at Low (worst price when selling)
			price = candle.Low
		}

		filledPrice += price * float64(available)
		totalVolume += available
		remainingSize -= available
	}

	if totalVolume < size {
		// Not enough volume - slippage is 0
		return 0
	}

	avgPrice := filledPrice / float64(totalVolume)
	slippage := math.Abs(avgPrice-expectedPrice) * float64(size)

	return slippage
}

// calculateSlippage calculates total slippage for both entry and exit
func (f *dealFactory) calculateSlippage(dealType DealType) (slippageIn, slippageOut, slippageInRel, slippageOutRel, totalSlippage, totalSlippageRel float64) {
	if len(f.inCandles) == 0 || len(f.outCandles) == 0 || f.size == nil {
		return 0, 0, 0, 0, 0, 0
	}

	inPrice := getFirstPrice(f.inCandles).Close
	outPrice := getFirstPrice(f.outCandles).Close
	size := *f.size

	if f.fixedSlippagePerContract != nil {
		slippageIn = *f.fixedSlippagePerContract * float64(size)
		slippageOut = *f.fixedSlippagePerContract * float64(size)
	} else if f.slippageEnabled {
		// Calculate entry slippage using inCandles (candles after entry)
		slippageIn = f.calculateSideSlippage(f.inCandles, inPrice, size, dealType)

		// Calculate exit slippage using outCandles (candles after exit)
		slippageOut = f.calculateSideSlippage(f.outCandles, outPrice, size, dealType)
	} else {
		return 0, 0, 0, 0, 0, 0
	}

	if inPrice > 0 && size > 0 {
		slippageInRel = (slippageIn / (inPrice * float64(size)))
	}

	if outPrice > 0 && size > 0 {
		slippageOutRel = (slippageOut / (outPrice * float64(size)))
	}

	// Total slippage
	totalSlippage = slippageIn + slippageOut

	// Relative slippage as percentage of initial investment
	initialInvestment := inPrice * float64(size)
	if initialInvestment > 0 {
		totalSlippageRel = (totalSlippage / initialInvestment)
	}

	return
}

func getFirstPrice(prices []*store.PriceCandle) *store.PriceCandle {
	for _, price := range prices {
		return price
	}

	return nil
}

// Example usage demonstrating MFE and MAE calculation
func ExampleUsage() {
	factory := NewFactory()

	// Set up dates
	inDate := time.Date(2023, 1, 1, 10, 0, 0, 0, time.UTC)
	outDate := time.Date(2023, 12, 31, 16, 0, 0, 0, time.UTC)

	// Create entry and exit candles (first element contains entry/exit date and price)
	inCandles := []*store.PriceCandle{
		{Datetime: inDate, High: 101.0, Low: 99.0, Close: 100.0, Vol: 1000},
		{Datetime: inDate.Add(10 * time.Minute), High: 102.0, Low: 99.5, Close: 101.0, Vol: 500},
		{Datetime: inDate.Add(20 * time.Minute), High: 103.0, Low: 100.0, Close: 102.0, Vol: 800},
	}

	outCandles := []*store.PriceCandle{
		{Datetime: outDate, High: 151.0, Low: 149.0, Close: 150.0, Vol: 1000},
		{Datetime: outDate.Add(10 * time.Minute), High: 152.0, Low: 149.5, Close: 151.0, Vol: 500},
		{Datetime: outDate.Add(20 * time.Minute), High: 153.0, Low: 150.0, Close: 152.0, Vol: 800},
	}

	// Create price history between entry and exit (for MFE/MAE calculation)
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
		WithInPrice(inCandles).
		WithOutPrice(outCandles).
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

	shortInCandles := []*store.PriceCandle{
		{Datetime: inDate, High: 201.0, Low: 199.0, Close: 200.0, Vol: 1000},
		{Datetime: inDate.Add(10 * time.Minute), High: 202.0, Low: 199.5, Close: 201.0, Vol: 500},
	}

	shortOutCandles := []*store.PriceCandle{
		{Datetime: outDate, High: 151.0, Low: 149.0, Close: 150.0, Vol: 1000},
		{Datetime: outDate.Add(10 * time.Minute), High: 152.0, Low: 149.5, Close: 151.0, Vol: 500},
	}

	shortPrices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC), High: 205.0, Low: 195.0, Close: 198.0},
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 210.0, Low: 190.0, Close: 195.0},
		{Datetime: time.Date(2023, 2, 15, 0, 0, 0, 0, time.UTC), High: 198.0, Low: 180.0, Close: 185.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 190.0, Low: 170.0, Close: 175.0},
		{Datetime: time.Date(2023, 3, 15, 0, 0, 0, 0, time.UTC), High: 178.0, Low: 160.0, Close: 165.0},
		{Datetime: time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC), High: 168.0, Low: 150.0, Close: 155.0},
	}

	shortDeal, err := factory.
		WithInPrice(shortInCandles).
		WithOutPrice(shortOutCandles).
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

	volatileInCandles := []*store.PriceCandle{
		{Datetime: inDate, High: 101.0, Low: 99.0, Close: 100.0, Vol: 1000},
	}

	volatileOutCandles := []*store.PriceCandle{
		{Datetime: outDate, High: 111.0, Low: 109.0, Close: 110.0, Vol: 1000},
	}

	volatilePrices := []*store.PriceCandle{
		{Datetime: time.Date(2023, 1, 15, 0, 0, 0, 0, time.UTC), High: 110.0, Low: 95.0, Close: 102.0},
		{Datetime: time.Date(2023, 2, 1, 0, 0, 0, 0, time.UTC), High: 108.0, Low: 85.0, Close: 90.0},
		{Datetime: time.Date(2023, 2, 15, 0, 0, 0, 0, time.UTC), High: 95.0, Low: 80.0, Close: 85.0},
		{Datetime: time.Date(2023, 3, 1, 0, 0, 0, 0, time.UTC), High: 92.0, Low: 82.0, Close: 88.0},
		{Datetime: time.Date(2023, 3, 15, 0, 0, 0, 0, time.UTC), High: 105.0, Low: 87.0, Close: 103.0},
		{Datetime: time.Date(2023, 4, 1, 0, 0, 0, 0, time.UTC), High: 112.0, Low: 100.0, Close: 110.0},
	}

	volatileDeal, err := factory.
		WithInPrice(volatileInCandles).
		WithOutPrice(volatileOutCandles).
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
