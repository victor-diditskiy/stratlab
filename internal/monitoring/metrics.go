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
	open, err := m.store.Positions.CountByStatus(ctx, store.PositionStatusOpen)
	if err != nil {
		return errors.Wrap(err, "failed to count open positions for metrics")
	}
	closed, err := m.store.Positions.CountByStatus(ctx, store.PositionStatusClosed)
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

// TradingRecorder — счётчики торгового пути (треб. 30). Реализует узкие metricsRecorder-интерфейсы
// position.Manager и executor.Executor (единый объект для обеих провязок). По умолчанию на
// компонентах стоит no-op; main/диалог внедряют этот рекордер через SetMetricsRecorder, чтобы
// инкременты уходили в общий реестр /metrics (наряду с gauge'ами состояния роботов).
type TradingRecorder struct {
	signalsPublished *prometheus.CounterVec
	signalsRejected  *prometheus.CounterVec
	execRequests     *prometheus.CounterVec
	execSuccess      *prometheus.CounterVec
	execFailure      *prometheus.CounterVec
	posRestoreDur    prometheus.Histogram
	orderPlaceDur    prometheus.Histogram

	// async-слой (phase-3, AC-HAPPY.13): robotID как значение-лейбл.
	asyncQueueDepth *prometheus.GaugeVec     // async_robot_queue_depth{robot}
	asyncInFlight   *prometheus.GaugeVec     // async_robot_in_flight{robot}
	asyncHold       *prometheus.GaugeVec     // async_robot_hold{robot}
	asyncApplied    *prometheus.CounterVec   // async_robot_applied_total{robot}
	asyncWorkerDur  *prometheus.HistogramVec // async_robot_worker_duration_seconds{robot}

	// control-plane (Задача 3): переход робота в errored (исчерпан backoff-лимит авто-рестарта).
	robotErrored *prometheus.CounterVec // trading_robot_errored_total{robot}
}

// SignalPublished инкрементирует signals_published_total (PM: принят signal на обработку).
func (r *TradingRecorder) SignalPublished(symbol string) {
	r.signalsPublished.WithLabelValues(symbol).Inc()
}

// SignalRejected инкрементирует signals_rejected_total{reason} (PM: in_flight/duplicate_open/...).
//
// robotID — значение-лейбл из интерфейса metricsRecorder (M5/C2); в T-23 НЕ добавляется в
// prometheus-вектор сигнала (M2 отложено): расширение лейблов signals_rejected_total до
// robotID+symbol будет позже, сейчас robotID игнорируется (что отмечено знаком _).
func (r *TradingRecorder) SignalRejected(_ /*robotID*/, symbol, reason string) {
	r.signalsRejected.WithLabelValues(symbol, reason).Inc()
}

// ExecutionRequested инкрементирует execution_requests_total (Executor: принят запрос на исполнение).
func (r *TradingRecorder) ExecutionRequested(symbol string) {
	r.execRequests.WithLabelValues(symbol).Inc()
}

// ExecutionSucceeded инкрементирует execution_success_total (Executor: success-результат).
func (r *TradingRecorder) ExecutionSucceeded(symbol string) {
	r.execSuccess.WithLabelValues(symbol).Inc()
}

// ExecutionFailed инкрементирует execution_failure_total (Executor: failure-результат, AC-ERR.1).
func (r *TradingRecorder) ExecutionFailed(symbol string) {
	r.execFailure.WithLabelValues(symbol).Inc()
}

// PositionRestoreObserve записывает длительность восстановления позиций в position_restore_duration.
func (r *TradingRecorder) PositionRestoreObserve(_ string, seconds float64) {
	r.posRestoreDur.Observe(seconds)
}

// OrderPlaceObserve записывает латентность запроса к брокеру в order_place_duration (V-22).
func (r *TradingRecorder) OrderPlaceObserve(_ string, seconds float64) {
	r.orderPlaceDur.Observe(seconds)
}

// RobotQueueDepth — глубина FIFO-очереди робота (async_robot_queue_depth{robot}). Gauge (не counter):
// дропов нет, показываем текущее накопление ожидающих сигналов (AC-HAPPY.13, треб. 30).
func (r *TradingRecorder) RobotQueueDepth(robotID string, n int) {
	r.asyncQueueDepth.WithLabelValues(robotID).Set(float64(n))
}

