package simple

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	dealexecution "github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/internal/execution"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/indicators"
)

// maReversalV1 сохраняет торговую семантику SL-85. Состояние принадлежит одному execute.
type maReversalV1 struct{}

func (maReversalV1) calendar() bool { return true }

type simplePosition struct {
	index     int
	size      int64
	direction deals.DealType
	metadata  json.RawMessage
}

func (maReversalV1) execute(ctx context.Context, cfg *trading_system.FuturesSimpleConfig, prices []*store.PriceCandle, securities map[string]*store.Security, key string, factory deals.DealFactory) ([]*store.Deal, string, error) {
	average, err := indicators.NewMovingAverage(cfg.MovingAverageType, cfg.MovingAveragePeriod)
	if err != nil {
		return nil, "", err
	}
	msk := time.FixedZone("MSK", 3*60*60)
	execution := dealexecution.New(factory, cfg.StartCapital)
	var position *simplePosition
	var result []*store.Deal
	lastOpen, lastClose := "", ""
	closePosition := func(index int) error {
		if position == nil {
			return nil
		}
		entry, exit := prices[position.index], prices[index]
		deal, err := execution.Apply(dealexecution.Request{
			Ticker: entry.Ticker, Direction: position.direction,
			Entry: []*store.PriceCandle{entry}, Exit: []*store.PriceCandle{exit},
			History: prices[position.index+1 : index+1], Size: position.size,
			Security: securities[entry.Ticker], Metadata: position.metadata,
			Bars: index - position.index, Reset: true, Commission: cfg.AbsoluteCommission,
		})
		if err != nil {
			return err
		}
		result = append(result, deal)
		position = nil
		return nil
	}
	for i, p := range prices {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		if i == 0 || prices[i-1].Ticker != p.Ticker {
			average, err = indicators.NewMovingAverage(cfg.MovingAverageType, cfg.MovingAveragePeriod)
			if err != nil {
				return nil, "", err
			}
		}
		value, ready := average.Value()
		local := p.Datetime.In(msk)
		date, minute := local.Format("2006-01-02"), local.Hour()*60+local.Minute()
		terminal := i == len(prices)-1 || prices[i+1].Ticker != p.Ticker
		if terminal {
			if err := closePosition(i); err != nil {
				return nil, "", err
			}
		} else {
			var direction deals.DealType
			if ready && p.Close > value {
				direction = deals.LongType
			}
			if ready && p.Close < value {
				direction = deals.ShortType
			}
			openDue := minute == cfg.OpenDealTime && lastOpen != date
			closeDue := minute == cfg.CloseDealTime && lastClose != date
			if closeDue {
				lastClose = date
				if cfg.OpenDealTime != cfg.CloseDealTime || (ready && direction != "" && position != nil && direction != position.direction) {
					if err := closePosition(i); err != nil {
						return nil, "", err
					}
				}
			}
			if openDue {
				lastOpen = date
				if ready && direction != "" && position == nil {
					quantity := math.Floor(execution.Capital * cfg.AllocationPerPosition / (p.Close / *securities[p.Ticker].PriceStep))
					if math.IsNaN(quantity) || math.IsInf(quantity, 0) || quantity >= float64(math.MaxInt64) {
						return nil, "", fmt.Errorf("position size overflow")
					}
					if quantity >= 1 {
						metadata, err := json.Marshal(map[string]any{"moving_average_type": cfg.MovingAverageType, "moving_average_period": cfg.MovingAveragePeriod, "moving_average_value": value})
						if err != nil {
							return nil, "", err
						}
						position = &simplePosition{index: i, size: int64(quantity), direction: direction, metadata: metadata}
					}
				}
			}
		}
		if err := average.Add(p.Close); err != nil {
			return nil, "", err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	return result, key, nil
}
