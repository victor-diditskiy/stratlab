package monitoring

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	_ "github.com/lib/pq"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
)

func setupMetricsTestDB(t *testing.T) (*store.Store, *store.PositionStore) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM robots")
		db.Close()
	})
	return store.NewStore(db), store.NewPositionStore(db)
}

// getBody вызывает Handler() и возвращает тело ответа.
func getBody(t *testing.T, h http.Handler) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Body.String()
}

// assertAbsentMetric проверяет, что метрика с именем name не экспонируется (нет ряда `name{...}`/`name v`).
// Учитывает, что новое имя (trading_*) может содержать старое как подстроку, поэтому сравнение идёт
// по началу строки-ряда, а не по substring (M2/блок M, AC-HAPPY.2).
func assertAbsentMetric(t *testing.T, body, name string) {
	t.Helper()
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}
		if strings.HasPrefix(line, name+"{") || strings.HasPrefix(line, name+" ") {
			t.Fatalf("старое имя метрики всё ещё эмитится: %q (ряд %q)", name, line)
		}
	}
}

// descriptorString возвращает descriptor коллектора до создания series. Это позволяет отличить
// динамический variable label от ConstLabels: в обоих случаях text exposition выглядит одинаково.
func descriptorString(t *testing.T, collector prometheus.Collector) string {
	t.Helper()
	descCh := make(chan *prometheus.Desc, 1)
	collector.Describe(descCh)
	return (<-descCh).String()
}

// TestRobotScopeMetrics_AccountIsFirstDynamicLabel фиксирует AC-HAPPY.12/21 и AC-EDGE.6:
// account должен быть первым variable label каждого robot-scope helper, а не ConstLabels.
func TestRobotScopeMetrics_AccountIsFirstDynamicLabel(t *testing.T) {
	m := NewMetrics(nil, nil, "metrics-account")
	recorder := m.NewTradingRecorder("helper-account")
	tradeLens := m.NewTradeLensMetrics("helper-account")
	priceStream := m.NewPriceStreamMetrics("helper-account")
	health := m.NewHealthRegistry("helper-account")
	panicMetrics := m.NewPanicMetrics("helper-account")
	supervisor := m.NewSupervisorMetrics("helper-account")

	for name, tc := range map[string]struct {
		collector prometheus.Collector
		labels    string
	}{
		"trading recorder": {recorder.signalsPublished, "{account,robot,symbol}"},
		"trade lens":       {tradeLens.attributed, "{account,robot,method}"},
		"price stream":     {priceStream.lost, "{account,robot,symbol}"},
		"health":           {health.up, "{account,robot}"},
		"panic":            {panicMetrics.robot, "{account,robot}"},
		"supervisor":       {supervisor.reconcileErrors, "{account}"},
	} {
		t.Run(name, func(t *testing.T) {
			desc := descriptorString(t, tc.collector)
			assert.Contains(t, desc, "variableLabels: "+tc.labels)
			assert.Contains(t, desc, "constLabels: {}")
		})
	}
}

// TestMetricsHandler_ExposesRobotMetrics проверяет, что /metrics отдаёт метрики роботов (AC-HAPPY.13).
func TestMetricsHandler_ExposesRobotMetrics(t *testing.T) {
	st, positions := setupMetricsTestDB(t)
	ctx := context.Background()

	// Саморегистрируем двух роботов для проверки статусов и количества
	_, err := st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "metrics-a", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusRunning,
	})
	require.NoError(t, err)
	_, err = st.Robots.CreateOrGetByName(ctx, "account-1", &store.Robot{
		Name: "metrics-b", StrategyType: "FuturesUniversalClassic", Symbol: "CRU6@RTSX",
		Status: store.RobotStatusStopped,
	})
	require.NoError(t, err)
	// Запуск и позиции
	robot, err := st.Robots.GetByName(ctx, "account-1", "metrics-a")
	require.NoError(t, err)
	_, err = st.Runs.AcquireRun(ctx, "account-1", robot.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	pos := &store.FinamPosition{RobotID: robot.ID, Symbol: "CRU6@RTSX", Side: "BUY", Status: store.PositionStatusOpen, OpenedAt: time.Now().UTC()}
	require.NoError(t, positions.CreatePosition(ctx, "account-1", pos))

	m := NewMetrics(st, positions, "account-1")
	require.NoError(t, m.Collect(ctx))

	body := getBody(t, m.Handler())
	assert.Contains(t, body, "trading_robots")
	assert.Contains(t, body, "trading_robots_status")
	assert.Contains(t, body, "trading_runs_status")
	assert.Contains(t, body, "trading_runs_errored")
	assert.Contains(t, body, "trading_robots_open_positions")
	assert.Contains(t, body, "trading_robots_closed_positions")
}

