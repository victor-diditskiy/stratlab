// position_metrics.go — held-размеры позиций роботов (t-39).
package monitoring

import (
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

// PositionMetrics публикует подтверждённый held-объём по роботу и нормализованному символу.
// accountID — константа процесса и хранится внутри экземпляра.
type PositionMetrics struct {
	accountID    string
	positionSize *prometheus.GaugeVec
}

// NewPositionMetrics регистрирует trading_position_size в общем process registry.
func (m *Metrics) NewPositionMetrics(accountID string) *PositionMetrics {
	p := &PositionMetrics{
		accountID: accountID,
		positionSize: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_position_size",
			Help: "Signed confirmed held position size per robot and normalized symbol",
		}, []string{"account", "robot", "symbol"}),
	}
	m.reg.MustRegister(p.positionSize)
	return p
}

// SetPositionSize устанавливает знаковый held-размер. Полное закрытие передаётся как value=0.
func (p *PositionMetrics) SetPositionSize(robotID, symbol string, value float64) {
	p.positionSize.WithLabelValues(p.accountID, robotID, normalizeMetricSymbol(symbol)).Set(value)
}

// ClearRobot удаляет все position_size series робота, используя accountID экземпляра.
func (p *PositionMetrics) ClearRobot(robotID string) {
	p.positionSize.DeletePartialMatch(prometheus.Labels{
		"account": p.accountID,
		"robot":   robotID,
	})
}

func normalizeMetricSymbol(symbol string) string {
	if index := strings.IndexByte(symbol, '@'); index >= 0 {
		return symbol[:index]
	}
	return symbol
}
