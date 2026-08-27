package strategy

import (
	"context"
	"encoding/json"
	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/Ruvad39/go-finam-grpc"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/order_management"
	"log"
	"sync"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/pkg/errors"
	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/price/provider"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type PriceHistory struct {
	Slice []*store.PriceCandle
	Map   map[string]*store.PriceCandle
}

// FilteredTrendV1 — пример стратегии, реализующей RealtimePriceSubscriber
type FilteredTrendV1 struct {
	latestCandlesProvider finamclient.LatestCandlesProvider
	orderPlacer           order_management.OrderPlacer
	finamClient           *finam.Client

	prevBullish     *bool
	shortMA, longMA int

	// Проанализировать необходимость в
	symbol string

	// Для RealtimePriceSubscriber
	priceCh chan provider.BarEvent
	priceMu sync.RWMutex

	// Торговое состояние
	hasPosition bool
	posMu       sync.Mutex

	// Параметры стратегии
	historyMu sync.Mutex

	openPositionDate string
}

func NewFilteredTrendV1(
	latestCandlesProvider finamclient.LatestCandlesProvider,
	orderPlacer order_management.OrderPlacer,
	symbol string,
	shortMA, longMA int,
) *FilteredTrendV1 {
	return &FilteredTrendV1{
		latestCandlesProvider: latestCandlesProvider,
		orderPlacer:           orderPlacer,

		shortMA: shortMA,
		longMA:  longMA,

		symbol:  symbol,
		priceCh: make(chan provider.BarEvent),
	}
}

// ============= RealtimePriceSubscriber =============

// OnBar — вызывается провайдером при получении новой свечи
func (s *FilteredTrendV1) OnBar(ctx context.Context, event provider.BarEvent) {
	// Если есть канал — отправляем событие через него
	s.priceMu.RLock()
	ch := s.priceCh
	s.priceMu.RUnlock()

	select {
	case ch <- event:
		// Отправлено
		//default:
		// Канал переполнен — логируем
		//	log.Printf("[FilteredTrendV1] ⚠️ Канал цен переполнен для %s", s.symbol)
	}
}

// GetPriceChannel — возвращает канал для чтения
func (s *FilteredTrendV1) GetPriceChannel() <-chan provider.BarEvent {
	s.priceMu.RLock()
	defer s.priceMu.RUnlock()
	return s.priceCh
}

// Run — основная логика стратегии
// TODO:
//
//	После запуска воркера, запускать логику стратегии можно только после прогрева цен. Логика прогрева - ждать 3 цен по одной свече
//	Открыти позиции
//	Закрытие позиции
//	Потестить открытие сделки только после удержания тренда N баров после перелома скользящих
//	.
//	Проблема текущих SMA - при длинне 451 бар, берется посл индекс 450, от него считаемся начала свечи(SMA2) = 448,
//	и берутся элементы 448, 449. Получается, что берется SMA со сдвигом на 1 бар назад.
func (s *FilteredTrendV1) Run(ctx context.Context) error {
	// Проверяем, что канал установлен
	s.priceMu.RLock()
	ch := s.priceCh
	s.priceMu.RUnlock()

	if ch == nil {
		log.Printf("[FilteredTrendV1] ❌ Канал цен не установлен для %s", s.symbol)
		return nil
	}

	log.Printf("[FilteredTrendV1] 🚀 Запуск стратегии для %s", s.symbol)

	log.Printf("Config:\n\tshortMA: %d, \n\tlongMA: %d", s.shortMA, s.longMA)

	var priceHistory *PriceHistory
	localShortHistory, err := s.latestCandlesProvider.ForLastDays(ctx, s.symbol, marketdata.TimeFrame_TIME_FRAME_M1, 5)
	if err != nil {
		return errors.Wrap(err, "failed to fetch latest candles from provider")
	}

	s.historyMu.Lock()

	priceHistory = &PriceHistory{Map: make(map[string]*store.PriceCandle, len(localShortHistory))}
	for _, priceCandle := range localShortHistory {
		priceHistory.Slice = append(priceHistory.Slice, priceCandle)
		priceHistory.Map[priceCandle.Datetime.Format(time.RFC3339)] = priceCandle
	}

	s.historyMu.Unlock()

	log.Printf("[FilteredTrendV1] Длина локальной истории: %d", len(priceHistory.Slice))

	var prevPrice *store.PriceCandle
	for {
		select {
		case <-ctx.Done():
			log.Printf("[FilteredTrendV1] ⏹️ Остановка стратегии для %s", s.symbol)
			return ctx.Err()

		case event, ok := <-ch:
			if !ok {
				log.Printf("[FilteredTrendV1] ⚠️ Канал цен закрыт для %s", s.symbol)
				return nil
			}
			if event.Error != nil {
				log.Printf("[FilteredTrendV1] ❌ Ошибка получения цены: %v", event.Error)
				continue
			}

			candle := event.Candle

			if prevPrice == nil {
				locCandle := *candle
				prevPrice = &locCandle
			} else {
				if prevPrice.Datetime != candle.Datetime {
					if !hasPriceInHistory(priceHistory, candle) {
						addPriceToHistory(priceHistory, candle)
					}

					locCandle := *candle
					prevPrice = &locCandle
				}
			}

			//log.Printf("[FilteredTrendV1] %+v", *event.Candle)
			// Добавляем в историю
			s.historyMu.Lock()
			s.historyMu.Unlock()

			// Обрабатываем свечу
			err := s.processBar(ctx, priceHistory.Slice, candle)
			if err != nil {
				log.Printf("ERROR: failed to process bar: %v", err)
			}
		}
	}
}

