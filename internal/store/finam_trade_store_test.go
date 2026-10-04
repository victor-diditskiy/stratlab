package store

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

// Интеграционные тесты трейд-ленты (t-34, task-1.2): вставка/идемпотентность по trade_id (DO NOTHING),
// выборка по position_id/order_id. Запуск: TEST_DATABASE_URL (только тестовая БД, testdb.URL fail-fast).

// setupTradeTestDB открывает тестовую БД (testdb.URL — fail-fast против shares_analyzer) и очищает
// finam_trades по роботу в cleanup. Своя установка (не setupRobotInfraTestDB): не сносит robots каскадом.
func setupTradeTestDB(t *testing.T) (*sql.DB, func()) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dsn := testdb.URL(t)
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err, "Failed to connect to test database")
	require.NoError(t, db.Ping(), "Failed to ping test database")

	// cleanTradeRows удаляет ВСЕ трейды теста. trade_id — глобальный UNIQUE: следы прошлых запусков
	// (иные robot_id) иначе вызвали бы ложный конфликт DO NOTHING. finam_trades — append-only лента,
	// на которой строятся эти тесты; иных писателей трейдов в БД нет.
	cleanup := func() {
		_, _ = db.Exec(`DELETE FROM finam_trades`)
		db.Close()
	}
	return db, cleanup
}

func createTradeParents(t *testing.T, db *sql.DB, ctx context.Context, name string) (*Robot, *FinamPosition) {
	t.Helper()
	stores := NewStore(db)
	robot := insertRobot(t, ctx, stores, name)
	position := &FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: PositionStatusOpen,
		OpenedAt: time.Now().UTC(), Exchange: "finam",
	}
	require.NoError(t, NewPositionStore(db).CreatePosition(ctx, t63TestAccountID, position))
	return robot, position
}

// TestTradeStore_Insert_And_FindByPositionID — вставка трейда и выборка по position_id (AC-HAPPY.3):
// трейд пишется с положенными колонками; FindByPositionID отдаёт его упорядоченно.
func TestTradeStore_Insert_And_FindByPositionID(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	stores := NewTradeStore(db)
	ctx := context.Background()
	robot, position := createTradeParents(t, db, ctx, "trade-insert")
	at := time.Now().UTC().Truncate(time.Microsecond)

	tk := &FinamTrade{
		TradeID: "tr-1", OrderID: "o-1", PositionID: position.ID,
		Comment: "r:p:BUY", RobotID: &robot.ID,
		Symbol: "CRU6@RTSX", Side: "BUY", Price: 123.45,
		Size: decimal.NewFromFloat(2.5), TransactAt: at,
	}
	inserted, err := stores.Insert(ctx, t63TestAccountID, tk)
	require.NoError(t, err)
	assert.True(t, inserted, "первая вставка трейда должна пройти")

	got, err := stores.FindByPositionID(ctx, t63TestAccountID, position.ID)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "tr-1", got[0].TradeID)
	assert.Equal(t, "CRU6@RTSX", got[0].Symbol)
	assert.Equal(t, 123.45, got[0].Price)
	assert.True(t, got[0].Size.Equal(decimal.NewFromFloat(2.5)), "дробный size сохранён без потери (§10)")
	assert.Equal(t, at.Unix(), got[0].TransactAt.Unix())
}

// TestTradeStore_TradesSchema_Invariants — AC-EDGE.12 (инвариант и индекс): finam_trades.position_id —
// always NOT NULL и проиндексирован (пересчёт/восстановление выбирают по позиции; VWAP-выборка эффективна).
// Проверяем по схеме (pg_attribute/pg_index) — тип «integration / сборка миграции».
func TestTradeStore_TradesSchema_Invariants(t *testing.T) {
	db, cleanup := setupRobotInfraTestDB(t)
	defer cleanup()

	// position_id NOT NULL (AC-EDGE.12 — строк без позиции нет).
	var notNull bool
	require.NoError(t, db.QueryRow(`
		SELECT a.attnotnull
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = 'public' AND c.relname = 'finam_trades' AND a.attname = 'position_id'
	`).Scan(&notNull))
	require.True(t, notNull, "finam_trades.position_id должен быть NOT NULL (AC-EDGE.12)")

	// Индекс (или unique-constraint) по position_id — эффективная выборка по позиции.
	var idxCount int
	require.NoError(t, db.QueryRow(`
		SELECT count(*) FROM pg_index i
		JOIN pg_class c ON c.oid = i.indrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_class ic ON ic.oid = i.indexrelid
		WHERE n.nspname = 'public' AND c.relname = 'finam_trades'
		  AND ic.relname IN ('idx_finam_trades_position_id', 'finam_trades_position_id_key')
	`).Scan(&idxCount))
	require.GreaterOrEqual(t, idxCount, 1, "по position_id должен существовать индекс/constraint (AC-EDGE.12)")
}

// TestTradeStore_DuplicateTradeID_NoDuplicate — повторная вставка того же trade_id — DO NOTHING
// (AC-EDGE.12): дубль из другого источника/реплей не плодит вторую строку; выборка возвращает одну.
func TestTradeStore_DuplicateTradeID_NoDuplicate(t *testing.T) {
	db, cleanup := setupTradeTestDB(t)
	defer cleanup()

	stores := NewTradeStore(db)
	ctx := context.Background()
	robot, position := createTradeParents(t, db, ctx, "trade-duplicate")
	transactAt := time.Now().UTC()

	mk := func() *FinamTrade {
		return &FinamTrade{
			TradeID: "tr-dup", OrderID: "o-1", PositionID: position.ID,
			RobotID: &robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
			Price: 100, Size: decimal.NewFromInt(1), TransactAt: transactAt,
		}
	}
	inserted, err := stores.Insert(ctx, t63TestAccountID, mk())
	require.NoError(t, err)
	assert.True(t, inserted)
	inserted, err = stores.Insert(ctx, t63TestAccountID, mk())
	require.NoError(t, err)
	assert.False(t, inserted, "повторный trade_id не создаёт дубль (DO NOTHING)")

	got, err := stores.FindByPositionID(ctx, t63TestAccountID, position.ID)
	require.NoError(t, err)
	assert.Len(t, got, 1, "в позиции одна строка, несмотря на две вставки")
}

// (t-34/8.7 housekeeping) TestTradeStore_FindByOrderID удалён вместе с мёртвым методом FindByOrderID
// (восстановление идёт по position_id, дедуп — ON CONFLICT по trade_id).
