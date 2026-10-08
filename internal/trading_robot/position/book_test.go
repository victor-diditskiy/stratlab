package position

import (
	"context"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/risk_management"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// newTestBook собирает книгу с сегментом робота robot-1 и фейками store/localOrders/orders.
// В T-22 книга не держит шину (T-22: сегмент отдаёт request воркеру, а не публикует).
func newTestBook() (*bookSegment, *fakePositions) {
	positions := newFakePositions()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	book.SetTradeStore(newFakeTrades())
	seg := book.Segment("robot-1")
	seg.SetRunID("run-1")
	return seg, positions
}

// newTestBookFull собирает книгу с конкретными фейками и трейд-лентой (для restore/apply-тестов).
func newTestBookFull(positions *fakePositions, lo *fakeLocalOrders, fo *fakeOrders) *bookSegment {
	book := NewPositionBook("account-1", positions, lo, fo, testRisk(), nil, zap.NewNop())
	book.SetTradeStore(newFakeTrades())
	seg := book.Segment("robot-1")
	seg.SetRunID("run-1")
	return seg
}

type positionSizeMetricsSpy struct {
	values []positionSizeMetricValue
}

type positionSizeMetricValue struct {
	robot  string
	symbol string
	value  float64
}

func (s *positionSizeMetricsSpy) SetPositionSize(robotID, symbol string, value float64) {
	s.values = append(s.values, positionSizeMetricValue{robot: robotID, symbol: symbol, value: value})
}

func (s *positionSizeMetricsSpy) ClearRobot(string) {}

func positionWithSize(id, symbol, side, status, size string) *store.FinamPosition {
	value := decimal.RequireFromString(size)
	return &store.FinamPosition{
		ID: id, RobotID: "robot-1", Symbol: symbol, Side: side, Status: status, Size: &value,
	}
}

func TestPositionSizeMetric_HeldSignsNormalizationAndCloseZero(t *testing.T) {
	seg, _ := newTestBook()
	metrics := &positionSizeMetricsSpy{}
	seg.book.SetPositionMetrics(metrics)

	long := positionWithSize("long", "CRU6@RTSX", "BUY", store.PositionStatusOpen, "2")
	require.True(t, seg.addOpen(long))
	require.Equal(t, positionSizeMetricValue{robot: "robot-1", symbol: "CRU6", value: 2}, metrics.values[len(metrics.values)-1])

	// В рамках single-venue ключа тот же нормализованный символ агрегируется знаково.
	short := positionWithSize("short", "CRU6@OTHER", "SELL", store.PositionStatusClosing, "0.5")
	require.True(t, seg.addClosing(short))
	require.Equal(t, 1.5, metrics.values[len(metrics.values)-1].value)

	seg.removeFromHeld("long")
	require.Equal(t, -0.5, metrics.values[len(metrics.values)-1].value)
	seg.removeFromHeld("short")
	require.Equal(t, float64(0), metrics.values[len(metrics.values)-1].value, "полное закрытие обязательно ставит 0")
}

func TestPositionSizeMetric_OpeningAndPendingAreNotHeld(t *testing.T) {
	seg, _ := newTestBook()
	metrics := &positionSizeMetricsSpy{}
	seg.book.SetPositionMetrics(metrics)

	opening := positionWithSize("opening", "SBER@TQBR", "BUY", store.PositionStatusOpening, "10")
	require.True(t, seg.addOpening(opening))
	require.Equal(t, float64(0), metrics.values[len(metrics.values)-1].value)

	before := len(metrics.values)
	seg.segMu.Lock()
	seg.pending["GAZP@TQBR"] = pendingEntry{requestID: uuid.New(), intent: events.IntentOpen}
	seg.pendingPos["GAZP@TQBR"] = positionWithSize("pending", "GAZP@TQBR", "BUY", store.PositionStatusDraft, "5")
	seg.segMu.Unlock()
	require.Len(t, metrics.values, before, "pending-only mutation не пишет held gauge")
}

func TestPositionSizeMetric_ApplyTradeWithoutHeldMutationDoesNotWrite(t *testing.T) {
	seg, _ := newTestBook()
	metrics := &positionSizeMetricsSpy{}
	seg.book.SetPositionMetrics(metrics)

	require.NoError(t, seg.book.ApplyTrade(context.Background(), &events.TradeEvent{AccountID: "account-1",
		TradeID: "external-trade", OrderID: "external-order", Comment: "manual",
	}))
	require.Empty(t, metrics.values, "ApplyTrade без мутации held-state не является вторым автором gauge")
}

// closeSig строит закрывающий сигнал с PositionID (N5/AC-EDGE.4).
func closeSig(requestID uuid.UUID, positionID string) *events.StrategySignal {
	return &events.StrategySignal{
		Intent:     events.IntentClose,
		Symbol:     testSymbol,
		Side:       v1.Side_SIDE_SELL,
		RequestID:  requestID,
		RobotID:    "robot-1",
		PositionID: positionID,
	}
}

// ——— Happy path ———

// TestBook_OpenAcceptedLeavesOpening — полная цепочка открытия (t-32, AC-HAPPY-OPEN.1/4): сигнал →
// draft → MarkOpening (до размещения) → риск-сайз → request; применённый success («принято») оставляет
// позицию opening (held в каноне), open НЕ ставится (single-author: финальный open — стрим).
func TestBook_OpenAcceptedLeavesOpening(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()

	reqID := uuid.New()
	req, oc, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqID))
	require.NoError(t, err)
	require.True(t, oc.Published)
	require.NotEmpty(t, req.PositionID)

	// draft уже переведён в opening на сигнале (MarkOpening ДО размещения, AC-HAPPY-OPEN.1).
	stored, err := positions.GetPositionByID(ctx, req.PositionID)
	require.NoError(t, err)
	require.NotNil(t, stored)
	require.Equal(t, store.PositionStatusOpening, stored.Status, "MarkOpening до размещения")

	// Применить «принятый» результат: позиция остаётся opening в каноне сегмента (не open).
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqID, OrderID: "o-1", OrderRef: testOrderRef("o-1"), Success: true,
	}))
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpening, p.Status, "success не ставит open (single-author, AC-ERR-OPEN.2)")
}

