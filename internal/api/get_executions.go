package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// GetExecutionsFilteredRequest defines request parameters for getting filtered executions
type GetExecutionsFilteredRequest struct {
	ExecutionID string   `json:"execution_id"`
	Labels      []string `json:"labels"`
	LabelValues []string `json:"label_values"`
	TSName      string   `json:"ts_name"`
	Limit       int      `json:"limit"`
}

// GetExecutionsFilteredResponse defines response for getting filtered executions
type GetExecutionsFilteredResponse struct {
	Executions []ExecutionItem `json:"executions"`
}

// GetExecutionsResponse is an alias for backward compatibility
type GetExecutionsResponse = GetExecutionsFilteredResponse

// ExecutionItem represents a single execution in the response
type ExecutionItem struct {
	ID             string    `json:"id"`
	TSName         string    `json:"ts_name"`
	IdempotencyKey string    `json:"idempotency_key"`
	FromDate       string    `json:"from_date"`
	ToDate         string    `json:"to_date"`
	TotalDeals     int       `json:"total_deals"`
	ProfitRel      float64   `json:"profit_rel"`
	CreatedAt      string    `json:"created_at"`
}

// handleGetExecutions returns filtered executions
func (s *Server) handleGetExecutions(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Parse query parameters
	filters := store.ExecutionFilters{
		Limit: 500,
	}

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

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filters.Limit = limit
		}
	}

	// Fetch executions
	executions, err := s.executionStore.FindBy(ctx, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Apply API-level filtering if needed (labels AND, label_values OR inside/AND between)
	if s.labelStore != nil && (len(rawLabels) > 0 || len(rawLabelValues) > 0) {
		executions = filterExecutionsByLabels(ctx, s.labelStore, executions, rawLabels, rawLabelValues)
	}

	// Build response
	resp := GetExecutionsFilteredResponse{
		Executions: make([]ExecutionItem, 0, len(executions)),
	}

	for _, exec := range executions {
		resp.Executions = append(resp.Executions, ExecutionItem{
			ID:             exec.ID,
			TSName:         exec.TSName,
			IdempotencyKey: exec.IdempotencyKey,
			FromDate:       exec.FromDate.Format("2006-01-02"),
			ToDate:         exec.ToDate.Format("2006-01-02"),
			TotalDeals:     exec.TotalDeals,
			ProfitRel:      exec.ProfitRel,
			CreatedAt:      exec.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// filterExecutionsByLabels applies AND filtering for labels and OR inside/AND between for label_values
func filterExecutionsByLabels(ctx context.Context, labelStore *store.ExecutionLabelStore, executions []*store.TradingSystemExecution, rawLabels []string, rawLabelValues []string) []*store.TradingSystemExecution {
	if len(executions) == 0 {
		return executions
	}

	// Parse label_values: group by label name
	labelValuesMap := make(map[string][]string)
	for _, lv := range rawLabelValues {
		parts := strings.SplitN(lv, ":", 2)
		if len(parts) == 2 {
			labelValuesMap[parts[0]] = append(labelValuesMap[parts[0]], parts[1])
		}
	}

	var filtered []*store.TradingSystemExecution

	for _, exec := range executions {
		// Get labels for this execution
		labels, err := labelStore.GetLabelsByExecutionID(ctx, exec.ID)
		if err != nil {
			continue
		}

		// Build set of label names and label->value pairs
		labelNamesSet := make(map[string]bool)
		labelValuesSet := make(map[string]map[string]bool)

		for _, l := range labels {
			labelNamesSet[l.LabelName] = true
			if labelValuesSet[l.LabelName] == nil {
				labelValuesSet[l.LabelName] = make(map[string]bool)
			}
			labelValuesSet[l.LabelName][l.Value] = true
		}

		// Filter by labels (AND): must have ALL requested labels
		keepExecution := true
		if len(rawLabels) > 0 {
			for _, requiredLabel := range rawLabels {
				if !labelNamesSet[requiredLabel] {
					keepExecution = false
					break
				}
			}
		}

		// Filter by label_values (OR inside, AND between)
		if keepExecution && len(labelValuesMap) > 0 {
			for labelName, requiredValues := range labelValuesMap {
				reportValues, exists := labelValuesSet[labelName]
				if !exists {
					keepExecution = false
					break
				}

				hasValue := false
				for _, reqValue := range requiredValues {
					if reportValues[reqValue] {
						hasValue = true
						break
					}
				}
				if !hasValue {
					keepExecution = false
					break
				}
			}
		}

		if keepExecution {
			filtered = append(filtered, exec)
		}
	}

	return filtered
}