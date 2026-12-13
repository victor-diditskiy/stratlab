package simple

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	dealexecution "github.com/victor-diditskiy/finam-downloader/internal/trading_system/backtests/futures/internal/execution"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/deals"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/indicators"
)

// reverseClassicV1 — классическая переворотная система Close/MA без расписания.
// Первый готовый сигнал открывает позицию. Та же сторона MA и равенство не меняют вход.
// Противоположный сигнал закрывает исходную сделку и открывает новую обратную позицию.
// В конце контракта/истории позиция только закрывается; MA следующего контракта прогревается заново.
// MA берётся по предыдущим завершённым свечам. OpenDealTime/CloseDealTime не используются.
// Торговый алгоритм самостоятельный; общими остаются индикатор и учёт исполнения сделки.
type reverseClassicV1 struct{}

func (reverseClassicV1) calendar() bool { return true }

type reverseClassicPosition struct {
	index     int
	size      int64
	direction deals.DealType
	metadata  json.RawMessage
}

// reverseClassicRun хранит только состояние текущего запуска: исходный вход и реализованный капитал.
// Открытая позиция не пересоздаётся, пока не наступит её реальное закрытие.
type reverseClassicRun struct {
	config     *trading_system.FuturesSimpleConfig
	prices     []*store.PriceCandle
	securities map[string]*store.Security
	execution  *dealexecution.Execution
	position   *reverseClassicPosition
	results    []*store.Deal
}

func (reverseClassicV1) execute(
	ctx context.Context,
	cfg *trading_system.FuturesSimpleConfig,
	prices []*store.PriceCandle,
	securities map[string]*store.Security,
	key string,
	factory deals.DealFactory,
) ([]*store.Deal, string, error) {
	run := reverseClassicRun{
		config:     cfg,
		prices:     prices,
		securities: securities,
		execution:  dealexecution.New(factory, cfg.StartCapital),
	}
	var average *indicators.MovingAverage
	for index, price := range prices {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}

		// Контракты не делят историю индикатора: новый контракт сначала набирает окно MA.
		if index == 0 || prices[index-1].Ticker != price.Ticker {
			var err error
			average, err = indicators.NewMovingAverage(cfg.MovingAverageType, cfg.MovingAveragePeriod)
			if err != nil {
				return nil, "", err
			}
		}

		terminal := index == len(prices)-1 || prices[index+1].Ticker != price.Ticker
		value, ready := average.Value()
		switch {
		case terminal:
			// Новую позицию на последней доступной свече открыть нельзя.
			if err := run.closePosition(index); err != nil {
				return nil, "", err
			}
		case ready:
			// Равенство и прежний сигнал оставляют исходные цену, время и размер входа неизменными.
			direction := reverseClassicDirection(price.Close, value)
			if err := run.applySignal(index, direction, value); err != nil {
				return nil, "", err
			}
		}

		// Текущая свеча попадает в MA после принятия решения и влияет только на следующие сигналы.
		if err := average.Add(price.Close); err != nil {
			return nil, "", err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	return run.results, key, nil
}

func reverseClassicDirection(close, average float64) deals.DealType {
	switch {
	case close > average:
		return deals.LongType
	case close < average:
		return deals.ShortType
	default:
		return ""
	}
}

func (r *reverseClassicRun) applySignal(index int, direction deals.DealType, average float64) error {
	if direction == "" {
		return nil
	}
	if r.position != nil {
		if r.position.direction == direction {
			return nil
		}
		// Это реальное закрытие прежней сделки, а не замена её входа задним числом.
		if err := r.closePosition(index); err != nil {
			return err
		}
	}
	// Размер обратной позиции рассчитывается после фиксации P/L и комиссии закрытой сделки.
	return r.openPosition(index, direction, average)
}

func (r *reverseClassicRun) openPosition(index int, direction deals.DealType, average float64) error {
	price := r.prices[index]
	security := r.securities[price.Ticker]
	quantity := math.Floor(r.execution.Capital * r.config.AllocationPerPosition / (price.Close / *security.PriceStep))
	if math.IsNaN(quantity) || math.IsInf(quantity, 0) || quantity >= float64(math.MaxInt64) {
		return fmt.Errorf("position size overflow")
	}
	if quantity < 1 {
		return nil
	}
	metadata, err := json.Marshal(map[string]any{
		"moving_average_type": r.config.MovingAverageType, "moving_average_period": r.config.MovingAveragePeriod,
		"moving_average_value": average, "intraday_reversals": 0,
	})
	if err != nil {
		return err
	}
	r.position = &reverseClassicPosition{index: index, size: int64(quantity), direction: direction, metadata: metadata}
	return nil
}

func (r *reverseClassicRun) closePosition(index int) error {
	if r.position == nil {
		return nil
	}
	position := r.position
	entry, exit := r.prices[position.index], r.prices[index]
	deal, err := r.execution.Apply(dealexecution.Request{
		Ticker: entry.Ticker, Direction: position.direction,
		Entry: []*store.PriceCandle{entry}, Exit: []*store.PriceCandle{exit},
		History: r.prices[position.index+1 : index+1], Size: position.size,
		Security: r.securities[entry.Ticker], Metadata: position.metadata,
		Bars: index - position.index, Reset: true, Commission: r.config.AbsoluteCommission,
	})
	if err != nil {
		return err
	}
	r.results = append(r.results, deal)
	r.position = nil
	return nil
}
