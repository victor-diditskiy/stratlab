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
	SaveGeneralReport(ctx context.Context, executionID string, data *GeneralReportData) error
	GetGeneralReport(ctx context.Context, executionID string) (*GeneralReportData, error)
	FindGeneralByV2(ctx context.Context, filters GeneralReportFiltersV2) ([]*GeneralReport, string, error)
	GetMetricDistribution(ctx context.Context, metricName string, filters GeneralReportFiltersV2, direction string) (*MetricDistribution, error)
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
	ID                string            `json:"id"`
	ExecutionID       string            `json:"execution_id"`
	TSName            string            `json:"ts_name"`
	ReportType        ReportType        `json:"report_type"`
	Data              json.RawMessage   `json:"data"`
	MetricsContext    *MetricsContext   `json:"metrics_context,omitempty"`
	MetricsProvenance MetricsProvenance `json:"metrics_provenance,omitempty"`
	IdempotencyKey    string            `json:"idempotency_key"`
	CreatedAt         time.Time         `json:"created_at"`
}

// GeneralReport contains general report data with metadata
type GeneralReport struct {
	ID                string                 `json:"id"`
	ExecutionID       string                 `json:"execution_id"`
	TSName            string                 `json:"ts_name"`
	IdempotencyKey    string                 `json:"idempotency_key"`
	CreatedAt         time.Time              `json:"created_at"`
	Data              GeneralReportData      `json:"data"`
	MetricsContext    *MetricsContext        `json:"metrics_context,omitempty"`
	MetricsProvenance MetricsProvenance      `json:"metrics_provenance,omitempty"`
	Parameters        map[string]interface{} `json:"parameters"`
}

// GeneralReportFilters defines filters for getting general reports
type GeneralReportFilters struct {
	ExecutionID string
	LabelNames  []string
	LabelValues []string
	TSName      string
	IDs         []string
	Limit       int
	Cursor      string // для keyset пагинации (created_at в RFC3339Nano)
}

type ValueFilter struct {
	LTE   *float64 `json:"lte"`
	GTE   *float64 `json:"gte"`
	Equal *float64 `json:"equal"`
}
type FilterByMetrics struct {
	// Базовые метрики
	ProfitPercent    *ValueFilter `json:"profit_percent"`
	AnnualReturn     *ValueFilter `json:"annual_return"`
	AvgProfitPercent *ValueFilter `json:"avg_profit_percent"`
	DealCount        *ValueFilter `json:"deal_count"`

	// Продвинутые метрики
	ProfitFactor            *ValueFilter `json:"profit_factor"`
	RecoveryFactor          *ValueFilter `json:"recovery_factor"`
	PayoffRatio             *ValueFilter `json:"payoff_ratio"`
	WinRate                 *ValueFilter `json:"win_rate"`
	MaxDrawdownPercent      *ValueFilter `json:"max_drawdown_percent"`
	FixedMaxDrawdownPercent *ValueFilter `json:"fixed_max_drawdown_percent"`
	MaxDrawdownPeriodDays   *ValueFilter `json:"max_drawdown_period_days"`
}

type FilterByPipelines struct {
	Pipelines []PipelineFilter
}

type PipelineFilter struct {
	Metrics    FilterByMetrics `json:"metrics"`
	Order      string          `json:"order"`
	Percentile float64         `json:"percentile"`
}

// GeneralReportFiltersV2 defines filters for getting general reports using JSONB parameters
type GeneralReportFiltersV2 struct {
	ExecutionID string
	Parameters  map[string][]interface{} // JSONB parameters to filter by: key=value pairs
	TSName      string
	IDs         []string
	Limit       int
	BatchSize   int // для keyset пагинации
	ByMetrics   *FilterByMetrics
	Cursor      string
	FromDate    *time.Time
	ToDate      *time.Time
}

// MetricDistribution contains distribution statistics for a metric
type MetricDistribution struct {
	UniqueCount int      `json:"unique_count"`
	Total       int      `json:"total"`
	Min         *float64 `json:"min"`
	Max         *float64 `json:"max"`
	P001        *float64 `json:"p001"`
	P005        *float64 `json:"p005"`
	P01         *float64 `json:"p01"`
	P05         *float64 `json:"p05"`
	P10         *float64 `json:"p10"`
	P15         *float64 `json:"p15"`
	P25         *float64 `json:"p25"`
	P35         *float64 `json:"p35"`
	P50         *float64 `json:"p50"`
	P65         *float64 `json:"p65"`
	P75         *float64 `json:"p75"`
	P85         *float64 `json:"p85"`
	P90         *float64 `json:"p90"`
	P95         *float64 `json:"p95"`
	P99         *float64 `json:"p99"`
	P995        *float64 `json:"p995"`
	P999        *float64 `json:"p999"`
}

