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
	ID             string          `json:"id"`
	ExecutionID    string          `json:"execution_id"`
	TSName         string          `json:"ts_name"`
	ReportType     ReportType      `json:"report_type"`
	Data           json.RawMessage `json:"data"`
	IdempotencyKey string          `json:"idempotency_key"`
	CreatedAt      time.Time       `json:"created_at"`
}

// GeneralReport contains general report data with metadata
type GeneralReport struct {
	ID             string                 `json:"id"`
	ExecutionID    string                 `json:"execution_id"`
	TSName         string                 `json:"ts_name"`
	IdempotencyKey string                 `json:"idempotency_key"`
	CreatedAt      time.Time              `json:"created_at"`
	Data           GeneralReportData      `json:"data"`
	Parameters     map[string]interface{} `json:"parameters"`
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
	UniqueCount int     `json:"unique_count"`
	Total       int     `json:"total"`
	Min         float64 `json:"min"`
	Max         float64 `json:"max"`
	P001        float64 `json:"p001"`
	P005        float64 `json:"p005"`
	P01         float64 `json:"p01"`
	P05         float64 `json:"p05"`
	P10         float64 `json:"p10"`
	P15         float64 `json:"p15"`
	P25         float64 `json:"p25"`
	P35         float64 `json:"p35"`
	P50         float64 `json:"p50"`
	P65         float64 `json:"p65"`
	P75         float64 `json:"p75"`
	P85         float64 `json:"p85"`
	P90         float64 `json:"p90"`
	P95         float64 `json:"p95"`
	P99         float64 `json:"p99"`
	P995        float64 `json:"p995"`
	P999        float64 `json:"p999"`
}

