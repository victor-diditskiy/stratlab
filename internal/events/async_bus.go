package events

import (
	"context"
	"runtime/debug"
	"sync"
	"time"

	"github.com/pkg/errors"
	"go.uber.org/zap"
)

// SignalHandler — обработчик одного сигнала стратегии в воркере робота.
//
// В T-22 это цепочка исполнения робота (Signal → PM(pending+draft) → PlaceOrder(+persist) →
// применение результата), исполняемая в ОДНОЙ горутине воркера робота. Обработчик обязан дождаться
// полного ack (применить результат / вернуть управление) до возврата: возврат и есть "ack in-flight",
// по которому chain-gate диспатчит следующий сигнал символа (треб. 9). Размещение и персист воркер
// исполняет внутри обработчика, поэтому он может блокироваться на время запроса к брокеру — блокируется
// только воркер своего робота (AC-HAPPY.4, единой серийной точки на всех роботов нет).
type SignalHandler func(ctx context.Context, sig *StrategySignal) error

// FatalHandler — колбэк критической ошибки воркера ОДНОГО робота (реализуется фасадом владельца —
// эскалация per-робот через onFatal, AC-ERR.2/3/4/5). До появления pgqueue асинхронная цепочка не имеет
// надёжности: если воркер вернул ошибку, in-flight состояние (draft/pending/заявка/порядок применения)
// теряется. Такая ошибка трактуется как КРИТИЧЕСКАЯ — колбэк останавливает робота, а не «логирует и
// продолжает» (иначе потеря состояния произошла бы молча, см. треб. 23 / AC-ERR.8).
//
// Бизнес-исходы (in_flight, duplicate_open, no_position, отклонение заявки брокером) НЕ являются
// ошибками цепочки — они обрабатываются внутри SignalHandler детерминированно (напр. AC-ERR.1
// → draft→failed) и возвращаются как nil: только настоящий сбой цепочки приводит к error.
type FatalHandler func(err error)

// AsyncBus — асинхронная in-memory шина доставки торгового пути робота (T-22, треб. 1/8/13).
//
// Каждый робот имеет СОБСТВЕННУЮ очередь и РОВНО ОДНОГО воркера-горутину (per-робот; структура и гейты
// не закладывают единственность робота — мульти-роботы с самого начала, B1). Publish(signal) роутит
// событие по sig.RobotID в очередь робота, НЕ блокируя издателя (игорутина движка): сигнал накапливается
// в FIFO-очереди (без дропов, треб. 13) и обрабатывается воркером строго по одному, в порядке применения.
//
// Chain-gate (HOLD, треб. 9): воркер обрабатывает сигнал ДО его полного ack (возврата обработчика —
// применённого результата) прежде чем взяться за следующий. При синхронной обработке в горутине воркера
// это гарантирует, что сигнал S(n) символа не диспатчится, пока in-flight по нему не заакчен
// (AC-HAPPY.9 / AC-EDGE.6); целостный гейт сохраняется ЯВНО как задел под pgqueue (in-flight lease,
// треб. 21) — при одно-символьном роботе (треб. 20) FIFO-воркер и пер-символьный HOLD совпадают.
//
// Роутинг: пустой/чужой RobotID и неизвестный/неактивный робот игнорируются всеми роботами
// (AC-EDGE.1/2, K5).
//
// Close(ctx, timeout) — стоп приёма новых сигналов всех роботов, drain очередей и ожидание воркеров
// (AC-HAPPY.12 / AC-ERR.6). UnregisterRobot — остановка воркера ОДНОГО робота: текущий in-flight
// доигрывается, удержанные/очередные сигналы отбрасываются (AC-EDGE.12), робот удаляется из роутера.
//
// Ошибки цепочки эскалируются КРИТИЧЕСКИ (треб. 23 / AC-ERR.8): воркер при ошибке обработчика зовёт
// per-робот FatalHandler (эскалация владельца) и прекращает обработку сигналов робота — продолжение
// с потерянным состоянием недопустимо до появления pgqueue (надёжность in-flight).
//
// Контракт Publish/Topic сохраняется (переиспользуемые интерфейсы bus); Subscribe от фасадов отсутствует
// намеренно — единый получатель сигнала робота это его воркер (ВАРИАНТ A, исполнение в одной горутине).
type AsyncBus struct {
	logger *zap.Logger

	baseCtx context.Context
	cancel  context.CancelFunc

	mu      sync.Mutex
	robots  map[string]*robotQueue
	closed  bool
	metrics asyncMetrics
	panics  panicCounter // t-26 (D.11): паник-счётчик per-робот (safeSignal), nil → no-op
}

