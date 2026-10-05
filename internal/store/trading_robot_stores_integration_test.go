package store

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Интеграционные тесты сторов торгового пути T-21 (finam_positions / finam_orders /
// position_events), дополняющие базовое покрытие robot_infra_store_test.go.
//
// Здесь фокус на НОВОЙ семантике рефакторинга:
//   - связь ордер↔позиция при создании заявки Executor'ом (треб. 12f): position_id вносится
//     из ExecutionRequest.PositionID атомарно, без пост-хок SetPositionID (реш. [G]);
//   - SetPositionID — back-compat legacy-пути (order-first) — остаётся рабочим;
//   - транзакционный аудит position_events для перехода draft→failed (AC-ERR.1/26);
//   - восстановление и счётчики не «протекают» между роботами (треб. 26 [B]).
//
// Запуск: как в robot_infra_store_test.go — нужен TEST_DATABASE_URL; в short mode скипаются.
// Хелперы setupRobotInfraTestDB/insertRobot/strPtr объявлены в robot_infra_store_test.go
// (один пакет store — доступны здесь).

// TestOrderStore_LinkOrderToPositionOnCreate проверяет путь Executor'а (треб. 12f):
// заявка сохраняется СРАЗУ со связанным position_id, без пост-хок связки.
func TestOrderStore_LinkOrderToPositionOnCreate(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	orders := NewOrderStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "ord-link")

	// Открывающая заявка принадлежит draft-позиции (Executor кладёт draft.ID в PositionID).
	draft := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusDraft, Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), draft))

	o := &FinamOrder{
		OrderID:        "exec-link-1",
		RobotID:        &robot.ID,
		PositionID:     draft.ID, // ключевое: связь на создании заявки
		Symbol:         "CRU6@RTSX",
		Side:           "BUY",
		Status:         strPtr("NEW"),
		Quantity:       decimal.NewFromInt(1),
		FilledQuantity: decimal.NewFromInt(1),
	}
	ok, err := orders.CreateOrder(ctx, testAccountID(t), o)
	require.NoError(t, err)
	assert.True(t, ok, "первая вставка должна пройти")

	got, err := orders.GetOrderByID(ctx, testAccountID(t), "exec-link-1", "")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, draft.ID, got.PositionID, "заявка должна быть связана с позицией на создании (12f)")
	require.NotNil(t, got.RobotID)
	assert.Equal(t, robot.ID, *got.RobotID)
}

// TestOrderStore_SetPositionID_BackCompat — legacy order-first путь: ордер создаётся до позиции
// (PositionID=""), связь проставляется позже через SetPositionID (OnPositionOpened/Closed).
func TestOrderStore_SetPositionID_BackCompat(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	orders := NewOrderStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "ord-backcompat")

	// Legacy: заявка без позиции.
	o := &FinamOrder{
		OrderID:        "legacy-1",
		RobotID:        &robot.ID,
		PositionID:     "", // legacy: позиции ещё нет
		Symbol:         "CRU6@RTSX",
		Side:           "SELL",
		Status:         strPtr("FILLED"),
		Quantity:       decimal.NewFromInt(1),
		FilledQuantity: decimal.NewFromInt(1),
	}
	ok, err := orders.CreateOrder(ctx, testAccountID(t), o)
	require.NoError(t, err)
	assert.True(t, ok)

	// Пост-хок связка с открытой позицией.
	pos := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "SELL",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), pos))

	require.NoError(t, orders.SetPositionID(ctx, testAccountID(t), "legacy-1", pos.ID))

	got, err := orders.GetOrderByID(ctx, testAccountID(t), "legacy-1", "")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, pos.ID, got.PositionID, "SetPositionID должен связать legacy-заявку с позицией")
}

