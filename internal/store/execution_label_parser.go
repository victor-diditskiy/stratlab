package store

import (
	"strings"
)

// ParseIdempotencyKey парсит idempotencyKey в формате key=value;key2=value2
// Возвращает map[labelName]value
// Пропускает пустые значения (key=)
// Поддерживает вложенные параметры: key.subkey → key.subkey=value
func ParseIdempotencyKey(key string) map[string]string {
	result := make(map[string]string)
	if key == "" {
		return result
	}

	pairs := strings.Split(key, ";")
	for _, pair := range pairs {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}

		// Разделяем по первому "="
		idx := strings.Index(pair, "=")
		if idx == -1 {
			// Нет "=" - пропускаем
			continue
		}

		labelName := strings.TrimSpace(pair[:idx])
		value := strings.TrimSpace(pair[idx+1:])

		// Пропускаем пустые значения
		if value == "" {
			continue
		}

		// Пропускаем пустые имена
		if labelName == "" {
			continue
		}

		result[labelName] = value
	}

	return result
}
