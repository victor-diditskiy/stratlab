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
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/filters"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/indicators"
)

// maReversalV1 открывает позицию в open_deal_time МСК по стороне Close относительно MA.
// При разных временах позиция закрывается в close_deal_time. При совпадении времён
// позиция удерживается до смены сигнала; тогда закрывается и открывается обратная.
// Пересечения MA между этими моментами не меняют вход. MA использует предыдущие
// завершённые свечи и прогревается заново на каждом контракте. Конец контракта/ряда
// закрывает позицию принудительно. Состояние принадлежит одному запуску.
type maReversalV1 struct{}

func (maReversalV1) calendar() bool { return true }

type simplePosition struct {
	index     int
	size      int64
	direction deals.DealType
	metadata  json.RawMessage
}

// maReversalRun хранит позицию и расписание одного запуска, независимо от других вариантов.
type maReversalRun struct {
	openFilter     filters.OpenFilter
	averageHistory []filters.MovingAveragePoint
	contractStart  int

	config        *trading_system.FuturesSimpleConfig
	prices        []*store.PriceCandle
	securities    map[string]*store.Security
	execution     *dealexecution.Execution
	position      *simplePosition
	results       []*store.Deal
	lastOpenDate  string
	lastCloseDate string
}

func (maReversalV1) execute(
	ctx context.Context,
	cfg *trading_system.FuturesSimpleConfig,
	prices []*store.PriceCandle,
	securities map[string]*store.Security,
	key string,
	factory deals.DealFactory,
) ([]*store.Deal, string, error) {
	average, err := indicators.NewMovingAverage(cfg.MovingAverageType, cfg.MovingAveragePeriod)
	if err != nil {
		return nil, "", err
	}
	openFilter, err := filters.New(cfg.OpenFilter, cfg.FilterWindow)
	if err != nil {
		return nil, "", err
	}
	run := maReversalRun{
		config:     cfg,
		openFilter: openFilter,
		prices:     prices,
		securities: securities,
		execution:  dealexecution.New(factory, cfg.StartCapital),
	}
	var filterAverage *indicators.MovingAverage
	msk := time.FixedZone("MSK", 3*60*60)
	for index, price := range prices {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		// Новый контракт не наследует MA и историю фильтра предыдущего.
		if index == 0 || prices[index-1].Ticker != price.Ticker {
			run.contractStart = index
			run.averageHistory = nil
			if run.openFilter != nil {
				filterAverage, err = indicators.NewMovingAverage(cfg.FilterMA, cfg.MovingAveragePeriod)
				if err != nil {
					return nil, "", err
				}
			}
			average, err = indicators.NewMovingAverage(cfg.MovingAverageType, cfg.MovingAveragePeriod)
			if err != nil {
				return nil, "", err
			}
		}
		value, ready := average.Value()
		terminal := index == len(prices)-1 || prices[index+1].Ticker != price.Ticker
		if terminal {
			// Последняя свеча предназначена только для завершения открытой позиции.
			if err := run.closePosition(index); err != nil {
				return nil, "", err
			}
		} else if err := run.applySchedule(index, price.Datetime.In(msk), value, ready); err != nil {
			return nil, "", err
		}
		// Решение использует MA предыдущих завершённых свечей, без текущего Close.
		if err := average.Add(price.Close); err != nil {
			return nil, "", err
		}
		if run.openFilter != nil {
			// Сохраняем MA, доступную ДО этой свечи; в фильтр запись попадёт только на следующем шаге.
			filterValue, filterReady := filterAverage.Value()
			if err := filterAverage.Add(price.Close); err != nil {
				return nil, "", err
			}
			run.averageHistory = append(run.averageHistory, filters.MovingAveragePoint{Value: filterValue, Ready: filterReady})
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	return run.results, key, nil
}

func (r *maReversalRun) applySchedule(index int, local time.Time, average float64, ready bool) error {
	date := local.Format(time.DateOnly)
	minute := local.Hour()*60 + local.Minute()
	direction := r.signal(index, average, ready)
	openDue := minute == r.config.OpenDealTime && r.lastOpenDate != date
	closeDue := minute == r.config.CloseDealTime && r.lastCloseDate != date

	if closeDue {
		r.lastCloseDate = date
		// При разных временах закрытие безусловное. При совпадении времён удерживаем
		// позицию до противоположного сигнала; равенство/непрогретая MA не закрывают её.
		separateTimes := r.config.OpenDealTime != r.config.CloseDealTime
		oppositeSignal := direction != "" && r.position != nil && direction != r.position.direction
		if separateTimes || oppositeSignal {
			if err := r.closePosition(index); err != nil {
				return err
			}
		}
	}
	if !openDue {
		return nil
	}
	// Момент открытия считается использованным даже без сигнала: позднего входа здесь нет.
	r.lastOpenDate = date
	if direction == "" || r.position != nil {
		return nil
	}
	return r.openPosition(index, direction, average)
}

func (r *maReversalRun) signal(index int, average float64, ready bool) deals.DealType {
	if !ready {
		return ""
	}
	switch close := r.prices[index].Close; {
	case close > average:
		return deals.LongType
	case close < average:
		return deals.ShortType
	default:
		return ""
	}
}

func (r *maReversalRun) openPosition(index int, direction deals.DealType, average float64) error {
	price := r.prices[index]
	if r.openFilter != nil {

		// Текущая свеча исключена. История и MA принадлежат только текущему контракту.
		//allowed, err := r.openFilter.Allow(direction, price.Datetime, r.prices[r.contractStart:index], r.averageHistory)
		allowed, err := r.openFilter.Allow(direction, price.Datetime, r.prices[r.contractStart:index], []filters.MovingAveragePoint{{Value: average}})
		if err != nil {
			return err
		}
		if !allowed {
			return nil
		}
	}
	security := r.securities[price.Ticker]
	quantity := math.Floor(r.execution.Capital * r.config.AllocationPerPosition / (price.Close / *security.PriceStep))
	if math.IsNaN(quantity) || math.IsInf(quantity, 0) || quantity >= float64(math.MaxInt64) {
		return fmt.Errorf("position size overflow")
	}
	if quantity < 1 {
		return nil
	}
	metadata, err := json.Marshal(map[string]any{
		"moving_average_type":   r.config.MovingAverageType,
		"moving_average_period": r.config.MovingAveragePeriod,
		"moving_average_value":  average,
	})
	if err != nil {
		return err
	}
	r.position = &simplePosition{index: index, size: int64(quantity), direction: direction, metadata: metadata}
	return nil
}

func (r *maReversalRun) closePosition(index int) error {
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
