package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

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

	// Fetch executions
	executions, err := s.executionStore.FindBy(ctx, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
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