package scenario

import (
	"testing"
)

func TestBuildCombinationsWithValues(t *testing.T) {
	params := []Parameter{
		{
			Name:        "param1",
			Progression: ProgressionAddition,
			Factor:      1,
			StartValue:  1,
			Iterations:  2,
		},
		{
			Name:        "param2",
			Progression: ProgressionAddition,
			Factor:      1,
			StartValue:  10,
			Iterations:  3,
		},
	}

	combinations := BuildCombinationsWithValues(params)

	// Ожидаем 2 * 3 = 6 комбинаций
	if len(combinations) != 6 {
		t.Errorf("expected 6 combinations, got %d", len(combinations))
	}

	// Проверяем формат кода
	for _, c := range combinations {
		if c.Code == "base" {
			t.Error("combination code should not be 'base' when params exist")
		}
	}
}

func TestBuildCombinationsWithValues_EmptyParams(t *testing.T) {
	params := []Parameter{}

	combinations := BuildCombinationsWithValues(params)

	if len(combinations) != 1 {
		t.Errorf("expected 1 combination, got %d", len(combinations))
	}
	if combinations[0].Code != "base" {
		t.Errorf("expected code 'base', got %q", combinations[0].Code)
	}
}

func TestBuildCombinationsWithValues_SingleParam(t *testing.T) {
	params := []Parameter{
		{
			Name:        "allocation",
			Progression: ProgressionAddition,
			Factor:      0.25,
			StartValue:  0.5,
			Iterations:  3,
		},
	}

	combinations := BuildCombinationsWithValues(params)

	if len(combinations) != 3 {
		t.Errorf("expected 3 combinations, got %d", len(combinations))
	}

	// Проверяем конкретные значения (порядок может отличаться из-за сортировки)
	expected := []string{
		"allocation=0.5",
		"allocation=0.75",
		"allocation=1",
	}
	found := make(map[string]bool)
	for _, c := range combinations {
		found[c.Code] = true
	}
	for _, exp := range expected {
		if !found[exp] {
			t.Errorf("expected to find %q, got codes: %v", exp, found)
		}
	}
}

func TestCombination_Params(t *testing.T) {
	params := []Parameter{
		{
			Name:        "p1",
			Progression: ProgressionAddition,
			Factor:      1,
			StartValue:  1,
			Iterations:  2,
		},
	}

	combinations := BuildCombinationsWithValues(params)

	for _, c := range combinations {
		if len(c.Params) != 1 {
			t.Errorf("expected 1 param in map, got %d", len(c.Params))
		}
		if _, ok := c.Params["p1"]; !ok {
			t.Error("expected 'p1' key in params map")
		}
	}
}