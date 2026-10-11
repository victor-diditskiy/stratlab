// raw_intake.go — наблюдаемость raw intake / attribution / quarantine (t-53, phase-4 task-4.1;
// REQ-009/010/016, CON-008/009, AC-OBS-001/002, VAL-OBS). Два уровня по образцу домена robot-metrics:
//
//  1. Состояние (gauge из БД): trading_raw_quarantine_facts / trading_raw_quarantine_age_seconds —
//     число unresolved/conflict-фактов счёта и возраст старейшего (от неизменного first_received_at,
//     REQ-009). Обновляются pull'ом из store при чтении отчёта (QuarantineReport) или явным
//     RefreshQuarantine — по образцу Collect() DB-коллекторов Metrics.
//  2. События (counter in-memory): исходы durable intake (stored/replay/conflict/…), переходы
//     attribution (attributed/no_evidence/conflict/…), исходы late apply (ok/error/unknown, REQ-016)
//     и external disposition (applied/replay/conflict_recorded/rejected/…). Инкременты поступают от
//     raw_intake/attribution через узкие consumer-интерфейсы (по образцу metricsRecorder — без
//     импорта monitoring в этих пакетах).
//
// Label-дисциплина (CON-008, OBS-REQ-001, AC-OBS-001): все метрики account-scoped, account — первый
// динамический label; допустимые динамические labels — ТОЛЬКО bounded-категории {account, status,
// source_kind, outcome}. Broker/order/trade/transaction IDs и generation_id в labels ЗАПРЕЩЕНЫ
// (высококардинальные); broker IDs допустимы только в логах (REQ-016). Полный raw payload нигде не
// экспонируется. Реестр source passes (REQ-019) доступен отчёту оператора (правка F-008 SPEC-004).
package monitoring

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// RawQuarantineTradeReader — узкий интерфейс raw trade ledger для pull-gauge quarantine и отчёта
// (потребитель — monitoring; реализация — *store.RawTradeStore; тесты — фейки).
type RawQuarantineTradeReader interface {
	QuarantineSummary(ctx context.Context, accountID string) ([]store.RawQuarantineStatus, error)
	GetRawTradesByAccount(ctx context.Context, accountID string, filter store.RawTradeFilter) ([]*store.RawTrade, error)
	GetAttributionHistory(ctx context.Context, accountID, brokerTradeID string) ([]*store.RawAttributionTransition, error)
}

// RawSourcePassReader — узкий интерфейс durable реестра source passes для отчёта оператора
// (REQ-019; реализация — *store.RawSourcePassStore).
type RawSourcePassReader interface {
	GetSourcePassesByAccount(ctx context.Context, accountID string, limit int) ([]*store.RawSourcePass, error)
}

// Ограничения отчёта: детализация фактов/проходов bounded (агрегат — из gauge/summary), чтобы отчёт
// оставался диагностическим срезом, а не выгрузкой всего ledger.
const (
	quarantineReportFactLimit  = 50
	quarantineReportPassLimit  = 50
	quarantineReportCauseLimit = 500 // ограничение длины причины conflict из evidence (CON-008: без лишних payloads)
)