// TestBook_CloseByOpeningRejectedNoPosition — AC-EDGE-CLOSE.2: закрытие, пришедшее пока позиция ещё
// opening (принято-не-подтверждено), отклоняется no_position ДО чтения размера закрытия из канона
// (openOfLocked — только open); окно opening не closeable, чтение объёма по opening не происходит.
func TestBook_CloseByOpeningRejectedNoPosition(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()

	// Открытие принято → позиция opening в каноне (не open, ещё не подтверждена стримом).
	reqOpen := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqOpen, OrderID: "o-1", OrderRef: testOrderRef("o-1"), Success: true,
	}))
	opening := seg.GetPosition(testSymbol)
	require.NotNil(t, opening)
	require.Equal(t, store.PositionStatusOpening, opening.Status)
	// Stream-событие снимает гейт reconciled (AC-EDGE-RESTORE.1) — далее закрытие по opening проверяет
	// частный гейт openOfLocked (opening != open) → no_position (AC-EDGE-CLOSE.2), а не not_reconciled.
	seg.markReconciled(testSymbol)

	// Закрытие по opening → no_position (без transitions, closeSizeOfLocked не вызывается).
	_, oc, err := seg.HandleStrategySignal(ctx, closeSig(uuid.New(), opening.ID))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "no_position", oc.Reason)
	require.NotNil(t, seg.GetPosition(testSymbol), "opening остаётся в каноне (закрытие не применилось)")
}

// TestBook_IntraRobotOrder — порядок S1→e1→S2→e2 сохраняется (AC-HAPPY.7): закрытие после открытия
// не отклоняется. Здесь после e1 позиция opening — закрытие по ней no_position (окно opening, AC-EDGE-CLOSE.2),
// поэтому порядок закрытия тестируем по сидированной open-позиции (стрим подтвердил).
func TestBook_IntraRobotOrder(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()
	open := openHeldPosition(t, seg)

	reqClose := uuid.New()
	_, oc, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)
	require.True(t, oc.Published, "закрытие по open-позиции не отклоняется как no_position")
}

