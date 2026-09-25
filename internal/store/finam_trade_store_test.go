package store

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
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

// TestTradeStore_Insert_And_FindByPositionID — вставка трейда и выборка по position_id (AC-HAPPY.3):
// трейд пишется с положенными колонками; FindByPositionID отдаёт его упорядоченно.
func TestTradeStore_Insert_And_FindByPositionID(t *testing.T) {
	db, cleanup := setupTradeTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robotID := uuid.NewString()
	positionID := uuid.NewString()
	runID := uuid.NewString()
	at := time.Now().UTC().Truncate(time.Microsecond)

	tk := &FinamTrade{
		TradeID: "tr-1", OrderID: "o-1", PositionID: positionID,
		Comment: "r:p:BUY", RobotID: &robotID, RunID: &runID,
		Symbol: "CRU6@RTSX", Side: "BUY", Price: 123.45,
		Size: decimal.NewFromFloat(2.5), TransactAt: at,
	}
	inserted, err := stores.Trades.Insert(ctx, tk)
	require.NoError(t, err)
	assert.True(t, inserted, "первая вставка трейда должна пройти")

	got, err := stores.Trades.FindByPositionID(ctx, positionID)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "tr-1", got[0].TradeID)
	assert.Equal(t, "CRU6@RTSX", got[0].Symbol)
	assert.Equal(t, 123.45, got[0].Price)
	assert.True(t, got[0].Size.Equal(decimal.NewFromFloat(2.5)), "дробный size сохранён без потери (§10)")
	assert.Equal(t, at.Unix(), got[0].TransactAt.Unix())
}

// TestTradeStore_DuplicateTradeID_NoDuplicate — повторная вставка того же trade_id — DO NOTHING
// (AC-EDGE.12): дубль из другого источника/реплей не плодит вторую строку; выборка возвращает одну.
func TestTradeStore_DuplicateTradeID_NoDuplicate(t *testing.T) {
	db, cleanup := setupTradeTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robotID := uuid.NewString()
	positionID := uuid.NewString()

	mk := func() *FinamTrade {
		return &FinamTrade{
			TradeID: "tr-dup", OrderID: "o-1", PositionID: positionID,
			RobotID: &robotID, Symbol: "CRU6@RTSX", Side: "BUY",
			Price: 100, Size: decimal.NewFromInt(1), TransactAt: time.Now().UTC(),
		}
	}
	inserted, err := stores.Trades.Insert(ctx, mk())
	require.NoError(t, err)
	assert.True(t, inserted)
	inserted, err = stores.Trades.Insert(ctx, mk())
	require.NoError(t, err)
	assert.False(t, inserted, "повторный trade_id не создаёт дубль (DO NOTHING)")

	got, err := stores.Trades.FindByPositionID(ctx, positionID)
	require.NoError(t, err)
	assert.Len(t, got, 1, "в позиции одна строка, несмотря на две вставки")
}

// TestTradeStore_FindByOrderID — выборка трейдов по заявке (восстановление/дедуп).
func TestTradeStore_FindByOrderID(t *testing.T) {
	db, cleanup := setupTradeTestDB(t)
	defer cleanup()

	stores := NewStore(db)
	ctx := context.Background()
	robotID := uuid.NewString()

	_, err := stores.Trades.Insert(ctx, &FinamTrade{
		TradeID: "tr-a", OrderID: "o-9", PositionID: uuid.NewString(),
		RobotID: &robotID, Symbol: "CRU6@RTSX", Side: "SELL",
		Price: 50, Size: decimal.NewFromInt(1), TransactAt: time.Now().UTC(),
	})
	require.NoError(t, err)

	got, err := stores.Trades.FindByOrderID(ctx, "o-9")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "tr-a", got[0].TradeID)
}
