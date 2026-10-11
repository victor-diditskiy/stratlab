// order_apply_test.go — юнит-тесты монотонного применения фактов заявок счёта (t-32, task-4.3/4.4/4.5,
// AC-HAPPY-STREAM.4/5/6/7, AC-EDGE-STREAM.1/2, AC-HAPPY-STREAM.3). ApplyOrderState / ReconcileFromOrders
// против фейков (fakePositions/fakeLocalOrders/fakeOrders), без БД.
package position

import (
	"context"
	"errors"
	"testing"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// orderEvent строит события заявки позиции robot-1 с меткой и фактическим статусом/объёмом.
func orderEvent(positionID, side string, status orders.OrderStatus, filled int64) events.OrderStateEvent {
	return events.OrderStateEvent{AccountID: "account-1",
		OrderID:        "o-x",
		Comment:        "robot-1:" + positionID + ":" + side,
		Status:         status,
		FilledQuantity: observedFillInt(filled),
	}
}

// seedHeld кладёт позицию в канон сегмента (byPos/bySymbol) — как сделал бы воркер/восстановление.
func seedHeld(seg *bookSegment, p *store.FinamPosition) {
	seg.segMu.Lock()
	defer seg.segMu.Unlock()
	seg.byPos[p.ID] = p
	seg.bySymbol[p.Symbol] = append(seg.bySymbol[p.Symbol], p)
}

// createPosition создаёт позицию в фейк-хранилище с заданным статусом и возвращает свежую копию.
func createPosition(t *testing.T, positions *fakePositions, seg *bookSegment, status string) *store.FinamPosition {
	t.Helper()
	ctx := context.Background()
	p := &store.FinamPosition{
		RobotID: seg.robotID, Symbol: testSymbol, Side: "BUY",
		Status: status, Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, p))
	fresh, err := positions.GetPositionByID(ctx, p.ID)
	require.NoError(t, err)
	require.NotNil(t, fresh)
	return fresh
}

// TestApplyOpenFilledConfirmed — AC-HAPPY-STREAM.4: открывающая FILLED подтверждает open (opening → open).
func TestApplyOpenFilledConfirmed(t *testing.T) {
	seg, positions := newTestBook()
	metrics := &positionSizeMetricsSpy{}
	seg.book.SetPositionMetrics(metrics)
	ctx := context.Background()
	fresh := createPosition(t, positions, seg, store.PositionStatusOpening)
	size := decimal.NewFromInt(5)
	fresh.Size = &size
	positions.pos[fresh.ID].Size = &size
	seedHeld(seg, fresh)

	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(fresh.ID, "BUY", orders.OrderStatus_ORDER_STATUS_FILLED, 5)))

	got := seg.GetPosition(testSymbol)
	require.NotNil(t, got)
	require.Equal(t, store.PositionStatusOpen, got.Status, "open подтверждён стримом (single-author)")
	require.Equal(t, float64(5), metrics.values[len(metrics.values)-1].value)
	if got.OpenOrderID == nil {
		t.Fatal("open_order_id должен быть проставлен")
	}
}

// TestApplyOpenTerminalPhantom — AC-HAPPY-STREAM.4: терминальная неисполненная открывающая → opening → failed
// (phantom-open), позиция удалена из held.
func TestApplyOpenTerminalPhantom(t *testing.T) {
	seg, positions := newTestBook()
	metrics := &positionSizeMetricsSpy{}
	seg.book.SetPositionMetrics(metrics)
	ctx := context.Background()
	fresh := createPosition(t, positions, seg, store.PositionStatusOpening)
	size := decimal.NewFromInt(5)
	fresh.Size = &size
	seedHeld(seg, fresh)

	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(fresh.ID, "BUY", orders.OrderStatus_ORDER_STATUS_CANCELED, 0)))

	stored, _ := positions.GetPositionByID(ctx, fresh.ID)
	require.Equal(t, store.PositionStatusFailed, stored.Status)
	require.Nil(t, seg.GetPosition(testSymbol), "phantom-open удалён из held")
	require.Equal(t, float64(0), metrics.values[len(metrics.values)-1].value)
}

