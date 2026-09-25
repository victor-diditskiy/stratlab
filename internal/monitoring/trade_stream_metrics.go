// trade_stream_metrics.go — атрибутированные по счёту метрики потока сделок (t-34, задача 2.2, AC-HAPPY.9;
// проводка в фазе 6). Потребитель трейд-ленты — PositionBook (process-wide), поэтому потеря/реконнект/
// исчерпание потока сделок — событие СЧЁТА, а не отдельного робота: лейбл {account}. По образцу
// OrderStreamMetrics. Реализует order_stream.TradeStreamMetrics. Регистрируется один раз при старте
// в общий реестр /metrics (через Metrics.NewTradeStreamMetrics).
package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
)

// TradeStreamMetrics — метрики потока сделок счёта (trading_trade_stream_*).
type TradeStreamMetrics struct {
	lost      *prometheus.CounterVec // trading_trade_stream_lost_total{account}
	reconnect *prometheus.CounterVec // trading_trade_stream_reconnected_total{account}
	exhausted *prometheus.CounterVec // trading_trade_stream_reconnect_exhausted_total{account}
}

// NewTradeStreamMetrics создаёт коллекторы потока сделок в общий реестр /metrics.
func (m *Metrics) NewTradeStreamMetrics() *TradeStreamMetrics {
	t := &TradeStreamMetrics{
		lost: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_trade_stream_lost_total",
			Help: "Number of account trade stream losses per account",
		}, []string{"account"}),
		reconnect: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_trade_stream_reconnected_total",
			Help: "Number of successful account trade stream reconnects per account",
		}, []string{"account"}),
		exhausted: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_trade_stream_reconnect_exhausted_total",
			Help: "Number of account trade stream reconnect exhaustions per account",
		}, []string{"account"}),
	}
	m.reg.MustRegister(t.lost, t.reconnect, t.exhausted)
	return t
}

// StreamLost — потеря потока сделок счёта accountID (AC-HAPPY.9, account-wide).
func (t *TradeStreamMetrics) StreamLost(accountID string) {
	t.lost.WithLabelValues(accountID).Inc()
}

// StreamReconnected — успешный реконнект потока сделок счёта accountID.
func (t *TradeStreamMetrics) StreamReconnected(accountID string) {
	t.reconnect.WithLabelValues(accountID).Inc()
}

// StreamReconnectExhausted — исчерпание попыток реконнекта потока сделок счёта accountID.
func (t *TradeStreamMetrics) StreamReconnectExhausted(accountID string) {
	t.exhausted.WithLabelValues(accountID).Inc()
}
