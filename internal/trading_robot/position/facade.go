// facade.go — RobotPositionFacade: per-робот фасад владения позицией (T-23, треб. 7–11, 16–17;
// T-22, треб. 23; AC-HAPPY.3/6/8, AC-EDGE.1/2/5/11/12, AC-ERR.1/3/5/6/7/8).
//
// Владеет АКТИВНОСТЬЮ робота вокруг фактов ядра PositionBook:
//   - жизненный цикл: robotID, runID (новый при рестарте), exchange, accountID, started/Start/Stop;
//   - воркер робота: фасад ВЛАДЕЕТ очередью+воркером (T-22) — Start регистрирует robotID в AsyncBus
//     chain-хендлером (вся цепочка в одной горутине: сегмент → Executor inline → применение результата),
//     Stop отменяет регистрацию (UnregisterRobot, AC-EDGE.12);
//   - эскалация: onFatal/escalate/fatalOnce/consecutiveF (остановка ТОЛЬКО своего робота); ошибка цепочки
//     воркера — КРИТИЧЕСКАЯ (треб. 23/AC-ERR.8), передаётся в onFatal AsyncBus per-робот;
//   - метрики с robotID-лейблом (M5/C2) на общем TradingRecorder.
//
// Ядро книг (facts) фасад не ведёт — он держит свой сегмент book.Segment(robotID) и зовёт его напрямую
// (HandleStrategySignal/HandleExecutionResult/GetPosition/RestorePositions). Интерфейс сегмента без
// robotID (треб. 5). Фасад НЕ эскалирует за других роботов и не пишет чужие метрики.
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
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// workerBus — очередь+воркер робота (реализуется *events.AsyncBus). Фасад владеет воркером/очередью
// СВОЕГО робота (T-22, треб. 23): Start регистрирует robotID с chain-хендлером, Stop — отменяет
// (UnregisterRobot, AC-EDGE.12). onFatal передаётся в RegisterRobot для критической эскалации per-робот.
type workerBus interface {
	RegisterRobot(robotID, robotName string, h events.SignalHandler, onFatal ...events.FatalHandler) error
	UnregisterRobot(robotID string)
}

// Параметры retry размещения близ-ордера (t-43, T-3/AC-EDGE.6/AC-ERR.1/6): всего до closePlaceMaxAttempts
// вызовов размещения — 1-я `Place` (с RequestID-дедупом), далее `PlaceRetry` (без дедупа), с backoff
// между ними. Задержки уважают ctx.Done (не растягивают graceful-shutdown).
const (
	closePlaceMaxAttempts = 3                      // всего вызовов размещения (1-я Place + до 2 PlaceRetry)
	closePlaceBackoff0    = 200 * time.Millisecond // перед retry №1
	closePlaceBackoff1    = 400 * time.Millisecond // перед retry №2
)

// orderExecutor — исполнитель заявок, вызываемый воркером INLINE (реализуется *executor.Executor,
// T-22/треб. 12). Place размещает ордер, персистит заявку и возвращает ExecutionResult как
// value-object (в т.ч. Critical при сбое персиста размещённого ордера — AC-ERR.7), без публикации.
type orderExecutor interface {
	Place(ctx context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error)
	// PlaceRetry — повторное размещение без подавления дубликатом по RequestID (t-43, T-3/AC-EDGE.6):
	// фасад зовёт его только для близ-retry после подтверждённого «заявка не создана».
	PlaceRetry(ctx context.Context, req *events.ExecutionRequest) (*events.ExecutionResult, error)
}

// RobotPositionFacade — per-робот фасад активности вокруг сегмента PositionBook (треб. 7).
type RobotPositionFacade struct {
	book      *PositionBook
	seg       *bookSegment
	workerBus workerBus     // очередь+воркер робота (T-22)
	exec      orderExecutor // общий исполнитель заявок, вызывается воркером inline (T-22/A2)
	robotID   string
	robotName string
	runID     string
	exchange  string
	accountID string // константа процесса (B5): счёт один на процесс, мульти-счёт вне T-23

	lcMu         sync.Mutex // защищает started/onFatal/consecutiveF/metrics
	started      bool
	onFatal      func(error)
	fatalOnce    sync.Once
	consecutiveF int
	metrics      metricsRecorder

	logger *zap.Logger
}

