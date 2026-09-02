// Package position — PositionManager, единственный источник истины позиции (T-21, треб. 8–11,
// 12c/26a, 21–23, 31; AC-HAPPY.1/2, AC-EDGE.1/2/3/4/6, AC-RACE.2/4/7/8, AC-ERR.1/3/4/8).
//
// PositionManager владеет жизненным циклом позиции в памяти и в БД (source of truth —
// finam_positions): подписан на strategy.signal и execution.result, выполняет двухфазное
// создание (draft → open/failed), ведёт in-flight гейт pending[symbol], восстанавливает
// позиции на старте и откатывает «зависшие» draft, отдаёт стратегии позицию через GetPosition.
//
// Механика блокировок (V-20, треб. 31): sync.Mutex закрывает ТОЛЬКО память (pending, открытые
// позиции, started) и никогда не удерживается поверх медленных вызовов (SQL, Publish с
// синхронной доставкой) — иначе синхронная цепочка Signal→PM→Executor→Result выполняется в
// одной горутине движка и повторный Lock() даёт самодедлок. SQL/Publish — вне лока.
package position

import (
	"context"
	"strings"
	"sync"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// defaultFatalThreshold — число последовательных НЕКРИТИЧЕСКИХ ошибок персистентности
// (связывание ордера SetPositionID), после которого PM останавливает робота (gap_3, AC-ERR.4).
const defaultFatalThreshold = 3

// positionStore — узкая персистентность позиций (слой store: PositionStore).
// Выделена интерфейсом для юнит-тестирования PM без реальной БД.
type positionStore interface {
	CreatePosition(ctx context.Context, p *store.FinamPosition) error
	MarkOpen(ctx context.Context, id, openOrderID string, openedAt time.Time) error
	MarkPending(ctx context.Context, id, openOrderID string) error
	MarkFailed(ctx context.Context, id, reason string) error
	ClosePosition(ctx context.Context, id string, closeOrderID string, closedAt time.Time,
		closePrice, commission, pnl *decimal.Decimal) error
	GetOpenPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error)
	GetDraftPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error)
}

// localOrders — чтение ЛОКАЛЬНЫХ заявок позиции (finam_orders) для корнер-кейса восстановления
// draft (26a-viii): заявка ушла брокеру и сохранена в БД, но MarkOpen не успел обновить
// статус/open_order_id. Реализуется *store.OrderStore.GetOrdersByPositionID.
type localOrders interface {
	GetOrdersByPositionID(ctx context.Context, positionID string) ([]*store.FinamOrder, error)
}

// ordersReader — чтение брокерских заявок счёта для восстановления draft (треб. 12g/26a-i).
// Узкий срез order_management.OrderPlacer.GetOrders, приведённый к DTO-срезу в адаптере main.go
// (V-17): PM не зависит от grpc-контейнера ответа, а лишь от минимального среза заявки.
type ordersReader interface {
	GetOrders(ctx context.Context, accountID string) ([]BrokerOrder, error)
}

// BrokerOrder — минимальный срез брокерской заявки, нужный PM для классификации draft при
// восстановлении (26a-iii..v): id, метка comment (12g), статус и временные метки заявки.
type BrokerOrder struct {
	ID         string             // биржевой id ордера
	Comment    string             // метка robotID:positionID:side (формуется Executor'ом, 12g)
	Status     orders.OrderStatus // статус заявки из OrderState.Status
	TransactAt time.Time          // метка времени заявки (26a-iii: opened_at при наличии)
	AcceptAt   time.Time          // метка принятия заявки (fallback opened_at)
}

// bus — шина событий (реализуется *events.InMemoryBus).
type bus interface {
	Publish(ctx context.Context, ev events.Event) error
	Subscribe(topic string, h events.Handler) (events.Subscription, error)
}

// pendingEntry — запись in-flight гейта pending[symbol] (решение [D], треб. 10).
// Хранит корреляцию по RequestID (A1) и id созданного draft-позиции; intent различает открытие
// (после успеха — MarkOpen) от закрытия (после успеха — ClosePosition существующей позиции).
type pendingEntry struct {
	requestID  uuid.UUID
	positionID string // draft-позиция (open) или существующая open-позиция (close)
	intent     events.Intent
	side       v1.Side // сторона открытия (для снапшота в память после open)
}

