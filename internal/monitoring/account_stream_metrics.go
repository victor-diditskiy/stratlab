// account_stream_metrics.go — метрики потока счёта (t-35, require 4, AC-HAPPY.8). По образцу
// OrderStreamMetrics (t-32): потеря/реконнект/исчерпание потока счёта — событие СЧЁТА, лейбл {account}.
// Регистрируется один раз при старте в общий реестр /metrics (через Metrics.NewAccountStreamMetrics).
// Реализует контракт account_stream.AccountStreamMetrics (структурно: StreamLost/StreamReconnected/
// StreamReconnectExhausted) — пакет monitoring НЕ импортирует account_stream (избегаем цикла).
package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
)

// AccountStreamMetrics — метрики потока счёта (trading_account_stream_* / trading_account_events_*).
type AccountStreamMetrics struct {
	lost      *prometheus.CounterVec // trading_account_stream_lost_total{account}
	reconnect *prometheus.CounterVec // trading_account_stream_reconnected_total{account}
	exhausted *prometheus.CounterVec // trading_account_stream_reconnect_exhausted_total{account}
	saved     *prometheus.CounterVec // trading_account_events_saved_total{account}
	deduped   *prometheus.CounterVec // trading_account_events_deduped_total{account}
}

// NewAccountStreamMetrics создаёт коллекторы потока счёта в общий реестр /metrics.
func (m *Metrics) NewAccountStreamMetrics() *AccountStreamMetrics {
	as := &AccountStreamMetrics{
		lost: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_account_stream_lost_total",
			Help: "Number of account stream losses per account",
		}, []string{"account"}),
		reconnect: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_account_stream_reconnected_total",
			Help: "Number of successful account stream reconnects per account",
		}, []string{"account"}),
		exhausted: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_account_stream_reconnect_exhausted_total",
			Help: "Number of account stream reconnect exhaustions per account",
		}, []string{"account"}),
		saved: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_account_events_saved_total",
			Help: "Number of account_state frames persisted to account_events per account",
		}, []string{"account"}),
		deduped: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_account_events_deduped_total",
			Help: "Number of account_state frames dropped as identical (dedup) per account",
		}, []string{"account"}),
	}
	m.reg.MustRegister(as.lost, as.reconnect, as.exhausted, as.saved, as.deduped)
	return as
}

// StreamLost — потеря потока счёта accountID (AC-HAPPY.8, account-wide).
func (a *AccountStreamMetrics) StreamLost(accountID string) {
	a.lost.WithLabelValues(accountID).Inc()
}

// StreamReconnected — успешный реконнект потока счёта accountID.
func (a *AccountStreamMetrics) StreamReconnected(accountID string) {
	a.reconnect.WithLabelValues(accountID).Inc()
}

// StreamReconnectExhausted — исчерпание попыток реконнекта потока счёта accountID.
func (a *AccountStreamMetrics) StreamReconnectExhausted(accountID string) {
	a.exhausted.WithLabelValues(accountID).Inc()
}

// EventSaved — кадр счёта accountID записан в журнал account_events (редуктор).
func (a *AccountStreamMetrics) EventSaved(accountID string) {
	a.saved.WithLabelValues(accountID).Inc()
}

// EventDeduped — кадр счёта accountID отброшен как идентичный последнему сохранённому (дедуп редуктора).
func (a *AccountStreamMetrics) EventDeduped(accountID string) {
	a.deduped.WithLabelValues(accountID).Inc()
}
