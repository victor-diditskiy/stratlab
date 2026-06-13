package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// GetReportsRequest defines request parameters for getting reports
type GetReportsRequest struct {
	ExecutionID string   `json:"execution_id"`
	Labels      []string `json:"labels"`
	LabelValues []string `json:"label_values"`
	TSName      string   `json:"ts_name"`
	Limit       int      `json:"limit"`
}

// GetReportsResponse defines response for getting reports
type GetReportsResponse struct {
	Reports []ReportItem `json:"reports"`
}

// ReportItem represents a single report in the response
type ReportItem struct {
	ID             string           `json:"id"`
	ExecutionID    string           `json:"execution_id"`
	TSName         string           `json:"ts_name"`
	ReportType     store.ReportType `json:"report_type"`
	Data           string           `json:"data"`
	IdempotencyKey string           `json:"idempotency_key"`
	CreatedAt      string           `json:"created_at"`
}

// handleGetReports returns filtered reports
func (s *Server) handleGetReports(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Parse query parameters
	filters := store.ReportFilters{
		Limit: 500,
	}

	if executionID := r.URL.Query().Get("execution_id"); executionID != "" {
		filters.ExecutionID = executionID
	}

	if labels := r.URL.Query()["labels"]; len(labels) > 0 {
		filters.LabelNames = labels
	}

	if labelValues := r.URL.Query()["label_values"]; len(labelValues) > 0 {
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

	// Fetch reports
	reports, err := s.reportStore.FindBy(ctx, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Build response
	resp := GetReportsResponse{
		Reports: make([]ReportItem, 0, len(reports)),
	}

	for _, rpt := range reports {
		resp.Reports = append(resp.Reports, ReportItem{
			ID:             rpt.ID,
			ExecutionID:    rpt.ExecutionID,
			TSName:         rpt.TSName,
			ReportType:     rpt.ReportType,
			Data:           string(rpt.Data), // json.RawMessage is []byte, convert to string
			IdempotencyKey: rpt.IdempotencyKey,
			CreatedAt:      rpt.CreatedAt.Format("2006-01-02T15:04:05Z"),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