// metricsRecorder — счётчики сигналов и восстановления (новая поверхность, треб. 30, phase-7/9).
// По умолчанию no-op; провязка в monitoring/metrics.go через SetMetricsRecorder (phase-9).
type metricsRecorder interface {
	SignalPublished(symbol string)
	SignalRejected(symbol, reason string)
	PositionRestoreObserve(symbol string, seconds float64)
}

// nopMetrics — пустая реализация metricsRecorder по умолчанию.
type nopMetrics struct{}

func (nopMetrics) SignalPublished(string)                 {}
func (nopMetrics) SignalRejected(string, string)          {}
func (nopMetrics) PositionRestoreObserve(string, float64) {}

// Manager — PositionManager (треб. 8).
type Manager struct {
	positions   positionStore
	localOrders localOrders
	orders      ordersReader
	bus         bus
	logger      *zap.Logger

	robotID   string
	runID     string
	exchange  string
	accountID string

	mu         sync.Mutex
	pending    map[string]pendingEntry         // symbol -> in-flight
	open       map[string]*store.FinamPosition // symbol -> открытая позиция (источник истины в памяти)
	pendingPos map[string]*store.FinamPosition // symbol -> восстановленная pending-позиция (26g)
	started    bool

	metrics metricsRecorder

	onFatal      func(error)
	fatalOnce    sync.Once
	consecutiveF int // последовательные некритичные ошибки
}

// NewManager регистрирует подписки на strategy.signal и execution.result (треб. 8, 12c;
// активация — через Start(), V-13). localOrders — *store.OrderStore (локальные заявки позиции
// для корнер-кейса восстановления, 26a-viii); orders — адаптер над OrderPlacer.GetOrders;
// exchange по умолчанию "finam" (решение [A]); accountID — счёт брокера для восстановления
// draft через GetOrders (26a-i); logger необязателен.
func NewManager(bus bus, positions positionStore, localOrders localOrders, orders ordersReader, robotID, runID, exchange, accountID string, logger *zap.Logger) *Manager {
	if exchange == "" {
		exchange = "finam"
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	m := &Manager{
		positions:   positions,
		localOrders: localOrders,
		orders:      orders,
		bus:         bus,
		logger:      logger,
		robotID:     robotID,
		runID:       runID,
		exchange:    exchange,
		accountID:   accountID,
		pending:     map[string]pendingEntry{},
		open:        map[string]*store.FinamPosition{},
		pendingPos:  map[string]*store.FinamPosition{},
		metrics:     nopMetrics{},
	}

	// Подписки регистрируются в конструкторе, НО обработка активируется только после Start()
	// (V-13): подписка не теряет сигналы, когда движок начнёт публиковать.
	_, _ = bus.Subscribe(events.TopicStrategySignal, m.handleStrategySignal)
	_, _ = bus.Subscribe(events.TopicExecutionResult, m.handleExecutionResult)
	return m
}

// SetFatalHandler задаёт колбэк фатальной ошибки (треб. 21, AC-ERR.3/4/8). Вызывается один раз
// через fatalOnce при критической ошибке или по исчерпании порога некритичных.
func (m *Manager) SetFatalHandler(fn func(error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onFatal = fn
}

// SetMetricsRecorder заменяет счётчик сигналов (по умолчанию no-op). Планируется к провязке
// в monitoring/metrics.go на этапе метрик (треб. 30).
func (m *Manager) SetMetricsRecorder(r metricsRecorder) {
	if r == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.metrics = r
}

// Start активирует обработку подписанных событий (V-13, треб. 24 step 7).
func (m *Manager) Start() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.started = true
}

// Stop деактивирует обработку событий (graceful shutdown, треб. 23/24; AC-RACE.6).
func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.started = false
}

