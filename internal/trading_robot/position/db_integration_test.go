// db_integration_test.go — интеграционный тест торгового пути робота на async-воркере с РЕАЛЬНОЙ БД
// (phase-4, task-4.1): open/close через воркера с фактическим персистом позиций и заявок в PostgreSQL.
//
// Открывается только при установленной TEST_DATABASE_URL (репо-конвенция: мигрированная тестовая БД),
// иначе тест пропускается. Для конкурентного сандбокса без БД это стандартный gated-тест.
package position

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	decimalpb "google.golang.org/genproto/googleapis/type/decimal"
	"google.golang.org/protobuf/types/known/timestamppb"

	_ "github.com/lib/pq"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/executor"
)

// setupDBTestDB открывает реальную тестовую БД (мигрированную) и возвращает store + *sql.DB для
// очистки данных, созданных тестом. Пусто TEST_DATABASE_URL / short mode → skip (репо-конвенция).
func setupDBTestDB(t *testing.T) (*store.Store, *sql.DB) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping DB integration test in short mode")
	}
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	t.Cleanup(func() { _ = db.Close() })
	return store.NewStore(db), db
}

// dbPlacer — фейк брокера (orderPlacer Executor'а): немедленный FILLED-статус, фиксирует comment.
type dbPlacer struct{}

func (dbPlacer) PlaceOrderWithComment(_ context.Context, side v1.Side, symbol string, size int, comment string) (*orders.Order, *orders.OrderState, error) {
	return &orders.Order{
			Side:     side,
			Symbol:   symbol,
			Quantity: &decimalpb.Decimal{Value: "1"},
		}, &orders.OrderState{
			OrderId:          "db-order-" + symbol,
			Status:           orders.OrderStatus_ORDER_STATUS_FILLED,
			ExecutedQuantity: &decimalpb.Decimal{Value: "1"},
			TransactAt:       timestamppb.Now(),
		}, nil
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
	ctx := context.Background()

	// Регистрируем робота (избегаем возможных FK robot_id → robots).
	robot, err := st.Robots.CreateOrGetByName(ctx, &store.Robot{
		Name: "db-robot-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
		Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	// Создаём реальный запуск: finam_positions.run_id и finam_orders.run_id — UUID с FK на robot_runs.
	// lease-off (owner="", ttl=0 → NULL lease) — позиционный путь без lease-протокола.
	run, err := st.Runs.AcquireRun(ctx, robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err) // AcquireRun заполняет run.ID
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id = $1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM position_events WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id = $1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_positions WHERE robot_id = $1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM robot_runs WHERE id = $1`, run.ID)
		_ = st.Robots.Delete(ctx, robot.ID)
	})

	// Композиция (как в main): общий Executor inline + фасад, владеющий воркером.
	asyncBus := events.NewAsyncBus(ctx, zap.NewNop())
	defer asyncBus.Close(ctx, 3*time.Second)
	ex, err := executor.NewExecutor(dbPlacer{}, st.Orders, zap.NewNop())
	require.NoError(t, err)
	book := NewPositionBook(st.Positions, st.Orders, dbOrdersReader{}, zap.NewNop())
	f := NewRobotPositionFacade(book, asyncBus, ex, robot.ID, "acc-1", zap.NewNop())
	f.SetRunID(run.ID)
	require.NoError(t, f.Start())

	// (1) Open через воркера: публикуем сигнал, ожидаем применённую открытую позицию.
	require.NoError(t, asyncBus.Publish(ctx, robotOpenSignal(robot.ID, testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p, err := st.Positions.GetOpenPositionsByRobot(ctx, robot.ID)
		return err == nil && len(p) == 1
	}, 3*time.Second, 20*time.Millisecond, "open должен быть персистнут в finam_positions (status open)")
	openPos := f.GetPosition(testSymbol)
	require.NotNil(t, openPos)
	require.NotEmpty(t, openPos.OpenOrderID)

	// (1a) Заявка в БД свазана с позицией (finam_orders.position_id).
	ord, err := st.Orders.GetOrdersByPositionID(ctx, openPos.ID)
	require.NoError(t, err)
	require.Len(t, ord, 1, "размещённая заявка персистнута и привязана к позиции")

	// (2) Close через воркера: публикуем закрытие с валидным PositionID (N5), ожидаем удаление из канона.
	require.NoError(t, asyncBus.Publish(ctx, robotCloseSignal(robot.ID, openPos.ID, testSymbol, uuid.New())))
	require.Eventually(t, func() bool {
		p, err := st.Positions.GetPositionByID(ctx, openPos.ID)
		return err == nil && p != nil && p.Status == store.PositionStatusClosed
	}, 3*time.Second, 20*time.Millisecond, "close должен перевести позицию в closed в БД")
	require.Nil(t, f.GetPosition(testSymbol), "позиция удалена из in-memory канона")
}