// TestApplyOpenStaleNoRegress — треб. 29/монотонность: старая терминальная открывающая НЕ откатывает уже
// подтверждённый open.
func TestApplyOpenStaleNoRegress(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	fresh := createPosition(t, positions, seg, store.PositionStatusOpen)
	seedHeld(seg, fresh)

	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(fresh.ID, "BUY", orders.OrderStatus_ORDER_STATUS_REJECTED, 0)))

	stored, _ := positions.GetPositionByID(ctx, fresh.ID)
	require.Equal(t, store.PositionStatusOpen, stored.Status, "подтверждённый open не регрессирует")
	require.NotNil(t, seg.GetPosition(testSymbol))
}

// TestApplyCloseFilledFull — AC-HAPPY-STREAM.5: полное закрытие (fill ≥ остаток) → closing → closed,
// позиция удалена из канона.
func TestApplyCloseFilledFull(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	seg := newTestBookFull(positions, lo, newFakeOrders())
	ctx := context.Background()
	fresh := createPosition(t, positions, seg, store.PositionStatusClosing)
	size := decimal.NewFromInt(5)
	fresh.Size = &size
	seedHeld(seg, fresh)
	metrics := &positionSizeMetricsSpy{}
	seg.book.SetPositionMetrics(metrics)
	lo.addOrderFilled(fresh.ID, "o-open", "BUY", 5)
	lo.addOrder(fresh.ID, "o-x", "SELL") // закрывающая заявка (write-through проставит fill 5)

	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(fresh.ID, "SELL", orders.OrderStatus_ORDER_STATUS_FILLED, 5)))

	stored, _ := positions.GetPositionByID(ctx, fresh.ID)
	require.Equal(t, store.PositionStatusClosed, stored.Status)
	require.Nil(t, seg.GetPosition(testSymbol), "закрытая позиция удалена из held")
	require.Equal(t, float64(0), metrics.values[len(metrics.values)-1].value)
}

// TestApplyClosePartialCloses — t-34 task-4.4 (AC-EDGE.5, треб. 19/R4.3): закрывающая заявка FILLED/EXECUTED
// → позиция закрывается (ClosePosition) НЕЗАВИСИМО от полноты объёма (закрытие по статусу финально);
// прежний «тихий реверт частично закрытой позиции в open» (AC-EDGE-STREAM.2) заменён. Рассинхрон объёмов
// (fill 3 < остаток 5) — это рассинхрон входа/выхода, диагностируемый/эскалируемый на догоне трейдов
// (sync-тесты trade_apply), а не тихий реверт.
func TestApplyClosePartialCloses(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	seg := newTestBookFull(positions, lo, newFakeOrders())
	ctx := context.Background()
	fresh := createPosition(t, positions, seg, store.PositionStatusClosing)
	seedHeld(seg, fresh)
	lo.addOrderFilled(fresh.ID, "o-open", "BUY", 5)
	lo.addOrder(fresh.ID, "o-x", "SELL") // закрывающая заявка (write-through обновит её fill из события)

	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(fresh.ID, "SELL", orders.OrderStatus_ORDER_STATUS_FILLED, 3)))

	stored, _ := positions.GetPositionByID(ctx, fresh.ID)
	require.Equal(t, store.PositionStatusClosed, stored.Status, "FILLED закрывающая → closed (даже при частичном объёме, треб. 19)")
	require.Nil(t, seg.GetPosition(testSymbol), "закрытая позиция удалена из held")
	require.NotNil(t, stored.CloseOrderID, "close_order_id проставлен при закрытии")
}