// GeneralReportData contains the data for general reports
type GeneralReportData struct {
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
	AvgBars                *float64 `json:"avg_bars"`
	MedianBars             *float64 `json:"median_bars"`
	MinBars                *int     `json:"min_bars"`
	MaxBars                *int     `json:"max_bars"`

	// Выигрышные сделки
	WinCount           *int     `json:"win_count"`
	WinPercent         *float64 `json:"win_percent"`
	TotalWinProfit     *float64 `json:"total_win_profit"`
	AvgWinProfit       *float64 `json:"avg_win_profit"`
	AvgWinPercent      *float64 `json:"avg_win_percent"`
	MaxConsecutiveWins *int     `json:"max_consecutive_wins"`
	AvgWinBars         *float64 `json:"avg_win_bars"`

	// Убыточные сделки
	LoseCount            *int     `json:"lose_count"`
	LosePercent          *float64 `json:"lose_percent"`
	TotalLoss            *float64 `json:"total_loss"`
	AvgLoss              *float64 `json:"avg_loss"`
	AvgLossPercent       *float64 `json:"avg_loss_percent"`
	MaxConsecutiveLosses *int     `json:"max_consecutive_losses"`
	AvgLossBars          *float64 `json:"avg_loss_bars"`

	// Продвинутые метрики
	MaxDrawdown             *float64   `json:"max_drawdown"`
	MaxDrawdownDate         *time.Time `json:"max_drawdown_date"`
	MaxDrawdownPercent      *float64   `json:"max_drawdown_percent"`
	FixedMaxDrawdown        *float64   `json:"fixed_max_drawdown"`
	FixedMaxDrawdownPercent *float64   `json:"fixed_max_drawdown_percent"`
	FixedMaxDrawdownDate    *time.Time `json:"fixed_max_drawdown_date"`
	ConsecutiveLossDrag     *float64   `json:"consecutive_loss_drag"`

	// Максимальный период просадки
	MaxDrawdownPeriodDays  *int       `json:"max_drawdown_period_days"`
	MaxDrawdownPeriodStart *time.Time `json:"max_drawdown_period_start"`
	MaxDrawdownPeriodEnd   *time.Time `json:"max_drawdown_period_end"`

	ProfitFactor        *float64 `json:"profit_factor"`
	RecoveryFactor      *float64 `json:"recovery_factor"`
	FixedRecoveryFactor *float64 `json:"fixed_recovery_factor"`
	PayoffRatio         *float64 `json:"payoff_ratio"`

	SharpeRatio  *float64 `json:"sharpe_ratio"`
	SortinoRatio *float64 `json:"sortino_ratio"`
	CalmarRatio  *float64 `json:"calmar_ratio"`

	// Новые метрики
	WinLossRatio          *float64          `json:"win_loss_ratio"`
	MaxWinToAvgWin        *float64          `json:"max_win_to_avg_win"`
	AvgMFE                *float64          `json:"avg_mfe"`
	AvgMAE                *float64          `json:"avg_mae"`
	StdDev                *float64          `json:"std_dev"`
	StdNegativeDev        *float64          `json:"std_negative_dev"`
	Semideviation         *float64          `json:"semideviation"`
	UpsideSemideviation   *float64          `json:"upside_semideviation"`
	DownsideSemideviation *float64          `json:"downside_semideviation"`
	DeviationStability    *float64          `json:"deviation_stability"`
	BreakEvenCount        *int              `json:"break_even_count"`
	BreakEvenPercent      *float64          `json:"break_even_percent"`
	UnavailableReasons    map[string]string `json:"unavailable_reasons,omitempty"`
}

// CapitalPoint represents a point on the capital curve
type CapitalPoint struct {
	Date              time.Time `json:"date"`
	Capital           float64   `json:"capital"`
	ProfitRub         float64   `json:"profit_rub"`
	ProfitPercent     *float64  `json:"profit_percent"`
	UnavailableReason string    `json:"unavailable_reason,omitempty"`
}

// CapitalReportData contains the data for capital reports
type CapitalReportData struct {
	CapitalCurve []CapitalPoint `json:"capital_curve"`
}

// DealReportItem represents a single deal in a deal list report
type DealReportItem struct {
	Num         int       `json:"num"`
	Ticker      string    `json:"ticker"`
	Type        string    `json:"type"`
	InDate      time.Time `json:"in_date"`
	OutDate     time.Time `json:"out_date"`
	InPrice     float64   `json:"in_price"`
	OutPrice    float64   `json:"out_price"`
	Size        int64     `json:"size"`
	Commission  float64   `json:"commission"`
	Profit      float64   `json:"profit"`
	ProfitRel   float64   `json:"profit_rel"`
	Slippage    float64   `json:"slippage"`
	SlippageRel float64   `json:"slippage_rel"`
	MFE         float64   `json:"mfe"`
	MFERel      float64   `json:"mfe_rel"`
	MFEDate     time.Time `json:"mfe_date"`
	MAE         float64   `json:"mae"`
	MAERel      float64   `json:"mae_rel"`
	MAEDate     time.Time `json:"mae_date"`
	DailyMFE    []float64 `json:"daily_mfe"`
	DailyMAE    []float64 `json:"daily_mae"`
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