// RawIntakeMetrics — счётчики исходов raw intake/attribution и pull-gauge quarantine счёта.
// Один объект на процесс (создаётся в DI через Metrics.NewRawIntakeMetrics; повторный вызов
// зарегистрирует дубли коллекторов). Реализует узкие интерфейсы raw_intake.IntakeMetrics,
// attribution.ResolverMetrics и attribution.DispositionMetrics.
type RawIntakeMetrics struct {
	collectMu    sync.Mutex
	collectionUp *prometheus.GaugeVec
	accountID    string
	trades       RawQuarantineTradeReader
	passes       RawSourcePassReader

	// quarantine-состояние (gauge из БД, pull): число фактов по статусу и возраст (сек) старейшего
	// факта статуса от first_received_at (REQ-009/010). status ∈ {unresolved, conflict}.
	quarantineFacts *prometheus.GaugeVec // trading_raw_quarantine_facts{account,status}
	quarantineAge   *prometheus.GaugeVec // trading_raw_quarantine_age_seconds{account,status}

	// исходы durable intake (REQ-002/IDENTITY-REQ-009) по source_kind прохода (REQ-017):
	// outcome ∈ {stored, replay, conflict, owner_mismatch, rejected, normalize_failed, store_error}.
	intakeOutcomes *prometheus.CounterVec // trading_raw_intake_total{account,source_kind,outcome}

	// переходы attribution (REQ-004, late resolver):
	// outcome ∈ {attributed, attributed_apply_failed, no_evidence, conflict, already_attributed,
	// already_conflict, error}.
	attrOutcomes *prometheus.CounterVec // trading_raw_attribution_total{account,outcome}

	// исходы позднего T-34 apply после durable attribution (REQ-016/AC-OBS-002):
	// outcome ∈ {ok, error, unknown} — unknown: timeout/cancellation оставил результат неизвестным.
	lateApply *prometheus.CounterVec // trading_raw_late_apply_total{account,outcome}

	// исходы external disposition (REQ-011/CON-010):
	// outcome ∈ {applied, replay, conflict_recorded, rejected, disposition_conflict}.
	dispositions *prometheus.CounterVec // trading_raw_disposition_total{account,outcome}
}

// NewRawIntakeMetrics создаёт и регистрирует метрики raw intake/attribution/quarantine в общий
// реестр /metrics. Гарантия «один объект на процесс» — как у NewTradingRecorder (дубли → panic):
// вызывается один раз в DI. trades/passes — источники pull-данных gauge и отчёта; nil допустим
// (gauge не обновляется, отчёт недоступен — юнит-сценарии).
func (m *Metrics) NewRawIntakeMetrics(accountID string, trades RawQuarantineTradeReader, passes RawSourcePassReader) *RawIntakeMetrics {
	r := &RawIntakeMetrics{
		accountID:    accountID,
		collectionUp: prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "trading_raw_quarantine_collection_up", Help: "1 if raw quarantine collection succeeded"}, []string{"account"}),
		trades:       trades,
		passes:       passes,
		quarantineFacts: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_raw_quarantine_facts",
			Help: "Number of raw trade facts in quarantine by attribution status (unresolved/conflict)",
		}, []string{"account", "status"}),
		quarantineAge: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "trading_raw_quarantine_age_seconds",
			Help: "Age in seconds of the oldest raw trade fact in quarantine, counted from the immutable first durable intake (REQ-009)",
		}, []string{"account", "status"}),
		intakeOutcomes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_raw_intake_total",
			Help: "Durable raw intake outcomes by source pass kind (REQ-002, REQ-017)",
		}, []string{"account", "source_kind", "outcome"}),
		attrOutcomes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_raw_attribution_total",
			Help: "Late attribution transition outcomes (REQ-004, REQ-015)",
		}, []string{"account", "outcome"}),
		lateApply: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_raw_late_apply_total",
			Help: "Late T-34 apply outcomes after durable attribution, incl. unknown (REQ-016, AC-OBS-002)",
		}, []string{"account", "outcome"}),
		dispositions: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "trading_raw_disposition_total",
			Help: "External disposition outcomes (REQ-011, CON-010)",
		}, []string{"account", "outcome"}),
	}
	m.reg.MustRegister(
		r,
		r.intakeOutcomes, r.attrOutcomes, r.lateApply, r.dispositions,
	)
	// Пустые quarantine-серии: до первого pull'а экспонируется явный 0 (а не отсутствие ряда).
	r.quarantineFacts.WithLabelValues(accountID, string(store.RawAttributionUnresolved)).Set(0)
	r.quarantineFacts.WithLabelValues(accountID, string(store.RawAttributionConflict)).Set(0)
	r.quarantineAge.WithLabelValues(accountID, string(store.RawAttributionUnresolved)).Set(0)
	r.quarantineAge.WithLabelValues(accountID, string(store.RawAttributionConflict)).Set(0)
	return r
}

// Describe регистрирует только bounded account/status labels состояния quarantine.
func (r *RawIntakeMetrics) Describe(ch chan<- *prometheus.Desc) {
	r.quarantineFacts.Describe(ch)
	r.quarantineAge.Describe(ch)
	r.collectionUp.Describe(ch)
}

