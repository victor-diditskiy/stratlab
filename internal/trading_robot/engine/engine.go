// Package engine — упрощённый движок робота (фаза 6, треб. 17–20, V-10).
// Движок владеет циклом обработки свечей и эскалацией фатальных ошибок, но НЕ владеет
// позицией и НЕ исполняет заявки: позицию он подтягивает из position.Manager и передаёт
// в HandleCandle (треб. 18, AC-EDGE.4), а эскалацию PM/Executor провязывает в errChan
// (треб. 18/21, AC-ERR.5). sink/restorer и stdlib log удалены (треб. 17, 29a/29b).
package engine

import (
	"context"
	stderrors "errors"
	"fmt"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/marketdata"
	"github.com/pkg/errors"
	"go.uber.org/zap"

	finamclient "github.com/victor-diditskiy/finam-downloader/internal/finam/client"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/tools"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/brokerretry"
)

type Engine interface {
	Run(ctx context.Context, symbol string) <-chan error
	// SendPrice доставляет свечу в движок (обязателен: движок — RealtimePriceSubscriber провайдера,
	// runner подписывает его интерфейсно, R2.9/AC-HAPPY.4).
	SendPrice(ctx context.Context, price *store.PriceCandle)
	// HealthSnapshot отдаёт хелс-снимок движка (R6.28/AC-HAPPY.12, интерфейс-задел t-24;
	// построение наблюдаемости поверх — t-26): свежесть цен (lastProcessedAt), живость
	// цикла решений, открытость errChan, живость контекста запуска.
	HealthSnapshot() HealthInfo
}

// HealthInfo — хелс-снимок движка (задел для наблюдаемости t-26). Все поля — факты владельца
// (движка), читаются атомиками без блокировок.
type HealthInfo struct {
	// LastProcessedAt — время обработки последней свечи (zero — свечей ещё не было: прогрев).
	LastProcessedAt time.Time
	// LoopAlive — жива ли горутина цикла решений (run ещё не завершилась).
	LoopAlive bool
	// ErrChOpen — открыт ли канал ошибок (терминации ещё не было).
	ErrChOpen bool
	// ContextDone — отменён ли контекст запуска (движок штатно останавливается).
	ContextDone bool
}

// Порог эскалации ошибок стратегии: N последовательных ошибок HandleCandle переводят
// робота в состояние error, закрывая слепую зону, когда робот «running», но фактически
// не торгует (AC-ERR.2). Пороговая ветка у Executor отсутствует (сбой персиста ордера —
// КРИТИЧЕН, AC-ERR.7).
const defaultStrategyErrorThreshold = 5

// Last day of appeal — дедлайн форс-закрытия позиции (t-46). Единый источник истины для движка
// (Hour() >= 15) и стратегии (curTimeInMinutes >= 900): у движка НЕТ доступа к шине заявок, поэтому
// форс-закрытие ОТКРЫТОЙ позиции на 15:00 размещает сама стратегия, а движок на 15:00 терминирует
// ЗАВИСШИЙ closing (in-flight close доверен брокеру). 15:00 — MSK, минуты от 00:00 (900).
const (
	LastDayForceCloseHour   = 15
	LastDayForceCloseMinute = LastDayForceCloseHour * 60 // 900
)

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
	// priceDone — канал уведомления о закрытии prices (t-44): закрывается РАНЬШЕ close(prices) в defer
	// run(). SendPrice селектит по нему в ТОМ ЖЕ select, что и отправка — полностью закрывает окно
	// «send on closed channel» (раньше оставалась TOCTOU между проверкой priceChanClosed и отправкой).
	priceDone chan struct{}
	historyMu sync.Mutex
	// startupAfter — инжектируемый таймер для терпеливого старта (t-45, startup_retry.go): backoff-паузы
	// ретрая gRPC-вызовов. Дефолт time.After; юнит-тесты пакета переопределяют напрямую (без реальных пауз).
	startupAfter func(time.Duration) <-chan time.Time

	// runCtx — контекст последнего вызова Run (для ContextDone в HealthSnapshot); nil до Run.
	runCtx atomic.Pointer[context.Context] // *context.Context

	// Пороговая эскалация ошибок стратегии (AC-ERR.2): одиночные ошибки только
	// логируются, но при strategyErrThreshold последовательных сбоях движок
	// останавливается и ошибка уходит в errChan.
	strategyErrThreshold int
	consecutiveErrs      int
	errMu                sync.Mutex
	// lastDayAnnounced — одноразовое предупреждение «last day of appeal matched» (t-46): иначе движок
	// печатает его на КАЖДУЮ свечу в последний день (было 887× в logs7). Guard — цикл решений run()
	// (или прямой вызов в юнит-тесте), без конкуренции.
	lastDayAnnounced bool

	escalated    atomic.Bool // фатальная остановка инициирована
	escalateOnce sync.Once   // защита небуферизованного errChan от двойной отправки

	// Хелс-снимок (R6.28/AC-HAPPY.12): обновляются в цикле решений/Run, читаются HealthSnapshot.
	lastProcessedNano atomic.Int64 // unix-nano последней обработанной свечи (0 — не было)
	loopAlive         atomic.Bool  // горутина цикла решений жива
	errChOpen         atomic.Bool  // errChan открыт (терминации не было)

	// t-26 (D.11): паник-счётчик per-робот границы. nil-tolerant (nil → no-op); атрибуция robotID
	// задаётся проводкой (runner_wiring) из фасада — движок сам robotID не знает.
	panicCounter panicCounter
	robotID      string
}

