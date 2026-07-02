package scenario

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// ParamMeta метаинформация о параметре из тега scenario
type ParamMeta struct {
	Name string
	Type string // float64, int64, int, bool
	Skip bool   // если тег содержит "skip"
}

// GetParamMetaFromTag извлекает метаинформацию из тега scenario
func GetParamMetaFromTag(tag string) ParamMeta {
	meta := ParamMeta{}

	if tag == "skip" {
		meta.Skip = true
		return meta
	}

	// Формат: name=xxx,type=xxx
	parts := strings.Split(tag, ",")
	for _, part := range parts {
		kv := strings.Split(part, "=")
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "name":
			meta.Name = kv[1]
		case "type":
			meta.Type = kv[1]
		}
	}

	return meta
}

// GetScenarioTags возвращает map полей с тегами scenario для структуры
func GetScenarioTags(cfg interface{}) map[string]ParamMeta {
	result := make(map[string]ParamMeta)

	v := reflect.ValueOf(cfg)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return result
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("scenario")
		if tag == "" {
			continue
		}

		meta := GetParamMetaFromTag(tag)
		if meta.Skip {
			continue
		}
		if meta.Name == "" {
			continue
		}

		result[field.Name] = meta
	}

	return result
}

// ApplyParams применяет параметры к конфигу ТС
func ApplyParams(cfg interface{}, params map[string]any) error {
	tags := GetScenarioTags(cfg)

	v := reflect.ValueOf(cfg)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return fmt.Errorf("cfg must be a struct or pointer to struct")
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		meta, ok := tags[field.Name]
		if !ok {
			continue
		}

		value, ok := params[meta.Name]
		if !ok {
			continue
		}

		fieldValue := v.Field(i)
		if !fieldValue.CanSet() {
			continue
		}

		switch meta.Type {
		case "float64":
			if fieldValue.Kind() == reflect.Ptr && fieldValue.Type().Elem().Kind() == reflect.Float64 {
				// *float64
				if value == nil {
					fieldValue.Set(reflect.Zero(fieldValue.Type())) // установить nil
				} else {
					ptr := new(float64)
					*ptr = toFloat64(value)
					fieldValue.Set(reflect.ValueOf(ptr))
				}
			} else if fieldValue.Kind() == reflect.Float64 {
				fieldValue.SetFloat(toFloat64(value))
			}
		case "int64":
			if fieldValue.Kind() == reflect.Ptr && fieldValue.Type().Elem().Kind() == reflect.Int64 {
				// *int64
				if value == nil {
					fieldValue.Set(reflect.Zero(fieldValue.Type()))
				} else {
					ptr := new(int64)
					*ptr = int64(toFloat64(value))
					fieldValue.Set(reflect.ValueOf(ptr))
				}
			} else if fieldValue.Kind() == reflect.Int64 {
				fieldValue.SetInt(int64(toFloat64(value)))
			}
		case "int":
			if fieldValue.Kind() == reflect.Ptr && fieldValue.Type().Elem().Kind() == reflect.Int {
				// *int
				if value == nil {
					fieldValue.Set(reflect.Zero(fieldValue.Type()))
				} else {
					ptr := new(int)
					*ptr = int(toFloat64(value))
					fieldValue.Set(reflect.ValueOf(ptr))
				}
			} else if fieldValue.Kind() == reflect.Int {
				fieldValue.SetInt(int64(toFloat64(value)))
			}
		case "bool":
			if fieldValue.Kind() == reflect.Ptr && fieldValue.Type().Elem().Kind() == reflect.Bool {
				// *bool
				if value == nil {
					fieldValue.Set(reflect.Zero(fieldValue.Type()))
				} else {
					ptr := new(bool)
					*ptr = toBool(value)
					fieldValue.Set(reflect.ValueOf(ptr))
				}
			} else if fieldValue.Kind() == reflect.Bool {
				fieldValue.SetBool(toBool(value))
			}
		case "string":
			if fieldValue.Kind() == reflect.Ptr && fieldValue.Type().Elem().Kind() == reflect.String {
				// *string
				if value == nil {
					fieldValue.Set(reflect.Zero(fieldValue.Type()))
				} else {
					ptr := new(string)
					*ptr = toString(value)
					fieldValue.Set(reflect.ValueOf(ptr))
				}
			} else if fieldValue.Kind() == reflect.String {
				fieldValue.SetString(toString(value))
			}
		case "time.Time":
			if fieldValue.Kind() == reflect.Ptr && fieldValue.Type().Elem().Kind() == reflect.Struct && fieldValue.Type().Elem().Name() == "Time" {
				// *time.Time
				if value == nil {
					fieldValue.Set(reflect.Zero(fieldValue.Type())) // установить nil
				} else {
					ts := time.Unix(int64(toFloat64(value)), 0).UTC()
					ptr := &ts
					fieldValue.Set(reflect.ValueOf(ptr))
				}
			} else if fieldValue.Kind() == reflect.Struct && fieldValue.Type().Name() == "Time" {
				// time.Time (без указателя)
				ts := time.Unix(int64(toFloat64(value)), 0).UTC()
				fieldValue.Set(reflect.ValueOf(ts))
			}
		default:
			return fmt.Errorf("WARNING: unknown type %s for field %s", meta.Type, field.Name)
		}
	}

	return nil
}

// toFloat64 конвертирует значение в float64
func toFloat64(v any) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case int32:
		return float64(val)
	default:
		return 0
	}
}

// toBool конвертирует значение в bool
func toBool(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case float64:
		return val != 0
	case int:
		return val != 0
	case string:
		return val == "true" || val == "1"
	default:
		return false
	}
}

// toString конвертирует значение в string
func toString(v any) string {
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return fmt.Sprintf("%v", val)
	case bool:
		return fmt.Sprintf("%v", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// CloneConfig клонирует конфиг (создает копию указателя)
func CloneConfig(cfg interface{}) (interface{}, error) {
	v := reflect.ValueOf(cfg)
	if v.Kind() != reflect.Ptr {
		return nil, fmt.Errorf("cfg must be a pointer")
	}

	// Создаем новую копию
	original := v.Elem()
	newVal := reflect.New(original.Type())

	// Копируем все поля
	for i := 0; i < original.NumField(); i++ {
		origField := original.Field(i)
		newField := newVal.Elem().Field(i)

		if !origField.CanSet() {
			continue
		}

		// Копируем значение
		newField.Set(origField)
	}

	return newVal.Interface(), nil
}

// ValidateParams проверяет, что все параметры соответствуют тегам scenario
func ValidateParams(cfg interface{}, params []string) []string {
	tags := GetScenarioTags(cfg)
	unknown := make([]string, 0)

	for _, p := range params {
		found := false
		for _, meta := range tags {
			if meta.Name == p {
				found = true
				break
			}
		}
		if !found {
			unknown = append(unknown, p)
		}
	}

	return unknown
}

// Int64ToFloat64 конвертирует int64 в float64 для совместимости
func Int64ToFloat64(v int64) float64 {
	return float64(v)
}

// ParseDate парсит дату из строки YYYY-MM-DD
func ParseDate(s string) (int, int, int, error) {
	var year, month, day int
	_, err := fmt.Sscanf(s, "%d-%d-%d", &year, &month, &day)
	if err != nil {
		return 0, 0, 0, err
	}
	return year, month, day, nil
}

// FormatFloat форматирует float для кода комбинации
func FormatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 4, 64)
}