// TestMetricsHandler_EmptyRegistry проверяет, что /metrics при пустом/нулевом состоянии
// работает штатно без ошибки и паники, отдавая нулевые метрики (AC-EDGE.7).
func TestMetricsHandler_EmptyRegistry(t *testing.T) {
	// Пустой store-инстанс без данных в реестре роботов
	m := NewMetrics(setupEmptyStore(t), nil, "account-1")
	ctx := context.Background()
	require.NoError(t, m.Collect(ctx))

	body := getBody(t, m.Handler())
	assert.Contains(t, body, "trading_robots 0")
	assert.Contains(t, body, `trading_robots_open_positions{account="account-1"} 0`)
}

// TestMetrics_PositionGaugesAccountLabel фиксирует process-account на DB-срезах позиций.
func TestMetrics_PositionGaugesAccountLabel(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	m.openPositions.WithLabelValues(m.accountID).Set(2)
	m.closedPosit.WithLabelValues(m.accountID).Set(7)

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_robots_open_positions{account="account-1"} 2`)
	assert.Contains(t, body, `trading_robots_closed_positions{account="account-1"} 7`)
}

// TestTradingRecorder_EmitsMetrics проверяет, что рекордер торгового пути (треб. 30) инкрементирует
// счётчики и они попадают в /metrics. Чистый юнит-тест: БД не нужна, т.к. реестр рекордера не
// зависит от store (store требуется только в Collect для состояния роботов).
func TestTradingRecorder_EmitsMetrics(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1") // store не используется, пока не вызван Collect
	r := m.NewTradingRecorder("account-1")

	r.SignalPublished("robot-a", "CRU6@RTSX")
	r.SignalPublished("robot-a", "CRU6@RTSX")
	r.SignalRejected("robot-b", "CRU6@RTSX", "in_flight")
	r.ExecutionRequested("robot-a", "CRU6@RTSX")
	r.ExecutionSucceeded("robot-a", "CRU6@RTSX")
	r.ExecutionFailed("robot-a", "CRU6@RTSX")
	r.PositionRestoreObserve("robot-a", 0.05)
	r.OrderPlaceObserve("robot-a", 0.11)
	r.RobotErrored("robot-a")
	r.RobotErrored("robot-a")

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_signal_published_total{account="account-1",robot="robot-a",symbol="CRU6@RTSX"} 2`)
	assert.Contains(t, body, `trading_signal_rejected_total{account="account-1",reason="in_flight",robot="robot-b",symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body, `trading_execution_requests_total{account="account-1",robot="robot-a",symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body, `trading_execution_success_total{account="account-1",robot="robot-a",symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body, `trading_execution_failure_total{account="account-1",robot="robot-a",symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body, `trading_position_restore_duration_seconds_count{account="account-1",robot="robot-a"} 1`)
	assert.Contains(t, body, `trading_order_place_duration_seconds_count{account="account-1",robot="robot-a"} 1`)
	// Старые имена пути сделки НЕ эмиттятся (M2, блок M, AC-HAPPY.2).
	for _, old := range []string{
		"signals_published_total", "signals_rejected_total",
		"execution_requests_total", "execution_success_total", "execution_failure_total",
		"order_place_duration_seconds", "position_restore_duration_seconds",
	} {
		assertAbsentMetric(t, body, old)
	}
	// Задача 3: метрика контрол-плейна переходов в errored (robot-лейбл).
	assert.Contains(t, body, `trading_robot_errored_total{account="account-1",robot="robot-a"} 2`)
}

// TestTradingRecorder_M2_SharedStreamRobotAttribution (AC-EDGE.1): два робота подписаны на ОДИН символ
// (shared-stream, t-24) и публикуют сигналы — каждый сигнал атрибутируется своим robot. Ряды НЕ
// сливаются: {account="account-1",robot=A,symbol=S} и {account="account-1",robot=B,symbol=S} существуют раздельно.
func TestTradingRecorder_M2_SharedStreamRobotAttribution(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	r := m.NewTradingRecorder("account-1")

	const symbol = "CRU6@RTSX"
	r.SignalPublished("robot-A", symbol)
	r.SignalPublished("robot-A", symbol)
	r.SignalPublished("robot-B", symbol)
	r.SignalRejected("robot-B", symbol, "in_flight")

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_signal_published_total{account="account-1",robot="robot-A",symbol="CRU6@RTSX"} 2`)
	assert.Contains(t, body, `trading_signal_published_total{account="account-1",robot="robot-B",symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body, `trading_signal_rejected_total{account="account-1",reason="in_flight",robot="robot-B",symbol="CRU6@RTSX"} 1`)
}

// setupEmptyStore возвращает store без роботов (чек-понтер на пустую тест-БД).
func setupEmptyStore(t *testing.T) *store.Store {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	dsn := testdb.URL(t) // fail-fast: основной БД shares_analyzer / не *_test — тест падает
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
	m := NewMetrics(nil, nil, "account-1")
	rec := m.NewTradingRecorder("account-1")

	// Имитация сигналов async-шины (интерфейс events.asyncMetrics): глубина/лаг/HOLD/применённые.
	rec.RobotQueueDepth("robot-a", 3)
	rec.RobotInFlight("robot-a", 1)
	rec.RobotHold("robot-a", 1)
	rec.RobotApplied("robot-a")
	rec.RobotWorkerObserve("robot-a", 0.01)

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_async_queue_depth{account="account-1",robot="robot-a"} 3`)
	assert.Contains(t, body, `trading_async_in_flight{account="account-1",robot="robot-a"} 1`)
	assert.Contains(t, body, `trading_async_hold{account="account-1",robot="robot-a"} 1`)
	assert.Contains(t, body, `trading_async_applied_total{account="account-1",robot="robot-a"} 1`)
	assert.Contains(t, body, `trading_async_worker_duration_seconds_count{account="account-1",robot="robot-a"} 1`)
}

func setupT63MetricsDB(t *testing.T) (*sql.DB, *store.Store, *store.PositionStore, string) {
	t.Helper()
	db, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	accountID := "t63-metrics-" + uuid.NewString()
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM positions WHERE account_id = $1", accountID)
		_, _ = db.Exec("DELETE FROM robot_runs WHERE account_id = $1", accountID)
		_, _ = db.Exec("DELETE FROM robots WHERE account_id = $1", accountID)
		_ = db.Close()
	})
	return db, store.NewStore(db), store.NewPositionStore(db), accountID
}

func createT63MetricRobot(t *testing.T, ctx context.Context, st *store.Store, positions *store.PositionStore, accountID, name string, status store.RobotStatus, openPositions int) *store.Robot {
	t.Helper()
	robot, err := st.Robots.CreateOrGetByName(ctx, accountID, &store.Robot{
		Name: name, StrategyType: "FuturesUniversalClassic", Symbol: "T63@TEST", Status: status,
	})
	require.NoError(t, err)
	for i := 0; i < openPositions; i++ {
		require.NoError(t, positions.CreatePosition(ctx, accountID, &store.FinamPosition{
			RobotID: robot.ID, Symbol: "T63@TEST", Side: "BUY", Status: store.PositionStatusOpen, OpenedAt: time.Now().UTC(),
		}))
	}
	return robot
}

func TestT63_AC_OBS_001_Store(t *testing.T) {
	ctx := context.Background()
	_, stA, posA, accountA := setupT63MetricsDB(t)
	_, stB, posB, accountB := setupT63MetricsDB(t)

	robotA := createT63MetricRobot(t, ctx, stA, posA, accountA, "same-name", store.RobotStatusRunning, 1)
	robotB := createT63MetricRobot(t, ctx, stB, posB, accountB, "same-name", store.RobotStatusRunning, 2)
	createT63MetricRobot(t, ctx, stB, posB, accountB, "second", store.RobotStatusStopped, 0)
	_, err := stA.Runs.AcquireRun(ctx, accountA, robotA.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)
	_, err = stB.Runs.AcquireRun(ctx, accountB, robotB.ID, "", 0, time.Now().UTC())
	require.NoError(t, err)

	mA := NewMetrics(stA, posA, accountA)
	mB := NewMetrics(stB, posB, accountB)
	require.NoError(t, mA.Collect(ctx))
	require.NoError(t, mB.Collect(ctx))
	bodyA, bodyB := getBody(t, mA.Handler()), getBody(t, mB.Handler())
	require.Contains(t, bodyA, "trading_robots 1")
	require.Contains(t, bodyB, "trading_robots 2")
	require.Contains(t, bodyA, `trading_robots_status{status="running"} 1`)
	require.NotContains(t, bodyA, `trading_robots_status{status="stopped"}`)
	require.Contains(t, bodyB, `trading_robots_status{status="stopped"} 1`)
	require.Contains(t, bodyA, `trading_runs_status{status="started"} 1`)
	require.Contains(t, bodyB, `trading_runs_status{status="started"} 1`)
	require.Contains(t, bodyA, `trading_robots_open_positions{account="`+accountA+`"} 1`)
	require.Contains(t, bodyB, `trading_robots_open_positions{account="`+accountB+`"} 2`)
	require.NotContains(t, bodyA, accountB)
	require.NotContains(t, bodyB, accountA)
}

func TestT63_AC_OBS_002_Component(t *testing.T) {
	ctx := context.Background()
	_, stA, posA, accountA := setupT63MetricsDB(t)
	_, stB, posB, accountB := setupT63MetricsDB(t)
	robotA := createT63MetricRobot(t, ctx, stA, posA, accountA, "robot-a", store.RobotStatusRunning, 0)
	createT63MetricRobot(t, ctx, stB, posB, accountB, "robot-b", store.RobotStatusRunning, 0)
	mA, mB := NewMetrics(stA, posA, accountA), NewMetrics(stB, posB, accountB)
	require.NoError(t, mA.Collect(ctx))
	require.NoError(t, mB.Collect(ctx))
	require.Contains(t, getBody(t, mA.Handler()), `trading_robots_status{status="running"} 1`)
	require.NoError(t, stA.Robots.UpdateStatus(ctx, accountA, robotA.ID, store.RobotStatusStopped, nil))
	require.NoError(t, mA.Collect(ctx))
	bodyA := getBody(t, mA.Handler())
	require.NotContains(t, bodyA, `trading_robots_status{status="running"}`)
	require.Contains(t, bodyA, `trading_robots_status{status="stopped"} 1`)
	require.Contains(t, getBody(t, mB.Handler()), `trading_robots_status{status="running"} 1`)
}

func TestT63_AC_OBS_003_Component(t *testing.T) {
	ctx := context.Background()
	db, st, _, accountID := setupT63MetricsDB(t)
	robot := createT63MetricRobot(t, ctx, st, store.NewPositionStore(db), accountID, "robot", store.RobotStatusRunning, 0)
	m := NewMetrics(st, nil, accountID)
	require.NoError(t, m.Collect(ctx))
	require.Contains(t, getBody(t, m.Handler()), "trading_db_up 1")

	require.NoError(t, db.Close())
	require.Error(t, m.Collect(ctx))
	failed := getBody(t, m.Handler())
	require.Contains(t, failed, "trading_db_up 0")
	require.Contains(t, failed, "trading_collect_errors_total 1")
	require.Contains(t, failed, "trading_robots 1", "ошибка не должна публиковать выдуманный ноль")

	recoveryDB, err := sql.Open("postgres", testdb.URL(t))
	require.NoError(t, err)
	require.NoError(t, recoveryDB.Ping())
	t.Cleanup(func() { _ = recoveryDB.Close() })
	m.store = store.NewStore(recoveryDB)
	require.NoError(t, m.store.Robots.Delete(ctx, accountID, robot.ID))
	require.NoError(t, m.Collect(ctx))
	recovered := getBody(t, m.Handler())
	require.Contains(t, recovered, "trading_db_up 1")
	require.Contains(t, recovered, "trading_collect_errors_total 1")
	require.Contains(t, recovered, "trading_robots 0")
	require.NotContains(t, recovered, `trading_robots_status{status="running"}`)
}

func TestT63_AC_OBS_005_Contract(t *testing.T) {
	m := NewMetrics(nil, nil, "account-safe")
	recorder := m.NewTradingRecorder("account-safe")
	recorder.ExecutionRequested("robot-safe", "T63@TEST")
	recorder.ExecutionSucceeded("robot-safe", "T63@TEST")
	recorder.OrderPlaceObserve("robot-safe", 0.01)
	body := getBody(t, m.Handler())

	require.Contains(t, descriptorString(t, recorder.execRequests), "variableLabels: {account,robot,symbol}")
	require.Contains(t, body, `trading_execution_requests_total{account="account-safe",robot="robot-safe",symbol="T63@TEST"} 1`)
	require.Contains(t, body, `trading_execution_success_total{account="account-safe",robot="robot-safe",symbol="T63@TEST"} 1`)
	require.Contains(t, body, `trading_order_place_duration_seconds_count{account="account-safe",robot="robot-safe"} 1`)
	for _, forbidden := range []string{"order_id=", "trade_id=", "position_id=", "request_id="} {
		require.NotContains(t, body, forbidden)
	}
}

// t63R14MetricsDB изолирует fixtures и удаление membership от общей тестовой БД.
func t63R14MetricsDB(t *testing.T) *sql.DB {
	t.Helper()
	u, err := url.Parse(testdb.URL(t))
	require.NoError(t, err)
	adminURL := *u
	adminURL.Path = "/postgres"
	admin, err := sql.Open("postgres", adminURL.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, admin.Close()) })
	name := "t63_metrics_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	t.Cleanup(func() { _, err := admin.Exec(`DROP DATABASE "` + name + `" WITH (FORCE)`); require.NoError(t, err) })
	u.Path = "/" + name
	db, err := sql.Open("postgres", u.String())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	out, err := exec.Command("goose", "-dir", "../../migrations", "postgres", u.String(), "up-to", "20261002000001").CombinedOutput()
	require.NoError(t, err, "%s", strings.ReplaceAll(string(out), u.String(), "[test DSN]"))
	return db
}

func TestT63R11ScopedMetrics(t *testing.T) {
	t.Run("AC_OBS_005", TestRobotScopeMetrics_AccountIsFirstDynamicLabel)
	for _, id := range []string{"AC_OBS_001", "AC_OBS_002"} {
		t.Run(id, func(t *testing.T) {
			db := t63R14MetricsDB(t)
			ctx := context.Background()
			st, ps := store.NewStore(db), store.NewPositionStore(db)
			for accountIndex, account := range []string{"A", "B"} {
				for statusIndex, status := range []store.RobotStatus{store.RobotStatusRunning, store.RobotStatusStopped, store.RobotStatusError, store.RobotStatusPendingStop, store.RobotStatusTerminated} {
					for n := 0; n < (accountIndex+1)*(statusIndex+1); n++ {
						r, err := st.Robots.CreateOrGetByName(ctx, account, &store.Robot{Name: fmt.Sprintf("same-%d-%d", statusIndex, n), StrategyType: "FuturesUniversalClassic", Symbol: "TEST@TEST", Status: status})
						require.NoError(t, err)
						for _, rs := range []string{[]string{"started", "running", "stopped", "crashed", "completed"}[statusIndex]} {
							_, err = db.Exec(`INSERT INTO robot_runs(robot_id,status) VALUES($1,$2)`, r.ID, rs)
							require.NoError(t, err)
						}
						for _, status := range []string{store.PositionStatusOpen, store.PositionStatusClosed} {
							require.NoError(t, ps.CreatePosition(ctx, account, &store.FinamPosition{RobotID: r.ID, Symbol: r.Symbol, Side: "BUY", Status: status, OpenedAt: time.Unix(100, 0).UTC()}))
						}
					}
				}
			}
			a, b := NewMetrics(st, ps, "A"), NewMetrics(st, ps, "B")
			check := func(m *Metrics) { t.Helper(); require.NoError(t, m.Collect(ctx)); t63R14CheckDBGauges(t, db, m) }
			check(a)
			check(b)
			bBefore := getBody(t, b.Handler())
			if id == "AC_OBS_002" {
				_, err := db.Exec(`UPDATE robots SET status='stopped' WHERE account_id='A'`)
				require.NoError(t, err)
				_, err = db.Exec(`UPDATE robot_runs SET status='completed' WHERE robot_id IN (SELECT id FROM robots WHERE account_id='A')`)
				require.NoError(t, err)
				_, err = db.Exec(`UPDATE finam_positions SET status='closed' WHERE account_id='A'`)
				require.NoError(t, err)
				check(a)
				check(b)
				require.Equal(t, bBefore, getBody(t, b.Handler()))
				// Только созданные здесь строки: после удаления зависимостей штатный history guard разрешает empty snapshot.
				for _, query := range []string{`DELETE FROM position_events WHERE robot_id IN (SELECT id::text FROM robots WHERE account_id='A')`, `DELETE FROM finam_positions WHERE account_id='A'`, `DELETE FROM robot_runs WHERE robot_id IN (SELECT id FROM robots WHERE account_id='A')`, `DELETE FROM robots WHERE account_id='A'`} {
					_, err = db.Exec(query)
					require.NoError(t, err)
				}
				check(a)
				check(b)
				require.Equal(t, bBefore, getBody(t, b.Handler()))
			}
		})
	}
}

func t63R14CheckDBGauges(t *testing.T, db *sql.DB, m *Metrics) {
	t.Helper()
	expected := map[string]map[string]float64{}
	for _, q := range []struct{ name, sql string }{
		{"trading_robots", `SELECT '',count(*) FROM robots WHERE account_id=$1`},
		{"trading_robots_status", `SELECT status,count(*) FROM robots WHERE account_id=$1 GROUP BY status`},
		{"trading_runs_status", `SELECT r.status,count(*) FROM robot_runs r JOIN robots b ON b.id=r.robot_id WHERE b.account_id=$1 GROUP BY r.status`},
		{"trading_runs_errored", `SELECT '',count(*) FROM robot_runs r JOIN robots b ON b.id=r.robot_id WHERE b.account_id=$1 AND r.status='crashed'`},
		{"trading_robots_open_positions", `SELECT '',count(*) FROM finam_positions WHERE account_id=$1 AND status='open'`},
		{"trading_robots_closed_positions", `SELECT '',count(*) FROM finam_positions WHERE account_id=$1 AND status='closed'`},
	} {
		expected[q.name] = map[string]float64{}
		rows, err := db.Query(q.sql, m.accountID)
		require.NoError(t, err)
		for rows.Next() {
			var label string
			var n float64
			require.NoError(t, rows.Scan(&label, &n))
			expected[q.name][label] = n
		}
		require.NoError(t, rows.Err())
		require.NoError(t, rows.Close())
	}
	families, err := m.reg.Gather()
	require.NoError(t, err)
	seen := map[string]bool{}
	for _, family := range families {
		values, ok := expected[family.GetName()]
		if !ok {
			continue
		}
		seen[family.GetName()] = true
		require.Equal(t, "GAUGE", family.GetType().String())
		for _, metric := range family.Metric {
			key := ""
			for _, label := range metric.Label {
				switch label.GetName() {
				case "status":
					key = label.GetValue()
				case "account":
					require.Equal(t, m.accountID, label.GetValue())
				default:
					t.Fatalf("неожиданный label %s", label.GetName())
				}
			}
			require.Equal(t, values[key], metric.GetGauge().GetValue(), "%s/%s", family.GetName(), key)
			delete(values, key)
		}
		require.Empty(t, values, "пропущена ненулевая серия %s", family.GetName())
	}
	for name, values := range expected {
		if !seen[name] {
			require.Empty(t, values, "нет family %s", name)
		}
	}
}
