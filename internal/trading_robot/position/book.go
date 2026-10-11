// book.go — PositionBook: единое робот-агностичное ядро-владелец фактов позиций (T-23, треб. 1–5).
//
// Владеет ДАННЫМИ (фактами) позиций всех роботов процесса в отдельных сегментах bookSegment
// (ключ — robotID): канон byPos[positionID] + индекс bySymbol[], in-flight pending, восстановленные
// pendingPos, гейт doors. Не знает, сколько роботов и кто кого останавливает — жизненный цикл
// робота (started/run/onFatal/escalate/metrics/подписки) живёт в per-робот фасаде RobotPositionFacade.
//
// Интерфейс сегмента НЕ параметризуется robotID (треб. 5/Q5): фасад держит свой сегмент и зовёт
// его напрямую (HandleStrategySignal/HandleExecutionResult/GetPosition/RestorePositions); ядро знает
// robotID как контекст сегмента.
//
// Лок-дисциплина (V-20/треб. 3, 15): segMu сегмента — короткая критическая секция ТОЛЬКО памяти
// (byPos/bySymbol/pending/pendingPos/doors). SQL (CreatePosition/MarkOpen/ClosePosition/...) и
// Publish (execution.request) — ВНЕ лока (иначе синхронная цепочка Signal→Executor→Result в горутине
// движка даст самодедлок). Эскалацию фатальных ошибок выполняет фасад (K1/треб. 12) — ядро лишь
// возвращает error, не вызывая onFatal/метрики.
package position

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// SignalOutcome — итог обработки StrategySignal сегментом для ФАСАДА (activity): что ядро уже
// сделало и что фасад должен учесть (метрики/эскалацию ядро само не выполняет).
//   - Rejected=true, Reason != "" — сигнал отклонён гейтом/валидацией: фасад считает
//     SignalRejected(robotID, symbol, reason).
//   - Published=true — ExecutionRequest опубликован: фасад считает SignalPublished(symbol).
//   - err != nil — критическая ошибка персиста/публикации: фасад эскалирует робота (K1, AC-ERR.1/5).
type SignalOutcome struct {
	Symbol    string
	Rejected  bool
	Reason    string
	Published bool
}

// PositionBook — единый робот-агностичный слой владения позициями (треб. 1). Держит реестр
// сегментов по robotID; сами сегменты владеют фактами книги. Robot-agnostic: не знает про
// жизненный цикл/эскалацию роботов.
// lastDayGate — знание «сегодня == последний день обращения фьючерса» для предохранителя open
// (запрет открытия позиции в день экспирации как safety net, t-46). Реализуется в DI из
// securities-стора. nil / ошибка / не найден — fail-open (НЕ блокируем торговлю из-за предохранителя).
type lastDayGate interface {
	IsLastDayOfAppeal(symbol string, now time.Time) (bool, error)
}

type positionSizeMetrics interface {
	SetPositionSize(robotID, symbol string, value float64)
	ClearRobot(robotID string)
}

type nopPositionSizeMetrics struct{}

func (nopPositionSizeMetrics) SetPositionSize(string, string, float64) {}
func (nopPositionSizeMetrics) ClearRobot(string)                       {}

type PositionBook struct {
	accountID     string
	mu            sync.Mutex // защищает segments (короткая секция)
	segments      map[string]*bookSegment
	positionLocks map[string]*positionLockEntry

	positions   positionStore
	localOrders localOrders
	orders      ordersReader
	// trades — трейд-лента (finam_trades, t-34 task-4.1): атрибуции/сохранения трейдов и пересчёта
	// агрегатов (единый автор метрик, треб. 8/20). nil до SetTradeStore (DI-сборка в фазе 6).
	trades tradesStore
	// tradesBroker — восстановление исполнений счёта (t-34, task-5.1/AC-HAPPY.9). nil до
	// SetTradesReader (провязка в фазе 6): ReconcileFromTrades без источника — no-op (нефатально).
	tradesBroker tradesReader
	// rawIntake — durable raw intake фактов catch-up/replay прохода (t-53, phase-2 task-2.1/2.2):
	// сохранение факта в raw ledger ДО атрибуции (REQ-001/003, CON-002) с provenance pass'а
	// (REQ-017/019). nil до SetRawIntake (DI — task-4.2): прежняя семантика T-34 без intake.
	rawIntake rawIntakeGateway
	// lateResolver — late resolver unresolved raw-фактов (t-53, phase-3 task-3.2): best-effort
	// проход по unresolved-фактам после catch-up, включая неполный проход (позднее evidence: новая позиция/identity
	// появились после intake). nil до SetLateAttributionResolver (DI — task-4.2): не запускается.
	lateResolver lateAttributionResolver
	// tradeRecovery — наблюдаемость восстановления исполнений (AC-HAPPY.10). no-op по умолчанию.
	tradeRecovery tradeRecoveryMetrics
	// tradeRecoveryOnce — гарантия, что ReconcileFromTrades приходит ОДИН раз на старте/восстановлении.
	tradeRecoveryOnce sync.Once
	// tradeLens — наблюдаемость трейд-ленты (t-34, task-6.4/треб. 21). no-op по умолчанию (DI в фазе 6).
	tradeLens tradeLensMetrics
	// onCriticalTrade — эскалация критического сбоя трейд-ленты (AC-ERR.1/6): фатальный персист трейда
	// или рассинхрон объёмов после сходимости. nil → no-op (юнит/без эскалации). DI провязывает на
	// readiness-деградацию (TradeLensOK=false) + CRITICAL-лог (Доработка 4: деградация readiness, не liveness).
	onCriticalTrade func(error)
	// onFatalPersist — (t-34/8.1, AC-ERR.1): реальная остановка процесса при фатальном сбое персиста
	// трейда (после bounded-ретрая, 8.3). DI провязывает на корневой cancel (StopCancel). nil → только
	// onCriticalTrade/деградация (юнит).
	onFatalPersist func(error)
	// onTradeLensHealthy — (t-34/8.2): ре-арм readiness-флага TradeLensOK при сходимости трейд-ленты.
	// nil → no-op. DI провязывает SetTradeLensOK(true).
	onTradeLensHealthy func()
	// tradeRecoveryAttempts/Base/Cap — bounded-окно восстановления исполнений (8.6, AC-HAPPY.10):
	// N-попыток GetTrades с экспоненциальным backoff base×2^n, потолок Cap. Значения из конфига recovery
	// (SetTradeRecoveryBudget); 0 → дефолты пакета (trade_recovery.go).
	tradeRecoveryAttempts int
	tradeRecoveryBase     time.Duration
	tradeRecoveryCap      time.Duration
	// tradePersistWait подменяется только package tests до начала обработки.
	tradePersistWait func(context.Context, time.Duration) error
	risk             risk_management.RiskManager // риск-слой: размер открытия (Раздел 1)
	// lastDay — предохранитель «не открывать в последний день обращения» (t-46); nil → отключён.
	lastDay         lastDayGate
	logger          *zap.Logger
	positionMetrics positionSizeMetrics
}

// NewPositionBook создаёт позиционную книгу с общими (процессными) зависимостями. Один на процесс.
// localOrders — *store.OrderStore (локальные заявки позиции, корнер-кейс 26a-viii); orders —
// адаптер над OrderPlacer.GetOrders (V-17); risk — риск-слой определения размера открытия (Раздел 1);
// lastDay — предохранитель last_day_no_open (nil → отключён, fail-open); logger необязателен.
// Шины нет: ядро книги не публикует (T-22) — размещением и применением результата
// занимается воркер робота (фасад).
func NewPositionBook(accountID string, positions positionStore, localOrders localOrders, orders ordersReader, risk risk_management.RiskManager, lastDay lastDayGate, logger *zap.Logger) *PositionBook {
	return &PositionBook{
		accountID:       accountID,
		positions:       positions,
		localOrders:     localOrders,
		orders:          orders,
		risk:            risk,
		lastDay:         lastDay,
		logger:          logger,
		positionMetrics: nopPositionSizeMetrics{},
		segments:        map[string]*bookSegment{},
	}
}