// TestPositionStore_MarkFailedWritesAudit проверяет, что переход draft→failed атомарно
// фиксируется в position_events (AC-ERR.1/26) — не только меняется статус, но пишется событие.
func TestPositionStore_MarkFailedWritesAudit(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "pos-fail-audit")

	draft := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusDraft, Exchange: "finam",
	}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), draft))

	// Сбой исполнения: draft → failed.
	require.NoError(t, positions.MarkFailed(ctx, testAccountID(t), draft.ID, "order_rejected"))

	events, err := positions.GetPositionEventsByPositionID(ctx, testAccountID(t), draft.ID)
	require.NoError(t, err)
	require.Len(t, events, 2, "создание + failed = 2 события аудита")

	assert.Equal(t, "", events[0].FromStatus)
	assert.Equal(t, PositionStatusDraft, events[0].ToStatus)
	assert.Equal(t, PositionStatusDraft, events[1].FromStatus)
	assert.Equal(t, PositionStatusFailed, events[1].ToStatus)
}

// TestPositionStore_GetPositionByIDMissingReturnsNil — несуществующая позиция даёт nil (не ошибку).
func TestPositionStore_GetPositionByIDMissingReturnsNil(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	positions := NewPositionStore(db)
	ctx := context.Background()

	got, err := positions.GetPositionByID(ctx, testAccountID(t), "00000000-0000-0000-0000-000000000000")
	require.NoError(t, err)
	assert.Nil(t, got)
}

// TestPositionStore_RestoreFiltersByRobot — выборка открытых/draft позиций не «протекает» между
// роботами (треб. 26 [B]): у каждого робота своя позиция, восстановление берёт только свою.
func TestPositionStore_RestoreFiltersByRobot(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	positions := NewPositionStore(db)
	ctx := context.Background()

	robotA := insertRobot(t, ctx, stores, "restore-a")
	robotB := insertRobot(t, ctx, stores, "restore-b")

	// У A — открытая + draft; у B — открытая.
	openA := &FinamPosition{RobotID: robotA.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("a1"), Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), openA))
	draftA := &FinamPosition{RobotID: robotA.ID, Symbol: "CRU6@RTSX", Side: "SELL",
		Status: PositionStatusDraft, Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), draftA))
	openB := &FinamPosition{RobotID: robotB.ID, Symbol: "CRH6@RTSX", Side: "BUY",
		Status: PositionStatusOpen, OpenedAt: time.Now().UTC(), OpenOrderID: strPtr("b1"), Exchange: "finam"}
	require.NoError(t, positions.CreatePosition(ctx, testAccountID(t), openB))

	// Restore A: только его открытая позиция.
	openAonly, err := positions.GetOpenPositionsByRobot(ctx, testAccountID(t), robotA.ID)
	require.NoError(t, err)
	require.Len(t, openAonly, 1)
	assert.Equal(t, openA.ID, openAonly[0].ID)

	// Draft A: только его draft.
	draftAonly, err := positions.GetDraftPositionsByRobot(ctx, testAccountID(t), robotA.ID)
	require.NoError(t, err)
	require.Len(t, draftAonly, 1)
	assert.Equal(t, draftA.ID, draftAonly[0].ID)

	// Открытые B: только B (не пересекаются с A).
	openBonly, err := positions.GetOpenPositionsByRobot(ctx, testAccountID(t), robotB.ID)
	require.NoError(t, err)
	require.Len(t, openBonly, 1)
	assert.Equal(t, openB.ID, openBonly[0].ID)
	assert.NotEqual(t, openA.ID, openBonly[0].ID, "должен быть только свой символ/позиция")
}

// ============================================================================
// Полное покрытие экспортной поверхности RobotStore / RobotRunStore.
// Методы Create/Update/UpdateConfig/ListByIDs/Delete/SetRunBalance не вызываются
// в текущем flow T-21 (робот идёт через CreateOrGetByName/UpdateStatus и т.п.),
// но являются частью экспортного API стора — фиксируем их контракт интеграционными тестами.
// ============================================================================