// panicCounter — паник-счётчик per-робот границы (D.11); реализуется *monitoring.PanicMetrics.
type panicCounter interface {
	IncRobot(robotID string)
}

// SetPanicMetrics провязывает паник-счётчик и robotID для атрибуции (t-26, D.11). nil → no-op.
func (e *engine) SetPanicMetrics(pc panicCounter, robotID string) {
	e.panicCounter = pc
	e.robotID = robotID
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
		priceDone:            make(chan struct{}),
		strategyErrThreshold: defaultStrategyErrorThreshold,
		startupAfter:         time.After,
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

	e.runCtx.Store(&ctx)
	e.errChOpen.Store(true)
	e.loopAlive.Store(true)
	go func() {
		defer e.loopAlive.Store(false)
		e.run(ctx, symbol)
	}()

	return e.errChan
}

// HealthSnapshot отдаёт хелс-снимок движка (R6.28/AC-HAPPY.12): факты на атомиках, без блокировок.
func (e *engine) HealthSnapshot() HealthInfo {
	h := HealthInfo{LoopAlive: e.loopAlive.Load(), ErrChOpen: e.errChOpen.Load()}
	if n := e.lastProcessedNano.Load(); n != 0 {
		h.LastProcessedAt = time.Unix(0, n)
	}
	if ptr := e.runCtx.Load(); ptr != nil {
		h.ContextDone = (*ptr).Err() != nil
	}
	return h
}

