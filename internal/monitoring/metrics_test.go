package monitoring

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
	require.NoError(t, positions.CreatePosition(ctx, pos))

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
