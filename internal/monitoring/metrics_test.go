package monitoring

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

func setupMetricsTestDB(t *testing.T) *store.Store {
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
	return store.NewStore(db)
}

// getBody вызывает Handler() и возвращает тело ответа.
func getBody(t *testing.T, h http.Handler) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Body.String()
}

// TestMetricsHandler_ExposesRobotMetrics проверяет, что /metrics отдаёт метрики роботов (AC-HAPPY.13).
func TestMetricsHandler_ExposesRobotMetrics(t *testing.T) {
	st := setupMetricsTestDB(t)
	ctx := context.Background()

	// Саморегистрируем двух роботов для проверки статусов и количества
	_, err := st.Robots.CreateOrGetByName(ctx, &store.Robot{
		Name: "metrics-a", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	_, err = st.Robots.CreateOrGetByName(ctx, &store.Robot{
		Name: "metrics-b", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusStopped,
	})
	require.NoError(t, err)
	// Запуск и позиции
	robot, err := st.Robots.GetByName(ctx, "metrics-a")
	require.NoError(t, err)
	run := &store.RobotRun{RobotID: robot.ID, Status: store.RobotRunStarted, StartedAt: time.Now().UTC()}
	require.NoError(t, st.Runs.CreateRun(ctx, run))
	pos := &store.FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", OpenedAt: time.Now().UTC()}
	require.NoError(t, st.Positions.CreatePosition(ctx, pos))

	m := NewMetrics(st)
	require.NoError(t, m.Collect(ctx))

	body := getBody(t, m.Handler())
	assert.Contains(t, body, "trading_robots_total")
	assert.Contains(t, body, "trading_robots_status")
	assert.Contains(t, body, "trading_robot_runs_total")
	assert.Contains(t, body, "trading_robot_runs_status")
	assert.Contains(t, body, "trading_robot_errors_total")
	assert.Contains(t, body, "trading_robots_open_positions")
	assert.Contains(t, body, "trading_robots_closed_positions")
}

// TestMetricsHandler_EmptyRegistry проверяет, что /metrics при пустом/нулевом состоянии
// работает штатно без ошибки и паники, отдавая нулевые метрики (AC-EDGE.7).
func TestMetricsHandler_EmptyRegistry(t *testing.T) {
	// Пустой store-инстанс без данных в реестре роботов
	m := NewMetrics(setupEmptyStore(t))
	ctx := context.Background()
	require.NoError(t, m.Collect(ctx))

	body := getBody(t, m.Handler())
	assert.Contains(t, body, "trading_robots_total 0")
	assert.Contains(t, body, "trading_robots_open_positions 0")
}

// setupEmptyStore возвращает store без роботов (чек-понтер на пустую тест-БД).
func setupEmptyStore(t *testing.T) *store.Store {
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
	// Гарантируем пустой реестр
	_, _ = db.Exec("DELETE FROM robots")
	return st
}