// Collect обновляет quarantine на каждом scrape; ошибка видна отдельно от последнего снимка.
func (r *RawIntakeMetrics) Collect(ch chan<- prometheus.Metric) {
	r.collectMu.Lock()
	defer r.collectMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	up := 1.0
	if err := r.RefreshQuarantine(ctx, time.Now().UTC()); err != nil {
		up = 0
	}
	r.collectionUp.WithLabelValues(r.accountID).Set(up)
	r.quarantineFacts.Collect(ch)
	r.quarantineAge.Collect(ch)
	r.collectionUp.Collect(ch)
}

// RawIntakeOutcome инкрементирует trading_raw_intake_total{account,source_kind,outcome}
// (реализация raw_intake.IntakeMetrics). sourceKind/outcome — bounded-категории; broker IDs
// передавать сюда запрещено (CON-008).
func (r *RawIntakeMetrics) RawIntakeOutcome(sourceKind store.RawSourceKind, outcome string) {
	r.intakeOutcomes.WithLabelValues(r.accountID, string(sourceKind), outcome).Inc()
}

// RawAttributionOutcome инкрементирует trading_raw_attribution_total{account,outcome}
// (реализация attribution.ResolverMetrics).
func (r *RawIntakeMetrics) RawAttributionOutcome(outcome string) {
	r.attrOutcomes.WithLabelValues(r.accountID, outcome).Inc()
}

// RawLateApplyOutcome инкрементирует trading_raw_late_apply_total{account,outcome}
// (реализация attribution.ResolverMetrics; REQ-016).
func (r *RawIntakeMetrics) RawLateApplyOutcome(outcome string) {
	r.lateApply.WithLabelValues(r.accountID, outcome).Inc()
}

// RawDispositionOutcome инкрементирует trading_raw_disposition_total{account,outcome}
// (реализация attribution.DispositionMetrics).
func (r *RawIntakeMetrics) RawDispositionOutcome(outcome string) {
	r.dispositions.WithLabelValues(r.accountID, outcome).Inc()
}

// RefreshQuarantine перечитывает агрегат quarantine из store и обновляет pull-gauge (по образцу
// Collect DB-коллекторов: публикуется только полностью собранный снимок; при ошибке последние
// успешные значения сохраняются — «застывший ноль» не выставляется). Вызывается при чтении отчёта
// (pull on read) и доступен для периодического сбора.
func (r *RawIntakeMetrics) RefreshQuarantine(ctx context.Context, now time.Time) error {
	if r.trades == nil {
		return errors.New("raw quarantine reader is not configured")
	}
	summary, err := r.trades.QuarantineSummary(ctx, r.accountID)
	if err != nil {
		return errors.Wrap(err, "read raw trade quarantine summary")
	}
	byStatus := map[store.RawAttributionStatus]store.RawQuarantineStatus{}
	for _, s := range summary {
		byStatus[s.Status] = s
	}
	// Полный снимок по обоим quarantine-статусам: отсутствие строки = 0 фактов.
	for _, status := range []store.RawAttributionStatus{store.RawAttributionUnresolved, store.RawAttributionConflict} {
		agg := byStatus[status]
		r.quarantineFacts.WithLabelValues(r.accountID, string(status)).Set(float64(agg.Count))
		age := 0.0
		if agg.OldestFirstReceivedAt != nil {
			age = now.Sub(*agg.OldestFirstReceivedAt).Seconds()
			if age < 0 {
				age = 0
			}
		}
		r.quarantineAge.WithLabelValues(r.accountID, string(status)).Set(age)
	}
	return nil
}

// RawQuarantineFact — детализация quarantine-факта отчёта (REQ-010): статус, возраст от первого
// durable intake, причина отсутствия robot apply и provenance источника. Broker trade ID включён
// для correlation оператора — в МЕТРИКАХ он запрещён (CON-008), в отчёте допустим (REQ-016).
type RawQuarantineFact struct {
	BrokerTradeID string
	Symbol        string
	Side          string
	Status        store.RawAttributionStatus
	AgeSeconds    float64
	Overdue       bool
	SourceKind    store.RawSourceKind
	// HasGeneration — false означает отсутствующий provenance (legacy, REQ-020): факт не доказывает
	// live/catch-up/replay coverage.
	HasGeneration bool
	// Cause — причина нахождения в quarantine: unresolved — «нет достаточного evidence» (REQ-012),
	// conflict — ConflictReason последней истории переходов (AC-EDGE-002).
	Cause string
}

