package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// GetMetricDistributionRequest defines query parameters for metric distribution
type GetMetricDistributionRequest struct {
	MetricName  string `json:"metric_name"`
	ExecutionID string `json:"execution_id"`
	Parameters  string `json:"parameters"` // JSON string: {"ts": ["futures"]}
	TSName      string `json:"ts_name"`
	IDs         string `json:"ids"`       // comma-separated or JSON array
	FromDate    string `json:"from_date"` // RFC3339
	ToDate      string `json:"to_date"`   // RFC3339
	Direction   string `json:"direction"` // ASC or DESC
}

// handleGetMetricDistribution returns percentile distribution for a metric
func (s *Server) handleGetMetricDistribution(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Parse required parameter
	metricName := r.URL.Query().Get("metric_name")
	if metricName == "" {
		http.Error(w, "metric_name is required", http.StatusBadRequest)
		return
	}
	if !store.IsSupportedReportMetric(metricName) {
		http.Error(w, "unsupported metric_name", http.StatusBadRequest)
		return
	}

	// Build filters
	filters := store.GeneralReportFiltersV2{}

	if executionID := r.URL.Query().Get("execution_id"); executionID != "" {
		filters.ExecutionID = executionID
	}

	if params := r.URL.Query().Get("parameters"); params != "" {
		var parsedParams map[string][]interface{}
		if err := json.Unmarshal([]byte(params), &parsedParams); err == nil && parsedParams != nil {
			filters.Parameters = parsedParams
		}
	}

	if tsName := r.URL.Query().Get("ts_name"); tsName != "" {
		filters.TSName = tsName
	}

	if idsParam := r.URL.Query().Get("ids"); idsParam != "" {
		var idsSlice []string
		if err := json.Unmarshal([]byte(idsParam), &idsSlice); err == nil && idsSlice != nil {
			filters.IDs = idsSlice
		} else {
			filters.IDs = parseCSV(idsParam)
		}
	}

	if fromDate := r.URL.Query().Get("from_date"); fromDate != "" {
		if t, err := time.Parse(time.RFC3339, fromDate); err == nil {
			filters.FromDate = &t
		}
	}

	if toDate := r.URL.Query().Get("to_date"); toDate != "" {
		if t, err := time.Parse(time.RFC3339, toDate); err == nil {
			filters.ToDate = &t
		}
	}

	direction := r.URL.Query().Get("direction")

	// Call store
	distribution, err := s.reportStore.GetMetricDistribution(ctx, metricName, filters, direction)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return MetricDistribution directly as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(distribution)
}
