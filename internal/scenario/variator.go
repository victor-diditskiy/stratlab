package scenario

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

	// Для типа both возвращаем индексы (количество = длине первого вложенного параметра)
	if param.Type == ParameterTypeBoth {
		if len(param.Params) == 0 {
			return []interface{}{}
		}
		firstParamValues := GenerateValues(param.Params[0])
		result := make([]interface{}, len(firstParamValues))
		for i := range firstParamValues {
			result[i] = i
		}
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

	// Конвертируем в interface{}
	result := make([]interface{}, len(values))
	for i, v := range values {
		result[i] = v
	}

	return result
}

// GetBothParamValues возвращает мапу имен вложенных параметров к их значениям
func GetBothParamValues(param Parameter) map[string][]any {
	result := make(map[string][]any)
	if param.Type != ParameterTypeBoth {
		return result
	}

	for _, nested := range param.Params {
		result[nested.Name] = GenerateValues(nested)
	}

	return result
}

// GenerateOrParamValues возвращает карту имя_параметра -> массив_значений для типа or
func GenerateOrParamValues(p Parameter) map[string][]any {
	result := make(map[string][]any)
	if p.Type != ParameterTypeOr {
		return result
	}

	for _, param := range p.OrParams {
		result[param.Name] = GenerateValues(param)
	}

	return result
}