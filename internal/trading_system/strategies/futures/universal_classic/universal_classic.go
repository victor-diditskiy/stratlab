package universal_classic

import (
	"context"
	"fmt"
	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/helper"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/indicators"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/order_management"
	"log"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/engine"
)

const name = "FuturesUniversalClassic"

type FuturesUniversalClassic struct {
	orderPlacer order_management.OrderPlacer
	config      *trading_system.FuturesSimpleConfig
	state       *state

	emitter engine.PositionEventEmitter // опциональный эмиттер событий (R3)
}

type state struct {
	startWindowSMA *float64
	endWindowSMA   *float64
	startWindowIdx *int
	endWindowIdx   *int
	koef           *float64

	openOrder *orders.Order
	openState *orders.OrderState
}

func NewFuturesUniversalClassic(orderPlacer order_management.OrderPlacer, config *trading_system.FuturesSimpleConfig) *FuturesUniversalClassic {
	return &FuturesUniversalClassic{
		orderPlacer: orderPlacer,
		config:      config,
		state:       &state{},
	}
}

func (f *FuturesUniversalClassic) Name() string {
	return name
}

// SetPositionEventEmitter задаёт эмиттер событий позиции/ордера (R3).
// Реализует engine.PositionEventEmitterSetter: движок внедряет sink в стратегию при старте.
func (f *FuturesUniversalClassic) SetPositionEventEmitter(em engine.PositionEventEmitter) {
	f.emitter = em
}

// RestorePosition внедряет восстановленную открытую позицию (R3.4, AC-HAPPY.10/11).
// Реализует engine.PositionRestorer: заполняет открытое состояние, чтобы сигнал на открытие
// (openOrder == nil) не разместил повторный ордер после перезапуска.
func (f *FuturesUniversalClassic) RestorePosition(ctx context.Context, order *orders.Order, state *orders.OrderState) error {
	f.state.openOrder = order
	f.state.openState = state
	return nil
}

