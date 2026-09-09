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
	_, err = st.Runs.AcquireRun(ctx, robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	pos := &store.FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: store.PositionStatusOpen, OpenedAt: time.Now().UTC()}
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

// TestTradingRecorder_EmitsMetrics проверяет, что рекордер торгового пути (треб. 30) инкрементирует
// счётчики и они попадают в /metrics. Чистый юнит-тест: БД не нужна, т.к. реестр рекордера не
// зависит от store (store требуется только в Collect для состояния роботов).
func TestTradingRecorder_EmitsMetrics(t *testing.T) {
	m := NewMetrics(nil) // store не используется, пока не вызван Collect
	r := m.NewTradingRecorder()

	r.SignalPublished("CRU6@RTSX")
	r.SignalPublished("CRU6@RTSX")
	r.SignalRejected("robot-a", "CRU6@RTSX", "in_flight")
	r.ExecutionRequested("CRU6@RTSX")
	r.ExecutionSucceeded("CRU6@RTSX")
	r.ExecutionFailed("CRU6@RTSX")
	r.PositionRestoreObserve("CRU6@RTSX", 0.05)
	r.OrderPlaceObserve("CRU6@RTSX", 0.11)
	r.RobotErrored("robot-a")
	r.RobotErrored("robot-a")

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `signals_published_total{symbol="CRU6@RTSX"} 2`)
	assert.Contains(t, body, `signals_rejected_total{reason="in_flight",symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body, `execution_requests_total{symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body, `execution_success_total{symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body, `execution_failure_total{symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body, "position_restore_duration_seconds_count")
	assert.Contains(t, body, "order_place_duration_seconds_count")
	// Задача 3: метрика контрол-плейна переходов в errored (robot-лейбл).
	assert.Contains(t, body, `trading_robot_errored_total{robot="robot-a"} 2`)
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

// TestTradingRecorder_AsyncMetrics_RobotIDLabel (task-3.1, AC-HAPPY.13): async-метрики слоя доставки
// экспонируются в /metrics с robotID как значением-лейблом; drop-счётчиков нет (глубина — gauge).
// Не требует БД: заполняем рекордер через narrow-интерфейс async-шины и проверяем тело /metrics.
func TestTradingRecorder_AsyncMetrics_RobotIDLabel(t *testing.T) {
	m := NewMetrics(nil)
	rec := m.NewTradingRecorder()

	// Имитация сигналов async-шины (интерфейс events.asyncMetrics): глубина/лаг/HOLD/применённые.
	rec.RobotQueueDepth("robot-a", 3)
	rec.RobotInFlight("robot-a", 1)
	rec.RobotHold("robot-a", 1)
	rec.RobotApplied("robot-a")
	rec.RobotWorkerObserve("robot-a", 0.01)

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `async_robot_queue_depth{robot="robot-a"} 3`)
	assert.Contains(t, body, `async_robot_in_flight{robot="robot-a"} 1`)
	assert.Contains(t, body, `async_robot_hold{robot="robot-a"} 1`)
	assert.Contains(t, body, `async_robot_applied_total{robot="robot-a"} 1`)
	assert.Contains(t, body, `async_robot_worker_duration_seconds_count{robot="robot-a"} 1`)
}