// SetPositionMetrics подключает process-wide метрику held-размера. nil возвращает no-op.
func (b *PositionBook) SetPositionMetrics(metrics positionSizeMetrics) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if metrics == nil {
		metrics = nopPositionSizeMetrics{}
	}
	b.positionMetrics = metrics
}

func (b *PositionBook) positionMetricsOrNil() positionSizeMetrics {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.positionMetrics == nil {
		return nopPositionSizeMetrics{}
	}
	return b.positionMetrics
}

// SetTradeStore подключает трейд-ленту (t-34 task-4.1): вызывается при DI-сборке процесса (фаза 6),
// после конструктора. Ранние ApplyTrade до провязки — ошибка (фатальный персист трейда не теряем тихо).
func (b *PositionBook) SetTradeStore(trades tradesStore) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.trades = trades
}

// tradeStore возвращает подключённую трейд-ленту; nil → фатальная ошибка (AC-ERR.1: факт исполнения
// не должен молча теряться при отсутствии персистентности).
func (b *PositionBook) tradeStore() (tradesStore, error) {
	if b.trades == nil {
		return nil, errors.New("trade store not wired (SetTradeStore not called)")
	}
	return b.trades, nil
}

// SetTradesReader подключает восстановление исполнений счёта (t-34, task-5.1): вызывается при
// DI-сборке процесса (фаза 6). Без источника ReconcileFromTrades — no-op (нефатально, AC-ERR.2).
func (b *PositionBook) SetTradesReader(reader tradesReader) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tradesBroker = reader
}

// SetRawIntake подключает durable raw intake (t-53, phase-2 task-2.1/2.2): вызывается при DI-сборке
// процесса (task-4.2). nil — no-op: catch-up/replay живут по прежней семантике T-34 (intake не
// провязан; CON-003/CON-006 — robot effects и T-50 predicate не затронуты).
func (b *PositionBook) SetRawIntake(gateway rawIntakeGateway) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.rawIntake = gateway
}

// rawIntakeOrNil возвращает подключённый шлюз raw intake; nil — intake не провязан.
func (b *PositionBook) rawIntakeOrNil() rawIntakeGateway {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.rawIntake
}

// SetLateAttributionResolver подключает late resolver unresolved raw-фактов (t-53, phase-3 task-3.2):
// вызывается при DI-сборке процесса (task-4.2). nil — no-op: catch-up не запускает resolver.
func (b *PositionBook) SetLateAttributionResolver(resolver lateAttributionResolver) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lateResolver = resolver
}

// lateResolverOrNil возвращает подключённый late resolver; nil — resolver не провязан.
func (b *PositionBook) lateResolverOrNil() lateAttributionResolver {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lateResolver
}

// SetTradeRecoveryMetrics подключает наблюдаемость восстановления исполнений (t-34, task-5.1).
func (b *PositionBook) SetTradeRecoveryMetrics(m tradeRecoveryMetrics) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if m == nil {
		m = nopTradeRecovery{}
	}
	b.tradeRecovery = m
}

// SetTradeLensMetrics подключает наблюдаемость трейд-ленты (t-34, task-6.4/треб. 21): вызывается при
// DI-сборке процесса (фаза 6). По умолчанию — no-op (метрики не собираются).
func (b *PositionBook) SetTradeLensMetrics(m tradeLensMetrics) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if m == nil {
		m = nopTradeLens{}
	}
	b.tradeLens = m
}

// tradeLensOrNil возвращает подключённую наблюдаемость трейд-ленты; no-op, если не провязана.
func (b *PositionBook) tradeLensOrNil() tradeLensMetrics {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.tradeLens == nil {
		return nopTradeLens{}
	}
	return b.tradeLens
}

// SetOnCriticalTrade подключает эскалацию критического сбоя трейд-ленты (AC-ERR.1/6): вызывается при
// DI-сборке процесса; nil — no-op. Колбэк не должен блокировать: вызывается из горячего применяющего пути.
func (b *PositionBook) SetOnCriticalTrade(fn func(error)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.onCriticalTrade = fn
}

// escalateCritical уведомляет DI об эскалации критического сбоя трейд-ленты. No-op, если не провязан.
func (b *PositionBook) escalateCritical(err error) {
	b.mu.Lock()
	fn := b.onCriticalTrade
	b.mu.Unlock()
	if fn != nil {
		fn(err)
	}
}

// SetOnFatalPersist подключает реальную остановку процесса при фатальном сбое персиста трейда
// (t-34/8.1, AC-ERR.1): вызывается при DI-сборке. nil — no-op. Колбэк не должен блокировать.
func (b *PositionBook) SetOnFatalPersist(fn func(error)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.onFatalPersist = fn
}

// escalateFatalPersist уведомляет DI о фатальном сбое персиста трейда (после bounded-ретрая, 8.3):
// реальный стоп процесса (StopCancel → root cancel → graceful shutdown), не только readiness.
func (b *PositionBook) escalateFatalPersist(err error) {
	b.mu.Lock()
	fn := b.onFatalPersist
	b.mu.Unlock()
	if fn != nil {
		fn(err)
	}
}

// SetOnTradeLensHealthy подключает ре-арм readiness-флага TradeLensOK (t-34/8.2): вызывается при
// DI-сборке. nil — no-op (юнит/без readiness).
func (b *PositionBook) SetOnTradeLensHealthy(fn func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.onTradeLensHealthy = fn
}