// Restore восстанавливает на старте позиции робота (треб. 11/26a, AC-EDGE.4/6): открытые
// позиции поднимаются в память как есть; «зависшие» draft-строки незавершённого запуска
// обрабатываются ПО БРОКЕРСКОМУ ПОДТВЕРЖДЕНИЮ — через поиск связанной заявки у брокера
// (GetOrders + метка comment robotID:positionID:side, 12g/26a-ii). Вызывается до engine.Run.
// Каждый переход draft — транзакционно с аудитом (position_events) через store-методы.
// Сбой GetOrders — КРИТИЧЕСКАЯ ошибка восстановления (AC-ERR.3): робот останавливается.
// Длительность фиксируется в position_restore_duration (треб. 30).
func (m *Manager) Restore(ctx context.Context, symbol string) error {
	restoreStart := time.Now()
	defer func() {
		m.metrics.PositionRestoreObserve(symbol, time.Since(restoreStart).Seconds())
	}()

	// (a) Открытые позиции — в память как есть (AC-HAPPY.1, треб. 11).
	open, err := m.positions.GetOpenPositionsByRobot(ctx, m.robotID)
	if err != nil {
		m.escalate(true, errors.Wrap(err, "failed to load open positions for restore"))
		return err
	}
	for _, p := range open {
		if p.Symbol != symbol || p.Status != store.PositionStatusOpen {
			continue
		}
		m.mu.Lock()
		m.open[p.Symbol] = p
		m.mu.Unlock()
		// 26f: факт восстановления логируется (полнота истории на уровне лога; запись в
		// position_events не вводится — перехода статуса нет, источник истины — finam_positions).
		m.logger.Info("position restored",
			zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
			zap.String("symbol", p.Symbol), zap.String("position_id", p.ID),
			zap.String("side", p.Side), zap.String("status", p.Status))
	}

	// (b) «Зависшие» draft. Для каждого СНАЧАЛА — локальная заявка по позиции (26a-viii,
	// корнер-кейс «MarkOpen не успел»), затем — брокерская сверка (26a-i..vi).
	drafts, err := m.positions.GetDraftPositionsByRobot(ctx, m.robotID)
	if err != nil {
		m.escalate(true, errors.Wrap(err, "failed to load draft positions for restore"))
		return err
	}

	var remaining []*store.FinamPosition
	for _, d := range drafts {
		if d.Symbol != symbol {
			continue
		}
		// 26a-viii: заявка уже размещена и сохранена в finam_orders (position_id = draft.ID),
		// но MarkOpen не успел обновить статус/open_order_id. По локальной заявке совпадающего
		// направления позиция восстанавливается в open БЕЗ обращения к брокеру.
		restored, err := m.tryRestoreFromLocalOrder(ctx, d)
		if err != nil {
			return err
		}
		if restored {
			continue
		}
		remaining = append(remaining, d)
	}
	if len(remaining) == 0 {
		return nil
	}

	// 26a-i: брокерская сверка — только для draft без локальной открывающей заявки. Сбой
	// GetOrders критичен: откат без проверки брокера недопустим (потеряли бы реально открытую
	// позицию) — робот останавливается, а не fail-safe откатывается.
	resp, err := m.orders.GetOrders(ctx, m.accountID)
	if err != nil {
		err = errors.Wrap(err, "CRITICAL failed to read broker orders for position restore")
		m.escalate(true, err)
		return err
	}

	// 26a-ii: по метке comment robotID:positionID:side индексируем брокерские заявки НАШЕГО робота
	// по position_id (полное совпадение robot_id И position_id).
	byPos := make(map[string]BrokerOrder, len(resp))
	for _, o := range resp {
		rid, pid, ok := parseComment(o.Comment)
		if !ok || rid != m.robotID || pid == "" {
			continue
		}
		byPos[pid] = o
	}

	for _, d := range remaining {
		order, found := byPos[d.ID]
		if !found {
			// 26a-vi: подтверждающей заявки нет — откат (не подтверждено брокером).
			if err := m.restoreRollback(ctx, d, "broker_order_not_found"); err != nil {
				return err
			}
			continue
		}
		switch classifyOrder(order.Status) {
		case brokerFilled:
			// 26a-iii: FILLED/EXECUTED равнозначны «исполнено» (МИНОР-3); opened_at из метки заявки
			// (TransactAt/AcceptAt), иначе now — позиция реально открыта у брокера, не откатываем.
			if err := m.restoreOpen(ctx, d, order); err != nil {
				return err
			}
		case brokerActive:
			// 26a-iv: NEW/PARTIALLY_FILLED — активная неисполненная заявка → pending (26g).
			if err := m.restorePending(ctx, d, order); err != nil {
				return err
			}
		default:
			// 26a-v: терминальный неисполненный статус (CANCELED/REJECTED/EXPIRED/FAILED/
			// DENIED_BY_BROKER/REJECTED_BY_EXCHANGE) — нет подтверждения → откат.
			if err := m.restoreRollback(ctx, d, "terminal_not_filled"); err != nil {
				return err
			}
		}
	}
	return nil
}

