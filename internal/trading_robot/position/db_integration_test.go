// db_integration_test.go — интеграционный тест торгового пути робота на async-воркере с РЕАЛЬНОЙ БД
// (phase-4, task-4.1): open/close через воркера с фактическим персистом позиций и заявок в PostgreSQL.
//
// Открывается только при установленной TEST_DATABASE_URL (репо-конвенция: мигрированная тестовая БД),
// иначе тест пропускается. Для конкурентного сандбокса без БД это стандартный gated-тест.
package position

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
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

	_ "github.com/lib/pq"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/executor"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/order_management"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// setupDBTestDB открывает реальную тестовую БД (мигрированную) и возвращает store + *sql.DB для
// очистки данных, созданных тестом. Пусто TEST_DATABASE_URL / short mode → skip (репо-конвенция).
func setupDBTestDB(t *testing.T) (*store.Store, *sql.DB) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping DB integration test in short mode")
	}
	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	_, _ = db.Exec(`UPDATE finam_positions SET open_order_identity_id=NULL,close_order_identity_id=NULL WHERE account_id='account-1'`)
	_, _ = db.Exec(`UPDATE finam_order_identities SET primary_order_row_id=NULL WHERE account_id='account-1'`)
	_, _ = db.Exec(`DELETE FROM finam_trades WHERE account_id='account-1'`)
	_, _ = db.Exec(`DELETE FROM finam_orders WHERE account_id='account-1'`)
	_, _ = db.Exec(`DELETE FROM finam_order_identities WHERE account_id='account-1'`)
	t.Cleanup(func() { _ = db.Close() })
	return store.NewStore(db), db
}

