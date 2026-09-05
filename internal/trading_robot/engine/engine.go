// Package engine — упрощённый движок робота (фаза 6, треб. 17–20, V-10).
// Движок владеет циклом обработки свечей и эскалацией фатальных ошибок, но НЕ владеет
// позицией и НЕ исполняет заявки: позицию он подтягивает из position.Manager и передаёт
// в HandleCandle (треб. 18, AC-EDGE.4), а эскалацию PM/Executor провязывает в errChan
// (треб. 18/21, AC-ERR.5). sink/restorer и stdlib log удалены (треб. 17, 29a/29b).
package engine

import (
	"context"
	stderrors "errors"
	"github.com/victor-diditskiy/finam-downloader/internal/tools"
	"sync"
	"sync/atomic"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/pkg/errors"
	"go.uber.org/zap"

	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type Engine interface {
	Run(ctx context.Context, symbol string) <-chan error
}

// Порог эскалации ошибок стратегии: N последовательных ошибок HandleCandle переводят
// робота в состояние error, закрывая слепую зону, когда робот «running», но фактически
// не торгует (AC-ERR.2). Пороговая ветка у Executor отсутствует (сбой персиста ордера —
// КРИТИЧЕН, AC-ERR.7).
const defaultStrategyErrorThreshold = 5

// positionManager — источник текущей позиции робота по символу (реализует *position.Manager).
// Возвращает nil для draft/отсутствующей позиции и снапшот открытой — иначе (AC-EDGE.4).
type positionManager interface {
	GetPosition(symbol string) *store.FinamPosition
}

// fatalHandlerSetter — сущность с колбэком фатальной ошибки (PM, Executor; треб. 21).
// Движок провазывает этот колбэк в errChan: любая фатальная ошибка (критическая или
// пороговая) останавливает робота (AC-ERR.2/3/4/5/7).
type fatalHandlerSetter interface {
	SetFatalHandler(func(error))
}

// securitiesStore — узкая зависимость поиска security по TradeCode (реализуется
// *store.SecuritiesStore). Нужна для блокировки открытия в последний день обращения фьючерса.
type securitiesStore interface {
	FindBy(ctx context.Context, filter store.SecurityFilter) ([]*store.Security, error)
}

type engine struct {
	assetService          finamclient.AssetService
	latestCandlesProvider finamclient.LatestCandlesProvider
	securities            securitiesStore
	strategy              Strategy
	positions             positionManager
	logger                *zap.Logger

	priceChanClosed atomic.Bool
	prices          chan *store.PriceCandle
	errChan         chan error
	historyMu       sync.Mutex

	// Пороговая эскалация ошибок стратегии (AC-ERR.2): одиночные ошибки только
	// логируются, но при strategyErrThreshold последовательных сбоях движок
	// останавливается и ошибка уходит в errChan.
	strategyErrThreshold int
	consecutiveErrs      int
	errMu                sync.Mutex

	escalated    atomic.Bool // фатальная остановка инициирована
	escalateOnce sync.Once   // защита небуферизованного errChan от двойной отправки
}

// New создаёт движок. positionManager обязателен (движок подтягивает позицию для
// HandleCandle, треб. 18); Эскалация positionManager
// (фасад PM) провязывается в errChan из конструктора (треб. 18/21, AC-ERR.5).
//
// M6/fail-fast (AC-ERR.3): positions ОБЯЗАН реализовывать fatalHandlerSetter (фасад/PM). Если нет —
// движок возвращает ошибку, а не игнорирует молча: фатальные ошибки позиции (критическая или по
// порогу) иначе не останавливали бы робота. WireFatal удалён (K1): Executor больше не эскалирует сам,
// эскалация — у фасада (единственного fatalHandlerSetter), поэтому движку достаточно одного провяза.
func New(
	securities securitiesStore,
	assetService finamclient.AssetService,
	latestCandlesProvider finamclient.LatestCandlesProvider,
	strategy Strategy,
	positions positionManager,
	logger *zap.Logger,
) (*engine, error) {
	fh, ok := positions.(fatalHandlerSetter)
	if !ok {
		return nil, errors.New("positions must implement fatalHandlerSetter (facade/pm)")
	}
	e := &engine{
		securities:            securities,
		assetService:          assetService,
		latestCandlesProvider: latestCandlesProvider,
		strategy:              strategy,
		positions:             positions,
		logger:                logger,

		prices:               make(chan *store.PriceCandle),
		errChan:              make(chan error),
		strategyErrThreshold: defaultStrategyErrorThreshold,
	}

	// Эскалация PM/фасада — из конструктора (AC-ERR.5): критическая ошибка позиции или
	// превышение порога не-критичных сбоев останавливают движок напрямую.
	fh.SetFatalHandler(func(err error) { e.escalate(err) })
	return e, nil
}

// Run запускает движок с конкретной стратегией.
func (e *engine) Run(ctx context.Context, symbol string) <-chan error {
	e.logger.Info("starting engine",
		zap.String("strategy", e.strategy.Name()), zap.String("symbol", symbol))

	go e.run(ctx, symbol)

	return e.errChan
}

func (e *engine) run(ctx context.Context, symbol string) {
	defer func() {
		e.priceChanClosed.Store(true)
		close(e.prices)
	}()
	defer close(e.errChan)

	ticker := tools.GetTickerFromSymbol(symbol)
	security, err := e.getSecurity(ctx, ticker)
	if err != nil {
		e.errChan <- errors.Wrapf(err, "failed to get security by trade code %s", symbol)
		return
	}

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
	var handledMinute time.Time // минута последней обработанной свечи (dedupe 1/мин, треб. 19)
	for {
		select {
		case <-ctx.Done():
			e.logger.Info("engine stopped", zap.String("symbol", symbol))
			return

		case price, ok := <-e.prices:
			if !ok {
				e.logger.Warn("prices channel closed", zap.String("symbol", symbol))
				return
			}

			if hasPriceInHistory(priceHistory, price) {
				continue
			}

			// История пополняется только новыми минутами (dedupe точных дублей свечи).
			if prevPrice == nil {
				locCandle := *price
				prevPrice = &locCandle
			} else if prevPrice.Datetime != price.Datetime {
				if !hasPriceInHistory(priceHistory, price) {
					addPriceToHistory(priceHistory, price)
				}
				locCandle := *price
				prevPrice = &locCandle
			}

			var cachedCandle bool
			// Исторические свечи (до времени брокера) в решения не идут (debug, AC-HAPPY.16).
			if price.Datetime.Before(brokerTime) {
				cachedCandle = true
			}

			// Dedupe решений: максимум одно в минуту (треб. 19, AC-HAPPY.6/16). Несколько
			// fill-свечей одной минуты не приводят к повторному решению; пропуск на debug.
			minute := price.Datetime.Truncate(time.Minute)
			if !handledMinute.IsZero() && handledMinute.Equal(minute) {
				//e.logger.Debug("dedupe: decision already made for this minute",
				//	zap.String("symbol", symbol),
				//	zap.Time("candle", price.Datetime))
				continue
			}
			handledMinute = minute

			// Позиция робота из PM (ребро engine→PM, треб. 18, AC-EDGE.4): nil для
			// draft/отсутствующей позиции, снапшот — для открытой.
			position := e.positions.GetPosition(symbol)

			if e.isLastDayOfAppeal(security, price.Datetime) {
				if position == nil {
					e.logger.Warn("WARNING engine stop because of last day of security appeal comes",
						zap.String("symbol", symbol),
						zap.String("strategy", e.strategy.Name()),
					)

					return
				}

				if price.Datetime.Hour() > 10 {
					e.logger.Error("CRITICAL engine stop because of last day of security appeal comes. HAS OPEN POSITION",
						zap.String("symbol", symbol),
						zap.String("strategy", e.strategy.Name()),
					)

					return
				}
			}

			// Обрабатываем свечу. Одиночные ошибки логируются и не валят робота
			// (транзиентные сбои), но при strategyErrThreshold последовательных
			// ошибках движок останавливается и уходит в errChan (AC-ERR.2).
			err := e.strategy.HandleCandle(ctx, priceHistory, price, position, cachedCandle)
			if err != nil {
				// Ошибка отмены контекста — штатный путь остановки (ctx.Done), а не
				// сбой стратегии: просто завершаем движок, статус будет stopped.
				if stderrors.Is(err, context.Canceled) || stderrors.Is(err, context.DeadlineExceeded) {
					e.logger.Info("candle handling aborted by stop", zap.Error(err))
					return
				}
				n := e.recordStrategyError(err)
				e.logger.Error("failed to process bar",
					zap.Error(err), zap.String("strategy", e.strategy.Name()))
				if n >= e.strategyErrThreshold {
					// Пороговая эскалация стратегии: маркер критичности не теряется
					// (треб. 20, AC-ERR.2) — лог с CRITICAL и zap.Bool("critical", true).
					fatalErr := errors.Wrapf(err, "strategy %s failed %d consecutive times, aborting", e.strategy.Name(), n)
					e.logger.Error("CRITICAL strategy escalation",
						zap.Error(fatalErr), zap.Bool("critical", true),
						zap.String("strategy", e.strategy.Name()), zap.Int("consecutive", n))
					e.escalate(fatalErr)
				}
			} else {
				e.resetStrategyErrors()
			}
			// Стратегия/PM/Executor могли эскалировать фатальную ошибку внутри HandleCandle
			// (та же горутина): выходим, иначе errChan не закроется.
			if e.escalated.Load() {
				return
			}
		}
	}
}

func (e *engine) getSecurity(ctx context.Context, ticker string) (*store.Security, error) {
	securities, err := e.securities.FindBy(ctx, store.SecurityFilter{TradeCode: ticker})
	if err != nil {
		return nil, errors.Wrapf(err, "failed to find security by trade code %s", ticker)
	}

	switch len(securities) {
	case 0:
		return nil, errors.Errorf("no securities found by trade code %s", ticker)
	case 1:
		return securities[0], nil
	default:
		return nil, errors.Errorf("too many(%d) securities found by trade code %s", len(securities), ticker)
	}
}

// isLastDayOfAppeal возвращает true, если на дату свечи tradeCode наступает последний день
// обращения фьючерса (LastDayOfAppeal) — открывать позицию нельзя. При security == nil
// (или security не найден / LastDayOfAppeal не заполнен) проверка пропускается (fail-open).
func (e *engine) isLastDayOfAppeal(security *store.Security, candleDate time.Time) bool {
	if security == nil {
		return false // security не загружен — проверка пропускается (fail-open)
	}

	candleDay := candleDate.UTC().Truncate(24 * time.Hour)

	if security.LastDayOfAppeal == nil {
		return false
	}
	if !security.LastDayOfAppeal.UTC().Truncate(24 * time.Hour).Equal(candleDay) {
		return false
	}

	e.logger.Info("last day of appeal matched",
		zap.String("trade_code", security.TradeCode),
		zap.String("last_day", security.LastDayOfAppeal.String()))
	return true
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
// защищает канал от двойной отправки (PM и Executor могут сработать в одной
// свече), которая привела бы к дедлоку на unbuffered-канале.
func (e *engine) escalate(err error) {
	e.escalateOnce.Do(func() {
		e.escalated.Store(true)
		e.errChan <- err
	})
}

// SendPrice отправляет цену в движок.
func (e *engine) SendPrice(ctx context.Context, priceCandle *store.PriceCandle) {
	// Защита от паники на nil-свече в run (разыменование *price).
	if priceCandle == nil {
		e.logger.Warn("nil candle: skip sending to engine")
		return
	}

	// Атомарный флаг защищает от гонки данных с run() (запись в priceChanClosed
	// в его defer). Между Load() и отправкой остаётся узкое окно «send on closed
	// channel», полностью закрыть которое можно только через канал уведомления.
	if e.priceChanClosed.Load() {
		e.logger.Warn("prevent sending candle to closed chan")
		return
	}

	select {
	case <-ctx.Done():
		e.logger.Warn("context done: stop sending candle")
		return
	case e.prices <- priceCandle:
		// Отправлено
	}
}

// getHistory возвращает локальную историю свечей для греющего горизонта движка.
func (e *engine) getHistory(ctx context.Context, symbol string) (*PriceHistory, error) {
	tm := time.Now()
	from := tm.Add(-48 * time.Hour)
	to := tm.Add(-3 * time.Hour)

	localShortHistory, err := e.latestCandlesProvider.ForPreviousPeriod(ctx, symbol, marketdata.TimeFrame_TIME_FRAME_M1, from, to)
	if err != nil {
		return nil, errors.Wrap(err, "failed to fetch latest candles for period from provider")
	}

	e.historyMu.Lock()
	defer e.historyMu.Unlock()

	priceHistory := &PriceHistory{Map: make(map[string]*store.PriceCandle, len(localShortHistory))}
	for _, priceCandle := range localShortHistory {
		priceHistory.Slice = append(priceHistory.Slice, priceCandle)
		priceHistory.Map[priceCandle.Datetime.Format(time.RFC3339)] = priceCandle
	}

	e.logger.Debug("local history loaded",
		zap.String("symbol", symbol), zap.Int("len", len(priceHistory.Slice)))

	return priceHistory, nil
}
