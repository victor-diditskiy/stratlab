package position

import (
	"context"
	"testing"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// newTestBook собирает книгу с сегментом робота robot-1 и фейками store/localOrders/orders.
// В T-22 книга не держит шину (T-22: сегмент отдаёт request воркеру, а не публикует).
func newTestBook() (*bookSegment, *fakePositions) {
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), zap.NewNop())
	seg := book.Segment("robot-1")
	seg.SetRunID("run-1")
	return seg, positions
}

// newTestBookFull собирает книгу с конкретными фейками (для restore-тестов).
func newTestBookFull(positions *fakePositions, lo *fakeLocalOrders, fo *fakeOrders) *bookSegment {
	book := NewPositionBook(positions, lo, fo, zap.NewNop())
	seg := book.Segment("robot-1")
	seg.SetRunID("run-1")
	return seg
}

// closeSig строит закрывающий сигнал с PositionID (N5/AC-EDGE.4).
func closeSig(requestID uuid.UUID, positionID string) *events.StrategySignal {
	return &events.StrategySignal{
		Intent:     events.IntentClose,
		Symbol:     testSymbol,
		Side:       v1.Side_SIDE_SELL,
		Size:       1,
		RequestID:  requestID,
		RobotID:    "robot-1",
		PositionID: positionID,
	}
}

// ——— Happy path ———

// TestBook_OpenHappyPath — полная цепочка открытия в канон сегмента (AC-HAPPY.1).
func TestBook_OpenHappyPath(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()

	reqID := uuid.New()
	_, oc, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqID))
	require.NoError(t, err)
	require.True(t, oc.Published)

	// draft создан в БД, опубликован ExecutionRequest.
	drafts, err := positions.GetDraftPositionsByRobot(ctx, "robot-1")
	require.NoError(t, err)
	require.Len(t, drafts, 1)

	// Применить успешный результат исполнения (draft → open в каноне сегмента).
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqID, OrderID: "o-1", Success: true,
	}))
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, store.PositionStatusOpen, p.Status)
	require.Equal(t, "o-1", *p.OpenOrderID)
}

// TestBook_CloseHappyPath — закрытие с валидацией PositionID убирает позицию из канона (AC-HAPPY.2).
func TestBook_CloseHappyPath(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()

	reqOpen := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqOpen, OrderID: "o-1", Success: true,
	}))
	open := seg.GetPosition(testSymbol)
	require.NotNil(t, open)

	reqClose := uuid.New()
	_, oc, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)
	require.True(t, oc.Published)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-2", Success: true,
	}))
	require.Nil(t, seg.GetPosition(testSymbol), "позиция должна исчезнуть из канона после закрытия")
}

// TestBook_CloseResultFailed — корнер applyCloseResult при Success=false (AC-ERR.4):
// pending снимается, позиция ОСТАЁТСЯ открытой и в каноне, и в БД (ClosePosition не вызывается);
// следующее закрытие уже не отклоняется как in_flight.
func TestBook_CloseResultFailed(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()

	// Открыть позицию (draft → open).
	reqOpen := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqOpen, OrderID: "o-1", Success: true}))
	open := seg.GetPosition(testSymbol)
	require.NotNil(t, open)

	// Закрытие: сигнал опубликован, результат — отказ исполнения (Success=false).
	reqClose := uuid.New()
	_, oc, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)
	require.True(t, oc.Published)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqClose, OrderID: "o-2", Success: false, Reason: "rejected_by_broker",
	}))

	// Позиция остаётся открытой в каноне сегмента и в БД (ClosePosition не вызывался).
	require.NotNil(t, seg.GetPosition(testSymbol), "отказ закрытия не должен убрать позицию из канона")
	stored, err := positions.GetOpenPositionsByRobot(ctx, "robot-1")
	require.NoError(t, err)
	require.Len(t, stored, 1, "позиция осталась open в БД")

	// Pending после отказа снят: повторное закрытие не отклоняется как in_flight.
	_, oc2, err := seg.HandleStrategySignal(ctx, closeSig(uuid.New(), stored[0].ID))
	require.NoError(t, err)
	require.True(t, oc2.Published, "после отказа pending снят → повторное закрытие валидно")
}

// TestBook_IntraRobotOrder — порядок S1→e1→S2→e2 сохраняется (AC-HAPPY.7): закрытие после открытия
// не отклоняется.
func TestBook_IntraRobotOrder(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()

	reqOpen, reqClose := uuid.New(), uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqOpen))
	require.NoError(t, err)
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{
		RequestID: reqOpen, OrderID: "o-1", Success: true,
	}))

	open := seg.GetPosition(testSymbol)
	require.NotNil(t, open, "после e1 открытие видно → закрытие S2 валидно")
	_, oc, err := seg.HandleStrategySignal(ctx, closeSig(reqClose, open.ID))
	require.NoError(t, err)
	require.True(t, oc.Published, "закрытие не отклоняется как no_position")
}

// ——— Edge cases ———

// TestBook_TwoRobotsSameSymbol — два сегмента на одной книге торгуют один символ независимо
// (AC-EDGE.1): межроботного конфликта нет.
func TestBook_TwoRobotsSameSymbol(t *testing.T) {
	positions := newFakePositions()
	book := NewPositionBook(positions, newFakeLocalOrders(), newFakeOrders(), zap.NewNop())
	segA := book.Segment("robot-a")
	segA.SetRunID("run-a")
	segB := book.Segment("robot-b")
	segB.SetRunID("run-b")
	ctx := context.Background()

	ra, rb := uuid.New(), uuid.New()
	_, _, err := segA.HandleStrategySignal(ctx, openSignal(testSymbol, ra))
	require.NoError(t, err)
	require.NoError(t, segA.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: ra, OrderID: "oa", Success: true}))
	_, _, err = segB.HandleStrategySignal(ctx, openSignal(testSymbol, rb))
	require.NoError(t, err)
	require.NoError(t, segB.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: rb, OrderID: "ob", Success: true}))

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
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqOpen, OrderID: "o-1", Success: true}))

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
	require.NoError(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqOpen, OrderID: "o-1", Success: true}))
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
// поднимается в канон сегмента (t-27 треб. 12/AC-EDGE.12, AC-HAPPY.4/N3; без подтверждения была бы
// откачена как phantom-open).
func TestBook_RestoreLoadsOpenIntoCanon(t *testing.T) {
	positions := newFakePositions()
	positions.pos["pos-open"] = &store.FinamPosition{
		ID: "pos-open", RobotID: "robot-1", Symbol: testSymbol, Status: store.PositionStatusOpen, Side: "BUY",
	}
	fo := newFakeOrders()
	fo.orders = []BrokerOrder{brokerOrder("robot-1", "pos-open", "o-open", orders.OrderStatus_ORDER_STATUS_FILLED)}
	seg := newTestBookFull(positions, newFakeLocalOrders(), fo)

	require.NoError(t, seg.RestorePositions(context.Background(), "run-1", "acc-1", testSymbol))
	p := seg.GetPosition(testSymbol)
	require.NotNil(t, p)
	require.Equal(t, "pos-open", p.ID)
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

// TestBook_MarkOpenErrorReturnsError — сбой MarkOpen при применении результата открытия (AC-ERR.5).
func TestBook_MarkOpenErrorReturnsError(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	reqID := uuid.New()
	_, _, err := seg.HandleStrategySignal(ctx, openSignal(testSymbol, reqID))
	require.NoError(t, err)
	positions.failMarkOpen = errors.New("db down")
	require.Error(t, seg.HandleExecutionResult(ctx, &events.ExecutionResult{RequestID: reqID, OrderID: "o", Success: true}))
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
