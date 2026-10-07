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
	m := NewMetrics(nil, nil, "account-1")
	h := m.NewHealthRegistry("account-1")

	h.RegisterRobot("r1")
	h.UpdateRobot(HealthRecord{
		RobotID: "r1", Symbol: "CRU6@RTSX", Phase: "running",
		Up: true, Ready: true, StalenessSeconds: 12.5,
		LastProcessedAt: time.Unix(100, 0),
	})

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_robot_up{account="account-1",robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_ready{account="account-1",robot="r1"} 1`)
	assert.Contains(t, body, `trading_robot_price_staleness_seconds{account="account-1",robot="r1",symbol="CRU6@RTSX"} 12.5`)

	// Чистка label-сетов при удалении робота (J.30).
	h.ClearRobot("r1")
	body = getBody(t, m.Handler())
	for _, line := range []string{
		`trading_robot_up{account="account-1",robot="r1"}`,
		`trading_robot_ready{account="account-1",robot="r1"}`,
		`trading_robot_price_staleness_seconds{account="account-1",robot="r1"`,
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
	m := NewMetrics(nil, nil, "account-1")
	h := m.NewHealthRegistry("account-1")

	h.SetProcess(ProcessHealth{DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true, SupervisorAlive: true, TradeStreamOK: true, TradeLensOK: true, AccountStreamOK: true})
	require.True(t, h.ProcessReady())

	h.SetProcess(ProcessHealth{DBUp: true, BrokerOK: true, AsyncAlive: false, BookOK: true, ProviderOK: true, SupervisorAlive: true, TradeStreamOK: true, TradeLensOK: true, AccountStreamOK: true})
	require.False(t, h.ProcessReady(), "падение async-bus → процесс не готов")

	// t-34, task-6.4: деградация трейд-ленты → /readyz KO (треб. 21 / Доработка 4).
	healthy := ProcessHealth{DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true, SupervisorAlive: true, TradeStreamOK: true, TradeLensOK: true, AccountStreamOK: true}
	h.SetProcess(healthy)
	require.True(t, h.ProcessReady())
	h.SetTradeStreamOK(false) // исчерпание реконнектов потока сделок
	require.False(t, h.ProcessReady(), "trade_stream_exhausted → процесс не готов")
	h.SetTradeStreamOK(true)
	require.True(t, h.ProcessReady())
	h.SetTradeLensOK(false) // закрытые позиции не сведены дольше grace
	require.False(t, h.ProcessReady(), "unconverged>grace → процесс не готов")

	// t-35, require 16/AC-HAPPY.9: деградация потока счёта → /readyz KO; liveness зелёный.
	h.SetTradeLensOK(true) // восстановить после проверки unconverged (line 75) — иначе Ready=false и по трейд-ленте
	h.SetAccountStreamOK(false)
	require.False(t, h.ProcessReady(), "account_stream_exhausted → процесс не готов")
	h.SetAccountStreamOK(true)
	require.True(t, h.ProcessReady())
}

func TestHealthRegistry_SetSupervisorAlivePreservesOtherFlags(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	h := m.NewHealthRegistry("account-1")
	h.SetProcess(ProcessHealth{
		DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true,
		SupervisorAlive: true, TradeStreamOK: true, TradeLensOK: true, AccountStreamOK: true,
	})
	h.SetAccountStreamOK(false)

	h.SetSupervisorAlive(false)

	snapshot := h.ProcessSnapshot()
	require.False(t, snapshot.SupervisorAlive)
	require.True(t, snapshot.DBUp)
	require.True(t, snapshot.BrokerOK)
	require.True(t, snapshot.AsyncAlive)
	require.True(t, snapshot.BookOK)
	require.True(t, snapshot.ProviderOK)
	require.True(t, snapshot.TradeStreamOK)
	require.True(t, snapshot.TradeLensOK)
	require.False(t, snapshot.AccountStreamOK, "частичное обновление не затирает деградацию account stream")

	var nilRegistry *HealthRegistry
	nilRegistry.SetSupervisorAlive(true)
}

// TestHealthRegistry_RobotsDoNotGateReady (t-37 R8, AC-HAPPY.8): /readyz НЕ гейтится роботами.
// Флапающий робот (окно ретраев) или припаркованный в error не ухудшает ProcessReady() — в отличие от
// процессных потоков (TradeStream/AccountStream). Это регрессия отсутствия SetRobotsStableOK (constraints).
func TestHealthRegistry_RobotsDoNotGateReady(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	h := m.NewHealthRegistry("account-1")

	h.SetProcess(ProcessHealth{DBUp: true, BrokerOK: true, AsyncAlive: true, BookOK: true, ProviderOK: true, SupervisorAlive: true, TradeStreamOK: true, TradeLensOK: true, AccountStreamOK: true})
	require.True(t, h.ProcessReady())

	// Робот флапает / припаркован в error — per-робот готовность падает, процессный /readyz НЕ меняется.
	h.RegisterRobot("r-flappy")
	h.UpdateRobot(HealthRecord{RobotID: "r-flappy", Up: true, Ready: false}) // в окне ретрая
	require.True(t, h.ProcessReady(), "флапающий робот не должен ронять /readyz процесса")

	h.UpdateRobot(HealthRecord{RobotID: "r-flappy", Up: false, Ready: false}) // припаркован в error
	require.True(t, h.ProcessReady(), "робот в error не должен ронять /readyz процесса")
}

// TestHealthRegistry_Snapshot — Snapshot возвращает копию per-робот сводок без обновления оригиналов.
func TestHealthRegistry_Snapshot(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	h := m.NewHealthRegistry("account-1")
	h.UpdateRobot(HealthRecord{RobotID: "r1", Up: true, Ready: true})

	snap := h.Snapshot()
	require.Len(t, snap, 1)
	snap[0].Ready = false // мутация копии не влияет на реестр
	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_robot_ready{account="account-1",robot="r1"} 1`)
}
