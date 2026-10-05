package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	_ "github.com/lib/pq"

	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

var testRunID = uuid.NewString()

// t63TestAccountID оставлен для unit scan fixtures; DB integration tests use testAccountID(t).
const t63TestAccountID = "1993176"

func testAccountID(t testing.TB) string {
	t.Helper()
	rootTestName := strings.SplitN(t.Name(), "/", 2)[0]
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(testRunID+"/"+rootTestName)).String()
}

// testFixturePrefix даёт каждой функции-тесту scope, независимый между процессами и повторами.
func testFixturePrefix(t testing.TB) string {
	t.Helper()
	rootTestName := strings.SplitN(t.Name(), "/", 2)[0]
	sum := sha256.Sum256([]byte(testRunID + "/" + rootTestName))
	return hex.EncodeToString(sum[:8])
}

func testFixtureInvocationPrefix(t testing.TB) string {
	t.Helper()
	sum := sha256.Sum256([]byte(testRunID + "/" + t.Name()))
	return hex.EncodeToString(sum[:8])
}

func testFixtureTicker(t testing.TB, prefix string) string {
	t.Helper()
	ticker := strings.ToUpper(prefix + testFixturePrefix(t)[:8])
	if len(ticker) > 12 {
		ticker = ticker[:12]
	}
	return ticker
}

// setupRobotInfraTestDB подключает integration-тесты к реальной тестовой БД.
// Скипается в short mode и при отсутствии TEST_DATABASE_URL.
func setupRobotInfraTestDB(t *testing.T) (*sql.DB, func()) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")
	require.NoError(t, db.Ping(), "Failed to ping test database")
	accountID := testAccountID(t)
	cleanup := func() {
		statements := []struct {
			query string
			args  []any
		}{
			{`UPDATE finam_order_identities SET primary_order_row_id=NULL WHERE account_id=$1`, []any{accountID}},
			{`DELETE FROM finam_trades WHERE account_id=$1`, []any{accountID}},
			{`DELETE FROM finam_orders WHERE account_id=$1`, []any{accountID}},
			{`DELETE FROM position_events WHERE position_id IN (SELECT id::text FROM finam_positions WHERE account_id=$1)`, []any{accountID}},
			{`DELETE FROM finam_positions WHERE account_id=$1`, []any{accountID}},
			{`DELETE FROM finam_order_identities WHERE account_id=$1`, []any{accountID}},
			{`DELETE FROM robot_runs WHERE robot_id IN (SELECT id FROM robots WHERE account_id=$1)`, []any{accountID}},
			{`DELETE FROM robots WHERE account_id=$1`, []any{accountID}},
		}
		for _, statement := range statements {
			if _, err := db.Exec(statement.query, statement.args...); err != nil {
				t.Errorf("test database cleanup %q: %v", statement.query, err)
			}
		}
		if err := db.Close(); err != nil {
			t.Errorf("failed to close test database: %v", err)
		}
	}
	t.Cleanup(cleanup)
	return db, func() {}
}

// insertRobot хелпер создаёт робота напрямую в БД для зависимых сценариев.
func insertRobot(t *testing.T, ctx context.Context, stores *Store, name string) *Robot {
	robot, err := stores.Robots.CreateOrGetByName(ctx, testAccountID(t), &Robot{
		Name:         name,
		StrategyType: "FuturesUniversalClassic",
		Symbol:       "CRU6@RTSX",
		Exchange:     "finam",
		Status:       RobotStatusRunning,
		Config:       json.RawMessage(`{"version":"1"}`),
	})
	require.NoError(t, err, "failed to create robot")
	require.NotNil(t, robot)
	return robot
}

func TestRobotStore_RegisterSelfAndReuse(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()

	// Первый запуск — саморегистрация (AC-HAPPY.1)
	robot, err := stores.Robots.CreateOrGetByName(ctx, testAccountID(t), &Robot{
		Name:         "robot-a",
		StrategyType: "FuturesUniversalClassic",
		Symbol:       "CRU6@RTSX",
		Exchange:     "finam",
		Status:       RobotStatusRunning,
		Config:       json.RawMessage(`{"version":"1"}`),
	})
	require.NoError(t, err)
	require.NotNil(t, robot)
	assert.Equal(t, "robot-a", robot.Name)
	assert.Equal(t, RobotStatusRunning, robot.Status)
	assert.Equal(t, "CRU6@RTSX", robot.Symbol)

	// Повторный запуск с тем же name — без дубликата (AC-HAPPY.2, AC-ERR.2)
	again, err := stores.Robots.CreateOrGetByName(ctx, testAccountID(t), &Robot{
		Name:         "robot-a",
		StrategyType: "FuturesUniversalClassic",
		Symbol:       "CRU6@RTSX",
		Exchange:     "finam",
		Status:       RobotStatusRunning,
		Config:       json.RawMessage(`{"version":"2"}`),
	})
	require.NoError(t, err)
	assert.Equal(t, robot.ID, again.ID, "повторный запуск должен переиспользовать ту же запись")

	all, err := stores.Robots.List(ctx, testAccountID(t))
	require.NoError(t, err)
	count := 0
	for _, r := range all {
		if r.Name == "robot-a" {
			count++
		}
	}
	assert.Equal(t, 1, count, "должна остаться ровно одна запись по name")

	// Обновление статуса (R1.3)
	err = stores.Robots.UpdateStatus(ctx, testAccountID(t), robot.ID, RobotStatusError, strPtr("boom"))
	require.NoError(t, err)
	byID, err := stores.Robots.GetByID(ctx, testAccountID(t), robot.ID)
	require.NoError(t, err)
	require.NotNil(t, byID)
	assert.Equal(t, RobotStatusError, byID.Status)
	require.NotNil(t, byID.LastError)
	assert.Equal(t, "boom", *byID.LastError)
}