// RawQuarantineSourcePass — запись реестра source passes в отчёте (REQ-019, VAL-OBS).
type RawQuarantineSourcePass struct {
	ID            int64
	SourceKind    store.RawSourceKind
	HasGeneration bool
	StartedAt     time.Time
	FinishedAt    time.Time // нулевое — проход ещё running
	Outcome       store.RawPassOutcome
}

// RawQuarantineReport — отчёт оператора о состоянии quarantine счёта (AC-OBS-001): агрегат статусов
// и возрастов, bounded-детализация фактов с причинами и последние проходы источников (REQ-019).
type RawQuarantineReport struct {
	AlertThresholdSeconds float64
	Overdue               bool
	AccountID             string
	GeneratedAt           time.Time
	Unresolved            int64
	Conflict              int64
	// OldestUnresolvedAgeSeconds / OldestConflictAgeSeconds — возраст старейшего факта статуса
	// (0 — фактов статуса нет).
	OldestUnresolvedAgeSeconds float64
	OldestConflictAgeSeconds   float64
	Facts                      []RawQuarantineFact
	SourcePasses               []RawQuarantineSourcePass
}

// QuarantineReport собирает отчёт о состоянии quarantine счёта (REQ-009/010, AC-OBS-001) и попутно
// обновляет pull-gauge (gauge обновляется при чтении отчёта — collector-подход репозитория). Причина
// conflict-факта берётся из последней записи истории переходов (ConflictReason evidence, AC-EDGE-002).
func (r *RawIntakeMetrics) QuarantineReport(ctx context.Context, accountID string) (*RawQuarantineReport, error) {
	return r.QuarantineReportWithThreshold(ctx, accountID, 15*time.Minute)
}

// QuarantineReportWithThreshold настраивает только overdue indication, не attribution status.
func (r *RawIntakeMetrics) QuarantineReportWithThreshold(ctx context.Context, accountID string, threshold time.Duration) (*RawQuarantineReport, error) {
	return r.quarantineReportAt(ctx, accountID, threshold, time.Now().UTC())
}

func (r *RawIntakeMetrics) quarantineReportAt(ctx context.Context, accountID string, threshold time.Duration, now time.Time) (*RawQuarantineReport, error) {
	if threshold <= 0 {
		return nil, errors.New("quarantine alert threshold must be positive")
	}
	if r.trades == nil {
		return nil, errors.New("raw quarantine reader is not configured")
	}
	// Pull on read: gauge отражает состояние на момент отчёта (AC-OBS-001).
	if err := r.RefreshQuarantine(ctx, now); err != nil {
		return nil, err
	}

	report := &RawQuarantineReport{AccountID: accountID, GeneratedAt: now, AlertThresholdSeconds: threshold.Seconds()}
	summary, err := r.trades.QuarantineSummary(ctx, accountID)
	if err != nil {
		return nil, errors.Wrap(err, "read raw trade quarantine summary for report")
	}
	for _, s := range summary {
		age := 0.0
		if s.OldestFirstReceivedAt != nil {
			age = max(0, now.Sub(*s.OldestFirstReceivedAt).Seconds())
		}
		if s.Count > 0 && age > threshold.Seconds() {
			report.Overdue = true
		}
		switch s.Status {
		case store.RawAttributionUnresolved:
			report.Unresolved = s.Count
			report.OldestUnresolvedAgeSeconds = age
		case store.RawAttributionConflict:
			report.Conflict = s.Count
			report.OldestConflictAgeSeconds = age
		}
	}

	for _, status := range []store.RawAttributionStatus{store.RawAttributionUnresolved, store.RawAttributionConflict} {
		facts, err := r.trades.GetRawTradesByAccount(ctx, accountID, store.RawTradeFilter{AttributionStatus: &status, Limit: quarantineReportFactLimit})
		if err != nil {
			return nil, errors.Wrapf(err, "read quarantine facts (%s) for report", status)
		}
		for _, fact := range facts {
			if fact == nil {
				continue
			}
			item := RawQuarantineFact{
				BrokerTradeID: fact.BrokerTradeID,
				Symbol:        fact.Symbol,
				Side:          fact.Side,
				Status:        fact.AttributionStatus,
				SourceKind:    fact.SourceKind,
				HasGeneration: fact.GenerationID != nil,
				Cause:         rawUnresolvedCause(fact),
			}
			if !fact.FirstReceivedAt.IsZero() {
				item.AgeSeconds = now.Sub(fact.FirstReceivedAt).Seconds()
				if item.AgeSeconds < 0 {
					item.AgeSeconds = 0
				}
			}
			item.Overdue = item.AgeSeconds > threshold.Seconds()
			if fact.AttributionStatus == store.RawAttributionConflict {
				item.Cause = r.conflictCause(ctx, accountID, fact.BrokerTradeID)
			}
			report.Facts = append(report.Facts, item)
		}
	}

	if r.passes != nil {
		passes, err := r.passes.GetSourcePassesByAccount(ctx, accountID, quarantineReportPassLimit)
		if err != nil {
			return nil, errors.Wrap(err, "read source passes for report")
		}
		for _, p := range passes {
			if p == nil {
				continue
			}
			item := RawQuarantineSourcePass{
				ID:            p.ID,
				SourceKind:    p.SourceKind,
				HasGeneration: p.GenerationID != nil,
				StartedAt:     p.StartedAt,
				Outcome:       p.Outcome,
			}
			if p.FinishedAt != nil {
				item.FinishedAt = *p.FinishedAt
			}
			report.SourcePasses = append(report.SourcePasses, item)
		}
	}
	return report, nil
}

