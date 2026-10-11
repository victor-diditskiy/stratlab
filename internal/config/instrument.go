package config

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

// InstrumentSpecMaxAge разрешается один раз на границе конфигурации, не в provider.
func InstrumentSpecMaxAge(data []byte) (time.Duration, error) {
	var values map[string]yaml.Node
	if err := yaml.Unmarshal(data, &values); err != nil {
		return 0, fmt.Errorf("parse instrument policy: %w", err)
	}
	value, present := values["instrument_spec_max_age"]
	if !present {
		return time.Hour, nil
	}
	if value.Kind != yaml.ScalarNode || value.Tag != "!!str" {
		return 0, fmt.Errorf("instrument_spec_max_age must be a duration string")
	}
	ttl, err := time.ParseDuration(value.Value)
	if err != nil || ttl <= 0 {
		return 0, fmt.Errorf("invalid instrument_spec_max_age %q", value.Value)
	}
	return ttl, nil
}