// NewRobotPositionFacade создаёт фасад робота поверх общего PositionBook: держит свой сегмент robotID,
// общие зависимости книги, очередь+воркера (workerBus) и общего исполнителя заявок (exec). Регистрация
// воркера — в Start() (треб. 24 step 7); GetPosition работает и до/после Start. logger необязателен.
func NewRobotPositionFacade(book *PositionBook, workerBus workerBus, exec orderExecutor, robotID, robotName, accountID string, logger *zap.Logger) *RobotPositionFacade {
	seg := book.Segment(robotID)
	seg.SetRobotName(robotName)
	if logger == nil {
		logger = zap.NewNop()
	}
	// Единый журнал (П4): per-робот производный логгер — robot_id/robot_name на всех записях фасада,
	// в т.ч. на критической эскалации escalate (иначе «чей робот упал» теряется).
	logger = logger.With(zap.String("robot_id", robotID), zap.String("robot_name", robotName))
	return &RobotPositionFacade{
		book:      book,
		seg:       seg,
		workerBus: workerBus,
		exec:      exec,
		robotID:   robotID,
		robotName: robotName,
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

// Start активирует обработку сигналов робота (треб. 24 step 7): регистрирует robotID в AsyncBus
// chain-хендлером (создаёт очередь+воркера робота). Вызывается ДО engine.Run, чтобы не терять первый
// сигнал (AC-HAPPY.10). Возвращает ошибку, если воркер не удалось зарегистрировать (робот без
// обработчика не активируется — ошибка не подавляется).
func (f *RobotPositionFacade) Start() error {
	if err := f.workerBus.RegisterRobot(f.robotID, f.robotName, f.onStrategySignal, func(err error) {
		// onFatal воркера: ошибка цепочки КРИТИЧЕСКАЯ (треб. 23/AC-ERR.8) — эскалация per-робот.
		f.escalate(true, err)
	}); err != nil {
		return err
	}
	f.lcMu.Lock()
	f.started = true
	f.lcMu.Unlock()
	return nil
}

// Stop останавливает воркера робота (треб. 17/AC-EDGE.12): текущий in-flight доигрывается, удержанные/
// очередные сигналы отбрасываются, робот удаляется из роутера (повторные сигналы игнорируются).
// getPosition продолжает работать и после Stop (C3, AC-EDGE.5) — гейта по started тут нет.
func (f *RobotPositionFacade) Stop() {
	f.lcMu.Lock()
	f.started = false
	f.lcMu.Unlock()
	if f.workerBus != nil {
		f.workerBus.UnregisterRobot(f.robotID)
	}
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

// RobotID возвращает идентификатор робота фасада (t-26 D.11: атрибуция паник; проводке Runner).
func (f *RobotPositionFacade) RobotID() string {
	return f.robotID
}

// SetFatalHandler задаёт колбэк фатальной ошибки (часть fatalHandlerSetter движка, N2/треб. 9):
// делегирует собственному onFatal/escalate. Вызывается один раз движком (M6/AC-ERR.3). Воркер робота
// передаёт в escalate(true, err) — колбэк читает f.onFatal ЛЕНИВО, поэтому порядок (SetFatalHandler
// до/после Start) не важен.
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

// LoadHeld выполняет ЛЁГКУЮ неблокирующую загрузку held+draft символа в сегмент (t-32, task-5.1,
// AC-HAPPY-RESTORE.1): БЕЗ GetOrders/стрима — старт не блокируется брокером. Сбой загрузки — эскалация
// критически per-робот (как Restore). Вызывается Runner.Start вместо тяжелого Restore.
func (f *RobotPositionFacade) LoadHeld(ctx context.Context, symbol string) error {
	start := time.Now()
	defer func() {
		f.lcMu.Lock()
		rec := f.metrics
		f.lcMu.Unlock()
		rec.PositionRestoreObserve(f.robotID, time.Since(start).Seconds())
	}()
	if err := f.seg.LoadHeld(ctx, symbol); err != nil {
		if !isIdentityRefusal(err) {
			f.escalate(true, err)
		}
		return err
	}
	return nil
}

// Restore восстанавливает позиции робота в его сегмент (треб. 10/17): оборачивает
// book.RestorePositions, измеряет длительность и эскалирует критический сбой (AC-ERR.2) per-робот.
func (f *RobotPositionFacade) Restore(ctx context.Context, symbol string) error {
	start := time.Now()
	defer func() {
		f.lcMu.Lock()
		rec := f.metrics
		f.lcMu.Unlock()
		rec.PositionRestoreObserve(f.robotID, time.Since(start).Seconds())
	}()
	if err := f.seg.RestorePositions(ctx, f.runID, f.accountID, symbol); err != nil {
		if !isIdentityRefusal(err) {
			f.escalate(true, err)
		}
		return err
	}
	return nil
}

// onStrategySignal — chain-хендлер воркера робота (T-22, треб. 9). Исполняет ВСЮ цепочку в одной
// горутине воркера: сигнал → сегмент (гейт+draft/request) → Executor inline (размещение+персист) →
// применение результата. Возврат == ack in-flight, по которому chain-gate диспатчит следующий сигнал
// символа (AC-HAPPY.9/EDGE.6); PlaceOrder блокирует только свой воркер (AC-HAPPY.4).
//
// Возвращает error ТОЛЬКО при настоящем сбое цепочки (AC-ERR.8): воркер AsyncBus эскалирует его
// критически per-робот (треб. 23) и прекращает обработку робота. Детерминированные бизнес-исходы
// (in_flight/duplicate_open/no_position, отказ брокера AC-ERR.1) — НЕ ошибки: они применяются внутри
// (draft→failed) и возвращаются как nil (робот жив).
func (f *RobotPositionFacade) onStrategySignal(ctx context.Context, sig *events.StrategySignal) (err error) {
	// Q5/K5: атрибуция по robotID. AsyncBus уже роутит по RobotID, но чужой/пустой фильтр остаётся
	// (защита от бага N1/двойной регистрации): сигнал не своего робота никто не обрабатывает.
	if sig.RobotID == "" || sig.RobotID != f.robotID {
		f.logger.Warn("strategy signal for another/unknown robot ignored",
			zap.String("got_robot", sig.RobotID), zap.String("my_robot", f.robotID),
			zap.String("symbol", sig.Symbol), zap.Int("intent", int(sig.Intent)))
		return nil
	}
	// Отказ до RPC завершает запрос без broker failure transition и fatal AsyncBus.
	// Post-RPC Critical остаётся отдельным ExecutionResult и сюда не попадает.
	defer func() {
		if !isIdentityRefusal(err) {
			return
		}
		f.clearPending(sig.Symbol)
		reason := "identity_refused"
		if errors.Is(err, types.ErrLegacyIdentityUnresolved) {
			reason = "legacy_identity_unresolved"
			f.seg.invalidateGate(sig.Symbol)
		}
		f.logger.Warn("signal identity refused", zap.String("account_id", f.accountID),
			zap.String("robot_id", f.robotID), zap.String("position_id", sig.PositionID),
			zap.String("reason", reason), zap.Error(err))
		f.recordSignalRejected(sig.Symbol, reason)
		err = nil
	}()

	// (1) Сегмент: гейты pending/duplicate_open/open_pending + валидация PositionID (N5), создание
	// draft-позиции (треб. 10/12c), возврат готового ExecutionRequest. Критический сбой персиста
	// draft (AC-ERR.2) — ошибка цепочки → эскалация.
	request, outcome, err := f.seg.HandleStrategySignal(ctx, sig)
	if err != nil {
		return err
	}
	if outcome.Rejected {
		f.recordSignalRejected(outcome.Symbol, outcome.Reason)
		return nil // детерминированный бизнес-исход — НЕ ошибка цепочки
	}
	if outcome.Published {
		f.recordSignalPublished(outcome.Symbol)
	}

	// (2) Размещение inline (воркер → Executor, треб. 4/12/A): исход — value-object, публикации нет.
	// Открытие — одним вызовом Place (ошибка цепочки / критический персист → эскалация; детерминированный
	// отказ → applyOpenResult). Закрытие (t-43, T-3) — retry-петлёй placeCloseWithRetry: до N попыток
	// (1-я Place, далее PlaceRetry), удержание pending, Warn-лог, критическая эскалация после исчерпания.
	if sig.Intent == events.IntentClose {
		return f.placeCloseWithRetry(ctx, sig, request)
	}
	return f.applyPlaceResult(ctx, sig, request)
}

// applyPlaceResult — размещение ОТКРЫВАЮЩЕЙ заявки одним вызовом Place (t-43: retry только для close).
// Ошибка цепочки (err) и критический сбой персиста (Success:false && Critical — ордер у брокера, но НЕ в
// БД = рассинхронизация, AC-ERR.6/7) — ошибка цепочки per-робот → эскалация; детерминированный отказ
// (Success:false, не Critical) — бизнес-исход, применяется в applyOpenResult (draft/opening→failed).
func (f *RobotPositionFacade) applyPlaceResult(ctx context.Context, sig *events.StrategySignal, request *events.ExecutionRequest) error {
	result, err := f.exec.Place(ctx, request)
	if err != nil {
		return err
	}
	if result == nil {
		// Дубль RequestID (AC-RACE.1): результат уже применён ранее (Executor-дедуп) — обрабатывать нечего.
		return nil
	}
	if result.QuantityFailure != nil {
		return errors.Wrapf(result.QuantityFailure, "invalid quantity in Place response for request %s; placement outcome must be resolved", result.RequestID)
	}
	if !result.Success && result.Critical {
		f.logger.Error("CRITICAL placed order not persisted",
			zap.String("request_id", result.RequestID.String()), zap.String("symbol", sig.Symbol))
		return errors.Errorf("placed order not persisted, request_id=%s", result.RequestID.String())
	}
	// Применение результата в сегменте (open→MarkOpen). Критический сбой персиста (AC-ERR.4/5) — эскалация.
	return f.seg.HandleExecutionResult(ctx, result)
}

// placeCloseWithRetry — размещение ЗАКРЫВАЮЩЕЙ заявки с retry (t-43, T-3/AC-ERR.1/2/6, AC-EDGE.4/6/8).
// Попытка N=1 (Place, с RequestID-дедупом), 2-я..— PlaceRetry (без дедупа, реально переразмещает). Попытка
// списывается как «заявка не создана» (retriable) при err != nil ИЛИ !Success && !Critical; при этом
// pending[symbol] удерживается, пишется Warn-лог, между попытками backoff (уважает ctx.Done). !Success &&
// Critical (ордер у брокера, но не в БД) — НЕ retry: критическая эскалация. После N retriable-отказов —
// критическая эскалация (robot останавливается), pending снимается фасадом не здесь: позиция остаётся open.
func (f *RobotPositionFacade) placeCloseWithRetry(ctx context.Context, sig *events.StrategySignal, request *events.ExecutionRequest) error {
	var result *events.ExecutionResult
	for attempt := 0; attempt < closePlaceMaxAttempts; attempt++ {
		var err error
		if attempt == 0 {
			result, err = f.exec.Place(ctx, request)
		} else {
			result, err = f.exec.PlaceRetry(ctx, request)
		}
		if err != nil { // инфра-сбой (retriable)
			if isIdentityRefusal(err) {
				return err
			}
			if attempt < closePlaceMaxAttempts-1 {
				f.logCloseRetry(sig, request, attempt+1, err.Error())
				if wErr := waitCloseBackoff(ctx, attempt); wErr != nil {
					return wErr
				}
				continue
			}
			f.logger.Error("CRITICAL close order placement failed after retries",
				zap.String("symbol", sig.Symbol), zap.String("position_id", request.PositionID), zap.Error(err))
			f.clearPending(sig.Symbol) // F.2/AC-ERR.1: снять гейт pending на критической эскалации
			return errors.Wrapf(err, "close order placement failed after %d attempts", closePlaceMaxAttempts)
		}
		if result == nil {
			// Дубль RequestID (AC-RACE.1): результат уже применён ранее — обрабатывать нечего.
			return nil
		}
		if result.QuantityFailure != nil {
			return errors.Wrapf(result.QuantityFailure, "invalid quantity in Place response for request %s; placement outcome must be resolved", result.RequestID)
		}
		if !result.Success && result.Critical {
			// Ордер у брокера, но не в БД — распределённая неоднозначность. НЕ retry (AC-ERR.2).
			f.logger.Error("CRITICAL close order not persisted",
				zap.String("request_id", result.RequestID.String()), zap.String("symbol", sig.Symbol))
			f.clearPending(sig.Symbol) // F.2/AC-ERR.7: снять гейт pending на критической эскалации
			return errors.Errorf("close order placed but not persisted, request_id=%s", result.RequestID.String())
		}
		if !result.Success { // детерминированный отказ брокера (retriable)
			if attempt < closePlaceMaxAttempts-1 {
				f.logCloseRetry(sig, request, attempt+1, result.Reason)
				if wErr := waitCloseBackoff(ctx, attempt); wErr != nil {
					return wErr
				}
				continue
			}
			f.logger.Error("CRITICAL close order rejected after retries",
				zap.String("symbol", sig.Symbol), zap.String("position_id", request.PositionID),
				zap.Int("max_attempts", closePlaceMaxAttempts), zap.String("reason", result.Reason))
			f.clearPending(sig.Symbol) // F.2/AC-ERR.1: снять гейт pending на критической эскалации
			return errors.Errorf("close order rejected after %d attempts: %s", closePlaceMaxAttempts, result.Reason)
		}
		// Успех: применяем результат — applyCloseResult(success) → open→closing (t-43, T-1).
		return f.seg.HandleExecutionResult(ctx, result)
	}
	return nil // недостижимо (цикл всегда возвращает внутри)
}

// isIdentityRefusal отделяет доказанный отказ операции от инфраструктурного сбоя.
func isIdentityRefusal(err error) bool {
	for _, kind := range []error{types.ErrInvalidScope, types.ErrOwnerMismatch,
		types.ErrInvalidIdentity, types.ErrIdentityAmbiguous, types.ErrIdentityConflict,
		types.ErrContentConflict, types.ErrLegacyIdentityUnresolved} {
		if errors.Is(err, kind) {
			return true
		}
	}
	return false
}

// logCloseRetry пишет Warn о retriable-попытке близ-размещения (t-43, T-3.4/AC-EDGE.8) перед backoff,
// включая поле backoff — задержку до следующей попытки (F.1/final-verification), согласованную с waitCloseBackoff.
func (f *RobotPositionFacade) logCloseRetry(sig *events.StrategySignal, request *events.ExecutionRequest, attempt int, reason string) {
	backoff := closePlaceBackoff0
	if attempt > 1 {
		backoff = closePlaceBackoff1
	}
	f.logger.Warn("close order placement retriable failure, retrying",
		zap.String("run_id", f.runID),
		zap.String("symbol", sig.Symbol),
		zap.String("position_id", request.PositionID),
		zap.Int("attempt", attempt),
		zap.Int("max_attempts", closePlaceMaxAttempts),
		zap.Duration("backoff", backoff),
		zap.String("reason", reason))
}

// clearPending снимает гейт pending[symbol] фасадом (F.2/AC-ERR.1/7): вызывается на критической эскалации
// близ-retry, чтобы символ не остался заблокирован после остановки/перезапуска робота. Удерживается весь retry
// (AC-EDGE.4), снимается только ПОСЛЕ исчерпания/эскалации.
func (f *RobotPositionFacade) clearPending(symbol string) {
	f.seg.segMu.Lock()
	delete(f.seg.pending, symbol)
	f.seg.segMu.Unlock()
}

// waitCloseBackoff ожидает задержку перед следующей попыткой близ-размещения, уважая ctx.Done.
func waitCloseBackoff(ctx context.Context, attempt int) error {
	backoff := closePlaceBackoff0
	if attempt >= 1 {
		backoff = closePlaceBackoff1
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(backoff):
		return nil
	}
}

// recordSignalRejected считает SignalRejected(robotID, symbol, reason) на общем рекордере (M2).
func (f *RobotPositionFacade) recordSignalRejected(symbol, reason string) {
	f.lcMu.Lock()
	rec := f.metrics
	f.lcMu.Unlock()
	rec.SignalRejected(f.robotID, symbol, reason)
}

// recordSignalPublished считает SignalPublished(robotID, symbol) на общем рекордере (M2).
func (f *RobotPositionFacade) recordSignalPublished(symbol string) {
	f.lcMu.Lock()
	rec := f.metrics
	f.lcMu.Unlock()
	rec.SignalPublished(f.robotID, symbol)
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