func TestDB_T65_Runtime_AC_DATA_006(t *testing.T) {
	dsn := testdb.URL(t)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	ctx := context.Background()
	accountID := "t65-ambient-" + uuid.NewString()
	stores := store.NewStore(db)
	robot, err := stores.Robots.CreateOrGetByName(ctx, accountID, &store.Robot{
		Name: "t65-ambient-" + uuid.NewString(), StrategyType: "T65", Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run, err := stores.Runs.AcquireRun(ctx, accountID, robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	positions := store.NewPositionStore(db)
	position := &store.FinamPosition{AccountID: accountID, RobotID: robot.ID, RunID: &run.ID, Symbol: testSymbol,
		Side: "BUY", Status: store.PositionStatusOpen, OpenedAt: time.Now().UTC(), Exchange: "test"}
	require.NoError(t, positions.CreatePosition(ctx, accountID, position))
	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM position_events WHERE position_id=$1`, position.ID); err != nil {
			t.Errorf("delete fixture events: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM finam_positions WHERE account_id=$1 AND id=$2`, accountID, position.ID); err != nil {
			t.Errorf("delete fixture position: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM robot_runs WHERE id=$1 AND robot_id=$2`, run.ID, robot.ID); err != nil {
			t.Errorf("delete fixture run: %v", err)
		}
		if err := stores.Robots.Delete(ctx, accountID, robot.ID); err != nil {
			t.Errorf("delete fixture robot: %v", err)
		}
	})
	beforeEvents, err := positions.GetPositionEventsByPositionID(ctx, accountID, position.ID)
	require.NoError(t, err)

	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	ambient := store.WithTx(ctx, tx)
	result, err := positions.ApplyPositionCommitted(ambient, accountID, store.PositionTransitionCommand{
		PositionID: position.ID, RobotID: robot.ID, Operation: store.PositionTransitionMarkFailed, Reason: "must be rejected",
	})
	require.ErrorIs(t, err, store.ErrPositionAmbientTransaction)
	require.Empty(t, result.Kind)
	require.Nil(t, result.Position)
	book := NewPositionBook(accountID, BindPositionStore(accountID, positions), BindLocalOrders(accountID, store.NewOrderStore(db)), dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	require.ErrorIs(t, book.ApplyOrderState(ambient, events.OrderStateEvent{}), store.ErrPositionAmbientTransaction)
	var status string
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT status FROM finam_positions WHERE account_id=$1 AND id=$2`, accountID, position.ID).Scan(&status))
	require.Equal(t, store.PositionStatusOpen, status)
	require.NoError(t, tx.Commit(), "caller retains commit ownership after runtime refusal")
	rollbackTx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	require.ErrorIs(t, book.ApplyTrade(store.WithTx(ctx, rollbackTx), nil), store.ErrPositionAmbientTransaction)
	require.NoError(t, rollbackTx.Rollback(), "caller retains rollback ownership after runtime refusal")

	afterEvents, err := positions.GetPositionEventsByPositionID(ctx, accountID, position.ID)
	require.NoError(t, err)
	require.Equal(t, beforeEvents, afterEvents, "ambient refusal must not append audit")
	stored, err := positions.GetPositionByID(ctx, accountID, position.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusOpen, stored.Status)
	committed, err := BindPositionStore(accountID, positions).ApplyPositionCommitted(ctx, store.PositionTransitionCommand{
		PositionID: position.ID, RobotID: robot.ID, Operation: store.PositionTransitionMarkFailed, Reason: "owned commit",
	})
	require.NoError(t, err)
	require.Equal(t, store.PositionTransitionChanged, committed.Kind)
	require.NotNil(t, committed.Position)
	require.Equal(t, store.PositionStatusFailed, committed.Position.Status)
	stored, err = positions.GetPositionByID(ctx, accountID, position.ID)
	require.NoError(t, err)
	require.Equal(t, committed.Position, stored, "successful bound API exposes only the committed authoritative snapshot")
}

// dbPlacer — фейк брокера (orderPlacer Executor'а): немедленный FILLED-статус, фиксирует comment.
type dbPlacer struct {
	accountID string
	mu        sync.Mutex
	n         int
}

func (p *dbPlacer) PlaceOrderWithComment(_ context.Context, accountID string, side v1.Side, symbol string, size decimal.Decimal, comment string) (*orders.Order, *orders.OrderState, error) {
	p.mu.Lock()
	p.n++
	n := p.n
	p.mu.Unlock()
	return &orders.Order{
			Side:     side,
			Symbol:   symbol,
			Quantity: &decimalpb.Decimal{Value: "1"},
		}, &orders.OrderState{
			OrderId:          fmt.Sprintf("db-order-%s-%d", symbol, n),
			Status:           orders.OrderStatus_ORDER_STATUS_FILLED,
			ExecutedQuantity: &decimalpb.Decimal{Value: "1"},
			TransactAt:       timestamppb.Now(),
		}, nil
}

type t58ExactPlacer struct{}

func (t58ExactPlacer) ValidateAccount(string) error { return nil }

func (t58ExactPlacer) PlaceOrderWithComment(_ context.Context, _ string, side v1.Side, symbol string, size decimal.Decimal, _ string) (*orders.Order, *orders.OrderState, error) {
	fill := "0.1234567"
	return &orders.Order{Side: side, Symbol: symbol, Quantity: &decimalpb.Decimal{Value: size.String()}},
		&orders.OrderState{OrderId: "t58-exact-" + uuid.NewString(), Status: orders.OrderStatus_ORDER_STATUS_FILLED,
			ExecutedQuantity: &decimalpb.Decimal{Value: fill}, TransactAt: timestamppb.Now()}, nil
}

func TestT58RoundTripPlaceStoreIndependentReadAndRecoveryProjection(t *testing.T) {
	st, db := setupDBTestDB(t)
	ctx := context.Background()
	positions := store.NewPositionStore(db)
	orderStore := store.NewOrderStore(db)
	account := "account-1"
	robot, err := st.Robots.CreateOrGetByName(ctx, account, &store.Robot{
		Name: "t58-roundtrip-" + uuid.NewString()[:8], StrategyType: "T58", Symbol: testSymbol,
		Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run, err := st.Runs.AcquireRun(ctx, account, robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	fill := decimal.RequireFromString("0.1234567")
	position := &store.FinamPosition{RobotID: robot.ID, RunID: &run.ID, Symbol: testSymbol, Side: "BUY",
		Status: store.PositionStatusDraft, Exchange: "finam", Size: &fill}
	require.NoError(t, positions.CreatePosition(ctx, account, position))
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id=$1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM position_events WHERE position_id=$1`, position.ID)
		_, _ = db.Exec(`DELETE FROM finam_positions WHERE id=$1`, position.ID)
		_, _ = db.Exec(`DELETE FROM robot_runs WHERE id=$1`, run.ID)
		_ = st.Robots.Delete(ctx, account, robot.ID)
	})

	ex, err := executor.NewExecutor(t58ExactPlacer{}, orderStore, zap.NewNop())
	require.NoError(t, err)
	request := &events.ExecutionRequest{AccountID: account, RequestID: uuid.New(), PositionID: position.ID,
		RobotID: robot.ID, RunID: run.ID, Symbol: testSymbol, Side: v1.Side_SIDE_BUY, Size: fill}
	result, err := ex.Place(ctx, request)
	require.NoError(t, err)
	require.True(t, result.Success)
	require.True(t, result.FilledQuantity.Present)
	require.True(t, result.FilledQuantity.Value.Equal(fill))

	independentDB, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, independentDB.Close()) })
	readOrder, err := store.NewOrderStore(independentDB).GetOrderByID(ctx, account, result.OrderID, result.OrderRef.ExecID)
	require.NoError(t, err)
	require.NotNil(t, readOrder)
	require.True(t, readOrder.FilledQuantityPresent)
	require.True(t, readOrder.FilledQuantity.Equal(fill))
	known, err := store.NewOrderIdentityStore(independentDB).LookupKnownOrder(ctx, account, result.OrderID, result.OrderRef.ExecID)
	require.NoError(t, err)
	require.True(t, known.ObservedFilledQuantity.Present)
	require.True(t, known.ObservedFilledQuantity.Value.Equal(fill))

	book := NewPositionBook(account, BindPositionStore(account, positions), BindLocalOrders(account, orderStore), dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	segment := book.Segment(robot.ID)
	projected := segment.knownOrderToBrokerOrder(position, *known)
	require.True(t, projected.FilledQuantity.Present)
	require.True(t, projected.FilledQuantity.Value.Equal(fill), "recovery projection preserves exact optional decimal")
	require.NoError(t, positions.MarkOpenRef(ctx, account, position.ID, result.OrderRef, time.Now().UTC()))
	restarted := NewPositionBook(account, BindPositionStore(account, positions), BindLocalOrders(account, orderStore), dbOrdersReader{}, testRisk(), nil, zap.NewNop()).Segment(robot.ID)
	require.NoError(t, restarted.RestorePositions(ctx, run.ID, account, testSymbol))
	restored := restarted.GetPosition(testSymbol)
	require.NotNil(t, restored)
	require.Equal(t, position.ID, restored.ID)
}

