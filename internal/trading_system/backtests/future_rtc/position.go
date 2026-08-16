package future_rtc

import (
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

type Position struct {
	Type                deals.DealType
	StartWindowPriceIdx int
	CloseWindowPriceIdx int
	EntryPriceIdx       int
	EntryPrices         []*store.PriceCandle
	ExitPriceIdx        int
	ExitPrices          []*store.PriceCandle
	Koef                float64
}

func NewPosition(koef float64, shortThreshold, longThreshold float64, startWindowPriceIdx, closeWindowPriceIdx int) *Position {
	var dealType deals.DealType
	if koef <= shortThreshold {
		dealType = deals.ShortType
	} else if koef >= longThreshold {
		dealType = deals.LongType
	}

	return &Position{
		Type:                dealType,
		Koef:                koef,
		StartWindowPriceIdx: startWindowPriceIdx,
		CloseWindowPriceIdx: closeWindowPriceIdx,
	}
}

func (f *Position) IsSkipped() bool {
	if f.Type == "" {
		return true
	}

	return false
}

func (f *Position) IsOpened() bool {
	return f.EntryPrices != nil
}

func (f *Position) IsClosed() bool {
	return f.ExitPrices != nil
}

func (f *Position) IsCompleted() bool {
	return f.EntryPrices != nil && f.ExitPrices != nil
}