// TestApplyCloseRejectedReverts — AC-EDGE-STREAM.3/t-43 (T-4.1, баг (c)): терминальная закрывающая без сделок
// → closing → open (RevertClosing), close_order_id очищен, + КРИТИЧЕСКАЯ эскалация (ошибка из ApplyOrderState,
// вместо прежнего тихого nil).
func TestApplyCloseRejectedReverts(t *testing.T) {
	seg, positions := newTestBook()
	metrics := &positionSizeMetricsSpy{}
	seg.book.SetPositionMetrics(metrics)
	ctx := context.Background()
	fresh := createPosition(t, positions, seg, store.PositionStatusClosing)
	size := decimal.NewFromInt(5)
	fresh.Size = &size
	positions.mu.Lock()
	positions.pos[fresh.ID].Size = &size
	positions.mu.Unlock()
	ref := testOrderRef("o-x")
	fresh.CloseOrderIdentityID = &ref.IdentityID
	fresh.CloseOrderID = &ref.OrderID
	positions.mu.Lock()
	positions.pos[fresh.ID].CloseOrderIdentityID = &ref.IdentityID
	positions.pos[fresh.ID].CloseOrderID = &ref.OrderID
	positions.mu.Unlock()
	robotID, runID, positionID, symbol, side := seg.robotID, seg.runID, fresh.ID, fresh.Symbol, "SELL"
	localOrders := seg.book.localOrders.(*fakeLocalOrders)
	localOrders.mu.Lock()
	localOrders.known[ref.IdentityID] = store.KnownOrder{
		Ref: ref, RobotID: &robotID, RunID: &runID, PositionID: &positionID, Symbol: &symbol, Side: &side,
	}
	localOrders.mu.Unlock()
	seedHeld(seg, fresh)

	err := seg.book.ApplyOrderState(ctx, orderEvent(fresh.ID, "SELL", orders.OrderStatus_ORDER_STATUS_CANCELED, 0))
	require.Error(t, err, "терминальная закрывающая для closing → критическая эскалация (T-4.1)")

	stored, _ := positions.GetPositionByID(ctx, fresh.ID)
	require.Equal(t, store.PositionStatusOpen, stored.Status)
	require.Nil(t, stored.CloseOrderID, "revert чистит close_order_id")
	require.NotNil(t, seg.GetPosition(testSymbol), "после отмены закрытия позиция остаётся held-open")
	require.Equal(t, float64(5), metrics.values[len(metrics.values)-1].value, "rollback closing→open сохраняет held size")
}

// TestApplyIgnoreUnknownRobot — AC-EDGE-STREAM.1: неизвестный/чужой робот → ignore без создания позиции.
func TestApplyIgnoreUnknownRobot(t *testing.T) {
	seg, _ := newTestBook()
	ctx := context.Background()
	ev := orderEvent("pos-ghost", "BUY", orders.OrderStatus_ORDER_STATUS_FILLED, 5)
	ev.Comment = "robot-unknown:pos-ghost:BUY" // метка чужого/неизвестного робота

	require.NoError(t, seg.book.ApplyOrderState(ctx, ev))
	require.Nil(t, seg.GetPosition(testSymbol))
	require.False(t, seg.book.hasRobot("robot-unknown"), "сегмент чужого робота не создаётся")
}

// TestApplyIgnoreUnparseableLabel — AC-EDGE-STREAM.1: непарсящаяся метка → ignore.
func TestApplyIgnoreUnparseableLabel(t *testing.T) {
	seg, _ := newTestBook()
	ev := events.OrderStateEvent{AccountID: "account-1", OrderID: "o-1", Comment: "no-colon-here", Status: orders.OrderStatus_ORDER_STATUS_FILLED}
	require.NoError(t, seg.book.ApplyOrderState(context.Background(), ev))
	require.Nil(t, seg.GetPosition(testSymbol))
}

