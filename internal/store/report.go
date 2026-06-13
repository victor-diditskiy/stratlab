package store

import (
	"context"
	"encoding/json"
	"time"
)

// ReportStoreInterface defines the interface for report store operations
type ReportStoreInterface interface {
	SaveReport(ctx context.Context, report *Report) error
	GetReportsByExecutionID(ctx context.Context, executionID string) ([]*Report, error)
	GetReportByExecutionIDAndType(ctx context.Context, executionID string, reportType ReportType) (*Report, error)
	SaveGeneralReport(ctx context.Context, executionID string, data *GeneralReportData) error
	SaveCapitalReport(ctx context.Context, executionID string, data *CapitalReportData) error
	SaveDealListReport(ctx context.Context, executionID string, data *DealListReportData) error
	SaveDivDispersionReport(ctx context.Context, executionID string, data *DivDispersionReportData) error
}

// ReportType represents the type of report
type ReportType string

const (
	ReportTypeGeneral       ReportType = "general"
	ReportTypeCapital       ReportType = "capital"
	ReportTypeDealList      ReportType = "deal_list"
	ReportTypeDivDispersion ReportType = "div_dispersion"
)

// Report represents a report entity stored in the database
type Report struct {
	ID             string          `json:"id"`
	ExecutionID    string          `json:"execution_id"`
	TSName         string          `json:"ts_name"`
	ReportType     ReportType      `json:"report_type"`
	Data           json.RawMessage `json:"data"`
	IdempotencyKey string          `json:"idempotency_key"`
	CreatedAt      time.Time       `json:"created_at"`
}

// GeneralReportData contains the data for general reports
type GeneralReportData struct {
	// Базовые метрики
	TotalProfit            float64   `json:"total_profit"`             // SUM(Deal.Profit)
	TotalCommission        float64   `json:"total_commission"`         // SUM(Deal.Commission)
	TotalCommissionPercent float64   `json:"total_commission_percent"` // SUM(Deal.Commission) / StartCapital * 100%
	TotalSlippage          float64   `json:"total_slippage"`           // SUM(Deal.Slippage)
	TotalSlippagePercent   float64   `json:"total_slippage_percent"`   // SUM(Deal.Slippage) / StartCapital * 100%
	ProfitPercent          float64   `json:"profit_percent"`           // (SUM(Deal.Profit) / StartCapital) * 100%
	TotalMFE               float64   `json:"total_mfe"`                // SUM(Deal.MFE)
	TotalMAE               float64   `json:"total_mae"`                // SUM(Deal.MAE)
	TotalMFEPercent        float64   `json:"total_mfe_percent"`        // SUM(Deal.MFERel) / StartCapital
	TotalMAEPercent        float64   `json:"total_mae_percent"`        // SUM(Deal.MAERel) / StartCapital
	AnnualReturn           float64   `json:"annual_return"`
	MonthlyReturn          float64   `json:"monthly_return"`
	DealCount              int       `json:"deal_count"`     // COUNT(Deals)
	AvgProfit              float64   `json:"avg_profit"`     // AVG(Deal.Profit)
	AvgProfitPercent       float64   `json:"avg_profit_percent"` // AVG(Deal.ProfitRel)

	// Выигрышные сделки
	WinCount           int     `json:"win_count"`            // COUNT(Deals WHERE Profit > 0)
	WinPercent         float64 `json:"win_percent"`          // WinCount / DealCount * 100%
	TotalWinProfit     float64 `json:"total_win_profit"`     // SUM(Deals WHERE Profit > 0)
	AvgWinProfit       float64 `json:"avg_win_profit"`       // AVG(Deals WHERE Profit > 0)
	AvgWinPercent      float64 `json:"avg_win_percent"`      // AVG(Deals WHERE Profit > 0).ProfitRel
	MaxConsecutiveWins int     `json:"max_consecutive_wins"` // Max consecutive Profit > 0

	// Убыточные сделки
	LoseCount            int     `json:"lose_count"`              // COUNT(Deals WHERE Profit < 0)
	LosePercent          float64 `json:"lose_percent"`            // LoseCount / DealCount * 100%
	TotalLoss            float64 `json:"total_loss"`              // SUM(Deals WHERE Profit < 0)
	AvgLoss              float64 `json:"avg_loss"`                // AVG(Deals WHERE Profit < 0)
	AvgLossPercent       float64 `json:"avg_loss_percent"`        // AVG(Deals WHERE Profit < 0).ProfitRel
	MaxConsecutiveLosses int     `json:"max_consecutive_losses"`   // Max consecutive Profit < 0

	// Продвинутые метрики
	MaxDrawdown            float64   `json:"max_drawdown"`              // MIN(capital)
	MaxDrawdownDate        time.Time `json:"max_drawdown_date"`         // Date at MIN(capital)
	MaxDrawdownPercent     float64   `json:"max_drawdown_percent"`      // (MAX(peak - capital) / peak) * 100%
	MaxDrawdownDatePercent time.Time `json:"max_drawdown_date_percent"` // Date of max drawdown percent
	FixedMaxDrawdown       float64   `json:"fixed_max_drawdown"`        // (peak - min) / peak * 100%
	FixedMaxDrawdownDate   time.Time `json:"fixed_max_drawdown_date"`   // Date of recovery

	ProfitFactor        float64 `json:"profit_factor"`         // ABS(TotalWinProfit / TotalLoss), 0 if TotalLoss = 0
	RecoveryFactor      float64 `json:"recovery_factor"`       // TotalProfit / MaxDrawdown, 0 if MaxDrawdown = 0
	FixedRecoveryFactor float64 `json:"fixed_recovery_factor"` // TotalProfit / FixedMaxDrawdown
	WinRate             float64 `json:"win_rate"`              // ABS(AvgWinProfit / AvgLoss), 0 if AvgLoss = 0

	SharpeRatio  float64 `json:"sharpe_ratio"`  // (avgDailyReturn - riskFreeRate/365) / stdDev
	SortinoRatio float64 `json:"sortino_ratio"` // Similar to Sharpe, but stdDev only of negative returns
}

