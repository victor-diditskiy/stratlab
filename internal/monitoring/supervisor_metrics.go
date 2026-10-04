// supervisor_metrics.go — control-plane метрики супервизора (t-26, треб. B.5–B.8, AC-HAPPY.3).
//
// Отдельный набор коллекторов, регистрируется ОДИН раз при старте в общий реестр /metrics
// (через Metrics.NewSupervisorMetrics, тот же reg, что и TradingRecorder). In-memory: значения
// обновляются из горутины цикла супервизора (реконсиляция/ЖЦ/backoff), а не из Collect().
package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
)

// SupervisorMetrics — control-plane метрики супервизора (префикс trading_*, единый шаблон блока M).
type SupervisorMetrics struct {
	accountID           string
	reconcileRuns       *prometheus.CounterVec   // trading_reconcile_runs_total{result}
	reconcileDuration   *prometheus.HistogramVec // trading_reconcile_duration_seconds{result}
	reconcileErrors     *prometheus.CounterVec   // trading_reconcile_errors_total{account}
	robotActive         *prometheus.GaugeVec     // trading_robot_active{robot}
	robotDesiredRunning *prometheus.GaugeVec     // trading_robot_desired_running{robot}
	startAttempts       prometheus.Counter       // trading_robot_start_attempts_total
	startErrors         *prometheus.CounterVec   // trading_robot_start_errors_total{robot,reason}
	stopTotal           *prometheus.CounterVec   // trading_robot_stop_total{robot,reason}
	crashTotal          *prometheus.CounterVec   // trading_robot_crash_total{robot,reason}
	restartTotal        prometheus.Counter       // trading_robot_restart_total
	restartBackoff      *prometheus.GaugeVec     // trading_robot_restart_backoff_seconds{robot}
	robotInRetry        *prometheus.GaugeVec     // trading_robot_in_retry{robot} (t-37 R7)
	robotRetryBudget    *prometheus.GaugeVec     // trading_robot_retry_budget_remaining{robot} (t-37 R7)
	c4Rejected          *prometheus.CounterVec   // trading_robot_c4_rejected_total{robot,symbol}
}

// NewSupervisorMetrics создаёт control-plane коллекторы супервизора в общий реестр /metrics.
// Однократная регистрация (MustRegister паникует на дубле — гарантия от повторного New* при старте).
func (m *Metrics) NewSupervisorMetrics(accountID string) *SupervisorMetrics {
	sm := &SupervisorMetrics{
		accountID: accountID,
		reconcileRuns: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_reconcile_runs_total",
			Help: "Number of reconcile ticks by result (ok/error)",
		}, []string{"account", "result"}),
		reconcileDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_reconcile_duration_seconds",
			Help:    "Duration of one reconcile tick by result",
			Buckets: prometheus.DefBuckets,
		}, []string{"account", "result"}),
		reconcileErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_reconcile_errors_total",
			Help: "Number of reconcile ticks that failed to read desired state",
		}, []string{"account"}),
		robotActive: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robot_active",
			Help: "1 if the robot is currently active in the supervisor registry, 0 otherwise",
		}, []string{"account", "robot"}),
		robotDesiredRunning: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robot_desired_running",
			Help: "1 if the robot desired state is running (from DB ListRunning), 0 otherwise",
		}, []string{"account", "robot"}),
		startAttempts: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trading_robot_start_attempts_total",
			Help: "Total number of robot start attempts by the supervisor",
		}),
		startErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_robot_start_errors_total",
			Help: "Number of robot start failures by reason",
		}, []string{"account", "robot", "reason"}),
		stopTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_robot_stop_total",
			Help: "Number of robot stops by reason",
		}, []string{"account", "robot", "reason"}),
		crashTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_robot_crash_total",
			Help: "Number of robot crashes (crash/lost) by reason",
		}, []string{"account", "robot", "reason"}),
		restartTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trading_robot_restart_total",
			Help: "Total number of automatic robot restarts",
		}),
		restartBackoff: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robot_restart_backoff_seconds",
			Help: "Current backoff delay before the next automatic robot restart",
		}, []string{"account", "robot"}),
		robotInRetry: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robot_in_retry",
			Help: "1 while the robot is in a pending auto-restart retry window (not active running, not parked in error), 0 otherwise",
		}, []string{"account", "robot"}),
		robotRetryBudget: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_robot_retry_budget_remaining",
			Help: "Remaining auto-restart budget (1..N) within a retry window, 0 outside",
		}, []string{"account", "robot"}),
		c4Rejected: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_robot_c4_rejected_total",
			Help: "Number of C4-rejected signals (robot trades a symbol the provider/facade refuses)",
		}, []string{"account", "robot", "symbol"}),
	}

	m.reg.MustRegister(
		sm.reconcileRuns, sm.reconcileDuration, sm.reconcileErrors,
		sm.robotActive, sm.robotDesiredRunning,
		sm.startAttempts, sm.startErrors,
		sm.stopTotal, sm.crashTotal, sm.restartTotal, sm.restartBackoff,
		sm.robotInRetry, sm.robotRetryBudget,
		sm.c4Rejected,
	)
	return sm
}