// ——— Edge cases ———

// TestBook_TwoRobotsSameSymbol — два сегмента на одной книге торгуют один символ независимо
// (AC-EDGE.1): межроботного конфликта нет.
func TestBook_TwoRobotsSameSymbol(t *testing.T) {
	positions := newFakePositions()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	segA := book.Segment("robot-a")
	segA.SetRunID("run-a")
	segB := book.Segment("robot-b")
	segB.SetRunID("run-b")
	ctx := context.Background()

	ra, rb := uuid.New(), uuid.New()
	_, _, err := segA.HandleStrategySignal(ctx, openSignal(testSymbol, ra))
	require.NoError(t, err)
	require.NoError(t, segA.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: ra, OrderID: "oa", OrderRef: testOrderRef("oa"), Success: true}))
	_, _, err = segB.HandleStrategySignal(ctx, openSignal(testSymbol, rb))
	require.NoError(t, err)
	require.NoError(t, segB.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: rb, OrderID: "ob", OrderRef: testOrderRef("ob"), Success: true}))

	pa, pb := segA.GetPosition(testSymbol), segB.GetPosition(testSymbol)
	require.NotNil(t, pa)
	require.NotNil(t, pb)
	require.NotEqual(t, pa.ID, pb.ID, "разные сегменты — разные позиции по одному символу")
}

// TestBook_RejectDuplicateOpen — второй open при открытой позиции отклоняется (AC-EDGE.3).
func TestBook_RejectDuplicateOpen(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()

	reqOpen := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqOpen, OrderID: "o-1", OrderRef: testOrderRef("o-1"), Success: true}))
	// Stream-событие снимает гейт reconciled (AC-EDGE-RESTORE.1) — открытие блокируется частным гейтом held.
	seg.markReconciled(testSymbol)

	_, oc, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "duplicate_open", oc.Reason)
}

// TestBook_RejectInFlight — второй open при in-flight pending отклоняется (AC-EDGE.3).
func TestBook_RejectInFlight(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()

	req1 := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, req1))
	require.NoError(t, err) // результат не применяем → pending остаётся in-flight

	_, oc, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "in_flight", oc.Reason)
}

// TestBook_CloseRejectNoPositionAndMismatch — PositionID отсутствует/не совпадает → детерминированный
// reject, без тихого закрытия (AC-EDGE.4, N5).
func TestBook_CloseRejectNoPositionAndMismatch(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()

	reqOpen := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqOpen, OrderID: "o-1", OrderRef: testOrderRef("o-1"), Success: true}))
	// Stream-событие снимает гейт reconciled (AC-EDGE-RESTORE.1) — закрытие проверяет частный гейт no_position.
	seg.markReconciled(testSymbol)
	open := seg.GetPosition(testSymbol)
	require.NotNil(t, open)

	// отсутствует PositionID
	_, oc, err := seg.HandleStrategySignal(ctx, closeSig(uuid.New(), ""))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "no_position", oc.Reason)

	// не совпадает PositionID
	_, oc, err = seg.HandleStrategySignal(ctx, closeSig(uuid.New(), "pos-other"))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "no_position", oc.Reason)

	require.NotNil(t, seg.GetPosition(testSymbol), "позиция не закрыта")
}

// TestBook_CloseRejectNoOpenPosition — закрытие без открытой позиции (AC-EDGE.4-ish).
func TestBook_CloseRejectNoOpenPosition(t *testing.T) {
	seg, _ := newTestBook()
	_, oc, err := seg.HandleStrategySignal(context.Background(), closeSig(uuid.New(), "whatever"))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "no_position", oc.Reason)
}

// TestBook_UnknownResultIgnored — чужой/неизвестный requestID игнорируется (AC-EDGE.2).
func TestBook_UnknownResultIgnored(t *testing.T) {
	seg, _ := newTestBook()
	require.NoError(t, seg.HandleExecutionResult(context.Background(), &events.ExecutionResult{
		RequestID: uuid.New(), Success: true,
	}))
}

