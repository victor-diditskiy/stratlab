// Package monitoring предоставляет Prometheus-метрики состояния торговых роботов (R6, AC-HAPPY.13).
package monitoring

import (
	"context"
	"net/http"
	"sync"

	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// Metrics собирает и экспонирует метрики роботов из БД (R6.3).
type Metrics struct {
	collectMu sync.Mutex

	store     *store.Store
	pos       *store.PositionStore // самостоятельный стор позиций (deprecated store.Store)
	accountID string

	reg *prometheus.Registry

	robotsStatus  *prometheus.GaugeVec // число роботов по статусу
	robots        prometheus.Gauge
	runsStatus    *prometheus.GaugeVec // число запусков по статусу
	runsErrored   prometheus.Gauge
	openPositions *prometheus.GaugeVec
	closedPosit   *prometheus.GaugeVec

	// t-26 (I.28, AC-HAPPY.15): разграничение «БД упала» от «0 роботов».
	dbUp          prometheus.Gauge   // trading_db_up (1 — Collect успешен, 0 — падение БД)
	collectErrors prometheus.Counter // trading_collect_errors_total (рост при ошибке БД)
}

// NewMetrics создаёт Metrics с зарегистрированными коллекторами.
// positions — самостоятельный стор позиций (deprecated store.Store его больше не держит); может быть
// nil, если метрики позиций не собираются (например, в юнит-тестах с disabled-Collect).
func NewMetrics(st *store.Store, positions *store.PositionStore, accountID string) *Metrics {
	reg := prometheus.NewRegistry()

	m := &Metrics{
		store:     st,
		pos:       positions,
		accountID: accountID,
		reg:       reg,
		robotsStatus: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robots_status",
			Help: "Number of robots by status",
		}, []string{"status"}),
		robots: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "trading_robots",
			Help: "Total number of registered robots",
		}),
		runsStatus: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_runs_status",
			Help: "Number of robot runs by status",
		}, []string{"status"}),
		runsErrored: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "trading_runs_errored",
			Help: "Number of crashed/error robot runs",
		}),
		openPositions: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robots_open_positions",
			Help: "Number of currently open positions",
		}, []string{"account"}),
		closedPosit: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robots_closed_positions",
			Help: "Number of closed positions",
		}, []string{"account"}),
		dbUp: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "trading_db_up",
			Help: "1 if metrics DB collection succeeded, 0 if the database is down",
		}),
		collectErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trading_collect_errors_total",
			Help: "Total number of metric collection errors (DB failures)",
		}),
	}

	reg.MustRegister(
		m.robotsStatus, m.robots,
		m.runsStatus, m.runsErrored,
		m.openPositions, m.closedPosit,
		m.dbUp, m.collectErrors,
	)
	m.openPositions.WithLabelValues(m.accountID).Set(0)
	m.closedPosit.WithLabelValues(m.accountID).Set(0)
	return m
}

