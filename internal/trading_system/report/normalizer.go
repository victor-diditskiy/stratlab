package report

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/shopspring/decimal"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// LegacyFieldEvidence подтверждает единицы И формулу конкретного поля конкретной строки.
// FormulaVersion должна подтверждать соответствие формулы текущему контракту;
// одного знания старых единиц недостаточно для изменившихся формул.
type LegacyFieldEvidence struct {
	Writer         string
	Reference      string
	FormulaVersion store.MetricsContractVersion
	Unit           string // canonical или percentage_points
}

type LegacyEvidenceManifest map[string]map[string]LegacyFieldEvidence // execution ID -> field -> evidence
type LegacyRecalculationManifest map[string]store.MetricsContext

type normalizationStore interface {
	LegacyExecutionIDs(context.Context, string, int) ([]string, error)
	NormalizeLegacyExecution(context.Context, string, func(store.LegacyMetricsSnapshot) (store.LegacyMetricsPatch, error)) error
}

type LegacyNormalizer struct{ store normalizationStore }

func NewLegacyNormalizer(repository normalizationStore) *LegacyNormalizer {
	return &LegacyNormalizer{store: repository}
}

type NormalizationBatchResult struct {
	Processed int
	Cursor    string // Последняя закоммиченная строка; сохраняется и при ошибке следующей.
	Done      bool
}

// NormalizeBatch вызывается только явно offline; read paths его не используют.
func (n *LegacyNormalizer) NormalizeBatch(ctx context.Context, manifest LegacyEvidenceManifest, after string, limit int) (NormalizationBatchResult, error) {
	return n.NormalizeBatchWithContext(ctx, manifest, nil, after, limit)
}

// NormalizeBatchWithContext передаёт операторские context evidence для legacy executions,
// у которых миграция не могла восстановить rate/calendar из старых данных.
func (n *LegacyNormalizer) NormalizeBatchWithContext(ctx context.Context, manifest LegacyEvidenceManifest, contexts LegacyRecalculationManifest, after string, limit int) (NormalizationBatchResult, error) {
	result := NormalizationBatchResult{Cursor: after}
	if limit <= 0 || n.store == nil {
		return result, errors.New("normalization requires a store and positive batch limit")
	}
	ids, err := n.store.LegacyExecutionIDs(ctx, after, limit)
	if err != nil {
		return result, err
	}
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		err := n.store.NormalizeLegacyExecution(ctx, id, func(snapshot store.LegacyMetricsSnapshot) (store.LegacyMetricsPatch, error) {
			if snapshot.Context == nil {
				if metricContext, ok := contexts[id]; ok {
					copy := metricContext
					snapshot.Context = &copy
				}
			}
			return buildLegacyConversion(snapshot, manifest[id])
		})
		if err != nil {
			return result, errors.Wrapf(err, "normalize execution %s", id)
		}
		result.Processed++
		result.Cursor = id
	}
	result.Done = len(ids) < limit
	return result, nil
}

