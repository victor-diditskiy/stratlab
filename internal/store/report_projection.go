package store

import (
	"encoding/json"

	"github.com/pkg/errors"
)

type reportScanner interface {
	Scan(...any) error
}

// scanCanonicalReport используется обоими JSONB read paths. Исходный JSON не меняется в БД.
func scanCanonicalReport(row reportScanner) (*Report, error) {
	r := &Report{}
	var contextJSON, provenanceJSON []byte
	if err := row.Scan(&r.ID, &r.ExecutionID, &r.TSName, &r.ReportType, &r.Data,
		&r.IdempotencyKey, &r.CreatedAt, &contextJSON, &provenanceJSON); err != nil {
		return nil, err
	}
	if len(contextJSON) > 0 {
		if err := json.Unmarshal(contextJSON, &r.MetricsContext); err != nil {
			return nil, errors.Wrap(err, "decode report metrics context")
		}
	}
	if err := json.Unmarshal(provenanceJSON, &r.MetricsProvenance); err != nil {
		return nil, errors.Wrap(err, "decode report metrics provenance")
	}
	data, err := projectReportJSON(r.ReportType, r.Data, r.MetricsProvenance)
	if err != nil {
		return nil, errors.Wrap(err, "project canonical report")
	}
	r.Data = data
	return r, nil
}

// projectReportJSON сохраняет точность JSON numbers, null и ноль. Неизвестные поля не
// копируются: добавление новой метрики требует включения в контракт проекции.
func projectReportJSON(kind ReportType, raw json.RawMessage, provenance MetricsProvenance) (json.RawMessage, error) {
	var data map[string]json.RawMessage
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	if data == nil {
		return nil, errors.New("report data must be an object")
	}
	switch kind {
	case ReportTypeGeneral:
		out := projectMetricObject(data, generalMetricColumns, "general.", provenance, MetricProvenance{})
		// Alias вычисляется только из канонического поля, старый win_rate не служит доказательством.
		out["win_rate"] = out["payoff_ratio"]
		return json.Marshal(out)
	case ReportTypeCapital:
		return projectReportItems(data, "capital_curve", "capital.", []string{"capital", "profit_rub", "profit_percent"},
			[]string{"date"}, provenance)
	case ReportTypeDealList:
		return projectReportItems(data, "deals", "deal_list.", []string{
			"in_price", "out_price", "size", "commission", "profit", "profit_rel", "slippage", "slippage_rel",
			"mfe", "mfe_rel", "mfe_date", "mae", "mae_rel", "mae_date", "daily_mfe", "daily_mae",
		}, []string{"num", "ticker", "type", "in_date", "out_date"}, provenance)
	case ReportTypeDivDispersion:
		// Это display strings; повторная числовая нормализация к ним неприменима.
		var report DivDispersionReportData
		if err := json.Unmarshal(raw, &report); err != nil {
			return nil, err
		}
		return json.Marshal(report)
	default:
		return nil, errors.Errorf("unsupported report type %q", kind)
	}
}

func projectMetricObject(data map[string]json.RawMessage, fields []string, prefix string,
	provenance MetricsProvenance, inherited MetricProvenance) map[string]any {
	out := make(map[string]any, len(fields)+1)
	reasons := make(map[string]string)
	for _, field := range fields {
		entry, exists := provenance[prefix+field]
		if !exists {
			entry = inherited
		}
		value, exists := data[field]
		if entry.State == "canonical" && exists && string(value) != "null" {
			out[field] = value
			continue
		}
		out[field] = nil
		reason := entry.Reason
		if reason == "" {
			reason = MetricReasonMissingProvenance
			if entry.State == "canonical" {
				reason = MetricReasonMissingInput
			}
		}
		reasons[field] = string(reason)
	}
	if len(reasons) > 0 {
		out["unavailable_reasons"] = reasons
	}
	return out
}

func projectReportItems(data map[string]json.RawMessage, key, prefix string, fields, identity []string,
	provenance MetricsProvenance) (json.RawMessage, error) {
	var items []map[string]json.RawMessage
	if value, exists := data[key]; exists {
		if err := json.Unmarshal(value, &items); err != nil {
			return nil, err
		}
	}
	var result []map[string]any
	if items != nil {
		result = make([]map[string]any, 0, len(items))
	}
	for _, item := range items {
		if item == nil {
			return nil, errors.New("report item must be an object")
		}
		inherited := provenance[prefix+key]
		out := projectMetricObject(item, fields, prefix, provenance, inherited)
		for _, field := range identity {
			out[field] = item[field]
		}
		// Причина отдельного дневного return принадлежит доказанной новой кривой.
		if prefix == "capital." && inherited.State == "canonical" && string(item["profit_percent"]) == "null" {
			var reason string
			if err := json.Unmarshal(item["unavailable_reason"], &reason); err == nil && reason != "" {
				if _, explicit := provenance["capital.profit_percent"]; !explicit {
					out["unavailable_reasons"].(map[string]string)["profit_percent"] = reason
					out["unavailable_reason"] = reason
				}
			}
		}
		result = append(result, out)
	}
	return json.Marshal(map[string]any{key: result})
}