// Collect опрашивает БД и наполняет метрики текущим состоянием роботов (R6.3).
// Ошибки чтения логируются в программный счётчик, но не роняют /metrics.
// t-26 (I.28/AC-HAPPY.15): успешность сбора отделена от наличия данных — при ошибке БД db_up=0 и
// collect_errors++, при живой БД (даже с 0 роботов) db_up=1. «Пустой дашборд» ≠ «здоровый ноль».
func (m *Metrics) Collect(ctx context.Context) (err error) {
	m.collectMu.Lock()
	defer m.collectMu.Unlock()

	defer func() {
		if err != nil {
			m.dbUp.Set(0)
			m.collectErrors.Inc()
		} else {
			m.dbUp.Set(1)
		}
	}()

	robots, err := m.store.Robots.List(ctx, m.accountID)
	if err != nil {
		return errors.Wrap(err, "failed to list robots for metrics")
	}

	byStatus := map[string]int{}
	for _, r := range robots {
		byStatus[string(r.Status)]++
	}

	// Запуски по статусам + ошибки (t-26: trading_robot_runs_status/_errors_total → trading_runs_*;
	// plain-gauge trading_robot_runs_total снят — его место занял trading_runs_active{status} RunManager'а, M.34).
	errorsTotal := 0.0
	runsByStatus := make(map[string]int64, 5)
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
		n, err := m.store.Runs.CountByStatus(ctx, m.accountID, "", s.status)
		if err != nil {
			return errors.Wrapf(err, "failed to count runs by status %s", s.status)
		}
		runsByStatus[string(s.status)] = n
		if s.isErr {
			errorsTotal = float64(n)
		}
	}

	// Позиции (самостоятельный стор; при отсутствии — пропускаем блок, не роняя /metrics)
	var openPositions, closedPositions int64
	if m.pos != nil {
		open, err := m.pos.CountByStatus(ctx, m.accountID, store.PositionStatusOpen)
		if err != nil {
			return errors.Wrap(err, "failed to count open positions for metrics")
		}
		closed, err := m.pos.CountByStatus(ctx, m.accountID, store.PositionStatusClosed)
		if err != nil {
			return errors.Wrap(err, "failed to count closed positions for metrics")
		}
		openPositions = open
		closedPositions = closed
	}

	// Публикуем только полностью собранный снимок. До этой точки любая ошибка сохраняет
	// последний успешный набор gauge, меняя лишь db_up и collect_errors_total.
	m.robotsStatus.Reset()
	for status, n := range byStatus {
		m.robotsStatus.WithLabelValues(status).Set(float64(n))
	}
	m.robots.Set(float64(len(robots)))

	m.runsStatus.Reset()
	for status, n := range runsByStatus {
		m.runsStatus.WithLabelValues(status).Set(float64(n))
	}
	m.runsErrored.Set(errorsTotal)

	if m.pos != nil {
		m.openPositions.WithLabelValues(m.accountID).Set(float64(openPositions))
		m.closedPosit.WithLabelValues(m.accountID).Set(float64(closedPositions))
	}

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
//
// t-26 (M2/блок M, AC-HAPPY.1/2): все метрики пути сделки переименованы к схеме trading_* и несут
// лейбл robot (робот-источник) в добавок к symbol. Единый шаблон: trading_* / _total только на counters /
// _seconds на длительностях / gauge без _total.
type TradingRecorder struct {
	accountID        string
	signalsPublished *prometheus.CounterVec
	signalsRejected  *prometheus.CounterVec
	execRequests     *prometheus.CounterVec
	execSuccess      *prometheus.CounterVec
	execFailure      *prometheus.CounterVec
	posRestoreDur    *prometheus.HistogramVec
	orderPlaceDur    *prometheus.HistogramVec

	// async-слой (phase-3, AC-HAPPY.13): robotID как значение-лейбл.
	asyncQueueDepth *prometheus.GaugeVec     // trading_async_queue_depth{robot}
	asyncInFlight   *prometheus.GaugeVec     // trading_async_in_flight{robot}
	asyncHold       *prometheus.GaugeVec     // trading_async_hold{robot}
	asyncApplied    *prometheus.CounterVec   // trading_async_applied_total{robot}
	asyncWorkerDur  *prometheus.HistogramVec // trading_async_worker_duration_seconds{robot}

	// control-plane (Задача 3): переход робота в errored (исчерпан backoff-лимит авто-рестарта).
	robotErrored *prometheus.CounterVec // trading_robot_errored_total{robot}

	// восстановление исполнений (t-34, task-5.1/AC-HAPPY.10; constraint §7): process-wide (счёт),
	// robot-лейбла нет.
	tradeRecoveryTotal    prometheus.Counter   // trading_trade_recovery_total (завершённые проходы)
	tradeRecoveryErrors   prometheus.Counter   // trading_trade_recovery_errors_total (проходы с ошибкой)
	tradeRecoveryReplayed prometheus.Counter   // trading_trade_recovery_replayed_total (догон/дедуп после рестарта)
	tradeRecoveryRetried  prometheus.Counter   // trading_trade_recovery_retried_total
	tradeRecoveryDur      prometheus.Histogram // trading_trade_recovery_duration_seconds
}

// SignalPublished инкрементирует trading_signal_published_total{robot,symbol} (PM: принят signal).
func (r *TradingRecorder) SignalPublished(robotID, symbol string) {
	r.signalsPublished.WithLabelValues(r.accountID, robotID, symbol).Inc()
}

// SignalRejected инкрементирует trading_signal_rejected_total{robot,symbol,reason}
// (PM: in_flight/duplicate_open/...). robotID — фактический лейбл (M2, AC-HAPPY.1).
func (r *TradingRecorder) SignalRejected(robotID, symbol, reason string) {
	r.signalsRejected.WithLabelValues(r.accountID, robotID, symbol, reason).Inc()
}

