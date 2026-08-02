package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// GetGeneralReportsRequest defines request parameters for getting general reports
type GetGeneralReportsRequest struct {
	ExecutionID string `json:"execution_id"`
	TSName      string `json:"ts_name"`
	IDs         string `json:"ids"` // comma-separated or JSON array
	Limit       int    `json:"limit"`
}

// GetGeneralReportsResponse defines response for getting general reports
type GetGeneralReportsResponse struct {
	Total      int                    `json:"total"`
	NextCursor string                 `json:"next_cursor,omitempty"`
	Reports    []GeneralReportItem    `json:"reports"`
}

// GeneralReportItem represents a single general report in the response
type GeneralReportItem struct {
	ID             string `json:"id"`
	ExecutionID    string `json:"execution_id"`
	TSName         string `json:"ts_name"`
	IdempotencyKey string `json:"idempotency_key"`
	CreatedAt      string `json:"created_at"`
	// Базовые метрики
	TotalProfit            float64 `json:"total_profit"`
	TotalCommission        float64 `json:"total_commission"`
	TotalCommissionPercent float64 `json:"total_commission_percent"`
	TotalSlippage          float64 `json:"total_slippage"`
	TotalSlippagePercent   float64 `json:"total_slippage_percent"`
	ProfitPercent          float64 `json:"profit_percent"`
	TotalMFE               float64 `json:"total_mfe"`
	TotalMAE               float64 `json:"total_mae"`
	TotalMFEPercent        float64 `json:"total_mfe_percent"`
	TotalMAEPercent        float64 `json:"total_mae_percent"`
	AnnualReturn           float64 `json:"annual_return"`
	MonthlyReturn          float64 `json:"monthly_return"`
	DealCount              int     `json:"deal_count"`
	AvgProfit              float64 `json:"avg_profit"`
	AvgProfitPercent       float64 `json:"avg_profit_percent"`

	// Выигрышные сделки
	WinCount           int     `json:"win_count"`
	WinPercent         float64 `json:"win_percent"`
	TotalWinProfit     float64 `json:"total_win_profit"`
	AvgWinProfit       float64 `json:"avg_win_profit"`
	AvgWinPercent      float64 `json:"avg_win_percent"`
	MaxConsecutiveWins int     `json:"max_consecutive_wins"`

	// Убыточные сделки
	LoseCount            int     `json:"lose_count"`
	LosePercent          float64 `json:"lose_percent"`
	TotalLoss            float64 `json:"total_loss"`
	AvgLoss              float64 `json:"avg_loss"`
	AvgLossPercent       float64 `json:"avg_loss_percent"`
	MaxConsecutiveLosses int     `json:"max_consecutive_losses"`

	// Продвинутые метрики
	MaxDrawdown             float64 `json:"max_drawdown"`
	MaxDrawdownPercent      float64 `json:"max_drawdown_percent"`
	FixedMaxDrawdown        float64 `json:"fixed_max_drawdown"`
	FixedMaxDrawdownPercent float64 `json:"fixed_max_drawdown_percent"`

	// Период макс. просадки
	MaxDrawdownPeriodDays  int    `json:"max_drawdown_period_days"`
	MaxDrawdownPeriodStart string `json:"max_drawdown_period_start"`
	MaxDrawdownPeriodEnd   string `json:"max_drawdown_period_end"`

	ProfitFactor        float64 `json:"profit_factor"`
	RecoveryFactor     float64 `json:"recovery_factor"`
	FixedRecoveryFactor float64 `json:"fixed_recovery_factor"`
	WinRate             float64 `json:"win_rate"`

	SharpeRatio  float64 `json:"sharpe_ratio"`
	SortinoRatio float64 `json:"sortino_ratio"`
}

// handleGetGeneralReports returns filtered general reports
func (s *Server) handleGetGeneralReports(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	// Parse query parameters
	filters := store.GeneralReportFiltersV2{}

	if executionID := r.URL.Query().Get("execution_id"); executionID != "" {
		filters.ExecutionID = executionID
	}

	if tsName := r.URL.Query().Get("ts_name"); tsName != "" {
		filters.TSName = tsName
	}

	// Parse IDs as JSON array or comma-separated
	if idsParam := r.URL.Query().Get("ids"); idsParam != "" {
		var idsSlice []string
		if err := json.Unmarshal([]byte(idsParam), &idsSlice); err == nil && idsSlice != nil {
			filters.IDs = idsSlice
		} else {
			filters.IDs = parseCSV(idsParam)
		}
	}

	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			filters.Limit = limit
		}
	}

	// Fetch general reports
	reports, _, err := s.reportStore.FindGeneralByV2(ctx, filters)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Build response
	resp := GetGeneralReportsResponse{
		Total:   len(reports),
		Reports: make([]GeneralReportItem, 0, len(reports)),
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
			RecoveryFactor:     rpt.Data.RecoveryFactor,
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