// TestApplyReplayNoSecondPosition — AC-HAPPY-STREAM.6/7: реплей FILLED по уже-open позиции не создаёт
// вторую позицию (монотонно, в каноне по-прежнему одна).
func TestApplyReplayNoSecondPosition(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	fresh := createPosition(t, positions, seg, store.PositionStatusOpen)
	seedHeld(seg, fresh)

	// Повторная доставка того же FILLED-факта (реплей при переподключении).
	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(fresh.ID, "BUY", orders.OrderStatus_ORDER_STATUS_FILLED, 5)))
	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(fresh.ID, "BUY", orders.OrderStatus_ORDER_STATUS_FILLED, 5)))

	seg.segMu.Lock()
	held := seg.bySymbol[testSymbol]
	seg.segMu.Unlock()
	require.Len(t, held, 1, "реплей не создаёт вторую позицию")
}

// TestApplyClosedRedeliveryNoOp — терминально-закрытая позиция: повторная доставка → no-op (без паники,
// без ошибки, без регресса).
func TestApplyClosedRedeliveryNoOp(t *testing.T) {
	seg, positions := newTestBook()
	ctx := context.Background()
	fresh := createPosition(t, positions, seg, store.PositionStatusClosed) // в faker можно создать сразу closed

	require.NoError(t, seg.book.ApplyOrderState(ctx, orderEvent(fresh.ID, "SELL", orders.OrderStatus_ORDER_STATUS_FILLED, 5)))
	stored, _ := positions.GetPositionByID(ctx, fresh.ID)
	require.Equal(t, store.PositionStatusClosed, stored.Status, "закрытая позиция не трогается")
}

// TestReconcileFromOrdersFallback — AC-HAPPY-STREAM.8/треб. 29: fallback GetOrders применяет пропущенные
// события той же монотонной логикой (в т.ч. заявку вчерашнего дня — дата не участвует).
func TestReconcileFromOrdersFallback(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	fo := newFakeOrders()
	seg := newTestBookFull(positions, lo, fo)
	ctx := context.Background()

	// opening-позиция робота.
	fresh := createPosition(t, positions, seg, store.PositionStatusOpening)
	seedHeld(seg, fresh)
	fo.orders = []BrokerOrder{brokerOrder("robot-1", fresh.ID, "o-1", orders.OrderStatus_ORDER_STATUS_FILLED)}

	require.NoError(t, seg.book.ReconcileFromOrders(ctx, "account-1"))
	require.NoError(t, seg.book.ReconcileFromOrdersForCatchUp(ctx, "account-1"), "coordinator применяет факт через общий идемпотентный путь со строгой атрибуцией")

	stored, _ := positions.GetPositionByID(ctx, fresh.ID)
	require.Equal(t, store.PositionStatusOpen, stored.Status, "fallback GetOrders подтверждает open")
}

// TestBrokerOrderToEvent_CarriesOrderIDAndRawExecID сохраняет OrderId для order identity и raw ExecId
// операции GetOrders только как диагностический контекст.
func TestBrokerOrderToEvent_CarriesOrderIDAndRawExecID(t *testing.T) {
	ev := brokerOrderToEvent("acc-1", BrokerOrder{
		ID:     "bo-id-1",
		ExecID: "bo-exec-1",
	})
	require.Equal(t, "bo-id-1", ev.OrderID)
	require.Equal(t, "bo-exec-1", ev.ExecID)
}

// ——— Баг №3 (t-42): сегмент создаётся по валидной метке с подтверждением позиции ———

