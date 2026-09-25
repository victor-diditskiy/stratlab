// health_registry_test.go — общий HealthRegistry (t-26, E.14–E.17, AC-HAPPY.5/6). Чистые юниты.
package monitoring

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestHealthRegistry_UpReadyStalenessGauges — публикация сводки обновляет gauges up/ready/staleness
// и per-робот запись (E.15/16, F.21).
func TestHealthRegistry_UpReadyStalenessGauges(t *testing.T) {
	m := NewMetrics(nil)
	h := m.NewHealthRegistry()

	h.RegisterRobot("r1")
	h.UpdateRobot(HealthRecord{
		RobotID: "r1", Symbol: "CRU6@RTSX", Phase: "running",
		Up: true, Ready: true, StalenessSeconds: 12.5,
		LastProcessedAt: time.Unix(100, 0),
	})

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_robot_up{robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_ready{robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_price_staleness_seconds{robot="r1",symbol="CRU6@RTSX"} 12.5`)

	// Чистка label-сетов при удалении робота (J.30).
	h.ClearRobot("r1")
	body = getBody(t, m.Handler())
	for _, line := range []string{
		`trading_robot_up{robot="r1"}`,
		`trading_robot_ready{robot="r1"}`,
		`trading_robot_price_staleness_seconds{robot="r1"`,
	} {
		if containsLineStarting(body, line) {
			t.Fatalf("лейбл робота r1 не очищен: встречается %q", line)
		}
	}
}

// containsLineStarting — есть ли ряд, начинающийся с prefix (для отсутствия пустых/устаревших рядов).
func containsLineStarting(body, prefix string) bool {
	for i := 0; i+len(prefix) <= len(body); i++ {
		if body[i:i+len(prefix)] == prefix && (i == 0 || body[i-1] == '\n') {
			return true
		}
	}
	return false
}

// TestHealthRegistry_ProcessReady — агрегат готовности процесса (E.17): все singleton'ы в норме → ready,
// любой критичный сбой → not ready.
func TestHealthRegistry_ProcessReady(t *testing.T) {
	m := NewMetrics(nil)
	h := m.NewHealthRegistry()

	h.SetProcess(ProcessHealth{DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true, SupervisorAlive: true, TradeStreamOK: true, TradeLensOK: true})
	require.True(t, h.ProcessReady())

	h.SetProcess(ProcessHealth{DBUp: true, BrokerOK: true, AsyncAlive: false, BookOK: true, ProviderOK: true, SupervisorAlive: true, TradeStreamOK: true, TradeLensOK: true})
	require.False(t, h.ProcessReady(), "падение async-bus → процесс не готов")

	// t-34, task-6.4: деградация трейд-ленты → /readyz KO (треб. 21 / Доработка 4).
	healthy := ProcessHealth{DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true, SupervisorAlive: true, TradeStreamOK: true, TradeLensOK: true}
	h.SetProcess(healthy)
	require.True(t, h.ProcessReady())
	h.SetTradeStreamOK(false) // исчерпание реконнектов потока сделок
	require.False(t, h.ProcessReady(), "trade_stream_exhausted → процесс не готов")
	h.SetTradeStreamOK(true)
	require.True(t, h.ProcessReady())
	h.SetTradeLensOK(false) // закрытые позиции не сведены дольше grace
	require.False(t, h.ProcessReady(), "unconverged>grace → процесс не готов")
}

// TestHealthRegistry_Snapshot — Snapshot возвращает копию per-робот сводок без обновления оригиналов.
func TestHealthRegistry_Snapshot(t *testing.T) {
	m := NewMetrics(nil)
	h := m.NewHealthRegistry()
	h.UpdateRobot(HealthRecord{RobotID: "r1", Up: true, Ready: true})

	snap := h.Snapshot()
	require.Len(t, snap, 1)
	snap[0].Ready = false // мутация копии не влияет на реестр
	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_robot_ready{robot="r1"} 1`)
}
