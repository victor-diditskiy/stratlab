package deals

import (
	"fmt"
	"time"
)

type DealFactory struct {
	commissionRate     *float64
	absoluteCommission *float64
	inDate             *time.Time
	inPrice            *float64
	outDate            *time.Time
	outPrice           *float64
	size               *int64
}

func NewFactory() *DealFactory {
	return &DealFactory{}
}

// WithRelatedCommission относительная комиссия в %, где 1 = 100%
func (f *DealFactory) WithRelatedCommission(rate float64) *DealFactory {
	f.commissionRate = &rate

	return f
}

// WithAbsoluteCommission абсолютная комиссия
func (f *DealFactory) WithAbsoluteCommission(commission float64) *DealFactory {
	f.absoluteCommission = &commission

	return f
}

func (f *DealFactory) WithInPrice(date time.Time, price float64) *DealFactory {
	f.inDate = &date
	f.inPrice = &price

	return f
}

func (f *DealFactory) WithOutPrice(date time.Time, price float64) *DealFactory {
	f.outDate = &date
	f.outPrice = &price

	return f
}

func (f *DealFactory) WithSize(size int64) *DealFactory {
	f.size = &size

	return f
}

func (f *DealFactory) With() {
}

func (f *DealFactory) MakeDeal(ticker string, dealType DealType) (*Deal, error) {
	if ticker == "" {
		return nil, fmt.Errorf("no ticker passed")
	}

	if f.inDate == nil || f.inPrice == nil {
		return nil, fmt.Errorf("no in date or price passed")
	}

	if f.outDate == nil || f.outPrice == nil {
		return nil, fmt.Errorf("no out date or price passed")
	}

	if f.size == nil {
		return nil, fmt.Errorf("no size passed")
	}

	if *f.size < 0 {
		return nil, fmt.Errorf("size should be more 0")
	}

	var commission float64
	if f.absoluteCommission != nil {
		commission = *f.absoluteCommission
	} else if f.commissionRate != nil {
		// Комиссия с открытия и закрытия сделки
		commission = float64(*f.size) * *f.commissionRate * (*f.inPrice + *f.outPrice)
	}

	return &Deal{
		Ticker:       ticker,
		Type:         dealType,
		InDate:       *f.inDate,
		OutDate:      *f.outDate,
		InPrice:      *f.inPrice,
		OutPrice:     *f.outPrice,
		Commission:   commission,
		Size:         *f.size,
		ProfitSingle: 0,
		Profit:       0,
		ProfitRel:    0,
		MFE:          0,
		MFERel:       0,
	}, nil
}