func TestRobotStore_GetByNameMissing(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()

	got, err := stores.Robots.GetByName(ctx, testAccountID(t), "нет-такого")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestRobotRunStore_Lifecycle(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "run-robot")

	// Создание запуска (AC-HAPPY.4): захват lease с owner-guard (T-28).
	run, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-test", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	require.NotEmpty(t, run.ID)

	got, err := stores.Runs.GetRunByID(ctx, testAccountID(t), run.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, RobotRunStarted, got.Status)

	// Переход в running (owner-guard)
	ok, err := stores.Runs.MarkRunRunningGuarded(ctx, testAccountID(t), run.ID, "inst-test")
	require.NoError(t, err)
	assert.True(t, ok)

	// Штатная остановка (AC-HAPPY.5): статус stopped, баланс/PnL недоступны (NULL)
	finishedAt := time.Now().UTC()
	err = stores.Runs.FinishRun(ctx, testAccountID(t), run.ID, RobotRunStopped, strPtr("stop"), nil, finishedAt)
	require.NoError(t, err)

	final, err := stores.Runs.GetRunByID(ctx, testAccountID(t), run.ID)
	require.NoError(t, err)
	assert.Equal(t, RobotRunStopped, final.Status)
	require.NotNil(t, final.FinishedAt)
	assert.Nil(t, final.InitialBalance)

	// «Зависший» started-запуск с истёкшим lease закрывается при новом старте (AC-EDGE.4 → take-over).
	stuck, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-test", -time.Second, time.Now().UTC())
	require.NoError(t, err)
	// Помечаем stuck истёкшим (имитация смерти владельца).
	_, err = db.Exec(`UPDATE robot_runs SET lease_until = now() - interval '5 seconds' WHERE id = $1`, stuck.ID)
	require.NoError(t, err)

	// Новый старт зачищает stuck и захватывает новый run.
	takeover, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-new", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	require.NotEmpty(t, takeover.ID)
	assert.NotEqual(t, stuck.ID, takeover.ID)

	stuckFinal, err := stores.Runs.GetRunByID(ctx, testAccountID(t), stuck.ID)
	require.NoError(t, err)
	assert.Equal(t, RobotRunCrashed, stuckFinal.Status)
}

func TestPositionStore_OpenCloseAndRecovery(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-robot")

	// Открытие позиции (AC-HAPPY.7) — legacy-путь: создаём сразу открытую позицию.
	pos := &FinamPosition{
		RobotID:     robot.ID,
		Symbol:      "CRU6@RTSX",
		Side:        "BUY",
		Status:      PositionStatusOpen,
		OpenedAt:    time.Now().UTC(),
		OpenOrderID: strPtr("order-1"),
		Exchange:    "finam",
	}
	err := positions.CreatePosition(ctx, testAccountID(t), pos)
	require.NoError(t, err)
	require.NotEmpty(t, pos.ID)

	// Восстановление открытых позиций (AC-HAPPY.10/14)
	open, err := positions.GetOpenPositionsByRobot(ctx, testAccountID(t), robot.ID)
	require.NoError(t, err)
	require.Len(t, open, 1)
	assert.Equal(t, PositionStatusOpen, open[0].Status)
	assert.Equal(t, "BUY", open[0].Side)

	// Закрытие позиции. Цена/комиссия/PnL на реальном пути NULL (AC-HAPPY.8); с t-34 ClosePosition
	// НЕ пишет их вовсе (единый автор агрегатов — трейд-лента, треб. 20) — close_price остаётся NULL.
	err = positions.ClosePositionRef(ctx, testAccountID(t), pos.ID, t63PositionRef(t, db, positions, testAccountID(t), pos.ID, "order-2"), time.Now().UTC())
	require.NoError(t, err)

	closed, err := positions.GetPositionByID(ctx, testAccountID(t), pos.ID)
	require.NoError(t, err)
	require.NotNil(t, closed)
	assert.Equal(t, PositionStatusClosed, closed.Status)
	assert.Equal(t, "BUY", closed.Side)
	require.NotNil(t, closed.CloseOrderID)
	assert.Equal(t, "order-2", *closed.CloseOrderID)
	assert.Nil(t, closed.ClosePrice, "ClosePosition не пишет close_price (t-34: трейд-лента — автор)")
	assert.Nil(t, closed.Commission)
	assert.Nil(t, closed.Pnl)

	// После закрытия открытых позиций для восстановления нет (AC-EDGE.1)
	open, err = positions.GetOpenPositionsByRobot(ctx, testAccountID(t), robot.ID)
	require.NoError(t, err)
	assert.Len(t, open, 0)
}