// ——— Восстановление ———

// TestBook_RestoreLoadsOpenIntoCanon — открытая позиция, подтверждённая открывающим FILLED-ордером,
// поднимается в канон сегмента (t-27 треб. 12/AC-EDGE.12, AC-HAPPY.4/N3: открывающая FILLED →
// restoreOpenConfirmed → open).
func TestBook_RestoreLoadsOpenIntoCanon(t *testing.T) {
	positions := newFakePositions()
	size := decimal.NewFromInt(3)
	positions.pos["pos-open"] = &store.FinamPosition{
		ID: "pos-open", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusOpen, Side: "BUY",
		Size: &size,
	}
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-1", "pos-open", "o-open", orders.OrderStatus_ORDER_STATUS_FILLED)}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)
	metrics := &positionSizeMetricsSpy{}
	seg.book.SetPositionMetrics(metrics)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, "pos-open", p.ID)
	require.Equal(t, float64(3), metrics.values[len(metrics.values)-1].value, "restore сидит held gauge")
}

// TestBook_RestoreTwice_Idempotent — повторный Restore того же снимка (рестарт робота в
// переживающий сегмент, AC-EDGE.16) НЕ задваивает позицию в каноне: byPos тот же ключ,
// bySymbol[symbol] содержит ровно одну запись, GetPosition возвращает ту же позицию.
func TestBook_RestoreTwice_Idempotent(t *testing.T) {
	positions := newFakePositions()
	positions.pos["pos-open"] = &store.FinamPosition{
		ID: "pos-open", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusOpen, Side: "BUY",
	}
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-1", "pos-open", "o-open", orders.OrderStatus_ORDER_STATUS_FILLED)}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.NoError(t, seg.RestorePositions(context.Background(), "run-2", "acc-1", testSymbol))

	require.Len(t, seg.bySymbol[testSymbol], 1, "дедуп addOpen: одна позиция в bySymbol после двух Restore")
	require.Len(t, seg.byPos, 1, "дедуп addOpen: одна позиция в byPos после двух Restore")
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, "pos-open", p.ID)
}

// TestBook_RestoreDraft_BrokerFilledToOpen — draft + FILLED-заявка брокера → open (AC-HAPPY.5).
func TestBook_RestoreDraft_BrokerFilledToOpen(t *testing.T) {
	positions := newFakePositions()
	positions.pos["pos-draft"] = &store.FinamPosition{
		ID: "pos-draft", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft, Side: "BUY",
	}
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-1", "pos-draft", "o-b", orders.OrderStatus_ORDER_STATUS_FILLED)}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpen, p.Status)
	require.Equal(t, "o-b", *p.OpenOrderID)
}

// TestBook_RestoreDraft_BrokerActiveToPending — NEW-заявка → pending, блокирует новое открытие (AC-EDGE.7).
func TestBook_RestoreDraft_BrokerActiveToPending(t *testing.T) {
	positions := newFakePositions()
	positions.pos["pos-draft"] = &store.FinamPosition{
		ID: "pos-draft", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft, Side: "BUY",
	}
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-1", "pos-draft", "o-b", orders.OrderStatus_ORDER_STATUS_NEW)}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	// GetPosition видит восстановленную pending-позицию (блокирует открытие).
	require.NotNil(t, seg.GetPosition(testSymbol))
	// Сходимость (успешная GetOrders-сверка, AC-EDGE-RESTORE.1) снимает гейт — далее открытие блокируется
	// частным гейтом pendingPos (open_pending), а не общим not_reconciled.
	seg.markReconciled(testSymbol)

	_, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "open_pending", oc.Reason)
}