// RobotInFlight — 1, пока воркер робота исполняет in-flight сигнал (0 — иначе).
func (r *TradingRecorder) RobotInFlight(robotID string, n int) {
	r.asyncInFlight.WithLabelValues(robotID).Set(float64(n))
}

// RobotHold — 1, пока chain-gate удерживает сигнал (HOLD, следующий не диспатчится до ack).
func (r *TradingRecorder) RobotHold(robotID string, n int) {
	r.asyncHold.WithLabelValues(robotID).Set(float64(n))
}

// RobotApplied — counter применённых сигналов робота (полный ack обработчика).
func (r *TradingRecorder) RobotApplied(robotID string) {
	r.asyncApplied.WithLabelValues(robotID).Inc()
}

// RobotWorkerObserve — латентность обработки одного сигнала воркером робота.
func (r *TradingRecorder) RobotWorkerObserve(robotID string, seconds float64) {
	r.asyncWorkerDur.WithLabelValues(robotID).Observe(seconds)
}

// RobotErrored — инкремент счётчика перехода робота в errored (исчерпан backoff-лимит авто-рестарта,
// AC-HAPPY.10; Задача 3). Control-plane: вызывается из ErroredHook супервизора.
func (r *TradingRecorder) RobotErrored(robotID string) {
	r.robotErrored.WithLabelValues(robotID).Inc()
}

// NewTradingRecorder создаёт и регистрирует метрики торгового пути (треб. 30) в общий реестр
// /metrics. Гарантирует один объект на процесс: повторный вызов зарегистрирует дубли коллекторов
// и упадёт — создаётся один раз в main и провазывается в PM/Executor.
func (m *Metrics) NewTradingRecorder() *TradingRecorder {
	r := &TradingRecorder{
		signalsPublished: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "signals_published_total",
			Help: "Number of strategy signals accepted by PositionManager",
		}, []string{"symbol"}),
		signalsRejected: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "signals_rejected_total",
			Help: "Number of strategy signals rejected by PositionManager by reason",
		}, []string{"symbol", "reason"}),
		execRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "execution_requests_total",
			Help: "Number of execution requests received by Executor",
		}, []string{"symbol"}),
		execSuccess: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "execution_success_total",
			Help: "Number of successful executions (order placed and persisted)",
		}, []string{"symbol"}),
		execFailure: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "execution_failure_total",
			Help: "Number of failed executions (placement or persistence failure)",
		}, []string{"symbol"}),
		posRestoreDur: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "position_restore_duration_seconds",
			Help:    "Duration of position restore on robot start",
			Buckets: prometheus.DefBuckets,
		}),
		orderPlaceDur: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "order_place_duration_seconds",
			Help:    "Duration of broker order placement requests",
			Buckets: prometheus.DefBuckets,
		}),
		asyncQueueDepth: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "async_robot_queue_depth",
			Help: "Current number of signals waiting for a robot worker",
		}, []string{"robot"}),
		asyncInFlight: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "async_robot_in_flight",
			Help: "1 if robot worker is processing a signal, 0 otherwise",
		}, []string{"robot"}),
		asyncHold: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "async_robot_hold",
			Help: "1 if robot chain-gate holds the next signal until ack (HOLD)",
		}, []string{"robot"}),
		asyncApplied: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "async_robot_applied_total",
			Help: "Number of signals fully applied by robot worker",
		}, []string{"robot"}),
		asyncWorkerDur: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "async_robot_worker_duration_seconds",
			Help:    "Duration of processing one signal by robot worker",
			Buckets: prometheus.DefBuckets,
		}, []string{"robot"}),
		// control-plane (Задача 3): префикс trading_* — forward-compatible с Задачей 6 (унификация метрик).
		robotErrored: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_robot_errored_total",
			Help: "Number of times a robot reached the auto-restart backoff limit and parked in error (errored)",
		}, []string{"robot"}),
	}

	m.reg.MustRegister(
		r.signalsPublished, r.signalsRejected,
		r.execRequests, r.execSuccess, r.execFailure,
		r.posRestoreDur, r.orderPlaceDur,
		r.asyncQueueDepth, r.asyncInFlight, r.asyncHold,
		r.asyncApplied, r.asyncWorkerDur,
		r.robotErrored,
	)
	return r
}
