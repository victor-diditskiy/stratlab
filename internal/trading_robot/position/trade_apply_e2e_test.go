// trade_apply_e2e_test.go — сквозной e2e трейд-ленты на РЕАЛЬНОЙ БД (t-34, task-6.2, AC-HAPPY.1/2/5/6/7/8,
// треб. 8/20 «единый автор метрик»): сигнал → draft(opening) с signal_entry_price+size → заявка (order) →
// трейд входа (ApplyTrade, атрибуция по order_id) → закрытие (signal_exit_price, ClosePosition метрик НЕ
// пишет) → пересчёт profit/slippage на закрытии → поздний трейд догон (пересчёт задним числом).
//
// Путь — полный, через воркера фасада (AsyncBus → сегмент → Executor), реальный store (finam_positions,
// finam_orders, finam_trades). Открывается только при TEST_DATABASE_URL (репо-конвенция), иначе skip.
package position

import (
	"context"
	"fmt"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/executor"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// e2ePlacer — фейк брокера для e2e: мгновенный FILLED, УНИКАЛЬНЫЙ order_id по стороне заявки (в отличие от
// dbPlacer с одинаковым id) — открывающая (BUY) и закрывающая (SELL) заявки имеют разные order_id, чтобы
// классификация вход/выход по open/close_order_id работала честно.
type e2ePlacer struct{ accountID string }

func (e2ePlacer) PlaceOrderWithComment(_ context.Context, accountID string, side v1.Side, symbol string, size decimal.Decimal, _ string) (*orders.Order, *orders.OrderState, error) {
	orderID := fmt.Sprintf("o-%s-%s", side.String(), symbol)
	return &orders.Order{
			Side: side, Symbol: symbol, Quantity: &decimalpb.Decimal{Value: size.String()},
		}, &orders.OrderState{
			OrderId: orderID, Status: orders.OrderStatus_ORDER_STATUS_FILLED,
			ExecutedQuantity: &decimalpb.Decimal{Value: size.String()}, TransactAt: timestamppb.Now(),
		}, nil
}

// e2eOpenSig — открывающий сигнал с close-ценой свечи (universal_classic, task-3.1): signal_entry_price.
func e2eOpenSig(robotID, symbol string, requestID uuid.UUID, price float64) *events.StrategySignal {
	return &events.StrategySignal{Intent: events.IntentOpen, Symbol: symbol, Side: v1.Side_SIDE_BUY,
		RequestID: requestID, RobotID: robotID, Price: &price}
}

// e2eCloseSig — закрывающий сигнал с close-ценой решения: signal_exit_price (ПРИНЯТЫЙ), N5 (PositionID).
func e2eCloseSig(robotID, positionID, symbol string, requestID uuid.UUID, price float64) *events.StrategySignal {
	return &events.StrategySignal{Intent: events.IntentClose, Symbol: symbol, Side: v1.Side_SIDE_SELL,
		RequestID: requestID, RobotID: robotID, PositionID: positionID, Price: &price}
}

// TestE2E_TradeLens_FullFlow — AC-HAPPY.1/2/5/6/7/8 + «единый автор метрик» (треб. 8/20): полный путь
// сигнал→заявка→трейд→закрытие→догон на реальной БД.
func TestE2E_TradeLens_FullFlow(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	ordStore := store.NewOrderStore(db)
	trades := store.NewTradeStore(db)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "db-e2e-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
		Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run, err := st.Runs.AcquireRun(ctx, "account-1", robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_trades WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id=$1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id=$1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM position_events WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id=$1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_positions WHERE robot_id=$1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM robot_runs WHERE id=$1`, run.ID)
		_ = st.Robots.Delete(ctx, "account-1", robot.ID)
	})

	asyncBus := events.NewAsyncBus(ctx, zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(ctx, 3*time.Second) })
	ex, err := executor.NewExecutor(e2ePlacer{accountID: "account-1"}, ordStore, zap.NewNop())
	require.NoError(t, err)
	book := NewPositionBook("account-1", BindPositionStore("account-1", positions), BindLocalOrders("account-1", ordStore), dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	book.SetTradeStore(BindTradesStore("account-1", trades))
	f := NewRobotPositionFacade(book, asyncBus, ex, robot.ID, robot.Name, "account-1", zap.NewNop())
	f.SetRunID(run.ID)
	require.NoError(t, f.Start())

	// (1) Open: сигнал с ценой 100 → draft(opening) с signal_entry_price + size (risk: 4), заявка размещена
	// (e2ePlacer FILLED) → позиция открыта (AC-HAPPY.2).
	require.NoError(t, asyncBus.Publish(ctx, e2eOpenSig(robot.ID, testSymbol, uuid.New(), 100)))
	// Воркер размещает заявку и ставит opening (single-author: финальный open подтверждает СТРИМ заявок).
	// Ожидаем opening с size и signal_entry_price (open_order_id появится только при MarkOpen из стрима).
	var openPos *store.FinamPosition
	require.Eventually(t, func() bool {
		ps, err := positions.GetHeldPositionsByRobot(ctx, "account-1", robot.ID)
		if err != nil || len(ps) != 1 {
			return false
		}
		pp := ps[0]
		if pp.SignalEntryPrice == nil {
			return false
		}
		openPos = pp
		return true
	}, 5*time.Second, 20*time.Millisecond, "размещение ставит opening с signal_entry_price")
	require.NotNil(t, openPos.Size)
	require.True(t, openPos.Size.Equal(decimal.NewFromInt(4)), "size из риск-слоя")
	require.Equal(t, 100.0, *openPos.SignalEntryPrice, "draft хранит signal_entry_price = close-цена")
	// Реальный биржевой id открывающей заявки — из персистентного finam_orders (executor сохранил её по
	// position_id). Стрим заявок атрибутируется по этому id (localOrders.GetOrderByID) либо метке.
	// MarkOpening происходит до RPC, поэтому сначала отдельно дожидаемся окончания executor persistence.
	require.Eventually(t, func() bool {
		orders, readErr := ordStore.GetOrdersByPositionID(ctx, "account-1", openPos.ID)
		return readErr == nil && len(orders) == 1
	}, 5*time.Second, 20*time.Millisecond, "accepted executor result persists the opening order")
	posOrders, err := ordStore.GetOrdersByPositionID(ctx, "account-1", openPos.ID)
	require.NoError(t, err)
	require.Len(t, posOrders, 1, "размещённая открывающая заявка персистентна (finam_orders)")
	openOrderID := posOrders[0].OrderID
	require.NotEmpty(t, openOrderID)
	label := robot.ID + ":" + openPos.ID + ":BUY"

	// Подтверждение открытия СТРИМОМ заявок (single-author, AC-HAPPY.1): открывающая заявка FILLED → open.
	require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{
		AccountID: "account-1", OrderID: openOrderID, Comment: label,
		Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(*openPos.Size),
	}))
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		return err == nil && p != nil && p.Status == store.PositionStatusOpen
	}, 3*time.Second, 20*time.Millisecond, "подтверждено open стримом заявок")
	openPos, _ = positions.GetPositionByID(ctx, "account-1", openPos.ID)

	// (2) Трейд входа (ApplyTrade, атрибуция по order_id → локальная finam_orders): позиция ещё открыта →
	// трейд сохраняется, агрегаты NULL (AC-EDGE.3).
	require.NoError(t, book.ApplyTrade(ctx, tradeEvent("e2e-e1", openOrderID, label, 100, 4, v1.Side_SIDE_BUY)))
	tr, err := trades.FindByPositionID(ctx, "account-1", openPos.ID)
	require.NoError(t, err)
	require.Len(t, tr, 1, "трейд входа в трейд-ленте")
	stOpen, _ := positions.GetPositionByID(ctx, "account-1", openPos.ID)
	require.Nil(t, stOpen.EntryFillPrice, "агрегаты NULL до закрытия")

	// (3) Close: сигнал с ценой 200 → signal_exit_price на принятом close-сигнале; воркер размещает
	// закрывающую заявку → closing. Финальный closed подтверждает стрим заявок (single-author).
	require.NoError(t, asyncBus.Publish(ctx, e2eCloseSig(robot.ID, openPos.ID, testSymbol, uuid.New(), 200)))
	var closing *store.FinamPosition
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		if err != nil || p == nil || p.Status != store.PositionStatusClosing || p.CloseOrderID == nil {
			return false
		}
		closing = p
		return true
	}, 5*time.Second, 20*time.Millisecond, "close-сигнал переводит позицию в closing с close_order_id")
	require.NotNil(t, closing.SignalExitPrice, "signal_exit_price записан на принятом close-сигнале")
	require.Equal(t, 200.0, *closing.SignalExitPrice)

	// Подтверждение закрытия стримом: закрывающая заявка FILLED → closed (ClosePosition метрик НЕ пишет —
	// единый автор трейд-лента, треб. 8/20).
	closeOrderID := *closing.CloseOrderID
	closeSide := opposite(closing.Side)
	require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{
		AccountID: "account-1", OrderID: closeOrderID, Comment: robot.ID + ":" + openPos.ID + ":" + closeSide,
		Status: orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(*closing.Size),
	}))
	var closedPos *store.FinamPosition
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		if err != nil || p == nil || p.Status != store.PositionStatusClosed {
			return false
		}
		closedPos = p
		return true
	}, 3*time.Second, 20*time.Millisecond, "закрытие переводит позицию в closed стримом заявок")
	// Единый автор (треб. 8/20): при переходе closed точка (б) recalc пересчитывает агрегаты из трейд-ленты.
	// В ленте пока только входной трейд 4@100 → EntryFillPrice backfill=100, а Exit/Profit ещё NULL
	// (выходных трейдов нет). ClosePosition сам метрик НЕ пишет.
	require.NotNil(t, closedPos.EntryFillPrice, "entry backfilled из трейд-ленты на закрытии")
	require.InEpsilon(t, 100.0, *closedPos.EntryFillPrice, 1e-9, "entry VWAP=100 из трейд-ленты")
	require.Nil(t, closedPos.ExitFillPrice, "выход ещё не применён → ExitFillPrice NULL")
	require.Nil(t, closedPos.Profit, "profit считает только трейд-лента на пересчёте")

	// (4) Трейд выхода (ApplyTrade по close_order_id) → точка пересчёта «догон»: частичный выход 3/4 —
	// ExitFill=200, profit=(200-100)*3=300 (неполнота → эскалации нет, AC-EDGE.13/треб.19).
	require.NoError(t, book.ApplyTrade(ctx,
		tradeEvent("e2e-x1", closeOrderID, robot.ID+":"+openPos.ID+":SELL", 200, 3, v1.Side_SIDE_SELL)))
	final, _ := positions.GetPositionByID(ctx, "account-1", openPos.ID)
	require.NotNil(t, final.EntryFillPrice)
	require.InEpsilon(t, 100.0, *final.EntryFillPrice, 1e-9, "entry VWAP=100")
	require.NotNil(t, final.ExitFillPrice)
	require.InEpsilon(t, 200.0, *final.ExitFillPrice, 1e-9, "exit VWAP=200")
	require.NotNil(t, final.Profit)
	require.InEpsilon(t, (200.0-100.0)*3, *final.Profit, 1e-6, "long profit=(exit−entry)·qty_filled(частичного выхода)")
	require.NotNil(t, final.SlippageEntry)
	require.InDelta(t, 0.0, *final.SlippageEntry, 1e-9, "slippage entry=|100−100|")
	require.NotNil(t, final.SlippageExit)
	require.InDelta(t, 0.0, *final.SlippageExit, 1e-9, "slippage exit=|200−200|")

	// (5) Поздний трейд после закрытия (догон, AC-HAPPY.8): догоняющий трейд выхода 1/4 → полный выход 4/4;
	// полнота закрывающей сходится (Σ exit == filled) → финал пересчитан задним числом; вход 4 == выход 4,
	// эскалации нет. Единый автор финала — трейд-лента.
	require.NoError(t, book.ApplyTrade(ctx,
		tradeEvent("e2e-x2", closeOrderID, robot.ID+":"+openPos.ID+":SELL", 200, 1, v1.Side_SIDE_SELL)))
	afterCatchup, _ := positions.GetPositionByID(ctx, "account-1", openPos.ID)
	require.NotNil(t, afterCatchup.EntryFillPrice)
	require.NotNil(t, afterCatchup.ExitFillPrice)
	require.NotNil(t, afterCatchup.Profit)
	require.InEpsilon(t, 200.0, *afterCatchup.ExitFillPrice, 1e-9, "догон не меняет VWAP выхода")
	require.InEpsilon(t, (200.0-100.0)*4, *afterCatchup.Profit, 1e-6, "догон считает финал по полному выходу 4")
}

func (p e2ePlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}
