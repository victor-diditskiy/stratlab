package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestHealthConfig_Defaults — дефолты блока `health:` проходят валидацию (треб. G.22, AC-HAPPY.9).
func TestHealthConfig_Defaults(t *testing.T) {
	cfg := DefaultHealthConfig()
	require.NoError(t, cfg.Validate())
	require.Equal(t, 5*time.Minute, cfg.PriceStalenessThreshold)
	require.Equal(t, time.Minute, cfg.ReadyFatalWindow)
	require.Equal(t, 5*time.Minute, cfg.ScheduleCacheTTL)
	require.Equal(t, 2*time.Minute, cfg.BootstrapWindow)
	require.Equal(t, 2*time.Second, cfg.HealthInterval)
}

// TestHealthConfig_ApplyYAML — переопределение дефолтов из YAML-блока (числа = секунды, строки = duration).
func TestHealthConfig_ApplyYAML(t *testing.T) {
	cfg := DefaultHealthConfig()

	data := []byte(`
price_staleness_threshold: "3m"
ready_fatal_window: 30
schedule_cache_ttl: "1m"
bootstrap_window: 45
health_interval: "1s"
`)
	require.NoError(t, cfg.ApplyYAML(data))
	require.NoError(t, cfg.Validate())

	require.Equal(t, 3*time.Minute, cfg.PriceStalenessThreshold)
	require.Equal(t, 30*time.Second, cfg.ReadyFatalWindow)
	require.Equal(t, time.Minute, cfg.ScheduleCacheTTL)
	require.Equal(t, 45*time.Second, cfg.BootstrapWindow)
	require.Equal(t, time.Second, cfg.HealthInterval)
}

// TestHealthConfig_ApplyYAML_Partial — отсутствующие поля сохраняют дефолты.
func TestHealthConfig_ApplyYAML_Partial(t *testing.T) {
	cfg := DefaultHealthConfig()
	require.NoError(t, cfg.ApplyYAML([]byte("price_staleness_threshold: \"2m\"\n")))
	require.NoError(t, cfg.Validate())

	require.Equal(t, 2*time.Minute, cfg.PriceStalenessThreshold)
	require.Equal(t, time.Minute, cfg.ReadyFatalWindow) // дефолт сохранён
	require.Equal(t, 2*time.Second, cfg.HealthInterval) // дефолт сохранён
}

// TestHealthConfig_Validate_Invalid — некорректные значения → ошибка, а не тихий дефолт (AC-EDGE.5).
func TestHealthConfig_Validate_Invalid(t *testing.T) {
	tests := []struct {
		name string
		mut  func(*HealthConfig)
	}{
		{"staleness <= 0", func(c *HealthConfig) { c.PriceStalenessThreshold = 0 }},
		{"fatal window <= 0", func(c *HealthConfig) { c.ReadyFatalWindow = -1 * time.Second }},
		{"schedule ttl <= 0", func(c *HealthConfig) { c.ScheduleCacheTTL = 0 }},
		{"bootstrap <= 0", func(c *HealthConfig) { c.BootstrapWindow = -time.Second }},
		{"interval <= 0", func(c *HealthConfig) { c.HealthInterval = 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultHealthConfig()
			tt.mut(cfg)
			require.Error(t, cfg.Validate())
		})
	}
}

// TestHealthConfig_ApplyYAML_InvalidDuration — неразбираемый duration → ошибка парсинга.
func TestHealthConfig_ApplyYAML_InvalidDuration(t *testing.T) {
	cfg := DefaultHealthConfig()
	require.Error(t, cfg.ApplyYAML([]byte("price_staleness_threshold: abc\n")))
}
