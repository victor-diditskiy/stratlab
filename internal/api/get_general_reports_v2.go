package api

import (
	"context"
	"encoding/json"
	"github.com/pkg/errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// GetGeneralReportsV2Request defines request parameters for getting general reports v2
type GetGeneralReportsV2Request struct {
	ExecutionID string `json:"execution_id"`
	Parameters  string `json:"parameters"` // JSON string: {"ts": ["futures"]}
	TSName      string `json:"ts_name"`
	IDs         string `json:"ids"` // comma-separated or JSON array
	Limit       int    `json:"limit"`
	Cursor      string `json:"cursor"`
	FromDate    string `json:"from_date"` // RFC3339
	ToDate      string `json:"to_date"`   // RFC3339
}

// handleGetGeneralReportsV2 returns filtered general reports using JSONB parameters
func (s *Server) handleGetGeneralReportsV2(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Parse query parameters
	filters := store.GeneralReportFiltersV2{}

	if executionID := r.URL.Query().Get("execution_id"); executionID != "" {
		filters.ExecutionID = executionID
	}

	// Parse parameters as JSON string: parameters={"ts":["futures"]}
	if params := r.URL.Query().Get("parameters"); params != "" {
		var parsedParams map[string][]interface{}
		if err := json.Unmarshal([]byte(params), &parsedParams); err == nil && parsedParams != nil {
			filters.Parameters = parsedParams
		}
	}

	if tsName := r.URL.Query().Get("ts_name"); tsName != "" {
		filters.TSName = tsName
	}

	// Parse IDs as JSON array or comma-separated
	if idsParam := r.URL.Query().Get("ids"); idsParam != "" {
		// Try JSON array first
		var idsSlice []string
		if err := json.Unmarshal([]byte(idsParam), &idsSlice); err == nil && idsSlice != nil {
			filters.IDs = idsSlice
		} else {
			// Fallback to comma-separated
			filters.IDs = parseCSV(idsParam)
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filters.Limit = limit
		}
	}

	if cursor := r.URL.Query().Get("cursor"); cursor != "" {
		filters.Cursor = cursor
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

	if filterByMetricsRaw := r.URL.Query().Get("filter_by_metrics"); filterByMetricsRaw != "" {
		byMetrics := &store.FilterByMetrics{}
		err := json.Unmarshal([]byte(filterByMetricsRaw), byMetrics)
		if err != nil {
			http.Error(w, errors.Wrap(err, "failed to parse filter by metrics").Error(), http.StatusInternalServerError)
		}

		filters.ByMetrics = byMetrics
	}

	// Fetch general reports using V2 method
	reports, nextCursor, err := s.reportStore.FindGeneralByV2(ctx, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Build response (reuse existing response type)
	resp := GetGeneralReportsResponse{
		Total:      len(reports),
		NextCursor: nextCursor,
		Reports:    make([]GeneralReportItem, 0, len(reports)),
	}

	for _, rpt := range reports {
		resp.Reports = append(resp.Reports, GeneralReportItem{
			ID:             rpt.ID,
			ExecutionID:    rpt.ExecutionID,
			TSName:         rpt.TSName,
			IdempotencyKey: rpt.IdempotencyKey,
			CreatedAt:      rpt.CreatedAt.Format("2006-01-02T15:04:05Z"),
			// Базовые метрики
			TotalProfit:            rpt.Data.TotalProfit,
			TotalCommission:        rpt.Data.TotalCommission,
			TotalCommissionPercent: rpt.Data.TotalCommissionPercent,
			TotalSlippage:          rpt.Data.TotalSlippage,
			TotalSlippagePercent:   rpt.Data.TotalSlippagePercent,
			ProfitPercent:          rpt.Data.ProfitPercent,
			TotalMFE:               rpt.Data.TotalMFE,
			TotalMAE:               rpt.Data.TotalMAE,
			TotalMFEPercent:        rpt.Data.TotalMFEPercent,
			TotalMAEPercent:        rpt.Data.TotalMAEPercent,
			AnnualReturn:           rpt.Data.AnnualReturn,
			MonthlyReturn:          rpt.Data.MonthlyReturn,
			DealCount:              rpt.Data.DealCount,
			AvgProfit:              rpt.Data.AvgProfit,
			AvgProfitPercent:       rpt.Data.AvgProfitPercent,

			// Выигрышные сделки
			WinCount:           rpt.Data.WinCount,
			WinPercent:         rpt.Data.WinPercent,
			TotalWinProfit:     rpt.Data.TotalWinProfit,
			AvgWinProfit:       rpt.Data.AvgWinProfit,
			AvgWinPercent:      rpt.Data.AvgWinPercent,
			MaxConsecutiveWins: rpt.Data.MaxConsecutiveWins,

			// Убыточные сделки
			LoseCount:            rpt.Data.LoseCount,
			LosePercent:          rpt.Data.LosePercent,
			TotalLoss:            rpt.Data.TotalLoss,
			AvgLoss:              rpt.Data.AvgLoss,
			AvgLossPercent:       rpt.Data.AvgLossPercent,
			MaxConsecutiveLosses: rpt.Data.MaxConsecutiveLosses,

			// Продвинутые метрики
			MaxDrawdown:             rpt.Data.MaxDrawdown,
			MaxDrawdownPercent:      rpt.Data.MaxDrawdownPercent,
			FixedMaxDrawdown:        rpt.Data.FixedMaxDrawdown,
			FixedMaxDrawdownPercent: rpt.Data.FixedMaxDrawdownPercent,

			// Период макс. просадки
			MaxDrawdownPeriodDays:  rpt.Data.MaxDrawdownPeriodDays,
			MaxDrawdownPeriodStart: rpt.Data.MaxDrawdownPeriodStart.Format("2006-01-02"),
			MaxDrawdownPeriodEnd:   rpt.Data.MaxDrawdownPeriodEnd.Format("2006-01-02"),

			ProfitFactor:        rpt.Data.ProfitFactor,
			RecoveryFactor:      rpt.Data.RecoveryFactor,
			FixedRecoveryFactor: rpt.Data.FixedRecoveryFactor,
			WinRate:             rpt.Data.WinRate,

			SharpeRatio:  rpt.Data.SharpeRatio,
			SortinoRatio: rpt.Data.SortinoRatio,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// parseCSV parses comma-separated string into slice
func parseCSV(s string) []string {
	if s == "" {
		return nil
	}
	var result []string
	for _, part := range strings.Split(s, ",") {
		if part := strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}
	return result
}