// TestBook_RestoreDraft_TerminalRollsBack — терминальный неисполненный статус → откат (AC-EDGE.8).
func TestBook_RestoreDraft_TerminalRollsBack(t *testing.T) {
	positions := newFakePositions()
	positions.pos["pos-draft"] = &store.FinamPosition{
		ID: "pos-draft", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft, Side: "BUY",
	}
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-1", "pos-draft", "o-b", orders.OrderStatus_ORDER_STATUS_CANCELED)}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	p := positions.get("pos-draft")
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusFailed, p.Status)
	require.Nil(t, seg.GetPosition(testSymbol))
}

// TestBook_RestoreDraft_LocalOrderToOpen — локальная заявка совпадающего направления открывает без
// обращения к брокеру (AC-EDGE.10).
func TestBook_RestoreDraft_LocalOrderToOpen(t *testing.T) {
	positions := newFakePositions()
	positions.pos["pos-draft"] = &store.FinamPosition{
		ID: "pos-draft", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft, Side: "BUY",
	}
	lo := newFakeLocalOrders()
	lo.addOrder("pos-draft", "o-local", "BUY")
	fo := newFakeOrders() // брокерские пусты — не должны запрашиваться для этого draft
	seg := newTestBookFull(positions, lo, fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpen, p.Status)
}

// TestBook_RestoreDraft_LocalOrderWrongDirection — локальная заявка противоположной стороны не
// считается открывающей (AC-EDGE.10 side-сверка).
func TestBook_RestoreDraft_LocalOrderWrongDirection(t *testing.T) {
	positions := newFakePositions()
	positions.pos["pos-draft"] = &store.FinamPosition{
		ID: "pos-draft", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft, Side: "BUY",
	}
	lo := newFakeLocalOrders()
	lo.addOrder("pos-draft", "o-local", "SELL") // противоположная сторона
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-1", "pos-draft", "o-b", orders.OrderStatus_ORDER_STATUS_CANCELED)}
	seg := newTestBookFull(positions, lo, fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	p := positions.get("pos-draft")
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusFailed, p.Status, "SELL-заявка не открывает BUY-draft")
	require.Nil(t, seg.GetPosition(testSymbol))
}

// TestBook_Restore_DirectionMismatchRollsBack — side из метки брокерской заявки не совпадает с
// d.Side → заявка НЕ считается открывающей, откат (N4, AC-EDGE.12).
func TestBook_Restore_DirectionMismatchRollsBack(t *testing.T) {
	positions := newFakePositions()
	positions.pos["pos-draft"] = &store.FinamPosition{
		ID: "pos-draft", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft, Side: "BUY",
	}
	fo := newFakeOrders()
	// метка стороны SELL != d.Side=BUY, статус FILLED — но направление не сходится → не open.
	fo.orders = []BrokerOrder{{
		ID: "o-b", Comment: "robot-1:pos-draft:SELL", Status: orders.OrderStatus_ORDER_STATUS_FILLED,
	}}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	require.Nil(t, seg.GetPosition(testSymbol), "заявка с несовпадающей стороной не открывает draft")
	require.Equal(t, store.PositionStatusFailed, positions.get("pos-draft").Status)
}

// ——— Ошибки ———

// TestBook_CreateDraftErrorReturnsError — сбой CreatePosition возвращается ошибкой (K1/AC-ERR.1:
// фасад по нему эскалирует робота критически).
func TestBook_CreateDraftErrorReturnsError(t *testing.T) {
	seg, positions := newTestBook()
	positions.failCreate = errors.New("db down")
	_, _, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.Error(t, err)
	require.Nil(t, seg.GetPosition(testSymbol))
}

// TestBook_ApplyOpenCommittedSnapshot — принятие открытия использует committed snapshot и не делает
// отдельный GetPositionByID после commit.
func TestBook_ApplyOpenCommittedSnapshot(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	reqID := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqID))
	require.NoError(t, err)
	positions.failGetByID = errors.New("db down")
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqID, OrderID: "o", OrderRef: testOrderRef("o"), Success: true}))
	require.False(t, seg.hasPending(reqID))
	require.Equal(t, store.PositionStatusOpening, seg.GetPosition(testSymbol).Status)
}

