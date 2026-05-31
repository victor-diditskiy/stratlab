package scenario

import (
	"reflect"
	"testing"
)

func TestGenerateValues_Plus(t *testing.T) {
	param := Parameter{
		Name:        "allocation_per_position",
		Progression: ProgressionAddition,
		Factor:      0.25,
		StartValue:  0.5,
		Iterations:  4,
	}

	values := GenerateValues(param)

	expected := []float64{0.5, 0.75, 1.0, 1.25}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

func TestGenerateValues_Multiplicative(t *testing.T) {
	param := Parameter{
		Name:        "multiplier",
		Progression: ProgressionMultiplicative,
		Factor:      0.1,
		StartValue:  1.0,
		Iterations:  3,
	}

	values := GenerateValues(param)

	expected := []float64{1.0, 1.1, 1.2}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

func TestGenerateValues_OneIteration(t *testing.T) {
	param := Parameter{
		Name:        "test",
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
		t.Errorf("expected 5.0, got %f", values[0])
	}
}

func TestGenerateValues_ZeroFactor(t *testing.T) {
	param := Parameter{
		Name:        "test",
		Progression: ProgressionAddition,
		Factor:      0.0,
		StartValue:  3.0,
		Iterations:  3,
	}

	values := GenerateValues(param)

	expected := []float64{3.0, 3.0, 3.0}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}

func TestGenerateValues_MultiplicativeWithZeroStart(t *testing.T) {
	param := Parameter{
		Name:        "test",
		Progression: ProgressionMultiplicative,
		Factor:      0.5,
		StartValue:  0.0,
		Iterations:  3,
	}

	values := GenerateValues(param)

	expected := []float64{0.0, 0.0, 0.0}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("GenerateValues() = %v, want %v", values, expected)
	}
}