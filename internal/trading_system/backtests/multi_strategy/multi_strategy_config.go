package multi_strategy

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"math"
	"os"
	"time"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

// MultiStrategyConfig конфигурация MultiStrategyTS.
// Задаёт капитал, распределение бюджета и список executionIDs для объединения.
type MultiStrategyConfig struct {
	StartCapital          float64    `yaml:"start_capital"`
	AllocationPerPosition float64    `yaml:"allocation_per_position"`
	RiskFreeRate          *float64   `yaml:"risk_free_rate" scenario:"name=risk_free_rate,type=float64"`
	DateFrom              *time.Time `yaml:"date_from" scenario:"name=date_from,type=time.Time"`
	DateTo                *time.Time `yaml:"date_to" scenario:"name=date_to,type=time.Time"`
	AbsoluteCommission    *float64   `yaml:"absolute_commission"` // абсолютная комиссия за контракт
	ExecutionIDs          []string   `yaml:"execution_ids"`
}

func (c *MultiStrategyConfig) ReportMetricsConfig() trading_system.MetricsConfigValues {
	if c == nil {
		return trading_system.MetricsConfigValues{}
	}
	capital := c.StartCapital
	return trading_system.MetricsConfigValues{RiskFreeRate: c.RiskFreeRate, StartCapital: &capital, From: c.DateFrom, To: c.DateTo}
}

// Validate проверяет корректность конфига
func (c *MultiStrategyConfig) Validate() error {
	if c.StartCapital <= 0 {
		return fmt.Errorf("start_capital must be > 0, got %f", c.StartCapital)
	}
	if len(c.ExecutionIDs) == 0 {
		return fmt.Errorf("execution_ids must not be empty")
	}
	if c.AllocationPerPosition <= 0 || math.IsNaN(c.AllocationPerPosition) || math.IsInf(c.AllocationPerPosition, 0) {
		return fmt.Errorf("allocation_per_position must be finite and > 0")
	}
	return nil
}

func (m *MultiStrategyConfig) GenerateKey() (string, map[string]interface{}, error) {
	return "7c9eedc2-ff83-4a12-9c36-a1d1316c07e3", nil, nil
}

// loadMultiStrategyConfig загружает MultiStrategyConfig из файла
func loadMultiStrategyConfig(path string) (*MultiStrategyConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read multi_strategy config: %w", err)
	}

	config := MultiStrategyConfig{AllocationPerPosition: 1}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse multi_strategy config: %w", err)
	}

	return &config, nil
}