// tradeLensHealthyOrNil уведомляет DI о сходимости трейд-ленты. No-op, если не провязан.
func (b *PositionBook) tradeLensHealthyOrNil() {
	b.mu.Lock()
	fn := b.onTradeLensHealthy
	b.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// SetTradeRecoveryBudget задаёт bounded-окно восстановления исполнений (t-34/8.6, AC-HAPPY.10):
// попытки/backoff base/cap из конфига recovery (SetTradeRecoveryBudget в DI фазе 6). 0 → дефолты пакета.
func (b *PositionBook) SetTradeRecoveryBudget(attempts int, base, cap time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tradeRecoveryAttempts = attempts
	b.tradeRecoveryBase = base
	b.tradeRecoveryCap = cap
}

// tradeRecoveryBudgetOrDef возвращает bounded-окно восстановления: провязанные значения или дефолты пакета.
func (b *PositionBook) tradeRecoveryBudgetOrDef() (int, time.Duration, time.Duration) {
	b.mu.Lock()
	attempts, base, cap := b.tradeRecoveryAttempts, b.tradeRecoveryBase, b.tradeRecoveryCap
	b.mu.Unlock()
	if attempts <= 0 {
		attempts = tradeRecoveryMaxAttempts
	}
	if base <= 0 {
		base = tradeRecoveryBackoffBase
	}
	if cap <= 0 {
		cap = tradeRecoveryBackoffCap
	}
	return attempts, base, cap
}

// tradesBroker returns восстановительный источник; nil → (nil, false) (не провязан, no-op).
func (b *PositionBook) tradesBrokerOrNil() (tradesReader, tradeRecoveryMetrics) {
	b.mu.Lock()
	defer b.mu.Unlock()
	m := b.tradeRecovery
	if m == nil {
		m = nopTradeRecovery{}
	}
	return b.tradesBroker, m
}

// Segment возвращает (и создаёт при первом обращении) сегмент робота robotID. Сегмент привязан к
// robotID и ПЕРЕЖИВАЕТ рестарт робота (треб. 17): факаты книги остаются, повторный Restore
// восстанавливает позиции в тот же сегмент. У фасада — свой сегмент (Q5).
func (b *PositionBook) Segment(robotID string) *bookSegment {
	b.mu.Lock()
	defer b.mu.Unlock()
	if seg, ok := b.segments[robotID]; ok {
		return seg
	}
	seg := newBookSegment(b, robotID)
	b.segments[robotID] = seg
	return seg
}

// bookSegment — сегмент книги одного робота (треб. 2). Владеет фактами:
//   - byPos    positionID -> позиция (канон открытых/актуальных позиций робота);
//   - bySymbol symbol -> []*FinamPosition (индекс выборок; несколько — позиции РАЗНЫХ роботов
//     не попадают сюда, т.к. сегмент per-робот; инвариант v1: ≤1 открытая на (robotID,symbol));
//   - pending  symbol -> pendingEntry (in-flight корреляция по requestID);
//   - pendingPos symbol -> восстановленная pending-позиция (26g) — блокирует новое открытие;
//   - doors    (robotID,symbol) — счётчик (задел на мульти-позицию, треб. 2; сейчас инвариант v1).
//
// segMu — короткая критическая секция только памяти (V-20/треб. 15): сегмент виден из горутин
// движка/фасада/main/Restore; межроботная конкуренция — между разными сегментами (разные segMu).
type bookSegment struct {
	book      *PositionBook
	robotID   string
	robotName string // человеко-читаемое имя робота (атрибуция логов)
	exchange  string // per-робот (B5: сейчас константа процесса; по умолчанию "finam")
	runID     string // per-запуск: обновляет фасад при рестарте (треб. 17)

	segMu      sync.Mutex
	byPos      map[string]*store.FinamPosition
	bySymbol   map[string][]*store.FinamPosition
	pending    map[string]pendingEntry
	pendingPos map[string]*store.FinamPosition
	doors      map[string]int // задел на счётчик (invariant v1 сейчас гарантирует ≤1)
	// reconciled per-(robotID,symbol) — гейт сведённости (t-32, Раздел 3, task-5.2):
	// true = символ сведён (получено событие стрима по метке робота ИЛИ успешная GetOrders-сверка).
	// НЕ персистится; сбрасывается при рестарте ПРОЦЕССА (новый сегмент — empty → гейт перевооружается,
	// AC-EDGE-RESTORE.2); переживает рестарт робота в переживающем сегменте (гейт остаётся открытым,
	// AC-EDGE-RESTORE.3). Собственный гейт у каждого робота: роботы по одному символу не «делят» его.
	reconciled map[string]bool
	gateTokens map[string]*gateCheckToken

	// confirmLast per-positionID — последнее подтверждённое состояние held-позиции (status|filled),
	// подавление повторного info-подтверждения фоновой сверки (t-42, баг №4, task-3.1): info-лог held
	// выдаётся только при ИЗМЕНЕНИИ статуса ИЛИ filled_quantity с прошлого тика (AC-EDGE.4), повторное
	// подтверждение того же состояния — тихо/без info (AC-EDGE.5). НЕ персистится.
	confirmLast map[string]restoreConfirmState
	// activeOpenWarnLast хранит последнее неоднозначное recovery-состояние для дедупликации WARN.
	// Живёт столько же, сколько сегмент: рестарт робота его не сбрасывает, рестарт процесса — да.
	activeOpenWarnLast map[string]activeOpenWarnState

	// restoreEmptyLogged — флаг одноразового Info «нет позиций на старте» для ТЯЖЁЛОЙ фоновой сверки
	// (t-44): снимает шум периодической конвергенции (каждые ~30-60с), пишем только при ПЕРВОМ пустом
	// снимке символа за жизнь сегмента. Guard — segMu. НЕ персистится.
	restoreEmptyLogged bool
}

type activeOpenWarnState struct {
	Symbol            string
	PositionStatus    string
	PositionOpenID    string
	BrokerOrderID     string
	BrokerOrderStatus string
	BrokerFilledQty   string
	CloseResolution   string
	CloseOrderID      string
	CloseOrderStatus  string
}

// restoreConfirmState — последнее подтверждённое состояние позиции при фоновой сверке (t-42, task-3.1).
type restoreConfirmState struct {
	Status string
	Filled decimal.Decimal
}

type positionLockEntry struct {
	mu   sync.Mutex
	refs int
}

// lockPosition installs its waiter reference before blocking and removes the keyed entry only when
// its holder and every waiter have released their references. The registry belongs to PositionBook,
// so apply paths share one lock domain even before a robot segment exists.
func (b *PositionBook) lockPosition(positionID string) func() {
	b.mu.Lock()
	if b.positionLocks == nil {
		b.positionLocks = map[string]*positionLockEntry{}
	}
	entry, ok := b.positionLocks[positionID]
	if !ok {
		entry = &positionLockEntry{}
		b.positionLocks[positionID] = entry
	}
	entry.refs++
	b.mu.Unlock()
	entry.mu.Lock()
	return func() {
		entry.mu.Unlock()
		b.mu.Lock()
		entry.refs--
		if entry.refs == 0 && b.positionLocks[positionID] == entry {
			delete(b.positionLocks, positionID)
		}
		b.mu.Unlock()
	}
}

func newBookSegment(book *PositionBook, robotID string) *bookSegment {
	return &bookSegment{
		book:               book,
		robotID:            robotID,
		exchange:           "finam",
		byPos:              map[string]*store.FinamPosition{},
		bySymbol:           map[string][]*store.FinamPosition{},
		pending:            map[string]pendingEntry{},
		pendingPos:         map[string]*store.FinamPosition{},
		doors:              map[string]int{},
		reconciled:         map[string]bool{},
		confirmLast:        map[string]restoreConfirmState{},
		activeOpenWarnLast: map[string]activeOpenWarnState{},
	}
}

// SetRobotName фиксирует человеко-читаемое имя робота в сегменте (атрибуция логов книги на равне
// с robot_id). Статично per-робот, задаётся фасадом при создании сегмента.
func (s *bookSegment) SetRobotName(name string) {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	s.robotName = name
}

// SetRunID фиксирует идентификатор текущего запуска в сегменте (треб. 7/17): per-запуск, при
// рестарте фасад обновляет перед новым Restore/Run. Драфты новых позиций используют актуальный runID.
func (s *bookSegment) SetRunID(runID string) {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	s.runID = runID
}

// SetExchange фиксирует биржевой контракт робота (задел: сейчас один на процесс, B5).
func (s *bookSegment) SetExchange(exchange string) {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	s.exchange = exchange
}

// GetPosition возвращает позицию symbol в сегменте робота (треб. 8/26g, AC-RACE.4; t-27 треб. 8):
// held-позицию (open | closing) ИЛИ восстановленную pending-позицию (не-nil блокирует открытие).
// Для draft/отсутствия — nil. Только чтение памяти, без сети/БД. Работает и после Stop
// (C3, AC-EDGE.5) — гейта по started тут нет.
func (s *bookSegment) GetPosition(symbol string) *store.FinamPosition {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	if p := s.heldOfLocked(symbol); p != nil {
		return p
	}
	if p := s.pendingPos[symbol]; p != nil {
		cp := *p
		return &cp
	}
	return nil
}

// heldOfLocked возвращает "живую" held-позицию сегмента по символу (open | closing | opening), t-27 треб. 8/
// AC-HAPPY.3 + t-32 req 16/AC-EDGE-OPEN.4: closing — persistent transient; opening — персистентный транзиент
// открытия — тоже held (движок/стратегия не открывают вторую на (robotID,symbol)). draft/восстановленная
// opening (pendingPos) сюда не входят (обрабатываются отдельно). Вызывается при удерживаемом s.segMu.
func (s *bookSegment) heldOfLocked(symbol string) *store.FinamPosition {
	for _, p := range s.bySymbol[symbol] {
		if p.Status == store.PositionStatusOpen || p.Status == store.PositionStatusClosing ||
			p.Status == store.PositionStatusOpening {
			cp := *p
			return &cp
		}
	}
	return nil
}

// closeSizeOfLocked возвращает фактический ОСТАТОК позиции = filled(открывающей) − Σfilled(закрывающих)
// (t-32: размер закрытия по подтверждённой open; после частичного закрытия — остаток, AC-EDGE-STREAM.2).
// Единый источник для live и restore (requirement req 5): чтение из канона заявок позиции
// (finam_orders через localOrders), риск-менеджер НЕ пересчитывает (AC-EDGE-RISK.3). Вызывается СТРОГО
// после openOfLocked (Status==Open) и только для неё: закрытие по opening отсекается no_position до
// чтения объёма — структурная гарантия AC-EDGE-CLOSE.2. Сторона открытия — сторона позиции (p.Side),
// закрывающие заявки — противоположной стороны. Возвращает ДЕСЯТИЧНЫЙ остаток (t-34 §10).
func (s *bookSegment) closeSizeOfLocked(ctx context.Context, p *store.FinamPosition) (decimal.Decimal, error) {
	return s.remainingOfLocked(ctx, p)
}

// remainingOfLocked вычисляет остаток позиции по заявкам (write-through filled, треб. 15;
// AC-EDGE-CLOSE.1/STREAM.2): исполненный объём открывающей заявки минус сумма исполненных объёмов
// закрывающих (десятичная арифметика, t-34 §10 — без потери дроби). Остаток может быть ≤ 0 — тогда
// позиция фактически закрыта (полное закрытие).
func (s *bookSegment) remainingOfLocked(ctx context.Context, p *store.FinamPosition) (decimal.Decimal, error) {
	openFilled, closedTotal, err := s.fillBreakdown(ctx, p)
	if err != nil {
		return decimal.Zero, err
	}
	return openFilled.Sub(closedTotal), nil
}

// HandleStrategySignal обрабатывает намерение стратегии (вызывает воркер робота из одиночной
// горутины, T-22). Результат — ГОТОВЫЙ ExecutionRequest (если сигнал принят в исполнение) +
// SignalOutcome (метрики фасада) + error (критический сбой персиста draft → эскалация, AC-ERR.8).
// В отличие от V-21, сегмент НЕ публикует execution.request: размещением занимается воркер (зовёт
// Executor inline), сегмент лишь готовит request/draft (треб. 4/Q6).
func (s *bookSegment) HandleStrategySignal(ctx context.Context, sig *events.StrategySignal) (*events.ExecutionRequest, SignalOutcome, error) {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return nil, SignalOutcome{}, err
	}
	switch sig.Intent {
	case events.IntentOpen:
		return s.onOpenSignal(ctx, sig)
	case events.IntentClose:
		return s.onCloseSignal(ctx, sig)
	default:
		return nil, SignalOutcome{Rejected: true, Reason: "unknown_intent", Symbol: sig.Symbol}, nil
	}
}