// dbOrdersReader — ordersReader для PositionBook (восстановление, в этом тесте не используется): пустой.
type dbOrdersReader struct{}

func (dbOrdersReader) GetOrders(context.Context, string) ([]BrokerOrder, error) { return nil, nil }

// TestDB_AsyncWorker_OpenClosePersist — AC-HAPPY.6/7: полный путь open→close через воркера робота
// (AsyncBus → фасад → сегмент → Executor inline → применение) с РЕАЛЬНЫМ персистом позиции и заявки в БД:
//   - после open в БД — строка finam_positions (status open) + finam_orders (свазана position_id);
//   - после close — позиция переведена в closed, из in-memory канона удалена.
func TestDB_AsyncWorker_OpenClosePersist(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	ordStore := store.NewOrderStore(db)
	trades := store.NewTradeStore(db)
	ctx := context.Background()

	// Регистрируем робота (избегаем возможных FK robot_id → robots).
	robot, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "db-robot-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
		Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	// Создаём реальный запуск: finam_positions.run_id и finam_orders.run_id — UUID с FK на robot_runs.
	// lease-off (owner="", ttl=0 → NULL lease) — позиционный путь без lease-протокола.
	run, err := st.Runs.AcquireRun(ctx, "account-1", robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err) // AcquireRun заполняет run.ID
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id = $1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM position_events WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id = $1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_positions WHERE robot_id = $1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM robot_runs WHERE id = $1`, run.ID)
		_ = st.Robots.Delete(ctx, "account-1", robot.ID)
	})

	// Композиция (как в main): общий Executor inline + фасад, владеющий воркером.
	asyncBus := events.NewAsyncBus(ctx, zap.NewNop())
	defer asyncBus.Close(ctx, 3*time.Second)
	ex, err := executor.NewExecutor(&dbPlacer{accountID: "account-1"}, ordStore, zap.NewNop())
	require.NoError(t, err)
	book := NewPositionBook("account-1", BindPositionStore("account-1", positions), BindLocalOrders("account-1", ordStore), dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	book.SetTradeStore(BindTradesStore("account-1", trades)) // подтверждение close запускает recalc из трейд-ленты (единый автор)
	f := NewRobotPositionFacade(book, asyncBus, ex, robot.ID, robot.Name, "account-1", zap.NewNop())
	f.SetRunID(run.ID)
	require.NoError(t, f.Start())

	// (1) Open через воркера: публикуем сигнал, ожидаем применённую opening-позицию. Финальный open
	// подтверждает СТРИМ заявок (single-author, t-32): воркер ставит только opening (МarkOpening в
	// onOpenSignal; applyOpenResult успешного размещения не делает MarkOpen), подтверждение — ApplyOrderState.
	require.NoError(t, asyncBus.Publish(ctx, robotOpenSignal(robot.ID, testSymbol, uuid.New())))
	var openPos *store.FinamPosition
	require.Eventually(t, func() bool {
		ps, err := positions.GetHeldPositionsByRobot(ctx, "account-1", robot.ID)
		if err != nil || len(ps) != 1 {
			return false
		}
		openPos = ps[0]
		return true
	}, 3*time.Second, 20*time.Millisecond, "воркер размещает заявку и ставит opening в finam_positions")

	// (1a) Заявка в БД свазана с позицией (finam_orders.position_id).
	var ord []*store.FinamOrder
	require.Eventually(t, func() bool {
		var err error
		ord, err = ordStore.GetOrdersByPositionID(ctx, "account-1", openPos.ID)
		return err == nil && len(ord) == 1
	}, 3*time.Second, 20*time.Millisecond, "размещённая заявка персистнута и привязана к позиции")
	require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{
		AccountID: "account-1", OrderID: ord[0].OrderID,
		Comment: robot.ID + ":" + openPos.ID + ":BUY",
		Status:  orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(*openPos.Size),
	}))
	require.Eventually(t, func() bool {
		p, err := positions.GetOpenPositionsByRobot(ctx, "account-1", robot.ID)
		return err == nil && len(p) == 1
	}, 3*time.Second, 20*time.Millisecond, "open должен быть персистнут в finam_positions (status open)")
	openPos = f.GetPosition(testSymbol)
	require.NotNil(t, openPos)
	require.NotEmpty(t, openPos.OpenOrderID)

	// (2) Close через воркера: публикуем закрытие с валидным PositionID (N5); воркер ставит closing,
	// финальный closed подтверждает стрим заявок (single-author). Ожидаем удаление из канона.
	require.NoError(t, asyncBus.Publish(ctx, robotCloseSignal(robot.ID, openPos.ID, testSymbol, uuid.New())))
	var closing *store.FinamPosition
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		if err != nil || p == nil || p.Status != store.PositionStatusClosing || p.CloseOrderID == nil {
			return false
		}
		closing = p
		return true
	}, 3*time.Second, 20*time.Millisecond, "close-сигнал переводит позицию в closing с close_order_id")
	closeSide := opposite(closing.Side)
	require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{
		AccountID: "account-1", OrderID: *closing.CloseOrderID,
		Comment: robot.ID + ":" + openPos.ID + ":" + closeSide,
		Status:  orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(*closing.Size),
	}))
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		return err == nil && p != nil && p.Status == store.PositionStatusClosed
	}, 3*time.Second, 20*time.Millisecond, "close должен перевести позицию в closed в БД (стрим заявок)")
	require.Nil(t, f.GetPosition(testSymbol), "позиция удалена из in-memory канона")
}

// TestDB_Restore_CloseOrderViaLocalFallback — AC-HAPPY.5 (рестарт-окно) на РЕАЛЬНОЙ БД: создана open-позиция,
// в finam_orders есть НЕисполненная закрывающая заявка (сторона SELL, привязана position_id), но брокерский
// срез GetOrders пуст/метка недоступна. На рестарте сегмент по fallback-атрибуции (GetOrdersByPositionID)
// находит локальную закрывающую заявку → доводит позицию до closing (НЕ failed, НЕ оставляет open без
// управления) (t-43, T-2).
func TestDB_Restore_CloseOrderViaLocalFallback(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	ordStore := store.NewOrderStore(db)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "db-restore-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
		Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run, err := st.Runs.AcquireRun(ctx, "account-1", robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id = $1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM position_events WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id = $1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_positions WHERE robot_id = $1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM robot_runs WHERE id = $1`, run.ID)
		_ = st.Robots.Delete(ctx, "account-1", robot.ID)
	})

	// (1) Открытая позиция (сторона BUY) с реальной открывающей заявкой.
	pos := &store.FinamPosition{RobotID: robot.ID, RunID: &run.ID, Symbol: testSymbol,
		Side: "BUY", Status: store.PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, "account-1", pos))
	openOrder := "open-" + pos.ID
	openRef, err := ordStore.RecordEvidence(ctx, store.OrderEvidence{AccountID: "account-1", OrderID: openOrder, RobotID: &robot.ID, PositionID: pos.ID, RunID: &run.ID, Symbol: testSymbol, Side: "BUY"})
	require.NoError(t, err)
	require.NoError(t, positions.MarkOpenRef(ctx, "account-1", pos.ID, openRef, time.Now().UTC()))

	// (2) Локальная НЕисполненная закрывающая заявка (SELL), привязана позиции; брокерский срез пуст.
	newStatus := orders.OrderStatus_ORDER_STATUS_NEW.String()
	_, err = ordStore.CreateOrder(ctx, "account-1", &store.FinamOrder{
		OrderID: "close-" + pos.ID, PositionID: pos.ID, RobotID: &robot.ID, RunID: &run.ID,
		Symbol: testSymbol, Side: "SELL", Quantity: decimal.NewFromInt(10), Status: &newStatus,
	})
	require.NoError(t, err)

	// (3) Свежий сегмент (имитация рестарта), брокерские заявки недоступны — только локальный fallback.
	book := NewPositionBook("account-1", BindPositionStore("account-1", positions), BindLocalOrders("account-1", ordStore), dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	seg := book.Segment(robot.ID)
	require.NoError(t, seg.RestorePositions(ctx, run.ID, "account-1", testSymbol))

	stored, err := positions.GetPositionByID(ctx, "account-1", pos.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusClosing, stored.Status,
		"рестарт-окно: локальная активная закрывающая заявка восстанавливает позицию в closing (не failed)")
	require.NotNil(t, stored.CloseOrderID)
	require.Equal(t, "close-"+pos.ID, *stored.CloseOrderID)
}