// unresolvedQuarantineCause — причина нахождения unresolved-факта в quarantine (REQ-010): достаточного
// attribution evidence пока нет (возраст/эвристики его не заменяют — REQ-012).
const unresolvedQuarantineCause = "awaiting attribution evidence (insufficient evidence for robot apply)"

// conflictCause возвращает причину conflict-состояния из последней записи истории переходов
// (ConflictReason evidence, AC-EDGE-002); пустая история/evidence — нейтральная формулировка.
func (r *RawIntakeMetrics) conflictCause(ctx context.Context, accountID, brokerTradeID string) string {
	history, err := r.trades.GetAttributionHistory(ctx, accountID, brokerTradeID)
	if err != nil {
		return "conflict (history read failed; diagnostics degraded)"
	}
	if len(history) == 0 {
		return "conflict (reason unavailable)"
	}
	last := history[len(history)-1]
	if len(last.Evidence) == 0 {
		return "conflict (evidence not recorded)"
	}
	var ev struct {
		ConflictReason string `json:"conflict_reason"`
	}
	if err := json.Unmarshal(last.Evidence, &ev); err != nil || ev.ConflictReason == "" {
		return "conflict (reason unavailable)"
	}
	if len(ev.ConflictReason) > quarantineReportCauseLimit {
		return ev.ConflictReason[:quarantineReportCauseLimit]
	}
	return ev.ConflictReason
}

// Причина ограничена категориями; исходная строка брокера в отчёт не копируется.
func rawUnresolvedCause(fact *store.RawTrade) string {
	if len(fact.NormalizedPayload) == 0 {
		return unresolvedQuarantineCause
	}
	var payload struct {
		Numbers *events.RawTradeNumbers `json:"raw_numbers"`
	}
	if err := json.Unmarshal(fact.NormalizedPayload, &payload); err != nil {
		return "raw payload unreadable (diagnostics degraded)"
	}
	if payload.Numbers == nil {
		return unresolvedQuarantineCause
	}
	for _, field := range []struct {
		name  string
		value events.RawTradeNumber
	}{
		{"price", payload.Numbers.Price}, {"quantity", payload.Numbers.Quantity},
	} {
		if !field.value.Present {
			return field.name + " missing"
		}
		if field.value.Text == "" {
			return field.name + " empty"
		}
		if _, err := field.value.Decimal(); err != nil {
			return field.name + " invalid or outside numeric domain"
		}
	}
	if _, _, err := payload.Numbers.LegacyValues(); err != nil {
		return "price exceeds finite float64 domain"
	}
	return unresolvedQuarantineCause
}