// tryRestoreFromLocalOrder восстанавливает draft в open по ЛОКАЛЬНОЙ заявке позиции
// (finam_orders.position_id = draft.ID) с совпадающим направлением (26a-viii, корнер-кейс
// «заявка размещена и сохранена, но MarkOpen не успел обновить статус/open_order_id»). Возвращает
// true, если позиция восстановлена (загружена в m.open); false — если открывающей заявки нет.
func (m *Manager) tryRestoreFromLocalOrder(ctx context.Context, d *store.FinamPosition) (bool, error) {
	orders, err := m.localOrders.GetOrdersByPositionID(ctx, d.ID)
	if err != nil {
		m.escalate(true, errors.Wrapf(err, "failed to read local orders for position %s", d.ID))
		return false, err
	}
	for _, o := range orders {
		if o.Side != d.Side {
			continue // сверка направления (26a-viii): только открывающая заявка той же стороны
		}
		openedAt := time.Now().UTC()
		if o.TransactAt != nil {
			openedAt = o.TransactAt.UTC()
		}
		if err := m.positions.MarkOpen(ctx, d.ID, o.OrderID, openedAt); err != nil {
			m.escalate(true, errors.Wrapf(err, "failed to open restored position %s from local order", d.ID))
			return false, err
		}
		p := *d
		p.Status = store.PositionStatusOpen
		p.OpenOrderID = &o.OrderID
		p.OpenedAt = openedAt
		m.mu.Lock()
		m.open[p.Symbol] = &p
		m.mu.Unlock()
		m.logger.Info("draft restored to open (local persisted order)",
			zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
			zap.String("symbol", p.Symbol), zap.String("position_id", d.ID),
			zap.String("order_id", o.OrderID), zap.String("status", store.PositionStatusOpen))
		return true, nil
	}
	return false, nil
}

// restoreOpen переводит draft → open с opened_at из брокерской метки и загружает в память m.open.
func (m *Manager) restoreOpen(ctx context.Context, d *store.FinamPosition, o BrokerOrder) error {
	openedAt := o.TransactAt
	if openedAt.IsZero() {
		openedAt = o.AcceptAt
	}
	if openedAt.IsZero() {
		openedAt = time.Now().UTC()
	}
	if err := m.positions.MarkOpen(ctx, d.ID, o.ID, openedAt); err != nil {
		m.escalate(true, errors.Wrapf(err, "failed to open restored position %s", d.ID))
		return err
	}
	p := *d
	p.Status = store.PositionStatusOpen
	p.OpenOrderID = &o.ID
	p.OpenedAt = openedAt
	m.mu.Lock()
	m.open[p.Symbol] = &p
	m.mu.Unlock()
	m.logger.Info("draft restored to open (broker filled)",
		zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", d.ID),
		zap.String("order_id", o.ID), zap.String("status", store.PositionStatusOpen))
	return nil
}

// restorePending переводит draft → pending (активная неисполненная заявка, 26g) и загружает
// в память m.pendingPos — стратегия не открывает новую позицию по этому символу.
func (m *Manager) restorePending(ctx context.Context, d *store.FinamPosition, o BrokerOrder) error {
	if err := m.positions.MarkPending(ctx, d.ID, o.ID); err != nil {
		m.escalate(true, errors.Wrapf(err, "failed to mark restored position %s pending", d.ID))
		return err
	}
	p := *d
	p.Status = store.PositionStatusPending
	p.OpenOrderID = &o.ID
	m.mu.Lock()
	m.pendingPos[p.Symbol] = &p
	m.mu.Unlock()
	m.logger.Warn("draft restored to pending (open order active)",
		zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
		zap.String("symbol", p.Symbol), zap.String("position_id", d.ID),
		zap.String("order_id", o.ID), zap.String("status", store.PositionStatusPending))
	return nil
}