// ExecutionRequested инкрементирует trading_execution_requests_total{robot,symbol}
// (Executor: принят запрос на исполнение).
func (r *TradingRecorder) ExecutionRequested(robotID, symbol string) {
	r.execRequests.WithLabelValues(r.accountID, robotID, symbol).Inc()
}

// ExecutionSucceeded инкрементирует trading_execution_success_total{robot,symbol}.
func (r *TradingRecorder) ExecutionSucceeded(robotID, symbol string) {
	r.execSuccess.WithLabelValues(r.accountID, robotID, symbol).Inc()
}

// ExecutionFailed инкрементирует trading_execution_failure_total{robot,symbol} (AC-ERR.1).
func (r *TradingRecorder) ExecutionFailed(robotID, symbol string) {
	r.execFailure.WithLabelValues(r.accountID, robotID, symbol).Inc()
}

// PositionRestoreObserve записывает длительность восстановления позиций в
// trading_position_restore_duration_seconds{robot}.
func (r *TradingRecorder) PositionRestoreObserve(robotID string, seconds float64) {
	r.posRestoreDur.WithLabelValues(r.accountID, robotID).Observe(seconds)
}

// OrderPlaceObserve записывает латентность запроса к брокеру в
// trading_order_place_duration_seconds{robot} (V-22).
func (r *TradingRecorder) OrderPlaceObserve(robotID string, seconds float64) {
	r.orderPlaceDur.WithLabelValues(r.accountID, robotID).Observe(seconds)
}

// RobotQueueDepth — глубина FIFO-очереди робота (trading_async_queue_depth{robot}). Gauge (не counter).
func (r *TradingRecorder) RobotQueueDepth(robotID string, n int) {
	r.asyncQueueDepth.WithLabelValues(r.accountID, robotID).Set(float64(n))
}

// RobotInFlight — 1, пока воркер робота исполняет in-flight сигнал (0 — иначе).
func (r *TradingRecorder) RobotInFlight(robotID string, n int) {
	r.asyncInFlight.WithLabelValues(r.accountID, robotID).Set(float64(n))
}

// RobotHold — 1, пока chain-gate удерживает сигнал (HOLD, следующий не диспатчится до ack).
func (r *TradingRecorder) RobotHold(robotID string, n int) {
	r.asyncHold.WithLabelValues(r.accountID, robotID).Set(float64(n))
}

// RobotApplied — counter применённых сигналов робота (полный ack обработчика).
func (r *TradingRecorder) RobotApplied(robotID string) {
	r.asyncApplied.WithLabelValues(r.accountID, robotID).Inc()
}

// RobotWorkerObserve — латентность обработки одного сигнала воркером робота.
func (r *TradingRecorder) RobotWorkerObserve(robotID string, seconds float64) {
	r.asyncWorkerDur.WithLabelValues(r.accountID, robotID).Observe(seconds)
}

// RobotErrored — инкремент счётчика перехода робота в errored (исчерпан backoff-лимит авто-рестарта,
// AC-HAPPY.10; Задача 3). Control-plane: вызывается из ErroredHook супервизора.
func (r *TradingRecorder) RobotErrored(robotID string) {
	r.robotErrored.WithLabelValues(r.accountID, robotID).Inc()
}

// TradeRecoveryFinished — завершённый проход восстановления исполнений (trading_trade_recovery_total).
func (r *TradingRecorder) TradeRecoveryFinished() {
	r.tradeRecoveryTotal.Inc()
}

// TradeRecoveryFailed — проход восстановления, завершившийся ошибкой/деградацией (trading_trade_recovery_errors_total).
func (r *TradingRecorder) TradeRecoveryFailed() {
	r.tradeRecoveryErrors.Inc()
}

// TradeRecoveryReplayed — трейд, догнанный/дедуплицированный после рестарта (trading_trade_recovery_replayed_total).
func (r *TradingRecorder) TradeRecoveryReplayed() {
	r.tradeRecoveryReplayed.Inc()
}

// TradeRecoveryRetried — суммарное число ретраируемых попыток GetTrades при восстановлении исполнений
// (t-34, task-5.1/AC-HAPPY.10; trading_trade_recovery_retried_total). Process-wide (счёт), robot-лейбла нет.
func (r *TradingRecorder) TradeRecoveryRetried(n int) {
	r.tradeRecoveryRetried.Add(float64(n))
}

