package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// GetReportsRequest defines request parameters for getting reports
type GetReportsRequest struct {
	ExecutionID string   `json:"execution_id"`
	Labels      []string `json:"labels"`
	LabelValues []string `json:"label_values"`
	TSName      string   `json:"ts_name"`
	IDs         []string `json:"ids"`
	ReportType  string   `json:"report_type"`
	Limit       int      `json:"limit"`
}

// GetReportsResponse defines response for getting reports
type GetReportsResponse struct {
	Total   int          `json:"total"`
	Reports []ReportItem `json:"reports"`
}

// ReportItem represents a single report in the response
type ReportItem struct {
	ID                string                  `json:"id"`
	ExecutionID       string                  `json:"execution_id"`
	TSName            string                  `json:"ts_name"`
	ReportType        store.ReportType        `json:"report_type"`
	Data              string                  `json:"data"`
	IdempotencyKey    string                  `json:"idempotency_key"`
	CreatedAt         string                  `json:"created_at"`
	MetricsContext    *store.MetricsContext   `json:"metrics_context,omitempty"`
	MetricsProvenance store.MetricsProvenance `json:"metrics_provenance,omitempty"`
}

// handleGetReports returns filtered reports
func (s *Server) handleGetReports(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse query parameters
	filters := store.ReportFilters{}

	// Store raw filter params for API-level filtering
	var rawLabels []string
	var rawLabelValues []string

	if executionID := r.URL.Query().Get("execution_id"); executionID != "" {
		filters.ExecutionID = executionID
	}

	if labels := r.URL.Query()["labels"]; len(labels) > 0 {
		rawLabels = labels
		filters.LabelNames = labels
	}

	if labelValues := r.URL.Query()["label_values"]; len(labelValues) > 0 {
		rawLabelValues = labelValues
		filters.LabelValues = labelValues
	}

	if tsName := r.URL.Query().Get("ts_name"); tsName != "" {
		filters.TSName = tsName
	}

	if ids := r.URL.Query()["ids"]; len(ids) > 0 {
		filters.IDs = ids
	}

	if reportType := r.URL.Query().Get("report_type"); reportType != "" {
		filters.ReportType = reportType
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filters.Limit = limit
		}
	}

	// Fetch reports
	reports, err := s.reportStore.FindBy(ctx, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Apply API-level filtering if needed (labels AND, label_values OR inside/AND between)
	// Skip filtering if labelStore is not available
	if (len(rawLabels) > 0 || len(rawLabelValues) > 0) && s.labelStore != nil {
		reports = filterReportsByLabels(ctx, s.labelStore, reports, rawLabels, rawLabelValues)
	}

	// Build response
	resp := GetReportsResponse{
		Total:   len(reports),
		Reports: make([]ReportItem, 0, len(reports)),
	}

	for _, rpt := range reports {
		resp.Reports = append(resp.Reports, ReportItem{
			ID:                rpt.ID,
			MetricsContext:    rpt.MetricsContext,
			MetricsProvenance: rpt.MetricsProvenance,
			ExecutionID:       rpt.ExecutionID,
			TSName:            rpt.TSName,
			ReportType:        rpt.ReportType,
			Data:              string(rpt.Data), // json.RawMessage is []byte, convert to string
			IdempotencyKey:    rpt.IdempotencyKey,
			CreatedAt:         rpt.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// filterReportsByLabels applies AND filtering for labels and OR inside/AND between for label_values
func filterReportsByLabels(ctx context.Context, labelStore *store.ExecutionLabelStore, reports []*store.Report, rawLabels []string, rawLabelValues []string) []*store.Report {
	if len(reports) == 0 {
		return reports
	}

	// Parse label_values: group by label name
	// Format: "keep_period:90,keep_period:180" -> map["keep_period"] = ["90", "180"]
	labelValuesMap := make(map[string][]string)
	for _, lv := range rawLabelValues {
		parts := strings.SplitN(lv, ":", 2)
		if len(parts) == 2 {
			labelValuesMap[parts[0]] = append(labelValuesMap[parts[0]], parts[1])
		}
	}

	var filtered []*store.Report

	for _, rpt := range reports {
		// Get labels for this execution
		labels, err := labelStore.GetLabelsByExecutionID(ctx, rpt.ExecutionID)
		if err != nil {
			// Skip on error, treat as no match
			continue
		}

		// Build set of label names and label->value pairs
		labelNamesSet := make(map[string]bool)
		labelValuesSet := make(map[string]map[string]bool) // map[labelName] -> set of values

		for _, l := range labels {
			labelNamesSet[l.LabelName] = true
			if labelValuesSet[l.LabelName] == nil {
				labelValuesSet[l.LabelName] = make(map[string]bool)
			}
			labelValuesSet[l.LabelName][l.Value] = true
		}

		// Filter by labels (AND): must have ALL requested labels
		keepReport := true
		if len(rawLabels) > 0 {
			for _, requiredLabel := range rawLabels {
				if !labelNamesSet[requiredLabel] {
					keepReport = false
					break
				}
			}
		}

		hasCap := hasLabelVal(labelValuesSet, "start_capital", "650000")
		hasMCR := hasLabelVal(labelValuesSet, "margin_commission_rate", "0.3145")
		hasOPAW := hasLabelVal(labelValuesSet, "open_position_after_weekend", "true")
		hasCPBW := hasLabelVal(labelValuesSet, "close_position_before_weekend", "true")
		hasEntryCandle30 := hasLabelVal(labelValuesSet, "entry_candle", "30")

		hasEntryCandle30 = true

		if hasCap && hasMCR && hasOPAW && hasCPBW && hasEntryCandle30 {

			println(hasEntryCandle30)
		}

		// Filter by label_values (OR inside, AND between)
		// For each label name in label_values, must have AT LEAST ONE matching value
		if keepReport && len(labelValuesMap) > 0 {
			for labelName, requiredValues := range labelValuesMap {
				// Get values for this label name in this report
				reportValues, exists := labelValuesSet[labelName]
				if !exists {
					// Report doesn't have this label at all
					keepReport = false
					break
				}

				// Check if report has ANY of the required values
				hasValue := false
				for _, reqValue := range requiredValues {
					if reportValues[reqValue] {
						hasValue = true
						break
					}
				}
				if !hasValue {
					keepReport = false
					break
				}
			}
		}

		if keepReport {
			filtered = append(filtered, rpt)
		}
	}

	return filtered
}

func hasLabelVal(set map[string]map[string]bool, label, value string) bool {
	v, ok := set[label]
	if !ok {
		return false
	}

	_, ok = v[value]
	if !ok {
		return false
	}

	return true
}