// restoreRollback переводит draft → failed (restart_aborted): нет брокерского подтверждения (26a-v/vi).
func (m *Manager) restoreRollback(ctx context.Context, d *store.FinamPosition, reason string) error {
	if err := m.positions.MarkFailed(ctx, d.ID, "restart_aborted"); err != nil {
		m.escalate(true, errors.Wrapf(err, "failed to rollback stuck draft position %s", d.ID))
		return err
	}
	m.logger.Warn("stuck draft rolled back on restart",
		zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
		zap.String("symbol", d.Symbol), zap.String("position_id", d.ID),
		zap.String("reason", reason))
	return nil
}

// parseComment разбирает метку заявки robotID:positionID:side (12g). Возвращает robotID и
// positionID; ok=false, если формат не совпадает.
func parseComment(comment string) (robotID, positionID string, ok bool) {
	parts := strings.Split(comment, ":")
	if len(parts) != 3 {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// brokerOutcome — исход классификации брокерской заявки при восстановлении (26a-iii..v).
type brokerOutcome int

const (
	brokerTerminal brokerOutcome = iota // терминальный неисполненный / неклассифицируемый → откат
	brokerFilled                        // FILLED/EXECUTED → open
	brokerActive                        // NEW/PARTIALLY_FILLED → pending
)

// classifyOrder разбивает статус заявки на исход восстановления. FILLED/EXECUTED трактуются
// РАВНОЗНАЧНО как «исполнено» (МИНОР-3, решение заказчика); NEW/PARTIALLY_FILLED — активная
// неисполненная; прочие (терминальные неисполненные: CANCELED/REJECTED/EXPIRED/FAILED/
// DENIED_BY_BROKER/REJECTED_BY_EXCHANGE и т.п.) — «нет подтверждения».
func classifyOrder(s orders.OrderStatus) brokerOutcome {
	switch s {
	case orders.OrderStatus_ORDER_STATUS_FILLED, orders.OrderStatus_ORDER_STATUS_EXECUTED:
		return brokerFilled
	case orders.OrderStatus_ORDER_STATUS_NEW, orders.OrderStatus_ORDER_STATUS_PARTIALLY_FILLED:
		return brokerActive
	default:
		return brokerTerminal
	}
}

// GetPosition возвращает позицию symbol (треб. 8/26g, AC-RACE.4): открытую (m.open) ИЛИ
// восстановленную pending-позицию (m.pendingPos, не-nil — блокирует открытие). Для
// draft/отсутствия — nil (не-открытую, решение [E]). Только чтение памяти, без сети/БД.
func (m *Manager) GetPosition(symbol string) *store.FinamPosition {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p := m.open[symbol]; p != nil {
		cp := *p
		return &cp
	}
	if p := m.pendingPos[symbol]; p != nil {
		cp := *p
		return &cp
	}
	return nil
}

// handleStrategySignal — вход подписки strategy.signal (треб. 8, V-20).
func (m *Manager) handleStrategySignal(ctx context.Context, ev events.Event) error {
	sig, ok := ev.(*events.StrategySignal)
	if !ok {
		return nil
	}
	m.onStrategySignal(ctx, sig)
	return nil
}

// onStrategySignal обрабатывает намерение стратегии; публикует ExecutionRequest для открытия
// или закрытия. Отклонения (in_flight / duplicate_open / no_position) фиксируются счётчиком.
func (m *Manager) onStrategySignal(ctx context.Context, sig *events.StrategySignal) error {
	if !m.isStarted() {
		return nil
	}

	switch sig.Intent {
	case events.IntentOpen:
		return m.onOpenSignal(ctx, sig)
	case events.IntentClose:
		return m.onCloseSignal(ctx, sig)
	default:
		m.mu.Lock()
		m.metrics.SignalRejected(sig.Symbol, "unknown_intent")
		m.mu.Unlock()
		m.logger.Warn("unknown signal intent rejected",
			zap.Int("intent", int(sig.Intent)), zap.String("symbol", sig.Symbol))
		return nil
	}
}

// onOpenSignal реализует открытие (V-20, треб. 10/12c): (1) короткий Lock — гейты + pending до
// публикаций; (2) вне лока CreatePosition(draft); (3) короткий Lock — связка positionID;
// (4) вне лока Publish(execution.request).
func (m *Manager) onOpenSignal(ctx context.Context, sig *events.StrategySignal) error {
	symbol := sig.Symbol

	// (1) Короткий Lock: проверка гейтов и постановка pending ДО публикаций (AC-RACE.8).
	m.mu.Lock()
	if _, inFlight := m.pending[symbol]; inFlight {
		m.metrics.SignalRejected(symbol, "in_flight")
		m.mu.Unlock()
		m.logger.Debug("open signal rejected: in-flight", zap.String("symbol", symbol))
		return nil
	}
	if _, open := m.open[symbol]; open {
		m.metrics.SignalRejected(symbol, "duplicate_open")
		m.mu.Unlock()
		m.logger.Debug("open signal rejected: already open", zap.String("symbol", symbol))
		return nil
	}
	// 26g: восстановленная pending-позиция (активная неисполненная заявка) блокирует новое
	// открытие — робот не выставляет вторую открывающую заявку по восстановленному символу.
	if _, pending := m.pendingPos[symbol]; pending {
		m.metrics.SignalRejected(symbol, "open_pending")
		m.mu.Unlock()
		m.logger.Debug("open signal rejected: pending open order", zap.String("symbol", symbol))
		return nil
	}
	m.pending[symbol] = pendingEntry{requestID: sig.RequestID, intent: events.IntentOpen, side: sig.Side}
	m.mu.Unlock()

	// (2) Вне лока — создание draft-позиции в БД (до размещения заявки, AC-HAPPY.2).
	draft := &store.FinamPosition{
		RobotID:  m.robotID,
		RunID:    &m.runID,
		Symbol:   symbol,
		Side:     sideString(sig.Side),
		Status:   store.PositionStatusDraft,
		Exchange: m.exchange,
	}
	if err := m.positions.CreatePosition(ctx, draft); err != nil {
		// Снять pending (сигнал не ушёл в исполнение) и эскалировать критично: слой данных
		// отказал, позиция не зафиксирована (AC-ERR.3) — движок остановит робота.
		m.mu.Lock()
		delete(m.pending, symbol)
		m.mu.Unlock()
		m.escalate(true, errors.Wrapf(err, "failed to create draft position for symbol %s", symbol))
		return nil
	}
	m.logger.Info("position creating",
		zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
		zap.String("request_id", sig.RequestID.String()),
		zap.String("symbol", symbol), zap.String("side", draft.Side),
		zap.String("position_id", draft.ID), zap.String("status", store.PositionStatusDraft))

	// (3) Короткий Lock: связать созданный positionID с pending (решение [D]).
	m.mu.Lock()
	if pe, ok := m.pending[symbol]; ok {
		pe.positionID = draft.ID
		m.pending[symbol] = pe
	}
	m.mu.Unlock()

	// (4) Вне лока — публикация запроса исполнения (синхронно дойдёт до Executor).
	// RequestID переносится из сигнала (A1): Executor вернёт его в ExecutionResult для корреляции.
	// PositionID = draft.ID: Executor проставит его в finam_orders при CreateOrder (атомарно).
	req := &events.ExecutionRequest{
		RequestID:  sig.RequestID,
		PositionID: draft.ID,
		RobotID:    m.robotID,
		RunID:      m.runID,
		Exchange:   m.exchange,
		Symbol:     symbol,
		Side:       sig.Side,
		Size:       sig.Size,
	}
	if err := m.bus.Publish(ctx, req); err != nil {
		m.escalate(true, errors.Wrapf(err, "failed to publish execution request for symbol %s", symbol))
		return nil
	}
	m.mu.Lock()
	m.metrics.SignalPublished(symbol)
	m.mu.Unlock()
	return nil
}

// onCloseSignal реализует закрытие: новый draft не создаётся (12c) — PM лишь ставит pending и
// публикует закрывающий ExecutionRequest; успех приведёт к ClosePosition существующей позиции.
func (m *Manager) onCloseSignal(ctx context.Context, sig *events.StrategySignal) error {
	symbol := sig.Symbol

	// (1) Короткий Lock: гейты + pending.
	m.mu.Lock()
	if _, inFlight := m.pending[symbol]; inFlight {
		m.metrics.SignalRejected(symbol, "in_flight")
		m.mu.Unlock()
		m.logger.Debug("close signal rejected: in-flight", zap.String("symbol", symbol))
		return nil
	}
	openPos, ok := m.open[symbol]
	if !ok {
		m.metrics.SignalRejected(symbol, "no_position")
		m.mu.Unlock()
		m.logger.Warn("close signal rejected: no open position", zap.String("symbol", symbol))
		return nil
	}
	m.pending[symbol] = pendingEntry{requestID: sig.RequestID, positionID: openPos.ID, intent: events.IntentClose}
	m.mu.Unlock()

	// (4/2) Вне лока — публикация закрывающего запроса (SQL для close нет: обновление при результате).
	// PositionID = openPos.ID: закрывающая заявка тоже создаётся уже связанной с позицией.
	req := &events.ExecutionRequest{
		RequestID:  sig.RequestID,
		PositionID: openPos.ID,
		RobotID:    m.robotID,
		RunID:      m.runID,
		Exchange:   m.exchange,
		Symbol:     symbol,
		Side:       sig.Side,
		Size:       sig.Size,
	}
	if err := m.bus.Publish(ctx, req); err != nil {
		m.escalate(true, errors.Wrapf(err, "failed to publish execution request (close) for symbol %s", symbol))
		return nil
	}
	m.mu.Lock()
	m.metrics.SignalPublished(symbol)
	m.mu.Unlock()
	return nil
}

// handleExecutionResult — вход подписки execution.result (треб. 12/12c/12d/12e).
func (m *Manager) handleExecutionResult(ctx context.Context, ev events.Event) error {
	res, ok := ev.(*events.ExecutionResult)
	if !ok {
		return nil
	}
	m.onExecutionResult(ctx, res)
	return nil
}

// onExecutionResult коррелирует результат по RequestID (A1, AC-RACE.2) и выполняет переход
// состояния. Отдельная короткая критическая секция (V-20): SQL-переходы — вне лока.
func (m *Manager) onExecutionResult(ctx context.Context, res *events.ExecutionResult) {
	if !m.isStarted() {
		return
	}

	// (1) Короткий Lock: сверка pending по RequestID (AC-RACE.2 — неизвестный игнорируется).
	m.mu.Lock()
	symbol, pe, found := m.findPending(res.RequestID)
	m.mu.Unlock()
	if !found {
		m.logger.Debug("execution result for unknown request id ignored",
			zap.String("request_id", res.RequestID.String()))
		return
	}

	switch pe.intent {
	case events.IntentOpen:
		m.applyOpenResult(ctx, res, symbol, pe)
	case events.IntentClose:
		m.applyCloseResult(ctx, res, symbol, pe)
	}
}

// applyOpenResult обрабатывает результат открытия: success → MarkOpen + связка ордера +
// перевод в память; failure → MarkFailed (AC-ERR.1).
func (m *Manager) applyOpenResult(ctx context.Context, res *events.ExecutionResult, symbol string, pe pendingEntry) {
	if !res.Success {
		if err := m.positions.MarkFailed(ctx, pe.positionID, reasonOrDef(res.Reason, "execution_failed")); err != nil {
			m.escalate(true, errors.Wrapf(err, "failed to mark position %s failed", pe.positionID))
		}
		m.mu.Lock()
		delete(m.pending, symbol)
		m.mu.Unlock()
		m.logger.Warn("position failed (open order rejected)",
			zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
			zap.String("position_id", pe.positionID), zap.String("symbol", symbol), zap.String("reason", res.Reason))
		return
	}

	// Успех: перевод draft → open (транзакционно с аудитом). Связывание открывающего ордера с
	// позицией выполняется Executor'ом при CreateOrder (из ExecutionRequest.PositionID) — PM тут
	// пост-хок связку НЕ делает.
	openedAt := time.Now().UTC()
	if err := m.positions.MarkOpen(ctx, pe.positionID, res.OrderID, openedAt); err != nil {
		m.escalate(true, errors.Wrapf(err, "failed to mark position %s open", pe.positionID))
		return
	}
	m.mu.Lock()
	m.open[symbol] = &store.FinamPosition{
		ID: pe.positionID, RobotID: m.robotID, RunID: &m.runID,
		Symbol: symbol, Side: sideString(pe.side), Status: store.PositionStatusOpen,
		OpenOrderID: &res.OrderID, OpenedAt: openedAt, Exchange: m.exchange,
	}
	delete(m.pending, symbol)
	m.mu.Unlock()
	m.logger.Info("position opened",
		zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
		zap.String("request_id", res.RequestID.String()),
		zap.String("position_id", pe.positionID), zap.String("symbol", symbol),
		zap.String("side", sideString(pe.side)), zap.String("order_id", res.OrderID),
		zap.String("status", store.PositionStatusOpen))
}

// applyCloseResult обрабатывает результат закрытия: success → ClosePosition существующей позиции;
// failure → только снятие pending (позиция остаётся открытой).
func (m *Manager) applyCloseResult(ctx context.Context, res *events.ExecutionResult, symbol string, pe pendingEntry) {
	if !res.Success {
		m.mu.Lock()
		delete(m.pending, symbol)
		m.mu.Unlock()
		m.logger.Warn("close order rejected, position stays open",
			zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
			zap.String("symbol", symbol), zap.String("reason", res.Reason))
		return
	}

	if err := m.positions.ClosePosition(ctx, pe.positionID, res.OrderID, time.Now().UTC(), nil, nil, nil); err != nil {
		m.escalate(true, errors.Wrapf(err, "failed to close position %s", pe.positionID))
		return
	}
	// Связывание закрывающего ордера с позицией — при CreateOrder в Executor'е (из
	// ExecutionRequest.PositionID), пост-хок SetPositionID здесь не выполняется.
	m.mu.Lock()
	delete(m.open, symbol)
	delete(m.pending, symbol)
	m.mu.Unlock()
	m.logger.Info("position closed",
		zap.String("robot_id", m.robotID), zap.String("run_id", m.runID),
		zap.String("request_id", res.RequestID.String()),
		zap.String("position_id", pe.positionID), zap.String("symbol", symbol),
		zap.String("order_id", res.OrderID), zap.String("status", store.PositionStatusClosed))
}

// findPending возвращает symbol и запись pending по requestID (неизвестный → not found).
func (m *Manager) findPending(requestID uuid.UUID) (string, pendingEntry, bool) {
	for s, e := range m.pending {
		if e.requestID == requestID {
			return s, e, true
		}
	}
	return "", pendingEntry{}, false
}

func (m *Manager) isStarted() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.started
}

// escalate обрабатывает фатальную ошибку: критическая — сразу (AC-ERR.3), некритичные — по
// достижении порога (AC-ERR.4); fatalOnce гарантирует ровно одну остановку робота.
func (m *Manager) escalate(critical bool, err error) {
	fields := []zap.Field{zap.Error(err)}
	if critical {
		fields = append(fields, zap.Bool("critical", true))
		m.logger.Error("CRITICAL position manager error", fields...)
		m.mu.Lock()
		fn := m.onFatal
		m.mu.Unlock()
		if fn != nil {
			m.fatalOnce.Do(func() { fn(err) })
		}
		return
	}
	m.logger.Error("position manager persistence error", fields...)
	m.mu.Lock()
	m.consecutiveF++
	n := m.consecutiveF
	fn := m.onFatal
	m.mu.Unlock()
	if n >= defaultFatalThreshold && fn != nil {
		m.fatalOnce.Do(func() { fn(err) })
	}
}

// sideString приводит v1.Side к строке хранения "BUY"/"SELL".
func sideString(s v1.Side) string {
	switch s {
	case v1.Side_SIDE_BUY:
		return "BUY"
	case v1.Side_SIDE_SELL:
		return "SELL"
	default:
		return "UNSPECIFIED"
	}
}

func reasonOrDef(reason, def string) string {
	if reason == "" {
		return def
	}
	return reason
}