// onOpenSignal — открытие (V-20, треб. 10/12c): (1) короткий Lock — гейты + pending; (2) вне лока
// CreatePosition(draft); (3) короткий Lock — связка positionID; (4) возврат готового ExecutionRequest
// воркеру (НЕ публикуется — размещение исполняет воркер через Executor inline, треб. 4/Q6).
// Возвращает error при критическом сбое персиста draft (воркер эскалирует, AC-ERR.2/AC-ERR.8).
func (s *bookSegment) onOpenSignal(ctx context.Context, sig *events.StrategySignal) (*events.ExecutionRequest, SignalOutcome, error) {
	symbol := sig.Symbol

	// Предохранитель last day (t-46): не открываем позицию в последний день обращения фьючерса —
	// её нельзя штатно закрыть после прекращения торгов. ДО взятия segMu (сетевой запрос к сторе
	// securities). Fail-open: гейт nil / ошибка стора / security не найден — торговлю не блокируем.
	if s.book.lastDay != nil {
		lastDay, ldErr := s.book.lastDay.IsLastDayOfAppeal(symbol, time.Now())
		if ldErr != nil {
			s.book.logger.Error("open signal: last day gate error, fail-open",
				zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName),
				zap.String("symbol", symbol), zap.Error(ldErr))
		} else if lastDay {
			s.book.logger.Warn("open signal rejected: last day of appeal (no open on expiry)",
				zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName),
				zap.String("symbol", symbol))
			return nil, SignalOutcome{Rejected: true, Reason: "last_day_no_open", Symbol: symbol}, nil
		}
	}

	// (1) Короткий Lock: гейты + постановка pending ДО возврата request (AC-RACE.8).
	s.segMu.Lock()
	// t-32, Раздел 3 (AC-EDGE-RESTORE.9): единый гейт reconciled первым — пока символ не сведён
	// (есть активный инвентарь и не получено событие стрима/GetOrders), ни open, ни close не размещаются.
	if s.reconciledGateLocked(symbol) {
		s.segMu.Unlock()
		s.book.logger.Warn("open signal rejected: not reconciled",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "not_reconciled", Symbol: symbol}, nil
	}
	if _, inFlight := s.pending[symbol]; inFlight {
		s.segMu.Unlock()
		s.book.logger.Debug("open signal rejected: in-flight",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "in_flight", Symbol: symbol}, nil
	}
	// t-27 треб. 9/AC-EDGE.6: гейт на held (open | closing | pending) — `closing` тоже блокирует
	// новый open (иначе двойной open за время незавершённого закрытия).
	if s.heldOfLocked(symbol) != nil {
		s.segMu.Unlock()
		s.book.logger.Debug("open signal rejected: already held",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "duplicate_open", Symbol: symbol}, nil
	}
	// 26g: восстановленная pending-позиция блокирует новое открытие.
	if _, pending := s.pendingPos[symbol]; pending {
		s.segMu.Unlock()
		s.book.logger.Debug("open signal rejected: pending open order",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "open_pending", Symbol: symbol}, nil
	}
	s.pending[symbol] = pendingEntry{requestID: sig.RequestID, intent: events.IntentOpen, side: sig.Side}
	s.segMu.Unlock()

	// (2) Размер открытия — риск-слой (Раздел 1, AC-HAPPY-RISK.2). Решение «сколько открыть» принимает
	// RiskManager, а не стратегия; StrategySignal.Size не используется (AC-EDGE-RISK.2). RiskManager видит
	// весь портфель (PositionBook), поэтому сайз вынесен сюда из стратегии. Считается ДО создания draft
	// (t-34, task-3.2, треб. Q/A): size сохраняется при создании позиции (CreatePosition(+size)).
	size, err := s.book.risk.ComputePositionSize(ctx, &risk_management.SizeRequest{
		AccountID: s.book.accountID,
		RobotID:   s.robotID,
		Symbol:    symbol,
		Side:      sig.Side,
	})
	// Размер — десятичный (t-34, §10): отказ при signed-знаке <=0 (в т.ч. -0.x — инвариант-ошибка).
	if err != nil || size.Sign() <= 0 {
		// Детерминированный отказ (AC-EDGE-RISK.1 / AC-ERR-RISK.1): risk либо вернул 0/отрицательный
		// (инвариант-ошибка на стороне ядра), либо сбой бизнес-слоя. Это НЕ критическая эскалация:
		// снимаем pending (символ разблокирован для повторной попытки), заявку НЕ размещаем и draft НЕ
		// создаём (t-34, task-3.2: size определяется до draft — драфт не появляется при отказе размера).
		s.segMu.Lock()
		delete(s.pending, symbol)
		s.segMu.Unlock()
		s.book.logger.Debug("open signal rejected: risk size",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
			zap.String("symbol", symbol), zap.String("size", size.String()))
		return nil, SignalOutcome{Rejected: true, Reason: "risk_size_rejected", Symbol: symbol}, nil
	}

	// (3) Вне лока — создание draft-позиции в БД (до размещения, AC-HAPPY.2). Несёт size (магнитуда
	// открытия, t-34 §10) и signal_entry_price (close-цена свечи сигнала открытия, task-3.2, треб. 1):
	// оба сохраняются при создании позиции.
	draft := &store.FinamPosition{
		RobotID:          s.robotID,
		RunID:            &s.runID,
		Symbol:           symbol,
		Side:             sideString(sig.Side),
		Status:           store.PositionStatusDraft,
		Exchange:         s.exchange,
		Size:             &size,
		SignalEntryPrice: ptrFloat(sig.Price),
	}
	if err := s.book.positions.CreatePosition(ctx, draft); err != nil {
		// Снять pending и вернуть критическую ошибку (слой данных отказал, AC-ERR.2).
		s.segMu.Lock()
		delete(s.pending, symbol)
		s.segMu.Unlock()
		return nil, SignalOutcome{Symbol: symbol}, errors.Wrapf(err, "failed to create draft position for symbol %s", symbol)
	}
	s.book.logger.Info("position creating",
		zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("request_id", sig.RequestID.String()),
		zap.String("symbol", symbol), zap.String("side", draft.Side),
		zap.String("position_id", draft.ID), zap.String("status", store.PositionStatusDraft))

	// (2.5) MarkOpening: draft → opening ДО размещения (персистентный транзиент открытия, t-32,
	// AC-HAPPY-OPEN.1). Вне лока. При сбое — откат по факту: БД осталась draft → MarkFailed из draft,
	// pending снимается, заявку НЕ размещаем, ошибка КРИТИЧЕСКАЯ (слой данных отказал, AC-ERR-OPEN.1).
	if _, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: draft.ID, RobotID: s.robotID, Operation: store.PositionTransitionMarkOpening,
	}); err != nil {
		_, rmErr := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
			PositionID: draft.ID, RobotID: s.robotID, Operation: store.PositionTransitionMarkFailed, Reason: "mark_opening_failed",
		})
		s.segMu.Lock()
		delete(s.pending, symbol)
		s.segMu.Unlock()
		if rmErr != nil {
			return nil, SignalOutcome{Symbol: symbol},
				errors.Wrapf(rmErr, "failed to roll back position %s to failed after MarkOpening failure", draft.ID)
		}
		return nil, SignalOutcome{Symbol: symbol},
			errors.Wrapf(err, "failed to mark position %s opening", draft.ID)
	}

	// (4) Короткий Lock: связать созданный positionID с pending (решение [D]).
	s.segMu.Lock()
	if pe, ok := s.pending[symbol]; ok {
		pe.positionID = draft.ID
		s.pending[symbol] = pe
	}
	s.segMu.Unlock()

	// (5) Возврат готового request воркеру. RequestID из сигнала (A1); PositionID = draft.ID
	// связывает ордер с позицией при CreateOrder (12b). Размещение выполнит воркер через Executor.
	// Size — риск-сайз, посчитанный на шаге (2) до draft (десятичный, t-34 §10 — дробь сохраняется).
	req := &events.ExecutionRequest{
		AccountID:  s.book.accountID,
		RequestID:  sig.RequestID,
		PositionID: draft.ID,
		RobotID:    s.robotID,
		RobotName:  s.robotName,
		RunID:      s.runID,
		Exchange:   s.exchange,
		Symbol:     symbol,
		Side:       sig.Side,
		Size:       size,
	}
	return req, SignalOutcome{Published: true, Symbol: symbol}, nil
}

