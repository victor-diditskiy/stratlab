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
	m := NewMetrics(nil, nil, "account-1")
	tl := m.NewTradeLensMetrics("account-1")

	tl.TradeAttributed("robot-a", "order_id")
	tl.TradeAttributed("robot-a", "comment")
	tl.TradeRejectedExternal("unknown", 2)
	// (8.4/§9): unclassified — текущее ЧИСЛО (Set на пересчёте, не bool/Inc).
	tl.TradeUnclassified("robot-a", 2)
	tl.TradeReplayed()
	tl.TradePersistFail("robot-a")
	tl.TradeVolumeMismatch("robot-a")
	// (§9): partial — только ПЕРЕХОД в true инкрементирует счётчик-скорость.
	tl.TradePartialEntrySet("robot-a", true)
	tl.TradeUnconvergedSet("robot-a", true)
	tl.TradeQueueDepth("robot-a", "SBER", 3)
	// (8.5): lag наблюдается отдельно на применяющем пути (TradeLagObserve), в TradeQualityObserve — нет.
	tl.TradeLagObserve("robot-a", 2)
	tl.TradeQualityObserve("robot-a", "SBER", 0.05, 0.1, 300)

	body := getBody(t, m.Handler())
	for _, want := range []string{
		`trading_trades_attributed_total{account="account-1",method="order_id",robot="robot-a"} 1`,
		`trading_trades_attributed_total{account="account-1",method="comment",robot="robot-a"} 1`,
		`trading_trades_rejected_external_total{account="account-1",robot="unknown"} 2`,
		`trading_trades_unclassified{account="account-1",robot="robot-a"} 2`,
		`trading_trades_replayed_total 1`,
		`trading_trade_persist_fail_total{account="account-1",robot="robot-a"} 1`,
		`trading_volume_mismatch_total{account="account-1",robot="robot-a"} 1`,
		`trading_partial_entry_total{account="account-1",robot="robot-a"} 1`,
		`trading_positions_partial_entry{account="account-1",robot="robot-a"} 1`,
		`trading_positions_unconverged{account="account-1",robot="robot-a"} 1`,
		`trading_trade_lag_seconds_count{account="account-1",robot="robot-a"} 1`,
		`trading_position_event_queue_depth{account="account-1",robot="robot-a",symbol="SBER"} 3`,
	} {
		assert.Contains(t, body, want)
	}
	// (IMPORTANT §9): кастомные бакеты profit — профiт 300 попадает в le="1e+03" (не теряется в +Inf сразу).
	require.Contains(t, body, `trading_profit_bucket{account="account-1",robot="robot-a",symbol="SBER",le="1000"} 1`, "histogram profit с кастомными бакетами")
	require.Contains(t, body, `trading_profit_bucket{account="account-1",robot="robot-a",symbol="SBER",le="+Inf"} 1`, "histogram profit записывает наблюдение")
	require.Contains(t, body, `trading_slippage_entry_bucket{account="account-1",robot="robot-a",symbol="SBER",le="+Inf"} 1`)
	require.Contains(t, body, `trading_slippage_exit_bucket{account="account-1",robot="robot-a",symbol="SBER",le="+Inf"} 1`)
	require.Contains(t, body, `trading_trade_lag_seconds_bucket{account="account-1",robot="robot-a",le="+Inf"} 1`, "histogram лага записывает наблюдение")
}

// TestTradeLensMetrics_GaugeSetState — Set-семантика состояний (8.4/§9): сходимость сбрасывает уровневые
// gauge в 0 (падение уровня), а не накапливается как счётчик.
func TestTradeLensMetrics_GaugeSetState(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	tl := m.NewTradeLensMetrics("account-1")

	tl.TradeUnclassified("robot-a", 3)
	tl.TradePartialEntrySet("robot-a", true)
	tl.TradeUnconvergedSet("robot-a", true)
	body := getBody(t, m.Handler())
	require.Contains(t, body, `trading_trades_unclassified{account="account-1",robot="robot-a"} 3`)
	require.Contains(t, body, `trading_positions_partial_entry{account="account-1",robot="robot-a"} 1`)
	require.Contains(t, body, `trading_positions_unconverged{account="account-1",robot="robot-a"} 1`)

	// Сходимость → возврат уровней в 0 (gauge SET, не монотонный рост).
	tl.TradeUnclassified("robot-a", 0)
	tl.TradePartialEntrySet("robot-a", false)
	tl.TradeUnconvergedSet("robot-a", false)
	body2 := getBody(t, m.Handler())
	require.Contains(t, body2, `trading_trades_unclassified{account="account-1",robot="robot-a"} 0`)
	require.Contains(t, body2, `trading_positions_partial_entry{account="account-1",robot="robot-a"} 0`)
	require.Contains(t, body2, `trading_positions_unconverged{account="account-1",robot="robot-a"} 0`)
}

// TestTradeLensMetrics_PartialTransition — счётчик-скорость trading_partial_entry_total считается ТОЛЬКО на
// ПЕРЕХОД в true (§9): повторные пересчёты уже-частичной позиции (догоны) НЕ инкрементируют его повторно.
func TestTradeLensMetrics_PartialTransition(t *testing.T) {
	m := NewMetrics(nil, nil, "account-1")
	tl := m.NewTradeLensMetrics("account-1")

	// false→true: первый переход — событие.
	tl.TradePartialEntrySet("robot-a", true)
	// повторный true (догон той же частичной позиции) — НЕ новое событие.
	tl.TradePartialEntrySet("robot-a", true)
	// true→false (сходимость) + false→true (НОВАЯ частичная позиция) — второе событие.
	tl.TradePartialEntrySet("robot-a", false)
	tl.TradePartialEntrySet("robot-a", true)

	body := getBody(t, m.Handler())
	require.Contains(t, body, `trading_partial_entry_total{account="account-1",robot="robot-a"} 2`, "счётчик-скорость = число переходов в true (2)")
	require.Contains(t, body, `trading_positions_partial_entry{account="account-1",robot="robot-a"} 1`, "уровень-состояние — текущее (1)")
}
