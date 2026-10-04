// account_stream_metrics_test.go — метрики потока счёта (t-35, require 4, AC-HAPPY.8).
// Чистый юнит-тест: БД не нужна (реестр коллекторов потока счёта не зависит от store).
package monitoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestAccountStreamMetrics_EmitsLostReconnectedExhausted — после эмиссии потери/реконнекта/исчерпания
// для счёта счётчики попадают в /metrics с атрибуцией {account} (AC-HAPPY.8, конвенция trading_account_stream_*).
func TestAccountStreamMetrics_EmitsLostReconnectedExhausted(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	as := m.NewAccountStreamMetrics()

	as.StreamLost("acc-1")
	as.StreamReconnected("acc-1")
	as.StreamReconnectExhausted("acc-2")
	as.EventSaved("acc-1")
	as.EventSaved("acc-1")
	as.EventDeduped("acc-2")

	body := getBody(t, m.Handler())

	assert.Contains(t, body, `trading_account_stream_lost_total{account="acc-1"} 1`)
	assert.Contains(t, body, `trading_account_stream_reconnected_total{account="acc-1"} 1`)
	assert.Contains(t, body, `trading_account_stream_reconnect_exhausted_total{account="acc-2"} 1`)
	assert.NotContains(t, body, `trading_account_stream_lost_total{account="acc-2"} 1`)
	assert.Contains(t, body, `trading_account_events_saved_total{account="acc-1"} 2`)
	assert.NotContains(t, body, `trading_account_events_saved_total{account="acc-2"} 1`)
	assert.Contains(t, body, `trading_account_events_deduped_total{account="acc-2"} 1`)
	assert.NotContains(t, body, `trading_account_events_deduped_total{account="acc-1"} 1`)
}

// TestAccountStreamMetrics_ImplementsAccountContract — метрики структурно реализуют контракт
// account_stream.AccountStreamMetrics (StreamLost/StreamReconnected/StreamReconnectExhausted/EventSaved/EventDeduped).
func TestAccountStreamMetrics_ImplementsAccountContract(t *testing.T) {
	var _ interface {
		StreamLost(string)
		StreamReconnected(string)
		StreamReconnectExhausted(string)
		EventSaved(string)
		EventDeduped(string)
	} = (*AccountStreamMetrics)(nil)
}
