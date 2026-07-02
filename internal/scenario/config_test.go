package scenario

import (
	"os"
	"strings"
	"testing"
)

// Тест для Load - валидный файл без параметров
func TestLoad_NoParameters(t *testing.T) {
	content := `
description: Test scenario
scenarios:
  - name: Test scenario
    status: enabled
    trading_system: div_farming
`
	tmpFile, err := os.CreateTemp("", "scenario_*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	config, err := Load(tmpFile.Name())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if config.Description != "Test scenario" {
		t.Errorf("expected description 'Test scenario', got %q", config.Description)
	}
}

// Тест для Load - файл с несколькими сценариями
func TestLoad_MultipleScenarios(t *testing.T) {
	content := `
description: Multiple scenarios test
scenarios:
  - name: Scenario 1
    status: enabled
    trading_system: ts1
    parameters:
      - name: param1
        progression: addition
        factor: 0.1
        start_value: 0.5
        iterations: 3
  - name: Scenario 2
    status: disabled
    trading_system: ts2
`
	tmpFile, err := os.CreateTemp("", "scenario_*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	config, err := Load(tmpFile.Name())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(config.Scenarios) != 2 {
		t.Errorf("expected 2 scenarios, got %d", len(config.Scenarios))
	}
}

func TestLoad(t *testing.T) {
	content := `
description: Test scenario
scenarios:
  - name: Test scenario
    status: enabled
    trading_system: div_farming
    base_config: "config/trading_systems/div_farming.yaml"
    parameters:
      - name: allocation_per_position
        progression: addition
        factor: 0.25
        start_value: 0.5
        iterations: 4
`
	tmpFile, err := os.CreateTemp("", "scenario_*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	config, err := Load(tmpFile.Name())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if config.Description != "Test scenario" {
		t.Errorf("expected description 'Test scenario', got %q", config.Description)
	}
	if len(config.Scenarios) != 1 {
		t.Errorf("expected 1 scenario, got %d", len(config.Scenarios))
	}
}

func TestScenarioConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  ScenarioConfig
		wantErr bool
	}{
		{
			name: "valid config",
			config: ScenarioConfig{
				Description: "Test",
				Scenarios: []Scenario{
					{
						Name:          "test",
						TradingSystem: "div_farming",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "missing description",
			config: ScenarioConfig{
				Description: "",
			},
			wantErr: true,
		},
		{
			name: "empty scenarios",
			config: ScenarioConfig{
				Description: "Test",
				Scenarios:   []Scenario{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestScenarioConfig_GetEnabledScenarios(t *testing.T) {
	config := ScenarioConfig{
		Scenarios: []Scenario{
			{Name: "enabled1", Status: StatusEnabled},
			{Name: "disabled", Status: StatusDisabled},
			{Name: "enabled2", Status: StatusEnabled},
		},
	}

	enabled := config.GetEnabledScenarios()
	if len(enabled) != 2 {
		t.Errorf("expected 2 enabled scenarios, got %d", len(enabled))
	}
	if enabled[0].Name != "enabled1" || enabled[1].Name != "enabled2" {
		t.Errorf("unexpected scenario order")
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "scenario_*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString("invalid: yaml: content: ["); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	_, err = Load(tmpFile.Name())
	if err == nil {
		t.Error("Load() expected error for invalid YAML")
	}
}

func TestScenarioConfig_Validate_MissingScenarioName(t *testing.T) {
	config := ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{Name: "", TradingSystem: "ts"},
		},
	}

	err := config.Validate()
	if err == nil {
		t.Error("Expected error for missing scenario name")
	}
	if !contains(err.Error(), "name is required") {
		t.Errorf("Expected 'name is required' error, got %v", err)
	}
}

func TestScenarioConfig_Validate_MissingTradingSystem(t *testing.T) {
	config := ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{Name: "test", TradingSystem: ""},
		},
	}

	err := config.Validate()
	if err == nil {
		t.Error("Expected error for missing trading_system")
	}
	if !contains(err.Error(), "trading_system is required") {
		t.Errorf("Expected 'trading_system is required' error, got %v", err)
	}
}

func TestScenarioConfig_Validate_MissingParamName(t *testing.T) {
	config := ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				TradingSystem: "ts",
				Parameters: []Parameter{
					{Name: "", Progression: ProgressionAddition, Iterations: 1},
				},
			},
		},
	}

	err := config.Validate()
	if err == nil {
		t.Error("Expected error for missing param name")
	}
	if !contains(err.Error(), "parameter") && !contains(err.Error(), "name is required") {
		t.Errorf("Expected 'parameter name is required' error, got %v", err)
	}
}

func TestScenarioConfig_Validate_InvalidProgression(t *testing.T) {
	config := ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				TradingSystem: "ts",
				Parameters: []Parameter{
					{Name: "param", Progression: "invalid", Iterations: 1},
				},
			},
		},
	}

	err := config.Validate()
	if err == nil {
		t.Error("Expected error for invalid progression")
	}
	if !contains(err.Error(), "invalid progression") {
		t.Errorf("Expected 'invalid progression' error, got %v", err)
	}
}