func buildLegacyConversion(snapshot store.LegacyMetricsSnapshot, evidence map[string]LegacyFieldEvidence) (store.LegacyMetricsPatch, error) {
	patch := store.LegacyMetricsPatch{Values: map[string]json.RawMessage{}, Capital: map[string]json.RawMessage{}, Provenance: store.MetricsProvenance{}}
	if recalculated, ok, err := recalculateLegacyFacts(snapshot); err != nil {
		return patch, err
	} else if ok {
		patch = recalculated
	}
	var raw struct {
		Execution map[string]json.RawMessage `json:"execution"`
		General   map[string]json.RawMessage `json:"general"`
		Capital   []struct {
			ID   string          `json:"id"`
			Data json.RawMessage `json:"data"`
		} `json:"capital"`
	}
	if err := json.Unmarshal(snapshot.Raw, &raw); err != nil {
		return patch, err
	}
	keys := make([]string, 0, len(evidence))
	for field := range evidence {
		keys = append(keys, field)
	}
	sort.Strings(keys)
	for _, field := range keys {
		if snapshot.Provenance[field].State == "canonical" {
			continue
		}
		if patch.Provenance[field].State == "canonical" || patch.Provenance[field].State == "unavailable" {
			continue
		}
		proof := evidence[field]
		if proof.Writer == "" || proof.Reference == "" || proof.FormulaVersion != store.MetricsContractV1 {
			return patch, errors.Errorf("incomplete writer/formula evidence for %s", field)
		}
		if proof.Unit != "canonical" && proof.Unit != "percentage_points" {
			return patch, errors.Errorf("unsupported legacy unit %q", proof.Unit)
		}
		if proof.Unit == "percentage_points" && !legacyFractionField(field) {
			return patch, errors.Errorf("percentage points are not valid for %s", field)
		}
		entry := store.MetricProvenance{State: "canonical", Source: "conversion:" + proof.Writer, Evidence: proof.Reference}
		switch {
		case field == "execution.profit_rel":
			value, err := convertLegacyNumber(raw.Execution["profit_rel"], proof.Unit)
			if err != nil {
				return patch, err
			}
			patch.Values[field] = value
		case strings.HasPrefix(field, "general."):
			name := strings.TrimPrefix(field, "general.")
			if name == "payoff_ratio" {
				name = "win_rate"
			}
			value, err := convertLegacyNumber(raw.General[name], proof.Unit)
			if err != nil {
				return patch, err
			}
			patch.Values[field] = value
		case field == "capital.profit_percent":
			if snapshot.Provenance["capital.capital_curve"].State == "canonical" {
				continue
			}
			if len(raw.Capital) == 0 {
				return patch, errors.New("missing legacy capital report")
			}
			for _, report := range raw.Capital {
				converted, err := convertLegacyCapital(report.Data, snapshot.Capital[report.ID], proof.Unit)
				if err != nil {
					return patch, err
				}
				patch.Capital[report.ID] = converted
			}
		default:
			return patch, errors.Errorf("unsupported legacy field %q", field)
		}
		patch.Provenance[field] = entry
	}
	return patch, nil
}

// recalculateLegacyFacts повторно использует production calculators только при полном,
// сохранённом context и наборе сделок. При недостатке входов оставляет выбор за manifest-конверсией.
func recalculateLegacyFacts(snapshot store.LegacyMetricsSnapshot) (store.LegacyMetricsPatch, bool, error) {
	patch := store.LegacyMetricsPatch{Values: map[string]json.RawMessage{}, Capital: map[string]json.RawMessage{}, Provenance: store.MetricsProvenance{}}
	context := snapshot.Context
	if context == nil || !context.FactsPersisted || context.StartCapital == nil || context.From == nil || context.To == nil {
		return patch, false, nil
	}
	if context.Version != store.MetricsContractV1 || (context.Calendar != nil && context.Calendar.Source == "") || !context.To.After(*context.From) ||
		math.IsNaN(*context.StartCapital) || math.IsInf(*context.StartCapital, 0) || *context.StartCapital <= 0 {
		return patch, false, errors.New("invalid legacy recalculation context")
	}
	if context.RiskFreeRate != nil {
		if err := context.Validate(); err != nil {
			return patch, false, errors.Wrap(err, "invalid legacy recalculation context")
		}
	}
	var raw struct {
		Execution struct {
			TotalDeals int `json:"total_deals"`
		} `json:"execution"`
	}
	if err := json.Unmarshal(snapshot.Raw, &raw); err != nil {
		return patch, false, err
	}
	if raw.Execution.TotalDeals != len(snapshot.Deals) {
		return patch, false, nil
	}
	var tradingDates []time.Time
	evidence := "operator-context+persisted-deals"
	if context.Calendar != nil {
		tradingDates = context.Calendar.Dates
		evidence += "+" + context.Calendar.Source
	}
	generator := NewReportGenerator(nil)
	general, err := generator.generateGeneralReport(&GeneralReportConfig{
		DealList: snapshot.Deals, StartCapital: *context.StartCapital, From: *context.From, To: *context.To,
		RiskFreeRate: context.RiskFreeRate, TradingDates: tradingDates,
		AllowMissingRiskFreeRate: true, AllowMissingCalendar: true,
	})
	if err != nil {
		return patch, false, errors.Wrap(err, "recalculate legacy general metrics")
	}
	var capital *store.CapitalReportData
	if tradingDates != nil {
		capital, err = generator.generateCapitalReport(&CapitalReportConfig{
			DealList: snapshot.Deals, StartCapital: *context.StartCapital, From: *context.From, To: *context.To,
			TradingDates: tradingDates,
		})
		if err != nil {
			return patch, false, errors.Wrap(err, "recalculate legacy capital metrics")
		}
	}
	encoded, err := json.Marshal(general)
	if err != nil {
		return patch, false, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		return patch, false, err
	}
	for name, value := range fields {
		if name == "unavailable_reasons" {
			continue
		}
		field := "general." + name
		if snapshot.Provenance[field].State == "canonical" {
			continue
		}
		entry := store.MetricProvenance{State: "canonical", Source: "recalculation:" + string(store.MetricsContractV1), Evidence: evidence}
		if string(value) == "null" {
			reason := general.UnavailableReasons[name]
			if reason == "" {
				return patch, false, errors.Errorf("missing recalculation reason for %s", field)
			}
			entry.State = "unavailable"
			entry.Reason = store.MetricAvailabilityReason(reason)
		}
		patch.Values[field] = value
		patch.Provenance[field] = entry
	}
	if snapshot.Provenance["execution.profit_rel"].State != "canonical" {
		profit, err := json.Marshal(general.ProfitPercent)
		if err != nil {
			return patch, false, err
		}
		patch.Values["execution.profit_rel"] = profit
		patch.Provenance["execution.profit_rel"] = store.MetricProvenance{State: "canonical", Source: "recalculation:" + string(store.MetricsContractV1), Evidence: evidence}
		if general.ProfitPercent == nil {
			patch.Provenance["execution.profit_rel"] = store.MetricProvenance{State: "unavailable", Reason: store.MetricReasonMissingInput}
		}
	}
	if capital != nil && len(snapshot.Capital) > 0 && snapshot.Provenance["capital.capital_curve"].State != "canonical" {
		capitalJSON, err := json.Marshal(capital)
		if err != nil {
			return patch, false, err
		}
		for id := range snapshot.Capital {
			patch.Capital[id] = capitalJSON
		}
		patch.Provenance["capital.capital_curve"] = store.MetricProvenance{State: "canonical", Source: "recalculation:" + string(store.MetricsContractV1), Evidence: evidence}
	} else if capital == nil && len(snapshot.Capital) > 0 && snapshot.Provenance["capital.capital_curve"].State != "canonical" {
		patch.Provenance["capital.capital_curve"] = store.MetricProvenance{State: "unavailable", Reason: store.MetricAvailabilityReason("missing_calendar"), Evidence: evidence}
	}
	return patch, true, nil
}