// ——— Фаза 7 (last-day t-46): D1/D4/D5 тесты-подтверждения (AC-LD.1/2/3) ———
// (stubLastDayGate — общий фейк книжного gate из book_test.go.)

// TestDB_LastDay_TradeFinalizedAfterRobotStop — AC-LD.1 (D1): финализация трейда ПОСЛЕ остановки воркера.
// Открываем → closing (размещённое закрытие) → Facade.Stop (last-day терминация, движок гасит воркера) →
// процессный order-стрим доводит closing→closed → трейд-лента пишет агрегаты (profit/slippage) на догоне.
func TestDB_LastDay_TradeFinalizedAfterRobotStop(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	ordStore := store.NewOrderStore(db)
	trades := store.NewTradeStore(db)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "db-lastday-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
		Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run, err := st.Runs.AcquireRun(ctx, "account-1", robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_trades WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id=$1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id=$1`, robot.ID)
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

	// (1) Open через воркера + стрим подтверждает open (single-author).
	require.NoError(t, asyncBus.Publish(ctx, e2eOpenSig(robot.ID, testSymbol, uuid.New(), 100)))
	var openPos *store.FinamPosition
	require.Eventually(t, func() bool {
		ps, err := positions.GetHeldPositionsByRobot(ctx, "account-1", robot.ID)
		if err != nil || len(ps) != 1 || ps[0].SignalEntryPrice == nil {
			return false
		}
		openPos = ps[0]
		return true
	}, 5*time.Second, 20*time.Millisecond, "воркер размещает и ставит opening")
	var posOrders []*store.FinamOrder
	require.Eventually(t, func() bool {
		var err error
		posOrders, err = ordStore.GetOrdersByPositionID(ctx, "account-1", openPos.ID)
		return err == nil && len(posOrders) == 1
	}, 3*time.Second, 20*time.Millisecond)
	require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{
		AccountID: "account-1", OrderID: posOrders[0].OrderID,
		Comment: robot.ID + ":" + openPos.ID + ":BUY",
		Status:  orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(*openPos.Size),
	}))
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		return err == nil && p != nil && p.Status == store.PositionStatusOpen
	}, 3*time.Second, 20*time.Millisecond, "open подтверждён стримом")
	openPos, _ = positions.GetPositionByID(ctx, "account-1", openPos.ID)

	// (2) Трейд входа — база для profit на закрытии.
	require.NoError(t, book.ApplyTrade(ctx, tradeEvent("ld-e1", posOrders[0].OrderID, robot.ID+":"+openPos.ID+":BUY", 100, 4, v1.Side_SIDE_BUY)))

	// (3) Close: воркер размещает закрытие → closing (close_order_id + signal_exit_price).
	require.NoError(t, asyncBus.Publish(ctx, e2eCloseSig(robot.ID, openPos.ID, testSymbol, uuid.New(), 200)))
	var closing *store.FinamPosition
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		if err != nil || p == nil || p.Status != store.PositionStatusClosing || p.CloseOrderID == nil {
			return false
		}
		closing = p
		return true
	}, 5*time.Second, 20*time.Millisecond, "close-сигнал переводит в closing")
	require.NotNil(t, closing.SignalExitPrice)

	// (4) Last-day терминация: движок гасит ВОРКЕРА (ордер-стрим процесса остаётся живым).
	f.Stop()
	require.False(t, f.isStarted(), "воркер остановлен")

	// (5) Процессный order-стрим доводит closing→closed (минуя воркера) — филлы доливаются.
	closeOrderID := *closing.CloseOrderID
	require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{
		AccountID: "account-1", OrderID: closeOrderID,
		Comment: robot.ID + ":" + openPos.ID + ":" + opposite(closing.Side),
		Status:  orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(*closing.Size),
	}))
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		return err == nil && p != nil && p.Status == store.PositionStatusClosed
	}, 3*time.Second, 20*time.Millisecond, "даже после Stop воркера позиция доходит до closed")

	// (6) Трейд-лента пишет агрегаты НА ДОГОНЕ (трейд выхода по close_order_id), независимо от воркера.
	require.NoError(t, book.ApplyTrade(ctx, tradeEvent("ld-x1", closeOrderID, robot.ID+":"+openPos.ID+":SELL", 200, 4, v1.Side_SIDE_SELL)))
	final, _ := positions.GetPositionByID(ctx, "account-1", openPos.ID)
	require.NotNil(t, final.EntryFillPrice)
	require.InEpsilon(t, 100.0, *final.EntryFillPrice, 1e-9)
	require.NotNil(t, final.ExitFillPrice)
	require.InEpsilon(t, 200.0, *final.ExitFillPrice, 1e-9)
	require.NotNil(t, final.Profit)
	require.InEpsilon(t, (200.0-100.0)*4, *final.Profit, 1e-6, "profit финализируется после Stop робота")
}

// TestDB_ForceClose_WritesSignalExitPrice — AC-LD.2 (D4): форс-закрытие (15:00) пишет signal_exit_price
// = close-цена свечи форс-решения (не 0/nil); расхождение с фактическим исполнением — норма, не сверка.
func TestDB_ForceClose_WritesSignalExitPrice(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	ordStore := store.NewOrderStore(db)
	trades := store.NewTradeStore(db)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "db-force-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
		Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run, err := st.Runs.AcquireRun(ctx, "account-1", robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id=$1`, robot.ID)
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

	// (1) Open через воркера + стрим.
	require.NoError(t, asyncBus.Publish(ctx, e2eOpenSig(robot.ID, testSymbol, uuid.New(), 100)))
	var openPos *store.FinamPosition
	require.Eventually(t, func() bool {
		ps, err := positions.GetHeldPositionsByRobot(ctx, "account-1", robot.ID)
		if err != nil || len(ps) != 1 {
			return false
		}
		openPos = ps[0]
		return true
	}, 5*time.Second, 20*time.Millisecond, "opening")
	var posOrders []*store.FinamOrder
	require.Eventually(t, func() bool {
		var err error
		posOrders, err = ordStore.GetOrdersByPositionID(ctx, "account-1", openPos.ID)
		return err == nil && len(posOrders) == 1
	}, 3*time.Second, 20*time.Millisecond)
	require.NoError(t, book.ApplyOrderState(ctx, events.OrderStateEvent{
		AccountID: "account-1", OrderID: posOrders[0].OrderID,
		Comment: robot.ID + ":" + openPos.ID + ":BUY",
		Status:  orders.OrderStatus_ORDER_STATUS_FILLED, FilledQuantity: types.ObservedDecimal(*openPos.Size),
	}))
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		return err == nil && p != nil && p.Status == store.PositionStatusOpen
	}, 3*time.Second, 20*time.Millisecond, "open")

	// (2) Форс-закрытие по свече 15:00: цена форс-решения 1234.5 (НЕ 0/nil).
	forcePrice := 1234.5
	require.NoError(t, asyncBus.Publish(ctx, e2eCloseSig(robot.ID, openPos.ID, testSymbol, uuid.New(), forcePrice)))
	var closing *store.FinamPosition
	require.Eventually(t, func() bool {
		p, err := positions.GetPositionByID(ctx, "account-1", openPos.ID)
		if err != nil || p == nil || p.Status != store.PositionStatusClosing || p.SignalExitPrice == nil {
			return false
		}
		closing = p
		return true
	}, 5*time.Second, 20*time.Millisecond, "closing с signal_exit_price")
	require.InEpsilon(t, forcePrice, *closing.SignalExitPrice, 1e-9, "signal_exit_price = close-цена свечи форс-решения")
}