// CapitalPoint represents a point on the capital curve
type CapitalPoint struct {
	Date          time.Time `json:"date"`
	Capital       float64   `json:"capital"`
	ProfitRub     float64   `json:"profit_rub"`
	ProfitPercent float64   `json:"profit_percent"`
}

// CapitalReportData contains the data for capital reports
type CapitalReportData struct {
	CapitalCurve []CapitalPoint `json:"capital_curve"`
}

// DealReportItem represents a single deal in a deal list report
type DealReportItem struct {
	Num          int       `json:"num"`
	Ticker       string    `json:"ticker"`
	Type         string    `json:"type"`
	InDate       time.Time `json:"in_date"`
	OutDate      time.Time `json:"out_date"`
	InPrice      float64   `json:"in_price"`
	OutPrice     float64   `json:"out_price"`
	Size         int64     `json:"size"`
	Commission   float64   `json:"commission"`
	Profit       float64   `json:"profit"`
	ProfitRel    float64   `json:"profit_rel"`
	Slippage     float64   `json:"slippage"`
	SlippageRel  float64   `json:"slippage_rel"`
	MFE          float64   `json:"mfe"`
	MFERel       float64   `json:"mfe_rel"`
	MFEDate      time.Time `json:"mfe_date"`
	MAE          float64   `json:"mae"`
	MAERel       float64   `json:"mae_rel"`
	MAEDate      time.Time `json:"mae_date"`
	DailyMFE     []float64 `json:"daily_mfe"`
	DailyMAE     []float64 `json:"daily_mae"`
}

// DealListReportData contains the data for deal list reports
type DealListReportData struct {
	Deals []DealReportItem `json:"deals"`
}

// DivDispersionItem represents an item in dividend dispersion report
type DivDispersionItem struct {
	DivProfitPercent  string `json:"div_profit_percent"`
	DivCountPercent   string `json:"div_count_percent"`
	DealProfitPercent string `json:"deal_profit_percent"`
	MFEPercent        string `json:"mfe_percent"`
}

// DivDispersionReportData contains the data for dividend dispersion reports
type DivDispersionReportData struct {
	Items []DivDispersionItem `json:"items"`
}

