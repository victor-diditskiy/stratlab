// price_stream_metrics.go — атрибутированные по роботу метрики ценового слоя (t-26, треб. C.9, AC-HAPPY.4).
//
// Реализует provider.PriceStreamMetrics (структурно, без импорта provider): провайдер эмиттит события
// потери/реконнекта/исчерпания на всех владельцев символа (robot, symbol). Регистрируется один раз
// при старте в общий реестр /metrics (через Metrics.NewPriceStreamMetrics).
package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
)

// PriceStreamMetrics — ценовые метрики провайдера (trading_price_stream_*).
type PriceStreamMetrics struct {
	accountID string
	lost      *prometheus.CounterVec // trading_price_stream_lost_total{robot,symbol}
	reconnect *prometheus.CounterVec // trading_price_stream_reconnected_total{robot,symbol}
	exhausted *prometheus.CounterVec // trading_price_stream_reconnect_exhausted_total{robot,symbol}
}

// NewPriceStreamMetrics создаёт ценовые коллекторы в общий реестр /metrics.
func (m *Metrics) NewPriceStreamMetrics(accountID string) *PriceStreamMetrics {
	ps := &PriceStreamMetrics{
		accountID: accountID,
		lost: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_price_stream_lost_total",
			Help: "Number of price stream losses per robot and symbol",
		}, []string{"account", "robot", "symbol"}),
		reconnect: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_price_stream_reconnected_total",
			Help: "Number of successful price stream reconnects per robot and symbol",
		}, []string{"account", "robot", "symbol"}),
		exhausted: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_price_stream_reconnect_exhausted_total",
			Help: "Number of price stream reconnect exhaustions per robot and symbol",
		}, []string{"account", "robot", "symbol"}),
	}
	m.reg.MustRegister(ps.lost, ps.reconnect, ps.exhausted)
	return ps
}

// StreamLost — потеря ценового потока символа (AC-HAPPY.4).
func (p *PriceStreamMetrics) StreamLost(robotID, symbol string) {
	p.lost.WithLabelValues(p.accountID, robotID, symbol).Inc()
}

// StreamReconnected — успешный реконнект ценового потока символа.
func (p *PriceStreamMetrics) StreamReconnected(robotID, symbol string) {
	p.reconnect.WithLabelValues(p.accountID, robotID, symbol).Inc()
}

// StreamReconnectExhausted — исчерпание попыток реконнекта ценового потока символа.
func (p *PriceStreamMetrics) StreamReconnectExhausted(robotID, symbol string) {
	p.exhausted.WithLabelValues(p.accountID, robotID, symbol).Inc()
}
