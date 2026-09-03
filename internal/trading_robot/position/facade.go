// facade.go — RobotPositionFacade: per-робот фасад владения позицией (T-23, треб. 7–11, 16–17;
// AC-HAPPY.3/6/8, AC-EDGE.1/2/5/11, AC-ERR.1/5/6).
//
// Владеет АКТИВНОСТЬЮ робота вокруг фактов ядра PositionBook:
//   - жизненный цикл: robotID, runID (новый при рестарте), exchange, accountID, started/Start/Stop;
//   - эскалация: onFatal/escalate/fatalOnce/consecutiveF (остановка ТОЛЬКО своего робота);
//   - метрики с robotID-лейблом (M5/C2) на общем TradingRecorder;
//   - подписки на общую шину + роутинг «своих» событий к СВОЕМУ сегменту книги (Q5) + Unsubscribe (B2).
//
// Ядро книг (facts) фасад не ведёт — он держит свой сегмент book.Segment(robotID) и зовёт его
// напрямую (HandleStrategySignal/HandleExecutionResult/GetPosition/RestorePositions). Интерфейс
// сегмента без robotID (треб. 5). Фасад НЕ эскалирует за других роботов и не пишет чужие метрики.
//
// Реализует positionManager + fatalHandlerSetter движка (проверяется на этапе композиции engine.New,
// AC-ERR.3/M6): GetPosition(symbol) и SetFatalHandler(func(error)).
package position