// TestBook_GetOrdersErrorReturnsError — сбой GetOrders при восстановлении (AC-ERR.2).
func TestBook_GetOrdersErrorReturnsError(t *testing.T) {
	positions := newFakePositions()
	positions.pos["pos-draft"] = &store.FinamPosition{
		ID: "pos-draft", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusDraft, Side: "BUY",
	}
	fo := newFakeOrders()
	fo.failGet = errors.New("broker down")
	lo := newFakeLocalOrders() // без локальной заявки → пойдёт в брокерскую сверку
	seg := newTestBookFull(positions, lo, fo)
	require.Error(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
}

// TestBook_UnknownIntentRejected — неизвестное намерение отклоняется детерминированно (см. треб. 6).
func TestBook_UnknownIntentRejected(t *testing.T) {
	seg, _ := newTestBook()
	_, oc, err := seg.HandleStrategySignal(context.Background(), &events.StrategySignal{
		Intent: events.Intent(99), Symbol: testSymbol,
	})
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "unknown_intent", oc.Reason)
}

// ——— Раздел 1: риск (T-32) ———

// newTestBookRisk собирает книгу с произвольным риск-слоем сегмента робота robot-1.
func newTestBookRisk(risk risk_management.RiskManager) (*bookSegment, *fakePositions) {
	positions := newFakePositions()
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), risk, nil, zap.NewNop())
	book.SetTradeStore(newFakeTrades())
	seg := book.Segment("robot-1")
	seg.SetRunID("run-1")
	return seg, positions
}

// TestBook_RiskSizeInRequest — AC-HAPPY-RISK.2: req.Size открытия проставляется из риска (дефолт 4),
// StrategySignal.Size не используется (AC-EDGE-RISK.2).
func TestBook_RiskSizeInRequest(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()
	req, oc, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Published)
	require.True(t, req.Size.Equal(decimal.NewFromInt(4)), "req.Size == риск-сайз (дефолт 4)")
}

// TestBook_RiskSizeZeroRejected — AC-EDGE-RISK.1: size==0 → детерминированный отказ (режект, не
// критическая эскалация); pending снят (символ разблокирован), заявка НЕ размещена и ДРАФТ НЕ создан
// (t-34, task-3.2: size определяется до создания draft — при отказе размера позиция не появляется).
func TestBook_RiskSizeZeroRejected(t *testing.T) {
	seg, positions := newTestBookRisk(zeroRisk{})
	ctx := context.Background()

	_, oc, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "risk_size_rejected", oc.Reason)
	require.NoError(t, err, "отказ размера — детерминированный, не критическая ошибка")

	// Заявка не размещена и draft не создан (size до draft, task-3.2).
	require.Empty(t, positions.all(), "при отказе размера draft не создаётся")

	// Pending снят: повторный open НЕ отклоняется как in_flight (тот же zeroRisk → риск-режект, не гейт).
	_, oc2, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc2.Rejected)
	require.Equal(t, "risk_size_rejected", oc2.Reason, "символ разблокирован: причина — риск, а не in_flight")
}

// TestBook_RiskErrorRejected — AC-ERR-RISK.1: сбой ComputePositionSize → детерминированный отказ
// (не критическая эскалация), pending снят, draft не создан, заявка не размещена.
func TestBook_RiskErrorRejected(t *testing.T) {
	seg, positions := newTestBookRisk(failingRisk{})
	ctx := context.Background()

	_, oc, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err, "сбой риска не эскалируется как критический")
	require.True(t, oc.Rejected)
	require.Equal(t, "risk_size_rejected", oc.Reason)

	require.Empty(t, positions.all(), "при сбое риска draft не создаётся (size до draft, task-3.2)")

	_, oc2, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc2.Rejected)
	require.Equal(t, "risk_size_rejected", oc2.Reason, "символ разблокирован: причина — риск, а не in_flight")
}

