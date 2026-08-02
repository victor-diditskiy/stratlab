package store

import (
	"context"
	"time"
)

// FeatureName представляет имя параметра (фичи)
type FeatureName string

// Features хранит важность фичей для всех метрик
// map[MetricName]map[FeatureName]int
type Features map[FeatureName]int

// FeatureImportanceFilters определяет фильтры для поиска feature importance
type FeatureImportanceFilters struct {
	TSName       string
	Type         string
	MetricName   string
	Distribution string
	Parameters   map[string][]interface{} // JSONB параметры
}

// FeatureImportance представляет сущность feature importance в БД
type FeatureImportance struct {
	ID             string                   `json:"id"`
	TSName         string                   `json:"ts_name"`
	Type           string                   `json:"type"`
	MetricName     string                   `json:"metric_name"`
	Parameters     map[string][]interface{} `json:"parameters"`
	Distribution   string                   `json:"distribution"`
	Data           Features                 `json:"data"`
	ExecutionCount int                      `json:"execution_count"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
}

// FeatureImportanceStoreInterface определяет интерфейс для работы с feature importance
type FeatureImportanceStoreInterface interface {
	// SaveFeatureImportance сохраняет или обновляет feature importance
	SaveFeatureImportance(ctx context.Context, fi *FeatureImportance) error

	// GetFeatureImportance возвращает feature importance по фильтрам
	GetFeatureImportance(ctx context.Context, filters FeatureImportanceFilters) (*FeatureImportance, error)
}