func (f *FuturesUniversalClassic) HandleCandle(ctx context.Context, history *engine.PriceHistory, latestCandle *store.PriceCandle) error {
	// Быстрый выход при остановке движка (ctx.Done): не начинаем длинные операции
	// (расчёт SMA, размещение ордера), если контекст уже отменён (вытесняемость).
	if err := ctx.Err(); err != nil {
		return err
	}

	symbol := helper.CreateSymbolByTicker(latestCandle.Ticker, helper.Futures)
	size := 1

	curTimeInMinutes := helper.GetPriceTimeInMinutes(latestCandle)

	if curTimeInMinutes == f.config.StartWindowTime && f.state.startWindowSMA == nil {
		f.state.startWindowSMA = indicators.CalculateSMA(history.Slice, len(history.Slice)-1, 5)
		f.state.startWindowIdx = lo.ToPtr(len(history.Slice) - 1)

		log.Printf("\t[FuturesUniversalClassic] %s: time: %d, start window idx: %d, start window sma: %.4f", latestCandle.Datetime.Format(time.DateTime), curTimeInMinutes, *f.state.startWindowIdx, *f.state.startWindowSMA)
	}

	if curTimeInMinutes == f.config.EndWindowTime && f.state.endWindowSMA == nil {
		f.state.endWindowSMA = indicators.CalculateSMA(history.Slice, len(history.Slice)-1, 5)
		f.state.endWindowIdx = lo.ToPtr(len(history.Slice) - 1)

		log.Printf("\t[FuturesUniversalClassic] %s: time: %d, end window idx: %d, end window sma: %.4f", latestCandle.Datetime.Format(time.DateTime), curTimeInMinutes, *f.state.endWindowIdx, *f.state.endWindowSMA)

		// koef считаем только если есть оба SMA: если StartWindow-свеча была
		// пропущена (startWindowSMA == nil), коэффициент не вычисляем — сделка не откроется.
		if f.state.endWindowSMA != nil && f.state.startWindowSMA != nil {
			f.state.koef = lo.ToPtr((*f.state.endWindowSMA - *f.state.startWindowSMA) / (*f.state.startWindowSMA))
			log.Printf("\t[FuturesUniversalClassic] %s: time: %d, koef: %.4f", latestCandle.Datetime.Format(time.DateTime), curTimeInMinutes, *f.state.koef)
		}
	}

	if curTimeInMinutes == f.config.OpenDealTime && f.state.koef != nil && f.state.openOrder == nil {
		openSide := f.getOpenSide()

		// Если koef вне порогов (между ShortThreshold и LongThreshold), сторона не
		// определена — сделку пропускаем: открывающий ордер не выставляем.
		if openSide == v1.Side_SIDE_UNSPECIFIED {
			log.Printf("\t[FuturesUniversalClassic] %s: time: %d, пропуск открытия: koef вне порогов, сторона не определена", latestCandle.Datetime.Format(time.DateTime), curTimeInMinutes)
			return nil
		}

		order, orderState, err := f.orderPlacer.PlaceOrder(ctx, openSide, symbol, 1)
		if err != nil {
			return errors.Wrapf(err, "failed to place open order for symbol %s, side %d, size %d", symbol, openSide, size)
		}

		f.state.openOrder = order
		f.state.openState = orderState

		f.emit(ctx, engine.OrderPlacedEvent{Symbol: symbol, Side: openSide, Order: order, State: orderState},
			engine.PositionOpenedEvent{Symbol: symbol, Side: openSide, Order: order, State: orderState})

		log.Printf("\t[FuturesUniversalClassic] %s: open order: %+v, open state: %+v", latestCandle.Datetime.Format(time.DateTime), order, orderState)

		f.state.startWindowSMA = nil
		f.state.endWindowSMA = nil
	}

	if f.state.openOrder != nil && curTimeInMinutes == f.config.CloseDealTime {
		if f.state.openOrder == nil {
			return fmt.Errorf("cant send close deal - no open order, time: %d", curTimeInMinutes)
		}

		if f.state.openState == nil {
			return fmt.Errorf("cant send close deal - no open order state, time: %d", curTimeInMinutes)
		}

		closeSide := f.getOpponentSide(f.state.openOrder.Side)

		order, orderState, err := f.orderPlacer.PlaceOrder(ctx, closeSide, symbol, size)
		if err != nil {
			return errors.Wrapf(err, "failed to place close order for symbol %s, side %d, size %d", symbol, closeSide, size)
		}

		f.emit(ctx, engine.OrderPlacedEvent{Symbol: symbol, Side: closeSide, Order: order, State: orderState},
			engine.PositionClosedEvent{Symbol: symbol, Side: closeSide, Order: order, State: orderState})

		f.state.koef = nil
		f.state.openOrder = nil
		f.state.openState = nil
		log.Printf("\t[FuturesUniversalClassic] %s: close order: %+v, open state: %+v", latestCandle.Datetime.Format(time.DateTime), order, orderState)
	}

	return nil
}

// emit транслирует события в опциональный эмиттер (R3). Ни одного вызова при nil-эмиттере.
func (f *FuturesUniversalClassic) emit(ctx context.Context, evs ...interface{}) {
	if f.emitter == nil {
		return
	}
	for _, ev := range evs {
		switch e := ev.(type) {
		case engine.OrderPlacedEvent:
			f.emitter.OnOrderPlaced(ctx, e)
		case engine.PositionOpenedEvent:
			f.emitter.OnPositionOpened(ctx, e)
		case engine.PositionClosedEvent:
			f.emitter.OnPositionClosed(ctx, e)
		}
	}
}

func (f *FuturesUniversalClassic) getOpenSide() v1.Side {
	if f.state.koef == nil {
		return v1.Side_SIDE_UNSPECIFIED
	}

	if *f.state.koef >= f.config.LongThreshold {
		return v1.Side_SIDE_BUY
	}

	if *f.state.koef <= f.config.ShortThreshold {
		return v1.Side_SIDE_SELL
	}

	return v1.Side_SIDE_UNSPECIFIED
}

func (f *FuturesUniversalClassic) getOpponentSide(side v1.Side) v1.Side {
	switch side {
	case v1.Side_SIDE_BUY:
		return v1.Side_SIDE_SELL
	case v1.Side_SIDE_SELL:
		return v1.Side_SIDE_BUY
	default:
		return v1.Side_SIDE_UNSPECIFIED
	}
}