// robotQueue — очередь + один воркер одного робота.
type robotQueue struct {
	robotID   string
	robotName string // человеко-читаемое имя робота (атрибуция логов)
	handler   SignalHandler
	onFatal   FatalHandler // эскалация критической ошибки цепочки владельцу (треб. 23 / AC-ERR.8)
	ctx       context.Context
	logger    *zap.Logger
	metrics asyncMetrics // async_robot_* (phase-3); наследуется из шины при RegisterRobot
	panics  panicCounter // t-26 (D.11); наследуется из шины при RegisterRobot, nil → no-op

	mu         sync.Mutex
	queue      []*StrategySignal // FIFO (растёт, без дропов: треб. 13)
	closing    bool              // Stop/Close инициированы
	drainAll   bool              // Close: дренировать всю очередь перед выходом (иначе — только текущий)
	stop, done chan struct{}
	ready      chan struct{}
}

// asyncMetrics — счётчики/gauges async-слоя с robotID-лейблом (треб. 30/AC-HAPPY.13, phase-3).
// Реализуется monitoring.TradingRecorder (async_robot_*), внедряется через SetAsyncMetrics; по
// умолчанию no-op. Drop-счётчиков нет (дропы отменены, треб. 13/15): глубина очереди — gauge, не counter.
type asyncMetrics interface {
	RobotQueueDepth(robotID string, n int)              // размер FIFO-очереди робота (ожидающие)
	RobotInFlight(robotID string, n int)                // 1 — воркер исполняет in-flight сигнал, 0 — нет
	RobotHold(robotID string, n int)                    // 1 — цепочка удерживает сигнал на gate (HOLD), 0 — нет
	RobotApplied(robotID string)                        // counter применённых сигналов (ack)
	RobotWorkerObserve(robotID string, seconds float64) // латентность обработки сигнала воркером
}

// panicCounter — паник-счётчик per-робот границы async-слоя (t-26, D.11). Реализуется
// *monitoring.PanicMetrics; внедряется через SetPanicCounter. nil-tolerant (nil → no-op).
type panicCounter interface {
	IncRobot(robotID string)
}

// nopAsyncMetrics — пустая реализация asyncMetrics по умолчанию.
type nopAsyncMetrics struct{}

func (nopAsyncMetrics) RobotQueueDepth(string, int)        {}
func (nopAsyncMetrics) RobotInFlight(string, int)          {}
func (nopAsyncMetrics) RobotHold(string, int)              {}
func (nopAsyncMetrics) RobotApplied(string)                {}
func (nopAsyncMetrics) RobotWorkerObserve(string, float64) {}

// NewAsyncBus создаёт асинхронную шину доставки. logger необязателен; ctx — контекст жизни шины
// (корень воркеров): его отмена на Close-таймауте даёт in-flight обработчикам увидеть ctx.Done() и
// прерваться вместо утечки горутины. При nil — context.Background().
func NewAsyncBus(ctx context.Context, logger *zap.Logger) *AsyncBus {
	if logger == nil {
		logger = zap.NewNop()
	}
	if ctx == nil {
		ctx = context.Background()
	}
	baseCtx, cancel := context.WithCancel(ctx)
	return &AsyncBus{
		logger:  logger,
		baseCtx: baseCtx,
		cancel:  cancel,
		robots:  make(map[string]*robotQueue),
		metrics: nopAsyncMetrics{},
	}
}