func (e *engine) run(ctx context.Context, symbol string) {
	defer func() {
		e.priceChanClosed.Store(true)
		close(e.priceDone) // t-44: уведомляем подписчиков о скором закрытии ДО close(e.prices); SendPrice селектит по нему
		close(e.prices)
	}()
	// Хелс-снимок (R6.28): канал ошибок закрывается — снимок должен показать ErrChOpen=false
	// ДО фактического close (упорядочивание через атомик, читатель снимка — другая горутина).
	defer e.errChOpen.Store(false)
	defer close(e.errChan)
	// Задача 5, п.1 (per-robot crash barrier): recover-дефер регистрируем ПОСЛЕДНИМ (LIFO → выполняется
	// ПЕРВЫМ). Паника стратегии/движка (HandleCandle) эскалируется значением в errChan ДО close(e.errChan):
	// читатель (r.observe) получит «значение + close» → корректная классификация ReasonCrash (backoff +
	// авто-рестарт со свежим состоянием), а НЕ тихий close-без-значения (ушедший бы в stopped/lost).
	defer func() {
		if r := recover(); r != nil {
			// t-26 (D.11/D.13): паника стратегии/движка — per-робот счётчик + лог со стеком.
			if e.panicCounter != nil {
				e.panicCounter.IncRobot(e.robotID)
			}
			e.logger.Error("PANIC in engine.run",
				zap.Bool("panic", true),
				zap.String("robot_id", e.robotID),
				zap.Any("panic", r),
				zap.ByteString("stack", debug.Stack()))
			e.escalate(fmt.Errorf("strategy panic: %v", r))
		}
	}()

	ticker := tools.GetTickerFromSymbol(symbol)

	// t-45 (аномалия logs6 №1): старт ТЕРПИТ транзиентные флапы брокера. getHistory/GetTime — gRPC к брокеру:
	// ретрай с ограниченным backoff (startup_retry.go), краш только на фатальной ошибке или после исчерпания
	// окна терпения (длительная недоступность). getSecurity — БД (иной домен отказа) один-разово. При стопе
	// робота во время терпеливого старта (ctx.Done) — выход без ложного краша (errChan не получает значение →
	// наблюдатель классифицирует stopped по termReason).
	security, err := e.getSecurity(ctx, ticker)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		e.errChan <- errors.Wrapf(err, "failed to get security by trade code %s", symbol)
		return
	}

	priceHistory, err := brokerretry.Retry(ctx, e.logger, e.startupAfter, "history "+symbol,
		engineStartupMaxAttempts, engineStartupBackoffBase, engineStartupBackoffCap,
		func(c context.Context) (*PriceHistory, error) { return e.getHistory(c, symbol) })
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		e.errChan <- errors.Wrapf(err, "failed to get history for %s", symbol)
		return
	}

	brokerTime, err := brokerretry.Retry(ctx, e.logger, e.startupAfter, "broker time "+symbol,
		engineStartupMaxAttempts, engineStartupBackoffBase, engineStartupBackoffCap,
		func(c context.Context) (time.Time, error) { return e.assetService.GetTime(c) })
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		e.errChan <- errors.Wrapf(err, "failed to get broker time")
		return
	}

	// t-41 (треб. 2, AC-HAPPY.3): прогрев стейта стратегии после загрузки истории и получения брокерского
	// времени, до первого live-решения. Вызов нефатален: при ошибке — Warn и продолжение (HandleCandle
	// пересчитает стейт на live-свечах); единственный источник ошибки — setSecurityBy (БД), он выполняется
	// до установки окон → частичное состояние не возникает (треб. 2). Zero brokerTime (патология GetTime
	// без ошибки, AC-ERR.2) или nil-история — пропуск вызова.
	if priceHistory != nil && !brokerTime.IsZero() {
		if err := e.strategy.WarmUp(ctx, priceHistory, brokerTime); err != nil {
			e.logger.Warn("strategy warm-up failed, will recompute on live candles",
				zap.String("symbol", symbol),
				zap.String("strategy", e.strategy.Name()),
				zap.Error(err))
		}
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
			e.lastProcessedNano.Store(time.Now().UnixNano())

			// Позиция робота из PM (ребро engine→PM, треб. 18, AC-EDGE.4): nil для
			// draft/отсутствующей позиции, снапшот — для открытой.
			position := e.positions.GetPosition(symbol)

			if e.isLastDayOfAppeal(security, price.Datetime) {
				if position == nil {
					e.logger.Warn("engine stop: last day of security appeal comes",
						zap.String("symbol", symbol),
						zap.String("strategy", e.strategy.Name()),
					)
					// Типизированный бизнес-стоп (Q7, AC-ERR.2/EDGE.6): НЕ краш и НЕ пустое закрытие —
					// супервизор финализирует last_day как stopped без авто-рестарта.
					e.sendBizStop(symbol)
					return
				}

				// Дедлайн 15:00 (t-46). В 11:00 НЕ киллаем: конфиги робота закрывают на своём
				// close_deal_time (11:00–12:30 MSK), подтверждённое закрытие (position == nil) выше
				// завершает движок штатно (как 10:05→10:06). Форс-закрытие ОТКРЫТОЙ позиции на 15:00
				// размещает сама стратегия (у движка нет доступа к шине заявок); здесь — терминал для
				// ЗАВИСШЕГО closing, чтобы робот с долгим/неисполнимым филлом не крутился вечно
				// (вместо прежнего жёсткого кила в 11:00, бросавшего позицию открытой).
				if price.Datetime.Hour() >= LastDayForceCloseHour { // 15:00 MSK
					if position.Status == store.PositionStatusClosing {
						// t-27 AC-EDGE.16: held-closing — близ-ИДУЩАЯ, а не «has open position».
						// Корректно завершаем last_day (закрытие идёт/доверено брокеру).
						e.logger.Warn("engine stop: last day of security appeal comes. CLOSE IN PROGRESS",
							zap.String("symbol", symbol),
							zap.String("strategy", e.strategy.Name()),
							zap.String("position", position.ID),
						)
						e.sendBizStop(symbol)
						return
					}
					// position.Status == open: НЕ останавливаем — стратегия в этот же тик разместит IntentClose.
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

	// Одноразовое предупреждение (t-46): иначе «last day of appeal matched» печатается на КАЖДУЮ свечу
	// в последний день (~887 строк в logs7). Дальше — тихо, до завершения робота.
	if !e.lastDayAnnounced {
		e.lastDayAnnounced = true
		e.logger.Warn("last day of appeal matched",
			zap.String("trade_code", security.TradeCode),
			zap.String("last_day", security.LastDayOfAppeal.String()))
	}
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

// sendBizStop отправляет типизированный бизнес-стоп (last_day) через тот же
// escalateOnce (Q7, AC-ERR.2/EDGE.6): гонка с параллельным escalate-крашем
// (эскалация фасада в той же свече) не даёт второй send на unbuffered errChan —
// побеждает первый (краш приоритетнее бизнес-стопа, читатель получит ровно одно значение).
func (e *engine) sendBizStop(symbol string) {
	e.escalateOnce.Do(func() {
		e.errChan <- &BizStop{Symbol: symbol}
	})
}

// SendPrice отправляет цену в движок.
func (e *engine) SendPrice(ctx context.Context, priceCandle *store.PriceCandle) {
	// Защита от паники на nil-свече в run (разыменование *price).
	if priceCandle == nil {
		e.logger.Warn("nil candle: skip sending to engine")
		return
	}

	// Быстрый путь: канал уже (почти) закрыт — не заходим в select.
	if e.priceChanClosed.Load() {
		e.logger.Warn("prevent sending candle to closed chan")
		return
	}

	// t-44 (фикс «send on closed channel»): полное закрытие TOCTOU-окна — селектим priceDone в ТОМ ЖЕ
	// select, что и отправку. run() закрывает priceDone ДО close(e.prices): как только priceDone закрыт,
	// ветка <-priceDone постоянно готова, и send в закрытый e.prices не выбирается → паника исключена
	// (флаг-проверка выше остаётся лишь дешёвым early-return). Единственный полноценный фикс по
	// прежнему комментарию («только через канал уведомления»).
	select {
	case <-ctx.Done():
		e.logger.Warn("context done: stop sending candle")
		return
	case <-e.priceDone:
		return
	case e.prices <- priceCandle:
		// Отправлено
	}
}

// getHistory возвращает локальную историю свечей для греющего горизонта движка (t-41, треб. 3).
// Горизонт — [now-48h, now]: для прогрева WarmUp нужны свечи ДО момента окна; брокер может не вернуть
// свечи последних 1-2 минут — это допустимо (следствие-край hasPriceInHistory-дедупа документировано,
// треб. 8/AC-EDGE.4/5).
func (e *engine) getHistory(ctx context.Context, symbol string) (*PriceHistory, error) {
	tm := time.Now()
	from := tm.Add(-48 * time.Hour)
	to := tm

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

	// Дефенс на возможный кламп to=now (треб. 9, AC-EDGE.9): фактическая гранулярность возврата истории
	// брокера неизвестна. Если при старте посреди дня последняя свеча истории старее now-3h — подозрение
	// на кламп → WarmUp может не найти окно; деградация до live-пересчёта безопасна (Warn, не ошибка).
	// getHistory выполняется до GetTime, поэтому кламп-проверка опирается на системное время.
	if len(priceHistory.Slice) > 0 {
		last := priceHistory.Slice[len(priceHistory.Slice)-1]
		if last.Datetime.Before(tm.Add(-3 * time.Hour)) {
			e.logger.Warn("history tail is older than now-3h: possible clamp of to=now",
				zap.String("symbol", symbol),
				zap.Time("last_candle", last.Datetime),
				zap.Time("now", tm))
		}
	}

	e.logger.Debug("local history loaded",
		zap.Int("len", len(priceHistory.Slice)),
	)

	return priceHistory, nil
}
