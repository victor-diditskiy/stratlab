package scenario

import (
	"fmt"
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

func TestBothParamCombinations(t *testing.T) {
	params := []Parameter{
		{
			Name: "both_param1_param2",
			Type: ParameterTypeBoth,
			Params: []Parameter{
				{Name: "param1", Type: ParameterTypeList, Values: []any{1, 2, 3}},
				{Name: "param2", Type: ParameterTypeProgression, Progression: ProgressionAddition, StartValue: 5, Factor: 5, Iterations: 3},
			},
		},
	}

	combinations := BuildCombinationsWithValues(params)

	// Ожидаем 3 комбинации (по длине первого вложенного параметра)
	if len(combinations) != 3 {
		t.Errorf("expected 3 combinations, got %d", len(combinations))
	}

	// Проверяем значения через строковое представление
	for i, c := range combinations {
		p1 := fmt.Sprintf("%v", c.Params["param1"])
		p2 := fmt.Sprintf("%v", c.Params["param2"])

		expectedP1 := fmt.Sprintf("%v", i+1)
		expectedP2 := fmt.Sprintf("%v", 5*(i+1))

		if p1 != expectedP1 {
			t.Errorf("combination %d: expected param1=%s, got %s", i, expectedP1, p1)
		}
		if p2 != expectedP2 {
			t.Errorf("combination %d: expected param2=%s, got %s", i, expectedP2, p2)
		}
	}
}

func TestBothParamWithMultipleListAndProgression(t *testing.T) {
	params := []Parameter{
		{
			Name: "both",
			Type: ParameterTypeBoth,
			Params: []Parameter{
				{Name: "a", Type: ParameterTypeList, Values: []any{10, 20}},
				{Name: "b", Type: ParameterTypeList, Values: []any{100, 200}},
			},
		},
	}

	combinations := BuildCombinationsWithValues(params)

	if len(combinations) != 2 {
		t.Errorf("expected 2 combinations, got %d", len(combinations))
	}

	// Проверяем что оба параметра присутствуют и объединены по индексу
	for _, c := range combinations {
		if _, ok := c.Params["a"]; !ok {
			t.Error("expected 'a' key in params map")
		}
		if _, ok := c.Params["b"]; !ok {
			t.Error("expected 'b' key in params map")
		}
	}
}

func TestBothParamWithOtherParams(t *testing.T) {
	params := []Parameter{
		{
			Name:        "regular_param",
			Progression: ProgressionAddition,
			Factor:      1,
			StartValue:  1,
			Iterations:  2,
		},
		{
			Name: "both",
			Type: ParameterTypeBoth,
			Params: []Parameter{
				{Name: "p1", Type: ParameterTypeList, Values: []any{1, 2}},
				{Name: "p2", Type: ParameterTypeList, Values: []any{10, 20}},
			},
		},
	}

	combinations := BuildCombinationsWithValues(params)

	// Ожидаем 2 * 2 = 4 комбинации (декартово произведение regular_param и both)
	if len(combinations) != 4 {
		t.Errorf("expected 4 combinations, got %d", len(combinations))
	}

	// Проверяем что присутствуют все три параметра
	for _, c := range combinations {
		if _, ok := c.Params["regular_param"]; !ok {
			t.Error("expected 'regular_param' key in params map")
		}
		if _, ok := c.Params["p1"]; !ok {
			t.Error("expected 'p1' key in params map")
		}
		if _, ok := c.Params["p2"]; !ok {
			t.Error("expected 'p2' key in params map")
		}
	}
}

// TestBothParamWithNegativeFactor проверяет, что тип both работает корректно
// когда один параметр использует отрицательный factor.
// Это важно: комбинации должны браться по соответствующим индексам, а не сортироваться.
func TestBothParamWithNegativeFactor(t *testing.T) {
	params := []Parameter{
		{
			Name: "long_threshold_and_short_threshold",
			Type: ParameterTypeBoth,
			Params: []Parameter{
				{
					Name:        "long_threshold",
					Type:        ParameterTypeProgression,
					Progression: ProgressionAddition,
					StartValue:  0,
					Factor:      0.001,
					Iterations:  2,
				},
				{
					Name:        "short_threshold",
					Type:        ParameterTypeProgression,
					Progression: ProgressionAddition,
					StartValue:  0,
					Factor:      -0.001,
					Iterations:  2,
				},
			},
		},
	}

	combinations := BuildCombinationsWithValues(params)

	// Ожидаем 2 комбинации (по длине первого вложенного параметра)
	if len(combinations) != 2 {
		t.Fatalf("expected 2 combinations, got %d", len(combinations))
	}

	// Проверяем, что значения соответствуют по индексу:
	// i=0: long=0, short=0
	// i=1: long=0.001, short=-0.001
	expected := []struct {
		long  float64
		short float64
	}{
		{long: 0, short: 0},
		{long: 0.001, short: -0.001},
	}

	for i, c := range combinations {
		longVal := c.Params["long_threshold"].(float64)
		shortVal := c.Params["short_threshold"].(float64)

		if longVal != expected[i].long {
			t.Errorf("combination %d: expected long_threshold=%f, got %f", i, expected[i].long, longVal)
		}
		if shortVal != expected[i].short {
			t.Errorf("combination %d: expected short_threshold=%f, got %f", i, expected[i].short, shortVal)
		}
	}
}

func TestOrParamCombinations(t *testing.T) {
	params := []Parameter{
		{
			Name: "or_test",
			Type: ParameterTypeOr,
			OrParams: []Parameter{
				{Name: "A", Type: ParameterTypeList, Values: []any{1, 2}},
				{Name: "B", Type: ParameterTypeProgression, Progression: ProgressionAddition, StartValue: 10, Factor: 10, Iterations: 3},
			},
		},
	}

	combinations := BuildCombinationsWithValues(params)

	// Ожидаем 5 комбинаций (2 + 3)
	if len(combinations) != 5 {
		t.Errorf("expected 5 combinations, got %d", len(combinations))
	}

	// Собираем все коды
	codes := make(map[string]bool)
	for _, c := range combinations {
		codes[c.Code] = true
	}

	// Проверяем ожидаемые коды
	expectedCodes := []string{"A=1", "A=2", "B=10", "B=20", "B=30"}
	for _, exp := range expectedCodes {
		if !codes[exp] {
			t.Errorf("expected to find code %q, got codes: %v", exp, codes)
		}
	}
}

func TestOrParamWithBoth(t *testing.T) {
	params := []Parameter{
		{
			Name: "or_with_both",
			Type: ParameterTypeOr,
			OrParams: []Parameter{
				{Name: "threshold", Type: ParameterTypeList, Values: []any{0.01, 0.02}},
				{
					Name: "days_both",
					Type: ParameterTypeBoth,
					Params: []Parameter{
						{Name: "short", Type: ParameterTypeList, Values: []any{5, 10}},
						{Name: "long", Type: ParameterTypeList, Values: []any{20, 30}},
					},
				},
			},
		},
	}

	combinations := BuildCombinationsWithValues(params)

	// Ожидаем 4 комбинации (2 threshold + 2 both)
	if len(combinations) != 4 {
		t.Errorf("expected 4 combinations, got %d", len(combinations))
	}

	// Проверяем что есть threshold или days_both параметры (both раскрывается по индексу)
	for _, c := range combinations {
		hasThreshold := false
		hasDaysBoth := false
		if _, ok := c.Params["threshold"]; ok {
			hasThreshold = true
		}
		if _, ok := c.Params["days_both"]; ok {
			hasDaysBoth = true
		}
		// Должен быть либо threshold, либо days_both, но не оба
		if hasThreshold && hasDaysBoth {
			t.Errorf("combination should have only threshold or days_both, not both: %v", c.Params)
		}
		if !hasThreshold && !hasDaysBoth {
			t.Error("combination should have either threshold or days_both")
		}
	}
}

func TestOrParamWithOtherParams(t *testing.T) {
	params := []Parameter{
		{
			Name: "or_test",
			Type: ParameterTypeOr,
			OrParams: []Parameter{
				{Name: "A", Type: ParameterTypeList, Values: []any{1, 2}},
				{Name: "B", Type: ParameterTypeList, Values: []any{10, 20}},
			},
		},
		{
			Name:        "C",
			Progression: ProgressionAddition,
			Factor:      1,
			StartValue:  100,
			Iterations:  2,
		},
	}

	combinations := BuildCombinationsWithValues(params)

	// Ожидаем 4 * 2 = 8 комбинаций (2+2 от or) * 2 от C = 8
	if len(combinations) != 8 {
		t.Errorf("expected 8 combinations, got %d", len(combinations))
	}

	// Проверяем что каждая комбинация содержит C и один из A или B
	for _, c := range combinations {
		if _, ok := c.Params["C"]; !ok {
			t.Error("expected 'C' key in params map")
		}
		hasA := false
		hasB := false
		if _, ok := c.Params["A"]; ok {
			hasA = true
		}
		if _, ok := c.Params["B"]; ok {
			hasB = true
		}
		// Должен быть либо A, либо B, но не оба
		if hasA && hasB {
			t.Errorf("combination should have only A or B, not both: %v", c.Params)
		}
		if !hasA && !hasB {
			t.Error("combination should have either A or B")
		}
	}
}

func TestOrLoadFromYAML(t *testing.T) {
	cfg, err := Load("/home/claude/workspace/da3ef8/finam-downloader/config/scenario/test_or.yaml")
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if len(cfg.Scenarios) != 1 {
		t.Fatalf("expected 1 scenario, got %d", len(cfg.Scenarios))
	}

	params := cfg.Scenarios[0].Parameters
	if len(params) != 1 {
		t.Fatalf("expected 1 param, got %d", len(params))
	}

	if params[0].Type != ParameterTypeOr {
		t.Fatalf("expected or type, got %s", params[0].Type)
	}

	if len(params[0].OrParams) != 3 {
		t.Fatalf("expected 3 or params, got %d", len(params[0].OrParams))
	}

	combinations := BuildCombinationsWithValues(params)
	// 3 list + 3 progression + 2 both = 8
	if len(combinations) != 8 {
		t.Errorf("expected 8 combinations, got %d", len(combinations))
	}
}