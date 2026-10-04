// trade_apply_db_test.go — интеграционные тесты трейд-ленты на РЕАЛЬНОЙ БД (t-34 phase-4): вставка
// treйдов в finam_trades, пересчёт агрегатов позиции (UpdatePositionMetrics) на догоне закрытой позиции,
// единый автор метрик. Открывается только при TEST_DATABASE_URL (репо-конвенция), иначе skip.
package position

import (
	"context"
	"database/sql"
	"testing"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// TestDB_ApplyTrade_RecalcPersist — AC-HAPPY.5/6 (+AC-HAPPY.7): закрытая позиция в БД; ApplyTrade через
// РЕАЛЬНУЮ трейд-ленту пишет строки finam_trades и на догоне пересчитывает метрики позиции
// (entry/exit_fill, profit, slippage) в finam_positions. Статус-лента (ClosePosition) метрики НЕ пишет —
// их единственный автор трейд-лента.
func TestDB_ApplyTrade_RecalcPersist(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	trades := store.NewTradeStore(db)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "db-trade-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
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

	// Закрытая позиция с обеими заявками и сигнальными ценами (персист прямым созданием).
	entry, exit := float64(100), float64(200)
	p := &store.FinamPosition{
		RobotID: robot.ID, RunID: &run.ID, Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusClosed,
		Exchange: "finam", OpenOrderID: ptrStr("o-open-db"), CloseOrderID: ptrStr("o-close-db"),
		SignalEntryPrice: &entry, SignalExitPrice: &exit,
	}
	require.NoError(t, positions.CreatePosition(ctx, "account-1", p))
	// CreatePosition персистит open_order_id, но НЕ close_order_id/signal_exit_price (position_store.go:
	// колонки INSERT — subset). Доставляем их напрямую, иначе выходной трейд не классифицируется
	// (order_id != close_order_id → метрики NULL) и slippage_exit не вычисляется.
	_, err = db.Exec(`UPDATE finam_positions SET close_order_id=$1, signal_exit_price=$2 WHERE id=$3`,
		"o-close-db", exit, p.ID)
	require.NoError(t, err)

	// Локальные заявки (write-through filled) — источник полноты закрывающей (инвариант §9); стороны счёта.
	lo := newFakeLocalOrders()
	lo.addOrderFilled(p.ID, "o-open-db", "BUY", 5)
	lo.addOrderFilled(p.ID, "o-close-db", "SELL", 5)

	persistTradeFixtureIdentities(t, db, p, lo)

	book := NewPositionBook("account-1", BindPositionStore("account-1", positions), lo, dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	book.SetTradeStore(BindTradesStore("account-1", trades))

	label := robot.ID + ":" + p.ID + ":BUY"
	require.NoError(t, book.ApplyTrade(ctx, tradeEvent("db-t1", "o-open-db", label, 100, 2, v1.Side_SIDE_BUY)))
	require.NoError(t, book.ApplyTrade(ctx, tradeEvent("db-t2", "o-open-db", label, 101, 3, v1.Side_SIDE_BUY)))
	require.NoError(t, book.ApplyTrade(ctx, tradeEvent("db-t3", "o-close-db", robot.ID+":"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL)))

	// Трейды персистнуты в finam_trades (position_id NOT NULL).
	tr, err := trades.FindByPositionID(ctx, "account-1", p.ID)
	require.NoError(t, err)
	require.Len(t, tr, 3, "три сделки в трейд-ленте")

	// Агрегаты пересчитаны в БД на догоне.
	got, err := positions.GetPositionByID(ctx, "account-1", p.ID)
	require.NoError(t, err)
	require.NotNil(t, got.EntryFillPrice)
	require.InDelta(t, 100.6, *got.EntryFillPrice, 1e-6, "VWAP входа из трейдов (100·2+101·3)/5")
	require.NotNil(t, got.ExitFillPrice)
	require.InDelta(t, 200.0, *got.ExitFillPrice, 1e-6, "VWAP выхода 5@200")
	require.NotNil(t, got.Profit)
	require.InDelta(t, (200.0-100.6)*5, *got.Profit, 1e-4, "long profit по фактическому объёму выхода")
	require.NotNil(t, got.SlippageEntry)
	require.InDelta(t, 0.6, *got.SlippageEntry, 1e-6, "|entry_fill − signal_entry|")
	require.NotNil(t, got.SlippageExit)
	require.InDelta(t, 0.0, *got.SlippageExit, 1e-6, "|exit_fill − signal_exit| (лимитка==исполн.)")
}

// TestDB_ApplyTrade_EntryBeforeOpenOrderID — AC-EDGE.1: «трейд раньше заявки» (вариант а). Трейд входа
// применяется, когда у позиции ЕЩЁ НЕТ open_order_id (live-путь: исполнение пришло до простановки связи).
// Позиция открыта (NULL-метрики, пересчёта нет); затем MarkOpen проставляет open_order_id, позиция закрывается,
// и финальный пересчёт по order_id↔open_order_id классифицирует ранее пришедший трейд как вход.
// Финальное значение НЕ зависит от порядка прихода трейда и заявки.
func TestDB_ApplyTrade_EntryBeforeOpenOrderID(t *testing.T) {
	st, db := setupDBTestDB(t)
	positions := store.NewPositionStore(db)
	trades := store.NewTradeStore(db)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "db-edge1-" + uuid.NewString()[:8], StrategyType: "FuturesUniversalClassic",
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

	// Позиция в opening БЕЗ open_order_id (размещение идёт, связь ещё не проставлена), сигнальная цена входа.
	// Лив-путь: воркер ставит draft→opening, подтверждение open (MarkOpen) делает стрим заявок.
	sigEntry := float64(100)
	p := &store.FinamPosition{
		RobotID: robot.ID, RunID: &run.ID, Symbol: testSymbol, Side: "BUY", Status: store.PositionStatusOpening,
		Exchange: "finam", SignalEntryPrice: &sigEntry,
	}
	require.NoError(t, positions.CreatePosition(ctx, "account-1", p))

	// Локальные заявки — источник полноты закрывающей (инвариант §9).
	lo := newFakeLocalOrders()
	lo.addOrderFilled(p.ID, "o-open", "BUY", 5)
	lo.addOrderFilled(p.ID, "o-close", "SELL", 5)

	persistTradeFixtureIdentities(t, db, p, lo)

	book := NewPositionBook("account-1", BindPositionStore("account-1", positions), lo, dbOrdersReader{}, testRisk(), nil, zap.NewNop())
	book.SetTradeStore(BindTradesStore("account-1", trades))

	label := robot.ID + ":" + p.ID + ":BUY"
	// (1) Трейд входа приходит РАНЬШЕ простановки open_order_id: сохраняется, классифицируется лениво.
	require.NoError(t, book.ApplyTrade(ctx, tradeEvent("e1", "o-open", label, 100, 5, v1.Side_SIDE_BUY)))
	tr, err := trades.FindByPositionID(ctx, "account-1", p.ID)
	require.NoError(t, err)
	require.Len(t, tr, 1, "трейд входа сохранён до простановки связи")
	got, err := positions.GetPositionByID(ctx, "account-1", p.ID)
	require.NoError(t, err)
	require.Nil(t, got.OpenOrderID, "предусловие AC-EDGE.1: связи open_order_id ещё НЕТ (трейд раньше заявки)")

	// (2) MarkOpen проставляет open_order_id (связь). (В live-пути это делает стрим заявок.)
	openRef, err := store.NewOrderIdentityStore(db).LookupOrderIdentity(ctx, "account-1", "o-open", "")
	require.NoError(t, err)
	require.NotNil(t, openRef)
	require.NoError(t, positions.MarkOpenRef(ctx, "account-1", p.ID, *openRef, time.Now().UTC()))

	// (3) Закрытие: closing + close_order_id, затем closed (статус-лента), сигнальная цена выхода.
	sigExit := float64(200)
	closeRef, err := store.NewOrderIdentityStore(db).RecordEvidence(ctx, store.OrderEvidence{AccountID: "account-1", OrderID: "o-close", RobotID: &robot.ID, PositionID: p.ID, RunID: &run.ID, Symbol: testSymbol, Side: "SELL"})
	require.NoError(t, err)
	var closeOwner, closePosition string
	require.NoError(t, db.QueryRow(`SELECT robot_id,position_id FROM finam_order_identities WHERE account_id=$1 AND id=$2`, "account-1", closeRef.IdentityID).Scan(&closeOwner, &closePosition))
	require.Equal(t, robot.ID, closeOwner)
	require.Equal(t, p.ID, closePosition)
	require.NoError(t, positions.MarkClosingRef(ctx, "account-1", p.ID, closeRef, time.Now().UTC()))
	_, err = db.Exec(`UPDATE finam_positions SET signal_exit_price=$1 WHERE id=$2`, sigExit, p.ID)
	require.NoError(t, err)
	require.NoError(t, positions.ClosePositionRef(ctx, "account-1", p.ID, closeRef, time.Now().UTC()))

	// (4) Приход трейда выхода по закрытой позиции → точка (а) догона: полный пересчёт классифицирует И вход
	// (ранее сохранившийся), И выход по order_id↔open/close_order_id — порядок прихода не влияет на финал.
	require.NoError(t, book.ApplyTrade(ctx, tradeEvent("e2", "o-close", robot.ID+":"+p.ID+":SELL", 200, 5, v1.Side_SIDE_SELL)))

	got, err = positions.GetPositionByID(ctx, "account-1", p.ID)
	require.NoError(t, err)
	require.Equal(t, store.PositionStatusClosed, got.Status)
	require.NotNil(t, got.EntryFillPrice, "ранний трейд входа классифицирован в вход после простановки open_order_id")
	require.InDelta(t, 100.0, *got.EntryFillPrice, 1e-6, "VWAP входа из единственного трейда")
	require.NotNil(t, got.ExitFillPrice)
	require.InDelta(t, 200.0, *got.ExitFillPrice, 1e-6)
	require.NotNil(t, got.Profit)
	require.InDelta(t, (200.0-100.0)*5, *got.Profit, 1e-4, "long profit = (exit−entry)·qty_filled")
}

// persistTradeFixtureIdentities сохраняет identity для локальных заявок, оставляя
// атрибуцию по comment и filled-объём под управлением исходной fixture.
func persistTradeFixtureIdentities(t *testing.T, db *sql.DB, p *store.FinamPosition, orders *fakeLocalOrders) {
	t.Helper()
	identities := store.NewOrderIdentityStore(db)
	for _, order := range orders.orders[p.ID] {
		ref, err := identities.RecordEvidence(context.Background(), store.OrderEvidence{
			AccountID: "account-1", OrderID: order.OrderID, RobotID: &p.RobotID,
			PositionID: p.ID, RunID: p.RunID, Symbol: p.Symbol, Side: order.Side,
		})
		require.NoError(t, err)
		order.IdentityID = ref.IdentityID
	}
}
