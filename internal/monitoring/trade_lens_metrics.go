// trade_lens_metrics.go — наблюдаемость трейд-ленты (t-34, task-6.4, треб. 21, AC-ERR.1/6).
//
// Единый автор агрегатов позиции — трейд-лента (треб. 8/20), поэтому её здоровье и качество исполнения
// — метрики ПРОЦЕССА (PositionBook process-wide). Потребитель — PositionBook через узкий интерфейс
// tradeLensMetrics (shared.go), no-op по умолчанию.
//
// Схема — по нормативу constraints §7 (имена без `_lens_`-инфикса!): качество исполнения
// (trading_slippage_*/trading_profit, {robot,symbol}), атрибуция/классификация (trading_trades_*{robot}),
// сходимость/сверка (trading_volume_mismatch_total/trading_partial_entry_total/trading_positions_*{robot}),
// персист (trading_trade_persist_fail_total{robot}), задержка (trading_trade_lag_seconds), глубина очереди
// позиции (trading_position_event_queue_depth). Здоровье потока сделок — во TradeStreamMetrics.
package monitoring

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
)

// profitBuckets — бакеты для trading_profit (§9/IMPORTANT): profit знакопеременный (short: (entry−exit)·qty)
// и крупный по модулю, поэтому DefBuckets ([0.005..10]) непрезентабелен — отрицательные и >10 утекали в
// +Inf. Симметричный лог-набор вокруг 0 покрывает убыток и прибыль до ±миллиона (для фьючерсных лотов).
var profitBuckets = []float64{
	-1e6, -1e5, -1e4, -1e3, -1e2, -10, -1, 0, 1, 10, 1e2, 1e3, 1e4, 1e5, 1e6,
}

// TradeLensMetrics — метрики трейд-ленты (constraints §7).
type TradeLensMetrics struct {
	accountID string
	// Качество исполнения (per закрытая позиция на пересчёте; треб. 21, {robot,symbol}).
	slippageEntry *prometheus.HistogramVec // trading_slippage_entry
	slippageExit  *prometheus.HistogramVec // trading_slippage_exit
	profit        *prometheus.HistogramVec // trading_profit
	// trading_trade_lag_seconds (transact_at → обработка) — histogram (§7: «аккуратные бакеты гистограммы»),
	// {robot}. Позволяет p95 распределения latencji/backlog'а (dashboard: *_bucket).
	tradeLag *prometheus.HistogramVec

	// Атрибуция/классификация (task-4.1, треб. 21 / п.9 ревью).
	attributed   *prometheus.CounterVec // trading_trades_attributed_total{robot,method} (order_id|comment)
	rejectedExt  *prometheus.CounterVec // trading_trades_rejected_external_total{robot}
	unclassified *prometheus.GaugeVec   // trading_trades_unclassified{robot} (gauge, §7)
	replayed     prometheus.Counter     // trading_trades_replayed_total (дубль trade_id; без robot-лейбла, §7)

	// Персист (AC-ERR.1) и сходимость/сверка (AC-ERR.6, треб. 19).
	persistFail           *prometheus.CounterVec // trading_trade_persist_fail_total{robot}
	volumeMismatch        *prometheus.CounterVec // trading_volume_mismatch_total{robot}
	partialEntrySpeed     *prometheus.CounterVec // trading_partial_entry_total{robot} (скорость, WARN)
	positionsPartialEntry *prometheus.GaugeVec   // trading_positions_partial_entry{robot} (состояние, §7)
	unconverged           *prometheus.GaugeVec   // trading_positions_unconverged{robot} (не сходится после recovery)

	// Глубина FIFO-очереди позиции (AC-ERR.5, §7 {robot,symbol}).
	queueDepth *prometheus.GaugeVec // trading_position_event_queue_depth

	// partialPrev/partialMu — (§9/MINOR) предыдущее состояние частичности per-робот для корректной семантики
	// «переход в true» счётчика-скорости trading_partial_entry_total: повторные пересчёты одной и той же
	// частично открытой позиции (догоны) НЕ должны инкрементировать счётчик каждый раз.
	partialPrev map[string]bool
	partialMu   sync.Mutex
}

