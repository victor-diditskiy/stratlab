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
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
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
type PositionBook struct {
	mu       sync.Mutex // защищает segments (короткая секция)
	segments map[string]*bookSegment

	positions   positionStore
	localOrders localOrders
	orders      ordersReader
	logger      *zap.Logger
}

// NewPositionBook создаёт позиционную книгу с общими (процессными) зависимостями. Один на процесс.
// localOrders — *store.OrderStore (локальные заявки позиции, корнер-кейс 26a-viii); orders —
// адаптер над OrderPlacer.GetOrders (V-17); logger необязателен. Шины нет: ядро книги не публикует
// (T-22) — размещением и применением результата занимается воркер робота (фасад).
func NewPositionBook(positions positionStore, localOrders localOrders, orders ordersReader, logger *zap.Logger) *PositionBook {
	return &PositionBook{
		positions:   positions,
		localOrders: localOrders,
		orders:      orders,
		logger:      logger,
		segments:    map[string]*bookSegment{},
	}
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
	book     *PositionBook
	robotID  string
	exchange string // per-робот (B5: сейчас константа процесса; по умолчанию "finam")
	runID    string // per-запуск: обновляет фасад при рестарте (треб. 17)

	segMu      sync.Mutex
	byPos      map[string]*store.FinamPosition
	bySymbol   map[string][]*store.FinamPosition
	pending    map[string]pendingEntry
	pendingPos map[string]*store.FinamPosition
	doors      map[string]int // задел на счётчик (invariant v1 сейчас гарантирует ≤1)
}