// TradeRecoveryObserve — длительность восстановления исполнений (trading_trade_recovery_duration_seconds).
func (r *TradingRecorder) TradeRecoveryObserve(seconds float64) {
	r.tradeRecoveryDur.Observe(seconds)
}

// NewTradingRecorder создаёт и регистрирует метрики торгового пути (треб. 30) в общий реестр
// /metrics. Гарантирует один объект на процесс: повторный вызов зарегистрирует дубли коллекторов
// и упадёт — создаётся один раз в main и провазывается в PM/Executor.
func (m *Metrics) NewTradingRecorder(accountID string) *TradingRecorder {
	r := &TradingRecorder{
		accountID: accountID,
		signalsPublished: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_signal_published_total",
			Help: "Number of strategy signals accepted by the robot position manager",
		}, []string{"account", "robot", "symbol"}),
		signalsRejected: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_signal_rejected_total",
			Help: "Number of strategy signals rejected by the robot position manager by reason",
		}, []string{"account", "robot", "symbol", "reason"}),
		execRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_execution_requests_total",
			Help: "Number of execution requests received by the executor",
		}, []string{"account", "robot", "symbol"}),
		execSuccess: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_execution_success_total",
			Help: "Number of successful executions (order placed and persisted)",
		}, []string{"account", "robot", "symbol"}),
		execFailure: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_execution_failure_total",
			Help: "Number of failed executions (placement or persistence failure)",
		}, []string{"account", "robot", "symbol"}),
		posRestoreDur: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_position_restore_duration_seconds",
			Help:    "Duration of position restore on robot start",
			Buckets: prometheus.DefBuckets,
		}, []string{"account", "robot"}),
		orderPlaceDur: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_order_place_duration_seconds",
			Help:    "Duration of broker order placement requests",
			Buckets: prometheus.DefBuckets,
		}, []string{"account", "robot"}),
		asyncQueueDepth: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_async_queue_depth",
			Help: "Current number of signals waiting for a robot worker",
		}, []string{"account", "robot"}),
		asyncInFlight: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_async_in_flight",
			Help: "1 if robot worker is processing a signal, 0 otherwise",
		}, []string{"account", "robot"}),
		asyncHold: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_async_hold",
			Help: "1 if robot chain-gate holds the next signal until ack (HOLD)",
		}, []string{"account", "robot"}),
		asyncApplied: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_async_applied_total",
			Help: "Number of signals fully applied by robot worker",
		}, []string{"account", "robot"}),
		asyncWorkerDur: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_async_worker_duration_seconds",
			Help:    "Duration of processing one signal by robot worker",
			Buckets: prometheus.DefBuckets,
		}, []string{"account", "robot"}),
		robotErrored: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_robot_errored_total",
			Help: "Number of times a robot reached the auto-restart backoff limit and parked in error (errored)",
		}, []string{"account", "robot"}),
		tradeRecoveryTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trading_trade_recovery_total",
			Help: "Number of completed trade recovery (GetTrades reconcile) passes (process-wide)",
		}),
		tradeRecoveryErrors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trading_trade_recovery_errors_total",
			Help: "Number of trade recovery passes that terminated with an error/degradation (AC-ERR.2)",
		}),
		tradeRecoveryReplayed: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trading_trade_recovery_replayed_total",
			Help: "Number of trades replayed/deduped during recovery after restart (catch-up)",
		}),
		tradeRecoveryRetried: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trading_trade_recovery_retried_total",
			Help: "Number of retried GetTrades attempts during trade recovery (process-wide)",
		}),
		tradeRecoveryDur: prometheus.NewHistogram(prometheus.HistogramOpts{
			Name:    "trading_trade_recovery_duration_seconds",
			Help:    "Duration of trade execution recovery (GetTrades reconcile)",
			Buckets: prometheus.DefBuckets,
		}),
	}

	m.reg.MustRegister(
		r.signalsPublished, r.signalsRejected,
		r.execRequests, r.execSuccess, r.execFailure,
		r.posRestoreDur, r.orderPlaceDur,
		r.asyncQueueDepth, r.asyncInFlight, r.asyncHold,
		r.asyncApplied, r.asyncWorkerDur,
		r.robotErrored,
		r.tradeRecoveryTotal, r.tradeRecoveryErrors, r.tradeRecoveryReplayed,
		r.tradeRecoveryRetried, r.tradeRecoveryDur,
	)
	return r
}