// onCloseSignal — закрытие (t-27 треб. 6/10/12c): не создаёт новый draft; ставит pending, переводит
// позицию open → closing в БД ДО размещения закрывающей заявки (персистентный transient, AC-HAPPY.1) и возвращает
// закрывающий ExecutionRequest воркеру (размещение — Executor inline). Валидирует PositionID сигнала
// против текущей ОТКРЫТОЙ позиции (только open пере-close-абельна штатным путём; N5, AC-EDGE.4):
// при отсутствии/несовпадении — детерминированный reject. Сбой MarkClosing → снятие pending и
// критическая ошибка, закрывающая заявка не размещается (AC-EDGE.7).
func (s *bookSegment) onCloseSignal(ctx context.Context, sig *events.StrategySignal) (*events.ExecutionRequest, SignalOutcome, error) {
	symbol := sig.Symbol

	// (1) Короткий Lock: гейты + pending + валидация PositionID (N5).
	s.segMu.Lock()
	// t-32, Раздел 3 (AC-EDGE-RESTORE.9): единый гейт reconciled И для close — пока символ не сведён,
	// закрывающую заявку по нему тоже не размещаем.
	if s.reconciledGateLocked(symbol) {
		s.segMu.Unlock()
		s.book.logger.Warn("close signal rejected: not reconciled",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "not_reconciled", Symbol: symbol}, nil
	}
	if _, inFlight := s.pending[symbol]; inFlight {
		s.segMu.Unlock()
		s.book.logger.Debug("close signal rejected: in-flight",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "in_flight", Symbol: symbol}, nil
	}
	openPos := s.openOfLocked(symbol)
	if openPos == nil {
		s.segMu.Unlock()
		s.book.logger.Warn("close signal rejected: no open position",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "no_position", Symbol: symbol}, nil
	}
	// N5/AC-EDGE.4: PositionID сигнала обязан совпасть с текущей открытой позицией робота.
	if sig.PositionID == "" || sig.PositionID != openPos.ID {
		s.segMu.Unlock()
		s.book.logger.Warn("close signal rejected: position id mismatch",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("symbol", symbol),
			zap.String("got", sig.PositionID), zap.String("want", openPos.ID))
		return nil, SignalOutcome{Rejected: true, Reason: "no_position", Symbol: symbol}, nil
	}
	s.pending[symbol] = pendingEntry{requestID: sig.RequestID, positionID: openPos.ID, intent: events.IntentClose}
	s.segMu.Unlock()

	// (1.5) Размер закрытия — фактический fill открывающей заявки из канона (AC-EDGE-CLOSE.1),
	// НЕ пересчитывается риск-менеджером (AC-EDGE-RISK.3). Читается ТОЛЬКО для подтверждённой open
	// (openPos уже здесь; закрытие по opening отсечено no_position на шаге (1) ДО чтения объёма —
	// структурная гарантия AC-EDGE-CLOSE.2). Сбой чтения заявок → критическая ошибка БЕЗ перевода
	// статуса (closing не ставится, заявка не размещается, pending снимается).
	closeSize, err := s.closeSizeOfLocked(ctx, openPos)
	if err != nil {
		s.segMu.Lock()
		delete(s.pending, symbol)
		s.segMu.Unlock()
		return nil, SignalOutcome{Symbol: symbol},
			errors.Wrapf(err, "failed to read close size for position %s", openPos.ID)
	}

	// (1.6) Цена выходного сигнала — SetSignalExitPrice на ПРИНЯТОМ close-сигнале (t-34, task-3.2,
	// треб. 2/§7): close-цена свечи решения закрытия пишется здесь (после всех гейтов — not_reconciled/
	// in_flight/no_position/position_id_mismatch), а НЕ в MarkClosing (t-43: closing ставится на размещении
	// close-ордера, а цена известна на сигнале). SetSignalExitPrice не переводит статус (НЕ в MarkClosing);
	// при RevertClosing signal_exit_price не очищается (расхождение с исполнением — само по себе сигнал).
	// Сбой персиста близ-цены решения — критическая ошибка (слой данных отказал): pending снимается,
	// close-заявка не размещается.
	if sig.Price != nil {
		if err := s.book.positions.SetSignalExitPrice(ctx, openPos.ID, *sig.Price); err != nil {
			s.segMu.Lock()
			delete(s.pending, symbol)
			s.segMu.Unlock()
			return nil, SignalOutcome{Symbol: symbol},
				errors.Wrapf(err, "failed to set signal exit price for position %s", openPos.ID)
		}
	}

	// (2) Возврат закрывающего request воркеру (размещение — Executor inline; обновление при результате).
	// НЕ переводим позицию open → closing здесь (t-43, T-1): транзиент closing фиксируется ТОЛЬКО при успешном
	// размещении (applyCloseResult, book.go). Пока close-сигнал размещается, позиция остаётся open в БД и памяти;
	// это не даёт окна «closing без ордера» для фоновой сверки (было корнем бага closing→failed, t-42/t-43).
	req := &events.ExecutionRequest{
		AccountID:  s.book.accountID,
		RequestID:  sig.RequestID,
		PositionID: openPos.ID,
		RobotID:    s.robotID,
		RobotName:  s.robotName,
		RunID:      s.runID,
		Exchange:   s.exchange,
		Symbol:     symbol,
		Side:       sig.Side,
		Size:       closeSize, // фактический fill открывающей из канона, НЕ риск (AC-EDGE-CLOSE.1); десятичный (t-34 §10)
	}
	return req, SignalOutcome{Published: true, Symbol: symbol}, nil
}

