// panic_metrics.go — счётчики паник/recovery (t-26, D.11–D.13, AC-HAPPY.7, AC-ERR.4).
//
// Две плоскости (D.11/D.12):
//   - trading_robot_panic_total{robot}  — паника на per-робот границе (движок/стратегия/фасад/воркер/
//     наблюдатель): инкремент + recover (робот останавливается как crash, а не валит процесс);
//   - trading_shared_panic_total{component} — паника в общем ядре (supervisor control-plane / main
//     last-resort): процесс продолжает жить (runSafe) либо это фатальный барьер.
//
// Инкремент происходит В ТОЧКЕ recover (после успешного перехвата), поэтому счётчик НЕ растёт при штатной
// работе. Сам recover-механизм не меняется — только метрика (D.13): лог со стеком уже есть под
// zap.Bool("panic", true) в каждой точке.
package monitoring

import (
	"github.com/prometheus/client_golang/prometheus"
)

// PanicMetrics — счётчики паник/recovery (per-robot граница и общее ядро).
type PanicMetrics struct {
	accountID string
	robot     *prometheus.CounterVec // trading_robot_panic_total{robot}
	shared    *prometheus.CounterVec // trading_shared_panic_total{component}
}

// NewPanicMetrics создаёт паник-счётчики в общий реестр /metrics (один раз при старте).
func (m *Metrics) NewPanicMetrics(accountID string) *PanicMetrics {
	pm := &PanicMetrics{
		accountID: accountID,
		robot: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_robot_panic_total",
			Help: "Number of recovered panics on per-robot boundaries, attributed by robot",
		}, []string{"account", "robot"}),
		shared: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_shared_panic_total",
			Help: "Number of recovered panics across shared cores, attributed by component",
		}, []string{"component"}),
	}
	m.reg.MustRegister(pm.robot, pm.shared)
	return pm
}

// IncRobot инкрементирует per-робот паник-счётчик (D.11) после успешного recover в recover-точке
// движка/воркера/фасада/наблюдателя робота.
func (p *PanicMetrics) IncRobot(robotID string) {
	if p == nil || robotID == "" {
		return
	}
	p.robot.WithLabelValues(p.accountID, robotID).Inc()
}

// IncShared инкрементирует паник-счётчик общего ядра (D.12) по имени компонента
// (supervisor.*, main; книга/async/executor/провайдер из своих recover-точек).
func (p *PanicMetrics) IncShared(component string) {
	if p == nil || component == "" {
		return
	}
	p.shared.WithLabelValues(component).Inc()
}
