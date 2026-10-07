package api

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"strconv"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// GetExecutionsFilteredRequest defines request parameters for getting filtered executions
type GetExecutionsFilteredRequest struct {
	ExecutionIDs []string               `json:"execution_ids"`
	Parameters   map[string]interface{} `json:"parameters"`
	TSName       string                 `json:"ts_name"`
	Limit        int                    `json:"limit"`
}

// GetExecutionsFilteredResponse defines response for getting filtered executions
type GetExecutionsFilteredResponse struct {
	Executions []ExecutionItem `json:"executions"`
}

// GetExecutionsResponse is an alias for backward compatibility
type GetExecutionsResponse = GetExecutionsFilteredResponse

// ExecutionItem represents a single execution in the response
type ExecutionItem struct {
	ProfitFraction         *float64                     `json:"profit_fraction"`
	MetricsContractVersion store.MetricsContractVersion `json:"metrics_contract_version"`
	MetricsContext         *store.MetricsContext        `json:"metrics_context"`
	MetricsProvenance      store.MetricsProvenance      `json:"metrics_provenance"`
	ResultFingerprint      string                       `json:"result_fingerprint"`
	ID                     string                       `json:"id"`
	TSName                 string                       `json:"ts_name"`
	IdempotencyKey         string                       `json:"idempotency_key"`
	FromDate               string                       `json:"from_date"`
	ToDate                 string                       `json:"to_date"`
	TotalDeals             int                          `json:"total_deals"`
	ProfitRel              *float64                     `json:"profit_rel"`
	CreatedAt              string                       `json:"created_at"`

	// Метрики из general report
	AnnualReturn     *float64 `json:"annual_return"`
	AvgProfitPercent *float64 `json:"avg_profit_percent"`
	ProfitFactor     *float64 `json:"profit_factor"`
	MaxDrawdown      *float64 `json:"max_drawdown"`
	DealCount        *int     `json:"deal_count"`
}

// handleGetExecutions returns filtered executions
func (s *Server) handleGetExecutions(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Parse query parameters
	filters := store.ExecutionFilters{
		Limit: 500,
	}

	if executionIDs := r.URL.Query()["execution_id"]; len(executionIDs) > 0 {
		filters.ExecutionIDs = executionIDs
	}

	// Also accept "id" as an alias for "execution_id"
	if ids := r.URL.Query()["id"]; len(ids) > 0 {
		filters.ExecutionIDs = append(filters.ExecutionIDs, ids...)
	}

	// Parse parameters as JSON string: parameters={"date_from":["2022-06-01"]}
	if paramsStr := r.URL.Query().Get("parameters"); paramsStr != "" {
		var params map[string]interface{}
		if err := json.Unmarshal([]byte(paramsStr), &params); err == nil {
			// Convert map[string]interface{} to map[string][]interface{} for store filter
			normalizedParams := make(map[string][]interface{})
			for k, v := range params {
				switch val := v.(type) {
				case []interface{}:
					normalizedParams[k] = val
				case []string:
					normalizedParams[k] = make([]interface{}, len(val))
					for i, s := range val {
						normalizedParams[k][i] = s
					}
				default:
					normalizedParams[k] = []interface{}{val}
				}
			}
			filters.Parameters = normalizedParams
		}
	}

	if tsName := r.URL.Query().Get("ts_name"); tsName != "" {
		filters.TSName = tsName
	}

	if idempotencyKey := r.URL.Query().Get("idempotencyKey"); idempotencyKey != "" {
		filters.IdempotencyKey = idempotencyKey
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filters.Limit = limit
		}
	}

	// Return 400 if no filters provided
	if len(filters.ExecutionIDs) == 0 && filters.IdempotencyKey == "" && filters.TSName == "" && len(filters.Parameters) == 0 {
		http.Error(w, "no filter parameters provided", http.StatusBadRequest)
		return
	}

	// Fetch executions
	executions, err := s.executionStore.FindBy(ctx, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Return 404 if specific IDs were requested but not found
	if len(filters.ExecutionIDs) > 0 && len(executions) == 0 {
		http.Error(w, "executions not found", http.StatusNotFound)
		return
	}

	// Build response
	resp := GetExecutionsFilteredResponse{
		Executions: make([]ExecutionItem, 0, len(executions)),
	}

	for _, exec := range executions {
		resp.Executions = append(resp.Executions, ExecutionItem{
			ProfitFraction: exec.ProfitRel, MetricsContractVersion: exec.MetricsContractVersion, MetricsContext: exec.MetricsContext, MetricsProvenance: exec.MetricsProvenance, ResultFingerprint: exec.ResultFingerprint,
			ID:               exec.ID,
			TSName:           exec.TSName,
			IdempotencyKey:   exec.IdempotencyKey,
			FromDate:         exec.FromDate.Format("2006-01-02"),
			ToDate:           exec.ToDate.Format("2006-01-02"),
			TotalDeals:       exec.TotalDeals,
			ProfitRel:        executionProfitPoints(exec.ProfitRel),
			CreatedAt:        exec.CreatedAt.Format("2006-01-02T15:04:05Z"),
			AnnualReturn:     exec.AnnualReturn,
			AvgProfitPercent: exec.AvgProfitPercent,
			ProfitFactor:     exec.ProfitFactor,
			MaxDrawdown:      exec.MaxDrawdown,
			DealCount:        exec.DealCount,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// executionProfitPoints — deprecated API alias; storage и profit_fraction остаются в долях.
func executionProfitPoints(fraction *float64) *float64 {
	if fraction == nil {
		return nil
	}
	points := *fraction * 100
	if math.IsNaN(points) || math.IsInf(points, 0) {
		return nil
	}
	return &points
}
