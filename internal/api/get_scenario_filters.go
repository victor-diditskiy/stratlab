package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/victor-diditskiy/finam-downloader/internal/scenario"
)

// ScenarioFiltersResponse describes the API response for scenario filters
type ScenarioFiltersResponse struct {
	Scenarios []ScenarioFilter `json:"scenarios"`
}

// ScenarioFilter describes a single scenario with its parameters
type ScenarioFilter struct {
	Name          string      `json:"name"`
	TradingSystem string      `json:"trading_system"`
	Status        string      `json:"status"` // enabled/disabled
	Parameters    []Parameter `json:"parameters"`
}

// Parameter describes a scenario parameter
type Parameter struct {
	Name   string        `json:"name"`
	Type   string        `json:"type"` // "label" или "label_value"
	Values []interface{} `json:"values,omitempty"`
}

// classifyParameter determines the type of parameter based on its values
func classifyParameter(p scenario.Parameter) (string, []interface{}) {
	// progression: всегда label (без значений)
	if p.Type == scenario.ParameterTypeProgression {
		return "label", nil
	}

	// Все list-параметры возвращаются как label_value (frontend сам решит как отображать)
	return "label_value", p.Values
}

// flattenParameters рекурсивно собирает все параметры в плоский список
func flattenParameters(params []scenario.Parameter) []Parameter {
	var result []Parameter

	for _, p := range params {
		// Обрабатываем тип both
		if p.Type == scenario.ParameterTypeBoth && len(p.Params) > 0 {
			result = append(result, flattenParameters(p.Params)...)
			continue
		}

		// Обрабатываем тип or
		if p.Type == scenario.ParameterTypeOr && len(p.OrParams) > 0 {
			result = append(result, flattenParameters(p.OrParams)...)
			continue
		}

		// Обычный параметр
		paramType, values := classifyParameter(p)
		result = append(result, Parameter{
			Name:   p.Name,
			Type:   paramType,
			Values: values,
		})
	}

	return result
}

// loadScenarioConfigs loads all scenario config files from the scenario directory
func loadScenarioConfigs() ([]scenario.ScenarioConfig, error) {
	const scenarioDir = "config/scenario"

	entries, err := os.ReadDir(scenarioDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read scenario directory: %w", err)
	}

	var configs []scenario.ScenarioConfig

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}

		path := filepath.Join(scenarioDir, entry.Name())
		config, err := scenario.Load(path)
		if err != nil {
			return nil, fmt.Errorf("failed to load scenario config %s: %w", entry.Name(), err)
		}

		configs = append(configs, *config)
	}

	return configs, nil
}

// handleGetScenarioFilters returns all scenario parameters for filtering
func (s *Server) handleGetScenarioFilters(w http.ResponseWriter, r *http.Request) {
	configs, err := loadScenarioConfigs()
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to load scenario configs: %v", err), http.StatusInternalServerError)
		return
	}

	var response ScenarioFiltersResponse

	for _, config := range configs {
		for _, sc := range config.Scenarios {
			params := flattenParameters(sc.Parameters)

			response.Scenarios = append(response.Scenarios, ScenarioFilter{
				Name:          sc.Name,
				TradingSystem: sc.TradingSystem,
				Status:        string(sc.Status),
				Parameters:    params,
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		io.WriteString(w, fmt.Sprintf(`{"error": "%v"}`, err))
	}
}