// hasPending сообщает, есть ли в этом сегменте in-flight pending с данным requestID. Используется
// фасадом для атрибуции ExecutionResult (Q5/K2): результат чужого сегмента этот фасад не обрабатывает
// и НЕ эскалирует (AC-ERR.6 — эскалация per-робот по владельцу requestID).
func (s *bookSegment) hasPending(requestID uuid.UUID) bool {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	_, _, found := s.findPending(requestID)
	return found
}

// HandleExecutionResult обрабатывает результат размещения (вызывает фасад из своей подписки после
// started-гейта). Коррелирует по requestID (A1); неизвестный игнорируется (AC-EDGE.2/RACE.2).
// Возвращает error при критическом сбое персиста перехода (фасад эскалирует, AC-ERR.4/5).
func (s *bookSegment) HandleExecutionResult(ctx context.Context, res *events.ExecutionResult) error {
	if err := rejectAmbientPositionTransaction(ctx); err != nil {
		return err
	}
	s.segMu.Lock()
	symbol, pe, found := s.findPending(res.RequestID)
	s.segMu.Unlock()
	if !found {
		s.book.logger.Debug("execution result for unknown request id ignored",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("request_id", res.RequestID.String()))
		return nil
	}
	if pe.positionID == "" {
		return errors.Errorf("execution result %s has no correlated position id", res.RequestID)
	}
	unlock := s.book.lockPosition(pe.positionID)
	defer unlock()
	s.segMu.Lock()
	currentSymbol, currentPending, found := s.findPending(res.RequestID)
	s.segMu.Unlock()
	if !found || currentSymbol != symbol || currentPending.requestID != pe.requestID ||
		currentPending.positionID != pe.positionID || currentPending.intent != pe.intent {
		return nil
	}
	pe = currentPending
	switch pe.intent {
	case events.IntentOpen:
		return s.applyOpenResult(ctx, res, symbol, pe)
	case events.IntentClose:
		return s.applyCloseResult(ctx, res, symbol, pe)
	}
	return nil
}

// applyOpenResult — результат открытия (t-32, single-author): failure → MarkFailed (opening→failed) +
// снятие pending; success («принято», fill может быть 0/partial) → позиция ОСТАЁТСЯ opening (held в каноне),
// open НЕ ставится — финальный open подтверждается OrderStreamHandler'ом по завершённому fill (req 14/18,
// AC-HAPPY-OPEN.4, AC-ERR-OPEN.2). In-memory pending при этом снимается: символ разблокирован, в БД остаётся
// opening. Персист-ошибка перехода — критическая ошибка наверх (AC-ERR.4).
func (s *bookSegment) applyOpenResult(ctx context.Context, res *events.ExecutionResult, symbol string, pe pendingEntry) error {
	if !res.Success {
		result, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
			PositionID: pe.positionID, RobotID: s.robotID, Operation: store.PositionTransitionMarkFailed,
			Reason: reasonOrDef(res.Reason, "execution_failed"),
		})
		if err != nil {
			return errors.Wrapf(err, "failed to mark position %s failed", pe.positionID)
		}
		if result.Position == nil || result.Position.ID != pe.positionID || result.Position.RobotID != s.robotID || result.Position.Status != store.PositionStatusFailed {
			return store.ErrPositionTransitionConflict
		}
		s.segMu.Lock()
		if pendingMatches(s.pending[symbol], pe) {
			delete(s.pending, symbol)
		}
		if in := s.byPos[pe.positionID]; in != nil {
			delete(s.byPos, pe.positionID)
			s.bySymbol[symbol] = removeByID(s.bySymbol[symbol], pe.positionID)
		}
		s.segMu.Unlock()
		s.syncPositionSizeMetric(symbol)
		s.book.logger.Warn("position failed (open order rejected)",
			zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
			zap.String("position_id", pe.positionID), zap.String("symbol", symbol), zap.String("reason", res.Reason))
		return nil
	}
	if res.OrderRef.IdentityID == uuid.Nil || res.OrderRef.AccountID != s.book.accountID {
		return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "accepted open order has no canonical identity"}
	}
	result, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: pe.positionID, RobotID: s.robotID, Operation: store.PositionTransitionAcceptOpen,
		OrderRef: &res.OrderRef,
	})
	if err != nil {
		if errors.Is(err, store.ErrPositionTransitionConflict) || errors.Is(err, store.ErrPositionInvalidTransition) || errors.Is(err, store.ErrPositionNotFound) {
			status := "unknown"
			if current, readErr := s.book.positions.GetPositionByID(ctx, pe.positionID); readErr == nil {
				status = "missing"
				if current != nil {
					status = string(current.Status)
				}
			}
			s.logResultConflict(pe, res.OrderRef, status, "committed_transition_refused")
		}
		return errors.Wrapf(err, "failed to bind accepted open evidence for position %s", pe.positionID)
	}
	p := result.Position
	if p == nil {
		s.logResultConflict(pe, res.OrderRef, "missing", "committed_snapshot_missing")
		return errors.Errorf("open result for unknown position %s", pe.positionID)
	}
	if (p.Status != store.PositionStatusOpening && p.Status != store.PositionStatusOpen) || p.ID != pe.positionID || p.RobotID != s.robotID || !positionMatchesOrderRef(p, false, res.OrderRef) {
		s.logResultConflict(pe, res.OrderRef, string(p.Status), "committed_snapshot_mismatch")
		return store.ErrPositionTransitionConflict
	}
	s.segMu.Lock()
	s.syncCanonicalPositionLocked(p)
	if pendingMatches(s.pending[symbol], pe) {
		delete(s.pending, symbol)
	}
	s.segMu.Unlock()
	s.syncPositionSizeMetric(symbol)
	message, outcome := "position opening (accepted, awaiting fill confirmation)", "accepted_open"
	if p.Status == store.PositionStatusOpen {
		message, outcome = "late open result confirmed existing open position", "already_open"
	}
	s.book.logger.Info(message,
		zap.String("account_id", s.book.accountID), zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("request_id", res.RequestID.String()),
		zap.String("position_id", pe.positionID), zap.String("symbol", symbol),
		zap.String("side", sideString(pe.side)), zap.String("order_id", res.OrderID),
		zap.String("order_identity_id", res.OrderRef.IdentityID.String()),
		zap.String("status", string(p.Status)), zap.String("outcome", outcome))
	return nil
}

