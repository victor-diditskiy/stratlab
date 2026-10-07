// trade_recovery_db_test.go — интеграционный тест восстановления исполнений на РЕАЛЬНОЙ БД (t-34,
// task-5.1, AC-HAPPY.9): закрытая позиция, чьи исполнения не были обработаны; одноразовый pull GetTrades
// + применение тем же ApplyTrade путём → агрегаты позиции в finam_positions пересчитаны (VWAP/profit/
// slippage) и персистнуты. Открывается только при TEST_DATABASE_URL (репо-конвенция), иначе skip.
package position

import (
	"context"
	"fmt"
	"testing"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// TestDB_Recovery_ReconcilesTradesPersist — AC-HAPPY.9: после «рестарта» GetTrades тянет трейды счёта,
// применяет их тем же ApplyTrade путём (real трейд-лента) и построенно пересчитывает агрегаты закрытой
// позиции в РЕАЛЬНОЙ БД (finam_trades + finam_positions). Эквивалент live-пути — агрегаты сходятся.
func TestDB_Recovery_ReconcilesTradesPersist(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	trades := store.NewTradeStore(db)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "db-recovery-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
		Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run, err := st.Runs.AcquireRun(ctx, "account-1", robot.ID, "", 0, nowUTC())
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_trades WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id=$1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id=$1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM position_events WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id=$1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_positions WHERE robot_id=$1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM robot_runs WHERE id=$1`, run.ID)
		_ = st.Robots.Delete(ctx, "account-1", robot.ID)
	})

	// Закрытая позиция с обеими заявками и сигнальными ценами (персист прямым созданием).
	entry, exit := float64(100), float64(200)
	p := &store.FinamPosition{
		RobotID: robot.ID, RunID: &run.ID, Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusClosed,
		Exchange: "finam", OpenOrderID: ptrStr("o-open-rec"), CloseOrderID: ptrStr("o-close-rec"),
		SignalEntryPrice: &entry, SignalExitPrice: &exit,
	}
	require.NoError(t, positions.CreatePosition(ctx, "account-1", p))
	// CreatePosition персистит только open_order_id/signal_entry_price; закрытая позиция получает
	// close_order_id/signal_exit_price в проде через MarkClosing/ClosePosition. Здесь симулируем переход
	// в closed с проставлением этих полей (как сделал бы штатный путь до «рестарта»).
	_, err = db.Exec(`UPDATE finam_positions SET close_order_id=$1, signal_exit_price=$2, size=5 WHERE id=$3`,
		"o-close-rec", exit, p.ID)
	require.NoError(t, err)

	// Локальные заявки (write-through filled) — источник полноты закрывающей (инвариант §9). БЕЗ RobotID —
	// атрибуция recovery идёт по метке comment (как в live-юнит-тестах).
	lo := newFakeLocalOrders()
	lo.addOrderFilled(p.ID, "o-open-rec", "BUY", 5)
	lo.addOrderFilled(p.ID, "o-close-rec", "SELL", 5)

	persistTradeFixtureIdentities(t, db, p, lo)

	book := NewPositionBook("account-1", BindPositionStore("account-1", positions), lo, dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	book.SetTradeStore(BindTradesStore("account-1", trades))

	// Источник трейдов счёта (адаптер GetTrades + конвертация AccountTrade→TradeEvent в DI фазы 6 сделал бы
	// то же самое): сделки входа и выхода по метке.
	src := newFakeTradeSource()
	src.trades = []*events.TradeEvent{
		tradeEvent("rec-t1", "o-open-rec", robot.ID+":"+p.ID+":BUY", 100, 2, v1.Side_SIDE_BUY),
		tradeEvent("rec-t2", "o-open-rec", robot.ID+":"+p.ID+":BUY", 101, 3, v1.Side_SIDE_BUY),
		tradeEvent("rec-t3", "o-close-rec", robot.ID+":"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL),
	}
	book.SetTradesReader(src)

	require.NoError(t, book.ReconcileFromTrades(ctx, "account-1"))

	// Трейды персистнуты в finam_trades.
	tr, err := trades.FindByPositionID(ctx, "account-1", p.ID)
	require.NoError(t, err)
	require.Len(t, tr, 3, "восстановленные сделки в трейд-ленте")

	// Агрегаты пересчитаны в БД на догоне.
	got, err := positions.GetPositionByID(ctx, "account-1", p.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.NotNil(t, got.EntryFillPrice)
	require.InDelta(t, 100.6, *got.EntryFillPrice, 1e-6, "VWAP входа (100·2+101·3)/5")
	require.NotNil(t, got.ExitFillPrice)
	require.NotNil(t, got.Profit)
	require.InDelta(t, (200.0-100.6)*5, *got.Profit, 1e-4, "long profit по фактическому объёму выхода")
	require.NotNil(t, got.SlippageEntry)
	require.InDelta(t, 0.6, *got.SlippageEntry, 1e-6, "|entry_fill − signal_entry|")
	require.NotNil(t, got.SlippageExit)
}

func TestDB_TradeCatchUpCoverageUsesPerOrderFills(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	trades := store.NewTradeStore(db)
	ctx := context.Background()
	accountID := "t50-coverage-" + uuid.NewString()
	robot, err := st.Robots.CreateOrGetByName(ctx, accountID, &store.Robot{
		Name: "db-coverage-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
		Symbol: testSymbol, Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	run, err := st.Runs.AcquireRun(ctx, accountID, robot.ID, "", 0, nowUTC())
	require.NoError(t, err)
	t.Cleanup(func() {
		_, _ = db.Exec(`DELETE FROM finam_trades WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id=$1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_orders WHERE robot_id=$1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM position_events WHERE position_id IN (SELECT id FROM finam_positions WHERE robot_id=$1)`, robot.ID)
		_, _ = db.Exec(`DELETE FROM finam_positions WHERE robot_id=$1`, robot.ID)
		_, _ = db.Exec(`DELETE FROM robot_runs WHERE id=$1`, run.ID)
		_ = st.Robots.Delete(ctx, accountID, robot.ID)
	})

	localOrders := newFakeLocalOrders()
	book := NewPositionBook(accountID, BindPositionStore(accountID, positions), localOrders, dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	book.SetTradeStore(BindTradesStore(accountID, trades))
	createHeldPosition := func(label string, openFill, closeFill int64, openTrade, closeTrade int64) *store.FinamPosition {
		t.Helper()
		openID, closeID := "open-"+label, "close-"+label
		symbol := "T50-COVERAGE-" + label
		plannedSize := decimal.NewFromInt(5)
		p := &store.FinamPosition{
			RobotID: robot.ID, RunID: &run.ID, Symbol: symbol, Side: "BUY", Status: store.PositionStatusClosing,
			Exchange: "finam", OpenOrderID: &openID, Size: &plannedSize,
		}
		require.NoError(t, positions.CreatePosition(ctx, accountID, p))
		_, err := db.Exec(`UPDATE finam_positions SET close_order_id=$1 WHERE id=$2`, closeID, p.ID)
		require.NoError(t, err)
		localOrders.addOrderFilled(p.ID, openID, "BUY", openFill)
		localOrders.addOrderFilled(p.ID, closeID, "SELL", closeFill)
		for _, order := range localOrders.orders[p.ID] {
			order.AccountID, order.RobotID, order.RunID, order.Symbol = accountID, ptrStr(robot.ID), &run.ID, symbol
			ref, err := store.NewOrderIdentityStore(db).RecordEvidence(ctx, store.OrderEvidence{
				AccountID: accountID, OrderID: order.OrderID, RobotID: &robot.ID, PositionID: p.ID,
				RunID: &run.ID, Symbol: symbol, Side: order.Side, Filled: &order.FilledQuantity,
			})
			require.NoError(t, err)
			order.IdentityID = ref.IdentityID
		}
		for i, item := range []struct {
			orderID string
			side    v1.Side
			comment string
			size    int64
		}{{openID, v1.Side_SIDE_BUY, robot.ID + ":" + p.ID + ":BUY", openTrade}, {closeID, v1.Side_SIDE_SELL, robot.ID + ":" + p.ID + ":SELL", closeTrade}} {
			if item.size == 0 {
				continue
			}
			tradeID := fmt.Sprintf("%s-%s-trade-%d", label, uuid.NewString(), i+1)
			event := tradeEvent(tradeID, item.orderID, item.comment, 100, float64(item.size), item.side)
			event.AccountID, event.Symbol = accountID, symbol
			require.NoError(t, book.ApplyTrade(ctx, event))
		}
		return p
	}

	// Planned size открытия равен 5, фактический fill — 3. Равенство по каждой заявке
	// подтверждает coverage, хотя размер открытия был частичным.
	createHeldPosition("covered", 3, 2, 3, 2)
	complete, err := book.tradeCatchUpCoverage(ctx)
	require.NoError(t, err)
	require.True(t, complete)

	createHeldPosition("zero-covered", 0, 0, 0, 0)
	complete, err = book.tradeCatchUpCoverage(ctx)
	require.NoError(t, err)
	require.True(t, complete, "известный нулевой fill без трейдов покрыт")

	createHeldPosition("zero-overfill", 0, 0, 1, 0)
	complete, err = book.tradeCatchUpCoverage(ctx)
	require.NoError(t, err)
	require.False(t, complete, "положительный Trade против нулевого fill неполон")

	// Общие суммы обеих заявок совпадают (5), но пропуск 1 лота на входе скрыт
	// лишним лотом на выходе. Per-order проверка обязана оставить source incomplete.
	createHeldPosition("crossed", 3, 2, 2, 3)
	complete, err = book.tradeCatchUpCoverage(ctx)
	require.NoError(t, err)
	require.False(t, complete)
}

// t63R12LegacyFixture создаёт настоящую pre-D1 history; миграции сами классифицируют unknown.
func t63R12LegacyFixture(t *testing.T, raw string, refsOnly bool, options ...bool) (string, string, string, string, string) {
	t.Helper()
	db, dsn := t63R11PositionDB(t)
	robot, a, b, c, unknown := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	_, err := db.Exec(`INSERT INTO robots(id,name,strategy_type,symbol,exchange,status) VALUES($1,'r12-legacy','test','X','test','stopped')`, robot)
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO finam_positions(id,robot_id,symbol,side,status,exchange,profit,open_order_id) VALUES
	($1,$5,'X','BUY','open','test',777,$6),($2,$5,'B','BUY','open','test',222,'B-O'),
	($3,$5,'X','BUY','closed','test',333,'C-O'),($4,$5,'B','BUY','closed','test',444,'closed-unknown')`, a, b, c, unknown, robot, raw)
	require.NoError(t, err)
	sourcePosition := a
	if refsOnly {
		sourcePosition = unknown
	}
	_, err = db.Exec(`INSERT INTO finam_orders(order_id,exec_id,robot_id,position_id,side,symbol,quantity,filled_quantity) VALUES
	($1,NULL,$2,$3,'BUY','X',2,1.25),('B-O','B-E',$2,$4,'BUY','B',2,1.5),
	('C-O','C-E',$2,$5,'BUY','X',2,2),('closed-unknown',NULL,$2,$6,'BUY','B',2,1)`, raw, robot, sourcePosition, b, c, unknown)
	require.NoError(t, err)
	if len(options) > 0 && options[0] {
		_, err = db.Exec(`UPDATE finam_orders SET exec_id='' WHERE order_id=$1`, raw)
		require.NoError(t, err)
	}
	if len(options) > 1 && options[1] {
		_, err = db.Exec(`INSERT INTO finam_orders(order_id,exec_id,robot_id,position_id,side,symbol,quantity,filled_quantity) VALUES('Y','known-E',$1,$2,'BUY','X',2,1)`, robot, a)
		require.NoError(t, err)
	}
	t63R11PositionMigrate(t, dsn, "20261002000001")
	if refsOnly {
		_, err = db.Exec(`UPDATE finam_positions SET open_order_identity_id=(SELECT identity_id FROM finam_orders WHERE source_order_id=$1) WHERE id=$2`, raw, a)
		require.NoError(t, err)
		var count int
		require.NoError(t, db.QueryRow(`SELECT count(*) FROM finam_orders WHERE position_id=$1 AND legacy_identity_unresolved`, a).Scan(&count))
		require.Zero(t, count)
	}
	return dsn, robot, a, b, c
}
