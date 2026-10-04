// price_stream_metrics_test.go — ценовые метрики провайдера (t-26, C.9/C.10, AC-HAPPY.4).
// Чистый юнит-тест: БД не нужна (реестр ценовых коллекторов не зависит от store).
package monitoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPriceStreamMetrics_EmitsLostReconnectedExhausted — после эмиссии потери/реконнекта/исчерпания
// для робота+символа соответствующие счётчики попадают в /metrics с атрибуцией {robot,symbol}
// (C.9/C.10, AC-HAPPY.4; shared-stream: метрика атрибутируется по владельцу, а не по стриму).
func TestPriceStreamMetrics_EmitsLostReconnectedExhausted(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	ps := m.NewPriceStreamMetrics("account-1")

	ps.StreamLost("robot-A", "CRU6@RTSX")
	ps.StreamLost("robot-B", "CRU6@RTSX")
	ps.StreamReconnected("robot-A", "CRU6@RTSX")
	ps.StreamReconnectExhausted("robot-B", "CRU6@RTSX")

	body := getBody(t, m.Handler())

	assert.Contains(t, body,
		`trading_price_stream_lost_total{account="account-1",robot="robot-A",symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body,
		`trading_price_stream_lost_total{account="account-1",robot="robot-B",symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body,
		`trading_price_stream_reconnected_total{account="account-1",robot="robot-A",symbol="CRU6@RTSX"} 1`)
	assert.Contains(t, body,
		`trading_price_stream_reconnect_exhausted_total{account="account-1",robot="robot-B",symbol="CRU6@RTSX"} 1`)
}

// TestPriceStreamMetrics_RegistryAlive — реестр ценовых коллекторов работает с пустым/нулевым состоянием
// без паники и без обращения к store (AC-EDGE.7); после эмиссии колбэк-ряд обогащает /metrics.
func TestPriceStreamMetrics_RegistryAlive(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	ps := m.NewPriceStreamMetrics("account-1")

	// До эмиссии рядов нет (Prometheus не экспонирует нулевые серии), но handler работает штатно.
	before := getBody(t, m.Handler())
	require.NotEmpty(t, before)

	ps.StreamLost("robot-A", "SBER@MISX")
	after := getBody(t, m.Handler())
	assert.Contains(t, after,
		`trading_price_stream_lost_total{account="account-1",robot="robot-A",symbol="SBER@MISX"} 1`)
}
