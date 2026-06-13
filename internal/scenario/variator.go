package scenario

import "sort"

// GenerateValues генерирует массив значений для параметра на основе типа параметра
func GenerateValues(param Parameter) []interface{} {
	// По умолчанию тип progression
	if param.Type == "" {
		param.Type = ParameterTypeProgression
	}

	// Для типа list возвращаем значения напрямую
	if param.Type == ParameterTypeList {
		result := make([]interface{}, len(param.Values))
		copy(result, param.Values)
		return result
	}

	// Для типа progression генерируем значения
	values := make([]float64, param.Iterations)

	for i := 0; i < param.Iterations; i++ {
		switch param.Progression {
		case ProgressionAddition:
			values[i] = param.StartValue + float64(i)*param.Factor
		case ProgressionMultiplicative:
			values[i] = param.StartValue * (1 + param.Factor*float64(i))
		}
	}

	// Сортируем значения по возрастанию
	sort.Float64s(values)

	// Конвертируем в interface{}
	result := make([]interface{}, len(values))
	for i, v := range values {
		result[i] = v
	}

	return result
}