// TestApplyOrderState_UnknownRobotCreatesSegmentForRealPosition — AC-HAPPY.5: событие с валидной меткой,
// сегмента робота ещё нет, но позиция есть в БД с RobotID == robotID → сегмент создан, событие применено
// монотонно (opening → open через MarkOpen, а не потеряно в ignored).
func TestApplyOrderState_UnknownRobotCreatesSegmentForRealPosition(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	fo := newFakeOrders()
	// Сегмент НЕ создаём заранее (эмуляция prereplay-события до старта фасада).
	book := NewPositionBook("account-1", positions, lo, fo, testRisk(), nil, zap.NewNop())
	ctx := context.Background()

	p := &store.FinamPosition{
		RobotID: "robot-1", Symbol: testSymbol, Side: "BUY",
		Status: store.PositionStatusOpening, Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, p))

	ev := events.OrderStateEvent{AccountID: "account-1",
		Comment:        "robot-1:" + p.ID + ":BUY",
		OrderID:        "o-1",
		Status:         orders.OrderStatus_ORDER_STATUS_FILLED,
		FilledQuantity: observedFillInt(2),
	}
	require.NoError(t, book.ApplyOrderState(ctx, ev))
	applied, err := book.ApplyOrderStateForCatchUp(ctx, ev)
	require.NoError(t, err)
	require.True(t, applied, "атрибутируемый факт принят catch-up")

	require.True(t, book.hasRobot("robot-1"), "сегмент создан по подтверждённой позиции (баг №3)")
	require.Equal(t, 1, positions.countMarkOpen, "событие применено монотонно (opening → open), не потеряно")
}

// TestApplyOrderState_UnknownRobotIgnoredForMissingPosition — AC-EDGE.3: позиции в БД нет → прежний
// `ignored`, сегмент НЕ создан (защита от мусорных меток сохранена).
func TestApplyOrderState_UnknownRobotIgnoredForMissingPosition(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	fo := newFakeOrders()
	book := NewPositionBook("account-1", positions, lo, fo, testRisk(), nil, zap.NewNop())
	ctx := context.Background()

	ev := events.OrderStateEvent{AccountID: "account-1",
		Comment:        "robot-1:pos-missing:BUY",
		OrderID:        "o-1",
		Status:         orders.OrderStatus_ORDER_STATUS_FILLED,
		FilledQuantity: observedFillInt(2),
	}
	require.NoError(t, book.ApplyOrderState(ctx, ev))
	applied, err := book.ApplyOrderStateForCatchUp(ctx, ev)
	require.NoError(t, err)
	require.False(t, applied, "неатрибутируемый факт должен сделать catch-up неполным")

	require.False(t, book.hasRobot("robot-1"), "сегмент не создан для отсутствующей позиции")
	require.Equal(t, 0, positions.countMarkOpen)
}

// TestApplyOrderState_UnknownRobotIgnoredForForeignRobot — AC-EDGE.3: позиция есть, но RobotID != robotID
// метки → `ignored`, чужому роботу сегмент не плодится.
func TestApplyOrderState_UnknownRobotIgnoredForForeignRobot(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	fo := newFakeOrders()
	book := NewPositionBook("account-1", positions, lo, fo, testRisk(), nil, zap.NewNop())
	ctx := context.Background()

	p := &store.FinamPosition{
		RobotID: "robot-OTHER", Symbol: testSymbol, Side: "BUY",
		Status: store.PositionStatusOpening, Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, p))
	lo.addAttrOrder(p.ID, "o-1", "BUY", p.RobotID, 0)

	ev := events.OrderStateEvent{AccountID: "account-1",
		Comment:        "robot-1:" + p.ID + ":BUY", // метка от другого робота
		OrderID:        "o-1",
		Status:         orders.OrderStatus_ORDER_STATUS_FILLED,
		FilledQuantity: observedFillInt(2),
	}
	err := book.ApplyOrderState(ctx, ev)
	require.ErrorIs(t, err, types.ErrIdentityConflict)
	var identityErr *types.IdentityError
	require.ErrorAs(t, err, &identityErr)
	require.NotNil(t, identityErr.Diagnostics)
	require.Equal(t, "account-1", identityErr.Diagnostics.AccountID)
	require.Equal(t, p.ID, identityErr.Diagnostics.PositionID)
	require.Equal(t, "o-1", identityErr.Diagnostics.IncomingOrderID)
	require.Equal(t, "o-1", identityErr.Diagnostics.CanonicalOrderID)
	require.NotEmpty(t, identityErr.Diagnostics.IdentityID)
	require.Equal(t, "robot-1", identityErr.Diagnostics.RobotID)
	require.Equal(t, "robot_id", identityErr.Diagnostics.MismatchField)
	require.Equal(t, "robot-1", identityErr.Diagnostics.ExpectedValue)
	require.Equal(t, "robot-OTHER", identityErr.Diagnostics.ActualValue)

	require.False(t, book.hasRobot("robot-1"), "чужому роботу сегмент не создаётся")
	require.Equal(t, 0, positions.countMarkOpen)
}