// Reconcile — успешный/ошибочный тик реконсиляции: счётчик + длительность по result (B.5).
func (s *SupervisorMetrics) Reconcile(result string, seconds float64) {
	s.reconcileRuns.WithLabelValues(s.accountID, result).Inc()
	s.reconcileDuration.WithLabelValues(s.accountID, result).Observe(seconds)
}

// ReconcileError — ошибка чтения желаемого состояния на тике (B.5, AC-ERR.2).
func (s *SupervisorMetrics) ReconcileError() {
	s.reconcileErrors.WithLabelValues(s.accountID).Inc()
}

// ResetActiveDesired — сброс per-robot gauge'ов желаемого/активного перед пересчётом тика
// (J.30: кардинальность ограничена живыми роботами; удалённые не воскрешаются пересчётом).
func (s *SupervisorMetrics) ResetActiveDesired() {
	s.robotActive.Reset()
	s.robotDesiredRunning.Reset()
}

// ResetRetryGauges — сброс per-robot gauge'ов флапа (t-37 R7/AC-EDGE.7) перед пересчётом тика (J.30):
// InRetry/RetryBudget используют GaugeVec-Reset(), как ResetActiveDesired для active/desired, — удалённые
// роботы не оставляют «залипших» рядов (в т.ч. робот, пропавший из reестра пока в pending).
func (s *SupervisorMetrics) ResetRetryGauges() {
	s.robotInRetry.Reset()
	s.robotRetryBudget.Reset()
}

// SetActive — фактическое «в реестре активных» (B.6).
func (s *SupervisorMetrics) SetActive(robotID string, v int) {
	s.robotActive.WithLabelValues(s.accountID, robotID).Set(float64(v))
}

// SetDesiredRunning — желаемое «running из БД ListRunning» (B.6).
func (s *SupervisorMetrics) SetDesiredRunning(robotID string, v int) {
	s.robotDesiredRunning.WithLabelValues(s.accountID, robotID).Set(float64(v))
}

// StartAttempt — попытка старта робота (B.7).
func (s *SupervisorMetrics) StartAttempt() {
	s.startAttempts.Inc()
}

// StartError — сбой старта робота по reason (B.7).
func (s *SupervisorMetrics) StartError(robotID, reason string) {
	s.startErrors.WithLabelValues(s.accountID, robotID, reason).Inc()
}

// Stop — остановка робота по reason (B.7).
func (s *SupervisorMetrics) Stop(robotID, reason string) {
	s.stopTotal.WithLabelValues(s.accountID, robotID, reason).Inc()
}

// Crash — аварийное завершение робота по reason (crash/lost) (B.7).
func (s *SupervisorMetrics) Crash(robotID, reason string) {
	s.crashTotal.WithLabelValues(s.accountID, robotID, reason).Inc()
}

// Restart — авто-рестарт робота по backoff (B.7).
func (s *SupervisorMetrics) Restart() {
	s.restartTotal.Inc()
}

// SetRestartBackoff — текущая backoff-задержка робота (B.7).
func (s *SupervisorMetrics) SetRestartBackoff(robotID string, seconds float64) {
	s.restartBackoff.WithLabelValues(s.accountID, robotID).Set(seconds)
}

// SetInRetry — флап робота в окне авто-ретрая (t-37 R7, AC-HAPPY.7/EDGE.7). =1 ТОЛЬКО пока робот в
// pending-ретрае (не парковка, не активный running), иначе 0. Компенсирующая наблюдаемость при
// желаемом running — флап виден не статусом, а этим gauge'ом.
func (s *SupervisorMetrics) SetInRetry(robotID string, v int) {
	s.robotInRetry.WithLabelValues(s.accountID, robotID).Set(float64(v))
}

// SetRetryBudget — остаток бюджета авто-рестарта робота (t-37 R7, AC-HAPPY.7/EDGE.7): 1..N в окне
// ретраев (pending), 0 вне окна. Пересчитывается каждый тик (J.30), label-сеты чистятся в ClearRobot.
func (s *SupervisorMetrics) SetRetryBudget(robotID string, v int) {
	s.robotRetryBudget.WithLabelValues(s.accountID, robotID).Set(float64(v))
}

// ClearRobot — чистка per-robot in-memory gauge'ов при удалении робота (J.30, AC-HAPPY.16):
// временные ряды мёртвого робота исчезают, кардинальность не копит label-сеты месяцами.
func (s *SupervisorMetrics) ClearRobot(robotID string) {
	s.robotActive.DeleteLabelValues(s.accountID, robotID)
	s.robotDesiredRunning.DeleteLabelValues(s.accountID, robotID)
	s.restartBackoff.DeleteLabelValues(s.accountID, robotID)
	s.robotInRetry.DeleteLabelValues(s.accountID, robotID)     // t-37 R7: очистка новых label-сетов (AC-EDGE.7)
	s.robotRetryBudget.DeleteLabelValues(s.accountID, robotID) // t-37 R7: очистка новых label-сетов (AC-EDGE.7)
}

// C4Rejected — отвергнутый C4-сигнал (B.8): робот торгует символ, в который провайдер/фасад
// не пускают. Счётчик зарегистрирован в наборе супервизора; точка эмиссии — слой сигналов/фасада
// (расхождение владения символом), супервизор сам его не вызывает.
func (s *SupervisorMetrics) C4Rejected(robotID, symbol string) {
	s.c4Rejected.WithLabelValues(s.accountID, robotID, symbol).Inc()
}
