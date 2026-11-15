package execution

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// Request сохраняет окна исполнения и метаданные выбранной логики.
type Request struct {
	Ticker               string
	Direction            deals.DealType
	Entry, Exit, History []*store.PriceCandle
	Size                 int64
	Security             *store.Security
	Metadata             json.RawMessage
	Reset                bool
	Commission           float64
	Bars                 int
	Excursions           bool
	Mfe, Mae             float64
	MfeDate, MaeDate     time.Time
}

type Execution struct {
	Factory deals.DealFactory
	Capital float64
}

func New(factory deals.DealFactory, capital float64) *Execution {
	return &Execution{Factory: factory.Clone(), Capital: capital}
}

// Apply обновляет капитал только после успешного создания сделки.
func (e *Execution) Apply(r Request) (*store.Deal, error) {
	f := e.Factory
	if r.Reset {
		f = f.Reset().WithAbsoluteCommission(r.Commission).WithBars(r.Bars)
	}
	f = f.WithInPrice(r.Entry).WithOutPrice(r.Exit).WithPositionPrices(r.History).
		WithSize(r.Size).WithSecurity(r.Security).WithMetadata(r.Metadata)
	if r.Excursions {
		f = f.WithMAEMFE(r.Mfe, r.MfeDate, r.Mae, r.MaeDate)
	}
	deal, err := f.MakeDeal(r.Ticker, r.Direction)
	if err != nil {
		return nil, err
	}
	if deal == nil || math.IsNaN(deal.Profit) || math.IsInf(deal.Profit, 0) {
		return nil, fmt.Errorf("invalid deal factory result")
	}
	next := e.Capital + deal.Profit
	if math.IsNaN(next) || math.IsInf(next, 0) {
		return nil, fmt.Errorf("capital overflow")
	}
	e.Capital = next
	return deal, nil
}