// TestBook_CloseSizeFromCanon — AC-EDGE-CLOSE.1 / AC-EDGE-RISK.3: размер закрывающего request =
// фактический fill открывающей заявки из канона (filled_quantity), НЕ пересчитывается риском и НЕ
// из сигнала.
func TestBook_CloseSizeFromCanon(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	seg := newTestBookFull(positions, lo, newFakeOrders())
	ctx := context.Background()

	// Подтверждённая open-позиция (сид, как от стрима); открывающая заявка исполнена на 5 контрактов.
	open := openHeldPosition(t, seg)
	lo.addOrderFilled(open.ID, "o-1", "BUY", 5)

	reqClose := uuid.New()
	closeReq, oc, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)
	require.True(t, oc.Published)
	require.True(t, closeReq.Size.Equal(decimal.NewFromInt(5)), "размер закрытия = filled открывающей из канона")
}

// ——— Фаза 3: живой путь opening (t-32) ———

// TestBook_ApplyOpenFailureMarksFailed — AC-ERR-OPEN.3/AC-ERR.4: отказ размещения (Success=false) →
// opening→failed (MarkFailed), pending снят, заявка не held в каноне; символ разблокирован.
func TestBook_ApplyOpenFailureMarksFailed(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()

	reqID := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqID))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqID, Success: false, Reason: "rejected",
	}))

	all := positions.all()
	require.Len(t, all, 1)
	require.Equal(t, store.PositionStatusFailed, all[0].Status, "opening → failed при отказе размещения")
	require.Nil(t, seg.GetPosition(testSymbol), "failed не held в каноне")

	_, oc2, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc2.Published, "pending снят после отказа → повторное открытие валидно")
}

// TestBook_MarkOpeningFailureRollsBack — AC-ERR-OPEN.1: сбой MarkOpening (draft→opening) → критическая
// ошибка, заявка НЕ размещается, позиция откатывается draft→failed (по факту), pending снят.
func TestBook_MarkOpeningFailureRollsBack(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()

	positions.failMarkPend = errors.New("db down")
	_, oc, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.Error(t, err, "сбой MarkOpening должен эскалироваться (AC-ERR-OPEN.1)")
	require.False(t, oc.Published, "заявка не размещается при сбое MarkOpening")

	all := positions.all()
	require.Len(t, all, 1)
	require.Equal(t, store.PositionStatusFailed, all[0].Status, "откат по факту: draft → failed")

	positions.failMarkPend = nil
	_, oc2, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc2.Published, "после rollback pending снят → повторное открытие валидно")
}

// TestBook_OpeningHeldBlocksOpen — AC-EDGE-OPEN.4: opening в каноне (held) блокирует повторный open.
func TestBook_OpeningHeldBlocksOpen(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()

	reqOpen := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqOpen, OrderID: "o-1", OrderRef: testOrderRef("o-1"), Success: true}))
	require.Equal(t, store.PositionStatusOpening, seg.GetPosition(testSymbol).Status)

	// Stream-событие по метке робота снимает гейт reconciled (AC-EDGE-RESTORE.1) — далее открытие
	// блокируется ЧАСТНЫМ гейтом held (duplicate_open), а не общим not_reconciled (AC-EDGE-RESTORE.9).
	seg.markReconciled(testSymbol)

	_, oc, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.True(t, oc.Rejected)
	require.Equal(t, "duplicate_open", oc.Reason)
}

// TestBook_SingleAuthorWorkerNoFill — AC-ERR-OPEN.2: воркер (apply-путь) НЕ вызывает MarkOpen/ClosePosition
// — fill-подтверждаемые open/closed пишет только OrderStreamHandler; воркер — команды и rejection-переходы.
func TestBook_SingleAuthorWorkerNoFill(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()

	// Открытие: success («принято») НЕ вызывает MarkOpen.
	reqOpen := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqOpen, OrderID: "o-1", OrderRef: testOrderRef("o-1"), Success: true}))
	require.Zero(t, positions.countMarkOpen, "воркер не пишет open (single-author, AC-ERR-OPEN.2)")

	// Закрытие: success («принято») НЕ вызывает ClosePosition.
	open := openHeldPosition(t, seg)
	reqClose := uuid.New()
	_, _, err = seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqClose, OrderID: "o-2", OrderRef: testOrderRef("o-2"), Success: true}))
	require.Zero(t, positions.countClose, "воркер не пишет closed (single-author, AC-ERR-OPEN.2)")
	require.Zero(t, positions.countMarkOpen)
}

