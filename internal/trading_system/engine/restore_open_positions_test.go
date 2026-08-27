package engine

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/orders"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// restorableStrategy — фейк-стратегия, записывающая восстановленные позиции.
type restorableStrategy struct {
	name        string
	restored    []*orders.Order
	restoreErrs error
}

func (s *restorableStrategy) Name() string { return s.name }
func (s *restorableStrategy) HandleCandle(context.Context, *PriceHistory, *store.PriceCandle) error {
	return nil
}
func (s *restorableStrategy) RestorePosition(_ context.Context, order *orders.Order, state *orders.OrderState) error {
	if s.restoreErrs != nil {
		return s.restoreErrs
	}
	s.restored = append(s.restored, order)
	return nil
}

func setupRestoreTestDB(t *testing.T) (*store.Store, *sql.DB) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL environment variable is not set")
	}
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM robots")
		db.Close()
	})
	st := store.NewStore(db)
	_, _ = db.Exec("DELETE FROM robots")
	return st, db
}

// TestRestoreOpenPositions_FromDB проверяет восстановление открытой позиции робота
// из finam_positions (R3.4, AC-HAPPY.10/11).
func TestRestoreOpenPositions_FromDB(t *testing.T) {
	st, _ := setupRestoreTestDB(t)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, &store.Robot{
		Name: "restore-robot", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)

	// Открытая позиция в БД (источник истины для восстановления).
	pos := &store.FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY",
		IsOpen: true, OpenedAt: time.Now().UTC(), OpenOrderID: sp("open-9"), Exchange: "finam"}
	require.NoError(t, st.Positions.CreatePosition(ctx, pos))

	strategy := &restorableStrategy{name: "fake"}
	n, err := RestoreOpenPositions(ctx, st.Positions, robot.ID, strategy)
	require.NoError(t, err)
	assert.Equal(t, 1, n, "одна открытая позиция восстановлена")
	require.Len(t, strategy.restored, 1)
	assert.Equal(t, "CRU6@RTSX", strategy.restored[0].Symbol)
	assert.Equal(t, v1.Side_SIDE_BUY, strategy.restored[0].Side)
}

// TestRestoreOpenPositions_CleanStart — без открытых позиций чистое восстановление (AC-EDGE.1).
func TestRestoreOpenPositions_CleanStart(t *testing.T) {
	st, _ := setupRestoreTestDB(t)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, &store.Robot{
		Name: "restore-clean", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)

	strategy := &restorableStrategy{name: "fake"}
	n, err := RestoreOpenPositions(ctx, st.Positions, robot.ID, strategy)
	require.NoError(t, err)
	assert.Zero(t, n, "чистый старт без позиций — пропуск восстановления")
	assert.Empty(t, strategy.restored)
}

// TestRestoreOpenPositions_NonRestorer — стратегия без PositionRestorer не ломается (пропуск).
func TestRestoreOpenPositions_NonRestorer(t *testing.T) {
	st, _ := setupRestoreTestDB(t)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, &store.Robot{
		Name: "restore-norestorer", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	_ = st.Positions.CreatePosition(ctx, &store.FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", IsOpen: true,
		OpenedAt: time.Now().UTC(), Exchange: "finam",
	})

	// Простая стратегия БЕЗ метода RestorePosition.
	strategy := &fakeStrategy{name: "fake", symbol: testSymbol}
	n, err := RestoreOpenPositions(ctx, st.Positions, robot.ID, strategy)
	require.NoError(t, err)
	assert.Zero(t, n, "стратегия без поддержки восстановления — пропуск")
}

// TestRestoreOpenPositions_RestoreError — ошибка инжекции фатальна (AC-ERR.4).
func TestRestoreOpenPositions_RestoreError(t *testing.T) {
	st, _ := setupRestoreTestDB(t)
	ctx := context.Background()

	robot, err := st.Robots.CreateOrGetByName(ctx, &store.Robot{
		Name: "restore-err", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	require.NoError(t, st.Positions.CreatePosition(ctx, &store.FinamPosition{
		RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", IsOpen: true,
		OpenedAt: time.Now().UTC(), Exchange: "finam",
	}))

	strategy := &restorableStrategy{name: "fake", restoreErrs: sentinelErr}
	n, err := RestoreOpenPositions(ctx, st.Positions, robot.ID, strategy)
	require.Error(t, err)
	assert.Zero(t, n)
}

func sp(s string) *string { return &s }