// SetAsyncMetrics заменяет счётчик async-слоя (по умолчанию no-op; phase-3, треб. 30/AC-HAPPY.13).
// Внедряется в main из monitory.TradingRecorder. Должен вызываться до RegisterRobot (робот наследует
// текущий счётчик на создании воркера).
func (b *AsyncBus) SetAsyncMetrics(r asyncMetrics) {
	if r == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.metrics = r
}

// SetPanicCounter внедряет паник-счётчик per-робот (t-26, D.11; по умолчанию no-op). Должен вызываться
// до RegisterRobot — воркер наследует текущий счётчик при создании. nil → no-op.
func (b *AsyncBus) SetPanicCounter(pc panicCounter) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if pc == nil {
		b.panics = nil
		return
	}
	b.panics = pc
}

// RegisterRobot создаёт очередь и воркера робота и регистрирует robotID в роутере (ВАРИАНТ A,
// владелец воркера — робот; соответствует фасаду Start). Повторная регистрация того же robotID до
// UnregisterRobot — ошибка (не создаёт второй воркер / двойную доставку, AC-HAPPY.11).
//
// onFatal — колбэк критической ошибки цепочки (эскалация владельца). Опциональен в сигнатуре (unit-тесты
// ядра могут не задавать), НО по контракту фасад-владелец ОБЯЗАН его передать (треб. 23 / AC-ERR.8):
// при ошибке обработчика воркер зовёт его и останавливает обработку сигналов робота.
func (b *AsyncBus) RegisterRobot(robotID, robotName string, h SignalHandler, onFatal ...FatalHandler) error {
	if robotID == "" {
		return errors.New("robotID is required")
	}
	if h == nil {
		return errors.New("signal handler is required")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return errors.New("async bus is closed")
	}
	if _, exists := b.robots[robotID]; exists {
		return errors.Errorf("robot %s already registered", robotID)
	}
	rq := &robotQueue{
		robotID:   robotID,
		robotName: robotName,
		handler:   h,
		onFatal: firstFatalHandler(onFatal),
		ctx:     b.baseCtx,
		logger:  b.logger,
		metrics: b.metrics,
		panics:  b.panics,
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		ready:   make(chan struct{}, 1),
	}
	b.robots[robotID] = rq
	go rq.run()
	return nil
}

// firstFatalHandler возвращает первый переданный FatalHandler либо nil.
func firstFatalHandler(hs []FatalHandler) FatalHandler {
	if len(hs) > 0 {
		return hs[0]
	}
	return nil
}

// safeSignal оборачивает SignalHandler, превращая панику в error (Задача 5, п.2 — per-robot crash
// barrier). Паника в chain (стратегия→PM→book→executor) обошла бы каналы ошибок (onFatal/errChan) и уронила
// процесс. Обёртка приводит её к обычному err: воркер попадает в штатную ветку «ошибка цепочки = CRITICAL»
// (onFatal → facade.escalate(true) → движок → errChan → ReasonCrash), воркер останавливается, очередь не
// продолжается (состояние цепи после паники может быть битым).
func safeSignal(h SignalHandler, onPanic func()) SignalHandler {
	return func(ctx context.Context, sig *StrategySignal) (err error) {
		defer func() {
			if rec := recover(); rec != nil {
				// t-26 (D.11): per-робот паник-колбэк (счётчик + лог со стеком — в run(), где есть logger).
				if onPanic != nil {
					onPanic()
				}
				err = errors.Errorf("signal handler panic (robot %s): %v", sig.RobotID, rec)
			}
		}()
		return h(ctx, sig)
	}
}

// UnregisterRobot останавливает воркера робота и удаляет робота из роутера (соответствует фасаду Stop):
// текущий in-flight доигрывается, удержанные/очередные сигналы отбрасываются (AC-EDGE.12). Повторные
// сигналы для робота после этого игнорируются (неизвестный/неактивный, AC-EDGE.2). Синхронна — ждёт
// завершения воркера (гарантия отсутствия двойной доставки после повторного RegisterRobot).
func (b *AsyncBus) UnregisterRobot(robotID string) {
	b.mu.Lock()
	rq, ok := b.robots[robotID]
	if ok {
		delete(b.robots, robotID)
	}
	b.mu.Unlock()
	if !ok {
		return
	}
	rq.stopWorker(false) // Stop без drain: доиграть текущий, очередь отбросить
	<-rq.done
}

