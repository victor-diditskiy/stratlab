package trading_robot

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/google/uuid"
	"net/url"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/testdb"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

// Каждый lifecycle case имеет отдельную БД: guarded delete не позволяет чистить
// робота с историей, поэтому игнорируемый DELETE больше не изолирует fixtures.
func setupLifecycleTestDB(t *testing.T) (*store.Store, *sql.DB) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	base, err := url.Parse(testdb.URL(t))
	require.NoError(t, err)
	adminURL := *base
	adminURL.Path = "/postgres"
	admin, err := sql.Open("postgres", adminURL.String())
	require.NoError(t, err)
	name := "t63_lifecycle_" + strings.ReplaceAll(uuid.NewString(), "-", "_") + "_test"
	_, err = admin.Exec(`CREATE DATABASE "` + name + `"`)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := admin.Exec(`DROP DATABASE "` + name + `" WITH (FORCE)`)
		require.NoError(t, err)
		require.NoError(t, admin.Close())
	})
	base.Path = "/" + name
	dsn := base.String()
	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	cmd := exec.Command("goose", "-dir", "../../migrations", "postgres", dsn, "up-to", "20261002000001")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", strings.ReplaceAll(string(output), dsn, "[test DSN]"))
	return store.NewStore(db), db
}

// testRunLeaseTTL — lease для интеграционных тестов run'ов (T-28).
const testRunLeaseTTL = 30 * time.Second

