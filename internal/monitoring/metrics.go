// Package monitoring предоставляет Prometheus-метрики состояния торговых роботов (R6, AC-HAPPY.13).
package monitoring

import (
	"context"
	"net/http"

	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Metrics собирает и экспонирует метрики роботов из БД (R6.3).
type Metrics struct {
	store *store.Store

	reg *prometheus.Registry

	robotsStatus  *prometheus.GaugeVec // число роботов по статусу
	robotsTotal   prometheus.Gauge
	runsStatus    *prometheus.GaugeVec // число запусков по статусу
	runsTotal     prometheus.Gauge
	errorsTotal   prometheus.Gauge // число запусков с ошибкой (crashed)
	openPositions prometheus.Gauge
	closedPosit   prometheus.Gauge
}

// NewMetrics создаёт Metrics с зарегистрированными коллекторами.
func NewMetrics(st *store.Store) *Metrics {
	reg := prometheus.NewRegistry()

	m := &Metrics{
		store: st,
		reg:   reg,
		robotsStatus: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robots_status",
			Help: "Number of robots by status",
		}, []string{"status"}),
		robotsTotal: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "trading_robots_total",
			Help: "Total number of registered robots",
		}),
		runsStatus: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robot_runs_status",
			Help: "Number of robot runs by status",
		}, []string{"status"}),
		runsTotal: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "trading_robot_runs_total",
			Help: "Total number of robot runs",
		}),
		errorsTotal: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "trading_robot_errors_total",
			Help: "Number of crashed/error robot runs",
		}),
		openPositions: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "trading_robots_open_positions",
			Help: "Number of currently open positions",
		}),
		closedPosit: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "trading_robots_closed_positions",
			Help: "Number of closed positions",
		}),
	}

	reg.MustRegister(
		m.robotsStatus, m.robotsTotal,
		m.runsStatus, m.runsTotal, m.errorsTotal,
		m.openPositions, m.closedPosit,
	)
	return m
}

// Collect опрашивает БД и наполняет метрики текущим состоянием роботов (R6.3).
// Ошибки чтения логируются в программный счётчик, но не роняют /metrics.
func (m *Metrics) Collect(ctx context.Context) error {
	robots, err := m.store.Robots.List(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to list robots for metrics")
	}

	// Сбрасываем гейджи статусов, чтобы не оставалось устаревших значений
	m.robotsStatus.Reset()
	byStatus := map[string]int{}
	for _, r := range robots {
		byStatus[string(r.Status)]++
	}
	for status, n := range byStatus {
		m.robotsStatus.WithLabelValues(status).Set(float64(n))
	}
	m.robotsTotal.Set(float64(len(robots)))

	// Запуски по статусам + ошибки
	m.runsStatus.Reset()
	runsTotal := 0.0
	errorsTotal := 0.0
	for _, s := range []struct {
		status store.RobotRunStatus
		isErr  bool
	}{
		{store.RobotRunStarted, false},
		{store.RobotRunRunning, false},
		{store.RobotRunStopped, false},
		{store.RobotRunCompleted, false},
		{store.RobotRunCrashed, true},
	} {
		n, err := m.store.Runs.CountByStatus(ctx, "", s.status)
		if err != nil {
			return errors.Wrapf(err, "failed to count runs by status %s", s.status)
		}
		m.runsStatus.WithLabelValues(string(s.status)).Set(float64(n))
		runsTotal += float64(n)
		if s.isErr {
			errorsTotal = float64(n)
		}
	}
	m.runsTotal.Set(runsTotal)
	m.errorsTotal.Set(errorsTotal)

	// Позиции
	open, err := m.store.Positions.CountByIsOpen(ctx, true)
	if err != nil {
		return errors.Wrap(err, "failed to count open positions for metrics")
	}
	closed, err := m.store.Positions.CountByIsOpen(ctx, false)
	if err != nil {
		return errors.Wrap(err, "failed to count closed positions for metrics")
	}
	m.openPositions.Set(float64(open))
	m.closedPosit.Set(float64(closed))

	return nil
}

// Handler возвращает HTTP-хендлер /metrics (Prometheus text format).
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.reg, promhttp.HandlerOpts{})
}
