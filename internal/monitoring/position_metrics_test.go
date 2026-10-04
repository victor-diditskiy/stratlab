package monitoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPositionMetrics_ValueNormalizationAndZero(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	metrics := m.NewPositionMetrics("account-1")

	metrics.SetPositionSize("robot-long", "CRU6@RTSX", 2)
	metrics.SetPositionSize("robot-short", "SBER@TQBR", -3)
	metrics.SetPositionSize("robot-zero", "GAZP@TQBR", 0)

	body := getBody(t, m.Handler())
	assert.Contains(t, body, `trading_position_size{account="account-1",robot="robot-long",symbol="CRU6"} 2`)
	assert.Contains(t, body, `trading_position_size{account="account-1",robot="robot-short",symbol="SBER"} -3`)
	assert.Contains(t, body, `trading_position_size{account="account-1",robot="robot-zero",symbol="GAZP"} 0`)
}

func TestPositionMetrics_ClearRobotUsesBakedAccount(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	metrics := m.NewPositionMetrics("account-1")
	metrics.SetPositionSize("robot-a", "CRU6", 1)
	metrics.SetPositionSize("robot-a", "SBER", 2)
	metrics.SetPositionSize("robot-b", "CRU6", 3)

	metrics.ClearRobot("robot-a")
	body := getBody(t, m.Handler())
	assert.NotContains(t, body, `robot="robot-a"`)
	assert.Contains(t, body, `trading_position_size{account="account-1",robot="robot-b",symbol="CRU6"} 3`)

	metrics.ClearRobot("robot-a") // повторная очистка безопасна
}
