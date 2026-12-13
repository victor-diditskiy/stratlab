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

// lastDayReverseV1 выбирает последний вход одной дневной сделки по пересечениям Close/MA.
// В open_deal_time МСК начинается отслеживание; первый ненулевой сигнал задаёт вход.
// Каждая смена стороны MA заменяет вход, размер и направление без реализации прежнего P/L.
// Равенство MA сохраняет вход. В close_deal_time итоговая сделка закрывается; на этой
// свече вход больше не заменяется. Если времена совпадают, сначала закрывается предыдущая
// сделка и начинается следующий цикл. Цикл может проходить через полночь.
// intraday_reversals считает замены направления текущего цикла; первый вход не учитывается.
// Это ретроспективная offline-логика: отброшенные входы не являются исполненными сделками.
// Алгоритм независим от maReversalV1; общие только индикатор и создание/учёт сделки.
type lastDayReverseV1 struct{}

func (lastDayReverseV1) calendar() bool { return true }

type lastDayReversePosition struct {
	index     int
	size      int64
	direction deals.DealType
	metadata  json.RawMessage
}

// lastDayReverseRun принадлежит одному запуску и хранит последнюю выбранную точку входа.
type lastDayReverseRun struct {
	config        *trading_system.FuturesSimpleConfig
	prices        []*store.PriceCandle
	securities    map[string]*store.Security
	execution     *dealexecution.Execution
	position      *lastDayReversePosition
	results       []*store.Deal
	lastOpenDate  string
	lastCloseDate string
	armed         bool
	reversals     int
}

func (lastDayReverseV1) execute(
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
	run := lastDayReverseRun{
		config:     cfg,
		prices:     prices,
		securities: securities,
		execution:  dealexecution.New(factory, cfg.StartCapital),
	}
	msk := time.FixedZone("MSK", 3*60*60)
	for index, price := range prices {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		if index == 0 || prices[index-1].Ticker != price.Ticker {
			// Границы контрактов разрывают историю индикатора.
			average, err = indicators.NewMovingAverage(cfg.MovingAverageType, cfg.MovingAveragePeriod)
			if err != nil {
				return nil, "", err
			}
		}
		value, ready := average.Value()
		terminal := index == len(prices)-1 || prices[index+1].Ticker != price.Ticker
		if terminal {
			// Финальная свеча закрывает сделку с последним выбранным входом, без его замены.
			run.armed = false
			if err := run.closePosition(index); err != nil {
				return nil, "", err
			}
		} else if err := run.applySchedule(index, price.Datetime.In(msk), value, ready); err != nil {
			return nil, "", err
		}
		if err := average.Add(price.Close); err != nil {
			return nil, "", err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	return run.results, key, nil
}

func (r *lastDayReverseRun) applySchedule(index int, local time.Time, average float64, ready bool) error {
	date := local.Format(time.DateOnly)
	minute := local.Hour()*60 + local.Minute()
	// На свече закрытия пересечение уже не меняет вход завершающейся сделки.
	if minute == r.config.CloseDealTime && r.lastCloseDate != date {
		r.lastCloseDate = date
		r.armed = false
		if err := r.closePosition(index); err != nil {
			return err
		}
	}
	// При одинаковых временах после закрытия начинается новый цикл на той же свече.
	if minute == r.config.OpenDealTime && r.lastOpenDate != date {
		r.lastOpenDate = date
		r.armed = true
	}
	if !r.armed || !ready {
		return nil
	}
	direction := r.signal(index, average)
	if direction == "" {
		return nil
	}
	if r.position != nil && direction == r.position.direction {
		return nil
	}
	return r.replaceEntry(index, direction, average)
}

func (r *lastDayReverseRun) signal(index int, average float64) deals.DealType {
	switch close := r.prices[index].Close; {
	case close > average:
		return deals.LongType
	case close < average:
		return deals.ShortType
	default:
		return ""
	}
}

func (r *lastDayReverseRun) replaceEntry(index int, direction deals.DealType, average float64) error {
	price := r.prices[index]
	security := r.securities[price.Ticker]
	quantity := math.Floor(r.execution.Capital * r.config.AllocationPerPosition / (price.Close / *security.PriceStep))
	if math.IsNaN(quantity) || math.IsInf(quantity, 0) || quantity >= float64(math.MaxInt64) {
		return fmt.Errorf("position size overflow")
	}
	if quantity < 1 {
		if r.position != nil {
			return fmt.Errorf("insufficient capital for last_day_reverse replacement")
		}
		return nil
	}
	// Первый вход не считается переворотом. Замены не создают P/L и не меняют капитал.
	if r.position == nil {
		r.reversals = 0
	} else {
		r.reversals++
	}
	metadata, err := json.Marshal(map[string]any{
		"moving_average_type":   r.config.MovingAverageType,
		"moving_average_period": r.config.MovingAveragePeriod,
		"moving_average_value":  average,
		"intraday_reversals":    r.reversals,
	})
	if err != nil {
		return err
	}
	r.position = &lastDayReversePosition{index: index, size: int64(quantity), direction: direction, metadata: metadata}
	return nil
}

func (r *lastDayReverseRun) closePosition(index int) error {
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