// NewTradeLensMetrics создаёт коллекторы трейд-ленты в общий реестр /metrics.
func (m *Metrics) NewTradeLensMetrics(accountID string) *TradeLensMetrics {
	t := &TradeLensMetrics{
		accountID: accountID,
		slippageEntry: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_slippage_entry",
			Help:    "Absolute entry slippage |entry_fill - signal_entry| per closed position",
			Buckets: prometheus.DefBuckets,
		}, []string{"account", "robot", "symbol"}),
		slippageExit: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_slippage_exit",
			Help:    "Absolute exit slippage |exit_fill - signal_exit| per closed position",
			Buckets: prometheus.DefBuckets,
		}, []string{"account", "robot", "symbol"}),
		profit: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_profit",
			Help:    "Position profit (without commissions) per closed position",
			Buckets: profitBuckets, // знакопеременные/крупные значения (short) — см. profitBuckets (§9)
		}, []string{"account", "robot", "symbol"}),
		tradeLag: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_trade_lag_seconds",
			Help:    "Seconds between broker transact_at and trade-lens processing (per robot; latency/backlog)",
			Buckets: prometheus.DefBuckets,
		}, []string{"account", "robot"}),
		attributed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_trades_attributed_total",
			Help: "Number of account trades attributed to a position by method (order_id|comment)",
		}, []string{"account", "robot", "method"}),
		rejectedExt: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_trades_rejected_external_total",
			Help: "Number of account trades ignored as external/not attributable (robot unknown)",
		}, []string{"account", "robot"}),
		unclassified: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_trades_unclassified",
			Help: "Gauge: saved trades not yet classified as entry/exit by order_id (lazy classification; level)",
		}, []string{"account", "robot"}),
		replayed: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trading_trades_replayed_total",
			Help: "Number of duplicate trade events ignored by trade_id (replay/dedup)",
		}),
		persistFail: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_trade_persist_fail_total",
			Help: "Number of critical trade persistence failures (AC-ERR.1)",
		}, []string{"account", "robot"}),
		volumeMismatch: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_volume_mismatch_total",
			Help: "Number of entry/exit volume mismatches detected after convergence (AC-ERR.6)",
		}, []string{"account", "robot"}),
		partialEntrySpeed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_partial_entry_total",
			Help: "Number of positions with partially-filled entry (WARN, not escalation; speed)",
		}, []string{"account", "robot"}),
		positionsPartialEntry: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_positions_partial_entry",
			Help: "Per-robot level of positions with partially-filled entry (state; WARN)",
		}, []string{"account", "robot"}),
		unconverged: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_positions_unconverged",
			Help: "Per-robot level of positions not converged afer recovery (readiness input)",
		}, []string{"account", "robot"}),
		queueDepth: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_position_event_queue_depth",
			Help: "Current depth of the per-position FIFO queue serializing the two lenses (AC-ERR.5)",
		}, []string{"account", "robot", "symbol"}),
		partialPrev: make(map[string]bool),
	}
	m.reg.MustRegister(
		t.slippageEntry, t.slippageExit, t.profit, t.tradeLag,
		t.attributed, t.rejectedExt, t.unclassified, t.replayed,
		t.persistFail, t.volumeMismatch, t.partialEntrySpeed, t.positionsPartialEntry, t.unconverged,
		t.queueDepth,
	)
	return t
}

// TradeAttributed — инкремент атрибуции трейда по методу (order_id|comment).
func (t *TradeLensMetrics) TradeAttributed(robotID, method string) {
	t.attributed.WithLabelValues(t.accountID, robotID, method).Inc()
}

// TradeRejectedExternal — сторонний/нерезолвимый трейд счёта (игнорирован).
func (t *TradeLensMetrics) TradeRejectedExternal(robotID string, n int64) {
	t.rejectedExt.WithLabelValues(t.accountID, robotID).Add(float64(n))
}