// processBar — обработка новой свечи
func (s *FilteredTrendV1) processBar(ctx context.Context, history []*store.PriceCandle, bar *store.PriceCandle) error {
	curDatetime := bar.Datetime.Format(time.DateTime)
	closePrice := bar.Close

	//st := len(history) - s.shortMA - 1
	//smaSlice := history[st:1]
	//println(len(smaSlice))
	shortMA := calculateMA(history, s.shortMA)
	longMA := calculateMA(history, s.longMA)

	testSMA := calculateSMA(history, len(history)-1, s.shortMA)
	println(testSMA)
	if shortMA == 0 || longMA == 0 {
		log.Printf("[FilteredTrendV1] %s, shortMA=%.3f, longMA=%.3f", curDatetime, shortMA, longMA)
		return nil
	}

	//log.Printf("[FilteredTrendV1] %s: Close=%.3f, MA%d=%.3f, MA%d=%.3f", curDatetime, closePrice, s.shortMA, shortMA, s.longMA, longMA)

	// Сигналы
	s.posMu.Lock()
	defer s.posMu.Unlock()
	isBullish := shortMA > longMA

	if s.prevBullish == nil {
		s.prevBullish = &isBullish
		return nil
	}

	// Если текущая и предыдущие точки по одну сторону тренда
	// Проходим когда происходит перелом. т.е. когда prevBullish была true, а стала false. Или наоборот.
	if isBullish == *s.prevBullish {
		return nil
	}

	if s.hasPosition && bar.Date != s.openPositionDate {
		// Закрыть позицию
		err := s.closePosition(ctx, isBullish, closePrice)
		if err != nil {
			return errors.Wrap(err, "failed to close position")
		}

		s.openPositionDate = ""
	}

	if !s.hasPosition && bar.Datetime.Hour() < 19 {
		// Открыть позицию
		err := s.openPosition(ctx, isBullish, closePrice)
		if err != nil {
			return errors.Wrap(err, "failed to open position")
		}

		// Перелом обработан — фиксируем текущее направление тренда,
		// иначе следующая свеча снова будет считаться переломом.
		s.prevBullish = &isBullish

		s.openPositionDate = bar.Date
	}

	return nil
}

// calculateSMA вычисляет простое скользящее среднее для period баров назад от currentIdx (не включая currentIdx)
// Если i-period < 0, то берём от 0 до i (не включая i)
func calculateSMA(prices []*store.PriceCandle, currentIdx, period int) *float64 {
	if currentIdx <= 0 || len(prices) == 0 {
		return nil
	}

	startIdx := currentIdx - period
	if startIdx < 0 {
		startIdx = 0
	}
	available := currentIdx - startIdx
	if available <= 0 {
		return nil
	}

	var sum float64
	for i := startIdx; i < currentIdx; i++ {
		sum += prices[i].Close
	}
	sma := sum / float64(available)
	return &sma
}

// openPosition — открытие позиции.
// ВАЖНО: не берёт s.posMu — вызывающий (processBar) уже держит блокировку.
func (s *FilteredTrendV1) openPosition(ctx context.Context, isBullish bool, price float64) error {
	if s.hasPosition {
		return errors.New("position already open")
	}

	posDirection := "LONG"
	side := v1.Side_SIDE_BUY
	if !isBullish {
		side = v1.Side_SIDE_SELL
		posDirection = "SHORT"
	}

	log.Printf("[FilteredTrendV1] 📈 Открытие %s позиции по цене %.3f с сайзом %d", posDirection, price, 1)

	err := s.placeOrder(ctx, side, 1)
	if err != nil {
		return errors.Wrap(err, "failed to place order")
	}

	s.hasPosition = true

	return nil
}

// closePosition — закрытие позиции.
// ВАЖНО: не берёт s.posMu — вызывающий (processBar) уже держит блокировку.
func (s *FilteredTrendV1) closePosition(ctx context.Context, isBullish bool, price float64) error {
	if !s.hasPosition {
		return errors.New(" position not opened")
	}

	posDirection := "LONG"
	side := v1.Side_SIDE_BUY
	if !isBullish {
		side = v1.Side_SIDE_SELL
		posDirection = "SHORT"
	}

	log.Printf("[FilteredTrendV1] 📉 Закрытие %s позиции по цене %.3f с сайзом %d", posDirection, price, 1)

	err := s.placeOrder(ctx, side, 1)
	if err != nil {
		return errors.Wrap(err, "failed to place order")
	}

	s.hasPosition = false

	return nil
}

func (s *FilteredTrendV1) placeOrder(ctx context.Context, side v1.Side, size int) error {
	order, state, err := s.orderPlacer.PlaceOrder(ctx, side, s.symbol, size)
	if err != nil {
		return errors.Wrapf(err, "failed to place order for %s", s.symbol)
	}

	rawOrder, err := json.MarshalIndent(order, "", "    ")
	if err != nil {
		return errors.Wrap(err, "failed to marshal order")
	}

	rawOrderState, err := json.MarshalIndent(state, "", "    ")
	if err != nil {
		return errors.Wrap(err, "failed to marshal order state")
	}

	log.Printf("[FilteredTrendV1] Order %s", string(rawOrder))
	log.Printf("[FilteredTrendV1] State %s", string(rawOrderState))

	return nil
}
