package trading_robot

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
)

// RobotConfig — конфигурационный файл робота (R1.6).
// Верхний уровень — robot-метаданные; вложенный блок `config` — стратегическая
// конфигурация (FuturesSimpleConfig), которая round-trip'ится через robots.config (JSONB).
type RobotConfig struct {
	Name         string                              `yaml:"name" json:"name"`
	StrategyType string                              `yaml:"strategy_type" json:"strategy_type"`
	Symbol       string                              `yaml:"symbol" json:"symbol"`
	Exchange     string                              `yaml:"exchange,omitempty" json:"exchange,omitempty"`
	Config       *trading_system.FuturesSimpleConfig `yaml:"config" json:"config"`
}

// LoadRobotConfig загружает RobotConfig из YAML-файла и валидирует robot-метаданные (R1.6, AC-HAPPY.1/3, AC-ERR.5).
func LoadRobotConfig(path string) (*RobotConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read robot config file: %w", err)
	}

	var rc RobotConfig
	if err := yaml.Unmarshal(data, &rc); err != nil {
		return nil, fmt.Errorf("failed to parse robot config: %w", err)
	}

	if err := rc.Validate(); err != nil {
		return nil, err
	}

	return &rc, nil
}

// Validate проверяет обязательные robot-метаданные (AC-HAPPY.3, AC-ERR.5).
func (rc *RobotConfig) Validate() error {
	if rc == nil {
		return fmt.Errorf("robot config is nil")
	}
	if rc.Name == "" {
		return fmt.Errorf("robot name is required")
	}
	if rc.StrategyType == "" {
		return fmt.Errorf("robot strategy_type is required")
	}
	if rc.Symbol == "" {
		return fmt.Errorf("robot symbol is required")
	}
	if rc.Config == nil {
		return fmt.Errorf("robot strategy config is required")
	}
	return nil
}

// DefaultExchange при необходимости подставляет исполнительную площадку по умолчанию ("finam").
func (rc *RobotConfig) DefaultExchange() string {
	if rc.Exchange == "" {
		return "finam"
	}
	return rc.Exchange
}

// ConfigJSON маршалит стратегическую конфигурацию в JSON для robots.config (R1.7).
func (rc *RobotConfig) ConfigJSON() (json.RawMessage, error) {
	if rc.Config == nil {
		return nil, nil
	}
	data, err := json.Marshal(rc.Config)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal strategy config: %w", err)
	}
	return data, nil
}

// ParseConfigJSON восстанавливает FuturesSimpleConfig из robots.config (JSONB) при перезапуске (R1.7, R1.8).
func ParseConfigJSON(raw json.RawMessage) (*trading_system.FuturesSimpleConfig, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty strategy config JSON")
	}
	var cfg trading_system.FuturesSimpleConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal strategy config: %w", err)
	}
	return &cfg, nil
}
