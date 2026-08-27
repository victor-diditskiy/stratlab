package engine

import (
	"context"
	"fmt"
	"sync"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// RobotEventSink — приёмник событий стратегии, транслирующий их в БД (R3).
// Движок пробрасывает его стратегии как PositionEventEmitter.
type RobotEventSink interface {
	PositionEventEmitter
}

// positionWriter — узкий интерфейс персистентности позиций, используемый sink'ом.
// Реализуется *store.PositionStore; выделен для юнит-тестирования критического пути
// (сбой записи позиции) без реальной БД.
type positionWriter interface {
	CreatePosition(ctx context.Context, p *store.FinamPosition) error
	ClosePosition(ctx context.Context, id string, closeOrderID string, closedAt time.Time,
		closePrice, commission, pnl *decimal.Decimal) error
	GetOpenPositionsByRobot(ctx context.Context, robotID string) ([]*store.FinamPosition, error)
}

// orderWriter — узкий интерфейс персистентности ордеров, используемый sink'ом.
// Реализуется *store.OrderStore.
type orderWriter interface {
	CreateOrder(ctx context.Context, o *store.FinamOrder) (bool, error)
	SetPositionID(ctx context.Context, orderID, positionID string) error
}

// StoreEventSink — реализация RobotEventSink поверх store (R3).
// Пишет ордера и позиции робота в finam_orders/finam_positions под известными robot/run.
// Ошибка сохранения ПОЗИЦИИ (источник истины при восстановлении после рестарта) считается
// критической (AC-ERR.3): брокер уже исполнил сделку, а в БД она не зафиксирована — sink
// немедленно останавливает робота через onFatal. Ошибки ордеров некритичны (идемпотентны,
// не источник истины рестарта) и эскалируются порогово.
type StoreEventSink struct {
	positions positionWriter
	orders    orderWriter
	robotID   string
	runID     *string
	exchange  string
	logger    *zap.Logger

	mu        sync.Mutex
	openPosID map[string]string // symbol -> id открытой позиции (для связывания закрывающего ордера)

	// Пороговая эскалация НЕКРИТИЧЕСКИХ ошибок персистентности (ордеров/связывания): одиночные
	// ошибки БД логируются, но при failureThreshold последовательных сбоях вызывается onFatal —
	// движок останавливает робота (статус error). Критические ошибки (позиция) идут сразу (см. critical).
	failureThreshold    int
	consecutiveFailures int
	onFatal             func(error)
	fatalOnce           sync.Once
}

// NewStoreEventSink создаёт StoreEventSink. exchange по умолчанию "finam", logger необязателен.
func NewStoreEventSink(st *store.Store, robotID string, runID *string, exchange string, logger *zap.Logger) *StoreEventSink {
	if exchange == "" {
		exchange = "finam"
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &StoreEventSink{
		positions:        st.Positions,
		orders:           st.Orders,
		robotID:          robotID,
		runID:            runID,
		exchange:         exchange,
		logger:           logger,
		openPosID:        map[string]string{},
		failureThreshold: defaultSinkErrorThreshold,
	}
}

func (s *StoreEventSink) logErr(what string, err error, fields ...zap.Field) {
	s.logger.Error(what, append([]zap.Field{zap.Error(err)}, fields...)...)
}

// SetFailureHandler задаёт обработчик фатальной остановки. Вызывается один раз при
// превышении порога последовательных НЕКРИТИЧЕСКИХ ошибок персистентности, а также сразу
// при критической ошибке сохранения позиции (движок внедряет его при Setup).
func (s *StoreEventSink) SetFailureHandler(fn func(error)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onFatal = fn
}

// failure фиксирует НЕКРИТИЧЕСКУЮ ошибку персистентности (ордер/связывание): логирует,
// инкрементирует счётчик последовательных сбоев и при достижении порога вызывает onFatal один раз.
func (s *StoreEventSink) failure(what string, err error, fields ...zap.Field) {
	s.mu.Lock()
	s.consecutiveFailures++
	n := s.consecutiveFailures
	onFatal := s.onFatal
	s.mu.Unlock()

	s.logErr(what, err, fields...)
	if n >= s.failureThreshold && onFatal != nil {
		escalated := fmt.Errorf("persistence failed %d consecutive times (%s): %w", n, what, err)
		s.fatalOnce.Do(func() { onFatal(escalated) })
	}
}

// critical фиксирует ФАТАЛЬНУЮ ошибку персистентности ПОЗИЦИИ (открытие/закрытие) и немедленно
// вызывает onFatal — движок останавливает робота (статус error), не дожидаясь порога. Необходимо
// потому, что брокер уже исполнил сделку, а в БД позиция не зафиксирована (источник истины
// рестарта): продолжение торговли с рассинхронизированным состоянием на перезапуске ведёт к
// повторному открытию закрытой/уже существующей позиции (риск двойной позиции) — AC-ERR.3.
// fatalOnce гарантирует ровно одну остановку, какой бы путь (critical/порог) ни сработал первым.
func (s *StoreEventSink) critical(what string, err error, fields ...zap.Field) {
	fields = append(fields, zap.Bool("critical", true))
	s.logErr(what, err, fields...)
	if s.onFatal != nil {
		fatal := fmt.Errorf("CRITICAL persistence %s: %w", what, err)
		s.fatalOnce.Do(func() { s.onFatal(fatal) })
	}
}

// success сбрасывает счётчик последовательных сбоев при успешной персистентности.
func (s *StoreEventSink) success() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.consecutiveFailures = 0
}

// OnOrderPlaced идемпотентно сохраняет ордер (R3.3, AC-EDGE.5, AC-EDGE.3).
func (s *StoreEventSink) OnOrderPlaced(ctx context.Context, ev OrderPlacedEvent) {
	orderID := orderIDOf(ev.State)
	if orderID == "" {
		s.logErr("order event without order id: skipped", errors.New("empty order id"))
		return
	}

	transactAt := tsToTimePtr(ev.State.TransactAt)
	status := ev.State.Status.String()
	qty := gdecToInt64(ev.Order.Quantity)
	filled := gdecToInt64(ev.State.ExecutedQuantity)

	// Связываем ордер с текущей открытой позицией (для закрывающего ордера). Память — быстрый
	// путь; при миссе берём открытую позицию из БД (восстановленная после рестарта позиция).
	o := &store.FinamOrder{
		OrderID:        orderID,
		RobotID:        &s.robotID,
		RunID:          s.runID,
		Side:           sideString(ev.Order.Side),
		Symbol:         ev.Symbol,
		Status:         &status,
		Quantity:       qty,
		FilledQuantity: filled,
		TransactAt:     transactAt,
	}
	if pos, err := s.resolveOpenPosition(ctx, ev.Symbol); err != nil {
		s.failure("failed to resolve open position for order, linking skipped", err, zap.String("symbol", ev.Symbol))
	} else if pos != nil {
		o.PositionID = &pos.ID
	}
	if _, err := s.orders.CreateOrder(ctx, o); err != nil {
		s.failure("failed to persist order, ignoring (consistency preserved)", err, zap.String("order_id", orderID))
	} else {
		s.success()
	}
}

// OnPositionOpened создаёт открытую позицию и связывает с ней открывающий ордер (R3.1, AC-HAPPY.7).
func (s *StoreEventSink) OnPositionOpened(ctx context.Context, ev PositionOpenedEvent) {
	orderID := orderIDOf(ev.State)
	if orderID == "" {
		s.logErr("position-opened event without order id: skipped", errors.New("empty order id"))
		return
	}

	pos := &store.FinamPosition{
		RobotID:     s.robotID,
		RunID:       s.runID,
		Symbol:      ev.Symbol,
		Side:        sideString(ev.Side),
		IsOpen:      true,
		OpenedAt:    tsToTime(ev.State.TransactAt),
		OpenOrderID: &orderID,
		OpenPrice:   gdecToDecimal(ev.Order.LimitPrice), // на реальном пути может быть NULL
		Exchange:    s.exchange,
	}
	if err := s.positions.CreatePosition(ctx, pos); err != nil {
		s.critical("failed to persist open position", err, zap.String("symbol", ev.Symbol))
		return
	}
	s.success()
	s.mu.Lock()
	s.openPosID[ev.Symbol] = pos.ID
	s.mu.Unlock()

	// Связываем уже сохранённый открывающий ордер с созданной позицией.
	if err := s.orders.SetPositionID(ctx, orderID, pos.ID); err != nil {
		s.failure("failed to link open order with position", err, zap.String("order_id", orderID))
	} else {
		s.success()
	}
}

// OnPositionClosed закрывает позицию и связывает с ней закрывающий ордер (R3.2, AC-HAPPY.8).
func (s *StoreEventSink) OnPositionClosed(ctx context.Context, ev PositionClosedEvent) {
	posID := s.takeOpenPosition(ev.Symbol)
	if posID == "" {
		// Фолбэк: восстановленная после рестарта позиция отсутствует в памяти — берём её из
		// БД (источник истины), чтобы закрытие реально применилось (см. resolveOpenPosition).
		pos, err := s.resolveOpenPosition(ctx, ev.Symbol)
		if err != nil {
			s.failure("failed to resolve open position for close, skipped", err, zap.String("symbol", ev.Symbol))
			return
		}
		if pos == nil {
			s.logErr("close event without open position in DB: skipped", errors.Errorf("symbol %s", ev.Symbol))
			return
		}
		posID = pos.ID
	}

	closeOrderID := orderIDOf(ev.State)
	if err := s.positions.ClosePosition(ctx, posID, closeOrderID, tsToTime(ev.State.TransactAt), gdecToDecimal(ev.Order.LimitPrice), nil, nil); err != nil {
		s.critical("failed to persist closed position", err, zap.String("position_id", posID))
		return
	}
	s.success()
	if closeOrderID != "" {
		if err := s.orders.SetPositionID(ctx, closeOrderID, posID); err != nil {
			s.failure("failed to link close order with position", err, zap.String("order_id", closeOrderID))
		} else {
			s.success()
		}
	}
}

func (s *StoreEventSink) openPositionID(symbol string) *string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id, ok := s.openPosID[symbol]; ok {
		return &id
	}
	return nil
}

