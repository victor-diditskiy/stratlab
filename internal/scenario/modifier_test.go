package scenario

import (
	"reflect"
	"testing"
)

type TestConfig struct {
	Field1 *float64 `yaml:"field1" scenario:"name=field1,type=float64"`
	Field2 int64    `yaml:"field2" scenario:"name=field2,type=int64"`
	Field3 int      `yaml:"field3" scenario:"name=field3,type=int"`
	Field4 bool     `yaml:"field4" scenario:"name=field4,type=bool"`
	Field5 string   `yaml:"field5"` // без тега scenario
	Field6 *float64 `yaml:"field6" scenario:"skip"`
}

func TestGetScenarioTags(t *testing.T) {
	cfg := &TestConfig{}
	tags := GetScenarioTags(cfg)

	// Ожидаем 4 поля с тегами scenario
	if len(tags) != 4 {
		t.Errorf("expected 4 tags, got %d", len(tags))
	}

	// Проверяем конкретные поля
	if meta, ok := tags["Field1"]; !ok || meta.Name != "field1" || meta.Type != "float64" {
		t.Errorf("Field1: unexpected meta %+v", meta)
	}
	if meta, ok := tags["Field2"]; !ok || meta.Name != "field2" || meta.Type != "int64" {
		t.Errorf("Field2: unexpected meta %+v", meta)
	}
	if meta, ok := tags["Field3"]; !ok || meta.Name != "field3" || meta.Type != "int" {
		t.Errorf("Field3: unexpected meta %+v", meta)
	}
	if meta, ok := tags["Field4"]; !ok || meta.Name != "field4" || meta.Type != "bool" {
		t.Errorf("Field4: unexpected meta %+v", meta)
	}

	// Field5 не должно быть (нет тега scenario)
	if _, ok := tags["Field5"]; ok {
		t.Error("Field5 should not have scenario tag")
	}

	// Field6 должно быть пропущено (тег skip)
	if _, ok := tags["Field6"]; ok {
		t.Error("Field6 should be skipped (scenario:skip)")
	}
}

func TestApplyParams(t *testing.T) {
	cfg := &TestConfig{}
	params := map[string]float64{
		"field1": 0.75,
		"field2": 42,
		"field3": 10,
		"field4": 1,
	}

	err := ApplyParams(cfg, params)
	if err != nil {
		t.Fatalf("ApplyParams() error = %v", err)
	}

	// Проверяем примененные значения
	if cfg.Field1 == nil || *cfg.Field1 != 0.75 {
		t.Errorf("Field1: expected 0.75, got %v", cfg.Field1)
	}
	if cfg.Field2 != 42 {
		t.Errorf("Field2: expected 42, got %d", cfg.Field2)
	}
	if cfg.Field3 != 10 {
		t.Errorf("Field3: expected 10, got %d", cfg.Field3)
	}
	if !cfg.Field4 {
		t.Errorf("Field4: expected true")
	}
}

func TestApplyParams_UnknownParam(t *testing.T) {
	cfg := &TestConfig{}
	params := map[string]float64{
		"unknown_param": 123.0,
		"field1":         0.5,
	}

	err := ApplyParams(cfg, params)
	if err != nil {
		t.Fatalf("ApplyParams() error = %v", err)
	}

	// unknown_param должен быть просто проигнорирован
	if cfg.Field1 == nil || *cfg.Field1 != 0.5 {
		t.Errorf("Field1: expected 0.5, got %v", cfg.Field1)
	}
}

func TestValidateParams(t *testing.T) {
	cfg := &TestConfig{}
	params := []string{"field1", "field2", "unknown"}

	unknown := ValidateParams(cfg, params)

	if len(unknown) != 1 || unknown[0] != "unknown" {
		t.Errorf("expected ['unknown'], got %v", unknown)
	}
}

func TestCloneConfig(t *testing.T) {
	orig := &TestConfig{}
	val := 1.5
	orig.Field1 = &val

	clone, err := CloneConfig(orig)
	if err != nil {
		t.Fatalf("CloneConfig() error = %v", err)
	}

	// Проверяем, что это другой указатель
	if reflect.ValueOf(clone).Pointer() == reflect.ValueOf(orig).Pointer() {
		t.Error("clone should be a different pointer")
	}

	// Проверяем, что значение скопировано
	cloneCfg := clone.(*TestConfig)
	if cloneCfg.Field1 == nil || *cloneCfg.Field1 != 1.5 {
		t.Errorf("clone.Field1: expected 1.5, got %v", cloneCfg.Field1)
	}
}

func TestGetParamMetaFromTag(t *testing.T) {
	tests := []struct {
		tag      string
		expected ParamMeta
	}{
		{
			tag:      "name=field1,type=float64",
			expected: ParamMeta{Name: "field1", Type: "float64", Skip: false},
		},
		{
			tag:      "skip",
			expected: ParamMeta{Skip: true},
		},
		{
			tag:      "name=test,type=int",
			expected: ParamMeta{Name: "test", Type: "int", Skip: false},
		},
	}

	for i, tt := range tests {
		meta := GetParamMetaFromTag(tt.tag)
		if meta.Name != tt.expected.Name || meta.Type != tt.expected.Type || meta.Skip != tt.expected.Skip {
			t.Errorf("test %d: got %+v, want %+v", i, meta, tt.expected)
		}
	}
}