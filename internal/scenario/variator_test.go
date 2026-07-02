package scenario

import (
	"reflect"
	"testing"
)

func TestGenerateValues_Plus(t *testing.T) {
	param := Parameter{
		Name:        "allocation_per_position",
		Type:        ParameterTypeProgression,
		Progression: ProgressionAddition,
		Factor:      0.25,
		StartValue:  0.5,
		Iterations:  4,
	}

	values := GenerateValues(param)

	expected := []any{0.5, 0.75, 1.0, 1.25}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

func TestGenerateValues_Multiplicative(t *testing.T) {
	param := Parameter{
		Name:        "multiplier",
		Type:        ParameterTypeProgression,
		Progression: ProgressionMultiplicative,
		Factor:      0.1,
		StartValue:  1.0,
		Iterations:  3,
	}

	values := GenerateValues(param)

	expected := []any{1.0, 1.1, 1.2}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

func TestGenerateValues_OneIteration(t *testing.T) {
	param := Parameter{
		Name:        "test",
		Type:        ParameterTypeProgression,
		Progression: ProgressionAddition,
		Factor:      1.0,
		StartValue:  5.0,
		Iterations:  1,
	}

	values := GenerateValues(param)

	if len(values) != 1 {
		t.Errorf("expected 1 value, got %d", len(values))
	}
	if values[0] != 5.0 {
		t.Errorf("expected 5.0, got %v", values[0])
	}
}

func TestGenerateValues_ZeroFactor(t *testing.T) {
	param := Parameter{
		Name:        "test",
		Type:        ParameterTypeProgression,
		Progression: ProgressionAddition,
		Factor:      0.0,
		StartValue:  3.0,
		Iterations:  3,
	}

	values := GenerateValues(param)

	expected := []any{3.0, 3.0, 3.0}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

func TestGenerateValues_MultiplicativeWithZeroStart(t *testing.T) {
	param := Parameter{
		Name:        "test",
		Type:        ParameterTypeProgression,
		Progression: ProgressionMultiplicative,
		Factor:      0.5,
		StartValue:  0.0,
		Iterations:  3,
	}

	values := GenerateValues(param)

	expected := []any{0.0, 0.0, 0.0}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

func TestGenerateValues_List(t *testing.T) {
	param := Parameter{
		Name:   "keep_period",
		Type:   ParameterTypeList,
		Values: []any{30, 60, 90, 180, 365},
	}

	values := GenerateValues(param)

	expected := []any{30, 60, 90, 180, 365}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

func TestGenerateValues_ListWithBool(t *testing.T) {
	param := Parameter{
		Name:   "use_algo",
		Type:   ParameterTypeList,
		Values: []any{true, false},
	}

	values := GenerateValues(param)

	expected := []any{true, false}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

func TestGenerateValues_ListWithString(t *testing.T) {
	param := Parameter{
		Name:   "strategy",
		Type:   ParameterTypeList,
		Values: []any{"momentum", "reversal", "trend"},
	}

	values := GenerateValues(param)

	expected := []any{"momentum", "reversal", "trend"}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

// TestGenerateValues_NegativeFactor проверяет, что progression с отрицательным factor
// сохраняет порядок значений (не сортируется по возрастанию)
// Это важно для типа both, где параметры должны браться по соответствующим индексам
func TestGenerateValues_NegativeFactor(t *testing.T) {
	param := Parameter{
		Name:        "threshold",
		Type:        ParameterTypeProgression,
		Progression: ProgressionAddition,
		StartValue:  0,
		Factor:      -0.001,
		Iterations:  2,
	}

	values := GenerateValues(param)

	// Ожидаем [0, -0.001], а не [-0.001, 0]
	// Без сортировки: i=0 → 0 + 0*(-0.001) = 0, i=1 → 0 + 1*(-0.001) = -0.001
	expected := []any{0.0, -0.001}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}