// Publish роутит сигнал стратегии в очередь его робота по sig.RobotID, не блокируя издателя
// (AC-HAPPY.1). Пустой/чужой RobotID и неизвестный/неактивный робот игнорируются (AC-EDGE.1/2).
// События иных типов (не StrategySignal) — no-op: роутируются и обрабатываются только сигналы стратегии
// (треб. 1). После Close — ошибка (приём новых сигналов остановлен, AC-HAPPY.12).
func (b *AsyncBus) Publish(ctx context.Context, ev Event) error {
	sig, ok := ev.(*StrategySignal)
	if !ok {
		return nil
	}
	stampIfZero(ev)

	b.mu.Lock()
	rq := b.robots[sig.RobotID]
	closed := b.closed
	b.mu.Unlock()
	if closed {
		return errors.New("async bus is closed")
	}
	if rq == nil {
		// пустой (s.RobotID == "") или неизвестный робот — никто не реагирует (AC-EDGE.1/2, K5)
		b.logger.Debug("strategy signal ignored: unknown/empty robot",
			zap.String("robot_id", sig.RobotID), zap.String("symbol", sig.Symbol))
		return nil
	}
	rq.enqueue(sig)
	return nil
}

// enqueue кладёт сигнал в FIFO-очередь робота БЕЗ ожидания и без потерь (треб. 13): издатель не
// блокируется; сигналы накапливаются и обрабатываются в порядке применения. notify-канал (buffered 1)
// будит воркера; накопление — в срезе очереди, поэтому лишние notify не теряют сигналы.
func (r *robotQueue) enqueue(sig *StrategySignal) {
	r.mu.Lock()
	r.queue = append(r.queue, sig)
	depth := len(r.queue)
	r.mu.Unlock()
	// AC-HAPPY.13: размер очереди робота как gauge (ожидающие обработки сигналы).
	r.metrics.RobotQueueDepth(r.robotID, depth)
	select {
	case r.ready <- struct{}{}:
	default:
	}
}

// run — цикл воркера робота. Обрабатывает сигналы строго по одному, дожидаясь ack обработчика (HOLD),
// затем берётся за следующий. При остановке: завершает текущий in-flight; если Close (drainAll) —
// дорабатывает всю очередь, если Stop — отбрасывает остаток (AC-EDGE.12).
func (r *robotQueue) run() {
	defer close(r.done)
	// M2 (AC-HAPPY.13): при завершении воркера (Stop/Close/крит. ошибка) очередь робота опустошена —
	// gauge глубины сбрасывается в 0, чтобы не показывать устаревшее накопление.
	defer r.metrics.RobotQueueDepth(r.robotID, 0)
	for {
		sig, ok := r.popNext()
		if !ok {
			if r.isStopping() {
				return
			}
			r.waitWork()
			continue
		}
		// Метрики in-flight/HOLD (AC-HAPPY.13): 1 пока обработчик не вернул ack (chain-gate удерживает
		// следующий сигнал), затем снимаем in-flight/hold и фиксируем применённый сигнал + латентность.
		r.metrics.RobotInFlight(r.robotID, 1)
		r.metrics.RobotHold(r.robotID, 1)
		start := time.Now()
		// t-26 (D.11/D.13): паника chain → per-робот счётчик + лог со стеком; повторно в error (Задача 5).
		err := safeSignal(r.handler, func() {
			if r.panics != nil {
				r.panics.IncRobot(r.robotID)
			}
			r.logger.Error("PANIC in signal chain",
				zap.Bool("panic", true),
				zap.String("robot_id", r.robotID), zap.String("robot_name", r.robotName),
				zap.ByteString("stack", debug.Stack()))
		})(r.ctx, sig)
		r.metrics.RobotWorkerObserve(r.robotID, time.Since(start).Seconds())
		r.metrics.RobotHold(r.robotID, 0)
		r.metrics.RobotApplied(r.robotID)
		r.metrics.RobotInFlight(r.robotID, 0)
		if err != nil {
			// Ошибка цепочки в асинхронном воркере = потеря in-flight состояния (draft/pending/заявка/
			// порядок применения). До появления pgqueue (надёжность) это КРИТИЧЕСКОЕ событие (треб. 23,
			// AC-ERR.8): эскалируем владельцу (эскалация робота) и прекращаем обработку сигналов робота —
			// продолжение торговли с потерянным состоянием (рассинхронизированная книга) недопустимо.
			r.logger.Error("robot worker signal handler failed: critical, stopping robot",
				zap.String("robot_id", r.robotID), zap.String("robot_name", r.robotName),
				zap.String("symbol", sig.Symbol),
				zap.Error(err))
			if r.onFatal != nil {
				r.onFatal(err)
			}
			r.stopWorker(false) // критическая ошибка: доигрываем нечего — прекращаем приём
			return
		}
	}
}

