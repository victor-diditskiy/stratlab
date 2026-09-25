// run_metrics.go — учёт запусков робота (t-26, J.29, AC-HAPPY.14; M.34).
//
// trading_runs_active{status} — gauge числа ТЕКУЩИХ (активных) запусков по статусу; ведётся
// RunManager'ом: +1 при старте (StartRun), сдвиг started→running (MarkRunning), −1 при завершении.
// trading_runs_finished_total{status,exit_reason} — counter завершённых запусков (любой статус/причина).
//
// Это дополняет БД-gauge`ы trading_runs_status/trading_runs_errored (H.25): активные/завершённые —
// in-memory событийные счётчики RunManager'а, а не срез из БД.
package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// RunMetrics — метрики запусков RunManager'а (trading_runs_active / trading_runs_finished_total).
type RunMetrics struct {
	active   *prometheus.GaugeVec   // trading_runs_active{status}
	finished *prometheus.CounterVec // trading_runs_finished_total{status,exit_reason}
}

// NewRunMetrics создаёт коллекторы запусков в общий реестр /metrics (один раз при старте).
func (m *Metrics) NewRunMetrics() *RunMetrics {
	rm := &RunMetrics{
		active: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_runs_active",
			Help: "Number of currently active robot runs by status",
		}, []string{"status"}),
		finished: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_runs_finished_total",
			Help: "Total number of finished robot runs by status and exit reason",
		}, []string{"status", "exit_reason"}),
	}
	m.reg.MustRegister(rm.active, rm.finished)
	return rm
}

// RunActive корректирует gauge активных запусков по статусу (J.29; +1 start, −1 finish).
func (r *RunMetrics) RunActive(status store.RobotRunStatus, delta float64) {
	if r == nil || status == "" {
		return
	}
	r.active.WithLabelValues(string(status)).Add(delta)
}

// RunFinished инкрементирует счётчик завершённых запусков (J.29, AC-HAPPY.14; любой статус и причина).
// Пустая/отсутствующая причина нормализуется к "unknown" (кардинальность ограничена набором причин кода).
func (r *RunMetrics) RunFinished(status store.RobotRunStatus, exitReason string) {
	if r == nil || status == "" {
		return
	}
	if exitReason == "" {
		exitReason = "unknown"
	}
	r.finished.WithLabelValues(string(status), exitReason).Inc()
}
