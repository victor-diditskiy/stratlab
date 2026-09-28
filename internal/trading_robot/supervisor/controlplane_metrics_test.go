package supervisor

import (
	"sync"
	"testing"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
)

// spyMetrics — наблюдатель control-plane метрик (t-26, AC-HAPPY.3): запоминает вызовы для ассертов.
// Все вызовы идут синхронно в горутине супервизора (reconcile/onTerm вызываются прямо из теста).
type spyMetrics struct {
	mu               sync.Mutex
	reconcileResults []string
	reconcileErrors  int
	active           map[string]int
	desired          map[string]int
	startAttempts    int
	restarts         int
	startErrors      []string
	stops            []string
	crashes          []string
	backoff          map[string]float64
	inRetry          map[string]int // t-37 R7 (AC-HAPPY.7): robotID → SetInRetry(v)
	retryBudget      map[string]int // t-37 R7 (AC-HAPPY.7): robotID → SetRetryBudget(v)
	cleared          []string
}

func newSpyMetrics() *spyMetrics {
	return &spyMetrics{active: map[string]int{}, desired: map[string]int{}, backoff: map[string]float64{}, inRetry: map[string]int{}, retryBudget: map[string]int{}}
}

func (s *spyMetrics) Reconcile(result string, _ float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reconcileResults = append(s.reconcileResults, result)
}
func (s *spyMetrics) ReconcileError() { s.mu.Lock(); defer s.mu.Unlock(); s.reconcileErrors++ }
func (s *spyMetrics) ResetActiveDesired() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active = map[string]int{}
	s.desired = map[string]int{}
}
func (s *spyMetrics) ResetRetryGauges() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inRetry = map[string]int{}
	s.retryBudget = map[string]int{}
}
func (s *spyMetrics) SetActive(id string, v int) { s.mu.Lock(); defer s.mu.Unlock(); s.active[id] = v }
func (s *spyMetrics) SetDesiredRunning(id string, v int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.desired[id] = v
}
func (s *spyMetrics) StartAttempt() { s.mu.Lock(); defer s.mu.Unlock(); s.startAttempts++ }
func (s *spyMetrics) StartError(id, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.startErrors = append(s.startErrors, id+":"+reason)
}
func (s *spyMetrics) Stop(id, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stops = append(s.stops, id+":"+reason)
}
func (s *spyMetrics) Crash(id, reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.crashes = append(s.crashes, id+":"+reason)
}
func (s *spyMetrics) Restart() { s.mu.Lock(); defer s.mu.Unlock(); s.restarts++ }
func (s *spyMetrics) SetRestartBackoff(id string, seconds float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.backoff[id] = seconds
}
func (s *spyMetrics) SetInRetry(id string, v int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inRetry[id] = v
}
func (s *spyMetrics) SetRetryBudget(id string, v int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retryBudget[id] = v
}
func (s *spyMetrics) ClearRobot(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleared = append(s.cleared, id)
}

func spyContains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

// TestSupervisorCP_ReconcileOk_EmitsActiveDesired (AC-HAPPY.3/B.5-B.6): успешный тик реконсиляции
// запускает робота, эмитит reconcile_ok, active/desired и попытку старта.
func TestSupervisorCP_ReconcileOk_EmitsActiveDesired(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	spy := newSpyMetrics()
	e.s.metrics = spy

	e.s.reconcile(e.ctx)

	spy.mu.Lock()
	defer spy.mu.Unlock()
	require.True(t, spyContains(spy.reconcileResults, "ok"))
	require.Equal(t, 1, spy.startAttempts)
	require.Equal(t, 1, spy.desired["r1"])
	require.Equal(t, 1, spy.active["r1"])
	require.Equal(t, 0, spy.reconcileErrors)
}

// TestSupervisorCP_ReconcileError_EmitsError (AC-ERR.2): сбой ListRunning прерывает тик,
// растёт reconcile_errors_total и результат = error; стартов НЕТ.
func TestSupervisorCP_ReconcileError_EmitsError(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	spy := newSpyMetrics()
	e.s.metrics = spy
	e.state.readErr = errors.New("db down")

	e.s.reconcile(e.ctx)

	spy.mu.Lock()
	defer spy.mu.Unlock()
	require.Equal(t, 1, spy.reconcileErrors)
	require.True(t, spyContains(spy.reconcileResults, "error"))
	require.Equal(t, 0, spy.startAttempts)
}

// TestSupervisorCP_EmptySet_NoStartNoPanic (AC-EDGE.4): пустое желаемое состояние → ok-тик без паники,
// без попыток старта.
func TestSupervisorCP_EmptySet_NoStartNoPanic(t *testing.T) {
	e := newEnv(t)
	spy := newSpyMetrics()
	e.s.metrics = spy

	require.NotPanics(t, func() { e.s.reconcile(e.ctx) })

	spy.mu.Lock()
	defer spy.mu.Unlock()
	require.True(t, spyContains(spy.reconcileResults, "ok"))
	require.Equal(t, 0, spy.startAttempts)
	require.Equal(t, 0, spy.reconcileErrors)
}

// TestSupervisorCP_OnTermCrash_CrashBackoffCleanup (AC-HAPPY.3, AC-HAPPY.16, B.7): краш робота эмитит
// crash_count, планирует backoff и чистит label-сет робота.
func TestSupervisorCP_OnTermCrash_CrashBackoffCleanup(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	spy := newSpyMetrics()
	e.s.metrics = spy

	e.s.reconcile(e.ctx) // r1 активен, сброс active/desired
	spy.mu.Lock()
	spy.active = map[string]int{"r1": 1} // эмулируем состояние после старта
	spy.mu.Unlock()

	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", RunID: "run-1", Symbol: "SBER@MISX", Reason: ReasonCrash, Err: errors.New("boom")})

	spy.mu.Lock()
	defer spy.mu.Unlock()
	require.True(t, spyContains(spy.crashes, "r1:crash"))
	require.True(t, spyContains(spy.cleared, "r1"))
	require.Greater(t, spy.backoff["r1"], 0.0, "после краша должна быть запланирована backoff-задержка")
}

// TestSupervisorCP_OnTermStopped_StopAndCleanup (B.7, AC-HAPPY.16): штатный стоп эмитит stop_count и
// чистит label-сет; краш-метрика НЕ растёт.
func TestSupervisorCP_OnTermStopped_StopAndCleanup(t *testing.T) {
	e := newEnv(t, runningRobot("r1", "SBER@MISX"))
	spy := newSpyMetrics()
	e.s.metrics = spy

	e.s.reconcile(e.ctx) // r1 в active

	e.s.onTerm(e.ctx, RobotTermination{RobotID: "r1", RunID: "run-1", Symbol: "SBER@MISX", Reason: ReasonStopped})

	spy.mu.Lock()
	defer spy.mu.Unlock()
	require.True(t, spyContains(spy.stops, "r1:stopped"))
	require.True(t, spyContains(spy.cleared, "r1"))
	require.False(t, spyContains(spy.crashes, "r1:crash"))
}
