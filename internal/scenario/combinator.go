package scenario

import (
	"fmt"
)

// Combination представляет одну комбинацию параметров
type Combination struct {
	Code   string              // код комбинации: "name1=val1\nname2=val2"
	Params map[string]any // маппинг имени параметра к значению
}

// BuildCombinationsWithValues строит комбинации с предварительно вычисленными значениями
func BuildCombinationsWithValues(params []Parameter) []Combination {
	if len(params) == 0 {
		return []Combination{
			{Code: "base", Params: map[string]any{}},
		}
	}

	// Вычисляем значения для каждого параметра
	values := make(map[string][]any)
	for _, p := range params {
		values[p.Name] = GenerateValues(p)
	}

	result := make([]Combination, 0)
	buildRecursive(params, 0, make(map[string]any), &result, values)

	return result
}

// buildRecursive рекурсивно генерирует все комбинации
func buildRecursive(params []Parameter, index int, current map[string]any, result *[]Combination, values map[string][]any) {
	if index == len(params) {
		code := buildCode(current, params)
		// Копируем map
		paramsCopy := make(map[string]any)
		for k, v := range current {
			paramsCopy[k] = v
		}
		*result = append(*result, Combination{Code: code, Params: paramsCopy})
		return
	}

	param := params[index]
	paramValues := values[param.Name]

	for _, val := range paramValues {
		current[param.Name] = val
		buildRecursive(params, index+1, current, result, values)
	}
}

// buildCode строит код комбинации из мапы с учётом порядка параметров
func buildCode(params map[string]any, paramOrder []Parameter) string {
	if len(params) == 0 {
		return "base"
	}

	result := ""
	first := true
	for _, p := range paramOrder {
		if val, ok := params[p.Name]; ok {
			if !first {
				result += "\n"
			}
			result += fmt.Sprintf("%s=%v", p.Name, val)
			first = false
		}
	}
	return result
}
