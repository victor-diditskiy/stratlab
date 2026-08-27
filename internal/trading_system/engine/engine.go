package engine

import (
	"context"
	stderrors "errors"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/pkg/errors"

	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type Engine interface {
	Run(ctx context.Context, symbol string) <-chan error
}

// Пороговые значения эскалации: N последовательных ошибок (стратегии или
// персистентности) переводят робота в состояние error, закрывая слепую зону,
// когда робот «running», но фактически не торгует (AC-ERR).
const (
	defaultStrategyErrorThreshold = 5 // последовательных ошибок HandleCandle → стоп
	// Порог НЕКРИТИЧЕСКИХ ошибок персистентности sink (ордер/связывание) → стоп.
	// Критическая ошибка сохранения позиции останавливает робота сразу (AC-ERR.3), без порога.
	defaultSinkErrorThreshold = 5
)

type engine struct {
	assetService          finamclient.AssetService
	latestCandlesProvider finamclient.LatestCandlesProvider
	strategy              Strategy
	sink                  RobotEventSink // персистентность событий позиции/ордера (R3, опционально)

	priceChanClosed atomic.Bool
	prices          chan *store.PriceCandle
	errChan         chan error
	historyMu       sync.Mutex

	// Пороговая эскалация ошибок стратегии (AC-ERR): одиночные ошибки только
	// логируются, но при strategyErrThreshold последовательных сбоях движок
	// останавливается и ошибка уходит в errChan.
	strategyErrThreshold int
	consecutiveErrs      int
	errMu                sync.Mutex

	escalated    atomic.Bool // фатальная остановка инициирована
	escalateOnce sync.Once   // защита небуферизованного errChan от двойной отправки
}

// SetRobotEventSink подключает приёмник событий позиции/ордера (R3).
// Должен вызываться до Run; движок внедрит его в стратегию, если та поддерживает эмиттер.
func (e *engine) SetRobotEventSink(sink RobotEventSink) {
	e.sink = sink
}

func New(
	assetService finamclient.AssetService,
	latestCandlesProvider finamclient.LatestCandlesProvider,
	strategy Strategy,
) *engine {
	return &engine{
		assetService:          assetService,
		latestCandlesProvider: latestCandlesProvider,
		strategy:              strategy,

		prices:               make(chan *store.PriceCandle),
		errChan:              make(chan error),
		strategyErrThreshold: defaultStrategyErrorThreshold,
	}
}

// Run запускает движок с конкретной стратегией
func (e *engine) Run(ctx context.Context, symbol string) <-chan error {
	log.Printf("[Engine] 🚀 Запуск движка для стратегии %s", e.strategy.Name())

	// Внедряем sink событий в стратегию, если она это поддерживает (R3): события
	// открытия/закрытия позиции и размещения ордера перенаправляются в БД.
	if e.sink != nil {
		if setter, ok := e.strategy.(PositionEventEmitterSetter); ok {
			setter.SetPositionEventEmitter(e.sink)
		}
		// Внедряем пороговую эскалацию ошибок персистентности: sink вызывается
		// стратегией синхронно внутри HandleCandle, т.е. в той же горутине, что
		// и цикл run() — вызов escalate() безопасен без гонок.
		if fh, ok := e.sink.(interface{ SetFailureHandler(func(error)) }); ok {
			fh.SetFailureHandler(func(err error) { e.escalate(err) })
		}
	}

	go e.run(ctx, symbol)

	return e.errChan
}

func (e *engine) run(ctx context.Context, symbol string) {
	defer func() {
		e.priceChanClosed.Store(true)
		close(e.prices)
	}()
	defer close(e.errChan)

	priceHistory, err := e.getHistory(ctx, symbol)
	if err != nil {
		e.errChan <- errors.Wrapf(err, "failed to get history for %s", symbol)
		return
	}

	brokerTime, err := e.assetService.GetTime(ctx)
	if err != nil {
		e.errChan <- errors.Wrapf(err, "failed to get broker time")
		return
	}

	var prevPrice *store.PriceCandle
	for {
		select {
		case <-ctx.Done():
			log.Printf("[Engine] ⏹️ Остановка движка")
			return

		case price, ok := <-e.prices:
			if !ok {
				log.Printf("[Engine] ⚠️ Канал цен закрыт")
				return
			}

			if prevPrice == nil {
				locCandle := *price
				prevPrice = &locCandle
			} else {
				if prevPrice.Datetime != price.Datetime {
					if !hasPriceInHistory(priceHistory, price) {
						addPriceToHistory(priceHistory, price)
					}

					locCandle := *price
					prevPrice = &locCandle
				}
			}

			if price.Datetime.Before(brokerTime) {
				log.Printf("Получена историческая свеча %s, текущее время брокера %s", price.Datetime.Format(time.DateTime), brokerTime.Format(time.DateTime))
				continue
			}

			// Обрабатываем свечу. Одиночные ошибки логируются и не валят робота
			// (транзиентные сбои), но при strategyErrThreshold последовательных
			// ошибках движок останавливается и уходит в errChan (AC-ERR).
			err := e.strategy.HandleCandle(ctx, priceHistory, price)
			if err != nil {
				// Ошибка отмены контекста — штатный путь остановки (ctx.Done), а не
				// сбой стратегии: просто завершаем движок, статус будет stopped.
				if stderrors.Is(err, context.Canceled) || stderrors.Is(err, context.DeadlineExceeded) {
					log.Printf("Обработка свечи прервана остановкой: %v", err)
					return
				}
				n := e.recordStrategyError(err)
				log.Printf("ERROR: failed to process bar: %v", err)
				if n >= e.strategyErrThreshold {
					e.escalate(errors.Wrapf(err, "strategy %s failed %d consecutive times, aborting", e.strategy.Name(), n))
				}
			} else {
				e.resetStrategyErrors()
			}
			// Sink/стратегия могли эскалировать фатальную ошибку внутри HandleCandle
			// (та же горутина): выходим, иначе errChan не закроется.
			if e.escalated.Load() {
				return
			}
		}
	}
}

// recordStrategyError инкрементирует счётчик последовательных ошибок стратегии.
func (e *engine) recordStrategyError(_ error) int {
	e.errMu.Lock()
	defer e.errMu.Unlock()
	e.consecutiveErrs++
	return e.consecutiveErrs
}

// resetStrategyErrors сбрасывает счётчик при успешной обработке свечи.
func (e *engine) resetStrategyErrors() {
	e.errMu.Lock()
	defer e.errMu.Unlock()
	e.consecutiveErrs = 0
}

// escalate — единственная точка фатальной остановки движка: один раз отправляет
// ошибку в небуферизованный errChan и помечает движок остановленным. sync.Once
// защищает канал от двойной отправки (стратегия и sink могут сработать в одной
// свече), которая привела бы к дедлоку на unbuffered-канале.
func (e *engine) escalate(err error) {
	e.escalateOnce.Do(func() {
		e.escalated.Store(true)
		e.errChan <- err
	})
}

// SendPrice отправляет цену в движок
func (e *engine) SendPrice(ctx context.Context, priceCandle *store.PriceCandle) {
	// Защита от паники на nil-свече в run (разыменование *price).
	if priceCandle == nil {
		log.Println("nil candle: skip sending to engine")
		return
	}

	// Атомарный флаг защищает от гонки данных с run() (запись в priceChanClosed
	// в его defer). Между Load() и отправкой остаётся узкое окно «send on closed
	// channel», полностью закрыть которое можно только через канал уведомления.
	if e.priceChanClosed.Load() {
		log.Println("prevent sending candle to closed chan")
		return
	}

	select {
	case <-ctx.Done():
		log.Println("context done: stop sending candle")
		return
	case e.prices <- priceCandle:
		// Отправлено
		//default:
		// Канал переполнен — логируем
		//	log.Printf("[FilteredTrendV1] ⚠️ Канал цен переполнен для %s", s.symbol)
	}
}

// getHistory возвращает локальную историю
func (e *engine) getHistory(ctx context.Context, symbol string) (*PriceHistory, error) {
	var priceHistory *PriceHistory
	localShortHistory, err := e.latestCandlesProvider.ForLastDays(ctx, symbol, marketdata.TimeFrame_TIME_FRAME_M1, 5)
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch latest candles from provider")
	}

	e.historyMu.Lock()

	priceHistory = &PriceHistory{Map: make(map[string]*store.PriceCandle, len(localShortHistory))}
	for _, priceCandle := range localShortHistory {
		priceHistory.Slice = append(priceHistory.Slice, priceCandle)
		priceHistory.Map[priceCandle.Datetime.Format(time.RFC3339)] = priceCandle
	}

	e.historyMu.Unlock()

	log.Printf("[FilteredTrendV1] Длина локальной истории: %d", len(priceHistory.Slice))

	return priceHistory, nil
}
