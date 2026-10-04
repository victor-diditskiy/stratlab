package monitoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAccountStateMetrics_ValuesAndLabels(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	metrics := m.NewAccountStateMetrics("account-1")

	metrics.SetEquity(1200.5)
	metrics.SetUnrealized(-12.25)
	metrics.SetAvailableCash(800)
	metrics.SetMarginUsed(250)
	metrics.SetMaintenanceMargin(150)
	metrics.SetStateTimestamp(1_700_000_000)
	metrics.SetPositionNotional("CRU6", 42_000)

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_account_equity{account="account-1"} 1200.5`)
	assert.Contains(t, body, `trading_account_unrealized{account="account-1"} -12.25`)
	assert.Contains(t, body, `trading_account_available_cash{account="account-1"} 800`)
	assert.Contains(t, body, `trading_account_margin_used{account="account-1"} 250`)
	assert.Contains(t, body, `trading_account_maintenance_margin{account="account-1"} 150`)
	assert.Contains(t, body, `trading_account_state_timestamp_seconds{account="account-1"} 1.7e+09`)
	assert.Contains(t, body, `trading_position_notional{account="account-1",symbol="CRU6"} 42000`)
}

func TestAccountStateMetrics_ClearConditionalGauges(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	metrics := m.NewAccountStateMetrics("account-1")

	metrics.SetAvailableCash(800)
	metrics.SetMarginUsed(250)
	metrics.SetMaintenanceMargin(150)
	metrics.ClearAvailableCash()
	metrics.ClearMarginUsed()
	metrics.ClearMaintenanceMargin()

	body := getBody(t, m.Handler())
	assert.NotContains(t, body, `trading_account_available_cash{account="account-1"}`)
	assert.NotContains(t, body, `trading_account_margin_used{account="account-1"}`)
	assert.NotContains(t, body, `trading_account_maintenance_margin{account="account-1"}`)
}

func TestAccountStateMetrics_PositionZeroAndIdempotentClear(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	metrics := m.NewAccountStateMetrics("account-1")

	metrics.SetPositionNotional("CRU6", 0)
	metrics.SetPositionNotional("SBER", 10)
	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_position_notional{account="account-1",symbol="CRU6"} 0`)

	metrics.ClearPositionNotional()
	metrics.ClearPositionNotional()
	body = getBody(t, m.Handler())
	assert.NotContains(t, body, `trading_position_notional{account="account-1"`)
}
