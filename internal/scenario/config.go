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

// ParameterType определяет тип параметра
type ParameterType string

const (
	ParameterTypeProgression ParameterType = "progression"
	ParameterTypeList        ParameterType = "list"
	ParameterTypeBoth        ParameterType = "both"
	ParameterTypeOr           ParameterType = "or"
)

// StatusType определяет статус сценария
type StatusType string

const (
	StatusEnabled  StatusType = "enabled"
	StatusDisabled StatusType = "disabled"
)

// Parameter описывает параметр для варьирования
type Parameter struct {
	Name        string          `yaml:"name"`        // имя параметра
	Type        ParameterType   `yaml:"type"`        // тип: progression (default) или list или both или or
	Progression ProgressionType `yaml:"progression"` // тип прогрессии: addition или multiplicative (только для type=progression)
	Factor      float64         `yaml:"factor"`      // множитель шага (только для type=progression)
	StartValue  float64         `yaml:"start_value"` // начальное значение (только для type=progression)
	Iterations  int             `yaml:"iterations"`  // количество итераций (только для type=progression)
	Values      []interface{}   `yaml:"value"`       // фиксированный список значений (только для type=list)
	Params      []Parameter     `yaml:"params"`      // вложенные параметры (только для type=both)
	OrParams    []Parameter     `yaml:"or"`         // вложенные параметры (только для type=or)
}

// Scenario описывает отдельный сценарий
type Scenario struct {
	Name          string      `yaml:"name"`           // имя сценария
	Status        StatusType  `yaml:"status"`         // enabled или disabled
	TradingSystem string      `yaml:"trading_system"` // имя ТС
	Parameters    []Parameter `yaml:"parameters"`     // параметры для варьирования
}

// ScenarioConfig описывает конфигурацию сценария
type ScenarioConfig struct {
	Description            string     `yaml:"description"`              // описание сценария
	PriceCache             *string    `yaml:"price_cache"`             // nil - не прогревать кэш, "default" - кэш тикеров, "futures" - + кэш склеенных цен
	PriceCacheWorkers     int        `yaml:"price_cache_workers"`     // количество воркеров для прогрева кэша
	CombinationWorkers    int        `yaml:"combination_workers"`     // количество воркеров для выполнения прогонов (по умолчанию 1 - последовательно)
	DateFrom              string     `yaml:"date_from"`                // начальная дата периода
	DateTo                string     `yaml:"date_to"`                  // конечная дата периода
	Scenarios             []Scenario `yaml:"scenarios"`               // список сценариев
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
		for j, p := range s.Parameters {
			if p.Name == "" {
				return fmt.Errorf("scenario %d, parameter %d: name is required", i, j)
			}
			// Проверка типа параметра
			if p.Type == "" {
				p.Type = ParameterTypeProgression // значение по умолчанию
			}
			if p.Type != ParameterTypeProgression && p.Type != ParameterTypeList && p.Type != ParameterTypeBoth && p.Type != ParameterTypeOr {
				return fmt.Errorf("scenario %d, parameter %d: invalid type '%s'", i, j, p.Type)
			}

			if p.Type == ParameterTypeProgression {
				if p.Progression != ProgressionAddition && p.Progression != ProgressionMultiplicative {
					return fmt.Errorf("scenario %d, parameter %d: invalid progression '%s'", i, j, p.Progression)
				}
				if p.Iterations <= 0 {
					return fmt.Errorf("scenario %d, parameter %d: iterations must be greater than 0", i, j)
				}
			}
			if p.Type == ParameterTypeList {
				if len(p.Values) == 0 {
					return fmt.Errorf("scenario %d, parameter %d: values cannot be empty for type list", i, j)
				}
			}
			if p.Type == ParameterTypeBoth {
				if len(p.Params) == 0 {
					return fmt.Errorf("scenario %d, parameter %d: params cannot be empty for type both", i, j)
				}
				// Проверяем, что все вложенные параметры имеют одинаковое количество значений
				var expectedLen int = -1
				for k, nested := range p.Params {
					if nested.Name == "" {
						return fmt.Errorf("scenario %d, parameter %d, nested %d: name is required", i, j, k)
					}
					nestedLen := len(GenerateValues(nested))
					if expectedLen == -1 {
						expectedLen = nestedLen
					} else if nestedLen != expectedLen {
						return fmt.Errorf("scenario %d, parameter %d: nested parameter '%s' has %d values, expected %d", i, j, nested.Name, nestedLen, expectedLen)
					}
				}
			}
			if p.Type == ParameterTypeOr {
				if len(p.OrParams) == 0 {
					return fmt.Errorf("scenario %d, parameter %d: or cannot be empty for type or", i, j)
				}
				// Проверяем, что вложенные параметры не содержат тип 'or'
				for k, nested := range p.OrParams {
					if nested.Name == "" {
						return fmt.Errorf("scenario %d, parameter %d, or param %d: name is required", i, j, k)
					}
					if nested.Type == ParameterTypeOr {
						return fmt.Errorf("scenario %d, parameter %d, or param %d: nested 'or' is not allowed", i, j, k)
					}
				}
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
