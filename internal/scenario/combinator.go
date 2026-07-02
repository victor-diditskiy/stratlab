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
	// Для типа "both" и "or" значения не нужны, так как они раскрываются отдельно
	values := make(map[string][]any)
	for _, p := range params {
		if p.Type == ParameterTypeBoth || p.Type == ParameterTypeOr {
			continue // пропускаем "both" и "or" параметры
		}
		values[p.Name] = GenerateValues(p)
	}

	result := make([]Combination, 0)
	buildRecursive(params, 0, make(map[string]any), &result, values)

	return result
}

// expandParamsWithBoth возвращает плоский список параметров, заменяя "both" на вложенные параметры
func expandParamsWithBoth(params []Parameter) []Parameter {
	result := make([]Parameter, 0, len(params))
	for _, p := range params {
		if p.Type == ParameterTypeBoth {
			// Добавляем все вложенные параметры вместо "both"
			result = append(result, p.Params...)
		} else {
			result = append(result, p)
		}
	}
	return result
}

// expandParamsWithOr возвращает плоский список параметров, заменяя "or" на вложенные параметры
func expandParamsWithOr(params []Parameter) []Parameter {
	result := make([]Parameter, 0, len(params))
	for _, p := range params {
		if p.Type == ParameterTypeOr {
			result = append(result, p.OrParams...)
		} else {
			result = append(result, p)
		}
	}
	return result
}

// buildRecursive рекурсивно генерирует все комбинации
func buildRecursive(params []Parameter, index int, current map[string]any, result *[]Combination, values map[string][]any) {
	if index == len(params) {
		// Расширяем параметры: заменяем "or" и "both" на вложенные параметры
		expandedParams := expandParamsWithOr(params)
		expandedParams = expandParamsWithBoth(expandedParams)
		code := buildCode(current, expandedParams)
		// Копируем map
		paramsCopy := make(map[string]any)
		for k, v := range current {
			paramsCopy[k] = v
		}
		*result = append(*result, Combination{Code: code, Params: paramsCopy})
		return
	}

	param := params[index]

	// Обработка типа "both" - раскрываем вложенные параметры
	if param.Type == ParameterTypeBoth {
		bothValues := GetBothParamValues(param)
		// Используем количество значений первого вложенного параметра
		var iterCount int
		for _, v := range bothValues {
			iterCount = len(v)
			break
		}

		for i := 0; i < iterCount; i++ {
			// Добавляем все вложенные параметры с соответствующими значениями по индексу
			for name, vals := range bothValues {
				current[name] = vals[i]
			}
			buildRecursive(params, index+1, current, result, values)
		}
		return
	}

	// Обработка типа "or" - генерируем отдельные комбинации для каждого вложенного параметра
	if param.Type == ParameterTypeOr {
		orValues := GenerateOrParamValues(param)
		// Для каждого вложенного параметра создаём отдельные комбинации
		for name, vals := range orValues {
			for _, val := range vals {
				// Создаём новую комбинацию только с этим параметром
				currentCopy := make(map[string]any)
				for k, v := range current {
					currentCopy[k] = v
				}
				currentCopy[name] = val
				// Продолжаем с остальными параметрами после or
				buildRecursive(params, index+1, currentCopy, result, values)
			}
		}
		return
	}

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