import (
	"context"
	"sync"
	"time"

	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// RobotPositionFacade — per-робот фасад активности вокруг сегмента PositionBook (треб. 7).
type RobotPositionFacade struct {
	book      *PositionBook
	seg       *bookSegment
	robotID   string
	runID     string
	exchange  string
	accountID string // константа процесса (B5): счёт один на процесс, мульти-счёт вне T-23

	lcMu         sync.Mutex // защищает started/onFatal/consecutiveF/metrics
	started      bool
	onFatal      func(error)
	fatalOnce    sync.Once
	consecutiveF int
	metrics      metricsRecorder

	subsMu sync.Mutex
	subs   []events.Subscription // подписки фасада (Unsubscribe — B2)

	logger *zap.Logger
}

// NewRobotPositionFacade создаёт фасад робота поверх общего PositionBook: держит свой сегмент
// robotID и разделяемые зависимости книги. Подписки на шину регистрируются в Start()
// (ensureSubscribed), активация обработки — после Start() (V-13). logger необязателен.
func NewRobotPositionFacade(book *PositionBook, robotID, accountID string, logger *zap.Logger) *RobotPositionFacade {
	seg := book.Segment(robotID)
	return &RobotPositionFacade{
		book:      book,
		seg:       seg,
		robotID:   robotID,
		runID:     seg.runID,
		exchange:  seg.exchange,
		accountID: accountID,
		metrics:   nopMetrics{},
		logger:    logger,
	}
}

// SetRunID фиксирует текущий run робота в сегмент книги (треб. 7/17): при рестарте фасад создаётся
// заново либо обновляет runID у переживающего сегмента перед новым Restore/Run.
func (f *RobotPositionFacade) SetRunID(runID string) {
	f.lcMu.Lock()
	f.runID = runID
	f.lcMu.Unlock()
	f.seg.SetRunID(runID)
}

// SetExchange фиксирует биржевой контракт робота в сегменте (задел: сейчас один на процесс, B5).
func (f *RobotPositionFacade) SetExchange(exchange string) {
	f.lcMu.Lock()
	f.exchange = exchange
	f.lcMu.Unlock()
	f.seg.SetExchange(exchange)
}

// Start активирует обработку подписанных событий (V-13, треб. 24 step 7) и регистрирует подписки,
// если их ещё нет (первый Start — до engine.Run, чтобы не терять первый сигнал, AC-HAPPY.10).
// Возвращает ошибку, если подписку на шину не удалось зарегистрировать (робот без обработчиков
// не активируется — ошибка не подавляется).
func (f *RobotPositionFacade) Start() error {
	if err := f.ensureSubscribed(); err != nil {
		return err
	}
	f.lcMu.Lock()
	f.started = true
	f.lcMu.Unlock()
	return nil
}

// Stop деактивирует обработку и ОТПИСЫВАЕТСЯ от шины (B2/треб. 17): при остановке/рестарте робота
// старый фасад не должен оставлять второй обработчик (иначе двойная доставка сигналов/результатов).
// getPosition продолжает работать и после Stop (C3, AC-EDGE.5) — гейт по started тут нет.
func (f *RobotPositionFacade) Stop() {
	f.lcMu.Lock()
	f.started = false
	f.lcMu.Unlock()
	f.unsubscribe()
}

// isStarted возвращает, активирован ли фасад (V-13).
func (f *RobotPositionFacade) isStarted() bool {
	f.lcMu.Lock()
	defer f.lcMu.Unlock()
	return f.started
}

// GetPosition возвращает позицию symbol робота (треб. 8/26g): делегирует сегмент книги. Сигнатура
// не меняется для стратегии и positionManager движка (N2). Работает и после Stop (C3, AC-EDGE.5).
func (f *RobotPositionFacade) GetPosition(symbol string) *store.FinamPosition {
	return f.seg.GetPosition(symbol)
}

// SetFatalHandler задаёт колбэк фатальной ошибки (часть fatalHandlerSetter движка, N2/треб. 9):
// делегирует собственному onFatal/escalate. Вызывается один раз движком (M6/AC-ERR.3).
func (f *RobotPositionFacade) SetFatalHandler(fn func(error)) {
	f.lcMu.Lock()
	f.onFatal = fn
	f.lcMu.Unlock()
}

// SetMetricsRecorder заменяет счётчик сигналов на общий TradingRecorder (robotID как
// значение-лейбл, M5/C2). По умолчанию no-op.
func (f *RobotPositionFacade) SetMetricsRecorder(r metricsRecorder) {
	if r == nil {
		return
	}
	f.lcMu.Lock()
	f.metrics = r
	f.lcMu.Unlock()
}

// Restore восстанавливает позиции робота в его сегмент (треб. 10/17): оборачивает
// book.RestorePositions, измеряет длительность и эскалирует критический сбой (AC-ERR.2) per-робот.
func (f *RobotPositionFacade) Restore(ctx context.Context, symbol string) error {
	start := time.Now()
	defer func() {
		f.lcMu.Lock()
		rec := f.metrics
		f.lcMu.Unlock()
		rec.PositionRestoreObserve(symbol, time.Since(start).Seconds())
	}()
	if err := f.seg.RestorePositions(ctx, f.runID, f.accountID, symbol); err != nil {
		f.escalate(true, err)
		return err
	}
	return nil
}

// handleStrategySignal — подписка strategy.signal (Q5). Фильтрует по sig.RobotID == f.robotID:
// сигнал чужого/пустого робота игнорируется ВСЕМИ фасадами (K5, AC-EDGE.11), лог-warn «потерянное
// решение». Свой — в сегмент; по outcome считает метрики, на ошибке эскалирует (AC-ERR.1/5).
func (f *RobotPositionFacade) handleStrategySignal(ctx context.Context, ev events.Event) error {
	if !f.isStarted() {
		return nil
	}
	sig, ok := ev.(*events.StrategySignal)
	if !ok {
		return nil
	}
	// Q5/K5: атрибуция по robotID. Пустой/чужой RobotID (баг N1/чужой сигнал) — никто не реагирует.
	if sig.RobotID == "" || sig.RobotID != f.robotID {
		f.logger.Warn("strategy signal for another/unknown robot ignored",
			zap.String("got_robot", sig.RobotID), zap.String("my_robot", f.robotID),
			zap.String("symbol", sig.Symbol), zap.Int("intent", int(sig.Intent)))
		return nil
	}

	oc, err := f.seg.HandleStrategySignal(ctx, sig)
	if err != nil {
		f.escalate(true, err)
		return nil
	}
	if oc.Rejected {
		f.recordSignalRejected(oc.Symbol, oc.Reason)
	} else if oc.Published {
		f.recordSignalPublished(oc.Symbol)
	}
	return nil
}

// handleExecutionResult — подписка execution.result (Q5). Корреляцию по requestID выполняет сам
// сегмент (чужой неизвестен → игнорируется, AC-EDGE.2). K1/AC-ERR.6: фасад проверяет признак
// критичности результата (Success == false && Critical — ордер у брокера, но не в БД) и
// эскалирует ТОЛЬКО своего робота (per-робот). Ошибки персиста перехода (AC-ERR.4/5) — тоже сюда.
func (f *RobotPositionFacade) handleExecutionResult(ctx context.Context, ev events.Event) error {
	if !f.isStarted() {
		return nil
	}
	res, ok := ev.(*events.ExecutionResult)
	if !ok {
		return nil
	}
	// Q5/K2: атрибуция по requestID — результат чужого сегмента этот фасад не обрабатывает и НЕ
	// эскалирует (шина доставляет результат всем фасадам; эскалация per-робот — только владельцу).
	if !f.seg.hasPending(res.RequestID) {
		f.logger.Debug("execution result for another robot ignored",
			zap.String("my_robot", f.robotID), zap.String("request_id", res.RequestID.String()))
		return nil
	}
	// K1/K2/AC-ERR.6: критический сбой персиста размещённого ордера (Success==false && Critical —
	// ордер у брокера, но не в БД) → эскалация per-робот, только владелец requestID останавливается.
	if !res.Success && res.Critical {
		f.logger.Error("CRITICAL execution result: placed order not persisted",
			zap.String("robot_id", f.robotID), zap.String("request_id", res.RequestID.String()))
		f.escalate(true, errors.Errorf("placed order not persisted, request_id=%s", res.RequestID.String()))
	}
	if err := f.seg.HandleExecutionResult(ctx, res); err != nil {
		f.escalate(true, err)
	}
	return nil
}

// recordSignalRejected считает SignalRejected(robotID, symbol, reason) на общем рекордере (M5).
func (f *RobotPositionFacade) recordSignalRejected(symbol, reason string) {
	f.lcMu.Lock()
	rec := f.metrics
	f.lcMu.Unlock()
	rec.SignalRejected(f.robotID, symbol, reason)
}

// recordSignalPublished считает SignalPublished(symbol) на общем рекордере.
func (f *RobotPositionFacade) recordSignalPublished(symbol string) {
	f.lcMu.Lock()
	rec := f.metrics
	f.lcMu.Unlock()
	rec.SignalPublished(symbol)
}

// ensureSubscribed регистрирует подписки фасада, если их ещё нет (первый Start или после Stop+Start).
// Ошибка подписки не подавляется: фасад без обработчиков не должен тихо «работать» вхолостую.
// При сбое второй подписки первая отписывается, чтобы не осталось частичного обработчика.
func (f *RobotPositionFacade) ensureSubscribed() error {
	f.subsMu.Lock()
	defer f.subsMu.Unlock()
	if len(f.subs) > 0 {
		return nil
	}
	s1, err := f.book.bus.Subscribe(events.TopicStrategySignal, f.handleStrategySignal)
	if err != nil {
		return errors.Wrap(err, "failed to subscribe facade to strategy.signal")
	}
	s2, err := f.book.bus.Subscribe(events.TopicExecutionResult, f.handleExecutionResult)
	if err != nil {
		s1.Unsubscribe()
		return errors.Wrap(err, "failed to subscribe facade to execution.result")
	}
	f.subs = append(f.subs, s1, s2)
	return nil
}

// unsubscribe отменяет подписки фасада (B2/треб. 17): при остановке/рестарте робота, чтобы не
// осталось второго обработчика → двойная доставка сигналов/результатов.
func (f *RobotPositionFacade) unsubscribe() {
	f.subsMu.Lock()
	subs := f.subs
	f.subs = nil
	f.subsMu.Unlock()
	for _, s := range subs {
		s.Unsubscribe()
	}
}

// escalate обрабатывает фатальную ошибку per-робот: критическая — сразу (AC-ERR.3); некритичные —
// по достижении порога (AC-ERR.4); fatalOnce гарантирует ровно одну остановку робота. Робот A
// останавливается сам; роботы B не затронуты (эскалация per-робот, треб. 8/AC-ERR.6).
func (f *RobotPositionFacade) escalate(critical bool, err error) {
	f.lcMu.Lock()
	fn := f.onFatal
	f.consecutiveF++
	n := f.consecutiveF
	f.lcMu.Unlock()

	if critical || n >= defaultFatalThreshold {
		if critical {
			f.logger.Error("CRITICAL position manager error", zap.Error(err))
		} else {
			f.logger.Error("position manager persistence error threshold reached", zap.Error(err))
		}
		if fn != nil {
			f.fatalOnce.Do(func() { fn(err) })
		}
		return
	}
	f.logger.Error("position manager persistence error", zap.Error(err))
}
