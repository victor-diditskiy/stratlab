package trading_robot

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

type StrategyType string

const StrategyFuturesUniversalClassic StrategyType = "FuturesUniversalClassic"

func IsSupportedStrategyType(strategyType string) bool {
	return StrategyType(strategyType) == StrategyFuturesUniversalClassic
}

// RobotConfig — конфигурационный файл робота (R1.6).
// Верхний уровень — robot-метаданные; вложенный блок `config` — стратегическая
// конфигурация (FuturesUniversalClassicConfig), которая round-trip'ится через robots.config (JSONB).
type RobotConfig struct {
	AccountID    string                                        `yaml:"account_id" json:"account_id"`
	Name         string                                        `yaml:"name" json:"name"`
	StrategyType string                                        `yaml:"strategy_type" json:"strategy_type"`
	Symbol       string                                        `yaml:"symbol" json:"symbol"`
	Exchange     string                                        `yaml:"exchange,omitempty" json:"exchange,omitempty"`
	Config       *trading_system.FuturesUniversalClassicConfig `yaml:"config" json:"config"`
}

// LoadRobotConfig загружает RobotConfig из YAML-файла и валидирует robot-метаданные (R1.6, AC-HAPPY.1/3, AC-ERR.5).
func LoadRobotConfig(path string) (*RobotConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read robot config file: %w", err)
	}

	rc, err := decodeRobotConfig(data)
	if err != nil {
		return nil, err
	}

	if err := rc.Validate(); err != nil {
		return nil, err
	}

	return rc, nil
}

func decodeRobotConfig(data []byte) (*RobotConfig, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("failed to parse robot config: %w", err)
	}
	if len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("robot config must be a YAML mapping")
	}

	root := document.Content[0]
	var accountNode *yaml.Node
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == "account_id" {
			accountNode = root.Content[i+1]
			break
		}
	}
	if accountNode == nil {
		return nil, &types.ScopeError{Field: "account_id", Reason: "must be present"}
	}
	if accountNode.Kind != yaml.ScalarNode || accountNode.Tag != "!!str" {
		return nil, &types.ScopeError{Field: "account_id", Reason: "must be a string scalar"}
	}

	var rc RobotConfig
	if err := root.Decode(&rc); err != nil {
		return nil, fmt.Errorf("failed to decode robot config: %w", err)
	}
	if err := types.ValidateAccountID(rc.AccountID); err != nil {
		return nil, err
	}
	return &rc, nil
}

// Validate проверяет обязательные robot-метаданные (AC-HAPPY.3, AC-ERR.5).
func (rc *RobotConfig) Validate() error {
	if rc == nil {
		return fmt.Errorf("robot config is nil")
	}
	if err := types.ValidateAccountID(rc.AccountID); err != nil {
		return err
	}
	if err := types.ValidateName(rc.Name); err != nil {
		return err
	}
	if !IsSupportedStrategyType(rc.StrategyType) {
		return fmt.Errorf("unsupported robot strategy_type %q", rc.StrategyType)
	}
	if rc.Symbol == "" {
		return fmt.Errorf("robot symbol is required")
	}
	if rc.Config == nil {
		return fmt.Errorf("robot strategy config is required")
	}
	if err := rc.Config.Validate(); err != nil {
		return fmt.Errorf("invalid robot strategy config: %w", err)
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

// ParseConfigJSON восстанавливает FuturesUniversalClassicConfig из robots.config (JSONB) при перезапуске (R1.7, R1.8).
func ParseConfigJSON(raw json.RawMessage) (*trading_system.FuturesUniversalClassicConfig, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty strategy config JSON")
	}
	var cfg trading_system.FuturesUniversalClassicConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal strategy config: %w", err)
	}
	return &cfg, nil
}
