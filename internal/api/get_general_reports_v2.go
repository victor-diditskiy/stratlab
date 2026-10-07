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

// GetGeneralReportsResponse defines response for getting general reports
type GetGeneralReportsResponse struct {
	Total      int                 `json:"total"`
	NextCursor string              `json:"next_cursor,omitempty"`
	Reports    []GeneralReportItem `json:"reports"`
}

// GeneralReportItem represents a single general report in the response
type GeneralReportItem struct {
	MetricsContractVersion store.MetricsContractVersion `json:"metrics_contract_version"`
	RiskFreeRate           *float64                     `json:"risk_free_rate"`
	UnavailableReasons     map[string]string            `json:"unavailable_reasons"`
	ID                     string                       `json:"id"`
	ExecutionID            string                       `json:"execution_id"`
	TSName                 string                       `json:"ts_name"`
	IdempotencyKey         string                       `json:"idempotency_key"`
	CreatedAt              string                       `json:"created_at"`
	// Базовые метрики
	TotalProfit            *float64 `json:"total_profit"`
	TotalCommission        *float64 `json:"total_commission"`
	TotalCommissionPercent *float64 `json:"total_commission_percent"`
	TotalSlippage          *float64 `json:"total_slippage"`
	TotalSlippagePercent   *float64 `json:"total_slippage_percent"`
	ProfitPercent          *float64 `json:"profit_percent"`
	TotalMFE               *float64 `json:"total_mfe"`
	TotalMAE               *float64 `json:"total_mae"`
	TotalMFEPercent        *float64 `json:"total_mfe_percent"`
	TotalMAEPercent        *float64 `json:"total_mae_percent"`
	AnnualReturn           *float64 `json:"annual_return"`
	MonthlyReturn          *float64 `json:"monthly_return"`
	DealCount              *int     `json:"deal_count"`
	AvgProfit              *float64 `json:"avg_profit"`
	AvgProfitPercent       *float64 `json:"avg_profit_percent"`

	// Выигрышные сделки
	WinCount           *int     `json:"win_count"`
	WinPercent         *float64 `json:"win_percent"`
	TotalWinProfit     *float64 `json:"total_win_profit"`
	AvgWinProfit       *float64 `json:"avg_win_profit"`
	AvgWinPercent      *float64 `json:"avg_win_percent"`
	MaxConsecutiveWins *int     `json:"max_consecutive_wins"`

	// Убыточные сделки
	LoseCount            *int     `json:"lose_count"`
	LosePercent          *float64 `json:"lose_percent"`
	TotalLoss            *float64 `json:"total_loss"`
	AvgLoss              *float64 `json:"avg_loss"`
	AvgLossPercent       *float64 `json:"avg_loss_percent"`
	MaxConsecutiveLosses *int     `json:"max_consecutive_losses"`

	// Продвинутые метрики
	MaxDrawdown             *float64 `json:"max_drawdown"`
	MaxDrawdownDate         *string  `json:"max_drawdown_date"`
	MaxDrawdownPercent      *float64 `json:"max_drawdown_percent"`
	FixedMaxDrawdown        *float64 `json:"fixed_max_drawdown"`
	FixedMaxDrawdownPercent *float64 `json:"fixed_max_drawdown_percent"`
	FixedMaxDrawdownDate    *string  `json:"fixed_max_drawdown_date"`

	// Период макс. просадки
	MaxDrawdownPeriodDays  *int    `json:"max_drawdown_period_days"`
	MaxDrawdownPeriodStart *string `json:"max_drawdown_period_start"`
	MaxDrawdownPeriodEnd   *string `json:"max_drawdown_period_end"`

	ProfitFactor        *float64 `json:"profit_factor"`
	RecoveryFactor      *float64 `json:"recovery_factor"`
	FixedRecoveryFactor *float64 `json:"fixed_recovery_factor"`
	WinRate             *float64 `json:"win_rate"`

	SharpeRatio  *float64 `json:"sharpe_ratio"`
	SortinoRatio *float64 `json:"sortino_ratio"`

	// Новые метрики
	WinLossRatio          *float64                `json:"win_loss_ratio"`
	MaxWinToAvgWin        *float64                `json:"max_win_to_avg_win"`
	CalmarRatio           *float64                `json:"calmar_ratio"`
	AvgMFE                *float64                `json:"avg_mfe"`
	AvgMAE                *float64                `json:"avg_mae"`
	ConsecutiveLossDrag   *float64                `json:"consecutive_loss_drag"`
	StdDev                *float64                `json:"std_dev"`
	StdNegativeDev        *float64                `json:"std_negative_dev"`
	Semideviation         *float64                `json:"semideviation"`
	UpsideSemideviation   *float64                `json:"upside_semideviation"`
	DownsideSemideviation *float64                `json:"downside_semideviation"`
	DeviationStability    *float64                `json:"deviation_stability"`
	PayoffRatio           *float64                `json:"payoff_ratio"`
	AvgBars               *float64                `json:"avg_bars"`
	MedianBars            *float64                `json:"median_bars"`
	MinBars               *int                    `json:"min_bars"`
	MaxBars               *int                    `json:"max_bars"`
	AvgWinBars            *float64                `json:"avg_win_bars"`
	AvgLossBars           *float64                `json:"avg_loss_bars"`
	BreakEvenCount        *int                    `json:"break_even_count"`
	BreakEvenPercent      *float64                `json:"break_even_percent"`
	MetricsContext        *store.MetricsContext   `json:"metrics_context,omitempty"`
	MetricsProvenance     store.MetricsProvenance `json:"metrics_provenance"`
}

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

	// Build response
	resp := GetGeneralReportsResponse{
		Total:      len(reports),
		NextCursor: nextCursor,
		Reports:    make([]GeneralReportItem, 0, len(reports)),
	}

	for _, rpt := range reports {
		var version store.MetricsContractVersion
		var rate *float64
		if rpt.MetricsContext != nil {
			version = rpt.MetricsContext.Version
			rate = rpt.MetricsContext.RiskFreeRate
		}
		resp.Reports = append(resp.Reports, GeneralReportItem{MetricsContractVersion: version, RiskFreeRate: rate, UnavailableReasons: rpt.Data.UnavailableReasons,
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
			MaxDrawdownDate:         nullableReportDate(rpt.Data.MaxDrawdownDate),
			MaxDrawdownPercent:      rpt.Data.MaxDrawdownPercent,
			FixedMaxDrawdown:        rpt.Data.FixedMaxDrawdown,
			FixedMaxDrawdownPercent: rpt.Data.FixedMaxDrawdownPercent,
			FixedMaxDrawdownDate:    nullableReportDate(rpt.Data.FixedMaxDrawdownDate),

			// Период макс. просадки
			MaxDrawdownPeriodDays:  rpt.Data.MaxDrawdownPeriodDays,
			MaxDrawdownPeriodStart: nullableReportDate(rpt.Data.MaxDrawdownPeriodStart),
			MaxDrawdownPeriodEnd:   nullableReportDate(rpt.Data.MaxDrawdownPeriodEnd),

			ProfitFactor:        rpt.Data.ProfitFactor,
			RecoveryFactor:      rpt.Data.RecoveryFactor,
			FixedRecoveryFactor: rpt.Data.FixedRecoveryFactor,
			WinRate:             rpt.Data.PayoffRatio,
			PayoffRatio:         rpt.Data.PayoffRatio,
			AvgBars:             rpt.Data.AvgBars,
			MedianBars:          rpt.Data.MedianBars,
			MinBars:             rpt.Data.MinBars,
			MaxBars:             rpt.Data.MaxBars,
			AvgWinBars:          rpt.Data.AvgWinBars,
			AvgLossBars:         rpt.Data.AvgLossBars,
			BreakEvenCount:      rpt.Data.BreakEvenCount,
			BreakEvenPercent:    rpt.Data.BreakEvenPercent,
			MetricsContext:      rpt.MetricsContext,
			MetricsProvenance:   rpt.MetricsProvenance,

			SharpeRatio:  rpt.Data.SharpeRatio,
			SortinoRatio: rpt.Data.SortinoRatio,

			// Новые метрики
			WinLossRatio:          rpt.Data.WinLossRatio,
			MaxWinToAvgWin:        rpt.Data.MaxWinToAvgWin,
			CalmarRatio:           rpt.Data.CalmarRatio,
			AvgMFE:                rpt.Data.AvgMFE,
			AvgMAE:                rpt.Data.AvgMAE,
			ConsecutiveLossDrag:   rpt.Data.ConsecutiveLossDrag,
			StdDev:                rpt.Data.StdDev,
			StdNegativeDev:        rpt.Data.StdNegativeDev,
			Semideviation:         rpt.Data.Semideviation,
			UpsideSemideviation:   rpt.Data.UpsideSemideviation,
			DownsideSemideviation: rpt.Data.DownsideSemideviation,
			DeviationStability:    rpt.Data.DeviationStability,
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

func nullableReportDate(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format(time.DateOnly)
	return &formatted
}
