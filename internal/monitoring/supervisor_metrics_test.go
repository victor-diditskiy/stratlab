package monitoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestSupervisorMetrics_Emits проверяет, что control-plane коллекторы супервизора (t-26, AC-HAPPY.3)
// экспонируются в /metrics, а ClearRobot убирает label-сет удалённого робота (AC-HAPPY.16, J.30).
func TestSupervisorMetrics_Emits(t *testing.T) {
	m := NewMetrics(nil)
	sm := m.NewSupervisorMetrics()

	sm.Reconcile("ok", 0.01)
	sm.ReconcileError()
	sm.SetActive("r1", 1)
	sm.SetDesiredRunning("r1", 1)
	sm.StartAttempt()
	sm.StartError("r1", "start_error")
	sm.Stop("r1", "stopped")
	sm.Crash("r1", "crash")
	sm.Restart()
	sm.SetRestartBackoff("r1", 2.5)

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_reconcile_runs_total{result="ok"} 1`)
	assert.Contains(t, body, `trading_reconcile_duration_seconds_count{result="ok"} 1`)
	assert.Contains(t, body, `trading_reconcile_errors_total 1`)
	assert.Contains(t, body, `trading_robot_active{robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_desired_running{robot="r1"} 1`)
	assert.Contains(t, body, "trading_robot_start_attempts_total 1")
	assert.Contains(t, body, `trading_robot_start_errors_total{reason="start_error",robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_stop_total{reason="stopped",robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_crash_total{reason="crash",robot="r1"} 1`)
	assert.Contains(t, body, "trading_robot_restart_total 1")
	assert.Contains(t, body, `trading_robot_restart_backoff_seconds{robot="r1"} 2.5`)
	// Счётчик C4 зарегистрирован и эмитится (B.8).
	sm.C4Rejected("r1", "SBER@MISX")
	assert.Contains(t, getBody(t, m.Handler()), `trading_robot_c4_rejected_total{robot="r1",symbol="SBER@MISX"} 1`)

	// AC-HAPPY.16/J.30: чистка label-сета удалённого робота из in-memory gauge'ов.
	sm.ClearRobot("r1")
	body2 := getBody(t, m.Handler())
	assertAbsentMetric(t, body2, "trading_robot_active")
	assertAbsentMetric(t, body2, "trading_robot_desired_running")
	assertAbsentMetric(t, body2, "trading_robot_restart_backoff_seconds")
}
