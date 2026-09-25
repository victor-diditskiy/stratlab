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
	"github.com/prometheus/client_golang/prometheus"
)

// TradeLensMetrics — метрики трейд-ленты (constraints §7).
type TradeLensMetrics struct {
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
	persistFail          *prometheus.CounterVec // trading_trade_persist_fail_total{robot}
	volumeMismatch       *prometheus.CounterVec // trading_volume_mismatch_total{robot}
	partialEntrySpeed    *prometheus.CounterVec // trading_partial_entry_total{robot} (скорость, WARN)
	positionsPartialEntry *prometheus.GaugeVec  // trading_positions_partial_entry{robot} (состояние, §7)
	unconverged          *prometheus.GaugeVec   // trading_positions_unconverged{robot} (не сходится после recovery)

	// Глубина FIFO-очереди позиции (AC-ERR.5, §7 {robot,symbol}).
	queueDepth *prometheus.GaugeVec // trading_position_event_queue_depth
}

// NewTradeLensMetrics создаёт коллекторы трейд-ленты в общий реестр /metrics.
func (m *Metrics) NewTradeLensMetrics() *TradeLensMetrics {
	t := &TradeLensMetrics{
		slippageEntry: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_slippage_entry",
			Help:    "Absolute entry slippage |entry_fill - signal_entry| per closed position",
			Buckets: prometheus.DefBuckets,
		}, []string{"robot", "symbol"}),
		slippageExit: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_slippage_exit",
			Help:    "Absolute exit slippage |exit_fill - signal_exit| per closed position",
			Buckets: prometheus.DefBuckets,
		}, []string{"robot", "symbol"}),
		profit: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_profit",
			Help:    "Position profit (without commissions) per closed position",
			Buckets: prometheus.DefBuckets,
		}, []string{"robot", "symbol"}),
		tradeLag: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "trading_trade_lag_seconds",
			Help:    "Seconds between broker transact_at and trade-lens processing (per robot; latency/backlog)",
			Buckets: prometheus.DefBuckets,
		}, []string{"robot"}),
		attributed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_trades_attributed_total",
			Help: "Number of account trades attributed to a position by method (order_id|comment)",
		}, []string{"robot", "method"}),
		rejectedExt: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_trades_rejected_external_total",
			Help: "Number of account trades ignored as external/not attributable (robot unknown)",
		}, []string{"robot"}),
		unclassified: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_trades_unclassified",
			Help: "Gauge: saved trades not yet classified as entry/exit by order_id (lazy classification; level)",
		}, []string{"robot"}),
		replayed: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "trading_trades_replayed_total",
			Help: "Number of duplicate trade events ignored by trade_id (replay/dedup)",
		}),
		persistFail: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_trade_persist_fail_total",
			Help: "Number of critical trade persistence failures (AC-ERR.1)",
		}, []string{"robot"}),
		volumeMismatch: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_volume_mismatch_total",
			Help: "Number of entry/exit volume mismatches detected after convergence (AC-ERR.6)",
		}, []string{"robot"}),
		partialEntrySpeed: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_partial_entry_total",
			Help: "Number of positions with partially-filled entry (WARN, not escalation; speed)",
		}, []string{"robot"}),
		positionsPartialEntry: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_positions_partial_entry",
			Help: "Per-robot level of positions with partially-filled entry (state; WARN)",
		}, []string{"robot"}),
		unconverged: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_positions_unconverged",
			Help: "Per-robot level of positions not converged afer recovery (readiness input)",
		}, []string{"robot"}),
		queueDepth: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_position_event_queue_depth",
			Help: "Current depth of the per-position FIFO queue serializing the two lenses (AC-ERR.5)",
		}, []string{"robot", "symbol"}),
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
	t.attributed.WithLabelValues(robotID, method).Inc()
}

// TradeRejectedExternal — сторонний/нерезолвимый трейд счёта (игнорирован).
func (t *TradeLensMetrics) TradeRejectedExternal(robotID string, n int64) {
	t.rejectedExt.WithLabelValues(robotID).Add(float64(n))
}

// TradeUnclassified — неклассифицированный сохранённый трейд (объём в магнитуде лота).
// Gauge-уровень (§7): lazy-классификация не хранит состояние → фиксируем уровень нарастающего счётчика
// событий (монотонный stand-in до grace-персистентного состояния из T-38/T-39). volume — для справки/лога.
func (t *TradeLensMetrics) TradeUnclassified(robotID string, volume float64) {
	t.unclassified.WithLabelValues(robotID).Inc()
}

// TradeReplayed — дубль трейда по trade_id (реплей/дедуп AC-EDGE.10).
func (t *TradeLensMetrics) TradeReplayed() {
	t.replayed.Inc()
}

// TradePersistFail — фатальный сбой персиста трейда (AC-ERR.1).
func (t *TradeLensMetrics) TradePersistFail(robotID string) {
	t.persistFail.WithLabelValues(robotID).Inc()
}

// TradeVolumeMismatch — рассинхрон объёмов после сходимости (AC-ERR.6, треб. 19).
func (t *TradeLensMetrics) TradeVolumeMismatch(robotID string) {
	t.volumeMismatch.WithLabelValues(robotID).Inc()
}

// TradePartialEntry — частичное открытие (WARN, не эскалация): счётчик-скорость и уровень-состояние (§7).
func (t *TradeLensMetrics) TradePartialEntry(robotID string) {
	t.partialEntrySpeed.WithLabelValues(robotID).Inc()
	t.positionsPartialEntry.WithLabelValues(robotID).Inc() // уровень ≈ числу таких событий (grace-состояние — T-38/T-39)
}

// TradeUnconverged — закрытая позиция не сведена и после recovery (gauge-уровень, readiness input).
func (t *TradeLensMetrics) TradeUnconverged(robotID string) {
	t.unconverged.WithLabelValues(robotID).Inc()
}

// TradeQualityObserve — качество исполнения закрытой позиции на пересчёте: slippage (неотрицательные),
// profit без комиссий и задержка трейда (лаг последнего применённого).
func (t *TradeLensMetrics) TradeQualityObserve(robotID, symbol string, slippageEntry, slippageExit, profit, lagSeconds float64) {
	if slippageEntry >= 0 {
		t.slippageEntry.WithLabelValues(robotID, symbol).Observe(slippageEntry)
	}
	if slippageExit >= 0 {
		t.slippageExit.WithLabelValues(robotID, symbol).Observe(slippageExit)
	}
	t.profit.WithLabelValues(robotID, symbol).Observe(profit)
	if lagSeconds >= 0 {
		t.tradeLag.WithLabelValues(robotID).Observe(lagSeconds) // histogram: распределение лага (§7)
	}
}

// TradeQueueDepth — текущая глубина FIFO-очереди позиции (AC-ERR.5, §7).
func (t *TradeLensMetrics) TradeQueueDepth(robotID, symbol string, depth int) {
	t.queueDepth.WithLabelValues(robotID, symbol).Set(float64(depth))
}