// TradeUnclassified — текущее ЧИСЛО неклассифицированных сохранённых трейдов (t-34/8.4/§9): gauge Set на
// пересчёте позиции (не монотонный Inc). Уровень отражает объём неатрибуцированной части, а не факт присутствия.
func (t *TradeLensMetrics) TradeUnclassified(robotID string, count int) {
	t.unclassified.WithLabelValues(t.accountID, robotID).Set(float64(count))
}

// TradeReplayed — дубль трейда по trade_id (реплей/дедуп AC-EDGE.10).
func (t *TradeLensMetrics) TradeReplayed() {
	t.replayed.Inc()
}

// TradePersistFail — фатальный сбой персиста трейда (AC-ERR.1).
func (t *TradeLensMetrics) TradePersistFail(robotID string) {
	t.persistFail.WithLabelValues(t.accountID, robotID).Inc()
}

// TradeVolumeMismatch — рассинхрон объёмов после сходимости (AC-ERR.6, треб. 19).
func (t *TradeLensMetrics) TradeVolumeMismatch(robotID string) {
	t.volumeMismatch.WithLabelValues(t.accountID, robotID).Inc()
}

// TradePartialEntrySet — Set-состояние частичного открытия (t-34/8.4): gauge 1/0 (level, §7).
// Скорость (counter trading_partial_entry_total) считаем ТОЛЬКО на ПЕРЕХОД в true (частота событий), а не на
// каждый повторный пересчёт одной частично открытой позиции (догоны) — семантика «что произошло событие» (§9).
func (t *TradeLensMetrics) TradePartialEntrySet(robotID string, partial bool) {
	t.partialMu.Lock()
	prev := t.partialPrev[robotID]
	if partial && !prev {
		t.partialEntrySpeed.WithLabelValues(t.accountID, robotID).Inc()
	}
	t.partialPrev[robotID] = partial
	t.partialMu.Unlock()
	t.positionsPartialEntry.WithLabelValues(t.accountID, robotID).Set(boolFloat(partial))
}

// TradeUnconvergedSet — Set-состояние «закрытая позиция не сведена и после recovery» (t-34/8.4):
// gauge 1 на эскалацию рассинхрона, 0 при сходимости (readiness input).
func (t *TradeLensMetrics) TradeUnconvergedSet(robotID string, unconverged bool) {
	t.unconverged.WithLabelValues(t.accountID, robotID).Set(boolFloat(unconverged))
}

// TradeLagObserve — задержка «исполнение − сигнал» на применяющем пути (t-34/8.5, §7): histogram
// распределения латентности/backlog в момент прихода трейда (перенос из TradeQualityObserve, 8.5).
func (t *TradeLensMetrics) TradeLagObserve(robotID string, seconds float64) {
	if seconds >= 0 {
		t.tradeLag.WithLabelValues(t.accountID, robotID).Observe(seconds)
	}
}

// TradeQualityObserve — качество исполнения закрытой позиции на пересчёте: slippage (неотрицательные),
// profit без комиссий. Задержка (trading_trade_lag_seconds) НЕ здесь — перенесена в TradeLagObserve (8.5).
func (t *TradeLensMetrics) TradeQualityObserve(robotID, symbol string, slippageEntry, slippageExit, profit float64) {
	if slippageEntry >= 0 {
		t.slippageEntry.WithLabelValues(t.accountID, robotID, symbol).Observe(slippageEntry)
	}
	if slippageExit >= 0 {
		t.slippageExit.WithLabelValues(t.accountID, robotID, symbol).Observe(slippageExit)
	}
	t.profit.WithLabelValues(t.accountID, robotID, symbol).Observe(profit)
}

// TradeQueueDepth — текущая глубина FIFO-очереди позиции (AC-ERR.5, §7).
func (t *TradeLensMetrics) TradeQueueDepth(robotID, symbol string, depth int) {
	t.queueDepth.WithLabelValues(t.accountID, robotID, symbol).Set(float64(depth))
}

// setGauge выставляет gauge в 1 (истина) / 0 (ложь).
func setGauge(g prometheus.Gauge, on bool) {
	g.Set(boolFloat(on))
}

// boolFloat возвращает 1 для истины, 0 для лжи.
func boolFloat(on bool) float64 {
	if on {
		return 1
	}
	return 0
}
