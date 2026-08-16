package multi_strategy

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
)

// MultiStrategyConfig конфигурация MultiStrategyTS.
// Содержит только капитал и список executionIDs для объединения.
type MultiStrategyConfig struct {
	StartCapital       float64  `yaml:"start_capital"`
	AbsoluteCommission *float64 `yaml:"absolute_commission"` // абсолютная комиссия за контракт
	ExecutionIDs       []string `yaml:"execution_ids"`
}

// Validate проверяет корректность конфига
func (c *MultiStrategyConfig) Validate() error {
	if c.StartCapital <= 0 {
		return fmt.Errorf("start_capital must be > 0, got %f", c.StartCapital)
	}
	if len(c.ExecutionIDs) == 0 {
		return fmt.Errorf("execution_ids must not be empty")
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

	var config MultiStrategyConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse multi_strategy config: %w", err)
	}

	return &config, nil
}