// popNext извлекает следующий сигнал из очереди. Для Stop (без drain) новых сигналов не берёт —
// завершается после текущего in-flight, отбрасывая очередь. M2 (AC-HAPPY.13): после извлечения
// отчитывается актуальная глубина — gauge отражает текущую очередь, а не только накопление.
func (r *robotQueue) popNext() (*StrategySignal, bool) {
	r.mu.Lock()
	if r.closing && !r.drainAll {
		r.mu.Unlock()
		return nil, false
	}
	if len(r.queue) == 0 {
		r.mu.Unlock()
		return nil, false
	}
	sig := r.queue[0]
	r.queue = r.queue[1:]
	depth := len(r.queue)
	r.mu.Unlock()
	r.metrics.RobotQueueDepth(r.robotID, depth)
	return sig, true
}

// waitWork ждёт новую работу либо сигнал остановки.
func (r *robotQueue) waitWork() {
	select {
	case <-r.ready:
	case <-r.stop:
	}
}

// isStopping сообщает, инициирована ли остановка воркера.
func (r *robotQueue) isStopping() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closing
}

// stopWorker инициирует остановку воркера. drainAll=true — Close: дренировать всю очередь до выхода
// (AC-HAPPY.12); false — Stop одного робота: доиграть текущий, остаток отбросить (AC-EDGE.12).
func (r *robotQueue) stopWorker(drainAll bool) {
	r.mu.Lock()
	if !r.closing {
		r.closing = true
		r.drainAll = drainAll
		close(r.stop)
	}
	r.mu.Unlock()
}

// Close останавливает приём новых сигналов и дренирует всех роботов (AC-HAPPY.12): закрывает роутер,
// инициирует остановку всех воркеров с полным drain, ждёт их завершения в пределах timeout. При
// превышении timeout возвращает ошибку — незавершённые in-flight остаются в предсказуемом
// (восстановимом) состоянии для Restore при следующем старте (AC-ERR.6).
func (b *AsyncBus) Close(ctx context.Context, timeout time.Duration) error {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	robots := make([]*robotQueue, 0, len(b.robots))
	for _, rq := range b.robots {
		robots = append(robots, rq)
	}
	b.robots = map[string]*robotQueue{}
	b.mu.Unlock()

	for _, rq := range robots {
		rq.stopWorker(true) // Close: полный drain очереди робота
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for _, rq := range robots {
			<-rq.done
		}
	}()

	dctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	select {
	case <-done:
		// Все воркеры доиграли in-flight и очередь (AC-HAPPY.12): освобождаем корневой контекст.
		b.cancel()
		return nil
	case <-dctx.Done():
		// Таймаут: воркер застрял на не-Termинируемом этапе (напр. блокирующий вызов брокера).
		// Отменяем корневой контекст шины — in-flight обработчики увидят ctx.Done() и смогут
		// прерваться, а не утечь горутиной (AC-ERR.6). Close возвращает контроль по timeout,
		// незавершённые in-flight остаются в предсказуемом (восстановимом) состоянии для Restore.
		b.cancel()
		return errors.Wrap(dctx.Err(), "async bus drain timeout")
	}
}
