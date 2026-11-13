package trading_system

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
)

// futuresSimpleLogic получает готовую историю и создаёт решения исполнения.
// Реестр создаёт экземпляр на запуск; публикация остаётся у TradingSystemExecutor.
type futuresSimpleLogic interface {
	calendar() bool
	execute(context.Context, *FuturesSimpleConfig, []*store.PriceCandle, map[string]*store.Security, string, deals.DealFactory) ([]*store.Deal, string, error)
}

func newFuturesSimpleLogic(variant string, revision int) (futuresSimpleLogic, error) {
	if revision == 1 {
		switch variant {
		case "ma_reversal":
			return maReversalV1{}, nil
		case "daily_window":
			return dailyWindowV1{}, nil
		}
	}
	return nil, fmt.Errorf("unknown FuturesSimple logic %q revision %d", variant, revision)
}

// futuresDealRequest сохраняет окна исполнения и метаданные выбранной логики.
type futuresDealRequest struct {
	ticker               string
	direction            deals.DealType
	entry, exit, history []*store.PriceCandle
	size                 int64
	security             *store.Security
	metadata             json.RawMessage
	reset                bool
	commission           float64
	bars                 int
	excursions           bool
	mfe, mae             float64
	mfeDate, maeDate     time.Time
}

type futuresDealExecution struct {
	factory deals.DealFactory
	capital float64
}

func newFuturesDealExecution(factory deals.DealFactory, capital float64) *futuresDealExecution {
	return &futuresDealExecution{factory: factory.Clone(), capital: capital}
}

// apply обновляет капитал только после успешного создания сделки.
func (e *futuresDealExecution) apply(r futuresDealRequest) (*store.Deal, error) {
	f := e.factory
	if r.reset {
		f = f.Reset().WithAbsoluteCommission(r.commission).WithBars(r.bars)
	}
	f = f.WithInPrice(r.entry).WithOutPrice(r.exit).WithPositionPrices(r.history).
		WithSize(r.size).WithSecurity(r.security).WithMetadata(r.metadata)
	if r.excursions {
		f = f.WithMAEMFE(r.mfe, r.mfeDate, r.mae, r.maeDate)
	}
	deal, err := f.MakeDeal(r.ticker, r.direction)
	if err != nil {
		return nil, err
	}
	if deal == nil || math.IsNaN(deal.Profit) || math.IsInf(deal.Profit, 0) {
		return nil, fmt.Errorf("invalid deal factory result")
	}
	next := e.capital + deal.Profit
	if math.IsNaN(next) || math.IsInf(next, 0) {
		return nil, fmt.Errorf("capital overflow")
	}
	e.capital = next
	return deal, nil
}
