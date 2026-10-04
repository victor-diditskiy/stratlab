// panic_metrics_test.go — счётчики паник/recovery (t-26, D.11/D.12/D.13, AC-HAPPY.7, AC-ERR.4).
// Чистый юнит-тест: реестр паник-счётчиков не зависит от store.
package monitoring

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPanicMetrics_EmitsRobotShared — после инкрементов per-робот и shared-паник соответствующие
// счётчики попадают в /metrics с атрибуцией {robot}/{component} (D.11/D.12).
func TestPanicMetrics_EmitsRobotShared(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	pm := m.NewPanicMetrics("account-1")

	pm.IncRobot("robot-A")
	pm.IncRobot("robot-A")
	pm.IncRobot("robot-B")
	pm.IncShared("supervisor.reconcile")
	pm.IncShared("main")

	body := getBody(t, m.Handler())

	assert.Contains(t, body, `trading_robot_panic_total{account="account-1",robot="robot-A"} 2`)
	assert.Contains(t, body, `trading_robot_panic_total{account="account-1",robot="robot-B"} 1`)
	assert.Contains(t, body, `trading_shared_panic_total{component="supervisor.reconcile"} 1`)
	assert.Contains(t, body, `trading_shared_panic_total{component="main"} 1`)
}

// TestPanicMetrics_NilSafe — на nil-получателе инкременты безопасны (no-op), без паники (AC-EDGE.7).
func TestPanicMetrics_NilSafe(t *testing.T) {
	var pm *PanicMetrics
	require.NotPanics(t, func() {
		pm.IncRobot("robot-A")
		pm.IncShared("main")
	})
	// Пустой robotID/component не должны создавать ряд.
	m := NewMetrics(nil, nil, "account-1")
	p := m.NewPanicMetrics("account-1")
	p.IncRobot("")
	p.IncShared("")
	body := getBody(t, m.Handler())
	// Никакого ряда {account="account-1",robot=""} быть не должно (пустые лейблы отброшены).
	for _, line := range strings.Split(body, "\n") {
		if line == `trading_robot_panic_total{account="account-1",robot=""}` ||
			line == `trading_shared_panic_total{component=""}` {
			t.Fatalf("нежелательный пустой ряд: %q", line)
		}
	}
}