func TestScenarioConfig_Validate_InvalidIterations(t *testing.T) {
	config := ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				TradingSystem: "ts",
				Parameters: []Parameter{
					{Name: "param", Progression: ProgressionAddition, Iterations: 0},
				},
			},
		},
	}

	err := config.Validate()
	if err == nil {
		t.Error("Expected error for invalid iterations")
	}
	if !contains(err.Error(), "iterations") {
		t.Errorf("Expected 'iterations' error, got %v", err)
	}
}

func TestLoad_NonExistentFile(t *testing.T) {
	_, err := Load("/non/existent/path.yaml")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestParameterBothValidation(t *testing.T) {
	config := ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				TradingSystem: "ts",
				Parameters: []Parameter{
					{
						Name: "both_param",
						Type: ParameterTypeBoth,
						Params: []Parameter{
							{Name: "param1", Type: ParameterTypeList, Values: []any{1, 2, 3}},
							{Name: "param2", Type: ParameterTypeProgression, Progression: ProgressionAddition, StartValue: 5, Factor: 5, Iterations: 3},
						},
					},
				},
			},
		},
	}

	err := config.Validate()
	if err != nil {
		t.Errorf("Expected valid config, got error: %v", err)
	}
}

func TestParameterBothValidationError_EmptyParams(t *testing.T) {
	config := ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				TradingSystem: "ts",
				Parameters: []Parameter{
					{
						Name: "both_param",
						Type: ParameterTypeBoth,
						Params: []Parameter{},
					},
				},
			},
		},
	}

	err := config.Validate()
	if err == nil {
		t.Error("Expected error for empty params in 'both' type")
	}
	if !contains(err.Error(), "params cannot be empty") {
		t.Errorf("Expected 'params cannot be empty' error, got %v", err)
	}
}

func TestParameterBothValidationError_DifferentValueCounts(t *testing.T) {
	config := ScenarioConfig{
		Description: "Test",
		Scenarios: []Scenario{
			{
				Name:          "test",
				TradingSystem: "ts",
				Parameters: []Parameter{
					{
						Name: "both_param",
						Type: ParameterTypeBoth,
						Params: []Parameter{
							{Name: "param1", Type: ParameterTypeList, Values: []any{1, 2, 3}},
							{Name: "param2", Type: ParameterTypeList, Values: []any{1, 2}},
						},
					},
				},
			},
		},
	}

	err := config.Validate()
	if err == nil {
		t.Error("Expected error for different value counts in 'both' type")
	}
	if !contains(err.Error(), "has") && !contains(err.Error(), "values") {
		t.Errorf("Expected error about different value counts, got %v", err)
	}
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