// GeneralReportData contains the data for general reports
type GeneralReportData struct {
	// Базовые метрики
	TotalProfit            float64 `json:"total_profit"`             // SUM(Deal.Profit)
	TotalCommission        float64 `json:"total_commission"`         // SUM(Deal.Commission)
	TotalCommissionPercent float64 `json:"total_commission_percent"` // SUM(Deal.Commission) / StartCapital * 100%
	TotalSlippage          float64 `json:"total_slippage"`           // SUM(Deal.Slippage)
	TotalSlippagePercent   float64 `json:"total_slippage_percent"`   // SUM(Deal.Slippage) / StartCapital * 100%
	ProfitPercent          float64 `json:"profit_percent"`           // (SUM(Deal.Profit) / StartCapital) * 100%
	TotalMFE               float64 `json:"total_mfe"`                // SUM(Deal.MFE)
	TotalMAE               float64 `json:"total_mae"`                // SUM(Deal.MAE)
	TotalMFEPercent        float64 `json:"total_mfe_percent"`        // SUM(Deal.MFERel) / StartCapital
	TotalMAEPercent        float64 `json:"total_mae_percent"`        // SUM(Deal.MAERel) / StartCapital
	AnnualReturn           float64 `json:"annual_return"`
	MonthlyReturn          float64 `json:"monthly_return"`
	DealCount              int     `json:"deal_count"`         // COUNT(Deals)
	AvgProfit              float64 `json:"avg_profit"`         // AVG(Deal.Profit)
	AvgProfitPercent       float64 `json:"avg_profit_percent"` // AVG(Deal.ProfitRel)
	AvgBars                int     `json:"avg_loss_bars"`      //
	MedianBars             int     `json:"median_bars"`        //
	MinBars                int     `json:"min_bars"`           //
	MaxBars                int     `json:"max_bars"`           //

	// Выигрышные сделки
	WinCount           int     `json:"win_count"`            // COUNT(Deals WHERE Profit > 0)
	WinPercent         float64 `json:"win_percent"`          // WinCount / DealCount * 100%
	TotalWinProfit     float64 `json:"total_win_profit"`     // SUM(Deals WHERE Profit > 0)
	AvgWinProfit       float64 `json:"avg_win_profit"`       // AVG(Deals WHERE Profit > 0)
	AvgWinPercent      float64 `json:"avg_win_percent"`      // AVG(Deals WHERE Profit > 0).ProfitRel
	MaxConsecutiveWins int     `json:"max_consecutive_wins"` // Max consecutive Profit > 0
	AvgWinBars         int     `json:"avg_win_bars"`         //

	// Убыточные сделки
	LoseCount            int     `json:"lose_count"`             // COUNT(Deals WHERE Profit < 0)
	LosePercent          float64 `json:"lose_percent"`           // LoseCount / DealCount * 100%
	TotalLoss            float64 `json:"total_loss"`             // SUM(Deals WHERE Profit < 0)
	AvgLoss              float64 `json:"avg_loss"`               // AVG(Deals WHERE Profit < 0)
	AvgLossPercent       float64 `json:"avg_loss_percent"`       // AVG(Deals WHERE Profit < 0).ProfitRel
	MaxConsecutiveLosses int     `json:"max_consecutive_losses"` // Max consecutive Profit < 0
	AvgLossBars          int     `json:"avg_loss_bars"`          //

	// Продвинутые метрики
	MaxDrawdown             float64   `json:"max_drawdown"`               // MAX(peak - trough) по кривой капитала
	MaxDrawdownDate         time.Time `json:"max_drawdown_date"`          // Date at max drawdown
	MaxDrawdownPercent      float64   `json:"max_drawdown_percent"`       // (maxDrawdown / peak) * 100%
	FixedMaxDrawdown        float64   `json:"fixed_max_drawdown"`         // MAX(|Profit|) среди убыточных сделок
	FixedMaxDrawdownPercent float64   `json:"fixed_max_drawdown_percent"` // (fixedMaxDrawdown / startCapital) * 100%
	FixedMaxDrawdownDate    time.Time `json:"fixed_max_drawdown_date"`    // Date of deal with max loss
	ConsecutiveLossDrag     float64   `json:"consecutive_loss_drag"`      // Доля прибыли, съедаемая худшей серией убытков max_consecutive_losses * avg_loss_percent * (-1)/profit_percent

	// Максимальный период просадки
	MaxDrawdownPeriodDays  int       `json:"max_drawdown_period_days"`  // Период просадки в днях (от пика до восстановления)
	MaxDrawdownPeriodStart time.Time `json:"max_drawdown_period_start"` // Дата достижения пика
	MaxDrawdownPeriodEnd   time.Time `json:"max_drawdown_period_end"`   // Дата восстановления

	ProfitFactor        float64 `json:"profit_factor"`         // ABS(TotalWinProfit / TotalLoss), 0 if TotalLoss = 0
	RecoveryFactor      float64 `json:"recovery_factor"`       // TotalProfit / MaxDrawdown, 0 if MaxDrawdown = 0
	FixedRecoveryFactor float64 `json:"fixed_recovery_factor"` // TotalProfit / FixedMaxDrawdown
	WinRate             float64 `json:"win_rate"`              // ABS(AvgWinProfit / AvgLoss), 0 if AvgLoss = 0

	SharpeRatio  float64 `json:"sharpe_ratio"`  // (avgDailyReturn - riskFreeRate/365) / stdDev
	SortinoRatio float64 `json:"sortino_ratio"` // Similar to Sharpe, but stdDev only of negative returns
	CalmarRatio  float64 `json:"calmar_ratio"`  // AnnualReturn / MaxDrawdown3Y

	// Новые метрики
	WinLossRatio          float64 `json:"win_loss_ratio"`         // winCount / loseCount
	MathExpectation       float64 `json:"math_expectation"`       // AvgProfit (то же что и avg_profit, для совместимости)
	MaxWinToAvgWin        float64 `json:"max_win_to_avg_win"`     // MaxWin / AvgWinProfit
	AvgMFE                float64 `json:"avg_mfe"`                // totalMFE / dealCount
	AvgMAE                float64 `json:"avg_mae"`                // totalMAE / dealCount
	StdDev                float64 `json:"std_dev"`                // Стандартное отклонение дневных доходностей
	StdNegativeDev        float64 `json:"std_negative_dev"`       // Стандартное отклонение только отрицательных дневных доходностей
	Semideviation         float64 `json:"semideviation"`          // Полуотклонение
	UpsideSemideviation   float64 `json:"upside_semideviation"`   // Верхняя Полуотклонение
	DownsideSemideviation float64 `json:"downside_semideviation"` // Нижняя Полуотклонение
	DeviationStability    float64 `json:"deviation_stability"`    // Коэффициент стабильности (upside/downside)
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
