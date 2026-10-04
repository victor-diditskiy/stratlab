// order_stream_metrics_test.go — метрики стрима заявок счёта (t-32, треб. 30, AC-HAPPY-STREAM.9).
// Чистый юнит-тест: БД не нужна (реестр коллекторов стрима заявок не зависит от store).
package monitoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestOrderStreamMetrics_EmitsLostReconnectedExhausted — после эмиссии потери/реконнекта/исчерпания
// для счёта соответствующие счётчики попадают в /metrics с атрибуцией {account} (AC-HAPPY-STREAM.9:
// потребитель заявок — PositionBook, потеря потока account-wide, а не per-робот).
func TestOrderStreamMetrics_EmitsLostReconnectedExhausted(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	os := m.NewOrderStreamMetrics()

	os.StreamLost("acc-1")
	os.StreamLost("acc-2")
	os.StreamReconnected("acc-1")
	os.StreamReconnectExhausted("acc-2")

	body := getBody(t, m.Handler())

	assert.Contains(t, body,
		`trading_order_stream_lost_total{account="acc-1"} 1`)
	assert.Contains(t, body,
		`trading_order_stream_lost_total{account="acc-2"} 1`)
	assert.Contains(t, body,
		`trading_order_stream_reconnected_total{account="acc-1"} 1`)
	assert.Contains(t, body,
		`trading_order_stream_reconnect_exhausted_total{account="acc-2"} 1`)
}