// TestApplyOrderState_RaceSegmentPrecreatedByFacade — AC-HAPPY.6: сегмент уже создан фасадом → повторное
// применение через тот же сегмент идемпотентно/монотонно, позиция не задваивается.
func TestApplyOrderState_RaceSegmentPrecreatedByFacade(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	fo := newFakeOrders()
	book := NewPositionBook("account-1", positions, lo, fo, testRisk(), nil, zap.NewNop())
	ctx := context.Background()

	// Фасад заранее создал сегмент робота (штатный старт).
	seg := book.Segment("robot-1")
	seg.SetRunID("run-1")

	p := &store.FinamPosition{
		RobotID: "robot-1", Symbol: testSymbol, Side: "BUY",
		Status: store.PositionStatusOpening, Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, p))

	ev := events.OrderStateEvent{AccountID: "account-1",
		Comment:        "robot-1:" + p.ID + ":BUY",
		OrderID:        "o-1",
		Status:         orders.OrderStatus_ORDER_STATUS_FILLED,
		FilledQuantity: observedFillInt(2),
	}
	require.NoError(t, book.ApplyOrderState(ctx, ev))
	require.NoError(t, book.ApplyOrderState(ctx, ev)) // повторное применение (реплей/stale)

	require.Equal(t, 1, positions.countMarkOpen, "повтор события не задваивает переход (монотонность)")
	seg.segMu.Lock()
	require.Len(t, seg.byPos, 1, "позиция одна в каноне сегмента (не задвоена)")
	seg.segMu.Unlock()
}

// TestApplyOrderState_UnknownRobotGetByIDFailure — AC-ERR.1: сбой GetPositionByID → ошибка (не тихое
// `ignored`), событие не теряется.
func TestApplyOrderState_UnknownRobotGetByIDFailure(t *testing.T) {
	positions := newFakePositions()
	lo := newFakeLocalOrders()
	fo := newFakeOrders()
	book := NewPositionBook("account-1", positions, lo, fo, testRisk(), nil, zap.NewNop())
	ctx := context.Background()

	positions.failGetByID = errors.New("boom")
	ev := events.OrderStateEvent{AccountID: "account-1", Comment: "robot-1:pos-1:BUY", OrderID: "o-1", Status: orders.OrderStatus_ORDER_STATUS_FILLED}
	require.Error(t, book.ApplyOrderState(ctx, ev), "сбой чтения позиции возвращается ошибкой (AC-ERR.1)")
}

func TestApplyOrderState_IgnoresExecIDAndUsesOrderIDForFill(t *testing.T) {
	positions, local := newFakePositions(), newFakeLocalOrders()
	seg := newTestBookFull(positions, local, newFakeOrders())
	p := &store.FinamPosition{RobotID: seg.robotID, Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpening, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(context.Background(), p))
	seedHeld(seg, p)
	local.addAttrOrder(p.ID, "canonical-O", "BUY", p.RobotID, 0)
	local.orders[p.ID][0].ExecID = "placement-operation-E"

	ev := events.OrderStateEvent{AccountID: "account-1", OrderID: "canonical-O", ExecID: "order-stream-operation-E",
		Comment: p.RobotID + ":" + p.ID + ":BUY", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(2))}
	require.NoError(t, seg.book.ApplyOrderState(context.Background(), ev))
	require.Equal(t, store.PositionStatusOpen, positions.pos[p.ID].Status)
	require.True(t, local.orders[p.ID][0].FilledQuantity.Equal(decimal.NewFromInt(2)))
	require.Equal(t, "placement-operation-E", local.orders[p.ID][0].ExecID, "source ExecId must not become an alias")
}