// applyCloseResult — результат УСПЕШНОГО размещения близ-ордера (t-43, T-1/T-3.7, single-author):
// вызывается фасадом ТОЛЬКО на success; транзиент closing фиксируется ЗДЕСЬ, а не на сигнале (open→closing).
//   - пустой OrderID при Success (AC-EDGE.5) — недостоверный успех: closing не фиксируем, критическая ошибка наверх.
//   - позиция уже closed стримом (AC-EDGE-STREAM-CLOSE, гонка) — MarkClosing (допустим только из open) не зовём,
//     снимаем pending и возвращаем nil (no-op, закрытие прошло чисто).
//   - позиция ещё open — MarkClosing(open→closing, close_order_id=res.OrderID) + снапшот closing + лог;
//     финальный closing→closed → стрим по полному fill. In-memory pending снимается.
//
// fail-ветка (стар. RevertClosing) УДАЛЕНА: терминальный отказ размещения обрабатывает фасад (AC-ERR.1/7).
func (s *bookSegment) applyCloseResult(ctx context.Context, res *events.ExecutionResult, symbol string, pe pendingEntry) error {
	_ = res.Success // (t-43) вызывается только на success; fail обрабатывает фасад, см. AC-ERR.7
	if res.OrderRef.IdentityID == uuid.Nil && res.OrderID == "" {
		// Недостоверный успех сохраняет request для безопасного recovery/диагностики.
		return errors.Errorf("close order placed with empty order id for position %s", pe.positionID)
	}
	if res.OrderRef.IdentityID == uuid.Nil || res.OrderRef.AccountID != s.book.accountID {
		return &types.IdentityError{Kind: types.ErrInvalidIdentity, Reason: "accepted close order has no canonical identity"}
	}
	result, err := s.book.positions.ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: pe.positionID, RobotID: s.robotID, Operation: store.PositionTransitionMarkClosing,
		OrderRef: &res.OrderRef, At: time.Now().UTC(),
	})
	if err != nil {
		if !errors.Is(err, store.ErrPositionInvalidTransition) {
			if errors.Is(err, store.ErrPositionTransitionConflict) || errors.Is(err, store.ErrPositionNotFound) {
				status := "unknown"
				if current, readErr := s.book.positions.GetPositionByID(ctx, pe.positionID); readErr == nil {
					status = "missing"
					if current != nil {
						status = string(current.Status)
					}
				}
				s.logResultConflict(pe, res.OrderRef, status, "committed_transition_refused")
			}
			return errors.Wrapf(err, "failed to mark position %s closing", pe.positionID)
		}
		// Compatibility post-check is limited to typed state rejection; infrastructure/cancel errors pass through.
		current, readErr := s.book.positions.GetPositionByID(ctx, pe.positionID)
		if readErr != nil {
			return errors.Wrapf(err, "failed to recheck position %s after invalid transition: %v", pe.positionID, readErr)
		}
		if current == nil || (current.Status != store.PositionStatusClosing && current.Status != store.PositionStatusClosed) || !positionMatchesOrderRef(current, true, res.OrderRef) {
			status := "missing"
			if current != nil {
				status = string(current.Status)
			}
			s.logResultConflict(pe, res.OrderRef, status, "postcheck_mismatch")
			return errors.Wrapf(err, "position %s rejected close result", pe.positionID)
		}
		kind := store.PositionTransitionSameEffect
		if current.Status == store.PositionStatusClosed {
			kind = store.PositionTransitionTerminalNoop
		}
		result = store.PositionTransitionResult{Kind: kind, Position: current}
	}
	p := result.Position
	if p == nil || p.ID != pe.positionID || p.RobotID != s.robotID ||
		(p.Status != store.PositionStatusClosing && p.Status != store.PositionStatusClosed) || !positionMatchesOrderRef(p, true, res.OrderRef) {
		status := "missing"
		if p != nil {
			status = string(p.Status)
		}
		s.logResultConflict(pe, res.OrderRef, status, "committed_snapshot_mismatch")
		return store.ErrPositionTransitionConflict
	}
	s.segMu.Lock()
	if p.Status == store.PositionStatusClosed {
		s.removeCanonicalPositionLocked(pe.positionID, symbol)
	} else {
		s.syncCanonicalPositionLocked(p)
	}
	if pendingMatches(s.pending[symbol], pe) {
		delete(s.pending, symbol)
	}
	s.segMu.Unlock()
	s.syncPositionSizeMetric(symbol)
	message, outcome := "position closing (order placed)", "closing_committed"
	if p.Status == store.PositionStatusClosed {
		message, outcome = "late close result observed terminal position", "already_closed"
	}
	s.book.logger.Info(message,
		zap.String("account_id", s.book.accountID), zap.String("robot_id", s.robotID), zap.String("robot_name", s.robotName), zap.String("run_id", s.runID),
		zap.String("request_id", res.RequestID.String()),
		zap.String("position_id", pe.positionID), zap.String("symbol", symbol),
		zap.String("order_id", res.OrderID), zap.String("order_identity_id", res.OrderRef.IdentityID.String()),
		zap.String("status", string(p.Status)), zap.String("outcome", outcome))
	return nil
}

func (s *bookSegment) logResultConflict(pe pendingEntry, ref types.OrderRef, status, reason string) {
	s.book.logger.Warn("position execution result conflict",
		zap.String("account_id", s.book.accountID), zap.String("robot_id", s.robotID),
		zap.String("run_id", s.runID), zap.String("request_id", pe.requestID.String()),
		zap.String("position_id", pe.positionID), zap.String("order_id", ref.OrderID),
		zap.String("order_identity_id", ref.IdentityID.String()), zap.String("status", status),
		zap.String("outcome", "state_evidence_conflict"), zap.String("reason", reason))
}

func pendingMatches(current, expected pendingEntry) bool {
	return current.requestID == expected.requestID && current.positionID == expected.positionID && current.intent == expected.intent
}

func positionMatchesOrderRef(p *store.FinamPosition, close bool, ref types.OrderRef) bool {
	identity, orderID := p.OpenOrderIdentityID, p.OpenOrderID
	if close {
		identity, orderID = p.CloseOrderIdentityID, p.CloseOrderID
	}
	if identity == nil || *identity != ref.IdentityID {
		return false
	}
	if ref.OrderID == "" {
		return orderID == nil
	}
	return orderID != nil && *orderID == ref.OrderID
}

func (s *bookSegment) syncCanonicalPositionLocked(p *store.FinamPosition) {
	if old := s.byPos[p.ID]; old != nil {
		s.bySymbol[old.Symbol] = removeByID(s.bySymbol[old.Symbol], p.ID)
	}
	copy := *p
	s.byPos[p.ID] = &copy
	s.bySymbol[p.Symbol] = append(s.bySymbol[p.Symbol], &copy)
}

func (s *bookSegment) removeCanonicalPositionLocked(positionID, symbol string) {
	if old := s.byPos[positionID]; old != nil {
		symbol = old.Symbol
		delete(s.byPos, positionID)
	}
	s.bySymbol[symbol] = removeByID(s.bySymbol[symbol], positionID)
}

// findPending возвращает symbol и запись pending по requestID (неизвестный → not found).
// Вызывается при удерживаемом s.segMu.
func (s *bookSegment) findPending(requestID uuid.UUID) (string, pendingEntry, bool) {
	for sym, e := range s.pending {
		if e.requestID == requestID {
			return sym, e, true
		}
	}
	return "", pendingEntry{}, false
}

// openOfLocked возвращает открытую позицию сегмента по символу (инвариант v1: ≤1 на (robotID,symbol),
// поэтому берём первую open из индекса). Вызывается при удерживаемом s.segMu.
func (s *bookSegment) openOfLocked(symbol string) *store.FinamPosition {
	for _, p := range s.bySymbol[symbol] {
		if p.Status == store.PositionStatusOpen {
			cp := *p
			return &cp
		}
	}
	return nil
}