// TestDB_LastDayGate_NoOpOnLents — AC-LD.3 (D5): книжный lastDayGate отклоняет IntentOpen в последний день
// ДО создания позиции/заявки → полный no-op лент: ни finam_positions, ни finam_orders, ни finam_trades.
func TestDB_LastDayGate_NoOpOnLents(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	ordStore := store.NewOrderStore(db)
	trades := store.NewTradeStore(db)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "db-nogate-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
		Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err) // gate отказ does NOT create position/order, FK robot → robots нужен на всякий случай
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id=$1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_positions WHERE robot_id=$1`, robot.ID)
		_ = st.Robots.Delete(ctx, "account-1", robot.ID)
	})

	asyncBus := events.NewAsyncBus(ctx, zap.NewNop())
	t.Cleanup(func() { _ = asyncBus.Close(ctx, 3*time.Second) })
	ex, err := executor.NewExecutor(e2ePlacer{accountID: "account-1"}, ordStore, zap.NewNop())
	require.NoError(t, err)
	// Книжный gate возвращает «последний день обращения» → open отклоняется ДО draft.
	book := NewPositionBook("account-1", BindPositionStore("account-1", positions), BindLocalOrders("account-1", ordStore), dbOrdersReader{}, testRisk(), &stubLastDayGate{lastDay: true}, zap.NewNop())
	book.SetTradeStore(BindTradesStore("account-1", trades))
	f := NewRobotPositionFacade(book, asyncBus, ex, robot.ID, robot.Name, "account-1", zap.NewNop())
	f.SetRunID("")
	require.NoError(t, f.Start())

	require.NoError(t, asyncBus.Publish(ctx, robotOpenSignal(robot.ID, testSymbol, uuid.New())))
	// Даём воркеру обработать отказ, затем проверяем полный no-op лент.
	time.Sleep(300 * time.Millisecond)

	drafts, err := positions.GetDraftPositionsByRobot(ctx, "account-1", robot.ID)
	require.NoError(t, err)
	require.Empty(t, drafts, "last_day_no_open не создаёт draft в finam_positions")
	held, err := positions.GetHeldPositionsByRobot(ctx, "account-1", robot.ID)
	require.NoError(t, err)
	require.Empty(t, held, "нет held-позиций после отказа gate")

	var nOrders, nTrades int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM finam_orders WHERE robot_id=$1`, robot.ID).Scan(&nOrders))
	require.Zero(t, nOrders, "нет строк в finam_orders")
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM finam_trades WHERE robot_id=$1`, robot.ID).Scan(&nTrades))
	require.Zero(t, nTrades, "нет строк в finam_trades")
}

func (p *dbPlacer) ValidateAccount(expectedAccount string) error {
	return order_management.NewOrderPlacer(nil, p.accountID).ValidateAccount(expectedAccount)
}