func TestApplyOrderState_MissingOrderIDIsIgnored(t *testing.T) {
	positions, local := newFakePositions(), newFakeLocalOrders()
	seg := newTestBookFull(positions, local, newFakeOrders())
	p := &store.FinamPosition{RobotID: seg.robotID, Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpening, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(context.Background(), p))
	seedHeld(seg, p)
	local.addAttrOrder(p.ID, "canonical-O", "BUY", p.RobotID, 0)
	ev := events.OrderStateEvent{AccountID: "account-1", ExecID: "operation-E", Comment: p.RobotID + ":" + p.ID + ":BUY",
		Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(2))}
	require.NoError(t, seg.book.ApplyOrderState(context.Background(), ev))
	require.Equal(t, store.PositionStatusOpening, positions.pos[p.ID].Status)
	require.True(t, local.orders[p.ID][0].FilledQuantity.IsZero())
}

func TestReconcileFromOrders_MissingOrderIDPreflightDoesNotPartiallyApply(t *testing.T) {
	positions, local := newFakePositions(), newFakeLocalOrders()
	fo := newFakeOrders()
	seg := newTestBookFull(positions, local, fo)
	p := createPosition(t, positions, seg, store.PositionStatusOpening)
	seedHeld(seg, p)
	seg.resetReconciled()
	fo.orders = []BrokerOrder{
		{ID: "valid-O", Comment: seg.robotID + ":" + p.ID + ":BUY", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(1))},
		{ExecID: "operation-E", Comment: seg.robotID + ":" + p.ID + ":BUY", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(2))},
	}
	err := seg.book.ReconcileFromOrders(context.Background(), "account-1")
	require.ErrorContains(t, err, "without OrderId")
	require.Equal(t, store.PositionStatusOpening, positions.pos[p.ID].Status, "preflight must run before applying any snapshot row")
	require.Empty(t, local.known, "preflight must not persist evidence for preceding valid rows")
	require.Zero(t, positions.countMarkOpen)
	seg.segMu.Lock()
	reconciled := seg.reconciled[testSymbol]
	seg.segMu.Unlock()
	require.False(t, reconciled)
}

func TestReconcileFromOrdersForCatchUp_MissingOrderIDPreflightDoesNotPartiallyApply(t *testing.T) {
	positions, local := newFakePositions(), newFakeLocalOrders()
	fo := newFakeOrders()
	seg := newTestBookFull(positions, local, fo)
	p := createPosition(t, positions, seg, store.PositionStatusOpening)
	seedHeld(seg, p)
	seg.resetReconciled()
	fo.orders = []BrokerOrder{
		{ID: "valid-O", Comment: seg.robotID + ":" + p.ID + ":BUY", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(1))},
		{ExecID: "operation-E", Comment: seg.robotID + ":" + p.ID + ":BUY", Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(decimal.NewFromInt(2))},
	}

	err := seg.book.ReconcileFromOrdersForCatchUp(context.Background(), "account-1")
	require.ErrorContains(t, err, "without OrderId")
	require.Equal(t, store.PositionStatusOpening, positions.pos[p.ID].Status, "preflight must run before applying any catch-up row")
	require.Empty(t, local.known, "preflight must not persist evidence for preceding valid rows")
	require.Zero(t, positions.countMarkOpen)
	seg.segMu.Lock()
	reconciled := seg.reconciled[testSymbol]
	seg.segMu.Unlock()
	require.False(t, reconciled)
}