func TestPositionStore_CloseKeepsNullOnRealPath(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-null")

	// Открытие без заданных полей
	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "SELL", Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), pos))

	// Закрытие с NULL-данными (реальный путь)
	err := positions.ClosePositionRef(ctx, testAccountID(t), pos.ID, t63PositionRef(t, db, positions, testAccountID(t), pos.ID, "order-9"), time.Now().UTC())
	require.NoError(t, err)

	closed, err := positions.GetPositionByID(ctx, testAccountID(t), pos.ID)
	require.NoError(t, err)
	assert.Equal(t, PositionStatusClosed, closed.Status)
	assert.Nil(t, closed.ClosePrice)
	assert.Nil(t, closed.Commission)
	assert.Nil(t, closed.Pnl)
}

// TestPositionStore_TwoPhaseDraftToOpenAndAudit проверяет двухфазное создание (треб. 12c/25a):
// draft создаётся до размещения заявки, затем MarkOpen → GetOpenPositionsByRobot → ClosePosition,
// позиционные события (audit-trail) атомарно фиксируют переходы draft→open→closed (AC-RACE.5).
func TestPositionStore_TwoPhaseDraftToOpenAndAudit(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-twophase")

	// 1. Draft-позиция создаётся до размещения заявки (треб. 12c).
	draft := &FinamPosition{
		RobotID:  robot.ID,
		Symbol:   "CRU6@RTSX",
		Side:     "BUY",
		Status:   PositionStatusDraft,
		Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), draft))
	require.NotEmpty(t, draft.ID)

	// 2. Draft числится в GetDraftPositionsByRobot (обработка «зависших», AC-EDGE.6),
	// но НЕ в открытых (источник восстановления незатронут).
	drafts, err := positions.GetDraftPositionsByRobot(ctx, testAccountID(t), robot.ID)
	require.NoError(t, err)
	require.Len(t, drafts, 1)
	assert.Equal(t, PositionStatusDraft, drafts[0].Status)
	open, err := positions.GetOpenPositionsByRobot(ctx, testAccountID(t), robot.ID)
	require.NoError(t, err)
	assert.Empty(t, open)

	// 3. MarkOpen: draft → open с простановкой open_order_id и opened_at.
	require.NoError(t, positions.MarkOpenRef(ctx, testAccountID(t), draft.ID, t63PositionRef(t, db, positions, testAccountID(t), draft.ID, "order-open"), time.Now().UTC()))

	openAfter, err := positions.GetOpenPositionsByRobot(ctx, testAccountID(t), robot.ID)
	require.NoError(t, err)
	require.Len(t, openAfter, 1)
	assert.Equal(t, PositionStatusOpen, openAfter[0].Status)
	require.NotNil(t, openAfter[0].OpenOrderID)
	assert.Equal(t, "order-open", *openAfter[0].OpenOrderID)

	// 4. Закрытие open → closed.
	require.NoError(t, positions.ClosePositionRef(ctx, testAccountID(t), draft.ID, t63PositionRef(t, db, positions, testAccountID(t), draft.ID, "order-close"), time.Now().UTC()))

	// 5. Аудит зафиксировал последовательность переходов (треб. 26e, AC-RACE.5).
	events, err := positions.GetPositionEventsByPositionID(ctx, testAccountID(t), draft.ID)
	require.NoError(t, err)
	require.Len(t, events, 3, "создание + open + closed = 3 события")

	gotTo := make([]string, len(events))
	for i, e := range events {
		gotTo[i] = e.ToStatus
	}
	require.Equal(t, []string{PositionStatusDraft, PositionStatusOpen, PositionStatusClosed}, gotTo)

	// Создание draft — первое событие без from_status (пустая строка); далее фиксируются пары from→to.
	assert.Equal(t, "", events[0].FromStatus)
	assert.Equal(t, PositionStatusDraft, events[1].FromStatus)
	assert.Equal(t, PositionStatusOpen, events[2].FromStatus)
	require.NotNil(t, events[1].OrderID)
	assert.Equal(t, "order-open", *events[1].OrderID)
	require.NotNil(t, events[2].OrderID)
	assert.Equal(t, "order-close", *events[2].OrderID)

	// 6. Счётчик по статусам (замена CountByIsOpen, [B]).
	openN, err := positions.CountByStatus(ctx, testAccountID(t), PositionStatusOpen)
	require.NoError(t, err)
	assert.Zero(t, openN)
	closedN, err := positions.CountByStatus(ctx, testAccountID(t), PositionStatusClosed)
	require.NoError(t, err)
	assert.Equal(t, int64(1), closedN)
}

