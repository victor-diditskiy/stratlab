package scenario

import (
	"os"
	"testing"
)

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
						BaseConfig:    "config.yaml",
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