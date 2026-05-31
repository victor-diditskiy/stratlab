package scenario

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ProgressionType определяет тип прогрессии параметра
type ProgressionType string

const (
	ProgressionAddition       ProgressionType = "addition"
	ProgressionMultiplicative ProgressionType = "multiplicative"
)

// StatusType определяет статус сценария
type StatusType string

const (
	StatusEnabled  StatusType = "enabled"
	StatusDisabled StatusType = "disabled"
)

// Parameter описывает параметр для варьирования
type Parameter struct {
	Name        string         `yaml:"name"`        // имя параметра
	Progression ProgressionType `yaml:"progression"` // тип прогрессии: plus или multiplicative
	Factor      float64        `yaml:"factor"`      // множитель шага
	StartValue  float64        `yaml:"start_value"` // начальное значение
	Iterations  int            `yaml:"iterations"`  // количество итераций
}

// Scenario описывает отдельный сценарий
type Scenario struct {
	Name          string      `yaml:"name"`           // имя сценария
	Status        StatusType  `yaml:"status"`         // enabled или disabled
	TradingSystem string      `yaml:"trading_system"` // имя ТС
	BaseConfig    string      `yaml:"base_config"`    // путь к базовому конфигу ТС
	Parameters    []Parameter `yaml:"parameters"`     // параметры для варьирования
}

// ScenarioConfig описывает конфигурацию сценария
type ScenarioConfig struct {
	Description        string     `yaml:"description"`         // описание сценария
	EnablePriceCache   bool       `yaml:"enable_price_cache"`  // включить кэширование цен
	PriceCacheWorkers  int        `yaml:"price_cache_workers"` // количество воркеров для прогрева кэша
	FromDate           string     `yaml:"from_date"`           // начальная дата периода
	ToDate             string     `yaml:"to_date"`             // конечная дата периода
	Scenarios          []Scenario `yaml:"scenarios"`           // список сценариев
}

// Load загружает конфигурацию сценария из YAML файла
func Load(path string) (*ScenarioConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read scenario config: %w", err)
	}

	var config ScenarioConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse scenario config: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid scenario config: %w", err)
	}

	return &config, nil
}

// Validate проверяет корректность конфигурации
func (c *ScenarioConfig) Validate() error {
	if c.Description == "" {
		return fmt.Errorf("description is required")
	}
	if len(c.Scenarios) == 0 {
		return fmt.Errorf("at least one scenario is required")
	}

	for i, s := range c.Scenarios {
		if s.Name == "" {
			return fmt.Errorf("scenario %d: name is required", i)
		}
		if s.TradingSystem == "" {
			return fmt.Errorf("scenario %d: trading_system is required", i)
		}
		if s.BaseConfig == "" {
			return fmt.Errorf("scenario %d: base_config is required", i)
		}
		for j, p := range s.Parameters {
			if p.Name == "" {
				return fmt.Errorf("scenario %d, parameter %d: name is required", i, j)
			}
			if p.Progression != ProgressionAddition && p.Progression != ProgressionMultiplicative {
				return fmt.Errorf("scenario %d, parameter %d: invalid progression '%s'", i, j, p.Progression)
			}
			if p.Iterations <= 0 {
				return fmt.Errorf("scenario %d, parameter %d: iterations must be greater than 0", i, j)
			}
		}
	}

	return nil
}

// GetEnabledScenarios возвращает только включенные сценарии
func (c *ScenarioConfig) GetEnabledScenarios() []Scenario {
	var enabled []Scenario
	for _, s := range c.Scenarios {
		if s.Status == StatusEnabled {
			enabled = append(enabled, s)
		}
	}
	return enabled
}