// TestPositionStore_TransitionsIdempotentAndInvalid проверяет идемпотентность переходов
// (AC-EDGE.10) и недопустимость перехода из закрытого состояния (AC-ERR.1).
func TestPositionStore_TransitionsIdempotentAndInvalid(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-idem")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), pos))

	// Идемпотентность: повторные MarkOpen/ClosePosition — no-op без дублей аудита.
	require.NoError(t, positions.MarkOpenRef(ctx, testAccountID(t), pos.ID, t63PositionRef(t, db, positions, testAccountID(t), pos.ID, "o1"), time.Now().UTC()))
	require.NoError(t, positions.MarkOpenRef(ctx, testAccountID(t), pos.ID, t63PositionRef(t, db, positions, testAccountID(t), pos.ID, "o1"), time.Now().UTC()))
	require.NoError(t, positions.ClosePositionRef(ctx, testAccountID(t), pos.ID, t63PositionRef(t, db, positions, testAccountID(t), pos.ID, "c1"), time.Now().UTC()))
	require.NoError(t, positions.ClosePositionRef(ctx, testAccountID(t), pos.ID, t63PositionRef(t, db, positions, testAccountID(t), pos.ID, "c1"), time.Now().UTC()))

	events, err := positions.GetPositionEventsByPositionID(ctx, testAccountID(t), pos.ID)
	require.NoError(t, err)
	require.Len(t, events, 3, "повторные no-op не создают лишних событий аудита")

	// Из закрытого состояния переход в open недопустим (AC-ERR.1).
	err = positions.MarkOpenRef(ctx, testAccountID(t), pos.ID, t63PositionRef(t, db, positions, testAccountID(t), pos.ID, "o2"), time.Now().UTC())
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPositionInvalidTransition)
}

// TestPositionStore_MarkFailedFromDraft — draft → failed (сбой исполнения, AC-ERR.1);
// после failed позиция не может быть открыта.
func TestPositionStore_MarkFailedFromDraft(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-fail")

	pos := &FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), pos))

	require.NoError(t, positions.MarkFailed(ctx, testAccountID(t), pos.ID, "order-rejected"))

	failed, err := positions.GetPositionByID(ctx, testAccountID(t), pos.ID)
	require.NoError(t, err)
	require.NotNil(t, failed)
	assert.Equal(t, PositionStatusFailed, failed.Status)

	// Переход из failed в open недопустим.
	err = positions.MarkOpenRef(ctx, testAccountID(t), pos.ID, t63PositionRef(t, db, positions, testAccountID(t), pos.ID, "o1"), time.Now().UTC())
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPositionInvalidTransition)
}

func TestOrderStore_IdempotentByOrderID(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	orders := NewOrderStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "ord-robot")

	o := &FinamOrder{
		OrderID:        "exchange-order-1",
		RobotID:        &robot.ID,
		Symbol:         "CRU6@RTSX",
		Side:           "BUY",
		Status:         strPtr("NEW"),
		Quantity:       decimal.NewFromInt(1),
		FilledQuantity: decimal.NewFromInt(1),
	}
	ok, err := orders.CreateOrder(ctx, testAccountID(t), o)
	require.NoError(t, err)
	assert.True(t, ok, "первая вставка должна пройти")
	require.NotEmpty(t, o.ID)

	// Повторная доставка того же ордера — без дубликата (AC-EDGE.5)
	dup := &FinamOrder{
		OrderID:        "exchange-order-1",
		Symbol:         "CRU6@RTSX",
		Side:           "BUY",
		Status:         strPtr("NEW"),
		Quantity:       decimal.NewFromInt(1),
		FilledQuantity: decimal.NewFromInt(1),
	}
	ok, err = orders.CreateOrder(ctx, testAccountID(t), dup)
	require.NoError(t, err)
	assert.False(t, ok, "повторная вставка должна быть подавлена уникальным ключом")

	got, err := orders.GetOrderByID(ctx, testAccountID(t), "exchange-order-1", "")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, o.ID, got.ID, "должна сохраниться ровно одна запись")
}

func strPtr(s string) *string { return &s }