func legacyFractionField(field string) bool {
	switch field {
	case "execution.profit_rel", "capital.profit_percent", "general.total_commission_percent",
		"general.total_slippage_percent", "general.profit_percent", "general.total_mfe_percent", "general.total_mae_percent",
		"general.annual_return", "general.monthly_return", "general.avg_profit_percent", "general.win_percent",
		"general.avg_win_percent", "general.lose_percent", "general.avg_loss_percent", "general.max_drawdown_percent",
		"general.fixed_max_drawdown_percent", "general.break_even_percent", "general.consecutive_loss_drag":
		return true
	}
	return false
}

func convertLegacyNumber(raw json.RawMessage, unit string) (json.RawMessage, error) {
	if len(raw) == 0 || string(raw) == "null" || raw[0] == '"' {
		return nil, errors.New("missing numeric legacy evidence")
	}
	value, err := decimal.NewFromString(string(raw))
	if err != nil {
		return nil, errors.Wrap(err, "invalid legacy number")
	}
	if unit == "percentage_points" {
		value = value.Shift(-2)
	}
	return json.RawMessage(value.String()), nil
}

func convertLegacyCapital(raw, current json.RawMessage, unit string) (json.RawMessage, error) {
	var source, target map[string]json.RawMessage
	if err := json.Unmarshal(raw, &source); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(current, &target); err != nil {
		return nil, err
	}
	var originalPoints, currentPoints []map[string]json.RawMessage
	if err := json.Unmarshal(source["capital_curve"], &originalPoints); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(target["capital_curve"], &currentPoints); err != nil {
		return nil, err
	}
	if len(originalPoints) != len(currentPoints) {
		return nil, errors.New("legacy capital point count changed")
	}
	for i, point := range originalPoints {
		if currentPoints[i] == nil || string(point["date"]) != string(currentPoints[i]["date"]) {
			return nil, errors.New("legacy capital point identity changed")
		}
		value, err := convertLegacyNumber(point["profit_percent"], unit)
		if err != nil {
			return nil, err
		}
		currentPoints[i]["profit_percent"] = value
	}
	encoded, err := json.Marshal(currentPoints)
	if err != nil {
		return nil, err
	}
	target["capital_curve"] = encoded
	return json.Marshal(target)
}
