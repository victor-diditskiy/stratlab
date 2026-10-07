package store

import (
	"context"
	"time"
)

// ExecutionStoreInterface defines the interface for execution store operations
type ExecutionStoreInterface interface {
	CreateExecution(ctx context.Context, exec *TradingSystemExecution) (*TradingSystemExecution, error)
	GetExecutionByIdempotencyKey(ctx context.Context, tsName string, key string) (*TradingSystemExecution, error)
	GetExecutionByID(ctx context.Context, id string) (*TradingSystemExecution, error)
	UpdateExecution(ctx context.Context, exec *TradingSystemExecution) error
	DeleteBatch(ctx context.Context, ids []string) (int, error)
	FindBy(ctx context.Context, filters ExecutionFilters) ([]*TradingSystemExecution, error)
}

// ExecutionFilters defines filters for getting executions
type ExecutionFilters struct {
	ExecutionIDs   []string
	IdempotencyKey string
	Parameters     map[string][]interface{} // JSONB parameters filter: key -> values
	TSName         string
	Limit          int
}

type TradingSystemExecution struct {
	ID                     string                 `json:"id"`
	TSName                 string                 `json:"ts_name"`
	IdempotencyKey         string                 `json:"idempotency_key"`
	FromDate               time.Time              `json:"from_date"`
	ToDate                 time.Time              `json:"to_date"`
	TotalDeals             int                    `json:"total_deals"`
	ProfitRel              *float64               `json:"profit_rel"`
	ResultFingerprint      string                 `json:"result_fingerprint,omitempty"`
	CreatedAt              time.Time              `json:"created_at"`
	Parameters             map[string]interface{} `json:"parameters"`
	MetricsContractVersion MetricsContractVersion `json:"metrics_contract_version,omitempty"`
	MetricsContext         *MetricsContext        `json:"metrics_context,omitempty"`
	MetricsProvenance      MetricsProvenance      `json:"metrics_provenance,omitempty"`

	// Метрики из general report
	AnnualReturn     *float64 `json:"annual_return"`
	AvgProfitPercent *float64 `json:"avg_profit_percent"`
	ProfitFactor     *float64 `json:"profit_factor"`
	MaxDrawdown      *float64 `json:"max_drawdown"`
	DealCount        *int     `json:"deal_count"`
}
