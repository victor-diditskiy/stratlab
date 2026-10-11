// run_metrics_test.go — учёт запусков (t-26, J.29, AC-HAPPY.14) и разграничение падения БД
// от пустого состояния (I.28, AC-HAPPY.15). Чистые юнит-тесты: для db_up=0 БД не нужна (closed-db).
package monitoring

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// TestRunMetrics_EmitsActiveAndFinished — после эмиссий RunManager'а /metrics содержит
// trading_runs_active{status} и trading_runs_finished_total{status,exit_reason} (J.29).
func TestRunMetrics_EmitsActiveAndFinished(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	rm := m.NewRunMetrics()

	rm.RunActive(store.RobotRunStarted, 1)
	rm.RunActive(store.RobotRunRunning, 1)
	rm.RunActive(store.RobotRunCrashed, -1)
	rm.RunFinished(store.RobotRunCrashed, "engine_panic")

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_runs_active{status="started"} 1`)
	assert.Contains(t, body, `trading_runs_active{status="running"} 1`)
	assert.Contains(t, body, `trading_runs_finished_total{exit_reason="engine_panic",status="crashed"} 1`)
}

// TestRunMetrics_EmptyExitReasonNormalized — отсутствие причины нормализуется к "unknown" (кардинальность).
func TestRunMetrics_EmptyExitReasonNormalized(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	rm := m.NewRunMetrics()
	rm.RunFinished(store.RobotRunStopped, "")

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_runs_finished_total{exit_reason="unknown",status="stopped"} 1`)
}

// TestMetrics_Collect_DBError_DbUpZero — при падении БД (closed sql.DB) Collect возвращает ошибку:
// trading_db_up=0 и рост trading_collect_errors_total (I.28, AC-HAPPY.15). БД не нужна — closed-db.
func TestMetrics_Collect_DBError_DbUpZero(t *testing.T) {
	// database/sql лениво соединяется: закрытый пул заставляет Robots.List вернуть «database is closed».
	db, err := sql.Open("postgres", "postgres://invalid@localhost:1/none?connect_timeout=1")
	require.NoError(t, err)
	require.NoError(t, db.Close()) // закрываем — следующий запрос падает

	m := NewMetrics(store.NewStore(db), nil, "account-1")
	err = m.Collect(context.Background())
	require.Error(t, err, "Collect на закрытой БД должен вернуть ошибку")

	body := getBody(t, m.Handler())
	assert.Contains(t, body, "trading_db_up 0")
	assert.Contains(t, body, "trading_collect_errors_total 1")

	// Повторная ошибка → счётчик растёт (рост по фактам, не только первый сбой).
	_ = m.Collect(context.Background())
	body = getBody(t, m.Handler())
	assert.Contains(t, body, "trading_collect_errors_total 2")
}

// TestMetrics_Collect_EmptyAlive_DbUpOne — живая БД с НУЛЁМ роботов → trading_db_up=1 (пустой дашборд
// не читается как «здоровый ноль»). Интеграционный: требует TEST_DATABASE_URL.
func TestMetrics_Collect_EmptyAlive_DbUpOne(t *testing.T) {
	t.Parallel()
	st, accountID := setupEmptyStore(t)
	m := NewMetrics(st, nil, accountID)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	require.NoError(t, m.Collect(ctx))

	body := getBody(t, m.Handler())
	assert.Contains(t, body, "trading_db_up 1")
	assert.Contains(t, body, "trading_robots 0")
}