// TestRobotStore_CreateAndDelete проверяет Create (жёсткая вставка с явным id) и Delete (каскад).
func TestRobotStore_CreateAndDelete(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()

	r := &Robot{
		ID:           "11111111-1111-1111-1111-111111111111",
		Name:         "create-robot",
		StrategyType: "FuturesUniversalClassic",
		Symbol:       "CRU6@RTSX",
		Exchange:     "finam",
		Status:       RobotStatusRunning,
		Config:       json.RawMessage(`{"version":"1"}`),
	}
	require.NoError(t, stores.Robots.Create(ctx, testAccountID(t), r))

	got, err := stores.Robots.GetByID(ctx, testAccountID(t), r.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "create-robot", got.Name)
	assert.Equal(t, RobotStatusRunning, got.Status)

	// Дубликат name при Create — ошибка (в отличие от CreateOrGetByName).
	dup := &Robot{
		ID: "22222222-2222-2222-2222-222222222222", Name: "create-robot",
		StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX", Exchange: "finam",
		Status: RobotStatusRunning,
	}
	require.Error(t, stores.Robots.Create(ctx, testAccountID(t), dup), "дубликат name должен давать ошибку")

	// Delete убирает запись (и каскадно связанные данные).
	require.NoError(t, stores.Robots.Delete(ctx, testAccountID(t), r.ID))
	gone, err := stores.Robots.GetByID(ctx, testAccountID(t), r.ID)
	require.NoError(t, err)
	assert.Nil(t, gone)
}

// TestRobotStore_UpdateAndUpdateConfig проверяет обновление изменяемых полей и конфига.
func TestRobotStore_UpdateAndUpdateConfig(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "update-robot")

	// Update: смена status/symbol + конфига.
	robot.Status = RobotStatusStopped
	robot.Symbol = "SBER@TQBR"
	robot.Config = json.RawMessage(`{"version":"2"}`)
	require.NoError(t, stores.Robots.Update(ctx, testAccountID(t), robot))

	got, err := stores.Robots.GetByID(ctx, testAccountID(t), robot.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, RobotStatusStopped, got.Status)
	assert.Equal(t, "SBER@TQBR", got.Symbol)

	// UpdateConfig: точечная перезапись конфига без прочих полей.
	require.NoError(t, stores.Robots.UpdateConfig(ctx, testAccountID(t), robot.ID, json.RawMessage(`{"version":"3"}`)))
	got2, err := stores.Robots.GetByID(ctx, testAccountID(t), robot.ID)
	require.NoError(t, err)
	require.NotNil(t, got2)
	require.NotNil(t, got2.Config)
	assert.JSONEq(t, `{"version":"3"}`, string(got2.Config))
	// Статус не тронут.
	assert.Equal(t, RobotStatusStopped, got2.Status)
}

// TestRobotStore_ListByIDs проверяет выборку нескольких роботов по списку id (метрики).
func TestRobotStore_ListByIDs(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	a := insertRobot(t, ctx, stores, "lbid-a")
	b := insertRobot(t, ctx, stores, "lbid-b")
	// Третий робот не должен попасть в выборку.
	_ = insertRobot(t, ctx, stores, "lbid-c")

	got, err := stores.Robots.ListByIDs(ctx, testAccountID(t), []string{a.ID, b.ID})
	require.NoError(t, err)
	require.Len(t, got, 2)
	names := map[string]bool{}
	for _, r := range got {
		names[r.Name] = true
	}
	assert.True(t, names["lbid-a"])
	assert.True(t, names["lbid-b"])
	assert.False(t, names["lbid-c"])

	// Пустой список — пустой результат, без ошибки.
	empty, err := stores.Robots.ListByIDs(ctx, testAccountID(t), nil)
	require.NoError(t, err)
	assert.Empty(t, empty)
}

// TestRobotRunStore_SetRunBalance проверяет запись баланса/PnL по запуску.
func TestRobotRunStore_SetRunBalance(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robot := insertRobot(t, ctx, stores, "bal-robot")

	run, err := stores.Runs.AcquireRun(ctx, testAccountID(t), robot.ID, "inst-test", testLeaseTTL, time.Now().UTC())
	require.NoError(t, err)

	require.NoError(t, stores.Runs.SetRunBalance(ctx, testAccountID(t), run.ID, 10000.0, 10500.0, 500.0))

	got, err := stores.Runs.GetRunByID(ctx, testAccountID(t), run.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.NotNil(t, got.InitialBalance)
	assert.True(t, decimal.NewFromFloat(10000.0).Equal(*got.InitialBalance))
	require.NotNil(t, got.FinalBalance)
	assert.True(t, decimal.NewFromFloat(10500.0).Equal(*got.FinalBalance))
	require.NotNil(t, got.Pnl)
	assert.True(t, decimal.NewFromFloat(500.0).Equal(*got.Pnl))
}
