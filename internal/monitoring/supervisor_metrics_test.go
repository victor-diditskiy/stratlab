package monitoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestSupervisorMetrics_Emits проверяет, что control-plane коллекторы супервизора (t-26, AC-HAPPY.3)
// экспонируются в /metrics, а ClearRobot убирает label-сет удалённого робота (AC-HAPPY.16, J.30).
func TestSupervisorMetrics_Emits(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	sm := m.NewSupervisorMetrics("account-1")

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
	assert.Contains(t, body, `trading_reconcile_runs_total{account="account-1",result="ok"} 1`)
	assert.Contains(t, body, `trading_reconcile_duration_seconds_count{account="account-1",result="ok"} 1`)
	assert.Contains(t, body, `trading_reconcile_errors_total{account="account-1"} 1`)
	assert.Contains(t, body, `trading_robot_active{account="account-1",robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_desired_running{account="account-1",robot="r1"} 1`)
	assert.Contains(t, body, "trading_robot_start_attempts_total 1")
	assert.Contains(t, body, `trading_robot_start_errors_total{account="account-1",reason="start_error",robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_stop_total{account="account-1",reason="stopped",robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_crash_total{account="account-1",reason="crash",robot="r1"} 1`)
	assert.Contains(t, body, "trading_robot_restart_total 1")
	assert.Contains(t, body, `trading_robot_restart_backoff_seconds{account="account-1",robot="r1"} 2.5`)
	// Счётчик C4 зарегистрирован и эмитится (B.8).
	sm.C4Rejected("r1", "SBER@MISX")
	assert.Contains(t, getBody(t, m.Handler()), `trading_robot_c4_rejected_total{account="account-1",robot="r1",symbol="SBER@MISX"} 1`)

	// AC-HAPPY.16/J.30: чистка label-сета удалённого робота из in-memory gauge'ов.
	sm.ClearRobot("r1")
	body2 := getBody(t, m.Handler())
	assertAbsentMetric(t, body2, "trading_robot_active")
	assertAbsentMetric(t, body2, "trading_robot_desired_running")
	assertAbsentMetric(t, body2, "trading_robot_restart_backoff_seconds")
}

// TestSupervisorMetrics_RetryGauges (t-37 R7, AC-HAPPY.7/EDGE.7): флап при желаемом running виден per-робот
// gauge'ами in_retry/retry_budget_remaining; ClearRobot чистит их label-сеты (J.30), не вводя процессный
// флаг /readyz-гейт (R8).
func TestSupervisorMetrics_RetryGauges(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	sm := m.NewSupervisorMetrics("account-1")

	sm.SetInRetry("r1", 1)
	sm.SetRetryBudget("r1", 3)
	sm.SetInRetry("r2", 1)
	sm.SetRetryBudget("r2", 1)

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_robot_in_retry{account="account-1",robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_retry_budget_remaining{account="account-1",robot="r1"} 3`)
	assert.Contains(t, body, `trading_robot_in_retry{account="account-1",robot="r2"} 1`)
	assert.Contains(t, body, `trading_robot_retry_budget_remaining{account="account-1",robot="r2"} 1`)

	// AC-HAPPY.7: флап не гейтит /readyz и не вводит процессный gauge any_in_retry.
	assertAbsentMetric(t, body, "trading_robot_any_in_retry")

	// AC-EDGE.7/J.30: чистка label-сетов удалённого робота (очищаем обоих — после r1 остаётся r2).
	sm.ClearRobot("r1")
	sm.ClearRobot("r2")
	body2 := getBody(t, m.Handler())
	assertAbsentMetric(t, body2, "trading_robot_in_retry")
	assertAbsentMetric(t, body2, "trading_robot_retry_budget_remaining")
}