// ——— Предохранитель: не открывать в последний день обращения (t-46) ———

// stubLastDayGate — управляемый фейк книжного lastDayGate.
type stubLastDayGate struct {
	lastDay bool
	err     error
	gotSym  string
}

func (g *stubLastDayGate) IsLastDayOfAppeal(symbol string, _ time.Time) (bool, error) {
	g.gotSym = symbol
	return g.lastDay, g.err
}

func TestBook_OpenRejectedOnLastDay(t *testing.T) {
	positions := newFakePositions()
	gate := &stubLastDayGate{lastDay: true}
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), gate, zap.NewNop())
	seg := book.Segment("robot-1")

	req, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.Nil(t, req, "в последний день обращения open не размещается")
	require.True(t, oc.Rejected)
	require.Equal(t, "last_day_no_open", oc.Reason)
	require.Empty(t, positions.pos, "добавочная позиция (draft/pending) не создаётся при предохранителе")
	require.Equal(t, testSymbol, gate.gotSym, "гейт спрашивается по символу книги")
}

func TestBook_OpenAllowedNotLastDay(t *testing.T) {
	positions := newFakePositions()
	gate := &stubLastDayGate{lastDay: false}
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), gate, zap.NewNop())
	seg := book.Segment("robot-1")

	req, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.NotNil(t, req, "не в последний день открытие проходит")
	require.True(t, oc.Published)
}

func TestBook_OpenFailOpenWhenGateError(t *testing.T) {
	positions := newFakePositions()
	gate := &stubLastDayGate{err: errors.New("securities db down")}
	book := NewPositionBook("account-1", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), gate, zap.NewNop())
	seg := book.Segment("robot-1")

	req, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.NotNil(t, req, "ошибка предохранителя — fail-open, торговлю не блокируем")
	require.True(t, oc.Published)
}

func TestBook_LastDayGateNil(t *testing.T) {
	seg, positions := newTestBook() // NewPositionBook("account-1", ..., nil, ...) — предохранитель отключён

	req, oc, err := seg.HandleStrategySignal(context.Background(), openSignal(testSymbol, uuid.New()))
	require.NoError(t, err)
	require.NotNil(t, req, "nil-гейт — предохранитель отключён, открытие проходит")
	require.True(t, oc.Published)
	require.NotEmpty(t, positions.pos, "draft создаётся (предохранитель не блокирует)")
}

func TestT63_AC_SEC_006_Component(t *testing.T) {
	positions := newFakePositions()
	book := NewPositionBook("account-a", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	book.Segment("robot-a")
	before := len(book.segments)

	err := book.ApplyOrderState(context.Background(), events.OrderStateEvent{
		AccountID: "account-b", OrderID: "foreign-order", Comment: "robot-b:position-b:BUY",
		Status: orders.OrderStatus_ORDER_STATUS_FILLED,
	})
	require.ErrorIs(t, err, types.ErrOwnerMismatch)
	require.Len(t, book.segments, before)
	require.Empty(t, positions.pos)
}

func TestT63_AC_NFR_002_Unit(t *testing.T) {
	positions := newFakePositions()
	book := NewPositionBook("account-a", positions, newFakeLocalOrders(), newFakeOrders(), testRisk(), nil, zap.NewNop())
	book.Segment("robot-a")
	before := len(book.segments)

	for i := 0; i < 128; i++ {
		err := book.ApplyOrderState(context.Background(), events.OrderStateEvent{
			AccountID: "account-b", OrderID: uuid.NewString(), Comment: uuid.NewString() + ":position:BUY",
			Status: orders.OrderStatus_ORDER_STATUS_FILLED,
		})
		require.ErrorIs(t, err, types.ErrOwnerMismatch)
	}
	require.Len(t, book.segments, before)
	require.Empty(t, positions.pos)
}
