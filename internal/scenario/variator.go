package scenario

import "sort"

// GenerateValues генерирует массив значений для параметра на основе типа прогрессии
func GenerateValues(param Parameter) []float64 {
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

	return values
}