// resolveOpenPosition возвращает текущую открытую позицию для symbol.
// Быстрый путь — встроенная память; при миссе — открытая позиция робота из БД (источник
// истины), что покрывает позиции, восстановленные после рестарта и не прошедшие OnPositionOpened.
// Результат БД-фолбэка НЕ кэшируется в openPosID: позиция может быть закрыта в другой ветке.
func (s *StoreEventSink) resolveOpenPosition(ctx context.Context, symbol string) (*store.FinamPosition, error) {
	if id := s.openPositionID(symbol); id != nil {
		return &store.FinamPosition{ID: *id, Symbol: symbol}, nil
	}

	open, err := s.positions.GetOpenPositionsByRobot(ctx, s.robotID)
	if err != nil {
		return nil, err
	}
	for _, p := range open {
		if p.Symbol == symbol && p.IsOpen {
			return p, nil
		}
	}
	return nil, nil
}

func (s *StoreEventSink) takeOpenPosition(symbol string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.openPosID[symbol]
	delete(s.openPosID, symbol)
	return id
}

// orderIDOf возвращает биржевой id ордера из состояния (ключ идемпотентности).
func orderIDOf(state *orders.OrderState) string {
	if state == nil {
		return ""
	}
	if state.OrderId != "" {
		return state.OrderId
	}
	return state.ExecId
}

// sideString приводит v1.Side к хранимой форме "BUY"/"SELL" (прочее — "UNSPECIFIED").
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

// tsToTime конвертирует proto-timestamp во время UTC (nil → zero time).
func tsToTime(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime().UTC()
}

// tsToTimePtr — как tsToTime, но возвращает *time.Time (nil при отсутствии времени).
func tsToTimePtr(ts *timestamppb.Timestamp) *time.Time {
	if ts == nil {
		return nil
	}
	t := ts.AsTime().UTC()
	return &t
}

// gdecToInt64 конвертирует google-type decimal (строка value) в int64 (ДЕС.часть отбрасывается).
func gdecToInt64(d *decimalpb.Decimal) int64 {
	if d == nil || d.Value == "" {
		return 0
	}
	dec, err := decimal.NewFromString(d.Value)
	if err != nil {
		return 0
	}
	return dec.IntPart()
}

// gdecToDecimal конвертирует google-type decimal в *shopspring.Decimal (nil при пустом/NULL).
func gdecToDecimal(d *decimalpb.Decimal) *decimal.Decimal {
	if d == nil || d.Value == "" {
		return nil
	}
	dec, err := decimal.NewFromString(d.Value)
	if err != nil {
		return nil
	}
	return &dec
}