func robotCount(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM robots`).Scan(&n))
	return n
}

func validRobotConfig() *RobotConfig {
	return &RobotConfig{
		AccountID:    "account-1",
		Name:         "lifecycle-robot",
		StrategyType: "FuturesUniversalClassic",
		Symbol:       "CRU6@RTSX",
		Exchange:     "finam",
		Config:       &trading_system.FuturesUniversalClassicConfig{Version: "1", InstrumentType: "CNY", StartCapital: 100, LongThreshold: 0.5, ShortThreshold: -0.5},
	}
}

// TestRobotService_EnsureRunning_NoDuplicate проверяет саморегистрацию find-or-create (AC-HAPPY.1/2/3).
func TestRobotService_EnsureRunning_NoDuplicate(t *testing.T) {
	st, db := setupLifecycleTestDB(t)
	ctx := context.Background()
	svc := NewRobotService("account-1", st.Robots)

	rc := validRobotConfig()
	robot, err := svc.EnsureRunning(ctx, rc)
	require.NoError(t, err)
	assert.Equal(t, store.RobotStatusRunning, robot.Status)
	assert.Equal(t, "finam", robot.Exchange)
	require.NotEmpty(t, robot.Config, "стратегический конфиг маршалится в robots.config")

	// Повторная регистрация того же name не создаёт дубликат (AC-HAPPY.2).
	robot2, err := svc.EnsureRunning(ctx, rc)
	require.NoError(t, err)
	assert.Equal(t, robot.ID, robot2.ID, "тот же робот, без дубликата")
	assert.Equal(t, 1, robotCount(t, db))
}

// TestRobotService_EnsureRunning_ResurrectsTerminated — восстановление робота после ПРОЦЕССНОГО стопа:
// graceful по сигналу переводит робота в terminated, а перезапуск рантайма (seed → EnsureRunning)
// возвращает его в running через CreateOrGetByName. В отличие от stopped (ручной стоп, не воскрешается).
func TestRobotService_EnsureRunning_ResurrectsTerminated(t *testing.T) {
	st, _ := setupLifecycleTestDB(t)
	ctx := context.Background()
	svc := NewRobotService("account-1", st.Robots)

	rc := validRobotConfig()
	robot, err := svc.EnsureRunning(ctx, rc)
	require.NoError(t, err)
	assert.Equal(t, store.RobotStatusRunning, robot.Status)

	// graceful-завершение процесса → terminated.
	require.NoError(t, svc.MarkTerminated(ctx, robot.ID))
	got, err := st.Robots.GetByID(ctx, "account-1", robot.ID)
	require.NoError(t, err)
	assert.Equal(t, store.RobotStatusTerminated, got.Status)

	// Перезапуск рантайма: seed находит terminated-робота и возвращает его в running (тот же ID).
	restored, err := svc.EnsureRunning(ctx, rc)
	require.NoError(t, err)
	assert.Equal(t, robot.ID, restored.ID, "тот же робот, без дубликата")
	assert.Equal(t, store.RobotStatusRunning, restored.Status, "terminated должен восстановиться в running")
}

// TestRobotService_EnsureRunning_DoesNotResurrectStopped — ручной стоп не воскрешается: робот в stopped
// (из backoffice/БД) возвращается как есть, и желаемое состояние не перетирается в running.
func TestRobotService_EnsureRunning_DoesNotResurrectStopped(t *testing.T) {
	st, _ := setupLifecycleTestDB(t)
	ctx := context.Background()
	svc := NewRobotService("account-1", st.Robots)

	rc := validRobotConfig()
	robot, err := svc.EnsureRunning(ctx, rc)
	require.NoError(t, err)

	// Ручной стоп конкретного робота → stopped.
	require.NoError(t, svc.MarkStopped(ctx, robot.ID))

	// Повторный seed НЕ воскрешает: статус остаётся stopped (уважение ручного стопа, AC-HAPPY.17).
	again, err := svc.EnsureRunning(ctx, rc)
	require.NoError(t, err)
	assert.Equal(t, store.RobotStatusStopped, again.Status)
}

// TestRobotService_MarkError проверяет перевод робота в error с сообщением (AC-ERR.*).
func TestRobotService_MarkError(t *testing.T) {
	st, _ := setupLifecycleTestDB(t)
	ctx := context.Background()
	svc := NewRobotService("account-1", st.Robots)

	robot, err := svc.EnsureRunning(ctx, validRobotConfig())
	require.NoError(t, err)

	require.NoError(t, svc.MarkError(ctx, robot.ID, "boom"))
	got, err := st.Robots.GetByID(ctx, "account-1", robot.ID)
	require.NoError(t, err)
	assert.Equal(t, store.RobotStatusError, got.Status)
	require.NotNil(t, got.LastError)
	assert.Equal(t, "boom", *got.LastError)
}

// TestRunManager_StartRun_ClosesStuck проверяет take-over «зависшего» started-запуска с истёкшим
// lease и старт нового (AC-EDGE.4, AC-HAPPY.4, T-28 take-over).
func TestRunManager_StartRun_ClosesStuck(t *testing.T) {
	st, db := setupLifecycleTestDB(t)
	ctx := context.Background()
	robotService := NewRobotService("account-1", st.Robots)
	manager := NewRunManager("account-1", st.Runs)

	robot, err := robotService.EnsureRunning(ctx, validRobotConfig())
	require.NoError(t, err)

	// «Зависший» запуск с истёкшим lease (мусор мёртвого владельца).
	stuck, err := manager.StartRun(ctx, robot.ID, "inst-old", testRunLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	_, err = db.Exec(`UPDATE robot_runs SET lease_until = now() - interval '5 seconds' WHERE id = $1`, stuck.ID)
	require.NoError(t, err)

	// Новый владелец make-over'ит: зачищает истёкший и захватывает новый.
	run, err := manager.StartRun(ctx, robot.ID, "inst-new", testRunLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	require.NotEqual(t, stuck.ID, run.ID)

	stuckAfter, err := st.Runs.GetRunByID(ctx, "account-1", stuck.ID)
	require.NoError(t, err)
	require.NotNil(t, stuckAfter)
	assert.Equal(t, store.RobotRunCrashed, stuckAfter.Status, "«зависший» запуск переведён в crashed")

	// Новый запуск в статусе started, балансы NULL на реальном пути.
	require.Equal(t, store.RobotRunStarted, run.Status)
	assert.Nil(t, run.InitialBalance)
	assert.Nil(t, run.Pnl)
}

// TestRunManager_Finish проверяет завершение запуска по статусу/причине (AC-HAPPY.5/6).
func TestRunManager_Finish(t *testing.T) {
	st, _ := setupLifecycleTestDB(t)
	ctx := context.Background()
	robotService := NewRobotService("account-1", st.Robots)
	manager := NewRunManager("account-1", st.Runs)

	robot, err := robotService.EnsureRunning(ctx, validRobotConfig())
	require.NoError(t, err)
	run, err := manager.StartRun(ctx, robot.ID, "inst-test", testRunLeaseTTL, time.Now().UTC())
	require.NoError(t, err)

	reason := "completed"
	finished := time.Now().UTC()
	require.NoError(t, manager.Finish(ctx, run.ID, store.RobotRunCompleted, &reason, nil, finished))

	after, err := st.Runs.GetRunByID(ctx, "account-1", run.ID)
	require.NoError(t, err)
	assert.Equal(t, store.RobotRunCompleted, after.Status)
	require.NotNil(t, after.FinishedAt)
	require.NotNil(t, after.ExitReason)
	assert.Equal(t, "completed", *after.ExitReason)
}

// ——— t-26 (J.29, AC-HAPPY.14): учёт запусков RunManager'а ———

// spyRunsMetrics фиксирует эмиссии (trading_runs_active / trading_runs_finished_total) на спокойных.
type spyRunsMetrics struct {
	mu       sync.Mutex
	active   map[string]float64 // status → суммарная дельта
	finished []string           // "status/exit_reason"
}

func newSpyRunsMetrics() *spyRunsMetrics { return &spyRunsMetrics{active: map[string]float64{}} }
func (s *spyRunsMetrics) RunActive(status store.RobotRunStatus, delta float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active[string(status)] += delta
}
func (s *spyRunsMetrics) RunFinished(status store.RobotRunStatus, exitReason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.finished = append(s.finished, string(status)+"/"+exitReason)
}
func (s *spyRunsMetrics) activeOf(status store.RobotRunStatus) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active[string(status)]
}
func (s *spyRunsMetrics) finishedCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.finished)
}

// TestRunManager_RunsMetrics_Emitted — старт/переход в running/завершение эмиттят gauge trading_runs_active
// (баланс: started+1, started→running сдвиг, running−1) и counter trading_runs_finished_total (AC-HAPPY.14).
func TestRunManager_RunsMetrics_Emitted(t *testing.T) {
	st, _ := setupLifecycleTestDB(t)
	ctx := context.Background()
	robotService := NewRobotService("account-1", st.Robots)
	manager := NewRunManager("account-1", st.Runs)
	spy := newSpyRunsMetrics()
	manager.SetRunsMetrics(spy)

	robot, err := robotService.EnsureRunning(ctx, validRobotConfig())
	require.NoError(t, err)
	run, err := manager.StartRun(ctx, robot.ID, "inst-m", testRunLeaseTTL, time.Now().UTC())
	require.NoError(t, err)
	require.NoError(t, manager.MarkRunning(ctx, run.ID, "inst-m"))

	require.Equal(t, 1.0, spy.activeOf(store.RobotRunRunning), "после MarkRunning активен running")
	require.Equal(t, 0.0, spy.activeOf(store.RobotRunStarted), "started сдвинут в running")

	reason := "engine_panic"
	require.NoError(t, manager.Finish(ctx, run.ID, store.RobotRunCrashed, &reason, nil, time.Now().UTC()))

	require.Equal(t, 0.0, spy.activeOf(store.RobotRunRunning), "после Finish активных running нет")
	require.Equal(t, 1, spy.finishedCount())
}

func TestT63RunMetricsTerminalBalance(t *testing.T) {
	for _, running := range []bool{false, true} {
		t.Run(fmt.Sprint(running), func(t *testing.T) {
			st, _ := setupLifecycleTestDB(t)
			ctx := context.Background()
			robot, err := NewRobotService("account-1", st.Robots).EnsureRunning(ctx, validRobotConfig())
			require.NoError(t, err)
			manager := NewRunManager("account-1", st.Runs)
			spy := newSpyRunsMetrics()
			manager.SetRunsMetrics(spy)
			run, err := manager.StartRun(ctx, robot.ID, "owner", testRunLeaseTTL, time.Now().UTC())
			require.NoError(t, err)
			if running {
				require.NoError(t, manager.MarkRunning(ctx, run.ID, "owner"))
				require.ErrorIs(t, manager.MarkRunning(ctx, run.ID, "owner"), ErrLeaseLost)
				require.Equal(t, 1.0, spy.activeOf(store.RobotRunRunning))
			}
			require.NoError(t, manager.Finish(ctx, run.ID, store.RobotRunCompleted, nil, nil, time.Now().UTC()))
			require.NoError(t, manager.Finish(ctx, run.ID, store.RobotRunCompleted, nil, nil, time.Now().UTC()))
			require.Zero(t, spy.activeOf(store.RobotRunStarted))
			require.Zero(t, spy.activeOf(store.RobotRunRunning))
			require.Zero(t, spy.activeOf(store.RobotRunCompleted))
			require.Equal(t, 1, spy.finishedCount())
			other := NewRunManager("foreign", st.Runs)
			otherSpy := newSpyRunsMetrics()
			other.SetRunsMetrics(otherSpy)
			require.NoError(t, other.Finish(ctx, run.ID, store.RobotRunCrashed, nil, nil, time.Now().UTC()))
			require.Zero(t, otherSpy.finishedCount())
			require.Zero(t, otherSpy.activeOf(store.RobotRunCrashed))
		})
	}
}