func newBookSegment(book *PositionBook, robotID string) *bookSegment {
	return &bookSegment{
		book:       book,
		robotID:    robotID,
		exchange:   "finam",
		byPos:      map[string]*store.FinamPosition{},
		bySymbol:   map[string][]*store.FinamPosition{},
		pending:    map[string]pendingEntry{},
		pendingPos: map[string]*store.FinamPosition{},
		doors:      map[string]int{},
	}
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

// heldOfLocked возвращает "живую" позицию сегмента по символу (open ИЛИ closing), t-27 треб. 8/
// AC-HAPPY.3: `closing` — persistent transient, движок/стратегия не открывают вторую на (robotID,symbol).
// draft/восстановленная-pending сюда не входят (обрабатываются отдельно). Вызывается при удерживаемом s.segMu.
func (s *bookSegment) heldOfLocked(symbol string) *store.FinamPosition {
	for _, p := range s.bySymbol[symbol] {
		if p.Status == store.PositionStatusOpen || p.Status == store.PositionStatusClosing {
			cp := *p
			return &cp
		}
	}
	return nil
}

// HandleStrategySignal обрабатывает намерение стратегии (вызывает воркер робота из одиночной
// горутины, T-22). Результат — ГОТОВЫЙ ExecutionRequest (если сигнал принят в исполнение) +
// SignalOutcome (метрики фасада) + error (критический сбой персиста draft → эскалация, AC-ERR.8).
// В отличие от V-21, сегмент НЕ публикует execution.request: размещением занимается воркер (зовёт
// Executor inline), сегмент лишь готовит request/draft (треб. 4/Q6).
func (s *bookSegment) HandleStrategySignal(ctx context.Context, sig *events.StrategySignal) (*events.ExecutionRequest, SignalOutcome, error) {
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

	// (1) Короткий Lock: гейты + постановка pending ДО возврата request (AC-RACE.8).
	s.segMu.Lock()
	if _, inFlight := s.pending[symbol]; inFlight {
		s.segMu.Unlock()
		s.book.logger.Debug("open signal rejected: in-flight",
			zap.String("robot_id", s.robotID), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "in_flight", Symbol: symbol}, nil
	}
	// t-27 треб. 9/AC-EDGE.6: гейт на held (open | closing | pending) — `closing` тоже блокирует
	// новый open (иначе двойной open за время незавершённого близ).
	if s.heldOfLocked(symbol) != nil {
		s.segMu.Unlock()
		s.book.logger.Debug("open signal rejected: already held",
			zap.String("robot_id", s.robotID), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "duplicate_open", Symbol: symbol}, nil
	}
	// 26g: восстановленная pending-позиция блокирует новое открытие.
	if _, pending := s.pendingPos[symbol]; pending {
		s.segMu.Unlock()
		s.book.logger.Debug("open signal rejected: pending open order",
			zap.String("robot_id", s.robotID), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "open_pending", Symbol: symbol}, nil
	}
	s.pending[symbol] = pendingEntry{requestID: sig.RequestID, intent: events.IntentOpen, side: sig.Side}
	s.segMu.Unlock()

	// (2) Вне лока — создание draft-позиции в БД (до размещения, AC-HAPPY.2).
	draft := &store.FinamPosition{
		RobotID:  s.robotID,
		RunID:    &s.runID,
		Symbol:   symbol,
		Side:     sideString(sig.Side),
		Status:   store.PositionStatusDraft,
		Exchange: s.exchange,
	}
	if err := s.book.positions.CreatePosition(ctx, draft); err != nil {
		// Снять pending и вернуть критическую ошибку (слой данных отказал, AC-ERR.2).
		s.segMu.Lock()
		delete(s.pending, symbol)
		s.segMu.Unlock()
		return nil, SignalOutcome{Symbol: symbol}, errors.Wrapf(err, "failed to create draft position for symbol %s", symbol)
	}
	s.book.logger.Info("position creating",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("request_id", sig.RequestID.String()),
		zap.String("symbol", symbol), zap.String("side", draft.Side),
		zap.String("position_id", draft.ID), zap.String("status", store.PositionStatusDraft))

	// (3) Короткий Lock: связать созданный positionID с pending (решение [D]).
	s.segMu.Lock()
	if pe, ok := s.pending[symbol]; ok {
		pe.positionID = draft.ID
		s.pending[symbol] = pe
	}
	s.segMu.Unlock()

	// (4) Возврат готового request воркеру. RequestID из сигнала (A1); PositionID = draft.ID
	// связывает ордер с позицией при CreateOrder (12b). Размещение выполнит воркер через Executor.
	req := &events.ExecutionRequest{
		RequestID:  sig.RequestID,
		PositionID: draft.ID,
		RobotID:    s.robotID,
		RunID:      s.runID,
		Exchange:   s.exchange,
		Symbol:     symbol,
		Side:       sig.Side,
		Size:       sig.Size,
	}
	return req, SignalOutcome{Published: true, Symbol: symbol}, nil
}

// onCloseSignal — закрытие (t-27 треб. 6/10/12c): не создаёт новый draft; ставит pending, переводит
// позицию open → closing в БД ДО размещения близ-ордера (персистентный transient, AC-HAPPY.1) и возвращает
// закрывающий ExecutionRequest воркеру (размещение — Executor inline). Валидирует PositionID сигнала
// против текущей ОТКРЫТОЙ позиции (только open пере-close-абельна штатным путём; N5, AC-EDGE.4):
// при отсутствии/несовпадении — детерминированный reject. Сбой MarkClosing → снятие pending и
// критическая ошибка, близ не размещается (AC-EDGE.7).
func (s *bookSegment) onCloseSignal(ctx context.Context, sig *events.StrategySignal) (*events.ExecutionRequest, SignalOutcome, error) {
	symbol := sig.Symbol

	// (1) Короткий Lock: гейты + pending + валидация PositionID (N5).
	s.segMu.Lock()
	if _, inFlight := s.pending[symbol]; inFlight {
		s.segMu.Unlock()
		s.book.logger.Debug("close signal rejected: in-flight",
			zap.String("robot_id", s.robotID), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "in_flight", Symbol: symbol}, nil
	}
	openPos := s.openOfLocked(symbol)
	if openPos == nil {
		s.segMu.Unlock()
		s.book.logger.Warn("close signal rejected: no open position",
			zap.String("robot_id", s.robotID), zap.String("symbol", symbol))
		return nil, SignalOutcome{Rejected: true, Reason: "no_position", Symbol: symbol}, nil
	}
	// N5/AC-EDGE.4: PositionID сигнала обязан совпасть с текущей открытой позицией робота.
	if sig.PositionID == "" || sig.PositionID != openPos.ID {
		s.segMu.Unlock()
		s.book.logger.Warn("close signal rejected: position id mismatch",
			zap.String("robot_id", s.robotID), zap.String("symbol", symbol),
			zap.String("got", sig.PositionID), zap.String("want", openPos.ID))
		return nil, SignalOutcome{Rejected: true, Reason: "no_position", Symbol: symbol}, nil
	}
	s.pending[symbol] = pendingEntry{requestID: sig.RequestID, positionID: openPos.ID, intent: events.IntentClose}
	s.segMu.Unlock()

	// (2) Вне лока — перевод open → closing в БД ДО размещения близ-ордера (t-27 треб. 6, AC-HAPPY.1).
	// closeOrderID на этом этапе пуст (биржевой id появится только после размещения воркером).
	if err := s.book.positions.MarkClosing(ctx, openPos.ID, "", time.Now().UTC()); err != nil {
		// Rollback pending и критическая ошибка (слой данных отказал): близ НЕ размещаем (П4/AC-EDGE.7).
		s.segMu.Lock()
		delete(s.pending, symbol)
		s.segMu.Unlock()
		return nil, SignalOutcome{Symbol: symbol}, errors.Wrapf(err, "failed to mark position %s closing", openPos.ID)
	}

	// (3) Короткий Lock: обновить снапшот на closing (byPos/bySymbol), чтобы GetPosition отражал held-closing.
	s.segMu.Lock()
	if in := s.byPos[openPos.ID]; in != nil {
		in.Status = store.PositionStatusClosing
	}
	s.segMu.Unlock()
	s.book.logger.Info("position closing",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("request_id", sig.RequestID.String()),
		zap.String("position_id", openPos.ID), zap.String("symbol", symbol),
		zap.String("side", sideString(sig.Side)), zap.String("status", store.PositionStatusClosing))

	// (4) Возврат закрывающего request воркеру (размещение — Executor inline; обновление при результате).
	req := &events.ExecutionRequest{
		RequestID:  sig.RequestID,
		PositionID: openPos.ID,
		RobotID:    s.robotID,
		RunID:      s.runID,
		Exchange:   s.exchange,
		Symbol:     symbol,
		Side:       sig.Side,
		Size:       sig.Size,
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
	s.segMu.Lock()
	symbol, pe, found := s.findPending(res.RequestID)
	s.segMu.Unlock()
	if !found {
		s.book.logger.Debug("execution result for unknown request id ignored",
			zap.String("robot_id", s.robotID), zap.String("request_id", res.RequestID.String()))
		return nil
	}
	switch pe.intent {
	case events.IntentOpen:
		return s.applyOpenResult(ctx, res, symbol, pe)
	case events.IntentClose:
		return s.applyCloseResult(ctx, res, symbol, pe)
	}
	return nil
}

// applyOpenResult — результат открытия (V-20): success → MarkOpen + перевод позиции в канон сегмента
// (byPos/bySymbol); failure → MarkFailed и снятие pending (AC-ERR.4).
func (s *bookSegment) applyOpenResult(ctx context.Context, res *events.ExecutionResult, symbol string, pe pendingEntry) error {
	if !res.Success {
		if err := s.book.positions.MarkFailed(ctx, pe.positionID, reasonOrDef(res.Reason, "execution_failed")); err != nil {
			return errors.Wrapf(err, "failed to mark position %s failed", pe.positionID)
		}
		s.segMu.Lock()
		delete(s.pending, symbol)
		s.segMu.Unlock()
		s.book.logger.Warn("position failed (open order rejected)",
			zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
			zap.String("position_id", pe.positionID), zap.String("symbol", symbol), zap.String("reason", res.Reason))
		return nil
	}

	// Успех: draft → open (транзакционно). Связывание открывающего ордера — Executor при CreateOrder.
	// Сначала MarkOpen проставляет в БД статус/open_order_id/opened_at, затем читаем позицию обратно
	// как источник истины (не пересоздавая структуру в памяти) и кладём в канон сегмента.
	openedAt := time.Now().UTC()
	if err := s.book.positions.MarkOpen(ctx, pe.positionID, res.OrderID, openedAt); err != nil {
		return errors.Wrapf(err, "failed to mark position %s open", pe.positionID)
	}
	p, err := s.book.positions.GetPositionByID(ctx, pe.positionID)
	if err != nil {
		return errors.Wrapf(err, "failed to read position %s after open", pe.positionID)
	}
	if p == nil {
		return errors.Errorf("open result for unknown position %s", pe.positionID)
	}
	s.segMu.Lock()
	// Защита инварианта v1 (≤1 открытая на (robotID,symbol)): на всякий случай очищаем прежнюю
	// открытую по символу из канона, если она была (не должно при рабочем pending-гейте).
	if old := s.byPos[pe.positionID]; old != nil {
		s.bySymbol[symbol] = removeByID(s.bySymbol[symbol], pe.positionID)
	}
	s.byPos[p.ID] = p
	s.bySymbol[symbol] = append(s.bySymbol[symbol], p)
	delete(s.pending, symbol)
	s.segMu.Unlock()
	s.book.logger.Info("position opened",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("request_id", res.RequestID.String()),
		zap.String("position_id", pe.positionID), zap.String("symbol", symbol),
		zap.String("side", sideString(pe.side)), zap.String("order_id", res.OrderID),
		zap.String("status", store.PositionStatusOpen))
	return nil
}

// applyCloseResult — результат закрытия (t-27 треб. 7): success → ClosePosition (closing→closed) +
// удаление из канона; failure → RevertClosing (closing→open, позиция остаётся открытой). Сбой персиста
// перехода — критическая ошибка наверх (AC-ERR.4), pending снимать нельзя до успешного персиста.
func (s *bookSegment) applyCloseResult(ctx context.Context, res *events.ExecutionResult, symbol string, pe pendingEntry) error {
	if !res.Success {
		// Неуспех: closing → open (RevertClosing), позиция остаётся открытой (AC-HAPPY.6). close_order_id
		// очищается в БД (Q5); в памяти — тоже.
		if err := s.book.positions.RevertClosing(ctx, pe.positionID); err != nil {
			return errors.Wrapf(err, "failed to revert position %s to open", pe.positionID)
		}
		s.segMu.Lock()
		if in := s.byPos[pe.positionID]; in != nil {
			in.Status = store.PositionStatusOpen
			in.CloseOrderID = nil
		}
		delete(s.pending, symbol)
		s.segMu.Unlock()
		s.book.logger.Warn("close order rejected, position reverted to open",
			zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
			zap.String("position_id", pe.positionID), zap.String("symbol", symbol), zap.String("reason", res.Reason))
		return nil
	}

	if err := s.book.positions.ClosePosition(ctx, pe.positionID, res.OrderID, time.Now().UTC(), nil, nil, nil); err != nil {
		return errors.Wrapf(err, "failed to close position %s", pe.positionID)
	}
	s.segMu.Lock()
	delete(s.byPos, pe.positionID)
	s.bySymbol[symbol] = removeByID(s.bySymbol[symbol], pe.positionID)
	delete(s.pending, symbol)
	s.segMu.Unlock()
	s.book.logger.Info("position closed",
		zap.String("robot_id", s.robotID), zap.String("run_id", s.runID),
		zap.String("request_id", res.RequestID.String()),
		zap.String("position_id", pe.positionID), zap.String("symbol", symbol),
		zap.String("order_id", res.OrderID), zap.String("status", store.PositionStatusClosed))
	return nil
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

// addOpen атомарно добавляет открытую позицию в канон сегмента (byPos + bySymbol) и снимает
// восстановленную pending по символу. Используется восстановлением (restoreOpen) — там pending
// отсутствует, вечерняя секция чиста. Дедуп по positionID (AC-EDGE.16): повторный Restore того же
// снимка (рестарт робота в переживающий сегмент) не задваивает позицию в bySymbol — идемпотентен.
func (s *bookSegment) addOpen(p *store.FinamPosition) {
	s.segMu.Lock()
	defer s.segMu.Unlock()
	if _, ok := s.byPos[p.ID]; ok {
		return
	}
	s.byPos[p.ID] = p
	s.bySymbol[p.Symbol] = append(s.bySymbol[p.Symbol], p)
	delete(s.pendingPos, p.Symbol)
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