// reconciledGateLocked — ЕДИНЫЙ гейт reconciled (t-32, Раздел 3, AC-EDGE-RESTORE.9): блокирует размещение
// (и open, и close) по символу, пока по нему есть активный инвентарь (held open|closing|opening ИЛИ
// восстановленный pendingPos) и символ ещё не сведён (не получено событие стрима ИЛИ не прошла успешная
// GetOrders-сверка). Частные гейты (in_flight/duplicate_open/no_position) — ПОСЛЕ этого guard'а.
// Пустой активный инвентарь (нет held и нет draft/pendingPos) → false (сведён сразу, AC-HAPPY-RESTORE.2).
// Вызывается при удерживаемом s.segMu. Возвращает true = режект not_reconciled.
func (s *bookSegment) reconciledGateLocked(symbol string) bool {
	if s.reconciled[symbol] {
		return false
	}
	if s.heldOfLocked(symbol) != nil {
		return true
	}
	if _, pending := s.pendingPos[symbol]; pending {
		return true
	}
	return false
}

// gateCheckToken непустой: разные живые allocations обязаны иметь разную pointer identity.
// Token защищает только completeness check, а не transport snapshot freshness.
type gateCheckToken struct{ marker byte }

type gateCheckSnapshot struct {
	ids   []string
	token *gateCheckToken
}

// activePositionsLocked возвращает полное множество IDs, включая восстановленные pending.
// Вызывается только под segMu; сортировка делает сравнение независимым от порядка map.
func (s *bookSegment) activePositionsLocked() map[string][]string {
	sets := make(map[string]map[string]struct{})
	add := func(symbol, id string) {
		if sets[symbol] == nil {
			sets[symbol] = make(map[string]struct{})
		}
		sets[symbol][id] = struct{}{}
	}
	for _, p := range s.byPos {
		if p != nil && (p.Status == store.PositionStatusOpen || p.Status == store.PositionStatusClosing || p.Status == store.PositionStatusOpening) {
			add(p.Symbol, p.ID)
		}
	}
	for symbol, p := range s.pendingPos {
		if p != nil {
			add(symbol, p.ID)
		}
	}
	positions := make(map[string][]string, len(sets))
	for symbol, ids := range sets {
		for id := range ids {
			positions[symbol] = append(positions[symbol], id)
		}
		sort.Strings(positions[symbol])
	}
	return positions
}

func (s *bookSegment) gateTokenLocked(symbol string) *gateCheckToken {
	if s.gateTokens == nil {
		s.gateTokens = make(map[string]*gateCheckToken)
	}
	if s.gateTokens[symbol] == nil {
		s.gateTokens[symbol] = &gateCheckToken{}
	}
	return s.gateTokens[symbol]
}

func (s *bookSegment) completenessSnapshot(symbol string) gateCheckSnapshot {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	return gateCheckSnapshot{ids: s.activePositionsLocked()[symbol], token: s.gateTokenLocked(symbol)}
}

func (s *bookSegment) completenessSnapshots() map[string]gateCheckSnapshot {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	result := make(map[string]gateCheckSnapshot)
	for symbol, ids := range s.activePositionsLocked() {
		result[symbol] = gateCheckSnapshot{ids: ids, token: s.gateTokenLocked(symbol)}
	}
	return result
}

// commitCompleteness — единственный production writer true. SQL всегда завершён до segMu.
func (s *bookSegment) commitCompleteness(symbol string, snapshot gateCheckSnapshot) {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	ids := s.activePositionsLocked()[symbol]
	if snapshot.token != s.gateTokenLocked(symbol) || len(ids) != len(snapshot.ids) {
		return
	}
	for i, id := range ids {
		if id != snapshot.ids[i] {
			return
		}
	}
	s.reconciled[symbol] = true
}

func (s *bookSegment) invalidateGateLocked(symbol string) {
	s.gateTokenLocked(symbol)
	s.gateTokens[symbol] = &gateCheckToken{}
	s.reconciled[symbol] = false
}

func (s *bookSegment) invalidateGate(symbol string) {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	s.invalidateGateLocked(symbol)
}

// resetReconciled инвалидирует и уже закрытые gates, в том числе проверки опустевшего inventory.
func (s *bookSegment) resetReconciled() {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	symbols := make(map[string]struct{})
	for symbol := range s.activePositionsLocked() {
		symbols[symbol] = struct{}{}
	}
	for symbol := range s.bySymbol {
		symbols[symbol] = struct{}{}
	}
	for symbol := range s.gateTokens {
		symbols[symbol] = struct{}{}
	}
	for symbol := range symbols {
		s.invalidateGateLocked(symbol)
	}
}

// addOpening кладёт opening-позицию в held-канон сегмента (byPos/bySymbol, статус opening) без повторного
// размещения (t-32, task-5.1/5.3): held-блокировка по (robotID,symbol) для открытой-в-процессе.
// Дедуп по positionID (идемпотентность повторной загрузки, AC-EDGE.4). Возвращает true, если позиция
// добавлена сейчас, false — уже лежала в каноне (идемпотентный no-op).
func (s *bookSegment) addOpening(p *store.FinamPosition) bool {
	s.segMu.Lock()
	if _, ok := s.byPos[p.ID]; ok {
		s.segMu.Unlock()
		return false
	}
	s.byPos[p.ID] = p
	s.bySymbol[p.Symbol] = append(s.bySymbol[p.Symbol], p)
	delete(s.pendingPos, p.Symbol)
	s.segMu.Unlock()
	s.syncPositionSizeMetric(p.Symbol)
	return true
}

// addOpen атомарно добавляет открытую позицию в канон сегмента (byPos + bySymbol) и снимает
// восстановленную pending по символу. Используется восстановлением (restoreOpen) — там pending
// отсутствует, вечерняя секция чиста. Дедуп по positionID (AC-EDGE.16): повторный Restore того же
// снимка (рестарт робота в переживающий сегмент) не задваивает позицию в bySymbol — идемпотентен.
// Возвращает true, если позиция добавлена сейчас, false — уже лежала в каноне (идемпотентный no-op);
// это позволяет вызывающему не логировать повторное подтверждение фоновой сверки (см. restoreOpenConfirmed).
func (s *bookSegment) addOpen(p *store.FinamPosition) bool {
	s.segMu.Lock()
	if _, ok := s.byPos[p.ID]; ok {
		s.segMu.Unlock()
		return false
	}
	s.byPos[p.ID] = p
	s.bySymbol[p.Symbol] = append(s.bySymbol[p.Symbol], p)
	delete(s.pendingPos, p.Symbol)
	s.segMu.Unlock()
	s.syncPositionSizeMetric(p.Symbol)
	return true
}

// syncPositionSizeMetric — единственный автор trading_position_size. Он читает канонический
// held-state после успешной мутации и не учитывает pending/opening без подтверждённого fill.
func (s *bookSegment) syncPositionSizeMetric(symbol string) {
	normalized := normalizePositionMetricSymbol(symbol)
	total := decimal.Zero

	s.segMu.Lock()
	for _, position := range s.byPos {
		if position == nil || normalizePositionMetricSymbol(position.Symbol) != normalized {
			continue
		}
		if position.Status != store.PositionStatusOpen && position.Status != store.PositionStatusClosing {
			continue
		}
		if position.Size == nil {
			continue
		}
		size := position.Size.Abs()
		switch strings.ToUpper(position.Side) {
		case "BUY":
			total = total.Add(size)
		case "SELL":
			total = total.Sub(size)
		}
	}
	s.segMu.Unlock()

	s.book.positionMetricsOrNil().SetPositionSize(s.robotID, normalized, total.InexactFloat64())
}

func normalizePositionMetricSymbol(symbol string) string {
	if index := strings.IndexByte(symbol, '@'); index >= 0 {
		return symbol[:index]
	}
	return symbol
}

// removeByID возвращает срез без элемента с positionID (для bySymbol закрытия/пересоздания).
func removeByID(slice []*store.FinamPosition, positionID string) []*store.FinamPosition {
	out := slice[:0]
	for _, p := range slice {
		if p.ID != positionID {
			out = append(out, p)
		}
	}
	return out
}
