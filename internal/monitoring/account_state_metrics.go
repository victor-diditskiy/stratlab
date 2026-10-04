// account_state_metrics.go — метрики актуального состояния счёта (t-39).
//
// AccountStateMetrics создаётся один раз на процесс и хранит accountID внутри: редуктор
// передаёт только значения состояния, а полный Prometheus label-set собирается здесь.
package monitoring

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

// AccountStateMetrics публикует account-level gauges и номинал позиций.
type AccountStateMetrics struct {
	accountID string

	equity            *prometheus.GaugeVec
	unrealized        *prometheus.GaugeVec
	availableCash     *prometheus.GaugeVec
	marginUsed        *prometheus.GaugeVec
	maintenanceMargin *prometheus.GaugeVec
	stateTimestamp    *prometheus.GaugeVec
	positionNotional  *prometheus.GaugeVec

	positionMu      sync.Mutex
	positionSymbols map[string]struct{}
}

// NewAccountStateMetrics создаёт и регистрирует gauges состояния одного счёта.
// Метод должен вызываться ровно один раз на процесс: повторная регистрация имён
// в одном prometheus.Registry завершится panic и тем самым выявит ошибку wiring.
func (m *Metrics) NewAccountStateMetrics(accountID string) *AccountStateMetrics {
	a := &AccountStateMetrics{
		accountID: accountID,
		equity: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_account_equity",
			Help: "Current account equity",
		}, []string{"account"}),
		unrealized: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_account_unrealized",
			Help: "Current unrealized profit for the account",
		}, []string{"account"}),
		availableCash: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_account_available_cash",
			Help: "Current available cash for the active account portfolio branch",
		}, []string{"account"}),
		marginUsed: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_account_margin_used",
			Help: "Current broker margin reserved for the account",
		}, []string{"account"}),
		maintenanceMargin: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_account_maintenance_margin",
			Help: "Current maintenance margin for an MC account portfolio",
		}, []string{"account"}),
		stateTimestamp: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_account_state_timestamp_seconds",
			Help: "Unix timestamp of the latest account state",
		}, []string{"account"}),
		positionNotional: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_position_notional",
			Help: "Absolute net notional of account positions by normalized symbol",
		}, []string{"account", "symbol"}),
		positionSymbols: make(map[string]struct{}),
	}

	m.reg.MustRegister(
		a.equity,
		a.unrealized,
		a.availableCash,
		a.marginUsed,
		a.maintenanceMargin,
		a.stateTimestamp,
		a.positionNotional,
	)
	return a
}

func (a *AccountStateMetrics) SetEquity(value float64) {
	a.equity.WithLabelValues(a.accountID).Set(value)
}

func (a *AccountStateMetrics) SetUnrealized(value float64) {
	a.unrealized.WithLabelValues(a.accountID).Set(value)
}

func (a *AccountStateMetrics) SetAvailableCash(value float64) {
	a.availableCash.WithLabelValues(a.accountID).Set(value)
}

func (a *AccountStateMetrics) ClearAvailableCash() {
	a.availableCash.DeleteLabelValues(a.accountID)
}

func (a *AccountStateMetrics) SetMarginUsed(value float64) {
	a.marginUsed.WithLabelValues(a.accountID).Set(value)
}

func (a *AccountStateMetrics) ClearMarginUsed() {
	a.marginUsed.DeleteLabelValues(a.accountID)
}

func (a *AccountStateMetrics) SetMaintenanceMargin(value float64) {
	a.maintenanceMargin.WithLabelValues(a.accountID).Set(value)
}

func (a *AccountStateMetrics) ClearMaintenanceMargin() {
	a.maintenanceMargin.DeleteLabelValues(a.accountID)
}

func (a *AccountStateMetrics) SetStateTimestamp(timestampSeconds float64) {
	a.stateTimestamp.WithLabelValues(a.accountID).Set(timestampSeconds)
}

func (a *AccountStateMetrics) SetPositionNotional(symbol string, value float64) {
	a.positionMu.Lock()
	defer a.positionMu.Unlock()

	a.positionNotional.WithLabelValues(a.accountID, symbol).Set(value)
	a.positionSymbols[symbol] = struct{}{}
}

// ClearPositionNotional удаляет все notional-серии счёта. Повторный вызов безопасен.
func (a *AccountStateMetrics) ClearPositionNotional() {
	a.positionMu.Lock()
	defer a.positionMu.Unlock()

	for symbol := range a.positionSymbols {
		a.positionNotional.DeleteLabelValues(a.accountID, symbol)
		delete(a.positionSymbols, symbol)
	}
}
