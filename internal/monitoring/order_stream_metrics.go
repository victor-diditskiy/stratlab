// order_stream_metrics.go — атрибутированные по счёту метрики стрима заявок (t-32, разд. 4, треб. 30,
// AC-HAPPY-STREAM.9). Потребитель заявок — PositionBook (process-wide), поэтому потеря/реконнект/исчерпание
// потока — событие СЧЁТА, а не отдельного робота: лейбл {account}. По образцу PriceStreamMetrics.
// Регистрируется один раз при старте в общий реестр /metrics (через Metrics.NewOrderStreamMetrics).
package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
)

// OrderStreamMetrics — метрики стрима заявок счёта (trading_order_stream_*).
type OrderStreamMetrics struct {
	lost      *prometheus.CounterVec // trading_order_stream_lost_total{account}
	reconnect *prometheus.CounterVec // trading_order_stream_reconnected_total{account}
	exhausted *prometheus.CounterVec // trading_order_stream_reconnect_exhausted_total{account}
}

// NewOrderStreamMetrics создаёт коллекторы стрима заявок в общий реестр /metrics.
func (m *Metrics) NewOrderStreamMetrics() *OrderStreamMetrics {
	os := &OrderStreamMetrics{
		lost: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_order_stream_lost_total",
			Help: "Number of account order stream losses per account",
		}, []string{"account"}),
		reconnect: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_order_stream_reconnected_total",
			Help: "Number of successful account order stream reconnects per account",
		}, []string{"account"}),
		exhausted: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_order_stream_reconnect_exhausted_total",
			Help: "Number of account order stream reconnect exhaustions per account",
		}, []string{"account"}),
	}
	m.reg.MustRegister(os.lost, os.reconnect, os.exhausted)
	return os
}

// StreamLost — потеря потока заявок счёта accountID (AC-HAPPY-STREAM.9, account-wide).
func (o *OrderStreamMetrics) StreamLost(accountID string) {
	o.lost.WithLabelValues(accountID).Inc()
}

// StreamReconnected — успешный реконнект потока заявок счёта accountID.
func (o *OrderStreamMetrics) StreamReconnected(accountID string) {
	o.reconnect.WithLabelValues(accountID).Inc()
}

// StreamReconnectExhausted — исчерпание попыток реконнекта потока заявок счёта accountID.
func (o *OrderStreamMetrics) StreamReconnectExhausted(accountID string) {
	o.exhausted.WithLabelValues(accountID).Inc()
}
