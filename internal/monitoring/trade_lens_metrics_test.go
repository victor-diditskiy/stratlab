// trade_lens_metrics_test.go — юнит-тесты наблюдаемости трейд-ленты (t-34, task-6.4/треб. 21):
// регистрация коллекторов в /metrics и счёт инкрементов (атрибуция, сходимость, персист).
package monitoring

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTradeLensMetrics_RegisteredAndCounted — коллекторы трейд-ленты регистрируются в /metrics
// и инкременты отражаются в экспозиции.
func TestTradeLensMetrics_RegisteredAndCounted(t *testing.T) {
	m := NewMetrics(nil)
	tl := m.NewTradeLensMetrics()

	tl.TradeAttributed("robot-a", "order_id")
	tl.TradeAttributed("robot-a", "comment")
	tl.TradeRejectedExternal("unknown", 2)
	tl.TradeUnclassified("robot-a", 1.5)
	tl.TradeReplayed()
	tl.TradePersistFail("robot-a")
	tl.TradeVolumeMismatch("robot-a")
	tl.TradePartialEntry("robot-a")
	tl.TradeUnconverged("robot-a")
	tl.TradeQueueDepth("robot-a", "SBER", 3)
	tl.TradeQualityObserve("robot-a", "SBER", 0.05, 0.1, 300, 2)

	body := getBody(t, m.Handler())
	for _, want := range []string{
		`trading_trades_attributed_total{method="order_id",robot="robot-a"} 1`,
		`trading_trades_attributed_total{method="comment",robot="robot-a"} 1`,
		`trading_trades_rejected_external_total{robot="unknown"} 2`,
		`trading_trades_unclassified{robot="robot-a"} 1`,
		`trading_trades_replayed_total 1`,
		`trading_trade_persist_fail_total{robot="robot-a"} 1`,
		`trading_volume_mismatch_total{robot="robot-a"} 1`,
		`trading_partial_entry_total{robot="robot-a"} 1`,
		`trading_positions_partial_entry{robot="robot-a"} 1`,
		`trading_positions_unconverged{robot="robot-a"} 1`,
		`trading_trade_lag_seconds_count{robot="robot-a"} 1`,
		`trading_position_event_queue_depth{robot="robot-a",symbol="SBER"} 3`,
	} {
		assert.Contains(t, body, want)
	}
	require.Contains(t, body, `trading_profit_bucket{robot="robot-a",symbol="SBER",le="+Inf"} 1`, "histogram profit записывает наблюдение")
	require.Contains(t, body, `trading_slippage_entry_bucket{robot="robot-a",symbol="SBER",le="+Inf"} 1`)
	require.Contains(t, body, `trading_slippage_exit_bucket{robot="robot-a",symbol="SBER",le="+Inf"} 1`)
	require.Contains(t, body, `trading_trade_lag_seconds_bucket{robot="robot-a",le="+Inf"} 1`, "histogram лага записывает наблюдение")
}
